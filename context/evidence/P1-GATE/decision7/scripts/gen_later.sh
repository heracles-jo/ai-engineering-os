#!/bin/bash
# Generates context/evidence/P1-GATE/decision7/later_commits.txt. Run from the worktree root.
echo "# ADR-029 결정 7 (다): revert commit과, 필수 task의 merge 뒤에 그 task의 파일을 건드린 main의 commit"
echo "# $(date +%F) KST, git fetch origin 뒤. 명령: python3 -I scripts/later.py < (task와 merge commit의 목록, 아래)"
echo "# 'watched'는 그 merge commit이 바꾼 파일에서 context/의 상태 문서(PROJECT_STATUS.md, HANDOFF.md, ACTIVE_TASKS.yaml 등 context/evidence/ 밖)를 뺀 것이다: 상태 문서는 task마다 다시 쓴다."
echo "# 판정에 쓴 세 가지: (1) main 끝의 내용이 merge 전의 내용으로 돌아간 파일(통째로 되돌림), (2) 그 merge가 더한 줄 가운데 main 끝의 같은 파일에 글자 그대로 없는 수, (3) 그 뒤 main의 first-parent commit 목록과 그 파일들에 대한 diffstat."
echo
echo '$ git log -1 --format=%B 7f1d88d | grep -n -i revert   (넓은 grep이 낸 commit의 본문에서 revert가 든 줄)'
git log -1 --format=%B 7f1d88d | grep -n -i revert
echo
mise exec -- python3 -I context/evidence/P1-GATE/decision7/scripts/later.py <<'LIST'
P1-000 dc3b34a
P1-005A f64c08c
P1-005B fdd9383
P1-001A 443825d
P1-001B 682f4b5 a9a578e
P1-002 879f753
P1-003A 61091c6
P1-003B 464bedd
P1-003C 835fc6d
P1-004A e996a77
P1-004D ec57500
P1-004E dfdb573
P1-002B c6d7813
P1-004B 5e8a496
P1-002C 7534096
P1-006 5d13406
P1-004C 37df047
P1-003D 9bac5d1
P1-001D 8c99c90
LIST
echo
echo "# (2)가 가장 큰 P1-002의 네 파일: 빠진 줄이 main 끝의 다른 internal/*.go에 있는가(앞뒤 공백을 뺀 줄의 대조)"
echo '$ git show --stat --format="%h %s" 61091c6 -- internal/configrepo/{pack,policy,git,manifest}.go'
git show --stat --format='%h %s' 61091c6 -- internal/configrepo/pack.go internal/configrepo/policy.go internal/configrepo/git.go internal/configrepo/manifest.go
echo '$ git ls-tree --name-only origin/main internal/configspec/'
git ls-tree --name-only origin/main internal/configspec/
mise exec -- python3 -I - <<'PY'
import subprocess
def g(*a): return subprocess.run(['git',*a],capture_output=True,text=True,check=True).stdout
pool=set()
for f in g('ls-tree','-r','--name-only','origin/main','internal/').split('\n'):
    if f.endswith('.go'): pool|=set(l.strip() for l in g('show','origin/main:'+f).split('\n'))
for f in ['internal/configrepo/pack.go','internal/configrepo/policy.go','internal/configrepo/git.go','internal/configrepo/manifest.go']:
    d=g('diff','-U0','879f753^','879f753','--',f)
    add=[l[1:].strip() for l in d.split('\n') if l.startswith('+') and not l.startswith('+++') and l[1:].strip()]
    cur=set(l.strip() for l in g('show','origin/main:'+f).split('\n'))
    miss=[l for l in add if l not in cur]
    print(f'{f}: added {len(add)}, missing in the same file {len(miss)}, of which present in some internal/*.go at origin/main {len([l for l in miss if l in pool])}')
PY
