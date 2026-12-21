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
  - `refused by the Control Plane`으로 끝났다: 폐기되었거나, 인증서가 만료되었거나(7일), 소유자가 구성원이 아니다. 서버 log의 `certificate refused` 줄의 `reason`에 이유가 있다. 이 줄은 두 곳에서 남고 갖는 것이 다르다. 인증서를 등록 기록과 맞춰 보는 단계의 거절(대부분이다)에는 `fingerprint`에 거절된 인증서의 pin이 있고 `workerId`·`tenantId`·`traceId`가 없다(누구인지 정해지기 전이다. pin은 `sha256:` 뒤에 `worker_certificates.fingerprint`를 hex로 적은 것이다). 그 확인을 지난 뒤 session을 여는 사이에 폐기된 경우(`reason`이 `revoked while the session was being opened`)에는 `workerId`·`tenantId`·`traceId`가 있고 `fingerprint`가 없다: 그 Worker의 인증서는 `worker_certificates`에서 `worker_id`로 찾는다. Worker의 log에는 이유가 없고 gRPC code(`code`)만 있다. 새 code로 `aeos-worker enroll --replace`.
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
- **DB는 복원했는데 저장소가 더 옛것이다**: DB에 있는 revision의 commit이 저장소에 없다. 그 scope는 목록은 나오지만 내용을 줄 수 없고(Worker의 받기가 `NotFound`로 실패하고 Worker는 `apply.failed`를 보고하며 주기마다 다시 시도한다. Worker log의 `a revision was not applied` 줄은 `errorClass`가 `rpc.NotFound`다), 다음 올리기가 503이다(서버 log의 `errorClass`가 `store.head_missing`: 아래 항목). 그 revision을 적용한 Worker의 PC에 그 commit이 남아 있으면 거기서 꺼내 저장소에 넣는다. PC의 저장소는 `<state-dir>/config/<scope id>/repo.git`이고(아래에서 `<repo.git>`), 받은 revision의 commit과 그 내용만 갖는다: 부모 commit도 branch도 없어서 `git bundle create`로는 꺼낼 수 없다(commit id만으로는 거부하고, 이름을 붙여도 부모를 따라가다 실패한다). 부모를 따라가지 않는 아래 명령을 쓴다. `<git_commit>`은 DB의 `config_revisions.git_commit`이다.
  1. PC에서: `git -C <repo.git> rev-list --objects --no-walk <git_commit> | git -C <repo.git> pack-objects --stdout > revision.pack`
  2. `revision.pack`을 host로 옮기고, **서버를 띄우는 OS 사용자로**: `git -C repos/<tenant>/<scope>.git index-pack --stdin --fsck-objects < revision.pack`. 다른 사용자로 넣어 서버가 읽지 못하는 파일이 생기면 그 scope의 요청이 `store.unreadable`로 실패한다(아래 항목).
  3. 확인: `git -C repos/<tenant>/<scope>.git cat-file -t <git_commit>`이 `commit`을 출력하고, `git -C repos/<tenant>/<scope>.git rev-list --objects --no-walk <git_commit>`이 오류 없이 끝나야 한다(그 commit과 그것이 담은 tree·파일이 다 있다는 뜻이다). commit id는 내용의 hash이므로 id가 맞으면 내용도 맞다.

  head revision부터 넣는다. head가 들어가면 서버를 다시 띄우지 않아도 그 scope의 받기와 올리기가 다시 된다. 잃은 revision이 여럿이면 revision마다 되풀이한다. 넣지 않은 revision은 잃은 채로 남는다: 그 revision으로의 rollback은 503이고 `errorClass`가 `store.commit_missing`이다. 이 절차는 test가 그대로 실행한다(Worker의 `repo.git`에서 꺼내는 것은 `TestARevisionCanBeTakenOutOfAWorkersRepositoryAsTheRunbookSays`, 저장소에 넣은 뒤의 서버는 `TestAStoreOlderThanTheDatabaseIsMendedAsTheRunbookSays`. 두 test는 이 문서에 위 명령이 그대로 있는지도 본다). 이렇게 고친 저장소에는 넣지 않은 조상 commit이 빠져 있다. 서버는 조상을 따라가지 않으므로 지장이 없지만, `refs/heads/main`이 그 commit을 가리키게 된 뒤(다음 게시가 옮긴다)에는 `git fsck --strict`가 `broken link`와 `missing commit`을 내고(종료 상태 2) `git gc`가 `Failed to traverse parents`로 실패한다(git 2.56.1에서 실행해 본 것: `context/evidence/P1-004B/recovery-git-run.txt`). 빠진 revision을 모두 넣기 전에는 그 scope에서 `git gc`를 돌릴 수 없고, 위 "복원한 뒤 맞는지 보는 법"의 `git fsck`는 그 scope에서 그 두 줄을 낸다. 그 commit을 가진 PC가 없으면 그 scope의 내용은 잃은 것이다. revision 행은 지울 수 없으므로(권한이 없다) 소유자 role로 처리해야 하고, 그 절차는 아직 없다.
