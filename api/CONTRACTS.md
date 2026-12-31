# 계약
세 계약은 P0-004에서 lint·compile·규칙 테스트를 통과하도록 구체화했다([ADR-007](../docs/adr/ADR-007.md)). 서버가 구현한 것은 REST operation 21개다: `auth` tag 5개(P1-005A, [ADR-010](../docs/adr/ADR-010.md); tenant 전환은 P1-005B), `tenants` 2개와 `projects` 3개(P1-005B, [ADR-012](../docs/adr/ADR-012.md)), `workers` 4개(P1-001A, [ADR-011](../docs/adr/ADR-011.md)), `config` 6개(P1-002, [ADR-014](../docs/adr/ADR-014.md); rollback은 P1-003C, [ADR-017](../docs/adr/ADR-017.md), 파일 목록은 P1-004E), `events` 1개(P1-004A, [ADR-019](../docs/adr/ADR-019.md)). 계약의 root 필드 `x-implemented-tags`가 구현된 tag를 나열한다. Worker stream은 `Connect`의 접속 유지 부분(Hello, Heartbeat, Ack)(P1-001B, [ADR-013](../docs/adr/ADR-013.md))과 durable update(`ControlUpdate`: 갱신된 인증서)·재접속 replay·인증서 갱신·gateway pin의 알림(`GatewayPins`)(P1-001D, [ADR-031](../docs/adr/ADR-031.md), 제안)까지 구현했다. Worker가 설정을 받는 service `WorkerConfig`의 RPC 셋(P1-003A, [ADR-015](../docs/adr/ADR-015.md))과 올리는 RPC 하나(P1-003B, [ADR-016](../docs/adr/ADR-016.md)), 이력과 rollback RPC 둘(P1-003C, [ADR-017](../docs/adr/ADR-017.md)), 변경을 기다리는 RPC 하나(P1-003E, [ADR-034](../docs/adr/ADR-034.md))를 서버가 제공한다. event는 Worker와 설정의 type 아홉을 낸다(아래 "Event stream"). 나머지 REST operation, stream의 Assign·Result·Cancel, 나머지 event type은 초안이다.

| 계약 | 파일 | 버전 표지 |
|---|---|---|
| REST API | `openapi/openapi.yaml` | path의 `/v1`, `info.version` (지금 0.12.0) |
| Worker stream | `protobuf/engineering/worker/v1/worker.proto` | package `engineering.worker.v1`, `Hello.protocol_version` |
| Worker의 설정 | `protobuf/engineering/worker/v1/config.proto` | 같은 package. service `WorkerConfig` |
| Event envelope | `events/event.schema.json` | `schemaVersion` (지금 1) |

## 검증
`make contract-check`가 buf format·lint·build, vacuum lint, `api/contract_test.go`를 실행한다. `make contract-breaking`은 base branch와 비교한다(CI는 pull request에서 실행): Worker protocol은 buf로, REST 계약은 oasdiff v1.46.0으로. REST 비교는 `x-implemented-tags`에 있는 tag의 operation만 본다(`scripts/rest-breaking.sh`). base나 변경 쪽 어느 한쪽 목록에라도 있으면 비교하므로, tag를 목록에서 빼는 것으로 검사를 피할 수 없다.

구현과 계약의 일치는 `internal/controlplane/contract_test.go`가 본다(`make test`에 포함). 서버가 보낸 응답을 계약의 schema로 검증하고, `x-implemented-tags`의 tag를 단 operation은 서버가 응답하며 나머지 초안 operation은 서버에 없다는 것(세션이 있어도 404)을 확인한다.

oasdiff는 아래 규칙보다 한 가지가 엄격하다: 응답 enum에 값을 추가하면 오류로 본다. 규칙은 이를 허용하지만(client가 모르는 값을 무시), 자동 검사를 통과시키려면 그때 예외를 명시해야 한다.

## 인증 (ADR-010)
- REST API는 세션 cookie로만 인증한다. bearer token은 없다. cookie는 `__Host-aeos_session`(HttpOnly, Secure, SameSite=Lax)이고 값은 응답 body에 나오지 않는다. loopback의 평문 HTTP에서만 이름이 `aeos_session`이고 Secure가 빠진다.
- 익명 operation은 셋뿐이다: 세션을 얻는 `redeemSetupCode`와 `signIn`, 그리고 Worker가 일회성 code로 등록하는 `enrollWorker`(ADR-011). 계약 테스트가 이 목록을 고정한다.
- 다른 origin에서 온 상태 변경 요청은 403 `cross_origin_rejected`로 거부한다. 웹은 API와 같은 origin에서 불러야 한다.
- `Idempotency-Key` 규칙은 tenant resource를 바꾸는 operation에 적용한다. 세션 자체를 다루는 `redeemSetupCode`, `signIn`, `signOut`, `switchTenant`는 예외다. enrollment code를 다루는 `createWorkerEnrollmentCode`와 `enrollWorker`도 예외이고, 계약은 이 둘에 header를 선언할 수 없다(계약 테스트, 아래 "Worker 등록"). client가 보내도 서버는 무시한다. Git bundle을 올리는 `uploadConfigBundle`도 예외다(아래 "설정 저장소"): 결과가 bundle의 byte로만 정해지고, 아무것도 게시하지 않는다.
- credential로 보이는 필드는 두 요청 schema(`LocalSetup`, `LocalLogin`)에만 있을 수 있고 `writeOnly`다. 응답과 다른 schema는 이 둘을 참조할 수 없다.

## tenant와 역할 (ADR-012)
- tenant와 actor는 세션에서만 온다. 요청 body는 `tenantId`, `actorId`, `userId`, `ownerId`를 가질 수 없고(계약 테스트), 모르는 필드는 400이다.
- 예외는 tenant 전환 하나다. `PUT /v1/session/tenant/{id}`는 옮겨 갈 tenant를 path로 받는다. 이름을 대는 것만으로는 아무것도 얻지 못한다: 구성원이 아니면 없는 tenant와 똑같이 404이고 세션은 그대로다. 성공하면 세션이 새 것으로 바뀌고(새 cookie) 최종 만료 시각은 유지된다.
- 다른 tenant의 resource는 404다. 자기 tenant 안에서 역할이 모자란 변경은 403 `forbidden`이다.
- 역할: `owner`와 `admin`은 project를 만들 수 있고 `member`는 읽기만 한다. 조직 생성은 로그인한 누구나 할 수 있고 만든 사람이 owner가 된다.
- 구성원을 다루는 operation은 계약에 없다. 초대가 생기는 task에서 넣는다.

