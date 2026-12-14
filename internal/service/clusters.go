package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
	"github.com/harlew-dev/lewbox/internal/db"
)

const (
	minAerolVMVersion = "v0.6.13"
	defaultRuntime    = "docker"
	defaultJoinTTL    = "15m"
	defaultJoinRole   = "mixed"

	// Node certificates renew at two-thirds of their 90-day life, so a
	// fortnight left means renewal has failed.
	certWarnWindow   = 14 * 24 * time.Hour
	certCheckTimeout = 3 * time.Second
	certCheckWorkers = 4
)

// Check is one requirement a cluster must meet.
type Check struct {
	Name   string `json:"name"` // health, admin_token, version, runtime, token_ttl, endpoint, members, node certificates
	OK     bool   `json:"ok"`
	Fatal  bool   `json:"fatal,omitempty"`  // a failed fatal check blocks registration
	Detail string `json:"detail,omitempty"` // what was found, and how to fix it when not OK
}

// Cluster is an AerolVM cluster registered with Lewbox.
type Cluster struct {
	ID             string  `json:"id"`
	Slug           string  `json:"slug"`
	Name           string  `json:"name"`
	AdminURL       string  `json:"admin_url"`
	EndpointURL    string  `json:"endpoint_url"`
	Runtime        string  `json:"runtime"`
	Domain         string  `json:"domain"`
	DNSProfile     *string `json:"dns_profile"`
	DNSRecords     string  `json:"dns_records"`
	StorageProfile *string `json:"storage_profile"`
	StopPolicy     string  `json:"stop_policy"`
	// ArchiveLocalRetention is how long nodes keep local copies of archived
	// sandboxes: instant, 1h, 1d, 7d or never.
	ArchiveLocalRetention string `json:"archive_local_retention"`
	// ArchiveSnapshotName is how archive snapshots are named: id
	// (archive-<sandbox id>) or name (archive-<sandbox name>-<sandbox id>).
	ArchiveSnapshotName string `json:"archive_snapshot_name"`
	// AdvancedSettings are the per-cluster AerolVM settings every node
	// applies. They are flattened into the cluster object.
	AdvancedSettings
	AdminTokenLast4 string     `json:"admin_token_last4"`
	Status          string     `json:"status"`
	StatusDetail    string     `json:"status_detail,omitempty"`
	Version         string     `json:"version,omitempty"`
	Nodes           int        `json:"nodes"`
	CheckedAt       *time.Time `json:"checked_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// ClusterDetail is a cluster with its last checks and its nodes.
type ClusterDetail struct {
	Cluster
	Checks   []Check `json:"checks"`
	NodeList []Node  `json:"node_list"`
}

// ClusterList is returned by ListClusters. Data is never null.
type ClusterList struct {
	Data []Cluster `json:"data"`
}

// AddClusterRequest is the input to AddCluster.
type AddClusterRequest struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	AdminURL    string `json:"admin_url"`
	EndpointURL string `json:"endpoint_url"`
	Runtime     string `json:"runtime"`
	Domain      string `json:"domain"`
	DNSProfile  string `json:"dns_profile"` // an ID or name; empty for none
	DNSRecords  string `json:"dns_records"` // auto or off; default auto
	// StorageProfile is an ID or name; empty for none.
	StorageProfile string `json:"storage_profile"`
	StopPolicy     string `json:"stop_policy"` // keep or archive; default keep
	// ArchiveLocalRetention is instant, 1h, 1d, 7d or never; default instant.
	ArchiveLocalRetention string `json:"archive_local_retention"`
	// ArchiveSnapshotName is id or name; default id.
	ArchiveSnapshotName string `json:"archive_snapshot_name"`
	// Advanced AerolVM settings; null means off or the default. A pointer
	// distinguishes an absent or null value from an explicit zero, which
	// validation refuses.
	DockerTimeout      string   `json:"docker_timeout"`
	MaxSandboxCPU      *float64 `json:"max_sandbox_cpu"`
	MaxSandboxMemoryMB *int64   `json:"max_sandbox_memory_mb"`
	MaxSandboxDiskGB   *int64   `json:"max_sandbox_disk_gb"`
	IdleStopMinutes    *int64   `json:"idle_stop_minutes"`
	DestroyIfIdleFor   string   `json:"destroy_if_idle_for"`
	MaxAge             string   `json:"max_age"`
	FirecrackerVMSlots *int64   `json:"firecracker_vm_slots"`
	// FirecrackerHandshakeTimeout is SB_FIRECRACKER_HANDSHAKE_TIMEOUT,
	// Firecracker clusters only; empty uses AerolVM's default.
	FirecrackerHandshakeTimeout string `json:"firecracker_handshake_timeout"`
	// BlockPrivateEgress keeps sandboxes off private networks; null or
	// absent means on.
	BlockPrivateEgress *bool  `json:"block_private_egress"`
	AdminToken         string `json:"admin_token"`
	// AdminIP is an IP address at which admin_url's host answers. When the
	// host doesn't resolve, the checks that register the cluster connect
	// there, so a new domain whose DNS records Lewbox is about to create can
	// register. TLS still verifies the certificate against the host name.
	AdminIP string `json:"admin_ip"`
}

// UpdateClusterRequest changes a cluster's DNS and storage settings. A
// DNSProfile or StorageProfile of "" or "none" clears that profile.
type UpdateClusterRequest struct {
	Domain         *string `json:"domain,omitempty"`
	DNSProfile     *string `json:"dns_profile,omitempty"`
	DNSRecords     *string `json:"dns_records,omitempty"`
	StorageProfile *string `json:"storage_profile,omitempty"`
	StopPolicy     *string `json:"stop_policy,omitempty"`
	// ArchiveLocalRetention is instant, 1h, 1d, 7d or never.
	ArchiveLocalRetention *string `json:"archive_local_retention,omitempty"`
	// ArchiveSnapshotName is id or name.
	ArchiveSnapshotName *string `json:"archive_snapshot_name,omitempty"`
	// Advanced AerolVM settings. A null clears the setting; an absent field
	// leaves it alone.
	DockerTimeout      Optional[string]  `json:"docker_timeout,omitempty"`
	MaxSandboxCPU      Optional[float64] `json:"max_sandbox_cpu,omitempty"`
	MaxSandboxMemoryMB Optional[int64]   `json:"max_sandbox_memory_mb,omitempty"`
	MaxSandboxDiskGB   Optional[int64]   `json:"max_sandbox_disk_gb,omitempty"`
	IdleStopMinutes    Optional[int64]   `json:"idle_stop_minutes,omitempty"`
	DestroyIfIdleFor   Optional[string]  `json:"destroy_if_idle_for,omitempty"`
	MaxAge             Optional[string]  `json:"max_age,omitempty"`
	FirecrackerVMSlots Optional[int64]   `json:"firecracker_vm_slots,omitempty"`
	// FirecrackerHandshakeTimeout is SB_FIRECRACKER_HANDSHAKE_TIMEOUT.
	FirecrackerHandshakeTimeout Optional[string] `json:"firecracker_handshake_timeout,omitempty"`
	// BlockPrivateEgress turns the private-network guard on or off; null
	// puts it back to its default, on.
	BlockPrivateEgress Optional[bool] `json:"block_private_egress,omitempty"`
	// AdminToken replaces the cluster's admin token, for one that was
	// revoked or lost. It must pass the same checks as registration.
	AdminToken *string `json:"admin_token,omitempty"`
}

// MarshalJSON omits fields the caller did not set and keeps an explicit null
// for a field being cleared. The CLI sends only what changed.
func (r UpdateClusterRequest) MarshalJSON() ([]byte, error) {
	fields := make(map[string]any, 16)
	if r.Domain != nil {
		fields["domain"] = *r.Domain
	}
	if r.DNSProfile != nil {
		fields["dns_profile"] = *r.DNSProfile
	}
	if r.DNSRecords != nil {
		fields["dns_records"] = *r.DNSRecords
	}
	if r.StorageProfile != nil {
		fields["storage_profile"] = *r.StorageProfile
	}
	if r.StopPolicy != nil {
		fields["stop_policy"] = *r.StopPolicy
	}
	if r.ArchiveLocalRetention != nil {
		fields["archive_local_retention"] = *r.ArchiveLocalRetention
	}
	if r.ArchiveSnapshotName != nil {
		fields["archive_snapshot_name"] = *r.ArchiveSnapshotName
	}
	if r.DockerTimeout.Set {
		fields["docker_timeout"] = r.DockerTimeout
	}
	if r.MaxSandboxCPU.Set {
		fields["max_sandbox_cpu"] = r.MaxSandboxCPU
	}
	if r.MaxSandboxMemoryMB.Set {
		fields["max_sandbox_memory_mb"] = r.MaxSandboxMemoryMB
	}
	if r.MaxSandboxDiskGB.Set {
		fields["max_sandbox_disk_gb"] = r.MaxSandboxDiskGB
	}
	if r.IdleStopMinutes.Set {
		fields["idle_stop_minutes"] = r.IdleStopMinutes
	}
	if r.DestroyIfIdleFor.Set {
		fields["destroy_if_idle_for"] = r.DestroyIfIdleFor
	}
	if r.MaxAge.Set {
		fields["max_age"] = r.MaxAge
	}
	if r.FirecrackerVMSlots.Set {
		fields["firecracker_vm_slots"] = r.FirecrackerVMSlots
	}
	if r.FirecrackerHandshakeTimeout.Set {
		fields["firecracker_handshake_timeout"] = r.FirecrackerHandshakeTimeout
	}
	if r.BlockPrivateEgress.Set {
		fields["block_private_egress"] = r.BlockPrivateEgress
	}
	if r.AdminToken != nil {
		fields["admin_token"] = *r.AdminToken
	}
	return json.Marshal(fields)
}

// JoinTokenRequest is the input to CreateJoinToken.
type JoinTokenRequest struct {
	Role string `json:"role"` // worker | ingress | server | mixed; default "mixed"
	TTL  string `json:"ttl"`  // default "15m"
}

// JoinToken is a freshly minted token for a machine that wants to join.
type JoinToken struct {
	ClusterID  string    `json:"cluster_id"`
	Cluster    string    `json:"cluster"`
	Runtime    string    `json:"runtime"`
	Version    string    `json:"version"`
	Role       string    `json:"role"`
	TokenRole  string    `json:"token_role"`
	Token      string    `json:"token"`
	CACertHash string    `json:"ca_cert_hash"`
	JoinURLs   []string  `json:"join_urls"`
	ExpiresAt  time.Time `json:"expires_at"`
	Command    string    `json:"command"`
}

// AddCluster validates a cluster, stores it and mirrors its members as nodes.
func (s *Service) AddCluster(ctx context.Context, req AddClusterRequest) (ClusterDetail, error) {
	if _, err := requireAdmin(ctx); err != nil {
		return ClusterDetail{}, err
	}
	if s.keyring == nil {
		return ClusterDetail{}, errors.New("no keyring configured")
	}

	slug := strings.TrimSpace(req.Slug)
	if !nodeName.MatchString(slug) {
		return ClusterDetail{}, invalidField("slug", "slug must be 1-63 lowercase letters, digits or hyphens, and start and end with a letter or digit")
	}
	if _, err := uuid.Parse(slug); err == nil {
		return ClusterDetail{}, invalidField("slug", "slug must not be a UUID")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = slug
	}
	adminURL, err := normalizeURLField(req.AdminURL, "admin_url")
	if err != nil {
		return ClusterDetail{}, err
	}
	adminIP, err := clusterAdminIP(req.AdminIP, adminURL)
	if err != nil {
		return ClusterDetail{}, err
	}
	endpointURL := strings.TrimSpace(req.EndpointURL)
	if endpointURL == "" {
		endpointURL = adminURL
	} else if endpointURL, err = normalizeURLField(endpointURL, "endpoint_url"); err != nil {
		return ClusterDetail{}, err
	}
	runtime := strings.ToLower(strings.TrimSpace(req.Runtime))
	if runtime == "" {
		runtime = defaultRuntime
	}
	if runtime != "docker" && runtime != "firecracker" {
		return ClusterDetail{}, invalidField("runtime", "runtime must be docker or firecracker")
	}
	token := strings.TrimSpace(req.AdminToken)
	if token == "" {
		return ClusterDetail{}, invalidField("admin_token", "admin_token is required")
	}
	domain, err := clusterDomain(req.Domain)
	if err != nil {
		return ClusterDetail{}, err
	}
	dnsRecords, err := clusterDNSRecords(req.DNSRecords)
	if err != nil {
		return ClusterDetail{}, err
	}
	var profile *db.DnsProfile
	if strings.TrimSpace(req.DNSProfile) != "" {
		found, err := s.findDNSProfile(ctx, req.DNSProfile)
		if err != nil {
			return ClusterDetail{}, err
		}
		profile = &found
	}
	if err := checkDomainProfile(domain, profile); err != nil {
		return ClusterDetail{}, err
	}
	storageProfile, err := s.optionalStorageProfile(ctx, req.StorageProfile)
	if err != nil {
		return ClusterDetail{}, err
	}
	stopPolicy, err := clusterStopPolicy(req.StopPolicy)
	if err != nil {
		return ClusterDetail{}, err
	}
	if err := checkStopPolicy(stopPolicy, storageProfile != nil); err != nil {
		return ClusterDetail{}, err
	}
	retention, err := clusterArchiveRetention(req.ArchiveLocalRetention)
	if err != nil {
		return ClusterDetail{}, err
	}
	snapshotName, err := clusterArchiveSnapshotName(req.ArchiveSnapshotName)
	if err != nil {
		return ClusterDetail{}, err
	}
	advanced, err := normalizeAdvanced(advancedFromAdd(req), runtime, nil)
	if err != nil {
		return ClusterDetail{}, err
	}

	if _, err := s.queries(ctx).GetClusterBySlug(ctx, slug); err == nil {
		return ClusterDetail{}, conflict("a cluster with slug %q already exists", slug)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return ClusterDetail{}, fmt.Errorf("get cluster: %w", err)
	}

	checks, result := s.runChecks(ctx, clusterSpec{
		Slug:        slug,
		AdminURL:    adminURL,
		EndpointURL: endpointURL,
		Runtime:     runtime,
		AdminToken:  token,
		AdminIP:     adminIP,
	})
	if result.fatal {
		return ClusterDetail{}, checkFailure(checks, slug)
	}
	status, detail := summarizeChecks(checks)

	sealed, err := s.keyring.Seal([]byte(token))
	if err != nil {
		return ClusterDetail{}, err
	}
	now := s.now()
	var row db.Cluster
	err = s.withTx(ctx, func(ctx context.Context) error {
		dockerTimeout, maxCPU, maxMemory, maxDisk, idleStop, destroyIfIdle, maxAge, vmSlots, handshakeTimeout, blockPrivate := advancedParams(advanced)
		var err error
		row, err = s.queries(ctx).CreateCluster(ctx, db.CreateClusterParams{
			ID:                          uuid.NewV7().String(),
			Slug:                        slug,
			Name:                        name,
			AdminURL:                    adminURL,
			EndpointURL:                 endpointURL,
			Runtime:                     runtime,
			AdminTokenEnc:               sealed,
			AdminTokenID:                result.principalID,
			AdminTokenLast4:             last4(token),
			Status:                      status,
			StatusDetail:                detail,
			Version:                     result.version,
			Domain:                      domain,
			DnsProfileID:                nullProfileID(profile),
			DnsRecords:                  dnsRecords,
			StorageProfileID:            nullStorageProfileID(storageProfile),
			StopPolicy:                  stopPolicy,
			ArchiveLocalRetention:       retention,
			ArchiveSnapshotName:         snapshotName,
			DockerTimeout:               dockerTimeout,
			MaxSandboxCpu:               maxCPU,
			MaxSandboxMemoryMb:          maxMemory,
			MaxSandboxDiskGb:            maxDisk,
			IdleStopMinutes:             idleStop,
			DestroyIfIdleFor:            destroyIfIdle,
			MaxAge:                      maxAge,
			FirecrackerVmSlots:          vmSlots,
			FirecrackerHandshakeTimeout: handshakeTimeout,
			BlockPrivateEgress:          blockPrivate,
			Checks:                      encodeChecks(checks),
			CheckedAt:                   sql.NullTime{Time: now, Valid: true},
			CreatedAt:                   now,
		})
		if db.IsUniqueViolation(err) {
			return conflict("a cluster with slug %q already exists", slug)
		}
		if err != nil {
			return fmt.Errorf("create cluster: %w", err)
		}
		return s.record(ctx, Event{
			Name:       "cluster.created",
			TargetType: "cluster",
			TargetID:   row.ID,
			TargetName: row.Slug,
		})
	})
	if err != nil {
		return ClusterDetail{}, err
	}

	if result.membersAvailable {
		conflicts, err := s.syncNodes(ctx, row, result.members)
		if err != nil {
			return ClusterDetail{}, err
		}
		changed := false
		if len(conflicts) > 0 {
			checks = applyConflicts(checks, conflicts)
			changed = true
		}
		// Create the domain's records now, not at the first check: a new
		// cluster's domain usually has none yet, and nothing else that
		// needs them (customers, the next check) can reach it until then.
		if check := s.reconcileDNSRecords(ctx, row, result.members); check.Name != "" {
			checks = append(checks, check)
			changed = true
		}
		if changed {
			status, detail = summarizeChecks(checks)
			if err := s.storeCheck(ctx, row.ID, status, detail, row.Version, checks); err != nil {
				return ClusterDetail{}, err
			}
		}
	}
	return s.clusterDetail(ctx, row.ID)
}

// ListClusters returns every cluster, ordered by slug.
func (s *Service) ListClusters(ctx context.Context) (ClusterList, error) {
	if _, err := requireAdmin(ctx); err != nil {
		return ClusterList{}, err
	}
	rows, err := s.queries(ctx).ListClusters(ctx)
	if err != nil {
		return ClusterList{}, fmt.Errorf("list clusters: %w", err)
	}
	counts, err := s.nodeCounts(ctx)
	if err != nil {
		return ClusterList{}, err
	}
	names, err := s.dnsProfileNames(ctx)
	if err != nil {
		return ClusterList{}, err
	}
	storageNames, err := s.storageProfileNames(ctx)
	if err != nil {
		return ClusterList{}, err
	}
	out := ClusterList{Data: make([]Cluster, 0, len(rows))}
	for _, r := range rows {
		out.Data = append(out.Data, toCluster(r, counts[r.ID], profileNameAt(names, r.DnsProfileID), profileNameAt(storageNames, r.StorageProfileID)))
	}
	return out, nil
}

// GetCluster returns a cluster by ID or slug without calling AerolVM.
func (s *Service) GetCluster(ctx context.Context, ref string) (ClusterDetail, error) {
	if _, err := requireAdmin(ctx); err != nil {
		return ClusterDetail{}, err
	}
	row, err := s.findCluster(ctx, ref)
	if err != nil {
		return ClusterDetail{}, err
	}
	return s.clusterDetail(ctx, row.ID)
}

// UpdateCluster changes a cluster's domain, DNS profile and DNS record mode,
// its storage profile and its archive settings. DNS records follow on the
// next cluster check; node settings on the next `lewbox node configure`. Instance admins only.
func (s *Service) UpdateCluster(ctx context.Context, ref string, req UpdateClusterRequest) (ClusterDetail, error) {
	if _, err := requireAdmin(ctx); err != nil {
		return ClusterDetail{}, err
	}
	if req.Domain == nil && req.DNSProfile == nil && req.DNSRecords == nil &&
		req.StorageProfile == nil && req.StopPolicy == nil &&
		req.ArchiveLocalRetention == nil && req.ArchiveSnapshotName == nil &&
		!req.DockerTimeout.Set && !req.MaxSandboxCPU.Set && !req.MaxSandboxMemoryMB.Set &&
		!req.MaxSandboxDiskGB.Set && !req.IdleStopMinutes.Set && !req.DestroyIfIdleFor.Set &&
		!req.MaxAge.Set && !req.FirecrackerVMSlots.Set && !req.FirecrackerHandshakeTimeout.Set &&
		!req.BlockPrivateEgress.Set && req.AdminToken == nil {
		return ClusterDetail{}, invalid("nothing to change: set domain, dns_profile, dns_records, storage_profile, stop_policy, archive_local_retention, archive_snapshot_name, admin_token or an advanced setting")
	}
	row, err := s.findCluster(ctx, ref)
	if err != nil {
		return ClusterDetail{}, err
	}

	domain := row.Domain
	if req.Domain != nil {
		domain, err = clusterDomain(*req.Domain)
		if err != nil {
			return ClusterDetail{}, err
		}
	}
	profileID := row.DnsProfileID
	var profile *db.DnsProfile
	switch {
	case req.DNSProfile == nil:
		if row.DnsProfileID.Valid {
			found, err := s.findDNSProfile(ctx, row.DnsProfileID.String)
			if err != nil {
				return ClusterDetail{}, err
			}
			profile = &found
		}
	case clearsDNSProfile(*req.DNSProfile):
		profileID = sql.NullString{}
	default:
		found, err := s.findDNSProfile(ctx, *req.DNSProfile)
		if err != nil {
			return ClusterDetail{}, err
		}
		profile = &found
		profileID = nullProfileID(profile)
	}
	records := row.DnsRecords
	if req.DNSRecords != nil {
		records, err = clusterDNSRecords(*req.DNSRecords)
		if err != nil {
			return ClusterDetail{}, err
		}
	}
	if err := checkDomainProfile(domain, profile); err != nil {
		return ClusterDetail{}, err
	}

	storageID := row.StorageProfileID
	switch {
	case req.StorageProfile == nil:
	case clearsDNSProfile(*req.StorageProfile):
		storageID = sql.NullString{}
	default:
		found, err := s.findStorageProfile(ctx, *req.StorageProfile)
		if err != nil {
			return ClusterDetail{}, err
		}
		storageID = sql.NullString{String: found.ID, Valid: true}
	}
	stopPolicy := row.StopPolicy
	if req.StopPolicy != nil {
		stopPolicy, err = clusterStopPolicy(*req.StopPolicy)
		if err != nil {
			return ClusterDetail{}, err
		}
	}
	if err := checkStopPolicy(stopPolicy, storageID.Valid); err != nil {
		return ClusterDetail{}, err
	}
	retention := row.ArchiveLocalRetention
	if req.ArchiveLocalRetention != nil {
		retention, err = clusterArchiveRetention(*req.ArchiveLocalRetention)
		if err != nil {
			return ClusterDetail{}, err
		}
	}
	snapshotName := row.ArchiveSnapshotName
	if req.ArchiveSnapshotName != nil {
		snapshotName, err = clusterArchiveSnapshotName(*req.ArchiveSnapshotName)
		if err != nil {
			return ClusterDetail{}, err
		}
	}
	currentAdvanced := advancedFromRow(row)
	advanced := currentAdvanced
	if req.DockerTimeout.Set {
		advanced.DockerTimeout = optionalStringValue(req.DockerTimeout)
	}
	if req.MaxSandboxCPU.Set {
		advanced.MaxSandboxCPU = req.MaxSandboxCPU.Value
	}
	if req.MaxSandboxMemoryMB.Set {
		advanced.MaxSandboxMemoryMB = req.MaxSandboxMemoryMB.Value
	}
	if req.MaxSandboxDiskGB.Set {
		advanced.MaxSandboxDiskGB = req.MaxSandboxDiskGB.Value
	}
	if req.IdleStopMinutes.Set {
		advanced.IdleStopMinutes = req.IdleStopMinutes.Value
	}
	if req.DestroyIfIdleFor.Set {
		advanced.DestroyIfIdleFor = optionalStringValue(req.DestroyIfIdleFor)
	}
	if req.MaxAge.Set {
		advanced.MaxAge = optionalStringValue(req.MaxAge)
	}
	if req.FirecrackerVMSlots.Set {
		advanced.FirecrackerVMSlots = req.FirecrackerVMSlots.Value
	}
	if req.FirecrackerHandshakeTimeout.Set {
		advanced.FirecrackerHandshakeTimeout = optionalStringValue(req.FirecrackerHandshakeTimeout)
	}
	if req.BlockPrivateEgress.Set {
		advanced.BlockPrivateEgress = req.BlockPrivateEgress.Value == nil || *req.BlockPrivateEgress.Value
	}
	advanced, err = normalizeAdvanced(advanced, row.Runtime, &currentAdvanced)
	if err != nil {
		return ClusterDetail{}, err
	}
	// A new admin token must work as one before it replaces the stored one:
	// the registration checks run with it, outside the transaction.
	var newToken *adminTokenUpdate
	if req.AdminToken != nil {
		newToken, err = s.checkNewAdminToken(ctx, row, *req.AdminToken)
		if err != nil {
			return ClusterDetail{}, err
		}
	}

	var updated db.Cluster
	err = s.withTx(ctx, func(ctx context.Context) error {
		dockerTimeout, maxCPU, maxMemory, maxDisk, idleStop, destroyIfIdle, maxAge, vmSlots, handshakeTimeout, blockPrivate := advancedParams(advanced)
		var err error
		updated, err = s.queries(ctx).UpdateClusterSettings(ctx, db.UpdateClusterSettingsParams{
			Domain:                      domain,
			DnsProfileID:                profileID,
			DnsRecords:                  records,
			StorageProfileID:            storageID,
			StopPolicy:                  stopPolicy,
			ArchiveLocalRetention:       retention,
			ArchiveSnapshotName:         snapshotName,
			DockerTimeout:               dockerTimeout,
			MaxSandboxCpu:               maxCPU,
			MaxSandboxMemoryMb:          maxMemory,
			MaxSandboxDiskGb:            maxDisk,
			IdleStopMinutes:             idleStop,
			DestroyIfIdleFor:            destroyIfIdle,
			MaxAge:                      maxAge,
			FirecrackerVmSlots:          vmSlots,
			FirecrackerHandshakeTimeout: handshakeTimeout,
			BlockPrivateEgress:          blockPrivate,
			ID:                          row.ID,
		})
		if err != nil {
			return fmt.Errorf("update cluster: %w", err)
		}
		changes := map[string]Change{}
		if row.Domain != updated.Domain {
			changes["domain"] = Change{From: row.Domain, To: updated.Domain}
		}
		if row.DnsProfileID != updated.DnsProfileID {
			changes["dns_profile"] = Change{From: nullStringValue(row.DnsProfileID), To: nullStringValue(updated.DnsProfileID)}
		}
		if row.DnsRecords != updated.DnsRecords {
			changes["dns_records"] = Change{From: row.DnsRecords, To: updated.DnsRecords}
		}
		if row.StorageProfileID != updated.StorageProfileID {
			changes["storage_profile"] = Change{From: nullStringValue(row.StorageProfileID), To: nullStringValue(updated.StorageProfileID)}
		}
		if row.StopPolicy != updated.StopPolicy {
			changes["stop_policy"] = Change{From: row.StopPolicy, To: updated.StopPolicy}
		}
		if row.ArchiveLocalRetention != updated.ArchiveLocalRetention {
			changes["archive_local_retention"] = Change{From: row.ArchiveLocalRetention, To: updated.ArchiveLocalRetention}
		}
		if row.ArchiveSnapshotName != updated.ArchiveSnapshotName {
			changes["archive_snapshot_name"] = Change{From: row.ArchiveSnapshotName, To: updated.ArchiveSnapshotName}
		}
		advancedAuditChanges(changes, advancedFromRow(row), advancedFromRow(updated))
		if newToken != nil {
			if err := s.queries(ctx).UpdateClusterAdminToken(ctx, db.UpdateClusterAdminTokenParams{
				AdminTokenEnc:   newToken.sealed,
				AdminTokenID:    newToken.principalID,
				AdminTokenLast4: newToken.last4,
				ID:              row.ID,
			}); err != nil {
				return fmt.Errorf("update admin token: %w", err)
			}
			if err := s.storeCheck(ctx, row.ID, newToken.status, newToken.detail, newToken.version, newToken.checks); err != nil {
				return err
			}
			// Only the last four characters, as the API shows them.
			changes["admin_token"] = Change{From: "…" + row.AdminTokenLast4, To: "…" + newToken.last4}
		}
		if len(changes) == 0 {
			return nil
		}
		return s.record(ctx, Event{
			Name:       "cluster.updated",
			TargetType: "cluster",
			TargetID:   updated.ID,
			TargetName: updated.Slug,
			Changes:    changes,
		})
	})
	if err != nil {
		return ClusterDetail{}, err
	}
	if newToken != nil && row.AdminTokenID != "" && row.AdminTokenID != newToken.principalID {
		// The old token usually no longer works; when it still does, it
		// must not outlive its replacement. Best effort.
		callCtx, cancel := context.WithTimeout(ctx, requestCallTimeout)
		if err := s.aerolvmClient(row.AdminURL, newToken.token).RevokeToken(callCtx, row.AdminTokenID); err != nil {
			s.log.Info("revoke replaced admin token", "cluster", row.Slug, "err", err)
		}
		cancel()
	}
	return s.clusterDetail(ctx, updated.ID)
}

// adminTokenUpdate is a checked replacement admin token, sealed for storage,
// with the checks it passed.
type adminTokenUpdate struct {
	token, principalID, last4 string
	sealed                    []byte
	status, detail, version   string
	checks                    []Check
}

// checkNewAdminToken runs the registration checks against the cluster with a
// replacement admin token and seals it. A token that fails a fatal check (not
// admin on team *, or the cluster unreachable) is refused.
func (s *Service) checkNewAdminToken(ctx context.Context, row db.Cluster, raw string) (*adminTokenUpdate, error) {
	token := strings.TrimSpace(raw)
	if token == "" {
		return nil, invalidField("admin_token", "admin_token must not be empty")
	}
	checks, result := s.runChecks(ctx, clusterSpec{
		Slug:        row.Slug,
		AdminURL:    row.AdminURL,
		EndpointURL: row.EndpointURL,
		Runtime:     row.Runtime,
		AdminToken:  token,
	})
	if result.fatal {
		return nil, checkFailure(checks, row.Slug)
	}
	sealed, err := s.keyring.Seal([]byte(token))
	if err != nil {
		return nil, err
	}
	status, detail := summarizeChecks(checks)
	version := result.version
	if version == "" {
		version = row.Version
	}
	return &adminTokenUpdate{
		token: token, principalID: result.principalID, last4: last4(token), sealed: sealed,
		status: status, detail: detail, version: version, checks: checks,
	}, nil
}

// CheckCluster runs the checks again with the stored token and re-syncs nodes.
// A failed check marks the cluster unreachable or degraded; it deletes nothing.
func (s *Service) CheckCluster(ctx context.Context, ref string) (ClusterDetail, error) {
	if _, err := requireAdmin(ctx); err != nil {
		return ClusterDetail{}, err
	}
	row, err := s.findCluster(ctx, ref)
	if err != nil {
		return ClusterDetail{}, err
	}
	token, err := s.clusterToken(row)
	if err != nil {
		return ClusterDetail{}, err
	}
	checks, result := s.runChecks(ctx, clusterSpec{
		Slug:        row.Slug,
		AdminURL:    row.AdminURL,
		EndpointURL: row.EndpointURL,
		Runtime:     row.Runtime,
		AdminToken:  token,
	})
	status, detail := summarizeChecks(checks)
	if healthFailed(checks) {
		status = "unreachable"
	}
	version := result.version
	if version == "" {
		version = row.Version
	}
	// An unreachable cluster can't say which nodes are up, so stop claiming
	// they are.
	if healthFailed(checks) {
		if err := s.queries(ctx).MarkClusterNodesDown(ctx, sql.NullString{String: row.ID, Valid: true}); err != nil {
			return ClusterDetail{}, fmt.Errorf("mark nodes down: %w", err)
		}
	}
	if result.membersAvailable {
		conflicts, err := s.syncNodes(ctx, row, result.members)
		if err != nil {
			return ClusterDetail{}, err
		}
		if len(conflicts) > 0 {
			checks = applyConflicts(checks, conflicts)
		}
		// DNS records are reconciled before the verdict is summarized, so a
		// failed Cloudflare call shows as a degraded cluster.
		if check := s.reconcileDNSRecords(ctx, row, result.members); check.Name != "" {
			checks = append(checks, check)
		}
		status, detail = summarizeChecks(checks)
		if healthFailed(checks) {
			status = "unreachable"
		}
	}
	if check, err := s.nodeSettingsCheck(ctx, row); err != nil {
		return ClusterDetail{}, err
	} else if check.Name != "" {
		checks = append(checks, check)
		status, detail = summarizeChecks(checks)
		if healthFailed(checks) {
			status = "unreachable"
		}
	}
	if check, err := s.createPolicyCheck(ctx, row); err != nil {
		return ClusterDetail{}, err
	} else if check.Name != "" {
		checks = append(checks, check)
		status, detail = summarizeChecks(checks)
		if healthFailed(checks) {
			status = "unreachable"
		}
	}
	if check := privateEgressCheck(row, result); check.Name != "" {
		checks = append(checks, check)
		status, detail = summarizeChecks(checks)
		if healthFailed(checks) {
			status = "unreachable"
		}
	}
	if err := s.storeCheck(ctx, row.ID, status, detail, version, checks); err != nil {
		return ClusterDetail{}, err
	}
	if err := s.recordSamples(ctx, row.ID, status, result.healthLatency, !healthFailed(checks), result.membersAvailable, result.members); err != nil {
		return ClusterDetail{}, err
	}
	return s.clusterDetail(ctx, row.ID)
}

// RemoveCluster revokes the cluster's admin token and its live sandbox keys
// (best effort), then deletes the cluster. Its nodes go too. If the keys
// cannot all be revoked, it refuses unless force is set.
func (s *Service) RemoveCluster(ctx context.Context, ref string, force bool) (Cluster, error) {
	if _, err := requireAdmin(ctx); err != nil {
		return Cluster{}, err
	}
	if s.keyring == nil {
		return Cluster{}, errors.New("no keyring configured")
	}
	row, err := s.findCluster(ctx, ref)
	if err != nil {
		return Cluster{}, err
	}
	nodes, err := s.queries(ctx).ListNodesByCluster(ctx, sql.NullString{String: row.ID, Valid: true})
	if err != nil {
		return Cluster{}, fmt.Errorf("list cluster nodes: %w", err)
	}
	keys, err := s.queries(ctx).ListLiveSandboxKeysByCluster(ctx, row.ID)
	if err != nil {
		if !force {
			return Cluster{}, sandboxKeysNotRevoked(0, row.Slug)
		}
		keys = nil
	}
	if len(keys) > 0 {
		failed, ok := s.revokeKeys(ctx, row, keys)
		if !ok {
			failed = len(keys)
		}
		if failed > 0 && !force {
			return Cluster{}, sandboxKeysNotRevoked(failed, row.Slug)
		}
	}
	if token, err := s.clusterToken(row); err == nil {
		client := s.aerolvmClient(row.AdminURL, token)
		callCtx, cancel := context.WithTimeout(ctx, requestCallTimeout)
		_ = client.RevokeToken(callCtx, row.AdminTokenID)
		cancel()
	}
	// Remove the records Lewbox put in the zone before the cluster (and its
	// rows) go. Best effort: Cloudflare must not block a removal.
	s.removeDNSRecords(ctx, row)
	name, err := s.dnsProfileName(ctx, row.DnsProfileID)
	if err != nil {
		return Cluster{}, err
	}
	storage, err := s.storageProfileName(ctx, row.StorageProfileID)
	if err != nil {
		return Cluster{}, err
	}
	err = s.withTx(ctx, func(ctx context.Context) error {
		n, err := s.queries(ctx).DeleteCluster(ctx, row.ID)
		if err != nil {
			return fmt.Errorf("delete cluster: %w", err)
		}
		if n == 0 {
			return notFound("cluster %q not found", ref)
		}
		return s.record(ctx, Event{
			Name:       "cluster.deleted",
			TargetType: "cluster",
			TargetID:   row.ID,
			TargetName: row.Slug,
		})
	})
	if err != nil {
		return Cluster{}, err
	}
	return toCluster(row, len(nodes), name, storage), nil
}

func sandboxKeysNotRevoked(n int, slug string) error {
	return unavailable("could not revoke %d sandbox keys on %q; fix the connection and try again, or remove it anyway (force)", n, slug)
}

// revokeKeys revokes live sandbox keys on one cluster and reports how many
// failed. ok is false when the cluster's admin token cannot be opened, so
// every key must be treated as failed (and the caller can force).
func (s *Service) revokeKeys(ctx context.Context, cluster db.Cluster, keys []db.SandboxKey) (failed int, ok bool) {
	token, err := s.clusterToken(cluster)
	if err != nil {
		return len(keys), false
	}
	client := s.aerolvmClient(cluster.AdminURL, token)
	for _, key := range keys {
		callCtx, cancel := context.WithTimeout(ctx, requestCallTimeout)
		err := client.RevokeToken(callCtx, key.UpstreamID)
		cancel()
		if err != nil {
			failed++
			continue
		}
		// The token is dead upstream, so the portal must stop showing it live.
		if _, err := s.queries(ctx).RevokeSandboxKey(ctx, db.RevokeSandboxKeyParams{
			RevokedAt: sql.NullTime{Time: s.now(), Valid: true},
			OrgID:     key.OrgID,
			ID:        key.ID,
		}); err != nil {
			s.log.Warn("mark sandbox key revoked failed", "key", key.ID, "err", err)
		}
	}
	return failed, true
}

// ResolveCluster finds a cluster by its ID or slug, or by the name or ID of
// one of its nodes. "cluster/<x>" and "node/<x>" remove any ambiguity.
func (s *Service) ResolveCluster(ctx context.Context, ref string) (Cluster, error) {
	if _, err := requireAdmin(ctx); err != nil {
		return Cluster{}, err
	}
	row, err := s.resolveClusterRow(ctx, ref)
	if err != nil {
		return Cluster{}, err
	}
	return s.clusterWithCount(ctx, row)
}

// CreateJoinToken mints a join token on the cluster so a new machine can join.
func (s *Service) CreateJoinToken(ctx context.Context, ref string, req JoinTokenRequest) (JoinToken, error) {
	if _, err := requireAdmin(ctx); err != nil {
		return JoinToken{}, err
	}
	row, err := s.resolveClusterRow(ctx, ref)
	if err != nil {
		return JoinToken{}, err
	}
	if s.keyring == nil {
		return JoinToken{}, errors.New("no keyring configured")
	}

	role := strings.ToLower(strings.TrimSpace(req.Role))
	if role == "" {
		role = defaultJoinRole
	}
	switch role {
	case "worker", "ingress", "server", "mixed":
	default:
		return JoinToken{}, invalidField("role", "role must be worker, ingress, server or mixed")
	}
	ttl := strings.TrimSpace(req.TTL)
	if ttl == "" {
		ttl = defaultJoinTTL
	}
	tokenRole := role
	if role == "mixed" || role == "server" {
		tokenRole = "server"
	}

	token, err := s.clusterToken(row)
	if err != nil {
		return JoinToken{}, err
	}
	client := s.aerolvmClient(row.AdminURL, token)
	health, err := client.Health(ctx)
	if err != nil {
		return JoinToken{}, unavailable("cluster %q: %s", row.Slug, err)
	}
	join, err := client.CreateJoinToken(ctx, aerolvm.JoinTokenRequest{
		Role:     tokenRole,
		TTL:      ttl,
		Reusable: false,
	})
	if err != nil {
		return JoinToken{}, unavailable("cluster %q: %s", row.Slug, err)
	}
	joinURL := ""
	if len(join.JoinURLs) > 0 {
		joinURL = join.JoinURLs[0]
	}
	if err := s.record(ctx, Event{
		Name:       "join_token.created",
		TargetType: "cluster",
		TargetID:   row.ID,
		TargetName: row.Slug,
		Changes:    map[string]Change{"role": {From: "", To: role}},
	}); err != nil {
		return JoinToken{}, err
	}
	return JoinToken{
		ClusterID:  row.ID,
		Cluster:    row.Slug,
		Runtime:    row.Runtime,
		Version:    health.Version,
		Role:       role,
		TokenRole:  tokenRole,
		Token:      join.Token,
		CACertHash: join.CACertHash,
		JoinURLs:   join.JoinURLs,
		ExpiresAt:  join.ExpiresAt.UTC(),
		Command:    joinCommand(health.Version, joinURL, join.Token, join.CACertHash, role),
	}, nil
}

// releaseTag is an AerolVM release tag, as its installer accepts one.
var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+([.+-][0-9A-Za-z.-]+)?$`)

