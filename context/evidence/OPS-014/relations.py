#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Who names each item this change made or changed, and whom it names.

usage: python3 context/evidence/OPS-014/relations.py [base]      (base defaults to 60c235b)

For every registry item that is new or differs from `base` (git show base:context/BACKLOG.yaml)
it lists
  - the items and tasks its `dependencies` name, and the ones its other fields name,
  - every other registry item that names it (and in which fields),
  - every task record that names it (and in which fields),
  - the documents that name it (number of lines),
and then a short list of things a program can compare:
  F1  a dependency names an id that is not in the registry or the task list
  F2  a dependency names an item that is already closed
  F3  `authorization_reading.bound` names an item that no dependency of the item names
  F4  `related_task` and the task's `backlog_ids` disagree (either direction)
  F5  a task's `blocked_on` names an item that is missing or closed
  F6  an open item's dependencies name this item although this item is closed
  P   pairs "A's dependencies name B": whether B's own text names A (a list to read, not a flag)
  D   dependencies that name a DONE task (a list to read: such a text names whose report or
      commit it is, and a finished task is not waited on)

This is a reading aid, not a gate, and it exits 0 unless it cannot read its inputs.
It does not judge whether a relation is true, whether two texts say the same thing, or
whether a name in an acceptance text is a predecessor (predecessors.py lists those).
It reads only ids: a relation written without an id (for example "the three proposed tasks")
is invisible to it and is listed by hand in the README.
"""
import json, re, subprocess, sys, os, collections

ROOT = subprocess.run(['git', 'rev-parse', '--show-toplevel'], capture_output=True, text=True).stdout.strip()
BASE = sys.argv[1] if len(sys.argv) > 1 else '60c235b'
OPEN = ('READY', 'PARTIALLY_IMPLEMENTED', 'SCHEDULED', 'BLOCKED', 'NEEDS_APPROVAL')
TASK_CLOSED = ('DONE',)
ID = re.compile(r'BL-\d{3}|(?<![A-Za-z0-9-])(?:P\d-\d{3}[A-Z]?|P\d-GATE|OPS-\d{3}[A-Z]?)(?![0-9])')
DOCS = ['context/audits/2026-12-23_BACKLOG_AUDIT.md', 'context/HANDOFF.md', 'context/PROJECT_STATUS.md',
        'context/evidence/OPS-014/README.md', 'context/evidence/OPS-014/ready_members.md',
        'context/evidence/OPS-013/backlog_changes.md']

def show(ref, path):
    r = subprocess.run(['git', 'show', '%s:%s' % (ref, path)], capture_output=True, cwd=ROOT)
    if r.returncode != 0:
        sys.stderr.write('cannot read %s:%s\n' % (ref, path)); sys.exit(2)
    return r.stdout.decode('utf-8')

def text(v):
    return v if isinstance(v, str) else json.dumps(v, ensure_ascii=False)

def ids_in(v):
    return sorted(set(ID.findall(text(v))))

now = json.load(open(os.path.join(ROOT, 'context/BACKLOG.yaml'), encoding='utf-8'))['items']
old = {i['id']: i for i in json.loads(show(BASE, 'context/BACKLOG.yaml'))['items']}
tasks = json.load(open(os.path.join(ROOT, 'context/ACTIVE_TASKS.yaml'), encoding='utf-8'))['tasks']
I = {i['id']: i for i in now}
T = {t['id']: t for t in tasks}
subjects = [i['id'] for i in now if i['id'] not in old or old[i['id']] != i]
new = [k for k in subjects if k not in old]

item_fields = [k for k in ('dependencies', 'activation_condition', 'acceptance_criteria', 'members', 'note',
                           'description', 'authorization_reading', 'protected_reading', 'approval_reason',
                           'deferral_reason', 'target_milestone', 'start_reading', 'title')]
task_fields = ['backlog_ids', 'depends_on', 'blocked_on', 'acceptance', 'note', 'title', 'delivery']

named_by_items = collections.defaultdict(lambda: collections.defaultdict(list))   # target -> namer -> fields
for i in now:
    for f in item_fields:
        if f in i and i[f]:
            for x in ids_in(i[f]):
                if x != i['id']:
                    named_by_items[x][i['id']].append(f)
named_by_tasks = collections.defaultdict(lambda: collections.defaultdict(list))
for t in tasks:
    for f in task_fields:
        if f in t and t[f]:
            for x in ids_in(t[f]):
                if x != t['id']:
                    named_by_tasks[x][t['id']].append(f)
doc_lines = {}
for p in DOCS:
    fp = os.path.join(ROOT, p)
    doc_lines[p] = open(fp, encoding='utf-8').read().split('\n') if os.path.exists(fp) else []

def state(x):
    if x in I: return I[x]['status']
    if x in T: return 'task ' + T[x]['status']
    return None

flags = []
pairs = []
done_tasks = []
print('base: %s. items new or changed since then: %d (new %d).' % (BASE, len(subjects), len(new)))
print()
for k in subjects:
    i = I[k]
    dep = ids_in(i.get('dependencies') or [])
    other = collections.OrderedDict()
    for f in item_fields:
        if f == 'dependencies' or not i.get(f): continue
        for x in ids_in(i[f]):
            if x != k and x not in dep:
                other.setdefault(x, []).append(f)
    print('%s  %s, %s, target %s, task %s%s' % (k, i['status'], i['approval_required'], i['target_phase'],
                                                i.get('related_task'), '  [new]' if k in new else ''))
    print('  dependencies name: ' + (', '.join('%s(%s)' % (x, state(x) or 'not a registry item or active task') for x in dep) or '-'))
    print('  other fields name: ' + (', '.join('%s[%s]' % (x, ','.join(fs)) for x, fs in other.items()) or '-'))
    nb = named_by_items.get(k, {})
    print('  named by items:    ' + (', '.join('%s[%s]' % (x, ','.join(fs)) for x, fs in sorted(nb.items())) or '-'))
    nt = named_by_tasks.get(k, {})
    print('  named by tasks:    ' + (', '.join('%s[%s]' % (x, ','.join(fs)) for x, fs in sorted(nt.items())) or '-'))
    pat = re.compile(re.escape(k) + r'(?![0-9])')
    dl = ['%s:%d' % (os.path.basename(p), sum(1 for l in ls if pat.search(l))) for p, ls in doc_lines.items()]
    print('  named in documents (lines): ' + ', '.join(d for d in dl if not d.endswith(':0')) if any(not d.endswith(':0') for d in dl) else '  named in documents (lines): -')
    print()
    # automatic comparisons
    for x in dep:
        st = state(x)
        if st is None:
            if not re.match(r'P[2-7]-\d{3}', x):          # P2..P7 ids are task catalog lines, not active tasks
                flags.append('F1 %s: dependency names %s, which is neither a registry item nor an active task' % (k, x))
        elif x in I and st not in OPEN:
            flags.append('F2 %s: dependency names %s, which is closed (%s)' % (k, x, st))
        elif x in T and T[x]['status'] in TASK_CLOSED:
            done_tasks.append((k, x))
        if x in I:
            back = [f for f in item_fields if I[x].get(f) and k in ids_in(I[x][f])]
            pairs.append((k, x, back))
    for b in (i.get('authorization_reading') or {}).get('bound') or []:
        to = ids_in(b.get('to', ''))
        for x in to:
            if x not in dep:
                flags.append('F3 %s: bound names %s, which no dependency of the item names' % (k, x))
    rt = i.get('related_task')
    if rt:
        if rt not in T:
            flags.append('F4 %s: related_task %s is not in the task list' % (k, rt))
        elif k not in (T[rt].get('backlog_ids') or []):
            flags.append('F4 %s: related_task %s does not list it in backlog_ids' % (k, rt))
    for t in tasks:
        if k in (t.get('backlog_ids') or []) and rt != t['id']:
            flags.append('F4 %s: task %s lists it in backlog_ids but related_task is %s' % (k, t['id'], rt))
    if i['status'] not in OPEN:
        for x, fs in sorted(nb.items()):
            if 'dependencies' in fs and I[x]['status'] in OPEN:
                flags.append('F6 %s is closed (%s) and the open item %s still names it in dependencies' % (k, i['status'], x))
for t in tasks:
    for x in ids_in(t.get('blocked_on') or []):
        if x.startswith('BL-') and (x not in I or I[x]['status'] not in OPEN):
            flags.append('F5 task %s: blocked_on names %s, which is %s' % (t['id'], x, state(x) or 'missing'))

print('P  pairs "A waits on B" among the items above (A\'s dependencies name the item B): does B\'s own text name A?')
for a, b, back in pairs:
    print('   %s -> %s: %s' % (a, b, ('yes [%s]' % ','.join(back)) if back else 'no'))
print()
print('D  dependencies that name a DONE task (the text names whose artifact it is; nothing waits on a finished task):')
by = collections.OrderedDict()
for k, x in done_tasks:
    by.setdefault(k, []).append(x)
for k, xs in by.items():
    print('   %s: %s' % (k, ', '.join(xs)))
print()
print('tasks whose blocked_on names a registry item:')
for t in tasks:
    xs = [x for x in ids_in(t.get('blocked_on') or []) if x.startswith('BL-')]
    if xs:
        print('   %s (%s): %s' % (t['id'], t['status'], ', '.join('%s(%s)' % (x, state(x)) for x in xs)))
print()
print('flags: %d' % len(flags))
for f in flags:
    print('  ' + f)
