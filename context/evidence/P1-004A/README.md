# P1-004A 증거

- Task: P1-004A Event 저장과 SSE 재생 (`GET /v1/events`) · 결정: [ADR-019](../../../docs/adr/ADR-019.md) (제안, 승인 필요) · 날짜: 2026-12-20
- 환경: macOS arm64, Go 1.27.5, PostgreSQL 18.7 (digest 고정 container), gitleaks 8.30.1, buf 1.76.0, oasdiff(`make contract-breaking`이 돌린다), curl(smoke의 브라우저 역할).
- 구현과 아래의 검증은 같은 세션이 했다. 독립 리뷰는 따로 둘이 했다(아래 "독립 리뷰"): 그 둘의 결과만 독립 검증이다.
- 이 directory의 출력에는 passphrase, 세션 cookie, private key, DB password, 등록 code가 없다. smoke 출력은 UUID·trace id·시각·port를 가렸다. smoke script와 변형 검사 script는 저장소에 넣지 않았다(smoke script는 실행할 때 passphrase를 만든다. 단계는 아래에 적었다).
- **브라우저로 확인한 것이 아니다.** stream을 읽은 것은 Go의 HTTP client와 curl이다. 실제 EventSource의 재접속은 P1-004D의 Playwright test가 본다. 그래서 AT-023은 `PARTIAL`이다.

## 수용 기준과 증거
수용 기준(ACTIVE_TASKS): "Worker와 설정의 상태 변경이 event로 남고 그 tenant의 구독자에게 SSE로 간다, Last-Event-ID로 끊긴 사이의 event를 재생, 재생할 수 없으면 resync 지시, 다른 tenant의 event는 가지 않는다. 화면은 P1-004D".

| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| Worker의 상태 변경이 event로 남는다 | `TestWorkerEventsAreTold`(등록·접속·끊김·폐기가 한 번씩, 주인과 관리자에게, 다른 구성원에게는 아니다; 같은 key의 재요청은 다시 쓰지 않는다; heartbeat는 쓰지 않는다), `TestACertificateWritesOnlyItsWorkersConnection`. smoke 3·4·5번(실제 Worker binary의 등록·접속·정지·폐기) | service + DB, binary |
| 설정의 상태 변경이 event로 남는다 | `TestPublicationsAreTold`(게시·rollback·Worker의 게시: 공용 scope는 모든 구성원, 개인 scope는 주인만; 감사 기록과 같은 수), `TestWhatAWorkerReportsIsTold`(적용·실패·충돌·충돌 해소가 바뀔 때만; 경로와 hash는 어느 event에도 없다) | service + DB |
| 그 tenant의 구독자에게 SSE로 간다 | `TestEventsOverHTTP`(실제 DB, 실제 로그인, 실제 `LISTEN`: keepalive가 한 시간인 서버에서 event가 commit과 함께 온다), `TestTheHubHearsWhatCommits`, `TestAStreamStartsFromNow`, `TestTheHubTellsTheReadersOfATenant`. smoke 3번 | API + DB, binary |
| `Last-Event-ID`로 끊긴 사이의 event를 재생 | `TestEventsOverHTTP`(끊긴 사이의 둘을 순서대로, 그 뒤로 live), `TestAStreamReplaysWhatWasMissed`, `TestEventsAreNumberedPerTenant`, `TestConcurrentEventsLeaveNoGap`(동시에 쓴 event의 번호에 빈 곳과 겹침이 없다). smoke 5번 | API + DB, binary |
| 재생할 수 없으면 resync | `TestAStreamThatCannotResumeSaysResync`(모양이 틀린 자리, head보다 큰 자리, 다른 tenant의 자리, 버려진 자리), `TestAStreamThatFallsBehindSaysResync`, `TestOnlyTheNewestEventsAreKept`(1000개와 floor), `TestCursorIDs`. smoke 6번 | API, DB, binary |
| 다른 tenant의 event는 가지 않는다 (T-16) | `TestWhoIsToldOfAnEvent`(RLS: 다른 tenant, 남의 개인 event; Go: 관리자용), `TestTheDatabaseGuardsEvents`(application role은 번호·id·시각을 정하지 못하고 고치거나 지우지 못한다; 소유자도 RLS 아래; 설정을 켜도 얻는 것이 없다), `TestEventsOverHTTP`(다른 tenant의 stream은 조용하다; 다른 tenant의 자리를 대도 event가 오지 않는다; member에게 남의 Worker event가 오지 않는다, 나중에 재생을 청해도), `TestWhatARoleMayBeToldIsDecidedFromTheSession`, `TestRolesAndTablesAreHardened`(세 표 모두 FORCE) | DB, API + DB |
| stream과 세션 (ADR-019 결정 7, T-41) | `TestCheckDoesNotUseTheSession`, `TestAStreamDoesNotUseItsSession`, `TestAStreamEndsWithItsSession`, `TestEventsOverHTTP`(idle 직전의 세션이 stream으로 연장되지 않는다; idle·로그아웃·tenant 전환·구성원 제거에 stream이 닫힌다), `TestEventsNeedASession`. smoke 2·9번 | identity + DB, API |
| 오래 사는 응답과 한도 (결정 8) | `TestAStreamOutlivesTheLimitsOfTheServer`, `TestStreamsAreBounded`, `TestClosingTheHubEndsEveryStream`, `TestAStreamEndsWhenTheStoreFails`, `TestTheListenerKeepsTrying`. smoke 4번(36초 뒤에도 열려 있고 event가 온다), 7번(`LISTEN` 연결을 끊어도 다시 잇는다), 8번(9번째 stream은 429), 10번(SIGTERM에 바로 끝난다) | API, binary |
| 독립 리뷰에서 더한 것 (번호의 이름, 세션 확인의 때, 멈춤) | `TestTheRunOfNumbersHasAName`, `TestWithoutANameNoPlaceIsTold`, `TestAStreamThatIsHiddenIsNotARunThatEnded`, `TestABusyStreamEndsWithItsSession`, `TestWhatWasReadForARoleThatWasLostIsNotSent`, `TestTheFirstEventsAreNotSentOnTheLookThatLetTheStreamIn`, `TestAStreamThatWasSlowToOpenIsNotOpenedOnAnOldLook`, `TestAnIdleStreamLooksAgainAKeepaliveAfterTheLookThatLetItIn`, `TestLooksAreAKeepaliveApartFromWhenTheyBegan`, `TestAStreamThatOpensQuicklyLooksAtItsSessionOnce`, `TestALookAfterAReadIsFollowedByAKeepalive`, `TestAReaderThatDoesNotReadIsCutOff`, `TestClosingTheHubEndsAStreamThatWaitsOnTheStore`, `TestClosingTheHubEndsAStreamThatWaitsOnItsReader`, `TestAStreamLimitsItsLooksAtTheStore`. smoke 6·6b·10b번 | API, DB, binary |
| 계약 | `TestOpenAPIEvents`, `TestEventEnvelopeSchema`, `TestRoutesMatchTheContract`, `TestEveryTypeIsInTheContract`, `TestAnEnvelopeMatchesTheContract`, 통합 test의 `eventstest.Valid`(실제로 쓰인 event를 type별 schema로 검사) | 계약 |

