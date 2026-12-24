# OPS-013: backlog registry에 할 변경의 목록

## 적용됨 (2026-12-24, task OPS-014)

- **이 목록은 registry(`context/BACKLOG.yaml`)에 반영되었고, 이제 지난 기록이다.** 아래의 글은 PR #52의 5차 독립 리뷰가 본 그대로 두었다(이 머리만 더했다). 항목의 지금 값은 registry에 있다: 이 목록과 registry가 다르면 registry가 맞다. 반영하며 항목마다 [ADR-036](../../../docs/adr/ADR-036.md)의 정의에 다시 대어 보았고, 이 목록의 제안과 다르게 적은 것과 그 까닭은 [OPS-014의 증거](../OPS-014/README.md)에 있다.
- 아래의 "N-번호"는 이 목록 안의 이름이었다. registry의 id와의 대응은 아래 표다. [task catalog](../../../docs/TASK_CATALOG.md), [차이 분석](../../../docs/architecture/COMMAND_CENTER_GAP.md), ADR-039에 남은 N-번호는 이 표로 읽는다(catalog와 차이 분석의 것을 id로 고치는 일은 BL-265).
- 5차 독립 리뷰의 low 셋을 이렇게 반영했다(그 reviewer의 확인은 없다). T1: N-18(BL-250)의 수용 기준 가운데 Windows의 CI에서 보는 부분을 BL-245의 답에 조건으로 걸었다(그 답 전에는 그 부분을 시작하지 않는다고 registry의 그 항목이 적는다). T2: 아래 머리의 "이 목록의 글이 그것과 다르면 그쪽이 맞다"는 이 목록이 원본보다 가볍게 적은 곳에 대한 문장으로 읽는다: 이 목록이 task catalog의 칸보다 일부러 엄하게 적은 줄(N-07, N-09, N-10, N-20, BL-225의 (가))은 registry가 그 엄한 쪽이나 그보다 무거운 쪽으로 적었다. T3: 아래 머리가 세 구분을 풀어 적은 글은 작성자의 말이고 정의가 아니다: 정의는 ADR-036 결정 6과 적용 세부 3이고 registry에는 그 정의로 적었다. 목록을 지난 기록으로 두었으므로 그 두 문장을 고쳐 쓰지 않고 여기에 읽는 법을 적었다.

| 이 목록의 이름 | registry의 항목 | 구분·상태 (반영한 때) | 비고 |
|---|---|---|---|
| N-01 | BL-235 | `merge`·SCHEDULED |  |
| N-02 | BL-236 | `decision`·NEEDS_APPROVAL |  |
| N-03 | BL-237 | `merge`·SCHEDULED |  |
| N-04, N-05 | — | — | 목록이 만들지 않은 번호다. N-04는 BL-049에 합쳤다(1절). N-05는 BL-090의 다시 연 줄(lock)과 BL-187에서 뗀 줄(파일 동일성)이 가졌고(1절·2절) 그 Windows의 몫은 지금 BL-035에 있다 |
| N-06 | BL-238 | `merge`·BLOCKED | P2-007과 P2-010이 기다리는 답(BL-236, BL-245) 뒤여서 BLOCKED |
| N-07 | BL-239 | `merge`·SCHEDULED |  |
| N-08 | BL-240 | `no`·SCHEDULED |  |
| N-09 | BL-241 | `no`·SCHEDULED | 실장비의 몫은 BL-264. ADR-032가 이미 적은 확인(Intel Mac의 label)을 빼고 남은 확인으로 좁혔다 |
| N-10 | BL-242 | `no`·SCHEDULED | 실장비의 몫은 BL-264 |
| N-11 | BL-243, BL-260 | `decision`·NEEDS_APPROVAL / `decision`·NEEDS_APPROVAL | (가)·(나)는 BL-243(P7), (다)는 BL-260(P2): BL-047(P2)이 (다)의 답을 기다리고 한 항목은 뒤 Phase의 항목을 기다릴 수 없다 |
| N-12 | BL-244 | `no`·SCHEDULED |  |
| N-13 | BL-245 | `decision`·NEEDS_APPROVAL |  |
| N-14 | BL-246 | `no`·SCHEDULED |  |
| N-15 | BL-247 | `no`·BLOCKED |  |
| N-16 | BL-248 | `no`·BLOCKED |  |
| N-17 | BL-249 | `decision`·NEEDS_APPROVAL |  |
| N-18 | BL-250 | `merge`·SCHEDULED | 수용 기준의 Windows CI 부분을 BL-245의 답에 조건으로 걸었다(5차 리뷰의 T1) |
| N-19 | BL-251 | `no`·SCHEDULED |  |
| N-20 | BL-252 | `decision`·NEEDS_APPROVAL |  |
| N-21 | BL-253 | `no`·SCHEDULED | target은 P7(끝나는 때), task마다의 몫은 P2부터 |
| N-22 | BL-254 | `decision`·NEEDS_APPROVAL |  |
| N-23 | BL-255 | `decision`·NEEDS_APPROVAL |  |
| N-24 | BL-256 | `decision`·NEEDS_APPROVAL |  |
| N-25 | BL-257 | `merge`·SCHEDULED |  |
| N-26 | BL-258 | `no`·SCHEDULED |  |
| N-27 | BL-259 | `decision`·NEEDS_APPROVAL |  |
| 1절 BL-225의 (가)와 BL-126의 P2의 몫 | BL-261 | `merge`·SCHEDULED | 한 항목으로 묶고 무거운 쪽(`merge`)으로 적었다: 목록은 (가)를 `없음`으로 제안했다 |
| 1절 BL-044의 (가) | BL-262 | `merge`·SCHEDULED |  |
| 1절 BL-050의 (가) | BL-263 | `merge`·SCHEDULED |  |
| (목록에 없다) 장비 대기: Intel Mac, Linux arm64, arm64의 Windows | BL-264 | `no`·BLOCKED | N-09·N-10과 BL-035의 실장비의 몫 |
| (목록에 없다) 문서의 N-번호를 registry의 id로 | BL-265 | `no`·SCHEDULED |  |
| (목록에 없다) 소유자 지시 11–18의 기록 | BL-266 | `decision`·NEEDS_APPROVAL |  |

1–3절이 든 기존 항목은 id가 그대로다: BL-035는 (가)가 그 항목에 남았고(`merge`, BLOCKED: BL-236과 BL-245의 답 뒤), (나)는 BL-247, (다)의 Intel Mac은 BL-241과 BL-264, 실제 Linux 기기는 BL-047이다. (가)의 범위에서 뺀 key와 state 파일을 지키는 방식은 BL-236이다.

