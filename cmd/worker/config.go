package main

import (
	"errors"
	"fmt"
	"io"
	"sort"

	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// newConfigCmd is what a person does with the configuration on this PC:
// see what waits and what conflicts, and decide. Nothing here talks to the
// Control Plane: a running Worker publishes what follows at its next look.
func newConfigCmd(stateDir *string, requireDir func() error) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "See and settle what was changed in the configuration on this PC",
		Long: "What is changed, added or removed under <sync-dir>/personal becomes the next\n" +
			"revision of the owner's own configuration, and reaches the owner's other PCs.\n" +
			"A file that was changed here and on another PC is joined line by line when the\n" +
			"changes do not touch; when they do, it is in conflict: the file stays as it is\n" +
			"here and is not published until one side is chosen with 'config resolve'.\n\n" +
			"Files that were in the directory before this Worker first followed it are held\n" +
			"back until they are added with 'config add'. <sync-dir>/shared is only received.\n\n" +
			"These commands ask nothing of the Control Plane. They work with what the Worker\n" +
			"recorded at its last look.",
	}
	var mine, theirs, all bool
	resolve := &cobra.Command{
		Use:   "resolve (--mine | --theirs) <path>",
		Short: "End a conflict by choosing a side",
		Long: "With --mine the file stays as it is on this PC and is published over what the\n" +
			"configuration has. With --theirs the file on this PC is REPLACED by what the\n" +
			"configuration has, or removed if it has none; what was written here is gone.\n" +
			"--theirs also takes back a change of this PC that conflicts with nothing.\n" +
			"<path> is under <sync-dir>/personal, like claude/settings.json.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			if mine == theirs {
				return errors.New("choose one of --mine and --theirs")
			}
			if err := configsync.Resolve(cmd.Context(), *stateDir, args[0], mine); err != nil {
				return err
			}
			if mine {
				fmt.Fprintf(cmd.OutOrStdout(), "%s: this PC's file stays and is published at the Worker's next look.\n", args[0])
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "%s: now as the configuration has it.\n", args[0])
			}
			return nil
		},
	}
	resolve.Flags().BoolVar(&mine, "mine", false, "keep this PC's file and publish it")
	resolve.Flags().BoolVar(&theirs, "theirs", false, "replace this PC's file with the configuration's")

	add := &cobra.Command{
		Use:   "add (<path>... | --all)",
		Short: "Publish files that were here before the Worker followed the directory",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			if all == (len(args) > 0) {
				return errors.New("name the files to add, or use --all")
			}
			added, err := configsync.Add(cmd.Context(), *stateDir, args, all)
			if err != nil {
				return err
			}
			if len(added) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No file is held back.")
				return nil
			}
			for _, p := range added {
				fmt.Fprintf(cmd.OutOrStdout(), "added %s\n", p)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "They are published at the Worker's next look, if they pass the rules for configuration.")
			return nil
		},
	}
	add.Flags().BoolVar(&all, "all", false, "add every file that is held back")

	cmd.AddCommand(
		&cobra.Command{
			Use:   "status",
			Short: "Show what waits to be published, what conflicts and what is not sent",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if err := requireDir(); err != nil {
					return err
				}
				scopes, err := configsync.ReadStatus(*stateDir)
				if err != nil {
					return err
				}
				describeConfig(cmd.OutOrStdout(), scopes)
				describeChanges(cmd.OutOrStdout(), scopes)
				return nil
			},
		},
		&cobra.Command{
			Use:   "diff <path>",
			Short: "Show how a file differs here from what the configuration has",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := requireDir(); err != nil {
					return err
				}
				out, err := configsync.Diff(cmd.Context(), *stateDir, args[0])
				if err != nil {
					return err
				}
				if out == "" {
					out = "No difference.\n"
				}
				fmt.Fprint(cmd.OutOrStdout(), out)
				return nil
			},
		},
		resolve,
		add,
	)
	return cmd
}

// side says what one side of a conflict did with the file.
func side(sum, base string) string {
	switch {
	case sum == "" && base == "":
		return "has no such file"
	case sum == "":
		return "removed it"
	case base == "":
		return "added it"
	}
	return "changed it"
}

// describeChanges lists, for the owner's own scope, the conflicts and the
// files that are not sent.
func describeChanges(out io.Writer, scopes []configsync.ScopeStatus) {
	for _, sc := range scopes {
		for _, c := range sc.Conflicts {
			fmt.Fprintf(out, "  conflict: %s (this PC %s, the configuration %s)\n", c.Path, side(c.Mine, c.Base), side(c.Theirs, c.Base))
		}
		paths := make([]string, 0, len(sc.Unsynced))
		for p := range sc.Unsynced {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		for _, p := range paths {
			why := sc.Unsynced[p]
			if why == configsync.Held {
				why = "was here before; 'config add' publishes it"
			}
			fmt.Fprintf(out, "  not sent: %s (%s)\n", p, why)
		}
		if len(sc.Conflicts) > 0 {
			fmt.Fprintln(out, "  Settle a conflict with 'config diff <path>' and 'config resolve --mine|--theirs <path>'.")
		}
	}
}
