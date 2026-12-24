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
- P2-006: OS Adapter — common interfaces and macOS/Linux implementations (ADR-040)
- P2-007: Windows native Worker (ADR-040; BL-035의 구현 부분)
- P2-008: provider × OS compatibility verification and the two-machine scenario (ADR-039, ADR-040)
- P2-009: cross-platform integration tests (ADR-040)
- P2-010: CI OS matrix on GitHub-hosted Standard runners (ADR-040; gate 파일)
- P2-011: per-machine provider inventory and authentication profile (ADR-039)
- P2-012: session model and control path for a single run on a named Worker (ADR-039)
- P2-013: minimal telemetry for provider runs (ADR-039)
- P2-014: provider and session screens (ADR-039)
- P2-015: typed registries on the configuration revisions (ADR-039)

P2-001–P2-005에 더한 구절과 P2-006–P2-015의 세부는 아래 "지시 28·29·30으로 더하거나 넓힌 task"에 있다. P2-001이 P2의 첫 개발 task 그대로다.
## P3
- P3-001: Temporal workflow and outbox/inbox
- P3-002: DAG validation + routing decision + budget transaction
- P3-003: leases, worktree and checkpoint handoff
- P3-004: independent evaluation and quality gate
- P3-005: failure injection, self-dev permission gate
- P3-006: Multi-AI collaboration verification (ADR-020; 서로 다른 실제 provider의 협업·인계·cross-model review·병렬 worktree, TG-01–TG-06)
- P3-007: self-development transition readiness (ADR-020; 외부 CI, 실패 복구와 rollback, 정책 준수 확인, 대체 provider 표의 초안, 등록 설정의 초안, 빠진 역할 prompt, P1-006의 SBOM·scan 산출물 확인, 전환 보고서, TG-07–TG-10)
- P3-008: multi-agent command center, approval and control screens (ADR-039)
## P4
- P4-000: activate AI Engineering OS self-development (ADR-020; P3 gate·전환 gate·사용자 승인 뒤. 이 저장소를 관리 대상 project로 등록하고 Multi-AI 개발 절차를 켠다)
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
- P5-005: automated handling of the project's own backlog (소유자 지시 28 §11)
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
- P7-005: platform certification — physical-device and large-scale compatibility verification (ADR-040)

## 지시 28·29·30으로 더하거나 넓힌 task ([ADR-039](adr/ADR-039.md), [ADR-040](adr/ADR-040.md))

소유자 지시 28 §12가 요구한 아홉 가지 정보다. 상태는 모두 NOT_STARTED이고 P2의 구현은 P1 gate 뒤에 시작한다. 요구사항 id(CC·XP·PV)와 수용 시험(AT-CC·AT-XP·AT-PV)은 [PRD](PRD.md) "하위 요구사항"에 있다. "승인"의 번호는 ADR-039 "별도 승인으로 남는 것"의 번호이고, 번호가 적힌 task는 그 승인이 선행 조건이다(승인된 것이 아니다). 검증 방법의 검증 상태는 [ADR-040](adr/ADR-040.md) 결정 7의 것이고, "장비 대기"는 가지지 않은 장비가 있어야 하는 검증이다: backlog 항목으로 두고 task의 완료와 Phase gate를 막지 않는다(결정 8). 기존 task나 backlog 항목이 가진 일은 새 task로 만들지 않았다: "넓힘"은 기존 task에 구절을 더한 것이다.

