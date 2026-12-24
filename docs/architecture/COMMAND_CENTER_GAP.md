# Command Center·Cross-Platform: 차이 분석과 플랫폼 검증 상태

- 소유자 지시 28(Architecture Enhancement v1.2), 29(Cross-Platform), 30(검증 상태와 gate)에 대한 최초 비교 결과다. 결정과 근거는 [ADR-039](../adr/ADR-039.md)와 [ADR-040](../adr/ADR-040.md), task는 [task catalog](../TASK_CATALOG.md), 요구사항 id는 [PRD](../PRD.md) "하위 요구사항"에 있다. 이 문서는 그것들을 되풀이하지 않는다.
- **1–3절과 5절은 2026-12-24, main `cb37a8b`의 시점 기록이다.** 고쳐 쓰지 않는다: 달라진 것은 task의 기록이 말한다. (5절은 같은 날 소유자 지시 32로 보완했다: 분석한 commit과 license의 표를 더하고 재확인에서 달랐던 곳을 고쳤다. source 수준의 근거는 [Reference 분석](REFERENCE_ANALYSIS.md)에 있다.) **4절(플랫폼 검증 상태)만 살아 있는 표다**: Phase의 gate 보고서가 그때의 값으로 갱신한다.
- **6절은 2026-12-24에 소유자 지시 35로 더했다**(Reference E: Claude Code Agent Monitor. Task: OPS-015). 1–3절과 5절의 시점 기록은 고치지 않았다: 2절의 "Reference" 열의 글자와 5절의 "네 저장소"·"넷"은 A–D에 대한 것 그대로다. 6절은 어느 줄의 상태도 바꾸지 않는다.
- 상태의 낱말은 지시 28 §3의 여섯이다: `IMPLEMENTED_AND_VERIFIED`(code와 그것을 보는 test나 실제 실행이 있다), `PARTIALLY_IMPLEMENTED`, `SPECIFIED_NOT_IMPLEMENTED`(명세에 문장이 있고 code가 없다), `MISSING`(명세에도 없다), `REQUIRES_DECISION`, `NOT_APPLICABLE`. 명세에 있다는 것만으로 구현으로 치지 않았다.

## 1. 어떻게 보았고 무엇을 확인했는가

- 기능 목록은 지시의 글자 그대로다(지시 28의 §4–§9에서 180개, 지시 29 §2에서 15개). 기능마다의 상태와 근거는 조사 agent가 main의 code·test·계약·화면·명세를 읽어 낸 것이고, Reference는 다른 조사 agent가 네 저장소를 받아 읽기만 해서 낸 것이다(설치·build·실행 없음).
- **작성 agent가 tree에서 직접 다시 본 것**(상태마다의 표본. 나머지는 조사 결과를 받았다):
  - `IMPLEMENTED_AND_VERIFIED`: 장비 목록(`GET /v1/workers`의 route), OS와 architecture의 보고(Worker가 `runtime.GOOS`/`GOARCH`로 채운다), console의 세 화면(`/overview`, `/workers`, `/settings/sync`)
  - `PARTIALLY_IMPLEMENTED`: Worker capability(보내는 id가 key 보관 방식 하나다), telemetry(파일 머리말이 "The only sink in P1 is structured local logging"이라고 적는다), 반응형(Playwright의 project가 "Desktop Chrome" 하나다), navigation(항목 셋)
  - `SPECIFIED_NOT_IMPLEMENTED`: provider 목록(OpenAPI의 초안 operation이고 구현된 tag 밖이다), 배정·취소·결과(proto의 초안 message. gateway는 Worker의 `Result`를 "no attempt is assigned to this Worker"로 거절한다), Task 상태 열다섯(orchestration 명세)
  - `MISSING`: process group·job object·PTY(`cmd`와 `internal`의 test 아닌 code에 0곳), OTLP exporter와 metric을 만들고 내보내는 code(`go.mod`에 exporter module과 metric SDK가 없다. `go.opentelemetry.io/otel/metric`은 간접 요구로만 있다: metric을 만드는 code도 pipeline도 없다), 세션·run·provider table(migration은 00001–00012), 브라우저 terminal library(`web/package.json`에 없다)
  - `REQUIRES_DECISION`: 양쪽의 문장(Runtime 명세 "native session ID는 해당 worker/auth에서만 참조", 연속성 명세 "Secrets and raw native session excluded", 동기화 명세 "executable hook은 기본 제외", ADR-014의 실행 파일 거절과 한계 13)
  - `NOT_APPLICABLE`: Worker 명세 "no arbitrary remote SSH root"
  - 그 밖에: 계약 검사의 정규식과 고정 값(`api/contract_test.go`, `internal/controlplane/contract_test.go`), OS별 파일(`dirlock_{unix,windows,other}.go`, `configsync`의 `lock_{unix,other}.go`·`inode_{darwin,linux,other}.go`), `keyfile`의 권한 bit 검사, `gitexec`의 PATH, 여섯 대상의 cross build와 vet(직접 돌렸다), backlog registry의 관련 항목(`origin/agent/OPS-009-1`의 `880a61b`, 229개)
- 상태별 수(조사 결과):

  | 묶음 | 수 | IMPLEMENTED_AND_VERIFIED | PARTIALLY_IMPLEMENTED | SPECIFIED_NOT_IMPLEMENTED | MISSING | REQUIRES_DECISION | NOT_APPLICABLE |
  |---|---|---|---|---|---|---|---|
  | 지시 28 §4 장비 관리 | 13 | 5 | 4 | 3 | 1 | 0 | 0 |
  | §4 provider 관리 | 12 | 0 | 1 | 11 | 0 | 0 | 0 |
  | §4 세션 관리 | 15 | 0 | 0 | 11 | 2 | 2 | 0 |
  | §5 adapter | 24 | 0 | 0 | 21 | 2 | 1 | 0 |
  | §6 registry | 26 | 4 | 5 | 13 | 3 | 1 | 0 |
  | §7 관측 | 35 | 2 | 5 | 19 | 9 | 0 | 0 |
  | §8 lifecycle | 30 | 0 | 3 | 17 | 9 | 0 | 1 |
  | §9 화면 | 25 | 1 | 9 | 9 | 5 | 0 | 1 |
  | 지시 28 합 | 180 | 12 | 27 | 104 | 31 | 4 | 2 |
  | 지시 29 §2 OS 기능 | 15 | 1 | 8 | 6 | 0 | 0 | 0 |

## 2. 차이 표

Reference 열: A = Overseer, B = Trizano, C = Paseo, D = Agent Dashboard. 글자는 "조사가 그 프로젝트에서 그 기능을 code나 문서로 보았다고 보고했다"는 뜻이고, "—"는 "조사가 넷 어디에서도 보지 못했다"는 뜻이다: 없다는 증명이 아니다. 조사가 분석한 commit과 읽은 파일은 [Reference 분석](REFERENCE_ANALYSIS.md)에 있다: 이 열의 글자 하나하나를 그 파일 목록에 대어 다시 확인한 것은 아니다(5절). 상태가 같은 기능은 한 줄로 묶었다.

**"추가 승인" 열.** 번호는 ADR-039 "별도 승인으로 남는 것"의 번호다(7은 실제 환경에 대한 허락·BL-227 — 실제 provider 호출과 실제 로그인, 소유자의 실제 Runtime 설정에 쓰는 검증의 두 꼴, 11은 사람 없는 실행의 결정·BL-164, 12는 terminal 내용의 기록, 13은 업데이트의 서명·배포, 14는 밖에서 시작된 세션의 제어, 15는 run의 event의 내용을 PC 밖으로 싣는 것). "[결정] BL-nnn"은 구현하기 전에 그 항목에 대한 소유자의 결정이 있어야 한다는 뜻이다. "아니오"는 이 줄의 일이 승인된 범위의 설계·구현 작업이고 새 결정이 필요 없다는 뜻일 뿐이다: merge 때의 명시 승인(migration, 인증·권한, gate 파일)은 그 변경의 종류로 정해지고 이 열이 면제하지 않는다. task마다의 네 구분([설계]·[결정]·[허락]·[merge])은 [task catalog](../TASK_CATALOG.md)에 있다. **이 열은 기능마다 걸리는 번호를 가리키는 색인이고 조건의 원본이 아니다**: 조건의 원본은 그 줄의 task가 task catalog에서 갖는 "의존"과 "승인" 칸이고, 이 열과 다르면 그 칸이 맞다. 실제 환경에 대한 허락(7)은 기능이 아니라 검증 단계에 걸린다: 이 열에 7이 없는 줄이어도 그 task가 실제 CLI나 실제 terminal로 검증하는 단계와 소유자의 실제 Runtime 설정에 쓰는 단계에는 7이 먼저다(ADR-039 "선행 조건의 네 가지" (나)).

### 장비 관리 (지시 28 §4)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| A·B | 등록된 전체 장비 목록, OS 및 Architecture, 연결 상태 및 마지막 Heartbeat, Worker Version | IMPLEMENTED_AND_VERIFIED | OS는 자기 보고 문자열 하나다(OS version·kernel 없음, WSL2를 Linux와 가르지 못한다). version의 min/max 협상 없음 | P1(끝남), 보완 P2 | P1-001A·B·D, P1-004D. 보완: P2-011, P2-008, BL-051 | 아니오 |
| — | 인증서 상태 및 폐기 | IMPLEMENTED_AND_VERIFIED | 인증서 줄과 거절을 읽는 API·화면 없음 | P1(끝남). 읽는 길은 결정 뒤 | P1-001A·D. BL-059 | [결정] BL-059(인증서 거절의 감사 기록, 감사 행과 인증서 행을 읽는 길) |
| A·B | Host 상태 | PARTIALLY_IMPLEMENTED | active/revoked와 접속 여부뿐이다. stale·handshake mismatch 표시와 host의 health 신호 없음 | P2 | P2-012(health), P2-014 | 아니오 |
| — | Worker Capability | PARTIALLY_IMPLEMENTED | id 하나(key 보관 방식)만 보낸다. runtime·provider capability 없음. console이 읽지 않는다 | P2 | P2-001, P2-011, P2-014 | 4·5 |
| A·B | CPU, Memory, Disk | SPECIFIED_NOT_IMPLEMENTED | 명세는 등록 때의 free RAM·disk만 말한다. 보고 field도 읽는 code도 없다 | P2(등록 때의 값), P3(주기 값과 routing) | P2-006, P2-011, P3-002 | 3·4 |
| — | 장비별 실행 중인 Agent 수, 장비별 동시 실행 제한 | SPECIFIED_NOT_IMPLEMENTED | attempt table도 Worker별 한도 설정도 없다 | P2(세션 수), P3(한도) | P2-012, P2-014, P3-002 | 4 |
| — | 그룹 및 Tag | MISSING | `workers`에는 이름뿐이다 | P3 | P3-002(routing 조건), P3-008 | 4 |
| A(owner·member) | 사용자 및 Team 소속 | PARTIALLY_IMPLEMENTED | owner와 tenant는 있고 RLS로 지킨다. Team entity 없음 | P7 | P7-001. BL-022 | [결정] BL-022(조직 계층). 인증·권한이어서 merge 때 명시 승인 |
| — | 장비 Drain 및 사용 중지 | PARTIALLY_IMPLEMENTED | 폐기(되돌릴 수 없다)뿐이다. drain과 되돌릴 수 있는 중지 없음 | P2 | P2-012 | 4(권한 action 포함) |

