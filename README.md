# AI Engineering OS — 개발 산출물 v1.0
2026-12-19 (KST) | 가칭 | 설계 기준선, 제품 구현 아님

## 시작
1. ZIP 해제 후 디렉터리를 새 Git repository로 초기화한다. 기존 repository에는 임의 덮어쓰기 금지.
2. [헌법](docs/PROJECT_CONSTITUTION.md), [PRD](docs/PRD.md), [아키텍처](docs/architecture/ARCHITECTURE.md), [공식 자료 검증](docs/SOURCE_VALIDATION.md)을 읽는다.
3. Claude Code, Codex 또는 Gemini CLI를 공식 방식으로 로그인한 후 **prompts/MASTER_PROMPT.md**를 새 세션에 전달한다. 첫 작업은 P0 (prompts/phases/P0.md)이다.
4. context/ACTIVE_TASKS.yaml에 있는 Task를 작은 단위로 수행하고, 테스트 증거와 HANDOFF를 남긴다.
5. P0에서 실제 버전/라이선스, OS별 CLI 지원, 데이터 처리 약관을 확인하고 ADR로 고정한다. 제품 소스는 이후 생성한다.

## 산출물 지도
- docs/PROJECT_CONSTITUTION.md, policies/POLICY_REGISTRY.yaml, docs/TRACEABILITY.csv: 30개 정책과 수용 테스트
- docs/PRD.md, docs/architecture/, docs/specifications/: 제품 및 상세 설계
- api/: 초안 계약 OpenAPI, protobuf, event JSON schema
- docs/ROADMAP.md, context/: 단계/작업/인계
- AGENTS.md, CLAUDE.md, GEMINI.md, prompts/: 공통 개발 지침과 실행 프롬프트
- evals/: 평가 케이스 및 계약 검증 기준
- docs/SOURCE_VALIDATION.md: 공식 문서 검증, 미확정 항목
- scripts/validate_bundle.py: 설계 패키지 정합성 검증 (제품 기능 테스트 아님)

## 중요
상용 AI만 지원한다. Ollama 및 Hermes 제외. 구독 로그인은 공식 클라이언트 안에서만 사용한다. Claude Code의 -p 강제/대량 사용 금지, 자동화 허용이 불명확하면 사용자 대화형 작업으로 제한하거나 승인된 API 경로를 별도 사용한다. 계정 공유, 자격 증명 수집, quota 우회, 조용한 유료 전환 없음. 실제 로그인 테스트나 서비스 배포는 이 패키지에서 수행하지 않았다. AI 모델명과 추론 옵션은 런타임별 지원 여부에 따라 확인한다.