- **한 scope의 올리기가 계속 503이고 서버 log의 `errorClass`가 `store.head_missing`이다**(로그인해서 올렸으면 응답의 `traceId`를 가진 `request failed` 줄, Worker가 올렸으면 그 `workerId`의 `publish a worker's configuration` 줄. 오류의 원문 `the head … is not in the repository`는 log에 쓰지 않는다: 아래 "log의 오류 분류"): DB의 head revision이 가리키는 commit이 저장소에 없다. rollback이 503이고 `errorClass`가 `store.commit_missing`이면 head나 되돌릴 대상 revision의 commit이 저장소에 없는 것이고, 원인과 할 일은 같다. **어느 scope인가**: Worker의 요청이면 gateway의 그 줄에 `scopeId`가 있다. 로그인한 요청의 `request failed` 줄에는 scope가 없다(같은 `traceId`의 `request` 줄은 경로의 꼴만 남긴다): 503을 받은 사람이 부른 URL의 scope id다. 어느 commit인지는 log에 없다: `config_revisions`에서 그 scope의 head(`seq`가 가장 큰 행)의 `git_commit`을 보고 `git -C repos/<tenant>/<scope>.git cat-file -t <git_commit>`으로 확인한다. **이 두 분류는 "없다"가 확인된 경우에만 남는다**: git이 정상으로 끝나 그 객체가 없다고 답했고, 아무 이상도 알리지 않았고, 서버가 그 저장소의 pack과 index를 모두 열 수 있었다. 읽을 수 없어서 알 수 없었던 경우는 `store.unreadable`이다(다음 항목). 그 scope의 저장소 directory(`repos/<tenant>/<scope>.git`)가 통째로 없는 것은 "없다"로 본다: volume이 mount되지 않아 `repos/`가 비어 보일 때도 이 분류가 남으므로, 먼저 host에서 그 directory가 있는지 본다. 저장소가 DB보다 옛것이거나(위), 누군가 서버를 거치지 않고 `config_revisions`에 행을 넣었다(애플리케이션 DB role의 SQL: threat model 열린 위험 27번). 뒤의 경우 그 행은 서명이 맞지 않는다: `listRevisions`의 `signature`를 `keys/`의 public key로 검증해 보고, `config.published` 감사 기록에 그 revision이 없는지 본다. 1번(동결)부터 하고, DB 접근 경로를 조사한다. 행을 지우는 절차는 아직 없다.
- **올리기·rollback·Worker의 받기가 503(Worker에게는 `Unavailable`)이고 `errorClass`가 `store.unreadable`이다**: 서버가 그 scope의 저장소를 읽지 못해서 commit이 있는지 없는지 알 수 없었다. commit을 잃었다는 뜻이 **아니다**: 사고 대응(동결)이나 위의 복구 절차로 가기 전에 이것부터 본다. git이 그 저장소에서 실패했거나(저장소 directory에 들어갈 수 없다, `HEAD`나 `objects/`가 없다, 깨졌다), git은 "없다"고 답했는데 서버가 `objects/pack/`의 `.pack`이나 `.idx`를 열 수 없었거나(git은 열 수 없는 pack을 없는 것처럼 다루고 아무 말도 하지 않는다), git이 "없다"고 답하면서 저장소에 이상이 있다고 알렸다(깨진 pack이나 그 index, 열 수 없는 객체 파일이나 directory: git은 이때도 정상으로 끝나고 표준 오류에만 적는다. 그 글은 log에 남기지 않는다). host에서 서버의 OS 사용자로 볼 것: `repos/<tenant>/<scope>.git` 아래 파일의 소유자와 mode(다른 사용자로 `git`을 돌렸거나 backup을 다른 소유자로 푼 뒤에 생긴다), volume이 mount되어 있는지, disk 오류(OS log), `git -C repos/<tenant>/<scope>.git fsck --strict`. 고치면 서버를 다시 띄우지 않아도 다음 요청부터 된다. 받아들여진 것도 잃은 것도 없다.
- **저장소는 복원했는데 DB가 더 옛것이다**: 저장소에 DB가 모르는 commit이 남는다. 해가 없다(어디서도 가리키지 않는다). client가 그 commit들을 다시 게시하면 새 revision id와 새 서명이 붙는다. 이미 그 revision들을 적용한 Worker는 더 옛 head를 보게 되고, 뒤로 가지 않는다: `revision.older_than_applied`(또는 같은 순번에 다른 revision이면 `revision.replaced`)를 보고하고 PC의 파일은 그대로 둔다. 순번이 Worker가 적용한 것을 넘어서면 다시 따른다. 그 전에 맞추려면 그 PC에서 Worker를 멈추고 `<state-dir>/config/<scope id>/`를 지운 뒤 다시 띄운다(아래 "Worker의 장부를 버린다").
- **`signing.pem`을 잃었다**: 데이터 손실은 없다. `keys/`에 `.pub`이 남아 있으면 옛 revision은 계속 검증된다. `controlplane config init`으로 새 key를 만든다(`signing.pem`이 있을 때만 거부하고, 남아 있는 `.pub`은 건드리지 않는다). 새 public key를 검증하는 쪽에 전한다.
- **정기 교체**: 서버를 멈추고 `controlplane config rotate-key --config-dir <dir>`, 다시 띄운다. 겹치는 기간이 필요 없다: 옛 revision은 옛 public key로, 새 revision은 새 key로 검증한다. revision의 `keyId`가 어느 key인지 말해 준다.
- **서명 key 탈취가 의심된다**: 1번(동결)부터 한다. `rotate-key` 뒤 **옛 public key를 검증하는 쪽에서 빼야 한다.** 그러면 옛 revision의 서명은 더 검증되지 않는다: 그 revision들이 진짜인지는 DB의 `config_revisions`와 `config.published` 감사 기록으로 대조한다. 옛 revision을 새 key로 다시 서명하는 명령은 없다. 탈취된 key만으로는 revision을 DB에 넣지 못하지만, 서명을 믿고 서버에 묻지 않는 client는 속는다.
- **비밀이 저장소에 들어갔다**(검사가 놓쳤다): 1번부터 한다. 그 비밀을 **발급한 곳에서 폐기**하는 것이 먼저다. revision은 지울 수 없고 Git history에도 남는다. 내용을 없애려면 서버를 멈추고 소유자 role과 host에서 그 scope의 revision 행과 저장소를 손으로 지워야 하고(그 scope의 history 전체를 잃는다), 그것을 받은 PC에서는 Worker를 멈추고 sync directory의 그 파일과 `<state-dir>/config/<scope id>/`(받은 Git 객체가 있다)를 지운다. 지우는 것을 PC에 전하는 길(tombstone)은 P1-003B에서 정한다. 어떤 규칙이 놓쳤는지 기록하고 규칙을 고친 뒤 `policyVersion`을 올린다.
- **서버가 `gitleaks is not installed or not in PATH`나 `scanner self-test: …`로 시작하지 않는다**: `gitleaks`가 PATH에 없거나, 시험용 token을 잡지 못하거나(`did not find the test secret`), 깨끗한 directory에서 무엇을 잡았다(`reported a secret where there is none`). `gitleaks version`이 8.30.1인지 본다(`mise install`). 검사 없이 띄우는 option은 없다. 설정 API 없이 띄우려면 `--config-dir`를 빼면 된다(네 operation이 404가 된다).
- **올리기가 503이다**: 먼저 응답의 `message`를 본다. `The server is busy. Try again.`이면 실패가 아니라 차례를 기다리다 돌아온 것이다(동시에 검사하는 올리기의 수, 로그인의 passphrase 계산 수에 한도가 있다): 서버 log에 `request failed` 줄이 **없다**. 다시 하면 된다. Worker에게는 같은 경우가 `Unavailable`이 아니라 `ResourceExhausted`이고 gateway log에 줄이 없다. 그 밖의 503(`The request could not be completed. Try again.`)은 서버 log에서 응답의 `traceId`를 가진 `request failed` 줄의 `errorClass`를 본다(Worker가 올렸으면 gateway의 `publish a worker's configuration` 줄). `scan.timeout`은 비밀 검사가 제한 시간(60초) 안에 끝나지 않은 것이고, `scan.failed`는 gitleaks가 시작하지 못했거나, 실패로 끝났거나, 읽을 수 없는 보고를 낸 것이다. gitleaks가 쓴 말은 찾은 비밀을 되풀이할 수 있어서 log에 쓰지 않는다. 받아들여진 것은 없다. 다시 올리면 된다. `scan.failed`가 계속되면 host에서 `gitleaks version`(8.30.1)과 `scanner/` directory의 권한·disk를 본다. `store.head_missing`과 `store.unreadable`은 위 항목이고, 그 밖의 분류는 아래 "log의 오류 분류"에 있다.
- **disk가 찬다**: 서버는 `git gc`를 돌리지 않는다. 게시마다 pack이 하나씩 생긴다. 서버를 멈추고 scope마다 `git -C repos/<tenant>/<scope>.git gc`를 돌릴 수 있다(게시된 commit은 `refs/heads/main`에서 닿으므로 지워지지 않는다. ref가 뒤처진 scope가 있으면 먼저 ref를 DB의 head로 옮긴다: `git update-ref refs/heads/main <git_commit>`). `staging/`은 서버가 치운다: 1시간이 지난 것을 다음 올리기 때(모든 scope는 10분에 한 번)와 시작할 때. 서버가 멈춰 있으면 `staging/` 전체를 지워도 된다(기다리던 commit은 다시 올리면 된다).

