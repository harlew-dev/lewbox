package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	docsfs "github.com/harlew-dev/lewbox/docs"
	docssite "github.com/harlew-dev/lewbox/internal/docs"
	"github.com/harlew-dev/lewbox/internal/httpapi"
	"github.com/harlew-dev/lewbox/internal/logsafe"
	"github.com/harlew-dev/lewbox/internal/service"
	"github.com/harlew-dev/lewbox/internal/webui"
	"github.com/harlew-dev/lewbox/web"
)

// serveOptions are the flags that describe where and how often to serve.
type serveOptions struct {
	port            int
	listen          string
	interval        time.Duration
	syncInterval    time.Duration
	archiveInterval time.Duration
	cookieSecure    string
	trustedOrigins  []string
	trustedProxies  []string
	auditRetention  string

	limitWorkspacesPerHour  int
	limitSandboxKeysPerHour int
	limitAdminKeysPerHour   int
}

func addServeFlags(cmd *cobra.Command, o *serveOptions) {
	cmd.Flags().IntVar(&o.port, "port", envInt("LEWBOX_PORT", 8080),
		"listen on every interface on this port (env LEWBOX_PORT; without it or --listen, 127.0.0.1:8080)")
	cmd.Flags().StringVar(&o.listen, "listen", "",
		"the whole listen address, e.g. :8080 for every interface (env LEWBOX_LISTEN; default 127.0.0.1:8080)")
	cmd.Flags().DurationVar(&o.interval, "check-interval", envDuration("LEWBOX_CHECK_INTERVAL", 60*time.Second),
		"how often to check every cluster; 0 disables (env LEWBOX_CHECK_INTERVAL)")
	cmd.Flags().DurationVar(&o.syncInterval, "sync-interval", envDuration("LEWBOX_SYNC_INTERVAL", 15*time.Second),
		"how often to sync sandboxes and usage; 0 disables (env LEWBOX_SYNC_INTERVAL)")
	cmd.Flags().DurationVar(&o.archiveInterval, "archive-interval", envDuration("LEWBOX_ARCHIVE_INTERVAL", 5*time.Second),
		"how often to archive stopped sandboxes and advance their pushes; 0 disables (env LEWBOX_ARCHIVE_INTERVAL)")
	cmd.Flags().StringVar(&o.cookieSecure, "cookie-secure", envOr("LEWBOX_COOKIE_SECURE", "auto"),
		"session cookie security: auto or always (env LEWBOX_COOKIE_SECURE)")
	cmd.Flags().StringSliceVar(&o.trustedOrigins, "trusted-origin", envList("LEWBOX_TRUSTED_ORIGINS"),
		"extra origin allowed by the CSRF check (repeatable; env LEWBOX_TRUSTED_ORIGINS, comma-separated)")
	cmd.Flags().StringSliceVar(&o.trustedProxies, "trusted-proxy", envList("LEWBOX_TRUSTED_PROXIES"),
		"CIDR of a proxy whose X-Forwarded-For sets the client IP (repeatable; env LEWBOX_TRUSTED_PROXIES, comma-separated)")
	cmd.Flags().StringVar(&o.auditRetention, "audit-retention", envOr("LEWBOX_AUDIT_RETENTION", "90d"),
		"how long to keep the audit trail: 90d, 12h or forever (env LEWBOX_AUDIT_RETENTION)")
	cmd.Flags().IntVar(&o.limitWorkspacesPerHour, "limit-workspaces-per-hour", envInt("LEWBOX_LIMIT_WORKSPACES_PER_HOUR", 5),
		"how many workspaces one account may create per hour; instance admins are exempt; 0 disables (env LEWBOX_LIMIT_WORKSPACES_PER_HOUR)")
	cmd.Flags().IntVar(&o.limitSandboxKeysPerHour, "limit-sandbox-keys-per-hour", envInt("LEWBOX_LIMIT_SANDBOX_KEYS_PER_HOUR", 100),
		"how many sandbox keys one workspace may create per hour; 0 disables (env LEWBOX_LIMIT_SANDBOX_KEYS_PER_HOUR)")
	cmd.Flags().IntVar(&o.limitAdminKeysPerHour, "limit-admin-keys-per-hour", envInt("LEWBOX_LIMIT_ADMIN_KEYS_PER_HOUR", 100),
		"how many admin keys one workspace may create per hour; 0 disables (env LEWBOX_LIMIT_ADMIN_KEYS_PER_HOUR)")
}

