// Command lewbox is the Lewbox binary: the dashboard server and the CLI.
//
// Every CLI command calls a backend.Backend method and prints the same JSON as
// the service, on stdout for success and as the API's {error: {code, message}}
// body on stderr (exit 1) for failures. On a terminal it prints text instead.
package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/harlew-dev/lewbox/internal/backend"
	"github.com/harlew-dev/lewbox/internal/cliconfig"
	"github.com/harlew-dev/lewbox/internal/client"
	"github.com/harlew-dev/lewbox/internal/db"
	"github.com/harlew-dev/lewbox/internal/httpapi"
	"github.com/harlew-dev/lewbox/internal/machine"
	"github.com/harlew-dev/lewbox/internal/secrets"
	"github.com/harlew-dev/lewbox/internal/service"
)

// version is set at build time: -ldflags "-X main.version=v0.1.0".
var version = "dev"

func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		version = moduleVersion(version, info)
	}
}

// lewboxTag is the shape of a Lewbox release tag (see `make release`). Go
// module pseudo-versions such as v0.2.1-0.20261112211700-0123456789ab fit it.
var lewboxTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)

// moduleVersion is the version for a binary built without -ldflags. `go
// install github.com/harlew-dev/lewbox/cmd/lewbox@v0.2.0` builds from the
// module cache and records the module's version, so that binary reports
// v0.2.0 and `lewbox update` can compare it with a release. A build from a
// checkout records VCS settings instead; it stays "dev" unless -ldflags set it.
func moduleVersion(set string, info *debug.BuildInfo) string {
	if set != "dev" || !lewboxTag.MatchString(info.Main.Version) {
		return set
	}
	for _, s := range info.Settings {
		if strings.HasPrefix(s.Key, "vcs") {
			return set
		}
	}
	return info.Main.Version
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI and returns the process exit code.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return runWithInput(ctx, args, os.Stdin, stdout, stderr)
}

// runWithInput is run with an injectable stdin, so tests can feed passwords
// through --password-stdin and answer confirmation prompts.
func runWithInput(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return runWithApp(ctx, args, stdin, stdout, stderr, nil)
}

// runWithApp is runWithInput with the machine dependencies replaced, which is
// how the install, node add and update tests avoid sudo and the network.
func runWithApp(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, hd *hostDeps) int {
	a := &app{stdin: stdin, stdout: stdout, stderr: stderr, hd: hd}
	defer a.close()

	root := newRootCmd(a)
	root.SetArgs(args)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)

	err := root.ExecuteContext(ctx)
	if err == nil {
		return 0
	}
	if errors.Is(err, errCanceled) {
		return 0
	}
	if exit, ok := errors.AsType[*exitError](err); ok {
		return exit.code
	}
	if usage, ok := errors.AsType[*usageError](err); ok {
		fmt.Fprintln(stderr, "Error:", usage.err)
		return 2
	}
	if ctx.Err() != nil && errors.Is(err, context.Canceled) {
		return 130
	}
	a.printError(err)
	return 1
}

// usageError marks a bad invocation: unknown flag, wrong arguments or two
// conflicting flags. It exits 2.
type usageError struct {
	err error
}

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

func usagef(format string, a ...any) error {
	return &usageError{err: fmt.Errorf(format, a...)}
}

// usageArgs wraps cobra's argument validators so their errors exit 2.
func usageArgs(fn cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := fn(cmd, args); err != nil {
			return &usageError{err: err}
		}
		return nil
	}
}

// exitError returns a specific process exit code without printing an error.
type exitError struct {
	code int
}

func (e *exitError) Error() string { return fmt.Sprintf("exit %d", e.code) }

// errCanceled means the user declined a confirmation prompt; it exits 0.
var errCanceled = errors.New("canceled")

// app holds what commands share. The database is opened on first use, so
// commands that don't need it (version, help, remote calls) never touch it.
type app struct {
	dbPath      string
	keyringPath string
	conn        *sql.DB
	svc         *service.Service

	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer

	jsonFlag    bool
	yes         bool
	contextName string

	// applied is the node files this command last applied on this machine,
	// so a later step that would write the same files skips the pass.
	applied *machine.NodeFiles
	apiURL  string
	org     string

	cfg *cliconfig.Store
	hd  *hostDeps
}

func (a *app) service(ctx context.Context) (*service.Service, error) {
	if a.svc != nil {
		return a.svc, nil
	}
	conn, err := db.Open(ctx, a.dbPath)
	if err != nil {
		return nil, err
	}
	a.conn = conn
	keyring, err := secrets.LoadOrCreate(a.keyringFile())
	if err != nil {
		return nil, err
	}
	a.svc = service.New(conn, service.WithKeyring(keyring),
		service.WithCloudflareURL(os.Getenv("LEWBOX_CLOUDFLARE_API_URL")),
		service.WithAerolVMReleaseURL(os.Getenv("LEWBOX_AEROLVM_RELEASE_URL")))
	return a.svc, nil
}

// keyringFile is the --keyring flag or, by default, keyring.key next to the
// database so one database always uses one keyring.
func (a *app) keyringFile() string {
	if a.keyringPath != "" {
		return a.keyringPath
	}
	return filepath.Join(filepath.Dir(a.dbPath), "keyring.key")
}

func (a *app) close() {
	if a.conn != nil {
		a.conn.Close()
	}
}

