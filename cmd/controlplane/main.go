// Command aeos-controlplane is the AI Engineering OS control plane.
package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/db/migrations"
	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/version"
	"github.com/heracles-jo/ai-engineering-os/internal/webui"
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
	// Directory of the configuration store: its repositories and the key
	// that signs revisions (ADR-014). A path, not a secret.
	envConfigDir = "AEOS_CONFIG_DIR"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if code := exitCode(newRootCmd().ExecuteContext(ctx)); code != 0 {
		os.Exit(code)
	}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:          binary,
		Short:        "AI Engineering OS control plane",
		SilenceUsage: true,
	}
	root.AddCommand(newBackupCmd(), newProbeCmd(), newAuditCmd(), newVersionCmd(), newServeCmd(), newMigrateCmd(), newSetupCodeCmd(), newCACmd(), newGatewayCmd(), newConfigCmd())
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
	// Every subcommand calls this first: the directory is decided here,
	// once, by dirlock.Dir, as by every other command that takes one.
	requireDir := func() error {
		if dir == "" {
			return fmt.Errorf("--ca-dir or %s is required", envCADir)
		}
		dir = dirlock.Dir(dir)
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
	// Every subcommand calls this first: the directory is decided here,
	// once, by dirlock.Dir, as by every other command that takes one.
	requireDir := func() error {
		if dir == "" {
			return fmt.Errorf("--ca-dir or %s is required", envCADir)
		}
		dir = dirlock.Dir(dir)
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
		Use:   "prepare",
		Short: "Prepare the certificate that replaces the gateway certificate. Connected Workers are told its fingerprint",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			id, err := gateway.PrepareIdentity(dir, time.Now)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Next gateway certificate prepared in %s\n", dir)
			describe(cmd, id)
			fmt.Fprintln(out, "Restart the server: it tells every Worker that pins the gateway to trust this certificate too.")
			fmt.Fprintln(out, "Once they have connected, run `gateway rotate` and restart the server again.")
			return nil
		},
	}, &cobra.Command{
		Use:   "rotate",
		Short: "Replace the gateway certificate with the prepared one, or with a new one that every Worker must be given",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			id, prepared, err := gateway.RotateIdentity(dir, time.Now)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Gateway certificate replaced in %s\n", dir)
			describe(cmd, id)
			if prepared {
				fmt.Fprintln(out, "This is the prepared certificate. Restart the server. Workers that were told its fingerprint")
				fmt.Fprintln(out, "connect as before; any other Worker must be given it: aeos-worker trust-server --fingerprint ...")
				return nil
			}
			fmt.Fprintln(out, "Restart the server. Workers that trusted the old certificate will not connect")
			fmt.Fprintln(out, "until each is given the new fingerprint: aeos-worker trust-server --fingerprint ...")
			return nil
		},
	})
	return cmd
}

func newConfigCmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage the configuration store and the key that signs its revisions",
		Long: "The configuration store keeps one Git repository per scope and signs every\n" +
			"revision it accepts. Its directory holds the repositories and, in keys/, the\n" +
			"Ed25519 signing key (signing.pem, mode 0600) and the public key of every key\n" +
			"that ever signed. The private key is never printed.",
	}
	cmd.PersistentFlags().StringVar(&dir, "config-dir", os.Getenv(envConfigDir), "configuration store directory (default $"+envConfigDir+")")
	requireDir := func() error {
		if dir == "" {
			return fmt.Errorf("--config-dir or %s is required", envConfigDir)
		}
		return nil
	}
	describe := func(cmd *cobra.Command, signer *configrepo.Signer) {
		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "Signing key id: %s\n", signer.KeyID())
		fmt.Fprintf(out, "Public key (Ed25519, base64): %s\n", base64.StdEncoding.EncodeToString(signer.PublicKey()))
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Create the signing key. Refuses if the directory already holds one",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			signer, err := configrepo.InitKeys(dir)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Signing key created in %s\n", dir)
			describe(cmd, signer)
			return nil
		},
	}, &cobra.Command{
		Use:   "rotate-key",
		Short: "Replace the signing key. Revisions signed with the old one stay verifiable",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			signer, err := configrepo.RotateKey(dir)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Signing key replaced in %s\n", dir)
			describe(cmd, signer)
			fmt.Fprintln(out, "Restart the server to sign with the new key. Give the new public key to")
			fmt.Fprintln(out, "whoever verifies revisions; the old one still verifies the old revisions.")
			return nil
		},
	}, &cobra.Command{
		Use:   "show-key",
		Short: "Show the id and the public key of the signing key",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			signer, err := configrepo.LoadSigner(dir)
			if err != nil {
				return err
			}
			describe(cmd, signer)
			return nil
		},
	})
	return cmd
}

