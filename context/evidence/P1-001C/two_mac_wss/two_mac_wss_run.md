# P1-001C · 실제 Mac 두 대 — Worker 전송(WSS·auto·grpc) 실행 (2026-12-22)

작성자(Claude Code)의 실행·기록이다. 독립 리뷰가 아니다. 시각은 모두 UTC다. 서버 시각(`createdAt`, `reportedAt`, `lastSeenAt`, `revokedAt`, Control Plane 로그)은 Mac 1의 Docker 안 시계다. Worker 로그 JSON 안의 시각은 그 Mac의 시계(+09:00 표기)다. 로그 줄 앞의 `HH:MM:SS.mmm`은 Mac 1이 그 줄을 받은 시각이다. 저장한 모든 출력은 저장 전에 계정 이름·home 경로·scratch 경로·host alias·IP를 `<user>`·`$HOME`·`<scratch>`·`<mac2>`·`<ip>`로 바꾸는 필터를 거쳤다.

## 조건

- 대상 commit: `9833e118e8a2441aa844c6373d05e299c4d87696` (branch agent/P1-001C-1). `git -C <저장소> archive 9833e11 | tar -x -C <scratch>/src`로 만든 사본에서만 build했다. worktree P1-001C-1은 읽지도 쓰지도 않았다.
- build: `mise exec -- make build COMMIT=9833e118…`, probe는 `go build -overlay`(`cmd/worker/gate_probe.go` ← `internal/gatesmoke/testdata/probe.go`). 
- SHA-256 (`01_env.txt`):
  - `worker` `2c506e797f20fb7ca3f55f46e2344b9b537bbb67e11a7087a3ed6e669f2d859d` — Mac 1과 Mac 2에서 같다
  - `worker-probe` `2b5b02411115721e2505a50af147ea2c2fae9a91b132e4051b13fd32efde0627` — 양쪽 같다
  - `controlplane`(darwin, `make dev-up`이 web dist를 넣어 다시 지은 것) `537b60fd…c12`, Compose container가 실행한 `bin/compose/controlplane`(linux) `9073c34c6fbcf12400f48db09ddf914bc0d0bce011d476ac0cb9c6ff9738f2a3`. 첫 `make build` 직후의 darwin controlplane은 `beca142d…`였다(web dist 전).
  - 두 Mac의 `worker version`: `aeos-worker 0.0.0-dev (commit 9833e118e8a2441aa844c6373d05e299c4d87696)`.
- Mac 1: macOS 26.5.2, Apple M1 Max, arm64, git 2.56.1, go 1.27.5, Docker Engine 29.6.2. Mac 2: macOS 27.0.1, Apple M4, arm64, git 2.54.0 (Apple Git-157), go·mise·docker 없음.
- Control Plane: Mac 1의 `make dev-up`(port 18080/18443, 시작 전 두 Mac에서 비어 있음 확인), `AEOS_DEV_DIR`은 scratch 아래 이 실행 전용, project `<project>`.
- **WSS 켜기(사본에만)**: Compose 정의에 `--gateway-wss`가 없어 dev stack의 gateway는 WSS를 받지 않는다(ADR-033 결정 2: 기본 404). 사본의 `deploy/compose/compose.yaml`과 `scripts/compose.py`의 `controlplane serve` 줄에 `--gateway-wss` 하나만 더했다(`00_compose_wss_change.diff`). 실행 중 container 명령에 `--gateway-wss`가 들어간 것을 `docker inspect`로 확인했다. 제품 code는 고치지 않았다.
- 연결: Mac 1 → Mac 2 `ssh -N -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 -R 127.0.0.1:18443:127.0.0.1:18443 <mac2>`. Mac 2 쪽은 loopback의 `sshd-sess`만 listen(`02_tunnel.txt`). 4단계에서만 다르게 연결했다(아래).
- Worker: A(gate-a)는 Mac 1, 전송 옵션 없음(기본 `auto`). B(gate-b)는 Mac 2 `~/aeos-lab/p1-001c-20261222T133154Z`(`$W2`, 새로 만든 0700, link 없음). 두 Worker 모두 작업 directory에서 상대 경로 `--state-dir state --sync-dir sync`, key는 `--key-storage file`. `run`은 heartbeat·ACK를 세려고 `GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect worker-probe run`으로 돌렸다(이 filter는 게시를 멈추지 않는다). 등록은 직접 터널(4단계의 filter 없이)로 했다.
- 시계 차이(Mac 2 − Mac 1): 실행 중 +0.089 ~ +0.097 s, 끝난 뒤 +0.084 ~ +0.097 s(SSH 왕복 0.23–0.27 s의 가운데 값, `22_clock_offset.txt`, `71_clock_offset_after.txt`). 아래 "보정"은 Mac 2 시각에서 0.09 s를 뺀 값이다.