## 실행한 명령과 결과
제품 code의 commit은 `199bfac`이다(main `ffd1b29` 위의 여섯 번째 commit). 아래의 결과는 모두 그 commit에서 얻었다. 그 뒤의 commit은 이 기록과 상태 문서(`context/`, `docs/TRACEABILITY.csv`, `evals/CASES.json`), 그리고 6차 리뷰의 low로 고친 문서의 표현과 단위 test 하나(`TestALookAfterAReadIsFollowedByAKeepalive`)만 바꾼다. 제품 code는 `199bfac` 그대로다. `make check`는 마지막 commit의 내용에서, commit하기 직전에 다시 돌렸다(단위 test를 포함한다. 그래서 출력에 찍힌 build의 이름은 그 앞 commit의 것이다).

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0. 기록 검사: 30 정책 / 30 trace 행 / 30 수용 사례, 21 NOT_RUN · 8 PARTIAL · 1 PASSED (이 기록을 더한 뒤. 그 전의 `199bfac`에서는 22 · 7 · 1) | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0. PostgreSQL 18.7 container, package 17개 `ok` | [test_integration_local.txt](test_integration_local.txt) |
| 같은 통합 test를 `TZ=Asia/Seoul`과 `-race`로 (`go test -race -tags integration ./...`, 일회용 PostgreSQL container) | exit 0. package 18개 `ok`, race 없음 | [race_integration_local.txt](race_integration_local.txt) |
| `mise exec -- make contract-breaking` | exit 0. "No breaking changes" (OpenAPI와 protobuf, main 대비) | [contract_breaking_local.txt](contract_breaking_local.txt) |
| `mise exec -- make build` | exit 0 | — |
| 실제 binary smoke (아래) | exit 0, `SMOKE PASSED` | [smoke_local.txt](smoke_local.txt) |
| `gitleaks git --log-opts="origin/main..HEAD"` (commit 6개), `gitleaks dir context/evidence/P1-004A` | 둘 다 no leaks | — |
| 변형 검사, database 없이: 보호 조건을 하나씩 빼거나 뒤집은 code에서 해당 test를 돌린다 | 40건 모두 검출. 전체 실행에서는 38건이었고 2건은 변형 script의 글이 낡아 변형이 만들어지지 않았다: 글을 고쳐 그 둘을 다시 돌렸다 | [mutation_check.txt](mutation_check.txt) |
| 변형 검사, database 쪽 (migration과 통합 test) | 36건 모두 검출 | [mutation_check_db.txt](mutation_check_db.txt) |
| CI (GitHub Actions) | PR에 적는다 | — |

### smoke의 단계 ([smoke_local.txt](smoke_local.txt))
실제 `controlplane`·`worker` binary, PostgreSQL 18.7 container, 브라우저 역할은 curl(`-N`). 모두 임시 directory 안에서 했다.
1. DB와 역할(소유자, application), migration 10까지, CA·gateway 인증서·서명 key. 세 event 표(`events`, `event_streams`, `event_epoch`)가 `FORCE`인지 본다.
2. cookie 없이 401. 첫 identity로 stream을 열면 `ready`와 header(`text/event-stream`, `no-store`, `X-Accel-Buffering: no`).
3. 실제 Worker를 등록하고 띄우고 멈춘다: `worker.enrolled`·`worker.connected`·`worker.disconnected`가 그 stream에 온다.
4. 36초를 기다린다(`ReadTimeout` 15초, `WriteTimeout` 30초를 넘는다): stream이 열려 있고 keepalive가 왔다. 폐기하면 `worker.revoked`가 같은 stream에 온다. 같은 key로 다시 폐기해도 event는 하나다.
5. stream을 끊고, 두 번째 Worker를 등록해 띄운 뒤, 마지막 자리로 다시 붙는다: `ready`(`resumed: true`)와 놓친 둘이 순서대로 온다. DB의 event 목록과 같다.
6. 재생할 수 없는 자리: head보다 큰 자리, 다른 run의 이름을 단 자리(순번이 0이어도), 이름이 없는 옛 모양(`<tenant>:1`, `<tenant>::1`, `<tenant>::0`), 숫자의 다른 표기, 모양이 틀린 자리는 `unknown`, 다른 tenant의 자리는 `scope`. event는 0개. 첫 event 전의 자리(`<tenant>:<이름>:0`)에서는 전부 재생된다.
6b. 복구 runbook의 문장으로 run의 이름을 새로 만든다(표의 소유자로): 열린 stream이 `resync gap`을 받고, 옛 자리로 다시 붙으면 `resync unknown`이다. 번호는 이어진다.
7. DB에서 `LISTEN` 연결을 끊는다: 서버가 경고를 남기고 1초마다 다시 잇기를 시도한다. 이 실행에서는 2초 뒤에 다시 들었다. 그 뒤의 event가 열린 stream에 온다.
8. 한 사람의 stream 8개 뒤 9번째는 429 `too_many_streams`(`Retry-After: 5`). 닫으면 다시 받는다.
9. stream이 열려 있던 세션의 `last_seen_at`이 갱신되지 않았다. 로그아웃하면 서버가 stream을 닫는다(15초 안). 옛 cookie의 새 stream은 401.
10. stream이 열린 채 SIGTERM: 서버가 바로 끝나고(exit 0) stream이 닫힌다.
10b. 소유자가 `sessions` 표를 잠근 채 stream 요청 하나와 body가 있는 `POST /v1/auth/logout` 하나를 보내면 둘 다 세션 확인에서 database를 기다린다. 그 상태에서 SIGTERM: 서버는 10초(요청이 끝나기를 기다리는 한도) 뒤 두 요청을 끊는다(서버 log [smoke_local_shutdown_log.txt](smoke_local_shutdown_log.txt): 두 요청이 10.5초 만에 503, `context canceled`). process는 두 번 돌려 SIGTERM에서 15초 뒤(이 출력)와 10초 뒤(두 번째 실행, [smoke_local_2.txt](smoke_local_2.txt))에 끝났다. 5초의 차이가 어디서 나는지는 재지 않았다(요청을 끊은 뒤 남는 일은 database 연결을 닫는 것이다): ADR-019 한계 19에 적었다. exit 1, `shutdown` 오류. 세 번째 리뷰 뒤의 수정 전 binary(`4c06c91`)는 같은 단계에서 40초 뒤에도 끝나지 않았다([smoke_before_shutdown_fix.txt](smoke_before_shutdown_fix.txt). body를 읽기 전인 POST가 남았다: ADR-019 결정 8).
11. 서버 log: WARN 1(7번의 것), ERROR 2(10b에서 끊긴 두 요청의 `request failed`). 출력 파일에 passphrase·DB password 없음.

