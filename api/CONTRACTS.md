# 계약
세 계약은 P0-004에서 lint·compile·규칙 테스트를 통과하도록 구체화했다([ADR-007](../docs/adr/ADR-007.md)). 이 계약을 구현한 서버는 아직 없다.

| 계약 | 파일 | 버전 표지 |
|---|---|---|
| REST API | `openapi/openapi.yaml` | path의 `/v1`, `info.version` (지금 0.2.0) |
| Worker stream | `protobuf/engineering/worker/v1/worker.proto` | package `engineering.worker.v1`, `Hello.protocol_version` |
| Event envelope | `events/event.schema.json` | `schemaVersion` (지금 1) |

## 검증
`make contract-check`가 buf format·lint·build, vacuum lint, `api/contract_test.go`를 실행한다. `make contract-breaking`은 Worker protocol을 base branch와 비교한다(CI는 pull request에서 실행).

## 버전과 호환성 규칙
- **REST**: major는 URL에 둔다. 구현된 operation은 같은 major 안에서 추가만 한다: 새 endpoint, 요청의 새 optional 필드, 응답의 새 필드. 필드 삭제·이름 변경·타입 변경, 요청의 새 필수 필드, 요청 enum 값 삭제는 금지이고 `/v2`로 간다. client는 응답의 모르는 필드와 모르는 enum 값을 무시한다. 아직 구현되지 않은 operation은 초안이며 ADR과 PR 검토를 거쳐 바꿀 수 있다.
- **Worker stream**: `engineering.worker.v1` 안에서 필드 번호·타입·이름은 바꾸지 않는다. 필드는 추가만 하고, 지우면 번호와 이름을 `reserved`로 남긴다. 서버는 `Hello.protocol_version`이 지원 범위 밖이면 stream을 닫는다. 깨는 변경은 `v2` package로 한다.
- **Event**: envelope은 닫혀 있다(`additionalProperties: false`). envelope 필드를 바꾸려면 `schemaVersion`을 올린다. 같은 major에서는 `data` 안의 optional 필드 추가만 한다. consumer는 `data`의 모르는 필드를 무시하고, 지원하지 않는 major는 dead-letter로 보내고 알린다.

## 원칙
OpenAPI/Protobuf/JSON Schema는 작동 서버가 아니다. OpenAPI YAML 파일은 JSON 문법(YAML subset). 모든 오류는 code/message/traceId/retryable, 409 version/idempotency conflict, 429 budget/rate, 403 policy, 422 unsupported. Mutation idempotency key는 tenant/actor/method/path + body digest scope; 동일 key 다른 body는 409; result retained TTL. SSE Last-Event-ID scope-validated, gap returns resync instruction. Protobuf sequence persisted per authenticated worker stream identity; ack/replay bounded, deadline is server lease. Internal run spec fetch requires scoped artifact ref/hash and lease; no raw command or secret embedded. 
계약 초안의 generic List 및 Decision response payload는 P0 task에서 typed schema/필드 validation으로 확장해야 한다. WS terminal attach contract 별도 spec/approval required. Event per-type schema and migration compatibility는 publisher 도입 전에 정의; consumers ignore unknown optional fields, unsupported major dead-letter + alert.
