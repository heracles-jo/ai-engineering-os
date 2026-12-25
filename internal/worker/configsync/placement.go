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
	"strconv"
	"syscall"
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
// directory, its identity, and the SHA-256 of what it held when it was
// read: absent where nothing is, unsafe where it is no plain file, or more
// than a file of a revision may be.
type object struct {
	Name string `json:"name,omitempty"`
	ID   string `json:"id,omitempty"`
	Sum  string `json:"sum,omitempty"`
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
	// Doubt says a save was found after a stop, where the Worker held
	// nothing: it goes back as any save does, and the path is marked, as
	// nobody saw it come out (ADR-037 A 6; the owner's question Q-A is
	// about this row). It is in the journal, durably, before the save is
	// moved (judge records it so after a stop), and it is never cleared
	// (J3): a further stop finds it in the journal, and the ending marks
	// every path whose step says so (uncertainties).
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

// pinOf holds f, which is name, and reads what it is.
func pinOf(f *os.File, name string) (*pin, error) {
	id, err := identityOf(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return &pin{f: f, o: object{Name: name, ID: id, Sum: unsafe}}, nil
	}
	sum, err := sumOf(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	return &pin{f: f, o: object{Name: name, ID: id, Sum: sum}}, nil
}

// pin holds what is at the path at of the scope, not following a link:
// nothing (absent) where nothing is; unsafe, held by nothing, where it is
// a link or a directory on the way is not one. Where t proves the way
// (through) and it is not proven, errUnproven.
func (t tree) pin(at string) (*pin, error) {
	f, err := t.openFile(at)
	if err == nil {
		return pinOf(f, "")
	}
	id, serr := t.identity(at)
	switch {
	case errors.Is(err, errUnproven), errors.Is(serr, errUnproven):
		// Read through a way that is not proven (through): nothing is
		// said of the path (ADR-037 W2).
		return nil, errUnproven
	case errors.Is(serr, fs.ErrNotExist):
		return &pin{}, nil
	case errors.Is(serr, errUnsafePath):
		return &pin{o: object{Sum: unsafe}}, nil
	case serr != nil:
		return nil, serr
	}
	return &pin{o: object{ID: id, Sum: unsafe}}, nil
}

// pin holds what is at name of the staging directory.
func (p *placer) pin(name string) (*pin, error) {
	if p.d == nil {
		return &pin{o: object{Name: name}}, nil
	}
	f, err := p.d.open(name)
	if err == nil {
		return pinOf(f, name)
	}
	id, _, serr := p.d.identity(name)
	switch {
	case errors.Is(serr, fs.ErrNotExist):
		return &pin{o: object{Name: name}}, nil
	case serr != nil:
		return nil, serr
	}
	// A link, or something the Worker may not read.
	return &pin{o: object{Name: name, ID: id, Sum: unsafe}}, nil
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

// is says whether h is the object o recorded: the same identity and the
// same content. Of an object not held since, that is all there is to
// know: another object may have its identity, and then has its content.
func (h *pin) is(o *object) bool {
	return o != nil && h.o.ID != "" && h.o.ID == o.ID && h.o.Sum == o.Sum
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
	if err := p.t.sweep(); err != nil {
		return nil, err
	}
	if err := p.ensure(); err != nil {
		p.close()
		return nil, err
	}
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

// fromVersion1 judges a journal an older Worker wrote (version 1), of an
// application that did not end, which says only what was planned. That Worker removed a file in place and
// renamed its staged file over the old one, keeping nothing: what it did
// cannot be established. A path that holds what it held before was not
// changed. One that holds neither that nor what was to be there is the
// user's. Any other (what was to be there, or nothing where something
// was) is uncertain: it may be the Worker's and may be the user's, and
// nothing of it is published or undone until the user resolves it. A path
// that cannot be looked at is an error: the journal stays until it can.
func (p *placer) fromVersion1() error {
	for i, c := range p.j.Changes {
		now, err := p.t.at(c.Path)
		if err != nil {
			return fmt.Errorf("configsync: look at %s: %w", c.Path, err)
		}
		if now.Sum == c.Before {
			continue
		}
		if now.Sum == c.After || now.Sum == absent {
			st := p.step(c, i)
			st.Uncertain, st.Mine = true, now.Sum
		}
	}
	return nil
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
// yet.
func (p *placer) stage(changes []change, content func(sha256 string) ([]byte, bool)) error {
	if err := p.ensure(); err != nil {
		return err
	}
	var open []*os.File
	done := func() error {
		var err error
		if len(open) > 0 && !p.t.unsynced {
			err = p.t.flushAll(open)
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
		data, ok := content(c.After)
		if !ok {
			done()
			return fmt.Errorf("configsync: no content for %s", c.Path)
		}
		f, err := p.d.create(strconv.Itoa(i))
		if err != nil {
			done()
			return fmt.Errorf("configsync: stage %s: %w", c.Path, err)
		}
		open = append(open, f)
		id, err := identityOf(f)
		if err != nil {
			done()
			return err
		}
		o := object{Name: strconv.Itoa(i), ID: id, Sum: c.After}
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

// make writes data, which is sum, as a new file of the staging directory
// for the path of st, under a fresh name: made by the Worker alone and
// recorded (Own) before anything is written into it. It is held.
func (p *placer) make(at string, st *step, data []byte, sum string) (*pin, error) {
	if err := p.ensure(); err != nil {
		return nil, err
	}
	var f *os.File
	var name string
	var err error
	for range freshTries {
		name = st.fresh("undo")
		if f, err = p.d.create(name); !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	id, err := identityOf(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	o := object{Name: name, ID: id, Sum: sum}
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

// commit makes the changes. The paths are judged and their moves recorded
// a batch at a time, with one durable write of the journal for the batch,
// then each is made. Where any change cannot be made the application
// stops, and the moves recorded and not made are recorded as not made;
// with each, every change that can be is made and the others are left
// (put).
func (p *placer) commit(changes []change) error { return p.commitAll(changes, false) }

func (p *placer) commitAll(changes []change, each bool) error {
	var first error
	for start := 0; start < len(changes); start += stageBatch {
		batch := changes[start:min(start+stageBatch, len(changes))]
		var ready []*prepared
		release := func() {
			for _, pr := range ready {
				pr.close()
			}
		}
		var stop error
		for k, c := range batch {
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
		for n, pr := range ready {
			err := p.finish(pr)
			pr.close()
			if err == nil {
				continue
			}
			if each && ruleOf(err) == "apply.changed_meanwhile" {
				first = errors.Join(first, err)
				continue
			}
			err = errors.Join(err, p.cancel(ready[n+1:]))
			for _, rest := range ready[n+1:] {
				rest.close()
			}
			return err
		}
	}
	if first != nil {
		return refuse("apply.changed_meanwhile")
	}
	return nil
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
// (apply.failed). The move is recorded, not yet durable.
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
	ways, err := p.looked(c.Path)
	if err != nil {
		return nil, refuse("apply.changed_meanwhile")
	}
	st.Ways = ways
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
		if !cand.is(st.Staged) {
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

// replace puts the staged file at its path by an exchange (ADR-037 A 1),
// and reads at once what the path holds and what came out, each held.
func (p *placer) replace(pr *prepared) error {
	at, st := pr.c.Path, pr.st
	err := p.via(at, st, false).move(p.d, pr.cand.o.Name, at, exchange, false)
	switch {
	case errors.Is(err, errNoSwap):
		p.t.placedUnswapped()
		return p.placeHeld(pr)
	case err != nil:
		st.moved()
		if rerr := p.rec(at, false); rerr != nil {
			return rerr
		}
		switch {
		case errors.Is(err, errUnproven):
			return p.unproven(at, st)
		case errors.Is(err, errUnsafePath):
			return refuse("apply.changed_meanwhile")
		case errors.Is(err, fs.ErrNotExist):
			// The file or the staged file is gone: which, the next look
			// says; nothing was moved.
			if gone, _ := p.pin(pr.cand.o.Name); gone != nil {
				defer gone.close()
				if !same(gone, pr.cand) {
					return errStaging
				}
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
	if !x.is(st.Save) {
		// Not the object judged (a copy's save: recorded, not held).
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

// correctTries bounds the moves one correction makes: each after the first
// is made only because the user saved once more in the instant before.
const correctTries = 64

// give is the one way a save of the path at that came out of it goes
// back in place (ADR-037 A 1), whoever finds it: an application, its
// undoing, a command, or the recovery after a stop. What it does is in the
// journal before it is done, and it is taken up from the journal alone:
// st.Save is the save, st.Over what the Worker left at the path when the
// save came out.
//
// The path is looked at, held. Where it no longer holds Over, the user did
// something there later (saved again, or removed the file): that is the
// latest and stays, and the save is kept. Else the move is recorded,
// durably, and made: an exchange, or, over nothing, a move that replaces
// nothing. Both ends are read at once. The save must be at the path:
// else the path is uncertain (owner decision 28). What came out is Over
// as it was left (the Worker's own file: deleted; an earlier save: kept),
// or nothing, or another object: a save made right before this move,
// which is the latest and goes back next, over the save that just went
// in. So it goes on until nothing more comes out.
//
// save and over are the two objects where the caller holds them (it saw
// the save come out); nil after a stop: each is then the object recorded
// only by identity and content, and a save that is not is kept, the path
// left as it is, uncertain. A save found after a stop (st.Doubt) goes back
// in the same way; its mark is not made here (uncertainties).
func (p *placer) give(at string, st *step, save, over *pin) error {
	var held []*pin
	defer func() {
		for _, h := range held {
			h.close()
		}
	}()
	for range correctTries {
		if st.Save == nil {
			return nil
		}
		if save == nil {
			s, err := p.pin(st.Save.Name)
			if err != nil {
				return err
			}
			held = append(held, s)
			if !s.is(st.Save) {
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
		held = append(held, now)
		if !overIs(st.Over, now, over) {
			// The user's later action: a save, or a removal. The path is
			// the user's, and no undoing touches it.
			st.Kept = append(st.Kept, save.o)
			st.Save, st.Over, st.OverOwn = nil, nil, false
			st.User, st.Placed = &now.o, nil
			return p.rec(at, false)
		}
		nothing := now.o.ID == "" && now.o.Sum == absent
		// The save goes back to its path through its proven way; a
		// directory missing there is made only where the Worker removed
		// it (makeWay).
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
		put := save
		if nothing {
			put, err = p.into(save, at, via)
		} else if err = via.move(p.d, save.o.Name, at, exchange, false); errors.Is(err, errNoSwap) {
			err = p.giveHeld(at, st, save, now, via)
		}
		if err != nil {
			st.moved()
			if rerr := p.rec(at, false); rerr != nil {
				return rerr
			}
			if errors.Is(err, errUnproven) {
				// Not made: the save is still to go back.
				return p.unproven(at, st)
			}
			if errors.Is(err, fs.ErrExist) || errors.Is(err, fs.ErrNotExist) || errors.Is(err, errUnsafePath) {
				// The path or the save changed in that instant: both are
				// looked at again.
				save = nil
				continue
			}
			return fmt.Errorf("configsync: put back what was saved at %s: %w", at, err)
		}
		if err := p.t.check("after", at); err != nil {
			return err
		}
		if put != save {
			// Written there as a new file (no rename, no link: ADR-037 A
			// 8): the save itself stays in the staging directory, and is
			// kept; what was made is judged by what was written.
			held = append(held, put)
			there, err := p.seen(at, st, true)
			if err != nil {
				return err
			}
			held = append(held, there)
			st.moved()
			st.Save, st.Over, st.OverOwn = nil, nil, false
			st.Kept = append(st.Kept, save.o)
			if !same(there, put) || there.o.Sum != save.o.Sum {
				return p.uncertain(at, st, there.o)
			}
			st.User, st.Placed = &save.o, nil
			return p.rec(at, false)
		}
		// What the move did is judged as after a stop (judge), with the
		// save and what the path held still held (held).
		there, x, err := p.judged(at, st, true)
		if err != nil {
			return err
		}
		held = append(held, there, x)
		if st.Uncertain {
			return refuse("apply.changed_meanwhile")
		}
		if st.Save == nil {
			return nil
		}
		// Another save came out: a save made right before this move. It
		// is recorded as the next to go back (judge), and goes back next,
		// as the object held.
		if err := p.t.check("held", at); err != nil {
			return err
		}
		save, over = x, there
	}
	return fmt.Errorf("configsync: %s is saved again each time a save is put back", at)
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
	return now.is(o)
}

// giveHeld is the move of give where nothing is exchanged (ADR-037 A 8,
// the limit owner decision 27 accepted): an earlier save at the path gets
// a second name in the staging directory first (kept), and the save is
// renamed over the path. A save made at the path between the look and the
// rename is replaced: the window that is accepted, and warned.
func (p *placer) giveHeld(at string, st *step, save, now *pin, via tree) error {
	p.t.placedUnswapped()
	if !st.OverOwn && now.o.ID != "" {
		hold := st.fresh("held")
		if err := via.linkOut(p.d, at, hold); err != nil {
			if errors.Is(err, errUnproven) {
				return err
			}
			if !p.noLinks(err, "") {
				return err
			}
			p.t.placedUnheld()
			if now.f == nil {
				return fmt.Errorf("configsync: %s cannot be read to be kept", at)
			}
			if err := p.copyIn(now.f, hold); err != nil {
				return err
			}
		}
		h, err := p.pin(hold)
		if err != nil {
			return err
		}
		st.Kept = append(st.Kept, h.o)
		h.close()
	}
	return via.move(p.d, save.o.Name, at, plain, false)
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
	var put *pin
	if err == nil {
		put, err = p.into(pr.cand, at, via)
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
	if put != pr.cand {
		// Written there as a new file (no rename, no link: ADR-037 A 8):
		// judged as before, by what was made.
		defer put.close()
		if err := p.t.check("after", at); err != nil {
			return err
		}
		there, err := p.seen(at, st, false)
		if err != nil {
			return err
		}
		defer there.close()
		st.moved()
		st.Staged = nil
		if !same(there, put) || there.o.Sum != pr.cand.o.Sum {
			return p.uncertain(at, st, there.o)
		}
		st.Placed = &put.o
		if err := p.rec(at, false); err != nil {
			return err
		}
		return p.t.check("held", at)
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
// replacing nothing: fs.ErrExist where something is there. Where no
// rename says so, by a hard link and the removal of o's name; where no
// link can be made either, by a new file made at the path alone and
// written with what o holds (warned: unheld). It returns the object that
// is at the path then, held: o, or, where a new file was made, that file
// (the caller closes it), with the content of o; o stays in the staging
// directory then. Every way of it goes through via, the proven way of the
// path, or is not made (errUnproven).
func (p *placer) into(o *pin, at string, via tree) (*pin, error) {
	err := via.move(p.d, o.o.Name, at, noReplace, false)
	if !errors.Is(err, errNoSwap) {
		if err != nil {
			return nil, err
		}
		return o, nil
	}
	err = via.linkIn(p.d, o.o.Name, at)
	switch {
	case err == nil:
		p.drop(o)
		return o, nil
	case errors.Is(err, fs.ErrExist):
		return nil, fs.ErrExist
	case errors.Is(err, errUnproven) || !p.noLinks(err, o.o.Name):
		return nil, err
	}
	p.t.placedUnheld()
	if o.f == nil {
		return nil, fmt.Errorf("configsync: %s cannot be read to be written at %s", o.o.Name, at)
	}
	f, err := via.copyNew(o.f, at, false)
	if err != nil {
		return nil, err
	}
	made, err := pinOf(f, "")
	if err != nil {
		return nil, err
	}
	if made.o.Sum != o.o.Sum {
		// Not written as it was read: what is there stays, and is judged
		// by the caller's look at the path.
		made.o.Sum = unsafe
	}
	return made, nil
}

// drop removes the name of the held object o in the staging directory, if
// it still names o (the guarded unlink of clean).
func (p *placer) drop(o *pin) {
	_ = p.unlinkHeld(o)
}

// noLinks says whether err, which making a hard link returned, says that
// this file system makes none (FAT, exFAT, some network file systems):
// not supported, or across devices; or refused, when a link to own, a
// file the Worker made in the staging directory, is refused too. A refusal
// for one file only, a limit of links, or an error of the disk is not: the
// application is refused then, and tried again at its time.
func (p *placer) noLinks(err error, own string) bool {
	switch {
	case errors.Is(err, errors.ErrUnsupported), errors.Is(err, syscall.EXDEV):
		return true
	case !errors.Is(err, fs.ErrPermission) || own == "" || p.d == nil:
		return false
	}
	perr := p.t.check("link", tmpDir+"/probe")
	if perr == nil {
		if perr = p.d.link(own, "probe"); perr == nil {
			_ = p.d.unlink("probe")
			return false
		}
	}
	return errors.Is(perr, fs.ErrPermission) || errors.Is(perr, errors.ErrUnsupported)
}

// takeOut removes the file at the path (ADR-037 A 4): it is moved into the
// staging directory in one step, replacing nothing, and read there at
// once. One that is not the file the Worker read, with the content it
// read, is a save made right before: it goes back in place, replacing
// nothing (give). A file that is gone already, in the directory the
// Worker knows, was removed by somebody else; where a directory on the
// way is not the one the Worker knows, nothing is moved and the
// application is refused (unproven). Where nothing is at the name the
// file was moved to, nobody can tell what was taken out: the path is
// uncertain, as it is after a stop (settle).
func (p *placer) takeOut(pr *prepared) error {
	at, st := pr.c.Path, pr.st
	via := p.via(at, st, false)
	src, err := p.take(at, st.To, via)
	for n := 0; errors.Is(err, fs.ErrExist) && n < freshTries; n++ {
		// The name was taken in the staging directory by something that
		// is not the Worker's: another one.
		st.To = st.fresh("held")
		if rerr := p.rec(at, true); rerr != nil {
			return rerr
		}
		src, err = p.take(at, st.To, via)
	}
	defer src.close()
	if err != nil {
		st.moved()
		if rerr := p.rec(at, false); rerr != nil {
			return rerr
		}
		switch {
		case errors.Is(err, errUnproven):
			return p.unproven(at, st)
		case errors.Is(err, errUnsafePath):
			return refuse("apply.changed_meanwhile")
		case errors.Is(err, errNotHeld):
			// Saved again while it was copied out (no rename, no link).
			return refuse("apply.changed_meanwhile")
		case errors.Is(err, fs.ErrNotExist):
			// The file is gone from its directory, which is the one the
			// Worker knows (the move went through its proven way).
			if _, ierr := via.identity(at); errors.Is(ierr, errUnproven) {
				return p.unproven(at, st)
			} else if !errors.Is(ierr, fs.ErrNotExist) {
				return fmt.Errorf("configsync: take %s away: the staging directory is gone", at)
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
	if src != nil {
		// Copied out (no rename, no link: ADR-037 A 8): what is at the
		// name is a copy of the file the Worker held (src), not it.
		out, err := p.pin(st.To)
		if err != nil {
			return err
		}
		defer out.close()
		st.moved()
		if same(src, pr.now) && out.o.ID != "" && out.o.Sum == pr.c.Before {
			st.Out, st.Taken = &out.o, true
			if err := p.rec(at, false); err != nil {
				return err
			}
			if err := p.t.check("held", at); err != nil {
				return err
			}
			return p.cleared(at, st)
		}
		if out.o.ID == "" {
			return p.uncertainNow(at, st)
		}
		st.Save, st.Over, st.OverOwn = &out.o, &object{}, false
		if err := p.rec(at, false); err != nil {
			return err
		}
		return p.afterJudged(at, st, true, out, nil)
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
	err := p.clearWay(at, st, false)
	if errors.Is(err, errUnproven) {
		return p.unproven(at, st)
	}
	return err
}

// take moves the file at the path at to the name to of the staging
// directory, replacing nothing. Where no rename says so, by a hard link
// to it and the removal of the path's name (warned: unswapped); where no
// link can be made either, by a copy made there alone and the removal of
// the path's name (warned: unheld): it returns then, held, the file of
// the path the copy was made of (the caller closes it), else nil. Every
// way of it goes through via, the proven way of the path.
func (p *placer) take(at, to string, via tree) (*pin, error) {
	err := via.move(p.d, to, at, noReplace, true)
	if !errors.Is(err, errNoSwap) {
		return nil, err
	}
	p.t.placedUnswapped()
	err = via.linkOut(p.d, at, to)
	if err != nil && (errors.Is(err, errUnproven) || !p.noLinks(err, "")) {
		return nil, err
	}
	var src *pin
	if err != nil {
		p.t.placedUnheld()
		f, err := via.openFile(at)
		if err != nil {
			return nil, pathErr(err)
		}
		if src, err = pinOf(f, ""); err != nil {
			return nil, err
		}
		if err := p.copyIn(src.f, to); err != nil {
			src.close()
			return nil, err
		}
		// The name goes only while it names the file that was copied:
		// one saved there since is not removed (errNotHeld).
		if id, err := via.identity(at); err != nil || id != src.o.ID {
			src.close()
			if err == nil {
				err = errNotHeld
			}
			return nil, err
		}
	}
	if err := via.removeFile(at); err != nil {
		src.close()
		return nil, err
	}
	return src, nil
}

// copyIn writes what src holds as the new file name of the staging
// directory, made there alone: all of it, whatever its size (it may be a
// save of the user's, or an object nobody knows). A copy that is not as
// long as src is an error, and src is left as it is.
func (p *placer) copyIn(src *os.File, name string) error {
	dst, err := p.d.create(name)
	if err != nil {
		return err
	}
	defer dst.Close()
	if err := copyWhole(dst, src); err != nil {
		return err
	}
	return p.t.flush(dst)
}

// copyWhole writes all of what src holds to dst, and fails where what was
// written is not as long as src is when the writing ends.
func copyWhole(dst, src *os.File) error {
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return err
	}
	n, err := io.Copy(dst, src)
	if err != nil {
		return err
	}
	info, err := src.Stat()
	if err != nil {
		return err
	}
	if info.Size() != n {
		return fmt.Errorf("configsync: %s changed while it was copied", src.Name())
	}
	return nil
}

// placeHeld is replace where nothing is exchanged (ADR-037 A 8, the limit
// owner decision 27 accepted): the file at the path is held by a hard link
// in the staging directory, and the staged file is renamed over it; what
// was held is read then. A save that landed in it is put back unless the
// path was saved again since. A rename save made between the hold and the
// rename is replaced: the window that is accepted, and warned.
func (p *placer) placeHeld(pr *prepared) error {
	at, st := pr.c.Path, pr.st
	hold := st.fresh("held")
	var held *pin
	via := p.via(at, st, false)
	if err := via.linkOut(p.d, at, hold); err != nil {
		switch {
		case errors.Is(err, errUnproven):
			st.moved()
			_ = p.rec(at, false)
			return p.unproven(at, st)
		case errors.Is(err, fs.ErrNotExist):
			st.moved()
			_ = p.rec(at, false)
			return refuse("apply.changed_meanwhile")
		case p.noLinks(err, pr.cand.o.Name):
			p.t.placedUnheld()
		default:
			st.moved()
			_ = p.rec(at, false)
			return fmt.Errorf("configsync: hold %s while it is replaced: %w", at, err)
		}
	} else {
		h, err := p.pin(hold)
		if err != nil {
			return err
		}
		held = h
		defer held.close()
		if !same(held, pr.now) {
			// Saved since it was read: nothing is placed, and the hold
			// is only a second name of the save (kept).
			st.moved()
			st.Kept = append(st.Kept, held.o)
			_ = p.rec(at, false)
			return refuse("apply.changed_meanwhile")
		}
	}
	err := via.move(p.d, pr.cand.o.Name, at, plain, false)
	if err != nil {
		st.moved()
		_ = p.rec(at, false)
		if errors.Is(err, errUnproven) {
			return p.unproven(at, st)
		}
		if errors.Is(err, errUnsafePath) {
			return refuse("apply.changed_meanwhile")
		}
		return fmt.Errorf("configsync: put %s in place: %w", at, err)
	}
	there, err := p.seen(at, st, false)
	if err != nil {
		return err
	}
	defer there.close()
	st.moved()
	st.Staged = nil
	if !same(there, pr.cand) || there.o.Sum != pr.cand.o.Sum {
		if held != nil {
			st.Kept = append(st.Kept, held.o)
		}
		return p.uncertain(at, st, there.o)
	}
	st.Placed = &pr.cand.o
	if err := p.rec(at, false); err != nil || held == nil {
		return err
	}
	if err := p.t.check("held", at); err != nil {
		return err
	}
	sum, err := held.sum()
	if err != nil {
		return err
	}
	if sum == pr.c.Before {
		o := held.o
		st.Out = &o
		return p.rec(at, false)
	}
	// Written in place since it was read: that save goes back over the
	// Worker's file, unless the path was saved again since (the latest
	// save stays then, and the earlier one is kept): give.
	held.o.Sum = sum
	st.Save, st.Over, st.OverOwn = &held.o, &pr.cand.o, true
	if err := p.rec(at, true); err != nil {
		return err
	}
	if err := p.give(at, st, held, there); err != nil {
		return err
	}
	return refuse("apply.changed_meanwhile")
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
// ended uncertain is marked in the record l of dir (ADR-037 A 2), so that
// nothing below can leave such a path unmarked; then, only where nothing
// is left to do (left is what the caller could not do, unfinished what
// the journal still tells of), the staging directory is emptied and the
// journal goes. Where anything is left, both stay (*errJournalStays).
// seam says the test seam is asked after the mark.
func (t tree) conclude(p *placer, dir string, l *ledger, left error, seam bool) error {
	if err := p.sync(); err != nil {
		return &errJournalStays{errors.Join(left, err)}
	}
	u := p.uncertainties()
	if len(u) > 0 && l == nil {
		// The caller holds no record that is the disk's: the journal is
		// taken up from the disk, and marked there.
		return &errJournalStays{errors.Join(left, errors.New("configsync: a path ended uncertain in a run that holds no record"))}
	}
	retired := p.retire(l)
	if err := p.t.markUncertain(u, l, dir); err != nil {
		return errors.Join(left, err)
	} else if retired && len(u) == 0 {
		if err := l.save(dir); err != nil {
			return errors.Join(left, err)
		}
	}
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

// settleAll takes up every move a stop cut short.
func (p *placer) settleAll() error {
	for _, c := range p.j.Changes {
		if st := p.j.Steps[c.Path]; st != nil && st.Moving != nil {
			if err := p.judge(c.Path, st, false); err != nil {
				return err
			}
		}
	}
	return nil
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
// live says the move's call returned: it was made. Three rows differ by
// it, each as the code before this function had them (the rows that wait
// for the owner's answer to Q-A are kept as they are, in this one place):
// what came out of an exchange that is not what the path held is a save
// that goes back and is an ordinary change when the Worker saw it come
// out, and is marked when it is found after a stop (Doubt); nothing at the
// staging name after an exchange is nothing that came out, live, and is
// uncertain after a stop; a move found not made cannot be after a call
// that returned, and is uncertain live. (A new file at neither end, the
// path empty as before, is uncertain: the row of the recovery that said
// otherwise read the move's From after it was cleared, and never
// matched.)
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
	st.moved()
	switch kind {
	case moveTake, moveDraw:
		switch {
		case x.is(&from):
			// Made.
			if kind == moveTake {
				st.Out, st.Taken = &x.o, true
			} else {
				st.Own, st.Back = append(st.Own, x.o), true
			}
		case there.is(&from):
			// Not made: anything at the name is not the Worker's.
			if x.o.ID != "" {
				st.Kept = append(st.Kept, x.o)
			}
		case x.o.ID == "" && there.o.ID == "" && kind == moveDraw:
			// The Worker's new file is gone from both: the path is as it
			// was before, whoever removed it.
			st.Back = true
		case x.o.ID == "" && kind == moveDraw:
			// Something the Worker did not put there: the user's.
			st.User = &there.o
		case x.o.ID == "":
			// Nothing at either end: nobody can tell whether the Worker
			// took the file away (Codex H1).
			st.Uncertain, st.Mine = true, there.o.Sum
		case there.o.ID == "" && there.o.Sum == absent:
			// Something else than what was read came out, and nothing
			// is at the path: it goes back there.
			st.Save, st.Over, st.OverOwn, st.Doubt = &x.o, &object{}, false, st.Doubt || !live
			if kind == moveDraw {
				st.Placed = nil
			}
		case kind == moveDraw || live:
			// Something else came out, and the path holds what the user
			// put there since: that is the latest.
			st.Kept, st.User, st.Placed = append(st.Kept, x.o), &there.o, nil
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
				st.Out = &x.o
			case kind == moveGive && !own:
				st.Kept = append(st.Kept, x.o)
			default:
				st.Own = append(st.Own, x.o)
			}
		}
		switch {
		case there.is(&m):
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
			case x.is(&from):
				out()
			case x.o.ID == "" && live:
				// Nothing came out that is there to judge.
			case x.o.ID == "":
				// Nobody can tell what came out.
				st.Uncertain, st.Mine = true, there.o.Sum
			default:
				// Something else than what was read came out: it may be
				// a save made right before, and is to go back over what
				// the move put there: the Worker's file (deleted when it
				// comes out) or, where a save was given its place back, a
				// save of the user's that is the earlier one now (kept).
				st.Save, st.Over, st.OverOwn, st.Doubt = &x.o, &m, kind != moveGive, st.Doubt || !live
				st.Back = false
			}
		case x.is(&m) && !live:
			// Not made.
		default:
			// Neither here nor there (owner decision 28).
			switch {
			case live && from.ID != "" && x.is(&from):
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
	back, err := p.before(c, st)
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
	put, err := p.into(back, c.Path, via)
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
	if put != back {
		// Written there as a new file (ADR-037 A 8): judged by what was
		// written.
		defer put.close()
		there, err := p.seen(c.Path, st, true)
		if err != nil {
			return err
		}
		defer there.close()
		st.moved()
		if !same(there, put) || there.o.Sum != c.Before {
			return p.uncertain(c.Path, st, there.o)
		}
		st.Out, st.Taken, st.Back = nil, false, true
		return p.rec(c.Path, false)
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
// revision before. nil where neither is.
func (p *placer) before(c change, st *step) (*pin, error) {
	if st.Out != nil && st.Out.Sum == c.Before {
		o, err := p.pin(st.Out.Name)
		if err != nil {
			return nil, err
		}
		if o.is(st.Out) {
			return o, nil
		}
		o.close()
	}
	if p.old == nil {
		return nil, nil
	}
	data, ok := p.old(c.Before)
	if !ok {
		return nil, nil
	}
	return p.make(c.Path, st, data, c.Before)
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
	if !now.is(st.Placed) {
		st.User, st.Placed = &now.o, nil
		return p.rec(c.Path, false)
	}
	var back *pin
	for try := 0; ; try++ {
		back, err = p.before(c, st)
		if err != nil {
			return err
		}
		if back == nil {
			return errors.New("the content it held before is gone")
		}
		defer back.close()
		st.Moving, st.Kind, st.From = &back.o, moveBack, &now.o
		if err := p.rec(c.Path, true); err != nil {
			return err
		}
		err = via.move(p.d, back.o.Name, c.Path, exchange, false)
		if errors.Is(err, errNoSwap) {
			return p.backHeld(c, st, back, via)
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
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, errUnsafePath) {
			return err
		}
		again, perr := p.seen(c.Path, st, true)
		if perr != nil {
			return perr
		}
		defer again.close()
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

// backHeld is unplace where nothing is exchanged: what stood there is
// renamed over the Worker's file (warned), and what the path holds then is
// read back as after an exchange: where it is not the object the Worker
// held, with the content the path held before, the path is uncertain
// (owner decision 28).
func (p *placer) backHeld(c change, st *step, back *pin, via tree) error {
	p.t.placedUnswapped()
	err := via.move(p.d, back.o.Name, c.Path, plain, false)
	if err != nil {
		st.moved()
		_ = p.rec(c.Path, false)
		if errors.Is(err, errUnproven) {
			return p.unproven(c.Path, st)
		}
		return err
	}
	there, err := p.seen(c.Path, st, true)
	if err != nil {
		return err
	}
	defer there.close()
	st.moved()
	if !same(there, back) || there.o.Sum != c.Before {
		return p.uncertain(c.Path, st, there.o)
	}
	st.Back = true
	if st.Placed != nil {
		st.Own = append(st.Own, *st.Placed)
	}
	st.Placed = nil
	return p.rec(c.Path, false)
}

// withdraw undoes a file the Worker put where none was: it is taken into
// the staging directory, replacing nothing, and read there; a save that
// replaced it meanwhile goes back.
func (p *placer) withdraw(c change, st *step) error {
	via := p.via(c.Path, st, true)
	now, err := p.seen(c.Path, st, true)
	if err != nil {
		return err
	}
	defer now.close()
	if !now.is(st.Placed) {
		// What the user did since the Worker found its file there, read
		// through the proven way: an ordinary change (unplace).
		st.User, st.Placed = &now.o, nil
		return p.rec(c.Path, false)
	}
	if err := p.ensure(); err != nil {
		return err
	}
	var src *pin
	for range freshTries {
		st.Moving, st.Kind, st.From, st.To = &now.o, moveDraw, &now.o, st.fresh("undo")
		if err := p.rec(c.Path, true); err != nil {
			return err
		}
		src.close()
		src, err = p.take(c.Path, st.To, via)
		if !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	defer func() { src.close() }()
	to := st.To
	if err != nil {
		st.moved()
		_ = p.rec(c.Path, false)
		if errors.Is(err, errUnproven) {
			return p.unproven(c.Path, st)
		}
		if errors.Is(err, fs.ErrNotExist) {
			st.Back = true
			return p.rec(c.Path, false)
		}
		return err
	}
	if err := p.t.check("after", c.Path); err != nil {
		return err
	}
	if src != nil {
		// Copied out (no rename, no link: ADR-037 A 8): what is at the
		// name is a copy of the file the Worker held (src).
		out, err := p.pin(to)
		if err != nil {
			return err
		}
		defer out.close()
		st.moved()
		if same(src, now) && out.o.ID != "" && out.o.Sum == st.Placed.Sum {
			st.Own, st.Back = append(st.Own, out.o), true
			if err := p.rec(c.Path, false); err != nil {
				return err
			}
			return p.unmade(c.Path, st)
		}
		if out.o.ID == "" {
			h, err := p.seen(c.Path, st, true)
			if err != nil {
				return err
			}
			there := h.o
			h.close()
			st.Placed = nil
			if there.ID == "" && there.Sum == absent {
				st.Back = true
			} else {
				st.User = &there
			}
			return p.rec(c.Path, false)
		}
		st.Placed = nil
		st.Save, st.Over, st.OverOwn = &out.o, &object{}, false
		if err := p.rec(c.Path, false); err != nil {
			return err
		}
		return p.afterJudged(c.Path, st, false, out, nil)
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
// not established after a stop), with what they hold.
func (p *placer) uncertainties() map[string]conflict {
	out := map[string]conflict{}
	for _, c := range p.j.Changes {
		st := p.j.Steps[c.Path]
		switch {
		case st == nil:
		case st.Uncertain:
			out[c.Path] = conflict{Base: c.Before, Mine: st.Mine, Theirs: c.After}
		case st.Doubt, st.Unproven:
			// A save found after a stop: marked, whatever came of it
			// since (J3). A path that waits for its way to be proven
			// (W4): marked while it waits. Mine is what the path holds
			// now.
			mine := unsafe
			if now, err := p.t.at(c.Path); err == nil {
				mine = now.Sum
			}
			out[c.Path] = conflict{Base: c.Before, Mine: mine, Theirs: c.After}
		}
	}
	return out
}

// deletable are the objects of the staging directory the Worker may
// delete: its own files, and the files it took out of their path with the
// content that path held before, each by the identity and content
// recorded.
func (p *placer) deletable() []object {
	var out []object
	for at, st := range p.j.Steps {
		out = append(out, st.Own...)
		if st.Staged != nil {
			out = append(out, *st.Staged)
		}
		if st.Out != nil {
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
// it is, held while it is judged, an object deletable records (identity
// and content); it is first moved to a name of its own, and deleted only
// if that name holds it. Anything else goes to the kept directory under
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
	gone := p.deletable()
	pathOf := map[string]string{}
	for at, st := range p.j.Steps {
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
		if p.ownDir(h) {
			// A directory of the Worker's own on its way in or out,
			// left by a stop: it goes when it is empty.
			h.close()
			if p.d.rmdir(name) == nil {
				continue
			}
			if h, err = p.pin(name); err != nil {
				first = errors.Join(first, err)
				continue
			}
		}
		mine := false
		for k := range gone {
			if h.is(&gone[k]) {
				mine = true
				break
			}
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
			// Another object took the name meanwhile: it is kept below
			// under the name the guard gave it.
			name = guardName
		} else {
			h.close()
		}
		at := name
		if known, ok := pathOf[name]; ok {
			at = known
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
	if first != nil && !errors.Is(first, errors.ErrUnsupported) && !errors.Is(first, errNoSwap) {
		return kept, first
	}
	p.close()
	if err := p.t.removeStaging(); first != nil || (err != nil && !errors.Is(err, fs.ErrNotExist)) {
		// Something came in meanwhile, or this file system has no way to
		// move one entry without replacing: what is left is kept whole,
		// in a directory of the kept directory nobody else has.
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
// left at the guard name. Where the file system has no rename that
// replaces nothing and makes no hard link, there is no guard: the name is
// deleted when it is seen to name h, with the content recorded, right
// before (unlinkSeen).
func (p *placer) unlinkHeld(h *pin) error {
	if err := p.t.check("unlink", h.o.Name); err != nil {
		return err
	}
	err := p.t.moveIn(p.d, h.o.Name, guardName)
	if errors.Is(err, errors.ErrUnsupported) || errors.Is(err, errNoSwap) || errors.Is(err, fs.ErrPermission) {
		return p.unlinkSeen(h)
	}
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

// unlinkSeen deletes the name of the held object h in the staging
// directory when the name is seen to hold h still, with the content
// recorded: what is left where nothing in the staging directory can be
// renamed without replacing and no hard link is made (FAT, exFAT, some
// network file systems).
func (p *placer) unlinkSeen(h *pin) error {
	id, _, err := p.d.identity(h.o.Name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	sum, err := h.sum()
	if err != nil {
		return err
	}
	if h.f == nil || id != h.o.ID || sum != h.o.Sum {
		return errNotHeld
	}
	return p.d.unlink(h.o.Name)
}

// sweep keeps a staging directory that the journal does not tell of,
// whole: nothing in it is known. A link or a file in its place is kept too
// (a link is not followed). Nothing is deleted. It is run under a journal
// (a placer's tree: keeping), also where a staging directory is found
// with no application to take up (tree.keepLeft).
func (t tree) sweep() error {
	if _, err := t.root.Lstat(tmpDir); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	// Always a placer's: the name is recorded in its journal (keeping),
	// and flushed by its ending.
	return t.setAsidePath(tmpDir, tmpDir)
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
// directory, as the path at, replacing nothing. Where no rename says so,
// by a hard link and the removal of the name; where no link can be made
// either, by a copy made there alone.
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
		if errors.Is(err, errNoSwap) {
			err = t.keepByLink(d, name, to)
		}
		switch {
		case errors.Is(err, fs.ErrExist), errors.Is(err, errNotHeld):
			// The kept name is taken; or the entry is another object than
			// the one that was kept: that one is kept next.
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
// nothing: by a rename that says so, where the system has one. Where it
// has none, the entry goes into a directory of the kept directory that the
// Worker made just now and alone (keptAlone): a file or a link by a hard
// link, which replaces nothing, and the removal of its name; a directory,
// or a file where no link is made, by a rename, which there can replace
// only what somebody put into that new directory in the same instant.
func (t tree) setAsidePath(from, at string) error {
	for n := 0; n < keptTries; n++ {
		to := keptPath(at, n)
		if err := t.makeDirs(path.Dir(to)); err != nil {
			return err
		}
		if t.keeping != nil {
			if err := t.keeping(to + "/x"); err != nil {
				return err
			}
		}
		err := t.renameOS(from, to, noReplace)
		if errors.Is(err, errNoSwap) {
			// The directory made for it is not one made alone.
			t.removeEmpty(to)
			if to, err = t.keptAlone(at, n); err == nil && t.keeping != nil {
				err = t.keeping(to + "/x")
			}
			if err == nil {
				err = t.asideUnswapped(from, to, at)
			}
		}
		switch {
		case errors.Is(err, fs.ErrExist), errors.Is(err, errNotHeld):
			continue
		case err != nil:
			return err
		}
		if t.kept != nil {
			t.kept(1)
		}
		return nil
	}
	return errors.New("configsync: keep what is where the staging directory goes: no name is free")
}

// keptAlone makes a directory of the kept directory for the path at that
// was not there (fs.ErrExist where it was), and returns the name in it
// the entry is kept as.
func (t tree) keptAlone(at string, n int) (string, error) {
	own := asideDir + "/" + strconv.FormatInt(time.Now().UnixNano(), 10) + "-" + strconv.Itoa(n)
	if err := t.makeDirs(asideDir); err != nil {
		return "", err
	}
	if err := t.makeDirAlone(own); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return "", fs.ErrExist
		}
		return "", err
	}
	to := own + "/" + at
	if err := t.makeDirs(path.Dir(to)); err != nil {
		return "", err
	}
	return to, nil
}

// asideUnswapped is setAsidePath where no rename replaces nothing.
func (t tree) asideUnswapped(from, to, at string) error {
	if err := t.check("aside", to); err != nil {
		return err
	}
	info, err := t.root.Lstat(from)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		before, err := t.identity(from)
		if err != nil {
			return err
		}
		switch err := t.link(from, to, at); {
		case err == nil:
			// Its name goes only while it names what was linked.
			if now, err := t.identity(from); err != nil || now != before {
				return errNotHeld
			}
			return t.removeFile(from)
		case errors.Is(err, fs.ErrExist):
			return fs.ErrExist
		case !errors.Is(err, errors.ErrUnsupported) && !errors.Is(err, syscall.EXDEV) && !errors.Is(err, fs.ErrPermission):
			return err
		}
	}
	return t.renameOS(from, to, plain)
}

// copyNew makes the file at of the scope, replacing nothing, with what src
// holds, durably: where nothing can be moved there without replacing what
// came meanwhile (ADR-037 A 8, warned). whole says all of src is written,
// whatever its size (what is kept: it may be anything); else no more than
// a file of a revision may hold, and one byte, which the caller's reading
// of the file made then tells (what is placed).
//
// It returns the file made, open: the caller closes it.
func (t tree) copyNew(src *os.File, at string, whole bool) (*os.File, error) {
	dst, err := t.createFile(at)
	if err != nil {
		return nil, err
	}
	if whole {
		err = copyWhole(dst, src)
	} else if _, err = src.Seek(0, io.SeekStart); err == nil {
		_, err = io.Copy(dst, io.LimitReader(src, configspec.MaxFileBytes+1))
	}
	if err == nil {
		err = t.flush(dst)
	}
	if err != nil {
		dst.Close()
		return nil, err
	}
	return dst, nil
}

// keepByLink is setAside where nothing is renamed without replacing: the
// entry gets the kept name by a hard link (replacing nothing); where no
// link can be made, a copy of all of it is made at the kept name alone.
// Its name in the staging directory is removed only while it names the
// object that was linked or copied: another one there now is not removed
// (errNotHeld: it is kept next, under a name of its own), and an entry
// that was not copied whole stays where it is.
func (t tree) keepByLink(d *staging, name, to string) error {
	before, _, err := d.identity(name)
	if err != nil {
		return err
	}
	err = t.linkIn(d, name, to)
	if errors.Is(err, fs.ErrExist) || errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err != nil {
		src, oerr := d.open(name)
		if oerr != nil {
			return err
		}
		defer src.Close()
		if before, err = identityOf(src); err != nil {
			return err
		}
		made, err := t.copyNew(src, to, true)
		if err != nil {
			return err
		}
		made.Close()
	}
	if err := t.check("kept", to); err != nil {
		return err
	}
	switch now, _, err := d.identity(name); {
	case errors.Is(err, fs.ErrNotExist):
		// Gone meanwhile: what was kept is kept.
		return nil
	case err != nil:
		return err
	case now != before:
		return errNotHeld
	}
	return d.unlink(name)
}