## Worker 등록 (ADR-011)
- 구성원이 `createWorkerEnrollmentCode`로 일회성 code를 받는다(10분, 한 번). **이 응답이 credential을 싣는 유일한 응답이다.** 그래서 `Idempotency-Key`를 받지 않는다: 저장된 응답이 code를 품게 된다. 다시 부르면 다른 code가 나온다. 한 구성원이 기다리게 둘 수 있는 code는 5개이고 넘으면 429 `too_many_enrollment_codes`다.
- Worker는 세션 없이 `enrollWorker`에 code와 CSR(PEM, ECDSA P-256)을 보낸다. tenant·소유자·이름은 code에서 온다. 요청에 다른 필드는 둘 수 없다. 서버는 CSR에서 공개키만 쓴다.
- 응답은 Worker 기록, client 인증서(7일), 신뢰할 CA 인증서들이다. 모두 공개 정보다. private key는 계약 어디에도 없다(계약 테스트가 `Worker`와 `WorkerCredential`에 key로 보이는 필드를 금지한다).
- 모르는·만료된·이미 쓴 code는 구분 없이 401 `invalid_enrollment_code`. 인증서를 받은 적 있는 key는 409 `public_key_reused`. 서버가 거절한 요청은 code를 쓰지 않는다. 서버가 등록을 끝낸 뒤 응답만 잃은 경우에는 code가 쓰인 것이다: 그 Worker를 폐기하고 새 code와 새 key로 다시 등록한다.
- `listWorkers`는 member에게 자기 Worker를, owner·admin에게 tenant의 모든 Worker를 준다. `revokeWorker`도 같은 범위이고, 범위 밖의 Worker는 404다. 폐기는 되돌릴 수 없다.
- `Worker.connected`는 Worker가 지금 stream을 쥐고 있는지다: 폐기되지 않았고, stream이 닫히지 않았고, 마지막 heartbeat가 60초 안이다. `lastSeenAt`은 마지막 heartbeat 시각이고 `protocolVersion`·`workerVersion`·`osArch`·`capabilityIds`는 Worker가 마지막으로 접속할 때 스스로 밝힌 값이다(주장이지 사실이 아니다). 한 번도 접속하지 않은 Worker에는 이 다섯 필드가 없다.
- `createWorkerEnrollmentCode`의 응답에 `serverFingerprint`가 있으면 code와 함께 Worker에 준다. gateway가 스스로 만든 인증서의 fingerprint이고 비밀이 아니다. gateway가 공인 인증서를 쓰거나 gateway가 없으면 이 필드는 없다.
- CA 없이 띄운 서버에는 이 네 operation이 없다(404).

## 설정 저장소 (ADR-014)
- 설정은 scope마다 한 줄로 쌓인다. `listConfigScopes`가 호출자가 닿을 수 있는 scope 둘을 준다: 자기 것(`user`)과 tenant 공용(`tenant`). 다른 구성원의 개인 scope는 역할이 무엇이든 목록에 없고, id를 알아도 404다. `canPublish`는 호출자가 그 scope에 게시할 수 있는지다: 자기 scope는 항상, 공용 scope는 owner·admin만. 응답(`ConfigScopeList`)은 `tenantId`와 `userId`도 싣는다(0.12.0, 응답 필드의 추가): 답한 세션의 tenant와 사용자다. 여러 탭이 cookie 하나를 나눠 쓰는 화면이, scope에 revision이 없어도, 이 목록이 자기가 아는 세션의 것인지 견준다([ADR-023](../docs/adr/ADR-023.md) 결정 3).
- revision 하나는 Git commit 하나다. client가 commit을 만든다. 순서는 **올리기 → 게시** 둘이다.
  1. `uploadConfigBundle`(`POST /v1/config/scopes/{id}/bundles`, body는 `application/octet-stream`): `git bundle create`로 만든 bundle(v2, 또는 v3의 SHA-1), 16 MiB 이하. tip 하나, commit 하나. scope의 첫 revision은 부모가 없고, 그 뒤로는 head의 commit이 유일한 부모이며 bundle의 prerequisite로 적혀 있어야 한다. commit에는 `.aeos/manifest.json`이 있어야 한다. 통과하면 201과 `{gitCommit, manifestHash, policyVersion, files, expiresAt}`이고, commit은 1시간 동안 게시를 기다린다. 한 scope에서 기다리는 commit은 8개까지다(올리는 한순간과, 치우지 못했을 때 다음 정리나 올리기까지는 하나 더 있을 수 있다. 둘 더는 없다): 하나 더 올리면 가장 오래 기다린 것이 잊힌다(그것을 게시하면 422 `unknown_commit`. 서버의 기록으로 보아 게시될 수 없게 된 것이 남아 있으면 그것이 먼저다). 기다리는 commit을 다시 올리면 그대로 기다리고 `expiresAt`도 그대로다. 게시될 수 없게 된 것(1시간이 지났거나, 서버의 기록이 깨졌거나 읽을 수 없다)은 새로 1시간을 기다린다. 기다리던 객체가 깨졌으면 이 올리기로 고쳐진다. **이 호출은 아무것도 게시하지 않는다.**
  2. `publishConfig`(`POST /v1/config/revisions`, `Idempotency-Key` 필수): `{scopeId, expectedParent, manifestHash, gitCommit}`. 네 필드 모두 있어야 한다. `expectedParent`는 client가 head라고 믿는 revision의 id이고, scope에 revision이 없다고 믿으면 빈 문자열이다.
- 게시는 compare-and-swap이다. `expectedParent`가 지금 head가 아니거나 commit이 head 위에 지어지지 않았으면 **409 `parent_mismatch`**이고 아무것도 바뀌지 않는다. client는 head를 다시 읽고, 그 위에 commit을 새로 만들어, 다시 올리고 게시한다. head 위에 지어지지 않은 commit은 올릴 때 이미 409다.
- 게시 응답은 **202**와 `{id, status: "published", traceId, revision}`이다. 202는 초안이 command에 준 응답 그대로인데, 기다릴 것은 없다: 응답이 왔으면 게시된 것이다. `revision`이 서명이 붙은 revision이다.
- `listRevisions`는 한 scope의 revision을 새 것부터 준다. `scopeId`가 없으면 호출자 자신의 scope다. cursor는 다른 목록과 같다.
- `listRevisionFiles`(`GET /v1/config/revisions/{id}/files?scopeId=…`, 0.12.0, P1-004E, ADR-023 결정 1·2·6)는 게시된 revision 하나의 파일 목록이다: `{items: [{path, sha256}]}`, manifest에 적힌 순서. **경로와 SHA-256뿐이고 내용은 없다.** `scopeId`는 필수다(없거나 id가 아니면 400. 경로의 id가 id가 아닌 것도 400). 권한은 `listRevisions`와 같다(`config.read`와 RLS): 읽을 수 없는 scope, 다른 구성원의 개인 scope(owner·admin도), 그 scope의 것이 아닌 revision은 모두 같은 404다. 목록은 서버가 서명한 것에서만 나온다: 행의 서명을 검증하고, 그 서명이 덮는 `manifestHash`와 commit의 manifest가 맞는지 본 뒤에 준다.
  - 검증에 실패하면(서명, manifest의 hash, manifest의 형식) 아무것도 주지 않고 **503 `revision_unverified`, `retryable: false`**다: 다시 물어도 같다. 어느 검사였는지는 응답에 없고 서버의 log에 있다. 서버는 거부를 감사 기록 `config.unverified`(`config_scope:<id> seq:<순번> check:<signature|manifest_hash|manifest_format>`, 경로와 내용 없이)로 남기려고 한다: 같은 scope·순번·검사에 한 번이고(되풀이해 읽어도 늘지 않는다), 3초 안에 쓰지 못하면 log에만 남는다. 응답은 어느 쪽이든 같다.
  - 그 밖의 503 `unavailable`(`retryable: true`)은 저장소를 읽지 못했거나 10초 안에 차례가 오지 않은 것이다(Worker의 pack과 자리 4개를 나눠 쓴다). 요청 수 제한은 없다.
