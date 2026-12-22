# P1-006 · Codex · 2026-12-21

agent/P1-006-1, .claude/worktrees/P1-006-1, #25 eedf860 위 구현 820a49f. [설계](../../../docs/adr/ADR-025.md), [운영 절차](../../../docs/runbooks/COMPOSE.md).

- `mise exec -- make test-compose check test-e2e contract-breaking supply-chain test-integration` 성공. macOS arm64에서 PostgreSQL 18.7, Compose 5.3.1, Linux arm64 Control Plane과 내장 화면, mTLS 네이티브 Worker 두 개, 브라우저 TLS·Secure cookie와 다른 포트 재기동 후 세션 유지, migration 직전 중단 후 재시도를 확인했다. 웹 74건, Chromium 15건, PostgreSQL 통합과 계약 호환성 통과. 최초 internal network만으로는 호스트가 접속하지 못했다. control의 별도 network와 loopback publish로 고쳤다.
- Syft CycloneDX에서 Go 33, npm 501개. OSV는 go.mod 34, pnpm 501개를 로컬 DB로 검사했다. OSV 및 govulncheck가 보고한 취약점 0건. Go 라이선스 Apache-2.0·BSD-3-Clause·MIT. go-licenses는 assembly를 분석하지 못한다. pnpm 목록에 LGPL-3.0-or-later(sharp libvips)와 MPL-2.0 등이 있다. 출시 전 검토해야 한다. 컨테이너 전체 스캔이 아니다. CI가 실행할 Linux amd64 검사는 아직 대기다.
- 새 문맥 reviewer review_006이 eedf860 대비 구현을 검토했다. 최초 FAIL. medium 5건(웹 설치 누락, 초기화 재시도, HTTPS, Git 경로에 비밀 생성, Worker의 동기화 경로 상속), low 2건(원격 Docker 접속 순서, 인증서 갱신)을 수정하고 같은 reviewer가 PASS로 닫았다. 호스트의 동기화 경로는 미설정이었다. 최종 경로 차단은 `scratch=$(mktemp -d) && AEOS_WORKER_SYNC_DIR="$scratch" mise exec -- python3 -I scripts/compose.py smoke && rmdir "$scratch"`로 빈 디렉터리 유지와 재기동·연결을 확인했다. git diff --check와 make docs-check, bash -n도 통과했다.
- 교차 공급자 리뷰는 이 기록을 쓸 때 BLOCKED였다(Claude Code 한도, ADR-020 C7). **그 뒤에 리뷰가 있었다: 아래 "리뷰 기록".** 최신 self-hosted CI, workflow·인증·비밀 처리의 사용자 승인 전 병합 금지. 실기 두 대 검증과 P1-GATE는 별도다.

