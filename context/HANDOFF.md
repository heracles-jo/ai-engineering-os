# 인계 — main의 기록 (2026-12-21에 OPS-004가 "지금 상태"의 앞 항목들을 더했다. 그 아래는 2026-12-20–21의 옛 기록이다)

## P1-003E 인계 (저장부터 다른 PC 적용까지 30초, ADR-034)
- **2026-12-24: DONE** — PR #45는 main `dde676b`이다(2026-12-23T16:00:54Z, squash, main의 tree가 리뷰받은 head `3147e8e`의 tree `3a642d621b97`과 같다). head의 CI run 51373112351 성공, `3147e8e`에서 Codex CLI 16차·새 문맥 Claude 15차 PASS. merge 뒤 main CI run 51375970409 성공(macOS job은 main에서 skipped, 같은 tree의 PR run에서 성공). 감사 도구 `MERGED_INTO_MAIN`. 아래 "지금"은 merge 전의 기록이다. 후속 P1-003F·P1-003G·P1-003H는 `TODO`다.
- **지금 (2026-12-24)**: PR #45. 원본 PC는 1초 간격의 가벼운 확인으로 변경을 알아채 파일마다 안정되면(같은 내용이 2초) 올리고, 받는 PC는 서버가 묶어 두는 `AwaitConfig` 호출로 곧 안다. 주기(8초 ±20%)는 안전망이다. 실제 Mac 두 대에서 지연을 잰 시행 466건(그 가운데 정상 온라인은 380건, 최대 7.93초)에 30초 초과가 없었다(466건의 중앙값 4.84초, 최대 11.40초. 고치기 전 main은 중앙값 32초, 20건 중 12건이 30초 초과). 수치·명령·리뷰 이력은 [증거](evidence/P1-003E/README.md).
- **30초의 범위 (소유자 결정, [지시 21](audits/2026-12-23_OWNER_INSTRUCTION_21.md))**: 두 경우는 이 task의 보장 밖이고 풀린 것이 아니다. 크기 상한(16 MiB) 가까이에서 일부 게시가 크기로 거절되는 경우(ADR-034 한계 12 → **P1-003F**, Medium, P2 안에 개발해 P2 종료 전 완료), 여러 PC가 같은 scope에 번갈아 쉬지 않고 게시해 revision 경합이 되풀이되는 경우(한계 15 → **P1-003G**, High, P3의 다중 Worker orchestration 설계 때 시작해 P3 종료 전 완료, 서버 계약을 바꾸게 되면 설계안과 함께 승인 요청). low 하나는 **P1-003H**(P3 종료 전 재평가). 일정은 [지시 22](audits/2026-12-23_OWNER_INSTRUCTION_22.md). 이 둘을 근거로 다른 지연이나 결함을 빼지 않는다.
- **다음 세션과 다른 provider가 알아야 할 것**: `internal/worker/configsync`를 바꿀 때는 ADR-034의 결정 5(실패의 기억 하나와, 확인마다 그때의 상태를 보고하는 규칙), 결정 7(30초의 산수: 9.6 + 4 + 2 + 9.6초와 일 네 번), 결정 8(파일마다의 안정화와 일부 게시, 허용 규칙 하나 `leftOut`)을 먼저 읽는다. 전체 확인의 크기 어림은 main과 같아야 하고 test가 그것을 고정한다(`TestWhatSurveyTakesByTheSizeOfARevision`). test용 서버(`plane.Report`)는 실제 서버의 검증 규칙으로 보고를 판정한다. P2에 들어가면 P1-003F가 자동 편입 대상이다(지시 22 §1).
- 이 PR의 독립 리뷰는 열네 차였다. 왜 그랬는지(수정이 만든 새 결함, 한 규칙을 일부 경로에만 적용, 과도하게 복잡한 구현, reviewer 간 기준 불일치, 진행 방식의 잘못)와 무엇을 바꿨는지는 증거 문서의 "왜 열네 번이 되었나"에 있다.

