# AI Runtime / 인증 / Plugin
## 지원 매트릭스 (공식 자료 검증; 실제 계정 검증 전 disabled)
| Provider | Interactive | 비대화형/무인 | Credential |
|---|---|---|---|
| Claude Code | 사용자가 원형 CLI에 직접 로그인; 허용된 native surface | -p 기본 off. 제품/서비스 자동화는 공식 Agent SDK/API key 또는 지원 cloud credential. 구독 기반 무인 호출은 별도 허용 확인 전 금지 | native local OAuth; API key ref 선택 |
| Codex | 공식 CLI/공식 App Server (버전 계약 테스트) | 문서화된 SDK/exec; 계정별 정책·scope 확인 후 enable, 배포형 automation API identity 우선 | ChatGPT sign-in 또는 API key |
| Gemini CLI | 공식 CLI Google sign-in/API key/지원 Vertex auth | 공식 headless 경로, 계정 및 서비스 조건 확인; 독자 제품 호출은 승인된 Gemini API/Vertex | native Google login/API key ref |
| Other commercial | plugin opt-in | 공식 지원 및 이용조건 확인 | 선언된 공식 auth |
Claude Code OAuth를 자체 로그인 버튼/토큰 중계로 구현하지 않는다. Gemini Code Assist 등 내부 서비스에 CLI OAuth token으로 직접 접근하지 않는다. PTY를 무인 호출 우회로 사용하지 않는다. CLI 실행 및 로그인 흐름은 원본 그대로 유지. 유료 전환은 명시적 profile/예산 승인.
## 계약
RuntimeDescriptor: providerID/runtimeID/version/protocolVersion; authKinds; surfaces(interactive/automation); models[{id,effortValues,contextLimit,toolCapabilities,discoveredAt,source}]; quotaVisibility; cancellation/resume/sandbox capabilities; policyStatus; dataRegion.
AuthenticationProfile: tenantID, ownerID, mode, workerBinding, credentialRef (vault path 또는 local login status ref), state(unknown/valid/expired/revoked), permittedSurfaces, costCenter, lastCheckedAt. native secret 자체는 API에 없다. CLI 환경에 API key는 실행 시 process scope inject, stdout/env dump 금지. 파일 저장 금지.
Adapter interface conceptual:
```go
type Adapter interface {
 Probe(ctx context.Context, scope Scope) (CapabilitySnapshot, error)
 Validate(ctx context.Context, req RunSpec) (Eligibility, error)
 Start(ctx context.Context, req RunSpec, sink EventSink) (RunHandle, error)
 Cancel(ctx context.Context, runID string) error
 Status(ctx context.Context, runID string) (RunStatus, error)
}
```
Resume optional feature; native session ID는 해당 worker/auth에서만 참조. 외부 provider에 직접 모델/effort 매핑할 때 지원값이 없으면 unknown/unsupported, 명시적 대안 및 재승인. 정형 결과는 app-server/SDK event schema version pin; PTY output는 표시용만, 성공/품질 판정 근거는 exit/artifacts/tests. 모델·quota·가격의 공식 목록이 없는 경우 추정값을 source와 함께 저장하고 만료시키며 추정만으로 비용 승인하지 않는다.
## 확장 정책
Plugin manifest: id/version/signature/digest/protocol/capabilities/permissions/dependencies/license/source/supported OS. Go interface for core; subprocess gRPC plugin / container for external; WASM optional. install→quarantine→scan→signature→contract test→approve→activate; revoke/rollback; 미승인 외부 tool 설치 금지. MCP stdio process local, HTTP OAuth resource-bound, tool schema/payload untrusted, tool list change reapprove. Worker's identity/token을 MCP 서버에 pass-through 하지 않는다. JSON-RPC method allowlist, tool output prompt injection treat as data.
수용: fake adapters 테스트, 실제 CLI version/auth/cancel/approval smoke를 사용자가 별도 실행; 기능 미지원은 blocked. secret 누출, unsupported effort, 미승인 plugin, 유료 fallback 거부. (2026-12-24의 주, [ADR-040](../adr/ADR-040.md) 결정 8: fake adapter 테스트는 CI가 도는 OS마다 본다. 실제 CLI smoke는 가진 장비(macOS arm64 두 대)에서 하는 것이 필수 기준으로 남는다. Windows와 Linux 실장비에서의 실제 로그인 smoke는 장비가 생기면 하는 검증이고 Phase gate를 막지 않는다.)

