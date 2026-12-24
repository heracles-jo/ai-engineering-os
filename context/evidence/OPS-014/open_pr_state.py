#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""The state of the open pull requests, read the way BL-156's acceptance says (OPS-014, after review round 4).

usage, from the repository root:
  git fetch origin
  python3 context/evidence/OPS-014/open_pr_state.py --read FILE    reads GitHub (gh, read-only) and the remote refs, writes FILE
  python3 context/evidence/OPS-014/open_pr_state.py [FILE]         prints the table from FILE
                                                                   (default: open_pr_state_input.json beside this script)

It is the dry run of a reading procedure, not a gate: nothing runs it, it writes nothing but FILE, and it changes
nothing on GitHub. `--read` needs the `gh` CLI with the login the user made themselves; it creates no token and
stores none. FILE holds what was read with nothing private in it: no account names, no URLs, no check or runner
names (only how many checks ended in which result), and the "승인" section of each body with URLs removed.

The four parts of the procedure (BL-156, README decision 37):
 (a) the open pull requests and, for each, head, base, mergeability and check results: from GitHub
     (`gh pr list --state open --json ...`), not from task records.
 (b) whether merging needs the owner's explicit approval: derived, not looked up. The changed paths
     (`gh pr diff N --name-only`) are held against AGENTS.md's list of changes that need explicit approval, and the
     `approval_required` class of the backlog items of the pull request's task is read from the registry on main.
     Anything this cannot decide is written as needing approval, as AGENTS.md says ("애매하면 여기에 넣는다").
 (c) whether that approval exists: the body's own "승인" section is quoted, the owner instructions and decisions it
     names are looked up among the owner records on main (context/audits/), and where main does not record what the
     body names the line says so.
 (d) the `delivery` of a task record is the record of what has happened (merge, main's CI). It is not read here.

How (b) reads a path. The list is AGENTS.md "조건을 채워도 명시 승인이 필요한 변경"; ADR-036 application
detail 3 restates it as paths and names the text of an approved ADR among them (AGENTS.md's own sentence
does not name ADR text: that row below rests on ADR-036):
  db/                                                        migrations and data that is hard to take back
  policies/, prompts/, .github/, scripts/, Makefile,
  AGENTS.md, CLAUDE.md, GEMINI.md, docs/PROJECT_CONSTITUTION.md   the gate itself
  docs/adr/ADR-*.md that is on the base branch                  text of an existing ADR (whether that ADR is
                                                                approved is not read: written as needing approval)
  docs/adr/ADR-*.md that is not on the base branch              a new ADR (ambiguous: written as needing approval)
  go.mod, go.sum, package.json, lock files, tool-version files  a dependency or tool manifest (new or not is not
                                                                derivable from the name: needing approval)
  api/                                                          the public contract (breaking or not: the same)
  deploy/                                                       a deployment definition (the same)
  a file under cmd/, internal/ or web/ that is not a test file and whose path has one of the words auth, session,
  permission, rbac, rls, cert, pki, sign, secret, token, credential, tls, passw, key      handling named in the list
  a file under cmd/, internal/, web/ that is not a test file, when the task has no item in the registry on main
                                                                product code without a class (ambiguous)
A test file (_test.go, .test.ts, .test.tsx, /testdata/) does not change the handling and is not read by the last two.

What it does not see: handling of authentication, secrets and the like in a file whose path has none of the words
(that enters through the class of the task's backlog items, which was read from the content when the item was
classed); whether a dependency line is new; whether a named instruction or decision covers this change (it finds
the record, it does not read it against the diff); an approval the body names by an ADR's status line; an approval
given somewhere the body does not name; pull requests whose branch is not named agent/<task>-<n> (no task, no
class); what changed on GitHub after FILE was written. The check results are a count at the time of reading.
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
            'audits_added_by_head': None if head_audits is None else sorted(set(head_audits) - set(data['main_audits'] or [])),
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
    print('open pull requests: %d. read at %s, main %s. needs-explicit-approval is derived (see the header of the tool).'
          % (len(d['pull_requests']), d['read_at_utc'], d['main']))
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
                if on_main: state.append('explicit approval required; the section names %s, recorded on main: %s' % (what, ', '.join(on_main)))
                elif on_head: state.append('explicit approval required; the section names %s, which main does not yet record (this pull request\'s branch adds the record: %s)' % (what, ', '.join(on_head)))
                else: state.append('explicit approval required; the section names %s, which main does not yet record' % what)
        if need and re.search(r'high risk 목록에 드는 경로가 없다|조건부 merge 대상', sec):
            state.append('the section says no explicit approval is needed: that differs from what is derived above')
        unnamed = [a for a in (p['audits_added_by_head'] or []) if not any(a in record(k, n, [a]) for k, n, _ in named)]
        if unnamed and need:
            state.append('owner records this pull request\'s branch adds and the section does not name: %s' % ', '.join(unnamed))
        if p['audits_added_by_head'] is None:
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