## 독립 리뷰
두 reviewer가 일곱 round를 읽었다: **Codex CLI**(`codex exec -s read-only`, model `gpt-6.2-sol`)와 **새 문맥의 Claude reviewer**(이 대화를 보지 않은 agent. 저장소와 지시문을 받았다. reviewer는 자기 환경이 작업 방식에 관한 짧은 memory 색인도 읽어 들였고 판정에는 쓰이지 않았다고 6차에 적었다). 둘 다 읽기만 했다. 구현한 세션은 판정하지 않았다(ADR-018 결정 3).

**commit의 이름.** reviewer들은 main 위로 옮기기 전의 commit을 읽었다(그때의 밑은 옛 OPS-002 commit `ac5f9d1`이었다). PR #20이 merge된 뒤 branch를 main `ffd1b29` 위로 옮겼다. 올린 적이 없는 branch여서 force push가 아니다. `git range-diff`는 여섯 commit 모두 `=`(patch가 같다)였고, 옮기기 전과 뒤의 tree의 차이는 `ac5f9d1`과 main의 차이와 같았다. 보고서와 ADR-019의 "독립 리뷰에서 고친 것"에 나오는 이름은 옮기기 전의 것이다.

| 옮기기 전 | 옮긴 뒤 | 무엇 |
|---|---|---|
| `5250f94` | `43ea21a` | 처음 구현 |
| `b49fc84` | `492789b` | 1차 리뷰의 수정 |
| `4c06c91` | `3d32661` | 2차 리뷰의 수정 |
| `c2221ee` | `c5a2ab1` | 3차 리뷰의 수정 |
| `2027ca0` | `aa58f8d` | 4차 리뷰의 수정 |
| `3afd598` | `199bfac` | 5차 리뷰의 low 수정 |

