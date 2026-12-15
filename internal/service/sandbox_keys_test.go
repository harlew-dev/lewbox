package service

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
	"github.com/harlew-dev/lewbox/internal/aerolvm/aerolvmtest"
	"github.com/harlew-dev/lewbox/internal/db"
)

type sandboxFixture struct {
	s                                            *Service
	fake                                         *aerolvmtest.Server
	org                                          Organization
	root, owner, admin, member, viewer, outsider context.Context
}

func newSandboxFixture(t *testing.T, extra ...Option) sandboxFixture {
	t.Helper()
	s := newClusterService(t, extra...)
	createUser(t, s, "root@example.com", true)
	for _, email := range []string{"owner@example.com", "admin@example.com", "member@example.com", "viewer@example.com", "outsider@example.com"} {
		createUser(t, s, email, false)
	}
	f := sandboxFixture{s: s, root: userCtx(t, s, "root@example.com")}
	org, err := s.CreateOrganization(f.root, CreateOrganizationRequest{Slug: "acme", Name: "Acme", Owner: "owner@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	f.org = org
	f.owner = userCtx(t, s, "owner@example.com")
	for email, role := range map[string]string{"admin@example.com": roleAdmin, "member@example.com": roleMember, "viewer@example.com": roleViewer} {
		if _, err := s.AddMember(f.owner, "acme", AddMemberRequest{Email: email, Role: role}); err != nil {
			t.Fatalf("add %s: %v", email, err)
		}
	}
	f.admin = userCtx(t, s, "admin@example.com")
	f.member = userCtx(t, s, "member@example.com")
	f.viewer = userCtx(t, s, "viewer@example.com")
	f.outsider = userCtx(t, s, "outsider@example.com")

	f.fake = newClusterFake(t)
	setMembers(f.fake, "node-a")
	addTestCluster(t, s, f.fake, "eu-west")
	if _, err := s.SetSubscription(f.root, org.Slug, "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	return f
}

func sandboxToken(fake *aerolvmtest.Server, value string) (aerolvm.Token, bool) {
	for _, token := range fake.Tokens() {
		if token.Token == value {
			return token, true
		}
	}
	return aerolvm.Token{}, false
}

func TestCreateSandboxKey(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	f := newSandboxFixture(t, WithClock(func() time.Time { return now }))
	s := f.s

	out, err := s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop", Region: "eu-west", ExpiresIn: "30d"})
	if err != nil {
		t.Fatal(err)
	}
	token, ok := sandboxToken(f.fake, out.Token)
	if !ok {
		t.Fatalf("upstream token %q not found in %+v", out.Token, f.fake.Tokens())
	}
	if token.Role != "runner" || token.Team != f.org.Team || token.Name != "lbx."+out.ID {
		t.Errorf("upstream token = %+v", token)
	}
	if token.ExpiresAt == nil {
		t.Error("upstream token never expires")
	}
	if out.Name != "laptop" || out.CreatedBy != "owner@example.com" || out.ExpiresAt == nil || !out.ExpiresAt.Equal(now.Add(30*24*time.Hour)) {
		t.Errorf("key = %+v", out.SandboxKey)
	}
	if out.TokenHint != "avm_…"+last4(token.Token) || strings.Contains(out.TokenHint, token.Token) {
		t.Errorf("token hint = %q", out.TokenHint)
	}
	if out.Region.Slug != "eu-west" || out.Region.EndpointURL != f.fake.URL() || out.Region.Runtime != "docker" || out.Region.Status != "ready" {
		t.Errorf("region = %+v", out.Region)
	}
	if out.Env["SB_API_URL"] != f.fake.URL() || out.Env["SB_API_TOKEN"] != token.Token {
		t.Errorf("env = %+v", out.Env)
	}
	if out.E2BEnv["E2B_API_URL"] != f.fake.URL()+"/e2b" || out.E2BEnv["E2B_SANDBOX_URL"] != f.fake.URL()+"/e2b/runtime" || out.E2BEnv["E2B_API_KEY"] != token.Token {
		t.Errorf("e2b env = %+v", out.E2BEnv)
	}
	row, err := s.q.GetSandboxKeyByID(context.Background(), db.GetSandboxKeyByIDParams{OrgID: f.org.ID, ID: out.ID})
	if err != nil || row.SandboxKey.UpstreamID != token.ID || row.SandboxKey.Last4 != last4(token.Token) {
		t.Fatalf("stored key = %+v, %v", row, err)
	}

	// A live name is unique; the token minted for the failed second key is gone.
	before := len(f.fake.Tokens())
	_, err = s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"})
	wantCode(t, err, CodeConflict)
	if len(f.fake.Tokens()) != before {
		t.Errorf("a conflicting key left its token upstream: %+v", f.fake.Tokens())
	}
}

func TestCreateSandboxKeyNeverExpires(t *testing.T) {
	f := newSandboxFixture(t)
	out, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "forever", ExpiresIn: "never"})
	if err != nil {
		t.Fatal(err)
	}
	if out.ExpiresAt != nil || out.Expired {
		t.Errorf("key = %+v", out.SandboxKey)
	}
	token, ok := sandboxToken(f.fake, out.Token)
	if !ok || token.ExpiresAt == nil || !token.ExpiresAt.After(time.Now().Add(30000*24*time.Hour)) {
		t.Errorf("upstream token = %+v", token)
	}
}

func TestSandboxKeyRegionDefault(t *testing.T) {
	f := newSandboxFixture(t)

	out, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "default"})
	if err != nil || out.Region.Slug != "eu-west" {
		t.Fatalf("default region key = %+v, %v", out, err)
	}

	second := newClusterFake(t)
	setMembers(second, "node-b")
	addTestCluster(t, f.s, second, "us-east")
	// A region the workspace is not in is refused.
	_, err = f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "two", Region: "us-east"})
	se := wantCode(t, err, CodeNotFound)
	if !strings.Contains(se.Message, "region") {
		t.Errorf("message = %q", se.Message)
	}

	// A workspace with no region gets 412, and its region is the default once
	// the operator assigns one.
	if _, err := f.s.CreateOrganization(f.root, CreateOrganizationRequest{Slug: "solo", Name: "Solo", Owner: "owner@example.com"}); err != nil {
		t.Fatal(err)
	}
	_, err = f.s.CreateSandboxKey(f.owner, "solo", CreateSandboxKeyRequest{Name: "none"})
	se = wantCode(t, err, CodeConflict)
	if !strings.Contains(se.Message, "not in a region") {
		t.Errorf("message = %q", se.Message)
	}
	if _, err := f.s.SetSubscription(f.root, "solo", "us-east", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	if out, err := f.s.CreateSandboxKey(f.owner, "solo", CreateSandboxKeyRequest{Name: "chosen"}); err != nil || out.Region.Slug != "us-east" {
		t.Errorf("default region key = %+v, %v", out, err)
	}
}

