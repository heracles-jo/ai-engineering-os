#!/usr/bin/env python3
"""OPS-015 evidence: checks of the documents this task changed.

Read-only. Not a gate: CI does not run it and nothing depends on its exit
code. It reads only files of this repository.

  1. The recorded owner instructions 34 and 35: size and SHA-256 of the
     text inside the ```text block, against the values measured on the
     text as it was received (the received files are not in the
     repository: the values below are what the author measured on them).
  2. Reference analysis: every table row has the column count of its
     header; the verdicts of sections 1-5 are counted and compared, each
     section with its own row and the sum with the last row, of the table
     under "8-9항의 수"; in section 5 the ideas of 5.6 are the rows of
     5.8, the lists in the sentence under the table of 5.8 are the rows
     with those verdicts, the task table of 5.9 agrees with the task
     column of 5.8, and the requirement ids of 5.8 are the ids listed in
     5.9.
  3. Table rows of the other documents changed: column counts.
  4. Relative links of the documents changed: the target exists.
  5. Sentences quoted from owner instruction 35: each one is in the
     recorded text (whitespace-normalised) and is used in a document.
  6. The tasks named for Reference E in ADR-039 (the dated note) and in
     the task catalogue are the tasks of the table of 5.9.
  7. context/evidence/OPS-015/review_findings.json: it parses, reviewer
     and id together are unique, severities and dispositions are of the
     known kinds; every finding of an earlier round carries the status
     its reviewer gave it in the last round, and a finding is recorded
     as closed only where that status is "closed"; the statement re-check table of
     the README has the numbers its summary line says.
  8. With a base revision as argument: the paths changed since it, and
     whether any of them is a path this task must not touch. Until review
     round 6 the four record files (the registry, the task list, HANDOFF
     and PROJECT_STATUS) were on that list, because another change was
     editing them; the record application after round 6 is in those
     files, so they are now listed as RECORDS and looked at by 14.
  9. cite_ranges.py (beside this file): no citation of the form
     `file:lines` lies outside the ranges section 5.2 of the Reference
     analysis records as read.
 10. With a base revision as argument: sweep.py check (beside this
     file), on the commits review rounds 2, 3, 4, 5, 6 and 7 saw and on the
     working tree: every listed sentence has a recorded result.
 11. The three tables kept after review round 3. load_bearing.tsv: every
     sentence of sections 5.3-5.5 of the Reference analysis as round 3
     saw it has one row, what was done is one of five kinds, a sentence
     that was removed or reduced names no row resting on it and a
     sentence that stays names one; the numbers are those of the
     README's summary line. branches.tsv and flows.tsv: numbered rows of
     the header's width, and the numbers of the README's summary lines
     (for branches.tsv also how many rows the re-check changed again).
     Reference analysis 5.4-5.5: every top-level bullet names the rows
     that rest on it or says it is not analysed further, and every row
     of the two tables with a "기대는 줄" column fills it.
 12. The table of conclusions kept after review round 4
     (conclusions.tsv): eleven columns (two added after round 5: see
     13), unique ids in five groups (V for
     the 25 verdict rows of 5.8, S, G, A, K), the two columns with a
     fixed vocabulary hold only those words, the two agree (a conclusion
     whose effect lay in lines not read is not left as it was; a row
     where something was done says what), and the numbers are those of
     the README's two summary lines.
 13. After review round 5, what Reference E does is stated in one place
     (sections 5.1-5.5 and 5.7 of the Reference analysis) and the items
     of 5.4-5.5 carry numbers (동-n). The numbers run from 1 without a
     gap and each is marked once; e_statements.tsv has one row per
     number with every column filled, a method of the fixed vocabulary,
     and "what was narrowed" exactly where the method is not "answered
     from the lines read"; every number named in the changed documents
     and the tables is a marked one; the two columns added to
     conclusions.tsv hold a known item or "해당 없음" and one of four
     words; with a base revision as argument, no sentence of the working
     tree's sweep list outside the one place is recorded as "backed by
     lines" and every "points to an item" names a marked item;
     b_uses.tsv has one row per occurrence of the mark (b) in section 5,
     each quoting text that is in section 5; the numbers are those of
     the README's three summary lines.
 14. The record application (after review round 6): both record files
     parse as JSON without a repeated key; the three registry items this
     task added are there, are the only items whose source_task is
     OPS-015, and are open questions for the owner (NEEDS_APPROVAL,
     `decision`, pending, naming no task); the task record OPS-015 is
     there once, is not DONE while `merged` is not YES, carries the
     eight delivery values, names no backlog ids, and its review value
     names the head of every round of the ledger; every record file
     names the task; ADR-039 and the README name the three items and
     the gap analysis the two it speaks of (the ids are read from
     REGISTRY_ITEMS in every one of these comparisons: after review
     round 7 the pair for the gap analysis is no longer written out a
     second time). Whether the items are
     classified rightly, and whether the registry's own rules hold, is
     not tested here: the second is what
     context/evidence/OPS-009/registry_rules_check.py reads.

9, 10, 11, 12 and 13 compare documents with documents and with the
author's recorded results. Like the rest, they never open the clone of
Reference E: that a row of those tables is right is the author's
reading. 12 does not test whether the conclusions were picked rightly,
whether the two questions were answered rightly, or whether the lines
named were read. 13 does not test whether an item's text is right,
whether the answers to the five questions are right, whether a sentence
that points to an item says no more than the item, or whether the item
a conclusion names is the one that carries it. Review round 6 showed what
that leaves open: for "points to an item" 13 reads the basis column of
the results file, not the sentence, so a sentence that restates more than
its item, or names the wrong item, passes; a sentence recorded as
"qualified" or "not about E", and a sentence the sweep does not select,
are outside this check altogether (README, limits 32 and 33).

What it does not check is listed in the README beside this file ("checks.py가
보지 않는 것"). In short: it never opens the clone of Reference E, so no
statement about E and no citation is tested here.

Usage: python3 context/evidence/OPS-015/checks.py [<base revision>]
"""
import collections
import hashlib
import json
import pathlib
import re
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(subprocess.check_output(
    ['git', 'rev-parse', '--show-toplevel'], cwd=str(HERE)).decode().strip())

