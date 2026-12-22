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
// at first. The seventh review's A-L4, B-L15 and R7-4 added the steps and
// their order.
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
		"이 절차는 해 보지 않았다",
		"사람의 승인",
	} {
		if !strings.Contains(item, want) {
			t.Errorf("the runbook's item on undoing 00011 does not say %s", want)
		}
	}
	// The seventh review's A-L4, B-L15 and R7-4: the steps, in their
	// order. The binary goes back first; goose runs in a tree that holds
	// the 00011 file, which this one does; the version is 11 before the
	// one `goose down`, and 10 after it.
	if _, err := os.Stat("../../db/migrations/00011_audit_chain.sql"); err != nil {
		t.Fatalf("the file the runbook names: %v", err)
	}
	steps := []string{
		"(1) **서버 binary를 이전 것으로 되돌린다**",
		"(2) **00011 파일이 들어 있는 tree에서** 친다",
		"`db/migrations/00011_audit_chain.sql`이 있는지",
		"(3) `goose version`으로 지금 version이 11인지 본다. 11이 아니면 멈춘다.",
		"(4) `goose down`을 한 번 친다.",
		"(5) `goose version`으로 10이 되었는지 본다.",
	}
	at := -1
	for _, step := range steps {
		i := strings.Index(item, step)
		if i < 0 {
			t.Errorf("the runbook's item on undoing 00011 does not say %s", step)
			continue
		}
		if i < at {
			t.Errorf("the runbook's item on undoing 00011 says %s too early", step)
		}
		at = i
	}
	// goose is given no command but those, and no URL anywhere.
	for _, command := range regexp.MustCompile("`goose ([a-z-]+)").FindAllStringSubmatch(item, -1) {
		if command[1] != "version" && command[1] != "down" {
			t.Errorf("the runbook's item on undoing 00011 has goose %s", command[1])
		}
	}
	if regexp.MustCompile(`(?i)postgres(ql)?://`).MatchString(item) {
		t.Error("the runbook's item on undoing 00011 has a URL in it")
	}
}
