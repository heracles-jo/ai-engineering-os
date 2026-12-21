# P1-004E 검증 기록

2026-12-21, Codex, macOS arm64. base `agent/P1-004D-1` / `c6a5392`. AT-008·AT-023은 PARTIAL이다. 실제 두 PC, P2 adapter와 P3 승인·중단 UI는 이 검증 범위 밖이다.

- `mise exec -- scripts/test-integration.sh -run '^TestRevisionFiles$'` 통과. 실제 PostgreSQL 18.7, git과 gitleaks 사용. 개인·공용, 다른 tenant, 다른 구성원, 잘못된 scope와 과거 revision을 검사했다.
- `mise exec -- make contract-check`의 첫 vacuum 검사에서 새 응답 스키마 설명 누락 2건을 발견했다. 보완 후 재검사 성공. `make contract-breaking`은 origin/main 대비 호환성 위반 없음.
- Chromium에서 실제 Git 번들 두 개를 게시했다. SSE로 변경을 읽고 파일 차이 확인, 취소, 다른 탭의 세션 알림, 재확인, 실제 rollbackConfig로 #3 생성과 restoresSeq=1을 확인했다. Worker 충돌 표시는 실제 Worker 목록에 합성한 충돌 보고를 붙여 경로·삭제·해시와 공용 범위 전환을 검사했다. 실제 두 PC 충돌 시험과 구분한다.
- Codex 새 문맥 검토 1차 FAIL. high 1건은 세션 전환 중 옛 확인이 다른 사용자로 실행될 위험이다. 비차단 확인과 서버의 사용자 일치 사전 조건을 추가했다. medium 2건은 페이지 갱신 시 명시적 선택을 보존하고 복원 중 범위 전환을 잠가 수정했다. low 1건은 PC에서 충돌을 해소하는 명령과 파일 덮어쓰기 안내를 수정했다.
- 교차 공급자 리뷰 BLOCKED. Claude Code 사용량 소진과 ADR-020 C7을 따른다. 같은 공급자의 새 문맥 검토는 첫 리뷰어를 대체하지 않는다.
- 2차 PASS(기준 c6a5392 대비 제품 diff, 신규 파일 포함). 이전 4건 모두 닫힘. 새 low 1건은 SSE 재접속으로 확인이 만료될 때 알림을 표시하도록 보완했다. 검토자는 검증을 직접 실행하지 않았다.
- `mise exec -- make check` 통과(웹 74건, Go 테스트와 빌드, Linux 교차 빌드, 계약·문서 검사). `mise exec -- make contract-check contract-breaking test-integration` 통과. `mise exec -- make test-e2e` Chromium 15건 통과. 통합 시험은 최종 세션 확인 보완 이전에 시작했으며 최신 변경은 별도 재검증한다.

## 독립 리뷰 뒤의 보완 (2026-12-21, Claude Code, macOS arm64)

교차 공급자 리뷰가 열렸다: Claude Code(새 문맥)가 `9007a00`의 tree를 읽고 **FAIL**을 냈다. medium 1건(M-1), low 7건(L-1–L-7), high 없음. 보완은 commit `1ac2a8d`다. 아래의 검증은 모두 그 commit의 tree에서 했고, 그 뒤의 commit은 `context/evidence/P1-004E/`만 바꾼다. **이 보완은 아직 다시 리뷰받지 않았다**: 아래는 고친 쪽의 검증이고 독립 리뷰의 통과가 아니다.

