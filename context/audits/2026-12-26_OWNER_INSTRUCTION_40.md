# 소유자 지시 40 (2026-12-26) — README와 저장소 소개의 개선, 다국어 README, 문서의 지속 최신화

아래는 조정 agent(Claude Code)가 소유자의 글이라고 건넨 원문 둘이다. 고치거나 줄이지 않았다. 첫째는 1–8절이고 둘째는 소유자가 뒤에 더했다고 조정 agent가 전한 9절이다. 뺀 것은 없다: 건네받은 파일 둘을 byte까지 그대로, 받은 순서로 옮겼다(첫째 168행 6232 byte, 둘째 60행 2767 byte). 그 파일을 만들 때 빠진 것이 있는지(client가 붙인 감싸는 줄 같은 것)와 받은 시각은 이 기록의 작성자가 알지 못한다. 소유자와의 대화도 이 기록의 작성자는 보지 않았다: 두 글이 소유자의 것이라는 근거는 조정 agent의 전달뿐이다. 이 기록은 2026-12-26에 task OPS-017(README와 다이어그램 문서)을 맡은 agent(Claude)가 조정 agent의 지시로 만들었다. 번호 40은 조정 agent가 정했다: 39의 기록은 `context/audits/2026-12-26_OWNER_INSTRUCTION_39.md`다. 아래에서 행 번호는 "1–8절 N행", "9절 N행"으로 적는다(각 원문의 첫 줄이 1행).

## 원문 1 (1–8절)

```text
# AEOS Repository Presentation & Developer Documentation Enhancement

현재 진행 중인 P1 개발, 테스트, 독립 리뷰, PR Merge, 서브에이전트 및 원격 개발 작업을 중단하지 않는다.

이번 요청은 GitHub 저장소의 전문적인 프로젝트 소개 및 개발자 문서 개선을 위한 작업이다.

제품 기능, 기존 아키텍처, 구현 동작, Phase Gate 및 품질 정책을 변경하지 않는다.

## 1. 기존 저장소 분석

README를 작성하기 전에 현재 저장소의 다음 내용을 분석한다.

- 실제 구현된 소스코드와 모듈 구조
- PRD 및 Architecture 문서
- ADR 및 기술적 결정 사항
- ROADMAP 및 Phase별 개발 계획
- Control Plane 및 Worker 구조
- AI Provider 및 Runtime Adapter 설계
- 설정 및 Skills 동기화 구조
- 현재 개발 및 검증 상태
- 향후 구현 예정 기능
- 기존 5개 공식 Reference 프로젝트

실제 구현된 기능, 설계가 완료된 기능, 개발 예정 기능을 명확하게 구분한다.

아직 구현되지 않은 기능을 구현 완료된 것처럼 작성하지 않는다.

## 2. 전문적인 README 작성

숙련된 시니어 소프트웨어 엔지니어 및 소프트웨어 아키텍트가 관리하는 글로벌 오픈소스 프로젝트 수준으로 README를 개선한다.

과도한 홍보성 표현, 불필요한 이모지, 반복적인 문장, 확인되지 않은 성능 수치 및 일반적인 AI 생성 문체를 피한다.

다음 내용을 실제 저장소에 맞게 구성한다.

- 프로젝트 명칭 및 핵심 소개
- Project Overview
- Motivation
- Design Philosophy
- Key Features
- System Architecture
- Distributed Control Plane and Worker Architecture
- Multi-Agent Orchestration
- AI Provider and Runtime Adapter
- Configuration and Skills Synchronization
- Identity, Security and Governance
- Observability and Agent Monitoring
- Supported Platforms
- Technology Stack
- Repository Structure
- Getting Started
- Development Workflow
- Current Implementation Status
- Development Roadmap
- References
- Contributing
- License

각 섹션은 필요한 수준으로 간결하게 작성하고 상세 설계 문서는 링크로 연결한다.

## 3. 아키텍처 및 흐름 시각화

GitHub에서 직접 렌더링할 수 있는 Mermaid 다이어그램을 활용한다.

다음 내용을 실제 설계와 구현 상태에 맞게 시각화한다.

1. 전체 시스템 아키텍처
2. Control Plane과 Worker Node의 관계
3. macOS, Linux, Windows 분산 실행 구조
4. AI Provider와 Runtime Adapter의 관계
5. Agent Orchestration 및 Task Lifecycle
6. 설정 및 Skills 동기화 흐름
7. 인증 및 권한 관리 흐름
8. CI, 독립 리뷰, Merge 및 품질 Gate 흐름
9. P0~P7 개발 로드맵

현재 구현 아키텍처와 최종 목표 아키텍처가 다르면 별도로 구분한다.

README에 너무 많은 다이어그램을 배치하지 않고 상세한 내용은 기존 아키텍처 문서로 연결한다.

## 4. 다국어 지원

영어를 프로젝트 문서의 기준 언어로 지정한다.

다음 언어의 README를 제공한다.

- English — 기본 README
- Korean — 한국어
- Japanese — 일본어
- Simplified Chinese — 중국어 간체

기존 저장소 문서 구조에 맞춰 일관된 경로에 배치한다.

모든 README 상단에서 다른 언어의 README로 이동할 수 있도록 링크를 제공한다.

번역본은 영어 기준 README와 동일한 제품 설명, 아키텍처, 기능, 개발 상태 및 지원 범위를 유지한다.

기술 용어의 일관성과 해당 언어의 자연스러운 표현을 모두 고려한다.

향후 README의 주요 내용이 변경되면 관련 번역본도 함께 갱신하도록 기존 문서 관리 절차에 반영한다.

## 5. GitHub Repository Description 및 About 개선

GitHub 저장소의 About 영역을 전문적으로 개선한다.

- 영어 기준의 명확한 Repository Description
- 프로젝트에 적합한 GitHub Topics
- 실제 존재하는 공식 문서 또는 Homepage 연결

프로젝트의 핵심 정체성이 드러나도록 간결하게 작성한다.

구현되지 않은 기능을 지원하는 것처럼 표시하지 않는다.

Repository Description 및 Topics 변경은 이번 요청의 승인 범위에 포함한다.

저장소 공개 범위, GitHub 권한, 보호 규칙, 라이선스 정책은 변경하지 않는다.

## 6. 오픈소스 Reference 표현

기존 다섯 개 공식 Reference 프로젝트가 AEOS의 어떤 영역에 참고되었는지 정리한다.

- Overseer
- Trizano
- Paseo
- Agent Dashboard
- Claude-Code-Agent-Monitor

실제 분석, 채택 및 반영 기록을 근거로 작성한다.

직접적인 기술 채택과 설계상 참고를 구분한다.

## 7. 문서의 정확성 및 유지보수

실제 존재하는 파일, 명령어, 설치 절차, 링크 및 기술 스택만 기술한다.

다음 상태를 적절하게 구분한다.

- Implemented
- In Progress
- Planned
- Experimental
- Not Yet Verified

라이선스가 확정되지 않았다면 임의로 라이선스를 선택하거나 오픈소스 라이선스 Badge를 추가하지 않는다.

현재 Phase와 개발 진척률이 실제 저장소 상태와 일치하도록 한다.

개발 완료를 의미하는 허위 Badge나 과도한 성능 홍보 문구를 추가하지 않는다.

## 8. 개발 연속성 및 작업 우선순위

이번 작업을 위해 기존 P1 제품 개발을 중단하지 않는다.

P1 Gate 완료와 P2 진입이 계속 최우선 목표다.

README 및 Repository About 개선은 독립적인 문서 작업으로 병렬 진행한다.

가용한 서브에이전트가 부족하면 제품 개발을 우선하고 문서 작업을 후속으로 처리한다.

이번 문서 개선을 P1 Gate의 새로운 필수 조건으로 추가하지 않는다.

별도의 대규모 OPS 프로젝트나 새로운 운영 정책을 만들지 않는다.

문서 PR은 기존 품질 및 조건부 Merge 정책을 적용하되, 제품 코드의 불필요한 전체 재리뷰를 발생시키지 않는다.

문서 개선 범위의 변경, 검증 및 조건 충족 후 Merge를 승인한다.

기존 개발은 정상적으로 계속 진행하라.
```