- **rollback** (ADR-017): `rollbackConfig`(`POST /v1/config/scopes/{id}/rollback`, `Idempotency-Key` 필수), body는 `{expectedParent, targetRevisionId}`이고 둘 다 revision id다(둘 다 있어야 한다). 서버가 `targetRevisionId`의 파일들을 그대로 담은 commit을 지금 head 위에 만들어 **새 revision**으로 게시한다: 이력은 지워지거나 고쳐지지 않는다. 권한은 게시와 같다(`canPublish`). 응답은 `publishConfig`와 같은 **202** `{id, status: "published", traceId, revision}`이고, 그 revision의 `restoresSeq`가 되돌린 revision의 순번이다.
  - `X-Expected-User-Id`(선택 header, 0.12.0, ADR-023 결정 4): 요청을 보내는 쪽이 세션의 사용자라고 알고 있는 id다. 있으면 서버가 세션의 사용자 id와 글자 그대로 견주고, 다르거나 header가 둘 이상이면 **409 `session_moved`**로 거부한다(`retryable: false`, 아무것도 바뀌지 않는다). 다른 탭이 cookie를 바꾼 뒤에 옛 화면의 확인이 새 사람의 이름으로 실행되는 것을 막는 사전 조건이다. **거부만 한다**: 신원과 권한은 늘 세션에서 오고, 세션이 없으면 header가 있어도 401이다. 없으면 종전과 같다.
  - 판정 순서: 경로의 id(404) → `X-Expected-User-Id`(409 `session_moved`) → `Idempotency-Key`의 형식(400) → 권한(404·403) → head(409) → 대상(422) → 검사(422·503). `expectedParent`가 지금 head가 아니면 409 `parent_mismatch`(대상이 무엇이든 이것이 먼저다). 같은 요청을 같은 key로 다시 보내면 처음 만든 revision을 다시 답한다(`Idempotency-Replayed: true`).
  - 422 `unknown_revision`: 그 scope에 그런 revision이 없다(다른 scope의 revision도 같다). 422 `nothing_to_restore`: 대상이 head 자신이거나 head와 같은 파일들을 담고 있다(revision을 만들지 않는다).
  - 서버가 만든 commit은 올라온 commit과 **같은 검사**를 지금의 규칙으로 거친다. 옛 revision이 지금의 규칙에 걸리면 422 `config_rejected`와 `violations`다: 그 revision으로는 되돌릴 수 없다.
  - 서버가 만드는 commit: 부모는 head의 commit 하나, tree는 대상의 tree, author와 committer는 `aeos-control-plane <control-plane@aeos.invalid>`, message는 `configuration restored to revision <순번>`. author는 신원이 아니다(client도 같은 값을 쓸 수 있다): rollback인지는 `restoresSeq`가 말한다. 저장소에 더해지는 것은 그 commit object 하나다.
- `ConfigRevision.restoresSeq`(선택, 0.10.0): rollback으로 만든 revision에만 있다. 같은 scope의 앞선 revision의 `seq`다. 서명 text에는 들어가지 않는다.
- 거부(422 `config_rejected`)는 `violations`에 어긴 규칙·경로·줄 번호를 최대 50개 싣는다. **어긴 내용은 싣지 않는다.** 규칙 id는 안정적이다: `bundle.invalid`, `bundle.history`, `bundle.object_too_large`, `bundle.unpacked_too_large`, `commit.header`, `commit.parents`, `commit.too_large`, `tree.mode`, `tree.empty`, `tree.too_many_files`, `tree.too_large`, `file.too_large`, `path.charset`, `path.hidden`, `path.reserved`, `path.length`, `path.depth`, `path.case_conflict`, `path.secret_name`, `path.session`, `content.not_text`, `content.device_path`, `manifest.missing`, `manifest.invalid`, `manifest.policy_version`, `manifest.entry_missing`, `manifest.entry_unknown`, `manifest.entry_duplicate`, `manifest.entry_type`, `manifest.hash_mismatch`, `secret.<gitleaks 규칙 id>`. commit 자체(message 포함)에서 걸린 것은 경로가 `.git/commit`이다. 규칙의 내용은 ADR-014 결정 4에 있다.
- 다른 오류: 413 `bundle_too_large`, 422 `unknown_commit`(기다리지 않는 commit: 올린 적 없거나, 1시간이 지났거나, 8개를 넘어 잊혔거나, 서버의 기록이 깨졌다. 다시 올린다), 422 `manifest_mismatch`, 422 `policy_changed`(검사 뒤 서버의 규칙 버전이 바뀜: 다시 올린다), 400 `invalid_request`(bundle이 끝까지 오지 않았을 때는 `retryable: true`), 503 `unavailable`(비밀 검사를 끝내지 못함: 검사 없이 받아들이지 않는다). 게시도 422 `config_rejected`와 503이 될 수 있다: 서버가 다시 뜨기 전에 받은 commit은 게시할 때 검사를 다시 하고, 통과하지 못하면 게시하지 않는다(그 commit은 남은 시간 동안 그대로 기다린다). 기다리는 commit을 읽지 못했거나 그 객체가 깨졌을 때도 503이고, 그것만으로는 아무것도 지우지 않는다. **같은 commit을 한 번 다시 올리면 고쳐진다**(어느 서버가 받아도 같다): 그것을 게시한다. 게시할 revision의 파일 가운데 저장소에 있던 것을 서버가 읽지 못해도 503이다: 아무것도 게시되지 않고, 그 commit은 그대로 기다린다(되돌리기도 같다). 이것은 다시 올려서 고쳐지지 않고, 서버의 저장소를 고쳐야 한다.
- bundle은 `git bundle create`가 만드는 그대로여야 한다. 서버는 pack을 git에 넘기기 전에 직접 읽는다: 객체 하나(풀린 크기, delta가 만드는 크기)는 4 MiB, 전체는 64 MiB, 객체 수는 50,000까지이고, tag 객체와 pack 뒤에 붙은 byte는 `bundle.invalid`다. 파일이 없는 directory(`tree.empty`)와 `100644`가 아닌 파일 mode(git이 `100644`로 읽어 주는 `100664` 등도)는 거부한다.
- **manifest** (`.aeos/manifest.json`, client가 만든다): `{"schemaVersion": 1, "policyVersion": "1", "entries": [{"path", "sha256", "type": "file", "mode": "0644"}]}`. 모르는 필드는 거부한다. 이름은 위의 철자 그대로, 한 object에 한 번씩만 나와야 하고(`"ENTRIES"`나 두 번 나온 `"entries"`는 거부) `entries`는 배열이어야 한다: manifest는 hash로 서명되므로 어느 parser가 읽어도 같은 뜻이어야 한다. entries는 manifest를 뺀 commit의 모든 파일과 정확히 같아야 한다. `manifestHash`는 이 파일 byte의 SHA-256(hex 소문자)이다.
- **서명**: `revision.signature`는 아래 text에 대한 Ed25519 서명(base64)이고 `keyId`는 `sha256:<public key의 SHA-256 hex>`다. 줄 끝은 LF이고 마지막 줄에도 있다. 첫 revision의 `parent:` 뒤는 비어 있다.
  ```
  aeos-config-revision-v2
  tenant:<tenantId>
  scope:<scopeId>
  kind:<그 scope의 kind: user 또는 tenant>
  revision:<id>
  seq:<seq>
  parent:<parent>
  commit:<gitCommit>
  manifest-sha256:<manifestHash>
  policy:<policyVersion>
  ```
  v2는 ADR-016 결정 10에서 `kind:` 줄을 더한 것이다. v1(그 줄이 없는 text)의 서명은 받지 않는다. `kind`는 revision의 필드가 아니라 `listConfigScopes`가 주는 scope의 것이다.
  public key를 주는 REST operation은 없다. 운영자는 `controlplane config show-key`로 보고, Worker는 gateway의 `ListConfig`로 받는다(아래).
