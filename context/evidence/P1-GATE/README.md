# P1-GATE · 가상 Worker와 실제 Mac 두 대의 smoke (2026-12-22)

`agent/P1-GATE-1`, base `37df047`, REQ-029 / AT-029. **한 호스트에서 실행 1·2·3 통과**. Codex CLI가 smoke를 구현했고(`b4a4fea`) orchestrator(Claude Code)가 실행과 결과를 기록했다(`c792362`). 세 출력은 모두 1차 리뷰 수정 전의 기록이다. PR #39의 `c792362`은 CI를 통과했으나 두 독립 리뷰에서 모두 FAIL이었다. 아래에서 수정 전 측정과 수정 후 검증을 구분한다.

## 실행 1 · 제품 기본 주기

2026-12-22 orchestrator(Claude Code)가 macOS arm64, Docker Desktop에서 실행했다. **실행 1에 쓴 테스트는 어느 commit에도 없다. 저장소에서 같은 판을 재현할 수 없어 참고 기록으로만 둔다.** 아래 명령도 당시의 것이다. [저장한 출력](smoke_run_1.txt). exit **0**, `--- PASS: TestP1GateSmoke (309.41s)`, 패키지 310.007초.

```sh
AEOS_TEST_OWNER=p1-gate-1 mise exec -- scripts/test-integration.sh -v -run '^TestP1GateSmoke$'
```

```text
P1_GATE_METRICS {"controlplane_rss_kib":24912,"heartbeat_rtt_ns":{"count":20,"max":162036000,"median":20922000,"min":6915000,"p95":112920000},"publish_to_applied_ns":10809487000,"worker_a_rss_kib":18976}
```

당시 출력에는 a–f가 통과한 것으로 기록되어 있다.

## 실행 2·3 · 시간 단축 뒤

실행 2·3의 [테스트](../../../internal/gatesmoke/smoke_integration_test.go)는 두 Worker의 등록·연결, 게시·적용, 오래된 부모의 gRPC·REST 거부, 충돌과 양쪽 변경 보존, 오프라인 재수렴을 확인했다. 게시된 5개 revision의 파일명과 내용 hash를 모두 대조했다. `auth.json`과 합성 패턴 파일이 게시 이력과 B에 없었지만 당시 검사는 Worker의 로컬 제외와 서버의 경로 거부를 구분하지 못했다. 폐기 뒤 종료와 재시도 거부도 확인했으나 처음 종료하기 전의 자동 재접속은 배제할 수 없다. 합성 패턴은 서버 검사에 보냈으며 검사 중 임시 저장 여부는 검증하지 않았다. f의 RSS는 해당 시점 Control Plane과 A의 값이다. DB·Web 포함 idle 합계나 최대 사용량은 알 수 없다.

2026-12-22, `b4a4fea`의 파일, 같은 기계(macOS arm64, Docker Desktop). 그때 다른 worktree의 test가 같이 돌고 있었다(load average 25–30).

| 실행 | 명령 | exit | 걸린 시간 | 출력 |
|---|---|---|---|---|
| 2 (기본, `long=false`: test 전용 진입점, 조회 1초) | `AEOS_TEST_OWNER=p1-gate-1 mise exec -- scripts/test-integration.sh -v -run '^TestP1GateSmoke$'` | 0 | `--- PASS: TestP1GateSmoke (46.57s)` | [smoke_run_2.txt](smoke_run_2.txt) |
| 3 (긴 실행, `long=true`: probe overlay로 빌드한 `cmd/worker`, 제품 기본 주기) | 같은 명령 앞에 `AEOS_GATE_SMOKE_LONG=1` | 0 | `--- PASS: TestP1GateSmoke (307.73s)` | [smoke_run_3.txt](smoke_run_3.txt) |

단계별(초): 실행 2는 setup 5.7, a 2.2, b 15.0, c 6.1, d 3.1, e 14.5, f 0.01. 실행 3은 setup 6.1, a 1.8, b 153.1, c 60.1, d 16.9, e 14.6, f 55.0.

```text
실행 2  P1_GATE_METRICS {"controlplane_rss_kib":32512,"edit_to_observed_ns":4239308583,"heartbeat_rtt_ns":{"count":2,"max":8198000,"median":8178500,"min":8159000,"p95":8198000},"long":false,"publish_to_applied_ns":1200454000,"worker_a_rss_kib":22928}
실행 3  P1_GATE_METRICS {"controlplane_rss_kib":23712,"edit_to_observed_ns":35238868000,"heartbeat_rtt_ns":{"count":20,"max":153128000,"median":14734500,"min":8675000,"p95":117554000},"long":true,"publish_to_applied_ns":5531459000,"worker_a_rss_kib":16688}
```

실행 1과 3은 제품 기본 주기를 사용했다. 실행 2는 테스트에서 조회 간격을 줄였다.

- heartbeat의 왕복(20쌍): 실행 1 median 20.9 ms·p95 112.9 ms·max 162.0 ms, 실행 3 median 14.7 ms·p95 117.6 ms·max 153.1 ms. loopback이고 기계에 부하가 있었다.
- 제품 주기의 게시부터 B의 적용 보고까지(`publish_to_applied_ns`)는 실행 1에서 10.8초, 실행 3에서 5.5초로 **두 표본 모두 30초 미만**이었다. 두 값은 DB 트랜잭션 시작 시각의 차이다. 실제 변경 이벤트 시각과 B의 적용 순간에는 차이가 있을 수 있다.
- `edit_to_observed_ns`는 A의 첫 편집 직전부터 테스트가 양쪽 적용 보고와 B의 파일을 확인하기까지 잰 **상한**이다. 실행 2에서 4.2초, 제품 주기의 실행 3에서 35.2초였다. B가 먼저 적용해도 A의 보고와 테스트의 REST 조회를 기다린 시간이 포함된다. **이 결과로는 PRD 22행의 30초 목표 위반도 충족도 입증할 수 없다.**
- 메모리(RSS, 그 시점의 값): Control Plane 23.2–31.8 MiB, Worker A 16.3–22.4 MiB(실행 1–3). 최대값이 아니고 PostgreSQL과 Web은 들어 있지 않다.

## 소요 시간과 다음 실행 방식

- A는 연결 때부터 15초 간격으로 heartbeat를 보낸다(`internal/workerproto/workerproto.go:20`, `internal/worker/client.go:291,318–321`). [관찰 코드](../../../internal/gatesmoke/testdata/probe.go)는 Hello를 빼고 같은 stream의 seq가 맞는 ACK만 센다. 제품 주기에서 20쌍을 모으는 데 연결 뒤 약 300초가 필요하며 그동안 a–e가 진행된다. 실행 1에는 단계별 시각이 없어 f에서만 기다린 시간은 알 수 없다. 이제 setup과 a–f에 `elapsed=`를 남긴다.
- 표본만 줄여도 게시마다 두 번의 안정된 관찰, 상대의 다음 조회, 충돌·거부 뒤 재시도가 남는다. CLI에는 설정 조회 주기나 heartbeat 변경 옵션이 없다(`cmd/worker/main.go:141–150`, `docs/adr/ADR-015.md:104`). [기본 실행](../../../internal/gatesmoke/harness_integration_test.go)은 등록과 설정 CLI는 유지하고 두 Worker의 run만 [테스트 전용 진입점](../../../internal/gatesmoke/testdata/fast.go)에서 실제 `worker.Run`으로 시작한다. 기존 `RunOptions.SyncInterval`(`internal/worker/client.go:32–41`)에 1초를 주어 대기를 0.8–1.2초로 줄인다. 두 번의 관찰, jitter, a–e의 검증, 15초 heartbeat와 gateway는 그대로다. 90초보다 충분히 짧게 끝내는 것이 목적이었고 실행 2에서 46.57초였다(위).
- 기본(`long=false`)은 실제 RTT를 잴 수 있는 최소 1쌍을 요구하고 a부터 모인 쌍을 모두 쓴다. e에서도 A의 다음 heartbeat를 확인한다. `heartbeat_rtt_ns.count`가 실제 표본 수다. 20개 미만에서 nearest-rank p95는 최댓값이므로 분포를 평가하기 어렵다. `AEOS_GATE_SMOKE_LONG=1`(`long=true`)은 관찰 코드만 더한 `worker run`과 제품 기본 주기, 최소 20쌍으로 측정한다. [실행 절차](../../../docs/runbooks/P1_GATE_SMOKE.md).