AUDITS = {
    'context/audits/2026-12-24_OWNER_INSTRUCTION_34.md':
        (6018, 'ab550664da37be5e6e4b2a53f5f7b2694277cdb1c21b7438526e429ffa8190d7'),
    'context/audits/2026-12-24_OWNER_INSTRUCTION_35.md':
        (14747, '728cebb98d9b1f9f092247b45ba711d994d547274c7659226a3fae0aa63fb4b1'),
}
RA = 'docs/architecture/REFERENCE_ANALYSIS.md'
REVIEWED_ROUND_2 = '857d687'
REVIEWED_ROUND_3 = '6a24eab'
REVIEWED_ROUND_4 = '720a888'
REVIEWED_ROUND_5 = 'c035415'
REVIEWED_ROUND_6 = '07d32a6'
REVIEWED_ROUND_7 = '743d07a'
CHANGED = [
    'context/audits/2026-12-24_OWNER_INSTRUCTION_34.md',
    'context/audits/2026-12-24_OWNER_INSTRUCTION_35.md',
    'context/evidence/OPS-015/README.md',
    'docs/TASK_CATALOG.md',
    'docs/adr/ADR-039.md',
    'docs/architecture/COMMAND_CENTER_GAP.md',
    RA,
]
# Record files the record application after review round 6 writes to: the
# three registry items, the task record, the hand-over and status entries and
# the audit report's section and numbers. They are not among CHANGED: 3, 4 and
# 5 read the documents of the task, and these files hold other tasks' text.
RECORDS = [
    'context/BACKLOG.yaml', 'context/ACTIVE_TASKS.yaml', 'context/HANDOFF.md',
    'context/PROJECT_STATUS.md', 'context/audits/2026-12-23_BACKLOG_AUDIT.md',
]
# The registry items of this task, in this order: the seven analysis views,
# user-made alert rules and webhook delivery, the Kanban-style board. This is
# the one place in this script that holds the ids. They were BL-271, BL-272
# and BL-273 at the commit review round 7 saw (743d07a); another change
# reached main first and took BL-271, so each moved by one.
REGISTRY_ITEMS = ['BL-272', 'BL-273', 'BL-274']
# The two of them the gap analysis names (its Screen row): the analysis views
# and the board.
REGISTRY_ITEMS_IN_GAP = [REGISTRY_ITEMS[0], REGISTRY_ITEMS[2]]
# Paths this task must not change (the task's instructions). The first four
# of RECORDS were here until the record application.
FORBIDDEN = [
    'AGENTS.md', 'CLAUDE.md', 'GEMINI.md', 'Makefile', 'prompts/', 'policies/',
    '.github/', 'scripts/', 'context/gates/', 'docs/TRACEABILITY.csv',
    'docs/PROJECT_CONSTITUTION.md', 'docs/adr/ADR-036.md',
    'docs/adr/ADR-038.md', 'docs/specifications/', 'api/', 'db/', 'cmd/',
    'internal/', 'web/',
]
QUOTES = """
다음 프로젝트를 다섯 번째 Reference로 추가하는 것을 승인한다.
기존 공식 Reference 목록을 다음과 같이 유지 및 확장한다.
Reference E에도 기존 A~D와 동일한 Reference 기반 분석 및 구현 정책을 적용한다.
기존 Reference를 삭제하거나 대체하지 않는다.
Reference E는 이번 분석 이후에도 P2부터 P7까지 기존 A~D와 동일한 공식 Reference로 유지한다.
기존 ADR-039의 Reference 기반 구현 정책을 동일하게 적용한다.
기존 문서의 공통 정책이 Reference E를 이미 포괄한다면 정책을 중복 작성하지 않고 해당 정책을 참조한다
동일한 Reference 활용 정책을 계승한다
관련 개발 Task 착수 시
해당 기능에 관련된 Reference A~E 식별
기존 기술 분석 결과와 분석 Commit 확인
실제 관련 Source Code 및 Test Code 확인
기존 AEOS 설계 및 구현과 비교
기술적으로 적합한 방식 선정
AEOS에 맞는 독립적인 설계 및 구현
단위, 통합, 회귀 및 장애 상황 테스트
채택 여부와 기술적 판단 근거 기록
동일 Commit과 동일 기능에 대해 이미 충분히 분석한 기록이 있다면 기존 분석을 재사용한다.
변경된 부분과 근거가 부족한 부분만 추가 분석한다.
모든 Task마다 다섯 프로젝트 전체를 반복적으로 분석하지 않는다.
Reference를 검토했다는 사실만으로 작업을 완료하지 않으며 실제 AEOS 구현 및 테스트 결과로 판단한다.
검증되지 않은 외부 설치 Script 실행 금지
Reference E의 구현 언어나 Database, Framework를 그대로 도입하지 않는다
CLI 내부 비공개 데이터 및 세션 파일 직접 분석 금지
Terminal 출력 문자열만으로 실행 상태 확정 금지
Provider의 공식 CLI, SDK, Hook, API 우선
기존 인증, 권한, 감사 및 Tenant 격리
전체 대화 및 민감한 Prompt의 기본 수집 금지
기존 요구사항을 넘어서는 신규 기능은 기존 Backlog 및 승인 정책에 따라 분류한다.
기존 Q1~Q30 변경, 새로운 외부 의존성 도입, 보안 경계 변경, 신규 과금 및 Breaking Change는 기존 별도 승인 정책을 유지한다.
Reference E 추가, 기술 분석, 기존 설계 구체화, 관련 문서 및 Task 반영, Commit, Push, PR 생성과 기존 검증 조건 충족 후 Merge
이번 요청은 기존 개발 목표나 우선순위를 변경하는 지시가 아니다.
기존 PR #52 및 이후 변경사항의 실제 main 반영 여부를 확인한 후 기존 정책과 문서를 재사용한다.
이번 작업을 독립적인 대규모 분석 프로젝트로 확대하지 않는다.
실제로 확인하지 않은 구현이나 동작을 확인한 것으로 기록하지 않는다.
다음 관점에서 기술적으로 분석한다
""".strip().splitlines()
VERDICTS = ['채택', '바꿔서 채택', '채택하지 않음', '대응하는 결정 없음', '갈림']
failed = []


