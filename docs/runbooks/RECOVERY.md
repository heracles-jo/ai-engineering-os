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

## 설정 저장소 (ADR-014)
설정 저장소는 Control Plane host의 directory 하나다(`--config-dir` 또는 `AEOS_CONFIG_DIR`). `repos/<tenant>/<scope>.git`이 scope마다의 bare Git 저장소, `keys/signing.pem`이 revision에 서명하는 private key, `keys/<id>.pub`이 지금과 예전 key의 public key다. `staging/`(게시를 기다리는 commit, 1시간)과 `scanner/`는 잃어도 된다. host에 `git`과 `gitleaks`(8.30.1)가 있어야 한다.

- **처음 켠다**: `controlplane config init --config-dir <dir>`(한 번) → `serve --config-dir <dir>`. 명령이 출력한 public key를 revision을 검증할 쪽에 전한다(`config show-key`로 다시 본다).
- **backup**: `repos/`와 `keys/`를 **DB backup과 함께** 보관한다. `signing.pem`은 key의 사본이므로 `ca.pem`과 같은 수준으로 다룬다. 복원 뒤 권한: directory 0700, `signing.pem` 0600. 아니면 서버가 시작하지 않는다.
- **source of truth는 DB다.** revision의 순서와 head는 `config_revisions`에 있고 저장소는 내용(commit)만 갖는다. 복원한 뒤 맞는지 보는 법: scope마다 `git -C repos/<tenant>/<scope>.git cat-file -e <git_commit>`이 DB의 모든 revision에 대해 성공해야 하고, `git fsck --strict`에 문제가 없어야 한다. 저장소의 `refs/heads/main`이 DB의 head와 다른 것은 문제가 아니다: 서버는 ref를 읽지 않고, 다음 게시가 ref를 옮긴다.
- **DB는 복원했는데 저장소가 더 옛것이다**: DB에 있는 revision의 commit이 저장소에 없다. 그 scope는 목록은 나오지만 내용을 줄 수 없고(P1-003), 다음 올리기가 "부모를 모른다"로 거부된다. 그 commit을 가진 PC가 있으면 거기서 저장소로 객체를 넣는다(`git -C <PC의 저장소> bundle create x.bundle <commit>` → host에서 `git -C repos/<tenant>/<scope>.git bundle unbundle x.bundle`). 없으면 그 scope의 내용은 잃은 것이다. revision 행은 지울 수 없으므로(권한이 없다) 소유자 role로 처리해야 하고, 그 절차는 아직 없다.
- **한 scope의 올리기가 계속 503이고 log에 `the head … is not in the repository`가 있다**: DB의 head revision이 가리키는 commit이 저장소에 없다. 저장소가 DB보다 옛것이거나(위), 누군가 서버를 거치지 않고 `config_revisions`에 행을 넣었다(애플리케이션 DB role의 SQL: threat model 열린 위험 27번). 뒤의 경우 그 행은 서명이 맞지 않는다: `listRevisions`의 `signature`를 `keys/`의 public key로 검증해 보고, `config.published` 감사 기록에 그 revision이 없는지 본다. 1번(동결)부터 하고, DB 접근 경로를 조사한다. 행을 지우는 절차는 아직 없다.
- **저장소는 복원했는데 DB가 더 옛것이다**: 저장소에 DB가 모르는 commit이 남는다. 해가 없다(어디서도 가리키지 않는다). client가 그 commit들을 다시 게시하면 새 revision id와 새 서명이 붙는다. 옛 서명을 들고 있는 쪽은 DB에 없는 revision을 믿고 있는 것이므로 P1-003의 Worker는 서버의 목록과 대조해야 한다.
- **`signing.pem`을 잃었다**: 데이터 손실은 없다. `keys/`에 `.pub`이 남아 있으면 옛 revision은 계속 검증된다. `controlplane config init`으로 새 key를 만든다(`signing.pem`이 있을 때만 거부하고, 남아 있는 `.pub`은 건드리지 않는다). 새 public key를 검증하는 쪽에 전한다.
- **정기 교체**: 서버를 멈추고 `controlplane config rotate-key --config-dir <dir>`, 다시 띄운다. 겹치는 기간이 필요 없다: 옛 revision은 옛 public key로, 새 revision은 새 key로 검증한다. revision의 `keyId`가 어느 key인지 말해 준다.
- **서명 key 탈취가 의심된다**: 1번(동결)부터 한다. `rotate-key` 뒤 **옛 public key를 검증하는 쪽에서 빼야 한다.** 그러면 옛 revision의 서명은 더 검증되지 않는다: 그 revision들이 진짜인지는 DB의 `config_revisions`와 `config.published` 감사 기록으로 대조한다. 옛 revision을 새 key로 다시 서명하는 명령은 없다. 탈취된 key만으로는 revision을 DB에 넣지 못하지만, 서명을 믿고 서버에 묻지 않는 client는 속는다.
- **비밀이 저장소에 들어갔다**(검사가 놓쳤다): 1번부터 한다. 그 비밀을 **발급한 곳에서 폐기**하는 것이 먼저다. revision은 지울 수 없고 Git history에도 남는다. 내용을 없애려면 서버를 멈추고 소유자 role과 host에서 그 scope의 revision 행과 저장소를 손으로 지워야 하고(그 scope의 history 전체를 잃는다), 그 절차와 그것을 받은 PC의 정리는 P1-003에서 정한다. 어떤 규칙이 놓쳤는지 기록하고 규칙을 고친 뒤 `policyVersion`을 올린다.
- **서버가 `gitleaks is not installed or not in PATH`나 `scanner self-test: …`로 시작하지 않는다**: `gitleaks`가 PATH에 없거나, 시험용 token을 잡지 못하거나(`did not find the test secret`), 깨끗한 directory에서 무엇을 잡았다(`reported a secret where there is none`). `gitleaks version`이 8.30.1인지 본다(`mise install`). 검사 없이 띄우는 option은 없다. 설정 API 없이 띄우려면 `--config-dir`를 빼면 된다(네 operation이 404가 된다).
- **올리기가 503이다**: 검사가 60초 안에 끝나지 않았거나 gitleaks가 실패했다. 서버 log에서 응답의 `traceId`를 가진 `request failed` 줄을 본다(`the secret scan could not be completed: …`). 받아들여진 것은 없다. 다시 올리면 된다.
- **disk가 찬다**: 서버는 `git gc`를 돌리지 않는다. 게시마다 pack이 하나씩 생긴다. 서버를 멈추고 scope마다 `git -C repos/<tenant>/<scope>.git gc`를 돌릴 수 있다(게시된 commit은 `refs/heads/main`에서 닿으므로 지워지지 않는다. ref가 뒤처진 scope가 있으면 먼저 ref를 DB의 head로 옮긴다: `git update-ref refs/heads/main <git_commit>`). `staging/`은 서버가 치운다: 1시간이 지난 것을 다음 올리기 때(모든 scope는 10분에 한 번)와 시작할 때. 서버가 멈춰 있으면 `staging/` 전체를 지워도 된다(기다리던 commit은 다시 올리면 된다).
