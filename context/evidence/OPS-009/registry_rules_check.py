# -*- coding: utf-8 -*-
"""Every rule of ADR-036 and of the registry's own `rules` that can be checked by a program, checked on every record.

Run from the repository root:
    python3 context/evidence/OPS-009/registry_rules_check.py [--counts FILE]

Read-only: it reads context/BACKLOG.yaml, context/ACTIVE_TASKS.yaml, the documents that repeat the registry's
numbers, and the files that `approval_basis` entries cite. It is evidence for task OPS-009, not a gate: no make
target runs it. Exit 0 when no check flags a record, 1 when one does, 2 when a file it needs cannot be read.

A record that a check would flag passes only if the registry's header lists it under `exceptions` with the rule,
the record, the reason and (where the fix is somebody else's) the open item that tracks it. The script prints
every exception it used.

What it cannot check is listed at the end of its output (`not checked by a program`): those rules were applied
by reading, and the reading is recorded in the items themselves."""
import collections, json, pathlib, re, subprocess, sys

ROOT = pathlib.Path('.')
def read(p):
    try:
        return (ROOT / p).read_text(encoding='utf-8')
    except OSError as e:
        sys.stderr.write('cannot read %s: %s\n' % (p, e)); sys.exit(2)
def no_dup(pairs):
    seen = {}
    for k, v in pairs:
        if k in seen:
            sys.stderr.write('duplicate key %r\n' % k); sys.exit(2)
        seen[k] = v
    return seen
REG = json.loads(read('context/BACKLOG.yaml'), object_pairs_hook=no_dup)
TASKS = json.loads(read('context/ACTIVE_TASKS.yaml'), object_pairs_hook=no_dup)
ITEMS = REG['items']
BY = {i['id']: i for i in ITEMS}
T = {t['id']: t for t in TASKS['tasks']}
CLOSED = ('VERIFIED_DONE', 'DUPLICATE', 'SUPERSEDED', 'ACCEPTED_LIMITATION', 'REJECTED')
OPEN = ('PARTIALLY_IMPLEMENTED', 'READY', 'SCHEDULED', 'BLOCKED', 'NEEDS_APPROVAL')
PHASES = ['P1', 'P2', 'P3', 'P4', 'P5', 'P6', 'P7']
EXC = collections.defaultdict(dict)
for e in REG.get('exceptions', []):
    EXC[e['rule']][e['record']] = e
USED_EXC = []
RESULTS = []          # (check id, rule text, [flag lines])

def check(cid, rule):
    def deco(fn):
        flags = []
        def flag(record, why):
            e = EXC.get(cid, {}).get(record)
            if e:
                USED_EXC.append((cid, record, e))
            else:
                flags.append('%s: %s' % (record, why))
        fn(flag)
        RESULTS.append((cid, rule, flags))
        return fn
    return deco

def is_open(i): return i['status'] in OPEN
def group_lines(i): return [m for m in i.get('members') or [] if 'status' in m]

@check('R01', 'ids are BL-001… in order, unique, never reused; status, priority, approval and phase take the values the header lists')
def _(flag):
    for n, i in enumerate(ITEMS, 1):
        if i['id'] != 'BL-%03d' % n: flag(i['id'], 'expected BL-%03d at this place' % n)
        if i['status'] not in CLOSED + OPEN: flag(i['id'], 'status %r' % i['status'])
        if i['approval_required'] not in ('no', 'merge', 'decision'): flag(i['id'], 'approval_required %r' % i['approval_required'])
        if i['approval_status'] not in ('not_required', 'pending', 'approved', 'rejected'): flag(i['id'], 'approval_status %r' % i['approval_status'])
        if is_open(i) and i['priority'] not in ('Critical', 'High', 'Medium', 'Low', 'Enhancement'): flag(i['id'], 'priority %r' % i['priority'])
        if is_open(i) and i['target_phase'] not in PHASES + ['관련 모듈 변경 시']: flag(i['id'], 'target_phase %r' % i['target_phase'])
        if i['original_severity'] not in ('high', 'medium', 'low', 'none'): flag(i['id'], 'original_severity %r' % i['original_severity'])

@check('R02', 'an open item has priority, target phase, milestone, activation condition and acceptance criteria; a closed item has verification_evidence and none of those')
def _(flag):
    for i in ITEMS:
        keys = ('priority', 'target_phase', 'target_milestone', 'activation_condition', 'acceptance_criteria')
        if is_open(i):
            miss = [k for k in keys if not i.get(k)]
            if miss: flag(i['id'], 'open, without ' + ', '.join(miss))
        else:
            if not i.get('verification_evidence'): flag(i['id'], 'closed (%s) without verification_evidence' % i['status'])
            has = [k for k in keys if i.get(k)]
            if has: flag(i['id'], 'closed, still has ' + ', '.join(has))