## 원문 2 (9절)

```text
## 9. Continuous Documentation Evolution — 지속적인 문서 자동 최신화

이번 README 및 GitHub Repository 개선은 일회성 작업이 아닌 프로젝트 전체 개발 수명 주기에 적용되는 지속적인 문서 관리 정책으로 운영한다.

현재 P1부터 P2~P7 및 이후 유지보수와 기능 확장까지 동일하게 적용한다.

다음 상황에서 관련 문서의 최신화 필요성을 자동으로 확인하고 반영한다.

- 주요 기능 개발 및 Merge 완료
- 시스템 아키텍처 변경
- 모듈 및 패키지 구조 변경
- Agent Orchestration 및 Runtime Adapter 변경
- AI Provider 추가 또는 변경
- 지원 OS 및 파일시스템 확장
- 설치 및 실행 방법 변경
- 주요 기술 스택 변경
- Phase Gate 완료 및 다음 Phase 진입
- Release 및 버전 변경

### 자동 갱신 대상

- 영어 기준 README
- 한국어, 일본어, 중국어 및 향후 추가되는 다국어 README
- 시스템 아키텍처 다이어그램
- 시스템 및 에이전트 실행 흐름도
- 저장소 디렉터리 구조
- 기능별 구현 상태
- 개발 진행 상황 및 Roadmap
- 지원 플랫폼 및 AI Provider 목록
- 설치 및 실행 가이드
- 관련 아키텍처 및 개발자 문서
- GitHub Repository Description 및 Topics

### 갱신 원칙

영어 README를 기준 문서로 관리하고 주요 내용이 변경되면 관련 다국어 README도 자동으로 갱신한다.

아키텍처 다이어그램과 실행 흐름도는 실제 구현 및 승인된 최신 설계를 기준으로 유지한다.

현재 구현 상태와 목표 아키텍처를 구분하며 계획 단계의 기능을 구현 완료로 표시하지 않는다.

문서 갱신은 관련 기능 개발 PR에 함께 포함하는 것을 기본으로 한다.

단순 커밋, 내부 리팩터링 또는 사용자에게 영향을 주지 않는 변경으로 불필요하게 README 전체를 갱신하거나 별도의 PR을 생성하지 않는다.

문서 변경만을 이유로 이미 검증된 제품 코드의 전체 독립 리뷰를 반복하지 않는다.

기존 품질 기준과 승인 정책을 유지한다.

### 지속 적용

Claude Code, Codex, Antigravity 및 향후 AEOS 내부 Orchestrator가 개발을 수행하는 경우에도 동일하게 적용한다.

세션 재시작, 컨텍스트 압축, 개발 Provider 변경 및 작업 장비 변경 이후에도 지속적으로 적용한다.

관련 내용을 기존 공통 개발 운영 지침과 문서 관리 절차에 최소한으로 반영한다.

사용자의 별도 문서 갱신 지시를 기다리지 않는다.

이번 정책을 위해 새로운 관리 시스템이나 대규모 OPS Task를 개발하지 않으며 기존 제품 개발을 지연시키지 않는다.
```