func TestSandboxKeyLifetimeCap(t *testing.T) {
	f := newSandboxFixture(t)
	f.fake.SetTokenTTLCap(365 * 24 * time.Hour)
	before := len(f.fake.Tokens())
	_, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "forever", ExpiresIn: "never"})
	se := wantCode(t, err, CodeInvalid)
	if !strings.Contains(se.Message, "choose a shorter expiry") || strings.Contains(se.Message, "SB_TOKEN_MAX_TTL") {
		t.Errorf("customer message = %q", se.Message)
	}
	if len(f.fake.Tokens()) != before {
		t.Error("a refused lifetime left a token upstream")
	}
	_, err = f.s.CreateSandboxKey(f.root, "acme", CreateSandboxKeyRequest{Name: "forever", ExpiresIn: "never"})
	se = wantCode(t, err, CodeInvalid)
	if !strings.Contains(se.Message, "SB_TOKEN_MAX_TTL") {
		t.Errorf("admin message = %q", se.Message)
	}
}

func TestSandboxKeyOrganizationStatus(t *testing.T) {
	f := newSandboxFixture(t)

	suspended := orgSuspended
	if _, err := f.s.UpdateOrganization(f.root, "acme", UpdateOrganizationRequest{Status: &suspended}); err != nil {
		t.Fatal(err)
	}
	before := len(f.fake.Tokens())
	_, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "blocked"})
	se := wantCode(t, err, CodeForbidden)
	if !strings.Contains(se.Message, "suspended") {
		t.Errorf("message = %q", se.Message)
	}
	if len(f.fake.Tokens()) != before {
		t.Error("a suspended organization minted a token")
	}

	// A pending sign-up gets its own organization.
	setSignup(t, f.s, signupApproval)
	token, _, err := f.s.Signup(context.Background(), SignupRequest{Email: "waiting@example.com", Password: testPassword})
	if err != nil {
		t.Fatal(err)
	}
	p, err := f.s.Authenticate(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	pendingCtx := WithPrincipal(context.Background(), p)
	pending, err := f.s.CreateOrganization(pendingCtx, CreateOrganizationRequest{Slug: "waiting", Name: "Waiting"})
	if err != nil || pending.Status != orgPending {
		t.Fatalf("pending workspace = %+v, %v", pending, err)
	}
	_, err = f.s.CreateSandboxKey(pendingCtx, pending.Slug, CreateSandboxKeyRequest{Name: "waiting"})
	se = wantCode(t, err, CodeForbidden)
	if !strings.Contains(se.Message, "waiting for approval") {
		t.Errorf("message = %q", se.Message)
	}
}