@check('R03', '`decision` <=> NEEDS_APPROVAL for open items (registry rule 7, ADR-036 application detail 3)')
def _(flag):
    for i in ITEMS:
        if is_open(i) and (i['approval_required'] == 'decision') != (i['status'] == 'NEEDS_APPROVAL'):
            flag(i['id'], '%s with approval_required %s' % (i['status'], i['approval_required']))

@check('R04', '`no` <=> approval_status not_required; an open item that is not `no` states its approval_reason; an open `merge` reason names the approved content and the protected path')
def _(flag):
    for i in ITEMS:
        if (i['approval_required'] == 'no') != (i['approval_status'] == 'not_required'):
            flag(i['id'], '%s / %s' % (i['approval_required'], i['approval_status']))
        if is_open(i) and i['approval_required'] != 'no' and not i.get('approval_reason'):
            flag(i['id'], 'no approval_reason')
        if is_open(i) and i['approval_required'] == 'merge':
            r = i.get('approval_reason') or ''
            if '이미 승인된 내용:' not in r or '닿는 보호 경로:' not in r: flag(i['id'], 'merge reason without the two parts')

@check('R05', 'a NEEDS_APPROVAL item is not enrolled: it names no development task (registry rule 7)')
def _(flag):
    for i in ITEMS:
        if i['status'] == 'NEEDS_APPROVAL' and i.get('related_task'):
            flag(i['id'], 'NEEDS_APPROVAL and related_task %s' % i['related_task'])
    for t in TASKS['tasks']:
        for b in t.get('backlog_ids') or []:
            if b in BY and BY[b]['status'] == 'NEEDS_APPROVAL' and BY[b].get('related_task') != t['id']:
                flag(b, 'task %s lists it, the item is NEEDS_APPROVAL and does not name that task' % t['id'])

@check('R06', 'a READY item names a task that exists; item.related_task and task.backlog_ids point at each other (registry rules 2 and 3)')
def _(flag):
    for i in ITEMS:
        rt = i.get('related_task')
        if i['status'] == 'READY' and not rt: flag(i['id'], 'READY without a task')
        if rt and is_open(i):
            if rt not in T: flag(i['id'], 'task %s does not exist' % rt)
            elif i['id'] not in (T[rt].get('backlog_ids') or []): flag(i['id'], 'task %s does not list it' % rt)
    for t in TASKS['tasks']:
        for b in t.get('backlog_ids') or []:
            if b not in BY: flag(t['id'], 'backlog id %s does not exist' % b)
            elif BY[b].get('related_task') != t['id'] and BY[b]['status'] != 'DUPLICATE': flag(t['id'], '%s names task %s' % (b, BY[b].get('related_task')))

@check('R07', 'nothing is closed as done before its task is DONE, and no open item is left on a DONE task (registry rule 3)')
def _(flag):
    for i in ITEMS:
        rt = i.get('related_task')
        if rt in T and is_open(i) and T[rt]['status'] == 'DONE' and i['status'] != 'PARTIALLY_IMPLEMENTED':
            flag(i['id'], 'open (%s) on task %s which is DONE' % (i['status'], rt))
    for t in TASKS['tasks']:
        if t['status'] != 'DONE':
            for b in t.get('backlog_ids') or []:
                if b in BY and BY[b]['status'] == 'VERIFIED_DONE' and BY[b].get('related_task') == t['id']:
                    flag(b, 'VERIFIED_DONE on task %s which is %s' % (t['id'], t['status']))

@check('R08', 'a group line (a member with `status`) carries the candidate\'s severity; in a closed item it carries the candidate\'s evidence too (registry rule 9, ADR-036 application detail 1)')
def _(flag):
    for i in ITEMS:
        for m in group_lines(i):
            if m.get('severity') not in ('high', 'medium', 'low', 'none'): flag('%s / %s' % (i['id'], m['id']), 'group line without severity')
            if i['status'] in CLOSED and not m.get('evidence'): flag('%s / %s' % (i['id'], m['id']), 'closed group line without evidence')

@check('R09', 'no item groups a high or medium candidate with a low one (registry rule 9)')
def _(flag):
    for i in ITEMS:
        sv = set(m.get('severity') for m in group_lines(i))
        if sv & {'high', 'medium'} and 'low' in sv: flag(i['id'], 'group lines of severity %s' % sorted(x for x in sv if x))

