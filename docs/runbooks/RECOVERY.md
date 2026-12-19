# 복구 실행 체크리스트
1. incident ID 생성, 영향 Tenant/Worker/task 판별 및 실행 동결.
2. lease revoke 및 worker credential 폐기, ambiguous external effects 조사.
3. 검증된 backup manifest/스키마 선택, 격리 환경에 복원.
4. PG/Temporal/Git/Object hashes, tenant security, tombstones 검증. 파생 index 재생성.
5. OAuth는 공식 재인증, API vault restore 규정 준수. 이전 lease 폐기.
6. smoke/test evidence 및 RPO/RTO 실측, 승인 후 단계별 resume.

## Worker CA (ADR-011)
CA는 Control Plane host의 directory 하나다(`--ca-dir` 또는 `AEOS_CA_DIR`). `ca.pem`에 CA 인증서와 private key가 있고 `trusted/`에 교체 전 CA의 인증서가 있다. key는 다른 곳에 없다.

- **backup**: `ca.pem`과 `trusted/`를 함께 보관한다. backup은 key의 사본이므로 암호화된 저장소에 두고 접근을 host와 같은 수준으로 제한한다. 복원한 뒤 권한을 확인한다: directory 0700, `ca.pem` 0600. 아니면 서버가 시작하지 않는다.
- **`ca.pem`을 잃었다**: 데이터 손실은 없다. `controlplane ca init --ca-dir <dir>`로 새 CA를 만들고 서버를 띄운다. 옛 CA가 서명한 인증서는 더 받지 않으므로 모든 Worker가 새 code로 다시 등록한다.
- **정기 교체**: 서버를 멈추고 `controlplane ca rotate --ca-dir <dir>`, 다시 띄운다. 옛 CA의 인증서가 `trusted/`에 남아 그 CA가 서명한 Worker 인증서는 만료(최대 7일)까지 유효하다. 명령이 알려 준 시각이 지나면 `trusted/`의 그 파일을 지우고 서버를 다시 띄운다.
- **서버를 멈추지 않고 교체했다**: 돌고 있는 서버는 다시 뜰 때까지 옛 key로 서명한다. 바로 다시 띄우고, `trusted/`의 파일은 그 재시작에서 7일 뒤에 지운다. 명령이 알려 준 시각은 서버가 멈춰 있었을 때만 맞다.
- **CA가 만료되었다**(10년): 서버가 "the CA certificate is not valid now; rotate it"로 시작하지 않는다. `ca rotate`는 만료된 CA도 바꾼다. 만료된 CA가 서명한 인증서는 이미 통하지 않으므로 모든 Worker가 다시 등록한다. 만료 7일 전부터 발급되는 인증서는 CA와 함께 끝난다.
- **등록 응답을 잃었다**(Worker가 201을 받지 못했다): code는 쓰였고 같은 key는 409다. 목록에 남은 그 Worker를 폐기하고 새 code와 새 key로 다시 등록한다.
- **구성원을 뺐다**: 그 사람의 Worker는 접속이 거부되지만 폐기된 것은 아니다. 다시 넣으면 같은 인증서가 통한다. 돌아오지 않을 사람이면 owner·admin이 그 Worker들을 폐기한다.
- **key 탈취가 의심된다**: 1번(동결)부터 한다. `ca rotate` 뒤 `trusted/`의 옛 인증서를 **기다리지 말고** 지우고 서버를 다시 띄운다. 모든 Worker가 다시 등록한다. 탈취된 key로 만든 인증서는 발급 기록에 없으면 접속이 거부되므로, DB에 모르는 `worker_certificates` 행이 있는지(`issuer_fingerprint`별 개수, `worker.enrolled` 감사 기록과의 대조)도 확인한다.
- **Worker 하나를 끊는다**: 그 Worker의 소유자나 tenant의 owner·admin이 `POST /v1/workers/{id}/revoke`. 되돌릴 수 없고, 같은 PC는 새 code와 새 key로 다시 등록한다.

