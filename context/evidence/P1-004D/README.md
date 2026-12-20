# P1-004D 증거

- Task: P1-004D 화면 기반, 로그인·첫 설정, `/overview`, `/workers`, SSE 재접속 재생 · 결정: [ADR-021](../../../docs/adr/ADR-021.md) (제안, 승인 필요) · 날짜: 2026-12-21
- 환경: macOS arm64, Go 1.27.5, Node 26.15.1, pnpm 12.30.1, Next.js 16.5.3(정적 export), React 19.3.1, `@tanstack/react-query` 5.108.9, vitest 5.1.2, `@playwright/test` 1.66.1(Chrome Headless Shell 161.0.8219.4), PostgreSQL 18.7(digest 고정 container), Docker 29.6.2, gitleaks 8.30.1. 이 가운데 [versions.txt](versions.txt)에 있는 것은 Go, Node, pnpm, Playwright, 이 task가 더한 의존성 넷 가운데 셋(`pnpm ls`의 출력에서 그 셋만 골라 적었다: 전체 목록이 아니고 `vite`는 없다), gitleaks, Docker다. Chrome Headless Shell의 version은 Playwright가 설치하겠다고 말한 것(`install --dry-run`)이고 실행 중에 잰 것이 아니다. Next.js, React, `vite`의 version은 `web/package.json`에 있다. PostgreSQL의 image와 digest는 `scripts/test-integration.sh`에 있고, 통합 test의 출력에는 server가 말한 version(18.7)만 있다.
- 구현과 아래의 검증은 같은 세션이 했다. 독립 리뷰는 따로 둘이 했다(아래 "독립 리뷰"): 그 둘의 결과만 독립 검증이다.
- 이 directory의 출력에는 passphrase, 세션 cookie, 설정 code, 등록 code, private key, DB password가 없다(e2e는 실행할 때 passphrase를 만든다). 변형 검사 script는 저장소에 넣지 않았다.
- **브라우저는 Chromium 하나다.** Firefox와 Safari로는 보지 않았다(ADR-021 한계 1). 그리고 승인/중단 UI는 P3다: 그래서 AT-023은 `PARTIAL`로 남는다.

## 수용 기준과 증거
수용 기준(ACTIVE_TASKS): "Control Plane이 화면을 API와 같은 origin에서 낸다, 화면이 실제 API로 동작(로그인·첫 설정, tenant 전환, Worker 등록 code·상태·폐기), 끊겼다 붙으면 놓친 event를 재생하는 것을 브라우저 test로 보인다. 승인/중단 UI는 P3".

e2e는 실제 `controlplane`·`worker` binary(화면이 들어 있다), 일회용 PostgreSQL container, Playwright의 Chromium이다(`make test-e2e`, `scripts/test-e2e.sh`). 가짜 서버는 없다. test가 요청을 붙잡거나(순서를 만들려고) 실패로 답하게 한 곳은 test의 주석에 적혀 있다.

| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| Control Plane이 화면을 API와 같은 origin에서 낸다 | Go `TestAPathNamesAPageOrAFile`, `TestWhatIsNotThereIsNotFound`, `TestOnlyReadingIsAllowed`, `TestOnlyNamedFilesAreKeptForever`, `TestAnUnchangedFileIsNotSentAgain`, `TestABinaryWithoutAConsoleSaysSo`, `TestTheBuiltConsole`, `TestPathsOutsideTheAPIAreTheConsoles`, `TestTheConsoleTakesNothingOfTheAPI`, `TestWithoutAConsoleThosePathsAreAbsent`. e2e "the console comes from the Control Plane, under a policy that allows only its own scripts" | handler, router, binary + 브라우저 |
| 화면의 정책(CSP)과 header (T-42) | Go `TestAPageAllowsItsOwnInlineScriptsAndNoOthers`, `TestTheHashIsOfWhatABrowserRuns`, `TestWhatIsNotAPageAllowsNothing`. e2e 위의 것, "a form sent before the console's script runs does not put what was typed in the address", "the browser refused nothing of the console and nothing in it failed"(모든 e2e가 도는 동안 브라우저가 정책 위반이나 잡히지 않은 오류를 하나도 내지 않았다) | handler, 브라우저 |
| 로그인·첫 설정 | e2e "the first person sets up their account with the one-time code"(틀린 확인 입력, 계정 생성, code는 한 번뿐), "signing out ends the session, and signing in needs the passphrase"(로그아웃 뒤 401이 없다, 세션 없는 창은 로그인으로, 틀린 passphrase, 로그인이 가는 중에 다른 탭이 세션을 바꿨다고 알리면 그 답을 적지 않고 세션의 답을 기다린다, 앞 세션에서 읽은 목록을 보이지 않는다, 로그인한 사람에게 로그인 page를 보이지 않는다) | 브라우저 + 실제 API |
| tenant 전환 | e2e "another tenant is another console: nothing of the first is shown in it"(목록과 stream이 tenant마다 따로다, 다른 탭이 알림을 듣는다, 가려진 탭은 묻지 않다가 사람이 돌아오면 세션부터 묻고 답이 올 때까지 읽지 않는다, 그동안 쓸 수 없다, keyboard의 자리) | 브라우저 + 실제 API |
| Worker 등록 code·상태·폐기 | e2e "a Worker is enrolled with a code from the console and shows up as it happens"(화면에서 만든 code로 실제 Worker를 등록하고 띄운다: 새로 고치지 않아도 목록과 개요에 나타난다), "a Worker is revoked from the console, after the person confirms"(취소, 실패가 적히는 곳, 폐기) | 브라우저 + 실제 Worker binary |
| 끊겼다 붙으면 놓친 event를 재생 (AT-023) | e2e "what happened while the connection was cut is replayed when it is back"(test가 브라우저와 서버 사이의 연결을 끊는다. 끊긴 동안 생긴 event 둘이 다시 이어진 뒤 화면에 순서대로 한 번씩 나타나고, 그 재접속 요청에 `Last-Event-ID`가 있고, "놓쳤을 수 있다"는 표시가 없다), "a stream that was refused starts anew, reads the state again and says that events may be missing", "what was being read when the stream began is read again, and the older answer is not shown". vitest `lib/events.test.ts`, `lib/live.test.ts` | 브라우저 + 실제 API, 단위 |
| 사람이 없는 탭은 세션을 쓰지 않는다 (ADR-021 결정 6, T-43) | e2e "a console nobody is at reads nothing, and reads again when somebody is back", "when the session ends elsewhere the open console goes to sign in". vitest `lib/presence.test.ts`, `lib/live.test.ts`, `lib/doubt.test.ts` | 브라우저, 단위 |
| 세션이 의심스러울 때의 규칙 (결정 4, T-42) | vitest `lib/doubt.test.ts`, `lib/held.test.ts`, `lib/tabs.test.ts`, `lib/api.test.ts`. e2e의 tenant test와 로그인 test | 단위, 브라우저 |
| 화면의 type이 계약과 맞는다 | vitest `lib/contract.test.ts`(화면이 쓰는 field와 operation이 OpenAPI와 event schema에 있다) | 계약 |

