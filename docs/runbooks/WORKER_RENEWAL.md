# Worker 인증서 갱신과 gateway 인증서 교체

[ADR-031](../adr/ADR-031.md)(제안)이 정한 것을 운영하는 방법이다. 갱신과 pin 알림은 저절로 일어난다: 사람이 할 일은 gateway 인증서를 바꿀 때와 migration을 되돌릴 때뿐이다.

## Worker 인증서 갱신 (손이 가지 않는다)

- Worker는 인증서 유효 기간의 마지막 1/3(7일 인증서면 끝나기 56시간 전부터)에 새 key로 갱신을 요청하고, 받은 인증서로 바로 다시 붙는다. 같은 Worker이고 다시 등록하지 않는다.
- 확인: `aeos-worker status`의 인증서 fingerprint와 만료가 바뀐다. 서버 log의 `certificate renewed`(Info)와 `certificate not renewed`(reason `pending`·`early`·`refused`·`spent`, heartbeat마다 되풀이되므로 Debug), `renewed certificate in use; the one it renews is revoked`(Info). 감사 기록의 `worker.certificate.renewed`(target `worker:<id> certificate:<새> renews:<옛>`)와 `worker.certificate.activated`(target `worker:<id> certificate:<새> retires:<옛>`, 새 인증서로 stream을 열어 옛 것이 폐기됨). fingerprint는 인증서 DER의 SHA-256(hex)이고, 감사 기록만으로 갱신의 사슬을 따라갈 수 있다.
- Debug log의 reason `spent`: 그 key는 이미 인증서를 받았다(쓰이지 않은 갱신, migration을 되돌려 잃은 갱신 등). gateway가 그 heartbeat의 답에 그렇게 말하고, Worker는 그 key를 버린 뒤 **다음 heartbeat에서** 새 key로 묻는다: 사람이 할 일은 없다. 같은 Worker에 `spent`가 되풀이되면 그 Worker의 log(`the gateway will not certify the key made for the next certificate again`)와 key store를 본다.
- 인증서가 끝나 가는데 `worker.certificate.renewed`가 없고 reason이 `refused`이면 둘 중 하나다. (가) 소유자가 Worker를 등록할 권한을 잃었다: 권한을 되돌리거나 인증서가 끝나기 전에 Worker를 다시 등록한다. (나) Worker CA가 현재 인증서보다 늦게 끝나는 인증서를 서명하지 못한다(CA 자신이 먼저 끝난다): Worker CA를 교체한다(ADR-011). 소유자가 tenant를 떠났으면 갱신이 아니라 접속 자체가 거절된다(`Unauthenticated`).
- **Worker가 "enroll again"으로 끝났는데 Worker 목록에는 연결되어 있으면** key가 복사되어 다른 곳에서 먼저 갱신하고 활성화했을 수 있다(ADR-031 한계 4). 감사 기록의 `worker.certificate.activated`가 진짜 Worker의 인증서(`retires:`)를 은퇴시킨 시각과 새 인증서(`certificate:`)를 본다. 서버 log에는 진짜 Worker의 인증서가 `certificate refused`(reason `it is revoked`)로 남는다. 어느 기계가 열었는지는 기록되지 않는다. 그 Worker를 폐기하고(`POST /v1/workers/{id}/revoke`) PC에서 다시 등록한다.
- 끊겨 있던 Worker가 인증서가 끝난 뒤에 돌아오면 갱신할 수 없다(서버가 끝난 인증서를 받지 않는다). 다시 등록한다.
- keychain이 잠겨 Worker가 쓰는 key를 읽지 못하면 Worker는 오류로 끝난다(ADR-031 한계 14). keychain을 풀고 Worker를 다시 띄운다. 갱신용 key만 지금 읽지 못하면 Worker는 끝나지 않고 그 갱신을 다음 stream에서 다시 받는다.
- Worker가 지우지 못한 옛 key는 `worker.json`의 `staleKeyIds`에 남고, 붙을 때마다 다시 지운다. 오래 남아 있으면 key store(Keychain의 `aeos-worker` 항목, 또는 state directory의 `<id>.key`)의 권한을 본다.

## gateway 인증서 교체 (pin 방식)

gateway가 스스로 만든 인증서를 쓸 때(`gateway init`)의 절차다. 운영자 인증서(`serve --gateway-tls-cert … --gateway-tls-key …`)를 쓰면 Worker는 system root로 확인하므로 이 절차가 필요 없다.

