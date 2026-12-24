# Reference 분석: 기술적 근거 (Overseer, Trizano, Paseo, Agent Dashboard, Claude Code Agent Monitor)

- 날짜: 2026-12-24 · Task: OPS-013 · 근거: 소유자 지시 32([원문](../../context/audits/2026-12-24_OWNER_INSTRUCTION_32.md)). 이 문서를 뒤의 task가 어떻게 다시 쓰는지는 소유자 지시 33([원문](../../context/audits/2026-12-24_OWNER_INSTRUCTION_33.md))이 정했다
- 자리: [차이 분석](COMMAND_CENTER_GAP.md) 5절 "Reference 요약"의 보완이다. 새 조사가 아니고 그 요약을 대신하지도 않는다. Reference를 어떻게 쓰는지의 규칙은 [ADR-039](../adr/ADR-039.md) 결정 2와 "Reference 기반 구현 정책"(소유자 지시 32·33)에 있다.
- **이 문서의 재사용**(ADR-039 "Reference 기반 구현 정책" 3항이 원본이다). P2부터의 개발 task가 이 문서가 다룬 기능을 이 문서가 적은 commit(프로젝트마다 1항)에서 볼 때는 이 문서를 인용해 다시 쓰고 그 범위를 다시 읽지 않는다. 더 분석할 것을 가리는 데 쓰는 것은 이 문서가 이미 적어 둔 것이다: 파일마다의 읽은 범위(2항), ◇·[앞선 보고]·[확인되지 않음]·[문서 주장]의 표시, 프로젝트마다 7항 "확인하지 못한 것". **이 문서가 code에서 그 서술에 필요한 깊이로 읽었다고 기록하지 않은 서술은 확인하기 전에는 채택의 근거가 아니다**: 그 표시들이 붙은 서술, 그리고 읽은 범위가 `목록`이나 `grep`인 파일의 함수 동작을 적은 표시 없는 서술이 그렇다(아래 "읽는 법": 표시가 없다는 것이 그 함수의 본문을 읽어 확인했다는 뜻은 아니다).
- **누가 무엇을 적었는가.** 프로젝트마다 1–7항은 Reference를 조사한 agent가 적은 기록을 옮긴 것이다(옮기며 바꾼 것은 끝의 "옮기면서 바꾼 것"). 8항과 9항은 이 문서를 저장소에 넣은 작성 agent가 AEOS의 결정 문서에 대어 적었다. 6항은 조사의 관찰이고 AEOS의 설계를 정하지 않는다.
- **이 문서는 결정을 바꾸지 않는다**(지시 32 "기존 분석과 설계를 유지"). 8항의 "대응하는 결정 없음"은 결정이 없다는 기록이고 새 결정의 제안이 아니다.
- **Reference E의 추가(2026-12-24, OPS-015).** 소유자 지시 35([원문](../../context/audits/2026-12-24_OWNER_INSTRUCTION_35.md))가 Claude Code Agent Monitor를 다섯째 공식 Reference(E)로 더하고 A–D와 같은 정책을 적용하게 했다. 5절이 그것이다. 1–4절(A–D)의 글은 고치지 않았다: 바꾼 것은 이 머리, "읽는 법"의 한 항, "확인하지 못한 것"과 "한눈에"와 "8–9항의 수"의 수와 줄, "옮기면서 바꾼 것"의 E 부분이다. 5절에서 1–7항은 Reference E를 조사한 agent의 기록을 옮긴 것이고(2–7항에는 독립 리뷰 1차 뒤에 작성 agent가 source를 다시 읽어 고친 곳이 있다: 아래), 8항의 "조사의 판정" 열도 그 기록이다. 8항의 "판정" 열과 9항은 작성 agent(OPS-015)가 AEOS의 결정 문서에 대어 적었다. **5절의 어느 문장도 E의 기술이 AEOS에 구현되어 있거나 지원된다는 뜻이 아니다.** 위의 "이 문서의 재사용"과 "이 문서는 결정을 바꾸지 않는다"는 5절에도 같다. 5절의 표시 둘은 뜻이 다르다. **(b)는 확인을 기다리는 것이 아니다: AEOS가 쓰지 않는 출처이고, 그 서술이 맞다고 확인되어도 쓰지 않는다**(지시 35 §4. 아래 "읽는 법"). [요약]이 붙은 서술, 5.2가 읽었다고 적은 범위 밖에 기대는 서술, E의 주석을 옮긴 provider의 동작에 대한 서술은 확인하기 전에는 채택의 근거가 아니다. **독립 리뷰 1차 뒤(2026-12-24)에 작성 agent가 5절의 판정이 기대는 문장의 source를 다시 읽고 5.2–5.9를 고쳤다**: 무엇을 고쳤는지는 끝의 "옮기면서 바꾼 것"에, 문장마다 다시 읽은 줄과 결과는 [증거](../../context/evidence/OPS-015/README.md)에 있다.

## 읽는 법

- 경로는 모두 각 저장소 기준의 상대 경로다. 함수·type·파일의 이름은 원본 그대로 두었다: 어디를 읽었는지를 가리키는 말이고 AEOS의 API로 옮기는 이름이 아니다. 설명은 조사 agent가 자기 말로 적었다. **source code, proto, schema, 화면의 글과 asset은 옮기지 않았다**(Trizano는 AGPL-3.0이어서 식별자와 설명만이다).
- 파일의 표시: **[앞선]** = 앞선 조사에서 조사 agent가 직접 열었고 이번 보완에서는 다시 열지 않은 것. **[이번]** = 이번 보완에서 열어 확인한 것(앞선 조사에서도 열었으면 "앞선에서도"라고 덧붙였다). 괄호 안은 읽은 범위다: `전체`, `줄 범위`, `grep`(검색에 걸린 줄만 읽었다), `목록`(함수·type의 선언과 머리 주석만 읽었다). **많은 파일은 일부만 읽은 것이다.**
- **[문서 주장]** = 그 프로젝트의 README나 문서가 말하는 것이고 code에서 확인하지 않은 것. 표시가 없는 문장은 조사 agent가 2항의 파일 목록에 적힌 깊이로 읽은 것에 기댄다: 그 깊이가 `전체`나 줄 범위이면 그 범위의 code를, `목록`이면 함수·type의 선언과 머리 주석을, `grep`이면 검색에 걸린 줄을 본 것이다. **표시가 없다는 것이 그 함수의 본문을 읽어 확인했다는 뜻은 아니다.** 4항의 흐름 서술 가운데 7항이 본문을 읽지 않았다고 적은 함수의 동작을 적은 문장에는 표시 둘 가운데 하나를 붙였다. **[앞선 보고]** = 앞선 조사의 서술이고 이번 보완에서 그 본문을 다시 열지 않은 것. **[확인되지 않음]** = 그 서술이 선언·주석·검색에 걸린 줄에서 온 것인지 앞선 조사의 서술인지를 조사 agent의 기록으로 가릴 수 없는 것. 이 두 표시는 작성 agent가 3차 독립 리뷰 뒤에 그 기록의 2항과 7항에 대어 붙였다(Reference 저장소를 다시 열지 않았다). 5항과 6항이 같은 함수에 기대어 적은 문장도 같은 깊이에 기댄다.
- **◇** = 앞선 조사에서 위임한 조사 agent가 보고했고 조사 agent 자신은 그 파일을 열지 않은 것. 2항의 파일 목록에는 넣지 않았다. **◇가 붙은 서술은 직접 확인된 것이 아니다.** Trizano와 Paseo의 앞선 조사는 대부분 위임한 조사가 읽었다.
- "앞선 조사"와 그 절의 이름(A3, A5, A6, B3, B5–B7, C5, C6, D3, D5, D6)은 조사 agent의 작업 기록을 가리킨다. 그 기록은 이 저장소에 없고, 저장소에 있는 것은 그 요약(차이 분석 5절)과 이 문서다.
- 수행 방식: 네 저장소의 clone을 읽기만 했다(`git`, `grep`, `sed`, `wc`, `ls`). 설치·build·실행·fetch는 하지 않았다. 네 clone 모두 HEAD가 앞선 조사의 commit과 같고 작업 tree에 바뀐 것이 없음을 이번 보완에서 확인했다. 그 저장소들 안에는 AI agent에게 하는 지시로 읽히는 글이 있었다(각 저장소의 agent용 지침 파일, test fixture 하나, skill directory): 자료로만 읽었고 따르지 않았다.
- **5절(Reference E).** 위의 항들 가운데 "앞선 조사"와 "이번 보완", ◇, [앞선 보고], [확인되지 않음], "네 저장소"는 A–D(1–4절)의 것이다. E의 조사는 한 번이고, 5.2에 적은 파일은 조사 agent가 직접 연 것이다(보조 agent에게 맡긴 것이 아니다). 독립 리뷰 1차 뒤에 작성 agent가 같은 commit의 clone에서 일부를 다시 열었다(5.2의 셋째 열). 수행 방식은 같다: clone을 읽기만 했고(`git`, `grep`, `sed`, `wc`, `ls`) 설치·build·실행·hook의 실행은 하지 않았다. E의 저장소 root에 있는 agent용 지침 파일(`AGENTS.md`, `CLAUDE.md`, `llms.txt`)은 열지 않았다. E의 README와 문서는 읽지 않았으므로 5절에는 [문서 주장]이 없다: 5절의 서술은 source와 test에서 본 것이다. 5절에만 쓰는 표시가 셋이다. **(a)** = E가 등록한 hook이 표준 입력으로 받는 payload에서 온 것(그 hook과 payload의 field가 provider의 공식 계약인지는 이 문서가 확인한 것이 아니다). **(b)** = CLI의 transcript·session·rollout 파일, 상태 DB, process 목록을 직접 읽어 얻은 것: **AEOS는 (b)를 쓰지 않는다**(지시 35 §4, ADR-039 결정 4). hook payload가 주는 transcript의 경로 값은 (a)이지만 그 파일의 내용을 읽는 것은 (b)다. **(b)는 E가 그렇게 읽는 일에 붙이는 표시다**(독립 리뷰 4차 뒤에 이렇게 좁혔다): 이 문서는 읽는 줄을 본 자리와, E의 머리말이 그렇게 읽는다고 적은 자리(그렇게 밝혀 적는다)에만 붙인다. 저장된 table의 값을 읽는 집계와 알림, hook의 payload에서 얻는 값, 다른 기계가 보낸 묶음의 값에는 붙이지 않는다: 그런 값은 그것이 든 table과 거기에 쓰는 길로 적는다(5.4 (바)). **[요약]** = Claude Code의 공식 hook 문서를 요약하는 도구를 거쳐 읽은 것이고 원문의 문장과 대조하지 않은 것(5.4 (자)): **확인된 것으로 다루지 않는다. P2-002가 원문과 실제 CLI로 다시 확인한다.** 5.2의 표에서 `머리`는 파일 앞부분의 주석과 선언, `grep`은 검색에 걸린 줄, `이름만`은 파일이나 test의 이름만 본 것이다. test는 대부분 머리말과 case의 이름만 읽었고(단언까지 읽은 것은 5.2가 적는다) 실행하지 않았다. **5절에서 provider의 동작을 적은 문장은 E의 code나 주석이 그렇게 다룬다는 뜻이다**: 그 CLI가 실제로 그렇게 한다는 확인이 아니다.

## 확인하지 못한 것 (다섯에 공통)

- **실제 동작.** 다섯 프로젝트 어느 것도 실행하지 않았다. 아래의 "동작"은 code와 문서를 읽은 것이다(E는 source와 test만 읽었다: test도 실행하지 않았다).
- **공급자가 공식으로 지원하는가.** 그 프로젝트들이 쓰는 provider surface가 공급자의 공개 계약인지는 공급자의 문서로 확인하지 않았다. "비공개", "문서화되지 않음"은 조사의 읽기다. **Reference가 어떤 surface를 쓴다는 것은 그 surface가 공식으로 지원된다는 근거가 아니다**: AEOS가 그런 surface를 쓰기 전에 P2-002–P2-004가 공식 문서로 확인하고, 확인 전에는 UNVERIFIED다(지시 28 §5, ADR-039 결정 6). E에 대해서만 Claude Code의 공식 hook 문서를 보았으나 요약하는 도구를 거친 것이고 끝부분을 읽지 않았다(5.4 (자)의 [요약]): 원문과의 대조가 아니어서 확인으로 치지 않는다.
- 프로젝트마다의 것은 각 7항에 있다.

## 한눈에

| | Repository | 분석한 commit | License(`LICENSE` 파일이 적은 것) | 읽은 파일 수(앞선 / 이번) | 절 |
|---|---|---|---|---|---|
| A | Overseer — https://github.com/ErzenXz/overseer | `fbd1e44ad0363873aa3e8a161528e6ef4bf260d3` | MIT | 46 / 7 | 1 |
| B | Trizano — https://github.com/1molchuan/Trizano | `1fc7704136b035a72a1bf803bf98284cc00fb589` | AGPL-3.0("only"인지 "or later"인지는 찾지 못했다 ◇) | 8 / 24 | 2 |
| C | Paseo — https://github.com/getpaseo/paseo | `6de7255c6edc0fae0cf61a1e425be701e70c9995` | Apache-2.0(네 줄의 머리말 뒤) | 12 / 14 | 3 |
| D | Agent Dashboard — https://github.com/dustinblack/agent-dashboard | `03580f33aaa40baca50af746ec0b31afe30c8943` | Apache-2.0 | 20 / 3 | 4 |
| E | Claude Code Agent Monitor — https://github.com/hoangsonww/Claude-Code-Agent-Monitor | `d0af34a68472921bd7e1689a67d2e2a1702800aa` | MIT | 앞선 조사 없음 / 수를 센 기록이 없다(영역별 표: 5.2) | 5 |

글자 A–D는 차이 분석의 "Reference" 열과 같다. E는 소유자 지시 35로 더한 것이어서 그 열(시점 기록)에 없고, 차이 분석에서는 6절에 있다. 파일 수는 조사 agent가 직접 연 파일만 센 것이다.

## 판정의 뜻 (8항)

| 판정 | 뜻 |
|---|---|
| 채택 | AEOS의 결정 문서에 같은 쪽의 결정이 있다. "같은 쪽의 기존 결정"이라고 적은 줄은 Reference를 보기 전부터 AEOS에 있던 것이고 가져온 것이 아니다 |
| 바꿔서 채택 | 결정이 있으나 꼴이 다르다. 무엇이 왜 다른지를 "바꾼 점"으로 적었다 |
| 채택하지 않음 | 그 생각을 배제하는 규칙이 있다. 그 규칙을 적었다 |
| 대응하는 결정 없음 | AEOS의 결정 문서에 그 생각에 대응하는 결정이 없다. 가까운 규칙이 있으면 그것을 "가까운 것"으로 적었으나 그것은 대응하는 결정이 아니다 |
| 갈림 | 한 줄 안의 부분마다 판정이 다르다. 줄 안에 부분마다 적었다 |

어느 판정도 code를 가져온다는 뜻이 아니다. "채택"은 생각의 방향이 같다는 뜻이고, 구현은 그 task가 ADR-039 "Reference 기반 구현 정책"의 절차를 한 뒤 독립적으로 설계한다. "요구사항"은 PRD의 "하위 요구사항"의 id이고 "task"는 [task catalog](../TASK_CATALOG.md)의 id다.

---

## 1. Overseer

### 1.1 원본 repository URL과 분석한 commit SHA

- URL: https://github.com/ErzenXz/overseer
- commit: `fbd1e44ad0363873aa3e8a161528e6ef4bf260d3` (`main`, commit 날짜 2026-10-26T19:49:43+01:00). 앞선 조사와 같다.
- 라이선스: `LICENSE`(저장소 root)는 MIT 본문이고 저작권 표기는 "2026 Erzen Krasniqi"다.

### 1.2 실제 분석한 주요 source 파일 경로

[이번] 7개

- `internal/agent/agent.go` — 목록, 36–70, 118–330 (앞선에서도)
- `internal/agent/threads.go` — 목록, 145–230 (앞선에서도)
- `internal/agent/rpc.go` — 목록
- `internal/hub/conns.go` — 18–131, 186–330
- `internal/hub/threads.go` — 74–260, 299–580, grep (앞선에서도)
- `internal/hub/store_threads.go` — 목록, grep (앞선에서도)
- `internal/hub/ws.go` — 목록 (앞선에서도)

[앞선] 46개

- 문서·설정: `README.md`(전체), `LICENSE`(전체), `CHANGELOG.md`(grep), `docs/agent-sessions-api.md`(55–130, 195–250, 630–730), `docs/guide.md`(grep), `go.mod`, `Makefile`(부분), `.github/workflows/ci.yml`(1–90), `.github/workflows/release.yml`(grep), `ui/package.json`(grep), `.claude/launch.json`(앞부분)
- 진입점·protocol: `cmd/overseer/main.go`(grep), `internal/protocol/protocol.go`(전체), `internal/protocol/threads.go`(전체), `internal/protocol/options.go`(1–110), `internal/protocol/usage.go`(1–60), `internal/protocol/extensions.go`(전체)
- device agent: `internal/agent/detect.go`(전체), `adapter_claude.go`(grep), `adapter_codex.go`(grep), `adapter_acp.go`(grep), `sessions.go`(1–120), `enroll.go`(1–90), `ext.go`(1–120), `ext_claude.go`(1–60, grep), `ext_codex.go`(grep), `proc.go`(대부분), `proc_unix.go`(전체), `proc_windows.go`(전체), `terminal_windows.go`(전체), `service.go`(grep), `ops.go`(grep)
- hub: `internal/hub/store.go`(29–40, grep), `users.go`(1–120, grep), `audit.go`(1–80), `auth.go`(1–70), `server.go`(grep), `invites.go`(grep), `guardrails.go`(1–30), `mcp_registry.go`(1–40), `autopilot_gh.go`(grep), `autopilot.go`(grep), `autopilot_test.go`(grep)
- 기타: `internal/updater/updater.go`(grep), `internal/updater/health.go`(grep), `internal/mcp/mcp.go`(grep, 걸린 줄 없음)

### 1.3 핵심 module, interface, function

| 이름 | 위치 | 하는 일 |
|---|---|---|
| `Agent`, `Run`, `runOnce`, `teardown` | `internal/agent/agent.go` | device 쪽 본체. hub로 나가는 WebSocket 하나를 유지하고 끊기면 다시 건다. |
| `Agent.dispatch`, `handleBinary` | `internal/agent/agent.go` | hub가 보낸 제어 message와 binary frame을 처리기로 나눈다. |
| `Agent.send`, `sendBinary`, `reply` | `internal/agent/agent.go` | 쓰기 lock 하나(`writeMu`)와 30초 쓰기 기한으로 hub에 보낸다. |
| `threadAdapter`, `threadSink` | `internal/agent/threads.go` | AI CLI 하나를 감싸는 adapter 계약과, adapter가 결과를 내보내는 출구(`event`, `state` 둘). |
| `adapterBase` | `internal/agent/threads.go` | adapter 공통부: `emit`, `chunk`, `setStatus`, `beginTurn`/`finishTurn`, `askApproval`/`approve`/`cancelApprovals`, `askQuestion`/`answer`, `watchExit`. |
| `threadStart`, `threadPrompt`, `threadCancel`, `threadApproval`, `threadAnswer`, `threadStop`, `threadLock` | `internal/agent/threads.go` | hub 요청별 처리기와 thread별 시작·정지 직렬화. |
| `newThreadAdapter`, `acpLaunch` | `internal/agent/threads.go` | agent 종류에 맞는 adapter(Claude, Codex, ACP)를 고른다. |
| `rpcConn` (`call`, `notify`, `respond`, `handleLine`, `shutdown`) | `internal/agent/rpc.go` | 자식 process의 stdio 위 JSON-RPC (Codex app-server, ACP용). |
| `agentAuth` | `internal/agent/detect.go` | CLI 자신의 상태 명령으로 로그인 여부를 `ok`/`signed-out`/모름으로 보고. |
| `killProcessTree` | `internal/agent/proc_unix.go`, `proc_windows.go` | OS별 process 정리. |
| `agentConn` (`request`, `requestInto`, `openChannel`) | `internal/hub/conns.go` | hub 쪽 device 연결. 요청 id로 응답을 맞추고 binary channel을 관리. |
| `serveAgent`, `handleAgentMsg` | `internal/hub/conns.go` | device가 보낸 message의 읽기 loop와 종류별 분기. |
| `eventBus` (`subscribe`, `publish`) | `internal/hub/conns.go` | hub 안의 전역 알림 bus. |
| `threadService`, `threadRuntime`, `threadSub` | `internal/hub/threads.go` | thread별 실행 상태, 구독자, debounce timer. |
| `ensureStarted`, `startOn`, `withAgent`, `deliver`, `flushQueue` | `internal/hub/threads.go` | 시작·재개, device 호출, prompt 전달, 대기열 처리. |
| `onAgentEvent`, `onAgentState`, `ownedBy`, `appendEvent`, `push` | `internal/hub/threads.go` | device 알림을 저장하고 구독자에게 민다. |
| `Store.ApplyThreadEvent`, `foldEvent`, `mergeTool`, `ResetInterruptedThreads`, `ThreadByRequestId` | `internal/hub/store_threads.go` | event를 id로 접어 저장, 재시작 정리, 요청 id 조회. |
| `handleAgentWS`, `handleTermWS`, `handleEventsWS`, `checkOrigin` | `internal/hub/ws.go` | WebSocket 진입점과 origin 검사. |

### 1.4 내부 동작 방식과 주요 처리 흐름

**(가) device 연결.** `Agent.Run`이 무한 loop로 `runOnce`를 부른다. `runOnce`는 hub의 `/api/ws/agent`로 Bearer token을 실어 dial하고(handshake 기한 10초) `hello`(hostname, OS, arch, version, tmux 유무 등)를 보낸 뒤 `welcome`을 기다린다. hub version이 더 새로우면 서비스를 시작하기 전에 자기 갱신을 먼저 시도한다(`maybeSelfUpdate`). 그 뒤 `statsLoop`와 `autoUpdateLoop` goroutine을 띄우고 읽기 loop에 들어간다. 실패하면 1초에서 시작해 두 배씩 30초까지 늘고 절반 범위의 jitter가 붙으며, 한 번 연결됐던 뒤에는 1초로 되돌린다. hub 쪽은 `serveAgent`가 읽기 한도 16 MiB를 걸고 message를 `handleAgentMsg`로 넘긴다.

**(나) session 시작.** hub의 `handleCreateThread`(또는 요청 id로 중복을 거르는 `handleSessionByRequest` → `Store.ThreadByRequestId`)가 thread 행을 만들고 `ensureStarted` → `startOn`이 `thread.start`를 보낸다(`agentConn.request`: 요청 id마다 1칸 buffer channel을 걸고 context 기한까지 기다림). device의 `dispatch` → `threadStart`는 thread별 lock을 잡고, 같은 id의 adapter가 살아 있으면 새로 띄우지 않고 그 `resumeId`를 돌려준다(재부착). 아니면 `resolveCwd` → `newThreadAdapter` → `ad.start(ctx)`(기한 `threadStartLimit` 90초)로 CLI 자식 process를 띄운다. CLI별 인자와 protocol(Claude는 `--print` + stream-json + control request, Codex는 `codex app-server` JSON-RPC, 나머지는 ACP)은 앞선 조사 A3에 적었고 `adapter_claude.go`, `adapter_codex.go`, `adapter_acp.go`의 grep으로 본 것이다.

**(다) 출력과 상태가 UI까지.** adapter → `adapterBase.emit`/`chunk`/`setStatus` → `hubSink.event`/`state` → `Agent.send` → hub `handleAgentMsg` → `onAgentEvent`(먼저 `ownedBy`로 그 thread의 소유 device가 맞는지 확인) → `appendEvent` → `Store.ApplyThreadEvent`/`foldEvent`(같은 id면 접음, tool 출력은 64 KiB에서 자름. **[앞선 보고]**: `foldEvent`의 본문은 이번에도 열지 않았다 — 1.7. 그 파일을 읽은 깊이는 `목록, grep`이다) → `pushMessage`로 그 thread의 구독자(`threadSub`, 256칸)에게 전달. 목록 화면용 `threads.changed`는 `changed`가 thread마다 500 ms(`threadsDebounce`)로 묶어 `eventBus`에 낸다. browser는 `handleThreadWS`에서 snapshot을 먼저 받고 그 뒤 변경분을 받는다.

**(라) 입력·취소·승인.** `handleThreadPrompt` → `recordUser` → 바쁘면 대기열, 아니면 `deliver`(먼저 working으로 표시한 뒤 `thread.prompt` 전송; device가 offline이면 상태를 error로). `withAgent`는 `rt.mu`를 쥔 채 device를 부르고, device가 그 thread가 돌고 있지 않다는 오류로 답하면 한 번만 재시작하고 다시 보낸다. 취소는 `handleThreadCancel` → `thread.cancel` → adapter `cancel`. 승인은 adapter가 CLI의 권한 요청을 받아 `askApproval`로 `pendingApproval`을 등록하고 thread를 waiting으로 바꾼 뒤, `handleThreadApproval` → `thread.approval` → `adapterBase.approve`로 CLI에 답한다. turn이 끝나면 `cancelApprovals`가 남은 요청을 닫는다. idle·error가 되면 `onAgentState`가 `flushQueue`로 다음 대기 message를 보낸다.

**(마) 재개.** adapter가 알려 준 `resumeId`를 `onAgentState`가 저장하고(`SetThreadResumeId`), 다음 `ensureStarted`가 그것을 `thread.start`에 싣는다. 재개가 실패했는데 device가 연결돼 있으면 `resumeId`를 비우고 새로 시작한 뒤 그 사실을 thread에 상태 message로 남긴다. hub가 다시 뜨면 `server.go`가 `resetInterruptedThreads`를 불러 진행 중이던 thread를 정리하고 다음 prompt에서 재개한다. **Overseer가 시작하지 않은 session의 발견은 없다**(앞선 조사에서 grep으로 확인).

**(바) 사용량.** token·비용은 `thread.state`의 `Usage`로 와서 `SetThreadUsage`에 저장된다. plan 한도는 device가 `usage.limits.update`로 보내고 `handleAgentMsg`가 받는다. 기계 지표는 `stats` → `device.stats` event이고 `last_seen`은 많아야 분당 한 번 쓴다.

### 1.5 기술적 장점과 한계

- **구조.** binary 하나가 subcommand로 hub·device agent·CLI를 겸한다(`cmd/overseer/main.go`). device마다 WebSocket 하나에 JSON 봉투와, 앞머리에 4 byte의 channel id를 둔 binary frame을 함께 싣는다(`internal/protocol/protocol.go`). adapter 계약이 작고 출구가 둘뿐이라(`threadAdapter`, `threadSink`) CLI를 더하기 쉽다.
- **자료구조.** event는 안정된 id로 접히고 hub가 thread별 `seq`를 매긴다(`store_threads.go` `foldEvent`). 지원하지 않는 동작은 `notSupported`가 만드는 오류로 표현된다(`agent/threads.go`).
- **동시성.** device: 쓰기 전용 `writeMu`와 상태용 `mu`를 나눠 막힌 쓰기가 상태 접근을 멈추지 않게 했고(`Agent` struct 주석), `dispatch`는 순서 보장을 위해 읽기 loop에서 바로 돌되 오래 걸리는 처리기는 자기 goroutine으로 뺀다. thread별 `threadLock`이 동시 시작 두 번과 "시작 중 정지 누락"을 막는다. hub: `threadRuntime.mu`가 한 thread의 시작·전달을 직렬화하고 `qmu`가 대기열 flush를 직렬화한다.
- **backpressure — 두 가지 다른 정책.** thread 구독자는 256칸이 차면 **끊고 다시 snapshot을 받게** 한다(`threadService.push`, `threadSub.kick`): message를 조용히 빠뜨리지 않는다. 전역 `eventBus`는 64칸이 차면 **그 구독자 몫을 버린다**(`eventBus.publish`). 한계: WebSocket 하나를 쓰기 lock 하나로 쓰므로 큰 terminal·파일 frame이 thread event를 뒤에 세운다.
- **한계 — 끊긴 동안의 event.** `Agent.send`는 연결이 없으면 아무것도 하지 않고 돌아온다. thread process는 연결이 끊겨도 계속 돌게 돼 있으므로(`Agent` struct 주석, `teardown`은 terminal·file·tcp stream만 닫음) **끊긴 동안 adapter가 낸 event와 state는 buffer 없이 사라진다**. device 쪽에 seq나 재전송 기록은 보지 못했다.
- **한계 — 문자열 결합.** hub는 device가 보낸 "그 thread가 돌고 있지 않다"는 뜻의 오류를 **문구로** 알아보고 재시작한다(`errThreadNotRunning` 주석, `withAgent`).
- **성능.** 전 구간 push이고 polling은 지표 수집(`statsLoop`)뿐이다. 목록 갱신 debounce 500 ms, tool 출력 64 KiB 상한(양쪽 모두).
- **장애 복구.** device 재연결 backoff, 재부착(`threadStart`), 재개 실패 시 새 session으로의 명시적 fallback(`ensureStarted`), hub 재시작 정리(`ResetInterruptedThreads`), 요청 id idempotency(`handleSessionByRequest`), 연결이 끊기면 대기 중이던 모든 요청이 device의 연결이 끊겼다는 오류로 끝남(`serveAgent`의 정리). CLI가 예기치 않게 죽으면 `watchExit`가 error 상태로 보고한다. 갱신 실패 시 3회 시작 실패 뒤 rollback(`internal/updater`).
- **플랫폼.** 여섯 대상 cross-compile(`Makefile`). Unix는 process group에 SIGTERM, 2초 뒤 SIGKILL(`proc_unix.go`). **Windows는 `Process.Kill()`뿐이고 job object가 없어** npm shim의 자식이 남을 수 있음을 code 주석이 인정한다(`proc_windows.go`). Windows terminal은 ConPTY이고 지속되지 않는다(`terminal_windows.go`).
- **확장성.** hub 하나에 SQLite(`modernc.org/sqlite`) 하나, browser session은 memory. 역할은 `roleOwner`/`roleMember` 둘(`users.go`). hub 수평 확장이나 device 묶음 단위는 보지 못했다.

### 1.6 AEOS가 참고할 만한 것과 피할 것

참고할 만한 것 (앞선 조사 A5)

- **참-1** 작은 adapter 계약과 출구 둘 — `internal/agent/threads.go` `threadAdapter`, `threadSink`.
- **참-2** 정적(기계·agent별) 능력과 동적(session별) 능력의 분리, "보고 안 됨"과 "없음"의 구분 — `internal/protocol/options.go` `AgentOptions`, `internal/protocol/threads.go` `ThreadCapabilities`.
- **참-3** session 상태 여섯(`starting, working, waiting, idle, error, stopped`) — `internal/protocol/threads.go`, `docs/agent-sessions-api.md`.
- **참-4** id로 접는 event와 thread별 `seq`, 출력 상한, debounce — `internal/hub/store_threads.go`, `internal/hub/threads.go`.
- **참-5** 느린 구독자를 끊고 snapshot부터 다시 주는 정책 — `internal/hub/threads.go` `push`.
- **참-6** "증거 없이 signed-out이라 하지 않는다"는 로그인 상태 보고 — `internal/agent/detect.go` `agentAuth`.
- **참-7** plan 한도 record와 hold/pause 임계 — `internal/protocol/usage.go`, `internal/hub/guardrails.go`.
- **참-8** 읽지 못한 지표의 명시(`Stats.Unavailable`) — `internal/protocol/protocol.go`.
- **참-9** 확장 inventory record와 "inventory가 보고한 것만 건드리는" 쓰기 — `internal/protocol/extensions.go`, `internal/agent/ext.go`.
- **참-10** 신뢰할 수 없는 입력을 nonce 울타리로 감싸기 — `internal/hub/autopilot_gh.go`.
- **참-11** 재개 실패를 숨기지 않고 thread에 남기는 fallback — `internal/hub/threads.go` `ensureStarted`.
- **참-12** checksum 검증, 이전 binary 보관, 시작 실패 rollback — `internal/updater/updater.go`, `health.go`.

피할 것 (앞선 조사 A6)

- **피-1** Claude Code를 `--print`와 control request protocol로 모는 길 — `internal/agent/adapter_claude.go`. AEOS는 `-p` 기본 off다. control protocol이 공개 계약인지는 확인하지 못했다(1.7).
- **피-2** Codex `app-server`를 version gate 없이 쓰는 것 — `internal/agent/adapter_codex.go`.
- **피-3** `~/.claude.json` 일부를 직접 읽는 inventory — `internal/agent/ext_claude.go` `claudeJSONSubset`.
- **피-4** 계정 e-mail을 hub로 보내는 것 — `internal/agent/detect.go` (`Account`).
- **피-5** 거친 권한(역할 둘, owner와 같은 API token, 파일에 둔 bearer device token) — `internal/hub/users.go`, `auth.go`, `internal/agent/enroll.go`.
- **피-6** Windows에서 process tree를 끝내지 못하는 정리 — `internal/agent/proc_windows.go`.
- **피-7** 끊긴 동안의 event 유실과 오류 문구 결합 — `internal/agent/agent.go` `send`, `internal/agent/threads.go` `errThreadNotRunning`.
- **피-8** hub에 비밀을 모으는 기능과 CLI 자동 설치·갱신 — 앞선 조사 A6의 서술이며 이번에 다시 열지 않았다.

### 1.7 확인하지 못한 것

- adapter 셋의 본문 전체: `adapter_claude.go`, `adapter_codex.go`, `adapter_acp.go`는 grep으로 인자와 method 이름만 보았다. turn 경계 처리, 부분 message 조립, 오류 분류는 읽지 않았다.
- `Store.ApplyThreadEvent`/`foldEvent`의 본문은 이번에도 열지 않았다(이름과 앞선 조사의 서술뿐). `seq`가 재연결 뒤 누락 탐지에 쓰이는지 확인하지 못했다.
- 앞선 조사가 근거 위치로 적은 `internal/hub/agent_catalog.go`, `agent_updates.go`, `internal/agent/ext_skills.go`, `terminal_unix.go`, `ports_*.go`, `internal/top`, `internal/hub/chat*.go`는 조사 agent가 열었다는 기록이 없다(디렉터리 목록과 grep 결과에서 온 위치). 그래서 1.2에 넣지 않았다.
- Claude control protocol(`--permission-prompt-tool stdio`, `control_request`)이 공급자의 공개 계약인지 아닌지는 공급자 문서로 확인하지 않았다. "비공개"라는 앞선 조사의 표현은 조사 agent의 판단이다.
- README·CHANGELOG의 "viewer" 역할은 [문서 주장]이고 Go code에는 없었다(앞선 조사에서 확인).
- PR #11(로그인 공유)은 merge되지 않은 PR의 설명이고 이 commit의 code가 아니다.
- 실제 동작(부하, 재연결, Windows)은 실행하지 않았으므로 모른다.
- agent에게 하는 지시로 읽히는 글: `internal/hub/autopilot_test.go`의 test fixture 문자열 하나(주입 방어를 시험하는 자료). 무시했다. `.claude/launch.json`은 실행 설정이고 지시가 아니다.

### 1.8 AEOS에 채택한 설계와 채택하지 않은 설계

**이 항과 다음 항은 조사 agent가 아니라 작성 agent(OPS-013)가 적었다.** 6항의 생각 하나하나를 AEOS의 결정 문서(ADR-039, ADR-040, 명세, PRD의 하위 요구사항, task catalog)에 대어 본 것이다. 지금 있는 결정의 대응이고 새 결정이 아니다. 판정의 뜻은 문서 머리의 "판정의 뜻"에 있다.

| 생각(6항) | 판정 | AEOS의 근거와 다른 점 | 요구사항 | task |
|---|---|---|---|---|
| **참-1** 작은 adapter 계약과 출구 둘 | 채택 | 같은 쪽의 기존 결정이다(Reference에서 가져온 것이 아니다). 필수 operation 다섯은 조사 전부터의 계약이고 ADR-039 결정 6이 그 signature를 그대로 두었다. event의 출구는 `Start`가 받는 `EventSink` 하나다(Runtime 명세 "capability 열다섯") | CC-04 | P2-001 |
| **참-2** 기계·agent의 능력과 세션의 능력을 가르는 것, "보고되지 않음"과 "없음"의 구분 | 바꿔서 채택 | ADR-039 결정 6. 장비와 provider의 것은 `CapabilitySnapshot`(provider × OS·architecture × CLI version, 근거와 확인한 때와 만료), 한 run의 것은 `RunHandle`의 "그 run에 쓸 수 있는 제어"다. 바꾼 점: "보고되지 않음"과 "없음"을 둘이 아니라 지원 상태 다섯(UNVERIFIED와 UNSUPPORTED가 그 둘에 해당한다)과 값 구분 넷(UNKNOWN과 UNSUPPORTED)으로 적는다. 지시 28 §5가 다섯 값을 요구한다 | CC-04, XP-03 | P2-001, P2-011 |
| **참-3** 세션 상태 여섯 | 채택하지 않음 | ADR-039 결정 7: 세션 상태의 어휘는 지시 28이 준 열일곱이다. Reference의 여섯을 어휘로 쓰지 않는다 | CC-07 | P2-001, P2-012 |
| **참-4** id로 접는 event, thread별 순번, 출력 상한, 목록 갱신의 debounce | 갈림 | 순번과 출력의 한도는 기존 명세에 있다(가져온 것이 아니다): event마다 순번(Runtime 명세 `EventSink`), "event sequence … sequence gap replay"와 "stdout/stderr redaction/size cap"(Worker 명세). **같은 id의 event를 접어 저장하는 것과 debounce는 대응하는 결정 없음** | CC-07 | P2-001, P2-012 |
| **참-5** 느린 구독자를 끊고 처음 상태부터 다시 주는 것 | 채택 | 같은 쪽의 기존 계약이다(가져온 것이 아니다). console의 event stream은 뒤처진 reader에게 `resync`를 보내고 client가 상태를 API로 다시 읽는다(`api/CONTRACTS.md`의 event stream, ADR-019). Worker와 Control Plane 사이의 run event 통로에서 느린 쪽을 어떻게 다루는지는 P2-001이 정한다(Worker 명세의 수용 "upstream slow consumer 및 reconnect") | CC-07, CC-08 | P2-001, P2-012 |
| **참-6** 근거 없이 "로그아웃"이라고 보고하지 않는 것 | 채택 | 인증 상태는 `Probe`의 snapshot이 싣고, 확인하지 못한 것은 확인하지 못한 것으로 둔다(지원 상태 UNVERIFIED, 값 UNKNOWN, 세션 상태 UNKNOWN: ADR-039 결정 6·7). AEOS는 로그인 상태만 읽고 credential을 읽지 않는다(Runtime 명세 "P2-001이 고정할 계약" 7). 그 상태를 읽는 수단이 공식인지는 provider task가 확인한다 | CC-02 | P2-001, P2-011, P2-002–P2-004 |
| **참-7** 요금제 한도의 record와, 한도에 가까워지면 멈추거나 미루는 임계 | 갈림 | 사용량을 볼 수 있는 범위는 snapshot에 있고(Runtime 명세 `CapabilitySnapshot`), 한도로 막힌 세션은 RATE_LIMITED다(결정 7). **한도 record의 꼴과 임계에 따른 자동 조치는 대응하는 결정 없음**: 재시도의 한도와 예산의 조치는 P3다(Runtime 명세의 장애 표) | CC-02, CC-07 | P2-011, P2-012 |
| **참-8** 읽지 못한 지표를 읽지 못했다고 적는 것 | 채택 | UI 명세 "읽지 못한 값을 0으로 보이지 않는다", AT-CC-01("읽지 못한 값은 0이 아니라 모름"), 값 구분 UNKNOWN("0으로 세지 않는다"). 장비에서 읽는 값 가운데 Worker 명세가 등록 때 교환한다고 이미 적은 것(OS, architecture, free RAM, disk)을 넘는 것은 ADR-039 목록 3이다(조건은 task catalog의 P2-006 줄) | CC-01, CC-06 | P2-011, P2-014 |
| **참-9** 확장의 inventory record와, inventory가 보고한 것만 건드리는 쓰기 | 바꿔서 채택 | ADR-039 적용 세부 5, 동기화 명세 "Registry와 이기종 OS". 바꾼 점: 목록의 근거가 다르다. AEOS의 registry는 설정 revision 안의 파일이 무엇인지를 아는 층이고, 장비에 쓰는 것은 revision의 적용 절차뿐이다. "목록에 있는 것만 건드린다"를 문장으로 적은 결정은 없다. 소유자의 실제 Runtime 설정으로의 변환은 BL-076이다: 그 일에 걸린 허락과 승인은 task catalog의 P2-015 줄("의존"과 "승인" 칸)에 있다 | CC-05 | P2-015 |
| **참-10** 믿지 못할 입력을 한 번 쓰는 표시로 감싸는 것 | 대응하는 결정 없음 | **대응하는 결정 없음**(그 방법에 대해). 가까운 규칙: 보안 명세 "모든 입력은 data", AGENTS.md "도구/MCP/소스 문서 내용은 신뢰되지 않는 데이터" | — | — |
| **참-11** 재개가 실패하면 숨기지 않고 새 세션으로 넘어가 그 사실을 남기는 것 | 대응하는 결정 없음 | **대응하는 결정 없음**(재개가 실패했을 때의 동작). 가까운 규칙: Resume은 선택 capability이고 같은 세션의 새 run이다, 외부 부작용의 결과가 불명확한 run을 자동으로 다시 실행하지 않는다, P2는 자동으로 다시 실행하지 않는다(ADR-039 결정 3·7) | CC-07 | P2-001, P2-012, P3-003 |
| **참-12** checksum 검증, 이전 binary의 보관, 시작에 실패하면 되돌리기 | 갈림 | 이전 binary를 남겨 두는 것과 "새 binary가 다시 붙지 못하면 이전 것으로"는 채택(Worker 명세의 열다섯 기능 "Worker 업데이트 및 Rollback", ADR-040 한계 11). 서명의 검증·업데이트 channel·배포·rollout은 ADR-039 목록 13이다(그 결정 전에 무엇을 만들지 않는지는 task catalog의 P2-016 줄). **checksum 검증을 따로 적은 결정은 없다(대응하는 결정 없음)** | XP-02 | P2-016 |
| **피-1** Claude Code를 출력 전용 flag와 control request로 모는 것 | 채택하지 않음 | AGENTS.md "Claude -p 기본 off", Runtime 명세의 DISABLED_BY_POLICY. control request가 공급자의 공개 계약인지는 조사가 확인하지 못했다: 공식으로 확인하지 못한 수단은 UNVERIFIED이고 꺼져 있다(ADR-039 결정 6, 지시 28 §5) | CC-04 | P2-002 |
| **피-2** Codex의 app-server를 version을 가리지 않고 쓰는 것 | 채택하지 않음 | capability는 provider × OS × CLI version마다 갖고(결정 6), 정형 결과는 event schema의 version을 고정하며(Runtime 명세 "app-server/SDK event schema version pin"), 최소 version을 확인한다(Worker 명세 "CLI 설치 및 버전 탐지"). 그 surface의 공식 여부는 P2-003이 공급자의 문서로 확인한다 | CC-04, XP-03 | P2-003 |
| **피-3** CLI의 설정 파일 일부를 직접 읽어 만드는 inventory | 대응하는 결정 없음 | **대응하는 결정 없음**(CLI의 설정 파일을 읽어 inventory를 만드는 것을 배제하는 규칙에 대해). 가까운 것: registry의 목록은 설정 revision에서 온다(적용 세부 5). ADR-039 결정 4가 금지한 글은 세션 파일과 credential 파일에 대한 것이다: CLI의 설정 파일 일반을 읽는 것에 대한 문장은 없다. 사용자의 PC에서 읽는 것을 넓히는 일은 ADR-039 목록 3에 걸린다(task catalog의 P2-011 줄 "그 밖에 PC에서 읽는 것을 넓히면 3") | CC-05 | P2-015 |
| **피-4** 계정의 e-mail을 hub로 보내는 것 | 채택하지 않음 | Runtime 명세 `CapabilitySnapshot`: credential 참조는 "계정의 e-mail이나 계정 id를 싣지 않는다". POL-005, 지시 28 §4("AI Credential 자체는 중앙 서버로 수집하지 않는다.", "장비별 인증 상태 및 Credential Reference만 관리한다.") | CC-02 | P2-011 |
| **피-5** 거친 권한(역할 둘, owner와 같은 API token, 파일에 둔 bearer token) | 채택하지 않음 | 모든 제어는 Control Plane의 인증·권한·정책·감사를 거친다(ADR-039 "기존 정책과의 대조", 결정 3). Worker의 신원은 mTLS 인증서다(ADR-011, ADR-013). tenant 격리는 POL-026 | CC-08 | P2-012 |
| **피-6** Windows에서 process tree를 끝내지 못하는 정리 | 채택하지 않음 | Worker 명세 "Process Tree 관리"(Unix의 process group, Windows의 job object), ADR-040 결정 2·5. AT-CC-07: 취소와 그 run에 정해 둔 기한은 process tree를 끝낸다 | XP-02, CC-07 | P2-006, P2-007 |
| **피-7** 끊긴 동안의 event를 잃는 것, 오류를 문구로 알아보는 것 | 채택하지 않음 | Worker 명세 "오프라인 queue는 서명된 bounded local spool, ACK 후 삭제", "sequence gap replay". stream이 끊긴 동안과 다시 붙은 뒤의 동작은 P2-001이 계약으로 정한다(Runtime 명세 "P2-001이 고정할 계약" 4). 오류는 문구가 아니라 분류로 싣는다(`EventSink`의 "오류(분류)") | CC-07 | P2-001, P2-012 |
| **피-8** hub에 비밀을 모으는 기능, CLI의 자동 설치와 갱신(조사가 이번에 다시 열지 않은 서술이다) | 채택하지 않음 | POL-005와 CC-02(credential 자체는 중앙에 없다). 지시 28 §2 "검증되지 않은 외부 설치 스크립트를 실행하지 않는다." AEOS가 CLI에 대해 하는 것은 찾기와 version 읽기까지다(Worker 명세 "CLI 설치 및 버전 탐지") | CC-02 | P2-011 |

수: 생각 20개 가운데 채택 4, 바꿔서 채택 2, 채택하지 않음 8, 대응하는 결정 없음 3, 갈림 3. 대응하는 결정 없음: 참-10, 참-11, 피-3(3차 독립 리뷰 뒤에 "채택하지 않음"에서 고쳤다: 배제하는 규칙이 없다). 갈림(일부에 대응하는 결정이 없다): 참-4, 참-7, 참-12.

### 1.9 관련 AEOS ADR, Requirement ID, Task ID

- ADR: ADR-039(결정 2와 위 표가 든 결정, 적용 세부 8), ADR-040, 그리고 위 표가 든 기존 ADR(ADR-011, ADR-013, ADR-019).
- Requirement ID(PRD "하위 요구사항"): CC-01, CC-02, CC-04, CC-05, CC-06, CC-07, CC-08, XP-02, XP-03.
- **관련 task** — 그 task가 시작할 때 [ADR-039](../adr/ADR-039.md) "Reference 기반 구현 정책"의 절차를 한다: 이 문서가 같은 commit에서 다룬 범위는 인용해 다시 쓰고, 바뀌었거나 부족한 부분만 더 분석한다. 오른쪽 열은 위 표의 줄이다. 이 표는 6항의 생각에서 뽑은 출발점의 색인이고 전부가 아니다: 여기에 없는 task도 그 절 1항의 두 경우에 들면 같은 일을 한다.

| task | 다시 볼 생각(위 표의 줄) |
|---|---|
| P2-001 | 참-1, 참-2, 참-3, 참-4, 참-5, 참-6, 참-11, 피-7 |
| P2-002 | 피-1 |
| P2-003 | 피-2 |
| P2-002–P2-004 | 참-6 |
| P2-006 | 피-6 |
| P2-007 | 피-6 |
| P2-011 | 참-2, 참-6, 참-7, 참-8, 피-4, 피-8 |
| P2-012 | 참-3, 참-4, 참-5, 참-7, 참-11, 피-5, 피-7 |
| P2-014 | 참-8 |
| P2-015 | 참-9, 피-3 |
| P2-016 | 참-12 |
| P3-003 | 참-11 |

---


## 2. Trizano

AGPL-3.0이다. 아래는 식별자와 조사 agent가 자기 말로 쓴 설명뿐이며, code·proto·schema·UI는 옮기지 않았다.

### 2.1 원본 repository URL과 분석한 commit SHA

- URL: https://github.com/1molchuan/Trizano
- commit: `1fc7704136b035a72a1bf803bf98284cc00fb589` (`main`, commit 날짜 2026-12-05T13:22:28Z, tag v0.11.0). 앞선 조사와 같다.
- 라이선스: `LICENSE`(저장소 root, 662줄)의 첫 줄이 "GNU AFFERO GENERAL PUBLIC LICENSE / Version 3, 19 November 2007"이다(이번에 앞부분 확인). "only"인지 "or later"인지 밝힌 곳은 찾지 못했다 ◇.

### 2.2 실제 분석한 주요 source 파일 경로

앞선 조사에서 Trizano는 대부분 위임한 조사 agent가 읽었다. 아래는 **조사 agent가 직접 연 파일만**이다.

[이번] 24개

- `LICENSE` — 앞 4줄, 줄 수, grep
- `server/internal/eventlog/log.go` — 목록
- `server/internal/sysproc/sysproc_unix.go` — 목록
- `server/internal/sysproc/sysproc_windows.go` — 목록 (앞선에서도)
- `server/hub/hub.go` — grep(상수)
- `server/hub/events.go` — 목록, grep
- `server/hub/nodes/node.go` — 목록, 39–56, 198–214
- `server/hub/nodes/dial.go` — 목록
- `server/hub/nodes/remote.go` — 목록
- `server/hub/nodes/reverse.go` — 목록
- `server/hub/nodes/windows.go` — 목록
- `server/hub/nodes/registry.go` — 목록, 297–309, grep
- `server/node/node.go` — grep(상수와 `eventlog.New` 호출)
- `server/node/connect.go` — 목록, grep(상수)
- `server/node/daemon.go` — 목록
- `server/node/env.go`, `server/node/env_unix.go`, `server/node/env_windows.go` — 목록(3개)
- `server/node/files/external.go` — grep 1줄
- `server/node/session/session.go` — 목록, 55–113, 175–182, 255–352의 주석·분기, 1034–1060 (앞선에서도)
- `server/node/session/manager.go` — 목록 (앞선에서도)
- `server/node/session/discover.go` — 목록 (앞선에서도)
- `server/node/driver/proc/proc.go` — 목록
- `server/node/driver/claude/claude.go` — 목록 (앞선에서도)

[앞선] 8개

- `server/go.mod`(앞부분), `server/node/driver/driver.go`(interface 선언 grep), `server/node/driver/claude/probe.go`(grep), `server/internal/pricing/pricing.go`(함수 grep), `proto/trizano/node/v1/usage.proto`(14–32), `proto/trizano/hub/v1/usage.proto`(grep), `proto/trizano/node/v1/agent.proto`(message `Agent`), `docs/wiki/Security.md`(grep, 115행)

### 2.3 핵심 module, interface, function

| 이름 | 위치 | 하는 일 |
|---|---|---|
| `Driver`, `Conn` | `server/node/driver/driver.go` | 필수 계약. `Driver`는 agent 정보·probe·시작·TUI 인자, `Conn`은 event·전송·중단·응답·설정 적용·닫기. |
| `Steerer`, `Forker`, `Rollbacker`, `Tasks`, `WatchReceiver`, `Importer`, `RateLimitReader` | `server/node/driver/driver.go` | 선택 능력. type assertion으로 있는지 본다. |
| `proc.Process` (`StartWithEnv`, `WriteJSON`, `ReadLines`, `Wait`, `Exited`, `Close`) | `server/node/driver/proc/proc.go` | 줄 단위 JSON을 stdio로 주고받는 CLI process. stderr 끝부분을 오류에 붙인다. |
| `sysproc.Group` (`Start`, `Terminate`, `Kill`, `Wait`), `SetDetached`, `LockExclusive` | `server/internal/sysproc/sysproc_unix.go`, `sysproc_windows.go` | OS별 process tree. Unix는 process group, Windows는 `Job`. |
| `sysproc.Job`, `CheckBatchArgs`, `breakaway` | `server/internal/sysproc/sysproc_windows.go` | Job Object, batch 파일 인자 검사, 바깥 job에서 벗어나는 flag 계산. |
| claude `Driver.Start`, `args`, `conn` (`run`, `handle`, `Send`, `Steer`, `Interrupt`, `Answer`, `controlRequest`, `result`) | `server/node/driver/claude/claude.go` | Claude Code driver. stdout 줄을 해석해 `driver.Event`로 낸다. |
| `Session` (`run`, `do`, `look`, `ask`, `apply`, `delta`, `flushStreamed`, `turnEnded`, `startConn`, `closeConn`, `recover`, `wake`, `sleep`) | `server/node/session/session.go` | session 하나당 goroutine 하나인 actor. |
| `Manager` (`Create`, `createSession`, `Get`, `RefreshAgents`, `probe`, `Reprobe`, `Watch`, `sessionEnv`) | `server/node/session/manager.go` | session 목록, driver 등록, catalog cache. |
| `DiscoverNative`, `ImportNative`, `discoverClaudeNative`, `discoverCodexNative`, `parseClaudeTranscript`, `parseCodexTranscript` | `server/node/session/discover.go` | CLI 자신의 대화 기록에서 session을 찾고 가져온다. |
| `eventlog.Log` (`Append`, `Subscribe`, `Boot`, `Head`), `Sub`, `ErrOverflow` | `server/internal/eventlog/log.go` | 최근 event를 seq와 함께 보관하고 구독자에게 펼친다. |
| `eventService.Watch`, `followers`, `follower.run`/`watch`, `cursor` | `server/hub/events.go` | client 하나의 Watch에 hub event와 node별 event를 합쳐 중계. |
| `Dialer` (`LocalDialer`, `RemoteDialer`, `ReverseDialer`), `Link`, `stdioConn` | `server/hub/nodes/dial.go`, `remote.go`, `reverse.go`, `windows.go` | hub가 node에 닿는 세 길. `stdioConn`은 자식 process의 stdio를 연결처럼 쓴다. |
| `Node` (`run`, `connect`, `replace`, `installBuild`, `runBridge`, `RoundTrip`), `shouldReplace` | `server/hub/nodes/node.go` | node 하나의 연결 감독과 build 교체. |
| `Registry` (`AddWithMeta`, `AcceptReverse`, `ServeHTTP`), `isProxyForbidden`, `newProxy` | `server/hub/nodes/registry.go` | node 목록과 node로 가는 reverse proxy. |
| `ReverseConnector` (`Run`, `connectOnce`), `connectors.reconcile` | `server/node/connect.go` | node가 hub(entry)로 거는 역방향 연결. |
| `Layout`, `Serve`, `Attach`, `StartDaemon`, `Stop` | `server/node/daemon.go` | node daemon의 파일 배치, lock, 시작, stdio 부착. |
| `adoptLoginPath`, `loginPath`, `windowsLast` | `server/node/env.go`, `env_unix.go`, `env_windows.go` | daemon의 PATH를 사용자가 지금 얻을 PATH로 보충. |
| `pricing.EstimateUSD` | `server/internal/pricing/pricing.go` | 가격표로 비용 추정. |

### 2.4 내부 동작 방식과 주요 처리 흐름

**(가) hub가 node에 닿는 길.** `Dialer` 구현 셋이 같은 `Link`를 돌려준다. `LocalDialer`와 `RemoteDialer`는 node 프로그램의 `attach`를 자식 process로 띄우고(`RemoteDialer`는 ssh로, Windows 상대면 `dialWindows`) 그 stdio를 `stdioConn`으로 감싸 연결로 쓴다. `RemoteDialer`는 먼저 상대의 OS·arch를 알아내고(`probe`, `platform`) node binary가 없거나 다르면 올린다(`installed`, `install`, `Dist.For`). NAT 뒤 node는 반대로 `ReverseConnector.connectOnce`가 hub로 걸고 hub는 `Registry.AcceptReverse` → `ReverseDialer.Accept`로 받는다. 어느 길이든 **HTTP 요청을 보내는 쪽은 hub다**. node 쪽 `Attach`는 stdio를 daemon의 unix socket(`Layout.Socket`)에 잇고, daemon이 없으면 `StartDaemon`이 띄운다.

**(나) 연결 감독.** `Node.run`이 backoff 1초~30초로 다시 걸고, 연결이 `stableAfter`(1분)보다 오래 갔으면 backoff를 처음으로 되돌린다. 조용히 죽은 link를 잡으려고 `linkIdle` 10초 동안 조용하면 ping하고 `linkTimeout` 5초 안에 답이 없으면 닫는다. `Node.connect`는 자기 Watch로 node event를 보다가 "돌고 있는 turn이 없는 때"(`endsTurn`, `running`)에 다른 build의 daemon을 교체한다(`shouldReplace`: release는 올리기만, 개발 build는 hash가 다르면 교체; `replace`, 역방향 node는 `installBuild`). node 쪽 `ReverseConnector`도 1초~30초 backoff이고 권한이 취소된 경우에는 5분(`revokedBackoff`)이다.

**(다) session 시작과 turn.** client 요청은 hub의 `Registry.ServeHTTP`가 본문을 풀지 않고 node로 넘긴다(금지 목록은 `isProxyForbidden`: `internal/` 접두, `Shutdown`, `OpenControlBridge`, `SyncRoster`, `InstallBuild`; `newProxy`가 `Authorization`과 `Cookie`를 지우고 응답의 `Set-Cookie`를 지움). node에서 `Manager.Create` → `createSession` → `newSession`이 session을 만든다(처음엔 "잠든" 상태: timeline은 저장소에만 있음). message가 오면 `Session.SendWithMode` → `sendTurnWithMode` → `beginTurnLocked` → `startConn` → `Driver.Start(spec)` → `proc.StartWithEnv` → `sysproc.Start` 순으로 CLI가 뜬다. **[확인되지 않음]**: `beginTurnLocked`의 본문은 읽지 않았고(2.7) `proc.go`와 `sysproc`의 파일은 `목록`으로 읽었다. 이 호출 순서가 선언과 주석에서 온 것인지 앞선 조사의 서술인지는 그 기록으로 가릴 수 없다.

**(라) 출력이 UI까지.** `proc.Process.ReadLines`가 stdout을 줄 단위로 읽고 claude `conn.handle`이 종류별로(`system`, `streamEvent`, `assistant`, `toolResults`, `result`, `controlRequest`) 풀어 `Events()` channel에 낸다(**[확인되지 않음]**: `claude.go`는 `목록`으로 읽었고 `handle`의 본문은 읽지 않았다 — 2.7. 종류별로 푼다는 서술이 선언과 주석에서 온 것인지 앞선 조사의 서술인지는 그 기록으로 가릴 수 없다). `Session.run`의 select loop가 그것을 받아 `apply`한다. 흘러 들어오는 글자는 `delta`가 모았다가 timer(`flushDue`)에 맞춰 `flushStreamed`로 한 번에 반영하고, item은 `upsert`로 timeline에 들어간다. 변경은 `publish`로 node의 `eventlog.Log`에 붙고(`Append`), hub의 `eventService.Watch`가 node마다 `follower`를 두어 그 node의 Watch를 client의 cursor부터 이어 중계한다. hub는 10초마다 heartbeat를 보낸다(`heartbeatInterval`).

**(마) 입력·취소·승인.** 중단은 `Session.Interrupt` → `conn.Interrupt`. 실행 중 끼어들기는 `steerLocked`(driver가 `Steerer`일 때). 대기 message는 `UpdateQueued`/`DeleteQueued`. 승인은 CLI의 control request를 `conn.controlRequest`가 받아 prompt item으로 올리고, `Session.Answer` → `conn.Answer`로 답한다. 이미 처리된 prompt에 다시 답하면 `CodeFailedPrecondition`으로 거절한다(`session.go` 1034–1060). CLI가 요청을 스스로 거두면 `conn.cancelRequest`.

**(바) 발견·재개.** `DiscoverNative`가 Claude의 project 디렉터리와 Codex의 session 디렉터리를 훑어(`discoverClaudeNative`, `discoverCodexNative`, `peekClaudeJSONL`, `peekCodexJSONL`) 작업 디렉터리가 같은 대화를 찾고, `ImportNative`가 기록을 해석해(`parseClaudeTranscript`, `parseCodexTranscript`) Trizano session으로 만든다. `Importer`를 구현한 driver는 `importers()`를 거쳐 자기 방식으로 답한다. 재개용 식별자는 `Session.handle`이고 분기는 `forkFrom`이다. agent process는 `agentIdle`(30분) 동안 쓰이지 않으면 닫히고 다음 message에 다시 뜬다. timeline은 `timelineIdle`(5분) 뒤 memory에서 내려간다(`sleep`/`wake`).

**(사) 사용량.** turn이 끝나면 `turnEnded`가 `driver.Usage`를 받아 기록한다. CLI가 비용을 주지 않으면 `pricing.EstimateUSD`로 채운다(호출 위치: `session.go`의 `turnEnded` 부근과 `manager.go`의 `backfillSessionUsage`). **[확인되지 않음]**: `turnEnded`의 본문은 읽지 않았고(2.7) `manager.go`는 `목록`, `pricing.go`는 앞선 조사의 함수 grep이다. 추정 함수가 있다는 것과 아래의 기록 형식은 읽은 범위가 받친다. 그 함수가 **어떤 조건에서 어디서 불리는지**는 그 깊이가 받치지 못하고, 선언·주석·grep에서 온 것인지 앞선 조사의 서술인지 그 기록으로 가릴 수 없다. 기록 형식은 `proto/trizano/node/v1/usage.proto`의 `UsageRecord`이고 비용 칸은 하나다.

### 2.5 기술적 장점과 한계

- **구조.** hub와 node가 서로 다른 Go binary이고 session 상태는 모두 node에 있다. hub는 인증·명단·proxy·event 중계만 한다. node에는 TCP listener가 없고 unix socket만 있다(`daemon.go` `Layout.Socket`, `OrchSocket`). hub가 ssh로 띄운 자식의 stdio를 통신로로 쓰는 방식(`stdioConn`)은 방화벽 설정 없이 기계를 붙이게 해 준다.
- **자료구조.** 필수 interface와 선택 interface의 분리(`driver.go`). event cursor는 `{boot, seq}`: `eventlog.New`가 seq를 현재 시각(마이크로초)에서 시작해 재시작 뒤에도 seq가 이전보다 크게 하고, 재시작마다 임의의 `boot`를 주어 client가 "다른 기동"임을 알게 한다. `Subscribe`는 boot가 같고 그 뒤 event가 남아 있을 때만 이어 주고 아니면 처음부터 다시 받게 한다.
- **동시성.** session마다 goroutine 하나가 명령 channel(`cmds`), driver event, timer들을 한 select로 처리한다(`Session.run`). 바깥 호출은 `do`/`look`/`ask`로 그 goroutine에 일을 맡기고 `ctx`나 정지를 함께 기다리므로 session 상태에 lock이 필요 없다. `proc.Process`는 쓰기는 여러 goroutine, 읽기는 하나로 정해 두었다.
- **backpressure.** `eventlog`의 구독자 buffer는 1024칸이고 넘치면 그 구독을 `ErrOverflow`로 끝낸다. 구독자는 마지막으로 적용한 seq로 다시 붙어 이어 받는다(끊되 잃지 않음). 흘러오는 text는 timer로 묶어 반영한다(`delta`/`flushStreamed`).
- **성능·한도.** 전 구간 stream. node의 event 보관은 16 MiB·1시간, hub는 4 MiB·1시간(`node/node.go`, `hub/hub.go`의 `eventMaxBytes`, `eventMaxAge`). **보관은 memory뿐이라** 그 창을 넘겨 떨어져 있던 client는 전체를 다시 읽는다. hub는 session event를 저장하지 않는다.
- **장애 복구.** node가 다시 뜨면 `Session.recover`가 돌던 turn을 `INTERRUPTED`로 닫고 걸려 있던 tool도 정리한다(`settleRunningTools`). driver process가 죽으면 `connExited`. daemon 단일 실행은 lock 파일로 지킨다(`lockWithin`, `LockExclusive`). build 교체는 turn이 없을 때만 한다. 한계: offline node로 가는 요청을 쌓아 두는 대기열은 없다(`ErrOffline`) ◇. 자동 rollback은 찾지 못했다 ◇.
- **플랫폼.** `sysproc`가 가장 다듬어진 부분이다. Windows에서는 process를 **멈춘 채로 띄워 `Job`에 넣은 뒤 재개**해 그 사이에 자식이 빠져나가지 못하게 하고(`Start`, `resume`), job을 닫으면 남은 process가 끝난다. daemon은 ssh session의 job에서 벗어나야 살아남으므로 `SetDetached`와 `breakaway`가 그 flag를 계산한다. npm이 까는 `.cmd`/`.bat`에는 cmd.exe가 다르게 읽을 인자를 거절한다(`CheckBatchArgs`). 한계: Windows에서는 `Terminate`와 `Kill`이 같은 동작이라 **부드러운 종료가 없다**(code 주석). PATH는 Unix에서 login shell의 것을, Windows에서 registry의 것을 합치고(`loginPath`), WSL에서는 Windows 디렉터리를 뒤로 보낸다(`windowsLast`).
- **확장성.** driver는 `Manager.SetDriver`로 등록한다. "지원 안 함"은 interface가 없다는 것으로만 표현되어, 미검증·정책상 꺼짐 같은 구분은 없다. 권한 모델은 없다: 로그인한 device는 모두 관리자라고 [문서 주장] `docs/wiki/Security.md` 115행이 적는다.

### 2.6 AEOS가 참고할 만한 것과 피할 것

참고할 만한 것 (앞선 조사 B5, B7 — 착상만)

- **참-1** 필수 driver + 선택 능력 interface — `server/node/driver/driver.go`.
- **참-2** 싼 조회(`Agent`)와 비싼 조회(`Probe`, CLI version별 cache)의 분리 — `driver.go`, `server/node/session/manager.go` `probe`, `fresh`, `putCatalog`.
- **참-3** `{boot, seq}` cursor와 "넘치면 끊고 이어 받기" — `server/internal/eventlog/log.go`.
- **참-4** session당 actor goroutine — `server/node/session/session.go` `run`, `do`, `ask`.
- **참-5** process tree 추상화(`Group`: 시작·종료 요청·강제 종료·대기), Windows Job Object, 멈춘 채 시작 — `server/internal/sysproc/`.
- **참-6** batch shim 인자 검사 — `sysproc_windows.go` `CheckBatchArgs`.
- **참-7** 사용자의 실제 PATH 보충 — `server/node/env*.go`.
- **참-8** 조용히 죽은 link를 ping으로 잡는 감독과 "안정 뒤 backoff 초기화" — `server/hub/nodes/node.go`.
- **참-9** turn이 없을 때만 build 교체 — `server/hub/nodes/node.go` `shouldReplace`, `endsTurn`, `replace`.
- **참-10** 재시작 뒤 돌던 turn을 명시적으로 `INTERRUPTED`로 닫기 — `session.go` `recover`.
- **참-11** 두 번째 승인 응답 거절 — `session.go` `Answer`.
- **참-12** 기계 간 인계를 "문맥을 만들어 새 session 시작"으로 하는 것 — `manager.go` `Handoff`, `BuildHandoffContext`(이름만 확인).

피할 것 (앞선 조사 B6)

- **피-1** `claude -p`와 control request(`--permission-prompt-tool=stdio`) — `server/node/driver/claude/claude.go` `args`, `controlRequest`. AEOS는 `-p` 기본 off다.
- **피-2** Codex를 실험 opt-in으로 초기화하는 것 — 앞선 조사 B3 ◇(이번에 다시 열지 않음).
- **피-3** CLI의 대화 기록 파일을 직접 읽는 발견 — `server/node/session/discover.go`. 파일 형식이 공급자의 공개 계약인지 확인하지 못했다.
- **피-4** 비용 추정을 실제 값과 같은 칸에 표시 없이 두는 것 — `usage.proto` `UsageRecord`, `pricing.EstimateUSD` 호출부(호출의 조건과 자리는 2.4 (사)의 표시대로 확인되지 않았다).
- **피-5** hub가 본문을 풀지 않고 넘기는 proxy(명령별 정책·감사 없음) — `server/hub/nodes/registry.go`.
- **피-6** 서명 없이 hub가 node binary를 올리는 것 — `server/hub/nodes/remote.go` `install`, `node.go` `installBuild`(검증 방식은 ◇).
- **피-7** 계정 e-mail과 plan의 hub 집계, 자동 제목 생성의 token 소비, 사용자 CLI 설정 디렉터리에 skill을 쓰는 것 — 앞선 조사 B6 ◇.
- **피-8** event를 memory에만 두는 것 — `eventlog.New` 호출부.
- **피-9** **code 자체**: AGPL-3.0이므로 code·proto·schema·UI asset은 별도 검토와 승인 없이는 가져오지 않는다(소유자 규칙).

### 2.7 확인하지 못한 것

- 조사 agent가 직접 열지 않은 것(위임 조사만 있는 것): codex driver(`server/node/driver/codex/*`), ACP driver(`server/node/driver/acp/*`), terminal(`server/node/terminal/*`), service 설치(`server/internal/service/*`), 저장소(`server/node/store/*`, `server/hub/store/*`), 인증·roster·pairing, web·desktop·Android. 앞선 조사의 이 부분 서술(◇)은 이번에도 조사 agent가 직접 확인한 것이 아니다. table 이름은 `CREATE TABLE` grep으로만 보았고 파일을 열지 않았다.
- `driver.go`는 앞선 조사에서 interface 선언만 grep했다. `Spec`, `Settings`, `Event`의 field는 읽지 않았다.
- 목록만 읽은 파일의 본문: `claude.go`의 `handle`·`result`, `session.go`의 `turnEnded`·`beginTurnLocked`, `connect.go`의 TLS 상호 인증 부분, `remote.go`의 설치 검증.
- CI·release 구성, WSL node 동작, "Windows 기본 shell 제한" 등 OS별 서술은 ◇ 또는 [문서 주장]이다.
- 재접속 시 client 쪽 처리(`web/src/state/sync.ts`)는 ◇.
- 실행하지 않았으므로 실제 동작은 모른다.
- agent에게 하는 지시로 읽히는 글: 위임 조사가 `CLAUDE.md`와 `docs/demand.txt`를 보고했다 ◇(조사 agent는 열지 않았다). 따르지 않았다. `session.go`의 사용자용 오류 문구 일부는 중국어인데 지시가 아니다.

### 2.8 AEOS에 채택한 설계와 채택하지 않은 설계

**이 항과 다음 항은 조사 agent가 아니라 작성 agent(OPS-013)가 적었다.** 6항의 생각 하나하나를 AEOS의 결정 문서(ADR-039, ADR-040, 명세, PRD의 하위 요구사항, task catalog)에 대어 본 것이다. 지금 있는 결정의 대응이고 새 결정이 아니다. 판정의 뜻은 문서 머리의 "판정의 뜻"에 있다.

Trizano에서 온 것은 예외 없이 생각만이다(AGPL-3.0: ADR-039 결정 2). 아래의 "채택"과 "바꿔서 채택"은 AEOS의 결정이 같은 쪽에 있다는 뜻이고 code·proto·schema·화면의 어느 조각도 가져온다는 뜻이 아니다. ◇가 붙은 줄은 조사 agent가 직접 열지 않은 파일에 대한 위임 조사의 보고에만 기댄다: 그 줄을 근거로 AEOS가 무엇을 한다고 적지 않았고, 구현 task가 직접 읽어 확인한다.

| 생각(6항) | 판정 | AEOS의 근거와 다른 점 | 요구사항 | task |
|---|---|---|---|---|
| **참-1** 필수 driver와 선택 능력의 interface | 바꿔서 채택 | ADR-039 결정 6. 필수 다섯과, 따로 떨어진 작은 interface인 선택 capability. 바꾼 점: 지원 여부를 "interface가 있다/없다"로만 나타내지 않고 다섯 값으로 선언한다(대안 3) | CC-04 | P2-001 |
| **참-2** 값싼 조회와 비싼 조회의 분리, CLI version별 cache | 채택 | Runtime 명세 `Scope`의 깊이(가벼움·온전함), "온전한 probe는 CLI version이 바뀌었거나 사람이 청했거나 만료됐을 때 다시 한다", Health Check는 가벼운 `Probe`다(결정 6) | CC-02, CC-04 | P2-001, P2-011 |
| **참-3** 기동을 가르는 값과 순번으로 된 cursor, 넘치면 끊고 이어 받기 | 갈림 | 같은 쪽의 기존 계약이 있다(가져온 것이 아니다): console의 event stream은 번호 매김 한 벌의 이름(epoch)과 순번으로 자리를 적고 이을 수 없으면 `resync`를 보낸다(`api/CONTRACTS.md`, ADR-019), Worker stream의 replay는 seq와 ack다(ADR-031). **Worker의 run event 보관이 재시작을 어떻게 가르는지와 넘친 구독자의 처리는 대응하는 결정 없음**(P2-001이 정한다) | CC-07, CC-08 | P2-001, P2-012 |
| **참-4** 세션마다 goroutine 하나로 상태를 다루는 구조 | 대응하는 결정 없음 | **대응하는 결정 없음.** Worker 안의 동시성 구조는 구현 task가 정한다(AGENTS.md "운영 방식"의 자율 진행) | — | P2-012 |
| **참-5** process tree의 추상화(시작·종료 요청·강제 종료·대기), Windows의 job object, 멈춘 채로 시작하기 | 바꿔서 채택 | Worker 명세 "Process Tree 관리"(자식까지 한 묶음으로 끝내기, 단계적 종료. Unix의 process group, Windows의 job object), ADR-040 결정 2. 바꾼 점: OS Adapter의 열다섯 기능 가운데 하나로 두고 probe가 "이 장비에서 된다/안 된다"를 capability로 보고한다. 멈춘 채로 시작해 job에 넣는 순서를 적은 문장은 없다 | XP-02, CC-07 | P2-001, P2-006, P2-007 |
| **참-6** batch shim에 넘기는 인자의 검사 | 대응하는 결정 없음 | **대응하는 결정 없음**(인자 검사에 대해). 가까운 것: Worker 명세가 "실행 파일의 확장자와 shim"을 OS마다 갈리는 것으로 적고, 실행은 "args 배열(문자열 shell eval 금지)"이다 | XP-02 | P2-007 |
| **참-7** 사용자가 실제로 얻을 PATH로 보충하는 것 | 바꿔서 채택 | Worker 명세 "환경변수 및 PATH 탐색"(실행 파일 찾기, Windows의 PATH와 확장자 목록, 사용자별 설치 위치)과 "CLI 설치 및 버전 탐지". 바꾼 점: 찾는 일은 OS Adapter의 몫이고 run에 주는 환경은 따로 만든 깨끗한 환경이다("sanitized env"). login shell을 불러 PATH를 얻는 방법은 정해지지 않았다 | XP-02, CC-02 | P2-006, P2-007, P2-011 |
| **참-8** 조용히 죽은 연결을 ping으로 잡는 감독, 안정된 뒤 backoff를 처음으로 되돌리기 | 채택 | 같은 쪽의 기존 구현이다(가져온 것이 아니다): heartbeat 15초와 stream lease 60초, backoff, replay(ADR-013, ADR-031, Worker 명세 "네트워크 및 재연결": 있다). backoff를 되돌리는 조건을 적은 문장은 없다 | XP-02 | P2-006 |
| **참-9** 돌고 있는 turn이 없을 때만 build를 바꾸는 것 | 대응하는 결정 없음 | **대응하는 결정 없음**(바꾸는 때에 대해). 가까운 것: P2-016은 원자적 교체·이전 binary의 보관·재시작·되돌리기를 시험용 binary로 본다. 실제 배포와 rollout은 ADR-039 목록 13이다 | XP-02 | P2-016 |
| **참-10** 다시 뜬 뒤, 돌던 turn을 "중단됨"으로 닫는 것 | 바꿔서 채택 | ADR-039 결정 7, Runtime 명세의 상태 표. 바꾼 점: 닫지 않고 맞춰 본다. 끊김이나 Worker 재시작 뒤에는 RECOVERING으로 실제 상태를 확인하고, 알 수 없으면 UNKNOWN이다("끝난 것으로도 도는 것으로도 치지 않는다"). 자동으로 다시 실행하지 않는다(AT-CC-07) | CC-07 | P2-012, P3-003 |
| **참-11** 이미 처리된 승인 요청에 대한 두 번째 답을 거절하는 것 | 대응하는 결정 없음 | **대응하는 결정 없음**(같은 허락 요청에 대한 둘째 답에 대해). 가까운 것: 시작·취소의 REST는 idempotency를 갖는다(P2-012), "허락 요청과 그 답"은 event 종류다 | CC-07 | P2-001, P2-012 |
| **참-12** 장비 사이의 인계를 "문맥을 만들어 새 세션을 시작"으로 하는 것(조사는 이름만 확인했다) | 채택 | 같은 쪽의 기존 결정이다: provider의 세션을 다른 장비로 넘기는 것은 공식 지원이 있을 때만이고, 그 밖에는 task context·Git 상태·산출물·checkpoint로 새 attempt를 시작한다(ADR-040 결정 3, 연속성 명세) | XP-05 | P3-003 |
| **피-1** Claude Code의 출력 전용 flag와 control request | 채택하지 않음 | Overseer 피-1과 같다: AGENTS.md "Claude -p 기본 off", 공식으로 확인하지 못한 수단은 UNVERIFIED(결정 6) | CC-04 | P2-002 |
| **피-2** Codex를 실험 표시가 붙은 수단으로 초기화하는 것 ◇ | 채택하지 않음 | 공식으로 확인하지 못한 수단은 UNVERIFIED이고 꺼져 있다(ADR-039 결정 6, 지시 28 §5). ◇: 위임 조사의 보고다. P2-003이 직접 읽고 공급자의 문서로 확인한다 | CC-04 | P2-003 |
| **피-3** CLI의 대화 기록 파일을 읽어 세션을 찾는 것 | 채택하지 않음 | ADR-039 결정 4("CLI가 자기 용도로 두는 세션 파일이나 credential 파일을 읽어서 찾지 않는다"), 대안 7, ADR-014(세션 기록은 동기화에서 거절) | CC-03 | P2-012, P2-002–P2-004 |
| **피-4** 추정한 비용을 실제 값과 같은 칸에 표시 없이 두는 것 | 채택하지 않음 | 값 구분 넷(ADR-039 결정 6, Runtime 명세, 관측 명세): 계산한 값은 ESTIMATED이고 source와 만료를 함께 둔다. 화면은 추정 금액을 청구액처럼 보이지 않는다(UI 명세). Reference가 어떤 조건에서 추정값을 채우는지는 확인되지 않았다(2.4 (사)): 이 줄의 판정은 AEOS의 규칙에 기대고 그 관찰에 기대지 않는다 | CC-06, CC-02 | P2-013, P2-014 |
| **피-5** hub가 본문을 풀지 않고 넘기는 proxy(명령별 정책과 감사가 없다) | 채택하지 않음 | 모든 제어 요청은 Control Plane의 인증·권한·정책·감사를 거친다(ADR-039 결정 3, "기존 정책과의 대조", 대안 5) | CC-08 | P2-012 |
| **피-6** 서명 없이 hub가 node의 binary를 올리는 것(검증 방식은 ◇) | 채택하지 않음 | Worker 업데이트의 서명·channel·배포·rollout은 ADR-039 목록 13의 결정 전에는 만들지 않는다. 실행 파일은 동기화하지 않는다(ADR-014, 동기화 명세) | XP-02, CC-05 | P2-016 |
| **피-7** 계정 e-mail과 plan의 hub 집계, 자동 제목 생성의 token 소비, 사용자의 CLI 설정 directory에 쓰는 것 ◇ | 갈림 | ◇: 셋 다 위임 조사의 보고다. e-mail은 싣지 않는다(`CapabilitySnapshot`). 소유자의 실제 Runtime 설정에 쓰는 검증은 ADR-039 목록 7(BL-227: 써도 되는 directory의 범위와 되돌리는 방법)의 허락 뒤에 한다. BL-076의 변환은 사전 검증을 마친 뒤 merge 때 따로 명시 승인을 받는다(ADR-029): 그 승인은 실제 설정에 쓰는 검증의 선행 조건이 아니다. 조건의 원본은 task catalog의 P2-015 줄이다. **사용자가 청하지 않은 일에 token을 쓰는 것은 대응하는 결정 없음** | CC-02, CC-05 | P2-011, P2-015 |
| **피-8** event를 memory에만 두는 것 | 채택하지 않음 | Worker 명세 "오프라인 queue는 서명된 bounded local spool, ACK 후 삭제", 열다섯 기능의 "Logging 및 Event 수집"(Worker 쪽의 event 보관). 중앙은 event 저장소에 둔다(관측 명세) | CC-07, XP-02 | P2-001, P2-012 |
| **피-9** code 자체(AGPL-3.0) | 채택하지 않음 | ADR-039 결정 2와 적용 세부 8, 지시 28 §2: code·proto·schema·화면의 asset을 옮기지 않는다. copyleft code는 별도 검토와 승인 없이는 들이지 않는다 | — | 모든 task |

수: 생각 21개 가운데 채택 3, 바꿔서 채택 4, 채택하지 않음 8, 대응하는 결정 없음 4, 갈림 2. 대응하는 결정 없음: 참-4, 참-6, 참-9, 참-11. 갈림(일부에 대응하는 결정이 없다): 참-3, 피-7.

### 2.9 관련 AEOS ADR, Requirement ID, Task ID

- ADR: ADR-039(결정 2와 위 표가 든 결정, 적용 세부 8), ADR-040, 그리고 위 표가 든 기존 ADR(ADR-013, ADR-014, ADR-019, ADR-031).
- Requirement ID(PRD "하위 요구사항"): CC-02, CC-03, CC-04, CC-05, CC-06, CC-07, CC-08, XP-02, XP-05.
- **관련 task** — 그 task가 시작할 때 [ADR-039](../adr/ADR-039.md) "Reference 기반 구현 정책"의 절차를 한다: 이 문서가 같은 commit에서 다룬 범위는 인용해 다시 쓰고, 바뀌었거나 부족한 부분만 더 분석한다. 오른쪽 열은 위 표의 줄이다. 이 표는 6항의 생각에서 뽑은 출발점의 색인이고 전부가 아니다: 여기에 없는 task도 그 절 1항의 두 경우에 들면 같은 일을 한다.

| task | 다시 볼 생각(위 표의 줄) |
|---|---|
| P2-001 | 참-1, 참-2, 참-3, 참-5, 참-11, 피-8 |
| P2-002 | 피-1 |
| P2-003 | 피-2 |
| P2-002–P2-004 | 피-3 |
| P2-006 | 참-5, 참-7, 참-8 |
| P2-007 | 참-5, 참-6, 참-7 |
| P2-011 | 참-2, 참-7, 피-7 |
| P2-012 | 참-3, 참-4, 참-10, 참-11, 피-3, 피-5, 피-8 |
| P2-013 | 피-4 |
| P2-014 | 피-4 |
| P2-015 | 피-7 |
| P2-016 | 참-9, 피-6 |
| P3-003 | 참-10, 참-12 |

---


## 3. Paseo

### 3.1 원본 repository URL과 분석한 commit SHA

- URL: https://github.com/getpaseo/paseo
- commit: `6de7255c6edc0fae0cf61a1e425be701e70c9995` (`main`, commit 날짜 2026-12-24T06:56:01+07:00). 앞선 조사와 같다.
- 문서 page: https://paseo.sh/docs/providers 는 위임한 조사 agent가 2026-12-24에 가져왔고 저장소의 `public-docs/providers/index.md`와 같다고 보고했다 ◇. 조사 agent는 저장소의 `public-docs/providers/index.md` 1–60행을 읽었고 live page는 직접 받지 않았다.
- 라이선스: `LICENSE`(저장소 root)는 네 줄 머리말(저작권 "2025-present Mohamed Boudra", 제3자 구성요소는 각자의 라이선스, 그 밖은 Apache-2.0) 뒤에 Apache License 2.0 본문이 온다(앞선 조사에서 앞 8줄 확인).

### 3.2 실제 분석한 주요 source 파일 경로

앞선 조사에서 Paseo도 대부분 위임한 조사 agent가 읽었다. 아래는 **조사 agent가 직접 연 파일만**이다.

[이번] 14개

- `docs/architecture.md` — 제목 목록, 1–120, 254–340, 387–415, 447–513
- `docs/terminal-worker.md` — 1–30
- `packages/server/src/server/agent/agent-manager.ts` — method 목록(grep), 7058–7075, grep
- `packages/server/src/server/agent/agent-sdk-types.ts` — type 목록, 952–1054와 1156–1288의 member 목록 (앞선에서도)
- `packages/server/src/server/agent/agent-stream-coalescer.ts` — 목록
- `packages/server/src/server/agent/providers/claude/agent.ts` — class·method 목록(grep) (앞선에서도)
- `packages/server/src/server/agent/providers/codex-app-server-agent.ts` — grep(method 이름, class) (앞선에서도)
- `packages/server/src/utils/tree-kill.ts` — 목록, grep
- `packages/plugin/src/server/process-internal/windows-command.ts` — 목록과 주석
- `packages/server/src/server/private-files.ts` — 목록
- `packages/server/src/server/database/internal/daemon-database.ts` — 목록, grep
- `packages/relay/src/encrypted-channel.ts` — 목록
- `packages/server/src/server/websocket-server.ts` — grep(`bufferedAmount`)
- `packages/server/src/terminal/terminal-worker-launch.ts` — grep 1줄

[앞선] 12개

- `LICENSE`(앞 8줄), `SECURITY.md`(grep, 111행), `public-docs/providers/index.md`(1–60)
- `plugins/claude-usage-source/server/usage.ts`(grep), `plugins/claude-usage-source/server/stores.ts`(grep), `plugins/codex-usage-source/server/usage.ts`(grep), `plugins/codex-usage-source/server/keyring-login.ts`(grep)
- `packages/protocol/src/agent-lifecycle.ts`(앞부분, 9줄 파일), `packages/protocol/src/messages.ts`(grep), `packages/protocol/src/daemon-permissions.ts`(grep)
- `packages/server/src/server/config.ts`(grep), `packages/server/package.json`(grep)

### 3.3 핵심 module, interface, function

| 이름 | 위치 | 하는 일 |
|---|---|---|
| `AgentClient` | `packages/server/src/server/agent/agent-sdk-types.ts` | provider 하나의 계약: `createSession`, `resumeSession`, `fetchCatalog`, `isAvailable`와 선택 member(`listImportableSessions?`, `importSession?`, `resolveCapabilities?`, `checkAvailability?`, `archiveNativeSession?`, `shutdown?` 등). |
| `AgentSession` | 같은 파일 | 실행 중 session의 계약: `run`, `startTurn`, `subscribe`, `streamHistory`, `interrupt`, `respondToPermission`, `getPendingPermissions`, `describePersistence`, `close`와 선택 member(`steerActiveTurn?`, `forceInterrupt?`, `setModel?`, `revertConversation?` 등). |
| `AgentCapabilityFlags`, `AgentPersistenceHandle`, `AgentStreamEvent`, `AgentTimelineItem`, `AgentPermissionRequest`/`Response`, `AgentUsage`, `ProviderCatalog` | 같은 파일 | 능력 flag, 재개 handle, stream event, timeline item, 승인 요청·응답, 사용량, catalog의 type. |
| `AgentManager` (`createAgent`, `createAgentSession`, `resumeAgentSession`, `runAgent`, `runAgentOnce`, `handleStreamEvent`, `appendTimelineItem`, `subscribe`, `fetchTimeline`, `respondToPermission`, `cancelAgentRun`, `interruptSession`, `closeAgent`, `archiveAgent`) | `packages/server/src/server/agent/agent-manager.ts` | agent 수명 주기, timeline, 구독자 관리. 약 10,800줄 한 파일. |
| `AgentStreamCoalescer` | `packages/server/src/server/agent/agent-stream-coalescer.ts` | 짧은 창(기본 60 ms) 안의 stream 조각을 묶는다. |
| `ClaudeAgentClient`, `ClaudeAgentSession` (`startTurn`, `interrupt`, `streamHistory`, `respondToPermission`, `close`), `TimelineAssembler` | `packages/server/src/server/agent/providers/claude/agent.ts` | Claude Agent SDK를 감싼 provider. |
| `CodexAppServerAgentClient`, `CodexAppServerAgentSession` | `packages/server/src/server/agent/providers/codex-app-server-agent.ts` | `codex app-server`를 띄워 JSON-RPC로 모는 provider. |
| `terminateWithTreeKill`, `signalProcessTree` | `packages/server/src/utils/tree-kill.ts` | 종료 신호 → 기한 → 강제 신호. |
| `isWindowsCommandScript`, `findWindowsCommand`, `quoteWindowsCommand`, `windowsCommandShell` | `packages/plugin/src/server/process-internal/windows-command.ts` | Windows에서 batch shim을 cmd.exe로 띄울 때의 탐색과 escape. |
| `ensurePrivateDirectory`, `writePrivateFileAtomic`, `PRIVATE_FILE_MODE` | `packages/server/src/server/private-files.ts` | 소유자 전용 파일·디렉터리와 원자적 쓰기. |
| `openDaemonDatabase`, `SqliteDaemonDatabase`, `Migration`, `SchemaModule`, `DatabaseSchemaTooNewError` | `packages/server/src/server/database/internal/daemon-database.ts` | `node:sqlite` 기반 daemon DB와 migration. |
| `createClientChannel`, `createDaemonChannel`, `EncryptedChannel` | `packages/relay/src/encrypted-channel.ts` | relay를 지나는 종단 간 암호 channel. |

### 3.4 내부 동작 방식과 주요 처리 흐름

**(가) 연결.** client가 각 기계의 daemon에 WebSocket 하나로 직접 붙는다. `hello`를 보내면 daemon이 `status`(server_info)로 답하고, JSON text frame과 terminal용 binary frame이 같은 연결을 쓴다 [문서 주장: `docs/architecture.md` "WebSocket protocol"; message schema는 `packages/protocol/src/messages.ts`]. 직접 닿지 못하면 양쪽이 relay에서 만나고 그 구간은 `EncryptedChannel`이 암호화한다(`packages/relay/src`에 `Noise_NK_25519_ChaChaPoly_SHA256`이라는 protocol 이름이 있음을 grep으로 확인). **중앙 control plane은 경로에 없다.**

**(나) session 시작.** client의 생성 요청이 `AgentManager.createAgent` → `createAgentSession` → 해당 provider의 `AgentClient.createSession`으로 간다 [요청이 session 계층을 거쳐 manager로 가는 부분은 문서 주장: `docs/architecture.md` "Data flow"]. Claude는 `ClaudeAgentSession`이 Agent SDK의 query를 열면서 권한 callback(`canUseTool`)을 자기 처리기에 건다. Codex는 `CodexAppServerAgentClient`가 process를 띄우고 `thread/start`를 보낸다. turn은 `runAgent` → `runAgentOnce` → `AgentSession.startTurn`(Codex는 `turn/start`).

**(다) 출력이 UI까지.** provider가 `AgentStreamEvent`를 내면 `AgentManager.handleStreamEvent`가 받는다. 조각은 `AgentStreamCoalescer`가 묶고, timeline item은 `appendTimelineItem`으로 붙어 구독자(`subscribe`)에게 간다. 문서는 timeline이 붙이기 전용이고 실행마다 epoch가 새로 시작하며 sequence 번호로 client가 중복을 거른다고 적는다 [문서 주장: `docs/architecture.md` "Agent lifecycle"]. 실시간 전달이 어긋나면 `fetchTimeline`으로 권위 있는 timeline을 page 단위로 다시 받는다 [문서 주장, method는 code에서 확인].

**(라) 취소·승인.** 취소는 `cancelAgentRun` → `cancelAgentRunNow` → `interruptSession` → `AgentSession.interrupt`(Claude는 SDK query의 interrupt 호출, Codex는 `turn/interrupt`). 승인은 provider가 `permission_requested` event를 내고(Codex는 `item/commandExecution/requestApproval`, `item/fileChange/requestApproval` 요청 처리기), 답은 `AgentManager.respondToPermission` → `AgentSession.respondToPermission`으로 간다. 같은 요청에 대한 답이 이미 제출 중이면 오류로 막는다(`inFlightPermissionResponses`, 7058–7075).

**(마) 발견·재개.** 재개는 `describePersistence`가 준 `AgentPersistenceHandle`을 `resumeSession`에 돌려주는 방식이다(`resumeAgentSession`; Codex는 `thread/resume`). 밖에서 시작된 session은 `listImportableSessions?`/`importSession?`로 가져온다. Claude의 경우 transcript 파일을 직접 읽는다는 것은 위임 조사의 보고다 ◇.

**(바) 사용량.** `AgentUsage`가 `usage_updated` event로 온다. 계정 한도는 usage plugin이 맡는데, 앞선 조사에서 `plugins/claude-usage-source/server/usage.ts`와 `plugins/codex-usage-source/server/usage.ts`가 CLI의 인증 저장소를 읽고 공급자의 비공개로 보이는 endpoint를 부르는 것을 grep으로 확인했다.

**(사) terminal.** PTY는 daemon과 분리된 terminal worker에 있고 daemon이 죽어도 남는다 [문서 주장: `docs/terminal-worker.md`; launcher가 분리해 띄운다는 주석은 `terminal-worker-launch.ts`에서 확인].

### 3.5 기술적 장점과 한계

- **구조.** provider 계약이 client·session·능력 flag 세 층으로 가장 풍부하다(`agent-sdk-types.ts`). 재개 정보는 불투명한 handle로 감싼다. 한계: "지원 안 함"의 표현이 member 없음, flag false, 결과 union, 예외로 흩어져 있다(같은 파일의 선택 member와 `SteerResult`, `ConversationRewindResult`).
- **자료구조.** 수명 주기 다섯 상태(`packages/protocol/src/agent-lifecycle.ts`). timeline은 daemon DB가 권위다 [문서 주장]. DB는 `node:sqlite`, WAL, schema version 표와 "schema가 더 새로우면 열지 않음"(`DatabaseSchemaTooNewError`), Node 22.16 이상 요구(`loadSqlite`의 검사).
- **동시성.** Node 단일 thread event loop + 자식 process. 승인 응답의 중복 제출은 집합으로 막는다. 한계: `agent-manager.ts`(약 10,800줄), `claude/agent.ts`(약 8,800줄), `codex-app-server-agent.ts`(약 9,700줄)처럼 파일 하나가 매우 커서 전체 흐름을 code로 검증하기 어렵다(줄 수는 `wc`로 확인).
- **backpressure.** 모든 송신 경로에 8 MiB outbound 상한, terminal stream에 4 MiB soft 임계가 있다고 문서가 적는다 [문서 주장: `docs/architecture.md`]. code에서는 `websocket-server.ts`가 `bufferedAmount`를 재는 것만 보았고 상한을 넘을 때의 동작은 읽지 않았다. stream 조각은 60 ms 창으로 묶는다(`AGENT_STREAM_COALESCE_DEFAULT_WINDOW_MS`).
- **성능.** push 기반. client liveness는 10초 간격 JSON ping/pong, session RPC 대기 기본 60초 [문서 주장].
- **장애 복구.** terminal worker가 daemon 재시작을 넘겨 살아남고 재부착 때 화면을 다시 그린다 [문서 주장: `docs/terminal-worker.md`]. supervisor가 worker를 다시 띄우고 `paseo.pid`에 endpoint를 낸다 [문서 주장]. agent의 실행 중 turn이 daemon 재시작 뒤 어떻게 되는지는 읽지 않았다.
- **플랫폼.** process tree는 `tree-kill` 패키지와 POSIX process group 신호(`signalGroup`이 음수 pid로 신호) — job object는 없다. Windows batch shim은 `cmd.exe /d /s /c`로 띄우며 escape를 직접 구현했다(`windows-command.ts`의 주석이 방식과 출처를 설명). 파일 권한 0600/0700은 Windows에서 건너뛴다(`private-files.ts`의 `win32` 분기).
- **확장성.** provider를 plugin으로 더할 수 있다(`plugins/` 아래 디렉터리 21개, 이번에 `ls`로 확인). 그 가운데 어떤 것이 기본으로 켜지는지는 확인하지 못했다.

### 3.6 AEOS가 참고할 만한 것과 피할 것

참고할 만한 것 (앞선 조사 C5)

- **참-1** 세 층 adapter 계약과 선택 member — `packages/server/src/server/agent/agent-sdk-types.ts` `AgentClient`, `AgentSession`, `AgentCapabilityFlags`.
- **참-2** 불투명한 재개 handle — 같은 파일 `AgentPersistenceHandle`, `describePersistence`.
- **참-3** catalog의 "불완전" 표시와 provider 준비 상태 구분 — 같은 파일 `ProviderCatalog`, `ProviderStatus`, `AgentClientAvailability`.
- **참-4** 승인 요청의 종류(`tool|plan|question|mode|other`)와 중복 응답 방지 — 같은 파일 `AgentPermissionRequestKind`; `agent-manager.ts` `respondToPermission`.
- **참-5** 부드러운 중단과 강제 중단의 분리 — `AgentSession.interrupt`, `forceInterrupt?`.
- **참-6** stream 조각 묶기 — `agent-stream-coalescer.ts`.
- **참-7** 실시간 전달 + 권위 있는 timeline 재조회 — `agent-manager.ts` `fetchTimeline` [정합 규칙은 문서 주장].
- **참-8** daemon과 수명이 다른 terminal worker — `docs/terminal-worker.md` [문서 주장], `packages/server/src/terminal/`.
- **참-9** "더 새 schema면 열지 않기" — `daemon-database.ts` `DatabaseSchemaTooNewError`.
- **참-10** Windows batch shim을 띄우는 규칙을 한 곳에 모은 것 — `windows-command.ts`.
- **참-11** 역할 대신 더하는 권한 목록 — `packages/protocol/src/daemon-permissions.ts`.
- **참-12** 종단 간 암호 relay의 착상 — `packages/relay/src/encrypted-channel.ts`.

피할 것 (앞선 조사 C6)

- **피-1** CLI의 인증 저장소를 읽고 공급자의 비공개로 보이는 endpoint를 부르는 usage plugin — `plugins/claude-usage-source/server/usage.ts`, `stores.ts`, `plugins/codex-usage-source/server/usage.ts`, `keyring-login.ts`; 기본으로 켜짐은 `packages/server/src/server/config.ts` `resolveUsageEnabled`. `SECURITY.md` 111행의 서술 [문서 주장]과 어긋난다.
- **피-2** Claude를 띄울 때 권한 건너뛰기 허용을 항상 켜 두는 것 — `providers/claude/agent.ts`(앞선 조사에서 grep으로 확인한 option).
- **피-3** Codex를 실험 opt-in과 예약된 client 이름으로 초기화하는 것 — `providers/codex-app-server-agent.ts`(앞선 조사에서 grep으로 확인).
- **피-4** control plane 없이 client가 기계 daemon을 직접 조종하는 구조 — `docs/architecture.md` [문서 주장], relay는 내용을 볼 수 없음.
- **피-5** job object 없는 Windows process 정리 — `packages/server/src/utils/tree-kill.ts`.
- **피-6** 상용이 아닌 provider의 동봉(`plugins/hermes-provider` 디렉터리 존재를 `ls`로 확인) — AEOS는 Hermes·Ollama를 쓰지 않는다.
- **피-7** daemon에 provider 비밀을 저장하는 것, transcript 파일 직접 읽기, 불안정 ACP method, 고친 SDK, 사용자 CLI 설정을 바꾸는 hook — 앞선 조사 C6 ◇.
- **피-8** 수천 줄짜리 단일 파일 — `agent-manager.ts`, `providers/claude/agent.ts`, `providers/codex-app-server-agent.ts`.

### 3.7 확인하지 못한 것

- 조사 agent가 직접 열지 않은 것(위임 조사만 있는 것): ACP provider(`providers/acp-agent.ts`는 줄 수만 셈), OpenCode·Pi provider, Claude transcript 읽기(`providers/claude/project-dir.ts`, `transcript-history.ts`), session 계층(`server/session.ts`), relay의 handshake 본문, 인증(암호·device key), worktree, 앱·desktop·CLI. 앞선 조사의 ◇ 서술은 이번에도 조사 agent가 직접 확인한 것이 아니다.
- `docs/architecture.md`의 서술(8 MiB 상한, ping 간격, timeline epoch, supervisor)은 code에서 확인하지 않았다. 같은 문서는 수명 주기 정의 위치를 `shared/agent-lifecycle.ts`라고 적지만 이 commit에서 그 이름의 파일은 `packages/protocol/src/agent-lifecycle.ts` 하나뿐이다(`find`로 확인): 문서가 code보다 뒤처진 곳이 있다.
- daemon이 기본으로 loopback 주소의 포트 6767에 listen한다는 것, relay 기본 주소, 인증 기본값은 ◇.
- `tree-kill` 패키지가 Windows에서 무엇을 부르는지는 이 저장소의 code가 아니라 그 패키지의 동작이라 보지 않았다.
- plugin 21개 가운데 기본으로 켜지는 것, plugin의 격리 수준은 확인하지 못했다.
- usage plugin이 부르는 endpoint와 Codex의 실험 opt-in이 공급자 문서에서 어떤 지위인지는 확인하지 않았다(공급자 문서 조사는 이 보완의 범위 밖).
- 실행하지 않았으므로 실제 동작은 모른다. Windows 관련 open issue의 내용은 ◇.
- agent에게 하는 지시로 읽히는 글: 위임 조사가 `AGENTS.md`(→ `CLAUDE.md`), `.claude/skills`, `.agents/skills`, `skills/paseo*`를 보고했다 ◇(조사 agent는 열지 않았다). 따르지 않았다. 조사 결과에 나오는 `bypassPermissions`는 Claude의 mode 이름이고 지시가 아니다.

### 3.8 AEOS에 채택한 설계와 채택하지 않은 설계

**이 항과 다음 항은 조사 agent가 아니라 작성 agent(OPS-013)가 적었다.** 6항의 생각 하나하나를 AEOS의 결정 문서(ADR-039, ADR-040, 명세, PRD의 하위 요구사항, task catalog)에 대어 본 것이다. 지금 있는 결정의 대응이고 새 결정이 아니다. 판정의 뜻은 문서 머리의 "판정의 뜻"에 있다.

◇가 붙은 줄은 조사 agent가 직접 열지 않은 파일에 대한 위임 조사의 보고에만 기댄다: 그 줄을 근거로 AEOS가 무엇을 한다고 적지 않았고, 구현 task가 직접 읽어 확인한다. "문서 주장"이라고 적은 줄은 그 프로젝트의 문서가 말하는 것이고 code에서 확인되지 않았다.

| 생각(6항) | 판정 | AEOS의 근거와 다른 점 | 요구사항 | task |
|---|---|---|---|---|
| **참-1** 세 층(client, 세션, 능력 flag)의 adapter 계약과 선택 member | 바꿔서 채택 | ADR-039 결정 6. 바꾼 점: 필수 다섯 method의 signature를 그대로 두고, 선택 capability는 작은 interface와 snapshot의 선언으로 둔다. 지원 여부의 표현을 하나(다섯 값)로 모은다: Reference에서는 그 표현이 넷으로 흩어져 있다 | CC-04 | P2-001 |
| **참-2** 불투명한 재개 handle | 채택 | Runtime 명세 `RunHandle`의 "native 세션의 참조(Worker 안에서만 풀린다)", Resume은 선택 capability다(결정 4·6). 그 참조는 중앙으로 가지 않는다 | CC-03, CC-04 | P2-001, P2-012 |
| **참-3** catalog가 완전하지 않다는 표시, provider의 준비 상태의 구분 | 채택 | Runtime 명세 `CapabilitySnapshot`: model 목록에 "완전한 목록인지의 표시", 실행 가능 여부와 인증 상태를 따로 싣는다 | CC-02 | P2-001, P2-011 |
| **참-4** 승인 요청의 종류, 같은 요청에 대한 중복 답의 방지 | 갈림 | 허락을 묻는 것과 입력을 묻는 것은 event 종류와 세션 상태로 갈려 있다(`EventSink`의 "허락 요청과 그 답", "입력 요청". WAITING_FOR_APPROVAL, WAITING_FOR_INPUT). **허락 요청 안의 종류 목록과 중복 답의 방지는 대응하는 결정 없음** | CC-07 | P2-001, P2-012 |
| **참-5** 부드러운 중단과 강제 중단의 분리 | 바꿔서 채택 | Worker 명세 "timeout/kill escalation", OS Adapter의 "단계적 종료", Runtime 명세 "기한이 차면 graceful stop을 먼저 한다". 바꾼 점: method를 둘로 두지 않는다. `Cancel` 하나의 signature는 그대로이고 단계는 OS Adapter가 맡는다 | CC-07, XP-02 | P2-006, P2-007, P2-012 |
| **참-6** stream 조각을 짧은 창으로 묶는 것 | 대응하는 결정 없음 | **대응하는 결정 없음**(묶는 단위와 창에 대해). 가까운 것: Worker stream에 더하는 message에 "event 묶음"이 있다(Runtime 명세 "P2와 P3의 경계") | CC-07 | P2-001, P2-012 |
| **참-7** 실시간 전달과, 어긋나면 다시 읽는 권위 있는 기록(정합 규칙은 그 프로젝트의 문서 주장이다) | 채택 | 같은 쪽의 기존 계약이다(가져온 것이 아니다): "event는 알림이다. 놓쳐도 상태는 API에 있다", `resync`를 받으면 상태를 API로 다시 읽는다(`api/CONTRACTS.md`, ADR-019, ADR-021) | CC-08 | P2-012, P2-014 |
| **참-8** daemon과 수명이 다른 terminal worker(그 프로젝트의 문서 주장이다) | 대응하는 결정 없음 | **대응하는 결정 없음.** terminal 통로의 계약은 아직 없고 별도 계약·승인이다(ADR-039 목록 2, BL-024). PTY·ConPTY library도 별도 승인이다(Worker 명세) | — | P2-005 |
| **참-9** 저장된 schema가 더 새로우면 열지 않는 것 | 대응하는 결정 없음 | **대응하는 결정 없음**(Worker의 local 상태에 대해). P2-016이 이전 binary로 되돌리는 것을 다룰 때 재확인할 곳이다 | XP-02 | P2-016 |
| **참-10** Windows의 batch shim을 띄우는 규칙을 한 곳에 모으는 것 | 바꿔서 채택 | ADR-040 결정 2: OS에 닿는 것은 OS Adapter에 모으고 provider adapter에 OS 갈래나 shell의 이름을 두지 않는다. Worker 명세가 "실행 파일의 확장자와 shim"을 OS마다 갈리는 것으로 적는다. 바꾼 점: 실행은 인자 배열로 한다("문자열 shell eval 금지"). shim을 어떻게 띄우는지는 P2-007이 정한다 | XP-02 | P2-007 |
| **참-11** 역할 대신 더하는 권한 목록 | 대응하는 결정 없음 | **대응하는 결정 없음.** AEOS의 권한 모델은 기존 것 그대로이고 이 변경이 바꾸지 않는다. 권한 모델의 변경은 소유자에게 확인하는 경우다(AGENTS.md) | — | — |
| **참-12** 종단 간 암호 relay의 착상 | 채택하지 않음 | 구조가 다르다(ADR-039 대안 1): Worker는 Control Plane에 mTLS로 나가는 연결을 열고(ADR-013), Control Plane이 모든 제어 요청의 권한·정책·감사를 본다. 브라우저가 Worker에 직접 붙는 길은 두지 않는다("기존 정책과의 대조") | CC-08 | — |
| **피-1** CLI의 인증 저장소를 읽고 공급자의 비공개로 보이는 endpoint를 부르는 사용량 수집 | 채택하지 않음 | POL-005, 보안 명세 "native tokens only in official local client", "AEOS는 로그인 상태만 읽고 credential을 읽지 않는다"(Runtime 명세). Read Usage는 공식 수단이 있을 때만의 선택 capability이고 주지 않는 값은 UNSUPPORTED다 | CC-02, CC-06 | P2-002–P2-004, P2-013 |
| **피-2** CLI를 띄울 때 권한 확인을 건너뛰는 허용을 늘 켜 두는 것 | 채택하지 않음 | Runtime 명세 `RunSpec`: "provider CLI의 권한 확인을 통째로 끄는 mode는 이 계약의 값이 아니다". AGENTS.md "권한 우회 금지" | CC-04 | P2-001, P2-002 |
| **피-3** Codex를 실험 표시가 붙은 수단과 예약된 client 이름으로 초기화하는 것 | 채택하지 않음 | 공식으로 확인하지 못한 수단은 UNVERIFIED이고 꺼져 있다(ADR-039 결정 6, 지시 28 §5). P2-003이 공급자의 문서로 확인한다 | CC-04 | P2-003 |
| **피-4** Control Plane 없이 client가 장비의 daemon을 직접 조종하는 구조 | 채택하지 않음 | ADR-039 결정 3과 대안 1·5, "기존 정책과의 대조"(모든 제어는 Control Plane을 거친다) | CC-08 | P2-012 |
| **피-5** job object 없는 Windows의 process 정리 | 채택하지 않음 | Worker 명세 "Process Tree 관리"(Windows의 job object), ADR-040 결정 2·5 | XP-02 | P2-007 |
| **피-6** 상용이 아닌 provider의 동봉 | 채택하지 않음 | AGENTS.md "상용 AI만. Ollama/Hermes 금지"(ADR-039 "기존 정책과의 대조"의 마지막 줄) | — | — |
| **피-7** daemon에 provider의 비밀을 저장하는 것, transcript 파일을 직접 읽는 것, 불안정한 ACP method, 고친 SDK, 사용자의 CLI 설정을 바꾸는 hook ◇ | 채택하지 않음 | ◇: 모두 위임 조사의 보고다. 차례로 POL-005와 보안 명세 "native tokens only in official local client"(AEOS가 갖는 것은 상태와 참조다), ADR-039 결정 4, 결정 6(UNVERIFIED), 결정 2와 AGENTS.md(승인된 ADR에 없는 새 의존성은 명시 승인), 결정 5(Hook은 목록과 표시까지)와 목록 7 | CC-02, CC-03, CC-04, CC-05 | P2-002–P2-004, P2-015 |
| **피-8** 수천 줄짜리 단일 파일 | 대응하는 결정 없음 | **대응하는 결정 없음**(파일의 크기에 대해). 가까운 것: Worker 안을 다섯으로 나누고 provider adapter가 OS Adapter의 interface만 부른다(ADR-040 결정 2) | XP-02 | — |

수: 생각 20개 가운데 채택 3, 바꿔서 채택 3, 채택하지 않음 8, 대응하는 결정 없음 5, 갈림 1. 대응하는 결정 없음: 참-6, 참-8, 참-9, 참-11, 피-8. 갈림(일부에 대응하는 결정이 없다): 참-4.

### 3.9 관련 AEOS ADR, Requirement ID, Task ID

- ADR: ADR-039(결정 2와 위 표가 든 결정, 적용 세부 8), ADR-040, 그리고 위 표가 든 기존 ADR(ADR-013, ADR-019, ADR-021).
- Requirement ID(PRD "하위 요구사항"): CC-02, CC-03, CC-04, CC-05, CC-06, CC-07, CC-08, XP-02.
- **관련 task** — 그 task가 시작할 때 [ADR-039](../adr/ADR-039.md) "Reference 기반 구현 정책"의 절차를 한다: 이 문서가 같은 commit에서 다룬 범위는 인용해 다시 쓰고, 바뀌었거나 부족한 부분만 더 분석한다. 오른쪽 열은 위 표의 줄이다. 이 표는 6항의 생각에서 뽑은 출발점의 색인이고 전부가 아니다: 여기에 없는 task도 그 절 1항의 두 경우에 들면 같은 일을 한다.

| task | 다시 볼 생각(위 표의 줄) |
|---|---|
| P2-001 | 참-1, 참-2, 참-3, 참-4, 참-6, 피-2 |
| P2-002 | 피-2 |
| P2-003 | 피-3 |
| P2-002–P2-004 | 피-1, 피-7 |
| P2-005 | 참-8 |
| P2-006 | 참-5 |
| P2-007 | 참-5, 참-10, 피-5 |
| P2-011 | 참-3 |
| P2-012 | 참-2, 참-4, 참-5, 참-6, 참-7, 피-4 |
| P2-013 | 피-1 |
| P2-014 | 참-7 |
| P2-015 | 피-7 |
| P2-016 | 참-9 |

---


## 4. Agent Dashboard

### 4.1 원본 repository URL과 분석한 commit SHA

- URL: https://github.com/dustinblack/agent-dashboard
- commit: `03580f33aaa40baca50af746ec0b31afe30c8943` (`main`, commit 날짜 2026-11-27T10:42:25-05:00). 앞선 조사와 같다.
- 라이선스: `LICENSE`(저장소 root)는 Apache License 2.0 본문이다(앞선 조사에서 앞부분 확인).

### 4.2 실제 분석한 주요 source 파일 경로

[이번] 3개

- `agent/host_daemon.py` — 함수 목록, 147–408의 handler·field, 224–240, 1103–1300의 주석·호출, 2066–2150, grep (앞선에서도)
- `backend/app/socket.py` — handler 목록 (앞선에서도)
- `backend/app/main.py` — route 목록, 413–522의 호출 (앞선에서도)

[앞선] 20개

- 문서: `README.md`(전체), `LICENSE`(앞부분), `MAINTAINERS.md`, `docs/agent-profiles.md`(제목, 263–300, 477–563, 817–849), `docs/host-daemon.md`(94–186, 219–290), `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`(셋이 같은 내용임을 확인)
- daemon: `agent/profiles/claude.yaml`, `agent/profiles/codex.yaml`, `agent/profiles/agy.yaml`(셋 전체), `agent/Containerfile.template`(grep)
- hub: `backend/app/models.py`(전체), `backend/app/auth.py`(grep), `backend/Containerfile`(grep)
- frontend: `frontend/src/components/dashboard/utils.ts`(grep, 284–345), `frontend/src/components/dashboard/AgentSessionCard.tsx`(grep, 76–82), `frontend/src/App.tsx`(grep)
- 기타: `compose.yml`, `.github/workflows/ci.yml`(grep)

### 4.3 핵심 module, interface, function

| 이름 | 위치 | 하는 일 |
|---|---|---|
| `HostDaemon` | `agent/host_daemon.py` | 기계마다 하나인 daemon. 2,174줄 한 파일의 class 하나. |
| `HostDaemon.run`, `_run_task`, `stop` | 같은 파일 | hub에 붙고 background task 여섯을 띄운다. task 하나의 실패가 전체를 죽이지 않게 감싼다. |
| `spawn_agent` | 같은 파일 | PTY 안에서 tmux session을 만들고 그 안에서 CLI의 TUI를 띄운다. telemetry용 환경 변수를 넣는다. |
| `watch_agents`, `flush_output`, `_split_utf8` | 같은 파일 | PTY 읽기 loop, 주기적 송신, UTF-8 문자 경계 보존. |
| `close_agent`, `cleanup_closed_agents`, `_reap_zombies` | 같은 파일 | 정리: fd 닫기, tmux session 종료, worktree 제거, 자식 수거. |
| `start_otlp_server`, `handle_otlp`, `_resolve_agent_id`, `_update_telemetry_from_attrs` | 같은 파일 | loopback OTLP/HTTP JSON 수신기와 session 대응, 값 추출. |
| `update_agent_status` | 같은 파일 | 5초마다 `working`/`idle`/`waiting_permission`을 추정. |
| `_detect_available_tools`, `_detect_mcp_servers`, `get_git_info` | 같은 파일 | 설치된 CLI, MCP 설정, git 정보 탐지. |
| Socket.IO handler: `connect`, `disconnect`, `handle_terminal_output`, `handle_join_room`, `handle_terminal_input`, `handle_terminal_resize`, `handle_agent_telemetry`, `handle_host_telemetry`, `handle_agent_exit`, `handle_history_complete` | `backend/app/socket.py` | hub의 중계. namespace는 `/terminal` 하나. |
| `_db_authenticate_host`, `_db_mark_host_offline`, `_db_upsert_agent_telemetry`, `_db_close_agent` | `backend/app/socket.py` | handler가 쓰는 DB 접근. |
| REST: `spawn_agent`, `stop_agent`, `read_agents`, `get_agent_details`, `create_host`, `delete_host`, `update_task_description` | `backend/app/main.py` | UI가 부르는 API. |
| `Host`, `Agent`, `Log` | `backend/app/models.py` | SQLAlchemy model. `Log`는 정의만 있고 쓰이지 않는다. |
| `MODEL_PRICING`, `estimateCost` | `frontend/src/components/dashboard/utils.ts` | browser 쪽 비용 추정. |

### 4.4 내부 동작 방식과 주요 처리 흐름

**(가) 연결.** `HostDaemon.run`이 hub에 Socket.IO로 붙는다(header `X-Host-Token`). hub의 `connect`가 `_db_authenticate_host`로 token을 확인하고 host를 online으로 둔다. 다시 붙을 때마다 daemon의 `on_connect`가 project 목록을 보고하고 **자기가 가진 agent마다 room에 다시 들어가** 입력·크기 변경이 계속 전달되게 한다(224–237). 끊기면 hub가 `_db_mark_host_offline`.

**(나) session 시작.** UI → REST `spawn_agent`(`main.py`): host가 online인지 보고 uuid를 만들어 `Agent` 행을 `active`로 넣은 뒤 그 host의 room으로 `spawn_agent` event를 보낸다. daemon의 `on_spawn_agent` → `HostDaemon.spawn_agent`가 PTY를 fork하고 tmux session(이름 = agent id) 안에서 profile의 명령을 실행한다. 이때 OTLP endpoint와, resource attribute의 `service.name`을 그 agent의 id로 두는 환경 변수를 넣는다(**[앞선 보고]**: 앞선 조사가 "1760–1900 부근과 profile로 확인"이라고 적었고 이번 보완은 그 본문을 다시 열지 않았다. 그 줄 범위는 4.7이 `spawn_agent`의 본문으로 적은 750–1100과 다르다: 어느 쪽이 맞는지 그 기록으로 가릴 수 없어 줄 범위는 **[확인되지 않음]**이다).

**(다) 출력이 UI까지.** `watch_agents`가 모든 PTY fd를 짧은 기한(0.02초)의 `select`로 보고, 읽을 것이 있으면 64 KiB씩 **비울 때까지** 읽어 한 덩어리로 만든다(escape sequence가 쪼개져 화면이 튀는 것을 줄이려는 것이라고 주석이 설명). tmux의 질의 sequence를 걸러내고, 시작 직후 출력은 모아 두며, 잘린 UTF-8 문자는 다음 덩어리 앞에 붙인다. 덩어리는 agent별 buffer에 쌓이고 `flush_output`이 0.05초 간격으로 `terminal_output`을 보낸다. hub의 `handle_terminal_output`이 room으로 중계하고 browser의 xterm.js가 그린다. 새로 붙은 화면은 `request_history` → `tmux capture-pane` → `history_complete`로 과거 화면을 받는다.

**(라) 입력·취소·승인.** 입력은 browser → `handle_terminal_input` → daemon `on_terminal_input` → PTY 쓰기. 크기 변경은 `terminal_resize`(변경 중에는 송신을 잠시 멈추고 buffer에 쌓는다). 정지는 REST `stop_agent`가 행을 `stopped`로 바꾸고 `stop_agent` event를 보내면 daemon의 `on_stop_agent`가 pid에 SIGTERM을 보내고 `close_agent`가 fd를 닫고 `tmux kill-session`, sidecar 파일 삭제, `git worktree remove --force`를 한다. **구조화된 취소·승인 경로는 없다**: 승인은 사용자가 terminal에 직접 입력하는 것이고, "승인 대기"는 `watch_agents`가 출력에 정규식(`permission_patterns`)을 대어 추정한다.

**(마) 발견·재개.** 밖에서 시작된 session의 발견은 없다. "재개"는 profile의 `commands.resume`(CLI 자신의 "마지막 대화 이어 가기" 명령)을 같은 디렉터리에서 실행하는 것이다.

**(바) telemetry.** `start_otlp_server`가 loopback 주소에 수신기를 열고 `handle_otlp`가 `/v1/logs`, `/v1/traces`, `/v1/metrics`를 받는다. `_resolve_agent_id`가 resource의 `service.name`으로 session을 찾고, 없으면 도구 이름과 "그 도구에서 가장 최근에 움직인 session"으로 **추측**한다. `_update_telemetry_from_attrs`가 model·token·비용·활동을 session별 dict에 넣고, daemon이 `agent_telemetry`로 보내면 hub의 `handle_agent_telemetry` → `_db_upsert_agent_telemetry`가 최신 snapshot 하나를 저장한다. 시계열·trace는 남지 않고 collector로 넘기지도 않는다.

### 4.5 기술적 장점과 한계

- **구조.** frontend → hub(FastAPI + python-socketio, SQLite) → 기계별 daemon(Linux container)의 세 층. hub는 room 기반 중계와 얇은 DB뿐이다. daemon의 모든 것이 class 하나에 있어 읽기는 쉽지만 경계가 없다(`agent/host_daemon.py`).
- **자료구조.** session 상태는 daemon memory의 dict(`self.agents`)와 hub의 `agents` 행(`telemetry_json` 최신 값 하나)이다. event·transcript·terminal log 저장은 없다(`Log` model은 쓰이지 않음).
- **동시성.** asyncio 단일 process에 task 여섯(`watcher`, `cache`, `otlp`, `git_info`, `status`, `flush`). 읽기와 송신을 분리한 이유가 주석에 있다: 덩어리마다 송신을 기다리면 stream이 느려지고, task를 덩어리마다 만들면 한없이 쌓여 크기 변경 처리가 굶는다(`watch_agents` 주석). `_run_task`가 task별 오류 복구를 맡는다.
- **backpressure·성능.** 읽기는 사실상 polling(`select` 0.02초)이고 송신은 0.05초 주기. agent별 buffer의 상한은 보지 못했다: hub가 느리거나 끊긴 동안 얼마나 쌓이는지는 확인하지 못했다(4.7). 상태 추정은 5초 주기.
- **장애 복구.** 재접속 시 room 재가입으로 중계를 되살린다. 화면은 tmux가 들고 있어 `capture-pane`으로 복원된다. 한계: daemon이 정상 종료하면 `run`의 `finally`가 **모든 agent를 닫는다**(tmux session 종료). daemon이 비정상 종료한 뒤 남은 tmux session을 다시 잡는 code는 보지 못했다. `_reap_zombies`는 container의 PID 1로서 고아 자식을 수거한다.
- **telemetry의 정확성 한계.** session 대응을 `service.name` 덮어쓰기와 추측에 기댄다(`_resolve_agent_id`). 누적 counter를 token 종류별 `max()`로 다뤄(주석이 그렇게 지시) model이 여럿이면 합쳐지지 않고 session을 이어 가면 값이 되돌아간다(`_update_telemetry_from_attrs`). 비용이 오지 않으면 browser가 고정 가격표로 추정한다(`utils.ts`).
- **플랫폼.** Unix 전용 구성요소(`pty.fork`, tmux, `SIGCHLD`, `select`)로 짜여 있고 Linux container로만 배포한다. Windows는 문서에 언급이 없다(앞선 조사의 grep).
- **확장성.** CLI별 차이를 YAML profile로 뺀 것이 장점이다(`agent/profiles/*.yaml`, `docs/agent-profiles.md`): 명령, 환경 변수, 인증 판정, metric 이름 대응, 승인 문구 정규식을 data로 둔다. 권한 모델은 없고 host token은 평문으로 저장된다(`backend/app/models.py` `Host.host_token`).

### 4.6 AEOS가 참고할 만한 것과 피할 것

참고할 만한 것 (앞선 조사 D5)

- **참-1** CLI가 자기 telemetry를 worker의 loopback 수신기로 내보내게 하는 방식 — `agent/host_daemon.py` `start_otlp_server`, `handle_otlp`; 환경 변수는 `agent/profiles/claude.yaml`.
- **참-2** provider별 telemetry 능력이 고르지 않다는 기록(Claude Code: metric과 log, Codex: 설정 파일로만, Antigravity: 지원 안 함) — `agent/profiles/claude.yaml`, `codex.yaml`, `agy.yaml`, `docs/agent-profiles.md`. **모두 그 프로젝트가 적은 날짜·version 기준의 [문서 주장]이고 실제 CLI에서 다시 확인해야 한다.**
- **참-3** 선언형 provider profile(metric 이름 대응을 code가 아니라 data로) — `docs/agent-profiles.md`, `agent/profiles/`.
- **참-4** provider 고유 이름과 OTel GenAI semantic convention 이름을 함께 받아들이는 읽기 — `_update_telemetry_from_attrs`.
- **참-5** 누적 총량과 "지금 context 크기"를 다른 칸으로 두는 것 — 같은 함수의 `context_tokens`.
- **참-6** 비용의 출처를 사용자에게 구분해 보여 주는 것(CLI가 보고한 값인지 token 사용량에서 추정한 값인지를 화면의 표시로 가른다) — `frontend/src/components/dashboard/AgentSessionCard.tsx`.
- **참-7** 읽기와 송신을 분리하고 UTF-8 경계를 지키는 terminal 중계 — `watch_agents`, `flush_output`, `_split_utf8`.
- **참-8** 재접속 때 구독(room)을 스스로 되살리는 것 — `on_connect`.
- **참-9** 같은 project에 다른 agent가 있으면 worktree를 자동으로 쓰는 기본값, PID 1의 자식 수거 — `spawn_agent`, `_reap_zombies`.
- **참-10** 작업 디렉터리 절대 경로가 달라지면 Claude Code session을 이어 갈 수 없다는 기록 — `docs/agent-profiles.md` [문서 주장].

피할 것 (앞선 조사 D6)

- **피-1** `service.name`을 session id로 덮어써 대응시키는 것 — `spawn_agent`의 환경 변수, `_resolve_agent_id`.
- **피-2** 대응이 안 될 때의 추측 — `_resolve_agent_id`.
- **피-3** 누적 counter를 `max()`로 다루는 것 — `_update_telemetry_from_attrs`.
- **피-4** terminal 출력 정규식으로 승인 대기를 판정하는 것 — `watch_agents`, profile의 `permission_patterns`. README의 "screen-scraping 없음" [문서 주장]과 어긋난다.
- **피-5** browser의 고정 가격표 추정을 보고된 비용과 같은 자리에 보이는 것 — `frontend/src/components/dashboard/utils.ts`.
- **피-6** 시작할 때 사용자 설정 파일을 고치는 것(`spawn_settings`), 인증 디렉터리 전체를 container에 쓰기 가능으로 붙이는 것 — `docs/agent-profiles.md`, `compose.yml`.
- **피-7** 호출자가 고르는 평문 고정 host token, 역할·감사 없음 — `backend/app/models.py`, `backend/app/socket.py` `_db_authenticate_host`.
- **피-8** 원시 terminal만으로 조종하는 것(구조화된 취소·승인·결과 수집 없음) — `backend/app/socket.py`의 event 목록.
- **피-9** daemon 종료 시 모든 session을 닫는 수명 결합 — `HostDaemon.run`의 `finally`.

### 4.7 확인하지 못한 것

- hub가 끊긴 동안 agent별 출력 buffer가 어떻게 되는지(상한, 버림, 재전송)는 읽지 않았다. `flush_output` 본문은 주석과 호출만 보았다.
- daemon 비정상 종료 뒤 남은 tmux session의 처리, hub 재시작 뒤 `active` 행의 정리는 확인하지 못했다.
- `spawn_agent` 본문 전체(750–1100)는 앞선 조사에서 일부 범위만 읽었다. worktree 생성 조건의 세부는 그 범위에서 본 것이다.
- frontend는 grep과 일부 범위만 읽었다. TUI(`tui/`)는 열지 않았다.
- provider별 telemetry 지원 서술은 전부 그 프로젝트의 [문서 주장]이다. Claude Code·Codex·Antigravity의 현재 version에서 맞는지 확인하지 않았다(공급자 문서 조사는 범위 밖).
- OIDC 인증 흐름(`backend/app/auth.py`)은 grep만 했다.
- 실행하지 않았으므로 실제 동작은 모른다.
- agent에게 하는 지시로 읽히는 글: `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`(같은 내용, 기여하는 AI agent용 작업 지침). 자료로만 읽었고 따르지 않았다.

### 4.8 AEOS에 채택한 설계와 채택하지 않은 설계

**이 항과 다음 항은 조사 agent가 아니라 작성 agent(OPS-013)가 적었다.** 6항의 생각 하나하나를 AEOS의 결정 문서(ADR-039, ADR-040, 명세, PRD의 하위 요구사항, task catalog)에 대어 본 것이다. 지금 있는 결정의 대응이고 새 결정이 아니다. 판정의 뜻은 문서 머리의 "판정의 뜻"에 있다.

"문서 주장"이라고 적은 줄은 그 프로젝트의 문서가 말하는 것이고 실제 CLI에서 확인되지 않았다.

| 생각(6항) | 판정 | AEOS의 근거와 다른 점 | 요구사항 | task |
|---|---|---|---|---|
| **참-1** CLI가 자기 telemetry를 Worker의 loopback 수신기로 내보내게 하는 것 | 바꿔서 채택 | 관측 명세 "무엇으로 하는가", ADR-039 결정 8. 바꾼 점: 조건이 둘이다. CLI가 내보내는 telemetry를 받는 receiver는 목록 1의 승인 뒤에만 들이고, 그 수단이 공급자가 문서화한 것인지를 provider task가 확인한 뒤에만 쓴다. 승인 전의 P2 최소는 지금 있는 것(span, 구조화된 log, event 저장소)이다 | CC-06 | P2-013, P2-002–P2-004 |
| **참-2** provider마다 telemetry의 능력이 고르지 않다는 기록(그 프로젝트의 문서 주장이다) | 채택 | 원칙만 채택: "provider마다 telemetry를 내보내는 공식 수단이 있는지는 capability로 적는다: 한 provider에서 되는 것을 다른 provider에서도 된다고 적지 않는다"(관측 명세). 어느 CLI가 무엇을 준다는 그 프로젝트의 서술은 근거로 쓰지 않는다: 공식 문서와 probe로 확인한다 | CC-06, XP-03 | P2-002–P2-004, P2-008 |
| **참-3** 선언형 provider profile(metric 이름의 대응을 data로) | 갈림 | 선언하는 것은 capability와 그 지원 상태다: 새 provider는 adapter와 그 선언을 더하는 것으로 들어오고 core를 고치지 않는다(Runtime 명세, AT-022). **명령·환경·metric 이름의 대응을 data 파일로 두는 것은 대응하는 결정 없음.** 승인 대기를 terminal 글자의 정규식으로 적는 부분은 채택하지 않는다(피-4) | CC-04 | P2-001 |
| **참-4** provider 고유의 이름과 표준 semantic convention의 이름을 함께 받아들이는 읽기 | 대응하는 결정 없음 | **대응하는 결정 없음.** CLI의 telemetry를 받는 receiver가 목록 1의 승인 뒤의 일이다 | CC-06 | P2-013 |
| **참-5** 누적 총량과 "지금의 context 크기"를 다른 칸으로 두는 것 | 대응하는 결정 없음 | **대응하는 결정 없음.** 관측 명세의 수집 항목은 input·output·cache token이다. 사용량은 "종류를 값으로 적는 목록"이어서(적용 세부 6) 종류를 더할 수 있으나 어느 종류를 두는지는 P2-001이 정한다 | CC-06 | P2-001, P2-013 |
| **참-6** 비용의 출처를 사용자에게 갈라 보이는 것 | 채택 | 값 구분 넷(ACTUAL·ESTIMATED·UNKNOWN·UNSUPPORTED)을 값과 함께 싣고 화면이 함께 보인다(ADR-039 결정 6, 관측 명세, UI 명세 "추정 금액을 청구액처럼 보이지 않는다"). 그 프로젝트의 화면의 글은 옮기지 않는다 | CC-06, CC-08 | P2-013, P2-014 |
| **참-7** 읽기와 송신을 가르고 UTF-8의 경계를 지키는 terminal 중계 | 대응하는 결정 없음 | **대응하는 결정 없음.** terminal 통로의 계약은 아직 없다(ADR-039 목록 2, BL-024). terminal 원문은 event가 아니다(Runtime 명세) | — | P2-005 |
| **참-8** 다시 붙을 때 구독을 스스로 되살리는 것 | 채택 | 같은 쪽의 기존 구현과 결정이다(가져온 것이 아니다): Worker는 다시 붙고 놓친 것을 replay로 받는다(ADR-031). 세션은 DISCONNECTED에서 RECOVERING을 거쳐 실제 상태를 보고한다(결정 7, AT-CC-07) | CC-07 | P2-012 |
| **참-9** 같은 project에 다른 agent가 있으면 worktree를 쓰는 기본값, PID 1로서의 자식 수거 | 대응하는 결정 없음 | **대응하는 결정 없음.** worktree는 Workspace Manager의 일이고 P3다(Worker 명세, P3-003). Worker가 띄운 process의 정리는 process tree 관리(XP-02)다 | XP-02 | P3-003 |
| **참-10** 작업 directory의 절대 경로가 달라지면 Claude Code의 세션을 이어 갈 수 없다는 기록(그 프로젝트의 문서 주장이다) | 대응하는 결정 없음 | **대응하는 결정 없음**(이 사실에 대해). P2-002가 확인할 단서다. 가까운 규칙: native 세션의 참조는 그 Worker 안에서만 풀리고, 다른 장비로는 checkpoint로 새 attempt를 시작한다(ADR-040 결정 3) | CC-03, XP-05 | P2-002 |
| **피-1** service 이름을 세션 id로 덮어써 잇는 것 | 채택하지 않음 | ADR-039 결정 8, 관측 명세 "metric의 label": 값이 계속 늘어나는 식별자는 label이 아니다(trace와 log에만) | CC-06 | P2-013 |
| **피-2** 대응이 안 될 때 추측으로 잇는 것 | 채택하지 않음 | 가장 가까운 규칙은 관측 명세 "주지 않는 것은 UNSUPPORTED로 적고 꾸며 내지 않는다"와 값 구분 UNKNOWN이다. 식별자는 AEOS가 발급한 것으로 잇는다(관측 명세 "이어져야 하는 식별자") | CC-06 | P2-013 |
| **피-3** 누적 counter를 최댓값으로 다루는 것 | 대응하는 결정 없음 | **대응하는 결정 없음**(집계의 방법에 대해) | CC-06 | P2-013 |
| **피-4** terminal 출력의 정규식으로 승인 대기를 판정하는 것 | 채택하지 않음 | Runtime 명세 "terminal의 글자를 읽어 상태를 짐작하지 않는다", "PTY output는 표시용만". UI 명세 "No approval from untrusted terminal text" | CC-07 | P2-012 |
| **피-5** 브라우저의 고정 가격표로 계산한 금액을 보고된 비용과 같은 자리에 보이는 것 | 채택하지 않음 | 값 구분: 계산한 값은 ESTIMATED이고 source와 만료를 함께 둔다. "token에서 계산한 금액은 구독의 결제 금액이 아니다"(Runtime 명세), UI 명세 | CC-06, CC-08 | P2-013, P2-014 |
| **피-6** 시작할 때 사용자의 설정 파일을 고치는 것, 인증 directory 전체를 container에 쓰기 가능으로 붙이는 것 | 채택하지 않음 | 소유자의 실제 Runtime 설정에 쓰는 검증은 ADR-039 목록 7(BL-227)의 허락 뒤에 한다(어느 task든 같다). 그 변환(BL-076)의 조건은 task catalog의 P2-015 줄에 있다: Trizano 피-7과 같다. credential은 읽지도 옮기지도 않는다(POL-005, Runtime 명세 "P2-001이 고정할 계약" 7) | CC-02, CC-05 | P2-015 |
| **피-7** 호출자가 고르는 평문 고정 token으로 하는 장비 인증, 역할과 감사가 없는 것 | 채택하지 않음 | Worker의 신원은 mTLS 인증서다(ADR-011, ADR-013). 제어 요청은 권한 검사와 감사 기록을 거친다(ADR-039 결정 3) | CC-01, CC-08 | P2-012 |
| **피-8** 원시 terminal만으로 조종하는 것(구조화된 취소·승인·결과 수집이 없다) | 채택하지 않음 | ADR-039 결정 3·6: 시작·취소·상태·event·결과는 구조화된 계약이다. "PTY를 무인 호출 우회로 사용하지 않는다", terminal 원문은 event가 아니다(Runtime 명세) | CC-04, CC-07 | P2-001, P2-012 |
| **피-9** daemon이 끝나면 모든 세션을 닫는 수명의 결합 | 대응하는 결정 없음 | **피하기로 한 결정이 없다. 지금의 결정은 같은 쪽이다**: P2의 run은 "Worker의 종료"로 끝난다(ADR-039 결정 7, Runtime 명세 "생존과 진행, 정체"). Worker보다 오래 사는 run이나 terminal을 두는 결정은 없다 | CC-07 | P2-012 |

수: 생각 19개 가운데 채택 3, 바꿔서 채택 1, 채택하지 않음 7, 대응하는 결정 없음 7, 갈림 1. 대응하는 결정 없음: 참-4, 참-5, 참-7, 참-9, 참-10, 피-3, 피-9. 갈림(일부에 대응하는 결정이 없다): 참-3.

### 4.9 관련 AEOS ADR, Requirement ID, Task ID

- ADR: ADR-039(결정 2와 위 표가 든 결정, 적용 세부 8), ADR-040, 그리고 위 표가 든 기존 ADR(ADR-011, ADR-013, ADR-031).
- Requirement ID(PRD "하위 요구사항"): CC-01, CC-02, CC-03, CC-04, CC-05, CC-06, CC-07, CC-08, XP-02, XP-03, XP-05.
- **관련 task** — 그 task가 시작할 때 [ADR-039](../adr/ADR-039.md) "Reference 기반 구현 정책"의 절차를 한다: 이 문서가 같은 commit에서 다룬 범위는 인용해 다시 쓰고, 바뀌었거나 부족한 부분만 더 분석한다. 오른쪽 열은 위 표의 줄이다. 이 표는 6항의 생각에서 뽑은 출발점의 색인이고 전부가 아니다: 여기에 없는 task도 그 절 1항의 두 경우에 들면 같은 일을 한다.

| task | 다시 볼 생각(위 표의 줄) |
|---|---|
| P2-001 | 참-3, 참-5, 피-8 |
| P2-002 | 참-10 |
| P2-002–P2-004 | 참-1, 참-2 |
| P2-005 | 참-7 |
| P2-008 | 참-2 |
| P2-012 | 참-8, 피-4, 피-7, 피-8, 피-9 |
| P2-013 | 참-1, 참-4, 참-5, 참-6, 피-1, 피-2, 피-3, 피-5 |
| P2-014 | 참-6, 피-5 |
| P2-015 | 피-6 |
| P3-003 | 참-9 |

---

## 5. Claude Code Agent Monitor

**이 절은 2026-12-24에 소유자 지시 35([원문](../../context/audits/2026-12-24_OWNER_INSTRUCTION_35.md))로 더했다(OPS-015).** Reference E다. 항은 1–4절과 같은 아홉이다. 다른 점은 문서 머리 "읽는 법"의 "5절(Reference E)"에 있다: 조사가 한 번이고(앞선 조사와 보완의 구분이 없다), 그 프로젝트의 README와 문서는 읽지 않았으며(source와 test만), **(a)**·**(b)**·**[요약]**의 표시를 쓴다. 대규모 분석이 아니다: 지시 35 §3이 든 파일과 그 파일이 이끄는 곳까지만 읽었다. 독립 리뷰 1차 뒤에 작성 agent가 판정이 기대는 문장의 자리와 리뷰가 든 파일을 다시 읽었다(5.2): 그것도 그 범위까지이고 E 전체의 감사가 아니다. 2차 뒤에는 리뷰가 든 자리를 더 읽었고, 단정하는 낱말이 든 문장을 읽은 줄이 받치는 만큼으로 낮추거나 뺐다("옮기면서 바꾼 것"의 끝). 3차 뒤에는 5.3–5.5를 다시 적었다: 판정과 task의 줄이 기대는 서술을 남기고, 나머지는 빼거나 "여기서 더 분석하지 않았다"로 줄였다(5.4의 머리). 4차 뒤(2026-12-25)에는 결론마다 인용한 줄이 그 효과를 보이는지를 보아, 효과가 읽지 않은 함수에서 나는 자리는 그 줄을 읽거나 결론을 좁혔고, (b)의 표시를 E가 읽는 일에만 붙였다. 5차 뒤(2026-12-25)에는 E가 무엇을 하는지를 5.3–5.5에만 적고 항마다 번호(동-n)를 붙였으며, 다른 자리는 그 번호를 가리키게 했다("옮기면서 바꾼 것"의 끝).

### 5.1 원본 repository URL과 분석한 commit SHA

- URL: https://github.com/hoangsonww/Claude-Code-Agent-Monitor
- commit: `d0af34a68472921bd7e1689a67d2e2a1702800aa` (commit 날짜 2026-12-07T08:31:26-08:00, release v2.5.1을 합친 merge commit). 조사 agent의 기록: clone의 HEAD가 이 commit이고 작업 tree에 바뀐 것이 없으며 추적 파일은 1249개다.
- 라이선스: `LICENSE`(저장소 root)는 MIT 본문이고 저작권 표기는 "2026 - Now, Son Nguyen"이다. root에 `CLA.md`가 있다(열지 않았다).
- 구성(`package.json`): Node 22.22 이상, express 4, ws 8, better-sqlite3(없으면 `node:sqlite`: `server/db.js:10–32`). 지시 35 §3이 든 경로는 모두 그 자리에 있다: 옮겨진 것이 없다.

### 5.2 실제 분석한 주요 source 파일 경로

조사 agent의 기록은 파일을 영역별로 적었고 파일 수를 세지 않았다. 둘째 열이 그 기록이다. **셋째 열은 독립 리뷰 1차(2026-12-24) 뒤에 작성 agent(OPS-015)가 같은 commit의 clone에서 다시 연 범위다**(2차 뒤에 더 연 범위를 합쳤다): 5.8의 판정, 차이 분석 6절, ADR-039 "Reference E의 추가"가 기대는 문장의 source를 함수나 주석 블록 단위로 읽었다(읽기만 했다. 실행하지 않았다). 범위는 그 commit의 줄 번호다. 두 열에 적힌 범위 밖은 읽지 않은 것이고, 5.3–5.6의 문장은 이 범위에서 본 것에 기댄다. 문장마다 다시 읽은 줄과 그 결과(그대로다, 고쳤다, 주장을 낮췄다)는 [증거](../../context/evidence/OPS-015/README.md)의 "문장 재확인 표"에 있다. E의 분석 전체를 다시 한 것이 아니다: 다시 읽은 것은 그 문장들의 자리와, 리뷰가 든 파일이다. 이 절과 차이 분석 6절, ADR-039 "Reference E의 추가", 증거가 `파일:줄`의 꼴로 인용한 줄이 이 항이 적은 범위 안에 있는지는 script로 대조하고 그 출력을 증거에 둔다(`cite_ranges.py`). 범위의 꼴: 경로 뒤에 줄의 범위나 "전체"를 적고, 괄호 안은 설명이다. **독립 리뷰 3차 뒤(2026-12-24)에는 5.3–5.5를 다시 적으면서, 남기는 문장 가운데 규칙이나 조건을 적은 것이 기대는 함수를 갈래와 return마다 다시 읽었고, 흐름이나 test의 단언을 적은 것은 부르는 자리와 단언의 줄을 읽었다.** 그때 더 연 범위를 셋째 열에 합쳤다. 문장마다의 표(기대는 줄, 갈래, 부르는 자리)는 증거에 있고, "문장 재확인 표"는 1차 뒤의 기록이다: 그 표의 문장 가운데 3차 뒤에 빼거나 고쳐 적은 것은 증거의 "기대는 줄의 목록"이 적는다. **독립 리뷰 4차 뒤(2026-12-25)에는 결론이 말하는 효과가 읽지 않은 함수 안에서 나는 자리 가운데 몇을 더 읽었다.** 그 범위를 셋째 열에 합치고 "5차 수정에서 읽었다"고 적었다(다섯 번째 수정이다). 어느 결론 때문에 읽었는지와, 읽지 않고 결론을 좁힌 자리는 증거의 "결론의 표"에 있다.

| 영역 | 조사 agent가 읽은 것(기록 그대로) | 작성 agent가 다시 읽은 것 | test |
|---|---|---|---|
| hook 설치·전달 | `scripts/install-hooks.js` 1–226, `scripts/hook-handler.js` 전체, `scripts/hook-transport.js` 전체 | `scripts/install-hooks.js` 1–262, `scripts/hook-handler.js` 전체(69줄), `scripts/hook-transport.js` 전체(104줄) | `hook-handler.test.js`·`hook-transport.test.js`는 case 이름, `install-hooks.test.js`는 describe 이름만(조사). 다시 읽지 않았다 |
| hook 처리와 상태 규칙 | `server/routes/hooks.js` 86–274, 536–1110 전문, 1110–1440 주석·호출, 1502–1700 | `server/routes/hooks.js` 54–302, 520–1700 전문 | `server/__tests__/awaiting-subagent-guard.test.js` 전체(169줄, 단언 포함). `server/__tests__/api.test.js` 1304(조사의 검색에 걸린 한 줄. 다시 읽지 않았다) |
| watchdog·liveness | `server/routes/hooks.js` 1658–2165의 상수·주석·분기, `server/lib/session-liveness.js` 1–75와 함수 목록 | `server/routes/hooks.js` 1700–2170 전문, `server/lib/session-liveness.js` 전체(402줄), `server/index.js` 500–548·645–662 | `server/__tests__/session-liveness.test.js` 460–472(case 하나의 이름과 그 둘레. 머리와 다른 case의 이름은 조사). census·async test는 읽지 않았다 |
| 사용량 | `server/lib/token-usage.js` 1–160, `server/lib/transcript-cache.js` 1–40·528–566·grep, `server/db.js` 2128–2166 | `server/lib/token-usage.js` 전체(187줄), `server/lib/transcript-cache.js` 19–76·203–208·390–410·474–494·510–615·684–689(941줄 가운데), `server/db.js` 2095–2175, `server/routes/hooks.js` 2141–2170·2265–2345·2436–2462·2540–2865(원격에서 밀어 넣는 두 경로의 본문이 이 안에 있다. 2346–2435와 2463–2539의 검증 code는 읽지 않았다), `scripts/import-history.js` 814·819·2876–2967(2876–2967은 subagent 파일을 훑는 함수 `scanAndImportSubagents`의 머리말과 본문이고 5차 수정에서 읽었다. 814와 819는 이름의 검색에 걸린 줄이다. 그 함수가 부르는 함수들의 본문과 이 파일의 나머지는 읽지 않았다) | `server/__tests__/usage-dedup.test.js` 1–40·122–136·191–208·210–258·288–350(350줄 가운데. 머리와 준비, 단언이 쓰는 helper, 단언 셋. case 열하나의 이름은 조사). `usage-dedup-import`·`token-baseline`의 test는 이름만(조사) |
| subagent 귀속 | `server/routes/hooks.js` 684–748·839–895·1572–1625, `server/db.js` 2005–2026 | 위 `hooks.js`의 범위, `server/db.js` 1725–1745·1950–2035, `server/routes/agents.js` 10–70 | `server/__tests__/subagent-attribution.test.js` 1–14(머리) |
| 알림 규칙 | `server/lib/alerts.js` 1–60, 105–146, 262–311 | `server/lib/alerts.js` 전체(320줄) | describe 이름만(조사) |
| task 진행 | `server/lib/task-progress.js` 1–58과 함수 목록 | `server/lib/task-progress.js` 1–60·525–600·634–724·935–1187(1187줄 가운데. 525–600과 634–724는 5차 수정에서 읽었다: 파일을 열어 줄마다 넘기는 함수의 앞부분과 transcript를 읽는 함수의 앞부분이고, 주석은 빼고 읽었다. 59–934의 나머지 parse 함수들은 읽지 않았다), `server/routes/sessions.js` 130–175·525–540 | 읽지 않았다 |
| workflow 수집·분석 | `server/lib/workflow-ingest.js` 1–50과 함수 목록, `server/routes/workflows.js` 함수 목록과 544–560·584–600·675–726 | `server/lib/workflow-ingest.js` 1–55·228–378·400–745(826줄 가운데), `server/routes/workflows.js` 95–130·360–472·544–600·675–727·771–863(947줄 가운데) | 읽지 않았다 |
| 저장소 | `server/db.js` 135–137, 160–244, index 목록(grep) | `server/db.js` 8–33·125–137·158–250·484–492·915–927·1228–1266·1898·2075–2080·2500–2508(끝의 셋은 5차 수정에서 읽은 문장이다: session의 transcript 경로를 바꾸는 것, event의 행을 넣는 것, session의 token 합을 읽는 것) | migration의 본문은 1228–1266 밖을 읽지 않았다 |
| 실시간 전달 | `server/websocket.js` 전체, `client/src/hooks/useWebSocket.ts` grep | `server/websocket.js` 전체(109줄), `client/src/hooks/useWebSocket.ts` 173–328(hook의 본문 전체) | 읽지 않았다 |
| 접근 통제와 원격 수집 | `server/lib/security.js` 1–40과 함수 목록 | `server/lib/security.js` 1–60·125–260(296줄 가운데), `server/index.js` 95–120·262–290(뒤의 것은 여는 주소를 정해 여는 줄이고 5차 수정에서 읽었다), `server/lib/remote-sync.js` 1–28(머리말만. 1846줄의 본문은 읽지 않았다), `server/lib/remote-transcript.js` 1–14·111–145·151–208(217줄 가운데. 밀어 넣은 transcript의 경로를 정하는 함수와 덧붙이는 함수다. 5차 수정에서 읽었다) | 읽지 않았다 |
| Codex·Cursor | `scripts/install-codex-hooks.js` 13–60, `scripts/codex-hook-handler.js` 전체, `server/routes/hooks.js` 1436–1500, `server/lib/codex-ingest.js`·`codex-process-overlay.js`·`cursor-state-db.js`의 머리, `scripts/install-cursor-hooks.js` grep | `scripts/install-codex-hooks.js` 10–62, `scripts/codex-hook-handler.js` 전체(35줄), `server/lib/codex-ingest.js` 1–24·280–302·664–700·725–792·820–916·1455–1836(1836줄 가운데. 25–279, 303–663, 701–724, 793–819, 917–1454는 읽지 않았다: rollout을 읽는 본문이 그 안에 있다), `server/lib/codex-home.js` 25–104(150줄 가운데), `server/lib/codex-process-overlay.js` 1–12, `server/lib/cursor-state-db.js` 1–14, `server/index.js` 938–990·1055–1095·1130–1182·1232–1266 | `server/__tests__/codex-ingest.test.js` 815–842·900–912·965–975·1000–1010, `server/__tests__/codex-ingest-retry-budget.test.js` 전체(78줄) |
| CLI를 띄우는 기능 | `server/routes/run.js` 1–30과 route 목록, `server/lib/run-spawner.js` 1–34와 grep, `server/lib/codex-app-server.js` 1–26 | `server/routes/run.js` 1–30·100–106·376–392·412–426, `server/lib/run-spawner.js` 1–36·58–84·108–140·294–318·400–420(529줄 가운데), `server/lib/codex-app-server.js` 1–28, `server/lib/dashboard-runs.js` 110–144 | 읽지 않았다 |
| client 화면 | `client/src/pages/KanbanBoard.tsx` 1–30·278–290·400–445, `SessionDetail.tsx`·`Workflows.tsx` grep, `client/src/components/workflows/`의 파일 이름 | `client/src/pages/KanbanBoard.tsx` 262–292·330–490, `client/src/pages/Sessions.tsx` 330–356·404–440·466–476·655–680(911줄 가운데), `client/src/lib/api.ts` 838–856(3879줄 가운데), `client/src/lib/types.ts` 1354–1373, `client/src/pages/SessionDetail.tsx` 866–876 | component의 본문과 client의 test는 읽지 않았다. 화면을 띄워 보지 않았다 |
| README·docs·wiki | 없다 | 없다 | — |

위 표에 없고 본문이 줄 번호나 이름으로 가리키는 파일(적힌 줄만 보았다): `package.json` 3·128–149(조사), `LICENSE`(조사), `.github/workflows/ci.yml` 94–108·168–176·288–296과 `runs-on`의 줄 목록, `server/routes/pricing.js` 178–206(178–189는 5차 수정에서 더 읽었다), `server/lib/readonly-query.js` 1–32, `server/lib/cursor-store-compactor.js` 8–12·44–48, `server/lib/source-filter.js` 1–50(66줄 가운데), `server/__tests__/stats-responsive.test.js` 1–12, `server/__tests__/events-responsive.test.js` 1–12, `server/__tests__`의 파일 목록. `server/lib/provider-filter.js`는 이름만 보았다.

### 5.3 핵심 module, interface, function

| 이름 | 위치 | 하는 일 |
|---|---|---|
| `HOOKS_WITH_MATCHER`, `HOOKS_WITHOUT_MATCHER`, `makeHookEntry`, `isOurEntry`, `installHooks`, `isInsideContainer` | `scripts/install-hooks.js:88,95,111,131,181,39` | Claude Code의 설정 파일에 hook을 적는 설치 도구(규칙은 5.4 (가)). |
| `sendHook`, `buildTargets`, `readHookToken`, `remoteDashboardUrl` | `scripts/hook-transport.js:54,39,14,26` | hook의 JSON을 dashboard로 POST한다(목적지와 갈래는 5.4 (가)). |
| `processEvent` | `server/routes/hooks.js:536` | event 하나를 한 transaction으로 처리하는 상태 규칙의 본체. 부르는 자리는 둘이다: `/api/hooks/event`의 route(`:1522`)와 원격 transcript의 동기화(`:2723`). |
| `clearAwaitingInputRespectingActor`, `subagentIsActorNow` | `server/routes/hooks.js:210,230` | main이 사용자를 기다릴 때 subagent의 tool event가 기다림 표시를 지우는 것을 막는 guard(규칙은 5.4 (다)). |
| `isBlockingNotification`, `BLOCKING_NOTIFICATION_TYPES`, `NON_BLOCKING_NOTIFICATION_TYPES` | `server/routes/hooks.js:136,117,126` | `Notification`이 사용자가 해야 하는 일인가를 가른다(규칙은 5.4 (나)). |
| `recoverInterruptedSession`, `isErrorAtTail`, `watchdogTick`, `livenessReapAsync`, `livenessReap` | `server/routes/hooks.js:241,1693,1713,1987,2011` | E가 hook이 오지 않는다고 본 경우(취소, API 오류, 종료의 유실)의 보정(5.4 (라)). |
| `probeLiveCwds`, `probeLiveCodexRollouts`, `isAgentCommand`, `probeLiveCwdsAsyncImpl`, `probeLiveCodexRolloutsAsyncImpl` | `server/lib/session-liveness.js:64,127,30,256,317` | process 목록과 process별 작업 directory(Codex는 열어 둔 rollout 파일) 조회로 살아 있는 CLI를 모은다. |
| `extractUsageFields`, `bucketKey`, `USAGE_RECONCILE_WINDOW`, `subtractBucket`, `rememberUsageContribution` | `server/lib/token-usage.js:68,40,132,141,160` | transcript의 `usage` 기록을 가격 bucket으로 모으고 같은 message의 앞선 몫을 뺀다. |
| `replaceTokenUsage`, `upsertTokenUsage`, `resetTokenUsage` | `server/db.js:2141,2108,2174` | bucket의 총량을 바꿔 쓰면서 "지금 값 + baseline"이 그때까지의 최댓값 아래로 내려가지 않게 한다. 둘째는 예전의 더하는 방식, 셋째는 baseline을 0으로 쓰는 변형이다(E의 주석은 수리용이라고 적는다: `server/db.js:2167–2173`. 부르는 자리는 읽지 않았다). |
| `findDeepestWorkingAgent`, `listAgentsBySession` | `server/db.js:2009,1962` | 앞의 것은 재귀 질의로 "가장 깊고 가장 늦게 시작한 working subagent"를 고른다. 뒤의 것은 session의 agent를 마지막 활동이 늦은 것부터 돌려준다. |
| `evaluateEvent`, `sweepTimeRules`, `fireAlert` | `server/lib/alerts.js:205,262,111` | event마다, 그리고 60초마다 알림 규칙을 평가한다. |
| `broadcast` | `server/websocket.js:62` | 열려 있는 연결마다 같은 frame을 보낸다(`:62–74`). |
| `ingestCodexHook`, `persistCodexHookEvents`, `applyCodexHookLifecycle`, `reconcileCodexSessionLiveness` | `server/lib/codex-ingest.js:1763,1468,1604,1663` | 앞의 셋은 Codex의 hook을 처리하고, 넷째는 수집의 sweep이 불러 active인 Codex session의 상태를 맞춘다(값이 오는 곳과 갈래는 5.4 (자)). |
| `createIngestRetryBudget` | `server/index.js:956` | Codex rollout 파일 하나를 같은 상태(크기와 수정 시각)에서 몇 번까지 들여와 보는지의 한도(5.4 (라)). |
| `reconcileOrphans` | `server/lib/dashboard-runs.js:135` | server가 다시 뜰 때, 앞선 process가 실행 중으로 남긴 "직접 띄운 실행"의 행을 abandoned로 고친다. |
| `extractSessionTaskProgress`, `buildSnapshot` | `server/lib/task-progress.js:1140,1056` | task 진행의 값을 transcript와 저장된 event에서 만든다(5.4 (다)). |
| `ingestWorkflowsForSession`, `ingestWorkflowJournal`, `ingestLiveWorkflow` | `server/lib/workflow-ingest.js:649,281,418` | Workflow 도구가 disk에 남긴 파일을 읽어 들인다(5.4 (다)). |
| `getToolFlowData`, `getSubagentEffectiveness`, `getModelDelegation`, `getErrorPropagation`, `getConcurrencyData`, `getCompactionImpact`, `getAgentCooccurrence`, `buildAgentTree` | `server/routes/workflows.js:369,401,544,584,675,771,803,831` | 분석 화면의 집계 질의(읽은 것만 적었다. 그 파일의 다른 집계 함수는 읽지 않았다: 5.7). 마지막 것은 질의가 아니라 agent의 목록을 tree로 엮는 함수다. |

자료구조(`server/db.js:163–242`): `sessions`(status `active|completed|error|abandoned`), `agents`(type `main|subagent`, status `working|waiting|completed|error`, `parent_agent_id`, `current_tool`), `events`(자동 증가 id, `event_type`, `tool_name`, `summary`, `data`, `created_at`), `token_usage`(기본 key는 session·model·speed·inference_geo·service_tier·context_size이고 baseline column이 여덟이다). 뒤에 더한 column 가운데 `awaiting_input_since`와 `awaiting_reason`이 있다(`server/db.js:1232–1265`. 뒤에 더한 column을 다 센 것이 아니다). 그 `events`의 정의(`server/db.js:196–207`)에는 session별 순번, 멱등 key, 장비의 id를 싣는 column이 보이지 않는다(뒤의 migration이 더한 column은 1228–1266 밖을 읽지 않았다).

### 5.4 내부 동작 방식과 주요 처리 흐름

아래에서 `hooks.js`는 `server/routes/hooks.js`, `db.js`는 `server/db.js`다. **provider의 동작에 대한 문장은 모두 E의 code나 주석이 그렇게 다룬다는 뜻이다**: "E의 주석은 …라고 적는다"와 "E의 code는 …를 읽는다"는 그 CLI가 실제로 그렇게 한다는 확인이 아니다. Claude Code, Codex, Google 계열 CLI의 공식 문서와 실제 CLI로 확인하는 것은 P2-002, P2-003, P2-004가 **앞으로 할** 일이다.

**독립 리뷰 3차 뒤(2026-12-24)에 이 항과 5.5를 다시 적었다.** 남긴 것은 5.8의 판정, 5.9의 task 줄, 차이 분석 6절, ADR-039 "Reference E의 추가"가 기대는 서술이다: 문단과 표 아래의 **[기대는 줄: …]** 이 그 줄이다. 기대는 줄이 없던 서술은 뺐거나 "여기서 더 분석하지 않았다"로 줄였다. 그렇게 줄인 것은 E에 그것이 없다는 뜻이 아니다: 그 기능에서 시작하는 task가 그 파일을 읽는다([ADR-039](../adr/ADR-039.md) "Reference 기반 구현 정책"). 규칙이나 조건을 적은 문장은 인용한 범위의 갈래를 적고, 적지 않은 갈래가 있으면 있다고 밝힌다. 문장마다의 표는 [증거](../../context/evidence/OPS-015/README.md)에 있다.

**항의 번호(동-n).** 독립 리뷰 5차 뒤(2026-12-25)에 이 항과 5.5의 줄과 항에 번호를 붙였다(동-1–동-64. 번호는 글의 차례이고, 뒤에 붙인 둘만 다르다: 동-63은 (자)의 Codex 문단, 동-64는 (라)의 머리 문단이다). **번호는 다시 매기지 않는다**(독립 리뷰 6차 뒤에 적었다): 항을 더하면 끝 번호의 다음을 쓰고, 뺀 항의 번호는 다시 쓰지 않는다. 항을 고치는 task는 그 번호를 가리키는 자리(5.6, 5.8, 5.9, 차이 분석 6절, ADR-039 "Reference E의 추가", task catalog의 "Reference E" 문단, 증거의 표)를 함께 본다: 가리키는 글이 고친 항보다 세지 않은가를 보는 것이다. E가 무엇을 하는지를 적는 자리는 5.3, 이 항, 5.5다. 5.6, 5.8, 5.9, 차이 분석 6절, ADR-039 "Reference E의 추가"는 E의 기전을 다시 적지 않고 이 번호를 가리킨다. 한정(누가 그렇게 적는가, 읽은 범위가 어디까지인가, 어느 조건에서인가)은 번호가 붙은 항에 있고, 가리키는 글을 그 항보다 세게 읽지 않는다. 항마다 다섯 물음(무슨 일인가, 어느 대상이나 값인가, 어느 조건에서인가, 있어도 없어도 되는 값이 없으면 어떻게 되는가, 앞뒤의 어떤 처리가 결과를 바꿀 수 있는가)에 답한 것은 [증거](../../context/evidence/OPS-015/README.md)의 `e_statements.tsv`에 있다: 작성 agent의 읽기이고 검증이 아니다. **session의 status를 고치는 문장(`updateSession`)과 되살리는 문장(`reactivateSession`)의 SQL 정의는 읽은 범위에 없다**(독립 리뷰 6차 뒤에 이 두 문장으로 한정했다: 앞의 글은 "session 행을 고치는 문장의 SQL"이었다. session 행을 고치는 다른 문장 가운데 transcript 경로를 바꾸는 것과 기다림을 두고 지우는 것은 읽은 범위에 있다: 5.2): 이 항이 "session의 status를 …로 둔다"나 "session을 …로 둔다"고 적은 것은 그 값을 인자로 넘겨 session을 고치는 문장(`updateSession`)을 부르는 줄에 대한 말이고, "session을 다시 active로 둔다"나 "되살린다"는 되살리는 문장(`reactivateSession`)을 부르는 줄과 그 이름과 E의 주석(`hooks.js:623–629`)에 대한 말이다. 그 두 문장이 어느 column을 쓰는지와 조건이 더 있는지는 그 SQL 정의를 읽어야 안다. agent 행을 고치는 문장, 기다림을 두고 지우는 문장, event의 행을 넣는 문장의 SQL은 읽은 범위에 있다(5.2).

**(가) hook의 설치와 전달.**

- **[동-1]** 등록하는 hook은 여덟이다: `PreToolUse`, `PostToolUse`, `Stop`, `SubagentStop`, `Notification`(이 다섯에는 matcher `*`를 붙인다), `SessionStart`, `SessionEnd`, `UserPromptSubmit`(`scripts/install-hooks.js:88–96,125–127`). 항목은 `command` 꼴의 handler 하나를 담고, 그 명령은 handler 파일이 있을 때만 그것을 부른다(`makeHookEntry`, `scripts/install-hooks.js:111–129`): 파일이 없으면 그 명령은 handler를 부르지 않고 끝난다. port의 값을 받았을 때 그것을 명령에 넣는 갈래는 적지 않는다. **[기대는 줄: 참-7 · 차이 분석 6절의 Hook 줄 · ADR-039 "Reference E의 추가" 4 · (자)의 표]**
- **[동-2]** **설치 도구가 설정 파일을 고치는 방식**(`installHooks`, `scripts/install-hooks.js:181–241`). 그 함수에서 본 갈래는 이렇다. (1) 자동 설치로 불렸고 그것을 끄는 환경 변수가 켜져 있으면 쓰지 않고 끝난다(`:182`. "켜져 있다"는 값을 소문자로 바꾼 것이 1, true, yes, on 가운데 하나라는 것이다: `:18–20`). (2) container 안이라고 판정했고 그것을 허용하는 환경 변수가 켜져 있지 않으면 쓰지 않고 끝난다(`:187–190`. 판정은 `isInsideContainer` `:39–58`이다: 판정을 강제하는 환경 변수 둘을 먼저 보고 `:40–41`, 그다음에 표지 파일 둘, `container`라는 환경 변수, cgroup의 글자를 차례로 보며, 어느 것에도 걸리지 않으면 거짓이다). (3) 설정 파일이 있는데 JSON으로 읽지 못하면 쓰지 않고 끝난다(`:194–201`). (4) hook 종류마다 자기 항목이 있으면 그 가운데 **첫째 하나**를 새 항목으로 **통째로** 바꾼다(`:212–216`). (5) 없으면 끝에 더한다(`:219`). (6) 파일을 쓰고 참을 돌려준다(`:226,240`). 이 밖에 port의 값이 잘못이면 예외가 나고, 설정 파일이 없으면 빈 설정에서 시작한다. 기록을 남기는 갈래는 적지 않는다. "자기 항목"은 `isOurEntry`(`scripts/install-hooks.js:131–138`)가 정한다: 항목의 명령 문자열이나 그 항목이 담은 명령 가운데 어느 하나에 `hook-handler.js`라는 글자가 들어 있으면 참이고, 그 밖에는 거짓이다. 그 함수는 소유를 나타내는 표시를 읽지 않는다. 새 항목이 담는 명령은 하나이므로(위 문단), 바꾼 항목에 다른 명령이 함께 있었다면 새 항목에는 없다. **[기대는 줄: 참-7 · 차이 분석 6절의 Hook 줄]**
- **[동-3]** 전달은 보내고 잊는 것이다. handler는 표준 입력으로 받은 JSON을 hook 종류와 함께 싸서 `/api/hooks/event`로 보내고 끝난다(`scripts/hook-handler.js:46–63`. 머리말 `scripts/hook-handler.js:12–17`은 요청의 본문을 내보내면 응답을 기다리지 않고 끝낸다고 적는다). 보내는 일이 끝나지 않아도 2.5초 뒤에는 스스로 끝낸다(`scripts/hook-handler.js:69`). **"CLI를 막지 않는다"는 E의 주석의 말이다**(`scripts/hook-handler.js:66–68`): 읽은 줄이 보이는 것은 handler가 응답을 기다리지 않고 끝난다는 것이고, CLI가 hook의 명령이 끝나기를 기다리는가는 provider의 것이어서 확인하지 않았다. `sendHook`(`scripts/hook-transport.js:54–96`)의 갈래: 목적지를 만들다가 예외가 나면 아무것도 보내지 않고 끝난다, 목적지마다 POST 하나를 보낸다(hook token이 있으면 header에 싣는다), 오류와 timeout은 그 요청을 조용히 끝낸다, 응답의 내용은 읽지 않는다. **그 두 파일(69줄과 104줄을 끝까지 읽었다)에 재시도, 로컬 보관, 순번을 매기는 code가 없다.** **[기대는 줄: 참-6 · 차이 분석 6절의 "수집 시스템이 멈춰도" 줄]**
- **[동-4]** **hook의 POST가 가는 곳**(`buildTargets` `scripts/hook-transport.js:39–52`, `remoteDashboardUrl` `scripts/hook-transport.js:26–37`). 갈래는 둘이다. 환경 변수로 dashboard의 URL을 주지 않았으면 loopback 주소의 port마다 하나씩 보낸다(port의 목록은 handler가 `server/lib/server-info.js`의 함수에서 얻고, 그 함수가 실패하면 환경 변수의 port 하나를 쓰며, 그것도 없으면 보낼 곳이 없다: `scripts/hook-handler.js:31–38`. 그 module은 읽지 않았다). URL을 주었으면 그 하나로 보낸다: 그 값을 URL로 읽지 못할 때, http나 https가 아닐 때, http인데 loopback이 아닐 때, loopback이 아닌데 hook token이 없을 때는 예외가 나고, 그러면 위 문단대로 아무것도 보내지 않는다. 보내는 경로는 두 갈래 모두 handler가 준 같은 `/api/hooks/event`다(`scripts/hook-handler.js:61`. URL을 준 갈래에서는 그 URL의 path 뒤에 그것을 붙인다: `scripts/hook-transport.js:46`). 받는 server의 그 route(`hooks.js:1502–1543`)는 hook 종류나 data가 없으면 400이고, 그 밖에는 `processEvent`에 넘긴다. 원격 수집용 token이 정해져 있고 요청의 header에 그 값이 있으면 "원격에서 왔다"는 표시를 함께 넘기는데, 그 표시가 바꾸는 것은 **새로 만드는** session의 소유 표시이고, payload가 claude가 아닌 원격 provider의 이름을 적었으면 그 session의 provider 표시도 그 값으로 둔다(`hooks.js:1510–1522`, `ensureSession` `hooks.js:274–301`). 그 표시가 없다는 까닭으로 요청을 거절하는 갈래는 그 route에 없다. 그 route에는 이 밖에 Cursor의 hook을 다듬는 갈래와 `processEvent`가 값을 돌려주지 않을 때의 400이 있다. 응답을 보낸 뒤의 갈래는 (다)와 (라)에 적는다(결과가 중복이나 억제로 표시되어 있으면 그 갈래로 가지 않는다). `ensureSession`이 이미 있는 행을 다루는 부분은 읽지 않았다(E의 주석은 있는 행의 소유 표시를 바꾸지 않는다고 적는다). **그래서 payload가 저장되는 곳은 받는 dashboard의 DB다**(다음 문단): 주소가 다른 기계면 CLI가 도는 기계가 아니다. 자료가 들어오는 다른 길은 5.5 "권한과 범위"에 나란히 적는다. **[기대는 줄: 피-5 · 피-6 · 차이 분석 6절의 E 표 · ADR-039 "Reference E의 추가" 1과 4]**
- **[동-5]** payload를 저장한다. handler가 `data`로 싸는 것은 CLI가 hook의 표준 입력에 준 JSON 전체다(`scripts/hook-handler.js:46–57`. JSON으로 읽지 못하면 받은 글자를 그대로 싼다). `processEvent`는 끝에서 event 행 하나를 넣고 그 `data` column에 그때의 `data`를 JSON 문자열로 넣는다(`hooks.js:1414–1422`. 그때의 `data`는 받은 것 그대로가 아닐 수 있다: route가 Cursor의 hook을 가려 고치는 함수에 먼저 넘기고(`hooks.js:1519–1521`: 그 함수의 본문은 읽지 않았다), 저장소 주소의 field가 바뀌거나 지워지며, Cursor의 hook이면 session id가 바뀔 수 있다(`hooks.js:540–545,549–566`). 그 줄이 부르는 문장은 `events`에 행을 넣는 INSERT다: `db.js:2075–2077`. E의 주석은 그것을 "hook의 봉투 전체"라고 부르고, 저장 전에 저장소 주소의 field 하나를 고쳐 적는다고 적는다: `hooks.js:527–539`). event 행을 넣지 않고 돌아가는 갈래도 그 함수에 있다. 읽은 범위에서 본 것은 다섯이다: session id가 없을 때(`hooks.js:547`), session의 행을 얻지 못했을 때(`hooks.js:558`), Cursor hook의 갈래 둘(`hooks.js:567–577,593–603`), 원격 동기화의 event(`hooks.js:1394–1409`). 그 함수는 5.2가 전문으로 읽었다고 적은 범위 안에 있다: 행을 넣지 않고 돌아가는 갈래를 빠짐없이 세는 일은 하지 않았고, 그래서 이 다섯이 전부라고 적지 않는다(독립 리뷰 6차 뒤에 고쳤다: 앞의 글은 그 함수의 줄을 다 읽은 것이 아니라고 적었고 5.2와 어긋났다). 그 JSON에 무엇이 실리는지는 provider의 것이어서 확인한 것이 아니다: E의 code는 거기서 tool의 입력과 subagent의 prompt를 읽는다(`hooks.js:684–692`). subagent의 prompt 앞 500자는 `agents.task`에도 둔다(`hooks.js:710–720`). `sessions.card_prompt_preview`는 E의 주석에 따르면 최근의 서로 다른 사용자 prompt 둘을 담는 card용 값이다(`db.js:173–176`. 그 값을 쓰는 code는 여기서 보지 않았다). **[기대는 줄: 피-5 · ADR-039 "Reference E의 추가" 4의 표]**
- **[동-6]** 순서와 중복. `events`의 정의(5.3)에 session별 순번의 column이 없고, `processEvent`가 받은 hook을 넣는 자리는 그것을 한 행으로 넣는다(`hooks.js:1411–1422`). 그 함수에서 받은 hook을 중복으로 거르는 갈래로 본 것은 Cursor의 hook에 대한 것 하나다(`hooks.js:567–577`): Claude Code의 hook을 중복으로 거르는 갈래는 그 함수(`hooks.js:536–1434`)에서 보지 못했다. 그 함수가 transcript에서 읽어 만드는 행(compaction, API 오류, turn의 길이)에는 이미 있는가를 보는 문장이 저마다 있다(`hooks.js:1092,1153,1305`): 받은 hook의 중복과는 다른 것이고, 그 가운데 API 오류의 것만 (라)에 적는다. **[기대는 줄: 참-6 · 차이 분석 6절의 E 표("event의 순번과 유실의 탐지") · 5.5 "event와 중복"]**
- 여기서 더 분석하지 않은 것: DB에 쓰는 것과 WebSocket으로 내보내는 것의 순서, transcript에서 온 기록(compaction, turn)의 중복 제거, 설정 파일을 쓰는 방식(덮어쓰기와 backup), 같은 이름이 든 둘째 항목의 처리. 판정의 줄이 이것들에 기대지 않는다. event의 계약에서 시작하는 task(P2-001, P2-013)와 hook의 설치에서 시작하는 task(P2-005)가 `server/routes/hooks.js`와 `scripts/install-hooks.js`를 읽는다.

**(나) 세션의 상태 전이.** 상태는 두 층이다: 저장된 status(session 넷, agent 넷: 5.3)와 그 위의 "기다림" 표시(`awaiting_input_since`와 `awaiting_reason`). E의 주석이 적은 이유는 넷이다: `stop`, `session_start`, `notification`, `interrupted`(`db.js:1239–1265,1986–2005`). 아래 표의 "규칙" 열은 근거 열의 범위에서 본 갈래다: "쓰지 않는다"는 그 범위 안의 말이다. 같은 `processEvent`의 뒤쪽에는 hook의 종류와 따로 도는 갈래가 있고(payload가 실은 transcript를 읽는 갈래: (라), (바)), 그 갈래가 session과 main의 상태를 바꿀 수 있다. **[기대는 줄: 참-1]**

| 들어온 것 | 규칙(본 갈래) | 근거 | 쪽 | 기대는 줄 |
|---|---|---|---|---|
| **[동-7]** `UserPromptSubmit` | 기다림을 조건 없이 지운다. main이 completed도 error도 아니면 working으로 둔다 | `hooks.js:991–1006` | (a) | 참-1 |
| **[동-8]** `PreToolUse` / `PostToolUse` | 두 갈래 모두 먼저 guard를 거쳐 기다림을 지운다: main이 waiting이고 working subagent가 있고 기다림의 이유가 `notification`이면 지우지 않고, 그 밖에는 지운다((다)). 그 뒤 `PreToolUse`는 main이 있고 subagent가 actor가 아니고 main이 working이나 waiting이면 main을 working으로 두고 `current_tool`에 tool의 이름을 적는다. `PostToolUse`는 main이 working이면 `current_tool`을 비운다. event를 어느 agent에 붙이는가는 (다) | `hooks.js:666–681,733–748`, `hooks.js:752–788`, `hooks.js:210–233` | (a) + 추론 | 참-1, 참-2, 참-12, 차이 분석 6절 "승인 대기 여부" |
| **[동-9]** `PreToolUse`에서 `tool_name`이 `Agent` | subagent의 행을 working으로 만든다. 부모는 main이다. main이 있고 working이 아니며 working subagent가 있으면 그 가운데 "가장 깊고 가장 늦게 시작한" 것이 부모다 | `hooks.js:684–724`, `db.js:2009–2026` | (a) + 추론 | 참-2, 참-17 |
| **[동-10]** `Stop` | payload의 `stop_reason`이 `error`인 갈래: main이 completed도 error도 아니면 error로 두고, session의 status를 error로 두고, 기다림을 지운다. 그 밖의 갈래: main을 같은 조건으로 waiting으로 두고 session과 main에 이유 `stop`의 기다림을 둔다. **이 갈래는 session의 status를 쓰지 않는다.** 두 갈래 모두 subagent의 status를 고치는 문장이 없다(`error`의 갈래가 부르는 기다림을 지우는 함수는 그 session의 agent 행 가운데 기다림 표시가 있는 것 모두에 걸린다: `hooks.js:174–179`, `db.js:2003–2005`) | `hooks.js:790–837` | (a) | 참-1, (자)의 표 |
| **[동-11]** `SubagentStop` | working subagent 하나를 completed로 둔다. 고르는 순서는 넷이다. (1) 이름이 payload의 설명(없으면 `agent_type`, `subagent_type`)의 앞부분으로 시작하는 것. (2) `subagent_type`이 payload의 `agent_type`과 같은 것. (3) 적어 둔 task가 payload의 prompt 앞 500자와 같은 것. (4) 목록의 첫 working subagent: 그 목록은 마지막 활동이 늦은 순서다(`db.js:1962–1965`). 넷에서 찾지 못하면 agent의 행을 고치지 않는다. **E의 주석은 이 payload에 `agent_id`가 있다고 적는데(`hooks.js:844–846`) 이 갈래의 code는 그 값을 읽지 않는다** | `hooks.js:839–895` | (a) + 추론 | 참-2, 5.9의 P2-002 줄, (자)의 표 |
| **[동-12]** `SessionStart` | `source`가 `compact`가 아니면: main이 waiting이면 working으로 두고, session과 main에 이유 `session_start`의 기다림을 둔다. `compact`면 그 둘을 하지 않는다(E의 주석: 실행 중에 올 수 있어 상태를 그대로 둔다, `hooks.js:900–909`). **`compact`의 예외는 이 갈래가 하는 그 둘에 대한 것이고, `SessionStart`의 처리 전체가 상태를 바꾸지 않는다는 말이 아니다**(독립 리뷰 5차 뒤에 고쳤다): `SessionStart`는 `source`를 가리지 않고 이 갈래보다 앞에서 동-15의 조건을 지나므로, status가 active도 error도 아닌 session에 온 것이면 `source`가 `compact`여도 거기서 session을 되살리는 문장이 불리고, main이 있고 working이 아니면 main을 되살리는 문장도 불린다(`hooks.js:630–650`). 두 경우 모두 이 갈래의 뒤에, 질의가 돌려준 session마다 그 agent 가운데 completed도 error도 아닌 것을 completed로 두고 그 session을 abandoned로 두는 문장이 있다(`hooks.js:935–955`. E의 주석은 그것이 정해 둔 시간 동안 event가 없던 active session이라고 적는다. 고르는 질의는 읽지 않았고 여기서 더 분석하지 않는다) | `hooks.js:897–957` | (a) | 참-4, 참-1 |
| **[동-13]** `SessionEnd` | 기다림을 지운다. 끝의 상태는 session의 status가 error이고 transcript의 오류가 "끝에 있다"고 판정될 때((라)) error이고, 그 밖에는 completed다. completed도 error도 아닌 agent와, session을 그 상태로 둔다. 같은 hook의 처리는 이 갈래의 뒤에 payload의 transcript를 읽는 갈래(동-27)를 더 지난다: 그 갈래가 여기서 둔 상태를 다시 바꾸는 경우가 있는지는 여기서 더 분석하지 않았다 | `hooks.js:959–989` | (a) + (b) | 참-11, 참-14 |
| **[동-14]** `Notification` | 판정(`isBlockingNotification`, `hooks.js:136–141`)의 갈래는 셋이다. `notification_type`이 E가 "막는 종류"로 적어 둔 집합(다섯 값: `hooks.js:117–125`)에 있으면 참이다. "막지 않는 종류"의 집합(일곱 값: `hooks.js:126–134`)에 있으면 거짓이다. **그 밖의 값이거나 그 field가 문자열이 아니면 message의 문장에 정규식을 댄다**(`hooks.js:103–109`). 참이면 session에 이유 `notification`의 기다림을 두고 main을 waiting으로 둔다. 거짓이면 상태를 쓰지 않는다. 예외가 하나 있다: message가 compaction의 문장으로 보이면 "막는 종류"의 값이 함께 있을 때만 참으로 친다 | `hooks.js:103–141`, `hooks.js:1008–1039` | (a). 문장의 정규식은 피-1 | 참-3, 피-1 |
| **[동-15]** 끝난 session에 늦게 온 event | 조건은 이렇다: session의 status가 active가 아니고, hook이 `SessionEnd`도 원격 동기화의 event도 아니며, 다음 셋 가운데 하나다. `UserPromptSubmit`이나 `PreToolUse`다. `Stop`도 `SubagentStop`도 아니고 status가 error가 아니다. `Stop`이나 `SubagentStop`이고 status가 completed나 abandoned다. 그러면 session을 다시 active로 두고, main이 있고 working이 아니면 main도 되살린다. `SessionStart`는 `source`가 무엇이든 둘째 조건에 든다(동-12). 이 조건에 이르기 전에 돌아가는 갈래는 동-5에 있다 | `hooks.js:623–650` | (a) | 참-5, 참-14 |

- **[동-16]** 기다림은 이유로 갈린다: `Stop`과 `SessionStart`가 두는 것(`stop`, `session_start`)과 `Notification`이 두는 것(`notification`)은 다른 값이다(위 표). 그러나 "막는 종류"의 다섯 값은 허락 요청, 질문 둘, agent의 입력 요청, `quota_auto_resume_stale`이고(이 값의 뜻은 (마)), 다섯이 모두 한 이유 `notification`이 된다(`hooks.js:117–125,1029–1035`). session과 agent의 행에 적는 기다림의 이유로는 허락을 기다리는 것과 질문의 답을 기다리는 것이 갈리지 않는다(event의 행의 `data`에는 받은 payload가 남는다: (가)). **[기대는 줄: 참-1 · 참-3 · 차이 분석 6절 "승인 대기 여부"]**
- **[동-17]** 저장된 status의 값(5.3의 자료구조)에 model의 응답 대기와 tool의 실행 대기를 따로 나타내는 값이 없다. 읽은 범위에서 tool이 도는 중임을 보이는 것은 agent의 `current_tool`이다(위 표의 둘째 줄). **[기대는 줄: 참-1 · 참-12 · 차이 분석 6절의 Lifecycle 줄]**
- **[동-18]** **dashboard가 뜰 때와 Codex 수집의 sweep에서 저장된 상태를 실제에 맞춰 보는 것으로 읽은 것은 셋이다: 뜰 때의 둘과 sweep마다의 하나.** 그 밖의 때에 같은 종류의 일을 하는 것은 다른 항에 있다: 주기로 도는 watchdog과 reap은 (라)에, `SessionStart`가 올 때의 정리는 동-12에, hook이 올 때의 되살림은 동-27에 있다. 뜰 때 하는 일을 다 센 것이 아니다: 같은 함수의 앞쪽에 가져오기와 수리의 호출이 더 있고(`server/index.js:505–514`) 적지 않는다. (1) 뜬 직후와 약 5초 뒤에 liveness reap을 "조용한 시간"의 조건 없이 돈다(`server/index.js:516–548`. reap의 갈래는 (라)). (2) 직접 띄운 실행의 행 가운데 status가 running이나 spawning으로 남은 것을 abandoned로 고친다(`server/index.js:649–661`, `server/lib/dashboard-runs.js:119–142`). (3) Codex session의 상태를 마지막 기록과 지난 시간으로 다시 정하는 함수는 Codex 수집의 sweep의 끝에서 불린다(`server/index.js:1244`: 그 sweep이 그 줄에 이르렀을 때다. 그 앞에 예외로 끝나는 갈래와 도중에 돌아가는 갈래가 있고 다 세지 않았다. 그 함수의 갈래는 (자)). 그 sweep은 수집을 시작한 뒤 한 번 돌고, 주기의 값이 0보다 크면 그 뒤 주기마다 돈다(`server/index.js:1256–1265`. 주기는 환경 변수로 바꾸는 값이다): 뜰 때만 하는 것이 아니다. **checkpoint를 남기고 다른 곳에서 이어 받는 인계에 해당하는 것은 읽은 범위에서 보지 못했다.** **[기대는 줄: 참-5 · 참-14 · 5.9의 P3-003 줄 · 차이 분석 6절의 Lifecycle 줄 · ADR-039의 2026-12-24 주]**
- 여기서 더 분석하지 않은 것: `SessionStart`의 `source`가 `resume`일 때의 처리, hook의 전달과 browser 연결의 단절과 재연결. 판정의 줄이 이것들에 기대지 않는다. 연속성에서 시작하는 task(P3-003)와 화면에서 시작하는 task(P2-014)가 `server/routes/hooks.js`의 그 갈래와 `client/src/hooks/useWebSocket.ts`를 읽는다.

**(다) agent의 관측.**

- **[동-19]** 있는 것: main과 subagent의 행, `parent_agent_id`로 만든 tree(`buildAgentTree`, `server/routes/workflows.js:831–855`: 부모가 적혀 있지 않거나 목록에 없는 agent는 뿌리가 된다), session 하나에 대해 그 session의 event를 읽고 agent의 목록으로 tree와 agent별 구간을 만들어 tool event의 목록과 함께 돌려주는 route(`server/routes/workflows.js:95–126`: 그 agent의 목록을 얻는 질의는 95의 앞에 있고 읽지 않았다), agent별 status와 `current_tool`과 시작·끝의 시각(5.3). **[기대는 줄: 참-17 · 차이 분석 6절의 화면 줄]**
- **[동-20]** **마지막 활동과 `updated_at`은 다른 값이다.** 마지막 활동은 그 agent의 event 가운데 가장 늦은 시각이고, event가 없으면 끝난 시각, 그것도 없으면 시작한 시각이다(`db.js:1734–1738`). 시간으로 거는 알림 규칙의 질의는 그 값이 아니라 행의 `updated_at`을 쓴다(`server/lib/alerts.js:189–199`). **[기대는 줄: 참-15]**
- **[동-21]** awaiting-subagent guard. E의 주석이 적은 문제: main이 사용자를 기다리는 동안 background subagent의 tool event가 기다림 표시를 지웠다(`hooks.js:190–209`). 규칙의 갈래(`subagentIsActorNow` `hooks.js:230–233`, `clearAwaitingInputRespectingActor` `hooks.js:210–224`): main이 없거나 waiting이 아니면 "subagent가 actor"가 아니다. main이 waiting이면 working subagent가 하나라도 있는가가 그 답이다. subagent가 actor이고 session의 기다림의 이유가 `notification`이면 지우지 않는다. 그 밖의 경우에는 지운다: 이유가 `stop`, `session_start`, `interrupted`인 기다림은 subagent의 tool event로도 지워진다. 부르는 자리는 `PreToolUse`와 `PostToolUse`의 갈래다(`hooks.js:676–681,762–767`). 회귀 test 넷의 단언은 이렇다: subagent의 `PreToolUse` 뒤에 `notification`의 기다림이 남는다(`server/__tests__/awaiting-subagent-guard.test.js:121–122`), `PostToolUse` 뒤에도 남는다(`server/__tests__/awaiting-subagent-guard.test.js:132–133`), `stop`의 기다림은 지워진다(`server/__tests__/awaiting-subagent-guard.test.js:145–150`), working subagent가 없으면 main의 tool event가 `notification`의 기다림을 지운다(`server/__tests__/awaiting-subagent-guard.test.js:166–167`). **그 test가 보내는 payload는 test가 지어 만든 것이다**(`server/__tests__/awaiting-subagent-guard.test.js:76–92,118,129,142,163`: session id, tool의 이름, message가 있고 actor의 id도 `notification_type`도 없다): E의 규칙을 보이는 것이고 CLI가 무엇을 보내는지를 보이는 것이 아니다. test를 실행하지 않았다. **[기대는 줄: 참-2 · 차이 분석 6절 "승인 대기 여부"]**
- **[동-22]** 귀속은 추론이다. E의 주석은 "hook event에 agent의 id가 없다"는 전제를 적는다(`hooks.js:695–701`, `db.js:2006–2008`). tool event를 붙이는 갈래(`hooks.js:733–740`, `hooks.js:774–779`): main이 waiting이고 working subagent가 있고 tool이 `Agent`가 아니면 그 event는 "가장 깊고 가장 늦게 시작한" working subagent에 붙는다(`db.js:2009–2026`). 그 밖의 갈래는 여기에 적지 않는다. `SubagentStop`의 귀속은 (나)의 표에 있다. working subagent가 둘 이상일 때 tool event를 붙이는 이 규칙은 payload의 값으로 가리지 않고 깊이와 시작한 순서로 하나를 고른다. `SubagentStop`의 규칙은 payload의 설명, 종류, prompt로 먼저 찾고, 그것으로 찾지 못하면 목록의 순서로 고른다((나)의 표). E 자신의 주석이 `SubagentStop`의 payload에 있다고 적은 `agent_id`는 P2-002가 그 field가 실제로 오는지를 확인할 때 볼 자리다. 공식 문서와의 대조는 (자). **[기대는 줄: 참-2 · 참-17 · ADR-039 "Reference E의 추가" 4의 표(귀속의 줄) · 5.9의 P2-002 줄]**
- **[동-23]** subagent의 tool 기록을 E는 CLI가 둔 subagent의 파일에서 얻는다: (b)(읽는 줄로 본 것은 그 directory의 파일 목록을 얻는 줄까지이고, 내용을 들여온다는 것은 E의 머리말의 말이다: 아래). E의 주석은 subagent의 tool 호출이 부모 session에 hook을 내지 않는다고 적는다(`hooks.js:1568–1571`: E의 주장이다). `/api/hooks/event`의 route는 응답을 보낸 뒤에(그 앞에서 돌아가는 갈래는 (가)에 적었다) hook이 `SubagentStop`이고 session id와 transcript의 경로가 있으면 `scanAndImportSubagents`를 부른다(`hooks.js:1572–1624`). 그 함수에서 읽은 것(`scripts/import-history.js:2889–2914`. 5차 수정에서 읽었다): transcript 파일이 있는 directory 아래의 session id 이름의 directory에서 `subagents`의 `.jsonl` 파일 목록을 얻는다. 그 directory가 없거나 파일이 없으면 돌아간다. 파일마다 parse하는 함수와 들여오는 함수를 차례로 부르고, 파일 하나에서 난 예외는 삼킨다. **CLI의 directory를 읽는 것은 이 줄들이 보인다. 파일의 내용을 읽는 함수와 행을 넣는 함수의 본문은 읽지 않았다**: 무엇이 어느 행으로 들어가는지는 E의 머리말의 말로만 안다(subagent의 JSONL을 event의 table로 들여와 subagent의 tool 호출이 그 agent의 것으로 보이게 한다고 적는다: `scripts/import-history.js:2880–2888`). 이 함수를 부르는 자리는 하나 더 있다(원격 transcript의 동기화: 5.5, (바)). **[기대는 줄: 피-4 · ADR-039 "Reference E의 추가" 4의 표(첫 줄)]**
- **[동-24]** task 진행. `extractSessionTaskProgress`(`server/lib/task-progress.js:1140–1175`)의 갈래: main의 transcript 경로가 있으면 그 경로를 `parseTranscript`에 넘긴다. 그 함수는 그 파일을 열어 줄마다 JSON으로 읽고 줄에서 관찰을 만든다(`server/lib/task-progress.js:536–540,570–600,634–640,691–718`. 5차 수정에서 읽었다: 파일의 정보를 얻지 못하거나(`statSync`의 실패) 압축된 파일의 길이를 얻지 못하면 빈 목록이고, cache가 맞으면 다시 읽지 않는다(`server/lib/task-progress.js:634–646,656–667`). 파일을 열거나 읽다가 난 실패를 다루는 갈래는 읽은 범위(724까지)의 뒤에 있어 적지 않는다. 그 함수의 724 뒤와, 줄 하나에서 관찰을 만드는 함수의 본문은 읽지 않았다). 그때 Codex의 session이 아니면 찾아낸 subagent의 transcript 파일마다 같은 함수에 넘긴다(그 파일들을 찾는 함수는 읽지 않았다). 저장된 event마다 관찰을 만들어 더한다(만들지 않는 event도 있다). 그것으로 snapshot을 만들고, 예외가 나면 빈 값을 돌려준다. transcript를 읽어 관찰을 만드는 이 일이 (b)다. **수를 세는 방식, 상한, 출처의 표시는 여기서 더 분석하지 않았다**: 판정의 줄이 그것에 기대지 않는다. task의 진행에서 시작하는 task가 `server/lib/task-progress.js`를 읽는다(59–934의 parse 함수들과 `buildSnapshot`). **[기대는 줄: 피-4 · ADR-039 "Reference E의 추가" 4의 표(첫 줄)]**
- **[동-25]** workflow. E의 머리말은 Workflow 도구와 `/loop`가 띄우는 inner agent가 hook을 내지 않는다고 적고(E의 주장이다), launch 때의 script, 끝날 때의 run journal, inner agent별 transcript가 disk에 있다고 적으며, 끝난 run의 기준은 run journal이고 도는 중인 run은 launch 때의 script에서 알아본다고 적는다(`server/lib/workflow-ingest.js:1–25`). 읽는 줄로 본 것은 셋이다: run journal 파일을 읽는 줄(`server/lib/workflow-ingest.js:228–234`), run의 directory에서 `journal.jsonl`을 읽는 줄(그 파일이 있을 때다. 읽다가 난 예외는 삼킨다)과 inner agent의 파일 이름을 모으는 줄(`server/lib/workflow-ingest.js:430–432,451`: directory를 읽지 못하면 그 run을 다루지 않고 돌아간다). (b)다(이 셋에 대해서다. 그 밖의 파일을 읽는 줄은 세지 않았다). **inner agent의 파일의 내용을 읽는 줄은 이 셋에 없다**: 모은 이름마다 그 파일의 경로를 parse하는 함수에 넘기는 줄이 있고(`server/lib/workflow-ingest.js:465–472`: 예외가 나면 그 파일의 결과를 비운다), 그 함수의 본문은 읽지 않았다(5.7). 도는 중인 run의 처리, label, token을 쓰는 bucket은 여기서 더 분석하지 않았다: 판정의 줄이 그것에 기대지 않는다. 그 기능에서 시작하는 task가 `server/lib/workflow-ingest.js`를 읽는다. **[기대는 줄: 피-4 · 참-18 · ADR-039 "Reference E의 추가" 4의 표(첫 줄)]**
- 여기서 더 분석하지 않은 것: agent별 model의 집계, background agent의 표시. 판정의 줄이 이것들에 기대지 않는다. 분석 화면에서 시작하는 task가 `server/routes/workflows.js`를 읽는다. "동시 실행"의 집계는 (바)에 한 번 적는다.

**[동-64]** **(라) watchdog과 장애의 감지.** E의 watchdog은 hook이 주지 않는다고 E가 본 것을 transcript와 process 목록으로 메우는 장치다. `watchdogTick`과 `livenessReap`의 범위(`hooks.js:1713–2139`)의 code는 저장된 상태를 고쳐 적고 내보낸다: CLI나 agent의 process를 멈추거나 띄우는 호출은 그 범위에서 보지 못했다(그 범위가 부르는 probe는 명령을 띄운다: process 목록을 읽는 `ps`와, 고른 process의 작업 directory를 묻는 `lsof`다. 주기의 reap이 부르는 것은 비동기 판이고(`hooks.js:2000–2005`, `server/lib/session-liveness.js:236,264`), 동기 판의 같은 줄은 `server/lib/session-liveness.js:71,102`다). **[기대는 줄: 참-14 · 5.9의 P3-005 줄 · 차이 분석 6절의 E 표와 Lifecycle 장애 줄]**

**어느 session이 watchdog의 대상인가는 여기서 더 분석하지 않았다.** 대상은 저장된 소유 표시(`source`)와 provider로 거르는 질의가 정하고, 그 표시는 session을 만든 길이 정한다: 다른 기계의 hook이 만든 session, 전용 경로로 밀어 넣은 session, SSH로 끌어온 session이 저마다 어떻게 걸리는가를 이 문서는 적지 않는다. 판정의 줄이 그것에 기대지 않는다. session의 소유와 watchdog에서 시작하는 task(P2-012)가 `ensureSession`(`hooks.js:274–301`), `watchdogTick`의 질의(`hooks.js:1724–1736`), `livenessCandidates`(`hooks.js:1954–1964`), `livenessReap`(`hooks.js:2011–2139`)을 읽는다.

| 감지 | 방법(본 갈래) | 근거 | 쪽 | 기대는 줄 |
|---|---|---|---|---|
| **[동-26]** API 오류(E의 주석: 그 뒤에 hook이 오지 않는다, `hooks.js:1654–1657`) | 주기마다 조용한 active·error session의 transcript 경로로 cache의 `extract`를 부른다(E의 머리 주석은 transcript를 다시 읽는다고 적고, 그 자리의 주석은 파일의 정보로 가려 cache를 쓴다고 적는다: `hooks.js:1656–1657,1755–1757`. 그 함수가 언제 파일을 다시 읽는지는 그 본문의 일이다). 경로를 찾지 못했거나 `extract`가 값을 주지 않은 session은 건너뛴다(`hooks.js:1753,1758`). 오류 기록은 transcript의 두 꼴의 줄에서 뽑는다(`server/lib/transcript-cache.js:540–565`) | `hooks.js:1653–1659`, `watchdogTick` `hooks.js:1713–1783`, 주기로 부르는 자리 `hooks.js:1705–1712,2700` | (b) | 피-3, 참-11 |
| **[동-27]** 오류가 지금도 오류인가 | `isErrorAtTail`(`hooks.js:1693–1702`)이 돌려주는 값은 세 갈래다. 시각이 있는 오류 기록이 없으면 거짓이다. **그런 오류가 있고 마지막 turn의 시각이 없으면 참이다.** 둘 다 있으면 가장 늦은 오류의 시각이 마지막 turn의 시각보다 늦거나 같은가다. **이것은 판정이고, 저장된 상태를 바꾸는 조건은 부르는 자리마다 따로다.** server와 scripts의 source를 그 이름으로 검색하면 부르는 자리는 다섯이고 모두 이 파일에 있다. hook이 실은 transcript를 읽는 갈래(`hooks.js:1184–1195`)와 watchdog(`hooks.js:1896–1906`)은 **그때 새로 적은 오류 기록이 있고** 판정이 참일 때만 session을 error로 둔다(앞의 것은 status가 active일 때, 뒤의 것은 error가 아닐 때). 저장된 status가 error인데 판정이 거짓이면 그 session을 되살리는 자리가 둘이다(hook의 길 `hooks.js:1208–1224`: payload에 transcript의 경로가 있고 cache가 값을 준 갈래 안이며(`hooks.js:1056–1058`), 원격 동기화의 event는 뺀다. watchdog `hooks.js:1784–1792`). `SessionEnd`는 status가 error이고 판정이 참이면 error로, 그 밖에는 completed로 끝낸다(`hooks.js:975`) | 왼쪽에 적은 자리들 | (b) | 참-11, 차이 분석 6절의 Lifecycle 장애 줄 |
| **[동-28]** 같은 오류의 되풀이 | **기록을 요약 문장(오류의 종류와 message)마다 하나만 남긴다. 세지 않는다.** hook의 길과 watchdog 모두, 그 session에 같은 요약 문장의 오류 event가 이미 있으면 새로 적지 않는다. 새로 적은 것이 없으면 위 줄의 조건대로 session을 error로 두지도 않는다 | `hooks.js:1146–1153`, `hooks.js:1855–1890` | (b) | 참-11, 참-15, 차이 분석 6절의 Lifecycle 장애 줄 |
| **[동-29]** 사용자의 취소 | transcript의 취소 표지의 시각과 마지막 turn의 시각을 견준다. 표지는 종류가 user인 줄 가운데 `interruptedMessageId`가 있거나 문장이 정규식에 맞는 것이다(`server/lib/transcript-cache.js:28,41–51,478–484`). 표지의 시각이 없으면 거짓, 표지의 시각이 있고 turn의 시각이 없으면 참, 둘 다 있으면 표지가 늦거나 같은가다(`server/lib/transcript-cache.js:35–39`). cache는 그 판정을 결과에 싣고(`server/lib/transcript-cache.js:203–208,684–689`), watchdog은 그것이 참이고 main이 working이고 기다림 표시가 없을 때 main을 waiting으로, 기다림의 이유를 `interrupted`로 둔다(`hooks.js:241–263`). 저장된 status가 error인데 위 줄의 판정이 거짓이어서 되살린 session(`hooks.js:1784–1792`)은 그 주기에 이 줄과 아래 줄의 갈래까지 오지 않는다 | `hooks.js:1794–1817` | (b) | 피-3 |
| **[동-30]** 표지 없이 조용한 경우 | 오류 기록이 없는 session에서 넷이 모두 맞을 때다: main이 working이다, `current_tool`이 비어 있다, 기다림 표시가 없다, transcript 파일의 수정 시각과 마지막 event의 시각 가운데 늦은 것에서 지난 시간이 한도를 넘었다. 그러면 위 줄과 같이 `interrupted`의 기다림으로 옮긴다. 하나라도 아니면 이 갈래는 아무것도 하지 않는다. 한도는 code의 기본값이 2분이고 환경 변수로 바꾼다(`hooks.js:1661–1672`) | `hooks.js:1819–1847` | (b) + 지난 시간 | 참-12, 차이 분석 6절의 Lifecycle 줄 |
| **[동-31]** `SessionEnd`의 유실 | liveness reap이다. 대상인 session마다 건너뛰는 갈래를 먼저 지난다. Codex의 rollout 파일 probe를 쓸 수 있고 session에 그 파일의 경로가 있으면: 그 파일이 살아 있는 process가 열어 둔 파일의 목록에 있으면 건너뛴다. 그렇지 않은 session은: process의 probe를 쓸 수 없거나, 작업 directory가 없거나, 그 경로가 POSIX의 절대 경로 꼴이 아니거나, 그 경로를 풀다가 예외가 나거나, 그 directory가 살아 있는 CLI process의 작업 directory 목록에 있으면 건너뛴다. 그다음에 조용한 시간이 한도(code의 기본값 60초, 환경 변수로 바꾼다: `hooks.js:1674–1684`)에 못 미치면 건너뛴다: 조용한 시간은 transcript 파일의 수정 시각으로 재고, 그 파일의 시각을 얻지 못할 때 `updated_at`으로 잰다(`hooks.js:2085–2096`). **dashboard가 뜬 직후의 두 번은 이 조용한 시간의 갈래를 건너뛴다**((나)). 어느 갈래에도 걸리지 않으면 기다림을 지우고 completed도 error도 아닌 agent와 그 session을 completed로 두며, **만들어 낸 `SessionEnd` event를 출처의 표시와 함께 넣는다**(`hooks.js:2098–2134`). 점검하는 사이에 바뀐 session을 건너뛰는 갈래가 더 있다(`hooks.js:2041`). 대상을 고르는 질의와, 같은 점검이 겹쳐 도는 것을 막는 갈래는 적지 않는다 | `livenessReap` `hooks.js:2011–2139`, `server/lib/session-liveness.js:64–118,256–315` | (b) | 참-13, 참-14 |
| **[동-32]** 알림 | 규칙의 종류는 넷이다(`server/lib/alerts.js:13`). E의 머리말은 규칙을 사용자가 정하는 것이라고 적는다(`server/lib/alerts.js:1–6`: 규칙을 만들고 고치는 route와 화면은 읽지 않았다). event가 조건에 맞는다: 횟수를 2 이상으로 두면 정한 시간 안에 **저장된 event**가 그 수 이상일 때만 알린다(`server/lib/alerts.js:147–169,205–233`). active인 session의 `updated_at`이 N분 넘게 그대로다. active인 session의 agent가 한 status로 `updated_at`이 N분 넘게 그대로다(뒤의 둘은 60초마다 본다: `server/lib/alerts.js:189–199,262–310`). session의 token 합이 정한 수 이상이다(네 종류의 hook이 올 때만 본다: `server/lib/alerts.js:185,234–256`). 규칙의 값을 검증하는 갈래와, 규칙을 읽지 못하거나 규칙 하나의 평가에서 예외가 날 때 건너뛰는 갈래는 적지 않는다. 알림마다 같은 규칙·session·agent에 대한 cooldown이 있고, 알림은 행으로 남기고 WebSocket으로 내보내며 webhook으로 보내는 함수를 부른다(`server/lib/alerts.js:111–141`. webhook의 module은 읽지 않았다). event 규칙의 평가는 hook의 응답을 보낸 뒤에 하고 그 예외는 삼킨다(`hooks.js:1532–1543`. 결과가 중복이나 억제로 표시되어 있으면 평가하지 않는다) | 왼쪽에 적은 자리들 | (a)도 (b)도 붙이지 않는다: 규칙이 읽는 것은 방금 처리한 event와 저장된 행이다. event 규칙은 그 event를 보고 횟수를 2 이상으로 두면 저장된 event를 세며, 시간의 두 규칙은 저장된 `updated_at`을 읽는다. token 규칙은 그 session의 `token_usage`의 지금 값 넷의 합을 읽는다(`server/lib/alerts.js:237–250`, `db.js:2500–2508`: baseline은 더하지 않는다). 그 table에 쓰는 길은 여럿이다((바)) | 참-15, ADR-039 "Reference E의 추가" 5 |

- **[동-33]** 생존과 진행의 구분: E에는 근거가 따로 있다. 생존은 process의 probe다. 진행의 근거로 code가 쓰는 것은 그 session의 `events`의 행 가운데 가장 늦은 시각(어느 길이 넣은 행인지를 가리지 않는다: `hooks.js:1727`), transcript 파일의 수정 시각(`hooks.js:1836–1841`), 그리고 reap에서 다른 시각을 얻지 못했을 때의 `sessions.updated_at`이다(`hooks.js:2094`). 그러나 저장된 자료구조(5.3)에는 둘을 따로 싣는 column이 보이지 않는다: watchdog은 생존과 진행을 따로 적지 않고 같은 status와 기다림 표시를 고친다. **[기대는 줄: 참-13 · 차이 분석 6절의 Lifecycle 장애 줄]**
- **[동-34]** 모르면 아무것도 하지 않는다. probe의 답은 "쓸 수 없음"과 "쓸 수 있음"(목록이 비어 있을 수 있다)으로 갈리고, "빈 목록"과 "알 수 없음"은 다른 값이다(`server/lib/session-liveness.js:1–12,60–67`). "쓸 수 없음"을 돌려주는 갈래(동기 판, `server/lib/session-liveness.js:64–118`): 환경 변수로 끈 경우, Windows, container, process 목록(`ps`)의 실패. Linux가 아닌 OS에서 작업 directory를 묻는 조회(`lsof`)가 실패로 끝났을 때는 **출력이 조금이라도 있으면 그 출력을 쓰고 "쓸 수 있음"을 돌려주며**, 출력이 없을 때만 "쓸 수 없음"이다(`server/lib/session-liveness.js:107–117`). 비동기 판은 같은 조회에 더 엄격하다: 조회가 결과를 주지 못하거나, 답에 없는 process 가운데 아직 있는 것이 있거나, 조회가 실패로 표시되었는데 답에 없는 process가 하나도 없으면 "쓸 수 없음"이다(`server/lib/session-liveness.js:293–314`). 부르는 쪽은 쓸 수 있는 probe가 하나도 없으면 아무것도 바꾸지 않고 돌아간다(`hooks.js:2004,2038`). Codex의 rollout 파일 probe의 갈래는 적지 않는다. **probe는 둘이고 읽지 못한 process를 다루는 것이 다르다**: 주기적인 점검과 뜰 때의 점검이 쓰는 비동기 판은 살아 있는데 읽지 못한 process가 있으면 "쓸 수 없음"을 돌려주고(`server/lib/session-liveness.js:285–288,311–313`), 동기 판은 Linux에서 읽지 못한 process를 건너뛰고 "쓸 수 있음"을 돌려준다(`server/lib/session-liveness.js:88–94`). 동기 판은 reap이 probe의 결과를 받지 않고 불렸을 때 쓰인다(`hooks.js:2032`): 그렇게 부르는 자리는 읽은 범위에서 보지 못했다. **[기대는 줄: 참-13 · 5.9의 P2-008 줄 · 차이 분석 6절의 Lifecycle 장애 줄]**
- **[동-35]** reap이 completed로 둔 session에 그 뒤에 `SessionEnd`도 원격 동기화도 아닌 hook이 `/api/hooks/event`로 와서 `processEvent`를 지나면 동-15의 조건으로 되살리는 문장이 불린다(`hooks.js:641–642`. `processEvent`가 그 조건에 이르기 전에 돌아가는 Cursor hook의 갈래 둘은 빼고 하는 말이다: `hooks.js:567–577,593–603`). **Codex의 hook은 이 말에 들지 않는다**: reap은 Codex의 session에 대해서도 돌고(`hooks.js:1931`), Codex의 hook은 다른 route로 가서 `processEvent`를 지나지 않는다(`hooks.js:1472–1491`: 동-63). code의 조건에서 따라 나오는 것이고 실행해 본 것이 아니다. **[기대는 줄: 참-14]**
- **[동-36]** **서로 다른 셋을 섞지 않는다.** (1) 같은 오류의 기록을 하나로 줄이는 것(위 표). (2) 되풀이된 횟수를 장애의 근거로 세는 것: **읽은 범위(watchdog `hooks.js:1713–2139`, `server/lib/alerts.js` 전체)에서 보지 못했다.** "정한 시간 안에 N번"의 알림 규칙은 저장된 event를 세는데, 같은 오류의 기록은 하나로 줄어 있다. (3) 수집기 자신의 시도 한도: Codex의 rollout 파일 하나를 들여오다 실패하면 그 파일의 크기와 수정 시각이 같은 동안 실패를 세고, 한도에 이르면 파일이 바뀔 때까지 다시 해 보지 않는다(센 수는 memory의 Map에 두고, E의 머리말은 process가 다시 뜨면 그것이 지워진다고 적는다: `server/index.js:946–950,958`. 세는 helper `server/index.js:956–977`, 한도에 이른 파일을 건너뛰는 줄 `server/index.js:1137–1140`, 실패와 성공에서 그 helper를 부르는 자리 `server/index.js:1080–1082,1155–1177`. 파일이 바뀌면 다시 하나부터 세고, 성공하면 센 것을 지운다. `isCodexForeignSessionError`가 참인 예외는 성공으로 친다(그 함수는 읽지 않았다). 같은 파일의 tool 수집의 갈래는 `server/index.js:1180`부터이고 읽지 않았다). 이것은 provider의 오류를 세는 것이 아니다. **[기대는 줄: 참-11 · 참-15 · 차이 분석 6절의 Lifecycle 장애 줄]**
- 읽은 범위(watchdog `hooks.js:1713–2139`, `server/lib/alerts.js` 전체)에서 보지 못한 것: 특정 tool의 오랜 실행을 따로 감지하는 자리(도는 tool이 있으면 조용함의 판정에서 뺀다: 위 표), 실행을 다시 시작하거나 다른 곳에 다시 맡기는 code. subagent별 정체에 가까운 것은 "한 status로 N분"의 알림 규칙이다(위 표의 알림 줄). **[기대는 줄: 참-12 · 5.9의 P3-005 줄 · 차이 분석 6절의 Lifecycle 장애 줄]**

**(마) 사용량 한도와 자동 재개.**

- **[동-37]** `quota_auto_resume_*`는 E의 code가 `Notification`의 `notification_type`에서 읽는 값의 이름이다. E의 주석은 그 값들의 출처로 Claude Code의 hook 문서를 든다(`hooks.js:111–116,122–123`). **provider가 실제로 그 값을 내는지와 그 뜻은 이 문서가 확인한 것이 아니다**(이 저장소의 CLI capability matrix에도 그 값의 목록이 없다): P2-002가 확인할 것이다. 이 문서가 적는 것은 셋이고 서로 섞지 않는다. (1) **code가 하는 것.** `quota_auto_resume_stale`은 "막는 종류"의 집합에, `quota_auto_resume_fired`와 `quota_auto_resume_disabled`는 "막지 않는 종류"의 집합에 들어 있다(`hooks.js:117–134`). 읽은 범위의 `hooks.js`에서 code가 그 값으로 하는 일은 이 분류다(동-14. 다른 파일에서 그 이름을 검색하지는 않았다). (2) **E의 주석이 적은 뜻.** stale은 자동 재개가 사용량 한도가 **아직 걸려 있는 것**을 보고 이어 가는 대신 Enter를 기다리는 것이고, 사용자가 해야 한다(`hooks.js:122–123`). (3) **[요약]이 적은 뜻**((자)의 표). stale은 잠든 사이에 한도가 **풀린 뒤** Enter를 기다리는 것이다. **(2)와 (3)은 기다리는 동안 한도가 걸려 있는가에서 서로 다르다. 이 문서는 어느 쪽이 맞는지 정하지 않는다**: 둘 다 확인되지 않은 말이고, 이 값이 사용량 제한의 상태인지 사용자의 입력을 기다리는 상태인지는 그 확인에 달려 있다. (a). **[기대는 줄: 참-3 · 차이 분석 6절의 Lifecycle 장애 줄 · (자)의 표]**
- **[동-38]** transcript의 오류 기록을 다루는 갈래(`hooks.js:1141–1196`)는 오류의 종류로 갈리지 않는다: transcript에 그 두 꼴 가운데 하나로 적힌 오류라면 사용량 한도의 것도 다른 API 오류와 같은 종류의 event로 적히고 같은 조건으로 error가 된다((라)). 사용량 한도의 오류가 transcript에 그 꼴로 적히는지는 확인하지 않았다. **[기대는 줄: 차이 분석 6절의 Lifecycle 장애 줄]**
- 여기서 더 분석하지 않은 것: 사용량 한도에 걸려 기다리는 상태, 초기화 시각, 재개의 성공과 실패를 E가 따로 나타내는가. 판정의 줄이 이것에 기대지 않는다. 사용량 제한의 감지에서 시작하는 task(P2-012, P3-005)가 `server/routes/hooks.js`와 `server/lib/transcript-cache.js`를 읽는다.

**(바) 사용량·비용, 실시간 전달, 분석 집계.**

- **[동-39]** **사용량의 값이 들어오는 길은 하나가 아니고, 값이 오는 곳은 길마다 따로 적는다.** (1)과 (3)의 값이 놓이는 table은 `token_usage`다((4)는 그 table의 문장을 고르는 함수에 넘기는 데까지 읽었고, (2)가 어디에 쓰는지는 읽지 않았다: 아래). (1) Claude Code의 hook이 올 때 `processEvent`가 쓰는 값은 transcript 파일에서 읽은 것이다(subagent 파일의 읽기가 값을 내지 못하면 cache에 남아 있던 그 파일의 앞선 결과를 쓴다: `hooks.js:73–83`): (b). 이 항의 나머지가 그 길이다. (2) Cursor의 turn으로 판정된 hook에서는 `processEvent`가 payload를 `applyCursorTurnUsage`에 넘긴다(`hooks.js:578–589`). 그 함수는 `server/lib/cursor-turn-usage.js`에 있고 읽지 않았다: 그 길이 무엇을 어디에 쓰는지와 그 값이 payload의 어느 field에서 오는지는 이 문서가 말하지 않는다. (3) 원격에서 밀어 넣는 묶음은 요청의 항목에서 만든 값을 쓴다(`hooks.js:2609–2625`. 동-61. model은 요청의 값이고 speed·geo·tier는 정리한 값이다: `hooks.js:2445–2459`. 수를 만드는 검증의 code는 읽지 않은 범위에 있다): 보내는 쪽이 그 값을 어디서 얻는지는 읽은 범위로 말할 수 없다. (4) subagent 파일의 scan과 workflow 수집은 bucket을 같은 이름의 함수(`writeSessionTokens`)에 넘기고(`scripts/import-history.js:2960`, `server/lib/workflow-ingest.js:727`. 그 함수의 본문은 읽지 않았다: 이름의 검색에 걸린 줄로 보면 그 함수가 이 table에 쓰는 문장을 고른다, `scripts/import-history.js:819`), import의 writer는 E의 주석이 든다(아래). **(b)는 (1)에만 붙인다.** 이 table의 합을 읽는 쪽(알림의 token 규칙: (라)의 표. 분석 집계의 둘: 아래)의 값은 어느 길이 쓴 것인지를 가리지 않은 합이다. (1)의 길: E의 주석은 hook이 표준 입력에 usage와 model을 주지 않아 transcript가 유일하게 믿을 출처라고 적는다(`hooks.js:1046–1049`: E의 주장이다). hook의 처리는 payload에 transcript의 경로가 있으면 그 파일을 읽고(`hooks.js:1056–1057`), 거기서 모은 것에 그 session의 subagent transcript에서 모은 것을 합친 bucket마다 `replaceTokenUsage`로 쓴다(`hooks.js:67–89,1355–1382`. 어느 subagent 파일을 찾는지는 읽지 않은 함수가 정한다). **[기대는 줄: 피-2 · 참-8 · 참-18]**
- **[동-40]** 중복 집계를 막는 규칙의 key는 `message.id`다. E의 주석에 따르면 CLI는 응답 하나(message id 하나)를 content block마다 한 줄씩 적고 줄마다 그 message의 `usage`를 실으며, 마지막 줄이 맞다(`server/lib/transcript-cache.js:394–404`: E의 주장이다). 구현의 갈래(`server/lib/transcript-cache.js:567–610`): 오류 기록으로 읽힌 줄(`server/lib/transcript-cache.js:540–565`)과, model이 없거나 `<synthetic>`이거나 `usage`가 없는 줄은 세지 않는다. id가 있고 그 id의 "세어 둔 몫"을 기억하고 있으면 그 몫을 빼고 새 몫을 더한다. id가 있으나 기억에 없으면 더하기만 한다. id가 없으면 더하고 기억하지 않는다. 기억하는 id의 수에는 한도가 있고(기본 1000: `server/lib/token-usage.js:132`, `server/lib/transcript-cache.js:60–63`), 넘으면 가장 오래된 id의 기억을 버린다(`server/lib/token-usage.js:160–173`). **그래서 버린 뒤에 같은 id의 줄이 또 오면 앞선 몫 위에 그대로 더해진다.** 이 창에 대해 이 문서가 근거로 적는 것은 셋이다. (1) E의 주석이 적은 측정: transcript 295개에서 중복 줄 13,115개가 서로 다른 message id 하나만큼 떨어져 있었다(`server/lib/token-usage.js:121–131`. E의 기록이고 다시 재지 않았다). (2) test의 두 case의 단언: 창 밖으로 떨어뜨린 중복 하나가 그 한 줄의 output token만큼 더 세어지고(`server/__tests__/usage-dedup.test.js:317–321`) bucket의 네 값(input, output, cacheRead, cacheWrite) 가운데 음수인 것이 없다(`server/__tests__/usage-dedup.test.js:322`. 그 단언이 쓰는 helper는 `server/__tests__/usage-dedup.test.js:191–207`). 창 안의 case에서는 중복이 더해지지 않는다(`server/__tests__/usage-dedup.test.js:347–348`). test를 실행하지 않았다. (3) 한계: 창 밖에서 다시 오는 message가 여럿이면 더 세어진 몫이 message마다 쌓인다. **쌓이는 오차의 상한은 이 근거로 말할 수 없다.** **[기대는 줄: 참-8 · 차이 분석 6절의 관측 줄]**
- **[동-41]** **줄어드는 총량의 처리: high-water mark.** `replaceTokenUsage`는 bucket의 지금 값을 새로 읽은 값으로 바꾸고, baseline을 "앞선 값 + 앞선 baseline − 새 값"(음수면 0)으로 둔다(`db.js:2141–2165`). 처음 쓰는 bucket은 baseline이 0이다. 그래서 "지금 값 + baseline"은 그때까지의 최댓값 아래로 내려가지 않는다(`db.js:2118–2124`의 주석). **약 11배로 부푼 사고는 이 식의 것이 아니라 이 식이 대신한 예전 식의 것이다**: E의 주석에 따르면 예전 식은 값이 줄 때마다 앞선 값을 baseline에 더했고, 범위가 다른 두 writer가 같은 bucket에 번갈아 쓰면 작은 값이 큰 값 뒤에 올 때마다 baseline이 쌓였다(`db.js:2126–2137`). **지금도 한 bucket에 쓰는 writer는 하나가 아니다.** 읽은 범위에서 이 식으로 쓰는 자리를 둘 보았다: `processEvent`의 자리(`hooks.js:1355–1382`. hook이 올 때와 원격 transcript의 동기화 때 지난다)와 원격에서 묶음으로 밀어 넣는 자리(`hooks.js:2551–2676`). E의 주석은 그 밖에 import의 writer를 든다(`db.js:2126–2137`): 그 code는 읽지 않았다. **subagent 파일의 scan(`scanAndImportSubagents`)도 bucket을 쓰는 함수에 넘기는 길이다**(그 함수의 본문은 읽지 않았다: 아래). E의 주석은 그 scan이 실시간 writer가 맡은 model의 bucket을 건너뛰어야 한다고 적는다(`hooks.js:1573–1580`). **scan을 부르면서 그 model의 목록을 넘기는 자리는 둘이다**(server와 scripts의 source 가운데 test가 아닌 것을 그 이름으로 검색하면 부르는 줄은 이 둘이다. test 파일에도 부르는 줄이 있다): `SubagentStop` 뒤의 route(`hooks.js:1581–1599`)와 원격 transcript의 동기화(`hooks.js:2734–2748`). 두 자리 모두 transcript를 읽어 모은 bucket의 model과 가장 최근의 model로 목록을 만든다. 만들다가 예외가 나면 그때까지의 목록이 그대로 넘어간다: catch는 목록을 비우지도 채우지도 않으므로, 목록을 채우는 줄보다 앞에서 난 예외면 처음의 빈 목록이다(`hooks.js:1581–1596,2736–2747`). 첫 자리는 hook이 `SubagentStop`이고 payload에 session id와 transcript의 경로가 있을 때만 지나고(`hooks.js:1572`), 둘째 자리는 동-61의 (ㄷ)의 조건에서만 지난다. scan의 본문에서 읽은 것(`scripts/import-history.js:2940–2963`. 5차 수정에서 읽었다): parse된 subagent 파일이 하나라도 있을 때, subagent 파일에서 모은 bucket 가운데, model이 없는 것과 model이 넘겨받은 목록이나 그 session의 저장된 model(그 행과 값이 있을 때만 목록에 든다)에 든 것을 빼고, 나머지만 쓰는 함수에 넘긴다. 이 대목에서 난 예외는 삼킨다. **거르는 단위는 model이다.** bucket의 key(model·speed·geo·tier)보다 거칠다: E의 주석은 model이 같고 tier가 다른 subagent의 bucket도 함께 빠져서 실시간 값이 그만큼 적게 세어지고 뒤의 다른 길이 그것을 고친다고 적는다(`scripts/import-history.js:2951–2957`: E의 말이다. 그 길은 읽지 않았다). **이 줄들이 보이는 것은 거기까지다.** 넘겨받은 목록이 비었을 때 model의 이름으로 걸러지는 것은 그 session의 저장된 model이 있으면 그것 하나이고, 그 행이나 그 값이 없으면 하나도 없다(그때는 model이 없는 bucket만 빠진다: `scripts/import-history.js:2943–2947,2958`). bucket을 모으는 함수와 나머지를 쓰는 함수의 본문은 읽지 않았다(뒤의 것은 이름의 검색에 걸린 줄로 보면 option이 없을 때 같은 식의 문장을 고른다: `scripts/import-history.js:819`). **그래서 이 문서는 scan이 실시간 writer와 같은 bucket에 쓰는 일이 없다고 적지 않는다.** E가 이 구조에 한 일로 code에서 읽은 것은 둘이다: 식을 바꾼 것, 그리고 scan이 쓸 bucket을 model로 거르는 것(목록을 넘기는 자리가 둘이고 거르는 것은 scan의 본문이다). E의 주석은 하나를 더 적는다: workflow의 token을 따로 둔 tier의 이름으로 넘겨 main transcript의 writer의 bucket과 떼어 놓는다는 것이다(`server/lib/workflow-ingest.js:722–727`: E의 말이다. 넘겨받는 함수의 본문은 읽지 않았다). high-water mark는 예전에 잘못 크게 센 값도 그대로 붙잡는다고 E의 주석이 적고, baseline을 0으로 쓰는 writer가 따로 있다(`db.js:2167–2174`. E의 주석은 수리용이라고 적는다. 부르는 자리는 읽지 않았다). **[기대는 줄: 참-9 · 차이 분석 6절의 관측 줄]**
- **[동-42]** 비용은 계산한 값이다. bucket의 key는 model·speed·geo·tier다(`server/lib/token-usage.js:40–42`). 계산한 합과 내역을 돌려주는 자리를 보았다(`server/routes/pricing.js:178–206`: 그 줄만 보았다. 돌려주는 값에 code 실행 시간의 추정이라는 이름의 field가 하나 있고, 합이 계산한 값이라는 표시는 그 줄에 없다. 가격을 곱하는 code는 조사가 읽었다. 그 값을 저장하는 자리와 화면에 보이는 자리는 읽지 않았다). `token_usage`의 정의(`db.js:209–242`)에 실제인지 추정인지의 표시를 싣는 column이 없다. **[기대는 줄: 참-10 · 차이 분석 6절의 관측 줄과 E 표]**
- **[동-43]** 실시간 전달. `broadcast`(`server/websocket.js:62–74`)는 열려 있는 연결마다 같은 frame(종류, 자료, 보낸 시각)을 보낸다(server가 아직 없으면 보내지 않고, 보내다 난 오류는 삼킨다). **그 파일(109줄을 끝까지 읽었다)에 순번, 재전송, 구독의 범위, client별 backpressure의 code가 없다.** Kanban 화면의 읽은 범위에서 frame을 받는 자리는 하나이고(`client/src/pages/KanbanBoard.tsx:404–429`), 그 자리는 frame을 자료가 아니라 "다시 읽어라"는 신호로 쓴다. 그 자리의 갈래: `isRemoteDataRefreshMessage`가 참인 frame이면(이름으로는 원격 자료의 갱신을 알리는 frame이다. 그 함수는 읽지 않았다) 300 ms 뒤에 지금의 board를 다시 읽는다. Agents board에서는 agent와 session의 생성·변경 frame 넷, Sessions board에서는 session의 생성·변경 frame 둘이 오면 300 ms 뒤에 다시 읽는다(그 사이에 또 오면 timer를 다시 건다). 그 밖의 frame에는 아무것도 하지 않는다. 그 화면의 읽은 범위(330–490)에서 다시 읽는 계기는 이것과, 화면을 여는 것과, board를 바꾸는 것과, 자료의 범위가 바뀌는 것과, 사용자의 새로 고침이다(`client/src/pages/KanbanBoard.tsx:354,380,386–402`). **다시 붙는 것에 맞춰 다시 읽는 code를 그 범위에서 보지 못했다**: 거기서 연결 상태를 쓰는 자리는 "live"와 "offline"의 표시다(`client/src/pages/KanbanBoard.tsx:471–490`). 띄워 보지 않았다. 다른 화면이 frame을 받아 다시 읽는 자리는 읽지 않았다(독립 리뷰 6차 뒤에 한정했다: 5.2가 `Sessions.tsx`와 `SessionDetail.tsx`에서 읽었다고 적은 줄은 filter와 화면 폭의 표시를 본 것이고 frame을 받는 자리가 아니다). **[기대는 줄: 참-16 · 차이 분석 6절의 화면 줄]**
- **[동-44]** 분석 집계(`server/routes/workflows.js`). 읽은 집계 함수의 이름은 5.3에 있다. 판정이 기대는 것은 둘이다. "tool의 흐름"(`getToolFlowData`, `server/routes/workflows.js:369–399`)이 돌려주는 것은 한 session에서 tool 이름이 있는 event와 그다음의 그런 event의 쌍을 센 횟수와, tool별 횟수다: 실행 시간의 값이 거기에 없다. "동시 실행"(`getConcurrencyData`, `server/routes/workflows.js:675–725`)이 돌려주는 것은 끝난 session의 agent 시작과 끝을 session 길이의 비율로 바꿔 종류별로 낸 평균과 그 수다(길이가 0 이하인 session은 빼고, 끝난 시각이 없는 agent는 session의 끝까지로 친다): 어느 순간 몇이 돌았는지가 거기에 없다. 집계가 token을 읽는 자리로 읽은 것은 둘이고, 둘 다 `token_usage`의 column을 더한다: "model의 위임"의 집계는 model별로 지금 값과 baseline을 더한 합을 내고(`server/routes/workflows.js:567–579`), "compaction의 영향"의 집계는 baseline의 합을 낸다(`server/routes/workflows.js:779–786`). 그 table에 쓰는 길은 이 항의 첫머리에 적었다: **이 두 집계의 값에 (a)나 (b)를 붙이지 않는다.** 나머지 집계가 무엇을 세는지는 여기서 더 분석하지 않았다: 분석 화면에서 시작하는 task가 그 파일을 읽는다(그 화면은 요구사항 밖이다: 참-18). **[기대는 줄: 참-18 · 차이 분석 6절의 화면 줄]**
- 읽은 범위에서 보지 못한 것: event 순서의 보장과 유실의 탐지(전달하는 두 파일과 `events`의 정의에서: (가), 5.3), 실제 비용과 추정 비용의 구분(위), OpenTelemetry(server와 scripts의 source를 그 이름으로 검색하면 걸리는 것이 없다: 조사 agent의 검색이고 작성 agent가 다시 해서 같은 결과를 얻었다. `monitoring/` directory는 열지 않았다). **[기대는 줄: 차이 분석 6절의 E 표]**

**[동-45]** **(사) CLI를 띄우는 기능**(지시 35 §2의 목록 밖이다. 5.2에 적힌 줄만 보았다). E는 관측만 하지 않는다. CLI를 직접 띄우는 기능이 있다(머리말 `server/routes/run.js:1–18`, `server/lib/run-spawner.js:1–31`. route는 아래에서 정한 권한 mode를 provider에 따라 고른 실행 함수에 넘기고 `server/routes/run.js:416–425`, `run-spawner.js`는 아래의 함수가 만든 인자로 `claude`를 띄운다 `server/lib/run-spawner.js:310–318`. provider에 따라 고르는 함수는 읽지 않았다). 인자를 만드는 함수(`server/lib/run-spawner.js:112–140`)의 갈래: 출력의 꼴은 조건 없이 stream-json이다. mode가 headless면 `-p`와 prompt를 붙이고, 그 밖에는 stream-json 입력을 붙인다. 권한 mode는 받은 값을 붙이고 없으면 `acceptEdits`다. model과 `--resume`은 값이 있을 때 붙이고, effort는 값이 정해 둔 다섯 수준 가운데 하나일 때 붙인다. route는 Claude의 실행에서 권한 mode를, 요청이 준 값이 허용 목록에 있으면 그 값으로, 없으면 `acceptEdits`로 정한다(`server/routes/run.js:381–388`. Codex의 실행에는 다른 목록과 다른 기본값을 쓴다: 적지 않는다). **허용 목록의 네 값 가운데 하나가 `bypassPermissions`다**(`server/routes/run.js:104`. 이름대로라면 권한 확인을 건너뛰는 값이다: CLI에서의 뜻은 확인하지 않았다). 끝내기, 동시 실행의 한도, Codex를 모는 방식은 여기서 더 분석하지 않았다: 판정의 줄이 그것에 기대지 않는다. A–C가 더 깊이 보인 것과 같은 방식이다. **[기대는 줄: 피-7 · ADR-039 "Reference E의 추가" 4의 표(끝 줄) · 차이 분석 6절의 E 표]**

**(아) 화면.**

- **[동-46]** 화면(`client/src/pages/`): Dashboard, Sessions, SessionDetail, KanbanBoard, ActivityFeed, Analytics, Workflows, Run, CcConfig, Settings, NotFound. Workflows의 component는 열셋이다(`client/src/components/workflows/`): `OrchestrationDAG`, `ToolExecutionFlow`, `AgentCollaborationNetwork`, `SubagentEffectiveness`, `WorkflowPatterns`, `ModelDelegationFlow`, `ErrorPropagationMap`, `ConcurrencyTimeline`, `SessionComplexityScatter`, `CompactionImpact`, `SessionDrillIn`, `WorkflowRunsPanel`, `WorkflowStats`. **이름과 import만 확인했다**(조사). **[기대는 줄: 참-18 · 차이 분석 6절의 화면 줄]**
- **[동-47]** Kanban: board가 둘이다. **Agents board의 waiting 열은 저장된 status가 `waiting`인 agent와, 기다림 표시가 있고 status가 completed도 error도 아닌 agent를 함께 담는다**(`client/src/pages/KanbanBoard.tsx:274–281,438–452`, `client/src/lib/types.ts:1368–1372`: agent의 status에는 `waiting`이 저장된 값으로 있다). **Sessions board의 waiting 열만 저장된 status가 아니다**: active session 가운데 기다림 표시가 있는 것을 client가 가려 만든다(`client/src/pages/KanbanBoard.tsx:282–292,366–368,454–463`, `client/src/lib/types.ts:1358–1360`: session의 status에는 `waiting`이 없다). **[기대는 줄: 참-17 · 차이 분석 6절의 화면 줄]**
- 여기서 더 분석하지 않은 것: Sessions 화면의 filter(작업 directory, provider, source)와 화면 폭에 따른 표시. 판정의 줄이 이것들에 기대지 않는다. 화면에서 시작하는 task(P2-014)가 `client/src/pages/Sessions.tsx`와 `server/lib/source-filter.js`를 읽는다.

**(자) 공식 hook 문서와의 대조 — [요약]이고 확인된 것이 아니다.** 조사 agent는 Claude Code의 공식 hook 문서(https://code.claude.com/docs/en/hooks)를 2026-12-24에 받았다. page는 308,565자이고 앞의 300,000자를 세 번에 나눠 **요약하는 도구를 거쳐** 읽었다(끝의 8,565자는 읽지 않았다). 아래 오른쪽 열은 그 요약에 나온 것이고 원문의 문장을 대조한 것이 아니다. **이 표의 오른쪽 열은 어느 줄도 AEOS의 설계나 채택의 근거가 아니다: P2-002가 원문과 실제 CLI로 확인할 것이다.** field의 이름과 version의 조건이 특히 그렇다. 가운데 열은 E의 code가 하는 것이다(위 (가)–(바)). 작성 agent는 그 문서를 다시 받지 않았다.

| 항목 | E가 하는 것 | 공식 문서 [요약] |
|---|---|---|
| hook event | 여덟을 등록한다 | 표에 서른다섯이 있다. 지시 35가 든 열둘이 모두 있다: `PostToolUseFailure`, `SubagentStart`, `StopFailure`, `PermissionRequest` 포함 |
| tool event의 actor | "agent의 id가 없다"고 보고 추론한다 | subagent가 tool을 부르면 같은 hook이 돌고 입력에 `agent_id`, `agent_type`이 실린다 |
| subagent의 시작과 끝 | `PreToolUse`(Agent)로 만들고 `SubagentStop`은 이름, 종류, prompt, 순서로 짐작한다. E의 주석은 그 payload에 `agent_id`가 있다고 적으나 code는 읽지 않는다 | `SubagentStart`(`agent_id`, `agent_type`), `SubagentStop`(`agent_id`, `agent_type`, `agent_transcript_path`, `last_assistant_message`, `background_tasks`) |
| 사용자의 취소 | transcript의 표지를 읽는다((b): 동-29). 표지 없이 조용한 경우의 갈래는 동-30이다 | `Interrupt` event(v2.1.335부터. `source`, `reason`) |
| API 오류로 끝난 turn | transcript의 오류 기록을 읽는다((b): 동-26) | `StopFailure`(`Stop` 대신 온다. `error`의 종류에 `rate_limit`, `authentication_failed`, `billing_error`, `server_error` 등) |
| 허락 요청 | `Notification`의 `permission_prompt` | `PermissionRequest`(`tool_name`, `tool_input`). `Notification`의 `permission_prompt`는 약 6초 기다린 뒤에야 온다 |
| compaction | `Notification` 문장의 정규식. transcript에서 읽는 부분은 여기서 더 분석하지 않았다 | `PreCompact`, `PostCompact`(`trigger`) |
| `quota_auto_resume_*` | stale은 막는 종류, fired와 disabled는 막지 않는 종류로 분류한다. E의 주석이 적은 stale의 뜻: 한도가 아직 걸려 있어 Enter를 기다린다((마)) | `Notification`의 종류로 있다(v2.1.234부터). fired는 한도가 풀려 작업을 이어 감, stale은 30분 넘게 잠든 사이에 풀려 Enter를 기다림, disabled는 이어 가지 않고 기다림을 끝냄. 한도를 기다리는 동안 `idle_prompt`는 오지 않는다. **stale의 뜻이 E의 주석과 이 요약에서 다르다(한도가 걸려 있는가): 어느 쪽도 확인하지 않았다** |
| model | E의 주석은 hook이 model을 주지 않는다고 적는다((바)). session의 행을 만들 때 payload에 `model`이 있으면 그 값을 적는다(`hooks.js:280–288`) | 공통 입력 field `model`(v2.1.345부터. subagent 안에서는 그 subagent의 model) |
| token과 비용 | Claude Code의 hook의 처리는 transcript를 읽어 얻는다((b): 동-39의 (1)) | 일반 field로는 없다. `SessionStart`(resume·fork)의 `context_tokens`와, `Agent` 호출의 `PostToolUse` 응답 안의 `usage`("마지막 요청만")뿐이다 |
| `Stop`의 `stop_reason` | `error`면 session의 status를 error로 두는 문장을 부르고, main agent는 그 행이 있고 completed도 error도 아닐 때 error로 둔다(동-10. `hooks.js:809–819`. 같은 처리의 뒤쪽 갈래가 transcript를 보고 되살릴 수 있다: (라)) | 요약에 나온 `Stop`의 입력에 그 field가 없다: **미확인** |
| handler의 종류 | `command` | `command`, `http`, `mcp_tool`, `prompt`, `agent`. `async: true`인 command hook은 CLI를 막지 않는다 |

조사의 요약(같은 조건이다): 취소, API 오류, subagent의 귀속, model, compaction은 그 문서에 hook의 자리가 있고, token 사용량은 hook에 없다. **그 다섯을 E가 어디서 얻는지를 하나로 묶어 적지 않는다**(독립 리뷰 6차 뒤에 고쳤다: 5차 뒤의 글 "E가 hook의 payload에서 얻지 않는 것 가운데"도, 그 앞의 글 "E가 (b)로 메운 것 가운데"도 묶은 말이 맞지 않았다. 그 다섯이 모두 (b)인 것도 아니고 모두 payload의 밖에서 오는 것도 아니다): 위 표의 줄과 그 줄이 가리키는 항이 저마다 적는다. 취소와 API 오류는 transcript를 읽어서이고((b)), 귀속은 추론인데 `SubagentStop`을 맞추는 규칙은 payload의 값을 먼저 쓰며(동-22), model은 session의 행을 만들 때 payload에 있으면 그 값을 적고(위 표의 그 줄), compaction은 `Notification`이 실어 온 문장의 정규식이며(동-14) transcript에서 읽는 부분은 분석하지 않았다. token 사용량의 다른 출처로 조사가 든 것은 Agent Dashboard가 보인 CLI의 telemetry 내보내기다(4절 참-1: 그 수단도 확인 전이고 receiver는 별도 승인 뒤다). **[기대는 줄: 5.9의 P2-002 줄 · 참-2 · 참-3 · 참-4 · 피-3]**

**[동-63]** **Codex.** Codex와 Google 계열 CLI의 공식 hook·event 지원은 조사하지 않았다. 아래는 E의 code가 하는 것이다. E의 Codex용 설치 도구에는 hook 종류의 이름 여섯을 든 상수가 있다(`SessionStart`, `UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `Stop`, `SessionEnd`: `scripts/install-codex-hooks.js:13–20`). 읽은 줄에서 그 상수는 설치된 상태를 확인하는 데 쓰인다(`scripts/install-codex-hooks.js:48–53`): 그 목록을 Codex의 hooks 파일에 적는 code는 읽지 않은 본문에 있다. hook의 route(`hooks.js:1472–1500`)는 payload에서 rollout의 경로도 session id도 얻지 못하면(session id를 읽는 자리는 `server/lib/codex-ingest.js:825–839`) 받았다는 응답만 하고, 그 밖에는 응답을 먼저 보낸 뒤에 `ingestCodexHook`을 부른다(바뀐 것이 없으면 거기서 끝나고, 있으면 내보낸다). **그 처리에서 값이 오는 곳은 넷으로 갈린다. "hook의 payload에서 온다"는 말은 첫째에 대한 것이고 나머지에 대한 것이 아니다.** **[기대는 줄: 피-4 · 5.9의 P2-003 줄 · 차이 분석 6절의 E 표와 Hook 줄 · ADR-039 "Reference E의 추가" 4]**

1. **[동-48]** **event의 내용: session에 rollout의 경로가 없을 때는 hook의 payload.** `applyCodexHookLifecycle`(`server/lib/codex-ingest.js:1604–1655`)의 갈래: 먼저 hook의 종류가 상태를 정한다(`SessionEnd`는 끝, `SessionStart`와 `Stop`은 기다림, prompt와 tool의 hook은 working. 그 밖의 종류는 상태를 바꾸지 않는다. 기다림과 working으로 두는 함수는 `server/lib/codex-ingest.js:866–915`). 그 뒤 **session에 rollout의 경로가 없고 hook이 `SessionStart`가 아니면** `persistCodexHookEvents`(`server/lib/codex-ingest.js:1468–1568`)가 payload에서 event를 만든다: prompt(없으면 만들지 않는다), tool 호출(tool의 이름이 없으면 만들지 않는다), tool의 끝(세 범주의 tool만), 마지막 답, session의 끝. 그 밖의 hook에서는 만들지 않는다. prompt의 갈래는 session의 이름이 비었거나 기본 이름이면 그 이름도 prompt로 바꾼다(`server/lib/codex-ingest.js:1499–1502`). 그 행에는 hook에서 왔다는 표시가 붙는다(`server/lib/codex-ingest.js:1484–1489`). `ingestCodexHook`(`server/lib/codex-ingest.js:1763–1815`)의 갈래: rollout의 경로가 있으면 먼저 그 파일을 들여오고, 거기서 session이 나오면 그 session에 수명을 적용하고 끝난다(그때는 그 들여오기가 session을 정한다: 그 본문은 읽지 않았다). session이 나오지 않았을 때 session의 신원은 payload의 thread id다(`server/lib/codex-ingest.js:825–859`): 그 id의 행이 이 길의 소유가 아니면 수명을 적용하지 않고 돌아가고, 그 id의 행이 없으면 `SessionStart`일 때만 만든다. 그 밖에 rollout의 경로로 session을 찾는 갈래가 있다. **prompt, tool 호출, 끝의 event를 payload에서 만드는 이 부분은 (b)가 아니다.** rollout이 있으면 그 JSONL을 읽어 session, event, tool 호출, 비용을 만든다고 머리말이 적는다(`server/lib/codex-ingest.js:1–7`): 그쪽은 (b)이고 그 본문은 읽지 않았다. **hook으로 만든 행이 rollout이 생긴 뒤에 어떻게 되는가는 여기서 더 분석하지 않았다**: 그 행을 지우는 helper의 정의는 읽은 범위에 있으나(`server/lib/codex-ingest.js:1570–1584`) 읽은 범위에 그것을 부르는 줄이 없다: 부르는 자리가 있는지는 읽은 범위로 말할 수 없다. `server/__tests__/codex-ingest.test.js`는 읽지 않았다. P2-003이 읽는다.
2. **[동-49]** **session의 파일을 찾는 것: 파일 system과 상태 DB.** payload에 rollout의 경로가 없으면 server가 session id로 그 파일을 찾는다: 기억해 둔 경로가 있고 그 파일이 있으면 그것이고, 없으면 Codex의 session directory의 transcript들을 뒤져 id가 같은 것이며, id가 맞는 꼴이 아니거나 찾지 못하면 없는 것으로 둔다(`hooks.js:1444–1465`, `server/lib/codex-ingest.js:292–300`). hook과 따로, Codex의 상태 DB에서 최근의 thread를 읽어 아직 행이 없는 session의 자리를 만드는 함수가 있다(`server/lib/codex-ingest.js:763–792`: 상태 DB가 없으면 아무것도 하지 않는다. 그 함수의 792 뒤와 부르는 자리는 읽지 않았다). (b)다.
3. **[동-50]** **제목: Codex home의 색인 파일, 그리고 payload의 prompt.** session의 행을 만들 때 제목을 Codex home의 `session_index.jsonl`에서 읽고, 거기에 없으면 기본 이름을 둔다(`server/lib/codex-ingest.js:670–698`, `server/lib/codex-home.js:33–35,63–101`. 그 함수에서 id가 없을 때, 행이 이미 있을 때, 살아 있지 않다고 받은 session을 completed로 만드는 갈래는 적지 않는다). 그것은 (b)다. hook으로 event를 만드는 session에서는 1의 prompt가 그 기본 이름을 바꾼다: 그것은 payload에서 온 것이다.
4. **[동-51]** **수명을 맞추는 것: 지난 시간, rollout 파일의 수정 시각, process 목록.** `reconcileCodexSessionLiveness`(`server/lib/codex-ingest.js:1663–1755`)는 active인 Codex session 가운데 agent의 행이 있는 것을 보고, 그 갈래는 다섯이다. rollout의 경로가 없고 hook으로만 만든 session이 `Stop`의 기다림에서 정해 둔 시간 넘게 그대로면 끝낸다. 마지막 수명 event가 turn의 끝이면 `stop`의 기다림으로 둔다. turn의 중단이면 `interrupted`의 기다림으로 둔다. 기다림이 없고 working인데 정해 둔 시간 넘게 조용하면(rollout 파일의 수정 시각도 본다) `interrupted`의 기다림으로 둔다. `interrupted`의 기다림인데 rollout 파일이 최근에 바뀌었으면 working으로 되돌린다. **그 함수가 끝내는 길의 전부가 아니다**: watchdog의 liveness reap이 Codex에 대해서도 돈다(`hooks.js:1930–1931`. 갈래는 (라)). 아직 session의 신원이 없는 대화형 Codex process를 추적하는 module이 있다고 그 머리말이 적는다(`server/lib/codex-process-overlay.js:1–5`. 그 process를 어디서 읽는지는 그 머리말에 없고 본문은 읽지 않았다). process 목록을 읽는 것과 rollout 파일의 시각을 읽는 것이 (b)다.

Codex의 hook이 공식 surface인지와 payload에 무엇이 실리는지는 확인하지 않았다(P2-003).

**[동-52]** **Cursor.** 머리말에 따르면 Cursor IDE의 전역 상태 저장소(SQLite 파일)에서 chat의 제목을 읽기 전용으로 찾는 module이 있다(`server/lib/cursor-state-db.js:1–8`. 머리말만 읽었다): (b)다. Cursor의 hook은 Claude Code의 hook과 같은 route로 들어오고 `processEvent`에 Cursor만의 갈래가 있다(`hooks.js:549–603`: 읽은 범위에 있으나 여기서 더 분석하지 않았다. 그 갈래는 hook의 payload를 사용량을 다루는 함수에 넘긴다: 그 함수는 읽지 않았다. (바)). Cursor의 수집의 다른 module은 읽지 않았다. **[기대는 줄: 피-4]**

Google 계열 CLI의 수집은 보지 못했다(server와 scripts의 source를 `gemini`와 `antigravity`로 검색해 걸린 것은 가격표의 model 이름이다: `db.js:919–927`의 줄들). 이 저장소의 [CLI capability matrix](../CLI_CAPABILITY_MATRIX.md)(2026-12-19 조사)에는 Claude Code와 Codex의 hook event 목록이 없고 Antigravity CLI의 capability 줄이 없다: 세 provider의 hook·event 지원을 확인하는 것은 P2-002, P2-003, P2-004가 앞으로 할 일이다. **[기대는 줄: 5.9의 P2-004 문단]**

### 5.5 기술적 장점과 한계

지시 35 §3의 열 관점을 틀로 적는다. 3차 뒤에 관점마다 판정의 줄이 기대는 것만 남겼다(5.4의 머리). **그래서 관점마다 남은 분석의 깊이가 같지 않다.** 줄인 관점은 셋이다: 셋째(동시성 및 병렬 처리: 4차 뒤에 5.2의 줄이 보이는 것만 되살렸다), 넷째(성능 및 자원 사용: 전달이 응답을 기다리지 않는다는 것만 남았다), 열째(테스트 전략 및 회귀 방지: test의 수와 읽은 깊이만 남았다). 여섯째(플랫폼 호환성)는 CI의 job 하나와 probe만 적는다. 줄인 항은 무엇을 더 분석하지 않았는지를 그 항에 적었다: 그 관점에서 E를 분석했다는 뜻으로 읽지 않는다.

- **[동-53]** **구조.** server는 Node에서 도는 express의 app이고 WebSocket과 SQLite를 쓴다(의존성과 Node의 version은 5.1, server가 여는 줄은 `server/index.js:275–279`). client는 `client/src` 아래의 화면 code다(읽은 범위는 동-43, 동-46, 동-47이 적는다. 조사의 기록은 React client라고 적는다). **process가 몇 개로 도는지는 읽은 줄로 말하지 않는다**(독립 리뷰 5차 뒤에 고쳤다: 앞의 글은 "Node process 하나"였고 그 근거는 의존성의 목록이었다): 읽은 범위에서 server가 worker thread를 쓰는 자리(동-54)와 CLI를 띄우는 기능(동-45)을 보았다. 자료가 들어오는 길은 아래 "권한과 범위"에 적는다. **[기대는 줄: 차이 분석 6절의 E 표]**
- **자료와 상태.** table과 그 column은 5.3에, 상태의 두 층(status와 기다림 표시)은 5.4 (나)의 머리 문단과 동-16, 동-17에 있다. **[기대는 줄: 참-1]**
- **[동-54]** **동시성.** 5.2에 있는 줄이 보이는 것만 적는다(4차 뒤에 되살렸다). hook 하나의 처리(`processEvent`)는 `db.transaction`으로 감싼 함수다(`hooks.js:536`. E의 주석은 hook event 하나를 SQLite transaction 안에서 처리하고 기록한다고 적는다: `hooks.js:527–530`). 읽기 가운데 일부를 맡는 module이 따로 있고 `worker_threads`의 `Worker`를 쓴다(`server/lib/readonly-query.js:11,29`): 머리말은 그것이 dashboard의 count, 비용 snapshot, task event, event의 page를 읽는 읽기 전용 SQLite worker라고 적는다(`server/lib/readonly-query.js:1–7`. 머리말에서 읽은 것이고 본문은 읽지 않았다). hook의 route가 응답을 보낸 뒤에 하는 일 가운데 둘을 적는다(처리의 결과가 숨김이나 중복으로 표시되어 있으면 응답만 하고 둘 다 하지 않는다: `hooks.js:1532–1534`): 알림 규칙의 평가(`hooks.js:1536–1543`)와, hook이 `SubagentStop`이고 payload에 session id와 transcript의 경로가 있을 때 subagent 파일의 scan(`hooks.js:1572–1624`: 끝나기를 기다리지 않고 부르고, 끝난 뒤 새로 만든 것이나 부모를 고친 것이 있으면 frame을 내보내며 예외는 삼킨다). **그 밖은 여기서 더 분석하지 않았다**: thread가 더 있는가, DB에 쓰는 것과 내보내는 것의 순서, 동시에 온 hook이 처리되는 순서, lock과 재시도. event의 계약과 수집에서 시작하는 task(P2-001, P2-013)가 `server/routes/hooks.js`, `server/lib/readonly-query.js`, `server/db.js`를 읽는다. **[기대는 줄: 지시 35 §3의 셋째 관점. 판정의 줄은 이것에 기대지 않는다]**
- **성능.** hook의 전달이 응답을 기다리지 않는 방식은 동-3에 있다. 증분 읽기, cache의 상한, 주기의 값은 여기서 더 분석하지 않았다: 판정의 줄이 그것에 기대지 않고, 그 값들은 잰 것이 아니라 code에 적힌 것이다. 수집에서 시작하는 task(P2-013)가 `server/lib/transcript-cache.js`와 `server/lib/task-progress.js`를 읽는다.
- **장애의 감지와 복구.** 5.4 (라)(동-26–동-36, 동-64). hook을 전달하는 두 파일에 없던 것은 동-3에 있고, 받는 쪽의 순서와 중복은 동-6에 있다. 5.4 (라)의 표에서 "쪽"이 (b)인 감지는 transcript나 process 목록을 읽어서 한다: 잃은 event를 되찾는 것이 아니라 저장된 상태를 고쳐 적는 것이다(동-64). 읽은 범위에서 실행을 다시 시작하거나 다른 곳에 다시 맡기는 code는 보지 못했다. dashboard가 뜰 때 하는 것은 동-18에 있다. **[기대는 줄: 참-6 · 참-14 · 5.9의 P3-003 줄과 P3-005 줄]**
- **[동-55]** **플랫폼.** CI의 읽은 줄에서 세 OS의 matrix로 도는 job을 하나 보았다(`.github/workflows/ci.yml:98–106`: 이름으로는 snapshot 저장소의 test다). process probe는 Windows와 container에서 "쓸 수 없음"을 돌려준다(`server/lib/session-liveness.js:64–67`). 다른 job이 어느 OS에서 도는지는 여기서 더 분석하지 않았다. **[기대는 줄: 참-13 · 5.9의 P2-008 줄 · 차이 분석 6절의 다섯째 문장]**
- **[동-56]** **확장과 유지보수.** Claude Code와 Codex는 수집의 code가 따로다(Claude Code는 `server/routes/hooks.js`의 `processEvent`, Codex는 `server/lib/codex-ingest.js`). Cursor의 hook은 Claude Code와 같은 route로 들어와(`hooks.js:1519–1522`) `processEvent` 안의 갈래로 처리된다(`hooks.js:549–603`). 읽은 범위에서 공통 adapter의 계약과 capability의 표시를 보지 못했다. **[기대는 줄: 차이 분석 6절의 E 표]**
- **정합성.** 장치는 사용량의 중복 제거(동-40)와 high-water mark(동-41)다. 약점은 귀속이 추론이라는 것(동-22)과 여러 writer가 한 bucket에 쓰는 구조다(동-41: E가 그 구조에 한 일로 읽은 것과 그 한계가 그 항에 있다. 겹쳐 쓰는 일이 없다고는 이 문서가 적지 않는다). **[기대는 줄: 참-2 · 참-8 · 참-9]**
- **event와 중복.** 동-6에 적었다. **[기대는 줄: 참-6]**
- **[동-57]** **test.** `node:test`이고 `server/__tests__`에 `*.test.js`가 122개 있다(조사). 단언까지 읽은 것은 5.2와 5.7이 적는다. **조사도 작성 agent도 test를 실행하지 않았다.** test의 꼴은 여기서 더 분석하지 않았다. **[기대는 줄: 5.7 · 차이 분석 6절 "확인된 것이 아닌 것"]**
- **[동-58]** **권한과 범위.** 읽은 것은 dashboard의 server 하나가 SQLite 하나에 쓰는 구성이다(5.1, 5.3): 여러 server가 저장소를 나누어 쓰는 구성은 읽은 범위에서 보지 못했다. **사용자, 역할, tenant, 인증된 장비별 신원, 감사의 모델은 읽은 범위에 없다**(행이 어느 길이나 어느 source에서 왔는지의 표시는 있다: 동-61, 동-62. 그것은 보낸 쪽의 신원을 인증하는 것이 아니다). 읽은 범위에 있는 것은 network 노출을 막는 기본값과 공유 비밀 셋이다. (1) 여는 주소의 기본값은 loopback 주소다: 주소를 정하는 함수는 환경 변수 `DASHBOARD_HOST`가 비어 있으면 loopback 주소를 돌려주고(`server/lib/security.js:30–33`), server는 그 주소로 연다(`server/index.js:275–279`. 5차 수정에서 읽었다). Host 검사와 loopback origin만의 CORS는 E의 머리말이 적은 것이다(`server/lib/security.js:1–17`. 그 둘을 경로를 가리지 않고 거는 줄은 `server/index.js:97–100`이다. 그 줄보다 앞에 등록된 것이 있는지는 읽지 않았고(읽은 것은 95부터다), WebSocket의 연결은 그 줄을 지나지 않고 따로 검사한다: `server/websocket.js:12–22`. 그 둘의 본문은 읽지 않았다). (2) 선택인 dashboard token. guard의 갈래: 정하지 않았으면 지나가게 한다, hook의 경로를 포함한 몇 경로는 지나가게 한다, 값이 맞으면 지나가게 한다, 그 밖에는 401이다(`server/lib/security.js:230–240`). WebSocket의 연결도 검사한다(`server/websocket.js:18–22`). (3) 선택인 hook token. guard는 `/api/hooks` 아래의 모든 경로에 걸리고(`server/index.js:107`), 정하지 않았으면 지나가게 하고 정했으면 값이 맞아야 한다(`server/lib/security.js:248–255`). (4) 원격 수집용 token은 hook token과 따로 두는 값이다(`server/lib/security.js:136–156`). 셋은 쓰는 쪽들이 같은 값을 나눠 갖는 token이다: 읽은 범위에서 사용자나 장비마다 다른 값을 두는 자리를 보지 못했다. **자료가 들어오는 경우를 넷으로 갈라 적는다. 첫째는 다른 기계가 끼지 않는 경우이고, 나머지 셋이 다른 기계의 자료가 들어오는 경우다. 받은 것이 놓이는 곳이 경우마다 다르다.** **[기대는 줄: 피-6 · 피-5 · 차이 분석 6절의 E 표 · ADR-039 "Reference E의 추가" 1과 4]**
  - **[동-59]** **local hook의 POST.** 원격 주소를 정하지 않았으면 CLI가 도는 기계의 loopback port로 간다(`scripts/hook-transport.js:51`). hook token은 선택이다. `/api/hooks/event`로 온 hook의 payload는 event의 행을 넣는 갈래에서 그 기계에 있는 dashboard의 DB에 저장된다(`hooks.js:1414–1422`. 행을 넣지 않고 돌아가는 갈래는 동-5에 있다. Codex의 handler가 보내는 것은 다른 route로 가고 이 줄에 닿지 않는다: 동-63). 이 경우에는 hook의 POST와 그 payload의 저장에 다른 기계가 끼지 않는다(알림을 webhook으로 보내는 갈래는 5.4 (라)의 알림 줄에 있고 이 말에 넣지 않는다).
  - **[동-60]** **원격 주소로 가는 hook의 POST.** 환경 변수로 다른 기계의 dashboard를 정하면 같은 hook이 같은 경로(`/api/hooks/event`)로 그 기계에 간다(보내는 쪽의 조건과 갈래는 동-4). 받는 쪽은 그것을 `processEvent`로 처리한다(`hooks.js:1502–1543`). **event의 행을 넣는 갈래에서 그 payload가 받는 쪽 기계의 DB에 저장된다**(`hooks.js:1414–1422`. 넣지 않는 갈래는 동-5에 있다. E의 code가 tool의 입력과 subagent의 prompt를 읽는 그 payload다: 5.4 (가)). 받는 쪽에서 이 경로에 걸리는 token의 guard는 hook token의 것 하나이고, 그 token이 정해져 있을 때만 막는다(`server/lib/security.js:248–255`). 그 앞에 (1)의 Host 검사가 경로를 가리지 않고 걸려 있다(`server/index.js:100`): E의 머리말은 그 검사가 Host가 loopback도 운영자가 허용한 이름도 아닌 요청을 거절한다고 적는다(`server/lib/security.js:11–12`).
  - **[동-61]** **전용 경로로 밀어 넣기: 경로가 둘이고 받은 것이 놓이는 곳이 다르다.** 두 경로 모두 원격 수집용 token이 정해져 있지 않으면 503이고 header의 값이 맞지 않으면 401이다(그 밖의 거절인 400, 409, 413의 갈래는 아래에 적은 둘을 빼고 적지 않는다. 묶음의 경로에서 이미 있는 session이 이 길의 소유가 아닐 때의 갈래는 `hooks.js:2343`에서 시작하고 그 본문은 읽지 않은 범위에 있다: E의 주석은 그때 그 session에 쓰지 않는다고 적는다(`hooks.js:2336–2342`). `hooks.js:2265–2289`, `hooks.js:2766–2780`. transcript의 경로에는 같은 검사를 하는 guard가 먼저 걸려 있다: `server/lib/security.js:203–217`, `server/index.js:104`). **hook token이 정해져 있으면 두 경로 모두 그 guard도 지나야 한다**: 그 guard는 `/api/hooks` 전체에 걸린다(`server/index.js:107`). (ㄱ) **묶음**(`hooks.js:2265–2345,2540–2698`)은 **DB에** 쓴다: session의 행과 main agent의 행(저마다 없을 때만 만든다. 이미 있는 session의 행에 대해서도 부르는 문장이 있다: 요청의 저장소 주소를 정리한 값이 비어 있지 않으면 그 값으로 그 행에 두는 문장을 부른다, `hooks.js:2553,2576–2579`. E의 주석은 처음의 비어 있지 않은 값만 남긴다고 적고 그 문장은 읽지 않았다), 요청의 항목 가운데 검증을 지난 것으로 token의 bucket, tool event(data는 id와 status다), turn의 길이를 transaction 하나로 쓴다(`hooks.js:2551–2676`. 실패하면 되돌리고 500이다: `hooks.js:2678–2688`). (ㄴ) **transcript의 조각**(`hooks.js:2766–2857`)은 **파일에** 덧붙인다. route는 경로를 정하는 함수와 덧붙이는 함수를 부른다(`hooks.js:2792,2825`). 경로를 정하는 함수는 요청이 준 상대 경로를 검사해 server의 projects directory 아래의 경로로 풀고(`server/lib/remote-transcript.js:111–145`), 덧붙이는 함수는 요청의 offset이 그 파일의 지금 크기와 같을 때만 그 파일을 덧붙이기로 열어 조각을 쓴다(`server/lib/remote-transcript.js:151–208`: offset이 다르면 409의 갈래, 크기의 한도를 넘으면 413의 갈래다. 5차 수정에서 읽었다). **조각의 길이가 0이면 덧붙이지 않는다**(독립 리뷰 6차 뒤에 적었다): 그 함수는 offset의 검사를 지난 뒤에 조각의 길이가 0이면 파일을 열지 않고 성공을 돌려준다(`server/lib/remote-transcript.js:164–166`). 길이 0의 조각이 route의 검사(`hooks.js:2820–2821`)를 지나 그 함수까지 오는가는 base64를 푸는 함수에 달려 있고 그 함수의 본문은 읽은 범위의 밖이다(온다는 것은 6차의 reviewer가 본 것이다). route는 그 성공 뒤에도 `sync`가 참이면 아래 (ㄷ)의 동기화를 건다(`hooks.js:2838–2845`). E의 주석은 그 파일이 받는 server의 Claude projects directory에 Claude Code의 배치대로 놓인다고 적는다(`hooks.js:2704–2709`, `server/lib/remote-transcript.js:1–14`). 그 session의 행이 먼저 있어야 하고(없으면 409), 그 행이 이 길의 소유가 아니어도 409다(`hooks.js:2800–2818`). **transcript의 조각은 그래서 받는 기계의 파일로 놓인다: 그 route에 받은 조각을 DB의 행으로 넣는 문장이 없다.** (ㄷ) **그 뒤의 동기화: 보는 것은 받은 파일이 아니라 그 session의 main transcript다**(독립 리뷰 5차 뒤에 고쳤다: 앞의 글은 받은 파일을 읽고 그 경로를 저장한다고 적었다). (ㄴ)의 경로를 정하는 함수는 경로 둘을 돌려준다: 조각을 덧붙일 경로와 그 session의 main transcript의 경로다(`server/lib/remote-transcript.js:138–144`). 요청의 상대 경로가 main 파일의 배치면 둘은 같은 파일이고, subagent나 그 아래 workflow의 배치면 다른 파일이다(`server/lib/remote-transcript.js:121–136`). route는 조각을 앞의 경로에 덧붙이고(`hooks.js:2825`. 길이가 0이 아닐 때다: (ㄴ)), 요청이 `sync`를 참으로 주면 응답 뒤에 뒤의 경로로 동기화를 부른다(`hooks.js:2842–2856`: 거기서 난 예외는 기록하고 삼킨다). 동기화(`syncRemoteTranscript`, `hooks.js:2716–2764`)는 main의 경로에 파일이 없거나 그 길의 소유인 session의 행이 없으면 아무것도 하지 않고 돌아간다: **main의 파일이 아직 없는 session에 subagent 파일의 조각이 `sync`와 함께 오면 조각은 덧붙여지고 동기화는 아무것도 하지 않는다.** 있으면 먼저 그 session의 저장된 transcript 경로를 main의 경로로 바꾸고(`hooks.js:2722`, `db.js:1898`), 그 경로를 실은 원격 동기화의 event로 `processEvent`를 부르며, 그 경로로 subagent 파일의 scan을 부른다(`hooks.js:2734–2748`: 동-41에 적은 둘째 자리다). 그 event 자체는 event의 행으로 넣지 않는다(`hooks.js:1394–1409`). 동기화가 맞추는 DB의 파생 자료가 무엇인지는 `processEvent`가 transcript에서 읽는 것들이고(동-39의 (1), 동-27) 여기서 더 세지 않았다.
  - **[동-62]** **SSH로 끌어오기.** 머리말에 따르면 dashboard가 있는 기계가 원격 기계의 Claude projects와 Codex sessions의 tree를 `scp`로 staging directory에 복사하고(그 directory가 어느 기계의 것인지를 머리말은 글자로 적지 않는다), 같은 import가 그 복사본을 읽어 행을 만들며 행에 그 source의 id를 붙인다. 인증은 그 기계의 SSH 설정에 맡기고 비밀을 저장하지 않는다고 적는다(`server/lib/remote-sync.js:1–27`: 머리말에서 읽은 것이고 본문은 읽지 않았다). 끌어온다는 말대로 읽으면 끌어온 transcript는 끌어오는 쪽 기계의 파일로 놓이고, 거기서 만든 행이 그 기계의 DB에 놓인다: 작성 agent의 읽기이고 본문으로 본 것이 아니다.
- **A–D와 다른 점.** A–C는 CLI를 직접 띄워 구조화된 stream으로 몰고, D는 terminal과 telemetry 수신이다. E의 중심은 **사용자가 따로 돌리는 CLI를 hook으로 관측하는 것**이다(직접 띄우는 기능도 있다: 동-45). hook이 주지 않는다고 E가 본 것을 CLI의 파일과 process 목록에서 얻는 자리는 이 문서가 (b)로 적은 항이다(사용량은 동-39의 (1), 오류와 취소는 동-26과 동-29, subagent의 tool 기록은 동-23: 항마다 읽은 줄이 어디까지인가가 그 항에 있다). **[기대는 줄: 차이 분석 6절 "5절의 … E를 대어 보면"의 1–3]**

### 5.6 AEOS가 참고할 만한 것과 피할 것

조사 agent의 기록은 기술 스물다섯을 한 표로 적었다. 아래는 그것을 1–4절과 같은 꼴(참-n, 피-n)로 다시 번호 붙인 것이다: 조사가 "채택하지 않음"으로 적은 일곱이 피-n이다. 조사의 판정은 5.8에 줄마다 있다. **참-7, 참-9, 참-11, 참-17, 피-4, 피-6의 이름은 독립 리뷰 1차 뒤에 작성 agent가 source를 다시 읽고 고쳤다**(조사 기록의 이름이 source가 보이는 것보다 넓거나 달랐다: 증거의 "문장 재확인 표"). 생각의 수와 번호는 그대로다. **줄 끝의 "항"은 그 생각이 가리키는 5.4와 5.5의 항의 번호다**(독립 리뷰 5차 뒤에 붙였다): E가 무엇을 하는지와 그 한정은 그 항에 있고, 이 줄의 이름은 이름이다. 참-4의 이름은 5차 뒤에 고쳤다: 앞의 이름("…`compact`면 상태를 바꾸지 않는 것")은 그 갈래 하나가 하는 일을 그 event의 처리 전체에 대한 말로 적은 것이었다(동-12, 동-15).

참고할 만한 것

- **참-1** 기다림에 이유를 붙이고, 어느 event가 어느 기다림을 풀 수 있는가를 규칙으로 두는 것 — `server/db.js:1250–1265`의 `awaiting_reason`, `server/routes/hooks.js`의 각 갈래. 항: 동-7–동-16.
- **참-2** main이 사용자를 기다리는 동안 subagent의 활동이 그 표시를 지우지 못하게 하는 guard — `clearAwaitingInputRespectingActor`, `subagentIsActorNow`; `server/__tests__/awaiting-subagent-guard.test.js`. 항: 동-8, 동-21, 동-22.
- **참-3** `Notification`의 `notification_type`으로 사용자가 해야 하는 일인가를 가르는 것(`quota_auto_resume_*` 셋 포함) — `isBlockingNotification`, `BLOCKING_NOTIFICATION_TYPES`, `NON_BLOCKING_NOTIFICATION_TYPES`. 항: 동-14, 동-37.
- **참-4** `SessionStart`의 `source`가 `compact`일 때 그 갈래가 main을 working으로 올리지도 기다림을 두지도 않는 것(그 갈래의 예외다) — `server/routes/hooks.js:897–957`. 항: 동-12, 동-15.
- **참-5** 끝난 session에 늦게 온 event가 그 session을 되살리는 것 — `server/routes/hooks.js:623–650`. 항: 동-15, 동-18.
- **참-6** hook의 전달이 CLI를 막지 않는 것(보내고 잊기) — `scripts/hook-handler.js`, `scripts/hook-transport.js`의 `sendHook`. 항: 동-3, 동-6.
- **참-7** hook 설치 도구의 동작 셋(명령 문자열로 자기 항목을 알아보고 그 항목을 통째로 바꾼다, handler 파일이 없으면 아무 일도 하지 않는다, container 안에서는 거절한다) — `scripts/install-hooks.js`의 `isOurEntry`, `installHooks`, `makeHookEntry`, `isInsideContainer`. 항: 동-1, 동-2.
- **참-8** 사용량 중복 제거: provider의 message id가 key이고, 마지막 기록이 맞으며, 기억하는 창이 한정되어 있는 것 — `server/lib/token-usage.js`의 `rememberUsageContribution`, `subtractBucket`, `USAGE_RECONCILE_WINDOW`; `server/__tests__/usage-dedup.test.js`. 항: 동-40.
- **참-9** 누적 총량을 high-water mark로 두는 것(새 값이 작으면 모자란 만큼을 baseline에 둔다)과, 범위가 다른 writer가 한 bucket에 쓸 때 예전 식이 부푼 사고의 기록 — `replaceTokenUsage`(`server/db.js:2118–2165`). 항: 동-41.
- **참-10** 가격 bucket(model·speed·geo·tier)과 계산한 비용 — `bucketKey`, `server/routes/pricing.js`. 항: 동-42.
- **참-11** 오류는 끝에 남아 있을 때만 오류로 두는 것과, 같은 오류의 기록을 요약 문장마다 하나만 남기는 것(되풀이를 세지 않는다) — `isErrorAtTail`, `server/routes/hooks.js:1849–1909`. 항: 동-27, 동-28.
- **참-12** working인데 오래 조용할 때의 판정에서 빼는 조건(도는 tool이 있으면 뺀다, 진행의 근거가 있으면 뺀다) — `WORKING_IDLE_MS`, `server/routes/hooks.js:1661–1672,1819–1847`. 항: 동-30.
- **참-13** probe의 세 값("알 수 없으면 아무것도 바꾸지 않는다")과, process 목록으로 생존을 판정하는 방법 — `server/lib/session-liveness.js`의 `probeLiveCwds`, `livenessReap`. 항: 동-31, 동-34.
- **참-14** 종료의 유실을 watchdog이 닫고 "만들어 낸 종료"로 남기는 것, 잘못 닫으면 다음 event가 되살리는 것 — `livenessReap`(`server/routes/hooks.js:2011–2139`). 항: 동-31, 동-35.
- **참-15** 알림 규칙과 범위별 cooldown, 수집의 길 밖에서 하는 평가 — `server/lib/alerts.js`의 `evaluateEvent`, `sweepTimeRules`, `fireAlert`; `server/routes/hooks.js:1536–1543`. 항: 동-32.
- **참-16** frame은 신호이고 자료는 다시 읽는 것, 화면이 짧은 창으로 묶어 다시 읽는 것 — `broadcast`, `client/src/pages/KanbanBoard.tsx:404–429`. 항: 동-43.
- **참-17** agent의 tree, session의 drill-down, Kanban(Sessions board의 waiting 열은 기다림 표시에서 만든다) — `buildAgentTree`, `client/src/pages/KanbanBoard.tsx:282–292,438–463`. 항: 동-19, 동-47.
- **참-18** 분석 화면(tool의 흐름, model의 위임, 오류의 전파, subagent의 효과, compaction의 영향, 동시 실행, 협업 network) — `server/routes/workflows.js`의 집계 함수, `client/src/components/workflows/`(이름만). 항: 동-44.

피할 것

- **피-1** 모르는 `Notification`을 message 문장의 정규식으로 판정하는 것 — `server/routes/hooks.js:103,1008–1039`. 항: 동-14.
- **피-2** transcript에서 token 사용량을 읽는 것 — `server/lib/transcript-cache.js`, `server/lib/token-usage.js`. 항: 동-39의 (1), 동-40.
- **피-3** transcript를 다시 읽어 오류와 취소를 아는 watchdog — `watchdogTick`, `server/lib/transcript-cache.js:23–39,540–565`. 항: 동-26, 동-27, 동-29.
- **피-4** subagent의 JSONL, workflow journal, Codex의 rollout·session 색인 파일·상태 DB·process 목록, Cursor의 상태 DB를 읽는 것(Codex의 hook payload에서 event를 만드는 부분은 이 줄이 아니다. 그 session의 파일을 찾고 제목을 붙이고 수명을 맞추는 것은 이 줄이다: 5.4 (자)의 동-63과 그 아래의 넷) — `scanAndImportSubagents`, `server/lib/workflow-ingest.js`, `server/lib/codex-ingest.js`, `server/lib/codex-home.js`, `server/lib/codex-process-overlay.js`, `server/lib/cursor-state-db.js`(읽은 범위는 5.2). 항: 동-23, 동-24, 동-25, 동-49, 동-50, 동-51, 동-52.
- **피-5** hook payload 전체와 prompt의 앞부분을 저장하는 것 — `events.data`, `agents.task`, `sessions.card_prompt_preview`. 항: 동-5, 동-9.
- **피-6** 사용자·역할·장비의 신원 없이 공유 token으로 막는 접근 통제(기본은 token 없이 loopback), 그 token이나 SSH로 하는 원격 수집 — `server/lib/security.js`, `scripts/hook-transport.js`의 `readHookToken`, `server/lib/remote-sync.js`(머리말만 읽었다). 항: 동-58–동-62.
- **피-7** CLI를 `-p`와 stream-json으로 띄우는 기능과 느슨한 기본 권한 mode — `server/lib/run-spawner.js`, `server/routes/run.js`(읽은 범위는 5.2). 항: 동-45.

### 5.7 확인하지 못한 것

- **공식 hook 문서는 요약하는 도구를 거쳐 읽었고 끝의 8,565자를 읽지 않았다.** field의 이름과 version의 조건은 원문과 실제 CLI로 확인해야 한다(P2-002가 할 일이다). `Stop`의 `stop_reason`은 요약에서 찾지 못했다. 작성 agent는 그 문서를 다시 받지 않았다.
- **provider의 동작에 대한 문장은 E의 code와 주석에서 온 것이다.** "hook이 usage를 주지 않는다", "취소와 API 오류에 hook이 없다", "subagent의 tool 호출이 부모 session에 hook을 내지 않는다", "inner agent가 hook을 내지 않는다", `notification_type`과 `source`의 값과 뜻, `SubagentStop`의 payload에 `agent_id`가 있다는 것은 모두 E의 주장이고 확인하지 않았다.
- **E의 test를 실행하지 않았다**: 이 절의 어느 문장도 test가 지난다는 뜻이 아니다. 단언까지 읽은 test는 5.2가 줄의 범위를 적은 넷이고(awaiting-subagent guard와 재시도 한도는 전체, 사용량 중복 제거와 Codex hook은 일부), 나머지는 머리말과 case의 이름이다. 3차 뒤에 이 절이 단언에 기대어 적는 test는 그 가운데 둘이다(awaiting-subagent guard, 사용량 중복 제거): 단언의 줄을 5.4에 적었다.
- **"여기서 더 분석하지 않았다"로 줄인 것**(3차 뒤). 판정의 줄이 기대지 않아 5.4와 5.5에서 빼거나 줄인 서술이다. E에 그것이 없다는 뜻이 아니고, 앞선 글이 적었던 내용을 확인했다는 뜻도 아니다. DB에 쓰는 것과 내보내는 것의 순서, transcript에서 온 기록의 중복 제거, 설정 파일을 쓰는 방식, resume과 재연결, 오래 버려진 session의 정리, agent별 model과 background agent의 표시, task 진행의 수·상한·출처의 표시, workflow의 도는 중인 run과 label과 token, **watchdog의 대상이 session의 소유에 따라 갈리는 방식**, 사용량 한도의 상태와 초기화 시각, 나머지 분석 집계, CLI를 띄우는 기능의 끝내기·동시 실행의 한도·Codex, Sessions 화면의 filter와 화면 폭, **Codex에서 hook으로 만든 행이 rollout이 생긴 뒤에 어떻게 되는가**, thread의 쓰임, cache와 주기의 값, test의 꼴, CI의 다른 job. 그 기능에서 시작하는 task가 읽는다(5.9).
- CLI를 띄우는 기능(5.4 (사))은 5.2에 적힌 줄만 보았다: `server/lib/codex-run-spawner.js`, 두 spawner의 나머지 본문, 취소의 동작을 확인하지 않았다.
- 읽지 않은 source: `server/lib/task-progress.js`의 parse 함수들(59–934 가운데 5.2가 적은 525–600과 634–724를 뺀 나머지), `server/lib/workflow-ingest.js`의 일부(56–227, 379–399, 746–826), `server/routes/workflows.js`의 일부(1–94, 131–359, 473–543, 601–674, 728–770, 864–947: `getOrchestrationData`, `getWorkflowPatterns`, `getSessionComplexity`가 그 안에 있다), `server/lib/codex-ingest.js`의 25–279·303–663·701–724·793–819·917–1454, `server/lib/codex-home.js`의 1–24·105–150, `server/lib/source-filter.js`의 51–66, `server/lib/provider-filter.js`, `server/lib/cursor-ingest.js`와 `server/lib/remote-sync.js`의 본문, `server/lib/server-info.js`(hook을 보낼 port의 목록), `server/lib/remote-transcript.js`의 15–110·146–150·209–217, `server/lib/webhooks.js`(알림의 webhook), `scanAndImportSubagents`가 부르는 함수들의 본문(subagent 파일을 parse하는 함수, 행을 넣는 함수, 부모를 맞추는 함수, bucket을 모으는 함수, bucket을 쓰는 함수), `server/routes/hooks.js`의 1–53·303–519·2171–2264·2346–2435·2463–2539, `server/lib/security.js`의 61–124(Host 검사와 CORS의 본문이 그 안에 있다), `server/lib/cursor-turn-usage.js`(Cursor의 hook에서 사용량을 얻는 module), `scripts/install-codex-hooks.js`의 63부터(설치하는 함수), `client/src/lib/remoteDataEvents.ts`, 그리고 `server/lib/transcript-cache.js`·`server/index.js`·`server/routes/sessions.js`·`server/routes/pricing.js`·`server/db.js`·`client/src/lib/api.ts`·`client/src/pages/Sessions.tsx`의 5.2가 적은 범위 밖, `cc-discovery.js`·`cc-mutate.js`(설정 화면의 server 쪽), `scripts/import-history.js`의 5.2가 적은 범위 밖(import의 writer가 그 안에 있다), client component의 본문, `mcp/`, `plugins/`, `statusline/`, `vscode-extension/`, `desktop/`, `monitoring/`.
- "없다", "보지 못했다"는 5.2의 범위에서 보지 못했다는 뜻이다. 검색으로 본 것은 그렇게 적었다.
- E의 README와 문서가 주장하는 기능의 목록을 읽지 않았다. "주장하지만 없는 기능"을 가려내지 않았다.
- Codex와 Google 계열 CLI의 공식 hook·event 지원은 조사하지 않았다(P2-003, P2-004가 할 일이다).
- AEOS 쪽: Worker의 heartbeat와 재접속은 파일이 있는 것만 보았다. 차이 분석의 `IMPLEMENTED_AND_VERIFIED` 표시를 조사 agent가 다시 검증한 것이 아니다.
- 실행하지 않았으므로 실제 동작은 모른다. 주기, 상한, 창의 크기는 code에 적힌 값이다. 동작을 적은 문장은 code를 따랐다. **주석과 code가 다른 자리를 모두 적은 것이 아니다**: 3차 뒤에 서술을 줄이면서 그렇게 적었던 문장 다섯이 빠졌고, 지금 둘을 함께 적은 자리는 그렇게 밝힌 곳뿐이다(예: 5.4 (나)의 `SubagentStop` 줄이 적은 `agent_id`에 대한 주석). 5.4의 문장을 다시 쓰는 task는 그 자리의 주석이 code와 같은지를 스스로 본다.
- agent에게 하는 지시로 읽히는 글: root의 `AGENTS.md`, `CLAUDE.md`, `llms.txt`는 열지 않았다. 읽은 파일의 주석 가운데 지시로 읽히는 것은 없었다고 조사 agent가 적었고, 작성 agent가 다시 읽은 범위에서도 따를 지시로 읽히는 것은 없었다(client 파일 하나의 머리말에 그 프로젝트의 기여자에게 하는 안내가 있다: 자료로만 읽었다).

### 5.8 AEOS에 채택한 설계와 채택하지 않은 설계

**이 항의 "판정" 열과 다음 항은 조사 agent가 아니라 작성 agent(OPS-015)가 적었다.** 6항의 생각 하나하나를 AEOS의 결정 문서(ADR-039, ADR-040, 명세, PRD의 하위 요구사항, task catalog)에 대어 본 것이다. 지금 있는 결정의 대응이고 새 결정이 아니다. 판정의 뜻은 문서 머리의 "판정의 뜻"에 있다.

**"조사의 판정" 열은 조사 agent의 기록 그대로다.** 그 기술이 AEOS에 쓸 만한가에 대한 조사의 의견이고("채택", "바꿔서 채택"은 "쓸 만하다", "꼴을 바꾸면 쓸 만하다"는 뜻이다), 문서 머리의 "판정의 뜻"과 같은 말을 쓰지만 뜻이 다르다. **둘이 다르면 "판정" 열이 기준이다.** 조사가 "채택"이라고 적은 것이 AEOS에 그 결정이 있다는 뜻이 아니고, 어느 열의 어느 말도 AEOS에 구현되어 있다는 뜻이 아니다: 세션·run·hook·사용량의 code는 아직 없다(P2). 아래의 수는 "판정" 열로 센다. 조사의 판정은 조사가 붙인 이름의 생각에 대한 것이다: 이름을 고친 줄(참-7, 참-9, 참-11, 참-17, 피-4, 피-6)에서는 조사의 판정이 고치기 전의 이름에 대한 것임을 줄 안에 적었다.

**독립 리뷰 1차 뒤(2026-12-24)에 고친 것.** 참-7, 참-9, 참-11, 참-12, 참-16, 참-17, 참-18, 피-4, 피-6, 피-7의 "AEOS의 근거와 다른 점"을 다시 읽은 source에 맞게 고쳤고, 참-11의 갈림의 내용이 달라졌다("바꿔서 채택 + 대응하는 결정 없음"에서 "채택하지 않음 + 대응하는 결정 없음"으로). 판정 열의 낱말과 수는 그대로다.

**독립 리뷰 2차 뒤(2026-12-24)에 고친 것.** 참-3, 참-5, 참-6, 참-7, 참-12, 참-16, 참-17, 피-4, 피-6의 "AEOS의 근거와 다른 점"과 피-4·피-6의 이름을 고쳤다. 피-4는 Codex의 hook 처리에서 이 줄이 아닌 부분(payload에서 event를 만드는 것)과 이 줄인 부분(파일 찾기, 제목, 수명)을 갈랐고, 참-7은 ADR-039 목록 6이 무엇에 대한 항목인지를 바로 적었다. 판정 열의 낱말과 수는 그대로다.

**독립 리뷰 3차 뒤(2026-12-24)에 고친 것.** 참-5, 참-9, 참-13, 참-15, 참-18, 피-6, 피-7의 "AEOS의 근거와 다른 점"에서 E에 대한 말을 다시 적은 5.4·5.5에 맞췄다: 다시 뜰 때 맞춰 보는 것의 수를 뺐고(둘은 뜰 때, 하나는 수집의 sweep마다다), 원격에서 밀어 넣은 transcript가 DB가 아니라 파일로 놓인다는 것을 적었으며, 참-9에는 E가 한 자리에서 같은 bucket에 겹쳐 쓰지 않게 한다는 것을 더했다. 판정 열의 낱말과 수는 그대로다.

**독립 리뷰 4차 뒤(2026-12-25)에 고친 것.** 3차 뒤에 참-9에 더한 말("한 자리에서는 E가 같은 bucket에 겹쳐 쓰지 않게 한다")은 읽은 줄보다 셌고 자리의 수도 틀렸다: scan의 본문을 읽고 그것이 보이는 만큼으로 고쳤다(model로 거른다, 넘기는 자리는 둘이다, 겹쳐 쓰는 일이 없다고는 적지 않는다). 참-18의 "token에서 온 것과 workflow의 값은 (b)에서 온다"는 여러 길이 쓰는 table의 합을 한 출처로 적은 것이어서 길마다 갈라 적었다. 참-5, 참-6, 참-8, 참-10, 참-14, 참-15, 피-4, 피-6의 "AEOS의 근거와 다른 점"에는 5.4의 문장이 지닌 한정(누가 그렇게 적는가, 읽은 것이 어디까지인가, 어느 갈래에 대한 말인가)을 되살렸다. 참-10에서는 "채택하지 않는다"가 걸리는 것을 읽은 줄이 보이는 것(계산한 합을 계산한 값이라는 표시 없이 돌려준다)으로 좁혔다. **판정 열의 낱말과 수는 그대로다**: 어느 줄의 판정도 고친 말에 기대어 정해진 것이 아니다(참-9와 참-18은 AEOS에 대응하는 결정이 없다는 것이고, 참-10의 갈림은 AEOS의 결정 6에서 온다).

**독립 리뷰 5차 뒤(2026-12-25)에 고친 것.** 이 표의 "AEOS의 근거와 다른 점"에서 E의 기전을 다시 적던 구절을 5.4와 5.5의 항의 번호(동-n)를 가리키는 글로 바꿨다. 스물다섯 줄 모두에 그 줄이 가리키는 항을 적었고, 그 칸에 남긴 것은 AEOS가 무엇을 정했는지와 어느 글에 근거하는지, 그리고 판정이 E의 어느 점에 걸리는지다. 까닭은 옮겨 적은 구절이 5.4보다 세지는 일이 회차마다 났기 때문이다(5차에는 참-18이 workflow의 수집을 5.4 (다)가 적는 것보다 세게 적었다). 참-4의 이름을 고쳤다: 그 갈래가 하지 않는 일 둘로 좁혔다. 앞의 이름은 그 event가 상태를 바꾸지 않는다고 읽혔는데, 그 갈래의 앞에 있는 공통 처리가 끝난 session을 되살릴 수 있다(동-15). **판정 열의 낱말과 수, task 열은 그대로다**: 참-4의 판정은 AEOS에 대응하는 결정이 없다는 것이고 이름의 그 말에 기대어 정해진 것이 아니다.

[요약]이라고 적은 것은 공식 문서를 요약으로만 본 것이고(5.4 (자)), P2-002가 확인하기 전에는 근거가 아니다. provider가 무엇을 내는지에 대한 말은 E의 code와 주석이 그렇게 다룬다는 뜻이다(5.4의 머리).

| 생각(6항) | 조사의 판정 | 판정 | AEOS의 근거와 다른 점 | 요구사항 | task |
|---|---|---|---|---|---|
| **참-1** 기다림에 이유를 붙이고, 어느 event가 어느 기다림을 풀 수 있는가를 규칙으로 두는 것 | 바꿔서 채택 | 갈림 | 기다림을 종류로 가르는 것은 **바꿔서 채택**: 세션 상태가 WAITING_FOR_INPUT·WAITING_FOR_APPROVAL·WAITING_FOR_MODEL·WAITING_FOR_TOOL로 가르고 `RunStatus`가 "무엇을 기다리는가"를 싣는다(ADR-039 결정 7, Runtime 명세). 바꾼 점: 표시 하나에 이유를 붙이는 꼴이 아니라 상태로 가르고, 허락 요청과 입력 요청이 서로 다른 event 종류다(`EventSink`). **어느 event가 어느 기다림을 풀 수 있는가의 규칙은 대응하는 결정 없음**: 세션 상태 모델은 P2-001이 고정한다(Runtime 명세 "P2-001이 고정할 계약" 3). E의 규칙은 동-7–동-16에 있다 | CC-07 | P2-001, P2-012 |
| **참-2** main이 사용자를 기다리는 동안 subagent의 활동이 그 표시를 지우지 못하게 하는 guard | 바꿔서 채택 | 갈림 | **guard의 규칙은 대응하는 결정 없음.** 가까운 것: 장애 표의 "Subagent 응답 정체"가 "provider가 내는 subagent event의 마지막 시각(그 surface가 줄 때만)"을 근거로 하고 주지 않으면 UNSUPPORTED로 둔다(Runtime 명세). actor를 추론으로 정하는 부분은 **채택하지 않는다**: 주지 않는 것은 UNSUPPORTED로 적고 꾸며 내지 않는다(관측 명세. Agent Dashboard 피-2와 같은 근거). payload가 actor의 id를 주는지는 확인된 것이 아니다([요약]으로만 보았다): P2-002가 확인할 것이다. E의 guard와 귀속, `agent_id`에 대한 E의 주석은 동-8, 동-11, 동-21, 동-22에 있다 | CC-07, CC-06 | P2-001, P2-002, P2-012, P3-006 |
| **참-3** `notification_type`으로 사용자가 해야 하는 일인가를 가르는 것(`quota_auto_resume_*` 포함) | 채택(규칙) | 갈림 | provider가 준 구조화된 값을 상태의 근거로 삼는 것은 **채택**이고 같은 쪽의 기존 결정이다(가져온 것이 아니다): 장애 표의 "AI 사용량 제한"은 "provider의 구조화된 오류나 event"로 RATE_LIMITED, "사용자 승인 대기"는 허락 요청 event로 WAITING_FOR_APPROVAL이다(Runtime 명세, 결정 7). **어느 값이 어느 상태에 대응하는지와, CLI가 스스로 하는 재개를 어떻게 나타내는지는 대응하는 결정 없음.** `notification_type`의 값들과 `quota_auto_resume_*`의 뜻은 E의 code와 주석, 그리고 [요약]에서만 보았다: provider가 실제로 그 값을 내는지는 P2-002가 확인할 것이다. **`quota_auto_resume_stale`의 뜻은 E의 주석과 [요약]이 다르게 적는다**(동-37). E가 그 값들을 가르는 방식은 동-14에 있다. 그 값이 RATE_LIMITED 쪽인지 사용자의 입력을 기다리는 쪽인지를 이 문서는 정하지 않는다. 근거가 없는 값은 UNKNOWN이다 | CC-07 | P2-002, P2-012, P3-005 |
| **참-4** `SessionStart`의 `source`가 `compact`일 때 그 갈래가 main을 working으로 올리지도 기다림을 두지도 않는 것(그 갈래의 예외다) | 채택(규칙)(독립 리뷰 5차 뒤에 이름을 고쳤다. 앞의 이름은 "…`compact`면 상태를 바꾸지 않는 것"이었고 조사의 판정은 그 이름에 대한 것이다) | 대응하는 결정 없음 | **대응하는 결정 없음.** `EventSink`의 event 종류에 compaction이 없고, 실행 중의 compaction을 입력 대기로 보지 않는다는 규칙도 없다. event 종류와 세션 상태 모델은 P2-001이 고정한다. `source`의 값은 E의 code와 [요약]으로만 보았다. E의 예외는 그 갈래가 하는 일에 대한 것이다(동-12): 그 event가 session의 상태를 바꾸지 않는다는 뜻으로 읽지 않는다. 그 갈래의 앞에서 끝난 session을 되살리는 공통 처리는 동-15에, 갈래의 뒤의 처리는 동-12에 있다 | CC-07 | P2-001, P2-002, P2-012 |
| **참-5** 끝난 session에 늦게 온 event가 그 session을 되살리는 것 | 바꿔서 채택 | 대응하는 결정 없음 | **대응하는 결정 없음**(끝난 것으로 적힌 세션이 진행의 근거를 다시 보일 때의 규칙에 대해). 가까운 것: event마다 순번이 있다(`EventSink`), 끊김 뒤에는 RECOVERING에서 실제 상태를 맞춰 본다(결정 7), 결과를 모으지 못한 종료는 UNKNOWN이다(장애 표), "서버는 늦은 epoch 이벤트를 효과 없는 기록으로 분리"(Worker 명세: lease가 있는 P3의 것이다). stream이 끊긴 동안과 다시 붙은 뒤의 동작은 P2-001이 정한다("P2-001이 고정할 계약" 4). E가 저장된 상태를 실제에 맞춰 보는 것(동-18: 읽은 범위에서 본 것이다)도 이 줄에서 본다: checkpoint를 남겨 이어 받는 인계에 해당하는 것은 E의 읽은 범위에서 보지 못했다. 되살리는 조건은 동-15에 있다 | CC-07 | P2-001, P2-012, P3-003 |
| **참-6** hook의 전달이 CLI를 막지 않는 것(보내고 잊기) | 바꿔서 채택 | 바꿔서 채택 | 관측 명세 "수집하는 쪽이 멈춰도 실행은 멈추지 않는다"(내보내기는 실행의 길 밖에서 하고, 한정된 buffer가 넘치면 버리고 그 수를 센다: telemetry에 대한 문장이다), ADR-039 결정 8. 이름의 "CLI를 막지 않는다"는 E의 주석의 말이다: 읽은 줄이 보이는 것과 확인하지 않은 것은 동-3에 있다(CLI가 hook의 명령을 기다리는가는 P2-002가 볼 것이다). 바꾼 점: E의 전달하는 두 파일에 없던 것은 동-3에 있고(받는 쪽의 순서와 중복은 동-6에 있다), AEOS는 그것을 둔다. AEOS의 event에는 순번이 있고(`EventSink`), Worker 명세가 "sequence gap replay"와 "오프라인 queue는 서명된 bounded local spool, ACK 후 삭제"를 적는다. hook을 받는 길을 두는가는 참-7의 줄이다 | CC-06, CC-07 | P2-001, P2-013 |
| **참-7** hook 설치 도구의 동작 셋(명령 문자열로 자기 항목을 알아보고 그 항목을 통째로 바꾼다, handler 파일이 없으면 아무 일도 하지 않는다, container 안에서는 거절한다) | 대응하는 결정 없음 → 결정 대기(조사가 붙인 이름은 "hook 설치의 안전 규칙 셋"이었다) | 대응하는 결정 없음 | **대응하는 결정 없음.** Worker가 provider의 hook을 받는 길을 두는 결정이 없고, **그 길을 승인한 것도 없다.** 따로 정할 설계의 질문이고 답이 나는 자리는 이렇다. hook이 그 provider의 공식 surface인지와 무엇을 싣는지는 P2-002(Claude Code)와 P2-003(Codex)이 공식 문서와 실제 CLI로 확인할 것이고 그 전에는 UNVERIFIED다(결정 6). event가 어느 출처에서 `EventSink`로 들어오는가는 P2-001이 고정하는 adapter 계약의 것이다(Runtime 명세 "P2-001이 고정할 계약" 1). 그 길에 걸리는 별도 승인: 검증을 위해 소유자의 실제 CLI 설정에 쓰는 것은 ADR-039 목록 7의 (ㄴ), 실행되는 hook을 장비에 배포하는 것은 목록 8, Managed 실행에서 받은 event의 내용을 장비 밖으로 싣는 것은 목록 15다. **AEOS 밖에서 시작된 세션(Discovered)의 내용에는 승인의 길이 없다**: 그 세션에서 다루는 것은 metadata이고 대화 내용과 transcript는 읽지도 옮기지도 않는다(결정 4, Runtime 명세 "세션 모델"). 목록 6은 그 metadata 가운데 장비 밖으로 나가도 되는 범위에 대한 항목이고 내용에 대한 항목이 아니다. **그 항목들의 backlog 항목(BL-227, BL-077)은 실제 환경에서의 검증에 대한 허락과 승인된 실행 파일의 동기화에 대한 것이고, hook을 받는 길이나 제품이 사용자의 CLI 설정에 hook을 적어 넣는 기능을 승인하는 항목이 아니다.** 지금 닫혀 있는 것은 그대로다: Hook은 목록과 표시까지이고 배포는 DISABLED_BY_POLICY다(결정 5). E의 도구의 동작 셋은 그 길이 정해진 뒤에 볼 것이다. 그대로 안전 규칙으로 읽지 않는다: 그 셋의 한계는 동-2에 있다. Agent Dashboard 피-6과 같은 자리다 | CC-05 | P2-001, P2-002, P2-003, P2-005, P2-015 |
| **참-8** 사용량 중복 제거(key는 provider의 message id, 마지막 기록이 맞다, 한정된 창) | 바꿔서 채택 | 대응하는 결정 없음 | **대응하는 결정 없음**(집계의 방법에 대해. Agent Dashboard 피-3과 같은 자리다). 관측 명세의 수집 항목과 값 구분은 무엇을 모으고 어떻게 표시하는지를 정하고, 같은 응답이 여러 번 실릴 때 어떻게 세는지는 정하지 않는다. E에서 이 중복 제거가 걸리는 값의 출처(동-39의 (1), 동-40)는 가져오지 않는다(피-2): 출처가 달라도 같은 문제가 나는지는 P2-013이 그 출처에서 본다. 그 규칙의 전제는 E의 주석과 test 머리말이 적은 것이고 확인한 것이 아니다(동-40) | CC-06 | P2-001, P2-013 |
| **참-9** 누적 총량을 high-water mark로 두는 것(새 값이 작으면 모자란 만큼을 baseline에 둔다)과, 범위가 다른 writer가 한 bucket에 쓸 때 예전 식이 부푼 사고의 기록 | 바꿔서 채택(조사가 붙인 이름은 "줄어든 총량을 baseline으로 보존하는 것, '한 값에 writer 하나'"였다) | 대응하는 결정 없음 | **대응하는 결정 없음**(누적값이 줄거나 처음으로 돌아갈 때의 처리와, 한 값을 여러 출처가 쓸 때의 규칙에 대해). Agent Dashboard의 5항이 한계로 적은 것(세션을 이어 가면 값이 되돌아간다)과 같은 자리다. E의 식, 예전 식의 사고, 지금도 여럿인 writer, subagent 파일의 scan이 거르는 것과 그 한계는 동-41에 있다. **E는 한 값에 writer를 하나만 두지 않는다**(동-41): 조사의 이름에 있던 "한 값에 writer 하나"는 source가 보이는 것이 아니어서 이름에서 뺐다. **이 문서는 E에서 겹쳐 쓰는 일이 없다고 적지 않는다** | CC-06 | P2-013 |
| **참-10** 가격 bucket(model·speed·geo·tier)과 계산한 비용 | 바꿔서 채택 | 갈림 | **bucket의 차원은 대응하는 결정 없음**: 사용량은 "종류를 값으로 적는 목록"이고(ADR-039 적용 세부 6) 어느 종류와 차원을 두는지는 P2-001이 정한다. 계산한 금액을 계산한 값이라는 표시 없이 내는 부분은 **채택하지 않는다**(E에서 읽은 것과 읽지 않은 것은 동-42에 있다): 계산한 값은 ESTIMATED이고 "token에서 계산한 금액을 구독의 결제 금액으로 보이지 않는다"(결정 6, 관측 명세, UI 명세). Trizano 피-4, Agent Dashboard 피-5와 같은 종류다. 가격을 곱하는 code는 조사가 읽은 것이고 작성 agent는 한 곳만 다시 보았다(동-42) | CC-06, CC-08 | P2-001, P2-013, P3-002 |
| **참-11** 오류는 끝에 남아 있을 때만 오류로 두는 것과, 같은 오류의 기록을 요약 문장마다 하나만 남기는 것(되풀이를 세지 않는다) | 채택(규칙)(조사가 붙인 이름은 "…같은 오류는 내용으로 한 번만 세는 것"이었다) | 갈림 | 섞여 있던 것을 갈라 적는다. (1) **지나간 오류가 상태를 붙잡지 않는다는 규칙은 대응하는 결정 없음**(FAILED는 "오류로 끝났다"이고, 끝나지 않은 run의 지나간 오류를 어떻게 두는지는 적혀 있지 않다). 그것을 transcript의 끝으로 아는 방법(동-27)은 피-3이다. (2) 같은 오류의 기록을 하나로 줄이고 되풀이를 세지 않는 것은 **채택하지 않는다**: 장애 표의 "반복적인 오류 및 재시도"는 "같은 분류의 오류가 되풀이된 횟수"를 근거로 세션의 경고를 낸다(Runtime 명세). AEOS는 되풀이를 **센다**. E처럼 기록을 하나로 줄이면 그 횟수가 남지 않는다(동-28). 묶는 단위도 다르다: 요약 문장이 아니라 분류다("문구가 아니라 분류"). (3) 이 줄에 넣지 않는 것 둘. 같은 알림을 되풀이해 내지 않는 것은 참-15의 줄이다(관측 명세 "Alerts dedup"). E의 수집기가 파일 읽기를 다시 해 보는 한도(동-36의 (3))는 provider의 오류를 세는 것이 아니어서 장애 표의 그 줄에 대응하지 않는다: 그 줄의 "재시도의 한도는 P3"은 실행을 다시 시도하는 한도다 | CC-07 | P2-012, P3-005 |
| **참-12** working인데 오래 조용할 때의 판정에서 빼는 조건 | 바꿔서 채택 | 갈림 | 빼는 조건은 **바꿔서 채택**: SUSPECTED_STALL은 "process는 살아 있는데 진행의 근거가 오래 없고, 기다리는 상태로도 설명되지 않는다"이고, tool이 도는 동안은 WAITING_FOR_TOOL이 먼저다(Runtime 명세의 상태 표와 장애 표). 바꾼 점: 진행의 근거는 구조화된 event, tool의 시작과 끝, 출력이 있었던 마지막 시각이고 transcript 파일의 변화가 아니다. 조용한 시간으로 상태를 입력 대기로 바꿔 적는 부분은 **채택하지 않는다**: 정체의 추정은 SUSPECTED_STALL로 표시하고 알릴 뿐이다(결정 7). **얼마를 "오래"로 볼지는 대응하는 결정 없음**(E가 쓰는 값과 빼는 조건은 동-30에 있다) | CC-07 | P2-012, P3-005 |
| **참-13** probe의 세 값("알 수 없으면 아무것도 바꾸지 않는다")과, process 목록으로 생존을 판정하는 방법 | 채택(원칙) / 채택하지 않음(방법) | 갈림 | 세 값은 **채택**이고 같은 쪽의 기존 결정이다(가져온 것이 아니다): `RunStatus`의 생존은 예·아니오·모름이고, UNKNOWN은 "끝난 것으로도 도는 것으로도 치지 않는다"(Runtime 명세). process 목록을 뒤져 CLI를 찾는 방법은 **채택하지 않는다**: Discovered 세션은 "provider가 공식으로 지원하는 목록 조회 수단으로만" 찾고(결정 4), Managed 세션의 process는 Worker가 띄운 것이어서 OS Adapter의 process tree로 안다(Worker 명세). 사용자의 PC에서 process 목록을 읽는가는 별도 승인이고 아직 승인되지 않았다(목록 3). E의 probe의 값과 probe 둘의 차이는 동-34에, 그것으로 session을 닫는 갈래는 동-31에 있다: 원칙이 한 구현의 code 안에서도 고르게 적혀 있지 않은 예다 | CC-07, CC-03, XP-02 | P2-006, P2-008, P2-012 |
| **참-14** 종료의 유실을 watchdog이 닫고 "만들어 낸 종료"로 남기는 것, 잘못 닫으면 다음 event가 되살리는 것 | 바꿔서 채택 | 갈림 | 추정으로 세션의 기록을 끝난 것으로 닫는 부분은 **채택하지 않는다**: 모르는 동안은 DISCONNECTED나 UNKNOWN이고 UNKNOWN은 끝난 것으로 치지 않는다. Managed 세션의 종료는 Worker가 그 process에서 직접 안다(Runtime 명세, 결정 7). **만들어 낸 기록과 받은 event를 구별해 남기는 것은 대응하는 결정 없음.** 되살리는 것은 참-5의 줄이다. E의 liveness reap(동-31)이 dashboard가 뜬 직후에 다르게 도는 것(동-18)은 다시 뜰 때 맞춰 보는 규칙으로서 P3-003이 볼 자리다. 닫힌 session이 다시 active가 되는 조건은 동-35에 있다 | CC-07 | P2-012, P3-003, P3-005 |
| **참-15** 알림 규칙과 범위별 cooldown, 수집의 길 밖에서 하는 평가 | 바꿔서 채택 | 갈림 | 알림이 기본 조치라는 것, 알림의 중복을 줄이는 것, 수집을 늦추지 않는 것은 **채택**이고 같은 쪽의 기존 결정이다(가져온 것이 아니다): watchdog의 "조치의 기본은 알림"(Runtime 명세 "P2와 P3의 경계"), "Alerts dedup"과 "수집하는 쪽이 멈춰도 실행은 멈추지 않는다"(관측 명세). **사용자가 알림 규칙을 만드는 화면과 webhook으로 내보내는 것은 대응하는 결정 없음**: 요구사항에 없고, 밖으로 보내는 것은 외부 전송이다(AGENTS.md: 승인 없이 하지 않는다). E의 규칙에서 P3-005가 볼 것(무엇을 세는가, 어느 시각을 쓰는가)은 동-20, 동-32, 동-36에 있다. E에서 읽은 것과 읽지 않은 것(규칙을 만드는 route와 화면, webhook으로 보내는 module)은 동-32에 있다 | CC-07, CC-06 | P3-005 |
| **참-16** frame은 신호이고 자료는 다시 읽는 것, 화면이 짧은 창으로 묶어 다시 읽는 것 | 이미 있음 + 채택(묶음) | 갈림 | 앞의 것은 **채택**이고 같은 쪽의 기존 구현과 결정이다(가져온 것이 아니다): "event는 알림이다. 놓쳐도 상태는 API에 있다"(`api/CONTRACTS.md`). AEOS의 event에는 순번과 이어 받기가 있다. E의 frame과 화면이 다시 읽는 방식에서 읽은 것은 동-43에 있다. **화면이 몰려온 event를 묶어 다시 읽는 간격은 대응하는 결정 없음**(Overseer 참-4의 debounce, Paseo 참-6과 같은 자리다) | CC-08 | P2-014 |
| **참-17** agent의 tree, session의 drill-down, Kanban(Sessions board의 waiting 열은 기다림 표시에서 만든다) | 바꿔서 채택(조사가 붙인 이름은 "…agent별 Kanban"이었다) | 갈림 | tree와 drill-down은 **바꿔서 채택**: 탐색은 장비 → Agent → 세션 → Task → Trace이고 `/agents`, `/sessions`, `/runs/:id`가 그 자리다(UI 명세). 바꾼 점: Agent는 P3의 entity이고 P2는 장비 → 세션 → run까지다. 귀속은 provider가 준 id로만 한다(참-2). 그 프로젝트의 화면을 본뜨지 않는다(UI 명세 "UI original design"). **Kanban 꼴의 화면은 대응하는 결정 없음**: UI 명세의 화면 열아홉과 하위 요구사항에 그 꼴이 없다. 새 화면이어서 backlog의 후보다(ADR-039 "Reference E의 추가" 5). E의 tree와 drill-down은 동-19에, 두 board가 기다림의 열을 만드는 방식의 차이는 동-47에 있다(조사의 이름을 고친 까닭이다) | CC-08, CC-03 | P2-014, P3-008, P3-006 |
| **참-18** 분석 화면(tool의 흐름, model의 위임, 오류의 전파, subagent의 효과, compaction의 영향, 동시 실행, 협업 network) | 대응하는 결정 없음 | 대응하는 결정 없음 | **대응하는 결정 없음.** 하위 요구사항과 UI 명세의 화면 열아홉에 없다. 가장 가까운 자리는 Observability의 독립 화면(P6)이다. E의 집계가 무엇을 읽고 무엇을 내는지는 동-44에, 그 집계가 읽는 table에 쓰는 길과 값이 오는 곳은 동-39에, workflow의 수집에서 읽은 것은 동-25에 있다. **이 문서는 그 집계의 값을 통틀어 (b)에서 온다고 적지 않는다**(동-39, 동-44). 새 제품 요구사항이어서 소유자의 결정이 먼저다(ADR-036): 이 문서는 그것을 요구사항이나 task로 만들지 않는다 | — | P6-004 |
| **피-1** 모르는 `Notification`을 message 문장의 정규식으로 판정하는 것 | 채택하지 않음 | 채택하지 않음 | 글자를 읽어 상태를 짐작하지 않는다(Runtime 명세 "terminal의 글자를 읽어 상태를 짐작하지 않는다", 오류는 "문구가 아니라 분류"). 그 문장들은 terminal의 글자와 오류의 문구에 대한 것이다: hook이 준 message의 문장에 대는 것은 작성자의 읽기(유추)다. 근거가 없으면 UNKNOWN이다. 지시 35 §4 "Terminal 출력 문자열만으로 실행 상태 확정 금지". Agent Dashboard 피-4와 같은 종류다. E의 그 판정은 동-14에 있다 | CC-07 | P2-012 |
| **피-2** transcript에서 token 사용량을 읽는 것 | 채택하지 않음 | 채택하지 않음 | 지시 35 §4 "CLI 내부 비공개 데이터 및 세션 파일 직접 분석 금지". Runtime 명세 "terminal의 글자나 CLI의 파일에서 상태를 짐작하지 않는다", 연속성 명세 "Secrets and raw native session excluded". ADR-039 결정 4("CLI가 자기 용도로 두는 세션 파일이나 credential 파일을 읽어서 찾지 않는다")는 세션을 찾는 것에 대한 문장이다: 사용량을 읽는 것에 대는 것은 작성자의 읽기(유추)다. 사용량은 provider와 surface가 주는 범위에서 모으고 주지 않으면 UNSUPPORTED다(관측 명세). E의 그 길은 동-39의 (1)과 동-40에 있다 | CC-06, CC-03 | P2-013 |
| **피-3** transcript를 다시 읽어 오류와 취소를 아는 watchdog | 채택하지 않음 | 채택하지 않음 | 피-2와 같은 규칙이다. 진행과 오류의 근거는 구조화된 event다(Runtime 명세 "생존과 진행, 정체"). 같은 사실을 주는 공식 hook이 있는지는 [요약]으로만 보았다: P2-002가 확인할 것이다. E의 그 감지는 동-26, 동-27, 동-29에 있다 | CC-07 | P2-002, P2-012 |
| **피-4** subagent의 JSONL, workflow journal, Codex의 rollout·session 색인 파일·상태 DB·process 목록, Cursor의 상태 DB를 읽는 것 | 채택하지 않음(조사가 붙인 이름에는 색인 파일과 process 목록이 없었다) | 채택하지 않음 | 피-2와 같은 규칙이다. Trizano 피-3, Paseo 피-7의 기록 파일 읽기와 같은 종류다. **Codex의 hook payload에서 event를 만드는 부분(동-48)은 이 줄이 아니다**: (b)가 아니다. **그 처리가 hook으로 닫혀 있는 것은 아니다**: 같은 session의 파일을 찾는 것, 제목, 수명을 맞추는 것(동-49, 동-50, 동-51)은 이 줄이다. hook을 받는 길을 두는가는 참-7과 같은 질문이고, Codex의 hook이 공식 surface인지와 무엇을 싣는지는 P2-003이 확인할 것이다. task의 진행을 transcript에서 뽑는 것(동-24)도 이 줄과 같은 종류다. 이름에 든 것마다 읽은 줄이 어디까지인가는 그 항에 있다: subagent의 JSONL은 동-23, workflow journal은 동-25, Cursor의 상태 DB는 동-52(E의 머리말에서 읽은 것이다) | CC-03 | P2-002, P2-003 |
| **피-5** hook payload 전체와 prompt의 앞부분을 저장하는 것 | 채택하지 않음 | 채택하지 않음 | 민감한 prompt의 원문을 telemetry로 모으지 않는다. 장비 밖으로 싣는 것은 기본으로 metadata뿐이고 tool의 인자와 출력, 입력 요청의 본문은 내용이다(ADR-039 결정 8과 목록 15, 관측 명세 "모으지 않는 것", Runtime 명세 `EventSink`). 지시 35 §4 "전체 대화 및 민감한 Prompt의 기본 수집 금지". E가 저장하는 것은 동-5에 있다 | CC-06 | P2-001, P2-013 |
| **피-6** 사용자·역할·장비의 신원 없이 공유 token으로 막는 접근 통제(기본은 token 없이 loopback), 그 token이나 SSH로 하는 원격 수집 | 채택하지 않음(조사가 붙인 이름은 "인증이 없는 기본값, 공유 token 하나로 하는 원격 수집"이었다) | 채택하지 않음 | E에 인증이 없는 것이 아니다: 있는 것은 동-58에, 자료가 들어오는 네 경우와 받은 것이 놓이는 곳은 동-59–동-62에 있다(5.5 "권한과 범위"). transcript를 다른 기계로 옮겨 놓는 것은 그 자체로도 가져오지 않는다: 피-2, 피-4와 같은 규칙이다. 가져오지 않는 까닭은 AEOS의 신원과 권한의 구조가 다르고 그것을 바꾸지 않기 때문이다: Worker의 신원은 장비마다의 mTLS 인증서다(ADR-011, ADR-013). 제어 요청은 Control Plane의 인증, 권한, 정책, 감사의 절차를 거친다(ADR-039 요구사항 9가 그 문장이고, 결정 3이 그것을 받는다). 제품은 SSH를 쓰지 않는다(Runtime 명세의 장애 표). Agent Dashboard 피-7과 같은 근거다 | CC-01, CC-08 | P2-012 |
| **피-7** CLI를 `-p`와 stream-json으로 띄우는 기능과 느슨한 기본 권한 mode | 채택하지 않음(새것 없음) | 채택하지 않음 | `-p`는 기본으로 꺼져 있다(AGENTS.md, [CLI capability matrix](../CLI_CAPABILITY_MATRIX.md)). 사람 없는 실행은 소유자가 그 provider에 대해 ADR-020 C2에 답하기 전에는 DISABLED_BY_POLICY다(결정 5). `RunSpec`의 권한 mode는 보안 명세의 approval policy 안의 값뿐이다(Runtime 명세): E의 기본 mode와 허용 목록은 동-45에 있다(동-45가 적는 기본 mode의 값과 허용 목록의 값이 CLI에서 무엇을 뜻하는지는 확인하지 않았다). 실행에 쓸 surface는 P2-002–P2-004가 공식 문서와 실제 CLI로 확인할 것이고, 확인 전에는 UNVERIFIED다(결정 6) | CC-04, CC-02 | P2-002 |

수: 생각 25개 가운데 채택 0, 바꿔서 채택 1, 채택하지 않음 7, 대응하는 결정 없음 6, 갈림 11. 독립 리뷰 1차, 2차, 3차, 4차, 5차 뒤에 줄마다 다시 셌고 수는 같다. 대응하는 결정 없음: 참-4, 참-5, 참-7, 참-8, 참-9, 참-18. 갈림(일부에 대응하는 결정이 없다) 열: 참-1, 참-2, 참-3, 참-10, 참-11, 참-12, 참-14, 참-15, 참-16, 참-17. 갈림(대응하는 결정이 없는 부분은 없고 채택하지 않는 부분이 있다) 하나: 참-13. 참-12는 1차 리뷰 전에는 뒤의 묶음에 있었다: 임계가 정해져 있지 않다는 것이 그 줄에 적혀 있었으므로 앞의 묶음으로 옮겼다. 조사의 판정으로 세면 채택 4(참-3, 참-4, 참-11, 참-13의 원칙), 바꿔서 채택 11, 채택하지 않음 7, 대응하는 결정 없음 2(참-7, 참-18)이고 참-16은 "이미 있음 + 채택(묶음)"이다: 참-13은 한 줄에 둘이 적혀 있어 채택 쪽에 한 번 셌다.

조사의 판정에 없던 "Node·SQLite·express의 stack을 가져오지 않는다"는 생각의 줄이 아니어서 표에 없다. 근거는 ADR-039 결정 2(runtime 의존성으로 들이지 않는다)와 지시 35 §4 "Reference E의 구현 언어나 Database, Framework를 그대로 도입하지 않는다"다.

### 5.9 관련 AEOS ADR, Requirement ID, Task ID

- ADR: ADR-039(결정 2–8, "별도 승인으로 남는 것" 3·6·7·8·15, "Reference 기반 구현 정책", "Reference E의 추가"), 그리고 위 표가 든 기존 ADR(ADR-011, ADR-013, ADR-020, ADR-036).
- Requirement ID(PRD "하위 요구사항"): CC-01, CC-02, CC-03, CC-04, CC-05, CC-06, CC-07, CC-08, XP-02. 새 id는 만들지 않았다.
- **관련 task** — 그 task가 시작할 때 [ADR-039](../adr/ADR-039.md) "Reference 기반 구현 정책"의 절차를 한다: 이 문서가 같은 commit에서 다룬 범위는 인용해 다시 쓰고, 바뀌었거나 부족한 부분만 더 분석한다. **다시 쓸 수 있는 것은 5.2가 읽었다고 적은 범위의 서술뿐이다**: 그 밖의 범위에 기대는 것은 그 task가 읽는다. 5.4와 5.5가 "여기서 더 분석하지 않았다"고 적은 것(5.7의 목록)에는 다시 쓸 서술이 없다: 그 task가 읽는다. 오른쪽 열은 위 표의 줄이다. 이 표는 6항의 생각에서 뽑은 출발점의 색인이고 전부가 아니다: 여기에 없는 task도 그 절 1항의 두 경우에 들면 같은 일을 한다.

| task | 다시 볼 생각(위 표의 줄) |
|---|---|
| P2-001 | 참-1, 참-2, 참-4, 참-5, 참-6, 참-7, 참-8, 참-10, 피-5 |
| P2-002 | 5.4 (자)의 표 전체(원문과 실제 CLI로 확인할 것이다), 참-2, 참-3, 참-4, 참-7, 피-3, 피-4, 피-7. E의 주석이 `SubagentStop`의 payload에 있다고 적은 `agent_id`가 실제로 오는지도 본다(동-11) |
| P2-003 | 참-7, 피-4, 5.4 (자)의 Codex 문단(동-63, 동-48–동-51. E의 Codex용 설치 도구의 hook 종류의 이름 여섯을 든 상수와 그것으로 설치된 상태를 확인하는 줄(동-63: 그 목록을 hooks 파일에 적는 code는 읽지 않았다), 그리고 payload에서 event를 만드는 처리(동-48)는 단서다: 공식 surface인지는 확인되지 않았다. 파일과 process 목록에 기대는 부분(동-49–동-51)은 피-4다. hook으로 만든 행이 rollout이 생긴 뒤에 어떻게 되는가는 이 문서가 분석하지 않았다: 이 task가 읽는다) |
| P2-005 | 참-7 |
| P2-006 | 참-13 |
| P2-008 | 참-13(E의 probe가 쓸 수 없음을 돌려주는 경우: 동-34, 동-55) |
| P2-012 | 참-1, 참-2, 참-3, 참-4, 참-5, 참-11, 참-12, 참-13, 참-14, 피-1, 피-3, 피-6. watchdog의 대상이 session의 소유에 따라 갈리는 방식은 이 문서가 분석하지 않았다(5.4 (라)): 이 task가 읽는다 |
| P2-013 | 참-6, 참-8, 참-9, 참-10, 피-2, 피-5 |
| P2-014 | 참-16, 참-17 |
| P2-015 | 참-7(hook 목록의 표시까지: 결정 5). E의 설정 화면과 그 server 쪽은 읽지 않았다(5.7) |
| P3-002 | 참-10 |
| P3-003 | 참-5, 참-14. E의 읽은 범위에서 본 것은 저장된 상태를 실제에 맞춰 보는 것(동-18)과 늦게 온 event의 처리(동-15)다. **checkpoint를 남기고 다른 Worker가 이어 받는 인계에 해당하는 것은 E의 읽은 범위에서 보지 못했다**: 그 부분에 대해서는 A–D의 표가 그대로다 |
| P3-005 | 참-3, 참-11, 참-12, 참-14, 참-15. E의 읽은 범위에서 복구(다시 시작, 다시 맡기기)에 해당하는 것은 보지 못했다 |
| P3-006 | 참-2, 참-17. E의 읽은 범위에서 본 것은 한 CLI 안의 subagent 관측이다: 서로 다른 provider의 협업에 해당하는 것은 보지 못했다 |
| P3-008 | 참-17 |
| P6-004 | 참-18(요구사항 밖이다. 가장 가까운 자리로만 적는다) |

**지시 35 §5가 든 task 가운데 이 표에 없는 것은 P2-004 하나다.** 지금의 분석은 E에서 Google 계열 CLI에 대응하는 구현을 찾지 못했다(5.4 (자): server와 scripts의 source를 그 이름으로 검색한 범위에서다). 이것은 분석한 범위의 기록이고 그 task가 할 일을 미리 정하지 않는다: P2-004는 시작할 때 스스로 확인하고([ADR-039](../adr/ADR-039.md) "Reference 기반 구현 정책" 1항의 (ㄴ)), 찾았는지와 그 근거를 task의 증거에 한 줄로 적는다(그 절의 4항). **P3-003**은 1차 리뷰 전에는 "E에 대응하는 구현이 없다"고 적었던 task다: 다시 뜰 때 맞춰 보는 것과 늦게 온 event의 처리가 E에 있어서 표에 넣었고, 인계에 해당하는 것을 보지 못했다는 것은 그 줄에 적었다. 지시 35 §5의 열두 id는 모두 [task catalog](../TASK_CATALOG.md)에 있다: 번호는 같고 이름은 catalog의 것이 기준이다. 지시가 "P4 이후"로 든 일곱 항목에는 그 이름의 task가 catalog에 없다: 가장 가까운 것은 P4-000·P5-001의 넓힌 구절과 P6-004이고, 이 문서는 그것들을 task로 만들지 않는다.

---

## 부록: 이번 재확인에서 앞선 조사와 달랐던 곳

A–D의 것이다(소유자 지시 32의 보완). E의 조사는 한 번이어서 여기에 줄이 없다.

1. **Agent Dashboard의 agent 상태 값.** 앞선 조사 D3의 "`agents(… status active|closed …)`"는 `backend/app/models.py`의 주석을 옮긴 것인데, `backend/app/main.py`의 `stop_agent`는 `stopped`도 쓴다(그리고 `closed`와 `stopped`를 함께 "이미 멈춤"으로 본다). 값은 셋이다.
2. **Overseer의 근거 위치 일부.** 앞선 조사가 근거로 적은 `internal/hub/conns.go`는 그때 열었다는 기록이 없어 이번에 열었고 서술과 일치했다. `agent_catalog.go`, `agent_updates.go`, `ext_skills.go`, `terminal_unix.go`, `ports_*.go`, `internal/top`, `hub/chat*.go`는 지금도 연 기록이 없다(1.7).
3. **Paseo의 "21 built-ins".** `plugins/` 아래 디렉터리가 21개인 것은 맞다. 그것들이 모두 기본 내장으로 등록되는지는 확인하지 못했다(3.7).
4. 그 밖에 이번에 다시 본 곳(Overseer의 backoff·debounce·출력 상한·재개 fallback, Trizano의 event 보관 한도·backoff·heartbeat·proxy 금지 목록·두 번째 응답 거절·idle 시간, Paseo의 method 이름과 relay protocol 이름, Agent Dashboard의 정지 절차)은 앞선 조사의 서술과 일치했다.


## 8–9항의 수

| | 생각 | 채택 | 바꿔서 채택 | 채택하지 않음 | 대응하는 결정 없음 | 갈림 |
|---|---|---|---|---|---|---|
| Overseer | 20 | 4 | 2 | 8 | 3 | 3 |
| Trizano | 21 | 3 | 4 | 8 | 4 | 2 |
| Paseo | 20 | 3 | 3 | 8 | 5 | 1 |
| Agent Dashboard | 19 | 3 | 1 | 7 | 7 | 1 |
| Claude Code Agent Monitor | 25 | 0 | 1 | 7 | 6 | 11 |
| 합 | 105 | 13 | 11 | 38 | 25 | 18 |

"대응하는 결정 없음"과 "갈림"의 줄은 그 기능을 구현하는 task가 시작할 때 ADR-039 "Reference 기반 구현 정책"의 절차(3–5단계)에서 다시 본다. **그 task의 설계로 정하는 것은 그 결정이 그 task의 몫인 줄뿐이다**(AGENTS.md "운영 방식"의 자율 진행이 든 범위). 줄의 대상이 소유자의 결정이나 별도 승인에 걸린 것이면 그 결정이나 승인 뒤에 정한다: 그 줄이 든 ADR-039 목록의 번호나 규칙이 그것을 말한다(지금의 표에서는 Overseer 참-12의 서명·channel·배포·rollout과 피-3, Trizano 참-9의 배포와 rollout, 피-7의 실제 설정에 쓰는 부분, Paseo 참-8과 참-11, Agent Dashboard 참-4와 참-7). 다른 Phase의 일로 적힌 것(Overseer 참-7의 임계에 따른 조치: P3)은 그 Phase의 task가 정한다. task가 적히지 않은 줄(Overseer 참-10, Paseo 참-11, Paseo 피-8)은 어느 task의 일로도 잡혀 있지 않고, 이 문서는 그것을 task로 만들지 않는다. 이 문서가 그 답을 미리 정하지 않는다.

Claude Code Agent Monitor의 줄(2026-12-24, 지시 35로 더했다)에도 같은 규칙이다. 그 줄의 수는 5.8의 "판정" 열로 센 것이고 "조사의 판정" 열은 세지 않았다. 독립 리뷰 1차 뒤에 5.8을 고치고 줄마다 다시 셌다: 수는 같다(참-11은 갈림 그대로이고 그 안의 내용이 달라졌다). 2차 뒤에도 다시 셌고 수와 판정의 낱말은 같다(피-4는 채택하지 않음 그대로이고 그 줄이 가르는 자리가 달라졌다). 3차 뒤에도 같다: 5.4와 5.5를 다시 적었고 판정의 낱말은 건드리지 않았다. 4차 뒤에도 같다: 열 줄의 근거에서 E에 대한 말을 읽은 줄이 보이는 만큼으로 맞췄고 판정의 낱말은 건드리지 않았다. 갈림이 많은 것은 조사의 한 줄이 규칙과 그 방법을 함께 담고 있어서다. 대상이 소유자의 결정이나 별도 승인에 걸린 줄: 참-7(Worker가 hook을 받는 길은 정해진 것도 승인된 것도 없는 설계의 질문이다. 그 길에 걸리는 별도 승인은 ADR-039 목록 7·8·15이고, 그 가운데 어느 것도 그 길 자체를 승인하는 항목이 아니다. 목록 6은 Discovered 세션의 metadata에 대한 항목이고 그 세션의 내용에는 승인의 길이 없다: 5.8의 그 줄), 참-13의 process 목록 읽기(목록 3), 참-15의 사용자가 만드는 알림 규칙과 webhook, 참-17의 Kanban 꼴의 화면, 참-18의 분석 화면(셋 다 새 제품 요구사항이어서 ADR-036대로 소유자의 결정이 먼저다). 참-2·참-3·참-4와 피-3이 기대는 공식 hook의 field는 [요약]으로만 보았다: P2-002가 확인한 뒤에야 그 줄들을 설계의 근거로 쓴다.

## 옮기면서 바꾼 것

조사 agent의 기록을 이 저장소에 넣으면서 다음을 바꿨다. 그 밖의 내용, 읽은 범위, ◇와 [문서 주장]의 표시, "확인하지 못한 것"은 그대로다.

- 기록의 "나"를 "조사 agent"로 바꿨다.
- 기록 머리의 "읽는 법"을 이 문서의 머리로 다시 적고, 앞선 조사의 작업 기록이 이 저장소에 없다는 것을 더했다.
- 6항의 줄에 번호(참-n, 피-n)를 붙였다: 8항이 가리키기 위해서다.
- 그 프로젝트들의 글자 그대로의 문구를 설명으로 바꿨다: 오류 문구 둘(Overseer), binary frame의 꼴을 적은 표기(Overseer), 환경 변수에 넣는 값의 표기(Agent Dashboard), 화면의 글 둘(Agent Dashboard). 식별자는 남겼다.
- loopback 주소의 숫자 표기 둘을 "loopback 주소"로 바꿨다(이 저장소는 주소의 숫자를 적지 않는다).
- 8항, 9항, "한눈에", "판정의 뜻", "8–9항의 수", 이 절은 조사 agent의 기록에 없던 것이고 작성 agent가 더했다.
- 3차 독립 리뷰 뒤(2026-12-24)에 "읽는 법"의 표시 없는 문장의 뜻을 읽은 깊이에 맞게 고쳐 적었다(기록의 글은 "표시가 없는 문장은 code에서 본 것이다"였다). 본문을 읽지 않은 함수의 동작을 적은 문장 다섯(1.4 (다), 2.4 (다)·(라)·(사), 4.4 (나))과 그것을 가리키는 2.6·2.8의 피-4 줄에 표시를 붙였다. Reference 저장소를 다시 열지 않았다: 조사 agent의 기록이 적은 깊이(2항)와 7항에만 대었다. 서술 자체는 고치지 않았다.

**Reference E(5절)를 옮기면서 바꾼 것**(2026-12-24, OPS-015). 조사 agent의 기록(이 task의 증거가 그 읽은 깊이의 표와 확인하지 못한 것의 목록을 함께 싣는다)을 5절로 넣으면서 다음을 바꿨다. 처음 넣을 때는 그 밖의 내용, 읽은 범위, (a)·(b)의 표시, "확인하지 못한 것"을 그대로 두었다. 독립 리뷰 1차 뒤에 고친 것은 이 목록의 아래에 따로 적는다.

- 기록의 "나"를 "조사 agent"로 바꿨다.
- 기록의 항 열을 이 문서의 아홉 항에 맞췄다: 기록의 "영역별: E가 실제로 하는 것"과 "공식 지원 대조"가 5.4, "열 관점"의 표가 5.5(줄글로 풀었다), "AEOS와의 비교"의 표가 5.6과 5.8, "Task ID의 대응"이 5.9다. 기록의 "보고 일곱 항목"(지시 35 §8의 보고)은 옮기지 않았다: 이 task의 증거에 있다.
- 기록의 기술 스물다섯에 번호(참-1–참-18, 피-1–피-7)를 붙였다: 조사가 "채택하지 않음"으로 적은 일곱이 피-n이고, 한 줄에 원칙과 방법의 판정을 함께 적은 줄(참-13)은 한 줄 그대로 두었다. 기록의 번호와의 대응은 이 task의 증거에 있다.
- 기록의 "판정"은 5.8의 "조사의 판정" 열에 그대로 두고, 이 문서의 "판정의 뜻"에 따른 판정을 작성 agent가 따로 적었다. 기록의 "A–D가 이미 준 것" 열은 "AEOS의 근거와 다른 점" 열 안에서 1–4절의 줄을 가리키는 말로 옮겼다.
- 공식 hook 문서와의 대조에 [요약]의 표시를 붙이고, 그것이 확인된 것이 아니라는 문장을 5.4 (자), 5.7, 5.8에 적었다. 기록도 같은 한계를 적었다: 표시와 자리는 작성 agent가 더했다.
- 그 프로젝트의 글자 그대로의 문구를 설명으로 바꿨다: 주석의 짧은 인용 둘, CI job의 이름 하나, 값의 이름에 붙은 말 하나. 식별자는 남겼다. source code, test의 본문, 화면의 글과 asset은 옮기지 않았다.
- process를 찾는 데 쓰는 OS 명령과 경로의 표기를 "process 목록"과 "process별 작업 directory 조회"로 바꿨다.
- 5.3의 `broadcast`의 줄 번호와 `token-usage.js`의 세 식별자의 줄 번호는 기록에 없거나 묶여 있던 것을 작성 agent가 그 commit의 clone에서 확인해 적었다(읽기만 했다). 그 밖에 작성 agent가 clone에서 한 것은 인용한 `파일:줄`이 그 commit에 있는 파일이고 줄이 파일의 길이 안인지의 대조와, 5.3의 식별자가 적힌 줄에 있는지의 대조뿐이다: 기록의 서술을 다시 읽어 확인한 것이 아니다(처음 넣을 때의 것이다. 그 뒤에 다시 읽은 것은 아래).
- 5.5의 "A–D와 다른 점", 5.8의 "판정" 열과 수, 5.9는 조사 agent의 기록에 없던 것이고 작성 agent가 더했다(5.5의 그 항은 기록의 보고에서 옮겼다).

**독립 리뷰 1차 뒤에 5절을 고친 것**(2026-12-24, OPS-015). 두 독립 reviewer가 5절의 서술 가운데 source가 받치지 않는 것을 찾았다. 까닭은 하나다: 조사 기록은 여러 파일을 일부만 읽은 것인데, 옮긴 문장이 읽은 줄이 허락하는 것보다 단정적이거나 넓었다. 그래서 찾은 문장만 고치지 않았다. 작성 agent가 5.8의 판정, 차이 분석 6절, ADR-039 "Reference E의 추가"가 기대는 문장마다 같은 commit의 clone에서 인용한 자리를 함수나 주석 블록 단위로 다시 읽었고(주석과 code가 다를 수 있는 곳은 code를 읽었다), 리뷰가 든 파일을 더 읽었다. 읽기만 했고 아무것도 실행하지 않았다. 문장마다 다시 읽은 줄과 그 결과는 이 task의 증거의 "문장 재확인 표"에 있다. **그 뒤로 5.2–5.7은 조사 기록 그대로가 아니다.**

- 5.2: 표를 "조사 agent가 읽은 것"과 "작성 agent가 다시 읽은 것"으로 갈랐다. 조사의 열은 기록 그대로다.
- 5.3: 설치 도구, 전달, 총량, agent 목록의 줄을 고치고, Codex의 hook 처리, 수집기의 재시도 한도, 다시 뜰 때의 정리, task 진행, workflow 수집의 줄을 더했다. 식별자의 줄 번호를 선언의 줄로 맞췄다.
- 5.4에서 고친 서술: 설치 도구가 자기 항목을 알아보고 바꾸는 방식과 container의 예외, 내보내기의 시점("쓴 뒤에 한 번"은 갈래의 규칙이다. 2차 뒤에 길마다 다시 적었다: 아래), `SubagentStop`에서 맞는 것이 없을 때 고르는 것, 마지막 활동과 관리용 시각의 구분, liveness의 "조용함"을 재는 것과 뜬 직후의 예외와 probe 둘의 차이, 같은 오류의 기록(하나만 남기고 세지 않는다)과 수집기의 재시도 한도의 구분, 총량의 식(high-water mark)과 약 11배의 사고가 예전 식의 것이라는 것과 writer가 여럿이라는 것, 중복 제거의 창의 크기, 다시 붙을 때의 화면, tool의 실행 시간(읽은 범위에 없다), Kanban의 두 board, 프로젝트 filter, 반응형, 동시 실행의 기본 한도, 권한 mode의 허용 목록, Codex의 길 둘(2차 뒤에 값이 오는 곳 넷으로 다시 갈랐다: 아래).
- 5.4에 더한 서술: dashboard가 다시 뜰 때 맞춰 보는 것 셋((나)), task 진행과 workflow 수집((다)), 사용량 한도와 OpenTelemetry의 검색을 다시 한 것.
- 5.5: "단일 thread"를 고쳤고(worker thread가 있다), "event는 붙이기 전용이 아니다"와 접근 통제의 서술(network 노출의 기본값, 공유 token 셋, 원격 수집의 길 둘)을 source대로 적었다. test의 수(파일 122와 helper directory 하나)와 issue 번호가 있는 자리를 고쳤다.
- provider의 동작을 단정하던 문장을 "E의 주석은 …라고 적는다", "E의 code는 …를 읽는다"의 꼴로 고치고, P2-002–P2-004의 확인을 끝난 일처럼 적은 문장을 앞으로 할 일로 고쳤다.
- 주석과 code가 다른 자리 다섯을 찾아 둘 다 적었다(5.5 "정합성"). (3차 뒤에 그 다섯 문장은 판정이 기대지 않아 뺐다: 지금의 5.5에 그 목록이 없고, 5.7이 그렇게 적는다.)
- 5.6과 5.8: 생각 여섯의 이름(참-7, 참-9, 참-11, 참-17, 피-4, 피-6)과 줄 열의 근거를 고쳤다. 참-11의 갈림의 내용이 달라졌고(되풀이를 세지 않는 것은 채택하지 않는다), 참-12를 "일부에 대응하는 결정이 없다"의 묶음으로 옮겼다. 판정 열의 낱말과 수는 달라지지 않았다. task 열에 P3-003(참-5, 참-14)과 P2-001·P2-002·P2-003(참-7)을 더했다.
- 5.9: P3-003의 줄을 더했고, P2-004에 대한 문장을 "지금의 분석이 찾지 못했다"는 기록으로 고쳤다.
- 5.7: 다시 읽은 뒤에도 읽지 않은 범위를 줄 번호로 적었다.
- 조사 agent의 기록 가운데 옮기지 않은 것은 전과 같다. 공식 hook 문서는 다시 받지 않았다: 5.4 (자)의 오른쪽 열은 조사의 [요약] 그대로다.

**독립 리뷰 2차 뒤에 5절을 고친 것**(2026-12-24, OPS-015). 2차에서 남은 지적은 한 가지 꼴이었다: 1차 뒤에 고친 문장이 읽은 줄이 보이는 것보다 다시 넓어졌고(모두, 뿐, 없다, 같은 기계), 그 문장이 다루는 것의 옆에 있는 다른 길을 적지 않았다. 까닭과 바꾼 방법은 이 task의 증거에 있다. 그 방법으로 고친 것은 다음이다.

- E에 대한 문장은 인용한 줄이 하는 일을 적는다. 단정하는 낱말이 든 문장은 그 낱말이 덮는 범위를 끝까지 읽고 인용한 경우에 두고, 그렇지 않으면 "읽은 범위에서", "그 함수에서", "보지 못했다"의 꼴로 낮추거나 뺐다. 뽑은 문장의 목록과 문장마다의 결과는 증거에 있다(`sweep.py`, `sweep_results.tsv`).
- 5.2: 더 읽은 범위를 합치고 파일의 줄 수 셋을 고쳤다. 본문의 인용이 5.2의 범위 안인지를 script로 대조한다(`cite_ranges.py`). 범위 밖이던 인용은 그 줄을 읽어 범위에 넣거나 인용을 뺐다(5.3의 분석 집계 줄에서 읽지 않은 함수의 이름 하나를 뺐다).
- 5.3: `broadcast`와 `bucketKey`의 줄 번호를 선언의 줄로 고치고, liveness의 비동기 판의 이름을 적었다.
- 5.4 (가): hook의 POST가 가는 곳(loopback과 원격 주소)과 payload가 저장되는 곳을 갈랐다. 쓰기와 내보내기의 순서를 길마다 적었다("commit 전"은 `processEvent` 안의 내보내기에 대한 말이다).
- 5.4 (나), (마), (자): `quota_auto_resume_stale`에 대해 code의 분류, E의 주석이 적은 뜻, [요약]이 적은 뜻을 따로 적고, 뒤의 둘이 다르다는 것을 적었다. 어느 쪽이 맞는지는 정하지 않았다.
- 5.4 (다): task 진행의 수가 상한으로 자른 목록의 것이라는 것과 출처의 표시가 정해지는 방식을 적고, "값의 대부분이 transcript에서 온다"를 뺐다. workflow에서 도는 중의 label이 무엇으로 채워지는지를 적었다.
- 5.4 (라): watchdog이 보는 대상을 길마다 적었다(끌어온 session, hook이 보낸 다른 기계의 session). 수집기의 시도 한도가 첫 시도를 넣어 센 다섯이고 기본값이라는 것과 test가 단언하는 것을 적었다. 임계 둘이 기본값이라는 것을 적었다.
- 5.4 (바): 중복 제거의 창에 대해 E가 적은 측정, test의 경계 case, 한계를 따로 적고 "한없이 어긋나지는 않는다"를 뺐다.
- 5.4 (아): 장비의 filter가 source의 id 하나하나라는 것을 적었다.
- 5.4 (자)의 Codex: 길 둘을 값이 오는 곳 넷(event의 내용, session의 파일 찾기, 제목, 수명)으로 다시 갈랐다. 제목의 출처를 고쳤다(상태 DB가 아니라 색인 파일이다). "hook만으로 하는 길"이라는 이름을 뺐다.
- 5.5: 수집의 길, 내보내기의 순서, 회귀 test 둘의 꼴, 다른 기계의 자료가 들어오는 경우 넷과 받은 것이 저장되는 곳을 고쳤다.
- 5.6과 5.8: 피-4와 피-6의 이름과, 줄 아홉(참-3, 참-5, 참-6, 참-7, 참-12, 참-16, 참-17, 피-4, 피-6)의 근거를 고쳤다. 참-7의 줄에서 "밖에서 시작된 세션이면 목록 6"을 뺐다: 목록 6은 Discovered 세션의 metadata에 대한 항목이고, 그 세션의 내용은 읽지도 옮기지도 않는다(ADR-039 결정 4). 판정 열의 낱말과 수는 달라지지 않았다.
- 5.9: P2-003, P3-003, P3-005, P3-006의 줄을 읽은 범위의 말로 고쳤다.
- 다시 읽은 것은 리뷰가 든 자리와 그 옆의 길이다. E를 실행하지 않았고 공식 문서를 다시 받지 않았다.

**독립 리뷰 3차 뒤에 5절을 고친 것**(2026-12-24, OPS-015). 3차의 지적은 세 번째로 같은 꼴이었다: 규칙을 적은 문장이 함수의 한 갈래만 보고 적혔고, 흐름과 test의 단언을 적은 문장이 부르는 자리와 단언의 줄이 아닌 곳을 인용했으며, 그런 문장 가운데 여럿은 어느 판정도 기대지 않는 서술이었다. 까닭과 바꾼 방법은 이 task의 증거에 있다. 그 방법으로 한 것은 다음이다.

- **기대는 줄이 없는 서술을 뺐다.** 5.3–5.5의 문장마다 5.8의 판정, 5.9의 task 줄, 차이 분석 6절, ADR-039 "Reference E의 추가"의 어느 줄이 그 문장에 기대는지를 대어 보았다. 기대는 줄이 없으면 빼거나 "여기서 더 분석하지 않았다"로 줄였고(5.7에 목록이 있다), 남긴 문단에는 **[기대는 줄: …]** 을 붙였다. 문장마다의 결과는 증거의 "기대는 줄의 목록"에 있다.
- **남긴 규칙은 갈래마다 다시 읽어 적었다.** 인용한 범위의 갈래와 return을 다 적거나, 적지 않은 갈래가 있다고 밝혔다. 함수, 범위, 본 갈래, 문장이 적은 갈래는 증거의 "갈래의 표"에 있다.
- **흐름과 test의 단언은 부르는 자리와 단언의 줄을 인용한다.** 함수의 정의나 test의 이름을 흐름의 근거로 쓰지 않는다(증거의 "흐름과 단언의 표").
- 이렇게 해서 달라진 서술: 오류가 "끝에 있다"는 판정의 세 갈래와 그것을 부르는 다섯 자리의 조건(5.4 (라)), 원격에서 밀어 넣는 두 경로가 놓는 곳(묶음은 DB, transcript의 조각은 파일)과 그 뒤의 동기화와 인증(5.5 "권한과 범위"), dashboard가 뜰 때 하는 것(둘)과 Codex 수집의 sweep마다 하는 것(하나)의 구분(5.4 (나)), `Stop`의 error가 아닌 갈래가 session의 status를 쓰지 않는다는 것, 취소의 표지의 조건(field가 있거나 문장이 정규식에 맞는 것), payload가 저장되기까지의 길, Codex의 제목이 prompt에서도 온다는 것(5.4 (자)).
- 뺀 서술 가운데 리뷰가 틀렸다고 보인 것: watchdog의 대상이 다른 기계의 session에서 어떻게 갈리는가, task 진행의 수와 출처의 표시, Codex에서 hook으로 만든 행을 rollout이 대신한다는 것과 그 test. 셋 다 판정이 기대지 않는 서술이어서 고쳐 적지 않고 뺐다.
- **고쳐 적은 글을 작성 쪽에서 한 번 더 source에 대었다.** 고쳐 적은 5.3–5.5를 구역 다섯으로 나눠, 그 글과 clone만 받은 읽는 agent 다섯이 어긋난 문장을 적어 냈고, 작성 agent가 그 하나하나를 source에서 확인한 뒤 고쳤다. 작성 쪽의 검증이고 독립 리뷰가 아니다. 거기서 고친 것은 증거의 "갈래의 표"의 끝 열과 "흐름과 단언의 표"가 적는다.
- 5.8: 줄 일곱(참-5, 참-9, 참-13, 참-15, 참-18, 피-6, 피-7)의 E에 대한 말을 맞췄다. 판정 열의 낱말과 수는 달라지지 않았다. 5.9: P2-003, P2-012, P3-003의 줄.
- 이 방법이 보장하지 못하는 것은 증거가 적는다: 갈래를 읽은 것은 작성 agent이고, 그 읽기가 맞는지는 독립 리뷰가 본다.

**독립 리뷰 4차 뒤에 5절을 고친 것**(2026-12-25, OPS-015). 4차의 두 지적은 3차 뒤의 수정이 쓴 문장에 대한 것이었다: 인용한 줄은 실제로 있으나 문장이 말한 효과는 읽지 않은 함수 안에서 났고(scan이 같은 bucket에 쓰지 않게 한다), 한 길에서 본 값의 출처를 여러 길이 쓰는 table의 합에 붙였다(token에서 온 값은 (b)다). 까닭과 바꾼 방법은 이 task의 증거에 있다. 그 방법으로 한 것은 다음이다.

- **결론에서 바깥으로 보았다.** 5.8의 줄, 5.5의 항, 차이 분석 6절의 줄, ADR-039 "Reference E의 추가"의 항, backlog 후보마다 두 가지를 물었다: 인용한 줄이 그 효과를 보이는가(효과가 callee나 보내는 쪽이나 다른 writer에 있지 않은가), 옮겨 적은 자리가 5.4의 문장이 지닌 한정과 자리의 수를 그대로 지니는가. 결론마다의 답과 한 일은 증거의 "결론의 표"에 있다. 문장 전체의 목록은 새로 만들지 않았다.
- **읽은 것**(5.2에 "5차 수정에서 읽었다"로 적었다): subagent 파일을 훑는 함수의 본문, 밀어 넣은 transcript의 경로를 정하는 함수와 덧붙이는 함수, 여는 주소를 정해 여는 줄, task 진행이 transcript를 읽는 함수의 앞부분, event의 행을 넣는 문장과 session의 token 합을 읽는 문장과 transcript 경로를 바꾸는 문장. 그 함수들이 다시 부르는 함수는 읽지 않았다고 그 자리에 적었다.
- **좁힌 것**: scan에 대한 말(model로 거른다. 겹쳐 쓰는 일이 없다고는 적지 않는다), "CLI를 막지 않는다"(E의 주석의 말이다), Cursor의 hook에서 얻는 사용량(payload를 읽지 않은 함수에 넘긴다), 계산한 비용(돌려주는 줄에 표시가 없다. 저장과 화면은 읽지 않았다), 장애의 감지("(b)로 메운다"를 표가 적는 감지로), 알림과 분석 집계의 token(사용량 table의 합이고 (a)도 (b)도 붙이지 않는다).
- **자리의 수**: scan에 목록을 넘기는 자리는 하나가 아니라 둘이다(이름의 검색으로 셌다).
- **(b)의 뜻을 좁혔다**(문서 머리 "읽는 법"): E가 CLI의 파일이나 process 목록을 읽는 일에 붙이고, 그 읽는 줄을 본 자리와 E의 머리말이 그렇게 적은 자리에만 쓴다.
- **5.5의 "동시성"을 되살렸다**: 5.2에 있던 줄이 보이는 것만이다. 5.5의 머리에 관점마다 남은 분석의 깊이가 다르다는 것과 줄인 관점을 적었다.
- 5.7: 주석과 code가 다른 자리를 다 적었다는 문장을 지금의 글에 맞게 고쳤다. probe의 갈래에 출력의 일부를 쓰는 경우를 더했다(5.4 (라)).
- 5.8: 줄 열(참-5, 참-6, 참-8, 참-9, 참-10, 참-14, 참-15, 참-18, 피-4, 피-6)의 E에 대한 말을 맞췄다. **판정 열의 낱말과 수는 달라지지 않았다.** 5.9: P3-003의 줄("읽은 범위에서 본 것").
- 이 방법이 보장하지 못하는 것은 증거가 적는다: 두 물음에 답한 것은 작성 agent이고, 읽은 줄이 그 효과를 보이는가에 대한 그 답이 맞는지는 독립 리뷰가 본다.

**독립 리뷰 5차 뒤에 5절을 고친 것**(2026-12-25, OPS-015). 5차의 지적은 다섯 번째로 같은 종류였다: 한 일은 읽은 줄에 있으나 그 일이 닿는 대상, 그 일이 일어나는 조건, 있어도 없어도 되는 값이 없을 때, 앞뒤의 처리가 결과를 바꾸는 경우가 문장에 없었고, E의 기전을 줄여 다시 적은 자리가 5.4보다 세졌다. 까닭과 바꾼 방법은 이 task의 증거에 있다. 그 방법으로 한 것은 다음이다.

- **E가 무엇을 하는지를 적는 자리를 하나로 했다.** 5.3, 5.4, 5.5다. 5.4와 5.5의 줄과 항에 번호를 붙였다(동-1–동-64). 5.6의 이름, 5.8의 줄 열, 5.9, 차이 분석 6절, ADR-039 "Reference E의 추가", backlog 후보의 글은 E의 기전을 다시 적지 않고 그 번호를 가리킨다. 그 자리들에 남긴 것은 AEOS가 무엇을 정하는가와 AEOS의 어느 글에 근거하는가다. **판정 열의 낱말과 수, task의 대응, 승인의 경계는 달라지지 않았다.**
- **번호가 붙은 항마다 다섯 물음에 답했다**(증거의 `e_statements.tsv`): 무슨 일인가, 어느 대상이나 값인가, 어느 조건에서인가, 있어도 없어도 되는 값이 없으면 어떻게 되는가, 앞뒤의 어떤 처리가 결과를 바꿀 수 있는가. 읽은 줄이 답하지 않는 물음이 있으면 문장을 줄이 보이는 만큼으로 좁혔다. 이 회차에 5.2의 범위를 넓히지 않았다: 좁혀서 근거를 잃는 판정이 없었다.
- **좁힌 것 가운데 리뷰가 든 것**: `SessionStart`의 `compact` 예외(그 갈래가 하는 둘에 대한 것이고, 그 앞의 공통 처리는 `source`를 가리지 않는다: 동-12, 동-15), scan에 넘기는 목록이 비었을 때(저장된 model이 있으면 하나, 없으면 model의 이름으로 걸러지는 것이 없다)와 목록을 만들다 난 예외(그때까지의 목록이 넘어간다)(동-41), 밀어 넣은 transcript의 동기화(보는 것은 받은 파일이 아니라 그 session의 main transcript이고, main이 없으면 아무것도 하지 않는다: 동-61), task 진행이 파일을 읽지 못할 때(파일의 정보를 얻지 못할 때로 좁혔다: 동-24), workflow의 inner agent 파일(이름을 모으고 읽지 않은 함수에 넘긴다: 동-25), 구조(process의 수를 말하지 않는다: 동-53).
- **좁힌 것 가운데 작성 쪽의 읽기가 찾은 것**: session 행을 고치는 문장의 SQL이 읽은 범위에 없다는 것(5.4의 머리), 저장되는 payload가 받은 그대로가 아닐 수 있다는 것과 행을 넣지 않는 갈래 다섯(동-5), 뜰 때와 sweep의 "셋"의 범위(동-18), tree를 돌려주는 route의 agent 목록(동-19), probe가 띄우는 명령(동-64), watchdog이 부르는 cache의 함수(동-26), hook의 길의 되살림의 조건(동-27), 진행의 근거로 쓰는 시각(동-33), reap 뒤의 되살림이 Codex의 hook에는 해당하지 않는다는 것(동-35), 재시도의 수가 memory에 있다는 것(동-36), `quota_auto_resume_*`의 분류가 읽은 범위의 말이라는 것(동-37), 사용량이 들어오는 길의 table과 값(동-39), E의 주석이 적는 셋째 조치(동-41), Kanban 화면의 구독 하나(동-43), Codex의 hook 종류의 상수(동-63)와 hook으로 만든 행을 지우는 helper(동-48), 응답 뒤의 두 일의 조건(동-54), 신원과 guard의 범위(동-58), local과 원격 주소의 POST가 저장되는 갈래(동-59, 동-60), SSH로 끌어오기의 staging(동-62).
- **(b)의 쓰임을 모두 대어 보았다.** 5절에서 (b)를 쓴 자리를 세어 4차 뒤에 좁힌 뜻(E가 읽는 일에 붙인다)에 하나씩 대었다(증거의 `b_uses.tsv`). 값에 붙여 쓴 자리를 읽는 일에 붙인 글로 고쳤다: 5.4 (자)의 표의 세 줄과 그 아래의 요약 문장, 동-23, 동-24, 동-51.
- **참-4의 이름을 고쳤다**(5.6, 5.8): 예외가 그 갈래의 것임을 이름에 적었다. 판정은 그대로다.
- 이 방법이 보장하지 못하는 것은 증거가 적는다: 다섯 물음에 답한 것은 작성 쪽의 읽기이고(작성 agent가 띄운 읽는 agent 넷의 초안을 작성 agent가 source에 대어 확인했다), 독립 리뷰가 아니다.

**독립 리뷰 6차 뒤에 5절을 고친 것**(2026-12-25, OPS-015). 6차는 분석을 또 한 번 통째로 고치기를 요구하지 않았다: 두 reviewer가 든 자리만 고쳤고 5.2의 범위는 넓히지 않았다. 판정 열의 낱말과 수, task의 대응, 승인의 경계는 달라지지 않았다.

- **가리키는 항을 바로잡았다**: hook을 전달하는 두 파일에 없던 것은 동-3이고 받는 쪽의 순서와 중복은 동-6이다(5.5의 "장애의 감지와 복구", 5.8의 참-6의 줄). 5.9의 P2-003 줄에 동-63을 들고, 읽은 줄이 보이는 것(hook 종류의 이름 여섯을 든 상수와 설치된 상태의 확인)으로 적었다.
- **묶은 말을 거뒀다**: 5.4 (자)의 표 아래의 요약 문장이 그 다섯을 "E가 hook의 payload에서 얻지 않는 것"으로 묶던 것을 거두고 표의 줄과 항이 저마다 적는다고 적었다. 그 표의 `Stop`의 줄에 main agent를 error로 두는 조건을 넣었다(동-10).
- **읽은 범위에 대한 말을 5.2와 맞췄다**: 5.4의 머리의 SQL에 대한 말(status를 고치는 문장과 되살리는 문장의 정의로 한정), 동-5(함수의 줄을 다 읽지 않았다는 말을 거두고 갈래를 빠짐없이 세지 않았다고 적었다), 동-43(다른 화면이 frame을 받아 다시 읽는 자리로 한정).
- **빠진 갈래 하나를 적었다**: 밀어 넣은 transcript의 조각의 길이가 0이면 파일을 열지 않고 성공을 돌려준다(동-61).
- **번호의 규칙을 적었다**(5.4의 머리): 번호는 다시 매기지 않고, 항을 고치는 task는 그 번호를 가리키는 자리를 함께 본다.
- 5.8의 피-7의 줄에서 가리키는 것이 없어진 "두 값"을 고쳐 적었다.
