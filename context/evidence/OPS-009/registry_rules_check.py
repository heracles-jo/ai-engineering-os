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
TASK_ID = re.compile(r'(?<![A-Za-z0-9-])((?:P\d|OPS)-(?:\d{3}[A-Z]?|GATE))(?![0-9A-Za-z])')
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

@check('R06', 'a READY item names a task that exists; item.related_task and task.backlog_ids point at each other; an open item that needs no decision, names no task of its own, and whose acceptance_criteria (the carried source_acceptance is not scanned) name a task that is not DONE lists that task as a dependency or is linked to it; an item that already names a task is not looked at from this side (registry rules 2 and 3)')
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
    # fifth round: from the acceptance side. An open item that needs no decision, names no task, and whose own
    # acceptance criteria name a task that exists and is not DONE, either is that task's work (then the two are linked)
    # or waits for it (then `dependencies` names the task).
    for i in ITEMS:
        if is_open(i) and i['approval_required'] != 'decision' and not i.get('related_task'):
            deps = ' '.join(i.get('dependencies') or [])
            for t in sorted(set(TASK_ID.findall(i.get('acceptance_criteria') or ''))):
                if t in T and T[t]['status'] != 'DONE' and t not in deps:
                    flag(i['id'], 'its acceptance criteria name task %s (%s); the item names no task and does not list that task as a dependency' % (t, T[t]['status']))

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
MENTION = re.compile(r'ADR-\d{3}|ADR(?!-\d)|POL-\d{3}|policies/|POLICY_REGISTRY|PROJECT_CONSTITUTION|헌법|AGENTS\.md|CLAUDE\.md|GEMINI\.md|prompts/|\.github/|scripts/|Makefile|validate_bundle|make [a-z][a-z0-9-]+|db/migrations|migration|goose|api/|OpenAPI|\.proto|CONTRACTS')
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
        unnamed = [f for f in tp if f not in (pr.get('task_paths') or '')] if pr.get('task_paths') else []
        if unnamed: why.append('task_paths does not name these protected paths of task %s: %s' % (i['related_task'], ', '.join(unnamed)))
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
@check('R21', 'a READY item can start now: its task is TODO, IN_PROGRESS or IN_REVIEW, every task that task depends on is DONE, the task has no blocked_on, the item names no dependency, and its activation_condition starts with "지금 할 수 있다" or "시작했다". A BLOCKED item names what blocks it in `dependencies`. An item with an unmet precondition is SCHEDULED or BLOCKED and names the precondition in dependencies')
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
    # fifth round: what blocks a BLOCKED item is in `dependencies`, not only in the prose of its activation condition
    for i in ITEMS:
        if i['status'] == 'BLOCKED' and not i.get('dependencies'):
            flag(i['id'], 'BLOCKED and `dependencies` is empty: "%s"' % (i.get('activation_condition') or '')[:70])

