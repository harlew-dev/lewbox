package service

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
)

// TestUpdateClusterAdminToken replaces a cluster's admin token after the old
// one stopped working, without touching anything else.
func TestUpdateClusterAdminToken(t *testing.T) {
	s := newClusterService(t)
	fake := newClusterFake(t)
	setMembers(fake, "node-a")
	addTestCluster(t, s, fake, "eu-west")

	// A second admin token, minted the way node add mints one.
	minted, err := aerolvm.New(fake.URL(), fake.AdminToken).CreateToken(context.Background(), aerolvm.CreateTokenRequest{
		Name: "lewbox-eu-west", Role: "admin", Team: "*", ExpiresIn: "36500d",
	})
	if err != nil {
		t.Fatal(err)
	}
	// The stored token stops working: the cluster can't be checked.
	old := fake.AdminToken
	fake.AdminToken = ""
	detail, err := s.CheckCluster(localCtx(), "eu-west")
	if err != nil {
		t.Fatal(err)
	}
	if check, ok := findCheck(detail.Checks, "admin_token"); !ok || check.OK {
		t.Fatalf("admin_token with a dead token = %+v", check)
	}

	// A token that isn't an admin token is refused, and nothing changes.
	runner, err := aerolvm.New(fake.URL(), minted.Token).CreateToken(context.Background(), aerolvm.CreateTokenRequest{
		Name: "not-admin", Role: "runner", Team: "acme", ExpiresIn: "1h",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{runner.Token, "not-a-token"} {
		_, err := s.UpdateCluster(localCtx(), "eu-west", UpdateClusterRequest{AdminToken: &bad})
		if se, ok := err.(*Error); !ok || se.Code != CodeInvalid {
			t.Errorf("update with %q: %v, want invalid", bad, err)
		}
	}
	empty := "  "
	if _, err := s.UpdateCluster(localCtx(), "eu-west", UpdateClusterRequest{AdminToken: &empty}); err == nil {
		t.Error("an empty admin_token was accepted")
	}
	if _, ok := findEvent(t, s, "cluster.updated"); ok {
		t.Error("a refused token recorded an event")
	}

	// The new token is stored, checked, and the old one revoked.
	updated, err := s.UpdateCluster(localCtx(), "eu-west", UpdateClusterRequest{AdminToken: &minted.Token})
	if err != nil {
		t.Fatal(err)
	}
	if updated.AdminTokenLast4 != last4(minted.Token) {
		t.Errorf("last4 = %q, want %q", updated.AdminTokenLast4, last4(minted.Token))
	}
	if updated.Status != "ready" && updated.Status != "degraded" {
		t.Errorf("status after repair = %q", updated.Status)
	}
	if check, ok := findCheck(updated.Checks, "admin_token"); !ok || !check.OK {
		t.Errorf("admin_token after repair = %+v", check)
	}
	again, err := s.CheckCluster(localCtx(), "eu-west")
	if err != nil {
		t.Fatal(err)
	}
	if check, ok := findCheck(again.Checks, "admin_token"); !ok || !check.OK {
		t.Errorf("admin_token on the next check = %+v", check)
	}
	if !slices.Contains(fake.Revoked(), "tok_admin") {
		t.Errorf("the replaced token was not revoked: %v", fake.Revoked())
	}

	event, ok := findEvent(t, s, "cluster.updated")
	if !ok {
		t.Fatal("no cluster.updated event")
	}
	raw, _ := json.Marshal(event)
	if strings.Contains(string(raw), minted.Token) || strings.Contains(string(raw), old) {
		t.Errorf("event carries a token: %s", raw)
	}
	change, ok := event.Changes["admin_token"]
	if !ok || change.To != "…"+last4(minted.Token) {
		t.Errorf("admin_token change = %+v", event.Changes)
	}
}

// TestBlockPrivateEgressSetting covers the default, turning it off at
// registration, and changing it later.
func TestBlockPrivateEgressSetting(t *testing.T) {
	s, _ := nodeSettingsFixture(t)
	fake := newClusterFake(t)
	setMembers(fake, "node-a")
	detail := addTestCluster(t, s, fake, "lab")
	settings, err := s.ClusterNodeSettings(localCtx(), detail.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if !settings.BlockPrivateEgress {
		t.Error("a new cluster does not block private egress")
	}

	fake2 := newClusterFake(t)
	setMembers(fake2, "node-b")
	req := clusterRequest(fake2, "open")
	off := false
	req.BlockPrivateEgress = &off
	if _, err := s.AddCluster(localCtx(), req); err != nil {
		t.Fatal(err)
	}
	if settings, _ := s.ClusterNodeSettings(localCtx(), "open"); settings.BlockPrivateEgress {
		t.Error("block_private_egress=false was ignored")
	}

	if _, err := s.UpdateCluster(localCtx(), "lab", UpdateClusterRequest{BlockPrivateEgress: OptionalOf(false)}); err != nil {
		t.Fatal(err)
	}
	if settings, _ := s.ClusterNodeSettings(localCtx(), "lab"); settings.BlockPrivateEgress {
		t.Error("turning it off did not stick")
	}
	event, ok := findEvent(t, s, "cluster.updated")
	if !ok || event.Changes["block_private_egress"].From != "on" || event.Changes["block_private_egress"].To != "" {
		t.Errorf("cluster.updated = %+v", event.Changes)
	}
	// Null puts it back to the default.
	if _, err := s.UpdateCluster(localCtx(), "lab", UpdateClusterRequest{BlockPrivateEgress: OptionalNull[bool]()}); err != nil {
		t.Fatal(err)
	}
	if settings, _ := s.ClusterNodeSettings(localCtx(), "lab"); !settings.BlockPrivateEgress {
		t.Error("null did not restore the default")
	}

	// A node that applied it with an older Lewbox (no field) is outdated.
	reportPolicy(t, s, detail.ID, detail.Runtime)
	if _, err := s.database.ExecContext(context.Background(),
		`UPDATE nodes SET settings_advanced = '{"docker_timeout":"15m"}' WHERE cluster_id = ?`, detail.ID); err != nil {
		t.Fatal(err)
	}
	node, err := s.GetNode(localCtx(), "node-a")
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(node.Settings.Reasons, "block_private_egress is on; this node applied off") {
		t.Errorf("reasons = %v", node.Settings.Reasons)
	}
}

// TestPrivateEgressCheck fails closed for members too old to enforce the
// floor, and is omitted when the guard is off.
func TestPrivateEgressCheck(t *testing.T) {
	s := newClusterService(t)
	fake := newClusterFake(t)
	setMembers(fake, "node-a")
	addTestCluster(t, s, fake, "lab")
	detail, err := s.CheckCluster(localCtx(), "lab")
	if err != nil {
		t.Fatal(err)
	}
	if check, ok := findCheck(detail.Checks, "private_egress"); !ok || !check.OK {
		t.Errorf("private_egress on current members = %+v", check)
	}

	old := testMember(fake, "node-b", "docker", true)
	old.Version = "v0.6.13"
	fake.SetMembers([]aerolvm.Member{testMember(fake, "node-a", "docker", true), old})
	detail, err = s.CheckCluster(localCtx(), "lab")
	if err != nil {
		t.Fatal(err)
	}
	check, ok := findCheck(detail.Checks, "private_egress")
	if !ok || check.OK || !strings.Contains(check.Detail, "node-b (v0.6.13)") {
		t.Errorf("private_egress with an old member = %+v", check)
	}
	if detail.Status != "degraded" {
		t.Errorf("status = %q, want degraded", detail.Status)
	}

	if _, err := s.UpdateCluster(localCtx(), "lab", UpdateClusterRequest{BlockPrivateEgress: OptionalOf(false)}); err != nil {
		t.Fatal(err)
	}
	detail, err = s.CheckCluster(localCtx(), "lab")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := findCheck(detail.Checks, "private_egress"); ok {
		t.Error("private_egress is present with the guard off")
	}
}