// store loads the saved contexts once per process.
func (a *app) store() (*cliconfig.Store, error) {
	if a.cfg != nil {
		return a.cfg, nil
	}
	dir, err := cliconfig.DefaultDir()
	if err != nil {
		return nil, err
	}
	a.cfg, err = cliconfig.Load(dir)
	if err != nil {
		return nil, err
	}
	return a.cfg, nil
}

// resolve picks the backend a command should use and returns the selection it
// described.
func (a *app) resolve(ctx context.Context) (backend.Backend, cliconfig.Selection, error) {
	store, err := a.store()
	if err != nil {
		return nil, cliconfig.Selection{}, err
	}
	sel, err := store.Select(cliconfig.Options{
		Context: a.contextName,
		APIURL:  a.apiURL,
		Token:   os.Getenv("LEWBOX_TOKEN"),
	})
	if err != nil {
		return nil, cliconfig.Selection{}, err
	}
	if sel.Mode == cliconfig.ModeLocal {
		svc, err := a.service(ctx)
		if err != nil {
			return nil, cliconfig.Selection{}, err
		}
		return backend.Local{Svc: svc}, sel, nil
	}
	return client.New(sel.APIURL, sel.Token, nil), sel, nil
}

// call adapts a backend call into a cobra RunE that prints the result.
func (a *app) call(fn func(ctx context.Context, b backend.Backend, args []string) (any, error)) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		b, _, err := a.resolve(cmd.Context())
		if err != nil {
			return err
		}
		resp, err := fn(cmd.Context(), b, args)
		if err != nil {
			return err
		}
		return a.write(resp)
	}
}

// callDelete adapts a backend delete into a cobra RunE. A delete answers 204
// with no body, so --json prints nothing; text mode prints one confirmation
// line built from the argument the user typed.
func (a *app) callDelete(verb, noun string, fn func(ctx context.Context, b backend.Backend, args []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		b, _, err := a.resolve(cmd.Context())
		if err != nil {
			return err
		}
		if err := fn(cmd.Context(), b, args); err != nil {
			return err
		}
		return a.writeDelete(verb, noun, args[0])
	}
}

// writeDelete prints the delete confirmation in text mode and nothing in JSON
// mode, matching the API's empty 204 body.
func (a *app) writeDelete(verb, noun, ref string) error {
	if a.jsonMode() {
		return nil
	}
	return renderDelete(a.stdout, verb, noun, ref)
}

// callWithFreshProof is call for commands that need the caller's current
// password as fresh proof (D43). Local mode needs none: it is already root on
// the box. On a terminal the CLI asks without echo; otherwise the password
// comes from --current-password-file, never from a flag value that would land
// in shell history.
func (a *app) callWithFreshProof(file string, fn func(ctx context.Context, b backend.Backend, sel cliconfig.Selection, password string, args []string) (any, error)) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		b, sel, err := a.resolve(cmd.Context())
		if err != nil {
			return err
		}
		password, err := a.currentPassword(cmd, sel, file)
		if err != nil {
			return err
		}
		resp, err := fn(cmd.Context(), b, sel, password, args)
		if err != nil {
			return err
		}
		return a.write(resp)
	}
}

// currentPassword reads the caller's password for fresh proof. Local mode
// needs none. It comes from the first line of the file named by
// --current-password-file when one is given; otherwise a terminal asks for
// it without echo, as login does.
func (a *app) currentPassword(cmd *cobra.Command, sel cliconfig.Selection, file string) (string, error) {
	if sel.Mode == cliconfig.ModeLocal {
		return "", nil
	}
	if file == "" {
		if f, ok := a.stdin.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			return promptPassword(cmd, f, "Current password: ")
		}
		return "", usagef("stdin is not a terminal: pass --current-password-file")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("read --current-password-file: %w", err)
	}
	line, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSuffix(line, "\r"), nil
}

// jsonMode reports whether output is JSON: --json, LEWBOX_OUTPUT=json, or a
// stdout that isn't a terminal.
func (a *app) jsonMode() bool {
	if a.jsonFlag {
		return true
	}
	return !isTerminal(a.stdout)
}