# R22  this change's own review findings (registry rule: what a review leaves open is registered).
LEDGER = 'context/evidence/OPS-009/review_findings.json'
@check('R22', 'every finding of every independent review round of this change (context/evidence/OPS-009/review_findings.json: round, reviewer, id, severity as the reviewer gave it) has a disposition: closed by that reviewer in a round later than the last one that reported it open, fixed after that last round in a named commit range and waiting for that reviewer, or registered as a registry item that exists and is open; a finding without one is flagged')
def _(flag):
    f = ROOT / LEDGER
    if not f.is_file(): flag(LEDGER, 'no ledger of this change\'s review findings'); return
    seen = set()
    doc = json.loads(f.read_text(encoding='utf-8'))
    rounds = {r_.get('round'): r_ for r_ in doc.get('rounds') or []}
    if not doc.get('findings'): flag(LEDGER, 'the ledger lists no finding')
    if not rounds: flag(LEDGER, 'the ledger lists no round')
    for n_, r_ in sorted(rounds.items()):
        for who, verdict in sorted((r_.get('verdicts') or {}).items()):
            mine = [e for e in doc.get('findings') or [] if e.get('round') == n_ and e.get('reviewer') == who]
            still = [e for e in doc.get('findings') or [] if e.get('reviewer') == who and n_ in (e.get('open_in') or [])]
            if verdict == 'FAIL' and not mine and not still: flag('round %s %s' % (n_, who), 'verdict FAIL and the ledger has no finding of that round')
    last = max(rounds) if rounds else 0
    for o in doc.get('observations') or []:
        okey = 'round %s %s %s (observation)' % (o.get('round'), o.get('reviewer'), o.get('id'))
        if not (o.get('disposition') or {}).get('what'): flag(okey, 'an observation without what was done about it')
    for e in doc.get('findings') or []:
        key = 'round %s %s %s' % (e.get('round'), e.get('reviewer'), e.get('id'))
        if e.get('round') not in rounds or e.get('reviewer') not in (rounds.get(e.get('round')) or {}).get('verdicts', {}):
            flag(key, 'its round or reviewer is not in the list of rounds')
        reported = max([e.get('round') or 0] + list(e.get('open_in') or []))
        if key in seen: flag(key, 'listed twice')
        seen.add(key)
        if e.get('severity') not in ('high', 'medium', 'low'): flag(key, 'severity %r' % e.get('severity'))
        d = e.get('disposition') or {}
        k = d.get('kind')
        if k == 'closed_by_reviewer':
            if not d.get('round'): flag(key, 'closed_by_reviewer without the round')
            elif d['round'] <= reported: flag(key, 'closed_by_reviewer in round %s, and the reviewer reported it open in round %s' % (d['round'], reported))
            elif d['round'] not in rounds or e.get('reviewer') not in (rounds[d['round']].get('verdicts') or {}): flag(key, 'closed in round %s, which has no verdict of that reviewer' % d['round'])
        elif k == 'fixed':
            if not d.get('where'): flag(key, 'fixed without where')
            if d.get('after_round') != reported: flag(key, 'fixed after round %s, and the reviewer last reported it open in round %s: the fix that answers that round is not recorded' % (d.get('after_round'), reported))
        elif k == 'item':
            its = d.get('items') or []
            if not its: flag(key, 'registered without an item')
            for b in its:
                if b not in BY: flag(key, 'registered as %s, which does not exist' % b)
                elif not is_open(BY[b]): flag(key, 'registered as %s, which is %s' % (b, BY[b]['status']))
            if not d.get('trigger'): flag(key, 'registered without its trigger')
        else: flag(key, '%s (%s): no disposition' % (e.get('severity'), (e.get('about') or '')[:70]))

# ---------------------------------------------------------------- fifth round (2026-12-24): the unit is the obligation
# The fourth round made every item carry a statement, a quotation or a destination and checked that it is there.
# What a statement has to cover is each obligation inside the item: a member line, a clause. R23–R27 check per line
# and per clause what R19–R21 checked per item.

# R23  the basis of a closure, line by line (registry rule 4).
LINE_SUMMARY = collections.Counter()
LINE_NOTES = []
def limit_lines(path):
    """{number: line number} of the numbered lines under a heading that names limits (## 한계 …)."""
    out = {}; on = False
    for n, l in enumerate(adr_lines(path) or [], 1):
        if l.startswith('## '): on = ('한계' in l) and ('승인' not in l)
        m = re.match(r'^(\d+)\. ', l)
        if on and m: out[int(m.group(1))] = n
    return out
