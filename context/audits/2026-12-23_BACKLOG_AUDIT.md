# backlog 소급 감사 (2026-12-23, OPS-009)

소유자 지시 23([원문](2026-12-23_OWNER_INSTRUCTION_23.md)) §1–§3, §5, §13에 따라 P0부터 지금까지 끝내지 않고 남긴 일을 모아 `main`(06ebcd3)에 대어 본 결과다. 2026-12-24에 PR #45(P1-003E)가 `main`에 들어와(dde676b) 그 merge가 바꾼 사실만 다시 보았고(아래 "증분 확인"), 같은 날 이 변경의 독립 리뷰 둘이 낸 지적에 따라 분류를 다시 보았다(아래 "독립 리뷰 뒤의 재분류"). 그 뒤 P1 gate 보고서의 PR #49가 `main`에 들어와(124cfa4) 그것을 합치고, 둘째 독립 리뷰의 지적을 원인 분석에 따라 고쳤으며, 같은 날 온 소유자 지시 26([원문](2026-12-24_OWNER_INSTRUCTION_26.md))을 반영했다(아래 "3차 수정"). 그 뒤 PR #37(OPS-007의 나머지)이 `main`에 들어와(cb37a8b) 그것을 합치고, 셋째 독립 리뷰의 지적을 다시 한 원인 분석에 따라 고쳤다(아래 "4차 수정"). 이 문서의 표와 수는 그 뒤의 registry에서 낸 것이다(수는 `context/evidence/OPS-009/registry_rules_check.py`가 registry에서 다시 세어 이 문서의 문장과 견준다). 항목의 원본은 [`context/BACKLOG.yaml`](../BACKLOG.yaml)이고 이 문서는 그때의 보고서다: 뒤에 상태가 바뀌면 registry가 맞고 이 문서는 고치지 않는다. 관리 방식은 [ADR-036](../../docs/adr/ADR-036.md)이 정한다.

이 감사는 작성한 agent의 일이다. 독립 리뷰는 따로 받는다.

## 먼저 볼 것

**열린 Critical은 2개다: BL-069, BL-189.** 둘 다 설정 동기화의 data 보호이고 개발 task P1-003J가 고친다. 첫째(BL-069): Worker가 revision을 놓는 순간에 같은 파일에 쓴 저장을 그 PC에서 잃는다(ADR-016 한계 19, ADR-015 한계 8). 틈은 보통 1 ms 아래이고 부하를 건 test에서는 36번 가운데 5번 들어갔다. 지시 23 §5는 data 유실을 Critical에 두고, 이것을 예외로 둔 소유자의 결정은 없다. 최초 감사는 "승인된 한계"와 "P2에서 정한다"는 문장을 근거로 High·P2로 두었는데, P1 gate 보고서의 독립 리뷰가 이것을 소유자 지시 19 §4(파일 변경 유실 방지, 부분 저장 파일의 잘못된 게시 방지, 사용자 로컬 변경사항 보존)에 어긋나는 것으로 보았다. 2026-12-24에 Critical·P1로 고쳤고 개발 task **P1-003J**(IN_PROGRESS)가 같은 날 시작되었다. 그 task가 함께 닫는 것:

- **BL-070** (High, P1): 게시의 답을 기다리는 1–2초 사이에 사용자가 파일을 이전 내용으로 되돌리면 그 저장이 새 head로 바뀐다(ADR-034 한계 14). 되돌린 내용은 앞선 revision에 남아 있어 history에서 되찾을 수 있다: 그래서 Critical이 아니라 High로 두었다. 사용자의 저장이 말없이 뒤집히는 것이어서 지시 19 §4의 "사용자 로컬 변경사항 보존"에 걸린다.
- **BL-189** (Critical, P1): 쓰다가 2초 넘게 멈춘 저장은 쓰다 만 내용이 게시될 수 있다(ADR-034 한계 2). 다른 PC의 파일이 사용자가 저장을 마치지 않은 내용으로 바뀌는 것이어서 지시 23 §5의 "데이터 유실 또는 손상"에 든다: 3차 수정에서 High에서 Critical로 고쳤다. 수용 기준은 막는 것이다. 소유자가 방식(12초의 안정화 대기)을 승인했고 그것으로 막지 못해 남는 한계는 명확히 기록하라고 정했다(지시 26 §2: "12초 대기만으로 모든 미완성 게시가 방지된다고 판정하지 않는다"). 그 결정으로 닫히지 않는다: P1-003J가 `main`에서 확인되고 실제 Mac 두 대에서 다시 잰 뒤에 닫는다. 지시 19 §4가 성능 개선이 보존해야 하는 기능으로 든 "부분 저장 파일의 잘못된 게시 방지"에 어긋난다. 최초 감사는 이것을 ADR-034의 받아들인 한계 묶음 안에 두었다: 꺼내어 따로 된 열린 항목으로 만들었다.

열린 High는 30개다(위의 Critical 2개와 따로 센 수다). 지금 소유자의 결정이 걸린 것:

- **BL-161**: `main`에 보호 규칙이 없다(2026-12-23 조회: 보호 없음, ruleset 0). 조건부 merge의 조건은 agent의 절차로만 지켜진다. 권장: 필수 CI check부터 켠다.
- **BL-165**: 둘째 Mac에서 Claude Code를 `-p`로 실행한 것은 orchestrator의 해석이고 소유자의 확인이 기록에 없다. CLAUDE.md는 `-p`를 기본 비활성으로 둔다.
- **BL-023**: ADR-018 전에 merge된 PR #1–#17(RLS, 로그인·세션, 내부 CA·인증서, mTLS gateway, 설정 저장소와 동기화)은 독립 리뷰를 받은 적이 없다. 권장: 보안 경계부터 module마다 나눠 P2 동안 소급 리뷰한다.
- **BL-184**: P1-001G의 검증 가운데 소유자 PC의 gateway listener를 LAN에 여는 단계는 소유자가 미리 허락해야 한다(승인된 ADR-025는 loopback에만 연다). 허락이 없으면 그 단계만 하지 않고 나머지 검증은 한다.

PR #37(OPS-007의 나머지)은 2026-12-24에 `main`에 들어왔다(cb37a8b, `main`의 CI run 51471885521 성공). 그것으로 바뀐 것:

- **BL-150** (닫았다, VERIFIED_DONE): public 저장소에 남아 있던 self-hosted runner 등록 둘은 소유자가 삭제를 승인했고(지시 26 §1) 지워졌다(2026-12-24 조회: 등록 0). 그 결정과 삭제의 기록이 `main`의 ADR-032 결정 7과 `context/evidence/OPS-007/runner_unregistration.txt`에 있고 Codex CLI가 H1을 닫았다.
- **BL-151** (High, PARTIALLY_IMPLEMENTED): 남은 것은 `main`의 task OPS-007의 기록(status와 delivery)이 실제와 맞게 채워지는 것 하나다. 그 기록은 `main`의 것이고 총괄 agent가 gate의 재판정 때 채운다: 이 변경은 고치지 않는다.
- **BL-200** (Low, 결정 필요): ADR-032에서 agent가 정한 다섯(job 나누기와 check 이름, cache 저장 규칙, 더한 검사, fork run 승인 설정의 상향, 제한 시간의 값: 지금 10·30·10·15·20분)의 확인은 열려 있다. 이 물음은 PR #37의 merge를 막지 않았다(아래 "P1 gate의 길에 있는 항목").

**목표 Phase가 P1인 열린 항목(48개)이 모두 P1 gate를 막는 것은 아니다.** 소유자 지시 26 §4: "선택적 개선사항은 Backlog로 관리하며 P1 전체 Backlog 해소를 P1 완료 조건으로 삼지 않는다." gate를 막는 것은 gate의 필수 항목이다(지시 23 §11: "기존 필수 Gate를 충족하지 못한 항목을 단순 Backlog 이관으로 우회하지 않는다", "일반적인 Low 항목을 이유로 Phase 전체의 진행을 차단하지 않는다"). 무엇이 필수인지의 원본은 gate 보고서(`context/gates/P1_GATE.md`)의 Exit Criteria와 "gate 전에 남은 일"이고 이 registry가 아니다. registry의 항목 가운데 그 보고서의 줄에 닿는 것은 아래 "4차 수정"의 표 "P1 gate의 길에 있는 항목"이 보고서의 줄마다 대어 적는다: 보고서에서 뽑은 표이고 "이것뿐"이라는 주장이 아니다. 나머지 P1 목표의 항목은 일정의 목표다: 넘기면 gate 보고서의 backlog 절에 까닭, 영향, 필요한 조건, 새 일정, 책임 task를 적는다(지시 23 §11, ADR-036 적용 세부 7).

나머지 High는 P2·P3·P4의 roadmap에 묶인 것이다(아래 표). 그 가운데 N27(BL-073)은 서버가 게시를 받는 규칙을 바꾸는 설계가 필요해 설계 승인을 기다리는 것으로 고쳤다(task P1-003G는 그대로 있다).

## 통계 (지시 23 §13)

| 항목 | 수 | 무엇을 센 것인가 |
|---|---|---|
| 전체 발견 항목 | 214 | registry의 항목. 영역 조사가 낸 후보 388개를 합친 것이고, 항목 안에 묶인 개별 지적·한계는 1282개다. 후보 9개는 등록하지 않았다(아래) |
| 이미 해결된 항목 | 17 | VERIFIED_DONE. 그 밖에 SUPERSEDED(대체됨) 6 |
| 중복 항목 | 4 | DUPLICATE. 그 밖에 두 영역 이상이 낸 같은 일을 하나로 합친 항목이 39개다 |
| 실제 미해결 항목 | 170 | READY 22, PARTIALLY_IMPLEMENTED 4, SCHEDULED 48, BLOCKED 18, NEEDS_APPROVAL 78. 우선순위: Critical 2, High 30, Medium 70, Low 63, Enhancement 5 |
| 자동 개발 편입 항목 | 44 | 개발 task를 가리키는 열린 항목. task는 24개다: "제안(승인 전)"에서 바꾼 것 9, 새로 만든 것 9, 이미 있던 것 6(OPS-005, P1-003F, P1-003G, P1-003H, P1-003J, P1-GATE: P1-003J는 총괄 agent가 2026-12-24에 시작했다). 그 가운데 BL-073은 NEEDS_APPROVAL이다: task P1-003G가 있으나 구현은 설계 승인 뒤다 |
| P2 개발 예정 항목 | 68 | 열린 항목 가운데 목표 Phase가 P2 |
| P3 개발 예정 항목 | 21 | 목표 Phase가 P3 |
| P4 이후 개발 예정 항목 | 18 | P4 6, P5 5, P6 0, P7 7 |
| 별도 사용자 승인이 필요한 항목 | 78 + 48 | 시작하기 전에 결정이 필요한 것 78: 모두 NEEDS_APPROVAL이고 "승인 대기"의 수는 이 하나다(아래의 일괄 요청. 목표 Phase가 P1인 것 28, 뒤 Phase의 것 47, 관련 module을 바꿀 때의 것 3). 개발은 시작할 수 있고 그 PR의 merge에 명시 승인이 필요한 것 48 |
| 조사하지 못한 범위 | 11 | 아래 "조사하지 못한 범위"의 열한 가지 |

그 밖의 수: 목표 Phase가 P1인 열린 항목 48, "관련 모듈 변경 시" 15. ACCEPTED_LIMITATION 16, REJECTED 1.

## 증분 확인 (2026-12-24, `main` dde676b)

PR #45(P1-003E)가 2026-12-24 01:00 +09:00에 `main`에 들어왔다(dde676b. UTC로는 2026-12-23T16:00:54Z다: 이 문서와 registry가 적는 날짜는 +09:00의 것이고, GitHub의 시각을 옮긴 곳만 UTC다). ADR-036 적용 세부 6의 "PR merge 완료"대로, 전체를 다시 조사하지 않고 그 merge가 사실을 바꾼 항목과 그 PR이 registry로 넘긴 것만 보았다. 명령과 출력은 [`named_checks.txt`](../evidence/OPS-009/named_checks.txt)의 "증분 확인" 절에 있다. 읽기만 했고 제품 test는 돌리지 않았다.

**바뀐 항목**