// terminal reports whether both ends are terminals, so prompts make sense.
func (a *app) terminal() bool {
	return isTerminal(a.stdout) && isTerminalReader(a.stdin)
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func isTerminalReader(r io.Reader) bool {
	f, ok := r.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// confirm asks before a destructive command. In JSON mode or without a
// terminal it requires --yes instead.
func (a *app) confirm(question string) error {
	return a.ask(question, false)
}

// confirmDefaultYes is confirm for a step the user has already asked for by
// name, such as install: an empty answer means yes. Outside a terminal it
// still requires --yes.
func (a *app) confirmDefaultYes(question string) error {
	return a.ask(question, true)
}

func (a *app) ask(question string, defaultYes bool) error {
	if a.yes {
		return nil
	}
	if a.jsonMode() || !a.terminal() {
		return usagef("pass --yes to confirm")
	}
	hint := "[y/N]"
	if defaultYes {
		hint = "[Y/n]"
	}
	fmt.Fprintf(a.stderr, "%s %s ", question, hint)
	line, err := bufio.NewReader(a.stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	fmt.Fprintln(a.stderr)
	if confirmed(line, defaultYes) {
		return nil
	}
	return errCanceled
}

// confirmed reads an answer to a [y/N] or [Y/n] question. Only y or yes
// (any case) confirms, and an empty answer takes the default; anything else
// declines.
func confirmed(line string, defaultYes bool) bool {
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true
	case "":
		return defaultYes
	}
	return false
}

// write prints a result as JSON or text. A paged list also prints its page
// summary to stderr in text mode; --json stays byte-identical to the API.
func (a *app) write(v any) error {
	if a.jsonMode() {
		return httpapi.Encode(a.stdout, v)
	}
	if err := renderAt(a.stdout, v, time.Now()); err != nil {
		return err
	}
	if line, ok := pageLine(v); ok {
		fmt.Fprintln(a.stderr, line)
	}
	return nil
}

// printError prints a failure the way the current output mode wants it.
func (a *app) printError(err error) {
	if se, ok := errors.AsType[*service.Error](err); ok {
		if a.jsonMode() {
			_, body := httpapi.ErrorFrom(err)
			_ = httpapi.Encode(a.stderr, body)
			return
		}
		fmt.Fprintln(a.stderr, "Error:", se.Message)
		for _, c := range failedChecks(se.Details) {
			if c.OK {
				continue
			}
			fmt.Fprintf(a.stderr, "  %s: %s\n", c.Name, c.Detail)
		}
		return
	}
	fmt.Fprintln(a.stderr, "Error:", err)
}

func newRootCmd(a *app) *cobra.Command {
	root := &cobra.Command{
		Use:           "lewbox",
		Short:         "Lewbox: run a sandbox business on your own AerolVM clusters",
		SilenceUsage:  true,
		SilenceErrors: true, // run prints errors
	}
	root.PersistentFlags().StringVar(&a.dbPath, "db", envOr("LEWBOX_DB", defaultDBPath()),
		"path to the SQLite database (env LEWBOX_DB)")
	root.PersistentFlags().StringVar(&a.keyringPath, "keyring", envOr("LEWBOX_KEYRING_FILE", ""),
		"path to the keyring file (env LEWBOX_KEYRING_FILE; default keyring.key next to the database)")
	root.PersistentFlags().StringVar(&a.contextName, "context", envOr("LEWBOX_CONTEXT", ""),
		"which saved sign-in to use (env LEWBOX_CONTEXT)")
	root.PersistentFlags().StringVar(&a.apiURL, "api-url", envOr("LEWBOX_API_URL", ""),
		"talk to this Lewbox dashboard (env LEWBOX_API_URL)")
	root.PersistentFlags().StringVar(&a.org, "org", envOr("LEWBOX_ORG", ""),
		"organization ID or slug for organization commands (env LEWBOX_ORG; default: lewbox org use)")
	root.PersistentFlags().BoolVar(&a.jsonFlag, "json", os.Getenv("LEWBOX_OUTPUT") == "json",
		"print JSON, byte-identical to the API (env LEWBOX_OUTPUT=json)")
	root.PersistentFlags().BoolVarP(&a.yes, "yes", "y", false, "skip confirmations")
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &usageError{err: err}
	})

	root.AddCommand(
		newServeCmd(a),
		newDashboardCmd(a),
		newOrchestratorCmd(a),
		newHealthCmd(a),
		newLoginCmd(a),
		newLogoutCmd(a),
		newWhoamiCmd(a),
		newContextCmd(a),
		newStatusCmd(a),
		newInstallCmd(a),
		newNodeCmd(a),
		newClusterCmd(a),
		newOverviewCmd(a),
		newFirewallCmd(a),
		newUserCmd(a),
		newTokenCmd(a),
		newOrgCmd(a),
		newMemberCmd(a),
		newAdminKeyCmd(a),
		newSandboxKeyCmd(a),
		newSandboxCmd(a),
		newSnapshotCmd(a),
		newArchiveCmd(a),
		newUsageCmd(a),
		newLimitsCmd(a),
		newRegionCmd(a),
		newPlanCmd(a),
		newEventsCmd(a),
		newDNSProfileCmd(a),
		newStorageProfileCmd(a),
		newSubscriptionCmd(a),
		newSettingsCmd(a),
		newSetupLinkCmd(a),
		newUpdateCmd(a),
		newVersionCmd(),
	)
	return root
}

// newHealthCmd mirrors GET /v0/health.
func newHealthCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "health",
		Short: "Report whether Lewbox is up (GET /v0/health)",
		Args:  usageArgs(cobra.NoArgs),
		RunE: a.call(func(ctx context.Context, b backend.Backend, _ []string) (any, error) {
			return b.Health(ctx)
		}),
	}
}

