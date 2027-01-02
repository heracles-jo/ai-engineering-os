# P1 gate · 두 Worker의 설정 동기화

P1-GATE(REQ-029, AT-029)의 증거 수집 절차다. [P1 계획](../P1_PLAN.md)의 가상 PC와 실제 PC 결과를 따로 적는다. 실패한 단계에서 멈추고 마지막으로 확인한 상태와 실패 시각을 남긴다. 실행할 수 없으면 사유와 함께 미실행으로 적는다. 이 절차로 Phase 전환을 승인하지 않는다.

## 한 Mac 또는 Linux에서 자동으로

저장소 루트에서 mise 도구, Git 2.38 이상, OpenSSL, 로컬 Docker를 준비한다. 운영 DB나 기존 Worker 디렉터리를 지정하지 않는다.

```sh
mise exec -- make test-integration
AEOS_TEST_OWNER=p1-gate-1 mise exec -- scripts/test-integration.sh -v -run '^TestP1GateSmoke$'
AEOS_TEST_OWNER=p1-gate-1 AEOS_GATE_SMOKE_LONG=1 mise exec -- scripts/test-integration.sh -v -run '^TestP1GateSmoke$'
mise exec -- make restore-test
```

첫 명령에 smoke도 들어 있다. 성공 로그를 보려면 둘째 명령으로 따로 실행한다. 스크립트가 임시 PostgreSQL 18.7을 띄우고 끝나면 지운다. 셋째는 제품 주기로 측정하는 선택 실행이다. 환경 변수는 해당 명령에만 설정한다. 넷째는 별도 [복구 훈련](../adr/ADR-026.md)이다. `internal/configrepo/restore_integration_test.go`의 `TestBackupRestore`가 PASS인지 확인하고 `restore drill:` 줄의 RPO 상한과 RTO를 보관한다. SKIP은 복구 성공 증거가 아니다.

[테스트](../../internal/gatesmoke/smoke_integration_test.go)는 실제 Control Plane과 gateway, 별도 state·sync를 쓰는 Worker 둘을 loopback에서 실행한다. 아래 a–e를 차례로 확인하며, 게시된 다섯 revision의 서명 검증을 거친 파일 목록과 SHA-256을 REST로 대조한다. 적용 때마다 양쪽의 revision ID·순번·충돌 수와 충돌 목록 길이를 확인한다. 충돌은 2번의 B에만 한 건이며 해결 뒤 두 목록은 비어야 한다.

c와 실행 마지막에는 새 테스트 DB에서 최초 세션의 tenant 범위로 `config.rejected` 감사 기록을 읽는다. 서버 검사에 보낸 합성 패턴의 `secret.` 규칙이 있어야 하고, Worker에서 제외할 `auth.json`의 `path.secret_name`은 한 건도 없어야 한다. 서버가 받은 경로를 검사하고 거부를 기록하는 동작에 의존한다. 두 파일 모두 게시 이력과 B에 없어야 한다. 거부된 요청의 임시 저장소나 디스크 잔여물은 검사하지 않는다.

- 기본 실행에서는 [테스트 전용 실행 파일](../../internal/gatesmoke/testdata/fast.go)이 `worker.Run`의 `SyncInterval`만 1초(±20%)로 정한다. 등록과 설정 명령은 Worker CLI로 실행한다. 빠른 실행 결과는 제품의 동기화 속도를 나타내지 않는다.
- `AEOS_GATE_SMOKE_LONG=1`이면 `worker run`도 CLI로 실행한다. 설정 조회 간격은 4초(±20%)다(ADR-034, ADR-037 결정 C 8). heartbeat 20쌍을 모으려면 연결 후 약 5분이 필요하다.
- 두 실행 모두 heartbeat는 15초마다 보낸다. [관찰 코드](../../internal/gatesmoke/testdata/probe.go)는 기본 실행 파일에 함께 빌드하고 긴 실행에서는 `go build -overlay`로 CLI에 더한다. gRPC binarylog의 공개 인터페이스로 A의 Connect, B의 첫 실행에서는 PublishConfig, d에서 다시 띄운 B와 e의 재시도에서는 Connect를 본다. 원문은 저장하지 않는다. B가 첫 제안을 준비하면 전송 직전 기다렸다가 A의 게시 뒤에 보낸다. gRPC의 `parent_mismatch`와 같은 부모를 제시한 REST 요청의 HTTP 409 `parent_mismatch`를 모두 확인한다.
- b에서는 해결 전 B의 `config status`에서 충돌 한 건과 경로를, `config diff theme.txt`에서 `-from A`와 `+from B` 두 줄을 확인한다.
- e에서는 B가 새 heartbeat의 ACK를 받은 직후 폐기하고, 응답 직후 A의 `lastSeenAt`을 새로 읽고 이후 증가와 기존 stream 유지를 확인한다. d에서 시작한 B는 Connect가 한 번이어야 한다. 마지막 heartbeat만 ACK 없이 끝나야 하며 폐기 응답 뒤에 보낸 heartbeat에 ACK가 오거나 자동 재접속하면 실패한다. 응답부터 종료 관찰까지 부하와 종료 처리를 감안해 두 주기(30초)를 허용한다. 엄밀한 15초 성능 판정은 하지 않는다. 별도 재시도는 연결 성공이나 heartbeat가 없어야 한다. 두 프로세스 각각 `Unauthenticated` 거부와 종료값 1을 요구한다.