| 항목 | 앞(06ebcd3) | 지금(dde676b) | 까닭 |
|---|---|---|---|
| BL-072, BL-073, BL-074 | SCHEDULED, task 없음(task가 PR #45의 branch에 있었다) | SCHEDULED, task P1-003F·P1-003G·P1-003H | 세 task가 `main`에 들어와 항목의 `related_task`와 task의 `backlog_ids`로 이었다. task의 `backlog` 객체에 있던 우선순위·목표 Phase·시작 조건·완료 목표·승인 필요 여부는 registry의 항목으로 옮겼다(값은 지시 22 §1 그대로다). 지시 22 §2의 열네 가지는 task에서 항목을 거쳐 닿는다. BL-074에는 새 문맥 reviewer의 13차 low 둘(빠진 test)을 `members`로 더했다 |
| BL-099 | BLOCKED (ADR-034가 `main`에 없었다) | ACCEPTED_LIMITATION | 막던 조건이 채워졌다. 근거는 `main`의 ADR-034 "한계" 1–8, 11, 13과 그 상태 줄이다(지시 19 §2·§3·§6이 승인한 범위 안의 결정). 소유자가 한계를 하나씩 받아들인다고 적은 것은 아니다 |
| BL-163 | BLOCKED (지시 19의 원문이 `main`에 없었다) | SCHEDULED, P2, merge 때 승인 | 지시 19의 원문이 `main`에 들어왔다. ADR-020 C1과 `prompts/phases/P2.md` 20행에는 아직 답이 적혀 있지 않다 |
| BL-174 | SCHEDULED | VERIFIED_DONE | PR #45의 증거 문서가 ADR-035의 첫 적용을 적었다("왜 열네 번이 되었나", "자체 점검의 기록"). 기록을 읽은 것이다 |
| BL-157 | BLOCKED (PR #37, PR #45) | BLOCKED (PR #37, P1 gate의 PR) | 지시 19·21·22는 `main`에 들어왔다. 남은 것은 지시 6·7·8·10(PR #37)과, 그 뒤에 온 지시 24·25·승인 30–38의 기록(P1 gate의 branch: `context/audits/2026-12-24_OWNER_INSTRUCTION_24.md`, `_25.md`)이다 |
| BL-075 | DUPLICATE, task 없음 | DUPLICATE → P1-003E | P1-003E의 task 항목이 `main`에 있다. 끝났는지는 그 task의 기록이 말한다(아직 IN_REVIEW·merged NO로 적혀 있다: BL-156에 더했다) |
| BL-100, BL-052, BL-070, BL-071, BL-101 | "PR #45의 branch에 있다"는 문장 | `main`에 있다 | 분류는 그대로다. BL-070의 의존성(PR #45의 merge)을 지웠다. BL-071: 번갈아 쓰는 주기가 30초쯤에서 5초쯤이 되었다(ADR-034 한계 9) |
| BL-056, BL-085, BL-086 | — | 분류 그대로, `note`에 다시 본 것 | PR #45가 바꾼 파일을 가리키는 항목이다. `internal/gitexec`은 바뀌지 않았고 `configsync.New`는 여전히 `filepath.Abs`만 쓴다. 흔들리는 test의 줄 번호는 옮겨졌다. `internal/worker/configsync`의 열린 low를 하나씩 다시 대어 보지는 않았다: task P1-003I가 시작할 때 본다. 그 task의 "PR #45 뒤에 시작한다"는 조건은 풀렸다 |

**PR #45가 registry로 넘긴 것** (그 증거 문서의 표 "알려진 한계와 backlog")

| 그 표의 행 | registry |
|---|---|
| 크기 상한 가까이의 일부 게시 (N26) | BL-072 → P1-003F |
| 여러 PC의 잇단 게시 (N27) | BL-073 → P1-003G |
| 옛 journal + head 없던 확인 뒤의 보고 (N46), 빠진 test 둘 | BL-074 → P1-003H |
| 재시작 뒤의 되돌리기 실패의 이름 (11차 자체 점검 L3) | **BL-179** (새 항목. Low, 관련 모듈 변경 시) |
| offline 뒤 재접속의 간격 | **BL-177** (새 항목. Low, P2) |
| 부하가 큰 장비에서 가벼운 확인의 간격 | **BL-178** (새 항목. Low, 관련 모듈 변경 시) |
| 묶어 둔 호출의 서버 쪽 비용 | BL-052에 이미 있다(ADR-034 한계 10) |
| 되돌리는 도중의 저장을 덮어쓸 수 있는 짧은 틈 | 이미 있다: BL-070(ADR-034 한계 14), BL-069(ADR-015 한계 8, ADR-016 한계 19) |

**그 사이에 온 소유자 지시 24·25에서 온 것**: **BL-180** (새 항목. Medium, READY → task OPS-011, merge 때 승인. 아래의 재분류에서 BLOCKED로 고쳤다: 그 지시의 기록이 아직 `main`에 없다). agent가 만든 test 금지 표시 파일이 측정 뒤에도 남아 여러 agent가 기다린 일에서 나왔다. 임시 실행 제한 자체는 backlog가 아니고 registry에 적지 않는다(ADR-036 적용 세부 6). 등록한 것은 그 점검·해제 절차를 공통 지침 문서에 싣는 일 하나다: 총괄 agent가 같은 일을 다른 곳에서 하고 있으면 그것에 잇는다.

**registry의 검사를 따로 된 변경으로 나눈 것**: **BL-181** (새 항목. Medium, NEEDS_APPROVAL). registry와 task 목록의 어긋남을 거부하는 검사를 `scripts/validate_bundle.py`에 더하는 것은 검증 script의 변경, 곧 품질 gate의 변경이다. 소유자의 승인(지시 23 §12)은 정책의 문서 반영과 관련 지침의 변경을 이름하므로, 총괄 agent의 판단으로 그 검사와 변형 실행을 이 변경에서 빼 따로 된 작은 변경(branch `agent/OPS-009-2`, task OPS-009B)으로 제안했다: 아래 "시작하기 전에 결정이 필요한 것"에 권장안과 함께 있다. 그때까지 두 파일의 일관성은 절차와 리뷰로 지킨다. 이 변경의 두 파일은 그 검사를 한 번 돌려 통과했다([`checks.txt`](../evidence/OPS-009/checks.txt)).

**수의 변화** (지시 23 §13의 항목. 이 증분 확인의 앞과 뒤다: 오늘의 수는 아래 "독립 리뷰 뒤의 재분류"에 있다)

| 항목 | 06ebcd3 → dde676b |
|---|---|
| 전체 | 176 → 181 |
| 이미 해결(VERIFIED_DONE) | 10 → 11 |
| 중복(DUPLICATE) | 4 |
| 실제 미해결 | 122 → 125 (READY 29 → 30, PARTIALLY_IMPLEMENTED 5, SCHEDULED 49 → 52, BLOCKED 8 → 6, NEEDS_APPROVAL 31 → 32) |
| 우선순위(열린 것) | Critical 0, High 23, Medium 61 → 63, Low 33 → 34, Enhancement 5 |
| 자동 개발 편입 | 31 → 35 |
| P1 / P2 / P3 / P4 이후 | 21 / 61 → 62 / 19 / 13 |
| 승인: 시작 전 결정 + merge 때 | 36 → 37 + 34 → 35 |
| ACCEPTED_LIMITATION | 32 → 33 |

이 증분 확인에서 새 Critical은 없었고 열린 High의 목록은 그대로였다. 표의 왼쪽 값이 최초 감사 때의 수다.

## 독립 리뷰 뒤의 재분류 (2026-12-24, `main` dde676b)

이 절은 그때(commit a7925df)의 기록이다. 수는 그때의 registry의 것이고, 그 뒤의 변화는 아래 "3차 수정"에 있다.

이 변경(PR #48, 0788a4f)의 독립 리뷰 둘(Codex CLI, 새 문맥의 Claude Code)이 분류의 결함을 냈다. 총괄 agent가 판정을 정해 주었고(모두 더 무거운 쪽이다: 소유자의 규칙 "애매하면 더 무거운 쪽") 한 번에 고쳤다. reviewer의 판정과 회차의 기록은 PR과 `context/ACTIVE_TASKS.yaml`의 OPS-009에 있다. `main`은 그대로 dde676b이고 제품 test는 돌리지 않았다.

**무엇을 고쳤는가**

| 무엇 | 앞 | 지금 | 항목 |
|---|---|---|---|
| 승인의 경계를 하나의 규칙으로 | `decision`인데 SCHEDULED·BLOCKED인 것 5, 내용에 소유자의 결정이 필요한데 `merge`인 것 11 | 일의 내용에 지시 23 §6의 명시 승인 대상이 든 것은 `decision`이고 목표 Phase와 상관없이 NEEDS_APPROVAL이다. `merge`는 내용이 이미 승인된 것이 보호 경로에 닿을 때뿐이다(ADR-036 적용 세부 3). "승인 대기"의 수는 NEEDS_APPROVAL 하나다 | BL-017, BL-021, BL-022, BL-024, BL-030, BL-035, BL-043, BL-061, BL-073, BL-077, BL-078, BL-107, BL-113, BL-117, BL-138, BL-167 |
| `merge`에서 `no`로(범위를 줄였다) | 필요할지 모르는 승인 대상 부분 때문에 `merge` | 그 부분을 항목의 범위에서 빼고, 필요하다고 나오면 `decision` 항목으로 따로 올린다고 적었다 | BL-025, BL-136, BL-137 |
| `merge`로 남은 것의 근거 | "무엇에 닿는가"만 | `approval_reason`이 "이미 승인된 내용"과 "닿는 보호 경로"를 둘 다 적는다 | 아래 "merge에 명시 승인이 필요한 것"의 표 |
| 받아들인 한계의 근거 | ACCEPTED_LIMITATION 33: 승인되지 않은 ADR·증거 문서·PR 본문이 근거인 것이 섞여 있었고, 승인이 있어도 적지 않은 것이 있었다 | ACCEPTED_LIMITATION 28: 모두 `verification_evidence`가 소유자의 결정이나 승인된 ADR과 그 승인의 자리를 적는다. 근거가 없는 것은 열었다: 받아들일지를 묻는 것은 NEEDS_APPROVAL(Low, BL-088의 물음과 함께 묻는다), 고치면 되는 reviewer low는 task 아래의 열린 Low | 다시 연 것: BL-098, BL-106, BL-125, BL-162, BL-169, BL-175. 묶음에서 꺼낸 것: BL-186, BL-187, BL-189. 승인된 ADR-013 한계 3을 근거로 따로 적은 것: BL-185 |
| T-23의 약속 | 닫힌 항목(BL-008)의 note가 "P7 전에 다시 본다"고만 적었다 | 그 약속이 열린 항목이다 | BL-188 (SCHEDULED, P7) |
| data 유실의 우선순위 | BL-069 High·P2, BL-070 Medium·P2, 쓰다 만 내용의 게시는 받아들인 한계 안 | BL-069 Critical·P1, BL-070 High·P1, BL-189 High·P1: task P1-003J(IN_PROGRESS) | 위 "먼저 볼 것" |
| P1-004J | 호환되는 수정과 inventory 형식의 변경이 한 항목 | 호환되는 수정과 test는 그대로 시작할 수 있다. 그 전에 봉인한 세트를 거부할 수 있는 형식의 변경(default ACL의 줄)은 따로 된 항목이고 소유자의 결정이 먼저다 | BL-141, BL-182 / BL-183 |
| P1-001G의 직접 LAN 단계 | "알리고 한다" | 소유자의 사전 허락이나 이미 승인된 격리 환경이 있을 때만 한다. 나머지 검증은 그것을 기다리지 않는다 | BL-048 / BL-184 |
| 한 항목이 여러 Phase에 걸친 것 | AT-019의 남은 것이 한 항목(P2), 전환의 roadmap이 한 항목(P3) | Phase마다 한 항목이다: 어느 항목도 뒤 Phase의 task가 끝나야 닫히지 않는다 | BL-012(P2), BL-190(P3), BL-191(P4) / BL-192(P2), BL-168(P3), BL-193(P4), BL-194 |
| 심각도가 섞인 묶음 | reviewer의 high·medium 후보와 low 후보가 한 항목에 있는 묶음 일곱 | 나눴다. 후보 줄마다 `severity`, 닫힌 묶음의 후보 줄마다 `evidence`가 있다(ADR-036 적용 세부 1) | BL-030 / BL-195, BL-042 / BL-196, BL-068 / BL-197, BL-086 / BL-198, BL-141 / BL-182, BL-151 / BL-199·BL-200, BL-160 / BL-201 |
| 관련 요구사항 | `related_requirements`가 3개 항목에 | 모든 항목에 있다: ID가 있는 것 194, 해당하는 ID가 없어 까닭을 적은 것 7. ID는 이렇게 정했다: 항목의 글이 요구사항·수용 시험의 ID를 적었으면 그것, 아니면 그 일을 하는 task(`related_task`)가 적은 정책·요구사항·수용 시험, 아니면 항목이 나온 task와 ADR이 적은 것이다(여러 task에서 온 항목은 그 합이어서 넓게 잡힌 것이 있다). 있고 없음을 본 결과는 [`instruction22_reach.txt`](../evidence/OPS-009/instruction22_reach.txt)에 있다 | 전체 |
| 지시 24·25에 기대는 항목 | BL-180 READY, task OPS-011 TODO | BLOCKED: 그 기록은 P1 gate의 PR #49가 `main`에 넣는다(merge 전). 풀리는 조건을 항목과 task에 적었다 | BL-180 |
| P1-006E의 기록 | CI에 `main`의 뒤 run만, 리뷰는 N/A | PR #34의 최신 commit 2f0cb5b의 run 50986037828(success), 독립 리뷰 둘 PASS(2f0cb5b: merge commit 5d13406의 글), merge 뒤 `main` 5d13406의 run 50987714299(success) | BL-128 |

받아들인 한계의 승인이 가리키는 commit과 지금의 `main`에서 한계의 줄이 같은지는 [`adr_limits_check.txt`](../evidence/OPS-009/adr_limits_check.txt)에 있다(더해진 줄 0). 그 확인은 줄의 첫머리를 견준 것이고, 승인이 한계 하나하나를 덮는지를 판단한 것은 아니다.

**수의 변화** (재분류의 앞과 뒤)

| 항목 | 0788a4f의 registry → 지금 |
|---|---|
| 전체 | 181 → 201 |
| 이미 해결(VERIFIED_DONE) | 11 → 14 |
| 중복(DUPLICATE) | 4 |
| 실제 미해결 | 125 → 147 (READY 30 → 35, PARTIALLY_IMPLEMENTED 5, SCHEDULED 52 → 41, BLOCKED 6, NEEDS_APPROVAL 32 → 60) |
| 우선순위(열린 것) | Critical 0 → 1, High 23 → 29, Medium 63 → 66, Low 34 → 46, Enhancement 5 |
| 자동 개발 편입 | 35 → 41 |
| P1 / P2 / P3 / P4 이후 | 21 → 34 / 62 → 65 / 19 → 21 / 13 → 16 |
| 승인: 시작 전 결정 + merge 때 | 37 → 60 + 35 → 26 |
| ACCEPTED_LIMITATION | 33 → 28 |

전체가 181에서 201이 된 것은 새 사실을 찾아서가 아니라 섞여 있던 항목을 나눴기 때문이다(새 항목 20개는 모두 있던 항목에서 꺼낸 것이거나 있던 항목의 약속·조건을 따로 적은 것이다). NEEDS_APPROVAL이 늘어난 것은 뒤 Phase의 결정 대상을 일정이 잡힌 상태에서 옮겼고, 근거가 없던 받아들인 한계를 물음으로 다시 열었고, 섞여 있던 결정 대상을 따로 된 항목으로 꺼냈기 때문이다: 뒤 Phase의 것은 지금 답하지 않아도 된다(아래 표의 "목표 Phase" 열).

**P1 gate 보고서의 독립 리뷰에서 오는 것**: 이 절을 쓴 때에는 없었다(그 뒤에 온 것은 아래 "3차 수정"에 있다). gate 보고서의 PR(#49)의 리뷰가 backlog로 가른 것은 그 PR의 둘째 리뷰 뒤에 총괄 agent가 넘겨 주기로 했다. 받으면 이 절에 더하고 registry에 등록한다(ADR-036 적용 세부 5·6). 지금까지 그 리뷰에서 온 것은 위의 P1-003J의 세 항목(BL-069, BL-070, BL-189)의 재분류뿐이다.

## 3차 수정 (2026-12-24, `main` 124cfa4)

이 절은 그때(commit 4bad3f6)의 기록이다. 수는 그때의 registry의 것이고, 그 뒤의 변화는 아래 "4차 수정"에 있다(표의 "3차 뒤"는 4bad3f6의 상태다).

이 변경의 둘째 독립 리뷰(a7925df) 뒤의 수정이다. 세 번째 회차이므로 고치기 전에 원인을 분석했고(ADR-035 결정 7), 지적된 기록만이 아니라 같은 원인에 걸리는 모든 기록을 고쳤다. 원인과 바꾼 방법은 [증거 README](../evidence/OPS-009/README.md)의 "3차: 원인과 바꾼 방법"에 있다. 요지는 셋이다: 규칙을 글로만 적고 모든 기록에 대어 보는 검사가 없었다, 항목을 묶고 나누고 좁힐 때 앞의 수용 기준이 어디로 갔는지 대어 보지 않았다, "이미 승인되었다"를 ADR의 상태 줄에서 읽고 그 승인의 기록이 스스로 적는 대상을 읽지 않았다.

**먼저 `main`(124cfa4)을 합쳤다**(merge commit, rebase 없음). PR #49(P1 gate 보고서와 기록)가 2026-12-24에 들어왔다. gate 보고서(`context/gates/P1_GATE.md`)는 `main`에 있고 **gate는 통과가 아니다**: task P1-GATE는 BLOCKED다(막는 것 넷: P1-003J가 `main`에서 확인되고 다시 재는 것, PR #37의 리뷰가 닫히는 것과 그 앞의 BL-150, 다시 판정한 보고서의 두 독립 리뷰, 소유자의 답. 그 가운데 BL-150의 결정은 아래의 지시 26으로 내려졌다: task의 기록은 `main`의 것이라 이 변경이 고치지 않는다). P2에 들어가지 않았다. 그 보고서가 적는 backlog의 수는 0788a4f의 registry의 것이고 다시 세지 않았다고 스스로 적는다: 지금의 수는 이 문서의 통계다.

| 무엇 | 앞 (a7925df) | 3차 뒤 (4bad3f6) | 항목 |
|---|---|---|---|
| `main` 124cfa4가 채운 조건 | BL-180 BLOCKED, task OPS-011 BLOCKED. 목표는 "P1 gate 보고 전"인데 선행 조건이 그 gate 보고서의 PR이었다 | READY, OPS-011 TODO. 조건(지시 24·25의 원문이 `main`에 있을 것)이 merge commit 124cfa4로 채워졌다. 일정은 선행 조건을 따라 "PR #49 뒤, gate의 재판정 보고 전"으로 고치고 까닭을 note에 적었다 | BL-180 |
| PR #49가 `main`에서 끝낸 일 | 닫힌 PR #25의 처분 기록이 READY(OPS-010). task 기록과 ADR 상태 줄의 정합이 READY(P1-GATE) | BL-124는 VERIFIED_DONE(key 25와 감사 도구의 줄을 확인했다). BL-037는 남은 것으로 좁혔다(P1-001B의 #13, task P1-GATE의 delivery, P1-003D의 값의 꼴). BL-156에서 OPS-008의 기록을 뺐다. BL-157에 남은 것은 PR #37의 지시 넷이다 | BL-124, BL-037, BL-156, BL-157 |
| gate 보고서의 리뷰가 남긴 low | 없었다 | PR #49의 독립 리뷰 4차의 low 넷을 등록했다(재판정 때 고친다, task P1-GATE) | BL-202 |
| 승인의 글이 닿지 않는 `merge` | BL-155가 `merge`(근거: "승인된 ADR-029"). BL-151이 agent가 정한 제한 시간의 값을 싣고 있었다 | ADR-029의 상태 줄은 결정 10을 승인의 범위 밖으로 적는다: BL-155를 `decision`·NEEDS_APPROVAL로 고쳤다(승인된 결정 아홉 안에 드는 부분은 없었다). 제한 시간의 값은 BL-200의 물음이고 BL-151의 그 부분은 그 답을 기다린다(둘이 서로를 기다리던 의존을 풀었다) | BL-155, BL-151, BL-200 |
| `no`인데 승인된 ADR의 글에 닿는 것 | BL-058, BL-086, BL-091, BL-179이 `no` | `merge`. BL-058는 소유자가 글자 그대로 승인한 문장(ADR-031 "승인받는 것" 3·4·12·13, PR #38)을 승인된 ADR에 넣는다. 나머지 셋은 항목을 이룬 후보의 수용 기준이 승인된 ADR에 적거나 그 문장을 고치는 것을 든다(규칙 검사가 찾았다). task OPS-010의 수용 기준을 그에 맞췄다 | BL-058, BL-086, BL-091, BL-179 |
| 근거의 글이 한계에 닿지 않는 ACCEPTED_LIMITATION | 여섯이 닫혀 있었다(근거: ADR의 상태 줄이나 승인의 글) | NEEDS_APPROVAL로 다시 열었다. 승인의 기록이 스스로 적는 대상에 그 한계가 없다: ADR-035(결정 1–9), ADR-027("승인받는 것" 1–2), ADR-029("승인받는 것" 1–3), ADR-026(승인 대상 1–10이 이름으로 드는 한계는 11·13), ADR-025("구현 및 설계 결정"), ADR-033("승인받는 것" 1–3). BL-088의 물음과 한 번에 묻는다 | BL-173, BL-172, BL-159, BL-143, BL-134, BL-040 |
| 남은 닫힌 한계와 `merge`의 근거 | verification_evidence와 approval_reason이 근거를 풀어 적었다 | 닫힌 한계(ACCEPTED_LIMITATION 22개)와 REJECTED 2개, 열린 `merge` 30개에 저마다 `approval_basis`로 기대는 글을 자리(파일:줄)와 함께 글자 그대로 옮기고 그 글이 미치는 범위를 적었다. 한계를 이름으로 든 승인이 아닌 것(문서 전체의 승인인 ADR-004·006·008, 요청의 목록에 기대는 ADR-021·022, 권고대로 기록한 BL-062)은 그렇다고 적었다 | — |
| 지켜야 하는 보호의 수용 기준 | BL-189가 "게시되지 않거나, 막을 수 없는 경우와 그 까닭이 ADR에 다시 적힌다". High | 까닭을 적는 갈래를 지웠다: 막지 못하는 경우는 소유자의 결정을 묻는 항목으로 올린다. Critical로 고쳤다(지시 23 §5의 "데이터 유실 또는 손상": 다른 PC의 파일이 쓰다 만 내용으로 바뀐다) | BL-189 |
| 나누고 좁힐 때 빠진 의무 | AT-019의 "전 경로 redaction 검증", 복구의 끝까지 가는 훈련, lint 규칙을 켤지의 결정, `@types/node`의 version이 어느 항목의 수용 기준에도 없거나 note의 약속으로만 있었다 | 항목으로 적었다. AT-019는 넷이 모두 끝나야 PASSED다. note에만 있던 "decision 항목으로 따로 올린다"는 여섯 항목의 수용 기준으로 옮겼다 | BL-203, BL-204, BL-205, BL-206 |
| 후보의 수용 기준 | 묶음의 수용 기준은 대표 후보의 글이나 요약이었다: 열린 항목의 후보 285개 가운데 202개의 수용 기준이 항목에 글자 그대로 있지 않았다 | 열린 항목마다 `source_acceptance`에 글자 그대로 둔다(그때 210개). 옮겼거나 `main`에서 끝났거나 바뀐 구절 18개는 구절과 간 곳을 `moved`에 적었다. 항목은 둘 다 채워진 때 끝난다(registry의 rules) | 열린 항목 87개 |
| 닫힌 묶음의 후보 줄 | 줄 열일곱에 `evidence`가 없었다 | 닫힌 묶음의 후보 줄마다 `evidence`가 있다(다시 연 셋은 열린 묶음이 되었다) | BL-006, BL-089, BL-090, BL-105 |
| task의 기록 | P1-003J의 최소 기록(delivery 없음). P1-006E의 `main_verified`에 감사 도구의 판정과 되돌려지지 않았다는 확인이 없었다. P1-003I의 수용 기준에 BL-198의 test가 없었다 | P1-003J는 `main`의 기록(delivery 여덟 key)이고 이 변경은 `backlog_ids`를 더했다. P1-006E의 `main_verified`에 `MERGED_INTO_MAIN`(#34)과 뒤의 main run, job이 그대로 있다는 확인을 적었다. P1-003I가 `internal/gatesmoke`의 test를 이름으로 든다 | BL-069, BL-128, BL-198 |

**소유자 지시 26 (2026-12-24)**: 3차 수정을 하는 동안 왔고 같은 회차에서 반영했다([원문](2026-12-24_OWNER_INSTRUCTION_26.md): 이 변경이 글자 그대로 더했다).

| 지시 | registry에서 바뀐 것 | 항목 |
|---|---|---|
| §1 runner 등록 둘의 삭제를 승인한다. 삭제 뒤 해제를 검증하고 ADR-032와 감사 기록을 갱신한다. PR #37은 남은 리뷰 지적을 해결하고 필수 검증과 독립 리뷰를 통과하면 merge한다 | BL-150: NEEDS_APPROVAL·`decision` → PARTIALLY_IMPLEMENTED·`merge`(승인됨). 등록은 지워졌다(총괄 agent의 기록으로 2026-12-23T23:11Z. 이 변경에서 읽기 전용으로 다시 조회했다: 등록 0). 그때에는 끝난 것으로 적지 않았다: 결정과 삭제의 기록과 H1의 재리뷰가 PR #37에 있었고 그 PR은 열려 있었다(4차 수정에서 닫았다). BL-151: 그 결정을 기다리던 의존을 지웠고 merge의 승인을 적었다. 그 승인의 글이 BL-200의 다섯을 이름으로 들지 않아 그 물음은 열어 두었다 | BL-150, BL-151, BL-200 |
| §2 C(12초의 안정화 대기)의 적용을 승인한다. 약 5초 → 약 14–15초를 P1에서 받아들인다. 30초 요구사항과 N26·N27의 예외 범위는 그대로다. 남는 한계는 명확히 기록하고 "12초 대기만으로 모든 미완성 게시가 방지된다고 판정하지 않는다" | BL-189의 수용 기준을 그 글에 맞췄다: 막는 것이 기준이고(방식은 12초), 12초로 막지 못해 남는 한계는 소유자가 기록하라고 정한 것이다. 닫지 않았다: P1-003J가 `main`에서 확인되고 다시 잰 결과가 있어야 한다. 우선순위는 Critical 그대로다. gate 보고서의 선택(둘째·셋째 결함을 언제 고칠지)은 기본값 그대로다: 셋 모두 P1-003J에서 고친다. 그 선택을 소유자의 결정으로 적어 둔 registry 항목은 없었다 | BL-189, BL-069, BL-070 |
| §3 12초 방식 뒤의 속도 개선을 backlog로 등록한다: Medium, P2, 권장 목표 일반 환경 5–10초, 검토 대상 다섯. "현재 P1의 필수 완료 조건으로 확대하지 않는다" | 새 항목. 값은 소유자의 글 그대로다. SCHEDULED·`no`: 지금의 기술 stack 안에서 하는 대상은 P2의 계획에 편입한다. file watcher의 새 library처럼 새 의존성이 필요한 대상은 범위에서 뺐다: 제안할 때 `decision` 항목으로 올린다 | BL-207 |
| §4 "선택적 개선사항은 Backlog로 관리하며 P1 전체 Backlog 해소를 P1 완료 조건으로 삼지 않는다" | 규칙은 바꾸지 않았다. 목표 Phase가 P1인 열린 항목이 gate의 조건으로 읽히지 않게 그 글을 옮겨 적었다: 위 "먼저 볼 것", registry 머리의 `values.target_milestone`, ADR-036 적용 세부 7. 그때 그 세 곳은 gate에 닿는 항목을 다섯으로 세어 "뿐"이라고 적었다: 틀린 문장이었고 4차 수정에서 지웠다 | — |

수의 변화(a7925df → 4bad3f6):

| | 앞 | 3차 뒤 |
|---|---|---|
| 전체 | 201 | 207 |
| 열린 것 | 147 | 158 |
| READY | 35 | 36 |
| PARTIALLY_IMPLEMENTED | 5 | 5 |
| SCHEDULED | 41 | 44 |
| BLOCKED | 6 | 5 |
| NEEDS_APPROVAL (= `decision`) | 60 | 68 |
| 그 가운데 목표 Phase가 P1 / 뒤 Phase / module 변경 때 | 14 / 45 / 1 | 19 / 47 / 2 |
| 열린 `merge` | 26 | 30 |
| 열린 `no` | 61 | 60 |
| VERIFIED_DONE | 14 | 15 |
| ACCEPTED_LIMITATION | 28 | 22 |
| REJECTED | 2 | 2 |
| Critical / High / Medium / Low / Enhancement | 1 / 29 / 66 / 46 / 5 | 2 / 29 / 69 / 53 / 5 |
| 개발 task를 가리키는 열린 항목 | 41 | 41 |

전체가 201에서 207이 된 것은 새 사실 하나(gate 보고서의 리뷰가 남긴 low), 있던 항목에서 빠져 있던 의무 넷을 따로 적은 것, 소유자가 등록하라고 한 하나(지시 26 §3)다. NEEDS_APPROVAL이 60에서 68로 는 것은 다시 연 한계 여섯, BL-155, 새 결정 항목 둘이 더해지고 답이 난 BL-150(지시 26 §1)가 빠진 것이다. 개발에 편입한 것이 줄지 않았다: 다시 연 것들은 task가 없던 닫힌 항목이고 BL-155의 task OPS-005는 그 물음을 내는 task다.

검사(모두 읽기만 한다. gate가 아니고 `make`와 CI가 돌리지 않는다: registry를 거부하는 검사는 BL-181의 제안이다):

- **규칙 검사** `context/evidence/OPS-009/registry_rules_check.py`: registry의 rules와 ADR-036 적용 세부 가운데 기계로 볼 수 있는 것 열여덟을 모든 항목과 task에 대어 본다. 고치기 전(a7925df)에는 86건이 걸렸다(`registry_rules_check_before.txt`): 근거의 글을 옮겨 적지 않은 것 56, 닫힌 묶음의 줄에 evidence가 없는 것 17, delivery가 없거나 꼴이 틀린 task 4, 문서의 수가 registry와 다른 문장 3, 조건과 맞지 않는 일정 2, `no`인데 보호 경로에 닿는 것 2, NEEDS_APPROVAL인데 task를 가리키는 것 1, 지켜야 하는 보호에 까닭을 적는 갈래 1. 고친 뒤에는 0건이었고 예외 넷이 까닭과 함께 registry의 `exceptions`에 있다(그 출력은 4차 수정의 것으로 바뀌었다: 그때의 것은 commit 4bad3f6의 `registry_rules_check.txt`).
- **보존 대조** `context/evidence/OPS-009/conservation_check.py`: 후보의 수용 기준이 항목에 글자 그대로 있거나 실려 있는지, 후보의 줄이 어느 항목의 줄로 있는지, 앞의 세 상태(최초 감사, 1차·2차 리뷰가 읽은 commit)의 수용 기준의 구절이 어디에 있는지를 본다. 표는 `conservation_table.json`, 손으로 적은 자리는 `conservation_map.json`이다.
- **ADR 한계 줄의 대조** `context/evidence/OPS-009/adr_limits_check.py`: 줄의 글 전체를 견주고 git이 실패하면 멈춘다. 승인 뒤에 글이 고쳐진 한계 줄은 그때(`main` 124cfa4) 열둘이었다. 이 문장은 그 열둘을 "모두 구절이 덧붙은 것"이라고 적었는데 사실이 아니었다(독립 리뷰 3차의 low): 일곱은 앞의 글이 그대로 남고 뒤에 구절이 덧붙은 것이고, 다섯(ADR-013 한계 6, ADR-017 한계 4, ADR-019 한계 8, ADR-028 한계 3, ADR-029 한계 8)은 줄이 다시 쓰인 것이다. 지금의 수와 그 줄들의 처분은 아래 "4차 수정"에 있다.

## 4차 수정 (2026-12-24, `main` cb37a8b)

이 변경의 셋째 독립 리뷰(4bad3f6) 뒤의 수정이다. 판정은 reviewer가 낸 그대로다: Codex CLI FAIL(1차의 M2·M5가 일부 열려 있다, 새 medium M17–M20, low L7–L12), 새 문맥의 Claude PASS(low R3-1–R3-10). 지적마다의 처분은 `context/evidence/OPS-009/review_findings.json`에 있다(고친 것은 그 reviewer의 확인을 기다린다). 네 번째 회차이므로 고치기 전에 원인을 다시 분석했다(ADR-035 결정 7). 원인과 바꾼 방법은 [증거 README](../evidence/OPS-009/README.md)의 "4차: 원인과 바꾼 방법"에 있다. 요지: 이 변경은 항목 2백여 개마다의 분류를 주장하는데 표본으로 읽는 리뷰는 그 전부를 확인할 수 없고, 낱말의 꼴로만 보았거나 손으로만 본 부류는 표본을 뜰 때마다 새 사례를 냈다. 그래서 부류마다 모든 기록에 대어 보는 불변식으로 바꿨다(아래 "부류마다 바꾼 방법"). 그래도 검사가 보지 못하는 것은 이 절의 끝에 적었다.

**먼저 `main`(cb37a8b)을 합쳤다**(merge commit 3d7c796, rebase 없음). PR #37(OPS-007의 나머지)이 2026-12-24T00:19:35Z에 들어왔다(squash merge. 그 tree는 리뷰받은 head 53eb69b의 tree와 같다: `named_checks.txt`의 끝. 마지막 회차의 판정은 총괄 agent가 전했고 PR #37 본문의 표에 있다). `main` cb37a8b의 CI run 51471885521은 성공이다(Linux job 넷. macOS job은 push에서 건너뛴다: 같은 tree가 PR의 run 51469372667에서 그 job을 통과했다. 둘 다 `gh run view`로 읽었다). 이 변경과 `main`이 둘 다 더한 `2026-12-24_OWNER_INSTRUCTION_26.md`는 글자까지 같았다. task P1-006E의 기록은 두 쪽이 달랐다(`main`은 TODO인 채 note에 "닫음", 이 변경은 DONE과 delivery): 이 변경의 꼴을 두고 `main`의 글을 note에 옮겨 적었다(어느 꼴로 둘지는 총괄 agent에 알렸다). task OPS-007의 기록은 `main`의 것 그대로다.

| PR #37이 바꾼 것 | 앞 (4bad3f6) | 지금 | 항목 |
|---|---|---|---|
| runner 등록의 삭제 기록 | PARTIALLY_IMPLEMENTED: 기록과 H1의 재리뷰가 열린 PR #37에 있었다 | VERIFIED_DONE. 결정(지시 26 §1), 삭제와 그 확인(`main`의 ADR-032 결정 7, `context/evidence/OPS-007/runner_unregistration.txt`), Codex CLI의 H1 닫힘(PR #37 본문의 표), merge(cb37a8b), `main`의 CI(run 51471885521), 등록 0의 재조회(`named_checks.txt`의 끝). 닫는 것은 `main`의 CI가 확인된 뒤로 미뤘다가 닫았다 | BL-150 |
| PR #37 | 열려 있었다. "ADR-032에서 agent가 정한 다섯의 답이 오기 전에는 그 부분을 merge하지 않는다"가 수용 기준에 있었다 | `main`에 있다. 수용 기준 가운데 그 PR이 채운 구절 일곱을 끝난 것으로 적었다(`moved`의 `done`). 남은 것은 `main`의 task OPS-007의 기록 하나다. "답이 오기 전에는 … merge하지 않는다"와 BL-200에 대한 의존은 지웠다(아래 "P1 gate의 길에 있는 항목"의 마지막 문단) | BL-151 |
| 그 PR의 low | 열한 줄이 열려 있었다(그 PR의 상태를 CONFLICTING으로 적은 낡은 글과 함께) | 그 PR에서 닫힌 것은 끝난 것으로 적었다. 남은 것은 둘이다: e2e job의 중복 `make web-install`(Codex L6), ADR-032 결정 5의 `(e2e)` 범위 문장(2분 23초–2분 28초는 그때의 값이고 뒤의 run은 2분 18초–2분 44초다). 목표를 "관련 모듈 변경 시"로 고쳤다 | BL-199 |
| agent가 정한 다섯 | 제한 시간의 값을 "그 PR은 10/15/10/15/10분, `main`은 15/20/15/15/10분"으로 적었다 | 지금 `main`의 값은 10·30·10·15·20분이다(ADR-032 결정 5, 2026-12-24). 물음은 열려 있다(결정 필요). gate의 조건이 아니고 다른 일을 막지 않는다 | BL-200 |
| ADR-032의 한계 | BLOCKED·`no`: "PR #37이 들어오면 한계마다 가른다" | NEEDS_APPROVAL·결정 필요. ADR-032의 "승인"은 변경의 종류를 들고 한계 1–8을 들지 않는다: 가르는 대신 BL-088의 물음에 모았다 | BL-154 |
| `main`에 없던 지시의 원문 | BLOCKED: 지시 6·7·8·10의 기록이 PR #37의 branch에만 있었다 | VERIFIED_DONE. 네 파일이 `main`의 `context/audits/`에 있다(`named_checks.txt`의 끝) | BL-157 |
| 그 PR이 backlog로 남긴 것 | 없었다 | 새 항목: workflow 검사가 잡지 못하는 꼴(ADR-032 "잡지 못하는 것": 따옴표의 수를 짝수로 맞춘 여러 줄 값). 검증 script를 좁히는 변경이라 결정 필요다 | BL-209 |

### 부류마다 바꾼 방법

"고치기 전"의 수는 4bad3f6의 기록에 새 검사를 돌린 것이다(`registry_rules_check_before4.txt`: 124건, `conservation_check_before4.txt`: 14건). 고친 뒤는 둘 다 0건이다.

| 부류 (지적) | 앞의 방법 | 바꾼 방법 | 고치기 전에 걸린 것 | 고친 것 |
|---|---|---|---|---|
| (가) `no`·`merge`인 항목이 보호 대상의 글에 닿는 것 (M2, R3-4) | 낱말의 꼴(R13: "ADR에 적는다" 같은 동사)을 찾았다. 다른 꼴로 쓴 것은 지나갔다 | 이름이 나오면 건다(R19): ADR·정책·gate 파일·보호 경로의 이름이 항목의 글(제목, 수용 기준, 옮기지 않은 `source_acceptance`, 줄, `no`는 설명까지)이나 그 task의 `expected_files`에 나오면, 올리거나, 구절을 맡은 항목으로 옮기거나, 이름마다 어떻게 쓰는지와 닿는 정도(`read`/`edit-unprotected`)를 `protected_reading`에 적는다. 검사가 그 문장을 모두 찍는다. `approval_basis`의 `covers`도 같다: 승인의 글이 미치지 않는 구절은 나누거나 좁힌다 | 70 | `no`에서 `merge`로 올린 것 17: BL-027, BL-053, BL-056, BL-066, BL-071, BL-072, BL-076, BL-080, BL-109, BL-122, BL-126, BL-140, BL-144, BL-177, BL-178, BL-193, BL-207. 승인의 범위에 맞게 좁힌 것: BL-057("어느 쪽을 고쳤는지 ADR에 적는다"를 지우고 code를 승인된 ADR-013에 맞추는 것만 남겼다), BL-142(비밀번호를 넘기는 길은 BL-208로 나눴다). 구절을 옮긴 것: BL-047의 ADR-031 한계 12의 문장 → BL-091. 남은 열린 `no` 44개는 모두 문장을 가진다(`merge` 항목의 것까지 59개) |
| (나) 나뉜 후보의 구절을 두 항목이 맡거나 아무도 맡지 않는 것 (M17, L7) | `source_acceptance`를 항목마다 글자 그대로 두었으나, 한 후보가 여러 항목의 출처일 때 구절의 주인을 보지 않았다. 줄은 id만으로 맞췄다 | 보존 대조에 더했다: 여러 항목의 출처인 후보마다 구절은 한 항목이 맡고 다른 항목에는 `moved`로 적혀 있어야 한다(E). 줄은 후보의 key로 맞춘다(B) | 14 (B 9, E 5) | BL-192의 P4 runbook 구절을 BL-193로 옮겼다. BL-047의 gate 결정 구절은 BL-211로. 다른 항목으로 간 줄에 후보의 이름을 붙였다(BL-187, BL-189) |
| (다) 시작할 수 없는데 READY인 것 (M19) | READY는 "task가 있다"였다 | READY는 오늘 시작할 수 있다는 것이다(R21): task가 TODO·IN_PROGRESS·IN_REVIEW이고, 그 task가 기다리는 task가 모두 DONE이고, 항목이 선행 조건을 들지 않으며, 시작 조건이 지금 참이다 | 23 | BLOCKED로 고친 것 12: BL-010, BL-027, BL-037, BL-058, BL-091, BL-101, BL-123, BL-153, BL-156, BL-175, BL-180, BL-202(gate의 재판정을 기다리는 것과, OPS-009가 DONE으로 기록되기를 기다리는 task OPS-010·OPS-011의 것). SCHEDULED로 고친 것: BL-131, BL-132(gate의 재측정 뒤). BL-202는 나눴다: 재판정 없이 할 수 있는 둘은 BL-212. 남은 READY 22개는 시작 조건을 "지금 할 수 있다"와 그 근거로 적었다 |
| (라) gate를 막는 것의 요약 (M18, R3-6) | "gate에 닿는 항목은 다섯뿐"이라고 세 곳에 적었다. gate 보고서에서 뽑은 것이 아니었다 | 그 문장을 지웠다(registry의 머리, HANDOFF, 이 문서, ADR-036). gate의 길에 있는 항목은 `main`의 gate 보고서의 줄마다 대어 아래 표로 적는다. 검사는 없다: 보고서가 바뀌면 다시 뽑는다 | — | BL-102를 보고서에 줄마다 대어 다시 적었다(gate에 닿는 결정 넷, High). gate가 요구하는 재측정은 BL-210로, gate에 닿지 않는 결정은 BL-211로 나눴다. BL-101를 `main`에 대어 다시 적었다(변형 셋의 출력이 있다, 나머지는 열려 있다) |
| (마) 이 변경의 리뷰가 낸 지적 가운데 미룬 것 (M20) | registry의 등록 규칙을 이 변경 자신의 지적에 쓰지 않았다 | 회차마다의 지적을 장부(`review_findings.json`)에 적고 처분이 없으면 건다(R22): 그 reviewer가 닫았다, 고쳤다(어디서), 항목으로 등록했다(계기와 함께) | 23 | 2차의 N6(`related_requirements`가 거칠다, ADR-036 한계 12) → BL-213. 3차의 low 가운데 이 변경에서 고치지 못하는 것: R3-9와 L12의 PR 본문 → BL-214, R3-10 → BL-123. 나머지는 고쳤다 |
| (바) 근거가 약한 채 닫아 둔 것 (M5, R3-5) | 문서 전체의 승인(상태 줄), 항목마다 답이 없는 요청 목록, "제안"인 ADR에 기대어 닫은 것이 있었다 | 닫는 근거는 소유자의 글이 그 대상에 닿는 것이다(R20). 규칙의 글자는 그대로 두었다: 문서 전체의 승인을 받아 주는 예외를 더하지 않았다(총괄 agent의 결정) | 6 | NEEDS_APPROVAL로 다시 열어 BL-088의 물음에 모았다: BL-003, BL-004, BL-005, BL-104, BL-105, BL-062(검사가 찾은 여섯), 그리고 읽어서 찾은 BL-171(ADR-022의 한계 1·7·8). ADR-013 한계 6의 줄은 승인 뒤에 다시 쓰인 것이어서 BL-039에서 빼 BL-125로 옮겼다 |
| (사) `approval_required`가 허락으로 읽히는 것 | 등록할 때의 분류가 그대로 권한처럼 쓰였다 | registry 규칙 13과 ADR-036 적용 세부 11: `approval_required`는 등록할 때의 판단이고 `no`는 그것만으로 아무것도 허락하지 않는다. task로 편입하거나 시작하기 전에 항목의 실제 수용 기준 전체를 지시 23 §6의 목록에 다시 대어 그 결과를 task 기록에 적는다. merge 때 실제 diff를 AGENTS.md의 목록에 대어 보는 것이 마지막 통제다 | — | task OPS-010의 note에 그 확인을 시작 전에 적는다고 적었다 |

낮은 지적 가운데 문장 하나로 고친 것: BL-189의 수용 기준에 "기존에 승인된 N26, N27 예외 범위 유지"(지시 26 §2)를 더했다(R3-1). ADR-036 적용 세부 7이 소유자가 P1에 대해 정한 것과 다른 Phase에 대한 agent의 적용을 가른다(R3-2). 수용 기준 여섯의 조건문을 바로 적었다(R3-7: BL-019, BL-051, BL-114, BL-131, BL-136, BL-137). BL-012의 설명과 BL-191의 의존(L8), BL-040의 근거(L11), task OPS-011의 `blocked_on`과 낡은 문장들(L9, R3-8).

### P1 gate의 길에 있는 항목

`main`(cb37a8b)의 gate 보고서(`context/gates/P1_GATE.md`)의 줄에서 뽑았다. gate가 무엇을 요구하는지의 원본은 그 보고서이고 이 표가 아니다. 이 표는 "이것뿐"이라는 주장이 아니다: registry의 항목 가운데 보고서의 줄이 이름으로 들거나 그 줄의 일을 맡은 것을 적은 것이고, 보고서가 다시 판정되면 다시 뽑는다. 보고서는 PR #37이 들어오기 전(dde676b)의 판정이다: 아래 "지금"은 registry의 상태이고 gate의 판정이 아니다.

| gate 보고서의 줄 | gate가 요구하는 것 | registry의 항목 | 지금 |
|---|---|---|---|
| Exit Criterion 7 (b), ADR-029 결정 7 (가), "gate 전에 남은 일" 3 | P1-003J가 `main`에 들어가 `main`에서 확인되는 것(지시 19 §4의 보호 셋) | BL-069, BL-070, BL-189 (task P1-003J) | 열려 있다(Critical 둘, High 하나). task는 IN_PROGRESS |
| Exit Criterion 17, gate 항목 8, "gate 전에 남은 일" 3 | 그 `main`에서 PRD 20·26행을 제품 Compose 정의 그대로 다시 재고, 영향받는 동기화 시나리오를 같은 실행으로 다시 재는 것 | BL-210 (task P1-GATE) | BLOCKED: P1-003J를 기다린다 |
| Exit Criterion 17, "사람이 정할 것" 5-2 | PRD의 목표값이 gate의 "측정"에 드는가, 조건을 줄여 재도 되는가 | BL-102 | 결정 필요 |
| Exit Criterion 13, ADR-029 결정 7 (가), "사람이 정할 것" 5-1 | P1-004B(#30)의 승인을 그렇게 읽은 것의 확인(부정하면 (가)가 깨진다) | BL-102 | 결정 필요 |
| "사람이 정할 것" 7, "P2 진입 가능 여부" | 조건부 승인(지시 19 §8)이 정책에서 인정되는가(P2 진입 자체) | BL-102 | 결정 필요 |
| "알려진 제한사항", "소유자에게 한 번에 드는 것" (ii) | Phase 승인과 함께 알려진 제한사항을 받아들이는 것 | BL-102 | 결정 필요 |
| Exit Criterion 18, 조건 2, "gate 전에 남은 일" 4, 결정 9 | PR #37의 리뷰가 닫히는 것과 그 앞의 runner 등록 결정 | BL-150, BL-151 | BL-150는 닫혔다. BL-151에 남은 것은 task OPS-007의 기록이다(ADR-029 결정 7 (가)가 필수 task의 delivery를 본다). Criterion 18을 다시 판정하는 것은 gate의 재판정이다 |
| ADR-029 결정 7 (가), "기록끼리 어긋나는 것" | 필수 task의 기록이 실제와 맞는 것 | BL-037 (task P1-GATE) | BLOCKED: 재판정 때 맞춘다 |
| "gate 전에 남은 일" 5, "독립 리뷰 결과" | 다시 판정한 보고서의 두 독립 리뷰. 앞의 리뷰가 남긴 low | BL-202, BL-101 (task P1-GATE), BL-212 (task OPS-010) | BLOCKED. low는 gate의 조건이 아니다: 재판정 때 함께 고친다 |
| "gate 전에 남은 일" 6, "소유자에게 한 번에 드는 것" (ii) | 소유자의 답과 Phase 승인. 그때 P2 작업이 기대는 것을 함께 묻는다(ADR-020 C1·C2·C5, ADR 상태 줄) | BL-163, BL-164, BL-161, BL-088 | 함께 묻는 것이고 gate의 조건이 아니다(보고서 "막지 않는 것") |
| "사람이 정할 것" 2, 5-3, 5-4, 5-5, 5-6 ("닿지 않는다") | 없다. 열린 결정으로 남는다 | BL-211, BL-047, BL-035, BL-048, BL-184, BL-088 | gate의 조건이 아니다 |

BL-200(ADR-032에서 agent가 정한 다섯의 확인)은 이 표에 없다. 3차에서는 BL-151이 그 답을 기다리게 적었다("답이 오기 전에는 그 부분을 merge하지 않는다"). 그것을 지웠다. 총괄 agent의 결정이다(2026-12-24): 소유자 지시 26 §1은 PR #37을 "남은 리뷰 지적 사항을 해결하고 기존 필수 검증과 독립 리뷰를 통과하면" `main`에 merge하라고 했고 그 밖의 조건을 두지 않았다. 다섯 가운데 넷은 PR #36으로 이미 `main`에서 돌고 있었다. registry가 소유자의 글보다 엄해서 승인된 merge를 막아서는 안 된다. 물음은 소유자에게 열려 있다(BL-200, 결정 필요): 그 merge를 막지 않았고 gate의 조건도 아니다.

### 수의 변화 (4bad3f6 → 지금)

| | 3차 뒤 | 지금 |
|---|---|---|
| 전체 | 207 | 214 |
| 열린 것 | 158 | 170 |
| READY | 36 | 22 |
| PARTIALLY_IMPLEMENTED | 5 | 4 |
| SCHEDULED | 44 | 48 |
| BLOCKED | 5 | 18 |
| NEEDS_APPROVAL (= `decision`) | 68 | 78 |
| 그 가운데 목표 Phase가 P1 / 뒤 Phase / module 변경 때 | 19 / 47 / 2 | 28 / 47 / 3 |
| 열린 `merge` | 30 | 48 |
| 열린 `no` | 60 | 44 |
| VERIFIED_DONE | 15 | 17 |
| ACCEPTED_LIMITATION | 22 | 16 |
| REJECTED | 2 | 1 |
| Critical / High / Medium / Low / Enhancement | 2 / 29 / 69 / 53 / 5 | 2 / 30 / 70 / 63 / 5 |
| 개발 task를 가리키는 열린 항목 | 41 | 44 |
| 항목 안에 묶인 줄 | 1264 | 1282 |

전체가 207에서 214이 된 것은 새 항목 일곱이다: 나눈 것 넷(BL-208, BL-210, BL-211, BL-212), PR #37이 남긴 것 하나(BL-209), 이 변경의 리뷰가 남긴 것 둘(BL-213, BL-214). READY가 36에서 22로 준 것은 일이 없어진 것이 아니라 시작 조건을 글자 그대로 적용한 것이다: OPS-009가 `main`에 들어와 DONE으로 기록되면 task OPS-010·OPS-011의 항목이 READY로 돌아온다. NEEDS_APPROVAL이 68에서 78로 는 것은 다시 연 일곱, BL-154, 새 결정 항목 둘이다. 열린 `merge`가 30에서 48로 는 것은 올린 17개와 새 항목 둘이 더해지고 닫힌 BL-150가 빠진 것이다. 지금 ACCEPTED_LIMITATION 16, REJECTED 1, 열린 `merge` 48개마다 `approval_basis`가 기대는 글을 자리와 함께 옮겨 적고 있다(R17).

### 검사와 검사가 보지 못하는 것

검사는 모두 읽기만 한다. gate가 아니고 `make`와 CI가 돌리지 않는다(registry를 거부하는 검사는 BL-181의 제안이다).

- **규칙 검사**(`registry_rules_check.py`): 스물둘(R01–R22). 4차에서 더한 것은 R19(이름마다의 문장), R20(닫는 근거), R21(READY), R22(리뷰 지적의 처분)이고, R14가 실려 온 수용 기준까지 읽게 했다. 고치기 전 124건(R19 70, R20 6, R21 23, R22 23, R14 2), 고친 뒤 0건. R19에는 고치는 동안 두 가지를 더 넣었다(이름마다 닿는 정도를 적을 것, `no`인 항목의 task가 보호 경로를 `expected_files`에 들면 그것도 적을 것): 그 꼴로 4bad3f6에 돌려도 같은 70개 항목이 걸린다.
- **보존 대조**(`conservation_check.py`): 고치기 전 14건(줄을 후보의 key로 맞추면 집이 없는 줄 9, 나뉜 후보의 구절 5), 고친 뒤 0건. 앞의 네 상태(최초 감사, 1차·2차·3차 리뷰가 읽은 commit)의 수용 기준의 구절마다 지금의 자리를 본다.
- **ADR 한계 줄의 대조**(`adr_limits_check.py`): 고쳐진 줄마다 덧붙었는지 다시 쓰였는지를 낸다. `main` cb37a8b에서 승인 뒤에 글이 고쳐진 한계 줄은 열셋이다: 덧붙은 것 일곱(ADR-010 한계 11, ADR-014 한계 5, ADR-015 한계 3, ADR-016 한계 11, ADR-017 한계 15, ADR-022 한계 2, ADR-029 한계 10), 다시 쓰인 것 여섯(ADR-013 한계 6, ADR-017 한계 4, ADR-019 한계 8, ADR-025 한계 3, ADR-028 한계 3, ADR-029 한계 8: ADR-025 한계 3은 PR #37이 고쳤다). 다시 쓰인 줄은 승인된 글이 그대로 남아 있지 않으므로 받아들인 한계(ACCEPTED_LIMITATION)로 닫아 둔 묶음에 없다: 넷은 소유자에게 묻는 열린 항목에 있고(ADR-013 한계 6 → BL-125, ADR-019 한계 8 → BL-104, ADR-025 한계 3 → BL-134, ADR-029 한계 8 → BL-159), 둘(ADR-017 한계 4, ADR-028 한계 3)은 뒤 task가 `main`에서 메운 것으로 닫혀 있다(BL-068, VERIFIED_DONE). 이것은 읽어서 맞춘 것이고 검사가 보지 않는다.
- **지시 22의 범위**(`instruction22_reach.py`): 그대로다.

검사가 보지 못하는 것(읽어서 적용했고, reviewer가 낱낱이 읽지 않은 항목의 분류는 위의 검사에 기댄다):

1. `protected_reading`의 문장이 참인지. 검사는 이름마다 문장이 있다는 것과 닿는 정도의 값을 보고 그 문장을 찍는다. "읽기만 한다"가 사실인지는 읽는 사람이 본다.
2. R19가 찾는 이름 없이 적힌 보호 대상의 일(인증, 세션, 권한, 인증서, 서명, 비밀을 다루는 code). 열린 `no`와 `merge` 항목을 하나씩 읽어 갈랐다.
3. 승인의 글이 항목의 내용을 덮는지. R17은 인용한 글이 그 자리에 있는지만 본다.
4. `decision` 항목의 내용. 결정 필요로 둔 것은 더 엄한 쪽이라 R19가 보지 않는다: 그 항목들의 출처 문장을 이번에 다시 읽지 않았다.
5. "지금 할 수 있다"가 참인지. R21은 task의 상태와 의존, 문장의 꼴을 본다.
6. gate의 길의 표가 빠짐없는지. 검사가 없다: 보고서의 줄에서 손으로 뽑았다.
7. BL-101의 PR #41·#44의 low 열다섯이 `main`에서 아직 열려 있는지. 줄마다 대어 보지 않았다: 재판정 때 본다고 항목에 적었다.

## 이름으로 확인한 것 (지시 23 §2)

아래의 상태는 2026-12-23에 `main`(06ebcd3)에서 명령을 돌려 본 것이다("READY → 개발 task"는 그때의 분류다: 지금의 상태는 전체 표와 registry에 있다). N26·N27·N46의 행은 2026-12-24에 `main`(dde676b)에서 다시 보았고, P1-004H와 P1-003D의 후속의 행은 그때 다시 확인해 그대로였다. 명령과 출력은 [`context/evidence/OPS-009/named_checks.txt`](../evidence/OPS-009/named_checks.txt)에 있다.

| 이름 | 지금의 상태 | 본 것 | registry |
|---|---|---|---|
| P1-004F | PARTIALLY_IMPLEMENTED → 개발 task(남은 범위), merge 때 승인 | `internal/dirlock`과 `KeysLeftError`가 `main`에 있다(ADR-031, PR #38). `keystore.go` 84행은 keychain 사본을 지우다 실패한 것을 버린다. RECOVERY.md에 "server에서 끝난 등록이 PC에서 실패한 경우"가 없다 | BL-120 |
| P1-004G | READY → 개발 task, merge 때 승인 | `enroll.go`의 `ServerError.Error()`가 server의 message를 그대로 싣는다. `checkServer`는 host:port의 꼴만 본다. 직접 본 것은 이 두 절이고 나머지 넷은 영역 조사가 code를 읽어 그대로라고 적었다 | BL-121 |
| P1-004H | READY → 개발 task | RECOVERY.md 49·51행이 두 경우에 "절차는 아직 이 문서에 없다"고 적는다 | BL-122, BL-084 |
| P1-004I | READY → 개발 task, merge 때 승인 | PR #35(37df047) 뒤로 `internal/backup`, 훈련 test, backup 명령이 바뀐 commit이 0개다: task가 적은 여섯 절은 그 PR의 리뷰가 남긴 그대로다 | BL-139, BL-140 |
| P1-004J | READY → 개발 task, merge 때 승인. default ACL의 줄(형식의 변경)은 빼서 결정 필요 | `quote_all_identifiers`가 code에 0번 나온다. inventory session의 설정 여덟 줄에 없다. `backup_test.go`에 `worktreeConfig`·`sshCommand`·`attributesFile`의 경우가 0개다 | BL-141, BL-182, BL-183 |
| P1-006A | READY → 개발 task, merge 때 승인 | `scripts/compose.py` 675–691행이 네 꼴을 받는다(`or {}`로 비고, `driver_opts`가 False면 조건에 걸리지 않는다). 그 변형이 test에 0개다 | BL-129 |
| P1-006B | READY → 개발 task, merge 때 승인 | `scripts/compose.py`와 `compose_test.py`는 PR #34(5d13406) 뒤로 바뀐 적이 없다 | BL-130 |
| P1-006C | READY → 개발 task | `host_mnt`가 script에 0번 나온다(비교는 엄격한 그대로다). ADR-025 한계 3이 현상과 "probe가 이 현상을 내지 못한다"를 적고 있고 원인은 적혀 있지 않다 | BL-131 |
| P1-006D | READY → 개발 task(확인만 남았다) | 결함이 있던 `probe_host_mnt.py`와 `fifth()`가 `main`에 없다. 남은 도구가 지우는 것은 자기가 만든 container 하나다(`suite_in_linux_container.sh` 44행). 돌려서 확인한 적은 없다 | BL-132 |
| P1-006E | VERIFIED_DONE (task를 DONE으로 닫았다) | `ci.yml`의 job `linux amd64 (compose)`가 ubuntu-24.04에서 `make test-compose`를 돌린다. 그 job이 들어온 PR #34의 최신 commit 2f0cb5b의 run 50986037828, merge 뒤 `main` 5d13406의 run 50987714299, `main` 06ebcd3의 run 51254959052에서 success다 | BL-128 |
| P1-003D의 후속 | READY → 개발 task P1-003I | `gitexec.OK`는 git의 어떤 종료 code든 "없다"로 돌려준다(exit 128 포함). `configsync.New`는 `filepath.Abs`만 쓴다(link를 풀지 않는다) | BL-085, BL-086, BL-198. 증거 문서가 "알려진 한계"로 적은 넷은 받아들일지를 묻는다(BL-098, NEEDS_APPROVAL) |
| N26 | SCHEDULED, Medium, P2(P2 종료 전) → task P1-003F(TODO) | PR #45가 `main`에 들어왔다(dde676b). `AwaitConfig`와 ADR-034가 `main`에 있고 한계 12가 이 결함이다. task와 항목이 서로를 가리킨다 | BL-072 |
| N27 | NEEDS_APPROVAL, High, P3(P3 종료 전). task P1-003G(TODO)는 그대로 있다 | 같다. ADR-034 한계 15. 서버가 게시를 받는 규칙과 계약을 바꾸는 설계가 필요하다: 설계안(ADR)을 먼저 내고 설계 승인을 받은 뒤 구현한다(지시 22 §1). High이므로 풀리기 전의 gate 보고서마다 미해결로 적는다 | BL-073 |
| N46 | SCHEDULED, Low, 관련 모듈 변경 시(P3 종료 전 재평가) → task P1-003H(TODO) | 같다. 그 task의 수용 기준에 같은 함수의 빠진 test 둘(새 문맥 reviewer의 13차 low)이 더해져 있다 | BL-074 |
| OPS-005 | PARTIALLY_IMPLEMENTED, merge 때 승인 | `scripts/pr-audit.py`에 `MERGED_ELSEWHERE`가 0번 나온다. branch `agent/OPS-005-1`은 local에만 있다(00921a1) | BL-155 |
| OPS-007과 PR #37 | 최초 감사 때: PARTIALLY_IMPLEMENTED, High, merge 때 승인. 2026-12-24: PR #37이 `main`에 들어왔다(cb37a8b) | 최초 감사 때 PR #37은 OPEN·CONFLICTING(4bc268f)이었고 `docs/adr/ADR-032.md`가 `main`에 없었다. 2026-12-24: `main`에 ADR-032, OPS-007의 task 항목, 지시 6·7·8·10의 기록, `context/evidence/OPS-007/runner_unregistration.txt`가 있다. runner 등록은 0이다. `main` cb37a8b의 CI run 51471885521 성공. task OPS-007의 기록은 merge 전의 것이다(IN_REVIEW) | BL-151, BL-199, BL-200, BL-150 |
| 그 밖의 OPS 후속 | 항목마다 | OPS-008의 기록이 IN_REVIEW로 남아 있다. 첫 지시 §7의 문서 대조가 끝나지 않았다. `delivery`를 보는 검사가 없다 | BL-156, BL-158, BL-160, BL-201 |
| PR마다 연기된 low | 영역마다 묶어 등록했다 | 영역 조사가 PR 본문·증거 README·ADR의 열린 low를 `main`의 code에 대어 보았다. 고친 것은 VERIFIED_DONE, 한계로 적은 것은 ACCEPTED_LIMITATION, 남은 것은 module마다 묶어 개발 task에 넣었다 | members가 있는 항목 |
| ADR의 한계와 후속 | ADR마다 한 항목 | 소유자가 승인한 ADR의 한계는 ACCEPTED_LIMITATION으로 ADR마다 하나(승인의 자리를 적었다), 승인의 기록이 없는 ADR의 한계는 NEEDS_APPROVAL, 뒤 task가 메운 것은 VERIFIED_DONE·SUPERSEDED, 후속을 약속한 것은 따로 된 항목 | ACCEPTED_LIMITATION 16개 외 |
| Phase에서 넘긴 일 | P0→P1은 끝났다. P1→P2 이후는 SCHEDULED | P0 gate가 넘긴 열 가지는 `main`에 있다. 수용시험은 PASSED 1, PARTIAL 11, NOT_RUN 18이다(`evals/CASES.json`) | BL-001 외 |
| P1 gate 보고서 (PR #49, branch `agent/P1-GATE-4`) | 최초 감사 때에는 push되지 않은 local branch였다. 2026-12-24에 `main`에 들어왔다(124cfa4) | gate 보고서(`context/gates/P1_GATE.md`)와 기록의 수정이 `main`에 있다. gate는 통과가 아니다: task P1-GATE는 BLOCKED이고 P2에 들어가지 않았다. 보고서의 "알려진 제한사항"과 "사람이 정할 것", 그 리뷰가 남긴 low는 항목으로 있다 | BL-102, BL-210, BL-211, BL-101, BL-037, BL-202, BL-212 |

## 소유자의 승인이 필요한 것 (일괄)

### 시작하기 전에 결정이 필요한 것 (78)

권장안은 agent의 의견이다. 답이 오기 전에는 시작하지 않고 개발 task로 편입하지 않는다. 모두 NEEDS_APPROVAL이다(ADR-036 적용 세부 3). 목표 Phase가 P1인 28개는 지금 답할 수 있는 것이고, 나머지 50개는 뒤 Phase의 것(47)과 관련 module을 바꿀 때의 것(3)이다: 지금 답해도 되고, 답이 없으면 그 Phase의 계획을 세울 때 설계안과 함께 다시 모아서 묻는다(그때까지 그 Phase의 task 목록에 넣지 않는다). 받아들인 한계인지를 묻는 21개(BL-003, BL-004, BL-005, BL-040, BL-062, BL-098, BL-104, BL-105, BL-106, BL-125, BL-134, BL-143, BL-154, BL-159, BL-162, BL-169, BL-171, BL-172, BL-173, BL-186, BL-187: 3차 수정과 4차 수정에서 다시 연 것을 포함한다)은 BL-088의 물음 하나로 함께 답할 수 있다.

| ID | 우선순위 | 목표 Phase | 내용 | 왜 승인이 필요한가 | 권장 |
|---|---|---|---|---|---|
| BL-102 | High | P1 | P1 gate의 판정에 닿는 소유자의 결정 넷: 조건부 승인이 정책에서 인정되는가(P2 진입), P1-004B(#30) 승인의 읽기(Exit Criterion 13, ADR-029 결정 7 … | Phase 전환과 정책의 해석은 사람 승인이다(AGENTS.md "금지 그대로", POL-029). 넷 모두 gate의 판정에 닿는 결정이다: 조건부 승인의 인정, 승인의 기록을 어떻게 읽었는지의 확인, gate의 측정 범위, 미검증 항목을 한계로 받아들이는 것은 소유자만 정한다 | gate 보고서 초안의 권고를 따른다(members). 여기서 따로 답하지 않고 gate 보고서에서 한 번에 답한다. gate의 필수 항목을 backlog로 옮겨 지나가는 것이 아니다(ADR-036 결정 10): 묻는 자리는 gate 보고서이고 이 항목은 그 물음이 빠지지 않게 잡아 둔 것이다. gate 초안의 권고는 members에 있다. 2026-12-24(4차): main의 gate 보고서(124cfa4)에 줄마다 대어 다시 적었다(독립 리뷰 3차: 이 항목이 push되지 않은 초안을 가리키고 낡은 측정 상태를 적었다). 보고서 "사람이 정할 것"의 표가 "닿는다"고 적은 것만 이 항목에 두고 우선순위를 Medium에서 High로 고쳤다: 답이 없으면 gate의 판정과 P2 진입이 정해지지 않는다. "닿지 않는다"고 적은 것은 BL-211로, 다시 재는 일은 BL-210로 나눴다(묶음의 후보 줄은 최초 감사의 기록으로 이 항목에 남기고, 옮긴 구절은 source_acceptance의 moved에 적었다). 앞의 note의 "gate 보고서 초안의 권고를 따른다"는 초안 때의 글이다: 지금의 권고는 main의 보고서에 있다(5-1: 읽기를 확인한다, 5-2: 드는 것으로 보고 다시 잰다, 7: 보고서와 승인 대상을 한 번에 요청하고 답을 기다린다). |
| BL-165 | High | P1 | 둘째 Mac에서 Claude Code를 `-p`로 실행한 것은 orchestrator의 해석이다: 소유자의 확인이 기록에 없다 | `-p` 기본 비활성은 CLAUDE.md의 규칙이다(인증·보안 정책). CLAUDE.md를 고치면 gate 파일의 변경이다. / CLAUDE.md의 실행 규칙(gate 자체)에 대한 해석이다. 바꾸거나 예외를 두는 것은 명시 승인 대상이다. | 소유자가 그 Mac에서의 `-p` 사용 범위를 말로 정하고 그 원문을 기록한다. CLAUDE.md는 `-p`를 기본 비활성으로 둔다. 병렬 개발이 이 실행에 기대고 있고 ADR-020 C2의 일부를 먼저 답한 셈이 된다. CLAUDE.md의 문장을 고쳐야 하면 gate 파일의 변경이다. |
| BL-062 | Medium | P1 | 갱신 사슬의 총수명 상한(탈취된 key의 "최대 7일"이 갱신으로 바뀐다): 상한 없음(구현된 그대로)과 상한을 두는 대안 가운데 소유자가 고르는지 묻는다 | ADR-031 "승인받는 것" 5는 상한 없음(구현한 것)과 사슬 총수명 상한(대안) 가운데 고르기를 물었다. 소유자의 글은 "38 승인. merge 진행해줘."이고 5번을 따로 고르지 않았다(context/audits/2026-12-23_OWNER_APPROVALS_30_38.md: "소유자가 따로 고르지는 않았다"). 대안을 버린다는 소유자의 글이 아니다. 인증서의 수명에 관한 보안 결정이다 | 구현된 그대로 둔다(상한 없음. ADR-031의 요청이 적은 권고다: 폐기와 구성원 권한의 회수가 끝을 정한다). 상한을 고르면 그 길이, migration column, registry의 검사가 더해지고 그 날이 오면 PC마다 다시 등록한다: 따로 된 개발 항목으로 나눈다(인증서와 migration: 명시 승인 대상). 2026-12-24(4차): REJECTED에서 고쳤다. 닫은 근거를 registry 규칙 4의 글자에 대어 다시 읽었다(규칙 검사 R20, 독립 리뷰 3차): 근거로 옮긴 글이 스스로 "소유자가 따로 고르지는 않았다"고 적는다. reviewer 둘이 medium으로 낸 것이어서 등록으로 닫히지 않는다: 소유자가 고른 기록이 있어야 닫는다. BL-088의 물음에 모았다. |
| BL-134 | Medium | P1 | ADR-025의 한계(1·2·3·6·7과 본문 둘째 항목): 소유자가 받아들이는지 묻는다 | 소유자 지시 9 §3의 글은 "ADR-025에 따른 구현 및 설계 결정"과 gate 파일의 변경을 승인한다. 한계를 받아들인다는 글이 아니다(같은 절의 Linux Compose 문장은 검증하라는 지시다). 한계 2(렌더링의 시간과 출력에 한도가 없다)는 reviewer가 medium으로 낸 것을 한계로 적은 것이다 | 받아들인다(개발용 1인 로컬 배포라는 범위의 한계다). 한계 2를 받아들이지 않으면 렌더링 한도를 다시 넣는 항목으로 나눈다(scripts/compose.py: 검증 script). 2026-12-24(3차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거로 든 승인의 기록을 다시 읽었다: 그 기록이 스스로 적는 승인의 대상에 이 한계들이 없다(독립 리뷰 2차, ADR-036 적용 세부 8). 승인의 글이 한계에 닿는 것만 닫아 둔다. 2026-12-24(4차): ADR-025 한계 3의 줄은 PR #37(main cb37a8b)이 머리에 "2026-12-22에 바뀌었다: CI의 hosted runner에서 돈다"는 구절을 넣어 고쳤다(context/evidence/OPS-009/adr_limits_check.txt의 rewritten: 승인 때의 문장은 그 구절 뒤에 남아 있다). 이 항목이 묻는 것은 지금의 글이다. |
| BL-181 | Medium | P1 | registry와 task 목록의 어긋남을 거부하는 검사(scripts/validate_bundle.py)가 main에 없다: 검증 script의 변경이라 OPS-009에서 빼 따로 승인을 기다린다 | quality gate 변경(scripts/validate_bundle.py는 검증 script다): 소유자의 명시 승인이 필요하다. 지시 23 §12의 승인(정책의 문서 반영과 관련 지침 변경)이 검증 script의 변경까지 덮는지가 분명하지 않아 승인이 필요한 쪽으로 두었다(AGENTS.md: 애매하면 명시 승인) | 승인한다. 두 파일을 사람이 적는 ID로 잇기 때문에 검사가 없으면 어긋남이 쌓인다(main의 task 기록 여럿이 낡은 채 남아 있던 것과 같은 꼴이다). 검사는 기록의 꼴과 두 파일의 맞물림만 보고 제품 동작과 다른 gate를 바꾸지 않는다. 승인하면 branch `agent/OPS-009-2`의 PR이 독립 리뷰와 CI 뒤에 들어간다. `related_task`를 비워 둔다: task OPS-009B는 그 branch의 task 목록에 있고 이 branch에는 없다. 소유자가 이 물음에 답해 승인하면 그때 이 항목이 READY가 되어 그 task와 이어진다(답이 오기 전에는 NEEDS_APPROVAL이다: ADR-036 적용 세부 3. 그 branch의 registry 사본은 2026-12-24의 재분류 전의 것이어서, 승인되면 이 변경의 끝 위에 다시 만든다). 이 변경(OPS-009)의 두 파일은 그 검사를 한 번 돌려 통과했다(context/evidence/OPS-009/checks.txt). 같은 자리의 다른 제안: BL-158("validator가 delivery를 검사하지 않는다" 항목). |
| BL-211 | Medium | P1 | P1 gate 보고서가 묻는 결정 가운데 gate의 조건에 닿지 않는 것: Linux·Windows Worker의 실제 기기 smoke, 둘째 Mac의 Control Plane RSS, SSH … | 수용 시험의 판정(TRACEABILITY·CASES.json의 상태)과 미검증 항목을 한계로 받아들이는 것은 사람이 고른다(POL-029, gate 보고서 "gate 전에 남은 일" 6). 감사 도구의 NOT_VERIFIED를 기록으로 닫는 읽기는 검증 script의 판정의 해석이다 | gate 보고서의 권고를 따른다 — (2) P1의 한계로 받아들이고 Linux 실제 장비 smoke는 장비가 있을 때의 backlog로(BL-047), (5-3) backlog로 둔다, (5-4) 갈음하지 않는다: AT-004는 PARTIAL로 두고 남은 길은 BL-048·BL-184가 잡는다, (5-6) 읽기를 확인한다. AT-001은 판정 근거를 본 뒤 정한다. 2026-12-24(4차): BL-102에서 나눴다. gate의 판정에 닿는 결정과 닿지 않는 결정이 한 항목(Medium)에 묶여 있어 무엇이 gate를 막는지 가릴 수 없었다(독립 리뷰 3차). 가른 기준은 main의 gate 보고서의 표가 행마다 적은 "닿는가"다: agent의 판단이 아니다. BL-047와 BL-010의 실은 글에 있던 "소유자가 정한다"는 구절도 이 항목으로 옮겼다(개발 항목이 소유자의 결정을 수용 기준으로 지지 않게). |
| BL-003 | Low | P1 | ADR-004의 "미검증 / 위험"·구현 기록·개발 보조 도구에 적힌 한계와 경고: 소유자가 받아들이는지 묻는다 | ADR-004의 상태 줄은 "승인 (2026-12-19, 사용자가 제안 그대로 승인)"이다: 문서 전체의 승인이고 "미검증 / 위험"·구현 기록·개발 보조 도구의 줄을 받아들인다는 소유자의 글은 찾지 못했다. ADR-004에는 "승인받는 것"의 목록이 없다 | 받아들인다(의존성을 고정할 때 적은 경계이고 그 줄들은 승인이 가리키는 commit과 지금의 main에서 글자까지 같다: context/evidence/OPS-009/adr_limits_check.txt). 2026-12-24(4차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거를 registry 규칙 4의 글자에 대어 다시 읽었다(규칙 검사 R20, 독립 리뷰 3차): 근거가 상태 줄 하나였다. 상태 줄은 문서가 승인되었다는 것을 말하고 한계를 받아들였다는 것을 말하지 않는다. 규칙의 글자는 그대로 두었다: 문서 전체의 승인을 근거로 받아 주는 예외를 더하지 않았다(총괄 agent의 결정). 근거가 있는 그대로 적어 BL-088의 물음에 모았다. |
| BL-004 | Low | P1 | ADR-006의 한계(의도적으로 남긴 것) 2·4·6과 결정 5의 예외, 검증의 줄: 소유자가 받아들이는지 묻는다 | ADR-006의 상태 줄은 "승인 (2026-12-19, 사용자)"이다: PR #3 검토에서의 문서 전체의 승인이고 "한계 (의도적으로 남긴 것)"을 받아들인다는 소유자의 글은 찾지 못했다. ADR-006에는 "승인받는 것"의 목록이 없다 | 받아들인다(설계의 경계로 적힌 것들이고 그 줄들은 승인이 가리키는 commit과 지금의 main에서 글자까지 같다). 2026-12-24(4차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거를 registry 규칙 4의 글자에 대어 다시 읽었다(규칙 검사 R20, 독립 리뷰 3차): 근거가 상태 줄 하나였다. 규칙의 글자는 그대로 두었다: 문서 전체의 승인을 근거로 받아 주는 예외를 더하지 않았다(총괄 agent의 결정). 근거가 있는 그대로 적어 BL-088의 물음에 모았다. |
| BL-005 | Low | P1 | ADR-008의 한계 1–3과 결정 5(수용시험 기록 형식): 소유자가 받아들이는지 묻는다 | ADR-008의 상태 줄은 "승인 (2026-12-19, 사용자)"이다: 세부 형식을 실은 PR #6을 사용자가 merge했다는 기록이고 "한계"를 받아들인다는 소유자의 글은 찾지 못했다. ADR-008에는 "승인받는 것"의 목록이 없다 | 받아들인다(기록 형식의 경계이고 그 줄들은 승인이 가리키는 commit과 지금의 main에서 글자까지 같다). 2026-12-24(4차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거를 registry 규칙 4의 글자에 대어 다시 읽었다(규칙 검사 R20, 독립 리뷰 3차): 근거가 상태 줄 하나였다. 규칙의 글자는 그대로 두었다: 문서 전체의 승인을 근거로 받아 주는 예외를 더하지 않았다(총괄 agent의 결정). 근거가 있는 그대로 적어 BL-088의 물음에 모았다. |
| BL-040 | Low | P1 | ADR-033의 한계 1·2·4: 소유자가 받아들이는지 묻는다 | 소유자 지시 19 §1의 글은 "ADR-033의 승인 대상 전체"다. ADR-033 "승인받는 것" 1–3은 한계를 들지 않는다. PR #42의 승인 요청은 한계 2와 3을 알고 있다는 것을 따로 적었고(그 PR의 본문), 소유자의 승인을 적은 comment는 결정 1–3을 적는다: 한계 2는 요청에 이름이 있었으나 승인의 글에는 없고, 한계 1과 4는 어느 쪽에도 없다 | 받아들인다(WSS 대체 경로의 설계대로의 동작이고 두 Mac 실행에서 그대로 보였다). 2026-12-24(3차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거로 든 승인의 기록을 다시 읽었다: 그 기록이 스스로 적는 승인의 대상에 이 한계들이 없다(독립 리뷰 2차, ADR-036 적용 세부 8). 승인의 글이 한계에 닿는 것만 닫아 둔다. 2026-12-24(4차): 승인 요청과 승인의 글이 서로 다르게 적는 범위를 approval_reason에 그대로 적었다(독립 리뷰 3차의 low): 한계 2는 PR #42의 요청이 이름으로 들었고 승인의 comment는 결정 1–3을 적는다. 한계 1·4는 그 근거도 없다. 답을 받을 때 한계 2를 따로 본다. PR #42의 본문과 comment는 저장소 밖(GitHub)에 있다: 2026-12-24에 `gh pr view 42`로 읽었다(읽기 전용). 본문의 승인 요청 끝에 "그리고 ADR-033의 한계 2·3을 알고 받아들이는 것."이 있고, 소유자의 승인을 적은 comment는 소유자의 말을 "42 승인. merge 진행해줘."로 옮기고 그것을 "승인받는 것" 1–3의 명시 승인으로 기록한다고 적는다. 요청의 목록에 소유자가 항목마다 답한 것이 아니어서 닫지 않고 묻는다(registry 규칙 4). |
| BL-065 | Low | P1 | 남겨 둔 것의 정리: merge된 작업 branch와 옛 worktree, 복구 때 만든 backup ref 22개, OPS-003이 소유자의 기계와 GitHub에 남긴 것(volume, 도구 … | 기록이 소유자의 확인을 조건으로 적었고 ref 삭제는 되돌리기 어렵다. / 소유자의 기계와 계정에 대한 작업이다(권한 범위를 넘는 외부 시스템 작업). 지시 6이 삭제하지 말라고 했다. | backup ref는 복구 기록이 "소유자 확인 뒤에 지운다"고 적었으므로 확인을 받는다. 원격 branch는 쌓인 PR이 없음을 확인한 것만 지운다(base branch가 지워지면 쌓인 PR이 닫힌다). 소유자의 기계에 남은 것은 소유자만 지울 수 있다. 삭제는 되돌리기 어려운 일이라 묻는다. |
| BL-088 | Low | P1 | 승인 기록 없이 "제안"으로 남은 ADR의 상태 줄(ADR-009, 018의 결정 4–6, 021, 023, 024)과, 승인된 ADR-014–017의 한계 가운데 뒤 task가 메운 것에 그 … | 승인된 ADR 본문의 수정(PR #28·#32의 선례: 사용자 승인 항목) / 승인된 것으로 적는 일 자체가 소유자의 결정을 요구한다(gate인 운영 지침의 근거 ADR). / ADR의 승인 여부는 소유자만 확인할 수 있다. agent가 자기 변경의 승인을 적을 수 없다(AGENTS.md). | 소유자가 한 번에 확인한다. agent는 승인 기록 없이 상태 줄을 "승인"으로 고치지 않고, 승인된 ADR의 본문도 묻지 않고 고치지 않는다(PR #28·#32의 선례). 2026-12-24: 이 물음과 함께 답할 것이 일곱 있다(받아들인 한계인지를 묻는 Low: BL-162, BL-106, BL-125, BL-169, BL-098, BL-186, BL-187). 상태 줄이 "제안"으로 남은 ADR 가운데 승인의 기록이 main의 다른 자리에 있는 것은 그 기록을 근거로 한계를 닫아 두었다(ADR-021: task P1-004D의 delivery.approval, ADR-025·026·030: 소유자 지시 9, ADR-033: 소유자 지시 19 §1). 그 ADR들은 상태 줄만 고치면 된다. 승인의 기록을 찾지 못한 것은 ADR-009, ADR-018의 결정 4–6과 한계, ADR-023, ADR-024다. 2026-12-24(3차): ADR-025·026·030·031·033의 상태 줄은 PR #49(merge commit 124cfa4)가 main에서 승인과 그 근거로 고쳤다: 이 물음에 남은 상태 줄은 ADR-009, ADR-018의 결정 4–6, ADR-021, ADR-023, ADR-024다(ADR-024는 PR #30의 승인을 읽은 기록이 main에 생겼으나 그 읽기는 소유자의 확인 전이다: context/audits/2026-12-23_OWNER_APPROVALS_30_38.md). 함께 답할 것이 여섯 늘었다(받아들인 한계인지를 묻는 것: BL-173, BL-172, BL-159, BL-143, BL-134, BL-040). 승인의 기록이 스스로 적는 대상에 한계가 없는 것들이다. 2026-12-24(4차): 함께 답할 것이 여덟 늘었다: 문서 전체의 승인이나 항목별 답이 없는 요청 목록, "제안"인 ADR에 기대어 닫아 두었던 것(BL-003, BL-004, BL-005, BL-104, BL-105, BL-171), 소유자가 따로 고르지 않은 선택(BL-062: reviewer의 medium), 그리고 PR #37로 main에 들어온 ADR-032의 한계(BL-154). 앞의 note의 "ADR-021: task P1-004D의 delivery.approval을 근거로 한계를 닫아 두었다"는 이 변경으로 바뀌었다: 닫지 않고 묻는다. 묶음에 p0-doc-mismatches의 ADR-009·ADR-001·ADR-002 상태 줄과 gate 기록 묶음의 ADR-024 머리말 줄이 옮겨 왔다(상태 줄을 승인으로 고치는 것은 이 물음의 답이 먼저다). |
| BL-098 | Low | P1 | P1-003D의 증거가 한계로 적은 넷(절대 경로의 link, 말없는 "기록 없음", TOCTOU, Windows): 소유자가 받아들이는지 묻는다 | P1-003D의 증거 문서가 "알려진 한계"로 적은 넷이다. ADR의 글이 아니고 소유자가 받아들였다는 기록이 없다(P1-003D는 명시 승인 대상이 아니라고 보아 조건부 merge로 들어갔다) | 받아들인다(그 확인은 보안 경계가 아니라 잘못 쓴 경로를 알려 주는 장치다). 받아들이지 않으면 internal/worker의 경로 확인을 고치는 Low 항목으로 나눈다. 2026-12-24: ACCEPTED_LIMITATION에서 고쳤다. 받아들인 한계로 닫는 것은 소유자의 결정이나 승인된 ADR의 글이 근거로 있을 때뿐인데(ADR-036 적용 세부 8) 그 근거가 없었다. |
| BL-104 | Low | P1 | ADR-019의 한계 1·2·4·5·7·8·10·13·15·17·18(event 저장과 SSE): 소유자가 받아들이는지 묻는다 | ADR-019의 상태 줄은 소유자가 PR #21을 merge한 것을 "승인받는 것" 여섯 모두의 승인으로 읽었다고 적는다(소유자가 달리 말하면 고친다). 여섯째 가운데 다섯째가 "한계 1–19"이지만 항목별 답은 없었다: 요청의 목록에 있었다는 것이고 소유자가 한계를 받아들인다고 적은 글이 아니다 | 받아들인다(event 저장과 SSE의 결정의 귀결이다). 한계 8의 줄은 승인 뒤에 다시 쓰였다("(P1-004B)" → "P1-004B에서도 채우지 않았다…": context/evidence/OPS-009/adr_limits_check.txt의 rewritten): 승인 때의 문장이 온전히 남아 있지 않으므로 그 줄은 지금의 글로 묻는다. 2026-12-24(4차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거를 registry 규칙 4의 글자에 대어 다시 읽었다(규칙 검사 R20, 독립 리뷰 3차): 근거로 옮긴 상태 줄이 스스로 "승인으로 읽었다"고 적는다: 소유자가 항목마다 답한 기록이 아니다. 앞의 근거는 한계 8의 줄을 "구절이 덧붙었다"고 적었으나 다시 쓰인 줄이다(독립 리뷰 3차). 규칙의 글자는 그대로 두었다: 문서 전체의 승인을 근거로 받아 주는 예외를 더하지 않았다(총괄 agent의 결정). 근거가 있는 그대로 적어 BL-088의 물음에 모았다. |
| BL-105 | Low | P1 | ADR-021의 한계(2·3·4·7·8·9·12·14·15·17)와 P1-004D에서 결정으로 적은 화면의 동작: 소유자가 받아들이는지 묻는다 | ADR-021의 상태 줄은 아직 "제안"이다(BL-088이 그 줄을 묻는다). task P1-004D의 delivery.approval은 agent가 일곱 항목으로 승인을 요청했고 소유자가 PR #23을 merge했다고 적는다: 일곱째가 "한계 1–17"이지만 소유자가 항목마다 답한 기록은 없다 | 받아들인다(화면의 결정의 귀결이고 reviewer의 low를 결정과 한계에 그대로 적은 동작들이다). ADR-021의 상태 줄을 승인으로 고치는 물음(BL-088)과 함께 답한다. 2026-12-24(4차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거를 registry 규칙 4의 글자에 대어 다시 읽었다(규칙 검사 R20, 독립 리뷰 3차): 기대던 ADR의 상태 줄이 "제안"이고, 승인의 기록은 요청의 목록과 merge다. 규칙의 글자는 그대로 두었다: 문서 전체의 승인을 근거로 받아 주는 예외를 더하지 않았다(총괄 agent의 결정). 근거가 있는 그대로 적어 BL-088의 물음에 모았다. |
| BL-106 | Low | P1 | ADR-023의 한계 가운데 후속을 약속하지 않은 것(/settings/sync와 파일 목록 읽기): 소유자가 받아들이는지 묻는다 | ADR-023의 상태 줄이 "제안, 독립 검토 대기"다. PR #29는 소유자의 말("다끝났으면 머지도 진행해줘.")을 승인으로 읽어 agent가 merge했고, 그 읽기를 소유자가 따로 확인한 기록은 없다(task P1-004E의 delivery.approval) | 받아들인다(결정의 귀결이고 고치겠다는 약속이 없는 한계들이다). 2026-12-24: ACCEPTED_LIMITATION에서 고쳤다. 받아들인 한계로 닫는 것은 소유자의 결정이나 승인된 ADR의 글이 근거로 있을 때뿐인데(ADR-036 적용 세부 8) 그 근거가 없었다. |
| BL-125 | Low | P1 | ADR-024의 한계 가운데 후속을 약속하지 않은 것(한계 1–5, 7–9, 11, 13–16, 20과 결정 4): 소유자가 받아들이는지 묻는다 | ADR-024의 상태 줄이 "제안"이다. 소유자 지시 9 §5가 PR #30의 merge를 지시했지만 ADR-024 "승인받는 것"에 대한 승인의 글은 main에서 찾지 못했다(task P1-004B의 delivery.approval도 PENDING으로 적혀 있다) | 받아들인다. PR #30의 승인을 소유자가 확인하면 ADR-024의 상태 줄도 함께 고친다(BL-088). 2026-12-24: ACCEPTED_LIMITATION에서 고쳤다. 받아들인 한계로 닫는 것은 소유자의 결정이나 승인된 ADR의 글이 근거로 있을 때뿐인데(ADR-036 적용 세부 8) 그 근거가 없었다. 2026-12-24(4차): ADR-013 한계 6(접속 기록은 감사 기록이 아니다)의 줄을 BL-039에서 옮겨 왔다: 그 한계를 그대로 두기로 한 것이 이 항목이 묻는 ADR-024 결정 4다. |
| BL-143 | Low | P1 | ADR-026의 한계(1–6, 9, 10, 12, 14, 15, 17–22): 소유자가 받아들이는지 묻는다 | 소유자 지시 9 §4의 글은 "ADR-026의 승인 대상 1~10을 명시적으로 승인한다."이다. ADR-026 "승인받는 것" 1–10이 이름으로 드는 한계는 11과 13이고, 이 항목의 한계(1–6, 9, 10, 12, 14, 15, 17–22)는 그 열에 없다 | 받아들인다(결정의 값으로 적힌 한계들이다). 한계 3(복원 cluster의 PostgreSQL이 minor까지 같아야 한다)은 image의 pin을 올리는 PR이 옛 minor의 세트로 훈련을 함께 돌리는 조건으로 받아들인다. 2026-12-24(3차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거로 든 승인의 기록을 다시 읽었다: 그 기록이 스스로 적는 승인의 대상에 이 한계들이 없다(독립 리뷰 2차, ADR-036 적용 세부 8). 승인의 글이 한계에 닿는 것만 닫아 둔다. |
| BL-154 | Low | P1 | ADR-032의 한계 1–8(한계 8은 ADR-022에서 남는 한계다): 소유자가 받아들이는지 묻는다 (ADR-032는 PR #37로 main에 들어왔다) | ADR-032의 상태 줄은 승인이고 "승인"의 글은 소유자 지시 6 §7이 승인한 변경의 종류(workflow, runner에 관한 ADR과 정책, 검증 code, 문서, merge)를 든다. 한계 1–8을 받아들인다는 소유자의 글은 찾지 못했다: 승인의 기록이 스스로 적는 대상에 한계가 없다(registry 규칙 4) | 받아들인다(hosted runner라는 선택의 귀결이고 runbook과 위협 모델이 같은 것을 적는다). 한계 2(검사는 글자를 본다)의 좁히는 일은 BL-209가, 한계 7(Linux의 `make restore-test`)은 ADR-026의 제안이 따로 묻는다. 2026-12-24(4차): BLOCKED에서 고쳤다. 기다리던 조건(PR #37이 main에 들어와 ADR-032가 main의 글이 되는 것)은 cb37a8b로 채워졌다(ADR-036 적용 세부 6: 조건이 채워지면 곧 다시 가른다). 앞의 글은 "그때 받아들인 한계로 닫는다"였으나, 받아들인 한계로 닫는 것은 소유자의 글이나 승인된 ADR의 승인 목록이 그 한계를 들 때뿐이다(registry 규칙 4): 그 근거가 없어 닫지 않고 BL-088의 물음에 모았다. |
| BL-159 | Low | P1 | ADR-029의 한계(2·3·5–12)와 OPS-006에서 Codex가 "미뤄도 된다"고 한 감사 도구의 low: 소유자가 받아들이는지 묻는다 | ADR-029의 상태 줄이 승인의 대상을 "승인받는 것" 1–3으로 적는다: 한계는 그 셋에 들어 있지 않다. PR #31이 더한 한계의 문장은 소유자가 그 PR을 승인한 것이고(소유자 지시 9), Codex CLI가 "미뤄도 된다"고 한 low를 한계로 받아들인다는 글은 따로 없다 | 받아들인다(모두 감사 도구가 안전한 쪽으로 틀리는 경우로 적혀 있다). 받아들이지 않는 것은 scripts/pr-audit.py를 고치는 항목으로 나눈다(검증 script: 그 PR은 명시 승인 대상). 2026-12-24(3차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거로 든 승인의 기록을 다시 읽었다: 그 기록이 스스로 적는 승인의 대상에 이 한계들이 없다(독립 리뷰 2차, ADR-036 적용 세부 8). 승인의 글이 한계에 닿는 것만 닫아 둔다. |
| BL-162 | Low | P1 | ADR-018의 한계 2–6과, PR #18(운영 지침의 도입)이 독립 리뷰 없이 들어간 것: 소유자가 받아들이는지 묻는다 | ADR-018의 상태 줄이 결정 4–6과 한계를 "제안 (승인 필요)"로 적는다: 소유자가 받아들였다는 기록이 없다. PR #18이 독립 리뷰 없이 들어간 것도 받아들인 것으로 적을 근거가 없다 | 받아들인다(한계 2–6은 지금의 운영 방식이 실제로 기대고 있는 조건이다). PR #18의 독립 리뷰는 BL-023의 결정(ADR-018 전의 PR의 소급 리뷰)과 함께 답한다. 2026-12-24: ACCEPTED_LIMITATION에서 고쳤다. 받아들인 한계로 닫는 것은 소유자의 결정이나 승인된 ADR의 글이 근거로 있을 때뿐인데(ADR-036 적용 세부 8) 그 근거가 없었다. |
| BL-169 | Low | P1 | ADR-020의 한계 2–4: 소유자가 받아들이는지 묻는다 | ADR-020의 상태 줄은 그 PR의 merge로 확정하는 것을 "결정 1–8의 기록과 그 문서 반영"으로 한정한다: 한계 2–4를 소유자가 받아들였다는 글이 없다 | 받아들인다(한계 2–4는 지시를 좁게 읽은 쪽의 문장이다: 경계는 agent가 판단하되 애매하면 실질적인 것으로 본다, 다른 provider의 리뷰도 AI의 리뷰다, 전환 뒤에도 독립 리뷰 둘은 그대로다). 2026-12-24: ACCEPTED_LIMITATION에서 고쳤다. 받아들인 한계로 닫는 것은 소유자의 결정이나 승인된 ADR의 글이 근거로 있을 때뿐인데(ADR-036 적용 세부 8) 그 근거가 없었다. |
| BL-171 | Low | P1 | ADR-022의 한계 가운데 남는 것(1·7·8: ADR-032의 한계 1·2·4로 이어진다): 소유자가 받아들이는지 묻는다 | ADR-022의 상태 줄이 소유자의 명시 승인으로 이름한 것은 결정 7(권한 위험)과 결정 8(시간 한도)이다. "승인받는 것" 4(한계 1–10)는 요청의 목록에 있었을 뿐이고 한계 1·7·8을 받아들인다는 소유자의 글은 없다 | 받아들인다. ADR-022는 2026-12-22에 ADR-032로 대체되었고(상태 줄: 대체됨) 이 셋은 hosted runner에서도 같은 꼴로 남아 ADR-032의 한계 1·2·4로 이어진다: BL-154와 함께 답한다. 2026-12-24(4차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거를 registry 규칙 4의 글자에 대어 다시 읽었다(규칙 검사 R20, 독립 리뷰 3차): 규칙 검사 R20은 이 항목을 걸지 않았다(근거의 줄이 "승인받는 것" 아래에 있고 ADR의 상태가 승인이었다): 요청의 목록에 있었다는 것과 소유자가 그것에 답했다는 것을 검사가 가르지 못한다. 독립 리뷰 3차가 짚었고 글을 읽어 다시 열었다. 규칙의 글자는 그대로 두었다: 문서 전체의 승인을 근거로 받아 주는 예외를 더하지 않았다(총괄 agent의 결정). 근거가 있는 그대로 적어 BL-088의 물음에 모았다. |
| BL-172 | Low | P1 | ADR-027의 한계 1–4: 소유자가 받아들이는지 묻는다 | ADR-027의 상태 줄이 승인의 대상을 "승인받는 것" 1–2로 적는다: 결정과 적용 세부다. 한계 1–4는 그 둘에 들어 있지 않다 | 받아들인다(ADR-035의 한계와 같은 종류다: reviewer 둘 다 AI이고 한 provider가 멈추면 리뷰가 멈춘다). 2026-12-24(3차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거로 든 승인의 기록을 다시 읽었다: 그 기록이 스스로 적는 승인의 대상에 이 한계들이 없다(독립 리뷰 2차, ADR-036 적용 세부 8). 승인의 글이 한계에 닿는 것만 닫아 둔다. |
| BL-173 | Low | P1 | ADR-035의 한계 1–5: 소유자가 받아들이는지 묻는다 | ADR-035의 상태 줄이 승인의 대상을 결정 1–9로 적는다(소유자 지시 20의 기록). 한계 1–5를 받아들인다는 소유자의 글을 찾지 못했다 | 받아들인다(다섯 모두 리뷰가 AI 둘의 읽기라는 데서 오는 한계이고 지금의 운영 방식이 실제로 기대는 조건이다). 2026-12-24(3차): ACCEPTED_LIMITATION에서 고쳤다. 닫은 근거로 든 승인의 기록을 다시 읽었다: 그 기록이 스스로 적는 승인의 대상에 이 한계들이 없다(독립 리뷰 2차, ADR-036 적용 세부 8). 승인의 글이 한계에 닿는 것만 닫아 둔다. |
| BL-186 | Low | P1 | ADR-009의 위험 3–6과 P1-000 증거의 미대조 항목: 소유자가 받아들이는지 묻는다 | ADR-009의 상태 줄이 "제안 (사용자 승인 대기)"다: 소유자가 받아들였다는 기록이 없다. P1-000 증거의 항목은 ADR의 글이 아니다 | 받아들인다(같은 문장이 승인된 ADR-004 위험 2에도 있다: 라이선스는 SPDX 표기다). 2026-12-24: BL-003에서 나눴다(그 항목에는 승인된 ADR-004의 것만 남겼다). 최초 감사의 후보 p0:adr004-adr009-accepted에서 온 줄이다. |
| BL-187 | Low | P1 | ADR-034의 한계 1·3·6·7·8·11·13과 결정 7의 느린 look: 소유자가 받아들이는지 묻는다 | ADR-034의 상태 줄은 "승인된 범위 안의 결정"이다(요구사항의 정의는 소유자의 결정, 방법은 지시 19 §2·§3·§6의 범위 안에서 agent가 정했다). 소유자가 이 한계들을 받아들인다고 적은 글이 없다 | 받아들인다(모두 주기의 확인이 덮거나 늦는 쪽으로 틀리고, 30초의 산수는 두 Mac의 측정으로 확인했다). 받아들이지 않는 것이 있으면 그것을 P2의 "설정 동기화의 성능과 호환성" 항목으로 나눈다. 2026-12-24: BL-099에서 나눴다. 최초 감사의 후보 sync_gate:adr-034-accepted-limits에서 온 줄이다. |
| BL-200 | Low | P1 | ADR-032에서 agent가 정한 것 다섯(job 나누기와 check 이름, cache 저장 규칙, 더한 검사, fork run 승인 설정의 상향, 제한 시간의 값): 소유자가 되돌릴 수 있다고 … | 지시가 글자로 정하지 않아 agent가 정한 다섯이다: 소유자만 확인하거나 되돌릴 수 있다. 그 가운데 넷은 CI의 구성 곧 품질 gate이고 하나는 저장소 설정이다 | 다섯을 그대로 확인한다(넷은 PR #36으로 이미 main에서 동작한다). P1 gate의 재판정 보고와 함께 답한다(2026-12-24까지는 "PR #37의 승인 때 함께 답한다"고 적었다: 그 PR은 이 답을 기다리지 않고 main에 들어왔다). 2026-12-24: BL-151에서 나눴다(소유자의 결정이 먼저인 것을 개발이 진행 중인 항목에 섞지 않는다: ADR-036 적용 세부 3). 2026-12-24(지시 26): 소유자 지시 26 §1이 PR #37의 merge를 조건과 함께 승인했다. 그 글은 이 다섯을 이름으로 들지 않아 이 물음이 그 승인으로 답해졌는지는 정해지지 않았다: 그대로 열어 두고 총괄 agent에 알렸다(지시 26 §4: "이번 결정으로 해결되는 승인 항목은 반복 요청하지 않는다"에 드는지의 판단). 2026-12-24(4차): PR #37은 2026-12-24T00:19:35Z에 main에 들어왔다(squash merge cb37a8b. 그 tree가 리뷰받은 head 53eb69b와 같다는 것과 마지막 회차의 판정은 총괄 agent가 전했다: 53eb69b에서 Codex CLI PASS(열린 것은 low L6뿐), 새 문맥 Claude PASS, CI run 51469372667 성공. 같은 판정이 PR #37 본문의 "독립 리뷰" 표에 있다). 그 merge는 이 물음의 답을 기다리지 않았다: 총괄 agent의 결정이다(소유자 지시 26 §1이 그 PR의 merge를 조건과 함께 승인했고, 다섯 가운데 넷은 이미 main에서 돌고 있었다. registry가 소유자의 글보다 엄해서 승인된 merge를 막지 않는다). 이 물음은 `decision`으로 열려 있다: 지시 26 §1의 글은 다섯을 이름으로 들지 않고, ADR-032는 "사용자가 되돌릴 수 있다"고 적는다. 앞의 note의 "PR #37의 승인 때 함께 답한다"는 지나간 때다: gate의 재판정 보고와 함께 묻는다. 제한 시간의 값은 앞에서 적은 것(10/15/10/15/10분)에서 바뀌었다: 지금의 값을 줄로 더했다. |
| BL-023 | High | P2 | ADR-018 전에 merge된 PR #1–#17(RLS, 로그인·세션, 역할, 내부 CA·인증서, mTLS gateway, 설정 저장소와 동기화)은 독립 리뷰를 받은 적이 없다 | ADR-018의 적용 범위("현재 진행 중인 Task부터")를 넓히는 일이고 리뷰 사용량이 든다(새 비용의 가능성). 소급 리뷰는 어느 기록도 약속하지 않았다 | 한다. 범위는 보안 경계부터(internal/identity·authz·tenant와 migration 00001–00003, internal/enrollment·keyfile과 gateway의 peer 확인, internal/configspec과 configrepo의 서명·검사, configsync의 적용·제안). 한 번에 하지 않고 module마다 backlog task로 나눠 P2 동안 20%의 몫으로 한다. 승인이 필요한 까닭: ADR-018의 적용 범위("진행 중인 task부터")를 넓히는 일이고 사용량이 든다. |
| BL-161 | High | P2 | main에 GitHub의 보호 규칙이 없다: 켜는 것은 소유자의 결정 (ADR-018 한계 1, ADR-020 C5, ADR-029 한계 4) | 보안·권한 모델과 대상 branch의 보호 규칙에 대한 결정이다. 저장소 설정은 소유자의 것이다(권한 범위를 넘는 외부 시스템 작업). / 같다. | 필수 CI check를 먼저 켠다(계정이 하나여도 된다). 필수 리뷰의 방식은 C2의 답과 함께 정한다. 2026-12-23의 조회에서 main은 보호되어 있지 않고 ruleset도 없다. 조건부 merge의 조건 아홉은 지금 agent의 절차로만 지켜진다: PR #36이 리뷰 전에 main에 들어간 일은 이 통제가 없어 가능했다. 전환 gate의 TG-09는 이 답 없이는 BLOCKED다. 저장소 설정은 소유자의 것이다. |
| BL-164 | High | P2 | ADR-020 C2: Orchestrator가 provider를 사람 없이 실행하는 길 (대화형만 / 공식 허용이 확인된 무인 surface / API key profile과 예산) | 인증·과금 경로와 `-p` 기본 비활성 정책에 닿는 결정이다(보안·인증 정책, 새 비용 가능성). / provider 선택과 실행 surface는 소유자 결정이다(ADR-020). | P2-002·P2-003의 실제 검증 결과를 보고 정한다(지금 답할 것이 아니다). 답이 없으면 전환 gate의 TG-01–TG-04가 BLOCKED다. 인증·과금 경로와 `-p` 기본 비활성 정책에 닿는다. |
| BL-184 | High | P2 | 소유자의 장비에서 gateway의 listener를 LAN에 여는 검증(AT-004의 직접 연결 단계)을 해도 되는가: 사전 허락이나 격리 환경이 필요하다 | 소유자의 장비에서 인증을 받는 listener를 loopback 밖(LAN)에 노출하는 것은 승인된 구성(ADR-025)을 벗어나는 보안 경계의 변경이다. 권한 범위를 넘는 작업이어서 알리는 것으로 대신할 수 없다 | (가) 검증하는 동안만, 사설 LAN 주소 하나에, 방화벽으로 둘째 Mac의 주소만 받게 열고 끝나면 닫는다. 소유자가 원하지 않으면 (다)로 두고 AT-004의 PARTIAL을 유지한다. 2026-12-24의 독립 리뷰에서 등록했다(task P1-001G의 "알리고 한다"를 고친 것). |
| BL-015 | Medium | P2 | Phase gate 미충족 시 착수 금지를 자동으로 강제하는 장치가 없다 (AT-029) | 검증 script(scripts/validate_bundle.py)의 변경 | 지금은 절차와 gate 보고서로 지킨다(AT-029는 PARTIAL로 둔다). validator가 `gate.next_phase_allowed`와 `phase`를 대어 보게 하는 작은 검사를 P2 초에 제안한다: 검증 script와 품질 gate의 변경이라 사용자의 결정이 먼저다. |
| BL-017 | Medium | P2 | 이후 Phase에 도입할 의존성(ADR-004 표 C)과 Phase 진입 때의 의존성·공식 문서 재검증 | 새 외부 기술과 의존성의 도입이다(지시 23 §6). Phase마다 도입할 것과 exact version, 라이선스(Neo4j GPL-3.0, Redis)를 의존성 ADR로 승인받은 뒤에 들인다 | 지금은 정하지 않는다. 각 Phase에 들어갈 때 그 Phase의 의존성 ADR(P1-000의 꼴)을 내고 소유자가 승인한다. 재검증(버전·라이선스·공식 문서의 대조)은 그 ADR을 쓰는 일이라 승인 전에 할 수 있다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-024 | Medium | P2 | ADR-007 한계 가운데 남은 것: WS terminal 계약, 내지 않는 event type의 schema, SPDX 표기만 본 라이선스 | WS terminal attach 계약은 CONTRACTS 명세가 별도 명세와 승인을 요구한다(기존 정책이 명시적으로 승인을 요구하는 경우). 섞인 항목이라 무거운 쪽을 전체에 적용했다 | 지금은 정하지 않는다. terminal을 쓰는 task(P2의 PTY)를 계획할 때 계약 명세를 내고 승인을 요청한다. event type의 data schema처럼 승인이 필요 없는 부분은 그것을 내는 task가 자기 수용 기준으로 가져가고, 그때 이 항목을 나눈다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-033 | Medium | P2 | 로그인이 그 브라우저가 가지고 있던 세션을 끝내지 않는다 (사용자 결정 대기) | 인증·세션 동작의 변경 / 인증·세션 처리의 변경 | 로그인이 성공하면 그 요청이 들고 온 옛 세션을 끝낸다. 인증·세션 동작의 변경이라 소유자의 결정이 먼저다(PR #23 "사용자가 정해야 하는 것"). |
| BL-045 | Medium | P2 | 실제 macOS Keychain과 Linux Secret Service에서 Worker key의 보관과 갱신을 돌려 본 적이 없다 (ADR-013 한계 15) | 비밀 접근(소유자 PC의 login keychain). AGENTS.md는 비밀 접근을 승인 없이 금지한다 / 비밀 처리: 사용자의 login keychain에 항목을 만들고 지우는 실행(ADR-013 한계 15가 묻지 않고 하지 않은 일) | 둘째 Mac의 login keychain에서 시험 항목을 만들고 지우는 실행을 허락한다(P2의 "기존 Worker 안정성"). 기본값 `--key-storage auto`가 실제로는 한 번도 돌지 않은 길이다. 비밀 접근이라 묻지 않고 하지 않았다. |
| BL-049 | Medium | P2 | aeos-worker를 OS service(launchd user agent, systemd user unit)로 등록하는 것이 없다: DEPLOY 명세의 P1 문장에 있고 P1 계획에는 없었다 … | 착수 전에 결정이 필요하다: 명세에는 있으나 P1 계획에 없던 기능을 어느 Phase의 task로 둘지(새 task의 등록), 그리고 사용자 계정에 service를 등록하는 동작의 설계다 | (가). 명세에 있는 기존 요구사항이지만 P1 계획에 없었고 P1 gate가 이것을 요구하는지가 걸려 있어 묻는다: gate의 필수 항목이라면 backlog로 넘겨 지나갈 수 없다(ADR-036 결정 10). 사용자 계정에 service를 등록하는 동작의 설계도 그때 정한다. |
| BL-055 | Medium | P2 | 공개 저장소에 남은 개인 경로: main의 증거 파일 30개에 home directory의 절대 경로가 있고, 원격 branch의 앞선 commit에는 가리기 전의 파일이 있다 | 원격 branch 삭제·이력 제거(되돌리기 어려운 외부 시스템 작업, force push 금지와 닿는다) | main의 증거 파일은 가리는 commit을 더하고(기록 정합 task에서, 증거의 뜻은 바꾸지 않는다), 이력과 PR ref에 남는 것은 받아들인 한계로 적는다. force push와 이력 다시 쓰기는 하지 않는다. 증거 파일을 고치는 것 자체가 기록의 변경이라 묻는다. |
| BL-059 | Medium | P2 | ADR-031의 제안(승인 전) 가운데 새 기록·새 계약·RLS가 필요한 것 다섯: 접속 주소의 기록과 알림, 인증서 거절의 감사 기록, 다음 pin을 받은 Worker의 화면, 감사 행과 인증서 … | DB migration(worker_sessions column 또는 감사 target), 인증·세션 기록의 변경, 새 제품 요구사항(알림), 접속 주소의 보관 / 소유자가 승인한 결정(ADR-024 결정 4)의 변경, RLS 정책 변경(audit_log 쓰기), 감사 schema / 공개 계약(worker.proto·OpenAPI)의 추가와 DB migration, 새 화면(제품 요구사항) / 소유자가 승인한 결정(ADR-024의 감사 내보내기 범위)의 변경, 감사 자료를 읽는 새 길(권한·RLS), 공개 계약의 추가일 수 있다 / 인증서 폐기의 새 운영 경로(인증·인증서), FORCE RLS 표를 읽는 새 길, 소유자의 선택이 남은 항목(승인받는 것 1) | (1) 감사 행과 인증서 행을 읽는 지원된 길과 (2) 남은 인증서를 하나씩 폐기하는 운영 명령을 P2에서 먼저 한다 — key 복사가 의심될 때의 진단이 지금은 "증거 없이 모두 폐기"뿐이다. 접속 주소의 기록(개인 정보가 될 수 있다)과 거절의 감사 기록(ADR-024 결정 4의 변경, RLS)은 P3의 다중 Worker 운영 설계 때 정한다. 다음 pin의 화면은 Enhancement로 둔다. 모두 migration·RLS·공개 계약의 추가나 승인된 결정의 변경이다. |
| BL-060 | Medium | P2 | ADR-031의 제안(승인 전) 가운데 Worker의 key 처리를 바꾸는 것 둘: 쓰는 key를 지금 읽지 못할 때 기다리며 다시 묻기, lock을 건 directory의 handle에서 파일 … | 인증서·비밀 처리(Worker key를 읽지 못할 때의 fail-closed 동작)와 승인된 ADR-031 결정 4·한계 14의 변경 / 인증서·비밀 처리: Worker의 private key 파일과 인증서 파일을 여는 길(keyfile, enrollment)을 모두 바꾼다. dirlock과 설정 follower 쪽만이면 호환되는 견고성 수정이다 | 기다리며 다시 묻기는 실제 Keychain 검증의 결과(잠긴 keychain의 실제 오류 꼴)를 본 뒤 P2에서 정한다 — OS service로 도는 Worker가 화면 잠금 뒤에 내려가는지가 걸려 있다. openat은 Windows Worker를 다루게 될 때까지 받아들인 한계로 둔다(ADR-031 한계 18). 둘 다 승인된 ADR-031 결정 4·한계의 변경이고 private key 파일을 여는 길을 바꾼다. |
| BL-079 | Medium | P2 | 설정 저장소는 자라기만 한다: gc도 scope별 크기 한도도 disk 감시도 없고, 위협 모델은 없는 task P1-007을 가리킨다 | scope별 한도는 게시를 거부하는 새 제품 동작이고 revision 보존 정책에 닿는다(지표와 task 등록만이면 승인 대상이 아니다) | P2에서 저장소 크기의 지표와 경고를 먼저 두고(승인 대상 아님), scope별 한도(게시를 거부하는 새 동작)와 주기 gc의 방침은 ADR로 소유자가 정한다. 위협 모델 34번이 가리키는 P1-007은 없는 task다: 이 항목으로 바꿔 가리킨다(기록 정합 task). |
| BL-081 | Medium | P2 | 공용 scope에 게시할 client 도구가 없다 | 새 제품 기능(새 CLI 인증 경로 또는 새 API)이다 | P2에서 adapter가 두 scope의 우선순위를 정할 때 owner·admin이 directory를 공용 scope로 게시하는 CLI 명령을 함께 설계한다. 새 CLI 인증 경로이거나 새 API라 소유자의 결정이 먼저다. |
| BL-110 | Medium | P2 | CI에 job을 더하는 제안 둘: 브라우저 test를 WebKit·Firefox로 넓히기(지금은 Chromium 하나), 복구 훈련을 CI의 job으로 두기 | quality gate 변경(.github/workflows/ci.yml의 browser 설치와 e2e 범위) / quality gate 변경(.github/workflows/) | WebKit을 먼저 더한다(Safari가 EventSource의 재접속에서 가장 다르다). 복구 훈련의 job은 지금도 통합 test job 안에서 돌므로 Low다. 둘 다 `.github/workflows/`의 변경(품질 gate)이고 CI 시간이 는다. |
| BL-111 | Medium | P2 | 접근성을 도구와 보조 기술로 확인하지 않았다 | 승인된 ADR에 없는 새 의존성(접근성 검사 도구) | axe 계열의 자동 검사를 e2e에 더하고(승인된 ADR에 없는 새 개발 의존성이라 묻는다) VoiceOver로 로그인·폐기·복원을 한 번 해 본다. UI 명세가 keyboard·focus·label을 요구한다. |
| BL-113 | Medium | P2 | "나는 이 사람·tenant라고 알고 있다"를 요청에 싣는 보호는 복원에만 있다 | 상태를 바꾸는 모든 browser API 요청에 기대하는 user·tenant를 요구하는 것은 인증·세션 처리의 규칙을 넓히는 일이다(보안·인증 정책의 변경). 지금은 복원 하나에만 있다(ADR-023). 애매해서 무거운 쪽으로 적었다 | 넓힌다(선택 header로 호환되게). 계약에 더하는 꼴과 거부의 답(409)을 ADR로 내고 승인을 요청한다. 복원에 있는 보호는 main에 그대로다(일부 구현). 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-117 | Medium | P2 | 검증 실패의 감사 기록을 찾는 읽기가 tenant의 감사 기록을 훑는다: (tenant_id, action, target) 색인이 없다 | database migration(audit_log 색인)이다(지시 23 §6) | 승인한다. 색인 하나를 더하는 migration이고 Down이 색인을 지운다. 감사 기록의 내용과 hash chain은 바꾸지 않는다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-155 | Medium | P2 | OPS-005: 쌓은 PR이 main이 아닌 branch로 merge되는 일의 재발 방지 — 감사 도구의 판정과 기록 꼴(ADR-029 결정 10)이 main에 없다 | ADR-029의 상태 줄이 결정 10(main이 아닌 branch로 merge된 PR의 판정과 기록)을 승인의 범위 밖으로 적는다: "그 승인의 범위 밖"이고 "OPS-005로 따로 제안해 승인을 받는다". scripts/pr-audit.py(검증 script)와 승인된 ADR-029의 글을 바꾸는 제안이다(지시 23 §6: 기존 품질 gate의 변경) | 승인한다(셋째 지시 8절의 재발 방지 가운데 도구가 맡는 부분이고, 지금은 #24·#26이 계속 NOT_VERIFIED로 나와 gate 때마다 손으로 대조한다). 2026-12-24: `merge`에서 `decision`으로 고쳤다. 내용이 이미 승인되어 있다고 적었으나 승인의 기록이 결정 10을 범위에서 뺐다(독립 리뷰 2차). 승인된 결정 아홉 안에 드는 부분이 이 항목에 있는지 보았다: 없다. 9차의 low 다섯은 결정 10의 code(main에 없다)에 대한 것이고, #24를 #29가 대체했다는 기록은 결정 10의 기록 꼴이 있어야 쓸 수 있다. 그래서 나누지 않았다. task OPS-005는 이 registry 전에 있던 제안 task다(수용 기준: "제안을 ADR로 내고 승인받는다"). 그 task가 하는 일이 이 물음을 내는 것이어서 related_task를 그대로 둔다: registry의 exceptions에 적었다. |
| BL-158 | Medium | P2 | validator가 task의 `delivery`를 검사하지 않는다: '따로 제안한다'고 적고 제안이 없다 | quality gate 변경(scripts/validate_bundle.py는 검증 script다): merge에 소유자의 명시 승인이 필요하다. | 한다. `delivery`가 낡은 채 남은 task가 여덟이었다: 사람이 지키는 규칙만으로는 어긋난다. DONE인 task는 merged와 main_verified가 YES이고 IN_REVIEW인데 merged YES인 모순을 거부하는 작은 검사다. 검증 script의 변경(품질 gate)이라 제안으로 올린다. ADR-029가 "따로 제안한다"고 적고 제안한 적이 없다. |
| BL-183 | Medium | P2 | 빈 default ACL 항목이 backup의 대조에 보이지 않는다(B-M5): 고치려면 inventory의 형식이 바뀌어 그 전에 봉인한 세트를 거부할 수 있다 | 그 전에 봉인한 세트를 거부할 수 있는 형식의 변경이다(breaking change)이고 DB 권한의 대조 범위를 바꾼다(승인된 ADR-026 "승인받는 것" 7의 연장). 소유자 지시 9 §4는 P1-004J를 그 승인 범위와 구분했다 | 형식 version을 올리고 옛 version의 세트는 옛 규칙으로 계속 읽는다(거부하지 않는다). 실제 운영 세트는 아직 없다. 2026-12-24: BL-141(task P1-004J)에서 나눴다. task P1-004J는 이 변경을 하지 않는다. 최초 감사의 후보 backup:p1-004j-inventory-and-checks의 J-2 줄을 옮겨 왔다. |
| BL-194 | Medium | P2 | 세 번째 provider를 독립 리뷰의 역할에 넣는 것은 C1의 답과 P2의 검증 뒤다 | 독립 리뷰의 reviewer 지정과 provider의 승인 범위를 바꾸는 것은 승인된 ADR-027(소유자의 결정)의 변경이고 품질 gate의 변경이다 | 지금은 정하지 않는다. P2-004의 아홉 항목 검증이 끝난 뒤 그 결과와 함께 소유자가 정한다. 그때까지 승인된 reviewer는 Claude Code와 Codex이고 Antigravity의 추가 검토는 필수 리뷰를 대신하지 않는다(지시 14). 2026-12-24: BL-168에서 나눴다. |
| BL-016 | Low | P2 | AI 지침 파일(AGENTS.md·CLAUDE.md·GEMINI.md)의 동기화를 검증하는 수단이 없다 | 검증 script와 AGENTS.md·CLAUDE.md·GEMINI.md·prompts/의 변경 | 검사 도구를 만들지 않고, 지침 문서를 바꾸는 PR의 독립 리뷰가 세 파일의 정합을 본다. GEMINI.md의 이름과 P2 prompt의 "Gemini CLI"는 ADR-020 C1의 답이 main에 들어온 뒤 한 번에 고친다(`prompts/`는 gate 파일). |
| BL-028 | Low | P2 | POLICY_REGISTRY의 implementation이 30개 모두 not_started다 | policies/의 변경 | `policies/`는 사용자 결정의 원본이라 agent가 고치지 않는다. 구현 상태는 `evals/CASES.json`과 TRACEABILITY가 말하므로 이 필드를 지우거나 "TRACEABILITY를 본다"로 바꾸는 것을 소유자가 정한다. |
| BL-032 | Low | P2 | 만료된 세션·설정 code·enrollment code·idempotency 기록을 치우는 주기 작업과 보존 정책이 없다 (폐기된 Worker·인증서 기록의 보관 기간 포함) | 보존 정책(되돌리기 어려운 삭제)과 db/migrations의 권한 변경 / 보존 정책(새 제품 요구)과 tenant를 가로지르는 삭제 권한(권한 모델·DB migration) / 권한 모델의 변경(tenant를 가로지르는 삭제 권한)과 되돌릴 수 없는 데이터 삭제의 정책이다: ADR-025가 스스로 별도 승인을 요구한다. 착수 전에 결정이 필요하다 | 보존 기간(예: 만료 뒤 30일)과 지우는 주체를 소유자가 정한다. 삭제 권한을 주는 migration과 주기 작업은 그 뒤의 task다(migration이라 merge에도 명시 승인). ADR-025가 "별도 승인 전까지 보류"로 적었다. |
| BL-034 | Low | P2 | ADR-004 표 B와 DEPLOY 명세가 정한 sqlc·koanf를 쓰지 않는다 | 승인된 기술 스택 목록(ADR-004, DEPLOY 명세)의 변경 | 쓰지 않는 지금의 상태를 ADR에 적어 ADR-004 표 B와 DEPLOY 명세를 맞춘다(쓰기로 하면 새 의존성의 도입이다). 어느 쪽이든 승인된 기술 stack 목록의 변경이다. |
| BL-054 | Low | P2 | 개발 Compose(make dev-up)에는 `--gateway-wss`를 켤 길이 없다 | Compose 구성 검사(scripts/compose.py의 허용 목록 = 검증 script)와 배포 정의의 변경, gateway 노출의 기본값 | 선택 변수로 켜고 기본은 끈다. Compose 구성 검사의 허용 목록(검증 script)과 gateway 노출의 기본값에 닿으므로 방식을 소유자가 정한다. P1-001C의 남은 low 둘은 Worker·gateway의 test 항목에 있다. |
| BL-205 | Low | P2 | OpenAPI lint 규칙 oas3-missing-example을 켤지: 소유자의 결정 (예시가 채워진 뒤) | 검증 target의 설정을 바꿔 gate가 요구하는 것을 늘린다: 소유자 지시 23 §6이 명시 승인으로 남긴 "기존 품질 Gate 변경"이다 | 예시가 채워지면 켠다(예시가 다시 빠지는 것을 검사가 막는다). 2026-12-24(3차): BL-025의 note에만 있던 약속("decision 항목으로 따로 올린다")을 항목으로 적었다(독립 리뷰 2차). 최초 감사의 후보 p0:openapi-examples-missing의 수용 기준 "규칙을 다시 켤지 정한다"가 이 항목이다. |
| BL-077 | Enhancement | P2 | 승인된 실행 파일(Skill·MCP·hook)의 동기화는 승인 절차가 생긴 뒤다 | 새 제품 요구와 보안 정책(실행 파일 승인 절차) | 지금은 정하지 않는다. 승인 절차(실행 파일의 승인)가 생긴 뒤 범위와 승인 흐름을 소유자가 정한다. P2의 adapter는 실행 파일을 옮기지 않는다. 2026-12-24: 상태를 NEEDS_APPROVAL로 고쳤다. 소유자의 결정이 먼저인 항목은 목표 Phase가 뒤여도 개발에 편입되는 상태(SCHEDULED, BLOCKED)로 두지 않는다(ADR-036 적용 세부 3). 언제 묻는지는 목표 Phase와 시작 조건이 말한다. |
| BL-112 | Enhancement | P2 | 없는 화면: tenant 만들기, 구성원 관리, 세션 만료 표시, 등록 명령의 gateway 주소 | 새 제품 요구사항, 권한 모델(구성원 관리 API), 공개 계약의 추가 | tenant 만들기와 구성원 관리는 P7-001과 함께, 세션 만료 표시와 등록 명령의 gateway 주소는 P2의 화면 작업 때. 새 화면은 새 제품 요구사항이라 넣을지 소유자가 정한다. |
| BL-061 | High | P3 | P3의 Assign·Cancel이 durable update와 stream을 쓰기 전에: stream send마다의 시간 제한, 갱신 인증서 하나로만 검증한 durable … | database migration(worker_control_updates의 꼴)과 공개 계약(worker.proto)의 변경이 든다(지시 23 §6) | 지금은 정하지 않는다. P3의 Assign·Cancel을 설계할 때 그 ADR에 migration과 계약 변경을 적어 승인을 요청한다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-073 | High | P3 | N27(ADR-034 한계 15): 여러 PC가 같은 scope에 번갈아 쉬지 않고 게시하면 한 PC의 게시가 받아들여지는 시간에 상한이 없다 | 서버가 게시를 받는 규칙(head 위에서만 받는 것)과 그 계약을 바꾸는 설계가 필요하다. 소유자가 정한 조건이다: "서버 계약 변경이 필요하면 별도 설계 승인 요청"(지시 22 §1, 지시 23 §7) | P3에서 설계안(ADR)을 먼저 내고 그 설계의 승인을 받은 뒤 구현한다. 설계안을 쓰는 일(task P1-003G의 첫 단계)은 승인 전에 할 수 있다. 우선순위 High, 목표 P3, 완료 목표(P3 종료 전, 여러 Agent가 공유 workspace를 운영하기 전)는 소유자가 정한 값 그대로다. 2026-12-24: 승인 필요 여부의 표기를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다(소유자의 문장은 그대로이고 그것을 적는 낱말을 무거운 쪽으로 고친 것이다: ADR-036 적용 세부 3). task P1-003G는 소유자의 지시로 등록된 그대로 있다. |
| BL-166 | High | P3 | ADR-020 C3·C6·C8: POL-027의 최초 도입 Phase(P5)와 자체 project 등록(P4-000)의 순서, "제한된 self-development"의 해석, 경미한 작업의 리뷰 | 확정 정책(POL-027의 도입 Phase)의 해석 또는 변경이다. / 개발 주체 전환의 조건은 소유자 결정이다(ADR-020). / 확정 정책(POL-029)의 해석이다. / 독립 리뷰와 merge 조건(gate)의 변경 여부다. AGENTS.md는 gate 파일이다. | C3은 P4-000을 POL-029가 허용한 제한된 self-development로 보고 서명은 P5-003에 둔다(지금의 해석). C6은 넓어지는 것이 대상이고 제한(격리, 승인, rollback)은 그대로다(지금의 해석). C8은 merge 조건을 줄이지 않는다(지금의 해석): 줄이려면 ADR-018과 AGENTS.md를 고쳐야 한다. 모두 확정 정책의 해석이다. |
| BL-167 | High | P3 | ADR-020 C4: 승인된 대체 provider 표가 없다 — 초안은 P3-007, 승인은 소유자 | 인증·과금 경로와 provider 승인 범위에 대한 결정이다. | 지금은 정하지 않는다. 초안은 P3-007이 쓰고 승인은 소유자다. 대체는 인증·과금 경로를 바꾸지 않는다(AGENTS.md). 2026-12-24: 상태를 NEEDS_APPROVAL로 고쳤다. 소유자의 결정이 먼저인 항목은 목표 Phase가 뒤여도 개발에 편입되는 상태(SCHEDULED, BLOCKED)로 두지 않는다(ADR-036 적용 세부 3). 언제 묻는지는 목표 Phase와 시작 조건이 말한다. |
| BL-009 | Medium | P3 | 의존성 라이선스를 판정하지 않는다: 허용할 라이선스의 집합이 정해진 적이 없다 | 새 정책(허용 라이선스 집합)과 검증 script(scripts/supply-chain.sh)의 변경 / 새 정책(허용 라이선스)의 결정이고 검증 script(scripts/supply-chain.sh)의 실패 조건을 바꾼다: 착수 전에 사용자의 결정이 필요하다 | 허용 목록(MIT, BSD, Apache-2.0, ISC, MPL-2.0 등)과 검토 목록(LGPL, GPL, CC)을 소유자가 정하고 검증 script의 변경은 그 뒤 task로 한다(검증 script라 merge에도 명시 승인). |
| BL-021 | Medium | P3 | 역할 판단을 OPA로 옮기는 일 (ADR-006 한계 1 → ADR-012 결정 1: P3) | 새 의존성(OPA)과 권한 모델의 구현 변경이다. 승인된 ADR-012 결정 1이 "그때 ADR로 다시 승인받는다"고 적었다 | 지금은 정하지 않는다. 역할 말고 다른 입력으로 판단해야 하는 첫 task(P3)에서 설계안(ADR)과 함께 승인을 요청한다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-030 | Medium | P3 | 요청 수·연결 수 제한이 없다: 로그인·조직 생성·idempotency, 등록 endpoint와 gateway의 접속, 설정 REST | 인증 경로와 gateway 접속의 한도, 넘었을 때의 답(잠금·거부)을 새로 정하는 것은 보안·인증 정책의 변경이다(지시 23 §6) | 지금은 정하지 않는다. P3에서 여러 Worker와 사용자가 붙기 전에 한도와 답을 ADR로 내고 승인을 요청한다. revision 파일 읽기의 한도(우선순위 High)는 따로 된 항목이다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). 2026-12-24: reviewer가 low로 적은 후보(또는 medium으로 적은 후보)를 따로 된 항목으로 나눴다(ADR-036 적용 세부 1). |
| BL-107 | Medium | P3 | P3-001의 bus를 설계할 때 다시 정할 것: NOTIFY가 commit을 한 줄로 세운다, NOTIFY를 그 database의 모든 login이 듣는다(받아들인 medium), 재생 창이 … | database migration, 새 의존성(bus), 받아들인 medium(NOTIFY를 그 database의 모든 login이 듣는다)의 재판정 곧 보안 정책의 결정이다(지시 23 §6) | 지금은 정하지 않는다. P3-001의 bus를 설계할 때 그 ADR로 승인을 요청한다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-195 | Medium | P3 | Worker 하나가 재생 창을 채울 수 있다: gateway에 접속 빈도 제한이 없다 | gateway의 접속 빈도 한도를 새로 정하는 것은 BL-030과 같은 결정이다(보안·인증 정책의 변경) | 지금은 정하지 않는다. BL-030의 ADR에서 gateway의 접속 빈도 한도와 함께 정한다. 2026-12-24: reviewer가 high·medium으로 적은 후보와 low를 한 항목에 묶지 않게 BL-030에서 나눴다(ADR-036 적용 세부 1). |
| BL-018 | Low | P4 | S3 호환 object store의 선택이 P1 ADR에서 내려지지 않았다 | 새 외부 의존성·기술의 선택 | P4(지식 저장) 계획 때 정한다. 그 전에는 local filesystem을 그대로 쓴다. |
| BL-127 | Medium | P5 | 보안 명세의 감사 항목 가운데 서명 export, 별도 append credential, 삭제·보존 규정이 없고 배정된 task도 없다 | 인증·세션·권한·RLS·인증서·서명·비밀 처리와 db/migrations: DB role과 grant, 서명 key, 감사 행의 삭제·보존은 모두 명시 승인 대상이다. 새 task를 만드는 것도 계획의 변경이다. | P5(Autonomous SDLC)의 계획 때 task로 정한다 — 목표 Phase는 기록에 없고 감사의 추정이다. 서명 export는 서명 key의 처리, 별도 append credential은 DB 권한 모델, 보존 규정은 정책이다. |
| BL-138 | Medium | P5 | 공급망 검증의 범위 밖: container image의 OS package, Go toolchain·Node, 출시 서명, 도구 binary의 hash 고정 | 새 도구·의존성과 .github/workflows/·scripts/의 변경, 출시 서명(서명 key의 처리)이다: 명시 승인 대상이다 | P5-003을 시작할 때 범위를 정한다(image의 OS package scan, 출시 서명, 도구 binary의 hash 고정). 새 도구와 서명 key의 처리라 소유자의 결정이 먼저다. 2026-12-24: 상태를 NEEDS_APPROVAL로 고쳤다. 소유자의 결정이 먼저인 항목은 목표 Phase가 뒤여도 개발에 편입되는 상태(SCHEDULED, BLOCKED)로 두지 않는다(ADR-036 적용 세부 3). 언제 묻는지는 목표 Phase와 시작 조건이 말한다. |
| BL-145 | Medium | P5 | 실제 운영 cluster에서의 backup: 운영자 login의 비밀번호 보관·교체와 server log의 보존 기간이 정해지지 않았고, backup role의 신설과 실제 복구는 한 번도 하지 … | security/auth 정책(비밀 처리와 보존 기간의 결정) / production data/deploy와 인증·권한(운영 role의 신설, 운영 database 접속) | 실제 운영 data를 담기 전에 (1) 비밀번호의 보관 장소·교체 주기와 log 보존 기간을 정책으로 정하고 (2) 운영 cluster에서의 첫 backup·복구 훈련을 승인한다. 운영 data와 운영 role의 신설, 보안 정책이다. 목표 Phase(P5)는 기록에 없고 "실제 운영 data 전"을 옮긴 것이다. |
| BL-043 | Medium | P7 | 구성원을 tenant에서 빼면 그 사람의 Worker를 폐기할지 (ADR-011 한계 6, 다시 묻기로 한 결정) | 인증·권한 모델의 결정(소유자가 다시 묻기로 한 것) | 지금은 정하지 않는다. 소유자가 다시 묻기로 한 결정이다. 구성원을 빼는 API를 만드는 task(P7-001의 범위)가 열릴 때 그 task의 설계 질문으로 묻는다. 2026-12-24: 상태를 NEEDS_APPROVAL로 고쳤다. 소유자의 결정이 먼저인 항목은 목표 Phase가 뒤여도 개발에 편입되는 상태(SCHEDULED, BLOCKED)로 두지 않는다(ADR-036 적용 세부 3). 언제 묻는지는 목표 Phase와 시작 조건이 말한다. |
| BL-022 | Enhancement | P7 | 조직 기능의 빈 곳: Organization → Team → Workspace 계층, 초대와 구성원 REST API, 기업 IdP(OIDC) | 새 제품 요구사항의 범위(Team·Workspace, 초대, 기업 IdP)와 인증·권한 모델, database migration, 새 의존성이다(지시 23 §6) | 지금은 정하지 않는다. P7-001을 계획할 때 범위와 인증 모델을 소유자가 정한다. 그 전에는 만들지 않는다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-035 | Enhancement | P7 | Windows와 Intel에서의 실행은 검증하지 않았다: Windows Worker는 고려하지 않았다 (ADR-013 한계 16) | 새 지원 플랫폼(새 제품 요구, 파일 권한 보안 모델) | 지금은 정하지 않는다. Windows를 지원 대상으로 내세우기로 할 때(P7의 계획) 소유자가 정한다. 새 지원 platform은 새 제품 요구사항이다. 그 전에는 받아들인 한계다. 2026-12-24: 상태를 NEEDS_APPROVAL로 고쳤다. 소유자의 결정이 먼저인 항목은 목표 Phase가 뒤여도 개발에 편입되는 상태(SCHEDULED, BLOCKED)로 두지 않는다(ADR-036 적용 세부 3). 언제 묻는지는 목표 Phase와 시작 조건이 말한다. |
| BL-078 | Medium | 관련 모듈 변경 시 | PolicyVersion을 올리면 그 전의 revision 전부가 rollback 대상에서 빠진다: 올리는 task가 정하기로 한 것 | 소유자 결정 D24(옛 내용은 지금의 규칙으로 다시 검사하고 거부)의 귀결을 바꾸거나 유지하는 결정이고 서명되는 내용이 바뀐다(기존 사용자 결정의 변경) | 지금은 정하지 않는다. PolicyVersion을 올리는 task가 생길 때 그 ADR이 옛 revision의 rollback을 어떻게 할지 안을 내고 소유자가 고른다. 2026-12-24: 승인 필요 여부를 `merge`에서 `decision`으로, 상태를 NEEDS_APPROVAL로 고쳤다. 일의 내용에 지시 23 §6이 명시 승인으로 남긴 것이 들어 있으면 목표 Phase와 상관없이 그렇게 적는다(ADR-036 적용 세부 3). |
| BL-206 | Low | 관련 모듈 변경 시 | `@types/node`가 20.19.43이다: vitest의 peer(^22 \|\| >=24)와 실행 Node(26)에 맞지 않는다 | 고정 version의 목록(ADR-009)에 있는 의존성의 major를 바꾼다. ADR-009는 상태 줄이 "제안"이고(BL-088) 의존성의 변경이 지시 23 §6의 "새 외부 기술·의존성"에 드는지는 소유자가 정한다: 애매해서 무거운 쪽으로 적었다 | 실행 Node의 major에 맞춰 올린다(type만의 변경이고 test는 지금도 돈다). 2026-12-24(3차): BL-114에서 나눴다. task P1-004L은 이 변경을 하지 않는다고 적어 두었는데 그 후보의 수용 기준이 BL-114의 묶음에 남아 있었다. |
| BL-209 | Low | 관련 모듈 변경 시 | workflow 검사(`scripts/validate_bundle.py`)가 잡지 못하는 꼴: `jobs:` 위에서 따옴표의 수를 짝수로 맞춘 채 여러 줄에 걸친 따옴표 값 안의 가짜 … | `scripts/validate_bundle.py`는 검증 script이고 그 검사를 좁히는 것은 gate 자체의 변경이다(AGENTS.md "조건을 채워도 명시 승인이 필요한 변경", 지시 23 §6의 "기존 품질 Gate 변경"). 좁히면 지금 통과하는 옳은 workflow의 꼴 가운데 거부되는 것이 생길 수 있다: 무엇을 받아 줄지는 소유자가 정한다 | (가). 검사는 이미 "쓰는 꼴이 하나"인 쪽으로 좁혀 왔고(ADR-032 결정 6) 이 꼴만 남았다. 급하지 않다: 일부러 써야 나오고 다른 통제가 있다. 2026-12-24(4차): PR #37이 main에 들어온 뒤의 증분 확인에서 등록했다(총괄 agent가 전한 것). 심각도 low는 PR #37 본문의 표가 적은 그대로다. |

### 개발은 시작할 수 있고 merge에 명시 승인이 필요한 것 (48)

일의 내용은 이미 승인되어 있고 그 PR이 AGENTS.md의 "조건을 채워도 명시 승인이 필요한 변경"의 경로에 닿는 것이다. 지금 답할 것은 없다: PR이 리뷰와 CI를 마치면 그때 7항목 형식으로 한 번에 요청한다.

| ID | 우선순위 | 상태 | 내용 | 이미 승인된 내용과 닿는 보호 경로 |
|---|---|---|---|---|
| BL-069 | Critical | READY | Worker가 revision을 놓는 순간에 같은 파일에 쓴 저장을 그 PC에서 잃는다 (ADR-016 한계 19, ADR-015 한계 8): data 유실, task P1-003J가 고친다 | 이미 승인된 내용: 기존 구현의 결함 수정이다(소유자 지시 23 §6). 데이터 유실·손상은 Critical이고 "즉시 영향 범위를 분석하고 기존 승인 정책에 따라 최우선으로 해결한다"(지시 23 §5). 소유자 지시 19 §4는 "성능 개선 과정에서 다음 기능을 반드시 보존한다"며 파일 변경 유실 방지, 부분 저장 파일의 잘못된 게시 방지, 사용자 로컬 변경사항 보존을 든다: 이 결함은 그 목록의 "파일 변경 유실 방지"에 어긋나는 동작이다(main의 gate 보고서 context/gates/P1_GATE.md "알려진 제한사항"이 셋을 그렇게 적는다). 이 한계는 그 성능 개선(P1-003E) 전부터 있었고 소유자가 한계로 알고 승인했다(ADR-016 "승인받는 것" 9): 고치는 근거는 §4의 문장만이 아니라 지시 23 §5·§6이다 / 닿는 보호 경로: 승인된 ADR-015·016의 한계 문장과 ADR-034를 고치게 된다(승인된 ADR의 글: PR #28·#32의 선례). 서명·인증의 code에 닿지 않으면 그 밖의 보호 경로는 없다: 애매해서 무거운 쪽으로 적었다 |
| BL-189 | Critical | READY | 쓰다가 2초 넘게 멈춘 저장은 쓰다 만 내용이 게시될 수 있다 (ADR-034 한계 2: 보이는 이름의 임시 파일도 같다) | 이미 승인된 내용: 기존 구현의 결함 수정이다(소유자 지시 23 §6). 데이터 유실·손상은 Critical이고 "즉시 영향 범위를 분석하고 기존 승인 정책에 따라 최우선으로 해결한다"(지시 23 §5). 소유자 지시 19 §4는 "성능 개선 과정에서 다음 기능을 반드시 보존한다"며 파일 변경 유실 방지, 부분 저장 파일의 잘못된 게시 방지, 사용자 로컬 변경사항 보존을 든다: 이 결함은 그 목록의 "부분 저장 파일의 잘못된 게시 방지"에 어긋나는 동작이다(main의 gate 보고서 context/gates/P1_GATE.md "알려진 제한사항"이 셋을 그렇게 적는다). / 닿는 보호 경로: 승인된 ADR-015·016의 한계 문장과 ADR-034를 고치게 된다(승인된 ADR의 글: PR #28·#32의 선례). 서명·인증의 code에 닿지 않으면 그 밖의 보호 경로는 없다: 애매해서 무거운 쪽으로 적었다 |
| BL-019 | High | SCHEDULED | Antigravity CLI의 공식 문서 검증이 없다 (ADR-005 미검증, P2-004 선행 조건) | 이미 승인된 내용: 승인된 ADR-005(공식 문서 검증 전에는 disabled)와 소유자 지시 19 §9(세 번째 provider는 Antigravity CLI)가 이 검증을 요구한다 / 닿는 보호 경로: GEMINI.md와 prompts/phases/P2.md(gate 파일). 검증의 결과로 ADR-005의 결정이나 인증 정책을 바꿔야 하면 그것은 이 항목의 일이 아니고 `decision` 항목으로 따로 올린다 |
| BL-044 | High | SCHEDULED | P3가 일을 내려보내기 직전에 인증서를 다시 확인한다 (ADR-013 한계 3) | 이미 승인된 내용: 승인된 ADR-013 한계 3이 "일을 내려보내는 P3는 보내기 직전에 인증서를 다시 확인해야 한다"고 적었다 / 닿는 보호 경로: 인증서 확인의 자리(인증·인증서 처리) |
| BL-070 | High | READY | ADR-034 한계 14: 게시를 보내는 동안 이전 내용으로 되돌린 저장이 덮어쓰인다 (task P1-003J가 고친다) | 이미 승인된 내용: 기존 구현의 결함 수정이다(소유자 지시 23 §6). 소유자 지시 19 §4는 "성능 개선 과정에서 다음 기능을 반드시 보존한다"며 파일 변경 유실 방지, 부분 저장 파일의 잘못된 게시 방지, 사용자 로컬 변경사항 보존을 든다: 이 결함은 그 목록의 "사용자 로컬 변경사항 보존"에 어긋나는 동작이다(main의 gate 보고서 context/gates/P1_GATE.md "알려진 제한사항"이 셋을 그렇게 적는다). / 닿는 보호 경로: 승인된 ADR-015·016의 한계 문장과 ADR-034를 고치게 된다(승인된 ADR의 글: PR #28·#32의 선례). 서명·인증의 code에 닿지 않으면 그 밖의 보호 경로는 없다: 애매해서 무거운 쪽으로 적었다 |
| BL-071 | High | SCHEDULED | 두 PC의 도구가 같은 파일을 번갈아 고쳐 쓰면 끝없이 게시된다: 막는 장치가 없다 (ADR-016 한계 16, ADR-034 한계 9) — P2에서 정하기로 한 것 | 이미 승인된 내용: 기존 구현의 결함 수정이다(지시 23 §6): 끝없이 되풀이되는 게시를 알아채 멈추거나 알린다. 승인된 ADR-016 한계 16이 "P2에서 정한다"고 적은 일이다 / 닿는 보호 경로: 방법을 ADR에 적는다: 승인된 ADR-016의 한계 16과 ADR-034 한계 9의 글을 고치게 된다(승인된 ADR의 글: PR #28·#32의 선례) |
| BL-076 | High | SCHEDULED | 실제 Runtime 설정(~/.claude, ~/.codex 등)으로의 변환은 P2 adapter다 | 이미 승인된 내용: 기존 확정 요구사항의 구현 완성이다(지시 23 §6): ROADMAP의 P2 adapter / 닿는 보호 경로: 두 scope의 우선순위와 숨김 이름의 대응을 ADR에 적는다: 승인된 ADR-014–017(설정 동기화)의 글을 고치거나 거기에 더하는 경우(승인된 ADR의 글). adapter가 쓰는 provider의 설정 directory에는 로그인 정보가 함께 있다: 그것을 읽거나 옮기지 않는다는 경계(비밀 처리)가 이 일에 걸린다 |
| BL-151 | High | PARTIALLY_IMPLEMENTED | OPS-007의 나머지(PR #37)는 main에 들어왔고(cb37a8b, 2026-12-24) main의 CI가 통과했다. 남은 것: main의 task OPS-007의 기록이 실제와 맞게 … | 이미 승인된 내용: 소유자가 PR #36의 hosted runner 전환을 승인했고 그 완료 확인을 지시했다(소유자 지시 9 §5). 이 PR의 나머지는 그 전환의 문서·기록과 workflow 검사의 결함 수정이다(지시 23 §6). 소유자 지시 26 §1이 이 PR을, 남은 리뷰 지적을 해결하고 기존 필수 검증과 독립 리뷰를 통과하면 main에 merge하라고 했다 / 닿는 보호 경로: .github/workflows/ci.yml과 scripts/validate_bundle.py(gate 파일), 승인된 ADR-022를 ADR-032가 대신하는 것. 이미 승인된 내용에 들지 않는 것은 이 항목에서 뺐다: ADR-032에서 agent가 정한 다섯(제한 시간의 값 포함)은 BL-200가 묻는다. runner 등록(H1)의 결정은 내려졌다(BL-150) |
| BL-168 | High | SCHEDULED | 개발 주체의 전환에서 P3에 둔 것: orchestrator, 전환 gate의 조건 열 개(TG-01–TG-10, 모두 NOT_RUN), 없는 역할 prompt 셋, 대체 표의 초안 | 이미 승인된 내용: ADR-020(소유자 지시의 기록)과 ROADMAP이 P3-007의 산출물로 정한 역할 prompt다 / 닿는 보호 경로: prompts/roles/(gate 파일). 대체 provider 표의 승인은 BL-167이, 세 번째 provider의 리뷰 역할은 BL-194이 따로 묻는다 |
| BL-193 | High | SCHEDULED | 개발 주체의 전환에서 P4에 둔 것: 이 저장소를 관리 대상 project로 등록하고(P4-000) 자체 개발 runbook을 켠다 | 이미 승인된 내용: 소유자 지시를 기록한 ADR-020 결정 3이 정한 일이다(P4-000) / 닿는 보호 경로: P4-000이 개발 방식을 바꾸면서 AGENTS.md·CLAUDE.md·GEMINI.md의 "개발 주체의 전환" 절과 자체 개발 runbook의 상태를 고친다(gate 파일). P4 진입 자체는 소유자의 Phase 승인이다: 이 항목은 그 승인 뒤의 일이다 |
| BL-053 | Medium | SCHEDULED | WSS 터널이 deprecated인 x/net/http2.Server.ServeConn을 쓴다 (ADR-033 한계 3) | 이미 승인된 내용: 호환성을 유지하는 기능 개선이다(지시 23 §6): 없어질 API를 같은 동작의 것으로 바꾼다 / 닿는 보호 경로: ServeConn이 없어져 대체 방법을 적게 되면 승인된 ADR-033의 글(한계 3)을 고친다(승인된 ADR의 글: PR #28·#32의 선례). version만 올리고 test가 통과하는 경우는 해당 없다 |
| BL-056 | Medium | READY | Worker·gateway의 test 공백과 시간에 기대는 test — internal/gateway, internal/worker, cmd/worker (P1-001A–D와 P1-004B의 열린 … | 이미 승인된 내용: test와 검증의 보완이다(지시 23 §6) / 닿는 보호 경로: Worker의 describe가 pin 불일치를 오류의 종류로 가르게 고치는 부분(서버 인증서의 pin을 다루는 code와 같은 자리다: 애매해서 무거운 쪽으로 적었다). test만 고치는 부분은 해당 없다 |
| BL-057 | Medium | READY | Worker·gateway의 작은 결함과 진단: heartbeat 최소 간격의 기준 시점, 전송(gRPC·WSS)의 log, `status`의 다음 pin, 갱신이 나지 않은 까닭의 log 수준, … | 이미 승인된 내용: 기존 구현의 결함 수정이다(지시 23 §6): gateway의 code가 승인된 ADR-013의 기준(최소 간격을 앞의 heartbeat나 Hello에서 잰다)과 다른 것을 code 쪽에서 고치고, log의 분류와 진단 문구를 고친다 / 닿는 보호 경로: mTLS gateway의 파일(인증된 stream의 flood 방어와 인증서 처리의 code와 같은 자리). 인증의 판단과 승인된 ADR-013·CONTRACTS의 글은 바꾸지 않는다 |
| BL-058 | Medium | BLOCKED | P1-001C·D의 열린 low(문서와 기록)와, ADR-031이 승인되면 더하기로 한 문장이 ADR-013·011·024에 없다 | 이미 승인된 내용: ADR-031 "승인받는 것" 3·4·12·13이 승인되면 더할 문장을 글자 그대로 적었고 소유자가 PR #38과 함께 승인했다("38 승인. merge 진행해줘."). 나머지는 문서와 기록의 문장을 실제에 맞추는 것이다(지시 23 §6) / 닿는 보호 경로: 승인된 ADR-013·ADR-011의 글과 ADR-024의 글을 고치고, 승인된 ADR-033의 근거 줄(5행)이 ADR-031을 "제안"으로 적은 낱말을 지운다(승인된 ADR의 글: PR #28·#32의 선례). 개발은 시작할 수 있고 그 PR은 리뷰와 CI까지 마친 뒤 merge 때 명시 승인을 기다린다 |
| BL-072 | Medium | SCHEDULED | N26(ADR-034 한계 12): 크기 상한 가까이에서의 일부 게시 — 무관한 익은 변경이 그 변경이 멈출 때까지 늦어진다 | 이미 승인된 내용: 기존 구현의 결함 수정과 성능 개선이다(지시 23 §6). 소유자가 지시 21로 이 일의 task(P1-003F)와 일정을 정했다 / 닿는 보호 경로: ADR-034 한계 12의 글을 그 결과로 고친다(task P1-003F의 expected_files가 docs/adr/ADR-034.md를 든다. 승인된 범위 안의 결정을 적은 ADR의 글: 무거운 쪽으로 적었다) |
| BL-080 | Medium | SCHEDULED | 게시는 DB transaction(scope 잠금, membership 잠금)을 잡은 채 git을 실행한다 | 이미 승인된 내용: 성능 및 안정성 개선이다(지시 23 §6) / 닿는 보호 경로: 병목이면 설계를 ADR에 적는다: 승인된 ADR-014의 글(게시와 잠금의 결정)을 고치게 되는 경우. 재기만 하는 부분은 해당 없다 |
| BL-109 | Medium | READY | Control Plane의 종료·log 수준·event stream의 열린 low와 test 공백 — cmd/controlplane, internal/controlplane, … | 이미 승인된 내용: 기존 구현의 결함 수정과 test 보완이다(지시 23 §6) / 닿는 보호 경로: 끊긴 요청의 log 수준을 정해 ADR-024에 적는다(ADR의 글이다. ADR-024의 승인 기록은 BL-088가 묻는다: 무거운 쪽으로 적었다. task P1-004K의 expected_files가 docs/adr/ADR-024.md를 든다). code와 test만 고치는 부분은 해당 없다 |
| BL-114 | Medium | READY | 화면(web)의 열린 low와 test 공백: test가 보지 않는 것, 시간에 기대는 e2e와 원인을 모르는 한 번의 실패, 계정이 하나뿐인 e2e, 꾸밈 없는 기본 오류 화면, … | 이미 승인된 내용: test와 검증의 보완이다(지시 23 §6) / 닿는 보호 경로: scripts/test-e2e.sh의 준비 단계를 바꾸는 경우(검증 script). 검사가 요구하는 것을 줄이지 않는다 |
| BL-120 | Medium | PARTIALLY_IMPLEMENTED | P1-004F: Worker 등록의 자격 증명 정리와 동시성 — lock과 `--replace`의 보고는 main에 있고(ADR-031), 실패한 등록의 새 key·인증서의 보고, auto 보관의 … | 이미 승인된 내용: 기존 구현의 결함 수정이다(지시 23 §6: P1-004B 독립 리뷰의 medium이 옮겨 온 것) / 닿는 보호 경로: internal/worker/enroll.go·keystore.go에서 private key와 인증서를 지우고 알리는 방식(비밀 처리). 절 4와 재등록 명령은 runbook 문서다 |
| BL-121 | Medium | READY | P1-004G: Worker CLI가 server가 쓴 글을 그대로 출력한다 — 여섯 절 모두 main에서 그대로다 | 이미 승인된 내용: 기존 구현의 결함 수정이다(지시 23 §6: P1-004B 독립 리뷰의 medium이 옮겨 온 것) / 닿는 보호 경로: internal/worker/enroll.go·state.go에서 등록 응답과 인증서, 일회용 code가 지나는 길(인증서·비밀 처리). 이미 등록된 worker.json이 거부되지 않아야 한다(호환) |
| BL-122 | Medium | READY | P1-004H: 설정 저장소 복구 runbook — 세 절차와 그것을 실제로 치는 test가 main에 없다 | 이미 승인된 내용: 기존 구현의 결함 수정과 문서·검증의 보완이다(지시 23 §6: P1-004B 독립 리뷰 6차의 결함이 옮겨 온 것 포함) / 닿는 보호 경로: task P1-004H의 expected_files가 docs/adr/를 든다: 옮겨 온 결함(L-26·L-27·B-M8·B-L9)을 닫으며 승인된 ADR의 한계 문장을 고치게 되는 경우. internal/configspec의 검사 규칙(서명·manifest)을 바꾸는 부분이 생기면 그것도 명시 승인 대상이다. runbook과 test만 고치는 부분은 해당 없다 |
| BL-131 | Medium | SCHEDULED | P1-006C: Docker Desktop에서 make test-compose가 /host_mnt 경로로 거짓 실패하는 원인 | 이미 승인된 내용: test와 검증의 보완이다(지시 23 §6): 거짓 실패의 원인 조사 / 닿는 보호 경로: 결과로 scripts/compose.py의 mount 비교를 고치게 되는 경우(검증 script)와, 비교를 바꿀지 말지를 근거와 함께 적는 승인된 ADR-025의 글. 비교를 느슨하게 하는 쪽(접두어를 받아 주는 것)으로는 바꾸지 않는다: 그것은 품질 gate의 변경이어서 `decision` 항목으로 따로 올린다 |
| BL-139 | Medium | READY | P1-004I: 복구 절차와 훈련의 충실도 — 여덟 절 가운데 일곱이 main에서 그대로다 (M24, B-M6 포함) | 이미 승인된 내용: 기존 구현의 결함 수정과 검증 보완이다(지시 23 §6: P1-004C 독립 리뷰가 옮긴 것). 승인된 ADR-026 "승인받는 것" 6·10의 절차를 그 글대로 동작하게 고친다 / 닿는 보호 경로: runbook 5단계의 비밀번호·role 설정·server parameter 권한을 다루는 절차(인증·권한·비밀 처리) |
| BL-140 | Medium | READY | 복구 훈련의 열린 low와, 격리된 fixture로 지금 확인할 수 있는 미검증 열둘, 훈련이 통합 test package 안에 있어 부하가 큰 기계에서 10분 제한을 넘는 것 (P1-004C) | 이미 승인된 내용: test와 검증의 보완이다(지시 23 §6) / 닿는 보호 경로: 훈련을 자기 package로 옮기면서 `scripts/test-integration.sh`나 Makefile의 `restore-test`를 고치게 되는 경우(검증 target과 script). 검사가 요구하는 것을 줄이지 않는다. test만 옮기고 target이 그대로 찾는 경우는 해당 없다 |
| BL-141 | Medium | READY | P1-004J: backup inventory를 읽는 session의 quote_all_identifiers(B-M4) — 호환되는 수정이고 main에서 그대로다 | 이미 승인된 내용: 기존 구현의 결함 수정이다(지시 23 §6: P1-004C 독립 리뷰의 medium B-M4) / 닿는 보호 경로: internal/backup이 DB role과 권한의 inventory를 읽는 code(권한 처리). 형식은 바꾸지 않는다 |
| BL-144 | Medium | SCHEDULED | backup의 규모와 운영 수준: 큰 표의 inventory(약 3350만 행에서 실패할 것이다), 크기·시간·내구성의 미검증, RPO·RTO를 목표와 견준 적이 없다(backup의 주기가 … | 이미 승인된 내용: 기존 확정 요구사항의 구현 완성과 성능 개선이다(지시 23 §6): 명세가 요구하는 것(3-2-1, 오프사이트, 불변 사본)과 큰 표에서의 inventory / 닿는 보호 경로: backup 세트의 암호화와 그 key의 처리(비밀 처리), 세트의 형식을 올리는 것(이미 만든 세트를 읽는 호환) |
| BL-163 | Medium | SCHEDULED | ADR-020 C1(세 번째 provider)의 답이 ADR-020과 P2 prompt에 적혀 있지 않다: 지시 19 §9가 Antigravity CLI로 정했다 | 이미 승인된 내용: 소유자 지시 19 §9의 답을 그대로 적는 기록이다 / 닿는 보호 경로: prompts/phases/P2.md(gate 파일)와, C1이 답을 받았다고 적는 ADR-020의 글(소유자 지시를 기록한 ADR: 답의 원문을 가리킬 뿐 넓히지 않는다) |
| BL-180 | Medium | BLOCKED | Agent 점검·복구 절차와 agent가 만든 임시 실행 제한의 추적·해제(지시 11–18의 16절, 지시 24·25)가 공통 지침 문서에 없다 | 이미 승인된 내용: 내용은 소유자가 지시 24 §6과 지시 25 §1–§4로 정했다 / 닿는 보호 경로: AGENTS.md와 그것을 가리키는 지침 문서(CLAUDE.md, GEMINI.md, prompts/: gate 파일) |
| BL-207 | Medium | SCHEDULED | 12초 안정화 대기를 적용한 뒤의 동기화 속도 개선: data 안정성을 지키면서 일반 환경 5–10초 (소유자 지시 26 §3) | 이미 승인된 내용: 소유자가 지시 26 §3으로 이 항목의 등록과 내용(우선순위, 목표 Phase, 권장 목표, 검토 대상)을 정했다. 성능 및 안정성 개선이다(지시 23 §6) / 닿는 보호 경로: 검토한 결과를 ADR에 적는 경우: ADR-034의 글(승인된 범위 안의 결정을 적은 ADR)과 승인된 ADR-015·016의 한계 문장. 증거에만 적고 code와 test를 고치는 부분은 해당 없다 |
| BL-027 | Low | BLOCKED | P0·P1 초기 문서의 낡은 문장 (ADR 상태 줄, 결정 기록의 "미정", 계획의 "다음", 위협 모델의 낡은 문장과 겹친 번호, 없는 task P1-007) | 이미 승인된 내용: 문서와 실제 구현의 불일치 해소다(지시 23 §6): 낡은 문장을 지금의 결정과 main에 맞춘다 / 닿는 보호 경로: api/CONTRACTS.md 189행의 낡은 문장 하나(공개 계약을 적은 문서다: 계약 자체는 바꾸지 않는다. 애매해서 무거운 쪽으로 적었다). 그 밖의 문서만 고치는 부분은 해당 없다. ADR의 상태 줄은 이 항목의 일이 아니다(BL-088) |
| BL-031 | Low | READY | P1-005A·B의 열린 지적과 test 공백 — internal/identity, 로그인 handler, internal/tenant | 이미 승인된 내용: 기존 구현의 결함 수정과 test 보완이다(지시 23 §6) / 닿는 보호 경로: internal/identity·authz의 code(인증·세션·권한 처리). test만 더하는 변경이면 해당 없다 |
| BL-051 | Low | SCHEDULED | protocol version의 범위(min/max) 협상은 version이 둘이 될 때 한다 (ADR-013 결정 3) | 이미 승인된 내용: 승인된 ADR-013 결정 3(version이 둘이 될 때 범위를 협상한다). 이 항목은 옛 Worker와 호환되는 변경까지다 / 닿는 보호 경로: api/의 worker.proto(공개 계약). 호환되지 않는 변경이 필요하면 breaking change이므로 이 항목에서 하지 않고 `decision` 항목으로 따로 올린다 |
| BL-066 | Low | SCHEDULED | Codex reviewer가 sandbox 때문에 Go를 build·실행하지 못한 round(2차 B, 4차 B) | 이미 승인된 내용: 문서와 실제의 불일치 해소와 검증의 보완이다(지시 23 §6): 리뷰가 build와 test를 실제로 돌렸는지를 기록에 남긴다 / 닿는 보호 경로: 리뷰 기록의 칸을 prompts/roles/review.md에 더하는 경우(gate 파일). 실행 조건을 운영 문서에만 적는 부분은 해당 없다 |
| BL-082 | Low | SCHEDULED | scripts/ci-preflight.sh의 주석과 진단 문구가 잰 경계(2.37.3)와 다르고, 제품과 읽는 규칙이 다르다 | 이미 승인된 내용: 문서와 구현의 불일치 해소다(지시 23 §6): 주석과 진단 문구를 잰 경계에 맞춘다. 검사가 요구하는 것은 바꾸지 않는다 / 닿는 보호 경로: scripts/ci-preflight.sh(검증 script) |
| BL-086 | Low | READY | 설정 저장소와 동기화의 열린 low와 test 공백 — internal/configrepo, internal/configspec, internal/gitexec, … | 이미 승인된 내용: 기존 구현의 결함 수정과 test 보완이다(지시 23 §6) / 닿는 보호 경로: 고치지 않는 low를 한계로 적는 경우 승인된 ADR-030의 글과 ADR-023·ADR-024의 글(승인된 ADR의 글: PR #28·#32의 선례). 서명·manifest 검사의 규칙을 바꾸는 부분이 생기면 그것도 명시 승인 대상이다. code와 test만 고치는 부분은 해당 없다 |
| BL-091 | Low | BLOCKED | 열린 low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 포함) | 이미 승인된 내용: 문서와 실제 구현의 불일치 해소다(지시 23 §6): 낡았거나 정밀하지 않은 문장을 사실에 맞춘다 / 닿는 보호 경로: 승인된 ADR-029의 문장 여섯, ADR-024 한계 24의 글, 승인된 ADR-031 한계 12의 낡은 문장(승인된 ADR의 글: PR #28·#32의 선례). 그 밖의 문서만 고치는 부분은 해당 없다 |
| BL-126 | Low | SCHEDULED | trace는 '등록 요청 → 그 Worker의 접속'만 잇는다: 실행·판단·평가 연결은 P3 (AT-024 PARTIAL) | 이미 승인된 내용: 기존 확정 요구사항의 구현 완성이다(지시 23 §6): AT-024의 남은 절반(ADR-024 한계 6과 P1 계획이 P3로 둔 것) / 닿는 보호 경로: ADR-009의 의존성 표를 실제에 맞춘다(ADR의 글이다. ADR-009의 승인 기록은 BL-088가 묻는다: 무거운 쪽으로 적었다) |
| BL-129 | Low | READY | P1-006A: 적힌 꼴 reader가 렌더링 없이도 Compose가 거부하는 꼴 넷을 거부한다 | 이미 승인된 내용: test와 검증의 보완이다(지시 23 §6): Compose가 거부하는 꼴을 검사도 거부하게 한다. 지금 통과하는 유효한 파일을 새로 거부하지 않는다 / 닿는 보호 경로: scripts/의 검증 script |
| BL-130 | Low | READY | P1-006B: Compose 검사 suite의 시작과 남은 변형, f418d8e 리뷰의 열린 low, 증거와 재는 도구의 low | 이미 승인된 내용: test와 검증의 보완이다(지시 23 §6): 검사 suite의 시작과 변형 / 닿는 보호 경로: scripts/의 검증 script. context/evidence/ 아래의 도구와 출력은 gate 파일이 아니다 |
| BL-142 | Low | SCHEDULED | 검증 target의 작은 결함: `make restore-test`가 test를 하나도 돌리지 않아도 exit 0이다 (`scripts/test-integration.sh`의 비밀번호 인자는 … | 이미 승인된 내용: 기존 구현의 결함 수정이다(지시 23 §6): test를 하나도 돌리지 않고 통과하는 target의 결함. 검사가 요구하는 것을 줄이지 않는다 / 닿는 보호 경로: Makefile의 검증 target(`restore-test`) |
| BL-176 | Low | SCHEDULED | Phase prompt 여덟의 둘째 줄이 모두 "이전 phase gate 기록 확인(없음: P0)"이다 | 이미 승인된 내용: 문서와 구현의 불일치 해소다(지시 23 §6): Phase prompt의 둘째 줄이 앞 Phase의 gate 기록을 가리키게 한다 / 닿는 보호 경로: prompts/(gate 파일) |
| BL-177 | Low | SCHEDULED | offline 뒤 재접속의 간격: 길을 다시 연 때부터 적용까지 36–42초가 걸린 시행이 있다 (P1-003E의 두 Mac 측정, 시나리오 9) | 이미 승인된 내용: 성능 및 안정성 개선이다(지시 23 §6) / 닿는 보호 경로: 줄일지와 목표값을 ADR에 적는다: ADR-034(승인된 범위 안의 결정을 적은 ADR)나 승인된 ADR-013의 재접속 문장을 고치게 되는 경우. 재기만 하는 부분은 해당 없다 |
| BL-178 | Low | SCHEDULED | 부하가 큰 장비에서 가벼운 확인(1초 간격)의 간격을 늘리는 것 — 리뷰의 제안이고 지금 규모의 측정에서는 문제가 없었다 | 이미 승인된 내용: 성능 및 안정성 개선이다(지시 23 §6) / 닿는 보호 경로: 간격을 늘리기로 하면 그 규칙과 30초 산수를 ADR-034에 적는다(ADR의 글: BL-179와 같은 경우다). 재기만 하는 부분은 해당 없다 |
| BL-179 | Low | SCHEDULED | 재시작 뒤의 되돌리기 실패는 원인이 무엇이든 `apply.not_undone`으로 이름한다 (P1-003E 11차 자체 점검 L3) | 이미 승인된 내용: 기존 구현의 결함 수정이다(지시 23 §6): 실패의 보고가 원인의 종류를 가르게 한다 / 닿는 보호 경로: 가르지 않기로 하면 그 까닭을 ADR-034에 적는다(승인된 범위 안의 결정을 적은 ADR의 글: 무거운 쪽으로 적었다). code와 test만 고치는 경우는 해당 없다 |
| BL-182 | Low | READY | P1-004J의 low와 test: 허용 목록 밖 key와 parameter 순서의 test, 거부 문장(B-L18, B-L19), internal/backup의 열린 low | 이미 승인된 내용: test 보완과 결함 수정이다(지시 23 §6) / 닿는 보호 경로: 명령이 내는 거부 문장은 비밀이 출력에 실리는 길에 닿는다(비밀 처리: 애매해서 넣었다). test만 더하는 부분은 해당 없다 |
| BL-199 | Low | PARTIALLY_IMPLEMENTED | PR #37(OPS-007의 나머지)이 backlog로 남긴 low 둘: e2e job의 중복 `make web-install`(Codex L6), ADR-032 결정 5의 `(e2e)` 범위 … | 이미 승인된 내용: 기존 아키텍처 범위의 리팩토링과 문서와 실제의 불일치 해소다(지시 23 §6): 할 일이 없는 중복 단계를 빼고, 잰 값의 문장을 잰 때에 맞춘다. 검증을 줄이지 않는다 / 닿는 보호 경로: .github/workflows/ci.yml(gate 파일)과 승인된 ADR-032의 글(결정 2의 e2e 문단, 결정 5) |
| BL-208 | Low | SCHEDULED | `scripts/test-integration.sh`가 통합 test의 임시 PostgreSQL에 관리자 비밀번호를 Docker의 인자로 넘긴다: 그 기계의 process 목록에 보인다 | 이미 승인된 내용: 기존 구현의 결함 수정이다(지시 23 §6): 비밀번호가 process 목록에 보이지 않게 넘긴다. 검사가 요구하는 것을 줄이지 않는다 / 닿는 보호 경로: scripts/test-integration.sh(검증 script)와 비밀번호를 넘기는 방식(비밀 처리) |
| BL-213 | Low | SCHEDULED | registry의 related_requirements가 거칠다: 항목의 글이 ID를 적지 않으면 task나 ADR의 ID를 물려받아, 넓게 잡힌 항목과 비슷한 항목끼리 고르지 않은 것이 있다 … | 이미 승인된 내용: 문서와 실제의 불일치 해소다(지시 23 §6): registry의 필드를 그 항목의 일이 실제로 닿는 요구사항에 맞춘다. 소유자가 이 정책의 문서 반영을 승인했다(지시 23 §12) / 닿는 보호 경로: 그 결과로 ADR-036 한계 12의 글을 고친다(승인된 ADR의 글: 한계의 뜻을 넓히지 않고 메운 것을 적는다). registry만 고치는 부분은 해당 없다 |

## 자동 개발에 편입한 것

지시 23 §6의 조건(기존 확정 요구사항의 구현 완성, 기존 구현의 결함 수정, 호환성을 유지하는 개선, 성능·안정성, test와 검증의 보완, 기존 구조 안의 리팩터링, 문서와 구현의 불일치 해소)을 채우는 것을 개발 task로 `context/ACTIVE_TASKS.yaml`에 두었다. task의 `backlog_ids`와 항목의 `related_task`가 서로를 가리킨다.

### "제안(승인 전)"에서 개발 task로 바꾼 것 (9)

| task | 제목 | 항목 | 우선순위 | merge의 명시 승인 |
|---|---|---|---|---|
| P1-004F (TODO) | Worker 등록의 자격 증명 정리 — 남은 것 (lock과 --replace의 보고는 ADR-031로 닫혔다) | BL-120 | Medium | merge 때 |
| P1-004G (TODO) | Worker CLI가 출력하는 server의 글 | BL-121 | Medium | merge 때 |
| P1-004H (TODO) | 설정 저장소 복구 runbook | BL-084, BL-122 | Medium | merge 때 |
| P1-004I (TODO) | 복구 절차와 훈련의 충실도 | BL-139, BL-140 | Medium | merge 때 |
| P1-004J (TODO) | backup inventory와 검사의 강화 | BL-141, BL-182 | Medium | merge 때 |
| P1-006A (TODO) | Compose 적힌 꼴 reader의 정밀도 | BL-129 | Low | merge 때 |
| P1-006B (TODO) | Compose 검사 suite의 시작과 남은 변형 | BL-130 | Low | merge 때 |
| P1-006C (TODO) | Docker Desktop의 /host_mnt 거짓 실패의 원인 | BL-131 | Medium | merge 때 |
| P1-006D (TODO) | 재는 도구의 Docker 정리 — 남은 도구의 확인과 새 probe의 조건 | BL-132 | Low | 아니오 |

P1-006E는 할 일이 없어 DONE으로 닫았다(BL-128). "제안(승인 전)"으로 남은 task는 없다. ADR-031이 적어 둔 제안 일곱은 task가 아니었고 모두 새 기록·새 계약이나 승인된 결정의 변경이어서 결정이 필요한 것으로 두었다(BL-059, BL-060).

### 새로 만든 개발 task (9)

| task | 제목 | 항목 | 우선순위 | merge의 명시 승인 |
|---|---|---|---|---|
| OPS-010 (TODO) | 기록과 문서의 정합: backlog 감사에서 나온, main의 사실과 다른 기록과 문장 (backlog에서 편입) | BL-010, BL-027, BL-058, BL-091, BL-123, BL-153, BL-156, BL-175, BL-212, BL-214 | Medium | merge 때 |
| P1-005C (TODO) | identity·tenant의 열린 지적과 test 공백, 다시 돌릴 수 있는 변형 검사 (backlog에서 편입) | BL-026, BL-031 | Low | merge 때 |
| P1-001E (TODO) | Worker·gateway의 test 공백과 시간에 기대는 test (backlog에서 편입) | BL-056 | Medium | merge 때 |
| P1-001F (TODO) | Worker·gateway의 작은 결함과 진단: heartbeat 최소 간격의 기준, 전송의 log, status의 다음 pin, 갱신·panic의 log 수준 (backlog에서 편입) | BL-057 | Medium | merge 때 |
| P1-001G (TODO) | 실제 두 PC와 실제 브라우저로 밟지 않은 길의 검증: LAN·NAT 직접 연결, WSS, 실제 인증서 갱신, rollback·공용 scope, 화면의 충돌, HTTPS console (backlog에서 편입) | BL-048 | High | 아니오 |
| P1-003I (TODO) | 설정 저장소와 동기화의 작은 결함과 열린 low: gitexec의 exit 128, 도는 Worker의 경로 확인, test 공백 (backlog에서 편입) | BL-085, BL-086, BL-198 | Medium | merge 때 |
| P1-004K (TODO) | Control Plane의 종료·log 수준·event stream의 열린 low와 test 공백 (backlog에서 편입) | BL-109 | Medium | merge 때 |
| P1-004L (TODO) | 화면(web)의 열린 low와 test 공백: 시간에 기대는 e2e, 계정이 하나뿐인 e2e, 작은 문구 (backlog에서 편입) | BL-114 | Medium | merge 때 |
| OPS-011 (TODO) | Agent 점검·복구 절차와 임시 실행 제한의 추적·해제를 공통 지침에 싣는다 (소유자 지시 24·25, backlog에서 편입) | BL-180 | Medium | merge 때 |

이미 있던 task에 붙인 것: P1-GATE(BL-037, BL-101, BL-202, BL-210), OPS-005(BL-155), 소유자가 미리 정한 P1-003F(BL-072)·P1-003G(BL-073: 설계 승인을 기다린다)·P1-003H(BL-074), 총괄 agent가 2026-12-24에 시작한 P1-003J(BL-069, BL-070, BL-189: task의 기록은 `main`의 것이고 이 변경은 `backlog_ids`만 더했다).

새 task는 모두 TODO다(OPS-011은 P1 gate의 PR #49를 기다려 BLOCKED였고, 그 PR이 2026-12-24에 `main`에 들어와 풀렸다). 순서는 우선순위와 의존성으로 정한다(ADR-036 결정 5·8): Critical·High를 다루는 P1-003J(진행 중)와 P1-001G, PR #45가 들어와 시작할 수 있게 된 P1-003I, P1 gate의 재판정 보고 전에 하는 OPS-010이 먼저다. OPS-011은 2026-12-24의 증분 확인에서 더했다. OPS-010과 OPS-011은 OPS-009가 `main`에 들어와 DONE으로 기록된 뒤에 시작한다(task의 `depends_on`): 그때까지 그 task의 항목은 BLOCKED다(4차 수정). 시작하기 전에 항목의 수용 기준 전체를 지시 23 §6의 목록에 다시 대어 그 결과를 task 기록에 적는다(registry 규칙 13). 목표는 핵심 기능 80, backlog 20이다(고정 비율이 아니다).

SCHEDULED 48개는(task가 이미 있는 BL-072, BL-074, BL-131, BL-132을 빼고) 지금 task로 만들지 않았다: 목표 Phase의 개발 계획을 세울 때 task 목록에 넣는다(ADR-036 적용 세부 4). 모두 `approval_required`가 `no`나 `merge`다: 결정이 필요한 것은 SCHEDULED에 없다.

## 판단이 갈린 것

영역을 읽은 조사와 이 감사의 분류가 다른 곳이다. 소유자나 reviewer가 달리 보면 고친다.

1. **P1-004G, P1-004I, P1-004J**: 영역 조사는 착수 전 승인(NEEDS_APPROVAL)으로 분류했다. 까닭은 인증서·비밀·DB 권한을 다루는 code에 닿는다는 것과, 앞선 지시(지시 9 §4)가 제안을 task로 올리는 것을 소유자의 결정으로 두었다는 것이다. 이 감사는 개발 task로 바꾸고 merge 때의 명시 승인을 남겼다. 근거: 셋 다 독립 리뷰가 낸 medium 결함을 옮겨 둔 것이라 "기존 구현의 결함 수정"이고(지시 23 §6), 인증·권한의 정책이나 모델을 바꾸지 않으며, 그 PR은 어차피 승인 없이는 `main`에 들어가지 못한다. P1-004F도 같은 판단이다. 2026-12-24의 재분류에서 P1-004J 가운데 inventory의 형식을 바꾸는 것(default ACL의 줄)은 그 전에 봉인한 세트를 거부할 수 있는 변경이어서 결정 필요로 따로 뺐다(BL-183).
2. **P1-006D**: 영역 조사는 P1-006C에 합쳐 닫기를 권했다(결함이 있던 도구가 지워졌다). 이 감사는 닫지 않았다: 남은 도구가 조건을 지킨다는 것은 읽어서 본 것이고 돌려서 확인한 적이 없다. 사용자의 결정이나 실제 검증 없이 끝난 것으로 적지 않는다(ADR-036 적용 세부 8).
3. **Worker의 OS service 등록**(BL-049): 한 조사는 READY, 다른 조사는 결정 필요로 냈다. DEPLOY 명세의 P1 문장에 있고 P1 계획에는 없던 것이라 P1 gate가 이것을 요구하는지가 걸려 있다: 결정 필요로 두었다.
4. **PR #1–#17의 독립 리뷰**(BL-023): 세 조사가 READY·High로 냈다. ADR-018은 "진행 중인 task부터" 적용한다고 적었고 소급 리뷰는 어느 기록도 약속하지 않았다: 범위를 넓히는 일이라 결정 필요로 두었다.
5. **Phase prompt의 둘째 줄**(BL-176): 한 조사는 여덟 파일의 공통 문구라 결함이 아니라고, 다른 조사는 고칠 것이라고 보았다. 문장이 P1부터는 사실이 아니므로 남겼다(Low, `prompts/`라 merge 때 승인).
6. **목표가 P2인 것의 READY**: 영역 조사가 READY로 낸 것 가운데 P2의 설계나 장비가 있어야 하는 것은 SCHEDULED로 옮겼다(예: BL-118, BL-071). READY는 task가 있고 오늘 시작할 수 있는 것만이다(4차 수정의 (다)).
7. **ADR-016 한계 19의 우선순위**(BL-069): 최초 감사는 High로 두고 소유자가 올릴 수 있다고 적었다. 2026-12-24에 Critical로 고쳤다(위 "먼저 볼 것"). BL-070은 따로 다시 보아 High로 두었다: 내용이 history에 남는다.
8. **`decision`과 `merge`의 경계**: 최초 감사는 새 의존성·migration·계약의 변경이 걸린 뒤 Phase의 항목을 "개발은 시작할 수 있고 merge 때 승인"으로 두었다(AGENTS.md의 merge 때 승인 목록에 그것들이 있기 때문이다). 재분류에서는 지시 23 §6의 목록을 따라 그런 내용이 든 것을 모두 결정 필요로 옮겼다. 검증 script의 결함 수정과 그 test(gate가 요구하는 것을 바꾸지 않는다)는 `merge`로 남겼고, 새 필수 검사를 더하는 것(BL-181, BL-158)은 결정 필요다. 이 선이 맞는지는 소유자가 정한다.
9. **승인의 기록이 없는 ADR의 한계**: ADR-009, ADR-018의 결정 4–6과 한계, ADR-023, ADR-024, ADR-020의 한계 2–4, ADR-034의 한계 가운데 지시 19가 이름하지 않은 것은 그 ADR이 `main`에 들어와 있어도 받아들인 한계로 닫지 않았다. ADR-034의 한계 4·5(offline, 충돌)만 지시 19 §2를 근거로 닫아 두었다.

## 등록하지 않은 후보 (9)

후보의 문장은 최초 감사 때(06ebcd3)의 것이다. 마지막 열은 2026-12-24의 상태다(`main` 124cfa4에서 다시 보았고, cb37a8b가 바꾼 행은 없다).

| 후보(최초 감사 때의 문장) | 까닭 | 지금 |
|---|---|---|
| P1-003E(저장부터 적용까지 30초)가 main에 없다: PR #45가 열려 있다 | 진행 중인 task(P1-003E의 PR #45, P1-GATE)의 수용 기준 자체다. gate의 필수 항목을 backlog로 옮기면 gate를 비켜 가는 길이 된다(지시 23 §11, ADR-036 결정 10): 등록하지 않고 그 task에 둔다. | 후보의 문장은 최초 감사 때(06ebcd3)의 것이다. PR #45는 2026-12-24 01:00 +09:00(UTC로 2026-12-23T16:00:54Z)에 main에 들어왔다(dde676b): 지금은 사실이 아니다 |
| 실제 두 Mac에서 11개 시나리오를 양방향으로 재는 검증이 남았다(지시 19 §5) | 진행 중인 task(P1-003E의 PR #45, P1-GATE)의 수용 기준 자체다. gate의 필수 항목을 backlog로 옮기면 gate를 비켜 가는 길이 된다(지시 23 §11, ADR-036 결정 10): 등록하지 않고 그 task에 둔다. | P1 gate의 일이다. gate 보고서(PR #49)는 2026-12-24에 main에 들어왔고(124cfa4) 두 Mac의 측정을 싣고 있다: P1-003J 뒤에 영향받는 시나리오를 다시 잰다 |
| P1 gate 보고서가 main에 없다: 초안은 push하지 않은 local branch에 있고 사람 승인이 남았다 | 진행 중인 task(P1-003E의 PR #45, P1-GATE)의 수용 기준 자체다. gate의 필수 항목을 backlog로 옮기면 gate를 비켜 가는 길이 된다(지시 23 §11, ADR-036 결정 10): 등록하지 않고 그 task에 둔다. | gate 보고서는 main에 있다(PR #49, 124cfa4). gate는 통과가 아니다: task P1-GATE는 BLOCKED이고 P2에 들어가지 않았다. 재판정과 사람 승인이 남아 있다 |
| 소유자 지시 19·21·22의 기록과 P1-003E·F·G·H의 task 항목이 main에 없다 | 진행 중인 task(P1-003E의 PR #45, P1-GATE)의 수용 기준 자체다. gate의 필수 항목을 backlog로 옮기면 gate를 비켜 가는 길이 된다(지시 23 §11, ADR-036 결정 10): 등록하지 않고 그 task에 둔다. | 후보의 문장은 최초 감사 때의 것이다. 지시 19·21·22의 기록과 P1-003E·F·G·H의 task 항목은 PR #45와 함께 main에 들어왔다(dde676b): 지금은 사실이 아니다 |
| P1-004I·P1-004J(복구의 남은 것): 실제 운영 data 전에 | gate 보고서 초안의 표 행이다: 가리키는 task의 항목이 따로 등록되어 있다(P1-004F–J, P1-006A–E, OPS-005). | 그대로다 |
| P1-006A–E(Compose와 공급망의 남은 것). P1-006E는 CI의 `linux amd64 (compose)` job과 겹치는지 본다 | gate 보고서 초안의 표 행이다: 가리키는 task의 항목이 따로 등록되어 있다(P1-004F–J, P1-006A–E, OPS-005). | 그대로다 |
| P1-004F–H(감사·관측의 남은 것) | gate 보고서 초안의 표 행이다: 가리키는 task의 항목이 따로 등록되어 있다(P1-004F–J, P1-006A–E, OPS-005). | 그대로다 |
| OPS-005가 IN_PROGRESS로 남아 있다 | gate 보고서 초안의 표 행이다: 가리키는 task의 항목이 따로 등록되어 있다(P1-004F–J, P1-006A–E, OPS-005). | 그대로다 |
| 지시 19 §3이 인용한 '게시 이후 적용 5.4~16초'는 실행 2만의 범위다(전체는 1.8–17.4초) | 결함이 아니다: 지시 19 §3이 인용한 범위는 실행 2의 것이고 전체 범위는 증거에 따로 있다. 고칠 것이 없다(소유자 지시의 원문은 고치지 않는다). | 그대로다 |

진행 중인 task의 수용 기준은 backlog가 아니다. 최초 감사 때 P1-003E의 "저장부터 적용까지 30초"(그 뒤 PR #45로 `main`에 들어왔다), 지시 19 §5의 두 Mac 11개 시나리오 측정, P1 gate 보고서와 그 승인은 **P1 gate의 필수 항목**이었고, 뒤의 둘은 지금도 그렇다. backlog로 옮기면 gate를 비켜 가는 길이 되므로(지시 23 §11) 등록하지 않았다.

## 전체 표 (지시 23 §13)

상태와 우선순위의 뜻은 ADR-036에 있다. "승인"의 값: 아니오 / merge 때(개발은 시작할 수 있다) / 결정 필요(시작 전).

| ID | 발생 Phase | 내용 | 우선순위 | 현재 상태 | 개발 예정 Phase | 승인 필요 여부 |
|---|---|---|---|---|---|---|
| BL-001 | P0 | P0 gate가 P1로 넘긴 일과 P0 gate 항목의 한계 가운데 P1에서 끝난 것 | — | VERIFIED_DONE | — | — |
| BL-002 | P0 | ADR-006·007·010의 한계 가운데 main에서 해소되거나 좁혀진 것 (ADR의 글은 그대로다) | — | VERIFIED_DONE | — | — |
| BL-003 | P0 | ADR-004의 "미검증 / 위험"·구현 기록·개발 보조 도구에 적힌 한계와 경고: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-004 | P0 | ADR-006의 한계(의도적으로 남긴 것) 2·4·6과 결정 5의 예외, 검증의 줄: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-005 | P0 | ADR-008의 한계 1–3과 결정 5(수용시험 기록 형식): 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-006 | P1 | ADR-010의 받아들인 한계와 로그인에 없는 기능 (passphrase 변경, 세션 목록·전체 로그아웃, 재hash, 유출 목록 검사) | — | ACCEPTED_LIMITATION | — | — |
| BL-007 | P1 | ADR-012의 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-008 | P1 | 애플리케이션 DB role로 임의 SQL을 실행할 수 있으면 인증과 역할이 무너진다 (T-23, 미해결로 표기) | — | ACCEPTED_LIMITATION | — | — |
| BL-009 | P0 | 의존성 라이선스를 판정하지 않는다: 허용할 라이선스의 집합이 정해진 적이 없다 | Medium | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-010 | P0 | evals/CASES.json의 remaining이 끝난 일을 남은 것으로 적는다 (AT-001, 002, 004, 008, 026, 028) | Low | BLOCKED | P1 | 아니오 |
| BL-011 | P0 | AT-003(저장소 Adapter 시험, 파생 인덱스 재구축)은 한 번도 실행되지 않았다 | Medium | SCHEDULED | P4 | 아니오 |
| BL-012 | P0 | AT-019의 남은 것 가운데 P2의 것: provider로 가는 전송의 차단과 redaction | High | SCHEDULED | P2 | 아니오 |
| BL-013 | P0 | tenant별 개별 내보내기와 복원은 검증하지 않았다 (AT-026의 남은 것) | Medium | SCHEDULED | P7 | 아니오 |
| BL-014 | P0 | AT-028의 남은 것: 나머지 핵심 모듈의 계약 구현 | Medium | SCHEDULED | P3 | 아니오 |
| BL-015 | P0 | Phase gate 미충족 시 착수 금지를 자동으로 강제하는 장치가 없다 (AT-029) | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-016 | P0 | AI 지침 파일(AGENTS.md·CLAUDE.md·GEMINI.md)의 동기화를 검증하는 수단이 없다 | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-017 | P0 | 이후 Phase에 도입할 의존성(ADR-004 표 C)과 Phase 진입 때의 의존성·공식 문서 재검증 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-018 | P0 | S3 호환 object store의 선택이 P1 ADR에서 내려지지 않았다 | Low | NEEDS_APPROVAL | P4 | 결정 필요 |
| BL-019 | P0 | Antigravity CLI의 공식 문서 검증이 없다 (ADR-005 미검증, P2-004 선행 조건) | High | SCHEDULED | P2 | merge 때 |
| BL-020 | P0 | 상용 CLI의 실제 로그인·세션·취소·재개 smoke와 계정별 조건은 검증하지 않았다 | High | SCHEDULED | P2 | 아니오 |
| BL-021 | P0 | 역할 판단을 OPA로 옮기는 일 (ADR-006 한계 1 → ADR-012 결정 1: P3) | Medium | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-022 | P0 | 조직 기능의 빈 곳: Organization → Team → Workspace 계층, 초대와 구성원 REST API, 기업 IdP(OIDC) | Enhancement | NEEDS_APPROVAL | P7 | 결정 필요 |
| BL-023 | P1 | ADR-018 전에 merge된 PR #1–#17(RLS, 로그인·세션, 역할, 내부 CA·인증서, mTLS gateway, 설정 저장소와 동기화)은 독립 리뷰를 받은 적이 없다 | High | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-024 | P0 | ADR-007 한계 가운데 남은 것: WS terminal 계약, 내지 않는 event type의 schema, SPDX 표기만 본 라이선스 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-025 | P0 | OpenAPI에 예시가 하나도 없다 (lint 규칙 oas3-missing-example을 켜는 것은 BL-205이 묻는다) | Low | SCHEDULED | P2 | 아니오 |
| BL-026 | P0 | P0-003·P0-004·P1-005A·P1-005B의 변형 검사 script가 저장소에 없다 | Low | READY | 관련 모듈 변경 시 | 아니오 |
| BL-027 | P0 | P0·P1 초기 문서의 낡은 문장 (ADR 상태 줄, 결정 기록의 "미정", 계획의 "다음", 위협 모델의 낡은 문장과 겹친 번호, 없는 task P1-007) | Low | BLOCKED | P1 | merge 때 |
| BL-028 | P0 | POLICY_REGISTRY의 implementation이 30개 모두 not_started다 | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-029 | P0 | 개발 PC의 권한 승인 우회 alias 제거가 확인되지 않았다 (T-20, 열린 위험 1) | Medium | BLOCKED | P1 | 아니오 |
| BL-030 | P1 | 요청 수·연결 수 제한이 없다: 로그인·조직 생성·idempotency, 등록 endpoint와 gateway의 접속, 설정 REST | Medium | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-031 | P1 | P1-005A·B의 열린 지적과 test 공백 — internal/identity, 로그인 handler, internal/tenant | Low | READY | 관련 모듈 변경 시 | merge 때 |
| BL-032 | P1 | 만료된 세션·설정 code·enrollment code·idempotency 기록을 치우는 주기 작업과 보존 정책이 없다 (폐기된 Worker·인증서 기록의 보관 기간 포함) | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-033 | P1 | 로그인이 그 브라우저가 가지고 있던 세션을 끝내지 않는다 (사용자 결정 대기) | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-034 | P0 | ADR-004 표 B와 DEPLOY 명세가 정한 sqlc·koanf를 쓰지 않는다 | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-035 | P0 | Windows와 Intel에서의 실행은 검증하지 않았다: Windows Worker는 고려하지 않았다 (ADR-013 한계 16) | Enhancement | NEEDS_APPROVAL | P7 | 결정 필요 |
| BL-036 | P0 | 위협 모델에서 "계획"으로 남은 통제와 TG-09가 요구하는 통제(sandbox, egress allowlist, redaction)를 만드는 task가 task 목록에 없다 | High | SCHEDULED | P2 | 아니오 |
| BL-037 | P1 | main의 task 기록 가운데 P1 gate의 재판정 때 맞출 것: P1-001B의 pull_request(#13), task P1-GATE의 delivery, P1-003D의 delivery.approval의 … | Medium | BLOCKED | P1 | 아니오 |
| BL-038 | P1 | ADR-011의 받아들인 한계 (묶음) | — | ACCEPTED_LIMITATION | — | — |
| BL-039 | P1 | ADR-013의 받아들인 한계 (묶음: 3·5·7·8·11·13·14·19·22·24) | — | ACCEPTED_LIMITATION | — | — |
| BL-040 | P1 | ADR-033의 한계 1·2·4: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-041 | P1 | ADR-011·013의 한계 가운데 뒤 task가 대체한 것 (TLS 없는 등록 길, 인증서 갱신 없음, gateway 인증서 교체, sequence 재생, 동시 enroll) | — | SUPERSEDED | — | — |
| BL-042 | P1 | ADR-011·013의 한계와 P1-001C 리뷰의 medium 가운데 main에서 닫힌 것 | — | VERIFIED_DONE | — | — |
| BL-043 | P1 | 구성원을 tenant에서 빼면 그 사람의 Worker를 폐기할지 (ADR-011 한계 6, 다시 묻기로 한 결정) | Medium | NEEDS_APPROVAL | P7 | 결정 필요 |
| BL-044 | P1 | P3가 일을 내려보내기 직전에 인증서를 다시 확인한다 (ADR-013 한계 3) | High | SCHEDULED | P3 | merge 때 |
| BL-045 | P1 | 실제 macOS Keychain과 Linux Secret Service에서 Worker key의 보관과 갱신을 돌려 본 적이 없다 (ADR-013 한계 15) | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-046 | P1 | 운영자 인증서 방식(시스템 root)은 실제 공인 인증서로 확인한 적이 없다 (ADR-013 한계 17) | Medium | BLOCKED | P7 | 아니오 |
| BL-047 | P1 | Linux 실제 기기에서의 Worker smoke가 없다 (desktop의 Secret Service, 세션 없는 Linux의 0600 보관) | Medium | BLOCKED | P2 | 아니오 |
| BL-048 | P1 | 실제 두 PC와 실제 브라우저로 밟지 않은 길: LAN·NAT의 직접 연결(AT-004), WSS의 실제 경로, 실제 binary의 인증서 갱신, rollback·공용 scope·resolve, 화면의 실제 충돌, … | High | READY | P2 | 아니오 |
| BL-049 | P1 | aeos-worker를 OS service(launchd user agent, systemd user unit)로 등록하는 것이 없다: DEPLOY 명세의 P1 문장에 있고 P1 계획에는 없었다 (ADR-013 … | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-050 | P1 | "약함"으로 보고한 Worker에 높은 위험의 일을 주지 않는 것 (ADR-013 결정 6) | Medium | SCHEDULED | P3 | 아니오 |
| BL-051 | P1 | protocol version의 범위(min/max) 협상은 version이 둘이 될 때 한다 (ADR-013 결정 3) | Low | SCHEDULED | P3 | merge 때 |
| BL-052 | P1 | 규모·부하·장시간을 잰 적이 없다: Worker 수, 시간 단위의 연결 유지, 실제 회선 단절, 설정 동기화의 규모, event stream의 부하와 proxy, 기다리는 AwaitConfig의 서버 비용 | Medium | SCHEDULED | P3 | 아니오 |
| BL-053 | P1 | WSS 터널이 deprecated인 x/net/http2.Server.ServeConn을 쓴다 (ADR-033 한계 3) | Medium | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-054 | P1 | 개발 Compose(make dev-up)에는 `--gateway-wss`를 켤 길이 없다 | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-055 | P1 | 공개 저장소에 남은 개인 경로: main의 증거 파일 30개에 home directory의 절대 경로가 있고, 원격 branch의 앞선 commit에는 가리기 전의 파일이 있다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-056 | P1 | Worker·gateway의 test 공백과 시간에 기대는 test — internal/gateway, internal/worker, cmd/worker (P1-001A–D와 P1-004B의 열린 low) | Medium | READY | P2 | merge 때 |
| BL-057 | P1 | Worker·gateway의 작은 결함과 진단: heartbeat 최소 간격의 기준 시점, 전송(gRPC·WSS)의 log, `status`의 다음 pin, 갱신이 나지 않은 까닭의 log 수준, gateway … | Medium | READY | P2 | merge 때 |
| BL-058 | P1 | P1-001C·D의 열린 low(문서와 기록)와, ADR-031이 승인되면 더하기로 한 문장이 ADR-013·011·024에 없다 | Medium | BLOCKED | P1 | merge 때 |
| BL-059 | P1 | ADR-031의 제안(승인 전) 가운데 새 기록·새 계약·RLS가 필요한 것 다섯: 접속 주소의 기록과 알림, 인증서 거절의 감사 기록, 다음 pin을 받은 Worker의 화면, 감사 행과 인증서 행을 읽는 길, … | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-060 | P1 | ADR-031의 제안(승인 전) 가운데 Worker의 key 처리를 바꾸는 것 둘: 쓰는 key를 지금 읽지 못할 때 기다리며 다시 묻기, lock을 건 directory의 handle에서 파일 열기(openat) | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-061 | P1 | P3의 Assign·Cancel이 durable update와 stream을 쓰기 전에: stream send마다의 시간 제한, 갱신 인증서 하나로만 검증한 durable update·replay의 재검토 | High | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-062 | P1 | 갱신 사슬의 총수명 상한(탈취된 key의 "최대 7일"이 갱신으로 바뀐다): 상한 없음(구현된 그대로)과 상한을 두는 대안 가운데 소유자가 고르는지 묻는다 | Medium | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-063 | P1 | P1-001D의 초기 round가 남긴 test 공백과 7차 검증에서 찾은 날짜 폭탄은 main에서 닫혔다 | — | VERIFIED_DONE | — | — |
| BL-064 | P1 | 앞선 시도(branch agent/P1-001D-1과 Codex의 commit되지 않은 작업)에만 있던 것 | — | SUPERSEDED | — | — |
| BL-065 | P1 | 남겨 둔 것의 정리: merge된 작업 branch와 옛 worktree, 복구 때 만든 backup ref 22개, OPS-003이 소유자의 기계와 GitHub에 남긴 것(volume, 도구 directory, … | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-066 | P1 | Codex reviewer가 sandbox 때문에 Go를 build·실행하지 못한 round(2차 B, 4차 B) | Low | SCHEDULED | P2 | merge 때 |
| BL-067 | P1 | ADR-031 한계 가운데 알고 받아들인 것 (후속 약속 없음) | — | ACCEPTED_LIMITATION | — | — |
| BL-068 | P1 | ADR-014–017·028의 한계 가운데 뒤 task가 main에서 메운 것 열 | — | VERIFIED_DONE | — | — |
| BL-069 | P1 | Worker가 revision을 놓는 순간에 같은 파일에 쓴 저장을 그 PC에서 잃는다 (ADR-016 한계 19, ADR-015 한계 8): data 유실, task P1-003J가 고친다 | Critical | READY | P1 | merge 때 |
| BL-070 | P1 | ADR-034 한계 14: 게시를 보내는 동안 이전 내용으로 되돌린 저장이 덮어쓰인다 (task P1-003J가 고친다) | High | READY | P1 | merge 때 |
| BL-071 | P1 | 두 PC의 도구가 같은 파일을 번갈아 고쳐 쓰면 끝없이 게시된다: 막는 장치가 없다 (ADR-016 한계 16, ADR-034 한계 9) — P2에서 정하기로 한 것 | High | SCHEDULED | P2 | merge 때 |
| BL-072 | P1 | N26(ADR-034 한계 12): 크기 상한 가까이에서의 일부 게시 — 무관한 익은 변경이 그 변경이 멈출 때까지 늦어진다 | Medium | SCHEDULED | P2 | merge 때 |
| BL-073 | P1 | N27(ADR-034 한계 15): 여러 PC가 같은 scope에 번갈아 쉬지 않고 게시하면 한 PC의 게시가 받아들여지는 시간에 상한이 없다 | High | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-074 | P1 | N46과 같은 함수의 빠진 test 둘: 옛 journal의 되돌리지 못한 적용이 head가 생긴 뒤에도 revision을 이름해 보고되지 않는다 | Low | SCHEDULED | 관련 모듈 변경 시 | 아니오 |
| BL-075 | P1 | head가 바뀐 뒤 Worker가 알기까지 한 주기(15초)가 걸리고 주기를 바꾸는 flag가 없다 | — | DUPLICATE | — | — |
| BL-076 | P1 | 실제 Runtime 설정(~/.claude, ~/.codex 등)으로의 변환은 P2 adapter다 | High | SCHEDULED | P2 | merge 때 |
| BL-077 | P1 | 승인된 실행 파일(Skill·MCP·hook)의 동기화는 승인 절차가 생긴 뒤다 | Enhancement | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-078 | P1 | PolicyVersion을 올리면 그 전의 revision 전부가 rollback 대상에서 빠진다: 올리는 task가 정하기로 한 것 | Medium | NEEDS_APPROVAL | 관련 모듈 변경 시 | 결정 필요 |
| BL-079 | P1 | 설정 저장소는 자라기만 한다: gc도 scope별 크기 한도도 disk 감시도 없고, 위협 모델은 없는 task P1-007을 가리킨다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-080 | P1 | 게시는 DB transaction(scope 잠금, membership 잠금)을 잡은 채 git을 실행한다 | Medium | SCHEDULED | P3 | merge 때 |
| BL-081 | P1 | 공용 scope에 게시할 client 도구가 없다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-082 | P1 | scripts/ci-preflight.sh의 주석과 진단 문구가 잰 경계(2.37.3)와 다르고, 제품과 읽는 규칙이 다르다 | Low | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-083 | P1 | git 최소 version을 잰 경계인 2.37.3으로 내리는 대안 | — | REJECTED | — | — |
| BL-084 | P1 | SQL로 넣은 revision 행 때문에 막힌 scope를 푸는 절차가 없다 | Medium | READY | P2 | 아니오 |
| BL-085 | P1 | 설정 동기화의 작은 결함 둘: gitexec.OK가 git의 exit 128(오류)을 "없다"로 돌려준다, 도는 Worker의 설정 follower(configsync.New)가 상대 경로 확인을 거치지 않는다 | Medium | READY | P2 | 아니오 |
| BL-086 | P1 | 설정 저장소와 동기화의 열린 low와 test 공백 — internal/configrepo, internal/configspec, internal/gitexec, internal/worker/configsync … | Low | READY | 관련 모듈 변경 시 | merge 때 |
| BL-087 | P1 | migration 00007·00008·00009를 되돌린 schema에 binary를 띄워 보지 않았다 | Low | SCHEDULED | P5 | 아니오 |
| BL-088 | P1 | 승인 기록 없이 "제안"으로 남은 ADR의 상태 줄(ADR-009, 018의 결정 4–6, 021, 023, 024)과, 승인된 ADR-014–017의 한계 가운데 뒤 task가 메운 것에 그 구절이 없다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-089 | P1 | P1-003A·B 리뷰의 medium 가운데 한계로 받아들인 것 셋 (한 sync directory를 두 Worker가 쓰는 것, PC 쪽 pack 실패의 구분, 파일↔directory 바꿈) | — | ACCEPTED_LIMITATION | — | — |
| BL-090 | P1 | P1-002·P1-003A–C의 열린 low 가운데 한계로 적고 받아들인 것 — internal/configrepo, internal/worker/configsync, internal/gateway | — | ACCEPTED_LIMITATION | — | — |
| BL-091 | P1 | 열린 low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 포함) | Low | BLOCKED | P1 | merge 때 |
| BL-092 | P1 | ADR-014 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-093 | P1 | ADR-015 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-094 | P1 | ADR-016 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-095 | P1 | ADR-017 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-096 | P1 | ADR-028 받아들인 한계와 하지 않은 대안 | — | ACCEPTED_LIMITATION | — | — |
| BL-097 | P1 | ADR-030 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-098 | P1 | P1-003D의 증거가 한계로 적은 넷(절대 경로의 link, 말없는 "기록 없음", TOCTOU, Windows): 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-099 | P1 | ADR-034의 한계 4·5: offline 동안의 변경과 충돌은 30초 요구사항의 범위 밖이다 (소유자가 요구사항에서 정한 것) | — | ACCEPTED_LIMITATION | — | — |
| BL-100 | P1 | PRD 22행을 '이벤트 시각 → 적용 시각'으로 직접 재는 검증: 정의가 바뀌었다 | — | SUPERSEDED | — | — |
| BL-101 | P1 | P1 gate의 재판정 때 고칠 것(gate 보고서가 main에 들어온 뒤에도 열려 있다): 돌리지 않은 smoke 변형 다섯, 절차서에 없는 실행 2의 두 가지, 증거 README의 RSS 범위, PR … | Low | BLOCKED | P1 | 아니오 |
| BL-102 | P1 | P1 gate의 판정에 닿는 소유자의 결정 넷: 조건부 승인이 정책에서 인정되는가(P2 진입), P1-004B(#30) 승인의 읽기(Exit Criterion 13, ADR-029 결정 7 (가)), PRD의 … | High | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-103 | P1 | AT-023의 남은 절반: 작업·attempt·승인 event와 승인/중단 UI | High | SCHEDULED | P3 | 아니오 |
| BL-104 | P1 | ADR-019의 한계 1·2·4·5·7·8·10·13·15·17·18(event 저장과 SSE): 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-105 | P1 | ADR-021의 한계(2·3·4·7·8·9·12·14·15·17)와 P1-004D에서 결정으로 적은 화면의 동작: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-106 | P1 | ADR-023의 한계 가운데 후속을 약속하지 않은 것(/settings/sync와 파일 목록 읽기): 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-107 | P1 | P3-001의 bus를 설계할 때 다시 정할 것: NOTIFY가 commit을 한 줄로 세운다, NOTIFY를 그 database의 모든 login이 듣는다(받아들인 medium), 재생 창이 tenant마다 최근 … | Medium | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-108 | P1 | 화면 영역에서 뒤 task가 main에서 닫은 것 (브라우저로 본 재생, 배포 build가 화면을 먼저 짓는 것, e2e container의 정리) | — | VERIFIED_DONE | — | — |
| BL-109 | P1 | Control Plane의 종료·log 수준·event stream의 열린 low와 test 공백 — cmd/controlplane, internal/controlplane, internal/events … | Medium | READY | P2 | merge 때 |
| BL-110 | P1 | CI에 job을 더하는 제안 둘: 브라우저 test를 WebKit·Firefox로 넓히기(지금은 Chromium 하나), 복구 훈련을 CI의 job으로 두기 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-111 | P1 | 접근성을 도구와 보조 기술로 확인하지 않았다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-112 | P1 | 없는 화면: tenant 만들기, 구성원 관리, 세션 만료 표시, 등록 명령의 gateway 주소 | Enhancement | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-113 | P1 | "나는 이 사람·tenant라고 알고 있다"를 요청에 싣는 보호는 복원에만 있다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-114 | P1 | 화면(web)의 열린 low와 test 공백: test가 보지 않는 것, 시간에 기대는 e2e와 원인을 모르는 한 번의 실패, 계정이 하나뿐인 e2e, 꾸밈 없는 기본 오류 화면, `session_moved`의 문구 | Medium | READY | P2 | merge 때 |
| BL-115 | P1 | 화면 영역에서 뒤의 결정과 구현이 대체한 것 (runner·context 문서의 low, /settings/sync 명세와 결정 D20, git stderr의 log) | — | SUPERSEDED | — | — |
| BL-116 | P1 | UI 명세 가운데 P1이 만들지 않은 것: /overview·/workers의 빈 곳, 나머지 화면 열 개, 자연어 명령과 terminal attach | Enhancement | SCHEDULED | P2 | 아니오 |
| BL-117 | P1 | 검증 실패의 감사 기록을 찾는 읽기가 tenant의 감사 기록을 훑는다: (tenant_id, action, target) 색인이 없다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-118 | P1 | 게시된 revision의 파일 목록 읽기가 모든 tenant의 Worker pack과 자리 넷을 나눠 쓰고 요청 수 제한이 없다(위협 모델의 열린 위험 58). 거부의 감사 기록은 공용 DB pool의 … | High | SCHEDULED | P2 | 아니오 |
| BL-119 | P1 | #24(P1-004E)가 감사 도구에서 NOT_VERIFIED로 남는다: #29가 대체했다는 기록 | — | DUPLICATE | — | — |
| BL-120 | P1 | P1-004F: Worker 등록의 자격 증명 정리와 동시성 — lock과 `--replace`의 보고는 main에 있고(ADR-031), 실패한 등록의 새 key·인증서의 보고, auto 보관의 keychain … | Medium | PARTIALLY_IMPLEMENTED | P2 | merge 때 |
| BL-121 | P1 | P1-004G: Worker CLI가 server가 쓴 글을 그대로 출력한다 — 여섯 절 모두 main에서 그대로다 | Medium | READY | P2 | merge 때 |
| BL-122 | P1 | P1-004H: 설정 저장소 복구 runbook — 세 절차와 그것을 실제로 치는 test가 main에 없다 | Medium | READY | P2 | merge 때 |
| BL-123 | P1 | 기록의 보존: P1-004B의 리뷰받은 head와 제안 task의 출처 commit이 원격에 없다(local branch에만 있다). 독립 리뷰 보고서 원문 가운데 저장소에 없는 것이 있다 | Medium | BLOCKED | P1 | 아니오 |
| BL-124 | P1 | 닫힌 PR #25의 처분 기록(replaced_by 30)이 main의 CLOSED_UNMERGED.json에 없다 | — | VERIFIED_DONE | — | — |
| BL-125 | P1 | ADR-024의 한계 가운데 후속을 약속하지 않은 것(한계 1–5, 7–9, 11, 13–16, 20과 결정 4): 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-126 | P1 | trace는 '등록 요청 → 그 Worker의 접속'만 잇는다: 실행·판단·평가 연결은 P3 (AT-024 PARTIAL) | Low | SCHEDULED | P3 | merge 때 |
| BL-127 | P1 | 보안 명세의 감사 항목 가운데 서명 export, 별도 append credential, 삭제·보존 규정이 없고 배정된 task도 없다 | Medium | NEEDS_APPROVAL | P5 | 결정 필요 |
| BL-128 | P1 | P1-006E: Compose 배포의 smoke를 Linux CI에서 돌린다 — main에서 이미 돈다 | — | VERIFIED_DONE | — | — |
| BL-129 | P1 | P1-006A: 적힌 꼴 reader가 렌더링 없이도 Compose가 거부하는 꼴 넷을 거부한다 | Low | READY | P2 | merge 때 |
| BL-130 | P1 | P1-006B: Compose 검사 suite의 시작과 남은 변형, f418d8e 리뷰의 열린 low, 증거와 재는 도구의 low | Low | READY | P2 | merge 때 |
| BL-131 | P1 | P1-006C: Docker Desktop에서 make test-compose가 /host_mnt 경로로 거짓 실패하는 원인 | Medium | SCHEDULED | P2 | merge 때 |
| BL-132 | P1 | P1-006D: 재는 도구의 Docker 정리 — 결함이 있던 도구는 지워졌다. 남은 도구의 확인과 새 probe의 조건이 남았다 | Low | SCHEDULED | P2 | 아니오 |
| BL-133 | P1 | P1-006이 main에 들어간 뒤의 기록 정리 — PR #37에 있었다(그 PR은 2026-12-24에 main에 들어왔다) | — | DUPLICATE | — | — |
| BL-134 | P1 | ADR-025의 한계(1·2·3·6·7과 본문 둘째 항목): 소유자가 받아들이는지 묻는다 | Medium | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-135 | P1 | 증거의 "돌리지 않은 것" 가운데 그 뒤에 돌린 것 (한계 8, Python 3.12, 다른 Compose version, CI) | — | VERIFIED_DONE | — | — |
| BL-136 | P1 | Compose 설치에서의 backup·복원 절차가 없다 (ADR-025 한계 5) | Medium | PARTIALLY_IMPLEMENTED | P2 | 아니오 |
| BL-137 | P1 | P1-006의 SBOM·scan 산출물이 EVOLUTION 명세의 요구를 채우는지의 확인 (P3-007, TG-10) | High | SCHEDULED | P3 | 아니오 |
| BL-138 | P1 | 공급망 검증의 범위 밖: container image의 OS package, Go toolchain·Node, 출시 서명, 도구 binary의 hash 고정 | Medium | NEEDS_APPROVAL | P5 | 결정 필요 |
| BL-139 | P1 | P1-004I: 복구 절차와 훈련의 충실도 — 여덟 절 가운데 일곱이 main에서 그대로다 (M24, B-M6 포함) | Medium | READY | P2 | merge 때 |
| BL-140 | P1 | 복구 훈련의 열린 low와, 격리된 fixture로 지금 확인할 수 있는 미검증 열둘, 훈련이 통합 test package 안에 있어 부하가 큰 기계에서 10분 제한을 넘는 것 (P1-004C) | Medium | READY | P2 | merge 때 |
| BL-141 | P1 | P1-004J: backup inventory를 읽는 session의 quote_all_identifiers(B-M4) — 호환되는 수정이고 main에서 그대로다 | Medium | READY | P2 | merge 때 |
| BL-142 | P1 | 검증 target의 작은 결함: `make restore-test`가 test를 하나도 돌리지 않아도 exit 0이다 (`scripts/test-integration.sh`의 비밀번호 인자는 BL-208로 나눴다) | Low | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-143 | P1 | ADR-026의 한계(1–6, 9, 10, 12, 14, 15, 17–22): 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-144 | P1 | backup의 규모와 운영 수준: 큰 표의 inventory(약 3350만 행에서 실패할 것이다), 크기·시간·내구성의 미검증, RPO·RTO를 목표와 견준 적이 없다(backup의 주기가 없다), … | Medium | SCHEDULED | P7 | merge 때 |
| BL-145 | P1 | 실제 운영 cluster에서의 backup: 운영자 login의 비밀번호 보관·교체와 server log의 보존 기간이 정해지지 않았고, backup role의 신설과 실제 복구는 한 번도 하지 않았다(소유자가 … | Medium | NEEDS_APPROVAL | P5 | 결정 필요 |
| BL-146 | P1 | 미검증 목록의 'Linux와 CI에서 돌리지 않았다'는 지난 것이다 | — | VERIFIED_DONE | — | — |
| BL-147 | P1 | 옛 branch agent/P1-004C-1과 round 사이에 뺀 것들: main에 없는 것은 모두 대체되었다 | — | SUPERSEDED | — | — |
| BL-148 | P1 | AT-025의 남은 것: 파생 저장소의 리빌드 | Medium | SCHEDULED | P4 | 아니오 |
| BL-149 | P1 | backup 세트가 담는 것은 PostgreSQL과 Git뿐이다: 뒤 Phase의 저장소는 그때 넓힌다 | Medium | SCHEDULED | P3 | 아니오 |
| BL-150 | P1 | self-hosted runner 등록 둘: 소유자가 삭제를 승인했고(지시 26 §1) 지워졌으며(등록 0) 그 결정과 삭제의 기록이 PR #37로 main에 들어왔다 | — | VERIFIED_DONE | — | — |
| BL-151 | P1 | OPS-007의 나머지(PR #37)는 main에 들어왔고(cb37a8b, 2026-12-24) main의 CI가 통과했다. 남은 것: main의 task OPS-007의 기록이 실제와 맞게 채워지는 것 | High | PARTIALLY_IMPLEMENTED | P1 | merge 때 |
| BL-152 | P1 | PR #36이 독립 리뷰와 문서 없이 main에 들어간 것 (새 문맥 reviewer 1차 high) | — | DUPLICATE | — | — |
| BL-153 | P1 | P1-004C의 구현 provider가 main의 기록에 Claude Code로 적혀 있다 (Codex 2차 N2 medium) | Medium | BLOCKED | P1 | 아니오 |
| BL-154 | P1 | ADR-032의 한계 1–8(한계 8은 ADR-022에서 남는 한계다): 소유자가 받아들이는지 묻는다 (ADR-032는 PR #37로 main에 들어왔다) | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-155 | P1 | OPS-005: 쌓은 PR이 main이 아닌 branch로 merge되는 일의 재발 방지 — 감사 도구의 판정과 기록 꼴(ADR-029 결정 10)이 main에 없다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-156 | P1 | 운영 기록의 남은 것: 첫 지시 §7의 문서 대조(TASK_CATALOG·TRACEABILITY·ROADMAP)가 끝나지 않았고, 지시 7·8의 한 번 하는 일(개발 속도의 측정, 병렬 개발 상태의 인계)이 … | Low | BLOCKED | P1 | 아니오 |
| BL-157 | P1 | 소유자 지시 원문 가운데 main에 없던 것: 6·7·8·10은 PR #37로, 24·25와 PR #30·#38의 승인 기록은 PR #49로 main에 들어왔다 | — | VERIFIED_DONE | — | — |
| BL-158 | P1 | validator가 task의 `delivery`를 검사하지 않는다: '따로 제안한다'고 적고 제안이 없다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-159 | P1 | ADR-029의 한계(2·3·5–12)와 OPS-006에서 Codex가 "미뤄도 된다"고 한 감사 도구의 low: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-160 | P1 | 운영 task의 후속 가운데 main에서 끝난 것 일곱 (B11-M1, 쌓은 PR 셋의 정상화, C7, ADR-022 한계 2, #19→#20, OPS-006-next branch, PR #46의 flaky … | — | VERIFIED_DONE | — | — |
| BL-161 | P1 | main에 GitHub의 보호 규칙이 없다: 켜는 것은 소유자의 결정 (ADR-018 한계 1, ADR-020 C5, ADR-029 한계 4) | High | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-162 | P1 | ADR-018의 한계 2–6과, PR #18(운영 지침의 도입)이 독립 리뷰 없이 들어간 것: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-163 | P1 | ADR-020 C1(세 번째 provider)의 답이 ADR-020과 P2 prompt에 적혀 있지 않다: 지시 19 §9가 Antigravity CLI로 정했다 | Medium | SCHEDULED | P2 | merge 때 |
| BL-164 | P1 | ADR-020 C2: Orchestrator가 provider를 사람 없이 실행하는 길 (대화형만 / 공식 허용이 확인된 무인 surface / API key profile과 예산) | High | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-165 | P1 | 둘째 Mac에서 Claude Code를 `-p`로 실행한 것은 orchestrator의 해석이다: 소유자의 확인이 기록에 없다 | High | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-166 | P1 | ADR-020 C3·C6·C8: POL-027의 최초 도입 Phase(P5)와 자체 project 등록(P4-000)의 순서, "제한된 self-development"의 해석, 경미한 작업의 리뷰 | High | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-167 | P1 | ADR-020 C4: 승인된 대체 provider 표가 없다 — 초안은 P3-007, 승인은 소유자 | High | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-168 | P1 | 개발 주체의 전환에서 P3에 둔 것: orchestrator, 전환 gate의 조건 열 개(TG-01–TG-10, 모두 NOT_RUN), 없는 역할 prompt 셋, 대체 표의 초안 | High | SCHEDULED | P3 | merge 때 |
| BL-169 | P1 | ADR-020의 한계 2–4: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-170 | P1 | ADR-022의 한계 여섯과 ADR-025 한계 1(NAS runner의 Compose plugin)은 CI가 hosted runner로 바뀌어 없어졌다 | — | SUPERSEDED | — | — |
| BL-171 | P1 | ADR-022의 한계 가운데 남는 것(1·7·8: ADR-032의 한계 1·2·4로 이어진다): 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-172 | P1 | ADR-027의 한계 1–4: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-173 | P1 | ADR-035의 한계 1–5: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-174 | P1 | ADR-035를 PR #45에 처음 적용한 기록이 아직 없다 (지시 20의 8절) | — | VERIFIED_DONE | — | — |
| BL-175 | P1 | OPS-002 열린 low — 증거 문서의 누락 둘(2차 줄의 context low, "거의 해결"로 본 것) | Low | BLOCKED | P1 | 아니오 |
| BL-176 | P0 | Phase prompt 여덟의 둘째 줄이 모두 "이전 phase gate 기록 확인(없음: P0)"이다 | Low | SCHEDULED | P2 | merge 때 |
| BL-177 | P1 | offline 뒤 재접속의 간격: 길을 다시 연 때부터 적용까지 36–42초가 걸린 시행이 있다 (P1-003E의 두 Mac 측정, 시나리오 9) | Low | SCHEDULED | P2 | merge 때 |
| BL-178 | P1 | 부하가 큰 장비에서 가벼운 확인(1초 간격)의 간격을 늘리는 것 — 리뷰의 제안이고 지금 규모의 측정에서는 문제가 없었다 | Low | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-179 | P1 | 재시작 뒤의 되돌리기 실패는 원인이 무엇이든 `apply.not_undone`으로 이름한다 (P1-003E 11차 자체 점검 L3) | Low | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-180 | P1 | Agent 점검·복구 절차와 agent가 만든 임시 실행 제한의 추적·해제(지시 11–18의 16절, 지시 24·25)가 공통 지침 문서에 없다 | Medium | BLOCKED | P1 | merge 때 |
| BL-181 | P1 | registry와 task 목록의 어긋남을 거부하는 검사(scripts/validate_bundle.py)가 main에 없다: 검증 script의 변경이라 OPS-009에서 빼 따로 승인을 기다린다 | Medium | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-182 | P1 | P1-004J의 low와 test: 허용 목록 밖 key와 parameter 순서의 test, 거부 문장(B-L18, B-L19), internal/backup의 열린 low | Low | READY | P2 | merge 때 |
| BL-183 | P1 | 빈 default ACL 항목이 backup의 대조에 보이지 않는다(B-M5): 고치려면 inventory의 형식이 바뀌어 그 전에 봉인한 세트를 거부할 수 있다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-184 | P1 | 소유자의 장비에서 gateway의 listener를 LAN에 여는 검증(AT-004의 직접 연결 단계)을 해도 되는가: 사전 허락이나 격리 환경이 필요하다 | High | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-185 | P1 | 폐기된 Worker의 stream이 다음 heartbeat까지 살아 있고, 화면은 그 전에 connected=false다 | — | ACCEPTED_LIMITATION | — | — |
| BL-186 | P1 | ADR-009의 위험 3–6과 P1-000 증거의 미대조 항목: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-187 | P1 | ADR-034의 한계 1·3·6·7·8·11·13과 결정 7의 느린 look: 소유자가 받아들이는지 묻는다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-188 | P0 | 다중 tenant 운영(P7) 전에 T-23을 다시 평가한다: 애플리케이션 DB role로 임의 SQL을 실행할 수 있으면 인증과 역할이 무너진다 | Medium | SCHEDULED | P7 | 아니오 |
| BL-189 | P1 | 쓰다가 2초 넘게 멈춘 저장은 쓰다 만 내용이 게시될 수 있다 (ADR-034 한계 2: 보이는 이름의 임시 파일도 같다) | Critical | READY | P1 | merge 때 |
| BL-190 | P0 | AT-019의 남은 것 가운데 P3의 것: 요청자와 승인자의 분리, 오래된 승인의 재사용, task 경로의 교차 tenant | High | SCHEDULED | P3 | 아니오 |
| BL-191 | P0 | AT-019의 남은 것 가운데 P4의 것: 검색 경로의 교차 tenant | High | SCHEDULED | P4 | 아니오 |
| BL-192 | P1 | 개발 주체의 전환에서 P2에 둔 것: provider adapter와 실제 provider 호출(P2-001–P2-005), P3-006·007·P4-000의 기간 추정 | High | SCHEDULED | P2 | 아니오 |
| BL-193 | P1 | 개발 주체의 전환에서 P4에 둔 것: 이 저장소를 관리 대상 project로 등록하고(P4-000) 자체 개발 runbook을 켠다 | High | SCHEDULED | P4 | merge 때 |
| BL-194 | P1 | 세 번째 provider를 독립 리뷰의 역할에 넣는 것은 C1의 답과 P2의 검증 뒤다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-195 | P1 | Worker 하나가 재생 창을 채울 수 있다: gateway에 접속 빈도 제한이 없다 | Medium | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-196 | P1 | ADR-011 한계 19: serve --ca-dir의 정상 기동은 손으로 한 binary smoke로만 확인했다 | — | VERIFIED_DONE | — | — |
| BL-197 | P1 | ADR-015 한계 6 'scope의 종류가 서명에 없다'는 서명 text v2가 닫았다 | — | VERIFIED_DONE | — | — |
| BL-198 | P1 | Worker test의 가짜 저장소가 만드는 rollback commit은 실제 Store.Restore의 것과 author·message가 다르다 | Low | READY | 관련 모듈 변경 시 | 아니오 |
| BL-199 | P1 | PR #37(OPS-007의 나머지)이 backlog로 남긴 low 둘: e2e job의 중복 `make web-install`(Codex L6), ADR-032 결정 5의 `(e2e)` 범위 문장 (그 PR의 … | Low | PARTIALLY_IMPLEMENTED | 관련 모듈 변경 시 | merge 때 |
| BL-200 | P1 | ADR-032에서 agent가 정한 것 다섯(job 나누기와 check 이름, cache 저장 규칙, 더한 검사, fork run 승인 설정의 상향, 제한 시간의 값): 소유자가 되돌릴 수 있다고 적혀 main에 … | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-201 | P1 | PR #33의 열린 low L7·L8·L9(감사·복구 기록의 문장)는 main에서 고쳐졌다 | — | VERIFIED_DONE | — | — |
| BL-202 | P1 | P1 gate 보고서(PR #49)의 독립 리뷰 4차가 남긴 low 가운데 재판정을 기다리는 둘: PR #48의 리뷰 상태, 다시 잴 목록의 빠진 행과 Compose 정의의 기록 | Low | BLOCKED | P1 | 아니오 |
| BL-203 | P0 | AT-019의 남은 것: 전 경로 redaction 검증 (AT-019가 PASSED가 되기 전의 조건) | High | SCHEDULED | P4 | 아니오 |
| BL-204 | P1 | 복구의 끝까지 가는 훈련이 없다: Compose fixture에서 backup → 새 volume에 복원 → 대조 → key 복구 → Control Plane 기동 → Worker 재접속 | Medium | SCHEDULED | P2 | 아니오 |
| BL-205 | P0 | OpenAPI lint 규칙 oas3-missing-example을 켤지: 소유자의 결정 (예시가 채워진 뒤) | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-206 | P1 | `@types/node`가 20.19.43이다: vitest의 peer(^22 \|\| >=24)와 실행 Node(26)에 맞지 않는다 | Low | NEEDS_APPROVAL | 관련 모듈 변경 시 | 결정 필요 |
| BL-207 | P1 | 12초 안정화 대기를 적용한 뒤의 동기화 속도 개선: data 안정성을 지키면서 일반 환경 5–10초 (소유자 지시 26 §3) | Medium | SCHEDULED | P2 | merge 때 |
| BL-208 | P1 | `scripts/test-integration.sh`가 통합 test의 임시 PostgreSQL에 관리자 비밀번호를 Docker의 인자로 넘긴다: 그 기계의 process 목록에 보인다 | Low | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-209 | P1 | workflow 검사(`scripts/validate_bundle.py`)가 잡지 못하는 꼴: `jobs:` 위에서 따옴표의 수를 짝수로 맞춘 채 여러 줄에 걸친 따옴표 값 안의 가짜 `permissions` 블록 … | Low | NEEDS_APPROVAL | 관련 모듈 변경 시 | 결정 필요 |
| BL-210 | P1 | P1 gate의 Exit Criterion 17(성능 및 메모리 측정)을 다시 잰다: PRD 20·26행을 제품 Compose 정의 그대로, P1-003J가 들어간 main에서 (지금은 "부분") | High | BLOCKED | P1 | 아니오 |
| BL-211 | P1 | P1 gate 보고서가 묻는 결정 가운데 gate의 조건에 닿지 않는 것: Linux·Windows Worker의 실제 기기 smoke, 둘째 Mac의 Control Plane RSS, SSH tunnel과 … | Medium | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-212 | P1 | P1 gate 보고서(PR #49)의 독립 리뷰 4차가 남긴 low 가운데 재판정 없이 고칠 수 있는 둘: 증거 README 일관성 표의 줄 번호 셋, reviewer를 적지 않은 인용 | Low | BLOCKED | P1 | 아니오 |
| BL-213 | P1 | registry의 related_requirements가 거칠다: 항목의 글이 ID를 적지 않으면 task나 ADR의 ID를 물려받아, 넓게 잡힌 항목과 비슷한 항목끼리 고르지 않은 것이 있다 (PR #48 독립 … | Low | SCHEDULED | P5 | merge 때 |
| BL-214 | P1 | PR #48(OPS-009) 독립 리뷰 3차의 low 가운데 이 변경에서 고치지 않은 둘: approval_basis의 파일:줄 인용은 그 파일이 바뀌면 낡는다, PR #48의 본문이 옛 수를 적는다 | Low | BLOCKED | P1 | 아니오 |

## 감사를 어떻게 했는가

1. **출처를 셌다** (2026-12-23, `main` 06ebcd3).
   - `git log --all --oneline | wc -l`: 644 commit. `git log origin/main --oneline | wc -l`: 42.
   - `gh pr list --state all --limit 100`: PR 47개. merge된 것 43(그 가운데 #24, #26은 `main`이 아닌 branch로 merge되어 #29, #34가 다시 전달했다), 닫히고 merge되지 않은 것 2(#19, #25), 열린 것 2(#37, #45). 본문은 약 16만 8천 자, 댓글 8개(PR #21, #22, #27, #38, #42), review 0개, review comment 0개다: 리뷰의 기록은 PR 본문과 증거 README에 있다.
   - `gh issue list --state all`: 0개.
   - branch: local 56, 원격 32. worktree 55. local에만 commit이 있는 branch는 20개다: 그 가운데 15개는 tip의 tree가 `main`의 commit과 같고(squash 전의 이력: 잃은 것이 없다), 나머지는 영역 조사가 읽었다(P1-004B-1, P1-004C-1, P1-001D-1, P1-006-1, OPS-005-1, OPS-006-1-next, OPS-004-1, P1-GATE-4).
   - `docs/adr/` 34개 파일, `context/evidence/` 31개 directory, `context/audits/` 16개 파일, `context/gates/` 1개(P0), `docs/specifications/` 16개, `docs/runbooks/` 5개.
   - `evals/CASES.json`: PASSED 1(AT-030), PARTIAL 11, NOT_RUN 18.
   - code의 TODO·FIXME·HACK·XXX: `context/`와 `docs/` 밖의 추적 파일 1180개에서 0개다(이 저장소는 남긴 일을 code가 아니라 ADR과 증거에 적는다).
   - commit message의 낱말 검색(backlog, 후속, 미룬, 보류, 한계, 남은, follow-up, defer 등): 644개 가운데 92개.
2. **영역 열로 나눠 읽었다.** 새 문맥의 조사 agent 열이 영역마다(P0·P1-000·P1-005, P1-001A–C, P1-001D, 설정 저장소와 동기화, P1-003D·E와 gate, 화면과 event, 감사와 trace, Compose와 공급망, backup, OPS와 전환) ADR의 한계·후속, 증거 README, PR 본문과 댓글, 감사·gate 기록, 명세, runbook을 읽고, 후보마다 `main`의 code와 기록에 대어 본 명령과 결과를 적었다. 읽기만 했고 test와 build는 돌리지 않았다. 후보 388개와 그 확인은 [`context/evidence/OPS-009/candidates/`](../evidence/OPS-009/candidates/)에 있다(후보마다 `main_check`와 `registered_as`).
3. **하나로 합쳤다.** 같은 일을 여러 영역이 낸 것을 합치고(항목 39개가 두 영역 이상에서 왔다), 받아들인 한계는 ADR마다 하나로, 작은 low는 module마다 묶었다. 영역 조사의 분류를 그대로 쓰지 않은 곳은 "판단이 갈린 것"에 적었다.
4. **이름이 있는 것은 직접 확인했다.** 지시 §2의 항목마다 `main`에서 명령을 돌렸다(`named_checks.txt`). GitHub의 지금 상태도 읽었다: runner 등록(`gh api …/actions/runners`), 저장소의 공개 여부, `main`의 보호 규칙과 ruleset, fork run의 승인 설정, `main` 끝의 CI run. 읽기만 했다.
5. **registry와 task 목록을 맞췄다.** 두 파일의 어긋남을 거부하는 검사는 이 변경에 들어 있지 않다: `scripts/validate_bundle.py`에 더하는 것은 검증 script의 변경이라 따로 소유자의 승인을 받는 변경으로 제안했다(BL-181, ADR-036 적용 세부 9). 이 변경의 두 파일은 그 검사를 한 번 돌려 통과한 것이고(`context/evidence/OPS-009/checks.txt`), 그것이 들어오기 전에는 작성자의 확인과 리뷰가 그 규칙을 지킨다.

## 조사하지 못한 범위

1. **독립 리뷰 보고서의 원문.** 대부분 저장소와 PR에 없다(작업 세션의 임시 directory에 있었다). 지적은 PR 본문과 증거 README에 옮겨진 표로 읽었다. 번호만 남고 내용을 확인하지 못한 low가 있다: P1-004C의 A7·A8·B-L14, P1-006의 Y14·Y21·Y24·Y25와 N-·Z- 번호의 일부, PR #37의 Codex N4·N6·N7, OPS-004의 B12-L3·L5, P1-004E의 L-15, PR #41·#44의 low 가운데 넷. 보고서에만 있고 ADR·README로 옮겨지지 않은 지적이 더 있는지는 알 수 없다. (BL-123)
2. **P1-003E(PR #45)의 리뷰 회차마다의 보고서 원문.** 최초 감사 때에는 그 PR이 열려 있었고 증거 문서가 "작성 중"이었다. 2026-12-24의 증분 확인에서 `main`에 들어온 증거 문서가 모아 둔 표("알려진 한계와 backlog")와 ADR-034의 한계 열다섯을 registry에 대어 보았다(위 "증분 확인"). 열네 차의 보고서 원문을 하나씩 읽은 것은 아니다: 그 표로 옮겨지지 않은 low가 있는지는 알 수 없다.
3. **실행으로만 볼 수 있는 것.** 최초 감사 때에는 같은 장비에서 시간 측정이 돌고 있어 test·build·변형 검사를 돌리지 않았다(그 금지 표시는 측정이 끝난 뒤에도 남아 있었고, 그 일이 소유자 지시 25와 BL-180로 이어졌다). 증분 확인에서도 제품 test는 돌리지 않았다. VERIFIED_DONE은 code와 test를 읽은 것과 `main` 끝의 CI run이 성공한 것에 근거한다. "가끔 실패한다"류의 항목은 지금도 재현되는지 모른다.
4. **증거 directory의 출력 파일 원문.** README가 인용한 수의 원본(수백 개의 `.txt`)은 대부분 열지 않았다.
5. **commit message 전부.** 영역 조사는 자기 task의 commit을 읽었다. 전체 644개에 대해서는 낱말 검색으로 92개를 가렸을 뿐이고 그 하나하나를 registry와 대조하지는 않았다.
6. **squash 전의 이력.** local에만 있는 branch 가운데 tree가 `main`과 다른 것의 내용을 줄 단위로 대조한 것은 일부다(위 2의 영역 조사가 읽은 것). `agent/P1-PLAN-1`과 `backup/P1-004A-1-before-rebase`는 tip의 제목만 보았다.
7. **다른 worktree의 commit되지 않은 변경.** 건드리지 않았고 읽지 않았다.
8. **저장소 밖의 사실.** 소유자 shell의 alias가 지워졌는지, 두 Mac의 장비 상태, PR #36을 누가 merge했는지, 605fe48을 실제로 어느 provider가 만들었는지.
9. **새 결함의 탐색.** 이 감사는 기록된 것을 `main`에 대어 본 것이다. code를 처음부터 읽어 새 결함을 찾는 리뷰는 하지 않았다(그것이 BL-023이 묻는 일이다).
10. **gate 작업의 증거.** 최초 감사 때에는 gate 보고서 초안이 가리키는 증거와 승인 기록이 push되지 않은 local branch에만 있어 초안의 글로만 읽었다. 2026-12-24에 PR #49로 `main`에 들어왔다(124cfa4). 3차 수정에서 BL-037, BL-156, BL-124, BL-157은 `main`의 기록에 대어 다시 보았다. 그때 BL-102와 BL-101의 줄마다 `main`의 보고서에 대어 보는 것은 하지 않았다. 4차 수정에서 BL-102는 보고서의 줄마다 대어 다시 적었고, BL-101는 변형의 출력·절차서·증거 README의 줄을 `main`에 대어 보았다. PR #41·#44의 low 열다섯은 줄마다 대어 보지 않았다: gate의 재판정 때 본다(task P1-GATE).
11. **ADR 결정 본문 전부의 대조.** 한계와 미룬 것을 중심으로 대조했다. 결정 본문의 문장 하나하나가 지금 code와 같은지는 보지 않았다(PR #47이 찾은 것 같은 차이가 더 있을 수 있다).

## 이 뒤에 하는 일

- PR #45가 `main`에 들어온 뒤에 하기로 한 것(세 항목과 P1-003F·G·H를 잇는 것)은 2026-12-24에 했다(위 "증분 확인").
- P1-003J가 끝나면: 그 PR이 BL-069, BL-070, BL-189을 닫는다(구현과 검증이 `main`에 있을 때만 VERIFIED_DONE이다). task의 기록은 `main`의 것 하나다(이 변경은 그 기록에 `backlog_ids`만 더했다). 그 뒤 gate를 다시 판정할 때 BL-037, BL-101, BL-202를 함께 닫는다.
- P1 gate의 PR(#49)이 `main`에 들어온 뒤에 하기로 한 것(BL-180와 OPS-011을 푸는 것, BL-157·BL-037·BL-156을 다시 보는 것, 그 리뷰가 backlog로 가른 것의 등록)은 2026-12-24에 했다(위 "3차 수정").
- PR #37은 2026-12-24에 `main`에 들어왔고 이 변경이 그것을 합쳤다(위 "4차 수정"). P1-006E의 기록은 두 쪽의 사실을 모두 두었다. `scripts/validate_bundle.py`는 registry의 검사를 제안하는 변경(BL-181)과 겹친다: 그 branch를 다시 만들 때 `main`의 것 위에 얹는다.
- 이 변경(PR #48)이 `main`에 들어와 OPS-009가 DONE으로 기록되면: 그 기록을 하는 변경에서 task OPS-010·OPS-011을 가리키는 BLOCKED 항목을 READY로 다시 가르고(R21이 본다), BL-214의 둘을 한다.
- P1 gate를 다시 판정할 때: 위 "P1 gate의 길에 있는 항목"을 그때의 보고서에서 다시 뽑고, BL-151에 남은 task OPS-007의 기록을 닫는다.
- 소유자가 BL-181를 승인하면: branch `agent/OPS-009-2`를 이 변경의 고친 끝 위에 다시 만들어(그 branch의 registry 사본은 재분류 전의 것이다) PR을 올리고 독립 리뷰와 CI를 받는다.
- 그 뒤로는 전체를 다시 조사하지 않는다. ADR-036의 확인 시점마다 바뀐 것만 본다.