// newNodeCmd mirrors /v0/nodes.
func newNodeCmd(a *app) *cobra.Command {
	node := &cobra.Command{
		Use:     "node",
		Aliases: []string{"nodes"},
		Short:   "Manage AerolVM nodes",
	}

	add := newAddNodeCmd(a)

	var nodeCluster, nodeRole, nodeAlive string
	var nodeQuery service.ListQuery
	list := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List nodes (GET /v0/nodes)",
		Args:    usageArgs(cobra.NoArgs),
		RunE: a.call(func(ctx context.Context, b backend.Backend, _ []string) (any, error) {
			return b.ListNodes(ctx, service.ListNodesRequest{ListQuery: nodeQuery, Cluster: nodeCluster, Role: nodeRole, Alive: nodeAlive})
		}),
	}
	list.Flags().StringVar(&nodeCluster, "cluster", "", "only nodes in these cluster IDs or slugs, comma separated")
	list.Flags().StringVar(&nodeRole, "role", "", "only server, worker, ingress or mixed nodes, comma separated")
	list.Flags().StringVar(&nodeAlive, "alive", "", "only alive (true) or down (false) nodes")
	addListFlags(list, &nodeQuery, "cluster or name; prefix with - to reverse")

	get := &cobra.Command{
		Use:   "get <id|name>",
		Short: "Show a node (GET /v0/nodes/{node})",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
			return b.GetNode(ctx, args[0])
		}),
	}

	var force bool
	remove := &cobra.Command{
		Use:     "remove <id|name>",
		Aliases: []string{"rm", "delete"},
		Short:   "Remove a node (DELETE /v0/nodes/{node})",
		Args:    usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.confirm(fmt.Sprintf("Remove node %q?", args[0])); err != nil {
				return err
			}
			return a.callDelete("Removed", "node", func(ctx context.Context, b backend.Backend, args []string) error {
				return b.RemoveNode(ctx, args[0], service.RemoveNodeRequest{Force: force})
			})(cmd, args)
		},
	}
	remove.Flags().BoolVar(&force, "force", false, "delete it even if it still owns sandboxes")

	node.AddCommand(add, list, get, remove, newConfigureNodeCmd(a), newCleanupNodeCmd(a))
	return node
}

// optionalFlag parses a `cluster set` flag into a PATCH field. An empty value,
// none or off clears the setting.
func optionalFlag[T any](name, raw string, parse func(string) (T, error)) (service.Optional[T], error) {
	value := strings.TrimSpace(raw)
	if value == "" || strings.EqualFold(value, "none") || strings.EqualFold(value, "off") {
		return service.OptionalNull[T](), nil
	}
	parsed, err := parse(value)
	if err != nil {
		return service.Optional[T]{}, usagef("--%s: %v", name, err)
	}
	return service.OptionalOf(parsed), nil
}

