package configrepo

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// A file is scanned when the scanner says it came to the file's end, and
// not when it says nothing (ADR-014). So each copy laid out for a scan ends
// in a line only this scan knows, the scan's rules find that line, and a
// copy it was not found in was not scanned: the scan failed.

const (
	// endRule is the rule that finds the last line of a copy.
	endRule = "aeos-end"
	// scanRules is the file of the rules, in the layout and in no
	// directory that is scanned.
	scanRules = "rules.toml"
	// The directories of a layout that are scanned, one after the other.
	scanNeutral = "scan-neutral"
	scanNamed   = "by-name"
	scanAsked   = "asked"
	scanEndings = "by-ending"
	// firstPiece is where the first piece of every file is, under its name.
	firstPiece = "00"
	// asItIs is where a file of more than one piece is once more, uncut.
	asItIs = "as"

	// gitleaks reads a file in parts of 100,000 bytes and looks at each
	// by itself. A file is laid out in pieces that are smaller, with what
	// is put around them. Each begins pieceOverlap bytes before the end
	// of the one before, so that what is no longer than that is whole in
	// one of them. A file of more than one is laid out uncut as well: what
	// is longer than that, gitleaks finds where its own parts hold it.
	pieceBytes   = 90_000
	pieceOverlap = 25_000
	// pieceSeek is how far a cut moves for a better place: a line's end,
	// or at least one that is in no word.
	pieceSeek = 10_000
	// maxLead is how many empty lines are before a piece, at most. How
	// many is drawn, so that a second scan is not the first again.
	maxLead = 64
)

// source is a file to scan: its path in the revision, "" for the commit,
// which has none, and its content.
type source struct {
	path    string
	content []byte
}

// hit is a secret that was found: in which source, by which rule, on which
// line of it.
type hit struct {
	source, line int
	rule         string
}

// piece is a part of a source: its number, the line of the source it
// begins on, how many lines it has, and its bytes.
type piece struct {
	source, number, line, lines int
	data                        []byte
}

// inPieces cuts the content of a source.
func inPieces(source int, content []byte) []piece {
	var out []piece
	from, line := 0, 1
	for {
		end := len(content)
		if end-from > pieceBytes {
			end = cutBefore(content, from+pieceBytes)
		}
		data := content[from:end]
		lines := bytes.Count(data, []byte("\n"))
		if len(data) > 0 && data[len(data)-1] != '\n' {
			lines++
		}
		out = append(out, piece{source: source, number: len(out), line: line, lines: lines, data: data})
		if end == len(content) {
			return out
		}
		next := cutBefore(content, end-pieceOverlap)
		line += bytes.Count(content[from:next], []byte("\n"))
		from = next
	}
}

// cutBefore returns where to cut content, at most pieceSeek before at: at a
// line's end, else beside something no word holds, else at itself.
func cutBefore(content []byte, at int) int {
	near := content[at-pieceSeek : at]
	if i := bytes.LastIndexByte(near, '\n'); i >= 0 {
		return at - pieceSeek + i + 1
	}
	if i := bytes.LastIndexAny(near, " \t\r\"'`,;:(){}[]<>|&"); i >= 0 {
		return at - pieceSeek + i + 1
	}
	return at
}

// named is a copy of a piece and its path in the directory that is scanned.
type named struct {
	name string
	piece
	// uncut is that the piece is the whole of a source that is laid out in
	// pieces too. Nothing is put around it, and its end is not asked for.
	uncut bool
}

// wholeScan is the scan of the files of one revision.
type wholeScan struct {
	scanner scanner
	l       *layout
	sources []source
	// rules is the file of the rules, end the last line of every copy,
	// lead what is before a piece.
	rules     string
	end, lead []byte

	hits []hit
	// said is where in each source a rule found something, and in which
	// piece.
	said map[int][]span
	// enough is that so much was found that the scanner was stopped.
	enough bool
}

type span struct {
	rule            string
	piece, from, to int
}