- revision은 고치거나 지울 수 없다. 되돌리기는 새 revision이다(위 rollback).
- 설정 저장소 없이 띄운 서버(`serve`에 `--config-dir`가 없음)에는 이 여섯 operation이 없다(404).
- 아직 없는 것: revision의 내용을 REST로 내려받는 operation(Worker는 gateway로 받는다. 경로와 hash는 `listRevisionFiles`), 파일 하나만 되돌리기, 한 revision의 변경만 빼기. Worker가 올리거나 되돌린 revision인지는 REST 응답에 없다(감사 기록 `config.published`·`config.rolled_back`의 `worker:<id>`).

## Worker의 설정 동기화 (ADR-015, ADR-016, ADR-017, ADR-034)
gateway listener의 gRPC service `engineering.worker.v1.WorkerConfig`. `Connect`와 같은 client 인증서로 부르고, 호출마다 인증서를 다시 판정한다. Worker는 **주인의 권한으로** 읽는다: 주인의 개인 scope와 tenant 공용 scope. 쓰는 것은 **주인의 개인 scope에만** 한다(`PublishConfig`, `RollbackConfig`).

| RPC | 요청 | 응답 |
|---|---|---|
| `ListConfig` | `scope` | Worker가 따르는 scope들(`scope_id`, `kind`), 각 scope의 head revision(없으면 비어 있다), revision에 서명한 public key들 |
| `AwaitConfig` | `scope`, `seen`(따르는 scope마다 `scope_id`와 마지막으로 본 `revision_id` 한 쌍, revision이 없으면 빈 문자열) | head가 다르거나 scope가 빠지거나 더 있으면 즉시 `changed=true`. 같으면 최대 20초 기다린다. 그동안 차이가 확인되면 `true`, 시간 안에 확인되지 않으면 `false`. 대기 중 Worker 주인이 tenant를 떠나면 다음에 깨어날 때 `PermissionDenied`로 답한다. 알림이 없으면 20초 기한에 `changed=false`로 답한다. tenant 공용 scope에 어느 구성원이 게시하든 같은 서버 process에서 그 scope를 기다리던 모든 Worker가 자기 scope들을 다시 읽는다. 이때 서버는 멤버십 행에 공유 잠금을 걸고 scope 행이 없으면 만드는 작은 쓰기 transaction을 쓴다. 예전에는 15초 주기에 걸쳐 분산되던 조회가 공용 게시 한 번에 Worker마다 한두 번씩 한꺼번에 몰린다. 대규모 부하는 측정하지 않았다. |
| `FetchConfig` (server stream) | `scope`, `scope_id`, `git_commit` | 그 revision 하나의 commit·tree·blob을 담은 Git pack. 256 KiB 조각으로 온다. 그 scope의 revision인 commit만 준다 |
| `ReportConfig` | `scope`, `scope_id`, `applied_revision_id`, `status`(`applied`\|`failed`), `failed_revision_id`, `reason_code`, `drift_count`, `pending_count`, `conflict_count`, `unsynced_count`, `conflicts` | 없음 |
| `PublishConfig` (client stream) | 첫 message의 `start`: `scope`, `scope_id`, `expected_parent_id`(첫 revision이면 비어 있다). 이어지는 message의 `bundle`: Git bundle(v2)의 조각 | 셋 중 하나: `revision`(게시된 revision, 서명 포함), `parent_mismatch`, `rejected`(`violations`: 규칙·경로·줄, 최대 50개) |
| `ListConfigRevisions` | `scope`, `scope_id`, `after_id`(이 revision보다 오래된 것부터. 비어 있으면 가장 새것부터), `limit`(1–100, 0이면 20) | `entries`: 새것부터, 각각 `revision`(서명 포함), `created_at_unix_ms`, `restores_seq`(rollback으로 만든 것이면 되돌린 순번, 아니면 0). 더 있으면 `next_after_id` |
| `RollbackConfig` | `scope`, `scope_id`, `expected_parent_id`(Worker가 본 head. 비어 있을 수 없다), `target_seq`(되돌릴 revision의 순번, 1 이상) | 넷 중 하나: `revision`(새로 게시된 revision), `parent_mismatch`, `rejected`(`violations`), `nothing_to_restore` |