## 모델 및 추론 강도 discovery 구현 절차
- Codex App Server: 설치된 공식 버전의 protocol schema로 negotiate하고 문서화된 model/list에서 account별 defaultReasoningEffort와 supportedReasoningEfforts를 capability로 보존. model/list 미지원 버전은 manual verified manifest, 만료 시 unknown. CI/automation은 공식 SDK 또는 exec 경로 정책을 따로 검증.
- Claude Code: 공식 model-config 문서의 alias/full ID 및 지원 effort/조직 제한을 해당 로그인 컨텍스트에서 확인. alias resolution이 확정되지 않으면 requested alias와 resolved model unknown을 구분. native substitution/fallback 시 실제 모델 확인 가능 범위 기록. 무단 유료/지원 미확인 automation 전환 금지.
- Gemini CLI: 공식 model selection (지원되는 /model 및 --model), subagent 모델 제어 범위가 다름. CLI effort control이 없는 버전/모델은 unsupported 표시, 공식 API의 thinking configuration과 CLI를 같은 mapping으로 가정하지 않는다.
- Provider adapter tests: registered test capability medium/high 선택, requested max unsupported → blocked 또는 사용자 승인 default, stale capabilities → probe/blocked, actual model differs → trace discrepancy and policy check.

## Command Center 계약 (2026-12-24, [ADR-039](../adr/ADR-039.md)·[ADR-040](../adr/ADR-040.md))
위의 문장은 그대로다. 이 절은 그것을 구체화한 것이고, 여기 적힌 것은 **명세 수준의 계약**이다: code와 계약 파일(OpenAPI, proto)로 고정하는 것은 P2-001이다. 근거와 대안은 ADR-039.

### Capability 열다섯: 필수 interface와 선택 capability
다섯 method(`Probe`, `Validate`, `Start`, `Cancel`, `Status`)의 signature는 바꾸지 않는다.

| Capability | 계약에서의 자리 | 구분 |
|---|---|---|
| Probe, Validate, Start, Cancel, Status | 같은 이름의 method | 필수 |
| Read Capabilities | `Probe`가 돌려주는 `CapabilitySnapshot` | 필수(Probe에 딸려 있다) |
| Health Check | 가벼운 범위의 `Probe`(설치·version·실행 가능 여부만) | 필수(Probe의 한 꼴) |
| Stream Events | `Start`가 받는 `EventSink` | 통로는 필수. event 종류마다의 지원은 snapshot에 선언 |
| Collect Result | `Status`가 돌려주는 `RunStatus`의 종료와 결과 | 종료 상태는 필수. 정형 결과와 산출물 목록은 선언 |
| Discover | adapter의 method가 아니다. registry가 장비 범위로 등록된 adapter마다 가벼운 `Probe`를 부른다 | registry의 기능 |
| Resume | 선택 capability(`RunSpec`의 "이어서 시작") | 선택 |
| Read Usage | 선택 capability(사용량 event와 `RunStatus`의 사용량) | 선택 |
| List Sessions | 선택 capability(provider의 **공식** 목록 수단) | 선택. 확인 전에는 UNVERIFIED. 조회 전용이다 |
| Attach | 선택 capability | 선택. 계약은 별도 명세와 승인(`api/CONTRACTS.md`) |
| Send Input | 선택 capability | 선택. 사람의 행위로만(동의·scope·TTL). **사람 없는 입력은 DISABLED_BY_POLICY다**: 소유자가 그 provider에 대해 ADR-020 C2에 답하기 전에는 켜지 않는다(아래 "허용의 규칙") |

선택 capability는 다섯 method와 따로 떨어진 작은 interface로 두고 adapter는 가진 것만 구현한다. **구현이 있어도 아래 "허용의 규칙"이 허용하지 않으면 부르지 않는다.** 새 provider는 adapter와 그 선언을 더하는 것으로 들어오고 core를 고치지 않는다(AT-022).

### 지원 상태 다섯
capability마다, provider × OS·architecture × CLI version마다 **정확히 하나**를 갖는다. 위에서부터 먼저 맞는 것이 값이다.

