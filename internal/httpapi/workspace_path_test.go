package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"uuid"

	"github.com/harlew-dev/lewbox/internal/service"
)

const (
	workspaceNotFoundJSON = `{"error":{"code":"not_found","message":"workspace not found"}}` + "\n"
	chooseWorkspaceJSON   = `{"error":{"code":"bad_request","message":"choose a workspace"}}` + "\n"
)

// workspaceFixture creates two workspaces, a member of the first and an admin
// key of the first, so the same request can be made as either actor.
type workspaceFixture struct {
	slugA, idB string
	member     string
	key        string
}

func newWorkspaceFixture(t *testing.T, ts *testServer) workspaceFixture {
	t.Helper()
	ctx := service.WithPrincipal(context.Background(), service.LocalPrincipal())
	if _, err := ts.svc.CreateUser(ctx, service.CreateUserRequest{
		Email: "member@example.com", Password: "member-password-1",
	}); err != nil {
		t.Fatal(err)
	}
	orgA, err := ts.svc.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "workspace-a", Name: "Workspace A"})
	if err != nil {
		t.Fatal(err)
	}
	orgB, err := ts.svc.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "workspace-b", Name: "Workspace B"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ts.svc.AddMember(ctx, orgA.Slug, service.AddMemberRequest{Email: "member@example.com", Role: "member"}); err != nil {
		t.Fatal(err)
	}
	key, err := ts.svc.CreateAdminKey(ctx, orgA.Slug, service.CreateAdminKeyRequest{Name: "matrix", ExpiresIn: "30d"})
	if err != nil {
		t.Fatal(err)
	}

	res, body := ts.do("POST", "/v0/auth/login", `{"email":"member@example.com","password":"member-password-1"}`, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("member login: status %d body %s", res.StatusCode, body)
	}
	var login service.LoginResponse
	if err := json.Unmarshal([]byte(body), &login); err != nil {
		t.Fatal(err)
	}
	return workspaceFixture{slugA: orgA.Slug, idB: orgB.ID, member: login.Token, key: key.Token}
}

var workspaceRoutePattern = regexp.MustCompile(`mux\.HandleFunc\("([A-Z]+) "\s*\+\s*Prefix\s*\+\s*"([^"]+)"`)

// workspaceRoutes reads the registered routes from router.go so a new
// workspace route cannot be added without a cross-workspace case here.
func registeredWorkspaceRoutes(t *testing.T) map[string]bool {
	t.Helper()
	src, err := os.ReadFile("router.go")
	if err != nil {
		t.Fatal(err)
	}
	routes := make(map[string]bool)
	for _, match := range workspaceRoutePattern.FindAllStringSubmatch(string(src), -1) {
		path := match[2]
		if path != "/organizations/{organization}" && !strings.HasPrefix(path, "/organizations/{organization}/") {
			continue
		}
		routes[match[1]+" /v0"+path] = true
	}
	if len(routes) < 20 {
		t.Fatalf("parsed only %d workspace routes; has router.go changed shape?", len(routes))
	}
	return routes
}