@check('R10', 'every item has related_requirements; an empty list has related_requirements_reason (registry rule 8, instruction 22 section 2)')
def _(flag):
    for i in ITEMS:
        if 'related_requirements' not in i: flag(i['id'], 'no related_requirements')
        elif not i['related_requirements'] and not i.get('related_requirements_reason'): flag(i['id'], 'empty without a reason')

DEFAULT_MS = ('P1 gate 보고 전', 'P2 종료 전', 'P3 종료 전', 'P4 종료 전', 'P5 종료 전', 'P6 종료 전', 'P7 종료 전')
@check('R11', 'a BLOCKED item\'s milestone follows what blocks it: it is not the bare end of a phase when the item waits for a PR or for an item of a later phase; no item depends on an item of a later phase')
def _(flag):
    for i in ITEMS:
        if not is_open(i): continue
        deps = ' '.join(i.get('dependencies') or [])
        if i['status'] == 'BLOCKED' and re.search(r'PR #\d+', deps + ' ' + (i.get('activation_condition') or '')) and i['target_milestone'] in DEFAULT_MS:
            flag(i['id'], 'BLOCKED on a PR, milestone is the bare %r' % i['target_milestone'])
        for b in re.findall(r'BL-\d{3}', deps):
            if b not in BY: flag(i['id'], 'depends on %s which does not exist' % b); continue
            d = BY[b]
            if is_open(d) and d['target_phase'] in PHASES and i['target_phase'] in PHASES and PHASES.index(d['target_phase']) > PHASES.index(i['target_phase']):
                flag(i['id'], 'target %s depends on %s whose target is %s' % (i['target_phase'], b, d['target_phase']))

DELIVERY = ['implemented', 'tested', 'pr', 'ci', 'review', 'approval', 'merged', 'main_verified']
# ADR-029 decision 5: "이 결정 전에 DONE이 된 task에는 지금 소급해 채우지 않는다". The tasks that were DONE in the file at
# the commit that brought ADR-029 to main (7f1d88d), read from git when it is available.
def done_before_adr029():
    r = subprocess.run(['git', 'show', '7f1d88d:context/ACTIVE_TASKS.yaml'], capture_output=True, text=True)
    if r.returncode != 0:
        sys.stderr.write('git cannot read 7f1d88d:context/ACTIVE_TASKS.yaml: %s\n' % r.stderr.strip()); sys.exit(2)
    return set(t['id'] for t in json.loads(r.stdout)['tasks'] if t['status'] == 'DONE')
@check('R12', 'every task that is not TODO has a `delivery` object with ADR-029 decision 5\'s eight keys, each value starting with YES, NO, PENDING or N/A (tasks DONE before that decision are not back-filled, or carry merged and main_verified only: decision 7); a DONE task with a delivery has merged and main_verified YES')
def _(flag):
    old = done_before_adr029()
    for t in TASKS['tasks']:
        d = t.get('delivery')
        if t['status'] == 'TODO': continue
        if d is None:
            if not (t['status'] == 'DONE' and t['id'] in old): flag(t['id'], '%s without delivery' % t['status'])
            continue
        if t['status'] == 'DONE' and t['id'] in old and list(d.keys()) == ['merged', 'main_verified']:
            pass      # ADR-029 decisions 5 and 7: a task DONE before the decision that a gate requires gets these two
        elif list(d.keys()) != DELIVERY: flag(t['id'], 'delivery keys %s' % list(d.keys()))
        for k, v in d.items():
            if not re.match(r'^(YES|NO|PENDING|N/A)\b', str(v)): flag(t['id'], 'delivery.%s does not start with YES, NO, PENDING or N/A' % k)
        if t['status'] == 'DONE' and not (str(d.get('merged', '')).startswith('YES') and str(d.get('main_verified', '')).startswith('YES')):
            flag(t['id'], 'DONE without merged and main_verified YES')

def binding_parts(i):
    """What the item must meet: its acceptance criteria and the acceptance its source candidates carried
    (source_acceptance), without the clauses recorded as moved elsewhere, done on main or replaced.
    Each part comes with the reviewer severity it belongs to."""
    out = [(i.get('acceptance_criteria') or '', i['original_severity'])]
    sev = dict((m['id'], m.get('severity')) for m in i.get('members') or [] if 'status' in m)
    for e in i.get('source_acceptance') or []:
        t = e['text']
        for mv in e.get('moved') or []:
            t = t.replace(mv['clause'], ' ')
        out.append((t, sev.get(e['candidate'].split(':', 1)[1], i['original_severity'])))
    return out


def binding(i):
    return ' '.join(t for t, _ in binding_parts(i))


