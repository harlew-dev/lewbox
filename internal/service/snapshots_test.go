package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
	"github.com/harlew-dev/lewbox/internal/aerolvm/aerolvmtest"
)

// pointAtFake makes the fixture's single node answer at the fake's address,
// so snapshot listing can reach it.
func pointAtFake(t *testing.T, f sandboxFixture) {
	t.Helper()
	member := testMember(f.fake, "node-a", "docker", true)
	member.APIURL = f.fake.URL()
	f.fake.SetMembers([]aerolvm.Member{member})
	if _, err := f.s.CheckCluster(f.root, "eu-west"); err != nil {
		t.Fatal(err)
	}
}

func testSnapshot(name string) aerolvm.Snapshot {
	return aerolvm.Snapshot{
		Name:            name,
		Image:           "ubuntu:22.04",
		SourceSandboxID: "sb-1",
		CPU:             1,
		MemoryMB:        512,
		DiskGB:          10,
		PushState:       "active",
		CreatedAt:       time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC),
	}
}

func TestListSnapshotsScoping(t *testing.T) {
	f := newSandboxFixture(t)
	pointAtFake(t, f)
	f.fake.AddSnapshot(f.org.Team, testSnapshot("ckpt-a"))

	other, err := f.s.CreateOrganization(f.root, CreateOrganizationRequest{Slug: "other", Owner: "outsider@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SetSubscription(f.root, other.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	f.fake.AddSnapshot(other.Team, testSnapshot("ckpt-b"))

	for name, ctx := range map[string]context.Context{
		"owner":  f.owner,
		"admin":  f.admin,
		"member": f.member,
		"viewer": f.viewer,
	} {
		list, err := f.s.ListSnapshots(ctx, ListSnapshotsRequest{Org: "acme"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(list.Data) != 1 || list.Data[0].Name != "ckpt-a" || list.Data[0].Region != "eu-west" ||
			list.Data[0].SourceSandboxID != "sb-1" || list.Data[0].Status != snapshotStatusActive ||
			list.Data[0].Kind != snapshotKindSnapshot {
			t.Errorf("%s sees %+v", name, list.Data)
		}
	}

	if _, err := f.s.ListSnapshots(f.outsider, ListSnapshotsRequest{Org: "acme"}); err != nil {
		wantCode(t, err, CodeNotFound)
	}
	list, err := f.s.ListSnapshots(f.outsider, ListSnapshotsRequest{Org: "other"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Data[0].Name != "ckpt-b" {
		t.Errorf("outsider sees %+v", list.Data)
	}
	if list.Data[0].Organization != nil || list.Data[0].Node != nil {
		t.Errorf("a workspace member sees the owner or node: %+v", list.Data[0])
	}

	// An instance admin with no workspace chosen sees every workspace's
	// snapshots, with the owner and the node that holds each.
	list, err = f.s.ListSnapshots(f.root, ListSnapshotsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	owners := make(map[string]string)
	for _, snapshot := range list.Data {
		if snapshot.Organization == nil || snapshot.Node == nil || *snapshot.Node != "node-a" {
			t.Fatalf("fleet snapshot = %+v", snapshot)
		}
		owners[snapshot.Name] = snapshot.Organization.Slug
	}
	if len(owners) != 2 || owners["ckpt-a"] != "acme" || owners["ckpt-b"] != "other" {
		t.Errorf("fleet owners = %v", owners)
	}

	// The summary covers the whole filtered set before paging.
	list, err = f.s.ListSnapshots(f.root, ListSnapshotsRequest{Summary: "include", ListQuery: ListQuery{PerPage: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Summary == nil || list.Summary.Count != 2 || list.Summary.DiskGB != 20 ||
		list.Summary.MemoryMB != 1024 || list.Summary.Failed != 0 || list.Summary.Workspaces != 2 {
		t.Errorf("fleet summary = %+v (page %+v)", list.Summary, list.Data)
	}
	if len(list.Summary.ByNode) != 1 || list.Summary.ByNode[0].Node == nil || *list.Summary.ByNode[0].Node != "node-a" ||
		list.Summary.ByNode[0].Count != 2 || list.Summary.ByNode[0].DiskGB != 20 {
		t.Errorf("summary by node = %+v", list.Summary.ByNode)
	}
	if len(list.Summary.ByWorkspace) != 2 || list.Summary.ByWorkspace[0].Slug != "acme" || list.Summary.ByWorkspace[1].Slug != "other" {
		t.Errorf("summary by workspace = %+v", list.Summary.ByWorkspace)
	}

	// A customer's summary keeps the owner and node hidden, like its rows.
	list, err = f.s.ListSnapshots(f.owner, ListSnapshotsRequest{Org: "acme", Summary: "include"})
	if err != nil {
		t.Fatal(err)
	}
	if list.Summary == nil || list.Summary.Workspaces != 1 || len(list.Summary.ByWorkspace) != 1 ||
		list.Summary.ByWorkspace[0].Slug != "acme" {
		t.Errorf("customer summary = %+v", list.Summary)
	}
	if len(list.Summary.ByNode) != 1 || list.Summary.ByNode[0].Node != nil {
		t.Errorf("customer summary leaks a node: %+v", list.Summary.ByNode)
	}
	if _, err := f.s.ListSnapshots(f.root, ListSnapshotsRequest{Summary: "yes"}); err == nil {
		t.Error("summary=yes was accepted")
	} else {
		wantField(t, err)
	}

	// An API key sees its own workspace only.
	key, err := f.s.CreateAdminKey(f.owner, "acme", CreateAdminKeyRequest{Name: "backend", CurrentPassword: testPassword})
	if err != nil {
		t.Fatal(err)
	}
	keyCtx := context.Background()
	if p, err := f.s.Authenticate(keyCtx, key.Token); err != nil {
		t.Fatal(err)
	} else {
		keyCtx = WithPrincipal(keyCtx, p)
	}
	list, err = f.s.ListSnapshots(keyCtx, ListSnapshotsRequest{Org: "acme"})
	if err != nil || len(list.Data) != 1 || list.Data[0].Name != "ckpt-a" {
		t.Errorf("key sees %+v, %v", list.Data, err)
	}
}

func TestListSnapshotsMergesNodesAndCaches(t *testing.T) {
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	s := newClusterService(t, WithClock(func() time.Time { return now }))
	createUser(t, s, "root@example.com", true)
	root := userCtx(t, s, "root@example.com")

	first := newClusterFake(t)
	second := newClusterFake(t)
	first.SetMembers([]aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: first.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: second.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	})
	addTestCluster(t, s, first, "eu-west")
	org, err := s.CreateOrganization(root, CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSubscription(root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	first.AddSnapshot(org.Team, testSnapshot("ckpt-a"))

	list, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Data[0].Name != "ckpt-a" {
		t.Fatalf("first list = %+v", list.Data)
	}
	if len(list.PartialNodes) != 1 || list.PartialNodes[0] != "node-b" {
		t.Errorf("partial nodes = %v", list.PartialNodes)
	}
	if len(first.Tokens()) != 1 {
		t.Fatalf("tokens = %+v", first.Tokens())
	}

	// The token is reused once both nodes know it, and the 30 s cache keeps
	// the old list until it expires.
	for _, token := range first.Tokens() {
		second.AcceptToken(token)
	}
	second.AddSnapshot(org.Team, testSnapshot("ckpt-b"))
	list, err = s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Data[0].Name != "ckpt-a" || len(list.PartialNodes) != 1 {
		t.Errorf("cached list = %+v", list)
	}

	now = now.Add(31 * time.Second)
	list, err = s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 2 || len(list.PartialNodes) != 0 {
		t.Errorf("merged list = %+v", list)
	}
	if len(first.Tokens()) != 1 {
		t.Errorf("a second list minted another token: %+v", first.Tokens())
	}

	// After the reuse window the viewer token is minted again.
	now = now.Add(51 * time.Minute)
	list, err = s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Tokens()) != 2 {
		t.Errorf("tokens after the reuse window = %+v", first.Tokens())
	}
	if tokens := first.Tokens(); tokens[1].Role != "viewer" || tokens[1].Team != org.Team {
		t.Errorf("viewer token = %+v", tokens[1])
	}
}

// clusterListFakes returns two fake nodes that model an AerolVM v0.7.11
// cluster: either answers GET /v1/snapshots for both, and GET or DELETE of one
// name is routed to the node holding it.
func clusterListFakes(t *testing.T) (*aerolvmtest.Server, *aerolvmtest.Server) {
	t.Helper()
	first := newClusterFake(t)
	second := newClusterFake(t)
	members := []aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: first.URL(), Alive: true, Role: "mixed", Version: "v0.7.11", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: second.URL(), Alive: true, Role: "mixed", Version: "v0.7.11", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	}
	first.SetMembers(members)
	second.SetMembers(members)
	first.SetClusterSnapshotPeers(second)
	second.SetClusterSnapshotPeers(first)
	return first, second
}

// newClusterListFixture registers one v0.7.11 cluster with a workspace, so its
// snapshots are listed cluster-wide.
func newClusterListFixture(t *testing.T, opts ...Option) (*Service, context.Context, Organization, *aerolvmtest.Server, *aerolvmtest.Server) {
	t.Helper()
	s := newClusterService(t, opts...)
	createUser(t, s, "root@example.com", true)
	root := userCtx(t, s, "root@example.com")
	first, second := clusterListFakes(t)
	addTestCluster(t, s, first, "eu-west")
	org, err := s.CreateOrganization(root, CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSubscription(root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	return s, root, org, first, second
}

// TestListSnapshotsClusterList covers a v0.7.11+ region: one node answers for
// every node, the rows do not name a node, and the other node is not asked.
func TestListSnapshotsClusterList(t *testing.T) {
	s, root, org, first, second := newClusterListFixture(t)
	first.AddSnapshot(org.Team, testSnapshot("ckpt-a"))
	second.AddSnapshot(org.Team, testSnapshot("ckpt-b"))
	first.AddSnapshot(org.Team, testSnapshot("archive-sb-1"))

	list, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 2 || list.Data[0].Name != "ckpt-a" || list.Data[1].Name != "ckpt-b" {
		t.Fatalf("cluster list = %+v", list.Data)
	}
	for _, snapshot := range list.Data {
		if snapshot.Node != nil {
			t.Errorf("a cluster-list row names a node: %+v", snapshot)
		}
	}
	if len(list.PartialNodes) != 0 {
		t.Errorf("partial nodes = %v", list.PartialNodes)
	}
	if len(first.Tokens()) != 1 {
		t.Errorf("the cluster list minted %d tokens on node-a, want 1", len(first.Tokens()))
	}
	if len(second.Tokens()) != 0 {
		t.Errorf("the second node was asked too: %+v", second.Tokens())
	}

	// The summary groups them under a null node, as it does for archives.
	list, err = s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme", Summary: "include"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Summary.ByNode) != 1 || list.Summary.ByNode[0].Node != nil || list.Summary.ByNode[0].Count != 2 {
		t.Errorf("summary by node = %+v", list.Summary.ByNode)
	}
}

// TestListSnapshotsClusterListFallsBack covers one v0.7.11 node failing the
// list: the next one that runs v0.7.11 is asked.
func TestListSnapshotsClusterListFallsBack(t *testing.T) {
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	s, root, org, first, second := newClusterListFixture(t, WithClock(func() time.Time { return now }))
	second.AddSnapshot(org.Team, testSnapshot("ckpt-b"))

	// The first list mints the viewer token on the admin node; let the other
	// node accept it, as AerolVM replicates tokens.
	if _, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"}); err != nil {
		t.Fatal(err)
	}
	for _, token := range first.Tokens() {
		second.AcceptToken(token)
	}
	now = now.Add(31 * time.Second)
	first.FailNext("/v1/snapshots", 500, "", 1)

	list, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Data[0].Name != "ckpt-b" || list.Data[0].Node != nil {
		t.Errorf("fallback list = %+v", list.Data)
	}
	if len(list.PartialNodes) != 0 {
		t.Errorf("a node that answered through the next one is partial: %v", list.PartialNodes)
	}
}

// TestListSnapshotsClusterListPartial covers a partial page on a v0.7.11+
// region: it names the region, since a cluster row has no node.
func TestListSnapshotsClusterListPartial(t *testing.T) {
	s, root, org, first, _ := newClusterListFixture(t)
	first.AddSnapshot(org.Team, testSnapshot("ckpt-a"))
	first.SetSnapshotListPartial(true)

	list, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Data[0].Name != "ckpt-a" {
		t.Errorf("partial cluster list = %+v", list.Data)
	}
	if len(list.PartialNodes) != 1 || list.PartialNodes[0] != "eu-west" {
		t.Errorf("partial nodes = %v, want the region", list.PartialNodes)
	}
}

// TestDeleteSnapshotClusterList covers a v0.7.11+ delete: one node takes the
// delete and AerolVM routes it to the holder.
func TestDeleteSnapshotClusterList(t *testing.T) {
	s, root, org, first, second := newClusterListFixture(t)
	second.AddSnapshot(org.Team, testSnapshot("ckpt-b"))

	out, err := s.DeleteSnapshot(root, "ckpt-b", RegionScope{Org: "acme", Region: "eu-west"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Name != "ckpt-b" || out.Region != "eu-west" || out.Node != nil {
		t.Errorf("deleted snapshot = %+v", out)
	}
	if len(second.Snapshots(org.Team)) != 0 {
		t.Errorf("snapshot left on node-b = %+v", second.Snapshots(org.Team))
	}
	if len(first.Revoked()) == 0 {
		t.Error("the runner token was not revoked on the node that took the delete")
	}
	if list, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"}); err != nil || len(list.Data) != 0 {
		t.Errorf("list after delete = %+v, %v", list.Data, err)
	}
}

func TestDeleteSnapshotOnAnotherNode(t *testing.T) {
	s := newClusterService(t)
	createUser(t, s, "root@example.com", true)
	root := userCtx(t, s, "root@example.com")

	first := newClusterFake(t)
	second := newClusterFake(t)
	members := []aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: first.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: second.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	}
	first.SetMembers(members)
	second.SetMembers(members)
	addTestCluster(t, s, first, "eu-west")
	org, err := s.CreateOrganization(root, CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSubscription(root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	second.AddSnapshot(org.Team, testSnapshot("ckpt-b"))

	// The viewer token is minted on the admin node; let the other node see it.
	if _, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"}); err != nil {
		t.Fatal(err)
	}
	for _, token := range first.Tokens() {
		second.AcceptToken(token)
	}

	out, err := s.DeleteSnapshot(root, "ckpt-b", RegionScope{Org: "acme", Region: "eu-west"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Name != "ckpt-b" || out.Region != "eu-west" {
		t.Errorf("deleted snapshot = %+v", out)
	}
	if len(second.Snapshots(org.Team)) != 0 {
		t.Errorf("snapshot left on node-b = %+v", second.Snapshots(org.Team))
	}
	if len(second.Revoked()) == 0 {
		t.Error("the runner token was not revoked on the node that held the snapshot")
	}
}

// TestDeleteSnapshotEveryNodeHoldingIt covers a name recorded on more than one
// node: deleting only the first match leaves the other node's copy behind.
func TestDeleteSnapshotEveryNodeHoldingIt(t *testing.T) {
	s := newClusterService(t)
	createUser(t, s, "root@example.com", true)
	root := userCtx(t, s, "root@example.com")

	first := newClusterFake(t)
	second := newClusterFake(t)
	members := []aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: first.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: second.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	}
	first.SetMembers(members)
	second.SetMembers(members)
	addTestCluster(t, s, first, "eu-west")
	org, err := s.CreateOrganization(root, CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSubscription(root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	first.AddSnapshot(org.Team, testSnapshot("ckpt-b"))
	second.AddSnapshot(org.Team, testSnapshot("ckpt-b"))

	// The viewer token is minted on the admin node; let the other node see it.
	if _, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"}); err != nil {
		t.Fatal(err)
	}
	for _, token := range first.Tokens() {
		second.AcceptToken(token)
	}

	if _, err := s.DeleteSnapshot(root, "ckpt-b", RegionScope{Org: "acme", Region: "eu-west"}); err != nil {
		t.Fatal(err)
	}
	if len(first.Snapshots(org.Team)) != 0 {
		t.Errorf("snapshot left on node-a = %+v", first.Snapshots(org.Team))
	}
	if len(second.Snapshots(org.Team)) != 0 {
		t.Errorf("snapshot left on node-b = %+v", second.Snapshots(org.Team))
	}
}

// TestDeleteSnapshotRetriesFreshDeleteToken covers the node-local token write
// race: the node answers the mint before its own state machine has the token,
// so the first DELETE is a 401.
func TestDeleteSnapshotRetriesFreshDeleteToken(t *testing.T) {
	s := newClusterService(t)
	createUser(t, s, "root@example.com", true)
	root := userCtx(t, s, "root@example.com")

	first := newClusterFake(t)
	second := newClusterFake(t)
	members := []aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: first.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: second.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	}
	first.SetMembers(members)
	second.SetMembers(members)
	addTestCluster(t, s, first, "eu-west")
	org, err := s.CreateOrganization(root, CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSubscription(root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	second.AddSnapshot(org.Team, testSnapshot("ckpt-b"))

	if _, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"}); err != nil {
		t.Fatal(err)
	}
	for _, token := range first.Tokens() {
		second.AcceptToken(token)
	}
	second.FailNext("/v1/snapshots/ckpt-b", 401, "", 1)

	if _, err := s.DeleteSnapshot(root, "ckpt-b", RegionScope{Org: "acme", Region: "eu-west"}); err != nil {
		t.Fatal(err)
	}
	if len(second.Snapshots(org.Team)) != 0 {
		t.Errorf("snapshot left on node-b = %+v", second.Snapshots(org.Team))
	}
}

// TestDeleteSnapshotSucceedsWithAnUnreachableNode covers a node Lewbox keeps
// in its list (down, or removed from AerolVM but not yet removed by an
// operator): it must not block a delete that found the snapshot elsewhere.
func TestDeleteSnapshotSucceedsWithAnUnreachableNode(t *testing.T) {
	s := newClusterService(t)
	createUser(t, s, "root@example.com", true)
	root := userCtx(t, s, "root@example.com")

	first := newClusterFake(t)
	first.SetMembers([]aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: first.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: deadURL(t), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	})
	addTestCluster(t, s, first, "eu-west")
	org, err := s.CreateOrganization(root, CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSubscription(root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	first.AddSnapshot(org.Team, testSnapshot("ckpt-b"))

	if _, err := s.DeleteSnapshot(root, "ckpt-b", RegionScope{Org: "acme", Region: "eu-west"}); err != nil {
		t.Fatal(err)
	}
	if len(first.Snapshots(org.Team)) != 0 {
		t.Errorf("snapshot left on node-a = %+v", first.Snapshots(org.Team))
	}
}

// TestDeleteSnapshotMissingWithAnUnreachableNode covers the fail-closed half:
// with no match on any reachable node, a node that could not be checked means
// the snapshot may still exist, so the answer is 503 and names that node.
func TestDeleteSnapshotMissingWithAnUnreachableNode(t *testing.T) {
	s := newClusterService(t)
	createUser(t, s, "root@example.com", true)
	root := userCtx(t, s, "root@example.com")

	first := newClusterFake(t)
	first.SetMembers([]aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: first.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: deadURL(t), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	})
	addTestCluster(t, s, first, "eu-west")
	org, err := s.CreateOrganization(root, CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSubscription(root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	// Lewbox keeps a node that is down (commit 71f7d81); it is skipped for
	// the list, but still means the snapshot could be there.
	if _, err := s.database.ExecContext(context.Background(), `UPDATE nodes SET alive = 0 WHERE name = 'node-b'`); err != nil {
		t.Fatal(err)
	}

	_, err = s.DeleteSnapshot(root, "missing", RegionScope{Org: "acme", Region: "eu-west"})
	de := wantCode(t, err, CodeUnavailable)
	if !strings.Contains(de.Message, "node-b") {
		t.Errorf("the error does not name the node that was not checked: %q", de.Message)
	}
}

// TestDeleteSnapshotMissingEverywhereIsNotFound covers the third case: no
// match and every node answered is a plain 404.
func TestDeleteSnapshotMissingEverywhereIsNotFound(t *testing.T) {
	s := newClusterService(t)
	createUser(t, s, "root@example.com", true)
	root := userCtx(t, s, "root@example.com")

	first := newClusterFake(t)
	second := newClusterFake(t)
	members := []aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: first.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: second.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	}
	first.SetMembers(members)
	second.SetMembers(members)
	addTestCluster(t, s, first, "eu-west")
	org, err := s.CreateOrganization(root, CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSubscription(root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	// The viewer token is minted on the admin node; let the other node see it.
	if _, err := s.ListSnapshots(root, ListSnapshotsRequest{Org: "acme"}); err != nil {
		t.Fatal(err)
	}
	for _, token := range first.Tokens() {
		second.AcceptToken(token)
	}

	_, err = s.DeleteSnapshot(root, "missing", RegionScope{Org: "acme", Region: "eu-west"})
	wantCode(t, err, CodeNotFound)
}

// TestDeleteSnapshotDoesNotReportASurvivingCopy covers a delete that answers
// success without removing the record: the verification must refuse it.
func TestDeleteSnapshotDoesNotReportASurvivingCopy(t *testing.T) {
	f := newSandboxFixture(t)
	pointAtFake(t, f)
	f.fake.AddSnapshot(f.org.Team, testSnapshot("ckpt-a"))
	if _, err := f.s.ListSnapshots(f.root, ListSnapshotsRequest{Org: "acme"}); err != nil {
		t.Fatal(err)
	}
	// A 204 that never reaches the handler: the snapshot survives.
	f.fake.FailNext("/v1/snapshots/ckpt-a", 204, "", 1)

	_, err := f.s.DeleteSnapshot(f.root, "ckpt-a", RegionScope{Org: "acme", Region: "eu-west"})
	wantCode(t, err, CodeUnavailable)
	if len(f.fake.Snapshots(f.org.Team)) == 0 {
		t.Error("the delete reported success and the snapshot is gone; the test proved nothing")
	}
}

func TestDeleteSnapshot(t *testing.T) {
	f := newSandboxFixture(t)
	pointAtFake(t, f)
	f.fake.AddSnapshot(f.org.Team, testSnapshot("ckpt-a"))

	if _, err := f.s.DeleteSnapshot(f.viewer, "ckpt-a", RegionScope{Org: "acme", Region: "eu-west"}); err != nil {
		wantCode(t, err, CodeForbidden)
	}
	if _, err := f.s.DeleteSnapshot(f.outsider, "ckpt-a", RegionScope{Org: "acme", Region: "eu-west"}); err != nil {
		wantCode(t, err, CodeNotFound)
	}

	out, err := f.s.DeleteSnapshot(f.member, "ckpt-a", RegionScope{Org: "acme", Region: "eu-west"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Name != "ckpt-a" || out.Region != "eu-west" || out.SourceSandboxID != "sb-1" {
		t.Errorf("deleted snapshot = %+v", out)
	}
	if len(f.fake.Snapshots(f.org.Team)) != 0 {
		t.Errorf("snapshots left = %+v", f.fake.Snapshots(f.org.Team))
	}
	revoked := f.fake.Revoked()
	if len(revoked) == 0 {
		t.Fatal("the temporary token was not revoked")
	}
	runner := false
	for _, token := range f.fake.Tokens() {
		if token.Role == "runner" {
			runner = true
		}
	}
	if runner {
		t.Errorf("the runner token is still listed: %+v", f.fake.Tokens())
	}

	list, err := f.s.ListSnapshots(f.owner, ListSnapshotsRequest{Org: "acme"})
	if err != nil || len(list.Data) != 0 {
		t.Errorf("list after delete = %+v, %v", list.Data, err)
	}
	if _, err := f.s.DeleteSnapshot(f.owner, "ckpt-a", RegionScope{Org: "acme", Region: "eu-west"}); err != nil {
		wantCode(t, err, CodeNotFound)
	}
}

func TestListSnapshotsPartialRegion(t *testing.T) {
	f := newSandboxFixture(t)
	pointAtFake(t, f)
	f.fake.Stop()
	list, err := f.s.ListSnapshots(f.root, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatalf("an unreachable region failed the list: %v", err)
	}
	if len(list.PartialNodes) == 0 {
		t.Error("an unreachable region was not reported as partial")
	}
}

func TestSnapshotToken401Retries(t *testing.T) {
	first := newClusterFake(t)
	second := newClusterFake(t)
	client := aerolvm.New(first.URL(), first.AdminToken, aerolvm.WithRetry(0))
	token, err := client.CreateToken(context.Background(), aerolvm.CreateTokenRequest{
		Name: "viewer", Role: "viewer", Team: "lbx-test", ExpiresIn: "1h",
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		second.AcceptToken(token)
	}()
	s := newClusterService(t)
	if _, _, err := s.listNodeSnapshots(context.Background(), second.URL(), snapshotToken{value: token.Token, minted: s.now()}); err != nil {
		t.Fatalf("a fresh token's 401 was not retried: %v", err)
	}
}

func TestDeleteSnapshotUnreachableNodeIsNotNotFound(t *testing.T) {
	f := newSandboxFixture(t)
	pointAtFake(t, f)
	f.fake.AddSnapshot(f.org.Team, testSnapshot("ckpt-a"))
	if _, err := f.s.ListSnapshots(f.root, ListSnapshotsRequest{Org: "acme"}); err != nil {
		t.Fatal(err)
	}
	f.fake.Stop()
	_, err := f.s.DeleteSnapshot(f.root, "missing", RegionScope{Org: "acme", Region: "eu-west"})
	wantCode(t, err, CodeUnavailable)
}

func TestTempTokenNameFitsAerolVM(t *testing.T) {
	valid := regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	id := uuid.NewV7().String()
	now := time.Date(2026, 11, 12, 15, 0, 0, 123_000_000, time.UTC)
	for _, kind := range []string{"view", "del", "arch"} {
		if name := tempTokenName(kind, id, now); !valid.MatchString(name) {
			t.Errorf("tempTokenName(%q) = %q (%d chars), not a valid AerolVM token name", kind, name, len(name))
		}
	}
	if a, b := tempTokenName("arch", id, now), tempTokenName("arch", id, now); a == b {
		t.Errorf("two names minted in the same millisecond are both %q", a)
	}
	if old := fmt.Sprintf("lbx.view.%s.%d", id, now.UnixNano()); valid.MatchString(old) {
		t.Errorf("the old name %q should be too long; the check above proves nothing", old)
	}
}

func TestSnapshotsHideArchivedSandboxes(t *testing.T) {
	f := newSandboxFixture(t)
	pointAtFake(t, f)
	f.fake.AddSnapshot(f.org.Team, testSnapshot("archive-sb-1"))
	f.fake.AddSnapshot(f.org.Team, testSnapshot("ckpt-a"))

	list, err := f.s.ListSnapshots(f.owner, ListSnapshotsRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Data[0].Name != "ckpt-a" {
		t.Errorf("archives listed as snapshots: %+v", list.Data)
	}

	_, err = f.s.DeleteSnapshot(f.owner, "archive-sb-1", RegionScope{Org: "acme", Region: "eu-west"})
	de := wantCode(t, err, CodeInvalid)
	if !strings.Contains(de.Message, "archived sandbox") || !strings.Contains(de.Message, "archive API") {
		t.Errorf("delete archive snapshot = %q", de.Message)
	}
	if snapshots := f.fake.Snapshots(f.org.Team); len(snapshots) != 2 {
		t.Errorf("the refused delete removed a snapshot: %+v", snapshots)
	}
}