def names_number(text, n, word, total=None):
    """How `text` names number n of `word` (한계 or 결정): 'number', 'range', 'count', 'all' or None."""
    for m in re.finditer(r'(\d+)\s*[–~-]\s*(\d+)', text):
        if int(m.group(1)) <= n <= int(m.group(2)) and word in text[max(0, m.start() - 12):m.start()]: return 'range'
    for m in re.finditer(r'%s\s*((?:\d+번?)(?:\s*[·,]\s*\d+번?)*)' % word, text):
        if n in [int(x) for x in re.findall(r'\d+', m.group(1))]: return 'number'
    for m in re.finditer(r'((?:\d+번)(?:\s*[·,과와]\s*\d+번)*)', text):
        if n in [int(x) for x in re.findall(r'\d+', m.group(1))]: return 'number'
    if word == '한계':
        m = re.search(r'위 한계 (\d+)개', text)
        if m: return 'count' if n <= int(m.group(1)) else None
        if re.search(r'한계들|위 한계', text): return 'all'
    return None
def strong_entry(e):
    """The entry stands in a record of the owner's own words or in the approval list of an ADR (not its status line)."""
    m = re.match(r'^(.+):(\d+)$', (e or {}).get('source') or '')
    if not m: return None
    path, line = m.group(1), int(m.group(2))
    if OWNER_FILE.match(path): return (path, line)
    if path.startswith('docs/adr/'):
        ls = adr_lines(path)
        if ls and line != 3 and in_approval_section(ls, line): return (path, line)
    return None
def closure_lines(i):
    ms = i.get('members') or []
    if not ms: return [(x.get('id'), x) for x in i.get('closure_lines') or []]
    ids = [m['id'] for m in ms]
    return [(m['id'], m) for m in ms if not ('status' in m and any(x.startswith(m['id'] + ' / ') for x in ids))]
def line_numbers(mid, gist):
    """Limit numbers a member line names, for the diagnosis of a line without its own basis."""
    out = [int(x) for g in re.findall(r'한계\s*((?:\d+)(?:\s*[·,]\s*\d+)*)', mid + ' ' + (gist or '')) for x in re.findall(r'\d+', g)]
    m = re.match(r'^(\d+)(?: |$)', mid)
    if m: out.append(int(m.group(1)))
    return sorted(set(out))
@check('R23', 'every line of an ACCEPTED_LIMITATION or REJECTED item (each member line; a group line stands for itself only when it has no lines under it; an item without members lists its lines in `closure_lines`) carries its own `basis`: an `approval_basis` entry of the item that stands in a record of the owner\'s own words or in the approval list of an approved ADR (never its status line), and whose cited line names that line\'s limit or decision by number, by a range or count that contains it, by "the limits" as a whole ("한계들", "위 한계"), or by words the line quotes (`names`); a bare "N번" on the cited line counts as that number whatever it numbers there, so the check cannot tell a limit from another numbered thing on the same line. A line no such entry reaches is not closed: it is moved to an open item (registry rule 4)')
def _(flag):
    for i in ITEMS:
        if i['status'] not in ('ACCEPTED_LIMITATION', 'REJECTED'): continue
        lines = closure_lines(i)
        if not lines: flag(i['id'], 'no member line and no `closure_lines`: nothing says what the closure covers')
        ab = i.get('approval_basis') or []
        for mid, m in lines:
            LINE_SUMMARY['lines'] += 1
            b = m.get('basis')
            if not b:
                nums = line_numbers(mid or '', m.get('gist'))
                reach = []
                for e in ab:
                    se = strong_entry(e)
                    if not se: continue
                    full = (adr_lines(se[0]) or [''] * se[1])[se[1] - 1] if se[0].startswith('docs/adr/') else e.get('words') or ''
                    reach += [names_number(full, n, '한계') for n in nums]
                how = 'some entry of the item names a number the line carries' if nums and any(reach) else 'no entry of the item names it' if nums else 'the line carries no limit number'
                LINE_SUMMARY['without its own basis: ' + how] += 1
                flag('%s line "%s"' % (i['id'], mid), 'no basis of its own (%s)' % how); continue
            k = b.get('entry')
            if not isinstance(k, int) or not 1 <= k <= len(ab): flag('%s line "%s"' % (i['id'], mid), 'basis names entry %r, and the item has %d' % (k, len(ab))); continue
            se = strong_entry(ab[k - 1])
            if not se: flag('%s line "%s"' % (i['id'], mid), 'its basis is approval_basis %d (%s): not the owner\'s words and not an approval list (a status line or other text)' % (k, ab[k - 1].get('source'))); continue
            path, line = se
            src = (ROOT / path).read_text(encoding='utf-8').split('\n') if (ROOT / path).is_file() else []
            full = src[line - 1] if 0 < line <= len(src) else ''
            hows = []
            for word, key in (('한계', 'limit'), ('결정', 'decision')):
                v = b.get(key)
                for n in ([v] if isinstance(v, int) else list(v or [])):
                    if key == 'limit' and path.startswith('docs/adr/') and n not in limit_lines(path): flag('%s line "%s"' % (i['id'], mid), '%s has no limit %d' % (path, n))
                    h = names_number(full, n, word)
                    if not h: flag('%s line "%s"' % (i['id'], mid), '%s:%d does not name %s %d' % (path, line, word, n))
                    else: hows.append(h)
            if b.get('names'):
                if b['names'] not in full: flag('%s line "%s"' % (i['id'], mid), 'the words it quotes are not on %s:%d' % (path, line))
                else: hows.append('words')
            if not hows and not (b.get('limit') or b.get('decision') or b.get('names')): flag('%s line "%s"' % (i['id'], mid), 'its basis says neither which limit or decision nor which words name it')
            for h in sorted(set(hows)): LINE_SUMMARY['named by ' + h] += 1
            LINE_NOTES.append('%s "%s" <- %s:%d by %s' % (i['id'], mid, path, line, '+'.join(sorted(set(hows))) or '?'))