| 값 | 뜻 | 실행 |
|---|---|---|
| DISABLED_BY_POLICY | provider가 지원하든 아니든 AEOS의 정책이 껐다(예: Claude Code의 `-p`는 기본 off, 실행 파일의 배포, **사람 없는 실행과 사람 없는 입력**, Discovered 세션의 제어). 그 정책을 푸는 것은 소유자의 결정이고 제품 안의 승인으로 풀리지 않는다 | 막는다 |
| UNSUPPORTED | 그 provider·surface·OS가 지원하지 않는다는 것을 공식 자료나 probe로 확인했다 | 막는다 |
| UNVERIFIED | 지원하는지 확인하지 못했다(공식 자료를 대어 보지 않았거나, 그 OS·version에서 probe하지 않았거나, 확인이 만료됐다) | 막는다 |
| APPROVAL_REQUIRED | 지원하고 확인했고 정책이 그 surface를 막지 않으나, 쓸 때마다 그 동작에 대한 제품 안의 승인이 기록되어 있어야 한다(예: 유료 profile로의 전환과 예산, 다시 승인이 필요한 대안 model·effort). 자동으로 넘어가는 전환은 없다: 사람이 그 전환을 승인한 기록이 있어야 한다 | 그 동작의 승인 기록이 있을 때만 |
| SUPPORTED | 지원하고, 그 조합에서 확인했고, 정책이 허락한다 | 한다 |

- 기존 낱말과의 대응: `unknown`·"확인하지 못함" = UNVERIFIED. `unsupported`·"지원하지 않음" = UNSUPPORTED. "지원(확인함)" = SUPPORTED. "-p 기본 off"와 `policyStatus`가 막는 경우 = DISABLED_BY_POLICY. "명시적 profile/예산 승인"·"재승인" = APPROVAL_REQUIRED. `policyStatus`는 provider 전체에 대한 값으로 남고 그 값 목록은 P2-001이 이 다섯에서 정한다. AuthenticationProfile의 `state`(unknown/valid/expired/revoked)는 인증의 상태여서 다른 축이다.
- 값에는 근거(공식 자료의 위치나 probe)와 확인한 때를 함께 둔다. 한 OS에서의 확인은 다른 OS의 확인이 아니다.
- **허용의 규칙은 하나다.** `Validate`는 요청이 필요로 하는 capability마다 이 값을 본다. 허용하는 것은 둘뿐이다: (1) SUPPORTED, (2) APPROVAL_REQUIRED이고 **그 capability가 요구하는 승인이 그 동작에 대해 기록되어 있는 것**. 그 밖(DISABLED_BY_POLICY, UNSUPPORTED, UNVERIFIED, 승인 기록이 없는 APPROVAL_REQUIRED)은 이유와 함께 거절한다("기능 미지원은 blocked"). adapter의 선택 capability를 부르는 쪽도 같은 규칙을 쓴다.
- **승인은 두 가지이고 서로 대신하지 못한다.**
  - **소유자의 사전 허가**: 어느 provider의 어느 surface를 써도 되는가에 대한 소유자의 결정이다. 저장소에 기록된다(ADR, 소유자 지시의 기록). ADR-020 C2(사람 없는 실행의 길)가 이것이다. 이 허가가 없는 surface의 capability는 DISABLED_BY_POLICY다.
  - **제품 안의 개별 승인**: 한 동작(한 run, 한 번의 전환)에 대해 제품이 받아 기록하는 승인이다(이 명세의 "명시적 profile/예산 승인", POL-011·POL-012의 승인과 권한 계약).
  - **개별 승인은 사전 허가를 대신하지 못한다.** 제품 안에서 누가 무엇을 승인하든 DISABLED_BY_POLICY·UNSUPPORTED·UNVERIFIED인 capability는 허용되지 않는다.
- **사람 없는 실행과 사람 없는 입력**은 소유자가 그 provider에 대해 ADR-020 C2에 답하기 전에는 DISABLED_BY_POLICY다(위 "PTY를 무인 호출 우회로 사용하지 않는다", "구독 기반 무인 호출은 별도 허용 확인 전 금지" 그대로). 소유자가 그 provider의 그 surface를 허가한 뒤에야 APPROVAL_REQUIRED(또는 그 결정이 정한 값)가 될 수 있다.

### 사용량과 비용의 값 구분
사용량과 비용의 값마다 하나를 함께 싣는다.

| 값 | 뜻 |
|---|---|
| ACTUAL | provider가 공식 수단으로 보고한 값 그대로다. 금액은 그것이 실제 청구의 근거일 때만 ACTUAL이다 |
| ESTIMATED | 계산한 값이다(예: token × 가격표). source와 만료를 함께 둔다 |
| UNKNOWN | 줄 수 있는 값인데 지금 얻지 못했다. 0으로 세지 않는다 |
| UNSUPPORTED | 그 provider·surface가 그 값을 주지 않는다 |

