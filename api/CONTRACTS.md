# 계약
세 계약은 P0-004에서 lint·compile·규칙 테스트를 통과하도록 구체화했다([ADR-007](../docs/adr/ADR-007.md)). 서버가 구현한 것은 REST의 `auth` tag operation 4개뿐이다(P1-005A, [ADR-010](../docs/adr/ADR-010.md)). 나머지 REST operation과 Worker stream, event는 초안이다.

| 계약 | 파일 | 버전 표지 |
|---|---|---|
| REST API | `openapi/openapi.yaml` | path의 `/v1`, `info.version` (지금 0.3.0) |
| Worker stream | `protobuf/engineering/worker/v1/worker.proto` | package `engineering.worker.v1`, `Hello.protocol_version` |
| Event envelope | `events/event.schema.json` | `schemaVersion` (지금 1) |

## 검증
`make contract-check`가 buf format·lint·build, vacuum lint, `api/contract_test.go`를 실행한다. `make contract-breaking`은 Worker protocol을 base branch와 비교한다(CI는 pull request에서 실행).

구현과 계약의 일치는 `internal/controlplane/contract_test.go`가 본다(`make test`에 포함). 서버가 보낸 응답을 계약의 schema로 검증하고, 계약이 `auth` tag로 표시한 operation은 서버가 응답하며 나머지 초안 operation은 서버에 없다는 것(세션이 있어도 404)을 확인한다. REST 계약의 이전 버전과의 호환성 자동 검사는 아직 없다.

## 인증 (ADR-010)
- REST API는 세션 cookie로만 인증한다. bearer token은 없다. cookie는 `__Host-aeos_session`(HttpOnly, Secure, SameSite=Lax)이고 값은 응답 body에 나오지 않는다. loopback의 평문 HTTP에서만 이름이 `aeos_session`이고 Secure가 빠진다.
- 익명 operation은 세션을 얻는 두 개뿐이다: `redeemSetupCode`, `signIn`. 계약 테스트가 이 목록을 고정한다.
- 다른 origin에서 온 상태 변경 요청은 403 `cross_origin_rejected`로 거부한다. 웹은 API와 같은 origin에서 불러야 한다.
- `Idempotency-Key` 규칙은 tenant resource를 바꾸는 operation에 적용한다. 세션 자체를 다루는 `redeemSetupCode`, `signIn`, `signOut`은 예외다.
- credential로 보이는 필드는 두 요청 schema(`LocalSetup`, `LocalLogin`)에만 있을 수 있고 `writeOnly`다. 응답과 다른 schema는 이 둘을 참조할 수 없다.

## 버전과 호환성 규칙
- **REST**: major는 URL에 둔다. 구현된 operation은 같은 major 안에서 추가만 한다: 새 endpoint, 요청의 새 optional 필드, 응답의 새 필드. 필드 삭제·이름 변경·타입 변경, 요청의 새 필수 필드, 요청 enum 값 삭제는 금지이고 `/v2`로 간다. client는 응답의 모르는 필드와 모르는 enum 값을 무시한다. 아직 구현되지 않은 operation은 초안이며 ADR과 PR 검토를 거쳐 바꿀 수 있다.
- **Worker stream**: `engineering.worker.v1` 안에서 필드 번호·타입·이름은 바꾸지 않는다. 필드는 추가만 하고, 지우면 번호와 이름을 `reserved`로 남긴다. 서버는 `Hello.protocol_version`이 지원 범위 밖이면 stream을 닫는다. 깨는 변경은 `v2` package로 한다.
- **Event**: envelope은 닫혀 있다(`additionalProperties: false`). envelope 필드를 바꾸려면 `schemaVersion`을 올린다. 같은 major에서는 `data` 안의 optional 필드 추가만 한다. consumer는 `data`의 모르는 필드를 무시하고, 지원하지 않는 major는 dead-letter로 보내고 알린다.

## 원칙
OpenAPI/Protobuf/JSON Schema는 작동 서버가 아니다. OpenAPI YAML 파일은 JSON 문법(YAML subset). 모든 오류는 code/message/traceId/retryable, 409 version/idempotency conflict, 429 budget/rate, 403 policy, 422 unsupported. Mutation idempotency key는 tenant/actor/method/path + body digest scope; 동일 key 다른 body는 409; result retained TTL. SSE Last-Event-ID scope-validated, gap returns resync instruction. Protobuf sequence persisted per authenticated worker stream identity; ack/replay bounded, deadline is server lease. Internal run spec fetch requires scoped artifact ref/hash and lease; no raw command or secret embedded. 
계약 초안의 generic List 및 Decision response payload는 P0 task에서 typed schema/필드 validation으로 확장해야 한다. WS terminal attach contract 별도 spec/approval required. Event per-type schema and migration compatibility는 publisher 도입 전에 정의; consumers ignore unknown optional fields, unsupported major dead-letter + alert.
