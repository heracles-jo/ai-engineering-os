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

// What the process ends with. A chain that does not verify has a status of
// its own, so that a script that runs `audit verify` tells "the records
// were changed" from "the check could not be done" (no connection, no such
// tenant, not the owner) without reading the message.
const (
	exitFailed    = 1
	exitIntegrity = 3
)

func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, audit.ErrIntegrity):
		return exitIntegrity
	}
	return exitFailed
}

func newAuditCmd() *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "audit [verify|export]",
		Short: "Check one tenant's audit chain using the migration owner. Export writes JSON lines of digests, then a checkpoint.",
		Long: "Check one tenant's audit chain using the migration owner (" + envOwnerDatabaseURL + ").\n" +
			"verify prints the checkpoint: the tenant, the number of records and the head digest.\n" +
			"export writes one JSON line of digests for each record, then the checkpoint. It writes nothing when the chain does not verify.\n" +
			"Exit status: 0 the chain verifies, 3 it does not (a record was changed, removed, added outside the chain or put in another order), 1 the check could not be done.",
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
