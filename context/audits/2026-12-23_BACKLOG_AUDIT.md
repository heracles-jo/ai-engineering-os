# backlog 소급 감사 (2026-12-23, OPS-009)

소유자 지시 23([원문](2026-12-23_OWNER_INSTRUCTION_23.md)) §1–§3, §5, §13에 따라 P0부터 지금까지 끝내지 않고 남긴 일을 모아 `main`(06ebcd3)에 대어 본 결과다. 2026-12-24에 PR #45(P1-003E)가 `main`에 들어와(dde676b) 그 merge가 바꾼 사실만 다시 보았고(아래 "증분 확인"), 이 문서의 표와 수는 그 증분 확인 뒤의 registry에서 낸 것이다. 항목의 원본은 [`context/BACKLOG.yaml`](../BACKLOG.yaml)이고 이 문서는 그때의 보고서다: 뒤에 상태가 바뀌면 registry가 맞고 이 문서는 고치지 않는다. 관리 방식은 [ADR-036](../../docs/adr/ADR-036.md)이 정한다.

이 감사는 작성한 agent의 일이다. 독립 리뷰는 따로 받는다.

## 먼저 볼 것

**`main`에서 확인된 Critical은 없다.** 종류로는 Critical의 범주(지시 23 §5: data 유실)에 드는 것이 둘 있어 여기에 적는다. 둘 다 High·Medium으로 두었고 소유자가 올릴 수 있다.

- **BL-069** (High, P2 예정): Worker가 revision을 놓는 순간에 같은 파일에 쓴 저장을 그 PC에서 잃는다(ADR-016 한계 19). 틈은 보통 1 ms 아래이고 부하를 건 test에서는 36번 가운데 5번 들어갔다. 소유자가 한계로 승인했고(ADR-016 "승인받는 것" 9) "P2에서 adapter가 이 directory를 쓰기 전에 정한다"고 적혀 있다. 지금 sync directory에는 실제 Runtime 설정이 없다. adapter가 쓰기 시작하면 Critical이다: P2-001의 선행 조건으로 적었다.
- **BL-070** (Medium, P2 예정): 게시의 답을 기다리는 1–2초 사이에 사용자가 파일을 이전 내용으로 되돌리면 그 저장이 새 head로 바뀐다(ADR-034 한계 14, `main`에도 있는 적용 규칙). 되돌린 내용은 앞선 revision에 남아 있다. 기록은 "backlog에 둔다"뿐이고 task가 없었다.

열린 High는 23개다. 지금 소유자의 결정이 걸린 것:

