#!/bin/bash
# Generates context/evidence/P1-GATE/decision7/not_verified_and_closed.txt. Run from the worktree root.
D=context/evidence/P1-GATE/decision7
P() { mise exec -- python3 -I "$@"; }
echo "# ADR-029 결정 7 (나): NOT_VERIFIED 셋(#24, #26, #32)과 CLOSED_UNRESOLVED 하나(#25)의 따로 한 확인"
echo "# $(date +%F) KST, git fetch origin 뒤, origin/main $(git rev-parse --short origin/main). worktree의 root에서 실행. scripts는 decision7/scripts/"
echo "# blob은 앞 10자리, patch-id는 앞 12자리. 읽기만 하는 git 명령(diff, rev-parse, merge-base, log, cat-file, show, patch-id)과 git merge-file -p(임시 파일, 저장소를 바꾸지 않는다)만 쓴다."
echo
echo '$ gh pr view <n> --json baseRefName,baseRefOid,headRefOid,mergeCommit,mergedAt,closedAt,changedFiles'
for n in 24 25 26 29 30 32 34; do gh pr view $n --json number,state,baseRefName,headRefName,baseRefOid,headRefOid,mergeCommit,mergedAt,closedAt,changedFiles --jq '"#\(.number) \(.state) base \(.baseRefName)@\(.baseRefOid[0:7]) head \(.headRefName)@\(.headRefOid[0:7]) merge \((.mergeCommit.oid//"-")[0:7]) at \(.mergedAt//.closedAt) files \(.changedFiles)"'; done
echo
echo '$ git merge-base --is-ancestor <a> <b>   (참이면 exit 0)'
for p in "64a2137 4fb73c6" "4791f49 f418d8e" "eedf860 076edb9" "eedf860 d566531" "9007a00 d566531" "4791f49 d566531"; do a=${p% *}; b=${p#* }; git merge-base --is-ancestor $a $b; echo "$a ancestor of $b: exit $?"; done
echo '$ git rev-parse d566531^{tree} 4791f49^{tree} 64a2137^{tree} 4fb73c6^{tree} b84bb93^{tree}'; git rev-parse 'd566531^{tree}' '4791f49^{tree}' '64a2137^{tree}' '4fb73c6^{tree}' 'b84bb93^{tree}' | cut -c1-12
echo '$ git log -1 --format="%h parent %p %s" <main commit>'; for c in dfdb573 5e8a496 a444915 7534096 5d13406; do git log -1 --format='%h parent %p %s' $c; done
echo
echo "================ #24 (P1-004E): PR의 변경 그대로를 #29가 main dfdb573에 넣었다"
echo '$ python3 -I scripts/cmp.py "#24 vs #29" 69f3aa2 64a2137 dfdb573'
P $D/scripts/cmp.py "#24 vs #29" 69f3aa2 64a2137 dfdb573
echo
echo "================ #32 (P1-002C): main에 곧장 squash. 도구가 NOT_VERIFIED인 까닭"
echo '$ python3 -I scripts/cmp.py "#32" 5e8a496 26385c8 7534096'
P $D/scripts/cmp.py "#32" 5e8a496 26385c8 7534096
echo '$ python3 -I scripts/m3.py "#32" 5e8a496 26385c8 a444915 7534096 -- context/ACTIVE_TASKS.yaml context/HANDOFF.md'
P $D/scripts/m3.py "#32" 5e8a496 26385c8 a444915 7534096 -- context/ACTIVE_TASKS.yaml context/HANDOFF.md
echo '$ git diff --stat 5e8a496 a444915 -- context/ACTIVE_TASKS.yaml context/HANDOFF.md   (#31이 #32보다 먼저 main에 들어가 두 파일을 바꿨다)'
git diff --stat 5e8a496 a444915 -- context/ACTIVE_TASKS.yaml context/HANDOFF.md
echo
echo "================ #26 (P1-006): base branch로 merge. 그 변경은 리뷰를 더 받아 #34로 main 5d13406에 들어갔다"
echo '$ python3 -I scripts/cmp.py "#26 vs #34" eedf860 4791f49 5d13406   (PR head와 main commit을 바로 대어 본 것)'
C26=$(mktemp)
P $D/scripts/cmp.py "#26 vs #34" eedf860 4791f49 5d13406 > $C26
sed -n '1,8p' $C26
echo "(main commit이 더 바꾼 파일의 이름은 줄였다. 그 가운데 context/evidence/P1-006/ 아래가 $(comm -13 <(git diff --name-only eedf860 4791f49|sort) <(git diff --name-only 7534096 5d13406|sort) | grep -c '^context/evidence/P1-006/')개이고 나머지는 아래 명령으로 낸다)"
echo '$ comm -13 <(git diff --name-only eedf860 4791f49|sort) <(git diff --name-only 7534096 5d13406|sort) | grep -v "^context/evidence/P1-006/"'
comm -13 <(git diff --name-only eedf860 4791f49|sort) <(git diff --name-only 7534096 5d13406|sort) | grep -v '^context/evidence/P1-006/' 
sed -n '/^status |/,$p' $C26; rm -f $C26
echo '$ python3 -I scripts/chain.py ... eedf860 4791f49 f418d8e 7534096 5d13406   (A: PR head -> 리뷰받은 끝 f418d8e, B: 그 끝 -> main commit)'
P $D/scripts/chain.py "#26 (P1-006) -> P1-006-1 tip f418d8e -> #34 main 5d13406" eedf860 4791f49 f418d8e 7534096 5d13406
echo '$ git log --format="%h %s" 2f0cb5b ^f418d8e ^7534096 -- <B가 DIFFERS이거나 손으로 푼 파일>   (P1-006-2 branch에서 그 파일을 바꾼 commit. 2f0cb5b는 #34의 head)'
git log --format='%h %s' 2f0cb5b ^f418d8e ^7534096 -- context/evidence/P1-006/README.md docs/adr/ADR-025.md scripts/compose.py .github/workflows/ci.yml cmd/controlplane/main_test.go | cut -c1-140
echo '$ python3 -I scripts/added.py eedf860 f418d8e 5d13406 -- <손으로 푼 파일>   (리뷰받은 변경이 더한 줄이 main commit에 글자 그대로 있는가)'
P $D/scripts/added.py eedf860 f418d8e 5d13406 -- .github/workflows/ci.yml cmd/controlplane/main_test.go context/ACTIVE_TASKS.yaml context/HANDOFF.md context/PROJECT_STATUS.md
echo '$ git show 7534096:.github/workflows/ci.yml | grep -c "GOCACHE=$base|MISE_CEILING"   (빠진 XDG_CACHE_HOME 줄이 들어 있던 self-hosted runner의 env 묶음이 main에 남아 있는가: 0이면 없다)'
git show 7534096:.github/workflows/ci.yml | grep -c 'GOCACHE=$base\|MISE_CEILING'
echo
echo "================ #25 (P1-004B + #26): 닫힌 미병합 PR. P1-004B 부분은 #30이 main 5e8a496에, P1-006 부분은 #34가 main 5d13406에 넣었다"
echo '$ git diff --name-only 9007a00 d566531 | wc -l; git diff --name-only 9007a00 eedf860 | wc -l; git diff --name-only eedf860 d566531 | wc -l'
git diff --name-only 9007a00 d566531 | wc -l; git diff --name-only 9007a00 eedf860 | wc -l; git diff --name-only eedf860 d566531 | wc -l
echo '$ comm -3 <(git diff --name-only 9007a00 d566531|sort) <((git diff --name-only 9007a00 eedf860; git diff --name-only eedf860 d566531)|sort -u)   (빈 출력이면 48 files는 두 부분의 합집합이다)'
comm -3 <(git diff --name-only 9007a00 d566531|sort) <( (git diff --name-only 9007a00 eedf860; git diff --name-only eedf860 d566531) | sort -u)
echo '$ python3 -I scripts/chain.py ... 9007a00 eedf860 076edb9 d4c4699 5e8a496'
P $D/scripts/chain.py "#25 P1-004B part (9007a00..eedf860) -> P1-004B-1 tip 076edb9 -> #30 main 5e8a496" 9007a00 eedf860 076edb9 d4c4699 5e8a496
echo '$ git log --format=%h a50a524 ^076edb9 ^d4c4699 -- <파일>   (P1-004B-2 branch에서 그 파일을 바꾼 commit. a50a524는 #30의 head)'
for f in cmd/controlplane/main.go internal/controlplane/auth.go context/evidence/P1-004B/README.md docs/adr/ADR-024.md cmd/controlplane/main_test.go docs/security/THREAT_MODEL.md; do echo "$f: $(git log --format=%h a50a524 ^076edb9 ^d4c4699 -- $f | tr '\n' ' ')"; done
echo '$ git show --format="%h %s" -s 9f770e1 9c3226d'; git show --format='%h %s' -s 9f770e1 9c3226d
echo '# main.go, auth.go: git merge-file -p <d4c4699> <9007a00> <076edb9>의 결과와 5e8a496의 차이, 그리고 9c3226d가 그 파일에 한 것'
T=$(mktemp -d); for f in cmd/controlplane/main.go internal/controlplane/auth.go; do git show d4c4699:$f > $T/o; git show 9007a00:$f > $T/b; git show 076edb9:$f > $T/t; git show 5e8a496:$f > $T/m; git merge-file -p $T/o $T/b $T/t > $T/x; echo "-- $f (merge-file exit $?), diff <3-way 결과> <5e8a496>:"; diff $T/x $T/m; echo "-- 9c3226d의 $f 변경 (바뀐 줄만):"; git diff 9f770e1 9c3226d -- $f | grep '^[-+][^-+]'; done; rm -r $T
echo '$ python3 -I scripts/added.py 9007a00 076edb9 5e8a496 -- <손으로 푼 파일>'
P $D/scripts/added.py 9007a00 076edb9 5e8a496 -- cmd/controlplane/main_test.go docs/security/THREAT_MODEL.md context/ACTIVE_TASKS.yaml context/HANDOFF.md context/PROJECT_STATUS.md