// trustedProxyPrefixes parses --trusted-proxy values.
func (o *serveOptions) trustedProxyPrefixes() ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, raw := range o.trustedProxies {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(raw))
		if err != nil {
			return nil, usagef("--trusted-proxy %q is not a CIDR such as 10.0.0.0/8", raw)
		}
		out = append(out, prefix.Masked())
	}
	return out, nil
}

// parseAuditRetention reads --audit-retention: a Go duration (12h), a whole
// number of days (90d), or forever/0 to keep every event.
func parseAuditRetention(raw string) (time.Duration, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "forever", "keep", "none", "0":
		return 0, nil
	}
	if days, err := strconv.Atoi(strings.TrimSuffix(s, "d")); err == nil && strings.HasSuffix(s, "d") {
		if days < 0 {
			return 0, usagef("--audit-retention must not be negative")
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d < 0 {
		return 0, usagef("--audit-retention must be a duration such as 90d or 12h, or forever")
	}
	return d, nil
}

// secureCookies turns --cookie-secure into a router option.
func (o *serveOptions) secureCookies() (bool, error) {
	switch strings.ToLower(strings.TrimSpace(o.cookieSecure)) {
	case "", "auto":
		return false, nil
	case "always":
		return true, nil
	default:
		return false, usagef("--cookie-secure must be auto or always")
	}
}

// addr resolves --listen, --port and their environment fallbacks. Passing
// both flags is an error. With none of them set it listens on 127.0.0.1
// only: the server speaks plain HTTP, so other interfaces are an explicit
// choice (--port or LEWBOX_PORT, which keep meaning every interface, or
// --listen).
func (o *serveOptions) addr(cmd *cobra.Command) (string, error) {
	portSet := cmd.Flags().Changed("port")
	listenSet := cmd.Flags().Changed("listen")
	if portSet && listenSet {
		return "", usagef("--port and --listen cannot be used together")
	}
	switch {
	case listenSet:
		return o.listen, nil
	case portSet:
		return fmt.Sprintf(":%d", o.port), nil
	case os.Getenv("LEWBOX_LISTEN") != "":
		return os.Getenv("LEWBOX_LISTEN"), nil
	case os.Getenv("LEWBOX_PORT") != "":
		return fmt.Sprintf(":%d", o.port), nil
	default:
		return net.JoinHostPort("127.0.0.1", strconv.Itoa(o.port)), nil
	}
}

// exposedWarning is the warning for serving plain HTTP beyond this machine,
// or "" when addr is loopback only or a trusted proxy (which terminates TLS)
// is configured.
func exposedWarning(addr string, proxies []netip.Prefix) string {
	if len(proxies) > 0 {
		return ""
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	if host == "localhost" {
		return ""
	}
	if ip, err := netip.ParseAddr(host); err == nil && ip.Unmap().IsLoopback() {
		return ""
	}
	return fmt.Sprintf("Warning: serving plain HTTP on %s, beyond this machine. Sign-ins and tokens cross the network unencrypted: put TLS in front (see Run in production) and pass --trusted-proxy, or listen on 127.0.0.1.", addr)
}

// orchestratorWarning is printed by the hidden `orchestrator` alias.
const orchestratorWarning = `Warning: "lewbox orchestrator" is now "lewbox dashboard"`

// newDashboardCmd is the dashboard command group: serve and status. Run
// bare, it prints its help.
func newDashboardCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dashboard",
		Short: "Run and check the Lewbox dashboard",
	}
	cmd.AddCommand(newDashboardServeCmd(a, nil), newDashboardStatusCmd(a, nil))
	return cmd
}

