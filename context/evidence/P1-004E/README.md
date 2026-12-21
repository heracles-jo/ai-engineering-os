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

교차 공급자 리뷰가 열렸다: Claude Code(새 문맥)가 `9007a00`의 tree를 읽고 **FAIL**을 냈다. medium 1건(M-1), low 7건(L-1–L-7), high 없음. 보완은 commit `1ac2a8d`다. 아래의 명령은 그 commit의 tree에서 돌렸고, 그 뒤의 commit(`32c246b`)은 `context/evidence/P1-004E/`만 바꾼다. (바로잡음, 2차 리뷰 N-4: 처음에는 "아래의 검증은 모두 그 commit의 tree에서 했고"라고 적었으나 변형 가운데 go-H1–H6은 `config_test.go`에 한 줄을 더하기 전의 tree에서 돌린 것이어서 줄 번호가 하나씩 어긋났다. 이 절이 가리키는 출력 파일들은 아래 2차 보완에서 `1cdcbef`의 것으로 바뀌었다: 이 절의 것은 commit `32c246b`에 있다.) **이 보완은 아직 다시 리뷰받지 않았다**: 아래는 고친 쪽의 검증이고 독립 리뷰의 통과가 아니다.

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

## 독립 리뷰 2차 뒤의 보완 (2026-12-21, Claude Code, macOS arm64)

보완 `1ac2a8d`(증거 `32c246b`)를 두 reviewer가 읽었다: Codex **FAIL**(medium 2: M-2, M-3. low 4: L-8–L-11), Claude Code(새 문맥) **PASS**(low 4: N-1–N-4). 둘 다 1차의 M-1과 L-1–L-7은 닫혔다고 했다. 이 절의 보완은 commit `1cdcbef`다. 아래의 검증과 변형은 모두 그 commit의 깨끗한 tree(`git status --porcelain`이 빈 상태)에서 돌렸고 출력은 돌린 뒤에 이 directory로 옮겼다(줄 끝의 공백만 지웠다). (3차 보완 뒤: 이 절이 가리키는 `check.txt`, `docs-check.txt`, `contract-breaking.txt`, `test-integration.txt`, `test-e2e.txt`는 아래 3차에서 `20a1b79`의 것으로 바뀌었다. 이 절의 것은 commit `56da446`에 있다. `test-integration-timeout.txt`와 `mutations.txt`는 이 절의 것 그대로다.) **이 보완은 아직 다시 리뷰받지 않았다. push하지 않았고 CI는 돌지 않았다.**

| 결함 | 조치 |
|---|---|
| M-2 / N-1 읽기 요청이 감사 기록을 끝없이 늘린다 | 고침. `config.unverified`는 같은 tenant·scope·순번·검사에 한 번이다: 기록의 transaction 안에서 advisory lock → 있는지 읽기 → 없을 때만 쓰기. 표와 migration은 그대로다(ADR-023 결정 8). `TestARefusalIsRecordedOnce`(24개의 동시 요청, 두 사람의 되풀이, 다른 revision은 새 기록 하나), 기존 두 test의 수(둘 → 하나). 남는 것(찾는 읽기의 비용, 다른 site가 시키는 GET의 첫 기록, 화면이 스스로 다시 묻는 때)은 ADR-023 한계 1과 THREAT_MODEL 58번에 적었다 |
| M-3 / N-2 pack의 자리를 쥔 채 요청의 context로 기록한다 | 고침. 자리와 git은 `signedManifest`가 맡고 기록은 자리를 돌려준 뒤에, 요청의 취소와 떨어진 3초 한도 안에 한다(결정 9). `TestARefusalIsRecordedWithoutAPlaceAmongThePacks`(`LOCK TABLE audit_log IN ACCESS EXCLUSIVE MODE`를 쥔 채 요청 넷: 자리 0개, 다른 tenant의 Worker pack이 1초 안에 나옴, 넷 모두 표가 잠긴 채로 거부를 받음, 기록 0건, 잠금이 풀린 뒤의 거부는 기록됨), `TestARefusalIsRecordedThoughTheReaderLeft` |
| 기록을 쓰지 못하는 분기 (1차에서 test가 없다고 적은 것) | 고침. `TestARefusalThatIsNotRecordedIsARefusal`: 거부는 그대로이고 목록은 없다 |
| L-8 `retryable: false`가 응답에 실제로 있는지 | 고침. `TestRevisionFiles`가 pointer로 읽어 field가 있는지를 본다 |
| L-9 e2e의 요청 수가 stream의 다시 읽기에 흔들린다 | 고침. 세는 동안 stream을 붙잡아 두고(2건), 놓으면 한 번씩 다시 묻는 것(4건)까지 본다 |
| L-10 공개 문서가 "기록된다"고 적었다 | 고침. OpenAPI의 `listRevisionFiles` description과 CONTRACTS: 기록을 시도하고, 한 번이며, 쓰지 못하면 log에 남고 응답은 같다 |
| L-11 기록 실패의 log에 오류의 글이 들어간다 | 고침(이 task가 더한 log). 실패의 종류만 쓴다(`timeout`, `canceled`, `sqlstate_<code>`, `other`). test가 경로와 내용의 표지를 넣은 오류로 본다. git의 stderr가 log에 남는 것은 이 task 전부터 있던 것이고 고치지 않았다: ADR-023 한계 8 |
| N-3 깨진 revision에서도 같은 404인지 | 고침. `TestRevisionFilesOfAMembersOwnScope`가 서명을 한 bit 바꾼 뒤 같은 호출을 두 번씩 더 한다: 넷 모두 404, 두 tenant의 기록 0건, 그 뒤 주인의 거부가 기록 하나 |
| N-4 `mutations.txt`의 handler 변형이 commit된 tree의 것이 아니다 | 고침. 맞다: 1차의 go-H1–H6은 `config_test.go`에 한 줄을 더하기 전에 돌린 것이었고 "모두 그 commit의 tree에서"는 틀린 문장이었다(위 절에 바로잡았다). 이번에는 변형을 전부 `1cdcbef`에서 다시 돌렸고 변형마다 시작할 때 tree가 깨끗한지와 commit을 기록했다. `mutations.txt`는 그 결과로 바꿨다(1차의 것은 `32c246b`에 있다) |

