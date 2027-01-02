package configsync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// UnsupportedFileSystem is the code of a scope the Worker refuses because
// the file system of its directory does not exchange two names in one
// step, or rename without replacing (owner decision 29, item 4).
const UnsupportedFileSystem = "scope.unsupported_filesystem"

// MarkIsDirectory is the code of the owner's own scope while a directory
// stands in it at the name of the Worker's mark (markFile). The Worker
// moves no directory of the user's (owner decision 29, item 9; Codex
// R12-H2), and cannot mark the directory without that.
const MarkIsDirectory = "scope.mark_is_directory"

// NoBirthTime is the code of a scope the Worker refuses because the file
// system of its directory does not say when a file was made (ADR-037 W1;
// proposed, waits for the owner).
const NoBirthTime = "scope.no_birth_time"

// Unsupported says that a scope is refused: in such a scope the Worker
// applies, publishes and removes nothing, and leaves everything there as
// it is. It is the answer of the file system of the scope's directory,
// asked when it is needed (tree.probe) by the Worker, by the commands and
// for the status, or what stands at the name of the mark (markTaken);
// nothing of it is stored. Code says which condition refused it.
type Unsupported struct {
	Code    string
	ScopeID string
	// Kind is the kind of the scope: "user" or "tenant".
	Kind string
	// Dir is the directory of the scope, as the Worker was given it.
	Dir string
	// Journal and Staged say what an earlier run left there, which is
	// left untouched: an application that did not end, and a staging
	// directory. StagedUnseen says that whether there is one could not be
	// looked at.
	Journal      bool
	Staged       bool
	StagedUnseen bool
	// Ended says, of the journal, that its application ended and only the
	// journal is left: one of a Worker of before (loadJournal reads no
	// other), which names no directory.
	Ended bool
	// Unread says why the Worker takes the application up in no case, ""
	// where it may: its journal is one it does not read (errOlderBuild, one
	// of another version, one that is damaged).
	Unread string
}

// refusalIn is the refusal of the scope whose directory t holds (target,
// as the Worker was given it) for code, with what an earlier run left
// there: dir is the directory of the scope's records, "" where it has none.
func refusalIn(code, scopeID, kind, dir, target string, t tree) Unsupported {
	u := Unsupported{Code: code, ScopeID: scopeID, Kind: kind, Dir: target}
	u.Journal, u.Ended, u.Unread = journalIn(dir)
	// One that cannot be looked at is there too: a look asks what it may do
	// before it takes anything up (takesUp; Codex R15-H8).
	if _, err := t.lstat(tmpDir); !errors.Is(err, fs.ErrNotExist) {
		u.Staged, u.StagedUnseen = true, err != nil
	}
	return u
}

// journalIn says whether the journal of an application that did not end is
// left in the directory dir of a scope's records ("" for none), and why the
// Worker takes it up in no case, "" where it may; ended as Unsupported.Ended.
// One that cannot be read is there too. It is asked where nothing is done
// with the journal.
func journalIn(dir string) (left, ended bool, unread string) {
	if dir == "" {
		return false, false, ""
	}
	j, err := loadJournal(dir)
	if err != nil {
		return true, false, withWayOut(err)
	}
	return j != nil, j != nil && j.Version == 1, ""
}