// newClusterCmd mirrors /v0/clusters.
func newClusterCmd(a *app) *cobra.Command {
	cluster := &cobra.Command{
		Use:     "cluster",
		Aliases: []string{"clusters"},
		Short:   "Manage AerolVM clusters",
	}

	var (
		adminURL, endpointURL, runtime, clusterName string
		tokenStdin                                  bool
		dockerTimeout, destroyIfIdleFor, maxAge     string
		firecrackerHandshakeTimeout                 string
		maxSandboxCPU                               float64
		maxSandboxMemoryMB, maxSandboxDiskGB        int64
		idleStopMinutes, firecrackerVMSlots         int64
		blockPrivateEgress                          bool
	)
	add := &cobra.Command{
		Use:     "add <slug>",
		Aliases: []string{"create"},
		Short:   "Register and validate a cluster (POST /v0/clusters)",
		Example: "  printf '%s' \"$TOKEN\" | lewbox cluster add eu-west --admin-url https://eu-west.api.acme.dev --admin-token-stdin",
		Args:    usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			token, err := readSecret(cmd, tokenStdin, "--admin-token-stdin")
			if err != nil {
				return err
			}
			return a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
				req := service.AddClusterRequest{
					Slug:                        args[0],
					Name:                        clusterName,
					AdminURL:                    adminURL,
					EndpointURL:                 endpointURL,
					Runtime:                     runtime,
					AdminToken:                  token,
					DockerTimeout:               dockerTimeout,
					DestroyIfIdleFor:            destroyIfIdleFor,
					MaxAge:                      maxAge,
					FirecrackerHandshakeTimeout: firecrackerHandshakeTimeout,
				}
				if cmd.Flags().Changed("max-sandbox-cpu") {
					value := maxSandboxCPU
					req.MaxSandboxCPU = &value
				}
				if cmd.Flags().Changed("max-sandbox-memory-mb") {
					value := maxSandboxMemoryMB
					req.MaxSandboxMemoryMB = &value
				}
				if cmd.Flags().Changed("max-sandbox-disk-gb") {
					value := maxSandboxDiskGB
					req.MaxSandboxDiskGB = &value
				}
				if cmd.Flags().Changed("idle-stop-minutes") {
					value := idleStopMinutes
					req.IdleStopMinutes = &value
				}
				if cmd.Flags().Changed("firecracker-vm-slots") {
					value := firecrackerVMSlots
					req.FirecrackerVMSlots = &value
				}
				if cmd.Flags().Changed("block-private-egress") {
					value := blockPrivateEgress
					req.BlockPrivateEgress = &value
				}
				return b.AddCluster(ctx, req)
			})(cmd, args)
		},
	}
	add.Flags().StringVar(&adminURL, "admin-url", "", "the cluster's admin API URL (required)")
	add.Flags().StringVar(&endpointURL, "endpoint-url", "", "the endpoint customers use (default: admin-url)")
	add.Flags().StringVar(&runtime, "runtime", "docker", "runtime: docker or firecracker")
	add.Flags().StringVar(&clusterName, "name", "", "a display name (default: the slug)")
	add.Flags().BoolVar(&tokenStdin, "admin-token-stdin", false, "read the admin token from stdin (required)")
	add.Flags().StringVar(&dockerTimeout, "docker-timeout", "", "sandboxd's HTTP client timeout, from 1m to 2h (default 15m)")
	add.Flags().Float64Var(&maxSandboxCPU, "max-sandbox-cpu", 0, "the most CPUs one sandbox may have (default: no cap)")
	add.Flags().Int64Var(&maxSandboxMemoryMB, "max-sandbox-memory-mb", 0, "the most memory one sandbox may have in MB (default: no cap)")
	add.Flags().Int64Var(&maxSandboxDiskGB, "max-sandbox-disk-gb", 0, "the most disk one sandbox may have in GB (default: no cap)")
	add.Flags().Int64Var(&idleStopMinutes, "idle-stop-minutes", 0, "stop a sandbox idle this many minutes (default: off)")
	add.Flags().StringVar(&destroyIfIdleFor, "destroy-if-idle-for", "", "delete a sandbox idle this long, at most 720h (default: off)")
	add.Flags().StringVar(&maxAge, "max-age", "", "delete a sandbox this old, at most 720h (default: off)")
	add.Flags().Int64Var(&firecrackerVMSlots, "firecracker-vm-slots", 0, "Firecracker TAP pool size, 256-1024 (default: AerolVM's 256)")
	add.Flags().StringVar(&firecrackerHandshakeTimeout, "firecracker-handshake-timeout", "", "Firecracker guest agent wait, from 1s to 2m (default: AerolVM's 5s)")
	add.Flags().BoolVar(&blockPrivateEgress, "block-private-egress", true, "keep sandboxes off private networks (=false to allow them)")
	_ = add.MarkFlagRequired("admin-url")
	_ = add.MarkFlagRequired("admin-token-stdin")

	list := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List clusters (GET /v0/clusters)",
		Args:    usageArgs(cobra.NoArgs),
		RunE: a.call(func(ctx context.Context, b backend.Backend, _ []string) (any, error) {
			return b.ListClusters(ctx)
		}),
	}

	get := &cobra.Command{
		Use:   "get <id|slug>",
		Short: "Show a cluster (GET /v0/clusters/{cluster})",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
			return b.GetCluster(ctx, args[0])
		}),
	}

	check := &cobra.Command{
		Use:   "check <id|slug>",
		Short: "Run the cluster checks now (POST /v0/clusters/{cluster}/check)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
			return b.CheckCluster(ctx, args[0])
		}),
	}

	var removeForce bool
	remove := &cobra.Command{
		Use:     "remove <id|slug>",
		Aliases: []string{"rm", "delete"},
		Short:   "Unregister a cluster (DELETE /v0/clusters/{cluster})",
		Args:    usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.confirm(fmt.Sprintf("Remove cluster %q?", args[0])); err != nil {
				return err
			}
			return a.callDelete("Removed", "cluster", func(ctx context.Context, b backend.Backend, args []string) error {
				return b.RemoveCluster(ctx, args[0], removeForce)
			})(cmd, args)
		},
	}
	remove.Flags().BoolVar(&removeForce, "force", false, "remove it even if its sandbox keys cannot be revoked")

	var joinRole, joinTTL string
	joinCommand := &cobra.Command{
		Use:   "join-command <id|slug>",
		Short: "Mint a join token (POST /v0/clusters/{cluster}/join-tokens)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
			return b.CreateJoinToken(ctx, args[0], service.JoinTokenRequest{
				Role: joinRole,
				TTL:  joinTTL,
			})
		}),
	}
	joinCommand.Flags().StringVar(&joinRole, "role", "mixed", "role for the new node: worker, ingress, server or mixed")
	joinCommand.Flags().StringVar(&joinTTL, "ttl", "15m", "how long the token is valid")

	var setDomain, setDNSProfile, setDNSRecords, setStorageProfile, setStopPolicy string
	var setRetention, setSnapshotName string
	var setDockerTimeout, setMaxSandboxCPU, setMaxSandboxMemoryMB, setMaxSandboxDiskGB string
	var setIdleStopMinutes, setDestroyIfIdleFor, setMaxAge, setFirecrackerVMSlots, setFirecrackerHandshakeTimeout string
	var setBlockPrivateEgress, setAdminTokenStdin bool
	set := &cobra.Command{
		Use:   "set <id|slug>",
		Short: "Change a cluster's DNS and storage settings (PATCH /v0/clusters/{cluster})",
		Long: "Set the cluster's domain and profiles, or turn the records Lewbox\n" +
			"keeps on or off. The next cluster check reconciles the records, and\n" +
			"`lewbox node configure` applies the profiles on each node.",
		Example: "  lewbox cluster set eu-west --domain eu.example.com --dns-profile cf-prod\n" +
			"  lewbox cluster set eu-west --dns-records off\n" +
			"  lewbox cluster set lab --storage-profile s3-main --stop-policy archive\n" +
			"  lewbox cluster set lab --archive-local-retention 1d --archive-snapshot-name name",
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := service.UpdateClusterRequest{}
			if cmd.Flags().Changed("domain") {
				req.Domain = &setDomain
			}
			if cmd.Flags().Changed("dns-profile") {
				req.DNSProfile = &setDNSProfile
			}
			if cmd.Flags().Changed("dns-records") {
				req.DNSRecords = &setDNSRecords
			}
			if cmd.Flags().Changed("storage-profile") {
				req.StorageProfile = &setStorageProfile
			}
			if cmd.Flags().Changed("stop-policy") {
				req.StopPolicy = &setStopPolicy
			}
			if cmd.Flags().Changed("archive-local-retention") {
				req.ArchiveLocalRetention = &setRetention
			}
			if cmd.Flags().Changed("archive-snapshot-name") {
				req.ArchiveSnapshotName = &setSnapshotName
			}
			if cmd.Flags().Changed("docker-timeout") {
				value, err := optionalFlag("docker-timeout", setDockerTimeout, func(s string) (string, error) { return s, nil })
				if err != nil {
					return err
				}
				req.DockerTimeout = value
			}
			if cmd.Flags().Changed("max-sandbox-cpu") {
				value, err := optionalFlag("max-sandbox-cpu", setMaxSandboxCPU, func(s string) (float64, error) {
					return strconv.ParseFloat(s, 64)
				})
				if err != nil {
					return err
				}
				req.MaxSandboxCPU = value
			}
			if cmd.Flags().Changed("max-sandbox-memory-mb") {
				value, err := optionalFlag("max-sandbox-memory-mb", setMaxSandboxMemoryMB, func(s string) (int64, error) {
					return strconv.ParseInt(s, 10, 64)
				})
				if err != nil {
					return err
				}
				req.MaxSandboxMemoryMB = value
			}
			if cmd.Flags().Changed("max-sandbox-disk-gb") {
				value, err := optionalFlag("max-sandbox-disk-gb", setMaxSandboxDiskGB, func(s string) (int64, error) {
					return strconv.ParseInt(s, 10, 64)
				})
				if err != nil {
					return err
				}
				req.MaxSandboxDiskGB = value
			}
			if cmd.Flags().Changed("idle-stop-minutes") {
				value, err := optionalFlag("idle-stop-minutes", setIdleStopMinutes, func(s string) (int64, error) {
					return strconv.ParseInt(s, 10, 64)
				})
				if err != nil {
					return err
				}
				req.IdleStopMinutes = value
			}
			if cmd.Flags().Changed("destroy-if-idle-for") {
				value, err := optionalFlag("destroy-if-idle-for", setDestroyIfIdleFor, func(s string) (string, error) { return s, nil })
				if err != nil {
					return err
				}
				req.DestroyIfIdleFor = value
			}
			if cmd.Flags().Changed("max-age") {
				value, err := optionalFlag("max-age", setMaxAge, func(s string) (string, error) { return s, nil })
				if err != nil {
					return err
				}
				req.MaxAge = value
			}
			if cmd.Flags().Changed("firecracker-vm-slots") {
				value, err := optionalFlag("firecracker-vm-slots", setFirecrackerVMSlots, func(s string) (int64, error) {
					return strconv.ParseInt(s, 10, 64)
				})
				if err != nil {
					return err
				}
				req.FirecrackerVMSlots = value
			}
			if cmd.Flags().Changed("firecracker-handshake-timeout") {
				value, err := optionalFlag("firecracker-handshake-timeout", setFirecrackerHandshakeTimeout, func(s string) (string, error) { return s, nil })
				if err != nil {
					return err
				}
				req.FirecrackerHandshakeTimeout = value
			}
			if cmd.Flags().Changed("block-private-egress") {
				req.BlockPrivateEgress = service.OptionalOf(setBlockPrivateEgress)
			}
			if setAdminTokenStdin {
				token, err := readSecret(cmd, true, "--admin-token-stdin")
				if err != nil {
					return err
				}
				req.AdminToken = &token
			}
			if req.Domain == nil && req.DNSProfile == nil && req.DNSRecords == nil &&
				req.StorageProfile == nil && req.StopPolicy == nil &&
				req.ArchiveLocalRetention == nil && req.ArchiveSnapshotName == nil &&
				!req.DockerTimeout.Set && !req.MaxSandboxCPU.Set && !req.MaxSandboxMemoryMB.Set &&
				!req.MaxSandboxDiskGB.Set && !req.IdleStopMinutes.Set && !req.DestroyIfIdleFor.Set &&
				!req.MaxAge.Set && !req.FirecrackerVMSlots.Set && !req.FirecrackerHandshakeTimeout.Set &&
				!req.BlockPrivateEgress.Set && req.AdminToken == nil {
				return usagef("nothing to change: pass --domain, --dns-profile, --dns-records, --storage-profile, --stop-policy, --archive-local-retention, --archive-snapshot-name, --admin-token-stdin or an advanced setting")
			}
			return a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
				return b.UpdateCluster(ctx, args[0], req)
			})(cmd, args)
		},
	}
	set.Flags().StringVar(&setDomain, "domain", "", "the cluster's domain, such as eu.example.com (empty clears it)")
	set.Flags().StringVar(&setDNSProfile, "dns-profile", "", "the DNS profile for TLS and records (none clears it)")
	set.Flags().StringVar(&setDNSRecords, "dns-records", "", "keep the domain's records: auto or off")
	set.Flags().StringVar(&setStorageProfile, "storage-profile", "", "the storage profile for snapshots (none clears it)")
	set.Flags().StringVar(&setStopPolicy, "stop-policy", "", "what happens to a stopped sandbox: keep or archive")
	set.Flags().StringVar(&setRetention, "archive-local-retention", "", "how long nodes keep local copies of archived sandboxes: instant, 1h, 1d, 7d or never")
	set.Flags().StringVar(&setSnapshotName, "archive-snapshot-name", "", "how archive snapshots are named: id (archive-<id>) or name (archive-<name>-<id>)")
	set.Flags().StringVar(&setDockerTimeout, "docker-timeout", "", "sandboxd's HTTP client timeout, from 1m to 2h (none restores 15m)")
	set.Flags().StringVar(&setMaxSandboxCPU, "max-sandbox-cpu", "", "the most CPUs one sandbox may have (none clears it)")
	set.Flags().StringVar(&setMaxSandboxMemoryMB, "max-sandbox-memory-mb", "", "the most memory one sandbox may have in MB (none clears it)")
	set.Flags().StringVar(&setMaxSandboxDiskGB, "max-sandbox-disk-gb", "", "the most disk one sandbox may have in GB (none clears it)")
	set.Flags().StringVar(&setIdleStopMinutes, "idle-stop-minutes", "", "stop a sandbox idle this many minutes (none or 0 turns it off)")
	set.Flags().StringVar(&setDestroyIfIdleFor, "destroy-if-idle-for", "", "delete a sandbox idle this long, at most 720h (none turns it off)")
	set.Flags().StringVar(&setMaxAge, "max-age", "", "delete a sandbox this old, at most 720h (none turns it off)")
	set.Flags().StringVar(&setFirecrackerVMSlots, "firecracker-vm-slots", "", "Firecracker TAP pool size, 256-1024 (raise only)")
	set.Flags().StringVar(&setFirecrackerHandshakeTimeout, "firecracker-handshake-timeout", "", "Firecracker guest agent wait, 1s-2m (none restores AerolVM's 5s)")
	set.Flags().BoolVar(&setBlockPrivateEgress, "block-private-egress", true, "keep sandboxes off private networks (=false to allow them)")
	set.Flags().BoolVar(&setAdminTokenStdin, "admin-token-stdin", false, "replace the cluster's admin token with one read from stdin (it must pass the registration checks)")

	nodeSettings := &cobra.Command{
		Use:   "node-settings <id|slug>",
		Short: "Show what a cluster's nodes must apply (GET /v0/clusters/{cluster}/node-settings)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
			return b.ClusterNodeSettings(ctx, args[0])
		}),
	}

	var healthDays int
	health := &cobra.Command{
		Use:   "health <id|slug>",
		Short: "Show uptime history (GET /v0/clusters/{cluster}/health)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
			return b.ClusterHealth(ctx, args[0], healthDays)
		}),
	}
	health.Flags().IntVar(&healthDays, "days", 30, "how many UTC days to show (1-90)")

	var metricsRange string
	metrics := &cobra.Command{
		Use:   "metrics <id|slug>",
		Short: "Show node metrics (GET /v0/clusters/{cluster}/metrics)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
			return b.ClusterMetrics(ctx, args[0], metricsRange)
		}),
	}
	metrics.Flags().StringVar(&metricsRange, "range", "24h", "24h, 7d or 30d")

	cluster.AddCommand(add, list, get, check, set, health, metrics, remove, joinCommand, nodeSettings, newClusterUpgradeCmd(a), newClusterRepairCmd(a))
	return cluster
}

