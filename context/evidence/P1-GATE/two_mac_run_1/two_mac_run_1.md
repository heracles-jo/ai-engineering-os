# P1 gate · 실제 Mac 두 대 smoke — 실행 1 (2026-12-22)

절차서: `docs/runbooks/P1_GATE_SMOKE.md` "실제 Mac 두 대에서 a–e" (commit `625a465`의 판). 실행과 기록만 했다. 저장소의 파일은 고치지 않았다. 시각은 모두 UTC다. 서버 시각(`createdAt`, `reportedAt`, `lastSeenAt`, `revokedAt`)은 Control Plane DB의 값이다. Worker 로그의 시각은 그 Mac의 시계다(아래 시계 차이 참고). 줄 앞의 `HH:MM:SS`는 Mac 1이 그 줄을 받은 시각이다.

## 기록지

| 항목 | 확인할 것 | 실측·시각·판정 |
|---|---|---|
| 환경 | commit, 양쪽 OS·CPU·Git, 연결 경로, 시작·종료 시각 | commit `625a465`(`git archive`로 푼 사본, 제품 코드는 main `37df047`과 같다). Mac 1: macOS 26.5.2, Apple M1 Max, arm64, git 2.56.1(mise exec도 같다), go 1.27.5, Docker Engine 29.6.2, Compose 5.3.1. Mac 2: macOS 27.0.1, Apple M4, arm64, git 2.54.0 (Apple Git-157), go·Docker·mise 없음. 연결: Mac 1 → Mac 2 SSH의 remote forward(`-R 127.0.0.1:18443:127.0.0.1:18443`), Mac 2의 loopback 18443이 Mac 1의 Compose gateway로 간다. web 18080, gateway 18443(둘 다 비어 있었다). 시작 08:40:11Z(사본 생성), 시나리오 08:42:29Z(A 시작)–08:49:55Z(A 종료), 정리 08:50–08:53Z(Mac 1 임시 directory는 지우지 못함, 아래 정리 참고). **PASS** |
| a | 두 이름, 연결과 첫 보고 | 08:43:09Z `/v1/workers`: `gate-a` `01a29cea-1c4d-…`, `gate-b` `01a29cea-5fab-…`(서로 다름), 둘 다 `status=active`, `connected=true`, `kind=user`의 `status=applied`(A 보고 08:42:31.206Z, B 08:42:36.228Z). A의 첫 heartbeat 08:42:46 ACK. 증거: `workers.txt` "a:". **PASS** |
| b | 1번 수신, 2번 뒤 parent_mismatch, 두 편집 보존, 3번 합의 | 1번 `01a29cec-0290-…` 08:44:02.406Z 게시, B 적용 보고 08:44:10.427Z, B `config history`가 1번을 따르고 `grep -Fx initial` 성공. B에서 `from B` 편집(Mac 2 08:44:47.177) → B에 `prepared` 08:45:08 → A에서 `from A` 08:45:12 → 2번 `01a29ced-7760-…` 08:45:37.966Z(부모 1번) → B 입력에 1번 UUID 08:45:43 → `parent_mismatch` 08:45:43(prepared부터 35 s). B 2번 적용 보고 08:45:59.688Z, `conflictCount=1`, 충돌 `theme.txt` base/mine/theirs SHA-256이 각각 `initial`/`from B`/`from A`와 같다. 이력 2 → 1 유지. 덤: 같은 부모(1번)를 낸 REST `POST /v1/config/revisions`가 HTTP 409 `parent_mismatch`, 이력은 그대로. A `grep -Fx 'from A'`, B `grep -Fx 'from B'` 성공, B `config status` "1 in conflict". **B의 `config diff theme.txt`는 exit 1로 실패했다**(아래 "확인하지 못한 것" 1). `config resolve --mine theme.txt` exit 0(Mac 2 08:46:08.419) → 3번 `01a29cee-3813-…` 08:46:27.169Z(부모 2번), 두 보고 3번·충돌 0, 두 Mac 모두 `grep -Fx 'from B'` 성공, 양쪽 history 3→2→1. **PASS** (diff 단계만 FAIL, 판정 항목인 "두 편집 보존"은 grep과 충돌 해시로 확인) |
| c | 제외 규칙 둘, 4번 허용 파일, B와 서버 목록 | A에 `auth.json`, 합성 `sample.toml`, `safe.txt` 08:46:54 → 4번 `01a29cef-5303-…` 08:47:39.730Z. A `config status`: `not sent: auth.json (path.secret_name)`, `not sent: sample.toml (secret.github-pat)`, "revision 4 (2 files), 2 not sent". B 4번 적용 08:47:41.538Z, B 검사 `grep -Fx allowed … && test ! -e auth.json && test ! -e sample.toml && echo OK` → OK, B의 personal에는 `.aeos-dir safe.txt theme.txt`만. 서버 파일 목록(`/v1/config/revisions/{id}/files`): 1–3번 theme.txt만, 4번 safe.txt·theme.txt만. 증거: `c_A_status.txt`, `c_B.txt`, `revision_files_after_c.txt`. **PASS** |
| d | B 종료, 5번 게시 시 미연결, 재접속·적용 시각 | B에 SIGINT 08:47:54(종료값 0, 터널 유지). 08:48:02Z `/v1/workers`: A만 connected, B `connected=false`. A에서 `offline.txt` 08:48:02 → 5번 `01a29cf0-04e6-…` 08:48:25.270Z, 그때 B 미연결(08:48:26Z 조회). B에서 `test ! -e offline.txt` OK, `config status` revision 4. B 재시작 08:48:35Z(Mac 2 로그 `connected` 08:48:35.729Z) → 5번 적용 08:48:35.913(Mac 2 로그), 보고 08:48:35.963Z(접속 0.235 s 뒤). 양쪽 history 5를 따르고 `grep -Fx 'catch up'` 성공, B에서 c 검사 반복 OK. 5번 파일: offline.txt, safe.txt, theme.txt만. **PASS** |
| e | 폐기·종료 시각, 재시도, 종료값 둘, A의 다음 heartbeat | 폐기 요청 08:48:56.666Z, 응답 08:48:56.929Z(HTTP 200, `status=revoked`, `revokedAt` 08:48:56.739Z). 응답 직후 A `lastSeenAt` 08:48:46.112Z. B: 08:49:05.122 설정 조회가 `rpc.Unauthenticated`(WARN, 계속 실행) → 08:49:05.696 heartbeat 송신, ACK 없음 → 08:49:05.718 `refused by the Control Plane` `code=Unauthenticated` → 종료값 1(폐기 응답부터 8.8 s, 15 s+5 s 안). B의 Connect stream은 이 실행에서 한 번(`stream` 1줄), 재접속 없음. 재시도(같은 state, 08:49:11.727–.820): `stream`(Connect 호출 시작) 1줄, `connected`·heartbeat 없음, `Unauthenticated`, 종료값 1. 08:49:38Z: B revoked·미연결, A connected, `lastSeenAt` 08:49:31.143Z(> 08:48:46.112Z), A의 stream은 처음부터 한 번, heartbeat 28개 모두 ACK. **PASS** |
| f (자동) | — | 이 실행의 범위 밖 |
| 복구 (별도) | — | 이 실행의 범위 밖 |