PROTECTED = re.compile(r'(AGENTS\.md|CLAUDE\.md|GEMINI\.md|prompts/|\.github/workflows|scripts/[a-z_.\-]+|Makefile|policies/|PROJECT_CONSTITUTION|db/migrations|ADR(?:-\d{3})?[^.]{0,60}?(?:본문|문장)[^.]{0,25}?(?:고친|고쳐|더한|더해|적는|적혀|적어|옮겨|바꾼|바꿔|들어간)|상태 줄[^.]{0,30}?(?:고친|고쳐|맞|적힌|적는|승인))|ADR-\d{3}(?: 결정 \d+| 한계 \d+)?(?:에 (?:있다|적)|의 목록과[^.]{0,40}같다)|한계 \d+의 글')
@check('R13', 'an open item marked `no` does not, by its own acceptance criteria or the acceptance carried from its sources (source_acceptance), change a path that needs explicit approval to merge: approved ADR text and status lines, AGENTS.md/CLAUDE.md/GEMINI.md, prompts/, .github/workflows/, scripts/, Makefile, policies/, the constitution, db/migrations (ADR-036 application detail 3)')
def _(flag):
    for i in ITEMS:
        if is_open(i) and i['approval_required'] == 'no':
            hits = sorted(set(m.group(0)[:40] for m in PROTECTED.finditer(binding(i))))
            if hits: flag(i['id'], 'acceptance names ' + ' | '.join(hits))

ALT = re.compile(r'(거나|또는)[^.]{0,70}?(까닭|이유가|차이가 문서|경우와)|(?:그대로 두|하지 않|가르지 않|늘리지 않|바꾸지 않)기로 하면|닫히거나')
@check('R14', 'the acceptance criteria (and the carried source_acceptance) of an item that is Critical or High, or of a line a reviewer rated high or medium, offer no alternative that is met by writing a reason down; where the owner is to choose (a `decision` item) the alternative is the owner\'s')
def _(flag):
    for i in ITEMS:
        if is_open(i) and i['approval_required'] != 'decision' and (i['priority'] in ('Critical', 'High') or i['original_severity'] in ('high', 'medium')):
            for text, sev in binding_parts(i):
                m = ALT.search(text)
                if m and (sev in ('high', 'medium') or i['priority'] in ('Critical', 'High')): flag(i['id'], '…%s…' % (text[max(0, m.start() - 30):m.end() + 10]))

# --- counts, recomputed here; the documents' sentences are generated from these numbers
def counts():
    c = collections.OrderedDict()
    op = [i for i in ITEMS if is_open(i)]
    c['items'] = len(ITEMS); c['open'] = len(op)
    for s in OPEN + CLOSED: c[s] = sum(1 for i in ITEMS if i['status'] == s)
    for p in ('Critical', 'High', 'Medium', 'Low', 'Enhancement'): c['open_' + p] = sum(1 for i in op if i['priority'] == p)
    for a in ('decision', 'merge', 'no'): c['open_' + a] = sum(1 for i in op if i['approval_required'] == a)
    dec = [i for i in op if i['approval_required'] == 'decision']
    c['decision_P1'] = sum(1 for i in dec if i['target_phase'] == 'P1')
    c['decision_later_phase'] = sum(1 for i in dec if i['target_phase'] in PHASES[1:])
    c['decision_module'] = sum(1 for i in dec if i['target_phase'] == '관련 모듈 변경 시')
    for p in PHASES + ['관련 모듈 변경 시']: c['open_target_' + p] = sum(1 for i in op if i['target_phase'] == p)
    linked = [i for i in op if i.get('related_task')]
    c['open_with_task'] = len(linked); c['tasks_linked'] = len(set(i['related_task'] for i in linked))
    c['members'] = sum(len(i.get('members') or []) for i in ITEMS)
    c['candidates_registered'] = sum(len(i.get('audit_candidates') or []) for i in ITEMS)
    c['tasks'] = len(TASKS['tasks'])
    return c
