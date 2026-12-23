package configsync

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// sizedText is n bytes of text, lines of c.
func sizedText(n int, c byte) string {
	return strings.Repeat(string([]byte{c, c, c, c, c, c, c, '\n'}), n/8)
}

// A change left out for room makes no look of its own, after a
// publication too: c.md of the revision is not sent (no text), b.md grows
// the tree past its size and waits; a.md goes. Nothing changes from then
// on, and the interval never comes: Run does not look.
func TestALeftOutChangeMakesNoLookOfItsOwn(t *testing.T) {
	t.Parallel()
	files := map[string]string{"a.md": "a0\n", "b.md": sizedText(16<<10, 'b'), "c.md": sizedText(768<<10, 'c')}
	for i := range 15 {
		files[fmt.Sprintf("f/%02d.md", i)] = sizedText(configspec.MaxFileBytes, 'f')
	}
	e := newEnv(t)
	e.plane.publish(e.personal, files)
	r := e.run("absent", never, nil)
	e.write("personal/a.md", "a1\n")
	e.write("personal/b.md", sizedText(528<<10, 'B'))
	e.write("personal/c.md", "c\x00\n")
	waitFor(t, "the publication of a.md", func() bool { return r.count(func() int { return len(r.publishedAt) }) >= 1 })
	got := r.sentFiles(t, 0)
	if got["a.md"] != "a1\n" || got["b.md"] != files["b.md"] {
		t.Fatalf("the publication: a.md %q, b.md %d bytes", got["a.md"], len(got["b.md"]))
	}
	// Nothing changes from here on. Let what the publication wrote be
	// looked at once more, then count.
	time.Sleep(4 * testTiming.quiet)
	before := r.looked()
	began := time.Now()
	time.Sleep(20 * testTiming.quiet)
	after := r.looked()
	var unconfirmed bool
	var ripe time.Time
	r.count(func() int { unconfirmed, ripe = r.syncer.unconfirmed, r.syncer.ripe; return 0 })
	t.Logf("%d looks in %s of a directory nobody touched (quiet time %s, interval %s); unconfirmed %v, ripe %s ago; publications %d",
		after-before, time.Since(began).Round(time.Millisecond), testTiming.quiet, never, unconfirmed, time.Since(ripe).Round(time.Millisecond),
		r.count(func() int { return len(r.publishedAt) }))
	if after-before > 2 {
		t.Fatalf("Run made %d looks of a directory nobody touched", after-before)
	}
}

// A small growth is not held by a large one before it in order of paths:
// a.md grows by half a MiB (it needs the room c.md will free), b.md by a
// few bytes (it fits on its own: the revision has more than 200 KiB of
// room), c.md was made small and keeps changing. b.md goes at its time
// (4 s) without a.md; a.md goes with c.md once c.md stays.
func TestASmallGrowthIsNotHeldByALargeOneBeforeIt(t *testing.T) {
	t.Parallel()
	files := map[string]string{"a.md": sizedText(16<<10, 'a'), "b.md": "b0\n", "c.md": sizedText(768<<10, 'c')}
	for i := range 15 {
		files[fmt.Sprintf("f/%02d.md", i)] = sizedText(configspec.MaxFileBytes, 'f')
	}
	e := newEnv(t)
	e.plane.publish(e.personal, files)
	e.looks(2)
	c := e.clocked(2 * time.Second)
	e.write("personal/a.md", sizedText(528<<10, 'A'))
	e.write("personal/b.md", "b1, a few bytes more\n")
	e.write("personal/c.md", "c 0\n")
	found := c.at
	e.mustOnce()
	for i := 1; i <= 40; i++ {
		c.pass(time.Second)
		e.write("personal/c.md", fmt.Sprintf("c %d\n", i))
		e.mustOnce()
		if len(e.plane.published) > 0 {
			got := e.plane.sentFiles(t, 0)
			if at := c.at.Sub(found); at != 4*time.Second || got["b.md"] != "b1, a few bytes more\n" || got["a.md"] != files["a.md"] || got["c.md"] != files["c.md"] {
				t.Fatalf("published %s after it was found: b.md %q, a.md %d bytes, c.md %d bytes", at, got["b.md"], len(got["a.md"]), len(got["c.md"]))
			}
			for range 4 {
				c.pass(time.Second)
				e.mustOnce()
			}
			got = e.plane.sentFiles(t, len(e.plane.published)-1)
			if len(e.plane.published) != 2 || got["a.md"] != sizedText(528<<10, 'A') {
				t.Fatalf("once c.md stayed: %d publications, a.md %d bytes", len(e.plane.published), len(got["a.md"]))
			}
			return
		}
	}
	// What would b.md alone be? The revision, b.md changed.
	total := int64(manifestHeadBytes)
	for p, content := range files {
		n := int64(len(content))
		if p == "b.md" {
			n = int64(len("b1, a few bytes more\n"))
		}
		total += manifestEntryBytes(p) + n
	}
	t.Fatalf("b.md was not published in %s while c.md kept changing; a revision of b.md alone is %d bytes of %d (%d to spare); pending %v",
		c.at.Sub(found), total, configspec.MaxTotalBytes, configspec.MaxTotalBytes-total, e.ledger(e.personal).Pending)
}