// joinCommand is the line a machine without the Lewbox CLI runs to join. It
// fetches the installer of the cluster's own version and checks it against
// that release's checksums, instead of piping whatever is newest into sudo.
// Every value is checked or quoted, because a person pastes this into a root
// shell and some of it comes from the cluster.
func joinCommand(version, joinURL, token, caHash, role string) string {
	if !releaseTag.MatchString(version) {
		return ""
	}
	base := "https://github.com/aerol-ai/microvm/releases/download/" + version
	return fmt.Sprintf("curl -fsSLO %s/install.sh && curl -fsSL %s/checksums.txt | grep '  install.sh$' | sha256sum -c - && "+
		"sudo bash install.sh join %s --token %s --ca-cert-hash %s --role %s",
		base, base, shellQuote(joinURL), shellQuote(token), shellQuote(caHash), shellQuote(role))
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// CheckAllClusters checks every cluster as the local principal. It is used by
// the orchestrator's background loop and returns a joined error.
func (s *Service) CheckAllClusters(ctx context.Context) error {
	ctx = WithPrincipal(ctx, LocalPrincipal())
	rows, err := s.queries(ctx).ListClusters(ctx)
	if err != nil {
		return fmt.Errorf("list clusters: %w", err)
	}
	var errs []error
	for _, row := range rows {
		if _, err := s.CheckCluster(ctx, row.ID); err != nil {
			errs = append(errs, fmt.Errorf("check cluster %q: %w", row.Slug, err))
		}
	}
	return errors.Join(errs...)
}

type clusterSpec struct {
	Slug        string
	AdminURL    string
	EndpointURL string
	Runtime     string
	AdminToken  string
	// AdminIP, when valid, is where AdminURL's host is reached when it
	// doesn't resolve (registration only).
	AdminIP netip.Addr
}

type checkResult struct {
	fatal            bool
	principalID      string
	version          string
	healthLatency    time.Duration
	members          []aerolvm.Member
	membersAvailable bool
}

// runChecks runs the cluster requirements in order and stops at the first
// fatal failure. It returns the checks it ran and the facts later steps need.
// checkFailure reports a cluster's failed registration checks. An unreachable
// cluster is a dependency outage (503); a cluster that answered but refused
// the token, version or runtime is a request-value problem (422).
func checkFailure(checks []Check, slug string) error {
	code := CodeInvalid
	for _, check := range checks {
		if !check.OK && check.Name == "health" {
			code = CodeUnavailable
			break
		}
	}
	return &Error{Code: code, Message: fmt.Sprintf("cluster %q failed its checks", slug), Details: checks}
}

func (s *Service) runChecks(ctx context.Context, spec clusterSpec) ([]Check, checkResult) {
	checks := make([]Check, 0, 7)
	var result checkResult
	add := func(c Check) { checks = append(checks, c) }
	pinned := pinnedHostOptions(spec.AdminURL, spec.AdminIP)
	client := s.aerolvmClient(spec.AdminURL, spec.AdminToken, pinned...)

	healthStart := time.Now()
	health, err := client.Health(ctx)
	result.healthLatency = time.Since(healthStart)
	if err != nil {
		result.fatal = true
		add(Check{
			Name:   "health",
			Fatal:  true,
			Detail: fmt.Sprintf("GET %s/health failed: %v; check admin_url and that sandboxd is running", spec.AdminURL, err),
		})
		return checks, result
	}
	result.version = health.Version
	add(Check{Name: "health", OK: true, Detail: fmt.Sprintf("%s, %d node(s)", health.Version, health.ClusterNodes)})

	if !versionAtLeast(health.Version, minAerolVMVersion) {
		result.fatal = true
		add(Check{
			Name:   "version",
			Fatal:  true,
			Detail: fmt.Sprintf("%s is older than %s; upgrade AerolVM on every node", health.Version, minAerolVMVersion),
		})
		return checks, result
	}
	add(Check{Name: "version", OK: true, Detail: health.Version})

	who, err := client.WhoAmI(ctx)
	if err != nil {
		result.fatal = true
		detail := fmt.Sprintf("GET %s/v1/whoami failed: %v", spec.AdminURL, err)
		if apiErr, ok := errors.AsType[*aerolvm.APIError](err); ok && apiErr.Status == 401 {
			detail = "whoami returned 401: check SB_IDENTITY_ENABLED=true on every node and that the token is an admin token (aerolvm token create --role admin --team '*' --expires-in 36500d)"
		}
		add(Check{Name: "admin_token", Fatal: true, Detail: detail})
		return checks, result
	}
	if who.Role != "admin" || who.Team != "*" {
		result.fatal = true
		add(Check{
			Name:   "admin_token",
			Fatal:  true,
			Detail: fmt.Sprintf("token is %q on team %q, want admin on *; mint one with aerolvm token create --role admin --team '*' --expires-in 36500d", who.Role, who.Team),
		})
		return checks, result
	}
	result.principalID = who.Principal.ID
	add(Check{Name: "admin_token", OK: true, Detail: "admin on team *"})

	members, err := client.Members(ctx)
	if err != nil {
		if apiErr, ok := errors.AsType[*aerolvm.APIError](err); ok && apiErr.Status == 503 && strings.Contains(apiErr.Message, "not enabled") {
			result.members = []aerolvm.Member{{
				NodeID:   spec.Slug,
				NodeName: spec.Slug,
				APIURL:   spec.AdminURL,
				Role:     "mixed",
				Alive:    true,
				Version:  health.Version,
			}}
			result.membersAvailable = true
			add(Check{Name: "members", OK: true, Detail: "single node, not in cluster mode"})
		} else {
			add(Check{
				Name:   "members",
				Detail: fmt.Sprintf("GET %s/v1/cluster/members failed: %v", spec.AdminURL, err),
			})
		}
	} else {
		result.members = members.Members
		// An empty list can't be right (the answering node is a member), and
		// syncing it would unregister every node.
		result.membersAvailable = len(members.Members) > 0
		var down []string
		for _, m := range members.Members {
			if !m.Alive {
				down = append(down, memberName(m))
			}
		}
		switch {
		case len(members.Members) == 0:
			add(Check{Name: "members", Detail: "the cluster listed no members; nodes were left as they were"})
		case len(down) > 0:
			add(Check{
				Name:   "members",
				Detail: fmt.Sprintf("nodes not alive: %s; check sandboxd on them", strings.Join(down, ", ")),
			})
		default:
			add(Check{Name: "members", OK: true, Detail: fmt.Sprintf("%d member(s)", len(members.Members))})
		}
	}

	add(runtimeCheck(result.members, spec.Runtime))

	add(s.nodeCertCheck(ctx, spec.AdminToken, result.members, pinned...))

	// A fresh name each time: two checks of one cluster can run at once
	// (the background loop and a request), and a fixed name would refuse
	// the second with a 409, or every check after a failed revoke.
	var suffix [4]byte
	_, _ = rand.Read(suffix[:])
	token, err := client.CreateToken(ctx, aerolvm.CreateTokenRequest{
		Name:      "lewbox-ttl-check-" + hex.EncodeToString(suffix[:]),
		Role:      "runner",
		Team:      "lewbox-check",
		ExpiresIn: "36500d",
	})
	if err != nil {
		add(Check{
			Name:   "token_ttl",
			Detail: fmt.Sprintf("minting a 36500d runner token failed: %v; set SB_TOKEN_MAX_TTL=876000h on every node so keys can last", err),
		})
	} else {
		_ = client.RevokeToken(ctx, token.ID)
		add(Check{Name: "token_ttl", OK: true, Detail: "a 36500d runner token was created and revoked"})
	}

	if spec.EndpointURL == spec.AdminURL {
		add(Check{Name: "endpoint", OK: true, Detail: "same as admin_url"})
	} else {
		endpoint := s.aerolvmClient(spec.EndpointURL, "", pinned...)
		if _, err := endpoint.Health(ctx); err != nil {
			add(Check{
				Name:   "endpoint",
				Detail: fmt.Sprintf("GET %s/health failed: %v; check endpoint_url", spec.EndpointURL, err),
			})
		} else {
			add(Check{Name: "endpoint", OK: true, Detail: fmt.Sprintf("GET %s/health answered", spec.EndpointURL)})
		}
	}
	return checks, result
}

func runtimeCheck(members []aerolvm.Member, runtime string) Check {
	if len(members) == 0 {
		return Check{Name: "runtime", OK: true, Detail: "no members reported"}
	}
	var missing, unknown []string
	for _, m := range members {
		if len(m.Capacity.SupportedRuntimes) == 0 {
			unknown = append(unknown, memberName(m))
			continue
		}
		found := false
		for _, r := range m.Capacity.SupportedRuntimes {
			if r == runtime {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, fmt.Sprintf("%s (%s)", memberName(m), strings.Join(m.Capacity.SupportedRuntimes, ", ")))
		}
	}
	if len(missing) > 0 {
		return Check{
			Name:   "runtime",
			Detail: fmt.Sprintf("%s does not support %s; install the runtime there or register the cluster with the other runtime", strings.Join(missing, ", "), runtime),
		}
	}
	if len(unknown) == len(members) {
		return Check{Name: "runtime", OK: true, Detail: "runtimes not reported yet by " + strings.Join(unknown, ", ")}
	}
	detail := fmt.Sprintf("members support %s", runtime)
	if len(unknown) > 0 {
		detail += "; not reported yet by " + strings.Join(unknown, ", ")
	}
	return Check{Name: "runtime", OK: true, Detail: detail}
}

// nodeCertCheck reads each alive member's cluster certificate expiry from its
// metrics endpoint. Members that do not answer are skipped.
func (s *Service) nodeCertCheck(ctx context.Context, token string, members []aerolvm.Member, opts ...aerolvm.Option) Check {
	expiries := make(map[string]time.Time, len(members))
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, certCheckWorkers)
	)
	for _, member := range members {
		if !member.Alive || member.APIURL == "" {
			continue
		}
		wg.Add(1)
		go func(member aerolvm.Member) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			reqCtx, cancel := context.WithTimeout(ctx, certCheckTimeout)
			defer cancel()
			at, ok, err := s.aerolvmClient(member.APIURL, token, opts...).NodeCertExpiry(reqCtx)
			if err != nil || !ok {
				return
			}
			mu.Lock()
			expiries[memberName(member)] = at
			mu.Unlock()
		}(member)
	}
	wg.Wait()

	if len(expiries) == 0 {
		return Check{Name: "node certificates", OK: true, Detail: "could not read any node's certificate expiry"}
	}
	now := s.now()
	names := make([]string, 0, len(expiries))
	for name := range expiries {
		names = append(names, name)
	}
	sort.Strings(names)
	var expiring []string
	var earliest time.Time
	for _, name := range names {
		at := expiries[name]
		if earliest.IsZero() || at.Before(earliest) {
			earliest = at
		}
		if at.Sub(now) > certWarnWindow {
			continue
		}
		days := int(at.Sub(now).Hours() / 24)
		if days < 0 {
			days = 0
		}
		expiring = append(expiring, fmt.Sprintf("%s's cluster certificate expires in %d days (%s); AerolVM renews it automatically at two-thirds of its life, so renewal has failed: check sandboxd's log on that node", name, days, at.Format("2006-01-02")))
	}
	if len(expiring) > 0 {
		return Check{Name: "node certificates", Detail: strings.Join(expiring, "; ")}
	}
	return Check{Name: "node certificates", OK: true, Detail: "earliest expires " + earliest.Format("2006-01-02")}
}

