# 공식 문서 검증 기록 — 2026-12-19 KST

외부 검색/직접 열람으로 공식 문서의 핵심 동작 및 제한을 확인했다. 공급자 제품명·버전·권한은 변경 가능. 아래는 설계 근거이며 실제 계정/CLI 설치/약관 법률 적합성 검증 완료를 뜻하지 않는다. 일부 페이지 검색 결과 요약으로 검토했으며 exact version·환경별 conformance는 P0/P2에서 재검증한다.

| ID | 공식 문서 | 적용 내용 (요약) | 설계 |
|---|---|---|---|
| S01 | [Codex authentication](https://learn.chatgpt.com/docs/auth) | 공식 local CLI의 ChatGPT 로그인/API key 선택, workspace/data policy 상이 | [명세](specifications/RUNTIME.md) |
| S02 | [Codex App Server](https://learn.chatgpt.com/docs/app-server) | Rich client용 공식 app-server 승인/stream, CI는 SDK 권장; endpoint 버전별 확인 | [명세](specifications/RUNTIME.md) |
| S03 | [Codex non-interactive](https://learn.chatgpt.com/docs/non-interactive-mode) | exec script/CI 경로; 인증·sandbox 권한 제한 유지 | [명세](specifications/RUNTIME.md) |
| S04 | [Codex AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md) | 프로젝트 계층별 instruction 적용, canonical AGENTS 유지 | [명세](specifications/SDLC.md) |
| S05 | [Claude Code Legal and compliance](https://code.claude.com/docs/en/legal-and-compliance) | 공식 CLI 자체 사용자 로그인 가능; 제품이 구독 자격증명 수집/중계 금지, 제품 automation API key/공식 cloud 권장 | [명세](specifications/RUNTIME.md) |
| S06 | [Claude Code How it works](https://code.claude.com/docs/en/how-claude-code-works) | 로컬 세션/파일 checkpoint 범위; 외부 DB/API 효과는 되돌리지 못함 | [명세](specifications/CONTINUITY.md) |
| S07 | [Claude Code settings](https://code.claude.com/docs/en/settings) | JSON 설정 및 precedence; 로컬 설정 지원 스키마 확인; 자동 overwrite 금지 | [명세](specifications/SYNC.md) |
| S08 | [Claude Code hooks](https://code.claude.com/docs/en/hooks) | 비대화형 permission 이벤트는 자동 성공 보장 없음; -p 기본 off | [명세](specifications/RUNTIME.md) |
| S09 | [Gemini CLI auth](https://geminicli.com/docs/get-started/authentication/) | Google 로그인/API key 및 cloud 옵션 지원; key 보호 | [명세](specifications/RUNTIME.md) |
| S10 | [Gemini CLI terms](https://geminicli.com/docs/resources/tos-privacy/) | CLI OAuth로 내부 Code Assist 서비스 직접 호출하는 외부 도구 금지 | [명세](specifications/RUNTIME.md) |
| S11 | [Gemini headless](https://geminicli.com/docs/cli/tutorials/automation/) | 공식 CLI의 headless 경로 존재하나 계정별 이용 정책 준수 | [명세](specifications/RUNTIME.md) |
| S12 | [Gemini context](https://geminicli.com/docs/cli/gemini-md/) | GEMINI.md 계층형 컨텍스트; 공통 규칙 참조 및 버전별 로딩 검증 | [명세](specifications/SDLC.md) |
| S13 | [Temporal Go versioning](https://docs.temporal.io/develop/go/workflows/versioning) | 결정적 Workflow; 외부 호출 Activity; versioning 없이 breaking change 금지 | [명세](specifications/ORCHESTRATION.md) |
| S14 | [NATS JetStream](https://docs.nats.io/concepts/jetstream) | at-least-once; outbox/inbox dedup 및 명시적 ack | [명세](specifications/ORCHESTRATION.md) |
| S15 | [MCP authorization](https://modelcontextprotocol.io/specification/latest/basic/authorization) | HTTP authorization 및 stdio credential 처리 다름; credential pass-through 금지 설계 | [명세](specifications/RUNTIME.md) |
| S16 | [PostgreSQL RLS](https://www.postgresql.org/docs/current/ddl-rowsecurity.html) | default deny, table owner 예외; tenant DB role 분리 | [명세](specifications/TENANT.md) |
| S17 | [Qdrant snapshots](https://qdrant.tech/documentation/snapshots/) | collection snapshot/restore; 버전 및 deployment 호환 확인 | [명세](specifications/CONTINUITY.md) |
| S18 | [Neo4j backup restore](https://neo4j.com/docs/operations-manual/current/backup-restore/) | Community offline backup, online backup Enterprise 기능 구분 | [명세](specifications/CONTINUITY.md) |
| S19 | [Git worktree](https://git-scm.com/docs/git-worktree) | 독립 workspace/branch 관리. 보안 격리 자체는 제공하지 않음 | [명세](specifications/SDLC.md) |
| S20 | [Go releases](https://go.dev/doc/devel/release) | 지원되는 major series 및 patch 고정 원칙; 검색에서 1.27 계열 확인, P0 exact patch 재확인 | [명세](specifications/DEPLOY.md) |
| S21 | [Next.js installation](https://nextjs.org/docs/app/getting-started/installation) | 문서상 Node 최소 20.9, P0 유지보수 중 LTS 및 버전 고정 | [명세](specifications/DEPLOY.md) |
| S22 | [OPA decision logs](https://www.openpolicyagent.org/docs/management-decision-logs) | 정책 로그 sensitive masking | [명세](specifications/SECURITY.md) |
| S23 | [OpenTelemetry sensitive data](https://opentelemetry.io/docs/security/handling-sensitive-data/) | telemetry data minimization/redaction | [명세](specifications/OBSERVABILITY.md) |
| S24 | [OpenAI API identities](https://developers.openai.com/api/docs/guides/api-keys) | deployed workload service account/project credential 선택 | [명세](specifications/RUNTIME.md) |

| S25 | [Codex model/list](https://learn.chatgpt.com/docs/app-server) | 모델별 지원 effort 및 default를 응답에서 읽고 계정/버전에 따라 동적으로 선택 | [명세](specifications/RUNTIME.md) |
| S26 | [Claude model configuration](https://code.claude.com/docs/en/model-config) | 모델 alias 및 full ID, effort 및 fallback 설정; alias는 버전/공급자에 따라 변경 | [명세](specifications/RUNTIME.md) |
| S27 | [Gemini model selection](https://geminicli.com/docs/cli/model/) | 모델 선택은 sub-agent 모델까지 강제하지 않음, 실제 사용 모델 별도 관측 | [명세](specifications/RUNTIME.md) |
| S28 | [Redis licenses](https://redis.io/legal/licenses/) | Redis 8 이후 AGPL/RSAL/SSPL 선택 조건 및 기업 배포 검토 | [명세](specifications/DEPLOY.md) |
| S29 | [Docker Compose profiles](https://docs.docker.com/reference/compose-file/profiles/) | 선택 서비스 활성화, dependency와 profile 일치 검증 | [명세](specifications/DEPLOY.md) |
| S30 | [Kubernetes Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/) | rolling update/readiness/progress gate, DB 호환성 별도 검증 | [명세](specifications/DEPLOY.md) |

## 미확정/필수 검증
- 각 계정 plan별 구독 대화형 CLI 및 제품 배포/무인 호출 허용 범위. 문서에 없는 자동화는 disabled; 필요한 경우 제공자에 확인. 구독 토큰을 제품 login이나 API credentials로 대체하지 않는다.
- 모델/effort list, app-server schema, auth CLI status, cancellation/resume behavior, 실제 사용량 visibility. 증거는 redacted version/test log와 official URL로 저장. 모델 ID와 exact patch는 고정하지 않았다.
- P0 dependency matrix: OS/arch Go, Node, Next, PostgreSQL, Temporal, NATS, OPA, Neo4j edition, Qdrant, object implementation, Redis, ClickHouse 및 UI libs. 공식 release/support/license 문서와 SBOM 검증 후 ADR lock. 현재 전부의 최신 버전/라이선스를 검증했다는 의미가 아니다.
- CLI 연계는 사용자 소유 계정으로 실제 실행 테스트 필요, 계정 확인 없이 자동 실행 금지. 운영 환경 비용/성능/RPO/RTO 벤치마크 미실시.