## 설정 rollback (ADR-017)
rollback은 scope **전체**를 옛 revision의 내용으로 되돌리는 **새 revision**이다. 이력은 지워지지 않는다: 되돌린 것도 다시 되돌릴 수 있다. 파일 하나만 되돌리는 명령과 이력에서 내용을 지우는 명령은 없다.

- **개인 설정을 되돌린다 (PC에서)**: `aeos-worker config history`로 순번을 보고 `aeos-worker config rollback --to <순번>`. 명령은 Control Plane에 요청만 한다: 이 PC의 파일은 실행 중인 Worker가 다음 look(15~35초)에 바꾼다. Worker가 돌고 있지 않아도 요청은 되고, 파일은 Worker를 띄울 때 바뀐다. `history`는 20개까지 보여 준다(`--limit`로 100개까지. 그보다 옛것은 REST `listRevisions`로 본다).
- **공용 설정을 되돌린다**: PC의 명령으로는 안 된다(`history --shared`로 보기만 한다). owner·admin이 로그인해서 `GET /v1/config/scopes/{id}/revisions`로 대상 revision의 id를 찾고 `POST /v1/config/scopes/{id}/rollback`에 `{"expectedParent": "<지금 head의 id>", "targetRevisionId": "<대상의 id>"}`와 `Idempotency-Key`를 보낸다. 개인 scope도 같은 요청으로 된다(주인만).
- **`nothing_to_restore`(명령은 `Nothing to do`)**: 그 revision의 파일들이 지금 head와 같다. head 자신이거나, 이미 그 내용으로 되돌린 뒤다. 할 일이 없다.
- **`parent_mismatch`(명령은 `the configuration got a new revision just now`)**: 요청하는 사이 다른 revision이 게시되었다. 만들어진 것은 없다. `history`를 다시 보고 다시 한다.
- **`config_rejected`(명령은 `revision <n> cannot be restored`와 걸린 경로·규칙을 보여 준다)**: 그 옛 revision의 내용이 **지금의 검사**를 통과하지 못한다(그 뒤에 규칙이 엄격해졌거나 gitleaks가 그 비밀을 알게 되었다). 그 revision으로는 되돌릴 수 없고, 우회하는 option은 없다. 통과하는 다른 revision으로 되돌린 뒤 필요한 파일을 고쳐서 올린다. 감사 기록에 `config.rejected`가 남는다.
- **`unknown_revision`(명령은 `no revision with that number`)**: 그 scope에 그 revision이 없다. 다른 scope의 revision id를 보냈을 때도 같다.
- **파일 하나만 옛 내용으로 되돌린다**: 그 파일이 맞던 revision으로 rollback → PC에 놓인 그 파일을 sync directory 밖에 복사 → 방금 전의 head였던 revision으로 다시 rollback → 복사해 둔 파일을 `personal/`에 넣는다(Worker가 올린다). revision이 셋 생긴다. 공용 scope는 같은 순서를 로그인한 owner·admin이 한다(마지막은 고친 내용을 올려 게시).
- **줄 단위 병합이 파일을 깨뜨렸다**(ADR-016 한계 2번): 병합으로 생긴 revision의 바로 앞 순번은 한쪽 PC의 변경만 있는 내용이다. 거기로 되돌리면 다른 쪽 PC의 변경은 없어진다: 그 PC에서 다시 고친다.
- **올리지 않은 변경이 있는 PC에서는 rollback이 그 변경을 지우지 않는다**(ADR-017 결정 7): rollback이 건드리지 않는 파일의 변경은 그대로 다음 revision으로 올라가고, 같은 파일이면 합쳐지거나 충돌이다. `rollback` 명령이 "이 PC에 기다리는 변경·충돌이 있다"고 말해 준다. 정확히 그 revision의 내용만 원하면 먼저 그 PC의 변경을 정리한다(`config status`, `config resolve --theirs <path>`).
- **rollback이 한 PC에서 충돌로 보인다**: 그 PC가 offline인 동안 고친 파일을 rollback이 바꿨다. 여느 충돌과 같다: `config diff <path>`, `config resolve --mine|--theirs <path>`.
- **누가 무엇을 되돌렸는지 찾는다**: 감사 기록 `config.rolled_back`(target에 `seq:<새 순번>`, `restores_seq:<대상>`, Worker가 요청했으면 `worker:<id>`), DB의 `config_revisions.restores_seq`·`published_by`·`published_by_worker`, REST `listRevisions`의 `restoresSeq`. rollback으로 만든 revision에는 `config.published` 기록이 따로 없다. 저장소에서 그 commit의 author는 `aeos-control-plane`이다.
- **잘못 올린 비밀은 rollback으로 없어지지 않는다**: rollback은 그 파일을 모든 PC의 directory에서 치울 뿐이고, 내용은 이력과 그 revision을 받았던 PC의 `repo.git`에 남는다. 위 "비밀이 저장소에 들어갔다"를 따른다(발급한 곳에서 폐기가 먼저).
- **도둑맞은 Worker가 옛 revision으로 되돌려 놓았다**: Worker를 폐기하고(`revokeWorker`), `config.rolled_back`의 `worker:<id>`로 그 revision을 찾아, 그 앞 순번으로 되돌린다.