// syncNodes mirrors members into nodes. It returns a failed members check for
// every name that already belongs to another cluster.
func (s *Service) syncNodes(ctx context.Context, cluster db.Cluster, members []aerolvm.Member) ([]Check, error) {
	now := s.now()
	seen := make(map[string]bool, len(members))
	conflicts := make([]Check, 0)
	for _, m := range members {
		name := strings.TrimSpace(m.NodeID)
		if name == "" {
			name = strings.TrimSpace(m.NodeName)
		}
		if name == "" {
			continue
		}
		seen[name] = true

		existing, err := s.queries(ctx).GetNodeByName(ctx, name)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get node: %w", err)
		}
		if err == nil && existing.ClusterID.Valid && existing.ClusterID.String != cluster.ID {
			slug := existing.ClusterID.String
			if other, err := s.queries(ctx).GetClusterByID(ctx, existing.ClusterID.String); err == nil {
				slug = other.Slug
			}
			conflicts = append(conflicts, Check{
				Name:   "members",
				Detail: fmt.Sprintf("node %q already belongs to cluster %q; rename it or remove it there", name, slug),
			})
			continue
		}

		id := uuid.NewV7().String()
		createdAt := now
		url := m.APIURL
		lastSeen := sql.NullTime{}
		if err == nil {
			id = existing.ID
			createdAt = existing.CreatedAt
			if url == "" {
				url = existing.URL
			}
			if !m.Alive && existing.LastSeenAt.Valid {
				lastSeen = existing.LastSeenAt
			}
		}
		if m.Alive {
			lastSeen = sql.NullTime{Time: now, Valid: true}
		}
		_, err = s.queries(ctx).UpsertClusterNode(ctx, db.UpsertClusterNodeParams{
			ID:         id,
			Name:       name,
			URL:        url,
			ClusterID:  sql.NullString{String: cluster.ID, Valid: true},
			Role:       m.Role,
			Version:    m.Version,
			Alive:      sql.NullInt64{Int64: boolInt(m.Alive), Valid: true},
			LastSeenAt: lastSeen,
			CreatedAt:  createdAt,
		})
		if err != nil {
			return nil, fmt.Errorf("upsert node %q: %w", name, err)
		}
	}

	rows, err := s.queries(ctx).ListNodesByCluster(ctx, sql.NullString{String: cluster.ID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("list cluster nodes: %w", err)
	}
	for _, row := range rows {
		if seen[row.Name] {
			continue
		}
		// Lewbox never forgets a node on its own. A member missing from the
		// list is usually restarting (an upgrade, a rollback, a firewall
		// change), and one AerolVM removed stays until `lewbox node remove`.
		// Either way it is shown down, and keeps the settings it reported.
		if row.Alive.Valid && row.Alive.Int64 == 0 {
			continue
		}
		if _, err := s.queries(ctx).UpsertClusterNode(ctx, db.UpsertClusterNodeParams{
			ID:         row.ID,
			Name:       row.Name,
			URL:        row.URL,
			ClusterID:  row.ClusterID,
			Role:       row.Role,
			Version:    row.Version,
			Alive:      sql.NullInt64{Int64: 0, Valid: true},
			LastSeenAt: row.LastSeenAt,
			CreatedAt:  row.CreatedAt,
		}); err != nil {
			return nil, fmt.Errorf("mark node %q down: %w", row.Name, err)
		}
	}
	return conflicts, nil
}