// The causes the Worker's log names, in the field "cause", where a scope
// was not followed or an application could not be undone (ADR-024: each
// is a constant; no text of an error, no path). The class of the error
// (errorClass) says "internal" of all of them, which told nobody which
// (Codex round 10, R10-M2). docs/runbooks/RECOVERY.md says what a person
// does about each, and a test holds the two together.
const (
	// The file system of the scope's directory gave no answer when it
	// was asked whether the Worker can sync there.
	CauseUnasked = "filesystem.unasked"
	// Asking when a file or a directory of the scope was made failed
	// (errBirthUnasked), in that question or later in the look.
	CauseBirthUnasked = "filesystem.birth_time_unasked"
	// A journal is left that was written in another directory than the
	// one given for the scope.
	CauseOtherDirectory = "journal.other_directory"
	// The same, told by when it was made: the scope's directory was made
	// at another time than the journal names.
	CauseRootMadeAnew = "journal.directory_made_anew"
	// A directory above a path of the application is not shown to be the
	// one the Worker worked in: it was made at another time than the
	// journal names, or it is another.
	CausePathMadeAnew = "path.directory_made_anew"
	CausePathUnproven = "path.directory_unproven"
	// An application that main's build began did not end (errOlderBuild).
	CauseOlderBuild = "journal.older_build"
	// An application that did not end is left, and is not taken up now.
	CauseUnfinished = "application.unfinished"
	// The mark of the owner's own directory could not be read
	// (errMarkUnread).
	CauseMarkUnread = "mark.unreadable"
	// The copy written down of an edit made here cannot be read or is not
	// what was written, and the edit is not found elsewhere
	// (errCopyUnread).
	CauseCopyUnread = "kept.unreadable"
	// None of these.
	CauseOther = "other"
)

// wayOut is where the one way is written by which a person ends what waits
// for them in a scope: with the Worker stopped, the directory of the scope
// and what is stored of it are moved aside whole, the Worker gives the
// scope anew, and the person copies back what they want. Nothing of the
// journal has to be read or judged for it.
const wayOut = "docs/runbooks/RECOVERY.md 'scope를 옆으로 옮기고 새로 받는다'"

// withWayOut is what err says, with the way out after it where it does not
// name it: for a person, who has to end what waits if it stays so.
func withWayOut(err error) string {
	if s := err.Error(); strings.Contains(s, wayOut) {
		return s
	}
	return err.Error() + "; if it stays so: " + wayOut
}

// seeOf is what the log says beside cause of where to read on: the way
// out, where a person has to end what waits. (Which path waits is no
// matter of the log, ADR-024: 'config status' names it.)
func seeOf(cause string) string {
	switch cause {
	case CauseOlderBuild, CauseOtherDirectory, CauseRootMadeAnew, CausePathMadeAnew, CausePathUnproven, CauseCopyUnread:
		return "'config status', which names the path; " + wayOut
	}
	return "docs/runbooks/RECOVERY.md"
}

// causeOf is the cause the log names for err: one of the constants
// above.
func causeOf(err error) string {
	var notUndone *errNotUndone
	if errors.As(err, &notUndone) {
		err = notUndone.err
	}
	var no *notAllowed
	switch {
	case errors.Is(err, errMarkUnread):
		return CauseMarkUnread
	case errors.Is(err, errCopyUnread):
		return CauseCopyUnread
	case errors.Is(err, errBirthUnasked):
		return CauseBirthUnasked
	case errors.As(err, &no):
		return CauseUnasked
	case errors.Is(err, errRootReborn):
		return CauseRootMadeAnew
	case errors.Is(err, errOtherDirectory):
		return CauseOtherDirectory
	case errors.Is(err, errReborn):
		return CausePathMadeAnew
	case errors.Is(err, errUnproven):
		return CausePathUnproven
	case errors.Is(err, errOlderBuild):
		return CauseOlderBuild
	case errors.Is(err, errUnfinished):
		return CauseUnfinished
	}
	return CauseOther
}

// ErrUnasked says the file system of a scope's directory could not be
// asked whether the Worker can sync there: no answer is no permission,
// and nothing is done in the directory (Codex R9-H4).
var ErrUnasked = errors.New("configsync: the file system of the directory could not be asked whether it can be synced, so nothing is done there; try again, and see the Worker's log if it stays so")

