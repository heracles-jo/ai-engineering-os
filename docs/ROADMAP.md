# 단계별 개발 로드맵

전업에 가까운 개인 개발 1인 + AI 가정 초기 추정. 전체 32–49주 이상은 계획용 범위이며 실측 아님. P1 최초 실사용 5–7주; P3 12–17주. P0 후 실제 throughput으로 갱신.

## P0 Architecture & Foundation (2–3주)
- 구현: 문서/정책/도메인 계약, 버전 및 라이선스 확인, Go/웹 초기 골격, CI, tenant/security schema
- Gate: 공식 docs recheck; ADR exact dependency matrix; Go fmt/vet/test + web build; policy trace validator; RLS integration; bootstrap threat model
- 다음: P1
- 제한: design; baseline; no live AI

## P1 Core & Synchronization (3–4주)
- 구현: worker enrollment/mTLS/heartbeat, Git manifest sync, revision/conflict/rollback, dashboards, base audit/backup
- Gate: 두 PC virtual/real worker smoke; conflicting revisions, secret exclusions, offline, revoke, backup restore; latency/memory 측정
- 다음: P2
- 제한: no unattended provider

## P2 Multi-AI Runtime (3–4주)
- 구현: provider registry, 공식 CLI/SDK adapters, profile/capability probes, terminal consent, plugin/MCP quarantine
- Gate: mock adapter full conformance; 실제 계정별 approved auth/session/cancel smoke; unsupported blocked; cost switch approval
- 다음: P3
- 제한: only verified surfaces

## P3 Adaptive Orchestration (4–6주)
- 구현: Temporal/NATS, DAG, model/effort/worker routing, budget ledger, git worktree, evaluation, checkpoint
- Gate: deterministic replay, idempotency/unknown external effect, budget concurrency, independent QA, worker failover; external CI ready
- 다음: P4
- 제한: self-dev isolated PR only after gate

## P4 Memory & Knowledge (4–6주)
- 구현: source ingest/diff/learning, provenance, PG+lexical, authorized commercial embeddings/Qdrant, Neo4j projection/wiki
- Gate: citation accuracy, correction/delete, scope isolation, stale projection recovery, contradictory source tests
- 다음: P5
- 제한: no local LLM

## P5 Autonomous SDLC & Self-Development (4–6주)
- 구현: PR/MR and branch protection, artifact sync, CI deploy, platform self-project, independent security gate
- Gate: integration tests on test repo/CI, risk approvals, canary and rollback drill, signed build
- 다음: P6
- 제한: no self approval

## P6 Collective Evolution & Proactive (4–8주)
- 구현: candidate version eval, goal scheduler, cost optimization, anomaly detection, memory learning
- Gate: holdout baseline vs candidate, hard gate, rollback, idle no LLM, budget caps & stop switch
- 다음: P7
- 제한: proactive off by default

## P7 Enterprise Platform (8–12주+)
- 구현: SSO/org/physical isolation, Helm HA, tenant billing/DR, observability scale
- Gate: multi-tenant cross access tests, load/HA and RPO/RTO measured, edition/license review and upgrade compatibility
- 다음: release
- 제한: enterprise deployment requires operator acceptance
