#!/bin/bash
# Generates context/evidence/P1-GATE/decision7/delivery_check.txt. Run from the worktree root.
echo "# ADR-029 결정 7 (가): task마다 main의 commit, 그 commit의 CI, PR head의 CI, 리뷰와 승인의 출처"
echo "# $(date +%F) KST, git fetch origin 뒤 origin/main $(git rev-parse --short origin/main). gh는 읽기만 한다."
echo
echo '$ git log --first-parent origin/main --format="%h|%p|%s" | awk -F"|" "{n=split(\$2,a,\" \"); print n, \$3 ~ /\\(#[0-9]+\\)$/}" | sort | uniq -c   (부모 수, 제목이 (#n)으로 끝나는가)'
git log --first-parent origin/main --format='%h|%p|%s' | awk -F'|' '{n=split($2,a," "); print n, ($3 ~ /\(#[0-9]+\)$/)}' | sort | uniq -c
echo
echo '$ gh run list --commit <main commit> --branch main   (merge 뒤 main의 CI)'
for s in dc3b34a f64c08c fdd9383 443825d 682f4b5 a9a578e 879f753 61091c6 464bedd 835fc6d 5e8a496 a444915 7534096 5d13406 37df047 7f1d88d d4c4699; do
  r=$(gh run list --commit "$(git rev-parse $s)" --branch main --json databaseId,event,status,conclusion --jq 'map("\(.databaseId) \(.event) \(.status)/\(.conclusion)")|join("; ")')
  echo "$s $(git log -1 --format=%s $s | grep -o '(#[0-9]*)$'): ${r:-none}"
done
echo '$ gh run view 50982410803 --json jobs   (a444915의 cancelled run의 job)'
gh run view 50982410803 --json jobs --jq '.jobs[]|"\(.name): \(.status)/\(.conclusion)"'
echo
echo '$ gh run list --commit <PR head>   (merge된 head의 CI)'
for n in 30 31 32 34 35; do h=$(gh pr view $n --json headRefOid --jq .headRefOid); echo "#$n head ${h:0:7}: $(gh run list --commit $h --json databaseId,event,conclusion --jq 'map("\(.databaseId) \(.event) \(.conclusion)")|join("; ")')"; done
echo
echo '$ gh pr view <n> --json mergedAt,mergedBy   (mergedBy는 계정 이름 대신 owner/other로 적는다: agent와 소유자가 같은 계정을 쓴다)'
for n in 30 31 32 34 35; do gh pr view $n --json number,mergedAt,mergedBy --jq '"#\(.number) mergedAt \(.mergedAt) mergedBy \(if .mergedBy.login == "heracles-jo" then "owner-account" else "other" end)"'; done
echo
echo '$ gh pr view <n> --json comments,reviews --jq "comments \(.comments|length) reviews \(.reviews|length)"'
for n in 30 31 32 34 35; do echo "#$n $(gh pr view $n --json comments,reviews --jq '"comments \(.comments|length) reviews \(.reviews|length)"')"; done
echo
echo "# 리뷰의 마지막 판정: PR 본문의 줄(gh pr view <n> --json body). 줄 번호는 본문의 것"
echo '--- #30'; gh pr view 30 --json body --jq .body | grep -n 'de88c86..a50a524\|^| `076edb9`\|옮긴 diff (`7f1d88d' | cut -c1-400
echo '--- #31'; gh pr view 31 --json body --jq .body | grep -n '3차 `bf0eb0d`\|`20062c5`' | cut -c1-500
echo '$ git diff --stat bf0eb0d 20062c5 -- scripts/pr-audit.py scripts/test_pr_audit.py context/audits/pr_audit_mutations.py docs/adr/ADR-029.md   (빈 출력: #31의 리뷰받은 commit 뒤 merge가 task의 파일을 바꾸지 않았다)'
git diff --stat bf0eb0d 20062c5 -- scripts/pr-audit.py scripts/test_pr_audit.py context/audits/pr_audit_mutations.py docs/adr/ADR-029.md
echo '--- #32'; gh pr view 32 --json body --jq .body | grep -n '확인 리뷰' | cut -c1-500
echo '--- #34'; gh pr view 34 --json body --jq .body | grep -n '2차: `c7c0c7b..2f0cb5b`' | cut -c1-500
echo '--- #35'; gh pr view 35 --json body --jq .body | grep -n '`6dd8947..0d001d1`' | cut -c1-500
echo
echo "# 승인의 출처를 찾은 명령"
echo '$ grep -n "^[0-9]\. PR #\|#30" context/audits/2026-12-22_OWNER_INSTRUCTION_9.md'
grep -n '^[0-9]\. PR #\|#30' context/audits/2026-12-22_OWNER_INSTRUCTION_9.md
echo '$ grep -rn "#30" context/audits/   (#30의 승인 문구를 찾은 곳)'
grep -rn '#30' context/audits/ | cut -c1-160
echo '$ gh pr view 30 --json body --jq .body | grep -n "승인" | head -3'
gh pr view 30 --json body --jq .body | grep -n '승인' | head -3 | cut -c1-200
