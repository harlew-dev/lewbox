package main

import (
	"github.com/spf13/cobra"

	"github.com/harlew-dev/lewbox/internal/service"
)

// newClusterRepairCmd mints a fresh admin token on this node and gives it to
// the orchestrator, for a cluster whose stored token stopped working (its
// checks fail admin_token with a 401). It does what node add did when it
// registered the cluster: read the PAT, mint lewbox-<slug> over loopback
// (revoking the earlier one of that name), and store it with the same checks
// as registration. Customers' sandbox keys are left alone.
func newClusterRepairCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "repair [slug]",
		Short: "Give the orchestrator a fresh admin token for this node's cluster",
		Long: "Run on a node of the cluster when its admin_token check fails, for\n" +
			"example with a 401. It mints a new admin token over loopback with this\n" +
			"node's operator token, stores it in place of the old one, and checks\n" +
			"the cluster again. Sandbox keys keep working. For a cluster registered\n" +
			"by URL, mint a token yourself and use lewbox cluster set --admin-token-stdin.",
		Example: "  lewbox cluster repair\n  lewbox cluster repair lab",
		Args:    usageArgs(cobra.MaximumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.refuseRoot(); err != nil {
				return err
			}
			state, err := a.loadState()
			if err != nil {
				return err
			}
			if state.Cluster == "" {
				return preconditionError("this machine is in no cluster: run lewbox cluster repair on a node of the cluster, or use lewbox cluster set --admin-token-stdin")
			}
			slug := state.Cluster
			if len(args) == 1 && args[0] != slug {
				return preconditionError("this machine is in cluster %q, not %q: run lewbox cluster repair on a node of %q", slug, args[0], args[0])
			}
			ctx := cmd.Context()
			b, _, err := a.resolve(ctx)
			if err != nil {
				return err
			}
			a.say("Admin token for cluster %q", slug)
			token, err := a.mintAdminToken(ctx, a.host().runner, "lewbox-"+slug)
			if err != nil {
				return err
			}
			if _, err := b.UpdateCluster(ctx, slug, service.UpdateClusterRequest{AdminToken: &token}); err != nil {
				return err
			}
			a.say("  ✓ the orchestrator stored it and the cluster passed its checks")
			detail, err := b.CheckCluster(ctx, slug)
			if err != nil {
				return err
			}
			return a.write(detail)
		},
	}
}