- 모든 요청의 `scope`는 인증서의 tenant·Worker와 같아야 한다. 요청에 다른 Worker를 가리키는 필드는 없다: 상태는 인증서의 Worker 것으로 기록된다.
- Worker는 stream이 붙어 있는 동안 8초마다(±20%. ADR-034 전에는 15초) `ListConfig`로 확인한다. 그 사이 `AwaitConfig`로 알림을 받으면 바로 `ListConfig`로 다시 묻고 기존대로 서명·manifest·hash를 검증한다. 알림은 같은 Control Plane process에서만 오므로 주기적인 확인을 유지한다. 옛 Worker는 이 호출을 생략한다([ADR-034](../docs/adr/ADR-034.md)).
- `AwaitConfig`도 인증서당 10초에 40번인 설정 호출 한도에 센다. 두 전송을 합쳐 인증서 하나에 한 번만 기다릴 수 있다. 두 번째 요청은 `ResourceExhausted`로 거절하고 첫 요청은 유지한다. `seen`에 같은 scope가 두 번 나오면 `InvalidArgument`다.
- `failed_revision_id`와 `reason_code`는 `status`가 `failed`일 때만, 그리고 그때는 둘 다 있다. `reason_code`는 규칙의 이름이다(소문자·숫자·`_`·`.`, 64자까지). 경로와 내용은 넣지 않는다. `drift_count`는 0–100000.
- `pending_count`(올리려고 기다리는 변경), `conflict_count`(충돌한 파일), `unsynced_count`(보류했거나 올릴 수 없는 파일)도 0–100000이다. `conflicts`는 충돌한 파일을 경로순으로 처음 50개까지: `path`(revision의 경로 규칙을 통과하는 것만)와 `base_sha256`·`mine_sha256`·`theirs_sha256`(SHA-256 hex 64자, 그쪽에 파일이 없으면 빈 문자열). 경로는 정렬되어 있고 한 번씩만 나와야 하며, `conflict_count`보다 많을 수 없고, 내 것과 서버 것이 같은 항목은 거부한다. **내용은 보내지 않는다.**
- `PublishConfig`: bundle은 `uploadConfigBundle`이 받는 것과 같은 형식이고 **같은 검사**를 거친다(위 "설정 저장소"의 규칙 id). commit의 부모는 `expected_parent_id`인 revision의 commit이어야 하고, 그 revision이 지금 head여야 한다: 아니면 bundle을 읽지 않고 `parent_mismatch`를 답한다(Worker는 새 head를 받아 다시 만든다). 게시는 주인의 이름으로 기록되고(`createdBy`) 감사 기록에 Worker id가 붙는다. message 하나는 64 KiB까지(Worker는 32 KiB 조각으로 보낸다), bundle 전체는 16 MiB까지. 이미 게시된 commit을 다시 보내면 `parent_mismatch`다(그 commit이 head다). 거부의 `path`는 revision의 경로 규칙이 허락하는 길이(400 byte)까지 그대로 싣는다: Worker가 그 경로로 뺄 파일을 찾는다.
- `ListConfigRevisions`: 주인이 읽을 수 있는 scope(개인, 공용)의 이력이다. Worker는 따르는 동안 이 RPC를 부르지 않는다: `aeos-worker config history`가 부른다.
- `RollbackConfig`: REST의 `rollbackConfig`와 같은 일을 한다(같은 compare-and-swap, 같은 검사, 같은 서버가 만든 commit). **주인의 개인 scope만** 되돌린다: 공용 scope는 주인이 owner·admin이어도 `PermissionDenied`다. Worker는 내용을 보내지 않는다(순번만). revision은 주인의 이름으로 기록되고 감사 기록 `config.rolled_back`에 Worker id가 붙는다. `aeos-worker config rollback --to <순번>`이 부른다: 명령은 `ListConfig`로 head를 읽어 `expected_parent_id`로 보낸다. 그런 순번이 없으면 `NotFound`다.
- 상한: 인증서 하나당 10초에 40번. `FetchConfig`는 인증서 하나에 동시에 하나, gateway 전체에 동시에 넷(넘으면 자리를 기다린다). 호출 하나는 2분(자리를 기다리는 데 2분, 얻은 뒤 다시 2분)을 넘으면 stream이 끊긴다. `PublishConfig`와 `RollbackConfig`는 합쳐서 인증서 하나에 동시에 하나(겹치면 `ResourceExhausted`)다. `PublishConfig`는 bundle을 받는 데 2분, 다 받은 뒤 검사하고 게시하는 데 다시 2분이다. `RollbackConfig`는 모두 2분이다.
- gRPC status:

| status | 뜻 | Worker가 할 일 |
|---|---|---|
| `Unimplemented` | 설정 저장소가 없거나 옛 서버가 `AwaitConfig`를 지원하지 않는다 | 저장소가 없으면 드물게 다시 묻는다. `AwaitConfig`만 없으면 기존 주기로 `ListConfig`를 부른다 |
| `Unauthenticated` | 인증서가 없거나 받아들여지지 않는다 | stream도 같은 이유로 끝난다. 멈춘다 |
| `PermissionDenied` | `scope`가 인증서와 다르다. 또는 주인의 역할로는 설정을 읽지 못한다. `PublishConfig`·`RollbackConfig`: 주인의 개인 scope가 아니다(공용 scope는 주인이 owner·admin이어도) | 다음 주기에 다시. `PublishConfig`의 것은 Worker가 그 변경에 대한 거부(`publish.forbidden`)로 기억한다: 변경이 달라지거나 1시간이 지나야 다시 보낸다 |
| `NotFound` | 그런 scope나 revision이 없다(주인이 볼 수 없는 것도 같다) | 다음 주기에 다시. `PublishConfig`의 것은 `PermissionDenied`와 같이 기억한다. 앞서 보낸 commit에 온 것이면 먼저 같은 변경을 새 commit으로 한 번 더 보낸다: 그 commit이 더는 기다리지 않는다는 뜻일 수 있다 |
| `InvalidArgument` | id나 commit의 형식, 상태의 조합이 틀렸다. `PublishConfig`: `start`가 첫 message가 아니다, bundle이 16 MiB를 넘는다 | 다음 주기에 다시 |
| `Aborted` | `PublishConfig`: bundle이 끝까지 오지 않았다 | 다음 주기에 다시 |
| `ResourceExhausted` | 너무 자주 불렀다. 같은 인증서로 대기·다운로드·게시(rollback 포함) 중 같은 종류의 요청이 겹쳤다. message가 64 KiB를 넘는다 | 다음 주기에 다시. `AwaitConfig`의 것만 다르다: 1초 뒤에 다시 부르고, 연달아 세 번째 거절부터 다음 주기를 기다린다(ADR-034 결정 3: 앞의 대기를 끝낸 직후에는 서버가 자리를 아직 비우지 않았을 수 있다) |
| `Unavailable` | gateway가 지금 읽거나 쓸 수 없다 | 다음 주기에 다시 |

- 표의 "다음 주기에 다시"는 `PublishConfig`가 거듭 실패하면 5분쯤까지다. 그다음 Worker는 점점 드물게, 길어야 5분에 한 번 보낸다. 같은 변경은 같은 commit으로 보낸다([ADR-034](../docs/adr/ADR-034.md) 결정 5의 2026-12-30 글).
- REST `listWorkers`의 Worker마다 `config`(선택)가 붙는다: scope별로 `status`, `appliedRevisionId`·`appliedSeq`, 실패했으면 `failedRevisionId`·`reasonCode`, `driftCount`, `pendingCount`, `conflictCount`, `unsyncedCount`, 충돌이 있으면 `conflicts`(`path`, `baseSha256`, `mineSha256`, `theirsSha256`; 최대 50개), `reportedAt`. Worker가 보고한 것이고, 읽는 사람이 볼 수 있는 scope의 것만 있다(구성원 개인 scope의 충돌 경로는 본인만 본다). 설정 저장소가 없는 서버와 아직 보고하지 않은 Worker에는 이 필드가 없다. 세 count는 0.9.0에서 필수 필드로 더해졌다(응답 필드의 추가).
- 아직 없는 것: head가 바뀌었다는 알림. 이 RPC는 직접 gRPC와 WSS(P1-001C, 아래 "Worker 전송") 모두로 부른다.

## Worker 전송 (P1-001C, [ADR-033](../docs/adr/ADR-033.md) 제안)

| 경로 | 연결을 여는 방법 | 연결 안에서 받는 것 |
|---|---|---|
| 직접 gRPC | 등록한 `host:port`에 TLS 1.3, ALPN `h2` | gRPC over HTTP/2 |
| WSS | 같은 주소에 TLS 1.3, HTTP/1.1 `GET /v1/workers/connect`, RFC 6455 Upgrade, `Sec-WebSocket-Protocol: aeos.worker.grpc.v1` | binary message의 내용을 순서대로 이어 붙인 양방향 byte stream 위의 같은 gRPC over HTTP/2 |