# R24  the Phase of every obligation. A clause or a member line that names a later Phase than the item's target cannot be met by the item's milestone.
LATER = re.compile(r'P([2-7])-\d{3}[A-Z]?|P([2-7])-GATE|(?<![A-Za-z0-9-])P([2-7])(?![0-9A-Za-z-])|도입 Phase마다|Phase마다|뒤 Phase|각 Phase|이후 Phase')
def later_names(text, ph):
    out = set()
    for x in LATER.finditer(text):
        d = [g for g in x.groups() if g]
        if d and int(d[0]) <= ph: continue
        if not d and ph >= 7: continue
        out.add(x.group(0))
    return out
PHASE_READINGS = []
def accounted(i, key, found, flagwhy):
    st = i.get(key) or []
    named = set(n for m in st for n in m.get('names') or [])
    miss = sorted(found - named)
    if miss: flagwhy.append('names without a statement in `%s`: %s' % (key, ', '.join(miss)))
    stale = sorted(named - found)
    if stale: flagwhy.append('`%s` names what the item does not mention: %s' % (key, ', '.join(stale)))
    if any(not m.get('use') for m in st): flagwhy.append('a `%s` statement without `use`' % key)
@check('R24', 'an open item whose target is a Phase names no later Phase or later task (P3-…, "P4", "뒤 Phase", "각 Phase", "Phase마다" …) in its activation condition, its effective acceptance (acceptance_criteria and the source_acceptance that is not moved) or its member lines, unless `phase_reading` says for that name why it is not an obligation of this item (where the obligation is, by item); a statement is matched by the name, so one statement covers every place the item uses that name. A clause moved to another item is moved to one whose target is not earlier than the Phase the clause names (registry rule 10)')
def _(flag):
    for i in ITEMS:
        if not is_open(i): continue
        m = re.match(r'P(\d)', i.get('target_phase') or '')
        why = []
        if m:
            ph = int(m.group(1))
            found = later_names(' '.join([i.get('activation_condition') or '', binding(i), members_text(i)]), ph)
            accounted(i, 'phase_reading', found, why)
            if i.get('phase_reading'): PHASE_READINGS.append((i['id'], i['target_phase'], i['phase_reading']))
        elif i.get('phase_reading'): why.append('`phase_reading` on an item whose target is not a Phase')
        for e in i.get('source_acceptance') or []:
            for mv in e.get('moved') or []:
                to = BY.get(mv.get('to') or '')
                tm = re.match(r'P(\d)', (to or {}).get('target_phase') or '')
                if to and tm:
                    late = later_names(mv['clause'], int(tm.group(1)))
                    if late: why.append('a clause moved to %s (target %s) names %s' % (to['id'], to['target_phase'], ', '.join(sorted(late))))
        if why: flag(i['id'], '%s target %s: %s' % (i['status'], i.get('target_phase'), '; '.join(why)))

