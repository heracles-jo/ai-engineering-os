# P0 gate 보고 (2026-12-19)

- 상태: **승인 (2026-12-19, 사용자).** 결정 내용은 맨 아래 "사용자 결정 (2026-12-19)" 절에 있다. 그 위의 보고 본문은 승인을 요청한 시점 그대로다.
- 대상: main `19b6285`. 기준은 [docs/ROADMAP.md](../../docs/ROADMAP.md)의 P0 gate 6개 항목.
- 모든 검증은 작업한 agent의 자체 검증이다. 독립 reviewer 검토는 없었다.

## 판정 요약
gate 6개 항목은 모두 증거가 있어 충족으로 판정한다. 다만 P0에서 처음 도입되는 정책 7개의 수용시험은 어느 것도 끝까지 증명되지 않았다. 구현 범위가 DB 경계와 계약까지이기 때문이다. 그래서 `evals/CASES.json`과 `docs/TRACEABILITY.csv`의 상태는 전부 `NOT_RUN`으로 두었다.

## Gate 항목
| # | 항목 | 판정 | 증거 | 한계 |
|---|---|---|---|---|
| 1 | 공식 docs recheck | 충족 | [SOURCE_VALIDATION](../../docs/SOURCE_VALIDATION.md)의 "P0-001 재검증" 표, [증거](../evidence/P0-001/README.md) | S13, S15, S19, S23, S29, S30은 재검증하지 않았다(해당 phase 진입 시). "보고"로 표기한 항목은 조사 에이전트의 인용을 원문과 대조하지 않았다. Antigravity CLI 문서는 검증하지 않았다(ADR-005) |
| 2 | ADR exact dependency matrix | 충족 | [ADR-004](../../docs/adr/ADR-004.md)(승인), [ADR-007](../../docs/adr/ADR-007.md)(승인), `mise.toml`, `go.mod`, `web/package.json` | SBOM, 취약점 스캔, 전이 라이선스 스캔은 하지 않았다 |
| 3 | Go fmt/vet/test + web build | 충족 | [`full_check_main.txt`](../evidence/P0-GATE/full_check_main.txt): `make check` exit 0. CI는 Linux amd64와 macOS arm64 | Windows 없음. web에는 테스트가 없다. `cmd/controlplane`은 단위 테스트 없이 smoke로만 확인했다. Linux에서 binary를 실행해 본 smoke는 없다 |
| 4 | policy trace validator | 충족 | `make docs-check`(`scripts/validate_bundle.py`) PASS, CI에서 매번 실행 | validator는 정책·명세·검증 케이스의 대응만 본다. 수용시험이 실행되었는지는 보지 않는다 |
| 5 | RLS integration | 충족 | [P0-003 증거](../evidence/P0-003/README.md), `make test-integration` exit 0, 정책 약화 변형 7건 모두 검출 | DB 계층까지다. API 경로는 없다 |
| 6 | bootstrap threat model | 충족 | [THREAT_MODEL](../../docs/security/THREAT_MODEL.md), [P0-004 증거](../evidence/P0-004/README.md) | 위협 20건 가운데 통제가 구현되어 테스트가 있는 것은 DB 격리와 계약 규칙뿐이다. 나머지는 계약 또는 계획 상태다 |

## P0 도입 정책의 수용시험
| 정책 | 수용 기준 | 증명된 것 | 증명되지 않은 것 |
|---|---|---|---|
| POL-001 / AT-001 | 조직 활성화 시 개인 데이터 비노출 | DB 경계에서 양방향 비노출 (`TestOrganizationDoesNotExposePersonalData`). 개인 tenant 자동 생성 | 설치, API, UI 경로 |
| POL-003 / AT-003 | 저장소 adapter 시험, 파생 인덱스 재구축 | 없음. PostgreSQL만 원본 저장소로 도입했다 | 전부. adapter와 파생 저장소는 이후 phase에서 도입한다 |
| POL-019 / AT-019 | 권한 위조·교차 tenant·secret 전송 거부 | threat model의 사례별 표: DB의 위조 문맥 거부, 교차 tenant 거부, 계약에 credential 필드 없음 | 세션 위조, 역할 상승, Worker 신원, 실제 redaction과 전송 차단 |
| POL-026 / AT-026 | 다중 tenant 접근 테스트, 독립 백업 복원 | DB 계층의 접근 테스트 | 백업 복원 (P1-004) |
| POL-028 / AT-028 | 핵심 모듈의 독립 계약, macOS/Linux 빌드와 smoke | macOS arm64·Linux amd64 빌드, macOS smoke, 계약 3종의 lint·compile | Linux 실행 smoke. 계약을 구현한 모듈이 아직 없다 |
| POL-029 / AT-029 | gate 미충족 시 다음 단계 착수 금지 | task마다 PR과 사람 승인을 거쳤고 P1은 시작하지 않았다 | 자동으로 강제하는 장치는 없다. 절차로 지킨다 |
| POL-030 / AT-030 | 모든 정책 ID가 명세와 검증 케이스에 대응 | validator가 30개 정책의 대응을 확인하고 CI에서 실행된다 | AI 지침 파일의 동기화 검증은 없다 |

