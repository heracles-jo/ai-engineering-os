# 소유자 지시 29 (2026-12-24) — [AEOS Architecture Enhancement v1.3 — Cross-Platform Support]

아래는 소유자가 보낸 글의 원문이다. 고치거나 줄이지 않았다.

```text
[AEOS Architecture Enhancement v1.3 — Cross-Platform Support]

이 지시는 기존에 전달한 모든 개발 정책 및 Architecture
Enhancement v1.2 지시에 추가되는 아키텍처 보완 지시다.

현재 진행 중인 개발, 테스트, 리뷰, PR, Merge 및 자동 개발
프로세스는 중단하지 않고 그대로 유지한다.

1. Cross-Platform을 핵심 제품 요구사항으로 승격한다.

AEOS는 특정 OS에 종속되지 않는 분산형 AI Engineering
Platform을 목표로 한다.

다음 운영체제를 공식 지원 목표로 설정한다.

- macOS ARM64 (Apple Silicon)
- macOS AMD64 (Intel)
- Linux AMD64
- Linux ARM64
- Windows AMD64 Native
- Windows ARM64 Native
- Windows WSL2

Windows는 WSL2 없이도 독립적으로 동작할 수 있어야 한다.

Synology NAS 및 기타 Docker/Podman 지원 환경은
Container 기반 Control Plane 배포 대상으로 고려한다.

iOS, iPadOS, Android는 우선 Responsive Web 기반
원격 관제 대상으로 설계한다.

2. OS Abstraction Layer를 도입한다.

P2의 Runtime Adapter 구현 전에 OS 종속성을 분석하고
다음 기능을 공통 인터페이스와 OS별 구현체로 분리한다.

- Process 실행 및 종료
- Process Tree 관리
- Shell 및 Terminal 관리
- PTY / ConPTY
- 파일 경로 및 파일 권한
- 파일 변경 감지
- Credential Storage
- 환경변수 및 PATH 탐색
- CLI 설치 및 버전 탐지
- Background Service
- 시스템 자원 모니터링
- 네트워크 및 재연결
- Logging 및 Event 수집
- Graceful Shutdown
- Worker 업데이트 및 Rollback

Go 표준 라이브러리를 우선 활용하고 OS별 구현이
필요한 경우 Go Build Constraints 등을 활용한다.

기존 구현을 전면 재작성하지 말고 점진적으로 개선한다.

3. OS Adapter와 AI Provider Adapter를 분리한다.

다음 구조를 기본 설계 방향으로 한다.

Control Plane
  -> Worker
    -> OS Adapter
    -> AI Provider Adapter
    -> Workspace Manager
    -> Telemetry
    -> Health Monitor

AI Provider Adapter가 특정 운영체제나 Shell에
직접 종속되지 않도록 한다.

Claude Code, Codex CLI, Antigravity CLI 및 향후
추가되는 상용 AI Runtime을 동일한 구조로 확장할 수
있어야 한다.

각 OS 및 Provider 조합의 실제 지원 기능은
Capability Discovery를 통해 판단한다.

지원하지 않는 기능을 지원하는 것으로 가정하지 않는다.

4. 이기종 OS 간 협업을 지원한다.

다음 시나리오가 가능하도록 설계한다.

- macOS에서 개발을 지시하고 Windows에서 실행
- Windows에서 개발을 지시하고 Linux에서 실행
- Linux에서 테스트하고 macOS에서 빌드
- 서로 다른 OS에서 여러 AI가 병렬 개발
- 중앙 Dashboard에서 모든 장비 통합 관제
- OS에 관계없이 Skills, MCP, 설정 동기화
- 장비 장애 발생 시 다른 적합한 Worker로 작업 인계

OS별 경로, 개행 문자, 실행 권한, 환경변수,
동일 파일명의 대소문자 처리 차이를 고려한다.

설정 동기화는 공통 설정과 OS별 설정을 구분하고
인증정보 자체는 동기화하지 않는다.

세션 인계는 공식 지원 범위에서 처리하고,
세션 이전이 불가능한 경우 Task Context, Git 상태,
산출물 및 Checkpoint를 이용해 작업을 재개한다.

5. 기존 Backlog 및 Roadmap을 조정한다.

- BL-035의 Windows 지원 관련 작업을 P7에서
  P2로 앞당기는 것을 소유자가 명시적으로 승인한다.
- BL-047 Linux 실장비 검증은 P2에서 유지한다.
- 기존 Backlog 전체에서 OS 종속성 및 플랫폼
  호환성 관련 항목을 조사하고 중복 없이 재분류한다.
- 해당 지시 범위의 아키텍처 및 요구사항 변경을 승인한다.

Phase별 목표는 다음과 같다.

P1
- 기존 개발 및 Gate 마무리
- 이번 지시로 P1 범위를 확대하지 않는다.

P2
- OS Abstraction Layer
- Cross-Platform Worker
- Windows Native 지원 구현
- Provider별 OS 호환성 검증
- Cross-Platform 통합 테스트

P3
- 이기종 OS 기반 작업 분배
- OS Capability 기반 Routing
- 장애 감지 및 작업 복구
- Cross-Platform 병렬 실행

P4 이후
- 이기종 OS 환경에서 Multi-Agent 협업
- 자동 개발 및 작업 인계 고도화

P7
- Enterprise 환경 인증 및 대규모 호환성 검증

6. CI/CD 및 테스트를 개선한다.

GitHub-hosted Runner를 활용하여 가능한 범위에서
다음 환경의 Build 및 Test Matrix를 구성한다.

- Ubuntu
- macOS
- Windows

추가 아키텍처는 Cross Compilation과 실제 실행
검증을 구분한다.

CI 시간이 불필요하게 증가하지 않도록 변경 영향도에
따라 테스트를 선택하고 병렬 실행 및 Cache를 활용한다.

기존 GitHub-hosted 운영 정책을 유지하며
self-hosted Runner를 임의로 복구하지 않는다.

실제 장비가 없는 경우 CI 및 가상환경으로 가능한
검증을 먼저 완료하고, 실장비 검증만 별도 추적한다.

실장비 미보유로 인해 관련 없는 개발까지 중단하지 않는다.
검증되지 않은 플랫폼은 정식 지원 완료로 표시하지 않는다.

7. 기존 오픈소스 참조 정책을 유지한다.

- Overseer: 중앙 관제 및 장비 관리
- Trizano: Go 기반 Hub/Node 및 Cross-Platform 구조
- Paseo: CLI Adapter, SDK 및 개발 워크플로
- Agent Dashboard: OpenTelemetry 기반 관측성

각 프로젝트의 최신 구현과 설계상의 장단점을 분석하고
AEOS에 적합한 구조를 독립적으로 구현한다.

라이선스 및 기존 보안 정책을 준수한다.

8. 작업 진행 정책

- 현재 작업을 취소하거나 초기화하지 않는다.
- 기존 자동 개발 및 자동 Merge 정책을 유지한다.
- 기존 Review, CI, Quality Gate 정책을 유지한다.
- 기존 병렬 개발 및 Sub-Agent 운영 정책을 유지한다.
- 기존 Watchdog 및 장애 복구 정책을 유지한다.
- 기존 Backlog 자동 처리 정책을 유지한다.
- 기존 Phase 전환 승인 정책을 유지한다.
- 기존 사용자 결정사항을 임의로 변경하지 않는다.

이번 지시를 일회성 세션 지시로만 유지하지 말고,
관련 PRD, Architecture, ADR, Roadmap, Task Catalog,
Backlog, AGENTS.md, CLAUDE.md, Phase Prompt 및
Traceability에 필요한 범위만 영구 반영한다.

이미 구현된 기능은 중복 개발하지 않는다.

현재 진행 상황과 변경 영향도를 확인한 후
현재 작업을 계속 진행하면서 적절한 시점에 반영한다.

분석 결과 보고 후 대기하지 말고 기존 권한 및
승인 범위 내에서 실제 문서 변경, 개발, 테스트,
PR, 리뷰, Merge까지 계속 진행한다.
```