| task | 요구사항 | 정책 | 수용 시험 | Phase | 의존 | 우선순위 | 구현 범위 | 검증 방법(도달할 검증 상태와 증거) | 승인 |
|---|---|---|---|---|---|---|---|---|---|
| P2-001 (넓힘) | CC-04, CC-07, XP-02, XP-03 | POL-012, POL-022, POL-005 | AT-012, AT-022, AT-CC-04 | P2 | P1 gate, P1-003J, BL-163, BL-019, BL-017 | High | [Runtime 명세](specifications/RUNTIME.md) "P2-001이 고정할 계약"의 아홉 가지. **OS 경계의 분석이 먼저다.** fake adapter 둘 이상과 적합성 test, 지원 상태·값 구분·세션 상태의 enum, 단일 run과 inventory의 message 계약 | fake adapter의 적합성 test와 계약 검사가 CI에서 지난다(Linux amd64·macOS arm64: CI_VERIFIED). 실제 provider를 부르지 않는다 | 계약의 추가는 additive다. 계약 검사를 바꾸면 5, 새 table이 있으면 4 |
| P2-002, P2-003, P2-004 (넓힘) | CC-02, CC-03, XP-03 | POL-005, POL-012 | AT-005, AT-012, AT-CC-02 | P2 | P2-001, P2-006, P2-011, BL-227, BL-020. P2-004는 BL-019 | High | 더한 구절: OS Adapter의 interface 위에만 쓴다. capability마다 지원 상태와 그 근거(공식 문서의 위치). 인증 상태·세션 목록·구조화된 event·사용량·telemetry 내보내기의 **공식** 수단이 있는지 확인하고, 없거나 확인하지 못하면 UNSUPPORTED나 UNVERIFIED로 둔다 | fake로 CI. 실제 CLI smoke는 Machine A·B에서 소유자가 로그인한 범위로(macOS arm64: PHYSICAL_DEVICE_VERIFIED). Windows·Linux에서의 실제 로그인은 장비 대기 | 7 |
| P2-005 (넓힘) | CC-03, CC-05 | POL-005, POL-019, POL-022, POL-023 | AT-022, AT-CC-05 | P2 | P2-001, P2-006, BL-024, BL-164, BL-077 | Medium | 더한 구절: Attach와 Send Input은 사람의 행위로만 한다(동의·scope·TTL). 사람 없는 입력은 APPROVAL_REQUIRED. terminal은 OS Adapter의 terminal 기능(Unix PTY, Windows ConPTY) 위에 쓴다 | attach의 권한·TTL·감사의 integration test. 실제 terminal은 Machine A·B에서(PHYSICAL_DEVICE_VERIFIED), Windows의 ConPTY는 hosted runner에서 가능한 범위(CI_VERIFIED) | 2, 7, 8 |
| P2-006 (새) | XP-02 | POL-028, POL-012 | AT-XP-02, AT-028 | P2 | P2-001, P1-003J가 들어온 main | High | [Worker 명세](specifications/WORKER.md)의 열다섯 기능 가운데 P2-001이 정한 interface와 macOS·Linux 구현. 지금의 code(`keyfile`, `gitexec`, `dirlock`, `configsync`의 OS별 부분, `KeyStore`)를 그 뒤로 옮긴다(동작은 그대로). process 실행과 tree(process group), 환경·PATH·CLI 탐지, graceful shutdown, 등록 때의 자원 값. service는 BL-049의 결정 뒤 | interface의 적합성 test와 기존 test 전부가 CI에서 지난다(Linux amd64·macOS arm64: CI_VERIFIED). macOS amd64·Linux arm64는 cross build(BUILD_VERIFIED). process tree의 종료를 실제 Mac에서 본다(PHYSICAL_DEVICE_VERIFIED) | `keyfile`은 비밀 처리여서 merge 때 명시 승인. 표준 library로 안 되는 것은 2·3 |
| P2-007 (새) | XP-01, XP-02, XP-04 | POL-028, POL-004, POL-008, POL-019 | AT-XP-02, AT-XP-04 | P2 | P2-006, P2-010, 승인 10 | High | Windows native Worker와 그 명령(Control Plane은 범위 밖: ADR-040 한계 9). key와 state 파일의 보호(승인된 방식), process tree(job object)와 종료, 실행 파일 찾기(확장자·shim·PATH), 설정 적용의 lock과 파일 동일성, 줄 끝의 정책, credential 파일 이름 목록의 Windows 검토, service 제어와 console 닫힘에서의 graceful shutdown. arm64는 같은 code의 build | Windows amd64의 hosted runner에서 unit·적합성 test와, 그 runner에서 돌 수 있는 범위의 등록·접속·설정 적용 test(CI_VERIFIED). Windows arm64는 BUILD_VERIFIED. PHYSICAL_DEVICE_VERIFIED는 장비 대기(BL-035의 장비 부분) | 10. ConPTY library는 2. merge 때 명시 승인 |
| P2-008 (새) | XP-03, XP-01, CC-09, PV-01 | POL-012, POL-005, POL-028 | AT-XP-03, AT-CC-09, AT-PV-01 | P2 | P2-002–P2-004, P2-007, P2-011, P2-012, BL-227 | High | provider × OS·architecture의 capability 표(칸마다 지원 상태와 증거), WSL2를 Linux와 가르는 보고, 지시 28 §10의 열두 단계의 실행과 기록, 플랫폼 표의 갱신 | macOS arm64는 Machine A·B의 실제 실행(PHYSICAL_DEVICE_VERIFIED). Linux amd64·Windows amd64는 hosted runner에서 로그인 없이 볼 수 있는 것(CI_VERIFIED). 실제 로그인이 필요한 Windows·Linux의 칸은 UNVERIFIED로 적는다(장비 대기) | 7. 증거에 IP·계정·인증정보·장비의 민감한 정보를 적지 않는다 |
| P2-009 (새) | XP-04, XP-02 | POL-028, POL-008, POL-004 | AT-XP-04, AT-008 | P2 | P2-006, P2-007, P2-010 | Medium | OS가 다른 Worker 사이의 설정 동기화(줄 끝, 대소문자, OS 조건), 같은 계약 test를 세 OS에서. hosted runner의 한 job은 한 OS이므로 다른 OS가 만든 revision을 fixture로 쓴다 | 세 OS의 hosted runner(CI_VERIFIED). OS가 다른 실제 두 장비의 조합은 장비 대기 | P2-010과 같다 |
| P2-010 (새) | XP-06, PV-01 | POL-028, POL-021 | AT-XP-06 | P2 | 승인 9 | High | workflow에 Windows job(과 쓸 수 있는 다른 label), 검증 script의 runner 허용 목록, cross build의 target, 대상마다 cross compilation과 실제 실행의 표, cache와 병렬. **답할 물음**: 지금의 "Every test runs every time"과 지시 29 §6의 "변경 영향도에 따라 테스트를 선택"을 어떻게 맞추는가. self-hosted runner는 쓰지 않는다 | 새 job이 최신 commit에서 지난다. 기록 검사의 변형 test가 새 정책을 본다 | gate 파일(workflow, 검증 script, Makefile)이어서 merge 때 명시 승인. 새 label의 비용은 9 |
| P2-011 (새) | CC-01, CC-02 | POL-005, POL-012, POL-022 | AT-CC-02, AT-005 | P2 | P2-001, P2-006 | High | Worker의 inventory 보고(OS의 상세, 등록 때의 자원, 설치된 CLI·version·실행 가능 여부·capability snapshot), 중앙의 inventory 기록과 provider 목록 API(초안의 구현), AuthenticationProfile과 credential 참조(상태와 참조만), 주기적인 가벼운 probe | fake adapter의 integration test(Linux amd64: CI_VERIFIED). Machine A·B에서의 실제 탐색(PHYSICAL_DEVICE_VERIFIED). 중앙에 credential 원문이 없다는 검사 | 4, 3. merge 때 명시 승인 |
| P2-012 (새) | CC-03, CC-07, CC-01 | POL-012, POL-018, POL-019, POL-023 | AT-CC-03, AT-CC-07 | P2 | P2-001, P2-006, P2-011 | High | 세션과 run의 기록과 상태 열일곱, 시작·취소의 REST(권한, idempotency, 감사)와 Worker stream의 message, 상태 보고와 event, 생존과 진행의 구분과 SUSPECTED_STALL, 끊김과 재접속 뒤의 보고(다시 실행하지 않는다), 장비의 drain과 사용 중지, Discovered 세션의 모델(공식 수단이 확인된 provider만). 초안 `Assignment`·`Cancel`은 건드리지 않는다(BL-061은 P3) | fake adapter로 전이·취소·끊김의 integration test와 gate smoke의 run 하나(Linux amd64: CI_VERIFIED). 실제 run은 P2-008 | 4, 6. 권한 action의 추가는 merge 때 명시 승인 |
| P2-013 (새) | CC-06 | POL-024, POL-020 | AT-CC-06, AT-024 | P2 | P2-012. 내보내기를 한다면 승인 1 | Medium | [관측 명세](specifications/OBSERVABILITY.md) "P2의 최소": run의 식별자 상관관계, 수집 항목(지원 범위에서), 값 구분, label의 규칙, 수집의 실패가 실행을 막지 않는 것. exporter·receiver·collector는 승인 뒤에만 | integration test: 한 run의 기록이 식별자로 이어진다, 수집을 멈춰도 run이 끝난다, span·log·event에 비밀값이 없다(지금의 log 검사를 넓힌다). Linux amd64: CI_VERIFIED | 1, 3, 5 |
| P2-014 (새) | CC-08, CC-01, CC-02, CC-03 | POL-023, POL-019 | AT-CC-08, AT-023 | P2 | P2-011, P2-012. BL-116, BL-110 | Medium | `/providers`, `/sessions`(새 route), `/runs/:id`의 최소, `/workers`와 `/overview`에 더할 것([UI 명세](specifications/UI.md)). 글은 catalogue에. desktop·tablet·mobile viewport | Playwright e2e를 viewport 셋에서(Linux amd64: CI_VERIFIED). 실제 mobile·tablet 기기는 NOT_VERIFIED로 두고 backlog | 화면뿐이면 없다. 브라우저의 범위는 BL-110(소유자 결정) |
| P2-015 (새) | CC-05, XP-04 | POL-008, POL-022, POL-019 | AT-CC-05, AT-XP-04, AT-008 | P2 | P1-003J, P2-001, BL-076, BL-077 | Medium | [동기화 명세](specifications/SYNC.md) "Registry와 이기종 OS": revision 위에 종류 일곱을 아는 층, 범위(Personal, Organization, Machine, Provider)와 OS 조건, 항목별 현황·version·켜고 끄기·diff·dry run, provider별 변환과 호환되지 않는 설정의 표시(BL-076), `/integrations`의 tab. 실행 파일과 Hook은 목록만 | integration test와 e2e(Linux amd64: CI_VERIFIED). OS 조건은 P2-009가 세 OS에서 본다. Machine A·B에서 한 항목의 켜고 끄기(PHYSICAL_DEVICE_VERIFIED) | 4, 8 |
| P3-002 (넓힘) | CC-01, XP-03 | POL-006, POL-010, POL-020 | AT-006, AT-020, AT-CC-01 | P3 | P2 gate | High | 더한 구절: OS·architecture와 OS × provider capability를 routing의 filter로(orchestration 명세의 filter "OS/path"), Worker의 그룹과 tag, 장비별 동시 실행 한도, 주기적인 자원 값(읽는 범위의 승인 뒤), registry의 배포 대상 선택 | 가진 장비와 hosted runner에서(CI_VERIFIED, macOS arm64: PHYSICAL_DEVICE_VERIFIED). OS가 다른 실제 장비 사이의 routing은 장비 대기 | 3, 4 |
| P3-003 (넓힘) | XP-05, CC-05, CC-07 | POL-007, POL-009, POL-018 | AT-018, AT-XP-05 | P3 | P2 gate, P3-001 | High | 더한 구절: OS가 다른 Worker로의 인계([연속성 명세](specifications/CONTINUITY.md)), RECOVERING과 reconciliation, 배정 message(초안 `Assignment`·`Cancel`·`Result`, BL-061), Subagent Template registry와 Project 범위, worktree와 branch의 표시 data | Mac 두 대 사이의 failover와 인계가 필수다(PHYSICAL_DEVICE_VERIFIED). OS가 다른 조합은 hosted runner의 fixture로(CI_VERIFIED), 실제 장비 사이는 장비 대기 | 4. BL-061은 그 항목의 승인 |
| P3-005 (넓힘) | CC-07, XP-05 | POL-018, POL-011 | AT-018, AT-CC-07 | P3 | P3-003 | High | 더한 구절: watchdog — SUSPECTED_STALL과 반복 오류에 대한 조치의 정책(알림이 기본. 끝내는 것은 사람의 취소나 정해 둔 기한뿐), 이기종 OS에서의 장애 주입 | 장애 주입 test를 세 OS의 hosted runner와 Mac 두 대에서 | 없다(정책을 바꾸지 않는다) |
| P3-006 (넓힘) | XP-05, CC-09 | POL-029, POL-007 | TG-01–TG-06 | P3 | P3-002, P3-003 | Medium | 더한 구절: 서로 다른 OS의 Worker에서 여러 AI가 병렬로 개발하는 것을 가진 장비의 범위에서 보인다 | 가진 장비(macOS arm64 두 대)에서 실제로. OS가 다른 조합은 장비 대기로 적는다 | 7 |
| P3-008 (새) | CC-08, CC-01 | POL-023, POL-019, POL-011 | AT-CC-08, AT-023 | P3 | P3-002, P3-003. BL-224, BL-103, BL-190, BL-126 | Medium | `/agents`, `/projects/:id/tasks`, `/runs/:id`의 나머지, `/resources`, `/security`(승인과 감사), Git·worktree의 표시, 그룹과 tag, Agent·Task·Trace까지의 탐색, 승인·중단의 제어 | Playwright e2e를 viewport 셋에서(Linux amd64: CI_VERIFIED) | 감사를 읽는 API와 승인의 권한은 merge 때 명시 승인 |
| P4-000, P5-001 (넓힘) | XP-05 | POL-029, POL-021 | AT-021, AT-XP-05 | P4, P5 | 전환 gate | Medium | 더한 구절(지시 29 §5 "P4 이후"): 자체 개발의 배정과 인계가 Worker의 OS를 가리지 않는다. OS가 다른 Worker에서의 협업과 인계를 가진 장비의 범위에서 넓힌다 | 그 Phase의 gate가 플랫폼 표를 갱신한다 | 없다 |
| P5-005 (새) | REQ-021, REQ-027 | POL-021, POL-027 | AT-021 | P5 | P5-001, P5-002. backlog 정책(ADR-036)과 registry가 main에 있을 것. BL-213 | Medium | backlog registry의 항목을 요구사항으로 골라 task로 만들고, 정책이 정한 승인의 구분을 지키며, 처리 결과와 증거를 항목에 되적는 것의 자동화. 승인이 필요한 항목을 스스로 승인하지 않는다 | 시험용 저장소의 registry로 integration test. 승인 대상 항목이 자동으로 처리되지 않는다는 test | gate(정책·지침)를 스스로 고치지 않는다. 자동화의 범위는 그 Phase의 계획에서 소유자가 확인한다 |
| P6-002, P6-004 (넓힘) | CC-05, CC-06 | POL-015, POL-024 | AT-015, AT-024 | P6 | P2-013, P2-015. BL-225 | Low | 더한 구절: Prompt·Skill registry 항목의 평가에 따른 승격과 rollback(P6-002). 독립된 Observability 화면과 metric·exporter의 규모(P6-004) | 그 Phase의 gate | 1 |
| P7-001 (넓힘) | CC-01, CC-05, CC-08 | POL-026, POL-001 | AT-026 | P7 | BL-022, BL-112 | Medium | 더한 구절: registry와 장비의 Team 범위, tenant 아래의 Organization 층, Administration 화면(구성원과 조직) | 그 Phase의 gate | 인증·권한: merge 때 명시 승인 |
| P7-005 (새) | XP-01, PV-01, PV-02, PV-03 | POL-028 | AT-XP-01, AT-PV-01 | P7 | 장비. P7-003 | Low | 장비 대기로 남은 검증을 모아 실제 장비에서 하고(Linux·Windows 실장비, Intel Mac, arm64, NAS, mobile·tablet 기기) 플랫폼 표의 칸을 올리거나 한계를 적는다. 대규모 분산 장비에서의 호환성 검증(지시 29 §5 "Enterprise 환경 인증 및 대규모 호환성 검증"). 장비가 그 전에 생기면 그때 한다: 이 task를 기다리지 않는다 | 칸마다 PHYSICAL_DEVICE_VERIFIED와 그 증거, 또는 NOT_VERIFIED로 남기고 지원한다고 적지 않는다 | 운영 배포와 license는 P7-004 |
