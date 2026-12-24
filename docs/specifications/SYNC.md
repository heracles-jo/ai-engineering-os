# 동기화 계약
Canonical Git repository에 scope/user/tenant별 manifest {revision,parent,entries[path,sha256,type,mode],policyVersion,signature} 저장. 내용은 UTF-8, LF 권장; 공통 논리 설정은 canonical IR로 유지하고 각 Runtime adapter가 지원되는 형식으로 render한다. 디바이스별 절대경로, OS 환경변수, 비밀 값, 세션 기록, executable hook은 기본 제외. 사용자 승인된 Skill/MCP executable은 hash/거래처/권한 명시.
Worker는 lastAppliedRevision을 보고, 변경 감시 debounce 후 patch 제안. 서버 compare-and-swap expected parent를 확인; 동일 파일 3-way merge가 깨끗하면 proposal, 충돌이면 conflict 객체와 diff 표시. 삭제 tombstone을 이전 offline worker가 되살리지 못하게 한다. 서명 검증→staging→스키마·경로 검사→원자 rename→readback checksum→ack. 실패 시 이전 revision 복구. 사용자 기존 파일 import는 dry-run/backup/확인 후 적용한다. 플랫폼이 관리하지 않는 로컬 설정은 덮어쓰지 않는다.
경로 traversal, symlink, case-fold 충돌, 예약 파일명, 지나친 크기, 외부 명령 포함 여부 검사. Runtime이 지원하지 않는 설정은 drift/unmapped로 표시하며 성공으로 위장하지 않는다. 저장소는 secret scanner 적용. “전체 설정 동일”은 지원 가능한 논리 설정의 수렴이며 개인/기업 권한과 실제 환경 차이를 넘어서지 않는다.
수용: 두 Worker 변경 순서 역전, offline reconnect, 동일 파일 충돌, 비밀 제외, 삭제/rollback, unknown runtime key. 감사에는 hash/path/결정만 포함.

## Registry와 이기종 OS (2026-12-24, [ADR-039](../adr/ADR-039.md) 결정 5, [ADR-040](../adr/ADR-040.md) 결정 3)
위의 문장은 그대로다. 저장, version, diff, rollback, 충돌은 지금의 revision 구조를 그대로 쓴다(P2-015).

- **종류**: Skill, Prompt, Rule, MCP Server, Plugin, Hook, Subagent Template. P2가 만드는 것은 앞의 여섯이고(P2-015), Subagent Template은 Project 범위와 함께 P3다(P3-003). registry는 revision 안의 파일이 어느 종류의 어느 항목인지를 안다: 항목마다 종류, 이름, version, 출처, 범위, 켜짐 여부, 필요한 권한, 승인 상태. 실행 가능한 항목은 출처·version·권한·승인을 선언해야 한다.
- **범위**: Personal(지금의 user), Organization(지금의 tenant 공용), Machine, Provider는 P2, Project는 P3, Team은 P7.
- **기능의 단계**: P2 — 항목별 설치 현황, version, 켜고 끄기, 변경 diff, 권한 검증, 충돌 감지, dry run, rollback, provider별 설정 변환과 호환되지 않는 설정의 표시(BL-076). P3 — 배포 대상 선택(Worker의 그룹과 tag).
- **실행 파일은 지금처럼 동기화하지 않는다.** Hook과 그 밖의 실행 파일은 registry가 "어디에 무엇이 있다"를 목록으로 보여 주는 데까지다. 배포는 승인 절차가 정해질 때까지(BL-077) DISABLED_BY_POLICY다.
- **공통 설정과 OS별 설정**: 항목은 OS 조건을 가질 수 있고(모든 OS, 또는 정한 OS), Worker는 자기 OS에 맞는 것만 적용하고 맞지 않아 건너뛴 것을 그렇게 보고한다. 장비의 home directory 경로가 든 내용은 지금처럼 거절한다(지금 있는 검사는 그 꼴과 정해진 이름의 거절이다: OS마다 다른 환경 설정을 일반적으로 가려내는 장치는 아직 없고, 그것은 OS 조건이 있는 항목으로 가른다). 인증정보는 어느 범위로도 동기화하지 않는다.
- **줄 끝**: 지금은 받은 그대로 저장한다("LF 권장"). OS가 섞였을 때의 정책은 P2-007이 정한다.
- **경로와 이름**: 지금의 규칙(구분자 `/`, 허용 문자, Windows 예약 이름 거절, 대소문자만 다른 이름의 충돌 거절)이 모든 OS에 적용된다.