## Worker의 설정 동기화 (ADR-015, ADR-016)
Worker는 `aeos-worker run --sync-dir <dir>`로 띄웠을 때만 설정을 따른다. `<dir>/personal`과 `<dir>/shared`에 파일을 쓰고, 장부는 `<state-dir>/config/<scope id>/`에 둔다: `state.json`(적용한 revision과 파일별 SHA-256, 보류·충돌·거부된 것), `journal.json`(적용하다 만 일이 있을 때만), `repo.git`(적용한 revision의 Git 객체), `kept/`(병합하기 전의 내 파일, 적용하는 동안만), `outgoing/`(올리는 commit을 만드는 동안만). `<state-dir>/config/where.json`은 sync directory의 위치다. `<dir>/personal/.aeos-dir`는 Worker의 표식이다(장부가 이 directory의 것임을 확인한다. 지우지 않는다. 지워도 파일을 잃지는 않는다: 아래). PC에 `git`이 있어야 한다. 지금 상태는 그 PC에서 `aeos-worker status`와 `aeos-worker config status`로, 전체는 `listWorkers`의 `config`로 본다.

**`personal/`은 양방향이다**(ADR-016): 거기서 고치고, 만들고, 지운 것은 15~35초 뒤에 주인의 개인 scope의 다음 revision이 되어 주인의 다른 PC에도 적용된다. **파일을 지우면 모든 PC에서 지워진다**(이력에는 남는다). `shared/`는 받기만 한다: 거기서 고친 것은 "다름"으로 남고, 지운 것은 다시 써진다.

- **두 PC가 같은 revision인지 본다**: `listWorkers`에서 두 Worker의 `config[].appliedSeq`가 scope마다 같고 `status`가 `applied`이며 `driftCount`가 0이면 같다. `driftCount`가 0이 아니면 그 PC에서 고친 파일이 그만큼 있다(그 파일은 플랫폼이 건드리지 않는다).
- **`status`가 `failed`다**: `reasonCode`를 본다.
  - `signature.*`, `revision.replaced`, `revision.older_than_applied`, `revision.malformed`: Control Plane이 말하는 head가 Worker가 검증할 수 없는 것이다. 누군가 서버를 거치지 않고 `config_revisions`를 고쳤거나(위 "한 scope의 올리기가 계속 503"), DB를 옛것으로 복원했거나, 서명 key를 바꾸면서 옛 public key를 뺐다. PC의 설정은 마지막으로 검증된 revision에 머문다. 원인을 없애거나 그 scope에 새 revision을 게시하면 Worker가 다시 따른다.
  - `pack.*`, `revision.missing`, `tree.*`, `path.*`, `manifest.*`, `file.too_large`, `policy.unknown_version`: 받은 내용이 규칙에 맞지 않는다. 서버의 저장소가 상했거나(`git fsck --strict`), Worker build가 서버보다 옛것이다(`policy.unknown_version`). Worker는 같은 head를 1시간마다 다시 받아 본다. 바로 다시 보게 하려면 Worker를 멈추고 `state.json`의 `refused` 항목을 지우는 대신 **새 revision을 게시한다**(장부를 손으로 고치지 않는다).
  - `apply.failed`: revision의 잘못이 아니다. PC의 disk·권한·git, 또는 받는 도중의 끊김이다. Worker log의 `a revision was not applied` 줄의 `errorClass`가 원인의 종류다: `fs.permission`·`fs.no_space`·`fs.read_only`·`fs.not_found`·`fs.other`는 그 PC의 sync directory나 state directory, `git.failed`는 그 PC의 git이나 `<state-dir>/config/<scope id>/repo.git`, `rpc.<code>`는 Control Plane에서 받는 도중의 실패다(`rpc.NotFound`는 서버의 저장소에 그 commit이 없다: 위 "DB는 복원했는데 저장소가 더 옛것이다". `rpc.Unavailable`·`rpc.DeadlineExceeded`는 서버나 network다). `internal`이면 log만으로는 더 가를 수 없다. 오류의 원문은 log에 없다(아래 "log의 오류 분류"). 다음 주기(15초)에 저절로 다시 시도한다.
  - `apply.changed_meanwhile`: 적용하는 순간에 그 파일이 바뀌었다. 다음 주기에 다시 시도한다.
  - `apply.not_undone`: 실패한 적용을 되돌리지 못했다. sync directory가 두 revision 사이에 있다. Worker log의 `an application could not be undone` 줄의 `errorClass`를 본다(대개 PC의 권한이나 disk다: `fs.permission`, `fs.no_space`, `fs.read_only`. `internal`은 장부가 말하는 옛 내용이 그 PC의 `repo.git`에도 없는 경우 등이다). 원인을 없애면 다음 주기에 Worker가 journal로 되돌린 뒤 다시 적용한다.
- **`shared/`에서 "다름"을 없앤다**: 그 파일을 지운다. 다음 주기에 Worker가 revision의 내용으로 다시 쓴다. 고친 내용을 살리려면 다른 곳에 옮겨 두고 로그인해서 게시한다(공용 scope는 Worker가 올리지 않는다). **`personal/`에서는 이렇게 하지 않는다**: 지우면 삭제가 게시된다. 고친 것을 버리려면 `aeos-worker config resolve --theirs <path>`.
- **`personal/`에서 지운 파일을 되살린다**: 삭제가 이미 게시되었으면 그 파일을 다시 만들어 넣는다(새 파일로 올라간다). 내용은 서버의 저장소 이력에 있다. 파일 하나만 되돌리는 명령은 없다: scope 전체를 되돌리는 법은 아래 "설정 rollback"에 있다.
- **`pendingCount`가 0이 되지 않는다**: 그 PC에서 `aeos-worker config status`. 파일이 계속 바뀌고 있거나(15초 넘게 그대로여야 올린다), Control Plane에 닿지 않거나, 제안 전체가 거부된 것이다(`aeos-worker status`에 `the changes were refused (<규칙>)`이 나온다. Worker는 변경이 달라지거나 1시간이 지나면 다시 올린다).
- **`unsyncedCount`가 0이 아니다**: `config status`가 파일마다 이유를 말한다.
  - `held`: Worker가 그 directory를 처음 볼 때 이미 있던 파일이다. 올리려면 `aeos-worker config add <path>` 또는 `--all`. 올리지 않을 것이면 sync directory 밖으로 옮긴다.
  - `path.hidden`, `path.charset`, `path.secret_name`, `path.session` 등: 그 이름은 revision에 들어갈 수 없다(`.`으로 시작하는 이름, `.env`, 세션 파일 등). 이름을 바꾸거나 밖으로 옮긴다.
  - `content.not_text`, `content.device_path`, `file.unsafe`(link, 1 MiB 초과, 읽을 수 없음), `path.case_conflict`, `tree.too_many_files`: 그 파일을 고치거나 뺀다.
  - `secret.<규칙>`: 서버의 비밀 검사에 걸렸다. **그 내용은 게시되지 않았다.** 비밀을 지우고 저장하면 다시 올라간다. 그 비밀이 진짜면 다른 곳(shell history, backup)에도 있는지 보고 교체한다.