C = counts()
AUDIT, HANDOFF, STATUS = 'context/audits/2026-12-23_BACKLOG_AUDIT.md', 'context/HANDOFF.md', 'context/PROJECT_STATUS.md'
SENTENCES = [  # (file, which matches, regex with groups, the count keys the groups must equal)
 (AUDIT, 'all', r'열린 Critical은 (\d+)개다', ('open_Critical',)),
 (AUDIT, 'all', r'열린 High는 (\d+)개다', ('open_High',)),
 (AUDIT, 'all', r'목표 Phase가 P1인 것 (\d+), 뒤 Phase의 것 (\d+), 관련 module을 바꿀 때의 것 (\d+)', ('decision_P1', 'decision_later_phase', 'decision_module')),
 (AUDIT, 'all', r'ACCEPTED_LIMITATION (\d+), REJECTED (\d+), 열린 `merge` (\d+)개마다', ('ACCEPTED_LIMITATION', 'REJECTED', 'open_merge')),
 (AUDIT, 'all', r'\| 전체 발견 항목 \| (\d+) \|', ('items',)),
 (AUDIT, 'all', r'\| 자동 개발 편입 항목 \| (\d+) \| 개발 task를 가리키는 열린 항목. task는 (\d+)개다', ('open_with_task', 'tasks_linked')),
 (AUDIT, 'all', r'\| 별도 사용자 승인이 필요한 항목 \| (\d+) \+ (\d+) \|', ('NEEDS_APPROVAL', 'open_merge')),
 (HANDOFF, 'all', r'항목 (\d+)개, 열린 것 (\d+)개', ('items', 'open')),
 (HANDOFF, 'all', r'VERIFIED_DONE (\d+), DUPLICATE (\d+), SUPERSEDED (\d+), ACCEPTED_LIMITATION (\d+), REJECTED (\d+), 열린 것 (\d+)\(READY (\d+), PARTIALLY_IMPLEMENTED (\d+), SCHEDULED (\d+), BLOCKED (\d+), NEEDS_APPROVAL (\d+)\)',
  ('VERIFIED_DONE', 'DUPLICATE', 'SUPERSEDED', 'ACCEPTED_LIMITATION', 'REJECTED', 'open', 'READY', 'PARTIALLY_IMPLEMENTED', 'SCHEDULED', 'BLOCKED', 'NEEDS_APPROVAL')),
 (HANDOFF, 'all', r'열린 Critical은 (\d+)개다', ('open_Critical',)),
 (HANDOFF, 'all', r'목표 Phase가 P1인 것 (\d+), 뒤 Phase의 것 (\d+), 관련 module을 바꿀 때의 것 (\d+)', ('decision_P1', 'decision_later_phase', 'decision_module')),
 (HANDOFF, 'all', r'merge 때 명시 승인이 필요한 것은 (\d+)개다', ('open_merge',)),
 (STATUS, 'last', r'열린 Critical (\d+)\*\*', ('open_Critical',)),
 (STATUS, 'last', r'registry: 항목 (\d+)개, 열린 것 (\d+)개, 소유자의 결정을 기다리는 것 (\d+)개, 받아들인 한계 (\d+)개', ('items', 'open', 'NEEDS_APPROVAL', 'ACCEPTED_LIMITATION')),
]
@check('R15', 'the numbers that the audit report, HANDOFF and the latest PROJECT_STATUS entry state about the registry are the numbers recomputed from the registry')
def _(flag):
    for path, which, rx, keys in SENTENCES:
        ms = list(re.finditer(rx, read(path)))
        if not ms: flag(path, 'sentence not found: /%s/' % rx[:60]); continue
        for m in (ms if which == 'all' else ms[-1:]):
            got = tuple(int(x) for x in m.groups()); want = tuple(C[k] for k in keys)
            if got != want: flag(path, '"%s" says %s, the registry gives %s' % (m.group(0)[:44], got, dict(zip(keys, want))))

DOCS = ['context/audits/2026-12-23_BACKLOG_AUDIT.md', 'context/HANDOFF.md', 'context/PROJECT_STATUS.md', 'docs/adr/ADR-036.md',
        'context/ACTIVE_TASKS.yaml', 'context/BACKLOG.yaml', 'context/evidence/OPS-009/README.md', 'docs/TASK_CATALOG.md', 'docs/ROADMAP.md']
@check('R16', 'every BL id a document names exists in the registry')
def _(flag):
    for p in DOCS:
        for b in sorted(set(re.findall(r'BL-\d{3}', read(p)))):
            if b not in BY: flag(p, 'names %s' % b)

@check('R17', 'every open `merge` item and every ACCEPTED_LIMITATION or REJECTED item quotes the approval it rests on: `approval_basis` entries with source (file:line), words that stand on that line, and what the words cover (registry rule 4, ADR-036 application details 3 and 5)')
def _(flag):
    cache = {}
    for i in ITEMS:
        need = (is_open(i) and i['approval_required'] == 'merge') or i['status'] in ('ACCEPTED_LIMITATION', 'REJECTED')
        ab = i.get('approval_basis')
        if not need:
            continue
        if not ab: flag(i['id'], 'no approval_basis'); continue
        for n, e in enumerate(ab, 1):
            m = re.match(r'^(.+):(\d+)$', e.get('source') or '')
            if not m or not e.get('words') or not e.get('covers'): flag(i['id'], 'approval_basis %d is incomplete' % n); continue
            path, line = m.group(1), int(m.group(2))
            if path not in cache:
                cache[path] = (ROOT / path).read_text(encoding='utf-8').split('\n') if (ROOT / path).is_file() else None
            if cache[path] is None: flag(i['id'], 'approval_basis %d: no file %s' % (n, path)); continue
            if line > len(cache[path]) or e['words'] not in cache[path][line - 1]:
                flag(i['id'], 'approval_basis %d: the words are not on %s:%d' % (n, path, line))

