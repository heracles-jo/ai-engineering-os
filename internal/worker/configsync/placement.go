package configsync

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// Placement (ADR-037 A). One way to put a file at a path, used by an
// application, by its undoing and by the recovery after a stop. Nothing is
// inferred from a name, from a digest known somewhere in the application,
// from a plan, or from an identity read while the object was not held:
//
//   - what is judged at a path is only that path's content before
//     (Before) and to be (After);
//   - the Worker knows an object as the one it read only while it holds it
//     open (a pin): an object that is not held can lose its last name, and
//     the file system can give its number to the next new object;
//   - every object the Worker makes, moves or finds is recorded with its
//     identity and its content (SHA-256) before it can be replaced, and a
//     move is recorded before it is made (the journal's log);
//   - after a stop, an object is the one recorded only when its identity
//     and its content are both the recorded ones, and what the Worker then
//     does with it loses nothing if it is another object with that content;
//   - the Worker deletes only an object recorded as its own, or recorded as
//     taken out of its path with the content the path held before, each
//     with that identity and content; everything else ends in place or in
//     the kept directory, under that path's name;
//   - what cannot be established is uncertain (owner decision 28): the path
//     is left as it is, marked, and nothing of it is published, put there
//     or taken from it until the user resolves it.

// object is a file (or anything else) by its name in the staging
// directory, its identity, when it was made (Born, bornText: "" where that
// is not known, or was not read), and the SHA-256 of what it held when it was
// read: absent where nothing is, unsafe where it is no plain file, or more
// than a file of a revision may be.
type object struct {
	Name string `json:"name,omitempty"`
	ID   string `json:"id,omitempty"`
	Sum  string `json:"sum,omitempty"`
	Born string `json:"born,omitempty"`
	// plain and unread are of the reading, not of the record. plain: it is
	// a regular file. unread: it is one the Worker may not read, so that
	// its Sum (unsafe) says nothing of what it holds (unopened; who).
	plain, unread bool
	// names is, of the reading too, how many names it has (hard links), 0
	// where the system does not say; perm, its permission bits.
	names uint64
	perm  fs.FileMode
}

// unopened is o, which is there, where opening it failed with err. What is
// no regular file is unsafe, as the Worker reads none. A regular file it may
// not read is unread: which object it is is known, and what it holds is not
// (who). Any other error may pass, says nothing of the object, and is
// returned: nothing is concluded from it (Codex R14-H1: each of the three
// was a file with other content, which is the user's).
func unopened(o object, err error) (object, error) {
	switch {
	case !o.plain:
	case errors.Is(err, errBirthUnasked), !errors.Is(err, fs.ErrPermission):
		return object{}, err
	default:
		o.unread = true
	}
	o.Sum = unsafe
	return o, nil
}

// The moves the journal records before they are made (step.Moving, Kind).
const (
	movePlace = "place" // the Worker's staged file into the path
	moveGive  = "give"  // a save of the path back into it
	moveBack  = "back"  // what stood at the path back into it (undo)
	moveTake  = "take"  // the path's file into the staging directory
	moveDraw  = "draw"  // the Worker's file out of the path again (withdraw)
)

// step is what the journal says of one path of an application. Each
// change of it is a record of the log (placer.rec), written before what it
// says can be undone by anybody else.
type step struct {
	// I is the change's place in the application.
	I int `json:"i"`
	// Staged is the file the Worker made for the path, while it is in the
	// staging directory.
	Staged *object `json:"staged,omitempty"`
	// Own are the files the Worker made in the staging directory for the
	// path (Staged, and copies an undoing made): each may be deleted.
	Own []object `json:"own,omitempty"`
	// Moving is a move about to be made, of the kind Kind: the object
	// moved, and From, what the path held, pinned, right before. To is
	// the name in the staging directory a take or a draw moves the path's
	// file to.
	Moving *object `json:"moving,omitempty"`
	Kind   string  `json:"kind,omitempty"`
	From   *object `json:"from,omitempty"`
	To     string  `json:"to,omitempty"`
	// Placed is the Worker's own file at the path, found there with its
	// content after it was moved there.
	Placed *object `json:"placed,omitempty"`
	// Out is the path's file as it was read before the Worker moved it,
	// now in the staging directory with that content (Before); Taken says
	// it was taken away (a removal).
	Out   *object `json:"out,omitempty"`
	Taken bool    `json:"taken,omitempty"`
	// Save is a save of the path that came out when the Worker moved
	// something there, and is to go back in place (give). Over is what
	// the Worker left at the path when it came out: the save goes back
	// only over that (an object with no identity: over nothing), and
	// anything else at the path is what the user did later. OverOwn says
	// Over is a file of the Worker's own, deleted when it comes out; else
	// it is an earlier save of the user's, and is kept.
	Save    *object `json:"save,omitempty"`
	Over    *object `json:"over,omitempty"`
	OverOwn bool    `json:"overOwn,omitempty"`
	// Doubt says the save that came out is not proven to be one made at
	// the path (owner decision 29, item 1): it is not the object the
	// Worker read at the path and held through the move, or it was found
	// after a stop, where the Worker held nothing. It goes back in place
	// as any save does, and the path is marked: what it holds is neither
	// published nor removed until the user resolves it. It is in the
	// journal before the save is moved (the record of that move is
	// durable), and it is never cleared (J3): a further stop finds it in
	// the journal, and the ending marks every path whose step says so
	// (uncertainties).
	Doubt bool `json:"doubt,omitempty"`
	// User is the user's save, back in place and found there, or what the
	// user left at the path after the Worker's move (a later save, or
	// nothing: a removal): an ordinary change of this PC.
	User *object `json:"user,omitempty"`
	// Kept are earlier saves of the path that a later one took the place
	// of, left in the staging directory: they go to the kept directory.
	Kept []object `json:"kept,omitempty"`
	// Back says the path holds again what it held before.
	Back bool `json:"back,omitempty"`
	// Uncertain says the Worker could not establish what the path holds
	// (owner decision 28; ADR-037 A 2): what it holds, Mine, stays, marked.
	Uncertain bool   `json:"uncertain,omitempty"`
	Mine      string `json:"mine,omitempty"`
	// N counts the names the Worker gave in the staging directory for the
	// path, after its staged file.
	N int `json:"n,omitempty"`
	// Ways are the identities of the directories on the way to the path,
	// the top first, as the Worker looked at them when it judged the
	// change (ownDirs).
	Ways []string `json:"ways,omitempty"`
	// WaysBorn say when each of them was made (bornText), "" for one the
	// file system does not say it of; none where it says it of none.
	WaysBorn []string `json:"waysBorn,omitempty"`
	// Unproven says a directory on the way to the path was not the one
	// the Worker knows when something of the application was at the path
	// (ADR-037 W4): nothing is concluded or moved there, the journal
	// stays and the path is marked, until a later run reads the path
	// through its proven way (seen).
	Unproven bool `json:"unproven,omitempty"`
}

// fresh is a name of the staging directory for the path of st that the
// Worker has not given before: kind-<i>-<n>.
func (st *step) fresh(kind string) string {
	st.N++
	return kind + "-" + strconv.Itoa(st.I) + "-" + strconv.Itoa(st.N)
}

// moved says that the move recorded is over, made or not.
func (st *step) moved() { st.Moving, st.Kind, st.From, st.To = nil, "", nil, "" }

// pathState is where a path stands in an application, as its step says:
// a closed set. The undoing goes by it (undoOne), and the table of judge
// is written in it (judge_test.go).
type pathState int

const (
	// stateNone: nothing of the application was done at the path.
	stateNone pathState = iota
	// stateMoving: a move is recorded and not judged (judge).
	stateMoving
	// stateWaits: the path waits for the user (uncertain, marked).
	stateWaits
	// stateSave: a save that came out is to go back.
	stateSave
	// stateUsers: the path holds what the user put there.
	stateUsers
	// stateBack: the path is as it was before the application.
	stateBack
	// stateTaken: the path's file was taken out (a removal made).
	stateTaken
	// statePlaced: the Worker's file is at the path.
	statePlaced
)

// state is the path's state. The order is the order of precedence: a
// path that waits waits whatever else its step says, and a save that is
// to go back goes back before anything else is done there.
func (st *step) state() pathState {
	switch {
	case st.Moving != nil:
		return stateMoving
	case st.Uncertain:
		return stateWaits
	case st.Save != nil:
		return stateSave
	case st.User != nil:
		return stateUsers
	case st.Back:
		return stateBack
	case st.Taken:
		return stateTaken
	case st.Placed != nil:
		return statePlaced
	}
	return stateNone
}

// pin is an object held open: while it is, no other object can have its
// identity, and what it holds is read through it.
type pin struct {
	f *os.File
	o object
	// stamp is the stamp of a regular file as it was while its content
	// was read (stampOf: its size, its times, its inode change time), ""
	// where it changed while it was read or is no regular file. What it
	// was is not stored: it says something only of the object held.
	stamp string
}

func (p *pin) close() {
	if p != nil && p.f != nil {
		p.f.Close()
		p.f = nil
	}
}

// sameLink says whether a and b are the one link (or other object that is
// not held: unsafe), by identity: what an exchange then does with it loses
// nothing, whatever it is.
func sameLink(a, b *pin) bool {
	return a != nil && b != nil && a.f == nil && b.f == nil && a.o.ID != "" && a.o.ID == b.o.ID && a.o.Sum == unsafe && b.o.Sum == unsafe
}

// same says whether a and b are the one object: both are held.
func same(a, b *pin) bool {
	return a != nil && b != nil && a.f != nil && b.f != nil && a.o.ID != "" && a.o.ID == b.o.ID
}

// sum reads again what p holds.
func (p *pin) sum() (string, error) {
	if p.f == nil {
		return p.o.Sum, nil
	}
	return sumOf(p.f)
}

