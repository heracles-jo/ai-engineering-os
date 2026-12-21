package main

import (
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/internal/audit"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func newAuditCmd() *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:       "audit [verify|export]",
		Short:     "Check one tenant's audit chain using the migration owner. Export writes JSON lines of digests, then a checkpoint.",
		ValidArgs: []string{"verify", "export"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			var key pgtype.UUID
			if key.Scan(id) != nil || tenant.FormatID(key.Bytes) != id || id == "" {
				return errors.New("give a canonical --tenant UUID")
			}
			url, err := requireEnv(envOwnerDatabaseURL)
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			conn, err := pgx.Connect(ctx, url)
			if err != nil {
				return errors.New("cannot connect to the audit database")
			}
			defer conn.Close(ctx)
			out := cmd.OutOrStdout()
			if args[0] == "verify" {
				out = nil
			}
			cp, err := audit.Export(ctx, conn, key.Bytes, out)
			if errors.Is(err, audit.ErrIntegrity) {
				return audit.ErrIntegrity
			}
			if err != nil {
				return errors.New("audit unavailable: check owner, tenant, migration and output destination")
			}
			if out == nil {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(cp)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&id, "tenant", "", "canonical tenant UUID")
	return cmd
}