### AI provider 관리 (§4)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| A·B·C·D | 장비별 설치된 AI CLI 자동 탐색, 실제 CLI Version 확인, 실행 가능 여부 | SPECIFIED_NOT_IMPLEMENTED | provider·runtime·adapter code가 없다. git을 찾고 version을 읽는 code(`gitexec`)가 같은 꼴의 선례다 | P2 | P2-001, P2-006, P2-002–004, P2-011 | 7(실제 CLI로 하는 단계만. fake로 하는 구현에는 필요 없다) |
| A·C | 인증 상태 | SPECIFIED_NOT_IMPLEMENTED | AuthenticationProfile은 글뿐이다 | P2 | P2-011, P2-002–004 | 4. 실제 CLI에 묻는 단계는 7 |
| A·B·C | 지원 Model 및 Capability, 지원 Reasoning Effort, Interactive 지원 여부, 공식 Automation 지원 여부, Session Resume 지원 여부, 사용량 및 비용 조회 가능 여부 | SPECIFIED_NOT_IMPLEMENTED | 초안 schema만 있다. `policyStatus`·`quotaVisibility`는 값 목록이 없는 문자열이다 | P2 | P2-001, P2-002–004 | 실제 CLI 단계는 7. 사람 없는 automation을 켜는 것은 11(그 전에는 DISABLED_BY_POLICY) |
| A·C | Provider별 상태 및 오류 | SPECIFIED_NOT_IMPLEMENTED | 초안 operation(지금은 404) | P2 | P2-011, P2-014. BL-116 | 4 |
| —(A·B는 계정 e-mail을 중앙에 보낸다) | (규칙) Credential은 모으지 않고 인증 상태와 참조만 | PARTIALLY_IMPLEMENTED | 막는 장치는 있고 test가 본다(계약 검사, 동기화의 거절 목록, 비밀 scan). 참조 entity가 없다 | P2 | P2-011 | 4 |

### 세션 관리 (§4)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| A·B·C·D | 현재 실행 중인 전체 Agent Session, 장비별, 프로젝트별, 실행 시간, 실행 Model, 종료 상태 및 실패 사유 | SPECIFIED_NOT_IMPLEMENTED | 세션·run·attempt code가 없다. 명세는 Task·Attempt·AgentInstance를 말하고 "세션"은 없다. 모든 장비의 세션을 한 목록으로 보는 화면이 명세에 없다 | P2 | P2-012, P2-014 | 4 |
| — | 사용자별, 마지막 활동 시간 | MISSING | run의 사용자와 세션의 마지막 활동을 말하는 문장이 없다 | P2 | P2-012 | 4 |
| D | 현재 Task, 현재 Git Branch 및 Worktree | SPECIFIED_NOT_IMPLEMENTED | Task와 worktree는 P3의 것이다(POL-007·POL-010) | P3 | P3-002, P3-003 | 4 |
| A·B·C | 승인 대기 여부 | SPECIFIED_NOT_IMPLEMENTED | 명세의 승인 대기는 queue 전의 Task 상태다. 실행 중인 CLI가 허락을 묻는 것은 모델에 없다 | P2(표시), P3(승인 결정의 화면) | P2-012, P2-014, P3-008. BL-103 | 아니오 |
| A·B·C·D | Managed Session | SPECIFIED_NOT_IMPLEMENTED | `Start`는 글뿐이다. run은 Managed 세션에만 있다 | P2 | P2-001–005, P2-012 | 실제 CLI 단계는 7. 새 table은 4. run의 event의 내용을 PC 밖으로 싣는 것은 15(그 전에는 metadata만) |
| —(B·C는 가져와 넘겨받기만. CLI의 기록 파일을 읽는다) | Discovered Session(조회 전용) | REQUIRES_DECISION → ADR-039 결정 4 | 어떤 명세도 다루지 않았다. 공식 목록 수단으로만, metadata만. 확인 전에는 UNVERIFIED. AEOS가 만든 run이 없다 | P2 | P2-012(모델), P2-002–004(공식 수단의 확인) | 6(그 전에는 metadata를 PC 밖으로 내보내지 않는다) |
| — | 외부 Session 제어 | REQUIRES_DECISION → ADR-039 결정 4·5 | P2에서는 조회 전용이고 모든 제어 요청을 거절한다(DISABLED_BY_POLICY). 지시가 든 세 조건(동의·권한·공식 지원)으로 제어를 여는 것은 별도의 결정이다 | P2에 없다(거절만). 제어는 결정 뒤 | P2-012(거절) | 14 |
| — | (규칙) 프로세스 탈취·인증정보 추출·지원되지 않는 세션 조작 금지 | SPECIFIED_NOT_IMPLEMENTED | 기존 정책과 같다. CLI를 돌리는 code가 없어 강제하는 것도 아직 없다 | P2 | P2-001, P2-005. BL-036 | 아니오 |

### Runtime adapter (§5)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| B·C | Probe, Validate, Start, Cancel, Status | SPECIFIED_NOT_IMPLEMENTED | 다섯 method의 signature만 있고 type 일곱이 정의되지 않았다 | P2 | P2-001. BL-192 | 5(바꿔야 할 때만) |
| B·C | Read Capabilities, Stream Events, Collect Result | SPECIFIED_NOT_IMPLEMENTED | 각각 `Probe`의 반환, `Start`의 sink, `Status`의 결과에 얹힌다: signature를 바꾸지 않는다 | P2 | P2-001 | 아니오. event의 내용을 PC 밖으로 싣는 것은 15(그 전에는 metadata만: schema를 정하는 것은 그 허가가 아니다) |
| A·B·C·D | Discover | SPECIFIED_NOT_IMPLEMENTED | adapter의 method가 아니다. registry가 장비 범위로 `Probe`를 부른다 | P2 | P2-001, P2-011 | 아니오 |
| A·B·C | Resume, Read Usage | SPECIFIED_NOT_IMPLEMENTED | 선택 capability. Resume은 명세가 이미 optional이라 한다 | P2 | P2-001, P2-002–004. BL-020 | 아니오 |
| B·C(List), — | List Sessions, Health Check | MISSING | 선택 capability(List Sessions), 가벼운 `Probe`(Health Check) | P2 | P2-001, P2-012 | 6 |
| A·B·C·D | Attach | SPECIFIED_NOT_IMPLEMENTED | "WS terminal attach contract 별도 spec/approval required" | P2 | P2-005. BL-024 | 2. 실제 terminal로 하는 단계는 7 |
| A·B·C | Send Input | REQUIRES_DECISION → ADR-039 결정 5 | 사람의 행위로만(동의·scope·TTL). 사람 없는 입력은 DISABLED_BY_POLICY다(소유자가 그 provider에 대해 ADR-020 C2에 답하기 전) | P2(사람의 입력) | P2-005 | 2(terminal의 계약). 사람 없는 입력은 11(BL-164) |
| — | 지원 상태 다섯(SUPPORTED, UNSUPPORTED, UNVERIFIED, DISABLED_BY_POLICY, APPROVAL_REQUIRED) | SPECIFIED_NOT_IMPLEMENTED | 셋은 기존 낱말과 같은 뜻이고 둘은 값이 없었다. 넷 가운데 어느 Reference도 이 구분을 값으로 갖지 않는다 | P2 | P2-001 | 아니오 |
| B·C | (규칙) 필수 Interface와 선택 Capability 분리, 검증되지 않은 기능은 비활성, 새 Provider 추가 시 Core 변경 없음 | SPECIFIED_NOT_IMPLEMENTED | 마지막 것은 AT-022 그대로다 | P2 | P2-001 | 아니오 |
| —(Reference마다 다루는 provider가 다르다. 넷이 이 셋을 모두 다룬다는 뜻이 아니다) | (규칙) 초기 Provider: Claude Code, Codex CLI, Antigravity CLI | SPECIFIED_NOT_IMPLEMENTED | Runtime 명세와 P2 prompt의 몇 줄이 아직 "Gemini CLI"다 | P2 | P2-002–004. BL-163, BL-019 | 아니오 |

### Registry (§6)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| — | Scope: Personal, 권한 검증, 충돌 감지, Rollback | IMPLEMENTED_AND_VERIFIED | revision 단위다. 항목(어느 Skill, 어느 MCP) 단위가 아니다. 개인 범위의 데이터 유실 결함은 P1-003J가 고치는 중이다 | P1(끝남), 항목 단위는 P2 | P1-002, P1-003A–E. P2-015 | 4 |
| — | Scope: Organization | PARTIALLY_IMPLEMENTED | tenant 공용 범위가 있다. tenant 아래의 Organization 층은 없다 | P7(tenant 아래의 Organization 층). 지금 있는 공용 범위에 게시하는 client 도구는 BL-081의 target대로 P2다 | Organization 층: P7-001, BL-022. 공용 범위에 게시하는 도구: BL-081(P7-001의 일이 아니다) | Organization 층: [결정] BL-022(결정 전에는 만들지 않는다: task catalog의 P7-001 줄). 공용 범위에 게시하는 도구: [결정] BL-081 |
| A | 설치 현황 조회, Version 관리, 변경 Diff, 승인된 설정 동기화 | PARTIALLY_IMPLEMENTED | Worker와 범위마다의 revision 상태는 있다. 항목별 현황·version과 배포 전 승인은 없다 | P2 | P2-015. BL-077 | 4·8 |
| A(목록), D(MCP 읽기) | Registry: Skill, MCP Server, Plugin; 활성화 및 비활성화; Scope: Provider; Provider별 설정 변환; 호환되지 않는 설정 표시; Dry Run; (규칙) 실행 가능한 것의 출처·버전·권한·승인 | SPECIFIED_NOT_IMPLEMENTED | 파일은 뜻 없는 text로 다닌다. runtime의 실제 설정 directory에 쓰는 것이 없다. 실행 파일은 지금 모두 거절한다 | P2 | P2-015, P2-005. BL-076, BL-077 | 4·8. Provider별 설정 변환(BL-076): 소유자의 실제 Runtime 설정에 쓰는 검증은 7(써도 되는 directory의 범위와 되돌리는 방법이 정해진 뒤)이고, 변환의 변경은 merge 때 명시 승인이다. 임시 directory에서의 변환과 그 test에는 7이 필요 없다(task catalog의 P2-015 줄) |
| — | Registry: Prompt | SPECIFIED_NOT_IMPLEMENTED | evolution 명세가 version을 갖는 대상으로만 이름을 든다 | P2(목록·version), P6(승격) | P2-015, P6-002 | 4 |
| — | Registry: Subagent Template | SPECIFIED_NOT_IMPLEMENTED | AgentTemplate은 POL-009(P3)의 것이다 | P3 | P3-003 | 4 |
| A(scope 아홉) | Scope: Team, Project | SPECIFIED_NOT_IMPLEMENTED | 범위의 종류는 user와 tenant 둘이다 | P3(Project), P7(Team) | Project: P3-003. Team: P7-001, BL-022 | Project: 4. Team: [결정] BL-022(조직 계층의 결정 전에는 만들지 않는다: task catalog의 P7-001 줄)와 4 |
| — | Registry: Rule, Scope: Machine, 배포 대상 선택 | MISSING | 장비별 내용은 지금 범위가 아니라 제외다. 대상을 고르는 장치가 없다 | P2(Rule, Machine과 OS 조건), P3(대상 선택) | P2-015, P3-002 | 4 |
| A(목록·켜고 끄기) | Registry: Hook | REQUIRES_DECISION → ADR-039 결정 5 | 목록과 표시는 한다. 배포는 DISABLED_BY_POLICY | P2 | P2-015. BL-077 | 8은 배포에만 걸린다(P2-015의 범위 밖). 목록과 표시는 아니오 |

