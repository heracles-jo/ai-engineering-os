# 아키텍처
## 논리 구조
~~~mermaid
flowchart TB
 U[Web / Operator] --> G[REST/SSE/WS Gateway]
 G --> C[Go modular Control Plane]
 C --> P[Policy / Routing / Registry]
 C --> T[Temporal workflow]
 C --> D[(PostgreSQL + Outbox)]
 D --> E[NATS JetStream]
 T --> W[Execution dispatcher]
 W <-->|outbound mTLS stream| N[Native Worker]
 N --> A[Approved commercial AI runtime]
 N --> X[Git worktree / sandbox]
 C --> K[Knowledge / Memory / Evaluation]
 K --> O[(Object / Git / Qdrant / Neo4j)]
 E --> L[Observability / Audit]
~~~
Control Plane은 scheduling/정책/메타데이터를 소유하고 Worker가 사용자 UID로 실행한다. 외부 CLI 내부 루프를 복제하지 않는다. 모든 실행은 tenant·project·actor·attempt identity가 있어야 한다. UI는 명령 권한을 직접 갖지 않는다.
## 경계
- identity/tenant: 로그인, membership, worker enrollment; security: 정책 결정 및 approval.
- registry: provider/runtime/model/capability/credential reference, skill/config revisions.
- orchestration: DAG, routing reason, resource reservation, scheduler; Temporal은 실행 history 및 timer.
- worker: 연결, lease heartbeat, 공식 CLI/SDK, 승인된 command, 로그, artifacts, 종료.
- workspace: repo/worktree/patch manifest, path validation.
- memory/knowledge: ingestion/provenance/validation/retrieval, 파생 그래프/벡터.
- evaluation/evolution: benchmark, candidate, promotion, rollback.
- integration: plugin registry, MCP, external event; observability: redacted trace 및 audit.
- **Worker 안의 구조 (2026-12-24, [ADR-040](../adr/ADR-040.md) 결정 2)**: Control Plane → Worker → { OS Adapter, AI Provider Adapter, Workspace Manager, Telemetry, Health Monitor }. AI Provider Adapter는 OS나 shell에 직접 기대지 않고 OS Adapter의 interface만 부른다. OS Adapter는 기능마다의 공통 interface와 OS별 구현(Go의 build 제약 파일)이다. 어느 OS × provider 조합이 무엇을 지원하는지는 capability의 probe가 정한다. 기능의 목록과 지금 있는 것은 [Worker 명세](../specifications/WORKER.md).
- **위 경계에 더하는 것 (2026-12-24, [ADR-039](../adr/ADR-039.md))**: registry는 장비별 provider inventory와 capability snapshot, 인증 profile(상태와 참조만), 종류를 아는 설정 registry(Skill·Prompt·Rule·MCP Server·Plugin·Hook·Subagent Template)를 가진다. session은 provider 세션과 run의 기록·상태와 그 제어 요청이다: P2는 이름으로 지정한 Worker 위의 단일 run까지이고, Worker를 골라 배정하는 것은 orchestration(P3)이다. 모든 제어 요청은 Control Plane의 인증·권한·정책·감사를 거친다(위 "UI는 명령 권한을 직접 갖지 않는다" 그대로). 기능별 차이는 [차이 분석](COMMAND_CENTER_GAP.md).
## 단계적 서비스 분리
P1 Go Control Plane 단일 binary + Worker 별도 binary. PostgreSQL/Git + local object abstraction, Next.js. P3 Temporal/NATS 활성. P4 Neo4j/Qdrant; Redis optional cache; P7 필요시 ClickHouse 분석 저장소/별도 evaluator 배포. 인터페이스 경계를 통해 추후 분리하며 초기 네트워크 RPC 남발 금지.
DB 원본은 PG 상태/승인/outbox; Temporal 실행 history의 원본은 Temporal 자체 persistence. Git은 버전 설정·코드, Blob은 원문. Qdrant/Neo4j는 재생성 가능한 projection (수동 ontology 수정은 PG/Git revision 원본으로 보존). Redis를 lock의 유일 근거로 쓰지 않는다. 분산 트랜잭션 대신 outbox, inbox dedupe, reconciliation 사용.
## 실행 흐름
~~~mermaid
sequenceDiagram
 participant U as Operator
 participant C as Control
 participant P as Policy
 participant T as Workflow
 participant W as Worker
 U->>C: submit(idempotency key)
 C->>P: authorize + reserve budget
 P-->>C: allow/approval/deny
 C->>T: start stable workflow id
 T->>C: route task (activity)
 C->>W: lease(epoch, deadline, spec hash)
 W-->>C: ack + heartbeat + events
 W-->>C: artifact manifest/checkpoint
 C->>T: signal result (dedup)
 T->>C: evaluate via independent activity
 C-->>U: SSE state / approval / result
~~~
Temporal workflow 안에서 LLM/API/DB 직접 호출 금지; Activity로 수행. Workflow history에 secret/raw prompt 금지, artifact ref만 전달. Worker agent 실행은 별도 Go daemon; Temporal activity가 직접 원격 PC 프로세스를 재시작하지 않고 dispatcher 상태를 조정. Task assignment timeout 시 기존 lease revoke/fence, ambiguous result는 reconciliation.
## 통신
HTTPS REST 외부, SSE read stream(cursor), WS interactive terminal 독립 접근권, gRPC bidi Worker stream with mTLS (outbound). fallback WSS는 동일 schema/auth/replay/fencing. 버전 negotiation, message max size, heartbeat, backoff + jitter; 외부 포트 공개 기본 금지. NAT 뒤 outbound, VPN/LAN 등 선택. NATS는 내부 events, subject tenant id 접근 제한, Browser 직접 접속 금지.
## 저장소/기술 선택
Go: Chi, pgx/sqlc, Goose, slog, Cobra, Koanf 후보. Next.js React TS, Tailwind, React Flow/Sigma, xterm, ECharts, TanStack. Temporal Go SDK, NATS JetStream, OPA, OTel. 독립 native Worker. S3-compatible object adapter (local filesystem dev only). Secrets: OS keychain/기업 vault. Go 버전과 Next.js/Node, DB 등은 P0 지원 및 취약점 확인 후 lock. 특정 모델 ID, 최신 이미지 tag 또는 unsupported reasoning 값 고정 금지.
