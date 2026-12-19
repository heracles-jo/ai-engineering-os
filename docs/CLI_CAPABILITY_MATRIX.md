# 상용 AI CLI capability / 인증 정책 matrix — P0-001

- 조사: 2026-12-19 (UTC 04:31–04:38). Task P0-001 · 정책 POL-005, POL-022 · 관련 [ADR-002](adr/ADR-002.md), [RUNTIME 명세](specifications/RUNTIME.md).
- 방법: 공식 문서 원문 대조 + 로컬 CLI의 `--version`/`--help` 출력만 사용. **로그인, 모델 호출, 인증 상태 조회는 하지 않았다.** 비용 0.
- 상태 표기: `확인` = 공식 문서 원문 문장을 직접 대조, `로컬` = 설치된 CLI의 help 출력, `보고` = 조사 에이전트 요약으로만 확인(원문 미대조), `미확인`.
- 이 문서는 시점 증거다. P2 진입 시 각 CLI를 다시 probe하고, 여기 없는 capability는 disabled로 둔다.

## 1. 인증 정책 요약

| Provider | 구독 로그인(대화형) | 제품이 대신 로그인/중계 | 무인·자동화 권장 인증 | 로컬 credential 위치 |
|---|---|---|---|---|
| Claude Code | 사용자가 수정되지 않은 원본 CLI에 직접 로그인 `확인` | **금지** `확인` | API key(Claude Console) 또는 지원 cloud provider `확인` | 미확인 (P2) |
| Codex CLI | ChatGPT 로그인 또는 API key `확인` | app-server 인증은 상용·hosted 서비스에 **허용된 적 없음** `확인` | API key가 기본. ChatGPT 계정 자동화는 고급 경로, Enterprise는 access token `확인` | `~/.codex/auth.json`(평문) 또는 OS credential store `확인` |
| Gemini CLI | Google 로그인. 단 2026-06-18부로 무료·Google AI Pro/Ultra 계정은 대상에서 제외 `확인` | CLI OAuth로 내부 서비스 직접 접근은 약관 위반 `확인` | Gemini API key 또는 Vertex AI 환경변수 `보고` | "cached locally" — 경로 미확인 |

근거 원문(출처와 sha256은 [증거](../context/evidence/P0-001/README.md)):
- Claude: "Anthropic does not permit third-party developers to offer Claude.ai login into their own applications, or to route requests through Free, Pro, Max, or Ultra plan credentials on behalf of their users. Moreover, developers may not collect, store, or intermediate Claude.ai credentials or session tokens"
- Claude: "Developers building products or services that interact with Claude's capabilities, including those using the Agent SDK, should use API key authentication through Claude Console or a supported cloud provider."
- Codex: "App-server authentication has never been permitted for commercial or hosted services."
- Codex: "API keys are the right default for automation because they are simpler to provision and rotate."
- Gemini: "Directly accessing the services powering Gemini CLI (for example, the Gemini Code Assist service) using third-party software, tools, or services (for example, using OpenClaw with Gemini CLI OAuth) is a violation of applicable terms and policies."

설계 영향:
- ADR-002의 방향(native session은 자격증명을 다루지 않고, 무인 실행은 별도 API key profile)은 세 공급자 문서와 모두 일치한다. 변경 없음.
- **신규**: Codex app-server의 ChatGPT 인증은 개인·로컬 사용으로 한정해야 한다. 기업/hosted 배포(P7)에서는 API key 또는 공식 "Sign in with ChatGPT" 프로그램이 필요하다. P2-003 설계에 반영할 것.
- **신규**: `~/.codex/auth.json`은 access token을 담는 평문 파일이다. 설정 동기화(POL-008)의 제외 목록에 명시해야 한다(P1-002).
- **신규**: Gemini CLI 대상 계정 축소. 사용자 계정 유형 확인 전까지 Gemini runtime은 `unknown`/BLOCKED.

## 2. Surface / capability

### Claude Code — 설치 2.1.352 (최신 2.1.353)
| 항목 | 상태 | 내용 |
|---|---|---|
| 대화형 | 확인·로컬 | `claude`, `--model`, `--effort`, `--permission-mode`, `--resume` |
| 비대화형 `-p/--print` | 확인·로컬 | 공식 문서화된 surface. **프로젝트 정책상 기본 off** |
| 출력 형식 | 확인·로컬 | `--output-format text\|json\|stream-json`, `--input-format text\|stream-json`, `--json-schema` |
| `--bare` | 확인·로컬 | 구독 로그인을 쓰지 않고 `ANTHROPIC_API_KEY` 필요. 문서: "will become the default for `-p` in a future release" → 향후 `-p`는 사실상 API key 경로 |
| 비대화형 권한 | 확인 | `-p`에서 승인이 필요한 호출은 `PermissionRequest` hook 또는 `--permission-prompt-tool`이 승인하지 않으면 거부 |
| effort 값 | 로컬 | `low, medium, high, xhigh, max`. 모델별로 다름: Opus 4.6·Sonnet 4.6은 `xhigh` 없음 `확인`. 미지원 값은 그 이하 최고 수준으로 **조용히 낮춰 실행** → 요청값과 실제값을 따로 기록해야 함 |
| 모델 alias | 확인 | alias는 provider·시점에 따라 다른 버전으로 해석("update over time") → 모델 ID 고정 금지 유지 |
| 인증 명령 | 로컬 | `claude auth login\|logout\|status` |
| checkpoint 범위 | 확인 | 파일 변경만. "Actions that affect remote systems (databases, APIs, deployments) can't be checkpointed." |
| 설정 우선순위 | 확인 | Managed > CLI `--settings` > project local > shared project > user |
| 지원 OS | 보고 | macOS 13+, Windows 10 1809+, Ubuntu 20.04+, Debian 10+, Alpine 3.19+; x64/ARM64, RAM 4 GB+ |