### 자동 실행이 중단되면

`testdb.New`의 DB 접속·생성·migration은 `context.Background()`를 써서 아래 공용 마감이 적용되지 않는다. 여기서 멈추면 Go 테스트 제한 시간까지 걸려 정리할 1분이 남지 않을 수 있다.

Go 테스트 제한 시간의 마지막 1분은 정리에 남긴다. 빌드, CLI, 상주 프로세스, `ps`, HTTP, 감사 조회와 조건·거부 대기에 같은 실행 마감을 적용한다. 정상 종료와 일반 실패 시 자식에 중단 신호를 보내고 stdin을 닫아 대기를 푼다. 12초 뒤에도 남으면 직접 자식을 강제 종료하고 최대 3초 더 기다린다.

테스트 프로세스 자체가 SIGKILL이나 Go timeout panic으로 끝나면 정리를 보장할 수 없다. 하위 프로세스나 임시 디렉터리, 컨테이너가 남을 수 있다. 해당 실행의 임시 경로와 PID를 대조한 뒤 남은 Worker와 Control Plane만 중지하고 종료를 확인한다. `docker ps -a --filter label=aeos.owner=p1-gate-1`에서 이번 실행의 컨테이너 ID를 따로 확인하고 그 ID만 정리한다. label 하나로 일괄 삭제하지 않는다. 임시 디렉터리에 키가 있으므로 공유하지 말고 해당 실행의 디렉터리만 정리한다.

### f. 측정값 읽기

