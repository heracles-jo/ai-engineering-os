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
	"strings"
	"syscall"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// Placement (ADR-037 A). One way to put a file at a path, used by an
// application, by its undoing and by the recovery after a stop. Nothing
// is inferred from a name, from a digest known somewhere in the
// application, or from a plan:
//
//   - what is judged at a path is only that path's content before
//     (Before) and to be (After);
//   - the Worker owns a file of the staging directory only once it made
//     it there alone (an exclusive creation that succeeded), and knows it
//     by its identity and content;
//   - what the Worker takes out of a path, and what it puts there, is in
//     the journal, with its identity, before it can be replaced again;
//   - the Worker deletes only its own file with its own content, or a
//     file whose content is that path's Before or After; everything else
//     ends in place or in the kept directory, under that path's name.

// object is a file (or anything else) by its name in the staging
// directory, its identity, and the SHA-256 of what it held when it was
// read: absent where nothing is, unsafe where it is no plain file, or
// more than a file of a revision may be.
type object struct {
	Name string `json:"name,omitempty"`
	ID   string `json:"id,omitempty"`
	Sum  string `json:"sum,omitempty"`
}

// What a move recorded before it is made is (step.Moving): after a stop,
// the staging directory says whether it was made.
const (
	movePlace = "place" // the Worker's staged file into the path
	moveGive  = "give"  // a save of the path back into it (giveWay)
	moveBack  = "back"  // what stood at the path back into it (undo)
	moveTake  = "take"  // the path's file into the staging directory
	moveDraw  = "draw"  // the Worker's file out of the path again (withdraw)
)

// step is what the journal says the Worker did at one path of an
// application, written before what it says can be undone by anybody
// else.
type step struct {
	// I is the change's place in the application: it names the files
	// of the staging directory that are of this path.
	I int `json:"i"`
	// Staged is the file the Worker made for the path, while it is in
	// the staging directory.
	Staged *object `json:"staged,omitempty"`
	// Moving is a move about to be made, of the kind Kind; From is what
	// the path held right before an exchange (what comes out of it).
	Moving *object `json:"moving,omitempty"`
	Kind   string  `json:"kind,omitempty"`
	From   *object `json:"from,omitempty"`
	// Placed is the Worker's own file put at the path.
	Placed *object `json:"placed,omitempty"`
	// Out is what the Worker took out of the path, in the staging
	// directory; Taken says it took the path's file away (a removal).
	Out   *object `json:"out,omitempty"`
	Taken bool    `json:"taken,omitempty"`
	// Last is a save of the path the Worker put back in place, giving way
	// to it (giveWay).
	Last *object `json:"last,omitempty"`
	// Kept are saves of the path held under a second name in the staging
	// directory before they could be replaced again.
	Kept []object `json:"kept,omitempty"`
	// Back says the path holds again what it held before.
	Back bool `json:"back,omitempty"`
	// Conflict says that the path did not hold the Worker's file with its
	// content after it was put there (owner decision 28): what it holds,
	// Mine, stays.
	Conflict bool   `json:"conflict,omitempty"`
	Mine     string `json:"mine,omitempty"`
	// N counts the names the undoing gave in the staging directory.
	N int `json:"n,omitempty"`
}

// fresh is a name of the staging directory for the path of st that the
// Worker has not given before: kind-<i>-<n>.
func (st *step) fresh(kind string) string {
	st.N++
	return kind + "-" + strconv.Itoa(st.I) + "-" + strconv.Itoa(st.N)
}

// ensure makes the staging directory where there is none (an undoing
// after it was removed).
func (p *placer) ensure() error {
	if p.d != nil {
		return nil
	}
	d, err := p.t.makeStaging()
	if err != nil {
		return fmt.Errorf("configsync: make the staging directory: %w", err)
	}
	p.d, p.j.Stage = d, d.id
	return nil
}

// placer places the changes of one application, keeping its journal.
type placer struct {
	t    tree
	d    *staging
	j    *journal
	save func(*journal) error
	// old returns the content a file held before, by SHA-256, where
	// nothing of it is left to put back (undo).
	old func(sum string) ([]byte, bool)
}

// begin makes the staging directory of the application j, after a
// staging directory left without a journal is emptied (nothing in it is
// known: it is kept), and writes j.
func (t tree) begin(j *journal, save func(*journal) error) (*placer, error) {
	if err := t.sweep(); err != nil {
		return nil, err
	}
	d, err := t.makeStaging()
	if err != nil {
		return nil, fmt.Errorf("configsync: make the staging directory: %w", err)
	}
	p := &placer{t: t, d: d, j: j, save: save}
	j.Stage = d.id
	if err := p.note(""); err != nil {
		d.close()
		return nil, err
	}
	return p, nil
}