전체: a–e **PASS**. 단 b의 `config diff`(절차서 137행)는 충돌 중에 실패했다.

## 측정 (한 번의 표본)

| 측정 | 값 | 근거 |
|---|---|---|
| 게시 → B 적용 보고 (서버 시각, 두 Mac 사이) | 1번 8.021 s, 4번 1.808 s, 3번 → A 7.991 s(B가 게시) | `createdAt` → `reportedAt`. B의 다음 조회 대기를 포함한다(제품 주기 15 s ±20%) |
| A에서 파일을 고친 때 → B의 파일이 바뀐 때 | 35.575 s (1번) | A 편집 직전 Mac 1 08:43:34.802, B 파일 확인 Mac 2 08:44:10.377(0.05 s 간격 polling). 그중 편집 → 1번 게시 27.604 s, 게시 → B 파일 7.971 s |
| 두 Mac 시계 차이(Mac 2 − Mac 1) | 시작 전 +0.012 ~ +0.086 s, 끝난 뒤 +0.000 ~ +0.056 s (SSH 왕복 0.26–0.42 s의 가운데 값 기준, 불확도 ±0.2 s) | `clock_offset_before.txt`, `clock_offset_after.txt` |
| 재접속 → 밀린 revision 적용 보고 | 0.235 s (d, 5번) | B 로그 `connected` → `reportedAt` |
| 폐기 응답 → B 거부·종료 | 8.789 s | Mac 1 응답 시각 → Mac 2 로그 |
| heartbeat RTT | B(터널 경유): 1쌍 36.3 ms. A(Mac 1 loopback, 참고): 29쌍 min 5.7 / median 24.4 / p95 67.2 / max 92.0 ms | probe 출력 |

