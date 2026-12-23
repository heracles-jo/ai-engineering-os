package configsync

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

// What survey takes of the changes by the size of a revision, pinned to
// its estimate: 256 bytes, len(path)+80 for each file of the revision and
// its size when it is as the revision has it, and len(path)+80 and its
// size for each change, in order of paths, each taken when it fits within
// 16 MiB (16,777,216 bytes) and left out (tree.too_large) when it does
// not. The expectations are worked out by hand from that rule.
func TestWhatSurveyTakesByTheSizeOfARevision(t *testing.T) {
	t.Parallel()
	text := func(n int, c byte) string {
		return strings.Repeat(string(c), n-1) + "\n"
	}
	letters := "abcdefghijklmno"
	for _, c := range []struct {
		name    string
		was     map[string]string
		now     map[string]string // written after the revision
		sent    []string          // the paths the revision the changes became has changed or holds new
		tooBig  []string
		publish bool // the revision of what is taken is within the Control Plane's measure too
	}{
		{
			// a.md … o.md, 1,048,576 bytes each, changed at the same size;
			// p.md 1,044,654 → 1,045,654; z.md 1,000 → 950.
			// 256 + 17×84 = 1,684; a…o: 15×(1,048,576+84) = 15,729,900,
			// 15,731,584; p.md: +1,045,738 = 16,777,322 > 16,777,216,
			// left out; z.md: +1,034 = 15,732,618, taken.
			name: "a file made smaller after a growth that does not fit",
			was: func() map[string]string {
				m := map[string]string{"p.md": text(1_044_654, 'p'), "z.md": text(1_000, 'z')}
				for _, l := range letters {
					m[string(l)+".md"] = text(1_048_576, byte(l))
				}
				return m
			}(),
			now: func() map[string]string {
				m := map[string]string{"p.md": text(1_045_654, 'P'), "z.md": text(950, 'Z')}
				for _, l := range letters {
					m[string(l)+".md"] = text(1_048_576, byte(l-'a'+'A'))
				}
				return m
			}(),
			sent: func() []string {
				var s []string
				for _, l := range letters {
					s = append(s, string(l)+".md")
				}
				return append(s, "z.md")
			}(),
			tooBig:  []string{"p.md"},
			publish: true,
		},
		{
			// 15 files f/00.md … of 1,048,576 bytes and a.md of 3, as
			// the revision has them: 256 + 15×(87+1,048,576) + 84+3 =
			// 15,730,288. A new n.md of 1,046,844 bytes: +1,046,928 =
			// 16,777,216, the very size.
			name:   "a new file to the very size",
			was:    fifteen(map[string]string{"a.md": "a0\n"}),
			now:    map[string]string{"n.md": text(1_046_844, 'n')},
			sent:   []string{"n.md"},
			tooBig: nil,
		},
		{
			name:   "a new file to one byte more",
			was:    fifteen(map[string]string{"a.md": "a0\n"}),
			now:    map[string]string{"n.md": text(1_046_845, 'n')},
			tooBig: []string{"n.md"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, c.was)
			e.looks(2)
			for p, content := range c.now {
				e.write("personal/"+p, content)
			}
			e.looks(1)
			// What the look that found them takes.
			l := e.ledger(e.personal)
			why := map[string]string{}
			for _, p := range c.tooBig {
				why[p] = "tree.too_large"
			}
			if len(l.Why)+len(why) > 0 && !maps.Equal(l.Why, why) {
				t.Fatalf("not sent: %v, want %v", l.Why, why)
			}
			if l.Pending != len(c.sent) {
				t.Fatalf("%d to be sent, want %d", l.Pending, len(c.sent))
			}
			if !c.publish {
				return
			}
			e.looks(1)
			if len(e.plane.published) != 1 {
				t.Fatalf("%d publications", len(e.plane.published))
			}
			l = e.ledger(e.personal)
			for _, p := range c.sent {
				if l.Files[p] != sha256Hex([]byte(c.now[p])) {
					t.Errorf("%s was not published as it is now", p)
				}
			}
			for _, p := range c.tooBig {
				if l.Files[p] != sha256Hex([]byte(c.was[p])) {
					t.Errorf("%s is not as the revision before had it", p)
				}
			}
		})
	}
}

// fifteen is files with 15 more of 1,048,576 bytes, f/00.md to f/14.md.
func fifteen(files map[string]string) map[string]string {
	for i := range 15 {
		files[fmt.Sprintf("f/%02d.md", i)] = strings.Repeat("f", 1_048_575) + "\n"
	}
	return files
}