# R25  what "can start today" has to mean for every clause: an ordering written anywhere is mirrored, and no clause waits for an environment or a consent that is not there.
ORDER = re.compile(r'전에|먼저|앞서')
ENV = re.compile(r'실제 keychain|실제 Keychain|Secret Service|keychain|Keychain|Windows|Linux|실제 기기|실제 장비|실제 Mac|두 Mac|두 PC|두 대|provider 계정|계정|동의|소유자가|소유자의|공인 인증서|production|운영 환경')
def task_ids(s):
    out = set(TASK_ID.findall(s))
    for m in re.finditer(r'((?:P\d|OPS)-\d{3})([A-Z])((?:·[A-Z])+)', s):
        for ch in [m.group(2)] + m.group(3).split('·')[1:]: out.add(m.group(1) + ch)
    return out
def starts_now(i):
    return i['status'] == 'READY' or (i['status'] == 'PARTIALLY_IMPLEMENTED' and re.match(r'^(지금 할 수 있다|시작했다)', i.get('activation_condition') or ''))
START_READINGS = []
@check('R25', 'for every item that can start today (READY, or PARTIALLY_IMPLEMENTED with an activation condition that says so): (i) a sentence in any open item\'s activation_condition, acceptance_criteria or description (those three fields only: dependencies, member lines, notes and carried source_acceptance are not scanned) that names that item, or the task it belongs to, together with one of the three words "전에", "먼저", "앞서" is mirrored in the waiting item\'s `dependencies` (or the item that wrote the sentence says in `ordering_reading` why it does not bind), and (ii) every word in its effective acceptance or member lines that names an environment or a consent (a real keychain, Windows, Linux, real machines, an account, the owner) has a statement in `start_reading` saying that it is present today, or the clause is moved to an item that waits for it (registry rule 3)')
def _(flag):
    for x in ITEMS:
        if not is_open(x): continue
        named_away = set(n for m in x.get('ordering_reading') or [] for n in m.get('names') or [])
        seen_y = set()
        for f in ('activation_condition', 'acceptance_criteria', 'description'):
            for s_ in re.split(r'(?<=[다.])\s', x.get(f) or ''):
                if not ORDER.search(s_): continue
                ys = set()
                for t in task_ids(s_):
                    if t in T and t != x.get('related_task'): ys |= set(b for b in T[t].get('backlog_ids') or [] if b in BY)
                ys |= set(b for b in re.findall(r'BL-\d{3}', s_) if b in BY and b != x['id'])
                for b in sorted(ys):
                    y = BY[b]
                    if not starts_now(y): continue
                    seen_y.add(b)
                    if x['id'] in ' '.join(y.get('dependencies') or []) or b in named_away: continue
                    flag(b, '%s says in its %s "%s" and %s (%s) does not list %s as a dependency' % (x['id'], f, s_.strip()[:80], b, y['status'], x['id']))
        stale = sorted(named_away - seen_y)
        if stale: flag(x['id'], '`ordering_reading` names what no ordering sentence of the item reaches: %s' % ', '.join(stale))
    for i in ITEMS:
        if not is_open(i): continue
        if not starts_now(i):
            if i.get('start_reading'): flag(i['id'], '`start_reading` on an item that does not say it can start today')
            continue
        why = []
        accounted(i, 'start_reading', set(ENV.findall(binding(i) + ' ' + members_text(i))), why)
        if why: flag(i['id'], '%s: %s' % (i['status'], '; '.join(why)))
        if i.get('start_reading'): START_READINGS.append((i['id'], i['status'], i['start_reading']))