| round | 읽은 것 | Codex CLI | Claude reviewer | 보고서 |
|---|---|---|---|---|
| 1 | `5250f94` (전체) | high 1, medium 6, low 3 | high·medium 없음, low 10 | [codex](codex_review_1.md), [claude](claude_review_1.md) |
| 2 | `5250f94..b49fc84` | medium 3, low 2 | high·medium 없음, low 5와 문서 4 | [codex](codex_review_2.md), [claude](claude_review_2.md) |
| 3 | `b49fc84..4c06c91` | medium 1 | medium 1 (같은 결함. test로 재현) | [codex](codex_review_3.md), [claude](claude_review_3.md) |
| 4 | `4c06c91..c2221ee` | medium 1 | high·medium 없음 (low) | [codex](codex_review_4.md), [claude](claude_review_4.md) |
| 5 | `c2221ee..2027ca0` | **high·medium 없음** (low) | **high·medium 없음** (low) | [codex](codex_review_5.md), [claude](claude_review_5.md) |
| 6 | 옮긴 뒤의 branch: 옮김, `aa58f8d..199bfac`(5차의 low 수정), `199bfac..9d8e276`(이 기록) | **high·medium 없음**. 옮긴 patch 여섯이 같다. 기록은 두 곳이 정확하지 않다(low) | **high·medium 없음**. 옮긴 patch 여섯이 같다. 기록은 두 곳이 정확하지 않다(low) | [codex](codex_review_6.md), [claude](claude_review_6.md) |
| 7 | `9d8e276..d6d184d` (6차의 기록 수정, test 하나, 문서의 표현) | **high·medium 없음**. 제품 code는 바뀌지 않았다. 기록은 한 곳이 정확하지 않다(low) | **high·medium 없음**. 제품 code는 바뀌지 않았다. 기록은 한 곳이 정확하지 않다(low) | [codex](codex_review_7.md), [claude](claude_review_7.md) |

- **지적 하나하나의 처리**는 다음 round의 보고서 A절에 그 reviewer가 직접 판정해 적었다(해결, 부분 해결, 한계로 기록, 미해결). 구현한 쪽의 요약은 [ADR-019](../../../docs/adr/ADR-019.md)의 "독립 리뷰에서 고친 것"이다.
- **1차의 high**(Codex): 밀린 것을 쉬지 않고 받는 stream은 세션이 끝난 뒤에도 계속 받았다. 2차와 3차에 부분 해결, 4차에 해결로 판정되었다(읽은 뒤, 보내기 전에 세션을 본다. 시작할 때의 나머지는 5차에 해결).
- **medium의 흐름**(모두 같은 줄기다: 세션 확인이 얼마나 낡았을 때 보내는가): 2차 "읽는 동안 낡은 확인으로 보내는 batch" → 3차 "여는 확인의 나이를 보내기 시작한 때부터 센다" → 4차 "첫 message와 한가한 stream의 첫 확인". 5차에 둘 다 해결로 판정했다. 그 밖의 medium(멈출 때 database를 기다리는 요청, event가 없던 tenant의 자리, 폐기와 접속의 순서, 첫 보고 둘의 순서, migration을 내렸다 올린 뒤의 옛 자리, Worker가 고른 글이 event에 실리는 것)은 2·3차에 해결로 판정되었다. 알림이 tenant id와 때를 database의 다른 login에게 보인다는 medium은 고치지 않았다: 배포의 전제(다른 login이 접속하지 못한다)로 두고 ADR-019 한계 12와 "승인받는 것"에 적었다. Codex는 2차에 "문서화한 한계로 방어 가능, database 접근 경계가 조건"이라고 판정했고 5차에도 그 조건을 확인하지 못했다고 적었다.
- **4차에 Claude reviewer가 놓친 것**: Codex의 4차 medium 중 "한가한 stream의 첫 확인이 늦다"를 Claude reviewer는 내지 않고 통과로 판정했다. 5차 보고서에 스스로 "놓친 medium"이라고 적었다. 두 reviewer를 쓰는 까닭이 이것이다.
- **5차의 low**: 둘이 같이 낸 것은 4차의 수정이 만든 것이다(읽기 뒤의 확인이 그 주기의 keepalive를 없앤다). `199bfac`에서 고쳤다.
- **6차**: 두 reviewer가 옮긴 뒤의 branch, 5차의 low 수정, 이 기록의 첫 판을 읽었다. 둘 다 high·medium 없음이고, 옮긴 patch가 읽었던 것과 같다고 확인했다. 기록에서 정확하지 않다고 한 것(모두 low)과 고친 것:
  - 1차의 high가 "3차에 해결"이라고 적었다. 3차는 부분 해결이었고 해결은 4차다(Claude reviewer). 고쳤다.
  - smoke 7번을 "1초 뒤 다시 듣는다"고 적었다. 출력은 2초다(Codex). 고쳤다.
  - 10b의 값 셋(두 요청의 503, 두 번째 실행의 10초, 고치기 전 binary의 40초)에 출력이 없었다(둘 다). 출력 셋을 이 directory에 더했다.
  - "두 표 모두 FORCE"(셋이다), reviewer가 받은 것의 서술, `docs/P1_PLAN.md`의 "리뷰를 마치고", HANDOFF의 "15초 안에"(Claude reviewer). 고쳤다.
  - 그 밖의 low: 새 test 하나가 여는 데 300 ms 넘게 걸리면 실패할 수 있다(둘 다. 고쳤다: 읽기 뒤의 확인 다음 것을 붙든다), ADR-019 결정 8의 "`ready`까지"(Codex. 고쳤다), keepalive가 "15초마다"라는 계약의 말(Codex: 읽기가 느리면 더 늦다. "15초쯤마다"로 고쳤다). 고치지 않고 ADR-019에 적은 것: 서버가 멈추는 순간 keepalive 하나가 더 나갈 수 있다, 한가한 stream의 test는 750 ms의 여유에 기댄다.
