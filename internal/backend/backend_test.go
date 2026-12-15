package backend_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
	"github.com/harlew-dev/lewbox/internal/aerolvm/aerolvmtest"
	"github.com/harlew-dev/lewbox/internal/backend"
	"github.com/harlew-dev/lewbox/internal/client"
	"github.com/harlew-dev/lewbox/internal/db"
	"github.com/harlew-dev/lewbox/internal/dns/cloudflaretest"
	"github.com/harlew-dev/lewbox/internal/httpapi"
	"github.com/harlew-dev/lewbox/internal/objstore/objstoretest"
	"github.com/harlew-dev/lewbox/internal/secrets"
	"github.com/harlew-dev/lewbox/internal/service"
)

const (
	adminEmail    = "admin@example.com"
	adminPassword = "admin-password-1"
	clusterToken  = "avm_admin_parity_token"
)

// harness has one database, one HTTP server and one fake cluster. Both
// backends see the same state, so a local write and a remote read must agree.
type harness struct {
	local  backend.Backend
	remote backend.Backend
	fake   *aerolvmtest.Server
	url    string
	conn   *sql.DB
}

func newHarness(t *testing.T, opts ...service.Option) *harness {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	conn, err := db.Open(ctx, filepath.Join(dir, "lewbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	keyring, err := secrets.LoadOrCreate(filepath.Join(dir, "keyring.key"))
	if err != nil {
		t.Fatal(err)
	}
	svcOpts := append([]service.Option{
		service.WithKeyring(keyring),
		service.WithAerolVMOptions(aerolvm.WithRetry(0)),
	}, opts...)
	svc := service.New(conn, svcOpts...)
	srv := httptest.NewServer(httpapi.NewRouter(svc, slog.New(slog.DiscardHandler)))
	t.Cleanup(srv.Close)

	local := backend.Local{Svc: svc}
	if _, err := local.CreateUser(ctx, service.CreateUserRequest{
		Email:         adminEmail,
		Password:      adminPassword,
		InstanceAdmin: true,
	}); err != nil {
		t.Fatal(err)
	}

	// Sign in through the remote client, so it covers Login too.
	anonymous := client.New(srv.URL, "", srv.Client())
	login, err := anonymous.Login(ctx, service.LoginRequest{Email: adminEmail, Password: adminPassword})
	if err != nil {
		t.Fatal(err)
	}
	if login.Token == "" {
		t.Fatal("login returned no token")
	}

	fake := aerolvmtest.New(t)
	fake.AdminToken = clusterToken
	fake.SetMembers([]aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: fake.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: "http://node-b.test:21212", Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	})

	return &harness{
		local:  local,
		remote: client.New(srv.URL, login.Token, srv.Client()),
		fake:   fake,
		url:    srv.URL,
		conn:   conn,
	}
}

type callFunc func(context.Context, backend.Backend) (any, error)

type step struct {
	name    string
	local   callFunc
	remote  callFunc
	compare bool
	check   func(*testing.T, any)
}

func TestBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if _, err := h.local.CreateUser(ctx, service.CreateUserRequest{Email: "third@example.com", Password: "third-password-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.local.AddNode(ctx, service.AddNodeRequest{Name: "second-node", URL: "https://second.example:8443/"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:        "us-east",
		AdminURL:    h.fake.URL(),
		EndpointURL: h.fake.URL(),
		Runtime:     "docker",
		AdminToken:  clusterToken,
	}); err != nil {
		t.Fatal(err)
	}

	health := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.Health(ctx)
		return v, err
	}
	listUsers := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.ListUsers(ctx, service.ListUsersRequest{})
		return v, err
	}
	getAdmin := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.GetUser(ctx, adminEmail)
		return v, err
	}
	getSecond := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.GetUser(ctx, "second@example.com")
		return v, err
	}
	listNodes := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.ListNodes(ctx, service.ListNodesRequest{})
		return v, err
	}
	listClusterNodes := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.ListNodes(ctx, service.ListNodesRequest{Cluster: "eu-west"})
		return v, err
	}
	getCluster := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.GetCluster(ctx, "eu-west")
		return v, err
	}
	listClusters := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.ListClusters(ctx)
		return v, err
	}
	resolveCluster := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.ResolveCluster(ctx, "eu-west")
		return v, err
	}
	getExtraNode := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.GetNode(ctx, "extra-node")
		return v, err
	}
	missingNode := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.GetNode(ctx, "missing")
		return v, err
	}
	missingUser := func(ctx context.Context, b backend.Backend) (any, error) {
		v, err := b.GetUser(ctx, "missing@example.com")
		return v, err
	}

	steps := []step{
		{name: "health", local: health, remote: health, compare: true},
		{name: "list users", local: listUsers, remote: listUsers, compare: true},
		{name: "get user", local: getAdmin, remote: getAdmin, compare: true},
		{
			name: "create user",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.CreateUser(ctx, service.CreateUserRequest{Email: "second@example.com", Password: "second-password-1"})
				return v, err
			},
			remote:  getSecond,
			compare: true,
		},
		{name: "list users after create", local: listUsers, remote: listUsers, compare: true},
		{
			name: "set password",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.SetPassword(ctx, "second@example.com", service.SetPasswordRequest{Password: "second-password-2", CurrentPassword: adminPassword})
				return v, err
			},
			remote:  getSecond,
			compare: true,
		},
		{
			name: "disable user",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.DisableUser(ctx, "second@example.com")
			},
			remote:  getSecond,
			compare: true,
		},
		{
			name:  "disable third user",
			local: listUsers,
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.DisableUser(ctx, "third@example.com")
			},
		},
		{
			name: "enable user",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.EnableUser(ctx, "second@example.com")
			},
			remote: getSecond,
		},
		{
			name: "enable third user",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.GetUser(ctx, "third@example.com")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.EnableUser(ctx, "third@example.com")
			},
		},
		{
			name: "get enabled users",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.ListUsers(ctx, service.ListUsersRequest{})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.ListUsers(ctx, service.ListUsersRequest{})
			},
			compare: true,
		},
		{
			name: "remove user",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveUser(ctx, "second@example.com")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveUser(ctx, "third@example.com")
			},
			compare: true,
		},
		{name: "list users after remove", local: listUsers, remote: listUsers, compare: true},
		{
			name: "add node",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.AddNode(ctx, service.AddNodeRequest{Name: "extra-node", URL: "https://extra.example:8443/"})
				return v, err
			},
			remote:  getExtraNode,
			compare: true,
		},
		{name: "list nodes", local: listNodes, remote: listNodes, compare: true},
		{name: "get node", local: getExtraNode, remote: getExtraNode, compare: true},
		{
			name: "remove node",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveNode(ctx, "extra-node", service.RemoveNodeRequest{})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveNode(ctx, "second-node", service.RemoveNodeRequest{})
			},
			compare: true,
		},
		{name: "list nodes after remove", local: listNodes, remote: listNodes, compare: true},
		{
			name: "add cluster",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.AddCluster(ctx, service.AddClusterRequest{
					Slug:        "eu-west",
					AdminURL:    h.fake.URL(),
					EndpointURL: h.fake.URL(),
					Runtime:     "docker",
					AdminToken:  clusterToken,
				})
				return v, err
			},
			remote:  getCluster,
			compare: true,
		},
		{name: "list clusters", local: listClusters, remote: listClusters, compare: true},
		{name: "get cluster", local: getCluster, remote: getCluster, compare: true},
		{
			name: "update cluster DNS settings",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				domain, records := "eu.example.com", "off"
				v, err := b.UpdateCluster(ctx, "eu-west", service.UpdateClusterRequest{
					Domain:     &domain,
					DNSRecords: &records,
				})
				return v, err
			},
			remote:  getCluster,
			compare: true,
		},
		{
			name: "check cluster",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.CheckCluster(ctx, "eu-west")
				return v, err
			},
			remote:  getCluster,
			compare: true,
		},
		{name: "resolve cluster", local: resolveCluster, remote: resolveCluster, compare: true},
		{
			name: "resolve node ref",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.ResolveCluster(ctx, "node/node-a")
				return v, err
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.ResolveCluster(ctx, "node/node-a")
				return v, err
			},
			compare: true,
		},
		{
			name: "create join token",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.CreateJoinToken(ctx, "eu-west", service.JoinTokenRequest{Role: "worker"})
				return v, err
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.CreateJoinToken(ctx, "eu-west", service.JoinTokenRequest{Role: "worker"})
				return v, err
			},
			check: func(t *testing.T, v any) {
				join, ok := v.(service.JoinToken)
				if !ok {
					t.Fatalf("join token is %T", v)
				}
				if join.Token == "" || !strings.Contains(join.Command, join.Token) {
					t.Errorf("join token = %+v", join)
				}
			},
		},
		{name: "list cluster nodes", local: listClusterNodes, remote: listClusterNodes, compare: true},
		{
			name:  "remove cluster node",
			local: listClusterNodes,
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveNode(ctx, "node-b", service.RemoveNodeRequest{})
			},
		},
		{name: "list cluster nodes after remove", local: listClusterNodes, remote: listClusterNodes, compare: true},
		{
			name: "remove cluster",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveCluster(ctx, "eu-west", false)
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveCluster(ctx, "us-east", false)
			},
			compare: true,
		},
		{name: "missing node", local: missingNode, remote: missingNode, compare: true},
		{name: "missing user", local: missingUser, remote: missingUser, compare: true},
		{name: "list clusters after remove", local: listClusters, remote: listClusters, compare: true},
	}

	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			localVal, localErr := s.local(ctx, h.local)
			remoteVal, remoteErr := s.remote(ctx, h.remote)
			if s.compare {
				localJSON := resultJSON(t, localVal, localErr)
				remoteJSON := resultJSON(t, remoteVal, remoteErr)
				if localJSON != remoteJSON {
					t.Fatalf("local and remote differ:\nlocal:  %s\nremote: %s", localJSON, remoteJSON)
				}
			} else {
				if localErr != nil {
					t.Fatalf("local: %v", localErr)
				}
				if remoteErr != nil {
					t.Fatalf("remote: %v", remoteErr)
				}
			}
			if s.check != nil {
				s.check(t, localVal)
				s.check(t, remoteVal)
			}
		})
	}
}