### Codex CLI — 설치 0.179.0 (최신과 동일)
| 항목 | 상태 | 내용 |
|---|---|---|
| 대화형 | 로컬 | `codex`, `resume`, `fork` |
| 비대화형 `codex exec` | 확인·로컬 | 공식 CI/스크립트 경로. 기본 **read-only sandbox**. `--sandbox workspace-write`, `--json`, `--output-schema`, `--ephemeral` |
| App Server | 확인·로컬 | 로컬 help에 `[experimental]`. JSON-RPC 2.0, 기본 transport stdio(JSONL). websocket은 "experimental and unsupported". `generate-json-schema`로 버전별 protocol schema 추출 가능 |
| `model/list` | 확인 | 항목별 `supportedReasoningEfforts`, `defaultReasoningEffort` 반환 → effort discovery 근거 |
| SDK | 확인 | CI/CD·내부 도구용. app-server 문서도 자동화에는 SDK를 안내 |
| 인증 명령 | 로컬 | `codex login` (`--with-api-key`, `--with-access-token`, `--device-auth`), `codex login status`, `codex logout` |
| AGENTS.md 계층 | 보고 | global → project root → 하위 디렉터리, `AGENTS.override.md` 우선, 합계 크기 제한(기본 32 KiB) |

### Gemini CLI — 미설치 (최신 0.74.1)
| 항목 | 상태 | 내용 |
|---|---|---|
| 대상 계정 | 확인 | README: Gemini Code Assist Standard/Enterprise, Code Assist for GitHub, 기존 유료 API/Vertex key. 무료·Google AI Pro/Ultra는 Antigravity CLI로 이전 |
| headless | 보고 | `-p/--prompt`, 비-TTY 자동 진입, `--output-format json\|stream-json` |
| 모델 선택 | 보고 | `/model`, `--model`. 선택 모델이 sub-agent 모델을 바꾸지 않음 |
| effort 제어 | 미확인 | 모델 문서에 언급 없음 → **unsupported로 취급** |
| context 파일 | 보고 | `GEMINI.md` 계층, `@file` import, `context.fileName`으로 `AGENTS.md` 지정 가능 |
| 요구 사항 | 보고 | Node.js 20+, macOS 15+, Windows 11 24H2+, Ubuntu 20.04+ |
| 로컬 capability | 미확인 | 설치되지 않아 help 대조 불가 |

## 3. 미지원 / 불일치 / 금지 flag 기록

| CLI | Flag·값 | 분류 | 근거 | 제품 처리 |
|---|---|---|---|---|
| Codex | `--full-auto` | **제거됨** | 문서 "`--full-auto` is no longer supported", 로컬 help에도 없음 | 사용 금지. `--sandbox workspace-write` 또는 `--approve-for-me`로 대체 |
| Claude | `--max-turns` | **문서·로컬 불일치** | cli-reference에는 있으나 2.1.352 `--help`에 없음 | 실행 검증 전 unsupported. 턴 제한을 이 flag에 의존하지 않음 |
| Claude | `--effort ultracode` | **문서·로컬 불일치** | 문서 옵션에 있으나 로컬 help 값 목록에 없음 | unsupported. 요청 시 blocked 또는 재승인 |
| Claude | `--effort xhigh` on Opus 4.6/Sonnet 4.6 | 모델별 미지원 | model-config 표 | capability에 없으면 blocked. 자동 하향은 trace에 불일치로 기록 |
| Claude | `--permission-mode default` 대 `manual` | 표기 차이 | 문서: `manual`은 `default`의 alias(v2.1.200+). 로컬 help는 `manual`만 표시 | 버전 probe 결과를 따름 |
| Gemini | reasoning effort 제어 | 미확인 → 미지원 | 모델 문서에 없음 | unsupported 표시. API의 thinking 설정과 동일시하지 않음 |
| Claude | `--dangerously-skip-permissions`, `--permission-mode bypassPermissions` | **정책 금지** | 프로젝트 CLAUDE.md, POL-019 | 제품이 생성하는 명령에 포함 금지 |
| Codex | `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust` | **정책 금지** | POL-019 | 〃 |
| Claude | `-p/--print` | 정책상 기본 off | AGENTS.md, ADR-002 | 명시적 profile·승인 없이는 disabled |

## 4. 로컬 환경에서 발견한 정책 충돌 (사용자 확인 필요)
- 사용자 shell에 `alias claude='claude --dangerously-skip-permissions'`가 설정되어 있다. 프로젝트 CLAUDE.md의 "권한 승인 우회 옵션 사용 금지"와 충돌한다. 이 작업은 alias를 변경하지 않았다.
- `node`가 `~/.hermes/node/bin/node`로 해석된다(`~/.local/bin/node`도 같은 곳을 가리키는 symlink). 프로젝트는 Hermes를 금지하므로 빌드에 이 Node를 쓰지 않는다. 또한 v22.22.3은 2026-12-07 보안 릴리스(22.24.0) 이전 버전이다.

## 5. 이 task에서 하지 않은 것
- 실제 로그인·세션·취소·재개 smoke, 계정별 plan 한도 확인, `model/list` 실제 호출: P2 대상이며 사용자가 직접 로그인한 뒤 승인된 범위에서 수행한다.
- 약관의 법률 적합성 판단.
