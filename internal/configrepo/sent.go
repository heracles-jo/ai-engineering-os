package configrepo

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// Git decides what is let in. Only when it has refused a pack is the pack read
// here, to say whose fault that is (take). What git says of it is not asked: it
// has many words for a bad object, and some of the same for a disk that fails.
// The fault is the sender's when it is found here, in bytes that are the ones
// that were sent (the checksum of the pack) or stored (the id of the object).
// Whatever is not found is a fault of this server's.

// errTheirs: the fault is in what git was given.
var errTheirs = errors.New("configrepo: the content is at fault")

// object is one object, wherever it is from.
type object struct {
	kind string
	raw  []byte
}

func (o object) id() string {
	sum := sha1.New()
	fmt.Fprintf(sum, "%s %d\x00", o.kind, len(o.raw))
	sum.Write(o.raw)
	return hex.EncodeToString(sum.Sum(nil))
}

// sent is one reading of a pack that git refused.
type sent struct {
	s     *Store
	repo  view   // what it was sent for
	head  string // whose history may be left out
	asked *objects
	held  map[string]object // what the pack holds, by id
}

// atFault reports whether a pack that has passed inspectPack, and that git
// refused, is one every git refuses: it is not as it was written, does not
// unpack, holds an object twice or a malformed one, names what is nowhere or of
// another kind, or its commit tip breaks a rule for the paths of a revision. An
// error: it cannot be told.
func (s *Store) atFault(ctx context.Context, repo view, pack []byte, tip, head string) (bool, error) {
	s.step("fault", repo.gitDir)
	asked, err := s.objects(ctx, repo)
	if err != nil {
		return false, err
	}
	defer asked.end()
	r := &sent{s, repo, head, asked, map[string]object{}}
	err = r.unpack(ctx, pack)
	if err == nil {
		err = r.names(ctx)
	}
	if err == nil {
		err = r.layout(tip)
	}
	if errors.Is(err, errTheirs) {
		return true, nil
	}
	return false, err
}

// malformedTree is atFault for a directory of the repository.
func (s *Store) malformedTree(ctx context.Context, repo view, tree string) (bool, error) {
	s.step("fault", repo.gitDir)
	asked, err := s.objects(ctx, repo)
	if err != nil {
		return false, err
	}
	defer asked.end()
	if err := keepsTheRules(asked, tree); err != nil {
		if errors.Is(err, errTheirs) {
			return true, nil
		}
		return false, err
	}
	for name, raw := range asked.known {
		if strings.HasSuffix(name, " tree") && isMalformed(object{"tree", raw}) {
			return true, nil
		}
	}
	return false, nil
}

// unpack makes every object of a pack. How many there are, and how much they
// come to with all that they are made of, inspectPack has limited.
func (r *sent) unpack(ctx context.Context, pack []byte) error {
	at := len(pack) - sha1.Size
	if at < 0 || sha1.Sum(pack[:at]) != [sha1.Size]byte(pack[at:]) {
		return errTheirs
	}
	type piece struct {
		object
		at    int64
		delta []byte
	}
	kinds := map[int]string{packCommit: "commit", packTree: "tree", packBlob: "blob"}
	var ready []*piece
	starts, onPlace, onID := map[int64]bool{}, map[int64][]*piece{}, map[string][]*piece{}
	left := 0
	rule, err := configspec.ReadPack(pack, func(e configspec.PackEntry) error {
		p := &piece{at: e.At}
		switch base := e.At - e.Back; {
		case e.Kind == packRefDelta:
			p.delta = e.Content
			onID[e.Base] = append(onID[e.Base], p)
		case e.Kind != packOfsDelta:
			p.object = object{kinds[e.Kind], e.Content}
			ready = append(ready, p)
		case !starts[base]:
			return errTheirs
		default:
			p.delta = e.Content
			onPlace[base] = append(onPlace[base], p)
		}
		starts[e.At] = true
		left++
		return ctx.Err()
	})
	if err != nil {
		return err
	}
	if rule != "" {
		return errTheirs
	}
	apply := func(base object, on []*piece) error {
		for _, p := range on {
			raw, ok := applied(base.raw, p.delta)
			if !ok {
				return errTheirs
			}
			p.object, p.delta = object{base.kind, raw}, nil
			ready = append(ready, p)
		}
		return nil
	}
	for {
		for len(ready) > 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
			p := ready[len(ready)-1]
			ready = ready[:len(ready)-1]
			id := p.id()
			if _, twice := r.held[id]; twice {
				return errTheirs
			}
			r.held[id] = p.object
			left--
			if err := cmp.Or(apply(p.object, onPlace[p.at]), apply(p.object, onID[id])); err != nil {
				return err
			}
			delete(onPlace, p.at)
			delete(onID, id)
		}
		if left == 0 {
			return nil
		}
		// What is left is made of an object of the repository, or of nothing.
		// One at a time: that it is as large as it was said to be when the sizes
		// were added up shows only when it is read.
		there, err := r.s.kindsOf(ctx, r.repo, slices.Sorted(maps.Keys(onID)))
		if err != nil {
			return err
		}
		if len(there) == 0 {
			return r.nowhere(ctx)
		}
		for _, id := range slices.Sorted(maps.Keys(there)) {
			raw, err := r.asked.read(there[id], id, maxObjectBytes)
			if errors.Is(err, errLarger) { // none was let in that is
				err = noAnswer("read " + id)
			}
			if err != nil {
				return err
			}
			if err := apply(object{there[id], raw}, onID[id]); err != nil {
				return err
			}
			delete(onID, id)
		}
	}
}