// newOverviewCmd mirrors GET /v0/overview.
func newOverviewCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "overview",
		Short: "Show the fleet at a glance (GET /v0/overview)",
		Args:  usageArgs(cobra.NoArgs),
		RunE: a.call(func(ctx context.Context, b backend.Backend, _ []string) (any, error) {
			return b.Overview(ctx)
		}),
	}
}

// readSecret reads a secret from stdin when the matching flag is set. The
// flag exists so the secret never shows up in ps.
func readSecret(cmd *cobra.Command, fromStdin bool, flag string) (string, error) {
	if !fromStdin {
		return "", errors.New("pass " + flag + " and pipe the secret on stdin")
	}
	b, err := io.ReadAll(cmd.InOrStdin())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// newUserCmd mirrors /v0/users.
func newUserCmd(a *app) *cobra.Command {
	user := &cobra.Command{
		Use:     "user",
		Aliases: []string{"users"},
		Short:   "Manage accounts",
	}

	var createAdmin, createPasswordStdin bool
	create := &cobra.Command{
		Use:   "create <email>",
		Short: "Create an account (POST /v0/users)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			password, err := readNewPassword(cmd, createPasswordStdin, true)
			if err != nil {
				return err
			}
			return a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
				return b.CreateUser(ctx, service.CreateUserRequest{
					Email:         args[0],
					Password:      password,
					InstanceAdmin: createAdmin,
				})
			})(cmd, args)
		},
	}
	create.Flags().BoolVar(&createAdmin, "instance-admin", false, "make the account an instance admin")
	create.Flags().BoolVar(&createPasswordStdin, "password-stdin", false, "read the password from stdin")

	var userStatus, userRole string
	var userQuery service.ListQuery
	list := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List accounts (GET /v0/users)",
		Args:    usageArgs(cobra.NoArgs),
		RunE: a.call(func(ctx context.Context, b backend.Backend, _ []string) (any, error) {
			return b.ListUsers(ctx, service.ListUsersRequest{ListQuery: userQuery, Status: userStatus, Role: userRole})
		}),
	}
	list.Flags().StringVar(&userStatus, "status", "", "only active or disabled accounts, comma separated")
	list.Flags().StringVar(&userRole, "role", "", "only admin or user accounts, comma separated")
	addListFlags(list, &userQuery, "email, -created or status; prefix with - to reverse")

	get := &cobra.Command{
		Use:   "get <id|email>",
		Short: "Show an account (GET /v0/users/{user})",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
			return b.GetUser(ctx, args[0])
		}),
	}

	remove := &cobra.Command{
		Use:     "remove <id|email>",
		Aliases: []string{"rm", "delete"},
		Short:   "Remove an account (DELETE /v0/users/{user})",
		Args:    usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.confirm(fmt.Sprintf("Remove user %q?", args[0])); err != nil {
				return err
			}
			return a.callDelete("Removed", "user", func(ctx context.Context, b backend.Backend, args []string) error {
				return b.RemoveUser(ctx, args[0])
			})(cmd, args)
		},
	}

	disable := &cobra.Command{
		Use:   "disable <id|email>",
		Short: "Block sign-in and end sessions (POST /v0/users/{user}/suspension)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.confirm(fmt.Sprintf("Disable user %q?", args[0])); err != nil {
				return err
			}
			return a.call(func(ctx context.Context, b backend.Backend, args []string) (any, error) {
				return b.DisableUser(ctx, args[0])
			})(cmd, args)
		},
	}

	enable := &cobra.Command{
		Use:   "enable <id|email>",
		Short: "Allow sign-in again (DELETE /v0/users/{user}/suspension)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: a.callDelete("Enabled", "user", func(ctx context.Context, b backend.Backend, args []string) error {
			return b.EnableUser(ctx, args[0])
		}),
	}

	var setPasswordStdin bool
	var setPasswordCurrentFile string
	setPassword := &cobra.Command{
		Use:   "set-password <id|email>",
		Short: "Change a password (PATCH /v0/users/{user}/password)",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			password, err := readNewPassword(cmd, setPasswordStdin, false)
			if err != nil {
				return err
			}
			return a.callWithFreshProof(setPasswordCurrentFile, func(ctx context.Context, b backend.Backend, _ cliconfig.Selection, current string, args []string) (any, error) {
				return b.SetPassword(ctx, args[0], service.SetPasswordRequest{Password: password, CurrentPassword: current})
			})(cmd, args)
		},
	}
	setPassword.Flags().BoolVar(&setPasswordStdin, "password-stdin", false, "read the password from stdin")
	setPassword.Flags().StringVar(&setPasswordCurrentFile, "current-password-file", "", "read your current password from this file's first line (remote backend; asked on a terminal)")

	user.AddCommand(create, list, get, remove, disable, enable, setPassword)
	return user
}