func (s *Service) clusterDetail(ctx context.Context, id string) (ClusterDetail, error) {
	row, err := s.queries(ctx).GetClusterByID(ctx, id)
	if err != nil {
		return ClusterDetail{}, fmt.Errorf("get cluster: %w", err)
	}
	checks := make([]Check, 0)
	if strings.TrimSpace(row.Checks) != "" {
		if err := json.Unmarshal([]byte(row.Checks), &checks); err != nil {
			return ClusterDetail{}, fmt.Errorf("decode cluster checks: %w", err)
		}
	}
	if checks == nil {
		checks = make([]Check, 0)
	}
	rows, err := s.queries(ctx).ListNodesByCluster(ctx, sql.NullString{String: row.ID, Valid: true})
	if err != nil {
		return ClusterDetail{}, fmt.Errorf("list cluster nodes: %w", err)
	}
	nodes := make([]Node, 0, len(rows))
	for _, r := range rows {
		n := toNode(r)
		n.Cluster = row.Slug
		if err := s.applyNodeOutdated(ctx, &n, r, row); err != nil {
			return ClusterDetail{}, err
		}
		nodes = append(nodes, n)
	}
	profile, err := s.dnsProfileName(ctx, row.DnsProfileID)
	if err != nil {
		return ClusterDetail{}, err
	}
	storage, err := s.storageProfileName(ctx, row.StorageProfileID)
	if err != nil {
		return ClusterDetail{}, err
	}
	return ClusterDetail{Cluster: toCluster(row, len(nodes), profile, storage), Checks: checks, NodeList: nodes}, nil
}