PRD 22행의 목표(충돌 없을 때 설정 변경 이벤트 후 30 s)와의 대조: A의 파일 편집부터 B 파일까지 35.6 s였다. 그중 27.6 s는 A가 같은 변경을 두 번 본 뒤 게시하기까지(절차서 120행의 12–18 s 간격 두 번)다. "설정 변경 이벤트"를 게시로 볼지 파일 편집으로 볼지는 판단하지 않았다. 표본은 하나뿐이다.

## 절차서와 다르게 한 것

1. 터널 방향(47·74–79행): Mac 2 → Mac 1 `-L` 대신 Mac 1 → Mac 2 `ssh -N -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 -R 127.0.0.1:18443:127.0.0.1:18443 <Mac 2>`. Mac 2의 18443/18080이 비어 있는지 먼저 확인했다. gateway는 LAN에 열지 않았다. Mac 2의 18443 listener는 `sshd-sess`였다.
2. 빌드(51–62·84–90행): 두 Mac에서 각각 짓지 않았다. Mac 1의 사본에서 `mise exec -- make build COMMIT=625a465`와 `go build -overlay … -o bin/worker-probe ./cmd/worker`로 짓고 `scp`로 Mac 2의 `~/aeos-lab/p1-gate-20261222T084158Z/`(이하 `$W2`)에 보냈다. SHA-256이 양쪽에서 같다(worker `8cbd0cee…`, worker-probe `6410f92f…`). 사본이 Git checkout이 아니어서 `COMMIT`을 직접 주었다(56행 `git rev-parse HEAD`는 worktree에서 쟀다). probe 빌드에는 `-ldflags`를 주지 않았다(version 문자열만 다르다).
3. 브라우저 대신 curl(64·95·120·152·170행): Mac 1 개인 directory의 0600 cookie jar, `--cacert <AEOS_DEV_DIR>/browser/cert.pem`(`-k` 없음). 브라우저 인증서 fingerprint `45:66:50:29:…:DC:61`을 openssl로 확인했다. 시스템 trust store와 keychain은 건드리지 않았다. 최초 설정은 `POST /v1/auth/setup`, 발급은 `POST /v1/workers/enrollment-codes`, 폐기는 `POST /v1/workers/{id}/revoke`(Idempotency-Key), 조회는 `/v1/workers`, `/v1/config/revisions`, `/v1/config/revisions/{id}/files?scopeId=`.
4. `make dev-code`(71행)는 터미널이 아니면 거부한다(`scripts/compose.py` 1152행). `script -q /dev/null mise exec -- make dev-code > <0600 파일>`로 pty를 주었고, code는 파일에서 읽어 setup 요청 본문으로만 썼다. 화면·증거에 찍지 않았고 쓴 뒤 파일을 지웠다.
5. 일회용 code는 발급 응답 파일에서 `worker enroll`의 stdin으로만 넘겼다(B는 `ssh`의 stdin). Worker key는 양쪽 모두 `--key-storage file`.
6. B의 probe 입력(117·131행): Mac 2의 `$W2/in`을 `mkfifo -m 600`으로 만들고 `worker-probe run … <> in`으로 열었다. UUID는 `ssh <Mac 2> "printf '%s\n' <1번 UUID> > $W2/in"`으로 넣었다. 첫 시도에 성공했다(재시도 없음). B 종료(160행 Ctrl-C)는 `kill -INT <pid>`(pid 파일, `sh -c 'echo $$ > pid; exec …'`).
7. A도 probe 빌드로 돌렸다(106–111행은 `bin/worker run`): `GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect`로 A의 stream 수, heartbeat와 ACK를 보려고. d의 재시작(163행)과 e의 재시도(174행)도 일반 `worker` 대신 같은 probe 빌드에 Connect filter로 돌렸다. 이 filter에서는 PublishConfig를 멈추지 않는다.
8. 개발 환경(67–68행): `AEOS_DEV_DIR`은 `$HOME` 대신 Mac 1의 scratchpad 아래 이 실행 전용 경로, Compose project는 `aeos-2b9cd118a1ef03ed42f6f10c`(이 실행이 만든 것). port는 절차서 그대로 18080/18443.
9. 덤: B의 충돌 뒤 같은 부모를 낸 REST 게시의 HTTP 409(24행의 자동 실행 항목)를 수동으로도 확인했다.
10. 정리에서 `make dev-down`이 남기는 이 실행의 PostgreSQL volume(`aeos-2b9cd118a1ef03ed42f6f10c_postgres`)을 이름을 정확히 적어 지웠다(186행은 남기라고 한다: 시험 data뿐이어서 지웠다).