// TestWorkspaceCrossWorkspaceMatrix drives every registered workspace route
// as a member of A and an admin key of A against B's slug, B's ID, an unknown
// slug and an unknown UUID. They must all be the same 404 bytes.
func TestWorkspaceCrossWorkspaceMatrix(t *testing.T) {
	ts := newTestServer(t)
	f := newWorkspaceFixture(t, ts)
	registered := registeredWorkspaceRoutes(t)

	cases := map[string]struct {
		body string
	}{
		"GET /v0/organizations/{organization}":                               {},
		"PATCH /v0/organizations/{organization}":                             {body: `{"name":"Renamed"}`},
		"GET /v0/organizations/{organization}/regions":                       {},
		"GET /v0/organizations/{organization}/members":                       {},
		"POST /v0/organizations/{organization}/members":                      {body: `{"email":"member@example.com","role":"member"}`},
		"PATCH /v0/organizations/{organization}/members/{member}":            {body: `{"role":"member"}`},
		"DELETE /v0/organizations/{organization}/members/{member}":           {},
		"GET /v0/organizations/{organization}/admin-keys":                    {},
		"POST /v0/organizations/{organization}/admin-keys":                   {body: `{"name":"key","expires_in":"30d","current_password":"password"}`},
		"DELETE /v0/organizations/{organization}/admin-keys/{admin_key}":     {},
		"GET /v0/organizations/{organization}/sandbox-keys":                  {},
		"POST /v0/organizations/{organization}/sandbox-keys":                 {body: `{"name":"key","region":"eu-west"}`},
		"DELETE /v0/organizations/{organization}/sandbox-keys/{sandbox_key}": {},
		"GET /v0/organizations/{organization}/sandboxes":                     {},
		"POST /v0/organizations/{organization}/sandboxes/{sandbox}/stop":     {},
		"DELETE /v0/organizations/{organization}/sandboxes/{sandbox}":        {},
		"GET /v0/organizations/{organization}/snapshots":                     {},
		"DELETE /v0/organizations/{organization}/snapshots/{snapshot}":       {},
		"GET /v0/organizations/{organization}/archives/{archive}":            {},
		"POST /v0/organizations/{organization}/archives/{archive}/restore":   {},
		"DELETE /v0/organizations/{organization}/archives/{archive}":         {},
		"GET /v0/organizations/{organization}/usage":                         {},
		"GET /v0/organizations/{organization}/limits":                        {},
		"GET /v0/organizations/{organization}/subscriptions":                 {},
		"PATCH /v0/organizations/{organization}/subscriptions/{region}":      {body: `{"plan":"free"}`},
		"DELETE /v0/organizations/{organization}/subscriptions/{region}":     {},
	}
	for route := range registered {
		if _, ok := cases[route]; !ok {
			t.Errorf("registered workspace route %s has no cross-workspace case", route)
		}
	}
	for route := range cases {
		if !registered[route] {
			t.Errorf("cross-workspace case %s is not a registered route", route)
		}
	}

	params := map[string]string{
		"{member}":      "missing-member",
		"{admin_key}":   "missing-key",
		"{sandbox_key}": "missing-key",
		"{sandbox}":     "sb-1",
		"{snapshot}":    "ckpt-1",
		"{archive}":     "01a1cb34-29a5-74c3-9691-5394d021b0aa",
		"{region}":      "eu-west",
	}
	concrete := func(pattern, org string) string {
		path := strings.Replace(pattern, "{organization}", org, 1)
		for name, value := range params {
			path = strings.ReplaceAll(path, name, value)
		}
		return path
	}
	unknownUUID := uuid.NewV7().String()
	// Unknown slug, B's slug, B's ID and an unknown UUID.
	targets := []string{"unknown-workspace", "workspace-b", f.idB, unknownUUID}

	actors := map[string]string{"member": f.member, "admin key": f.key}
	for route, tc := range cases {
		method, pattern, _ := strings.Cut(route, " ")
		t.Run(route, func(t *testing.T) {
			for actor, token := range actors {
				var baseline string
				for _, target := range targets {
					path := concrete(pattern, target)
					res, body := ts.do(method, path, tc.body, map[string]string{"Authorization": "Bearer " + token})
					if res.StatusCode != http.StatusNotFound {
						t.Errorf("%s as %s to %s: status %d body %s, want 404", route, actor, target, res.StatusCode, body)
					}
					if ct := res.Header.Get("Content-Type"); ct != "application/json" {
						t.Errorf("%s as %s to %s: content-type %q", route, actor, target, ct)
					}
					if baseline == "" {
						baseline = body
						if body != workspaceNotFoundJSON {
							t.Errorf("%s as %s: body %q, want %q", route, actor, body, workspaceNotFoundJSON)
						}
					} else if body != baseline {
						t.Errorf("%s as %s to %s: body %q, want %q", route, actor, target, body, baseline)
					}
				}
			}
		})
	}

	// The same admin key still reaches its own workspace.
	res, body := ts.do("GET", "/v0/organizations/"+f.slugA+"/sandbox-keys", "", map[string]string{"Authorization": "Bearer " + f.key})
	if res.StatusCode != http.StatusOK {
		t.Errorf("admin key on its own workspace: status %d body %s", res.StatusCode, body)
	}
}

