// Command aeos-worker is the native AI Engineering OS worker daemon.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/version"
	"github.com/heracles-jo/ai-engineering-os/internal/worker"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

const (
	binary = "aeos-worker"

	// Where the enrollment is kept. A path, not a secret.
	envStateDir = "AEOS_WORKER_STATE_DIR"
	// envSyncDir names the directory configuration is applied to.
	envSyncDir = "AEOS_WORKER_SYNC_DIR"
	// The one-time enrollment code. It is read from here or from standard
	// input and never from a flag: a flag shows in the process list and
	// stays in the shell history.
	envEnrollmentCode = "AEOS_ENROLLMENT_CODE"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := newRootCmd().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func defaultStateDir() string {
	if dir := os.Getenv(envStateDir); dir != "" {
		return dir
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, binary)
}

func newRootCmd() *cobra.Command {
	var stateDir string
	root := &cobra.Command{
		Use:          binary,
		Short:        "AI Engineering OS native worker",
		SilenceUsage: true,
	}
	root.PersistentFlags().StringVar(&stateDir, "state-dir", defaultStateDir(),
		"directory that holds this Worker's enrollment (default $"+envStateDir+" or the user's configuration directory)")
	// Every command that uses the state directory calls this first: the
	// directory is decided here, once, by dirlock.Dir, and everything the
	// command does names its files from what it decided (ADR-031).
	requireDir := func() error {
		if stateDir == "" {
			return fmt.Errorf("--state-dir or %s is required", envStateDir)
		}
		stateDir = dirlock.Dir(stateDir)
		return nil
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
		newEnrollCmd(&stateDir, requireDir),
		newRunCmd(&stateDir, requireDir),
		&cobra.Command{
			Use:   "status",
			Short: "Show this Worker's enrollment",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if err := requireDir(); err != nil {
					return err
				}
				status, err := worker.ReadStatus(stateDir)
				if err != nil {
					return err
				}
				describe(cmd.OutOrStdout(), status, stateDir)
				scopes, err := configsync.ReadStatus(stateDir)
				if err != nil {
					return err
				}
				describeConfig(cmd.OutOrStdout(), askFileSystems(cmd, stateDir, scopes))
				return nil
			},
		},
		newTrustServerCmd(&stateDir, requireDir),
		newConfigCmd(&stateDir, requireDir),
	)
	return root
}

func newRunCmd(stateDir *string, requireDir func() error) *cobra.Command {
	var syncDir, transport string
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Connect to the Control Plane and stay connected",
		Long: "Holds a stream to the Control Plane and reports this Worker as alive. It\n" +
			"reconnects when the connection breaks, and stops when the Control Plane no\n" +
			"longer accepts this Worker's certificate. It runs no task: execution arrives in\n" +
			"a later phase.\n\n" +
			"With --sync-dir it also follows its owner's configuration: the newest revision\n" +
			"of the owner's own scope is applied to <dir>/personal and that of the\n" +
			"organization's shared scope to <dir>/shared. A file is replaced or removed only\n" +
			"while it holds what the revision before put there; a file that holds anything\n" +
			"else is never overwritten.\n\n" +
			"What is changed, added or removed under <dir>/personal is published as the next\n" +
			"revision of the owner's own scope: removing a file there removes it from the\n" +
			"configuration, on every PC of the owner. Files that were there before the Worker\n" +
			"first followed the directory are held back until 'config add' names them, and a\n" +
			"file changed both here and elsewhere is merged or kept as a conflict (see\n" +
			"'config --help'). <dir>/shared is only received: a change there is left alone,\n" +
			"counted as different and published nowhere. Use a directory of its own for\n" +
			"this. This needs git in PATH.\n\n" +
			"The Worker marks <dir>/personal with a file named .aeos-dir. In a directory\n" +
			"without its mark (another path, a volume that is not mounted, a directory made\n" +
			"anew) no file is taken for removed: the files of the configuration are written\n" +
			"there, a file that differs is kept as a conflict, and the rest is held back.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			if syncDir != "" {
				syncDir = dirlock.Dir(syncDir)
			}
			return worker.Run(cmd.Context(), worker.RunOptions{
				Transport: worker.Transport(transport),
				StateDir:  *stateDir,
				Version:   version.Version,
				Logger:    slog.New(slog.NewJSONHandler(cmd.ErrOrStderr(), nil)),
				SyncDir:   syncDir,
			})
		},
	}
	cmd.Flags().StringVar(&syncDir, "sync-dir", os.Getenv(envSyncDir),
		"directory to apply the owner's configuration to (env "+envSyncDir+"); empty: configuration is not followed")
	transportFlag(cmd, &transport)
	return cmd
}

func transportFlag(cmd *cobra.Command, value *string) {
	cmd.Flags().StringVar(value, "transport", "auto", "gateway transport: auto (gRPC first, WSS fallback), grpc or wss")
}