def read(path):
    return (ROOT / path).read_text(encoding='utf-8')


def fail(what):
    failed.append(what)
    print('  FAIL:', what)


def tables(path):
    """(tables, rows whose column count differs from the header's)."""
    lines = read(path).splitlines()
    n_tables = bad = i = 0
    while i < len(lines):
        head = lines[i].lstrip().startswith('|')
        if head and i + 1 < len(lines) and re.match(r'^\s*\|[-| :]+\|\s*$', lines[i + 1]):
            want = lines[i].count('|') - lines[i].count('\\|')
            n_tables += 1
            while i < len(lines) and lines[i].lstrip().startswith('|'):
                if lines[i].count('|') - lines[i].count('\\|') != want:
                    bad += 1
                    print('  COLS %s:%d' % (path, i + 1))
                i += 1
        else:
            i += 1
    return n_tables, bad


print('1. recorded owner instructions')
for path, (size, digest) in AUDITS.items():
    raw = (ROOT / path).read_bytes()
    start = raw.index(b'\n```text\n') + len(b'\n```text\n')
    body = raw[start:-len(b'```\n')]
    same = raw.endswith(b'```\n') and len(body) == size and hashlib.sha256(body).hexdigest() == digest
    print('  %s: block %d bytes, sha256 %s: %s' % (
        path.rsplit('/', 1)[1], len(body), hashlib.sha256(body).hexdigest()[:16],
        'same as received' if same else 'DIFFERENT'))
    if not same:
        fail('verbatim ' + path)

print('2. reference analysis')
text = read(RA)
n, bad = tables(RA)
print('  tables %d, rows with a wrong column count %d' % (n, bad))
if bad:
    fail('columns ' + RA)
parts = re.split(r'\n## (\d)\. ', text)
total = collections.Counter()
rows_all = 0
section5 = None
ROW_NAMES = {'1': 'Overseer', '2': 'Trizano', '3': 'Paseo', '4': 'Agent Dashboard',
             '5': 'Claude Code Agent Monitor'}
for k in range(1, len(parts), 2):
    num, body = parts[k], parts[k + 1]
    count = collections.Counter()
    ideas = collections.OrderedDict()
    for line in body.splitlines():
        if not re.match(r'^\| \*\*(참|피)-\d+\*\* ', line):
            continue
        cells = [c.strip() for c in line.strip().strip('|').split(' | ')]
        verdict = cells[2] if num == '5' else cells[1]
        if verdict not in VERDICTS:
            fail('verdict %r in section %s' % (verdict, num))
        count[verdict] += 1
        ideas[re.match(r'\*\*((?:참|피)-\d+)\*\*', cells[0]).group(1)] = cells
    mine = [len(ideas)] + [count[v] for v in VERDICTS]
    printed = re.search(r'^\| %s \|(.*)\|$' % re.escape(ROW_NAMES[num]), text, flags=re.M)
    theirs = [int(x) for x in printed.group(1).split('|')] if printed else None
    print('  section %s: %d ideas %s, its row says %s' % (
        num, len(ideas), [count[v] for v in VERDICTS], theirs))
    if mine != theirs:
        fail('row of section ' + num)
    total.update(count)
    rows_all += len(ideas)
    if num == '5':
        section5 = (ideas, body)
got = [rows_all] + [total[v] for v in VERDICTS]
row = re.search(r'^\| 합 \|(.*)\|$', text, flags=re.M).group(1)
want = [int(x) for x in row.split('|')]
print('  sum %s, the table says %s' % (got, want))
if got != want:
    fail('totals')
ideas5, body5 = section5
six = re.findall(r'^- \*\*((?:참|피)-\d+)\*\*', body5, flags=re.M)
print('  5.6 ideas %d, the same as the rows of 5.8: %s' % (len(six), six == list(ideas5)))
if six != list(ideas5):
    fail('5.6 and 5.8')
sentence = re.search(r'^수: 생각 25개 가운데.*$', body5, flags=re.M).group(0)
none_listed = re.findall(r'(?:참|피)-\d+', re.search(r'대응하는 결정 없음: ([^.]*)\.', sentence).group(1))
split_listed = []
for m in re.finditer(r'갈림\([^)]*\)[^:]*: ([^.]*)\.', sentence):
    split_listed += re.findall(r'(?:참|피)-\d+', m.group(1))
none_rows = [k for k, c in ideas5.items() if c[2] == '대응하는 결정 없음']
split_rows = [k for k, c in ideas5.items() if c[2] == '갈림']
print('  5.8 sentence: 대응하는 결정 없음 %d listed / %d rows, 갈림 %d listed / %d rows' % (
    len(none_listed), len(none_rows), len(split_listed), len(split_rows)))