## 원문 3 (핵심 비전과 프로젝트 정체성)

이 글은 위 둘을 옮긴 뒤에 왔다. 조정 agent가 소유자가 더한 셋째 글이라고 건넨 파일을 byte까지 그대로 옮겼다(76행 4386 byte). 위 첫 문단의 "원문 둘"과 "파일 둘"은 이 글이 오기 전에 쓴 것이고 고치지 않았다. 이 글이 소유자의 것이라는 근거가 조정 agent의 전달뿐이라는 것, 파일을 만들 때 빠진 것이 있는지와 받은 시각을 이 기록의 작성자가 모른다는 것은 이 글에도 같다. 아래에서 이 글의 행은 "원문 3 N행"으로 적는다.

```text
# AEOS 핵심 비전 및 프로젝트 정체성 보완

현재 진행 중인 개발, 테스트, 독립 리뷰, PR 처리 및 Phase 전환 작업을 중단하지 말고 기존 README 개선 및 지속적인 문서 최신화 정책에 다음 내용을 추가 반영한다.

## 1. 프로젝트의 핵심 정체성

AEOS를 단순한 멀티 에이전트 오케스트레이션, 분산 장비 관리 또는 AI 개발 자동화 플랫폼으로 정의하지 않는다.

AEOS의 궁극적인 목표는 사용할수록 개인과 조직의 지식, 경험, 판단 능력 및 소프트웨어 개발 역량이 지속적으로 발전하는 Self-Evolving AI Engineering OS를 구축하는 것이다.

다음 영역을 프로젝트의 핵심 비전으로 명시한다.

- Distributed Multi-Agent Orchestration
- Autonomous Software Engineering
- Adaptive Intelligence
- Self-Evolving Knowledge System
- Personal Intelligence
- Collective Intelligence
- Governed Continuous Self-Improvement

## 2. LLM Wiki를 넘어서는 지식 진화 시스템

초기 설계의 Collective Memory, Self-Evolving Knowledge, Collective Evolution 및 Governed Self-Evolving 관련 정책을 실제 PRD, ADR, 아키텍처 및 로드맵과 대조하여 확인한다.

지식 시스템은 단순한 문서 저장소, RAG 또는 LLM Wiki 수준에 머무르지 않고 다음 방향을 목표로 한다.

- 사용자 및 에이전트의 경험과 작업 결과 축적
- 개인별·팀별·조직별 지식 및 기억 관리
- 성공과 실패 경험의 학습 및 재활용
- 지식의 정확성, 신뢰도, 최신성 평가
- 중복 및 상충하는 지식의 탐지와 검증
- 지식 간 관계 발견 및 재구성
- 기존 지식과 새로운 경험을 결합한 지식 발전
- Skills, Prompt, 개발 정책 및 작업 방식의 지속적인 개선
- 검증된 개인 지식의 권한 기반 조직 지식 공유
- 축적된 지식을 활용한 개인화 및 선제적 지원
- 개선 결과를 다시 평가하고 경험으로 축적하는 순환 구조

자가개선은 무제한적인 자기 수정이 아니라 기존 권한, 검증, 감사, 개인정보 보호 및 Governance 정책의 통제하에서 이루어지는 구조로 표현한다.

## 3. 프로젝트 문서 반영

다음 문서 및 설명에 핵심 비전이 일관되게 나타나도록 개선한다.

- GitHub Repository Description 및 About
- README의 Overview, Vision, Design Philosophy
- Core Features 및 Technical Differentiation
- 전체 시스템 아키텍처
- 지식 및 경험의 축적·검증·진화 흐름도
- 개인 지능 및 집단 지능 아키텍처
- Phase별 로드맵
- 영어 기준 및 모든 기존 다국어 README

README 방문자가 프로젝트 소개 초기부터 AEOS의 핵심 차별점과 장기적인 발전 방향을 이해할 수 있게 구성한다.

현재 구현된 기능과 개발 중인 기능, 미래 목표를 명확히 구분하고 미구현 기능을 구현 완료된 것처럼 표현하지 않는다.

## 4. 지속적인 문서 최신화

기존 Continuous Documentation Evolution 정책에 이 핵심 비전을 포함한다.

향후 P2 및 이후 모든 Phase에서 관련 기능과 아키텍처가 발전할 때 영어 및 다국어 README, 아키텍처, 로드맵을 실제 구현 상태에 맞추어 별도 사용자 지시 없이 갱신한다.

기존 공통 개발 지침 및 문서 관리 정책에 반영하여 세션 재시작 또는 개발 에이전트 변경 이후에도 유지되도록 한다.

## 5. 기존 개발 진행 보장

- 현재 진행 중인 개발을 중단하거나 재시작하지 않는다.
- 기존 P1 수용 기준 및 Phase Gate를 변경하지 않는다.
- 새로운 P1 필수 구현 항목을 추가하지 않는다.
- 기존 품질 및 데이터 유실 방지 기준을 유지한다.
- 기존 설계에 누락되거나 불명확한 부분이 발견되면 해당 근거와 차이를 기록하고 적절한 후속 Phase에서 검토한다.
- 문서 개선은 가능한 경우 별도로 병렬 진행하되 핵심 개발의 병목을 만들지 않는다.
- 기존 PR 처리 및 Phase 전환 절차를 유지한다.

이번 지시의 목적은 새로운 프로젝트 범위를 추가하는 것이 아니라 기존 AEOS의 핵심 비전과 기술적 차별점을 모든 프로젝트 소개 및 문서에 정확하게 표현하고 지속적으로 유지하는 것이다.
```