// runSteps runs each step against both backends and compares or checks the
// results.
func runSteps(t *testing.T, h *harness, steps []step) {
	t.Helper()
	ctx := context.Background()
	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			localVal, localErr := s.local(ctx, h.local)
			remoteVal, remoteErr := s.remote(ctx, h.remote)
			if s.compare {
				localJSON := resultJSON(t, localVal, localErr)
				remoteJSON := resultJSON(t, remoteVal, remoteErr)
				if localJSON != remoteJSON {
					t.Fatalf("local and remote differ:\nlocal:  %s\nremote: %s", localJSON, remoteJSON)
				}
			} else {
				if localErr != nil {
					t.Fatalf("local: %v", localErr)
				}
				if remoteErr != nil {
					t.Fatalf("remote: %v", remoteErr)
				}
			}
			if s.check != nil {
				s.check(t, localVal)
				s.check(t, remoteVal)
			}
		})
	}
}

// both is a step that makes the same call on each backend.
func both(name string, fn callFunc) step {
	return step{name: name, local: fn, remote: fn, compare: true}
}

func TestOrganizationBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	for _, email := range []string{"owner@example.com", "member@example.com", "extra@example.com"} {
		if _, err := h.local.CreateUser(ctx, service.CreateUserRequest{Email: email, Password: "member-password-1"}); err != nil {
			t.Fatal(err)
		}
	}

	getOrg := func(ctx context.Context, b backend.Backend) (any, error) { return b.GetOrganization(ctx, "acme") }
	listMembers := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListMembers(ctx, service.ListMembersRequest{Org: "acme"})
	}
	listKeys := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListAdminKeys(ctx, service.ListAdminKeysRequest{Org: "acme"})
	}
	setMemberRole := func(role string) callFunc {
		return func(ctx context.Context, b backend.Backend) (any, error) {
			return b.SetMemberRole(ctx, "acme", "member@example.com", service.SetMemberRoleRequest{Role: role})
		}
	}
	var token string

	runSteps(t, h, []step{
		{
			name: "create organization",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "acme", Name: "Acme", Owner: "owner@example.com"})
			},
			remote:  getOrg,
			compare: true,
		},
		both("list organizations", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListOrganizations(ctx, service.ListOrganizationsRequest{})
		}),
		both("list an account's organizations", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListOrganizations(ctx, service.ListOrganizationsRequest{User: "owner@example.com"})
		}),
		{
			name: "add member",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				if _, err := b.AddMember(ctx, "acme", service.AddMemberRequest{Email: "extra@example.com", Role: "viewer"}); err != nil {
					return nil, err
				}
				return b.AddMember(ctx, "acme", service.AddMemberRequest{Email: "member@example.com", Role: "viewer"})
			},
			remote:  setMemberRole("viewer"), // unchanged, so it returns the same member
			compare: true,
		},
		both("list members", listMembers),
		{name: "set member role", local: setMemberRole("admin"), remote: setMemberRole("admin"), compare: true},
		{
			name: "create admin key",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				if _, err := b.CreateAdminKey(ctx, "acme", service.CreateAdminKeyRequest{Name: "temp", CurrentPassword: adminPassword}); err != nil {
					return nil, err
				}
				k, err := b.CreateAdminKey(ctx, "acme", service.CreateAdminKeyRequest{Name: "backend", ExpiresIn: "30d", CurrentPassword: adminPassword})
				token = k.Token
				return k, err
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreateAdminKey(ctx, "acme", service.CreateAdminKeyRequest{Name: "ci", CurrentPassword: adminPassword})
			},
			check: func(t *testing.T, v any) {
				k, ok := v.(service.NewAdminKey)
				if !ok || !strings.HasPrefix(k.Token, "lba_") || k.Status != "active" {
					t.Errorf("new key = %+v", v)
				}
			},
		},
		both("list admin keys", listKeys),
		{
			name: "revoke admin key",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RevokeAdminKey(ctx, "acme", "temp")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RevokeAdminKey(ctx, "acme", "ci")
			},
			compare: true,
		},
		both("list admin keys after revoke", listKeys),
		{
			name: "rename organization",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				name := "Acme Inc."
				return b.UpdateOrganization(ctx, "acme", service.UpdateOrganizationRequest{Name: &name})
			},
			remote:  getOrg,
			compare: true,
		},
		{
			name: "remove member",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveMember(ctx, "acme", "extra@example.com")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RemoveMember(ctx, "acme", "member@example.com")
			},
			compare: true,
		},
		both("list members after remove", listMembers),
		both("no organization chosen", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListMembers(ctx, service.ListMembersRequest{Org: ""})
		}),
		both("missing organization", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.GetOrganization(ctx, "missing")
		}),
	})

	// The key works over HTTP for its own organization, and only there.
	keyed := client.New(h.url, token, nil)
	me, err := keyed.Me(ctx)
	if err != nil || me.Via != "admin_key" || me.Organization == nil || me.Organization.Slug != "acme" {
		t.Fatalf("me with key = %+v, %v", me, err)
	}
	if me.Organization.Team != "" || me.Organization.Region != nil {
		t.Errorf("a key sees admin fields: %+v", me.Organization)
	}
	if org, err := keyed.GetOrganization(ctx, ""); err != nil || org.Slug != "acme" {
		t.Fatalf("own organization with key = %+v, %v", org, err)
	}
	if members, err := keyed.ListMembers(ctx, service.ListMembersRequest{Org: ""}); err != nil || len(members.Data) != 1 {
		t.Fatalf("members with key = %+v, %v", members, err)
	}
	if _, err := keyed.ListClusters(ctx); err == nil || !strings.Contains(err.Error(), "admin key") {
		t.Errorf("clusters with key: %v", err)
	}
	if _, err := keyed.CreateAdminKey(ctx, "", service.CreateAdminKeyRequest{Name: "more"}); err == nil {
		t.Error("an admin key created another key")
	}
}

func TestAccessTokenBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if _, err := h.local.CreateUser(ctx, service.CreateUserRequest{Email: "dev@example.com", Password: "member-password-1"}); err != nil {
		t.Fatal(err)
	}

	// Local mode names the account; the remote admin's own is the default.
	listOwn := step{
		name: "list tokens",
		local: func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListAccessTokens(ctx, service.ListAccessTokensRequest{User: adminEmail})
		},
		remote: func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListAccessTokens(ctx, service.ListAccessTokensRequest{User: ""})
		},
		compare: true,
	}
	listDev := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListAccessTokens(ctx, service.ListAccessTokensRequest{User: "dev@example.com"})
	}
	var token string
	afterRevoke := listOwn
	afterRevoke.name = "list tokens after revoke"

	runSteps(t, h, []step{
		{
			name: "create token",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreateAccessToken(ctx, service.CreateAccessTokenRequest{Name: "laptop", User: adminEmail, ExpiresIn: "30d", CurrentPassword: adminPassword})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				k, err := b.CreateAccessToken(ctx, service.CreateAccessTokenRequest{Name: "ci", CurrentPassword: adminPassword})
				token = k.Token
				return k, err
			},
			check: func(t *testing.T, v any) {
				k, ok := v.(service.NewAccessToken)
				if !ok || !strings.HasPrefix(k.Token, "lbp_") || k.Status != "active" {
					t.Errorf("new token = %+v", v)
				}
			},
		},
		listOwn,
		{
			name: "create another account's token",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreateAccessToken(ctx, service.CreateAccessTokenRequest{Name: "a", User: "dev@example.com", CurrentPassword: adminPassword})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreateAccessToken(ctx, service.CreateAccessTokenRequest{Name: "b", User: "dev@example.com", CurrentPassword: adminPassword})
			},
		},
		both("list another account's tokens", listDev),
		{
			name: "revoke token",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RevokeAccessToken(ctx, adminEmail, "laptop")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RevokeAccessToken(ctx, "dev@example.com", "a")
			},
			compare: true,
		},
		afterRevoke,
		both("revoke missing token", func(ctx context.Context, b backend.Backend) (any, error) {
			return nil, b.RevokeAccessToken(ctx, adminEmail, "missing")
		}),
		both("missing account", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListAccessTokens(ctx, service.ListAccessTokensRequest{User: "nobody@example.com"})
		}),
		both("bad expiry", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.CreateAccessToken(ctx, service.CreateAccessTokenRequest{Name: "x", User: adminEmail, ExpiresIn: "soon"})
		}),
	})

	// The admin's token manages the instance over HTTP, but can't mint more.
	tokened := client.New(h.url, token, nil)
	me, err := tokened.Me(ctx)
	if err != nil || me.Via != "access_token" || me.User == nil || me.User.Email != adminEmail || me.AccessToken == nil || me.AccessToken.Name != "ci" {
		t.Fatalf("me with token = %+v, %v", me, err)
	}
	if _, err := tokened.ListClusters(ctx); err != nil {
		t.Errorf("clusters with an admin's token: %v", err)
	}
	if _, err := tokened.CreateAccessToken(ctx, service.CreateAccessTokenRequest{Name: "more"}); err == nil || !strings.Contains(err.Error(), "cannot create another") {
		t.Errorf("a token created another: %v", err)
	}
	if _, err := tokened.Logout(ctx); err == nil {
		t.Error("logout with a token succeeded")
	}
	if err := tokened.RevokeAccessToken(ctx, "", "ci"); err != nil {
		t.Fatalf("a token revokes itself: %v", err)
	}
	if _, err := tokened.Me(ctx); err == nil {
		t.Error("a revoked token still works")
	}
}

func TestSandboxKeyBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if _, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:        "eu-west",
		AdminURL:    h.fake.URL(),
		EndpointURL: h.fake.URL(),
		Runtime:     "docker",
		AdminToken:  clusterToken,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.local.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "acme"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.local.SetSubscription(ctx, "acme", "eu-west", service.SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}

	listKeys := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListSandboxKeys(ctx, service.ListSandboxKeysRequest{Org: "acme"})
	}
	runSteps(t, h, []step{
		{
			name: "create sandbox key",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreateSandboxKey(ctx, "acme", service.CreateSandboxKeyRequest{Name: "laptop", Region: "eu-west"})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreateSandboxKey(ctx, "acme", service.CreateSandboxKeyRequest{Name: "agent", Region: "eu-west"})
			},
			check: func(t *testing.T, v any) {
				k, ok := v.(service.NewSandboxKey)
				if !ok || !strings.HasPrefix(k.Token, "avm_") || k.TokenHint == "" ||
					k.Env["SB_API_URL"] == "" || k.Env["SB_API_TOKEN"] != k.Token {
					t.Errorf("new sandbox key = %+v", v)
				}
				if k.E2BEnv["E2B_API_KEY"] != k.Token {
					t.Errorf("e2b env = %+v", k.E2BEnv)
				}
			},
		},
		both("list sandbox keys", listKeys),
		{
			name: "revoke sandbox key",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RevokeSandboxKey(ctx, "acme", "laptop")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RevokeSandboxKey(ctx, "acme", "agent")
			},
			compare: true,
		},
		both("list sandbox keys after revoke", listKeys),
		both("no organization chosen", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListSandboxKeys(ctx, service.ListSandboxKeysRequest{Org: ""})
		}),
		both("missing region", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.CreateSandboxKey(ctx, "acme", service.CreateSandboxKeyRequest{Name: "x", Region: "missing"})
		}),
	})

	// The organization's API key uses the same routes for its own organization.
	key, err := h.local.CreateAdminKey(ctx, "acme", service.CreateAdminKeyRequest{Name: "backend", ExpiresIn: "90d"})
	if err != nil {
		t.Fatal(err)
	}
	keyed := client.New(h.url, key.Token, nil)
	if _, err := keyed.ListSandboxKeys(ctx, service.ListSandboxKeysRequest{Org: ""}); err != nil {
		t.Errorf("admin key lists sandbox keys: %v", err)
	}
	created, err := keyed.CreateSandboxKey(ctx, "", service.CreateSandboxKeyRequest{Name: "from-key", Region: "eu-west"})
	if err != nil {
		t.Fatalf("admin key creates a sandbox key: %v", err)
	}
	if err := keyed.RevokeSandboxKey(ctx, "", created.ID); err != nil {
		t.Errorf("admin key revokes a sandbox key: %v", err)
	}
}

// resultJSON renders a result the way the CLI would. Error bodies drop
// details, whose field order differs between a service value and decoded JSON.
func resultJSON(t *testing.T, v any, err error) string {
	t.Helper()
	if err != nil {
		se, ok := errors.AsType[*service.Error](err)
		if !ok {
			t.Fatalf("unexpected error: %v", err)
		}
		data, mErr := json.Marshal(map[string]string{"code": string(se.Code), "message": se.Message})
		if mErr != nil {
			t.Fatal(mErr)
		}
		return string(data)
	}
	data, mErr := json.Marshal(v)
	if mErr != nil {
		t.Fatal(mErr)
	}
	return string(data)
}

func TestSandboxAndUsageBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if _, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:        "eu-west",
		AdminURL:    h.fake.URL(),
		EndpointURL: h.fake.URL(),
		Runtime:     "docker",
		AdminToken:  clusterToken,
	}); err != nil {
		t.Fatal(err)
	}
	org, err := h.local.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.local.SetSubscription(ctx, "acme", "eu-west", service.SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	h.fake.AddSandbox(org.Team, aerolvm.Sandbox{
		ID: "sb-1", Name: "agent", Image: "ubuntu:22.04", Status: "started", Runtime: "docker",
		CPU: 1, MemoryMB: 512, DiskGB: 10, CreatedAt: time.Now().UTC().Truncate(time.Second),
	})
	h.fake.AddSandbox(org.Team, aerolvm.Sandbox{
		ID: "sb-2", Name: "worker", Image: "ubuntu:22.04", Status: "started", Runtime: "docker",
		CPU: 1, MemoryMB: 512, DiskGB: 10, CreatedAt: time.Now().UTC().Truncate(time.Second),
	})
	if err := h.local.(backend.Local).Svc.Sync(ctx); err != nil {
		t.Fatal(err)
	}

	runSteps(t, h, []step{
		both("list sandboxes", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListSandboxes(ctx, service.ListSandboxesRequest{Org: "acme"})
		}),
		both("stop a sandbox", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.StopSandbox(ctx, "sb-1", service.RegionScope{Org: "acme", Region: "eu-west"})
		}),
		both("usage", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.Usage(ctx, service.UsageRequest{From: "2026-11-01", To: "2026-12-01", Org: "acme"})
		}),
		both("limits", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.Limits(ctx, "acme")
		}),
	})
	if err := h.local.DeleteSandbox(ctx, "sb-1", service.RegionScope{Org: "acme"}); err != nil {
		t.Fatalf("delete sandbox locally: %v", err)
	}
	if err := h.remote.DeleteSandbox(ctx, "sb-2", service.RegionScope{Org: "acme"}); err != nil {
		t.Fatalf("delete sandbox remotely: %v", err)
	}
	list, err := h.local.ListSandboxes(ctx, service.ListSandboxesRequest{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 0 {
		t.Errorf("after delete = %+v", list.Data)
	}
}

func TestSnapshotBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	// A delete now checks every node, so the harness's placeholder second
	// member (an unreachable name) would turn every delete into a region
	// error. A real cluster's members answer; point both at the fake.
	h.fake.SetMembers([]aerolvm.Member{
		{NodeID: "node-a", NodeName: "node-a", APIURL: h.fake.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
		{NodeID: "node-b", NodeName: "node-b", APIURL: h.fake.URL(), Alive: true, Role: "mixed", Version: "v0.7.0", Capacity: aerolvm.Capacity{SupportedRuntimes: []string{"docker"}}},
	})
	if _, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:        "eu-west",
		AdminURL:    h.fake.URL(),
		EndpointURL: h.fake.URL(),
		Runtime:     "docker",
		AdminToken:  clusterToken,
	}); err != nil {
		t.Fatal(err)
	}
	org, err := h.local.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.local.SetSubscription(ctx, "acme", "eu-west", service.SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	h.fake.AddSnapshot(org.Team, aerolvm.Snapshot{
		Name: "ckpt-a", Image: "ubuntu:22.04", SourceSandboxID: "sb-1", CPU: 1, MemoryMB: 512, DiskGB: 10,
		PushState: "active", CreatedAt: time.Now().UTC().Truncate(time.Second),
	})
	h.fake.AddSnapshot(org.Team, aerolvm.Snapshot{
		Name: "ckpt-b", Image: "ubuntu:22.04", SourceSandboxID: "sb-2", CPU: 1, MemoryMB: 512, DiskGB: 10,
		PushState: "pending", CreatedAt: time.Now().UTC().Truncate(time.Second),
	})

	listSnapshots := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListSnapshots(ctx, service.ListSnapshotsRequest{Org: "acme"})
	}
	runSteps(t, h, []step{
		both("list snapshots", listSnapshots),
		{
			name: "delete snapshots",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeleteSnapshot(ctx, "ckpt-a", service.RegionScope{Org: "acme", Region: "eu-west"})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeleteSnapshot(ctx, "ckpt-b", service.RegionScope{Org: "acme", Region: "eu-west"})
			},
			compare: true,
		},
		both("list snapshots after delete", listSnapshots),
		both("missing snapshot", func(ctx context.Context, b backend.Backend) (any, error) {
			return nil, b.DeleteSnapshot(ctx, "missing", service.RegionScope{Org: "acme", Region: "eu-west"})
		}),
	})
}

func TestArchiveBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if _, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:        "eu-west",
		AdminURL:    h.fake.URL(),
		EndpointURL: h.fake.URL(),
		Runtime:     "docker",
		AdminToken:  clusterToken,
	}); err != nil {
		t.Fatal(err)
	}
	org, err := h.local.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.local.SetSubscription(ctx, "acme", "eu-west", service.SetSubscriptionRequest{Plan: "free"}); err != nil {
		t.Fatal(err)
	}
	cluster, err := h.local.GetCluster(ctx, "eu-west")
	if err != nil {
		t.Fatal(err)
	}
	bucket := objstoretest.New(t)
	bucket.AddBucket("assets")
	profile, err := h.local.CreateStorageProfile(ctx, service.CreateStorageProfileRequest{
		Name: "archive", Endpoint: bucket.URL, Region: "us-east-1", Bucket: "assets",
		AccessKeyID: bucket.AccessKeyID, SecretAccessKey: bucket.SecretAccessKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.conn.ExecContext(ctx,
		`UPDATE clusters SET stop_policy = 'archive', storage_profile_id = ? WHERE id = ?`,
		profile.ID, cluster.ID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	archiveIDs := map[string]string{}
	for _, sandboxID := range []string{"sb-1", "sb-2"} {
		id := uuid.NewV7().String()
		archiveIDs[sandboxID] = id
		ref := "127.0.0.1:5000/cluster/" + cluster.ID + "/snapshots/tenant-x/archive-" + sandboxID + ":latest"
		if _, err := h.conn.ExecContext(ctx,
			`INSERT INTO archives (id, org_id, cluster_id, sandbox_id, sandbox_name, image,
			                       runtime, cpu, memory_mb, disk_gb, tags, snapshot_name,
			                       registry_ref, status, created_at, archived_at)
			 VALUES (?, ?, ?, ?, 'box', 'ubuntu:22.04', 'docker', 2, 1024, 20, '{"app":"demo"}',
			         ?, ?, 'archived', ?, ?)`,
			id, org.ID, cluster.ID, sandboxID,
			"archive-"+sandboxID, ref, now, now); err != nil {
			t.Fatal(err)
		}
	}

	// Archives are part of the snapshot list, so the parity check lists both
	// and keeps the archive rows.
	listArchives := func(ctx context.Context, b backend.Backend) (any, error) {
		list, err := b.ListSnapshots(ctx, service.ListSnapshotsRequest{Org: "acme"})
		if err != nil {
			return nil, err
		}
		out := make([]service.Snapshot, 0)
		for _, snapshot := range list.Data {
			if snapshot.Kind == "archive" {
				out = append(out, snapshot)
			}
		}
		return out, nil
	}
	runSteps(t, h, []step{
		both("list archives", listArchives),
		both("get archive", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.GetArchive(ctx, archiveIDs["sb-1"], service.RegionScope{Org: "acme"})
		}),
		{
			name: "restore archives",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.RestoreArchive(ctx, archiveIDs["sb-1"], service.RegionScope{Org: "acme"})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.RestoreArchive(ctx, archiveIDs["sb-2"], service.RegionScope{Org: "acme"})
			},
			check: func(t *testing.T, v any) {
				restored, ok := v.(service.RestoredArchive)
				if !ok || restored.Sandbox.ID == "" || restored.Sandbox.Region != "eu-west" ||
					restored.Archive.LastRestoredSandboxID != restored.Sandbox.ID {
					t.Errorf("restored archive = %+v", v)
				}
			},
		},
		both("list archives after restore", listArchives),
		{
			name: "delete archives",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeleteArchive(ctx, archiveIDs["sb-1"], service.RegionScope{Org: "acme"})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeleteArchive(ctx, archiveIDs["sb-2"], service.RegionScope{Org: "acme"})
			},
			compare: true,
		},
		both("list archives after delete", listArchives),
		both("missing archive", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.GetArchive(ctx, archiveIDs["sb-1"], service.RegionScope{Org: "acme"})
		}),
	})
}

func TestMonitoringBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if _, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:        "eu-west",
		AdminURL:    h.fake.URL(),
		EndpointURL: h.fake.URL(),
		Runtime:     "docker",
		AdminToken:  clusterToken,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.local.CheckCluster(ctx, "eu-west"); err != nil {
		t.Fatal(err)
	}

	runSteps(t, h, []step{
		both("cluster health", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ClusterHealth(ctx, "eu-west", 30)
		}),
		both("cluster metrics", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ClusterMetrics(ctx, "eu-west", "24h")
		}),
		both("overview", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.Overview(ctx)
		}),
	})
}

func TestCustomerBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	// One ready cluster to make regions meaningful.
	if _, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:        "eu-west",
		AdminURL:    h.fake.URL(),
		EndpointURL: h.fake.URL(),
		Runtime:     "docker",
		AdminToken:  clusterToken,
	}); err != nil {
		t.Fatal(err)
	}

	getSettings := func(ctx context.Context, b backend.Backend) (any, error) { return b.GetSettings(ctx) }
	getPro := func(ctx context.Context, b backend.Backend) (any, error) { return b.GetPlan(ctx, "pro") }
	getTemp := func(ctx context.Context, b backend.Backend) (any, error) { return b.GetPlan(ctx, "temp") }
	listPlans := func(ctx context.Context, b backend.Backend) (any, error) { return b.ListPlans(ctx) }
	getCustomer := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.GetOrganization(ctx, "customer")
	}
	listSubscriptions := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListSubscriptions(ctx, "customer")
	}
	setSubscription := func(limits service.OptionalInt) callFunc {
		return func(ctx context.Context, b backend.Backend) (any, error) {
			return b.SetSubscription(ctx, "customer", "eu-west", service.SetSubscriptionRequest{
				Plan:         "pro",
				MaxSandboxes: limits,
			})
		}
	}

	runSteps(t, h, []step{
		both("get settings", getSettings),
		{
			name: "set settings",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				mode := "approval"
				return b.UpdateSettings(ctx, service.UpdateSettingsRequest{Signup: &mode})
			},
			remote:  getSettings,
			compare: true,
		},
		{
			name: "create plan",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreatePlan(ctx, service.CreatePlanRequest{
					Slug:         "pro",
					Name:         "Pro",
					MaxSandboxes: intPtr(50),
					MaxVcpus:     intPtr(8),
				})
			},
			remote:  getPro,
			compare: true,
		},
		both("list plans", listPlans),
		both("update plan", func(ctx context.Context, b backend.Backend) (any, error) {
			name := "Pro Plus"
			return b.UpdatePlan(ctx, "pro", service.UpdatePlanRequest{
				Name:     &name,
				MaxVcpus: service.OptionalInt{Set: true},
			})
		}),
		{
			name: "create an organization",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.CreateOrganization(ctx, service.CreateOrganizationRequest{Slug: "customer"})
			},
			remote:  getCustomer,
			compare: true,
		},
		both("subscribe it to the plan in a region", setSubscription(service.OptionalInt{})),
		both("list subscriptions", listSubscriptions),
		both("override a limit", setSubscription(service.OptionalInt{Set: true, Value: intPtr(10)})),
		both("clear a limit", setSubscription(service.OptionalInt{Set: true})),
		both("suspend the organization", func(ctx context.Context, b backend.Backend) (any, error) {
			status := "suspended"
			return b.UpdateOrganization(ctx, "customer", service.UpdateOrganizationRequest{Status: &status})
		}),
		both("restore the organization", func(ctx context.Context, b backend.Backend) (any, error) {
			status := "active"
			return b.UpdateOrganization(ctx, "customer", service.UpdateOrganizationRequest{Status: &status})
		}),
		{
			name: "create an unused plan",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				if _, err := b.CreatePlan(ctx, service.CreatePlanRequest{Slug: "temp2"}); err != nil {
					return nil, err
				}
				return b.CreatePlan(ctx, service.CreatePlanRequest{Slug: "temp"})
			},
			remote:  getTemp,
			compare: true,
		},
		{
			name: "delete the unused plan",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeletePlan(ctx, "temp")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeletePlan(ctx, "temp2")
			},
			compare: true,
		},
		both("list regions", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListRegions(ctx, "")
		}),
		both("listing by status", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListOrganizations(ctx, service.ListOrganizationsRequest{Status: "active"})
		}),
		both("deleting a plan in use", func(ctx context.Context, b backend.Backend) (any, error) {
			return nil, b.DeletePlan(ctx, "pro")
		}),
	})
}

func intPtr(n int64) *int64 { return &n }

