# Worker 인증서 갱신과 gateway 인증서 교체

[ADR-031](../adr/ADR-031.md)(제안)이 정한 것을 운영하는 방법이다. 갱신과 pin 알림은 저절로 일어난다: 사람이 할 일은 gateway 인증서를 바꿀 때와 migration을 되돌릴 때뿐이다.

## Worker 인증서 갱신 (손이 가지 않는다)

- Worker는 인증서 유효 기간의 마지막 1/3(7일 인증서면 끝나기 약 56시간 전부터: 실제 유효 기간이 168시간 5분이라 56시간 1분 40초 전)에 새 key로 갱신을 요청하고, 받은 인증서로 바로 다시 붙는다. 같은 Worker이고 다시 등록하지 않는다.
- 확인: `aeos-worker status`의 인증서 fingerprint와 만료가 바뀐다. 서버 log의 `certificate renewed`(Info), `renewed certificate in use; the one it renews is revoked`(Info). 발급하지 않은 결과 `certificate not renewed`(reason `pending`·`early`·`refused`·`spent`)는 heartbeat마다 되풀이되므로 Debug이고, **`serve`의 log는 Info부터라 보이지 않는다**(log 수준을 바꾸는 option은 없다. 4차 리뷰 A-N17). 아래의 진단은 그것 없이 한다. 감사 기록의 `worker.certificate.renewed`(target `worker:<id> certificate:<새> renews:<옛>`)와 `worker.certificate.activated`(target `worker:<id> certificate:<새> retires:<옛>`, 새 인증서로 stream을 열어 옛 것이 폐기됨). fingerprint는 인증서 DER의 SHA-256(hex)이고, 감사 기록만으로 갱신의 사슬을 따라갈 수 있다.
- `spent`(그 key는 이미 인증서를 받았다: 쓰이지 않은 갱신, migration을 되돌려 잃은 갱신 등): gateway가 그 heartbeat의 답에 그렇게 말하고, Worker는 그 key를 버린 뒤 **다음 heartbeat에서** 새 key로 묻는다: 사람이 할 일은 없다. Worker는 갱신 요청을 한 번에 하나만 보내고 그 답을 받은 뒤에 다음 요청을 보내므로, 답이 늦어도(heartbeat 간격보다) `spent`를 놓치지 않는다. 같은 Worker에 `spent`가 되풀이되면 그 Worker의 log(`the gateway will not certify the key made for the next certificate again`)와 key store를 본다.
- 인증서가 창에 들었는데(`aeos-worker status`의 만료가 56시간 안) 연결된 Worker에 `worker.certificate.renewed`가 없으면, 까닭(`refused`)이 log에 보이지 않으므로 둘을 차례로 본다. (가) 소유자가 Worker를 등록할 권한을 잃었다: 권한을 되돌린다. 다시 등록하는 것도 같은 권한(등록 code 발급)이 있어야 하므로 권한 없이 다시 등록할 수는 없다(권한이 있는 다른 구성원이 등록하면 그 사람의 Worker가 된다). (나) Worker CA가 현재 인증서보다 늦게 끝나는 인증서를 서명하지 못한다(CA 자신이 먼저 끝난다. `controlplane ca init`·`ca rotate`가 출력한 `Valid until`): Worker CA를 교체한다(ADR-011). 소유자가 tenant를 떠났으면 갱신이 아니라 접속 자체가 거절된다(`Unauthenticated`).
- **Worker가 "enroll again"으로 끝났는데 Worker 목록에는 연결되어 있으면** key가 복사되어 다른 곳에서 먼저 갱신하고 활성화했을 수 있다(ADR-031 한계 4). 서버 log의 `certificate refused`(reason `it is revoked`)를 본다. 그 줄은 셋 가운데 어디서 났는지에 따라 갖는 것이 다르다: 진짜 Worker가 stream을 열거나 heartbeat를 보낼 때 거절되었으면 거절된 인증서의 `fingerprint`가 있고 `workerId`가 없다. session을 여는 사이에, 또는 활성화나 update 교환(update의 ack, 갱신 요청)에서 거절되었으면 `workerId`·`tenantId`·`traceId`가 있고 `fingerprint`가 없다(그때는 `worker_certificates`에서 `worker_id`로 찾아야 하는데, 그 행을 RLS를 지키며 읽는 지원된 명령은 없다). 감사 기록의 `worker.certificate.activated`(진짜 Worker의 인증서를 `retires:`로 은퇴시킨 것)도 증거지만, 감사 행의 action·target을 읽는 지원된 명령은 이 판에 없다(`audit export`는 hash만 낸다). 어느 기계가 열었는지는 기록되지 않는다. 증거를 모으지 못해도 조치는 같다: 그 Worker를 폐기하고(`POST /v1/workers/{id}/revoke`) PC에서 다시 등록한다.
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

