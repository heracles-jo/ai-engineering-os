// Command aeos-worker is the native AI Engineering OS worker daemon.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/internal/version"
)

const binary = "aeos-worker"

// errDisabled is returned for capabilities that belong to a later phase.
var errDisabled = errors.New("worker runtime is disabled in P0: enrollment, mTLS and execution arrive in P1")

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:          binary,
		Short:        "AI Engineering OS native worker",
		SilenceUsage: true,
	}
	root.AddCommand(
		&cobra.Command{
			Use:   "version",
			Short: "Print build version",
			Args:  cobra.NoArgs,
			Run: func(cmd *cobra.Command, _ []string) {
				fmt.Fprintln(cmd.OutOrStdout(), version.String(binary))
			},
		},
		&cobra.Command{
			Use:   "run",
			Short: "Connect to the control plane and execute leases (disabled in P0)",
			Args:  cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				return errDisabled
			},
		},
	)
	return root
}