if none_listed != none_rows or sorted(split_listed) != sorted(split_rows) or len(set(split_listed)) != len(split_listed):
    fail('lists in the sentence under 5.8')
block = re.search(r'\| task \| 다시 볼 생각\(위 표의 줄\) \|\n\|---\|---\|\n((?:\|.*\n)+)', body5).group(1)
table = {}
for line in block.splitlines():
    task, rest = [c.strip() for c in line.strip().strip('|').split(' | ', 1)]
    table[task] = set(re.findall(r'(?:참|피)-\d+', rest))
column = collections.defaultdict(set)
for name, cells in ideas5.items():
    for task in re.findall(r'P\d-\d{3}', cells[-1]):
        column[task].add(name)
mismatch = [t for t in sorted(set(table) | set(column)) if table.get(t, set()) != column.get(t, set())]
print('  5.9 tasks %d (%s), tasks that differ from the task column of 5.8: %s' % (
    len(table), ', '.join(sorted(table)), mismatch or 'none'))
if mismatch:
    fail('5.9 task table')
reqs = set()
for cells in ideas5.values():
    reqs |= set(re.findall(r'(?:CC|XP|PV)-\d\d', cells[-2]))
listed = set(re.findall(r'(?:CC|XP|PV)-\d\d', re.search(
    r'- Requirement ID\(PRD "하위 요구사항"\): (.*)', body5).group(1)))
print('  requirement ids of 5.8: %s, the same as the list in 5.9: %s' % (
    ', '.join(sorted(reqs)), reqs == listed))
if reqs != listed:
    fail('requirement ids')

print('3. tables of the other documents changed')
for path in CHANGED:
    if path == RA or not (ROOT / path).exists():
        continue
    n, bad = tables(path)
    print('  %s: tables %d, rows with a wrong column count %d' % (path, n, bad))
    if bad:
        fail('columns ' + path)

print('4. relative links of the documents changed')
links = dead = 0
for path in CHANGED:
    if not (ROOT / path).exists():
        print('  (not there: %s)' % path)
        continue
    body = re.sub(r'```.*?```', '', read(path), flags=re.S)
    for m in re.finditer(r'\[[^\]]*\]\(([^)\s]+)\)', body):
        target = m.group(1).split('#')[0]
        if re.match(r'^[a-z]+:', m.group(1)) or not target:
            continue
        links += 1
        if not ((ROOT / path).parent / target).exists():
            dead += 1
            print('  DEAD %s -> %s' % (path, m.group(1)))
print('  relative links %d, dead %d' % (links, dead))
if dead:
    fail('dead links')

print('5. sentences quoted from owner instructions 34 and 35')
norm = lambda s: re.sub(r'\s+', ' ', s).strip()
source = norm(''.join(read(p) for p in AUDITS))
docs = [read(p) for p in CHANGED if (ROOT / p).exists() and 'audits/' not in p]
missing = [q for q in QUOTES if norm(q) not in source]
unused = [q for q in QUOTES if not any(q in d for d in docs)]
print('  quotes %d, not in the recorded text %d, not used in a document %d' % (
    len(QUOTES), len(missing), len(unused)))
for q in missing:
    fail('quote not in the instruction: ' + q)
for q in unused:
    fail('quote not used: ' + q)

print('6. tasks named for Reference E')
adr = read('docs/adr/ADR-039.md')
note = re.search(r'\*\*E에 대해서는\*\*.*?를 든다', adr, flags=re.S).group(0)
adr_tasks = set(re.findall(r'P\d-\d{3}', note))
cat = read('docs/TASK_CATALOG.md')
cat_tasks = set(re.findall(r'P\d-\d{3}', re.search(r'그 표가 드는 task는 (.*?)다\.', cat).group(1)))
print('  5.9 table %d, ADR-039 note %d, task catalogue %d: %s' % (
    len(table), len(adr_tasks), len(cat_tasks),
    'the same' if set(table) == adr_tasks == cat_tasks else 'DIFFERENT'))
if not (set(table) == adr_tasks == cat_tasks):
    fail('task lists')

print('7. review findings and the statement re-check table')
ledger = json.loads(read('context/evidence/OPS-015/review_findings.json'))
keys = [(f['reviewer'], f['id']) for f in ledger['findings']]
by = collections.Counter((f['reviewer'], f['severity']) for f in ledger['findings'])
ok = (len(set(keys)) == len(keys)
      and all(f['severity'] in ('high', 'medium', 'low') for f in ledger['findings'])
      and all(f['disposition'].get('kind') in ('fixed', 'closed_by_reviewer', 'not_in_this_batch')
              for f in ledger['findings'])
      and all(f['round'] in [r['round'] for r in ledger['rounds']] for f in ledger['findings']))
last = max(r['round'] for r in ledger['rounds'])
status = collections.Counter()
for f in ledger['findings']:
    given = [s for s in f.get('reviewer_status', []) if s['round'] == last]
    if f['round'] < last:
        # an earlier finding: the reviewer's own status of the last round decides
        if len(given) != 1 or given[0]['status'] not in ('closed', 'open'):
            ok = False
            continue
        closed = f['disposition']['kind'] == 'closed_by_reviewer'
        if closed != (given[0]['status'] == 'closed'):
            ok = False
        status[(f['reviewer'], given[0]['status'])] += 1
    elif f['disposition']['kind'] == 'closed_by_reviewer':
        ok = False  # a finding of the last round cannot have been closed yet
