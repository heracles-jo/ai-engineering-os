package configspec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

// The Control Plane and a Worker judge the content of a file by the same
// function: what a Worker would send and the Control Plane would refuse
// for its content alone is the difference between the two, and there is
// none.
func TestCheckContent(t *testing.T) {
	for name, tt := range map[string]struct {
		content string
		want    []ContentViolation
	}{
		"text":                    {"model = \"x\"\npath = \"~/notes\"\n", nil},
		"nothing":                 {"", nil},
		"no newline at the end":   {"one\ntwo", nil},
		"a NUL":                   {"a\x00b\n", []ContentViolation{{Rule: "content.not_text"}}},
		"not UTF-8":               {"caf\xe9\n", []ContentViolation{{Rule: "content.not_text"}}},
		"a home directory":        {"ok\nsee /Users/alice/notes\n", []ContentViolation{{Rule: "content.device_path", Line: 2}}},
		"two of them":             {"/home/bob/x\n\nC:\\Users\\bob\\x", []ContentViolation{{Rule: "content.device_path", Line: 1}, {Rule: "content.device_path", Line: 3}}},
		"a URL with home in it":   {"https://example.invalid/home/news\n", nil},
		"a path relative to here": {"docs/home/intro.md\n", nil},
		"a placeholder":           {"/Users/<name>/notes and /home/$USER/x\n", nil},
	} {
		if got := CheckContent([]byte(tt.content)); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: %+v, want %+v", name, got, tt.want)
		}
	}
	if IsText([]byte{0xff, 0xfe}) || !IsText([]byte("한글\n")) || IsText([]byte{'a', 0}) {
		t.Error("IsText does not tell text from what is none")
	}
}

// A manifest made from the hashes of the files is the manifest made from
// the files: a Worker has the hashes of what it did not change, and not
// the content.
func TestBuildManifestOfSums(t *testing.T) {
	files := map[string][]byte{
		"claude/settings.json": []byte("{}\n"), "notes.md": []byte("one\n"), "a/b/c.md": nil,
	}
	sums := map[string]string{}
	for path, content := range files {
		sum := sha256.Sum256(content)
		sums[path] = hex.EncodeToString(sum[:])
	}
	raw, hash := BuildManifest(files)
	fromSums, sumHash := BuildManifestOfSums(sums)
	if !bytes.Equal(raw, fromSums) || hash != sumHash {
		t.Fatalf("from the files:\n%s\nfrom their hashes:\n%s", raw, fromSums)
	}
	// It is what ParseManifest reads back, entry for entry.
	m, ok := ParseManifest(raw)
	if !ok || len(m.Entries) != 3 || m.Entries[0].Path != "a/b/c.md" || m.Entries[0].SHA256 != sums["a/b/c.md"] {
		t.Fatalf("read back: %+v, %v", m, ok)
	}
	// No files: a manifest all the same.
	if empty, _ := BuildManifestOfSums(nil); !bytes.Contains(empty, []byte(`"entries": []`)) {
		t.Fatalf("of no files:\n%s", empty)
	}
}