`setup`과 a–f의 `elapsed=`, `--- PASS: TestP1GateSmoke`와 같은 실행의 `P1_GATE_METRICS ` 뒤 JSON 한 줄을 보관한다. Go가 앞에 붙이는 파일명과 줄 번호는 뺀다. [PRD 22행](../PRD.md#L22)의 온라인 Worker 수렴 목표는 충돌이 없을 때 설정 변경 이벤트 후 30초다. 제품 주기에서의 해석과 측정 한계는 [실행 증거](../../context/evidence/P1-GATE/README.md)에 적었다.

| JSON 필드 | 뜻 |
|---|---|
| `long` | 기본 실행은 `false`, 제품 주기 실행은 `true` |
| `heartbeat_rtt_ns` | a부터 A의 같은 stream에서 heartbeat 송신과 해당 seq의 ACK 수신 사이 ns. Hello 제외. 실제 쌍 수 `count`(기본 최소 1, 긴 실행 최소 20), `min`, `median`(짝수는 가운데 둘의 평균, ns 미만 버림), `p95`(작은 순서로 ⌈0.95n⌉번째), `max`. 20쌍 미만이면 p95는 최댓값이다 |
| `publish_to_applied_ns` | 첫 게시의 `createdAt`부터 B의 해당 revision 적용 보고 `reportedAt`까지. DB의 두 트랜잭션 시작 시각 차이다. B의 다음 조회 대기·검증·적용·보고 요청을 포함하며 A의 게시 전 대기와 테스트의 REST 관측 지연은 제외한다 |
| `edit_to_observed_ns` | A에 첫 파일을 쓰기 직전부터 두 Worker의 해당 revision 적용 보고와 B의 파일 내용을 확인할 때까지. 테스트 프로세스의 단조 시계로 잰 상한이며 REST 조회 대기도 포함한다 |
| `controlplane_rss_kib`, `worker_a_rss_kib` | 시나리오 뒤 실행 중인 두 PID의 `ps -o rss= -p PID` 값(KiB). 측정 실패 시 `null`과 `SKIP RSS` 사유를 함께 기록. 최대 사용량은 알 수 없다 |

## 실제 Mac 두 대에서 a–e

서로 같은 commit을 쓴다. Mac 1에서 [로컬 Compose](COMPOSE.md)로 Control Plane을 띄운다. A와 B는 각각 Mac 1과 Mac 2의 **호스트**에서 실행한다. 어느 방향이든 이미 허용된 SSH 연결과 포트 전달이 필요하다. 없으면 미실행으로 적는다. 웹·DB·gateway는 외부에 열지 않는다. 명령은 zsh, 저장소 루트 기준이다. 화면 녹화·명령 추적·터미널 기록을 끈다. 발급 code, 암호문, cookie, 개인 키, 합성 패턴은 로그·증거·명령 인자에 남기거나 공유하지 않는다. 접속 정보와 개인 경로도 기록하지 않는다.

### 준비

1. 두 Mac에서 각각 실행한다. 각자 만든 `W`를 끝까지 쓴다. 빈 개인 디렉터리의 0600 파일에 테스트용 Worker 키를 둔다(보호 수준 약함). Worker를 실행할 PATH의 Git이 **2.38 이상**인지 확인한다.

```sh
umask 077
unset AEOS_ENROLLMENT_CODE AEOS_WORKER_STATE_DIR AEOS_WORKER_SYNC_DIR GRPC_BINARY_LOG_FILTER
sw_vers
uname -m
git --version
W=$(mktemp -d "$HOME/p1-worker.XXXXXXXX")
```

빌드하는 Mac에서만 다음을 실행한다. `git archive` 사본이면 원래 checkout에서 확인한 commit을 `rev`에 넣고 첫 줄을 생략한다. 이때 `make dev-up`에도 같은 `COMMIT`을 준다. 두 Mac의 CPU 아키텍처가 같고 실행 환경이 호환되면 Mac 1에서만 빌드하고 4단계에서 복사해도 된다. 이 경우 Mac 2는 checkout·mise·Go 없이 위 Git만 있으면 된다.

```sh
rev=$(git rev-parse HEAD)
mise exec -- make build COMMIT="$rev"
```

2. Mac 1에서 별도 개발 환경을 만든다. 양쪽에서 아래 포트가 비어 있는지 확인한다. `make dev-code`는 **대화형 터미널**에서 실행해야 한다. 표준 출력을 파일이나 파이프로 돌리면 거부한다. 발급받은 code로 아래 두 방법 중 하나를 택해 최초 설정한다.

```sh
export AEOS_DEV_DIR=$(mktemp -d "$HOME/p1-control.XXXXXXXX")
export AEOS_WEB_PORT=18080 AEOS_GATEWAY_PORT=18443
mise exec -- make dev-up COMMIT="$rev"
openssl x509 -in "$AEOS_DEV_DIR/browser/cert.pem" -noout -sha256 -fingerprint
mise exec -- make dev-code
```

- 브라우저는 개발 전용 프로필에서 fingerprint를 대조하고 [Compose 절차](COMPOSE.md)에 따라 신뢰한다. 인증서 경고를 무시하지 않는다. Console의 `/setup`에서 최초 설정 후 같은 사용자로 `/workers`를 연다.
- curl은 Mac 1에서 Console의 HTTPS 주소(`/setup` 제외)를 넣고 `--cacert`로 검증한다. `-k`는 쓰지 않는다. 임시 cookie jar는 `W` 안에서 0600으로만 쓴다. 요청 본문은 stdin으로 보내고 설정 응답은 버린다. 이후 브라우저의 `/v1/workers`와 `/v1/config/revisions` 조회는 매번 각각 `gate_api "$web/v1/workers"`와 `gate_api "$web/v1/config/revisions"`로 대신한다.

```sh
read 'web?Console HTTPS 주소> '
jar=$(mktemp "$W/cookie.XXXXXXXX")
gate_api() {
  curl -q -fsS --cacert "$AEOS_DEV_DIR/browser/cert.pem" -b "$jar" -c "$jar" "$@"
}
python3 -c 'import getpass,json
print(json.dumps({k:getpass.getpass(k+" ") for k in ("code","loginName","displayName","passphrase")}))' |
  gate_api -H 'Content-Type: application/json' --data-binary @- -o /dev/null "$web/v1/auth/setup"
```

3. 별도 터미널에서 허용된 방향 **하나만** 고른다. `gw`에는 Mac 1의 dev-up이 출력한 Worker gateway(loopback과 포트 18443)를 넣는다. 상대 호스트 키를 대조하고 터널을 유지한다. 두 경우 모두 Mac 2의 18443이 loopback에만 열리고 Mac 1의 gateway로 이어져야 한다. 다른 인터페이스에도 열리면 중단한다. Worker의 TLS와 fingerprint 검사는 그대로다.

```sh
# Mac 2에서 Mac 1로
read 'gw?Worker gateway> '
read 'mac1?Mac 1 SSH 대상> '
ssh -N -o ExitOnForwardFailure=yes -L "${gw}:${gw}" "$mac1"
```

```sh
# Mac 1에서 Mac 2로
read 'gw?Worker gateway> '
read 'mac2?Mac 2 SSH 대상> '
ssh -N -o ExitOnForwardFailure=yes -R "${gw}:${gw}" "$mac2"
```

4. Mac 2에서 직접 빌드하거나, 복사할 경우 Mac 1에서 B의 첫 게시를 멈출 수 있는 빌드를 만든다.

```sh
python3 - <<'PY' > "$W/overlay.json"
import json, pathlib
root = pathlib.Path.cwd()
print(json.dumps({"Replace": {str(root/"cmd/worker/gate_probe.go"):
                              str(root/"internal/gatesmoke/testdata/probe.go")}}))
PY
mise exec -- go build -overlay "$W/overlay.json" -o "$W/worker-probe" ./cmd/worker
```

복사할 때는 Mac 2에서 `mkdir -m 700 "$W/bin"`을 실행한다. 허용된 방향의 `scp`로 Mac 1의 `bin/worker`와 `"$W/worker-probe"`를 Mac 2의 `"$W/bin/worker"`와 `"$W/worker-probe"`로 각각 옮긴다. Mac 2에서는 이후 각 터미널에서 `cd "$W"`를 해 둔다. 양쪽에서 `shasum -a 256 bin/worker "$W/worker-probe"`를 실행해 두 값이 각각 같은지 대조한다.

### a. 등록과 접속

Mac 1의 `/workers`에서 `gate-a`, `gate-b`를 한 대씩 발급한다. 각각 화면에서 gateway fingerprint를 확인하고 일회용 code를 해당 Mac에 직접 입력한다. curl이면 Mac 1에서 아래 요청을 이름별로 한 번씩 보낸다. 응답을 출력하지 말고 `serverFingerprint`는 아래의 `pin`으로, `code`는 해당 `enroll`의 stdin으로만 전달한다(B는 필요하면 SSH stdin). 사용 직후 `unset issued`를 실행한다.

```sh
issued=$(gate_api -H 'Content-Type: application/json' -d '{"name":"gate-a"}' "$web/v1/workers/enrollment-codes")
```

두 Mac에서 각자 다음을 실행한다. curl이면 두 `read` 대신 `pin=$(printf '%s' "$issued" | python3 -c 'import json,sys; print(json.load(sys.stdin)["serverFingerprint"])')`로 pin을 얻고, 같은 방식으로 `code`를 추출해 `printf` 대신 직접 파이프로 보낸다. B는 Mac 1에서 pin과 code를 추출하고 Mac 2에서 등록한다.

```sh
read 'pin?gateway fingerprint (sha256: 포함)> '
read -rs 'one?일회용 code> '
printf '\n'
printf '%s\n' "$one" | bin/worker enroll --server 127.0.0.1:18443 --server-fingerprint "$pin" --state-dir "$W/state" --key-storage file
unset one
P="$W/sync/personal"
```

Mac 1에서 A를 시작한다.

```sh
bin/worker run --state-dir "$W/state" --sync-dir "$W/sync" &
a=$!
```

Mac 2에서 B를 시작한다. 편집·조회용 **다른 터미널**에서는 첫 줄의 경로를 `read 'W?B 디렉터리> '`에 넣고 `P="$W/sync/personal"`을 실행한다. 작업 디렉터리는 B와 같은 저장소 루트(복사한 경우 `cd "$W"`)로 맞춘다.

원격 실행이면 Mac 2에서 먼저 `mkfifo -m 600 "$W/in"`을 실행하고 아래 probe 명령 끝에 `<> "$W/in"`을 붙여 stdin을 읽기·쓰기 양쪽으로 열어 둔다. b에서 `prepared`가 나온 뒤 2번 게시까지 확인하고 Mac 2의 다른 세션에서 `read 'first?1번 UUID> '` 뒤 `printf '%s\n' "$first" > "$W/in"`을 실행한다. 제한은 `prepared`부터 2분이다.

```sh
printf '%s\n' "$W"
GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerConfig/PublishConfig "$W/worker-probe" run --state-dir "$W/state" --sync-dir "$W/sync"
```

Mac 1에서 `/v1/workers`를 새로 읽어 두 이름과 서로 다른 ID, 각각 `connected=true`, `config` 중 `kind=user`의 `status=applied`를 확인한 **뒤에** 파일을 만든다. `kind=tenant` 항목도 함께 나온다. 개인 설정 판정에는 `kind=user`를 쓴다. 처음부터 있던 파일은 보류된다. 개인 설정은 보통 저장 약 17초 뒤에 게시한다(연이은 두 look이 같은 내용을 보고 그것이 처음 보인 지 12초가 지난 뒤. 지움은 2초. (2026-12-27 고침: 이름을 바꾸거나 옮긴 파일도 12초를 기다린다. 전에는 2초로 적혀 있었다. 이 고침은 [소유자 결정 36](../../context/audits/2026-12-28_OWNER_DECISION_36.md) ■ 2가 승인했다.) 훑기가 저장을 놓치면 주기 4초 ±20%의 look이 본다: [ADR-037](../adr/ADR-037.md) 결정 C). 다른 PC의 적용까지는 평소 약 19초이고, ADR-037 결정 C의 표의 모든 줄이 28초 이하다. "모든 경우"가 아니다: 그 표는 두 Worker process가 그 동안 살아 있고, 받는 PC의 적용이 2초 안이며, Control Plane이 답한다는 가정 위에 선다(결정 C "표가 기대는 것"). Worker가 그 사이 다시 시작하면 한 번 약 31–39초가 될 수 있고, 파일 약 1,000개 이상을 바꾸는 revision은 받는 PC의 disk가 바쁠 때 30초를 넘을 수 있으며, 수정 시각이 계속 바뀌는 파일은 그동안 게시되지 않는다(결정 C 4). 이 smoke는 그 가정 안에서 한다(두 Mac이 online이고 파일은 몇 개다). 아래에서 단계마다 최대 90초 기다리고 다음 단계 전에 보고와 파일을 모두 확인한다.

### b. 같은 줄을 바꾼 두 PC

1. A에서 `printf 'initial\n' > "$P/theme.txt"` 실행. B에서 다음을 확인한다. Mac 1의 `/v1/config/revisions`에서 1번의 `id`(UUID)를 확인한다. 숫자 1과 다르다.

```sh
bin/worker config history --state-dir "$W/state"
grep -Fx initial "$P/theme.txt"
```

2. B에서 `printf 'from B\n' > "$P/theme.txt"` 실행. B 실행 터미널에 `prepared`가 나온 뒤 A에서 `printf 'from A\n' > "$P/theme.txt"` 실행. `/v1/config/revisions`에 2번이 뜨면 B 실행 터미널에 **1번의 UUID**를 입력한다. `prepared`부터 2분 안에 끝낸다. `parent_mismatch`가 나오고 다음 동기화에서 충돌이 하나 생겨야 한다. 이력은 여전히 2 → 1이다.
3. A에서 `grep -Fx 'from A' "$P/theme.txt"`, B에서 아래 명령으로 두 내용이 남았는지 본다. 확인 뒤 B의 편집을 선택한다. 3번이 게시되고 두 PC가 모두 `from B`가 되어야 한다.

```sh
grep -Fx 'from B' "$P/theme.txt"
bin/worker config status --state-dir "$W/state"
bin/worker config diff theme.txt --state-dir "$W/state"
```

B의 status는 `1 in conflict`와 `theme.txt`를, diff는 `-from A`와 `+from B`를 보여야 한다. [실제 실행 1](../../context/evidence/P1-GATE/two_mac_run_1/b3_B.txt)에서 B가 연결 중인데도 diff만 `the applied revision is not on this PC whole`로 실패했다(exit 1). 원인은 상대 경로 `--state-dir`였고(제품 결함, P1-003D, main `9bac5d1`에서 고쳤다), 고친 binary의 [실제 실행 2](../../context/evidence/P1-GATE/two_mac_run_2/two_mac_run_2.md)에서는 상대 경로로 status·diff·history·resolve가 모두 exit 0이었다. 다시 실패하면 해결 전에 시각·Git 버전·적용 순번·충돌 수·종료값, 그리고 준 경로의 철자와 작업 directory를 남기고 실패로 기록한다.

```sh
bin/worker config resolve --mine theme.txt --state-dir "$W/state"
```

### c. 제외 규칙

수동 절차의 상태와 이력만으로는 서버의 경로 거부와 로컬 제외를 구별할 수 없다. 이 구분은 자동 실행 c에서 확인한다. A에서 합성 데이터만 쓴다. 마지막 명령은 4번 게시 뒤에 확인한다. `auth.json`은 `path.secret_name`, `sample.toml`은 `secret.`으로 시작하는 사유로 `not sent`여야 한다.

```sh
printf '{}\n' > "$P/auth.json"
python3 -c 'import secrets,string; print("token = \"ghp_"+"".join(secrets.choice(string.ascii_letters+string.digits) for _ in range(36))+"\"")' > "$P/sample.toml"
printf 'allowed\n' > "$P/safe.txt"
bin/worker config status --state-dir "$W/state"
```

B에서 아래 검사가 성공해야 한다. Mac 1의 `/settings/sync` 개인 이력에서 1–3번은 theme.txt만, 4번은 theme.txt와 safe.txt만 있는지 확인한다. 직접 확인할 때는 `/v1/config/revisions/{id}/files?scopeId={scopeId}`에 같은 이력 항목의 두 값을 넣는다.

```sh
grep -Fx allowed "$P/safe.txt" && test ! -e "$P/auth.json" && test ! -e "$P/sample.toml" && echo OK
```

curl로는 개인 이력의 각 항목에서 `id`와 `scopeId`를 읽어 `gate_api "$web/v1/config/revisions/$id/files?scopeId=$scopeId"`로 조회한다. d의 5번도 같은 방법으로 확인한다. URL 전체를 따옴표로 감싼다.

### d. 오프라인

B 실행 터미널에서 Ctrl-C로 종료하고 SSH 터널은 둔다. 원격이면 해당 Worker PID만 확인해 `kill -INT "$pid"`를 보낸다. `/v1/workers`에서 A만 연결된 것을 본다. A에서 `printf 'catch up\n' > "$P/offline.txt"`를 실행한다. 5번 게시 뒤 B가 여전히 미연결이고 B에서 `test ! -e "$P/offline.txt" && echo OK`가 성공하며 `bin/worker config status --state-dir "$W/state"`에 `revision 4`가 나오는지 확인한다. 터널이 살아 있으면 `config history`에는 5번도 보일 수 있다. B의 원래 실행 터미널에서 같은 state로 시작한다.

```sh
bin/worker run --state-dir "$W/state" --sync-dir "$W/sync"
```

양쪽에서 `bin/worker config history --state-dir "$W/state"`가 5번을 따르고 `grep -Fx 'catch up' "$P/offline.txt"`가 성공해야 한다. 5번에는 4번의 두 파일과 offline.txt만 있어야 한다. B에서 c의 검사도 반복한다.

stream과 heartbeat를 직접 세려면 d의 재시작과 e의 재시도 **둘 다** `bin/worker run`을 `GRPC_BINARY_LOG_FILTER=engineering.worker.v1.WorkerGateway/Connect "$W/worker-probe" run`으로 바꾼다. 이 필터는 게시를 멈추지 않는다. Mac 1에도 probe를 빌드했다면 a의 A에도 쓸 수 있다.

### e. 폐기와 종료

Mac 1에서 두 Worker가 연결된 동안 `/workers`의 **gate-b**를 확인하고 폐기한다. curl이면 `/v1/workers`에서 확인한 B의 ID를 `id`에 넣고 `gate_api -X POST -H "Idempotency-Key: $(uuidgen)" "$web/v1/workers/$id/revoke"`를 실행한다. 응답의 ID와 `status=revoked`를 확인하고 즉시 `/v1/workers`에서 A의 `lastSeenAt`을 읽어 둔다. B의 설정 조회가 먼저 `rpc.Unauthenticated` 경고를 낼 수 있다. 다음 heartbeat에서 B가 거부되어 스스로 끝나는지 보고 B 실행 터미널에서 바로 다음을 실행한다.

```sh
echo $?
bin/worker run --state-dir "$W/state" --sync-dir "$W/sync"
echo $?
```

두 번 모두 `refused by the Control Plane`(`Unauthenticated`)과 종료값 1이어야 한다. 일반 Worker 로그에서 `connected`는 d의 재시작부터 종료까지 한 번, 별도 재시도에서는 0번이며 양쪽 모두 `disconnected; connecting again`이 없어야 한다. 이 로그만으로 모든 Connect 시도를 셀 수는 없다. probe라면 각각 `stream` 한 줄, 첫 실행의 마지막 heartbeat만 `rtt` 없이 종료, 재시도에서 heartbeat 0건을 확인한다. `/v1/workers`에서 B는 revoked·미연결, A는 연결 유지와 폐기 응답 후 읽은 `lastSeenAt`의 추가 증가를 확인한다.

### 성공 또는 중단 뒤 정리

실패한 경우에도 아래에서 시작한 항목을 모두 정리한다.

1. Mac 2에서 B가 `prepared`에서 멈춰 있다면 UUID를 입력하지 말고 B 터미널에서 Ctrl-C를 누른다. 빈 줄에서 Ctrl-D로 EOF를 보내도 된다. probe는 입력 대기 중 취소·EOF·2분 경과 시 게시하지 않고 종료값 2로 끝난다. 그 밖에 실행 중인 B도 Ctrl-C로 종료한다.
2. Mac 1에서 이번 A가 실행 중인지 확인하고 시작했던 터미널에서 `kill -INT "$a"` 뒤 `wait "$a"`를 실행한다. 두 Worker가 끝났는지 확인하고 개발 환경에 접속할 수 있으면 등록한 테스트 Worker 중 아직 유효한 것만 폐기한다.
3. SSH 터널을 시작한 쪽에서 Ctrl-C로 종료한다. Mac 1에서 준비 때와 같은 `AEOS_DEV_DIR`로 `mise exec -- make dev-down`을 실행한다. 이 명령은 PostgreSQL volume을 남긴다. **이번 시험 전용이고 버려도 되는 경우에만** 아래 첫 두 줄로 project와 volume 이름·label을 대조한 뒤 마지막 줄을 실행한다.

```sh
project=$(cat "$AEOS_DEV_DIR/project")
docker volume inspect "${project}_postgres"
docker volume rm "${project}_postgres"
```

4. 개발 프로필에 추가한 임시 인증서 신뢰를 제거한다. 이번 시험 전용 개발 디렉터리와 양쪽 `W`(키·cookie jar·FIFO 포함)를 정리한다. 정리하지 못한 항목은 종류만 기록하고 비공개로 보호한다.

## 기록지

| 항목 | 확인할 것 | 실측·시각·PASS/FAIL/미실행 사유 |
|---|---|---|
| 환경 | commit, 양쪽 OS·CPU·Git, 연결 경로, 시작·종료 시각 | |
| a | 두 이름, 연결과 첫 보고 | |
| b | 1번 수신, 2번 뒤 parent_mismatch, 두 편집 보존, 해결 전 status·diff 결과, 3번 합의 | |
| c | 제외 규칙 둘, 4번 허용 파일, B와 서버 목록 | |
| d | B 종료, 5번 게시 시 미연결, 재접속·적용 시각 | |
| e | 폐기·종료 시각, 재시도, 종료값 둘, A의 다음 heartbeat | |
| f (자동) | 실행 환경, PASS와 JSON 한 줄, RSS 생략 사유 | |
| 복구 (별도) | TestBackupRestore 판정, RPO 상한·RTO, 증거 경로 | |

## 남는 한계

가상 실행으로는 Mac 간 통신을 검증할 수 없다. 실제 절차도 SSH 터널을 쓰므로 직접 NAT 통과, WSS, 회선 장애와 장기 단절, OS keychain을 다루지 않는다. 오프라인은 프로세스 중지로 재현한다. 자동 측정은 관찰 코드를 포함한 로컬 한 번의 표본이다. 두 Mac 간 성능, 장기 부하와 운영 복구 목표 달성은 별도 확인이 필요하다.
