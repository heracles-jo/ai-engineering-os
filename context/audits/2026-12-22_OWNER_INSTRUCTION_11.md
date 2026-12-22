# 소유자 지시 11–18 (2026-12-22): 두 번째 Mac과 여러 provider의 병렬 개발

소유자가 같은 날 차례로 준 지시 여덟의 요지다. **접속 주소·계정·SSH 명령은 지시에 있었지만 여기에 옮기지 않았다**: 지시 자체가 "GitHub Public 저장소에 내부 IP, 사용자 계정, SSH 접속 정보 및 개인 환경정보를 기록하지 않는다"고 했다. 그 밖의 문장은 지시의 글 그대로다.

## 11. 추가 개발 및 테스트 환경 제공 — Remote Mac mini
- "해당 Mac mini를 AEOS 프로젝트의 추가 개발 및 테스트 환경으로 활용하는 것을 승인한다." (macOS, Apple Silicon ARM64, SSH)
- 쓰임: 실제 다중 PC 환경 검증, Control Plane과 Worker 간 통신, Worker 등록 및 인증, 설정 및 Workspace 동기화, 네트워크 단절 및 재접속, Message Replay 및 인증서 갱신, gRPC 및 WSS, 실제 macOS ARM64 호환성, 분산 환경 Integration Test, 독립적인 Build 및 Test, 향후 Multi-Agent 분산 실행 환경 검증.
- 원칙: "기존에 설치된 개발 도구를 우선 활용한다. 프로젝트 전용 작업 디렉터리를 분리하여 사용한다. 기존 사용자 파일과 실행 중인 서비스는 보존한다. 기존 Docker Container 및 다른 프로젝트에 영향을 주지 않는다. 운영 데이터 대신 격리된 테스트 데이터를 사용한다. 시스템 전역 설정 변경, 관리자 권한 사용, 신규 인증정보 등록은 별도 승인 없이 수행하지 않는다. SSH 인증정보, API Key 및 개인 인증정보를 복사하지 않는다. … 기존 GitHub-hosted Runner 정책은 그대로 유지한다. Mac mini를 GitHub Self-hosted Runner로 재등록하지 않는다."
- "기존에 두 번째 물리 장비 부재를 이유로 BLOCKED 또는 미검증 상태인 Task가 있다면 다시 확인하고 실제 환경에서 검증하라." "별도의 인프라 구축 프로젝트를 시작하거나 기존 개발 우선순위를 변경하지 않는다."

## 12. Additional Remote Development Environment Information
- 그 Mac에 Claude Code, OpenAI Codex CLI, Google Antigravity CLI가 설치되어 있다. "기존 설정 및 인증 상태를 유지하고 불필요하게 재설치하거나 재인증하지 마라."
- 쓰임에 더해진 것: 독립적인 원격 병렬 개발, 별도 Git Worktree 기반 기능 구현, 독립 코드 리뷰 및 교차 검증.
- 원칙: "기존 ADR-027의 독립 리뷰 정책 유지 / 기존 AI Provider 승인 범위 유지 / Antigravity CLI는 승인된 역할과 범위에서만 활용 / 동일 Task 중복 구현 금지 / 동일 브랜치 동시 수정 금지 / 불필요한 AI 호출 및 Token 소비 방지 / API Key 방식으로 임의 전환 금지 / 인증정보 및 설정 파일의 장비 간 임의 복사 금지 / 내부 IP 및 접속 정보의 Public 저장소 기록 금지"
- "기존 AEOS 제품 아키텍처와 Q1~Q30 설계 결정, Phase별 로드맵은 변경하지 않는다. SSH는 개발 및 장비 관리 목적으로만 사용하고, AEOS Worker의 실제 통신은 기존 제품 설계를 따른다."

## 13. Remote Parallel Development — Mac mini 활용 확대
- "기존에 제공한 Mac mini를 현재 P1 단계부터 실제 병렬 개발 장비로 활용하는 것을 승인한다." "Mac mini의 AI CLI를 SSH를 통해 실제로 실행하고 독립적인 개발 Task를 위임할 수 있다."
- "각 장비는 독립적인 Git Clone 또는 Worktree와 서로 다른 작업 브랜치를 사용한다. GitHub를 통해 변경사항을 공유하고 최종 Merge는 총괄 Claude Code가 조율한다."
- "초기 동시 구현 Task는 전체 장비 합산 2개 / 안정적으로 동작하면 최대 3개 / … 추가 유료 API 사용 금지 / 기존 인증정보 복사 및 노출 금지 / … 기존 ADR-027 독립 리뷰 정책 유지 / Antigravity는 기존 승인 범위에서 활용"
- "자체 Orchestrator 개발을 앞당겨 구현하지 않는다. 별도의 원격 관리 시스템 개발을 시작하지 않는다. 불필요한 신규 OPS Task를 생성하지 않는다."

