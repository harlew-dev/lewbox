// Package client implements backend.Backend over the Lewbox HTTP API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/harlew-dev/lewbox/internal/backend"
	"github.com/harlew-dev/lewbox/internal/service"
)

const (
	// defaultTimeout bounds ordinary calls.
	defaultTimeout = 30 * time.Second
	// longTimeout bounds the calls that talk to AerolVM.
	longTimeout = 120 * time.Second
	// lifecycleTimeout bounds a stop, delete or restore, which the server
	// gives five minutes (a Firecracker stop writes the VM's memory to disk).
	lifecycleTimeout = 6 * time.Minute
)

// Client calls a Lewbox server. It implements backend.Backend.
type Client struct {
	baseURL string
	token   string
	http    *http.Client

	// An admin key's own workspace is read from GET /v0/profile once, the
	// first time a workspace route is called without one.
	orgMu        sync.Mutex
	orgLoaded    bool
	orgWorkspace string
}

var _ backend.Backend = (*Client)(nil)

// New returns a client for baseURL that sends token as a bearer credential.
// A nil http.Client gets a default one; timeouts are applied per call.
func New(baseURL, token string, hc *http.Client) *Client {
	if hc == nil {
		hc = &http.Client{}
	}
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), token: token, http: hc}
}

// Health reports whether the server is up.
func (c *Client) Health(ctx context.Context) (service.HealthResponse, error) {
	var out service.HealthResponse
	err := c.do(ctx, http.MethodGet, "/v0/health", nil, &out, defaultTimeout)
	return out, err
}

// Login checks an email and password and starts a session.
func (c *Client) Login(ctx context.Context, req service.LoginRequest) (service.LoginResponse, error) {
	var out service.LoginResponse
	err := c.do(ctx, http.MethodPost, "/v0/auth/login", req, &out, defaultTimeout)
	return out, err
}

// Logout ends the caller's session.
func (c *Client) Logout(ctx context.Context) (service.LogoutResponse, error) {
	var out service.LogoutResponse
	err := c.do(ctx, http.MethodPost, "/v0/auth/logout", nil, &out, defaultTimeout)
	return out, err
}

// Me describes the caller.
func (c *Client) Me(ctx context.Context) (service.Me, error) {
	var out service.Me
	err := c.do(ctx, http.MethodGet, "/v0/profile", nil, &out, defaultTimeout)
	return out, err
}

// CreateAccessToken creates an access token and returns it once.
func (c *Client) CreateAccessToken(ctx context.Context, req service.CreateAccessTokenRequest) (service.NewAccessToken, error) {
	var out service.NewAccessToken
	err := c.do(ctx, http.MethodPost, "/v0/access-tokens", req, &out, defaultTimeout)
	return out, err
}

// ListAccessTokens returns an account's access tokens; user "" is the
// caller's own account.
func (c *Client) ListAccessTokens(ctx context.Context, req service.ListAccessTokensRequest) (service.AccessTokenList, error) {
	query := url.Values{}
	if req.User != "" {
		query.Set("user", req.User)
	}
	if req.Status != "" {
		query.Set("status", req.Status)
	}
	addListQuery(query, req.ListQuery)
	var out service.AccessTokenList
	err := c.do(ctx, http.MethodGet, withQuery("/v0/access-tokens", query), nil, &out, defaultTimeout)
	return out, err
}

// RevokeAccessToken revokes an access token.
func (c *Client) RevokeAccessToken(ctx context.Context, user, ref string) error {
	return c.do(ctx, http.MethodDelete, "/v0/access-tokens/"+url.PathEscape(ref)+userQuery(user), nil, nil, defaultTimeout)
}

// userQuery is "?user=<ref>", or nothing for the caller's own account.
func userQuery(user string) string {
	if user == "" {
		return ""
	}
	return "?" + url.Values{"user": {user}}.Encode()
}

// addListQuery adds a list's paging, search and sort. Empty values are left
// out, so the server applies its defaults.
func addListQuery(query url.Values, q service.ListQuery) {
	for name, value := range map[string]string{
		"page":     q.Page,
		"per_page": q.PerPage,
		"q":        q.Q,
		"sort":     q.Sort,
	} {
		if value != "" {
			query.Set(name, value)
		}
	}
}

// withQuery appends a query string to a path.
func withQuery(path string, query url.Values) string {
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}

// CreateUser creates an account.
func (c *Client) CreateUser(ctx context.Context, req service.CreateUserRequest) (service.User, error) {
	var out service.User
	err := c.do(ctx, http.MethodPost, "/v0/users", req, &out, defaultTimeout)
	return out, err
}

// ListUsers returns every account.
func (c *Client) ListUsers(ctx context.Context, req service.ListUsersRequest) (service.UserList, error) {
	query := url.Values{}
	if req.Status != "" {
		query.Set("status", req.Status)
	}
	if req.Role != "" {
		query.Set("role", req.Role)
	}
	addListQuery(query, req.ListQuery)
	var out service.UserList
	err := c.do(ctx, http.MethodGet, withQuery("/v0/users", query), nil, &out, defaultTimeout)
	return out, err
}

