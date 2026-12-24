# P1 구현 계획 — Core & Synchronization

- 작성: 2026-12-19. 근거: P0 gate 사용자 승인([보고서](../context/gates/P0_GATE.md)), [P1 prompt](../prompts/phases/P1.md), [로드맵](ROADMAP.md), [TASK_CATALOG](TASK_CATALOG.md).
- 상태: **사용자 확인 (2026-12-19, PR #7 merge).** 결정 D1, D2, D4와 ADR-009 C-3은 답을 받았다(아래 표). D3(WSS fallback 시기)은 묻지 않았고 POL-004대로 P1에 둔다. 진행 상태는 ACTIVE_TASKS를 본다.
- 2026-12-19 변경: P1-005를 P1-005A(로그인과 세션)와 P1-005B(tenant 범위 API와 역할 권한)로 나눴다. 한 PR로 검토하기에 범위가 컸다.
- 2026-12-19 변경: P1-001B에서 재접속 replay와 인증서 자동 갱신을 떼어 **P1-001D**로 만들었다(사용자 결정, [ADR-013](adr/ADR-013.md) 결정 7).
- 2026-12-20 변경: P1-004A를 셋으로 나눴다(사용자 결정 D25): **P1-004A**(event 저장과 SSE 재생, 서버), **P1-004D**(화면 기반·로그인·`/overview`·`/workers`), **P1-004E**(`/settings/sync`). 화면은 Control Plane binary가 같이 낸다(D26).
- 원칙은 P0와 같다: task 하나씩 순차 진행, task마다 별도 worktree `agent/<task-id>-<attempt>`와 PR, merge는 사용자 명시 승인(2026-12-20부터: low risk이고 조건을 모두 채운 PR은 조건부 merge, [ADR-018](adr/ADR-018.md)), 수용 기준을 통과하지 못하면 완료 처리하지 않는다. P2로 자동 진입하지 않는다(2026-12-24 소유자 지시 31, [ADR-038](adr/ADR-038.md): 그 변경이 main에 반영되고 검증된 뒤에는 P1 gate의 조건이 모두 채워지면 결과를 보고하고 답을 기다리지 않고 P2를 시작한다. gate가 채워지지 않으면 들어가지 않는 것은 그대로다).
- 기계 판독용 상태는 [ACTIVE_TASKS](../context/ACTIVE_TASKS.yaml)가 원본이다.

## P1이 끝나면 되는 것
사용자가 Compose로 Control Plane을 띄우고 로그인한 뒤, 다른 PC의 Worker를 일회성 code로 등록한다. Worker는 mTLS stream으로 붙어 heartbeat를 보내고, 설정 revision을 받아 원자적으로 적용한다. 두 PC가 같은 설정을 바꾸면 충돌이 화면에 보인다. 인증서를 폐기하면 그 Worker는 붙지 못한다. 백업에서 복원할 수 있고 걸린 시간을 잰 기록이 있다.

**P1에서도 하지 않는 것**: AI runtime 연결과 실제 AI 호출(P2), task 실행과 workflow(P3), 지식 저장소(P4). 제한은 "no unattended provider"다.

## 지금 저장소에 있는 것 (P0 결과)
- `cmd/controlplane`: `/healthz`, `/readyz`만 있다. 인증 없음, DB 연결 없음.
- `cmd/worker`: `run`은 disabled 오류를 반환한다.
- `db/migrations`, `internal/tenant`: users, tenants, memberships, projects, audit_log와 RLS. 문맥을 인증에서 유도하는 코드는 없다.
- `api/`: OpenAPI 0.2.0(구현 없음), `worker.proto`(생성 코드 없음), event envelope schema.
- `web/`: Next.js scaffold 한 화면.
- Makefile: `check`, `test-integration`, `contract-check`, `contract-breaking`. [WORKSPACE_SETUP](WORKSPACE_SETUP.md)이 요구한 `dev-up`/`dev-down`, `restore-test`는 아직 없다.

## Gate 항목과 담당 task
P1 gate: 두 PC virtual/real worker smoke; conflicting revisions, secret exclusions, offline, revoke, backup restore; latency/memory 측정.

| Gate 항목 | 담당 task | 증거가 될 것 |
|---|---|---|
| virtual worker smoke (한 PC에서 Worker 2개) | P1-001B, P1-006 | 통합 테스트와 Compose smoke 로그 |
| real worker smoke (두 PC) | P1 gate | **사용자의 두 번째 PC가 필요하다** (결정 D2) |
| conflicting revisions | P1-002, P1-003 | CAS 409 테스트, 충돌 객체 테스트 |
| secret exclusions | P1-002 | 비밀·기기 경로 제외와 secret scanner 테스트 |
| offline | P1-003 | 단절 후 재접속, tombstone 유지 테스트 |
| revoke | P1-001A, P1-001B | 폐기된 인증서의 접속 실패 테스트 |
| backup restore | P1-004C | 복구 훈련 기록, RPO/RTO 실측 |
| latency/memory 측정 | P1 gate | heartbeat 지연과 두 binary의 메모리 실측 |

## Task
순서대로 진행한다. 비용은 전부 AI API 0이고 GitHub Actions 사용량만 든다.

| 순서 | Task | 내용 | 정책 · 수용시험 | 완료 기준 |
|---|---|---|---|---|
| 1 | **P1-000** 의존성·공식 문서 검증 | P1에서 새로 쓰는 것의 정확한 버전과 라이선스(gRPC 코드 생성 plugin, OIDC·세션, OS keychain, Git 처리 방식, OTel, SBOM·취약점 스캔 도구), SOURCE_VALIDATION S23·S29 재검증, REST 호환성 검사 도입 여부 | 전체 | ADR-009 승인 |
| 2a | **P1-005A** 로컬 로그인과 세션 (P0 이월) | 설정 code로 첫 identity 생성, passphrase 로그인, cookie 세션과 CSRF 방어, `/v1` 전체에 세션 요구, `migrate`·`setup-code` 명령, `/readyz`의 DB 검사, 계약을 cookie 인증으로 정리 | POL-019 · AT-019 | 인증 없는 요청 401, 위조·만료·폐기된 세션 401, 다른 origin의 변경 요청 403, 반복 실패 시 잠금, 비밀값이 log와 응답에 없음. ADR-010 승인 |
| 2b | **P1-005B** tenant 범위 API와 역할 권한 (P0 이월) | 세션 → `tenant.Scope` middleware, tenant 전환, tenant 안의 역할 권한, idempotency 저장소, project API, 마지막 owner 보호 | POL-019, POL-001 · AT-019, AT-001 | 남의 tenant resource 404, 역할 없는 변경 403, 마지막 owner 제거 거부, 같은 key 다른 body 409 |
| 3 | **P1-001A** Worker enrollment와 인증서 | 일회성 code 발급(10분, tenant·user 범위), CSR로 단기 인증서 발급, 폐기 목록 | POL-004, POL-019 · AT-004, AT-019 | code 재사용·만료 거부, 폐기된 인증서 거부. ADR-011(CA key 보관) 승인 |
| 4 | **P1-001B** Worker mTLS stream과 heartbeat | `WorkerGateway` 서버(따로 여는 TLS listener와 그 인증서), Worker의 등록·접속 명령, version 확인, heartbeat와 lease, 접속 기록, private key의 OS 보호 저장소 보관 | POL-004, POL-028 · AT-004, AT-028 | mTLS 없는 접속 거부, version 불일치 종료, heartbeat 끊김 감지, 폐기 후 접속 실패. ADR-013 승인 |
| 4b | **P1-001D** 재접속 replay와 인증서 갱신 (P1-001B에서 나눔) | sequence·ack를 끊김 너머로 이어 놓친 message를 다시 보내기, 연결된 동안 새 key로 인증서 자동 갱신, 바뀐 gateway fingerprint 전달 | POL-004 · AT-004 | 재접속 시 sequence replay, 만료 전에 갱신되어 7일을 넘겨 연결 유지 |
| 5 | **P1-002** Git 버전 저장소와 manifest CAS | scope별 canonical 저장소, manifest(revision, parent, entries, 서명), `publishConfig`·`listRevisions` 구현, 비밀·기기 경로 제외 | POL-008 · AT-008 | expected parent 불일치 409, 비밀 포함 revision 거부, manifest hash·서명 검증 |
| 6a | **P1-003A** Worker가 revision을 받아 원자적으로 적용 (P1-003에서 나눔) | gateway의 설정 RPC, 서명 검증 → staging → 경로 검사 → 원자 rename → readback → 보고, 실패 시 이전 revision 복구 | POL-008 · AT-008 | 서명·manifest·hash가 맞는 revision만 적용, 적용 실패 시 이전 revision 복구, traversal·symlink 거부, 사람이 고친 파일은 덮어쓰지 않음. ADR-015 승인 |
| 6b | **P1-003B** Worker가 PC의 변경을 올리기, 충돌, tombstone | 변경 감지, 개인 scope 자동 게시, 3-way merge와 충돌 객체, 삭제 tombstone | POL-008 · AT-008 | 변경 순서 역전, offline 재접속, 같은 파일 충돌 표시, 삭제 tombstone 유지 |
| 6c | **P1-003C** 설정 rollback (P1-003B에서 나눔) | 옛 revision의 내용으로 새 revision을 만든다(이력은 앞으로만 간다) | POL-008 · AT-008 | rollback 뒤 모든 Worker가 그 내용으로 수렴, 권한 없는 rollback 거부 |
| 7a | **P1-004A** Event 저장과 SSE 재생 (P1-004A에서 나눔) | Worker와 설정의 상태 변경을 event로 남기기, `GET /v1/events`(SSE, `Last-Event-ID` 재생, resync) | POL-023 · AT-023 | 끊긴 사이의 event를 재생, 재생할 수 없으면 resync 지시, 다른 tenant의 event는 가지 않는다 |
| 7b | **P1-004D** 화면 기반, `/overview`, `/workers` | Control Plane이 정적 화면을 같은 origin에서 낸다(D26), 로그인·첫 설정 화면(P1-005A의 API 사용), tenant 전환, `/overview`, `/workers`(등록 code, 상태, 폐기), SSE 재접속 재생 | POL-023 · AT-023 | 화면이 실제 API로 동작, 끊겼다 붙으면 놓친 event를 재생(브라우저 test) |
| 7c | **P1-004E** `/settings/sync` | revision 목록, 차이, 충돌 표시, rollback | POL-023, POL-008 · AT-023, AT-008 | revision의 차이와 충돌이 보이고 rollback이 실제 API로 동작 |
| 8 | **P1-004B** 감사 hash chain과 trace | 감사 기록의 변조 검출과 export, API에서 Worker stream까지 trace 연결, span·log의 비밀값 차단 | POL-024, POL-019 · AT-024, AT-019 | 감사 행을 고치면 검증 실패, trace가 이어짐, 비밀값이 span에 없음 |
| 9 | **P1-006** Compose 배포와 공급망 점검 | control·db Compose(화면은 Control Plane이 낸다: D26), `dev-up`/`dev-down`, 설정 기반 배포 검증, SBOM·취약점 스캔을 CI에, Linux 실행 smoke | POL-002 · AT-002, AT-028 | Compose로 기동해 별도 Worker 연결 성공, CI에서 스캔 실행 |
| 10 | **P1-004C** 백업 manifest와 복구 훈련 | PostgreSQL·Git 백업과 manifest, 격리 환경 복원, hash와 tenant 격리 검증, `restore-test` | POL-025, POL-026 · AT-025, AT-026 | 복원 후 통합 테스트 통과, RPO/RTO 실측 기록 |
| 11 | **P1-001C** 인증된 WSS fallback | gRPC와 같은 schema·인증·replay·fencing 계약 | POL-004 · AT-004 | 두 전송 방식이 같은 계약 테스트를 통과 (결정 D3) |
| 12 | **P1 gate 보고** | 위 표의 증거 수집, 두 PC smoke, latency·memory 실측 | POL-029 | 사람 승인(2026-12-24 소유자 지시 31, [ADR-038](adr/ADR-038.md): main에 반영되고 검증된 뒤에는 ADR-038 결정 2의 열세 조건과 gate 보고서의 독립 리뷰 둘의 통과. 조건 6에서 독립 리뷰 규칙 전의 PR #8–#17을 어떻게 보는가는 ADR-038 적용 세부 3과 한계 12) |

P1에서 끝까지 증명할 수 없는 수용시험도 있다. AT-023의 "승인/중단 UI"와 AT-024의 "실행-판단-평가 연결"은 task 실행이 생기는 P3에서 완성된다. AT-025의 "파생 리빌드"는 파생 저장소가 생기는 P4다. P1에서는 해당 부분을 `PARTIAL`로 기록한다.

## 사용자 결정이 필요한 것
남은 것은 D3이다. D5, D7, D8은 2026-12-19에 답을 받았고 세부는 [ADR-011](adr/ADR-011.md)에 있다(승인됨). D9와 D10도 같은 날 답을 받았고 세부는 [ADR-013](adr/ADR-013.md)에 있다(승인됨). D11~D13과 C-2는 2026-12-20에 답을 받았고 세부는 [ADR-014](adr/ADR-014.md)에 있다(승인됨). D14~D17은 2026-12-20에 답을 받았고 세부는 [ADR-015](adr/ADR-015.md)에 있다(제안).

| | 결정 | 언제 | 선택지 |
|---|---|---|---|
| D1 | 개인 설치의 로그인 방식 | P1-005A (ADR-010) | **결정 (2026-12-19): 설정 code + passphrase.** 운영자가 host에서 일회성 code를 발급하고 사용자가 passphrase를 정한다. 기업 IdP(OIDC)는 조직 기능과 함께 뒤에 한다 |
| D2 | 두 번째 PC | P1 gate 전 | **답 (2026-12-19): 있다, macOS.** real worker smoke는 Mac 두 대로 한다. Linux Worker의 실제 기기 smoke는 없다 |
| D3 | WSS fallback을 P1에서 할지 | P1-001C 전 | POL-004는 P1에 넣었다. 계약(ADR-007 한계)부터 정의해야 해서 gRPC 경로보다 뒤에 뒀다. P2 이후로 미루려면 정책 변경 승인이 필요하다 |
| D4 | bearer와 cookie·CSRF 중 무엇을 계약으로 둘지 | P1-005A (ADR-010) | **결정 (2026-12-19): cookie 세션만.** OpenAPI에서 bearer를 뺐다 |
| D5 | 내부 CA private key를 어디에 둘지 | P1-001A (ADR-011) | **결정 (2026-12-19): Control Plane host의 0600 파일.** 암호화나 KMS는 없다. 소유자 외에 읽을 수 있으면 서버가 시작하지 않는다. 교체는 `controlplane ca rotate`이고 옛 CA의 인증서는 만료까지 유효하다 |
| D7 | Worker 인증서의 유효 기간 | P1-001A (ADR-011) | **결정 (2026-12-19): 7일.** 연결된 동안 자동 갱신한다(P1-001D). 7일 넘게 꺼 둔 Worker는 다시 등록한다. 폐기는 기간과 상관없이 즉시다 |
| D8 | 누가 Worker를 등록하고 폐기하는지 | P1-001A (ADR-011) | **결정 (2026-12-19): 구성원은 자기 것만.** 누구나 자기 Worker를 등록·폐기하고, owner·admin은 tenant의 모든 Worker를 폐기할 수 있다 |
| C-3 | desktop 세션이 없는 Linux에서 Worker private key 보관 (ADR-009 C-3) | P1-001A (ADR-011), P1-001B | **결정 (2026-12-19): 소유자만 읽는 0600 파일에 두고 보호 수준을 "약함"으로 보고한다.** ADR-011에 적는다 |
| D9 | Worker가 Control Plane을 확인하는 방법 | P1-001B (ADR-013) | **결정 (2026-12-19): 둘 다 지원.** 운영자가 준 인증서는 Worker가 시스템 root로 검증하고, 없으면 gateway가 만든 인증서의 fingerprint를 등록 code와 함께 받아 그 인증서만 받는다 |
| D10 | P1-001B의 범위 | P1-001B (ADR-013) | **결정 (2026-12-19): 둘로 나눈다.** P1-001B는 gateway와 등록·접속·heartbeat, P1-001D는 재접속 replay와 인증서 자동 갱신 |
| D11 | 설정 내용을 Control Plane에 올리는 방법 | P1-002 (ADR-014) | **결정 (2026-12-20): client가 commit을 만들어 Git으로 올린다.** 계약 초안(`publishConfig`가 `gitCommit`을 받는다) 그대로다. 서버가 파일을 받아 commit을 만드는 방식은 택하지 않았다 |
| D12 | Git 전송의 형태 | P1-002 (ADR-014) | **결정 (2026-12-20): Git bundle 업로드.** 서버가 격리된 곳에 풀어 검사하고 통과한 것만 저장소에 넣는다. 표준 `git push`(smart HTTP)는 택하지 않았다 |
| D13 | 설정 scope와 게시 권한 | P1-002 (ADR-014) | **결정 (2026-12-20): 개인 + tenant 공용.** 개인 scope는 본인만 읽고 게시, 공용 scope는 구성원이 읽고 owner·admin만 게시 |
| D14 | P1-003의 범위 | P1-003A (ADR-015) | **결정 (2026-12-20): 둘로 나눈다.** P1-003A는 받아서 적용하는 쪽, P1-003B는 PC의 변경을 올리는 쪽과 충돌·tombstone |
| D15 | P1에서 Worker가 동기화하는 대상 | P1-003A (ADR-015) | **결정 (2026-12-20): Worker 전용 directory만.** 실제 Runtime 설정(`~/.claude`, `~/.codex` 등)은 건드리지 않는다. 그 연결은 P2 adapter다 |
| D16 | PC에서 고친 설정을 게시하는 방식 | P1-003B | **결정 (2026-12-20): 개인은 자동, 공용은 로그인으로만.** 개인 scope는 충돌이 없으면 Worker가 자동으로 게시한다. 공용 scope는 Worker가 받아 적용만 하고 PC에서 고친 것은 "다름"으로 보고만 한다 |
| D17 | Worker PC의 Git 기능 | P1-003A (ADR-015) | **결정 (2026-12-20): PC에 git 실행 파일이 필요하다.** 없으면 설정 동기화만 꺼지고 그렇게 보고한다 |
| D18 | Worker가 "올릴 변경"으로 보는 것 | P1-003B (ADR-016) | **결정 (2026-12-20): 고침·새 파일·삭제 모두.** 개인 scope의 전용 directory는 동기화 폴더처럼 동작한다. 한 PC에서 지우면 모든 PC에서 지워진다(이력에는 남는다). 고친 것을 버리는 명령을 따로 둔다 |
| D19 | 같은 파일을 두 PC가 다르게 고쳤을 때 | P1-003B (ADR-016) | **결정 (2026-12-20): 깨끗하면 자동 병합.** 줄 단위 3-way merge가 겹치지 않으면 병합한 결과를 게시하고, 겹치면 충돌로 표시한다(SYNC 명세 그대로) |
| D20 | 충돌한 내용을 두는 곳 | P1-003B (ADR-016) | **결정 (2026-12-20): 그 PC에 둔다.** 서버에는 충돌 객체(경로와 base·내 것·서버 것의 hash)만 보고한다. diff와 선택은 그 PC에서 `aeos-worker` 명령으로 한다 |
| D21 | rollback을 하는 task | P1-003C | **결정 (2026-12-20): P1-003C로 뗀다** |
| D22 | rollback을 요청하는 길 | P1-003C (ADR-017) | **결정 (2026-12-20): REST와 Worker 명령 둘 다.** 로그인한 사람은 REST로(개인·공용 scope), PC에서는 `aeos-worker config rollback`으로 자기 개인 scope를 되돌린다. 공용 scope는 Worker가 게시하지 않으므로(D16) Worker 명령으로 되돌리지 못한다 |
| D23 | rollback할 수 있는 사람 | P1-003C (ADR-017) | **결정 (2026-12-20): 게시와 같은 규칙.** 개인 scope는 주인만, 공용 scope는 owner·admin. 새 action을 두지 않는다 |
| D24 | 옛 revision의 내용이 지금의 검사 규칙을 통과하지 못할 때 | P1-003C (ADR-017) | **결정 (2026-12-20): 다시 검사하고 거부한다.** rollback도 게시다. 규칙을 조인 뒤에는 그 규칙에 걸리는 옛 revision으로는 되돌릴 수 없다. 구현하며 드러난 귀결: `PolicyVersion`을 올리면 그 전의 revision 전부가 그렇게 된다(ADR-017 한계 2번, 승인받는 것 3번) |
| D25 | 화면 task(P1-004A)의 크기 | P1-004A | **결정 (2026-12-20): 셋으로 나눈다.** P1-004A(event 저장과 `/v1/events` SSE 재생, 서버만), P1-004D(화면 기반·로그인·첫 설정·`/overview`·`/workers`와 SSE 재접속 재생), P1-004E(`/settings/sync`). 각각 PR과 승인 |
| D26 | 화면을 API와 같은 origin에서 내는 방법 | P1-004D | **결정 (2026-12-20): Control Plane이 같이 낸다.** Next.js를 정적 파일로 build해 Go binary에 넣는다. 실행 중에 Node가 없고 SSE가 Go에 바로 붙는다. 서버 rendering은 쓰지 않는다. scaffold의 `cacheComponents`·`partialPrefetching`은 끈다(정적 export에서 지원하지 않는다). Compose(P1-006)에 web container가 없다 |
| C-2 | Git 처리 방식 (ADR-009 C-2) | P1-002 (ADR-014) | **결정 (2026-12-20): git·gitleaks 실행 파일.** Control Plane host에 둘이 있어야 하고 없으면 서버가 시작하지 않는다 |
| D6 | 역할 권한을 어디서 판단할지 | P1-005B (ADR-012) | **결정 (2026-12-19): Go 코드의 역할 표. OPA는 P3에서 다시 본다.** project 생성·수정은 owner·admin만. 구성원 관리는 DB 보호와 Go 함수까지 하고 REST endpoint는 초대와 함께 만든다 |

## P0에서 넘어온 항목의 배치
| 항목 | Task |
|---|---|
| 인증 구현, bearer·cookie 정리 | P1-005A |
| tenant 안의 역할 권한, 마지막 owner 보호 | P1-005B |
| migration 적용 명령, `/readyz`의 DB 검사 | P1-005A |
| protobuf Go 코드 생성 plugin 버전 | P1-000 (결정), P1-001B (사용) |
| REST 호환성 자동 검사 | P1-000 (결정), P1-005B (도입, ADR-012) |
| SOURCE_VALIDATION S23, S29 재검증 | P1-000 |
| 감사 기록 hash chain | P1-004B |
| SBOM·취약점·전이 라이선스 스캔, Linux 실행 smoke | P1-006 |
| 백업 복원 훈련 | P1-004C |

## 위험
- **범위가 크다.** 로드맵의 P1 추정은 3–4주인데 실측이 아니다. task가 길어지면 더 쪼개고 ACTIVE_TASKS를 고친다.
- **보안의 중심이 P1에 몰려 있다.** 인증, 인증서 발급, 설정 적용은 모두 threat model의 "계획" 상태 통제다. 구현할 때마다 threat model의 상태 열을 고치고 통과한 테스트를 적는다.
- **독립 검토가 없다.** 지금까지 모든 검증이 자체 검증이다. 인증과 인증서 task는 사람 또는 다른 검토자의 검토를 받을지 정할 가치가 있다.
- **Worker가 사용자 PC에 파일을 쓴다** (P1-003). 플랫폼이 관리하지 않는 로컬 설정을 덮어쓰지 않는다는 규칙을 테스트로 고정하고, 실제 홈 디렉터리가 아닌 임시 디렉터리에서만 시험한다.
- 두 PC smoke와 NAT 뒤 연결은 한 대의 개발 PC로는 증명할 수 없다.

## 다음
P1-000과 P1-005A는 끝났다(ADR-009, ADR-010 승인). P1-005B도 끝났다(ADR-012 승인, PR #10). P1-001A도 끝났다(ADR-011 승인, PR #11). P1-001B도 끝났다(ADR-013 승인, PR #12). P1-002도 끝났다(ADR-014 승인, PR #14). P1-003은 둘로 나눴고 P1-003A는 끝났다(ADR-015 승인, PR #15): Worker가 revision을 받는 길, 서명 public key를 전하는 길, 두 scope를 놓는 자리를 정했다. Worker가 올리는 길·충돌·tombstone은 P1-003B가 정한다. P1-003B도 끝났다(ADR-016 승인, PR #16): Worker가 PC의 변경을 올리고, 3-way로 합치거나 충돌로 두고, 지운 파일이 되살아나지 않는다. P1-003C도 끝났다(ADR-017 승인, PR #17): 옛 revision의 내용으로 새 revision을 만든다. 화면인 P1-004A는 셋으로 나눴고(D25, D26) 그 첫째(event 저장과 SSE 재생)는 독립 리뷰를 거쳐 승인을 기다린다(ADR-019 제안, PR #21). 둘째(P1-004D: 화면 기반·로그인·`/overview`·`/workers`)는 그 위에 쌓았다(ADR-021 제안): 화면은 정적 export로 binary에 들어가고, 끊긴 사이의 event가 재생되는 것을 Chromium으로 보였다.