// askFileSystems adds to scopes which of them the Worker refuses for the
// file system of their directory. Where that could not be asked the status
// says why (notAsked) and goes on with what it read.
func askFileSystems(cmd *cobra.Command, stateDir string, scopes []configsync.ScopeStatus) []configsync.ScopeStatus {
	asked, err := configsync.AskFileSystems(cmd.Context(), stateDir, scopes)
	if err != nil {
		fmt.Fprint(cmd.OutOrStdout(), notAsked(err))
		return scopes
	}
	return asked
}

// notAsked says that the file systems were not asked, for err: a Worker held
// the lock of the state directory all the while, or what the Worker stored
// there could not be read.
func notAsked(err error) string {
	why := "the Worker is at work"
	if !errors.Is(err, configsync.ErrBusy) {
		why = "what the Worker stored could not be read: " + err.Error()
	}
	return "Configuration: whether the file system of the sync directory can be synced was not asked this time (" + why + "); run the command again\n"
}

func describeConfig(out io.Writer, scopes []configsync.ScopeStatus) {
	if len(scopes) == 0 {
		fmt.Fprintln(out, "Configuration: nothing applied yet (run with --sync-dir to follow it)")
		return
	}
	for _, sc := range scopes {
		line := fmt.Sprintf("Configuration, %s scope: ", sc.Name)
		if sc.Seq == 0 {
			line += "nothing applied"
		} else {
			line += fmt.Sprintf("revision %d (%d files)", sc.Seq, sc.Files)
		}
		// In the owner's own scope what was changed here is a change to
		// publish or a conflict, and is said as that below.
		if sc.Drift > 0 && sc.Name != "personal" {
			line += fmt.Sprintf(", %d changed here and left alone", sc.Drift)
		}
		if sc.Pending > 0 {
			line += fmt.Sprintf(", %d changes waiting to be published", sc.Pending)
		}
		if n := len(sc.Conflicts); n > 0 {
			line += fmt.Sprintf(", %d in conflict", n)
		}
		if n := len(sc.Unsynced); n > 0 {
			line += fmt.Sprintf(", %d not sent", n)
		}
		if n := len(sc.Kept); n > 0 {
			line += fmt.Sprintf(", %d kept aside ('config status' says where)", n)
		}
		if sc.ProposalRefused != "" {
			line += fmt.Sprintf("; the changes were refused (%s)", sc.ProposalRefused)
		}
		if sc.RefusedReason != "" {
			line += fmt.Sprintf("; the newest revision was refused (%s)", sc.RefusedReason)
		}
		fmt.Fprintln(out, line)
		if sc.Unsupported != nil {
			// The Worker does nothing in this scope: what the line above
			// says is of before it found that out.
			fmt.Fprintf(out, "Configuration, %s scope: NOT SYNCED. %s\n", sc.Name, sc.Unsupported.Error())
		}
		if sc.NoDirectory != "" {
			// As above: what the first line says is of before.
			fmt.Fprintf(out, "Configuration, %s scope: NOT SYNCED. %s\n", sc.Name, sc.NoDirectory)
		}
		if sc.MarkUnread != "" {
			fmt.Fprintf(out, "Configuration, %s scope: WAITS. %s\n", sc.Name, strings.TrimPrefix(sc.MarkUnread, "configsync: "))
		}
		if sc.Waiting != "" {
			// The Worker does nothing in this scope until a person ends
			// what waits: why, and where the way out is written.
			fmt.Fprintf(out, "Configuration, %s scope: RECOVERY WAITS. %s\n", sc.Name, strings.TrimPrefix(sc.Waiting, "configsync: "))
		}
		if sc.Unasked {
			// No answer is no permission: the Worker and the commands do
			// nothing in this scope until the file system answers.
			why := ""
			if sc.UnaskedTime {
				why = " What failed is asking when a file was made (its birth time); that is not a file system that has none."
			}
			if sc.NoWorkspace != "" {
				why = " " + strings.ToUpper(sc.NoWorkspace[:1]) + sc.NoWorkspace[1:] + "."
			}
			fmt.Fprintf(out, "Configuration, %s scope: the file system of its directory could not be asked whether it can be synced.%s Until it answers, the Worker and the commands do nothing there: nothing is applied, published or removed. Run the command again; if it stays so, see the Worker's log (the directory may not be writable, or the disk fails).\n", sc.Name, why)
		}
	}
}

func describe(out io.Writer, s worker.Status, stateDir string) {
	fmt.Fprintf(out, "Worker %s (%s), tenant %s\n", s.WorkerID, s.Name, s.TenantID)
	fmt.Fprintf(out, "Control Plane: %s, %s\n", s.Server, serverTrust(s.ServerPin))
	state := "valid until"
	if !time.Now().Before(s.CertNotAfter) {
		state = "EXPIRED"
	}
	fmt.Fprintf(out, "Certificate %s: %s %s\n", s.CertFingerprint, state, s.CertNotAfter.Local().Format(time.RFC3339))
	if s.KeyStorage == worker.StorageOS {
		fmt.Fprintln(out, "Private key: in the OS keychain")
	} else {
		fmt.Fprintf(out, "Private key: in a file only its owner can read, in %s (weak protection: anyone who can read this account's files can copy it)\n", stateDir)
	}
}

