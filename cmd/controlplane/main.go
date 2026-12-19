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
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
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
	// Address of the listener Workers dial (ADR-013).
	envGatewayAddr = "AEOS_GATEWAY_ADDR"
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
	root.AddCommand(newVersionCmd(), newServeCmd(), newMigrateCmd(), newSetupCodeCmd(), newCACmd(), newGatewayCmd())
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

func newGatewayCmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "gateway",
		Short: "Manage the certificate the Worker gateway makes for itself",
		Long: "Workers check the gateway's certificate before they send anything. Without a\n" +
			"certificate from an authority they already trust (serve --gateway-tls-cert), the\n" +
			"gateway makes its own: gateway.pem in the CA directory holds it and its private\n" +
			"key (mode 0600). A Worker trusts it by its fingerprint, which is shown with every\n" +
			"enrollment code. The private key is never printed.",
	}
	cmd.PersistentFlags().StringVar(&dir, "ca-dir", os.Getenv(envCADir), "CA directory (default $"+envCADir+")")
	requireDir := func() error {
		if dir == "" {
			return fmt.Errorf("--ca-dir or %s is required", envCADir)
		}
		return nil
	}
	describe := func(cmd *cobra.Command, id *gateway.Identity) {
		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "Gateway certificate fingerprint: %s\n", id.Pin())
		fmt.Fprintf(out, "Valid until %s.\n", id.NotAfter().Local().Format(time.RFC3339))
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Create the gateway certificate. Refuses if the directory already holds one",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			id, err := gateway.InitIdentity(dir, time.Now())
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Gateway certificate created in %s\n", dir)
			describe(cmd, id)
			return nil
		},
	}, &cobra.Command{
		Use:   "rotate",
		Short: "Replace the gateway certificate. Every Worker must be given the new fingerprint",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			id, err := gateway.RotateIdentity(dir, time.Now())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Gateway certificate replaced in %s\n", dir)
			describe(cmd, id)
			fmt.Fprintln(out, "Restart the server. Workers that trusted the old certificate will not connect")
			fmt.Fprintln(out, "until each is given the new fingerprint: aeos-worker trust-server --fingerprint ...")
			return nil
		},
	})
	return cmd
}

func formatDays(d time.Duration) string {
	return fmt.Sprintf("%d days", int(d.Hours()/24))
}

func newServeCmd() *cobra.Command {
	var o serveOptions
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the API (" + envAppDatabaseURL + " must be set)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return serve(cmd.Context(), o)
		},
	}
	addr, publicOrigin, caDir := &o.addr, &o.publicOrigin, &o.caDir
	cmd.Flags().StringVar(addr, "addr", "127.0.0.1:8080", "listen address")
	cmd.Flags().StringVar(publicOrigin, "public-origin", "",
		"origin browsers use to reach this server, e.g. https://aeos.example; required unless listening on loopback")
	cmd.Flags().StringVar(caDir, "ca-dir", os.Getenv(envCADir),
		"directory of the Worker CA (default $"+envCADir+"); without it Worker enrollment is off")
	cmd.Flags().StringVar(&o.gatewayAddr, "gateway-addr", os.Getenv(envGatewayAddr),
		"listen address of the Worker gateway, TLS only (default $"+envGatewayAddr+"); without it no Worker can connect")
	cmd.Flags().StringVar(&o.gatewayCert, "gateway-tls-cert", "",
		"certificate chain for the gateway from an authority Workers trust; without it the gateway uses the certificate of `gateway init`")
	cmd.Flags().StringVar(&o.gatewayKey, "gateway-tls-key", "", "private key of --gateway-tls-cert, in a file only its owner can read")
	return cmd
}

type serveOptions struct {
	addr, publicOrigin, caDir            string
	gatewayAddr, gatewayCert, gatewayKey string
}

// gatewayIdentity returns the certificate the gateway presents: the
// operator's if one is given, otherwise the one `gateway init` made.
func (o serveOptions) gatewayIdentity(now time.Time) (*gateway.Identity, error) {
	switch {
	case o.gatewayAddr == "":
		if o.gatewayCert != "" || o.gatewayKey != "" {
			return nil, errors.New("--gateway-tls-cert and --gateway-tls-key need --gateway-addr")
		}
		return nil, nil
	case o.caDir == "":
		return nil, fmt.Errorf("--gateway-addr needs the Worker CA: give --ca-dir or %s", envCADir)
	case (o.gatewayCert == "") != (o.gatewayKey == ""):
		return nil, errors.New("--gateway-tls-cert and --gateway-tls-key go together")
	case o.gatewayCert != "":
		return gateway.LoadOperatorIdentity(o.gatewayCert, o.gatewayKey, now)
	}
	return gateway.LoadIdentity(o.caDir, now)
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

func serve(ctx context.Context, o serveOptions) error {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	addr, publicOrigin, caDir := o.addr, o.publicOrigin, o.caDir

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
	var registry *enrollment.Service
	var ca *enrollment.Authority
	if caDir != "" {
		if ca, err = enrollment.LoadAuthority(caDir, time.Now()); err != nil {
			return err
		}
		if registry, err = enrollment.NewService(pool, ca, authz.RolePolicy{}); err != nil {
			return err
		}
		workers = registry
	}
	// The same holds for the gateway: one that is asked for and cannot
	// start stops the server.
	gatewayID, err := o.gatewayIdentity(time.Now())
	if err != nil {
		return err
	}
	gatewayPin := ""
	if gatewayID != nil {
		gatewayPin = gatewayID.Pin()
	}

	api := controlplane.NewRouter(controlplane.Options{
		Identity:     identities,
		Tenants:      tenant.NewService(pool, authz.RolePolicy{}),
		Workers:      workers,
		GatewayPin:   gatewayPin,
		Policy:       authz.RolePolicy{},
		Logger:       logger,
		CookieSecure: cookieSecure,
	})
	servers := []*http.Server{{
		Addr:              addr,
		Handler:           api,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}}
	errCh := make(chan error, 2)
	go func() { errCh <- servers[0].ListenAndServe() }()
	var gw *gateway.Server
	if gatewayID != nil {
		if gw, err = gateway.New(gateway.Options{Registry: registry, Logger: logger}); err != nil {
			return err
		}
		srv := gw.HTTPServer(o.gatewayAddr, gatewayID, ca.Pool(), api)
		servers = append(servers, srv)
		go func() { errCh <- srv.ListenAndServeTLS("", "") }()
	}
	logger.Info("control plane listening", "addr", addr, "version", version.Version, "cookieSecure", cookieSecure,
		"workerEnrollment", workers != nil, "gatewayAddr", o.gatewayAddr, "gatewayPinned", gatewayPin != "")

	var failed error
	select {
	case failed = <-errCh:
		// One listener could not start or stopped: the other stops too.
	case <-ctx.Done():
	}

	// A Worker's stream never becomes idle, so there is nothing to wait
	// for on the gateway: its connections are closed and Workers connect
	// again. An enrollment in flight there is cut off with them (its
	// Worker must enroll again). Requests of the browser API get time to
	// finish.
	for _, srv := range servers[1:] {
		_ = srv.Close()
	}
	if gw != nil {
		// Each stream that ends records that its Worker is disconnected.
		// The database stays open until they have: otherwise those Workers
		// would be shown as connected until their lease ran out.
		drainCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := gw.Drain(drainCtx)
		cancel()
		if err != nil {
			logger.Warn("worker sessions were left open", "error", err.Error())
		}
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := servers[0].Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if failed != nil && !errors.Is(failed, http.ErrServerClosed) {
		return failed
	}
	logger.Info("control plane stopped")
	return nil
}
