# P1 구현 계획 — Core & Synchronization

- 작성: 2026-12-19. 근거: P0 gate 사용자 승인([보고서](../context/gates/P0_GATE.md)), [P1 prompt](../prompts/phases/P1.md), [로드맵](ROADMAP.md), [TASK_CATALOG](TASK_CATALOG.md).
- 상태: **사용자 확인 (2026-12-19, PR #7 merge).** 결정 D2(두 번째 PC)와 D3(WSS fallback 시기)은 아직 답을 받지 않았다. 진행 상태는 ACTIVE_TASKS를 본다.
- 원칙은 P0와 같다: task 하나씩 순차 진행, task마다 별도 worktree `agent/<task-id>-<attempt>`와 PR, merge는 사용자 명시 승인, 수용 기준을 통과하지 못하면 완료 처리하지 않는다. P2로 자동 진입하지 않는다.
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
| 2 | **P1-005** 로컬 bootstrap 인증과 인증된 API 뼈대 (P0 이월) | 로그인 → membership → `tenant.Scope` middleware, tenant 안의 역할 권한, 마지막 owner 보호, `migrate` 명령, `/readyz`의 DB 검사 | POL-019, POL-001 · AT-019, AT-001 | 인증 없는 요청 401, 남의 tenant resource 404, 역할 없는 변경 403, 마지막 owner 제거 거부. ADR-010 승인 |
| 3 | **P1-001A** Worker enrollment와 인증서 | 일회성 code 발급(10분, tenant·user 범위), CSR로 단기 인증서 발급, 폐기 목록 | POL-004, POL-019 · AT-004, AT-019 | code 재사용·만료 거부, 폐기된 인증서 거부. ADR-011(CA key 보관) 승인 |
| 4 | **P1-001B** Worker mTLS stream과 heartbeat | `WorkerGateway` 서버와 Worker client, version 협상, heartbeat, sequence·ack와 재접속 replay, private key의 OS 보호 저장소 보관 | POL-004, POL-028 · AT-004, AT-028 | mTLS 없는 접속 거부, version 불일치 종료, heartbeat 끊김 감지, 폐기 후 접속 실패 |
| 5 | **P1-002** Git 버전 저장소와 manifest CAS | scope별 canonical 저장소, manifest(revision, parent, entries, 서명), `publishConfig`·`listRevisions` 구현, 비밀·기기 경로 제외 | POL-008 · AT-008 | expected parent 불일치 409, 비밀 포함 revision 거부, manifest hash·서명 검증 |
| 6 | **P1-003** Worker 원자적 적용, 충돌, rollback | 서명 검증 → staging → 경로 검사 → 원자 rename → readback → ack, 3-way merge와 충돌 객체, 삭제 tombstone | POL-008 · AT-008 | 변경 순서 역전, offline 재접속, 같은 파일 충돌 표시, 적용 실패 시 이전 revision 복구, traversal·symlink 거부 |
| 7 | **P1-004A** Dashboard | `/overview`, `/workers`(등록 code, 상태, 폐기), `/settings/sync`(revision, diff, 충돌), SSE 재접속 재생 | POL-023 · AT-023 | 화면이 실제 API로 동작, 끊겼다 붙으면 놓친 event를 재생 |
| 8 | **P1-004B** 감사 hash chain과 trace | 감사 기록의 변조 검출과 export, API에서 Worker stream까지 trace 연결, span·log의 비밀값 차단 | POL-024, POL-019 · AT-024, AT-019 | 감사 행을 고치면 검증 실패, trace가 이어짐, 비밀값이 span에 없음 |
| 9 | **P1-006** Compose 배포와 공급망 점검 | control·web·db Compose, `dev-up`/`dev-down`, 설정 기반 배포 검증, SBOM·취약점 스캔을 CI에, Linux 실행 smoke | POL-002 · AT-002, AT-028 | Compose로 기동해 별도 Worker 연결 성공, CI에서 스캔 실행 |
| 10 | **P1-004C** 백업 manifest와 복구 훈련 | PostgreSQL·Git 백업과 manifest, 격리 환경 복원, hash와 tenant 격리 검증, `restore-test` | POL-025, POL-026 · AT-025, AT-026 | 복원 후 통합 테스트 통과, RPO/RTO 실측 기록 |
| 11 | **P1-001C** 인증된 WSS fallback | gRPC와 같은 schema·인증·replay·fencing 계약 | POL-004 · AT-004 | 두 전송 방식이 같은 계약 테스트를 통과 (결정 D3) |
| 12 | **P1 gate 보고** | 위 표의 증거 수집, 두 PC smoke, latency·memory 실측 | POL-029 | 사람 승인 |

P1에서 끝까지 증명할 수 없는 수용시험도 있다. AT-023의 "승인/중단 UI"와 AT-024의 "실행-판단-평가 연결"은 task 실행이 생기는 P3에서 완성된다. AT-025의 "파생 리빌드"는 파생 저장소가 생기는 P4다. P1에서는 해당 부분을 `PARTIAL`로 기록한다.

## 사용자 결정이 필요한 것
계획 확인과 함께 정하면 되는 것은 D2, D3이다. 나머지는 해당 task의 ADR에서 선택지를 조사해 승인받는다.

| | 결정 | 언제 | 선택지 |
|---|---|---|---|
| D1 | 개인 설치의 로그인 방식 | P1-005 (ADR-010) | 명세는 "OIDC (개인 로컬 bootstrap identity, 기업 IdP)"다. 로컬 사용자를 어떻게 만들고 인증할지는 정해져 있지 않다. P1-000에서 선택지를 조사한다 |
| D2 | 두 번째 PC | P1 gate 전 | real worker smoke에 쓸 PC가 있는지, OS와 CPU가 무엇인지. 없으면 virtual smoke만 하고 gate 항목을 미충족으로 보고한다 |
| D3 | WSS fallback을 P1에서 할지 | P1-001C 전 | POL-004는 P1에 넣었다. 계약(ADR-007 한계)부터 정의해야 해서 gRPC 경로보다 뒤에 뒀다. P2 이후로 미루려면 정책 변경 승인이 필요하다 |
| D4 | bearer와 cookie·CSRF 중 무엇을 계약으로 둘지 | P1-005 (ADR-010) | OpenAPI와 SECURITY 명세가 다르다 (threat model의 열린 위험 5번) |
| D5 | 내부 CA private key를 어디에 둘지 | P1-001A (ADR-011) | 개인 설치에서의 보관 위치와 교체 절차 |

## P0에서 넘어온 항목의 배치
| 항목 | Task |
|---|---|
| 인증 구현, bearer·cookie 정리 | P1-005 |
| tenant 안의 역할 권한, 마지막 owner 보호 | P1-005 |
| migration 적용 명령, `/readyz`의 DB 검사 | P1-005 |
| protobuf Go 코드 생성 plugin 버전 | P1-000 (결정), P1-001B (사용) |
| REST 호환성 자동 검사 | P1-000 (결정) |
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
사용자가 이 계획을 확인하면 P1-000부터 시작한다.