## 단계별 판정

| # | 볼 것 | 결과·근거 | 판정 |
|---|---|---|---|
| 1 | B를 `--transport wss`로 등록·실행: 연결, heartbeat ACK, 어느 전송인지 | 등록 exit 0(`03_enroll_B.txt`; 등록은 `--transport`를 받지 않는다, ADR-033 결정 1의 HTTP/1.1 REST). 첫 실행 13:32:27Z: `stream` 1줄 → `connected` `"transport":"wss"` 13:32:28.466, heartbeat 3쌍 모두 ACK(12.4, 14.2, 12.8 ms) (`11_B_wss_run_log.txt`). `/v1/workers` 13:33:10Z: gate-b `connected=true`, `kind=user` applied (`workers.txt` "1:"). 두 번째 실행 13:33:29 `transport":"wss"` 연결, 8쌍 모두 ACK(`13_B_wss_run_log.txt`). 전송은 **Worker 로그의 `transport` 필드**로만 보인다: Control Plane 로그의 `worker connected`/`disconnected`, 시작 줄 `control plane listening`에는 전송이나 WSS 켜짐 여부가 없다(`70_controlplane_log.txt`). metric은 보지 않았다 | **PASS** |
| 2 | WSS Worker로 설정 동기화 한 바퀴 | A→B: A(grpc)에서 `fromA.txt` 13:33:50.825 → 1번 게시 13:34:16.937Z(A 로그 `changes were published` `transport":"grpc"`) → B 적용 보고 13:34:29.495Z(B 로그 `a revision was applied` `transport":"wss"`), B 파일 확인 Mac 2 13:34:29.530. B→A: B(wss)에서 `fromB.txt` Mac 2 13:34:38.452 → B가 WSS로 2번 게시 13:35:00.772Z(B 로그 `changes were published` `transport":"wss"`, 부모 1번) → A 적용 보고 13:35:16.893Z, A 파일 13:35:16.916. 양쪽 history 2(따름)→1, 양쪽 personal에 `fromA.txt fromB.txt`, B `config status` revision 2 (2 files), B의 `config history --transport wss` exit 0 (`20_measure_sync.txt`, `21_sync_after.txt`, `revisions.txt`, `workers.txt` "2a:"·"2b:") | **PASS** |
| 3 | `--transport auto`로 B 재실행 → gRPC인지 | 13:35:32Z 시작 → `stream` → `connected` `"transport":"grpc"` 13:35:33.091(Mac 2). heartbeat 3쌍 ACK(108.4, 31.0, 45.6 ms) (`30_B_auto_run_log.txt`) | **PASS** |
| 4 | fallback: gRPC 실패·WSS 성공 조건에서 auto | 조건을 제품 밖에서 실제로 만들었다(아래 "4단계 방법"). 대조: `--transport grpc`는 30 s 동안 6번 시도가 모두 `Unavailable`(backoff 1.1 → 2.3 → 4.4 → 8.4 → 13.6 → 35.7 s), 연결 0, `stream` 0; filter 로그에 같은 시각의 `DROP ALPN ['h2']` 6줄 (`42_B_grpc_through_filter_log.txt`, `41_filter_log.txt`). auto: 13:37:15Z 시작 → filter `DROP ALPN ['h2']` 13:37:15 → B `gateway unavailable before Hello acknowledgement; next attempt uses WSS`(Mac 2 13:37:15.862, `transport":"grpc"`) → 1.08 s backoff → filter `RELAY ALPN ['http/1.1']` 13:37:16 → `connected` `"transport":"wss"` Mac 2 13:37:17.127(서버 `worker connected` 13:37:17.117Z) → heartbeat 3쌍 ACK(13.1, 12.7, 13.1 ms) (`43_B_auto_through_filter_log.txt`) | **PASS** |
| 5 | 끊김: gateway를 멈췄다 다시 띄움 / 터널을 끊었다 다시 엶 | (a) B(wss) 연결 중 이 실행의 control container만 `docker stop`(요청 13:38:50.024Z, 완료 .579) → B 13:38:50.088(Mac 2) `disconnected; connecting again` `Unavailable`, 이후 wss로만 재시도(backoff 1.1 → 2.3 → 3.7 → 6.7 → 18.6 s). 25 s 뒤 `docker start`(요청 13:39:15.632Z, 서버 `control plane listening` 13:39:17.606Z, healthy 13:39:19.386Z) → B `connected` `"transport":"wss"` 서버 13:39:22.534Z, heartbeat 이어짐 (`50_B_wss_restart_revoke_log.txt`, `51_controlplane_restart.txt`, `70_controlplane_log.txt`, `workers.txt` "5:"). (b) 터널 TERM 13:40:30.369Z → 서버 `worker disconnected` 13:40:30.373Z, B 즉시 재시도(wss, backoff 0.97 → 2.1 → 4.4 → 7.8 → 14.2 s). 재개 요청 13:40:52.949Z → B `connected` `"transport":"wss"` 서버 13:40:59.873Z (`52_tunnel_cut.txt`) | **PASS** |
| 6 | 폐기: 거부·exit 1, 재시도도 거부 | B(wss) heartbeat ACK(13:41:14.873) 직후 폐기 요청 13:41:14.975Z, 응답 13:41:15.077Z(HTTP 200, `status=revoked`, `revokedAt` 13:41:15.005Z). B: Mac 2 13:41:27.374 설정 조회 `rpc.Unauthenticated`(WARN) → 13:41:29.862 heartbeat, ACK 없음 → 13:41:29.870 `refused by the Control Plane` `"transport":"wss"` `code=Unauthenticated` → `B exit=1`. 서버 `certificate refused` `reason: it is revoked`. 재시도 `--transport wss`: `stream` → 거부, exit 1. 덤으로 `--transport auto`: grpc에서 거부, WSS로 다시 시도하지 않고 exit 1(ADR-033 결정 6). 그 뒤 gate-b revoked·미연결, gate-a connected (`60_revoke.txt`, `61_revoke_retry.txt`) | **PASS** |