// ListEvents returns one cursor page of the audit trail.
func (c *Client) ListEvents(ctx context.Context, req service.ListEventsRequest) (service.EventList, error) {
	query := url.Values{}
	for name, value := range map[string]string{
		"before":       req.Before,
		"actor":        req.Actor,
		"organization": req.Organization,
		"action":       req.Action,
		"from":         req.From,
		"to":           req.To,
	} {
		if strings.TrimSpace(value) != "" {
			query.Set(name, value)
		}
	}
	if req.Limit > 0 {
		query.Set("limit", strconv.Itoa(req.Limit))
	}
	path := "/v0/events"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var out service.EventList
	err := c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// GetUser returns an account by ID or email.
func (c *Client) GetUser(ctx context.Context, ref string) (service.User, error) {
	var out service.User
	err := c.do(ctx, http.MethodGet, "/v0/users/"+url.PathEscape(ref), nil, &out, defaultTimeout)
	return out, err
}

// RemoveUser removes an account.
func (c *Client) RemoveUser(ctx context.Context, ref string) error {
	return c.do(ctx, http.MethodDelete, "/v0/users/"+url.PathEscape(ref), nil, nil, defaultTimeout)
}

// DisableUser blocks sign-in.
func (c *Client) DisableUser(ctx context.Context, ref string) (service.User, error) {
	var out service.User
	err := c.do(ctx, http.MethodPost, "/v0/users/"+url.PathEscape(ref)+"/suspension", nil, &out, defaultTimeout)
	return out, err
}

// EnableUser allows sign-in again.
func (c *Client) EnableUser(ctx context.Context, ref string) error {
	return c.do(ctx, http.MethodDelete, "/v0/users/"+url.PathEscape(ref)+"/suspension", nil, nil, defaultTimeout)
}

// SetPassword changes an account's password.
func (c *Client) SetPassword(ctx context.Context, ref string, req service.SetPasswordRequest) (service.User, error) {
	var out service.User
	err := c.do(ctx, http.MethodPatch, "/v0/users/"+url.PathEscape(ref)+"/password", req, &out, defaultTimeout)
	return out, err
}

// AddCluster registers and validates a cluster.
func (c *Client) AddCluster(ctx context.Context, req service.AddClusterRequest) (service.ClusterDetail, error) {
	var out service.ClusterDetail
	err := c.do(ctx, http.MethodPost, "/v0/clusters", req, &out, longTimeout)
	return out, err
}

// ListClusters returns every cluster.
func (c *Client) ListClusters(ctx context.Context) (service.ClusterList, error) {
	var out service.ClusterList
	err := c.do(ctx, http.MethodGet, "/v0/clusters", nil, &out, defaultTimeout)
	return out, err
}

// GetCluster returns a cluster by ID or slug.
func (c *Client) GetCluster(ctx context.Context, ref string) (service.ClusterDetail, error) {
	var out service.ClusterDetail
	err := c.do(ctx, http.MethodGet, "/v0/clusters/"+url.PathEscape(ref), nil, &out, defaultTimeout)
	return out, err
}

// UpdateCluster changes a cluster's DNS settings.
func (c *Client) UpdateCluster(ctx context.Context, ref string, req service.UpdateClusterRequest) (service.ClusterDetail, error) {
	var out service.ClusterDetail
	err := c.do(ctx, http.MethodPatch, "/v0/clusters/"+url.PathEscape(ref), req, &out, defaultTimeout)
	return out, err
}

// CheckCluster runs the cluster checks now.
func (c *Client) CheckCluster(ctx context.Context, ref string) (service.ClusterDetail, error) {
	var out service.ClusterDetail
	err := c.do(ctx, http.MethodPost, "/v0/clusters/"+url.PathEscape(ref)+"/check", nil, &out, longTimeout)
	return out, err
}

// ClusterHealth returns a cluster's uptime history.
func (c *Client) ClusterHealth(ctx context.Context, ref string, days int) (service.ClusterHealth, error) {
	path := "/v0/clusters/" + url.PathEscape(ref) + "/health?days=" + strconv.Itoa(days)
	var out service.ClusterHealth
	err := c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// ClusterMetrics returns a cluster's node metrics for a range.
func (c *Client) ClusterMetrics(ctx context.Context, ref, rng string) (service.ClusterMetrics, error) {
	path := "/v0/clusters/" + url.PathEscape(ref) + "/metrics?range=" + url.QueryEscape(rng)
	var out service.ClusterMetrics
	err := c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// Overview returns the console home.
func (c *Client) Overview(ctx context.Context) (service.Overview, error) {
	var out service.Overview
	err := c.do(ctx, http.MethodGet, "/v0/overview", nil, &out, defaultTimeout)
	return out, err
}

// RemoveCluster unregisters a cluster.
func (c *Client) RemoveCluster(ctx context.Context, ref string, force bool) error {
	path := "/v0/clusters/" + url.PathEscape(ref) + "?force=" + strconv.FormatBool(force)
	return c.do(ctx, http.MethodDelete, path, nil, nil, defaultTimeout)
}

// ResolveCluster finds a cluster by cluster or node reference. A ref may
// contain "/" (cluster/<x>), so it travels as a query parameter.
func (c *Client) ResolveCluster(ctx context.Context, ref string) (service.Cluster, error) {
	var out service.Cluster
	err := c.do(ctx, http.MethodGet, "/v0/clusters/resolve?cluster="+url.QueryEscape(ref), nil, &out, defaultTimeout)
	return out, err
}

// CreateJoinToken mints a join token on the cluster.
func (c *Client) CreateJoinToken(ctx context.Context, ref string, req service.JoinTokenRequest) (service.JoinToken, error) {
	var out service.JoinToken
	err := c.do(ctx, http.MethodPost, "/v0/clusters/"+url.PathEscape(ref)+"/join-tokens", req, &out, defaultTimeout)
	return out, err
}

// ClusterNodeSettings returns what a cluster's nodes must apply, with the
// profiles' secrets.
func (c *Client) ClusterNodeSettings(ctx context.Context, ref string) (service.NodeSettings, error) {
	var out service.NodeSettings
	err := c.do(ctx, http.MethodGet, "/v0/clusters/"+url.PathEscape(ref)+"/node-settings", nil, &out, defaultTimeout)
	return out, err
}

// GetClusterUpgrade returns the cluster's current rollout.
func (c *Client) GetClusterUpgrade(ctx context.Context, ref string) (service.ClusterUpgrade, error) {
	var out service.ClusterUpgrade
	err := c.do(ctx, http.MethodGet, "/v0/clusters/"+url.PathEscape(ref)+"/upgrade", nil, &out, defaultTimeout)
	return out, err
}

// PlanClusterUpgrade says what an upgrade would do, and changes nothing.
func (c *Client) PlanClusterUpgrade(ctx context.Context, ref string, req service.PlanClusterUpgradeRequest) (service.ClusterUpgradePlan, error) {
	query := url.Values{}
	if req.Version != "" {
		query.Set("version", req.Version)
	}
	if req.Batch != "" {
		query.Set("batch", req.Batch)
	}
	if req.PauseAfter > 0 {
		query.Set("pause_after", strconv.Itoa(req.PauseAfter))
	}
	var out service.ClusterUpgradePlan
	err := c.do(ctx, http.MethodGet, withQuery("/v0/clusters/"+url.PathEscape(ref)+"/upgrade/plan", query), nil, &out, longTimeout)
	return out, err
}

// StartClusterUpgrade starts a rolling upgrade.
func (c *Client) StartClusterUpgrade(ctx context.Context, ref string, req service.StartClusterUpgradeRequest) (service.ClusterUpgrade, error) {
	var out service.ClusterUpgrade
	err := c.do(ctx, http.MethodPost, "/v0/clusters/"+url.PathEscape(ref)+"/upgrade", req, &out, longTimeout)
	return out, err
}

// StopClusterUpgrade finishes the nodes in progress and starts no more.
func (c *Client) StopClusterUpgrade(ctx context.Context, ref string) (service.ClusterUpgrade, error) {
	return c.upgradeCommand(ctx, ref, "stop")
}

// ResumeClusterUpgrade goes on after a pause.
func (c *Client) ResumeClusterUpgrade(ctx context.Context, ref string) (service.ClusterUpgrade, error) {
	return c.upgradeCommand(ctx, ref, "resume")
}

// RollbackClusterUpgrade puts every node back on the previous version.
func (c *Client) RollbackClusterUpgrade(ctx context.Context, ref string) (service.ClusterUpgrade, error) {
	return c.upgradeCommand(ctx, ref, "rollback")
}

// FinalizeClusterUpgrade turns the new version on for good.
func (c *Client) FinalizeClusterUpgrade(ctx context.Context, ref string) (service.ClusterUpgrade, error) {
	return c.upgradeCommand(ctx, ref, "finalize")
}

func (c *Client) upgradeCommand(ctx context.Context, ref, command string) (service.ClusterUpgrade, error) {
	var out service.ClusterUpgrade
	err := c.do(ctx, http.MethodPost, "/v0/clusters/"+url.PathEscape(ref)+"/upgrade/"+command, nil, &out, longTimeout)
	return out, err
}

// AddNode registers a node.
func (c *Client) AddNode(ctx context.Context, req service.AddNodeRequest) (service.Node, error) {
	var out service.Node
	err := c.do(ctx, http.MethodPost, "/v0/nodes", req, &out, defaultTimeout)
	return out, err
}

// ListNodes returns nodes, optionally filtered by cluster.
func (c *Client) ListNodes(ctx context.Context, req service.ListNodesRequest) (service.NodeList, error) {
	query := url.Values{}
	if req.Cluster != "" {
		query.Set("cluster", req.Cluster)
	}
	if req.Role != "" {
		query.Set("role", req.Role)
	}
	addListQuery(query, req.ListQuery)
	var out service.NodeList
	err := c.do(ctx, http.MethodGet, withQuery("/v0/nodes", query), nil, &out, defaultTimeout)
	return out, err
}

// GetNode returns a node by ID or name.
func (c *Client) GetNode(ctx context.Context, ref string) (service.Node, error) {
	var out service.Node
	err := c.do(ctx, http.MethodGet, "/v0/nodes/"+url.PathEscape(ref), nil, &out, defaultTimeout)
	return out, err
}

// RemoveNode removes a node.
func (c *Client) RemoveNode(ctx context.Context, ref string, req service.RemoveNodeRequest) error {
	path := "/v0/nodes/" + url.PathEscape(ref) + "?force=" + strconv.FormatBool(req.Force)
	return c.do(ctx, http.MethodDelete, path, nil, nil, defaultTimeout)
}

// ReportNodeSettings records the profile versions a node applied.
func (c *Client) ReportNodeSettings(ctx context.Context, ref string, req service.ReportNodeSettingsRequest) (service.Node, error) {
	var out service.Node
	err := c.do(ctx, http.MethodPatch, "/v0/nodes/"+url.PathEscape(ref)+"/settings", req, &out, defaultTimeout)
	return out, err
}

// ListOrganizations returns organizations.
func (c *Client) ListOrganizations(ctx context.Context, req service.ListOrganizationsRequest) (service.OrganizationList, error) {
	query := url.Values{}
	if req.User != "" {
		query.Set("user", req.User)
	}
	if req.Status != "" {
		query.Set("status", req.Status)
	}
	if req.Region != "" {
		query.Set("region", req.Region)
	}
	if req.Plan != "" {
		query.Set("plan", req.Plan)
	}
	addListQuery(query, req.ListQuery)
	var out service.OrganizationList
	err := c.do(ctx, http.MethodGet, withQuery("/v0/organizations", query), nil, &out, defaultTimeout)
	return out, err
}

// CreateOrganization creates an organization.
func (c *Client) CreateOrganization(ctx context.Context, req service.CreateOrganizationRequest) (service.Organization, error) {
	var out service.Organization
	err := c.do(ctx, http.MethodPost, "/v0/organizations", req, &out, defaultTimeout)
	return out, err
}

// GetOrganization returns an organization by ID or slug. With no ref and an
// admin key, it looks up the key's own workspace.
func (c *Client) GetOrganization(ctx context.Context, ref string) (service.Organization, error) {
	path, err := c.workspacePath(ctx, ref, "")
	if err != nil {
		return service.Organization{}, err
	}
	var out service.Organization
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// UpdateOrganization renames, suspends or restores an organization.
func (c *Client) UpdateOrganization(ctx context.Context, ref string, req service.UpdateOrganizationRequest) (service.Organization, error) {
	path, err := c.workspacePath(ctx, ref, "")
	if err != nil {
		return service.Organization{}, err
	}
	var out service.Organization
	err = c.do(ctx, http.MethodPatch, path, req, &out, defaultTimeout)
	return out, err
}

// ListRegions returns the regions a caller can use.
func (c *Client) ListRegions(ctx context.Context, org string) (service.RegionList, error) {
	path, err := c.scopedPath(ctx, org, "/regions", "/v0/regions")
	if err != nil {
		return service.RegionList{}, err
	}
	var out service.RegionList
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// GetSettings returns the instance settings.
func (c *Client) GetSettings(ctx context.Context) (service.Settings, error) {
	var out service.Settings
	err := c.do(ctx, http.MethodGet, "/v0/settings", nil, &out, defaultTimeout)
	return out, err
}

// UpdateSettings changes the instance settings.
func (c *Client) UpdateSettings(ctx context.Context, req service.UpdateSettingsRequest) (service.Settings, error) {
	var out service.Settings
	err := c.do(ctx, http.MethodPatch, "/v0/settings", req, &out, defaultTimeout)
	return out, err
}

// CreateSetupLink mints a single-use onboarding link; its token is only in
// this response.
func (c *Client) CreateSetupLink(ctx context.Context, req service.CreateSetupLinkRequest) (service.SetupLink, error) {
	var out service.SetupLink
	err := c.do(ctx, http.MethodPost, "/v0/setup-links", req, &out, defaultTimeout)
	return out, err
}

// ListSetupLinks returns every setup link, newest first, without tokens.
func (c *Client) ListSetupLinks(ctx context.Context, req service.ListSetupLinksRequest) (service.SetupLinkList, error) {
	query := url.Values{}
	if req.Status != "" {
		query.Set("status", req.Status)
	}
	if req.Plan != "" {
		query.Set("plan", req.Plan)
	}
	if req.Region != "" {
		query.Set("region", req.Region)
	}
	addListQuery(query, req.ListQuery)
	var out service.SetupLinkList
	err := c.do(ctx, http.MethodGet, withQuery("/v0/setup-links", query), nil, &out, defaultTimeout)
	return out, err
}

// RevokeSetupLink deletes an unused setup link.
func (c *Client) RevokeSetupLink(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/v0/setup-links/"+url.PathEscape(id), nil, nil, defaultTimeout)
}

// ListPlans returns every plan.
func (c *Client) ListPlans(ctx context.Context) (service.PlanList, error) {
	var out service.PlanList
	err := c.do(ctx, http.MethodGet, "/v0/plans", nil, &out, defaultTimeout)
	return out, err
}

// GetPlan returns a plan by ID or slug.
func (c *Client) GetPlan(ctx context.Context, ref string) (service.Plan, error) {
	var out service.Plan
	err := c.do(ctx, http.MethodGet, "/v0/plans/"+url.PathEscape(ref), nil, &out, defaultTimeout)
	return out, err
}

// CreatePlan adds a plan.
func (c *Client) CreatePlan(ctx context.Context, req service.CreatePlanRequest) (service.Plan, error) {
	var out service.Plan
	err := c.do(ctx, http.MethodPost, "/v0/plans", req, &out, defaultTimeout)
	return out, err
}

// UpdatePlan changes a plan.
func (c *Client) UpdatePlan(ctx context.Context, ref string, req service.UpdatePlanRequest) (service.Plan, error) {
	var out service.Plan
	err := c.do(ctx, http.MethodPatch, "/v0/plans/"+url.PathEscape(ref), req, &out, defaultTimeout)
	return out, err
}

// DeletePlan removes a plan that no subscription uses.
func (c *Client) DeletePlan(ctx context.Context, ref string) error {
	return c.do(ctx, http.MethodDelete, "/v0/plans/"+url.PathEscape(ref), nil, nil, defaultTimeout)
}

// ListDNSProfiles returns every DNS profile.
func (c *Client) ListDNSProfiles(ctx context.Context) (service.DNSProfileList, error) {
	var out service.DNSProfileList
	err := c.do(ctx, http.MethodGet, "/v0/dns-profiles", nil, &out, defaultTimeout)
	return out, err
}

// GetDNSProfile returns a DNS profile by ID or name.
func (c *Client) GetDNSProfile(ctx context.Context, ref string) (service.DNSProfile, error) {
	var out service.DNSProfile
	err := c.do(ctx, http.MethodGet, "/v0/dns-profiles/"+url.PathEscape(ref), nil, &out, defaultTimeout)
	return out, err
}

// CreateDNSProfile saves and tests a DNS profile.
func (c *Client) CreateDNSProfile(ctx context.Context, req service.CreateDNSProfileRequest) (service.DNSProfile, error) {
	var out service.DNSProfile
	err := c.do(ctx, http.MethodPost, "/v0/dns-profiles", req, &out, defaultTimeout)
	return out, err
}

// UpdateDNSProfile changes a DNS profile.
func (c *Client) UpdateDNSProfile(ctx context.Context, ref string, req service.UpdateDNSProfileRequest) (service.DNSProfile, error) {
	var out service.DNSProfile
	err := c.do(ctx, http.MethodPatch, "/v0/dns-profiles/"+url.PathEscape(ref), req, &out, defaultTimeout)
	return out, err
}

// DeleteDNSProfile removes a DNS profile no cluster uses.
func (c *Client) DeleteDNSProfile(ctx context.Context, ref string) error {
	return c.do(ctx, http.MethodDelete, "/v0/dns-profiles/"+url.PathEscape(ref), nil, nil, defaultTimeout)
}

// TestDNSProfile tests a DNS profile's token now.
func (c *Client) TestDNSProfile(ctx context.Context, ref string) (service.DNSProfile, error) {
	var out service.DNSProfile
	err := c.do(ctx, http.MethodPost, "/v0/dns-profiles/"+url.PathEscape(ref)+"/check", nil, &out, defaultTimeout)
	return out, err
}

// DNSProfileCredentials returns a DNS profile's token, for a node.
func (c *Client) DNSProfileCredentials(ctx context.Context, ref string) (service.DNSProfileCredentials, error) {
	var out service.DNSProfileCredentials
	err := c.do(ctx, http.MethodPost, "/v0/dns-profiles/"+url.PathEscape(ref)+"/credentials", nil, &out, defaultTimeout)
	return out, err
}

// ListStorageProfiles returns every storage profile.
func (c *Client) ListStorageProfiles(ctx context.Context) (service.StorageProfileList, error) {
	var out service.StorageProfileList
	err := c.do(ctx, http.MethodGet, "/v0/storage-profiles", nil, &out, defaultTimeout)
	return out, err
}

// GetStorageProfile returns a storage profile by ID or name.
func (c *Client) GetStorageProfile(ctx context.Context, ref string) (service.StorageProfile, error) {
	var out service.StorageProfile
	err := c.do(ctx, http.MethodGet, "/v0/storage-profiles/"+url.PathEscape(ref), nil, &out, defaultTimeout)
	return out, err
}

// CreateStorageProfile saves and tests a storage profile.
func (c *Client) CreateStorageProfile(ctx context.Context, req service.CreateStorageProfileRequest) (service.StorageProfile, error) {
	var out service.StorageProfile
	err := c.do(ctx, http.MethodPost, "/v0/storage-profiles", req, &out, defaultTimeout)
	return out, err
}

// UpdateStorageProfile changes a storage profile.
func (c *Client) UpdateStorageProfile(ctx context.Context, ref string, req service.UpdateStorageProfileRequest) (service.StorageProfile, error) {
	var out service.StorageProfile
	err := c.do(ctx, http.MethodPatch, "/v0/storage-profiles/"+url.PathEscape(ref), req, &out, defaultTimeout)
	return out, err
}

// DeleteStorageProfile removes a storage profile no cluster uses.
func (c *Client) DeleteStorageProfile(ctx context.Context, ref string) error {
	return c.do(ctx, http.MethodDelete, "/v0/storage-profiles/"+url.PathEscape(ref), nil, nil, defaultTimeout)
}

// TestStorageProfile tests a storage profile's bucket and key now.
func (c *Client) TestStorageProfile(ctx context.Context, ref string) (service.StorageProfile, error) {
	var out service.StorageProfile
	err := c.do(ctx, http.MethodPost, "/v0/storage-profiles/"+url.PathEscape(ref)+"/check", nil, &out, defaultTimeout)
	return out, err
}

// StorageProfileCredentials returns a storage profile's secret key, for a
// node.
func (c *Client) StorageProfileCredentials(ctx context.Context, ref string) (service.StorageProfileCredentials, error) {
	var out service.StorageProfileCredentials
	err := c.do(ctx, http.MethodPost, "/v0/storage-profiles/"+url.PathEscape(ref)+"/credentials", nil, &out, defaultTimeout)
	return out, err
}

// ListSubscriptions returns an organization's subscriptions.
func (c *Client) ListSubscriptions(ctx context.Context, org string) (service.SubscriptionList, error) {
	path, err := c.workspacePath(ctx, org, "/subscriptions")
	if err != nil {
		return service.SubscriptionList{}, err
	}
	var out service.SubscriptionList
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// SetSubscription creates or changes a subscription.
func (c *Client) SetSubscription(ctx context.Context, org, region string, req service.SetSubscriptionRequest) (service.Subscription, error) {
	path, err := c.workspacePath(ctx, org, "/subscriptions/"+url.PathEscape(region))
	if err != nil {
		return service.Subscription{}, err
	}
	var out service.Subscription
	err = c.do(ctx, http.MethodPatch, path, req, &out, defaultTimeout)
	return out, err
}

// DeleteSubscription removes a subscription.
func (c *Client) DeleteSubscription(ctx context.Context, org, region string, force bool) error {
	path, err := c.workspacePath(ctx, org, "/subscriptions/"+url.PathEscape(region)+"?force="+strconv.FormatBool(force))
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, path, nil, nil, defaultTimeout)
}

// ListMembers returns an organization's members.
func (c *Client) ListMembers(ctx context.Context, req service.ListMembersRequest) (service.MemberList, error) {
	query := url.Values{}
	if req.Role != "" {
		query.Set("role", req.Role)
	}
	addListQuery(query, req.ListQuery)
	path, err := c.workspacePath(ctx, req.Org, withQuery("/members", query))
	if err != nil {
		return service.MemberList{}, err
	}
	var out service.MemberList
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// AddMember adds an account to an organization.
func (c *Client) AddMember(ctx context.Context, org string, req service.AddMemberRequest) (service.Member, error) {
	path, err := c.workspacePath(ctx, org, "/members")
	if err != nil {
		return service.Member{}, err
	}
	var out service.Member
	err = c.do(ctx, http.MethodPost, path, req, &out, defaultTimeout)
	return out, err
}

// SetMemberRole changes a member's role.
func (c *Client) SetMemberRole(ctx context.Context, org, ref string, req service.SetMemberRoleRequest) (service.Member, error) {
	path, err := c.workspacePath(ctx, org, "/members/"+url.PathEscape(ref))
	if err != nil {
		return service.Member{}, err
	}
	var out service.Member
	err = c.do(ctx, http.MethodPatch, path, req, &out, defaultTimeout)
	return out, err
}

// RemoveMember removes a member.
func (c *Client) RemoveMember(ctx context.Context, org, ref string) error {
	path, err := c.workspacePath(ctx, org, "/members/"+url.PathEscape(ref))
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, path, nil, nil, defaultTimeout)
}

// ListAdminKeys returns an organization's admin keys.
func (c *Client) ListAdminKeys(ctx context.Context, req service.ListAdminKeysRequest) (service.AdminKeyList, error) {
	query := url.Values{}
	if req.Status != "" {
		query.Set("status", req.Status)
	}
	addListQuery(query, req.ListQuery)
	path, err := c.workspacePath(ctx, req.Org, withQuery("/admin-keys", query))
	if err != nil {
		return service.AdminKeyList{}, err
	}
	var out service.AdminKeyList
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// CreateAdminKey creates an admin key and returns its token once.
func (c *Client) CreateAdminKey(ctx context.Context, org string, req service.CreateAdminKeyRequest) (service.NewAdminKey, error) {
	path, err := c.workspacePath(ctx, org, "/admin-keys")
	if err != nil {
		return service.NewAdminKey{}, err
	}
	var out service.NewAdminKey
	err = c.do(ctx, http.MethodPost, path, req, &out, defaultTimeout)
	return out, err
}

// RevokeAdminKey revokes an admin key.
func (c *Client) RevokeAdminKey(ctx context.Context, org, ref string) error {
	path, err := c.workspacePath(ctx, org, "/admin-keys/"+url.PathEscape(ref))
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, path, nil, nil, defaultTimeout)
}

// ListSandboxKeys returns an organization's sandbox keys.
func (c *Client) ListSandboxKeys(ctx context.Context, req service.ListSandboxKeysRequest) (service.SandboxKeyList, error) {
	query := url.Values{}
	if req.Status != "" {
		query.Set("status", req.Status)
	}
	addListQuery(query, req.ListQuery)
	path, err := c.workspacePath(ctx, req.Org, withQuery("/sandbox-keys", query))
	if err != nil {
		return service.SandboxKeyList{}, err
	}
	var out service.SandboxKeyList
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// CreateSandboxKey mints a sandbox key and returns its token once.
func (c *Client) CreateSandboxKey(ctx context.Context, org string, req service.CreateSandboxKeyRequest) (service.NewSandboxKey, error) {
	path, err := c.workspacePath(ctx, org, "/sandbox-keys")
	if err != nil {
		return service.NewSandboxKey{}, err
	}
	var out service.NewSandboxKey
	err = c.do(ctx, http.MethodPost, path, req, &out, defaultTimeout)
	return out, err
}

// RevokeSandboxKey revokes a sandbox key.
func (c *Client) RevokeSandboxKey(ctx context.Context, org, ref string) error {
	path, err := c.workspacePath(ctx, org, "/sandbox-keys/"+url.PathEscape(ref))
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, path, nil, nil, defaultTimeout)
}

// ListSandboxes returns mirrored sandboxes, optionally filtered.
func (c *Client) ListSandboxes(ctx context.Context, req service.ListSandboxesRequest) (service.SandboxList, error) {
	query := url.Values{}
	if req.Region != "" {
		query.Set("region", req.Region)
	}
	if req.Status != "" {
		query.Set("status", req.Status)
	}
	if req.Organization != "" {
		query.Set("organization", req.Organization)
	}
	addListQuery(query, req.ListQuery)
	path, err := c.scopedPath(ctx, req.Org, withQuery("/sandboxes", query), withQuery("/v0/sandboxes", query))
	if err != nil {
		return service.SandboxList{}, err
	}
	var out service.SandboxList
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// StopSandbox stops a sandbox on its cluster.
func (c *Client) StopSandbox(ctx context.Context, id string, req service.RegionScope) (service.Sandbox, error) {
	rest := sandboxActionPath(id, "stop", req.Region)
	path, err := c.scopedPath(ctx, req.Org, rest, "/v0"+rest)
	if err != nil {
		return service.Sandbox{}, err
	}
	var out service.Sandbox
	err = c.request(ctx, http.MethodPost, path, nil, &out, lifecycleTimeout)
	return out, err
}

// DeleteSandbox deletes a sandbox on its cluster.
func (c *Client) DeleteSandbox(ctx context.Context, id string, req service.RegionScope) error {
	rest := sandboxActionPath(id, "", req.Region)
	path, err := c.scopedPath(ctx, req.Org, rest, "/v0"+rest)
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodDelete, path, nil, nil, lifecycleTimeout)
}

// sandboxActionPath is the suffix shared by a workspace's sandbox route and
// the all-workspace route.
func sandboxActionPath(id, action, region string) string {
	path := "/sandboxes/" + url.PathEscape(id)
	if action != "" {
		path += "/" + action
	}
	if region != "" {
		path += "?region=" + url.QueryEscape(region)
	}
	return path
}

// ListSnapshots lists snapshots, optionally filtered by region.
func (c *Client) ListSnapshots(ctx context.Context, req service.ListSnapshotsRequest) (service.SnapshotList, error) {
	query := url.Values{}
	if req.Region != "" {
		query.Set("region", req.Region)
	}
	if req.Organization != "" {
		query.Set("organization", req.Organization)
	}
	if req.Kind != "" {
		query.Set("kind", req.Kind)
	}
	if req.Status != "" {
		query.Set("status", req.Status)
	}
	if req.Summary != "" {
		query.Set("summary", req.Summary)
	}
	addListQuery(query, req.ListQuery)
	rest := withQuery("/snapshots", query)
	path, err := c.scopedPath(ctx, req.Org, rest, "/v0"+rest)
	if err != nil {
		return service.SnapshotList{}, err
	}
	var out service.SnapshotList
	err = c.request(ctx, http.MethodGet, path, nil, &out, longTimeout)
	return out, err
}

// DeleteSnapshot deletes a snapshot on its cluster.
func (c *Client) DeleteSnapshot(ctx context.Context, name string, req service.RegionScope) error {
	rest := "/snapshots/" + url.PathEscape(name)
	if req.Region != "" {
		rest += "?region=" + url.QueryEscape(req.Region)
	}
	path, err := c.scopedPath(ctx, req.Org, rest, "/v0"+rest)
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodDelete, path, nil, nil, longTimeout)
}

// GetArchive returns one archive by ID.
func (c *Client) GetArchive(ctx context.Context, id string, req service.RegionScope) (service.Snapshot, error) {
	rest := "/archives/" + url.PathEscape(id)
	path, err := c.scopedPath(ctx, req.Org, rest, "/v0"+rest)
	if err != nil {
		return service.Snapshot{}, err
	}
	var out service.Snapshot
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// RestoreArchive creates a new sandbox from an archive.
func (c *Client) RestoreArchive(ctx context.Context, id string, req service.RegionScope) (service.RestoredArchive, error) {
	rest := "/archives/" + url.PathEscape(id) + "/restore"
	path, err := c.scopedPath(ctx, req.Org, rest, "/v0"+rest)
	if err != nil {
		return service.RestoredArchive{}, err
	}
	var out service.RestoredArchive
	err = c.request(ctx, http.MethodPost, path, nil, &out, lifecycleTimeout)
	return out, err
}

// DeleteArchive removes an archive.
func (c *Client) DeleteArchive(ctx context.Context, id string, req service.RegionScope) error {
	rest := "/archives/" + url.PathEscape(id)
	path, err := c.scopedPath(ctx, req.Org, rest, "/v0"+rest)
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodDelete, path, nil, nil, longTimeout)
}

// Usage returns metered usage.
func (c *Client) Usage(ctx context.Context, req service.UsageRequest) (service.Usage, error) {
	query := url.Values{}
	if req.From != "" {
		query.Set("from", req.From)
	}
	if req.To != "" {
		query.Set("to", req.To)
	}
	if req.Granularity != "" {
		query.Set("granularity", req.Granularity)
	}
	rest := "/usage"
	if len(query) > 0 {
		rest += "?" + query.Encode()
	}
	path, err := c.scopedPath(ctx, req.Org, rest, "/v0"+rest)
	if err != nil {
		return service.Usage{}, err
	}
	var out service.Usage
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

// Limits returns an organization's limits and live use.
func (c *Client) Limits(ctx context.Context, org string) (service.LimitsReport, error) {
	path, err := c.workspacePath(ctx, org, "/limits")
	if err != nil {
		return service.LimitsReport{}, err
	}
	var out service.LimitsReport
	err = c.do(ctx, http.MethodGet, path, nil, &out, defaultTimeout)
	return out, err
}

const adminKeyTokenPrefix = "lba_"

func chooseWorkspaceError() error {
	return &service.Error{Code: service.CodeBadRequest, Message: "choose a workspace"}
}

func workspaceNotFoundError() error {
	return &service.Error{Code: service.CodeNotFound, Message: "workspace not found"}
}

// orgPrefix resolves the workspace path prefix. ok is false when no workspace
// is chosen and the caller is not an admin key, so the caller may use the
// all-workspace route. An admin key's own workspace is looked up once.
func (c *Client) orgPrefix(ctx context.Context, org string) (prefix string, ok bool, err error) {
	org = strings.TrimSpace(org)
	if org == "" {
		if !strings.HasPrefix(c.token, adminKeyTokenPrefix) {
			return "", false, nil
		}
		own, err := c.adminKeyWorkspace(ctx)
		if err != nil {
			return "", false, err
		}
		org = own
	}
	if org == "." || org == ".." {
		return "", false, workspaceNotFoundError()
	}
	return "/v0/organizations/" + url.PathEscape(org), true, nil
}

// workspacePath builds a route that exists only under a workspace.
func (c *Client) workspacePath(ctx context.Context, org, rest string) (string, error) {
	prefix, ok, err := c.orgPrefix(ctx, org)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", chooseWorkspaceError()
	}
	return prefix + rest, nil
}

// scopedPath builds a workspace route, or fleet when no workspace is chosen
// and the caller is not an admin key.
func (c *Client) scopedPath(ctx context.Context, org, rest, fleet string) (string, error) {
	prefix, ok, err := c.orgPrefix(ctx, org)
	if err != nil {
		return "", err
	}
	if !ok {
		return fleet, nil
	}
	return prefix + rest, nil
}

// adminKeyWorkspace reads the admin key's own workspace from /v0/profile
// once per client.
func (c *Client) adminKeyWorkspace(ctx context.Context) (string, error) {
	c.orgMu.Lock()
	defer c.orgMu.Unlock()
	if c.orgLoaded {
		return c.orgWorkspace, nil
	}
	var me service.Me
	if err := c.do(ctx, http.MethodGet, "/v0/profile", nil, &me, defaultTimeout); err != nil {
		return "", err
	}
	if me.Via != "admin_key" || me.Organization == nil {
		return "", chooseWorkspaceError()
	}
	org := me.Organization.Slug
	if org == "" {
		org = me.Organization.ID
	}
	if org == "" {
		return "", chooseWorkspaceError()
	}
	c.orgWorkspace = org
	c.orgLoaded = true
	return org, nil
}

func (c *Client) do(ctx context.Context, method, path string, in, out any, timeout time.Duration) error {
	return c.request(ctx, method, path, in, out, timeout)
}

func (c *Client) request(ctx context.Context, method, path string, in, out any, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("encode %s %s: %w", method, path, err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("build %s %s: %w", method, path, err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	res, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("cannot reach %s: timed out after %s", c.baseURL, timeout)
		}
		return fmt.Errorf("cannot reach %s: %w", c.baseURL, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("read %s %s: %w", method, path, err)
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		var envelope struct {
			Error struct {
				Code    string          `json:"code"`
				Message string          `json:"message"`
				Details json.RawMessage `json:"details"`
			} `json:"error"`
		}
		if json.Unmarshal(data, &envelope) == nil && envelope.Error.Code != "" {
			var details any
			if len(envelope.Error.Details) > 0 && string(envelope.Error.Details) != "null" {
				// Keep the server's bytes so the CLI prints the same error
				// body in local and remote mode.
				details = envelope.Error.Details
			}
			return &service.Error{
				Code:    service.Code(envelope.Error.Code),
				Message: envelope.Error.Message,
				Details: details,
			}
		}
		return fmt.Errorf("%s %s: HTTP %d: %s", method, path, res.StatusCode, strings.TrimSpace(string(data)))
	}
	if res.StatusCode == http.StatusNoContent || out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode %s %s: %w", method, path, err)
	}
	return nil
}