**token에서 계산한 금액은 구독의 결제 금액이 아니다**: 구독 로그인으로 돈 세션의 금액은 CLI가 스스로 보고한 것이라도 청구액으로 확인되기 전에는 ESTIMATED이고, 화면은 그것을 청구액으로 보이지 않는다. 추정만으로 비용을 승인하지 않는다(위의 문장 그대로).

### 세션 모델
- **세션**은 한 장비에서 한 provider와 이어지는 작업의 단위다. **run**은 AEOS가 adapter의 `Start`를 한 번 부른 것이고 **Managed 세션에만 있다.** 세션의 id는 AEOS가 발급한다. run의 id도 AEOS가 발급한다.
- **Managed 세션**: AEOS가 `Start`로 시작했다. run을 하나 이상 갖는다(Resume은 같은 세션의 새 run이다). provider의 native session id는 그 Worker 안에서만 풀리는 참조로 남고 중앙으로 가지 않는다.
- **Discovered 세션**: 사용자가 그 장비에서 직접 시작했다. **AEOS가 만든 run이 없다(0개).** 그 기록에 run을 꾸며 넣지 않고, 출처(Discovered)를 바꾸지 않는다. provider의 공식 목록 수단(List Sessions)으로만 찾는다. 다루는 것은 metadata뿐이다: 대화 내용, transcript, credential은 읽지도 옮기지도 않는다. **CLI의 세션 파일이나 credential 파일을 읽지 않는다.** 공식 수단이 확인되지 않은 provider에서는 UNVERIFIED이고 꺼져 있다. 어느 metadata가 그 장비 밖으로 나가는지는 소유자의 승인 뒤에 정한다(ADR-039 "별도 승인으로 남는 것" 6): 그 전에는 그 장비 밖으로 내보내지 않는다.
- **P2에서 Discovered 세션은 조회 전용이다.** 시작·취소·입력·attach·resume을 포함한 **모든 제어 요청을 거절한다**: 그 capability는 DISABLED_BY_POLICY다. 조건이 맞으면 제어하는 길은 P2에 없다. 소유자의 지시는 사용자 동의, 권한, provider의 공식 지원이 확인된 경우의 제어를 금지하지 않았지만, 그것을 여는 것은 **별도의 결정**이다(ADR-039 "별도 승인으로 남는 것" 14). process를 가로채거나, 인증정보를 꺼내거나, 지원되지 않는 방법으로 세션을 다루지 않는다.

### 세션 상태 열일곱
세션의 상태다. Task의 상태([orchestration 명세](ORCHESTRATION.md))와는 다른 entity의 다른 목록이고, Task에만 있는 `BLOCKED_BUDGET`·`BLOCKED_UNSUPPORTED`·`VERIFYING`은 Task에 남는다.

| 상태 | 뜻 | 기존 낱말과의 관계 |
|---|---|---|
| CREATED | 세션 기록이 만들어졌다 | Task `DRAFT`·`PLANNED`에 가깝다 |
| QUEUED | 시작을 기다린다 | Task `QUEUED` |
| STARTING | Worker가 받아 process를 띄우는 중이다 | Task `LEASED`에 가깝다 |
| RUNNING | 돌고 있고 진행의 근거가 있다 | Task `RUNNING` |
| WAITING_FOR_MODEL | provider의 응답을 기다린다 | 새것 |
| WAITING_FOR_APPROVAL | 실행 중인 CLI가 허락을 묻고 사람의 답을 기다린다 | Task `AWAITING_APPROVAL`은 queue에 넣기 전의 승인이다: 다른 것이고 둘 다 둔다 |
| WAITING_FOR_INPUT | 사람의 입력을 기다린다 | 새것 |
| WAITING_FOR_TOOL | tool의 끝을 기다린다 | 새것 |
| RATE_LIMITED | provider가 사용량 한도로 막았다 | Task `RETRY_WAIT`, 연속성 명세의 "quota wait"에 가깝다 |
| AUTH_REQUIRED | 로그인이 없거나 끝났다. 사람이 그 장비에서 로그인해야 한다 | Task `BLOCKED_AUTH`, profile `expired`·`revoked` |
| SUSPECTED_STALL | process는 살아 있는데 진행의 근거가 오래 없고, 기다리는 상태로도 설명되지 않는다 | 새것 |
| DISCONNECTED | 그 Worker의 stream이 끊겨 Control Plane이 지금의 상태를 모른다 | Worker의 접속 끊김을 세션에 비춘 것 |
| RECOVERING | 끊김이나 Worker 재시작 뒤 실제 상태를 맞춰 보는 중이다 | 새것(연속성 명세는 절차로만 말한다) |
| COMPLETED | process가 끝났고 결과를 모았다. 품질의 통과가 아니다 | Task `SUCCEEDED`는 `VERIFYING`을 지난 뒤다 |
| FAILED | 오류로 끝났다(오류 분류와 함께) | Task `FAILED` |
| CANCELLED | 사람의 취소나 그 run에 정해 둔 기한으로 끝났다 | Task 초안의 `CANCELED`. 철자는 CANCELLED 하나로 맞춘다(P2-001) |
| UNKNOWN | 알 수 없다. 끝난 것으로도 도는 것으로도 치지 않는다 | Task `UNKNOWN_EFFECT`(외부 부작용이 불명)보다 넓다 |