func TestSetupLinkBackendsAgree(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if _, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:        "eu-west",
		AdminURL:    h.fake.URL(),
		EndpointURL: h.fake.URL(),
		Runtime:     "docker",
		AdminToken:  clusterToken,
	}); err != nil {
		t.Fatal(err)
	}

	var first, second service.SetupLink
	listLinks := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListSetupLinks(ctx, service.ListSetupLinksRequest{})
	}
	runSteps(t, h, []step{
		{
			name: "create an onboarding link",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.CreateSetupLink(ctx, service.CreateSetupLinkRequest{
					Plan: "free", Region: "eu-west", ExpiresInHours: 24, Note: "local",
				})
				first = v
				return v, err
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				v, err := b.CreateSetupLink(ctx, service.CreateSetupLinkRequest{
					Plan: "free", Region: "eu-west", Note: "remote",
				})
				second = v
				return v, err
			},
			check: func(t *testing.T, v any) {
				link, ok := v.(service.SetupLink)
				if !ok || !strings.HasPrefix(link.Token, "lbs_") || link.Status != "unused" ||
					link.Plan.Slug != "free" || link.Region.Slug != "eu-west" || link.ExpiresAt.IsZero() {
					t.Errorf("setup link = %+v", v)
				}
			},
		},
		both("list onboarding links", listLinks),
		{
			name: "revoke onboarding links",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RevokeSetupLink(ctx, first.ID)
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.RevokeSetupLink(ctx, second.ID)
			},
			compare: true,
		},
		both("list onboarding links after revoke", listLinks),
		both("revoke a missing link", func(ctx context.Context, b backend.Backend) (any, error) {
			return nil, b.RevokeSetupLink(ctx, "missing")
		}),
	})
}

func TestDNSProfileBackendsAgree(t *testing.T) {
	fake := cloudflaretest.New(t)
	const token = "cf_backend_agree_token"
	fake.Token = token
	zoneID := fake.AddZone("example.com")
	h := newHarness(t, service.WithCloudflareURL(fake.URL))

	create := func(ctx context.Context, b backend.Backend) (any, error) {
		if _, err := b.CreateDNSProfile(ctx, service.CreateDNSProfileRequest{
			Name: "cf-extra", Zone: "example.com", APIToken: token,
		}); err != nil {
			return nil, err
		}
		return b.CreateDNSProfile(ctx, service.CreateDNSProfileRequest{
			Name: "cf-eu", Zone: "example.com", APIToken: token, ACMEEmail: "ops@example.com",
		})
	}
	get := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.GetDNSProfile(ctx, "cf-eu")
	}
	list := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListDNSProfiles(ctx)
	}
	test := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.TestDNSProfile(ctx, "cf-eu")
	}

	runSteps(t, h, []step{
		{
			name:    "create a DNS profile",
			local:   create,
			remote:  get,
			compare: true,
			check: func(t *testing.T, v any) {
				p, ok := v.(service.DNSProfile)
				if !ok || p.ZoneID != zoneID || p.Version != 1 || p.TestedAt == nil || p.TokenLast4 != "oken" {
					t.Errorf("profile = %+v", v)
				}
			},
		},
		both("list DNS profiles", list),
		{
			name:    "test a DNS profile",
			local:   test,
			remote:  get,
			compare: true,
		},
		both("DNS profile credentials", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.DNSProfileCredentials(ctx, "cf-eu")
		}),
		{
			name: "rename a DNS profile",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				name := "cf-west"
				return b.UpdateDNSProfile(ctx, "cf-eu", service.UpdateDNSProfileRequest{Name: &name})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.GetDNSProfile(ctx, "cf-west")
			},
			compare: true,
		},
		{
			name: "delete a DNS profile",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeleteDNSProfile(ctx, "cf-west")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeleteDNSProfile(ctx, "cf-extra")
			},
			compare: true,
		},
		both("list DNS profiles after delete", list),
		both("missing DNS profile", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.GetDNSProfile(ctx, "cf-west")
		}),
		both("a refused token", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.CreateDNSProfile(ctx, service.CreateDNSProfileRequest{
				Name: "cf-bad", Zone: "example.com", APIToken: "wrong",
			})
		}),
	})
}

func TestStorageProfileBackendsAgree(t *testing.T) {
	fake := objstoretest.New(t)
	fake.AddBucket("assets")
	const secret = "objstore_backend_secret"
	h := newHarness(t)

	create := func(ctx context.Context, b backend.Backend) (any, error) {
		if _, err := b.CreateStorageProfile(ctx, service.CreateStorageProfileRequest{
			Name: "backups-extra", Endpoint: fake.URL, Region: "us-east-1", Bucket: "assets",
			AccessKeyID: fake.AccessKeyID, SecretAccessKey: secret,
		}); err != nil {
			return nil, err
		}
		return b.CreateStorageProfile(ctx, service.CreateStorageProfileRequest{
			Name: "backups", Endpoint: fake.URL, Region: "us-east-1", Bucket: "assets",
			AccessKeyID: fake.AccessKeyID, SecretAccessKey: secret,
		})
	}
	get := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.GetStorageProfile(ctx, "backups")
	}
	list := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ListStorageProfiles(ctx)
	}
	test := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.TestStorageProfile(ctx, "backups")
	}

	runSteps(t, h, []step{
		{
			name:    "create a storage profile",
			local:   create,
			remote:  get,
			compare: true,
			check: func(t *testing.T, v any) {
				p, ok := v.(service.StorageProfile)
				if !ok || p.Version != 1 || p.TestedAt == nil || !p.PathStyle ||
					p.SecretLast4 != "cret" || p.Region != "us-east-1" {
					t.Errorf("profile = %+v", v)
				}
			},
		},
		both("list storage profiles", list),
		{
			name:    "test a storage profile",
			local:   test,
			remote:  get,
			compare: true,
		},
		both("storage profile credentials", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.StorageProfileCredentials(ctx, "backups")
		}),
		{
			name: "rename a storage profile",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				name := "backups-west"
				return b.UpdateStorageProfile(ctx, "backups", service.UpdateStorageProfileRequest{Name: &name})
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.GetStorageProfile(ctx, "backups-west")
			},
			compare: true,
		},
		{
			name: "delete a storage profile",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeleteStorageProfile(ctx, "backups-west")
			},
			remote: func(ctx context.Context, b backend.Backend) (any, error) {
				return nil, b.DeleteStorageProfile(ctx, "backups-extra")
			},
			compare: true,
		},
		both("list storage profiles after delete", list),
		both("missing storage profile", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.GetStorageProfile(ctx, "backups-west")
		}),
		both("a missing bucket", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.CreateStorageProfile(ctx, service.CreateStorageProfileRequest{
				Name: "bad", Endpoint: fake.URL, Region: "us-east-1", Bucket: "missing",
				AccessKeyID: fake.AccessKeyID, SecretAccessKey: secret,
			})
		}),
	})
}