// refusedRoot asks the file system of the directory of a scope, opened
// as root (target, as the Worker was given it), whether the Worker can
// sync there (tree.probe): the refusal where it cannot, or where the
// name of the mark is taken (markTaken), errMarkUnread where the mark
// could not be read, which is looked at first, ErrUnasked where the file
// system gave no answer. dir is the directory of the scope's records, "" for
// none. The caller holds the lock of the state directory: the question
// makes and removes a directory of its own there.
func refusedRoot(scopeID, kind, dir, target string, root *os.Root) error {
	t := tree{root: root}
	if taken, err := t.markTaken(kind); err != nil {
		return err
	} else if taken {
		return refusalIn(MarkIsDirectory, scopeID, kind, dir, target, t)
	}
	if kind == "user" {
		if _, err := t.mark(); err != nil {
			return err
		}
	}
	switch err := t.probe(); {
	case err == nil:
		return nil
	case refusalCode(err) != "":
		return refusalIn(refusalCode(err), scopeID, kind, dir, target, t)
	default:
		return fmt.Errorf("%w (%s: %w)", ErrUnasked, target, err)
	}
}

// refusalCode is the code of the refusal err, an answer of tree.probe, is:
// "" for an error that is no answer.
func refusalCode(err error) string {
	switch {
	case errors.Is(err, errNoSwap):
		return UnsupportedFileSystem
	case errors.Is(err, errNoBirth):
		return NoBirthTime
	}
	return ""
}

// noWorkspace: the Worker cannot have its staging directory at the place at, for
// err. The file system is not asked then, and nothing is done in the scope: what the
// Worker would do elsewhere in it is not its own to disturb (Codex R17-H5; owner
// decision 35).
type noWorkspace struct {
	at  string
	err error
}

func (n *noWorkspace) Error() string {
	return fmt.Sprintf("the Worker needs a directory of its own at %s to work in, and cannot make it or write into it: move away what stands there, or let the Worker's user write there (%v)", n.at, n.err)
}
func (n *noWorkspace) Unwrap() error { return n.err }

// notDirectory says, for a person, that something that is no directory stands
// at dir, where a scope's directory has to be: every look fails there
// (realDir), and the commands do nothing.
type notDirectory struct {
	dir  string
	mode fs.FileMode
}

func (n notDirectory) Error() string {
	what, todo := "a file", "move that file away"
	if n.mode&fs.ModeSymlink != 0 {
		what, todo = "a link", "remove the link (what it leads to stays)"
	}
	return fmt.Sprintf("%s is not synced: %s stands there, and the Worker syncs a directory only and follows no link, so it does nothing here: nothing is applied, published or removed. To sync it, %s and move the directory back to this place; the Worker goes on at its next look.", n.dir, what, todo)
}

// refusedDir is refusedRoot of the directory target, for the status. A
// directory that is not there is not asked and not refused, and where
// something else stands that is said (notDirectory: X18-1); but an
// application that did not end waits for it, and waiting says so beside
// either (Codex R12-M1 in round 15).
// One that cannot be looked at (a directory on the way that may not be
// passed, an error of the disk) was not asked: ErrUnasked, as the Worker
// does nothing there either (Codex round 10, R10-M2: it was taken for a
// directory that is not there, and the status said nothing). Where the
// file system answered that the Worker can sync there, waiting says
// whether an application that did not end waits there for a person
// (waitingIn).
func refusedDir(scopeID, kind, dir, target string) (waiting string, err error) {
	switch info, err := os.Lstat(target); {
	case errors.Is(err, fs.ErrNotExist):
		return waitingFor(dir, target, "is not there"), nil
	case err != nil:
		return "", fmt.Errorf("%w (%s: %w)", ErrUnasked, target, err)
	case !info.IsDir():
		return waitingFor(dir, target, "is no directory (a link or a file stands there)"), notDirectory{target, info.Mode()}
	}
	opened, err := openRoot(target)
	if err != nil {
		return "", fmt.Errorf("%w (%s: %w)", ErrUnasked, target, err)
	}
	defer opened.Close()
	if err := refusedRoot(scopeID, kind, dir, target, opened); err != nil || dir == "" {
		return "", err
	}
	return waitingIn(scopeID, kind, dir, target, opened)
}

// waitingFor says, for the status, that the journal left under dir waits for
// the directory target, which how says is missing; "" where none is left.
func waitingFor(dir, target, how string) string {
	switch left, ended, unread := journalIn(dir); {
	case unread != "":
		return unread
	case !left || ended:
		return ""
	}
	return fmt.Sprintf("configsync: an application that did not end is left, and the directory of the scope %s: %s. Nothing is done in this scope until that directory is back, or a person starts the scope anew: %s", how, target, wayOut)
}