### 실행한 명령 (`1cdcbef`)
| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0. vitest 9 파일 77건, Go test·build·Linux 교차 build, `docs-check`, `contract-check`. Go package 일부는 `(cached)`로 적혔다 | `check.txt` |
| `mise exec -- make docs-check` | exit 0. PASS(정책 30, trace 30, 수용 30) | `docs-check.txt` |
| `mise exec -- make contract-breaking` (origin/main `e996a77`, fetch하지 않은 local ref. 1차 때는 `a6b2c85`였다) | exit 0. breaking 없음 | `contract-breaking.txt` |
| `mise exec -- make contract-breaking CONTRACT_BASE=9007a00`, `…=32c246b` | 둘 다 exit 0. `32c246b`와의 `api/` 차이는 두 줄이다(OpenAPI의 description 하나, CONTRACTS 한 줄) | `contract-breaking.txt` |
| `AEOS_TEST_OWNER=p1-004e-fix mise exec -- make test-integration` (첫 실행) | **exit 2, 실패.** `internal/configrepo`가 `go test`의 package 한도 10분에 걸렸다(601초. 그때 돌던 것은 `TestAWorkerReportsItsChanges`이고 그 앞에 실패한 test는 없다). 나머지 17 package는 `ok`. 그때 이 기계의 load average는 60 안팎이었다(다른 agent들의 실행) | `test-integration-timeout.txt` |
| 같은 명령 (둘째 실행, 같은 commit) | exit 0. PostgreSQL 18.7 container, `ok` 18 package, FAIL 없음. `internal/configrepo`는 400.9초였다(1차 보완 때 286.6초. 이번에 더한 test 넷과 기계의 부하가 섞인 수다: 따로 재지 않았다) | `test-integration.txt` |
| `AEOS_TEST_OWNER=p1-004e-fix mise exec -- make test-e2e` | exit 0. Chromium 16 passed | `test-e2e.txt` |

commit하기 전의 같은 내용의 tree에서도 `make check`(exit 0)와 `make test-e2e`(16 passed)를 한 번씩 돌렸다: 그 출력은 여기에 두지 않았다.

### 변형 검사
보호 조건을 하나씩 빼고 test를 돌린 뒤 그 파일만 되돌렸다(뺀 줄, 명령, commit, 실패한 줄은 `mutations.txt`). **31개 모두 잡혔다**: Go 통합 12, Go handler 7, vitest 4, e2e 8. 1차의 22개를 모두 다시 돌린 것에 이번의 9개를 더한 것이다.