// resume takes up the application j after a stop: its staging
// directory, if it is the one the Worker made (else none: what is in the
// other is not the Worker's).
func (t tree) resume(j *journal, save func(*journal) error) (*placer, error) {
	p := &placer{t: t, j: j, save: save}
	d, err := t.openStaging()
	switch {
	case errors.Is(err, errUnsafePath):
		// Something that is no directory is in its place: not the
		// Worker's. A link is removed (not followed), anything else
		// kept.
		if err := t.sweep(); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	case d != nil && (j.Stage == "" || d.id == j.Stage):
		// (A journal of version 1 has no identity of it.)
		p.d = d
	case d != nil:
		// Another directory than the one the Worker made: nothing in it
		// is the Worker's, and all of it is kept.
		d.close()
		if err := t.sweep(); err != nil {
			return nil, err
		}
	}
	if j.Steps == nil {
		j.Steps = map[string]*step{}
	}
	if j.Version == 1 {
		if err := p.fromVersion1(); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// fromVersion1 reads what a journal of version 1 did not say from its
// staging directory: a file at <i> that does not hold what was staged came
// out of the path of change i when the staged one went in; one at
// held-<i> was taken out of it.
func (p *placer) fromVersion1() error {
	if p.d == nil {
		return nil
	}
	for i, c := range p.j.Changes {
		st := p.step(c, i)
		now, err := p.t.at(c.Path)
		if err != nil {
			return err
		}
		staged, err := p.held(strconv.Itoa(i))
		if err != nil {
			return err
		}
		hold, err := p.held("held-" + strconv.Itoa(i))
		if err != nil {
			return err
		}
		switch {
		case hold.ID != "" && c.After == absent:
			st.Out, st.Taken = &hold, true
		case hold.ID != "":
			st.Out = &hold
			if now.Sum == c.After {
				st.Placed = &object{ID: now.ID, Sum: now.Sum}
			}
		case staged.ID != "" && staged.Sum != c.After:
			st.Out = &staged
			if now.Sum == c.After {
				st.Placed = &object{ID: now.ID, Sum: now.Sum}
			}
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

func (p *placer) note(at string) error {
	if err := p.t.check("journal", at); err != nil {
		return err
	}
	if p.save == nil {
		return nil
	}
	return p.save(p.j)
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

// objectOf is what f is: its identity, and its content where it is a
// plain file.
func objectOf(f *os.File, name string) (object, error) {
	id, err := identityOf(f)
	if err != nil {
		return object{}, err
	}
	info, err := f.Stat()
	if err != nil {
		return object{}, err
	}
	if !info.Mode().IsRegular() {
		return object{Name: name, ID: id, Sum: unsafe}, nil
	}
	sum, err := sumOf(f)
	if err != nil {
		return object{}, err
	}
	return object{Name: name, ID: id, Sum: sum}, nil
}

// held is what is at name of the staging directory now.
func (p *placer) held(name string) (object, error) {
	if p.d == nil {
		return object{Name: name}, nil
	}
	f, err := p.d.open(name)
	if err != nil {
		id, _, serr := p.d.identity(name)
		switch {
		case errors.Is(serr, fs.ErrNotExist):
			return object{Name: name}, nil
		case serr != nil:
			return object{}, serr
		}
		// A link, or something the Worker may not read.
		return object{Name: name, ID: id, Sum: unsafe}, nil
	}
	defer f.Close()
	return objectOf(f, name)
}

// at is what is at the path p of the scope now, not following a link.
func (t tree) at(p string) (object, error) {
	f, err := t.openFile(p)
	if err != nil {
		id, serr := t.identity(p)
		switch {
		case errors.Is(serr, fs.ErrNotExist):
			return object{}, nil
		case errors.Is(serr, errUnsafePath):
			return object{Sum: unsafe}, nil
		case serr != nil:
			return object{}, serr
		}
		return object{ID: id, Sum: unsafe}, nil
	}
	defer f.Close()
	return objectOf(f, "")
}

// errStaging: a file of the staging directory is not what the Worker made
// there. Nothing was placed with it (apply.failed).
var errStaging = errors.New("configsync: what was staged is no longer what the Worker wrote")

// verify says whether o is at its name of the staging directory as the
// Worker knows it: that very file (its identity), holding that content.
// It is asked right before o is moved (owner decision 28: the narrowest
// window there is).
func (p *placer) verify(o object) error {
	now, err := p.held(o.Name)
	if err != nil {
		return err
	}
	if now.ID != o.ID || now.Sum != o.Sum {
		return errStaging
	}
	return nil
}

// make writes data, which is sum, as a new file name of the staging
// directory for the change c: made by the Worker alone (an exclusive
// creation that succeeded) and recorded with its identity before
// anything is written into it. A name that is taken is not the Worker's.
func (p *placer) make(c change, i int, name string, data []byte, sum string) (object, error) {
	if err := p.ensure(); err != nil {
		return object{}, err
	}
	f, err := p.d.create(name)
	if err != nil {
		return object{}, fmt.Errorf("configsync: stage %s: %w", c.Path, err)
	}
	defer f.Close()
	id, err := identityOf(f)
	if err != nil {
		return object{}, err
	}
	o := object{Name: name, ID: id, Sum: sum}
	st := p.step(c, i)
	st.Staged = &o
	if err := p.note(c.Path); err != nil {
		return object{}, err
	}
	_, err = f.Write(data)
	if err == nil {
		err = p.t.flush(f)
	}
	if err != nil {
		return object{}, fmt.Errorf("configsync: stage %s: %w", c.Path, err)
	}
	if got, err := sumOf(f); err != nil || got != sum {
		return object{}, fmt.Errorf("configsync: %s was not staged as it was sent", c.Path)
	}
	return o, nil
}

// stage writes the new content of every change into the staging
// directory. Nothing of the revision is in place yet.
func (p *placer) stage(changes []change, content func(sha256 string) ([]byte, bool)) error {
	for i, c := range changes {
		if c.After == absent {
			continue
		}
		if err := p.t.check("stage", c.Path); err != nil {
			return err
		}
		data, ok := content(c.After)
		if !ok {
			return fmt.Errorf("configsync: no content for %s", c.Path)
		}
		if _, err := p.make(c, i, strconv.Itoa(i), data, c.After); err != nil {
			return err
		}
	}
	return nil
}

// commit makes the changes in order, and stops at the first that cannot
// be made.
func (p *placer) commit(changes []change) error {
	for i, c := range changes {
		if err := p.commitOne(i, c); err != nil {
			return err
		}
	}
	return nil
}

// commitOne makes the i-th change c: the path is looked at again first,
// and refused (apply.changed_meanwhile) when it is not what c says it was
// before.
func (p *placer) commitOne(i int, c change) error {
	if err := p.t.check("commit", c.Path); err != nil {
		return err
	}
	if c.After != absent {
		if dir := path.Dir(c.Path); dir != "." {
			if err := p.t.makeDirs(dir); errors.Is(err, errUnsafePath) {
				return refuse("apply.changed_meanwhile")
			} else if err != nil {
				return fmt.Errorf("configsync: make the directory of %s: %w", c.Path, err)
			}
		}
	}
	now, err := p.t.look(c.Path)
	if err != nil {
		return fmt.Errorf("configsync: look at %s: %w", c.Path, err)
	}
	if now != c.Before {
		return refuse("apply.changed_meanwhile")
	}
	p.t.writes(c.Path)
	if err := p.t.check("place", c.Path); err != nil {
		return err
	}
	switch {
	case c.After == absent:
		return p.takeOut(i, c)
	case c.Before == absent:
		return p.putNew(i, c)
	}
	return p.replace(i, c)
}

// moving records the move of kind of o before it is made.
func (p *placer) moving(at string, st *step, o object, kind string) error {
	st.Moving, st.Kind, st.From = &o, kind, nil
	return p.note(at)
}

// moved records that the move recorded is over (made or not).
func (st *step) moved() { st.Moving, st.Kind, st.From = nil, "", nil }

// exchange puts cand, a file of the staging directory, at path in one
// step (kind says why), and returns what came out of path, now at
// cand.Name. cand is verified right before.
func (p *placer) exchange(at string, st *step, cand object, kind string) (object, error) {
	if err := p.moving(at, st, cand, kind); err != nil {
		return object{}, err
	}
	if err := p.t.check("swap", at); err != nil {
		return object{}, err
	}
	if err := p.verify(cand); err != nil {
		st.moved()
		_ = p.note(at)
		return object{}, err
	}
	if err := p.t.check("exchange", at); err != nil {
		return object{}, err
	}
	// What the path holds right before the move, by its identity: what
	// is at cand.Name after it is what came out of the path only when it
	// is that.
	pre, err := p.t.at(at)
	if err != nil {
		return object{}, err
	}
	st.From = &object{ID: pre.ID, Sum: pre.Sum}
	if err := p.note(at); err != nil {
		return object{}, err
	}
	if err := p.t.move(p.d, cand.Name, at, exchange, false); err != nil {
		st.moved()
		if nerr := p.note(at); nerr != nil {
			return object{}, nerr
		}
		if errors.Is(err, fs.ErrNotExist) {
			if gone, _ := p.held(cand.Name); gone.ID != cand.ID {
				return object{}, errStaging
			}
		}
		return object{}, err
	}
	if kind == movePlace {
		if err := p.t.check("held", at); err != nil {
			return object{}, err
		}
	}
	out, err := p.held(cand.Name)
	if err != nil {
		return object{}, err
	}
	st.moved()
	st.Out = &out
	there, err := p.t.at(at)
	if err != nil {
		return object{}, err
	}
	moved := &object{ID: cand.ID, Sum: cand.Sum}
	if there.ID == cand.ID && there.Sum == cand.Sum && (kind == moveGive || out.ID == pre.ID) {
		return out, nil
	}
	// The path does not hold what the Worker verified and moved there,
	// or what is at cand.Name is not what came out of the path (in a
	// give-way, what comes out is whatever was saved last): owner
	// decision 28. What the path holds stays, a conflict; what is at
	// cand.Name is kept.
	switch kind {
	case movePlace:
		st.Staged, st.Placed = nil, moved
	case moveGive:
		st.Last = moved
	case moveBack:
		st.Back, st.Last = true, moved
	}
	return out, p.uncertain(at, st, there)
}

// replace puts the staged file of c at its path, where the file c.Before
// is, by an exchange (ADR-037 A 1).
func (p *placer) replace(i int, c change) error {
	st := p.step(c, i)
	cand := *st.Staged
	out, err := p.exchange(c.Path, st, cand, movePlace)
	switch {
	case errors.Is(err, errNoSwap):
		p.t.placedUnswapped()
		return p.placeHeld(i, c, st)
	case errors.Is(err, errUnsafePath), errors.Is(err, fs.ErrNotExist):
		// A directory on the way is no directory now, or the file was
		// removed meanwhile: that stays.
		return refuse("apply.changed_meanwhile")
	case err != nil:
		return err
	}
	st.Staged, st.Placed = nil, &object{ID: cand.ID, Sum: cand.Sum}
	if err := p.note(c.Path); err != nil {
		return err
	}
	if out.Sum != c.Before {
		// Saved before the exchange: that save goes back in place.
		if err := p.giveWay(c.Path, st); err != nil {
			return err
		}
		if err := p.landed(c.Path, st); err != nil {
			return err
		}
		return refuse("apply.changed_meanwhile")
	}
	return p.readback(c.Path, st)
}

// readback looks at the path after the Worker put its file there: it is
// that file, with that content, or the rule of owner decision 28 holds
// (uncertain).
func (p *placer) readback(at string, st *step) error {
	if err := p.t.check("readback", at); err != nil {
		return err
	}
	now, err := p.t.at(at)
	if err != nil {
		return fmt.Errorf("configsync: %s does not read back: %w", at, err)
	}
	if now.ID == st.Placed.ID && now.Sum == st.Placed.Sum {
		return nil
	}
	return p.uncertain(at, st, now)
}

// uncertain is owner decision 28 (2026-12-24): after the Worker put its
// file at a path, the path does not hold that file with the content the
// Worker verified. A save made there at once and a staged file changed
// right before cannot be told apart. What the path holds stays where it
// is: the Worker does not overwrite it or remove it, does not record it
// as the revision's, and does not publish it: the path is a conflict (in
// the owner's own scope; in the shared one it is drift, which is never
// published) until the user resolves it. The application is changed
// meanwhile, and undone everywhere else.
func (p *placer) uncertain(at string, st *step, now object) error {
	st.Conflict, st.Mine = true, now.Sum
	if err := p.note(at); err != nil {
		return err
	}
	return refuse("apply.changed_meanwhile")
}

// giveWay is what follows when st.Out, which came out of the path at, is
// not what was there before: a save made at the path. The latest save
// ends in place, and every earlier one is kept (ADR-037 A 1). Each is
// kept under a second name in the staging directory before it is put
// where another save can replace it. Whatever comes out of the next
// exchange that is not what the Worker last put there came after that,
// and is the latest: the exchanges go on until what comes out is.
func (p *placer) giveWay(at string, st *step) error {
	last := *st.Placed
	if st.Last != nil {
		last = *st.Last
	}
	for {
		c := *st.Out
		if c.Sum == absent {
			return nil
		}
		if err := p.keep(at, st, c); err != nil {
			return err
		}
		out, err := p.exchange(at, st, c, moveGive)
		switch {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
			// What the Worker put there is gone: that stays, and so
			// does the save, kept.
			return nil
		case err != nil:
			return err
		}
		st.Last = &object{ID: c.ID, Sum: c.Sum}
		if err := p.note(at); err != nil {
			return err
		}
		if out.ID == last.ID && out.Sum == last.Sum {
			return nil
		}
		last = *st.Last
	}
}

// keep holds the save o of the path at under a second name in the
// staging directory, and records it: a link where the file system makes
// one, else a copy of what it holds.
func (p *placer) keep(at string, st *step, o object) error {
	name := "keep-" + strconv.Itoa(st.I) + "-" + strconv.Itoa(len(st.Kept))
	err := p.d.link(o.Name, name)
	if err != nil && o.Sum != unsafe && o.Sum != absent {
		err = p.copyIn(o, name)
	}
	if err != nil {
		if o.Sum == unsafe {
			// A directory: no save replaces it.
			return nil
		}
		return fmt.Errorf("configsync: keep a save of %s: %w", at, err)
	}
	got, err := p.held(name)
	if err != nil {
		return err
	}
	st.Kept = append(st.Kept, got)
	return p.note(at)
}

// copyIn writes what o holds as the new file name.
func (p *placer) copyIn(o object, name string) error {
	src, err := p.d.open(o.Name)
	if err != nil {
		return err
	}
	defer src.Close()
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

// putNew puts the staged file of c at its path, where nothing is,
// replacing nothing: a file made there meanwhile stays.
func (p *placer) putNew(i int, c change) error {
	st := p.step(c, i)
	cand := *st.Staged
	if err := p.moving(c.Path, st, cand, movePlace); err != nil {
		return err
	}
	if err := p.t.check("swap", c.Path); err != nil {
		return err
	}
	if err := p.verify(cand); err != nil {
		st.moved()
		_ = p.note(c.Path)
		return err
	}
	if err := p.t.check("exchange", c.Path); err != nil {
		return err
	}
	err := p.into(cand, c.Path)
	st.moved()
	switch {
	case errors.Is(err, fs.ErrExist), errors.Is(err, errUnsafePath):
		if nerr := p.note(c.Path); nerr != nil {
			return nerr
		}
		return refuse("apply.changed_meanwhile")
	case err != nil:
		_ = p.note(c.Path)
		return fmt.Errorf("configsync: put %s in place: %w", c.Path, err)
	}
	st.Staged, st.Placed = nil, &object{ID: cand.ID, Sum: cand.Sum}
	if err := p.note(c.Path); err != nil {
		return err
	}
	if err := p.t.check("held", c.Path); err != nil {
		return err
	}
	return p.readback(c.Path, st)
}

// into moves o of the staging directory to the path at, replacing
// nothing: fs.ErrExist where something is there. Where no rename says so,
// by a hard link and the removal of o's name; where no link can be made
// either, by a rename after a look (warned: unheld).
func (p *placer) into(o object, at string) error {
	err := p.t.move(p.d, o.Name, at, noReplace, false)
	if !errors.Is(err, errNoSwap) {
		return err
	}
	err = p.t.linkIn(p.d, o.Name, at)
	switch {
	case err == nil:
		if now, _, ierr := p.d.identity(o.Name); ierr == nil && now == o.ID {
			_ = p.d.unlink(o.Name)
		}
		return nil
	case errors.Is(err, fs.ErrExist):
		return fs.ErrExist
	case !p.noLinks(err, o.Name):
		return err
	}
	p.t.placedUnheld()
	if _, err := p.t.identity(at); !errors.Is(err, fs.ErrNotExist) {
		return fs.ErrExist
	}
	return p.t.move(p.d, o.Name, at, plain, false)
}

// noLinks says whether err, which making a hard link returned, says that
// this file system makes none (FAT, exFAT, some network file systems):
// not supported, or across devices; or refused, when a link to own, a
// file the Worker made in the staging directory, is refused too. A
// refusal for one file only, a limit of links, or an error of the disk is
// not: the application is refused then, and tried again at its time.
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

// takeOut removes the file at the path of c, which held c.Before a moment
// ago: it is moved into the staging directory in one step, replacing
// nothing, and examined there. One that holds something else is a save:
// it is put back where nothing came since (else it is kept). A file that
// is gone already was removed by somebody else: that removal is not the
// Worker's, and nothing makes the file again.
func (p *placer) takeOut(i int, c change) error {
	st := p.step(c, i)
	name := "held-" + strconv.Itoa(i)
	if err := p.ensure(); err != nil {
		return err
	}
	// What is taken is the file the path holds right before the move,
	// by its identity: what is at the name after it is the Worker's
	// evidence of the removal only when it is that file (settle).
	was, err := p.t.at(c.Path)
	if err != nil {
		return err
	}
	if was.ID == "" {
		p.t.removeEmpty(c.Path)
		return nil
	}
	if err := p.moving(c.Path, st, object{Name: name, ID: was.ID}, moveTake); err != nil {
		return err
	}
	err = p.t.move(p.d, name, c.Path, noReplace, true)
	if errors.Is(err, errNoSwap) {
		// The staging directory is the Worker's: the name is not taken
		// unless somebody put something there.
		if _, _, ierr := p.d.identity(name); !errors.Is(ierr, fs.ErrNotExist) {
			err = fs.ErrExist
		} else {
			err = p.t.move(p.d, name, c.Path, plain, true)
		}
	}
	if err != nil {
		st.moved()
		if nerr := p.note(c.Path); nerr != nil {
			return nerr
		}
		switch {
		case errors.Is(err, errUnsafePath):
			return refuse("apply.changed_meanwhile")
		case errors.Is(err, fs.ErrNotExist):
			if _, ierr := p.t.identity(c.Path); !errors.Is(ierr, fs.ErrNotExist) {
				return fmt.Errorf("configsync: take %s away: the staging directory is gone", c.Path)
			}
			// Removed by somebody else.
			p.t.removeEmpty(c.Path)
			return nil
		case errors.Is(err, fs.ErrExist):
			return fmt.Errorf("configsync: take %s away: %s is taken in the staging directory", c.Path, name)
		}
		return fmt.Errorf("configsync: take %s away: %w", c.Path, err)
	}
	if err := p.t.check("held", c.Path); err != nil {
		return err
	}
	out, err := p.held(name)
	if err != nil {
		return err
	}
	moved := *st.Moving
	st.moved()
	if out.ID != moved.ID {
		// Not the file that was taken: it is kept, and the path, which
		// nothing holds now, is a conflict.
		st.Out = &out
		return p.uncertain(c.Path, st, object{})
	}
	st.Out, st.Taken = &out, true
	if err := p.note(c.Path); err != nil {
		return err
	}
	if out.Sum == c.Before {
		p.t.removeEmpty(c.Path)
		return nil
	}
	// Saved before it was taken: it goes back.
	if err := p.putBack(c.Path, st); err != nil {
		return err
	}
	return refuse("apply.changed_meanwhile")
}

// putBack moves st.Out back to the path at, replacing nothing: where
// something came there since, that stays, and st.Out is kept.
func (p *placer) putBack(at string, st *step) error {
	o := *st.Out
	if dir := path.Dir(at); dir != "." {
		if err := p.t.makeDirs(dir); err != nil {
			return err
		}
	}
	if err := p.moving(at, st, o, moveBack); err != nil {
		return err
	}
	err := p.into(o, at)
	st.moved()
	switch {
	case errors.Is(err, fs.ErrExist), errors.Is(err, errUnsafePath):
		return p.note(at)
	case err != nil:
		_ = p.note(at)
		return fmt.Errorf("configsync: put back what stood at %s: %w", at, err)
	}
	st.Out, st.Taken, st.Back = nil, false, true
	return p.note(at)
}

// placeHeld is replace where nothing is exchanged (ADR-037 A 8, the limit
// owner decision 27 accepted): the file at the path is held by a hard
// link in the staging directory, recorded, and the staged file is renamed
// over it; what was held is examined then. A save that landed in it is
// put back unless the path was saved again since. A rename save made
// between the hold and the rename is replaced: the window that is
// accepted, and warned (placedUnswapped).
func (p *placer) placeHeld(i int, c change, st *step) error {
	cand := *st.Staged
	hold := "held-" + strconv.Itoa(i)
	isHeld := true
	if err := p.t.linkOut(p.d, c.Path, hold); err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return refuse("apply.changed_meanwhile")
		case p.noLinks(err, cand.Name):
			isHeld = false
			p.t.placedUnheld()
		default:
			return fmt.Errorf("configsync: hold %s while it is replaced: %w", c.Path, err)
		}
	}
	if isHeld {
		out, err := p.held(hold)
		if err != nil {
			return err
		}
		st.Out = &out
	}
	if err := p.moving(c.Path, st, cand, movePlace); err != nil {
		return err
	}
	if err := p.verify(cand); err != nil {
		st.moved()
		_ = p.note(c.Path)
		return err
	}
	err := p.t.move(p.d, cand.Name, c.Path, plain, false)
	st.moved()
	if err != nil {
		_ = p.note(c.Path)
		return fmt.Errorf("configsync: put %s in place: %w", c.Path, err)
	}
	st.Staged, st.Placed = nil, &object{ID: cand.ID, Sum: cand.Sum}
	if err := p.note(c.Path); err != nil {
		return err
	}
	if !isHeld {
		return p.readback(c.Path, st)
	}
	if err := p.t.check("held", c.Path); err != nil {
		return err
	}
	was, err := p.held(hold)
	if err != nil {
		return err
	}
	st.Out = &was
	if err := p.note(c.Path); err != nil {
		return err
	}
	if was.Sum == c.Before {
		return p.readback(c.Path, st)
	}
	now, err := p.t.at(c.Path)
	if err != nil {
		return err
	}
	if now.ID != cand.ID || now.Sum != cand.Sum {
		// Saved again since: the latest save stays, the earlier one is
		// kept.
		return refuse("apply.changed_meanwhile")
	}
	if err := p.moving(c.Path, st, was, moveBack); err != nil {
		return err
	}
	err = p.t.move(p.d, hold, c.Path, plain, false)
	st.moved()
	if err != nil {
		_ = p.note(c.Path)
		return fmt.Errorf("configsync: put back what was saved at %s: %w", c.Path, err)
	}
	st.Out, st.Back = nil, true
	if err := p.note(c.Path); err != nil {
		return err
	}
	return refuse("apply.changed_meanwhile")
}

// undo undoes what the journal says the Worker did, path by path in the
// reverse order, judging each path again from what is there (the same
// placement, aimed at what the path held before). The staging directory
// is emptied only when every path is undone: what is in it is what an
// undoing that failed needs (ADR-037 A 6).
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
	_, err := p.clean()
	return err
}

// recheck lets go of the staging directory the Worker made when it is no
// longer at its place (removed, or replaced: what took its place is not
// the Worker's, and is kept); one is made again when it is needed.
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

// settle takes up a move the journal recorded and a stop cut short: the
// staging directory says whether it was made.
func (p *placer) settle(at string, st *step) error {
	m := st.Moving
	if m == nil {
		return nil
	}
	now, err := p.held(m.Name)
	if err != nil {
		return err
	}
	there, err := p.t.at(at)
	if err != nil {
		return err
	}
	switch st.Kind {
	case moveTake, moveDraw:
		// m.ID is the file the path held right before the move.
		switch {
		case now.ID == "":
			// Not moved.
		case now.ID == m.ID && st.Kind == moveTake:
			st.Out, st.Taken = &now, true
		case now.ID == m.ID:
			st.Out, st.Back = &now, true
		default:
			// Something else is at the name: not what the Worker took.
			// It is kept, and the path is a conflict.
			st.Out = &now
			st.Conflict, st.Mine = true, there.Sum
		}
	default:
		switch {
		case there.ID == m.ID && st.From != nil && now.ID != st.From.ID && st.Kind != moveGive:
			// Moved, and what is at the name is not what came out of
			// the path: it is kept, and the path is a conflict.
			if now.ID != "" {
				st.Out = &now
			}
			switch st.Kind {
			case movePlace:
				st.Staged, st.Placed = nil, &object{ID: m.ID, Sum: m.Sum}
			case moveBack:
				st.Back, st.Last = true, &object{ID: m.ID, Sum: m.Sum}
			}
			st.Conflict, st.Mine = true, there.Sum
		case there.ID == m.ID:
			// Moved: what came out of the path is at the name.
			if now.ID != "" {
				st.Out = &now
			}
			switch st.Kind {
			case movePlace:
				st.Staged, st.Placed = nil, &object{ID: m.ID, Sum: m.Sum}
			case moveGive:
				st.Last = &object{ID: m.ID, Sum: m.Sum}
			case moveBack:
				st.Back, st.Last = true, &object{ID: m.ID, Sum: m.Sum}
				if now.ID == "" {
					st.Out, st.Taken = nil, false
				}
			}
		case now.ID == m.ID:
			// Not moved.
		default:
			// Neither here nor there: whether it was moved, and what is
			// at the path, nobody can tell (owner decision 28).
			if now.ID != "" {
				st.Out = &now
			}
			if st.Kind == movePlace {
				st.Staged, st.Placed = nil, &object{ID: m.ID, Sum: m.Sum}
			}
			st.Conflict, st.Mine = true, there.Sum
		}
	}
	st.moved()
	return p.note(at)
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
	if err := p.settle(c.Path, st); err != nil {
		return err
	}
	switch {
	case st.Conflict || st.Back:
		return nil
	case st.Taken:
		return p.untake(i, c, st)
	case st.Placed != nil:
		return p.unplace(i, c, st)
	}
	return nil
}

// untake undoes a removal the Worker made: the file goes back where
// nothing came since; if what was taken out is no longer in the staging
// directory, the content the path held before does (the journal says the
// Worker took it).
func (p *placer) untake(i int, c change, st *step) error {
	now, err := p.t.at(c.Path)
	if err != nil {
		return err
	}
	if now.Sum != absent || now.ID != "" {
		// A file came there since: it stays.
		return nil
	}
	if st.Out != nil {
		if o, err := p.held(st.Out.Name); err == nil && o.ID == st.Out.ID {
			st.Out = &o
			return p.putBack(c.Path, st)
		}
	}
	return p.remake(i, c, st)
}

// remake puts the content the path of c held before (c.Before) there
// again, where nothing is, from the revision before.
func (p *placer) remake(i int, c change, st *step) error {
	if p.old == nil {
		return errors.New("the content it held before is gone")
	}
	data, ok := p.old(c.Before)
	if !ok {
		return errors.New("the content it held before is gone")
	}
	o, err := p.makeFresh(c, i, st, data)
	if err != nil {
		return err
	}
	st.Out = &o
	return p.putBack(c.Path, st)
}

// freshTries bounds the names an undoing tries in the staging directory:
// a name is taken only by something put there that is not the Worker's.
const freshTries = 16

// makeFresh is make, under a name of the undoing that is free (fresh).
func (p *placer) makeFresh(c change, i int, st *step, data []byte) (object, error) {
	var err error
	for range freshTries {
		var o object
		o, err = p.make(c, i, st.fresh("undo"), data, c.Before)
		if !errors.Is(err, fs.ErrExist) {
			return o, err
		}
	}
	return object{}, err
}

// unplace undoes the Worker's file put at the path of c: only where the
// path still holds that very file with its content. Anything else there
// (replaced, removed or written in place since, or not what the Worker
// verified when it was moved there) stays as it is, a conflict (owner
// decision 28: uncertain).
func (p *placer) unplace(i int, c change, st *step) error {
	if err := p.t.check("place", c.Path); err != nil {
		return err
	}
	now, err := p.t.at(c.Path)
	if err != nil {
		return err
	}
	mine := *st.Placed
	switch {
	case now.ID != mine.ID || now.Sum != mine.Sum:
		return p.uncertain(c.Path, st, now)
	case c.Before == absent:
		return p.withdraw(i, c, st)
	}
	// What stood there goes back: what came out, where it is still as
	// it came out (a save that landed before the exchange too); else the
	// content of the revision before.
	var cand object
	if st.Out != nil && st.Out.Sum != unsafe {
		if o, err := p.held(st.Out.Name); err == nil && o.ID == st.Out.ID && o.Sum == st.Out.Sum {
			cand = o
		}
	}
	if cand.ID == "" {
		if p.old == nil {
			return errors.New("the content it held before is gone")
		}
		data, ok := p.old(c.Before)
		if !ok {
			return errors.New("the content it held before is gone")
		}
		o, err := p.makeFresh(c, i, st, data)
		if err != nil {
			return err
		}
		cand = o
	}
	out, err := p.exchange(c.Path, st, cand, moveBack)
	switch {
	case errors.Is(err, errNoSwap):
		return p.backHeld(i, c, st, cand)
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnsafePath):
		return nil
	case err != nil:
		return err
	}
	st.Back, st.Last = true, &object{ID: cand.ID, Sum: cand.Sum}
	if err := p.note(c.Path); err != nil {
		return err
	}
	if out.ID != mine.ID || out.Sum != mine.Sum {
		// Saved at the path in the moment before: the latest save goes
		// back in place.
		if err := p.giveWay(c.Path, st); err != nil {
			return err
		}
	}
	return p.landed(c.Path, st)
}

// landed reads the path back after the Worker put something there: it is
// that (st.Last), with its content, or the path is a conflict (owner
// decision 28).
func (p *placer) landed(at string, st *step) error {
	now, err := p.t.at(at)
	if err != nil {
		return err
	}
	if st.Last != nil && now.ID == st.Last.ID && now.Sum == st.Last.Sum {
		return nil
	}
	return p.uncertain(at, st, now)
}

// backHeld is unplace where nothing is exchanged: the Worker's file is
// held, and what stood there is renamed over it (warned).
func (p *placer) backHeld(i int, c change, st *step, cand object) error {
	p.t.placedUnswapped()
	if err := p.moving(c.Path, st, cand, moveBack); err != nil {
		return err
	}
	err := p.t.move(p.d, cand.Name, c.Path, plain, false)
	st.moved()
	if err != nil {
		_ = p.note(c.Path)
		return err
	}
	st.Back = true
	return p.note(c.Path)
}

// withdraw undoes a file the Worker put where none was: it is taken into
// the staging directory and examined there; a save that replaced it
// meanwhile goes back.
func (p *placer) withdraw(i int, c change, st *step) error {
	if err := p.ensure(); err != nil {
		return err
	}
	var name string
	var err error
	for range freshTries {
		name = st.fresh("undo")
		if err = p.moving(c.Path, st, object{Name: name, ID: st.Placed.ID}, moveDraw); err != nil {
			return err
		}
		err = p.t.move(p.d, name, c.Path, noReplace, true)
		if errors.Is(err, errNoSwap) {
			if _, _, ierr := p.d.identity(name); !errors.Is(ierr, fs.ErrNotExist) {
				err = fs.ErrExist
			} else {
				err = p.t.move(p.d, name, c.Path, plain, true)
			}
		}
		if !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	st.moved()
	if err != nil {
		_ = p.note(c.Path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	out, err := p.held(name)
	if err != nil {
		return err
	}
	st.Out, st.Back = &out, true
	if err := p.note(c.Path); err != nil {
		return err
	}
	if out.ID == st.Placed.ID && out.Sum == st.Placed.Sum {
		p.t.removeEmpty(c.Path)
		return nil
	}
	// Not the Worker's file as it put it there: it goes back, and the
	// path is a conflict (owner decision 28).
	if err := p.putBack(c.Path, st); err != nil {
		return err
	}
	now, err := p.t.at(c.Path)
	if err != nil {
		return err
	}
	return p.uncertain(c.Path, st, now)
}

// conflicts are the paths that ended as owner decision 28 says, with
// what they hold.
func (p *placer) conflicts() map[string]conflict {
	out := map[string]conflict{}
	for _, c := range p.j.Changes {
		if st := p.j.Steps[c.Path]; st != nil && st.Conflict {
			out[c.Path] = conflict{Base: c.Before, Mine: st.Mine, Theirs: c.After}
		}
	}
	return out
}

// mine says whether o is a file the Worker made, as it made it.
func (p *placer) mine(o object) bool {
	if o.ID == "" {
		return false
	}
	for _, st := range p.j.Steps {
		for _, m := range []*object{st.Staged, st.Placed} {
			if m != nil && m.ID == o.ID && m.Sum == o.Sum {
				return true
			}
		}
	}
	return false
}

// pathOf is the change a name of the staging directory is of, by the
// names the Worker gives: <i>, held-<i>, undo-<i>-<n>, keep-<i>-<n>.
func (p *placer) pathOf(name string) (change, bool) {
	s := name
	for _, prefix := range []string{"held-", "undo-", "keep-"} {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			s, _, _ = strings.Cut(rest, "-")
		}
	}
	i, err := strconv.Atoi(s)
	if err != nil || i < 0 || i >= len(p.j.Changes) || strconv.Itoa(i) != s {
		return change{}, false
	}
	return p.j.Changes[i], true
}

// clean empties the staging directory (ADR-037 A 5): a file goes only if
// it is the Worker's own, as it made it (mine), or holds what its path
// held before or is to hold (pathOf). Anything else (a save that was taken
// out of its place, something nobody can tell) goes to the kept
// directory under the name of its path, and is counted. A second name of
// the file that is in place again goes. It returns how many were kept.
func (p *placer) clean() (int, error) {
	if p.d == nil {
		return 0, p.t.sweep()
	}
	names, err := p.d.names()
	if err != nil {
		return 0, fmt.Errorf("configsync: list the staging directory: %w", err)
	}
	inPlace := map[string]bool{}
	for at, st := range p.j.Steps {
		if st.Last != nil {
			if now, err := p.t.at(at); err == nil && now.ID == st.Last.ID {
				inPlace[now.ID] = true
			}
		}
	}
	keptIDs := map[string]bool{}
	kept := 0
	var first error
	for _, name := range names {
		o, err := p.held(name)
		if err != nil {
			first = errors.Join(first, err)
			continue
		}
		c, known := p.pathOf(name)
		var gone bool
		switch {
		case o.ID == "":
			continue
		case p.mine(o), inPlace[o.ID] && o.Sum != unsafe, keptIDs[o.ID] && o.Sum != unsafe:
			gone = true
		case known && o.Sum != absent && o.Sum != unsafe && (o.Sum == c.Before || o.Sum == c.After):
			gone = true
		}
		if gone {
			if err := p.d.unlink(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
				first = errors.Join(first, err)
			}
			continue
		}
		at := name
		if known {
			at = c.Path
		}
		if err := p.t.setAside(p.d, name, at); err != nil {
			first = errors.Join(first, err)
			continue
		}
		keptIDs[o.ID] = true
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
		return kept, fmt.Errorf("configsync: clear the staging directory: %w", err)
	}
	return kept, nil
}

// sweep empties a staging directory that no journal tells of: nothing in
// it is known, and all of it is kept. A link or a file in its place goes
// to the kept directory too (a link is not followed).
func (t tree) sweep() error {
	d, err := t.openStaging()
	switch {
	case errors.Is(err, errUnsafePath):
		info, lerr := t.root.Lstat(tmpDir)
		if lerr != nil {
			return lerr
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return t.removeFile(tmpDir)
		}
		return t.setAsidePath(tmpDir, tmpDir)
	case err != nil:
		return err
	case d == nil:
		return nil
	}
	defer d.close()
	names, err := d.names()
	if err != nil {
		return err
	}
	kept := 0
	for _, name := range names {
		if err := t.setAside(d, name, name); err != nil {
			return err
		}
		kept++
	}
	if kept > 0 && t.kept != nil {
		t.kept(kept)
	}
	if err := t.removeStaging(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// keptTries bounds the names tried for one kept file: a name is taken only
// by another kept file of the same nanosecond.
const keptTries = 64

// keptPath is where a file of the path at is kept: under a directory of
// its own in the kept directory, by the path's own name (ADR-037 A 5).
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
		err := t.moveToKept(d, name, to)
		if errors.Is(err, errNoSwap) {
			// The kept directory is the Worker's, made just now: a name
			// is taken only by another kept file. Any other answer than
			// that it is free, or taken, ends the tries (M5).
			switch _, ierr := t.identity(to); {
			case ierr == nil:
				continue
			case !errors.Is(ierr, fs.ErrNotExist):
				return fmt.Errorf("configsync: keep what was left in the staging directory: %w", ierr)
			}
			err = t.move(d, name, to, plain, false)
		}
		switch {
		case errors.Is(err, fs.ErrExist):
			continue
		case err != nil:
			return fmt.Errorf("configsync: keep what was left in the staging directory: %w", err)
		}
		return nil
	}
	return errors.New("configsync: keep what was left in the staging directory: no name is free")
}

// setAsidePath moves the entry from of the scope to the kept directory,
// as the path at (a file where the staging directory goes).
func (t tree) setAsidePath(from, at string) error {
	for n := 0; n < keptTries; n++ {
		to := keptPath(at, n)
		if err := t.makeDirs(path.Dir(to)); err != nil {
			return err
		}
		err := t.renameOS(from, to, noReplace)
		if errors.Is(err, errNoSwap) {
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