func (s *Service) findCluster(ctx context.Context, ref string) (db.Cluster, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return db.Cluster{}, badRequest("a cluster ID or slug is required")
	}
	var (
		row db.Cluster
		err error
	)
	if id, perr := uuid.Parse(ref); perr == nil {
		row, err = s.queries(ctx).GetClusterByID(ctx, id.String())
	} else {
		row, err = s.queries(ctx).GetClusterBySlug(ctx, ref)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return db.Cluster{}, notFound("cluster %q not found", ref)
	}
	if err != nil {
		return db.Cluster{}, fmt.Errorf("get cluster: %w", err)
	}
	return row, nil
}

func (s *Service) resolveClusterRow(ctx context.Context, ref string) (db.Cluster, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return db.Cluster{}, badRequest("a cluster ID, slug, or node name is required")
	}
	if rest, ok := strings.CutPrefix(ref, "cluster/"); ok {
		return s.findCluster(ctx, rest)
	}
	if rest, ok := strings.CutPrefix(ref, "node/"); ok {
		return s.clusterOfNode(ctx, rest)
	}

	if id, err := uuid.Parse(ref); err == nil {
		if row, err := s.queries(ctx).GetClusterByID(ctx, id.String()); err == nil {
			return row, nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return db.Cluster{}, fmt.Errorf("get cluster: %w", err)
		}
		return s.clusterOfNode(ctx, id.String())
	}

	cluster, clusterErr := s.queries(ctx).GetClusterBySlug(ctx, ref)
	if clusterErr != nil && !errors.Is(clusterErr, sql.ErrNoRows) {
		return db.Cluster{}, fmt.Errorf("get cluster: %w", clusterErr)
	}
	node, nodeErr := s.queries(ctx).GetNodeByName(ctx, ref)
	if nodeErr != nil && !errors.Is(nodeErr, sql.ErrNoRows) {
		return db.Cluster{}, fmt.Errorf("get node: %w", nodeErr)
	}

	clusterFound := clusterErr == nil
	nodeFound := nodeErr == nil && node.ClusterID.Valid
	if clusterFound && nodeFound && node.ClusterID.String != cluster.ID {
		nodeCluster, err := s.queries(ctx).GetClusterByID(ctx, node.ClusterID.String)
		if err != nil {
			return db.Cluster{}, fmt.Errorf("get cluster: %w", err)
		}
		return db.Cluster{}, conflict("%q is both a cluster and a node in cluster %q; say cluster/%s or node/%s",
			ref, nodeCluster.Slug, cluster.Slug, node.Name)
	}
	if clusterFound {
		return cluster, nil
	}
	if nodeFound {
		return s.clusterOfNode(ctx, node.ID)
	}
	return db.Cluster{}, notFound("cluster %q not found", ref)
}