func TestSandboxKeyAccess(t *testing.T) {
	f := newSandboxFixture(t)
	s := f.s

	if _, err := s.ListSandboxKeys(f.viewer, ListSandboxKeysRequest{Org: "acme"}); err != nil {
		t.Errorf("viewer list: %v", err)
	}
	_, err := s.CreateSandboxKey(f.viewer, "acme", CreateSandboxKeyRequest{Name: "no"})
	wantCode(t, err, CodeForbidden)
	_, err = s.RevokeSandboxKey(f.viewer, "acme", "no")
	wantCode(t, err, CodeForbidden)

	// A member creates its own key and may not revoke someone else's.
	if _, err := s.CreateSandboxKey(f.member, "acme", CreateSandboxKeyRequest{Name: "mine"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "shared"}); err != nil {
		t.Fatal(err)
	}
	_, err = s.RevokeSandboxKey(f.member, "acme", "shared")
	wantCode(t, err, CodeForbidden)
	if _, err := s.RevokeSandboxKey(f.member, "acme", "mine"); err != nil {
		t.Fatalf("member revokes its own key: %v", err)
	}

	// The organization's API key uses the same routes.
	key, err := s.CreateAdminKey(f.owner, "acme", CreateAdminKeyRequest{Name: "backend", CurrentPassword: testPassword})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Authenticate(context.Background(), key.Token)
	if err != nil {
		t.Fatal(err)
	}
	keyCtx := WithPrincipal(context.Background(), p)
	if _, err := s.CreateSandboxKey(keyCtx, "acme", CreateSandboxKeyRequest{Name: "agent"}); err != nil {
		t.Fatalf("admin key creates a sandbox key: %v", err)
	}
	if list, err := s.ListSandboxKeys(keyCtx, ListSandboxKeysRequest{Org: "acme"}); err != nil || len(list.Data) != 3 {
		t.Fatalf("admin key lists sandbox keys = %+v, %v", list, err)
	}
	if _, err := s.RevokeSandboxKey(keyCtx, "acme", "shared"); err != nil {
		t.Fatalf("admin key revokes a sandbox key: %v", err)
	}
}