0. 절차가 끝날 때까지 그 `--ca-dir`의 다른 gateway 관리(다른 운영자나 자동화의 `gateway prepare`·`rotate`)를 멈춘다. 명령마다 lock을 쥐지만 1과 2 사이는 묶지 않는다: 그 사이 누가 `prepare`하면 2의 `rotate`가 그것을 제자리에 놓는다(6차 리뷰 A-N25).
1. `gateway-next.pem`을 **먼저** 지운다(남아 있으면 다음 `rotate`가 그것을 제자리에 놓는다: 의심되는 key일 수 있다).
2. `gateway rotate`(준비된 것이 없으니 새로 만든다)로 바꾼다. 출력이 "This is the prepared certificate."를 말하면 **멈춘다**: 1 뒤에 누가 준비한 것이 제자리에 놓였다. 서버를 띄우지 않고 0부터 다시 한다(제자리에 놓인 그 인증서는 다시 하는 `rotate`가 새것으로 바꾼다). 그 말이 없으면 서버를 다시 띄운다. 출력된 `Gateway certificate fingerprint`를 Control Plane 기계에서 직접 읽어 적는다(메신저·메일로 받은 값을 쓰지 않는다).
3. PC마다: Worker와 **그 state directory를 쓰는 다른 `aeos-worker` 명령(설정 명령 포함)을 멈추고**, `aeos-worker trust-server --fingerprint <2에서 적은 값>`을 실행하고, `aeos-worker status`의 `trusted by fingerprint`가 그 값인지 확인한 뒤 Worker를 다시 띄운다. 멈추지 않고 실행해도 `trust-server`는 돌고 있는 Worker와 차례를 지켜 쓰고(state directory lock) Worker는 다음 heartbeat에 그것을 읽지만, 그 사이(heartbeat 하나, 보통 15초. Worker가 다른 일에 막혀 있으면 더 길다: ADR-031 한계 13)는 옛 pin으로 확인한 연결이 열려 있을 수 있다. 그래서 멈추는 것이 이 절차다.
4. Control Plane의 CA directory 자체가 새어 나갔다고 보면(`gateway.pem`과 `ca.pem`은 같은 directory에 있다) Worker CA의 key도 탈취된 것으로 다루고 [RECOVERY.md](RECOVERY.md) "Worker CA"의 "key 탈취가 의심된다"를 함께 한다.

이것이 gateway 인증서 침해의 하나뿐인 절차다: [RECOVERY.md](RECOVERY.md)의 gateway 절은 여기를 가리킨다.

## migration 00012 되돌리기

`goose down`(또는 `down-to 11`)으로 00012를 되돌리면:

- 표 `worker_control_updates`가 지워진다: ack되지 않은 update(보내지 못한 갱신 인증서)가 사라진다. 그 갱신 인증서는 발급 기록에 남고 **폐기되지 않은 채 끝날 때까지 유효하다**: 그 뒤의 갱신이나 활성화도 그것을 폐기하지 않는다(부모와의 연결 `renewed_from`이 지워졌다). 그 key는 Worker만 가지고 있다.
- `worker_sessions`의 `control_seq`가 지워진다. 이 판의 Worker가 기억하는 seq는 서버에 없게 된다: 다시 00012를 올렸을 때 기억하는 seq가 0보다 큰 Worker는 `OutOfRange`를 받고 0부터 다시 받는다(아래).
- `worker_certificates.renewed_from`과 그 외래 key, unique `(tenant_id, worker_id, fingerprint)`가 지워진다: 어느 인증서가 어느 것을 갱신했는지의 행 기록이 사라진다(감사 기록의 `worker.certificate.renewed` target에는 남는다).
- 되돌린 뒤에는 이 판의 Control Plane을 띄우지 않는다: 활성화가 지워진 표·column을 찾다 실패해, 모든 stream이 Hello에 답을 받기 전에 `Unavailable`로 끝난다. 앞 판의 binary로 돌아간다. 이 판의 Worker는 앞 판의 gateway에 붙을 수 있다(`resume_updates`를 모르는 gateway는 update를 보내지 않는다). 그러면 갱신이 없으므로 인증서가 끝나기 전에 다시 00012를 올리거나 다시 등록해야 한다.

**값이 있는 채로 되돌렸다가 다시 올렸을 때** (test `TestRenewalAcrossARollback`, `TestRollbackAfterTheWorkerMoved`):