### 관측 (§7)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| — | ID: Tenant, Worker | IMPLEMENTED_AND_VERIFIED | 기록과 event에 있다. 내보내는 telemetry가 없어 그 attribute는 아니다 | P1(끝남) | P1-004A·B | 아니오 |
| — | ID: Project, Trace, Span | PARTIALLY_IMPLEMENTED | trace는 "등록 요청 → 그 Worker의 접속"만 잇는다. span은 debug log에만 있다 | P2(run까지), P3(판단·평가까지) | P2-013. BL-126 | 아니오(지금 있는 span·log·event 저장소로 run까지 잇는 범위). 장비 밖으로 내보내는 exporter·collector는 1 |
| — | ID: Provider | SPECIFIED_NOT_IMPLEMENTED | 초안 field | P2 | P2-001 | 아니오 |
| — | ID: Agent, Task, Attempt, Decision | SPECIFIED_NOT_IMPLEMENTED | P3의 entity다 | P3 | P3-002, P3-003. BL-126 | 4 |
| — | ID: Session | MISSING | AI 세션의 id가 없다. AEOS가 발급한다(native id는 Worker에 남는다) | P2 | P2-012 | 4 |
| D | 수집: 실행 시간, Model, Provider 오류 | SPECIFIED_NOT_IMPLEMENTED | 오류 분류의 장치(`telemetry`의 class)는 다시 쓸 수 있다 | P2 | P2-013 | 아니오 |
| — | 수집: Task 성공 및 실패, Retry 횟수, 승인 대기 시간, Agent 중단 및 복구 이력, 비용 및 사용량 | SPECIFIED_NOT_IMPLEMENTED | Task·budget은 P3다. P2는 세션 단위의 값까지 | P2(세션), P3(Task·budget) | P2-013, P3-001–003, P3-005 | 4 |
| D(token·tool), A·B(자원) | 수집: 첫 응답 시간, 마지막 활동 시간, Input·Output·Cache Token, Tool 실행 횟수, CPU 및 Memory 사용량 | MISSING | 어느 명세에도 없다. 계약 검사가 이름에 `token`이 든 field를 거절한다 | P2(지원 범위에서) | P2-013, P2-012 | 3·5 |
| D(화면에서만) | 값 구분: ACTUAL, ESTIMATED, UNKNOWN, UNSUPPORTED | SPECIFIED_NOT_IMPLEMENTED | 낱말은 명세에 있다(actual, estimated, unknown). 값에 붙여 저장하는 것이 없다. Reference 어느 것도 저장하는 값에 이 표시를 두지 않는다 | P2(어휘와 세션 값), P3(budget) | P2-001, P2-013, P3-002 | 아니오 |
| — | (규칙) Token 기반 추정값을 구독 결제 금액으로 표시하지 않음, 고카디널리티 ID를 Metric Label로 쓰지 않음 | SPECIFIED_NOT_IMPLEMENTED | 기존 문장과 같다. metric이 아직 없다 | P2 | P2-013 | 아니오 |
| — | (규칙) Credential·Secret·Prompt·Terminal 원문은 기본 수집하지 않음, 감사 기록과 Telemetry 분리 | PARTIALLY_IMPLEMENTED | 지금 있는 것에 대해서는 지켜지고 test가 본다. prompt와 terminal은 아직 없다. exporter가 생긴 뒤의 분리는 보지 못했다. 셋으로 갈라 읽는다(관측 명세): credential·secret·API key·OAuth token은 예외 없이 모으지 않고, 민감한 prompt는 지금의 redaction·전송 규칙을 따르고, terminal 내용의 기록만 별도 승인의 대상이다 | P2 | P2-013 | 아니오. terminal 내용의 기록을 켜는 것은 12. credential류의 수집은 승인 대상에도 없다 |
| — | (규칙) 수집 시스템이 멈춰도 실행은 멈추지 않음 | MISSING | exporter도 collector도 없어 멈출 것이 없다. 들일 때의 새 요구다 | P2 | P2-013 | 아니오(지금 있는 수집으로 보는 범위: 수집을 멈춰도 run이 끝난다는 test). exporter·collector를 들이는 것은 1 |

### Lifecycle과 health (§8)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| A·B·C·D(각자 3–6개의 상태) | CREATED, QUEUED, STARTING, RUNNING, WAITING_FOR_APPROVAL, RATE_LIMITED, AUTH_REQUIRED, COMPLETED, FAILED, CANCELLED, UNKNOWN | SPECIFIED_NOT_IMPLEMENTED | Task의 초안 상태에 같은 뜻이나 가까운 뜻이 있다(대응표는 Runtime 명세). 철자(`CANCELED`)와 승인 대기의 자리가 다르다 | P2 | P2-001(어휘), P2-012 | 4 |
| — | WAITING_FOR_MODEL, WAITING_FOR_INPUT, WAITING_FOR_TOOL, SUSPECTED_STALL, RECOVERING | MISSING | 어느 명세에도 없다 | P2(수집), P3(RECOVERING의 복구) | P2-012, P3-003, P3-005 | 4 |
| — | DISCONNECTED | PARTIALLY_IMPLEMENTED | Worker에 대해서만 있다(접속 여부, event). 세션에는 없다 | P2 | P2-012 | 아니오 |
| — | 장애: AI 사용량 제한, 사용자 승인 대기, 인증 만료, 종료된 작업의 결과 미수집, 반복적인 오류 및 재시도 | SPECIFIED_NOT_IMPLEMENTED | 명세가 분류로만 말한다 | P2(탐지의 근거), P3(복구) | P2-012, P3-003, P3-005 | 아니오 |
| D(terminal 글자의 정규식) | 장애: 장시간 Shell 대기, Subagent 응답 정체; (규칙) Process 생존과 실제 진행을 구분, 단순 Timeout·CPU만으로 강제 종료하지 않음 | MISSING | Worker 명세의 "timeout/kill escalation"이 반대쪽으로 읽힐 수 있었다(주를 달았다) | P2(근거와 표시), P3(watchdog) | P2-012, P3-005 | 아니오 |
| — | 장애: 임시 Lock 잔존, Worker 연결 단절 | PARTIALLY_IMPLEMENTED | AEOS 자신의 lock은 process와 함께 끝난다. agent의 run이 남긴 lock은 보지 않는다. stream의 단절과 재접속은 구현되고 검증됐다 | P2, P3 | P2-012, P3-003 | 아니오 |
| — | 장애: SSH 연결 종료 | NOT_APPLICABLE(작성 agent의 읽기다: 소유자에게 확인을 구한다) | 제품은 SSH를 쓰지 않는다(지시 §10: SSH는 개발용 접근 수단). 제품에서의 같은 일은 Worker 연결 단절이다. 다만 지시 §8은 이것을 장애 열 가지의 하나로 들었고, run 안에서 agent가 쓰는 도구가 SSH 연결을 잃는 일은 있을 수 있다: 그 경우를 따로 다룰지는 소유자의 답에 따른다 | — | —(backlog에 더할 항목 N-22) | [결정] 열려 있는 읽기다: 이 줄을 "해당 없음"으로 읽은 것이 맞는지와, run 안에서 agent의 도구가 SSH 연결을 잃는 경우를 따로 다룰지를 소유자가 확인한다(N-22: 소유자 결정) |
| — | (규칙) 외부 부작용이 불명확하면 무조건 재실행하지 않음 | SPECIFIED_NOT_IMPLEMENTED | 기존 문장과 같다(PRD, 연속성 명세) | P3 | P3-003, P3-005 | 아니오 |

### 화면 (§9)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| A·D | Overview, Machines / Workers, Configuration Sync | PARTIALLY_IMPLEMENTED | 세 화면이 있다. provider·세션·비용 card, capability·health·drain, dry run과 화면 안의 충돌 해결이 없다 | P2(provider·세션·장비 정보), 그 뒤 | P2-014, P3-008. BL-224, BL-106 | 아니오 |
| A·C | AI Providers | SPECIFIED_NOT_IMPLEMENTED | 명세의 `/providers` | P2 | P2-014. BL-116 | 아니오 |
| A·B·C·D | Active Sessions | MISSING | 명세에 route가 없다(가장 가까운 것이 run 하나의 `/runs/:id`). 새 route `/sessions` | P2 | P2-014 | 아니오 |
| A·C | Agents, Tasks, Runs, Approvals, Resources & Usage | SPECIFIED_NOT_IMPLEMENTED | 명세에 route가 있다. Runs의 최소(한 run의 timeline)는 P2 | P3(Runs의 최소는 P2) | P3-008, P2-014. BL-224, BL-103 | 아니오 |
| — | Projects | PARTIALLY_IMPLEMENTED | API는 구현됐고 화면이 없다 | P3 | P3-008. BL-112 | 아니오 |
| A·B·C·D | Terminal | SPECIFIED_NOT_IMPLEMENTED | 브라우저용 WebSocket endpoint도 terminal library도 없다. `/runs/:id`의 일부다 | P2 | P2-005. BL-024 | 2. 실제 terminal로 하는 단계는 7 |
| C·D | Git / Worktrees | MISSING | 화면이 명세에 없다. Task 화면과 run 화면의 일부로 둔다 | P3 | P3-008(data는 P3-003) | 아니오 |
| A | Skills, MCP Servers | MISSING | 화면이 명세에 없다. `/integrations`의 tab으로 둔다 | P2 | P2-015 | 아니오 |
| A | Plugins | SPECIFIED_NOT_IMPLEMENTED | 명세의 `/integrations` | P2 | P2-015, P2-005. BL-116 | 화면은 아니오. 8은 실행 파일의 배포에만 걸린다(P2-015와 P2-005의 범위 밖) |
| D | Observability | MISSING | 화면이 명세에 없다. run의 timeline에서 시작한다 | P2(최소), P6 | P2-013, P2-014, P6-004 | P2의 최소(run의 timeline)는 아니오. exporter·collector와 dashboard stack은 1 |
| — | Audit, Administration | PARTIALLY_IMPLEMENTED | 감사 기록과 그 검증 명령, tenant·역할의 API는 있다. 읽는 화면이 없다 | P3(감사), P7(구성원·조직) | P3-008, P7-001. BL-059, BL-112 | [결정] BL-059(감사 행을 읽는 길), BL-112(구성원 관리의 화면과 API), BL-022. 인증·권한이어서 merge 때 명시 승인 |
| — | (규칙) 한 화면에서 현재 상황 파악, 한국어 기본 + 향후 다국어, Desktop·Tablet·Mobile 반응형 | PARTIALLY_IMPLEMENTED | 장비와 설정에 대해서만 답한다. 글은 한 catalogue에 한국어로 있고 둘째 언어와 전환이 없다. tablet·mobile viewport의 test가 없다 | P2 | P2-014(viewport test 포함). BL-110, BL-111 | 아니오 |
| — | (규칙) Drill-down 장비 → Agent → Session → Task → Trace | SPECIFIED_NOT_IMPLEMENTED | 첫 단계만 있다 | P2(장비 → 세션 → run), P3(Agent·Task·Trace) | P2-014, P3-008. BL-126 | 아니오 |
| —(넷 다 hub의 권한 검사가 약하거나 없다) | (규칙) 브라우저는 Worker에 직접 명령하지 않고 모든 제어는 Control Plane을 거침 | IMPLEMENTED_AND_VERIFIED | 지금 있는 제어 셋(폐기, 등록 code, 되돌리기)에 대해 참이다. 새 제어(run의 시작·취소, terminal의 attach와 입력)도 예외 없이 Control Plane을 거친다: terminal 통로는 계약이 아직 없을 뿐이고, 브라우저가 Worker에 직접 붙는 길은 두지 않는다 | P1(끝남), 유지 | P1-004D, P1-005B. 새 제어마다 | 2(terminal의 계약) |
| — | (규칙) 독자적인 Enterprise UI | NOT_APPLICABLE | 설계의 제약이고 UI 명세의 것이다 | — | — | 아니오 |

### OS 기능과 구조 (지시 29 §2–§4, §6)

