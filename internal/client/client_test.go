package client_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/harlew-dev/lewbox/internal/client"
	"github.com/harlew-dev/lewbox/internal/service"
)

type recorded struct {
	method string
	path   string
	raw    string
	header http.Header
}

type fakeServer struct {
	mu       sync.Mutex
	requests []recorded
	profile  int
	body     string
}

func (f *fakeServer) handler(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests = append(f.requests, recorded{method: r.Method, path: r.URL.Path, raw: r.RequestURI, header: r.Header.Clone()})
	if r.URL.Path == "/v0/profile" {
		f.profile++
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"organization":{"id":"01a1cb34-29a5-74c3-9691-5394d021b0f2","slug":"acme"},"via":"admin_key"}`)
		return
	}
	body := f.body
	if body == "" {
		body = `{"data":[]}`
	}
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, body)
}

func (f *fakeServer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func (f *fakeServer) last(t *testing.T) recorded {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.requests) == 0 {
		t.Fatal("no request was made")
	}
	return f.requests[len(f.requests)-1]
}

func newFake(t *testing.T) (*fakeServer, *httptest.Server) {
	t.Helper()
	f := &fakeServer{}
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	return f, srv
}

func TestAdminKeyUsesOwnWorkspaceOnce(t *testing.T) {
	f, srv := newFake(t)
	c := client.New(srv.URL, "lba_test", srv.Client())
	ctx := context.Background()
	if _, err := c.ListMembers(ctx, service.ListMembersRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListAdminKeys(ctx, service.ListAdminKeysRequest{}); err != nil {
		t.Fatal(err)
	}
	if f.profile != 1 {
		t.Errorf("profile looked up %d times, want once", f.profile)
	}
	last := f.last(t)
	if last.method != http.MethodGet || last.path != "/v0/organizations/acme/admin-keys" {
		t.Errorf("last request = %s %s", last.method, last.path)
	}
	for _, r := range f.requests {
		if r.header.Get("Lewbox"+"-Organization") != "" {
			t.Errorf("request %s carried the removed header", r.raw)
		}
	}
}

func TestNoWorkspaceChoosesRouteOrReturnsError(t *testing.T) {
	f, srv := newFake(t)
	ctx := context.Background()
	c := client.New(srv.URL, "lbs_test", srv.Client())

	// Workspace-only route: choose-a-workspace error, no request.
	_, err := c.ListMembers(ctx, service.ListMembersRequest{})
	se, ok := err.(*service.Error)
	if !ok || se.Code != service.CodeBadRequest || se.Message != "choose a workspace" {
		t.Fatalf("ListMembers with no workspace error = %v", err)
	}
	if f.count() != 0 {
		t.Errorf("workspace-only route made %d requests", f.count())
	}

	// All-workspace route where one exists.
	if _, err := c.ListSandboxes(ctx, service.ListSandboxesRequest{}); err != nil {
		t.Fatal(err)
	}
	if got := f.last(t).path; got != "/v0/sandboxes" {
		t.Errorf("sandboxes path = %q", got)
	}
	if _, err := c.ListRegions(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if got := f.last(t).path; got != "/v0/regions" {
		t.Errorf("regions path = %q", got)
	}
}

func TestDotWorkspacesAreNotFoundAndEscaped(t *testing.T) {
	f, srv := newFake(t)
	ctx := context.Background()
	c := client.New(srv.URL, "lbs_test", srv.Client())
	for _, org := range []string{".", ".."} {
		_, err := c.GetOrganization(ctx, org)
		se, ok := err.(*service.Error)
		if !ok || se.Code != service.CodeNotFound || se.Message != "workspace not found" {
			t.Errorf("org %q error = %v", org, err)
		}
	}
	if f.count() != 0 {
		t.Errorf("dot workspace made %d requests", f.count())
	}
	if _, err := c.ListMembers(ctx, service.ListMembersRequest{Org: "a/b"}); err != nil {
		t.Fatal(err)
	}
	raw := f.last(t).raw
	if !strings.Contains(raw, "/v0/organizations/a%2Fb/members") {
		t.Errorf("escaped workspace path = %q", raw)
	}
}

func TestAdminKeyMissingWorkspaceUsesProfile(t *testing.T) {
	f, srv := newFake(t)
	f.body = `{"data":[]}`
	c := client.New(srv.URL, "lba_test", srv.Client())
	if _, err := c.ListRegions(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	last := f.last(t)
	if last.path != "/v0/organizations/acme/regions" {
		t.Errorf("regions path with an admin key = %q", last.path)
	}
	if f.profile != 1 {
		t.Errorf("profile lookups = %d", f.profile)
	}
}