- **7차**: 두 reviewer가 그 수정(`d6d184d`)을 읽었다. 둘 다 high·medium 없음이고, 제품 code가 바뀌지 않았다는 것과 6차에 지적한 기록이 모두 고쳐졌다는 것을 확인했다. 둘이 같이 찾은 것 하나(low): **그 commit이 `smoke_local.txt`를 빈 파일로 만들었다.** 줄 끝의 공백 하나를 지우려던 script가 파일을 읽기 전에 비웠다(구현한 쪽의 잘못이다). 그 앞 commit(`9d8e276`)의 내용을 줄 끝 공백만 지워 되돌렸다. Claude reviewer는 고친 test를 120개 동시에 race로 돌렸고, 그와 따로 느리게 열리는 경우를 돌려 보았으며(7차에는 race 없이 두 번), keepalive를 빼면 그 test가 실패한다는 것을 확인했다.
- 이 복구는 같은 두 reviewer가 다시 읽는다. 그 마지막 확인은 PR에 적는다(이 파일을 읽은 판정을 이 파일에 적을 수는 없다).

**절차에서 어긋난 것** (구현한 쪽의 잘못이다):
1. 3차에 Claude reviewer가 읽는 동안 worktree를 고쳤다. reviewer는 그것을 알아채고 commit을 따로 꺼내(`git archive`) 판정했다. 그 뒤로는 commit한 다음 두 보고서가 올 때까지 worktree를 건드리지 않았다.
2. 4차 지시문에 "고친 binary는 SIGTERM 10초 뒤에 끝난다"고 적었는데, 그때는 재지 않은 값이었다. 두 reviewer 모두 smoke를 확인하지 못했다고 적었다. 나중에 잰 값은 위 10b의 것이다(요청은 10초에 끊기고 process는 10초에서 15초 사이에 끝났다).
3. reviewer에게 준 지시문은 구현한 쪽이 썼다. "저자의 주장이니 code로 확인하라"고 적었지만, 무엇을 보라고 했는지는 지시문이 정했다.

**두 reviewer가 확인하지 못한 것**: Codex는 sandbox에서 Go의 build directory를 만들지 못해 build와 test를 돌리지 못했다(읽어서 판정했다). Claude reviewer는 단위 test와 race, 변형 몇 건을 꺼낸 사본에서 돌렸다. 둘 다 database가 없어 통합 test를 돌리지 못했고, smoke도 돌리지 못했다. 그 셋(통합 test, smoke, 변형 전체)은 구현한 세션의 결과뿐이다.

