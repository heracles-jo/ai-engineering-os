# P1-GATE · 가상 Worker smoke (2026-12-22)

`agent/P1-GATE-1`, base `37df047`, commit 전. REQ-029 / AT-029. **한 호스트에서 실행 1·2·3 통과**(아래). 실제 두 Mac 검증, CI, 독립 리뷰, gate 판정은 남아 있다. 구현은 Codex CLI(`b4a4fea`), 실행과 이 문서의 "실행 2·3" 절은 orchestrator(Claude Code)다.

## 실행 1 · 제품 기본 주기

2026-12-22 orchestrator(Claude Code)가 macOS arm64, Docker Desktop에서 이 worktree의 변경 전 smoke를 실행했다. [저장한 출력](smoke_run_1.txt). exit **0**, `--- PASS: TestP1GateSmoke (309.41s)`, 패키지 310.007초.

```sh
AEOS_TEST_OWNER=p1-gate-1 mise exec -- scripts/test-integration.sh -v -run '^TestP1GateSmoke$'
```

```text
P1_GATE_METRICS {"controlplane_rss_kib":24912,"heartbeat_rtt_ns":{"count":20,"max":162036000,"median":20922000,"min":6915000,"p95":112920000},"publish_to_applied_ns":10809487000,"worker_a_rss_kib":18976}
```

[TestP1GateSmoke](../../../internal/gatesmoke/smoke_integration_test.go)의 a–f가 통과했다. a–e는 별도 state·sync를 쓰는 두 Worker의 등록·연결, 게시·적용, 오래된 부모의 gRPC·REST 거부, 충돌과 양쪽 변경 보존, 비밀 제외, 오프라인 재수렴, 폐기와 재접속 거부를 검증했다. 게시된 5개 revision의 파일명과 내용 hash를 모두 대조했다. 합성 패턴은 서버 검사에 보냈으며 검사 중 임시 저장 여부는 검증하지 않았다. f의 RSS는 해당 시점 Control Plane과 A의 값이다. DB·Web 포함 idle 합계나 최대 사용량은 알 수 없다.

## 실행 2·3 · 시간 단축 뒤 (orchestrator가 적었다)

2026-12-22, `b4a4fea`의 파일, 같은 기계(macOS arm64, Docker Desktop). 그때 다른 worktree의 test가 같이 돌고 있었다(load average 25–30).

| 실행 | 명령 | exit | 걸린 시간 | 출력 |
|---|---|---|---|---|
| 2 (기본, `long=false`: test 전용 진입점, 조회 1초) | `AEOS_TEST_OWNER=p1-gate-1 mise exec -- scripts/test-integration.sh -v -run '^TestP1GateSmoke$'` | 0 | `--- PASS: TestP1GateSmoke (46.57s)` | [smoke_run_2.txt](smoke_run_2.txt) |
| 3 (긴 실행, `long=true`: 제품의 worker binary와 제품의 간격) | 같은 명령 앞에 `AEOS_GATE_SMOKE_LONG=1` | 0 | `--- PASS: TestP1GateSmoke (307.73s)` | [smoke_run_3.txt](smoke_run_3.txt) |

단계별(초): 실행 2는 setup 5.7, a 2.2, b 15.0, c 6.1, d 3.1, e 14.5, f 0.01. 실행 3은 setup 6.1, a 1.8, b 153.1, c 60.1, d 16.9, e 14.6, f 55.0.

```text
실행 2  P1_GATE_METRICS {"controlplane_rss_kib":32512,"edit_to_observed_ns":4239308583,"heartbeat_rtt_ns":{"count":2,"max":8198000,"median":8178500,"min":8159000,"p95":8198000},"long":false,"publish_to_applied_ns":1200454000,"worker_a_rss_kib":22928}
실행 3  P1_GATE_METRICS {"controlplane_rss_kib":23712,"edit_to_observed_ns":35238868000,"heartbeat_rtt_ns":{"count":20,"max":153128000,"median":14734500,"min":8675000,"p95":117554000},"long":true,"publish_to_applied_ns":5531459000,"worker_a_rss_kib":16688}
```

