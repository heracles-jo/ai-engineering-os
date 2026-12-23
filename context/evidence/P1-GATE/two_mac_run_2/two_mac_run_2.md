# P1 gate · 실제 Mac 두 대 smoke — 실행 2 (2026-12-22, 상대 경로 state directory)

절차서: `docs/runbooks/P1_GATE_SMOKE.md` "실제 Mac 두 대에서 a–e" (commit `9bac5d1`의 판). 실행과 기록만 했다. 저장소의 파일은 이 directory 밖에서 고치지 않았다. 시각은 모두 UTC다. 서버 시각(`createdAt`, `reportedAt`, `lastSeenAt`, `revokedAt`)은 Control Plane DB의 값이다. Worker 로그 JSON 안의 시각은 그 Mac의 시계다(아래 시계 차이 참고). 로그 줄 앞의 `HH:MM:SS.mmm`은 Mac 1이 그 줄을 받은 시각이다.

## 이 실행의 목적과 조건

- 목적: P1-003D(PR #43)의 수정이 들어간 binary로, **Worker의 모든 명령에 상대 경로 `--state-dir`·`--sync-dir`를 주고** a–e를 다시 돌린다. 특히 실행 1에서 실패한 b의 충돌 중 `config diff`를 같은 조건에서 다시 본다.
- commit: `9bac5d1c9bdff9c1af9b59b0e98951bf2c5babbf` (= main, P1-003D 병합). worktree에서 `git archive 9bac5d1`로 푼 사본에서 빌드했다.
- 상대 경로: 두 Mac 모두 Worker의 작업 directory(`$W1`, `$W2`)로 `cd`한 뒤 `enroll`, `run`, `config history|status|diff|resolve`를 **모두** `--state-dir state`(그리고 `run`에는 `--sync-dir sync`)로 주었다. 절대 경로로는 한 번도 돌리지 않았다(대조는 실행 1이다).
- 작업 directory는 link를 거치지 않는 실제 경로다. Mac 1: `$W1`의 `pwd`와 `pwd -P`가 같다(`/tmp` link를 피해 실제 경로로 `cd`, `a_A_enroll.txt`). Mac 2: `$W2`(= `~/aeos-lab/p1-gate-20261222T122634Z`, 새로 만든 0700)의 `pwd`와 `pwd -P`가 같다(`env_mac2.txt`).
- binary SHA-256(양쪽 같다, `env_mac2.txt`와 Mac 1 빌드 출력):
  - `worker` `49ce10e933e772a920ec23334d3a8191ab4de252c7d068a5711d4bf006d5d60a`
  - `worker-probe` `05ea8e169283314c08f82d18dc8c112f2b268f2f58cbbd8782fec6137cf85894` (`go build -overlay`로 `internal/gatesmoke/testdata/probe.go`를 넣은 것)
  - `make dev-up`이 `bin/`을 같은 ldflags로 다시 지었고, 그 뒤 다시 잰 `worker` 해시도 같았다.
- Mac 1: macOS 26.5.2 (25F84), Apple M1 Max, arm64, git 2.56.1(`mise exec`도 같다), go 1.27.5, Docker Engine 29.6.2, Compose v5.3.1 (`env_mac1.txt`).
- Mac 2: macOS 27.0.1 (26A434), Apple M4, arm64, git 2.54.0 (Apple Git-157), go·mise·docker 없음 (`env_mac2.txt`).

## 기록지

| 항목 | 확인할 것 | 실측·시각·판정 |
|---|---|---|
| 환경 | commit, 양쪽 OS·CPU·Git, 연결 경로, 시작·종료 시각 | 위 "조건". 연결: Mac 1 → Mac 2 `ssh -N -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 -R 127.0.0.1:18443:127.0.0.1:18443 <Mac 2>`. Mac 2의 18443 listener는 `127.0.0.1`의 `sshd-sess` 하나였다. 시작 전 두 Mac의 18080/18443은 비어 있었다. 시작 12:25:29Z(사본 생성), dev-up 12:25:42–12:26:16Z, A 시작 12:27:28Z – A 종료 12:34:42Z, 정리 12:34:52Z–12:36Z. **PASS** |
| a | 두 이름, 연결과 첫 보고 | 12:27:57.889Z `/v1/workers`: `gate-a` `01a29db8-5fda-…`, `gate-b` `01a29db8-6215-…`(서로 다름), 둘 다 `status=active`, `connected=true`, `kind=user`의 `status=applied`(A 보고 12:27:29.524Z, B 12:27:32.918Z). 등록 두 번 모두 상대 경로 `--state-dir state`로 exit 0. 증거: `a_A_enroll.txt`, `a_B_enroll.txt`, `workers.txt` "a:". **PASS** |
| b | 1번 수신, 2번 뒤 parent_mismatch, 두 편집 보존, 해결 전 status·diff 결과, 3번 합의 | 1번 `01a29db9-8d6b-…` 12:28:32.984Z 게시, B 적용 보고 12:28:47.688Z, B `config history`가 1번을 따르고 `grep -Fx initial` 성공(`b1_B_history.txt`). B에서 `from B`(Mac 2 12:29:16.990) → B에 `prepared` 12:29:45.651 → A에서 `from A` 12:29:46.598 → 2번 `01a29dbb-148a-…` 12:30:13.108Z(부모 1번) → B 입력(FIFO)에 1번 UUID 12:30:14 → `parent_mismatch` 12:30:14.360(`prepared`부터 28.7 s). B 2번 적용 보고 12:30:31.402Z, `conflictCount=1`, 충돌 `theme.txt`의 base/mine/theirs SHA-256이 각각 `initial`/`from B`/`from A`와 같다. 이력 2 → 1. A `grep -Fx 'from A'`, B `grep -Fx 'from B'` 성공. **충돌 중 B의 네 명령(모두 상대 경로, 12:30:38Z, Git 2.54.0)**: `config status` exit 0 "revision 2 (1 files), 1 in conflict / conflict: theme.txt"; `config diff theme.txt` **exit 0**, `-from A`와 `+from B`; `config history` exit 0, 2(따름) → 1; `config resolve --mine theme.txt` exit 0(Mac 2 12:30:43.277). → 3번 `01a29dbb-cc17-…` 12:31:00.090Z(부모 2번, B가 게시), 보고 B 12:31:00.385Z·A 12:31:05.460Z, 둘 다 3번·충돌 0, 두 Mac 모두 `grep -Fx 'from B'` 성공, 양쪽 history 3 → 2 → 1, B의 3번 뒤 diff "No difference." exit 0. 증거: `b3_B_config_status.txt`, `b3_B_config_diff.txt`, `b3_B_config_history.txt`, `b3_B_config_resolve_mine.txt`, `b3_B_grep.txt`, `b3_A.txt`, `b3_B_after.txt`, `b3_A_after.txt`, `workers.txt` "b2:"·"b3:", `a_b_c_B_probe_log.txt`. **PASS** |
| c | 제외 규칙 둘, 4번 허용 파일, B와 서버 목록 | A에 `auth.json`, 합성 `sample.toml`, `safe.txt` 12:31:32.601 → 4번 `01a29dbc-df80-…` 12:32:10.579Z. A `config status`: `not sent: auth.json (path.secret_name)`, `not sent: sample.toml (secret.github-pat)`, "revision 4 (2 files), 2 not sent". B 4번 적용 보고 12:32:26.567Z, B 검사 `grep -Fx allowed … && test ! -e auth.json && test ! -e sample.toml && echo OK` → OK, B의 personal에는 `.aeos-dir safe.txt theme.txt`만. 서버 파일 목록(`/v1/config/revisions/{id}/files?scopeId=`): 1–3번 theme.txt만, 4번 safe.txt·theme.txt만. 증거: `c_A_status.txt`, `c_B.txt`, `revision_files_after_c.txt`. **PASS** |
| d | B 종료, 5번 게시 시 미연결, 재접속·적용 시각 | B에 SIGINT 12:32:41Z(종료값 0, 터널 유지, Mac 2에 worker process 없음). 12:32:51.737Z `/v1/workers`: A만 connected, B `connected=false`. A에서 `offline.txt` 12:32:56 → 5번 `01a29dbd-e862-…` 12:33:18.416Z, 12:33:19.685Z 조회에서 B 미연결·4번. B에서 `test ! -e offline.txt` OK, `config status` "revision 4"(`d_B_offline.txt`). B 재시작 12:33:25Z(Connect filter probe, 상대 경로) → `connected` Mac 2 12:33:25.919 → 5번 적용 Mac 2 12:33:26.226, 보고 12:33:26.238Z. 양쪽 history 5를 따르고 `grep -Fx 'catch up'` 성공, B에서 c 검사 반복 OK, B status "revision 5 (3 files)". 5번 파일: offline.txt, safe.txt, theme.txt만(`revision_files_after_d.txt`). **PASS** |
| e | 폐기·종료 시각, 재시도, 종료값 둘, A의 다음 heartbeat | B의 heartbeat ACK(Mac 1 수신 12:33:55.919) 직후 폐기 요청 12:33:55.971Z, 응답 12:33:56.082Z(HTTP 200, `status=revoked`, `revokedAt` 12:33:56.008Z). 응답 직후 A `lastSeenAt` 12:33:44.458Z. B: Mac 2 12:33:57.227 설정 조회가 `rpc.Unauthenticated`(WARN, 계속 실행) → 12:34:10.885 heartbeat 송신, ACK 없음 → Mac 2 12:34:10.903 `refused by the Control Plane` `code=Unauthenticated` → 종료값 1(폐기 응답부터 거부 log까지 약 14.7 s(시계 보정), Mac 1이 종료 줄을 받기까지 14.8 s: 30 s 안). B의 Connect stream은 이 실행에서 한 번(`stream` 1줄), 재접속 없음. 재시도(같은 state, 상대 경로, 12:34:16.994–17.006): `stream` 1줄, `connected`·heartbeat 없음, `Unauthenticated`, 종료값 1. 12:34:37Z: B revoked·미연결, A connected, `lastSeenAt` 12:34:29.480Z(> 12:33:44.458Z). A의 stream은 처음부터 한 번, heartbeat 28개 모두 ACK, `connecting again` 0줄. 증거: `e_revoke.txt`, `d_e_B_run_log.txt`, `e_B_retry.txt`, `a_e_A_run_log.txt`, `workers.txt` "e:". **PASS** |
| f (자동) | — | 이 실행의 범위 밖 |
| 복구 (별도) | — | 이 실행의 범위 밖 |

전체: a–e **PASS**. 실행 1에서 실패한 b의 충돌 중 `config diff theme.txt`가 이번에는 상대 경로 `--state-dir state`로 exit 0, `-from A`/`+from B`를 냈다. 같은 충돌 상태에서 `config status`, `config history`, `config resolve --mine`도 상대 경로로 exit 0이었다.

## b의 네 명령 (상대 경로, 충돌 중, Mac 2 `$W2`)

| 명령 | 종료값 | 출력 요지 | 파일 |
|---|---|---|---|
| `./worker config status --state-dir state` | 0 | `revision 2 (1 files), 1 in conflict`, `conflict: theme.txt (this PC changed it, the configuration changed it)` | `b3_B_config_status.txt` |
| `./worker config diff theme.txt --state-dir state` | 0 | `--- the scope: theme.txt` / `+++ this PC: theme.txt` / `-from A` / `+from B` | `b3_B_config_diff.txt` |
| `./worker config history --state-dir state` | 0 | `2 … (this PC follows it)`, `1 …` | `b3_B_config_history.txt` |
| `./worker config resolve --mine theme.txt --state-dir state` | 0 | `theme.txt: this PC's file stays and is published at the Worker's next look.` | `b3_B_config_resolve_mine.txt` |

## 측정 (표본이 작다)

| 측정 | 값 | 근거 |
|---|---|---|
| A에서 파일을 고친 때 → B의 파일이 바뀐 때 | 1번: 37.27 s(시계 보정 약 37.19 s). 4번: 53.97 s(보정 약 53.89 s). 표본 둘 | `measure_edit_to_B.txt`. A 편집 직전 Mac 1 시각 → B 파일 내용이 기대값이 된 Mac 2 시각(0.05 s 간격 polling). 1번: 편집 12:28:10.454 → 게시 12:28:32.984Z(22.53 s) → B 파일 약 14.66 s 뒤. 4번(파일 셋): 편집 12:31:32.601 → 게시 12:32:10.579Z(37.98 s) → B 파일 약 15.91 s 뒤 |
| 게시 → B 적용 보고 (서버 시각, 두 Mac 사이) | 1번 14.704 s, 4번 15.988 s, 3번(B가 게시) → A 5.369 s | `createdAt` → `reportedAt`. B의 다음 조회 대기를 포함한다(제품 주기 15 s ±20%). 2번 → B 18.294 s는 `parent_mismatch`와 충돌 처리를 거친 것이라 따로 둔다 |
| 두 Mac 시계 차이(Mac 2 − Mac 1) | 시작 전 +0.072 ~ +0.091 s, 끝난 뒤 +0.073 ~ +0.087 s (SSH 왕복 0.22–0.27 s의 가운데 값 기준, 불확도 ±0.15 s) | `clock_offset_before.txt`, `clock_offset_after.txt` |
| 재접속 → 밀린 revision 적용 보고 | 0.319 s(Mac 2 로그 시각 그대로), 시계 보정 약 0.40 s (d, 5번) | B 로그 `connected` → `reportedAt` |
| 폐기 응답 → B의 거부 log | 14.82 s(그대로), 보정 약 14.74 s | Mac 1 응답 시각 → Mac 2 로그 `refused` |
| 폐기 응답 → Mac 1이 B의 종료 줄을 받은 때 | 14.835 s | Mac 1 응답 시각 12:33:56.082 → `d_e_B_run_log.txt`의 `B exit=1` 12:34:10.917(둘 다 Mac 1의 시계). 리뷰 뒤에 갈라 적었다(Codex reviewer L1: 거부의 log와 종료를 한 값으로 적었었다) |
| heartbeat RTT | B(터널 경유, d 재시작 뒤): 2쌍 14.0, 20.7 ms. A(Mac 1 loopback, 참고): 28쌍 min 3.9 / median 8.1 / p95 28.2 / max 36.7 ms | probe 출력 |

PRD 22행의 목표(충돌 없을 때 설정 변경 이벤트 후 30 s)와의 대조: A의 파일 편집부터 B 파일까지 37.2 s와 53.9 s였다(실행 1은 35.6 s). 게시부터 B 파일까지는 14.7 s와 15.9 s였다. 편집부터 게시까지(22.5 s, 38.0 s)가 대부분이다: 개인 설정은 12–18 s 간격으로 같은 변경을 두 번 본 뒤 게시한다(절차서 161행). 4번은 파일 세 개를 거의 동시에 썼는데도 38 s였다. 실행한 쪽은 원인을 조사하지 않았다고 적었으나 **A의 로그에 있다**(리뷰 뒤의 정정, 두 reviewer의 지적): `a_e_A_run_log.txt` 43행, 12:31:55.040에 `files were refused and are left out`(`files=1`)이 있고 그 다음 조회인 12:32:10.644에 `changes were published`다. 4번의 편집은 c 단계의 것이라 제외될 파일이 섞여 있었고, 게시 한 번이 거절된 파일 하나를 빼고 다음 조회에서 나머지를 다시 보냈다(`internal/worker/configsync/sync.go`의 그 경로): 조회 주기 하나가 더 들었다. 그러므로 **53.9 s는 거절 한 번이 낀 표본이고, 거절 없는 평범한 변경의 표본은 37.2 s(와 실행 1의 35.6 s)다.** "설정 변경 이벤트"를 게시로 볼지 파일 편집으로 볼지는 판단하지 않았다. 표본은 둘뿐이고 d의 5번은 B가 오프라인이어서 재지 않았다.

## 절차서와 다르게 한 것

1. **Worker의 모든 명령에 상대 경로**(이 실행의 목적): 절차서는 `--state-dir "$W/state" --sync-dir "$W/sync"`(절대 경로)다. 이번에는 `cd "$W"` 뒤 `--state-dir state --sync-dir sync`로 등록·실행·설정 명령을 모두 했다. 파일 조작과 검사도 `sync/personal/…` 상대 경로로 했다.
2. `W`의 위치(62행): `mktemp -d "$HOME/p1-worker.XXXXXXXX"` 대신 Mac 1은 이 세션의 scratchpad 아래 이 실행 전용 directory(실제 경로, `/tmp` link를 거치지 않음), Mac 2는 `~/aeos-lab/p1-gate-20261222T122634Z`(0700)를 썼다. Mac 2에서는 binary를 `$W/bin/worker` 대신 `$W2/worker`, `$W2/worker-probe`에 두었다(124행).
3. 빌드(65–70·112–124행): Mac 1의 `git archive` 사본에서 `mise exec -- make build COMMIT=9bac5d1c…`와 `go build -overlay … -o bin/worker-probe ./cmd/worker`로 짓고 `scp`로 Mac 2에 보냈다(절차서가 허용하는 길). overlay JSON의 root는 사본의 절대 경로로 적었다.
4. `make dev-code`(79행): 대화형 터미널 대신 `script -q /dev/null mise exec -- make dev-code > <0600 파일> </dev/null`로 pty를 주었다. code는 파일에서 읽어 setup 요청 본문 파일(0600)에만 넣었고, 요청 직후 두 파일을 지웠다. 화면·증거에 찍지 않았다.
5. 최초 설정(85–94행): `read`·`getpass` 대신 python으로 본문을 만들었다. `loginName`·`displayName`은 시험용 이름, passphrase는 무작위로 만들어 쓰고 버렸다(이후는 cookie jar만 썼다). curl은 `--cacert <AEOS_DEV_DIR>/browser/cert.pem`, `-k` 없음, cookie jar 0600. 브라우저는 쓰지 않았고 인증서 신뢰를 어디에도 추가하지 않았다.
6. 발급 응답(131행)은 0600 파일에 받아 `serverFingerprint`와 `code`를 python으로 꺼내 `code`는 `enroll`의 stdin으로만(B는 ssh stdin) 넘겼다. 등록 직후 응답 파일을 지웠다.
7. A도 probe 빌드로 돌렸다(148행은 `bin/worker run`): `GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect`로 A의 stream 수, heartbeat와 ACK를 보려고(216행이 허용). PID는 `sh -c 'echo $$ > pid; exec …'`로 남겨 끝낼 때 `kill -INT`를 그 PID에만 보냈다.
8. B는 ssh로 원격 실행했고 probe 입력은 `mkfifo -m 600 in` + `<> in`(154행), UUID는 `printf '<1번 UUID>\n' | ssh <Mac 2> 'cd $W2 && cat > in'`로 넣었다. 첫 시도에 성공했다. B 종료(208행)는 pid 파일의 PID에 `kill -INT`.
9. 측정용 polling: A 편집 직전 Mac 1 시각을 적고, Mac 2에서 python이 0.05 s 간격으로 B 파일 내용을 읽어 기대값이 된 Mac 2 시각을 적었다(b1, c). 절차서에 없는 덤이다. 시나리오의 순서와 내용은 바꾸지 않았다.
10. 개발 환경(75–77행): `AEOS_DEV_DIR`은 `$HOME` 대신 scratchpad 아래 이 실행 전용 경로, Compose project는 `aeos-7ef46db2fc9f9c6b6eb45d1b`(이 실행이 만든 것). port는 절차서 그대로 18080/18443.
11. 정리(236–242행): `make dev-down` 뒤 이 project의 PostgreSQL volume을 `docker volume inspect`로 project label을 대조하고 이름을 정확히 적어 지웠다(시험 data뿐).
12. 실행 1의 덤이었던 REST `POST /v1/config/revisions` 409 확인은 이번에 하지 않았다(절차서의 수동 단계가 아니다).

## 실제로 돌린 명령 (비밀·접속 정보 뺀 꼴)과 exit code

Mac 1 (`umask 077`; `$W1` = scratchpad의 이 실행 directory 아래 `wA`):
```
git -C <worktree> archive 9bac5d1 | tar -x -C <scratch>/src                                  # 0
mise exec -- make build COMMIT=9bac5d1c9bdff9c1af9b59b0e98951bf2c5babbf                      # 0
mise exec -- go build -overlay <priv>/overlay.json -o bin/worker-probe ./cmd/worker         # 0
AEOS_DEV_DIR=<scratch>/control AEOS_WEB_PORT=18080 AEOS_GATEWAY_PORT=18443 mise exec -- make dev-up COMMIT=9bac5d1c…   # 0 (12:25:42–12:26:16)
openssl x509 -in <AEOS_DEV_DIR>/browser/cert.pem -noout -sha256 -fingerprint               # 0
script -q /dev/null mise exec -- make dev-code > <priv 0600>                                # 0
curl … POST /v1/auth/setup                                                                  # HTTP 200
curl … POST /v1/workers/enrollment-codes {"name":"gate-a"} / {"name":"gate-b"}              # HTTP 201 ×2
cd $W1; <code> | worker enroll --server 127.0.0.1:18443 --server-fingerprint <pin> --state-dir state --key-storage file   # 0
ssh -N -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 -R 127.0.0.1:18443:127.0.0.1:18443 <Mac 2>   # 12:26 – 12:35 (TERM로 끝냄)
cd $W1; GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect worker-probe run --state-dir state --sync-dir sync </dev/null   # SIGINT 뒤 0
cd $W1; printf 'initial\n' / 'from A\n' > sync/personal/theme.txt
cd $W1; printf '{}\n' > sync/personal/auth.json; python3 -c '<절차서 193행>' > sync/personal/sample.toml; printf 'allowed\n' > sync/personal/safe.txt
cd $W1; printf 'catch up\n' > sync/personal/offline.txt
cd $W1; worker config history|status --state-dir state                                     # 0
curl … POST /v1/workers/<gate-b>/revoke  (Idempotency-Key)                                  # HTTP 200
curl … POST /v1/workers/<gate-a>/revoke  (정리)                                             # HTTP 200
mise exec -- make dev-down                                                                  # 0
docker volume rm aeos-7ef46db2fc9f9c6b6eb45d1b_postgres                                     # 0
```
Mac 2 (`cd $W2`, `umask 077`, `AEOS_ENROLLMENT_CODE AEOS_WORKER_STATE_DIR AEOS_WORKER_SYNC_DIR` unset):
```
mkdir -m 700 ~/aeos-lab/p1-gate-20261222T122634Z                                            # 0 (~/aeos-lab은 이미 있었다)
scp worker worker-probe → $W2                                                               # 0
<code via ssh stdin> | ./worker enroll --server 127.0.0.1:18443 --server-fingerprint <pin> --state-dir state --key-storage file   # 0
mkfifo -m 600 in; GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerConfig/PublishConfig ./worker-probe run --state-dir state --sync-dir sync <> in   # SIGINT 뒤 0
printf 'from B\n' > sync/personal/theme.txt
printf '<1번 UUID>\n' > in
./worker config history --state-dir state                                                   # 0 (매번)
./worker config status --state-dir state                                                    # 0 (매번)
./worker config diff theme.txt --state-dir state                                            # 0 (충돌 중: -from A/+from B), 0 (3번 뒤 "No difference.")
./worker config resolve --mine theme.txt --state-dir state                                  # 0
GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect ./worker-probe run --state-dir state --sync-dir sync </dev/null   # 1 (폐기 뒤 스스로)
(재시도) 같은 명령                                                                           # 1
rm -r ~/aeos-lab/p1-gate-20261222T122634Z                                                   # 0
```

## 실패한 시도

시나리오 단계는 모두 첫 시도에 했다. 명령 실수 둘은 판정과 무관하다: b1에서 A의 `config history`를 부르는 보조 명령이 명령 전체를 한 파일 이름으로 넘겨 exit 127로 실행되지 않았고, 보조 함수를 고쳐 같은 명령을 다시 돌렸다(`b1_A_history.txt`는 다시 돌린 결과). A 시작 시각을 적는 `date`의 `%3N`이 macOS에서 지원되지 않아 로그 첫 줄이 `…28.3NZ`로 찍혔고, 기록 뒤 `…28Z`로 고쳤다(초 단위까지는 그 줄의 값이다).

## 확인하지 못한 것 · 관찰

1. 상대 경로의 범위: 이번에 본 것은 link를 거치지 않는 작업 directory에서의 상대 경로다. 작업 directory가 symlink를 거칠 때(예: Mac 1의 `/tmp`)의 상대 경로, `config resolve --theirs`, A(충돌 없는 쪽)에서의 충돌 중 diff, Control Plane의 상대 `--config-dir`(P1-003D가 함께 고친 곳)은 이 실행에서 보지 않았다.
2. d에서 B가 오프라인일 때 B의 `config history`가 5번까지 보였다(`d_B_offline.txt`, "(this PC follows it)"은 4번). 실행 1과 같다. 터널이 살아 있어 서버에 물은 것으로 보인다(확인하지 않았다). 오프라인 판정은 `config status`("revision 4")로 했다.
3. e에서 폐기 응답 직후 `/v1/workers`의 B가 이미 `connected=false`였다. 그때 B의 stream은 아직 살아 있었고(B 로그에 끊김 없음) 약 14.7 s 뒤(시계 보정, 거부 log 기준. 종료 줄은 14.8 s) heartbeat 거부로 끝났다. 서버 화면의 `connected`는 폐기와 함께 바뀌는 것으로 보인다(원인은 보지 않았다).
4. e에서 B의 첫 거부는 heartbeat가 아니라 설정 조회(`configuration was not followed this time`, `rpc.Unauthenticated`, WARN)였고, 프로세스는 다음 heartbeat의 거부로 끝났다. 실행 1과 같다.
5. `config.rejected` 감사 기록, `/settings/sync` 화면, 브라우저 경로는 보지 않았다.
6. B의 heartbeat RTT는 2쌍뿐이다(B의 첫 실행은 PublishConfig filter였다). 성능 판단에 쓸 수 없다.
7. 시계는 NTP 동기 여부를 확인하지 않았고 SSH 왕복 가운데 값으로만 쟀다.
8. "A 편집 → B 파일"의 4번 표본(53.9 s)에서 편집부터 게시까지 38.0 s가 걸린 까닭은 실행한 쪽이 보지 않았다. 리뷰에서 찾았다: 게시가 파일 하나를 거절당해 조회를 한 번 더 거쳤다(위 "측정"의 정정).
9. 따로 저장한 출력이 없어 실행한 쪽의 보고로만 남은 것(Codex reviewer L2): Mac 1에서 지은 binary의 SHA-256(Mac 2의 값은 `env_mac2.txt`에 있다), 시작 전 port 18443·18080이 비어 있었다는 것, 임시 비밀 파일의 권한(0600)과 쓴 뒤의 삭제, Mac 1 작업 directory가 link를 거치지 않는다는 것(증거에는 두 경로가 자리표시로 가려져 판정 줄만 남았다), Mac 1 임시 directory의 삭제. 이 목록은 환경과 정리의 것만이다: 단계 안의 확인 가운데에도 출력 없이 기록지의 말로만 남은 것이 있다(Mac 2의 18443 listener가 loopback의 `sshd-sess` 하나였다는 것, 처음 설정의 HTTP 200과 등록 code 발급의 HTTP 201 둘, B의 probe 입력(FIFO)에 1번 revision의 UUID(`01a29db9-8d6b-…`, `revisions.txt`의 seq 1)를 넣은 시각. 개인 scope의 id(`01a29db8-9547-…`)가 아니다: 이 이름은 PR #44 리뷰 뒤에 고쳤다).

## 정리 결과

증거: `cleanup.txt`.

- Worker: B는 폐기로 스스로 끝났고 재시도도 끝났다(둘 다 1). A는 SIGINT로 종료값 0(12:34:42Z).
- 유효한 test Worker: gate-a를 12:34:52.275Z에 폐기. gate-b는 e에서 폐기. 둘 다 `revoked`.
- 터널: ssh에 TERM. Mac 1에 터널 ssh process 없음, Mac 2의 18080/18443 listener 없음.
- Mac 2: `$W2`(개인 key·state·FIFO·binary 포함)를 `rm -r`로 지웠고 없어진 것을 확인. 이 실행의 process 0, worker·worker-probe process 0, 18080/18443 listener 0. `~/aeos-lab/`과 그 안의 다른 directory, tmux session, runner process는 건드리지 않았다. Mac 2에서 Docker·sudo·전역 설정·shell 설정·ssh 설정·keychain·설치를 쓰거나 바꾸지 않았다.
- Compose(Mac 1): `make dev-down` exit 0(이 project의 container와 network 제거), 이 project의 volume을 지움(exit 0). 이 project label의 container·volume·network 0개. Mac 1의 18080/18443 listener 없음. 다른 project의 container와 `aeos-it-*` container(1개, 다른 작업)는 건드리지 않았다.
- Mac 1의 임시 파일: scratchpad의 이 실행 directory 전체(사본·빌드, `AEOS_DEV_DIR`의 CA·서명 key·브라우저 key, A의 state와 개인 key, cookie jar, 보조 script)를 `rm -r`로 지웠고 없어진 것을 확인했다. Mac 1에 worker·터널·보조 process 없음(`ps`). 남긴 것 없음.
- 증거에서 뺀 것: 접속 정보(주소·계정·host alias), home 경로, scratchpad 경로는 증거 파일에 넣지 않았다(`$W1`·`$W2`·`<HOME>`·`<scratch>`·`<Mac 2>`). 빌드 출력은 넣지 않았다(명령과 해시는 위에 있다). 일회용 code, setup code, cookie, 개인 key는 어떤 파일에도 남기지 않았다.

## 절차서에서 틀렸거나 따라 하기 어려웠던 곳

1. 181행: "원인은 조사 중"과 재발 시 기록하라는 문장은 P1-003D 뒤로는 맞지 않는다. 이번 실행(상대 경로)에서 diff가 기대대로 나왔다. 실행 1의 실패 원인이 상대 경로였다는 것을 적을 수 있다.
2. 62행: `mktemp -d "$HOME/…"`는 절대 경로를 만든다. 상대 경로로 돌릴 사람을 위해 "`cd "$W"` 뒤 상대 경로도 된다"를 적을 수 있다.
3. 79행 `make dev-code`: 대화형 터미널이 없을 때 `script -q /dev/null`로 pty를 주는 방법은 적혀 있지 않다(실행 1과 같다).