되돌린 때 갱신이 오가던 Worker마다 셋 가운데 하나가 남는다. 어느 것인지는 **맞물린 증거**(그 갱신 인증서가 무엇인지와, 그것이 되돌리기 전에 깔렸는지를 함께 가리키는 기록)가 있을 때만 적는다. 그렇지 않은 것, 증거가 서로 맞지 않는 것은 모두 "판정 불가"이고 그 Worker를 폐기하고 다시 등록한다(아래). 판정이 무엇이든 Worker가 옛 key를 지웠다고 보지 않는다: 지우기는 실패할 수 있고(`staleKeyIds`에 남는다), 갱신을 지킨 뒤 Hello의 답을 받기 전에는 옛 key가 일부러 남아 있다(5차·6차 리뷰 A-N7).

- **(가) Worker가 받지 못한 갱신**: 갱신 인증서 B가 발급되었지만 Worker에 닿기 전에 되돌렸다. B는 폐기되지 않은 채 끝날 때까지(7일) 유효하다. Worker는 스스로 돌아온다: 같은 key로 다시 묻고, registry가 `spent`로 답하고, Worker가 그 key를 버리고 새 key로 갱신을 받는다(그 Worker의 인증서가 그때까지 끝나지 않아야 한다). B의 key는 그 PC에 있거나 있었다.
- **(나) Worker가 B로 옮겼고, 그것으로 stream을 열기 전에 되돌렸다**: Worker는 B를 쓴다. B로 stream이 열려도 활성화가 부모를 찾지 못해 **부모 인증서 A가 폐기되지 않은 채** 끝날 때까지 유효하다. A의 key는 그 PC에 있거나 있었다.
- **(다) 새 요청이 대신한 갱신**: 앞선 갱신 인증서는 뒤 갱신이 이미 폐기했다.

**읽을 수 있는 것** (모두 읽기만 하고, RLS를 지키는 지원된 길이다):

- PC의 `aeos-worker status`: Worker에 **지금 깔린** 인증서의 fingerprint와 만료. 언제 발급되었는지, 무엇을 갱신했는지, 언제 깔렸는지는 말하지 않는다.
- REST `GET /v1/workers`(그 Worker를 볼 수 있는 구성원의 세션): `certFingerprint`·`certExpiresAt`은 **읽은 때** 가장 늦게 발급된 인증서다. 쓰였는지는 말하지 않는다. `lastSeenAt`·`connected`는 지금 붙어 있는지다.
- 서버 log의 `certificate renewed`·`renewed certificate in use; the one it renews is revoked`(Info): `workerId`와 시각이 있고 fingerprint는 없다. Worker log의 "certificate renewed; connecting with it"에도 fingerprint는 없다.

**읽을 수 없는 것**: `worker_sessions`는 Worker마다 마지막 session 한 행만 남고, 새 session이 열리면 그 `cert_fingerprint`를 덮어쓴다(ADR-013): 지난 stream이 어느 인증서로 열렸는지는 남지 않는다. `worker_certificates`의 폐기 여부·`renewed_from`과 감사 행의 `renews:`·`retires:`는 표에 있지만 그 행을 읽는 API·명령은 이 판에 없고(`audit export`는 hash만 낸다), 두 표는 FORCE RLS여서 migration 소유자 role로도 정책을 지나지 않으면 읽히지 않는다. 정책을 끄고 읽는 것은 지원된 운영이 아니다(그렇게 하지 않는다).

**각각으로는 모자란 것**: 아래 어느 하나만으로는 판정하지 않는다.

- 지금 깔린 인증서(`status`): 되돌리기 전에 발급된 인증서가 깔려 있어도, 그것이 갱신 B인지 그 전의 A인지는 `status`가 말하지 않는다(6차 리뷰 A-N7 A: 받지 못한 (가)의 Worker에도 되돌리기 전에 발급된 A가 깔려 있다).
- 되돌린 뒤의 갱신: Worker가 되돌린 뒤 새로 갱신했다는 것은 (나)를 빼지 못한다. B로 옮긴 Worker도 B에서 다시 갱신한다(6차 리뷰 A-N7 B, test `TestRollbackAfterTheWorkerMoved`의 끝).
- log가 없음: 남은 log가 없다는 것은 그 일이 없었다는 증거가 아니다.

**맞물린 증거로 판정하는 것** (모두 갖추어야 한다. 그래서 되돌리기 전에 "되돌리기 전에 남길 것"을 한다):