| Reference | 기능 | 기존 AEOS 구현 상태 | GAP | 반영 Phase | 관련 Task | 추가 승인 필요 여부 |
|---|---|---|---|---|---|---|
| A·B·C | 네트워크 및 재연결 | IMPLEMENTED_AND_VERIFIED | Linux(CI)와 macOS에서 검증. Windows에서는 돈 적이 없다. OS Adapter의 interface로 갈라 놓지는 않았다(OS의 신뢰 저장소·proxy 설정, 잠듦과 깨어남) | P1(끝남). interface와 Windows는 P2 | P1-001B·C·D. P2-001(interface), P2-006, P2-007 | 아니오 |
| A·B·C | Process 실행 및 종료, 환경변수 및 PATH 탐색, CLI 설치 및 버전 탐지 | PARTIALLY_IMPLEMENTED | git·gitleaks·DB 도구에 대해서만 있다. interface가 아니다. PATH에 Unix의 directory를 고정해 붙인다. Windows의 실행 파일 확장자와 shim을 다루지 않는다 | P2 | P2-001(경계), P2-006, P2-007 | 아니오 |
| B(Windows job object) | Process Tree 관리 | SPECIFIED_NOT_IMPLEMENTED | 어느 OS에도 없다. 명세는 "process group/job object"를 말한다 | P2 | P2-006, P2-007 | 아니오(표준 library로 안 되면 그때) |
| A·B·C·D | Shell 및 Terminal 관리, PTY / ConPTY | SPECIFIED_NOT_IMPLEMENTED | 없다. ConPTY는 어느 문서에도 이름이 없었다 | P2 | P2-005, P2-006, P2-007. BL-024 | 2 |
| — | 파일 경로 및 파일 권한 | PARTIALLY_IMPLEMENTED | 경로 규칙은 Windows를 넣고 만들었다. 권한 검사는 POSIX bit뿐이다(Windows에서는 모든 key 파일을 거절할 것이다) | P2 | P2-006, P2-007. BL-035 | 10 |
| — | 파일 변경 감지 | PARTIALLY_IMPLEMENTED | polling이다. 파일의 동일성은 macOS와 Linux에서만 읽는다 | P2 | P2-007. BL-187 | 아니오(polling과 표준 library로 하는 범위). 알림 library를 들이면 승인된 ADR에 없는 새 의존성이어서 명시 승인이다(AGENTS.md) |
| —(넷 다 자기 비밀을 0600 파일에 둔다) | Credential Storage | PARTIALLY_IMPLEMENTED | Worker key에는 바꿔 끼우는 Go interface(`KeyStore`)가 있다. 이 분석이 본 범위에서 그런 interface로 갈라 놓은 기능은 이것 하나다(directory lock과 파일 동일성은 build 제약 파일 쌍으로 갈려 있으나 OS Adapter의 interface는 아니다). 실제 OS 보관소에서는 어느 OS에서도 돌려 본 적이 없다 | P2 | P2-006, P2-007. BL-045 | 10. 실제 Keychain을 쓰는 검증은 [허락] BL-045(소유자 결정) |
| A·B | Background Service | SPECIFIED_NOT_IMPLEMENTED | launchd·systemd·Windows service 어느 것도 없다 | P2 | P2-006, P2-007. BL-049(소유자 결정 대기) | [결정] BL-049 |
| A·B | 시스템 자원 모니터링 | SPECIFIED_NOT_IMPLEMENTED | 없다 | P2(interface와, Worker 명세가 이미 적은 등록 때의 값), P3 | P2-006, P3-002 | 3(등록 때의 값을 넘는 것은 결정 전에 읽지 않는다) |
| — | Logging 및 Event 수집, Graceful Shutdown | PARTIALLY_IMPLEMENTED | stderr의 JSON log와 SIGINT·SIGTERM의 처리. Worker 쪽 event spool 없음. Windows service에는 stderr도 SIGTERM도 없다 | P2 | P2-006, P2-007, P2-012 | 아니오 |
| A·B | Worker 업데이트 및 Rollback | SPECIFIED_NOT_IMPLEMENTED | 없다. 기존 backlog에 이 일을 가진 항목이 없다(BL-051은 protocol version의 협상이고 다른 일이다) | P2(interface 계약과 OS별 부분: 원자적 교체, 이전 binary 보관, 재시작, 되돌리기. 시험용 binary로 검증). 서명·channel·배포·rollout은 결정 뒤 | P2-001(interface), P2-016. 새 항목 N-18 | 13(서명·channel·배포·rollout). 그 전에는 제품에 업데이트를 시키는 길을 두지 않는다 |
| B | (구조) OS Adapter와 AI Provider Adapter의 분리 | MISSING | OS Adapter라는 package가 없고 OS에 기대는 code가 네 package에 흩어져 있다 | P2 | P2-001, P2-006 | 아니오 |
| — | (협업) 공통 설정과 OS별 설정의 구분, 줄 끝의 정책 | MISSING | 범위에 OS 차원이 없다. 줄 끝은 그대로 저장한다 | P2 | P2-015, P2-007 | 아니오. 줄 끝의 정책이 저장된 revision의 내용을 바꾸면 소유자 결정(task catalog의 P2-007 줄). 새 table이 있으면 4 |
| B·C(amd64만) | (CI) Ubuntu·macOS·Windows의 build와 test matrix | PARTIALLY_IMPLEMENTED | Ubuntu(모든 job)와 macOS(PR의 Go test). Windows 없음 | P2 | P2-010 | 9 |

## 3. 보고 (지시 28 §13)

**기존 아키텍처 재사용 가능 범위.** 바꾸지 않고 그대로 쓴다: 장비의 등록과 신원(일회용 code, 내부 CA, 인증서 갱신과 폐기), 장비와 Control Plane 사이의 통로(mTLS gRPC stream, WSS fallback, heartbeat, 재접속 뒤의 replay, fencing, 남는 제어 update), capability 보고의 자리(`Hello`), registry의 저장·version·diff·rollback·충돌(서명된 Git revision, CAS 게시, 비밀 scan, 원자적 적용), 감사 기록(hash chain과 검증), 권한과 격리(역할과 action, session에서 정하는 tenant, RLS), console의 실시간 갱신(event 저장소와 SSE), trace id와 안전한 log, 외부 도구를 안전하게 돌리는 꼴(`gitexec`: 인자 배열, 만든 환경, 기한, 출력 한도, shell 없음), Worker key의 보관 interface, console의 틀과 e2e, Compose 배포와 검사. 조사의 보고로는 넷 가운데 어느 Reference도 명령마다의 정책, tenant 격리, 감사 기록을 갖고 있지 않고 권한은 약하다(A에 owner와 member의 구분이 있을 뿐이다: 위 표의 "사용자 및 Team 소속" 줄). 이 부분은 바꿀 까닭이 없다.

**신규 개발이 필요한 핵심 기능.** (1) Adapter 계약과 fake fixture, 그 아래의 OS Adapter(P2-001, P2-006). (2) 장비별 provider inventory와 인증 profile(P2-011). (3) 세션 모델과 단일 run의 제어 통로(P2-012). (4) 실제 provider 셋의 adapter(P2-002–004)와 사람이 하는 terminal attach(P2-005). (5) 최소 telemetry(P2-013). (6) provider·세션 화면(P2-014). (7) 설정 revision 위의 종류를 아는 registry(P2-015). (8) Windows native 구현과 provider × OS 검증, cross-platform 통합 test, CI matrix(P2-007–P2-010). (9) Worker 업데이트와 rollback의 OS별 부분(P2-016). P3 뒤: 여러 agent의 통합 관제와 승인·제어 화면(P3-008), backlog 처리의 자동화(P5-005), 플랫폼 인증(P7-005).

**P2 시작 전 확정해야 하는 계약.** [Runtime 명세](../specifications/RUNTIME.md) "P2-001이 고정할 계약"의 아홉 가지다: (1) 정의되지 않은 type 일곱과 필수·선택의 구분, (2) 지원 상태 다섯과 값 구분 넷, (3) 세션 상태 모델, (4) P2의 실행·취소가 다니는 길과 run을 보내기 전의 두 통제(직전의 인증서 상태 재확인, key 보호가 약하거나 확인되지 않은 Worker에 높은 위험의 run을 보내지 않는 것: ADR-013이 일을 내려보내는 때에 건 것), (5) Worker가 runtime과 capability를 보고하는 message, (6) 계약 검사와의 관계, (7) AuthenticationProfile과 credential 참조의 저장, (8) OS 경계(열다섯 기능 모두의 interface), (9) 선행 조건. 선행 조건은 네 가지로 갈린다(ADR-039 "선행 조건의 네 가지"): 계약을 고정하기 전에 있어야 하는 것은 P1 gate와 BL-017이다. BL-227(실제 환경에 대한 허락: ADR-039 목록 7의 두 꼴)은 실제 CLI 검증 단계와 소유자의 실제 Runtime 설정에 쓰는 검증 단계에만(뒤의 것은 써도 되는 directory의 범위와 되돌리는 방법이 정해진 뒤다. fake fixture 구현과 임시 directory에서의 변환에는 선행하지 않는다), BL-164(사람 없는 실행)는 P2-002·P2-003의 결과 뒤에 정해져 사람 없는 surface에만, BL-077은 실행 파일의 배포에만 선행한다. BL-019·BL-163은 P2-004의(P2-001에는 세 번째 provider의 snapshot 부분에만), P1-003J의 데이터 유실 수정과 BL-071은 adapter가 동기화 directory에 쓰기 시작하는 task의 선행이다.

**기존 Backlog와 중복되는 항목**(새 task를 만들지 않고 이었다. 항목마다 할 일은 [backlog 변경 목록](../../context/evidence/OPS-013/backlog_changes.md)):

| 지시의 기능 | 이미 가진 것 |
|---|---|
| Adapter 계약과 fake fixture, 세 provider의 연동 | P2-001–P2-004. BL-192, BL-019, BL-020 |
| Terminal consent, PTY, plugin quarantine, automation의 길 | P2-005. BL-024, BL-164, BL-165 |
| Provider별 설정 변환, 호환되지 않는 설정 표시 | BL-076(P2-015가 푼다. 소유자의 실제 Runtime 설정에 쓰는 검증은 BL-227의 허락 뒤이고 변환은 merge 때 명시 승인이다: task catalog의 P2-015 줄) |
| 실행 가능한 Skill·MCP·Hook의 승인과 동기화 | BL-077 |
| `/providers`, `/integrations` 화면 | BL-116 |
| 나머지 화면, `/overview`·`/workers`의 빈 곳, 둘째 언어 | BL-224 |
| 승인·중단 UI와 작업·attempt·승인 event | BL-103, BL-190 |
| trace로 실행·판단·평가 잇기 | BL-126 |
| metric, exporter·collector | BL-225 |
| sandbox, egress allowlist, redaction | BL-036, BL-012 |
| Worker의 OS service(Windows service 포함) | BL-049 |
| 일을 보내기 직전의 인증서 확인, 약한 Worker에 높은 위험의 일을 주지 않는 것 | BL-044, BL-050(P2의 단일 run에 해당하는 부분을 P2로 옮긴다) |
| 두 장비의 도구가 같은 파일을 번갈아 고쳐 쓰는 것 | BL-071(adapter가 동기화 directory에 쓰기 전) |
| 실제 OS key 보관소에서의 검증 | BL-045 |
| Windows와 Intel에서의 실행, Linux 실장비 | BL-035, BL-047 |
| routing·budget·동시성, lease·worktree·checkpoint, 장애 주입 | P3-002, P3-003, P3-005 |
| 배정과 취소를 남는 update로 | BL-061 |
| event 종류별 schema | BL-024, BL-107, BL-220 |
| tenant 만들기와 구성원 화면, Organization → Team과 SSO | BL-112, BL-022, P7-001 |
| CI에 job 더하기, 접근성 | BL-110, BL-111 |
| 실제 provider를 부르기 전의 소유자 인증·승인, 소유자의 실제 Runtime 설정에 쓰는 검증의 허락 | BL-227(두 꼴: ADR-039 목록 7) |

**P1 완료 일정에 미치는 영향.** 없다. P1의 범위, P1-GATE, P1-003J, 열려 있는 PR은 건드리지 않았다. 이 작업은 문서와 계획이고 P1의 code와 gate 보고서를 고치지 않는다. P2의 구현은 P1 gate 뒤에 시작한다.

**기존 로드맵 변경 여부.** Phase의 순서와 gate는 그대로다. 달라진 것: (1) P2의 범위가 늘었다 — OS Adapter와 Windows native(소유자가 BL-035의 Windows 작업을 P7에서 P2로 옮기는 것을 명시 승인했다), provider inventory, 세션 모델과 run 제어, 최소 telemetry, provider·세션 화면, 종류를 아는 registry, CI matrix. (2) 실행·취소·상태 수집이 P2로, 배정·복구·재할당은 P3에 남았다. (3) P3에 통합 관제 화면과 OS capability를 보는 routing, P5에 backlog 처리 자동화, P7에 플랫폼 인증이 더해졌다. **로드맵의 P2 기간 추정(3–4주)은 이 범위를 넣기 전의 것이고 다시 추정하지 않았다**: P2에 들어갈 때의 계획이 다시 잡는다.

