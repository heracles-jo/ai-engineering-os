package version

import "testing"

func TestString(t *testing.T) {
	origVersion, origCommit := Version, Commit
	t.Cleanup(func() { Version, Commit = origVersion, origCommit })
	Version, Commit = "1.2.3", "abc1234"

	got := String("aeos-controlplane")
	want := "aeos-controlplane 1.2.3 (commit abc1234)"
	if got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