### 생존과 진행, 정체
- `RunStatus`는 **process가 살아 있는가**와 **일이 나아가는가**를 서로 다른 사실로 싣는다. 진행의 근거는 구조화된 event, tool의 시작과 끝, 출력이 있었던 마지막 시각이다. **terminal의 글자를 읽어 상태를 짐작하지 않는다**("PTY output는 표시용만").
- 정체가 의심되면 SUSPECTED_STALL로 표시하고 알린다. **정체의 추정, 지난 시간만, CPU 사용량만으로는 어떤 경우에도 끝내지 않는다.**
- **run이 끝나는 경우.** P2의 실행 모델에서 run은 다음으로 끝난다: 사람의 명시적 취소, **그 run에** 정해 둔 기한, Worker의 종료, process 자신의 종료.
- **기한은 기본으로 없다.** 기한이 있는 것은 사람이 그 run에 정했거나, 그 run을 가리켜 정한 승인된 정책이 그 run에 정했을 때뿐이다. 모든 run에 걸리는 기본 기한과 "오래 걸렸다"에서 나온 기한은 두지 않는다. Task에 정한 시간 한도(orchestration 명세의 time cap: P3)가 그 Task의 run에 내려오는 것은 그 run에 정한 기한이다. 기한이 차면 graceful stop을 먼저 한다.
- **위의 목록은 기존의 필수 통제를 대신하지 않는다.** 다음은 지금의 명세대로 run을 끝낸다: lease의 만료(Worker 명세 "lease 만료 후 실행 중 tool 허용 중지/프로세스 graceful stop": lease가 생기는 P3부터), 권한의 철회(Worker 인증서의 폐기, 인증 profile이나 승인의 철회), 보안 봉쇄(정책 위반이나 비밀 누출을 막는 차단). lease가 없는 P2에서 실행 중인 run이 권한의 철회로 끝나는 길은 P2-001이 계약으로 정하고 그 수용 시험은 필수다(아래 "P2-001이 고정할 계약" 4, AT-CC-12). budget의 한도와 stop switch처럼 orchestration·evolution 명세가 둔 통제도 이 문장이 바꾸지 않는다.
- 외부 부작용의 결과가 불명확한 run을 자동으로 다시 실행하지 않는다.

| 장애(지시 28 §8) | 근거 | 표시 |
|---|---|---|
| 장시간 Shell 대기 | tool 시작 뒤 끝이 없고 그 process가 살아 있다 | WAITING_FOR_TOOL, 길어지면 SUSPECTED_STALL |
| Subagent 응답 정체 | provider가 내는 subagent event의 마지막 시각(그 surface가 줄 때만) | SUSPECTED_STALL. 주지 않으면 이 근거는 UNSUPPORTED |
| SSH 연결 종료 | 제품은 SSH를 쓰지 않는다 | 해당 없음(같은 일은 Worker 연결 단절)으로 읽었다. 작성 agent의 읽기이고 소유자에게 확인을 구한다: run 안에서 agent가 쓰는 도구가 SSH 연결을 잃는 경우를 따로 다룰지는 그 답에 따른다 |
| AI 사용량 제한 | provider의 구조화된 오류나 event | RATE_LIMITED |
| 사용자 승인 대기 | 허락 요청 event | WAITING_FOR_APPROVAL과 기다린 시간 |
| 인증 만료 | `Probe`의 인증 상태, provider의 오류 | AUTH_REQUIRED |
| 임시 Lock 잔존 | run이 끝난 뒤 작업 directory에 남은 lock 파일의 유무(지우지 않는다) | 세션 결과의 경고 |
| 종료된 작업의 결과 미수집 | process의 종료는 보았는데 결과가 없다 | UNKNOWN(이유: 결과 미수집). 모이면 COMPLETED나 FAILED |
| 반복적인 오류 및 재시도 | 같은 분류의 오류가 되풀이된 횟수 | 세션의 경고(재시도의 한도는 P3) |
| Worker 연결 단절 | heartbeat의 끊김(구현되어 있다) | DISCONNECTED, 다시 붙으면 RECOVERING |

