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
			if item != "" {
				t.Fatal("more than one rollback procedure for 00011")
			}
			item = line
		}
	}
	if item == "" {
		t.Fatal("the runbook has no item on undoing migration 00011 with goose")
	}
	// The seventh review's A-L4, B-L15 and R7-4: the steps, in their
	// order. The binary goes back first; goose runs in a tree that holds
	// the 00011 file, which this one does; the version is 11 before the
	// one `goose down`, and 10 after it.
	if _, err := os.Stat("../../db/migrations/00011_audit_chain.sql"); err != nil {
		t.Fatalf("the file the runbook names: %v", err)
	}
	steps := []string{
		"`controlplane migrate`는 올리기만 한다",
		"`github.com/pressly/goose/v3` " + string(version[1]),
		"migration 소유자 role의 접속",
		"이 절차는 해 보지 않았다",
		"사람의 승인을 받은 뒤에 한다",
		"**binary만 되돌리고 migration은 두는 쪽을 먼저 고려한다**",
		"(1) **서버 binary를 이전 것으로 되돌린다**",
		"(2) **00011 파일이 들어 있는 tree에서** 친다",
		"`db/migrations/00011_audit_chain.sql`이 있는지",
		"명령줄에 적지 않고 환경 변수로 준다",
		"`GOOSE_DRIVER=postgres`",
		"`GOOSE_DBSTRING`",
		"`GOOSE_MIGRATION_DIR=db/migrations`",
		"(3) `goose version`으로 지금 version이 11인지 본다. 11이 아니면 멈춘다.",
		"(4) `goose down`을 한 번 친다.",
		"(5) `goose version`으로 10이 되었는지 본다.",
		// The second mention explains the effect. It is not a step.
		"`goose down`은 `audit_links`",
	}
	at := -1
	for _, step := range steps {
		i := strings.Index(item, step)
		if i < 0 || strings.Count(item, step) != 1 {
			t.Errorf("the runbook's item on undoing 00011 must say %s exactly once", step)
			continue
		}
		if i < at {
			t.Errorf("the runbook's item on undoing 00011 says %s too early", step)
		}
		at = i
	}
	// Remove only the occurrences in their expected contexts. A second
	// invocation (even unquoted or with flags) must not pass as prose.
	rest := item
	for _, step := range steps {
		rest = strings.Replace(rest, step, "", 1)
	}
	for _, mention := range []string{"goose CLI", "`cmd/goose`", "goose가 읽는"} {
		rest = strings.Replace(rest, mention, "", 1)
	}
	if regexp.MustCompile(`(?i)\bgoose\b`).MatchString(rest) {
		t.Error("unexpected goose command in the rollback procedure")
	}
	// Reject other commands, including destructive SQL, in code spans.
	for _, span := range regexp.MustCompile("`[^`]*`").FindAllString(rest, -1) {
		switch span {
		case "`go.mod`", "`DownTo`", "`db/migrations/migrations_integration_test.go`", "`workers.enrollment_trace`", "`Unavailable`", "`db/migrations/00011_*.sql`", "`audit_heads`", "`audit_log`", "`(created_at, id)`":
		default:
			t.Errorf("unexpected code in the rollback procedure: %s", span)
		}
	}
	if regexp.MustCompile(`(?i)postgres(ql)?://`).MatchString(item) {
		t.Error("the runbook's item on undoing 00011 has a URL in it")
	}
}
