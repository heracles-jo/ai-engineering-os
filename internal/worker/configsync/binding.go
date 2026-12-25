package configsync

import (
	"errors"
	"fmt"
	"strings"
)

// An application that did not end is bound to the directory it was made
// in (ADR-037 J5/J7, Codex R6-H1 and R7-H1). Its journal says which: Root,
// the identity of that directory (tree.self, from the handle the Worker
// held), and Dir, the mark of the owner's own directory (tree.mark), which
// binds it where the system gives no identity (bind writes both, and
// nothing else does). ownJournal is the one place where a journal is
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
// is errOtherDirectory, and stays.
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
	if j.Root == "" && j.Dir != "" {
		if mark, err = t.mark(); err != nil {
			return nil, err
		}
	}
	if err := owns(j.Root, j.Dir, here, mark); err != nil {
		return nil, err
	}
	return j, nil
}

// owns says whether a journal of the directory root (its identity, "" for
// none) marked dir ("" for none) is of the directory here, marked mark:
// nil when it is. The root decides where the journal has one: the mark is
// not asked then, so a mark removed in place leaves the journal to be
// taken up. The mark decides where there is no root. A journal with
// neither (written before, or of the shared directory where the system
// gives no identity) is bound to nothing.
func owns(root, dir, here, mark string) error {
	switch {
	case root != "":
		if root == here {
			return nil
		}
		if remounted(root, here) {
			return fmt.Errorf("%w; %w", errOtherDirectory, errRemounted)
		}
		return errOtherDirectory
	case dir != "":
		if dir == mark {
			return nil
		}
		return errOtherDirectory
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