1. `controlplane gateway prepare --ca-dir <dir>`: 다음 인증서 `gateway-next.pem`을 만들고 그 fingerprint를 출력한다. 지금 쓰는 인증서는 그대로다. 이미 준비된 것이 있으면 거절한다.
2. Control Plane(`serve`)을 다시 시작한다. 시작할 때 두 인증서를 읽고, 붙는 Worker의 stream마다 `(지금 pin, 다음 pin)`을 알린다(log `gatewayNextPrepared=true`). DB에는 두지 않는다: 끊겨 있는 Worker는 다시 붙을 때 받는다. Worker는 알림을 받으면 한 번 다시 붙는다(믿는 것이 바뀌면 연결을 새로 만든다). 준비를 거두려면 `gateway-next.pem`을 지우고 다시 시작한다: 지금 인증서로 붙는 Worker는 다음 pin을 잊는다. 그때 끊겨 있던 Worker는 다시 붙을 때까지 다음 pin을 믿는다.
3. Worker가 알림을 받을 시간을 둔다. 받았는지는 각 PC의 `worker.json`의 `nextServerPin`으로만 볼 수 있다(화면은 없다, ADR-031 한계 5).
4. `controlplane gateway rotate --ca-dir <dir>`: 준비된 인증서를 제자리에 놓는다("prepared certificate"). Control Plane을 다시 시작한다. 알림을 받은 Worker는 새 인증서로 붙고 그것을 pin으로 삼는다(그리고 한 번 더 다시 붙는다). 그때까지 끊겨 있던 Worker는 다시 붙을 때 그렇게 한다.
5. 알림을 받지 못한 Worker는 예전처럼 PC에서 Worker를 멈추고 `aeos-worker trust-server --fingerprint <새 fingerprint>`를 실행한 뒤 Worker를 다시 띄운다.

### gateway의 key가 탈취되었다고 의심되면

이 절차를 쓰지 않는다: 알림은 지금 인증서로 인증된 연결로 가므로, 그 key를 가진 쪽도 같은 알림을 보낼 수 있다. 돌고 있는 Worker가 `worker.json`의 변경을 알아채는 것(heartbeat마다, ADR-031 한계 13)에도 기대지 않는다. 순서:

1. `gateway-next.pem`을 **먼저** 지운다(남아 있으면 다음 `rotate`가 그것을 제자리에 놓는다: 의심되는 key일 수 있다).
2. `gateway rotate`(준비된 것이 없으니 새로 만든다)로 바꾸고 서버를 다시 띄운다. 출력된 `Gateway certificate fingerprint`를 Control Plane 기계에서 직접 읽어 적는다(메신저·메일로 받은 값을 쓰지 않는다).
3. PC마다: Worker를 **멈추고**, `aeos-worker trust-server --fingerprint <2에서 적은 값>`을 실행하고, `aeos-worker status`의 `trusted by fingerprint`가 그 값인지 확인한 뒤 Worker를 다시 띄운다. 멈추지 않고 실행해도 `trust-server`는 돌고 있는 Worker와 차례를 지켜 쓰고(state directory lock) Worker는 다음 heartbeat에 그것을 읽지만, 그 사이(15초까지)는 옛 pin으로 확인한 연결이 열려 있을 수 있다.

## migration 00012 되돌리기

`goose down`(또는 `down-to 11`)으로 00012를 되돌리면:

- 표 `worker_control_updates`가 지워진다: ack되지 않은 update(보내지 못한 갱신 인증서)가 사라진다. 그 갱신 인증서는 발급 기록에 남고 **폐기되지 않은 채 끝날 때까지 유효하다**: 그 뒤의 갱신이나 활성화도 그것을 폐기하지 않는다(부모와의 연결 `renewed_from`이 지워졌다). 그 key는 Worker만 가지고 있다.
- `worker_sessions`의 `control_seq`가 지워진다. 이 판의 Worker가 기억하는 seq는 서버에 없게 된다: 다시 00012를 올리면 Worker는 `OutOfRange`를 받고 0부터 다시 받는다.
- `worker_certificates.renewed_from`과 그 외래 key, unique `(tenant_id, worker_id, fingerprint)`가 지워진다: 어느 인증서가 어느 것을 갱신했는지의 행 기록이 사라진다(감사 기록의 `worker.certificate.renewed` target에는 남는다).
- 되돌린 뒤에는 이 판의 Control Plane을 띄우지 않는다: 활성화가 지워진 표·column을 찾다 실패해, 모든 stream이 Hello에 답을 받기 전에 `Unavailable`로 끝난다. 앞 판의 binary로 돌아간다. 이 판의 Worker는 앞 판의 gateway에 붙을 수 있다(`resume_updates`를 모르는 gateway는 update를 보내지 않는다). 그러면 갱신이 없으므로 인증서가 끝나기 전에 다시 00012를 올리거나 다시 등록해야 한다.

**값이 있는 채로 되돌렸다가 다시 올렸을 때** (test `TestRenewalAcrossARollback`):

- 영향을 받은 Worker 찾기: 감사 기록에서 `worker.certificate.renewed`의 `certificate:<fp>` 가운데 같은 `certificate:<fp>`의 `worker.certificate.activated`가 없는 것이, 되돌리기 전에 발급되고 쓰이지 않은 갱신이다. 되돌린 시각 전에 발급된 것만 본다.
- 그 Worker는 스스로 돌아온다(다시 등록하지 않는다): 같은 key로 다시 묻고, registry가 그 key를 `spent`로 답하고, Worker가 그 key를 버리고 다음 heartbeat에 새 key로 묻고, 새 갱신을 받는다. 단 그 Worker의 지금 인증서가 그때까지 끝나지 않아야 한다. 끝났으면 다시 등록한다.
- 남은 위험: 위에서 찾은 갱신 인증서는 끝날 때까지 유효하다. Worker가 그 key를 지웠으면 쓸 수 있는 쪽이 없다. key가 복사되었을 수 있다고 보면 그 Worker를 폐기하고 다시 등록한다(인증서 하나만 폐기하는 운영 명령은 없다: ADR-031 "제안(승인 전)").
