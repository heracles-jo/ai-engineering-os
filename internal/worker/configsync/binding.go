package configsync

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// An application that did not end is bound to the directory it was made
// in (ADR-037 J5/J7, Codex R6-H1, R7-H1 and R9-H3). Its journal says
// which: Root, the identity of that directory (tree.self, from the handle
// the Worker held), and Dir, the mark of the owner's own directory
// (tree.mark). Each that the journal has must be the directory's now
// (bind writes both, and nothing else does): an identity can be given
// again to a directory made anew, and a mark can be copied into another.
// ownJournal is the one place where a journal is judged for action: takeUp and the stalled branch of
// a look ask it, and nothing is done with a journal it does not accept.
// The commands, which never act on a journal, refuse any (openLocked,
// desk.resolve); unfinished only names its revision in a report.
// TestR7JournalIsJudgedInOnePlace holds the package to that.

// errRemounted is why a journal of what looks like the same directory
// after a remount is not taken up either, where nothing else says that it
// is: the inode (file index) is the same, the device (volume) number is
// not, and when the directory was made is not known on both sides, or is
// another time. A person reconciles it. (Where that time is known and the
// same, it is the directory: ownJournal.)
var errRemounted = errors.New("it looks like the same directory after a remount (device number changed); see docs/runbooks/RECOVERY.md 'journal이 다른 directory의 것이다'")

// bind writes into the head j, before it is saved, what the journal is
// bound by: the identity of the directory t holds (Root) and when it was
// made (RootBorn), and, where the
// Worker marks the directory (marked: the owner's own, ledger.marked),
// the mark it wrote there (Dir). A directory the Worker does not mark has
// no mark of the Worker's: a file at the mark's name there is somebody
// else's, and is not read (Codex review 8, section 7).
func (t tree) bind(j *journal, marked bool) (err error) {
	if j.Root, err = t.self(); err != nil {
		return err
	}
	if j.RootBorn, err = t.selfBorn(); err != nil || !marked {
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
	born, err := t.selfBorn()
	if err != nil {
		return nil, err
	}
	err = owns(j.Root, j.Dir, here, mark)
	if errors.Is(err, errRemounted) && born != "" && born == j.RootBorn {
		// The same inode, made at the same time to the nanosecond: the
		// same directory, on a volume that has another device number now.
		// Its mark must hold as ever.
		if err = owns(here, j.Dir, here, mark); err == nil {
			j.renumber(j.Root, here)
		}
	}
	if err != nil {
		return j, err
	}
	if j.Root == "" {
		return j, nil
	}
	// The identity is the one the journal names. When it was made says
	// whether the directory is (errReborn, errUndated in apply.go).
	// Where that is not known, the owner's own directory has its mark,
	// which a directory made anew has not; the shared one has nothing,
	// and a journal a run before left there is not acted on.
	switch {
	case remade(j.RootBorn, born):
		return j, fmt.Errorf("%w; %w", errOtherDirectory, errRootReborn)
	case (born == "" || j.RootBorn == "") && j.Dir == "" && t.left(dir, j):
		return j, fmt.Errorf("%w; %w", errOtherDirectory, errRootUndated)
	}
	return j, nil
}

// renumber has the identities the journal's records name read as those of
// the same directory under another device number: root is the identity the
// journal has of it, and here its identity now;
// every identity of the scope begins with the device number, and it is the
// only part that a remount changes. What is added to the log is written in
// the numbering of the head again (fileLog.as), so the journal is in one
// numbering whatever became of the volume, and the head is not written
// again. The two numbers change places, so that an identity of another
// volume that has the head's number now is not taken for one of the
// scope's.
func (j *journal) renumber(root, here string) {
	was, _, _ := strings.Cut(root, ":")
	now, _, _ := strings.Cut(here, ":")
	j.as = func(id string) string {
		switch dev, rest, ok := strings.Cut(id, ":"); {
		case ok && dev == was:
			return now + ":" + rest
		case ok && dev == now:
			return was + ":" + rest
		}
		return id
	}
	if j.Stage != "" {
		j.Stage = j.as(j.Stage)
	}
	for at, st := range j.Steps {
		j.Steps[at] = st.renumbered(j.as)
	}
	for k := range j.Dirs {
		j.Dirs[k].ID = j.as(j.Dirs[k].ID)
	}
}

// renumbered is r with every identity in it as as says. r is not changed.
func (r record) renumbered(as func(string) string) record {
	r.Stage = as(r.Stage)
	r.Step = r.Step.renumbered(as)
	if r.Way != nil {
		w := *r.Way
		w.ID = as(w.ID)
		r.Way = &w
	}
	return r
}

// renumbered is st with every identity in it as as says. st is not changed.
func (st *step) renumbered(as func(string) string) *step {
	if st == nil {
		return nil
	}
	c := *st
	for _, o := range []**object{&c.Staged, &c.Moving, &c.From, &c.Placed, &c.Out, &c.Save, &c.Over, &c.User} {
		if *o != nil {
			n := **o
			n.ID = as(n.ID)
			*o = &n
		}
	}
	for _, l := range []*[]object{&c.Own, &c.Kept} {
		*l = slices.Clone(*l)
		for k := range *l {
			(*l)[k].ID = as((*l)[k].ID)
		}
	}
	c.Ways = slices.Clone(c.Ways)
	for k := range c.Ways {
		c.Ways[k] = as(c.Ways[k])
	}
	return &c
}

// errRootReborn and errRootUndated are errReborn and errUndated of the
// scope's directory itself, and say where its way out is written.
var (
	errRootReborn  = errors.New("the directory there was made at another time than the one the application names: it is another directory under the same identity, or a program set that time; see docs/runbooks/RECOVERY.md 'journal이 다른 directory의 것이다'")
	errRootUndated = errors.New("nothing says when the directory there was made, or when the one the application names was, so it cannot be told from one made anew under the same identity after the Worker stopped: a person ends this; see docs/runbooks/RECOVERY.md 'journal이 다른 directory의 것이다'")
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