## 4. 플랫폼 검증 상태 (살아 있는 표. 여기 한 곳에만 있다)

상태의 뜻과 필요한 증거는 [ADR-040](../adr/ADR-040.md) 결정 7이다. 칸에는 증거가 받치는 가장 강한 상태 하나와 그 검증이 보지 않은 것을 적는다. **표의 상태가 받쳐 주지 않는 플랫폼을 지원한다고 적지 않는다.**

값의 기준: main `cb37a8b`, 2026-12-24.

**Go binary**(Worker와 Control Plane):

| 플랫폼 | Worker | Control Plane |
|---|---|---|
| macOS arm64 | PHYSICAL_DEVICE_VERIFIED — 실제 Mac 두 대의 실행(P1 gate 보고서의 기준 16)과 CI의 `macos arm64 (go)`. 보지 않은 것: OS key 보관소(파일 보관만: BL-045), LAN의 직접 연결(tunnel이었다: BL-048, BL-184) | PHYSICAL_DEVICE_VERIFIED — 개발 Mac에서 native binary로(gate smoke의 증거). 두 Mac 실행의 Control Plane은 container였다(아래 줄) |
| macOS amd64 | BUILD_VERIFIED | BUILD_VERIFIED |
| Linux amd64 | CI_VERIFIED — job `linux amd64 (integration)`(Worker 둘의 gate smoke)와 `linux amd64 (compose)`. 실제 장비에서는 돌려 보지 않았다. 세션 없는 Linux amd64의 장비로는 NAS가 기록되어 있고 그것이 이 검증에 맞는지와 써도 되는지는 소유자의 결정이다(BL-047의 그 부분, N-11의 (다): "장비가 없다"고 적지 않는다 — ADR-040 한계 6). desktop이 있는 Linux 실장비는 없다(장비 대기: BL-047의 장비 부분) | CI_VERIFIED — job go, integration, e2e, compose |
| Linux arm64 | BUILD_VERIFIED | VM_VERIFIED — Apple Silicon Mac의 Docker Desktop이 돌리는 Linux VM 안의 Compose(두 Mac 실행). 근거와 한계는 ADR-040 한계 4 |
| Windows amd64 native | BUILD_VERIFIED — **구현 없음**: build와 vet만 지난다. key 파일 검사, 설정 lock, 파일 동일성, PATH가 Windows의 것이 아니다(ADR-040 결정 5) | BUILD_VERIFIED — 구현 없음(같은 까닭) |
| Windows arm64 native | BUILD_VERIFIED — 구현 없음 | BUILD_VERIFIED — 구현 없음 |
| Windows WSL2 | NOT_VERIFIED — Linux binary를 WSL2에서 돌린 적이 없고, 보고로 Linux와 가를 수 없다 | NOT_VERIFIED |
| container의 Control Plane | 해당 없음(Worker는 native다: POL-002) | Docker의 Linux amd64 host: CI_VERIFIED(job compose). macOS arm64의 Docker Desktop: PHYSICAL_DEVICE_VERIFIED(두 Mac 실행). Podman, Synology NAS, Windows의 Docker Desktop: NOT_VERIFIED |

BUILD_VERIFIED의 증거(여섯 대상 모두): `GOOS=<os> GOARCH=<arch> CGO_ENABLED=0 GOFLAGS=-mod=readonly go build ./...`와 `go vet ./...`가 `cb37a8b`에서 exit 0([기록](../../context/evidence/OPS-013/cross_build.txt)).

**console.** console은 사실 셋이 따로다: (1) web build가 돌았는가, (2) 그 결과가 그 플랫폼의 Control Plane binary에 들어 있는가(placeholder가 아니다), (3) 그 OS의 브라우저에서 화면을 실제로 써 보았는가. **Go의 cross build는 셋 가운데 어느 것도 증명하지 않는다**: `go build ./...`는 web build를 돌리지 않고, console을 만들지 않은 checkout에서는 placeholder만 넣고도 compile되며, 브라우저와 무관하다. 그래서 그 증거밖에 없는 칸은 NOT_VERIFIED다.

| 플랫폼 | web build가 돌았다 | binary에 들어 있다(placeholder 아님) | 그 OS의 브라우저에서 써 보았다 |
|---|---|---|---|
| macOS arm64 | PHYSICAL_DEVICE_VERIFIED — 개발 Mac의 `make web-dist`(P1-004D·P1-006의 증거) | PHYSICAL_DEVICE_VERIFIED — `make test-e2e`가 web build 뒤에 만든 실제 binary의 화면을 쓴다 | PHYSICAL_DEVICE_VERIFIED — 개발 Mac의 Playwright e2e. 보지 않은 것: headless Chromium 하나와 desktop viewport 하나뿐이다(Safari·Firefox 없음: BL-110). 두 Mac 실행은 브라우저가 아니라 `curl`이었다 |
| macOS amd64 | NOT_VERIFIED | NOT_VERIFIED | NOT_VERIFIED |
| Linux amd64 | CI_VERIFIED — job `linux amd64 (go, web, docs)` | CI_VERIFIED — job e2e와 compose(Compose smoke가 container의 Control Plane이 화면을 내는지 본다) | CI_VERIFIED — job e2e(headless Chromium, desktop viewport) |
| Linux arm64 | NOT_VERIFIED — Linux arm64에서 web build를 돌린 적이 없다(Compose에 넣은 화면은 macOS arm64 host에서 build했다) | VM_VERIFIED — Docker Desktop의 Linux VM 안 Compose의 Control Plane이 화면을 낸다(Compose smoke의 확인, 두 Mac 실행은 `curl`). 한계는 ADR-040 한계 4 | NOT_VERIFIED |
| Windows amd64 native | NOT_VERIFIED | NOT_VERIFIED | NOT_VERIFIED |
| Windows arm64 native | NOT_VERIFIED | NOT_VERIFIED | NOT_VERIFIED |
| Windows WSL2 | NOT_VERIFIED | NOT_VERIFIED | NOT_VERIFIED |
| mobile·tablet 브라우저(responsive web) | 해당 없음 | 해당 없음 | NOT_VERIFIED — 브라우저 test는 desktop viewport 하나다 |

**남은 검증과 그 backlog 항목.** 표에서 아직 보지 않은 것마다 항목이 하나 있고, 그 항목이 열리는 조건이 있다. "장비 대기"는 **가지지 않은 장비**가 있어야 하는 것만이다(Phase gate를 막지 않는다: ADR-040 결정 8). 나머지는 장비 대기가 아니다. N-번호는 [backlog 변경 목록](../../context/evidence/OPS-013/backlog_changes.md)의 새 항목이다.

| 남은 검증 | 구분 | backlog 항목 | 열리는 조건 |
|---|---|---|---|
| macOS의 실제 Keychain에서 Worker key의 보관과 갱신 | 가진 Mac으로 할 수 있다. 소유자의 장비의 login keychain을 쓰는 일이어서 소유자 결정 | BL-045 | 소유자의 답. P2-006의 검증 |
| 실제 NAT·LAN을 거친 직접 연결 | 가진 Mac으로 할 수 있다. LAN에 listener를 여는 단계는 소유자 결정 | BL-048, BL-184 | BL-184는 소유자의 답 |
| macOS arm64의 console을 Safari·Firefox에서 | 가진 Mac으로 할 수 있다. 소유자 결정 | BL-110 | 소유자의 답 |
| Linux arm64 Worker를 VM에서 | 가진 환경으로 할 수 있다(Mac의 Docker Desktop이 돌리는 Linux VM). 장비 대기 앞의 단계다 | N-19 | P2-006이 끝난 뒤, P2-008 |
| desktop이 있는 Linux 실장비의 Worker(Secret Service) | **장비 대기**(desktop이 있는 Linux 실장비가 없다) | BL-047의 장비 부분, BL-045의 Linux 부분 | 장비가 생길 때. 늦어도 P7-005 |
| 세션 없는 Linux amd64에서의 Worker(0600 보관, 등록, 접속, 설정 적용)를 실제 장비에서 | **장비는 기록되어 있다**: ADR-022가 NAS를 Linux x64 장비로 적는다(appliance OS, kernel 4.4, runner는 그 위의 container에서 돌았다). 그 장비가 이 검증에 맞는지와 써도 되는지는 열려 있고 소유자의 결정이다. 장비 대기로 적지 않는다: 맞지 않거나 쓰지 않기로 하면 그때 장비 대기가 된다. hosted runner에서의 실행(CI_VERIFIED)이 그 앞의 단계다 | BL-047의 세션 없는 Linux 부분, N-11의 (다) | 소유자의 답 |
| Linux arm64 실장비의 Worker와 Control Plane, Linux arm64에서의 web build와 브라우저 | hosted runner에 label이 있으면 CI가 먼저다(P2-010이 확인). 실장비는 **장비 대기**(Linux arm64 실장비가 없다) | N-09 | P2-010의 확인. 실장비는 장비가 생길 때 |
| macOS amd64(Intel)에서의 실행과 console의 세 칸 | hosted runner에 label이 있으면 CI가 먼저다(P2-010이 확인). 실장비는 **장비 대기**(Intel Mac이 없다) | N-09 | P2-010의 확인. 실장비는 장비가 생길 때 |
| Windows amd64: Worker의 구현과 hosted runner에서의 실행 | 가진 환경으로 할 수 있다(구현과 CI). 장비 대기가 아니다 | BL-035의 구현 부분, N-02·N-03·N-06, N-13, N-27(terminal의 library: 소유자 결정) | P2-007, P2-010 |
| Windows amd64 실장비의 Worker와 실제 provider 로그인 | **장비 대기**(Windows 실장비가 없다) | N-15 | 장비가 생길 때. 늦어도 P7-005 |
| Windows arm64에서의 실행 | hosted runner에 label이 있으면 CI가 먼저다. 실장비는 **장비 대기**(Windows arm64 장비가 없다) | N-10 | P2-010의 확인. 실장비는 장비가 생길 때 |
| Windows WSL2에서의 Worker, WSL2를 Linux와 가르는 보고 | 보고의 구현은 가진 환경으로 한다. 실제 WSL2는 **장비 대기**(Windows 장비가 없다) | N-08, N-15 | P2-008. 실제 WSL2는 장비가 생길 때 |
| Windows에서 console의 세 칸(web build, 내장, 브라우저) | web build와 내장은 hosted runner로 할 수 있다. 브라우저는 P2-010이 hosted runner에서 되는지 확인한다 | N-20 | P2-010 |
| Podman에서의 Control Plane | **software다. 장비 대기가 아니다**: 가진 Mac이나 hosted runner에 설치하면 된다. 새 도구를 들이는 일이어서 그 task가 승인을 청한다 | N-11의 Podman 부분 | Podman을 배포 대상으로 내세우기로 할 때. 늦어도 P7-005. gate를 막는 조건은 아니다(지시 29 §1 "고려한다") |
| Synology NAS에서의 Control Plane | **장비는 있다**(소유자 지시 26과 ADR-022가 NAS를 기록한다). 그 장비를 이 검증에 써도 되는지가 소유자의 결정이다: 사전 허락이 필요하다. 장비 대기가 아니다 | N-11의 NAS 부분 | 소유자의 답 |
| Windows의 Docker Desktop에서의 Control Plane | **장비 대기**(Windows 장비가 없다) | N-15 | 장비가 생길 때 |
| OS가 다른 실제 두 장비 사이의 동기화·routing·failover·인계 | **장비 대기**(macOS와 다른 desktop OS의 실장비가 없다). hosted runner의 fixture가 먼저다(P2-009) | N-16 | 장비가 생길 때 |
| mobile·tablet viewport에서의 화면 | 가진 환경으로 할 수 있다(e2e의 viewport) | N-14 | P2-014 |
| 실제 mobile·tablet 기기에서의 화면 | 시험에 쓸 수 있는 기기가 있는지 이 저장소에 기록이 없다. 있으면 장비 대기가 아니고 소유자가 쓸 기기를 정해 주는 일이다. 없으면 장비 대기다 | N-17 | 소유자가 기기를 정할 때 |
| 두 Mac에서의 실제 provider smoke | 가진 Mac으로 한다. P2 gate의 필수 기준이다. 실제 호출의 허락이 먼저다 | BL-020, BL-227 | 소유자의 답(BL-227) |