제품의 속도를 말하는 것은 실행 1과 3뿐이다(실행 2의 조회 간격은 test가 줄인 것이다).

- heartbeat의 왕복(20쌍): 실행 1 median 20.9 ms·p95 112.9 ms·max 162.0 ms, 실행 3 median 14.7 ms·p95 117.6 ms·max 153.1 ms. loopback이고 기계에 부하가 있었다.
- 게시부터 다른 Worker의 적용 보고까지(`publish_to_applied_ns`): 실행 1 10.8초, 실행 3 5.5초. 표본 둘.
- **PC에서 파일을 고친 때부터 다른 Worker에서 보일 때까지(`edit_to_observed_ns`): 실행 3에서 35.2초. 표본 하나.** PRD 22행의 "설정 변경 이벤트 30초 이내 온라인 Worker 수렴(충돌 제외)"을 **게시(이벤트)부터** 재면 두 표본 모두 30초 안이고, **PC의 편집부터** 재면 이 표본은 30초를 넘는다. 넘는 까닭은 설계에 있다: 올리기 전에 같은 변경을 두 번 본다(ADR-016 결정, 15초 ±20% 간격)와 받는 쪽의 다음 조회(15초 ±20%)다. 어느 쪽으로 재는 것이 그 목표의 뜻인지는 이 문서가 정하지 않는다: **gate에서 사람이 정할 것으로 올린다.** 합격선을 test에 넣지 않았다.
- 메모리(RSS, 그 시점의 값): Control Plane 23.2–31.8 MiB, Worker A 16.3–22.4 MiB(실행 1–3). 최대값이 아니고 PostgreSQL과 Web은 들어 있지 않다.

## 소요 시간과 다음 실행 방식

- A는 연결 때부터 15초 간격으로 heartbeat를 보낸다(`internal/workerproto/workerproto.go:20`, `internal/worker/client.go:291,318–321`). [관찰 코드](../../../internal/gatesmoke/testdata/probe.go)는 Hello를 빼고 같은 stream의 seq가 맞는 ACK만 센다. 실행 1도 a부터 누적했고 f에서는 20쌍까지 부족한 만큼 기다렸다. 따라서 연결 뒤 약 300초가 필요했고 그동안 a–e가 진행됐다. 실행 1에는 단계별 시각이 없어 f에서만 기다린 시간은 알 수 없다. 이제 setup과 a–f에 `elapsed=`를 남긴다.
- 표본만 줄여도 게시마다 두 번의 안정된 관찰, 상대의 다음 조회, 충돌·거부 뒤 재시도가 남는다. CLI에는 설정 조회 주기나 heartbeat 변경 옵션이 없다(`cmd/worker/main.go:141–150`, `docs/adr/ADR-015.md:104`). [기본 실행](../../../internal/gatesmoke/harness_integration_test.go)은 등록과 설정 CLI는 유지하고 두 Worker의 run만 [테스트 전용 진입점](../../../internal/gatesmoke/testdata/fast.go)에서 실제 `worker.Run`으로 시작한다. 기존 `RunOptions.SyncInterval`(`internal/worker/client.go:32–41`)에 1초를 주어 대기를 0.8–1.2초로 줄인다. 두 번의 관찰, jitter, a–e의 검증, 15초 heartbeat와 gateway는 그대로다. 90초보다 충분히 짧게 끝내는 것이 목적이었고 실행 2에서 46.57초였다(위).
- 기본(`long=false`)은 실제 RTT를 잴 수 있는 최소 1쌍을 요구하고 a부터 모인 쌍을 모두 쓴다. e에서도 A의 다음 heartbeat를 확인한다. `heartbeat_rtt_ns.count`가 실제 표본 수다. 20개 미만에서 nearest-rank p95는 최댓값이므로 분포를 평가하기 어렵다. `AEOS_GATE_SMOKE_LONG=1`(`long=true`)은 실행 1처럼 관찰 코드만 더한 `worker run`과 제품 기본 주기, 최소 20쌍으로 측정한다. [실행 절차](../../../docs/runbooks/P1_GATE_SMOKE.md).

## 실행 1의 10.809487초 해석