# R26  authorization inside the items that need no decision. No program can close this: the reading is done once, completely, and recorded.
REAL = re.compile(r'실제 (?:provider|호출|실행|로그인|계정|keychain|Keychain|기기|장비|Mac|PC|공인|smoke)|로그인|OAuth|계정|production|운영 환경|소유자의 PC|두 Mac|두 PC|두 대|smoke|Keychain|keychain|Windows')
PENDING = re.compile(r'(?<![A-Za-z0-9])C[1-8](?![0-9A-Za-z])|BL-\d{3}')
AUTH_KEYS = ('approved_value', 'real_execution', 'pending_decision')
AUTH_READINGS = []
@check('R26', 'every open item that needs no decision (`no` or `merge`) carries `authorization_reading`: what the author read, clause by clause and line by line, about (approved_value) a value or decision an approved ADR lists as approved, (real_execution) real provider authentication, login, session or execution, a real keychain, production or the owner\'s accounts, and (pending_decision) a decision recorded as pending elsewhere. Every word of that kind in its activation condition, effective acceptance or member lines, and every `decision` item or pending question (C1–C8) it names outside its `dependencies`, has a statement (`names`). A portion bound to a decision (`bound`) names an open item, of any status, that the item lists in `dependencies` with the sentence that the portion does not start before the answer (registry rule 13); `bound` is optional, and the check does not find a portion that should have been bound and is not. This checks that the reading is recorded and consistent, not that it is right')
def _(flag):
    for i in ITEMS:
        if not is_open(i) or i['approval_required'] == 'decision': continue
        ar = i.get('authorization_reading')
        if not ar: flag(i['id'], '%s (%s): no authorization_reading' % (i['approval_required'], i['status'])); continue
        why = []
        for k in AUTH_KEYS:
            if not ar.get(k): why.append('authorization_reading.%s is empty' % k)
        text = ' '.join([i.get('activation_condition') or '', binding(i), members_text(i)])
        deps = ' '.join(i.get('dependencies') or [])
        found = set(REAL.findall(text))
        found |= set(x for x in PENDING.findall(text) if (not x.startswith('BL-') or (x in BY and BY[x]['status'] == 'NEEDS_APPROVAL' and x != i['id'])) and x not in deps)
        st = ar.get('names') or []
        named = set(n for m in st for n in m.get('names') or [])
        if sorted(found - named): why.append('names without a statement: ' + ', '.join(sorted(found - named)))
        if sorted(named - found): why.append('a statement names what the item does not mention: ' + ', '.join(sorted(named - found)))
        if any(not m.get('use') for m in st): why.append('a statement without `use`')
        for bd in ar.get('bound') or []:
            to = BY.get(bd.get('to') or '')
            if not to or not is_open(to): why.append('bound to %s, which is not an open item' % bd.get('to'))
            elif not any(to['id'] in d and '시작하지 않는다' in d for d in i.get('dependencies') or []): why.append('bound to %s, and no dependency names it with "시작하지 않는다"' % to['id'])
            if not bd.get('portion'): why.append('a bound portion without its text')
        if why: flag(i['id'], '%s (%s): %s' % (i['approval_required'], i['status'], '; '.join(why)))
        AUTH_READINGS.append((i['id'], i['approval_required'], ar))