## 4단계 방법 (제품 밖의 수단)

- `40_alpnfilter.py`: python3 표준 library만 쓴 TCP relay(이 실행이 쓴 것, 설치 없음, Mac 2의 `/usr/bin/python3`로 `$W2` 안에서 실행). 127.0.0.1에만 bind한다. 첫 TLS record(ClientHello)를 읽어 ALPN에 `h2`가 있으면 연결을 닫고, 아니면 그 record와 이후 byte를 그대로 upstream에 넘긴다. TLS를 끝내지 않는다(Worker와 gateway 사이의 TLS·pin·client 인증서는 그대로). ADR-033 배경의 "ALPN에 h2가 있으면 끊는 망"을 흉내 낸 것이다.
- 배치: 직접 터널(18443)을 닫고 `-R 127.0.0.1:18445:127.0.0.1:18443`으로 다시 열었다. Mac 2에서 filter가 `127.0.0.1:18443 → 127.0.0.1:18445`. B의 등록 주소(127.0.0.1:18443)와 state는 바꾸지 않았다. 끝난 뒤 filter를 TERM으로 끄고 script를 지우고, 18445 터널을 닫고 직접 터널을 다시 열었다(`02_tunnel.txt`).
- 한계: 실제 망 장비가 아니라 loopback의 relay다. gRPC 쪽 실패는 TLS handshake 중의 연결 끊김(`Unavailable`)이다. `DeadlineExceeded`나 "두 heartbeat 간격 동안 답 없음" 경로는 만들지 않았다.

## 측정 (표본이 작다)