**task의 실제 범위**: `eedf860..f418d8e`(36 commit, 101 파일). `eedf860`은 `agent/P1-006-1`이 쌓여 있던 옛 P1-004B head다. 5차부터의 리뷰 지시문이 적은 "task 전체는 `ce4b208..`"은 조정하는 세션의 잘못이다: `ce4b208`은 이 task의 commit이고, 1–3차 리뷰(원래 PR #26)가 본 범위는 그 앞(`eedf860..ce4b208`)이다.

## 리뷰 기록

| 누가 | 본 것 | 판정 |
|---|---|---|
| 새 문맥 reviewer review_006 | `eedf860` 대비 구현 | FAIL(medium 5, low 2) → 수정 뒤 같은 reviewer가 PASS |
| 교차 공급자: Claude Code의 새 문맥 reviewer | `4791f49` | FAIL: medium 2(M1·M2), low 10(L1–L10) |
| 교차 공급자: Codex CLI | `4791f49..c1a0770` | FAIL: medium 6(M3–M8), low 6(L11–L16) |
| 위 Claude reviewer(새 문맥) | `4791f49..c1a0770` | PASS: low 6(N1–N6) |
| 교차 공급자: Codex CLI | `4791f49..57201e6` | FAIL: medium 2(M9·M10), low 5(L17–L21) |
| 위 Claude reviewer(새 문맥) | `c1a0770..57201e6` | PASS: low 4(R1–R4) |
| 교차 공급자: Codex CLI | `57201e6..ce4b208` | FAIL: medium 2(M11, M10의 나머지), low 5(L21–L25) |
| 위 Claude reviewer(새 문맥) | `57201e6..ce4b208` | PASS: low 8(A1–A7, R2). A1은 "로컬 gate를 보안 경계로 보면 medium"이라 적혀 medium으로 다뤘다 |
| 교차 공급자: Codex CLI | `ce4b208..937828c` | FAIL: medium 4(M10의 나머지, M12–M14), low 9(L22, L26–L33) |
| 위 Claude reviewer(새 문맥) | `ce4b208..937828c` | PASS: low 3(N1–N3). N1은 Codex M13과 같은 자리라 medium으로 다뤘다 |
| 교차 공급자: Codex CLI | `937828c..fa98b8e` | FAIL: high 1(H1), medium 6(M12·M13·M14의 남은 부분, M15–M17), low 7(L22, L27–L30, L33, L34) |
| 위 Claude reviewer(새 문맥) | `937828c..fa98b8e` | FAIL: medium 1(D1), low 7(D2–D7, R2). D1은 Codex H1과 같아 high로 다뤘다 |
| 교차 공급자: Codex CLI | `fa98b8e..70713f6` | FAIL: medium 3(M12·M13의 남은 부분, M18), low 5(L22, L35–L38) |
| 위 Claude reviewer(새 문맥) | `fa98b8e..70713f6` | FAIL: medium 1(E1), low 3(E2, E3, R2) |
| 교차 공급자: Codex CLI 0.179.0 (model `gpt-6.3-astra`, 실행 log의 머리줄) | `70713f6..f418d8e` | PASS: low 7(L39–L45) |
| 새 문맥의 Claude reviewer (`claude-fable-5-2`) | `70713f6..f418d8e` | PASS: low 5(F1–F4, R2 이월) |
| 교차 공급자: Codex CLI 0.179.0 (`gpt-6.3-astra`) | main 쪽으로 옮긴 diff `de88c86..2f7f1b2` | PASS: low 3(L46–L48) |
| 새 문맥의 Claude reviewer (`claude-fable-5-2`) | main 쪽으로 옮긴 diff `de88c86..2f7f1b2` | PASS: low 2(G1, G2) |
| — | `2f7f1b2` 뒤: base `a50a524`를 합친 merge와 low를 다룬 문서 commit | 확인은 PR에 적는다 |

구현 commit: `820a49f`(Codex), 1차 수정 `6a1e0c0`·`c1a0770`(Claude Code), 2차 수정 `3a8f5fb`·`b3b84a8`·`57201e6`, 3차 수정 `933a962`·`902f04e`·`06a9af2`와 이 기록의 commit(Claude Code). 4차 수정 `19fb442`·`bee08f5`, 재는 script `1c4abca`·`d678ac2`와 이 기록의 commit(Claude Code). 5차 수정 `f5e1c01`·`fd33f02`, 재는 script `f086e9b`·`f41e3a5`·`3c468d7`과 이 기록의 commit(Claude Code). 6차 분류 `3adc3b3`, 수정 `4f91a00`, 재는 script `9119605`·`96a4818`·`9f818fd`와 이 기록의 commit(Claude Code). 7차 수정 `937d80e`·`6f81fd7`, 재는 script `c0a0ab6`, 문서와 비교 script `bd9e1ad`, 이 기록의 commit(Claude Code). CI: PR head였던 `4791f49`(`820a49f`를 담은 commit)는 run 50719360575에서 성공했다. **그 뒤의 commit(1차–7차 수정)은 CI를 거치지 않았다.** 2026-12-21에 PR #26은 `4791f49`의 내용으로 `agent/P1-004B-1`에 merge됐고(base가 main이 아니었다) origin의 `agent/P1-006-1`은 지워졌다: 수정 commit(`6a1e0c0`부터)은 그 merge에 없다.

## 리뷰 보완 · Claude Code (claude-fable-5-2) · 2026-12-21

교차 공급자 리뷰(Claude Code의 새 문맥 reviewer, `4791f49`, FAIL: medium 2·low 10)의 결함을 고친 것이다. 구현은 `6a1e0c0`. 아래는 모두 그 commit에서 macOS arm64, Docker Desktop(Engine 29.6.2, Compose 5.3.1), Python 3.9.6으로 돌렸다. **Linux와 CI에서는 돌리지 않았다**: push 뒤의 CI run이 그 증거다. 출력 파일에서 worktree의 절대 경로는 `<worktree>`로, 임시 directory는 `<scratch>`로 바꿔 적었다. 그 밖에는 고치지 않았다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0, 210초. web 74건 통과, `cmd/controlplane` ok, `compose-check` PASS(Compose가 만든 결과까지: profile 조합 2) | `make_check.txt` |
| `mise exec -- make test-compose` | exit 0, 43초(build가 되어 있던 때). PASS | `test_compose.txt` |
| `mise exec -- make test-e2e` | exit 0, 88초. Chromium 15건 통과 | `test_e2e.txt` |
| `mise exec -- make supply-chain` | exit 0, 14초. SBOM Go 33·npm 501, OSV go.mod 34·pnpm 501, 취약점 0 | `supply_chain.txt` |
| `mise exec -- python3 -I context/evidence/P1-006/mutation_browser_tls.py` | 변형 9건, 살아남은 것 0 (M1) | `mutation_browser_tls.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_check.py` | 변형 21건, 살아남은 것 0: `docker compose`가 있을 때와 PATH에 docker가 없을 때 각각 (M2) | `mutation_compose_check.txt` |
| 리뷰의 변형(`read_only`·`cap_drop`·`security_opt` 삭제) 뒤 `python3 -I scripts/compose.py smoke` | exit 1: 구성과 뜬 container 양쪽에서 여섯 줄 (M2) | `mutation_compose_smoke.txt` |
| build하지 않은 사본에서 `compose.py code`·`up`, 잘못된 port, 없는 volume, 실패하는 openssl, docker 없음 | 모두 exit 1, traceback 없음, `bin/compose/controlplane`과 network가 생기지 않음 (L1, L5) | `compose_errors.txt` |
| runner image의 build script에서 Compose plugin 찾기 | 설치 줄이 있다. NAS의 runner에서는 확인하지 못함 | `compose_plugin_probe.txt` |
| `compose.py`의 YAML 읽기와 Ruby의 YAML parser를 같은 파일로 견줌, 따옴표 없는 `[no-new-privileges:true]` | 같은 model. 따옴표가 없으면 Ruby가 거부 | `yaml_reader_probe.txt` |

변형 검사가 뺀 것 — TLS: key 파일 권한 검사, host 확인, 만료, 아직 유효하지 않음, `ServeTLS`(평문으로 뜸), server의 TLS 설정, 최소 version, `https` origin, handshake 오류의 log 수준. Compose: `read_only`(삭제, control에서 덮기), `cap_drop`, `cap_add`, no-new-privileges(삭제, seccomp 해제 추가), `privileged`, `user`(삭제, root), port 둘의 `127.0.0.1`, `internal: true`, DB를 밖의 network·host network에, DB의 port(둘), host pid namespace, Docker socket, image digest, 되풀이된 key, profile.

**2차 리뷰가 이 절의 "고침" 가운데 넷이 덜 되었음을 찾았다**: M1(`serve`의 배선을 지나는 test가 없다), M2(금지 목록 밖의 길이 통과하고 CI에서 렌더링이 빠져도 통과한다), L5(진단 문구에 환경의 값이 나온다), L9(HTTP/2 위의 panic이 debug로 갈린다). 다음 절에서 고쳤다. 이 표의 변형 script 둘은 `6a1e0c0`의 것이고 지금의 script는 다음 절의 것이다. 이 절의 출력 파일 넷(`make_check.txt`, `test_compose.txt`, `test_e2e.txt`, `mutation_compose_smoke.txt`)은 2차 수정 때 줄 끝 공백만 지웠다(L16).

결함별(1차 수정 때 적은 것): M1·M2 고침. L1·L2·L3·L5·L6·L7·L9·L10 고침. L8은 이 표의 출력 파일로 고쳤다(첫 기록의 통합 test와 contract-breaking 출력은 없다). L4는 한계로 적었다([ADR-025](../../../docs/adr/ADR-025.md) 한계 4). 다시 돌리지 않은 것: `make test-integration`, `make contract-breaking`. 끝난 뒤 이 작업이 만든 Compose project(`aeos-<24 hex>`)의 container·network·volume이 남지 않았음을 확인했다(같은 기계에서 다른 작업의 test container가 돌고 있었다: 그것은 건드리지 않았다).

## 2차 리뷰 보완 · Claude Code (claude-fable-5-2) · 2026-12-21

`4791f49..c1a0770`을 본 리뷰 둘(위 표)의 결함을 고친 것이다. 구현은 `3a8f5fb`와 `b3b84a8`. 아래는 모두 `b3b84a8`에서 macOS arm64, Docker Desktop(Engine 29.6.2, Compose 5.3.1), Python 3.9.6으로 돌렸다. **Linux와 CI에서는 돌리지 않았다.** 출력 파일에서 worktree의 절대 경로는 `<worktree>`로, 임시 directory는 `<scratch>`로 바꾸고 줄 끝 공백을 지웠다. 그 밖에는 고치지 않았다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0, 57초(바뀌지 않은 Go package는 test cache). web 74건 통과, `cmd/controlplane` ok, `compose_test.py` 11건 OK, `compose-check` PASS(렌더링까지: profile 조합 2) | `make_check_2.txt` |
| `mise exec -- make test-compose` | exit 0, 87초. PASS | `test_compose_2.txt` |
| `mise exec -- make test-e2e` | exit 0, 100초. Chromium 15건 통과 | `test_e2e_2.txt` |
| `mise exec -- make docs-check` | exit 0 | `docs_check_2.txt` |
| `mise exec -- python3 -I context/evidence/P1-006/mutation_browser_tls.py` | 변형 14건, 살아남은 것 0 (M7·N2·L11·N1) | `mutation_browser_tls_2.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_check.py` | 변형 53건, 살아남은 것 0. 각각 `check`와, PATH에 docker가 없는 `check --file-only`로 돌렸다. 49건은 렌더링 층도 따로 거부했고, 4건은 적힌 파일의 검사만 거부했다: 셋(파일에 적은 `1000:1000`, 기본값이 있는 변수, `read_only: yes`)은 Compose가 service를 같은 model로 렌더링하고, `retries: 040`은 **32로 렌더링되는데**(원래 40) 그때의 렌더링 검사가 healthcheck의 꼴만 보아 지나갔다(L20으로 고친 문장. 3차에서 값으로 견주어 지금은 렌더링 층도 거부한다) (M3–M6·M8·L12·L14·N4) | `mutation_compose_check_2.txt` |
| `mise exec -- python3 -I context/evidence/P1-006/mutation_compose_smoke.py` | 파일·렌더링 검사를 끈 채 control을 group 0으로 돌리고 개발 directory 전체를 mount한 구성으로 smoke: exit 1, 뜬 container의 `Config.User`와 mount에서 두 줄 (M3·M5) | `mutation_compose_smoke_2.txt` |
| CI에서 docker·plugin이 없을 때, CI의 `--file-only`, 상속된 `COMPOSE_PROFILES`, 환경의 값이 든 진단, 꼴이 틀린 파일, build하지 않은 checkout, 답하지 않는 daemon과 없는 volume, 허용 목록에 어긋난 파일의 `up` | 기대한 exit status와 문구(표식 문자열이 든 줄 0, traceback 0, 남은 container·network·volume 0). script는 파일 끝에 있다 (M6·M8·L13·L14·L15·N3·N5) | `compose_errors_2.txt` |

변형의 표는 `scripts/compose_test.py`의 `MUTATIONS`다(`make compose-check`가 같은 표를 메모리에서 돌린다). 1차의 21건, 리뷰 둘이 통과시킨 것(`use_api_socket`, `/var/run` mount, privileged `post_start` hook, routed gateway mode, 외부 network `bridge`, `user: "2001:0"`·`"1000:0"`, 개발 directory 전체 mount, `sysctls`, operator를 다른 profile 뒤에 둠(그때 "operator 삭제"라고 적었으나 service를 지운 변형이 아니었다: L20. 지운 변형은 3차에서 더했다), control이 operator에 의존, 빈 service, TLS flag 삭제, `http://` origin, 환경 변수 `${REVIEW_SAMPLE:?}`, `retries: 040`, folded scalar 아래의 `#` 줄)과 그 밖의 것(`extends`, 새 service, DB의 trust 인증, 기본값이 있는 변수, CA mount를 쓰기 가능으로, 다른 자리의 config mount 등)이다. Go 쪽에 더한 다섯은 `serve`가 TLS 설정을 `nil`로 넘김, `ListenAndServe`로 엶, 인증서를 읽지 않음, 거부된 인증서를 무시함, HTTP/2 panic을 가르지 않음이다.

결함별:

| 결함 | 처리 |
|---|---|
| M3 Docker API·privileged hook | 고침: 허용 목록에 없는 key·mount라 거부. smoke는 뜬 container의 mount도 본다 |
| M4 network 선택 사항 | 고침: network는 선택 사항 없는 이 project의 bridge만. smoke는 뜬 network의 driver와 선택 사항도 본다(daemon이 스스로 적는 `enable_ipv4`·`enable_ipv6`만 허용). 실제 노출은 재지 않았다 |
| M5 host 사용자 | 고침: 파일은 `${DEV_USER:?}` 그대로, 렌더링은 넘긴 UID:GID, 뜬 container는 `Config.User` |
| M6 CI에서 렌더링 생략 | 고침: `docker compose`가 없으면 실패. `--file-only`는 CI에서 거부. preflight가 plugin을 확인. **NAS runner에 plugin이 있는지는 확인하지 못했다**(ADR-025 한계 1) |
| M7·N2 `serve`의 배선 | 고침: `serve`를 지나는 test 둘 |
| M8 진단 문구 | 고침: 최소 환경, 길이·제어 문자·환경 변수의 값을 거른 문구 |
| L11·N1 HTTP/2 panic | 고침. `internal/gateway/server.go`의 같은 순서는 이 diff 밖이라 그대로다 |
| L12 YAML reader | 고침(찾은 둘과 수 표기). `--file-only`에 더 없다는 증명은 없다(한계 2) |
| L13·N5 상속된 `COMPOSE_PROFILES` | 고침 |
| L14·N5 traceback, 빈 문구 | 고침 |
| L15 문서의 주장, binary 확인 순서 | 고침: ADR-025·COMPOSE·THREAT_MODEL·이 파일 |
| L16 증거의 줄 끝 공백 | 고침: `git diff --check 4791f49..HEAD` 통과 |
| N3 daemon과 volume | 고침 |
| N4 좁은 금지 목록 | 고침(M3–M5와 같다) |
| N6 context 기록 | 이 파일의 리뷰 기록만 고쳤다. `context/ACTIVE_TASKS.yaml`·`HANDOFF.md`는 stack의 끝에서 맞춘다 |

돌리지 않은 것: `make supply-chain`, `make test-integration`, `make contract-breaking`(이번 변경이 닿지 않는다), Linux와 CI의 모든 것, Python 3.12(NAS runner의 version. 3.9.6과 3.11.18에서 `compose_test.py`와 `check`를 돌렸다). 2차 수정 도중 `mutation_compose_smoke.py`의 변형으로 smoke를 일곱 번 돌린 가운데(값을 찍도록 계측한 다섯 번 포함) 첫 번에, 건드리지 않은 DB container의 mount가 허용 목록과 다르다는 줄이 함께 나왔다. 변형 없는 smoke 세 번에서는 나오지 않았다. 다시 나오지 않아 원인을 찾지 못했고, 그 줄이 본 값을 같이 적도록 고쳤다. 끝난 뒤 이 작업이 만든 Compose project(`aeos-<24 hex>`)와 probe의 container·network·volume이 남지 않았음을 확인했다(다른 작업의 container는 건드리지 않았다).

## 3차 리뷰 보완 · Claude Code (claude-fable-5-2) · 2026-12-21

2차 수정을 본 리뷰 둘(Codex CLI: FAIL, medium 2·low 5. 위 Claude reviewer: PASS, low 4)의 결함을 고친 것이다. 구현은 `933a962`·`902f04e`·`06a9af2`. 아래는 모두 `06a9af2`에서 macOS arm64, Docker Desktop(Engine 29.6.2, Compose 5.3.1), Python 3.9.6으로 돌렸다(그 뒤의 commit은 이 기록과 출력 파일뿐이다). **Linux와 CI에서는 돌리지 않았다.** 출력 파일의 절대 경로는 앞과 같이 바꿔 적었다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0, 59초(바뀌지 않은 Go package는 test cache). `compose_test.py` 28건 OK, `compose-check` PASS(렌더링까지: profile 조합 2) | `make_check_3.txt` |
| `mise exec -- make test-compose` | exit 0, 77초. PASS | `test_compose_3.txt` |
| `mise exec -- make test-e2e` | exit 0, 121초. Chromium 15건 통과 | `test_e2e_3.txt` |
| `mise exec -- make docs-check` | exit 0 | `docs_check_3.txt` |
| `mise exec -- python3 -I context/evidence/P1-006/mutation_browser_tls.py` | 변형 15건, 살아남은 것 0 (R3의 주소 기본값 하나를 더했다) | `mutation_browser_tls_3.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_check.py` | Compose 파일의 변형 91건, 살아남은 것 0. 각각 `check`와, PATH에 docker가 없는 `check --file-only`로 돌렸다. 88건은 렌더링 층도 따로 거부했다. 나머지 셋은 적힌 파일의 검사만 거부한다: 파일에 적은 `1000:1000`과 기본값이 있는 변수(같은 model로 렌더링된다), 쓰이지 않는 둘째 volume(Compose가 렌더링에서 뺀다) (M9·L17·L19·R1) | `mutation_compose_check_3.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_checker.py` | `scripts/compose.py`에서 조건을 하나씩 뺀 변형 157건, `compose_test.py`가 통과한(살아남은) 것 0 (L17·R1·M10) | `mutation_compose_checker_3.txt` |
| `mise exec -- python3 -I context/evidence/P1-006/mutation_compose_smoke.py` | 파일·렌더링 검사를 끈 채 control을 group 0으로 돌리고 개발 directory 전체를 mount하고 healthcheck를 늘 성공하는 것으로 바꾼 구성으로 smoke: exit 1, 뜬 container에서 세 줄(사용자, mount, healthcheck) | `mutation_compose_smoke_3.txt` |
| 리뷰 둘이 통과시킨 구성 아홉(빈 `--tls-cert= --tls-key=`, `/bin/true` probe, 없앤 probe, 그 둘, 다른 고정 image, no-op 인자의 flag, DB URL을 출력하는 command, `["CMD", "true"]`, `stop_grace_period: 0s`), 파일에 적은 표식 값 다섯 가지 자리, 시끄러운 docker, 거부된 파일의 `dev-code`, ASCII가 아닌 port | 구성 열다섯 모두 exit 1, traceback 0줄, 표식 값이 든 줄 0. subprocess의 stderr는 한 줄 504자 이하, 제어 문자 0, `HOME`의 값 대신 `<HOME>`. `dev-code`는 container·network를 만들지 않음 (M9·M10·L18·L19) | `compose_errors_3.txt` |

`scripts/compose_test.py`(`make compose-check`가 돌린다)의 표: 파일의 변형 `MUTATIONS` 91건, 렌더링된 model의 변형 `RENDERED_MUTATIONS` 66건, service마다 key마다 값을 바꾸고 빼는 변형이 적힌 꼴 87건과 렌더링된 꼴 87건, 표식 값을 넣는 자리 13곳(값 셋: 파일에만 있는 것, 환경에 있는 것, backslash와 따옴표가 든 것). L20의 두 문장은 `docker compose config`로 다시 재서 고쳤다: `retries: 040`은 32로, `read_only: yes`는 service에서는 `true`로(`x-process`에는 `"yes"`로) 렌더링된다.

결함별:

| 결함 | 처리 |
|---|---|
| M9 TLS를 끄는 구성이 통과 | 고침: `image`·`entrypoint`·`command`·`healthcheck`·`stop_grace_period`·`x-process`를 값으로 견준다. Codex의 구성 넷과 Claude reviewer의 다섯이 모두 거부된다. smoke는 뜬 control의 healthcheck 명령도 본다. **검사는 목록과 같은지를 볼 뿐이다**: 파일과 목록을 같이 바꾸면 막지 못한다(ADR-025 한계 2) |
| M10 진단에 구성의 값 | 고침: 문제 줄은 service·key·조건만. Compose의 말은 적힌 파일이 목록과 같을 때만 보인다. subprocess의 stderr는 걸러서 보인다. 남는 것: 통과한 파일로 띄운 container가 stderr에 쓰는 것은 길이와 제어 문자, 환경의 값만 거른다(한계 2) |
| L17·R1 회귀 test의 빈 곳 | 고침: service를 지우는 변형, 렌더링된 model의 변형 표, key마다의 변형, `compose.py`의 조건을 빼는 script |
| L18 operator가 검사를 지나지 않음 | 고침: `dev-code`도 파일을 허용 목록에 댄 뒤에만 operator를 돌린다 |
| L19 ASCII가 아닌 숫자 | 고침: port와 시간은 ASCII 숫자만. 읽지 못한 model은 예외가 아니라 문제 한 줄 |
| L20 증거의 두 문장 | 고침(2차 절의 두 문장) |
| L21·R2 context 기록 | 이 파일의 리뷰 기록과 CI 문장만 고쳤다. `context/ACTIVE_TASKS.yaml`·`HANDOFF.md`·`PROJECT_STATUS.md`는 조정하는 세션이 stack의 끝에서 맞춘다 |
| R3 주소 기본값 | 고침: `browserAddr`와 그 test, 변형 하나 |
| R4 `docker context inspect`의 환경 | 고침: 최소 환경으로 부른다 |

gate 파일의 변경: `scripts/compose.py`, `scripts/compose_test.py`(검증 script). `Makefile`, `scripts/ci-preflight.sh`, `.github/workflows`는 이번에 바꾸지 않았다.

돌리지 않은 것: `make supply-chain`, `make test-integration`, `make contract-breaking`(이번 변경이 닿지 않는다), Linux와 CI의 모든 것, NAS runner의 Compose plugin 확인(있는지와 version. 이 검사는 렌더링된 값을 Compose 5.3.1의 꼴로만 재 보았다: 다른 version이 시간이나 port를 다르게 렌더링하면 `compose-check`가 실패한다), Python 3.12(3.9.6과 3.11.18에서 `compose_test.py` 28건을 돌렸다. 3.11.18의 출력은 두지 않았다). 2차에서 한 번 나온 DB container의 mount 줄(`running db: …`)은 이번의 `test_compose_3.txt`, `test_e2e_3.txt`, `mutation_compose_smoke_3.txt`에 없다. 원인은 여전히 모른다. 끝난 뒤 이 작업이 만든 Compose project와 probe의 container·network·volume이 남지 않았음을 확인했다(다른 작업의 container는 건드리지 않았다).

## 넷째 리뷰의 결함과 조치 · Claude Code (claude-opus-5-5, 이어받은 세션) · 2026-12-22

`57201e6..ce4b208`을 본 리뷰 둘(Codex CLI: FAIL, medium 2·low 5. 새 문맥의 Claude reviewer: PASS, low 8)의 결함을 고친 것이다. 앞 세션이 수정 `19fb442`와 재는 script `1c4abca`를 commit하고 출력을 commit하기 전에 멈췄다. 이어받은 세션이 리뷰의 재현을 `ce4b208`과 `1c4abca`의 사본에서 따로 다시 했고(scratchpad의 도구. 저장소에 두지 않았다), 그때 하나가 남은 것을 찾아 `bee08f5`에서 고쳤다(아래 L24·A2). 앞 세션이 `1c4abca`에서 만든 출력 열하나는 code가 바뀌어 지금의 commit을 말하지 않으므로 commit하지 않고 같은 명령으로 다시 만들었다.

아래는 모두 `d678ac2`(code의 마지막 commit `bee08f5` 위에 재는 script만 바꾼 commit)의 깨끗한 tree에서 macOS arm64, Docker Desktop(Engine 29.6.2, Compose 5.3.1), Python 3.9.6으로 돌렸다. **Linux와 CI에서는 돌리지 않았다.** 출력에서 worktree의 절대 경로는 `<worktree>`로, home은 `<home>`으로 바꾸고 줄 끝 공백을 지웠다. Docker의 test container에는 label `aeos.owner=p1-006-fix`를 달았고 끝난 뒤 남은 것이 0이다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0, 83초. web 74건, `compose_test.py` 43건 OK, `compose-check` PASS(렌더링까지: profile 조합 2) | `make_check_4.txt` |
| `mise exec -- make docs-check` | exit 0 | `docs_check_4.txt` |
| `mise exec -- make test-compose` (첫 번째) | **exit 2, 실패**: `running db: the mounts are not the ones of the allowlist` — Docker가 DB의 `db-pass` bind mount의 source를 `/host_mnt/private<TMPDIR>…`로 적었다(control의 같은 directory의 mount는 기대한 경로였다). 2차 수정 도중 commit하지 않은 변형 smoke의 첫 번에 한 번 나온 그 줄이고(3차의 출력에는 없었다. 5차에 바로잡았다: L32), 처음으로 그 값이 보였다 | `test_compose_4.txt` |
| `mise exec -- make test-compose` (두 번째, 같은 commit) | exit 0, 74초. PASS | `test_compose_4b.txt` |
| `mise exec -- make supply-chain` | exit 0, 29초. SBOM Go 33·npm 501, OSV go.mod 34·pnpm 501, 취약점 0 | `supply_chain_4.txt` |
| `mise exec -- make test-e2e` | exit 0, 143초. Chromium 15건 통과 | `test_e2e_4.txt` |
| `mise exec -- python3 -I context/evidence/P1-006/mutation_browser_tls.py` | 변형 16건, 살아남은 것 0 (A6의 주소 변형을 더했다) | `mutation_browser_tls_4.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_check.py` | Compose 파일의 변형 104건, 살아남은 것 0 | `mutation_compose_check_4.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_checker.py` | `compose.py`·`compose_test.py`에서 조건을 하나씩 뺀 변형 227건, 살아남은 것 0 | `mutation_compose_checker_4.txt` |
| `mise exec -- python3 -I context/evidence/P1-006/mutation_compose_smoke.py` | 검사를 끈 채 약하게 한 구성의 smoke: exit 1, 뜬 container에서 세 줄 → KILLED | `mutation_compose_smoke_4.txt` |
| `python3 -I context/evidence/P1-006/probe_compose_errors.py` | 36가지 경우, 기대와 다른 것 0(exit 0). 거부되는 구성마다 exit 1, traceback 0줄, 표식 값이 든 줄 0 | `compose_errors_4.txt` |
| 같은 probe를 `git archive ce4b208 scripts deploy`의 사본에서 | 기대와 다른 것 18(exit 1): 리뷰가 적은 재현이 `ce4b208`에서 그대로 나온다는 것 | `probe_compose_errors_at_ce4b208.txt` |

`test-compose`의 첫 실패는 이 수정이 닿지 않는 곳(뜬 container의 `docker inspect`)이고, smoke의 조건을 느슨하게 하지 않았다: `/host_mnt`를 받아 주면 그 접두어가 붙은 다른 경로도 받게 된다. Docker Desktop이 어떤 때 그 꼴로 적는지는 재지 않았다. 다음 작업이 원인을 보고 정한다(이 절의 "남은 것").

결함별(판정과 심각도는 reviewer가 적은 그대로. 둘이 다르게 적은 것은 높은 쪽으로 다뤘다):

| 결함 | 처리 | 수정을 뺀 변형 (`mutation_*_4.txt`) |
|---|---|---|
| M11 (Codex, medium) 경로 정리가 변수를 지운다 | 고침(`19fb442`): 경로는 글자 그대로, `$`는 따로, `dev-up`·`dev-code`는 자기 환경으로 렌더링한 것도 본다 | "a path … is normalized", "a variable … is not looked for", "in any form passes", "up and the operator do not look at what Compose renders", "… in the environment of the check": 모두 KILLED |
| M10 A (Codex, medium) test suite가 Compose의 stderr를 찍는다 | 고침(`19fb442`): suite의 실패는 어느 경우인지만 말한다. `TheWholeGate`가 두 명령의 출력 전체를 본다 | "a failed assertion of the suite prints …", "an error in the suite prints …", "keeps the error …": KILLED |
| M10 B (Codex, medium) 통과한 파일이면 Compose의 말을 보인다 | 고침(`19fb442`): Compose가 거부하면 stderr를 받지 않는다 | "what compose says of a file it refused is repeated", "the gate: …": KILLED |
| M10 C (Codex, medium) 되풀이된 key를 찍는다 | 고침(`19fb442`) | "the reader names the key that is given twice", "the gate: …": KILLED |
| A1 (Claude, low → medium으로 다룸) reader가 Unicode 공백을 공백으로 읽는다 | 고침(`19fb442`): printable ASCII와 줄바꿈만. `dev-up`·`dev-code`는 렌더링도 본다 | "the reader takes any character", "carriage returns made line feeds", "a line after any white space for a comment": KILLED |
| A2 (Claude, low) 되풀이된 key, 깊은 중첩의 traceback | 고침(`19fb442`의 reader). **렌더링의 JSON이 깊을 때 남아 있던 traceback은 `bee08f5`**: Compose가 `x-` key 아래를 깊이와 상관없이 렌더링하고 `json.loads`가 `RecursionError`로 놓쳤다(`1c4abca`에서 재현. 앞의 probe는 Compose가 거부하는 key로만 쟀다) | "the reader follows nesting however deep", "a text the reader trips on is an exception", "a rendering nested too deep is a traceback": KILLED |
| A3 (Claude, low) 빼도 통과하는 조건 | 고침(`19fb442`): 리뷰가 적은 것마다 test | "the check passes whatever the problems are", "blank line in a folded scalar", "owner URL that others can read", `quiet()`를 뺀 네 곳: KILLED |
| A4 (Claude, low) 문서가 넓다 | 고침(`19fb442`): ADR-025의 4차 절과 한계 2, COMPOSE.md, THREAT_MODEL | — |
| A5 (Claude, low) Compose의 최소 version | 고침(`19fb442`): 2.26 이상(리뷰가 잰 것)을 ADR-025 한계 1, COMPOSE.md, CI_RUNNERS.md에. 4차 수정 뒤의 code로 다른 version을 다시 재지는 않았다 | — |
| A6 (Claude, low) `serveBrowser`가 묻는 주소 | 고침(`19fb442`) | "address: the listener asks for the address of the server": KILLED |
| A7 (Claude, low) `compose_errors_3.txt`의 script가 없다 | 고침(`1c4abca`): `probe_compose_errors.py` | — |
| L22 (Codex, low) 치환의 빈 곳 | 고침(`19fb442`) | "quiet misses …" 셋, "a subprocess is shown without …": KILLED |
| L23 (Codex, low) 두 profile의 단정이 줄었다 | 고침(`19fb442`): 렌더링 변형과 key 변형을 조합마다 | "only the rendering without a profile …", "dependency: restart is allowed", key마다의 `rendered`·`rendered --profile operator` 변형: KILLED |
| L24 (Codex, low) traceback | 고침(`19fb442`, `bee08f5`): A2와 같다 | 위 A2 |
| L25 (Codex, low) 뜻이 같은 다른 표기에서 test가 실패 | 한계로 기록(ADR-025 한계 2): 닫힌 쪽으로 틀린다 | — |
| L21·R2 (둘 다 low) context 문서가 낡았다 | **손대지 않았다.** `context/ACTIVE_TASKS.yaml`·`HANDOFF.md`·`PROJECT_STATUS.md`는 조정하는 세션이 복구 branch를 만들 때 다시 쓴다(PR #26이 `agent/P1-004B-1`로 merge되고 origin의 이 branch가 지워진 사정을 함께) | — |

고친 결함을 이어받은 세션이 따로 재현한 것: 리뷰의 구성 여덟(M11, M10 A·B·C, A1의 U+3000·U+00A0, 5000자리 정수, 1200단 중첩)을 `ce4b208`·`1c4abca`의 사본에서 `check`, `check --file-only`, `compose_test.py`로 돌리고 출력에서 표식이 든 줄과 traceback을 셌다. `ce4b208`에서는 리뷰가 적은 대로 나왔고, `1c4abca`에서는 `check`와 `--file-only`가 여덟 모두 exit 1, 표식 0줄이었고, traceback은 1200단 중첩의 `check` 하나에 남았다(→ `bee08f5`). `compose_test.py`는 여덟 모두 exit 1이고 그 출력의 "Traceback"은 unittest가 실패한 test마다 내는 보고다. 표식이 든 줄은 5000자리 경우에 한 줄 있었고, traceback이 보인 test 파일 자신의 source 줄(표식을 상수로 둔 `compose_test.py`의 줄)이다: 바뀐 파일의 글자가 아니다. L22의 세 경우(여러 줄인 상속 값, 자식에게만 준 값, `ensure_ascii=False`의 JSON)를 `call()`로 돌려 `ce4b208`은 네 줄 모두 값이, `1c4abca`는 0줄이 나왔다.

gate 파일의 변경: 이번 수정은 `scripts/compose.py`, `scripts/compose_test.py`뿐이다(ADR-025 "승인받는 것"). `Makefile`, `scripts/ci-preflight.sh`, `.github/workflows/`는 바꾸지 않았다.

돌리지 않은 것: `make test-integration`, `make contract-breaking`(이번 변경이 닿지 않는다), Linux와 CI의 모든 것, NAS runner의 Compose plugin(있는지와 version), Python 3.11·3.12(3.9.6만), Compose 5.3.1 밖의 version. 남은 것: `test-compose`의 간헐적인 DB mount 줄(위).

## 다섯째 리뷰의 결함과 조치 · Claude Code (claude-opus-5-5) · 2026-12-22

`ce4b208..937828c`를 본 리뷰 둘(Codex CLI: FAIL, medium 4·low 9. 새 문맥의 Claude reviewer: PASS, low 3)의 결함을 고쳤다. 리뷰가 적은 재현은 고치기 전에 `937828c`의 사본에서 다시 해 보았다. M10(block 두 번), M12(dev-down, smoke의 teardown), M13(alias 14단부터 `stray_dollar` 호출 98,506번, 18단에서 1,573,070번), M14(`/etc/../x`가 `/x`로), L22(덮어쓴 이름, 끝 공백), L26, L27(그 자리에 적은 빈 merge, 값 없는 `db.user`, escape된 NUL), L28(block 없음, UTF-8이 아님)이 리뷰가 적은 대로 나왔다. L27의 anchor로 둔 빈 merge는 재현되지 않았다: 최상위의 `x-empty`가 허용 목록 밖이라 먼저 거부됐다. 재현 도구는 scratchpad에 두었고 저장소에는 두지 않았다. 같은 경우는 아래 probe의 `probe_compose_errors_at_937828c.txt`에도 있다.

code는 `f5e1c01`과 `fd33f02`(operator 안의 중복 검사를 뺀 것: 아래 변형 검사가 살아남은 변형으로 찾았다)다. 재는 script는 `f086e9b`, `f41e3a5`, `3c468d7`이다. 아래는 모두 `3c468d7`의 깨끗한 tree에서 돌렸다. code는 `fd33f02`와 같고, 그 뒤 commit은 재는 script뿐이다. 환경은 macOS arm64, Docker Desktop 4.83.0(Engine 29.6.2, Compose 5.3.1), Python 3.9.6이다. 한 번에 하나씩 차례로 돌렸고, 이 host에는 다른 세션의 검증이 함께 돌았다(이 작업 동안 본 load average는 50에서 189 사이). **Linux와 CI에서는 돌리지 않았다.** 출력에서 worktree는 `<worktree>`로, home은 `<home>`으로, `TMPDIR`은 `<TMPDIR>`로 바꾸었다. 줄 끝의 공백·tab·CR만 지웠고 그 밖에는 고치지 않았다. Docker의 test container에는 `AEOS_TEST_OWNER`로 label `aeos.owner=p1-006-fix`를 달았다(`compose.py`의 smoke, `test-e2e.sh`, `probe_host_mnt.py`). 끝난 뒤 그 label의 container·volume·network와 `p1-006-fix-` project는 0이다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0, 31s: web 74 test, Go test 통과, `compose_test.py` 61건 OK, `compose.py check` PASS, contract lint | `make_check_5.txt` |
| `mise exec -- make docs-check` | exit 0, 0s: PASS: 30 policies / 30 trace rows / 30 acceptance cases, all… | `docs_check_5.txt` |
| `env AEOS_TEST_OWNER=p1-006-fix mise exec -- make test-compose` | exit 0, 36s: PASS Linux control, embedded console, DB and two native mTLS Workers | `test_compose_5.txt` |
| `mise exec -- make supply-chain` | exit 0, 13s: govulncheck: No vulnerabilities found. SBOM의 Go 33, npm 501 | `supply_chain_5.txt` |
| `env AEOS_TEST_OWNER=p1-006-fix mise exec -- make test-e2e` | exit 0, 85s: 15 passed (1.3m) | `test_e2e_5.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_check.py` | exit 0, 29s: 115 mutations, 0 survived | `mutation_compose_check_5.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_checker.py` | exit 0, 692s: 261 changes to scripts/compose.py and scripts/compose_test.py, 0 survived | `mutation_compose_checker_5.txt` |
| `mise exec -- python3 -I context/evidence/P1-006/mutation_browser_tls.py` | exit 0, 89s: 16 mutations, 0 survived | `mutation_browser_tls_5.txt` |
| `env AEOS_TEST_OWNER=p1-006-fix mise exec -- python3 -I context/evidence/P1-006/mutation_compose_smoke.py` | exit 0, 24s: KILLED | `mutation_compose_smoke_5.txt` |
| `python3 -I context/evidence/P1-006/probe_compose_errors.py` | exit 0, 303s: 0 not as expected | `compose_errors_5.txt` |
| 같은 probe를 `937828c`의 사본(scripts 둘과 compose.yaml)에서: `python3 -I <worktree>/context/evidence/P1-006/probe_compose_errors.py` | exit 1, 1638s: 14 not as expected. 고치기 전의 code라 기대와 다른 것이 곧 재현이다: 2^n alias 넷은 400초에 멈췄다 | `probe_compose_errors_at_937828c.txt` |
| `python3 -I context/evidence/P1-006/probe_host_mnt.py 20` | exit 0, 96s: 20번 docker compose up: /data/dir: as given; 20번 docker compose up: /run/db-pass: as given; 20번 docker run: /data/dir: as given; 20번 docker run: /run/db-pass: as given; 20번 docker run: /run/unresolved: as given | `probe_host_mnt_5.txt` |

결함별(판정과 심각도는 reviewer가 적은 그대로. Codex M13과 Claude N1은 같은 자리라 medium으로 다뤘다). "종류"는 그 결함 하나가 아니라 같은 길을 모두 닫은 범위다([ADR-025](../../../docs/adr/ADR-025.md) 5차 절):

| 결함 | 처리와 종류 | 수정을 뺀 변형 (`mutation_compose_checker_5.txt`) |
|---|---|---|
| M10 (Codex, medium) suite의 단정 하나가 파일의 block을 찍는다 | 고침. 종류: 실패한 test가 찍는 모든 것. 문구는 이 파일이 만든 `Said`만 찍고, mock의 단정·맨 `assert`·그 밖의 예외는 종류만 찍는다. `mutated()`는 찾던 글자를 말하지 않는다. test 이름에 파일에만 있는 service 이름을 쓰지 않는다. `TheWholeGate`에 block 두 번, block 없음, UTF-8이 아닌 파일을 더했다 | "any AssertionError is printed …", "mutated() names the text …", "a test is named after a service only the file has": KILLED |
| M12 (Codex, medium) 거부된 파일로 teardown이 Compose를 부른다 | 고침. 종류: Compose에게 파일을 읽히는 모든 명령(up, operator, psql, ps, stop, dev-down, smoke의 teardown)이 `Stack.vet`을 거친다. 명령마다 다시 읽어 받은 글자와 견주고, 검사하는 사이에 바뀌면 멈춘다. smoke는 무엇이 떴을 수 있을 때만 내리고, 그 실패가 원래 실패를 덮지 않는다 | "compose is run without the file being checked", "psql …", "not checked again when it changed", "changed while it was checked", "taken down although nothing was started", "the teardown's failure takes the place …", "a teardown that fails after a smoke that passed passes": KILLED |
| M13 (Codex, medium) = N1 (Claude, low) alias가 2^n walk를 만든다 | 고침. 종류: 적힌 model을 도는 모든 walk와 렌더링을 읽는 일. 16 KiB, alias는 `<<`의 값으로만, merge가 복사한 것까지 센 값 2,000. 렌더링은 60초와 1 MiB, 넘으면 process group째 죽인다 | "an alias is read anywhere", "what merges copy is not counted", "reads a text however long", "read whole however long", "given no time", "read however much it prints", "what docker started is left running": KILLED |
| M14 (Codex, medium) `..`를 Python과 Compose가 다르게 푼다 | 고침. 종류: 개발 directory를 정하는 모든 길(`up`, `code`, `down`). `.`·`..`·빈 토막·끝의 `/`가 없는 경로만 받는다. Claude N2의 첫째(`abspath` 줄에 test가 없다)도 이것으로 닫았다 | "what abspath makes of it", "may have . and .. segments", "may have empty segments": KILLED |
| L22 (Codex, low) 덮어쓴 이름, 끝 공백 | 고침: 두 값을 다 찾고, 다듬기 전에 찾고, 양 끝 공백을 뗀 꼴도 찾는다 | "one value of a name only", "trimmed before it is looked through", "without the white space at its ends": KILLED |
| L26 (Codex, low) 덮어 가린 merge 값 | 고침: `<<`는 alias로만. 파일의 모든 글자가 model 어딘가에 있다 | "a merge of a mapping written in place is read": KILLED |
| L27 (Codex, low) 빈 merge 뒤의 merge, 값 없는 key, escape된 NUL | 고침: merge는 하나, 적힌 파일의 값 없는 key는 문제, 큰따옴표 안 escape 거부, port·mount의 NUL 거부 | "a second merge after one of an empty mapping", "a key with no value is taken for an absent one", "an escape in a double-quoted scalar is read", "a NUL passes for a variable": KILLED |
| L28 (Codex, low) suite가 import에서 멈춘다 | 고침(M10의 일부) | "the suite reads compose.yaml as UTF-8 at import …", "the suite stops at import when a block …": KILLED |
| L29 (Codex, low) test가 지키지 않는 조건 넷 | 고침: 넷 모두에 test | "dependency: an option nobody listed", "volume: one that is not declared", "a second merge is read", "look only at the rendering without a profile": KILLED |
| L30 (Codex, low) probe가 `docker ps`의 실패를 0개로 센다 | 고침(`f086e9b`): 실패하면 기대와 다른 것으로 센다 | 재는 script의 결함이라 변형은 없다 |
| L31 (Codex, low) 4차 출력의 label이 잘렸다 | 재현했다: 4차 출력(`4f495ae`)의 label과 test 이름을 `d678ac2`의 정의에 대 보니 정의와 다른 42개 가운데 30개가 정의에서 끝의 글자 `t` 하나만 빠진 것이고, 나머지 12개는 실행 중에 만들어지는 이름이라 글자로 대 보지 못했다. 빠진 것이 늘 줄 끝의 `t`이므로, 출력을 다듬을 때 줄 끝에서 지운 글자의 집합에 `t`가 들어 있었던 것으로 본다(tab을 적으려다). 그 도구는 남아 있지 않아 확인하지 못했다. 4차 출력은 손으로 되살리지 않는다: 기록을 손으로 고치는 일이 이 결함을 만들었다. 수는 그대로 맞다(Codex도 그렇게 적었다). 5차 출력은 공백·tab·CR만 지웠고, label과 test 이름을 HEAD의 정의에 대 보았다: mutation_compose_check_5.txt — 115 labels, 0 not as defined; 0 test names, 0 not as defined. mutation_compose_checker_5.txt — 261 labels, 0 not as defined; 425 test names, 0 not as defined. mutation_browser_tls_5.txt — 16 labels, 0 not as defined; 22 test names, 0 not as defined. | — |
| L32 (Codex, low) mount 실패의 내력이 맞지 않는다 | 고침: 넷째 절의 문장을 바로잡았다(그 자리에 표시) | — |
| L33 (Codex, low) = N3 (Claude, low) `test-compose`의 간헐 실패 | 한계로 기록. 비교는 느슨하게 하지 않았다. 아래 "`/host_mnt`"와 ADR-025 한계 3 | — |
| N2 (Claude, low) 빼도 통과하는 조건 셋 | 첫째(`abspath`)는 M14로 고쳤다. 둘째(DEL)는 주석 안의 DEL을 변형 표에 넣어 묶었다(값 안의 DEL은 값이 달라 원래 거부된다). 셋째(`render()`의 stderr `PIPE`)는 결과가 같아 고치지 않았다(ADR-025 한계 2) | "the reader takes DEL": KILLED |
| L21·R2 context 문서 | 손대지 않았다(조정하는 세션이 다시 쓴다) | — |

**`/host_mnt`** (L33·N3). 4차의 첫 `make test-compose`가 실패한 까닭은 Docker가 DB의 `db-pass` bind mount source를 `/host_mnt/private<TMPDIR>…`로 적은 것이다. 같은 directory의 control mount는 기대한 경로였다. 그 실행 때 이 host에서 다른 검증이 함께 돌고 있었다(조정하는 세션이 알린 사실이다. 이 task의 4차 명령끼리는 머리줄의 시각으로 보아 차례로 돌았다: `make check` 14:56:45Z부터 83초, `docs-check`와 `test-compose` 14:58:08Z, `supply-chain` 14:59:07Z). 이번에 잰 것: `probe_host_mnt.py`가 갓 쓴 파일과 directory를 bind mount한 container를 `docker run`과 `docker compose up`으로 20번씩 띄우고 `docker inspect`의 source를 세었다: 20번 docker compose up: /data/dir: as given; 20번 docker compose up: /run/db-pass: as given; 20번 docker run: /data/dir: as given; 20번 docker run: /run/db-pass: as given; 20번 docker run: /run/unresolved: as given. 같은 commit의 `make test-compose`도 통과했다. 재현하지 못했으므로 원인은 아직 모른다(6차에 바로잡았다: 6차의 reviewer는 12회 가운데 3회 재현했다. 아래 "`/host_mnt` 기록의 정정"). 좁힌 것은 이것이다: 갓 쓴 파일인지, `docker run`인지 Compose인지, `/private`를 푼 경로인지는 혼자서는 그것을 일으키지 않는다(load가 높은 이 host에서). 비교는 그대로 엄격하다. `/host_mnt`를 받아 주면 그 접두어가 붙은 다른 경로도 받게 된다.

**CI와 수용 기준의 "Linux 실행 smoke"** (Claude N3에 딸린 관찰). `.github/workflows/ci.yml`의 Linux job은 `make check`(그 안의 `compose-check`가 렌더링까지 본다), Linux amd64 binary 둘의 `version`, `make supply-chain`, `make test-integration`, `make test-e2e`(Linux amd64 binary를 실제로 띄운다), PR에서 `make contract-breaking`을 돌린다. `make test-compose`는 돌리지 않는다(`Makefile`의 `test-compose`는 `compose-build`와 `compose.py smoke`다). ADR-025는 처음부터 그렇게 정했다: NAS runner는 root인 container이고 bind mount의 host 경로가 job과 달라 Compose smoke는 로컬 계정에서 한다, 그 runner의 Engine 24.0.2로는 이 배포를 띄우지 않는다(한계 3). 그래서 Linux에서 실행되는 것은 binary(CI)와, macOS의 Docker Desktop VM 안의 Linux arm64 container(로컬 smoke)다. **Compose 배포를 Linux host에서 띄우는 smoke는 어디서도 돌지 않는다.** 수용 기준이 그것을 뜻한다면 채워지지 않았다. 채우려면 Engine 28 이상, bind mount의 host 경로가 job과 같은 runner, workflow 변경이 있어야 한다: 모두 사용자의 명시 승인 대상이다(ADR-025 "승인받는 것"의 (2)). workflow는 바꾸지 않았다. 또 이 task의 수정 commit(`6a1e0c0`부터)은 모두 아직 CI를 거치지 않았다.

gate 파일의 변경: `scripts/compose.py`, `scripts/compose_test.py`, 재는 script 셋(ADR-025 "승인받는 것"). `Makefile`, `scripts/ci-preflight.sh`, `.github/workflows/`, `policies/`, `prompts/`, `db/migrations/`, AGENTS.md·CLAUDE.md·GEMINI.md는 바꾸지 않았다.

돌리지 않은 것: `make test-integration`, `make contract-breaking`(이번 변경이 닿지 않는다), Linux와 CI의 모든 것, NAS runner의 Compose plugin, Compose 5.3.1 밖의 version, Python 3.12. Python 3.11.18에서는 `compose_test.py`(61건 OK)와 `compose.py check`(PASS)를 `f5e1c01`이 될 작업 tree에서(그 뒤 `fd33f02`가 operator의 중복 검사 한 줄을 뺐다) 돌렸고 출력은 두지 않았다.

## 여섯째 round: 결함의 분류와 줄이기 · Claude Code (claude-opus-5-5) · 2026-12-22

`937828c..fa98b8e`를 본 리뷰 둘의 보고서다. Codex CLI는 FAIL로 high 1(H1), medium 6(M12·M13·M14의 남은 부분, M15, M16, M17), low 7(L22, L27–L30, L33, L34)을 냈다. 새 문맥의 Claude reviewer도 FAIL로 medium 1(D1), low 7(D2–D7, R2)을 냈다. 다섯 round 동안 수정마다 리뷰할 표면이 늘었다. 그래서 이번에는 code를 고치기 전에 열린 결함을 아래 셋으로 나누고, task의 범위를 줄이는 쪽으로 처리한다.

- (가): 수용 기준에 필요한 동작의 결함이다. 수용 기준은 개발용 단일 host Compose 배포가 뜨는 것, 검사가 위험한 설정을 거부하는 것, CI가 통과하는 것이다(`context/ACTIVE_TASKS.yaml` P1-006, `docs/P1_PLAN.md` 9, `docs/TRACEABILITY.csv`의 AT-028 줄).
- (나): 2–5차 수정이 수용 기준 밖에서 더한 강화의 결함이다.
- (다): 이 task가 바꾸지 않은 동작의 결함이다.

(나)라도 빼면 이 task가 넣은 결함이 다시 열리는 것은 (가)로 다룬다. 그런 결함은 셋이다: 설정 값이나 비밀값이 출력에 실리는 길, 검사가 거부해야 할 배포를 띄우는 길, 다른 배포를 고르거나 지우는 길. `scripts/compose.py`와 `scripts/compose_test.py`는 처음부터 이 task가 넣었다(`820a49f`). "넣은 commit"은 `git blame fa98b8e`로 본 것이다.

| 결함 | 넣은 commit (그 강화가 고치려던 원래 결함과 그 출처) | 분류 | 처리 |
|---|---|---|---|
| H1 (Codex, high) = D1 (Claude, medium): 새 test class `Deploy`가 uid 0에서 실패한다. NAS runner(root)의 `make check`가 멈춘다 | `f5e1c01`의 `Deploy` | (가) CI 통과 | 고친다 |
| M12 남은 부분 (Codex, medium) = D3 (Claude, low): `Stack.vet`이 검사하지 않은 bytes를 받은 것으로 기억할 수 있다. D7의 Y2도 같은 자리다 | `f5e1c01`의 `Stack.vet`. 원래 결함은 4차 M12다: teardown이 거부된 파일로 Compose를 불러 Compose의 말(파일의 값)을 되풀이했다. teardown은 `820a49f`가 넣었다 | (나)이지만 빼면 값이 출력에 실리는 길이 다시 열린다 → (가) | 더 단순한 규칙으로 고친다: 한 번 읽은 bytes를 그대로 적힌 꼴의 검사에 준다 |
| M13 남은 부분 (Codex, medium): suite가 크기 한도 없이 파일을 읽는다. `check`가 적힌 꼴이 거부한 파일도 렌더링한다(30단 alias에 122초) | `f5e1c01`의 크기 한도. 원래 결함은 4차 M13(alias가 만드는 2^n walk)이고, walk는 `19fb442`가 넣었다 | (나) | 더 단순한 규칙: suite는 reader만큼만 읽는다. 적힌 꼴이 거부한 파일은 렌더링하지 않는다 |
| M14 남은 부분 (Codex, medium): `AEOS_DEV_DIR=''`가 기본 배포를 고른다 | `f5e1c01`의 `dev_dir()` (`or`). 원래 결함은 4차 M14(`..`를 Python과 Compose가 다르게 푼다)이고, 그 길은 `19fb442`가 넣었다 | 다른 배포를 고르는 길 → (가) | 고친다: 빈 값은 거부한다 |
| M15 (Codex, medium): `bounded()`가 자식이 끝나기 전에 timer를 푼다. D5 (Claude, low): interrupt를 받으면 한도가 풀리고 자식이 남는다 | `f5e1c01`의 `bounded()`. 원래 결함은 Compose 자신이 alias 폭탄에서 끝나지 않는 것이다. 이 task가 넣은 결함은 아니고, 이 task의 `check`가 거부된 파일도 Compose에 줘서 닿은 길이다 | (나) | 뺀다: Compose는 적힌 꼴이 받은 파일만 렌더링하고, 그런 파일은 펼친 값이 2,000개 이하다. 렌더링은 4차의 `sp.run`으로 돌아간다 |
| M16 (Codex, medium) = D4 (Claude, low): teardown이 실패했을 때 알려 주는 명령이 돌지 않는다 | `f5e1c01`의 `take_down()` 문구 | (나) | 더 단순하게: 돌릴 수 없는 명령을 싣지 않고, 남은 project 이름과 그것을 찾는 방법만 알린다 |
| M17 (Codex, medium): `probe_host_mnt.py`가 다른 실행의 container를 지울 수 있다. L30의 그 script 부분도 같다 | `f086e9b` (재는 script) | (나) 재는 도구 | 뺀다 (`git rm`). 그 출력 `probe_host_mnt_5.txt`는 5차의 기록으로 둔다 |
| L30 (Codex, low): `probe_compose_errors.py` 5차 절의 "남은 process 0"이 `ps`의 실패도 0으로 센다 | `f086e9b`의 `fifth()` | (나) 재는 도구 | 뺀다: `fifth()` 절. 그 경우들은 suite의 test가 본다 |
| L22 남은 부분 (Codex, low): 두 환경 값이 겹치면 하나가 보인다 | `19fb442`의 `quiet()` 치환 | 값이 출력에 실리는 길 → (가) | 고친다: 원래 글에서 찾은 범위를 합쳐 한 번에 가린다 |
| L27 남은 부분 (Codex, low) = D6 (Claude, low): anchor 뒤의 alias(`&b *a`)가 값 자리에서 읽힌다. `loopback: false`, `postgres: []`, 값 없는 network `name`, `driver_opts: false`는 적힌 꼴을 통과한다 | `f5e1c01`의 alias 규칙. network·volume 검사는 `933a962`부터다 | (나) | anchor 뒤의 alias는 ADR이 적은 규칙대로 거부한다(줄 순서만 바꾼다). 나머지 넷은 한계로 둔다: 렌더링이 거부한다(Codex가 실제 Compose로 확인) |
| L28 남은 부분 (Codex, low): 파일이 없으면 suite가 import에서 멈춘다 | `f5e1c01` | (나) | 한계: 닫힌 쪽으로 멈추고 경로만 찍는다 |
| L29 (Codex, low)와 D7 (Claude, low): 빼도 test가 실패하지 않는 조건 | 여러 곳 | 자리마다 | Y2(M12와 함께)와 Y23(H1과 함께)은 test를 둔다. Y17은 D6의 test가 덮는다. 렌더링 한도와 stderr `PIPE`, Y11은 `bounded()`와 함께 빠진다. 나머지(다시 읽는 한도, merge 대상의 mapping 검사, teardown 처리기, Y3, Y5, Y14, Y21, Y24, Y25)는 한계로 둔다 |
| L33 (Codex, low) = D2 (Claude, low): `/host_mnt`로 `make test-compose`가 거짓으로 실패한다(Claude가 smoke 12회 가운데 3회 재현) | 비교는 `933a962`부터 | (가) 배포 검증의 거짓 실패 | 한계: 비교는 느슨하게 하지 않는다. 기록을 사실대로 고친다 |
| L34 (Codex, low): `probe_compose_errors_at_937828c.txt`의 머리줄에 절대 경로가 남았다 | 5차 증거(`0100a50`) | (나) 증거 | 고친다: 그 줄의 경로를 자리표시로 바꾼다 |
| R2 (Claude, low, 이월): context 문서 셋이 낡았다 | — | — | 이 round에서 손대지 않는다(조정하는 세션이 한다) |

(다)는 없다. 열린 결함은 모두 이 task가 넣은 code나 증거에 있다.

표의 줄로 센 수: (가) 5(H1=D1, M12 남은 부분=D3, M14 남은 부분, L22 남은 부분, L33=D2), (나) 9(M13 남은 부분, M15=D5, M16=D4, M17, L30, L27 남은 부분=D6, L28 남은 부분, L29·D7, L34), (다) 0, 이월 1(R2). L29·D7 안에서 Y2와 Y23은 (가)의 수정에 딸린다.

### 여섯째 round: 고친 것, 뺀 것, 한계로 둔 것

commit은 분류 `3adc3b3`, code와 문서 `4f91a00`, 재는 script `9119605`, Linux container에서 suite를 돌리는 script `96a4818`, Compose 파일 변형 script의 기준 `9f818fd`, 그리고 이 기록이다. `probe_host_mnt.py`를 지운 것은 `9119605`가 아니라 `4f91a00`에 들어갔다: 지우는 명령을 code commit 전에 stage했다. 고쳐 쓰지는 않았다(amend 금지).

`scripts/compose.py`, `scripts/compose_test.py`와 재는 script를 합쳐 `fa98b8e`보다 줄었다: `git diff --stat fa98b8e 9119605`로 147줄을 더하고 215줄을 지웠다. 지운 `probe_host_mnt.py` 82줄은 이 수에 들지 않는다.

**(가)를 고친 것과 그 test.** 수정을 뺀 변형은 모두 test를 실패시켰다(`mutation_compose_checker_6.txt`).

| 결함 | 수정 | test | 수정을 뺀 변형 |
|---|---|---|---|
| H1 = D1 | `Deploy`가 uid 1000을 흉내 내고 `private()`를 통과시킨다. root 거부는 따로 test한다 | `test_root_is_refused_before_anything`(네 action), root인 Linux container의 suite 전체 | "the suite deploys as root and root is let deploy (H1, D1, Y23)": KILLED. 수정을 빼고 root에서 돌린 suite는 실패 4, 오류 1(`compose_suite_linux_6.txt`) |
| M12 남은 부분 = D3, Y2 | `refuse_a_changed_file(stack, data)`: 읽은 bytes를 적힌 꼴로 검사한다. 거부된 글자는 기억하지 않는다 | `test_what_is_remembered_is_what_was_checked` | "… the file read again, not the bytes remembered (M12, D3)", "a refused text is remembered before it is checked (Y2)": KILLED |
| M14 남은 부분 | `os.environ.get('AEOS_DEV_DIR', default)`: 빈 값은 끝의 `/`로 거부된다 | `test_a_development_directory_…_is_refused`에 `''` | "AEOS_DEV_DIR set to nothing is the default deployment (M14)": KILLED |
| L22 남은 부분 | 원래 글에서 모든 꼴의 자리를 찾아 겹치는 자리를 합쳐 가린다 | `test_two_values_that_overlap_are_both_hidden` | "quiet hides one value after another, so an overlapping one stays (L22)": KILLED |
| L33 = D2 | 고치지 않았다. 비교는 그대로다. 기록을 사실대로 고쳤다(아래) | — | — |

**(나)를 줄인 것.**

| 결함 | 처리 | 남은 것 |
|---|---|---|
| M13 남은 부분 | 더 단순한 규칙: `check`는 적힌 꼴이 거부한 파일을 렌더링하지 않는다(`test_a_file_refused_as_written_is_not_given_to_compose`, 변형 "a file refused as written is given to docker compose (M13)": KILLED). suite는 reader만큼(`vetted_text()`)만 읽는다 | 커밋된 파일에서는 suite가 전부 읽든 한도만큼 읽든 같다: 변형으로 가릴 수 없다 |
| M15 = D5 | 뺐다: `bounded()`, `RENDER_SECONDS`, `RENDER_LARGEST`와 그 test 둘, 변형 셋 | Compose가 받는 파일은 적힌 꼴이 받은 것뿐이다(ADR-025 6차 절) |
| M16 = D4 | 더 단순하게: 돌지 않는 Compose 명령을 싣지 않고 project 이름과 container를 찾는 명령만 싣는다 | 변형 "… a Compose command that cannot run (M16, D4)": KILLED |
| M17, L30(`probe_host_mnt.py`) | 뺐다 | `probe_host_mnt_5.txt`는 5차의 기록으로 남는다 |
| L30(`probe_compose_errors.py`) | 뺐다: `fifth()` 절 | `compose_errors_5.txt`는 5차의 기록으로 남는다 |
| L27 = D6 | anchor 뒤의 alias도 거부한다(줄 순서). test는 `test_what_aliases_and_merges_make_is_bounded`의 한 경우 | 변형 "an alias after an anchor is read (L27, D6)": KILLED. 적힌 꼴을 통과하는 다른 꼴 넷은 한계(ADR-025 한계 2) |
| L28 남은 부분 | 한계 | 파일이 없으면 import에서 멈춘다(경로와 종류만) |
| L29, D7 | Y2·Y23은 (가)에서, Y17은 L27에서 test를 두었다. 렌더링 한도·`PIPE`·Y11은 `bounded()`와 함께 빠졌다 | 나머지는 한계(ADR-025 한계 2) |
| L34 | 고쳤다: `probe_compose_errors_at_937828c.txt`의 머리줄 두 경로를 자리표시로 바꿨다. 그 출력을 만든 도구(scratchpad의 `record.py`)가 머리줄을 자리표시로 바꾸지 않았다. 지금은 바꾼다 | 줄 끝 공백 말고 손으로 고친 것은 이 한 줄이다 |
| gate 묶음의 변형 하나 | 거뒀다: "the gate: what compose says of a file it refused is kept and repeated" | gate의 파일은 모두 적힌 꼴에서 거부돼 Compose에 가지 않는다. 같은 변형을 unit test 묶음이 죽인다 |

**뺀 강화와 남긴 결함: 새 task 제안.** 이 task의 수용 기준에 필요하지 않다. 하려면 사용자가 정해 `context/ACTIVE_TASKS.yaml`에 넣는다(이 round에서는 그 파일을 건드리지 않았다).

1. *Compose 렌더링에 시간과 크기 한도* (5차의 `bounded()`). 옮겨 간 결함: Codex M15(timer가 자식이 끝나기 전에 풀린다), Claude D5(interrupt에 한도가 풀리고 자식이 남는다), Codex L29의 렌더링 한도 변형 둘, 5차 한계 2의 stderr `PIPE`(Codex: 1 MiB를 stderr로 쓰면 `PIPE` 변형이 멈춘다), Claude D7의 Y11. 지금은 적힌 꼴이 받은 파일만 렌더링하므로 필요하지 않다. 다른 `-f` 파일이나 다른 Compose version까지 볼 때 다시 따진다.
2. *적힌 꼴 reader를 렌더링 없이도 Compose와 같게* (`--file-only`의 정밀도). 옮겨 간 결함: Codex L27의 넷(`loopback: false`, `postgres: []`, 값 없는 network `name`, `driver_opts: false`), Codex L29의 merge 대상 mapping 검사. CI와 `dev-up`은 렌더링도 보므로 그 넷은 거부된다.
3. *suite의 시작과 남은 변형* (test의 정밀도). 옮겨 간 결함: Codex L28(파일이 없으면 import에서 멈춘다), Codex L29의 `LARGEST + 1` 다시 읽기와 teardown 처리기, Claude D7의 Y3·Y5·Y14·Y21·Y24·Y25.
4. *`/host_mnt` 거짓 실패의 원인* (Docker Desktop). 옮겨 간 결함: Codex L33, Claude D2. 비교를 느슨하게 하지 않고 원인을 찾는 일이다. 거짓 실패를 줄이려면 비교를 바꾸는 쪽(예: `HostConfig.Binds`와 mount를 함께 보는 것)을 따로 정해야 한다.
5. *재는 도구의 Docker 정리* (뺀 `probe_host_mnt.py`, `fifth()`). 옮겨 간 결함: Codex M17, Codex L30의 두 자리. 다시 둔다면 실행마다 고유한 이름을 쓰고 자기가 만든 것만 지우고, Docker의 실패를 실패로 센다.
6. (다)는 없다. R2(context 문서 셋)는 조정하는 세션이 한다.

**`/host_mnt` 기록의 정정** (D2). 앞 절들은 "한 번 거짓으로 실패한 적이 있다", "재현하지 못했다", "`/host_mnt`는 한 번도 나오지 않았다"고 적었다. 그것은 내 측정으로는 사실이었다: 4차의 첫 실행에서 한 번 나왔고, 5차에는 다섯째 절의 probe와 smoke에서 나오지 않았다. 6차의 Claude reviewer는 `fa98b8e`에서 `make test-compose` 1회와 smoke 11회 가운데 3회 재현했다. load average는 120–250이었다. 그래서 이 Mac에서 `make test-compose`의 거짓 실패는 드문 일이 아니다. 5차의 probe는 작은 container로 쟀기 때문에 이 현상을 내지 못했다. 원인은 모른다. 다섯째 절의 그 문장에 이 정정을 가리키는 표시를 달았다.

**검증** (깨끗한 tree, 한 번에 하나씩. code는 `4f91a00`과 같고, 그 뒤 commit은 재는 script뿐이다). 첫 `mutation_compose_check.py`는 `96a4818`에서 exit 1, 115건 가운데 105건이 살아남았다: 6차의 규칙대로 `check`가 적힌 꼴이 거부한 파일을 렌더링하지 않아서, "렌더링도 거부했는가"를 `check`의 출력에서 찾던 script의 기준이 맞지 않게 됐다. 파일은 모두 거부됐다. script가 렌더링을 따로 묻게 고치고(`9f818fd`) 다시 돌렸다. 두 출력 모두 둔다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | `96a4818`: exit 0, 43s: Ran 62 tests in 22.173s, PASS compose check | `make_check_6.txt` |
| `sh context/evidence/P1-006/suite_in_linux_container.sh` (root, uid 1000, 수정을 뺀 root) | `96a4818`: exit 0, 19s: root: OK (skipped=8); OK (skipped=8); FAILED (failures=4, errors=1, skipped=8) | `compose_suite_linux_6.txt` |
| `mise exec -- make docs-check` | `96a4818`: exit 0, 0s: PASS | `docs_check_6.txt` |
| `env AEOS_TEST_OWNER=p1-006-fix mise exec -- make test-compose` | `96a4818`: exit 0, 66s: PASS Linux control, embedded console, DB and two native mTLS Workers | `test_compose_6.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_check.py` (`96a4818`: 고치기 전의 script) | `96a4818`: exit 1, 32s: 115 mutations, 105 survived | `mutation_compose_check_6_at_96a4818.txt` |
| 같은 명령 (`9f818fd`: 렌더링을 따로 묻게 고친 script) | `9f818fd`: exit 0, 36s: 115 mutations, 0 survived | `mutation_compose_check_6.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_checker.py` | `96a4818`: exit 0, 482s: 265 changes to scripts/compose.py and scripts/compose_test.py, 0 survived | `mutation_compose_checker_6.txt` |
| `python3 -I context/evidence/P1-006/probe_compose_errors.py` | `96a4818`: exit 0, 19s: 0 not as expected | `compose_errors_6.txt` |

돌리지 않은 것:
- `make supply-chain`, `make test-e2e`, `make test-integration`, `make contract-breaking`, `mutation_browser_tls.py`, `mutation_compose_smoke.py`. Go, web, `deploy/`, workflow는 이 round에서 바뀌지 않았다. smoke는 `make test-compose`가 돌린다.
- 실제 CI. push하지 않았다.
- docker가 있는 root인 Linux에서의 렌더링 test 여덟. container에는 docker가 없어 그 여덟은 skip됐다.
- Python 3.11.

## 일곱째 round: 뿌리를 없앤다 · Claude Code (claude-opus-5-5) · 2026-12-22

`fa98b8e..70713f6`을 본 리뷰 둘의 보고서다. Codex CLI는 FAIL로 medium 3(M12, M13, M18), low 5(L22, L35, L36, L37, L38)를 냈다. 새 문맥의 Claude reviewer도 FAIL로 medium 1(E1), low 3(E2, E3, R2)을 냈다. 둘 다 6차의 H1/D1과 그 밖의 6차 수정을 닫혔다고 보았다. 남은 medium 가운데 셋(M12, M13, M18)과 E2는 두 뿌리에서 나왔다. 이 script의 reader가 anchor·alias·merge를 Compose와 같게 해석해야 한다는 것, 그리고 검사한 글자와 Compose가 읽는 글자가 서로 다른 읽기에서 오고 그 결과를 기억한다는 것이다. 이번에는 사례를 하나 더 막지 않고 그 뿌리를 없앴다(ADR-025 7차 절).

분류는 6차의 기준 그대로다. M12, M13, M18은 검사가 거부해야 할 배포를 띄우거나 Compose를 세우는 길이라 (가)로, E1은 조정하는 세션의 지시대로 (가)로 다뤘다. 리뷰 둘의 등급이 다른 같은 결함은 없다. E2는 M13과 같은 자리이고 Codex가 medium으로 냈으므로 medium으로 다뤘다.

| 결함 | 분류 | 처리 | test | 그것을 뺀 변형 (`mutation_compose_checker_7.txt`) |
|---|---|---|---|---|
| M18 (Codex, medium): anchor 이름을 다시 쓰면 적힌 꼴은 받고 Compose는 끝나지 않는다 | (가) 뿌리 1 | `compose.yaml`을 anchor·alias·merge 없이 풀어 적었다. reader는 그 셋을 그 줄에서 거부한다. alias를 펴고 세는 code, 값 2,000, anchor 순서 규칙, `x-process` 비교를 지웠다 | `test_anchors_aliases_and_merges_are_refused_whole`(`MUTATIONS`의 M18 일곱), `probe_compose_errors.py`의 "an anchor name given twice" | "an anchor or an alias is read as a plain scalar would be (M18)", "a merge is read as any other key would be (M18)": KILLED |
| M13 (Codex, medium) = E2 (Claude, low): suite의 `Rendered`와 smoke의 `running_problems()`가 적힌 꼴이 거부한 파일을 렌더링한다 | (가) 뿌리 1 | `Rendered`는 커밋된 bytes만, 적힌 꼴로 받은 뒤 렌더링한다. 적힌 꼴을 깨는 fixture를 렌더링하던 test 넷(`test_the_mutations_compose_can_see_…`, `test_a_check_in_one_environment_…`, `test_no_value_of_a_refused_file_…`, `test_a_variable_of_the_environment_…`)을 지웠다: 그것이 보던 것은 `RENDERED_MUTATIONS`·key 변형·`NothingStartsFromARefusedFile`·Diagnostics가 Compose에 깨진 글자를 주지 않고 본다. `running_problems()`는 `accepted_problems`를 지난다. `mutation_compose_check.py`의 렌더링만 묻는 실행도 지웠다 | `test_a_file_refused_as_written_is_not_given_to_compose`, `refused()`의 `rendering_problems.assert_not_called()`, `test_what_compose_renders_is_what_is_held_to_the_allowlist` | "a file refused as written is rendered before up, the operator or a teardown refuses it (L37, M13)", "a file refused as written is given to docker compose (M13)": KILLED |
| M12 (Codex, medium): `vet`의 적힌 꼴 검사는 읽은 bytes를, 렌더링은 다시 읽은 파일을 보고, 그 결과를 기억한다 | (가) 뿌리 2 | 기억과 다시 읽어 견주는 code를 지웠다. 명령마다 한 번 읽은 bytes를 적힌 꼴로 보고, 같은 bytes를 렌더링하고, 같은 bytes를 명령에 stdin으로 준다(`--project-directory`는 `compose.yaml`의 directory). psql은 0600 임시 사본을 읽는다. Compose 5.3.1에서 경로·stdin·0600 사본의 렌더링이 같은 것을 먼저 확인했다(`rendering_before_after_7.txt`) | `test_compose_reads_the_bytes_that_were_checked_and_not_the_file`(검사 뒤 파일을 바꿔도 명령은 검사한 bytes를 받고, 파일은 명령마다 한 번 읽는다), `test_psql_reads_the_checked_bytes_from_a_private_copy`, `make test-compose`(실제 smoke) | "Compose reads compose.yaml itself, not the bytes that were checked (M12)", "the rendering is of the file read again, not of the bytes checked as written (M12)", "psql reads compose.yaml itself …", "the copy psql reads is readable by others (M12)", "a command is not told where relative paths begin (M12)", "the rendering is not told where relative paths begin (M12)": KILLED |
| E1 (Claude, medium): `private()`의 소유자·link, 세 호출, project ID, local socket, Git worktree, 빈 directory를 빼도 suite가 통과한다. ADR-025:91과 `compose_test.py`의 "다른 test가 본다"가 사실이 아니다 | (가) | test class `TheDevelopmentDirectory`(7 test)와 `test_only_a_local_socket_is_used`. 소유자만 흉내 낸다(`as_the_owner`: `os.getuid`와 `Path.lstat`의 uid). `Deploy`도 `private()`를 통째로 넘기지 않고 이것을 쓴다. 문장 둘을 사실대로 고쳤다 | root와 uid 1000의 Linux container에서 모두 통과(`compose_suite_linux_7.txt`) | "private() does not look at the owner/follows a link/the mode/the kind", 세 호출, "any project ID is taken", "a project ID with more around it is taken", local socket, Git worktree, 빈 directory: 열둘 모두 KILLED |
| E3 (Claude, low): Z1 `max(at, stop)`, Z3 `except UnicodeError`, Z12 teardown 문구의 project, Z13 `check`의 끝줄 | (나) | Z1: test. Z3: `Stack`과 `check`가 같은 `bytes_problems`를 쓰게 되어 `test_a_file_that_cannot_be_read_is_a_problem`이 본다. Z12: 안내문 전체를 정규식으로 본다. Z13: 끝줄 문구를 본다 | `test_a_value_inside_a_longer_one_and_a_value_twice_over_itself_are_hidden`, `test_a_smoke_that_failed_…`, `test_the_check_fails_…` | "quiet prints the end of a longer value …(E3 Z1, L37)", "the teardown that failed does not name the project (E3 Z12)": KILLED |
| L22 (Codex, low): 한 꼴이 겹쳐 다시 시작하면(`xyCANARYxy`, `/abcdefgh/` 둘) 둘째가 보인다 | (나) 값이 출력에 실리는 길 | lookahead(`(?=…)`)로 모든 시작 자리를 찾는다. Codex의 두 예는 이제 `<BASE>`, `<V>`로만 나온다 | 위 test의 둘째 경우 | "quiet looks for a value again only where the last one ended (L22)": KILLED |
| L35 (Codex, low): `suite_in_linux_container.sh`가 수정을 뺀 실행의 어떤 0 아닌 status도 받는다 | (나) 재는 도구 | exit 1과 `FAILED (` 줄이 있어야 한다. `docker:cli`의 client와 Compose plugin을 mount해 렌더링 test도 root에서 돈다(skip 0) | — | — |
| L36 (Codex, low): probe의 suite 경우가 시간 초과(124)를 받는다 | (나) 재는 도구 | exit 1과 `FAILED (`를 요구한다 | — | — |
| L37 (Codex, low): 변형 넷이 살아남는다 | (나) | `max(at, stop)`(E3과 같다), container를 찾는 안내, 거부된 lifecycle 파일의 렌더링(M13과 같다), 가짜 renderer의 stderr(file descriptor 2를 잡아 본다) | `test_what_compose_says_of_a_file_is_never_repeated`에 fd 2 | 넷 모두 KILLED("what compose config says goes to the stderr this script was given (L37)" 포함) |
| L38 (Codex, low): ADR-025:91이 root·소유자 test를 부풀린다. `built()`와 context inspect가 root 검사보다 먼저다. `st_uid` 검사를 빼도 통과한다 | (나) | root 검사를 `deploy()`의 맨 앞으로 옮겼다. test는 `built()`와 `docker context inspect`가 불리지 않는 것까지 본다. 소유자는 E1의 test. ADR을 고쳤다 | `test_root_is_refused_before_anything` | "root is looked at after the binary and the Docker endpoint (L38)", "private() does not look at the owner (E1, L38)": KILLED |
| R2 (Claude, low, 이월) | — | 이 round에서도 손대지 않는다(조정하는 세션이 한다) | — | — |

1–2로 사라진 Codex low: L37의 넷 가운데 "거부된 lifecycle 파일의 렌더링"은 뿌리 1의 규칙(`accepted_problems`)으로, Codex가 앞 round에서 한계로 받은 "merge 대상이 mapping인지의 검사"는 merge와 함께 사라졌다. L22·L35·L36·L38과 L37의 나머지 셋은 몇 줄로 고쳤다. 한계나 제안으로 옮긴 low는 없다.

**code의 크기** (`git diff --numstat 70713f6 6f81fd7`): `scripts/compose.py`는 138줄을 더하고 149줄을 지워 1,169줄에서 1,158줄이 되었다. 그 가운데 `read_yaml`은 178줄에서 148줄이다(alias를 펴고 세는 code, 값 2,000, anchor 순서 규칙). 지운 함수는 `Stack.vet`, `vetted_text`, `refuse_a_changed_file`이고, 새 함수는 `file_bytes`, `bytes_problems`, `accepted_problems`, `Stack.given`, `Stack.accepted`다. `scripts/compose_test.py`는 1,482줄에서 1,593줄로 늘었다(443줄을 더하고 332줄을 지웠다): alias·merge·기억의 test 다섯과 적힌 꼴을 깨는 fixture의 렌더링 test 넷을 지웠고, E1의 test 여덟과 M12·M18·E3·L22·L38·L37의 test를 더했다. test는 62개에서 67개다. `deploy/compose/compose.yaml`은 2,874 bytes에서 3,268 bytes다.

**렌더링 비교** (`rendering_before_after_7.txt`, Compose 5.3.1, `compose.py check`의 환경): 6차의 파일(anchor 1, alias 2, merge 2)과 풀어 적은 파일(anchor·alias·merge 0줄)을 두 profile 조합에서 렌더링했다. 풀어 적은 파일은 경로로, stdin에 `--project-directory`로, 0600 사본에 `--project-directory`로 준 셋이 같은 JSON이다(sha256 앞 16자: 없는 profile `5fe66ca559941316`, operator `e5c2db3cc9a9179e`). 6차의 파일은 위쪽 key `x-process`가 더 있고, 그것을 빼면 같은 JSON이다. 곧 `name`·`services`·`networks`·`volumes`가 같다: 배포의 내용은 바뀌지 않았다.

**제안 목록의 정리** (여섯째 round의 제안 1–6):
1. *Compose 렌더링에 시간과 크기 한도*: **뿌리를 없애 필요 없어졌다.** Compose가 받는 것은 이 script가 적힌 꼴로 받은 bytes뿐이고(suite, smoke, `check`, lifecycle 모두), 그 bytes에는 anchor·alias·merge가 없어 alias가 펼치는 크기는 없어졌다. (이 문장은 처음에 "model이 16 KiB의 글자보다 크지 않다"고 적었다: 틀렸다. 16 KiB는 입력의 한도이고 Compose의 렌더링 출력은 그보다 클 수 있다. Codex 7차 리뷰 L44. 렌더링의 시간과 출력에 한도가 없는 것은 ADR-025 한계 2에 적었다.) 다른 `-f` 파일이나 다른 Compose version을 볼 때 다시 따진다는 단서는 그대로다.
2. *적힌 꼴 reader를 렌더링 없이도 Compose와 같게*: 해석 차이 가운데 anchor·alias·merge에서 온 것(merge 대상의 mapping 검사, 5차부터의 alias 규칙)은 **뿌리를 없애 필요 없어졌다**: 그 셋을 쓰지 않고, 쓴 파일은 그 줄에서 거부된다. Codex L27의 넷(`loopback: false`, `postgres: []`, 값 없는 network `name`, `driver_opts: false`)은 남는다: `--file-only`만 받고, 렌더링은 거부한다.
3. *suite의 시작과 남은 변형*: `LARGEST + 1` 다시 읽기는 이제 `test_no_more_than_the_reader_reads_is_read`가 본다. 남은 것은 L28, teardown 처리기, Y3·Y5·Y14·Y21·Y24·Y25다.
4. *`/host_mnt` 거짓 실패의 원인*: 그대로. 이 round의 `make test-compose`는 한 번에 통과했다.
5. *재는 도구의 Docker 정리*: 그대로.

**검증** (깨끗한 tree, 한 번에 하나씩). `bd9e1ad`에서 돌린 첫 `mutation_compose_checker.py`는 exit 1이었다: 281건 가운데 "the rendering is not held to the allowlist" 하나가 살아남았다. 그것을 죽이던 test가 적힌 꼴을 깨는 fixture의 렌더링 test였고 지웠기 때문이다. 커밋된 bytes의 렌더링을 바꿔 보는 test를 더하고(`6f81fd7`. test만 바꿨다) suite를 돌리는 명령을 다시 돌렸다. `bd9e1ad`의 출력은 `_at_bd9e1ad`로 둔다. `make test-compose`, `make docs-check`, `rendering_before_after.py`, `mutation_compose_check.py`는 `bd9e1ad`의 결과다: 그 뒤 바뀐 것은 `scripts/compose_test.py` 하나이고, 그 넷은 suite를 돌리지 않거나(`make test-compose`는 `compose.py smoke`다) suite의 `MUTATIONS`만 읽는다.

| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | `6f81fd7`: exit 0, 23s: Ran 67 tests, OK, PASS compose check(Compose 5.3.1로 렌더링). `bd9e1ad`: exit 0, 20s, Ran 66 tests | `make_check_7.txt`, `make_check_7_at_bd9e1ad.txt` |
| `sh context/evidence/P1-006/suite_in_linux_container.sh` (root, uid 1000, 수정을 뺀 root. `docker:cli`의 client와 Compose 5.8.1을 mount, daemon 없음) | `6f81fd7`: exit 0, 34s: root Ran 67 OK, uid 1000 Ran 67 OK(skip 0), 수정을 뺀 root FAILED (failures=5, errors=1), "failed as a suite: yes". `bd9e1ad`: exit 0, 같은 꼴(66 test) | `compose_suite_linux_7.txt`, `compose_suite_linux_7_at_bd9e1ad.txt` |
| `mise exec -- make docs-check` | `bd9e1ad`: exit 0, 0s: PASS | `docs_check_7.txt` |
| `env AEOS_TEST_OWNER=p1-006-fix mise exec -- make test-compose` | `bd9e1ad`: exit 0, 37s: PASS Linux control, embedded console, DB and two native mTLS Workers(stdin으로 준 `up`·`run`·`ps`·`down`, 사본으로 준 psql) | `test_compose_7.txt` |
| `python3 -I context/evidence/P1-006/rendering_before_after.py 70713f6` | `bd9e1ad`: exit 0, 1s: PASS(위 렌더링 비교) | `rendering_before_after_7.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_check.py` | `bd9e1ad`: exit 0, 12s: 121 mutations, 0 survived | `mutation_compose_check_7.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_checker.py` | `bd9e1ad`: exit 1, 160s: 281 changes, 1 survived("the rendering is not held to the allowlist"). `6f81fd7`: exit 0, 281s: 281 changes, 0 survived | `mutation_compose_checker_7_at_bd9e1ad.txt`, `mutation_compose_checker_7.txt` |
| `python3 -I context/evidence/P1-006/probe_compose_errors.py` | `6f81fd7`: exit 0, 15s: 0 not as expected(suite 경우 둘은 exit 1과 `FAILED (`). `bd9e1ad`: exit 0 | `compose_errors_7.txt`, `compose_errors_7_at_bd9e1ad.txt` |
| `git diff --check 70713f6 HEAD` | 이 기록의 commit 뒤에 돌린다: 보고에 적는다 | — |

`make test-e2e`와 `make supply-chain`은 `deploy/compose/compose.yaml`을 읽지 않는다(`scripts/test-e2e.sh`, `scripts/supply-chain.sh`에 그 경로나 `compose`가 없다). 그래서 돌리지 않았다.

돌리지 않은 것:
- `make supply-chain`, `make test-e2e`(위), `make test-integration`, `make contract-breaking`, `mutation_browser_tls.py`, `mutation_compose_smoke.py`(고치기만 했다: control의 `user` 줄을 바꾸는 꼴. 이 Mac의 checkout 파일을 고쳐 smoke를 띄우는 script다). Go, web, workflow는 이 round에서 바뀌지 않았다.
- 실제 CI. push하지 않았다.
- Python 3.11은 개발 중에 `/opt/homebrew/bin/python3.11`로 suite를 한 번 돌렸다(`937d80e` 전의 작업 tree, 66 test OK). 출력은 두지 않았다.
- Compose 5.3.1과 5.8.1(container) 밖의 version에서 stdin과 `--project-directory`로 준 렌더링.

이 round에 만든 Docker 자원: `suite_in_linux_container.sh`의 container(`--rm`, label `aeos.owner=p1-006-fix`)와 `docker:cli`에서 binary를 꺼낸 container(같은 label, 지웠다), `make test-compose`의 smoke project(volume까지 내렸다). 끝난 뒤 그 label의 container는 0이다. `docker:cli` image는 이 round에 pull했고 끝에 지웠다.

## 열린 low · 2026-12-22

`f418d8e`의 두 리뷰(둘 다 PASS)가 낸 low 가운데 고치지 않고 기록만 하는 것. 원문은 리뷰 보고서(`P1-006_fix_codex_7`, `P1-006_claude_8`)다. test의 정밀도에 드는 것은 제안 task P1-006B가 함께 본다.

| low | 무엇 | 처리 |
|---|---|---|
| L39 (Codex) | 검사한 bytes를 Compose에 주는 길의 test가 그 길 전체를 지키지 않는다: `render()`·`Stack.sql()`·`check_problems()`가 다시 읽은 bytes를 쓰거나, `call()`이 빈 bytes를 쓰거나, 명령의 환경·psql 출력 정책을 빼도 suite가 통과한다 | 열림. 동작은 맞다 |
| L40 (Codex) | smoke의 점검과 suite의 렌더링 앞 검사(`accepted_problems`)를 바꾸거나 빼도 suite가 통과한다 | 열림. 검사는 있다 |
| L41 (Codex) | 개발 directory 조건 가운데 test가 가르지 못하는 것: mode mask `0o040`, `.git` 이름 토막, 고른 directory 자체가 worktree, 중간 link, `aeos-` 접두사 | 열림 |
| L42 (Codex) | local socket test가 `DOCKER_CONTEXT`의 우선과 inspect한 endpoint의 평가를 보지 않는다 | 열림 |
| L43 (Codex) | 풀어 적은 뒤 `MUTATIONS`의 여섯이 의도한 값 비교가 아니라 "key가 두 번" 거부로 죽는다 | 열림. 121건의 거부 자체는 맞다 |
| L44 (Codex) | 16 KiB가 렌더링의 크기를 묶는다는 기록이 틀렸다 | **고쳤다** (`95d2618`): ADR-025 7차 절과 한계 2, 이 README의 제안 1, `compose.py`의 `LARGEST` 주석. 렌더링에 시간과 출력 한도가 없는 것은 한계로 남는다 |
| L45 (Codex) | 새 M18 probe가 원래의 실패(merge 안에서 anchor를 다시 정의)를 재현하지 않는다 | 열림 |
| F1 (Claude) | E3의 Z13(적힌 꼴이 거부한 파일의 `check` 끝줄 문구)이 닫히지 않았는데 기록은 닫혔다고 적었다 | 열림. 문구뿐이다 |
| F2 (Claude) | 새 길에서 빼도 suite가 통과하는 조건 넷(N5, N29, N24, N24b). L39와 겹친다 | 열림 |
| F3 (Claude) | 배포 명령의 `--env-file /dev/null`, 깨끗한 환경, mode의 others bit에 test가 없다 | 열림 |
| F4 (Claude) | ADR-025에 7차에 지운 것을 아직 말하는 문장 | **고쳤다** (`95d2618`): 5차 절에 7차 표시, 한계 2의 낡은 문장 삭제 |
| R2 (Claude, 이월) | context 문서 셋이 낡았다 | 이 branch의 `95d2618`이 썼다 |
| L46 (Codex, 옮긴 diff) | 리뷰 기록에 첫 reviewer의 model이 없다(ADR-027) | **고쳤다**: 리뷰 표에 tool과 model |
| L47 (Codex, 옮긴 diff) | 돌리지 않은 측정의 까닭이 글의 동일함을 과하게 말한다 | **고쳤다**: "main 쪽으로 옮기기"의 "돌리지 않은 것" |
| L48 (Codex, 옮긴 diff) | `No vulnerabilities found.`를 OSV의 것으로 적었다(govulncheck의 것) | **고쳤다**: 검증 표의 supply-chain 줄 |
| G1 (Claude, 옮긴 diff) | base branch가 한 commit 앞에 있다 | base `a50a524`를 merge로 합쳤다(`807b37c`). `base_sha`를 고쳤다 |
| G2 (Claude, 옮긴 diff) | `context/HANDOFF.md`가 P1-006의 최신 인계를 `agent/P1-006-1`이라 적는다 | **고쳤다** |

## main 쪽으로 옮기기 · Claude Code (claude-opus-5-5) · 2026-12-22

P1-006은 P1-004B에 의존한다. P1-004B는 main 위로 옮긴 복구 branch `agent/P1-004B-2`(`de88c86`, main `7f1d88d`를 담는다, PR #30, 승인 대기)에 있다. 그래서 이 task의 변경을 그 branch 위로 옮겼다: branch `agent/P1-006-2`, worktree `.claude/worktrees/P1-006-2`. 리뷰받은 head `agent/P1-006-1`(`f418d8e`)은 그대로 둔다. push하지 않았다.

**방법**: `eedf860`을 base로 한 3-way 한 번. `git commit-tree 'f418d8e^{tree}' -p eedf860`으로 만든 commit(`13c8af2`)을 `git cherry-pick -n`으로 적용했다. 먼저 `git merge-tree --write-tree --name-only --merge-base=eedf860 agent/P1-004B-2 f418d8e`로 쟀고 결과는 같았다.

**commit**: `68f7463`(옮기기와 충돌의 해소), `95d2618`(context 문서, F4·L44의 문장), 그리고 이 증거의 commit. log 줄은 맞출 것이 없었다: 이 task의 새 log 줄(브라우저 listener의 셋)은 오류의 글을 싣지 않고, `TestNoLogCallCarriesAnError`가 통과한다(`make check`). ADR-025는 그래서 바꾸지 않았다(F4·L44 말고).

**충돌과 해소** (넷):
- `cmd/controlplane/main_test.go`: 같은 자리에 양쪽이 test를 하나씩 더했다(P1-004B의 `TestExitCode`, 이 task의 `TestBrowserTLSRequiresAPairAndSecureOrigin`). 서로 독립이라 둘 다 남겼다.
- `context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`, `context/PROJECT_STATUS.md`: hunk마다 `agent/P1-004B-2` 쪽을 남겼다(이 task 쪽은 Codex 때의 낡은 줄). 자동 병합이 P1-004B 항목에 `pull_request` 줄을 한 번 더 넣어 JSON key가 겹쳐서 그 줄을 지웠다. 그래서 `68f7463`에서 세 파일은 `agent/P1-004B-2`와 같고, 이 task의 줄은 `95d2618`이 썼다.

**자동 병합의 확인**: 충돌 넷 말고 `Makefile`, `cmd/controlplane/main.go`, `docs/runbooks/CI_RUNNERS.md`, `docs/security/THREAT_MODEL.md`가 양쪽에서 바뀐 파일이었다. 읽어 보았고 고친 곳은 없다(위 JSON key 하나 말고). `.github/workflows/ci.yml`의 `runs-on`은 `[self-hosted, linux, x64, aeos-linux]`와 `[self-hosted, macOS, ARM64]` 둘뿐이고 OPS-003의 구성 위에 이 task의 단계만 더해졌다. `Makefile`의 `docs-check`에는 #27의 `test_pr_audit.py` 줄이 남아 있다. 이 task가 바꾼 `mise.toml`, `scripts/*`, `docs/TRACEABILITY.csv`, `evals/CASES.json`, `ci.yml`은 `eedf860..de88c86`에서 바뀌지 않았다(양쪽에서 바뀐 파일은 위 여덟뿐이다: `comm -12`로 쟀다).

**두 diff의 대조**: 파일마다 `git diff -U0`의 +/- 줄을 견주었다(hunk 머리줄 제외). `68f7463`에서: `git diff de88c86 68f7463`은 98 파일, `git diff eedf860 f418d8e`는 101 파일. 98 파일 모두 +/- 줄이 같다. 차이 셋은 context 문서 셋이다(위). `95d2618` 뒤에 다른 것은 의도한 것뿐이다: context 문서 셋, `docs/adr/ADR-025.md`와 이 README(F4·L44), `scripts/compose.py`의 주석 6줄(L44. code는 바꾸지 않았다), 그리고 이 증거 commit의 출력 파일.

**검증** (`95d2618`의 깨끗한 tree, 한 번에 하나씩, scratchpad의 기록 도구로. host의 load average는 시작 때 43–49였고 다른 agent의 통합 test가 같이 돌았다. 시간 초과는 없었다).

| 명령 | 결과 | 출력 |
|---|---|---|
| `git fetch origin` | exit 0 | `move_git_fetch.txt` |
| `mise exec -- make check` | exit 0, 313s. compose suite Ran 67 tests OK, PASS compose check(Compose 5.3.1로 두 profile 조합) | `move_make_check.txt` |
| `mise exec -- make docs-check` | exit 0, 69s. PASS(30 policies / 30 trace rows / 30 acceptance cases), Ran 60 tests OK | `move_docs_check.txt` |
| `env AEOS_TEST_OWNER=p1-006-fix mise exec -- make test-compose` | exit 0, 53s. PASS Linux control, embedded console, DB and two native mTLS Workers | `move_test_compose.txt` |
| `mise exec -- make supply-chain` | exit 0, 25s. govulncheck: No vulnerabilities found. OSV: 찾은 것 0(`osv.json`의 `results`가 빈 배열, Codex의 옮긴 diff 리뷰가 읽은 것). SBOM Go 33·npm 501 | `move_supply_chain.txt` |
| `env GOFLAGS='-count=1 -timeout=20m' AEOS_TEST_OWNER=p1-006-rec mise exec -- make test-integration` | exit 0, 1102s. PostgreSQL 18.7, package 21개 모두 ok | `move_test_integration.txt` |
| `mise exec -- make test-e2e` | exit 0, 163s. Chromium 16 passed | `move_test_e2e.txt` |
| `mise exec -- make contract-breaking` | exit 0, 9s. No changes detected(`origin/main` 대비) | `move_contract_breaking.txt` |
| `sh context/evidence/P1-006/suite_in_linux_container.sh` | exit 0, 119s. root Ran 67 OK, uid 1000 Ran 67 OK, 수정을 뺀 root FAILED (failures=5, errors=1), "failed as a suite: yes"(`docker:cli`의 Compose 5.8.1) | `move_compose_suite_linux.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_check.py` | exit 0, 44s. 121 mutations, 0 survived | `move_mutation_compose_check.txt` |
| `python3 -I context/evidence/P1-006/mutation_compose_checker.py` | exit 0, 405s. 281 changes, 0 survived | `move_mutation_compose_checker.txt` |
| `git diff --check agent/P1-004B-2...HEAD` | exit 0, 출력 없음 | `move_diff_check.txt` |

돌리지 않은 것: 실제 CI(push 전), `mutation_browser_tls.py`·`mutation_compose_smoke.py`·`probe_compose_errors.py`·`rendering_before_after.py`(지시된 목록 밖이다. `68f7463`에서는 그 script들과 그것이 부르는 `scripts/compose.py`의 +/- 줄이 리뷰받은 변경과 같았다. 그 뒤 `95d2618`이 `scripts/compose.py`의 주석을 바꿨다(5줄 더하고 3줄 지움): 글은 같지 않고 동작이 같다. `f418d8e`와 이 branch의 `scripts/compose.py`를 `ast.parse`로 읽어 `ast.dump`가 같은 것을 확인했다), Linux host에서의 Compose 배포.

이 절의 Docker 자원: smoke project(label `aeos.owner=p1-006-fix`), 통합 test의 PostgreSQL(owner `p1-006-rec`), suite container(`--rm`). 끝난 뒤 두 label의 container·volume은 0이다. `docker:cli` image는 이 절을 위해 pull했고 끝에 지웠다.
