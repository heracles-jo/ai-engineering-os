package configsync

import (
	"crypto/sha256"
	"encoding/hex"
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
	moveGive  = "give"  // a save of the path back into it (giveWay)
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
	// something there, and goes back in place (giveWay).
	Save *object `json:"save,omitempty"`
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
}

// fresh is a name of the staging directory for the path of st that the
// Worker has not given before: kind-<i>-<n>.
func (st *step) fresh(kind string) string {
	st.N++
	return kind + "-" + strconv.Itoa(st.I) + "-" + strconv.Itoa(st.N)
}

// moved says that the move recorded is over, made or not.
func (st *step) moved() { st.Moving, st.Kind, st.From, st.To = nil, "", nil, "" }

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
// a link or a directory on the way is not one.
func (t tree) pin(at string) (*pin, error) {
	f, err := t.openFile(at)
	if err == nil {
		return pinOf(f, "")
	}
	id, serr := t.identity(at)
	switch {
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
}

// rec writes what is known of the path at to the log; durable says the
// next step needs it on the disk first.
func (p *placer) rec(at string, durable bool) error {
	if err := p.t.check("journal", at); err != nil {
		return err
	}
	if p.log == nil {
		return nil
	}
	st := p.j.Steps[at]
	if st != nil {
		c := *st
		st = &c
	}
	if err := p.log.add(record{Path: at, Step: st}); err != nil {
		return err
	}
	if durable {
		return p.sync()
	}
	return nil
}

// sync puts the log on the disk: what was recorded is there whatever
// happens next.
func (p *placer) sync() error {
	if p.log == nil {
		return nil
	}
	if p.t.flushed != nil {
		p.t.flushed()
	}
	return p.log.sync()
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
	if p.log != nil {
		if err := p.log.add(record{Stage: d.id}); err != nil {
			return err
		}
		return p.log.sync()
	}
	return nil
}

// begin makes the staging directory of the application j, after a staging
// directory left without a journal is kept whole (nothing in it is known),
// and records it in log. j's head is written already.
func (t tree) begin(j *journal, log journalLog) (*placer, error) {
	if err := t.sweep(); err != nil {
		return nil, err
	}
	if j.Steps == nil {
		j.Steps = map[string]*step{}
	}
	p := &placer{t: t, j: j, log: log}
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
	p := &placer{t: t, j: j, log: log}
	if j.Steps == nil {
		j.Steps = map[string]*step{}
	}
	d, err := t.openStaging()
	switch {
	case errors.Is(err, errUnsafePath):
		if err := t.sweep(); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	case d != nil && j.Stage != "" && d.id == j.Stage:
		p.d = d
	case d != nil:
		d.close()
		if err := t.sweep(); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// fromVersion1 judges a journal an older Worker wrote (version 1), of an
// application that did not end, which says only what was planned. That Worker removed a file in place and
// renamed its staged file over the old one, keeping nothing: what it did
// cannot be established. A path that holds what it held before was not
// changed. One that holds neither that nor what was to be there is the
// user's. Any other (what was to be there, or nothing where something
// was) is uncertain: it may be the Worker's and may be the user's, and
// nothing of it is published or undone until the user resolves it.
func (p *placer) fromVersion1() {
	for i, c := range p.j.Changes {
		now, err := p.t.at(c.Path)
		if err != nil || now.Sum == c.Before {
			continue
		}
		if now.Sum == c.After || now.Sum == absent {
			st := p.step(c, i)
			st.Uncertain, st.Mine = true, now.Sum
		}
	}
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
	i     int
	c     change
	st    *step
	now   *pin // what the path holds (From)
	cand  *pin // what goes there
	moves bool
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
					// The directory made for it, when nothing is in it.
					p.t.removeEmpty(c.Path)
				}
				if each && ruleOf(err) == "apply.changed_meanwhile" {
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
			p.t.removeEmpty(pr.c.Path)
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
		if dir := path.Dir(c.Path); dir != "." {
			if err := p.t.makeDirs(dir); errors.Is(err, errUnsafePath) {
				return nil, refuse("apply.changed_meanwhile")
			} else if err != nil {
				return nil, fmt.Errorf("configsync: make the directory of %s: %w", c.Path, err)
			}
		}
	}
	now, err := p.t.pin(c.Path)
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
	pr := &prepared{i: i, c: c, st: st, now: now}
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
	pr.moves = true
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
	err := p.t.move(p.d, pr.cand.o.Name, at, exchange, false)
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
	there, out, err := p.ends(at, pr.cand.o.Name)
	if err != nil {
		return err
	}
	defer there.close()
	defer out.close()
	st.moved()
	st.Staged = nil
	placed := same(there, pr.cand) && there.o.Sum == pr.cand.o.Sum
	if placed {
		st.Placed = &pr.cand.o
	}
	// What came out: the path's file as it was read (held since), with
	// the content it had; else a save made at the path right before the
	// exchange, which goes back (ADR-037 A 1).
	if same(out, pr.now) && out.o.Sum == pr.c.Before {
		st.Out = &out.o
	} else if out.o.ID != "" {
		st.Save = &out.o
	}
	if !placed {
		// What the exchange put at the path is not the Worker's file as
		// it made it (owner decision 28): it stays there, marked; a save
		// that came out is kept, as nobody can tell whether it is older
		// or newer than what the path holds.
		return p.uncertain(at, st, there.o)
	}
	if err := p.rec(at, false); err != nil {
		return err
	}
	if err := p.t.check("held", at); err != nil {
		return err
	}
	if st.Save == nil {
		return nil
	}
	// A save came out: it goes back in place, over the Worker's file.
	if err := p.giveWay(at, st, out, there, true); err != nil {
		return err
	}
	return refuse("apply.changed_meanwhile")
}

// ends holds, right after a move, what the path holds and what is at the
// name of the staging directory.
func (p *placer) ends(at, name string) (there, out *pin, err error) {
	if there, err = p.t.pin(at); err != nil {
		return nil, nil, err
	}
	if out, err = p.pin(name); err != nil {
		there.close()
		return nil, nil, err
	}
	return there, out, nil
}

// giveWay puts save, a save of the path at that came out when the Worker
// moved expect there, back in place by an exchange: the latest save ends
// in place, and every earlier one is kept (ADR-037 A 1). What comes out of
// each exchange is read at once: when it is not what the Worker had put
// there, the user saved again meanwhile, and that save goes back next.
// The exchanges go on until what comes out is what the Worker put there.
func (p *placer) giveWay(at string, st *step, save, expect *pin, ours bool) error {
	cur, put := save, expect
	var held []*pin
	defer func() {
		for _, h := range held {
			h.close()
		}
	}()
	for {
		st.Save = &cur.o
		now, err := p.t.pin(at)
		if err != nil {
			return err
		}
		held = append(held, now)
		if (!same(now, put) || now.o.Sum != put.o.Sum) && !sameLink(now, put) {
			// The path holds something else than what the Worker put
			// there, or that very file written since: the user saved
			// there again, or removed it. That is the latest (a removal
			// too: the path is the user's, and no undoing touches it);
			// the save stays in the staging directory, kept.
			st.Kept = append(st.Kept, cur.o)
			st.Save = nil
			st.User = &now.o
			return p.rec(at, false)
		}
		st.Moving, st.Kind, st.From = &cur.o, moveGive, &now.o
		if err := p.rec(at, true); err != nil {
			return err
		}
		err = p.t.move(p.d, cur.o.Name, at, exchange, false)
		if err != nil {
			st.moved()
			if rerr := p.rec(at, false); rerr != nil {
				return rerr
			}
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errUnsafePath) {
				// The save or the path is gone: what is there stays,
				// and the save, if it is, is kept. Where the path no
				// longer holds what the Worker put there (the user
				// removed it, or saved there), it is the user's.
				st.Kept, st.Save = append(st.Kept, cur.o), nil
				if after, perr := p.t.pin(at); perr == nil {
					held = append(held, after)
					if (!same(after, put) || after.o.Sum != put.o.Sum) && !sameLink(after, put) {
						st.User = &after.o
					}
				}
				return p.rec(at, false)
			}
			return err
		}
		if err := p.t.check("after", at); err != nil {
			return err
		}
		there, out, err := p.ends(at, cur.o.Name)
		if err != nil {
			return err
		}
		held = append(held, there, out)
		st.moved()
		st.Save = nil
		if !same(there, cur) || there.o.Sum != cur.o.Sum {
			if same(out, now) && out.o.Sum == now.o.Sum && put == expect && ours {
				st.Own = append(st.Own, out.o)
			} else if out.o.ID != "" {
				st.Kept = append(st.Kept, out.o)
			}
			return p.uncertain(at, st, there.o)
		}
		st.User = &cur.o
		switch {
		case same(out, now) && out.o.Sum == now.o.Sum && put == expect && ours:
			// The Worker's own file came out, as it put it there.
			st.Own = append(st.Own, out.o)
			return p.rec(at, false)
		case same(out, now) && out.o.Sum == now.o.Sum:
			// The earlier save came out.
			st.Kept = append(st.Kept, out.o)
			return p.rec(at, false)
		case out.o.ID == "":
			return p.rec(at, false)
		}
		// Another save came out: it is the latest, and goes in place. The
		// record says so before anything else is done, so that a stop or
		// an error here leaves it a save that is to go back, not a file
		// nobody knows.
		if put != expect || !ours {
			st.Kept = append(st.Kept, put.o)
		}
		st.Save = &out.o
		if err := p.rec(at, false); err != nil {
			return err
		}
		if err := p.t.check("held", at); err != nil {
			return err
		}
		cur, put = out, there
	}
}

// putNew puts the staged file at its path, where nothing is, replacing
// nothing: a file made there meanwhile stays (ADR-037 A 3).
func (p *placer) putNew(pr *prepared) error {
	at, st := pr.c.Path, pr.st
	// Its directory was made when it was judged; a removal made since, of
	// the last file there, took the directory with it.
	var err error
	if dir := path.Dir(at); dir != "." {
		err = p.t.makeDirs(dir)
	}
	var put *pin
	if err == nil {
		put, err = p.into(pr.cand, at)
	}
	if err != nil {
		st.moved()
		if rerr := p.rec(at, false); rerr != nil {
			return rerr
		}
		if errors.Is(err, fs.ErrExist) || errors.Is(err, errUnsafePath) {
			return refuse("apply.changed_meanwhile")
		}
		return fmt.Errorf("configsync: put %s in place: %w", at, err)
	}
	if put != pr.cand {
		defer put.close()
	}
	if err := p.t.check("after", at); err != nil {
		return err
	}
	there, err := p.t.pin(at)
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

// into moves the held object o of the staging directory to the path at,
// replacing nothing: fs.ErrExist where something is there. Where no
// rename says so, by a hard link and the removal of o's name; where no
// link can be made either, by a new file made at the path alone and
// written with what o holds (warned: unheld). It returns the object that
// is at the path then, held: o, or, where a new file was made, that file
// (the caller closes it), with the content of o; o stays in the staging
// directory then.
func (p *placer) into(o *pin, at string) (*pin, error) {
	err := p.t.move(p.d, o.o.Name, at, noReplace, false)
	if !errors.Is(err, errNoSwap) {
		if err != nil {
			return nil, err
		}
		return o, nil
	}
	err = p.t.linkIn(p.d, o.o.Name, at)
	switch {
	case err == nil:
		p.drop(o)
		return o, nil
	case errors.Is(err, fs.ErrExist):
		return nil, fs.ErrExist
	case !p.noLinks(err, o.o.Name):
		return nil, err
	}
	p.t.placedUnheld()
	if o.f == nil {
		return nil, fmt.Errorf("configsync: %s cannot be read to be written at %s", o.o.Name, at)
	}
	f, err := p.t.copyNew(o.f, at)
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
// nothing. A file that is gone already was removed by somebody else.
func (p *placer) takeOut(pr *prepared) error {
	at, st := pr.c.Path, pr.st
	src, err := p.take(at, st.To)
	for n := 0; errors.Is(err, fs.ErrExist) && n < freshTries; n++ {
		// The name was taken in the staging directory by something that
		// is not the Worker's: another one.
		st.To = st.fresh("held")
		if rerr := p.rec(at, true); rerr != nil {
			return rerr
		}
		src, err = p.take(at, st.To)
	}
	defer src.close()
	if err != nil {
		st.moved()
		if rerr := p.rec(at, false); rerr != nil {
			return rerr
		}
		switch {
		case errors.Is(err, errUnsafePath):
			return refuse("apply.changed_meanwhile")
		case errors.Is(err, fs.ErrNotExist):
			if _, ierr := p.t.identity(at); !errors.Is(ierr, fs.ErrNotExist) {
				return fmt.Errorf("configsync: take %s away: the staging directory is gone", at)
			}
			// Removed by somebody else.
			p.t.removeEmpty(at)
			return nil
		case errors.Is(err, fs.ErrExist):
			return fmt.Errorf("configsync: take %s away: its name in the staging directory is taken", at)
		}
		return fmt.Errorf("configsync: take %s away: %w", at, err)
	}
	if err := p.t.check("after", at); err != nil {
		return err
	}
	out, err := p.pin(st.To)
	if err != nil {
		return err
	}
	defer out.close()
	st.moved()
	if (same(out, pr.now) || (same(src, pr.now) && out.o.ID != "")) && out.o.Sum == pr.c.Before {
		st.Out, st.Taken = &out.o, true
		if err := p.rec(at, false); err != nil {
			return err
		}
		if err := p.t.check("held", at); err != nil {
			return err
		}
		p.t.removeEmpty(at)
		return nil
	}
	// Saved right before it was taken: it goes back.
	st.Save = &out.o
	if err := p.rec(at, false); err != nil {
		return err
	}
	if err := p.t.check("held", at); err != nil {
		return err
	}
	if err := p.giveBack(at, st, out); err != nil {
		return err
	}
	return refuse("apply.changed_meanwhile")
}

// take moves the file at the path at to the name to of the staging
// directory, replacing nothing. Where no rename says so, by a hard link
// to it and the removal of the path's name (warned: unswapped); where no
// link can be made either, by a copy made there alone and the removal of
// the path's name (warned: unheld): it returns then, held, the file of
// the path the copy was made of (the caller closes it), else nil.
func (p *placer) take(at, to string) (*pin, error) {
	err := p.t.move(p.d, to, at, noReplace, true)
	if !errors.Is(err, errNoSwap) {
		return nil, err
	}
	p.t.placedUnswapped()
	err = p.t.linkOut(p.d, at, to)
	if err != nil && !p.noLinks(err, "") {
		return nil, err
	}
	var src *pin
	if err != nil {
		p.t.placedUnheld()
		f, err := p.t.openFile(at)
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
	}
	if err := p.t.removeFile(at); err != nil {
		src.close()
		return nil, err
	}
	return src, nil
}

// copyIn writes what src holds as the new file name of the staging
// directory, made there alone.
func (p *placer) copyIn(src *os.File, name string) error {
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return err
	}
	dst, err := p.d.create(name)
	if err != nil {
		return err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, io.LimitReader(src, configspec.MaxFileBytes+1)); err != nil {
		return err
	}
	return p.t.flush(dst)
}

// giveBack moves the save, held, back to the path at, replacing nothing:
// where something came there since, that is the latest, stays, and the
// save is kept. What lands is read back: when it is not the save, the
// path is uncertain (owner decision 28).
func (p *placer) giveBack(at string, st *step, save *pin) error {
	if dir := path.Dir(at); dir != "." {
		if err := p.t.makeDirs(dir); err != nil {
			return err
		}
	}
	st.Moving, st.Kind, st.From = &save.o, moveGive, &object{}
	if err := p.rec(at, true); err != nil {
		return err
	}
	put, err := p.into(save, at)
	st.moved()
	st.Save = nil
	switch {
	case errors.Is(err, fs.ErrExist), errors.Is(err, errUnsafePath), errors.Is(err, fs.ErrNotExist):
		st.Kept = append(st.Kept, save.o)
		return p.rec(at, false)
	case err != nil:
		st.Save = &save.o
		_ = p.rec(at, false)
		return fmt.Errorf("configsync: put back what was saved at %s: %w", at, err)
	}
	if put != save {
		// Written there as a new file: the save itself stays in the
		// staging directory, and is kept.
		defer put.close()
		st.Kept = append(st.Kept, save.o)
	}
	if err := p.t.check("after", at); err != nil {
		return err
	}
	there, err := p.t.pin(at)
	if err != nil {
		return err
	}
	defer there.close()
	if !same(there, put) || there.o.Sum != save.o.Sum {
		return p.uncertain(at, st, there.o)
	}
	st.User = &put.o
	return p.rec(at, false)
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
	if err := p.t.linkOut(p.d, at, hold); err != nil {
		switch {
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
	err := p.t.move(p.d, pr.cand.o.Name, at, plain, false)
	if err != nil {
		st.moved()
		_ = p.rec(at, false)
		return fmt.Errorf("configsync: put %s in place: %w", at, err)
	}
	there, err := p.t.pin(at)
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
	// save stays then, and the earlier one is kept).
	held.o.Sum = sum
	cur, err := p.t.pin(at)
	if err != nil {
		return err
	}
	defer cur.close()
	if !same(cur, there) {
		st.Kept = append(st.Kept, held.o)
		if cur.o.ID != "" {
			st.User = &cur.o
		}
		if err := p.rec(at, false); err != nil {
			return err
		}
		return refuse("apply.changed_meanwhile")
	}
	st.Save = &held.o
	if err := p.rec(at, true); err != nil {
		return err
	}
	if err := p.t.move(p.d, hold, at, plain, false); err != nil {
		return fmt.Errorf("configsync: put back what was saved at %s: %w", at, err)
	}
	st.Own = append(st.Own, pr.cand.o)
	st.Placed, st.Save, st.User = nil, nil, &held.o
	if err := p.rec(at, false); err != nil {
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
// reverse order, judging each path again from what is there. The staging
// directory is emptied only when every path is undone: what is in it is
// what an undoing that failed needs (ADR-037 A 6).
func (p *placer) undo() error {
	if err := p.recheck(); err != nil {
		return err
	}
	var first error
	for i := len(p.j.Changes) - 1; i >= 0; i-- {
		if err := p.undoOne(i, p.j.Changes[i]); err != nil && first == nil && ruleOf(err) != "apply.changed_meanwhile" {
			first = fmt.Errorf("configsync: put %s back: %w", p.j.Changes[i].Path, err)
		}
	}
	if first != nil {
		return first
	}
	if err := p.sync(); err != nil {
		return err
	}
	_, err := p.clean()
	return err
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
			if err := p.settle(c.Path, st); err != nil {
				return err
			}
		}
	}
	return nil
}

// settle takes up a move the journal recorded and a stop cut short (ADR-037
// A 6). Whether it was made is established only by what is at its two ends
// now, each the recorded object by identity and content; what cannot be
// established is uncertain, and nothing is published or removed for it.
func (p *placer) settle(at string, st *step) error {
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
	there, x, err := p.ends(at, name)
	if err != nil {
		return err
	}
	defer there.close()
	defer x.close()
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
		case there.o.ID == "":
			// Something else than what was read came out: put back,
			// and uncertain.
			st.Kept = append(st.Kept, x.o)
			st.Uncertain, st.Mine = true, x.o.Sum
			if err := p.rec(at, true); err != nil {
				return err
			}
			if put, err := p.into(x, at); err == nil {
				if put == x {
					st.Kept = st.Kept[:len(st.Kept)-1]
				} else {
					put.close()
				}
			}
			now, err := p.t.at(at)
			if err != nil {
				return err
			}
			st.Mine = now.Sum
		case kind == moveDraw:
			st.Kept, st.User = append(st.Kept, x.o), &there.o
		default:
			st.Kept = append(st.Kept, x.o)
			st.Uncertain, st.Mine = true, there.o.Sum
		}
	default:
		exchanged := from.ID != "" || kind == movePlace || kind == moveBack
		switch {
		case there.is(&m):
			// Made: the path holds what was moved there.
			switch kind {
			case movePlace:
				st.Staged, st.Placed = nil, &m
			case moveGive:
				st.Save, st.User = nil, &m
			case moveBack:
				st.Back = true
			}
			switch {
			case !exchanged || (from.ID == "" && x.o.ID == ""):
			case x.is(&from):
				// What came out is what the path held, as it was read.
				switch {
				case kind == movePlace:
					st.Out = &x.o
				case kind == moveGive && (st.Placed == nil || !x.is(st.Placed)):
					// A save went back over an earlier save of the user's
					// (not over the Worker's file): the earlier one is
					// kept, not deleted.
					st.Kept = append(st.Kept, x.o)
				default:
					st.Own = append(st.Own, x.o)
				}
			case x.o.ID == "":
				// Nobody can tell what came out.
				st.Uncertain, st.Mine = true, there.o.Sum
			default:
				// Something else than what was read came out: it may be
				// a save made right before, and goes back, uncertain.
				st.Uncertain, st.Mine = true, x.o.Sum
				st.Kept = append(st.Kept, x.o)
				if err := p.rec(at, true); err != nil {
					return err
				}
				if err := p.t.move(p.d, x.o.Name, at, exchange, false); err == nil {
					st.Kept = st.Kept[:len(st.Kept)-1]
					if kind == moveGive {
						// What was moved there was a save of the user's: an
						// earlier one now, and kept.
						st.Kept = append(st.Kept, m)
					} else {
						st.Own = append(st.Own, m)
					}
					st.Placed, st.User, st.Back = nil, nil, false
				}
				now, err := p.t.at(at)
				if err != nil {
					return err
				}
				st.Mine = now.Sum
			}
		case x.is(&m):
			// Not made.
		case kind == movePlace && st.From != nil && st.From.ID == "" && there.o.ID == "":
			// A new file, at neither end, and the path empty as before.
		default:
			// Neither here nor there (owner decision 28).
			if x.o.ID != "" {
				st.Kept = append(st.Kept, x.o)
			}
			if kind == movePlace {
				st.Staged = nil
			}
			st.Uncertain, st.Mine = true, there.o.Sum
		}
	}
	return p.rec(at, true)
}

// undoOne undoes the i-th change c.
func (p *placer) undoOne(i int, c change) error {
	st := p.j.Steps[c.Path]
	if st == nil {
		return nil
	}
	if err := p.t.check("undo", c.Path); err != nil {
		return err
	}
	if st.Moving != nil {
		if err := p.settle(c.Path, st); err != nil {
			return err
		}
	}
	switch {
	case st.Uncertain, st.Back, st.User != nil && st.Save == nil:
		return nil
	case st.Save != nil:
		return p.resumeGive(c.Path, st)
	case st.Taken:
		return p.untake(i, c, st)
	case st.Placed != nil && c.Before == absent:
		return p.withdraw(c, st)
	case st.Placed != nil:
		return p.unplace(c, st)
	}
	return nil
}

// resumeGive takes up a save that was to go back in place when the stop
// came: where the path still holds what the Worker put there, the save
// goes back; where it holds anything else, that is the latest and stays.
func (p *placer) resumeGive(at string, st *step) error {
	save, err := p.pin(st.Save.Name)
	if err != nil {
		return err
	}
	defer save.close()
	if !save.is(st.Save) {
		// Not the save that came out: kept, and the path stays.
		if save.o.ID != "" {
			st.Kept = append(st.Kept, save.o)
		}
		st.Save = nil
		return p.uncertainNow(at, st)
	}
	now, err := p.t.pin(at)
	if err != nil {
		return err
	}
	defer now.close()
	var ours *object
	worker := false
	switch {
	case st.User != nil:
		ours = st.User
	case st.Placed != nil:
		ours, worker = st.Placed, true
	}
	if ours == nil || !now.is(ours) {
		if now.o.ID == "" {
			return p.giveBack(at, st, save)
		}
		st.Kept, st.Save = append(st.Kept, save.o), nil
		st.User = &now.o
		return p.rec(at, false)
	}
	if err := p.giveWay(at, st, save, now, worker); err != nil {
		return err
	}
	if st.User != nil && st.User.ID == save.o.ID {
		st.Placed = nil
	}
	return nil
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
func (p *placer) untake(i int, c change, st *step) error {
	now, err := p.t.at(c.Path)
	if err != nil {
		return err
	}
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
	if dir := path.Dir(c.Path); dir != "." {
		if err := p.t.makeDirs(dir); err != nil {
			return err
		}
	}
	st.Moving, st.Kind, st.From = &back.o, moveBack, &object{}
	if err := p.rec(c.Path, true); err != nil {
		return err
	}
	put, err := p.into(back, c.Path)
	st.moved()
	switch {
	case errors.Is(err, fs.ErrExist), errors.Is(err, errUnsafePath):
		st.Back = true
		return p.rec(c.Path, false)
	case err != nil:
		_ = p.rec(c.Path, false)
		return fmt.Errorf("configsync: put back what stood at %s: %w", c.Path, err)
	}
	if put != back {
		defer put.close()
	}
	there, err := p.t.pin(c.Path)
	if err != nil {
		return err
	}
	defer there.close()
	if !same(there, put) || there.o.Sum != c.Before {
		return p.uncertain(c.Path, st, there.o)
	}
	st.Out, st.Taken, st.Back = nil, false, true
	return p.rec(c.Path, false)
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

// unplace undoes the Worker's file put at the path of c: only where the
// path still holds that very file with its content. Anything else there
// stays as it is, uncertain (owner decision 28, at the undoing).
func (p *placer) unplace(c change, st *step) error {
	if err := p.t.check("place", c.Path); err != nil {
		return err
	}
	now, err := p.t.pin(c.Path)
	if err != nil {
		return err
	}
	defer now.close()
	if !now.is(st.Placed) {
		return p.uncertain(c.Path, st, now.o)
	}
	back, err := p.before(c, st)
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
	err = p.t.move(p.d, back.o.Name, c.Path, exchange, false)
	switch {
	case errors.Is(err, errNoSwap):
		return p.backHeld(c, st, back)
	case err != nil:
		st.moved()
		_ = p.rec(c.Path, false)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errUnsafePath) {
			return nil
		}
		return err
	}
	if err := p.t.check("after", c.Path); err != nil {
		return err
	}
	there, out, err := p.ends(c.Path, back.o.Name)
	if err != nil {
		return err
	}
	defer there.close()
	defer out.close()
	st.moved()
	if !same(there, back) || there.o.Sum != c.Before {
		if same(out, now) && out.o.Sum == now.o.Sum {
			st.Own = append(st.Own, out.o)
		} else if out.o.ID != "" {
			st.Kept = append(st.Kept, out.o)
		}
		return p.uncertain(c.Path, st, there.o)
	}
	st.Back = true
	if (same(out, now) && out.o.Sum == now.o.Sum) || out.o.ID == "" {
		if out.o.ID != "" {
			st.Own = append(st.Own, out.o)
		}
		return p.rec(c.Path, false)
	}
	// Saved at the path in the moment before: the save goes back in
	// place, an ordinary change. Until it is there, the record says what
	// the Worker has at the path now (what it put back), so that after a
	// stop the save still finds its place (resumeGive).
	st.Save = &out.o
	st.Back, st.Placed = false, &there.o
	if err := p.rec(c.Path, false); err != nil {
		return err
	}
	if err := p.giveWay(c.Path, st, out, there, true); err != nil {
		return err
	}
	if st.User != nil {
		st.Placed = nil
	}
	return p.rec(c.Path, false)
}

// backHeld is unplace where nothing is exchanged: what stood there is
// renamed over the Worker's file (warned).
func (p *placer) backHeld(c change, st *step, back *pin) error {
	p.t.placedUnswapped()
	err := p.t.move(p.d, back.o.Name, c.Path, plain, false)
	st.moved()
	if err != nil {
		_ = p.rec(c.Path, false)
		return err
	}
	st.Back = true
	if st.Placed != nil {
		st.Own = append(st.Own, *st.Placed)
	}
	return p.rec(c.Path, false)
}

// withdraw undoes a file the Worker put where none was: it is taken into
// the staging directory, replacing nothing, and read there; a save that
// replaced it meanwhile goes back.
func (p *placer) withdraw(c change, st *step) error {
	now, err := p.t.pin(c.Path)
	if err != nil {
		return err
	}
	defer now.close()
	if !now.is(st.Placed) {
		return p.uncertain(c.Path, st, now.o)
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
		src, err = p.take(c.Path, st.To)
		if !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	defer func() { src.close() }()
	to := st.To
	if err != nil {
		st.moved()
		_ = p.rec(c.Path, false)
		if errors.Is(err, fs.ErrNotExist) {
			st.Back = true
			return p.rec(c.Path, false)
		}
		return err
	}
	if err := p.t.check("after", c.Path); err != nil {
		return err
	}
	out, err := p.pin(to)
	if err != nil {
		return err
	}
	defer out.close()
	st.moved()
	if (same(out, now) || (same(src, now) && out.o.ID != "")) && out.o.Sum == st.Placed.Sum {
		st.Own, st.Back = append(st.Own, out.o), true
		if err := p.rec(c.Path, false); err != nil {
			return err
		}
		p.t.removeEmpty(c.Path)
		return nil
	}
	// A save that took the place of the Worker's file right before: it
	// goes back, an ordinary change.
	st.Save = &out.o
	if err := p.rec(c.Path, false); err != nil {
		return err
	}
	return p.giveBack(c.Path, st, out)
}

// uncertainties are the paths that ended uncertain (owner decision 28, or
// not established after a stop), with what they hold.
func (p *placer) uncertainties() map[string]conflict {
	out := map[string]conflict{}
	for _, c := range p.j.Changes {
		if st := p.j.Steps[c.Path]; st != nil && st.Uncertain {
			out[c.Path] = conflict{Base: c.Before, Mine: st.Mine, Theirs: c.After}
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
	if first != nil {
		return kept, first
	}
	if kept > 0 && p.t.kept != nil {
		p.t.kept(kept)
	}
	p.close()
	if err := p.t.removeStaging(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		// Something came in meanwhile: kept whole.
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
// left at the guard name.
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

// sweep keeps a staging directory that no journal tells of, whole: nothing
// in it is known. A link or a file in its place is kept too (a link is not
// followed). Nothing is deleted.
func (t tree) sweep() error {
	if _, err := t.root.Lstat(tmpDir); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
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
		err := t.moveToKept(d, name, to)
		if errors.Is(err, errNoSwap) {
			err = t.keepByLink(d, name, to)
		}
		switch {
		case errors.Is(err, fs.ErrExist):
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
// nothing.
func (t tree) setAsidePath(from, at string) error {
	for n := 0; n < keptTries; n++ {
		to := keptPath(at, n)
		if err := t.makeDirs(path.Dir(to)); err != nil {
			return err
		}
		err := t.renameOS(from, to, noReplace)
		if errors.Is(err, errNoSwap) {
			// The kept directory is the Worker's, made just now: a name
			// is taken only by another kept entry.
			switch _, ierr := t.identity(to); {
			case ierr == nil:
				continue
			case !errors.Is(ierr, fs.ErrNotExist):
				return ierr
			}
			err = t.renameOS(from, to, plain)
		}
		switch {
		case errors.Is(err, fs.ErrExist):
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

// copyNew makes the file at of the scope, replacing nothing, with what src
// holds, durably: where nothing can be moved there without replacing what
// came meanwhile (ADR-037 A 8, warned).
//
// It returns the file made, open: the caller closes it.
func (t tree) copyNew(src *os.File, at string) (*os.File, error) {
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	dst, err := t.createFile(at)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(dst, io.LimitReader(src, configspec.MaxFileBytes+1)); err != nil {
		dst.Close()
		return nil, err
	}
	if err := t.flush(dst); err != nil {
		dst.Close()
		return nil, err
	}
	return dst, nil
}

// keepByLink is setAside where nothing is renamed without replacing: the
// entry gets the kept name by a hard link (replacing nothing), and its
// staging name is removed; where no link can be made, a copy is made at
// the kept name alone.
func (t tree) keepByLink(d *staging, name, to string) error {
	err := t.linkIn(d, name, to)
	if err == nil {
		return d.unlink(name)
	}
	if errors.Is(err, fs.ErrExist) || errors.Is(err, fs.ErrNotExist) {
		return err
	}
	src, oerr := d.open(name)
	if oerr != nil {
		return err
	}
	defer src.Close()
	made, err := t.copyNew(src, to)
	if err != nil {
		return err
	}
	made.Close()
	return d.unlink(name)
}