## 제품 주기의 게시부터 보고까지 걸린 시간 해석

1. `publish_to_applied_ns`는 첫 revision의 `createdAt`과 B가 같은 ID·seq를 적용했다고 보고한 `reportedAt`의 차이다(실행 3의 구현은 `b4a4fea`의 `internal/gatesmoke/smoke_integration_test.go:130–140,162–171`). 둘 다 PostgreSQL `now()`, 즉 각 트랜잭션 시작 시각이다(`db/migrations/00006_config_revisions.sql:45`, `internal/configrepo/service.go:452–458`, `internal/configrepo/worker.go:408–418`). 게시 트랜잭션 중 남은 처리와 commit, B의 다음 조회까지 남은 시간, Git pack 수신·검증·적용과 보고 요청이 포함된다. 게시 commit 시각과 파일 교체 순간을 직접 재지는 않는다. 보고 트랜잭션 완료나 테스트의 400ms REST 조회 대기도 더하지 않는다.
2. [ADR-015 35행](../../../docs/adr/ADR-015.md#L35)은 “15초마다(±20%) `ListConfig`를 부른다”고 한다. Worker는 연결 뒤 바로 조회하고 매 순회가 끝난 뒤 12–18초 쉰다(`internal/worker/configsync/sync.go:133,272–302,318`). B는 새 head를 적용하고 변경된 상태를 바로 보고한다(같은 파일 480–485, 562–574, 729–766행). A의 게시가 B의 조회 사이에 일어나므로 10.809487초는 정상적인 대기 범위와 양립한다. heartbeat를 한 번 더 기다리는 구조는 아니다. 각 처리의 정확한 비중은 로그에서 분리할 수 없다.
3. [PRD 22행](../../../docs/PRD.md#L22)은 “설정 변경 이벤트 30초 이내 온라인 Worker 수렴(충돌 제외). 동일 논리 revision 100%.”를 목표로 한다. 게시 이벤트는 게시 트랜잭션에서 발생한다(`internal/configrepo/service.go:495–498`). 이벤트 시각은 위 트랜잭션 시작 시각과 다를 수 있다. [PRD 20행](../../../docs/PRD.md#L20)의 “제어 API p95 500ms”와 “이벤트 반영 p95 2초”는 별도 지표다. 이 두 표본으로 두 p95를 판정할 수 없다. [동기화 명세 3–5행](../../../docs/specifications/SYNC.md#L3), [AT-008](../../../evals/CASES.json#L88), [AT-029](../../../evals/CASES.json#L327), [P1 계획 36행](../../../docs/P1_PLAN.md#L36)에 이 측정값의 별도 합격선은 없다. 시간에 따른 합격 판정은 추가하지 않았다.
4. 실행 1에는 편집 시각이 없다. A는 같은 변경을 두 번 관찰해야 게시한다(`docs/adr/ADR-016.md:10`, `internal/worker/configsync/sync.go:492–496,516–521`). 조회 직후 편집하면 기본 주기에서 게시 전 대기만 최대 약 36초가 될 수 있다. 실행 3의 편집부터 관찰까지의 상한 35.2초에서 각 대기 시간과 실제 적용 시각을 분리할 수 없다.

## 실행 1 이전의 로컬 확인

macOS arm64, Go 1.27.5, Git 2.56.1, gitleaks 8.30.1. Go 명령 환경은 `export GOCACHE="$TMPDIR/go-build-p1-gate" GOPROXY=off GOTOOLCHAIN=local`. 아래 표의 도구 명령은 `mise exec --` 뒤에 실행했다.

| 명령 | exit | 관찰 |
|---|---|---|
| `go version`, `git --version`, `gitleaks version` | 각각 0 | 도구 확인 |
| `go build ./...` | 0 | 모듈 stat cache 쓰기 권한 경고가 있었다 |
| `gofmt -w internal/gatesmoke`, `make fmt-check` | 각각 0 | 형식 확인 |
| `go vet -tags integration ./...` | 1 → 0 | 빠진 path/filepath import를 고친 뒤 재실행 |
| `go test -c -tags integration -o "$TMPDIR/p1-gate.test" ./internal/gatesmoke` | 1 → 0 | 같은 수정 후 컴파일 통과 |
| `go test -tags integration -count=1 -v ./internal/gatesmoke` | 1 | 처음에는 같은 import 오류. 수정 후 두 binary 빌드 성공, testdb에서 AEOS_TEST_DATABASE_URL 미설정으로 중단 |
| `docker version --format '{{.Server.Version}}'`, `scripts/test-integration.sh -v -run '^TestP1GateSmoke$'` | 각각 1 | 샌드박스의 Docker socket 접근 거부. 권한 요청은 두 번 모두 실행 전에 실패해 별도 exit 없음 |
| `env GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect,engineering.worker.v1.WorkerConfig/PublishConfig go test -count=1 -timeout 12s -v ./internal/gatesmoke/testdata` | 0 | 개발 중 일회용 bufconn 테스트에서 stream, rtt, prepared, parent_mismatch 출력 확인. 임시 테스트는 제거했다. 실제 gateway 측정에 포함하지 않는다 |
| `go test ./internal/worker/configsync ./internal/configrepo -run 'TestGitleaks\|TestConflict\|TestPublish' -count=1` | 0 | 기존 게시·scanner 테스트 |
| `go test ./internal/worker/configsync -run 'TestTheSameLinesChangedOnTwoPCsConflict\|TestAConflictIsResolved\|TestFilesThatCannotBePublishedAreLeftOut' -count=1` | 0 | 기존 충돌·해결·제외 테스트 |
| `python3 -`로 runbook의 sh 블록마다 `zsh -n`, Python 구문·합성 패턴 형식 확인 | 0 | 구문 검사 중 zsh nice 권한 경고. 실제 두 Mac 실행은 하지 않았다 |
| `python3 -`로 runbook의 overlay 블록 실행, `go list -overlay "$W/overlay.json" -f '{{.GoFiles}}' ./cmd/worker`, `go vet -overlay "$W/overlay.json" ./cmd/worker`, `"$W/worker-probe" version` | 0 | 임시 경로에서 관찰 파일 포함과 worker 실행 확인. 모듈 cache 경고 있음 |
| `make docs-check` | 0 | 문서 검증과 pr-audit 테스트 66건 통과 |
| `python3 -`로 추가 파일 공백·문서 상대 링크 검사, `git diff --check` | 각각 0 | 미추적 파일은 Python으로 별도 확인 |

## 시간 단축 후 로컬 확인

위와 같은 Go 환경에서 도구는 `mise exec --`로 실행했다. Docker 실행 1은 이 수정 전 결과다.

| 명령 | exit | 관찰 |
|---|---|---|
| `gofmt -w internal/gatesmoke`, `go build ./...`, `go vet -tags integration ./...`, `make fmt-check` | 각각 0 | 빌드·정적 검사·형식 |
| `go test -c -tags integration -o "$TMPDIR/p1-gate.test" ./internal/gatesmoke` | 0 | 테스트 컴파일 |
| `go vet ./internal/gatesmoke/testdata`, `go build -o "$TMPDIR/p1-gate-worker-fast" ./internal/gatesmoke/testdata` | 각각 0 | 기본 실행 파일 별도 확인 |
| runbook의 overlay 생성 후 `go build -overlay "$W/overlay.json" -o "$W/worker-probe" ./cmd/worker`, `go vet -overlay "$W/overlay.json" ./cmd/worker`, `"$W/worker-probe" version` | 각각 0 | 긴 실행용 CLI 확인 |
| `go test -count=1 ./internal/worker ./internal/worker/configsync -run 'TestRun(Follows\|Publishes\|StopsFollowing)\|TestWaitsUntilTheChangesAreStill\|TestTheSameLinesChangedOnTwoPCsConflict\|TestAConflictIsResolved\|TestFilesThatCannotBePublishedAreLeftOut'` | 1 | configsync 통과. Worker 4건은 샌드박스에서 127.0.0.1 listen 거부. 권한 요청 실패로 재실행 전 중단(별도 exit 없음) |
| `go test -count=1 ./internal/worker/configsync -run 'TestWaitsUntilTheChangesAreStill\|TestTheSameLinesChangedOnTwoPCsConflict\|TestAConflictIsResolved\|TestFilesThatCannotBePublishedAreLeftOut'` | 0 | 안정화 대기·충돌·해결·제외 |
| `make docs-check` | 0 | 문서 검증과 pr-audit 테스트 66건 통과 |
| `python3 scripts/validate_bundle.py`, `git diff --check`, `python3 -`로 미추적 변경 파일의 공백·상대 링크, runbook의 `zsh -n`, 실행 1 JSON 원문 대조 | 각각 0 | zsh nice 권한 경고 있음. 구문 검사 통과 |

## 1차 리뷰 수정 후 로컬 확인

Codex가 `c792362` 위에서 Docker와 소켓 없이 확인했다. Go 환경은 위와 같고 명령은 직접 실행했다. 아래 결과는 수정한 smoke의 실제 실행이나 reviewer의 재판정에 해당하지 않는다.

- Claude M1·Codex M2에 대해 [단위 테스트](../../../internal/worker/configsync/secret_name_test.go)는 `internal/worker/configsync/scan.go:381–389`의 동작을 고정한다. 거부 이력이 없는 새 파일에서 이름으로 거른 항목은 `unsynced`에만 남고 게시할 변경과 내용에는 들어가지 않는다. 내용이 같은 허용 파일은 게시 대상이다. 자동 실행 c와 마지막에 앱 DB 권한으로 `config.rejected`의 규칙 유무만 확인한다. `PublishConfig` 요청은 Git 번들로 경로 목록이 따로 없다. 이 검사는 서버의 경로 검사와 감사 기록에 의존한다(`internal/configrepo/worker.go:221–225`, `internal/configrepo/service.go:331–345`).
- Codex M1·L1·L2에 대해 양쪽의 순번·충돌 수·목록을 대조하고 B의 원래 stream과 새 시도를 따로 검증한다. A의 기준 시각은 폐기 응답 후 다시 읽는다. 거부 관찰 시간의 여유와 강제 종료 시 정리 한계는 [실행 절차](../../../docs/runbooks/P1_GATE_SMOKE.md)에 적었다.

| 명령 | exit | 결과 |
|---|---|---|
| `go build ./...`, `go vet -tags integration ./...`, `go test -c -tags integration -o /dev/null ./internal/gatesmoke` | 각각 0 | 전체 빌드, 정적 검사, smoke 컴파일 |
| `go build -o /dev/null ./internal/gatesmoke/testdata`, `go vet ./internal/gatesmoke/testdata`, `go build -overlay "$overlay" -o /dev/null ./cmd/worker`, `go vet -overlay "$overlay" ./cmd/worker` | 각각 0 | 빠른 실행 파일과 runbook의 임시 probe overlay |
| `go test -count=1 ./internal/worker/configsync -run '^TestSurveyExcludesSecretNameBeforePublication$'` | 0 | 원본 |
| `go test -count=1 ./internal/worker/configsync` | 0 | 전체 패키지 181.083초 |
| 새 단위 테스트에 `-overlay "$overlay"`로 아래 첫 변형만 주입 | 1 (예상) | `auth.json must be excluded locally by name`에서 실패 |
| `python3 -`로 임시 테스트 overlay 두 개를 `go test -c`로 빌드해 자식 프로세스·probe 입력 검사 | 0 | 정상 거부와 별도 재시도 통과. 모의 재접속, heartbeat 누락·중복, 재시도 중 heartbeat, 폐기 후 ACK는 각각 1. 대기·무응답 자식 회수 확인. probe 정상 입력 0, EOF와 SIGINT 각각 2 |
| `python3 -`로 출력 원본·JSON·문서 링크·새 테스트 공백과 runbook의 sh 블록 14개(`zsh -fn`) 검사 | 0 | 실행 3의 첫 주석만 변경. zsh nice 권한 경고 있음 |
| `make fmt-check`, `make docs-check`, `git diff --check` | 각각 0 | 형식, 문서 검증 및 pr-audit 테스트 66건, 공백 확인 |

### 사본에서 하나씩 확인할 변형

아래 행 번호는 `c792362` 기준이다. 수정한 테스트와 원래 제품 코드로 먼저 기본 smoke가 통과하는지 본다. 각 변형을 독립된 사본에서 실행하고 지정한 이유로 실패하는지 본다. 문구와 측정치 해석 수정은 위의 기록 대조 대상이다.

| 위치 | 변경 | 기대하는 실패 |
|---|---|---|
| `internal/worker/configsync/scan.go:382` 직후 | `if rule == "path.secret_name" { rule = "" }` 삽입 | 새 단위 테스트와 c의 서버 경로 거부 검사 |
| `internal/configrepo/worker.go:224` | `s.auditRejection(ctx, scope, scopeID, rejection)` 호출만 삭제 | c의 합성 패턴 거부 기록 누락 |
| `internal/gateway/server.go:378–380` | heartbeat의 `s.verify(ctx, cert)` 조건문 전체 삭제. 최초 접속 검사는 유지 | e의 기존 B에서 재접속 검출 |
| `internal/controlplane/workers.go:222` 앞 | `for _, other := range workers { if view.Name == "gate-a" && other.Name == "gate-b" && other.Status == "revoked" { fixed := view.CreatedAt.Add(time.Hour); view.LastSeenAt = &fixed } }` 삽입 | e의 폐기 후 기준 시각에서 A가 더 진행하지 않음 |
| `internal/controlplane/workers.go:220` 직후 | `if view.Name == "gate-a" { for i := range view.Config { view.Config[i].AppliedSeq++ } }` 삽입. 별도 사본에서는 `AppliedSeq++`를 `ConflictCount++`로 교체 | 각각 b의 양쪽 적용 보고 검사 |
| `internal/configrepo/worker.go:221` 앞 | `if head != "" { return Revision{}, ErrParentMismatch }` 삽입 | b의 2번 게시 대기 실패. B가 prepared에서 대기 중이어도 종료·정리 확인 |
| `cmd/controlplane/main.go:59` 앞 | `if len(os.Args) > 1 && os.Args[1] == "setup-code" { time.Sleep(time.Minute) }` 삽입. 기본 smoke에 `-timeout 80s` 추가 | 실행 마감(시작 후 20초) 전에 setup-code를 시작한 경우 30초 CLI 제한보다 먼저 중단. Go timeout panic 없이 실패·정리 확인 |

### orchestrator가 돌린 것: 실행 4와 변형 둘 (2026-12-22)

수정한 test와 원래의 제품 code로 기본 smoke: exit 0, `--- PASS: TestP1GateSmoke (54.62s)`([smoke_run_4.txt](smoke_run_4.txt)). e의 13.3초는 폐기 응답부터 B의 원래 stream 거부와 프로세스 종료를 테스트가 확인하기까지 잰 관찰 상한이다. gateway의 거부 시각은 따로 재지 않았다. 기계에는 다른 worktree의 test가 같이 돌고 있었다(load average 27–33).

위 표의 일곱 가운데 medium 결함에 걸린 둘을 사본(`git ls-files`로 만든 복사본)에서 돌렸다. 나머지 다섯은 돌리지 않았다.

| 변형 | 결과 | 출력 |
|---|---|---|
| 첫째(`scan.go`: `path.secret_name`만 무시) | 새 단위 test exit 1(`auth.json must be excluded locally by name`), smoke exit 1(`server refused path.secret_name: worker sent a locally excluded name`) | [mutation_secret_name.txt](mutation_secret_name.txt) |
| 셋째(`server.go`: heartbeat의 인증서 재확인 삭제) | build exit 0, smoke exit 1(`B reconnected before certificate refusal`) | [mutation_heartbeat_verify.txt](mutation_heartbeat_verify.txt) |

긴 실행(`AEOS_GATE_SMOKE_LONG=1`)은 이 수정 뒤에 다시 돌리지 않았다: 실행 3은 수정 전의 test다.

## 실제 Mac 두 대 · 실행 1 (2026-12-22)

[실행 기록과 측정 근거](two_mac_run_1/two_mac_run_1.md) · `625a465` 사본, Mac 1의 A와 Mac 2의 B, 제품 기본 주기. **a–e 판정 항목 PASS, b의 추가 확인 `config diff`는 FAIL**. 자동 f와 복구 훈련은 이 실행 범위 밖이다.

| 항목 | 관찰 |
|---|---|
| a | [두 Worker](two_mac_run_1/workers.txt)의 ID가 다르고 둘 다 연결·개인 설정 적용을 보고했다. |
| b | 1번 수신 뒤 B의 오래된 부모를 gRPC와 REST(409)에서 거부했다. 이력은 2 → 1을 유지했다. 양쪽 파일과 충돌의 세 해시로 두 편집 보존을 확인했다. B의 `--mine` 선택 뒤 양쪽 모두 3번·충돌 0·`from B`였다. |
| c | A에서 이름과 합성 패턴의 제외 사유를 확인했다. B와 [서버 이력](two_mac_run_1/revision_files_after_c.txt)에 두 파일이 없고 4번에 허용 파일이 추가됐다. 수동으로는 거부 감사를 확인하지 않았다. |
| d | 5번 게시 중 B는 미연결이고 [로컬 status는 4번](two_mac_run_1/d_B_offline.txt)이었다. 같은 state로 재접속해 5번과 누락 파일을 받았다. |
| e | [B](two_mac_run_1/d_e_B_run_log.txt)는 설정 조회 경고 뒤 다음 heartbeat에서 ACK 없이 거부됐다. 재접속은 없었고 [별도 재시도](two_mac_run_1/e_B_retry.txt)도 연결되지 않았다. 둘 다 `Unauthenticated`, exit 1이었다. A는 연결을 유지하고 폐기 응답 뒤에도 `lastSeenAt`이 증가했다. |

**조사 중** — [B의 충돌 중 출력](two_mac_run_1/b3_B.txt)에서 status는 충돌 한 건이었지만 연결 중인 B의 `config diff theme.txt`는 `the applied revision is not on this PC whole`로 실패했다(exit 1). 3번 적용 뒤에는 `No difference.`로 성공했다. orchestrator가 기본 smoke의 resolve 앞에 status와 diff를 넣어 두 Mac에서 각각 실행했을 때는 Apple Git 2.54를 포함해 재현되지 않았다. 그때는 원인을 밝히지 못했다. **그 뒤 찾았다(P1-003D, PR #43)**: 실제 실행은 `--state-dir state`처럼 상대 경로를 주었고 smoke는 늘 절대 경로를 준다. 상대 경로면 git에 넘긴 `GIT_DIR`가 아무것도 가리키지 않아 적용된 revision을 읽지 못했다(제품 결함). 재현 test와 수정은 [P1-003D의 증거](../P1-003D/README.md). 이 PR(#41)에서는 제품 코드를 변경하지 않았다.

### 측정과 한계

- DB의 게시 → 상대 적용 보고는 1번 A → B 8.021초, 4번 A → B 1.808초, 3번 B → A 7.991초였다. 조회 대기를 포함한 트랜잭션 시작 시각 차이다.
- 1번은 A 편집 직전 → 게시 27.604초, 게시 → B 파일 확인 7.971초로 총 35.575초였다(50 ms 간격 조회). 한 표본이며 변경 이벤트와 실제 적용 시각을 직접 재지 않아 PRD 30초 목표를 판정할 수 없다.
- B 재접속 → 5번 적용 보고 0.235초, 폐기 응답 → B 거부 로그 8.789초였다. 서로 다른 시계로 잰 값에는 SSH 왕복 중간값 기준 약 ±0.2초의 불확도가 있다. Mac 2와 Mac 1의 시각 차이는 시작 전 +12~86 ms, 종료 후 +0~56 ms로 추정했다. NTP 동기 여부는 확인하지 않았다.
- heartbeat RTT는 터널을 거친 B에서 1쌍 36.3 ms뿐이라 성능을 판단할 수 없다. A는 loopback 29쌍으로 최소 5.7, 중앙값 24.4, p95 67.2, 최대 92.0 ms였다.

### 당시 절차와 달랐던 점과 정리

Mac 1 전용 임시 환경에서 두 실행 파일을 빌드해 Mac 2로 복사하고 SHA-256을 대조했다. Mac 1에서 SSH `-R`로 연결하고 브라우저 대신 `--cacert`를 준 curl과 임시 cookie jar를 썼다. 최초 설정 code는 가상 터미널에서 발급하고 등록 code는 stdin으로 전달했다. B는 FIFO로 부모 UUID를 받고 SIGINT로 중지했다. A와 재시작·재시도한 B에도 Connect probe를 썼다. 오래된 부모의 REST 거부도 따로 확인했다.

[정리 결과](two_mac_run_1/cleanup.txt)와 실행 기록에 따르면 두 Worker를 폐기하고 프로세스·터널·Compose 환경과 시험 volume, Mac 2의 실행 디렉터리를 정리했다. **Mac 1의 임시 디렉터리는 삭제가 차단돼 남았다.** 키·cookie 등 비공개 자료가 있어 소유자가 증거 밖의 잔여물을 정리해야 한다.

## 실제 Mac 두 대 · 실행 2 (2026-12-22, 고친 binary, 상대 경로)

[실행 기록과 측정 근거](two_mac_run_2/two_mac_run_2.md) · main `9bac5d1`(P1-003D가 들어간 뒤)의 사본, Mac 1의 A와 Mac 2의 B, 제품 기본 주기. 새 문맥의 Claude Code(claude-opus-5-5)가 실행 1과 같은 방법으로 실행하고 기록했다(실행한 쪽의 검증이다). **두 Mac 모두 Worker의 모든 명령(`enroll`, `run`, `config …`)에 상대 경로 `--state-dir state`·`--sync-dir sync`를 주었다.** 작업 directory는 link를 거치지 않는 실제 경로였다. **a–e PASS.** 실행 1에서 실패한 것, 곧 충돌 중인 B의 `config diff theme.txt`는 exit 0으로 `-from A`/`+from B`를 냈고([출력](two_mac_run_2/b3_B_config_diff.txt)), 같은 때의 `config status`·`config history`·`config resolve --mine`도 exit 0이었다.

| 측정 (표본 하나나 둘) | 값 |
|---|---|
| A에서 파일을 고친 때 → B의 파일이 바뀐 때 | 37.2 s(1번), 53.9 s(4번). 실행 1은 35.6 s |
| 그 가운데 편집 → 게시 | 22.5 s, 38.0 s (A가 같은 변경을 두 번 본 뒤 게시한다: 제품 주기 15 s ±20%의 조회 두 번. 보통의 조회 대기만 세면 12–36 s다: 처리 시간과 다시 시도는 뺀 값이다. 4번의 38.0 s는 게시가 파일 하나를 거절당해 조회를 한 번 더 거친 것이다: A의 로그 `files were refused and are left out` 뒤 다음 조회에서 게시했다. 그 표본의 편집은 c 단계의 것이라 제외될 파일이 섞여 있었다) |
| 그 가운데 게시 → B의 파일 | 약 14.7 s, 15.9 s |
| 게시 → B 적용 보고 (서버 시각) | 14.70 s, 15.99 s. B가 게시한 3번 → A는 5.37 s |
| 폐기 응답 → B의 거부 log / Mac 1이 받은 B의 종료 줄 | 약 14.7 s(시계 보정) / 14.8 s |

**PRD 22행과의 대조(판단하지 않았다: gate에서 사람이 정할 것).** "설정 변경 이벤트 30초 이내 온라인 Worker 수렴"에서 이벤트를 revision의 게시로 보면 잰 값은 5.4–16.0 s다(다른 Worker의 다음 조회까지: 길어야 18 s와 적용 시간). 사용자가 파일을 고친 때로 보면 잰 세 표본이 35.6·37.2·53.9 s로 모두 30 s를 넘었다(53.9 s는 거절 한 번이 낀 표본이다). 지금의 설계(같은 변경을 조회 두 번에 걸쳐 본 뒤 게시, 다른 쪽의 조회 대기)에서 편집 → 다른 PC의 파일은 조회 대기만으로 12–54 s다: 30 s 안에 드는 경우도 있지만 **보장할 수 없다**. 표본은 셋뿐이다.

하지 않은 것: link를 거치는 작업 directory에서의 상대 경로(단위 test와 P1-003D의 증거에만 있다), `config resolve --theirs`, A 쪽의 충돌 중 diff, Control Plane의 상대 `--config-dir`, 실행 1이 덤으로 본 REST 409. 정리: 두 Worker 폐기, process·터널·Compose 환경·volume·두 Mac의 실행 directory를 지웠고 남긴 것이 없다고 실행한 쪽이 보고했다. [cleanup.txt](two_mac_run_2/cleanup.txt)에 출력이 있는 것은 Mac 2의 directory 삭제와 두 Mac의 process·listener·Compose 확인이고, Mac 1 임시 directory의 삭제는 보고뿐이다. 실행 기록 "확인하지 못한 것 · 관찰" 9에 출력 없이 보고로만 남은 것을 적었다(환경·정리의 것과, 단계 안의 확인 가운데 찾은 것: 빠짐없다고 하지는 않는다).

## 2차 리뷰 후속 변경

PR #39의 1차 수정본은 기본 실행 4와 두 독립 reviewer의 재검토를 통과해 main `6da7b0a`에 반영됐다. 이번 후속 테스트는 기본·긴 실행 모두 해결 전 B의 status와 diff 양쪽 줄을 확인한다. 폐기와 세션 갱신이 겹치지 않도록 B의 새 heartbeat ACK를 기다린다. 재접속 금지와 다음 heartbeat 거부 조건은 유지하고 종료 관찰에 두 주기를 허용한다. `testdb.New`의 접속·DB 생성·migration은 `context.Background()`를 사용해 공용 마감이 적용되지 않는다. 지연 시 Go timeout 전에 정리 시간을 확보하지 못할 수 있다.

`agent/P1-GATE-2`에서 Go 1.27.5, Apple Git 2.54.0으로 확인했다. 아래 명령은 각각 exit 0이었다. 임시 overlay는 저장소에 남기지 않았다.

| 명령 | 확인 범위 |
|---|---|
| `go build ./...`, `go vet -tags integration ./internal/gatesmoke/...`, `go test -c -tags integration -o /dev/null ./internal/gatesmoke` | 빌드·정적 검사·smoke 컴파일 |
| `go test -count=1 ./internal/worker/configsync -run 'TestTheSameLinesChangedOnTwoPCsConflict\|TestAConflictIsResolved\|TestSurveyExcludesSecretNameBeforePublication'` | 기존 충돌·해결·이름 제외 테스트 |
| `python3 -`로 `go build -o "$tmp/worker" ./cmd/worker` 후 `go test -overlay "$overlay" -count=1 -run '^TestGateConflictCLI$' ./internal/worker/configsync` | 테스트의 두 PC 환경에서 실제 CLI로 B의 status·diff 두 줄·resolve 확인. 수동 실패 미재현 |
| `python3 -`로 `go test -tags integration -overlay "$overlay" -run '^TestGateAckSnapshots$' -count=1 ./internal/gatesmoke` | 대기 조건에 빈 출력·과거 ACK·미응답·부분 출력·새 ACK·다음 송신을 대입해 새 ACK만 허용하는지 확인 |
| `diff -r ../inputs/P1-GATE-2/twomac context/evidence/P1-GATE/two_mac_run_1`, `python3 -` | 21개 원본 대조, 상대 링크·런북 셸 블록 20개(`zsh -fn`)·Python 구문, RTT 재계산 |
| `gofmt -l internal/gatesmoke`, `make fmt-check`, `make docs-check`, `git diff --check` | 형식·문서·pr-audit 테스트 66건·추적 파일 공백 검사 |

### orchestrator가 Mac 2에서 돌린 것: 실행 5·6, 변형 하나, 재현 시도 (2026-12-22)

구현한 Codex의 sandbox는 Docker와 socket을 쓰지 못한다. 그래서 orchestrator(Claude Code)가 같은 Mac 2(macOS 27.0.1, Apple M4, Go 1.27.5, Apple Git 2.54.0, Docker 29.10.2, gitleaks 8.30.1)의 clone에서 sandbox 밖으로 돌렸다. 대상은 `5054349`의 파일이다.

| 실행 | 방식 | 결과 | 출력 |
|---|---|---|---|
| 5 | 기본(`long=false`) | exit 0, `--- PASS: TestP1GateSmoke (55.88s)`. B의 거부는 폐기 응답 뒤 14.6초에 관찰 | [smoke_run_5.txt](smoke_run_5.txt) |
| 6 | `AEOS_GATE_SMOKE_LONG=1`(제품 binary와 간격) | exit 0, `--- PASS: TestP1GateSmoke (303.25s)`. `edit_to_observed_ns` 47.37초, `publish_to_applied_ns` 17.37초, heartbeat RTT 20쌍 중앙값 9.5 ms·p95 11.0 ms | [smoke_run_6.txt](smoke_run_6.txt) |

실행 6의 두 시간은 실행 3(35.24초, 5.53초)보다 길다. 둘 다 표본 하나이고 관찰 code의 조회 간격을 포함한 상한이다. PRD의 30초 목표에 대한 판정은 여전히 이 증거로 하지 않는다: gate에서 사람이 정할 질문으로 둔다.

변형 하나를 Mac 2의 사본에서 돌렸다: `Diff`가 충돌이 열려 있으면 실제 두 대 실행에서 본 오류를 돌려주게 하면, 기본 smoke가 exit 1로 실패한다(`smoke_integration_test.go:230: worker config failed: exit status 1`, [mutation_conflict_diff.txt](mutation_conflict_diff.txt)). 구현자가 권한 나머지 변형 다섯은 돌리지 않았다.

**실제 두 대 실행의 `config diff` 실패는 재현하지 못했다.** main `6da7b0a`의 smoke에 같은 단계만 더한 사본이 Mac 1 기본, Mac 2 기본, Mac 2 제품 간격에서 모두 통과했다([conflict_diff_repro_attempts.txt](conflict_diff_repro_attempts.txt)), 실행 5·6도 그 단계를 지나 통과했다. Mac 2의 Apple Git 2.54.0으로 `go test ./internal/worker/configsync`도 exit 0이었다(68.3초). 그러므로 Git 버전만으로, 또는 충돌이 열려 있다는 것만으로 나는 실패가 아니다. 실제 실행과 다른 점으로 남은 것: Worker 둘이 서로 다른 기계였다, SSH 터널을 거쳤다, 사람이 고른 시점에 명령을 불렀다(충돌을 보고한 뒤 약 25초), probe가 `prepared`에서 35초 멈춰 있었다. 이 문단을 쓸 때는 원인을 몰랐다. 빠뜨린 차이가 원인이었다: 실제 실행은 상대 경로 `--state-dir`를 썼다(위 "조사 중" 항목의 덧붙임, P1-003D).

실행 기록이 적은 "Mac 1의 임시 디렉터리가 남았다"는 것은 그 뒤 orchestrator가 지웠다(2026-12-22, 증거 directory만 남겼다).

## 옛 서버 + P1-003E의 새 Worker: 시나리오 12 (2026-12-23 측정, 2026-12-24 수록)

[oldserver_b6c1234/](oldserver_b6c1234/SUMMARY.md). 옛 Control Plane(main `b9f7638`, `AwaitConfig` 없음)에 `b6c1234`에서 build한 Worker A·B를 붙인 한 실행(15:22:10Z–15:54:19Z, gRPC, 다시 돌린 것 없음)이다. 측정 agent(Claude)가 돌렸고 독립 리뷰가 아니다. 시나리오 1·2의 40건은 PR #45의 증거(`context/evidence/P1-003E/measurement/oldserver_b6c1234_trials.csv`)와 같은 값이고, 그 문서가 "P1 gate의 증거에 적는다"고 남긴 시나리오 12(다른 파일을 계속 저장하는 동안 끝난 파일) 20건이 여기 있다: 20/20 성공, 내용 일치 20/20, 30초 초과 0건, 중앙값 12.22초, P95 16.73초, 최대 17.52초(`tables.md`). 받는 쪽은 서버의 알림 없이 주기로 묻는다(게시→적용 0.58–8.83초).

이 directory의 파일은 측정 agent가 장비의 주소·이름·계정·경로를 가린 사본에서 옮겼다(`SUMMARY.md` = 그 사본의 `SUMMARY_oldserver.md`, `tables.md`, `trials.csv`, `clock_offsets.csv`, `load_start_end.txt`). 두 CSV의 줄 끝(CRLF)만 LF로 바꿨고 값은 바꾸지 않았다. `SUMMARY.md`가 가리키는 `fix_b6c1234/`, `harness_8445030/`은 저장소 밖 측정 directory의 이름이다. log와 장비 정보가 든 원본은 싣지 않았다.

## 감사 도구 (main `dde676b`)

[pr_audit_dde676b.txt](pr_audit_dde676b.txt): PR #45의 merge 뒤 `scripts/pr-audit.py`를 다시 돌린 출력이다(exit 1). #45·#46·#47은 `MERGED_INTO_MAIN`이다. exit 1의 셋(#24·#26·#32 `NOT_VERIFIED`)은 앞의 출력(`pr_audit_b9f7638.txt`)과 같고 따로 확인한 기록은 [decision7/](decision7/)이다. main에 revert라고 하는 commit은 없다.

## PRD 20행·26행의 측정 (2026-12-23 16:03–16:20Z, Mac mini M4 16 GB, 2026-12-24 수록)

[nfr_b6c1234/](nfr_b6c1234/SUMMARY.md). 측정 agent(Claude)가 둘째 Mac(Mac mini M4 16 GB)에서 code `b6c1234`(main `dde676b`의 code와 같다)의 Compose stack으로 잰 것이다. **잰 stack은 제품 Compose 정의 그대로가 아니다**: 측정 사본의 `deploy/compose/compose.yaml`과 `scripts/compose.py` allowlist에 `--gateway-wss`가 더해져 있었다(`SUMMARY.md` "실행 구성의 정정과 보충 (리뷰 뒤)" 1). idle 메모리는 Worker·사용자 없이, 제어 API와 이벤트는 Worker 셋이 연결된 채로 쟀고, B·C 동안 Worker의 전송은 기록되지 않았다. 독립 리뷰가 아니고 독립 재현도 아니다. 결과: 합산 idle(`control`+`db`) 중앙값 230 MiB·최대 294 MiB(host 쪽으로 가장 넓게 잡은 값 1,817 + 857 = 2,674 MiB, 약 2.6 GiB. `SUMMARY.md`는 "약 2.7 GiB"로 적는다. 목표 4 GB), 제어 API p95 31.5 ms(같은 Mac)·71.0 ms(다른 Mac, 목표 500 ms), 이벤트 반영 p95 301 ms(목표 2 s). 측정의 조건과 그것이 좁히는 것(한 계정의 다섯 세션, 고른 연산 혼합, 요청마다 새 TLS 연결, `429 too_many_enrollment_codes` 271·276건, 이벤트 한 종류, 둘째 Mac의 swap 4.23/5 GiB, 짧은 idle 창)은 [P1 gate 보고서](../../gates/P1_GATE.md) "PRD 20행·26행의 측정"이 적는다.

이 directory의 파일은 측정 agent가 가린 사본을 그대로 옮겼다. CSV 여섯의 줄 끝(CRLF)만 LF로 바꿨고(`git diff --check`가 CR을 줄 끝 공백으로 본다) 값은 바꾸지 않았다. 2026-12-24 리뷰 1차 뒤 측정 agent가 `SUMMARY.md`에 "실행 구성의 정정과 보충 (리뷰 뒤)" 절을 더했고(다시 잰 것은 없고 값은 바꾸지 않았다고 그 절이 적는다) 그 판으로 바꿔 실었다(이미 LF였다). 그 판도 주소·host 이름·계정·home 경로로 grep했다: 나온 것은 loopback 주소와 가린 이름(`<mac2>`, `<lab>`)뿐이다. 옮기기 전에 사본 전체를 주소·host 이름·계정·home 경로·비밀 값으로 grep했고 찾은 것이 없다(로그인 이름 `bench`는 측정용 계정이고, passphrase는 도구가 저장소 밖의 파일에서 읽는다). 이 보고서가 CSV에서 다시 계산한 값(p95, 합산 idle의 중앙값·최대, 이벤트 p95)은 사본의 표와 같았다.

## gate 보고서의 자체 점검 (ADR-035 결정 1, 2026-12-24, 리뷰 요청 전)

작성 쪽의 점검이다. 독립 리뷰가 아니다.
- 보고서 전체를 한 번 읽고, 지금 사실이 아닌 "진행 중", "merge 전", "(branch)", "초안", "대기"를 찾아 고쳤다(제목과 상태 줄, Task 표의 날짜와 P1-003E 행, 후속 제안 표의 P1-003E, "실측 값"의 옛 문장, 앞 판을 가리키는 "초안"). 남긴 것은 그때의 기록임을 밝힌 문장(phase 1의 "충족(branch)", 2026-12-22 첫 판)과 OPS-009의 감사가 merge 전이라는 사실이다.
- 보고서가 거는 상대 경로 link와 backtick 경로를 모두 대조했다: 없는 것은 넷이고 모두 뜻한 것이다(`context/evidence/<task>/`와 `prompts/phases/*.md`는 틀, `context/BACKLOG.yaml`·`context/audits/2026-12-23_BACKLOG_AUDIT.md`는 branch `agent/OPS-009-1`에 있다고 본문이 적는다).
- 명령: `mise exec -- make docs-check` exit 0(66 tests OK), `mise exec -- python3 scripts/validate_bundle.py` exit 0, `git diff --check` exit 0, `context/ACTIVE_TASKS.yaml`의 `json.loads` 성공.
- `git diff origin/main`의 더한 줄 전체를 `/Users`·`/private`·`/tmp/`·`/home/`·사설 IP·`.local`·`HostName`·`BatchMode`·계정 이름·passphrase로 grep했다. 나온 것: 지시 24 기록의 `ssh -o BatchMode=yes -o ConnectTimeout=10 (두 번째 Mac의 SSH alias)`(alias를 가린 줄), 감사 기록의 공개 저장소 owner login 비교, 측정 도구가 passphrase를 파일에서 읽는 code. 비밀 값과 장비를 가리키는 값은 없다.
- 하지 않은 것: 통합 test(main CI run 51375970409의 통합 job이 돌았다), race test, 측정의 재현. **race는 CI가 돌리지 않는다**: `.github/workflows/ci.yml`(env `GOFLAGS: -count=1`), `Makefile` 35–41행, `scripts/test-integration.sh` 52행 어디에도 `-race`가 없다. P1-003E의 race 증거는 그 증거 README 113–114행의 것이다: 이 PC의 `go test -race -count=1 -short -p 1 ./internal/worker/... ./cmd/worker/...`(`1f92b92`의 tree)와 구현 agent의 `-race` 실행(`04e9189`, `./internal/worker/... ./cmd/worker/... ./api/...`). main `dde676b`에서 race를 돌린 기록은 없다.
- (리뷰 1차 뒤, 2026-12-24) 고친 diff 전체를 한 번 더 점검했다: 지금 사실이 아닌 "충족 열여덟", "확인 대기", "셋째와 넷째", "P95 8.15", "약 2.7 GiB", "정상 온라인의 측정 466건", "AGENTS.md 20행"을 찾아 고쳤다(그때의 기록임을 밝힌 HANDOFF·PROJECT_STATUS의 앞 줄은 남기고 뒤에 고친 줄을 더했다). 명령: `mise exec -- make docs-check` exit 0(66 tests OK), `mise exec -- python3 scripts/validate_bundle.py` exit 0, `git diff --check dde676b..HEAD` exit 0(commit 뒤), `context/ACTIVE_TASKS.yaml`의 `json.loads` 성공, 더한 줄의 주소·계정·host·home 경로 grep에서 나온 것 없음. 보고서의 없는 경로는 앞과 같은 넷(뜻한 것)이다.
- (리뷰 1차 뒤 고침) 위 줄의 앞 판은 "통합·race test(main CI run 51375970409가 돌았다)"였다: 그 run은 race를 돌리지 않는다.

## gate 보고서의 독립 리뷰

reviewer의 판정은 낸 그대로 적는다. 보고서 파일은 저장소 밖(작업 scratchpad)에 있다: PR #49에 그 요약을 적는다.

| 회차 | commit | Codex CLI | 새 문맥의 Claude reviewer |
|---|---|---|---|
| 1 | `8244e71` | **FAIL** (high 2, medium 4, low 5) | **FAIL** (medium 1, low 8) |
| 2 | `efb5ada` (범위 `8244e71..efb5ada`) | **FAIL** (medium 3: M3 열림, N1, N2. low: N3, N4, L2와 L5는 일부 열림) | **PASS** (low 4: N1–N4) |
| 3 | `67f3a32` (범위 `efb5ada..67f3a32`) | **FAIL** (medium 2: N5 원인 분석이 없다, N6 재측정 계획이 `s12_keepsaving_Bwss`를 빠뜨렸다. low 3: N7 1차만 적은 리뷰 문장, N8 막지 않는 선택이 "막는 결정"에, N9 "main의 binary". 앞의 일곱(M3, N1–N4, L2, L5)은 닫힘) | **PASS** (결함 없음. 참고 둘: 1을 "이 선택에 들지 않는다"고 적은 말, P1-003J의 작업 branch에 task 기록이 없다) |

1차 뒤 한 번에 고친 것(ADR-035: 두 결과를 다 받은 뒤 묶어 고치고, 각 reviewer가 바뀐 범위를 다시 본다): Exit Criterion 7을 30초의 지연과 지시 19 §4의 보호로 나누고 뒤의 것을 보이지 않은 것으로(ADR-034 한계 2·14, ADR-016 한계 19 → P1-003J), 17을 부분으로(잰 stack에 `--gateway-wss`), 18을 충족이 아닌 것으로(OPS-007의 리뷰), orchestrator의 결정을 바꿈(`cc86904`의 결정을 거두고 보고 → 답 → P2), 466건의 P95를 9.60 s로(8.15 s는 442번째 값이었다), race의 출처, OPS-008의 (다)와 `tested`의 출처, NFR의 두 모집단, 낮은 것들(Criterion 6의 test 이름, AGENTS.md의 행 번호, backlog의 기준 commit, P1-GATE 기록, 낡은 문장, `git diff --check dde676b..HEAD`의 줄 끝 공백 열둘).

2차 뒤 고친 것: OPS-008의 `tested`가 가리킬 저장소 기록([decision7/ops008_delivery.md](decision7/ops008_delivery.md)), ADR-029 결정 7 (가)를 P1-003J가 열린 동안 충족이 아닌 것으로(P1-003E까지의 확인으로 범위를 좁혔다) 그리고 Task 표·`depends_on`·ACTIVE_TASKS에 P1-003J, P1-GATE의 `status`를 `BLOCKED`로(P1 prompt 8행), 결함 셋의 내력(1은 P1-003E가 약하게 했고, 2는 그 전부터 있어 ADR-034가 backlog에 두었고, 3은 소유자가 승인한 ADR-016의 한계로 때를 P2로 정했다)과 "받아들인 한계가 아니다"가 reviewer의 읽기와 orchestrator의 기본값이라는 것, 두 Mac 동기화 측정도 `--gateway-wss`를 더한 Compose 정의였다는 것(두 측정을 한 기준으로), WSS는 같은 TLS listener(ADR-033 결정 2: `SUMMARY.md`에는 편집자 주를 달았다), 소유자의 말을 그대로(지시 19 §4), PR #21의 round 수, ACTIVE_TASKS의 `updated`, PR #48 판정의 출처.

3차 뒤 고친 것: 원인 분석과 아래 점검표(N5), 재측정 계획을 CSV의 변형마다 전송으로 정하고 `s12_keepsaving_Bwss`를 넣음(N6: 보고서 "다시 재기", P1-003J의 `acceptance`), 1차만 적던 리뷰 문장(N7), 2와 3의 때의 선택을 막지 않는 항목으로(N8), "`b6c1234`에서 build한 binary"(N9), Claude의 참고 둘(1을 선택지로 내지 않는다는 말, P1-003J의 기록이 지금 어디에 있는지), PR #37의 CI run 51387011528 성공, PR #48의 지금 head `a7925df`.

### 3차부터의 원인 분석 (ADR-035 결정 7, 적용 세부 5)

작성 쪽(gate 보고서를 쓴 agent)의 분석이다. orchestrator가 낸 읽기를 세 회차의 결함에 대어 보고 고쳤다.

- **(가) 수정이 만든 새 결함(결정 7의 "수정 과정에서 발생한 신규 결함")**: 판정이나 사실 하나를 고칠 때 그것을 적은 한 곳만 고치고 같은 것을 적은 다른 곳을 두었다. 2차 N1(1차 뒤 P1-003J를 gate 전의 필수 task로 더했으나 요약, 결정 7 (가), 조건, Task 표, `depends_on`에는 "필수 task 모두 DONE"을 그대로 둠), 2차 N2(보고서의 글은 gate가 막혔다고 고쳤으나 ACTIVE_TASKS와 Task 표의 `status`는 `IN_PROGRESS`로 둠), 3차 N7(리뷰 회차를 1차로만 적은 여섯 곳), 3차 N9(같은 "main의 binary"가 두 곳)이 이것이다. 원인은 둘이다: 고친 뒤 같은 판정을 적은 모든 곳을 대어 보는 점검이 없었고, 보고서가 같은 판정을 상태 줄, 요약, Criteria 표, 조건 표, "빠진 것", 소유자 절, "gate 전에 남은 일"과 HANDOFF·PROJECT_STATUS·ACTIVE_TASKS·이 README·PR 본문에 거듭 적는 구조다.
- **(나) 규칙을 반만 채운 수정(결정 7의 "최초 리뷰의 누락"에 가깝다)**: 1차 M3(OPS-008의 `tested`)가 2차에도 열렸다. 1차 뒤 결함의 문장(출처를 적으라)을 따라 고쳤고 그 결함이 기댄 규칙의 글(ADR-029 결정 5: `tested`는 명령과 결과를 담은 증거 파일을 가리킨다)을 읽어 대지 않았다. 2차 뒤 규칙의 글대로 파일을 만들어 닫혔다.
- **(다) 앞으로 할 일의 문장을 증거에 대지 않았다**: 3차 N6. "WSS가 필요한 것은 시나리오 11뿐"을 CSV의 시나리오와 전송에 대어 보지 않았다. CSV에는 `s12_keepsaving_Bwss`(`A=grpc B=wss`, 10건)가 있고 466건의 최대값(11.40 s)이 거기서 나왔다. 결정 7의 일곱 가운데 가장 가까운 것은 (가)와 같은 "신규 결함"이다(2차의 계획 문장이 새로 만들었다).
- **원인이 아닌 것**: reviewer 사이의 기준 불일치, 불명확한 요구사항, 범위 확대. 회차마다의 결함은 처음부터 있던 규칙(ADR-029, 지시 19, P1 prompt)과 증거(CSV, ACTIVE_TASKS)에 기댔고, reviewer가 기준을 옮기지 않았다. 3차 N5(원인 분석이 없다)는 ADR-035 적용 세부 5를 3차에 들어가며 하지 않은 것이다.
- **같은 원인이 되풀이되었다**: (가)는 2차와 3차에 다시 나왔다. 결정 7대로 증상만 막지 않고 고치는 방법을 바꿨다:
  1. 고치기 전에 판정과 핵심 사실마다 그것을 적은 모든 곳의 표를 만들고(아래), 그 표로 고치고, 고친 뒤 그 표로 다시 점검한다.
  2. 판정을 거듭 적던 곳은 한 곳을 가리키게 했다. gate 보고서 안에서 리뷰 회차와 판정은 "독립 리뷰 결과"의 "이 보고서"에만, 재측정 계획은 "orchestrator의 결정"의 "다시 재기"에만 적는다(이 README와 context 기록은 날짜를 단 이력으로 남긴다). 보고서 전체의 구조는 바꾸지 않았다.
  3. 결함이 든 규칙은 규칙의 글을 읽어 수정을 대어 본다(N5: ADR-035 결정 7·적용 세부 5, N8: 지시 19 §8의 둘째 갈래, N6: ADR-033 결정 2와 BL-054).
  4. 앞으로 잴 것과 할 것의 문장은 증거의 목록에 대어 본다(N6: CSV의 `scenario`와 `transport`를 셌다).

### 판정과 핵심 사실이 적힌 곳 (3차 뒤의 점검표)

`67f3a32`에서 grep으로 찾고, 고친 뒤 다시 찾았다. 줄 번호는 3차 수정 commit의 것이다. "고친 곳"은 그 행에서 낡았거나 어긋났던 곳의 수다.

| 판정·사실 | 기준이 되는 곳 (P1_GATE.md) | 같은 것을 적은 다른 곳 | 고친 곳 |
|---|---|---|---|
| gate 판정(통과가 아니다, 답 전에는 P2 없음) | 3, 18, "P2 진입 가능 여부" | 371, 379, 532. ACTIVE_TASKS P1-GATE `note`. HANDOFF·PROJECT_STATUS의 날짜 단 줄 | 0 |
| 충족이 아닌 7·18과 부분 17 | Criteria 표 75, 85, 86 | 3, 14, 345, 441. ACTIVE_TASKS P1-GATE `note` | 0 (86의 리뷰 문장은 아래 리뷰 회차 행에 센다) |
| 네 조건(셋째만) | 조건 표 343–349 | 3, 379, 532. ACTIVE_TASKS P1-GATE `note` | 0 |
| 결정 7 (가)–(라) | "ADR-029 결정 7의 점검" 223–232 | 3, 7, 17, 351, 434–442. ACTIVE_TASKS P1-GATE `note` | 0 |
| P1-GATE의 status `BLOCKED` | ACTIVE_TASKS P1-GATE `status` | 3, 50 | 0 |
| 이 보고서의 리뷰 회차와 판정 | 278–286 (3차 뒤 이 한 곳으로) | 1, 7, 50, 86, 346, 355, 496, 499은 가리키기로. ACTIVE_TASKS P1-GATE `note`, 이 README의 표 | 10 (1, 7, 50, 86, 278, 346, 355, 496, 499, ACTIVE_TASKS `note`의 "재리뷰가 남았다") |
| 결함 셋과 내력 | "알려진 제한사항" 295–298 | 15, 77, 422, 462. ACTIVE_TASKS P1-003J | 2 (298의 "이 선택에 들지 않는다", 422로 옮긴 선택) |
| 잰 stack(`--gateway-wss`, `b6c1234`의 binary) | 75, 194 | 3, 83, 85, 129, 139, 149, 306, 348, 376, 485. NFR README 단락 | 2 (75, 194: "main의 binary") |
| 재측정 계획 | "다시 재기" 374–377 (3차 뒤 이 한 곳으로) | 18, 85, 149, 194, 353, 497은 가리키기로. ACTIVE_TASKS P1-003J `acceptance`·P1-GATE `note`, HANDOFF·PROJECT_STATUS의 2차 줄 | 11 (18, 85, 149, 194, 353, 374, 497, P1-003J `acceptance`, P1-GATE `note`, HANDOFF, PROJECT_STATUS) |
| 2와 3의 때의 선택(막지 않는다) | 소유자 절 422 | 298 | 2 (막는 결정에서 옮김과 번호, 298) |
| P1-003J의 상태와 기록 | Task 표 46 | 15, 297, 462, 519. ACTIVE_TASKS P1-003J | 2 (519, ACTIVE_TASKS P1-003J `note`: 작업 branch `25f5b62`에는 아직 항목이 없다) |
| PR #37의 상태 | "독립 리뷰 결과" 247–256 | 18, 50, 86, 346, 354, 379, 418, 518–525 | 1 (256: CI run 51387011528이 "도는 중" → 성공) |
| PR #48의 상태 | "잔여 위험" 313 | 425, 427, 518 | 2 (313: 지금 head `a7925df`, 425: 313을 가리키기로) |

행 13, 고친 곳 32. 줄 번호는 P1_GATE.md의 것이다. HANDOFF·PROJECT_STATUS의 날짜 단 줄은 이력이라 그 날의 판정을 그대로 두었다(2차 줄의 재측정 문장만 3차 계획으로 고쳤다: reviewer가 지금의 계획으로 읽었다).

## 남은 검증

- 후속 테스트의 기본·긴 실행은 했다(실행 5·6, Mac 2). 전체 `make test-integration`은 CI의 통합 job이 돈다. `make restore-test`의 복구 기록은 P1-004C의 것이 있다(`context/evidence/P1-004C/`, PR #35의 hosted run 50988316166).
- (이력, 2026-12-22) "PRD 목표를 직접 검증하려면 같은 revision의 변경 이벤트 발생 시각과 온라인 Worker의 실제 적용 시각을 비교해야 한다"고 적었다. 그 뒤 소유자 지시 19 §2가 30초를 원본 PC의 저장 → 다른 PC의 적용으로 정했고(게시 시각을 시작으로 삼지 않는다), P1-003E가 그 정의로 두 Mac에서 쟀다(`context/evidence/P1-003E/`).
- 실제 두 Mac 실행에서 실패한 diff의 원인은 찾았고(상대 경로 `--state-dir`, P1-003D) 그 수정은 main에 있다(PR #43, `9bac5d1`, 독립 리뷰 둘 PASS, main CI 성공). 고친 binary로의 실제 두 대 재실행도 했다(위 "실행 2"). (이력) 그때는 "P1-001D(PR #38)와 P1-001C(PR #42)가 main에 들어간 뒤에 gate 보고서를 쓴다"고 적었다. 둘은 main에 있고(`8c99c90`, `b9f7638`), 보고서는 [P1_GATE.md](../../gates/P1_GATE.md)(PR #49)다. 사람의 gate 승인이 남아 있다.