## 실행한 명령과 결과
제품 code의 마지막 commit은 `3379b90`이다(`agent/P1-004A-1`의 `7d3a2c9` 위의 아홉 번째 commit). 아래 표에서 [summary.txt](summary.txt)에 있는 아홉(`make check`, 통합 test, contract-breaking, race, 단위 변형, e2e 세 번, 브라우저 변형)은 그 commit에서 차례로 한 번에 돌려 얻었다. 표의 나머지(기록을 더한 뒤의 `make check`, 시계 실험, gitleaks)와 versions.txt는 따로 돌린 것이고 줄마다 무엇을 보았는지 적었다(gitleaks는 뒤의 commit도 본다). 그 뒤의 commit은 이 기록과 상태 문서(`context/`, `evals/CASES.json`), 그리고 ADR-021과 위협 모델의 문장만 바꾼다(code와 test는 그대로다). 어느 commit의 어떤 tree에서 돌렸는지는 [summary.txt](summary.txt)의 첫 두 줄이다. `make check`는 기록을 더한 뒤에 다시 돌렸다(아래 표의 둘째 줄).

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` (`3379b90`) | exit 0. 화면: lint, vitest 70건(file 8개), `next build`, `dist` 복사. Go: vet·단위 test. 기록 검사: 30 정책 / 30 trace 행 / 30 수용 사례, 21 NOT_RUN · 8 PARTIAL · 1 PASSED | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make check` (기록을 더한 뒤) | exit 0 (vitest 70건, 기록 검사 통과) | [make_check_records.txt](make_check_records.txt) |
| `mise exec -- make test-integration` | exit 0. PostgreSQL 18.7 container, package 18개 `ok` | [test_integration_local.txt](test_integration_local.txt) |
| `mise exec -- make contract-breaking` | exit 0. proto와 OpenAPI에 깨는 변경이 없다(`origin/main`과 견준다: 다르다고 나오는 것은 P1-004A의 추가다. 이 task는 계약을 바꾸지 않았다) | [contract_breaking_local.txt](contract_breaking_local.txt) |
| `go test -race -count=1 ./internal/webui/ ./internal/controlplane/` | exit 0, race 없음 | [race_local.txt](race_local.txt) |
| `mise exec -- make test-e2e`, 세 번 | 세 번 모두 exit 0, 13 passed | [test_e2e_1.txt](test_e2e_1.txt), [test_e2e_2.txt](test_e2e_2.txt), [test_e2e_3.txt](test_e2e_3.txt) |
| 변형 검사, 단위: 보호 조건을 하나씩 빼거나 뒤집은 code에서 vitest(또는 Go test)를 돌린다 | 140건 가운데 140건을 test가 검출, 살아남은 것 0건 | [mutation_unit.txt](mutation_unit.txt) |
| 변형 검사, 브라우저: 같은 방식으로 `make test-e2e`를 돌린다 | 34건 가운데 34건을 test가 검출, 살아남은 것 0건 | [mutation_e2e.txt](mutation_e2e.txt) |
| Playwright의 시계가 `AbortSignal.timeout`을 움직이는가 (5차 리뷰의 물음) | 움직인다: 31초를 돌리면 30초 signal이 울린다 | [abort_clock.txt](abort_clock.txt) |
| `gitleaks git --log-opts="7d3a2c9..3379b90"`(이 task의 code commit 전부), `gitleaks git --log-opts="3379b90..efefe62"`(기록의 첫 commit), `gitleaks dir context/evidence/P1-004D` | 셋 다 no leaks found, exit 0. 이 파일이 든 commit 자신은 `gitleaks protect --staged`로 commit 전에 보았다(출력을 둘 수 없다) | [gitleaks.txt](gitleaks.txt) |
| CI (GitHub Actions) | PR에 적는다. **지금은 돌지 못한다**: 계정의 GitHub Actions 무료 제공량이 소진되어 GitHub-hosted runner의 job이 시작되지 않는다(PR #21의 마지막 run도 그렇게 실패로 표시되어 있다: test가 실패한 것이 아니다). CI를 self-hosted runner로 옮기는 일이 따로 진행 중이다(OPS-003, PR #22). 그것이 main에 들어간 뒤 이 branch에 반영해 돌린다. 이 task가 workflow에 더한 e2e 단계(Playwright의 Chromium)가 그 runner에서 도는지는 그때 처음 확인된다 | — |

## 독립 리뷰
두 reviewer가 아홉 round를 읽었다(그 뒤의 마지막 확인은 아래에 적었고, 그 끝의 결과는 PR에 적는다): **Codex CLI**(`codex exec -s read-only`, model `gpt-6.2-sol`)와 **새 문맥의 Claude reviewer**(이 대화를 보지 않은 agent. 저장소의 고정된 checkout과 지시문을 받았다). 둘 다 읽기만 했다. 구현한 세션은 판정하지 않았다(ADR-018 결정 3). reviewer는 commit한 뒤 따로 둔 checkout(`P1-004D-review-1`)을 읽었고, 읽는 동안 그 checkout은 움직이지 않았다.

| round | 읽은 것 | Codex CLI | Claude reviewer | 보고서 |
|---|---|---|---|---|
| 1 | `734a4f8` (전체) | high 1, medium 5, low 5 | medium 2, low 8 | [codex](codex_review_1.md), [claude](claude_review_1.md) |
| 2 | `734a4f8..94e7260` | medium 2, low 3 | high·medium 없음, low 6 | [codex](codex_review_2.md), [claude](claude_review_2.md) |
| 3 | `94e7260..f17be08` | medium 2, low 3 | medium 1, low 4 | [codex](codex_review_3.md), [claude](claude_review_3.md) |
| 4 | `f17be08..3369dd7` | medium 2, low 5 | high·medium 없음, low 5 | [codex](codex_review_4.md), [claude](claude_review_4.md) |
| 5 | `3369dd7..9ea3223` | medium 2, low 3 | high·medium 없음, low 3 | [codex](codex_review_5.md), [claude](claude_review_5.md) |
| 6 | `9ea3223..d9d387e` | medium 2, low 2 | high·medium 없음, low 4 | [codex](codex_review_6.md), [claude](claude_review_6.md) |
| 7 | `d9d387e..498011b` | medium 2, low 4 | high·medium 없음, low 3 | [codex](codex_review_7.md), [claude](claude_review_7.md) |
| 8 | `498011b..5193e3b` | **high·medium 없음**, low 3 | **high·medium 없음**, low 2 | [codex](codex_review_8.md), [claude](claude_review_8.md) |
| 9 | `5193e3b..efefe62` (8차의 low를 고친 `3379b90`과 이 기록의 첫 commit) | **high·medium 없음**, low 4, 기록 부정확 | **high·medium 없음**, low 3, 기록 부정확 | [codex](codex_review_9.md), [claude](claude_review_9.md) |

- **9차가 낸 것과 한 일** (모두 low이거나 기록이다. code와 test는 고치지 않았다): (1) 이 README가 가리킨 `versions.out`과 `abort_clock.out`이 저장소에 없었다(`.gitignore`의 `*.out`): 이름을 `.txt`로 바꿔 넣었다. (2) 어느 commit에서 돌렸는지가 [summary.txt](summary.txt)에 없었고 gitleaks의 출력이 없었다: 넣었다. (3) 상태 문서가 마지막 확인을 이미 끝난 일처럼 적었다: 고쳤다. (4) "로그인이 앞 세션을 끝내지 않는다"를 P1-001의 동작이라고 적었다: 로그인 handler는 P1-005A의 것이다. 고쳤다(ADR-021 한계 15의 한 곳이 남아 있던 것을 마지막 확인이 찾았다: 고쳤다). (5) 로그인 test가 버려진 두 물음에 "세션 없음"으로만 답해서, 그 답을 받아 적되 기다림은 끝내지 않는 결함은 가리지 못한다(둘이 같이 냈다): ADR-021 한계 16에 적었다. (6) click을 만드는 code를 찾는 단위 test는 글자 그대로의 두 꼴만 찾는다: 결정 6에 그렇게 적었다(마지막 확인이 낸 것: 그 test가 빼는 파일은 `.test.ts`로 끝나는 것뿐이다. 그것과 8차 표의 한 줄, 인계 문서의 한 줄을 그 뒤에 맞췄다). (7) T-42와 결정 4의 문장 둘, Claude reviewer의 1차 보고서 사본에서 글자 하나(`>`)가 바뀌어 있던 것: 고쳤다.
- **마지막 확인**: 위 9차의 것을 고친 commit(`e4f5219`)을 같은 두 reviewer가 읽었고 둘 다 high·medium 없음, 기록의 어긋남 몇(문장 수준)을 냈다. 그것을 고친 commit을 다시 읽는다. 끝의 결과(읽은 commit, 기록이 정확한지, high·medium이 있는지)는 이 파일에 적을 수 없어 **PR의 설명에 적는다**. 마지막 확인의 보고서도 PR에 둔다.
- **지적 하나하나의 처리**는 다음 round의 보고서 A절에 그 reviewer가 직접 판정해 적었다(해결, 부분 해결, 한계로 기록, 미해결). 구현한 쪽의 요약은 [ADR-021](../../../docs/adr/ADR-021.md)의 "독립 리뷰에서 고친 것"(round마다 표 하나)이다.
- **1차의 high**(Codex): 로그인과 첫 설정의 form이 `method` 없이 있어, script가 넘겨받기 전에 보내면 passphrase가 주소에 실렸다. form을 모두 POST로 하고 화면의 handler가 POST를 405로 거부하게 했다. 2차에 해결로 판정되었다. Codex의 1차 지적 가운데 하나(e2e가 재생 test 전에 멈춘다)는 틀린 것이었고 2차에 Codex가 그렇게 적었다.
- **medium의 흐름**: 2차부터 7차까지 Codex가 round마다 medium 둘을 냈다. 거의 모두 한 줄기다: **브라우저의 cookie 하나를 여러 탭이 나눠 쓸 때, 한 탭이 세션을 바꾼 것을 다른 탭이 언제 어떻게 아는가, 그리고 세션에 관한 여러 답 가운데 어느 것을 믿는가.** 고칠 때마다 그 수정의 가장자리에서 다음 것이 나왔다(다른 탭에 알리기 → 알림을 들은 탭이 답을 기다리는 동안 쓸 수 없게 → 답들의 순서 → 이 탭 자신의 변경이 추월당할 때 → 그때 기다리는 것이 물음 하나가 아니라 의심의 끝 → 사람이 바뀌면 화면 전체를 새로). 3차의 medium 하나는 2차의 수정이 만든 결함이었다(의심이 오갈 때 stream이 새로 열려 자리를 잃었다: 둘이 같이 찾았다).
- **두 reviewer의 차이**: Claude reviewer는 2차와 4차부터 8차까지 high·medium 없음으로 판정했고, 그 round들에서 Codex가 medium으로 낸 것 가운데 여럿을 low로 냈거나(6·7차) 내지 않았다(2·4·5차). 통과의 기준은 둘 다이므로 Codex가 medium을 내는 동안에는 통과로 치지 않았다. 두 reviewer를 쓰는 까닭이 이것이다.
- **고치지 않고 기록한 것** 가운데 사용자가 알아야 할 것은 ADR-021의 "승인받는 것"과 한계 15, 위협 모델의 열린 위험 54다. 특히 7차에 Codex가 기록의 어긋남으로 낸 것 하나: **로그인은 그 브라우저가 가지고 있던 세션을 끝내지 않는다**(P1-005A가 만든 로그인 handler의 동작). 고치는 것은 인증의 변경이어서 이 task에서 하지 않았다.

**절차에서 어긋난 것** (구현한 쪽의 일이다):
1. 전체 검증을 네 번 시작했다가 멈췄다(`3369dd7`, `9ea3223`, `498011b`, `5193e3b`에서). 리뷰의 지적으로 code가 바뀌게 되어서다. [summary.txt](summary.txt)의 아홉 결과는 마지막 code commit에서 처음부터 끝까지 돌린 한 번의 것이다(따로 돌린 것은 위 "실행한 명령과 결과"에 적었다).
2. 2차의 수정이 결함을 만들었다(위). 3차에 두 reviewer가 찾았다.
3. 고치는 중에 e2e 하나("a console nobody is at…")가 가끔 실패했다. test가 시계를 돌리는 순서의 문제였고(가는 중이던 읽기가 30초 한도를 넘겨 다시 나갔다) 화면의 결함은 아니었다. 고쳤고, 까닭은 따로 재어 확인했다([abort_clock.txt](abort_clock.txt)).
4. 살아남은 변형이 있었다. "의심 중에도 읽는다"는 변형을 처음 더한 확인이 다른 까닭으로 통과시켰고(4차 뒤), "추월당한 답을 그대로 적는다"는 변형은 변형 자체를 잘못 써서 살아남았다(6차 뒤). 둘 다 확인과 변형을 고쳐 잡히게 했다. 세션이 **다른 사람**의 것으로 바로 바뀌는 경우는 e2e에 계정이 하나뿐이어서 볼 수 없다(ADR-021 한계 16).
5. reviewer에게 준 지시문은 구현한 쪽이 썼다. "저자의 주장이니 code로 확인하라"고 적었지만 무엇을 보라고 했는지는 지시문이 정했다. 5차 지시문의 초안에 구현한 쪽이 심각도의 기준을 적었다가 보내기 전에 뺐다(기준은 reviewer의 것이다).

**두 reviewer가 확인하지 못한 것**: Codex는 sandbox에서 Go의 build directory를 만들지 못해 Go의 build와 test를 돌리지 못했다(읽어서 판정했다). Claude reviewer는 `go build`, `go vet`, `go test ./internal/webui/ ./internal/controlplane/`를 round마다 돌렸다(모두 통과). **둘 다 TypeScript를 실행하지 못했다**(checkout에 `node_modules`가 없다): vitest, `next build`, Playwright, 변형 검사는 구현한 세션의 결과뿐이다. 브라우저와 보조 기술(screen reader)로 본 reviewer는 없다.

## 구현하고 검증하면서 찾은 것
- **e2e가 잡은 것 — EventSource의 재접속**: Chromium의 EventSource는 연결이 끊기면 스스로 다시 붙지만, 다시 붙으려다 실패하기를 되풀이하는 동안에는 화면이 "살아 있다"고 잘못 볼 수 있었다. 서버의 말(`ready`, event, `keepalive`)만 살아 있다는 표시로 치고, 50초 동안 없으면 연결을 새로 연다(ADR-021 결정 5).
- **e2e가 잡은 것 — 처음 읽기와 stream의 순서**: 화면이 열리며 읽은 목록이 stream이 준비되기 전의 것이면 그 사이의 변화를 놓친다. stream이 준비되면 하던 읽기를 버리고 다시 읽는다(HANDOFF가 P1-004A에서 적어 둔 순서).
- **변형 검사가 한 일**: 단위 변형 140건과 브라우저 변형 34건. 결과는 위 표와 출력에 있다.
- **독립 리뷰가 찾은 것**은 위 "독립 리뷰"와 ADR-021에 있다.
- **넘겨받았지만 하지 않은 것**: P1-004A의 인계가 "탭을 닫을 때 서버 log에 남는 `request failed`(ERROR)의 수준은 P1-004D에서 정한다"고 적어 두었다. 정하지 않았다: 서버의 log를 고치는 일이고 이 task는 서버의 code를 화면을 내는 곳(`internal/webui`, router의 두 줄, `cmd/controlplane`의 시작 log)만 건드렸다. P1-004B(감사와 trace)로 넘긴다.

## 하지 않은 것
- Firefox·Safari, 실제 mobile 브라우저, screen reader와 음성 입력, 자동 접근성 검사. Linux에서의 e2e(CI의 Linux job이 돌려야 한다: 지금은 CI가 돌지 못한다). proxy 뒤(압축, buffering). 계정이 둘 이상인 e2e(같은 tenant에서 사람이 바뀌는 것). 실제로 2분을 기다리는 "사람 없는 탭"(시계를 돌려서 본다).
- `/settings/sync` 화면(P1-004E), 승인/중단 UI(P3), tenant 만들기·구성원 관리 화면.