- **`conflictCount`가 0이 아니다**: 그 PC의 파일과 scope가 같은 파일을 서로 다르게 고쳤다. 파일은 그대로 있고 올라가지 않는다. 그 PC에서:
  1. `aeos-worker config status`로 경로를 본다. `aeos-worker config diff <path>`로 scope의 것과 이 PC의 것의 차이를 본다.
  2. 내 것을 남긴다: `aeos-worker config resolve --mine <path>`(다음 revision으로 올라가 scope의 변경을 덮는다). 손으로 합친 뒤 `--mine`을 해도 된다.
  3. scope의 것을 받는다: `aeos-worker config resolve --theirs <path>`. **내 것은 보관하지 않고 버린다.** 남기려면 먼저 다른 곳에 복사한다.
  4. 파일을 scope의 내용과 같게 고치면 충돌은 저절로 없어진다.
  명령은 Worker가 돌고 있어도 된다(state directory의 lock을 20초까지 기다린다). `an application did not end`로 거절되면 중단된 적용이 남아 있다: Worker를 띄워 되돌리게 한 뒤 다시 한다. `the applied revision is not on this PC whole`이면 Worker가 접속해 있을 때 다시 한다.
- **두 PC의 JSON·TOML이 깨졌다**: 두 PC가 같은 파일의 다른 줄을 고쳐 자동으로 합쳐진 결과일 수 있다(줄 단위 병합은 문법을 모른다). 한 PC에서 파일을 고쳐 저장하면 그것이 다음 revision이다.
- **Worker의 장부를 버린다**(장부가 상했다, DB를 옛것으로 복원했다): Worker를 멈추고 `<state-dir>/config/<scope id>/`를 지운 뒤 다시 띄운다. Worker는 head를 처음부터 받아 적용한다. 이때 sync directory에 남아 있는 파일은 head와 내용이 같으면 그대로 플랫폼의 파일이 되고, 다르면 `shared/`에서는 "다름"으로, `personal/`에서는 충돌로 남는다(덮어쓰지 않는다). `personal/`에 있고 head에 없는 파일은 **보류**된다: 다른 PC에서 지운 파일일 수 있어서 올리지 않는다. 지운 것이면 그 PC에서도 지우고, 올릴 것이면 `config add`. 깨끗이 맞추려면 sync directory의 그 scope directory도 같이 비운다(장부가 없으므로 삭제로 올라가지 않는다).
- **sync directory를 옮긴다, `--sync-dir`를 바꾼다, volume이 mount되지 않은 채 Worker가 떴다, `personal/`을 지우고 새로 만들었다**: Worker는 `.aeos-dir` 표식이 장부와 다른(또는 없는) directory를 **새 directory**로 본다(`the directory is not the one the record of the scope is of` 경고, ADR-016 결정 11). 거기에 없는 파일을 지운 것으로 게시하지 않는다: revision의 파일을 써 넣고, 다른 내용으로 있는 파일은 충돌로, revision에 없는 파일은 보류로 둔다. 옮길 때는 `personal/`을 표식까지 통째로 옮기면 아무 일도 없다. 표식 없이 파일만 옮겼으면 `config status`에서 충돌과 보류를 보고 `resolve`·`config add`로 정리한다. 명령이 `the personal directory is not the one the Worker last looked at`으로 거절되면 Worker를 한 번 돌린 뒤 다시 한다.
- **`config status`에 `file.unsafe`인 파일이 있는데 그 자리에 directory나 대소문자만 다른 이름의 파일이 있다**: revision이 그 자리에 둘 파일을 놓지 못한 것이다(ADR-016 결정 6). 그 directory나 파일을 옮기면 다음 look에 Worker가 revision의 파일을 써 넣는다(지운 것으로 올라가지 않는다). **윗 directory의 철자가 다를 때도 같다**(revision은 `claude/…`인데 PC에는 `Claude/`가 있다: macOS는 둘을 한 이름으로 본다): directory 이름을 revision과 맞춘다(`mv Claude tmp && mv tmp claude`). 그 안에 있던 보류 파일은 그대로 보류다. `path.case_conflict`는 이 PC에서 새로 만든 파일이 revision의 다른 파일과 한 revision에 들어갈 수 없다는 뜻이다(대소문자만 다른 이름, 파일과 같은 이름의 directory): 이름을 바꾼다. 파일을 같은 이름의 directory로 바꾸려면 먼저 파일을 지우고, 삭제가 게시된 뒤에 directory를 만든다.
- **`config status`에 `tree.too_large`인 파일이나 `the changes were refused (publish.too_large | publish.forbidden | tree.too_large)`가 있다**: revision 하나는 전체 16 MiB까지다. 큰 파일을 줄이거나 지운다. `publish.forbidden`은 주인이 그 scope에 게시할 권한이 없다는 답이다(역할·정책을 본다). 변경이 달라지거나 1시간이 지나면 다시 시도한다.
- **`signature.invalid`가 P1-003B로 올린 뒤부터 난다**: 서명 text가 v2로 바뀌었다(ADR-016 결정 10). 그 전에 게시된 revision은 검증되지 않는다. scope마다 새 revision을 하나 게시한다(로그인해서, 또는 개인 scope는 올린 Worker가 변경을 올리면 된다. 단 Worker는 head를 적용하지 못한 scope에는 올리지 않으므로 처음 한 번은 로그인해서 게시한다).
- **Worker가 올린 revision을 찾는다**: 감사 기록 `config.published`의 `worker:<id>`, 또는 DB의 `config_revisions.published_by_worker`. Worker를 도둑맞았으면 폐기하고(`revokeWorker`), 그 Worker가 올린 revision 뒤의 내용을 본다. 되돌리는 법은 아래 "설정 rollback"에 있다(그 Worker가 한 rollback은 `config.rolled_back`의 `worker:<id>`로 찾는다).
- **migration 00011을 되돌린다**: `goose down`은 `audit_links`, `audit_heads`, chain의 함수 셋과 trigger, `workers.enrollment_trace`를 지운다. `audit_log`의 행은 그대로다. 잃는 것은 chain(그때까지의 link와 head)과 Worker의 등록 trace 참조다. **서버 binary를 먼저 이전 것으로 되돌린다**: 이 binary는 Worker의 인증서를 확인할 때마다 `workers.enrollment_trace`를 읽으므로, 열이 없으면 모든 Worker의 접속과 설정 요청이 `Unavailable`로 실패한다(code를 읽은 것이고, 그렇게 띄워 보지는 않았다). **binary만 되돌리고 migration은 두는 쪽을 먼저 고려한다**(ADR-024 감사 4): 이전 binary는 새 schema에서 그대로 돈다(열에는 default가 있고 chain은 trigger가 잇는다. code를 읽은 것이다). **down 뒤에 다시 올리면 그 전의 checkpoint와는 대조할 수 없다**(ADR-024 한계 2): 다시 올릴 때 chain은 `(created_at, id)` 순으로 새로 이어지는데, 원래의 순번은 head를 잠근 순서여서 둘이 다를 수 있다(먼저 시작한 transaction이 나중에 쓴 경우). 변조가 없어도 head가 달라진다. 다시 올린 직후의 checkpoint를 새 기준으로 보관하고, 그 사이는 chain이 증명하지 못하는 구간으로 incident 기록에 적는다.
- **migration 00010을 되돌린다**: `goose down`은 `events`와 `event_streams`를 지운다. 잃는 것은 화면의 재생 창(tenant마다 최근 1000개의 알림)뿐이다: 상태와 감사 기록은 다른 표에 있다. **서버 binary를 먼저 이전 것으로 되돌린다**: 이 binary는 Worker 등록·폐기·접속과 설정 게시·보고의 transaction 안에서 `events`에 쓰므로, 표가 없으면 그 요청들이 전부 실패한다(code를 읽은 것이고, 그렇게 띄워 보지는 않았다). 다시 올리면 번호는 1부터 시작하고 번호 매김의 이름(epoch)이 새것이라, 옛 자리를 들고 온 브라우저는 `resync`를 받는다. `goose down`은 `event_epoch`도 지운다.
- **DB를 backup에서 복구한 뒤: event 번호 매김의 이름(epoch)을 새로 매긴다.** 복구하면 event의 번호가 backup 때로 돌아가는데, 브라우저는 그 뒤의 자리를 들고 있을 수 있다. 이름을 새로 매기면 그런 브라우저가 다시 붙을 때 `resync`를 받고 상태를 다시 읽는다: event가 한 번도 없던 tenant를 보던 브라우저도 그렇다(이름은 database에 하나다). 매기지 않으면, 번호가 그 자리를 다시 지난 뒤 붙은 브라우저는 놓친 event 없이 이어지는 것처럼 받는다(ADR-019 한계 18). Control Plane을 띄우기 전에, 표의 소유자 role로 transaction 하나 안에서 한다(이 표는 소유자에게도 RLS가 걸려 있어서, 번호를 매기는 함수가 쓰는 설정을 그 transaction에서만 켠다. 설정 없이 돌리면 오류 없이 0줄이 바뀐다):
  ```sql
  BEGIN;
  SELECT set_config('app.events_assign', 'on', true);
  UPDATE event_epoch SET id = gen_random_uuid();
  COMMIT;
  ```
  `UPDATE 1`이 나와야 한다. 번호는 그대로 이어지고 지워지는 것은 없다. 이미 띄운 뒤에 해도 된다: 열려 있던 stream은 다음에 표를 읽을 때 `resync`를 보낸다: 이 문장은 알림을 보내지 않으므로, 한가한 stream은 다음 keepalive 바로 뒤의 읽기에서 안다(15초쯤 뒤. 그 앞의 세션 확인과 쓰기, 하던 읽기가 느리면 그만큼 더). 통합 test `TestTheRunOfNumbersHasAName`과 `TestEventsOverHTTP`가 이 문장을 그대로 돌린다(`eventstest.RenewEpoch`).