1. `publish_to_applied_ns`는 첫 revision의 `createdAt`과 B가 같은 ID·seq를 적용했다고 보고한 `reportedAt`의 차이다(`internal/gatesmoke/smoke_integration_test.go:130–140,162–171`). 둘 다 PostgreSQL `now()`, 즉 각 트랜잭션 시작 시각이다(`db/migrations/00006_config_revisions.sql:45`, `internal/configrepo/service.go:452–458`, `internal/configrepo/worker.go:408–418`). 게시 트랜잭션 중 남은 처리와 commit, B의 다음 조회까지 남은 시간, Git pack 수신·검증·적용과 보고 요청이 포함된다. 게시 commit 시각과 파일 교체 순간을 직접 재지는 않는다. 보고 트랜잭션 완료나 테스트의 400ms REST 조회 대기도 더하지 않는다.
2. [ADR-015 35행](../../../docs/adr/ADR-015.md#L35)은 “15초마다(±20%) `ListConfig`를 부른다”고 한다. Worker는 연결 뒤 바로 조회하고 매 순회가 끝난 뒤 12–18초 쉰다(`internal/worker/configsync/sync.go:133,272–302,318`). B는 새 head를 적용하고 변경된 상태를 바로 보고한다(같은 파일 480–485, 562–574, 729–766행). A의 게시가 B의 조회 사이에 일어나므로 10.809487초는 정상적인 대기 범위와 양립한다. heartbeat를 한 번 더 기다리는 구조는 아니다. 각 처리의 정확한 비중은 로그에서 분리할 수 없다.
3. [PRD 22행](../../../docs/PRD.md#L22)은 “설정 변경 이벤트 30초 이내 온라인 Worker 수렴(충돌 제외). 동일 논리 revision 100%.”를 목표로 한다. 게시 이벤트는 게시 트랜잭션에서 발생한다(`internal/configrepo/service.go:495–498`). 충돌 없는 첫 게시에서 B의 보고까지는 30초 미만이었다. [PRD 20행](../../../docs/PRD.md#L20)의 “제어 API p95 500ms”와 “이벤트 반영 p95 2초”는 별도 지표다. 이번 단일 표본으로 두 p95를 판정할 수 없다. [동기화 명세 3–5행](../../../docs/specifications/SYNC.md#L3), [AT-008](../../../evals/CASES.json#L88), [AT-029](../../../evals/CASES.json#L327), [P1 계획 36행](../../../docs/P1_PLAN.md#L36)에 이 측정값의 별도 합격선은 없다. 시간에 따른 합격 판정은 추가하지 않았다.
4. **편집부터의 수렴은 미측정이다.** A는 같은 변경을 두 번 관찰해야 게시한다(`docs/adr/ADR-016.md:10`, `internal/worker/configsync/sync.go:492–496,516–521`). 조회 직후 편집하면 기본 주기에서 게시 전 대기만 최대 약 36초가 될 수 있다. 따라서 편집부터 30초를 넘길 위험이 있다. 다음 실행의 `edit_to_observed_ns`는 첫 편집 직전부터 양쪽 적용 보고와 B의 파일 확인까지 REST 조회를 포함해 잰 상한이다. 제품 주기의 결과는 긴 실행에서 확인해야 한다.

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

## 남은 검증

- 기본 실행과 긴 실행은 위 "실행 2·3"에서 했다. 전체 `make test-integration`(이 package가 들어간 채로)은 PR의 CI가 돌린다: 결과는 PR에 적는다. `make restore-test`의 복구 기록은 P1-004C의 것이 있다(`context/evidence/P1-004C/`, PR #35의 hosted run 50988316166). Codex의 sandbox가 돌리지 못한 Worker test(loopback listen)는 `make check`와 CI가 돌린다.
- 편집부터의 수렴 35.2초(표본 하나)와 PRD 22행의 30초를 어떻게 볼지: gate의 질문으로 남긴다(위).
- 소유자의 실제 두 Mac 실행, CI, 독립 리뷰, main 반영 확인, 사람의 gate 승인은 미검증이다. commit·push·merge나 Phase 전환은 하지 않았다.