- 이 파일은 **목록**이다. **registry(`context/BACKLOG.yaml`)는 2026-12-24부터 main에 있다**(OPS-009, PR #48의 squash merge `1053caa`. 항목 234). 이 목록을 쓸 때에는 main에 없었고(이 branch의 base는 main `cb37a8b`였다) OPS-009의 branch에만 있었다: 그래서 registry를 여기서 만들거나 고치지 않았다. **지금도 이 변경은 registry를 고치지 않는다**: 이 목록은 적용할 변경의 목록으로 남고, 적용은 이 변경이 main에 들어간 뒤의 따로 하는 변경이 ADR-036의 절차로 한다. main을 들인 뒤(merge `bcf9fd9`) 이 목록이 든 항목 54개를 main의 registry와 다시 견주었다: `14c2664`와 main 사이에 바뀐 항목은 BL-102의 note 하나이고 이 목록이 든 항목이 아니다. 아래 줄의 "OPS-009 branch"는 견준 때의 자리를 적은 기록이다.
- 견준 registry: OPS-009 branch의 commit `2f77ec3`의 `context/BACKLOG.yaml`(항목 233). 처음에는 `880a61b`(항목 229)와 견주었고, 1차 독립 리뷰 뒤에 `e6614b6`(항목 231)과, 이어서 `2f77ec3`과 다시 견주었다: 그 사이에 더해진 것은 BL-230–BL-233이고(이 목록이 바꿀 것이 없다: 3절), 이 목록이 든 항목의 제목·상태·우선순위·target·승인 구분은 바뀌지 않았다. `e6614b6`과 `2f77ec3` 사이에 이 목록이 든 항목 가운데 글이 바뀐 것은 BL-024(수용 기준에서 BL-220으로 옮긴 구절을 뺐다), BL-048(읽기의 문장 부호), BL-227(주가 더해졌다: 그때 이 목록이 적었던 "실제 CLI 검증 단계에만 선행한다"와 어긋나지 않는다고 보았으나 그 글은 BL-227의 둘째 꼴을 빠뜨린 것이었고 2차 리뷰 뒤에 3절의 줄을 두 꼴로 고쳤다), BL-230이다. 표 머리의 "880a61b의 상태"는 그 뒤에도 같다. 2차 독립 리뷰 뒤에 다시 보았을 때도 그 branch는 `2f77ec3`이었다: BL-227과 BL-076의 글(실제 Runtime 설정에 쓰는 검증의 선행)을 그 commit의 registry에서 직접 읽고 3절의 두 줄을 고쳤다. 3차 독립 리뷰 뒤(2026-12-24)에 그 branch는 `14c2664`였다(항목 234: BL-234가 더해졌다. ADR-038의 다음 수정 때 볼 것이고 이 목록이 바꿀 것이 없다). 이 목록이 든 항목 54개를 그 commit의 registry와 다시 견주었다: 없는 id가 없고, 제목·상태·우선순위·target·승인 구분이 바뀐 것이 없다. 글이 바뀐 것은 BL-076 하나다(활성화 조건의 "P2 진입 승인 뒤"가 ADR-038에 맞춰 "P2에 들어간 뒤의"로 고쳐지고 주가 더해졌다: 의존 — BL-227 전에는 소유자의 실제 Runtime 설정에 쓰는 검증을 시작하지 않는다 — 과 승인 구분 merge는 그대로다). 1절의 괄호 안 상태 열다섯과 3절의 승인 구분 스물둘도 그 registry와 같다. 그 뒤에 registry가 바뀌면 아래의 id와 상태를 다시 대어 본다.
- 근거: 소유자 지시 28 §6("BL-076, BL-077 등 기존 관련 Backlog와 연결하고 중복 Task를 생성하지 않는다.")과 §12("기존에 설계된 기능에 대해 새로운 중복 Task를 생성하지 않는다."), 지시 29 §5("중복 없이 재분류한다". BL-035의 Windows 작업을 P7에서 P2로 — 명시 승인. BL-047은 P2 유지. OS 종속성 항목의 재분류), 지시 30의 5·6(장비가 없어 못 하는 검증은 별도 backlog, BL-035와 BL-047은 구현과 실장비 검증을 가른다, 장비 대기는 gate를 막지 않는다). 결정은 [ADR-039](../../../docs/adr/ADR-039.md), [ADR-040](../../../docs/adr/ADR-040.md).
- 아래의 "승인"은 registry의 구분(없음 / merge 때 / 소유자 결정: registry의 `no` / `merge` / `decision`)이다. **구분의 뜻은 [ADR-036](../../../docs/adr/ADR-036.md) 결정 6과 적용 세부 3이 정한 것이고 이 목록이 다시 정하지 않는다.** `소유자 결정`은 일의 내용에 결정 6이 명시 승인으로 남긴 것(새 의존성, database migration, 보안·인증 정책의 변경, 기존 품질 gate의 변경 등)이나 소유자만 답할 수 있는 물음이 하나라도 든 것이고, 답 전에는 시작하지 않는다. `merge 때`는 내용이 이미 승인되어 있고 변경이 보호 경로에 닿을 뿐인 것이다. `없음`은 그 밖이다. 한 줄에 둘이 섞였으면 나누거나 무거운 쪽을 줄 전체에 적용한다. 승인이 필요한 부분이 정말 필요한지가 아직 정해지지 않았으면 그 부분을 줄의 범위에서 빼고, 필요하다고 나오면 `소유자 결정` 항목으로 따로 올린다: `merge 때`나 `없음`인 줄 안에서 하지 않는다. **task catalog의 "승인" 칸의 [merge]는 이것과 다른 것이다**: 그 task의 PR이 merge 때 명시 승인을 받아야 한다는 의무이고(AGENTS.md "조건을 채워도 명시 승인이 필요한 변경"), migration이나 새 의존성이 든 backlog 항목을 `merge 때`로 넣어 일정에 편입해도 된다는 허가가 아니다. 아래에서 catalog의 칸을 가리키는 말("그 PR은 merge 때 명시 승인도 받는다")은 PR의 의무를 적은 것이고, 줄의 구분은 그 줄이 따로 적는다. 이 목록의 제안 모두를 그 정의에 대어 본 표는 [`backlog_class_table.md`](backlog_class_table.md)다(4차 독립 리뷰 뒤).
- **조건의 원본은 이 목록이 아니다**: 기존 항목의 조건은 registry의 그 항목이고, task에 걸린 선행 조건과 승인은 [task catalog](../../../docs/TASK_CATALOG.md)의 그 task 줄과 [ADR-039](../../../docs/adr/ADR-039.md) "별도 승인으로 남는 것"·"선행 조건의 네 가지"다. 이 목록의 글이 그것과 다르면 그쪽이 맞다. **이 목록의 어느 줄도 별도 승인 대상을 승인된 것으로 만들지 않는다.** 소유자가 명시로 승인한 것은 BL-035의 Windows 작업을 P2로 옮기는 것 하나다(지시 29 §5).
- "장비 대기"는 **가지지 않은 장비**가 있어야 하는 검증만이다: 상태는 BLOCKED, 풀리는 조건은 "그 장비가 생길 때", Phase gate를 막지 않는다(ADR-040 결정 8). 항목마다 무엇이 없는지를 적는다. 없는 장비는 desktop이 있는 Linux 실장비, Linux arm64 실장비, Intel Mac, Windows amd64·arm64 장비다. **Linux amd64 장비는 "없다"고 적지 않는다**: ADR-022가 NAS를 Linux x64 장비로 기록한다(appliance OS, kernel 4.4, runner는 그 위의 container에서 돌았다). 그 장비가 세션 없는 Linux에서의 Worker 검증에 맞는지와 그것을 써도 되는지는 열려 있고 소유자의 결정이다(N-11의 (다)). **장비 대기가 아닌 것**: 가진 Mac이나 가진 VM(Mac의 Docker Desktop이 돌리는 Linux VM)으로 할 수 있는 검증, software를 설치하면 되는 검증(Podman), 장비는 있고 그것을 검증에 써도 되는지가 소유자의 결정인 검증(Synology NAS: 소유자 지시 26과 ADR-022가 그 장비를 기록한다. BL-184가 LAN listener에 대해 적은 것과 같은 꼴이다).
- 플랫폼 표에서 아직 보지 않은 검증마다 항목이 하나 있다: [차이 분석](../../../docs/architecture/COMMAND_CENTER_GAP.md) 4절 "남은 검증과 그 backlog 항목"이 그 대응이고 아래의 항목이 그 표의 것이다.

## 1. 나누거나 옮기는 항목

| 항목 (880a61b의 상태) | 변경 | 근거 |
|---|---|---|
| BL-035 Windows와 Intel에서의 실행 (NEEDS_APPROVAL, Enhancement, P7) | **셋으로 나눈다.** (가) Windows native Worker의 **구현**: P2, High, task P2-007 — member `windows-worker`, `p1001d-missing-tests / Windows LockFileEx와 경로 철자`, `unverified-config-misc / Windows`, `p1-004b-unverified … (Windows의 몫)`. 풀리는 조건 "Windows를 지원 대상으로 내세우기로 할 때"는 지시 29로 찼다. (나) Windows **실장비** 검증: 장비 대기(새 항목 N-15). (다) member `platform-conformance`의 Intel Mac과 실제 Linux 기기: Intel은 새 항목 N-09, Linux 기기는 BL-047이 이미 가졌다(겹치는 부분을 BL-047로 모은다). **구분**: (가)는 `merge 때`다 — 내용은 소유자가 이름한 일이고(지시 29 §5) 변경이 Windows의 인증서·비밀 처리의 code에 닿는다. (가)의 범위에 들지 않는 것: key와 state 파일을 지키는 방식(N-02), service(BL-049), terminal의 library(N-27), 저장된 revision의 내용을 바꾸는 줄 끝 정책(N-06이 범위에서 뺀 부분), Windows의 CI job을 만드는 것(N-13). 모두 `소유자 결정`의 것이고 그 답 전에는 그 부분을 시작하지 않는다(N-02의 답은 P2-007의 설계 선행이다: task catalog의 그 줄의 "의존"). (나)는 N-15, (다)는 N-09와 BL-047의 구분을 따른다 | 지시 29 §5(명시 승인), 지시 30의 6 |
| BL-047 Linux 실제 기기에서의 Worker smoke (BLOCKED, Medium, P2) | target은 P2 그대로. **구현과 실장비 검증을 가른다**: Linux Worker binary를 hosted runner에서 실제로 돌리는 test(등록·접속·설정 적용)는 P2-006·P2-009의 수용 기준으로 옮기고(CI_VERIFIED), 이 항목에는 실제 기기(desktop의 Secret Service, 세션 없는 Linux의 0600 보관)만 남긴다. 그 둘은 구분이 다르다. desktop의 Secret Service는 장비 대기다(desktop이 있는 Linux 실장비가 없다): gate를 막지 않는다. 세션 없는 Linux의 부분(0600 보관, 등록, 접속, 설정 적용)은 Linux amd64 장비로 NAS가 기록되어 있어서 장비 대기로 적지 않는다: 그 장비가 맞는지와 써도 되는지가 소유자의 결정이고(N-11의 (다)), 답이 "쓰지 않는다"이거나 맞지 않으면 그때 장비 대기가 된다. 실장비 앞에 가진 VM에서의 단계를 둔다(N-19). member `p1-gate-linux-real-device-smoke`(P1에서 할지의 물음)는 지시 30의 6·9항을 그렇게 읽을 수 있다는 것만 적는다: 소유자의 답으로 적지 않는다(아래 BL-211). **구분**은 `없음` 그대로이되 그 `없음`은 NAS에서 하는 부분을 덮지 않는다: 그 부분은 N-11의 (다)(`소유자 결정`)에 묶고 그 답 전에는 시작하지 않는다 | 지시 29 §5, 지시 30의 3·6 |
| BL-045 실제 OS 보관소에서의 Worker key (NEEDS_APPROVAL, Medium, P2) | 셋으로 읽는다. macOS Keychain: 장비가 있다(Machine A·B). 장비 대기가 아니고 P2-006의 검증에 넣는다(소유자의 장비에서 Keychain을 쓰는 것이어서 지금의 구분 "소유자 결정"은 그대로). Linux Secret Service: 장비 대기(BL-047과 같은 장비). **Windows Credential Manager를 더한다**: P2-007, 승인 구분은 ADR-039 "별도 승인으로 남는 것" 10에 딸린다 | 지시 29 §2(Credential Storage), 지시 30의 5 |
| BL-049 Worker의 OS service 등록 (NEEDS_APPROVAL, Medium, P2) | 범위에 **Windows service**와 service 제어에 따른 graceful shutdown을 더한다(지금은 launchd·systemd만). task: P2-006(launchd·systemd), P2-007(Windows). 승인 구분은 그대로(소유자 결정: 할지와 범위). **Windows service를 위한 새 항목은 만들지 않는다**(처음의 N-04는 이 줄과 겹쳐서 뺐다) | 지시 29 §2(Background Service) |
| BL-060 Worker key 처리의 제안 둘 (NEEDS_APPROVAL, Medium, P2) | member `p1001d-prop-openat`(directory의 handle에서 상대 경로로 열기)는 Unix의 방법이다. OS Adapter의 "파일 경로 및 파일 권한" interface를 정할 때(P2-001) Windows의 대응과 함께 다시 본다. 승인 구분은 그대로(소유자 결정) | ADR-040 결정 2 |
| BL-098 member `windows-stat` (NEEDS_APPROVAL, Low, P1) | 이 한 줄을 묶음에서 떼어 P2-007로 옮긴다: "Windows는 지원 대상이 아니다"가 받아들임의 전제였고 그 전제가 바뀌었다. 나머지 셋은 그대로. 떼어 낸 줄의 구분은 BL-035의 (가)를 따른다(`merge 때`). 고치지 않고 한계로 두려면 소유자의 답이 있어야 한다는 것은 그대로다 | 지시 29 §1 |
| BL-187 member `adr-034-accepted-limits / 1` (NEEDS_APPROVAL, Low, P1) | Windows에서의 파일 동일성 부분을 떼어 P2-007로 옮긴다(ADR-034 한계 1에 주를 달았다). macOS·Linux 밖의 다른 Unix에 대한 부분과 나머지 member는 그대로. 떼어 낸 부분의 구분은 BL-035의 (가)를 따른다(`merge 때`). 고치지 않고 한계로 두려면 소유자의 답이 있어야 한다는 것은 그대로다 | 지시 29 §2(파일 변경 감지) |
| BL-116 P2의 화면 /providers, /integrations (SCHEDULED, Enhancement, P2) | task를 적는다: `/providers`는 P2-014, `/integrations`는 P2-015. **`/sessions`(새 route)를 더한다**: P2-014. 더하는 것은 화면이고 구분은 `없음` 그대로다: 그 화면이 읽는 API, table, 권한은 P2-012의 것이고 이 항목의 범위가 아니다 | 지시 28 §9 |
| BL-224 P2 뒤의 화면 (SCHEDULED, Enhancement, P7) | member마다 task와 Phase를 적는다. `/workers capability`, `/workers update/drain`의 drain, `/overview costs`의 값 구분 표시: P2-014(P2). `/agents`, `/projects/:id/tasks, /runs/:id, /resources`, `/security`, `/overview workflow·alerts`, `project switcher`: P3-008(P3). `/runs/:id`의 최소(한 run의 상태와 event)는 P2-014로 앞당긴다. `PTY attach`: P2-005. `/knowledge`: P4, `/evaluation, /evolution`: P6 그대로. `두 번째 언어, 다크 모드`: 그대로. 구분은 `없음` 그대로다(화면). 그 `없음`이 덮지 않는 것: `PTY attach`의 화면은 BL-024의 답 전에는 시작하지 않고(registry의 의존 그대로) 브라우저의 terminal 화면 library는 N-27(`소유자 결정`: 새 의존성)의 것이다. `/security`가 감사를 읽는 길은 BL-059(`소유자 결정`)다. 화면이 읽는 API, table, 권한은 그 task의 다른 줄의 것이고 이 항목의 범위가 아니다 | 지시 28 §9·§11 |
| BL-225 관측 명세의 metric과 OTel exporter·collector (NEEDS_APPROVAL, Low, P6) | 둘로 나눈다. (가) run의 식별자 상관관계와 값 구분, label의 규칙, 수집이 멈춰도 실행이 계속되는 것: P2-013(P2), 새 의존성 없이 하는 범위는 승인 "없음". 계약 검사를 바꿔야 한다고 나오면(ADR-039 "별도 승인으로 남는 것" 5) 그 부분은 (가)의 범위가 아니다: 품질 gate의 변경이어서 `소유자 결정` 항목으로 따로 올린다. (나) exporter·receiver·collector·dashboard: **승인 구분은 "소유자 결정" 그대로**이고 target만 "P2에서 묻는다"로 당긴다(ADR-039 "별도 승인으로 남는 것" 1). 규모와 독립된 Observability 화면은 P6-004 그대로 | 지시 28 §7("P2 Runtime 실행 시점부터"), §12 |
| BL-126 trace는 등록에서 접속까지만 잇는다 (SCHEDULED, Low, P3) | 둘로 나눈다: provider run까지 잇는 것은 P2-013(P2), DAG·판단·평가까지는 P3 그대로. 구분은 둘 다 `merge 때` 그대로다. exporter를 들이는 것은 어느 쪽의 범위도 아니다(BL-225의 (나)) | 지시 28 §7 |
| BL-044 P3가 일을 내려보내기 직전에 인증서를 다시 확인한다 (SCHEDULED, High, P3. ADR-013 한계 3) | **둘로 나눈다.** (가) 이름으로 지정한 Worker 위의 단일 run을 보내기 직전의 확인: **P2로 옮긴다**(High 그대로). task는 P2-001(계약)과 P2-012(구현), 수용 기준은 AT-CC-10(stream이 열린 Worker의 인증서를 폐기한 직후, 다음 heartbeat 전의 시작 요청이 보내지지 않고 그 이유가 기록된다). 풀리는 조건 "gateway가 Assignment·Cancel을 보내는 길을 만드는 P3 task"에 "P2가 run을 보내는 길을 만드는 task(P2-012)"를 더한다. (나) P3의 배정 message(`Assignment`·`Cancel`)에 대한 같은 확인: P3 그대로(P3-003). 승인 구분은 그대로(merge 때: 인증). (가)의 "그 이유가 기록된다"는 지금 있는 기록의 길로 한다: 그 기록이 인증서 거절의 감사 기록, 새 table, 새 읽는 길을 요구한다고 나오면 그 부분은 (가)의 범위가 아니고 BL-059(`소유자 결정`)의 것이다(task catalog P2-012 줄의 [결정]) | ADR-039 결정 3(실행이 P2로 오면 그 통제도 함께 온다). 통제를 앞당기는 것이고 새로 허용하는 것이 없다 |
| BL-050 "약함"으로 보고한 Worker에 높은 위험의 일을 주지 않는 것 (SCHEDULED, Medium, P3. ADR-013 결정 6) | **둘로 나눈다.** (가) 이름으로 지정한 Worker 위의 단일 run: **P2로 옮긴다.** key 보호가 약하거나 확인되지 않은(보고가 없는) Worker에는 높은 위험의 run과 위험 등급이 정해지지 않은 run을 보내지 않는다. task는 P2-001(위험 등급과 key 보호의 계약)과 P2-012(구현), 수용 기준은 AT-CC-11. 우선순위는 High로 올린다(P2 gate의 실제 run이 이것을 지난다). (나) routing이 후보에서 약한 Worker를 거르는 것: P3 그대로(P3-002). 승인 구분: (가)는 `merge 때`로 올린다(위험 등급과 key 보호의 계약이 인증·권한의 계약이다: task catalog P2-001 줄). (나)도 `merge 때`로 올릴 것을 제안한다(고치기 전의 이 줄이 두 부분을 가르지 않고 "권한에 닿아 merge 때"라고 적었다: 가볍게 하지 않는다. registry의 지금 값은 `없음`이고, 올릴지는 목록을 반영하는 변경이 그 항목의 `protected_reading`과 함께 본다). 위험 등급을 run의 기록에 두는 table은 P2-012의 것이고 이 항목의 범위가 아니다 | ADR-039 결정 3, Worker 명세 "약한 격리 환경에 높은 위험 task 배치 금지" |
| BL-071 두 PC의 도구가 같은 파일을 번갈아 고쳐 쓰면 끝없이 게시된다 (SCHEDULED, High, P2. ADR-016 한계 16, ADR-034 한계 9) | 내용과 구분은 그대로. `related_task`를 채운다: adapter가 동기화 directory에 쓰기 시작하는 task — P2-015와 P2-002–P2-004의 그 부분 — 의 선행이다(풀리는 조건 "P2 adapter가 sync directory에 쓰기 시작하기 전" 그대로) | 지시 28 §6, POL-008 |
| BL-131 Docker Desktop에서의 test-compose 거짓 실패 (SCHEDULED, Medium, P2) | 변경 없음. 플랫폼 표의 "Control Plane: macOS arm64의 Docker Desktop" 줄의 알려진 한계로 건다 | ADR-040 결정 7 |

## 2. 받아들인 한계의 줄 가운데 전제가 바뀐 것

받아들인 까닭이 "Windows는 지원 대상이 아니다"였던 줄이다. 줄마다 따로 판정했다. "다시 연다"는 그 줄을 묶음에서 떼어 P2-007의 일로 옮긴다는 뜻이고, 한계의 글(ADR)은 고치지 않고 날짜가 있는 주를 달았다. 다시 연 줄의 구분은 1절의 BL-035의 (가)를 따른다(`merge 때`). Windows의 CI에서 돌리는 것은 N-13의 Windows job이 생긴 뒤이고, 그 job을 만드는 것은 이 줄들의 범위가 아니다.

| 줄 | 판정 | 까닭 |
|---|---|---|
| BL-038 member 18 (ADR-011 한계 18: Windows의 CA 파일 권한) | **P2-007로 옮기지 않는다.** 이 줄의 대상은 Control Plane의 CA 파일이고 P2-007은 그것을 정하지 않는다(ADR-011 한계 18의 주, task catalog P2-007). 줄을 둘로 읽는다. (가) Control Plane의 CA 파일을 Windows에서 지키는 방식: Windows native에서 도는 Control Plane이 범위에 드는지의 결정(ADR-040 한계 9, 소유자)에 딸린 조건부 항목이다. 그 결정이 "범위에 든다"일 때 열리고 그때 task를 정한다. 그 전에는 받아들인 한계로 남고 어느 task의 일도 아니다. (나) Worker의 key와 state 파일을 Windows에서 지키는 것: 이 줄의 것이 아니고 N-02가 가졌다(P2-007, ADR-039 목록 10). 위 "다시 연다"의 뜻(P2-007로 옮긴다)은 이 줄에 해당하지 않는다. (가)가 열릴 때의 구분은 `소유자 결정`이다(인증서·비밀 처리의 방식: N-02와 같은 꼴) | 전제(Windows는 대상이 아니다)는 바뀌었으나 Control Plane의 범위가 열려 있다 |
| BL-039 member 22 (ADR-013 한계 22: 권한 검사는 마지막 경로 요소만, hard link 없는 file system) | 그대로 받아들인 한계다. Windows에 한한 줄이 아니다. P2-007이 Windows의 권한 모델을 정할 때 같은 물음을 다시 본다는 것만 적는다 | 전제가 Windows가 아니다 |
| BL-067 member 한계 12 (ADR-031 한계 12: lock은 advisory, Windows는 vet만) | "Windows는 vet만" 부분을 다시 연다 → P2-007(실제 실행). advisory lock과 멈춘 key store 호출 부분은 그대로 | 일부만 전제가 바뀌었다 |
| BL-090 member `p1-003b-open-lows-configsync / 1차 #9` (unix가 아닌 OS에는 lock이 없다. Windows는 지원 대상이 아니다) | 다시 연다 → P2-007. 수용 기준: 한 state directory에 Worker process 둘이 붙지 못한다는 test가 Windows의 CI에서 지난다. **이 일을 위한 새 항목은 만들지 않는다**(처음의 N-05는 이 줄과 1절의 BL-187 줄에 겹쳐서 뺐다) | 전제가 바뀌었다 |
| BL-094 member 15 본문 (ADR-016 한계 15: 대소문자를 구분하지 않는 file system) | 그대로 받아들인 한계이되 요구사항 XP-04에 건다: macOS에서 이미 있는 한계이고 Windows에서 같다. P2-009가 그 동작을 test로 고정한다 | 전제가 Windows가 아니다 |
| BL-096 member 7 (ADR-028 한계 7: Windows에서는 돌려 보지 않았다) | 다시 연다 → P2-007(실행), P2-010(CI) | 전제가 바뀌었다 |

## 3. 새 task가 가져가는 기존 항목 (새 항목을 만들지 않는다)

중복을 피하려고 적는다. 아래 항목은 내용과 승인 구분이 그대로이고 `related_task`만 채운다.

| 항목 | task | 비고 |
|---|---|---|
| BL-192 provider adapter와 실제 provider 호출 | P2-001–P2-005 | 그대로. P2-006–P2-016이 더해졌다는 것을 적는다 |
| BL-163 ADR-020 C1의 답 | P2-004의 선행(P2-001에는 세 번째 provider의 snapshot 부분에만) | 그대로 |
| BL-019 Antigravity CLI의 공식 문서 검증 | P2-004의 선행(P2-001에는 세 번째 provider의 snapshot 부분에만: BL-163과 같다) | 그대로 |
| BL-017 P2 진입 때의 의존성·공식 문서 재검증 | P2-001의 설계 선행 | 그대로(소유자 결정). provider의 공식 surface(세션 목록, 인증 상태, 구조화된 event, 사용량, telemetry) 확인을 그 범위에 적는다 |
| BL-020 상용 CLI의 실제 smoke | P2-002–P2-004, P2-008이 푸는 항목이다(그 task들의 선행 조건이 아니다) | 그대로. 지시 28 §10의 열두 단계가 그 smoke의 내용이다 |
| BL-227 실제 provider를 부르기 전의 소유자의 인증과 승인: 실제 CLI의 smoke와 소유자의 실제 Runtime 설정에 쓰는 검증 | 두 꼴이고 둘 다 이 항목이다(registry의 제목과 수용 기준 그대로). (ㄱ) 실제 provider 호출과 실제 로그인: P2-002–P2-005, P2-008, P2-011의 **실제 CLI 검증 단계**에 선행한다(P3-006의 실제 provider 실행에도 같다: task catalog의 "승인" 칸에 [허락] 7이 적힌 줄이 그 목록이다). (ㄴ) 소유자의 실제 Runtime 설정에 쓰는 검증(어느 directory, 되돌리는 방법이 정해진 뒤): **P2-015**의 그 검증 단계와, 그런 쓰기가 있는 다른 task의 그 단계에 선행한다. fake fixture로 하는 구현, P2-001의 계약, 임시 directory에서의 변환과 그 test에는 선행하지 않는다 | 그대로(소유자 결정). ADR-039 "별도 승인으로 남는 것" 7의 두 꼴 |
| BL-164 ADR-020 C2 | 어느 task의 선행 조건도 아니다: P2-002·P2-003의 provider 검증 결과가 나온 뒤 소유자가 provider마다 정한다(그 task들의 산출물이 근거다). 사람 없는 실행과 사람 없는 입력의 surface를 켜는 것에만 선행하고, 그 전에는 DISABLED_BY_POLICY다 | 그대로(소유자 결정). 같은 목록 11 |
| BL-024 WS terminal 계약 | P2-005 | 그대로(소유자 결정). ADR-039 "별도 승인으로 남는 것" 2 |
| BL-076 실제 Runtime 설정으로의 변환 | P2-015가 푸는 항목이다. registry의 의존 그대로다: **BL-227 전에는 소유자의 실제 Runtime 설정에 쓰는 검증을 시작하지 않는다.** 임시 directory에서의 변환과 그 test는 그 전에 한다 | 그대로: merge 때 명시 승인(두 scope의 우선순위와 숨김 이름의 대응을 ADR에 적는다, provider의 설정 directory에 함께 있는 로그인 정보를 읽거나 옮기지 않는다는 경계). 실제 설정에 쓰는 검증의 허락은 BL-227 |
| BL-077 승인된 실행 파일의 동기화 | P2-015가 목록만 보인다. 승인 절차는 P2-005가 만든다: 이 항목은 그 절차에 기대는 **배포**의 결정이고 P2-005·P2-015의 선행 조건이 아니다 | 그대로(소유자 결정). Hook의 배포가 여기에 딸린다. 같은 목록 8 |
| BL-036 sandbox·egress allowlist·redaction을 만드는 task가 없다 | P2 계획 | 그대로. 새 task 열한 개에도 그 통제를 만드는 task는 없다: 이 항목이 계속 연다 |
| BL-110 브라우저 test의 범위, 복구 훈련의 job | P2-010, P2-014 | 그대로(소유자 결정) |
| BL-111 접근성 | P2-014, P3-008 | 그대로 |
| BL-112 없는 화면(tenant, 구성원) | P7-001의 Administration의 설계 선행(소유자의 결정 전에는 만들지 않는다). P2-014의 범위가 아니다. **맞춰야 하는 것**: registry는 이 항목의 목표 Phase를 P2로 적고 열리는 조건을 "사용자가 범위와 Phase를 정한 뒤"로 적는다. 이 목록은 그 일을 P7-001에 이었다. 목록을 반영할 때 둘을 맞춘다: 소유자가 범위와 Phase를 정하면 그 답대로 하고, 그 전에는 registry의 P2를 고치지 않고 "P2-014는 이 화면을 만들지 않는다"는 것만 적는다 | 그대로(소유자 결정) |
| BL-022 조직 계층 | P7-001의 설계 선행 | 그대로(소유자 결정) |
| BL-059 ADR-031의 제안 다섯(인증서 거절의 감사 기록, 감사 행과 인증서 행을 읽는 길 등) | P2-012(보내지 않은 것의 기록이 그 기록이나 읽는 길을 요구할 때)와 P3-008(감사를 읽는 화면)의 그 부분의 설계 선행 | 그대로(소유자 결정) |
| BL-184 소유자의 장비에서 LAN listener를 여는 검증 | 변경 없음 | 그대로(소유자 결정). N-11의 NAS 부분이 같은 꼴의 물음이다: 따로 묻는다 |
| BL-230, BL-231, BL-232, BL-233 (`880a61b` 뒤에 더해진 넷) | 변경 없음 | 이 목록이 다루는 일과 겹치지 않는다(BL-231의 요청 수 제한은 P2-012의 새 REST에도 같은 물음이 될 수 있다는 것만 적는다. BL-232는 P1-006의 증거 입력, BL-233은 registry의 수용 기준이 모이는 자리의 일이다) |
| BL-061 P3의 Assign·Cancel 전의 것 | P3-003 | 그대로. P2의 단일 run message는 초안 `Assignment`·`Cancel`을 쓰지 않으므로 이 항목을 P2로 당기지 않는다 |
| BL-103, BL-190 승인·중단 UI와 승인의 분리 | P3-008 | 그대로 |
| BL-051 protocol version의 범위 협상 | 변경 없음 | P2의 message 추가는 additive여서 version을 올리지 않는다. 올리게 되면 이 항목이 그때 열린다. **Worker 업데이트와 rollback은 이 항목의 일이 아니다**: 그 일을 가진 기존 항목이 없어서 N-18로 더한다 |
| BL-014 AT-028의 남은 것 | 변경 없음 | OS Adapter의 계약 구현(P2-006)이 AT-028의 증거에 더해진다는 것만 적는다 |
| BL-144 backup의 규모 | 변경 없음 | 플랫폼과 무관하다 |
| BL-200 ADR-032에서 agent가 정한 것 | P2-010이 CI를 바꿀 때 함께 본다 | 그대로(소유자 결정) |
| BL-213 registry의 related_requirements | P5-005의 선행 | 그대로 |
| BL-010 evals/CASES.json의 remaining | 변경 없음 | AT-CC·AT-XP·AT-PV는 CASES.json에 넣지 않았다(검증 script가 30개로 고정한다) |
| BL-211 member 2 (D2: Linux·Windows Worker의 실제 기기 smoke 없음을 받아들이는가) | **작성 agent의 읽기를 적는다(소유자의 답이 아니다)**: 지시 30의 6항("실장비 미보유에 따른 검증 대기는 Phase Gate의 필수 차단 조건으로 편입하지 않는다.")과 9항은 Phase를 가리지 않는 문장이어서 D2에도 같은 답이 된다고 읽을 수 있다. 1항은 "P2 → P3 및 이후 Phase 전환"을 말하므로 P1의 물음에 대한 답이라고 적지 않는다. P1 gate 보고서가 이 읽기를 소유자에게 확인한다. P1 gate 보고서의 D2 줄은 P1-GATE task의 것이어서 여기서 고치지 않았다 | 지시 30의 6·9 |

## 4. 새 항목 (기존 항목에 같은 것이 없다)

id는 registry에 넣을 때 그 규칙으로 받는다. 아래의 N-번호는 이 목록 안의 이름이다.

| N | 제목 | 우선순위 | target | 승인 | task | 수용 기준 |
|---|---|---|---|---|---|---|
| N-01 | OS에 기대는 code의 경계가 없다: process·경로·권한·환경·service를 다루는 code가 package마다 흩어져 있고 공통 interface가 없다 | High | P2 | `merge 때`(`keyfile` 등 비밀 처리에 닿는다). 내용은 소유자가 이름한 일이다(지시 29 §3: OS Adapter와 AI Provider Adapter의 분리). **범위에 들지 않는 것**: 표준 library로 안 되는 library(새 의존성), 등록 때의 값을 넘는 자원 값(ADR-039 "별도 승인으로 남는 것" 3), service(BL-049), workflow·검증 script·Makefile에 필수 검사를 새로 더하는 것(품질 gate의 변경). 그런 것이 필요하다고 나오면 `소유자 결정` 항목으로 따로 올리고 이 항목 안에서 하지 않는다 | P2-001, P2-006 | Worker 명세의 열다섯 기능에 interface가 있고, provider adapter의 package에 OS 갈래가 없다는 검사가 CI에 있다(지금의 `make check`가 돌리는 test로 만든다) |
| N-02 | Windows에서 key와 state 파일을 지키는 방식이 없다(지금의 검사는 POSIX 권한 bit다) | High | P2 | 소유자 결정(인증서·비밀 처리. ADR-039 "별도 승인으로 남는 것" 10) | P2-007 | 승인된 방식으로 "소유자만 읽고 쓴다"가 Windows에서 확인되고 어기면 거절된다. hosted runner의 test |
| N-03 | process tree의 종료가 없다: Windows의 job object도 Unix의 process group도 지금 code에 없다. **terminal은 이 항목에서 뺐다: N-27**(4차 독립 리뷰 뒤에 둘로 나눴다) | High | P2 | `merge 때`. 범위는 표준 library로 하는 process tree의 종료까지다. task catalog의 P2-006·P2-007 줄은 process tree에 따로 결정을 걸지 않는다. `merge 때`로 두는 까닭: 그 구현은 OS Adapter의 변경이고 `keyfile`·`KeyStore`와 Windows의 인증서·비밀 처리와 같은 변경으로 간다(그 task들의 PR은 merge 때 명시 승인을 받는다). 경계가 애매해서 무거운 쪽으로 적는다(ADR-036 적용 세부 3의 끝 문장). **범위에 들지 않는 것**: terminal과 그 library(N-27: 새 의존성이어서 `소유자 결정`), Windows의 CI job을 만드는 것(N-13). 표준 library로 안 되는 library가 필요하다고 나오면(지금 `go.mod`에 간접 의존으로만 있는 module을 직접 쓰는 것도 같다) 그 부분도 범위가 아니다: `소유자 결정` 항목으로 따로 올리고 이 항목 안에서 하지 않는다 | P2-006, P2-007 | 취소하면 자식 process까지 끝난다는 test가 세 OS의 CI에서 지난다(Windows는 N-13의 job이 생긴 뒤) |
| N-04 | (만들지 않는다. BL-049에 합쳤다: 1절) | — | — | — | — | — |
| N-05 | (만들지 않는다. lock은 BL-090의 다시 연 member, 파일 동일성은 BL-187의 뗀 member가 가졌다: 1절·2절) | — | — | — | — | — |
| N-06 | OS가 섞였을 때의 줄 끝 정책이 없다(지금은 받은 그대로 저장한다) | Medium | P2 | `merge 때`: 정한 정책을 설정 동기화의 승인된 ADR(ADR-014–017)의 글에 적거나 거기에 더한다(BL-076과 같은 꼴). 범위는 저장된 revision의 내용을 바꾸지 않는 정책까지다(견줄 때와 적용할 때의 처리). **저장된 revision의 내용을 바꾸는 정책이 필요하다고 나오면 그 부분은 이 항목의 범위가 아니다**: `소유자 결정` 항목으로 따로 올리고 이 항목 안에서 하지 않는다. workflow나 검증 script를 바꾸는 것도 범위가 아니다(N-13) | P2-007, P2-009 | 줄 끝만 다른 같은 내용이 충돌이 되지 않는다(정한 정책대로)는 test |
| N-07 | 공통 설정과 OS별 설정을 가르는 장치가 없다 | Medium | P2 | `merge 때`(가르는 장치를 설정 동기화의 승인된 ADR의 글에 적거나 더하는 변경이 될 수 있다: 애매해서 무거운 쪽으로 적는다). 범위는 **새 table 없이** 하는 것까지다: OS 조건을 지금의 revision과 항목의 표현 안에 둔다. **새 table(migration)이 필요한지는 아직 정해지지 않았고 이 항목의 범위가 아니다**: P2-015의 설계에서 필요하다고 나오면 `소유자 결정` 항목으로 따로 올리고(migration은 `decision`이다: ADR-036 적용 세부 3) 그 답 전에는 그 부분을 시작하지 않는다. task catalog P2-015 줄의 "[merge] 4(새 table이 있으면)"는 그 PR의 의무이고 이 항목의 구분이 아니다(머리의 글) | P2-015 | OS 조건이 있는 항목이 맞는 OS의 Worker에만 적용되고, 건너뛴 것이 보고된다 |
| N-08 | WSL2를 Linux와 가르는 보고와 검증이 없다 | Low | P2 | 없음 | P2-008 | Worker의 보고가 WSL2를 가른다. 실제 WSL2에서의 실행은 장비 대기(Windows 장비가 없다: N-15) |
| N-09 | macOS amd64(Intel)와 Linux arm64는 Go binary의 cross build만 확인했다. console의 세 칸(web build, 내장, 브라우저)은 macOS amd64에서 어느 것도, Linux arm64에서는 내장만 VM에서 보았다 | Low | P2 | `없음`. 범위는 확인과 기록까지다: hosted runner에 그 label이 있는지와 그 비용을 공식 문서로 확인하고 플랫폼 표의 칸을 적는다. **그 label로 job을 더하는 것은 이 항목의 범위가 아니다**: 비용(ADR-039 "별도 승인으로 남는 것" 9: 추가 과금)과 workflow에 필수 검사를 더하는 것(품질 gate의 변경)이 들어서 N-13(`소유자 결정`)에 넣어 한 번에 묻는다. 그 답 뒤에 workflow를 바꾸는 PR은 merge 때 명시 승인도 받는다(gate 파일: task catalog의 P2-010 줄) | P2-010 | P2-010이 label이 있는지 확인한다. 있으면 N-13의 답 뒤에 CI_VERIFIED까지 간다. 없거나 답이 없으면 그 칸이 가진 상태(BUILD_VERIFIED, VM_VERIFIED, console은 NOT_VERIFIED)를 그대로 두고, 실장비는 장비 대기다(Intel Mac과 Linux arm64 실장비가 없다) |
| N-10 | Windows arm64는 cross build만 확인했다 | Low | P2 | N-09와 같다(`없음`: 확인과 기록까지. job을 더하는 것은 N-13) | P2-007, P2-010 | BUILD_VERIFIED가 P2의 완료 조건이다. P2-010이 label이 있는지 확인한다: 있으면 N-13의 답 뒤에 CI_VERIFIED까지. 실장비는 장비 대기다(Windows arm64 장비가 없다) |
| N-11 | Control Plane의 container 배포를 Podman과 Synology NAS에서 돌려 본 적이 없다. **둘 다 장비 대기가 아니다.** (가) Podman은 software다: 가진 Mac이나 hosted runner에 설치해서 한다. (나) Synology NAS는 있다: 그 장비를 이 검증에 써도 되는지가 소유자의 결정이다(사전 허락이 필요하다). (다) 같은 NAS는 Linux amd64 장비이기도 하다(ADR-022): 세션 없는 Linux에서의 Worker 검증(BL-047의 그 부분)에 맞는지(appliance OS, kernel 4.4, container 안에서 도는가 host에서 도는가)와 써도 되는지가 열려 있다. 맞지 않거나 쓰지 않기로 하면 그 부분은 장비 대기가 된다 | Low | P7(그 전에 열리면 그때) | `소유자 결정`(셋 다). (가) 새 도구를 들이는 일이다(새 외부 기술). (나)·(다) 소유자의 장비를 검증에 쓰는 것 | P7-005, 또는 열리는 때의 task | (가) Podman을 배포 대상으로 내세우기로 할 때 열린다. (나)·(다) 소유자의 답이 있을 때 열린다. 돌려 보고 플랫폼 표의 칸을 올리거나 한계를 적는다. gate를 막지 않는다(지시 29 §1 "고려한다") |
| N-12 | provider × OS의 capability 표가 없다 | High | P2 | `없음`(표와 공식 문서·fake로 채우는 칸). 그 `없음`은 실제 provider 호출로 채우는 칸을 덮지 않는다: 그 칸은 BL-227(`소유자 결정`)에 묶고 그 답 전에는 시작하지 않는다(그때까지 UNVERIFIED) | P2-008 | 칸마다 지원 상태 다섯 가운데 하나와 증거가 있다. 확인하지 않은 칸은 UNVERIFIED다 |
| N-13 | CI가 Windows에서 돌지 않는다. cross compilation과 실제 실행을 대상마다 가른 기록이 없다. "Every test runs every time"과 "변경 영향도에 따라 테스트를 선택"(지시 29 §6)이 어긋난다 | High | P2 | `소유자 결정`(gate 파일, runner 비용, 그 어긋남의 답). 새 label의 job(N-09, N-10)과 Windows의 console 단계(N-20)도 이 결정에 넣어 한 번에 묻는다. 답 뒤에 workflow·검증 script·Makefile을 바꾸는 PR은 merge 때 명시 승인도 받는다 | P2-010 | 세 OS의 job이 최신 commit에서 지난다. 그 물음의 답이 ADR에 있다 |
| N-14 | 화면을 mobile·tablet viewport에서 검증한 적이 없다(e2e는 desktop Chromium 하나다) | Medium | P2 | 없음. 브라우저의 범위는 BL-110 | P2-014 | 새 화면의 e2e가 viewport 셋에서 지난다. 실제 기기(iOS·iPadOS·Android)는 NOT_VERIFIED로 적는다 |
| N-15 | **장비 대기**(Windows amd64 장비가 없다): Windows amd64 실장비에서의 Worker(등록·접속·설정 동기화·provider CLI의 실제 로그인과 실행), WSL2에서의 Worker, Windows의 Docker Desktop에서의 Control Plane | Medium | 장비가 생길 때(늦어도 P7-005) | `없음`. 그 `없음`이 덮지 않는 것: provider CLI의 실제 로그인과 실행은 BL-227에, Windows의 Credential Manager를 실제로 쓰는 것은 BL-045에 묶고(둘 다 `소유자 결정`) 그 답 전에는 그 부분을 시작하지 않는다 | P7-005 | PHYSICAL_DEVICE_VERIFIED와 그 증거. **Phase gate를 막지 않는다** |
| N-16 | **장비 대기**(macOS와 다른 desktop OS의 실장비가 없다): OS가 다른 실제 두 장비 사이의 설정 동기화·routing·failover·인계. hosted runner의 fixture로 보는 것(P2-009)이 먼저다 | Medium | 장비가 생길 때(늦어도 P7-005) | `없음`. 실제 provider 실행이 드는 부분은 BL-227에 묶는다(그 답 전에는 시작하지 않는다) | P7-005 | 위와 같다 |
| N-17 | 실제 mobile·tablet 기기에서의 관제 화면. 시험에 쓸 수 있는 기기가 있는지 저장소에 기록이 없다: 있으면 장비 대기가 아니고 소유자가 쓸 기기를 정해 주는 일이다 | Low | 소유자가 기기를 정할 때 | 소유자 결정(쓸 기기) | P7-005 | 위와 같다 |
| N-18 | Worker 업데이트와 rollback이 없고 그것을 가진 항목도 없다(지시 29 §2의 열다섯 기능의 하나) | Medium | P2 | `merge 때`: OS별 부분은 merge 때 명시 승인으로 다룬다(실행 파일을 바꾸는 code). **서명·업데이트 channel·배포·rollout은 소유자 결정**(ADR-039 "별도 승인으로 남는 것" 13)이고 이 항목의 범위가 아니다: 제품에 업데이트를 들이기로 할 때 `소유자 결정` 항목으로 따로 올리고 이 항목 안에서 하지 않는다. service 관리자를 거치는 재시작은 BL-049의 답 뒤다 | P2-001(interface), P2-016 | 시험용 binary 둘로 원자적 교체·이전 binary 보관·재시작·되돌리기의 test가 macOS·Linux·Windows의 CI에서 지난다. 제품의 명령이나 stream message로 업데이트를 시키는 길은 없다 |
| N-19 | Linux Worker를 가진 VM에서 돌려 본 적이 없다(Mac의 Docker Desktop이 돌리는 Linux VM, arm64). 실장비를 기다리기 전에 할 수 있는 단계다 | Medium | P2 | `없음`. VM 안에서의 실제 provider 로그인은 이 항목의 범위가 아니다(BL-227) | P2-008(P2-006 뒤) | Linux arm64 Worker의 등록·접속·설정 적용·fake run이 그 VM에서 지나고 플랫폼 표의 칸이 VM_VERIFIED가 된다. 보지 않는 것(Secret Service, systemd, 실장비)을 함께 적는다 |
| N-20 | Windows에서 console의 세 칸(web build, binary에 든 것, 브라우저)을 본 적이 없다 | Low | P2 | `소유자 결정`으로 둔다(애매해서 무거운 쪽): 지시 29 §6이 Windows의 "Build 및 Test Matrix"를 이름하지만 console의 세 칸까지인지는 그 글이 말하지 않고, workflow에 필수 검사를 더하는 것은 품질 gate의 변경이다. N-13과 한 번에 묻는다. 브라우저의 범위는 BL-110. 답 뒤에 workflow를 바꾸는 PR은 merge 때 명시 승인도 받는다(gate 파일) | P2-010 | 답 뒤에: hosted runner에서 web build와 내장을 본다(CI_VERIFIED). 답 전에는 NOT_VERIFIED 그대로다. 브라우저를 그 runner에서 돌릴 수 있는지 확인하고, 못 하면 NOT_VERIFIED로 둔다 |
| N-21 | **대부분 풀렸다(소유자 지시 32).** 처음의 글: "Reference 조사의 출처가 저장소에 없다: 읽은 revision, 출처의 위치, license 원문의 발췌". 네 저장소의 URL과 분석한 commit, 읽은 파일과 읽은 범위, `LICENSE` 파일이 적은 것이 [Reference 분석](../../../docs/architecture/REFERENCE_ANALYSIS.md)에 들어왔고 차이 분석 5절을 그 기록에 대어 고쳤다. 그 부분은 registry에 넣지 않는다. **남은 것만 항목이다**: (가) 조사가 열지 않은 파일과 위임 조사에만 기댄 서술(그 문서의 "확인하지 못한 것"과 ◇ 표시), (나) Reference가 쓰는 provider surface가 공급자가 공식으로 지원하는 것인지(공급자의 문서를 보지 않았다), (다) 실제 동작(아무것도 실행하지 않았다) | Low | P2부터, 그 기능을 구현하는 task가 시작할 때 | `없음`(읽고 확인하는 일이다). Reference의 code를 들이는 것은 이 항목의 범위가 아니다(ADR-039 결정 2: 생각만 가져온다. copyleft code를 들이는 것은 별도 승인이고 Trizano는 예외 없이 생각만이다) | (가)·(다) 그 기능의 구현 task가 ADR-039 "Reference 기반 구현 정책"의 절차에서 본다(소유자 지시 33: 그 task의 결정이 기대는 것만 더 분석한다. 따로 세우는 task가 아니다). (나) P2-002–P2-004(공식 문서로 확인) | 구현 task의 증거에 읽은 commit과 파일이 있고, 그 task가 쓰는 생각이 ◇나 "확인하지 못한 것"에 기대면 그 부분을 직접 읽어 확인한 기록이 있다. provider surface는 공식 문서의 위치와 함께 지원 상태로 적힌다 |
| N-22 | 지시 28 §8의 장애 "SSH 연결 종료"를 "해당 없음"으로 읽었다(제품은 SSH를 쓰지 않는다). run 안에서 agent의 도구가 SSH 연결을 잃는 경우를 따로 다룰지 | Low | P2 | 소유자 결정(읽기의 확인) | P2-012 | 소유자의 답. 다루기로 하면 그 장애의 근거를 무엇으로 삼는지가 Runtime 명세에 적힌다 |
| N-23 | 하위 요구사항(CC·XP·PV)과 그 수용 시험이 기계가 읽는 추적에 없다: `docs/TRACEABILITY.csv`와 `evals/CASES.json`은 30줄로 고정되어 있고 PRD의 표와 task catalog의 글로만 이어진다 | Low | P2 | `소유자 결정`(길을 정하는 것. 검증 script가 고정한 30줄을 바꾸면 기존 품질 gate의 변경이다). 답 뒤의 변경이 검증 script와 추적표에 닿으면 그 PR은 merge 때 명시 승인도 받는다(gate 파일) | P2 계획 | 하위 요구사항 ↔ 수용 시험 ↔ task ↔ 증거를 기계가 확인하는 길이 정해진다(추적표를 넓히는가, 따로 두는가) |
| N-24 | PC 밖으로 나가는 event의 내용이 분류되어 있지 않다: "구조화된 출력 항목", "허락 요청과 그 답", "입력 요청"이 내용을 싣는지 metadata만 싣는지 | Medium | P2 | **소유자 결정**: 어느 종류든 내용이 PC 밖으로 나가는 범위(ADR-039 "별도 승인으로 남는 것" 15). **이 항목은 그 결정이다.** schema와 구분을 정하는 것(P2-001)과 metadata만 싣는 구현과 그 test(P2-012)는 task catalog의 그 task 줄의 범위이고 이 답을 기다리지 않는다: `소유자 결정`인 이 항목 안의 일이 아니다. 그 schema가 계약 검사의 변경을 요구하는지는 그 task 줄의 칸이 다룬다(같은 목록 5) | 답이 적용되는 task: P2-012(답 뒤에 내용을 싣는 부분). P2-001(schema와 구분)과 P2-012(metadata만 싣는 구현)는 이 답을 기다리지 않는다 | 소유자의 답: 종류마다 내용을 실어도 되는 범위. **답 전의 경계**(P2-001과 P2-012의 수용 기준이고 이 항목이 그것을 가리킨다): event 종류마다 schema와 내용·metadata의 구분이 계약에 있다. **종류마다 어느 field가 metadata인지가 계약에 적혀 있다**(P2-001): 세션 상태의 값, 사용량의 수와 그 값 구분, 오류의 분류는 metadata이고 범위의 결정 전에도 장비 밖으로 나간다(AT-CC-06이 값 구분을 요구한다). tool의 인자와 출력, 구조화된 출력 항목의 본문, 허락 요청과 입력 요청의 본문은 내용이다. 소유자가 범위를 정하기 전에는 어느 종류도 metadata만 싣고, 그것을 보는 test가 있다(Runtime 명세 `EventSink`). credential과 secret은 어느 event에도 없다 |
| N-25 | lease가 없는 P2에서, 실행 중인 run이 있는 동안 권한이 철회되면(Worker 인증서의 폐기, 인증 profile이나 승인의 철회) 무엇이 그 run을 끝내는지가 정해져 있지 않다 | Medium | P2 | merge 때(인증·권한의 계약) | P2-001(계약), P2-012(구현과 시험) | 지금 있는 것(폐기된 인증서의 stream이 다음 heartbeat에서 닫히는 것, 취소 message)으로 그 길이 계약에 정해지고 AT-CC-12가 지난다(Runtime 명세 "P2-001이 고정할 계약" 4) |
| N-26 | Discovered 세션이 열일곱 상태 가운데 무엇을 어떤 근거로 보이는지가 정해져 있지 않다(run이 없어 `RunStatus`가 없다) | Low | P2 | `없음`. 범위는 계약의 상태 모델까지다. 그 metadata를 PC 밖으로 내보내는 것은 이 항목의 범위가 아니다(ADR-039 "별도 승인으로 남는 것" 6: 소유자의 결정 전에는 내보내지 않는다) | P2-001 | 세션 상태 모델에 Discovered 세션이 보일 수 있는 상태와 그 근거(공식 목록 수단의 metadata), 근거가 없을 때의 값(UNKNOWN)이 있다(Runtime 명세 "P2-001이 고정할 계약" 3) |
| N-27 | terminal을 다루는 library가 없고 어느 승인된 ADR에도 없다: Go의 PTY library, Windows의 ConPTY를 쓰는 library, 브라우저의 terminal 화면 library(xterm은 ADR-004의 후보이고 "지금 설치하지 않음"이다). N-03에서 나눈 것이다 | Medium | P2 | `소유자 결정`(새 의존성: ADR-039 "별도 승인으로 남는 것" 2). BL-024(WS terminal 계약)와 한 번에 묻는다 | 답이 적용되는 task: P2-005, 그리고 P2-006·P2-007의 terminal 기능. OS Adapter의 terminal interface의 계약(P2-001)은 이 답을 기다리지 않는다 | 소유자의 답: 들이는 library와 exact version, license가 의존성 ADR에 있다. 답 전에는 terminal 기능의 구현(Unix PTY, Windows ConPTY, 브라우저의 terminal 화면)을 시작하지 않는다 |

**장비 대기인 것과 없는 장비**: N-15(Windows amd64 장비), N-16(macOS와 다른 desktop OS의 실장비), BL-047의 장비 부분과 BL-045의 Linux Secret Service 부분(desktop이 있는 Linux 실장비), N-09의 실장비 부분(Intel Mac, Linux arm64 실장비), N-10의 실장비 부분(Windows arm64 장비), N-08의 실제 WSL2(Windows 장비). 이것이 전부다. N-11(Podman, NAS), N-17(기기가 있는지 기록이 없다), N-19(가진 VM), BL-045의 macOS 부분, BL-048·BL-184는 장비 대기가 아니다. "BL-047의 장비 부분"과 "Linux 실장비"는 desktop이 있는 Linux 실장비를 뜻한다: 세션 없는 Linux의 부분은 N-11의 (다)의 답에 딸린다.

처음의 N-01–N-14 가운데 N-04와 N-05는 기존 항목과 겹쳐서 뺐다: 기존 항목 가운데 가진 것이 없던 것은 열둘이다(N-01–N-03, N-06–N-14). N-15–N-17은 지시 30의 5가 요구한 "별도의 Backlog"다. N-18–N-24는 1차 독립 리뷰 뒤에 더했다. N-25와 N-26은 2차 독립 리뷰 뒤에 더했고, N-21은 소유자 지시 32로 대부분 풀려 남은 부분만 항목이다. 3차 독립 리뷰 뒤에는 항목을 더하지 않았다: N-24의 수용 기준에 metadata의 뜻을 적고, 몇 줄의 조건을 원본(task catalog, registry)에 맞췄다(BL-019, BL-227, N-03, N-09). **4차 독립 리뷰 뒤**에는 목록의 제안 모두를 ADR-036 결정 6과 적용 세부 3에 대어 보았다([`backlog_class_table.md`](backlog_class_table.md)). N-03을 둘로 나눠 N-27을 더했고(terminal의 library: 새 의존성의 결정), N-07에서 있을지 모르는 새 table을 범위에서 뺐고, 섞였거나 조건부인 다른 줄을 같은 방식으로 고쳤다(그 표의 마지막 열). 새 항목은 스물다섯이다(N-01–N-27에서 N-04와 N-05를 뺀 것).

## 5. 하지 않은 것

- registry 파일을 만들거나 고치지 않았다. id를 새로 매기지 않았다. N-04와 N-05의 번호는 비워 두었다(다른 문서가 가리키는 번호가 밀리지 않게).
- 지시 28의 180개 기능 가운데 기존 task나 기존 항목이 가진 것에는 새 항목을 만들지 않았다([차이 분석](../../../docs/architecture/COMMAND_CENTER_GAP.md) 3절 "기존 Backlog와 중복되는 항목").
- 받아들인 한계 묶음의 다른 줄은 보지 않았다: 위 2절은 글에 Windows나 OS가 나오는 줄만 본 것이다. registry 전체의 줄마다를 OS 종속성으로 다시 읽는 일은 입력 분석(조정 agent가 준 것)의 결과를 받아 쓴 것이고 내가 다시 하지 않았다.
