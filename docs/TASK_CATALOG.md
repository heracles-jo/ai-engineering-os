# 전체 예정 작업 카탈로그

상태는 모두 NOT_STARTED. 각 작업 세부 acceptance는 해당 Phase gate 및 정책 추적표를 사용하고 시작 시 세분화한다.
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
## P4
- P4-001: source inventory and metadata/consent
- P4-002: semantic/episodic/procedural memory and provenance
- P4-003: commercial embeddings + Qdrant adapter
- P4-004: Neo4j + ontology/wiki projection
- P4-005: retrieval and deletion/stale source tests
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
