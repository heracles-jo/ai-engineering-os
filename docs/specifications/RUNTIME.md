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
수용: fake adapters 테스트, 실제 CLI version/auth/cancel/approval smoke를 사용자가 별도 실행; 기능 미지원은 blocked. secret 누출, unsupported effort, 미승인 plugin, 유료 fallback 거부.

## 모델 및 추론 강도 discovery 구현 절차
- Codex App Server: 설치된 공식 버전의 protocol schema로 negotiate하고 문서화된 model/list에서 account별 defaultReasoningEffort와 supportedReasoningEfforts를 capability로 보존. model/list 미지원 버전은 manual verified manifest, 만료 시 unknown. CI/automation은 공식 SDK 또는 exec 경로 정책을 따로 검증.
- Claude Code: 공식 model-config 문서의 alias/full ID 및 지원 effort/조직 제한을 해당 로그인 컨텍스트에서 확인. alias resolution이 확정되지 않으면 requested alias와 resolved model unknown을 구분. native substitution/fallback 시 실제 모델 확인 가능 범위 기록. 무단 유료/지원 미확인 automation 전환 금지.
- Gemini CLI: 공식 model selection (지원되는 /model 및 --model), subagent 모델 제어 범위가 다름. CLI effort control이 없는 버전/모델은 unsupported 표시, 공식 API의 thinking configuration과 CLI를 같은 mapping으로 가정하지 않는다.
- Provider adapter tests: registered test capability medium/high 선택, requested max unsupported → blocked 또는 사용자 승인 default, stale capabilities → probe/blocked, actual model differs → trace discrepancy and policy check.