- **배포할 때: 이 database에 접속할 수 있는 role을 확인한다.** event의 알림(`NOTIFY aeos_events`)은 이 database에 접속해 `LISTEN`하는 누구에게나 들리고, 어느 tenant에 event가 생겼는지가 실려 있다(ADR-019 한계 12). 접속할 수 있는 login role은 migration 소유자와 application role의 login뿐이어야 한다. PostgreSQL은 database의 `CONNECT`를 기본으로 모든 role에 주므로, 같은 PostgreSQL에 다른 login role이 있으면 `REVOKE CONNECT ON DATABASE <이름> FROM PUBLIC` 뒤에 그 둘에게만 `GRANT CONNECT`를 한다. migration은 이것을 하지 않고, 이 절차를 돌려 보는 test도 없다.
- **화면이 바뀌지 않는다, event가 늦게 온다**: Control Plane의 log에 `the event listener lost its connection`이 있으면 DB의 `LISTEN` 연결이 끊긴 것이다. 1초마다 다시 잇고, 그 사이에도 stream은 15초마다 표를 읽으므로 event는 늦게라도 간다(15초쯤. 세션 확인, keepalive 쓰기, 읽기가 느리면 그만큼 더). 계속 끊기면 DB 연결 수와 network를 본다. `429 too_many_streams`는 한 사람이 stream을 8개 넘게 연 것이다(탭을 닫는다).
- **migration 00009를 되돌린다**: `goose down`은 `config_revisions.restores_seq`를 지운다. 잃는 것은 "어느 revision이 어느 revision을 되돌린 것인가"뿐이다(감사 기록 `config.rolled_back`의 `restores_seq:`에는 남는다). revision, 서명, 저장소는 그대로이고 rollback으로 만든 revision도 보통의 revision으로 남는다. **서버 binary도 이전 것으로 되돌린다**: 이 binary는 그 column을 읽고 쓴다(code를 읽은 것이고, 그렇게 띄워 보지는 않았다). Worker는 되돌리지 않아도 된다: 이전 gateway는 `history`와 `rollback`에 "지원하지 않는다"고 답할 뿐이다.
- **Worker가 `configuration is not followed while another Worker process follows with this state directory`를 남긴다**: 같은 state directory로 Worker가 둘 돌고 있다. 하나를 멈춘다(같은 key의 두 process는 stream도 서로 끊는다).
- **Worker가 `configuration is not followed: git is not installed or not in PATH`를 남긴다**: PC에 git을 설치하고 Worker를 다시 띄운다. stream과 heartbeat는 그와 무관하게 동작한다.
- **Worker를 폐기했다**: stream이 끝나면서 따르는 것도 끝난다. sync directory의 파일과 장부는 PC에 그대로 남는다(Control Plane이 지우게 할 길은 없다). 그 PC에서 지운다.
- **받는 것이 계속 늦다, gateway log에 문제는 없다**: 받지 않고 요청만 하는 Worker가 pack 자리(동시에 4개)를 차지하고 있을 수 있다. 자리는 2분 뒤 저절로 풀린다. 그런 Worker는 `listWorkers`에서 상태가 오래 바뀌지 않는 것으로 찾아 폐기한다.
- **migration 00008을 되돌린다**: `goose down`은 `worker_config_states`의 column 넷(기다리는 변경·충돌·동기화 안 됨의 수, 충돌 목록)과 `config_revisions.published_by_worker`와 그 정책을 지운다. 잃는 것은 Worker가 보고한 수와 "어느 Worker가 올렸는지"(감사 기록에는 남는다)다. revision과 저장소는 그대로다. **서버 binary도 이전 것으로 되돌린다**: 이 binary는 그 column에 쓴다(code를 읽은 것이고, 그렇게 띄워 보지는 않았다). 이전 binary는 v1 text로 서명하므로 P1-003B의 Worker는 그 revision을 따르지 않는다: Worker도 같이 되돌린다.
- **migration 00007을 되돌린다**: `goose down`은 `worker_config_states`를 지운다. 잃는 것은 Worker들이 보고한 상태뿐이고 revision과 저장소는 그대로다. **서버 binary도 이전 것으로 되돌린다**: 이 table을 읽고 쓰는 binary를 table 없이 띄우면 `listWorkers`가 503이 되고 Worker의 보고가 `Unavailable`로 실패한다(code를 읽은 것이고, 그렇게 띄워 보지는 않았다). Worker는 그동안에도 받아서 적용하고, table이 돌아오면 다시 보고한다.