// scanWhole looks for secrets in sources, in the layout l. Without byName no
// path was found fit to be laid out, and only the rules that look at no name
// are asked. An error means the scan did not see all of it. When that is a
// *NotScannedError, what was found in the rest is returned with it.
func scanWhole(ctx context.Context, sc scanner, l *layout, sources []source, byName bool) ([]hit, error) {
	w := &wholeScan{scanner: sc, l: l, sources: sources, said: map[int][]span{}, rules: filepath.Join(l.dir, scanRules)}
	if err := w.begin(); err != nil {
		return nil, err
	}
	missed := map[int]bool{}

	// Under neutral names, where no rule about names can excuse a file.
	var neutral, own []named
	for i, src := range sources {
		pieces := inPieces(i, src.content)
		for _, p := range pieces {
			neutral = append(neutral, named{name: fmt.Sprintf("%06d-%02d.txt", i, p.number), piece: p})
			if byName && src.path != "" {
				own = append(own, named{name: fmt.Sprintf("%02d/%s", p.number, src.path), piece: p})
			}
		}
		if n := len(pieces); n > 1 {
			whole := piece{source: i, number: n, line: 1, lines: pieces[n-1].line + pieces[n-1].lines - 1, data: src.content}
			neutral = append(neutral, named{fmt.Sprintf("%06d.txt", i), whole, true})
			if byName && src.path != "" {
				own = append(own, named{asItIs + "/" + src.path, whole, true})
			}
		}
	}
	unseen, err := w.lookTwice(ctx, scanNeutral, neutral)
	if err != nil {
		return nil, err
	}
	for _, c := range unseen {
		missed[c.source] = true
	}

	// Under their own names, for the rules that look at names. What the
	// scanner passes over for its directory or the look of its name is
	// looked at once more, with no directory, under the first of two names
	// that it does not pass over: the file's own, or its ending alone.
	if unseen, err = w.look(ctx, scanNamed, own); err != nil {
		return nil, err
	}
	passed, err := w.passedOver(ctx, unseen)
	if err != nil {
		return nil, err
	}
	var again []named
	for _, c := range unseen {
		for _, look := range looksOf(c.name) {
			if !passed[look] {
				again = append(again, named{name: fmt.Sprintf("%06d-%02d%s", c.source, c.number, look), piece: c.piece})
				break
			}
		}
		// Of a file it passes over under both it says that no rule of its
		// about names is for it. The content was seen under a neutral name.
	}
	if unseen, err = w.lookTwice(ctx, scanEndings, again); err != nil {
		return nil, err
	}
	for _, c := range unseen {
		missed[c.source] = true
	}

	if len(missed) > 0 {
		return w.hits, notWhole(missed, sources)
	}
	return w.hits, nil
}

// looksOf is what of the name of a file a rule may look at, without its
// directory: the whole of it, and its ending.
func looksOf(name string) []string {
	base := path.Base(name)
	looks := []string{"-" + base}
	if ext := path.Ext(base); ext != "" && ext != base {
		looks = append(looks, ext)
	}
	return looks
}

// passedOver asks the scanner which looks of the names of copies it passes
// over: with a file that holds a word, under a name as a copy of that look
// has it. It is passed over when the scanner says so, and not when it says
// nothing: then a copy of that look is laid out, and has to be scanned to
// its end.
func (w *wholeScan) passedOver(ctx context.Context, copies []named) (map[string]bool, error) {
	if len(copies) == 0 || w.enough {
		return nil, nil
	}
	passed, look := map[string]bool{}, map[string]string{}
	var asked []named
	for _, c := range copies {
		for _, l := range looksOf(c.name) {
			if _, ok := passed[l]; ok {
				continue
			}
			passed[l] = false
			// The number is its own: some file systems take names for one
			// that differ in case.
			name := fmt.Sprintf("%06d-%s%s", len(asked), firstPiece, l)
			look[name] = l
			asked = append(asked, named{name: name, piece: piece{data: []byte("nothing\n")}})
		}
	}
	if err := w.lay(ctx, scanAsked, asked); err != nil {
		return nil, err
	}
	names, err := w.scanner.passesOver(ctx, filepath.Join(w.l.dir, scanAsked), w.rules)
	if err != nil {
		return nil, err
	}
	if err := w.clear(scanAsked); err != nil {
		return nil, err
	}
	for _, name := range names {
		l, ok := look[name]
		if !ok {
			return nil, fmt.Errorf("%w: gitleaks passes over a file it was not given", ErrScanner)
		}
		passed[l] = true
	}
	return passed, nil
}