| 측정 | 값 | 근거 |
|---|---|---|
| 게시 → 적용 보고 (서버 시각) | A(grpc) 게시 → B(wss) 12.558 s; B(wss) 게시 → A(grpc) 16.121 s | `createdAt` → `reportedAt` |
| 파일 편집 → 상대 Mac 파일 | A → B 38.62 s(보정; 그대로 38.705 s), 그중 편집 → 게시 26.11 s. B → A 38.55 s(보정; 그대로 38.464 s), 그중 편집 → 게시 약 22.41 s | `20_measure_sync.txt` (0.05 s polling) |
| WSS heartbeat RTT (B, 터널 경유) | 폐기 전의 heartbeat 20개(네 번의 wss 실행)는 모두 ACK, 폐기 뒤의 스물한 번째는 ACK 없이 거부(6단계). 값은 ACK를 받은 20쌍의 것: min 8.4 / median 13.0 / p95 24.1 / max 35.1 ms | probe 출력 |
| gRPC heartbeat RTT (B, 터널 경유, 참고) | 3쌍: 108.4, 31.0, 45.6 ms | `30_B_auto_run_log.txt` |
| auto fallback: 시작 → WSS 연결 | B 시작 13:37:15Z, gRPC 거절 후 1.08 s backoff, WSS `connected` 서버 13:37:17.117Z (약 2 s) | `43_…`, `41_…` |
| gateway 재시작 → B(wss) 재연결 | `docker start` 요청부터 6.90 s, 서버 listening부터 4.93 s, healthy부터 3.15 s. B 단절 전체(서버 disconnected → connected) 32.45 s | `51_…`, `70_…` |
| 터널 재개 → B(wss) 재연결 | 재개 요청부터 6.92 s(그 사이 B는 14.2 s backoff 대기 중이었다). 단절 전체 29.50 s | `52_…`, `70_…` |
| 폐기 응답 → B 거부·종료 | 약 14.70 s (보정; 그대로 14.79 s) | `60_…`, `50_…` |

## 관찰 (결함으로 단정하지 않음)

1. **gateway 재시작 뒤 A(Mac 1, auto)가 WSS로 붙었다.** A는 gRPC 실패마다 `next attempt uses WSS`를 내며 gRPC·WSS를 번갈아 시도했고, 서버가 돌아온 뒤 첫 성공이 WSS 시도였다(13:39:49.281 `connected` `"transport":"wss"`, `12_A_run_log.txt` 49–59행). 이후 A는 끝날 때까지 WSS를 썼다(heartbeat 모두 ACK). ADR-033 결정 6("WSS가 살아 있으면 그대로 쓰고 종료되면 다음 시도는 gRPC")과 맞는 동작이다. 다만 서버 재시작 같은 일시 장애 뒤에는 gRPC가 되는 PC도 그 stream이 끝날 때까지 WSS에 남는다.
2. **서버 쪽에서 전송을 구별할 수 없다.** Control Plane 로그의 `worker connected`/`disconnected`에는 transport 필드가 없고, 시작 줄에도 `--gateway-wss` 여부가 없다. Upgrade 요청(`GET /v1/workers/connect`)도 `request` 로그에 나오지 않는다. 전송 확인은 Worker 로그에만 의존했다.
3. dev Compose(`make dev-up`)로는 WSS를 켤 방법이 없다(옵션·환경 변수 없음). 이번에는 사본의 Compose 정의를 고쳤다.
4. 폐기 응답 직후 `/v1/workers`의 B는 이미 `connected=false`였지만 B의 stream은 14.7 s 뒤 heartbeat 거부까지 살아 있었다(gRPC 실행 2와 같은 모양).

## 절차와 다르게 한 것