func TestSandboxKeyListOrder(t *testing.T) {
	f := newSandboxFixture(t)
	for _, name := range []string{"first", "second"} {
		if _, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.s.RevokeSandboxKey(f.owner, "acme", "first"); err != nil {
		t.Fatal(err)
	}
	list, err := f.s.ListSandboxKeys(f.viewer, ListSandboxKeysRequest{Org: "acme"})
	if err != nil || len(list.Data) != 2 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if list.Data[0].Name != "second" || list.Data[0].RevokedAt != nil || list.Data[1].Name != "first" || list.Data[1].RevokedAt == nil {
		t.Errorf("order = %+v", list.Data)
	}
}

func TestSandboxKeyUpstreamFailure(t *testing.T) {
	f := newSandboxFixture(t)
	f.fake.FailNext("/v1/tokens", 500, `{"error":"boom"}`, 1)
	before := len(f.fake.Tokens())
	_, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"})
	wantCode(t, err, CodeUnavailable)
	if len(f.fake.Tokens()) != before {
		t.Errorf("failed mint left a token: %+v", f.fake.Tokens())
	}
	list, err := f.s.ListSandboxKeys(f.owner, ListSandboxKeysRequest{Org: "acme"})
	if err != nil || len(list.Data) != 0 {
		t.Errorf("list after failure = %+v, %v", list, err)
	}
}

func TestSandboxKeyRevokeFailureKeepsItLive(t *testing.T) {
	f := newSandboxFixture(t)
	if _, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"}); err != nil {
		t.Fatal(err)
	}
	f.fake.Stop()
	_, err := f.s.RevokeSandboxKey(f.owner, "acme", "laptop")
	wantCode(t, err, CodeUnavailable)
	list, err := f.s.ListSandboxKeys(f.owner, ListSandboxKeysRequest{Org: "acme"})
	if err != nil || len(list.Data) != 1 || list.Data[0].RevokedAt != nil {
		t.Fatalf("key after failed revoke = %+v, %v", list, err)
	}
}

func TestSandboxKeyRecoversFrom503Then409(t *testing.T) {
	original := sandboxKeyID
	t.Cleanup(func() { sandboxKeyID = original })
	const id = "0192f0c4-a3b2-7c6d-8e9f-0a1b2c3d4e5f"
	sandboxKeyID = func() string { return id }

	f := newSandboxFixture(t, WithAerolVMOptions(
		aerolvm.WithRetry(time.Second),
		aerolvm.WithSleep(func(time.Duration) {}),
	))
	client := aerolvm.New(f.fake.URL(), f.fake.AdminToken, aerolvm.WithRetry(0))
	seeded, err := client.CreateToken(context.Background(), aerolvm.CreateTokenRequest{
		Name: "lbx." + id, Role: "runner", Team: f.org.Team, ExpiresIn: "90d",
	})
	if err != nil {
		t.Fatal(err)
	}
	f.fake.FailNext("/v1/tokens", 503, `{"error":"no raft leader"}`, 1)

	out, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"})
	if err != nil {
		t.Fatalf("create after 503 then 409: %v", err)
	}
	found := false
	for _, revoked := range f.fake.Revoked() {
		if revoked == seeded.ID {
			found = true
		}
	}
	if !found {
		t.Errorf("revoked = %v, want the seeded %s", f.fake.Revoked(), seeded.ID)
	}
	if out.Token == seeded.Token {
		t.Error("the stale token was returned")
	}
	if tokens := f.fake.Tokens(); len(tokens) != 1 || tokens[0].Token != out.Token {
		t.Errorf("tokens after recovery = %+v", tokens)
	}
}

