// Package testprogram writes the programs that tests put in the place of others (git, gitleaks) and run right after. Only
// tests import it.
package testprogram

import (
	"os"
	"syscall"
	"testing"
)

// Write writes a script that is run right after. No other test of this process starts a program while the file is open for
// writing: one that was started then has it open too until it is what it was started for, and Linux runs no file that is
// open for writing (ETXTBSY, "text file busy"). What is tested then says what is true, that the program could not be
// asked, and the test that asked for its answer fails, or passes without having asked.
func Write(t testing.TB, path, script string) {
	t.Helper()
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
}
