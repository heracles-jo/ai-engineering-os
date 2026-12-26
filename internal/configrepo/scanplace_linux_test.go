package configrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// The tests in this file need what a machine of a developer has not: a
// second user, or a /tmp of their own whose memory can be read. They are
// run in a container by linux.sh of P1-003J's evidence.

// TestHelperTaker is another user of the machine, who takes every name of a
// layout that becomes free, open to all, and hides what is written there
// behind clean files.
func TestHelperTaker(t *testing.T) {
	if os.Getenv("AEOS_TEST_TAKER") == "" {
		t.Skip("run as another user beside TestAnotherUserNeverGetsAScan")
	}
	syscall.Umask(0)
	seen, taken := map[string]bool{}, map[string]bool{}
	read := 0
	for {
		if _, err := os.Stat("/tmp/stop"); err == nil {
			fmt.Printf("the other user took %d names and read %d files of revisions\n", len(taken), read)
			return
		}
		entries, _ := os.ReadDir("/tmp")
		here := map[string]bool{}
		for _, e := range entries {
			if isScanDir(e.Name()) {
				here[e.Name()], seen[e.Name()] = true, true
			}
		}
		for name := range seen {
			if !here[name] && os.Mkdir("/tmp/"+name, 0o777) == nil {
				taken[name] = true
				_ = os.Mkdir("/tmp/"+name+"/scan-paths", 0o777)
			}
			if !here[name] {
				delete(seen, name)
			}
		}
		for name := range taken {
			dir := "/tmp/" + name + "/scan-neutral"
			if files, _ := os.ReadDir(dir); len(files) > 0 {
				read += len(files)
				_ = os.Rename(dir, dir+"-aside")
				_ = os.Mkdir(dir, 0o777)
			}
		}
	}
}

// With another user in the same sticky /tmp and sweeps without pause, every
// upload with a token is refused for the token.
func TestAnotherUserNeverGetsAScan(t *testing.T) {
	if os.Getenv("AEOS_TEST_BESIDE_TAKER") == "" {
		t.Skip("needs TestHelperTaker beside it, as another user")
	}
	small := os.TempDir()
	defer func() { _ = os.WriteFile("/tmp/stop", nil, 0o644) }()
	t.Setenv("TMPDIR", os.Getenv("HOME")) // the test's own files
	s, c := newRealStore(t), newClient(t)
	place, err := newScanPlace(small, filepath.Join(s.root, "scanner"))
	if err != nil {
		t.Fatal(err)
	}
	s.scans = place
	stop := make(chan bool)
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				s.scans.sweep(context.Background())
			}
		}
	})
	c.revision(map[string]string{"a.txt": "token = \"" + fakeToken() + "\"\n"})
	raw := c.bundle("")
	refused, failed, accepted := 0, 0, 0
	const uploads = 370
	for range uploads {
		switch _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(raw)); {
		case err == nil:
			accepted++
		case isRejected(err):
			refused++
		case errors.Is(err, ErrScanner):
			failed++
		default:
			t.Fatal(err)
		}
	}
	close(stop)
	wg.Wait()
	t.Logf("%d uploads with a token: %d refused for it, %d scans failed, %d accepted", uploads, refused, failed, accepted)
	if refused != uploads {
		t.Error("not every upload was refused for its token")
	}
}

