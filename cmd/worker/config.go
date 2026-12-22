package main

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/spf13/cobra"

	"github.com/heracles-jo/ai-engineering-os/internal/worker"
	"github.com/heracles-jo/ai-engineering-os/internal/worker/configsync"
)

// newConfigCmd is what a person does with the configuration on this PC:
// see what waits and what conflicts, and decide. status, diff, resolve and
// add do not talk to the Control Plane: a running Worker publishes what
// follows at its next look. history and rollback do (ADR-017).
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
			"status, diff, resolve and add ask nothing of the Control Plane. They work with\n" +
			"what the Worker recorded at its last look.\n\n" +
			"history and rollback ask the Control Plane, with this Worker's certificate.\n" +
			"A rollback makes what an earlier revision held the next revision: nothing of the\n" +
			"history is removed, and every PC of the owner receives it like any other change.",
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

	var shared bool
	var transport string
	var limit int
	history := &cobra.Command{
		Use:   "history",
		Short: "List the newest revisions of the configuration, as the Control Plane has them",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			h, err := worker.Transport(transport).ReadConfigHistory(cmd.Context(), *stateDir, shared, limit)
			if err != nil {
				return err
			}
			// Where this PC stands, from what the Worker recorded.
			applied := int64(0)
			if scopes, err := configsync.ReadStatus(*stateDir); err == nil {
				for _, sc := range scopes {
					if (sc.Name == "shared") == shared {
						applied = sc.Seq
					}
				}
			}
			describeHistory(cmd.OutOrStdout(), h, applied)
			return nil
		},
	}
	history.Flags().BoolVar(&shared, "shared", false, "list the shared configuration of the organization instead of the owner's own")
	history.Flags().IntVar(&limit, "limit", 20, "how many revisions to list, 1 to 100")

	var to int64
	rollback := &cobra.Command{
		Use:   "rollback --to <revision>",
		Short: "Make what an earlier revision of the owner's own configuration held the newest revision",
		Long: "The Control Plane makes a new revision with the files of revision <revision>\n" +
			"and checks it by the rules of today. Nothing of the history is removed. The\n" +
			"owner's PCs receive the new revision at their next look: files that were added\n" +
			"since are removed there, files that were removed since come back.\n\n" +
			"A change that waits on a PC and was not published is not undone: it is joined\n" +
			"with the restored revision like any other, and published after it.\n" +
			"The shared configuration is rolled back by a person who is signed in, not here.\n" +
			"'config history' lists the revisions.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			if to < 1 {
				return errors.New("name the revision to restore with --to, by its number in 'config history'")
			}
			res, err := worker.Transport(transport).RollbackConfig(cmd.Context(), *stateDir, to)
			if err != nil {
				return err
			}
			return describeRollback(cmd.OutOrStdout(), *stateDir, to, res)
		},
	}
	rollback.Flags().Int64Var(&to, "to", 0, "the number of the revision to restore")
	transportFlag(history, &transport)
	transportFlag(rollback, &transport)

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
		history,
		rollback,
	)
	return cmd
}

// describeHistory lists revisions, newest first. applied is the revision
// this PC follows, 0 when it follows none or that is not known.
func describeHistory(out io.Writer, h worker.ConfigHistory, applied int64) {
	which := "the owner's own configuration"
	if h.Kind == "tenant" {
		which = "the shared configuration"
	}
	if len(h.Revisions) == 0 {
		fmt.Fprintf(out, "No revision of %s yet.\n", which)
		return
	}
	fmt.Fprintf(out, "Revisions of %s, newest first:\n", which)
	for _, r := range h.Revisions {
		line := fmt.Sprintf("  %4d  %s", r.Seq, r.CreatedAt.UTC().Format(time.RFC3339))
		if r.RestoresSeq != 0 {
			line += fmt.Sprintf("  restores revision %d", r.RestoresSeq)
		}
		if r.Seq == applied {
			line += "  (this PC follows it)"
		}
		fmt.Fprintln(out, line)
	}
	if h.More {
		fmt.Fprintln(out, "  Older revisions are not listed; --limit lists up to 100.")
	}
}

// describeRollback says what a rollback to revision to came to. A rollback
// that made nothing because the head moved, or because the rules of now
// refuse what the revision holds, is an error of the command.
func describeRollback(out io.Writer, stateDir string, to int64, res worker.ConfigRollbackResult) error {
	switch {
	case res.Revision != nil:
		fmt.Fprintf(out, "Revision %d now holds what revision %d held.\n", res.Revision.Seq, to)
		fmt.Fprintln(out, "This PC and the owner's other PCs receive it at their Workers' next look.")
		// What this PC has of its own is read from its record. A record
		// that cannot be read keeps nothing of the rollback from being
		// said: it was made.
		if scopes, err := configsync.ReadStatus(stateDir); err == nil {
			describeWaiting(out, scopes)
		}
		return nil
	case res.NothingToRestore:
		fmt.Fprintf(out, "Nothing to do: the configuration already holds what revision %d holds.\n", to)
		return nil
	case res.HeadMoved:
		return errors.New("the configuration got a new revision just now; nothing was changed. Look at 'config history' and run the command again")
	}
	for _, v := range res.Violations {
		if v.Path == "" {
			fmt.Fprintf(out, "  %s\n", v.Rule)
		} else {
			fmt.Fprintf(out, "  %s: %s\n", v.Path, v.Rule)
		}
	}
	return fmt.Errorf("revision %d cannot be restored: what it holds breaks the rules for configuration as they are now", to)
}

// describeWaiting says, after a rollback, what of this PC is not undone by
// it: changes that wait to be published and conflicts.
func describeWaiting(out io.Writer, scopes []configsync.ScopeStatus) {
	for _, sc := range scopes {
		if sc.Name != "personal" || (sc.Pending == 0 && len(sc.Conflicts) == 0) {
			continue
		}
		fmt.Fprintf(out, "On this PC %d change(s) wait to be published and %d file(s) are in conflict.\n", sc.Pending, len(sc.Conflicts))
		fmt.Fprintln(out, "They are not undone: they are joined with the restored revision. See 'config status'.")
	}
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