## Worker gateway와 Worker (ADR-013)
gateway는 `serve --gateway-addr host:port`로 여는 TLS listener다. 서버 인증서는 운영자가 준 것(`--gateway-tls-cert`, `--gateway-tls-key`)이거나 CA directory의 `gateway.pem`이다.

- **처음 켠다**: `controlplane gateway init --ca-dir <dir>`(한 번) → `serve --ca-dir <dir> --gateway-addr host:port`. 명령이 출력한 fingerprint는 등록 code 발급 응답에도 나온다.
- **backup**: `gateway.pem`은 `ca.pem`과 함께, 같은 수준으로 보관한다. 복원 뒤 권한은 0600이어야 하고 아니면 서버가 시작하지 않는다.
- **`gateway.pem`을 잃었다 / 정기 교체 / 만료(10년)**: 서버를 멈추고 `controlplane gateway rotate --ca-dir <dir>`(파일이 없으면 `gateway init`), 다시 띄운다. `rotate`는 지금 파일을 먼저 읽으므로 파일이 깨졌거나 권한이 0600이 아니면 거부한다: 권한은 고치고, 깨진 파일은 다른 곳으로 옮긴 뒤 `gateway init`을 쓴다. **겹치는 기간이 없다**: fingerprint로 등록한 Worker는 전부 붙지 못하고 계속 다시 시도한다. PC마다 `aeos-worker trust-server --fingerprint <새 값>`을 실행하고 Worker를 다시 띄운다. 인증서와 key는 그대로이므로 다시 등록할 필요는 없다.
- **gateway key 탈취가 의심된다**: 위와 같이 교체한다. 옛 인증서를 믿는 Worker는 `trust-server`를 실행할 때까지 가짜 서버에 붙을 수 있으므로 그 Worker들을 먼저 멈춘다. Worker의 인증서 key는 서버로 가지 않으므로 폐기할 필요는 없다.
- **운영자 인증서로 바꾼다**: `serve --gateway-tls-cert <chain> --gateway-tls-key <key>`. key 파일은 0600인 일반 파일이어야 한다(symlink 거부). Worker마다 `aeos-worker trust-server --system-roots` 뒤 다시 띄운다. 운영자 인증서의 갱신은 Worker가 알 필요가 없다. 서버는 다시 띄워야 새 파일을 읽는다.
- **Worker가 붙지 않는다**: Worker의 log를 본다.
  - `refused by the Control Plane`으로 끝났다: 폐기되었거나, 인증서가 만료되었거나(7일), 소유자가 구성원이 아니다. 서버 log의 `certificate refused`에 이유가 있다. 새 code로 `aeos-worker enroll --replace`.
  - `incompatible with the Control Plane`으로 끝났다: protocol version이 다르다. Worker나 서버의 build를 맞춘다.
  - `fingerprint mismatch`로 계속 다시 시도한다: gateway 인증서가 바뀌었다. 위의 `trust-server`. 바꾼 적이 없으면 **가짜 서버일 수 있으니** 서버의 `gateway.pem` fingerprint와 대조하기 전에는 `trust-server`를 실행하지 않는다.
  - `another connection took this Worker's place`: 같은 state directory로 Worker가 둘 돌고 있거나 key가 복사되었다. 모르는 사본이면 그 Worker를 폐기하고 다시 등록한다.
- **Worker 인증서가 만료되었다**: 갱신은 없다(P1-001D). 새 code로 `aeos-worker enroll --replace`. 새 Worker가 되므로 목록의 옛 Worker는 폐기한다.
- **Worker PC를 잃었다 / key 복사가 의심된다**: Control Plane에서 그 Worker를 폐기한다. 연결되어 있으면 15초 안에(heartbeat를 멈춘 경우 60초 안에) 끊긴다.
- **서버가 죽었다**: Worker는 1초에서 60초까지 늘어나는 간격으로 다시 붙는다. 목록의 `connected`는 마지막 heartbeat에서 60초가 지나면 false다.
- **Worker의 state directory**(기본은 사용자 설정 directory의 `aeos-worker`): `worker.json`, `<key id>.crt`, 파일 보관이면 `<key id>.key`. 모두 0600. key 파일이나 keychain 항목을 잃으면 다시 등록한다. backup은 key의 사본이다.