func serverTrust(pin string) string {
	if pin == "" {
		return "verified by name with this system's certificate roots"
	}
	return "trusted by fingerprint " + pin
}

func newEnrollCmd(stateDir *string, requireDir func() error) *cobra.Command {
	var o worker.EnrollOptions
	cmd := &cobra.Command{
		Use:   "enroll",
		Short: "Enroll this machine as a Worker with a one-time code",
		Long: "Makes a key pair on this machine and has the Control Plane sign a certificate\n" +
			"for it. The private key never leaves this machine.\n\n" +
			"The code is read from $" + envEnrollmentCode + " or from standard input, not from a\n" +
			"flag. Give --server-fingerprint when the Control Plane shows one with the code.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			if o.Server == "" {
				return errors.New("--server is required")
			}
			code, err := readCode(cmd)
			if err != nil {
				return err
			}
			o.StateDir, o.Code = *stateDir, code
			_, err = worker.Enroll(cmd.Context(), o)
			// Enrolled, with keys of the replaced enrollment left: said
			// after what was enrolled, and the command fails.
			var left *worker.KeysLeftError
			if errors.As(err, &left) {
				err = nil
			}
			if errors.Is(err, worker.ErrAlreadyEnrolled) {
				return fmt.Errorf("%w; --replace enrolls again as a new Worker (revoke the old one in the Control Plane)", err)
			}
			if err != nil {
				if o.ServerPin == "" && strings.Contains(err.Error(), "certificate") {
					fmt.Fprintln(cmd.ErrOrStderr(), "If the Control Plane shows a server fingerprint with the code, pass it with --server-fingerprint.")
				}
				return err
			}
			return enrolled(cmd.OutOrStdout(), *stateDir, left)
		},
	}
	cmd.Flags().StringVar(&o.Server, "server", "", "host:port of the Control Plane's Worker gateway")
	cmd.Flags().StringVar(&o.ServerPin, "server-fingerprint", "",
		"fingerprint of the gateway certificate, as shown with the code; without it the gateway is verified by name")
	cmd.Flags().StringVar(&o.KeyStorage, "key-storage", worker.StorageAuto,
		"where to keep the private key: os (the OS keychain), file (a file only its owner can read), or auto (os, else file)")
	cmd.Flags().BoolVar(&o.Replace, "replace", false, "enroll again as a new Worker where an enrollment exists")
	return cmd
}

// enrolled says what enroll did, and returns left, the keys of the
// replaced enrollment that could not be removed, when there are any: the
// command fails with them even when what was enrolled cannot be read back,
// for they are said nowhere else (the fourth review's B-L13).
func enrolled(out io.Writer, stateDir string, left *worker.KeysLeftError) error {
	status, err := worker.ReadStatus(stateDir)
	if err != nil {
		if left != nil {
			return errors.Join(err, left)
		}
		return err
	}
	fmt.Fprintf(out, "Enrolled. The enrollment is in %s\n", stateDir)
	describe(out, status, stateDir)
	fmt.Fprintln(out, "Connect with: "+binary+" run")
	if left != nil {
		return left
	}
	return nil
}

// readCode returns the enrollment code from the environment or from the
// first line of standard input.
func readCode(cmd *cobra.Command) (string, error) {
	if code := strings.TrimSpace(os.Getenv(envEnrollmentCode)); code != "" {
		return code, nil
	}
	in := cmd.InOrStdin()
	if f, ok := in.(*os.File); ok {
		if info, err := f.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprint(cmd.ErrOrStderr(), "Enrollment code: ")
		}
	}
	line, err := bufio.NewReader(io.LimitReader(in, 256)).ReadString('\n')
	if code := strings.TrimSpace(line); code != "" {
		return code, nil
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return "", errors.New("the enrollment code could not be read")
	}
	return "", fmt.Errorf("an enrollment code is required: set %s or type it on standard input", envEnrollmentCode)
}

func newTrustServerCmd(stateDir *string, requireDir func() error) *cobra.Command {
	var fingerprint string
	var systemRoots bool
	cmd := &cobra.Command{
		Use:   "trust-server",
		Short: "Change which gateway certificate this Worker trusts",
		Long: "Use it after the Control Plane's gateway certificate was replaced. Read the new\n" +
			"fingerprint from the Control Plane itself, not from a message someone sent.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			if (fingerprint == "") == !systemRoots {
				return errors.New("give either --fingerprint or --system-roots")
			}
			state, err := worker.TrustServer(*stateDir, fingerprint)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Control Plane %s is now %s\n", state.Server, serverTrust(state.ServerPin))
			return nil
		},
	}
	cmd.Flags().StringVar(&fingerprint, "fingerprint", "", "the new fingerprint of the gateway certificate")
	cmd.Flags().BoolVar(&systemRoots, "system-roots", false, "verify the gateway by name with this system's certificate roots instead")
	return cmd
}