// The exception to "a change that does not grow the tree is never left
// out": survey takes the changes of the whole first fit, at their new
// size, without the sizes of the revision. a.md grows by 512 KiB, z.md
// shrinks by 168 KiB; all of it is 104 KiB too large. a.md fits first;
// z.md made smaller does not after it and is left out (tree.too_large);
// z.md then is a file of the revision not sent (uncounted), and a.md,
// measured with z.md at its old size, does not fit either. Nothing goes
// until one of them changes, and the looks settle: nothing is left to be
// confirmed.
func TestAShrinkMayBeHeldBySurvey(t *testing.T) {
	t.Parallel()
	files := map[string]string{"a.md": sizedText(16<<10, 'a'), "z.md": sizedText(768<<10, 'z')}
	for i := range 15 {
		files[fmt.Sprintf("f/%02d.md", i)] = sizedText(configspec.MaxFileBytes, 'f')
	}
	e := newEnv(t)
	e.plane.publish(e.personal, files)
	e.looks(2)
	c := e.clocked(2 * time.Second)
	e.write("personal/a.md", sizedText(528<<10, 'A'))
	e.write("personal/z.md", sizedText(600<<10, 'Z'))
	for range 12 {
		e.mustOnce()
		c.pass(time.Second)
	}
	l := e.ledger(e.personal)
	if len(e.plane.published) != 0 || l.Why["z.md"] != "tree.too_large" || l.Pending != 1 || e.syncer.unconfirmed {
		t.Fatalf("publications %d; pending %d; unsynced %v; unconfirmed %v", len(e.plane.published), l.Pending, l.Why, e.syncer.unconfirmed)
	}
}

// The whole, at the very size a revision may have: survey's measure is
// the Control Plane's (every blob of the tree, the manifest with them). A
// tree of exactly configspec.MaxTotalBytes goes; one byte more is
// tree.too_large.
func TestTheWholeAtTheLimit(t *testing.T) {
	t.Parallel()
	for _, over := range []int{0, 1} {
		files := map[string]string{"a.md": "a0\n"}
		for i := range 15 {
			files[fmt.Sprintf("f/%02d.md", i)] = sizedText(configspec.MaxFileBytes, 'f')
		}
		total := int64(manifestHeadBytes) + manifestEntryBytes("n.md")
		for p, c := range files {
			total += manifestEntryBytes(p) + int64(len(c))
		}
		x := int(configspec.MaxTotalBytes-total) + over
		e := newEnv(t)
		e.plane.publish(e.personal, files)
		e.looks(2)
		e.write("personal/n.md", strings.Repeat("n", x-1)+"\n")
		e.looks(3)
		if over == 1 {
			if len(e.plane.published) != 0 || e.unsynced()["n.md"] != "tree.too_large" {
				t.Errorf("one byte over: published %d, unsynced %v", len(e.plane.published), e.unsynced())
			}
			continue
		}
		if len(e.plane.published) != 1 {
			t.Fatalf("at the limit: published %d, unsynced %v", len(e.plane.published), e.unsynced())
		}
		sum := 0
		for _, line := range strings.Split(strings.TrimSpace(e.plane.author.Git(nil, "ls-tree", "-r", "-l", e.plane.published[0].commit)), "\n") {
			n, _ := strconv.Atoi(strings.Fields(line)[3])
			sum += n
		}
		t.Logf("n.md of %d bytes: the tree is %d bytes, the limit %d", x, sum, configspec.MaxTotalBytes)
		if sum != configspec.MaxTotalBytes {
			t.Errorf("the tree is %d bytes", sum)
		}
	}
}