// waitingIn says, for the status, whether the journal left under dir
// waits for a person in the directory root, and why: it is of another
// directory than this one (ownJournal says which evidence is against
// it), or a path of it waits for a directory above it (W4: removed,
// moved, replaced or made anew). "" where no
// journal is left, or the Worker takes it up by itself at its next look.
// So does the journal of an application main's build did not end
// (errOlderBuild), and one that cannot be read or judged, with what failed;
// one that waits for a copy (waitingCopy), and one the Worker cannot end as
// the directory is (hindered).
// Where that is asking when the directory was made, the file system gave no
// answer: ErrUnasked, as the Worker does nothing before it does (Codex
// R14-M2: the status said nothing). Nothing is done with the journal here.
func waitingIn(scopeID, kind, dir, target string, root *os.Root) (string, error) {
	t := tree{root: root}
	j, err := t.ownJournal(dir)
	switch {
	case errors.Is(err, errOtherDirectory):
		return fmt.Sprintf("%s (the directory given is %s)", err, rootName(root)), nil
	case errors.Is(err, errBirthUnasked):
		return "", fmt.Errorf("%w (%s: %w)", ErrUnasked, target, err)
	case err != nil:
		return withWayOut(err), nil
	case j == nil:
		return "", nil
	}
	var paths []string
	for p, st := range j.Steps {
		if st != nil && st.Unproven {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		if said := waitingCopy(dir, j); said != "" {
			return said, nil
		}
		l, err := loadLedger(dir, scopeID, kind)
		why := t.hindered(j, kind == "user" && err == nil && !j.ended(l))
		if why == "" {
			return leftover, nil
		}
		return "configsync: an application that did not end waits: " + why + ". Nothing is done in this scope until then; the Worker goes on at its next look", nil
	}
	sort.Strings(paths)
	return "configsync: an application that did not end waits at " + strings.Join(paths, ", ") + ": a directory above the path is not shown to be the one the Worker worked in (it was removed, moved, replaced or made anew). Nothing is done in this scope until that directory is back, or a person starts the scope anew: " + wayOut, nil
}

// leftover is what the status says of a journal of which nothing here says why it
// is left: it says something of every one.
const leftover = "configsync: the journal of an application is left: the Worker takes it up when it looks next, and does nothing else in this scope before. If this is still said after that, its log names what stops it (cause): docs/runbooks/RECOVERY.md"

// waitingCopy says, for the status, of the journal j left under dir which
// copy of an edit made here cannot be read or is not what was written
// (errCopyUnread): what the application waits for; "" for none. (Where the
// file itself is still there it is used at the next look, and this is said
// no more.)
func waitingCopy(dir string, j *journal) string {
	for _, c := range j.Changes {
		if _, _, err := keptContent(dir, c.Before); err != nil {
			return fmt.Sprintf("configsync: an application that did not end waits at %s: the Worker wrote down what was changed there and not yet published, in %s, and %s. Nothing is done in this scope, and nothing left of the application is removed, until that copy is right again; if it stays so: %s",
				c.Path, copyAt(dir, c.Before), strings.TrimPrefix(err.Error(), "configsync: "), wayOut)
		}
	}
	return ""
}

// Error is what a person is told: the directory, the reason, and what to
// do.
func (u Unsupported) Error() string {
	why := "the file system there cannot exchange two files in one step or rename a file without replacing another, or part of the directory is on another volume. Without that the Worker cannot keep a file that is saved at the moment it puts another in its place"
	todo := "put the Worker's sync directory (--sync-dir) on a local volume whose file system does both (for example APFS on macOS, ext4 on Linux) and start the Worker again."
	switch u.Code {
	case NoBirthTime:
		why = "the file system there does not say when a file was made (its birth time). Without that the Worker cannot tell its own files from files somebody made again while it was stopped"
		todo = "put the Worker's sync directory (--sync-dir) on a local volume whose file system says it (for example APFS on macOS, ext4 with inodes of 256 bytes on Linux) and start the Worker again."
	case MarkIsDirectory:
		why = "a directory stands there at the name " + markFile + ", which the Worker's mark of the directory needs. The Worker does not move a directory of yours"
		todo = "rename that directory; the Worker goes on at its next look."
		switch {
		case u.Unread != "":
			// No mark helps: the journal is not taken up under any.
			todo = "rename that directory. What is left of an application does not go on by that: " + strings.TrimPrefix(u.Unread, "configsync: ") + "."
		case u.Journal && !u.Ended:
			// Without its mark the journal is of another directory
			// (ownJournal): the renaming alone ends nothing.
			todo = "rename that directory and put the former mark back: the application that did not end goes on only under the mark it was begun under. If you do not have that mark: " + wayOut + "."
		}
	}
	msg := fmt.Sprintf("%s is not synced (%s): %s, so it does nothing in this directory: nothing is applied, published or removed, and everything in it is left as it is.", u.Dir, u.Code, why)
	var left []string
	switch {
	case u.Ended:
		left = append(left, "the journal of an application that ended")
	case u.Unread != "":
		left = append(left, "the journal of an application, which this Worker does not take up")
	case u.Journal:
		left = append(left, "an application that did not end")
	}
	switch {
	case u.StagedUnseen:
		left = append(left, "what may be in "+tmpDir+", which could not be looked at")
	case u.Staged:
		left = append(left, "files in "+tmpDir)
	}
	if len(left) > 0 {
		msg += " What an earlier run left there (" + strings.Join(left, ", ") + ") is left untouched as well."
	}
	return msg + " To sync it, " + todo
}

// ScopeStatus is what the record of one scope says, for a person to read.
type ScopeStatus struct {
	ScopeID string
	// Name is the directory of the scope under the directory
	// configuration is applied to: "personal" or "shared".
	Name string
	// Seq is the applied revision, zero for none.
	Seq   int64
	Files int
	// Drift is how many files differed in the directory at the last
	// look.
	Drift int
	// RefusedReason names the rule the newest revision was refused for,
	// "" when it was not.
	RefusedReason string

	// Conflicts are what waits for a person's decision in the scope, by
	// path, as of the Worker's last look: the files changed here and in
	// the scope (the owner's own scope only), and every path whose state
	// the Worker could not establish (ADR-037 A 2), in either scope.
	Conflicts []Conflict
	// Uncertain names the paths of Conflicts that are of the second kind,
	// by path. Such a path is no conflict of two changes: whatever it
	// holds (what the scope has for it included), nothing is published
	// from it and nothing is put there until 'config resolve' names its
	// scope and a side. Name says which scope each is of.
	Uncertain []UncertainPath

	// Of the owner's own scope, as of the Worker's last look.

	// Pending is how many changes of this PC wait to be published.
	Pending int
	// Unsynced are the files that are not sent, by path, with the rule
	// each breaks; "held" is a file that nobody asked to publish and was
	// not added: one that was here before the Worker kept a record, or that
	// another PC removed. What a reason says is read by RuleOf and MovedTo.
	Unsynced map[string]string
	// NotPut are the files of the scope that are not here for something that waits
	// by their name in another case, or by that of a directory above; of each, that name.
	NotPut map[string]string
	// ProposalRefused names the rule the changes as a whole were refused
	// for by the Control Plane, "" when they were not.
	ProposalRefused string

	// Unsupported, when not nil, says the Worker refuses the scope for
	// the file system of its directory, or for a directory at the name of
	// the mark (AskFileSystems): whatever else is said above is of before
	// that.
	Unsupported *Unsupported
	// Unasked says the file system of the scope's directory could not be
	// asked this time (an error of the disk, or something changed the
	// directory of the question while it was asked): the Worker and the
	// commands do nothing there until it answers.
	Unasked bool
	// NoDirectory says, where it is not empty, that a link or a file stands
	// in the place of the scope's directory, and what to do: the Worker and
	// the commands do nothing in the scope until the directory is back.
	NoDirectory string
	// UnaskedTime says, with Unasked, that what could not be asked is
	// when a file was made (errBirthUnasked).
	UnaskedTime bool
	// NoWorkspace says, with Unasked, where the Worker cannot have the directory
	// it works in, and what to do; "" for another reason.
	NoWorkspace string
	// MarkUnread says, where it is not empty, that the mark of the
	// directory could not be read, and what to do (errMarkUnread): the
	// Worker and the commands do nothing in the scope until it can be.
	MarkUnread string
	// Waiting says, where it is not empty, that an application that did
	// not end waits in this scope for a person, why, and where the way
	// out is written: the Worker does nothing in the scope until then.
	Waiting string

	// Kept is what is in the scope's directory and not at its path, for a
	// person to look at; Taken, what the Worker took away and did not
	// delete. Both are read from the directory (AskFileSystems).
	Kept  []KeptItem
	Taken Taken
}

// Held is why a file that nobody asked to publish is not sent (ADR-016
// decision 2, and what ADR-037 adds to it).
const Held = whyHeld

// Changing is why a file is not sent that changed while it was read: nobody has anything to put right.
const Changing = whyMoving

// A reason (ScopeStatus.Unsynced) says one thing or two: the rule that keeps back what is
// at the path now, and the held name where the file that was there before may be (whyMoved).
// The one is for the user, who can put the file right; by the other its removal waits, also
// after a start. So neither is written over the other. No rule has a colon in it (reasonText).
//
// It is a type of its own, which a rule (whyHeld and the others, each a string) does not compare with: whoever
// wants to know the rule asks RuleOf, and whether there is anything that keeps the file back is asked by "". What
// had compared the whole with a rule no longer saw it once the reason said both (round 27).
type reason string

// because is the reason that says both, each where there is one.
func because(rule, at string) reason {
	switch {
	case at == "":
		return reason(rule)
	case rule == "":
		return reason(whyMoved + at)
	}
	return reason(rule + " " + whyMoved + at)
}

// RuleOf is the rule that the reason why names, "" where it names none.
func RuleOf[T ~string](why T) string {
	rule, _, _ := strings.Cut(string(why), whyMoved)
	return strings.TrimSuffix(rule, " ")
}

// MovedTo is the held name of what looks like the file whose removal waits for
// that reason why (tree.wentTo), "" where why says nothing of that.
func MovedTo[T ~string](why T) string {
	_, at, _ := strings.Cut(string(why), whyMoved)
	return at
}

// ReadStatus reads the records under the Worker's state directory. It
// asks nothing of the Control Plane and looks at no file of the directory
// configuration is applied to.
func ReadStatus(stateDir string) ([]ScopeStatus, error) {
	// As the other commands have it.
	stateDir, err := absStateDir(stateDir)
	if errors.Is(err, errNoStateDir) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	valid, bad, err := records(filepath.Join(stateDir, ledgerDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err == nil {
		// A record that is not valid is not left out: what waits in its
		// scope would be missing from a status that looked whole.
		err = bad
	}
	if err != nil {
		return nil, err
	}
	var out []ScopeStatus
	for _, r := range valid {
		l := r.l
		st := ScopeStatus{ScopeID: l.ScopeID, Name: kindDirs[l.Kind], Seq: l.Seq, Files: len(l.Files), Drift: l.Drift}
		if l.Refused != nil {
			st.RefusedReason = l.Refused.Reason
		}
		st.Conflicts, st.Uncertain = l.shown()
		if l.Kind == "user" {
			st.Pending = l.Pending
			if len(l.Why) > 0 {
				st.Unsynced = make(map[string]string, len(l.Why))
			}
			for p, why := range l.Why {
				st.Unsynced[p] = string(why) // (RuleOf and MovedTo read it there too)
			}
			// A name that waits, and of which nothing here says so yet: no look has come by since, or it is below
			// a path that waits ('config add --all' lets go of nothing that is not shown).
			says := func(p, why string) {
				if _, conflicting := l.Conflicts[p]; st.Unsynced[p] != "" || conflicting || l.marks(p) {
					return
				}
				if st.Unsynced == nil {
					st.Unsynced = map[string]string{}
				}
				st.Unsynced[p] = why
			}
			for p := range l.Held {
				says(p, whyHeld)
			}
			for p := range l.Unplaced {
				if other := l.keptOut(p); other != "" {
					if st.NotPut == nil {
						st.NotPut = map[string]string{}
					}
					st.NotPut[p] = other
					says(p, whyUnsafe) // as the next look does
				}
			}
			if l.RefusedProposal != nil {
				st.ProposalRefused = l.RefusedProposal.Rule
			}
		}
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// AskFileSystems says, for the status a person reads, which scopes the
// Worker refuses because the file system of their directory does not
// exchange two files in one step or rename without replacing (owner
// decision 29, item 4), or because a directory stands at the name of its
// mark. Nothing of that is stored: the file system of
// each scope's directory is asked here as the Worker and the commands ask
// it (tree.probe), under the lock of the state directory, so that no look
// of a Worker runs meanwhile. scopes are what ReadStatus read; a refused
// scope that has no record yet is added. A directory that is not there is
// not made and not asked. What each directory holds that is not at its path is
// read in the same go (keptIn).
//
// An error says the question could not be asked (ErrBusy: a Worker held
// the lock all the while): scopes are returned as they were given.
func AskFileSystems(ctx context.Context, stateDir string, scopes []ScopeStatus) ([]ScopeStatus, error) {
	root, unlock, err := lockState(ctx, stateDir)
	if errors.Is(err, ErrNoOwnScope) {
		// No Worker has followed with this state directory.
		return scopes, nil
	}
	if err != nil {
		return scopes, err
	}
	defer unlock()
	var w where
	if found, err := readJSON(filepath.Join(root, whereFile), &w); err != nil {
		return scopes, err
	} else if !found && len(scopes) == 0 {
		return scopes, nil // followed nothing yet
	} else if !found {
		return scopes, fmt.Errorf("configsync: %s, which names the directory that configuration is applied to, is not there; run the Worker, which writes it again", filepath.Join(root, whereFile))
	} else if !filepath.IsAbs(w.SyncDir) {
		return scopes, fmt.Errorf("configsync: %s names no directory that configuration is applied to; run the Worker, which writes it again", filepath.Join(root, whereFile))
	}
	out := append([]ScopeStatus(nil), scopes...)
	for _, kind := range []string{"user", "tenant"} {
		name := kindDirs[kind]
		target := filepath.Join(w.SyncDir, name)
		at := -1
		for i := range out {
			if out[i].Name == name {
				at = i
			}
		}
		dir, scopeID := "", ""
		if at >= 0 {
			scopeID = out[at].ScopeID
			dir = filepath.Join(root, scopeID)
		}
		var u Unsupported
		var none notDirectory
		waiting, err := refusedDir(scopeID, kind, dir, target)
		refused := errors.As(err, &u)
		kept, taken, untold := keptOf(dir, target)
		if err == nil && (waiting == "" || waiting == leftover) {
			err = untold // else that is the answer already
		}
		if err == nil && waiting == "" && len(kept) == 0 && taken.Files == 0 && len(taken.Asked) == 0 {
			continue
		}
		if at < 0 {
			out = append(out, ScopeStatus{Name: name})
			at = len(out) - 1
		}
		out[at].Kept, out[at].Taken = kept, taken
		switch {
		case refused:
			out[at].Unsupported = &u
		case errors.As(err, &none):
			out[at].NoDirectory, out[at].Waiting = none.Error(), waiting
		case errors.Is(err, errMarkUnread):
			out[at].MarkUnread = err.Error()
		case err != nil:
			out[at].Unasked, out[at].UnaskedTime = true, errors.Is(err, errBirthUnasked)
			var no *noWorkspace
			if errors.As(err, &no) {
				out[at].NoWorkspace = no.Error()
			}
		default:
			out[at].Waiting = waiting
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