@check('R18', 'every audit candidate is registered in exactly one item or listed as not registered; the evidence files agree with the registry')
def _(flag):
    where = {}
    for i in ITEMS:
        for k in i.get('audit_candidates') or []:
            if k in where: flag(k, 'in %s and %s' % (where[k], i['id']))
            where[k] = i['id']
    out = set(e['candidate'] for e in json.loads(read('context/evidence/OPS-009/not_registered.json'))['candidates'])
    seen = set()
    for p in sorted((ROOT / 'context/evidence/OPS-009/candidates').glob('*.json')):
        doc = json.loads(p.read_text(encoding='utf-8'))
        for c in doc['candidates']:
            k = '%s:%s' % (p.stem, c['key']); seen.add(k)
            ra = c.get('registered_as')
            if k in out:
                if k in where: flag(k, 'listed as not registered and registered in %s' % where[k])
            elif k not in where: flag(k, 'neither registered nor listed as not registered')
            elif ra != where[k]: flag(k, 'evidence file says %s, the registry has it in %s' % (ra, where[k]))
    for k in where:
        if k not in seen: flag(k, 'registered in %s, not in the evidence files' % where[k])

# ---------------------------------------------------------------- fourth round (2026-12-24): invariants over every record
# R19  what an item that needs no decision names. Not a verb pattern: every mention of an ADR, a policy, a gate file,
#      a verification target or script, a migration or the public contract has to be accounted for, item by item.
MENTION = re.compile(r'ADR-\d{3}|ADR(?!-\d)|POL-\d{3}|policies/|POLICY_REGISTRY|PROJECT_CONSTITUTION|헌법|AGENTS\.md|CLAUDE\.md|GEMINI\.md|prompts/|\.github/|scripts/|Makefile|validate_bundle|make [a-z][a-z-]+|db/migrations|migration|goose|api/|OpenAPI|\.proto|CONTRACTS')
def members_text(i):
    return ' '.join('%s %s' % (m['id'], m.get('gist') or '') for m in i.get('members') or [])
TASK_PATH = re.compile(r'^(db/migrations|policies/|docs/PROJECT_CONSTITUTION|AGENTS\.md|CLAUDE\.md|GEMINI\.md|prompts/|\.github/|scripts/|Makefile|docs/adr/|api/)')
TOUCH = ('read', 'edit-unprotected', 'edit')
READINGS = []
@check('R19', 'an open item that is not `decision` accounts for every ADR, policy, gate file, verification target or script, migration and public-contract name in its title, its effective acceptance (acceptance_criteria and the source_acceptance that is not moved) and its member lines (for `no` also the description): a `no` item states what the work changes (protected_reading.changes) and, for each name, how the work uses it (protected_reading.mentions: names, touch, use); a `merge` item names it in its approval_reason or in protected_reading.mentions. Every statement says how far the work touches the name (touch: read, edit-unprotected or edit); a `no` item has no statement with touch edit. When the task of a `no` item lists a protected path in its expected_files (ADR text, a gate file, a verification script, a migration, the contract), the item says which item of that task carries that path (protected_reading.task_paths). A statement that names something the item no longer mentions is flagged too')
def _(flag):
    for i in ITEMS:
        if not is_open(i) or i['approval_required'] == 'decision': continue
        no = i['approval_required'] == 'no'
        text = ' '.join([i['title'], binding(i), members_text(i)] + ([i['description']] if no else []))
        found = set(MENTION.findall(text))
        pr = i.get('protected_reading') or {}
        ment = pr.get('mentions') or []
        named = set(n for m in ment for n in m.get('names') or [])
        need = found if no else set(x for x in found if x not in (i.get('approval_reason') or ''))
        why = []
        if no and not pr.get('changes'): why.append('`no` without protected_reading.changes')
        miss = sorted(need - named)
        if miss: why.append('names without a statement: ' + ', '.join(miss))
        stale = sorted(named - found)
        if stale: why.append('a statement names what the item does not mention: ' + ', '.join(stale))
        if any(not m.get('use') for m in ment): why.append('a statement without `use`')
        bad = sorted(set(str(m.get('touch')) for m in ment if m.get('touch') not in TOUCH))
        if bad: why.append('a statement whose `touch` is not one of read, edit-unprotected, edit: ' + ', '.join(bad))
        if no and any(m.get('touch') == 'edit' for m in ment): why.append('`no` with a statement whose touch is edit')
        tp = sorted(f for f in (T.get(i.get('related_task')) or {}).get('expected_files') or [] if TASK_PATH.match(f)) if no else []
        if tp and not pr.get('task_paths'): why.append('its task %s lists protected paths and the item does not say which item carries them: %s' % (i['related_task'], ', '.join(tp)))
        if pr.get('task_paths') and not tp: why.append('task_paths is stated and the task lists no protected path')
        if why: flag(i['id'], '%s (%s): %s' % (i['approval_required'], i['status'], '; '.join(why)))
        if pr: READINGS.append((i['id'], i['approval_required'], pr))