// TestAllWorkspaceRoutesRefuseCustomersAndKeys checks the operator-only
// all-workspace routes take no workspace and refuse anyone but an instance
// admin, and that ?org= cannot silently widen them.
func TestAllWorkspaceRoutesRefuseCustomersAndKeys(t *testing.T) {
	ts := newTestServer(t)
	f := newWorkspaceFixture(t, ts)
	admin := ts.bearer(t)
	archiveID := "01a1cb34-29a5-74c3-9691-5394d021b0aa"

	routes := []struct {
		method, path string
		customer     int
	}{
		{"GET", "/v0/sandboxes", http.StatusBadRequest},
		{"POST", "/v0/sandboxes/sb-1/stop", http.StatusBadRequest},
		{"DELETE", "/v0/sandboxes/sb-1", http.StatusBadRequest},
		{"GET", "/v0/snapshots", http.StatusBadRequest},
		{"DELETE", "/v0/snapshots/ckpt-1", http.StatusBadRequest},
		{"GET", "/v0/archives/" + archiveID, http.StatusBadRequest},
		{"POST", "/v0/archives/" + archiveID + "/restore", http.StatusBadRequest},
		{"DELETE", "/v0/archives/" + archiveID, http.StatusBadRequest},
		{"GET", "/v0/usage", http.StatusBadRequest},
		{"GET", "/v0/regions", http.StatusOK},
	}
	actors := map[string]string{"customer": f.member, "admin key": f.key}
	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			for actor, token := range actors {
				res, body := ts.do(route.method, route.path, "", map[string]string{"Authorization": "Bearer " + token})
				want := http.StatusBadRequest
				if actor == "customer" {
					want = route.customer
				}
				if res.StatusCode != want {
					t.Errorf("%s as %s: status %d body %s, want %d", route.method, actor, res.StatusCode, body, want)
				}
				if want == http.StatusBadRequest && body != chooseWorkspaceJSON {
					t.Errorf("%s as %s: body %q, want %q", route.method, actor, body, chooseWorkspaceJSON)
				}
				if actor == "customer" && route.path == "/v0/regions" && body != `{"data":[]}`+"\n" {
					t.Errorf("regions as customer: body %q, want empty list", body)
				}
			}

			res, body := ts.do(route.method, route.path+"?org=workspace-a", "", map[string]string{"Authorization": "Bearer " + admin})
			if res.StatusCode != http.StatusBadRequest || !strings.Contains(body, `"field":"org"`) {
				t.Errorf("%s ?org=: status %d body %s, want 400 naming org", route.method, res.StatusCode, body)
			}
		})
	}
}

// TestRemovedWorkspacePathsAreUnknown checks the old non-all-workspace paths
// are gone and answer the router's ordinary unknown-route 404.
func TestRemovedWorkspacePathsAreUnknown(t *testing.T) {
	ts := newTestServer(t)
	token := ts.bearer(t)
	for _, path := range []string{
		"/v0/members",
		"/v0/admin-keys",
		"/v0/sandbox-keys",
		"/v0/limits",
		"/v0/subscriptions",
		"/v0/organization",
	} {
		t.Run(path, func(t *testing.T) {
			res, body := ts.do("GET", path, "", map[string]string{"Authorization": "Bearer " + token})
			want := `{"error":{"code":"not_found","message":"no route for GET ` + path + `"}}` + "\n"
			if res.StatusCode != http.StatusNotFound || body != want {
				t.Errorf("status %d body %q, want 404 %q", res.StatusCode, body, want)
			}
		})
	}
}

// TestBlankWorkspaceIsNotFound checks a blank {organization} never falls
// through to all-workspace behaviour, even for an instance admin.
func TestBlankWorkspaceIsNotFound(t *testing.T) {
	ts := newTestServer(t)
	token := ts.bearer(t)
	headers := map[string]string{"Authorization": "Bearer " + token}
	paths := []string{
		"/v0/organizations/%20",
		"/v0/organizations/%20/sandboxes",
		"/v0/organizations/%20/snapshots",
		"/v0/organizations/%20/archives/01a1cb34-29a5-74c3-9691-5394d021b0aa",
		"/v0/organizations/%20/usage",
		"/v0/organizations/%20/regions",
		"/v0/organizations/%20/members",
		"/v0/organizations/%20/admin-keys",
		"/v0/organizations/%20/sandbox-keys",
		"/v0/organizations/%20/limits",
		"/v0/organizations/%20/subscriptions",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			res, body := ts.do("GET", path, "", headers)
			if res.StatusCode != http.StatusNotFound || body != workspaceNotFoundJSON {
				t.Errorf("status %d body %q, want 404 %q", res.StatusCode, body, workspaceNotFoundJSON)
			}
		})
	}
}