## 이 지시가 바꾸는 것과 바꾸지 않는 것

- **바꾸는 것 — README와 그 언어**: root의 `README.md`가 영어 기준 문서가 되고("영어를 프로젝트 문서의 기준 언어로 지정한다", 1–8절 83행) 한국어·일본어·중국어 간체 README가 생긴다(87–90행). 자리는 "기존 저장소 문서 구조에 맞춰 일관된 경로"(92행)다: OPS-017은 root의 `README.ko.md`, `README.ja.md`, `README.zh-CN.md`로 정했고(root의 README 옆, 한 가지 이름 규칙) 네 파일 모두 맨 위에 다른 언어로 가는 줄을 둔다(94행). 83행의 "프로젝트 문서의 기준 언어"를 이 작업은 README에 대한 것으로 읽었다: 기존 설계 문서·ADR·기록은 한국어 그대로이고 옮기지 않았다(원문은 README 넷만 "제공한다"고 한다, 85행).
- **바꾸는 것 — 다이어그램**: Mermaid로 아홉 주제(67–75행). "README에 너무 많은 다이어그램을 배치하지 않고"(79행)에 따라 README에는 다섯(전체 아키텍처, Control Plane과 Worker, 설정 동기화, 품질 gate, 로드맵)을 두고 나머지 넷은 새 문서 `docs/architecture/DIAGRAMS.md`에 두었다. 79행은 "기존 아키텍처 문서로 연결한다"고 한다: 기존 `docs/architecture/ARCHITECTURE.md`의 목표 아키텍처 그림은 그대로 두고 연결했고, 그 문서에 없는 그림을 넣을 자리로 문서 하나를 더했다(승인된 문서의 본문을 고치지 않으려고). 지금의 구현과 목표를 가르는 것(77행)은 점선과 "planned" 표시로 했다.
- **바꾸는 것 — GitHub About**: "Repository Description 및 Topics 변경은 이번 요청의 승인 범위에 포함한다"(114행). 이것은 저장소의 파일이 아니라 GitHub의 설정이다. OPS-017의 변경(파일)은 그것을 바꾸지 않는다: 제안을 보고하고, 적용은 조정 agent의 일이다. Homepage는 "실제 존재하는"(108행) 공식 문서 site가 없어 제안하지 않는다.
- **바꾸는 것 — 문서의 최신화가 계속 적용되는 규칙이 된다(9절)**: "일회성 작업이 아닌 프로젝트 전체 개발 수명 주기에 적용되는 지속적인 문서 관리 정책"(9절 3행), "현재 P1부터 P2~P7 및 이후 유지보수와 기능 확장까지"(5행). 확인하는 때 열(9–18행), 최신으로 두는 것 열하나(22–32행), 원칙(36–48행), 적용 범위(52–60행). 반영하는 자리는 원문이 정했다: "관련 내용을 기존 공통 개발 운영 지침과 문서 관리 절차에 최소한으로 반영한다"(56행). 공통 개발 운영 지침은 `AGENTS.md`이고 거기에 절 하나를 더한다. 문서 관리 절차는 `docs/specifications/SDLC.md`의 "Living spec" 문단이고 거기에는 AGENTS.md의 그 절을 가리키는 한 줄만 둔다(같은 글을 두 곳에 두지 않는다). 1–8절 100행("번역본도 함께 갱신하도록 기존 문서 관리 절차에 반영한다")도 그 한 줄이 맡는다.
- **바꾸지 않는 것**: 제품 기능, 기존 아키텍처, 구현 동작, Phase gate, 품질 정책(1–8절 7행). 저장소 공개 범위, GitHub 권한, 보호 규칙, license 정책(116행). license는 정해지지 않았으므로 고르지 않고 license badge도 붙이지 않는다(144행). P1 gate의 조건("이번 문서 개선을 P1 Gate의 새로운 필수 조건으로 추가하지 않는다", 160행)과 우선순위("P1 Gate 완료와 P2 진입이 계속 최우선 목표다", 154행). merge의 조건("기존 품질 및 조건부 Merge 정책을 적용하되", 164행)과 "기존 품질 기준과 승인 정책"(9절 48행). 진행 중인 개발은 멈추지 않는다(1–8절 3행, 152행, 168행).
- **읽으면서 걸린 것 1 — "새로운 운영 정책을 만들지 않는다"(1–8절 162행)와 9절**: 9절은 스스로를 "지속적인 문서 관리 정책"(3행)이라고 부른다. 9절이 뒤에 온 글이고, 범위를 "최소한으로 반영한다"(56행)와 "새로운 관리 시스템이나 대규모 OPS Task를 개발하지 않으며 기존 제품 개발을 지연시키지 않는다"(60행)로 좁혔다. 그래서 기존 지침에 절 하나와 가리키는 한 줄을 더하는 것으로 읽었다. 새 절차 문서, 검사 도구, script, task는 만들지 않았다.
- **읽으면서 걸린 것 2 — AGENTS.md는 gate 파일이다**: AGENTS.md의 "조건을 채워도 명시 승인이 필요한 변경"에 AGENTS.md 자신이 들어 있다. 9절 56행은 그 지침에 반영하라고 하고 1–8절 166행은 "문서 개선 범위의 변경, 검증 및 조건 충족 후 Merge를 승인한다"고 한다. 이 둘이 AGENTS.md의 그 hunk에 대한 명시 승인에 해당하는지는 이 기록의 작성자가 정하지 않는다. AGENTS.md의 변경은 별도 commit 하나로 두어 소유자가 그 hunk만 볼 수 있게 했다. 그 변경은 더하기뿐이다: 기존 줄을 고치거나 옮기거나 지우지 않았고, 어느 agent의 권한도 넓히는 문장을 넣지 않았다.
- **읽으면서 걸린 것 3 — "자동으로"**(9절 7행 "자동으로 확인하고 반영한다", 36행 "자동으로 갱신한다"): 개발하는 agent가 그 기능의 PR에서 문서를 함께 고친다는 뜻으로 읽었다("문서 갱신은 관련 기능 개발 PR에 함께 포함하는 것을 기본으로 한다", 42행. "사용자의 별도 문서 갱신 지시를 기다리지 않는다", 58행). 자동화 도구를 만든다는 뜻으로 읽지 않았다(60행).
- **읽으면서 걸린 것 4 — GitHub Description과 Topics가 최신으로 두는 것에 들어 있다**(9절 32행): 1–8절 114행의 승인은 "이번 요청"의 것이다. 뒤의 변경에 다시 승인이 필요한지는 원문이 말하지 않는다. AGENTS.md의 절은 9절의 목록대로 그것을 적되 1–8절 116행의 제한(공개 범위, 권한, 보호 규칙, license 정책은 바꾸지 않는다)을 함께 적었다. 이 항목이 저장소 설정을 바꾸는 근거로 얼마나 넓게 쓰이는지는 소유자가 정할 일이다.
- **읽으면서 걸린 것 5 — 리뷰의 범위**: "문서 변경만을 이유로 이미 검증된 제품 코드의 전체 독립 리뷰를 반복하지 않는다"(9절 46행)와 "제품 코드의 불필요한 전체 재리뷰를 발생시키지 않는다"(1–8절 164행)는 문서의 변경을 리뷰하지 않는다는 말이 아니다. 독립 리뷰 둘과 merge 조건은 그대로다(9절 48행): 줄이는 것은 문서만 바뀐 diff 때문에 제품 code 전체를 다시 리뷰하는 일이다.
- **정확성의 기준**(원문 1의 7절): "실제 존재하는 파일, 명령어, 설치 절차, 링크 및 기술 스택만 기술한다"(134행). 상태 표기 다섯(138–142행). "현재 Phase와 개발 진척률이 실제 저장소 상태와 일치하도록"(146행). "아직 구현되지 않은 기능을 구현 완료된 것처럼 작성하지 않는다"(26행). Reference 다섯은 "실제 분석, 채택 및 반영 기록을 근거로"(128행) 쓰고 "직접적인 기술 채택과 설계상 참고를 구분한다"(130행): 저장소의 기록(`docs/architecture/REFERENCE_ANALYSIS.md`, `docs/architecture/COMMAND_CENTER_GAP.md` 5–6절, ADR-039)에는 직접적인 기술 채택이 없으므로 README는 그렇게 적는다.

