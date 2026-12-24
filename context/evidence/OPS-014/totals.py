# -*- coding: utf-8 -*-
"""Totals of the backlog registry before and after a change. Run from the repository root:
python3 context/evidence/OPS-014/totals.py [<base ref, default origin/main>]
Reads context/BACKLOG.yaml of the base ref (git show) and of the working tree. Writes nothing."""
import collections, json, subprocess, sys
BASE = sys.argv[1] if len(sys.argv) > 1 else 'origin/main'
CLOSED = ('VERIFIED_DONE', 'DUPLICATE', 'SUPERSEDED', 'ACCEPTED_LIMITATION', 'REJECTED')
def counts(reg):
    it = reg['items']; op = [i for i in it if i['status'] not in CLOSED]
    c = collections.OrderedDict()
    c['items'] = len(it); c['open'] = len(op); c['closed'] = len(it) - len(op)
    for s in ('NEEDS_APPROVAL', 'SCHEDULED', 'BLOCKED', 'READY', 'PARTIALLY_IMPLEMENTED') + CLOSED:
        c['status ' + s] = sum(1 for i in it if i['status'] == s)
    for a in ('decision', 'merge', 'no'):
        c['open approval_required ' + a] = sum(1 for i in op if i['approval_required'] == a)
    for p in ('Critical', 'High', 'Medium', 'Low', 'Enhancement'):
        c['open priority ' + p] = sum(1 for i in op if i['priority'] == p)
    for t in ('P1', 'P2', 'P3', 'P4', 'P5', 'P6', 'P7', '관련 모듈 변경 시'):
        c['open target ' + t] = sum(1 for i in op if i['target_phase'] == t)
    c['open with related_task'] = sum(1 for i in op if i.get('related_task'))
    c['member lines'] = sum(len(i.get('members') or []) for i in it)
    return c, dict((i['id'], i) for i in it)
old = json.loads(subprocess.run(['git', 'show', BASE + ':context/BACKLOG.yaml'], capture_output=True, check=True).stdout.decode('utf-8'))
new = json.load(open('context/BACKLOG.yaml', encoding='utf-8'))
a, A = counts(old); b, B = counts(new)
print('base: %s (%s)' % (BASE, subprocess.run(['git', 'rev-parse', '--short', BASE], capture_output=True, check=True).stdout.decode().strip()))
print('%-42s %7s %7s %7s' % ('', 'before', 'after', 'change'))
for k in a: print('%-42s %7d %7d %+7d' % (k, a[k], b[k], b[k] - a[k]))
print()
added = [k for k in B if k not in A]
print('new items: %d' % len(added))
for k in added:
    i = B[k]; print('  %s  %-8s %-21s %-11s %-4s %s' % (k, i['approval_required'], i['status'], i['priority'], (i['target_phase'] or '-')[:4], i['title'][:70].rstrip()))
print()
print('removed items: %d' % len([k for k in A if k not in B]))
FIELDS = ('status', 'approval_required', 'approval_status', 'priority', 'target_phase', 'target_milestone', 'related_task')
ch = []
for k in A:
    if k in B:
        d = [(f, A[k].get(f), B[k].get(f)) for f in FIELDS if A[k].get(f) != B[k].get(f)]
        if d: ch.append((k, d))
print('items whose status, approval class, priority, target or task link changed: %d' % len(ch))
for k, d in ch:
    print('  %s  %s' % (k, '; '.join('%s: %s -> %s' % x for x in d)))
other = [k for k in A if k in B and A[k] != B[k] and k not in dict(ch)]
print('items changed in other fields only (notes, acceptance text, members, dependencies, readings): %d' % len(other))
print('  ' + ', '.join(other))
