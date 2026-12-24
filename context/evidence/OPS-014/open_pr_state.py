#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""A dated observation of the open pull requests: what GitHub showed at 2026-12-24T13:30Z (OPS-014).

This file is kept as the record of that observation and of how it was made. It is NOT the procedure of any backlog
item, and nothing rests on what it classifies. A "no" under "needs explicit approval to merge" is NOT a
determination that a pull request may merge without the owner's approval: it says only that the path table below
had no row for the changed paths and that the registry on main gave nothing heavier for the task named by the
branch. That second half covers two different things, and the stored output has one of each: every item that names
the task has class `no` (#55: "every item of the task is `no`"), or NO item names the task at all (#53: "no item
names the task"). In the second case no class was read: the absence of an item is not a `no` class, and the tool
still prints "no": an empty list of items gives nothing heavy, the missing item adds a row only for non-test files
under cmd/, internal/ or web/, and only a branch name from which no task can be derived makes the result "yes" by
itself. Whether a merge needs approval is decided at merge time by holding the real diff against AGENTS.md.

History: after review round 4 this tool was written into BL-156's acceptance as its reading procedure (README,
decision 37). Review round 5 showed the limits listed below. The procedure was withdrawn (README, decision 38); the
obligation it served is BL-270's, which waits for the owner's answer and carries what the reviewers require of any
later reading. The tool was not extended into a classifier. After round 5 only three things changed here: this
header, the first line of the output, and what is printed when main's owner records could not be read (it used to
print that main "does not yet record" something it had not read). After round 6 one sentence of this header was
corrected (what a "no" rests on: Codex CLI L15, round 6); the code and the stored output did not change.

usage, from the repository root:
  git fetch origin
  python3 context/evidence/OPS-014/open_pr_state.py [FILE]         prints the table from FILE
                                                                   (default: open_pr_state_input.json beside this script)
  python3 context/evidence/OPS-014/open_pr_state.py --read FILE    reads GitHub (gh, read-only) and the remote refs, writes FILE

Nothing runs it, it writes nothing but FILE, and it changes nothing on GitHub. `--read` needs the `gh` CLI with the
login the user made themselves; it creates no token and stores none. FILE holds what was read with nothing private
in it: no account names, no URLs, no check or runner names (only how many checks ended in which result), and the
"승인" section of each body with URLs removed (a filtered excerpt, not the body).

What the observation read:
 (a) the open pull requests and, for each, head, base, mergeability and check results: from GitHub
     (`gh pr list --state open --json ...`).
 (b) a derived value "needs explicit approval": the changed paths (`gh pr diff N --name-only`) held against the path
     table below, and the `approval_required` class of the backlog items of the task named by the head branch, read
     from the registry on main.
 (c) the body's own "승인" section, quoted, and the owner instructions and decisions it names looked up by file name
     among the owner records on main (context/audits/).

The path table. It was written from AGENTS.md "조건을 채워도 명시 승인이 필요한 변경" and ADR-036 application
detail 3; it is not that list, and it was not held against this repository's files before it was used:
  db/                                                        migrations and data that is hard to take back
  policies/, prompts/, .github/, scripts/, Makefile,
  AGENTS.md, CLAUDE.md, GEMINI.md, docs/PROJECT_CONSTITUTION.md   the gate itself (root files only)
  docs/adr/ADR-*.md that is on the base branch                  text of an existing ADR (whether that ADR is
                                                                approved is not read)
  docs/adr/ADR-*.md that is not on the base branch              a new ADR
  go.mod, go.sum, package.json, package-lock.json, pnpm-lock.yaml, yarn.lock,
  .mise.toml, .tool-versions, .node-version                     a dependency or tool manifest
  api/                                                          the public contract
  deploy/                                                       a deployment definition
  a file under cmd/, internal/ or web/ that is not a test file and whose path has one of the words auth, session,
  permission, rbac, rls, cert, pki, sign, secret, token, credential, tls, passw, key
  a file under cmd/, internal/, web/ that is not a test file, when the task has no item in the registry on main
A test file (_test.go, .test.ts, .test.tsx, /testdata/) is not read by the last two. A path with no row is "no".