## 원문 3이 바꾸는 것과 바꾸지 않는 것

- **바꾸는 것 — 문서가 프로젝트를 소개하는 방식**: "AEOS를 단순한 멀티 에이전트 오케스트레이션, 분산 장비 관리 또는 AI 개발 자동화 플랫폼으로 정의하지 않는다"(원문 3 7행). 목표는 9행, 핵심 비전의 일곱 영역은 13–19행, 반영할 곳 여덟은 45–52행이다. OPS-017은 README 네 언어의 첫 문단과 Project Overview, 새 절 Vision과 Technical Differentiation, Design Philosophy의 한 항목, System Architecture의 그림과 글, Development Roadmap의 한 문단을 고쳤고 `docs/architecture/DIAGRAMS.md`에 10절(지식과 경험의 흐름)과 11절(개인 지능과 집단 지능)을 더했다. GitHub Description과 Topics(45행)는 저장소의 파일이 아니므로 제안을 보고한다: 적용은 조정 agent의 일이다.
- **바꾸는 것 — 문서 최신화 규칙에 비전이 들어간다**(60–64행): AGENTS.md의 "문서의 지속 최신화"에 한 항목을 더한다(더하기만, 별도 commit). AGENTS.md는 gate 파일이므로 위 "읽으면서 걸린 것 2"가 그대로 적용된다.
- **바꾸지 않는 것**: 진행 중인 개발(68행), P1 수용 기준과 Phase gate(69행), "새로운 P1 필수 구현 항목을 추가하지 않는다"(70행), 품질과 데이터 유실 방지 기준(71행), PR 처리와 Phase 전환 절차(74행). "이번 지시의 목적은 새로운 프로젝트 범위를 추가하는 것이 아니라"(76행). 그래서 이 변경은 문서뿐이다: PRD, 명세, ADR, 정책, 로드맵, acceptance case, task 목록은 고치지 않았다. 아래 표의 차이도 그 문서들을 고쳐서 닫지 않는다.
- **표현의 기준**: "현재 구현된 기능과 개발 중인 기능, 미래 목표를 명확히 구분하고 미구현 기능을 구현 완료된 것처럼 표현하지 않는다"(56행). README는 일곱 영역마다 상태와 Phase를 붙였고 P0–P1의 기반 말고는 모두 계획이라고 적었다. "자가개선은 무제한적인 자기 수정이 아니라"(39행)는 EVOLUTION 명세 2행과 5행, POL-027의 문장으로 적었다.
- **읽으면서 걸린 것 6 — 영역의 이름**: 일곱 영역의 영어 이름과 "Self-Evolving AI Engineering OS"는 이 지시 전의 저장소에 없다(`032cbfa`에서 `*.md`, `*.yaml`, `*.json`, `*.csv`를 검색했다). 설계는 그 내용을 정책의 이름(POL-009·POL-010, POL-021, POL-013–POL-015, POL-017, POL-027)으로 가지고 있다. README는 소유자의 이름을 쓰고 옆에 설계의 근거를 적었다. 정책의 이름과 문장은 바꾸지 않았다.
- **읽으면서 걸린 것 7 — "개발 정책"의 개선**(34행): 34행은 "Skills, Prompt, 개발 정책 및 작업 방식의 지속적인 개선"을 지식 시스템의 방향으로 든다. EVOLUTION 명세 2행의 진화 범위는 agent role, skill, prompt, memory indexing, routing weights, plan strategies이고, 같은 행이 "Do not self-edit policy gates, quotas, audit or release validity"라고 한다. 정책의 변경은 ADR과 승인이다(AGENTS.md 2행). 39행의 "기존 권한, 검증, 감사, 개인정보 보호 및 Governance 정책의 통제하에서"와 함께 읽어 README는 정책을 자동 진화의 범위 밖으로 적었다. 시스템이 정책의 개선을 제안하는 것까지를 뜻하는지는 원문이 말하지 않는다: 아래 표의 7번이다.