### P2와 P3의 경계
- **P2**: 이름으로 지정한 Worker 위의 **단일 run**을 시작·취소하고 그 상태와 event를 모은다. Worker stream에 그 일을 위한 message를 더한다(additive): 시작, 취소, 상태 보고, event 묶음, 그리고 장비의 inventory 보고. 제어 요청은 Control Plane의 인증·권한·정책·감사를 거친다. lease가 없으므로 stream이 끊겨도 다른 Worker로 옮기지 않고 자동으로 다시 실행하지 않는다. event 묶음이 그 장비 밖으로 싣는 것은 기본으로 metadata뿐이다: 내용은 소유자가 그 범위를 정한 뒤에만 싣는다(아래 `EventSink`).
- **P2가 run을 Worker에 보내기 전에 하는 것**([ADR-013](../adr/ADR-013.md)이 "일을 내려보내는" Phase에 건 통제다. 보내는 일이 P2로 왔으므로 통제도 P2로 온다):
  - **보내기 직전에 그 Worker의 인증서 상태를 다시 확인한다**(ADR-013 한계 3). stream이 열려 있다는 것은 근거가 아니다: 폐기는 다음 heartbeat(최대 15초)에야 stream을 끝낸다. 폐기되었거나 확인하지 못하면 보내지 않고 그 사실을 기록한다.
  - **key 보호가 약하거나 확인되지 않은 Worker에는 높은 위험의 run을 보내지 않는다**(ADR-013 결정 6, Worker 명세 "약한 격리 환경에 높은 위험 task 배치 금지"). "약함"은 Worker가 `key_protection.weak`을 보고한 것이고, 보고가 없으면 확인되지 않은 것으로 약함과 같이 다룬다(그 보고는 Worker의 주장이다: ADR-013). run의 위험 등급은 Control Plane의 정책이 정하고, 정할 수 없으면 높은 위험으로 다룬다.
  - 둘 다 이름으로 지정한 Worker에 대한 검사다. Worker를 고르는 scheduling, lease, fencing은 P3에 남는다.
- **P3**: Orchestrator가 Worker를 골라 배정한다(초안 message `Assignment`·`Cancel`·`Result`와 lease epoch). heartbeat, lease, fencing, checkpoint, reconciliation으로 복구하고 재할당한다. watchdog의 자동 조치도 여기다(조치의 기본은 알림이고, 정체의 추정으로 끝내지 않는 것은 P3에서도 같다).

### P2-001이 고정할 계약
P2의 첫 개발 task(P2-001)가 code와 계약 파일로 고정한다. 순서는 OS 경계의 분석(8)이 먼저다.