print('  rounds %s' % [(r['round'], r['head'], sorted(r['verdicts'].items())) for r in ledger['rounds']])
print('  findings %d %s, observations %d: %s' % (
    len(keys), sorted(by.items()), len(ledger['observations']), 'well formed' if ok else 'MALFORMED'))
print('  status the reviewers gave in round %d to earlier findings: %s' % (last, sorted(status.items())))
print('  author dispositions: %s' % sorted(collections.Counter(
    f['disposition']['kind'] for f in ledger['findings']).items()))
if not ok:
    fail('review_findings.json')
readme = read('context/evidence/OPS-015/README.md')
results = collections.Counter()
for line in readme.splitlines():
    m = re.match(r'^\| S-\d+ \|.*\| (그대로다|고쳤다|주장을 낮췄다|다시 읽지 않았다)[^|]*\|$', line)
    if m:
        results[m.group(1)] += 1
said = re.search(r'문장 (\d+)개: 그대로다 (\d+), 고쳤다 (\d+), 주장을 낮췄다 (\d+), 다시 읽지 않았다 (\d+)', readme)
have = [sum(results.values())] + [results[k] for k in ('그대로다', '고쳤다', '주장을 낮췄다', '다시 읽지 않았다')]
print('  statement rows %s, the summary line says %s' % (have, [int(x) for x in said.groups()] if said else None))
if not said or have != [int(x) for x in said.groups()]:
    fail('statement re-check table')

if len(sys.argv) > 1:
    base = sys.argv[1]
    print('8. paths changed since %s' % base)
    names = subprocess.check_output(
        ['git', 'diff', '--name-only', base], cwd=str(ROOT)).decode().split()
    names += subprocess.check_output(
        ['git', 'ls-files', '-o', '--exclude-standard'], cwd=str(ROOT)).decode().split()
    for name in sorted(set(names)):
        hit = [f for f in FORBIDDEN if name == f or (f.endswith('/') and name.startswith(f))]
        print('  %s%s' % (name, '   <- MUST NOT CHANGE' if hit else ('   (record file)' if name in RECORDS else '')))
        if hit:
            fail('changed ' + name)
    stat = subprocess.check_output(
        ['git', 'diff', '--numstat', base, '--'] + [p for p in CHANGED if 'evidence' not in p and 'audits' not in p] + RECORDS,
        cwd=str(ROOT)).decode().split('\n')
    for line in stat:
        if line:
            added, removed, name = line.split('\t')
            print('  %s: +%s -%s' % (name, added, removed))

print('9. citations and the ranges recorded as read (cite_ranges.py)')
run = subprocess.run([sys.executable, str(HERE / 'cite_ranges.py')], capture_output=True, text=True)
for line in run.stdout.splitlines():
    if line.startswith(('본 인용', '5.2의 범위 밖', 'RESULT')) or (run.returncode and line.startswith('  ')):
        print('  ' + line)
if run.returncode:
    fail('cite_ranges.py')

if len(sys.argv) > 1:
    print('10. sentences with an absolute word and their recorded results (sweep.py)')
    for rev in (REVIEWED_ROUND_2, REVIEWED_ROUND_3, REVIEWED_ROUND_4, REVIEWED_ROUND_5,
                REVIEWED_ROUND_6, REVIEWED_ROUND_7, None):
        args = [sys.executable, str(HERE / 'sweep.py'), 'check', sys.argv[1]] + ([rev] if rev else [])
        run = subprocess.run(args, capture_output=True, text=True)
        for line in run.stdout.splitlines():
            print('  ' + line)
        if run.returncode:
            fail('sweep.py %s' % (rev or 'working tree'))

print('11. the tables kept after review round 3')
sys.path.insert(0, str(HERE))
import sweep  # noqa: E402  (the same sentence splitting and ids as the sweep)

DONE = ['그대로 두었다', '고쳐 적어 남겼다', '한 곳으로 모았다', '뺐다', '"더 분석하지 않았다"로 줄였다']
GONE = DONE[3:]


def rows_of(name, width):
    lines = read('context/evidence/OPS-015/' + name).rstrip('\n').split('\n')
    head = lines[0].split('\t')
    rows = [l.split('\t') for l in lines[1:]]
    if len(head) != width or any(len(r) > width or not r[0].strip() for r in rows):
        fail(name + ': column count')
    return [r + [''] * (width - len(r)) for r in rows]


def said_numbers(label):
    m = re.search(re.escape(label) + r'([^\n]*)', readme)
    return [int(x) for x in re.findall(r'\d+', m.group(1))] if m else None


lb = rows_of('load_bearing.tsv', 6)
old = subprocess.check_output(
    ['git', 'show', '%s:%s' % (REVIEWED_ROUND_3, RA)], cwd=str(ROOT)).decode('utf-8').split('\n')
want = []
sub = None
seen = set()
for l in old[old.index(next(x for x in old if x.startswith('## 5. '))):]:
    if l.startswith('## ') and not l.startswith('## 5. '):
        break
    m = re.match(r'^### (5\.\d)', l)
    if m:
        sub = m.group(1)
    for sent in sweep.sentences(l):
        if re.match(r'^[-|: ]+$', sent):
            continue
        sid = 'RA-' + hashlib.sha1(sent.encode('utf-8')).hexdigest()[:8]
        if sid in seen:  # a sentence counts once, where section 5 has it first
            continue
        seen.add(sid)
        if sub in ('5.3', '5.4', '5.5'):
            want.append(sid)
have_ids = [r[0] for r in lb]
kinds = collections.Counter(r[2] for r in lb)
# removed or reduced: no row rests on it. kept: a row is named, or (a table's
# header cell) the note says why none is.
bad = [r[0] for r in lb if r[2] not in DONE or not r[3].strip()
       or (r[2] in GONE and r[3].strip() != '없다')
       or (r[2] not in GONE and r[3].strip() == '없다' and not r[4].strip())]