// readNewPassword reads a password from stdin. With --password-stdin it reads
// one line; otherwise it prompts without echo, and only when stdin is a
// terminal, so scripts must be explicit.
func readNewPassword(cmd *cobra.Command, fromStdin, confirm bool) (string, error) {
	if fromStdin {
		b, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return "", err
		}
		s := strings.TrimSuffix(string(b), "\n")
		return strings.TrimSuffix(s, "\r"), nil
	}
	f, ok := cmd.InOrStdin().(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return "", errors.New("stdin is not a terminal: pass --password-stdin")
	}
	password, err := promptPassword(cmd, f, "Password: ")
	if err != nil {
		return "", err
	}
	if confirm {
		again, err := promptPassword(cmd, f, "Repeat password: ")
		if err != nil {
			return "", err
		}
		if password != again {
			return "", errors.New("passwords do not match")
		}
	}
	return password, nil
}

func promptPassword(cmd *cobra.Command, f *os.File, label string) (string, error) {
	fmt.Fprint(cmd.ErrOrStderr(), label)
	b, err := term.ReadPassword(int(f.Fd()))
	fmt.Fprintln(cmd.ErrOrStderr())
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the Lewbox version",
		Args:  usageArgs(cobra.NoArgs),
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), version)
		},
	}
}

