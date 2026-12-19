# 프로젝트 헌법 v1.0 — 2026-12-19

사용자가 선택한 정책이 최상위 제품 요구사항이다. 정책 변경은 ADR와 사용자 승인으로 관리한다. 상세 기본값은 제안이며 실행 권한을 부여하지 않는다.

## POL-001 / Q1. 개인용으로 시작하고 기업용으로 확장
- 실현 요구: 개인 기본 Tenant를 자동 생성하고 기업 조직 및 권한 경계를 최초 스키마에 반영
- 검증: 개인 설치 후 별도 조직 활성화 시 개인 데이터가 노출되지 않는다
- 최초 도입: P0 · [명세](specifications/TENANT.md)

## POL-002 / Q2. Hybrid Deployment
- 실현 요구: Compose Control Plane + Native Worker, 기업 Helm/Kubernetes 선택; 외부 의존성 옵션화
- 검증: 로컬 설치와 별도 Worker 연결, 설정 기반 배포 검증
- 최초 도입: P1 · [명세](specifications/DEPLOY.md)

## POL-003 / Q3. 전문 저장소 분리 구성
- 실현 요구: PostgreSQL 원본 상태, Git 설정, Object 원문; Neo4j/Qdrant/Redis 및 분석 저장소는 단계적으로 도입
- 검증: 저장소 Adapter 시험 및 파생 인덱스 재구축
- 최초 도입: P0 · [명세](specifications/DATA.md)

## POL-004 / Q4. Hybrid Network
- 실현 요구: Worker outbound mTLS 스트림, LAN/VPN/원격; 인증된 WS fallback
- 검증: NAT 뒤 연결 및 재연결; 인증서 폐기 후 접속 실패
- 최초 도입: P1 · [명세](specifications/WORKER.md)

## POL-005 / Q5. 정책 기반 통합 인증 프로필 관리
- 실현 요구: OAuth 공식 로그인 로컬 보존, API key vault reference, 지원 매트릭스; 무단 전환 금지
- 검증: OAuth 원문이 중앙·로그·Git에 없고 인증 미지원 실행 차단
- 최초 도입: P2 · [명세](specifications/RUNTIME.md)

## POL-006 / Q6. Adaptive Optimization
- 실현 요구: 작업/예산/품질/시간/가용성으로 후보 점수 및 결과 학습; 정책 필터 우선
- 검증: 제약 충족 후보만 배치하고 평가 실패 시 대안 제안
- 최초 도입: P3 · [명세](specifications/ORCHESTRATION.md)

## POL-007 / Q7. Intelligent Hybrid Workspace
- 실현 요구: 로컬/원격/격리 실행; Git worktree와 자원/OS/데이터 위치 고려
- 검증: 동시 작업 충돌 격리, 경로·symlink 탈출 거부
- 최초 도입: P3 · [명세](specifications/SDLC.md)

## POL-008 / Q8. 전체 설정 동일 동기화
- 실현 요구: 동일 tenant/user 범위 공통 논리 설정의 전 PC 수렴; 인증 비밀과 기기 경로 제외; adapter 변환
- 검증: 두 PC 양방향 변경 비교 및 충돌 표시, 동일 revision 확인
- 최초 도입: P1 · [명세](specifications/SYNC.md)

## POL-009 / Q9. Hybrid Agent Lifecycle
- 실현 요구: 템플릿·상시·임시 Agent 구성, lease 및 lifecycle 종료, 지식 보존
- 검증: 임시 팀 해체 후 결과/기억 유지 및 권한 폐기
- 최초 도입: P3 · [명세](specifications/ORCHESTRATION.md)

## POL-010 / Q10. Adaptive Hybrid Orchestration
- 실현 요구: 정적 DAG와 동적 계획 보완, 모델·추론·runtime·worker 정책 기반 선택
- 검증: 동적 재계획에도 DAG 순환·중복 부작용 없음
- 최초 도입: P3 · [명세](specifications/ORCHESTRATION.md)

## POL-011 / Q11. Adaptive Autonomy
- 실현 요구: 위험·예산에 따라 자동/승인/차단; 권한 상승 금지
- 검증: 고위험 작업 승인 없이는 실행 불가
- 최초 도입: P3 · [명세](specifications/SECURITY.md)

## POL-012 / Q12. Adaptive Hybrid Harness
- 실현 요구: 공통 이벤트/툴/권한/상태 계약, native CLI/공식 SDK 차이 유지
- 검증: 서로 다른 어댑터가 동일 계약 및 중단 semantics 통과
- 최초 도입: P2 · [명세](specifications/RUNTIME.md)

## POL-013 / Q13. Adaptive Collective Memory
- 실현 요구: 작업 기억, 사용자 학습, 개인/팀 기억; provenance·검증·삭제 추적
- 검증: 기억 검색 출처 표시 및 tenant 필터 검증
- 최초 도입: P4 · [명세](specifications/KNOWLEDGE.md)

## POL-014 / Q14. Self-Evolving Knowledge Engineering
- 실현 요구: 소스·diff·학습자료 수집, ontology/wiki/vector 생성 및 검증
- 검증: 원본 갱신시 파생 지식 stale 표기/재생성
- 최초 도입: P4 · [명세](specifications/KNOWLEDGE.md)