**장비가 없는 것은 다음뿐이다**: desktop이 있는 Linux 실장비, Linux arm64 실장비, Intel Mac, Windows amd64·arm64 장비(WSL2와 Windows의 Docker Desktop이 여기에 딸린다), macOS와 다른 desktop OS의 장비와의 조합. NAS는 있고(Linux x64 장비로 기록되어 있다: Control Plane의 container 검증과 세션 없는 Linux의 Worker 검증에 그것이 맞는지와 써도 되는지는 소유자의 결정이다), Podman은 장비가 아니다. mobile·tablet 기기는 있는지 기록이 없다.

## 5. Reference 요약

네 저장소를 2026-12-24에 받아 읽기만 했다. 설치·build·실행하지 않았고, 저장소 안의 AI용 지시 파일은 따르지 않았다. **아래는 조사의 보고를 받아 적은 것이다.** 분석한 commit, 읽은 파일과 읽은 범위, 내부 동작, 장점과 한계, 생각마다 AEOS가 채택했는지와 그 근거는 [Reference 분석](REFERENCE_ANALYSIS.md)에 있다(소유자 지시 32의 보완). "없는 것"은 "조사가 보지 못한 것"이고, license의 표기는 분석한 commit의 `LICENSE` 파일이 적은 것이며 재사용하기 전에 따로 확인한다(우리는 어느 code도 가져오지 않는다). 아무것도 실행하지 않았다: 아래의 "돈다", "한다"는 code와 문서를 읽은 것이다. CLI의 어느 수단이 공급자가 공식으로 지원하는 것인지는 이 조사에서 공급자의 문서로 다시 확인하지 않았다: 아래의 그런 말은 P2가 확인할 단서이고, Reference가 어떤 수단을 쓴다는 것은 그것이 공식이라는 근거가 아니다. **어느 프로젝트의 code, protocol과 schema의 정의, 화면의 글, asset도 이 저장소에 넣지 않고, 그 식별자를 AEOS의 API로 옮기지 않는다**(ADR-039 결정 2). Reference 분석이 적은 파일·type·함수의 이름은 어디를 읽었는지를 가리키는 말이다.

| | Repository | 분석한 commit | License(`LICENSE` 파일이 적은 것) | 상세 |
|---|---|---|---|---|
| A. Overseer | https://github.com/ErzenXz/overseer | `fbd1e44ad0363873aa3e8a161528e6ef4bf260d3` | MIT | [Reference 분석](REFERENCE_ANALYSIS.md) 1절 |
| B. Trizano | https://github.com/1molchuan/Trizano | `1fc7704136b035a72a1bf803bf98284cc00fb589` | AGPL-3.0("only"인지 "or later"인지는 조사가 찾지 못했다) | 같은 문서 2절 |
| C. Paseo | https://github.com/getpaseo/paseo | `6de7255c6edc0fae0cf61a1e425be701e70c9995` | Apache-2.0(네 줄의 머리말 뒤) | 같은 문서 3절 |
| D. Agent Dashboard | https://github.com/dustinblack/agent-dashboard | `03580f33aaa40baca50af746ec0b31afe30c8943` | Apache-2.0 | 같은 문서 4절 |

| | 실제로 있는 것 | License | 가져오는 생각 | 하지 않는 것과 까닭 |
|---|---|---|---|---|
| **A. Overseer** | Go binary 하나(hub, 장비 agent, CLI). 장비 목록과 실시간 지표("읽지 못한 지표"를 따로 적는다), CLI 탐색과 version, 인증 상태 셋(확인됨·로그아웃·모름), 세션 상태 여섯, 승인과 질문, 장비별 확장 목록(종류 열 × 범위 아홉), 요금제 한도의 창, web terminal, 스스로 갱신하고 실패하면 되돌리는 updater. 없는 것: tenant, OpenTelemetry, 그룹·tag·drain, 명령별 정책(README의 "viewer" 역할은 권한 code에 없다) | MIT | "증거 없이 로그아웃이라고 하지 않는다"(모르면 모름), 읽지 못한 값을 0으로 보이지 않는 것, 확장 목록에서 "요청은 목록에 있는 것만 건드린다", 요금제 한도를 창으로 나타내는 것, 믿지 못할 입력을 울타리로 싸는 것 | 문서화되지 않은 CLI 내부 통신에 기대는 것과 `-p`를 기본으로 쓰는 것(우리는 기본 off다). 계정 e-mail을 hub에 보내는 것(우리는 상태와 참조만). 구성원 누구나 어느 장비에서든 명령을 돌리는 약한 권한. hub에 두는 비밀. 설치 script를 내려받아 바로 돌리는 것 |
| **B. Trizano** | Go로 쓴 hub와 node(화면은 TypeScript). node 정보(kernel, CPU, build), CLI 탐색(로그인 shell과 registry의 PATH까지), 작은 필수 interface와 선택 capability를 따로 두는 adapter, 값싼 탐색과 비싼 probe(CLI version마다 cache)의 구분, 세션 상태 셋과 "주의" 표시, 장비 사이 인계는 글로 된 문맥으로 새 세션을 시작하는 것, **Windows의 job object로 process tree를 끝내는 것**, WSL2 배포판을 별도 node로 다루는 것, 실제 Windows node를 CI에서 끝까지 돌리는 것. 없는 것: 권한(로그인한 기기는 모두 관리자), 명령별 정책과 감사, OpenTelemetry, container 배포 | **AGPL-3.0** | **생각만, 예외 없이.** 필수와 선택을 가르는 구조, 탐색을 둘로 가르는 것, OS에 기대는 것을 작은 package 뒤에 build 제약 파일 쌍으로 두는 것, process tree의 끝을 OS별로 달리하는 것, 인계는 문맥으로 다시 시작하는 것 | code·proto·schema·화면을 옮기지 않는다(copyleft: 별도 승인 없이는 어느 조각도). 지원 여부를 "interface가 있다/없다"로만 나타내는 것(우리는 다섯 값). CLI의 기록 파일과 DB를 읽어 세션을 찾는 것. 실험 표시가 붙은 수단. 사용자의 CLI 설정에 쓰는 것. hub가 서명 없는 binary를 장비에 밀어 넣는 것 |
| **C. Paseo** | TypeScript의 장비 daemon과 app(Go 없음). provider마다의 adapter(필수 method, 선택 method, capability flag), 완전하지 않음을 표시하는 model 목록, 불투명한 재개 handle, event 종류와 timeline 항목, 종류가 있는 허락 요청, provider를 설정으로 더하는 꼴, 덧붙이는 권한 아홉, 저장소가 선언하는 worktree의 준비와 정리. 조사의 관찰로는 넷 가운데 저장소의 활동이 가장 많았다(기준과 수치는 기록하지 않았다). 없는 것: Control Plane(client가 장비 daemon에 직접 명령한다), tenant, OpenTelemetry | Apache-2.0(머리말이 붙어 있다) | capability를 flag로 선언하는 것, "목록이 완전하지 않다"는 표시, 재개 정보를 불투명한 handle로 다루는 것, 허락 요청에 종류를 두는 것, core를 고치지 않고 provider를 더하는 설정의 꼴, mode는 provider의 id 그대로 두고 그 위에 중립적인 종류를 얹는 것 | **CLI의 credential 보관소를 읽어 공급자의 문서화되지 않은 endpoint를 부르는 것**(우리 정책의 정반대다). provider 비밀을 daemon에 저장하는 것. 권한 확인을 건너뛰는 설정으로 CLI를 띄우는 것. Control Plane을 거치지 않는 명령. 지원 여부의 표현이 넷으로 갈린 것. 상용이 아닌 provider의 동봉 |
| **D. Agent Dashboard** | Python의 hub와 host daemon. OpenTelemetry pipeline이 아니라 **daemon마다의 작은 OTLP 수신기**이고 저장하거나 내보내지 않는다. CLI마다 telemetry가 실제로 무엇을 주는지의 기록(그들의 조사: Claude Code는 token·비용·활동 시간의 metric을 내보낸다, Codex는 설정 파일로만 켠다, Antigravity CLI는 내보내지 않는다), provider를 선언으로 적는 profile, 비용이 "CLI가 보고한 것"인지 "token에서 추정한 것"인지를 화면에서 가르는 것, terminal(PTY)로 TUI를 돌리는 것. 없는 것: 역할, 감사, 구조화된 취소·승인·결과 수집, Windows | Apache-2.0 | CLI가 스스로 내보내는 telemetry를 Worker의 loopback에서 받는 길(공급자가 문서화한 수단인지 확인한 뒤), provider마다 telemetry capability를 따로 적어야 한다는 것, 누적 값과 "지금의 context 크기"를 가르는 것, 보고된 비용과 추정 비용을 가르는 것 | 세션 id를 service 이름에 넣어 잇는 것(끝없이 늘어나는 값이 metric의 차원이 된다). terminal 글자를 정규식으로 읽어 승인 대기를 아는 것. 브라우저에서 고정 가격표로 계산한 금액을 보고된 비용과 같은 자리에 보이는 것. 사용자의 설정 파일을 고치는 것. 평문 token으로 하는 장비 인증 |

**재확인으로 고친 것과 이 표의 한계**(소유자 지시 32의 보완. 조사가 네 저장소를 같은 commit에서 다시 읽었다).
- 조사의 작업 기록에서 재확인과 달랐던 곳은 셋이고 [Reference 분석](REFERENCE_ANALYSIS.md)의 부록에 있다. 그 셋을 위 표에 대어 보았다: 표가 그대로 되풀이한 문장은 없어서 표의 글은 고치지 않았고, 여기에 적어 둔다. (1) Agent Dashboard의 agent 상태 값은 둘이 아니라 셋이다(`active`, `closed`, `stopped`). (2) Overseer에 대해 조사가 근거의 위치로 적은 파일 가운데 연 기록이 없는 것이 있다(목록은 그 문서 1.7). A 줄의 서술 가운데 어느 것이 그 파일들에 기대는지는 이 저장소의 기록으로 가릴 수 없다: 그 기능을 구현하는 task가 다시 읽는다. (3) Paseo의 `plugins/` 아래 directory는 21개이나 그것들이 모두 기본 내장인지는 확인되지 않았다. 위 표는 그 수를 적지 않았다: "provider를 설정으로 더하는 꼴"만 적었다.
- **B와 C의 줄은 대부분 위임한 조사의 보고에 기댄다**(조사 agent가 직접 열지 않은 파일. 그 문서의 ◇). B 줄의 "세션 상태 셋과 '주의' 표시", "WSL2 배포판을 별도 node로 다루는 것", "실제 Windows node를 CI에서 끝까지 돌리는 것"과 C 줄의 "저장소가 선언하는 worktree의 준비와 정리"가 그런 서술이다: 직접 확인된 것으로 읽지 않는다.
- **"가져오는 생각" 열과 Reference 분석의 판정이 다른 생각이 넷 있다.** 이 열은 처음 조사의 요약이 "가져온다"고 적은 것이고, AEOS의 결정 문서에 대어 본 판정은 Reference 분석의 8항이다: 둘이 다르면 8항이 기준이다(ADR-039의 "기준이 있는 곳은 하나씩이다"). 넷은 A의 "믿지 못할 입력을 울타리로 싸는 것"(Overseer 참-10)과 "요금제 한도를 창으로 나타내는 것"(Overseer 참-7), C의 "허락 요청에 종류를 두는 것"(Paseo 참-4), D의 "누적 값과 '지금의 context 크기'를 가르는 것"(Agent Dashboard 참-5)이다. 넷 다 8항에서는 "대응하는 결정 없음"이다(참-7과 참-4는 "갈림"인 줄의 그 부분): 그 생각을 싣는 AEOS의 결정이 없고, 이 열에 적혀 있다는 것이 그것을 채택된 것으로 만들지 않는다. 이 열의 생각 가운데 8항에 같은 이름의 줄이 없는 것도 있다(B의 build 제약 파일 쌍, C의 provider를 더하는 설정의 꼴과 mode 위의 중립적인 종류): 8항은 조사 기록의 6항에서 뽑았고 이 열은 처음 요약에서 왔다. 그것들에 대한 판정은 8항에 없다.
- 재확인이 새로 적은 관찰 둘(고친 것이 아니다): Overseer의 장비 쪽은 hub와의 연결이 끊긴 동안 생긴 event를 buffer 없이 버린다(그 문서 1.5). Paseo의 architecture 문서는 code보다 뒤처진 곳이 있다(그 문서 3.7).

