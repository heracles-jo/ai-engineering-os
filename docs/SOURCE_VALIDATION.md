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

## P0-001 재검증 — 2026-12-19 04:31–04:38 UTC

결과 표기: `확인` = 이 세션에서 원문 또는 공식 레지스트리를 직접 대조, `보고` = 조사 에이전트가 페이지를 읽고 인용을 보고(원문 미대조), `미재검증` = 이번에 다루지 않음. 근거는 [증거](../context/evidence/P0-001/README.md), 결정은 [ADR-004](adr/ADR-004.md), CLI 세부는 [CLI capability matrix](CLI_CAPABILITY_MATRIX.md).

| ID | 결과 | 재검증 내용 |
|---|---|---|
| S01 | 확인 | URL 유효. `developers.openai.com/codex/*`는 `learn.chatgpt.com/docs/*`로 영구 redirect. ChatGPT 로그인/API key 2종, credential은 `~/.codex/auth.json`(평문) 또는 OS credential store |
| S02 | 확인 | **추가**: "App-server authentication has never been permitted for commercial or hosted services." websocket transport는 experimental and unsupported. 자동화는 SDK 안내 |
| S03 | 확인 | `codex exec` 기본 read-only sandbox. **`--full-auto`는 더 이상 지원되지 않음** |
| S04 | 보고 | AGENTS.md 계층·override·크기 제한 |
| S05 | 확인 | 제3자의 Claude.ai 로그인 제공, 구독 credential 경유 중계, credential 수집·저장·중개 금지. 제품은 API key 또는 지원 cloud provider |
| S06 | 확인 | 원격 시스템 효과는 checkpoint 불가 |
| S07 | 확인 | 우선순위: Managed > CLI `--settings` > project local > shared project > user |
| S08 | 확인 | headless 문서 기준: `-p`에서 승인 필요 호출은 hook 등이 승인하지 않으면 거부. hooks 문서 본문은 미대조 |
| S09 | 보고 | 인증 방식. **추가(확인)**: 2026-06-18부로 무료·Google AI Pro/Ultra 계정은 Antigravity CLI로 이전, Gemini CLI는 Code Assist Standard/Enterprise와 기존 유료 API/Vertex key 대상 |
| S10 | 확인 | 제3자 도구가 CLI OAuth로 내부 서비스에 직접 접근하면 약관 위반, 계정 정지 사유 |
| S11 | 보고 | headless `-p`, `--output-format json\|stream-json` |
| S12 | 보고 | GEMINI.md 계층, `context.fileName` |
| S13 | 미재검증 | P3 진입 시 |
| S14 | 보고 | at-least-once. exactly-once 조건은 해당 페이지에 없음 |
| S15 | 미재검증 | P2 진입 시 |
| S16 | 보고 | `current`는 PostgreSQL 19 문서. 정책 없는 RLS table은 default-deny. `FORCE ROW LEVEL SECURITY`는 table 소유자에만 적용되고 superuser·`BYPASSRLS` role은 항상 우회 → P0-003 role 설계 입력 |
| S17 | 보고 | snapshot 복원은 같은 minor 또는 다음 minor만 |
| S18 | 보고 | online backup은 Enterprise 전용, Community는 GPL-3.0 |
| S19 | 미재검증 | |
| S20 | 확인 | go1.27.5 (2026-12-08), 이전 major 최신 go1.26.12 |
| S21 | 확인 | next 16.5.3 engines `node >=20.9.0`. 16.x Active LTS, 15.x Maintenance LTS(지원 정책은 보고) |
| S22 | 보고 | decision log masking 기본 경로 `data.system.log.mask` |
| S23 | 미재검증 | P1 진입 시 |
| S24 | 보고 | 배포 workload는 project service account key |
| S25 | 확인 | `model/list`가 `supportedReasoningEfforts`, `defaultReasoningEffort` 반환 |
| S26 | 확인 | effort 값과 모델별 차이, alias가 provider·시점에 따라 달라짐 |
| S27 | 보고 | 선택 모델이 sub-agent 모델을 바꾸지 않음. effort 제어는 문서에 없음 |
| S28 | 확인 | Redis 8+는 RSALv2/SSPLv1/AGPLv3 택1, 7.2 이하는 BSD-3-Clause (저장소 LICENSE.txt) |
| S29, S30 | 미재검증 | P1, P7 진입 시 |

신규 확인 사항:
- MinIO 저장소가 2026-04-25 archived되어 object store 후보에서 제외(ADR-004 표 C).
- 위 "미확정" 3번째 항목의 P0 dependency matrix는 ADR-004로 제안되었고 사용자 승인 대기 중이다. SBOM 검증은 P0-002로 남는다.
- 계정 plan별 무인 호출 허용 범위, 실제 CLI smoke는 여전히 미확정이다.

## P1-000 재검증 — 2026-12-19 06:31–06:34 UTC

표기는 위 P0-001 절과 같다. 근거는 [증거](../context/evidence/P1-000/README.md), 결정은 [ADR-009](adr/ADR-009.md).

| ID | 결과 | 재검증 내용 |
|---|---|---|
| S20 | 확인 | go1.27.5가 여전히 최신 stable, 이전 major는 go1.26.12 |
| S21 | 확인 | next 16.5.3이 여전히 최신, engines `node >=20.9.0` |
| S23 | 확인 | OpenTelemetry는 무엇이 민감한지 스스로 판단하지 못하고, 계측 라이브러리가 내보내는 데이터의 검토도 구현자 책임이다. data minimization 원칙. Collector processor `attribute`, `filter`, `redaction`, `transform`으로 사후 처리 가능 |
| S29 | 확인 | profile 없는 service는 항상 활성. 비활성 profile의 service를 `depends_on` 등으로 참조하면 오류, `required: false`면 무시. network·volume·config·secret은 항상 활성. 명령에서 직접 지정한 service는 자기 profile을 켠다 |
| S13, S15, S19, S30 | 미재검증 | P1에서 쓰지 않는다. 각각 P3, P2, 필요 시, P7 |

P1에서 새로 참조한 출처:

| 출처 | 결과 | 내용 |
|---|---|---|
| [gRPC authentication](https://grpc.io/docs/guides/auth/) | 확인 (일부) | SSL/TLS에서 client 인증서로 상호 인증 가능. Go 세부는 grpc-go 예제에 있고 대조하지 않았다 |
| [go-keyring README](https://github.com/zalando/go-keyring) | 확인 | macOS는 `/usr/bin/security`, Linux·BSD는 D-Bus Secret Service, Windows는 Credential Manager에 의존 |
| [go-git COMPATIBILITY](https://github.com/go-git/go-git/blob/main/COMPATIBILITY.md) | 확인 | `merge`는 fast-forward만 지원 |
| [Go `net/http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection) | 확인 (로컬 `go doc`) | `Sec-Fetch-Site` 또는 `Origin`으로 cross-origin의 non-safe 요청을 거부. 두 header가 모두 없는 요청은 허용 |
| [oasdiff](https://github.com/oasdiff/oasdiff/blob/main/docs/README.md) | 확인 (문서만) | OpenAPI 3.1·3.2 지원 항목이 있다. 실행해 보지 않았다 |