### 기존 설계와의 차이 (원문 3 72행)

"기존 설계에 누락되거나 불명확한 부분이 발견되면 해당 근거와 차이를 기록하고 적절한 후속 Phase에서 검토한다"(72행)에 따른 기록이다. 대조한 것: 정책 서른(`policies/POLICY_REGISTRY.yaml`, `docs/PROJECT_CONSTITUTION.md`), `docs/PRD.md`, `docs/specifications/`의 KNOWLEDGE·EVOLUTION·TENANT·EVALUATION·SDLC·ORCHESTRATION, `docs/architecture/ARCHITECTURE.md`, `docs/ROADMAP.md`, `docs/TASK_CATALOG.md`, ADR-003, ADR-020. 일곱 영역 가운데 넷(Distributed Multi-Agent Orchestration, Autonomous Software Engineering, Self-Evolving Knowledge System, Governed Continuous Self-Improvement), 열한 방향 가운데 셋(27행 경험과 작업 결과의 축적, 30행 정확성·신뢰도·최신성의 평가, 31행 중복·상충의 탐지와 검증), 39행의 통제는 기존 설계에 있다. 선제적 지원(36행)도 있다(POL-017, EVOLUTION 3행). 아래는 없거나 다르게 적힌 것이다. "검토할 Phase"는 이 기록의 작성자가 로드맵의 범위에 맞추어 고른 제안이고 결정이 아니다. P1에 더하는 것은 없다.

