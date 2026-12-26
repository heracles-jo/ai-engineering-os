package configsync

import (
	"errors"
	"fmt"
	"strings"
)

// An application that did not end is bound to the directory it was made
// in (ADR-037 J5/J7, Codex R6-H1, R7-H1 and R9-H3). Its journal says
// which: Root, the identity of that directory (tree.self, from the handle
// the Worker held), and Dir, the mark of the owner's own directory
// (tree.mark). Each that the journal has must be the directory's now
// (bind writes both, and nothing else does): an identity can be given
// again to a directory made anew, and a mark can be copied into another. ownJournal is the one place where a journal is
// judged for action: takeUp and the stalled branch of
// a look ask it, and nothing is done with a journal it does not accept.
// The commands, which never act on a journal, refuse any (openLocked,
// desk.resolve); unfinished only names its revision in a report.
// TestR7JournalIsJudgedInOnePlace holds the package to that.

// errRemounted is why a journal of what looks like the same directory
// after a remount is not taken up either: the inode (file index) is the
// same and the device (volume) number is not. Its steps name objects by
// both, so it is not acted on; a person reconciles it.
var errRemounted = errors.New("it looks like the same directory after a remount (device number changed); see docs/runbooks/RECOVERY.md 'journal이 다른 directory의 것이다'")

// bind writes into the head j, before it is saved, what the journal is
// bound by: the identity of the directory t holds (Root), and, where the
// Worker marks the directory (marked: the owner's own, ledger.marked),
// the mark it wrote there (Dir). A directory the Worker does not mark has
// no mark of the Worker's: a file at the mark's name there is somebody
// else's, and is not read (Codex review 8, section 7).
func (t tree) bind(j *journal, marked bool) (err error) {
	if j.Root, err = t.self(); err != nil || !marked {
		return err
	}
	j.Dir, err = t.mark()
	return err
}

// marked says whether the Worker marks the directory of the scope l is
// the record of (tree.setMark): the owner's own, and no other.
func (l *ledger) marked() bool { return l.Kind == "user" }

// ownJournal is the journal left in dir when it is of the directory t
// holds now (owns), nil when none is left. A journal of another directory
// is errOtherDirectory, and stays; it is returned with that error, for its
// paths to be marked in the record (markLeft) and for nothing else.
func (t tree) ownJournal(dir string) (*journal, error) {
	j, err := loadJournal(dir)
	if err != nil || j == nil {
		return j, err
	}
	here, err := t.self()
	if err != nil {
		return nil, err
	}
	mark := ""
	if j.Dir != "" {
		if mark, err = t.mark(); err != nil {
			return nil, err
		}
	}
	if err := owns(j.Root, j.Dir, here, mark); err != nil {
		return j, err
	}
	if j.Root == "" {
		return j, nil
	}
	// The identity is the one the journal names. The evidence of time
	// (errReborn, errUndated in apply.go) says whether the directory is:
	// one made when the journal was there already is another, made anew.
	// Where the system gives no such time, the owner's own directory has
	// its mark, which a directory made anew has not; the shared one has
	// nothing, and a journal a run before left there is not acted on.
	born, err := t.selfBorn()
	if err != nil {
		return nil, err
	}
	switch {
	case born.known && !j.since.IsZero():
		if !born.at.Before(j.since) {
			return j, fmt.Errorf("%w; %w", errOtherDirectory, errRootReborn)
		}
	case j.Dir == "" && t.left(dir, j):
		return j, fmt.Errorf("%w; %w", errOtherDirectory, errRootUndated)
	}
	return j, nil
}

// errRootReborn and errRootUndated are errReborn and errUndated of the
// scope's directory itself, and say where its way out is written.
var (
	errRootReborn  = errors.New("the directory there was made after the application began: it is another directory under the same identity; see docs/runbooks/RECOVERY.md 'journal이 다른 directory의 것이다'")
	errRootUndated = errors.New("the file system does not say when the directory there was made (or says a time later than now), so it cannot be told from one made anew under the same identity after the Worker stopped: a person ends this; see docs/runbooks/RECOVERY.md 'journal이 다른 directory의 것이다'")
)

// errUnmarked is why a journal of the owner's own directory is not taken
// up in a directory that has the identity the journal names and not its
// mark: the mark is gone, or is another. A directory made anew can be
// given the identity of the one before it; it has no mark of that one.
// Where it is the journal's own directory after all (the mark was removed
// in place), writing the mark back is what ends this.
var errUnmarked = errors.New("the directory has not the mark the application was made under (" + markFile + " is gone or is another): if it is that very directory, write the journal's \"dir\" back into " + markFile + "; see docs/runbooks/RECOVERY.md 'journal이 다른 directory의 것이다'")

// owns says whether a journal of the directory root (its identity, "" for
// none) marked dir ("" for none) is of the directory here, marked mark:
// nil when it is. Each of the two the journal has must hold: the identity
// where it has one, and the mark where it has one (the owner's own
// directory). Either alone is not proof against the other's evidence: a
// directory made anew at the path can have the identity again and has no
// mark (Codex R9-H3); a directory copied with its mark has another
// identity (R6-H1). A journal with neither (written before, or of the
// shared directory where the system gives no identity) is bound to
// nothing.
func owns(root, dir, here, mark string) error {
	if root != "" && root != here {
		if remounted(root, here) {
			return fmt.Errorf("%w; %w", errOtherDirectory, errRemounted)
		}
		return errOtherDirectory
	}
	if dir != "" && dir != mark {
		if root == "" {
			return errOtherDirectory
		}
		return fmt.Errorf("%w; %w", errOtherDirectory, errUnmarked)
	}
	return nil
}

// remounted says whether two identities "<device>:<inode>" name the same
// inode on another device number.
func remounted(was, now string) bool {
	wasDev, wasIno, ok1 := strings.Cut(was, ":")
	nowDev, nowIno, ok2 := strings.Cut(now, ":")
	return ok1 && ok2 && wasIno != "" && wasIno == nowIno && wasDev != nowDev
}