| 결함 | 조치 |
|---|---|
| M-1 서명·manifest hash 검증에 test 없음 | 고침. `TestRevisionFilesNeedTheSignature`(모르는 key, 한 bit 바뀐 서명), `TestRevisionFilesNeedTheSignedManifest`(진짜 key로 다시 서명했지만 commit의 manifest와 다른 hash, manifest와 다른 규칙 version). 검사를 하나씩 빼면 각각 그 test가 실패한다 |
| L-1 화면의 보호 조건 넷 | 고침. e2e "a restore is offered against the head to who may publish, and a confirmation does not outlive what it was opened for": 세션 표시(확인란이 열린 채 stream이 다시 시작됨), 게시 권한, head, revision 쌍. 게시 권한이 없는 경우는 서버의 응답을 가는 길에 고쳐 만든다(ADR-023 한계 5) |
| L-2 응답 검사와 handler 경로 | 고침. vitest(이력의 tenant·scope), Go(`TestRevisionFiles`의 200·400·404·503, `TestRollbackExpectsTheSessionsUser`의 맞는 header·틀린 header·header 둘, `TestListConfigScopes`의 `userId`, 저장소 없는 서버의 404) |
| L-3 owner·admin이 구성원의 개인 scope를 못 읽음 | 고침. `TestRevisionFilesOfAMembersOwnScope`(owner, admin, 다른 구성원, 다른 tenant의 owner 모두 404) |
| L-4 keyboard focus | 고침. 열면 확인란으로, 취소·만료면 연 button으로, 요청이 나가면 제목으로. e2e가 본다. 세션 의심으로 닫힐 때는 되돌리지 않는다(ADR-023 한계 4) |
| L-5 검증 실패가 재시도하라는 503 | 고침. 503 `revision_unverified`, `retryable: false`, 감사 `config.unverified`. 화면은 다시 묻지 않는다. status와 schema는 그대로다(ADR-023 결정 6). 저장소 손상으로 git이 실패한 경우는 그대로 503 `unavailable`이다(한계 2) |
| L-6 문서 | 고침. THREAT_MODEL(T-45, 열린 위험 54·58), CONTRACTS, OpenAPI의 두 description, ADR-017 한계 4, ADR-021 결정 6, ADR-023 결정 6·7과 한계 |
| L-7 통합 test의 시점 | 고침. 아래 표의 `make test-integration`이 `1ac2a8d`에서 돈 전체 결과다 |

`context/ACTIVE_TASKS.yaml`, `HANDOFF.md`, `PROJECT_STATUS.md`는 이 보완에서 고치지 않았다(stack의 끝에서 맞춘다): 거기의 `cross_provider_review: BLOCKED`와 test 수는 이 절보다 옛것이다.

### 실행한 명령 (`1ac2a8d`)
| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0. vitest 9 파일 77건, Go test·build·Linux 교차 build, `docs-check`, `contract-check`. Go package 일부는 `(cached)`로 적혔다(같은 입력으로 앞서 통과한 결과) | `check.txt` |
| `AEOS_TEST_OWNER=p1-004e-fix mise exec -- make test-integration` | exit 0. PostgreSQL 18.7 container, `ok` 18 package, FAIL 없음 | `test-integration.txt` |
| `AEOS_TEST_OWNER=p1-004e-fix mise exec -- make test-e2e` | exit 0. Chromium 16 passed | `test-e2e.txt` |
| `mise exec -- make contract-breaking` (origin/main `a6b2c85`, fetch하지 않은 local ref) | exit 0. breaking 없음 | `contract-breaking.txt` |
| `mise exec -- make contract-breaking CONTRACT_BASE=c6a5392`, `…=9007a00` | 둘 다 exit 0. `9007a00`과의 OpenAPI 차이는 description 두 줄이다 | `contract-breaking.txt` |

### 변형 검사
보호 조건을 하나씩 빼고 test를 돌린 뒤 그 파일만 되돌렸다(뺀 줄, 명령, 실패한 줄은 `mutations.txt`). **22개 모두 잡혔다**: Go 통합 4(서명, manifest hash, manifest 형식, 개인 scope의 RLS), Go handler 6, vitest 4, e2e 8. 처음에 build가 깨져 "실패"로 보인 변형 둘(M1, M2)과 하나(H5)는 build되는 꼴로 다시 돌린 결과다.

### 확인하지 못한 것
- 보완에 대한 독립 리뷰.
- CI: push하지 않았다. Linux runner에서의 결과는 없다.
- Chromium 밖의 브라우저, screen reader가 확인란을 읽는 방식.
- 구성원(게시 권한 없음)이 실제로 받는 화면, 실제로 서명이 깨진 revision을 화면이 받는 경우(e2e는 둘 다 응답을 고쳐 만든다. 서버 쪽은 통합 test가 실제 DB에서 본다).
- 감사 기록 쓰기가 실패할 때의 log 경로(`unverified`의 오류 분기)는 test가 없다.