# R20  the basis of a closure. Registry rule 4: the record of the approval must itself name the content.
OWNER_FILE = re.compile(r'^context/audits/\d{4}-\d{2}-\d{2}_OWNER_(INSTRUCTION|APPROVALS)')
NOT_BY_NAME = re.compile(r'항목별 답은 따로 없었다|승인으로 읽었|따로 고르지는 않았다')
_adr_cache = {}
def adr_lines(path):
    if path not in _adr_cache:
        f = ROOT / path
        _adr_cache[path] = f.read_text(encoding='utf-8').split('\n') if f.is_file() else None
    return _adr_cache[path]
def in_approval_section(lines, n):
    """Line n (1-based) stands under a heading that lists what the approval is asked for or what it settles."""
    head = None
    for k in range(n - 1, -1, -1):
        if lines[k].startswith('## '): head = lines[k]; break
    return bool(head and re.search(r'승인받는 것|승인하면 정해지는 것', head))
@check('R20', 'an ACCEPTED_LIMITATION or REJECTED item rests on at least one approval_basis entry that stands in a record of the owner\'s own words (context/audits/…OWNER_INSTRUCTION or OWNER_APPROVALS) or in the list an approved ADR was approved on ("승인받는 것", "승인하면 정해지는 것"); a status line alone is not a basis; no ADR it cites is still "제안"; neither the cited words nor the cited ADR\'s status line say that the owner gave no answer item by item or did not choose (registry rule 4)')
def _(flag):
    for i in ITEMS:
        if i['status'] not in ('ACCEPTED_LIMITATION', 'REJECTED'): continue
        strong = 0; why = []
        for n, e in enumerate(i.get('approval_basis') or [], 1):
            m = re.match(r'^(.+):(\d+)$', e.get('source') or '')
            if not m: continue
            path, line = m.group(1), int(m.group(2))
            if OWNER_FILE.match(path): strong += 1
            if NOT_BY_NAME.search(e.get('words') or ''): why.append('basis %d: the cited words say the owner did not answer or choose by name' % n)
            if path.startswith('docs/adr/'):
                ls = adr_lines(path)
                if ls is None: continue
                status = ls[2] if len(ls) > 2 else ''
                if '제안' in status.split('승인 전의 상태')[0] and not re.search(r'\*\*승인', status): why.append('basis %d: %s is still "제안" on its status line' % (n, path))
                if NOT_BY_NAME.search(status): why.append('basis %d: the status line of %s says the approval was read from a merge, with no answer item by item' % (n, path))
                if line != 3 and in_approval_section(ls, line): strong += 1
        if not strong: why.append('no basis in the owner\'s words or in an approved ADR\'s approval list: a status line alone (whole-document approval)')
        if why: flag(i['id'], '%s: %s' % (i['status'], '; '.join(sorted(set(why)))))

# R21  READY means the work can start today.
@check('R21', 'a READY item can start now: its task is TODO, IN_PROGRESS or IN_REVIEW, every task that task depends on is DONE, the task has no blocked_on, the item names no dependency, and its activation_condition starts with "지금 할 수 있다" or "시작했다". An item with an unmet precondition is SCHEDULED or BLOCKED and names the precondition in dependencies')
def _(flag):
    for i in ITEMS:
        if i['status'] != 'READY': continue
        t = T.get(i.get('related_task')); why = []
        if t is None: why.append('no task')
        else:
            if t['status'] not in ('TODO', 'IN_PROGRESS', 'IN_REVIEW'): why.append('task %s is %s' % (t['id'], t['status']))
            und = ['%s (%s)' % (d, T[d]['status'] if d in T else 'unknown') for d in t.get('depends_on') or [] if d not in T or T[d]['status'] != 'DONE']
            if und: why.append('task %s waits for %s' % (t['id'], ', '.join(und)))
            if t.get('blocked_on'): why.append('task %s has blocked_on' % t['id'])
        if i.get('dependencies'): why.append('names a dependency: %s' % '; '.join(i['dependencies'])[:90])
        if not re.match(r'^(지금 할 수 있다|시작했다)', i.get('activation_condition') or ''): why.append('activation_condition does not say it can start now: "%s"' % (i.get('activation_condition') or '')[:60])
        if why: flag(i['id'], '; '.join(why))