// serveWith is what serve's command runs with the options it read. Tests
// put their own here, to see those options without a database; nothing
// else writes it.
var serveWith = serve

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
			// The CA directory is decided as every command decides one.
			if o.caDir != "" {
				o.caDir = dirlock.Dir(o.caDir)
			}
			return serveWith(cmd.Context(), o)
		},
	}
	addr, publicOrigin, caDir := &o.addr, &o.publicOrigin, &o.caDir
	cmd.Flags().StringVar(addr, "addr", "127.0.0.1:8080", "listen address")
	cmd.Flags().StringVar(&o.browserCert, "tls-cert", "", "HTTPS certificate chain for the console and API")
	cmd.Flags().StringVar(&o.browserKey, "tls-key", "", "private key of --tls-cert, readable by its owner only")
	cmd.Flags().StringVar(publicOrigin, "public-origin", "",
		"origin browsers use to reach this server, e.g. https://aeos.example; required unless listening on loopback")
	cmd.Flags().StringVar(caDir, "ca-dir", os.Getenv(envCADir),
		"directory of the Worker CA (default $"+envCADir+"); without it Worker enrollment is off")
	cmd.Flags().StringVar(&o.gatewayAddr, "gateway-addr", os.Getenv(envGatewayAddr),
		"listen address of the Worker gateway, TLS only (default $"+envGatewayAddr+"); without it no Worker can connect")
	cmd.Flags().BoolVar(&o.gatewayWSS, "gateway-wss", false, "allow authenticated WSS on the Worker gateway")
	cmd.Flags().StringVar(&o.gatewayCert, "gateway-tls-cert", "",
		"certificate chain for the gateway from an authority Workers trust; without it the gateway uses the certificate of `gateway init`")
	cmd.Flags().StringVar(&o.gatewayKey, "gateway-tls-key", "", "private key of --gateway-tls-cert, in a file only its owner can read")
	cmd.Flags().StringVar(&o.configDir, "config-dir", os.Getenv(envConfigDir),
		"directory of the configuration store (default $"+envConfigDir+"); without it the configuration API is off. Needs git "+configrepo.MinGitVersion.String()+" or newer and gitleaks")
	return cmd
}

type serveOptions struct {
	gatewayWSS                           bool
	browserCert, browserKey              string
	addr, publicOrigin, caDir            string
	gatewayAddr, gatewayCert, gatewayKey string
	configDir                            string
	// listening, when set, is told the address the browser listener is
	// bound to. Tests set it to find a listener on port 0.
	listening func(net.Addr)
}

// gatewayIdentity returns the certificate the gateway presents: the
// operator's if one is given, otherwise the one `gateway init` made. With
// it come what the gateway tells Workers of its certificates (ADR-031):
// its pin, and the pin of the certificate prepared in the CA directory to
// replace it, read with it as of one moment, under the lock prepare and
// rotate hold (the fourth review's B-M16). An operator's certificate has
// no pin, and no next.
func (o serveOptions) gatewayIdentity(clock func() time.Time) (id *gateway.Identity, pin, next string, err error) {
	switch {
	case o.gatewayAddr == "":
		if o.gatewayWSS {
			return nil, "", "", errors.New("--gateway-wss needs --gateway-addr")
		}
		if o.gatewayCert != "" || o.gatewayKey != "" {
			return nil, "", "", errors.New("--gateway-tls-cert and --gateway-tls-key need --gateway-addr")
		}
		return nil, "", "", nil
	case o.caDir == "":
		return nil, "", "", fmt.Errorf("--gateway-addr needs the Worker CA: give --ca-dir or %s", envCADir)
	case (o.gatewayCert == "") != (o.gatewayKey == ""):
		return nil, "", "", errors.New("--gateway-tls-cert and --gateway-tls-key go together")
	case o.gatewayCert != "":
		id, err := gateway.LoadOperatorIdentity(o.gatewayCert, o.gatewayKey, clock())
		return id, "", "", err
	}
	id, prepared, err := gateway.LoadIdentities(o.caDir, clock)
	if err != nil {
		return nil, "", "", err
	}
	pin = id.Pin()
	if prepared != nil && prepared.Pin() != pin {
		next = prepared.Pin()
	}
	return id, pin, next, nil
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
	browserTLS, err := o.browserTLS()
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
	gatewayID, gatewayPin, nextGatewayPin, err := o.gatewayIdentity(time.Now)
	if err != nil {
		return err
	}

	// And for the configuration store: it needs its signing key, a git
	// that is not too old (ADR-028), and a secret scan that is shown to
	// work, or the server does not start.
	var config controlplane.ConfigService
	var workerConfig gateway.Config
	if o.configDir == "" {
		// Nothing else here runs git, so a server without the store
		// starts whatever git the host has. It says so when the store
		// would not open with it; a host without git is said nothing.
		if err := configrepo.CheckGit(ctx); errors.Is(err, gitexec.ErrVersion) {
			// The refusal's text names the git's path and what it said:
			// the line says what follows from it, and the version the store
			// needs (ADR-024 decision 35). The operator runs git --version.
			logger.Warn("the configuration store is off, and would not start with the git of this host",
				"errorClass", telemetry.Class(err), "code", "config_store.git_unusable", "required", configrepo.MinGitVersion.String())
		}
	} else {
		signer, err := configrepo.LoadSigner(o.configDir)
		if err != nil {
			return err
		}
		store, err := configrepo.Open(ctx, o.configDir)
		if err != nil {
			return err
		}
		service, err := configrepo.NewService(pool, authz.RolePolicy{}, store, signer, logger)
		if err != nil {
			return err
		}
		config, workerConfig = service, service
		logger.Info("configuration store ready", "signingKey", signer.KeyID(), "policyVersion", configrepo.PolicyVersion)
	}

	// The stream of events: a store the handler reads in the caller's
	// scope, and a hub that one connection of its own keeps told of what
	// commits. The hub is closed before the server waits for its requests
	// to end: a stream ends only when it is told to.
	hub := events.NewHub()
	listenCtx, stopListening := context.WithCancel(ctx)
	defer stopListening()
	go func() { _ = hub.Listen(listenCtx, events.FromPool(pool), logger) }()

	// The console is part of this binary (D26). A binary built without it
	// serves the API all the same and says so here.
	console, err := webui.New(webui.Files())
	if err != nil {
		return err
	}
	if console.Built() {
		logger.Info("console ready", "files", len(console.Paths()))
	} else {
		logger.Warn("this binary holds no console: build it with make web-dist, then make build")
	}

	api := controlplane.NewRouter(controlplane.Options{
		UI:           console,
		Identity:     identities,
		Tenants:      tenant.NewService(pool, authz.RolePolicy{}),
		Workers:      workers,
		Config:       config,
		Events:       &events.Service{Store: events.NewStore(pool), Hub: hub},
		GatewayPin:   gatewayPin,
		Policy:       authz.RolePolicy{},
		Logger:       logger,
		CookieSecure: cookieSecure,
	})
	// Finish setup before starting either listener. A gateway setup
	// failure must not leave a browser request running against the pool.
	var worker *http.Server
	var gw *gateway.Server
	if gatewayID != nil {
		if gw, err = gateway.New(gateway.Options{Registry: registry, Config: workerConfig, Logger: logger, EnableWSS: o.gatewayWSS,
			GatewayPin: gatewayPin, NextGatewayPin: nextGatewayPin}); err != nil {
			return err
		}
		worker = gw.HTTPServer(o.gatewayAddr, gatewayID, ca.Pool(), api)
	}
	browser := browserServer(addr, api, browserTLS, logger)
	browser.RegisterOnShutdown(hub.Close)
	return runListeners(ctx, browser, worker, gw, logger, func(errCh chan<- error) {
		go func() { errCh <- serveBrowser(browser, net.Listen, o.listening) }()
		if worker != nil {
			go func() { errCh <- worker.ListenAndServeTLS("", "") }()
		}
		logger.Info("control plane listening", "addr", addr, "version", version.Version, "cookieSecure", cookieSecure,
			"workerEnrollment", workers != nil, "configuration", config != nil, "gatewayAddr", o.gatewayAddr, "gatewayPinned", gatewayPin != "", "gatewayNextPrepared", nextGatewayPin != "")
	})
}

