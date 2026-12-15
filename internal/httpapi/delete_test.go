package httpapi_test

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
	"github.com/harlew-dev/lewbox/internal/aerolvm/aerolvmtest"
	"github.com/harlew-dev/lewbox/internal/dns/cloudflaretest"
	"github.com/harlew-dev/lewbox/internal/objstore/objstoretest"
	"github.com/harlew-dev/lewbox/internal/secrets"
	"github.com/harlew-dev/lewbox/internal/service"
)

// TestDeleteRoutesAnswerNoContent checks every DELETE route answers 204 with
// no body and no Content-Type.
func TestDeleteRoutesAnswerNoContent(t *testing.T) {
	cf := cloudflaretest.New(t)
	cf.Token = "cf_delete_token"
	cf.AddZone("example.com")
	bucket := objstoretest.New(t)
	bucket.AddBucket("assets")
	keyring, err := secrets.LoadOrCreate(filepath.Join(t.TempDir(), "keyring.key"))
	if err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t,
		service.WithKeyring(keyring),
		service.WithCloudflareURL(cf.URL),
		service.WithAerolVMOptions(aerolvm.WithRetry(0)),
	)
	ctx := service.WithPrincipal(context.Background(), service.LocalPrincipal())

	fake := aerolvmtest.New(t)
	const clusterToken = "avm_admin_delete_test"
	fake.AdminToken = clusterToken
	fake.SetMembers([]aerolvm.Member{{
		NodeID: "node-a", NodeName: "node-a", APIURL: fake.URL(), Alive: true,
		Role: "mixed", Version: "v0.7.0",
		Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}},
	}})
	cluster, err := ts.svc.AddCluster(ctx, service.AddClusterRequest{
		Slug: "eu-west", Name: "EU West", AdminURL: fake.URL(), EndpointURL: fake.URL(),
		Runtime: "docker", AdminToken: clusterToken,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.CreatePlan(ctx, service.CreatePlanRequest{Slug: "gone"}); err != nil {
		t.Fatal(err)
	}
	org, err := ts.svc.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "other", Name: "Other"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.SetSubscription(ctx, "acme", "eu-west", service.SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	for _, email := range []string{"victim@example.com", "enable@example.com", "member@example.com"} {
		if _, err := ts.svc.CreateUser(ctx, service.CreateUserRequest{Email: email, Password: "member-password-1"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ts.svc.SetUserDisabled(ctx, "enable@example.com", true); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.AddMember(ctx, "acme", service.AddMemberRequest{Email: "member@example.com", Role: "viewer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.CreateAccessToken(ctx, service.CreateAccessTokenRequest{Name: "gone-token", User: adminEmail}); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.CreateAdminKey(ctx, "acme", service.CreateAdminKeyRequest{Name: "gone-admin-key", ExpiresIn: "30d"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.CreateSandboxKey(ctx, "acme", service.CreateSandboxKeyRequest{Name: "gone-sandbox-key", Region: "eu-west"}); err != nil {
		t.Fatal(err)
	}
	link, err := ts.svc.CreateSetupLink(ctx, service.CreateSetupLinkRequest{Plan: "free", Region: "eu-west"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.CreateDNSProfile(ctx, service.CreateDNSProfileRequest{
		Name: "gone-dns", Zone: "example.com", APIToken: cf.Token,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.CreateStorageProfile(ctx, service.CreateStorageProfileRequest{
		Name: "gone-storage", Endpoint: bucket.URL, Region: "us-east-1", Bucket: "assets",
		AccessKeyID: bucket.AccessKeyID, SecretAccessKey: bucket.SecretAccessKey,
	}); err != nil {
		t.Fatal(err)
	}
	archiveProfile, err := ts.svc.CreateStorageProfile(ctx, service.CreateStorageProfileRequest{
		Name: "archive-storage", Endpoint: bucket.URL, Region: "us-east-1", Bucket: "assets",
		AccessKeyID: bucket.AccessKeyID, SecretAccessKey: bucket.SecretAccessKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ts.conn.ExecContext(ctx,
		`UPDATE clusters SET storage_profile_id = ? WHERE id = ?`, archiveProfile.ID, cluster.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.AddNode(ctx, service.AddNodeRequest{
		Name: "gone-node", URL: "https://gone.example:8443/",
	}); err != nil {
		t.Fatal(err)
	}
	fake.AddSandbox(org.Team, aerolvm.Sandbox{
		ID: "sb-1", Name: "box", Image: "ubuntu:22.04", Status: "started", Runtime: "docker",
		CPU: 1, MemoryMB: 512, DiskGB: 10, CreatedAt: time.Now().UTC().Truncate(time.Second),
	})
	if err := ts.svc.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	fake.AddSnapshot(org.Team, aerolvm.Snapshot{
		Name: "ckpt-1", Image: "ubuntu:22.04", SourceSandboxID: "sb-1",
		CPU: 1, MemoryMB: 512, DiskGB: 10, PushState: "active",
		CreatedAt: time.Now().UTC().Truncate(time.Second),
	})
	archiveID := uuid.NewV7().String()
	now := time.Now().UTC().Truncate(time.Millisecond)
	ref := "127.0.0.1:5000/cluster/" + cluster.ID + "/snapshots/tenant-x/archive-sb-1:latest"
	if _, err := ts.conn.ExecContext(ctx,
		`INSERT INTO archives (id, org_id, cluster_id, sandbox_id, sandbox_name, image,
		                       runtime, cpu, memory_mb, disk_gb, tags, snapshot_name,
		                       registry_ref, status, created_at, archived_at)
		 VALUES (?, ?, ?, ?, 'box', 'ubuntu:22.04', 'docker', 2, 1024, 20, '{"app":"demo"}',
		         ?, ?, 'archived', ?, ?)`,
		archiveID, org.ID, cluster.ID, "sb-1", "archive-sb-1", ref, now, now); err != nil {
		t.Fatal(err)
	}

	token := ts.bearer(t)

	// Another workspace's key is still the ordinary 404 with the nested body.
	t.Run("cross-workspace delete is not_found", func(t *testing.T) {
		res, body := ts.do("DELETE", "/v0/organizations/other/sandbox-keys/gone-sandbox-key", "", map[string]string{
			"Authorization": "Bearer " + token,
		})
		if res.StatusCode != http.StatusNotFound || !strings.Contains(body, `"code":"not_found"`) {
			t.Errorf("status %d body %s, want 404 not_found", res.StatusCode, body)
		}
	})

	cases := []struct {
		name string
		path string
	}{
		{"setup link", "/v0/setup-links/" + link.ID},
		{"access token", "/v0/access-tokens/gone-token"},
		{"user", "/v0/users/victim@example.com"},
		{"user suspension", "/v0/users/enable@example.com/suspension"},
		{"node", "/v0/nodes/gone-node"},
		{"plan", "/v0/plans/gone"},
		{"dns profile", "/v0/dns-profiles/gone-dns"},
		{"storage profile", "/v0/storage-profiles/gone-storage"},
		{"member", "/v0/organizations/acme/members/member@example.com"},
		{"admin key", "/v0/organizations/acme/admin-keys/gone-admin-key"},
		{"sandbox key", "/v0/organizations/acme/sandbox-keys/gone-sandbox-key"},
		{"sandbox", "/v0/organizations/acme/sandboxes/sb-1?region=eu-west"},
		{"snapshot", "/v0/organizations/acme/snapshots/ckpt-1?region=eu-west"},
		{"archive", "/v0/organizations/acme/archives/" + archiveID},
		{"subscription", "/v0/organizations/acme/subscriptions/eu-west?force=false"},
		{"cluster", "/v0/clusters/eu-west?force=false"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			headers := map[string]string{"Authorization": "Bearer " + token}
			res, body := ts.do("DELETE", tc.path, "", headers)
			if res.StatusCode != http.StatusNoContent {

				t.Errorf("status %d body %q, want 204", res.StatusCode, body)
			}
			if body != "" {
				t.Errorf("body = %q, want empty", body)
			}
			if ct := res.Header.Get("Content-Type"); ct != "" {
				t.Errorf("content-type = %q, want none", ct)
			}
		})
	}
}