1. 사본의 Compose 정의에 `--gateway-wss`를 더했다(위 "WSS 켜기").
2. 첫 A·B 실행(`10_A_run_log.txt`, `11_B_wss_run_log.txt`)은 저장 필터(`sed`)가 출력을 block 단위로 모아 실시간으로 볼 수 없었다. 두 Worker를 SIGINT로 멈춰 로그를 비운 뒤 `sed -l`(줄 단위)로 바꾸어 다시 띄웠다(`12_`, `13_`). 첫 실행의 내용은 멈출 때 모두 기록되었고 1단계 근거로 쓴다.
3. 브라우저 대신 curl(`--cacert`, 0600 cookie jar), `make dev-code`는 `script -q /dev/null`로 pty. setup code·발급 code는 0600 파일에서 요청 본문·`enroll` stdin으로만 넘기고 쓴 직후 지웠다. owner passphrase는 무작위로 만들어 버렸다.
4. B의 실행·편집·조회는 모두 `ssh -o BatchMode=yes <mac2> '…'`로 했다. B 종료는 pid 파일의 PID에 `kill -INT`.
5. 4단계의 filter와 터널 배치(위).
6. 5단계 (a)는 `docker stop`/`docker start`로 이 실행의 `<project>-control-1`만 멈췄다(DB container는 그대로). 

## 실패한 시도

- 시나리오 단계는 모두 첫 시도에 결과가 나왔다.
- 위 "절차와 다르게 한 것" 2의 로그 buffering 때문에 A·B를 한 번씩 다시 띄웠다.
- 정리의 `make dev-down` 종료값을 잘못 잡았다(직전 `echo`의 `$?`가 기록됨). 출력에는 container 둘과 network 둘의 `Removed`가 있고, 이후 이 project의 container·volume·network가 0개임을 확인했다(`80_cleanup.txt`).

## 하지 않은 것

- gateway metric 확인(로그만 봤다).
- fallback의 `DeadlineExceeded`·무응답 경로, 실제 망 장비에서의 h2 차단, WSS까지 막힌 경우.
- h2가 막힌 경로에서의 **등록**(등록은 직접 터널로 했다).
- WSS로의 `config rollback`, 인증서 갱신(P1-001D)·trust 변경 중 전송 교체, 1 MiB 한도·idle 만료, 장시간 실행.
- `--transport wss`로 강제한 Worker가 WSS를 끈 서버에 붙을 때(404)의 모습.
- NTP 동기 확인(시계는 SSH 왕복 가운데 값으로만 쟀다).

## 정리 결과 (`80_cleanup.txt`, 두 Mac)

- Worker: B는 폐기로 끝났고 재시도 둘도 exit 1로 끝났다. A는 SIGINT로 종료값 0(13:41:47Z). gate-a를 13:41:51.868Z에 폐기, gate-b는 6단계에서 폐기: 둘 다 revoked.
- 터널: 마지막 터널에 TERM, Mac 1에 터널 ssh process 없음. 4단계의 filter와 18445 터널은 4단계 끝에 이미 거두었다.
- Mac 2: `$W2`(state·개인 key·sync·binary·pid 파일; filter script는 4단계 끝에 지움)를 `rm -r`로 지움(exit 0, 없어짐 확인). worker·worker-probe·alpnfilter process 0, 18080/18443/18444/18445 listener 0. `~/aeos-lab/`의 다른 directory, tmux session, runner process는 건드리지 않았다. Mac 2에서 설치·sudo·전역 설정·shell·ssh 설정·keychain 변경 없음.
- Mac 1: `make dev-down`(container 둘·network 둘 제거), volume `<project>_postgres`를 project label 대조 뒤 지움(exit 0). 이 project의 container·volume·network 0개, 18080/18443 listener 0, worker·터널·보조 process 0. 다른 project의 container는 건드리지 않았다(`aeos-it-*` container는 정리 때 0개였다. 이 실행 전에 있던 것은 다른 작업의 것이고 이 실행이 멈추지 않았다).
- Mac 1의 작업 directory(사본·build, `AEOS_DEV_DIR`의 CA·서명 key·브라우저 key, A의 state와 개인 key, cookie jar, 보조 script)를 지웠다. 남은 것은 이 결과 directory뿐이다: 비밀 값(code·cookie·key)은 들어 있지 않다. 저장 전 필터에 더해 계정 이름, home directory의 절대 경로 prefix, 임시 directory의 절대 경로 prefix, 사설망 주소의 앞부분, mDNS host 이름의 접미사, host alias, scratch 경로 조각으로 grep해 0건을 확인했다.