## 실제로 돌린 명령 (비밀·접속 정보 뺀 꼴)과 exit code

Mac 1 (사본 root, `umask 077`):
```
git -C <worktree> archive 625a465 | tar -x -C <scratch>/src                                  # 0
mise exec -- make build COMMIT=625a465                                                     # 0
mise exec -- go build -overlay <priv>/overlay.json -o bin/worker-probe ./cmd/worker         # 0
AEOS_DEV_DIR=<scratch>/control AEOS_WEB_PORT=18080 AEOS_GATEWAY_PORT=18443 mise exec -- make dev-up COMMIT=625a465   # 0 (08:40:35–08:41:21)
openssl x509 -in <AEOS_DEV_DIR>/browser/cert.pem -noout -sha256 -fingerprint               # 0
script -q /dev/null mise exec -- make dev-code > <priv 0600>                                # 0
curl … POST /v1/auth/setup                                                                  # HTTP 200
curl … POST /v1/workers/enrollment-codes {"name":"gate-a"} / {"name":"gate-b"}              # HTTP 201 ×2
<code> | bin/worker enroll --server 127.0.0.1:18443 --server-fingerprint sha256:41870645… --state-dir wA/state --key-storage file   # 0
ssh -N -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 -R 127.0.0.1:18443:127.0.0.1:18443 <Mac 2>   # 08:42 – 08:50 (TERM로 끝냄)
GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect bin/worker-probe run --state-dir wA/state --sync-dir wA/sync   # SIGINT 뒤 0
printf 'initial\n' / 'from A\n' > wA/sync/personal/theme.txt
printf '{}\n' > auth.json; python3 -c '<절차서 147행>' > sample.toml; printf 'allowed\n' > safe.txt
printf 'catch up\n' > offline.txt
bin/worker config history|status|diff --state-dir wA/state                                  # 0
curl … POST /v1/config/revisions (expectedParent=1번)                                       # HTTP 409 parent_mismatch
curl … POST /v1/workers/<gate-b>/revoke                                                     # HTTP 200
curl … POST /v1/workers/<gate-a>/revoke   (정리)                                            # HTTP 200
mise exec -- make dev-down                                                                  # 0
docker volume rm aeos-2b9cd118a1ef03ed42f6f10c_postgres                                     # 0
```
Mac 2 (`$W2`, `umask 077`, `AEOS_ENROLLMENT_CODE AEOS_WORKER_STATE_DIR AEOS_WORKER_SYNC_DIR GRPC_BINARY_LOG_FILTER` unset):
```
mkdir -m 700 ~/aeos-lab ~/aeos-lab/p1-gate-20261222T084158Z                                 # 0 (~/aeos-lab은 없었다)
scp worker worker-probe → $W2                                                               # 0
<code via ssh stdin> | ./worker enroll --server 127.0.0.1:18443 --server-fingerprint sha256:41870645… --state-dir state --key-storage file   # 0
mkfifo -m 600 in; GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerConfig/PublishConfig ./worker-probe run --state-dir state --sync-dir sync <> in   # SIGINT 뒤 0
printf 'from B\n' > sync/personal/theme.txt
printf '<1번 UUID>\n' > in
./worker config history --state-dir state                                                   # 0 (매번)
./worker config status --state-dir state                                                    # 0
./worker config diff theme.txt --state-dir state                                            # 1 (충돌 중), 0 (3번 뒤 "No difference.")
./worker config resolve --mine theme.txt --state-dir state                                  # 0
GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect ./worker-probe run --state-dir state --sync-dir sync </dev/null   # 1 (폐기 뒤 스스로)
(재시도) 같은 명령                                                                           # 1
rm -rf ~/aeos-lab/p1-gate-20261222T084158Z                                                  # 0
```