// The two listeners stop at different times. Bind both before starting
// either, and always publish the reason before closing any connection.
func bindRequests(srv *http.Server) context.CancelCauseFunc {
	requests, cut := context.WithCancelCause(context.Background())
	srv.BaseContext = func(net.Listener) context.Context { return requests }
	return cut
}

func runListeners(ctx context.Context, browser, worker *http.Server, gw *gateway.Server, logger *slog.Logger, start func(chan<- error)) error {
	cutRequests := bindRequests(browser)
	var cutGateway context.CancelCauseFunc
	if worker != nil {
		cutGateway = bindRequests(worker)
		// Observe the deadline set by the gateway itself. Leave RPC and
		// upgraded connections with the original ResponseWriter.
		next := worker.Handler
		worker.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost && r.URL.Path == gateway.EnrollPath && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/grpc") {
				controlplane.TrackWriteLimit(w, r, next)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	errCh := make(chan error, 2)
	start(errCh)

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
	if worker != nil {
		cutGateway(http.ErrServerClosed)
		_ = worker.Close()
		gw.CloseWSS()
		// Each stream that ends records that its Worker is disconnected.
		// The database stays open until they have: otherwise those Workers
		// would be shown as connected until their lease ran out.
		drainCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := gw.Drain(drainCtx)
		cancel()
		if err != nil {
			logger.Warn("worker sessions were left open", "errorClass", telemetry.Class(err))
		}
	}
	if err := shutdownBrowser(browser, cutRequests); err != nil {
		return err
	}
	if failed != nil && !errors.Is(failed, http.ErrServerClosed) {
		return failed
	}
	logger.Info("control plane stopped")
	return nil
}

func shutdownBrowser(srv *http.Server, cutRequests context.CancelCauseFunc) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), controlplane.BrowserShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		// What did not end in time is cut off. A request that waits on
		// the database (a stream of events that is still being let in,
		// like any other) would keep its database connection, and the
		// pool, which is closed next, would wait for it without end.
		// Closing the connections is not enough for that: net/http only
		// notices a closed connection once it has read the request's
		// body, and a handler that waits has often not read it. So the
		// context of every request is cancelled as well.
		cutRequests(http.ErrServerClosed)
		_ = srv.Close()
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