func TestRemoveClusterRevokesSandboxKeys(t *testing.T) {
	f := newSandboxFixture(t)
	out, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"})
	if err != nil {
		t.Fatal(err)
	}
	upstream, ok := sandboxToken(f.fake, out.Token)
	if !ok {
		t.Fatal("upstream token not found")
	}
	if _, err := f.s.RemoveCluster(f.root, "eu-west", false); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, revoked := range f.fake.Revoked() {
		if revoked == upstream.ID {
			found = true
		}
	}
	if !found {
		t.Errorf("revoked = %v, want %s", f.fake.Revoked(), upstream.ID)
	}
	list, err := f.s.ListSandboxKeys(f.owner, ListSandboxKeysRequest{Org: "acme"})
	if err != nil || len(list.Data) != 0 {
		t.Errorf("keys after cluster removal = %+v, %v", list, err)
	}
}

func TestSandboxKeyAnotherOrganization(t *testing.T) {
	f := newSandboxFixture(t)
	if _, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CreateOrganization(f.root, CreateOrganizationRequest{Slug: "other", Owner: "outsider@example.com"}); err != nil {
		t.Fatal(err)
	}
	_, err := f.s.ListSandboxKeys(f.outsider, ListSandboxKeysRequest{Org: "acme"})
	wantCode(t, err, CodeNotFound)
	_, err = f.s.RevokeSandboxKey(f.outsider, "acme", "laptop")
	wantCode(t, err, CodeNotFound)
}

func TestSandboxKeyErrorsDoNotLeakTheRegionURL(t *testing.T) {
	f := newSandboxFixture(t)
	f.fake.Stop()
	_, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"})
	se := wantCode(t, err, CodeUnavailable)
	if strings.Contains(se.Message, f.fake.URL()) || !strings.Contains(se.Message, "region") {
		t.Errorf("customer message = %q", se.Message)
	}

	// Instance admins get the detail.
	_, err = f.s.CreateSandboxKey(f.root, "acme", CreateSandboxKeyRequest{Name: "laptop"})
	se = wantCode(t, err, CodeUnavailable)
	if !strings.Contains(se.Message, "eu-west") {
		t.Errorf("admin message = %q", se.Message)
	}
}

func TestSandboxKeyKeepsAerolVM4xxText(t *testing.T) {
	f := newSandboxFixture(t)
	f.fake.FailNext("/v1/tokens", http.StatusTooManyRequests, `{"error":"slow down"}`, 1)
	_, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop", ExpiresIn: "30d"})
	se := wantCode(t, err, CodeUnavailable)
	if !strings.Contains(se.Message, "slow down") || strings.Contains(se.Message, "SB_TOKEN_MAX_TTL") {
		t.Errorf("message = %q", se.Message)
	}
	if strings.Contains(se.Message, f.fake.URL()) {
		t.Errorf("message contains the region URL: %q", se.Message)
	}
}

func TestSandboxLifetimeIsCanonical(t *testing.T) {
	for _, tc := range []struct {
		raw       string
		stored    time.Duration
		upstream  string
		requested time.Duration
	}{
		{"", defaultSandboxKeyLifetime, "2160h", defaultSandboxKeyLifetime},
		{"90m", 90 * time.Minute, "2h", 90 * time.Minute},
		{"30d", 30 * 24 * time.Hour, "720h", 30 * 24 * time.Hour},
		{"never", 0, "36500d", 36500 * 24 * time.Hour},
	} {
		stored, upstream, requested, err := sandboxLifetime(tc.raw)
		if err != nil {
			t.Fatalf("%q: %v", tc.raw, err)
		}
		if stored != tc.stored || upstream != tc.upstream || requested != tc.requested {
			t.Errorf("%q = %v, %q, %v; want %v, %q, %v", tc.raw, stored, upstream, requested, tc.stored, tc.upstream, tc.requested)
		}
	}
}

func TestRemoveClusterFailsClosedOnLiveKeys(t *testing.T) {
	f := newSandboxFixture(t)
	if _, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"}); err != nil {
		t.Fatal(err)
	}
	f.fake.Stop()
	_, err := f.s.RemoveCluster(f.root, "eu-west", false)
	se := wantCode(t, err, CodeUnavailable)
	if !strings.Contains(se.Message, "could not revoke") || !strings.Contains(se.Message, "force") {
		t.Errorf("message = %q", se.Message)
	}
	if _, err := f.s.GetCluster(f.root, "eu-west"); err != nil {
		t.Errorf("the cluster was removed anyway: %v", err)
	}
	if _, err := f.s.RemoveCluster(f.root, "eu-west", true); err != nil {
		t.Errorf("forced removal: %v", err)
	}
}

