# -*- coding: utf-8 -*-
"""Instruction 22 section 2: is every field it asks of a backlog present on every registry item, and does a
task reach those fields through the item it names? Run from the repository root:
    python3 context/evidence/OPS-009/instruction22_reach.py
It reads the two files and docs/TRACEABILITY.csv. It checks presence and reach, not whether a value is right."""
import csv, json, sys
from collections import Counter
tasks = {t['id']: t for t in json.load(open('context/ACTIVE_TASKS.yaml', encoding='utf-8'))['tasks']}
reg = json.load(open('context/BACKLOG.yaml', encoding='utf-8'))
items = {i['id']: i for i in reg['items']}
known = set()
for row in csv.DictReader(open('docs/TRACEABILITY.csv', encoding='utf-8-sig')):
    known.update((row['Policy'], row['Requirement'], row['Acceptance test ID']))
OPEN = ('PARTIALLY_IMPLEMENTED', 'READY', 'SCHEDULED', 'BLOCKED', 'NEEDS_APPROVAL')
empty = lambda v: v in (None, '', [])
# instruction 22 section 2 -> registry field. ALWAYS: on every item. OPEN_ONLY: on every open item
# (a closed item has no priority, target or start condition: its closure is in verification_evidence).
ALWAYS = [('Backlog ID', 'id'), ('발생 원인', 'description'), ('영향 범위', 'risk'), ('사용자 승인 필요 여부', 'approval_required'), ('현재 상태', 'status')]
OPEN_ONLY = [('우선순위', 'priority'), ('개발 예정 Phase', 'target_phase'), ('개발 시작 조건', 'activation_condition'), ('완료 목표', 'target_milestone'),
             ('Acceptance Criteria', 'acceptance_criteria')]
bad = []
with_ids = without_ids = 0
for bid, i in items.items():
    for label, f in ALWAYS:
        if empty(i.get(f)):
            bad.append((bid, label, f))
    if i['status'] in OPEN:
        for label, f in OPEN_ONLY:
            if empty(i.get(f)):
                bad.append((bid, label, f))
    else:
        if empty(i.get('verification_evidence')):
            bad.append((bid, '닫은 근거', 'verification_evidence'))
    # 발생 Task 및 PR: at least one origin
    if empty(i.get('source_task')) and empty(i.get('source_pr')) and empty(i.get('source_adr')):
        bad.append((bid, '발생 Task 및 PR', 'source_task/source_pr/source_adr'))
    # 관련 요구사항: ids that exist in the traceability table, or an empty list with a reason
    if 'related_requirements' not in i:
        bad.append((bid, '관련 요구사항', 'related_requirements (absent)'))
    elif i['related_requirements']:
        with_ids += 1
        for r in i['related_requirements']:
            if r not in known:
                bad.append((bid, '관련 요구사항', 'unknown id ' + r))
    else:
        without_ids += 1
        if empty(i.get('related_requirements_reason')):
            bad.append((bid, '관련 요구사항', 'empty list without related_requirements_reason'))
    # 의존성, 관련 Commit 및 PR: the fields exist (they may be empty: nothing depends, nothing developed yet)
    for f in ('dependencies', 'related_commit', 'related_pr'):
        if f not in i:
            bad.append((bid, f, 'field absent'))
    # reach: an item that names a task is named back by it
    t = i.get('related_task')
    if t and i['status'] != 'DUPLICATE':
        if t not in tasks:
            bad.append((bid, 'related_task', 'no such task ' + t))
        elif bid not in tasks[t].get('backlog_ids', []):
            bad.append((bid, 'related_task', t + ' does not name it in backlog_ids'))
for tid, t in tasks.items():
    for bid in t.get('backlog_ids', []):
        if bid not in items:
            bad.append((tid, 'backlog_ids', 'no such item ' + bid))
        elif items[bid].get('related_task') != tid:
            bad.append((tid, 'backlog_ids', bid + ' names ' + str(items[bid].get('related_task'))))
n_open = sum(1 for i in items.values() if i['status'] in OPEN)
print('items', len(items), '| open', n_open, '| closed', len(items) - n_open)
print('related_requirements: with ids', with_ids, '| empty with a reason', without_ids)
print('ids per item:', dict(sorted(Counter(len(i['related_requirements']) for i in items.values()).items())))
print('tasks that name items:', sum(1 for t in tasks.values() if t.get('backlog_ids')), '| items that name a task:',
      sum(1 for i in items.values() if i.get('related_task')))
for tid in ('P1-003F', 'P1-003G', 'P1-003H', 'P1-003J'):
    t = tasks[tid]
    for bid in t['backlog_ids']:
        i = items[bid]
        print(tid, t['status'], '->', bid, i['status'], i['priority'], i['target_phase'], '|', i['target_milestone'], '| approval', i['approval_required'],
              '| requirements', ','.join(i['related_requirements']))
print('missing or unreachable:', len(bad))
for b in bad:
    print('  ', *b)
sys.exit(1 if bad else 0)