// names looks at every object of the pack and at what it names.
func (r *sent) names(ctx context.Context) error {
	ids := slices.Sorted(maps.Keys(r.held))
	for _, id := range ids {
		if isMalformed(r.held[id]) {
			return errTheirs
		}
	}
	// What is named and not in the pack is asked for some thousands at a time.
	// One that is nowhere ends it, so that no more is kept than is stored.
	unknown, stored := map[string]string{}, map[string]string{}
	ask := func() error {
		there, err := r.s.kindsOf(ctx, r.repo, slices.Sorted(maps.Keys(unknown)))
		if err != nil {
			return err
		}
		maps.Copy(stored, there)
		for id, kind := range there {
			if kind != unknown[id] {
				return errTheirs
			}
		}
		if len(there) < len(unknown) {
			return r.nowhere(ctx)
		}
		clear(unknown)
		return nil
	}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		of := true
		links(r.held[id], func(to, kind string) {
			there := cmp.Or(r.held[to].kind, stored[to], unknown[to])
			if there == "" {
				unknown[to] = kind
			}
			of = of && (there == "" || there == kind)
		})
		if !of {
			return errTheirs
		}
		if len(unknown) >= 10_000 {
			if err := ask(); err != nil {
				return err
			}
		}
	}
	return ask()
}

// nowhere is what follows when an object is neither in the pack nor in the
// repository. A sender may leave out what the history of head names, and no
// more. When nothing of that is gone, it was the sender's to send.
func (r *sent) nowhere(ctx context.Context) error {
	if r.head != "" {
		if _, err := r.s.git.run(ctx, r.repo, nil, "rev-list", "--objects", "--quiet", r.head); err != nil {
			return unreadIfGit(err)
		}
	}
	return errTheirs
}

// layout looks at the paths of the commit tip as check does.
func (r *sent) layout(tip string) error {
	commit, ok := r.held[tip]
	if !ok {
		return nil
	}
	tree, _, ok := commitLinks(commit.raw)
	if !ok { // check refuses it too
		return errTheirs
	}
	for id, o := range r.held {
		r.asked.known[id+" "+o.kind] = o.raw
	}
	return keepsTheRules(r.asked, tree)
}

func keepsTheRules(asked *objects, tree string) error {
	var v violations
	_, err := asked.files(tree, &v)
	var refused *RejectedError
	if errors.As(cmp.Or(err, v.err()), &refused) {
		return errTheirs
	}
	return err
}

// unreadIfGit marks the failure of a git that ended by itself as that of a
// repository that cannot be read.
func unreadIfGit(err error) error {
	var failed *gitError
	if errors.As(err, &failed) {
		return telemetry.WithCode(err, telemetry.CodeStoreUnreadable)
	}
	return err
}

