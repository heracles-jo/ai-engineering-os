# OPS-013: backlog registry에 할 변경의 목록

- 이 파일은 **목록**이다. registry(`context/BACKLOG.yaml`)는 이 branch의 base(main `cb37a8b`)에 없다: OPS-009(PR #48)가 리뷰 중이다. 그래서 registry를 여기서 만들거나 고치지 않았다. registry가 main에 들어온 뒤 그 task의 절차(ADR-036)로 아래를 반영한다.
- 견준 registry: OPS-009 branch의 commit `880a61b`의 `context/BACKLOG.yaml`(항목 229). 그 뒤에 registry가 바뀌면 아래의 id와 상태를 다시 대어 본다.
- 근거: 소유자 지시 28 §12("기존 Backlog와 중복 여부를 확인하고 … 중복 없이 편입"), 지시 29 §5(BL-035의 Windows 작업을 P7에서 P2로 — 명시 승인. BL-047은 P2 유지. OS 종속성 항목의 재분류), 지시 30의 5·6(장비가 없어 못 하는 검증은 별도 backlog, BL-035와 BL-047은 구현과 실장비 검증을 가른다, 장비 대기는 gate를 막지 않는다). 결정은 [ADR-039](../../../docs/adr/ADR-039.md), [ADR-040](../../../docs/adr/ADR-040.md).
- 아래의 "승인"은 registry의 구분(없음 / merge 때 / 소유자 결정)이다. **이 목록의 어느 줄도 별도 승인 대상을 승인된 것으로 만들지 않는다.** 소유자가 명시로 승인한 것은 BL-035의 Windows 작업을 P2로 옮기는 것 하나다(지시 29 §5).
- "장비 대기"는 가지지 않은 장비가 있어야 하는 검증이다: 상태는 BLOCKED, 풀리는 조건은 "그 장비가 생길 때", Phase gate를 막지 않는다(ADR-040 결정 8).

## 1. 나누거나 옮기는 항목

| 항목 (880a61b의 상태) | 변경 | 근거 |
|---|---|---|
| BL-035 Windows와 Intel에서의 실행 (NEEDS_APPROVAL, Enhancement, P7) | **셋으로 나눈다.** (가) Windows native Worker의 **구현**: P2, High, task P2-007 — member `windows-worker`, `p1001d-missing-tests / Windows LockFileEx와 경로 철자`, `unverified-config-misc / Windows`, `p1-004b-unverified … (Windows의 몫)`. 풀리는 조건 "Windows를 지원 대상으로 내세우기로 할 때"는 지시 29로 찼다. (나) Windows **실장비** 검증: 장비 대기(새 항목 N-15). (다) member `platform-conformance`의 Intel Mac과 실제 Linux 기기: Intel은 새 항목 N-09, Linux 기기는 BL-047이 이미 가졌다(겹치는 부분을 BL-047로 모은다) | 지시 29 §5(명시 승인), 지시 30의 6 |
| BL-047 Linux 실제 기기에서의 Worker smoke (BLOCKED, Medium, P2) | target은 P2 그대로. **구현과 실장비 검증을 가른다**: Linux Worker binary를 hosted runner에서 실제로 돌리는 test(등록·접속·설정 적용)는 P2-006·P2-009의 수용 기준으로 옮기고(CI_VERIFIED), 이 항목에는 실제 기기(desktop의 Secret Service, 세션 없는 Linux의 0600 보관)만 남긴다: 장비 대기, gate를 막지 않는다. member `p1-gate-linux-real-device-smoke`(P1에서 할지의 물음)는 지시 30으로 답이 났다(아래 BL-211) | 지시 29 §5, 지시 30의 1·6 |
| BL-045 실제 OS 보관소에서의 Worker key (NEEDS_APPROVAL, Medium, P2) | 셋으로 읽는다. macOS Keychain: 장비가 있다(Machine A·B). 장비 대기가 아니고 P2-006의 검증에 넣는다(소유자의 장비에서 Keychain을 쓰는 것이어서 지금의 구분 "소유자 결정"은 그대로). Linux Secret Service: 장비 대기(BL-047과 같은 장비). **Windows Credential Manager를 더한다**: P2-007, 승인 구분은 ADR-039 "별도 승인으로 남는 것" 10에 딸린다 | 지시 29 §2(Credential Storage), 지시 30의 5 |
| BL-049 Worker의 OS service 등록 (NEEDS_APPROVAL, Medium, P2) | 범위에 **Windows service**를 더한다(지금은 launchd·systemd만). task: P2-006(launchd·systemd), P2-007(Windows). 승인 구분은 그대로(소유자 결정: 할지와 범위) | 지시 29 §2(Background Service) |
| BL-060 Worker key 처리의 제안 둘 (NEEDS_APPROVAL, Medium, P2) | member `p1001d-prop-openat`(directory의 handle에서 상대 경로로 열기)는 Unix의 방법이다. OS Adapter의 "파일 경로 및 파일 권한" interface를 정할 때(P2-001) Windows의 대응과 함께 다시 본다. 승인 구분은 그대로(소유자 결정) | ADR-040 결정 2 |
| BL-098 member `windows-stat` (NEEDS_APPROVAL, Low, P1) | 이 한 줄을 묶음에서 떼어 P2-007로 옮긴다: "Windows는 지원 대상이 아니다"가 받아들임의 전제였고 그 전제가 바뀌었다. 나머지 셋은 그대로 | 지시 29 §1 |
| BL-187 member `adr-034-accepted-limits / 1` (NEEDS_APPROVAL, Low, P1) | Windows에서의 파일 동일성 부분을 떼어 P2-007로 옮긴다(ADR-034 한계 1에 주를 달았다). macOS·Linux 밖의 다른 Unix에 대한 부분과 나머지 member는 그대로 | 지시 29 §2(파일 변경 감지) |
| BL-116 P2의 화면 /providers, /integrations (SCHEDULED, Enhancement, P2) | task를 적는다: `/providers`는 P2-014, `/integrations`는 P2-015. **`/sessions`(새 route)를 더한다**: P2-014 | 지시 28 §9 |
| BL-224 P2 뒤의 화면 (SCHEDULED, Enhancement, P7) | member마다 task와 Phase를 적는다. `/workers capability`, `/workers update/drain`의 drain, `/overview costs`의 값 구분 표시: P2-014(P2). `/agents`, `/projects/:id/tasks, /runs/:id, /resources`, `/security`, `/overview workflow·alerts`, `project switcher`: P3-008(P3). `/runs/:id`의 최소(한 run의 상태와 event)는 P2-014로 앞당긴다. `PTY attach`: P2-005. `/knowledge`: P4, `/evaluation, /evolution`: P6 그대로. `두 번째 언어, 다크 모드`: 그대로 | 지시 28 §9·§11 |
| BL-225 관측 명세의 metric과 OTel exporter·collector (NEEDS_APPROVAL, Low, P6) | 둘로 나눈다. (가) run의 식별자 상관관계와 값 구분, label의 규칙, 수집이 멈춰도 실행이 계속되는 것: P2-013(P2), 새 의존성 없이 하는 범위는 승인 "없음". (나) exporter·receiver·collector·dashboard: **승인 구분은 "소유자 결정" 그대로**이고 target만 "P2에서 묻는다"로 당긴다(ADR-039 "별도 승인으로 남는 것" 1). 규모와 독립된 Observability 화면은 P6-004 그대로 | 지시 28 §7("P2 Runtime 실행 시점부터"), §12 |
| BL-126 trace는 등록에서 접속까지만 잇는다 (SCHEDULED, Low, P3) | 둘로 나눈다: provider run까지 잇는 것은 P2-013(P2), DAG·판단·평가까지는 P3 그대로 | 지시 28 §7 |
| BL-131 Docker Desktop에서의 test-compose 거짓 실패 (SCHEDULED, Medium, P2) | 변경 없음. 플랫폼 표의 "Control Plane: macOS arm64의 Docker Desktop" 줄의 알려진 한계로 건다 | ADR-040 결정 7 |

## 2. 받아들인 한계의 줄 가운데 전제가 바뀐 것

받아들인 까닭이 "Windows는 지원 대상이 아니다"였던 줄이다. 줄마다 따로 판정했다. "다시 연다"는 그 줄을 묶음에서 떼어 P2-007의 일로 옮긴다는 뜻이고, 한계의 글(ADR)은 고치지 않고 날짜가 있는 주를 달았다.

| 줄 | 판정 | 까닭 |
|---|---|---|
| BL-038 member 18 (ADR-011 한계 18: Windows의 CA 파일 권한) | 다시 연다 → P2-007. 단, CA는 Control Plane의 것이다: Windows native의 Control Plane이 범위에 드는지는 ADR-040 한계 9의 물음에 딸린다. Worker 쪽의 key 파일 권한만 지금 P2-007의 범위다 | 전제가 바뀌었다 |
| BL-039 member 22 (ADR-013 한계 22: 권한 검사는 마지막 경로 요소만, hard link 없는 file system) | 그대로 받아들인 한계다. Windows에 한한 줄이 아니다. P2-007이 Windows의 권한 모델을 정할 때 같은 물음을 다시 본다는 것만 적는다 | 전제가 Windows가 아니다 |
| BL-067 member 한계 12 (ADR-031 한계 12: lock은 advisory, Windows는 vet만) | "Windows는 vet만" 부분을 다시 연다 → P2-007(실제 실행). advisory lock과 멈춘 key store 호출 부분은 그대로 | 일부만 전제가 바뀌었다 |
| BL-090 member `p1-003b-open-lows-configsync / 1차 #9` (unix가 아닌 OS에는 lock이 없다. Windows는 지원 대상이 아니다) | 다시 연다 → P2-007 | 전제가 바뀌었다 |
| BL-094 member 15 본문 (ADR-016 한계 15: 대소문자를 구분하지 않는 file system) | 그대로 받아들인 한계이되 요구사항 XP-04에 건다: macOS에서 이미 있는 한계이고 Windows에서 같다. P2-009가 그 동작을 test로 고정한다 | 전제가 Windows가 아니다 |
| BL-096 member 7 (ADR-028 한계 7: Windows에서는 돌려 보지 않았다) | 다시 연다 → P2-007(실행), P2-010(CI) | 전제가 바뀌었다 |

## 3. 새 task가 가져가는 기존 항목 (새 항목을 만들지 않는다)

중복을 피하려고 적는다. 아래 항목은 내용과 승인 구분이 그대로이고 `related_task`만 채운다.

| 항목 | task | 비고 |
|---|---|---|
| BL-192 provider adapter와 실제 provider 호출 | P2-001–P2-005 | 그대로. P2-006–P2-015가 더해졌다는 것을 적는다 |
| BL-163 ADR-020 C1의 답 | P2-001의 선행 | 그대로 |
| BL-019 Antigravity CLI의 공식 문서 검증 | P2-004의 선행 | 그대로 |
| BL-017 P2 진입 때의 의존성·공식 문서 재검증 | P2-001의 선행 | 그대로. provider의 공식 surface(세션 목록, 인증 상태, 구조화된 event, 사용량, telemetry) 확인을 그 범위에 적는다 |
| BL-020 상용 CLI의 실제 smoke | P2-002–P2-004, P2-008 | 그대로. 지시 28 §10의 열두 단계가 그 smoke의 내용이다 |
| BL-227 실제 provider를 부르기 전의 소유자의 인증과 승인 | P2-002–P2-004, P2-008의 선행 | 그대로(소유자 결정) |
| BL-164 ADR-020 C2 | P2-005, Send Input의 무인 사용 | 그대로(소유자 결정) |
| BL-024 WS terminal 계약 | P2-005 | 그대로(소유자 결정). ADR-039 "별도 승인으로 남는 것" 2 |
| BL-076 실제 Runtime 설정으로의 변환 | P2-015 | 그대로 |
| BL-077 승인된 실행 파일의 동기화 | P2-015가 목록만 보인다 | 그대로(소유자 결정). Hook의 배포가 여기에 딸린다 |
| BL-036 sandbox·egress allowlist·redaction을 만드는 task가 없다 | P2 계획 | 그대로. 새 task 열 개에도 그 통제를 만드는 task는 없다: 이 항목이 계속 연다 |
| BL-110 브라우저 test의 범위, 복구 훈련의 job | P2-010, P2-014 | 그대로(소유자 결정) |
| BL-111 접근성 | P2-014, P3-008 | 그대로 |
| BL-112 없는 화면(tenant, 구성원) | P7-001의 Administration | 그대로 |
| BL-022 조직 계층 | P7-001 | 그대로 |
| BL-061 P3의 Assign·Cancel 전의 것 | P3-003 | 그대로. P2의 단일 run message는 초안 `Assignment`·`Cancel`을 쓰지 않으므로 이 항목을 P2로 당기지 않는다 |
| BL-103, BL-190 승인·중단 UI와 승인의 분리 | P3-008 | 그대로 |
| BL-051 protocol version의 범위 협상 | 변경 없음 | P2의 message 추가는 additive여서 version을 올리지 않는다. 올리게 되면 이 항목이 그때 열린다 |
| BL-014 AT-028의 남은 것 | 변경 없음 | OS Adapter의 계약 구현(P2-006)이 AT-028의 증거에 더해진다는 것만 적는다 |
| BL-144 backup의 규모 | 변경 없음 | 플랫폼과 무관하다 |
| BL-200 ADR-032에서 agent가 정한 것 | P2-010이 CI를 바꿀 때 함께 본다 | 그대로(소유자 결정) |
| BL-213 registry의 related_requirements | P5-005의 선행 | 그대로 |
| BL-010 evals/CASES.json의 remaining | 변경 없음 | AT-CC·AT-XP·AT-PV는 CASES.json에 넣지 않았다(검증 script가 30개로 고정한다) |
| BL-211 member 2 (D2: Linux·Windows Worker의 실제 기기 smoke 없음을 받아들이는가) | **지시 30이 답했다**: 실장비가 없는 것은 gate의 차단 조건이 아니고, 구현과 실장비 검증을 가르며, 못 한 검증은 backlog에 둔다. P1 gate 보고서의 D2 줄은 P1-GATE task의 것이어서 여기서 고치지 않았다 | 지시 30의 1·5·6 |

## 4. 새 항목 (기존 229개에 같은 것이 없다)

id는 registry에 넣을 때 그 규칙으로 받는다. 아래의 N-번호는 이 목록 안의 이름이다.

| N | 제목 | 우선순위 | target | 승인 | task | 수용 기준 |
|---|---|---|---|---|---|---|
| N-01 | OS에 기대는 code의 경계가 없다: process·경로·권한·환경·service를 다루는 code가 package마다 흩어져 있고 공통 interface가 없다 | High | P2 | merge 때(`keyfile` 등 비밀 처리에 닿는다) | P2-001, P2-006 | Worker 명세의 열다섯 기능에 interface가 있고, provider adapter의 package에 OS 갈래가 없다는 검사가 CI에 있다 |
| N-02 | Windows에서 key와 state 파일을 지키는 방식이 없다(지금의 검사는 POSIX 권한 bit다) | High | P2 | 소유자 결정(인증서·비밀 처리. ADR-039 "별도 승인으로 남는 것" 10) | P2-007 | 승인된 방식으로 "소유자만 읽고 쓴다"가 Windows에서 확인되고 어기면 거절된다. hosted runner의 test |
| N-03 | Windows의 process tree 종료(job object)와 terminal(ConPTY)이 없다. Unix의 process group도 지금 code에 없다 | High | P2 | ConPTY library는 소유자 결정(같은 목록 2). 표준 library로 하는 부분은 merge 때 | P2-006, P2-007, P2-005 | 취소하면 자식 process까지 끝난다는 test가 세 OS의 CI에서 지난다 |
| N-04 | Windows service로의 등록과 service 제어에 따른 graceful shutdown | Medium | P2 | BL-049의 결정에 딸린다 | P2-007 | (BL-049에 합쳐도 된다: 그러면 이 줄은 만들지 않는다) |
| N-05 | 설정 적용의 lock과 파일 동일성이 Windows에서 동작하지 않는다(`lock_other.go`는 아무 일도 하지 않는다) | High | P2 | merge 때 | P2-007 | 한 state directory에 Worker process 둘이 붙지 못한다는 test가 Windows의 CI에서 지난다 |
| N-06 | OS가 섞였을 때의 줄 끝 정책이 없다(지금은 받은 그대로 저장한다) | Medium | P2 | merge 때. 저장된 revision의 내용을 바꾸는 정책이면 소유자 결정 | P2-007, P2-009 | 줄 끝만 다른 같은 내용이 충돌이 되지 않는다(정한 정책대로)는 test |
| N-07 | 공통 설정과 OS별 설정을 가르는 장치가 없다 | Medium | P2 | 새 table이 있으면 merge 때(같은 목록 4) | P2-015 | OS 조건이 있는 항목이 맞는 OS의 Worker에만 적용되고, 건너뛴 것이 보고된다 |
| N-08 | WSL2를 Linux와 가르는 보고와 검증이 없다 | Low | P2 | 없음 | P2-008 | Worker의 보고가 WSL2를 가른다. 실제 WSL2에서의 실행은 장비 대기(N-15와 같은 장비) |
| N-09 | macOS amd64(Intel)와 Linux arm64 Worker는 cross build만 확인했다 | Low | P2 | hosted runner의 label이 있으면 그 비용은 소유자 결정(같은 목록 9) | P2-010 | hosted runner에 label이 있으면 CI_VERIFIED, 없으면 BUILD_VERIFIED로 두고 실장비는 장비 대기 |
| N-10 | Windows arm64는 cross build만 확인했다 | Low | P2 | N-09와 같다 | P2-007, P2-010 | BUILD_VERIFIED가 P2의 완료 조건이다. 그 이상은 label이나 장비가 있을 때 |
| N-11 | Control Plane의 container 배포를 Podman과 Synology NAS에서 돌려 본 적이 없다 | Low | P7 | 없음(검증). 운영 배포는 따로 | P7-005 | 장비 대기. 돌려 보고 플랫폼 표의 칸을 올리거나 한계를 적는다 |
| N-12 | provider × OS의 capability 표가 없다 | High | P2 | 실제 provider 호출은 BL-227 | P2-008 | 칸마다 지원 상태 다섯 가운데 하나와 증거가 있다. 확인하지 않은 칸은 UNVERIFIED다 |
| N-13 | CI가 Windows에서 돌지 않는다. cross compilation과 실제 실행을 대상마다 가른 기록이 없다. "Every test runs every time"과 "변경 영향도에 따라 테스트를 선택"(지시 29 §6)이 어긋난다 | High | P2 | 소유자 결정(gate 파일, runner 비용, 그 어긋남의 답) | P2-010 | 세 OS의 job이 최신 commit에서 지난다. 그 물음의 답이 ADR에 있다 |
| N-14 | 화면을 mobile·tablet viewport에서 검증한 적이 없다(e2e는 desktop Chromium 하나다) | Medium | P2 | 없음. 브라우저의 범위는 BL-110 | P2-014 | 새 화면의 e2e가 viewport 셋에서 지난다. 실제 기기(iOS·iPadOS·Android)는 NOT_VERIFIED로 적는다 |
| N-15 | **장비 대기**: Windows amd64 실장비에서의 Worker(등록·접속·설정 동기화·provider CLI의 실제 로그인과 실행), WSL2에서의 Worker | Medium | 장비가 생길 때(늦어도 P7-005) | 없음. 실제 provider 호출은 BL-227 | P7-005 | PHYSICAL_DEVICE_VERIFIED와 그 증거. **Phase gate를 막지 않는다** |
| N-16 | **장비 대기**: OS가 다른 실제 두 장비 사이의 설정 동기화·routing·failover·인계 | Medium | 장비가 생길 때(늦어도 P7-005) | 없음 | P7-005 | 위와 같다 |
| N-17 | **장비 대기**: 실제 mobile·tablet 기기에서의 관제 화면 | Low | 장비가 생길 때 | 없음 | P7-005 | 위와 같다 |

N-15–N-17과 BL-047(Linux 실장비), BL-045의 Linux Secret Service 부분이 지금의 "장비 대기" 전부다. 기존 항목 가운데 가진 것이 없던 열넷이 N-01–N-14이고, N-15–N-17은 지시 30의 5가 요구한 "별도의 Backlog"다.

## 5. 하지 않은 것

- registry 파일을 만들거나 고치지 않았다. id를 새로 매기지 않았다.
- 지시 28의 180개 기능 가운데 기존 task나 기존 항목이 가진 것에는 새 항목을 만들지 않았다([차이 분석](../../../docs/architecture/COMMAND_CENTER_GAP.md) 3절 "기존 Backlog와 중복되는 항목").
- 받아들인 한계 묶음의 다른 줄은 보지 않았다: 위 2절은 글에 Windows나 OS가 나오는 줄만 본 것이다. registry 229개 전체의 줄마다를 OS 종속성으로 다시 읽는 일은 입력 분석(조정 agent가 준 것)의 결과를 받아 쓴 것이고 내가 다시 하지 않았다.
