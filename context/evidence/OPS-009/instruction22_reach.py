# -*- coding: utf-8 -*-
"""Instruction 22 section 2: every field it asks of a backlog is reached from the task through the registry item."""
import json
tasks = {t['id']: t for t in json.load(open('context/ACTIVE_TASKS.yaml', encoding='utf-8'))['tasks']}
items = {i['id']: i for i in json.load(open('context/BACKLOG.yaml', encoding='utf-8'))['items']}
WANT = [('Backlog ID', 'id'), ('발생 Task 및 PR', 'source_task'), ('발생 Task 및 PR', 'source_pr'), ('발생 원인', 'description'), ('영향 범위', 'risk'),
        ('우선순위', 'priority'), ('관련 요구사항', 'related_requirements'), ('개발 예정 Phase', 'target_phase'), ('개발 시작 조건', 'activation_condition'),
        ('완료 목표', 'target_milestone'), ('Acceptance Criteria', 'acceptance_criteria'), ('의존성', 'dependencies'),
        ('사용자 승인 필요 여부', 'approval_required'), ('현재 상태', 'status'), ('관련 Commit 및 PR', 'related_commit'), ('관련 Commit 및 PR', 'related_pr')]
for tid in ('P1-003F', 'P1-003G', 'P1-003H'):
    t = tasks[tid]
    (bid,) = t['backlog_ids']
    i = items[bid]
    assert i['related_task'] == tid
    missing = [f for _, f in WANT if i.get(f) in (None, '', [])]
    print(tid, t['status'], '->', bid, i['status'], i['priority'], i['target_phase'], '|', i['target_milestone'], '| approval', i['approval_required'],
          '| requirements', ','.join(i['related_requirements']), '| missing:', missing or 'none',
          '| task backlog object keys:', ','.join(t['backlog']))