func (s *Service) clusterOfNode(ctx context.Context, ref string) (db.Cluster, error) {
	node, err := s.findNode(ctx, ref)
	if err != nil {
		return db.Cluster{}, err
	}
	if !node.ClusterID.Valid {
		return db.Cluster{}, notFound("node %q is not in a cluster", ref)
	}
	row, err := s.queries(ctx).GetClusterByID(ctx, node.ClusterID.String)
	if err != nil {
		return db.Cluster{}, fmt.Errorf("get cluster: %w", err)
	}
	return row, nil
}

func (s *Service) clusterWithCount(ctx context.Context, row db.Cluster) (Cluster, error) {
	rows, err := s.queries(ctx).ListNodesByCluster(ctx, sql.NullString{String: row.ID, Valid: true})
	if err != nil {
		return Cluster{}, fmt.Errorf("list cluster nodes: %w", err)
	}
	profile, err := s.dnsProfileName(ctx, row.DnsProfileID)
	if err != nil {
		return Cluster{}, err
	}
	storage, err := s.storageProfileName(ctx, row.StorageProfileID)
	if err != nil {
		return Cluster{}, err
	}
	return toCluster(row, len(rows), profile, storage), nil
}

func (s *Service) clusterToken(row db.Cluster) (string, error) {
	if s.keyring == nil {
		return "", errors.New("no keyring configured")
	}
	plaintext, err := s.keyring.Open(row.AdminTokenEnc)
	if err != nil {
		return "", fmt.Errorf("open admin token: %w", err)
	}
	return string(plaintext), nil
}