// begin draws the last line of this scan's copies and writes the rules:
// the scanner's own, and the one that finds it.
func (w *wholeScan) begin() error {
	// Letters that make no word of any rule. Nobody who sends a revision
	// knows them: they are drawn after it came.
	const letters, length = "bcdfghjklmnpqrstvwxz", 32
	mark := make([]byte, length)
	for i := range mark {
		n, err := drawn(len(letters))
		if err != nil {
			return err
		}
		mark[i] = letters[n]
	}
	if err := w.drawLead(); err != nil {
		return err
	}
	text := "#" + endRule + "-" + string(mark) + "#"
	w.end = []byte("\n" + text + "\n")
	return w.l.write(scanRules, []byte("[extend]\nuseDefault = true\n\n[[rules]]\nid = \""+endRule+"\"\ndescription = \"the end of a copy\"\n"+
		"regex = \""+text+"\"\nkeywords = [\""+text+"\"]\n"))
}

// drawLead draws how many lines are before the pieces, another number than
// before.
func (w *wholeScan) drawLead() error {
	n, err := drawn(maxLead)
	if err != nil {
		return err
	}
	if n+1 == len(w.lead) {
		n = (n + 1) % maxLead
	}
	w.lead = bytes.Repeat([]byte("\n"), 1+n)
	return nil
}

func drawn(below int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(below)))
	if err != nil {
		return 0, fmt.Errorf("%w: no random number", ErrScanner)
	}
	return int(n.Int64()), nil
}

// lay lays copies out in the directory dir of the layout.
func (w *wholeScan) lay(ctx context.Context, dir string, copies []named) error {
	made := map[string]bool{}
	for _, c := range copies {
		if err := ctx.Err(); err != nil {
			return notLaidOut(ctx, inTemp, err)
		}
		name := filepath.Join(dir, filepath.FromSlash(c.name))
		if parent := filepath.Dir(name); !made[parent] {
			if err := layScanDir(w.l.root, parent, 0o700); err != nil {
				return notLaidOut(ctx, inTemp, err)
			}
			made[parent] = true
		}
		data := c.data
		if !c.uncut {
			data = slices.Concat(w.lead, c.data, w.end)
		}
		if err := w.l.write(name, data); err != nil {
			return err
		}
	}
	return nil
}

// lookTwice is look, and once more for the copies that were not scanned to
// their end, with another number of lines before them: among many files one
// may always be left that was not.
func (w *wholeScan) lookTwice(ctx context.Context, dir string, copies []named) ([]named, error) {
	unseen, err := w.look(ctx, dir, copies)
	if err != nil || len(unseen) == 0 {
		return nil, err
	}
	if err := w.drawLead(); err != nil {
		return nil, err
	}
	return w.look(ctx, dir, unseen)
}

// look lays copies out in the directory dir of the layout, scans it, and
// returns the copies that were not scanned to their end. The directory is
// removed when it was scanned, so that the next one takes its room.
func (w *wholeScan) look(ctx context.Context, dir string, copies []named) (unseen []named, err error) {
	if len(copies) == 0 || w.enough {
		return nil, nil
	}
	if err := w.lay(ctx, dir, copies); err != nil {
		return nil, err
	}
	laid := make(map[string]named, len(copies))
	for _, c := range copies {
		laid[c.name] = c
	}
	scanStep("laid out", w.l.dir)
	found, err := w.scanner.scan(ctx, filepath.Join(w.l.dir, dir), w.rules)
	if err != nil {
		return nil, err
	}
	scanStep("scanned", w.l.dir)
	if err := w.clear(dir); err != nil {
		return nil, err
	}
	return w.take(copies, laid, found)
}

// clear removes a directory that was scanned. When it cannot the scan
// failed: with the next one beside it a check would take more room than it
// may (ADR-014). What stays goes with the layout, or a sweep removes it.
func (w *wholeScan) clear(dir string) error {
	if err := w.l.root.RemoveAll(dir); err != nil {
		return fmt.Errorf("%w: what was scanned could not be removed %s: %s", ErrScanner, inTemp, cause(err))
	}
	return nil
}

