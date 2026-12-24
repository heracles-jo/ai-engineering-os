# 전체 예정 작업 카탈로그

상태는 모두 NOT_STARTED. 각 작업 세부 acceptance는 해당 Phase gate 및 정책 추적표를 사용하고 시작 시 세분화한다.

이 목록은 Phase마다 예정한 기능 task다. 앞 Phase가 끝내지 않고 남긴 일(backlog)은 [`context/BACKLOG.yaml`](../context/BACKLOG.yaml)에 있고 규칙은 [ADR-036](adr/ADR-036.md)이다: Phase에 들어가 task를 세분화할 때 목표 Phase가 그 Phase인 backlog 항목 가운데 승인되었거나 결정이 필요 없는 것(`approval_required`가 `no`나 `merge`)을 `context/ACTIVE_TASKS.yaml`의 task 목록에 함께 넣는다. 소유자의 결정이 필요한 항목(`NEEDS_APPROVAL`)은 답을 받기 전에는 넣지 않고 모아서 묻는다.
## P0
- P0-001: dependency lock / official auth policy evidence
- P0-002: Go module, Web scaffold, CI checks
- P0-003: tenant tables/authz and RLS tests
- P0-004: versioned API/events/worker contracts, threat model
## P1
- P1-001: worker enrollment, mTLS and heartbeat
- P1-002: Git version repository + manifest CAS
- P1-003: worker atomic config apply, conflict and rollback
- P1-004: dashboard, audit, backup/restore drill

P1 진입 시 세분화([P1 계획](P1_PLAN.md)): P1-001은 A(enrollment·인증서)·B(mTLS stream·heartbeat)·C(WSS fallback), P1-004는 A(dashboard)·B(감사·trace)·C(백업·복구)로 나눴다. 추가한 task: P1-000(의존성·공식 문서 검증), P1-005(로컬 bootstrap 인증과 인증된 API 뼈대, P0 이월), P1-006(Compose 배포와 공급망 점검).
## P2
- P2-001: adapter contract and fake fixture
- P2-002: Claude Code native interactive capability
- P2-003: Codex official App Server/CLI integration
- P2-004: Antigravity CLI integration and authentication policy (ADR-005로 Gemini CLI 대체)
- P2-005: approved automation API path, plugin quarantine and PTY
## P3
- P3-001: Temporal workflow and outbox/inbox
- P3-002: DAG validation + routing decision + budget transaction
- P3-003: leases, worktree and checkpoint handoff
- P3-004: independent evaluation and quality gate
- P3-005: failure injection, self-dev permission gate
- P3-006: Multi-AI collaboration verification (ADR-020; 서로 다른 실제 provider의 협업·인계·cross-model review·병렬 worktree, TG-01–TG-06)
- P3-007: self-development transition readiness (ADR-020; 외부 CI, 실패 복구와 rollback, 정책 준수 확인, 대체 provider 표의 초안, 등록 설정의 초안, 빠진 역할 prompt, P1-006의 SBOM·scan 산출물 확인, 전환 보고서, TG-07–TG-10)
## P4
- P4-000: activate AI Engineering OS self-development (ADR-020; P3 gate·전환 gate를 포함한 [ADR-038](adr/ADR-038.md) 결정 5의 조건이 모두 채워진 뒤. 2026-12-24 전에는 "P3 gate·전환 gate·사용자 승인 뒤"였다. 이 저장소를 관리 대상 project로 등록하고 Multi-AI 개발 절차를 켠다)
- P4-001: source inventory and metadata/consent
- P4-002: semantic/episodic/procedural memory and provenance
- P4-003: commercial embeddings + Qdrant adapter
- P4-004: Neo4j + ontology/wiki projection
- P4-005: retrieval and deletion/stale source tests

ADR-020으로 더한 task: P3-006, P3-007, P4-000([전환 gate](DEVELOPMENT_TRANSITION.md)). P4-000 뒤의 task는 [자체 개발 runbook](SELF_DEVELOPMENT_RUNBOOK.md)으로 개발한다. P5-004의 "self development repo"에서 등록은 P4-000이 하고 canary·rollback은 P5-004에 남는다.
## P5
- P5-001: requirements-to-test linkage and project workflow
- P5-002: GitHub/GitLab PR and protection policy
- P5-003: external CI and release signature
- P5-004: self development repo and canary/rollback
## P6
- P6-001: evaluation holdout and candidate versions
- P6-002: adaptive route/Skill promotion and rollback
- P6-003: proactive schedule/event triggers, budgets and dedupe
- P6-004: observability incident diagnosis and recovery gate
## P7
- P7-001: SSO/users/teams and organization quotas
- P7-002: tenant-isolated data migration/export
- P7-003: Helm/HA/storage and DR fault testing
- P7-004: enterprise security/license/operational acceptance