## Task 결과
| Task | 내용 | PR | main |
|---|---|---|---|
| P0-001 | 개발 환경·공식 문서 검증, dependency matrix, CLI capability matrix | [#1](https://github.com/heracles-jo/ai-engineering-os/pull/1) | `f552893` |
| P0-002 | Go module과 최소 binary, Next.js scaffold, Makefile, CI | [#2](https://github.com/heracles-jo/ai-engineering-os/pull/2) | `ef0ca1d` |
| P0-003 | tenant schema, RLS, role 분리, 통합 테스트 | [#3](https://github.com/heracles-jo/ai-engineering-os/pull/3) | `084e98f` |
| P0-004 | 계약 검증, typed API schema, bootstrap threat model | [#4](https://github.com/heracles-jo/ai-engineering-os/pull/4) | `19b6285` |

사용자 결정으로 확정된 ADR: ADR-004(dependency matrix), ADR-005(Gemini CLI → Antigravity CLI), ADR-006(ID·tenant 문맥·DB role), ADR-007(계약 도구와 호환성 규칙).

## 이 보고를 위해 다시 실행한 검증
main `19b6285` 상태의 worktree에서 2026-12-19에 실행했다. 로그는 [`full_check_main.txt`](../evidence/P0-GATE/full_check_main.txt).
- `mise exec -- make check` → exit 0 (gofmt, vet, test, build, Linux cross-build, web install·lint·build, validator, contract-check).
- `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container).

## 지금 실제로 있는 것과 없는 것
- 있다: control plane binary(health endpoint 2개), worker binary(실행은 disabled), web scaffold, tenant schema와 RLS, `internal/tenant`, 계약 3종과 그 검사, CI.
- 없다: 인증, 업무 API, Worker 연결, AI runtime 연결, 배포. 실제 AI 호출은 한 번도 하지 않았다.

## 사용자 결정이 필요한 것
1. **P0 gate 승인 여부.** 승인하면 P1 계획(task 분해와 ACTIVE_TASKS 갱신)부터 시작한다.
2. **수용시험 상태를 기록하는 방식.** validator가 모든 케이스를 `NOT_RUN`으로 단언하고 있어 부분 충족이나 통과를 기록할 수 없다. AT-030은 validator가 확인하는 내용과 기준이 같다. 상태 값을 늘리려면 validator와 `evals/CASES.json` 형식을 바꿔야 한다.
3. shell alias `claude --dangerously-skip-permissions`가 프로젝트 정책과 충돌한다(threat model의 열린 위험 1번).

## P1로 넘기는 항목
- 인증 구현, 그리고 OpenAPI의 bearer와 SECURITY 명세의 cookie·CSRF를 하나로 정리.
- tenant 안의 역할 권한(정책 계층), 마지막 owner 제거 방지 (ADR-006 한계).
- migration을 배포에서 적용하는 명령과 `/readyz`의 DB 검사.
- 백업 복원 훈련 (AT-026의 나머지), 감사 기록 hash chain.
- SBOM·취약점·전이 라이선스 스캔, Linux 실행 smoke.
- protobuf Go 코드 생성 plugin 버전, REST 호환성 자동 검사 도입 여부 (ADR-007).
- SOURCE_VALIDATION의 S23, S29 재검증(P1 진입 시).

## 사용자 결정 (2026-12-19)
1. **P0 gate 승인.** P1 계획부터 시작한다 → [P1 계획](../../docs/P1_PLAN.md).
2. **수용시험 상태 값을 확장한다.** validator와 `evals/CASES.json` 형식을 바꾼다 → P0-005, ADR-008 ([PR #6](https://github.com/heracles-jo/ai-engineering-os/pull/6)).
3. **shell alias는 사용자가 직접 제거한다.** 제거되었는지는 아직 확인하지 않았다. 확인되면 threat model의 열린 위험 1번을 닫는다.

## 비용
AI API 0. GitHub Actions는 run당 Linux 2분과 pull request일 때 macOS 1분으로 계산된다. P0 전체 합계는 집계하지 않았다. ROADMAP의 기간 추정은 고치지 않았다.
