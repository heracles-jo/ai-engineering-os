package gitexec

import (
	"os"
	"path/filepath"
	"testing"
)

// same reports whether two paths name the same directory.
func same(t *testing.T, a, b string) bool {
	t.Helper()
	x, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	y, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	return os.SameFile(x, y)
}

// A path is read as the operating system reads it: through the links on
// the way, so that ".." leads to the real parent (P1-003D, review H1). The
// directory itself, if it is a link, stays one: that is for the caller to
// judge.
func TestLocateReadsAPathAsTheSystemDoes(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	for _, dir := range []string{filepath.Join(real, "child"), filepath.Join(real, "state"), filepath.Join(base, "state")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(base, "alias")
	if err := os.Symlink(filepath.Join(real, "child"), alias); err != nil {
		t.Skipf("no links here: %v", err)
	}
	// The physical name of the real directory, for what is not there yet.
	physical, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	sep := string(filepath.Separator)
	t.Chdir(alias)
	for _, tc := range []struct{ given, want string }{
		{"../state", filepath.Join(real, "state")}, // not base/state
		{".", filepath.Join(real, "child")},
		{"..", real},
		{alias + sep + ".." + sep + "state", filepath.Join(real, "state")},
		{alias + sep, filepath.Join(real, "child")},
		{alias, filepath.Join(real, "child")},
	} {
		got, err := Locate(tc.given)
		if err != nil || !filepath.IsAbs(got) || !same(t, got, tc.want) {
			t.Errorf("Locate(%q) = %q, %v; want the directory %s", tc.given, got, err, tc.want)
		}
		if again, err := Locate(got); err != nil || again != got {
			t.Errorf("Locate(%q) again = %q, %v", got, again, err)
		}
	}
	// The directory itself, named by a link, stays the link: whoever
	// refuses a link as a directory still sees one.
	if got, err := Locate(alias); err != nil || got != filepath.Join(filepath.Dir(physical), "alias") {
		t.Errorf("Locate(%q) = %q, %v; want the link under the physical parent", alias, got, err)
	} else if info, err := os.Lstat(got); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("Locate(%q) = %q is no longer a link: %v, %v", alias, got, info, err)
	}
	// What is not there yet is placed under the directory the links lead
	// to, as written.
	for _, tc := range []struct{ given, want string }{
		{"../new", filepath.Join(physical, "new")},
		{"../new/deeper", filepath.Join(physical, "new", "deeper")},
		{"new" + sep, filepath.Join(physical, "child", "new")},
		{filepath.Join(base, "state", "new"), filepath.Join(filepath.Dir(physical), "state", "new")},
	} {
		got, err := Locate(tc.given)
		if err != nil || got != tc.want {
			t.Errorf("Locate(%q) = %q, %v; want %q", tc.given, got, err, tc.want)
		}
		if _, err := os.Stat(got); err == nil {
			t.Errorf("Locate(%q) made %s", tc.given, got)
		}
	}
	if _, err := Locate(""); err == nil {
		t.Error("an empty path was located")
	}
}