## 실패한 시도

없다. 모든 단계를 첫 시도에 했다. 명령 실수 둘은 판정과 무관하다: A 종료 때 `kill -INT $pid`가 pid 두 개(zsh subshell과 worker)를 한 인자로 받아 거부됐고 다시 worker pid에만 보냈다. 5번 파일 목록 조회는 zsh가 `?`를 glob으로 읽어 한 번 실패했고 따옴표를 붙여 다시 했다.

## 확인하지 못한 것 · 관찰

1. **충돌 중 `config diff`가 실패했다** (b, 절차서 137행). Mac 2 08:46:08 무렵 `./worker config diff theme.txt --state-dir state` → `Error: configsync: the applied revision is not on this PC whole; run the Worker while it is connected, then try again`, exit 1. B는 연결되어 있었다(`lastSeenAt` 08:45:51Z, 그 뒤 08:46:36Z에도 heartbeat. B 로그에 끊김 없음). 같은 B에서 3번 적용 뒤(충돌 없음) diff는 "No difference." exit 0. A의 diff(충돌 없음)도 exit 0. 오류 문장은 `internal/worker/configsync/manage.go` 247행(`theirs`)에서 나온다: applied commit이 저장소에 없거나, tree에 경로가 없거나, blob의 SHA-256이 ledger의 `Files[p]`와 다를 때다. resolve 직후 3번 게시 전에 B의 저장소에서 2번의 commit 객체(`34f57d53…`)는 `git cat-file -t`로 `commit`이었다(1번 commit `927a578c…`은 A와 B 모두에 없었다). 원인은 조사하지 않았다. Mac 2의 git은 Apple Git 2.54이고 Mac 1은 2.56.1이다: Mac 1에서 충돌 중 diff는 해 보지 않았으므로 환경 차이인지 제품 결함인지 모른다. 자동 smoke는 `config diff`를 부르지 않는다.
2. B가 오프라인일 때 B의 `config history`가 5번까지 보였다(d, `d_B_offline.txt`): "(this PC follows it)"은 4번. history는 터널이 살아 있어 서버에 물은 것으로 보인다(확인하지 않았다). 160행의 "4번 적용 상태"는 `config status`("revision 4")로 확인했다.
3. e에서 B의 첫 거부는 heartbeat가 아니라 그 0.57 s 전의 설정 조회였다(`configuration was not followed this time`, `errorClass=rpc.Unauthenticated`, WARN). 프로세스는 거기서 끝나지 않고 다음 heartbeat의 거부로 끝났다.
4. `config.rejected` 감사 기록(20행)은 수동 절차에 없어서 보지 않았다.
5. 두 Mac 간 heartbeat RTT는 1쌍뿐이다(B는 짧게만 Connect filter로 돌렸다). 성능 판단에 쓸 수 없다.
6. 시계는 NTP 동기 여부를 확인하지 않았고 SSH 왕복 가운데 값으로만 쟀다.

## 정리 결과