- WSS는 서버에서 기본으로 꺼져 있다(404). `serve --gateway-wss`로 켠다. body·query·Origin 없이 위 subprotocol 하나를 제안한다. 서버가 101로 같은 값을 선택해야 한다. redirect를 따르지 않는다. 압축과 text message는 쓰지 않는다. WSS message 하나는 1 MiB 이하이며(넘으면 1009로 연결이 끝난다. 쓰는 library는 한도 다음 1 byte까지 넘긴 뒤 그다음 읽기에서 끊는다) 경계는 HTTP/2 frame이나 protobuf 경계와 무관하다. 안쪽은 client connection preface와 SETTINGS로 시작한다. TLS를 한 번 더 열지 않는다.
- WSS upgrade 전에 Worker CA로 검증된 client 인증서가 필요하다(없으면 HTTP 401, 유효하지 않으면 TLS 실패). 이 단계에서 거부되면 RPC가 시작되지 않아 client에는 연결 실패로 보인다. RPC의 신원은 이 연결의 TLS peer에서만 얻는다. 서버 확인·발급 기록 확인·폐기·scope 판정은 아래와 같다.
- 두 전송 모두 같은 `WorkerGateway.Connect`와 위 `WorkerConfig` 일곱 RPC를 쓴다. Worker가 보내는 protobuf 한 건은 64 KiB 이하이다. half-close는 HTTP/2 END_STREAM, 완료와 실패는 기존 gRPC status와 trailer로 표현한다. WSS가 끊기면 그 안의 모든 RPC도 끊긴다. 등록 REST는 바깥 HTTPS에서만 받는다. Worker의 등록 요청은 HTTP/1.1 한 번이다.
- 전송을 바꿔도 같은 Worker의 session epoch, update 순번, 갱신 key와 설정 호출 한도를 공유한다. 이전 epoch의 heartbeat와 update ACK·갱신은 기록되지 않는다. 별도 명령도 호출하는 설정 RPC는 각 호출의 인증서와 기존 설정 권한으로 판단한다.
- `--transport auto`(기본)는 직접 gRPC부터 시작한다. Hello의 ACK 전에 `Unavailable` 또는 `DeadlineExceeded`이면 다음 한 번은 WSS다(무응답 30초 포함). WSS 종료 후에는 직접 gRPC부터 다시 시작한다. `config history`와 `config rollback`은 첫 읽기인 `ListConfig`에만 이 규칙을 적용한다. `grpc`와 `wss`는 선택한 전송만 쓴다.

## Worker gateway와 stream (ADR-013)
- gateway는 REST API와 다른 listener다(`serve --gateway-addr`). TLS 1.3에서 `enrollWorker`(`POST /v1/workers/enroll`)와 위 두 전송의 `engineering.worker.v1.WorkerGateway/Connect`, `engineering.worker.v1.WorkerConfig`를 받는다. 나머지 REST path는 404다.
- Worker는 서버를 먼저 확인한다. 등록할 때 `serverFingerprint`를 받았으면 그 fingerprint의 인증서만 받아들이고(어떤 CA가 보증해도 다른 인증서는 거부), 받지 않았으면 system의 root로 이름을 검증한다. 확인에 실패하면 code도 인증서도 보내지 않는다. 예외(P1-001D, ADR-031 제안): 그 인증서로 확인한 연결에서 gateway가 다음 인증서의 pin을 알렸으면 Worker는 그것도 받아들인다(아래 "gateway pin").
- `Connect`는 client 인증서가 있어야 한다. 인증서는 stream을 열 때와 heartbeat마다 다시 판정한다.
- 첫 message는 `Hello`이고 10초 안에 와야 한다. 모든 message의 `scope`는 인증서의 tenant·Worker와 같아야 하고, `seq`는 1 이상에서 시작해 늘기만 한다. gateway는 `Hello`와 모든 `Heartbeat`에 `Ack`로 답한다.
- Worker는 15초마다 heartbeat를 보낸다. gateway는 60초 동안 heartbeat가 없으면 stream을 닫는다. 단 gateway의 write가 받지 않는 Worker에 묶여 있으면 그 write의 deadline(lease 둘, 120초)에서 끊는다(아래, P1-001D). Worker는 heartbeat 두 번(30초) 동안 답이 없으면 연결이 죽은 것으로 보고 다시 접속한다. 답으로 치는 것은 Worker가 보낸 `Hello`나 `Heartbeat` 가운데 아직 답을 받지 않은 것의 `Ack`뿐이다: 같은 `Ack`가 다시 오거나 보내지 않은 seq의 `Ack`, 그리고 Worker가 update에 보낸 `Ack`의 seq에 온 `Ack`는 살아 있음으로도 진전으로도 치지 않는다(P1-001D, ADR-031 결정 7).
- 한 Worker의 stream은 하나다. 새 stream이 열리면 이전 stream은 다음 heartbeat에서, 그 전에 update 교환(Worker의 update `Ack`, 갱신 요청)을 하면 그때 `Aborted`로 끝난다(P1-001D). 단 인증서의 판정이 먼저다: 새 stream이 갱신 인증서로 열려 이전 stream의 인증서를 폐기했으면(활성화) 이전 stream은 `Unauthenticated`로 끝날 수 있다. Worker는 `Aborted`면 다시 접속하고 `Unauthenticated`면 멈춘다.
- 갱신으로 발급된 인증서로 연 stream은 gateway가 `Hello`에 `Ack`하기 전에 그것이 갱신한 인증서를 폐기한다(`resume_updates`와 상관없이). 폐기는 그 갱신 관계(`worker_certificates.renewed_from`)가 남아 있을 때만이다: migration 00012를 값이 있는 채로 되돌렸다가 다시 올리면 그 관계가 지워져, 그 갱신으로 열어도 부모는 폐기되지 않는다(ADR-031 한계 15, `docs/runbooks/WORKER_RENEWAL.md`). 그것이 실패하면 `Ack` 없이 아래 status로 끝난다.
- gateway는 Worker가 받지 않는 write를 lease 둘까지 기다린다. 넘으면 HTTP/2 stream을 reset한다(Worker에게는 `Internal`이나 `Canceled`로 보일 수 있다: 다시 접속).
- stream이 끝날 때의 gRPC status:

| status | 뜻 | Worker가 할 일 |
|---|---|---|
| `Unauthenticated` | client 인증서가 없거나 받아들여지지 않는다(폐기, 만료, 소유자가 tenant를 떠남). 이유는 응답에 없고 서버 log에 있다 | 멈춘다. 다시 등록해야 한다 |
| `PermissionDenied` | `scope`가 인증서와 다르다 | 멈춘다 |
| `FailedPrecondition` | `Hello.protocol_version`을 gateway가 지원하지 않는다 | 멈춘다. build를 맞춘다 |
| `InvalidArgument` | 순서나 형식이 틀렸다(첫 message가 `Hello`가 아님, `seq`가 늘지 않음, `Result`처럼 아직 없는 것) | 멈춘다 |
| `DeadlineExceeded` | `Hello`나 heartbeat가 제때 오지 않았다 | 다시 접속 |
| `ResourceExhausted` | message가 64 KiB를 넘거나, heartbeat가 앞의 것에서 5초도 안 되어 왔다 | 다시 접속 |
| `Aborted` | 같은 Worker의 새 stream이 이 stream을 대신했거나 이 stream이 이미 닫혔다 | 다시 접속(같은 key로 두 process가 돌고 있는지 확인) |
| `Unavailable` | gateway가 지금 기록을 읽거나 쓸 수 없다 | 다시 접속 |
| `OutOfRange` | Worker가 ack한 update를 registry가 만든 적이 없다(DB 복원 등) | 마지막으로 지킨 update를 0으로 되돌리고 다시 접속 |