**넷을 함께 보아 얻은 것.** (1) 쓸 만한 셋(A·B·C)은 CLI를 terminal 글자가 아니라 표준 입출력의 구조화된 통신으로 다룬다. (2) 그 셋 모두 어딘가에서 공식이 아닌 것에 기댄다: 우리 adapter는 수단마다 공식 여부를 확인하고 확인 전에는 UNVERIFIED로 둔다. (3) "외부에서 시작한 세션을 공식 수단으로 지켜보기만 하는" 기능은 넷 어디에도 없다. (4) 다섯 지원 상태와 "실제 값인가 추정인가"를 저장하는 표시는 넷 어디에도 없다: AEOS가 새로 만든다. (5) Windows native는 A·B·C가 WSL2 없이 돈다. arm64를 CI에서 실제로 돌리는 곳은 없고, 자기 비밀을 OS 보관소에 두는 곳도, 진짜 Windows service를 설치하는 곳도 없다. (다섯 모두 조사가 code와 문서에서 읽은 것이다: 실행해 본 것이 아니고, "없다"는 조사가 보지 못했다는 뜻이다.)

## 6. Reference E: Claude Code Agent Monitor (2026-12-24, 소유자 지시 35로 더했다)

소유자 지시 35([원문](../../context/audits/2026-12-24_OWNER_INSTRUCTION_35.md))가 Claude Code Agent Monitor를 다섯째 공식 Reference(E)로 더했다. **이 절은 1–3절과 5절의 시점 기록을 고치지 않고 그 뒤에 더한 것이다.** 2절의 "Reference" 열의 글자는 A–D 그대로이고, 5절의 "네 저장소"와 "넷"은 A–D에 대한 그때의 기록이다. **이 절은 어느 기능의 "기존 AEOS 구현 상태"도, 반영 Phase도, 관련 task도, 추가 승인의 여부도 바꾸지 않는다**: Reference에 어떤 기술이 있다는 것은 AEOS의 구현 상태의 근거가 아니다.

조사 agent가 E의 저장소를 받아 읽기만 했다. 설치·build·실행하지 않았고 E의 test도 실행하지 않았으며, README와 문서는 읽지 않았고(source와 test만), 저장소 안의 AI용 지시 파일은 열지 않았다. 분석한 commit, 읽은 파일과 깊이, 내부 동작, 생각마다의 판정과 근거, 확인하지 못한 것은 [Reference 분석](REFERENCE_ANALYSIS.md) 5절에 있다. 독립 리뷰 1차 뒤(2026-12-24)에 작성 agent가 그 절의 판정과 이 절이 기대는 문장의 source를 같은 commit에서 다시 읽고 고쳤다(읽기만 했다. 읽은 범위는 그 절의 5.2). 2차 뒤에는 리뷰가 든 자리를 더 읽고, 이 절의 E에 대한 문장을 읽은 줄이 받치는 만큼으로 낮췄다. 3차 뒤에는 그 절의 5.4와 5.5를 다시 적었고(판정이 기대는 서술만 남겼다), 이 절에서는 원격에서 밀어 넣은 것이 놓이는 곳과 다시 뜰 때 맞춰 보는 것의 수를 그것에 맞췄다. 4차 뒤(2026-12-25)에는 이 절의 E에 대한 문장마다 그 절의 5.4의 문장이 지닌 한정과 자리의 수를 그대로 지니는지를 대어 보고 고쳤다: 사용량의 줄(scan이 하는 일과 값의 출처), 수집이 멈춰도의 줄("CLI를 막지 않는다"는 E의 주석의 말이다), E의 표(hook token이 막는 조건, 비용의 구분). 아래의 "참-n", "피-n"은 그 절의 줄이다. E의 code, schema, 화면의 글과 asset은 이 저장소에 넣지 않는다(ADR-039 결정 2).

| | Repository | 분석한 commit | License(`LICENSE` 파일이 적은 것) | 상세 |
|---|---|---|---|---|
| E. Claude Code Agent Monitor | https://github.com/hoangsonww/Claude-Code-Agent-Monitor | `d0af34a68472921bd7e1689a67d2e2a1702800aa` | MIT | [Reference 분석](REFERENCE_ANALYSIS.md) 5절 |

| | 실제로 있는 것 | License | 조사가 쓸 만하다고 본 생각 | 하지 않는 것과 까닭 |
|---|---|---|---|---|
| **E. Claude Code Agent Monitor** | Node process 하나와 React client. Claude Code의 설정에 hook 여덟을 적어 **사용자가 따로 돌리는 CLI**의 event를 받는다. Codex의 hook도 받는다: rollout 파일을 찾지 못한 Codex session의 prompt·tool 호출·끝의 event는 hook의 payload에서 만들고, 그 session의 파일을 찾고 제목을 붙이고 수명을 맞추는 데에는 파일 system, Codex home의 색인 파일, process 목록을 쓴다. session과 agent(main, subagent)의 상태, "기다림"의 이유와 그것을 푸는 규칙, hook이 준 종류 값에 의한 분류, 사용량의 중복 제거와 그때까지의 최댓값을 지키는 총량, 저장된 상태를 고쳐 적는 watchdog(읽은 범위에서 process를 끝내거나 다시 시작하는 호출은 보지 못했다), dashboard가 다시 뜰 때 저장된 상태를 실제에 맞춰 보는 것, 알림 규칙, agent의 tree·Kanban·분석 화면, CLI를 직접 띄우는 기능. 접근 통제는 loopback에만 여는 기본값과 선택인 공유 token 셋이다. 자료가 들어오는 경우는 넷이고(첫째는 다른 기계가 끼지 않는다) 받은 것이 놓이는 곳이 경우마다 다르다: local hook의 POST(CLI가 도는 기계의 DB), 환경 변수로 정한 다른 기계의 dashboard로 가는 hook의 POST(같은 경로다. 받는 쪽은 hook token이 정해져 있을 때만 그 token으로 막는다. **E의 code가 tool의 입력과 subagent의 prompt를 읽는 그 payload가 받는 쪽 기계의 DB에 저장된다**), 자기 token이 정해져 있어야 받는 전용 경로로 밀어 넣기(경로가 둘이다. 묶음은 받는 쪽의 DB에 쓰고, **transcript의 조각은 받는 쪽 기계의 파일에 덧붙인다**: 그 파일에서 DB의 파생 자료를 맞추는 것은 그 뒤의 동기화다. hook token이 정해져 있으면 그 guard도 지나야 한다), 그 기계의 SSH에 인증을 맡기는 끌어오기(머리말에 따르면 원격의 파일을 끌어오는 쪽에 복사하고 거기서 읽어 그쪽의 DB에 행을 만든다). 읽은 범위에서 보지 못한 것: 사용자·역할·tenant·장비별 신원·감사의 모델, 공통 adapter의 계약과 capability의 표시, event의 순번과 유실의 탐지, 실제 비용과 추정 비용의 구분(사용량 table의 정의와 비용을 돌려주는 줄에서), 복구(다시 시작, 재할당), checkpoint를 남기는 인계, OpenTelemetry | MIT | 어느 event가 어느 기다림을 풀 수 있는가의 규칙, subagent의 활동이 main의 기다림을 풀지 못하게 하는 guard, provider가 준 종류 값으로 가르는 것, 사용량 중복 제거의 key, "알 수 없으면 바꾸지 않는다", 정체의 판정에서 빼는 조건, 지나간 오류가 상태를 붙잡지 않는 것. **이 열은 조사의 의견이고 채택의 기록이 아니다. 판정은 Reference 분석 5.8의 "판정" 열이 기준이다**: 이 가운데 AEOS의 결정이 이미 같은 쪽인 것은 일부이고 나머지는 "대응하는 결정 없음"이다 | CLI의 transcript·rollout·색인 파일·상태 DB와 process 목록을 읽는 것(지시 35 §4 "CLI 내부 비공개 데이터 및 세션 파일 직접 분석 금지". Codex의 hook payload에서 event를 만드는 부분은 여기에 들지 않고, 그 session의 파일을 찾고 제목을 붙이고 수명을 맞추는 부분은 든다: Reference 분석 5.4 (자)). 문장의 정규식으로 상태를 정하는 것. hook payload 전체와 prompt를 저장하는 것(결정 8). 추론으로 하는 subagent의 귀속. 공유 token과 SSH에 기대는 접근 통제와 원격 수집(E에 인증이 없어서가 아니라 AEOS의 신원과 권한의 구조가 다르고 그것을 바꾸지 않아서다: 결정 3). Node·SQLite·express의 stack(결정 2). `-p`로 CLI를 띄우는 것(우리는 기본 off다) |

### E가 2절의 줄에 보태는 것

2절의 줄 가운데 E의 관찰이 닿는 것이다. **줄의 상태, Phase, task, 추가 승인은 2절에 적힌 그대로다.** "빈 곳"은 AEOS의 결정 문서에 그 규칙이 없다는 뜻이고(Reference 분석 5.8의 "대응하는 결정 없음"), 이 문서는 그것을 요구사항이나 task로 만들지 않는다: 오른쪽 열의 task가 시작할 때 ADR-039 "Reference 기반 구현 정책"의 절차에서 본다. 오른쪽 열은 Reference 분석 5.9의 표에서 온 것이고 2절의 "관련 Task" 열을 대신하지 않는다.