// newOrchestratorCmd is the hidden alias for `dashboard`, kept so scripts
// and units still running `lewbox orchestrator` keep working. Bare, it still
// serves.
func newOrchestratorCmd(a *app) *cobra.Command {
	o := &serveOptions{}
	warn := func() { fmt.Fprintln(a.stderr, orchestratorWarning) }
	cmd := &cobra.Command{
		Use:    "orchestrator",
		Short:  "Run and check the Lewbox dashboard (old name)",
		Hidden: true,
		Args:   usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			warn()
			return a.runServe(cmd, o)
		},
	}
	addServeFlags(cmd, o)
	cmd.AddCommand(newDashboardServeCmd(a, warn), newDashboardStatusCmd(a, warn))
	return cmd
}

// newServeCmd is the shortcut for `dashboard serve`.
func newServeCmd(a *app) *cobra.Command {
	o := &serveOptions{}
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the Lewbox dashboard (same as dashboard serve)",
		Args:  usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runServe(cmd, o)
		},
	}
	addServeFlags(cmd, o)
	return cmd
}

// newDashboardServeCmd runs the dashboard. warn, if set, prints the
// compatibility warning before serving.
func newDashboardServeCmd(a *app, warn func()) *cobra.Command {
	o := &serveOptions{}
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the Lewbox dashboard",
		Args:  usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if warn != nil {
				warn()
			}
			return a.runServe(cmd, o)
		},
	}
	addServeFlags(cmd, o)
	return cmd
}

// runServe opens the local database, bootstraps the first admin if asked and
// serves the API. The server always runs in local mode; it owns the database.
func (a *app) runServe(cmd *cobra.Command, o *serveOptions) error {
	addr, err := o.addr(cmd)
	if err != nil {
		return err
	}
	secureCookies, err := o.secureCookies()
	if err != nil {
		return err
	}
	proxies, err := o.trustedProxyPrefixes()
	if err != nil {
		return err
	}
	retention, err := parseAuditRetention(o.auditRetention)
	if err != nil {
		return err
	}
	if warning := exposedWarning(addr, proxies); warning != "" {
		fmt.Fprintln(a.stderr, warning)
	}
	// Every server log line is scrubbed, including the background loops'.
	log := logsafe.WrapLogger(slog.New(slog.NewJSONHandler(a.stderr, nil)))
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	svc, err := a.service(ctx)
	if err != nil {
		return err
	}
	a.svc.SetAuditRetention(retention)
	svc.SetLogger(log)
	if err := bootstrapAdmin(ctx, svc, log); err != nil {
		return err
	}
	log.Info("database ready", "path", a.dbPath)
	svc.SetSyncInterval(o.syncInterval)
	for name, n := range map[string]int{
		"--limit-workspaces-per-hour":   o.limitWorkspacesPerHour,
		"--limit-sandbox-keys-per-hour": o.limitSandboxKeysPerHour,
		"--limit-admin-keys-per-hour":   o.limitAdminKeysPerHour,
	} {
		if n < 0 {
			return usagef("%s must be 0 (no limit) or more, not %d", name, n)
		}
	}
	svc.SetCreateLimits(o.limitWorkspacesPerHour, o.limitSandboxKeysPerHour, o.limitAdminKeysPerHour)
	startClusterChecks(ctx, svc, o.interval, log)
	startSync(ctx, svc, o.syncInterval, log)
	startArchives(ctx, svc, o.archiveInterval, log)
	consumerDocs, platformDocs, err := loadDocs()
	if err != nil {
		return err
	}
	dist := webDist()
	if _, err := fs.Stat(dist, "index.html"); err != nil {
		log.Info("dashboard UI not built", "hint", "npm --prefix web ci && npm --prefix web run build")
	} else {
		log.Info("dashboard UI ready")
	}
	return serve(ctx, addr, webui.Handler(httpapi.NewRouter(svc, log,
		httpapi.WithCookieSecure(secureCookies),
		httpapi.WithTrustedOrigins(o.trustedOrigins),
		httpapi.WithTrustedProxies(proxies),
		httpapi.WithDocs(consumerDocs),
		httpapi.WithPlatform(platformDocs),
	), dist,
		webui.Book{Prefix: "/docs", Site: consumerDocs},
		webui.Book{Prefix: "/platform", Site: platformDocs},
	), log)
}