| 변형 | 잡은 test |
|---|---|
| R1 있는지 읽기가 늘 "없다" (한 번이라는 한정을 뺌) | `TestRevisionFilesNeedTheSignature`, `TestRevisionFilesNeedTheSignedManifest`, `TestARefusalIsRecordedOnce` |
| R2 advisory lock을 뺌 | `TestARefusalIsRecordedOnce`(동시 요청 24개 뒤 기록이 여럿). 경합에 달린 변형이다: 한 번 돌렸고 그 한 번에 잡혔다 |
| R3 기록하는 동안 pack의 자리를 쥠 | `TestARefusalIsRecordedWithoutAPlaceAmongThePacks`(자리 4개가 쥐여 있고 다른 tenant의 pack이 한도를 넘김) |
| R4 기록에 자체 한도가 없음 | 같은 test(13초 뒤에도 답이 없음) |
| R5 기록을 요청의 context로 | `TestARefusalIsRecordedThoughTheReaderLeft`(기록 0건) |
| R6 log에 오류의 글 | `TestARefusalThatIsNotRecordedIsARefusal`(여덟 경우), `…WithoutAPlaceAmongThePacks` |
| R7 기록하지 못하면 거부하지 않음 | `TestARefusalThatIsNotRecordedIsARefusal`, `…WithoutAPlaceAmongThePacks` |
| R8 SQLSTATE의 꼴을 보지 않음 | `TestARefusalThatIsNotRecordedIsARefusal`(code 자리에 경로가 든 오류) |
| H7 `retryable`에 `omitempty` | `TestRevisionFiles`(`config_test.go:718`) |
| M4 개인 scope의 RLS (1차의 것) | 이번에 더한 깨진 revision의 단언(404, 기록 0건)도 함께 실패한다 |

- M4는 `db/migrations/00006_config_revisions.sql`의 한 줄을 실행하는 동안만 바꾼다. 끝나면 사본과 byte 단위로 견줘 되돌렸고 `git status`는 비어 있다. 처음 시도는 적용되지 않았다(바꿀 글이 파일에 두 번 있었다): 앞 두 줄을 붙여 다시 돌렸다.
- M2(manifest hash를 보지 않음)의 출력에 있는 "0 sessions wait for a lock"은 그 변형의 결과다(거부가 없으니 기록까지 가는 요청이 없다).
- L-9에는 변형이 없다. 고친 test가 reviewer의 재현을 스스로 한다: stream을 놓으면 요청 수가 2에서 4가 되는 것을 본다(전의 단언 `[2, 2]`가 그 순서에서 깨진다는 뜻이다).

### 확인하지 못한 것
- 이 보완에 대한 독립 리뷰.
- CI: push하지 않았다. Linux runner에서의 결과는 없다.
- `internal/configrepo`의 통합 test가 부하가 큰 기계에서 package 한도 10분을 넘길 수 있다(위의 첫 실행). 한도와 실행 script는 검증 target이라 고치지 않았다.
- 같은 기록을 찾는 읽기가 감사 기록이 많은 tenant에서 얼마나 걸리는지(ADR-023 한계 1). 3초 한도를 넘긴 뒤 DB 쪽 session이 어떻게 끝나는지는 따로 보지 않았다: test가 본 것은 잠금이 풀린 뒤 기록이 0건이라는 것이다.
- control plane이 둘 이상의 process일 때의 한 번(lock과 읽기는 DB에 있으므로 같으리라고 보지만 test는 한 process다).
- 실제 브라우저에서 다른 site의 link로 이 GET에 cookie가 실리는지.
- Chromium 밖의 브라우저, screen reader.
- 구성원(게시 권한 없음)이 실제로 받는 화면, 실제로 서명이 깨진 revision을 화면이 받는 경우(e2e는 둘 다 응답을 고쳐 만든다).

## 독립 리뷰 3차 뒤의 보완 (2026-12-21, Claude Code, macOS arm64)

2차 보완(`1cdcbef`, 증거 `56da446`)을 두 reviewer가 읽었다: Codex **FAIL**(medium 1: M-4. low 4: L-12, L-13, 그리고 L-9·L-11의 남은 부분), Claude Code(새 문맥, 작성자와 같은 공급자) **PASS**(결함 없음, 관찰 넷). 이 절의 보완은 commit `20a1b79`다. 아래의 명령과 변형은 그 commit의 깨끗한 tree(`git status --porcelain`이 빈 상태)에서 돌렸고 출력은 돌린 뒤에 이 directory로 옮겼다(줄 끝의 공백만 지웠다). **이 절은 작성자가 한 일의 기록이다: reviewer는 `20a1b79`를 아직 보지 않았고, 아래의 "조치"는 어느 결함도 닫지 않는다. push하지 않았고 CI는 돌지 않았다.**