- **(가)**: ① 되돌리기 전의 기록에 그 Worker의 B(REST `certFingerprint`)와 그때 깔린 A(`status`)가 있고 둘이 다르다. ② 그 REST를 읽은 뒤 서버를 멈출 때까지 서버 log에 그 `workerId`의 `certificate renewed`가 없다(읽은 뒤에 또 발급된 것이 없다). ③ 되돌린 뒤, 그 Worker가 서버에 다시 붙기 전에 읽은 `status`가 A다. ③이면 B는 깔리지 않았다: 깔린 인증서는 Worker가 지킨 것이고, 되돌린 뒤에는 B를 실어 나를 update가 없다.
- **(나)**: ①·②가 같고, ③ 되돌린 뒤 읽은 `status`가 B다. B는 되돌리기 전에만 Worker에 닿을 수 있었으므로 되돌리기 전에 깔렸다. B로 연 stream이 되돌리기 전에 활성화되었다면 A는 이미 폐기되었지만, 그것을 읽을 길이 없으므로 (나)로 다룬다(더 나쁜 쪽).
- **(다)**: 가르지 않는다. (다)는 남는 것이 없는 경우지만, 지원된 기록으로 "앞선 갱신이 뒤 갱신에 폐기되었다"를 보일 수 없다: 위의 (가)·(나)에 들지 않으면 판정 불가다.
- ③의 `status`가 A도 B도 아니면(되돌린 뒤의 갱신이 깔렸다) 판정 불가다. ①이나 ②가 없거나 맞지 않아도(되돌리기 전의 기록이 없다, 읽은 뒤에 `certificate renewed`가 있다, REST의 인증서가 깔린 것과 같아 B를 가리킬 수 없다) 판정 불가다.

**예** (test의 줄거리에 대어 본 것이다):

- `TestRenewalAcrossARollback`: B가 발급되고 Worker에 닿기 전에 되돌린다. 되돌리기 전의 REST가 B, `status`가 A, 그 뒤 `certificate renewed`가 없고, 되돌린 뒤 다시 붙기 전 `status`가 A → **(가)**. 같은 Worker를 다시 붙인 뒤(test는 그 key가 `spent`이고 새 key로 C를 받는 것까지 본다) 처음 읽은 `status`가 C → 판정 불가.
- `TestRollbackAfterTheWorkerMoved`: Worker가 B를 지키고 ack한 뒤, B로 stream을 열기 전에 되돌린다. 되돌리기 전의 REST가 B, `status`가 A(B를 지키기 전에 읽었다) 또는 B. 되돌린 뒤 `status`가 B → ①의 A가 B와 다르면 **(나)**. 되돌리기 전의 `status`도 B였다면 그 둘로는 B가 갱신인지(A가 무엇인지) 가리킬 수 없다 → 판정 불가. test의 끝처럼 B에서 다시 갱신해 C가 깔린 뒤에 처음 읽었다면 → 판정 불가.
- 되돌리기 전에 아무것도 남기지 않았다(가장 흔하다) → **판정 불가**.

**되돌리기 전에 남길 것** (판정할 수 있게 하려면): 서버를 멈추기 직전에 REST `GET /v1/workers`의 Worker마다 `certFingerprint`와 읽은 시각, 그리고 PC마다 `aeos-worker status`를 남긴다. 서버를 멈춘 뒤 그 시각부터의 서버 log를 남긴다. 되돌린 뒤에는 Worker를 서버에 다시 붙이기 전에(그 PC의 Worker를 멈춘 채로) `status`를 읽는다.

**판정과 조치**:

- **(가)**: B가 폐기되지 않은 채 끝날 때까지 유효하고, B의 key는 그 PC에 있거나 있었다(지웠다고 보지 않는다). 그 PC를 믿을 수 있으면(key가 그 밖으로 나가지 않았다) 사람이 할 일은 없다. 아니면 판정 불가와 같이 한다.
- **(나)**: A가 폐기되지 않은 채 끝날 때까지 유효하고, A의 key는 그 PC에 있거나 있었다(`retiredKeyId`·`staleKeyIds`. 지웠다고 보지 않는다). 조치는 (가)와 같다.
- **판정 불가** (위의 (가)·(나)에 들지 않는 모든 것): 그 Worker를 폐기하고(`POST /v1/workers/{id}/revoke`: 그 Worker의 모든 인증서가 거절된다) PC에서 새 code로 `aeos-worker enroll --replace`로 다시 등록한다. (가)·(나)의 남은 인증서가 어느 쪽이든 이것으로 쓸모를 잃는다.
- 어느 판정이든 key가 복사되었을 수 있다고 보면 판정 불가와 같이 한다.
- `OutOfRange`: 다시 올린 뒤 Worker가 기억하는 seq가 서버의 것(`control_seq`, 다시 올리면 0)보다 크면 받는다. 그때 Worker는 seq를 0으로 `worker.json`에 쓰고 다시 붙는다(log "the Control Plane does not know the last update this Worker kept; starting again from zero"). 그 쓰기가 실패하면 Worker는 오류로 끝난다: state directory의 권한을 본다. 기억하는 seq가 0인 Worker는 받지 않는다.
- 남은 위험: (가)의 인증서와 (나)의 부모는 끝날 때까지(갱신 인증서는 7일, 부모는 그 남은 수명) 유효하다. 인증서 하나만 폐기하는 운영 명령, 인증서 행과 감사 행을 읽는 명령, 부모의 자동 정리는 없다(ADR-031 "제안(승인 전)", 한계 15).