// startArchives runs the archiver in the background until ctx ends.
func startArchives(ctx context.Context, svc *service.Service, every time.Duration, log *slog.Logger) {
	if every <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := svc.ArchivePass(ctx); err != nil {
					log.Warn("archive pass failed", "err", err)
				}
			}
		}
	}()
}

// loadDocs parses the embedded documentation books (consumer and platform),
// or the folder named by LEWBOX_DOCS_DIR when it is set. That folder holds the
// same consumer/ and platform/ sub-folders (development: edits need a
// restart).
func loadDocs() (*docssite.Site, *docssite.Site, error) {
	if dir := strings.TrimSpace(os.Getenv("LEWBOX_DOCS_DIR")); dir != "" {
		consumer, platform, err := docssite.LoadBooks(os.DirFS(dir))
		if err != nil {
			return nil, nil, fmt.Errorf("load docs from %s: %w", dir, err)
		}
		return consumer, platform, nil
	}
	consumer, platform, err := docssite.LoadBooks(docsfs.FS)
	if err != nil {
		return nil, nil, fmt.Errorf("load embedded docs: %w", err)
	}
	return consumer, platform, nil
}

// webDist returns the built web console, or the folder named by
// LEWBOX_WEB_DIR when it is set (development).
func webDist() fs.FS {
	if dir := strings.TrimSpace(os.Getenv("LEWBOX_WEB_DIR")); dir != "" {
		return os.DirFS(dir)
	}
	return web.DistFS()
}

// bootstrapAdmin creates the first instance admin when the bootstrap
// environment is set. It never logs the password.
func bootstrapAdmin(ctx context.Context, svc *service.Service, log *slog.Logger) error {
	email := strings.TrimSpace(os.Getenv("LEWBOX_BOOTSTRAP_ADMIN_EMAIL"))
	password := os.Getenv("LEWBOX_BOOTSTRAP_ADMIN_PASSWORD")
	if file := strings.TrimSpace(os.Getenv("LEWBOX_BOOTSTRAP_ADMIN_PASSWORD_FILE")); file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read bootstrap password file: %w", err)
		}
		password = strings.TrimRight(string(b), "\r\n")
	}
	if email == "" || password == "" {
		return nil
	}
	created, err := svc.BootstrapAdmin(ctx, email, password)
	if err != nil {
		return fmt.Errorf("bootstrap admin: %w", err)
	}
	if created {
		log.Info("bootstrap admin created", "email", email)
	} else {
		log.Info("bootstrap admin already exists", "email", email)
	}
	return nil
}

// dashboardStatus is printed by `dashboard status`.
type dashboardStatus struct {
	Listening bool   `json:"listening"`
	Healthy   bool   `json:"healthy"`
	Version   string `json:"version"`
}

// newDashboardStatusCmd asks the local dashboard's health route. warn, if
// set, prints the compatibility warning first.
func newDashboardStatusCmd(a *app, warn func()) *cobra.Command {
	o := &serveOptions{}
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Check the dashboard on this machine (GET /v0/health)",
		Args:  usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if warn != nil {
				warn()
			}
			addr, err := o.addr(cmd)
			if err != nil {
				return err
			}
			out := dashboardStatus{Version: version}
			c := &http.Client{Timeout: 5 * time.Second}
			res, err := c.Get(healthURL(addr))
			if err == nil {
				defer res.Body.Close()
				out.Listening = true
				var health service.HealthResponse
				if res.StatusCode == http.StatusOK && json.NewDecoder(res.Body).Decode(&health) == nil {
					out.Healthy = health.OK
				}
			}
			return a.write(out)
		},
	}
	addServeFlags(cmd, o)
	return cmd
}

// healthURL turns a listen address into the loopback health URL.
func healthURL(addr string) string {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		if rest, ok := strings.CutPrefix(addr, ":"); ok {
			port = rest
		} else {
			port = addr
		}
	}
	return "http://" + net.JoinHostPort("127.0.0.1", port) + httpapi.Prefix + "/health"
}

// envInt reads an integer from the environment, falling back to def.
func envInt(key string, def int) int {
	v := envOr(key, "")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

// envList reads a comma-separated list from the environment. Blank entries
// are dropped.
func envList(key string) []string {
	v := strings.TrimSpace(envOr(key, ""))
	if v == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(v, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
