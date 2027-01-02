package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"sort"
	"strings"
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
			"A path at which the Worker could not establish what stands there is listed by\n" +
			"'config status' as uncertain, with the directory it is in (personal or shared).\n" +
			"Nothing is published from it and nothing is written there until 'config\n" +
			"resolve' says which stays.\n\n" +
			"status, diff, resolve and add ask nothing of the Control Plane. They work with\n" +
			"what the Worker recorded at its last look.\n\n" +
			"history and rollback ask the Control Plane, with this Worker's certificate.\n" +
			"A rollback makes what an earlier revision held the next revision: nothing of the\n" +
			"history is removed, and every PC of the owner receives it like any other change.",
	}
	var mine, theirs, all bool
	var inPersonal, inShared bool
	resolve := &cobra.Command{
		Use:   "resolve (--mine | --theirs) [--personal | --shared] <path>",
		Short: "End a conflict, or what is uncertain at a path, by choosing a side",
		Long: "With --mine the file stays as it is on this PC and is published over what the\n" +
			"configuration has. With --theirs the file on this PC is REPLACED by what the\n" +
			"configuration has, or removed if it has none; what was written here is gone.\n" +
			"What was never published is in no earlier revision either: copy the file out of\n" +
			"<sync-dir> first if it may be wanted. The Worker never does --theirs by itself.\n" +
			"--theirs also takes back a change of this PC that conflicts with nothing.\n" +
			"With no file here, --mine REMOVES the file for the other PCs too.\n" +
			"While another file waits whose name differs in case only, --mine ends the\n" +
			"conflict and the file is held back with the other: the answer names the\n" +
			"command that publishes. It is published at once where the configuration has a\n" +
			"file of this very name in its place here.\n" +
			"With --mine a file that is another name (a hard link) of one that still waits is\n" +
			"made a file of its own. Its permission bits come with it; its access control\n" +
			"list, extended attributes, owner and group do not.\n\n" +
			"A conflict, or what is uncertain, is resolved only while the path holds what the\n" +
			"Worker found at its last look (what status shows): when it was saved, made or\n" +
			"removed since, or cannot be read, nothing is changed until the Worker has looked\n" +
			"again.\n\n" +
			"<path> is under <sync-dir>/personal, like claude/settings.json.\n\n" +
			"A path that 'config status' lists as uncertain (the Worker could not establish\n" +
			"what stands there, and neither publishes it nor writes there) is ended the same\n" +
			"way, in the scope status names for it: --personal for <sync-dir>/personal,\n" +
			"--shared for <sync-dir>/shared. The shared directory is only received: there\n" +
			"--mine leaves the file as it is here and publishes nothing, and only a path\n" +
			"that is uncertain can be resolved. A shared file that is not there is written\n" +
			"again, so --mine of a path that holds no file here is refused; --theirs writes\n" +
			"the configuration's file there. An uncertain\n" +
			"path is resolved only in the directory the Worker found it in: in another\n" +
			"(another --sync-dir, the directory made anew or remounted), even one holding\n" +
			"the same bytes, neither --mine nor --theirs changes anything, and the mark\n" +
			"stays, until the Worker has looked at it there.\n\n" +
			"Without --personal or --shared the path says which scope is meant: the one in\n" +
			"which it is in conflict or uncertain. A path that is so in both is not\n" +
			"resolved, and nothing is changed, until the scope is named; nor is one while a\n" +
			"record of either scope cannot be read; a path that is so in neither is one of\n" +
			"the personal directory. With a scope named, only that scope is read and worked\n" +
			"on: what fails there is the answer.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			if mine == theirs {
				return errors.New("choose one of --mine and --theirs")
			}
			scope := ""
			switch {
			case inPersonal && inShared:
				return errors.New("choose one of --personal and --shared")
			case inPersonal:
				scope = configsync.ScopePersonal
			case inShared:
				scope = configsync.ScopeShared
			}
			in, err := configsync.ResolveIn(cmd.Context(), *stateDir, scope, args[0], mine)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), resolved(in, args[0], mine))
			if in.Own {
				describeOwn(cmd.OutOrStdout(), args[0])
			}
			return nil
		},
	}
	resolve.Flags().BoolVar(&mine, "mine", false, "keep this PC's file (in the personal directory it is published)")
	resolve.Flags().BoolVar(&theirs, "theirs", false, "replace this PC's file with the configuration's")
	resolve.Flags().BoolVar(&inPersonal, "personal", false, "the path is under <sync-dir>/personal")
	resolve.Flags().BoolVar(&inShared, "shared", false, "the path is under <sync-dir>/shared (only a path that is uncertain there)")

	add := &cobra.Command{
		Use:   "add (<path>... | --all)",
		Short: "Publish files that are held back",
		Long: "The Worker holds back, and 'config status' shows, what nobody asked to publish:\n" +
			"files that were here before it followed the directory, and files of this PC that\n" +
			"another PC removed. This asks for it. A directory is held back when the Worker\n" +
			"could not list it: with it, everything that is in it goes.\n\n" +
			"A file that is another name (a hard link) of one that still waits is made a\n" +
			"file of its own by this, and the other waits on. Its permission bits come with\n" +
			"it; its access control list, extended attributes, owner and group do not. A\n" +
			"command that ends with an error has added nothing; with --all, it names the\n" +
			"files it left out. A path that is also in conflict or uncertain is not added:\n" +
			"'config resolve' says which side of it stays, and lets go of it too. Nor is a\n" +
			"path below one that is uncertain, which is to be resolved first; nor one that\n" +
			"may be in a directory that cannot be listed; nor another name of a file that\n" +
			"waits, before the Worker has looked at it. --all also leaves out a file that the\n" +
			"Worker has not shown yet, and a directory with something in it that it has not\n" +
			"shown yet: name the file, or the directory to add it with all that is in it.\n\n" +
			"Files whose names differ in case only wait together, and one alone is not\n" +
			"added: a revision holds one of them. Name both (the first by name is published,\n" +
			"'config status' shows the other with path.case_conflict), or move one of them\n" +
			"out of <sync-dir> first.\n\n" +
			"A file that is held back and gets a wholly different name is a new file, and\n" +
			"the Worker publishes it at its next look. To keep it to this PC, move it out\n" +
			"of <sync-dir>.",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireDir(); err != nil {
				return err
			}
			if all == (len(args) > 0) {
				return errors.New("name the files to add, or use --all")
			}
			// With --all some may be added and others not, which err says.
			added, err := configsync.Add(cmd.Context(), *stateDir, args, all)
			if len(added.Paths) > 0 {
				describeAdded(cmd.OutOrStdout(), added)
			} else if err == nil {
				fmt.Fprintln(cmd.OutOrStdout(), "No file is held back.")
			}
			return err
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
			describeHistory(cmd.OutOrStdout(), h, appliedHere(cmd.OutOrStdout(), *stateDir, shared))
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
				scopes = askFileSystems(cmd, *stateDir, scopes)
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

// appliedHere is the revision this PC follows, from what the Worker recorded:
// 0 for none, and where the record cannot be read, which is said.
func appliedHere(out io.Writer, stateDir string, shared bool) int64 {
	scopes, err := configsync.ReadStatus(stateDir)
	if err != nil {
		fmt.Fprintf(out, "Which revision this PC follows could not be read: %v\n", err)
		return 0
	}
	for _, sc := range scopes {
		if (sc.Name == "shared") == shared {
			return sc.Seq
		}
	}
	return 0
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
		scopes, err := configsync.ReadStatus(stateDir)
		if err != nil {
			fmt.Fprintf(out, "What waits on this PC, and is not undone by it, could not be read: %v\n", err)
			return nil
		}
		describeWaiting(out, scopes)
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

// describeAdded says what 'config add' asked for: of a directory (Add names it
// with a "/") that everything in it goes.
func describeAdded(out io.Writer, added configsync.Added) {
	for _, p := range added.Paths {
		if strings.HasSuffix(p, "/") {
			p += " (a directory: everything that is in it is published)"
		}
		fmt.Fprintf(out, "added %s\n", p)
	}
	describeOwn(out, added.Own...)
	fmt.Fprintf(out, "The Worker publishes each file %s.\n", whenPublished)
}

// describeOwn says of each of paths that the command made it a file of its own,
// and what did not come with it.
func describeOwn(out io.Writer, paths ...string) {
	for _, p := range paths {
		fmt.Fprintf(out, "%s was another name (a hard link) of a file that still waits. It is a file of its own now, with the same content and the same permission bits: what is written into it is in no other file any more. Its access control list, extended attributes, owner and group did not come with it.\n", p)
	}
}

// whenPublished says when a change of this PC goes out: not before the file
// has been still for a while, and only if nothing else holds it up, which
// 'config status' says.
const whenPublished = "when it can be read, has not been changed for some seconds, passes the rules for configuration, and nothing else holds it up; until then 'config status' says why not"

// saidOfHeld is what 'config status' says of a file the Worker holds, and
// what a message that sends a person there quotes.
const saidOfHeld = "held back; 'config add' publishes it"

// resolved says what 'config resolve' did at the path p, where in is the
// scope it was resolved in.
func resolved(in configsync.Resolved, p string, mine bool) string {
	switch {
	case in.Beside != "":
		return fmt.Sprintf("%s: what this PC has stays, and is held back, not published: %s.", p, in.Beside)
	case in.Scope == configsync.ScopeShared && mine:
		return fmt.Sprintf("shared/%s: this PC's file stays as it is. The shared configuration is only received: nothing is published.", p)
	case in.Scope == configsync.ScopeShared:
		return fmt.Sprintf("shared/%s: now as the shared configuration has it.", p)
	case mine:
		// A file the Worker holds is not published by --mine: its owner's
		// consent to publish it is 'config add' (ADR-016 decision 2).
		said := fmt.Sprintf("%s: what this PC has stays (with no file here, the removal of it). The Worker publishes it %s. One of which it says \"%s\" is published only after 'config add %s'.", p, whenPublished, saidOfHeld, p)
		if in.Changed {
			said += fmt.Sprintf(" The configuration changed this file since it was here, and what it has now goes from the other PCs with that. To have it here instead, run 'config resolve --theirs %s' before the Worker has published.", p)
		}
		return said
	}
	return fmt.Sprintf("%s: now as the configuration has it.", p)
}

// holds says what a path that is uncertain held at the Worker's last
// look, against what the revision followed has for it.
func holds(c configsync.Conflict, u configsync.UncertainPath) string {
	since := ""
	if c.Base != "" && c.Theirs != c.Base { // the user knows the file that was here, not this one
		since = ", and that is not the file that was here before: the configuration changed it"
	}
	switch {
	case u.NoFile:
		return unreadHere
	case c.Mine == "" && c.Theirs == "":
		return "no file here, and the configuration has none"
	case c.Mine == "":
		return "no file here, the configuration has one" + since
	case c.Theirs == "":
		return "a file here, the configuration has none"
	case c.Mine == c.Theirs:
		return "this PC holds what the configuration has"
	}
	return "this PC holds something else than the configuration has" + since
}

// askedBefore is what the status says of a path that a look asks about where the record does
// not say why (any more): another file is at the name, or it was another name of one that waits.
const askedBefore = "you are asked because the file that was here may be at another name, or be another name of a file, that waits or cannot be listed"

// unreadHere is what the status says of this PC's side of a conflict, or of what is
// uncertain, while the Worker cannot see it.
const unreadHere = "what stands here is no plain file or cannot be read"

// side says what one side of a conflict did with the file.
func side(sum, base string) string {
	switch {
	case sum == "" && base == "":
		return "has no such file"
	case sum == base:
		return "has not changed it"
	case sum == "":
		return "removed it"
	case base == "":
		return "added it"
	}
	return "changed it"
}

// describeChanges lists, for the owner's own scope, the conflicts and the
// files that are not sent; and, for every scope, the paths that are
// uncertain, each with the scope it is of: the same relative path may wait
// in the personal and in the shared directory, and 'config resolve' is
// told which.
func describeChanges(out io.Writer, scopes []configsync.ScopeStatus) {
	for _, sc := range scopes {
		uncertain := make(map[string]configsync.UncertainPath, len(sc.Uncertain))
		for _, u := range sc.Uncertain {
			uncertain[u.Path] = u
		}
		conflicts, said, gone := 0, map[string]bool{}, false
		over := false // a file of the user's is here, and --theirs would take it away
		notSent := map[string]string{}
		maps.Copy(notSent, sc.Unsynced)
		for _, c := range sc.Conflicts {
			u, waits := uncertain[c.Path]
			over = over || u.NoFile || c.Mine != "" && c.Mine != c.Theirs
			if waits {
				fmt.Fprintf(out, "  uncertain, in %s: %s (%s)\n", sc.Name, c.Path, holds(c, u))
				if u.Asked && notSent[c.Path] == "" {
					notSent[c.Path] = askedBefore
				}
				gone = gone || sc.Name == configsync.ScopePersonal && !u.NoFile && c.Mine == "" && c.Theirs != ""
				continue
			}
			conflicts++
			// The line as it was before uncertain paths were listed: a
			// conflict of two changes is of the owner's own scope only.
			here := "this PC " + side(c.Mine, c.Base)
			if sc.Unsynced[c.Path] != "" {
				here, over = unreadHere, true // what was read last is not what is here
			}
			if by := sc.NotPut[c.Path]; by != "" {
				here = fmt.Sprintf("nothing is put here while %s waits; what is here, if anything, is no plain file or cannot be read", by)
			}
			fmt.Fprintf(out, "  conflict: %s (%s, the configuration %s)\n", c.Path, here, side(c.Theirs, c.Base))
			said[c.Path] = true
		}
		paths := make([]string, 0, len(notSent))
		for p := range notSent {
			if !said[p] {
				paths = append(paths, p)
			}
		}
		sort.Strings(paths)
		for _, p := range paths {
			why := notSent[p]
			if why == configsync.Held {
				why = saidOfHeld
			} else if at := configsync.MovedTo(why); at != "" {
				// What is known, and no more: the user may have moved the file (ADR-037).
				rule := configsync.RuleOf(why)
				// (What the record said before the Worker was started, and what is asked about, no new name takes along.)
				why = fmt.Sprintf("the file that was at this name may now be at or in %s, which waits or cannot be listed: it is removed on the other PCs only when you say so", at)
				if _, waits := uncertain[p]; waits {
					why += ". What is put here now waits for that word too"
				} else if why += ", or together with its new name if it was renamed while the Worker was off"; rule == "" {
					why += ". If something is here now, it is sent as ever, where the rules take it"
				}
				switch rule { // first: it is what the user can put right
				case "":
				case configsync.Changing: // but for this one, which ends by itself
					why = fmt.Sprintf("%s: what is here now changed while it was read, and is read again at the next look. And %s", rule, why)
				default:
					why = fmt.Sprintf("%s: what is here now is not sent until that is put right. And %s", rule, why)
				}
			}
			if by := sc.NotPut[p]; by != "" {
				why += fmt.Sprintf("; the configuration's file is not put here while %s waits", by)
			}
			fmt.Fprintf(out, "  not sent: %s (%s)\n", p, why)
		}
		if conflicts > 0 {
			fmt.Fprintln(out, "  Settle a conflict with 'config diff <path>' and 'config resolve --mine|--theirs <path>'.")
		}
		if len(uncertain) > 0 {
			fmt.Fprintf(out, "  What is uncertain is neither published nor written over. Say which stays with 'config resolve --%s --mine|--theirs <path>'.\n", sc.Name)
			if gone {
				fmt.Fprintln(out, "  Of one that is not here, --mine removes it on the other PCs too, and --theirs writes here what the configuration has. If you moved it to a name that is held back, that name is published only by 'config add'.")
			}
		}
		if over {
			fmt.Fprintln(out, theirsReplaces)
		}
		describeKept(out, sc)
	}
}

// theirsReplaces is said wherever the status offers --theirs for a path that has a file of
// the user's: what it takes away may be in no revision (owner decision 42, 1).
const theirsReplaces = "  Where a file is here, --theirs REPLACES it by what the configuration has, or takes it away if that has none: what you wrote here is gone. Copy it out of the sync directory first if you may want it."

// keptShown is how many files are listed of one keeping, and of the rest.
const keptShown = 20

// describeKept lists what of the user's is in the scope's directory and not at
// its path, each with the path it was at and where it is, and says in one line
// what the Worker took away and did not delete. Of what was kept together, in a
// directory of its own, no more than keptShown are listed; that directory always is.
func describeKept(out io.Writer, sc configsync.ScopeStatus) {
	waits, copies, known, same, unread := 0, 0, false, false, false
	var in []string
	of := map[string][]configsync.KeptItem{}
	for _, k := range sc.Kept {
		known, same, unread = known || k.Known, same || k.Same && !k.Known && !k.Waits, unread || k.Unread
		if k.Waits {
			waits++
		} else if !k.Same {
			copies++
		}
		if of[k.In] == nil {
			in = append(in, k.In)
		}
		of[k.In] = append(of[k.In], k)
	}
	sort.Strings(in)
	for _, together := range in {
		for i, k := range of[together] {
			if i == keptShown {
				where := "in .aeos-kept of that directory"
				if together != "" {
					where = "below " + together
				}
				fmt.Fprintf(out, "  and %d more, %s\n", len(of[together])-i, where)
				break
			}
			what := "kept aside"
			switch {
			case k.Waits:
				what = "not put back yet"
			case k.Known:
				what = "no copy, but the name by which the Worker knows a file it took back"
			case k.Same:
				what = "kept aside, but no copy (the same file has another name, and what is written there is here too)"
			case k.Late:
				what = "written, it seems, after it was taken away"
			}
			dir := ""
			if k.Unread {
				dir = " (cannot be read)"
			} else if k.Dir {
				dir = " (a directory)"
			}
			fmt.Fprintf(out, "  %s, of %s: %s is at %s%s\n", what, sc.Name, k.Path, k.At, dir)
		}
	}
	if waits > 0 {
		fmt.Fprintln(out, "  An application did not end. When the Worker looks next it puts back what is not put back yet, or keeps it aside.")
	}
	if known {
		fmt.Fprintln(out, "  A file the Worker took back has another name too. Under a name in the directory it is not published by itself, nor is what is written into it: 'config add <path>' publishes it where it is held back, 'config resolve --mine <path>' where it is uncertain, and makes it a file of its own. Do not delete the Worker's name while such a path waits: without it the file is published once you rename it. If its other name is outside the directory, nothing waits here and the Worker's name may be deleted: the file is a new one then, if you move it in.")
	}
	if same {
		fmt.Fprintln(out, "  By the name of what is no copy the Worker knows that file, and does not publish it unasked under another name. Before you delete the name in .aeos-kept, publish the file's other name ('config add', 'config resolve --mine') or move it out of the directory: a name you give it after that is a new file's.")
	}
	if copies > 0 {
		fmt.Fprintln(out, "  What is kept aside is yours: the Worker neither puts it back nor deletes it. Below a directory of .aeos-kept that is named by a time, everything is at the path it had. Copy back what you want, then delete it there.")
	}
	if unread {
		fmt.Fprintln(out, "  While something kept aside cannot be read, no change is sent of a file that has a second name (a hard link): it may be the same file. Let the Worker's user read it, or delete it if you want nothing of it.")
	}
	for _, at := range sc.Taken.Asked {
		fmt.Fprintf(out, "  %s looks, by its name and the names in it, like what a question to the file system left that was stopped. Look at what is in its files, and delete it if you want nothing of that: the Worker goes by names here, and leaves it.\n", at)
	}
	if sc.Taken.Files > 0 {
		fmt.Fprintf(out, "  %d file(s) (%d bytes) that were removed or taken back are still in %s. The Worker does not delete them; delete them when you do not need them.\n", sc.Taken.Files, sc.Taken.Bytes, strings.Join(sc.Taken.Dirs, " and "))
	}
}