## 구현하고 검증하면서 찾은 것
- **통합 test가 잡은 것 — `FORCE` 없는 표**: 처음 migration은 두 event 표의 RLS를 `FORCE`로 하지 않았다(trigger 함수가 소유자로 쓴다는 이유, `memberships`의 선례). `TestRolesAndTablesAreHardened`가 실패했다. 예외 목록에 표를 더하지 않고 `FORCE`로 바꿨다: 소유자 role에게만 적용되고 trigger 함수가 켜는 설정 아래에서만 통하는 정책을 두었다(ADR-019 결정 2).
- **변형 검사가 잡은 것 — 필요 없는 code**: stream에서 `ReadTimeout`을 푸는 줄을 빼도 test가 통과했다. Go 1.27.5의 `net/http`는 요청을 다 읽으면 읽기 한도를 스스로 푼다(`startBackgroundRead`). 그 줄과 "15초 뒤 context가 끝난다"는 틀린 설명을 뺐다. 쓰기 한도를 쓰기마다 새로 거는 줄은 빼면 test가 실패한다(필요하다).
- **계약의 원칙과 어긋났던 것**: CONTRACTS는 "event의 type별 schema는 publisher 도입 전에 정의"라고 적고 있다. 처음에는 envelope만 있었다. 지금 내는 아홉 type의 `data`를 schema의 `allOf`에 적고, 통합 test가 실제 event를 그것으로 검사하게 했다.
- **test의 순서 의존**: `TestRoutesMatchTheContract`에 더한 검사가 map 순회 순서에 따라 로그아웃된 세션으로 실행되어 한 번 실패했다. 세션을 다시 넣게 고쳤다(`-count=5`로 확인).
- **gitleaks가 잡은 것**: test에 token 모양의 문자열(뜻 있는 문장의 base64)을 상수로 적었다. HANDOFF의 규칙("소스에 token 모양의 문자열을 두지 않는다")대로 실행할 때 만들게 고치고, push하기 전의 commit을 다시 만들었다(force push 아님: 올린 적 없는 commit이다).
- **독립 리뷰가 찾은 것**은 위 "독립 리뷰"와 ADR-019에 있다. 그 수정을 검증하다 찾은 것 하나: 서버가 멈출 때 연결만 닫아서는 body를 읽기 전인 POST가 남는다는 것은 Claude reviewer가 low로 냈고, 실제 binary로 재현한 뒤(40초 뒤에도 끝나지 않았다) 고쳤다.
- **smoke script의 잘못 둘**(제품이 아니다): 앞 단계의 출력 파일을 다시 읽어 `resync`의 이유를 잘못 보였고, 기다리는 조건을 한 번만 계산했다. 고쳐서 다시 돌렸다. 이 기록의 출력은 두 번째 실행이다.
- **있던 동작, 고치지 않았다**: 세션 확인 도중에 client가 연결을 끊으면 서버가 그것을 `request failed`(ERROR)로 남긴다(첫 smoke에서 script가 curl을 일찍 죽여 한 줄 났다). 이 task가 만든 것이 아니고 모든 길에 공통이다. EventSource는 탭을 닫을 때 이런 끊김을 더 자주 만든다: P1-004D에서 log 수준을 정한다.

## 하지 않은 것
- 브라우저(EventSource) 확인. Linux에서의 실행(CI의 Linux job이 단위·통합 test를 돌린다). HTTP/2(이 서버의 API listener는 평문 HTTP/1.1이다). proxy 뒤에서의 buffering. Control Plane 여러 개. 부하(stream 수백 개, event 초당 수백 개).
- task·attempt·승인 event, event bus, 감사 hash chain과 Worker stream까지의 trace(P1-004B, P3).

## 2026-12-21 Codex 후속 검증

- #21, agent/P1-004A-1, .claude/worktrees/P1-004A-1. ff9fba8의 self-hosted Linux CI 50710019696에서 TestWhatARoleMayBeToldIsDecidedFromTheSession이 첫 조회 전에 빈 슬라이스를 읽었다. internal/controlplane/events_test.go에서 최초 member 조회와 승격 뒤 admin 조회를 둘 다 기다리고 확인한다. 서버 변경 없음.
- `mise exec -- go test -race -run TestWhatARoleMayBeToldIsDecidedFromTheSession -count=100 ./internal/controlplane` 100회 통과. 최신 CI, 교차 공급자 리뷰(Claude 한도, ADR-020 C7 BLOCKED), 사용자 승인 전까지 IN_REVIEW. 후속 #23과 #24의 base 유지.
- Codex 새 문맥 review_stack이 ff9fba8 대비 시험 변경(blob bb0c58e)을 검토해 PASS. make docs-check 통과.