- **BL-150**: public 저장소에 self-hosted runner 등록 둘이 online으로 남아 있다(2026-12-23 조회). `main`의 workflow는 그것을 부르지 않고 fork run의 승인 설정은 가장 엄한 값이다. 남는 길은 승인 한 번의 실수다. 권장: 등록을 지운다.
- **BL-161**: `main`에 보호 규칙이 없다(2026-12-23 조회: 보호 없음, ruleset 0). 조건부 merge의 조건은 agent의 절차로만 지켜진다. 권장: 필수 CI check부터 켠다.
- **BL-165**: 둘째 Mac에서 Claude Code를 `-p`로 실행한 것은 orchestrator의 해석이고 소유자의 확인이 기록에 없다. CLAUDE.md는 `-p`를 기본 비활성으로 둔다.
- **BL-023**: ADR-018 전에 merge된 PR #1–#17(RLS, 로그인·세션, 내부 CA·인증서, mTLS gateway, 설정 저장소와 동기화)은 독립 리뷰를 받은 적이 없다. 권장: 보안 경계부터 module마다 나눠 P2 동안 소급 리뷰한다.
- **BL-151**: OPS-007의 나머지(PR #37)가 열려 있고 `main`과 충돌한다. ADR-032가 `main`에 없는데 `main`의 workflow와 검증 script가 그것을 근거로 든다. workflow 검사의 medium 넷(Codex M1–M4)의 수정이 그 PR에만 있다.

나머지 High는 P2·P3의 roadmap에 묶인 것이다(아래 표).

## 통계 (지시 23 §13)

| 항목 | 수 | 무엇을 센 것인가 |
|---|---|---|
| 전체 발견 항목 | 181 | registry의 항목. 영역 조사가 낸 후보 388개를 합친 것이고, 항목 안에 묶인 개별 지적·한계는 1265개다. 후보 9개는 등록하지 않았다(아래) |
| 이미 해결된 항목 | 11 | VERIFIED_DONE. 그 밖에 SUPERSEDED(대체됨) 6 |
| 중복 항목 | 4 | DUPLICATE. 그 밖에 두 영역 이상이 낸 같은 일을 하나로 합친 항목이 40개다 |
| 실제 미해결 항목 | 125 | READY 30, PARTIALLY_IMPLEMENTED 5, SCHEDULED 52, BLOCKED 6, NEEDS_APPROVAL 32. 우선순위: High 23, Medium 63, Low 34, Enhancement 5, Critical 0 |
| 자동 개발 편입 항목 | 35 | 개발 task를 가리키는 열린 항목. task는 23개다: "제안(승인 전)"에서 바꾼 것 9, 새로 만든 것 9, 이미 있던 것 5(OPS-005, P1-003F, P1-003G, P1-003H, P1-GATE) |
| P2 개발 예정 항목 | 62 | 열린 항목 가운데 목표 Phase가 P2 |
| P3 개발 예정 항목 | 19 | 목표 Phase가 P3 |
| P4 이후 개발 예정 항목 | 13 | P4 3, P5 4, P6 0, P7 6 |
| 별도 사용자 승인이 필요한 항목 | 37 + 35 | 시작하기 전에 결정이 필요한 것 37(아래의 일괄 요청), 개발은 시작할 수 있고 그 PR의 merge에 명시 승인이 필요한 것 35 |
| 조사하지 못한 범위 | 11 | 아래 "조사하지 못한 범위"의 열한 가지 |

그 밖의 수: 목표 Phase가 P1인 열린 항목 21, "관련 모듈 변경 시" 10. ACCEPTED_LIMITATION 33, REJECTED 2.

## 증분 확인 (2026-12-24, `main` dde676b)

PR #45(P1-003E)가 2026-12-23T16:00:54Z에 `main`에 들어왔다(dde676b). ADR-036 적용 세부 6의 "PR merge 완료"대로, 전체를 다시 조사하지 않고 그 merge가 사실을 바꾼 항목과 그 PR이 registry로 넘긴 것만 보았다. 명령과 출력은 [`named_checks.txt`](../evidence/OPS-009/named_checks.txt)의 "증분 확인" 절에 있다. 읽기만 했고 제품 test는 돌리지 않았다.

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

**그 사이에 온 소유자 지시 24·25에서 온 것**: **BL-180** (새 항목. Medium, READY → task OPS-011, merge 때 승인). agent가 만든 test 금지 표시 파일이 측정 뒤에도 남아 여러 agent가 기다린 일에서 나왔다. 임시 실행 제한 자체는 backlog가 아니고 registry에 적지 않는다(ADR-036 적용 세부 6). 등록한 것은 그 점검·해제 절차를 공통 지침 문서에 싣는 일 하나다: 총괄 agent가 같은 일을 다른 곳에서 하고 있으면 그것에 잇는다.

**registry의 검사를 따로 된 변경으로 나눈 것**: **BL-181** (새 항목. Medium, NEEDS_APPROVAL). registry와 task 목록의 어긋남을 거부하는 검사를 `scripts/validate_bundle.py`에 더하는 것은 검증 script의 변경, 곧 품질 gate의 변경이다. 소유자의 승인(지시 23 §12)은 정책의 문서 반영과 관련 지침의 변경을 이름하므로, 총괄 agent의 판단으로 그 검사와 변형 실행을 이 변경에서 빼 따로 된 작은 변경(branch `agent/OPS-009-2`, task OPS-009B)으로 제안했다: 아래 "시작하기 전에 결정이 필요한 것"에 권장안과 함께 있다. 그때까지 두 파일의 일관성은 절차와 리뷰로 지킨다. 이 변경의 두 파일은 그 검사를 한 번 돌려 통과했다([`checks.txt`](../evidence/OPS-009/checks.txt)).

**수의 변화** (지시 23 §13의 항목)

| 항목 | 06ebcd3 → dde676b |
|---|---|
| 전체 | 176 → 181 |
| 이미 해결(VERIFIED_DONE) | 10 → 11 |
| 중복(DUPLICATE) | 4 |
| 실제 미해결 | 122 → 125 (READY 29 → 30, PARTIALLY_IMPLEMENTED 5, SCHEDULED 49 → 52, BLOCKED 8 → 6, NEEDS_APPROVAL 31 → 32) |
| 우선순위(열린 것) | High 23, Medium 61 → 63, Low 33 → 34, Enhancement 5, Critical 0 |
| 자동 개발 편입 | 31 → 35 |
| P2 / P3 / P4 이후 | 61 → 62 / 19 / 13 |
| 승인: 시작 전 결정 + merge 때 | 36 → 37 + 34 → 35 |
| ACCEPTED_LIMITATION | 32 → 33 |

새 Critical은 없다. 열린 High의 목록은 그대로다. 표의 왼쪽 값이 최초 감사 때의 수다.

## 이름으로 확인한 것 (지시 23 §2)

아래의 상태는 2026-12-23에 `main`(06ebcd3)에서 명령을 돌려 본 것이다. N26·N27·N46의 행은 2026-12-24에 `main`(dde676b)에서 다시 보았고, P1-004H와 P1-003D의 후속의 행은 그때 다시 확인해 그대로였다. 명령과 출력은 [`context/evidence/OPS-009/named_checks.txt`](../evidence/OPS-009/named_checks.txt)에 있다.

| 이름 | 지금의 상태 | 본 것 | registry |
|---|---|---|---|
| P1-004F | PARTIALLY_IMPLEMENTED → 개발 task(남은 범위), merge 때 승인 | `internal/dirlock`과 `KeysLeftError`가 `main`에 있다(ADR-031, PR #38). `keystore.go` 84행은 keychain 사본을 지우다 실패한 것을 버린다. RECOVERY.md에 "server에서 끝난 등록이 PC에서 실패한 경우"가 없다 | BL-120 |
| P1-004G | READY → 개발 task, merge 때 승인 | `enroll.go`의 `ServerError.Error()`가 server의 message를 그대로 싣는다. `checkServer`는 host:port의 꼴만 본다. 직접 본 것은 이 두 절이고 나머지 넷은 영역 조사가 code를 읽어 그대로라고 적었다 | BL-121 |
| P1-004H | READY → 개발 task | RECOVERY.md 49·51행이 두 경우에 "절차는 아직 이 문서에 없다"고 적는다 | BL-122, BL-084 |
| P1-004I | READY → 개발 task, merge 때 승인 | PR #35(37df047) 뒤로 `internal/backup`, 훈련 test, backup 명령이 바뀐 commit이 0개다: task가 적은 여섯 절은 그 PR의 리뷰가 남긴 그대로다 | BL-139, BL-140 |
| P1-004J | READY → 개발 task, merge 때 승인 | `quote_all_identifiers`가 code에 0번 나온다. inventory session의 설정 여덟 줄에 없다. `backup_test.go`에 `worktreeConfig`·`sshCommand`·`attributesFile`의 경우가 0개다 | BL-141 |
| P1-006A | READY → 개발 task, merge 때 승인 | `scripts/compose.py` 675–691행이 네 꼴을 받는다(`or {}`로 비고, `driver_opts`가 False면 조건에 걸리지 않는다). 그 변형이 test에 0개다 | BL-129 |
| P1-006B | READY → 개발 task, merge 때 승인 | `scripts/compose.py`와 `compose_test.py`는 PR #34(5d13406) 뒤로 바뀐 적이 없다 | BL-130 |
| P1-006C | READY → 개발 task | `host_mnt`가 script에 0번 나온다(비교는 엄격한 그대로다). ADR-025 한계 3이 현상과 "probe가 이 현상을 내지 못한다"를 적고 있고 원인은 적혀 있지 않다 | BL-131 |
| P1-006D | READY → 개발 task(확인만 남았다) | 결함이 있던 `probe_host_mnt.py`와 `fifth()`가 `main`에 없다. 남은 도구가 지우는 것은 자기가 만든 container 하나다(`suite_in_linux_container.sh` 44행). 돌려서 확인한 적은 없다 | BL-132 |
| P1-006E | VERIFIED_DONE (task를 DONE으로 닫았다) | `ci.yml`의 job `linux amd64 (compose)`가 ubuntu-24.04에서 `make test-compose`를 돌린다. `main` 06ebcd3의 run 51254959052에서 success다 | BL-128 |
| P1-003D의 후속 | READY → 개발 task P1-003I | `gitexec.OK`는 git의 어떤 종료 code든 "없다"로 돌려준다(exit 128 포함). `configsync.New`는 `filepath.Abs`만 쓴다(link를 풀지 않는다) | BL-085, BL-086, BL-098 |
| N26 | SCHEDULED, Medium, P2(P2 종료 전) → task P1-003F(TODO) | PR #45가 `main`에 들어왔다(dde676b). `AwaitConfig`와 ADR-034가 `main`에 있고 한계 12가 이 결함이다. task와 항목이 서로를 가리킨다 | BL-072 |
| N27 | SCHEDULED, High, P3(P3 종료 전) → task P1-003G(TODO) | 같다. ADR-034 한계 15. 서버 계약을 바꾸게 되면 설계안과 함께 승인을 따로 받는다. High이므로 풀리기 전의 gate 보고서마다 미해결로 적는다 | BL-073 |
| N46 | SCHEDULED, Low, 관련 모듈 변경 시(P3 종료 전 재평가) → task P1-003H(TODO) | 같다. 그 task의 수용 기준에 같은 함수의 빠진 test 둘(새 문맥 reviewer의 13차 low)이 더해져 있다 | BL-074 |
| OPS-005 | PARTIALLY_IMPLEMENTED, merge 때 승인 | `scripts/pr-audit.py`에 `MERGED_ELSEWHERE`가 0번 나온다. branch `agent/OPS-005-1`은 local에만 있다(00921a1) | BL-155 |
| OPS-007과 PR #37 | PARTIALLY_IMPLEMENTED, High, merge 때 승인 | PR #37은 OPEN·CONFLICTING(4bc268f)이다. `docs/adr/ADR-032.md`가 `main`에 없고 `ci.yml`·`validate_bundle.py`·ADR-025·ACTIVE_TASKS가 그것을 가리킨다 | BL-151, BL-150 |
| 그 밖의 OPS 후속 | 항목마다 | OPS-008의 기록이 IN_REVIEW로 남아 있다. 첫 지시 §7의 문서 대조가 끝나지 않았다. `delivery`를 보는 검사가 없다 | BL-156, BL-158, BL-160 |
| PR마다 연기된 low | 영역마다 묶어 등록했다 | 영역 조사가 PR 본문·증거 README·ADR의 열린 low를 `main`의 code에 대어 보았다. 고친 것은 VERIFIED_DONE, 한계로 적은 것은 ACCEPTED_LIMITATION, 남은 것은 module마다 묶어 개발 task에 넣었다 | members가 있는 항목 |
| ADR의 한계와 후속 | ADR마다 한 항목 | 받아들인 한계는 ACCEPTED_LIMITATION으로 ADR마다 하나, 뒤 task가 메운 것은 VERIFIED_DONE·SUPERSEDED, 후속을 약속한 것은 따로 된 항목 | ACCEPTED_LIMITATION 33개 외 |
| Phase에서 넘긴 일 | P0→P1은 끝났다. P1→P2 이후는 SCHEDULED | P0 gate가 넘긴 열 가지는 `main`에 있다. 수용시험은 PASSED 1, PARTIAL 11, NOT_RUN 18이다(`evals/CASES.json`) | BL-001 외 |
| local branch `agent/P1-GATE-4` | push되지 않았다(16 commit) | gate 보고서 초안(`context/gates/P1_GATE.md`)과 기록의 수정이 거기에만 있다. 초안의 "알려진 제한사항"과 "사람이 정할 것"을 항목으로 옮겼다 | BL-102, BL-101, BL-037 |

## 소유자의 승인이 필요한 것 (일괄)

### 시작하기 전에 결정이 필요한 것 (37)

권장안은 agent의 의견이다. 답이 오기 전에는 시작하지 않는다. 32개는 지금 답할 수 있는 것(NEEDS_APPROVAL)이고, 나머지 5개는 뒤 Phase에서 그때 정할 것이라 일정만 잡아 둔 것이다(상태 열이 SCHEDULED·BLOCKED인 것: 지금 답하지 않아도 된다).

| ID | 우선순위 | 상태 | 내용 | 왜 승인이 필요한가 | 권장 |
|---|---|---|---|---|---|
| BL-023 | High | NEEDS_APPROVAL | ADR-018 전에 merge된 PR #1–#17(RLS, 로그인·세션, 역할, 내부 CA·인증서, mTLS gateway, 설정 저장소와 동기화)은 독립 리뷰를 받은 적이 없다 | ADR-018의 적용 범위("현재 진행 중인 Task부터")를 넓히는 일이고 리뷰 사용량이 든다(새 비용의 가능성). 소급 리뷰는 어느 기록도 약속하지 않았다 | 한다. 범위는 보안 경계부터(internal/identity·authz·tenant와 migration 00001–00003, internal/enrollment·keyfile과 gateway의 peer 확인, internal/configspec과 configrepo의 서명·검사, configsync의 적용·제안). 한 번에 하지 않고 module마다 backlog task로 나눠 P2 동안 20%의 몫으로 한다. 승인이 필요한 까닭: ADR-018의 적용 범위("진행 중인 task부터")를 넓히는 일이고 사용량이 든다. |
| BL-150 | High | NEEDS_APPROVAL | public 저장소에 self-hosted runner 등록 둘이 online으로 남아 있다: 지울지 위험을 받아들일지 소유자의 결정 (Codex CLI의 H1) | 보안 경계의 결정이고 소유자의 기계와 저장소 설정에 대한 작업이다(권한 범위를 넘는 외부 시스템 작업). / CI runner 등록은 외부 시스템의 보안 설정이고 `.github/workflows`와 닿는다. | 등록 둘을 지운다. main의 CI는 hosted runner만 쓰므로 잃는 것이 없고, 지우면 그 길 자체가 없어진다. 소유자의 기계와 저장소 설정에 대한 작업이라 agent가 하지 않는다(runner 재등록 금지와 같은 경계). 이 감사에서 본 조회는 읽기뿐이다. |
| BL-161 | High | NEEDS_APPROVAL | main에 GitHub의 보호 규칙이 없다: 켜는 것은 소유자의 결정 (ADR-018 한계 1, ADR-020 C5, ADR-029 한계 4) | 보안·권한 모델과 대상 branch의 보호 규칙에 대한 결정이다. 저장소 설정은 소유자의 것이다(권한 범위를 넘는 외부 시스템 작업). / 같다. | 필수 CI check를 먼저 켠다(계정이 하나여도 된다). 필수 리뷰의 방식은 C2의 답과 함께 정한다. 2026-12-23의 조회에서 main은 보호되어 있지 않고 ruleset도 없다. 조건부 merge의 조건 아홉은 지금 agent의 절차로만 지켜진다: PR #36이 리뷰 전에 main에 들어간 일은 이 통제가 없어 가능했다. 전환 gate의 TG-09는 이 답 없이는 BLOCKED다. 저장소 설정은 소유자의 것이다. |
| BL-164 | High | NEEDS_APPROVAL | ADR-020 C2: Orchestrator가 provider를 사람 없이 실행하는 길 (대화형만 / 공식 허용이 확인된 무인 surface / API key profile과 예산) | 인증·과금 경로와 `-p` 기본 비활성 정책에 닿는 결정이다(보안·인증 정책, 새 비용 가능성). / provider 선택과 실행 surface는 소유자 결정이다(ADR-020). | P2-002·P2-003의 실제 검증 결과를 보고 정한다(지금 답할 것이 아니다). 답이 없으면 전환 gate의 TG-01–TG-04가 BLOCKED다. 인증·과금 경로와 `-p` 기본 비활성 정책에 닿는다. |
| BL-165 | High | NEEDS_APPROVAL | 둘째 Mac에서 Claude Code를 `-p`로 실행한 것은 orchestrator의 해석이다: 소유자의 확인이 기록에 없다 | `-p` 기본 비활성은 CLAUDE.md의 규칙이다(인증·보안 정책). CLAUDE.md를 고치면 gate 파일의 변경이다. / CLAUDE.md의 실행 규칙(gate 자체)에 대한 해석이다. 바꾸거나 예외를 두는 것은 명시 승인 대상이다. | 소유자가 그 Mac에서의 `-p` 사용 범위를 말로 정하고 그 원문을 기록한다. CLAUDE.md는 `-p`를 기본 비활성으로 둔다. 병렬 개발이 이 실행에 기대고 있고 ADR-020 C2의 일부를 먼저 답한 셈이 된다. CLAUDE.md의 문장을 고쳐야 하면 gate 파일의 변경이다. |
| BL-166 | High | NEEDS_APPROVAL | ADR-020 C3·C6·C8: POL-027의 최초 도입 Phase(P5)와 자체 project 등록(P4-000)의 순서, "제한된 self-development"의 해석, 경미한 작업의 리뷰 | 확정 정책(POL-027의 도입 Phase)의 해석 또는 변경이다. / 개발 주체 전환의 조건은 소유자 결정이다(ADR-020). / 확정 정책(POL-029)의 해석이다. / 독립 리뷰와 merge 조건(gate)의 변경 여부다. AGENTS.md는 gate 파일이다. | C3은 P4-000을 POL-029가 허용한 제한된 self-development로 보고 서명은 P5-003에 둔다(지금의 해석). C6은 넓어지는 것이 대상이고 제한(격리, 승인, rollback)은 그대로다(지금의 해석). C8은 merge 조건을 줄이지 않는다(지금의 해석): 줄이려면 ADR-018과 AGENTS.md를 고쳐야 한다. 모두 확정 정책의 해석이다. |
| BL-009 | Medium | NEEDS_APPROVAL | 의존성 라이선스를 판정하지 않는다: 허용할 라이선스의 집합이 정해진 적이 없다 | 새 정책(허용 라이선스 집합)과 검증 script(scripts/supply-chain.sh)의 변경 / 새 정책(허용 라이선스)의 결정이고 검증 script(scripts/supply-chain.sh)의 실패 조건을 바꾼다: 착수 전에 사용자의 결정이 필요하다 | 허용 목록(MIT, BSD, Apache-2.0, ISC, MPL-2.0 등)과 검토 목록(LGPL, GPL, CC)을 소유자가 정하고 검증 script의 변경은 그 뒤 task로 한다(검증 script라 merge에도 명시 승인). |
| BL-015 | Medium | NEEDS_APPROVAL | Phase gate 미충족 시 착수 금지를 자동으로 강제하는 장치가 없다 (AT-029) | 검증 script(scripts/validate_bundle.py)의 변경 | 지금은 절차와 gate 보고서로 지킨다(AT-029는 PARTIAL로 둔다). validator가 `gate.next_phase_allowed`와 `phase`를 대어 보게 하는 작은 검사를 P2 초에 제안한다: 검증 script와 품질 gate의 변경이라 사용자의 결정이 먼저다. |
| BL-033 | Medium | NEEDS_APPROVAL | 로그인이 그 브라우저가 가지고 있던 세션을 끝내지 않는다 (사용자 결정 대기) | 인증·세션 동작의 변경 / 인증·세션 처리의 변경 | 로그인이 성공하면 그 요청이 들고 온 옛 세션을 끝낸다. 인증·세션 동작의 변경이라 소유자의 결정이 먼저다(PR #23 "사용자가 정해야 하는 것"). |
| BL-045 | Medium | NEEDS_APPROVAL | 실제 macOS Keychain과 Linux Secret Service에서 Worker key의 보관과 갱신을 돌려 본 적이 없다 (ADR-013 한계 15) | 비밀 접근(소유자 PC의 login keychain). AGENTS.md는 비밀 접근을 승인 없이 금지한다 / 비밀 처리: 사용자의 login keychain에 항목을 만들고 지우는 실행(ADR-013 한계 15가 묻지 않고 하지 않은 일) | 둘째 Mac의 login keychain에서 시험 항목을 만들고 지우는 실행을 허락한다(P2의 "기존 Worker 안정성"). 기본값 `--key-storage auto`가 실제로는 한 번도 돌지 않은 길이다. 비밀 접근이라 묻지 않고 하지 않았다. |
| BL-049 | Medium | NEEDS_APPROVAL | aeos-worker를 OS service(launchd user agent, systemd user unit)로 등록하는 것이 없다: DEPLOY 명세의 P1 문장에 있고 P1 계획에는 없었다 … | 착수 전에 결정이 필요하다: 명세에는 있으나 P1 계획에 없던 기능을 어느 Phase의 task로 둘지(새 task의 등록), 그리고 사용자 계정에 service를 등록하는 동작의 설계다 | (가). 명세에 있는 기존 요구사항이지만 P1 계획에 없었고 P1 gate가 이것을 요구하는지가 걸려 있어 묻는다: gate의 필수 항목이라면 backlog로 넘겨 지나갈 수 없다(ADR-036 결정 10). 사용자 계정에 service를 등록하는 동작의 설계도 그때 정한다. |
| BL-055 | Medium | NEEDS_APPROVAL | 공개 저장소에 남은 개인 경로: main의 증거 파일 30개에 home directory의 절대 경로가 있고, 원격 branch의 앞선 commit에는 가리기 전의 파일이 있다 | 원격 branch 삭제·이력 제거(되돌리기 어려운 외부 시스템 작업, force push 금지와 닿는다) | main의 증거 파일은 가리는 commit을 더하고(기록 정합 task에서, 증거의 뜻은 바꾸지 않는다), 이력과 PR ref에 남는 것은 받아들인 한계로 적는다. force push와 이력 다시 쓰기는 하지 않는다. 증거 파일을 고치는 것 자체가 기록의 변경이라 묻는다. |
| BL-059 | Medium | NEEDS_APPROVAL | ADR-031의 제안(승인 전) 가운데 새 기록·새 계약·RLS가 필요한 것 다섯: 접속 주소의 기록과 알림, 인증서 거절의 감사 기록, 다음 pin을 받은 Worker의 화면, 감사 행과 인증서 … | DB migration(worker_sessions column 또는 감사 target), 인증·세션 기록의 변경, 새 제품 요구사항(알림), 접속 주소의 보관 / 소유자가 승인한 결정(ADR-024 결정 4)의 변경, RLS 정책 변경(audit_log 쓰기), 감사 schema / 공개 계약(worker.proto·OpenAPI)의 추가와 DB migration, 새 화면(제품 요구사항) / 소유자가 승인한 결정(ADR-024의 감사 내보내기 범위)의 변경, 감사 자료를 읽는 새 길(권한·RLS), 공개 계약의 추가일 수 있다 / 인증서 폐기의 새 운영 경로(인증·인증서), FORCE RLS 표를 읽는 새 길, 소유자의 선택이 남은 항목(승인받는 것 1) | (1) 감사 행과 인증서 행을 읽는 지원된 길과 (2) 남은 인증서를 하나씩 폐기하는 운영 명령을 P2에서 먼저 한다 — key 복사가 의심될 때의 진단이 지금은 "증거 없이 모두 폐기"뿐이다. 접속 주소의 기록(개인 정보가 될 수 있다)과 거절의 감사 기록(ADR-024 결정 4의 변경, RLS)은 P3의 다중 Worker 운영 설계 때 정한다. 다음 pin의 화면은 Enhancement로 둔다. 모두 migration·RLS·공개 계약의 추가나 승인된 결정의 변경이다. |
| BL-060 | Medium | NEEDS_APPROVAL | ADR-031의 제안(승인 전) 가운데 Worker의 key 처리를 바꾸는 것 둘: 쓰는 key를 지금 읽지 못할 때 기다리며 다시 묻기, lock을 건 directory의 handle에서 파일 … | 인증서·비밀 처리(Worker key를 읽지 못할 때의 fail-closed 동작)와 승인된 ADR-031 결정 4·한계 14의 변경 / 인증서·비밀 처리: Worker의 private key 파일과 인증서 파일을 여는 길(keyfile, enrollment)을 모두 바꾼다. dirlock과 설정 follower 쪽만이면 호환되는 견고성 수정이다 | 기다리며 다시 묻기는 실제 Keychain 검증의 결과(잠긴 keychain의 실제 오류 꼴)를 본 뒤 P2에서 정한다 — OS service로 도는 Worker가 화면 잠금 뒤에 내려가는지가 걸려 있다. openat은 Windows Worker를 다루게 될 때까지 받아들인 한계로 둔다(ADR-031 한계 18). 둘 다 승인된 ADR-031 결정 4·한계의 변경이고 private key 파일을 여는 길을 바꾼다. |
| BL-079 | Medium | NEEDS_APPROVAL | 설정 저장소는 자라기만 한다: gc도 scope별 크기 한도도 disk 감시도 없고, 위협 모델은 없는 task P1-007을 가리킨다 | scope별 한도는 게시를 거부하는 새 제품 동작이고 revision 보존 정책에 닿는다(지표와 task 등록만이면 승인 대상이 아니다) | P2에서 저장소 크기의 지표와 경고를 먼저 두고(승인 대상 아님), scope별 한도(게시를 거부하는 새 동작)와 주기 gc의 방침은 ADR로 소유자가 정한다. 위협 모델 34번이 가리키는 P1-007은 없는 task다: 이 항목으로 바꿔 가리킨다(기록 정합 task). |
| BL-081 | Medium | NEEDS_APPROVAL | 공용 scope에 게시할 client 도구가 없다 | 새 제품 기능(새 CLI 인증 경로 또는 새 API)이다 | P2에서 adapter가 두 scope의 우선순위를 정할 때 owner·admin이 directory를 공용 scope로 게시하는 CLI 명령을 함께 설계한다. 새 CLI 인증 경로이거나 새 API라 소유자의 결정이 먼저다. |
| BL-102 | Medium | NEEDS_APPROVAL | P1 gate 보고서 초안이 소유자에게 묻는 결정 여덟 (PRD 목표값의 측정, 알려진 제한사항의 수용, 합산 idle 메모리, 둘째 Mac의 RSS, SSH tunnel과 AT-004, 조건부 … | P1 gate의 통과 기준(ROADMAP의 'latency/memory 측정')을 한계로 대신할지는 Phase gate의 사람 결정이다. / Phase gate에서 미검증 항목을 한계로 받아들이는 것은 사람의 gate 승인이다(POL-029). / P1 gate의 측정 범위(ROADMAP 'latency/memory 측정')를 정하는 것은 gate의 사람 결정이다. / gate 초안이 사람이 정할 것으로 올린 항목이다(backlog로 둘지). / 수용 시험의 판정(TRACEABILITY·CASES.json의 상태)은 사람이 고른 것만 고친다고 초안이 적는다. / Phase 전환과 정책의 해석은 사람 승인이다(AGENTS.md '금지 그대로'). / db/migrations와 감사 경로의 변경에 대한 명시 승인의 확인이다. / 검증 script(`scripts/`)의 변경과 gate 판정의 해석은 명시 승인 대상이다. | gate 보고서 초안의 권고를 따른다(members). 여기서 따로 답하지 않고 gate 보고서에서 한 번에 답한다. gate의 필수 항목을 backlog로 옮겨 지나가는 것이 아니다(ADR-036 결정 10): 묻는 자리는 gate 보고서이고 이 항목은 그 물음이 빠지지 않게 잡아 둔 것이다. gate 초안의 권고는 members에 있다. |
| BL-110 | Medium | NEEDS_APPROVAL | CI에 job을 더하는 제안 둘: 브라우저 test를 WebKit·Firefox로 넓히기(지금은 Chromium 하나), 복구 훈련을 CI의 job으로 두기 | quality gate 변경(.github/workflows/ci.yml의 browser 설치와 e2e 범위) / quality gate 변경(.github/workflows/) | WebKit을 먼저 더한다(Safari가 EventSource의 재접속에서 가장 다르다). 복구 훈련의 job은 지금도 통합 test job 안에서 돌므로 Low다. 둘 다 `.github/workflows/`의 변경(품질 gate)이고 CI 시간이 는다. |
| BL-111 | Medium | NEEDS_APPROVAL | 접근성을 도구와 보조 기술로 확인하지 않았다 | 승인된 ADR에 없는 새 의존성(접근성 검사 도구) | axe 계열의 자동 검사를 e2e에 더하고(승인된 ADR에 없는 새 개발 의존성이라 묻는다) VoiceOver로 로그인·폐기·복원을 한 번 해 본다. UI 명세가 keyboard·focus·label을 요구한다. |
| BL-127 | Medium | NEEDS_APPROVAL | 보안 명세의 감사 항목 가운데 서명 export, 별도 append credential, 삭제·보존 규정이 없고 배정된 task도 없다 | 인증·세션·권한·RLS·인증서·서명·비밀 처리와 db/migrations: DB role과 grant, 서명 key, 감사 행의 삭제·보존은 모두 명시 승인 대상이다. 새 task를 만드는 것도 계획의 변경이다. | P5(Autonomous SDLC)의 계획 때 task로 정한다 — 목표 Phase는 기록에 없고 감사의 추정이다. 서명 export는 서명 key의 처리, 별도 append credential은 DB 권한 모델, 보존 규정은 정책이다. |
| BL-145 | Medium | NEEDS_APPROVAL | 실제 운영 cluster에서의 backup: 운영자 login의 비밀번호 보관·교체와 server log의 보존 기간이 정해지지 않았고, backup role의 신설과 실제 복구는 한 번도 하지 … | security/auth 정책(비밀 처리와 보존 기간의 결정) / production data/deploy와 인증·권한(운영 role의 신설, 운영 database 접속) | 실제 운영 data를 담기 전에 (1) 비밀번호의 보관 장소·교체 주기와 log 보존 기간을 정책으로 정하고 (2) 운영 cluster에서의 첫 backup·복구 훈련을 승인한다. 운영 data와 운영 role의 신설, 보안 정책이다. 목표 Phase(P5)는 기록에 없고 "실제 운영 data 전"을 옮긴 것이다. |
| BL-158 | Medium | NEEDS_APPROVAL | validator가 task의 `delivery`를 검사하지 않는다: '따로 제안한다'고 적고 제안이 없다 | quality gate 변경(scripts/validate_bundle.py는 검증 script다): merge에 소유자의 명시 승인이 필요하다. | 한다. `delivery`가 낡은 채 남은 task가 여덟이었다: 사람이 지키는 규칙만으로는 어긋난다. DONE인 task는 merged와 main_verified가 YES이고 IN_REVIEW인데 merged YES인 모순을 거부하는 작은 검사다. 검증 script의 변경(품질 gate)이라 제안으로 올린다. ADR-029가 "따로 제안한다"고 적고 제안한 적이 없다. |
| BL-181 | Medium | NEEDS_APPROVAL | registry와 task 목록의 어긋남을 거부하는 검사(scripts/validate_bundle.py)가 main에 없다: 검증 script의 변경이라 OPS-009에서 빼 따로 승인을 기다린다 | quality gate 변경(scripts/validate_bundle.py는 검증 script다): 소유자의 명시 승인이 필요하다. 지시 23 §12의 승인(정책의 문서 반영과 관련 지침 변경)이 검증 script의 변경까지 덮는지가 분명하지 않아 승인이 필요한 쪽으로 두었다(AGENTS.md: 애매하면 명시 승인) | 승인한다. 두 파일을 사람이 적는 ID로 잇기 때문에 검사가 없으면 어긋남이 쌓인다(main의 task 기록 여럿이 낡은 채 남아 있던 것과 같은 꼴이다). 검사는 기록의 꼴과 두 파일의 맞물림만 보고 제품 동작과 다른 gate를 바꾸지 않는다. 승인하면 branch `agent/OPS-009-2`의 PR이 독립 리뷰와 CI 뒤에 들어간다. `related_task`를 비워 둔다: task OPS-009B는 그 branch의 task 목록에 있고 이 branch에는 없다. 그 변경에서 이 항목은 READY(merge 때 승인)가 되어 그 task와 이어진다. 이 변경(OPS-009)의 두 파일은 그 검사를 한 번 돌려 통과했다(context/evidence/OPS-009/checks.txt). 같은 자리의 다른 제안: BL-158("validator가 delivery를 검사하지 않는다" 항목). |
| BL-016 | Low | NEEDS_APPROVAL | AI 지침 파일(AGENTS.md·CLAUDE.md·GEMINI.md)의 동기화를 검증하는 수단이 없다 | 검증 script와 AGENTS.md·CLAUDE.md·GEMINI.md·prompts/의 변경 | 검사 도구를 만들지 않고, 지침 문서를 바꾸는 PR의 독립 리뷰가 세 파일의 정합을 본다. GEMINI.md의 이름과 P2 prompt의 "Gemini CLI"는 ADR-020 C1의 답이 main에 들어온 뒤 한 번에 고친다(`prompts/`는 gate 파일). |
| BL-018 | Low | NEEDS_APPROVAL | S3 호환 object store의 선택이 P1 ADR에서 내려지지 않았다 | 새 외부 의존성·기술의 선택 | P4(지식 저장) 계획 때 정한다. 그 전에는 local filesystem을 그대로 쓴다. |
| BL-028 | Low | NEEDS_APPROVAL | POLICY_REGISTRY의 implementation이 30개 모두 not_started다 | policies/의 변경 | `policies/`는 사용자 결정의 원본이라 agent가 고치지 않는다. 구현 상태는 `evals/CASES.json`과 TRACEABILITY가 말하므로 이 필드를 지우거나 "TRACEABILITY를 본다"로 바꾸는 것을 소유자가 정한다. |
| BL-032 | Low | NEEDS_APPROVAL | 만료된 세션·설정 code·enrollment code·idempotency 기록을 치우는 주기 작업과 보존 정책이 없다 (폐기된 Worker·인증서 기록의 보관 기간 포함) | 보존 정책(되돌리기 어려운 삭제)과 db/migrations의 권한 변경 / 보존 정책(새 제품 요구)과 tenant를 가로지르는 삭제 권한(권한 모델·DB migration) / 권한 모델의 변경(tenant를 가로지르는 삭제 권한)과 되돌릴 수 없는 데이터 삭제의 정책이다: ADR-025가 스스로 별도 승인을 요구한다. 착수 전에 결정이 필요하다 | 보존 기간(예: 만료 뒤 30일)과 지우는 주체를 소유자가 정한다. 삭제 권한을 주는 migration과 주기 작업은 그 뒤의 task다(migration이라 merge에도 명시 승인). ADR-025가 "별도 승인 전까지 보류"로 적었다. |
| BL-034 | Low | NEEDS_APPROVAL | ADR-004 표 B와 DEPLOY 명세가 정한 sqlc·koanf를 쓰지 않는다 | 승인된 기술 스택 목록(ADR-004, DEPLOY 명세)의 변경 | 쓰지 않는 지금의 상태를 ADR에 적어 ADR-004 표 B와 DEPLOY 명세를 맞춘다(쓰기로 하면 새 의존성의 도입이다). 어느 쪽이든 승인된 기술 stack 목록의 변경이다. |
| BL-054 | Low | NEEDS_APPROVAL | 개발 Compose(make dev-up)에는 `--gateway-wss`를 켤 길이 없다 | Compose 구성 검사(scripts/compose.py의 허용 목록 = 검증 script)와 배포 정의의 변경, gateway 노출의 기본값 | 선택 변수로 켜고 기본은 끈다. Compose 구성 검사의 허용 목록(검증 script)과 gateway 노출의 기본값에 닿으므로 방식을 소유자가 정한다. P1-001C의 남은 low 둘은 Worker·gateway의 test 항목에 있다. |
| BL-065 | Low | NEEDS_APPROVAL | 남겨 둔 것의 정리: merge된 작업 branch와 옛 worktree, 복구 때 만든 backup ref 22개, OPS-003이 소유자의 기계와 GitHub에 남긴 것(volume, 도구 … | 기록이 소유자의 확인을 조건으로 적었고 ref 삭제는 되돌리기 어렵다. / 소유자의 기계와 계정에 대한 작업이다(권한 범위를 넘는 외부 시스템 작업). 지시 6이 삭제하지 말라고 했다. | backup ref는 복구 기록이 "소유자 확인 뒤에 지운다"고 적었으므로 확인을 받는다. 원격 branch는 쌓인 PR이 없음을 확인한 것만 지운다(base branch가 지워지면 쌓인 PR이 닫힌다). 소유자의 기계에 남은 것은 소유자만 지울 수 있다. 삭제는 되돌리기 어려운 일이라 묻는다. |
| BL-088 | Low | NEEDS_APPROVAL | 승인 기록 없이 "제안"으로 남은 ADR의 상태 줄(ADR-009, 018의 결정 4–6, 021, 023, 024)과, 승인된 ADR-014–017의 한계 가운데 뒤 task가 메운 것에 그 … | 승인된 ADR 본문의 수정(PR #28·#32의 선례: 사용자 승인 항목) / 승인된 것으로 적는 일 자체가 소유자의 결정을 요구한다(gate인 운영 지침의 근거 ADR). / ADR의 승인 여부는 소유자만 확인할 수 있다. agent가 자기 변경의 승인을 적을 수 없다(AGENTS.md). | 소유자가 한 번에 확인한다. agent는 승인 기록 없이 상태 줄을 "승인"으로 고치지 않고, 승인된 ADR의 본문도 묻지 않고 고치지 않는다(PR #28·#32의 선례). |
| BL-112 | Enhancement | NEEDS_APPROVAL | 없는 화면: tenant 만들기, 구성원 관리, 세션 만료 표시, 등록 명령의 gateway 주소 | 새 제품 요구사항, 권한 모델(구성원 관리 API), 공개 계약의 추가 | tenant 만들기와 구성원 관리는 P7-001과 함께, 세션 만료 표시와 등록 명령의 gateway 주소는 P2의 화면 작업 때. 새 화면은 새 제품 요구사항이라 넣을지 소유자가 정한다. |
| BL-167 | High | SCHEDULED | ADR-020 C4: 승인된 대체 provider 표가 없다 — 초안은 P3-007, 승인은 소유자 | 인증·과금 경로와 provider 승인 범위에 대한 결정이다. | 지금은 정하지 않는다. 초안은 P3-007이 쓰고 승인은 소유자다. 대체는 인증·과금 경로를 바꾸지 않는다(AGENTS.md). |
| BL-043 | Medium | BLOCKED | 구성원을 tenant에서 빼면 그 사람의 Worker를 폐기할지 (ADR-011 한계 6, 다시 묻기로 한 결정) | 인증·권한 모델의 결정(소유자가 다시 묻기로 한 것) | 지금은 정하지 않는다. 소유자가 다시 묻기로 한 결정이다. 구성원을 빼는 API를 만드는 task(P7-001의 범위)가 열릴 때 그 task의 설계 질문으로 묻는다. |
| BL-138 | Medium | SCHEDULED | 공급망 검증의 범위 밖: container image의 OS package, Go toolchain·Node, 출시 서명, 도구 binary의 hash 고정 | 새 도구·의존성과 .github/workflows/·scripts/의 변경, 출시 서명(서명 key의 처리)이다: 명시 승인 대상이다 | P5-003을 시작할 때 범위를 정한다(image의 OS package scan, 출시 서명, 도구 binary의 hash 고정). 새 도구와 서명 key의 처리라 소유자의 결정이 먼저다. |
| BL-035 | Enhancement | SCHEDULED | Windows와 Intel에서의 실행은 검증하지 않았다: Windows Worker는 고려하지 않았다 (ADR-013 한계 16) | 새 지원 플랫폼(새 제품 요구, 파일 권한 보안 모델) | 지금은 정하지 않는다. Windows를 지원 대상으로 내세우기로 할 때(P7의 계획) 소유자가 정한다. 새 지원 platform은 새 제품 요구사항이다. 그 전에는 받아들인 한계다. |
| BL-077 | Enhancement | SCHEDULED | 승인된 실행 파일(Skill·MCP·hook)의 동기화는 승인 절차가 생긴 뒤다 | 새 제품 요구와 보안 정책(실행 파일 승인 절차) | 지금은 정하지 않는다. 승인 절차(실행 파일의 승인)가 생긴 뒤 범위와 승인 흐름을 소유자가 정한다. P2의 adapter는 실행 파일을 옮기지 않는다. |

### 개발은 시작할 수 있고 merge에 명시 승인이 필요한 것 (35)

AGENTS.md의 "조건을 채워도 명시 승인이 필요한 변경"에 드는 것이다. 지금 답할 것은 없다: PR이 리뷰와 CI를 마치면 그때 7항목 형식으로 한 번에 요청한다.

| ID | 우선순위 | 상태 | 내용 | 무엇에 닿는가 |
|---|---|---|---|---|
| BL-019 | High | SCHEDULED | Antigravity CLI의 공식 문서 검증이 없다 (ADR-005 미검증, P2-004 선행 조건) | GEMINI.md·prompts/의 변경, 세 번째 provider의 인증 정책 |
| BL-044 | High | SCHEDULED | P3가 일을 내려보내기 직전에 인증서를 다시 확인한다 (ADR-013 한계 3) | 인증서 확인의 자리를 더하는 변경이다(인증·인증서 처리) |
| BL-061 | High | SCHEDULED | P3의 Assign·Cancel이 durable update와 stream을 쓰기 전에: stream send마다의 시간 제한, 갱신 인증서 하나로만 검증한 durable … | DB migration(worker_control_updates의 꼴)과 공개 계약(worker.proto)의 추가, P3 진입 뒤의 설계(Phase gate) |
| BL-073 | High | SCHEDULED | N27(ADR-034 한계 15): 여러 PC가 같은 scope에 번갈아 쉬지 않고 게시하면 한 PC의 게시가 받아들여지는 시간에 상한이 없다 | 서버의 공개 계약(게시를 head 위에서만 받는 규칙, protobuf·API)을 바꾸게 되면 그 시점에 설계안과 함께 승인을 요청한다(소유자 지시 22 §1, 지시 23 §7) |
| BL-137 | High | SCHEDULED | P1-006의 SBOM·scan 산출물이 EVOLUTION 명세의 요구를 채우는지의 확인 (P3-007, TG-10) | 확인의 기록 자체는 승인 대상이 아니다. 산출물을 GitHub artifact로 남기기로 하면 ADR-025의 결정("전송하지 않는다")과 .github/workflows/를 바꾸는 것이라 명시 승인이 필요하다 |
| BL-151 | High | PARTIALLY_IMPLEMENTED | OPS-007의 나머지(PR #37)가 열려 있고 main과 충돌한다: ADR-032가 main에 없는데 main이 그것을 가리키고, workflow 검사의 medium 넷(Codex … | quality gate 변경(.github/workflows/ci.yml, scripts/validate_bundle.py)과 승인된 ADR-022의 대체다. PR #37은 지시 6의 7절이 승인했다고 적는다(원문은 branch에만 있다). H1을 닫는 데에는 소유자의 결정이 따로 필요하다. / quality gate 변경(scripts/validate_bundle.py는 검증 script다): merge에 소유자의 명시 승인이 필요하다. PR #37은 지시 6의 7절이 'Runner 검증 코드 변경'과 검증 통과 뒤의 merge를 승인했다고 적는다(그 원문은 PR #37의 branch에만 있다). / quality gate 변경(.github/workflows/ci.yml): merge에 소유자의 명시 승인이 필요하다. PR #37은 지시 6의 7절이 'GitHub Actions Workflow 변경'과 검증 통과 뒤의 merge를 승인했다고 적는다(그 원문은 PR #37의 branch에만 있다). / quality gate(workflow, 검증 script)와 저장소 설정에 대한 결정이다. |
| BL-168 | High | SCHEDULED | 개발 주체의 전환에서 뒤 Phase로 둔 것: provider adapter·orchestrator·대체 표·자체 project 등록(P2–P4), 전환 gate의 조건 열 … | quality gate 변경(prompts/는 gate 파일이다): merge에 소유자의 명시 승인이 필요하다. / 독립 리뷰의 reviewer 지정(gate)과 provider 승인 범위의 변경이다. |
| BL-017 | Medium | SCHEDULED | 이후 Phase에 도입할 의존성(ADR-004 표 C)과 Phase 진입 때의 의존성·공식 문서 재검증 | 승인된 ADR에 없는 새 의존성의 도입(AGENTS.md의 명시 승인 대상) |
| BL-021 | Medium | SCHEDULED | 역할 판단을 OPA로 옮기는 일 (ADR-006 한계 1 → ADR-012 결정 1: P3) | 새 의존성(OPA)과 권한 모델의 구현 변경: ADR-012가 재승인을 요구한다 |
| BL-024 | Medium | SCHEDULED | ADR-007 한계 가운데 남은 것: WS terminal 계약, 내지 않는 event type의 schema, SPDX 표기만 본 라이선스 | 새 공개 계약(WS terminal)은 CONTRACTS가 별도 승인을 요구한다 |
| BL-030 | Medium | SCHEDULED | 요청 수·연결 수 제한이 없다: 로그인·조직 생성·idempotency, 등록 endpoint와 gateway의 접속, 설정 REST | 인증 경로의 변경(PR은 명시 승인 대상) |
| BL-057 | Medium | READY | Worker·gateway의 작은 결함과 진단: heartbeat 최소 간격의 기준 시점, 전송(gRPC·WSS)의 log, `status`의 다음 pin, 갱신이 나지 않은 까닭의 log 수준, … | log의 분류만 바꾼다(인증·인증서의 처리나 공개 계약이 아니다). 파일이 mTLS gateway라 reviewer가 high risk로 보면 승인 대상으로 올린다 |
| BL-078 | Medium | SCHEDULED | PolicyVersion을 올리면 그 전의 revision 전부가 rollback 대상에서 빠진다: 올리는 task가 정하기로 한 것 | 소유자 결정 D24의 귀결을 바꾸거나 유지하는 결정, 서명되는 내용의 변경 |
| BL-107 | Medium | SCHEDULED | P3-001의 bus를 설계할 때 다시 정할 것: NOTIFY가 commit을 한 줄로 세운다, NOTIFY를 그 database의 모든 login이 듣는다(받아들인 medium), 재생 창이 … | DB migration, 새 의존성(bus) / 보안 정책(받아들인 medium의 재판정), DB migration / DB migration (바꿀 때) |
| BL-113 | Medium | PARTIALLY_IMPLEMENTED | "나는 이 사람·tenant라고 알고 있다"를 요청에 싣는 보호는 복원에만 있다 | 인증·세션 처리와 공개 계약의 추가 |
| BL-114 | Medium | READY | 화면(web)의 열린 low와 test 공백: test가 보지 않는 것, 시간에 기대는 e2e와 원인을 모르는 한 번의 실패, 계정이 하나뿐인 e2e, 꾸밈 없는 기본 오류 화면, … | 검증 script(scripts/test-e2e.sh)의 준비 단계를 바꾸는 경우 |
| BL-117 | Medium | SCHEDULED | 검증 실패의 감사 기록을 찾는 읽기가 tenant의 감사 기록을 훑는다: (tenant_id, action, target) 색인이 없다 | DB migration (audit_log 색인) |
| BL-120 | Medium | PARTIALLY_IMPLEMENTED | P1-004F: Worker 등록의 자격 증명 정리와 동시성 — lock과 `--replace`의 보고는 main에 있고(ADR-031), 실패한 등록의 새 key·인증서의 보고, auto 보관의 … | 인증·세션·권한·RLS·인증서·서명·비밀 처리: 절 2·3은 internal/worker/enroll.go·keystore.go에서 private key와 인증서를 지우고 알리는 방식을 바꾼다(P1-004B의 승인 목록도 enroll.go·state.go를 비밀 처리로 적었다). 절 4와 재등록 명령은 runbook 문서다. |
| BL-121 | Medium | READY | P1-004G: Worker CLI가 server가 쓴 글을 그대로 출력한다 — 여섯 절 모두 main에서 그대로다 | 인증·세션·권한·RLS·인증서·서명·비밀 처리: 절 1–4·6과 인증서 파일 다시 쓰기는 internal/worker/enroll.go·state.go에서 등록 응답과 인증서, 일회용 code가 지나는 transport를 바꾼다. 절 4는 이미 등록된 worker.json의 호환에도 닿는다(Claude 6차의 관찰). |
| BL-131 | Medium | READY | P1-006C: Docker Desktop에서 make test-compose가 /host_mnt 경로로 거짓 실패하는 원인 | 조사와 재는 도구(context/evidence/ 아래: gate 파일 아님)는 묻지 않고 할 수 있다. 결과로 scripts/compose.py의 mount 비교를 바꾸게 되면(예: HostConfig.Binds와 함께 보기) 검증 script의 변경이라 merge에 명시 승인이 필요하다. 기록상 task 자체는 "제안(승인 전)"이다 |
| BL-136 | Medium | PARTIALLY_IMPLEMENTED | Compose 설치에서의 backup·복원 절차가 없고, 복구의 뒷부분(key 복구, lease·세션 조정, 서비스 재개)은 훈련한 적이 없다 (ADR-025 한계 5) | runbook만 쓰는 것은 승인 대상이 아니다. compose.py가 backup용 DB role을 만들거나 DB에 닿는 길을 열면 권한(DB role)과 검증 script·배포 구성의 변경이라 명시 승인이 필요하다: 어느 쪽으로 할지는 설계에서 정한다 |
| BL-139 | Medium | READY | P1-004I: 복구 절차와 훈련의 충실도 — 여덟 절 가운데 일곱이 main에서 그대로다 (M24, B-M6 포함) | 인증·권한·비밀 처리(AGENTS.md의 명시 승인 대상, ADR-026 승인받는 것 6·10): 조항 6(비밀번호를 roles.sql에 적는 규칙), 조항 7·8(role 설정과 server parameter 권한을 복원 cluster에 다시 주는 규칙)이 runbook 5단계를 바꾼다. / 인증·권한·비밀 처리: 복원 cluster에 권한을 다시 주는 절차(ADR-026 승인받는 것 6) |
| BL-141 | Medium | READY | P1-004J: backup inventory와 검사의 강화 — 다섯 절 가운데 넷이 main에서 그대로다 (B-M4, B-M5, B-L19와 internal/backup의 열린 low 포함) | 인증·권한·비밀 처리(AGENTS.md의 명시 승인 대상): 조항 2(DB 권한의 대조 범위를 바꾸고, 줄이 달라져 이전에 봉인한 세트를 거부하거나 형식을 올리게 된다: ADR-026 승인받는 것 7 '명령이 거부하게 된 것'의 연장). 조항 5와 B-L19(명령이 내는 거부 문장: 비밀이 출력에 실리는 길에 닿아 애매하므로 넣는다). / 인증·권한·비밀 처리: DB 권한의 대조 범위와 세트의 줄이 바뀐다(ADR-026 승인받는 것 7의 연장) |
| BL-155 | Medium | PARTIALLY_IMPLEMENTED | OPS-005: 쌓은 PR이 main이 아닌 branch로 merge되는 일의 재발 방지 — 감사 도구의 판정과 기록 꼴(ADR-029 결정 10)이 main에 없다 | quality gate 변경(scripts/pr-audit.py와 그 test는 검증 script)과 승인된 ADR-029에 결정을 더하는 것이다. task의 note가 명시 승인 대상이라고 적는다. / OPS-005와 같다(검증 script와 승인된 ADR의 변경). |
| BL-163 | Medium | SCHEDULED | ADR-020 C1(세 번째 provider)의 답이 ADR-020과 P2 prompt에 적혀 있지 않다: 지시 19 §9가 Antigravity CLI로 정했다 | prompts/phases/P2.md를 고치는 부분은 gate 파일의 변경이어서 merge에 명시 승인이 필요하다. ADR-020의 C1을 답으로 적는 것은 소유자의 말(지시 19)의 기록이다. |
| BL-180 | Medium | READY | Agent 점검·복구 절차와 agent가 만든 임시 실행 제한의 추적·해제(지시 11–18의 16절, 지시 24·25)가 공통 지침 문서에 없다 | AGENTS.md와 그것을 가리키는 지침 문서(CLAUDE.md, GEMINI.md, prompts/)는 gate 파일이다: merge에 소유자의 명시 승인이 필요하다. 내용은 소유자가 지시 24·25로 정했다 |
| BL-025 | Low | SCHEDULED | OpenAPI에 예시가 하나도 없고 lint 규칙 oas3-missing-example이 꺼진 채다 | 규칙을 켜는 부분만: 검증 target의 설정(vacuum-ruleset.yaml) 변경 |
| BL-031 | Low | READY | P1-005A·B의 열린 지적과 test 공백 — internal/identity, 로그인 handler, internal/tenant | internal/identity·authz의 code를 고치는 부분은 인증·세션·권한 처리다(AGENTS.md의 명시 승인 대상). test만이면 해당 없다 |
| BL-051 | Low | SCHEDULED | protocol version의 범위(min/max) 협상은 version이 둘이 될 때 한다 (ADR-013 결정 3) | worker.proto의 변경이 호환되지 않으면 공개 계약의 breaking change다 |
| BL-082 | Low | SCHEDULED | scripts/ci-preflight.sh의 주석과 진단 문구가 잰 경계(2.37.3)와 다르고, 제품과 읽는 규칙이 다르다 | 품질 gate의 변경(scripts/의 검증 script) |
| BL-129 | Low | READY | P1-006A: 적힌 꼴 reader가 렌더링 없이도 Compose가 거부하는 꼴 넷을 거부한다 | 품질 gate의 변경(scripts/의 검증 script). 개발은 묻지 않고 할 수 있다(시험 강화이고 새 요구사항·의존성·구조 변경이 없다). |
| BL-130 | Low | READY | P1-006B: Compose 검사 suite의 시작과 남은 변형, f418d8e 리뷰의 열린 low, 증거와 재는 도구의 low | 품질 gate의 변경(scripts/의 검증 script). 개발은 묻지 않고 할 수 있다(시험 강화이고 새 요구사항·의존성·구조 변경이 없다). / context/evidence/ 아래의 도구와 출력이다(gate 파일 아님) |
| BL-142 | Low | SCHEDULED | 검증 target과 script의 작은 결함 둘: `make restore-test`가 test를 하나도 돌리지 않아도 exit 0이다, `scripts/test-integration.sh`가 … | quality gate 변경(Makefile의 검증 target, scripts/의 검증 script) / quality gate 변경(scripts/의 검증 script) |
| BL-176 | Low | SCHEDULED | Phase prompt 여덟의 둘째 줄이 모두 "이전 phase gate 기록 확인(없음: P0)"이다 | quality gate 변경(prompts/는 gate 파일이다): merge에 소유자의 명시 승인이 필요하다. / 바꾼다면 `prompts/`의 변경이라 명시 승인 대상이다. |
| BL-022 | Enhancement | SCHEDULED | 조직 기능의 빈 곳: Organization → Team → Workspace 계층, 초대와 구성원 REST API, 기업 IdP(OIDC) | db/migrations와 권한 모델의 변경 / 새 제품 요구사항과 권한 모델(구성원 제거 때의 Worker·scope 처리는 소유자 결정) / 인증 모델과 새 의존성(go-oidc, x/oauth2) |

## 자동 개발에 편입한 것

지시 23 §6의 조건(기존 확정 요구사항의 구현 완성, 기존 구현의 결함 수정, 호환성을 유지하는 개선, 성능·안정성, test와 검증의 보완, 기존 구조 안의 리팩터링, 문서와 구현의 불일치 해소)을 채우는 것을 개발 task로 `context/ACTIVE_TASKS.yaml`에 두었다. task의 `backlog_ids`와 항목의 `related_task`가 서로를 가리킨다.

### "제안(승인 전)"에서 개발 task로 바꾼 것 (9)

| task | 제목 | 항목 | 우선순위 | merge의 명시 승인 |
|---|---|---|---|---|
| P1-004F | Worker 등록의 자격 증명 정리 — 남은 것 (lock과 --replace의 보고는 ADR-031로 닫혔다) | BL-120 | Medium | merge 때 |
| P1-004G | Worker CLI가 출력하는 server의 글 | BL-121 | Medium | merge 때 |
| P1-004H | 설정 저장소 복구 runbook | BL-084, BL-122 | Medium | 아니오 |
| P1-004I | 복구 절차와 훈련의 충실도 | BL-139, BL-140 | Medium | merge 때 |
| P1-004J | backup inventory와 검사의 강화 | BL-141 | Medium | merge 때 |
| P1-006A | Compose 적힌 꼴 reader의 정밀도 | BL-129 | Low | merge 때 |
| P1-006B | Compose 검사 suite의 시작과 남은 변형 | BL-130 | Low | merge 때 |
| P1-006C | Docker Desktop의 /host_mnt 거짓 실패의 원인 | BL-131 | Medium | merge 때 |
| P1-006D | 재는 도구의 Docker 정리 — 남은 도구의 확인과 새 probe의 조건 | BL-132 | Low | 아니오 |

P1-006E는 할 일이 없어 DONE으로 닫았다(BL-128). "제안(승인 전)"으로 남은 task는 없다. ADR-031이 적어 둔 제안 일곱은 task가 아니었고 모두 새 기록·새 계약이나 승인된 결정의 변경이어서 결정이 필요한 것으로 두었다(BL-059, BL-060).

### 새로 만든 개발 task (9)

| task | 제목 | 항목 | 우선순위 | merge의 명시 승인 |
|---|---|---|---|---|
| OPS-010 | 기록과 문서의 정합: backlog 감사에서 나온, main의 사실과 다른 기록과 문장 (backlog에서 편입) | BL-010, BL-027, BL-058, BL-091, BL-123, BL-124, BL-153, BL-156 | Medium | 아니오 |
| P1-005C | identity·tenant의 열린 지적과 test 공백, 다시 돌릴 수 있는 변형 검사 (backlog에서 편입) | BL-026, BL-031 | Low | merge 때 |
| P1-001E | Worker·gateway의 test 공백과 시간에 기대는 test (backlog에서 편입) | BL-056 | Medium | 아니오 |
| P1-001F | Worker·gateway의 작은 결함과 진단: heartbeat 최소 간격의 기준, 전송의 log, status의 다음 pin, 갱신·panic의 log 수준 (backlog에서 편입) | BL-057 | Medium | merge 때 |
| P1-001G | 실제 두 PC와 실제 브라우저로 밟지 않은 길의 검증: LAN·NAT 직접 연결, WSS, 실제 인증서 갱신, rollback·공용 scope, 화면의 충돌, HTTPS console (backlog에서 편입) | BL-048 | High | 아니오 |
| P1-003I | 설정 저장소와 동기화의 작은 결함과 열린 low: gitexec의 exit 128, 도는 Worker의 경로 확인, test 공백 (backlog에서 편입) | BL-085, BL-086 | Medium | 아니오 |
| P1-004K | Control Plane의 종료·log 수준·event stream의 열린 low와 test 공백 (backlog에서 편입) | BL-109 | Medium | 아니오 |
| P1-004L | 화면(web)의 열린 low와 test 공백: 시간에 기대는 e2e, 계정이 하나뿐인 e2e, 작은 문구 (backlog에서 편입) | BL-114 | Medium | merge 때 |
| OPS-011 | Agent 점검·복구 절차와 임시 실행 제한의 추적·해제를 공통 지침에 싣는다 (소유자 지시 24·25, backlog에서 편입) | BL-180 | Medium | merge 때 |

이미 있던 task에 붙인 것: P1-GATE(BL-037, BL-101), OPS-005(BL-155), 소유자가 미리 정한 P1-003F(BL-072)·P1-003G(BL-073)·P1-003H(BL-074).

새 task는 모두 TODO다. 순서는 우선순위와 의존성으로 정한다(ADR-036 결정 5·8): High인 P1-001G와, PR #45가 들어와 시작할 수 있게 된 P1-003I, P1 gate 보고 전에 하는 OPS-010이 먼저다. OPS-011은 2026-12-24의 증분 확인에서 더했다. 목표는 핵심 기능 80, backlog 20이다(고정 비율이 아니다).

SCHEDULED 52개는 지금 task로 만들지 않았다: 목표 Phase의 개발 계획을 세울 때 task 목록에 넣는다(ADR-036 적용 세부 4).

## 판단이 갈린 것

영역을 읽은 조사와 이 감사의 분류가 다른 곳이다. 소유자나 reviewer가 달리 보면 고친다.

1. **P1-004G, P1-004I, P1-004J**: 영역 조사는 착수 전 승인(NEEDS_APPROVAL)으로 분류했다. 까닭은 인증서·비밀·DB 권한을 다루는 code에 닿는다는 것과, 앞선 지시(지시 9 §4)가 제안을 task로 올리는 것을 소유자의 결정으로 두었다는 것이다. 이 감사는 개발 task로 바꾸고 merge 때의 명시 승인을 남겼다. 근거: 셋 다 독립 리뷰가 낸 medium 결함을 옮겨 둔 것이라 "기존 구현의 결함 수정"이고(지시 23 §6), 인증·권한의 정책이나 모델을 바꾸지 않으며, 그 PR은 어차피 승인 없이는 `main`에 들어가지 못한다. P1-004F도 같은 판단이다.
2. **P1-006D**: 영역 조사는 P1-006C에 합쳐 닫기를 권했다(결함이 있던 도구가 지워졌다). 이 감사는 닫지 않았다: 남은 도구가 조건을 지킨다는 것은 읽어서 본 것이고 돌려서 확인한 적이 없다. 사용자의 결정이나 실제 검증 없이 끝난 것으로 적지 않는다(ADR-036 적용 세부 8).
3. **Worker의 OS service 등록**(BL-049): 한 조사는 READY, 다른 조사는 결정 필요로 냈다. DEPLOY 명세의 P1 문장에 있고 P1 계획에는 없던 것이라 P1 gate가 이것을 요구하는지가 걸려 있다: 결정 필요로 두었다.
4. **PR #1–#17의 독립 리뷰**(BL-023): 세 조사가 READY·High로 냈다. ADR-018은 "진행 중인 task부터" 적용한다고 적었고 소급 리뷰는 어느 기록도 약속하지 않았다: 범위를 넓히는 일이라 결정 필요로 두었다.
5. **Phase prompt의 둘째 줄**(BL-176): 한 조사는 여덟 파일의 공통 문구라 결함이 아니라고, 다른 조사는 고칠 것이라고 보았다. 문장이 P1부터는 사실이 아니므로 남겼다(Low, `prompts/`라 merge 때 승인).
6. **목표가 P2인 것의 READY**: 영역 조사가 READY로 낸 것 가운데 P2의 설계나 장비가 있어야 하는 것은 SCHEDULED로 옮겼다(예: BL-118, BL-071). READY는 지금 task가 된 것만이다.
7. **ADR-016 한계 19의 우선순위**(BL-069): 위 "먼저 볼 것"에 적었다.

## 등록하지 않은 후보 (9)

| 후보 | 까닭 |
|---|---|
| P1-003E(저장부터 적용까지 30초)가 main에 없다: PR #45가 열려 있다 | 진행 중인 task(P1-003E의 PR #45, P1-GATE)의 수용 기준 자체다. gate의 필수 항목을 backlog로 옮기면 gate를 비켜 가는 길이 된다(지시 23 §11, ADR-036 결정 10): 등록하지 않고 그 task에 둔다. |
| 실제 두 Mac에서 11개 시나리오를 양방향으로 재는 검증이 남았다(지시 19 §5) | 진행 중인 task(P1-003E의 PR #45, P1-GATE)의 수용 기준 자체다. gate의 필수 항목을 backlog로 옮기면 gate를 비켜 가는 길이 된다(지시 23 §11, ADR-036 결정 10): 등록하지 않고 그 task에 둔다. |
| P1 gate 보고서가 main에 없다: 초안은 push하지 않은 local branch에 있고 사람 승인이 남았다 | 진행 중인 task(P1-003E의 PR #45, P1-GATE)의 수용 기준 자체다. gate의 필수 항목을 backlog로 옮기면 gate를 비켜 가는 길이 된다(지시 23 §11, ADR-036 결정 10): 등록하지 않고 그 task에 둔다. |
| 소유자 지시 19·21·22의 기록과 P1-003E·F·G·H의 task 항목이 main에 없다 | 진행 중인 task(P1-003E의 PR #45, P1-GATE)의 수용 기준 자체다. gate의 필수 항목을 backlog로 옮기면 gate를 비켜 가는 길이 된다(지시 23 §11, ADR-036 결정 10): 등록하지 않고 그 task에 둔다. |
| P1-004I·P1-004J(복구의 남은 것): 실제 운영 data 전에 | gate 보고서 초안의 표 행이다: 가리키는 task의 항목이 따로 등록되어 있다(P1-004F–J, P1-006A–E, OPS-005). |
| P1-006A–E(Compose와 공급망의 남은 것). P1-006E는 CI의 `linux amd64 (compose)` job과 겹치는지 본다 | gate 보고서 초안의 표 행이다: 가리키는 task의 항목이 따로 등록되어 있다(P1-004F–J, P1-006A–E, OPS-005). |
| P1-004F–H(감사·관측의 남은 것) | gate 보고서 초안의 표 행이다: 가리키는 task의 항목이 따로 등록되어 있다(P1-004F–J, P1-006A–E, OPS-005). |
| OPS-005가 IN_PROGRESS로 남아 있다 | gate 보고서 초안의 표 행이다: 가리키는 task의 항목이 따로 등록되어 있다(P1-004F–J, P1-006A–E, OPS-005). |
| 지시 19 §3이 인용한 '게시 이후 적용 5.4~16초'는 실행 2만의 범위다(전체는 1.8–17.4초) | 결함이 아니다: 지시 19 §3이 인용한 범위는 실행 2의 것이고 전체 범위는 증거에 따로 있다. 고칠 것이 없다(소유자 지시의 원문은 고치지 않는다). |

진행 중인 task의 수용 기준은 backlog가 아니다. 특히 P1-003E의 "저장부터 적용까지 30초"가 `main`에 없는 것, 지시 19 §5의 두 Mac 11개 시나리오 측정이 남은 것, P1 gate 보고서와 그 승인이 남은 것은 **P1 gate의 필수 항목**이다. backlog로 옮기면 gate를 비켜 가는 길이 되므로(지시 23 §11) 등록하지 않았다.

## 전체 표 (지시 23 §13)

상태와 우선순위의 뜻은 ADR-036에 있다. "승인"의 값: 아니오 / merge 때(개발은 시작할 수 있다) / 결정 필요(시작 전).

| ID | 발생 Phase | 내용 | 우선순위 | 현재 상태 | 개발 예정 Phase | 승인 필요 여부 |
|---|---|---|---|---|---|---|
| BL-001 | P0 | P0 gate가 P1로 넘긴 일과 P0 gate 항목의 한계 가운데 P1에서 끝난 것 | — | VERIFIED_DONE | — | — |
| BL-002 | P0 | ADR-006·007·010의 한계 가운데 main에서 해소되거나 좁혀진 것 (ADR의 글은 그대로다) | — | VERIFIED_DONE | — | — |
| BL-003 | P0 | ADR-004·ADR-009의 받아들인 한계와 알려진 경고 | — | ACCEPTED_LIMITATION | — | — |
| BL-004 | P0 | ADR-006의 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-005 | P0 | ADR-008의 받아들인 한계 (수용시험 기록 형식) | — | ACCEPTED_LIMITATION | — | — |
| BL-006 | P1 | ADR-010의 받아들인 한계와 로그인에 없는 기능 (passphrase 변경, 세션 목록·전체 로그아웃, 재hash, 유출 목록 검사) | — | ACCEPTED_LIMITATION | — | — |
| BL-007 | P1 | ADR-012의 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-008 | P1 | 애플리케이션 DB role로 임의 SQL을 실행할 수 있으면 인증과 역할이 무너진다 (T-23, 미해결로 표기) | — | ACCEPTED_LIMITATION | — | — |
| BL-009 | P0 | 의존성 라이선스를 판정하지 않는다: 허용할 라이선스의 집합이 정해진 적이 없다 | Medium | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-010 | P0 | evals/CASES.json의 remaining이 끝난 일을 남은 것으로 적는다 (AT-001, 002, 004, 008, 026, 028) | Low | READY | P1 | 아니오 |
| BL-011 | P0 | AT-003(저장소 Adapter 시험, 파생 인덱스 재구축)은 한 번도 실행되지 않았다 | Medium | SCHEDULED | P4 | 아니오 |
| BL-012 | P0 | AT-019의 남은 것: provider 전송 차단, 승인 분리, 검색 경로, 전 경로 redaction | High | SCHEDULED | P2 | 아니오 |
| BL-013 | P0 | tenant별 개별 내보내기와 복원은 검증하지 않았다 (AT-026의 남은 것) | Medium | SCHEDULED | P7 | 아니오 |
| BL-014 | P0 | AT-028의 남은 것: 나머지 핵심 모듈의 계약 구현 | Medium | SCHEDULED | P3 | 아니오 |
| BL-015 | P0 | Phase gate 미충족 시 착수 금지를 자동으로 강제하는 장치가 없다 (AT-029) | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-016 | P0 | AI 지침 파일(AGENTS.md·CLAUDE.md·GEMINI.md)의 동기화를 검증하는 수단이 없다 | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-017 | P0 | 이후 Phase에 도입할 의존성(ADR-004 표 C)과 Phase 진입 때의 의존성·공식 문서 재검증 | Medium | SCHEDULED | P2 | merge 때 |
| BL-018 | P0 | S3 호환 object store의 선택이 P1 ADR에서 내려지지 않았다 | Low | NEEDS_APPROVAL | P4 | 결정 필요 |
| BL-019 | P0 | Antigravity CLI의 공식 문서 검증이 없다 (ADR-005 미검증, P2-004 선행 조건) | High | SCHEDULED | P2 | merge 때 |
| BL-020 | P0 | 상용 CLI의 실제 로그인·세션·취소·재개 smoke와 계정별 조건은 검증하지 않았다 | High | SCHEDULED | P2 | 아니오 |
| BL-021 | P0 | 역할 판단을 OPA로 옮기는 일 (ADR-006 한계 1 → ADR-012 결정 1: P3) | Medium | SCHEDULED | P3 | merge 때 |
| BL-022 | P0 | 조직 기능의 빈 곳: Organization → Team → Workspace 계층, 초대와 구성원 REST API, 기업 IdP(OIDC) | Enhancement | SCHEDULED | P7 | merge 때 |
| BL-023 | P1 | ADR-018 전에 merge된 PR #1–#17(RLS, 로그인·세션, 역할, 내부 CA·인증서, mTLS gateway, 설정 저장소와 동기화)은 독립 리뷰를 받은 적이 없다 | High | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-024 | P0 | ADR-007 한계 가운데 남은 것: WS terminal 계약, 내지 않는 event type의 schema, SPDX 표기만 본 라이선스 | Medium | SCHEDULED | P2 | merge 때 |
| BL-025 | P0 | OpenAPI에 예시가 하나도 없고 lint 규칙 oas3-missing-example이 꺼진 채다 | Low | SCHEDULED | P2 | merge 때 |
| BL-026 | P0 | P0-003·P0-004·P1-005A·P1-005B의 변형 검사 script가 저장소에 없다 | Low | READY | 관련 모듈 변경 시 | 아니오 |
| BL-027 | P0 | P0·P1 초기 문서의 낡은 문장 (ADR 상태 줄, 결정 기록의 "미정", 계획의 "다음", 위협 모델의 낡은 문장과 겹친 번호, 없는 task P1-007) | Low | READY | P1 | 아니오 |
| BL-028 | P0 | POLICY_REGISTRY의 implementation이 30개 모두 not_started다 | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-029 | P0 | 개발 PC의 권한 승인 우회 alias 제거가 확인되지 않았다 (T-20, 열린 위험 1) | Medium | BLOCKED | P1 | 아니오 |
| BL-030 | P1 | 요청 수·연결 수 제한이 없다: 로그인·조직 생성·idempotency, 등록 endpoint와 gateway의 접속, 설정 REST | Medium | SCHEDULED | P3 | merge 때 |
| BL-031 | P1 | P1-005A·B의 열린 지적과 test 공백 — internal/identity, 로그인 handler, internal/tenant | Low | READY | 관련 모듈 변경 시 | merge 때 |
| BL-032 | P1 | 만료된 세션·설정 code·enrollment code·idempotency 기록을 치우는 주기 작업과 보존 정책이 없다 (폐기된 Worker·인증서 기록의 보관 기간 포함) | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-033 | P1 | 로그인이 그 브라우저가 가지고 있던 세션을 끝내지 않는다 (사용자 결정 대기) | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-034 | P0 | ADR-004 표 B와 DEPLOY 명세가 정한 sqlc·koanf를 쓰지 않는다 | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-035 | P0 | Windows와 Intel에서의 실행은 검증하지 않았다: Windows Worker는 고려하지 않았다 (ADR-013 한계 16) | Enhancement | SCHEDULED | P7 | 결정 필요 |
| BL-036 | P0 | 위협 모델에서 "계획"으로 남은 통제와 TG-09가 요구하는 통제(sandbox, egress allowlist, redaction)를 만드는 task가 task 목록에 없다 | High | SCHEDULED | P2 | 아니오 |
| BL-037 | P1 | main의 task 기록과 상태 문서가 merge·승인 뒤의 사실과 다르다 (IN_REVIEW·merged NO로 남은 task들, 채우지 않은 delivery, "제안"으로 남은 승인된 ADR의 상태 줄) | Medium | READY | P1 | 아니오 |
| BL-038 | P1 | ADR-011의 받아들인 한계 (묶음) | — | ACCEPTED_LIMITATION | — | — |
| BL-039 | P1 | ADR-013의 받아들인 한계 (묶음) | — | ACCEPTED_LIMITATION | — | — |
| BL-040 | P1 | ADR-033의 받아들인 한계 (묶음) | — | ACCEPTED_LIMITATION | — | — |
| BL-041 | P1 | ADR-011·013의 한계 가운데 뒤 task가 대체한 것 (TLS 없는 등록 길, 인증서 갱신 없음, gateway 인증서 교체, sequence 재생, 동시 enroll) | — | SUPERSEDED | — | — |
| BL-042 | P1 | ADR-011·013의 한계와 P1-001C 리뷰의 medium 가운데 main에서 닫힌 것 | — | VERIFIED_DONE | — | — |
| BL-043 | P1 | 구성원을 tenant에서 빼면 그 사람의 Worker를 폐기할지 (ADR-011 한계 6, 다시 묻기로 한 결정) | Medium | BLOCKED | P7 | 결정 필요 |
| BL-044 | P1 | P3가 일을 내려보내기 직전에 인증서를 다시 확인한다 (ADR-013 한계 3) | High | SCHEDULED | P3 | merge 때 |
| BL-045 | P1 | 실제 macOS Keychain과 Linux Secret Service에서 Worker key의 보관과 갱신을 돌려 본 적이 없다 (ADR-013 한계 15) | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-046 | P1 | 운영자 인증서 방식(시스템 root)은 실제 공인 인증서로 확인한 적이 없다 (ADR-013 한계 17) | Medium | BLOCKED | P7 | 아니오 |
| BL-047 | P1 | Linux 실제 기기에서의 Worker smoke가 없다 (desktop의 Secret Service, 세션 없는 Linux의 0600 보관) | Medium | BLOCKED | P2 | 아니오 |
| BL-048 | P1 | 실제 두 PC와 실제 브라우저로 밟지 않은 길: LAN·NAT의 직접 연결(AT-004), WSS의 실제 경로, 실제 binary의 인증서 갱신, rollback·공용 scope·resolve, 화면의 실제 충돌, … | High | READY | P2 | 아니오 |
| BL-049 | P1 | aeos-worker를 OS service(launchd user agent, systemd user unit)로 등록하는 것이 없다: DEPLOY 명세의 P1 문장에 있고 P1 계획에는 없었다 (ADR-013 … | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-050 | P1 | "약함"으로 보고한 Worker에 높은 위험의 일을 주지 않는 것 (ADR-013 결정 6) | Medium | SCHEDULED | P3 | 아니오 |
| BL-051 | P1 | protocol version의 범위(min/max) 협상은 version이 둘이 될 때 한다 (ADR-013 결정 3) | Low | SCHEDULED | P3 | merge 때 |
| BL-052 | P1 | 규모·부하·장시간을 잰 적이 없다: Worker 수, 시간 단위의 연결 유지, 실제 회선 단절, 설정 동기화의 규모, event stream의 부하와 proxy, 기다리는 AwaitConfig의 서버 비용 | Medium | SCHEDULED | P3 | 아니오 |
| BL-053 | P1 | WSS 터널이 deprecated인 x/net/http2.Server.ServeConn을 쓴다 (ADR-033 한계 3) | Medium | SCHEDULED | 관련 모듈 변경 시 | 아니오 |
| BL-054 | P1 | 개발 Compose(make dev-up)에는 `--gateway-wss`를 켤 길이 없다 | Low | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-055 | P1 | 공개 저장소에 남은 개인 경로: main의 증거 파일 30개에 home directory의 절대 경로가 있고, 원격 branch의 앞선 commit에는 가리기 전의 파일이 있다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-056 | P1 | Worker·gateway의 test 공백과 시간에 기대는 test — internal/gateway, internal/worker, cmd/worker (P1-001A–D와 P1-004B의 열린 low) | Medium | READY | P2 | 아니오 |
| BL-057 | P1 | Worker·gateway의 작은 결함과 진단: heartbeat 최소 간격의 기준 시점, 전송(gRPC·WSS)의 log, `status`의 다음 pin, 갱신이 나지 않은 까닭의 log 수준, gateway … | Medium | READY | P2 | merge 때 |
| BL-058 | P1 | P1-001C·D의 열린 low(문서와 기록)와, ADR-031이 승인되면 더하기로 한 문장이 ADR-013·011·024에 없다 | Medium | READY | P1 | 아니오 |
| BL-059 | P1 | ADR-031의 제안(승인 전) 가운데 새 기록·새 계약·RLS가 필요한 것 다섯: 접속 주소의 기록과 알림, 인증서 거절의 감사 기록, 다음 pin을 받은 Worker의 화면, 감사 행과 인증서 행을 읽는 길, … | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-060 | P1 | ADR-031의 제안(승인 전) 가운데 Worker의 key 처리를 바꾸는 것 둘: 쓰는 key를 지금 읽지 못할 때 기다리며 다시 묻기, lock을 건 directory의 handle에서 파일 열기(openat) | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-061 | P1 | P3의 Assign·Cancel이 durable update와 stream을 쓰기 전에: stream send마다의 시간 제한, 갱신 인증서 하나로만 검증한 durable update·replay의 재검토 | High | SCHEDULED | P3 | merge 때 |
| BL-062 | P1 | 갱신 사슬의 총수명 상한(탈취된 key의 "최대 7일"이 갱신으로 바뀐다) | — | REJECTED | — | — |
| BL-063 | P1 | P1-001D의 초기 round가 남긴 test 공백과 7차 검증에서 찾은 날짜 폭탄은 main에서 닫혔다 | — | VERIFIED_DONE | — | — |
| BL-064 | P1 | 앞선 시도(branch agent/P1-001D-1과 Codex의 commit되지 않은 작업)에만 있던 것 | — | SUPERSEDED | — | — |
| BL-065 | P1 | 남겨 둔 것의 정리: merge된 작업 branch와 옛 worktree, 복구 때 만든 backup ref 22개, OPS-003이 소유자의 기계와 GitHub에 남긴 것(volume, 도구 directory, … | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-066 | P1 | Codex reviewer가 sandbox 때문에 Go를 build·실행하지 못한 round(2차 B, 4차 B) | Low | SCHEDULED | P2 | 아니오 |
| BL-067 | P1 | ADR-031 한계 가운데 알고 받아들인 것 (후속 약속 없음) | — | ACCEPTED_LIMITATION | — | — |
| BL-068 | P1 | ADR-014–017·028의 한계 가운데 뒤 task가 main에서 메운 것 열하나 | — | VERIFIED_DONE | — | — |
| BL-069 | P1 | Worker가 revision을 놓는 순간에 같은 파일에 쓴 저장을 그 PC에서 잃는다 (ADR-016 한계 19, ADR-015 한계 8): P2에서 adapter가 이 directory를 쓰기 전에 정하기로 한 … | High | SCHEDULED | P2 | 아니오 |
| BL-070 | P1 | ADR-034 한계 14: 게시를 보내는 동안 이전 내용으로 되돌린 저장이 덮어쓰인다(task 없음) | Medium | SCHEDULED | P2 | 아니오 |
| BL-071 | P1 | 두 PC의 도구가 같은 파일을 번갈아 고쳐 쓰면 끝없이 게시된다: 막는 장치가 없다 (ADR-016 한계 16, ADR-034 한계 9) — P2에서 정하기로 한 것 | High | SCHEDULED | P2 | 아니오 |
| BL-072 | P1 | N26(ADR-034 한계 12): 크기 상한 가까이에서의 일부 게시 — 무관한 익은 변경이 그 변경이 멈출 때까지 늦어진다 | Medium | SCHEDULED | P2 | 아니오 |
| BL-073 | P1 | N27(ADR-034 한계 15): 여러 PC가 같은 scope에 번갈아 쉬지 않고 게시하면 한 PC의 게시가 받아들여지는 시간에 상한이 없다 | High | SCHEDULED | P3 | merge 때 |
| BL-074 | P1 | N46과 같은 함수의 빠진 test 둘: 옛 journal의 되돌리지 못한 적용이 head가 생긴 뒤에도 revision을 이름해 보고되지 않는다 | Low | SCHEDULED | 관련 모듈 변경 시 | 아니오 |
| BL-075 | P1 | head가 바뀐 뒤 Worker가 알기까지 한 주기(15초)가 걸리고 주기를 바꾸는 flag가 없다 | — | DUPLICATE | — | — |
| BL-076 | P1 | 실제 Runtime 설정(~/.claude, ~/.codex 등)으로의 변환은 P2 adapter다 | High | SCHEDULED | P2 | 아니오 |
| BL-077 | P1 | 승인된 실행 파일(Skill·MCP·hook)의 동기화는 승인 절차가 생긴 뒤다 | Enhancement | SCHEDULED | P2 | 결정 필요 |
| BL-078 | P1 | PolicyVersion을 올리면 그 전의 revision 전부가 rollback 대상에서 빠진다: 올리는 task가 정하기로 한 것 | Medium | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-079 | P1 | 설정 저장소는 자라기만 한다: gc도 scope별 크기 한도도 disk 감시도 없고, 위협 모델은 없는 task P1-007을 가리킨다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-080 | P1 | 게시는 DB transaction(scope 잠금, membership 잠금)을 잡은 채 git을 실행한다 | Medium | SCHEDULED | P3 | 아니오 |
| BL-081 | P1 | 공용 scope에 게시할 client 도구가 없다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-082 | P1 | scripts/ci-preflight.sh의 주석과 진단 문구가 잰 경계(2.37.3)와 다르고, 제품과 읽는 규칙이 다르다 | Low | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-083 | P1 | git 최소 version을 잰 경계인 2.37.3으로 내리는 대안 | — | REJECTED | — | — |
| BL-084 | P1 | SQL로 넣은 revision 행 때문에 막힌 scope를 푸는 절차가 없다 | Medium | READY | P2 | 아니오 |
| BL-085 | P1 | 설정 동기화의 작은 결함 둘: gitexec.OK가 git의 exit 128(오류)을 "없다"로 돌려준다, 도는 Worker의 설정 follower(configsync.New)가 상대 경로 확인을 거치지 않는다 | Medium | READY | P2 | 아니오 |
| BL-086 | P1 | 설정 저장소와 동기화의 열린 low와 test 공백 — internal/configrepo, internal/configspec, internal/gitexec, internal/worker/configsync … | Low | READY | 관련 모듈 변경 시 | 아니오 |
| BL-087 | P1 | migration 00007·00008·00009를 되돌린 schema에 binary를 띄워 보지 않았다 | Low | SCHEDULED | P5 | 아니오 |
| BL-088 | P1 | 승인 기록 없이 "제안"으로 남은 ADR의 상태 줄(ADR-009, 018의 결정 4–6, 021, 023, 024)과, 승인된 ADR-014–017의 한계 가운데 뒤 task가 메운 것에 그 구절이 없다 | Low | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-089 | P1 | P1-003A·B 리뷰의 medium 가운데 한계로 받아들인 것 셋 (한 sync directory를 두 Worker가 쓰는 것, PC 쪽 pack 실패의 구분, 파일↔directory 바꿈) | — | ACCEPTED_LIMITATION | — | — |
| BL-090 | P1 | P1-002·P1-003A–C의 열린 low 가운데 한계로 적고 받아들인 것 — internal/configrepo, internal/worker/configsync, internal/gateway | — | ACCEPTED_LIMITATION | — | — |
| BL-091 | P1 | 열린 low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 포함) | Low | READY | P1 | 아니오 |
| BL-092 | P1 | ADR-014 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-093 | P1 | ADR-015 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-094 | P1 | ADR-016 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-095 | P1 | ADR-017 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-096 | P1 | ADR-028 받아들인 한계와 하지 않은 대안 | — | ACCEPTED_LIMITATION | — | — |
| BL-097 | P1 | ADR-030 받아들인 한계 | — | ACCEPTED_LIMITATION | — | — |
| BL-098 | P1 | P1-003D의 받아들인 한계(절대 경로의 link, 말없는 "기록 없음", TOCTOU, Windows)와, 폐기된 Worker의 stream이 다음 heartbeat까지 사는 것(의도한 동작) | — | ACCEPTED_LIMITATION | — | — |
| BL-099 | P1 | ADR-034의 받아들인 한계(1–8, 11, 13과 결정 7의 느린 look) | — | ACCEPTED_LIMITATION | — | — |
| BL-100 | P1 | PRD 22행을 '이벤트 시각 → 적용 시각'으로 직접 재는 검증: 정의가 바뀌었다 | — | SUPERSEDED | — | — |
| BL-101 | P1 | P1 gate 보고서의 PR에서 고치기로 한 것: PR #41·#44의 열린 low 열다섯(문서와 기록), 절차서에 없는 실행 2의 두 가지, 증거 README의 RSS 범위, 돌리지 않은 smoke 변형 다섯 | Low | READY | P1 | 아니오 |
| BL-102 | P1 | P1 gate 보고서 초안이 소유자에게 묻는 결정 여덟 (PRD 목표값의 측정, 알려진 제한사항의 수용, 합산 idle 메모리, 둘째 Mac의 RSS, SSH tunnel과 AT-004, 조건부 승인, … | Medium | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-103 | P1 | AT-023의 남은 절반: 작업·attempt·승인 event와 승인/중단 UI | High | SCHEDULED | P3 | 아니오 |
| BL-104 | P1 | ADR-019 한계 가운데 받아들인 것 (event 저장과 SSE) | — | ACCEPTED_LIMITATION | — | — |
| BL-105 | P1 | ADR-021 한계 가운데 받아들인 것과 P1-004D에서 결정으로 적은 화면의 동작 | — | ACCEPTED_LIMITATION | — | — |
| BL-106 | P1 | ADR-023 한계 가운데 받아들인 것 (/settings/sync와 파일 목록 읽기) | — | ACCEPTED_LIMITATION | — | — |
| BL-107 | P1 | P3-001의 bus를 설계할 때 다시 정할 것: NOTIFY가 commit을 한 줄로 세운다, NOTIFY를 그 database의 모든 login이 듣는다(받아들인 medium), 재생 창이 tenant마다 최근 … | Medium | SCHEDULED | P3 | merge 때 |
| BL-108 | P1 | 화면 영역에서 뒤 task가 main에서 닫은 것 (브라우저로 본 재생, 배포 build가 화면을 먼저 짓는 것, e2e container의 정리) | — | VERIFIED_DONE | — | — |
| BL-109 | P1 | Control Plane의 종료·log 수준·event stream의 열린 low와 test 공백 — cmd/controlplane, internal/controlplane, internal/events … | Medium | READY | P2 | 아니오 |
| BL-110 | P1 | CI에 job을 더하는 제안 둘: 브라우저 test를 WebKit·Firefox로 넓히기(지금은 Chromium 하나), 복구 훈련을 CI의 job으로 두기 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-111 | P1 | 접근성을 도구와 보조 기술로 확인하지 않았다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-112 | P1 | 없는 화면: tenant 만들기, 구성원 관리, 세션 만료 표시, 등록 명령의 gateway 주소 | Enhancement | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-113 | P1 | "나는 이 사람·tenant라고 알고 있다"를 요청에 싣는 보호는 복원에만 있다 | Medium | PARTIALLY_IMPLEMENTED | P2 | merge 때 |
| BL-114 | P1 | 화면(web)의 열린 low와 test 공백: test가 보지 않는 것, 시간에 기대는 e2e와 원인을 모르는 한 번의 실패, 계정이 하나뿐인 e2e, 꾸밈 없는 기본 오류 화면, `session_moved`의 … | Medium | READY | P2 | merge 때 |
| BL-115 | P1 | 화면 영역에서 뒤의 결정과 구현이 대체한 것 (runner·context 문서의 low, /settings/sync 명세와 결정 D20, git stderr의 log) | — | SUPERSEDED | — | — |
| BL-116 | P1 | UI 명세 가운데 P1이 만들지 않은 것: /overview·/workers의 빈 곳, 나머지 화면 열 개, 자연어 명령과 terminal attach | Enhancement | SCHEDULED | P2 | 아니오 |
| BL-117 | P1 | 검증 실패의 감사 기록을 찾는 읽기가 tenant의 감사 기록을 훑는다: (tenant_id, action, target) 색인이 없다 | Medium | SCHEDULED | P2 | merge 때 |
| BL-118 | P1 | 게시된 revision의 파일 목록 읽기가 모든 tenant의 Worker pack과 자리 넷을 나눠 쓰고 요청 수 제한이 없다(위협 모델의 열린 위험 58). 거부의 감사 기록은 공용 DB pool의 … | High | SCHEDULED | P2 | 아니오 |
| BL-119 | P1 | #24(P1-004E)가 감사 도구에서 NOT_VERIFIED로 남는다: #29가 대체했다는 기록 | — | DUPLICATE | — | — |
| BL-120 | P1 | P1-004F: Worker 등록의 자격 증명 정리와 동시성 — lock과 `--replace`의 보고는 main에 있고(ADR-031), 실패한 등록의 새 key·인증서의 보고, auto 보관의 keychain … | Medium | PARTIALLY_IMPLEMENTED | P2 | merge 때 |
| BL-121 | P1 | P1-004G: Worker CLI가 server가 쓴 글을 그대로 출력한다 — 여섯 절 모두 main에서 그대로다 | Medium | READY | P2 | merge 때 |
| BL-122 | P1 | P1-004H: 설정 저장소 복구 runbook — 세 절차와 그것을 실제로 치는 test가 main에 없다 | Medium | READY | P2 | 아니오 |
| BL-123 | P1 | 기록의 보존: P1-004B의 리뷰받은 head와 제안 task의 출처 commit이 원격에 없다(local branch에만 있다). 독립 리뷰 보고서 원문 가운데 저장소에 없는 것이 있다 | Medium | READY | P1 | 아니오 |
| BL-124 | P1 | 닫힌 PR #25의 처분 기록(replaced_by 30)이 main의 CLOSED_UNMERGED.json에 없다 | Low | READY | P1 | 아니오 |
| BL-125 | P1 | ADR-024 한계 가운데 그대로 받아들인 것 (한계 1–5, 7–9, 11, 13–16, 20과 결정 4) | — | ACCEPTED_LIMITATION | — | — |
| BL-126 | P1 | trace는 '등록 요청 → 그 Worker의 접속'만 잇는다: 실행·판단·평가 연결은 P3 (AT-024 PARTIAL) | Low | SCHEDULED | P3 | 아니오 |
| BL-127 | P1 | 보안 명세의 감사 항목 가운데 서명 export, 별도 append credential, 삭제·보존 규정이 없고 배정된 task도 없다 | Medium | NEEDS_APPROVAL | P5 | 결정 필요 |
| BL-128 | P1 | P1-006E: Compose 배포의 smoke를 Linux CI에서 돌린다 — main에서 이미 돈다 | — | VERIFIED_DONE | — | — |
| BL-129 | P1 | P1-006A: 적힌 꼴 reader가 렌더링 없이도 Compose가 거부하는 꼴 넷을 거부한다 | Low | READY | P2 | merge 때 |
| BL-130 | P1 | P1-006B: Compose 검사 suite의 시작과 남은 변형, f418d8e 리뷰의 열린 low, 증거와 재는 도구의 low | Low | READY | P2 | merge 때 |
| BL-131 | P1 | P1-006C: Docker Desktop에서 make test-compose가 /host_mnt 경로로 거짓 실패하는 원인 | Medium | READY | P2 | merge 때 |
| BL-132 | P1 | P1-006D: 재는 도구의 Docker 정리 — 결함이 있던 도구는 지워졌다. 남은 도구의 확인과 새 probe의 조건이 남았다 | Low | READY | P2 | 아니오 |
| BL-133 | P1 | P1-006이 main에 들어간 뒤의 기록 정리 — 열린 PR #37에 있다 | — | DUPLICATE | — | — |
| BL-134 | P1 | ADR-025의 받아들인 한계 (Compose 렌더링의 시간·출력에 한도가 없는 것 포함) | — | ACCEPTED_LIMITATION | — | — |
| BL-135 | P1 | 증거의 "돌리지 않은 것" 가운데 그 뒤에 돌린 것 (한계 8, Python 3.12, 다른 Compose version, CI) | — | VERIFIED_DONE | — | — |
| BL-136 | P1 | Compose 설치에서의 backup·복원 절차가 없고, 복구의 뒷부분(key 복구, lease·세션 조정, 서비스 재개)은 훈련한 적이 없다 (ADR-025 한계 5) | Medium | PARTIALLY_IMPLEMENTED | P2 | merge 때 |
| BL-137 | P1 | P1-006의 SBOM·scan 산출물이 EVOLUTION 명세의 요구를 채우는지의 확인 (P3-007, TG-10) | High | SCHEDULED | P3 | merge 때 |
| BL-138 | P1 | 공급망 검증의 범위 밖: container image의 OS package, Go toolchain·Node, 출시 서명, 도구 binary의 hash 고정 | Medium | SCHEDULED | P5 | 결정 필요 |
| BL-139 | P1 | P1-004I: 복구 절차와 훈련의 충실도 — 여덟 절 가운데 일곱이 main에서 그대로다 (M24, B-M6 포함) | Medium | READY | P2 | merge 때 |
| BL-140 | P1 | 복구 훈련의 열린 low와, 격리된 fixture로 지금 확인할 수 있는 미검증 열둘, 훈련이 통합 test package 안에 있어 부하가 큰 기계에서 10분 제한을 넘는 것 (P1-004C) | Medium | READY | P2 | 아니오 |
| BL-141 | P1 | P1-004J: backup inventory와 검사의 강화 — 다섯 절 가운데 넷이 main에서 그대로다 (B-M4, B-M5, B-L19와 internal/backup의 열린 low 포함) | Medium | READY | P2 | merge 때 |
| BL-142 | P1 | 검증 target과 script의 작은 결함 둘: `make restore-test`가 test를 하나도 돌리지 않아도 exit 0이다, `scripts/test-integration.sh`가 관리자 비밀번호를 … | Low | SCHEDULED | 관련 모듈 변경 시 | merge 때 |
| BL-143 | P1 | ADR-026의 받아들인 한계 (복원 cluster의 PostgreSQL이 minor까지 같아야 하는 것 포함) | — | ACCEPTED_LIMITATION | — | — |
| BL-144 | P1 | backup의 규모와 운영 수준: 큰 표의 inventory(약 3350만 행에서 실패할 것이다), 크기·시간·내구성의 미검증, RPO·RTO를 목표와 견준 적이 없다(backup의 주기가 없다), … | Medium | SCHEDULED | P7 | 아니오 |
| BL-145 | P1 | 실제 운영 cluster에서의 backup: 운영자 login의 비밀번호 보관·교체와 server log의 보존 기간이 정해지지 않았고, backup role의 신설과 실제 복구는 한 번도 하지 않았다(소유자가 … | Medium | NEEDS_APPROVAL | P5 | 결정 필요 |
| BL-146 | P1 | 미검증 목록의 'Linux와 CI에서 돌리지 않았다'는 지난 것이다 | — | VERIFIED_DONE | — | — |
| BL-147 | P1 | 옛 branch agent/P1-004C-1과 round 사이에 뺀 것들: main에 없는 것은 모두 대체되었다 | — | SUPERSEDED | — | — |
| BL-148 | P1 | AT-025의 남은 것: 파생 저장소의 리빌드 | Medium | SCHEDULED | P4 | 아니오 |
| BL-149 | P1 | backup 세트가 담는 것은 PostgreSQL과 Git뿐이다: 뒤 Phase의 저장소는 그때 넓힌다 | Medium | SCHEDULED | P3 | 아니오 |
| BL-150 | P1 | public 저장소에 self-hosted runner 등록 둘이 online으로 남아 있다: 지울지 위험을 받아들일지 소유자의 결정 (Codex CLI의 H1) | High | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-151 | P1 | OPS-007의 나머지(PR #37)가 열려 있고 main과 충돌한다: ADR-032가 main에 없는데 main이 그것을 가리키고, workflow 검사의 medium 넷(Codex M1–M4)과 M5의 수정이 … | High | PARTIALLY_IMPLEMENTED | P1 | merge 때 |
| BL-152 | P1 | PR #36이 독립 리뷰와 문서 없이 main에 들어간 것 (새 문맥 reviewer 1차 high) | — | DUPLICATE | — | — |
| BL-153 | P1 | P1-004C의 구현 provider가 main의 기록에 Claude Code로 적혀 있다 (Codex 2차 N2 medium) | Medium | READY | P1 | 아니오 |
| BL-154 | P1 | ADR-032의 한계 (받아들인 것: 문서는 PR #37의 branch에만 있다) | Low | BLOCKED | P1 | 아니오 |
| BL-155 | P1 | OPS-005: 쌓은 PR이 main이 아닌 branch로 merge되는 일의 재발 방지 — 감사 도구의 판정과 기록 꼴(ADR-029 결정 10)이 main에 없다 | Medium | PARTIALLY_IMPLEMENTED | P2 | merge 때 |
| BL-156 | P1 | 운영 기록의 남은 것: OPS-008이 IN_REVIEW·merged NO로 남아 있다, 첫 지시 §7의 문서 대조(TASK_CATALOG·TRACEABILITY·ROADMAP)가 끝나지 않았다, 지시 7·8의 한 … | Low | READY | P1 | 아니오 |
| BL-157 | P1 | 소유자 지시 원문 가운데 main에 없는 것: 6·7·8·10은 PR #37, 24·25와 승인 30–38의 기록은 P1 gate의 branch에만 있다 | Low | BLOCKED | P1 | 아니오 |
| BL-158 | P1 | validator가 task의 `delivery`를 검사하지 않는다: '따로 제안한다'고 적고 제안이 없다 | Medium | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-159 | P1 | ADR-029의 받아들인 한계와, OPS-006에서 Codex가 "미뤄도 된다"고 한 low(감사 도구와 그 test) | — | ACCEPTED_LIMITATION | — | — |
| BL-160 | P1 | 운영 task의 후속 가운데 main에서 끝난 것 여덟 (B11-M1, 쌓은 PR 셋의 정상화, PR #33의 low, C7, ADR-022 한계 2, #19→#20, OPS-006-next branch, PR … | — | VERIFIED_DONE | — | — |
| BL-161 | P1 | main에 GitHub의 보호 규칙이 없다: 켜는 것은 소유자의 결정 (ADR-018 한계 1, ADR-020 C5, ADR-029 한계 4) | High | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-162 | P1 | ADR-018의 받아들인 한계 2–6과, PR #18(운영 지침의 도입)이 독립 리뷰 없이 소유자의 merge로 들어간 것 | — | ACCEPTED_LIMITATION | — | — |
| BL-163 | P1 | ADR-020 C1(세 번째 provider)의 답이 ADR-020과 P2 prompt에 적혀 있지 않다: 지시 19 §9가 Antigravity CLI로 정했다 | Medium | SCHEDULED | P2 | merge 때 |
| BL-164 | P1 | ADR-020 C2: Orchestrator가 provider를 사람 없이 실행하는 길 (대화형만 / 공식 허용이 확인된 무인 surface / API key profile과 예산) | High | NEEDS_APPROVAL | P2 | 결정 필요 |
| BL-165 | P1 | 둘째 Mac에서 Claude Code를 `-p`로 실행한 것은 orchestrator의 해석이다: 소유자의 확인이 기록에 없다 | High | NEEDS_APPROVAL | P1 | 결정 필요 |
| BL-166 | P1 | ADR-020 C3·C6·C8: POL-027의 최초 도입 Phase(P5)와 자체 project 등록(P4-000)의 순서, "제한된 self-development"의 해석, 경미한 작업의 리뷰 | High | NEEDS_APPROVAL | P3 | 결정 필요 |
| BL-167 | P1 | ADR-020 C4: 승인된 대체 provider 표가 없다 — 초안은 P3-007, 승인은 소유자 | High | SCHEDULED | P3 | 결정 필요 |
| BL-168 | P1 | 개발 주체의 전환에서 뒤 Phase로 둔 것: provider adapter·orchestrator·대체 표·자체 project 등록(P2–P4), 전환 gate의 조건 열 개(TG-01–TG-10, 모두 … | High | SCHEDULED | P3 | merge 때 |
| BL-169 | P1 | ADR-020의 한계 (받아들인 것 2–4) | — | ACCEPTED_LIMITATION | — | — |
| BL-170 | P1 | ADR-022의 한계 여섯과 ADR-025 한계 1(NAS runner의 Compose plugin)은 CI가 hosted runner로 바뀌어 없어졌다 | — | SUPERSEDED | — | — |
| BL-171 | P1 | ADR-022의 한계 가운데 남는 것 (1·7·8) | — | ACCEPTED_LIMITATION | — | — |
| BL-172 | P1 | ADR-027의 한계 (받아들인 것 1–4) | — | ACCEPTED_LIMITATION | — | — |
| BL-173 | P1 | ADR-035의 한계 (받아들인 것 1–5) | — | ACCEPTED_LIMITATION | — | — |
| BL-174 | P1 | ADR-035를 PR #45에 처음 적용한 기록이 아직 없다 (지시 20의 8절) | — | VERIFIED_DONE | — | — |
| BL-175 | P1 | OPS-002 열린 low — 증거 문서의 누락 (고치지 않고 적어 둔 것) | — | ACCEPTED_LIMITATION | — | — |
| BL-176 | P0 | Phase prompt 여덟의 둘째 줄이 모두 "이전 phase gate 기록 확인(없음: P0)"이다 | Low | SCHEDULED | P2 | merge 때 |
| BL-177 | P1 | offline 뒤 재접속의 간격: 길을 다시 연 때부터 적용까지 36–42초가 걸린 시행이 있다 (P1-003E의 두 Mac 측정, 시나리오 9) | Low | SCHEDULED | P2 | 아니오 |
| BL-178 | P1 | 부하가 큰 장비에서 가벼운 확인(1초 간격)의 간격을 늘리는 것 — 리뷰의 제안이고 지금 규모의 측정에서는 문제가 없었다 | Low | SCHEDULED | 관련 모듈 변경 시 | 아니오 |
| BL-179 | P1 | 재시작 뒤의 되돌리기 실패는 원인이 무엇이든 `apply.not_undone`으로 이름한다 (P1-003E 11차 자체 점검 L3) | Low | SCHEDULED | 관련 모듈 변경 시 | 아니오 |
| BL-180 | P1 | Agent 점검·복구 절차와 agent가 만든 임시 실행 제한의 추적·해제(지시 11–18의 16절, 지시 24·25)가 공통 지침 문서에 없다 | Medium | READY | P1 | merge 때 |
| BL-181 | P1 | registry와 task 목록의 어긋남을 거부하는 검사(scripts/validate_bundle.py)가 main에 없다: 검증 script의 변경이라 OPS-009에서 빼 따로 승인을 기다린다 | Medium | NEEDS_APPROVAL | P1 | 결정 필요 |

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
3. **하나로 합쳤다.** 같은 일을 여러 영역이 낸 것을 합치고(항목 40개가 두 영역 이상에서 왔다), 받아들인 한계는 ADR마다 하나로, 작은 low는 module마다 묶었다. 영역 조사의 분류를 그대로 쓰지 않은 곳은 "판단이 갈린 것"에 적었다.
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
10. **push되지 않은 gate 작업의 증거.** gate 보고서 초안이 가리키는 증거와 승인 기록은 그 local branch에만 있어 초안의 글로만 읽었다. 초안이 바뀌면 그 항목들(BL-102, BL-101, BL-037)을 다시 본다.
11. **ADR 결정 본문 전부의 대조.** 한계와 미룬 것을 중심으로 대조했다. 결정 본문의 문장 하나하나가 지금 code와 같은지는 보지 않았다(PR #47이 찾은 것 같은 차이가 더 있을 수 있다).

## 이 뒤에 하는 일

- PR #45가 `main`에 들어온 뒤에 하기로 한 것(세 항목과 P1-003F·G·H를 잇는 것)은 2026-12-24에 했다(위 "증분 확인").
- P1 gate의 PR이 `main`에 들어오면: BL-157의 남은 부분(지시 24·25, 승인 30–38)과 BL-037, BL-156의 P1-003E 줄을 다시 본다.
- PR #37을 `main` 위로 옮길 때: P1-006E의 기록이 이 변경과 겹친다. `scripts/validate_bundle.py`는 registry의 검사를 제안하는 변경(BL-181)과 겹친다.
- 소유자가 BL-181를 승인하면: branch `agent/OPS-009-2`의 PR을 올려 독립 리뷰와 CI를 받는다.
- 그 뒤로는 전체를 다시 조사하지 않는다. ADR-036의 확인 시점마다 바뀐 것만 본다.
