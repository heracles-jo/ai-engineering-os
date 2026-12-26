//go:build darwin || linux

package configsync

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

// packed are the objects in the pack of a bundle.
func packed(t *testing.T, bundle []byte) map[string]bool {
	t.Helper()
	_, pack, found := bytes.Cut(bundle, []byte("\n\n"))
	if !found {
		t.Fatal("a bundle without a header")
	}
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "--bare", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	unpack := exec.Command("git", "--git-dir", dir, "unpack-objects", "-q")
	unpack.Stdin = bytes.NewReader(pack)
	if out, err := unpack.CombinedOutput(); err != nil {
		t.Fatalf("git unpack-objects: %v: %s", err, out)
	}
	list, err := exec.Command("git", "--git-dir", dir, "cat-file", "--batch-all-objects", "--batch-check=%(objectname)").Output()
	if err != nil {
		t.Fatalf("git cat-file: %v", err)
	}
	out := map[string]bool{}
	for _, id := range strings.Fields(string(list)) {
		out[id] = true
	}
	return out
}

// blobID is the name git gives content.
func blobID(t *testing.T, content string) string {
	t.Helper()
	cmd := exec.Command("git", "hash-object", "--stdin")
	cmd.Stdin = strings.NewReader(content)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git hash-object: %v", err)
	}
	return strings.TrimSpace(string(out))
}
