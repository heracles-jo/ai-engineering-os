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
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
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

	// Directory of the CA that signs Worker certificates (ADR-011). A path,
	// not a secret: the key inside is protected by its file mode.
	envCADir = "AEOS_CA_DIR"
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
	root.AddCommand(newVersionCmd(), newServeCmd(), newMigrateCmd(), newSetupCodeCmd(), newCACmd())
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

func newCACmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "ca",
		Short: "Manage the internal CA that signs Worker certificates",
		Long: "The CA lives in one directory on this host: ca.pem holds the CA certificate and\n" +
			"its private key (mode 0600), trusted/ the certificates of earlier CAs. The\n" +
			"private key is never printed and never stored anywhere else.",
	}
	cmd.PersistentFlags().StringVar(&dir, "ca-dir", os.Getenv(envCADir), "CA directory (default $"+envCADir+")")
	requireDir := func() error {
		if dir == "" {
			return fmt.Errorf("--ca-dir or %s is required", envCADir)
		}
		return nil
	}
	describe := func(cmd *cobra.Command, ca *enrollment.Authority) {
		fingerprint := ca.Fingerprint()
		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "CA certificate SHA-256: %x\n", fingerprint)
		fmt.Fprintf(out, "Valid until %s.\n", ca.NotAfter().Local().Format(time.RFC3339))
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Create the CA. Refuses if the directory already holds one",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			ca, err := enrollment.InitAuthority(dir, time.Now())
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "CA created in %s\n", dir)
			describe(cmd, ca)
			fmt.Fprintln(cmd.OutOrStdout(), "Back up ca.pem somewhere safe. Without it every Worker must enroll again.")
			return nil
		},
	}, &cobra.Command{
		Use:   "rotate",
		Short: "Replace the CA. Stop the server first. Certificates of the old one stay valid until they expire",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			now := time.Now()
			ca, err := enrollment.RotateAuthority(dir, now)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "CA replaced in %s\n", dir)
			describe(cmd, ca)
			fmt.Fprintln(out, "Start the server again now. A server that was running during the rotation keeps")
			fmt.Fprintln(out, "signing with the old CA until it restarts.")
			fmt.Fprintf(out, "The previous CA certificate is kept in trusted/. Remove it %s after that restart\n",
				formatDays(enrollment.CertificateLifetime))
			fmt.Fprintf(out, "(after %s if the server was stopped), then restart once more.\n",
				now.Add(enrollment.CertificateLifetime).Local().Format(time.RFC3339))
			return nil
		},
	})
	return cmd
}

func formatDays(d time.Duration) string {
	return fmt.Sprintf("%d days", int(d.Hours()/24))
}

func newServeCmd() *cobra.Command {
	var addr, publicOrigin, caDir string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the API (" + envAppDatabaseURL + " must be set)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return serve(cmd.Context(), addr, publicOrigin, caDir)
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "listen address")
	cmd.Flags().StringVar(&publicOrigin, "public-origin", "",
		"origin browsers use to reach this server, e.g. https://aeos.example; required unless listening on loopback")
	cmd.Flags().StringVar(&caDir, "ca-dir", os.Getenv(envCADir),
		"directory of the Worker CA (default $"+envCADir+"); without it Worker enrollment is off")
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

func serve(ctx context.Context, addr, publicOrigin, caDir string) error {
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

	// Without a CA the enrollment paths are absent. A CA that cannot be
	// loaded stops the server: it would otherwise run with enrollment
	// silently off.
	var workers controlplane.WorkerService
	if caDir != "" {
		ca, err := enrollment.LoadAuthority(caDir, time.Now())
		if err != nil {
			return err
		}
		service, err := enrollment.NewService(pool, ca, authz.RolePolicy{})
		if err != nil {
			return err
		}
		workers = service
	}

	srv := &http.Server{
		Addr: addr,
		Handler: controlplane.NewRouter(controlplane.Options{
			Identity:     identities,
			Tenants:      tenant.NewService(pool, authz.RolePolicy{}),
			Workers:      workers,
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
	logger.Info("control plane listening", "addr", addr, "version", version.Version, "cookieSecure", cookieSecure,
		"workerEnrollment", workers != nil)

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