print('  load_bearing.tsv: sentences of 5.3-5.5 at %s %d, rows %d, the same ids: %s' % (
    REVIEWED_ROUND_3, len(want), len(lb), 'yes' if want == have_ids else 'NO'))
print('  what was done: %s; rows with a wrong kind or basis %d' % (
    ', '.join('%s %d' % (k, kinds[k]) for k in DONE), len(bad)))
said = said_numbers('**기대는 줄의 목록: ')
have = [len(lb)] + [kinds[k] for k in DONE]
print('  the summary line says %s' % said)
if want != have_ids or bad or said != have:
    fail('load_bearing.tsv')
br = rows_of('branches.tsv', 8)
fl = rows_of('flows.tsv', 6)
if [r[0] for r in br] != ['B%02d' % i for i in range(1, len(br) + 1)]:
    fail('branches.tsv: numbering')
if [r[0] for r in fl] != ['F%02d' % i for i in range(1, len(fl) + 1)]:
    fail('flows.tsv: numbering')
bk = collections.Counter(r[6] for r in br)
fk = collections.Counter(r[4] for r in fl)
BK = ['빠져 있었다', '없었다', '새 문장이다']
FK = ['옮겼다', '더했다', '그대로다', '뺐다']
said_b = said_numbers('**갈래의 표: ')
said_f = said_numbers('**흐름과 단언의 표: ')
have_b = [len(br)] + [bk[k] for k in BK]
have_f = [len(fl)] + [fk[k] for k in FK]
rechecked = sum(1 for r in br if r[7].strip() != '없다')
have_b.append(rechecked)
print('  branches.tsv: rows %s (%s; changed again in the re-check %d), the summary line says %s' % (
    len(br), ', '.join('%s %d' % (k, bk[k]) for k in BK), rechecked, said_b))
print('  flows.tsv: rows %s (%s), the summary line says %s' % (len(fl), ', '.join('%s %d' % (k, fk[k]) for k in FK), said_f))
if said_b != have_b or sum(have_b[1:4]) != len(br) or any(not r[7].strip() for r in br):
    fail('branches.tsv: numbers')
if said_f != have_f or sum(have_f[1:]) != len(fl):
    fail('flows.tsv: numbers')
lines = text.split('\n')
a = next(i for i, l in enumerate(lines) if l.startswith('### 5.4'))
b = next(i for i, l in enumerate(lines) if l.startswith('### 5.6'))
bullets = bare = cells = empty = 0
cols = None
for l in lines[a:b]:
    if l.startswith('- '):
        bullets += 1
        if '[기대는 줄:' not in l and '더 분석하지 않' not in l:
            bare += 1
            print('  NO ROW NAMED: %s' % l[:60])
    if l.startswith('|'):
        row = [c.strip() for c in l.strip('|').split(' | ')]
        if set(l) <= set('|-: '):
            continue
        if row[-1] == '기대는 줄':
            cols = len(row)
        elif cols and len(row) == cols:
            cells += 1
            if not row[-1]:
                empty += 1
    elif l.strip():
        cols = None
print('  Reference analysis 5.4-5.5: top-level bullets %d, naming no row and no pointer %d; '
      'table rows with a "기대는 줄" column %d, empty %d' % (bullets, bare, cells, empty))
if bare or empty or not bullets or not cells:
    fail('rows named in 5.4-5.5')

print('12. the table of conclusions kept after review round 4')
READ = ['읽었다', '효과가 읽지 않은 곳에 있었다', '읽지 않았다고 적혀 있었다', '해당 없음']
DEED = ['그대로 두었다', '읽었다', '좁혔다', '읽고 좁혔다', '한정을 되살렸다', '항을 되살렸다']
cn = rows_of('conclusions.tsv', 11)
ids = [r[0] for r in cn]
groups = collections.Counter(i[0] for i in ids)
shape = (len(set(ids)) == len(ids)
         and all(re.match(r'^[VSGAK]\d\d$', i) for i in ids)
         and groups['V'] == 25
         and all(c.strip() for r in cn for c in r))
words = all(r[5] in READ and r[7] in DEED for r in cn)
agree = all(
    not (r[5] == READ[1] and r[7] not in ('읽었다', '좁혔다', '읽고 좁혔다'))
    and (r[7] == DEED[0] or r[8].strip() not in ('', '없다'))
    for r in cn)
rk = collections.Counter(r[5] for r in cn)
dk = collections.Counter(r[7] for r in cn)
unread = collections.Counter(r[7] for r in cn if r[5] == READ[1])
have_c = [len(cn)] + [rk[k] for k in READ] + [dk[k] for k in DEED]
have_u = [rk[READ[1]]] + [unread[k] for k in ('읽었다', '읽고 좁혔다', '좁혔다')]
said_c = said_numbers('**결론의 표: ')
said_u = said_numbers('**효과가 읽지 않은 곳에 있던 결론 ')
print('  conclusions.tsv: rows %d (%s), ids and filled columns: %s' % (
    len(cn), ', '.join('%s %d' % (g, groups[g]) for g in 'VSGAK'), 'ok' if shape else 'NO'))
print('  were the deciding lines read: %s' % ', '.join('%s %d' % (k, rk[k]) for k in READ))
print('  what was done: %s' % ', '.join('%s %d' % (k, dk[k]) for k in DEED))
print('  of the %d whose effect lay in lines not read: %s' % (
    rk[READ[1]], ', '.join('%s %d' % (k, unread[k]) for k in ('읽었다', '읽고 좁혔다', '좁혔다'))))
