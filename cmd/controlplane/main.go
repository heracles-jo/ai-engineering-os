// Command aeos-controlplane is the AI Engineering OS control plane.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/db/migrations"
	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/version"
)

const (
	binary = "aeos-controlplane"

	// Database URLs come from the environment only, so that a password never
	// appears in a process listing. They are never printed.
	envAppDatabaseURL   = "AEOS_DATABASE_URL"       // application role (member of aeos_app)
	envOwnerDatabaseURL = "AEOS_OWNER_DATABASE_URL" // migration owner role
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := newRootCmd().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:          binary,
		Short:        "AI Engineering OS control plane",
		SilenceUsage: true,
	}
	root.AddCommand(newVersionCmd(), newServeCmd(), newMigrateCmd(), newSetupCodeCmd())
	return root
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print build version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), version.String(binary))
		},
	}
}

func newServeCmd() *cobra.Command {
	var addr, publicOrigin string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the API (" + envAppDatabaseURL + " must be set)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return serve(cmd.Context(), addr, publicOrigin)
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "listen address")
	cmd.Flags().StringVar(&publicOrigin, "public-origin", "",
		"origin browsers use to reach this server, e.g. https://aeos.example; required unless listening on loopback")
	return cmd
}

func newMigrateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Apply database migrations as the owner role (" + envOwnerDatabaseURL + " must be set)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url, err := requireEnv(envOwnerDatabaseURL)
			if err != nil {
				return err
			}
			db, err := sql.Open("pgx", url)
			if err != nil {
				return errors.New("open database: invalid " + envOwnerDatabaseURL)
			}
			defer db.Close()
			if err := migrations.Up(cmd.Context(), db); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "migrations applied")
			return nil
		},
	}
}

func newSetupCodeCmd() *cobra.Command {
	var reset string
	cmd := &cobra.Command{
		Use:   "setup-code",
		Short: "Issue a one-time setup code as the owner role (" + envOwnerDatabaseURL + " must be set)",
		Long: "Issues the code that creates the first identity, or with --reset the code that\n" +
			"replaces the passphrase of an existing one. The code is printed once, is valid\n" +
			"for a short time and can be used once.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url, err := requireEnv(envOwnerDatabaseURL)
			if err != nil {
				return err
			}
			conn, err := pgx.Connect(cmd.Context(), url)
			if err != nil {
				return errors.New("connect database: check " + envOwnerDatabaseURL + " and that the database is reachable")
			}
			defer conn.Close(context.Background())
			code, expiresAt, err := identity.IssueSetupCode(cmd.Context(), conn, reset)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Setup code: %s\n", code)
			fmt.Fprintf(out, "Valid until %s. It can be used once.\n", expiresAt.Local().Format(time.RFC3339))
			return nil
		},
	}
	cmd.Flags().StringVar(&reset, "reset", "", "login name whose passphrase the code resets")
	return cmd
}

func requireEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("%s is not set", name)
	}
	return value, nil
}

func serve(ctx context.Context, addr, publicOrigin string) error {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	cookieSecure, err := controlplane.CookiePolicy(addr, publicOrigin)
	if err != nil {
		return err
	}
	url, err := requireEnv(envAppDatabaseURL)
	if err != nil {
		return err
	}
	// The pool connects lazily: the server starts without a database and
	// reports it through /readyz.
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return errors.New("open database: invalid " + envAppDatabaseURL)
	}
	defer pool.Close()
	identities, err := identity.NewService(pool, identity.DefaultHashParams)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr: addr,
		Handler: controlplane.NewRouter(controlplane.Options{
			Identity:     identities,
			Tenants:      tenant.NewService(pool, authz.RolePolicy{}),
			Policy:       authz.RolePolicy{},
			Logger:       logger,
			CookieSecure: cookieSecure,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	logger.Info("control plane listening", "addr", addr, "version", version.Version, "cookieSecure", cookieSecure)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("control plane stopped")
	return nil
}