# R22  this change's own review findings (registry rule: what a review leaves open is registered).
LEDGER = 'context/evidence/OPS-009/review_findings.json'
@check('R22', 'every finding of every independent review round of this change (context/evidence/OPS-009/review_findings.json: round, reviewer, id, severity as the reviewer gave it) has a disposition: closed by that reviewer in a later round, fixed in a named commit range and waiting for that reviewer, or registered as a registry item that exists and is open; a finding without one is flagged')
def _(flag):
    f = ROOT / LEDGER
    if not f.is_file(): flag(LEDGER, 'no ledger of this change\'s review findings'); return
    seen = set()
    for e in json.loads(f.read_text(encoding='utf-8'))['findings']:
        key = 'round %s %s %s' % (e.get('round'), e.get('reviewer'), e.get('id'))
        if key in seen: flag(key, 'listed twice')
        seen.add(key)
        if e.get('severity') not in ('high', 'medium', 'low'): flag(key, 'severity %r' % e.get('severity'))
        d = e.get('disposition') or {}
        k = d.get('kind')
        if k == 'closed_by_reviewer':
            if not d.get('round'): flag(key, 'closed_by_reviewer without the round')
        elif k == 'fixed':
            if not d.get('where'): flag(key, 'fixed without where')
        elif k == 'item':
            its = d.get('items') or []
            if not its: flag(key, 'registered without an item')
            for b in its:
                if b not in BY: flag(key, 'registered as %s, which does not exist' % b)
                elif not is_open(BY[b]): flag(key, 'registered as %s, which is %s' % (b, BY[b]['status']))
            if not d.get('trigger'): flag(key, 'registered without its trigger')
        else: flag(key, '%s (%s): no disposition' % (e.get('severity'), (e.get('about') or '')[:70]))

total = 0
print('registry_rules_check: %d items, %d tasks' % (len(ITEMS), len(TASKS['tasks'])))
for cid, rule, flags in RESULTS:
    total += len(flags)
    print('%s  %s  %s' % (cid, 'ok  ' if not flags else 'FLAG', rule))
    print('      flagged: %d' % len(flags))
    for f in flags: print('      - ' + f)
print('R19 statements (protected_reading), as the items carry them: %d' % len(READINGS))
for bid, cls, pr in READINGS:
    print('      - %s (%s) changes: %s' % (bid, cls, pr.get('changes') or '-'))
    for m in pr.get('mentions') or []:
        print('          %s [%s]: %s' % (', '.join(m.get('names') or []), m.get('touch'), m.get('use')))
    if pr.get('task_paths'): print('          task paths: %s' % pr['task_paths'])
print('exceptions used: %d' % len(USED_EXC))
for cid, rec, e in USED_EXC:
    print('      - %s %s: %s%s' % (cid, rec, e['reason'], (' [tracked by %s]' % e['tracked_by']) if e.get('tracked_by') else ''))
unused = [(r, k) for r, d in EXC.items() for k in d if (r, k) not in [(a, b) for a, b, _ in USED_EXC]]
for r, k in unused: print('      - UNUSED exception %s %s' % (r, k))
total += len(unused)
print('counts:')
for k, v in C.items(): print('      %s = %s' % (k, v))
print('not checked by a program (applied by reading; the reading is in the items):')
print('      - whether the quoted words of an approval cover the item\'s content (R17 checks only that the words stand where the item says)')
print('      - whether an item is `decision` or `merge` where the content is at the boundary (ADR-036 limit 10)')
print('      - whether R13 and R14 miss a path or an alternative written in other words: both look for the words listed in this file')
print('      - whether an R19 statement is true (the check sees that every name has one and prints them), and work on protected code that the item describes without any of the names R19 looks for (authentication, sessions, permissions, certificates, signatures, secrets: read item by item for the `no` and `merge` items, not for `decision`)')
print('      - whether an approval list was answered item by item where the record does not say (R20 flags the records that say it was not)')
print('      - whether an activation condition that says "지금 할 수 있다" is true (R21 checks the task, its dependencies and the wording)')
print('      - whether related_requirements names the right ids (R10 checks presence)')
print('total flagged: %d' % total)
if '--counts' in sys.argv:
    pathlib.Path(sys.argv[sys.argv.index('--counts') + 1]).write_text(json.dumps(C, ensure_ascii=False, indent=1) + '\n')
sys.exit(1 if total else 0)