1. **정의되지 않은 type 일곱.**
   - `Scope`: probe의 범위. tenant, 장비(Worker), provider(비우면 그 장비에서 등록된 모든 adapter), 인증 profile 참조, 깊이(가벼움: 설치·version·실행 가능 여부 / 온전함: model·capability·인증 상태까지. 온전한 probe는 CLI version이 바뀌었거나 사람이 청했거나 만료됐을 때 다시 한다).
   - `CapabilitySnapshot`: provider와 runtime의 id, CLI version, OS와 architecture(WSL2 여부 포함), surface(interactive·automation), model 목록(effort 값, 완전한 목록인지의 표시), 인증 상태와 credential 참조(비밀 자체는 없다. 참조는 그 장비 안에서만 풀리는 불투명한 이름이고 계정의 e-mail이나 계정 id를 싣지 않는다), capability마다의 지원 상태와 근거와 확인한 때, 사용량을 볼 수 있는 범위, probe한 때와 만료. 실행 파일의 절대 경로처럼 장비에만 뜻이 있는 값은 Worker에 남는다.
   - `RunSpec`: run과 세션의 id, tenant·project·장비·provider·인증 profile의 참조, surface, model과 effort, 작업 directory의 참조, 입력의 참조와 hash(원문과 명령, 환경, 비밀을 싣지 않는다: `api/CONTRACTS.md`), 허용하는 tool과 권한의 mode(보안 명세의 approval policy 안의 값만이다: provider CLI의 권한 확인을 통째로 끄는 mode는 이 계약의 값이 아니다), 위험 등급(Control Plane의 정책이 정한 값), 기한(선택. 비어 있는 것이 기본이다: 그 run에 정한 것만 싣는다), budget 참조, 그 동작에 대한 승인 기록의 참조(있을 때), trace 문맥, 이어서 시작할 run(선택).
   - `Eligibility`: 허용 여부, 요청이 필요로 하는 것마다의 판정(지원 상태와 이유: 인증·capability·정책·budget·OS), 있으면 대안.
   - `EventSink`와 event 종류: 세션 상태의 변화, 구조화된 출력 항목, 허락 요청과 그 답, 입력 요청, tool의 시작과 끝, 사용량 보고(값 구분과 함께), 오류(분류), 결과 준비. event마다 run과 세션의 id, 순번, 발생 시각, trace id. schema의 version은 provider의 surface마다 고정한다. terminal 원문은 event가 아니다. **event의 schema를 정하는 것과 그 내용을 PC 밖으로 내보내도 되는 것은 다른 일이다.** P2-001은 event 종류마다 schema와, 그 종류에 내용이 있는지 metadata뿐인지의 구분을 정한다. **그 장비 밖(Control Plane)으로 싣는 것은 기본으로 metadata만이다.** metadata는 그 event의 종류, 시각, 크기, 참조(id)와, 종류마다 P2-001이 metadata로 정한 field다: 세션 상태의 값, 사용량의 수와 그 값 구분, 오류의 분류(문구가 아니라 분류)는 P2가 장비 밖에서 필요로 하는 것이어서 metadata에 든다(AT-CC-06이 사용량 값마다의 값 구분을 요구한다). tool의 인자와 출력, 구조화된 출력 항목의 본문, 허락 요청과 입력 요청의 본문은 내용이다. P2-001이 metadata로 정하지 않은 field는 내용으로 다룬다. 어느 종류든 내용이 PC를 떠나는 것은 **소유자가 그 범위를 정한 뒤**다([ADR-039](../adr/ADR-039.md) "별도 승인으로 남는 것" 15): P2-001이 schema를 정했다는 것이 그 허가가 아니다. 계약과 fake adapter의 test는 실제 내용 없이(꾸민 자료로) 한다. 소유자가 범위를 정한 종류도 [관측 명세](OBSERVABILITY.md) "모으지 않는 것"의 세 구분과 보안 명세의 자료 분류·redaction("redaction failure block rather than send")을 따르고, credential과 secret은 어느 event에도 싣지 않는다. console로 가는 API event가 id와 수만 싣는 지금의 경계(`api/CONTRACTS.md`)도 그대로다.
   - `RunHandle`: run과 세션의 id, 시작한 때, native 세션의 참조(Worker 안에서만 풀린다), 그 run에 쓸 수 있는 제어.
   - `RunStatus`: 세션 상태와 그 상태가 된 때, 생존(예·아니오·모름), 진행의 마지막 근거와 그 시각, 무엇을 기다리는가, 종료(code와 종류), 결과(산출물 목록·정형 결과·checkpoint의 참조), 사용량(값 구분과 함께), 오류 분류.
