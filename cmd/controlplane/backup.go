package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/internal/backup"
)

var (
	uriPassword = regexp.MustCompile(`://[^:/@\s]*:([^@\s]+)@`)
	keyPassword = regexp.MustCompile(`password\s*=\s*('[^']*'|\S+)`)
	sqlstate    = regexp.MustCompile(`^[0-9A-Z]{5}$`)
)

// hidden is what must not be printed: the password of the connection, and
// a password written inside another variable of the libpq environment (a
// connection URI where a database name belongs). The server, pgx and the
// PostgreSQL tools repeat such a value in what they report.
type hidden []string

func environmentSecrets() hidden {
	var h hidden
	for _, entry := range os.Environ() {
		name, value, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(name, "PG") {
			continue
		}
		if name == "PGPASSWORD" {
			h = append(h, value)
		}
		for _, m := range uriPassword.FindAllStringSubmatch(value, -1) {
			h = append(h, m[1])
			if plain, err := url.PathUnescape(m[1]); err == nil {
				h = append(h, plain)
			}
		}
		for _, m := range keyPassword.FindAllStringSubmatch(value, -1) {
			h = append(h, strings.Trim(m[1], "'"))
		}
	}
	return h
}

func (h hidden) text(s string) string {
	for _, secret := range h {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "[redacted]")
		}
	}
	return s
}

// whyNot says why no connection was made without repeating anything the
// environment holds: the error of pgx names the database and the user, and
// the server repeats the database name it was given.
func whyNot(err error) string {
	var server *pgconn.PgError
	var dns *net.DNSError
	var errno syscall.Errno
	switch {
	case errors.As(err, &server):
		switch server.Code {
		case "28P01":
			return "password authentication failed (SQLSTATE 28P01)"
		case "28000":
			return "the server does not accept this login: pg_hba.conf, or the role may not log in (SQLSTATE 28000)"
		case "3D000":
			return "the database of PGDATABASE does not exist (SQLSTATE 3D000)"
		case "42501":
			return "the login may not connect to the database of PGDATABASE (SQLSTATE 42501)"
		}
		if sqlstate.MatchString(server.Code) {
			return "the server refused the connection (SQLSTATE " + server.Code + ")"
		}
		return "the server refused the connection"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return "no answer in time"
	case errors.As(err, &dns):
		return "the host name of PGHOST is not known"
	case errors.As(err, &errno):
		return "no server answers at PGHOST and PGPORT (" + errno.Error() + ")"
	}
	return "no session was established (TLS, the authentication method, or a password that is missing): check PGSSLMODE and PGPASSFILE"
}

// createFailed says, as its last line, what a failed create left: what to
// remove and what not to. A directory that was there before may be an
// earlier set.
func createFailed(err error) error {
	var left *backup.Incomplete
	switch {
	case errors.As(err, &left) && left.Manifest:
		return fmt.Errorf("%w\nan incomplete set is left in %s: its manifest could not be removed, and no digest was printed for it, so it is no set: this command made that directory, remove it", err, left.Dir)
	case errors.As(err, &left):
		return fmt.Errorf("%w\nan incomplete set without a manifest is left in %s: this command made that directory, remove it", err, left.Dir)
	}
	return fmt.Errorf("%w\nnothing was written: this command made no directory and changed none", err)
}

func newBackupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Seal or verify an offline backup (see docs/runbooks/RECOVERY.md)",
		Long: "The database is the one the libpq environment names (PGHOST, PGPORT, PGDATABASE,\n" +
			"PGUSER and PGPASSFILE, or PGSERVICE): the same environment reaches pg_dump, so a\n" +
			"password is never an argument. One server is named, in one way: PGSERVICE together\n" +
			"with PGHOST, PGPORT, PGDATABASE or PGUSER is refused (the service would win), and\n" +
			"so is a list of hosts. --role is the audited role that reads every row\n" +
			"(SET ROLE): the login must be a member of it. The session only reads.\n" +
			"pg_dump and pg_restore 18 and git must be in PATH; what they report goes to stderr.",
	}
	var secrets hidden
	// What the tools say is the operator's: an archive they cannot read,
	// a login that failed. It is printed when the tool has ended, without
	// the passwords of the environment.
	tools := func(cmd *cobra.Command) backup.Run {
		return func(ctx context.Context, stdin io.Reader, stdout io.Writer, name string, args ...string) error {
			var said bytes.Buffer
			tool := exec.CommandContext(ctx, name, args...)
			tool.Stdin, tool.Stdout, tool.Stderr = stdin, stdout, &said
			err := tool.Run()
			fmt.Fprint(cmd.ErrOrStderr(), secrets.text(said.String()))
			return err
		}
	}
	connect := func(cmd *cobra.Command, role string) (*pgx.Conn, error) {
		if role == "" {
			return nil, errors.New("--role is required")
		}
		// What a service names wins over PGHOST, PGPORT, PGDATABASE and
		// PGUSER, in pgx and in libpq alike. A service kept from the backup
		// and the four set to the restored cluster: the source is asked.
		if os.Getenv("PGSERVICE") != "" {
			for _, name := range []string{"PGHOST", "PGPORT", "PGDATABASE", "PGUSER"} {
				if os.Getenv(name) != "" {
					return nil, errors.New("PGSERVICE is set together with " + name + ": the service would win, and the server that is asked is not the one " + name + " names. Unset PGSERVICE, or unset PGHOST, PGPORT, PGDATABASE and PGUSER")
				}
			}
		}
		cfg, err := pgx.ParseConfig("")
		if err != nil {
			return nil, errors.New("the libpq environment cannot be read: check PGHOST, PGPORT, PGDATABASE, PGUSER, PGSSLMODE, PGPASSFILE and PGSERVICE")
		}
		// With a list of hosts the one that answers is not known here:
		// the report would name the first, and pg_dump may reach another.
		for _, other := range cfg.Fallbacks {
			if other.Host != cfg.Host || other.Port != cfg.Port {
				return nil, errors.New("the libpq environment names more than one server (a list in PGHOST or PGPORT, or in the service): name the one to read")
			}
		}
		// From a password file or a service file.
		secrets = append(secrets, cfg.Password)
		conn, err := pgx.ConnectConfig(cmd.Context(), cfg)
		if err != nil {
			return nil, errors.New("connect to the database of the libpq environment: " + whyNot(err))
		}
		return conn, nil
	}
	// guarded runs a command and takes the passwords of the environment
	// out of what it reports.
	guarded := func(run func(cmd *cobra.Command, args []string) error) func(*cobra.Command, []string) error {
		return func(cmd *cobra.Command, args []string) error {
			secrets = environmentSecrets()
			err := run(cmd, args)
			if err != nil && secrets.text(err.Error()) != err.Error() {
				return errors.New(secrets.text(err.Error()))
			}
			return err
		}
	}
	var role, keyRef string
	create := &cobra.Command{
		Use:   "create NEW_DIRECTORY CONFIG_DIR",
		Short: "Dump the database and read its inventory under one snapshot, copy the repositories and public keys, print the SHA-256 of the manifest",
		Args:  cobra.ExactArgs(2),
		RunE: guarded(func(cmd *cobra.Command, args []string) error {
			digest, err := func() (string, error) {
				if keyRef == "" {
					return "", errors.New("--key-ref is required: where the private keys are kept (a note, never a key)")
				}
				conn, err := connect(cmd, role)
				if err != nil {
					return "", err
				}
				defer conn.Close(context.WithoutCancel(cmd.Context()))
				return backup.Create(cmd.Context(), args[0], args[1], keyRef, backup.Database(conn, role, tools(cmd)), tools(cmd))
			}()
			if err != nil {
				return createFailed(err)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), digest)
			return err
		}),
	}
	create.Flags().StringVar(&keyRef, "key-ref", "", "where the CA, signing, gateway and web keys are kept; recorded in the manifest")
	verify := &cobra.Command{
		Use:   "verify DIRECTORY TRUSTED_SHA256",
		Short: "Check a set against the digest kept apart; with --role, also that the database of the environment is the one sealed",
		Args:  cobra.ExactArgs(2),
		RunE: guarded(func(cmd *cobra.Command, args []string) error {
			var restored *backup.Inventory
			what := "the sealed files"
			// A script whose variable is empty asked for the database to
			// be compared: checking the files alone would answer "verified".
			if cmd.Flags().Changed("role") && role == "" {
				return errors.New("--role is empty: name the backup role, or leave the flag out to check the files alone")
			}
			if role != "" {
				conn, err := connect(cmd, role)
				if err != nil {
					return err
				}
				defer conn.Close(context.WithoutCancel(cmd.Context()))
				inv, err := backup.Database(conn, role, nil)(cmd.Context(), nil)
				if err != nil {
					return err
				}
				// Which database: the one that was meant, or the source
				// the environment still names.
				c := conn.Config()
				restored, what = &inv, fmt.Sprintf("the sealed files and the database %q at %s port %d", c.Database, c.Host, c.Port)
			}
			if err := backup.Verify(cmd.Context(), args[0], args[1], restored); err != nil {
				return err
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), secrets.text("verified "+what))
			return err
		}),
	}
	roles := &cobra.Command{
		Use:   "roles DIRECTORY TRUSTED_SHA256",
		Short: "Verify a set against the digest kept apart, then print the roles, memberships, role settings and server parameter grants a cluster needs before the dump is restored into it",
		Args:  cobra.ExactArgs(2),
		RunE: guarded(func(cmd *cobra.Command, args []string) error {
			lines, err := backup.Roles(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), strings.Join(lines, "\n"))
			return err
		}),
	}
	for _, sub := range []*cobra.Command{create, verify} {
		sub.Flags().StringVar(&role, "role", "", "the approved backup role of the database")
	}
	cmd.AddCommand(create, verify, roles)
	return cmd
}
