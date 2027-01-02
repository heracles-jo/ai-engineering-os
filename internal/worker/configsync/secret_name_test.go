package configsync

import (
	"os"
	"testing"
)

func TestSurveyExcludesSecretNameBeforePublication(t *testing.T) {
	t.Parallel()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	// Identical, harmless content. Only the name should decide.
	for _, name := range []string{"auth.json", "safe.json"} {
		if err := root.WriteFile(name, []byte("{}\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	// No server or prior refusals. Inspect what the survey prepares to send.
	got, _, err := (tree{root: root}).survey(&ledger{Surveyed: true})
	if err != nil {
		t.Fatal(err)
	}
	_, changed := got.changes["auth.json"]
	_, included := got.content["auth.json"]
	if changed || included || got.unsynced["auth.json"] != "path.secret_name" {
		t.Fatal("auth.json must be excluded locally by name")
	}
	if got.changes["safe.json"] == "" || string(got.content["safe.json"]) != "{}\n" {
		t.Fatal("safe.json must still be proposed")
	}
}