func TestSandboxKeyCreatorIsHidden(t *testing.T) {
	f := newSandboxFixture(t)
	out, err := f.s.CreateSandboxKey(f.root, "acme", CreateSandboxKeyRequest{Name: "ops"})
	if err != nil {
		t.Fatal(err)
	}
	if out.CreatedBy != "root@example.com" {
		t.Errorf("instance admin sees its own address: %q", out.CreatedBy)
	}
	if _, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "mine"}); err != nil {
		t.Fatal(err)
	}
	list, err := f.s.ListSandboxKeys(f.owner, ListSandboxKeysRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range list.Data {
		want := "owner@example.com"
		if key.Name == "ops" {
			want = "operator"
		}
		if key.CreatedBy != want {
			t.Errorf("key %q created_by = %q, want %q", key.Name, key.CreatedBy, want)
		}
	}
}

func TestCreateSandboxKeyWaitsForQuota(t *testing.T) {
	f := newSandboxFixture(t)
	cluster, err := f.s.q.GetClusterBySlug(context.Background(), "eu-west")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.s.q.UpsertQuotaState(context.Background(), db.UpsertQuotaStateParams{
		OrgID: f.org.ID, ClusterID: cluster.ID, Quota: `{"max_sandboxes":2}`,
		PushedAt: f.s.now(), Error: "boom",
	}); err != nil {
		t.Fatal(err)
	}
	_, err = f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"})
	se := wantCode(t, err, CodeConflict)
	if !strings.Contains(se.Message, "still being set up") {
		t.Errorf("message = %q", se.Message)
	}
	// A successful push unblocks it.
	if _, err := f.s.SetSubscription(f.root, "acme", "eu-west", SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "laptop"}); err != nil {
		t.Fatalf("create after a successful push: %v", err)
	}
}