func (s *Service) aerolvmClient(baseURL, token string, extra ...aerolvm.Option) *aerolvm.Client {
	if len(extra) == 0 {
		return aerolvm.New(baseURL, token, s.aerolvmOptions...)
	}
	opts := append(append([]aerolvm.Option(nil), s.aerolvmOptions...), extra...)
	return aerolvm.New(baseURL, token, opts...)
}

// clusterClient opens the stored admin token and returns a client for the
// cluster's admin URL.
func (s *Service) clusterClient(row db.Cluster) (*aerolvm.Client, error) {
	token, err := s.clusterToken(row)
	if err != nil {
		return nil, err
	}
	return s.aerolvmClient(row.AdminURL, token), nil
}

// quotaClient caps the retry budget for one quota push: none in a request,
// a few seconds in the sync loop.
func (s *Service) quotaClient(row db.Cluster, retry time.Duration) (*aerolvm.Client, error) {
	token, err := s.clusterToken(row)
	if err != nil {
		return nil, err
	}
	opts := append(append([]aerolvm.Option(nil), s.aerolvmOptions...), aerolvm.WithRetry(retry))
	return aerolvm.New(row.AdminURL, token, opts...), nil
}

func (s *Service) nodeCounts(ctx context.Context) (map[string]int, error) {
	rows, err := s.queries(ctx).CountNodesByCluster(ctx)
	if err != nil {
		return nil, fmt.Errorf("count nodes: %w", err)
	}
	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		if row.ClusterID.Valid {
			counts[row.ClusterID.String] = int(row.N)
		}
	}
	return counts, nil
}

func (s *Service) storeCheck(ctx context.Context, id, status, detail, version string, checks []Check) error {
	if err := s.queries(ctx).UpdateClusterCheck(ctx, db.UpdateClusterCheckParams{
		Status:       status,
		StatusDetail: detail,
		Version:      version,
		Checks:       encodeChecks(checks),
		CheckedAt:    sql.NullTime{Time: s.now(), Valid: true},
		ID:           id,
	}); err != nil {
		return fmt.Errorf("update cluster: %w", err)
	}
	return nil
}

