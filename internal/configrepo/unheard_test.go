//go:build darwin || linux

package configrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// A git that ended well and whose output could not be heard to its end within gitexec's
// second (exec.ErrWaitDelay) says nothing of what was uploaded. Whichever git of an
// upload it is, the answer is no refusal of the content, and the same upload right after
// it is taken. Before pull request 70 four of the nine were answered with a refusal. Why an
// output is not heard on a loaded machine this does not say: it is not known (BL-331).
func TestAnUploadWithAGitThatIsNotHeardIsNoRefusal(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	c.revision(basic)
	bundle := c.bundle("")
	// received gives what an upload is answered whose nth git is not heard, how many gits
	// it ran, and what the next upload is answered.
	received := func(t *testing.T, n int) (first error, gits int, next error) {
		s := newStore(t)
		git, dir := s.git.exec.Path, t.TempDir()
		log, wrapper := filepath.Join(dir, "log"), filepath.Join(dir, "git")
		script := fmt.Sprintf(`#!/bin/sh
echo git >> %[1]q
if [ "$(wc -l < %[1]q | tr -d ' ')" = %[2]d ]; then
  %[3]q "$@"
  rc=$?
  sleep 3 &
  exit $rc
fi
exec %[3]q "$@"
`, log, n, git)
		testprogram.Write(t, wrapper, script)
		s.git.exec.Path = wrapper
		_, first = s.Receive(context.Background(), testKey, "", bytes.NewReader(bundle))
		ran, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		s.git.exec.Path = git
		_, next = s.Receive(context.Background(), testKey, "", bytes.NewReader(bundle))
		return first, strings.Count(string(ran), "\n"), next
	}
	first, gits, next := received(t, 0)
	if first != nil || next != nil || gits < 5 {
		t.Fatalf("each is heard, and %d ran: %v, then %v", gits, first, next)
	}
	for n := 1; n <= gits; n++ {
		t.Run(fmt.Sprintf("git %d of %d", n, gits), func(t *testing.T) {
			t.Parallel()
			first, _, next := received(t, n)
			var refused *RejectedError
			if errors.As(first, &refused) {
				t.Errorf("a refusal of the content: %v", first)
			}
			if next != nil {
				t.Errorf("the same upload right after it: %v", next)
			}
		})
	}
}