| 결함·관찰 | 조치 |
|---|---|
| Codex M-4 자리의 test가 CPU 4개인 기계에서 DB pool을 다 쓴다 | 재현했다: fixture의 pool을 4로 고정하면 `56da446`의 그 test가 `:377`에서 실패한다("the pack of another tenant's Worker meanwhile: context deadline exceeded"). 고친 것: test가 자기 pool을 만든다(자리 수 + 2, 명시한 크기). 자리의 단언(`len(packs) == 0`)과 다른 tenant의 Worker 요청은 그대로이고, 그 둘을 보는 동안은 기록이 표가 풀릴 때까지 기다리게 해서(`Service.unverifiedWait`. 제품은 늘 3초) 기계의 빠르기에 기대지 않는다. 3초 한도는 같은 test의 뒷부분이 따로 본다. pool을 4로 고정한 채 고친 test가 통과한다. 둘 다 `m4-pool-of-four.txt`. 제품에서 기록이 DB pool을 같이 쓴다는 것은 ADR-023 한계 9에 적었다(제품의 pool 설정은 바꾸지 않았다) |
| Codex L-12 한 번이 READ COMMITTED에 기댄다 | 기록의 transaction이 자기 격리 수준을 읽고(있는지 읽는 문장과 같은 문장) read committed가 아니면 쓰지 않고 log에 `reason=isolation`을 남긴다. `internal/tenant`는 고치지 않았다. test: `TestARefusalThatIsNotRecordedIsARefusal`의 repeatable read 경우. 전제와 버린 대안은 ADR-023 결정 8 |
| Codex L-13 "처음 읽은 사람" | 문장을 고쳤다: actor는 "기록을 처음으로 쓰는 데 성공한 요청의 사람"이다(code의 주석, ADR-023 결정 8과 한계 1, THREAT_MODEL 58번). 구현은 그대로다 |
| Codex L-9의 남은 부분 (둘째 고정 수) | e2e가 stream을 놓은 뒤에는 수를 고정해 세지 않는다(4건 이상, 경로 둘). 재시도를 재는 것은 stream을 붙잡아 둔 앞 구간 하나다 |
| Codex L-11의 남은 부분 (git stderr의 log) | 고치지 않았다. 이 PR 전부터 있던 것이고 ADR-023 한계 8에 적혀 있다 |
| Codex의 `git diff --check 9007a00..56da446` 실패 (`mutations.txt` 끝의 빈 줄) | 그 빈 줄을 지웠다. `git diff --check 9007a00`은 이제 아무것도 내지 않는다 |
| Claude 관찰 1 찾는 읽기의 비용 | reviewer가 잰 수(100만 건에서 180–250ms 등)를 출처와 함께 ADR-023 한계 1에 적었다. 내가 다시 재지 않았다. 색인은 넣지 않았다(migration) |
| Claude 관찰 2 통합 test의 기본 한도 10분 | 고치지 않았다(한도와 script는 검증 target이다). 이번에는 CI와 같은 `GOFLAGS='-count=1 -timeout=20m'`으로 돌렸다: `internal/configrepo` 504.8초 |
| Claude 관찰 3 자리의 test가 시간에 기댄다 | M-4의 고침에 들어 있다(2.5초와 1초의 창을 없앴다) |
| Claude 관찰 4 `context/ACTIVE_TASKS.yaml` | 고치지 않았다(이 보완의 범위 밖: stack의 끝에서 맞춘다). 수정 commit(`1ac2a8d`, `32c246b`, `1cdcbef`, `56da446`, `20a1b79`와 이 증거 commit)은 Claude Code가 썼다는 것도 거기에 적혀야 한다 |

### 실행한 명령 (`20a1b79`)
| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0. vitest 9 파일 77건, Go test·build, `docs-check`, `contract-check` | `check.txt` |
| `mise exec -- make docs-check` | exit 0. PASS | `docs-check.txt` |
| `mise exec -- make contract-breaking` (origin/main `e996a77`, fetch하지 않은 local ref), `… CONTRACT_BASE=9007a00`, `…=56da446` | 셋 다 exit 0. 이번 보완은 `api/` 아래를 바꾸지 않았다 | `contract-breaking.txt` |
| `GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-004e-fix mise exec -- make test-integration` (`.github/workflows/ci.yml`의 `GOFLAGS`와 같다. local의 기본 한도 10분으로는 돌리지 않았다) | exit 0. `ok` 18 package, FAIL 없음. `internal/configrepo` 504.8초(load average 52 안팎) | `test-integration.txt` |
| `AEOS_TEST_OWNER=p1-004e-fix mise exec -- make test-e2e` | exit 0. Chromium 16 passed | `test-e2e.txt` |
| fixture의 pool을 4로 고정하고 `scripts/test-integration.sh -v -run '^TestARefusalIsRecordedWithoutAPlaceAmongThePacks$'` (`56da446`) | exit 1. `:377`에서 실패(M-4의 재현) | `m4-pool-of-four.txt` |
| fixture의 pool을 4로 고정하고 `scripts/test-integration.sh -v -run '^(TestRevisionFiles.*\|TestARefusalIsRecorded.*\|TestARefusalThatIsNotRecordedIsARefusal)$'` (`20a1b79`) | exit 0. 여덟 모두 PASS | `m4-pool-of-four.txt` |