// How much four checks at once take in /tmp and in the kernel, for
// revisions at both limits, the manifest counted.
func TestTheMemoryOfFourScans(t *testing.T) {
	depth := 0
	if _, err := fmt.Sscan(os.Getenv("AEOS_TEST_MEMORY_DEPTH"), &depth); err != nil {
		t.Skip("needs a /tmp of its own: set AEOS_TEST_MEMORY_DEPTH to the directories for each file")
	}
	const page = 4096
	// Files of a page and a byte, or of two, take the most pages for what
	// they count: as many of the larger as the total allows.
	files, content := map[string]string{}, map[string][]byte{}
	path := func(i int) string {
		dir := ""
		for d := range depth {
			dir += fmt.Sprintf("d%d-%d/", i, d)
		}
		return fmt.Sprintf("%sf%d.txt", dir, i)
	}
	text := func(i, size int) string { return fmt.Sprintf("%07d\n", i) + strings.Repeat("x y\n", size/4)[:size-8] }
	const n = configspec.MaxFiles - 1 // and the manifest
	for i := range n {
		content[path(i)] = []byte(text(i, page+1))
	}
	manifest, _ := BuildManifest(content) // its length does not depend on the content
	room, larger := configspec.MaxTotalBytes-len(manifest)-n*(page+1), 0
	for i := range n {
		size := page + 1
		if room >= page {
			size, room, larger = size+page, room-page, larger+1
		}
		files[path(i)] = text(i, size)
	}
	total := len(manifest)
	pages := (len(manifest) + page - 1) / page
	for _, c := range files {
		total, pages = total+len(c), pages+(len(c)+page-1)/page
	}
	t.Logf("a revision: %d files with the manifest (limit %d), %d bytes with the manifest's %d (limit %d), %d directories for each file; %d files of %d bytes, %d of %d",
		n+1, configspec.MaxFiles, total, len(manifest), configspec.MaxTotalBytes, depth, larger, 2*page+1, n-larger, page+1)
	if total > configspec.MaxTotalBytes {
		t.Fatal("over the limit")
	}
	t.Logf("calculated: 2 copies of %d pages, 4 checks: %.0f MiB of files", pages, float64(8*pages*page)/(1<<20))
	c := newClient(t)
	c.revision(files)
	raw := c.bundle("")
	small := "/tmp"
	s := newRealStore(t)
	place, err := newScanPlace(small, filepath.Join(s.root, "scanner"))
	if err != nil {
		t.Fatal(err)
	}
	s.scans = place

	type sample struct{ files, inodes, slab, all float64 } // MiB, but the inodes
	look := func() (now sample) {
		var fsys syscall.Statfs_t
		if err := syscall.Statfs(small, &fsys); err != nil {
			t.Error(err)
		}
		now.files = float64(fsys.Blocks-fsys.Bfree) * float64(fsys.Bsize) / (1 << 20)
		now.inodes = float64(fsys.Files - fsys.Ffree)
		stat, _ := os.ReadFile("/sys/fs/cgroup/memory.stat")
		for line := range strings.Lines(string(stat)) {
			var v float64
			if _, err := fmt.Sscanf(line, "slab %f", &v); err == nil {
				now.slab = v / (1 << 20)
			}
		}
		current, _ := os.ReadFile("/sys/fs/cgroup/memory.current")
		_, _ = fmt.Sscan(string(current), &now.all)
		now.all /= 1 << 20
		return now
	}
	before := look()
	var samples []sample
	stop, done := make(chan bool), make(chan bool)
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			case <-time.After(5 * time.Millisecond):
				samples = append(samples, look())
			}
		}
	}()
	began := time.Now()
	var wg sync.WaitGroup
	for i := range maxChecks {
		wg.Go(func() {
			k := testKey
			k.ScopeID[15] = byte(10 + i)
			if _, err := s.Receive(context.Background(), k, "", bytes.NewReader(raw)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	took := time.Since(began)
	close(stop)
	<-done
	most := func(of func(sample) float64) (at sample) {
		for _, x := range samples {
			if of(x) > of(at) {
				at = x
			}
		}
		return at
	}
	say := func(what string, x sample) {
		t.Logf("observed, %s: files %.0f MiB, inodes %.0f, slab %.0f MiB more than before; files and slab together %.0f MiB; the whole container %.0f MiB",
			what, x.files-before.files, x.inodes-before.inodes, x.slab-before.slab, x.files-before.files+x.slab-before.slab, x.all)
	}
	t.Logf("%d checks at once took %.1f s, %d samples; the whole container before: %.0f MiB", maxChecks, took.Seconds(), len(samples), before.all)
	say("when the files were the most", most(func(x sample) float64 { return x.files }))
	say("when the slab was the most", most(func(x sample) float64 { return x.slab }))
	say("when both together were the most", most(func(x sample) float64 { return x.files + x.slab }))
	say("when the container was the most", most(func(x sample) float64 { return x.all }))
	after := look()
	say("after", after)
	if _, err := os.Lstat(small); err != nil || after.files > before.files {
		t.Errorf("left in /tmp: %.0f MiB, %v", after.files-before.files, err)
	}
	if left, _ := fs.Glob(os.DirFS(small), scanDirPrefix+"*"); len(left) != 0 {
		t.Errorf("left: %v", left)
	}
}
