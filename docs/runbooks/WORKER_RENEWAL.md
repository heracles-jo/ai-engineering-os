# Worker 인증서 갱신과 gateway 인증서 교체

[ADR-031](../adr/ADR-031.md)(제안)이 정한 것을 운영하는 방법이다. 갱신과 pin 알림은 저절로 일어난다: 사람이 할 일은 gateway 인증서를 바꿀 때와 migration을 되돌릴 때뿐이다.

## Worker 연결과 WSS fallback

1. [ADR-033](../adr/ADR-033.md)(제안)을 적용한 서버에서 기존 `controlplane serve` 명령에 `--gateway-wss`를 더해 다시 시작한다. `--gateway-addr`와 Worker CA가 필요하다. 같은 port로 TLS 1.3을 gateway까지 통과시킨다. 중간에서 TLS를 끝내거나 인증서를 header로 넘기는 구성은 지원하지 않는다.
2. 새 PC는 평소대로 `enroll`한다. 등록은 HTTPS의 HTTP/1.1로 한 번만 한다. 이미 등록한 PC는 등록과 인증서 설정을 그대로 둔다.
3. `aeos-worker run --transport auto`로 시작한다. 기존 `--sync-dir` 등은 유지한다. 직접 gRPC가 Hello 응답 전에 `Unavailable` 또는 `DeadlineExceeded`로 끝나면 기존 재접속 간격을 기다린 뒤 WSS로 한 번 시도한다. 무응답 감지는 기본 30초다. Worker의 `connected` log에서 `transport`가 `grpc`인지 `wss`인지 본다. WSS가 연결된 동안에는 유지하고 끊기거나 갱신으로 다시 붙을 때 gRPC를 먼저 시도한다.
4. 한 경로만 쓰려면 실행 중인 Worker를 멈추고 `aeos-worker run --transport wss` 또는 `--transport grpc`로 시작한다. 같은 등록으로 둘을 동시에 띄우면 서로의 session을 밀어낸다. 별도 명령에도 각각 지정할 수 있다. 예를 들면 `aeos-worker config history --transport wss`다. `config rollback --to <순번>`도 같은 옵션을 받는다. 두 명령의 기본값도 auto다. 첫 목록 읽기에만 전환을 허용하므로 rollback 응답을 잃으면 history에서 결과부터 확인한다.
5. WSS가 계속 실패하면 서버 옵션과 주소, client 인증서, 신뢰한 서버 인증서, 중간 장비의 WebSocket 허용을 확인한다. `/v1/workers/connect`와 subprotocol `aeos.worker.grpc.v1`을 쓴다. 인증서 거절이나 버전 오류로 종료되면 [복구 절차](RECOVERY.md#worker-gateway와-worker-adr-013)를 따른다. pin을 지워 전환을 시험하지 않는다.
6. WSS를 끄려면 해당 PC에서 직접 gRPC가 통하는지 확인하고 강제 WSS 설정을 거둔 뒤 서버 명령에서 `--gateway-wss`를 빼고 재시작한다. HTTP/2가 계속 막힌 PC는 그동안 연결되지 않는다. DB나 등록 파일을 되돌릴 필요는 없다.

## Worker 인증서 갱신 (손이 가지 않는다)

- Worker는 인증서 유효 기간의 마지막 1/3(7일 인증서면 끝나기 약 56시간 전부터: 실제 유효 기간이 168시간 5분이라 56시간 1분 40초 전)에 새 key로 갱신을 요청하고, 받은 인증서로 바로 다시 붙는다. 같은 Worker이고 다시 등록하지 않는다.
- 확인: `aeos-worker status`의 인증서 fingerprint와 만료가 바뀐다. 서버 log의 `certificate renewed`(Info), `renewed certificate in use; the one it renews is revoked`(Info). 발급하지 않은 결과 `certificate not renewed`(reason `pending`·`early`·`refused`·`spent`)는 heartbeat마다 되풀이되므로 Debug이고, **`serve`의 log는 Info부터라 보이지 않는다**(log 수준을 바꾸는 option은 없다. 4차 리뷰 A-N17). 아래의 진단은 그것 없이 한다. 감사 기록의 `worker.certificate.renewed`(target `worker:<id> certificate:<새> renews:<옛>`)와 `worker.certificate.activated`(target `worker:<id> certificate:<새> retires:<옛>`, 새 인증서로 stream을 열어 옛 것이 폐기됨). fingerprint는 인증서 DER의 SHA-256(hex)이고, 감사 기록만으로 갱신의 사슬을 따라갈 수 있다.
- `spent`(그 key는 이미 인증서를 받았다: 쓰이지 않은 갱신, migration을 되돌려 잃은 갱신 등): gateway가 그 heartbeat의 답에 그렇게 말하고, Worker는 그 key를 버린 뒤 **다음 heartbeat에서** 새 key로 묻는다: 사람이 할 일은 없다. Worker는 갱신 요청을 한 번에 하나만 보내고 그 답을 받은 뒤에 다음 요청을 보내므로, 답이 늦어도(heartbeat 간격보다) `spent`를 놓치지 않는다. 같은 Worker에 `spent`가 되풀이되면 그 Worker의 log(`the gateway will not certify the key made for the next certificate again`)와 key store를 본다.
- 인증서가 창에 들었는데(`aeos-worker status`의 만료가 56시간 안) 연결된 Worker에 `worker.certificate.renewed`가 없으면, 까닭(`refused`)이 log에 보이지 않으므로 둘을 차례로 본다. (가) 소유자가 Worker를 등록할 권한을 잃었다: 권한을 되돌린다. 다시 등록하는 것도 같은 권한(등록 code 발급)이 있어야 하므로 권한 없이 다시 등록할 수는 없다(권한이 있는 다른 구성원이 등록하면 그 사람의 Worker가 된다). (나) Worker CA가 현재 인증서보다 늦게 끝나는 인증서를 서명하지 못한다(CA 자신이 먼저 끝난다. `controlplane ca init`·`ca rotate`가 출력한 `Valid until`): Worker CA를 교체한다(ADR-011). 소유자가 tenant를 떠났으면 갱신이 아니라 접속 자체가 거절된다(`Unauthenticated`).
- **Worker가 "enroll again"으로 끝났는데 Worker 목록에는 연결되어 있으면** key가 복사되어 다른 곳에서 먼저 갱신하고 활성화했을 수 있다(ADR-031 한계 4). 감사 기록의 `worker.certificate.activated`가 진짜 Worker의 인증서(`retires:`)를 은퇴시킨 시각과 새 인증서(`certificate:`)를 본다. 서버 log에는 진짜 Worker의 인증서가 `certificate refused`(reason `it is revoked`)로 남는다. 어느 기계가 열었는지는 기록되지 않는다. 그 Worker를 폐기하고(`POST /v1/workers/{id}/revoke`) PC에서 다시 등록한다.
- 끊겨 있던 Worker가 인증서가 끝난 뒤에 돌아오면 갱신할 수 없다(서버가 끝난 인증서를 받지 않는다). 다시 등록한다.
- keychain이 잠겨 Worker가 쓰는 key를 읽지 못하면 Worker는 오류로 끝난다(ADR-031 한계 14). keychain을 풀고 Worker를 다시 띄운다. 갱신용 key만 지금 읽지 못하면 Worker는 끝나지 않고 그 갱신을 다음 stream에서 다시 받는다.
- Worker log의 "what this Worker trusts or reads keeps changing before the gateway answers a heartbeat; waiting before connecting again"(Warn): gateway가 연결마다 다른 다음 pin을 알리거나(서로 다른 준비 상태의 gateway 둘이 한 주소 뒤에 있음 등), 무언가가 `worker.json`을 계속 바꾼다. Worker는 셋까지 바로 다시 붙고 그 뒤로는 기다린다(ADR-031 결정 11). gateway들의 `gateway-next.pem`을 맞추거나 `worker.json`을 바꾸는 것을 멈춘다.
- "another aeos-worker process holds the state directory": 다른 `aeos-worker` 명령(대개 `enroll`)이 1분 넘게 state directory를 쥐고 있다. 그 명령이 끝나기를 기다리거나 멈춘 뒤 다시 실행한다. 돌고 있는 Worker는 그 동안 기다리고, 멈추라는 신호에는 바로 돌아온다.
- Worker가 지우지 못한 옛 key는 `worker.json`의 `staleKeyIds`에 남고, 붙을 때마다 다시 지운다. 오래 남아 있으면 key store(Keychain의 `aeos-worker` 항목, 또는 state directory의 `<id>.key`)의 권한을 본다.

## gateway 인증서 교체 (pin 방식)

gateway가 스스로 만든 인증서를 쓸 때(`gateway init`)의 절차다. 운영자 인증서(`serve --gateway-tls-cert … --gateway-tls-key …`)를 쓰면 Worker는 system root로 확인하므로 이 절차가 필요 없다.

`gateway prepare`와 `gateway rotate`, 그리고 시작하는 `serve`는 `--ca-dir`의 lock을 쥐고 하나씩 돈다: 함께 실행하면 뒤의 것이 기다린다(1분 넘으면 "another gateway prepare or rotate is changing the directory"로 끝난다. 앞의 것이 끝난 뒤 다시 실행한다). `serve`는 지금 인증서와 준비된 인증서를 그 lock 아래에서 함께 읽는다: 그 사이 끝난 `rotate`의 반쪽을 읽지 않는다(4차 리뷰 B-M16).

`--ca-dir`은 모든 명령(`ca`, `gateway init`·`prepare`·`rotate`, `serve`)이 같은 뜻으로 읽는다: 적힌 경로를 정리한 것이다(`c/link/..`는 link가 가리키는 곳의 부모가 아니라 `c`다). link는 파일을 열 때마다 system이 따른다. 명령이 도는 동안 그 경로의 link나 directory를 옮기지 않는다(ADR-031 한계 18). Worker의 `--state-dir`·`--sync-dir`도 같다.

1. `controlplane gateway prepare --ca-dir <dir>`: 다음 인증서 `gateway-next.pem`을 만들고 그 fingerprint를 출력한다. 지금 쓰는 인증서는 그대로다. 이미 준비된 것이 있으면 거절한다.
2. Control Plane(`serve`)을 다시 시작한다. 시작할 때 두 인증서를 읽고, 붙는 Worker의 stream마다 `(지금 pin, 다음 pin)`을 알린다(log `gatewayNextPrepared=true`). DB에는 두지 않는다: 끊겨 있는 Worker는 다시 붙을 때 받는다. Worker는 알림을 받으면 한 번 다시 붙는다(믿는 것이 바뀌면 연결을 새로 만든다). 준비를 거두려면 `gateway-next.pem`을 지우고 다시 시작한다: 지금 인증서로 붙는 Worker는 다음 pin을 잊는다. 그때 끊겨 있던 Worker는 다시 붙을 때까지 다음 pin을 믿는다.
3. Worker가 알림을 받을 시간을 둔다. 받았는지는 각 PC의 `worker.json`의 `nextServerPin`으로만 볼 수 있다(`aeos-worker status`는 다음 pin을 보여 주지 않는다. 화면도 없다, ADR-031 한계 5).
4. `controlplane gateway rotate --ca-dir <dir>`: 준비된 인증서를 제자리에 놓는다("prepared certificate"). Control Plane을 다시 시작한다. 알림을 받은 Worker는 새 인증서로 붙고 그것을 pin으로 삼는다(그리고 한 번 더 다시 붙는다). 그때까지 끊겨 있던 Worker는 다시 붙을 때 그렇게 한다.
5. 알림을 받지 못한 Worker는 예전처럼 PC에서 Worker를 멈추고 `aeos-worker trust-server --fingerprint <새 fingerprint>`를 실행한 뒤 Worker를 다시 띄운다.

### gateway의 key가 탈취되었다고 의심되면

이 절차를 쓰지 않는다: 알림은 지금 인증서로 인증된 연결로 가므로, 그 key를 가진 쪽도 같은 알림을 보낼 수 있다. 돌고 있는 Worker가 `worker.json`의 변경을 알아채는 것(heartbeat마다, ADR-031 한계 13)에도 기대지 않는다. 순서:

1. `gateway-next.pem`을 **먼저** 지운다(남아 있으면 다음 `rotate`가 그것을 제자리에 놓는다: 의심되는 key일 수 있다).
2. `gateway rotate`(준비된 것이 없으니 새로 만든다)로 바꾸고 서버를 다시 띄운다. 출력된 `Gateway certificate fingerprint`를 Control Plane 기계에서 직접 읽어 적는다(메신저·메일로 받은 값을 쓰지 않는다).
3. PC마다: Worker와 **그 state directory를 쓰는 다른 `aeos-worker` 명령(설정 명령 포함)을 멈추고**, `aeos-worker trust-server --fingerprint <2에서 적은 값>`을 실행하고, `aeos-worker status`의 `trusted by fingerprint`가 그 값인지 확인한 뒤 Worker를 다시 띄운다. 멈추지 않고 실행해도 `trust-server`는 돌고 있는 Worker와 차례를 지켜 쓰고(state directory lock) Worker는 다음 heartbeat에 그것을 읽지만, 그 사이(15초까지)는 옛 pin으로 확인한 연결이 열려 있을 수 있다.

## migration 00012 되돌리기

`goose down`(또는 `down-to 11`)으로 00012를 되돌리면:

- 표 `worker_control_updates`가 지워진다: ack되지 않은 update(보내지 못한 갱신 인증서)가 사라진다. 그 갱신 인증서는 발급 기록에 남고 **폐기되지 않은 채 끝날 때까지 유효하다**: 그 뒤의 갱신이나 활성화도 그것을 폐기하지 않는다(부모와의 연결 `renewed_from`이 지워졌다). 그 key는 Worker만 가지고 있다.
- `worker_sessions`의 `control_seq`가 지워진다. 이 판의 Worker가 기억하는 seq는 서버에 없게 된다: 다시 00012를 올렸을 때 기억하는 seq가 0보다 큰 Worker는 `OutOfRange`를 받고 0부터 다시 받는다(아래).
- `worker_certificates.renewed_from`과 그 외래 key, unique `(tenant_id, worker_id, fingerprint)`가 지워진다: 어느 인증서가 어느 것을 갱신했는지의 행 기록이 사라진다(감사 기록의 `worker.certificate.renewed` target에는 남는다).
- 되돌린 뒤에는 이 판의 Control Plane을 띄우지 않는다: 활성화가 지워진 표·column을 찾다 실패해, 모든 stream이 Hello에 답을 받기 전에 `Unavailable`로 끝난다. 앞 판의 binary로 돌아간다. 이 판의 Worker는 앞 판의 gateway에 붙을 수 있다(`resume_updates`를 모르는 gateway는 update를 보내지 않는다). 그러면 갱신이 없으므로 인증서가 끝나기 전에 다시 00012를 올리거나 다시 등록해야 한다.

**값이 있는 채로 되돌렸다가 다시 올렸을 때** (test `TestRenewalAcrossARollback`, `TestRollbackAfterTheWorkerMoved`):

- **후보 찾기**: 감사 기록에서 되돌린 시각 전의 `worker.certificate.renewed` 가운데 같은 `certificate:<fp>`의 `worker.certificate.activated`가 없는 것. 이것은 후보 목록일 뿐이다. 분류는 **되돌린 때**의 상태를 묻는다: 그 뒤 Worker가 스스로 돌아와 다른 인증서로 옮겼을 수 있으므로 "지금 쓰는 인증서" 하나로 가르지 않는다(4차 리뷰 A-N7).
- **보는 것** (모두 같은 Worker에 대해):
  - 후보 행의 **폐기 여부**: `worker_certificates.revoked_at`(소유자 role로 읽는다).
  - **Worker가 실제로 연 stream의 인증서**: 그 Worker의 `worker_sessions.cert_fingerprint`(지금 열린 행과 지난 행). 서버 log의 연결 줄(`worker connected`)에는 fingerprint가 없다: log에 나오는 fingerprint는 거절된 인증서(`certificate refused`)의 것이다. REST의 Worker 목록은 가장 늦게 **발급된** 인증서를 보여 주므로 쓰지 않는다: 발급만 되고 쓰이지 않은 후보가 거기 나온다.
  - **Worker에 깔린 인증서**: PC의 `aeos-worker status`(`worker.json`이 가리키는 인증서의 fingerprint).
  - **감사의 계보**: 후보 뒤에 같은 Worker에 생긴 `worker.certificate.renewed`·`activated`의 `renews:`·`retires:`.
- **(가) Worker가 받지 못한 갱신**: 후보가 폐기되지 않았고, 그 `certificate:`로 열린 session이 없으며, 그 뒤의 계보가 후보를 `renews:`로 잇지 않는다. 되돌릴 때 Worker는 `renews:`의 인증서를 쓰고 있었다. 그 뒤 Worker는 스스로 돌아온다(다시 등록하지 않는다): 같은 key로 다시 묻고, registry가 `spent`로 답하고, Worker가 그 key를 버리고 다음 heartbeat에 새 key로 묻고, 새 갱신을 받아 활성화한다. 그러면 계보에 `renews:<부모>`인 새 `renewed`와 그것의 `activated`가 생기고 Worker는 그 새 인증서를 쓴다: 그래도 이 후보는 (가)다. 돌아오려면 그 Worker의 인증서가 그때까지 끝나지 않아야 한다. 남는 것: 후보 인증서는 끝날 때까지 유효하다. Worker가 그 key를 지웠으므로 쓸 수 있는 쪽이 없다(key가 복사되었으면 예외다).
- **(나) Worker가 이미 그 갱신으로 옮겼고, 그것으로 stream을 열기 전에 되돌렸다**: 후보가 폐기되지 않았고, 그 `certificate:`로 열린 session이 되돌린 뒤에 있거나, 그 뒤의 계보가 후보를 `renews:`로 잇거나, Worker에 깔린 것이 아직 그것이다. 그 stream이 열려도 활성화가 부모를 찾지 못해 후보의 `worker.certificate.activated`가 남지 않고, **`renews:`의 부모 인증서가 폐기되지 않은 채**(부모 행의 `revoked_at`이 비어 있다) 끝날 때까지 유효하다. Worker는 부모의 key를 이미 지웠다(지우지 못했으면 `staleKeyIds`에 있다). Worker는 그 갱신으로 계속 돌고 다음 창에서 다시 갱신한다: 사람이 할 일은 없다.
- **(다) 새 요청이 대신한 갱신**: 후보가 이미 폐기되어 있고(같은 Worker의 뒤 갱신이 앞선 것을 폐기한다) 그것으로 열린 session이 없다. 남는 것이 없다.
- `OutOfRange`: 다시 올린 뒤 Worker가 기억하는 seq가 서버의 것(`control_seq`, 다시 올리면 0)보다 크면 받는다. 그때 Worker는 seq를 0으로 `worker.json`에 쓰고 다시 붙는다(log "the Control Plane does not know the last update this Worker kept; starting again from zero"). 그 쓰기가 실패하면 Worker는 오류로 끝난다: state directory의 권한을 본다. 기억하는 seq가 0인 Worker는 받지 않는다.
- 남은 위험: (가)의 후보와 (나)의 부모는 끝날 때까지(갱신 인증서는 7일, 부모는 그 남은 수명) 유효하다. key가 복사되었을 수 있다고 보면 그 Worker를 폐기하고 다시 등록한다. 인증서 하나만 폐기하는 운영 명령과 부모의 자동 정리는 없다(ADR-031 "제안(승인 전)", 한계 15).
