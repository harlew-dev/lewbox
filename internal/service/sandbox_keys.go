package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
	"github.com/harlew-dev/lewbox/internal/db"
)

// SandboxKey is a customer's runner token on one cluster. Lewbox stores only
// its ID upstream and the last four characters of the token.
type SandboxKey struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Region    Region     `json:"region"`
	TokenHint string     `json:"token_hint"`
	CreatedBy string     `json:"created_by,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	Expired   bool       `json:"expired"`
}

// NewSandboxKey is returned by CreateSandboxKey: the key, its token and the
// environment variables a sandbox client pastes. Setup is present only when a
// local-mode call created its first workspace first.
type NewSandboxKey struct {
	SandboxKey
	Token  string            `json:"token"`
	Env    map[string]string `json:"env"`
	E2BEnv map[string]string `json:"e2b_env,omitempty"`
	Setup  *SandboxKeySetup  `json:"setup,omitempty"`
}

// SandboxKeySetup names the workspace a local-mode `lewbox key create` set up
// before creating its first key: an unlimited plan in the only region, so a
// fresh single-machine setup can run a sandbox without the customer pages.
type SandboxKeySetup struct {
	Workspace string `json:"workspace"`
	Plan      string `json:"plan"`
	Region    string `json:"region"`
	// PlanCreated says Lewbox made the plan; the text output mentions that it
	// is unlimited only then, since an existing plan keeps its own limits.
	PlanCreated bool `json:"-"`
}

// SandboxKeyList is returned by ListSandboxKeys. Data is never null.
type SandboxKeyList struct {
	Data  []SandboxKey `json:"data"`
	Pages Pages        `json:"pages"`
}

// ListSandboxKeysRequest pages and filters one organization's sandbox keys.
// Status is a comma-separated multi-value filter: active, expired or revoked.
type ListSandboxKeysRequest struct {
	ListQuery
	Org    string `json:"org"`
	Status string `json:"status"`
}

// keyStatuses are the three key and token states.
var keyStatuses = []string{keyStatusActive, keyStatusExpired, keyStatusRevoked}

// sandboxKeySorts maps a public sort key to SQL written here. A key that
// never expires sorts last either way.
var sandboxKeySorts = mergeSorts(
	sortDirections("created", "k.created_at ASC, k.id ASC", "k.created_at DESC, k.id DESC"),
	sortDirections("name", "lower(k.name) ASC, k.id ASC", "lower(k.name) DESC, k.id DESC"),
	sortDirections("expires",
		"(k.expires_at IS NULL) ASC, k.expires_at ASC, k.id ASC",
		"(k.expires_at IS NULL) ASC, k.expires_at DESC, k.id DESC"),
)

// CreateSandboxKeyRequest is the input to CreateSandboxKey. Region defaults to
// the workspace's region. ExpiresIn defaults to 90d; "never" means no expiry.
type CreateSandboxKeyRequest struct {
	Name      string `json:"name"`
	Region    string `json:"region"`
	ExpiresIn string `json:"expires_in"`
}

const (
	defaultSandboxKeyLifetime = 90 * 24 * time.Hour
	neverSandboxKeyLifetime   = "36500d"
)

// sandboxKeyID returns a new key's ID. Tests replace it to know the upstream
// token name before the key exists.
var sandboxKeyID = func() string { return uuid.NewV7().String() }

// CreateSandboxKey mints a runner token for the organization's team and
// returns it once. An owner, admin or member may create one; a viewer cannot.
func (s *Service) CreateSandboxKey(ctx context.Context, org string, req CreateSandboxKeyRequest) (NewSandboxKey, error) {
	org, setup, err := s.localSandboxKeySetup(ctx, org)
	if err != nil {
		return NewSandboxKey{}, err
	}
	c, err := s.orgFor(ctx, org, accessUse)
	if err != nil {
		return NewSandboxKey{}, err
	}
	if err := sandboxOrgReady(c.org.Status); err != nil {
		return NewSandboxKey{}, err
	}
	name, err := keyName(req.Name)
	if err != nil {
		return NewSandboxKey{}, err
	}
	ttl, upstreamTTL, requested, err := sandboxLifetime(req.ExpiresIn)
	if err != nil {
		return NewSandboxKey{}, err
	}
	cluster, err := s.sandboxRegion(ctx, c.org.ID, req.Region)
	if err != nil {
		return NewSandboxKey{}, err
	}
	if !c.org.Team.Valid || c.org.Team.String == "" {
		return NewSandboxKey{}, fmt.Errorf("organization %q has no team", c.org.Slug)
	}
	desired, err := s.subscriptionDesiredQuota(ctx, c.org, cluster)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return NewSandboxKey{}, fmt.Errorf("subscription quota: %w", err)
	}
	state, err := s.queries(ctx).GetQuotaState(ctx, db.GetQuotaStateParams{OrgID: c.org.ID, ClusterID: cluster.ID})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return NewSandboxKey{}, fmt.Errorf("get quota state: %w", err)
	}
	if errors.Is(err, sql.ErrNoRows) || state.Error != "" || state.Quota != desired {
		return NewSandboxKey{}, conflict("region %q is still being set up for your workspace; try again in a few seconds", cluster.Slug)
	}
	if _, err := s.queries(ctx).GetLiveSandboxKeyByName(ctx, db.GetLiveSandboxKeyByNameParams{OrgID: c.org.ID, Name: name}); err == nil {
		return NewSandboxKey{}, conflict("%q already has a sandbox key named %q", c.org.Slug, name)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return NewSandboxKey{}, fmt.Errorf("get sandbox key: %w", err)
	}
	// Charged before the mint, so a refusal stores nothing upstream.
	if err := s.allowSandboxKeyCreate(ctx, c.org.ID); err != nil {
		return NewSandboxKey{}, err
	}

	client, err := s.clusterClient(cluster)
	if err != nil {
		return NewSandboxKey{}, err
	}
	keyID := sandboxKeyID()
	upstreamName := "lbx." + keyID
	mintCtx, cancel := context.WithTimeout(ctx, requestCallTimeout)
	token, err := mintSandboxToken(mintCtx, client, aerolvm.CreateTokenRequest{
		Name:      upstreamName,
		Role:      "runner",
		Team:      c.org.Team.String,
		ExpiresIn: upstreamTTL,
	})
	cancel()
	if err != nil {
		return NewSandboxKey{}, s.sandboxTokenErr(ctx, cluster.Slug, requested, err)
	}
	if token.Token == "" {
		return NewSandboxKey{}, unavailable("region %q returned no token", cluster.Slug)
	}

	now := s.now()
	var expires sql.NullTime
	if ttl > 0 {
		expires = sql.NullTime{Time: now.Add(ttl), Valid: true}
	}
	var createdBy sql.NullString
	if c.p.Kind == "user" {
		createdBy = sql.NullString{String: c.p.UserID, Valid: true}
	}
	var row db.SandboxKey
	err = s.withTx(ctx, func(ctx context.Context) error {
		var err error
		row, err = s.queries(ctx).CreateSandboxKey(ctx, db.CreateSandboxKeyParams{
			ID:         keyID,
			OrgID:      c.org.ID,
			ClusterID:  cluster.ID,
			Name:       name,
			UpstreamID: token.ID,
			Last4:      last4(token.Token),
			CreatedBy:  createdBy,
			CreatedAt:  now,
			ExpiresAt:  expires,
		})
		if err != nil {
			return err
		}
		return s.record(ctx, Event{
			Name:           "sandbox_key.created",
			TargetType:     "sandbox_key",
			TargetID:       row.ID,
			TargetName:     row.Name,
			OrganizationID: c.org.ID,
		})
	})
	if err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), requestCallTimeout)
		_ = client.RevokeToken(cleanup, token.ID)
		cancel()
		if db.IsUniqueViolation(err) {
			return NewSandboxKey{}, conflict("%q already has a sandbox key named %q", c.org.Slug, name)
		}
		var se *Error
		if errors.As(err, &se) {
			return NewSandboxKey{}, se
		}
		return NewSandboxKey{}, fmt.Errorf("create sandbox key: %w", err)
	}

	key := toSandboxKey(row, c.p.Email, c.p.InstanceAdmin, cluster, now, c.p.InstanceAdmin)
	out := NewSandboxKey{
		SandboxKey: key,
		Token:      token.Token,
		Setup:      setup,
		Env: map[string]string{
			"SB_API_URL":   key.Region.EndpointURL,
			"SB_API_TOKEN": token.Token,
		},
	}
	if cluster.Runtime == "docker" {
		base := strings.TrimRight(key.Region.EndpointURL, "/") + "/e2b"
		out.E2BEnv = map[string]string{
			"E2B_API_URL":     base,
			"E2B_SANDBOX_URL": base + "/runtime",
			"E2B_API_KEY":     token.Token,
		}
	}
	return out, nil
}

// localSandboxKeySetup gives local mode a first-run path. The quickstart ends
// at `lewbox node add`, and a key needs a workspace with a plan; on a fresh
// single-machine instance there is nothing to choose. So the first key create
// with no workspace, in local mode only, makes a default workspace on an
// unlimited plan in the only region. A remote orchestrator never has a local
// principal, so it keeps the existing "choose a workspace" error.
func (s *Service) localSandboxKeySetup(ctx context.Context, ref string) (string, *SandboxKeySetup, error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return ref, nil, err
	}
	ref = strings.TrimSpace(ref)
	if p.Kind != "local" || ref != "" {
		return ref, nil, nil
	}
	orgs, err := s.queries(ctx).ListOrganizations(ctx)
	if err != nil {
		return ref, nil, fmt.Errorf("list workspaces: %w", err)
	}
	if len(orgs) != 0 {
		return ref, nil, nil
	}
	clusters, err := s.queries(ctx).ListClusters(ctx)
	if err != nil {
		return ref, nil, fmt.Errorf("list regions: %w", err)
	}
	if len(clusters) != 1 {
		return ref, nil, nil
	}
	const planSlug = "default"
	planCreated := false
	if _, err := s.queries(ctx).GetPlanBySlug(ctx, planSlug); errors.Is(err, sql.ErrNoRows) {
		if _, err := s.CreatePlan(ctx, CreatePlanRequest{Slug: planSlug, Name: "Default"}); err != nil {
			return ref, nil, err
		}
		planCreated = true
	} else if err != nil {
		return ref, nil, fmt.Errorf("get plan: %w", err)
	}
	created, err := s.CreateOrganization(ctx, CreateOrganizationRequest{Slug: "default", Name: "Default"})
	if err != nil {
		return ref, nil, err
	}
	if _, err := s.SetSubscription(ctx, created.Slug, clusters[0].Slug, SetSubscriptionRequest{Plan: planSlug}); err != nil {
		return ref, nil, err
	}
	return created.Slug, &SandboxKeySetup{
		Workspace:   created.Slug,
		Plan:        planSlug,
		Region:      clusters[0].Slug,
		PlanCreated: planCreated,
	}, nil
}

// ListSandboxKeys returns the organization's keys, newest first by default.
func (s *Service) ListSandboxKeys(ctx context.Context, req ListSandboxKeysRequest) (SandboxKeyList, error) {
	c, err := s.orgFor(ctx, req.Org, accessRead)
	if err != nil {
		return SandboxKeyList{}, err
	}
	q, err := parseListQuery(req.ListQuery, sandboxKeySorts, "-created")
	if err != nil {
		return SandboxKeyList{}, err
	}
	statuses, err := parseList("status", req.Status, keyStatuses)
	if err != nil {
		return SandboxKeyList{}, err
	}
	now := s.now()
	rows, total, err := s.queries(ctx).ListSandboxKeysPage(ctx, db.SandboxKeyListParams{
		OrgID:    c.org.ID,
		Statuses: statuses,
		Pattern:  q.pattern,
		Order:    q.sort,
		Now:      now,
		Limit:    q.perPage,
		Offset:   (q.page - 1) * q.perPage,
	})
	if err != nil {
		return SandboxKeyList{}, fmt.Errorf("list sandbox keys: %w", err)
	}
	regions, err := s.clustersByID(ctx)
	if err != nil {
		return SandboxKeyList{}, err
	}
	out := SandboxKeyList{
		Data:  make([]SandboxKey, 0, len(rows)),
		Pages: newPages(q.page, q.perPage, total),
	}
	for _, r := range rows {
		cluster := regions[r.SandboxKey.ClusterID]
		out.Data = append(out.Data, toSandboxKey(r.SandboxKey, r.CreatedByEmail.String, r.CreatedByAdmin != 0, cluster, now, c.p.InstanceAdmin))
	}
	return out, nil
}

// RevokeSandboxKey revokes the upstream token, then marks the key revoked. A
// member may revoke only keys they created.
func (s *Service) RevokeSandboxKey(ctx context.Context, org, ref string) (SandboxKey, error) {
	c, err := s.orgFor(ctx, org, accessUse)
	if err != nil {
		return SandboxKey{}, err
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return SandboxKey{}, badRequest("a key ID or name is required")
	}
	var row db.SandboxKey
	var email sql.NullString
	var createdByAdmin bool
	if id, perr := uuid.Parse(ref); perr == nil {
		r, err := s.queries(ctx).GetSandboxKeyByID(ctx, db.GetSandboxKeyByIDParams{OrgID: c.org.ID, ID: id.String()})
		row, email, createdByAdmin = r.SandboxKey, r.CreatedByEmail, r.CreatedByAdmin != 0
		if err := sandboxKeyLookupErr(err, ref); err != nil {
			return SandboxKey{}, err
		}
	} else {
		r, err := s.queries(ctx).GetLiveSandboxKeyByName(ctx, db.GetLiveSandboxKeyByNameParams{OrgID: c.org.ID, Name: ref})
		row, email, createdByAdmin = r.SandboxKey, r.CreatedByEmail, r.CreatedByAdmin != 0
		if err := sandboxKeyLookupErr(err, ref); err != nil {
			return SandboxKey{}, err
		}
	}
	if row.RevokedAt.Valid {
		return SandboxKey{}, conflict("sandbox key %q is already revoked", ref)
	}
	if c.role == roleMember && !c.p.InstanceAdmin {
		if !row.CreatedBy.Valid || row.CreatedBy.String != c.p.UserID {
			return SandboxKey{}, forbidden("only the member who created a key can revoke it; ask an owner or admin")
		}
	}
	cluster, err := s.findCluster(ctx, row.ClusterID)
	if err != nil {
		return SandboxKey{}, err
	}
	client, err := s.clusterClient(cluster)
	if err != nil {
		return SandboxKey{}, err
	}
	callCtx, cancel := context.WithTimeout(ctx, requestCallTimeout)
	revokeErr := client.RevokeToken(callCtx, row.UpstreamID)
	cancel()
	if revokeErr != nil {
		return SandboxKey{}, s.regionUnavailable(ctx, cluster.Slug, revokeErr)
	}
	now := s.now()
	err = s.withTx(ctx, func(ctx context.Context) error {
		n, err := s.queries(ctx).RevokeSandboxKey(ctx, db.RevokeSandboxKeyParams{
			RevokedAt: sql.NullTime{Time: now, Valid: true},
			OrgID:     c.org.ID,
			ID:        row.ID,
		})
		if err != nil {
			return fmt.Errorf("revoke sandbox key: %w", err)
		}
		if n == 0 {
			return conflict("sandbox key %q is already revoked", ref)
		}
		return s.record(ctx, Event{
			Name:           "sandbox_key.revoked",
			TargetType:     "sandbox_key",
			TargetID:       row.ID,
			TargetName:     row.Name,
			OrganizationID: c.org.ID,
		})
	})
	if err != nil {
		return SandboxKey{}, err
	}
	row.RevokedAt = sql.NullTime{Time: now, Valid: true}
	return toSandboxKey(row, email.String, createdByAdmin, cluster, now, c.p.InstanceAdmin), nil
}

// sandboxOrgReady refuses keys for an organization that is not active.
func sandboxOrgReady(status string) error {
	switch status {
	case orgActive:
		return nil
	case orgPending:
		return forbidden("your account is waiting for approval")
	case orgSuspended:
		return forbidden("your workspace is suspended")
	default:
		return forbidden("workspace is %s", status)
	}
}

// sandboxLifetime returns the stored lifetime (zero for never), the value
// sent upstream and what the customer asked for. Upstream gets whole hours
// rounded up, never the raw string.
func sandboxLifetime(raw string) (time.Duration, string, time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultSandboxKeyLifetime, upstreamLifetime(defaultSandboxKeyLifetime), defaultSandboxKeyLifetime, nil
	}
	if strings.EqualFold(raw, "never") {
		requested := 36500 * 24 * time.Hour
		return 0, neverSandboxKeyLifetime, requested, nil
	}
	d, err := parseLifetime(raw)
	if err != nil {
		return 0, "", 0, err
	}
	return d, upstreamLifetime(d), d, nil
}

func upstreamLifetime(d time.Duration) string {
	return fmt.Sprintf("%dh", (d+time.Hour-1)/time.Hour)
}

// sandboxRegion finds the cluster behind ref, which must be one the
// organization is subscribed to. An empty ref means its region.
func (s *Service) sandboxRegion(ctx context.Context, orgID, ref string) (db.Cluster, error) {
	rows, err := s.queries(ctx).ListClusters(ctx)
	if err != nil {
		return db.Cluster{}, fmt.Errorf("list clusters: %w", err)
	}
	subs, err := s.subscriptionsByCluster(ctx, orgID)
	if err != nil {
		return db.Cluster{}, err
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		if len(subs) == 0 {
			return db.Cluster{}, conflict("your workspace is not in a region yet; ask your provider")
		}
		for _, row := range rows {
			if _, ok := subs[row.ID]; !ok {
				continue
			}
			if !regionReady(row.Status) {
				return db.Cluster{}, conflict("region %q is %s", row.Slug, row.Status)
			}
			return row, nil
		}
		return db.Cluster{}, notFound("your workspace's region not found")
	}
	for _, row := range rows {
		if row.ID != ref && row.Slug != ref {
			continue
		}
		if _, ok := subs[row.ID]; !ok {
			return db.Cluster{}, notFound("region %q not found", ref)
		}
		if !regionReady(row.Status) {
			return db.Cluster{}, conflict("region %q is %s", row.Slug, row.Status)
		}
		return row, nil
	}
	return db.Cluster{}, notFound("region %q not found", ref)
}

func regionReady(status string) bool {
	return status == "ready" || status == "degraded"
}

// clustersByID maps cluster IDs to rows, for rendering the region of a key.
func (s *Service) clustersByID(ctx context.Context) (map[string]db.Cluster, error) {
	rows, err := s.queries(ctx).ListClusters(ctx)
	if err != nil {
		return nil, fmt.Errorf("list clusters: %w", err)
	}
	clusters := make(map[string]db.Cluster, len(rows))
	for _, row := range rows {
		clusters[row.ID] = row
	}
	return clusters, nil
}

// mintSandboxToken mints a runner token, recovering from the 409 a retried 503
// can leave behind: drop our own token with that name, then mint once more.
func mintSandboxToken(ctx context.Context, client *aerolvm.Client, req aerolvm.CreateTokenRequest) (aerolvm.Token, error) {
	token, err := client.CreateToken(ctx, req)
	if err == nil {
		return token, nil
	}
	if apiErr, ok := errors.AsType[*aerolvm.APIError](err); !ok || apiErr.Status != http.StatusConflict {
		return aerolvm.Token{}, err
	}
	tokens, err := client.ListTokens(ctx)
	if err != nil {
		return aerolvm.Token{}, err
	}
	for _, t := range tokens {
		if t.Name != req.Name || t.Team != req.Team {
			continue
		}
		if err := client.RevokeToken(ctx, t.ID); err != nil {
			return aerolvm.Token{}, err
		}
	}
	return client.CreateToken(ctx, req)
}

// sandboxTokenErr turns an upstream token failure into the error the customer
// sees. A lifetime over 365 days that the cluster refuses is its cap, not a
// bad request.
func (s *Service) sandboxTokenErr(ctx context.Context, slug string, requested time.Duration, err error) error {
	if apiErr, ok := errors.AsType[*aerolvm.APIError](err); ok && apiErr.Status == http.StatusBadRequest && requested > 365*24*time.Hour {
		if p, ok := PrincipalFrom(ctx); ok && p.InstanceAdmin {
			return invalidField("expires_in", "region %q refused the token lifetime: %s; raise SB_TOKEN_MAX_TTL on every node so keys can last", slug, apiErr.Message)
		}
		return invalidField("expires_in", "this region can't issue keys that last that long; choose a shorter expiry")
	}
	return s.regionUnavailable(ctx, slug, err)
}

// revokeCreatedSandboxKeys revokes every live sandbox key userID created, in
// one workspace (orgID non-empty) or in every workspace. It fails closed: a
// failed revoke refuses the caller's change with 502.
func (s *Service) revokeCreatedSandboxKeys(ctx context.Context, orgID, userID string) error {
	keys, err := s.queries(ctx).ListLiveSandboxKeysByCreator(ctx, db.ListLiveSandboxKeysByCreatorParams{
		CreatedBy: sql.NullString{String: userID, Valid: true},
		OrgID:     orgID,
	})
	if err != nil {
		return fmt.Errorf("list sandbox keys: %w", err)
	}
	if len(keys) == 0 {
		return nil
	}
	clusters, err := s.clustersByID(ctx)
	if err != nil {
		return err
	}
	byCluster := make(map[string][]db.SandboxKey, len(keys))
	for _, key := range keys {
		byCluster[key.ClusterID] = append(byCluster[key.ClusterID], key)
	}
	failed := 0
	for clusterID, group := range byCluster {
		cluster, ok := clusters[clusterID]
		if !ok {
			failed += len(group)
			continue
		}
		n, revoked := s.revokeKeys(ctx, cluster, group)
		if !revoked {
			n = len(group)
		}
		failed += n
	}
	if failed > 0 {
		return unavailable("could not revoke %d sandbox keys; try again", failed)
	}
	return nil
}

// regionUnavailable reports a cluster failure without exposing its URL.
// AerolVM's own 4xx text is safe to show; instance admins get the detail.
func (s *Service) regionUnavailable(ctx context.Context, slug string, err error) error {
	s.log.Warn("region call failed", "region", slug, "err", err)
	if apiErr, ok := errors.AsType[*aerolvm.APIError](err); ok && apiErr.Status >= 400 && apiErr.Status < 500 {
		return unavailable("region %q: %s", slug, apiErr.Message)
	}
	if p, ok := PrincipalFrom(ctx); ok && p.InstanceAdmin {
		return unavailable("region %q: %s", slug, err)
	}
	return unavailable("region %q is not reachable right now; try again shortly", slug)
}

func sandboxKeyLookupErr(err error, ref string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("sandbox key %q not found", ref)
	}
	if err != nil {
		return fmt.Errorf("get sandbox key: %w", err)
	}
	return nil
}

func toSandboxKey(r db.SandboxKey, createdBy string, createdByAdmin bool, cluster db.Cluster, now time.Time, callerAdmin bool) SandboxKey {
	if createdByAdmin && !callerAdmin {
		createdBy = "operator"
	}
	return SandboxKey{
		ID:        r.ID,
		Name:      r.Name,
		Region:    toRegion(cluster),
		TokenHint: "avm_…" + r.Last4,
		CreatedBy: createdBy,
		CreatedAt: r.CreatedAt.UTC(),
		ExpiresAt: nullTime(r.ExpiresAt),
		RevokedAt: nullTime(r.RevokedAt),
		Expired:   r.ExpiresAt.Valid && !now.Before(r.ExpiresAt.Time),
	}
}