2. **지원 상태 다섯과 값 구분 넷**의 enum, `policyStatus`의 값 목록.
3. **세션 상태 모델**: 세션 enum을 Task 초안 enum 옆에 두는 것, 철자 CANCELLED, 승인 대기 둘의 자리. **Discovered 세션이 보이는 상태와 그 근거**도 여기서 정한다: Discovered 세션에는 run이 없어 `RunStatus`가 없으므로, 열일곱 가운데 어느 상태를 무엇을 근거로 보일 수 있는지(provider의 공식 목록 수단이 주는 metadata뿐이다)와, 근거가 없을 때의 값(UNKNOWN)을 정한다. terminal의 글자나 CLI의 파일에서 상태를 짐작하지 않는다.
4. **P2의 실행·취소가 다니는 길**: 위 "P2와 P3의 경계"의 message. stream이 끊긴 동안과 다시 붙은 뒤의 동작(끝난 run의 결과를 어떻게 전하는가)을 함께 정한다. **보내기 전의 두 통제**(인증서 상태의 재확인, 약하거나 확인되지 않은 key 보호의 Worker에 높은 위험의 run을 보내지 않는 것)가 그 길의 일부다: 계약은 P2-001이 고정하고 구현은 run을 처음 보내는 P2-012가 한다. **실행 중인 run이 있는 동안의 철회**도 이 길의 일부다: Worker의 인증서가 폐기되거나, 그 run의 인증 profile이나 승인이 철회되었을 때 P2에서 그 run이 무엇으로 끝나는가. P2의 run에는 lease가 없어 lease의 만료에 기댈 수 없다. 지금 있는 것은 둘이다: 폐기된 Worker의 stream은 다음 heartbeat에서 닫히고 그 인증서로는 다시 붙지 못한다([ADR-013](../adr/ADR-013.md) 한계 3), 그리고 이 계약의 취소 message. P2-001은 이 둘을 넘는 장치를 새로 들이지 않고 다음을 정한다: Control Plane이 철회를 안 때 열려 있는 stream으로 그 run에 무엇을 보내는가, 인증서가 거절되어 다시 붙지 못하는 Worker가 자기 run을 어떻게 하는가(network가 끊긴 것과 갈라서), 그 run의 기록이 어떤 상태로 닫히는가. 채워야 하는 결과는 위 "생존과 진행, 정체"가 이미 적은 것이다: 권한의 철회는 run을 끝낸다. **그 수용 시험은 필수이고 P2-012가 가진다**(AT-CC-12: 실행 중인 run이 있는 Worker의 인증서를 폐기하면 그 run이 계약이 정한 대로 끝나고, 끝난 뒤의 기록이 그 이유를 싣는다. 인증 profile과 승인의 철회에 대한 같은 시험은 그 철회의 기능이 생기는 task가 가진다).
5. **Worker가 runtime과 capability를 보고하는 message.** 지금의 capability id(64자 문자열 32개)로는 snapshot을 실을 수 없다.
6. **계약 검사와의 관계.** field 이름의 `token`·`command`·`args`·`env`를 거절하는 검사, proto 파일 둘과 구현된 operation 수의 고정. 사용량을 "종류를 값으로 적는 목록"으로 싣는 꼴을 먼저 본다: 검사를 바꾸지 않아도 된다. 바꿔야 하면 검증 target의 변경이고 별도 승인이다.
7. **AuthenticationProfile과 credential 참조**의 저장, provider마다 "local login status ref"가 무엇인가. AEOS는 로그인 상태만 읽고 credential을 읽지 않는다.
8. **OS 경계**([Worker 명세](WORKER.md) "Worker의 구조와 OS Adapter"): 열다섯 기능 모두의 interface(Worker 업데이트와 rollback, network 포함)와, adapter가 OS에 닿는 곳(실행 파일 찾기, 환경, 작업 directory, process와 그 tree, terminal, 종료, 로그인 상태가 있는 곳, sandbox의 가능 여부)을 OS Adapter의 interface로 정한다. provider adapter는 그 interface만 부른다.
9. **선행 조건.** 계약을 고정하기 전에 있어야 하는 것(설계 선행)은 P1 gate와 BL-017(Phase 진입 때의 의존성·공식 문서 재확인)이다. **P2-001의 선행이 아닌 것**: BL-227(실제 환경에 대한 소유자의 허락)은 두 꼴이다 — 실제 provider 호출과 실제 로그인은 실제 CLI로 검증하는 단계에만, 소유자의 실제 Runtime 설정(provider CLI의 설정 directory)에 쓰는 검증은 써도 되는 directory의 범위와 되돌리는 방법이 정해진 뒤 그 쓰는 단계에만 필요하다(BL-076: P2-015). fake fixture, 계약, 임시 directory에서의 변환과 그 test에는 필요하지 않다. BL-164(ADR-020 C2)는 P2-002·P2-003의 provider 검증 결과가 나온 뒤 소유자가 정하는 것이어서 그 task들의 산출물이고, 사람 없는 surface를 켜는 것에만 선행한다. BL-019(Antigravity 공식 문서)와 BL-163(세 번째 provider의 이름)은 P2-004의 선행이다. P1-003J의 데이터 유실 수정과 BL-071(두 장비의 도구가 같은 파일을 번갈아 고쳐 쓰는 것)은 adapter가 동기화 directory에 쓰기 시작하는 task(P2-015, P2-002–P2-004의 그 부분)의 선행이다. task마다의 구분은 [task catalog](../TASK_CATALOG.md)에 있다.