# R27  a clause that left an item is not restated in it (registry rule 10: one item per clause).
@check('R27', 'a clause recorded as moved to another item (`moved` with `to`) does not stand in the acceptance criteria of the item it left, and neither do the words it has in its new home (`home_words`); the item it went to is open')
def _(flag):
    for i in ITEMS:
        if not is_open(i): continue
        acc = i.get('acceptance_criteria') or ''
        for e in i.get('source_acceptance') or []:
            for mv in e.get('moved') or []:
                if not mv.get('to'): continue
                if mv['clause'] in acc: flag(i['id'], 'the clause moved to %s still stands in its acceptance criteria: "%s"' % (mv['to'], mv['clause'][:60]))
                elif mv.get('home_words') and mv['home_words'] in acc: flag(i['id'], 'the words the clause has in %s stand in this item\'s acceptance criteria too: "%s"' % (mv['to'], mv['home_words'][:60]))
                if mv['to'] in BY and not is_open(BY[mv['to']]): flag(i['id'], 'a clause is moved to %s, which is %s' % (mv['to'], BY[mv['to']]['status']))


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
print('R23 lines of closed limitations and rejections: %d' % LINE_SUMMARY.pop('lines', 0))
for k, v in sorted(LINE_SUMMARY.items()): print('      %5d  %s' % (v, k))
for l in LINE_NOTES: print('      - ' + l)
print('R24 statements (phase_reading), as the items carry them: %d' % len(PHASE_READINGS))
for bid, ph, st in PHASE_READINGS:
    for m in st: print('      - %s (target %s) %s: %s' % (bid, ph, ', '.join(m.get('names') or []), m.get('use')))
print('R25 statements (start_reading), as the items carry them: %d' % len(START_READINGS))
for bid, stt, st in START_READINGS:
    for m in st: print('      - %s (%s) %s: %s' % (bid, stt, ', '.join(m.get('names') or []), m.get('use')))
print('R26 readings (authorization_reading), as the items carry them: %d' % len(AUTH_READINGS))
for bid, cls, ar in AUTH_READINGS:
    print('      - %s (%s) approved value: %s | real execution: %s | pending decision: %s' % (bid, cls, ar.get('approved_value'), ar.get('real_execution'), ar.get('pending_decision')))
    for m in ar.get('names') or []: print('          %s: %s' % (', '.join(m.get('names') or []), m.get('use')))
    for bd in ar.get('bound') or []: print('          bound to %s: %s' % (bd.get('to'), bd.get('portion')))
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
print('      - whether a `basis` of a closed line is the right reading of the approval (R23 checks that the cited line stands in an approval list or the owner\'s record and names the number or the quoted words; "the limits" as a whole is taken to reach every numbered limit of that ADR, a status line is not)')
print('      - whether a `phase_reading` or `start_reading` statement is true, and a later Phase or a missing environment that the item describes in words the two patterns do not hold (R24, R25)')
print('      - whether an `authorization_reading` is right: it is the author\'s complete reading at the commit that recorded it, not a check (R26 sees that it is there, that the listed words have a statement and that a bound portion is in `dependencies`)')
print('      - whether a clause that left an item is restated in it in other words (R27 compares the exact clause and its home words)')
print('      - whether a source an item says it reads first (a review report, a definition, a commit) is in the repository or on a named remote ref (R21 checks the task and the wording; read item by item for the READY items in the sixth round)')
print('      - whether the effective acceptance (acceptance_criteria and the carried text after `moved` and `replaced`) agrees with the readings written beside it, whether every alternative a `decision` item offers can be completed under its carried text, and whether a member line attributes to the owner a choice an open item still asks: read once in the sixth round over the places the fifth round changed (README "6차: 고친 결과"), not checked')
print('      - an ordering written only in dependencies, member lines, notes or carried source_acceptance (R25 scans three fields for three words), and an unfinished task named only in carried source_acceptance or by an item that already names another task (R06)')
print('total flagged: %d' % total)
if '--counts' in sys.argv:
    pathlib.Path(sys.argv[sys.argv.index('--counts') + 1]).write_text(json.dumps(C, ensure_ascii=False, indent=1) + '\n')
sys.exit(1 if total else 0)