- 재접속 간격은 1초에서 시작해 두 배씩 60초까지 늘고(±20%), stream이 한 번 받아들여지면 처음으로 돌아간다. 예외(P1-001D, ADR-031 결정 11): 갱신된 인증서를 지켰을 때, 믿는 gateway 인증서가 바뀌었을 때, 다른 명령이 `worker.json`을 바꾼 것을 알았을 때 Worker는 기다리지 않고 바로 다시 붙는다. 그런 stream이 진전(보낸 heartbeat의 답, 새 update) 없이 잇달아 넷째로 끝나면 그때부터는 위의 간격을 따른다.
- **durable update와 replay (P1-001D, ADR-031)**: `Hello.resume_updates`가 참인 Worker에게만 보낸다. `ControlUpdate.seq`는 Worker마다 stream을 넘어 세고 늘기만 하지만 **건너뛸 수 있다**(새 갱신이 쓰이지 않은 앞선 갱신을 대신하면 그것은 오지 않는다). gateway는 stream을 열 때 `Hello.last_control_seq` 다음의 update를 seq 순서로 보내고, Worker는 update를 지킨 뒤(`worker.json`에 한 번에) 그 seq를 `Ack`로 답한다. 뒤의 seq를 ack하면 그 앞의 것도 지킨 것이다. ack되지 않은 update는 그것이 아직 남아 있으면 다음 stream에서 다시 온다(at-least-once. ack 없이도 지워지는 것은 둘이다: 그 갱신 인증서로 stream이 열려 활성화되었을 때와, 새 갱신 요청이 쓰이지 않은 그 갱신을 대신했을 때. Worker는 지킨 seq와 그보다 작은 seq를 거른다). 한 stream에서 같은 update는 한 번만 보낸다(registry가 같은 update를 다시 돌려주어도 gateway는 이 stream에서 이미 보낸 seq를 다시 보내지 않는다). 이 stream이 보냈고 아직 ack되지 않은 seq가 아닌 `Ack`는 `InvalidArgument`로 끝난다. 이 ack 규칙은 `resume_updates`인 stream에만 있다: 그렇지 않은 stream의 Worker `Ack`는 예전처럼 무시한다. Worker는 Hello의 seq를 가리키는 `Ack`를 받아야 stream이 열린 것으로 본다.
- **인증서 갱신**: 인증서 유효 기간의 마지막 1/3에 Worker가 새 key를 만들어 `Heartbeat.renewal_csr`로 요청한다. private key는 Worker를 떠나지 않는다. 갱신된 인증서는 `RenewedCertificate` update로 오고, Worker는 그것으로 다음 stream을 바로 연다. 그 stream이 열릴 때(`Hello`의 `Ack` 전에) 옛 인증서가 폐기되고(갱신 관계가 남아 있을 때. 위), Worker는 그 `Ack`를 받은 뒤에 옛 key를 지운다. Worker는 받은 인증서를 그것을 낳은 요청의 key로만 다룬다: 지금 기다리는 key의 것이 아니면 지나간 요청의 답이라 ack하고 버린다. 기다리는 key의 것이지만 쓰지 않을 인증서(다른 Worker·더 일찍 끝남)와 그 key를 잃었을 때(없음·손상)도 ack하고, 다음 요청은 새 key로 한다. 같은 key에는 인증서가 한 번만 나오고, 그 update가 기다리는 동안 같은 key로 다시 물으면 발급 없이 같은 update가 registry에서 온다. 인증서를 이미 받았고 그것을 나르는 update가 없는 key로 물으면, gateway는 그 heartbeat의 `Ack`에 `renewal_key_spent`를 켠다(그 요청이 만든 update를 먼저 보내고 답한다). Worker는 그 답이 그 key의 요청을 실은 heartbeat의 것이고 그 key를 아직 기다릴 때만 그 key를 버린다. Worker의 갱신 요청은 한 번에 하나만 나가 있다: 요청을 실은 heartbeat의 답(또는 그 뒤 heartbeat의 답. gateway는 heartbeat에 순서대로 답한다)이 오기 전에는 다음 heartbeat에 요청을 싣지 않고, 같은 seq의 답이 다시 와도 처음 것만 받는다. 나가 있는 요청은 stream과 함께 사라진다(ADR-031 결정 3). 지나갈 수 있는 거절(권한, CA 수명, 창 밖)은 말하지 않는다.
- **gateway pin**: gateway가 스스로 만든 인증서(pin 방식)이면 `resume_updates`인 stream마다 `Hello`의 `Ack` 바로 뒤에 `ControlEnvelope.gateway_pins`(`GatewayPins{current, next}`)를 보낸다. 값은 gateway가 읽어 들인 인증서의 것이고 DB에서 오지 않는다. ack하지 않는다(놓치면 다음 stream에서 다시 온다). pin을 가진 Worker는 그 stream의 연결이 handshake에서 받은 인증서가 `current`일 때만 `next`를 함께 믿고(빈 `next`는 준비를 거둔 것이다), `next`의 인증서로 연 stream이 받아들여지면 그것을 pin으로 삼는다. 믿는 것이 바뀌면 Worker는 그 stream과 그 channel(설정 RPC도 쓰는 것)을 닫고 새 channel로 다시 붙는다. system root로 확인하는 Worker는 무시한다.
- `Assign`·`Result`·`Cancel`은 P3이다.
- (2026-12-24의 주, [ADR-039](../docs/adr/ADR-039.md) 결정 3) 위 문장은 그대로다: Orchestrator가 Worker를 골라 배정하는 message(`Assignment`·`Result`·`Cancel`과 그 lease epoch)는 P3이고 초안으로 남는다. **P2로 오는 것**은 이름으로 지정한 Worker 위의 단일 run을 위한 message(시작, 취소, 상태 보고, event 묶음, 장비의 inventory 보고)다. 기존 message와 field를 바꾸지 않고 더하며(아래 "버전과 호환성 규칙"), 이름과 field는 P2-001이 고정한다. lease·fencing·checkpoint·reconciliation·재할당·복구는 P3에 남는다. P2의 시작 message는 보내기 전의 두 통제(직전의 인증서 상태 재확인, key 보호가 약하거나 확인되지 않은 Worker에 높은 위험의 run을 보내지 않는 것: ADR-013 결정 6·한계 3)를 지난 뒤에만 나간다. 계약의 뜻은 [Runtime 명세](../docs/specifications/RUNTIME.md) "P2와 P3의 경계"에 있다.