pool을 4로 고정한 것은 `internal/testdb/testdb.go`의 한 줄(연결 문자열에 `pool_max_conns=4`)을 실행하는 동안만 바꾼 것이다. 끝나면 사본과 byte 단위로 견줘 되돌렸다. 이 PC는 CPU가 10개여서 다른 방법으로는 그 조건을 만들 수 없었다. **CPU가 실제로 4개인 기계(Linux runner)에서는 돌리지 않았다.**

### 변형 검사
이번에 code나 test가 바뀐 것만 `20a1b79`에서 다시 돌렸다: Go 통합 13개(M1–M4, R1–R8과 새 R9)와 e2e 하나(E8). **14개 모두 잡혔다**(`mutations-3.txt`). 나머지 18개(handler H1–H7, vitest W1a·W1b·W2·W3, e2e E1–E7)는 `mutations.txt`에 `1cdcbef`에서 돌린 것 그대로 있고 **`20a1b79`에서는 다시 돌리지 않았다**: 이번 보완은 그 code와 그 단언을 바꾸지 않았다(E1–E7이 실패하는 줄은 e2e에서 이번에 바뀐 곳보다 앞이다).

- R9(격리 수준을 보지 않음)는 `TestARefusalThatIsNotRecordedIsARefusal`이 잡는다(repeatable read에서 기록 2건이 쓰이고 log에 `reason=isolation`이 없다).
- R3(기록하는 동안 자리를 쥠)은 고친 test에서도 두 단언 모두에서 잡힌다(자리 4개, 다른 tenant의 pack이 한도를 넘김). R4(한도 없음)는 뒷부분에서(33초 뒤에도 답이 없음). R1·R2는 이제 그 test에서도 잡힌다(기다리던 넷이 기록을 여럿 남김).
- **E8의 첫 실행은 세지 않았다.** 변형이 겨눈 test(12번)에 가기 전에 다른 test(6번 "what happened while the connection was cut…", `console.spec.ts:346`)가 실패했다. 같은 변형을 다시 돌린 둘째 실행은 1–11번이 통과하고 12번의 `:1037`에서 실패했다(기록된 것은 이것이다). 6번이 왜 실패했는지는 확인하지 못했다: 이 PR이 고친 test가 아니고, 변형 없는 전체 e2e는 같은 commit에서 16건 통과했다. load average는 55 안팎이었다.
- M4는 2차와 같이 `db/migrations/00006_config_revisions.sql`의 한 줄을 실행하는 동안만 바꾸고 되돌렸다.

### 확인하지 못한 것
- 이 보완에 대한 독립 리뷰.
- CI: push하지 않았다. Linux runner(기록상 CPU 4개)에서 이 test들이 통과하는지, job 한도 45분 안에 드는지는 보지 않았다. `internal/configrepo`는 이 PC에서 504.8초였고 새 문맥 reviewer의 기록으로는 `9007a00`의 CI에서 646.7초였다(그 뒤에 통합 test 여덟이 더해졌다).
- local의 기본 한도(10분)로 `make test-integration`이 통과하는지: 이번에는 그 한도로 돌리지 않았다. 2차에서 한 번 넘겼다(`test-integration-timeout.txt`).
- e2e 6번 test의 한 번의 실패(위)의 원인.
- 찾는 읽기의 비용을 내가 다시 재지 않았다(ADR-023 한계 1의 수는 reviewer의 것이다).
- REPEATABLE READ가 role이나 DB의 기본값인 실제 설정(`default_transaction_isolation`): test는 transaction을 그 격리로 시작하는 것으로 대신했다.
- control plane이 둘 이상의 process일 때의 한 번, 실제 브라우저의 cross-site 이동, Chromium 밖의 브라우저, screen reader, 구성원이 실제로 받는 화면(2차와 같다).