## log의 오류 분류 (ADR-024)
Control Plane과 Worker는 실패를 log에 남길 때 오류의 원문을 쓰지 않는다. 원문에는 경로, SQL, 요청의 값, 다른 program이 쓴 말(git, gitleaks, gateway의 상태 문장)이 섞일 수 있어서다. 대신 그 줄의 `errorClass`에 아래 값 하나를 남긴다. 값은 binary 안에 고정된 목록이고(`internal/telemetry/class.go`), 오류의 글에서 만들지 않는다. test가 그 목록과 이 표의 첫 열을 맞춰 본다(`TestTheRunbookNamesEveryClass`: 분류마다 행이 하나 있고, 분류가 아닌 행이 없다. "뜻"과 "볼 곳"의 내용은 test가 보지 않는다). REST 응답이 503이면 응답의 `traceId`로 `request failed` 줄을 찾고, Worker의 요청이면 gateway log에서 그 `workerId`의 줄을 찾는다(scope가 있는 요청이면 `scopeId`도 있다). 503이어도 "busy"인 응답에는 이 줄이 없다(위 "올리기가 503이다"). Worker의 `a revision was not applied` 줄은 같은 revision이 같은 원인으로 계속 실패하는 동안 한 번만 남고, 원인(`errorClass`)이 바뀌면 다시 남는다: 가장 최근 줄이 지금의 원인이다(Worker를 다시 띄우면 한 번 더 남는다). Worker의 `disconnected; connecting again` 줄은 `error`에 gRPC code(`Unavailable` 등), 고정 문장(`fingerprint mismatch`, `no answer to the last heartbeats`, `the server closed the stream`) 또는 아래 값을 남긴다.

| `errorClass` | 뜻 | 볼 곳 |
|---|---|---|
| `store.head_missing` | scope의 head revision이 가리키는 commit이 저장소에 없다(없다는 것이 확인되었다) | 위 "한 scope의 올리기가 계속 503" |
| `store.commit_missing` | rollback의 head나 대상 revision의 commit이 저장소에 없다(없다는 것이 확인되었다) | 같은 항목 |
| `store.unreadable` | scope의 저장소를 읽지 못해서 commit이 있는지 알 수 없었다. 잃었다는 뜻이 아니다 | 위 "`errorClass`가 `store.unreadable`이다": 소유자·mode, mount, disk, `git fsck` |
| `scan.timeout` | 비밀 검사가 제한 시간 안에 끝나지 않았다 | 위 "올리기가 503이다" |
| `scan.failed` | 비밀 검사를 할 수 없었다(gitleaks) | 같은 항목 |
| `git.failed` | git이 실행되었고 실패했다. git이 쓴 말은 남기지 않는다 | 서버면 그 scope의 저장소에 `git fsck --strict`와 disk. Worker면 그 PC의 git과 `repo.git` |
| `db.<SQLSTATE>` | PostgreSQL이 거절했다. 뒤의 다섯 글자가 SQLSTATE다: `db.53300` 연결 수 초과, `db.40P01` deadlock, `db.57014` 취소·statement timeout, `db.42501` 권한·RLS, `db.42P01`·`db.42703` schema가 binary와 맞지 않음(migration). 다섯 글자의 형식이 아니면 `db`만 남는다 | PostgreSQL log의 같은 시각. `42…`이면 migration 상태와 binary의 version |
| `net` | 연결하지 못했거나 연결이 끊겼다(DB, gateway) | network, 상대 process |
| `rpc.<code>` | gRPC 호출이 그 code로 끝났다(`rpc.Unavailable`, `rpc.NotFound`, `rpc.DeadlineExceeded` 등). 상대가 보낸 문장은 남기지 않는다 | 상대편(gateway)의 같은 시각 log |
| `fs.permission` | 파일·directory의 권한 | 그 process의 directory(서버: `--config-dir`, `--ca-dir`. Worker: state·sync directory)의 소유자와 mode |
| `fs.no_space` | disk가 찼다 | 위 "disk가 찬다" |
| `fs.read_only` | 읽기 전용 volume | mount |
| `fs.not_found` | 있어야 할 파일·directory가 없다 | 복원에서 빠졌는지, volume이 mount되었는지 |
| `fs.other` | 그 밖의 파일 오류(I/O 등) | OS log, disk |
| `timeout` | 제한 시간을 넘겼다 | 상대(DB, gateway)가 느린지 |
| `cancelled` | 요청한 쪽이 그만두었다(연결을 끊음, 종료 중) | 대개 할 일이 없다 |
| `eof` | stream이 끝났다 | 상대 process가 죽었는지 |
| `internal` | 위의 어느 것도 아니다. log만으로는 더 가를 수 없다(ADR-024 한계 9) | 같은 `traceId`·`workerId`의 앞뒤 줄과 그 요청이 무엇이었는지 |

## 감사 기록의 검증 (ADR-024)
감사 기록(`audit_log`)은 tenant마다 hash chain으로 이어져 있다(migration 00011): 행마다 link 하나(`audit_links`), tenant마다 head 하나(`audit_heads`). 애플리케이션 role은 행을 더할 수만 있고 link와 head는 읽지도 쓰지도 못한다. 검증은 Control Plane host에서 migration 소유자 role로 하는 운영 명령이고 API에는 없다.