// applyConflicts folds node-sync conflicts into the members check, so a
// cluster has one members verdict, not two.
func applyConflicts(checks, conflicts []Check) []Check {
	for _, conflict := range conflicts {
		merged := false
		for i := range checks {
			if checks[i].Name != conflict.Name {
				continue
			}
			checks[i].OK = false
			if checks[i].Detail == "" {
				checks[i].Detail = conflict.Detail
			} else {
				checks[i].Detail += "; " + conflict.Detail
			}
			merged = true
			break
		}
		if !merged {
			checks = append(checks, conflict)
		}
	}
	return checks
}

func summarizeChecks(checks []Check) (status, detail string) {
	status = "ready"
	for _, c := range checks {
		if c.OK {
			continue
		}
		status = "degraded"
		if detail == "" {
			detail = c.Detail
		}
	}
	return status, detail
}

func healthFailed(checks []Check) bool {
	return len(checks) > 0 && checks[0].Name == "health" && !checks[0].OK
}

func encodeChecks(checks []Check) string {
	data, err := json.Marshal(checks)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func toCluster(r db.Cluster, nodes int, profile, storage *string) Cluster {
	c := Cluster{
		ID:                    r.ID,
		Slug:                  r.Slug,
		Name:                  r.Name,
		AdminURL:              r.AdminURL,
		EndpointURL:           r.EndpointURL,
		Runtime:               r.Runtime,
		Domain:                r.Domain,
		DNSProfile:            profile,
		DNSRecords:            r.DnsRecords,
		StorageProfile:        storage,
		StopPolicy:            r.StopPolicy,
		ArchiveLocalRetention: r.ArchiveLocalRetention,
		ArchiveSnapshotName:   r.ArchiveSnapshotName,
		AdvancedSettings:      advancedFromRow(r),
		AdminTokenLast4:       r.AdminTokenLast4,
		Status:                r.Status,
		StatusDetail:          r.StatusDetail,
		Version:               r.Version,
		Nodes:                 nodes,
		CreatedAt:             r.CreatedAt.UTC(),
	}
	if r.CheckedAt.Valid {
		t := r.CheckedAt.Time.UTC()
		c.CheckedAt = &t
	}
	return c
}

// clusterDomain normalizes a cluster's domain. An empty domain means none.
func clusterDomain(raw string) (string, error) {
	domain := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if domain == "" {
		return "", nil
	}
	if !dnsZoneName.MatchString(domain) {
		return "", invalidField("domain", "domain must be a domain name with a dot, such as eu.example.com")
	}
	return domain, nil
}

// clusterDNSRecords checks the dns_records setting. An empty value is auto.
func clusterDNSRecords(raw string) (string, error) {
	records := strings.ToLower(strings.TrimSpace(raw))
	if records == "" {
		records = "auto"
	}
	if records != "auto" && records != "off" {
		return "", invalidField("dns_records", "dns_records must be auto or off")
	}
	return records, nil
}

// clearsDNSProfile reports whether a dns_profile value means "no profile".
func clearsDNSProfile(raw string) bool {
	value := strings.TrimSpace(raw)
	return value == "" || strings.EqualFold(value, "none")
}

// clusterStopPolicy checks what happens to a stopped sandbox: keep it on its
// node (keep) or archive it to the cluster's bucket (archive).
func clusterStopPolicy(raw string) (string, error) {
	policy := strings.ToLower(strings.TrimSpace(raw))
	if policy == "" {
		policy = "keep"
	}
	if policy != "keep" && policy != "archive" {
		return "", invalidField("stop_policy", "stop_policy must be keep or archive")
	}
	return policy, nil
}

// checkStopPolicy refuses a stop policy the cluster can't honour: archiving
// needs a bucket. Both runtimes can archive: AerolVM pushes Firecracker
// snapshots since v0.6.11.
func checkStopPolicy(policy string, hasStorage bool) error {
	if policy == "archive" && !hasStorage {
		return invalidField("storage_profile", "stop_policy archive needs a storage profile")
	}
	return nil
}

// optionalStorageProfile looks up a profile by ID or name, or returns nil for
// an empty value.
func (s *Service) optionalStorageProfile(ctx context.Context, raw string) (*db.StorageProfile, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	row, err := s.findStorageProfile(ctx, raw)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// DomainInZone reports whether domain is the zone itself or a name under it.
func DomainInZone(domain, zone string) bool {
	domain = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
	zone = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(zone)), ".")
	return domain != "" && zone != "" && (domain == zone || strings.HasSuffix(domain, "."+zone))
}

// checkDomainProfile checks that a cluster's domain works with its profile's
// zone. A profile needs a domain to point its certificate and records at.
func checkDomainProfile(domain string, profile *db.DnsProfile) error {
	if profile == nil {
		return nil
	}
	if domain == "" {
		return invalidField("domain", "a domain is required when a DNS profile is set")
	}
	if !DomainInZone(domain, profile.Zone) {
		return invalidField("domain", "domain %s is not in the profile's zone %s", domain, profile.Zone)
	}
	return nil
}

// nullProfileID is the SQL value for an optional DNS profile.
func nullProfileID(profile *db.DnsProfile) sql.NullString {
	if profile == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: profile.ID, Valid: true}
}

// nullStorageProfileID is the SQL value for an optional storage profile.
func nullStorageProfileID(profile *db.StorageProfile) sql.NullString {
	if profile == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: profile.ID, Valid: true}
}

// dnsProfileName is the name of the profile a cluster uses, or nil.
func (s *Service) dnsProfileName(ctx context.Context, id sql.NullString) (*string, error) {
	if !id.Valid {
		return nil, nil
	}
	row, err := s.queries(ctx).GetDNSProfileByID(ctx, id.String)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get DNS profile: %w", err)
	}
	return &row.Name, nil
}

// dnsProfileNames maps profile IDs to names.
func (s *Service) dnsProfileNames(ctx context.Context) (map[string]string, error) {
	rows, err := s.queries(ctx).ListDNSProfiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list DNS profiles: %w", err)
	}
	names := make(map[string]string, len(rows))
	for _, row := range rows {
		names[row.ID] = row.Name
	}
	return names, nil
}

// profileNameAt looks up a profile's name in a dnsProfileNames map.
func profileNameAt(names map[string]string, id sql.NullString) *string {
	if !id.Valid {
		return nil
	}
	name, ok := names[id.String]
	if !ok {
		return nil
	}
	return &name
}

// storageProfileName is the name of the profile a cluster uses, or nil.
func (s *Service) storageProfileName(ctx context.Context, id sql.NullString) (*string, error) {
	if !id.Valid {
		return nil, nil
	}
	row, err := s.queries(ctx).GetStorageProfileByID(ctx, id.String)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get storage profile: %w", err)
	}
	return &row.Name, nil
}

// storageProfileNames maps storage profile IDs to names.
func (s *Service) storageProfileNames(ctx context.Context) (map[string]string, error) {
	rows, err := s.queries(ctx).ListStorageProfiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list storage profiles: %w", err)
	}
	names := make(map[string]string, len(rows))
	for _, row := range rows {
		names[row.ID] = row.Name
	}
	return names, nil
}

func memberName(m aerolvm.Member) string {
	if m.NodeID != "" {
		return m.NodeID
	}
	return m.NodeName
}

func last4(s string) string {
	if len(s) <= 4 {
		return s
	}
	return s[len(s)-4:]
}

// versionAtLeast compares vMAJOR.MINOR.PATCH and ignores any suffix.
func versionAtLeast(got, want string) bool {
	g, ok := parseVersion(got)
	if !ok {
		return false
	}
	w, ok := parseVersion(want)
	if !ok {
		return false
	}
	for i := range g {
		if g[i] != w[i] {
			return g[i] > w[i]
		}
	}
	return true
}

func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	s := strings.TrimSpace(v)
	s = strings.TrimPrefix(s, "v")
	if i := strings.IndexAny(s, "-+ "); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 3 {
		return out, false
	}
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// minEgressFloorVersion is the first AerolVM release whose egress operator
// file holds the deny floor Lewbox writes to block private networks.
const minEgressFloorVersion = "v0.7.0"

// privateEgressCheck reports a cluster that blocks private egress but has a
// member too old to enforce it. Whether each node wrote the floor is the
// node settings check's job. It is omitted when the guard is off or the
// members are unknown.
func privateEgressCheck(row db.Cluster, result checkResult) Check {
	if row.BlockPrivateEgress == 0 || !result.membersAvailable {
		return Check{}
	}
	var old []string
	for _, m := range result.members {
		if m.Version != "" && !versionAtLeast(m.Version, minEgressFloorVersion) {
			old = append(old, fmt.Sprintf("%s (%s)", memberName(m), m.Version))
		}
	}
	if len(old) > 0 {
		return Check{
			Name:   "private_egress",
			Detail: fmt.Sprintf("these nodes run AerolVM older than %s and may not keep sandboxes off private networks: %s; upgrade them", minEgressFloorVersion, strings.Join(old, ", ")),
		}
	}
	return Check{Name: "private_egress", OK: true, Detail: "private networks blocked; every member runs AerolVM " + minEgressFloorVersion + " or later, which enforces it"}
}