func TestNodeSettingsBackendsAgree(t *testing.T) {
	fake := objstoretest.New(t)
	fake.AddBucket("assets")
	const secret = "objstore_node_settings_secret"
	h := newHarness(t)
	ctx := context.Background()

	if _, err := h.local.CreateStorageProfile(ctx, service.CreateStorageProfileRequest{
		Name: "s3-main", Endpoint: fake.URL, Region: "us-east-1", Bucket: "assets",
		Prefix: "lewbox", AccessKeyID: fake.AccessKeyID, SecretAccessKey: secret,
	}); err != nil {
		t.Fatal(err)
	}
	detail, err := h.local.AddCluster(ctx, service.AddClusterRequest{
		Slug:           "eu-west",
		AdminURL:       h.fake.URL(),
		EndpointURL:    h.fake.URL(),
		Runtime:        "docker",
		StorageProfile: "s3-main",
		StopPolicy:     "archive",
		AdminToken:     clusterToken,
	})
	if err != nil {
		t.Fatal(err)
	}

	nodeSettings := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.ClusterNodeSettings(ctx, "eu-west")
	}
	report := func(ctx context.Context, b backend.Backend) (any, error) {
		name, runtime := "s3-main", "docker"
		return b.ReportNodeSettings(ctx, "node-a", service.ReportNodeSettingsRequest{
			StorageProfile: &name, StorageVersion: 1, PolicyRuntime: &runtime,
			Advanced: func() *service.AdvancedSettings { d := service.DefaultAdvancedSettings(); return &d }(),
		})
	}
	getNode := func(ctx context.Context, b backend.Backend) (any, error) {
		return b.GetNode(ctx, "node-a")
	}

	runSteps(t, h, []step{
		both("cluster node settings", nodeSettings),
		{
			name: "node settings carry the bucket secret",
			local: func(ctx context.Context, b backend.Backend) (any, error) {
				return b.ClusterNodeSettings(ctx, "eu-west")
			},
			remote:  nodeSettings,
			compare: true,
			check: func(t *testing.T, v any) {
				settings, ok := v.(service.NodeSettings)
				if !ok || settings.Storage == nil || settings.DNS != nil {
					t.Fatalf("settings = %+v", v)
				}
				st := settings.Storage
				if st.Profile != "s3-main" || st.Version != 1 || st.SecretAccessKey != secret ||
					st.RootDirectory != "/lewbox/clusters/"+detail.ID || !st.PathStyle {
					t.Errorf("storage = %+v", st)
				}
			},
		},
		{
			name:    "report node settings",
			local:   report,
			remote:  getNode,
			compare: true,
			check: func(t *testing.T, v any) {
				node, ok := v.(service.Node)
				if !ok || node.Settings == nil || node.Settings.AppliedAt == nil || node.Settings.Outdated {
					t.Fatalf("node = %+v", v)
				}
			},
		},
		both("list nodes after a report", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ListNodes(ctx, service.ListNodesRequest{Cluster: "eu-west"})
		}),
		both("get cluster with storage", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.GetCluster(ctx, "eu-west")
		}),
		both("node settings without a cluster", func(ctx context.Context, b backend.Backend) (any, error) {
			return b.ClusterNodeSettings(ctx, "missing")
		}),
	})
}

func TestLocalAuthHasNoSession(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	if _, err := h.local.Login(ctx, service.LoginRequest{Email: adminEmail, Password: adminPassword}); err == nil {
		t.Fatal("local login succeeded")
	} else if se, ok := errors.AsType[*service.Error](err); !ok || se.Code != service.CodeInvalid {
		t.Fatalf("local login error = %v", err)
	}
	if _, err := h.local.Logout(ctx); err == nil {
		t.Fatal("local logout succeeded")
	} else if se, ok := errors.AsType[*service.Error](err); !ok || se.Code != service.CodeBadRequest {
		t.Fatalf("local logout error = %v", err)
	}
	me, err := h.local.Me(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if me.Via != "local" || me.User != nil {
		t.Errorf("local Me = %+v", me)
	}
}

func TestRemoteSessionAndLogout(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	me, err := h.remote.Me(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if me.Via != "session" || me.User == nil || me.User.Email != adminEmail {
		t.Fatalf("remote Me = %+v", me)
	}
	if _, err := h.remote.Logout(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := h.remote.Me(ctx); err == nil {
		t.Fatal("Me still works after logout")
	}
}

// TestPreconditionErrorBytes proves remote errors keep the server's details
// bytes, so local and remote CLIs print the same body.
func TestPreconditionErrorBytes(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	req := service.AddClusterRequest{
		Slug:       "unreachable",
		AdminURL:   "http://127.0.0.1:1",
		Runtime:    "docker",
		AdminToken: "avm_test",
	}
	_, localErr := h.local.AddCluster(ctx, req)
	_, remoteErr := h.remote.AddCluster(ctx, req)
	if localErr == nil || remoteErr == nil {
		t.Fatalf("expected both calls to fail: local %v, remote %v", localErr, remoteErr)
	}
	localBody := errorBody(t, localErr)
	remoteBody := errorBody(t, remoteErr)
	if localBody != remoteBody {
		t.Fatalf("error bodies differ:\nlocal:  %s\nremote: %s", localBody, remoteBody)
	}
}

func errorBody(t *testing.T, err error) string {
	t.Helper()
	var buf bytes.Buffer
	_, body := httpapi.ErrorFrom(err)
	if err := httpapi.Encode(&buf, body); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