| 2절의 줄 | E에서 본 것 | 빈 곳 | Reference 분석의 줄과 그것을 보는 task |
|---|---|---|---|
| 세션 관리 "승인 대기 여부" | 기다림에 이유를 붙여 입력을 기다리는 것과 알림에 의한 기다림을 가르고, 어느 event가 그 기다림을 풀 수 있는가를 규칙으로 둔다. main이 기다리는 동안 subagent의 tool event가 알림에 의한 기다림의 표시를 지우지 못하게 한다(누구의 event인지는 E가 추론한다). 허락 요청과 질문은 한 이유로 묶여 있다 | 어느 event가 WAITING_FOR_APPROVAL과 WAITING_FOR_INPUT을 끝내는가, subagent의 활동을 main의 기다림과 어떻게 가르는가의 규칙이 명세에 없다. E의 귀속은 추론이어서 가져오지 않는다 | 참-1, 참-2: P2-001, P2-002, P2-012, P3-006 |
| 관측 "수집: … Input·Output·Cache Token …"과 "값 구분" | 같은 응답의 사용량이 여러 번 실리고 앞의 것이 부분 값일 수 있다고 보아(E의 주석과 test 머리말이 적은 전제다), provider의 message id를 key로 마지막 기록을 세고, 기억하는 message id의 수에 한도를 둔다(한도 밖으로 나간 message의 줄이 다시 오면 그만큼 더 세어진다. 쌓이는 오차의 상한은 읽은 근거로 말할 수 없다: Reference 분석 5.4 (바)). 누적 총량은 새로 읽은 값이 앞선 값보다 작으면 모자란 만큼을 따로 남겨, 그때까지의 최댓값 아래로 내려가지 않게 한다(high-water mark). 범위가 다른 writer가 한 값에 번갈아 쓸 때 예전의 더하는 식이 총량을 약 11배로 부풀린 사고가 주석에 남아 있고, 지금의 식이 그 식을 대신했다. **writer는 지금도 여럿이다**: E가 그 구조에 한 일로 읽은 것은 식을 바꾼 것과, subagent 파일의 scan이 쓸 값을 model로 거르는 것이다(실시간 writer가 맡은 model의 목록을 넘기는 자리가 둘이다. 거르는 단위가 model이어서 값의 key보다 거칠고, 쓰는 함수의 본문은 읽지 않았다: 겹쳐 쓰는 일이 없다고는 적지 않는다. Reference 분석 5.4 (바)). 사용량 table의 정의에서 실제인지 추정인지의 표시를 싣는 column은 보지 못했다(그 줄이 적은 "Reference 어느 것도 저장하는 값에 이 표시를 두지 않는다"는 E의 읽은 범위에서도 같다) | 사용량을 세는 방법(같은 응답의 중복, 줄어드는 누적값, 한 값을 여러 출처가 쓸 때)의 규칙이 명세에 없다. E에서 Claude Code의 hook의 처리가 쓰는 값은 transcript에서 읽은 것이어서 가져오지 않는다(원격에서 밀어 넣은 값은 보내는 쪽이 어디서 얻는지를 읽은 범위로 말할 수 없고, Cursor의 hook에서 사용량을 다루는 함수는 읽지 않았다: Reference 분석 5.4 (바)) | 참-8, 참-9, 참-10, 피-2: P2-001, P2-013, P3-002 |
| 관측 "(규칙) 수집 시스템이 멈춰도 실행은 멈추지 않음" | hook의 handler는 응답을 기다리지 않고 끝나고, 늦어도 2.5초 뒤에는 스스로 끝낸다(E의 주석은 그래서 CLI를 막지 않는다고 적는다: CLI가 hook의 명령을 기다리는가는 확인하지 않았다). 전달하는 두 파일에 재시도, 보관, 순번이 없다: 빠진 것을 알아보는 장치는 읽은 범위에서 보지 못했다 | 없다(관측 명세와 Worker 명세가 같은 쪽을 이미 적는다). hook을 받는 길을 두는가는 아래 Hook의 줄이다 | 참-6: P2-001, P2-013 |
| Lifecycle "WAITING_FOR_MODEL, WAITING_FOR_INPUT, WAITING_FOR_TOOL, SUSPECTED_STALL, RECOVERING" | model의 응답 대기와 tool의 실행 대기를 따로 나타내는 값은 E의 저장된 status에도 없다. 실행 중의 compaction을 입력 대기로 보지 않는 예외를 둔다. 끝난 session에 늦게 온 event가 그 session을 되살린다. 저장된 상태를 실제에 맞춰 본다(읽은 범위에서 본 것은 dashboard가 뜰 때의 둘과 Codex 수집의 sweep마다의 하나다: Reference 분석 5.4 (나)). checkpoint를 남겨 이어 받는 인계는 읽은 범위에 없다. 오래 조용할 때의 판정에서 도는 tool이 있는 경우와 진행의 근거가 있는 경우를 뺀다 | compaction을 나타내는 event 종류, 끝난 것으로 적힌 세션이 진행의 근거를 다시 보일 때의 규칙, SUSPECTED_STALL로 보기까지의 시간이 명세에 없다. E가 조용한 시간으로 상태를 입력 대기로 바꿔 적는 것은 가져오지 않는다 | 참-4, 참-5, 참-12: P2-001, P2-002, P2-012, P3-003, P3-005 |
| Lifecycle "장애: AI 사용량 제한, 사용자 승인 대기, 인증 만료, 종료된 작업의 결과 미수집, 반복적인 오류 및 재시도" | hook이 준 종류 값으로 사용자가 해야 하는 일인가를 가른다(E의 code는 `quota_auto_resume_*`의 값 셋도 그렇게 가른다: stale은 사용자가 해야 하는 쪽, fired와 disabled는 아닌 쪽이다. **stale의 뜻은 E의 주석(한도가 아직 걸려 있다)과 공식 문서의 요약(한도가 풀린 뒤다)이 다르게 적는다: 어느 쪽도 확인하지 않았다**). transcript의 오류 기록을 다루는 갈래는 사용량 한도와 다른 API 오류를 가르지 않는다. 지나간 오류가 상태를 붙잡지 않게 한다. **같은 오류의 기록은 요약 문장마다 하나만 남기고 되풀이를 세지 않는다.** 수집기가 파일 읽기를 다시 해 보는 한도는 따로 있고 provider의 오류를 세는 것이 아니다 | provider가 주는 값마다 어느 세션 상태에 대는가, CLI가 스스로 하는 재개를 어떻게 나타내는가, 끝나지 않은 run의 지나간 오류를 어떻게 두는가가 명세에 없다. 되풀이를 세지 않는 것은 가져오지 않는다: 그 줄의 "반복적인 오류 및 재시도"는 같은 분류의 오류가 되풀이된 횟수를 근거로 한다(Runtime 명세). 그 값들과 뜻은 E의 code와 주석, 공식 문서의 요약으로만 본 것이다(아래) | 참-3, 참-11, 참-14: P2-002, P2-012, P3-003, P3-005 |
| Lifecycle "장애: 장시간 Shell 대기, Subagent 응답 정체; (규칙) Process 생존과 실제 진행을 구분, …" | 생존의 근거와 진행의 근거가 따로 있으나 저장하는 상태는 하나로 합친다. tool의 오랜 실행을 따로 감지하는 자리는 읽은 범위에서 보지 못했다. probe가 답할 수 없으면 아무것도 바꾸지 않는다(Windows와 container에서는 꺼진다. probe 둘이 읽지 못한 process를 다루는 것이 서로 다르다). watchdog의 읽은 범위에서 본 것은 저장된 상태를 고쳐 적는 것이고, process를 끝내는 호출은 보지 못했다 | 없다(생존과 진행을 따로 싣는 것, 모름을 값으로 두는 것은 이미 결정 7과 Runtime 명세에 있다). E의 방법(process 목록, transcript)은 가져오지 않는다 | 참-12, 참-13, 피-3: P2-002, P2-006, P2-008, P2-012, P3-005 |
| Registry "Registry: Hook" | Claude Code의 설정 파일에 hook 여덟을 적는 설치 도구가 있다. 명령 문자열에 자기 handler의 이름이 든 항목을 자기 것으로 보고, hook 종류마다 그런 항목의 첫째를 통째로 바꾼다(그 항목 안의 다른 명령은 지워진다). 등록한 명령은 handler 파일이 없으면 아무 일도 하지 않는다. container 안에서는 설치를 거절하고, 환경 변수로 그것을 뒤집을 수 있다. Codex의 hooks 파일에 적는 hook 종류의 목록은 여섯이다(그 설치 함수의 본문은 읽지 않았다) | Worker가 provider의 hook을 받는 길을 두는 결정이 없고, **그 길을 승인한 것도 없다.** 따로 정할 설계의 질문이다: hook이 공식 surface인지와 무엇을 싣는지는 P2-002·P2-003이 확인할 것이고, event의 출처는 P2-001의 adapter 계약이 정하며, 그 길에 걸리는 별도 승인은 ADR-039 목록 7·8·15다(15는 Managed 실행의 event 내용에 대한 항목이다). **밖에서 시작된 세션의 내용에는 승인의 길이 없다**: 그 세션은 metadata만 다루고 대화 내용과 transcript는 읽지도 옮기지도 않으며(결정 4), 목록 6은 그 metadata에 대한 항목이다. BL-077(승인된 실행 파일의 동기화)과 BL-227(실제 환경에서의 검증에 대한 소유자의 허락)은 그 길을 승인하는 항목이 아니다. 그 줄의 "목록과 표시는 한다. 배포는 DISABLED_BY_POLICY"는 그대로다(결정 5) | 참-7: P2-001, P2-002, P2-003, P2-005, P2-015 |
| 화면 "Agents, …", "Observability", "(규칙) Drill-down 장비 → Agent → Session → Task → Trace" | agent의 tree, session의 drill-down, Kanban(board 둘. 그 가운데 Sessions board의 기다림의 열은 기다림 표시에서 만들고, Agents board의 그 열은 저장된 상태도 함께 쓴다), 분석 화면 일곱(tool event 사이의 전이, model의 위임, 오류의 전파, subagent의 효과, compaction의 영향, 동시 실행의 평균 구간, 협업 network). Kanban은 정해 둔 종류의 frame이 오면 묶어서 다시 읽는다. 다시 붙는 것에 맞춰 다시 읽는 code는 그 화면의 읽은 범위에서 보지 못했다. component의 본문은 읽지 않았다 | Kanban 꼴의 화면과 분석 화면은 UI 명세의 화면 열아홉과 하위 요구사항에 없다. 새 제품 요구사항이어서 소유자의 결정이 먼저다(ADR-036): 둘 다 backlog의 후보이고, 후보를 적는 자리는 ADR-039 "Reference E의 추가" 5가 적는다 | 참-16, 참-17, 참-18: P2-014, P3-006, P3-008, P6-004 |

### 5절의 "넷을 함께 보아 얻은 것"에 E를 대어 보면

5절의 다섯 문장은 A–D에 대한 것이고 그대로 둔다. E는 이렇다.

1. A·B·C는 CLI를 표준 입출력의 구조화된 통신으로 다룬다. E의 중심은 다른 길이다: hook이 주는 payload를 받는다. E에도 CLI를 직접 띄우는 기능이 있으나 A–C와 같은 방식이고, 그 부분은 일부만 읽었다(Reference 분석 5.2).
2. E도 공개 계약으로 확인되지 않은 것에 기댄다: hook이 주지 않는다고 E가 본 것(사용량, 취소, 오류, subagent의 tool 기록)을 CLI의 transcript와 process 목록으로 메운다(subagent의 tool 기록은 그 파일의 목록을 얻는 줄까지 읽었고, 내용을 들여온다는 것은 E의 머리말의 말이다). Codex에서는 rollout 파일을 찾지 못한 session의 event를 hook의 payload에서 만든다. 그 session에서도 파일을 찾는 것(파일 system), 제목(Codex home의 색인 파일), 수명을 맞추는 것(process 목록)은 CLI의 파일과 process 목록에 기댄다(Reference 분석 5.4 (자)).
3. "외부에서 시작한 세션을 공식 수단으로 지켜보기만 하는 기능"에는 E가 다섯 가운데 가장 가깝다. 그러나 hook만으로 하지 않고(2), 사용자의 CLI 설정에 실행되는 hook을 적어 넣어야 하며(AEOS에는 그 길을 두는 결정도 승인도 없다: 위 Hook의 줄), hook이 결정 4가 말하는 "공식으로 지원하는 목록 조회 수단"인가는 정해진 것이 없다. E가 그 기능을 공식 수단만으로 보인다고 적지 않는다.
4. 다섯 지원 상태와 "실제 값인가 추정인가"를 저장하는 표시는 E의 읽은 범위에서도 보지 못했다.
5. E의 process probe는 Windows와 container에서 꺼지고, CI의 읽은 줄에서 세 OS의 matrix로 도는 job은 test 한 벌이다. E가 Windows에서 실제로 도는지는 확인하지 않았다.

조사가 code에서 읽은 것이고, 위의 표와 이 다섯이 기대는 문장은 독립 리뷰 1차, 2차, 3차 뒤에 작성 agent가 source를 다시 읽어 고쳤다. 실행해 본 것이 아니고, "없다"는 읽은 범위에서 보지 못했다는 뜻이다.

### 확인된 것이 아닌 것

- **Claude Code의 공식 hook 문서와의 대조**(어느 hook event가 있고 payload에 무엇이 실리는가)는 조사가 요약하는 도구를 거쳐 읽은 것이고 끝부분을 읽지 않았다(Reference 분석 5.4 (자)의 [요약]). **P2-002가 원문과 실제 CLI로 다시 확인한다.** 이 절의 어느 줄도 그 대조를 근거로 상태나 지원 여부를 적지 않았다. provider가 무엇을 내는지에 대한 이 절의 말은 E의 code와 주석이 그렇게 다룬다는 뜻이고, 그 CLI가 실제로 그렇게 한다는 확인이 아니다. Codex와 Google 계열 CLI의 hook·event 지원은 조사하지 않았다(P2-003, P2-004).
- E의 test는 실행하지 않았다. 단언까지 읽은 test 파일은 넷이고(둘은 전체, 둘은 일부: Reference 분석 5.2), 나머지는 머리말과 case의 이름까지만 읽었다.
- 그 밖의 것은 Reference 분석 5.7에 있다.