## 14. Multi-Provider Development Environment Update
- "현재 P1 단계부터 위 두 장비와 세 가지 AI CLI를 외부 개발 도구로 활용하는 것을 승인한다. Claude Code가 전체 개발을 총괄하면서 Codex CLI와 Antigravity CLI에도 독립적인 구현, 테스트, 분석 및 추가 검증 작업을 분배할 수 있다."
- "총괄 Orchestrator 1개 / 독립적인 구현 Agent 최대 3개 / 필요에 따른 독립 Review 및 Test Agent"
- "기존 ADR-027의 필수 교차 리뷰 정책 유지 / Antigravity의 추가 검토로 필수 리뷰를 대체하지 않는다. / 구현에 참여한 Agent의 독립 승인 금지 / 기존 인증 방식 유지 / 임의의 유료 API 전환 금지 / 인증정보 복사 및 노출 금지 / … 기존 GitHub-hosted Runner 유지"

## 15. Claude Code Authentication Status Update
- "기존 로그인 상태를 그대로 활용하고 인증정보 복사, 불필요한 재로그인, API Key 방식으로의 임의 전환은 수행하지 않는다."

## 16. Lightweight Agent Health Check & Recovery
- 실행한 agent마다 상태를 추적하고 약 3분 간격 또는 단계 전환 때 가볍게 점검한다. 10분 무진전이면 지연 확인, 20분이면 상세 진단. 자동 복구는 같은 장애에 최대 2회. "무조건적인 프로세스 강제 종료는 금지한다."
- "별도의 Watchdog 시스템, 관리 서버, 데이터베이스, 신규 Dashboard 또는 신규 OPS 프로젝트를 개발하지 마라."

## 17·18. Remote AI Development Environment — Authentication Verified (두 번)
- "사용자가 Mac mini의 AI CLI 인증을 완료하고 세 가지 Provider의 정상 로그인 상태를 확인했다." 원격 실행은 소유자가 정한 꼴(login shell `zsh -lic` 안에서 CLI를 부른다)로 한다. "기존 인증 설정, SSH 설정, Shell 설정 및 Keychain 설정을 변경하지 않는다. 불필요한 재로그인 및 재설치를 수행하지 않는다."
- "각 원격 CLI의 실제 비대화형 작업 실행 가능 여부를 최소한의 작업으로 검증한다. 정상 실행이 확인되면 즉시 독립적인 개발 Task를 할당한다." "단순 리뷰와 테스트뿐만 아니라 독립적인 실제 기능 구현에도 원격 AI를 적극적으로 활용하라."

## 이 지시들이 바꾸지 않는 것 (지시의 글)
정책 30개, 제품 아키텍처와 Phase 로드맵, ADR-027의 독립 리뷰, Development First, 자동 merge의 조건, GitHub-hosted runner. P2 진입은 여전히 사람의 gate 승인이다.

## 적용한 것 (2026-12-22 현재, orchestrator의 기록)
- 두 번째 Mac에서: 실제 Mac 두 대 smoke의 Worker B, Codex CLI의 구현 실행(P1-GATE 후속, 전용 clone과 branch `agent/P1-GATE-2`), sandbox 밖의 smoke 실행. 그 Mac에서는 GitHub에 push하지 않았다(자격을 등록하지 않았다): orchestrator가 SSH로 가져와 push했다.
- 지시 17 전에는 그 Mac의 Claude Code와 Antigravity CLI가 SSH session에서 로그인되지 않은 것으로 나와 쓰지 않았다(다시 로그인시키지 않았다).
- 지시 17 뒤: 소유자가 정한 실행 꼴로 세 CLI 모두 로그인 상태였고, 한 단어를 답하게 하는 호출로 Claude Code와 Antigravity CLI의 비대화형 실행을 확인했다. **Claude Code의 비대화형 실행은 `-p`다.** CLAUDE.md는 `-p`를 기본 비활성으로 두는데, orchestrator는 지시 17의 "각 원격 CLI의 실제 비대화형 작업 실행 … 즉시 독립적인 개발 Task를 할당한다"를 그 Mac에서의 `-p` 사용에 대한 소유자의 명시 지시로 읽었다(orchestrator의 해석이다: 소유자가 달리 정하면 그에 따른다). CLAUDE.md의 기본값은 바꾸지 않았고, 권한 승인 우회 option은 쓰지 않았다(허용할 도구를 실행마다 적어 준다).
- 전용 directory에 둔 것: 저장소 clone, gitleaks binary 하나(통합 test가 요구한다), test용 PostgreSQL image. 시스템 설정, keychain, 기존 process와 container는 건드리지 않았다.