| # | 원문 3의 항목 | 기존 설계에 있는 것 | 차이 | 검토할 Phase |
|---|---|---|---|---|
| 1 | Adaptive Intelligence (15행) | POL-006(결과 학습), POL-011, POL-016, ORCHESTRATION 6행의 점수, EVALUATION 2행의 layer 6 | 하나의 영역으로 정의되어 있지 않다. "판단 능력"(9행)이 자라는 것을 요구로 적은 문장이 없다 | P3 (routing과 평가), P6 |
| 2 | Personal Intelligence (17행), 개인화 (36행) | POL-013(사용자 학습, 개인/팀 기억), KNOWLEDGE 4행(preference 기억, user correction supersedes), TENANT 2행(기본 개인 tenant), PRD 9행 | 선호와 학습의 기억이 지원을 개인에 어떻게 맞추는지의 명세가 없다 | P4 (기억), P6 (능동 실행) |
| 3 | Collective Intelligence (18행), 개인별·팀별·조직별 기억 (28행) | POL-013은 개인과 팀의 기억을 든다. TENANT 2행에 Organization→Team 계층이 있다. KNOWLEDGE의 범위는 tenant scope다 | 팀 기억의 범위가 KNOWLEDGE 명세에 없다. 조직 기억은 이름이 없다. 팀에서 조직으로 올리는 절차가 없다 | P4 (P4-002), P7 (P7-001) |
| 4 | 성공과 실패 경험의 학습 및 재활용 (29행) | POL-006, KNOWLEDGE 3행(Issue, Fix, SOLVES, CAUSED_BY, LEARNED_FROM), ROADMAP 40행과 50행, SELF_DEVELOPMENT_RUNBOOK 49행과 51행 | 이 저장소 자신의 개발에 대해서는 적혀 있다(ADR-020, runbook). 제품의 지식 명세에는 성공과 실패의 구분과 재활용의 규칙이 없다 | P4, P6 |
| 5 | 지식 간 관계 발견 및 재구성 (32행) | KNOWLEDGE 2행(후보 사실과 entity의 추출), 3행(종류가 정해진 edge, 출처·confidence·validity, 수동 수정의 version) | 이미 있는 지식 사이에서 새 관계를 찾는 것과 재구성은 명세에 없다 | P4 (P4-004) |
| 6 | 기존 지식과 새로운 경험을 결합한 지식 발전 (33행) | KNOWLEDGE 3행의 SUPERSEDES, 2행의 publish version, 4행의 user correction supersedes, POL-014(stale 표기와 재생성), ROADMAP 50행(memory learning) | 결합하는 단계가 명세에 없다 | P4, P6 |
| 7 | 개발 정책의 개선 (34행) | EVOLUTION 2행의 범위(agent role, skill, prompt, memory indexing, routing weights, plan strategies)와 "Do not self-edit policy gates, quotas, audit or release validity" | 다르게 적혀 있다: 정책은 진화의 범위 밖이고 ADR과 승인으로 바뀐다. 제안까지를 뜻하는지 원문이 말하지 않는다 | P6 (자체 개발은 P5) |
| 8 | 검증된 개인 지식의 권한 기반 조직 공유 (35행) | TENANT 3행(분류·출처·license·review를 갖춘 명시적 export/import, approved sharing record), POL-026(공유 승인) | 권한은 있다. 검증을 공유의 조건으로 적은 문장은 없다(review는 있다). PRD 10행은 관리자가 기업 tenant에서 개인 기억의 공유를 금지하는 경우를 든다 | P4, P7 |
| 9 | 개선 결과를 다시 평가하고 경험으로 축적하는 순환 (37행) | EVOLUTION 2행의 상태, EVALUATION 4행(후보의 평가)과 2행의 layer 6, SDLC 2행(observe→knowledge), POL-021(배포→학습) | 후보의 평가는 있다. 평가한 결과를 다시 경험으로 저장한다는 것은 이 저장소 자신의 개발에 대해서만 적혀 있다(SELF_DEVELOPMENT_RUNBOOK 49–51행) | P6 |

`docs/architecture/DIAGRAMS.md`의 10절과 11절은 이 표의 2·3·5·6·8·9번에 해당하는 곳을 "not yet specified"로 표시해 그렸다.

### 덧붙임 (2026-12-26, 2차 독립 리뷰 뒤) — 위 읽기와 표의 정정

위의 글과 표는 고치지 않고 여기에 더한다. 아래와 위가 다르면 아래가 맞다. 소유자의 원문 셋은 그대로다.

