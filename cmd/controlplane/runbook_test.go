package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The sixth review's L-32: docs/runbooks/RECOVERY.md told the operator to
// undo migration 00011 with `goose down`, and nothing here runs that.
// `migrate` only applies migrations; the runbook says so, names the goose
// CLI of the version go.mod holds, has the owner's URL given in the
// environment rather than on the command line, and has the version looked
// at first.
func TestTheRunbookSaysWhatUndoing00011Takes(t *testing.T) {
	migrate := newMigrateCmd()
	if migrate.HasSubCommands() || migrate.Flags().HasFlags() {
		t.Fatalf("migrate has subcommands or flags now (%v): the runbook says it only applies migrations", migrate.Commands())
	}

	mod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	version := regexp.MustCompile(`(?m)^\s*github\.com/pressly/goose/v3 (v[0-9.]+)$`).FindSubmatch(mod)
	if version == nil {
		t.Fatal("go.mod requires no github.com/pressly/goose/v3")
	}
	raw, err := os.ReadFile("../../docs/runbooks/RECOVERY.md")
	if err != nil {
		t.Fatal(err)
	}
	var item string
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "- **migration 00011을 되돌린다**:") && strings.Contains(line, "goose") {
			item = line
		}
	}
	if item == "" {
		t.Fatal("the runbook has no item on undoing migration 00011 with goose")
	}
	for _, want := range []string{
		"`controlplane migrate`는 올리기만 한다",
		"`github.com/pressly/goose/v3` " + string(version[1]),
		"`GOOSE_DRIVER=postgres`",
		"`GOOSE_DBSTRING`",
		"`GOOSE_MIGRATION_DIR=db/migrations`",
		"`goose version`",
		"이 절차는 해 보지 않았다",
		"사람의 승인",
	} {
		if !strings.Contains(item, want) {
			t.Errorf("the runbook's item on undoing 00011 does not say %s", want)
		}
	}
	if regexp.MustCompile(`goose[^.]*postgres(ql)?://`).MatchString(item) {
		t.Error("the runbook puts the owner's URL on goose's command line")
	}
}