Known limits. Two reviewers demonstrated these in round 5 on changed copies of the stored input (the ids are those
of context/evidence/OPS-014/review_findings.json). None is repaired here.
  Codex CLI M10   Missing approval evidence still ends in exit 0. An empty "승인" section prints "the section names
                  no owner instruction or decision" and counts as produced; so does a head whose owner records could
                  not be read. A failed read of main's owner records is now printed as not read, and still exits 0.
                  Only an empty list of changed paths changes the exit code. The output does not tell
                  apart: a source that could not be read, a section that is absent, a statement that approval has not
                  been asked for, a recorded approval, and a disagreement that needs reconciling.
  Codex CLI M14   The changed scope is not reconciled with what the task is authorised to change. When every item of
                  the task is `no`, product code whose path has none of the words is "no": internal/enrollment/ca.go
                  (certificate authority) and internal/identity/identity.go both come out "no".
  Claude R5-L1    No row for mise.toml (the pattern matches .mise.toml only; this repository's file is mise.toml),
                  vacuum-ruleset.yaml, buf.yaml, buf.gen.yaml, web/AGENTS.md, check configuration such as
                  web/eslint.config.*, configs/, evals/: all "no". A body that says approval is needed over a diff the
                  table reads as light prints "conditional merge" with no disagreement line (only a body lighter than
                  the derivation is flagged). The task comes from the head branch name alone; a pull request from
                  another repository is not told apart.
  Claude R5-L2    "결정 N" in a body is taken for an owner decision record even where it is an ADR's decision: "ADR-018
                  결정 5" is reported as a decision main does not record, which is untrue of main. A body that cites an
                  approval record file (..._OWNER_APPROVAL_PR<n>.md, OWNER_APPROVALS_...) is reported as naming no
                  instruction or decision. mergeable UNKNOWN with no checks is counted as produced. The repository
                  read is whichever `gh` picks; it is not checked against origin (scripts/pr-audit.py checks).
  Codex CLI L14   `--read` lists the pull requests and then asks for the changed paths by number without looking at
                  the head again: a push in between pairs one revision's head and checks with another's paths.
  Also not established (Codex CLI's list): whether a named instruction covers the diff (the record is found by its
  file name, not read); an approval recorded outside the selected section; more than 200 open pull requests; what
  changed on GitHub after FILE was written. The check results are a count at the time of reading.
"""
import datetime, json, os, re, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
DEFAULT = os.path.join(HERE, 'open_pr_state_input.json')

def run(*a):
    r = subprocess.run(list(a), capture_output=True, text=True)
    if r.returncode != 0:
        sys.stderr.write('cannot read: %s (exit %d)\n' % (' '.join(a[:4]), r.returncode))
        sys.exit(1)
    return r.stdout

def sanitize(text):
    text = re.sub(r'https?://\S+', '<url>', text)
    text = re.sub(r'(?m)^.*Generated with.*$', '', text)
    text = re.sub(r'(?<![A-Za-z0-9])@[A-Za-z0-9][A-Za-z0-9-]*', '<name>', text)
    return re.sub(r'\n{2,}', '\n', text).strip()

def approval_section(body):
    parts = re.split(r'(?m)^(?=#{1,6} )', body or '')
    out = [p for p in parts if re.match(r'#{1,6} [^\n]*승인', p)]
    return sanitize('\n'.join(out))

def audits(ref):
    out = subprocess.run(['git', 'ls-tree', '-r', '--name-only', ref, 'context/audits/'], capture_output=True, text=True)
    return sorted(out.stdout.split()) if out.returncode == 0 else None

def read(path):
    main = run('git', 'rev-parse', '--short', 'origin/main').strip()
    prs = json.loads(run('gh', 'pr', 'list', '--state', 'open', '--limit', '200', '--json',
                         'number,headRefName,headRefOid,baseRefName,mergeable,mergeStateStatus,isDraft,statusCheckRollup,body'))
    reg = json.loads(run('git', 'show', 'origin/main:context/BACKLOG.yaml'))['items']
    by_task = {}
    for i in reg:
        if i.get('related_task'):
            by_task.setdefault(i['related_task'], []).append([i['id'], i['approval_required'], i['status']])
    data = {'read_at_utc': datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%MZ'),
            'main': main, 'main_audits': audits('origin/main'), 'pull_requests': []}
    for p in sorted(prs, key=lambda p: p['number']):
        names = [l for l in run('gh', 'pr', 'diff', str(p['number']), '--name-only').split('\n') if l]
        base = 'origin/' + p['baseRefName']
        files = []
        for n in names:
            on_base = subprocess.run(['git', 'cat-file', '-e', '%s:%s' % (base, n)], capture_output=True).returncode == 0
            files.append([n, on_base])
        checks = {}
        for c in p.get('statusCheckRollup') or []:
            k = c.get('conclusion') or c.get('status') or c.get('state') or 'UNKNOWN'
            checks[k] = checks.get(k, 0) + 1
        m = re.match(r'^agent/([A-Z0-9]+-[0-9A-Z]+)-\d+$', p['headRefName'])
        task = m.group(1) if m else None
        head_audits = audits(p['headRefOid'])
        data['pull_requests'].append({
            'number': p['number'], 'branch': p['headRefName'], 'head': p['headRefOid'][:7], 'base': p['baseRefName'],
            'mergeable': p['mergeable'], 'merge_state': p['mergeStateStatus'], 'draft': p['isDraft'],
            'checks': checks, 'files': files, 'task': task, 'registry_items_on_main': by_task.get(task, []),
            'approval_section': approval_section(p.get('body')),
            'audits_added_by_head': None if head_audits is None or data['main_audits'] is None else sorted(set(head_audits) - set(data['main_audits'])),
        })
    with open(path, 'w', encoding='utf-8') as f:
        json.dump(data, f, ensure_ascii=False, indent=1)
        f.write('\n')
    print('wrote %s: %d open pull requests, main %s' % (os.path.basename(path), len(data['pull_requests']), main))

GATE = re.compile(r'^(policies/|prompts/|\.github/|scripts/|Makefile$|AGENTS\.md$|CLAUDE\.md$|GEMINI\.md$|docs/PROJECT_CONSTITUTION\.md$)')
DEPS = re.compile(r'(^|/)(go\.mod|go\.sum|package\.json|package-lock\.json|pnpm-lock\.yaml|yarn\.lock|\.mise\.toml|\.tool-versions|\.node-version)$')
TEST = re.compile(r'(_test\.go|\.test\.tsx?)$|/testdata/')
CODE = re.compile(r'^(cmd|internal|web)/')
WORD = re.compile(r'auth|session|permission|rbac|rls|cert|pki|sign|secret|token|credential|tls|passw|key', re.I)

def by_path(files, has_class):
    out = []
    for n, on_base in files:
        if n.startswith('db/'): out.append((n, 'db/'))
        elif GATE.match(n): out.append((n, 'the gate itself'))
        elif re.match(r'^docs/adr/ADR-[^/]*\.md$', n): out.append((n, 'text of an existing ADR' if on_base else 'a new ADR'))
        elif DEPS.search(n): out.append((n, 'dependency or tool manifest'))
        elif n.startswith('api/'): out.append((n, 'public contract'))
        elif n.startswith('deploy/'): out.append((n, 'deployment definition'))
        elif CODE.match(n) and not TEST.search(n):
            w = WORD.search(n)
            if w: out.append((n, 'handling named in the list (word "%s" in the path)' % w.group(0).lower()))
            elif not has_class: out.append((n, 'product code and the task has no item in the registry on main'))
    return out

def record(kind, n, names):
    if kind == '지시':
        pats = [r'_OWNER_INSTRUCTION_%s\.md$' % n] + ([r'_OWNER_INSTRUCTION\.md$'] if n == '1' else [])
    else:
        pats = [r'_OWNER_DECISION_%s\.md$' % n]
    return [x for x in names or [] if any(re.search(p, x) for p in pats)]

def table(path):
    d = json.load(open(path, encoding='utf-8'))
    print('a dated observation, not a determination: %d pull requests open at %s, main %s. "needs explicit approval to merge: no" comes from a path table with known gaps and decides nothing (see the header of the tool).'
          % (len(d['pull_requests']), d['read_at_utc'], d['main']))
    main_read = d.get('main_audits') is not None
    if not main_read:
        print('main\'s owner records (context/audits/ on main) were NOT READ: no line below says what main records or what a branch adds to it.')
    bad = 0
    for p in d['pull_requests']:
        print()
        checks = ', '.join('%s %d' % (k, v) for k, v in sorted(p['checks'].items())) or 'none reported'
        print('#%d  %s  head %s  base %s  mergeable %s (%s)%s  checks: %s'
              % (p['number'], p['branch'], p['head'], p['base'], p['mergeable'], p['merge_state'], '  draft' if p['draft'] else '', checks))
        items = p['registry_items_on_main']
        print('  task: %s. registry on main: %s' % (p['task'] or 'not derivable from the branch name',
              ', '.join('%s `%s` (%s)' % tuple(i) for i in items) or 'no item names this task'))
        if p['files'] is None or not p['files']:
            print('  CANNOT PRODUCE (b): no changed paths were read'); bad += 1; continue
        paths = by_path(p['files'], bool(items))
        heavy = [i for i in items if i[1] != 'no']
        need = bool(paths or heavy or (p['task'] is None))
        ctx = sum(1 for n, _ in p['files'] if n.startswith('context/'))
        print('  changed paths: %d (%d under context/)' % (len(p['files']), ctx))
        print('  needs explicit approval to merge: %s' % ('yes' if need else 'no'))
        for n, why in paths: print('    by path: %s  (%s)' % (n, why))
        for i in heavy: print('    by class: %s `%s`' % (i[0], i[1]))
        if p['task'] is None: print('    no task from the branch name: no class can be read (ambiguous)')
        if not need:
            print('    no path of the list, and %s' % ('every item of the task is `no`' if items else 'no item names the task'))
        sec = p['approval_section']
        print('  the body\'s "승인" section: %s' % (('"%s"' % sec.replace('\n', ' / ')) if sec else 'none'))
        named = []
        for m in re.finditer(r'(지시|결정) (\d+)(?:\s*§\s*(\d+))?', sec):
            if (m.group(1), m.group(2)) not in [(a, b) for a, b, _ in named]: named.append((m.group(1), m.group(2), m.group(3)))
        state = []
        if not need:
            state.append('conditional merge (ADR-018): no explicit approval is needed by path or class')
        elif not named:
            state.append('explicit approval required; the section names no owner instruction or decision'
                         + (': it says the approval will be asked for ("요청한다"), so it is not yet requested' if '요청한다' in sec else ''))
        else:
            for kind, n, sub in named:
                what = '%s %s%s' % (kind, n, (' §' + sub) if sub else '')
                on_main = record(kind, n, d['main_audits']); on_head = record(kind, n, p['audits_added_by_head'])
                if not main_read: state.append('explicit approval required; the section names %s; main\'s owner records were not read, so whether main records it is not known' % what)
                elif on_main: state.append('explicit approval required; the section names %s, recorded on main: %s' % (what, ', '.join(on_main)))
                elif on_head: state.append('explicit approval required; the section names %s, which main does not yet record (this pull request\'s branch adds the record: %s)' % (what, ', '.join(on_head)))
                else: state.append('explicit approval required; the section names %s, which main does not yet record' % what)
        if need and re.search(r'high risk 목록에 드는 경로가 없다|조건부 merge 대상', sec):
            state.append('the section says no explicit approval is needed: that differs from what is derived above')
        unnamed = [a for a in (p['audits_added_by_head'] or []) if not any(a in record(k, n, [a]) for k, n, _ in named)]
        if unnamed and need and main_read:
            state.append('owner records this pull request\'s branch adds and the section does not name: %s' % ', '.join(unnamed))
        if p['audits_added_by_head'] is None and main_read:
            state.append('the head commit is not in this checkout (git fetch origin): the records its branch adds were not read')
        for s in state: print('  approval state: %s' % s)
    print()
    print('pull requests for which (a) or (b) could not be produced: %d' % bad)
    return 1 if bad else 0

if __name__ == '__main__':
    a = sys.argv[1:]
    if a and a[0] == '--read':
        read(a[1] if len(a) > 1 else DEFAULT)
    else:
        sys.exit(table(a[0] if a else DEFAULT))