// take notes what was found in the copies and returns those whose end was
// not.
func (w *wholeScan) take(copies []named, laid map[string]named, found []finding) (unseen []named, err error) {
	ended, secrets := map[string]bool{}, 0
	slices.SortFunc(found, func(a, b finding) int {
		return cmp.Or(cmp.Compare(laid[a.File].source, laid[b.File].source), cmp.Compare(laid[a.File].number, laid[b.File].number), cmp.Compare(a.Line, b.Line))
	})
	for _, f := range found {
		c, ok := laid[f.File]
		if !ok {
			return nil, fmt.Errorf("%w: gitleaks reported a file it was not given", ErrScanner)
		}
		if f.Rule == endRule {
			ended[f.File] = true
			continue
		}
		secrets++
		w.note(c, f)
	}
	if secrets >= maxLeaks {
		w.enough = true
		return nil, nil
	}
	for _, c := range copies {
		if !c.uncut && !ended[c.name] {
			unseen = append(unseen, c)
		}
	}
	return unseen, nil
}

// note adds what was found in p, once for each place: what lies where two
// pieces overlap is found in both, and in one of them perhaps only a part.
func (w *wholeScan) note(p named, f finding) {
	lead := len(w.lead)
	if p.uncut {
		lead = 0
	}
	last := p.line + max(p.lines, 1) - 1
	at := func(line int) int { return min(max(p.line+line-lead-1, p.line), last) }
	s := span{f.Rule, p.number, at(f.Line), at(max(f.Line, f.End))}
	for _, said := range w.said[p.source] {
		// An uncut copy only adds places: where gitleaks cuts it, what is
		// left of a secret can look like one of another rule.
		if said.rule != s.rule && !p.uncut {
			continue
		}
		if said.from == s.from || said.piece != s.piece && said.from <= s.from && s.from <= said.to {
			return
		}
	}
	w.said[p.source] = append(w.said[p.source], s)
	w.hits = append(w.hits, hit{source: p.source, line: s.from, rule: f.Rule})
}

// NotScannedError is a scan that did not come to the end of every file. It
// is an ErrScanner. It names a file by its number only: a path is content.
type NotScannedError struct {
	// Missed is how many files of the revision were not scanned to their
	// end, Files how many it has, the manifest counted in both.
	Missed, Files int
	// First is the number of the first of them, in the order of the bytes
	// of their paths, from 1. It is 0 when there is none.
	First int
	// Commit is that the commit object itself was not. It is no file and
	// counted as none.
	Commit bool
}

func (e *NotScannedError) Error() string {
	var said []string
	if e.Missed > 0 {
		said = append(said, fmt.Sprintf("%d of %d files were not scanned to their end, the first is number %d", e.Missed, e.Files, e.First))
	}
	if e.Commit {
		said = append(said, "the commit itself was not scanned to its end")
	}
	return fmt.Sprintf("%v: %s", ErrScanner, strings.Join(said, "; "))
}

func (e *NotScannedError) Unwrap() error { return ErrScanner }

// notWhole tells which sources were missed.
func notWhole(missed map[int]bool, sources []source) error {
	out := &NotScannedError{}
	for i, src := range sources {
		if src.path == "" {
			out.Commit = out.Commit || missed[i]
			continue
		}
		out.Files++
		if !missed[i] {
			continue
		}
		if out.Missed++; out.First == 0 {
			out.First = out.Files
		}
	}
	return out
}

// NotScanned is what a log may say of err beside its class, as attributes:
// for a scan that did not come to the end of every file, how many of how
// many and the number of the first, and that the commit itself was not
// (NotScannedError). Numbers and no text, and never a number that is no
// file's. It is empty for any other error.
func NotScanned(err error) (attrs []any) {
	var e *NotScannedError
	if !errors.As(err, &e) {
		return nil
	}
	if e.Missed > 0 {
		attrs = append(attrs, "notScanned", e.Missed, "files", e.Files, "firstNotScanned", e.First)
	}
	if e.Commit {
		attrs = append(attrs, "commitNotScanned", true)
	}
	return attrs
}

// selfTestKeys is keys for one piece and a half, one after the other: a
// scanner that cuts a file where this package does not expect it misses the
// one that lies over the cut.
func selfTestKeys() (text []byte, lines []int) {
	line := 1
	for len(text) < pieceBytes*3/2 {
		lines = append(lines, line)
		key := fakeKey()
		text = append(text, key...)
		line += strings.Count(key, "\n")
	}
	return text, lines
}

// fakeKey returns random text in the shape of a private key. It is no key.
func fakeKey() string {
	return "-----BEGIN " + "PRIVATE KEY-----\n" + strings.Repeat(fakeToken()[4:]+fakeToken()[4:32]+"\n", 12) + "-----END " + "PRIVATE KEY-----\n"
}