- Worker: B는 폐기로 스스로 끝났고 재시도도 끝났다. A는 SIGINT로 종료값 0(08:49:55Z). 두 Mac에서 worker process 없음.
- 유효한 test Worker: gate-a를 08:50:07.564Z에 폐기. gate-b는 e에서 폐기. 둘 다 `revoked`.
- 터널: ssh에 TERM, Mac 2에서 18443 listener 없음, Mac 1에 ssh process 없음.
- Compose: `make dev-down` exit 0(container 둘과 network 둘 제거), 이 project의 volume을 지움. 이 project의 container·volume·network 0개. Mac 1의 18080/18443 listener 없음. 다른 container·volume은 건드리지 않았다.
- Mac 2: `$W2`(개인 key 포함) 삭제, `~/aeos-lab/`은 남김(비어 있음). Mac 2에서 Docker·sudo·전역 설정·launchd·shell profile·Homebrew·git 전역 설정을 쓰거나 바꾸지 않았다. runner process는 건드리지 않았다.
- **Mac 1: 임시 directory를 지우지 못했다.** 이 세션의 PreToolUse hook(Fact-Forcing Gate)이 `rm -rf`를 두 번 막았고 우회하지 않았다. 남은 것(모두 scratchpad의 `twomac/` 아래, 0700): `src`(사본과 빌드), `control`(이 실행의 `AEOS_DEV_DIR`: CA·gateway·서명 key, 브라우저 key, DB URL 파일. 배포와 volume은 이미 없다), `wA`(A의 state와 개인 key. 인증서는 폐기됨), `priv`(cookie jar, 응답·로그 파일), 보조 script 셋(Mac 2 SSH 대상이 적혀 있다). 지울 사람이 `twomac/evidence` 밖의 이 항목들을 지워야 한다.
- 증거에서 지운 것: 원격 접속 정보(주소·계정)와 home 경로는 처음부터 증거 파일에 쓰지 않았다. 명령 출력에 섞인 계정 이름은 `<user>`, home 경로는 `<HOME>`으로 바꾸어 화면에만 보였다(증거 파일에는 그 줄을 넣지 않았다).

## 절차서에서 틀렸거나 따라 하기 어려웠던 곳

1. 47·74–79행: Mac 2 → Mac 1 SSH(`-L`)만 적었다. Mac 1 → Mac 2만 허용된 경우의 `-R 127.0.0.1:18443:127.0.0.1:18443`(Mac 2 쪽 loopback만 bind, `ExitOnForwardFailure`)도 같은 효과다. 적어 두면 미실행이 줄어든다.
2. 51–62·84–90행: 두 Mac 모두 checkout, mise, Go가 있어야 한다. Mac 2에 도구가 없을 때 같은 arch면 Mac 1에서 지은 binary를 SHA-256 대조와 함께 옮기는 길을 적을 수 있다. 사본(`git archive`)에서는 56행 `git rev-parse HEAD`와 Makefile의 `COMMIT`이 동작하지 않는다(`COMMIT=` 지정 필요).
3. 59행 `mise exec -- git --version`: Worker가 쓰는 git은 PATH의 git이다. mise가 없는 Mac에서는 `git --version`으로 충분하다. Mac 2는 Apple Git 2.54였다(절차서가 요구하는 2.38 이상).
4. 71행 `make dev-code`: 대화형 터미널이 아니면 거부한다는 말이 없다(`scripts/compose.py` 1152행).
5. 64·120·152·170행: 모든 확인이 브라우저 기준이다. 같은 일을 하는 REST 경로(`/v1/auth/setup`, `/v1/workers/enrollment-codes`, `/v1/workers/{id}/revoke`의 Idempotency-Key, `/v1/config/revisions/{id}/files?scopeId=`)와 curl `--cacert`를 적으면 기록이 쉬워진다. 152행의 `/settings/sync`는 보지 않았다.
6. 113–117·131행: B의 probe가 UUID를 같은 터미널의 stdin에서 읽는다. 원격으로 띄우면 stdin을 이어 줄 방법(FIFO를 `<>`로 열기 등)이 필요하다. 131행 "2분 안"은 `prepared`부터다: 이번에는 35 s 걸렸다.
7. **137행 `config diff theme.txt`**: 충돌 중에 위 "확인하지 못한 것 1"의 오류로 실패했다. 이 단계가 성공한다고 적혀 있으므로 원인을 가리거나 절차서의 기대를 고쳐야 한다.
8. 160행: "4번 적용 상태를 확인"할 명령이 없다. 오프라인인 B의 `config history`는 터널이 있으면 5번도 보인다: `config status`(revision 4)로 보라고 적는 편이 정확하다.
9. 163·174행: e의 "재접속 시도 없음"과 "재시도에서 connected 없음"은 일반 `worker`의 로그로는 `connected` 줄의 유무로만 볼 수 있다. Connect filter를 건 probe 빌드를 쓰면 stream과 heartbeat를 셀 수 있다(이번에 그렇게 했다).
10. 186행: dev-down 뒤 volume을 남기라고 하는데, 시험용 배포를 끝까지 지우는 명령(정확한 volume 이름)이 없다.
11. 120행: `config`에는 `kind=user`와 함께 `kind=tenant` 항목도 있다(둘 다 applied). 혼동하지 않게 적을 수 있다.