// sumOf is the SHA-256 of what f holds from its start, unsafe for more
// than a file of a revision may be.
func sumOf(f *os.File) (string, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, configspec.MaxFileBytes+1))
	if err != nil {
		return "", err
	}
	if n > configspec.MaxFileBytes {
		return unsafe, nil
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// pinOf holds f, just opened, and reads what it is: a file at the path at of
// the scope, or ("" for at) at name of the staging directory.
func (t tree) pinOf(f *os.File, at, name string) (*pin, error) {
	r, err := t.readOpen(at, f, io.Discard)
	if err != nil {
		f.Close()
		return nil, err
	}
	o, err := t.objectOf(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	o.Name, o.Sum = name, r.sum
	h := &pin{f: f, o: o}
	if r.before == r.after {
		h.stamp = r.after.all
	}
	return h, nil
}

// pin holds what is at the path at of the scope, not following a link:
// nothing (absent) where nothing is; unsafe, held by nothing, where it is
// a link or a directory on the way is not one, or a file the Worker may not
// read (unopened). Where t proves the way (through) and it is not proven,
// errUnproven.
func (t tree) pin(at string) (*pin, error) {
	f, err := t.openFile(at)
	if err == nil {
		return t.pinOf(f, at, "")
	}
	o, err := t.unheld(at, err)
	if err != nil {
		return nil, err
	}
	return &pin{o: o}, nil
}

// unheld is what is at the path at of the scope, where opening it failed
// with err (pin).
func (t tree) unheld(at string, err error) (object, error) {
	o, serr := t.entry(at)
	switch {
	case errors.Is(err, errUnproven), errors.Is(serr, errUnproven):
		// Read through a way that is not proven (through): nothing is
		// said of the path (ADR-037 W2).
		return object{}, errUnproven
	case errors.Is(serr, fs.ErrNotExist):
		return object{}, nil
	case errors.Is(serr, errUnsafePath):
		return object{Sum: unsafe}, nil
	case serr != nil:
		return object{}, serr
	}
	if o, err = unopened(o, err); err != nil {
		return object{}, fmt.Errorf("configsync: open %s: %w", at, err)
	}
	return o, nil
}

// pin holds what is at name of the staging directory.
func (p *placer) pin(name string) (*pin, error) {
	if p.d == nil {
		return &pin{o: object{Name: name}}, nil
	}
	f, err := p.d.open(name)
	if err == nil {
		return p.t.pinOf(f, "", name)
	}
	o, serr := p.t.entryOf(p.d, name)
	switch {
	case errors.Is(serr, fs.ErrNotExist):
		return &pin{o: object{Name: name}}, nil
	case serr != nil:
		return nil, serr
	}
	if o, err = unopened(o, err); err != nil {
		return nil, fmt.Errorf("configsync: open %s: %w", name, err)
	}
	o.Name = name
	return &pin{o: o}, nil
}

// at is what is at the path p of the scope now, not held.
func (t tree) at(p string) (object, error) {
	h, err := t.pin(p)
	if err != nil {
		return object{}, err
	}
	h.close()
	return h.o, nil
}

// who is who for what h holds beside the object recorded as o: another
// where nothing was recorded.
func (h *pin) who(o *object) whose {
	if o == nil {
		return another
	}
	return who(*o, h.o)
}

// placer places the changes of one application, keeping its journal.
type placer struct {
	t   tree
	d   *staging
	j   *journal
	log journalLog
	// old returns the content a file held before, by SHA-256, where
	// nothing of it is left to put back (undo).
	old func(sum string) ([]byte, bool)
	// broken is the error of the first record that could not be written
	// to the log, or of the first flush of it that failed: nothing is
	// added to that log again by this placer (write).
	broken error
	// ways is what the first waysN records of j.Dirs tell of each
	// directory (wayOf).
	ways  map[string]*wayLog
	waysN int
	// last is the last record of each path the log holds, as it was
	// written or read (told).
	last map[string]string
	// acting are the levels whose intent of a removal this run told for a
	// batch and has not acted on yet (clearWays): settle leaves them.
	acting map[string]bool
	// later, where it is not nil, takes the paths whose directories are
	// to go after a file was taken out (cleared), for the batch to clear
	// them together (commitAll, clearWays).
	later *[]clearing
	// why is what the time of making says against the way last proven, nil for
	// none (level).
	why error
	// removedAt is the directory what this ending took away is kept in
	// (removed), "" for none yet.
	removedAt string
}

// told says whether the last record of the path at in the log says what
// st says now.
func (p *placer) told(at string, st *step) bool {
	b, err := json.Marshal(st)
	return err == nil && p.last[at] == string(b)
}

// rec writes what is known of the path at to the log; durable says the
// next step needs it on the disk first.
func (p *placer) rec(at string, durable bool) error {
	st := p.j.Steps[at]
	if st != nil {
		c := *st
		st = &c
	}
	if err := p.write(at, record{Path: at, Step: st}); err != nil {
		return err
	}
	if b, err := json.Marshal(st); err == nil {
		if p.last == nil {
			p.last = map[string]string{}
		}
		p.last[at] = string(b)
	}
	if !durable {
		return nil
	}
	return p.sync()
}

// write is the one place a record is added to the log. Once a record
// could not be written whole, or the log could not be flushed, nothing is
// added behind it: what the log holds at its end is not known then, and a
// record behind a line that was cut short would not be read (Codex R5-H3
// A). Every move is recorded before it is made, so a placer whose log is
// broken moves nothing more; the log is taken up again only from the disk
// (openLog), which cuts what follows its last whole record.
func (p *placer) write(at string, r record) error {
	if p.broken != nil {
		return p.broken
	}
	// The seam: "journal" for the record of a path, "note" for a record
	// of a directory made or removed, or of a name in the kept directory
	// (at is that directory or name).
	var err error
	switch {
	case r.Path != "":
		err = p.t.check("journal", at)
	case at != "":
		err = p.t.check("note", at)
	}
	if err == nil && p.log != nil {
		err = p.log.add(r)
	}
	if err != nil {
		p.broken = fmt.Errorf("configsync: the journal's log could not be written: %w", err)
		return err
	}
	return nil
}

// sync puts the log on the disk: what was recorded is there whatever
// happens next.
func (p *placer) sync() error {
	if p.broken != nil {
		return p.broken
	}
	if p.log == nil {
		return nil
	}
	if p.t.flushed != nil {
		p.t.flushed()
	}
	if err := p.log.sync(); err != nil {
		p.broken = fmt.Errorf("configsync: the journal's log could not be flushed: %w", err)
		return err
	}
	return nil
}

func (p *placer) step(c change, i int) *step {
	if p.j.Steps == nil {
		p.j.Steps = map[string]*step{}
	}
	st := p.j.Steps[c.Path]
	if st == nil {
		st = &step{I: i}
		p.j.Steps[c.Path] = st
	}
	return st
}

// ensure makes the staging directory where there is none (an undoing
// after it was removed), and records it before anything is made in it.
func (p *placer) ensure() error {
	if p.d != nil {
		return nil
	}
	d, err := p.t.makeStaging()
	if err != nil {
		return fmt.Errorf("configsync: make the staging directory: %w", err)
	}
	p.d, p.j.Stage = d, d.id
	if p.log == nil {
		return nil
	}
	if err := p.write("", record{Stage: d.id}); err != nil {
		return err
	}
	return p.sync()
}

// begin makes the staging directory of the application j, after a staging
// directory left without a journal is kept whole (nothing in it is known),
// and records it in log. j's head is written already.
func (t tree) begin(j *journal, log journalLog) (*placer, error) {
	if j.Steps == nil {
		j.Steps = map[string]*step{}
	}
	p := newPlacer(t, j, log)
	begun := false
	// The staging directory is held only by a placer that is handed on:
	// not after an error, and not when a panic passes through here
	// (tree.apply).
	defer func() {
		if !begun {
			p.close()
		}
	}()
	if err := p.t.sweep(); err != nil {
		return nil, err
	}
	if err := p.ensure(); err != nil {
		return nil, err
	}
	begun = true
	return p, nil
}

// resume takes up the application j after a stop: its staging directory,
// if it is the one the journal recorded (else none: what is in another,
// or in one the journal did not record, is not known to be the Worker's,
// and is kept whole).
func (t tree) resume(j *journal, log journalLog) (*placer, error) {
	if j.Steps == nil {
		j.Steps = map[string]*step{}
	}
	p := newPlacer(t, j, log)
	d, err := t.openStaging()
	switch {
	case errors.Is(err, errUnsafePath):
		if err := p.t.sweep(); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	case d != nil && j.Stage != "" && d.id == j.Stage:
		p.d = d
	case d != nil:
		d.close()
		if err := p.t.sweep(); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// newPlacer is the placer of the application j. Each name something is
// kept as in the kept directory is recorded in the journal, durably,
// before it is used, from the start: by the clean-up, and by every
// keeping of a staging directory whole, whatever the journal's version
// and wherever the keeping happens (resume, recheck, clean). The ending
// flushes every one before the journal goes, also after a stop (Codex
// R5-M1, the sixth and seventh reviews).
func newPlacer(t tree, j *journal, log journalLog) *placer {
	p := &placer{t: t, j: j, log: log, last: map[string]string{}}
	for at, st := range j.Steps {
		if b, err := json.Marshal(st); err == nil {
			p.last[at] = string(b)
		}
	}
	p.t.keeping = func(at string) error {
		if err := p.write(at, record{Kept: at}); err != nil {
			return err
		}
		if err := p.sync(); err != nil {
			return err
		}
		p.j.Kept = append(p.j.Kept, at)
		return nil
	}
	return p
}

func (p *placer) close() {
	if p.d != nil {
		p.d.close()
		p.d = nil
	}
}

// errStaging: a file of the staging directory is not what the Worker made
// there. Nothing was placed with it (apply.failed).
var errStaging = errors.New("configsync: what was staged is no longer what the Worker wrote")

// stageBatch is how many staged files are written before they are made
// durable together, and how many paths are placed after one durable
// record of their moves: each is held open meanwhile.
const stageBatch = 256

// stage writes the new content of every change into the staging directory,
// each file made by the Worker alone (an exclusive creation that
// succeeded) and recorded with its identity before anything is written
// into it. Every staged file is durable before any is placed (flushAll):
// in a few calls, not one per file. Nothing of the revision is in place
// yet. What an application that was undone had made for a path is taken
// again where it still is what goes there (readopt).
func (p *placer) stage(changes []change, content func(sha256 string) ([]byte, bool)) error {
	if err := p.ensure(); err != nil {
		return err
	}
	if err := p.readopt(changes); err != nil {
		return err
	}
	var open []*os.File
	done := func() error {
		var err error
		if len(open) > 0 && !p.t.unsynced {
			err = p.t.flushThese(open)
		}
		for _, f := range open {
			f.Close()
		}
		open = open[:0]
		return err
	}
	for i, c := range changes {
		if c.After == absent {
			continue
		}
		if err := p.t.check("stage", c.Path); err != nil {
			done()
			return err
		}
		if st := p.j.Steps[c.Path]; st != nil && st.Staged != nil {
			h, err := p.pin(st.Staged.Name)
			if err != nil {
				done()
				return err
			}
			if h.who(st.Staged) != itself || h.o.names != 1 {
				// Written, or given another name, since it was looked at.
				h.close()
				done()
				return errStaging
			}
			if open = append(open, h.f); len(open) == stageBatch {
				if err := done(); err != nil {
					return err
				}
			}
			continue
		}
		data, ok := content(c.After)
		if !ok {
			done()
			return fmt.Errorf("configsync: no content for %s", c.Path)
		}
		f, err := p.d.create(strconv.Itoa(i), 0o644)
		if err != nil {
			done()
			return fmt.Errorf("configsync: stage %s: %w", c.Path, err)
		}
		open = append(open, f)
		o, err := p.t.newObject(f)
		if err != nil {
			done()
			return err
		}
		o.Name, o.Sum = strconv.Itoa(i), c.After
		st := p.step(c, i)
		st.Staged, st.Own = &o, append(st.Own, o)
		if err := p.rec(c.Path, false); err != nil {
			done()
			return err
		}
		if _, err := f.Write(data); err != nil {
			done()
			return fmt.Errorf("configsync: stage %s: %w", c.Path, err)
		}
		if got, err := sumOf(f); err != nil || got != c.After {
			done()
			return fmt.Errorf("configsync: %s was not staged as it was sent", c.Path)
		}
		if len(open) == stageBatch {
			if err := done(); err != nil {
				return err
			}
		}
	}
	if err := done(); err != nil {
		return err
	}
	return p.sync()
}

// newObject is objectOf of a file the Worker just made and is to record as
// its own: errNoBirth where nothing says when it was made.
func (t tree) newObject(f *os.File) (object, error) {
	o, err := t.objectOf(f)
	if err == nil && o.Born == "" {
		err = errNoBirth
	}
	return o, err
}

// make writes data, which is sum, as a new file of the staging directory
// for the path of st, under a fresh name: made by the Worker alone and
// recorded (Own) before anything is written into it. It is held. Nobody but
// its owner may read it: the file it stands for is gone, and nothing says who
// might (like gives it the bits of one that is there).
func (p *placer) make(at string, st *step, data []byte, sum string) (*pin, error) {
	if err := p.ensure(); err != nil {
		return nil, err
	}
	var f *os.File
	var name string
	var err error
	for range freshTries {
		name = st.fresh("undo")
		if f, err = p.d.create(name, 0o600); !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	o, err := p.t.newObject(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	o.Name, o.Sum = name, sum
	st.Own = append(st.Own, o)
	if err := p.rec(at, false); err != nil {
		f.Close()
		return nil, err
	}
	_, err = f.Write(data)
	if err == nil {
		err = p.t.flush(f)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	if got, err := sumOf(f); err != nil || got != sum {
		f.Close()
		return nil, fmt.Errorf("configsync: %s was not written as it was meant", name)
	}
	return &pin{f: f, o: o}, nil
}

// freshTries bounds the names the Worker tries in the staging directory: a
// name is taken only by something put there that is not the Worker's.
const freshTries = 16

// prepared is one change of a batch, ready to be made: what the path
// holds and what goes there, held, the move recorded.
type prepared struct {
	c    change
	st   *step
	now  *pin // what the path holds (From)
	cand *pin // what goes there
}

func (pr *prepared) close() {
	pr.now.close()
	pr.cand.close()
}

// dated is errNoBirth where nothing says when a file at the path of a
// change, or a directory on the way to one, was made: asked of the whole
// plan before anything of it is begun, so that no journal is written and
// nothing is moved, and moved back, for a revision that is refused (Codex
// R13-M1). What loses its time between that and its turn is found where the
// change is judged (looked, prepare): it is not moved, and the changes made
// before it are undone.
func (t tree) dated(changes []change) error {
	asked := map[string]bool{}
	for _, c := range changes {
		for _, at := range append(levels(c.Path), c.Path) {
			if asked[at] {
				continue
			}
			asked[at] = true
			o, err := t.entry(at)
			switch {
			case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
				// Judged where the change is.
			case err != nil:
				return err
			case o.Born == "":
				return errNoBirth
			}
		}
	}
	return nil
}

// commit makes the changes. The paths are judged and their moves recorded
// a batch at a time, with one durable write of the journal for the batch,
// then each is made. Where any change cannot be made the application
// stops, and the moves recorded and not made are recorded as not made;
// with each, every change that can be is made and the others are left
// (put).
func (p *placer) commit(changes []change) error { return p.commitAll(changes, false) }

func (p *placer) commitAll(changes []change, each bool) error {
	var first error
	for start, next := 0, 0; start < len(changes); start = next {
		batch := p.apart(changes[start:min(start+stageBatch, len(changes))])
		next = start + len(batch)
		var ready []*prepared
		release := func() {
			for _, pr := range ready {
				pr.close()
			}
		}
		// The directories the batch needs, made a depth at a time.
		var need []string
		for _, c := range batch {
			if c.After != absent {
				need = append(need, c.Path)
			}
		}
		stop := p.makeWays(need)
		for k, c := range batch {
			if stop != nil {
				break
			}
			pr, err := p.prepare(start+k, c)
			if err != nil {
				if c.After != absent {
					// The directories made for it, when nothing is in
					// them: only those the Worker made (ownDirs).
					if cerr := p.clearWay(c.Path, p.j.Steps[c.Path], true); !errors.Is(cerr, errUnproven) {
						err = errors.Join(err, cerr)
					}
				}
				if each && ruleOf(err) == "apply.changed_meanwhile" && p.broken == nil {
					first = errors.Join(first, err)
					continue
				}
				stop = err
				break
			}
			ready = append(ready, pr)
		}
		if stop != nil {
			err := p.cancel(ready)
			release()
			return errors.Join(stop, err)
		}
		if err := p.sync(); err != nil {
			release()
			return err
		}
		// The directories that removals emptied go together (clearWays):
		// after a run of removals, before the next file is put (it may
		// be put under one of them, which the Worker then makes again as
		// it always did), and at the end of the batch.
		var emptied []clearing
		p.later = &emptied
		clear := func() error {
			paths := emptied
			emptied = nil
			if len(paths) == 0 {
				return nil
			}
			p.later = nil
			err := p.clearedAll(paths)
			p.later = &emptied
			return err
		}
		for n, pr := range ready {
			rest := ready[n+1:]
			var err error
			if pr.c.After != absent {
				if err = clear(); err != nil {
					rest = ready[n:]
				}
			}
			if err == nil {
				err = p.finish(pr)
				pr.close()
				if err == nil {
					continue
				}
				if each && ruleOf(err) == "apply.changed_meanwhile" {
					first = errors.Join(first, err)
					continue
				}
				err = errors.Join(err, clear())
			}
			p.later = nil
			err = errors.Join(err, p.cancel(rest))
			for _, pr := range rest {
				pr.close()
			}
			return err
		}
		err := clear()
		p.later = nil
		if err != nil {
			return err
		}
	}
	if first != nil {
		return refuse("apply.changed_meanwhile")
	}
	return nil
}

// apart is the changes of batch up to the first whose path has a file that is at
// another path of them too, a hard link: moving the one name changes the file (its
// inode change time), and the other was looked at before that. Judged after it, in a
// batch of its own, it is as it was found.
func (p *placer) apart(batch []change) []change {
	seen := map[string]bool{}
	for i, c := range batch {
		o, err := p.t.object(c.Path, false)
		if err != nil || o.names < 2 {
			continue // what cannot be looked at is judged where the change is
		}
		if seen[o.ID] {
			return batch[:i]
		}
		seen[o.ID] = true
	}
	return batch
}

// cancel records that the moves of ready were not made; a directory made
// for a file that was not put there does not stay (when it is empty).
func (p *placer) cancel(ready []*prepared) error {
	var err error
	for _, pr := range ready {
		if pr.st.Moving != nil {
			pr.st.moved()
			err = errors.Join(err, p.rec(pr.c.Path, false))
		}
		if pr.c.After != absent {
			if cerr := p.clearWay(pr.c.Path, pr.st, true); !errors.Is(cerr, errUnproven) {
				err = errors.Join(err, cerr)
			}
		}
	}
	return err
}

// prepare judges the i-th change c: the path is looked at again, held, and
// refused (apply.changed_meanwhile) when it does not hold what c says it
// held before, or when a directory on the way is no directory; the staged
// file is held and must be the one the Worker made, with its content
// (apply.failed). What nothing says the time of making of is not moved
// (apply.no_birth_time). The move is recorded, not yet durable.
func (p *placer) prepare(i int, c change) (*prepared, error) {
	if err := p.t.check("commit", c.Path); err != nil {
		return nil, err
	}
	st := p.step(c, i)
	if c.After != absent {
		if err := p.makeWay(c.Path, nil, false); errors.Is(err, errUnsafePath) {
			return nil, refuse("apply.changed_meanwhile")
		} else if err != nil {
			return nil, fmt.Errorf("configsync: make the directory of %s: %w", c.Path, err)
		}
	}
	// The directories on the way are looked at, each on its handle, and
	// are what the step knows from here on (W1): the file is pinned
	// through them, and every later operation at the path goes through
	// them or is not made (W2). Nothing is at stake at the path yet: a
	// way that changed since is a change made meanwhile.
	ways, borns, err := p.looked(c.Path)
	switch {
	case errors.Is(err, errUnsafePath), errors.Is(err, fs.ErrNotExist):
		return nil, refuse("apply.changed_meanwhile")
	case err != nil:
		return nil, err
	}
	st.Ways, st.WaysBorn = ways, borns
	now, err := p.via(c.Path, st, false).pin(c.Path)
	if errors.Is(err, errUnproven) {
		return nil, refuse("apply.changed_meanwhile")
	}
	if err != nil {
		return nil, fmt.Errorf("configsync: look at %s: %w", c.Path, err)
	}
	if now.o.Sum != c.Before || (now.o.Sum == unsafe && now.o.ID == "") {
		now.close()
		return nil, refuse("apply.changed_meanwhile")
	}
	if now.o.ID != "" && now.o.Born == "" {
		// Nothing says when this one was made, though its file system
		// tells it of others (tree.probe): once out of its path it could
		// not be told from another, so it is not moved.
		now.close()
		return nil, errNoBirth
	}
	p.t.writes(c.Path)
	if err := p.t.check("place", c.Path); err != nil {
		now.close()
		return nil, err
	}
	pr := &prepared{c: c, st: st, now: now}
	switch {
	case c.After == absent:
		if err := p.ensure(); err != nil {
			pr.close()
			return nil, err
		}
		st.Moving, st.Kind, st.From, st.To = &now.o, moveTake, &now.o, st.fresh("held")
	default:
		if err := p.t.check("swap", c.Path); err != nil {
			pr.close()
			return nil, err
		}
		if st.Staged == nil {
			pr.close()
			return nil, errStaging
		}
		cand, err := p.pin(st.Staged.Name)
		if err != nil {
			pr.close()
			return nil, err
		}
		pr.cand = cand
		if cand.who(st.Staged) != itself {
			pr.close()
			return nil, errStaging
		}
		if err := p.t.check("exchange", c.Path); err != nil {
			pr.close()
			return nil, err
		}
		st.Moving, st.Kind, st.From = &cand.o, movePlace, &now.o
	}
	if err := p.rec(c.Path, false); err != nil {
		pr.close()
		return nil, err
	}
	return pr, nil
}

// finish makes the move pr recorded (durable now).
func (p *placer) finish(pr *prepared) error {
	switch {
	case pr.c.After == absent:
		return p.takeOut(pr)
	case pr.c.Before == absent:
		return p.putNew(pr)
	}
	return p.replace(pr)
}

// like gives the file h, which is to take the place of old, the permission
// bits of old, through its handle, before it is there: a file only its owner
// may read stays one when another PC changes it. The Worker's user may read
// it whatever old says, or the Worker could not tell it afterwards. The other
// bits of the mode, the owner and the attributes are not taken over.
func (h *pin) like(old *pin) error {
	want := fs.FileMode(0o600)
	if old.f != nil {
		info, err := old.f.Stat()
		if err != nil {
			return err
		}
		want = info.Mode().Perm()
	}
	want |= 0o400
	if info, err := h.f.Stat(); err != nil {
		return err
	} else if info.Mode().Perm() == want {
		return nil
	}
	return h.f.Chmod(want)
}

// within takes from h the permission bits that old has not, and adds none, not
// even its owner's to read it: what the file at a path was closed to, up to the
// exchange that took it away, the one in its place is closed to as well, and a file
// that goes back keeps its own bits, which another name of it has too (Codex
// R9-H3). The bits of old are those of its name, so one nobody may open has them
// too. Of what is no plain file the bits mean something else.
func (h *pin) within(old object) error {
	if h.f == nil || !old.plain {
		return nil
	}
	mine, err := h.f.Stat()
	if err != nil || !mine.Mode().IsRegular() || mine.Mode().Perm()&^old.perm == 0 {
		return err
	}
	return h.f.Chmod(mine.Mode().Perm() & old.perm)
}

// replace puts the staged file at its path by an exchange (ADR-037 A 1),
// and reads at once what the path holds and what came out, each held.
func (p *placer) replace(pr *prepared) error {
	at, st := pr.c.Path, pr.st
	via := p.via(at, st, false)
	err := pr.cand.like(pr.now)
	if err == nil {
		// (A mode changed since then is a change of the file: errOther.)
		err = still(via, at, pr.now)
	}
	if err == nil {
		err = via.move(p.d, pr.cand.o.Name, at, exchange)
	}
	if err != nil {
		st.moved()
		if rerr := p.rec(at, false); rerr != nil {
			return rerr
		}
		switch {
		case errors.Is(err, errUnproven):
			return p.unproven(at, st)
		case errors.Is(err, errUnsafePath), errors.Is(err, errOther):
			// (errOther: saved by a rename since the Worker read the
			// path. The save is at its path, and nothing was moved.)
			return refuse("apply.changed_meanwhile")
		case errors.Is(err, fs.ErrNotExist):
			// The file or the staged file is gone: which, the next look
			// says; nothing was moved.
			gone, perr := p.pin(pr.cand.o.Name)
			if perr != nil {
				return perr
			}
			defer gone.close()
			if !same(gone, pr.cand) {
				return errStaging
			}
			return refuse("apply.changed_meanwhile")
		}
		return err
	}
	if err := p.t.check("after", at); err != nil {
		return err
	}
	// What the exchange did is judged as after a stop (judge), with what
	// was read before it (pr.now, pr.cand) still held.
	there, x, err := p.judged(at, st, true)
	if err != nil {
		return err
	}
	defer there.close()
	defer x.close()
	return p.afterJudged(at, st, true, x, there)
}

// afterJudged goes on after a move judged live. A path that ended
// uncertain makes the application changed meanwhile (the rest is undone
// from the disk: apply); so does one the user changed since, and a save
// that came out, which goes back first (give). forward says the move
// was the application's own (the seam is asked at "held" then, as before
// a correction), not an undoing's.
func (p *placer) afterJudged(at string, st *step, forward bool, x, there *pin) error {
	switch {
	case st.Uncertain:
		return refuse("apply.changed_meanwhile")
	case st.Save == nil && st.User != nil:
		return refuse("apply.changed_meanwhile")
	}
	if forward {
		if err := p.t.check("held", at); err != nil {
			return err
		}
	}
	if st.Save == nil {
		return nil
	}
	if x.who(st.Save) != itself {
		// Not the object held here: the save is taken at the name the
		// step recorded for it (give).
		x, there = nil, nil
	}
	if err := p.give(at, st, x, there); err != nil {
		return err
	}
	return refuse("apply.changed_meanwhile")
}

// ends holds, right after a move, what the path holds, read through its
// proven way (seen: W3), and what is at the name of the staging directory.
func (p *placer) ends(at, name string, st *step, back bool) (there, out *pin, err error) {
	if there, err = p.seen(at, st, back); err != nil {
		return nil, nil, err
	}
	if out, err = p.pin(name); err != nil {
		there.close()
		return nil, nil, err
	}
	return there, out, nil
}

// give is the one way a save of the path at that came out of it goes
// back in place (ADR-037 A 1), whoever finds it: an application, its
// undoing, a command, or the recovery after a stop. What it does is in the
// journal before it is done, and it is taken up from the journal alone:
// st.Save is the save, st.Over what the Worker left at the path when the
// save came out.
//
// It is one correction, and no more (owner decision 29, item 3). The path
// is looked at, held. Where it no longer holds Over, the user did
// something there later (saved again, or removed the file): that is the
// latest and stays, and the save is kept. Else the move is recorded,
// durably, and made: an exchange, or, over nothing, a move that replaces
// nothing. Both ends are read at once (judged). The save must be at the
// path, and what came out must be Over as it was left (the Worker's own
// file: deleted; an earlier save: kept) or nothing. Anything else is a
// state the Worker cannot establish after its one correction: nothing
// more is moved, what the path holds stays, what came out is kept, and
// the path is marked until the user resolves it (the reaction of owner
// decision 28). A move that was not made, because the path or the save
// changed in that instant, is not made again either: the path is looked
// at once more, as a start after a stop there would look at it, and
// holds the user's later action, or the save is gone and the path waits.
//
// save and over are the two objects where the caller holds them (it saw
// the save come out); nil after a stop: each is then the object recorded
// only by identity and content, and a save that is not is kept, the path
// left as it is, uncertain. The mark of a save whose origin is not proven
// (st.Doubt) is not made here (uncertainties).
func (p *placer) give(at string, st *step, save, over *pin) error {
	if st.Save == nil {
		return nil
	}
	if save == nil {
		s, err := p.pin(st.Save.Name)
		if err != nil {
			return err
		}
		defer s.close()
		if s.who(st.Save) != itself {
			// Not the save that came out: what is there is kept, and
			// the path stays as it is.
			if s.o.ID != "" {
				st.Kept = append(st.Kept, s.o)
			}
			st.Save, st.Over, st.OverOwn = nil, nil, false
			return p.uncertainNow(at, st)
		}
		save = s
	}
	now, err := p.seen(at, st, true)
	if err != nil {
		return err
	}
	defer now.close()
	if (over == nil || now.o.unread) && now.who(st.Over) == unsure {
		// After a stop: what the Worker left there, or what the user
		// made again. Or what it left there, which nobody may read now.
		// The save is kept, and the path waits.
		st.Kept = append(st.Kept, save.o)
		st.Save, st.Over, st.OverOwn = nil, nil, false
		return p.uncertain(at, st, now.o)
	}
	if !overIs(st.Over, now, over) {
		// The user's later action: a save, or a removal. The path is
		// the user's, and no undoing touches it.
		st.Kept = append(st.Kept, save.o)
		st.Save, st.Over, st.OverOwn = nil, nil, false
		st.User, st.Placed = &now.o, nil
		return p.rec(at, false)
	}
	nothing := now.o.ID == "" && now.o.Sum == absent
	// The save goes back to its path through its proven way; a directory
	// missing there is made only where the Worker removed it (makeWay).
	via := p.via(at, st, true)
	if err := p.makeWay(at, st, true); errors.Is(err, errUnproven) {
		return p.unproven(at, st)
	} else if err != nil {
		return err
	}
	st.Moving, st.Kind, st.From = &save.o, moveGive, &now.o
	if err := p.rec(at, true); err != nil {
		return err
	}
	if nothing {
		err = p.into(save, at, via)
	} else if err = still(via, at, now); err == nil {
		err = via.move(p.d, save.o.Name, at, exchange)
	}
	if err != nil {
		st.moved()
		if rerr := p.rec(at, false); rerr != nil {
			return rerr
		}
		switch {
		case errors.Is(err, errUnproven):
			// Not made: the save is still to go back.
			return p.unproven(at, st)
		case errors.Is(err, fs.ErrExist), errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath), errors.Is(err, errOther):
			// The path or the save changed in that instant, and nothing
			// was moved. No second move is made: the path is looked at
			// once more. What the user did there since is the latest and
			// stays, the save kept; where the path is as it was, the
			// save is what is gone, and the path waits as it is.
			again, serr := p.seen(at, st, true)
			if serr != nil {
				return serr
			}
			defer again.close()
			st.Kept = append(st.Kept, save.o)
			st.Save, st.Over, st.OverOwn = nil, nil, false
			if overIs(&now.o, again, now) || again.who(&now.o) == unsure {
				return p.uncertain(at, st, again.o)
			}
			st.User, st.Placed = &again.o, nil
			return p.rec(at, false)
		}
		return fmt.Errorf("configsync: put back what was saved at %s: %w", at, err)
	}
	if err := p.t.check("after", at); err != nil {
		return err
	}
	// What the move did is judged as after a stop (judge), with the save
	// and what the path held still held. Another object that came out is
	// kept there, and the path waits (judged).
	there, x, err := p.judged(at, st, true)
	if err != nil {
		return err
	}
	there.close()
	x.close()
	if st.Uncertain {
		return refuse("apply.changed_meanwhile")
	}
	return nil
}

// overIs says whether now, what the path holds, is what the Worker left
// there when a save came out (the recorded o): nothing, where it left
// nothing; the object held since (over) with the content recorded; after
// a stop, the object recorded with the content recorded.
func overIs(o *object, now, over *pin) bool {
	switch {
	case o == nil || (o.ID == "" && o.Sum == absent):
		return now.o.ID == "" && now.o.Sum == absent
	case over != nil && over.f != nil:
		return same(now, over) && now.o.Sum == o.Sum
	case over != nil && sameLink(now, over):
		return true
	}
	return now.who(o) == itself
}

// putNew puts the staged file at its path, where nothing is, replacing
// nothing: a file made there meanwhile stays (ADR-037 A 3).
func (p *placer) putNew(pr *prepared) error {
	at, st := pr.c.Path, pr.st
	// Its directories were made when it was judged; a removal made since,
	// of the last file there, took them with it: the Worker makes again
	// what it removed, and moves through its own directory (makeWay).
	via := p.via(at, st, false)
	err := p.makeWay(at, st, false)
	if err == nil {
		err = p.into(pr.cand, at, via)
	}
	if err != nil {
		st.moved()
		if rerr := p.rec(at, false); rerr != nil {
			return rerr
		}
		if errors.Is(err, errUnproven) {
			return p.unproven(at, st)
		}
		if p.broken != nil {
			return p.broken
		}
		if errors.Is(err, fs.ErrExist) || errors.Is(err, errUnsafePath) {
			return refuse("apply.changed_meanwhile")
		}
		return fmt.Errorf("configsync: put %s in place: %w", at, err)
	}
	if err := p.t.check("after", at); err != nil {
		return err
	}
	there, x, err := p.judged(at, st, true)
	if err != nil {
		return err
	}
	defer there.close()
	defer x.close()
	return p.afterJudged(at, st, true, x, there)
}

// into moves the held object o of the staging directory to the path at,
// replacing nothing: fs.ErrExist where something is there. It goes
// through via, the proven way of the path, or is not made (errUnproven).
func (p *placer) into(o *pin, at string, via tree) error {
	return via.move(p.d, o.o.Name, at, noReplace)
}

// takeOut removes the file at the path (ADR-037 A 4): it is moved into the
// staging directory in one step, to a name nothing has there, and read
// there at once. One that is not the file the
// Worker read, with the content it read, is a save made right before: it
// goes back in place, replacing nothing (give). A file that is gone
// already, in the directory the Worker knows, was removed by somebody
// else; where a directory on the way is not the one the Worker knows,
// nothing is moved and the application is refused (unproven). Where
// nothing is at the name the file was moved to, nobody can tell what was
// taken out: the path is uncertain, as it is after a stop (judged).
//
// A directory somebody put at the path in the instant between the last look
// (still) and the move is moved as a file would be: no rename has a
// condition that refuses it and is not worse for a file. It is what came
// out then, goes back in place, or is kept where the place is taken, and
// the path is marked; nothing in it is read, removed or published (ADR-037,
// boundary 2: proposed, waits for the owner. For two days of 2026-12 the
// move was made onto a file the Worker had put at the name, which the
// system refuses for a directory; that file was read as the evidence of
// the move, and could be put back or written into: Codex R10-H1, R11-H1.)
func (p *placer) takeOut(pr *prepared) error {
	at, st := pr.c.Path, pr.st
	via := p.via(at, st, false)
	err := p.takeAway(pr, via)
	if err != nil {
		st.moved()
		if rerr := p.rec(at, false); rerr != nil {
			return rerr
		}
		switch {
		case errors.Is(err, errUnproven):
			return p.unproven(at, st)
		case errors.Is(err, errUnsafePath), errors.Is(err, errOther):
			// (errOther: saved by a rename since the Worker read the
			// path. The save is at its path, and nothing was moved.)
			return refuse("apply.changed_meanwhile")
		case errors.Is(err, fs.ErrNotExist):
			if err := via.vanished(at); errors.Is(err, errUnproven) {
				return p.unproven(at, st)
			} else if err != nil {
				return err
			}
			// Removed by somebody else.
			return p.cleared(at, st)
		case errors.Is(err, fs.ErrExist):
			return fmt.Errorf("configsync: take %s away: its name in the staging directory is taken", at)
		}
		return fmt.Errorf("configsync: take %s away: %w", at, err)
	}
	if err := p.t.check("after", at); err != nil {
		return err
	}
	there, x, err := p.judged(at, st, true)
	if err != nil {
		return err
	}
	defer there.close()
	defer x.close()
	if err := p.afterJudged(at, st, true, x, there); err != nil || !st.Taken {
		return err
	}
	// The file is out, by a move made and read through its proven way
	// (W3). Its directories go where they are empty and still the ones
	// the Worker knows.
	return p.cleared(at, st)
}

// cleared is clearWay after a removal at the path at: the directories the
// removal emptied go. One that is not the Worker's now stays, and is a
// way not proven as anywhere else (unproven): the revision is not
// applied, and the file taken out waits where it is.
func (p *placer) cleared(at string, st *step) error {
	if p.later != nil {
		*p.later = append(*p.later, clearing{at, st})
		return nil
	}
	return p.clearedAll([]clearing{{at, st}})
}

// clearedAll is cleared for the paths of a batch (clearWays): each path
// whose way is not proven is told so (unproven).
func (p *placer) clearedAll(paths []clearing) error {
	unproven, err := p.clearWays(paths, false)
	for _, c := range unproven {
		err = errors.Join(err, p.unproven(c.at, c.st))
	}
	return err
}

// takeAway takes the file at the path of pr out of it: to the name st.To of
// the staging directory, which nothing has, through via, the proven way of
// the path, after a last look at the path (still). It is the one way a
// path's file leaves without another coming (takeOut, withdraw). Where the
// name is taken, by somebody, another is tried: its record is made durable
// first, and the path is looked at again after that (Codex R9-M1).
func (p *placer) takeAway(pr *prepared, via tree) error {
	at, st := pr.c.Path, pr.st
	for n := 0; ; n++ {
		err := still(via, at, pr.now)
		if err == nil {
			err = via.take(p.d, at, st.To)
		}
		if !errors.Is(err, fs.ErrExist) || n == freshTries {
			return err
		}
		st.To = st.fresh("held")
		if err := p.rec(at, true); err != nil {
			return err
		}
	}
}

// vanished is nil where the file at the path at is gone, asked after taking it
// out (takeAway) found something missing: else it is the staging directory,
// and the file is still there. t proves the way of the path, so nothing there
// is nothing in the directory the Worker knows; errUnproven where it is not
// that one.
func (t tree) vanished(at string) error {
	_, err := t.identity(at)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err
	}
	return fmt.Errorf("configsync: take %s away: the staging directory is gone", at)
}

// errOther: right before a move that takes what the path holds out of
// it, the path holds another object than the one the Worker read there,
// or that object was written since. Nothing is moved.
var errOther = errors.New("configsync: the path holds another object than the one read there, or it was written since")

// still looks at the path at once more, right before a move that takes
// what it holds out of it: errOther where it holds another object than
// read, the one the Worker read there. Between the Worker's reading of a
// path and its move lie the record of the move, made durable, and, in an
// application, the other paths of the batch; a save by a rename made in
// that time is seen here, before anything is moved: it stays at its path,
// untouched, and is a change made meanwhile like one made before the
// Worker read the path. So is a write in place made in that time: the
// object held has another stamp than it had while its content was read
// (its size, its times, its inode change time, which no program sets), or
// had none because it changed while it was read. So is another object under
// the same identity, told by when it was made; and where nothing says that
// any more, or asking fails, that is the error (errNoBirth,
// errBirthUnasked): what is moved without it could not be told from
// another afterwards (Codex R14-M1).
// What is left is the instant between this look and the move, a few
// system calls with no write between them: what is put at the path, or
// written into its file, in it comes out by the move, is not proven a
// save, and is put back and marked (judged; owner decision 29, items 1
// and 3).
//
// Where the path is gone, or its way is not proven, the move is made and
// says it. Where the look failed nothing is moved.
func still(via tree, at string, read *pin) error {
	if read.o.ID == "" {
		return nil
	}
	now, err := via.entry(at)
	now.Sum = read.o.Sum // read below, by its stamp
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
		return nil
	case err != nil:
		return err
	case now.ID == read.o.ID && now.Born == "":
		return errNoBirth
	case who(read.o, now) != itself:
		return errOther
	}
	if read.f != nil && read.o.Sum != unsafe {
		info, err := via.stat(at, read.f)
		if err != nil {
			return err
		}
		if stampOf(info).all != read.stamp {
			return errOther
		}
	}
	return nil
}

// uncertain is owner decision 28 (2026-12-24), and what the Worker cannot
// establish after a stop (ADR-037 A 2): the path does not hold what the
// Worker moved there and found there, or nobody can tell what it holds.
// What the path holds stays where it is: the Worker does not overwrite it
// or remove it, does not record it as the revision's, and does not
// publish it; the path is marked until the user resolves it, in either
// kind of scope. The record is durable before anything else is done. The
// application is changed meanwhile, and undone everywhere else.
func (p *placer) uncertain(at string, st *step, now object) error {
	st.Uncertain, st.Mine = true, now.Sum
	if err := p.rec(at, true); err != nil {
		return err
	}
	return refuse("apply.changed_meanwhile")
}

// undo undoes what the journal says the Worker did, path by path in the
// reverse order, judging each path again from what is there. It empties
// nothing: the staging directory is emptied when the journal ends, after
// what ended uncertain is marked (conclude), and only when every path is
// undone: what is in it is what an undoing that failed needs (ADR-037 A
// 6).
func (p *placer) undo() error {
	if err := p.recheck(); err != nil {
		return err
	}
	var first error
	for i := len(p.j.Changes) - 1; i >= 0; i-- {
		if err := p.undoOne(p.j.Changes[i]); err != nil && first == nil && ruleOf(err) != "apply.changed_meanwhile" {
			first = fmt.Errorf("configsync: put %s back: %w", p.j.Changes[i].Path, err)
		}
	}
	if first != nil {
		return first
	}
	return p.sync()
}

// unfinished says that the journal tells of something still to be done at
// a path: a move recorded and not judged, a save that has not gone back,
// or a path that waits for its way to be proven (W4). While it does, the
// journal stays (conclude).
func (p *placer) unfinished() bool {
	for _, st := range p.j.Steps {
		if st.Moving != nil || (st.Save != nil && !st.Uncertain) || st.Unproven {
			return true
		}
	}
	return false
}

// errLeftToDo: see unfinished.
var errLeftToDo = errors.New("configsync: what was begun at a path is not finished: the Worker takes it up when it looks next")

// errJournalStays: the journal and the staging directory stay for the next
// look, because of err.
type errJournalStays struct{ err error }

func (e *errJournalStays) Error() string { return e.err.Error() }
func (e *errJournalStays) Unwrap() error { return e.err }

// conclude is the one way a journal ends, whoever kept it: an application
// that was made or undone, a command, files written again, the recovery
// after a stop. In this order: what the journal says is on the disk; what
// ended uncertain is marked in the record l of dir (ADR-037 A 2), and what an
// undone application left under another name has one of the Worker's too
// (nameTaken), so that nothing below can leave such a path unmarked or such a
// file unknown; then, only where nothing is left to do (left is what the caller
// could not do, unfinished what the journal still tells of), the staging
// directory is emptied and the journal goes. Where anything is left, both stay
// (*errJournalStays).
// seam says the test seam is asked after the mark.
func (t tree) conclude(p *placer, dir string, l *ledger, left error, seam bool) error {
	if err := p.sync(); err != nil {
		return &errJournalStays{errors.Join(left, err)}
	}
	u, unread := p.uncertainties()
	left = errors.Join(left, unread)
	if len(u) > 0 && l == nil {
		// The caller holds no record that is the disk's: the journal is
		// taken up from the disk, and marked there.
		return &errJournalStays{errors.Join(left, errors.New("configsync: a path ended uncertain in a run that holds no record"))}
	}
	taken, untold := p.takenElsewhere(l, u)
	left = errors.Join(left, untold)
	retired := p.retire(l)
	if err := p.t.markUncertain(u, l, dir); err != nil {
		return errors.Join(left, err)
	} else if retired && len(u) == 0 {
		if err := l.save(dir); err != nil {
			return errors.Join(left, err)
		}
	}
	left = errors.Join(left, p.nameTaken(taken))
	if seam {
		if err := t.check("marked", ""); err != nil {
			return err
		}
	}
	if left != nil {
		return &errJournalStays{left}
	}
	if p.unfinished() {
		return &errJournalStays{errLeftToDo}
	}
	if err := p.keepUnsent(dir, l, u); err != nil {
		return &errJournalStays{err}
	}
	// Each name something is kept as is recorded before it is used
	// (newPlacer).
	if _, err := p.clean(); err != nil {
		return &errJournalStays{err}
	}
	// What the journal's moves changed, and what was kept, is durable
	// before the journal goes: else a stop of the machine could leave the
	// journal gone and a name it told of not yet on the disk (Codex
	// R5-M1). One flush for every ending: an application, its undoing,
	// the recovery's corrections, the clean-up.
	if !p.t.unsynced {
		paths := append([]string(nil), p.j.Kept...)
		for _, c := range p.j.Changes {
			paths = append(paths, c.Path)
		}
		if err := p.t.flushDirs(paths); err != nil {
			return &errJournalStays{err}
		}
	}
	return removeJournal(dir)
}

// keepUnsent has what the user wrote at a path and never published kept,
// where the path ended marked (u) and does not hold it: a merge wrote it
// down under dir before the application (keep), to undo the merge with, and
// that copy goes with the journal (dropKept). What is kept is the file itself
// where it is as it was taken out of the path (clean moves it, and deletes
// it no more: deletable), whatever the copy is; else the copy, made in the
// staging directory as any file of the Worker's is, and recorded as one to
// keep. Where there is neither, because the copy is there and cannot be read
// or is not what was written, the journal stays, and with it the copy (Codex
// R14-H3). That no copy is there says nothing of the file itself: only what the
// record l has at the path is a revision's, and is let go of.
func (p *placer) keepUnsent(dir string, l *ledger, u map[string]conflict) error {
	for _, c := range p.j.Changes {
		st, now := p.j.Steps[c.Path], u[c.Path].Mine
		if _, marked := u[c.Path]; !marked || now == c.Before || c.Before == absent || l != nil && c.Before == l.Files[c.Path] {
			continue
		}
		if slices.ContainsFunc(st.Kept, func(o object) bool { return o.Sum == c.Before }) {
			continue
		}
		data, unsent, unread := keptContent(dir, c.Before)
		h, err := p.taken(c, st)
		switch {
		case err != nil:
			return errors.Join(err, unread)
		case h != nil:
			st.Kept = append(st.Kept, *st.Out)
		case unread != nil:
			return unread
		case !unsent:
			continue
		default:
			if h, err = p.make(c.Path, st, data, c.Before); err != nil {
				return err
			}
			st.Kept, st.Own = append(st.Kept, h.o), st.Own[:len(st.Own)-1]
		}
		h.close()
		if err := p.rec(c.Path, true); err != nil {
			return err
		}
	}
	return nil
}

// retire takes out of l's files never placed here (Unplaced) those the
// journal of p put in place and verified there, a file of files written
// again (put): the record says so before the journal goes, in the same
// write as the marks, so that a removal right after is the user's and the
// file is not written again (Codex R6-H2). It says whether l changed.
func (p *placer) retire(l *ledger) bool {
	if l == nil || p.j.Kind != "put" {
		return false
	}
	changed := false
	for _, c := range p.j.Changes {
		if st := p.j.Steps[c.Path]; st != nil && st.Placed != nil && !st.Uncertain && !st.Doubt && !st.Unproven && l.Unplaced[c.Path] {
			delete(l.Unplaced, c.Path)
			changed = true
		}
	}
	return changed
}

// recheck lets go of the staging directory the Worker made when it is no
// longer at its place (removed, or replaced: what took its place is not the
// Worker's, and is kept whole); one is made again when it is needed.
func (p *placer) recheck() error {
	if p.d == nil {
		return nil
	}
	d, err := p.t.openStaging()
	switch {
	case err != nil && !errors.Is(err, errUnsafePath):
		return err
	case d != nil && d.id == p.d.id:
		d.close()
		return nil
	}
	if d != nil {
		d.close()
	}
	p.close()
	if d != nil || err != nil {
		return p.t.sweep()
	}
	return nil
}

// settleAll takes up every move a stop cut short: each is judged by what
// is at its two ends (judge).
//
// The moves of an application are recorded a batch at a time and made one
// after the other, so a stop leaves several recorded of which the Worker
// had come to one at most. Which, the disk says, but for one state: a path
// that holds nothing, with nothing at the name its file was to be moved to.
// The Worker took the file and it was lost, or the user removed it before
// the Worker came to it: the path is marked (judged), at the price that
// the user's own removal at a recorded path is marked too, and published
// when they resolve it.
//
// A path that cannot be judged now (its way is not proven, or an end of
// its move cannot be read) stays as it is recorded, and the others are
// judged all the same: what waits at one path is no reason to leave what
// the application did at another (Codex round 10, R10-H2). Only where the
// log cannot be written nothing more is done.
func (p *placer) settleAll() error {
	var first error
	for _, c := range p.j.Changes {
		st := p.j.Steps[c.Path]
		if st == nil || st.Moving == nil {
			continue
		}
		err := p.judge(c.Path, st, false)
		if p.broken != nil {
			return p.broken
		}
		if first == nil {
			first = err
		}
	}
	return first
}

// judge is the one place that says what a move recorded in st did
// (ADR-037 A 6), live right after the move (live) and after a stop, when
// the journal is taken up. It moves nothing. What it says is established
// only by what is at the move's two ends now, the path (there) and the
// name in the staging directory (x), each compared with the objects the
// journal recorded by identity and content; the caller keeps what it held
// open across the call, so that no identity it recorded can be another
// object's. What cannot be established is uncertain (owner decision 28),
// and nothing is published or removed for it. The rows are the table of
// ADR-037 ("판정의 표"); the test of the table is judge_test.go.
//
// live says the move's call returned: it was made, and what the Worker
// read at the path right before it (From) is held open still. Three rows
// differ by it. What came out of the path and is not what the path held
// as it was read is not proven a save made at the path: another object (a
// save by a rename in the instant before the move, which nothing tells
// from an object somebody put into the staging directory), the object
// read with other content (written in place in that instant, or through
// its name in the staging directory after the move), and whatever is
// found after a stop, when nothing is held. It goes back or is kept all
// the same, never published and never deleted, and the path is marked
// (Doubt; owner decision 29, items 1 and 3: this is the one place that
// says so, live and after a stop). What comes out of the one move that
// gives a save its place back, when it is not what was there, is kept,
// and the path waits as it is: no second correction is made (item 3).
// Nothing at the staging name after an exchange is nothing that came
// out, live, and is uncertain after a stop; a move found not made cannot
// be after a call that returned, and is uncertain live. (A new file at
// neither end, the path empty as before, is uncertain: the row of the
// recovery that said otherwise read the move's From after it was cleared,
// and never matched.)
func (p *placer) judge(at string, st *step, live bool) error {
	there, x, err := p.judged(at, st, live)
	there.close()
	x.close()
	return err
}

// judged is judge, and gives the caller the two ends it judged by, still
// held (the caller closes them): a save that came out goes back as the
// object held, whatever was written into it since (give).
func (p *placer) judged(at string, st *step, live bool) (there, x *pin, err error) {
	m := *st.Moving
	kind := st.Kind
	from := object{}
	if st.From != nil {
		from = *st.From
	}
	name := m.Name
	if kind == moveTake || kind == moveDraw {
		name = st.To
	}
	// A move of the application recorded under a directory the step knows
	// gone (the Worker removed it, and made none there since) put nothing
	// at the path: nothing is moved through a level before the record of
	// its making is on the disk. Whatever has that name now, the path's
	// end holds nothing of this move; the other end says the rest. So a
	// stop between the Worker's own removal of a directory and its making
	// again never leaves a move that cannot be judged.
	gone := false
	if !live && !backward(kind) {
		if gone, err = p.goneFor(at, st); err != nil {
			return nil, nil, err
		}
	}
	// What came out of the path and is not the object read there with the
	// content read is not proven to be a save made at the path (owner
	// decision 29, item 1): it goes back, once, and the path is marked
	// (Doubt). Another object may be a save made by a rename in the
	// instant before the move, or something another program put at that
	// name of the staging directory right after it. The object read, with
	// other content, was written in place in the instant before the move,
	// or through its name in the staging directory after it (Codex
	// R9-H1): the object is known, who wrote its bytes is not. Nothing
	// the Worker can read tells either pair apart.
	if gone {
		st.Unproven = false
		there = &pin{}
		x, err = p.pin(name)
	} else {
		// The two ends, the path's through its proven way: where that is
		// not proven nothing is judged, and the move stays recorded (W3,
		// W4).
		there, x, err = p.ends(at, name, st, backward(kind))
	}
	if err != nil {
		return nil, nil, err
	}
	// What was moved to the path, whatever was written into it since, is closed to
	// whom what came out was closed at the last instant. That is done before
	// anything is judged, whichever way it is judged then, and before the record
	// says that it was: a stop in between comes here again. (One that was made later is another
	// file, which got the number of that one after it was gone: it is its user's.)
	if from.ID != "" && there.o.ID == m.ID && kind != moveTake && kind != moveDraw && (m.Born == "" || !sooner(m.Born, there.o.Born)) {
		if err := there.within(x.o); err != nil {
			there.close()
			x.close()
			return nil, nil, err
		}
	}
	st.moved()
	// came is what the path held, by the record of the reading before the
	// move, at the name it came out at. Where what is there now is that
	// (x.who), this is what the step keeps of it, never what was found: the
	// journal says what the Worker may delete, and what a recovery finds is
	// compared with that and does not take its place. (The time of making
	// of the file found was written down, and the cleaning that compares
	// it found nothing amiss with a file made anew: Codex R9-H3.)
	came := from
	came.Name = x.o.Name
	switch kind {
	case moveTake, moveDraw:
		switch {
		case x.who(&from) == itself && there.o.ID != from.ID:
			// Made. The object at the name says so only where the path
			// does not hold it too: a file can have two names (Codex
			// R14-H2).
			if kind == moveTake {
				st.Out, st.Taken = &came, true
			} else {
				st.Own, st.Back = append(st.Own, came), true
			}
		case there.who(&from) == itself && !live:
			// Not made: anything at the name is not the Worker's, a
			// second name of the very file included.
			if x.o.ID != "" {
				st.Kept = append(st.Kept, x.o)
			}
		case x.o.ID == "" && there.o.ID == "" && there.o.Sum == absent && kind == moveDraw:
			// The Worker's new file is gone from both: the path is as it
			// was before, whoever removed it.
			st.Back = true
		case x.o.ID == "" && !live && there.o.ID != "":
			// Nothing came out that is there, and the path holds what the
			// user put there: before the move, which was not made then, or
			// after it. An ordinary change either way. But the file the
			// Worker is to take back may still be there, where only its
			// time of making is not the one recorded: whose it is nobody
			// can tell, and it is not the user's by default (Codex R13-H1).
			switch {
			case kind != moveDraw:
			case there.who(&from) == unsure:
				st.Uncertain, st.Mine = true, there.o.Sum
			default:
				st.User, st.Placed = &there.o, nil
			}
		case x.o.ID == "" || there.who(&from) == itself:
			// Nothing at either end after a stop: the Worker took the file
			// away and it is gone from there, or the user removed it before
			// the Worker came to it. Nobody can tell, and it is never read
			// as the user's removal (Codex H1, R10-H1). Live, what came out
			// is gone from its name, or stands at the path again.
			if x.o.ID != "" {
				st.Kept = append(st.Kept, x.o)
			}
			st.Uncertain, st.Mine = true, there.o.Sum
		case there.o.ID == "" && there.o.Sum == absent:
			// Something else than what was read came out, and nothing
			// is at the path: it goes back there.
			st.Save, st.Over, st.OverOwn, st.Doubt = &x.o, &object{}, false, true
			if kind == moveDraw {
				st.Placed = nil
			}
		case kind == moveDraw || live:
			// Something else came out, and the path holds what the user
			// put there since: that is the latest. What came out is
			// kept, and where it is not proven to be a save the path is
			// marked as where it goes back (Doubt).
			st.Kept, st.User, st.Placed = append(st.Kept, x.o), &there.o, nil
			st.Doubt = true
		default:
			st.Kept = append(st.Kept, x.o)
			st.Uncertain, st.Mine = true, there.o.Sum
		}
	default:
		own := st.OverOwn
		// out says what came out when it is what the path held, as it
		// was read: the path's file (deletable), an earlier save of the
		// user's (kept), or the Worker's own file (deletable).
		out := func() {
			switch {
			case kind == movePlace:
				st.Out = &came
			case kind == moveGive && !own:
				st.Kept = append(st.Kept, came)
			default:
				st.Own = append(st.Own, came)
			}
		}
		switch {
		case there.who(&m) == itself:
			// Made: the path holds what was moved there.
			switch kind {
			case movePlace:
				st.Staged, st.Placed = nil, &m
			case moveGive:
				st.Save, st.User, st.Placed = nil, &m, nil
			case moveBack:
				st.Back, st.Out, st.Taken = true, nil, false
			}
			if kind == moveGive {
				st.Over, st.OverOwn = nil, false
			}
			switch {
			case from.ID == "":
				// The path was empty, and the move was one that replaces
				// nothing: nothing came out of it. What is at the name
				// now was put there by somebody else (Codex R5-H1).
				if x.o.ID != "" {
					st.Kept = append(st.Kept, x.o)
				}
			case x.who(&from) == itself:
				out()
			case x.o.ID == "" && live:
				// Nothing came out that is there to judge.
			case x.o.ID == "":
				// Nobody can tell what came out.
				st.Uncertain, st.Mine = true, there.o.Sum
			case kind == moveGive:
				// Something else than what the save went in over came
				// out of the one correction: nothing more is moved (owner
				// decision 29, item 3). The save stays at the path, what
				// came out is kept, and the path waits for the user.
				st.Kept = append(st.Kept, x.o)
				st.Uncertain, st.Mine = true, there.o.Sum
			default:
				// Something else than what was read came out: it may be
				// a save made right before, and is to go back, once, over
				// the Worker's file the move put there (deleted when it
				// comes out).
				st.Save, st.Over, st.OverOwn, st.Doubt = &x.o, &m, true, true
				st.Back = false
			}
		case x.who(&m) == itself && !live:
			// Not made.
		default:
			// Neither here nor there (owner decision 28).
			switch {
			case live && from.ID != "" && x.who(&from) == itself:
				// What the path held came out as it was read, by a move
				// the Worker saw return (after a stop it is kept, as it
				// was before this function judged the live moves too).
				out()
			case x.o.ID != "":
				st.Kept = append(st.Kept, x.o)
			}
			if kind == movePlace {
				st.Staged = nil
			}
			if kind == moveGive {
				st.Save, st.Over, st.OverOwn = nil, nil, false
			}
			st.Uncertain, st.Mine = true, there.o.Sum
		}
	}
	// Durable at once where the path ended uncertain (owner decision 28:
	// the record is on the disk before anything else is done), and after
	// a stop; live, else, with the batch (commit) or the next move's
	// record (every move is recorded durably before it is made).
	if err := p.rec(at, !live || st.Uncertain); err != nil {
		there.close()
		x.close()
		return nil, nil, err
	}
	return there, x, nil
}

// undoOne undoes the change c.
func (p *placer) undoOne(c change) error {
	st := p.j.Steps[c.Path]
	if st == nil {
		return p.unmadeFor(c, nil)
	}
	if err := p.t.check("undo", c.Path); err != nil {
		return err
	}
	if st.state() == stateMoving {
		if err := p.judge(c.Path, st, false); err != nil {
			return err
		}
	}
	switch st.state() {
	case stateSave:
		return p.give(c.Path, st, nil, nil)
	case stateTaken:
		return p.untake(c, st)
	case statePlaced:
		if c.Before == absent {
			return p.withdraw(c, st)
		}
		return p.unplace(c, st)
	case stateNone, stateBack:
		// Nothing of the application is at the path: the directories the
		// Worker made for a file it did not put there, or took out
		// again before a stop, go.
		return p.unmadeFor(c, st)
	case stateWaits, stateUsers:
		// Nothing of the application is there to undo.
		return nil
	}
	return fmt.Errorf("configsync: %s: a move is still not judged", c.Path)
}

// unmadeFor is unmade for a change that was to put a file at its path
// and put none: a stop, or a refusal, after the Worker made the
// directories for it.
func (p *placer) unmadeFor(c change, st *step) error {
	if c.After == absent || len(p.j.Dirs) == 0 {
		return nil
	}
	return p.unmade(c.Path, st)
}

// uncertainNow marks the path at uncertain with what it holds now.
func (p *placer) uncertainNow(at string, st *step) error {
	now, err := p.t.at(at)
	if err != nil {
		return err
	}
	return p.uncertain(at, st, now)
}

// untake undoes a removal the Worker made: the file goes back where nothing
// came since. What goes back is what was taken out, where it is still the
// object recorded with the content recorded (verified on the very object
// moved); else the content the path held before, from the revision before.
func (p *placer) untake(c change, st *step) error {
	// The path is looked at through its proven way; a directory missing
	// there is made again only where the Worker removed it. A way that is
	// not proven concludes nothing: the file taken out stays where it is,
	// and the path waits (unproven).
	via := p.via(c.Path, st, true)
	if err := p.makeWay(c.Path, st, true); errors.Is(err, errUnproven) {
		return p.unproven(c.Path, st)
	} else if err != nil {
		return err
	}
	seen, err := p.seen(c.Path, st, true)
	if err != nil {
		return err
	}
	now := seen.o
	seen.close()
	if now.ID != "" || now.Sum != absent {
		// A file came there since: it stays.
		st.Back = true
		return p.rec(c.Path, false)
	}
	back, _, err := p.before(c, st)
	if err != nil {
		return err
	}
	if back == nil {
		// Neither what was taken out nor the content of the revision
		// before can be had now (the repository could not be read, or
		// the Control Plane asked): the undoing fails, and is tried again.
		return errors.New("the content it held before is gone")
	}
	defer back.close()
	st.Moving, st.Kind, st.From = &back.o, moveBack, &object{}
	if err := p.rec(c.Path, true); err != nil {
		return err
	}
	err = p.into(back, c.Path, via)
	switch {
	case errors.Is(err, errUnsafePath):
		// Not made, through a way that is not proven: nothing went back,
		// and nothing is said to be there (Codex R8-H2).
		st.moved()
		return p.unproven(c.Path, st)
	case errors.Is(err, fs.ErrExist):
		// A file came there in that instant: it stays.
		st.moved()
		st.Back = true
		return p.rec(c.Path, false)
	case err != nil:
		return fmt.Errorf("configsync: put back what stood at %s: %w", c.Path, err)
	}
	there, x, err := p.judged(c.Path, st, true)
	if err != nil {
		return err
	}
	defer there.close()
	defer x.close()
	return p.afterJudged(c.Path, st, false, x, there)
}

// before holds what goes back at the path of c: what the Worker took out
// of it, where that is still the object and content recorded; else a new
// file of the Worker's with the content the path held before, from the
// revision before. nil where neither is. was says that it is the one that was
// taken out: the number of the new one does not, for a file system may give it that
// of the one that is gone.
func (p *placer) before(c change, st *step) (o *pin, was bool, err error) {
	if o, err := p.taken(c, st); err != nil || o != nil {
		return o, true, err
	}
	if p.old == nil {
		return nil, false, nil
	}
	data, ok := p.old(c.Before)
	if !ok {
		return nil, false, nil
	}
	o, err = p.make(c.Path, st, data, c.Before)
	return o, false, err
}

// taken holds what the Worker took out of the path of c, where that is
// still the object and content recorded, and what the path held before; nil
// where it is not. A file that has another name (own) may be written under that
// meanwhile, and is what the path held all the same.
func (p *placer) taken(c change, st *step) (*pin, error) {
	if st.Out == nil || st.Out.Sum != c.Before {
		return nil, nil
	}
	o, err := p.pin(st.Out.Name)
	if err != nil {
		return nil, err
	}
	if o.who(st.Out) != itself && !(c.own() && o.o.ID == st.Out.ID) {
		o.close()
		return nil, nil
	}
	return o, nil
}

// undoTries bounds how often an undoing makes again, from the revision
// before, what it was to put back and found gone from the staging
// directory.
const undoTries = 3

// unplace undoes the Worker's file put at the path of c: only where the
// path still holds that very file with its content. The Worker found it
// there as it made it (Placed): anything else there now is what the user
// did since (a save, or a removal), an ordinary change of this PC, and
// stays, as it does while a save is given its place back (give).
//
// What stood at the path goes back by an exchange, and both ends are read
// at once. Where the exchange finds one of the two gone, the path is
// looked at again: the user's, if it no longer holds the Worker's file;
// else what was to go back is gone from the staging directory, and is made
// again from the revision before. An undoing that cannot have it fails,
// and its journal stays: it never ends as done with the revision's file
// left at the path.
func (p *placer) unplace(c change, st *step) error {
	if err := p.t.check("place", c.Path); err != nil {
		return err
	}
	// What the path holds is read through its proven way: only then is
	// anything else there what the user did since. A way that is not
	// proven says nothing of the Worker's file, which is not made the
	// user's by it (unproven; Codex R8-H1).
	via := p.via(c.Path, st, true)
	now, err := p.seen(c.Path, st, true)
	if err != nil {
		return err
	}
	defer now.close()
	switch now.who(st.Placed) {
	case unsure:
		return p.uncertain(c.Path, st, now.o)
	case another:
		st.User, st.Placed = &now.o, nil
		return p.rec(c.Path, false)
	}
	var back *pin
	for try := 0; ; try++ {
		var was bool
		back, was, err = p.before(c, st)
		if err != nil {
			return err
		}
		if back == nil && c.own() {
			// The file is gone from the staging directory, and what is at the path is
			// a copy of it: it waits there, and by a name of the Worker's (nameless).
			return p.uncertain(c.Path, st, now.o)
		}
		if back == nil {
			return errors.New("the content it held before is gone")
		}
		defer back.close()
		st.Moving, st.Kind, st.From = &back.o, moveBack, &now.o
		if err := p.rec(c.Path, true); err != nil {
			return err
		}
		// What stood here has its own permission bits still; a file made
		// again for it has none to go by but those of the Worker's file.
		if was {
			err = back.within(now.o)
		} else {
			err = back.like(now)
		}
		if err == nil {
			err = still(via, c.Path, now)
		}
		if err == nil {
			err = via.move(p.d, back.o.Name, c.Path, exchange)
		}
		if err == nil {
			break
		}
		st.moved()
		if rerr := p.rec(c.Path, false); rerr != nil {
			return rerr
		}
		if errors.Is(err, errUnproven) {
			return p.unproven(c.Path, st)
		}
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, errUnsafePath) && !errors.Is(err, errOther) {
			return err
		}
		again, perr := p.seen(c.Path, st, true)
		if perr != nil {
			return perr
		}
		defer again.close()
		if again.o.unread && again.who(&now.o) == unsure {
			return p.uncertain(c.Path, st, again.o)
		}
		if !same(again, now) || again.o.Sum != now.o.Sum {
			st.User, st.Placed = &again.o, nil
			return p.rec(c.Path, false)
		}
		if try == undoTries {
			return errors.New("what was to go back is gone from the staging directory each time it is made")
		}
	}
	if err := p.t.check("after", c.Path); err != nil {
		return err
	}
	there, x, err := p.judged(c.Path, st, true)
	if err != nil {
		return err
	}
	defer there.close()
	defer x.close()
	if st.Back {
		st.Placed = nil
	}
	return p.afterJudged(c.Path, st, false, x, there)
}

// withdraw undoes a file the Worker put where none was: it is taken into
// the staging directory as a removal is (takeAway), and read there; what
// replaced it in the instant before the move goes back.
func (p *placer) withdraw(c change, st *step) error {
	via := p.via(c.Path, st, true)
	now, err := p.seen(c.Path, st, true)
	if err != nil {
		return err
	}
	defer now.close()
	switch now.who(st.Placed) {
	case unsure:
		return p.uncertain(c.Path, st, now.o)
	case another:
		// What the user did since the Worker found its file there, read
		// through the proven way: an ordinary change (unplace).
		st.User, st.Placed = &now.o, nil
		return p.rec(c.Path, false)
	}
	if err := p.ensure(); err != nil {
		return err
	}
	st.Moving, st.Kind, st.From, st.To = &now.o, moveDraw, &now.o, st.fresh("held")
	if err := p.rec(c.Path, true); err != nil {
		return err
	}
	if err := p.takeAway(&prepared{c: c, st: st, now: now}, via); err != nil {
		st.moved()
		_ = p.rec(c.Path, false)
		missing := errors.Is(err, fs.ErrNotExist)
		if missing {
			err = via.vanished(c.Path)
		}
		if errors.Is(err, errUnproven) {
			return p.unproven(c.Path, st)
		}
		if errors.Is(err, errOther) || errors.Is(err, errUnsafePath) {
			// Saved by a rename since the Worker read its file there, or
			// a directory put there: what the user did since, an ordinary
			// change, as above.
			again, perr := p.seen(c.Path, st, true)
			if perr != nil {
				return perr
			}
			defer again.close()
			if again.who(st.Placed) != another {
				return errors.New("configsync: the path changed while the file put there was taken back")
			}
			st.User, st.Placed = &again.o, nil
			return p.rec(c.Path, false)
		}
		if missing && err == nil {
			st.Back = true
			return p.rec(c.Path, false)
		}
		return err
	}
	if err := p.t.check("after", c.Path); err != nil {
		return err
	}
	there, x, err := p.judged(c.Path, st, true)
	if err != nil {
		return err
	}
	defer there.close()
	defer x.close()
	if st.Back {
		st.Placed = nil
		if err := p.unmade(c.Path, st); err != nil {
			return err
		}
	}
	return p.afterJudged(c.Path, st, false, x, there)
}

// unmade is clearWay after the Worker's new file was taken out of the
// path at again: the directories the Worker made for it go, where they
// are empty. Nothing of the Worker's is at the path then, so a directory
// that is not the Worker's now only stays.
func (p *placer) unmade(at string, st *step) error {
	if err := p.clearWay(at, st, true); !errors.Is(err, errUnproven) {
		return err
	}
	return nil
}

// uncertainties are the paths that ended uncertain (owner decision 28, or
// not established after a stop), and those that wait for their way to be
// proven, with what they hold. The error is of a path that could not be
// looked at, for a reason that may pass: it is among them, and the journal
// is not to end on that (conclude).
func (p *placer) uncertainties() (map[string]conflict, error) {
	var unread error
	out := map[string]conflict{}
	for _, c := range p.j.Changes {
		st, theirs := p.j.Steps[c.Path], c.After
		if c.own() {
			theirs = absent // nothing of another side; two alike are of a look (nothingToAsk)
		}
		switch {
		case st == nil:
		case st.Uncertain:
			out[c.Path] = conflict{Base: c.Before, Mine: st.Mine, Theirs: theirs}
		case st.Doubt, st.Unproven:
			// A save found after a stop: marked, whatever came of it
			// since (J3). A path that waits for its way to be proven
			// (W4): marked while it waits. Mine is what the path holds
			// now.
			mine := unsafe
			switch now, err := p.t.at(c.Path); {
			case err == nil:
				mine = now.Sum
			case errors.Is(err, errBirthUnasked), !errors.Is(err, fs.ErrPermission):
				unread = errors.Join(unread, fmt.Errorf("configsync: look at %s: %w", c.Path, err))
			}
			out[c.Path] = conflict{Base: c.Before, Mine: mine, Theirs: theirs}
		}
	}
	return out, unread
}

// deletable are the objects of the staging directory that are known: the
// Worker's own files, and the files it took out of their path with the
// content that path held before, each by the identity and content
// recorded. They are deleted, but for those that are leaving. What is to be
// kept is none of them (keepUnsent).
func (p *placer) deletable() []object {
	var out []object
	for at, st := range p.j.Steps {
		out = append(out, st.Own...)
		if st.Staged != nil {
			out = append(out, *st.Staged)
		}
		if st.Out != nil && !slices.Contains(st.Kept, *st.Out) {
			for _, c := range p.j.Changes {
				if c.Path == at && st.Out.Sum == c.Before && c.Before != absent {
					out = append(out, *st.Out)
				}
			}
		}
	}
	return out
}

// clean empties the staging directory (ADR-037 A 5): a file goes only if
// it is, held while it is judged, an object deletable records (identity,
// content and when it was made); it is first moved to a name of its own, and deleted only
// if that name holds it. One that left a path of the scope is not deleted
// (leave). Anything else goes to the kept directory under
// the name of its path (or its own name), and is counted. It returns how
// many were kept.
func (p *placer) clean() (int, error) {
	if p.d == nil {
		return 0, p.t.sweep()
	}
	names, err := p.d.names()
	if err != nil {
		return 0, fmt.Errorf("configsync: list the staging directory: %w", err)
	}
	gone, leaving := p.deletable(), p.leaving()
	pathOf, own := map[string]string{}, map[string]bool{}
	for at, st := range p.j.Steps {
		for _, o := range st.Own {
			own[o.ID] = true
		}
		for _, list := range [][]object{st.Kept, st.Own} {
			for _, o := range list {
				pathOf[o.Name] = at
			}
		}
		for _, o := range []*object{st.Save, st.Out, st.Staged} {
			if o != nil {
				pathOf[o.Name] = at
			}
		}
	}
	kept := 0
	var first error
	for _, name := range names {
		h, err := p.pin(name)
		if err != nil {
			first = errors.Join(first, err)
			continue
		}
		at := name
		if known, ok := pathOf[name]; ok {
			at = known
		}
		mine := false
		for k := range gone {
			if h.who(&gone[k]) == itself {
				mine = true
				break
			}
		}
		if mine && leaving[h.o.ID] == "" && h.o.names > 1 && own[h.o.ID] {
			// Never at its path, and somebody gave it another name: by this one
			// the Worker knows it there (whoWaits).
			leaving[h.o.ID] = withdrawnDir
		}
		if from := leaving[h.o.ID]; mine && from != "" {
			h.close()
			if err := p.leave(name, at, from); err != nil && !errors.Is(err, fs.ErrNotExist) {
				first = errors.Join(first, err)
			}
			continue
		}
		if mine {
			err = p.unlinkHeld(h)
			h.close()
			if err == nil {
				continue
			}
			if !errors.Is(err, errNotHeld) {
				first = errors.Join(first, err)
				continue
			}
			// Another object took the name meanwhile, or this one was
			// written: it is at the guard's name now, and is kept below
			// as the path it is of.
			name = guardName
		} else {
			h.close()
		}
		if err := p.t.setAside(p.d, name, at); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			first = errors.Join(first, err)
			continue
		}
		kept++
	}
	if kept > 0 && p.t.kept != nil {
		p.t.kept(kept)
	}
	if first != nil {
		return kept, first
	}
	p.close()
	if err := p.t.removeStaging(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		// Something came in meanwhile: what is left is kept whole, in a
		// directory of the kept directory nobody else has.
		return kept, p.t.sweep()
	}
	return kept, nil
}

// guardName is the name a file of the staging directory is moved to before
// it is deleted (unlinkHeld).
const guardName = "gone"

// errNotHeld: the name did not hold the object the Worker held.
var errNotHeld = errors.New("configsync: the name holds another object")

// unlinkHeld deletes the held object h from the staging directory: its name
// is moved to the Worker's guard name (replacing nothing), and the guard
// is deleted only if it holds h; else errNotHeld, with the other object
// left at the guard name. The deletion itself names the guard (no call
// deletes by a handle): what owner decision 29, item 2, accepts for an
// object the Worker's own records identify, looked at through its handle
// right before. What the records do not identify is never deleted here:
// it is kept (clean).
func (p *placer) unlinkHeld(h *pin) error {
	if err := p.t.check("unlink", h.o.Name); err != nil {
		return err
	}
	err := p.t.moveIn(p.d, h.o.Name, guardName)
	if errors.Is(err, fs.ErrExist) {
		// A guard left by a stop, or somebody's: it is kept first.
		if err := p.t.setAside(p.d, guardName, guardName); err != nil {
			return err
		}
		err = p.t.moveIn(p.d, h.o.Name, guardName)
	}
	if err != nil {
		return err
	}
	g, err := p.pin(guardName)
	if err != nil {
		return err
	}
	defer g.close()
	if !same(g, h) || g.o.Sum != h.o.Sum {
		// Another object, or the one held written since it was judged:
		// kept.
		return errNotHeld
	}
	return p.d.unlink(guardName)
}

// sweep keeps a staging directory that the journal does not tell of,
// whole: nothing in it is known. A link or a file in its place is kept too
// (a link is not followed). Nothing is deleted. It is run under a journal
// (a placer's tree: keeping), also where a staging directory is found
// with no application to take up (tree.keepLeft).
func (t tree) sweep() error {
	if _, err := t.lstat(tmpDir); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	// Always a placer's: the name is recorded in its journal (keeping),
	// and flushed by its ending.
	_, err := t.setAsidePath(tmpDir, tmpDir)
	if err == nil {
		t.keptOne()
	}
	return err
}

// keptTries bounds the names tried for one kept file: a name is taken only
// by another kept file of the same nanosecond.
const keptTries = 64

// keptPath is where a file of the path at is kept: under a directory of its
// own in the kept directory, by the path's own name (ADR-037 A 5).
func keptPath(at string, n int) string {
	return asideDir + "/" + strconv.FormatInt(time.Now().UnixNano(), 10) + "-" + strconv.Itoa(n) + "/" + at
}

// setAside moves the entry name of the staging directory to the kept
// directory, as the path at, replacing nothing.
func (t tree) setAside(d *staging, name, at string) error {
	for n := 0; n < keptTries; n++ {
		to := keptPath(at, n)
		if err := t.makeDirs(path.Dir(to)); err != nil {
			return fmt.Errorf("configsync: make the directory of kept files: %w", err)
		}
		if t.keeping != nil {
			if err := t.keeping(to); err != nil {
				return err
			}
		}
		err := t.moveToKept(d, name, to)
		switch {
		case errors.Is(err, fs.ErrExist):
			// The kept name is taken: another one.
			continue
		case errors.Is(err, fs.ErrNotExist):
			return err
		case err != nil:
			return fmt.Errorf("configsync: keep what was left in the staging directory: %w", err)
		}
		return nil
	}
	return errors.New("configsync: keep what was left in the staging directory: no name is free")
}

// setAsidePath moves the entry from of the scope to the kept directory, as
// the path at (the staging directory, or what is in its place), replacing
// nothing, and says which name it has there.
func (t tree) setAsidePath(from, at string) (string, error) {
	for n := 0; n < keptTries; n++ {
		to := keptPath(at, n)
		if err := t.makeDirs(path.Dir(to)); err != nil {
			return "", err
		}
		if t.keeping != nil {
			if err := t.keeping(to + "/x"); err != nil {
				return "", err
			}
		}
		if err := t.renameOS(from, to, noReplace); errors.Is(err, fs.ErrExist) {
			continue
		} else if err != nil {
			return "", err
		}
		return to, nil
	}
	return "", errors.New("configsync: keep what is where the staging directory goes: no name is free")
}

// keptOne has the look's log say that one thing more was kept.
func (t tree) keptOne() {
	if t.kept != nil {
		t.kept(1)
	}
}