func TestLeavingMemberKeysAreRevoked(t *testing.T) {
	f := newSandboxFixture(t)
	mine, err := f.s.CreateSandboxKey(f.member, "acme", CreateSandboxKeyRequest{Name: "mine"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CreateSandboxKey(f.owner, "acme", CreateSandboxKeyRequest{Name: "theirs"}); err != nil {
		t.Fatal(err)
	}
	upstream, ok := sandboxToken(f.fake, mine.Token)
	if !ok {
		t.Fatal("upstream token not found")
	}
	if _, err := f.s.RemoveMember(f.owner, "acme", "member@example.com"); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, revoked := range f.fake.Revoked() {
		found = found || revoked == upstream.ID
	}
	if !found {
		t.Errorf("revoked = %v, want the member's key", f.fake.Revoked())
	}
	keys, err := f.s.ListSandboxKeys(f.owner, ListSandboxKeysRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys.Data {
		if (key.Name == "mine") != (key.RevokedAt != nil) {
			t.Errorf("key %q revoked_at = %v", key.Name, key.RevokedAt)
		}
	}
}

func TestMemberChangeFailsClosedWhenKeysCannotBeRevoked(t *testing.T) {
	f := newSandboxFixture(t)
	if _, err := f.s.CreateSandboxKey(f.member, "acme", CreateSandboxKeyRequest{Name: "mine"}); err != nil {
		t.Fatal(err)
	}
	f.fake.Stop()
	if _, err := f.s.RemoveMember(f.owner, "acme", "member@example.com"); err == nil {
		t.Fatal("the member was removed without revoking the key")
	} else {
		wantCode(t, err, CodeUnavailable)
	}
	members, err := f.s.ListMembers(f.owner, ListMembersRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(members.Data) != 4 {
		t.Errorf("members after a refused change = %+v", members.Data)
	}
}

func TestViewerChangeRevokesKeys(t *testing.T) {
	f := newSandboxFixture(t)
	mine, err := f.s.CreateSandboxKey(f.member, "acme", CreateSandboxKeyRequest{Name: "mine"})
	if err != nil {
		t.Fatal(err)
	}
	upstream, _ := sandboxToken(f.fake, mine.Token)
	if _, err := f.s.SetMemberRole(f.owner, "acme", "member@example.com", SetMemberRoleRequest{Role: roleViewer}); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, revoked := range f.fake.Revoked() {
		found = found || revoked == upstream.ID
	}
	if !found {
		t.Errorf("revoked = %v, want the member's key", f.fake.Revoked())
	}
}

func TestAccountChangesRevokeKeysEverywhere(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(f sandboxFixture) error
	}{
		{"disable", func(f sandboxFixture) error {
			_, err := f.s.SetUserDisabled(f.root, "member@example.com", true)
			return err
		}},
		{"delete", func(f sandboxFixture) error {
			_, err := f.s.RemoveUser(f.root, "member@example.com")
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSandboxFixture(t)
			mine, err := f.s.CreateSandboxKey(f.member, "acme", CreateSandboxKeyRequest{Name: "mine"})
			if err != nil {
				t.Fatal(err)
			}
			upstream, _ := sandboxToken(f.fake, mine.Token)
			if err := tc.call(f); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, revoked := range f.fake.Revoked() {
				found = found || revoked == upstream.ID
			}
			if !found {
				t.Errorf("revoked = %v, want the account's key", f.fake.Revoked())
			}
		})
	}
}

func TestCreateSandboxKeyLocalSetup(t *testing.T) {
	s := newClusterService(t)
	fake := newClusterFake(t)
	setMembers(fake, "node-a")
	addTestCluster(t, s, fake, "eu-west")

	out, err := s.CreateSandboxKey(localCtx(), "", CreateSandboxKeyRequest{Name: "first", ExpiresIn: "1h"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Setup == nil || out.Setup.Workspace != "default" || out.Setup.Plan != "default" || out.Setup.Region != "eu-west" || !out.Setup.PlanCreated {
		t.Fatalf("setup = %+v", out.Setup)
	}
	if out.Region.Slug != "eu-west" || out.Env["SB_API_URL"] != fake.URL() {
		t.Errorf("key region = %+v", out.Region)
	}
	org, err := s.GetOrganization(localCtx(), "default")
	if err != nil {
		t.Fatalf("default workspace: %v", err)
	}
	if org.Region == nil || org.Region.Plan.Slug != "default" {
		t.Errorf("default workspace region = %+v", org.Region)
	}
	plan, err := s.queries(context.Background()).GetPlanBySlug(context.Background(), "default")
	if err != nil || plan.MaxSandboxes.Valid || plan.MaxVcpus.Valid || plan.MaxMemoryMb.Valid {
		t.Errorf("default plan = %+v, %v", plan, err)
	}

	// Once a workspace exists the shortcut is over: a call with no workspace
	// keeps the existing error.
	_, err = s.CreateSandboxKey(localCtx(), "", CreateSandboxKeyRequest{Name: "second"})
	if se := wantCode(t, err, CodeBadRequest); !strings.Contains(se.Message, "choose a workspace") {
		t.Errorf("second key error = %q", se.Message)
	}
}

func TestCreateSandboxKeyLocalSetupReusesExistingPlan(t *testing.T) {
	s := newClusterService(t)
	fake := newClusterFake(t)
	setMembers(fake, "node-a")
	addTestCluster(t, s, fake, "eu-west")
	three := int64(3)
	if _, err := s.CreatePlan(localCtx(), CreatePlanRequest{Slug: "default", Name: "Mine", MaxSandboxes: &three}); err != nil {
		t.Fatal(err)
	}

	out, err := s.CreateSandboxKey(localCtx(), "", CreateSandboxKeyRequest{Name: "first"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Setup == nil || out.Setup.Plan != "default" || out.Setup.PlanCreated {
		t.Fatalf("setup = %+v, want the existing plan reused", out.Setup)
	}
	plan, err := s.queries(context.Background()).GetPlanBySlug(context.Background(), "default")
	if err != nil || !plan.MaxSandboxes.Valid || plan.MaxSandboxes.Int64 != 3 || plan.Name != "Mine" {
		t.Errorf("existing plan changed: %+v, %v", plan, err)
	}
}

func TestCreateSandboxKeyLocalSetupNeedsOneRegion(t *testing.T) {
	s := newClusterService(t)
	_, err := s.CreateSandboxKey(localCtx(), "", CreateSandboxKeyRequest{Name: "first"})
	if se := wantCode(t, err, CodeBadRequest); !strings.Contains(se.Message, "choose a workspace") {
		t.Errorf("no region error = %q", se.Message)
	}
	if plans, err := s.ListPlans(localCtx()); err != nil {
		t.Fatal(err)
	} else {
		for _, plan := range plans.Data {
			if plan.Slug == "default" {
				t.Error("a refused key create made a plan")
			}
		}
	}

	first := newClusterFake(t)
	setMembers(first, "node-a")
	addTestCluster(t, s, first, "eu-west")
	second := newClusterFake(t)
	setMembers(second, "node-b")
	addTestCluster(t, s, second, "us-east")
	if _, err := s.CreateSandboxKey(localCtx(), "", CreateSandboxKeyRequest{Name: "first"}); err == nil {
		t.Fatal("a key was created with two regions")
	}
}

func TestCreateSandboxKeyRemoteNeverSetsUpAWorkspace(t *testing.T) {
	s := newClusterService(t)
	fake := newClusterFake(t)
	setMembers(fake, "node-a")
	addTestCluster(t, s, fake, "eu-west")
	createUser(t, s, "root@example.com", true)

	_, err := s.CreateSandboxKey(userCtx(t, s, "root@example.com"), "", CreateSandboxKeyRequest{Name: "first"})
	if se := wantCode(t, err, CodeBadRequest); !strings.Contains(se.Message, "choose a workspace") {
		t.Errorf("remote error = %q", se.Message)
	}
	orgs, err := s.queries(context.Background()).ListOrganizations(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(orgs) != 0 {
		t.Errorf("a remote caller created workspaces: %+v", orgs)
	}
}

func TestNewWorkspacePushesDefaultQuota(t *testing.T) {
	f := newSandboxFixture(t)
	setSignup(t, f.s, signupOpen)
	plan, region := "free", "eu-west"
	if _, err := f.s.UpdateSettings(localCtx(), UpdateSettingsRequest{DefaultPlan: &plan, DefaultRegion: &region}); err != nil {
		t.Fatal(err)
	}
	token, _, err := f.s.Signup(context.Background(), SignupRequest{Email: "new@example.com", Password: testPassword})
	if err != nil {
		t.Fatal(err)
	}
	p, err := f.s.Authenticate(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithPrincipal(context.Background(), p)
	org, err := f.s.CreateOrganization(ctx, CreateOrganizationRequest{Name: "New Co"})
	if err != nil {
		t.Fatal(err)
	}
	adminOrg, err := f.s.GetOrganization(localCtx(), org.Slug)
	if err != nil {
		t.Fatal(err)
	}
	pushes := f.fake.QuotaPushes(adminOrg.Team)
	if len(pushes) != 1 || pushes[0].MaxSandboxes != 2 || pushes[0].MaxCPU != 2 || pushes[0].MaxMemoryMB != 4096 {
		t.Fatalf("new workspace quota pushes = %+v", pushes)
	}
	if _, err := f.s.CreateSandboxKey(ctx, org.Slug, CreateSandboxKeyRequest{Name: "first"}); err != nil {
		t.Fatalf("key right after creating the workspace: %v", err)
	}
}