- **"바꾸지 않는 것"의 정정**: 위에서 "PRD, 명세, ADR, 정책, 로드맵, acceptance case, task 목록은 고치지 않았다"고 적은 것은 제품 요구에 대한 말이다. 이 pull request 전체로 보면 `docs/specifications/SDLC.md`에 한 줄(6행)이 더해져 있다: 1차 때 넣은, 문서 최신화 규칙이 AGENTS.md에 있다고 가리키는 문장이다. 명세의 제품 요구와 gate 기준, PRD, ADR, 정책, 로드맵, acceptance case, task 목록은 바뀌지 않았다.
- **표 3번의 정정**: "팀에서 조직으로 올리는 절차가 없다"는 원문 3이 요구한 것이 아니다. 원문 3이 드는 것은 "개인별·팀별·조직별 지식 및 기억 관리"(28행)와 "검증된 개인 지식의 권한 기반 조직 지식 공유"(35행)다. 팀에서 조직으로의 승격은 이 기록의 작성자가 더한 추론이었으므로 차이로 세지 않는다. 3번의 차이는 둘이다: 팀 기억의 범위가 KNOWLEDGE 명세에 없다, 조직 기억은 어느 문서에도 이름이 없다. TENANT 3행이 적는 공유는 personal과 enterprise 기억 사이의 것이고, enterprise의 어느 범위(팀, 조직)가 받는지는 적지 않는다.
- **표 7번의 정정**: "자체 개발은 P5"는 정확하지 않다. 이 저장소의 자체 개발은 P4-000에서 시작한다(ROADMAP 40행, EVOLUTION 5행: separate worktree, no live credentials, external CI, protected branch independent approval). canary와 production 승격이 P5다. POL-027의 최초 도입 Phase는 P5로 적혀 있다.
- **표 9번의 정정**: "기존 설계에 있는 것"에 더한다 — KNOWLEDGE 3행의 entity 종류 Evaluation과 Skill, edge LEARNED_FROM과 VERIFIED_BY. EVOLUTION 2행의 version이 갖는 evidence와 evaluation refs. "이 저장소 자신의 개발에 대해서만 적혀 있다(SELF_DEVELOPMENT_RUNBOOK 49–51행)"는 지나친 말이었다: 그 runbook의 31행(단계 14)과 49–51행이 적는 것은 개발 결과의 기록이 P4에서 기억과 지식으로 쌓이고 P6에서 평가된다는 것이고, 개선을 평가한 결과를 다시 경험으로 저장한다는 문장은 거기에도 없다. 이것들은 그 순환의 부분적인 기반이다. 없는 것은 그 순환을 적은 문장이다.
- **더하는 행 (36행의 선제적 지원)**: 위에서 "선제적 지원(36행)도 있다(POL-017, EVOLUTION 3행)"고 적었다. 있는 것은 목표·event·일정에서 시작하는 능동 실행 scheduler다. 36행은 "축적된 지식을 활용한" 지원을 말하는데, 능동 실행이 저장된 지식을 쓴다는 문장은 명세에 없다. 차이로 더한다: 검토를 제안하는 Phase는 P6.
- **문서에서 구분한 방식**: README(네 언어)의 Technical Differentiation을 둘로 나누었다. "Specified in the design"에는 명세나 정책이 적고 있는 것만 두고 상태(Planned)와 로드맵·task 목록의 Phase를 적었다. "Direction awaiting specification"에는 이 표의 차이를 두었고 상태와 일정이 없다: 마지막 열은 "검토를 제안하는 Phase"이며 약속도 로드맵의 일부도 아니라고 적었다. Vision 표도 "명세된 것"과 "명세를 기다리는 것"을 다른 열로 나누었다. `docs/architecture/DIAGRAMS.md` 10절과 11절에서는 어떤 명세도 적지 않는 화살표(팀 기억과 조직 기억에서 진화로 가는 것, 팀에서 조직으로의 승격)를 뺐고, 원문 3이 방향을 말하는 것(32·33·36·37행, 28·35행)만 "not yet specified"로 표시해 남겼다. 10절의 출처 metadata(consent, scope, licence, classification)는 KNOWLEDGE 2행이 적는 기록 항목이며 gate로 그리지 않았다. 위 표 아래의 문장("10절과 11절은 이 표의 2·3·5·6·8·9번에 해당하는 곳을 … 표시해 그렸다")은 이 문단으로 바꾸어 읽는다.
- **(2026-12-26, 3차 독립 리뷰 뒤) "표 7번의 정정"의 보충**: 위에서 "이 저장소의 자체 개발은 P4-000에서 시작한다"고 적은 것을 정확히 한다. P4-000은 이 저장소를 관리 대상 project로 등록하고 Multi-AI 개발 절차를 켜는 task이고, P4-000 자체는 전환 전의 방식(AGENTS.md "운영 방식")으로 한다. 자체 개발 절차는 P4-000이 끝난 뒤부터 쓴다(ADR-020 결정 3과 결정 6의 주, DEVELOPMENT_TRANSITION.md 74행, SELF_DEVELOPMENT_RUNBOOK 3행).
- **(2026-12-26, 3차 독립 리뷰 뒤) "문서에서 구분한 방식"의 보충**: 개인 기억과 기업 기억 사이의 export/import 공유는 명세되어 있다(TENANT 3행, POL-026). 그러나 로드맵과 task 목록의 어느 줄도 그 구현 Phase를 배정하지 않는다: POL-026의 최초 도입 Phase는 P0이고, ROADMAP 36–37행과 TASK_CATALOG 47–52행(P4의 task)은 그 공유를 들지 않는다. README가 2차 리뷰 뒤에 그 행에 적은 "P4"는 이 기록의 작성자의 추론이었다. README(네 언어)의 그 행과 Collective Intelligence 행, `docs/architecture/DIAGRAMS.md` 색인의 11번은 상태를 Planned로 두고 그 공유의 Phase는 로드맵과 task 목록에 배정되어 있지 않다고 적는다. 기억의 P4와 집단 진화의 P6은 그대로다. 위에서 "상태(Planned)와 로드맵·task 목록의 Phase를 적었다"고 한 것은 "Phase는 로드맵이나 task 목록이 배정한 경우에만 적었다"로 읽는다.