## POL-015 / Q15. Adaptive Collective Evolution
- 실현 요구: Skill/전략/팀 조합 후보 버전 평가 및 승격/롤백
- 검증: 회귀 후보는 승격 거부, 안정 버전 복원
- 최초 도입: P6 · [명세](specifications/EVOLUTION.md)

## POL-016 / Q16. Adaptive Multi-Layer Evaluation
- 실현 요구: 작업/코드/agent/팀/모델/지식/비용 평가; 독립 검증과 holdout
- 검증: 정책 위반 또는 테스트 실패 결과 merge 차단
- 최초 도입: P3 · [명세](specifications/EVALUATION.md)

## POL-017 / Q17. Adaptive Proactive Agent
- 실현 요구: 이벤트/스케줄/목표에 기반한 제한적 배경 실행; budget 및 중복 방지
- 검증: idle 상태 LLM 호출 없음, 중지·예산 초과 처리
- 최초 도입: P6 · [명세](specifications/EVOLUTION.md)

## POL-018 / Q18. Adaptive Task Continuity
- 실현 요구: 체크포인트/작업 상태 기반 인계, worker fencing 및 불확실 부작용 확인
- 검증: Worker kill 후 새 attempt, 같은 부작용 두 번 실행하지 않음
- 최초 도입: P3 · [명세](specifications/CONTINUITY.md)

## POL-019 / Q19. Adaptive Zero Trust Security
- 실현 요구: 신원·최소권한·격리·데이터 등급·감사; 고위험 승인
- 검증: 권한 위조·교차 tenant·secret 전송 모두 거부
- 최초 도입: P0 · [명세](specifications/SECURITY.md)

## POL-020 / Q20. Adaptive AI Resource Optimization
- 실현 요구: 사용량/비용/예산/동시성/품질 통합; unknown 값 명시; API 비용 승인
- 검증: budget reservation 충돌 방지 및 무단 과금 금지
- 최초 도입: P3 · [명세](specifications/ORCHESTRATION.md)

## POL-021 / Q21. Adaptive Autonomous SDLC
- 실현 요구: 요구→설계→개발→검증→PR→배포→학습; 위험 기반 승인
- 검증: 독립 리뷰/CI 없이 보호 브랜치 merge 차단
- 최초 도입: P5 · [명세](specifications/SDLC.md)

## POL-022 / Q22. Adaptive Extensible Ecosystem
- 실현 요구: Adapter/Plugin/MCP/REST/SDK/CLI registry 및 version, 권한 검증
- 검증: 새 mock provider 추가 시 core 수정 불필요, 미승인 plugin 차단
- 최초 도입: P2 · [명세](specifications/RUNTIME.md)

## POL-023 / Q23. Adaptive AI Command Center
- 실현 요구: 실시간 관제, 자연어 정책 경유, 터미널/그래프/지식/진화 UI
- 검증: 작업 이벤트 재접속 재생 및 승인/중단 UI 검증
- 최초 도입: P1 · [명세](specifications/UI.md)

## POL-024 / Q24. Adaptive AI Observability & Decision Traceability
- 실현 요구: OTel, 입력/후보 점수/정책/결과의 관측, 비공개 사고과정 제외
- 검증: Trace로 실행-판단-평가 연결, secret redaction
- 최초 도입: P1 · [명세](specifications/OBSERVABILITY.md)

## POL-025 / Q25. Adaptive Data Lifecycle & Resilience
- 실현 요구: 데이터 분류/보존/삭제, 백업 manifest, 복구 테스트, 기억 보존
- 검증: 복구 실측 RPO/RTO 기록, 파생 리빌드 및 삭제 tombstone 유지
- 최초 도입: P1 · [명세](specifications/CONTINUITY.md)

## POL-026 / Q26. Adaptive Multi-Tenant Organization
- 실현 요구: 개인/기업/팀 격리 및 공유 승인, 논리→물리 분리 가능
- 검증: 다중 테넌트 접근 테스트와 독립 백업 복원
- 최초 도입: P0 · [명세](specifications/TENANT.md)

## POL-027 / Q27. Governed Self-Evolving Platform
- 실현 요구: 자체 repo 등록, 격리 개발, 외부 CI/승인/서명/롤백
- 검증: 관리자 gate 변경 불가, 독립 복구 도구 검증
- 최초 도입: P5 · [명세](specifications/EVOLUTION.md)

## POL-028 / Q28. Go-First Modular Distributed Architecture
- 실현 요구: Go modular monolith, native Worker, Next.js, Temporal/NATS/전문 저장소 단계 도입
- 검증: 핵심 모듈의 독립 계약, macOS/Linux 빌드 및 smoke
- 최초 도입: P0 · [명세](specifications/DEPLOY.md)

## POL-029 / Q29. Evolutionary Bootstrap Development
- 실현 요구: P0–P7 수직 slice, P3 후 제한된 self-development, 진입 gate
- 검증: Phase gate 미충족 시 다음 단계 착수 금지
- 최초 도입: P0 · [명세](specifications/ROADMAP.md)

## POL-030 / Q30. Living Specification-Driven Development
- 실현 요구: 공통 헌법/명세/작업/ADR/테스트 추적, AI 지침 동기화
- 검증: 모든 정책 ID가 명세 및 검증 케이스에 대응
- 최초 도입: P0 · [명세](specifications/SDLC.md)
