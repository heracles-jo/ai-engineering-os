package configsync

import (
	"os"
	"path/filepath"
)

// mark marks the paths of u uncertain in the record of sc as the Worker
// does when it found them in the directory of sc given now
// (markUncertain).
func (e *env) mark(sc *Scope, u map[string]conflict, l *ledger) error {
	e.t.Helper()
	root, err := os.OpenRoot(e.path(kindDirs[sc.Kind]))
	if err != nil {
		return err
	}
	defer root.Close()
	return tree{root: root}.markUncertain(u, l, filepath.Join(e.stateDir, ledgerDir, sc.ID))
}

// selfOf is the identity of the directory at rel of the sync directory
// given now (tree.self).
func (e *env) selfOf(rel string) string {
	e.t.Helper()
	root, err := os.OpenRoot(e.path(rel))
	if err != nil {
		e.t.Fatal(err)
	}
	defer root.Close()
	id, err := tree{root: root}.self()
	if err != nil || id == "" {
		e.t.Fatalf("no identity of %s: %q, %v", rel, id, err)
	}
	return id
}
