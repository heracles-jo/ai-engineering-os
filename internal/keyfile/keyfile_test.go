package keyfile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func mode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func entries(t *testing.T, dir string) []string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range list {
		names = append(names, e.Name())
	}
	return names
}

func TestCreateWritesAnOwnerOnlyFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	if err := MakeDir(dir); err != nil {
		t.Fatal(err)
	}
	if got := mode(t, dir); got != 0o700 {
		t.Errorf("directory mode = %04o, want 0700", got)
	}
	path := filepath.Join(dir, "key.pem")
	if err := Create(path, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if got := mode(t, path); got != 0o600 {
		t.Errorf("file mode = %04o, want 0600", got)
	}
	if raw, err := Read(path); err != nil || string(raw) != "first" {
		t.Fatalf("Read = %q, %v", raw, err)
	}

	// Create never replaces.
	if err := Create(path, []byte("second")); !errors.Is(err, ErrExists) {
		t.Fatalf("a second Create: %v, want ErrExists", err)
	}
	if raw, _ := Read(path); string(raw) != "first" {
		t.Fatalf("the file after a refused Create holds %q", raw)
	}
	// Replace does, and leaves nothing else behind.
	if err := Replace(path, []byte("third")); err != nil {
		t.Fatal(err)
	}
	if raw, _ := Read(path); string(raw) != "third" || mode(t, path) != 0o600 {
		t.Fatalf("after Replace: %q, mode %04o", raw, mode(t, path))
	}
	if got := entries(t, dir); len(got) != 1 {
		t.Fatalf("the directory holds %v, want only the key file", got)
	}
}

// Two creations at once: one file, one winner.
func TestCreateIsExclusive(t *testing.T) {
	for round := 0; round < 20; round++ {
		dir := t.TempDir()
		path := filepath.Join(dir, "key.pem")
		const callers = 8
		errs := make([]error, callers)
		var wg sync.WaitGroup
		for i := 0; i < callers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = Create(path, []byte{byte('a' + i)})
			}()
		}
		wg.Wait()
		winner := -1
		for i, err := range errs {
			switch {
			case err == nil && winner == -1:
				winner = i
			case err == nil:
				t.Fatalf("round %d: two callers created the file", round)
			case !errors.Is(err, ErrExists):
				t.Fatalf("round %d: %v", round, err)
			}
		}
		raw, err := Read(path)
		if err != nil || winner == -1 || string(raw) != string(rune('a'+winner)) {
			t.Fatalf("round %d: the file holds %q (%v), the winner was %d", round, raw, err, winner)
		}
		if got := entries(t, dir); len(got) != 1 {
			t.Fatalf("round %d: the directory holds %v", round, got)
		}
	}
}

func TestReadRefusesAnExposedFile(t *testing.T) {
	for _, perm := range []os.FileMode{0o640, 0o604, 0o660, 0o644, 0o620, 0o602} {
		dir := t.TempDir()
		path := filepath.Join(dir, "key.pem")
		if err := Create(path, []byte("secret")); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, perm); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(path); err == nil || !strings.Contains(err.Error(), "0600") {
			t.Errorf("mode %04o: Read = %v, want a refusal", perm, err)
		}
	}

	t.Run("directory others can write", func(t *testing.T) {
		for _, perm := range []os.FileMode{0o770, 0o707, 0o777, 0o720} {
			dir := filepath.Join(t.TempDir(), "d")
			if err := MakeDir(dir); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "key.pem")
			if err := Create(path, []byte("secret")); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, perm); err != nil {
				t.Fatal(err)
			}
			if _, err := Read(path); err == nil || !strings.Contains(err.Error(), "writable by others") {
				t.Errorf("directory mode %04o: Read = %v, want a refusal", perm, err)
			}
			for name, write := range map[string]func(string, []byte) error{"Create": Create, "Replace": Replace} {
				if err := write(filepath.Join(dir, "other.pem"), []byte("x")); err == nil {
					t.Errorf("directory mode %04o: %s wrote into it", perm, name)
				}
			}
			if err := MakeDir(dir); err == nil {
				t.Errorf("directory mode %04o: MakeDir accepted it", perm)
			}
		}
	})

	t.Run("symbolic link", func(t *testing.T) {
		dir := t.TempDir()
		real := filepath.Join(t.TempDir(), "real.pem")
		if err := Create(real, []byte("secret")); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "key.pem")
		if err := os.Symlink(real, link); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(link); err == nil || !strings.Contains(err.Error(), "regular file") {
			t.Errorf("Read through a symbolic link = %v, want a refusal", err)
		}
	})

	t.Run("missing", func(t *testing.T) {
		dir := t.TempDir()
		if _, err := Read(filepath.Join(dir, "none.pem")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("a missing file: %v, want os.ErrNotExist", err)
		}
		if _, err := Read(filepath.Join(dir, "no-dir", "none.pem")); err == nil || errors.Is(err, os.ErrNotExist) {
			t.Errorf("a missing directory: %v, want an error that is not os.ErrNotExist", err)
		}
		if err := CheckDir(filepath.Join(dir, "key")); err == nil {
			t.Error("CheckDir accepted a missing directory")
		}
		file := filepath.Join(dir, "file")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(file); err == nil {
			t.Error("CheckDir accepted a file")
		}
	})
}