- **검증한다**: `AEOS_OWNER_DATABASE_URL=<소유자 role의 URL> controlplane audit verify --tenant <tenant UUID>`. tenant UUID는 그 tenant로 로그인한 세션의 `GET /v1/session` 응답의 `tenant.id`다. 서버가 돌고 있어도 된다(읽기 전용 snapshot 하나에서 읽고, 쓰는 요청을 막지 않는다). **종료 상태가 답이다**:
  - `0`: chain이 맞는다. 표준 출력에 checkpoint 한 줄이 나온다: `{"tenant":"…","count":<행 수>,"head":"<64자리 hex>"}`.
  - `3`: chain이 맞지 않는다(`Error: audit: chain verification failed`). 그 tenant의 감사 행이 고쳐졌거나, 지워졌거나, chain 밖에서 더해졌거나, 순서가 바뀌었거나, link·head가 고쳐졌다. 표준 출력에는 아무것도 없다. 아래 "검증이 실패했다".
  - `1`: 검증을 하지 못했다(`cannot connect to the audit database`, `audit unavailable: …`, 인자 오류). 변조의 증거가 아니다: 접속 URL이 소유자 role의 것인지(애플리케이션 role이나 소유자가 아닌 superuser로는 거절된다), tenant UUID가 맞고 그 tenant에 owner가 있는지, migration이 00011까지 올라갔는지 본다.

  주기적으로 돌리는 script는 문장이 아니라 종료 상태로 가른다. tenant마다 따로 돌린다: 한 tenant의 실패는 다른 tenant의 chain과 무관하다.
- **내보낸다**: `controlplane audit export --tenant <UUID> > audit-<tenant>-<날짜>.jsonl`. 행마다 한 줄(`{"sequence":<순번>,"rowHash":"…","digest":"…"}`)과 마지막 줄의 checkpoint다. action·target·행위자의 원문은 없고 hash만 있다. 그래도 추측할 수 있는 값과는 맞춰 볼 수 있으므로 감사 기록과 같은 수준으로 보관한다. **종료 상태가 0이고 마지막 줄이 checkpoint일 때만** 쓸 수 있는 파일이다(disk가 차서 중간에 끊긴 파일은 버린다). chain이 맞지 않으면 한 줄도 쓰지 않고 종료 상태 3이다.
- **checkpoint를 보관한다**: DB 안의 chain만으로는 DB 소유자 role을 가진 사람이 chain 전체를 다시 계산해 놓은 것, 끝의 행들을 지우고 head를 되감은 것, DB를 옛 snapshot으로 돌려놓은 것을 알 수 없다(ADR-024 감사 4). 그것을 알려 주는 것은 **DB 밖에 둔 옛 checkpoint**뿐이다. `audit verify`의 출력 한 줄을 날짜와 함께, DB host와 DB backup이 아닌 곳(DB 소유자 role을 가진 사람이 고칠 수 없는 곳)에 덧붙여 둔다. backup을 뜰 때마다, 그리고 정기적으로 한다. 자동으로 보내거나 서명하는 기능은 없다.
- **보관한 checkpoint와 대조한다**: `controlplane audit export --tenant <UUID> > now.jsonl`(종료 상태 0) 뒤, 보관한 checkpoint의 `count`가 N이고 `head`가 H이면 `grep '"sequence":N,' now.jsonl`로 나온 줄의 `digest`가 H여야 한다(행이 더해지기만 했다면 옛 head는 N번째 link의 digest로 그대로 남는다). 그 줄이 없거나(지금 행 수가 N보다 적다) digest가 다르면, 그 checkpoint 뒤에 chain이 다시 쓰였거나 DB가 그 전으로 돌아간 것이다: 아래 "검증이 실패했다"와 같이 다룬다. DB를 backup에서 복구했다면 복구 시점 뒤의 checkpoint가 맞지 않는 것은 예상된 일이다: incident 기록에 적고 복구 직후의 checkpoint를 새로 보관한다. 통합 test `TestACheckpointKeptOutsideShowsWhatTheChainAloneCannot`이 이 대조를 그대로 한다.
- **검증이 실패했다**(종료 상태 3, 또는 checkpoint가 맞지 않는다): 1번(동결)부터 한다. DB를 고치려 하지 말고 지금 상태의 backup을 먼저 뜬다(증거다). 명령은 어느 행이 어긋났는지 말하지 않는다(ADR-024 한계 8): 마지막으로 맞았던 export나 backup과 견주어 범위를 좁힌다. 애플리케이션 role은 감사 행을 고치거나 지울 수 없고 chain에 닿지 못하므로(`TestAuditLogIsAppendOnly`, `TestTheApplicationRoleCannotReachTheChain`) 소유자 role·superuser의 접속 경로와 DB의 backup·복원 이력을 조사한다. chain을 다시 계산해 맞게 만드는 명령은 없다.
- **chain이 말해 주지 않는 것**: chain은 "넣은 뒤 바뀌지 않았다"와 넣은 순서를 말한다. 행의 시각과 행위자가 사실인지는 말하지 않는다: 애플리케이션 role은 `created_at`과 `actor_user_id`를 정해서 행을 넣을 수 있고 chain은 그 행을 그대로 잇는다(ADR-024 한계 3. 애플리케이션 role로 임의 SQL을 실행하는 공격자: threat model T-23). 00011을 올리기 전에 있던 행은 올린 순간의 상태가 기준이다.
- **migration 00011을 올린다**: 이 migration은 `audit_log`를 잠그고 이미 있는 행을 하나씩 chain에 잇는다. 그동안 감사 행을 쓰는 요청(로그인, 로그아웃, tenant 전환, Worker 등록·폐기, 설정 게시)이 기다린다. 독립 리뷰어가 잰 값(ADR-024 한계 1): 한 tenant에 20,000행이면 20.6초와 16.3초(두 번), 40,000행이면 53.9초. 다른 test가 같이 돌던 기계의 값이라 절대값은 부풀어 있고, 40,000행을 넘는 크기는 재지 않았다. 행이 2배일 때 시간은 2.6–3.3배였다: 행 수에 비례하지 않는다. 행이 많으면 서버를 멈추고 올린다. 행 수의 어림은 소유자 role로 `SELECT reltuples::bigint FROM pg_class WHERE relname = 'audit_log'`(RLS 때문에 `count(*)`는 0이 나온다. 통계가 없으면 -1이다).
- **migration 00011을 되돌린다**: 위 "Worker의 설정 동기화"의 migration 항목들 가운데 같은 이름의 항목을 본다. 되돌리면 chain과 그때까지의 checkpoint의 기준을 잃는다.