// startSync mirrors sandboxes and meters usage in the background until ctx
// ends.
func startSync(ctx context.Context, svc *service.Service, every time.Duration, log *slog.Logger) {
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
				if err := svc.Sync(ctx); err != nil {
					log.Warn("sync failed", "err", err)
				}
			}
		}
	}()
}

// startClusterChecks checks every cluster in the background until ctx ends.
func startClusterChecks(ctx context.Context, svc *service.Service, every time.Duration, log *slog.Logger) {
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
				if err := svc.CheckAllClusters(ctx); err != nil {
					log.Warn("cluster check failed", "err", err)
				}
			}
		}
	}()
}

func serve(ctx context.Context, addr string, h http.Handler, log *slog.Logger) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		// A request can wait on AerolVM: a stop writes the VM's memory to
		// disk and an archive restore creates a sandbox from a snapshot, both
		// bounded by the service's lifecycle timeout (5m). Twice that leaves
		// the slowest legitimate request room before the connection is cut.
		ReadTimeout:    60 * time.Second,
		WriteTimeout:   10 * time.Minute,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 64 << 10,
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("dashboard listening", "addr", addr, "version", version)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// defaultDBPath is $XDG_DATA_HOME/lewbox/lewbox.db, falling back to
// ~/.local/share/lewbox/lewbox.db.
func defaultDBPath() string {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "lewbox.db"
		}
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "lewbox", "lewbox.db")
}

func envOr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// envDuration reads a duration from the environment, falling back to def
// when it is missing or invalid.
func envDuration(key string, def time.Duration) time.Duration {
	v := envOr(key, "")
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}