## OPS-012 인계 (Phase 전환의 사전 조건부 승인, ADR-038)
- **지금 (2026-12-24)**: 소유자 지시 31([원문](audits/2026-12-24_OWNER_INSTRUCTION_31.md))을 [ADR-038](../docs/adr/ADR-038.md)과 AGENTS.md "운영 방식"의 "Phase 전환"으로 반영하는 문서 변경이다. IN_REVIEW(branch `agent/OPS-012-1`, base는 main `cb37a8b`, PR #51). `d7b2a9f`의 CI는 job 다섯이 모두 성공했다. 독립 리뷰 1차(둘 다 `d7b2a9f`)는 통과가 아니다: Codex CLI FAIL(high 1, medium 6, low 1), 새 문맥의 Claude reviewer FAIL(medium 2, low 8). 두 결과를 모아 한 번에 고쳤다(ADR-038의 "적용 세부"와 "한계" 11–15, 날짜가 있는 주, 기록). 2차(둘 다 `7f7089f`, 그 commit의 CI는 job 다섯이 성공): Codex CLI FAIL(1차의 여덟은 닫힘, 새 medium 1: 이 문서의 "언제부터인가" 끝 문장), 새 문맥의 Claude reviewer PASS(low 3). 그 둘을 모아 고쳤다(이 문서의 그 문장, ADR-038 적용 세부 8의 마지막 항). 남은 것: 고친 commit의 CI, 그 두 reviewer의 재리뷰, merge와 main 확인. DONE이 아니고 merge하지 않았다. gate 문서(AGENTS.md, CLAUDE.md, `prompts/`)를 고치는 변경이고 소유자가 지시 31 §7로 이 변경과 그 merge를 승인했다(독립 리뷰 둘과 CI는 그대로 지난다).
- **무엇이 바뀌는가**: 2026-12-24 전에는 Phase마다 gate를 보고하고 사람의 승인을 받은 뒤 다음 Phase로 갔다. 소유자가 P1→P2부터 P6→P7까지의 전환을 미리, 조건부로 승인했다. gate의 조건(ADR-038 결정 2의 열세 가지, P3→P4는 결정 5의 열두 가지도: 목록은 그 문서에만 있다)이 모두 채워지면 gate 결과를 보고하고 답을 기다리지 않고 다음 Phase의 첫 실제 개발 task를 시작한다. 채워졌는지는 gate 보고서를 쓴 agent가 판정하지 않는다: 독립 reviewer 둘이 최신 main의 증거로 보고 둘 다 high·medium 없이 통과해야 한다. 채워지지 않았으면 보고하고 멈추는 대신 원인을 고쳐(test, 독립 리뷰, CI, PR, 조건부 merge, main 확인) 다시 판정하고, 사용자의 결정이 꼭 필요한 것만 모아 한 번에 묻는다.
- **언제부터인가**: 이 변경이 main에 들어가 검증된 뒤부터다(merge commit의 main CI 성공, OPS-012의 `delivery`). 그 전에는 고치기 전의 문장이 규칙이다. P1→P2도 같다: 소유자가 준 승인은 지시 19 §8의 조건부 승인이고, 그것을 다시 묻지 않아도 되는 승인으로 인정한 것이 지시 31 §1이며 지시 31은 적용된 뒤부터 쓴다. 그래서 적용 전에는 P1 gate 보고서가 정한 대로 조건이 보여도 보고하고 소유자의 답을 기다린다. 적용 전이든 뒤든 조건이 채워졌는지는 두 독립 reviewer가 본다: reviewer 없이 P2로 가는 길은 없다. 소유자의 답을 기다리는 것은 적용 전까지다: 적용된 뒤에는 열세 조건이 모두 채워지고 두 reviewer가 통과하면 결과를 보고하고 답을 기다리지 않고 P2의 첫 실제 개발 task를 시작한다.
- **계속 사용자의 승인인 것**: 핵심 아키텍처와 확정 정책의 변경, 인증·보안·권한 정책의 변경, 새 비용과 예산 초과, 운영 환경 배포, 복구하기 어려운 데이터 변경, 기존에 명시 승인을 요구하는 고위험 변경(AGENTS.md의 high risk 목록 그대로), GitHub 보호 규칙 변경, gate 조건의 완화나 삭제, P7 완료 뒤의 정식 release와 운영 배포. 이것들에는 보고 뒤의 침묵이 승인이 아니다. ADR-020의 열린 결정(C1–C6, C8)도 이 사전 승인으로 답해진 것이 아니다.
- **바뀌지 않은 것**: 독립 리뷰 둘, merge 조건, high risk 목록, AGENTS.md의 금지, 정책 30개와 헌법·정책 registry의 글. **P1 gate는 통과가 아니다**: P1-GATE는 `BLOCKED` 그대로이고 P2에 들어가지 않았다. gate 보고서에는 날짜가 있는 주 하나만 더했다.
- **다음 세션과 다른 provider가 알아야 할 것**: gate를 다룰 때는 ADR-038의 "적용 세부"를 먼저 읽는다(조건을 무엇에서 읽는가, 통과한 뒤의 순서, 이어 가기). 이 문서의 아래쪽과 `context/PROJECT_STATUS.md`의 옛 날짜 기록에 남은 "사람 승인", "답 전에는 P2를 시작하지 않는다"는 그때의 기록이다. 조사한 문장과 문장마다 한 일은 [survey.md](evidence/OPS-012/survey.md), 실행한 명령은 [증거](evidence/OPS-012/README.md)에 있다. 소유자 지시 28–30([28](audits/2026-12-24_OWNER_INSTRUCTION_28.md), [29](audits/2026-12-24_OWNER_INSTRUCTION_29.md), [30](audits/2026-12-24_OWNER_INSTRUCTION_30.md))은 원문만 기록했다: 아키텍처와 cross-platform의 문서 반영은 뒤의 task다. backlog registry(PR #48)가 main에 들어오면 BL-102의 조건부 승인 결정을 지시 31로 정해진 것으로 고친다.
- **남긴 일 (GEMINI.md)**: GEMINI.md 4행은 "운영 방식"의 항목을 이름으로 적는데(자율 진행, 독립 리뷰, 리뷰의 진행, 조건부 merge) "Phase 전환"과 ADR-038을 더하지 않았다. 그 문서는 AGENTS.md의 "운영 방식"을 그대로 따른다고 적으므로 충돌은 없다. 고치지 않은 까닭은 열려 있는 PR #48이 같은 줄을 고치고 있어서다. PR #48과 이 PR(#51) 가운데 **뒤에 main에 들어가는 쪽**이 그 줄에 "Phase 전환"(docs/adr/ADR-038.md)을 가리키는 말을 더한다. 둘 다 들어간 뒤에도 없으면 다음 task가 더한다.
- **소유자에게 보고할 열린 결정 (ADR-038 "한계")**: 지시 31의 글이 정하지 않아 해석으로 둔 것이다. 총괄 agent가 2026-12-24에 소유자에게 셋을 알렸다(답은 아직 없다: 답이 없는 것은 승인도 결정도 아니다). gate 보고서와 함께 한 번에 다시 든다: 통과한 gate의 보고는 답을 기다리지 않으므로, 그 전에 소유자가 볼 수 있게 먼저 알린 것이다. (1) 독립 리뷰 둘이 규칙이 되기 전에 merge된 PR(P1은 PR #8–#17)의 소급 리뷰(BL-023)를 P1→P2의 조건으로 둘지: ADR-038은 조건으로 만들지 않았다(한계 12). (2) 전환한 뒤에 조건이 채워지지 않았던 것이 드러났을 때 다음 Phase의 작업을 멈추는 범위: ADR-038은 모두 멈추고 앞 Phase의 일로 푼 뒤 두 reviewer의 재판정을 받게 했다(적용 세부 8, 한계 11). (3) P3→P4에서 ADR-020의 열린 결정 일곱(C1–C6, C8) 모두의 답을 요구하는 읽기(한계 5).

## OPS-008 인계 (리뷰의 진행, ADR-035)
- **2026-12-24: DONE** — PR #46은 main `0d20e58`이다(merge 뒤 main CI run 51235781924 성공, 3차 `a4ad0ae`에서 두 reviewer PASS, 그 뒤 main commit이 그 파일을 바꾸지 않았다: [later_commits_ops008_dde676b.txt](evidence/P1-GATE/decision7/later_commits_ops008_dde676b.txt)). 아래 "지금 (2026-12-23)"의 `IN_REVIEW`는 그때의 기록이다(이력).
- **이력 (2026-12-23)**: 소유자 지시 20([원문](audits/2026-12-23_OWNER_INSTRUCTION_20.md))을 [ADR-035](../docs/adr/ADR-035.md)와 AGENTS.md "운영 방식"의 "리뷰의 진행"으로 반영하는 문서 PR이다. IN_REVIEW, DONE이 아니다. 문서 변경뿐이고 reviewer의 수·지정, 통과 기준, merge 조건, 금지는 그대로다.
- 다음 세션과 다른 provider가 알아야 할 것: 리뷰를 요청하기 전에 자체 점검을 적는다. reviewer 둘을 할 수 있으면 같은 commit에서 함께 돌린다. 두 결과를 다 받은 뒤에(예외 없이) 공통 원인을 묶어 고친다. 재리뷰에는 바뀐 commit 범위를 더해 주고 그 reviewer는 자기 앞 보고서를 본다(작성자의 설명은 주지 않는다). reviewer의 high·medium을 작성자가 낮추거나 backlog로 옮기지 않는다. 3차가 필요하면 원인을 PR에 적고, 같은 원인이 되풀이되면 구조를 다시 본다. 횟수를 이유로 merge하지 않는다.
- 이 지시는 진행 중이던 개발(PR #45, P1-003E)을 멈추지 않는다. 그 PR에 바로 적용하라는 지시이고(§8), 적용한 기록은 그 PR에 적는다: 이 글을 쓴 때에는 아직 거기에 없다.

## OPS-013 인계 (Command Center, Runtime 계약, Cross-Platform: ADR-039·ADR-040)
- **2026-12-24: IN_REVIEW, DONE이 아니다.** 소유자 지시 28·29·30을 결정·요구사항·명세 수준의 계약·task로 옮긴 **문서 작업**이다(branch `agent/OPS-013-1`, base `cb37a8b`). 제품 code, 검증 script, workflow, 정책의 글은 바꾸지 않았다. 독립 리뷰와 PR은 이 글을 쓴 때에 아직 없다. P1의 범위와 P1 gate는 그대로이고 P2의 구현은 P1 gate 뒤에 시작한다. Phase를 넘어가는 절차는 이 작업이 바꾸지 않았다.
- **2026-12-24 (1차 독립 리뷰 뒤): IN_REVIEW, 통과하지 않았다.** PR #52(head `31946b1`)의 CI는 다섯 job 모두 성공. 1차 리뷰(`31946b1`)는 Codex CLI FAIL(high 2, medium 9, low 4), 새 문맥의 Claude reviewer PASS(low 16)였다. 결함을 한 번에 고쳤고(결함마다 한 일은 [증거](evidence/OPS-013/README.md) "1차 독립 리뷰의 결함과 한 일") 고친 commit의 재리뷰가 남았다. 고친 곳은 곁에 단 주가 아니라 계약의 문장이다: 아래 (3)–(9)가 그 뒤의 글이다.
- **2026-12-24 (2차 독립 리뷰 뒤): IN_REVIEW, 통과하지 않았다.** 조정 agent가 main(`05edcbb`)을 들인 merge commit `6b17280`이 PR #52의 head였고 그 CI는 다섯 job 모두 성공. 2차 리뷰(`6b17280`)는 Codex CLI FAIL(1차의 high·medium은 모두 닫힘. 새 결함 medium 2: M10·M11, low 2: L5·L6), 새 문맥의 Claude reviewer PASS(새 결함 low 6: N1–N6)였다. 2차의 결함을 한 번에 고쳤고(결함마다 한 일은 [증거](evidence/OPS-013/README.md) "2차 독립 리뷰의 결함과 한 일") 고친 commit의 재리뷰가 남았다. **소유자 지시 32**(Reference 분석의 기술적 근거 보완)를 같은 commit에서 반영했다: [Reference 분석](../docs/architecture/REFERENCE_ANALYSIS.md)(넷의 URL·commit·읽은 파일·내부 동작·장점과 한계, 생각마다 AEOS가 채택했는지와 그 근거, 관련 task), 그리고 구현 때의 재확인 규칙(ADR-039 적용 세부 8).
- 2차 뒤에 달라진 계약의 문장(다음 세션이 알아야 할 것): (10) 실제 환경에 대한 허락(BL-227, 목록 7)은 두 꼴이다 — 실제 provider 호출·로그인, 그리고 소유자의 실제 Runtime 설정에 쓰는 검증(써도 되는 directory의 범위와 되돌리는 방법이 정해진 뒤). 임시 directory에서의 변환과 fake fixture는 그 허락 없이 한다. (11) event의 schema를 정하는 것은 그 내용을 PC 밖으로 내보내도 된다는 허가가 아니다: 기본은 metadata만이고 내용은 소유자가 범위를 정한 뒤다(목록 15). (12) 실행 중인 run이 있는 동안 권한이 철회되면 그 run이 끝나는 길을 P2-001이 lease 없이 정하고 AT-CC-12(P2-012)가 필수다. (13) Discovered 세션이 보이는 상태와 그 근거는 P2-001이 정한다(근거가 없으면 UNKNOWN). (14) [결정]·[허락]인 부분은 그 전에 만들지 않고, [merge]인 변경은 branch에서 만들어 merge 때 승인을 기다린다. (15) P2부터, 그 기능에 대응하는 것이 Reference에 있는 구현 task는 시작할 때 그 Reference의 구현을 다시 읽고(읽기만, commit 기록) 일곱 관점으로 보고 증거에 적은 뒤 독립적으로 설계한다. Reference가 쓰는 provider surface는 공식 지원의 근거가 아니다.
- **2026-12-24 (3차 독립 리뷰 뒤): IN_REVIEW, 통과하지 않았다.** PR #52의 head `dc3ac33`의 CI는 다섯 job 모두 성공. 3차 리뷰(`dc3ac33`)는 Codex CLI FAIL(2차의 M10·M11·L5·L6은 닫힘. 새 결함 medium 1: M12, low 3: L7–L9), 새 문맥의 Claude reviewer PASS(2차의 N1–N6은 닫힘. 새 결함 low 8: R1–R8)였다. 다음이 4차이므로 원인을 적었다(ADR-035 결정 7. [증거](evidence/OPS-013/README.md) "3차 독립 리뷰 뒤: 원인의 기록과 바꾼 방법"): 2차와 3차의 medium은 같은 승인·선행 조건을 여러 문서가 자기 말로 다시 적은 데서 나왔다. 3차의 결함을 한 번에 고쳤고 고친 commit의 재리뷰가 남았다. 3차 뒤에 알아야 할 것: (16) 승인·선행 조건의 원본은 ADR-039 "별도 승인으로 남는 것"과 "선행 조건의 네 가지", task catalog의 그 task 줄의 "의존"·"승인" 칸, backlog 항목 자체는 registry다. 차이 분석의 "추가 승인" 열, Reference 분석의 8·9항, backlog 변경 목록은 그것을 가리키는 색인이고 다르면 원본이 맞다. (17) Reference 분석의 "관련 task" 표는 출발점의 색인이다: 차이 분석의 "Reference" 열에 글자가 있는 기능의 task(P2-010, P3-002, P3-005, P3-008, P6-004, P7-001)와 스스로 대응을 찾은 task도 재확인을 한다. (18) 장비 밖으로 나가는 event의 metadata는 종류·시각·크기·참조와 P2-001이 종류마다 metadata로 정한 field다(세션 상태의 값, 사용량의 수와 값 구분, 오류의 분류). tool의 인자와 출력은 내용이고, 정해지지 않은 field는 내용으로 다룬다.
- 기준이 있는 곳: 결정은 [ADR-039](../docs/adr/ADR-039.md)(Command Center와 Runtime 계약. **별도 승인으로 남는 것**의 목록이 여기 한 번 있다)와 [ADR-040](../docs/adr/ADR-040.md)(지원 목표, OS Adapter, 검증 상태). 계약은 [Runtime 명세](../docs/specifications/RUNTIME.md) "Command Center 계약", 기능별 차이와 **플랫폼 표**는 [차이 분석](../docs/architecture/COMMAND_CENTER_GAP.md), 요구사항(CC·XP·PV)은 [PRD](../docs/PRD.md), task는 [task catalog](../docs/TASK_CATALOG.md) "지시 28·29·30으로 더하거나 넓힌 task".
- 다음 세션과 다른 provider가 알아야 할 것: (1) P2의 첫 개발 task는 P2-001 그대로이고 OS 경계의 분석이 runtime adapter보다 먼저다(P2-001 → P2-006 → P2-002–P2-004). (2) P2는 상태 수집과 이름으로 지정한 Worker 위의 단일 run까지다: 배정·lease·fencing·checkpoint·복구는 P3다. (3) 확인하지 않은 capability는 UNVERIFIED이고 꺼 둔다. 허용의 규칙은 하나다(SUPPORTED이거나 승인이 기록된 APPROVAL_REQUIRED만). 사람 없는 실행과 입력은 소유자가 그 provider에 대해 ADR-020 C2에 답하기 전에는 DISABLED_BY_POLICY이고 제품 안의 승인으로 열리지 않는다. CLI의 내부 세션·credential 파일을 읽지 않는다. Discovered 세션은 P2에서 조회 전용이고 모든 제어 요청을 거절한다. (4) 정체의 추정·실행 시간·CPU만으로 run을 끝내지 않는다. 기한은 그 run에 정한 것만 있고 기본으로 없다. lease의 만료·권한의 철회·보안 봉쇄는 그대로 끝낸다. (5) 플랫폼에 닿는 task는 도달할 검증 상태와 증거를 적고 플랫폼 표를 갱신한다. 표가 받치지 않는 플랫폼을 지원한다고 적지 않는다. 장비가 없어 남은 검증은 backlog이고 gate를 막지 않는다. (6) Windows는 지금 build와 vet만 지난다(BUILD_VERIFIED): 구현은 P2-007이다. console은 web build·binary에 든 것·브라우저를 따로 적고 Go의 cross build는 그 증거가 아니다. (7) P2는 run을 보내기 직전에 Worker의 인증서 상태를 다시 확인하고, key 보호가 약하거나 확인되지 않은 Worker에는 높은 위험의 run을 보내지 않는다(P2-001의 계약, P2-012의 구현, AT-CC-10·11). (8) credential·secret·API key·OAuth token은 예외 없이 모으지 않는다. (9) 선행 조건은 네 가지로 갈린다(원본은 ADR-039 "선행 조건의 네 가지"와 task catalog의 "의존" 칸이다): 실제 환경에 대한 허락(BL-227)은 그 두 꼴의 검증 단계에만(실제 CLI 검증 단계와, 소유자의 실제 Runtime 설정에 쓰는 검증 단계: 위의 (10)), 사람 없는 실행의 결정(BL-164)은 P2-002·P2-003의 결과 뒤에, 실행 파일의 배포(BL-077)는 P2-005의 승인 절차 뒤에 온다. Worker 업데이트와 rollback은 P2-016이 시험용 binary로만 검증한다(서명·배포는 별도 승인).
- 남은 것: 고친 commit의 독립 재리뷰와 CI, 그 뒤의 명시 승인 요청(승인 요청과 함께 소유자에게 확인을 구하는 읽기와 결정이 증거에 있다: 3차 뒤로 열둘). backlog registry에 할 변경은 [목록](evidence/OPS-013/backlog_changes.md)으로만 있다(registry가 main에 없다: OPS-009). registry가 들어온 뒤 반영한다. 소유자 지시 28–30의 원문 기록(`audits/2026-12-24_OWNER_INSTRUCTION_28.md`–`30.md`)은 OPS-012가 더한다: 그것이 main에 들어오기 전에는 두 ADR의 그 link가 죽어 있다(그 뒤: merge `6b17280`부터 이 branch에 있다. 지시 32의 기록 `audits/2026-12-24_OWNER_INSTRUCTION_32.md`는 이 branch가 더했다). 검증과 자체 점검은 [증거](evidence/OPS-013/README.md).

## P1-001C 인계
- **2026-12-23: DONE** — [PR #42](https://github.com/heracles-jo/ai-engineering-os/pull/42)는 소유자의 "42 승인. merge 진행해줘." 뒤에 agent가 `--match-head-commit 8ff007e`로 squash merge했다(2026-12-22T15:11:42Z, main `b9f7638`, main의 tree가 `8ff007e`의 tree와 같다: `65a70a9d068a`). main CI run 51092177890 성공. 아래 줄들은 merge 전의 기록이다.
- **지금 (2026-12-22 밤)**: [PR #42](https://github.com/heracles-jo/ai-engineering-os/pull/42). **PR #38(`agent/P1-001D-2`) 위에 쌓은 PR이다**: 그 branch를 지우면 이 PR이 merge 없이 닫힌다. #38이 main에 들어가면 base를 main으로 바꾼다. IN_REVIEW, DONE이 아니다.
- 구현: `482f7c3`은 Codex CLI, 그 위는 Claude Code. [ADR-033](../docs/adr/ADR-033.md)(제안). gateway는 같은 TLS 1.3 listener의 `/v1/workers/connect` Upgrade 위에 같은 gRPC service를 싣고, Worker는 `--transport auto|grpc|wss`다. D3(WSS를 P1에서 할지)은 묻지 않았다: POL-004가 P1에 둔다.
- 1차 독립 리뷰(`7f055cb`)는 둘 다 FAIL(새 문맥 Claude: medium 1·low 6, Codex CLI: medium 3·low 4. 대부분 계약 test의 빈틈이었다. 제품의 동작에 관한 지적도 있었다: WSS로 강제된 Worker의 pin 불일치 진단). `ee4c5f9..f09cbea`에서 P1-001D 6차(`28d2295`)를 합치고 고쳤다. 제품 code가 바뀐 곳은 하나다(`3596501`: WSS에서도 pin 불일치를 그렇게 말한다).
- 2차 독립 리뷰(`0d65f51`)는 둘 다 PASS였다(Codex CLI low 4, 새 문맥 Claude low 2). 3차(`1f0691c..845e0f0`)에서 그 low를 고쳤다: 제품 변경은 하나(`5e22b9d`: WSS의 TLS handshake에 10초 기한을 되돌렸다). P1-001D 8차와 9차(`f63e8c1`, main `9bac5d1` 포함)를 합쳤다(`1f0691c`, `251e514`).
- 3차의 전체 통합 test에서 `TestWorkerConnectsThroughTheGateway/wss`가 한 번 실패했다. 원인은 test였다(Worker가 Hello의 답을 받기 전에 gateway를 닫으면 log의 `connected`가 한 번뿐인데 둘을 기다렸다): gateway의 답을 늦춘 사본에서 옛 test는 매번 실패하고 고친 test는 매번 통과한다(`bd37113`, 증거 README "3차의 원인 조사"). 제품 code는 바꾸지 않았다. 끊긴 gateway를 두 전송에서 1초 안에 알아채는 test를 더했다(`b0833bc`).
- 3차 독립 리뷰(`9833e11`): Codex CLI PASS(low 3), 새 문맥 Claude PASS(low 2). 그 low를 고쳤다(제품 code는 그대로): 증거 파일의 home·임시 경로를 자리표시로 가렸고(13개 파일 190곳, 규칙은 증거 README), 끊김 test가 gateway가 본 전송·FIN이 나갔는지·Worker가 적는 끊김의 이유를 단언하고, 실패 경위의 단정을 "재현이 받치는 설명"으로 고쳤다. 고친 commit들의 확인(같은 reviewer들)이 남았다.
- **실제 Mac 두 대에서 WSS를 돌렸다**(`9833e11`의 binary, [기록](evidence/P1-001C/two_mac_wss/two_mac_wss_run.md)): `--transport wss`의 등록·연결·heartbeat, gRPC Worker와 WSS Worker 사이의 양방향 설정 동기화, `auto`가 gRPC를 고름, h2를 제안한 연결만 끊는 relay 뒤에서 `auto`가 약 2초 만에 WSS로 넘어감, gateway 재시작과 터널 단절 뒤 WSS로 다시 붙음, 폐기 뒤 거부와 exit 1. 여섯 단계 PASS(작성 쪽의 실행이다: 독립 리뷰가 아니다).
- 그 실행에서 본 것(결함으로 단정하지 않았다): dev Compose(`make dev-up`)의 gateway에는 `--gateway-wss`가 없어 WSS가 꺼져 있다(ADR-033 결정 2대로 운영자가 켠다. 이번에는 사본의 Compose 정의에만 더했다: dev에서 켤 길을 둘지는 후속 제안). 일시 장애 뒤 `auto`의 첫 성공이 WSS면 gRPC가 되는 PC도 그 stream이 끝날 때까지 WSS에 머문다(결정 6대로). 서버 로그에는 어느 전송인지가 없다(Worker 로그의 `transport`뿐).
- 다음: 고친 commit들의 확인과 CI, 명시 승인(ADR-033 "승인받는 것" 1–3) 요청. PR #38이 main에 들어가면 main을 합치고 base를 main으로 바꾼다.
- 미검증: 실제 NAT·HTTP/2를 막는 실제 중간 장비(relay로 만든 조건만 보았다), Windows 실행, 빠른 재접속 제한이 WSS 시도와 섞이는 경우, WSS 경로의 rollback·인증서 갱신 중 전송 교체·장시간 실행.

## P1-001D 인계
- **DONE (2026-12-22 밤): main에 들어갔다.** [PR #38](https://github.com/heracles-jo/ai-engineering-os/pull/38), main `8c99c90`(squash, tree가 승인받은 head `f63e8c1`과 같다), merge 뒤 main의 CI run 51078371585 성공. 소유자의 명시 승인(ADR-031 "승인받는 것" 1–13)을 받았고, 두 독립 reviewer(Codex CLI, 새 문맥 Claude)가 `f63e8c1`에서 PASS였다. branch `agent/P1-001D-2`는 지우지 않았다. 아래 항목들은 merge 전의 기록이다("IN_PROGRESS", "IN_REVIEW"라는 말 포함). 남은 low(문장)와 후속 제안은 PR #38 본문과 ADR-031 한계.
- **지금 (2026-12-22 20시)**: [PR #38](https://github.com/heracles-jo/ai-engineering-os/pull/38)(base main)은 7차 수정까지 들어갔다(`88c674a..764e765`). main `dcb73fb`와 `2223657`을 합쳤다(`a52c512`, `bbfd1c6`). 6차 리뷰(`28d2295`)는 Codex A·B FAIL(medium 하나씩: 되돌리기 분류의 근거, CI에서 panic한 test), 새 문맥 Claude PASS였고 그 CI는 실패였다. 7차가 둘 다 고쳤고, 검증 중 gateway의 제품 결함 하나를 더 찾아 고쳤다(`fb4dde5`: handler가 끝난 뒤의 deadline 설정이 서버 process를 멈춘다. main의 설정 RPC에도 같은 꼴이 있었다). 7차 리뷰(`f536bf2`): Codex 7A FAIL(medium 2, 문서: 되돌린 뒤의 분류, 승인 목록의 `mutations7.py`), Codex 7B PASS, 새 문맥 Claude PASS, 그 commit의 CI 성공. 8차(`68cb092..3ac7d58`, 제품 code 변경 없음)에서 되돌린 뒤의 분류를 없앴다(분류하지 않고 폐기·재등록). 8차 리뷰(`581b048`)는 Codex CLI PASS, 새 문맥 Claude PASS, 그 commit의 CI 성공이었다. 그 뒤 main `9bac5d1`(P1-003D)을 합쳤고(`bf9a822`, 충돌은 이 문서와 PROJECT_STATUS: 양쪽 줄을 모두 남겼다) 그 merge가 이 branch의 경로 정리와 만나는 곳을 두 reviewer가 좁게 확인했다(9차: 둘 다 PASS, 문서 low 둘씩). 그 low(ADR-031 승인 8·결정 8·한계 18의 보탬, P1-003D 증거의 표)를 고쳤다. 남은 것: 그 commit의 확인과 CI(PR에), 명시 승인(ADR-031 "승인받는 것" 1–13), merge. 아래의 "5차", "6차 독립 리뷰가 다음", "push 전", "push하지 않는다"는 그때의 말이다. PR #42(P1-001C)가 이 branch 위에 쌓여 있다: **이 branch를 지우지 않는다.**
- **IN_PROGRESS, DONE이 아니다.** branch `agent/P1-001D-2`(worktree `.claude/worktrees/P1-001D-2`)는 `agent/P1-004B-2` 위에서 개발했다(처음 `de88c86`, `a50a524`를 `a8f1091`에서 merge, 개발 이력의 base로 둔다). **PR #30은 main에 `5e8a496`으로 merge되었고 그 tree는 `a50a524`와 같다: 의존은 채워졌다.** main을 이 branch에 합치는 것은 coordinator가 한다. `58642c3`까지 push했고 PR #38이다(6차 commit `b825b00..1c33546`과 그 기록 commit도 push한다). [ADR-031](../docs/adr/ADR-031.md)(제안): Worker stream의 durable update(`ControlUpdate`, 지금은 갱신된 인증서뿐)와 ack 기준 replay, 연결된 동안 새 key로 인증서 갱신(마지막 1/3, 갱신 인증서로 stream을 열 때 Hello Ack 전에 옛 것 폐기), gateway pin의 알림(`gateway prepare`, DB에 두지 않고 stream마다, 그 stream의 연결이 받은 인증서가 `current`일 때만 채택). migration 00012, runbook [WORKER_RENEWAL.md](../docs/runbooks/WORKER_RENEWAL.md).
- **1차 독립 리뷰(c51de80)는 셋 다 FAIL**(Codex A high 2·medium 8·low 4, Codex B high 2·medium 7·low 4, 새 문맥 Claude medium 2·low 6). `706cd84..3e5d3be`에서 원인을 고쳤다: 결함마다의 표는 [증거](evidence/P1-001D/README.md). A-M5·Claude M2(탈취된 key의 "최대 7일"이 갱신으로 바뀜)는 고치지 않고 사용자 결정으로 올렸다(ADR-031 "승인받는 것" 4·5: ADR-011 근거의 변경, 무기한 갱신과 사슬 총수명 상한 가운데 고르기). ADR-013 결정 1의 문장이 바뀌는 것도 "승인받는 것" 3으로 따로 두었다.
- Codex가 옛 worktree `.claude/worktrees/P1-001D-1`에 남긴 commit되지 않은 작업(ref `refs/backup/recovery-20261221/wip-P1-001D-1`)은 `990b6e9`로 바꾸지 않고 옮겼고, 그 뒤에 무엇을 남기고 바꿨는지는 ADR-031 "Codex의 commit되지 않은 작업". 옛 worktree는 읽기만 했다.
- **2차 독립 리뷰(79927bd)**: Codex 2A FAIL(high 1·medium 4·low 5), Codex 2B FAIL(high 1·medium 7·low 3, Go 실행 못 함), 새 문맥 Claude PASS(low 2). 결함은 Worker가 자기 상태를 스스로 바꾸게 된 데에 몰려 있어 그 상태 기계를 줄였다(`73a5d2e..1a0e39a`): `worker.json`은 state directory lock 아래에서만 쓰고(Worker·`trust-server`·`enroll`), 믿는 인증서가 바뀌면 stream·channel·설정 follower를 버리고 새로 붙으며, heartbeat마다 `worker.json`을 다시 읽는다. 갱신의 답은 그 요청의 key로만 다루고, 다시 받지 못하는 key는 registry가 `spent`로, gateway가 `Ack.renewal_key_spent`로 말한다. 결함마다의 표는 [증거](evidence/P1-001D/README.md) "결함마다의 처리 (2차 리뷰)".
- **3차 독립 리뷰(553bafb)**: Codex 3A FAIL(medium 4·low 7), Codex 3B FAIL(medium 7·low 3), 새 문맥 Claude PASS(low 2). 결함은 시간과 순서(늦은 답, 끝나지 않는 lock 기다림, 되풀이되는 재접속)와 같은 것의 다른 철자(경로, 망가진 기록의 key 이름, keychain의 오류 꼴)에 모였다. 4차(`cf8c69e..fbbe5e2`)에서 고쳤다: 갱신 요청은 한 번에 하나, state directory를 한 번 풀어 쓰고, lock 기다림은 끝나며(새 package `internal/dirlock`, 명령은 1분), stream마다 등록을 lock 아래에서 읽고, 진전 없는 즉시 재접속은 셋까지, key 이름은 하나씩 건지고 한 key에 한 역할, keychain의 해독 오류는 손상, gateway `prepare`·`rotate`는 하나씩. 값이 있는 rollback의 세 경우를 runbook에 적었다. 결함마다의 표와 자기 점검은 [증거](evidence/P1-001D/README.md) "결함마다의 처리 (3차 리뷰)".
- **4차 독립 리뷰(f63c00f)**: Codex 4A FAIL(medium 4·low 5), Codex 4B FAIL(medium 6·low 6), high 없음, 새 문맥 Claude PASS(low 1). 3차가 더한 "경로를 한 번 풀기"가 명령마다 다르게 쓰인 것이 대부분이었다. 5차(`5ba492c..d02c410`)에서 푸는 곳을 늘리지 않고 푸는 것을 뺐다: 모든 명령이 directory 인자를 입구에서 `dirlock.Dir`(정리만)로 한 번 정하고 lock도 그 철자로 연다. `serve`는 두 인증서를 gateway lock 아래에서 함께 읽고, `--replace`는 기록의 이름을 대소문자 없이 맞추며, Worker는 보낸 것의 답만 살아 있음과 진전으로 친다. dirlock은 directory가 아닌 것과 끝난 기다림을 거절한다. reviewer가 빠졌다고 한 승인 문장마다 받는 항목은 [증거](evidence/P1-001D/README.md) "빠졌다고 한 줄과 받는 항목", 명령 × 철자 표와 결함마다의 표도 거기 있다. 남은 경쟁(명령 도중에 그 경로를 옮김)은 ADR-031 한계 18.
- 다음: 6차 독립 리뷰(ADR-031 "리뷰 기록과 계획": `git log --first-parent 990b6e9..HEAD`는 Codex CLI가 첫, 새 문맥 Claude Code가 둘째. `990b6e9`의 둘째 자리는 비어 있다), CI, 명시 승인(ADR-031 "승인받는 것" 1–13). 5차는 Codex A·B FAIL, 새 문맥 Claude PASS였고 6차 수정(`58642c3..1c33546`)이 다루었다. 7일은 실제 시계로 기다리지 않았다. lock은 macOS에서만 돌렸다(Linux·Windows는 vet만).

## P1-GATE와 P1-003D 인계 (2026-12-22 밤)
- **2026-12-24 (소유자 지시 31 뒤, OPS-012)**: 이 절의 아래 기록들이 적은 "gate 보고서와 사람 승인이 남았다", "남은 것은 gate 보고서와 사람의 승인이다", "답 전에는 P2의 어떤 것도 시작하지 않는다"는 지시 31 전의 규칙과 그 규칙 아래에서 한 결정이다. [ADR-038](../docs/adr/ADR-038.md)이 main에 반영되고 검증된 뒤에는 gate의 조건이 모두 채워지고 gate 보고서의 두 독립 reviewer가 통과하면 결과를 보고하고 답을 기다리지 않고 P2의 첫 task를 시작한다(위 "OPS-012 인계", gate 보고서 "P2 진입 가능 여부"의 2026-12-24 뒤의 주). 막는 것은 그대로다. **gate는 통과가 아니고 P1-GATE는 `BLOCKED`이며 P2에 들어가지 않았다.**
- **2026-12-24 (gate 보고서, 독립 리뷰 3차 뒤)**: `67f3a32`의 리뷰 3차: Codex CLI FAIL(medium 2, low 3. 앞의 일곱은 닫힘), 새 문맥 Claude PASS(결함 없음, 참고 둘). 원인 분석(ADR-035 결정 7)과 판정이 적힌 곳의 점검표는 증거 README "gate 보고서의 독립 리뷰"에 있다: 고친 한 곳 외의 같은 판정을 두는 것이 2·3차에 되풀이되어, 리뷰 회차는 보고서 "독립 리뷰 결과"에만, 재측정 계획은 "다시 재기"에만 적고 다른 곳은 가리키게 했다. 재측정은 CSV의 변형마다 전송으로 정한다: WSS가 드는 다섯(`s11_*_Bwss`, `s11_*_ABwss`, `s12_keepsaving_Bwss`)만 `--gateway-wss`를 더해 표시하고, 그 밖과 PRD 20·26행은 제품 Compose 정의 그대로. 목록은 P1-003J의 diff가 정해질 때 정하고 `s12_keepsaving`과 그 WSS 변형을 반드시 넣는다. 2와 3의 때의 선택은 막지 않는 항목으로 옮겼다(기본값: 셋 모두 P1-003J).
- **2026-12-24 (gate 보고서, 독립 리뷰 2차 뒤)**: `efb5ada`의 리뷰 2차: Codex CLI FAIL(medium 3, low 4), 새 문맥 Claude PASS(low 4). 고친 것: ADR-029 결정 7 (가)는 필수 task P1-003J가 열린 동안 충족이 아니다(P1-003E까지는 충족). P1-003J를 ACTIVE_TASKS에 `IN_PROGRESS`로 더했고(branch `agent/P1-003J-1`, commit `832e1d4`·`25f5b62`, PR 없음) P1-GATE의 `depends_on`에 넣었다. **P1-GATE는 `BLOCKED`다**(P1 prompt 8행): P1-003J의 merge와 재측정, PR #37의 리뷰(소유자의 runner 결정 BL-150) [2026-12-24 뒤의 상태: 소유자가 지시 26 1절로 등록 삭제를 승인했고 둘을 지웠다(context/evidence/OPS-007/runner_unregistration.txt, 지금 0개). PR #37의 리뷰는 그 기록까지 본다. gate 보고서(context/gates/P1_GATE.md)의 같은 문장은 gate를 다시 판정할 때 고친다], 다시 판정한 보고서의 리뷰, 그 뒤 소유자의 답을 기다린다. 막힌 것을 푸는 일은 계속한다. 결함 셋 가운데 2(ADR-034 한계 14)와 3(ADR-016 한계 19)은 P1-003E 전부터 있었다: 소유자는 그 둘을 앞의 때에 둘 수 있고, 1만으로도 Exit Criterion 7은 충족이 아니다. 두 Mac 동기화 측정도 `--gateway-wss`를 더한 Compose 정의였다(재측정은 WSS가 드는 변형만 option을 더해 표시하고 그 밖은 제품 정의 그대로: 3차 뒤 고침, 계획은 gate 보고서 "다시 재기", BL-054). **gate는 통과가 아니고 P2에 들어가지 않았다.**
- **2026-12-24 (gate 보고서, 독립 리뷰 1차 뒤)**: `8244e71`의 리뷰 1차는 둘 다 FAIL이었다(Codex CLI high 2, medium 4, low 5. 새 문맥 Claude medium 1, low 8). 한 번에 고쳤다. Exit Criteria 열아홉 가운데 충족 열여섯(1–6, 8–16, 19). 7은 전체로 충족이 아니다: 30초의 지연은 보였고, 지시 19 §4의 보호(잃지 않기, 쓰다 만 내용을 게시하지 않기)에 어긋나는 동작 셋(ADR-034 한계 2·14, ADR-016 한계 19)이 남았다. P1-003J(branch `agent/P1-003J-1`, main `dde676b`에서 시작, 구현 Claude Code)가 고친다. 17은 부분이다: PRD 20·26행의 값은 목표를 크게 밑돌지만, 잰 stack은 측정 사본의 Compose 정의에 `--gateway-wss`가 더해진 것이고 제품 Compose 정의 그대로가 아니다. P1-003J가 merge된 main에서 제품 정의 그대로, 영향받는 동기화 시나리오의 두 Mac 재측정과 한 실행으로 다시 잰다(Worker log를 남긴다). 18은 충족이 아니다: OPS-007(PR #36)은 독립 리뷰가 끝나기 전에 merge되었고 그 리뷰(PR #37)는 소유자의 runner 등록 결정(BL-150)을 기다린다 [2026-12-24 뒤의 상태: 소유자가 지시 26 1절로 등록 삭제를 승인했고 둘을 지웠다(context/evidence/OPS-007/runner_unregistration.txt, 지금 0개). PR #37의 리뷰는 그 기록까지 본다. gate 보고서(context/gates/P1_GATE.md)의 같은 문장은 gate를 다시 판정할 때 고친다]. 네 조건 가운데 셋째만 보였다. orchestrator는 앞의 결정(`cc86904`: 조건이 보이면 묻지 않고 P2로)을 거두었다: gate의 결과를 먼저 보고하고 소유자의 답 전에는 P2의 어떤 것도 시작하지 않는다(지시 19 §8의 둘째 갈래). **gate는 통과가 아니고 P2에 들어가지 않았다.** 바로 아래 두 줄("최종본, 리뷰 전", phase 2)은 그 전의 기록이다.
- **2026-12-24 (gate 보고서 최종본, 리뷰 전)**: main CI run 51375970409(`dde676b`) 성공, P1-003E `DONE`. PRD 20·26행을 Mac mini에서 쟀다([nfr_b6c1234/](evidence/P1-GATE/nfr_b6c1234/SUMMARY.md)). Exit Criteria 열여덟 충족, 18과 조건 첫째·둘째는 [보고서](gates/P1_GATE.md) 자신의 두 독립 리뷰만 기다린다. 그 뒤의 길은 보고서의 "orchestrator의 결정"(소유자가 확인하지 않은 읽기)이다. **gate는 통과가 아니고 P2에 들어가지 않았다.**
- **2026-12-24 (gate 보고서 phase 2)**: PR #45(P1-003E)는 main `dde676b`이다(squash, tree가 리뷰받은 head `3147e8e`와 같다, head의 CI run 51373112351 성공, `3147e8e`에서 Codex CLI 16차·새 문맥 Claude 15차 둘 다 PASS). 이 branch가 main을 합쳤고(`ab48191`) ACTIVE_TASKS의 P1-003E `pr`·`ci`·`review`·`merged`를 YES로, OPS-008을 `DONE`으로 고쳤다. **P1-003E의 `main_verified`는 PENDING, `status`는 `IN_REVIEW`**: main `dde676b`의 CI run 51375970409가 진행 중이었다. gate 보고서의 남은 자리는 `<!-- main CI 결론 뒤 갱신 (phase 3) -->`와 `<!-- PRD 20·26행 측정 뒤 갱신 (phase 3) -->`(두 Mac에서 진행 중인 측정)다. **gate는 통과가 아니고 P2에 들어가지 않았다.**
- **2026-12-24 (gate 보고서 phase 1)**: main은 `06ebcd3`이다. **PR #46**(OPS-008, ADR-035, 소유자 지시 20: 문서만)은 main `0d20e58`(tree가 리뷰받은 head `a4ad0ae`와 같다, main CI run 51235781924 성공, 독립 리뷰 3차 둘 다 PASS, 명시 승인 지시 20 §10)에 들어갔다: main의 ACTIVE_TASKS는 OPS-008을 아직 `IN_REVIEW`로 적는다(이 branch에 그 항목이 없어 main을 합친 뒤 고친다). **PR #47**(P1-001C 후속, test만)은 main `06ebcd3`(tree가 `2757089`와 같다, main CI run 51254959052 성공, 독립 리뷰 2차 둘 다 PASS)에 들어갔다. PR #45(P1-003E)는 **열려 있다**(merge 전): [gate 보고서](gates/P1_GATE.md)는 그 증거를 "충족(branch)"로 적고 merge commit·main CI·(라)의 자리를 `<!-- P1-003E merge 뒤 갱신 (phase 2) -->`로 남겼다. 소유자 지시 24·25를 [audits/2026-12-24_OWNER_INSTRUCTION_24.md](audits/2026-12-24_OWNER_INSTRUCTION_24.md)·[_25.md](audits/2026-12-24_OWNER_INSTRUCTION_25.md)에 옮겼다. gate는 통과가 아니고 P2에 들어가지 않았다: 네 조건 가운데 보인 것이 없다.
- **2026-12-23 (소유자 지시 19 뒤)**: P1 gate는 통과가 아니고 **P2에 들어가지 않았다.** 지시 19 §2가 PRD 22행의 30초를 "원본 PC의 저장 → 다른 PC의 적용"으로 확정했고(게시를 시작으로 바꾸지 않는다) main `b9f7638`은 채우지 못한다(일곱 표본 35.2–53.9 s). 고치는 P1-003E(ADR-034, branch `agent/P1-003E-1`)는 진행 중이고 merge되지 않았다. [gate 보고서](gates/P1_GATE.md)는 지시 19 §8의 열 절, §7의 Exit Criteria 열아홉(열 행이 "P1-003E merge 뒤 다시"), 조건부 승인의 네 조건과 정책 문장(조건부 승인이 인정되는지는 소유자가 정한다)을 담았다. ADR 상태 줄을 승인 글이 저장소에 있는 것만 고쳤다: ADR-025·026·030(지시 9), ADR-031("38 승인"), ADR-033("42 승인", 지시 19 §1). ADR-009·021·024는 남겼다(보고서 "사람이 정할 것" 5-5). 남은 것: P1-003E merge 뒤 보고서의 `<!-- P1-003E merge 뒤 갱신 -->` 자리, (라)의 main 끝 실행(`b9f7638`의 중간 실행 출력은 orchestrator가 준다).
- **P1 gate는 통과하지 않았다: 준비만 main에 있다.** 자동 smoke(`TestP1GateSmoke`: `make test-integration`이 돌린다)와 [절차서](../docs/runbooks/P1_GATE_SMOKE.md)는 [PR #39](https://github.com/heracles-jo/ai-engineering-os/pull/39)(main `6da7b0a`), 실제 Mac 두 대 실행 1의 증거·절차서 수정·충돌 중 status·diff 단계는 [PR #41](https://github.com/heracles-jo/ai-engineering-os/pull/41)(main `2223657`, merge 뒤 main CI 성공)로 들어갔다. 둘 다 독립 리뷰 둘 PASS와 CI 성공 뒤의 merge다. 두 번째 PC는 사용자가 2026-12-22에 제공했다([지시 기록](audits/2026-12-22_OWNER_INSTRUCTION_11.md)). gate 보고서(`context/gates/P1_GATE.md`)와 사람 승인이 남았다. P2로 넘어가지 않는다.
- [PR #40](https://github.com/heracles-jo/ai-engineering-os/pull/40)(main `dcb73fb`, main CI 성공): `TestStagingIsBounded`가 2026-12-22 08:50 UTC부터 날짜 때문에 실패하던 것을 고쳤다(test만). 그 전의 branch는 main을 합쳐야 `make check`가 통과한다.
- **P1-003D ([PR #43](https://github.com/heracles-jo/ai-engineering-os/pull/43), main `9bac5d1`, DONE)**: 실제 두 대 실행에서 `config diff`가 한 번 실패한 원인은 상대 경로 `--state-dir`였다(제품 결함: git은 다른 directory에서 실행되어 상대 `GIT_DIR`가 아무것도 가리키지 않았다). PR #41의 증거 README가 "원인은 모른다"고 적은 곳은 이 PR에서 고쳤다. 1차 리뷰는 둘 다 FAIL(Codex CLI high 1: `filepath.Abs`가 symlink를 거친 작업 directory에서 다른 directory를 고른다), 2차(`be8c85e`: `gitexec.Locate`)는 새 문맥 Claude PASS·Codex CLI FAIL(새 high 2: 그 함수만 link를 풀어 등록·서명 쪽과 다른 directory를 고를 수 있다)이었다. 3차(`e1d05c9`)는 작게 되돌렸다: 절대 경로와 도는 Worker의 입구는 main 그대로, 상대 경로는 글자로 만든 절대 경로가 OS가 읽은 directory와 같을 때만 쓰고 다르면 쓰기 전에 거절한다. 3차 리뷰: 새 문맥 Claude FAIL(medium 1: 서명 key를 읽는 쪽의 읽기를 guard가 견주지 않았다), Codex CLI는 판정 없음(provider의 내용 검사에 걸림). 4차(`d517031`)에서 guard가 세 읽기를 모두 견준다. 4차 리뷰: 새 문맥 Claude PASS, Codex CLI FAIL(medium 1: 저장소를 여는 쪽에서 첫 확인의 실패가 끝이 아니었다). 5차(`c075c71`)에서 고쳤다. 5차 리뷰와 CI가 남았다. 남는 후속 제안: `gitexec.OK`가 git의 128을 "없다"로 돌려주는 것([증거](evidence/P1-003D/README.md)). **5차(`33dc83f`)에 Codex CLI와 새 문맥 Claude가 같은 commit에서 PASS했고, CI 성공 뒤 agent가 merge했다(조건부 merge: 두 reviewer 모두 high risk 목록에 걸리지 않는다고 보았다). main의 tree가 그 commit과 같고 main CI run 51054575465가 성공했다.** 이 항목의 앞 문장들은 그때그때의 기록이다.
- 고친 binary(main `9bac5d1`)로 실제 두 대 실행을 다시 했다(실행 2, 상대 경로 `--state-dir`): a–e PASS, 충돌 중 `config diff`가 exit 0([증거](evidence/P1-GATE/two_mac_run_2/two_mac_run_2.md)). **남은 것은 gate 보고서(`context/gates/P1_GATE.md`)와 사람의 승인이다.** P1-001D(PR #38)는 이미 main에 있다(`8c99c90`). 보고서는 P1-001C(PR #42)가 main에 들어간 뒤에 확정한다(이 줄의 옛 판은 "P1-001D와 P1-001C가 main에 들어간 뒤에 쓴다"였다: PR #44 리뷰 뒤에 고쳤다). gate에서 사람이 정할 것: PRD 22행의 "설정 변경 이벤트"가 게시인가 편집인가(게시 기준 5.4–16.0 s, 편집 기준 35.6·37.2·53.9 s로 쟀다).
- 2026-12-23: ADR-029 결정 7 (가)·(나)·(다)의 기록을 정상화했다([evidence/P1-GATE/decision7/](evidence/P1-GATE/decision7/)): P1-001C는 PR #42가 열려 있어 `IN_REVIEW`로 적었다(main에 없다). P1-004B는 명시 승인의 기록을 찾지 못해 `IN_REVIEW` 그대로다.
- 2026-12-22: gate 보고서 초안을 썼다([context/gates/P1_GATE.md](gates/P1_GATE.md), PR은 아직). P1-001C의 merge 뒤 확정한다. **gate는 통과가 아니다**: 판정은 제안이고, ADR-029 결정 7(가)·(나)가 아직 채워지지 않았다(보고서의 "gate 전에 남은 일").
- 2026-12-22부터 구현과 리뷰를 두 장비(이 Mac과 두 번째 Mac)와 세 CLI(Claude Code, Codex CLI, Antigravity CLI)에 나누어 한다(위 지시 기록). 필수 리뷰 둘은 그대로다: Antigravity의 검토는 그것을 대신하지 않는다.

## 병렬 개발과 전달 — 2026-12-22의 기록이다(그 뒤의 상태는 위 절들) (사용자 지시 2026-12-22: [7](audits/2026-12-22_OWNER_INSTRUCTION_7.md), [8](audits/2026-12-22_OWNER_INSTRUCTION_8.md), [9](audits/2026-12-22_OWNER_INSTRUCTION_9.md), [10](audits/2026-12-22_OWNER_INSTRUCTION_10.md))
- **운영 방식.** Claude Code가 Orchestrator이자 구현 A, Codex CLI가 구현 B다(P1에서도 둘을 함께 쓰는 것을 사용자가 승인했다. Codex는 사용자가 로그인한 그대로: API key나 새 과금 없음). 구현 agent마다 worktree와 branch가 따로이고 동시에 둘까지다. 공유 상태 파일(`context/`)은 Orchestrator가 마지막에 정리한다. 독립 리뷰는 그대로 둘이다(Claude 구현이면 Codex CLI가 첫 reviewer, Codex 구현이면 새 문맥의 Claude Code agent). 쌓은 PR은 실제 의존이 있을 때만이다.
- **우선순위(지시 10).** 제품 기능의 구현이 먼저다. merge·conflict·기록은 CI와 리뷰를 기다리는 시간에 한다. 품질 기준·보안 정책·독립 리뷰·사용자 승인·자동 merge 조건은 그대로다. 새 정책 문서·ADR·도구를 이 지시 때문에 만들지 않는다.
- **전달의 기록(지시 8).** 새 체계 없이 `context/ACTIVE_TASKS.yaml`의 `status`와 `delivery`(ADR-029)로 적는다. PR을 열었거나 리뷰·CI가 끝난 것만으로는 DONE이 아니다.
- **2026-12-22 15시 45분의 상태.** main `37df047`. 이날 main에 들어간 것: #30(P1-004B, `5e8a496`), #36(OPS-007, `5ad04ab`), #31(OPS-006, `a444915`), #32(P1-002C, `7534096`) — 넷은 저장소 주인의 계정이 GitHub에서 merge했다(이 세션은 그 넷의 merge 명령을 내지 않았다. agent의 `gh`도 같은 계정이어서 GitHub의 기록만으로는 가릴 수 없다: ADR-032) — 와 #34(P1-006, `5d13406`)·#35(P1-004C, `37df047`): 이 둘은 agent가 merge했다(명시 승인, 리뷰 둘 PASS, CI 성공 뒤). 열린 PR: #37(OPS-007의 후속: 이 기록이 든 PR), #38(P1-001D: 5차 리뷰와 CI 중, 명시 승인 대상).
- **진행 중인 구현.** P1-001D(replay·idempotency·lease·인증서 갱신. Claude Code, `agent/P1-001D-2`, PR #38), P1-001C(인증된 WSS fallback. Codex CLI가 구현 중, `agent/P1-001C-1`: P1-001D 위에 쌓았다 — 같은 연결 code를 고친다. 새 의존성 `github.com/coder/websocket`은 ADR-009가 아직 제안이어서 명시 승인 대상이다).
- **다음.** P1-001D의 5차 리뷰와 승인 요청(ADR-031 "승인받는 것" 1–12) → P1-001C의 검증·리뷰·PR → P1-GATE(둘째 PC가 필요하다: D2). P2는 사용자의 gate 승인 전에는 시작하지 않는다.
- **(2026-12-24: 끝났다. 소유자 지시 26 1절의 승인으로 orchestrator가 등록 둘을 지웠고 지금은 0개다: [증거](evidence/OPS-007/runner_unregistration.txt). 아래는 그 전의 기록이다.)** 주인이 할 일(agent가 하지 않았다). self-hosted runner 둘(`aeos-synology-linux-01`, `heracless-Mac-mini`)의 등록이 public 저장소에 남아 있다: workflow는 그 label을 쓰지 않지만, 등록을 지우는 것만이 fork PR이 그 runner에 닿지 않는다는 확실한 보장이다([runbook](../docs/runbooks/CI_RUNNERS.md)).

## P1-004B 인계
- **2026-12-23 (그 뒤): DONE** — #30의 명시 승인은 대화에 있었다: 소유자가 #30을 직접 merge한 1분 뒤 세션에 "아니 승인대기라고 해서 30을 승인 했더니 …"라고 적었다. 그 글을 [audits/2026-12-23_OWNER_APPROVALS_30_38.md](audits/2026-12-23_OWNER_APPROVALS_30_38.md)에 옮겨 적고 그것을 근거로 `DONE`으로 고쳤다(해석이 틀리면 소유자가 바로잡는다). 바로 아래 줄의 "그래도 IN_REVIEW다"는 그 전의 기록이다.
- **2026-12-23 (P1-GATE의 기록 정상화): main에 있다** — PR #30, main `5e8a496`(감사 도구 `MERGED_INTO_MAIN`), main CI run 50949019490 성공. #25는 `CLOSED_REPLACED by #30`([audits/CLOSED_UNMERGED.json](audits/CLOSED_UNMERGED.json)). **그래도 IN_REVIEW다**: #30의 명시 승인의 글을 저장소 기록에서 찾지 못했다(orchestrator와 소유자의 확인 필요). 아래 줄들은 merge 전의 기록이다. 대조: [evidence/P1-GATE/decision7/not_verified_and_closed.txt](evidence/P1-GATE/decision7/not_verified_and_closed.txt).
- **main에 들어갔다 (2026-12-22 10:55 KST, PR #30, main `5e8a496`. DONE).** 아래는 PR이 열려 있던 때의 기록이다.
- **DONE이 아니다.** 구현(Codex, `3a77810`)과 일곱 round의 수정(Claude Code)이 독립 리뷰를 통과했다: 마지막 round에서 Codex(Part A·Part B)와 Claude Code 새 문맥 reviewer가 `076edb9`에서 high·medium 없음. 리뷰받은 head는 `agent/P1-004B-1`(`076edb9`, base `9007a00`, worktree `.claude/worktrees/P1-004B-1`)이고 그대로 둔다.
- 그 branch는 squash 전의 P1-004D/E branch 위에 있어서, 변경(`9007a00..076edb9`)을 main `c6d7813` 위로 옮긴 복구 branch가 `agent/P1-004B-2`(worktree `.claude/worktrees/P1-004B-2`)다. 옮기다 main에 그 뒤 들어온 log 줄 셋(P1-004E의 `revision_unverified`, P1-002B의 git version 경고, P1-004E의 감사하지 못한 거부)을 이 task의 규칙(오류의 글을 log에 싣지 않는다)에 맞췄다: [ADR-024](../docs/adr/ADR-024.md) 결정 35. 승인된 ADR-028과 ADR-023의 log 줄의 꼴이 바뀌므로 명시 승인 요청에 따로 적는다.
- 복구 PR은 [#30](https://github.com/heracles-jo/ai-engineering-os/pull/30)(`agent/P1-004B-2`, base main)이고 열려 있다. PR #27(OPS-004)이 main에 들어와(`7f1d88d`) 이 branch에 합쳤다(merge commit `a5301f9`, P1-004B 항목에 `delivery` 기록을 더했다). 옮긴 diff(`7f1d88d..de88c86`)의 독립 리뷰 둘은 PASS(Codex CLI Part A low 4·Part B low 5, 새 문맥 reviewer low 1)이고, 그 low 가운데 문서의 것은 문서 commit으로 고쳤다(증거 README의 "아홉째" 절).
- 다음: 최신 commit의 CI, 사람의 명시 승인(migration 00011, 감사·인증·비밀 처리와 log의 가림을 바꾼 호출하는 쪽, OpenTelemetry 의존성, ADR-028·ADR-023의 log 줄), merge 뒤 main의 CI. #30이 main에 들어간 뒤의 문서 PR에서 `context/audits/CLOSED_UNMERGED.json`에 #25의 기록(`replaced_by` 30)을 더한다: `scripts/pr-audit.py`는 `replaced_by`가 `MERGED_INTO_MAIN`인 PR일 때만 그 기록을 받으므로 그 전에는 넣을 수 없다.
- 열린 low(고치지 않고 기록만)는 [증거 README](evidence/P1-004B/README.md)의 "열린 low". 뺀 강화는 제안 task P1-004F·P1-004G·P1-004H(승인 전)다.

## P1-006 인계
- **2026-12-23 (P1-GATE의 기록 정상화): DONE** — PR #34, main `5d13406`(감사 도구 `MERGED_INTO_MAIN`), main CI run 50987714299 성공, PR #34 본문의 2차 리뷰 둘 다 PASS, 승인은 지시 9의 3절. 처음의 #26(NOT_VERIFIED)의 변경이 main에 든 길은 [evidence/P1-GATE/decision7/not_verified_and_closed.txt](evidence/P1-GATE/decision7/not_verified_and_closed.txt). 아래 줄들은 merge 전의 기록이다.
- **main에 들어갔다 (2026-12-22 15:10 KST, PR #34, main `5d13406`. DONE).** 리뷰 둘 PASS(`2f0cb5b`), CI run 50986037828, 사용자의 명시 승인과 merge 지시 뒤에 agent가 merge했다. main의 run 50987714299 성공. CI에 job `linux amd64 (compose)`가 생겼다. 아래는 PR이 열려 있던 때의 기록이다("남은 것", "이 branch를 지우기 전에"는 그때의 말이다: #35는 main을 합쳤다).
- **DONE이 아니다.** 구현(Codex, `820a49f`)과 일곱 round의 수정(Claude Code)이 독립 리뷰를 통과했다: 마지막 round에서 Codex CLI(low 7)와 Claude Code 새 문맥 reviewer(low 5)가 `f418d8e`에서 high·medium 없음. 리뷰받은 head는 `agent/P1-006-1`(`f418d8e`, base `eedf860`, worktree `.claude/worktrees/P1-006-1`)이고 그대로 둔다.
- 처음의 PR #26은 merge된 것으로 보이지만 main이 아니라 base branch `agent/P1-004B-1`로 들어갔다. 이 task는 P1-004B에 의존하므로, 변경(`eedf860..f418d8e`, 36 commit, 101 파일)을 P1-004B의 복구 branch `agent/P1-004B-2`(`de88c86`, PR #30) 위로 옮긴 branch가 `agent/P1-006-2`(worktree `.claude/worktrees/P1-006-2`)다. 충돌은 `cmd/controlplane/main_test.go`(양쪽 test를 다 남겼다)와 context 문서 셋이었다. log 줄은 고칠 것이 없었다(`TestNoLogCallCarriesAnError` 통과). [증거](evidence/P1-006/README.md)의 "main 쪽으로 옮기기".
- 옮긴 diff(`de88c86..2f7f1b2`)의 독립 리뷰 둘은 PASS(Codex CLI 0.179.0 `gpt-6.3-astra` low 3, 새 문맥 reviewer `claude-fable-5-2` low 2)이고 그 low는 문서로 다뤘다. 그 뒤 base `agent/P1-004B-2`(`a50a524`)를 merge로 합쳤다.
- **지금 (2026-12-22 오후)**: PR은 [#34](https://github.com/heracles-jo/ai-engineering-os/pull/34)다(base main). main `7534096`을 합쳤고(`7584c0b`), CI가 GitHub-hosted runner로 바뀌면서 충돌한 workflow를 손으로 풀었다([ADR-025](../docs/adr/ADR-025.md)의 "CI가 GitHub-hosted runner로 바뀐 뒤"). 사용자가 merge를 지시했고("34번은 또 컨플릭 발생 수정및 merge 진행해줘.") 이어서 PR #34의 승인 대상을 명시 승인했다([원문](audits/2026-12-22_OWNER_INSTRUCTION_9.md) 3절). 그 지시가 Linux에서의 Compose 실행 검증을 요구해서 CI에 job `linux amd64 (compose)`(`make test-compose`)를 더했다. 남은 것: 손으로 푼 부분과 그 job의 독립 리뷰 둘(1차는 둘 다 FAIL: workflow가 아니라 승인과 리뷰의 기록 때문이었고 이 commit이 고쳤다), hosted runner의 CI, merge, main의 CI. 그 판정과 run은 PR #34에 적는다. P1-004C(`agent/P1-004C-2`, PR #35)가 이 branch 위에 쌓여 있다: **이 branch를 지우기 전에 #35를 main 쪽으로 옮긴다.**
- 열린 low(고치지 않고 기록만)는 [증거 README](evidence/P1-006/README.md)의 "열린 low". 남은 강화는 제안 task P1-006A–P1-006E(승인 전)다.

## P1-004C 인계
- **2026-12-23 (P1-GATE의 기록 정상화): DONE** — PR #35, main `37df047`(감사 도구 `MERGED_INTO_MAIN`), main CI run 50991113641 성공, PR #35 본문의 `6dd8947..0d001d1` 리뷰 둘 다 PASS, 승인은 지시 9의 4절. 아래 줄들은 merge 전의 기록이다([evidence/P1-GATE/decision7/delivery_check.txt](evidence/P1-GATE/decision7/delivery_check.txt)).
- **main에 들어갔다 (2026-12-22 15:31 KST, PR #35, main `37df047`. DONE).** main의 run 50991113641 성공. 아래는 PR이 열려 있던 때의 기록이다.
- **지금 (2026-12-22 오후)**: PR은 [#35](https://github.com/heracles-jo/ai-engineering-os/pull/35)다(base main). P1-006(#34)이 main에 들어갔고(`5d13406`) 그 main을 합쳤다(`ea2cba1`). 사용자가 ADR-026의 승인 대상 1–10을 명시 승인했다([원문](audits/2026-12-22_OWNER_INSTRUCTION_9.md) 4절: code와 설계의 승인이고 실제 운영 database의 작업은 들지 않는다. P1-004I·P1-004J도 들지 않는다). 그 지시대로 복구 훈련(`make restore-test`)을 hosted runner의 Linux에서 따로 돌려 기록했다(run 50988316166, [ADR-026](../docs/adr/ADR-026.md)의 "CI가 GitHub-hosted runner로 바뀐 뒤, 그리고 승인"). 그러려고 더했던 CI의 job은 독립 리뷰 둘이 승인 범위 밖이라고 해서(M1) 뺐다: workflow는 main과 같다. job을 두는 것은 제안이다(승인 전). 남은 것: 그 수정의 재확인(두 reviewer), 최신 commit의 CI, merge, main의 CI. 판정과 run은 PR #35에 적는다. 아래는 그 전의 기록이다.
- **DONE이 아니다.** Codex의 구현(`605fe48`)과 Claude Code의 여덟 round의 수정이 독립 리뷰를 통과했다: Codex CLI 8차(Part A low 6, Part B low 6)와 Claude Code 새 문맥 reviewer 9차(low 0)가 `05e7ff8..a31c3e6`에서 high·medium 없음. 리뷰받은 head는 `agent/P1-004C-1`(`a31c3e6`, base `4791f49`, worktree `.claude/worktrees/P1-004C-1`)이고 그대로 둔다.
- 그 base는 main에 들어가지 못한 `agent/P1-006-1`이어서, 변경(`4791f49..a31c3e6`, 19 commit, 58 파일)을 P1-006의 복구 branch `agent/P1-006-2` 위로 옮긴 branch가 `agent/P1-004C-2`(worktree `.claude/worktrees/P1-004C-2`)다. 옮긴 diff(`2f7f1b2..0c15eaa`)도 두 reviewer가 PASS(Codex CLI low 4·6, 새 문맥 reviewer low 2). 그 뒤 `agent/P1-006-2`의 `936276a`(PR #34)를 합쳤고(충돌은 PROJECT_STATUS.md 하나), 리뷰의 low와 B-L19(안내하는 git 명령도 저장소 안에서는 시작할 때 include를 처리한다)를 문서로 고쳤다: 그 merge와 문서 commit의 확인은 PR에 적는다. backup의 위협은 T-46이다. [증거 README](evidence/P1-004C/README.md)의 "main 쪽으로 옮기기".
- 다음: push와 PR(P1-004B의 PR #30과 P1-006의 PR #34가 먼저), 최신 CI, 사람의 명시 승인(ADR-026의 "승인받는 것" 열 가지). code의 거부 문장의 "in that repository"는 저장소 안에서 돌리라는 말로 읽힐 수 있다: 바꿀지는 보고했다.
- 열린 low는 증거 README의 "열린 low와 그 밖의 처분"(A7–A11, B-L12, B-L14, B-L15, B-L17, B-L18은 열림. A6, B-L16은 처분을 적었고 닫는 것은 reviewer). 남은 강화는 제안 task P1-004I·P1-004J(승인 전)다.

## 사용자의 요청을 받는 방식 (사용자 지시 2026-12-21, [원문](audits/2026-12-21_OWNER_INSTRUCTION_5.md) 첫째·둘째 글)
- **따로 받은 요청은 기존 개발의 추가 작업이다.** 사용자가 특정 작업을 따로 요청해도, 기존 개발을 중단하라고 명시하지 않았으면 그 요청은 기존 자율 개발 과정(AGENTS.md "운영 방식")에 더해진 작업이다. 추가 작업을 마치면 멈춰 있던 기존 개발을 묻지 않고 다시 잇는다.
- 순서를 정한 요청("최우선", "잠시 보류")은 그 순서대로 하고, 끝나면 보류한 것으로 돌아간다.
- PR 생성, 리뷰 완료, CI 통과, merge 완료, conflict 해소, task 하나의 완료, 문서 갱신, 진행 보고는 멈출 이유가 아니다. CI나 승인을 기다리는 동안에는 의존성이 채워진 다른 task를 별도 worktree에서 잇는다. "다음 작업을 진행할까요", "merge를 진행할까요" 같은 질문을 되풀이하지 않는다.
- **바뀌지 않는 것**: 멈추고 확인하는 경우, 독립 리뷰 둘, merge 조건, 명시 승인이 필요한 변경, 금지, Phase gate는 AGENTS.md 그대로다. 이 절은 그것들을 넓히지 않는다: 명시 승인이 필요한 일은 보류해 두고 다른 일을 잇는다. 현재 Phase의 task와 exit criteria를 채울 때까지 이어 가고, 다음 Phase 진입은 사람 승인이다(2026-12-24에 바뀌었다, 소유자 지시 31, [ADR-038](../docs/adr/ADR-038.md): gate의 조건이 모두 채워지면 보고하고 답을 기다리지 않고 다음 Phase로 간다. 위 "OPS-012 인계").

## CI는 GitHub-hosted runner에서 돈다 (OPS-007, 사용자 지시 2026-12-22 오후, [원문](audits/2026-12-22_OWNER_INSTRUCTION_6.md), [ADR-032](../docs/adr/ADR-032.md), [runbook](../docs/runbooks/CI_RUNNERS.md))
- 저장소가 public이 되었고 CI는 GitHub의 Standard hosted runner로 돌아갔다: `ubuntu-24.04`, `macos-15`. self-hosted runner(ADR-022)는 쓰지 않고 그리로 넘어가는 길도 없다. **아래의 글 가운데 "CI는 주인의 self-hosted runner 둘에서 돈다", "Linux job은 NAS에서 27분", "runner는 job을 하나씩 돈다"는 2026-12-21–22의 일이다.**
- job은 다섯이고 나란히 돈다(처음에는 넷이었다. P1-006이 `linux amd64 (compose)`(`make test-compose`)를 더했다): `linux amd64 (go, web, docs)`(`make check`, Linux binary의 실행과 `make supply-chain`, PR에서 `make contract-breaking`), `linux amd64 (integration)`(`make test-integration`), `linux amd64 (e2e)`(`make test-e2e`), `macos arm64 (go)`(`make go-check`, PR에서만). **"CI 통과"는 run 전체의 성공이다**: 첫 job 하나의 성공이 통합·e2e의 통과를 뜻하지 않는다. 첫 run 전체가 6분 10초였다(전에는 Linux job 하나가 35분쯤).
- cache(mise의 도구, Go의 module과 build cache, pnpm store, Playwright의 browser)는 main의 push의 run만 저장하고 PR의 run은 읽기만 한다. macOS job은 cache를 쓰지 않는다.
- **workflow를 고칠 때**: `make docs-check`가 글자로 본다. `runs-on`은 `ubuntu-24.04`나 `macos-15`뿐, `uses`는 `…@<40자리 commit id> # vX.Y.Z`, `permissions`는 맨 위에 한 번 `contents: read`뿐, 그리고 `continue-on-error`·`self-hosted`·`pull_request_target`·`workflow_run`·`secrets`라는 글자는 주석에도 쓸 수 없다. 새 job을 더하면 cache를 저장하는 단계를 main의 push로 묶는다(ADR-032 결정 4).
- **2026-12-24: self-hosted runner 둘의 등록을 지웠다(지금 0개).** [소유자 지시 26](audits/2026-12-24_OWNER_INSTRUCTION_26.md) 1절이 id 21·22의 GitHub 등록 삭제를 승인했고, orchestrator가 직전에 id와 이름을 확인한 뒤 그 둘만 지우고 뒤에 0개인 것을 확인했다([증거](evidence/OPS-007/runner_unregistration.txt)). NAS와 Mac mini의 data·설정·개발 환경·runner process는 건드리지 않았다(그 기계에서 process를 멈추는 것은 소유자의 일). ADR-032 결정 7의 runner 등록 항목, runbook "보안", 위협 모델 55번을 고쳤다(4차 리뷰 뒤: T-44의 상태 칸, 57번, runbook의 다시 돌리기 설명도). 지시 6의 6절 "외부 Fork PR이 Self-hosted Runner에서 실행되지 않도록 한다"는 부를 runner가 없다는 것으로 채워졌다. runner를 다시 등록하지 않는다. 외부 run을 승인하기 전의 확인(runbook의 여섯 단계)은 그대로 한다. 남은 것: 이 기록까지를 두 reviewer가 다시 보는 것(PR #37). 지시 26의 2–4절(P1-003J의 C, 성능 개선 backlog, P1 마무리)은 각각 그 branch가 기록한다.
- (2026-12-22–23의 기록: 그때의 말이다) **주인이 할 것 (agent가 하지 않았다)**: self-hosted runner 둘(`aeos-synology-linux-01`, `heracless-Mac-mini`)이 아직 이 public 저장소에 등록되어 있다. 떼기를 권한다(runbook "보안"의 명령). 그때까지는 외부 기여자의 run을 승인하기 전에 **그 run이 쓰는 workflow 파일 전체**를 본다(runbook "외부 pull request의 run을 승인하기 전에"의 여섯 단계: head의 파일이나 변경이 아니라 run의 "Workflow file"이고, 확정하지 못하면 승인하지 않는다). 전환 전의 run은 다시 돌리지 않는다. 승인 설정은 2026-12-22에 agent가 모든 외부 기여자로 올렸다. **주인의 결정(등록을 뗄지)은 아직 없다**: 그때까지 지시 6의 6절의 "외부 Fork PR이 Self-hosted Runner에서 실행되지 않도록 한다"는 일부만 채워진 것이다.
- **이 전환 때문에 멈춘 것 (2026-12-22 14시 KST의 상태. 전환이 main에 들어가면 이어 간다)**:
  - [PR #34](https://github.com/heracles-jo/ai-engineering-os/pull/34)(P1-006, `03ac4e3`)와 [PR #32](https://github.com/heracles-jo/ai-engineering-os/pull/32)(P1-002C, `26385c8`): 독립 리뷰 둘 PASS, 그 commit의 self-hosted CI 성공. 사용자에게 승인을 요청해 둔 상태다. [PR #35](https://github.com/heracles-jo/ai-engineering-os/pull/35)(P1-004C, `f94965e`)는 #34 위에 쌓여 있고 리뷰 둘 PASS, 최신 commit의 CI는 없다. [PR #31](https://github.com/heracles-jo/ai-engineering-os/pull/31)(OPS-006, `20062c5`)은 리뷰 셋째 round에서 둘 PASS, 그 commit의 self-hosted CI(run 50958599439) 성공. **넷 다 이 PR이 main에 들어간 뒤 main을 합쳐 hosted runner에서 다시 돌린다.** #34는 `ci.yml`·`scripts/ci-preflight.sh`·runbook을 고치므로 새 job 구조에 맞춰 손으로 합치고, 그 합친 부분은 다시 리뷰를 받는다.
  - P1-001D: local branch `agent/P1-001D-2`(`f63c00f`, push 전, worktree `.claude/worktrees/P1-001D-2`). 4차 독립 리뷰는 새 문맥의 reviewer PASS(low 1), Codex CLI FAIL(Part A medium 4·low 5, Part B medium 6·low 6. 보고서는 그 세션의 scratchpad에 있었다: 다시 받으려면 같은 commit을 리뷰시킨다). 다음은 5차 수정이다.
  - OPS-005: local branch `agent/OPS-005-1`(`00921a1`), 다시 제안하기 전이다.

## 지금 상태
- **2026-12-23 (P1-GATE의 기록 정상화)**: P1-002C는 DONE(PR #32, main `7534096`. 감사 도구는 `NOT_VERIFIED`이고 patch-id와 파일별 대조로 따로 확인했다: 잃은 것 없음, [evidence/P1-GATE/decision7/not_verified_and_closed.txt](evidence/P1-GATE/decision7/not_verified_and_closed.txt)). OPS-006은 DONE(PR #31, main `a444915`), 그래서 OPS-004도 DONE(PR #31 본문의 조건). 아래 줄들의 "PR #32가 열려 있고"는 그 전의 기록이다.
- **P1-002C: PR #32가 열려 있고 리뷰 중이다 (2026-12-22, branch `agent/P1-002C-1`, base main `7f1d88d`)**: rollback(`Store.Restore`)이 대상의 tree를 올리기와 같은 `index-pack --strict`(같은 상수 `strictObjects`)에 다시 넘긴다. 옛 git이 저장소에 남긴 표준이 아닌 raw mode의 tree로의 rollback은 올리기와 같은 답(422 `config_rejected`, 위반 `bundle.invalid`, 감사 `config.rejected`)으로 거부되고 head·저장소·기다리는 commit은 그대로다. ADR-028 한계 3을 메운다([ADR-030](../docs/adr/ADR-030.md), 제안). **명시 승인 대상**이다(rollback과 서명의 길: task note): 리뷰와 CI를 마치고 승인을 기다리는 동안 다음 task는 이 branch 위에 쌓는다. 독립 리뷰 1차(`5274ddc`)는 둘 다 PASS(Codex CLI low 6, 새 문맥의 reviewer low 4)였고 low를 고쳤다(열린 low 둘: ADR-030 한계 7·8). 남은 것: 수정 commit의 두 reviewer 확인, CI, 사용자 승인. 증거: [context/evidence/P1-002C](evidence/P1-002C/README.md).
- **OPS-004(PR #27)와 P1-002B(PR #28)를 사용자가 명시적으로 승인했다 (2026-12-21 밤, [원문](audits/2026-12-21_OWNER_INSTRUCTION_5.md) 셋째 글)**: ADR-027·ADR-029(#27), ADR-028과 git 최소 version 2.38.0(#28. "기존 rollback 검증 미비점은 P1-002C에서 보완하는 조건으로 승인"), 그리고 두 PR을 Claude Code가 conflict를 풀고 검증한 뒤 merge하는 것. 그 전의 넷째 지시([원문](audits/2026-12-21_OWNER_INSTRUCTION_4.md))는 #24–#28과 그 복구 PR을 조건이 채워지면 묻지 않고 merge하라는 것이다. 리뷰·CI·보호 규칙은 건너뛰지 않는다. merge의 결과는 `context/ACTIVE_TASKS.yaml`의 `delivery`와 [복구 기록](audits/2026-12-21_RECOVERY.md)에 적는다.
- **PR #27은 merge되었다 (2026-12-22 05:45 KST, main `7f1d88d`. 저장소 소유자가 GitHub에서 merge했다)**: head `26c253f`의 CI(run 50874993494)와 merge 뒤 main의 CI(run 50895134229)는 성공. **변경은 main에 있지만 OPS-004는 DONE이 아니다(IN_REVIEW): 그 commit의 11차 리뷰는 통과가 아니었다**: 새 문맥의 reviewer는 PASS(열린 결함 없음), Codex CLI는 기록 쪽 PASS(low 4)·10차 수정의 code 쪽 FAIL(medium 1, low 7: 감사 도구가 실패한 명령의 말에서 url 꼴의 낱말만 가려 다른 말과 명령의 인자는 그대로 실린다). 그 수정은 **OPS-006([PR #31](https://github.com/heracles-jo/ai-engineering-os/pull/31))**에 있고 리뷰와 CI 뒤에 승인을 요청한다(검증 script와 ADR-029의 글을 바꾼다). OPS-006이 main에 들어가고 그 reviewer가 그 medium을 닫았다고 하면 OPS-004를 DONE으로 바꾼다. 11차의 결과는 PR #27에 댓글로 적었다. 그때까지 main의 `scripts/pr-audit.py`는 실패한 `git`·`gh`의 말을 url만 가린 채 출력한다: 그 출력을 기록에 붙일 때는 읽어 보고 붙인다. `scripts/pr-audit.py`를 돌리기 전에 `git fetch origin`을 한다(local의 `origin/main`이 GitHub의 main과 다르면 exit 2다).
- (옛 기록: 2026-12-22 새벽, #27이 merge되기 전에 쓴 것이다. 지금의 상태는 위 항목이다) **OPS-004(PR #27)는 9차 리뷰에서 둘 다 FAIL이었고 고치는 중이었다**: Codex CLI medium 3, 새 문맥의 reviewer medium 1. 고친 것: 감사 도구가 PR을 origin의 저장소에 묻는다(`GH_REPO`를 따르지 않는다), 변형 실행기가 부른 쪽의 `GIT_` 변수를 넘기지 않는다, P1-004E의 리뷰 기록(범위마다의 구현 provider), 낡은 상태 문장들. **결정 10(쌓은 PR의 재발 방지)은 이 PR에서 뺐다**: 사용자의 승인을 받은 뒤에 더한 것이어서 승인의 범위 밖이다. **OPS-005**(branch `agent/OPS-005-1`, `00921a1`)로 따로 제안하고 승인을 요청한다. **10차 리뷰(2026-12-22 02시경)도 통과하지 못했다**: 새 문맥의 reviewer는 PASS(low 1), Codex CLI는 기록 쪽 PASS(low 4)·9차 수정이 더한 code 쪽 FAIL(high 1, medium 2, low 6. 한 번에 하는 실행이 그쪽 안전 필터에서 끊겨 둘로 나눠 돌렸다). 고친 것: 실패한 명령의 말에서 url을 가린다, 받는 url의 꼴을 셋으로 좁혔다, local의 `origin/main`이 그 저장소의 지금 main인지 GitHub에 묻는다(ADR-029 한계 12. `scripts/pr-audit.py`를 돌리기 전에 `git fetch origin`을 한다. 그때는 "하지 않았으면 exit 2다"라고 적었는데 틀린 말이었다: 도구는 fetch를 했는지가 아니라 local의 `origin/main`이 GitHub의 main과 같은 commit인지를 본다). 그때의 계획은 11차 리뷰와 CI가 통과하면 agent가 #27을 merge하는 것이었다(실제로는 위 항목대로 되었다).
- **순서를 지시와 다르게 했다**: 사용자는 "특별한 의존성 문제가 없다면 #27부터 처리한다"고 적었고 agent는 #28을 먼저 merge했다. #28은 조건을 다 채웠고 #27은 변형 검사의 재실행과 9차 리뷰가 남아 있었다. 의존성이 아니라 준비된 순서였다([복구 기록](audits/2026-12-21_RECOVERY.md)).
- **P1-002B는 main에 있다: DONE.** PR #28을 agent가 squash merge했다(2026-12-21 23:36 KST, main `c6d7813`, tree가 리뷰와 CI를 받은 `f785b16`과 같다). merge 뒤 main의 CI(run 50824057765)가 성공했고 `delivery`의 여덟 단계가 모두 `YES`다. **다음은 승인의 조건인 P1-002C다**(rollback이 옛 tree의 raw file mode를 다시 검사한다. rollback과 서명의 길을 바꾸므로 명시 승인 대상).
- **P1-004E는 main에 있다: DONE.** 복구 PR #29를 agent가 squash merge했다(2026-12-21 21:54 KST, main `dfdb573`, tree가 리뷰와 CI를 받은 `4fb73c6`과 같다). merge 뒤 main의 CI(run 50805135292)가 성공했고 `delivery`의 여덟 단계가 모두 `YES`다.
- **쌓은 PR의 복구가 진행 중이다 (사용자 지시 2026-12-21 21시경, [원문](audits/2026-12-21_OWNER_INSTRUCTION_3.md), [복구 기록](audits/2026-12-21_RECOVERY.md). 재발 방지의 제안은 OPS-005다).** 사용자가 #23·#26·#24를 직접 merge했다. **main에 들어간 것은 #23(P1-004D, `ec57500`)뿐이다.** #24(P1-004E)와 #26(P1-006)은 GitHub에 Merged로 보이지만 자기 base branch로 들어갔고, #25(P1-004B)는 base branch가 지워져 merge 없이 닫혔다. 잃은 것은 없다: 원격 branch 둘과 local branch, 백업 ref(`refs/backup/recovery-20261221/`)에 있다. P1-004E는 [PR #29](https://github.com/heracles-jo/ai-engineering-os/pull/29)(base main, #24와 같은 내용)로 다시 올렸다. P1-004B·P1-006·P1-004C는 리뷰 수정이 끝나는 대로 main을 base로 하는 복구 PR로 올린다(P1-004B는 올렸다: [PR #30](https://github.com/heracles-jo/ai-engineering-os/pull/30), branch `agent/P1-004B-2`. 맨 위의 "P1-004B 인계"). 모두 명시 승인이 필요하고, 사용자의 그 merge를 복구 PR의 승인으로 읽지 않는다. **다음 작업자는 먼저 `git fetch origin --prune`과 `python3 -B scripts/pr-audit.py`를 돌린다.**
- **P1-004A: 사용자가 [PR #21](https://github.com/heracles-jo/ai-engineering-os/pull/21)을 승인하고 merge했다 (2026-12-21, main `e996a77`, squash).** 그 commit의 tree는 PR의 head `bc0c72f`와 같다. merge 뒤 main의 CI(run 50736924527)가 성공했고 `delivery`의 여덟 단계가 모두 `YES`다: **P1-004A는 DONE이다.** 승인의 근거는 GitHub의 merge 기록과 사용자가 세션에 적은 말이다(`delivery.approval`). 통합 commit `ff9fba8`은 merge될 때 reviewer가 하나였고, 둘째 리뷰(Codex CLI의 새 문맥: 열려 있는 high·medium 없음, low 3)는 **merge 뒤에** 했다(`context/evidence/P1-004A/codex_review_integration.md`, `delivery.review`). [ADR-019](../docs/adr/ADR-019.md)는 승인되었다. #21의 branch가 지워지며 PR #23의 base는 main이 되었고, main을 merge commit으로 합쳐 conflict를 풀었다(`f82acae`, tree는 그대로다). (그때는 #23–#26이 그 위에 쌓여 있었다. 지금의 상태는 위 "쌓은 PR의 복구" 항목이다.)
- (옛 기록: 2026-12-22에 [ADR-032](../docs/adr/ADR-032.md)가 대체했다. 지금은 GitHub-hosted runner다: 위 "CI는 GitHub-hosted runner에서 돈다") **CI는 주인의 self-hosted runner 둘에서 돈다 (사용자 지시 2026-12-21, [ADR-022](../docs/adr/ADR-022.md), [runbook](../docs/runbooks/CI_RUNNERS.md))**: GitHub-hosted runner는 쓰지 않고 그리로 넘어가는 길도 없다(`make docs-check`가 workflow를 본다). Linux job은 NAS에서 27분쯤 걸리고 runner는 job을 하나씩 돈다. runner가 꺼져 있으면 job은 기다린다: 기다리는 CI는 통과가 아니다. **OPS-003: DONE** (PR #22, main `a6b2c85`, main의 CI run 50709692992 success. 아래는 그 전에 쓴 기록이다), [PR #22](https://github.com/heracles-jo/ai-engineering-os/pull/22). 사용자가 CI의 통과를 보고 "정상이면 머지 진행해줘"라고 했다. 그 말은 그 뒤에 적은 ADR-022 결정 7(runner에서 PR의 code가 갖는 권한)과 결정 8(제한 시간 45분)의 승인이 아니다: 둘의 명시 승인을 받은 뒤 merge한다. merge한 뒤 열려 있는 PR(#21, #23)의 branch에 main을 merge해 다시 검증한다.
- **이 문서는 main의 기록이고 P1의 진행보다 뒤처져 있다.** P1-004D의 기록은 #23과 함께 들어왔다(아래 절). P1-004E는 #29로 main에 들어왔다(DONE, 위 항목). 아직 main에 없는 P1-004B·P1-006·P1-004C의 최신 인계는 그 task들의 branch에 있다(P1-004B는 복구 PR #30의 `agent/P1-004B-2`이고 이 문서 맨 위의 "P1-004B 인계"가 그것이다. 리뷰받은 옛 head `agent/P1-004B-1`은 보존만 한다. P1-006은 `agent/P1-006-2`이고 이 문서의 "P1-006 인계"가 그것이다. 리뷰받은 옛 head `agent/P1-006-1`은 보존만 한다. P1-004C는 `agent/P1-004C-2`(PR #35)다. 2026-12-21의 복구 전에는 PR #25·#26의 branch와 그 위의 local branch였다). 그 task들이 main에 들어오기 전에는 그쪽의 `context/HANDOFF.md`를 읽는다. 2026-12-21의 [PR·branch 감사](audits/2026-12-21_PR_AUDIT.md)가 그때의 상태를 적었다.
- **독립 리뷰의 첫 reviewer가 정해졌다 (사용자 결정 2026-12-21, [ADR-027](../docs/adr/ADR-027.md) 결정 1–5, ADR-020 C7의 답)**: 구현한 provider와 다른 provider가 첫 reviewer다 — Claude Code가 구현하면 Codex, Codex가 구현하면 Claude Code, 그 밖의 승인된 provider가 구현하면 그와 다른 승인된 provider. 둘째 reviewer(새 문맥), reviewer의 수, 통과 기준은 ADR-018 그대로다. 지금 열려 있는 Codex 작성 PR에도 적용한다. 이 문제로 사용자에게 다시 묻지 않는다.
- **승인되었다 (2026-12-21 밤, 위 항목. 그 전에는 제안이던 것: ADR-027 "적용 세부" 1–7, [ADR-029](../docs/adr/ADR-029.md) 결정 5–9. 결정 10으로 적었던 것은 승인의 범위 밖이어서 OPS-005로 뺐다)**: 구현한 provider를 commit 범위로 가리고 PR과 증거에 적는 것, 작성자의 작업을 인계받아 이어 가는 세션은 reviewer가 아니고 새 agent에게 diff의 범위와 명세만 주는 것, task 항목의 `delivery`(여덟 단계)와 `scripts/pr-audit.py`. **OPS-004** ([PR #27](https://github.com/heracles-jo/ai-engineering-os/pull/27), branch `agent/OPS-004-1`): 2026-12-22에 merge되었다(위 "PR #27은 merge되었다" 항목. 이 줄은 그 전에 "IN_REVIEW, 독립 리뷰와 CI가 남았다"고 적혀 있었다).
- **전달 상태와 미병합 PR (사용자 지시 2026-12-21, ADR-029 결정 1–4. 쌓은 PR은 선행 PR부터 처리하고 후속 PR이 걸린 branch를 임의로 지우지 않는다)**: task마다 구현·테스트·PR·CI·독립 리뷰·승인 대기·merge·main 반영 검증을 구분해 적는다. task를 끝낼 때와 시작할 때 미병합 PR을 점검한다. Phase gate 전에 그 Phase의 필수 task가 main에 실제로 반영되었는지 검증한다.
- **개발 주체의 전환이 정해졌다 (사용자 지시 2026-12-20, [ADR-020](../docs/adr/ADR-020.md), AGENTS.md "개발 주체의 전환")**: P3까지는 Claude Code 중심으로 개발한다. P2에서 provider들의 실제 실행 기반을, P3에서 Multi-AI orchestration을 실제로 검증한다. P3 gate와 [전환 gate](../docs/DEVELOPMENT_TRANSITION.md)의 조건 열 개, 사용자의 P4 승인 뒤에(2026-12-24에 바뀌었다, [ADR-038](../docs/adr/ADR-038.md) 결정 5: 소유자가 P3→P4를 미리, 조건부로 승인했다. 조건이 모두 채워지면 추가 승인 요청 없이 P4-000을 진행한다) P4-000으로 이 저장소를 관리 대상 project로 등록하고 내부 Orchestrator와 서로 다른 provider 둘 이상으로 개발한다. **지금은 문서뿐이다: P2·P3·P4의 기능을 앞당겨 만들지 않는다.** 사용자의 답을 기다리는 것 일곱(ADR-020 C1–C6과 C8. C8은 독립 리뷰에서 나왔다. C7은 2026-12-21에 답을 받았다, ADR-027. 아래 목록의 "Codex가 구현한 변경의 첫 reviewer"가 그것이다): 세 번째 provider(지시는 Gemini CLI, 승인된 ADR-005는 Antigravity CLI), Orchestrator가 provider를 실행할 surface(`-p` 기본 off, 구독 로그인의 무인 호출 금지와 맞닿는다), POL-027의 최초 도입 Phase, 대체 provider 표, main의 보호 규칙, "제한된 self-development"의 해석, Codex가 구현한 변경의 첫 reviewer, 경미한 작업의 리뷰.
- **OPS-002** (개발 주체의 전환 반영): **DONE** (사용자가 PR #20을 merge했다, 2026-12-20, main `ffd1b29`. 아래는 그 전에 쓴 기록이다). branch `agent/OPS-002-2`, base는 main(`da0e3fc`). 처음의 PR #19(branch `agent/OPS-002-1`, base `agent/OPS-001-1`)는 PR #18이 merge된 뒤 base branch가 지워져 merge되지 않고 닫혔다. 같은 변경(`ac5f9d1`)을 main 위에 다시 올리고(옛 branch와 commit은 그대로 있다) 독립 리뷰에서 찾은 것을 고쳤다([증거](evidence/OPS-002/README.md)). PR은 #20이다. 사용자의 답이 필요한 것은 ADR-020 C1–C6과 C8이다(C7은 2026-12-21에 답을 받았다). 뒤에 쌓는 branch는 `agent/OPS-002-2`나 main에서 시작한다. 문서만 바꾼다. gate 자체(AGENTS.md, CLAUDE.md, prompts/)를 바꾸는 PR이라 agent가 merge하지 않는다. `docs/TRACEABILITY.csv`는 고치지 않았다: 정책 하나에 한 줄이고 validator가 30줄을 확인한다. 이 결정은 POL-029의 구체화다.
- **운영 방식이 바뀌었다 (사용자 지시 2026-12-20, [ADR-018](../docs/adr/ADR-018.md), AGENTS.md "운영 방식")**: 상세 설계는 묻지 않고 정해 ADR에 적는다. 멈추는 경우는 AGENTS.md의 여덟 가지다. 독립 리뷰는 reviewer 둘이다: 구현한 provider와 다른 provider(Claude Code가 구현하면 Codex CLI, Codex가 구현하면 Claude Code: ADR-027)와 새 문맥의 reviewer. low risk이고 조건 아홉을 채운 PR은 agent가 merge한다. **migration·인증·gate 자체를 건드리는 PR은 계속 사용자의 명시 승인이다**: 리뷰와 CI까지 마치고, 기다리는 동안 다음 task를 그 branch 위에 쌓는다. Phase 전환은 사람 승인이다(2026-12-24에 바뀌었다, 소유자 지시 31, [ADR-038](../docs/adr/ADR-038.md): 위 "OPS-012 인계").
- **OPS-001** (운영 지침 반영): **DONE.** 사용자가 PR #18을 merge했다(2026-12-20, main `da0e3fc`). 문서만 바꿨다. main에 GitHub 보호 규칙이 없다는 것을 ADR-018 한계 1번에 적었다(켜는 것은 사용자의 결정).
- **여기부터 아래는 옛 기록이다.** main이 `da0e3fc`이던 때(2026-12-20)와 OPS-003의 PR 때(2026-12-21)에 쓴 것이고 지우지 않고 둔다. 이 줄을 쓴 때의 main은 `e996a77`이었다(그 뒤의 main은 위 항목들에 있다). P1-004A는 PR #21로, P1-004D는 #23으로 merge되었다: 아래의 두 "IN_REVIEW" 항목은 그 전의 상태다. 아래의 "IN_PROGRESS", "아직 push하지 않았고", "승인 뒤 merge" 같은 문장은 그때의 상태다.
- main은 `da0e3fc`(PR #18). main의 CI run 50611030979는 success다.
- **P1-002** (Git 버전 저장소와 manifest CAS): **DONE.** [PR #14](https://github.com/heracles-jo/ai-engineering-os/pull/14)를 사용자가 merge했고(`879f753`) [ADR-014](../docs/adr/ADR-014.md)를 2026-12-20에 승인했다("승인받는 것" 7개 포함).
- **P1-003A** (Worker가 revision을 받아 원자적으로 적용): **DONE.** [PR #15](https://github.com/heracles-jo/ai-engineering-os/pull/15)를 사용자가 merge했고(`61091c6`) [ADR-015](../docs/adr/ADR-015.md)를 2026-12-20에 승인했다("승인받는 것" 5개 포함).
- **P1-003B** (Worker가 PC의 변경을 올리기, 충돌, tombstone): **DONE.** [PR #16](https://github.com/heracles-jo/ai-engineering-os/pull/16)을 사용자가 merge했고(`464bedd`) [ADR-016](../docs/adr/ADR-016.md)을 2026-12-20에 승인했다("승인받는 것" 9개 포함).
- **P1-003C** (설정 rollback): **DONE.** [PR #17](https://github.com/heracles-jo/ai-engineering-os/pull/17)을 사용자가 merge했고(`835fc6d`) [ADR-017](../docs/adr/ADR-017.md)을 2026-12-20에 승인했다("승인받는 것" 9개 포함).
- **P1-004A** (event 저장과 SSE 재생): **IN_REVIEW.** [PR #21](https://github.com/heracles-jo/ai-engineering-os/pull/21), branch `agent/P1-004A-1`(base main `ffd1b29`), worktree `.claude/worktrees/P1-004A-1`. [ADR-019](../docs/adr/ADR-019.md)는 제안이다("승인받는 것" 여섯). 독립 리뷰 일곱 round(5차부터 7차까지 두 reviewer 모두 high·medium 없음). migration·RLS·세션 확인 code·서버 종료 처리를 건드리므로 **agent가 merge하지 않는다**: 사용자의 명시 승인을 기다린다. 아래 "P1-004A (IN_REVIEW)"를 본다.
- **P1-004D** (화면 기반, 로그인·첫 설정, `/overview`, `/workers`, SSE 재접속 재생): **IN_REVIEW.** [PR #23](https://github.com/heracles-jo/ai-engineering-os/pull/23), branch `agent/P1-004D-1`(base `agent/P1-004A-1` `7d3a2c9`: **쌓은 PR이다**), worktree `.claude/worktrees/P1-004D-1`. [ADR-021](../docs/adr/ADR-021.md)은 제안이다("승인받는 것" 일곱). 독립 리뷰 아홉 round(8차와 9차에 두 reviewer 모두 high·medium 없음. 9차가 낸 기록의 어긋남을 고친 commit의 확인은 PR의 설명에 적는다). 새 의존성, `.github/workflows/ci.yml`, Makefile의 검증 target을 건드리므로 **agent가 merge하지 않는다**: 사용자의 명시 승인을 기다린다. 아래 "P1-004D" 절.
- #21·#23 기존 hosted CI는 제공량 소진으로 시작되지 않았다. #22 병합 후 self-hosted CI로 옮겼다.
- 사용자 결정 (2026-12-20, P1-004A): task를 셋으로 나눈다(D25: P1-004A는 서버의 event 저장과 `/v1/events`, P1-004D는 화면 기반·로그인·`/overview`·`/workers`와 SSE 재접속 재생, P1-004E는 `/settings/sync`). 화면은 Next.js의 정적 export를 Control Plane binary가 같이 낸다(D26).
- 사용자 결정 (2026-12-20, P1-003C): rollback은 REST와 Worker 명령(`aeos-worker config rollback`, 자기 개인 scope) 둘 다로 요청한다, 권한은 게시와 같다(개인 scope는 주인만, 공용 scope는 owner·admin), 옛 revision의 내용은 지금의 규칙으로 다시 검사하고 통과하지 못하면 거부한다.
- 사용자 결정 (2026-12-20, P1-003B): 올릴 변경은 고침·새 파일·삭제 모두, 같은 파일을 양쪽이 고쳤으면 줄 단위 3-way merge가 깨끗할 때 자동 병합하고 겹치면 충돌, 충돌한 내용은 그 PC에 두고 서버에는 충돌 객체(경로와 hash)만 보고, rollback은 P1-003C로 뗀다.
- 사용자 결정 (2026-12-20, P1-003): task를 둘로 나눈다, 동기화 대상은 Worker 전용 directory만(실제 Runtime 설정은 P2), 게시는 개인 scope는 자동·공용 scope는 로그인으로만, Worker PC에 git이 필요하다.
- 사용자 결정 (2026-12-20, P1-002): client가 commit을 만들어 Git으로 올린다(계약 초안 그대로), 전송 형태는 Git bundle 업로드, scope는 개인 + tenant 공용(공용은 owner·admin만 게시), git·gitleaks는 실행 파일.
- **P1-001B** (Worker mTLS stream과 heartbeat): **DONE.** [PR #12](https://github.com/heracles-jo/ai-engineering-os/pull/12), [ADR-013](../docs/adr/ADR-013.md) 승인. merge 뒤 main CI를 실패시킨 test는 [PR #13](https://github.com/heracles-jo/ai-engineering-os/pull/13)에서 고쳤다(사용자 승인으로 merge).
- 사용자 결정 (이전): CA private key는 host의 0600 파일, Worker 인증서 7일, 구성원은 자기 Worker만. Worker가 Control Plane을 확인하는 방법은 둘 다 지원. 역할 판단은 Go 코드, 로그인은 설정 code + passphrase, cookie 세션만, 두 번째 PC는 macOS. WSS fallback 시기(D3)는 묻지 않았고 POL-004대로 P1에 둔다.
- 구성원을 tenant에서 빼도 그 사람의 Worker를 폐기하지 않는 동작은 ADR-011과 함께 승인되었다. 구성원을 빼는 REST API가 생기는 task에서 다시 묻는다(그때 그 사람의 설정 scope를 어떻게 할지도 함께: ADR-014 한계 11번).
- shell alias `claude --dangerously-skip-permissions`는 사용자가 직접 제거하기로 했다. 제거를 확인하면 threat model의 열린 위험 1번을 닫는다. 아직 확인하지 않았다.

## P1-004E 인계 (Codex가 PR #24를 올릴 때 쓴 기록이다. P1-004E는 그 뒤 PR #29로 main에 들어갔다: 2026-12-21, main `dfdb573`)
- Codex, `agent/P1-004E-1`, `.claude/worktrees/P1-004E-1`. #21 `ff9fba8` → #23 `c6a5392` → 구현 `9cd168a`. PR들의 base를 유지한다.
- 파일은 `git show --stat 9cd168a`로 확인한다. OpenAPI 0.12.0, configrepo, controlplane, Next.js console과 검증을 변경했다. [ADR-023](../docs/adr/ADR-023.md)에 파일 단위 비교와 브라우저의 사용자 일치 검사 근거가 있다. [검증과 리뷰](evidence/P1-004E/README.md). AT-008·023은 PARTIAL이다.
- #21과 #23의 CI는 각각 50710019696, 50710376261이다. 최신 CI와 사람 승인, 교차 공급자 검토를 기다린다. 다음 P1-004B는 감사 hash chain과 trace다. 이후 P1-006, P1-004C, P1-001D, P1-001C, P1-GATE 순서다. P1-002B는 별도 제안이다. P2는 사용자 승인 전 진입하지 않는다.

## Codex 인계 (P1 한시 전환. PR #21과 #23이 열려 있던 때의 기록이다)
- 로컬 검증은 #21에서 `mise exec -- make docs-check`, #23에서 같은 검사와 `bash -n scripts/test-e2e.sh`, `mise exec -- make test-e2e` 성공(Chromium 13건). 첫 시도는 sandbox DNS 실패, 다음 시도는 포트가 두 번 출력돼 실패했다. `sed -n`으로 첫 줄만 출력한 뒤 재실행했다. #21 CI 50710019696 대기.
- #23은 #21의 `ff9fba8`을 통합했다. OPS-003의 runner·시간 한도와 P1-004D의 Chromium 검증을 함께 유지한다. `scripts/test-e2e.sh`는 CI 소유자 label과 container ID로 PostgreSQL과 volume을 정리한다. Linux NAS에서의 Chromium 실행과 최신 CI는 확인이 필요하다. ADR-021과 workflow·검증 script 변경은 사람 승인 대상이다.
- Claude Code가 시작한 #21 (`7d3a2c9`) ← main (`a6b2c85`) 통합을 같은 worktree에서 이어받았다. 자동 병합 결과와 작업 파일이 일치했다. 상태 문서와 위협 모델에서 양쪽 기록을 보존했다. workflow와 검증 script는 #22 그대로다.
- #21과 그 위의 #23 (`agent/P1-004D-1`, `c51b2dd`)은 기존 hosted CI가 실행되지 않았다. #23의 self-hosted CI와 병행해 #23 위에서 P1-004E를 진행한다. base branch를 삭제하지 않는다.
- 종전 리뷰는 해당 SHA에만 적용한다. 인계 이후 변경의 독립 리뷰 둘은 대기 중이다. Claude Code 한도 소진, Codex 작성분의 타 공급자 지정은 ADR-020 C7에 따라 사용자 결정 필요. #21은 migration과 ADR-019 승인도 필요하다.
- Codex 새 문맥 reviewer가 #21·#23 인계 통합 diff를 검토했다(high·medium 없음, low 2건은 이 문서·ACTIVE_TASKS·runbook에 반영). 타 공급자 리뷰는 BLOCKED(Claude Code 한도와 ADR-020 C7). 승인과 최신 CI 전 merge 금지.
- (main `dfdb573`을 합치며 남긴 말: 바로 위 항목은 P1-004E의 branch가 그 위의 "종전 리뷰는 해당 SHA에만 적용한다" 항목을 바꿔 적은 것이고 둘 다 두었다. 그 branch는 맨 위 "지금 상태"의 CI 항목도 줄여 적었다: "**OPS-003 DONE**. #22 승인 및 병합 기록은 ADR-022에 있다." 이 문서는 그 항목의 긴 쪽을 두었다. 그 branch의 문서 제목은 "인계 — 2026-12-21, P1-004E IN_REVIEW"였다.)
- (main을 합치며 남긴 말: 위 넷째 항목은 #23의 branch가 적은 문장이다. OPS-004의 branch는 같은 자리에 "#23에도 #21을 반영하고 self-hosted CI를 확인한 뒤 #23 위에서 P1-004E를 진행한다"고 적었었다. 둘 다 그때의 계획이고 지금의 상태는 맨 위 "지금 상태"다.)

## P1-002B (merge되었다: PR #28, 2026-12-21, main `c6d7813`. 아래는 PR이 열려 있던 때의 기록이다)
- **2026-12-21 밤의 상태 (아래 항목들은 그 전에 쓴 것이다)**: 사용자가 PR #28과 [ADR-028](../docs/adr/ADR-028.md)을 명시적으로 승인했다(가장 낮은 version 2.38.0, 관련 ADR의 수정, "기존 rollback 검증 미비점은 P1-002C에서 보완하는 조건으로 승인", Claude Code가 conflict를 풀고 검증한 뒤 merge하는 것). 독립 리뷰 3차(`6885dc4`)는 두 reviewer 모두 high·medium이 없었고 그 commit의 CI가 성공했다. 그 뒤 main이 두 번 나아가 합쳤다: `019f8f3`(main `ec57500`, #23)과 `90ec39f`(main `dfdb573`, #29). conflict는 이 문서와 PROJECT_STATUS.md에서 양쪽이 같은 자리에 더한 것이고 둘 다 남겼다. `90ec39f`에서 `make check`, `docs-check`, `contract-breaking`, `test-integration`, `test-e2e`(16 passed)가 모두 exit 0이다([출력](evidence/P1-002B/merge_90ec39f.txt)). 두 merge commit의 리뷰는 Codex CLI PASS(low 4), 새 문맥의 Claude reviewer PASS(low 1)다.
- **이 문서의 다른 절은 main에서 온 그대로이고 낡았다**: P1-004A(#21), P1-004D(#23), P1-004E(#29)는 main에 merge되어 있다(main `dfdb573`). "IN_REVIEW", "승인을 기다린다", "`agent/P1-004D-1` 위에 쌓는다"는 그때의 문장이다. 그 절들은 PR #27(OPS-004)이 실제 상태로 고친다: 이 PR은 P1-002B의 절만 고쳤다.
- **P1-002C는 승인의 조건이다**: rollback이 옛 tree의 raw file mode를 다시 검사하지 않는 자리(ADR-028 한계 3)를 고치는 task이고, 이 PR이 merge된 뒤 시작한다. rollback과 서명의 길을 바꾸므로 명시 승인 대상이다.
- 무엇이 생겼나: **설정 저장소는 git 2.38.0 이상에서만 열린다**([ADR-028](../docs/adr/ADR-028.md), 제안: 사용자 승인 전). `aeos-controlplane serve`에 `--config-dir`나 `AEOS_CONFIG_DIR`를 주면 뜰 때 `git version`을 읽고(10초까지), 2.38.0보다 낮거나(2.38.0의 release candidate 포함) 읽을 수 없으면 필요한 version·실행 파일의 경로·읽은 version 또는 정해진 실패 종류를 말하고 뜨지 않는다. git이 쓴 글은 오류와 log에 옮기지 않는다. 설정 저장소 없이 띄우면 뜨고 log에 경고 한 줄을 남긴다. `config init|rotate-key|show-key`는 git을 실행하지 않아 그대로 된다.
- **잰 경계는 2.37.3이다**: 표준이 아닌 file mode(`100664`)의 tree를 받아들이는 것은 2.37.2까지이고 2.37.3부터 거부한다([증거](evidence/P1-002B/boundary_probe.txt)). 가장 낮은 version은 수용 기준과 CI의 preflight대로 2.38.0이라, 검사가 있는 2.37.3–2.37.7도 막힌다. 2.37.3으로 내릴지는 사용자의 선택지다(ADR-028 "승인받는 것" 1·2).
- **Worker에는 넣지 않았다**: Worker가 받은 pack의 mode를 보는 길은 `index-pack --fsck-objects`와 `ls-tree`이고(Worker는 그 밖에 `show-index`, `rev-list`, `cat-file`, `hash-object`, `mktree`, `merge-file`, `pack-objects`, `diff --no-index`도 쓴다: 그것들은 version마다 재지 않았다), 그 둘은 잰 git 열둘(2.34.1–2.56.1)에서 `100664`·`100600`에 같은 답을 냈다(ADR-028 결정 4, 증거 [worker_git_probe.txt](evidence/P1-002B/worker_git_probe.txt)·[boundary_probe.txt](evidence/P1-002B/boundary_probe.txt)). 잰 범위에서 Worker는 그 두 mode를 `100644`로 읽는다(한계 4: 이 변경 전부터).
- branch `agent/P1-002B-1`(worktree `.claude/worktrees/P1-002B-1`). main `a6b2c85`에서 시작했고 `dc950f2`에서 main `e996a77`(P1-004A, PR #21)을 합쳤다. PR https://github.com/heracles-jo/ai-engineering-os/pull/28. commit: `782795a`(구현), `61c3300`(독립 리뷰 1차의 결함 수정), `dc950f2`(main의 merge), `dabe88f`(독립 리뷰 2차의 결함 수정: test와 문서만), 그 위의 증거 commit. push는 조정하는 세션이 한다.
- 독립 리뷰 1차(Codex CLI, 새 문맥의 reviewer: `782795a`)는 둘 다 FAIL이었다. 결함마다 한 것은 [증거](evidence/P1-002B/README.md)의 "독립 리뷰 1차의 결함과 한 것"에 있다(구현한 세션이 적은 것이다: 닫는 것은 reviewer가 다시 보고 한다).
- 독립 리뷰 2차(같은 두 reviewer: `dc950f2`)도 둘 다 FAIL이었다. 막은 것은 둘이다: (1) merge 뒤 `TestServeWithoutTheStoreStartsWithAnOldGit`이 main에서 온 event listener의 `WARN` 때문에 대부분 실패했다(제품은 맞고 test가 틀렸다: `dabe88f`가 test를 고쳤다), (2) rollback의 기존 한계가 승인된 ADR-017 결정 D24에 못 미친다는 것을 ADR-028이 밝히지 않았다(밝혔고 task P1-002C를 등록했다: rollback code는 고치지 않았다). 결함마다 한 것은 증거의 "독립 리뷰 2차의 결함과 한 것"에 있다.
- 추가: `internal/gitexec/version.go`·`version_test.go`(`Version`, `ParseVersion`, `Git.Require`, `ErrVersion`), [ADR-028](../docs/adr/ADR-028.md), [증거](evidence/P1-002B/README.md).
- 수정: `internal/configrepo/git.go`(`MinGitVersion`, `CheckGit`, version 확인의 제한 시간, git이 없다는 오류가 `gitexec.ErrNotInstalled`를 감싼다), `store.go`(`Open`이 확인한다), `hardening_test.go`, `cmd/controlplane/main.go`(저장소 없는 server의 경고, `--config-dir`의 도움말)·`main_test.go`, `docs/runbooks/RECOVERY.md`(요구 사항, 뜨지 않을 때, 옛 git으로 돌린 저장소를 살피는 법과 rollback의 한계), 위협 모델 T-28과 열린 위험 24, ADR-014 한계 5와 ADR-022 한계 2에 구절 하나씩.
- 검증 (macOS arm64, git 2.56.1. 구현한 세션이 2차 commit의 소스에서 했다): `GOFLAGS=-count=1 mise exec -- make check` exit 0, `make test-integration` exit 0(PostgreSQL 18.7), `make contract-breaking` exit 0(깨는 변경 없음. 이 branch는 `api/`를 바꾸지 않는다: 그 사이 main이 `e996a77`로 나아가 spec이 다르다고 나온다), `make docs-check` exit 0(macOS arm64, git 2.56.1). 확인을 하나씩 빼거나 틀리게 바꾼 변형 41건을 test가 모두 검출했고(macOS), 그 가운데 gitexec의 26건은 Linux container에서도 모두 검출했다. 실제 git: 2.34.1과 tarball의 build 2.37.2·2.37.3·2.37.7·2.38.0.rc0의 Linux container에서 server가 거부하고, 2.38.0과 2.39.5에서는 git 확인을 지난다. **여기까지는 main을 합치기 전(`61c3300`)의 것이다.**
- 검증, merge 뒤의 head(`dabe88f`, 구현한 세션, macOS arm64): `GOFLAGS=-count=1 mise exec -- make check` exit 0, `make test-integration`은 첫 실행이 `internal/configrepo`의 10분 한도 초과로 exit 2였고(host의 부하 때문이다. 실패한 검사는 없다) CI의 flag(`GOFLAGS='-count=1 -timeout=20m'`)로 다시 돌려 exit 0, `make contract-breaking` exit 0(`No changes detected`), `go test -count=50 -run TestServeWithoutTheStoreStartsWithAnOldGit ./cmd/controlplane/` 두 번 모두 exit 0(고치기 전의 test는 사본에서 20번 중 5번 실패했다), 그 test와 더한 회귀 test에 대한 변형 13건을 모두 검출했다. `dc950f2`에서는 구현한 세션이 검증을 다시 돌려 기록하지 않았다: 그 commit의 실패는 reviewer가 찾았다. 2차의 변형 41건, 실제 binary, Linux container는 merge 뒤에 다시 돌리지 않았다.
- 다음 사람이 알아야 하는 것:
  - **가장 낮은 version을 바꿀 때**는 두 곳을 같이 고친다: `configrepo.MinGitVersion`과 `scripts/ci-preflight.sh`의 `GIT_MIN_*`. 읽는 규칙도 두 곳에 있고 **같지 않다**(ADR-028 한계 6의 표). preflight의 주석과 오류 문장은 "2.38 전의 git은 mode를 보지 못한다"고 말하는데 잰 경계는 2.37.3이다: gate script라 이 task가 고치지 않았다.
  - **고치지 않은 기존 한계**: 표준이 아닌 mode의 tree가 이미 저장소에 있으면 그 revision으로의 rollback은 엄격한 검사를 다시 지나지 않고 받아들여진다(재었다: ADR-028 한계 3, [rollback_probe.txt](evidence/P1-002B/rollback_probe.txt)). **승인된 ADR-017 결정 3(D24: 옛 내용도 지금의 규칙으로 검사한다)에 구현이 못 미치는 자리다.** D24는 그대로이고, 고치는 task가 **P1-002C**다(`ACTIVE_TASKS.yaml`, TODO, 제안: rollback과 서명의 길을 바꾸므로 명시 승인이 필요한 변경이다).
  - **설정 저장소를 끄는 법**: `--config-dir`의 기본값이 `AEOS_CONFIG_DIR`이라, 그 환경 변수가 있는 host에서는 flag를 빼도 저장소가 켜진다. 둘 다 없애거나 `--config-dir=`로 비운다(RECOVERY.md, test가 본다).
  - **server의 log를 보는 test**는 `"level":"WARN"`이 log에 없다는 것을 조건으로 삼지 않는다: 닿지 않는 database로 띄운 server는 event listener가 1초마다 `WARN`을 남긴다(P1-004A). record를 decode해서 message로 고른다(`gitWarnings`, `cmd/controlplane/main_test.go`).
  - git의 다른 기능에 기대는 code를 더하면 `gitexec.Git.Require`를 쓴다. 그 오류에 git의 출력을 다시 넣지 않는다(ADR-028 결정 1). Worker가 mode를 스스로 거부하게 하려면(`--strict=badFilemode=error`) Worker의 시작에도 이 확인을 넣어야 한다.
  - 새 test는 PATH를 가짜 git만 있는 directory로 바꾼다(`t.Setenv`): 그 뒤에 진짜 git이 필요한 helper(`newClient` 따위)를 부르면 실패한다. `internal/configrepo`의 새 test 셋은 진짜 gitleaks가 PATH에 있어야 한다(그 package의 다른 test와 같다). 가짜 git을 실행하는 test는 macOS에서 느리다(새 실행 파일마다 0.3–0.8초).
  - version의 수는 기능의 대리 지표다(한계 1). 뜰 때 `100664` tree를 실제로 넘겨 보는 시험이 더 직접적이고(2.37.3–2.37.7도 막지 않게 된다), 하지 않았다(ADR-028 "고려한 다른 방법").
  - 남은 것: 독립 리뷰 3차(`dabe88f`를 두 reviewer가 다시 본다), `dabe88f`와 증거 commit의 CI, ADR-028의 승인("승인받는 것" 7이 새로 생겼다: D24에 못 미치는 자리를 안 채로 merge하고 P1-002C로 고친다).

## P1-004D (merge되었다: PR #23, 2026-12-21, main `ec57500`. 아래는 PR이 열려 있던 때의 기록이다)
- 무엇이 생겼나: **화면이 생겼다.** Control Plane binary가 Next.js의 정적 export를 품고(`internal/webui`, `//go:embed`) API와 같은 origin에서 낸다. 실행 중에 Node가 없다. page는 다섯이다: `/login`, `/setup`(첫 설정 code), `/overview`, `/workers`(등록 code 만들기, 상태, 폐기), 그리고 `/`(세션에 따라 보낸다). 화면은 `/v1/events`를 열어 두고, event가 말하는 것을 다시 읽어 새로 고치지 않아도 바뀐 것을 보인다. `/settings/sync`는 없다(P1-004E).
- 만드는 법: `mise exec -- make web-dist build`(화면을 build해 `internal/webui/dist`에 복사한 뒤 binary를 만든다. `dist`는 git에 없다: `make build`만 하면 화면 없는 binary가 되고, 그 binary는 뜰 때 log로 그렇게 말하고 화면의 경로에 404를 낸다). 브라우저 test: `mise exec -- make test-e2e`(Docker와 `cd web && pnpm exec playwright install chromium`이 필요하다. 1분 남짓).
- 추가: `internal/webui/`(handler, CSP, test), `web/app/`(page와 `providers.tsx`), `web/components/`, `web/lib/`(`api.ts`, `events.ts`, `live.ts`, `presence.ts`, `doubt.ts`, `held.ts`, `tabs.ts`, `messages.ts`와 단위 test), `web/e2e/console.spec.ts`, `scripts/test-e2e.sh`, [ADR-021](../docs/adr/ADR-021.md), 증거 `context/evidence/P1-004D/`.
- 수정: `internal/controlplane/router.go`(API가 아닌 경로를 화면에 넘긴다), `cmd/controlplane/main.go`(화면이 있는지 log), `Makefile`(`web-dist`, `web-check`, `test-e2e`; `check`가 화면의 lint·test·build를 포함한다), `.github/workflows/ci.yml`(e2e 단계), `go.mod`(`golang.org/x/net`을 직접 의존으로), `web/package.json`(의존성 넷), 위협 모델(T-42, T-43, 열린 위험), `docs/P1_PLAN.md`, ADR-009.
- 실행한 검증과 결과 (제품 code의 commit `3379b90`, 차례로 한 번에. log는 [증거](evidence/P1-004D/README.md)):
  - `mise exec -- make check` → exit 0(vitest 70건). `make test-integration` → exit 0(package 18개). `make contract-breaking` → exit 0. `go test -race`(webui·controlplane) → exit 0.
  - `mise exec -- make test-e2e` 세 번 → 모두 exit 0, 13 passed.
  - 변형 검사: 단위 140건, 브라우저 34건 모두 test가 검출했다.
  - 독립 리뷰: Codex CLI와 새 문맥의 Claude reviewer, 아홉 round(마지막 확인의 결과는 PR의 설명에 적는다). 1차의 high 1(script가 뜨기 전에 보낸 form이 passphrase를 주소에 싣는다)을 고쳤다. 2차부터 7차까지 Codex가 round마다 medium 둘을 냈고(거의 모두 "여러 탭이 cookie 하나를 나눠 쓸 때 세션에 관한 어느 답을 믿는가") 고쳤다. 8차와 9차에 둘 다 high·medium 없음. 보고서 열여덟 개가 증거에 있다.
  - **CI는 돌지 못했다**(위 "지금 상태").
- 하지 않은 것: Firefox·Safari, screen reader, Linux에서의 e2e(CI가 돌려야 한다), proxy 뒤, 계정이 둘 이상인 e2e. P1-004A가 넘긴 "탭을 닫을 때의 `request failed` log 수준"은 정하지 않았다(P1-004B로 넘긴다).
- 받아들인 한계는 ADR-021 한계 1–17이다. 사용자가 알아야 할 것 셋: (1) **지켜보기만 하는 화면은 2분 뒤 스스로 읽기를 멈춘다**(결정 6: 세션의 idle 만료가 뜻을 갖게 하려는 것이다. 화면에 "오래된 것"이라고 표시하고, 사람이 돌아오면 다시 읽는다). (2) **로그인은 그 브라우저가 가지고 있던 세션을 끝내지 않는다**(P1-005A가 만든 로그인 handler의 동작. 한계 15, 열린 위험 54): 고치는 것은 인증의 변경이어서 사용자의 결정이 필요하다. (3) 브라우저 test는 Chromium 하나다.

## P1-004A (merge되었다: PR #21, 2026-12-21, main `e996a77`. 아래는 PR이 열려 있던 때의 기록이다)
- 무엇이 생겼나: **tenant 안에서 바뀐 것이 event로 남고, 브라우저가 그것을 받아 볼 길이 생겼다.** 상태를 바꾸는 transaction이 같은 transaction에서 event를 쓴다(`events.Emit`): Worker의 등록·접속·끊김·폐기, 설정의 게시(rollback 포함)·적용·실패·충돌·충돌 해소, 아홉 type. `GET /v1/events`(SSE, `streamEvents`)는 로그인한 사람의 tenant의 event를 commit된 순서로 보낸다. message는 네 가지다: event 하나(envelope), `ready`, `resync`, `keepalive`. 자리는 `<tenant>:<epoch>:<순번>`이고 브라우저의 EventSource가 `Last-Event-ID`로 돌려보낸다: 끊긴 사이의 event를 재생하고, 재생할 수 없으면(다른 tenant, 다른 epoch, 버려진 자리, 틀린 모양) `resync`를 보낸다. tenant마다 최신 1000개를 둔다. 받는 사람은 셋이다: tenant의 모든 구성원, 한 사람, 관리자(owner·admin)와 그 Worker의 주인.
- **이 task에는 화면이 없다.** 화면은 P1-004D(기반·로그인·`/overview`·`/workers`: 위 절)와 P1-004E(`/settings/sync`)다. stream을 읽어 본 것은 Go의 HTTP client와 curl이다: 실제 EventSource의 재접속은 P1-004D의 Playwright test가 본다. 그래서 AT-023은 `PARTIAL`이다.
- 추가: `db/migrations/00010_events.sql`(표 `events`·`event_streams`·`event_epoch`, 모두 FORCE RLS, 번호를 매기는 trigger, `pg_notify`), `internal/events/`(`events.go` 저장소, `hub.go` `LISTEN`과 구독, `eventstest/`), `internal/controlplane/events.go`(SSE handler), `api/events/`의 type별 schema, [ADR-019](../docs/adr/ADR-019.md), 증거 `context/evidence/P1-004A/`.
- 수정: `internal/identity`(`Check`: 세션을 쓰지 않는 확인. `last_seen_at`을 고치지 않는다), `internal/controlplane/router.go`·`auth.go`(`/v1/events`, `sessionLookTime`), `internal/enrollment`·`internal/configrepo`·`internal/tenant`(event를 쓰는 곳), `cmd/controlplane/main.go`(hub, **서버가 멈출 때 한도 10초 뒤에 모든 browser API 요청의 context를 취소하고 연결을 닫는다**), `api/openapi/openapi.yaml`, `api/CONTRACTS.md`, `docs/runbooks/RECOVERY.md`(복구 뒤 epoch를 새로 매기는 문장), `docs/security/THREAT_MODEL.md`(T-16, T-41).
- 실행한 검증과 결과 (제품 code의 commit `199bfac`, log는 [증거](evidence/P1-004A/README.md)):
  - `mise exec -- make check` → exit 0. validator: 21 NOT_RUN, 8 PARTIAL, 1 PASSED(이 기록 뒤).
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container, package 17개). `TZ=Asia/Seoul`과 `-race`로도 exit 0(package 18개).
  - `mise exec -- make contract-breaking` → exit 0. `mise exec -- make build` → exit 0. gitleaks → no leaks.
  - 변형 검사: database 없이 40건, database 쪽 36건 모두 test가 검출했다.
  - 실제 binary smoke(macOS) → exit 0. 단계는 증거 README에 있다.
  - 독립 리뷰: Codex CLI와 새 문맥의 Claude reviewer, 일곱 round. 1차 high 1(바쁜 stream이 세션이 끝난 뒤에도 받는다)과 medium들을 고쳤다. 5차부터 7차까지 둘 다 high·medium 없음. 보고서 열네 개가 증거에 있다.
- 하지 않은 것: 브라우저 확인, Linux에서 binary 실행(CI의 Linux job은 단위·통합 test를 돌린다), proxy 뒤의 buffering, Control Plane 여러 개, 부하. 서버 종료 때 요청을 끊는 것에는 Go test가 없다(smoke로만 보였다).
- 받아들인 한계는 ADR-019 한계 1–19다. 사용자가 알아야 할 것 둘: (1) database의 알림(`NOTIFY`)은 tenant id와 때를 그 database에 접속한 모든 login에게 보인다. 접속할 수 있는 role이 소유자와 application role뿐이라는 배포의 전제 위에서 받아들였다(한계 12: 독립 리뷰가 medium으로 낸 것이다). (2) 세션이 끝난 뒤에도 마지막 확인에서 15초 안에는 쓰기가 시작될 수 있다(한계 5).

## OPS-003 (DONE. 아래는 PR #22가 열려 있던 때의 기록이다)
- 무엇이 바뀌었나: `.github/workflows/ci.yml`의 두 job이 self-hosted runner에서 돈다. job의 이름, 돌리는 `make` target, 권한, action의 SHA는 그대로다. 제품 code는 바꾸지 않았다.
- 추가: `scripts/ci-preflight.sh`(runner의 도구를 확인: git 2.38 이상, make, cc, python3, openssl, curl, tar, Linux job은 Docker), [ADR-022](../docs/adr/ADR-022.md), [CI runner runbook](../docs/runbooks/CI_RUNNERS.md).
- 수정: `ci.yml`(`runs-on`, 모든 `run` step을 `bash -eo pipefail`로, `GOFLAGS=-count=1 -timeout=20m`, `GOENV=off`, 도구와 cache와 mise의 설정 directory의 기본 자리를 `$RUNNER_TOOL_CACHE/aeos`로(workflow가 정하지 않은 Go나 mise의 변수를 runner가 물려받았으면 그것이 쓰인다), `MISE_CEILING_PATHS`, `cache: false`, runner의 label을 단 test container와 그 volume 정리, checkout이 되고 `.git`이 있으면 workspace를 checkout의 commit으로(runner가 꺼지거나 강제로 취소되면 끝의 단계들은 돌지 않는다), Linux job의 한도 45분), `scripts/test-integration.sh`(container에 label `aeos.owner`, 만들고 trap을 건 뒤에 띄운다, id로 `-v`와 함께 지운다), `scripts/validate_bundle.py`(workflow 검사), 위협 모델(T-44, 열린 위험 55–57), ADR-004(runner 문장).
- 실행한 검증과 결과 ([증거](evidence/OPS-003/README.md)):
  - 실제 runner: run 50670230500(commit `5d937b8`) 두 job success. Linux 27분 30초(`make check` 8분 17초, `make test-integration` 17분 37초, `make contract-breaking` 49초), macOS 1분 41초.
  - 그 앞의 run 50666261400은 Linux job이 실패했다: runner의 git이 2.34.1이었다. 사용자가 runner의 image(Ubuntu 24.04, git 2.43.0)를 올렸다.
  - 그 뒤의 run 50674865581(`f827831`, `-timeout=20m`), 50678638306(`8aee69c`), 50681788671(`e4c7fd8`), 50684841816(`515f270`), 50687701431(`8c1bf40`), 50704064240(`843e22d`)도 두 job success: Linux 24분 12초, 23분 24초, 23분 35초, 23분 22초, 23분 43초, 23분 54초. 마지막 commit의 run은 PR #22에 적는다.
  - local: `GOENV=off GOFLAGS="-count=1 -timeout=20m" mise exec -- make check` exit 0, `GOENV=off mise exec -- make test-integration` exit 0(volume이 남지 않는다). Docker가 container를 띄우지 못할 때도 남지 않는 것을 stub으로 보았다. workflow 검사에 일곱 꼴을 넣어 모두 거부되는 것(잡지 못하는 셋도 적었다), preflight가 낮은 git과 없는 도구에서 실패하는 것을 보았다.
- 다음 사람이 알아야 하는 것:
  - **workflow를 고칠 때**: `runs-on`은 한 줄의 `[self-hosted, 라벨…]`이어야 하고 `continue-on-error`는 쓸 수 없다(`make docs-check`가 글자로 본다: 주석에 `runs-on`이라고 써도 거부한다. 꺼 놓은 job이나 `|| true`는 잡지 못하니 리뷰에서 본다). 새 job을 더하면 도구와 cache의 자리, 정리 단계를 같이 넣는다(runbook).
  - **test container를 띄우는 script를 더할 때**: label `aeos.owner=${AEOS_TEST_OWNER:-local}`을 달고, `docker create` → 지우는 trap → `docker start`의 차례로 띄우고(`docker run`은 만들고 나서 띄우기에 실패할 수 있다), Docker가 돌려준 id로 `docker rm -f -v`한다(`-v`가 없으면 image가 선언한 익명 volume이 남는다). CI는 그 label의 것만 지운다. 이름으로 지우지 않는다(NAS에 `aeos-`로 시작하는 다른 container가 있다). **P1-004D의 `scripts/test-e2e.sh`도 같은 것을 고쳐야 한다.**
  - **runner가 갖춰야 하는 도구를 늘릴 때**(예: P1-004D의 브라우저 test): `scripts/ci-preflight.sh`와 runbook의 표에 더한다. NAS의 kernel은 4.4다.
  - PR의 code는 NAS에서 root와 같은 권한으로, Mac mini에서 주인의 계정으로 돈다(ADR-022 결정 7). 저장소를 public으로 바꾸거나 collaborator를 더하기 전에 runner를 떼거나 격리한다.
  - Go test의 package 하나가 NAS에서 9분 11초에서 9분 17초 걸린다(`internal/configrepo`의 통합 test). 한도는 20분이다. git을 많이 부르는 test를 더하면 이 시간을 본다.
  - 제품은 git의 version을 확인하지 않는다: task P1-002B(아래 절: branch `agent/P1-002B-1`에서 구현했고 merge 전이다).

## P1-003C (DONE)
- 무엇이 생겼나: **설정을 옛 revision의 내용으로 되돌린다.** rollback은 이력을 뒤로 돌리지 않는다: Control Plane이 대상 revision의 tree로 commit을 만들어(부모는 지금 head, author `aeos-control-plane`) 올라온 commit과 같은 검사(`Store.check`)를 지금의 규칙으로 거친 뒤 **다음 revision**으로 게시한다. revision 행의 `restores_seq`가 되돌린 순번이다. 길은 둘: REST `POST /v1/config/scopes/{id}/rollback`(`rollbackConfig`), PC의 `aeos-worker config rollback --to <순번>`(gateway `RollbackConfig`, 주인의 개인 scope만). `aeos-worker config history [--shared] [--limit n]`. Worker에게 rollback은 보통의 새 revision이어서 `internal/worker/configsync`는 바뀌지 않았다.
- 추가: `db/migrations/00009_config_rollback.sql`, [ADR-017](../docs/adr/ADR-017.md), test `internal/configrepo/restore_test.go`·`rollback_integration_test.go`, `internal/worker/rollback_test.go`.
- 수정: `internal/configrepo/store.go`(`Restore`, `wait`를 `Receive`에서 떼어 냄, **`Promote`가 저장소에 이미 있는 object를 다시 쓰지 않는다**), `service.go`(`Rollback`, `prepareRollback`, `afterRollback`, `publish`가 `failed`를 받는다), `worker.go`(`WorkerRevisions`, `WorkerRollback`), `internal/tenant/service.go`(`Mutation.Validate`), `internal/controlplane/config.go`·`router.go`·`auth.go`, `api/openapi/openapi.yaml`(0.10.0), `api/protobuf/engineering/worker/v1/config.proto`와 생성 code, `internal/gateway/config.go`(`ListConfigRevisions`, `RollbackConfig`, 게시와 rollback을 합쳐 인증서 하나에 하나), `internal/worker/config.go`·`client.go`, `cmd/worker/config.go`.
- 실행한 검증과 결과 (log는 [증거](evidence/P1-003C/README.md)):
  - `mise exec -- make check` → exit 0. validator: 22 NOT_RUN, 7 PARTIAL, 1 PASSED.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container, package 16개). `TZ=Asia/Seoul`과 `-race`로도 exit 0(package 11개).
  - `mise exec -- make contract-breaking` → exit 0.
  - 변형 검사: DB 없이 46개 모두 검출, PostgreSQL 24개 중 23개 검출(남은 하나는 아래 "실패한 것").
  - 실제 binary smoke: exit 0. Worker 둘이 개인 scope의 revision 9개를 거친다: REST의 rollback, PC의 `rollback --to`, 같은 key의 재전송, 거절 아홉 가지, 올리지 않은 변경이 있는 PC(지워지지 않고 다음 revision으로), 같은 파일을 고친 PC(충돌), 공용 scope의 rollback, 새 PC. 저장소에 두 번 저장된 object 0.
  - Linux container(Debian 13, git 2.47.3, uid 1000)에서 test binary 11묶음: 통과.
  - PR의 CI: run 50604055619(`d59c84d`): Linux amd64·macOS arm64 모두 success. 그 뒤의 commit은 이 기록만 바꾼다.
- 찾은 결함: 같은 세션의 reviewer agent에게 한 번 읽혔다. **독립 검토가 아니다.** 11건(high 없음, medium 3, low 8). 고친 것: rollback마다 되살리는 파일이 저장소에 한 벌 더 쓰이던 것(재서 확인: 첫 smoke의 저장소에서 blob 13종 중 11종이 중복. 고친 뒤 0), rollback이 이기는 경우를 돌리지 않던 동시성 test, 쓸 수 없는 key의 요청도 검사를 돌리던 것, replay로 답한 요청의 commit이 staging에 남던 것, 저장소의 고장을 내용 거부로 답하던 것, 명령 출력의 test. 고치지 않고 적은 것: `PolicyVersion`을 올리면 그 전 revision 전부가 rollback 대상에서 빠진다(ADR-017 한계 2번), 같은 초의 같은 rollback 둘이 staging의 한 자리를 같이 쓴다(9번), gateway의 2분 한도(12번), client가 서버와 같은 author의 commit을 올릴 수 있다(결정 1).
- **승인받을 것** (ADR-017 "승인받는 것" 9개): rollback이 새 revision이고 서버가 commit을 만드는 것, scope 전체만 되돌리고 미리 보는 길이 없는 것, **지금의 검사에 걸리는 옛 revision은 되돌릴 수 없고 `PolicyVersion`을 올리면 그 전 revision 전부가 그렇게 되는 것**, **Worker의 인증서가 주인의 개인 scope를 되돌릴 수 있는 것**, `history`·`rollback` 명령이 Control Plane에 직접 연결하는 것, 올리지 않은 변경이 있는 PC에서 rollback이 그 변경을 지우지 않는 것, 감사 기록이 `config.rolled_back` 하나인 것, **`Promote`의 변경이 올리기의 길에도 적용되는 것**, 한계 17개(특히 3·7·9·12번).
- 미검증: **실제 두 PC**, D24를 실제 gitleaks로(규칙을 바꿀 수 있는 가짜 scanner로만 보였다), `PolicyVersion`이 바뀐 뒤의 rollback, 검사 자리가 2분 넘게 밀릴 때, migration 00009를 되돌린 schema, 큰 revision·긴 이력, Linux host의 실제 binary, Windows, 독립 검토. 리뷰 뒤에 고친 code는 다시 읽히지 않았다.
- 실패한 것: 없다. 변형 하나는 test가 검출하지 못한다: "대상이 head 자신이면 저장소에 묻기 전에 `nothing_to_restore`"를 빼도 저장소가 같은 답을 낸다(지름길). code는 그대로 두었다. 처음 쓴 smoke script의 한 줄이 bash 3.2에서 두 번 찍혔다(script의 결함, 고쳤다).

## P1-003A (DONE)
- 무엇이 생겼나: **Worker가 설정을 따른다.** `aeos-worker run --sync-dir <dir>`로 띄우면 stream이 붙어 있는 동안 15초(±20%)마다 gateway의 새 gRPC service `engineering.worker.v1.WorkerConfig`에 묻는다: `ListConfig`(따를 scope들의 서명된 head와 서명 public key), `FetchConfig`(한 revision 전체의 Git pack, 256 KiB 조각의 stream), `ReportConfig`(적용 결과). Worker는 받은 것을 스스로 검증하고 `<dir>/personal`·`<dir>/shared`에 전부 아니면 전무로 놓는다. Control Plane은 보고를 `worker_config_states`에 적고 `listWorkers`의 `config`로 보여 준다(OpenAPI 0.8.0). 화면은 없다(P1-004A).
- 추가: `api/protobuf/engineering/worker/v1/config.proto`와 생성 code, `internal/configspec/`(서버와 Worker가 같이 쓰는 규칙: 서명 대상, 경로·mode·크기, manifest, pack 검사. `internal/configrepo`에서 옮겼다), `internal/gitexec/`(git 실행: 인자 배열, 새 환경, hook 없음. 같은 곳에서 옮겼다), `internal/worker/configsync/`(Worker 쪽 전부: `sync.go` 판단, `repo.go` Worker의 bare 저장소, `apply.go` 계획·준비·놓기·되돌리기, `ledger.go` 장부와 journal, `lock_unix.go`), `internal/worker/config.go`(gateway client), `internal/gateway/config.go`(service), `internal/configrepo/worker.go`(Worker의 권한으로 읽기와 상태 기록), `db/migrations/00007_worker_config_states.sql`, [ADR-015](../docs/adr/ADR-015.md).
- 수정: `internal/gateway/server.go`(설정 호출의 시한), `internal/worker/client.go`·`cmd/worker/main.go`(`--sync-dir`, `status`가 설정 상태를 보여 준다), `internal/controlplane/workers.go`·`api/openapi/openapi.yaml`(`Worker.config`), `cmd/controlplane/main.go`, `api/CONTRACTS.md`, `docs/security/THREAT_MODEL.md`(T-32~T-35, 열린 위험 28~32), `docs/runbooks/RECOVERY.md`("Worker의 설정 동기화").
- 실행한 검증과 결과 (log는 [증거](evidence/P1-003A/README.md)):
  - `mise exec -- make check` → exit 0. validator: 22 NOT_RUN, 7 PARTIAL, 1 PASSED.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container). `TZ=Asia/Seoul`과 `-race`로도 exit 0.
  - `mise exec -- make contract-breaking` → exit 0.
  - 변형 검사: 87개 중 86개를 test가 검출(1개는 같은 것을 다른 확인이 잡는 중복 검사).
  - 실제 binary smoke: 통과. Worker 둘이 revision 7개를 거치며 byte 단위로 같은 파일에 이른다, 고친 파일은 남는다, link는 따라가지 않는다, kill -9 뒤 따라잡는다, DB에서 바꾼 head는 `revision.replaced`·`signature.invalid`로 거부된다, 폐기된 Worker는 받지 못한다.
  - Linux container(Debian 13, git 2.47.3, uid 1000)에서 테스트 binary: 통과.
  - PR #15의 CI run 50559208636(commit `085e8dd`): Linux amd64(`make check`, `make test-integration`, `make contract-breaking`)와 macOS arm64(`make go-check`) 모두 success. 이 기록을 더한 commit은 문서만 바꾼다.
- 찾은 결함: 같은 세션의 reviewer agent가 13건(high 1: 받지 않는 `FetchConfig` 30개로 gateway가 582 MiB를 쥔다). 8건을 고쳤고, 1건은 일부만, 4건은 ADR-015의 한계로 적었다. **reviewer agent는 같은 세션이 띄운 것이고 독립 검토가 아니다.**
- **승인받을 것** (ADR-015 "승인받는 것" 5개): Worker가 주인의 권한으로 읽는 것과 gateway의 `WorkerConfig` service, Worker의 검증 규칙·사유 code·거부를 기억하는 방식(1시간 뒤 다시 본다), 적용 규칙(내용으로 판단, 사람이 고친 파일은 그대로, 실패하면 되돌림), migration 00007과 OpenAPI 0.8.0, 한계(특히 6번 scope 종류가 서명에 없음, 7번 한 sync directory에 두 Worker, 13번).
- 미검증: **실제 두 PC**(smoke는 한 PC에서 directory를 나눈 Worker 셋), 실제 Keychain, 실제 홈 directory, Linux host의 실제 binary, Windows, 같은 state directory의 실제 두 process, 큰 revision과 많은 Worker, 적대적인 delta pack과 Worker의 pack 검사 한도, 독립 검토.
- 실패한 것: 없다. 변형 하나("준비한 파일을 쓰고 나서 다시 읽는 것"을 뺀 것)는 test가 검출하지 못한다: 놓기 직전의 확인과 놓은 뒤의 확인이 같은 것을 잡기 때문이다. code는 그대로 두었다.

## P1-003B (DONE)
- 무엇이 생겼나: **Worker가 PC에서 고친 것을 올린다.** `<sync-dir>/personal`에서 고치고 만들고 지운 것이 두 번의 look(15초 간격) 동안 그대로이면, Worker가 적용된 revision 위에 commit을 만들어 gateway의 새 RPC `PublishConfig`(client stream, Git bundle을 32 KiB 조각으로)로 보낸다. Control Plane은 로그인한 사람이 올릴 때와 같은 검사를 하고 compare-and-swap으로 게시한다(게시자는 Worker의 주인, `published_by_worker`에 Worker). 그 사이 head가 바뀌었으면 Worker가 3-way로 본다: 다른 파일은 그대로 얹고, 같은 파일의 다른 줄은 `git merge-file`로 합치고, 겹치면 **충돌**로 그 PC에 둔다(파일은 그대로, 장부에 경로와 base·내 것·서버 것의 hash, Control Plane에는 그 hash만). 사람이 `aeos-worker config status|diff|resolve --mine|--theirs|add`로 보고 고른다. 공용 scope는 Worker가 올리지 않는다. OpenAPI 0.9.0(`Worker.config`에 `unsynced`·`conflicts`), migration 00008, 서명 text v2(scope의 종류). 화면은 없다(P1-004A).
- 추가: `internal/worker/configsync/scan.go`(directory를 보고 올릴 변경·보류·충돌·빠지는 파일을 가린다: `survey`), `propose.go`(commit과 bundle을 손으로 만든다), `manage.go`(명령), `status.go`, `cmd/worker/config.go`, `internal/configspec/content.go`(text·기기 경로 검사를 서버와 같이 쓴다), `db/migrations/00008_worker_config_changes.sql`, [ADR-016](../docs/adr/ADR-016.md), test `own_test.go`·`bound_test.go`.
- 수정: `internal/worker/configsync/sync.go`(`follow`: 받기 → 보기 → 올리기), `apply.go`(`plan`이 3-way 판단, 철자 확인), `ledger.go`(version 2: `held`, `conflicts`, `refusedFiles`, `refusedProposal`, `proposed`, `dir`, `unplaced`), `internal/worker/config.go`, `internal/gateway/config.go`(`PublishConfig`, 인증서 하나에 게시 하나), `internal/configrepo/worker.go`·`service.go`(`WorkerPublish`, `publishStaged`), `signing.go`·`internal/configspec/record.go`(v2), `policy.go`, `internal/controlplane/workers.go`, `api/protobuf/engineering/worker/v1/config.proto`, `api/openapi/openapi.yaml`, `api/CONTRACTS.md`, `docs/security/THREAT_MODEL.md`(T-36~T-38, 열린 위험 33~39, 29번 닫음), `docs/runbooks/RECOVERY.md`.
- 실행한 검증과 결과 (log는 [증거](evidence/P1-003B/README.md)):
  - `mise exec -- make check` → exit 0 (첫 실행은 test 하나의 경합으로 exit 2였다: 아래). validator: 22 NOT_RUN, 7 PARTIAL, 1 PASSED.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container). `TZ=Asia/Seoul`과 `-race`로도 exit 0.
  - `mise exec -- make contract-breaking` → exit 0.
  - 변형 검사: 95개 중 93개 검출(남은 둘은 아래 "실패한 것"). PostgreSQL 쪽 30개는 모두 검출.
  - 실제 binary smoke: exit 0. Worker 둘이 revision 17개를 거친다: 고침·삭제·새 파일의 양방향, 같은 순간의 다른 파일, offline 뒤의 병합, 같은 줄의 충돌과 `resolve` 양쪽, tombstone(장부를 잃은 PC), 공용 scope는 올리지 않음, 올릴 수 없는 파일 넷이 빠짐, **다른 directory와 새로 만든 directory에서 아무것도 지워지지 않음**, 폐기된 Worker.
  - Linux container(Debian 13, git 2.47.3, uid 1000, 대소문자를 구분하는 file system)에서 test binary 12묶음: 통과.
  - PR #16의 CI: 첫 run 50592570367(commit `84fdf8c`)은 **Linux job의 `make check`가 실패**했다(macOS job은 success). `internal/gateway`의 `TestConnectRefusesWhatTheRegistryRefuses`(P1-001B의 test, 이 branch가 바꾸지 않은 파일)가 `Send: EOF`로 끝났다: gateway가 Hello를 읽기 전에 거절하므로 거절이 먼저 닿으면 Send가 EOF를 낸다. test만 고쳤다(같은 파일의 다른 test가 이미 쓰는 방식: Send의 결과를 보지 않고 Recv가 말하는 끝을 본다). run 50592845369(commit `b3e1556`): Linux amd64(`make check`, `make test-integration`, `make contract-breaking`)와 macOS arm64(`make go-check`) 모두 success. 그 뒤의 commit은 문서만 바꾼다.
- 찾은 결함: 같은 세션의 reviewer agent에게 세 번 읽혔다. **독립 검토가 아니다.**
  - 첫 번째: 9건(**high 3**: 장부가 directory에 묶이지 않아 다른 directory를 보면 모든 파일을 삭제로 게시, 대소문자만 바꾼 이름의 revision이 macOS에서 파일을 잃게 함, 파일↔directory로 바뀐 revision 뒤 삭제를 게시). 7건과 8번의 일부를 고쳤고, 나머지(번갈아 게시의 감쇠, unix 아닌 OS의 lock)는 ADR-016 한계 16·17번.
  - 두 번째(고친 code): 6건(**high 2**: 다른 directory를 head가 바뀐 것과 같은 look에 보면 다른 PC가 지운 파일의 옛 사본을 보류 없이 게시, macOS에서 다른 철자의 directory를 거쳐 쓴 파일을 삭제로 게시). 둘 다 이 PC에서 test로 재현한 뒤 고쳤다. low 4건 중 2건을 고쳤다.
  - 세 번째(두 번째를 고친 diff): low 3건, high·medium 없음. 1건을 고치고 2건은 한계 15번.
  - 고친 것은 모두 "아무도 지우거나 만들지 않은 것을 게시하는" 길이었다. **이 영역을 다음에 고칠 때는 `bound_test.go`를 먼저 읽는다.**
- **승인받을 것** (ADR-016 "승인받는 것" 9개): Worker의 인증서가 주인의 개인 scope에 대한 쓰기 권한이 되는 것, 처음 보는 파일은 보류하고 `config add`로만 올리는 것, 올릴 수 없는 파일은 그 파일만 빼는 것(숨김 이름 포함), 깨끗한 줄 단위 병합은 묻지 않고 하는 것, 충돌한 경로와 hash를 Control Plane에 보고하는 것, `resolve --theirs`가 내 것을 보관하지 않는 것, **서명 text v2(v1으로 서명된 revision은 새 Worker에서 검증되지 않는다)**, **directory의 표식 `.aeos-dir`**, 한계 19개(특히 2·14·16·19번).
- 미검증: **실제 두 PC**, 실제 Keychain, 실제 홈 directory, 실제로 mount되지 않은 volume, Linux host의 실제 binary, Windows, 큰 revision과 느린 link, 독립 검토.
- 실패한 것: 없다. 변형 둘은 test가 검출하지 못한다: 하나는 같은 것을 다른 확인이 잡는 중복 검사(병합 직전에 파일을 다시 읽는 것), 하나는 빼도 결과가 같은 지름길(여기서만 고친 파일은 병합을 거쳐도 그대로 남는다). code는 그대로 두었다.
- **최종 검증에서 `make check`가 한 번 실패했다**: `TestRunPublishesWhatWasChanged`(`internal/worker`, 실제 gateway에 Worker 둘)가 시한을 넘겼다. 원인은 test였다: 첫 파일이 보이자마자 같은 directory를 고쳐서, Worker가 revision 1을 놓는 도중의 짧은 틈(ADR-015 한계 8번)에 들어가 고친 내용을 잃었다. test가 "적용했다"는 보고를 기다리게 고쳤고(부하를 준 48회 통과, 고치기 전에는 36회 중 5회 실패), 그 틈의 정확한 동작을 ADR-016 한계 19번에 적었다. **P2 adapter가 이 directory에 자동으로 쓰기 전에 이 틈을 닫을지 정해야 한다.**

## 다음 task를 시작할 때 알아야 할 것
- PR #21(P1-004A, ADR-019)과 PR #23(P1-004D, ADR-021)은 승인을 기다린다. 다음은 P1-004E(`/settings/sync`)이고 `agent/P1-004D-1` 위에 쌓는다. 그 뒤 P1-004B(감사 hash chain), P1-006, P1-004C, P1-001C(WSS fallback), P1-001D(재접속 replay, 인증서 갱신)다. **쌓은 PR의 base branch를 지우면 그 PR이 닫힌다**(PR #19가 그랬다): #21을 merge한 뒤 `agent/P1-004A-1`을 지우기 전에 #23의 base를 main으로 바꾼다. 이 저장소는 squash merge여서, 그렇게 바꾼 PR에는 아래 PR의 변경이 다시 보일 수 있다: 그때는 main에서 새 branch를 만들어 고유 commit만 cherry-pick해 새 PR을 연다(옛 branch와 PR은 지우지 않는다).
- P1-004E가 알아야 하는 것 (화면에 page를 더할 때):
  - page는 `web/app/(console)/` 아래에 둔다. 그 layout이 세션을 확인하고, 화면을 **사람과 tenant**로 key를 주어 세운다(둘 중 하나가 바뀌면 page, stream, page의 state가 모두 새로 선다).
  - **읽은 것(query)의 key는 그 사람의 것이거나 tenant id를 담아야 한다.** 세션이 다른 사람의 것이 되면 세션 말고는 모두 버린다(`lib/held.ts`, `providers.tsx`). tenant id가 없는 key로 tenant의 것을 읽으면 tenant를 바꾼 뒤 옛 tenant의 것이 보인다.
  - API는 `lib/api.ts`로만 부른다(`usedFields`·`usedOperations`에 쓰는 것을 적는다: `lib/contract.test.ts`가 OpenAPI와 맞춘다). 화면의 글은 `lib/messages.ts`에 둔다.
  - 상태를 바꾸는 요청(mutation)은 세션이 의심스러운 동안 보낼 수 없어야 한다: console의 `fieldset`이 잠그지만, dialog는 그 밖에 뜨므로 따로 닫는다(`workers/page.tsx`의 `RevokeDialog`가 본보기다). 요청이 끝난 뒤의 다시 읽기는 `watch.sure()`일 때만 한다.
  - event가 왔을 때 무엇을 다시 읽을지는 `lib/live.ts`가 정한다(지금은 `worker.*`와 `config.*` event 모두 Worker 목록을 다시 읽는다: `/settings/sync`가 읽을 것을 거기에 더한다). 스스로 하는 읽기는 사람이 있을 때만 한다(`lib/presence.ts`).
  - **화면의 code는 스스로 click하지 않는다**(`.click()`, `dispatchEvent`): click은 누가 만들었든 사람의 조작으로 센다. 단위 test가 뻔한 꼴(글자 그대로의 `.click(`과 `dispatchEvent(`)만 잡는다: 다른 꼴은 리뷰에서 본다(ADR-021 결정 6).
  - inline script나 style을 더하면 CSP가 막는다(page의 hash는 build된 HTML에서 계산한다: `internal/webui`). `style` 속성과 바깥 origin의 것은 쓸 수 없다.
  - e2e는 한 file에 차례로 돈다(`web/e2e/console.spec.ts`, 계정 하나, 서버 하나). test가 route를 붙잡으면 끝에 반드시 푼다.
  - 변형 검사 script는 저장소에 없다(scratchpad에 있었다).
- `/v1/events`를 쓰는 화면이 알아야 하는 것 (P1-004D가 이대로 만들었다: `web/lib/events.ts`, `web/lib/live.ts`):
  - 순서: stream을 먼저 열고 `ready`를 받은 뒤에 REST로 상태를 읽는다. 반대로 하면 읽은 뒤 붙기 전의 event를 놓친다. `resync`를 받으면 상태를 다시 읽는다.
  - 자리(`id`)는 뜻을 모르는 문자열로 다룬다. EventSource가 스스로 `Last-Event-ID`로 보낸다.
  - **EventSource는 거절(401, 429, 5xx)을 받으면 다시 붙지 않는다.** 시작한 뒤 끊긴 stream에만 스스로 다시 붙는다(`retry: 3000`). 401이면 로그인으로 보내고, 429(`too_many_streams`, 한 사람 8개)와 5xx는 화면이 직접 다시 연다.
  - 밀린 것을 받는 동안에는 `keepalive`가 오지 않는다(보낼 것이 없을 때의 신호다). "연결이 살아 있다"를 keepalive만으로 판단하지 않는다.
  - `config.apply_failed`에는 이유가 없다(Worker가 고른 글을 event에 싣지 않는다: ADR-019 결정 9). 이유는 REST로 읽는다.
  - event의 `sequence`는 tenant 전체의 번호라 구성원에게 빈 곳이 보인다(남의 event의 수와 때를 짐작할 수 있다: 한계 13).
  - "Worker가 붙어 있다"는 event가 아니라 `Worker.connected`(heartbeat 60초)로 판단한다: 죽은 gateway는 `worker.disconnected`를 내지 못하고(한계 1), 폐기도 내지 않는다(한계 2).
  - 탭을 닫으면 서버 log에 `request failed`(ERROR)가 남을 수 있다(세션 확인 중에 끊긴 요청. 있던 동작이다): log 수준은 P1-004D에서 정하지 않았다. P1-004B(감사와 trace)에서 정한다.
  - tenant를 바꾸면 세션이 새것이 되어 옛 stream은 15초쯤 뒤에 닫힌다(하던 쓰기와 읽기가 있으면 그만큼 더). 새 세션으로 연 stream에 옛 자리를 대면 `resync scope`다.
- rollback의 구조: `Service.Rollback`(REST)과 `Service.WorkerRollback`(gateway)이 `prepareRollback`(권한 → head가 `expectedParent`인가 → 대상 찾기 → `Store.Restore`)을 부르고, 만든 commit을 게시와 같은 `publish`에 넘긴다. `Store.Restore`는 commit object 하나를 격리 directory에 쓰고 `Store.check`를 돌린다. **`Promote`는 `pack-objects --local`이다: 저장소에 있는 object는 다시 쓰지 않고, 빈 pack은 `index-pack`에 넘기지 않는다**(넘기면 실패한다).
- P1-004E가 알아야 하는 것: 화면이 rollback을 부르려면 REST `rollbackConfig`에 `expectedParent`(지금 head의 id)와 `targetRevisionId`를 보낸다. 옛 revision의 내용을 되돌리기 전에 보는 API는 없다(ADR-017 한계 4번): 화면에서 필요하면 그 task가 정한다. `ConfigRevision.restoresSeq`로 "어느 순번을 되돌린 것"을 보여 줄 수 있다.
- `PolicyVersion`을 올리는 task는 옛 revision의 rollback을 어떻게 할지 정해야 한다(ADR-017 한계 2번: 지금은 그 전 revision 전부가 `config_rejected`가 된다).
- Worker 쪽 구조: `Syncer.Once` → scope마다 `follow`(journal 복구 → directory 표식 확인 → head가 새것이면 `advance`(받기·검증·`apply`) → 개인 scope면 `survey` → 놓지 못한 파일 `place` → 변경이 두 look 동안 같으면 `publish` → 보고). **없는 파일을 "지운 파일"로 보는 곳은 `survey`의 한 곳이고, 그 전에 표식과 `unplaced`가 걸러 낸다**: 이 순서를 바꾸면 리뷰의 high 1~3이 돌아온다(`bound_test.go`가 잡는다).
- 장부(`state.json`, version 2)의 `files`는 "플랫폼이 이 directory에 넣은 내용의 hash"다. `unplaced`는 그중 아직 놓지 못한 것, `held`는 장부 없이 본 파일, `proposed`는 보냈지만 답을 못 받은 commit(경로별 내용 hash)이다. 장부의 version을 올릴 때는 `carry()`가 옛 것을 옮긴다.
- 서명 text는 v2다(`aeos-config-revision-v2`, `kind:` 줄). 서명 형식을 다시 바꾸려면 v3를 만들고 옛 revision을 어떻게 할지 정한다(ADR-016 한계 12번: 지금은 scope마다 새 revision을 하나 게시해야 한다).
- gateway의 `PublishConfig`는 인증서 하나에 동시에 하나, 전체 16 MiB, 2분이다. 요청 기록의 key는 `worker:<commit>`이고 body hash에 Worker id가 없다(한 사람의 두 PC가 같은 commit을 보내면 같은 revision을 받는다).
- WSS fallback(P1-001C)은 `WorkerConfig`의 RPC 여섯(`ListConfig`, `FetchConfig`, `ReportConfig`, `PublishConfig`, `ListConfigRevisions`, `RollbackConfig`)을 같이 날라야 한다. 뒤의 둘은 실행 중인 Worker가 아니라 명령(`aeos-worker config history|rollback`)이 새 연결로 부른다.
- 테스트 도구: `internal/worker/configsync/helpers_test.go`의 `plane`(가짜 Control Plane: 실제 git으로 bundle을 검사하고 서명한다, 실패 주입 `fetchErr`·`publishErr`·`dropAnswer`)과 `env`(`twoPCs`, `looks`, `wantFiles`, `wantReport`), `Syncer.fault`(적용 단계의 실패 주입), `bound_test.go`의 `insensitive`(file system이 대소문자를 구분하는지).
- `internal/worker/configsync` 단위 test는 git을 많이 부른다(2분쯤). `internal/configrepo` 통합 test는 2분 남짓이다.
- 변형 검사 script와 smoke script는 저장소에 없다(scratchpad에 있었고 재부팅하면 사라진다). smoke의 단계는 증거 README에 적었다.
- 대소문자만 다른 두 이름을 같이 두는 test는 macOS(APFS)에서 건너뛴다. Linux container에서 돈다: 그 image와 script도 저장소에 없다.

## P1-002 (DONE)
- 무엇이 생겼나: Control Plane의 **설정 저장소**. 로그인한 구성원이 git commit 하나를 Git bundle로 올리면(`uploadConfigBundle`) 서버가 저장소 밖에서 검사하고, 통과한 commit을 compare-and-swap으로 게시한다(`publishConfig`). 게시된 revision은 scope마다 1, 2, 3…으로만 쌓이고 Ed25519로 서명된다. `listConfigScopes`, `listRevisions`. OpenAPI 0.7.0, 구현된 operation 18개.
- 추가: `internal/configrepo/`(`git.go` git 실행, `pack.go` pack을 git보다 먼저 읽는 검사, `policy.go` 경로·내용 규칙, `manifest.go`, `scan.go` gitleaks, `signing.go` 서명 key, `store.go` 저장소·격리·staging, `service.go` scope·권한·CAS·감사), `db/migrations/00006_config_revisions.sql`, `internal/controlplane/config.go`, [ADR-014](../docs/adr/ADR-014.md).
- 수정: `cmd/controlplane/main.go`(`config init`·`rotate-key`·`show-key`, `serve --config-dir`/`AEOS_CONFIG_DIR`), `internal/controlplane/auth.go`·`router.go`(route, 올리기의 body 제한, 오류 대응), `internal/authz`(action 셋), `api/openapi/openapi.yaml`, `api/contract_test.go`(**`uploadConfigBundle`을 `Idempotency-Key` 규칙의 예외로**), `mise.toml`(gitleaks 8.30.1).
- 실행한 검증과 결과 (log는 [증거](evidence/P1-002/README.md)):
  - `mise exec -- make check` → exit 0. validator: 22 NOT_RUN, 7 PARTIAL, 1 PASSED (AT-008이 PARTIAL이 되었다).
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container). `TZ=Asia/Seoul`과 `-race`로도 exit 0.
  - `mise exec -- make contract-breaking` → exit 0.
  - 변형 검사: 62개 모두 검출. 처음에는 6개의 테스트 공백이 있었고 메웠다(하나는 필요 없는 코드여서 지웠다).
  - 실제 binary smoke: 통과. git client 둘이 한 scope에 올려 늦은 쪽이 409를 받는 것, 거부 사례 21가지, 43초 걸린 upload, key 교체 뒤 OpenSSL 검증, `git fsck --strict`.
  - Linux container(Debian 13, git 2.47.3)에서 테스트 binary 반복: 통과.
  - PR #14의 CI run 50539446978(commit `34d9c8a`): Linux amd64, macOS arm64 모두 success.
- 찾은 결함: 통합 테스트가 1건(순서 CHECK가 NULL에서 통과), reviewer agent가 10건(high 2: tag를 tip으로 올려 검사 우회, 1 KB bundle이 git에 GiB 단위 memory를 쓰게 함). 9건을 고쳤고 1건(SQL을 실행하는 구성원이 scope를 막는다)은 ADR-012의 구조적 한계로 적었다. **reviewer agent는 같은 세션이 띄운 것이고 독립 검토가 아니다.**
- **승인받을 것** (ADR-014 "승인받는 것" 7개): 검사 규칙과 제한 값, 게시 응답을 202로 둔 것, 올리기를 `Idempotency-Key` 예외로 둔 것(계약 테스트 규칙 변경), owner·admin이 구성원의 개인 scope를 읽지 못하는 것, 서명 key가 암호화되지 않은 0600 파일인 것, 한계 1번(규칙이 모르는 비밀은 들어가고 지울 수 없다)과 4번, host에 git·gitleaks가 있어야 하는 것.
- 미검증: 두 PC, 실제 Linux host의 서버 binary, gitleaks 규칙 우회, 아주 큰 저장소, 독립 검토.
- 실패한 것: Linux container에서 `internal/tenant` 통합 테스트를 `-test.count=2`로 돌리면 실패한다. 그 package가 process마다 DB 하나를 같이 써서 생기는 일이고(이전 task부터), 한 번 실행은 통과한다. 고치지 않았다.

## P1-003을 시작할 때 적어 둔 것 (지난 것)
- 다음은 P1-003(Worker 원자적 설정 적용, 충돌, rollback)이다. P1-002의 PR과 ADR-014는 승인되었다. P1-001D(재접속 replay, 인증서 갱신)는 그 뒤다.
- P1-003이 정해야 하는 것(사용자 결정이 필요할 수 있다): revision의 내용을 Worker가 어떻게 받는가(bundle을 내려받는 REST operation인가, gateway stream인가), Worker가 mTLS로 올리는 길(지금 올리기는 세션 cookie만 받는다), 서명 public key를 Worker에 전하는 길, 개인 scope와 공용 scope를 한 PC에서 겹치는 순서, 충돌 객체의 계약, tombstone, rollback.
- Worker는 revision을 받으면 **서명을 검증하고 서버의 목록과 대조해야 한다.** 서버는 읽을 때 서명을 검증하지 않고, SQL로 넣은 가짜 행을 걸러 내지 않는다(ADR-014 한계 3·4번).
- client가 지켜야 하는 것: commit 하나(부모는 head 하나), `.aeos/manifest.json`(이름 철자 그대로, 한 번씩), 파일은 `100644`와 UTF-8 text, 경로는 `[A-Za-z0-9._-]`, 빈 directory 없음, tag 없음. 규칙 전체는 ADR-014 결정 4와 `api/CONTRACTS.md` "설정 저장소". manifest는 `configrepo.BuildManifest`가 만든다(Worker가 그대로 쓸 수 있다).
- 409 `parent_mismatch`를 받은 client는 head를 다시 읽고(`listConfigScopes`의 `head`), 그 위에 commit을 새로 만들어 다시 올린다. 3-way merge는 client(Worker)의 일이다.
- `internal/configrepo`의 구조: `Store`는 DB를 모른다(파일과 git만). `Service`가 DB·권한·감사를 맡는다. **head는 DB가 정한다**: 저장소의 `refs/heads/main`은 따라갈 뿐이고 서버는 읽지 않는다.
- git을 새로 부를 때는 `git.run`을 쓴다(인자 배열, 새 환경, hook 없음, 30초). client가 준 객체를 git에 넘기기 전에 `inspectPack`을 거친다. commit을 묻는 곳에서는 `isCommit`을 쓴다: git은 tag를 commit으로 읽어 준다.
- 테스트 도구: `internal/configrepo/helpers_test.go`의 `client`(실제 git으로 commit과 bundle을 만든다), `newStore`(가짜 scanner), `newRealStore`(실제 gitleaks). git client가 만들지 않는 bundle은 `hardening_test.go`의 `packOf`·`withObjects`·`treeOf`로 만든다.
- 테스트의 비밀은 실행할 때 만든다(`fakeToken()`). **소스나 증거 파일에 token 모양의 문자열을 두지 않는다.**
- gitleaks 실행이 느리다(한 번에 0.4초, 올리기마다 두 번). `internal/configrepo` 단위 테스트가 1분, 통합 테스트가 2분쯤 걸린다.
- advisory lock 번호: 1001 idempotency, 1002 membership, 1003 enrollment code, **1004 config scope**. 새 용도는 새 번호를 쓴다.
- DB CHECK에서 NULL일 수 있는 column을 `=`로 비교하면 NULL일 때 통과한다. `IS NOT DISTINCT FROM`을 쓴다(migration 00006이 이것으로 한 번 틀렸다).
- macOS에서의 반복 실행은 Linux를 대신하지 못한다. `CGO_ENABLED=0 GOOS=linux go test -c`로 만든 binary를 container에서 돌린다. configrepo 테스트는 git과 gitleaks가 PATH에 있어야 하므로 git이 든 image(이번에는 `debian:13`에 git을 설치)와 linux용으로 build한 gitleaks가 필요하다. 그 image와 script는 저장소에 없다(필요할 때 다시 만든다).
- Control Plane이 Worker에 무엇을 보내려면 `internal/gateway/server.go`의 `Connect` loop에 보내는 길을 만들어야 한다. 지금 gateway가 보내는 것은 `Ack`뿐이다. **보내기 직전에 인증서를 다시 확인한다**(ADR-013 한계 3번).
- Worker의 state directory, `internal/keyfile`, `worker.proto`를 고칠 때의 `make gen`, heartbeat 간격에 기대는 테스트에 대한 주의는 아래 "P1-001B" 절과 ADR-013에 있다.
- 새 REST operation을 구현하면 그 tag를 `api/openapi/openapi.yaml`의 `x-implemented-tags`에 넣는다. 변경 operation은 `tenant.Idempotent`를 거친다(예외는 `api/contract_test.go`의 목록에 넣고 CONTRACTS.md에 이유를 적는다). 새 action은 `internal/authz`의 표에 넣는다. oasdiff는 응답 status를 없애는 것과 응답 enum에 값을 더하는 것을 깨는 변경으로 본다.
- 통합 테스트의 소유자 연결도 FORCE RLS를 받는다(`asOwner` helper).

## merge 뒤 main CI 실패와 수정 (`agent/P1-001B-2`)
- 무엇이 실패했나: `internal/gateway`의 `TestConnectRequiresAClientCertificate`. gateway가 모르는 CA의 client 인증서를 handshake에서 거부하는 것을 보는 test다.
- 왜: TLS 1.3에서는 client가 자기 쪽 handshake를 먼저 끝낸다. gateway가 인증서를 읽고 거부해 연결을 닫을 때 client(gRPC)는 이미 다음 것을 쓰고 있을 수 있고, 그러면 client가 보는 오류는 TLS alert가 아니라 `write: broken pipe`나 `connection reset by peer`다. test는 오류 문구에 "tls"가 있기를 요구했다. macOS에서는 400회 돌려도 나오지 않았고 PR의 Linux CI 두 번도 통과했다.
- 제품 코드는 고치지 않았다. 어느 쪽이든 연결은 거부되고 registry는 불리지 않는다. Worker는 이 오류를 `Unavailable`로 받아 다시 시도한다(전과 같다).
- 고친 것: test가 client 쪽 문구 대신 gateway의 log(`TLS handshake error … unknown authority`)를 기다린다. code `Unavailable`과 "registry가 불리지 않았다"는 그대로 본다.
- 함께 고친 것: `internal/worker`의 `TestEnrollThatCannotBeRecorded` 뒷부분은 쓰기를 막은 directory에 기대는데 root는 거기에 쓸 수 있다. root일 때 건너뛴다(CI runner는 root가 아니라서 CI에서는 그대로 돈다).
- 검증 ([log](evidence/P1-001B/linux_flake_repro.txt)): Linux container(arm64, uid 1000)에서 수정 전 600회 중 26회 실패 → 수정 뒤 3000회 통과. 단위 test package 13개 전부를 같은 container에서 15회씩 돌려 통과(다른 흔들리는 test는 나오지 않았다). 통합 test는 container 안에서 반복하지 않았다.
- 배운 것: macOS에서의 반복 실행은 Linux의 socket timing을 대신하지 못한다. network 오류 문구를 보는 test는 Linux container에서도 반복해 본다(`CGO_ENABLED=0 GOOS=linux go test -c`로 만든 binary를 pin된 postgres image에서 실행하면 새 image가 필요 없다).

## P1-001B (DONE)
- 추가: `internal/gateway/`(`identity.go`: gateway 인증서, `server.go`: listener·`Connect`·`Drain`), `internal/worker/`(`state.go`·`keystore.go`·`enroll.go`·`client.go`), `internal/workerproto/`(양쪽이 함께 쓰는 version·시간 상수), `internal/keyfile/`(소유자만 읽는 파일), `internal/enrollment/session.go`(접속 기록), `db/migrations/00005_worker_sessions.sql`, `api/gen/worker/v1/`(생성된 코드), `buf.gen.yaml`, 테스트 파일들, `docs/adr/ADR-013.md`, `context/evidence/P1-001B/`.
- 수정: `cmd/controlplane/main.go`(`gateway init`·`gateway rotate`, `serve --gateway-addr`/`AEOS_GATEWAY_ADDR`, `--gateway-tls-cert`·`--gateway-tls-key`, 종료 순서), `cmd/worker/main.go`(`enroll`·`run`·`status`·`trust-server`), `internal/enrollment/enrollment.go`(목록에 접속 기록), `internal/controlplane/workers.go`·`router.go`·`auth.go`(`connected` 등 필드, `serverFingerprint`), `api/openapi/openapi.yaml`(0.6.0), `api/CONTRACTS.md`, `Makefile`(`gen`, `gen-check`), `mise.toml`(코드 생성 plugin 둘), `go.mod`(grpc, protobuf, go-keyring), `docs/security/THREAT_MODEL.md`(T-07, T-25, T-26, 열린 위험 15·16·19~23), `docs/runbooks/RECOVERY.md`(Worker gateway와 Worker), `docs/P1_PLAN.md`(D9, D10, P1-001D), `evals/CASES.json`(AT-004, AT-028 증거), `context/ACTIVE_TASKS.yaml`(P1-001D).
- 실행한 검증과 결과 (log는 [증거](evidence/P1-001B/README.md)):
  - `mise exec -- make check` → exit 0. validator: 23 NOT_RUN, 6 PARTIAL, 1 PASSED.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container). `TZ=America/New_York`과 `-race`로도 exit 0.
  - `mise exec -- make contract-breaking` → exit 0.
  - `mise exec -- go test -race -count=1 ./internal/... ./api/... ./cmd/...` → exit 0.
  - 변형 검사: 132개 모두 검출(단위 105, 통합 27). 도중에 테스트 공백 1건을 찾아 메웠다(key를 돌려주지 않는 keychain).
  - 실제 binary smoke (macOS arm64): Worker 2개 등록·접속, 연결 중 폐기(12초 뒤 process 종료), 서버 재시작 뒤 재접속, `gateway rotate`와 `trust-server`, log와 DB에 비밀 0건.
  - smoke가 찾은 결함 1건: 서버가 멈출 때 접속 기록을 닫지 못했다. 고쳤다(`Drain`).
  - reviewer agent(같은 세션, 독립 검토 아님): 인증 우회 없음, critical·high 없음, 결함 8건(medium 2). 6건 수정(등록 뒤 기록 실패 때의 정리와 옛 등록 보존, heartbeat 빈도 제한, listener 오류 log, 종료 시간, proxy, Hello 전 종료), 1건은 결함이 아님을 Go 소스로 확인, 나머지는 ADR-013의 한계로 기록. 테스트 6개 추가.
  - 흔들리는 통합 테스트 1건을 찾아 고쳤다(테스트의 heartbeat 간격이 너무 짧았다). 제품 코드의 문제는 아니었다.
  - CI run 50499372487 (commit `1e63aea`): Linux amd64 `make check`·`make test-integration`·`make contract-breaking` success(2분 49초), macOS arm64 `make go-check` success(46초).
- 미검증·한계 (자세한 것은 ADR-013의 "한계" 25개):
  - **인증서 갱신이 없다.** Worker는 7일마다 새 code로 다시 등록한다(P1-001D).
  - **Linux에서 binary를 실행하지 않았다.** 두 PC·NAT 연결도 하지 않았다. 그래서 AT-004와 AT-028은 PARTIAL이다.
  - 실제 macOS Keychain·Linux Secret Service는 써 보지 않았다(테스트는 mock, smoke는 파일 보관). 사용자 login keychain을 건드리는 일이라 묻지 않고 하지 않았다.
  - `gateway rotate`에는 겹치는 기간이 없다: Worker마다 `trust-server`를 실행하고 다시 띄운다.
  - 폐기는 다음 heartbeat에서 끊는다(최대 15초, heartbeat를 멈춘 Worker는 60초).
  - 접속·끊김은 log에만 있고 감사 기록이 없다. gateway에 연결 수 제한이 없다.
  - fingerprint는 TLS가 없는 브라우저용 API 응답으로 전해진다(P1-006이 TLS를 놓는다).
  - 독립 검토 없음.
- 비용: AI API 0.
- 실행 방법 (P1-001A의 실행 방법에 더해서):
  1. `bin/controlplane gateway init --ca-dir <dir>` (한 번. fingerprint가 출력된다).
  2. `AEOS_DATABASE_URL=… bin/controlplane serve --ca-dir <dir> --gateway-addr 0.0.0.0:<port>`.
  3. 로그인한 구성원이 `POST /v1/workers/enrollment-codes {"name": "…"}` → `code`와 `serverFingerprint`.
  4. Worker PC에서 `AEOS_ENROLLMENT_CODE=<code> bin/worker enroll --server <host>:<port> --server-fingerprint <sha256:…>` (code는 표준 입력으로도 받는다. 인자로는 받지 않는다).
  5. `bin/worker run`. `GET /v1/workers`에서 `connected: true`.

## P1-001A (DONE)
- 추가: `db/migrations/00004_worker_enrollment.sql`(workers, worker_enrollment_codes, worker_certificates, RLS), `internal/enrollment/`(`ca.go`: CA 파일·CSR·서명, `enrollment.go`: code 발급·등록·목록·폐기·`VerifyPeer`), `internal/controlplane/workers.go`(handler 4개), 테스트 파일들(`cmd/controlplane/main_test.go` 포함), `docs/adr/ADR-011.md`, `context/evidence/P1-001A/`.
- 수정: `cmd/controlplane/main.go`(`ca init`·`ca rotate`, `serve --ca-dir`/`AEOS_CA_DIR`), `internal/controlplane/router.go`·`auth.go`·`tenants.go`(route, 오류 mapping 401·409·429, cursor), `internal/authz/authz.go`(`worker.enroll`, `worker.manage`), `internal/tenant/service.go`(`Idempotent`·`LockRole` 공개), `api/openapi/openapi.yaml`(0.5.0, `workers` tag 구현), `api/contract_test.go`, `api/CONTRACTS.md`, `docs/security/THREAT_MODEL.md`(T-07, T-24, 열린 위험 14~18), `docs/runbooks/RECOVERY.md`(Worker CA), `docs/P1_PLAN.md`(D5·D7·D8), `evals/CASES.json`·`docs/TRACEABILITY.csv`(AT-004 PARTIAL).
- 실행한 검증과 결과 (log는 [증거](evidence/P1-001A/README.md)):
  - `mise exec -- make check` → exit 0. validator: 23 NOT_RUN, 6 PARTIAL, 1 PASSED.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container). `TZ=America/New_York`과 `-race`로도 exit 0.
  - `mise exec -- make contract-breaking` → exit 0.
  - `mise exec -- go test -race -count=1 ./internal/... ./api/... ./cmd/...` → exit 0.
  - 변형 검사: 1차 100개 중 89개 검출(8개는 compile되지 않는 변형, 1개는 결과가 같을 수밖에 없는 변형, **2개는 실제 테스트 공백**). 공백 2건에 테스트를 넣고 script를 고친 2차에서 99개 모두 검출.
  - 실제 binary smoke: `ca init` → migrate → serve → code 발급 → openssl로 만든 key·CSR로 등록 → 재사용·만료·key 재사용 거부 → 폐기 → `ca rotate` → 옛 인증서 유지. DB와 server log에 credential 0건.
  - CI run 50481690238 (commit `4fa2f7e`): Linux amd64 `make check`·`make test-integration`·`make contract-breaking` success(2분 4초), macOS arm64 `make go-check` success(41초).
  - reviewer agent(같은 세션, 독립 검토 아님): critical·high 없음, 결함 9건(medium 1)과 테스트 공백 9건. 결함 7건 수정, 공백 8건 추가, 나머지는 ADR-011의 한계로 기록. medium은 DB의 `interval '7 days'`가 서머타임 주간에 167시간이 되어 등록이 전부 실패하는 것이었다.
- 미검증·한계 (자세한 것은 ADR-011의 "한계" 20개):
  - **gateway가 없다.** `VerifyPeer`는 함수다. 폐기된 인증서의 접속 거부는 테스트가 띄운 mutual TLS 서버에서만 봤다. Worker binary는 등록하지 않는다. NAT·재연결은 손대지 않았다. 그래서 AT-004는 PARTIAL이다.
  - CA key는 암호화되지 않은 파일이다. 등록 요청은 TLS가 없으면 code가 노출된다(P1-006).
  - 구성원 제거는 Worker를 폐기하지 않는다. DB는 "자기 Worker만"을 지키지 않는다(Go 코드의 규칙).
  - 응답을 잃은 등록은 code와 key를 쓴다. 등록 endpoint에 요청 수 제한이 없다. 인증서 갱신이 없다.
  - `serve --ca-dir`의 정상 기동은 smoke로만 봤다. Linux에서 binary를 실행하지 않았다.
  - 독립 검토 없음.
- 비용: AI API 0.
- 실행 방법 (P1-005A의 실행 방법에 더해서):
  1. `bin/controlplane ca init --ca-dir <dir>` (한 번. `ca.pem`을 backup한다).
  2. `AEOS_DATABASE_URL=… bin/controlplane serve --ca-dir <dir>` (또는 `AEOS_CA_DIR`). 없으면 Worker 경로는 404다.
  3. 로그인한 구성원이 `POST /v1/workers/enrollment-codes {"name": "…"}` → code. Worker 쪽에서 P-256 key와 CSR을 만들어 `POST /v1/workers/enroll {"code": "…", "csr": "<PEM>"}`.

## P1-005B (DONE)
- 추가: `db/migrations/00003_tenant_api.sql`(idempotency_keys, 마지막 owner trigger, membership은 역할 column만 UPDATE), `internal/authz/`(역할 표), `internal/tenant/service.go`(project·조직·idempotency), `internal/tenant/members.go`(역할 변경·제거), `internal/controlplane/tenants.go`(handler), `scripts/rest-breaking.sh`, `scripts/openapi_implemented.py`, 테스트 파일들, `docs/adr/ADR-012.md`, `context/evidence/P1-005B/`.
- 수정: `internal/identity/identity.go`(`SwitchTenant`), `internal/controlplane/router.go`·`auth.go`(route 6개, 오류 mapping, **401이 cookie를 지우지 않게 됨**), `cmd/controlplane/main.go`, `api/openapi/openapi.yaml`(0.4.0, `x-implemented-tags`), `api/contract_test.go`, `api/CONTRACTS.md`, `Makefile`·`ci.yml`(`contract-breaking`에 REST 검사), `internal/testdb/testdb.go`(`AddLocalUser`), `docs/security/THREAT_MODEL.md`, `evals/CASES.json`(AT-001·AT-019 증거 추가, 상태는 PARTIAL 그대로).
- 실행한 검증과 결과 (log는 [증거](evidence/P1-005B/README.md)):
  - `mise exec -- make check` → exit 0.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container). `TZ=UTC`와 `-race`로도 exit 0.
  - `mise exec -- make contract-breaking` → exit 0 (buf + oasdiff v1.46.0). 일부러 깬 계약은 검출.
  - `mise exec -- go test -race -count=1 ./internal/... ./api/...` → exit 0.
  - 변형 검사: 보호 조건을 하나씩 뺀 44개를 테스트가 모두 검출.
  - 실제 binary smoke: migrate → 첫 identity → project 생성·재전송·충돌 → 조직 생성 → 전환 → 격리 확인. server log에 비밀값 0건.
  - reviewer agent(같은 세션, 독립 검토 아님): critical·high 없음, 결함 5건과 의심 4건. 6건 수정, 나머지는 ADR-012의 한계로 기록.
  - 구현 중 테스트가 잡은 결함 1건: membership이 사라진 세션으로 tenant 전환이 가능했다. 고쳤다.
  - CI run 50467214768 (commit `9c869dc`): Linux amd64 `make check`·`make test-integration`·`make contract-breaking`(oasdiff 포함) success(2분 16초), macOS arm64 `make go-check` success(36초).
- 미검증·한계 (자세한 것은 ADR-012의 "한계" 15개):
  - DB는 역할을 판단하지 않는다. 애플리케이션 DB role로 임의 SQL을 실행하는 공격자가 구성원이면 역할을 올릴 수 있다.
  - 제품에 초대가 없어 조직의 구성원은 만든 사람 하나다. member 403은 테스트가 DB에 넣은 사용자로만 확인했다.
  - project 수정·삭제 API, 구성원 REST API 없음. 요청 수 제한 없음. idempotency 기록의 주기 청소 없음(P1-006).
  - 변경 중 membership 잠금(`FOR SHARE`)은 테스트가 없다. 브라우저와 Linux binary 실행은 확인하지 않았다.
  - 독립 검토 없음.
- 비용: AI API 0. CI의 `contract-breaking`이 `go run`으로 oasdiff를 받아 빌드하는 만큼 길어진다.

## P1-005A (DONE)
- 추가: `db/migrations/00002_local_identity.sql`, `internal/identity/`(passphrase, 설정 code, 로그인, 세션), `internal/controlplane/auth.go`, `internal/testdb/`(통합 테스트용 DB), 테스트 파일들, `docs/adr/ADR-010.md`, `context/evidence/P1-005A/`.
- 수정: `internal/controlplane/router.go`(`NewRouter(Options)`, `/v1` 구성, `/readyz`의 DB 검사, `CookiePolicy`), `cmd/controlplane/main.go`(`serve`가 DB를 요구, `migrate`, `setup-code`), `internal/tenant/tenant.go`(`WithSubject`, `Audit` 공개), `api/openapi/openapi.yaml`(0.3.0), `api/contract_test.go`, `api/CONTRACTS.md`, `go.mod`/`go.sum`(x/crypto v0.62.0, x/text v0.45.0 직접, x/sys 간접), threat model, P1 계획, ACTIVE_TASKS, `evals/CASES.json`(AT-019 증거 추가, 상태는 PARTIAL 그대로).
- 실행한 검증과 결과 (log는 [증거](evidence/P1-005A/README.md)):
  - `mise exec -- make check` → exit 0.
  - `mise exec -- make test-integration` → exit 0 (PostgreSQL 18.7 container).
  - `mise exec -- make contract-breaking` → exit 0.
  - `mise exec -- go test -race -count=1 ./internal/... ./api/...` → exit 0.
  - 변형 검사: 보안 조건을 하나씩 뺀 20개를 테스트가 모두 검출.
  - 실제 binary smoke: migrate → setup-code → 첫 identity → 세션 → 로그아웃 → 로그인 → 잠금 → reset → DB 중단. server log에 비밀값 0건.
  - reviewer agent(같은 세션, 독립 검토 아님)가 8건 지적. 6건 수정, 1건 일부 보강 + 한계 기록, 1건 남은 위험으로 기록.
- 미검증·한계 (자세한 것은 ADR-010의 "한계와 남은 위험"):
  - 애플리케이션 DB role로 임의 SQL을 실행하면 인증이 무너진다. RLS는 애플리케이션 실수를 막는 것이다.
  - TLS 없음. 웹 로그인 화면 없음(P1-004A). 브라우저에서 확인하지 않았다. Linux에서 binary를 실행하지 않았다.
  - reset과 겹친 로그인의 경합은 코드로만 확인했고 테스트가 없다.
  - IP별 제한 없음. login name을 아는 사람이 그 이름을 잠글 수 있다.
  - REST 호환성 자동 검사(oasdiff)를 넣지 않았다. P1-005B에서 넣었다.
  - 독립 검토 없음.
- 비용: AI API 0. CI는 통합 테스트가 늘어난 만큼 길어진다.
- 실행 방법:
  1. PostgreSQL에 소유자 role(로그인, `CREATEROLE`)과 database를 만든다.
  2. `AEOS_OWNER_DATABASE_URL=… bin/controlplane migrate`
  3. `aeos_app`에 속한 로그인 role을 만든다(`CREATE ROLE … LOGIN IN ROLE aeos_app`).
  4. `AEOS_DATABASE_URL=… bin/controlplane serve` (기본 `127.0.0.1:8080`)
  5. `AEOS_OWNER_DATABASE_URL=… bin/controlplane setup-code` → 출력된 code로 `POST /v1/auth/setup`.
  - 이 절차를 묶은 Compose와 `dev-up`은 아직 없다(P1-006).

## P0 gate (승인됨)
- 보고서: [context/gates/P0_GATE.md](gates/P0_GATE.md). branch `agent/P0-GATE-1`, worktree `.claude/worktrees/P0-GATE-1`. 문서와 context만 바꾼다(코드 변경 없음).
- 이 branch에 함께 실은 것: PR #4 merge 뒤에 남은 승인 기록(ADR-007 상태 "승인", P0-004 DONE).
- main `19b6285` 상태에서 `mise exec -- make check`와 `mise exec -- make test-integration`을 다시 실행해 exit 0을 확인했다. 로그 `context/evidence/P0-GATE/full_check_main.txt`.
- 사용자가 2026-12-19에 승인했다. 보고서의 "P1로 넘기는 항목"은 [P1 계획](../docs/P1_PLAN.md)의 task에 배치했다.
- 보고서의 결정 사항 세 가지(gate 승인, 수용시험 상태 기록 방식, shell alias)는 모두 답을 받았다. 위 "지금 상태" 참조.

## P0-004 (DONE)
- base `084e98f`(main), branch `agent/P0-004-1`, worktree `.claude/worktrees/P0-004-1`, [PR #4](https://github.com/heracles-jo/ai-engineering-os/pull/4). 사용자가 [ADR-007](../docs/adr/ADR-007.md)을 승인하고 merge했다(2026-12-19, main `19b6285`).
- 추가: `buf.yaml`, `vacuum-ruleset.yaml`, `api/contract_test.go`, `docs/adr/ADR-007.md`, `docs/security/THREAT_MODEL.md`.
- 수정: `api/openapi/openapi.yaml`(0.2.0: typed list 7개와 `Decision`, 오류·parameter를 `components`로, tag와 설명), `api/protobuf/worker.proto` → `api/protobuf/engineering/worker/v1/worker.proto`(경로, `go_package`, 주석. 필드는 그대로), `api/CONTRACTS.md`(버전·호환성 규칙), `mise.toml`(buf 1.76.0, vacuum 0.43.2), `go.mod`/`go.sum`(jsonschema v6.0.3), `Makefile`(`contract-check`, `contract-breaking`, `check`에 포함), `.github/workflows/ci.yml`(pull request에서 `make contract-breaking`, Linux job `fetch-depth: 0`).
- 실행한 검증과 결과 (로그는 `context/evidence/P0-004/`):
  - `mise exec -- make contract-check` → exit 0. buf format·lint·build, vacuum lint(권장 규칙 57개, 경고 0), Go 계약 테스트.
  - `mise exec -- make contract-breaking` → exit 0. 필드 번호·타입을 바꾼 변형은 exit 100으로 검출.
  - 변형 검사: 계약 규칙을 하나씩 어긴 변형을 Go 테스트가 모두 검출(`mutation_check.txt`).
  - `mise exec -- make check`, `mise exec -- make test-integration` → exit 0.
  - CI run 50451570165: Linux amd64 `make check`·`make test-integration`·`make contract-breaking` success(job 87초), macOS arm64 `make go-check` success(39초).
- 미검증·한계: 계약을 구현한 서버가 없어 계약과 구현의 일치는 검증하지 않았다. REST 호환성 자동 검사 없음. event의 type별 `data` schema, WSS fallback, WS terminal 계약 없음. threat model의 통제 대부분은 계획 상태다(표의 상태 열 참고). 독립 reviewer 검토 없음.
- 비용: AI API 0. CI는 Linux job에 buf·vacuum 설치와 검사 시간이 더해진다.
- 실행 방법: `mise install` 후 `mise exec -- make contract-check`.
- 이 branch의 첫 commit(`P0-003: mark ADR-006 approved and task done`)은 PR #3 merge 직후에 push되어 main에 빠진 승인 기록을 옮겨 실은 것이다.

## 다음: P0 gate 보고
- P0-001–P0-004 증거를 모아 gate 항목별(공식 docs recheck, ADR dependency matrix, Go fmt/vet/test + web build, policy trace validator, RLS integration, bootstrap threat model)로 보고한다. 통과 못한 항목은 BLOCKED/FAILED로 남긴다. P1은 사람 승인 전 착수하지 않는다.

## P0-003 (DONE)
- base `ef0ca1d`(main), branch `agent/P0-003-1`, worktree `.claude/worktrees/P0-003-1`, [PR #3](https://github.com/heracles-jo/ai-engineering-os/pull/3). 사용자가 [ADR-006](../docs/adr/ADR-006.md)과 merge를 명시 승인했다(2026-12-19). merge commit은 `git log main`에서 확인한다.
- 추가: `db/migrations/00001_tenant_core.sql`(users, tenants, memberships, projects, audit_log, RLS 정책, `aeos_app` role과 grant), `db/migrations/migrations.go`(goose embed, `Up`), `internal/tenant`(`InScope`, `EnsurePersonalTenant`, `CreateOrganization`, `AddMember`), 통합 테스트 2개 파일, `scripts/test-integration.sh`, `docs/adr/ADR-006.md`.
- 수정: `go.mod`/`go.sum`(pgx v5.13.0, goose v3.30.2), `Makefile`(`test-integration`, Go 대상에 `db` 추가), `.github/workflows/ci.yml`(Linux job에 `make test-integration`).
- 실행한 검증과 결과 (로그는 `context/evidence/P0-003/`):
  - `mise exec -- make test-integration` → exit 0. `postgres:18.7@sha256:3eab16bc…9ac9` container, 애플리케이션 role(비소유자, superuser 아님, `BYPASSRLS` 없음)로 접속. 교차 tenant 읽기·쓰기·수정·삭제 거부, 문맥 없는 접근 0행, 위조 tenant 문맥 거부, 조직 활성화 후 개인 데이터 비노출, audit log 수정·삭제 거부, 신원 column 수정 거부, 소유자도 문맥 없이 0행, migration up → down → up.
  - 변형 검사: 정책을 하나씩 약화시킨 7건 모두 테스트가 실패로 검출(`mutation_check.txt`). 검사 스크립트는 저장소에 넣지 않았다.
  - `mise exec -- make check` → exit 0.
  - CI run 50449460588: Linux amd64 `make check`와 `make test-integration` success(job 96초), macOS arm64 `make go-check` success(32초).
- 미검증·한계: tenant 안의 역할 권한은 DB가 판단하지 않는다(구성원이면 membership 역할 변경 가능, 정책 계층에서 막아야 함). 구성원이 0명이 된 tenant는 tenant ID를 아는 사용자가 첫 구성원이 될 수 있다. API·인증 연결 없음(문맥을 인증 claim에서 유도하는 코드는 아직 없다). 백업 복원(AT-026의 나머지) 미실시. 동시 요청에서의 `EnsurePersonalTenant` 경합은 테스트하지 않았다(unique 제약으로 한쪽이 오류를 받는다). 독립 reviewer 검토 없음.
- 비용: AI API 0. CI Linux job이 통합 테스트 25초만큼 길어져 2분으로 계산된다(run당 Linux 2분 + macOS 1분).
- 실행 방법: Docker를 켠 상태에서 `mise exec -- make test-integration`.

## P0-002 (DONE)
- base `f552893`(main), branch `agent/P0-002-1`, [PR #2](https://github.com/heracles-jo/ai-engineering-os/pull/2), 사용자가 merge(main `ef0ca1d`).
- 추가: `go.mod`/`go.sum`, `cmd/controlplane`(`version`, `serve`: `/healthz`·`/readyz`만, 기본 bind `127.0.0.1:8080`), `cmd/worker`(`version`, `run`은 P1까지 disabled 오류 반환), `internal/version`, `internal/controlplane`, `web/`(Next.js 16.5.3 공식 템플릿 `--empty`), `mise.toml`, `Makefile`, `.gitignore`, `.github/workflows/ci.yml`.
- 수정: `scripts/validate_bundle.py`(JSON 파싱을 `api`, `configs`, `context`, `evals`, `policies`로 한정. `web/node_modules`와 `pnpm-lock.yaml` 때문에 필요), `docs/adr/ADR-004.md`(구현 기록).
- 실행한 검증과 결과:
  - `mise exec -- make check` → exit 0. gofmt, `go vet`, `go test`(3 package ok), `go build`, `GOOS=linux GOARCH=amd64 go build`, `pnpm install --frozen-lockfile`, `pnpm lint`, `pnpm build`, validator PASS. 로그 `context/evidence/P0-002/make_check_local.txt`.
  - binary smoke: `version`, `/healthz` 200, `/readyz` 200, 미정의 경로 404, SIGTERM 정상 종료, `worker run` exit 1. 로그 `smoke_local.txt`.
  - CI run 50447495411: Linux amd64 `make check` success(51초), macOS arm64 `make go-check` success(28초). 요약 `ci_run.txt`.
- 미검증: Linux amd64에서의 binary 실행 smoke(CI는 test와 build까지), Windows, SBOM·취약점·라이선스 스캔, web의 테스트(아직 없음). `cmd/controlplane`에는 단위 테스트가 없다(smoke로만 확인).
- 비용: AI API 0. GitHub Actions는 run당 Linux 1분 + macOS 1분으로 계산된다(공식 요금표 기준 약 $0.07, Pro 포함분 $18/월에서 차감). macOS job은 pull request에서만 돈다.
- 실행 방법: `mise exec -- make check`. shell에 mise가 활성화되어 있으면 `make check`.

## P0-001 위치
- base commit `21cb083e216ad0af61cd2ebb7690a6a2cc14b652`. 기본 branch를 `master`에서 `main`으로 변경했다.
- 작업 branch `agent/P0-001-1`(worktree `.claude/worktrees/P0-001-1`)을 PR로 `main`에 merge. merge commit은 `git log main`에서 확인한다.
- main checkout의 `.git/info/exclude`에 `.claude/worktrees/` 한 줄을 추가했다(로컬 전용, 추적되지 않음).

## 한 일 (P0-001, DONE)
- 개발 환경 읽기 전용 점검, 공식 release·라이선스 레지스트리 조회, 공급자 정책 문서 원문 대조.
- 신규: `docs/adr/ADR-004.md`(승인), `docs/adr/ADR-005.md`(사용자 결정), `docs/CLI_CAPABILITY_MATRIX.md`, `docs/P0_PLAN.md`, `context/evidence/P0-001/`.
- 수정: `docs/SOURCE_VALIDATION.md`, `docs/TASK_CATALOG.md`(P2-004), `context/ACTIVE_TASKS.yaml`, `context/PROJECT_STATUS.md`, `VALIDATION.md`, 이 파일.
- 변경하지 않음: 정책, PRD, 명세, API 계약, `docs/TRACEABILITY.csv`, `evals/CASES.json`(수용시험 미실행, 전부 NOT_RUN).

## 사용자 결정 (2026-12-19)
1. ADR-004를 제안 그대로 승인: Go 1.27.5, Node 26.15.1, pnpm 12.30.1, PostgreSQL 18.7, Next 16.5.3, TypeScript 5.9.3.
2. 설치 방식: Homebrew로 mise, mise로 Go·Node. 설치 완료.
3. Gemini CLI는 Antigravity CLI로 대체(ADR-005). 공식 문서 검증은 P2-004 선행 조건.
4. 기본 branch `main`, 이 branch는 commit → PR → merge.

## Toolchain 사용법
- `mise exec go@1.27.5 -- go version` → `go version go1.27.5 darwin/arm64`, `mise exec node@26.15.1 -- node --version` → `v26.15.1` (2026-12-19 확인).
- shell 활성화(`mise activate`)와 사용자 dotfile 수정은 하지 않았다. P0-002에서 저장소에 `mise.toml`을 추가해 버전을 고정한다.
- PATH의 기본 `node`는 여전히 Hermes 번들(v22.22.3)이다. 프로젝트 명령은 반드시 mise 경유로 실행한다.

## 검증 결과
- `python3 scripts/validate_bundle.py`: 변경 전후 PASS. 신규·수정 Markdown 로컬 링크 검사: 깨진 링크 0.
- 제품 빌드·테스트: 해당 없음. AT-001–AT-030 미실행.
- 독립 reviewer 검토 없음. merge는 사용자 지시에 따른 것이며 자체 검증만 거쳤다.

## 미해결 / 위험
- shell alias `claude --dangerously-skip-permissions`가 프로젝트 정책과 충돌한다(사용자 판단 대기).
- 인프라 문서 인용 일부와 Gemini 문서 3건은 조사 에이전트 보고에 의존(증거 README 4절). SOURCE_VALIDATION S13, S15, S19, S23, S29, S30 미재검증.
- SBOM·취약점·전이 라이선스 스캔 미실시. Linux amd64 실기 없음. `postgres:18.7` digest는 P0-003에서 고정.
- P2 설계 입력: Codex app-server 인증은 상용·hosted 서비스에 불허, `~/.codex/auth.json`은 동기화 제외 대상, Antigravity CLI 정책 미검증.

## 다음 task
PR #2 merge 후 P0-003 (tenant schema, RLS 통합 테스트). 새 worktree `agent/P0-003-1`에서 [P0 계획](../docs/P0_PLAN.md)의 범위와 수용 기준을 따른다. `postgres:18.7` image digest를 pull 시점에 기록하고, ID 형식 ADR은 번호 ADR-006을 쓴다.