print('  fixed words only: %s; the two columns agree: %s; the summary lines say %s and %s' % (
    'yes' if words else 'NO', 'yes' if agree else 'NO', said_c, said_u))
if not shape or not words or not agree or have_c != said_c or have_u != said_u:
    fail('conclusions.tsv')

print('13. the numbered items of 5.4-5.5 and what points to them (after review round 5)')
GAP = 'docs/architecture/COMMAND_CENTER_GAP.md'
ADR = 'docs/adr/ADR-039.md'
ONE_PLACE = ('5.1', '5.2', '5.3', '5.4', '5.5', '5.7')
METHOD = ['읽은 줄로 답했다', '좁혔다', '더 읽었다']
DEED5 = ['가리키는 글로 바꿨다', '가리키는 글로 바꾸고 항을 좁혔다', '항을 좁혔다', '그대로 두었다']
B_KIND = ['읽는 일에 붙였다', '표시의 뜻을 적거나 붙이지 않는다고 적은 자리']
NO_ITEM = '해당 없음'


def item_numbers(s):
    """The item numbers a text names: 동-3, 동-7–동-9 (a range counts each)."""
    out = set()
    for a, b in re.findall(r'동-(\d+)(?:–동-(\d+))?', s):
        out.update(range(int(a), int(b or a) + 1))
    return out


sec5 = lines[next(i for i, l in enumerate(lines) if l.startswith('## 5. ')):
             next(i for i, l in enumerate(lines) if l.startswith('## 부록'))]
marks = []
sub = None
where = {}
for l in sec5:
    m = re.match(r'^### (5\.\d)', l)
    if m:
        sub = m.group(1)
    for n in re.findall(r'\*\*\[동-(\d+)\]\*\*', l):
        marks.append(int(n))
        where[int(n)] = sub
es = rows_of('e_statements.tsv', 11)
es_ids = [r[0] for r in es]
want_ids = ['동-%d' % n for n in range(1, len(marks) + 1)]
shape_e = (sorted(marks) == list(range(1, len(marks) + 1))
           and es_ids == want_ids
           and all(where[n] in ('5.4', '5.5') for n in marks)
           and all(c.strip() for r in es for c in r)
           and all(r[8] in METHOD for r in es)
           and all((r[8] == METHOD[0]) == (r[9].strip() == '없다') for r in es))
mk = collections.Counter(r[8] for r in es)
have_e = [len(es)] + [mk[k] for k in METHOD]
said_e = said_numbers('**항의 표: ')
print('  items marked in 5.4-5.5: %d, each number once: %s; e_statements.tsv rows %d (%s), '
      'the same numbers and filled columns: %s; the summary line says %s' % (
          len(marks), 'yes' if sorted(marks) == list(range(1, len(marks) + 1)) else 'NO', len(es),
          ', '.join('%s %d' % (k, mk[k]) for k in METHOD), 'yes' if shape_e else 'NO', said_e))
if not shape_e or have_e != said_e:
    fail('e_statements.tsv')
# every pointer names an item that exists
known = set(marks)
unknown = []
for name, body in ((RA, text), (GAP, read(GAP)), (ADR, read(ADR)),
                   ('context/evidence/OPS-015/README.md', readme),
                   ('context/evidence/OPS-015/conclusions.tsv', read('context/evidence/OPS-015/conclusions.tsv')),
                   ('context/evidence/OPS-015/e_statements.tsv', read('context/evidence/OPS-015/e_statements.tsv')),
                   ('context/evidence/OPS-015/b_uses.tsv', read('context/evidence/OPS-015/b_uses.tsv'))):
    for n in sorted(item_numbers(body) - known):
        unknown.append('%s: 동-%d' % (name, n))
pointed = {name: len(item_numbers(read(name)) & known) for name in (GAP, ADR)}
print('  pointers to an item that does not exist: %d; items the gap analysis names %d, ADR-039 names %d' % (
    len(unknown), pointed[GAP], pointed[ADR]))
for u in unknown[:20]:
    print('    ' + u)
if unknown:
    fail('pointer to an unknown item')
# the conclusions rest on items
dk5 = collections.Counter(r[10] for r in cn)
with_item = [r for r in cn if r[9].strip() != NO_ITEM]
bad_c = [r[0] for r in cn if r[10] not in DEED5
         or (r[9].strip() != NO_ITEM and not item_numbers(r[9]))
         or (r[9].strip() == NO_ITEM and r[10] != DEED5[3])]
rested = set()
for r in with_item:
    rested |= item_numbers(r[9])
named_back = set()
for r in es:
    named_back |= set(re.findall(r'[VSGAK]\d\d', r[10]))
have_k = [len(cn), len(with_item), len(cn) - len(with_item)] + [dk5[k] for k in DEED5]
said_k = said_numbers('**결론이 기대는 항: ')
print('  conclusions.tsv: rows naming items %d, naming none %d; what was done after round 5: %s; '
      'rows with a wrong word %d; items no conclusion rests on %d; conclusion ids the item table names that do not exist %d; '
      'the summary line says %s' % (
          len(with_item), len(cn) - len(with_item), ', '.join('%s %d' % (k, dk5[k]) for k in DEED5), len(bad_c),
          len(known - rested), len(named_back - set(ids)), said_k))
if bad_c or have_k != said_k or named_back - set(ids):
    fail('conclusions.tsv: items')
# the sweep: "backed by lines" only inside the one place; "points to an item" names items
res13 = sweep.load_results()
ra_sub = {}
sub = None
for num, l in enumerate(lines, 1):
    if l.startswith('## '):
        sub = None
    m = re.match(r'^### (5\.\d)', l)
    if m:
        sub = m.group(1)
    ra_sub[num] = sub