// kindsOf says of what kind each of these objects of v is. One that is not in
// the answer is not there, and that was found out (missing).
func (s *Store) kindsOf(ctx context.Context, v view, ids []string) (map[string]string, error) {
	kinds := map[string]string{}
	if len(ids) == 0 {
		return kinds, nil
	}
	out, complained, err := s.git.exec.RunHeeding(ctx, v.of(), strings.NewReader(strings.Join(ids, "\n")+"\n"), "cat-file", "--batch-check=%(objectname) %(objecttype)")
	if err != nil {
		return nil, unreadIfGit(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != len(ids) {
		return nil, noAnswer("read the kinds of the objects")
	}
	none := ""
	for n, line := range lines {
		id, kind, _ := strings.Cut(line, " ")
		switch {
		case id == ids[n] && kind == "missing":
			none = id
		case id == ids[n] && slices.Contains([]string{"commit", "tree", "blob", "tag"}, kind):
			kinds[id] = kind
		default:
			return nil, noAnswer("read the kind of " + ids[n])
		}
	}
	if none != "" {
		return kinds, missing(v, none, complained)
	}
	return kinds, nil
}

// applied makes an object of another and a delta.
func applied(base, delta []byte) (out []byte, ok bool) {
	from, n := binary.Uvarint(delta)
	if n <= 0 || from != uint64(len(base)) {
		return nil, false
	}
	delta = delta[n:]
	size, n := binary.Uvarint(delta)
	if n <= 0 || size > maxObjectBytes {
		return nil, false
	}
	delta = delta[n:]
	out = make([]byte, 0, size)
	for len(delta) > 0 {
		op := delta[0]
		delta = delta[1:]
		if op&0x80 == 0 { // so many bytes of its own
			if op == 0 || int(op) > len(delta) {
				return nil, false
			}
			out, delta = append(out, delta[:op]...), delta[op:]
			if uint64(len(out)) > size {
				return nil, false
			}
			continue
		}
		var arg [8]byte // from where, in four bytes, and how many, in three
		for bit := range 7 {
			if op>>bit&1 != 0 {
				if len(delta) == 0 {
					return nil, false
				}
				arg[bit], delta = delta[0], delta[1:]
			}
		}
		at, many := uint64(binary.LittleEndian.Uint32(arg[:4])), uint64(binary.LittleEndian.Uint32(arg[4:]))
		if many == 0 {
			many = 0x10000
		}
		if at+many > uint64(len(base)) || uint64(len(out))+many > size {
			return nil, false
		}
		out = append(out, base[at:at+many]...)
	}
	if uint64(len(out)) < size {
		return nil, false
	}
	return out, true
}

// commitHead takes from a commit what git reads of it first: its tree, its
// parents, and the header after them.
func commitHead(raw []byte) (tree string, parents []string, rest string, ok bool) {
	head, _, _ := strings.Cut(string(raw), "\n\n")
	next := func(key string) (value string, ok bool) {
		line, after, _ := strings.Cut(head, "\n")
		if value, ok = strings.CutPrefix(line, key+" "); ok {
			head = after
		}
		return value, ok
	}
	if tree, ok = next("tree"); !ok || !isObjectID(tree) {
		return "", nil, "", false
	}
	for {
		parent, more := next("parent")
		if !more {
			return tree, parents, head, true
		}
		if !isObjectID(parent) {
			return "", nil, "", false
		}
		parents = append(parents, parent)
	}
}

// who is how a commit says who wrote it, and when.
var who = regexp.MustCompile(`^[^<>\n]* <[^<>\n]*> [ \t]*(0|[1-9][0-9]*) [+-][0-9]{4}$`)

// isMalformed reports whether an object is one that every git refuses that is
// told to look (strictObjects). One that is not may still have a fault.
func isMalformed(o object) bool {
	switch o.kind {
	case "commit":
		_, _, head, ok := commitHead(o.raw)
		if !ok || bytes.IndexByte(o.raw, 0) >= 0 {
			return true
		}
		for _, key := range []string{"author ", "committer "} {
			line, after, _ := strings.Cut(head, "\n")
			head = after
			by, ok := strings.CutPrefix(line, key)
			said := who.FindStringSubmatch(by)
			if !ok || said == nil {
				return true
			}
			if _, err := strconv.ParseInt(said[1], 10, 64); err != nil {
				return true
			}
		}
	case "tree":
		last := ""
		var files []string // each begins the next, and a directory named so can still come
		for raw := o.raw; len(raw) > 0; {
			mode, rest, _ := bytes.Cut(raw, []byte(" "))
			name, rest, _ := bytes.Cut(rest, []byte{0})
			if len(rest) < sha1.Size {
				return true
			}
			raw = rest[sha1.Size:]
			is, by := string(name), string(name) // by: what it is sorted by
			switch string(mode) {
			case "40000":
				by += "/"
			case "100644", "100755", "120000", "160000":
			default:
				return true
			}
			for len(files) > 0 && !strings.HasPrefix(is, files[len(files)-1]) {
				files = files[:len(files)-1]
			}
			switch {
			case is == "", is == ".", is == "..", strings.EqualFold(is, ".git"), strings.Contains(is, "/"),
				last != "" && by+"\x00" <= last+"\x00",
				len(files) > 0 && files[len(files)-1] == is,
				bytes.Equal(rest[:sha1.Size], make([]byte, sha1.Size)):
				return true
			}
			if last = by; by == is {
				files = append(files, is)
			}
		}
	}
	return false
}

// links gives every object that one names which is not malformed, and the kind
// it has to be of.
func links(o object, each func(id, kind string)) {
	switch o.kind {
	case "commit":
		tree, parents, _, _ := commitHead(o.raw)
		each(tree, "tree")
		for _, parent := range parents {
			each(parent, "commit")
		}
	case "tree":
		for raw := o.raw; len(raw) > 0; {
			mode, rest, _ := bytes.Cut(raw, []byte(" "))
			_, rest, _ = bytes.Cut(rest, []byte{0})
			id := hex.EncodeToString(rest[:sha1.Size])
			switch string(mode) {
			case "160000": // in another repository
			case "40000":
				each(id, "tree")
			default:
				each(id, "blob")
			}
			raw = rest[sha1.Size:]
		}
	}
}