## Event stream (ADR-019)
- `GET /v1/events`(`streamEvents`)는 세션의 tenant에서 일어난 일을 server-sent events로 보낸다. 읽기만 한다. tenant나 사람을 고르는 parameter가 없다(계약 테스트).
- message는 네 가지다. `event:` 필드가 없는 것이 event 하나이고 `data`는 envelope(`events/event.schema.json`)이다. 이름 붙은 것은 stream 자신의 신호다: `ready`(`{"resumed": bool}`), `resync`(`{"reason": "gap" | "scope" | "unknown"}`), `keepalive`(`{}`, 보낼 것이 없는 동안 15초쯤마다: 읽기나 세션 확인이 느리면 더 늦다). client는 모르는 이름과 모르는 reason을 무시한다.
- **자리**: 모든 message의 `id`는 `<tenant id>:<epoch>:<순번>`이다(event가 한 번도 없던 tenant의 자리는 순번 0이다). epoch는 번호 매김 한 벌의 이름이고(서버의 database에 하나), 번호가 다시 시작되면 달라진다. database를 복구한 뒤에는 운영자가 새로 매긴다(저절로 달라지지 않는다: `docs/runbooks/RECOVERY.md`). client는 뜻을 모르는 문자열로 다루고, 다시 붙을 때 받은 그대로 `Last-Event-ID`로 보낸다(브라우저의 EventSource가 스스로 한다). `keepalive`의 `id`는 이 client에게 보낼 것이 아닌 event를 지나 자리를 옮긴다.
- **재생**: `Last-Event-ID`가 이 tenant의 것이고 서버가 아직 가진 범위 안이면 `ready`(`resumed: true`) 뒤에 그 다음 event부터 온다. 없으면 지금부터다(`resumed: false`): 과거는 오지 않는다.
- **`resync`**: 재생할 수 없으면 event 대신 `resync`가 온다. 다른 tenant의 자리(`scope`: tenant를 옮긴 뒤), 서버가 쓰는 표기가 아니거나 지금 stream의 것이 아니거나 아직 오지 않은 자리(`unknown`), 서버가 이미 버린 자리(`gap`). client는 상태를 API로 다시 읽고 이 message의 `id`부터 이어 간다. 자리에 적힌 tenant는 무엇을 읽을지 정하지 않는다. `resync`는 읽는 도중에도 올 수 있다(뒤처진 reader, 열려 있는 동안 새로 매겨진 stream).
- 서버는 tenant마다 최근 1000개를 둔다.
- **누가 받는가**: 모든 구성원에게 가는 것(공용 scope의 게시), 한 사람에게만 가는 것(자기 개인 scope의 일), 그 사람과 owner·admin에게 가는 것(Worker의 일). API가 보여 주는 것과 같은 범위다. 받지 못하는 event 때문에 `sequence`에 빈 곳이 보인다: client는 번호가 이어지는지 검사하지 않는다.
- **세션**: 열린 stream은 세션을 쓰는 것으로 치지 않는다(idle timeout을 미루지 않는다). 세션이 끝나거나 다른 tenant로 옮기면 서버가 stream을 닫는다(밀린 것을 받는 중이어도: 세션을 마지막으로 확인한 지 15초가 넘으면 다시 확인하기 전에는 보내기 시작하지 않는다. 이미 보내기 시작한 것은 10초 안에 끝난다. 첫 message도 같다: 여는 데 15초 넘게 걸린 요청은 세션을 다시 확인한 뒤에 시작하고, 끝났으면 401이다). 다시 붙은 요청이 401이면 로그인이 필요하다.
- 한 사람이 열 수 있는 stream은 8개다. 넘으면 429 `too_many_streams`와 `Retry-After`. **브라우저의 EventSource는 거절(401, 429)을 받으면 스스로 다시 붙지 않는다**: client가 `Retry-After` 뒤에 새로 연다.
- event의 `data`는 id와 수만 싣는다. 경로·이름·내용·비밀값은 없다. type마다 `data`에 늘 있는 필드는 schema의 `allOf`에 있다. `config.apply_failed`는 왜 실패했는지를 싣지 않는다: `listWorkers`의 `config.reasonCode`를 읽는다.
- event는 알림이다. 놓쳐도 상태는 API에 있다. Worker가 붙어 있는지는 event가 아니라 `Worker.connected`가 답한다: gateway가 죽으면 `worker.disconnected`는 오지 않고, 폐기는 `worker.revoked`만 낸다.
- gateway에서 생긴 event(Worker의 접속·끊김·보고)의 `traceId`는 지금 빈 문자열이다.

## Idempotency-Key (ADR-012)
- 범위는 tenant, actor, method, path다. 값은 16–128자의 공백 없는 ASCII. 없거나 형식이 틀리면 400.
- 같은 key와 같은 body를 다시 보내면 처음 결과를 그대로 돌려주고 응답 header `Idempotency-Replayed: true`를 붙인다. 같은 key에 다른 body는 409 `idempotency_key_reused`다. body는 byte 단위로 비교한다: 같은 내용이라도 필드 순서가 다르면 다른 body다.
- 성공한 요청만 기록한다. 실패한 요청은 기록이 남지 않으므로 같은 key로 고쳐서 다시 보낼 수 있다.
- 기록은 24시간 보관한다. 그 뒤에는 같은 key가 새 요청이다.
- 역할 확인이 재전송보다 먼저다. 역할을 잃은 뒤 같은 key로 다시 보내면 처음 결과가 아니라 403이다.

## 버전과 호환성 규칙
- **REST**: major는 URL에 둔다. 구현된 operation은 같은 major 안에서 추가만 한다: 새 endpoint, 요청의 새 optional 필드, 응답의 새 필드. 필드 삭제·이름 변경·타입 변경, 요청의 새 필수 필드, 요청 enum 값 삭제는 금지이고 `/v2`로 간다. client는 응답의 모르는 필드와 모르는 enum 값을 무시한다. 아직 구현되지 않은 operation은 초안이며 ADR과 PR 검토를 거쳐 바꿀 수 있다.
- **Worker stream**: `engineering.worker.v1` 안에서 필드 번호·타입·이름은 바꾸지 않는다. 필드는 추가만 하고, 지우면 번호와 이름을 `reserved`로 남긴다. 서버는 `Hello.protocol_version`이 지원 범위 밖이면 stream을 닫는다. 깨는 변경은 `v2` package로 한다.
- **Event**: envelope은 닫혀 있다(`additionalProperties: false`). envelope 필드를 바꾸려면 `schemaVersion`을 올린다. 같은 major에서는 `data` 안의 optional 필드 추가와 `type` enum의 값 추가만 한다(consumer는 모르는 type을 무시한다). 서버가 내는 type은 `data`에 늘 있는 필드를 schema의 `allOf`에 적는다: 그 필드를 빼거나 타입을 바꾸는 것은 major 변경이다. consumer는 `data`의 모르는 필드를 무시하고, 지원하지 않는 major는 dead-letter로 보내고 알린다.

## 원칙
OpenAPI/Protobuf/JSON Schema는 작동 서버가 아니다. OpenAPI YAML 파일은 JSON 문법(YAML subset). 모든 오류는 code/message/traceId/retryable, 409 version/idempotency conflict, 429 budget/rate, 403 policy, 422 unsupported. Mutation idempotency key는 tenant/actor/method/path + body digest scope; 동일 key 다른 body는 409; result retained TTL. SSE Last-Event-ID scope-validated, gap returns resync instruction. Protobuf sequence persisted per authenticated worker stream identity; ack/replay bounded, deadline is server lease. Internal run spec fetch requires scoped artifact ref/hash and lease; no raw command or secret embedded. 
계약 초안의 generic List 및 Decision response payload는 P0 task에서 typed schema/필드 validation으로 확장해야 한다. WS terminal attach contract 별도 spec/approval required. Event per-type schema and migration compatibility는 publisher 도입 전에 정의; consumers ignore unknown optional fields, unsupported major dead-letter + alert.