outside = []
p_rows = p_bad = 0
if len(sys.argv) > 1:
    for sid, loc, words, s in sweep.listing(sys.argv[1], None):
        cls, basis = res13.get(sid, ('?', ''))
        code, num = loc.split(':')
        if cls == 'S' and not (code == 'RA' and ra_sub.get(int(num)) in ONE_PLACE):
            outside.append('%s %s' % (sid, loc))
        if cls == 'P':
            p_rows += 1
            if not item_numbers(basis) or item_numbers(basis) - known:
                p_bad += 1
                print('    P without a known item: %s %s' % (sid, loc))
    print('  working tree list: "backed by lines" outside 5.1-5.5 and 5.7: %d; '
          '"points to an item" %d, naming no item or an unknown one %d' % (len(outside), p_rows, p_bad))
    for o in outside[:20]:
        print('    ' + o)
    if outside or p_bad:
        fail('sweep: S outside the one place or P without an item')
# every use of the mark (b) in section 5 has a row
bu = rows_of('b_uses.tsv', 7)
uses = sum(len(re.findall(r'\(b\)', l)) for l in sec5)
joined = '\n'.join(sec5)
bk13 = collections.Counter(r[4] for r in bu)
fixed13 = sum(1 for r in bu if r[6] == '고쳤다')
shape_b = ([r[0] for r in bu] == [str(i) for i in range(1, len(bu) + 1)]
           and all(c.strip() for r in bu for c in r)
           and all(r[4] in B_KIND and r[6] in ('고쳤다', '아니다') for r in bu)
           and all('(b)' in r[3] and r[3] in joined for r in bu))
have_bu = [len(bu)] + [bk13[k] for k in B_KIND] + [fixed13]
said_bu = said_numbers('**(b)의 쓰임: ')
print('  uses of (b) in section 5: %d; b_uses.tsv rows %d (%s; fixed this round %d), '
      'numbering, words and quoted text: %s; the summary line says %s' % (
          uses, len(bu), ', '.join('%s %d' % (k, bk13[k]) for k in B_KIND), fixed13,
          'ok' if shape_b else 'NO', said_bu))
if uses != len(bu) or not shape_b or have_bu != said_bu:
    fail('b_uses.tsv')

print('14. the record application (after review round 6)')


def load_once(path):
    def pairs_hook(pairs):
        names = [k for k, _ in pairs]
        twice = sorted(set(k for k in names if names.count(k) > 1))
        if twice:
            fail('a key twice in %s: %s' % (path, ', '.join(twice)))
        return dict(pairs)
    return json.loads(read(path), object_pairs_hook=pairs_hook)


registry = load_once('context/BACKLOG.yaml')
tasklist = load_once('context/ACTIVE_TASKS.yaml')
by_id = dict((i['id'], i) for i in registry['items'])
shape_items = True
for bid in REGISTRY_ITEMS:
    i = by_id.get(bid)
    good = bool(i) and (i['source_task'], i['category'], i['priority'], i['status'], i['approval_required'],
                        i['approval_status'], i['related_task']) == (
        'OPS-015', 'feature', 'Enhancement', 'NEEDS_APPROVAL', 'decision', 'pending', None)
    shape_items = shape_items and good
    print('  %s: %s' % (bid, 'an open question for the owner (NEEDS_APPROVAL, decision, pending, no task), target %s' % i['target_phase']
                        if good else 'MISSING OR NOT AS RECORDED'))
of_task = [i['id'] for i in registry['items'] if i.get('source_task') == 'OPS-015']
print('  items whose source_task is OPS-015: %s' % ', '.join(of_task))
if not shape_items or of_task != REGISTRY_ITEMS:
    fail('registry items of OPS-015')
records = [t for t in tasklist['tasks'] if t['id'] == 'OPS-015']
EIGHT = ['implemented', 'tested', 'pr', 'ci', 'review', 'approval', 'merged', 'main_verified']
shape_task = len(records) == 1
if shape_task:
    rec = records[0]
    dl = rec.get('delivery') or {}
    heads = [r['head'] for r in ledger['rounds']]
    shape_task = (list(dl.keys()) == EIGHT
                  and all(re.match(r'^(YES|NO|PENDING|N/A)', dl[k]) for k in EIGHT)
                  and (rec['status'] != 'DONE' or (dl['merged'].startswith('YES') and dl['main_verified'].startswith('YES')))
                  and 'backlog_ids' not in rec
                  and all(h in dl['review'] for h in heads))
    print('  task OPS-015: status %s; delivery %s; the review value names the heads of rounds %s: %s' % (
        rec['status'], ', '.join('%s %s' % (k, re.match(r'^(YES|NO|PENDING|N/A)?', dl.get(k, '')).group(0) or '?') for k in EIGHT),
        ', '.join(str(r['round']) for r in ledger['rounds']), 'yes' if shape_task else 'NO'))
if not shape_task:
    fail('task record OPS-015')
unnamed = [p for p in RECORDS if 'OPS-015' not in read(p)]
adr_text = read('docs/adr/ADR-039.md')
gap_text = read('docs/architecture/COMMAND_CENTER_GAP.md')
not_named = ([b for b in REGISTRY_ITEMS if b not in adr_text] + [b for b in REGISTRY_ITEMS if b not in readme]
             + [b for b in REGISTRY_ITEMS_IN_GAP if b not in gap_text])
print('  record files that do not name the task: %d; item ids missing from ADR-039, the README or the gap analysis: %d' % (
    len(unnamed), len(not_named)))
if unnamed or not_named:
    fail('record files or pointers to the registry items')

print('RESULT:', 'FAIL (%d)' % len(failed) if failed else 'PASS')
sys.exit(1 if failed else 0)
