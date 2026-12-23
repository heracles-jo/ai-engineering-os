# PRD — AI Engineering OS
## 문제 및 목표
여러 PC에서 Skill/Prompt/규칙/MCP 설정을 수동 동기화하고, AI별 세션과 학습 경험이 분절되는 문제를 해결한다. 단일 콘솔에서 AI 개발 조직을 운영하고 프로젝트·개인 지식을 축적한다. 사용자 개인용으로 시작하여 기업으로 확장한다. 로컬 LLM/모델 훈련은 비목표다.

## 사용자 및 대표 시나리오
- 개인 개발자: 회사 MacBook 설정 변경 → 승인된 개인 범위의 집 Mac mini에 수렴; 비밀·회사 기밀 제외.
- 개발 리드: 기능 요청 → 계획 및 DAG 생성 → 역할별 agent/runtime/model/effort/worker 추천 → 승인 → 구현 및 독립 QA → PR → 지식 반영.
- 운영자: worker 단절 → 임대 만료 및 fencing → 부작용 확인 → checkpoint 기반 재배치/대기.
- 개인 학습자: Markdown·사용자 노트·코드 diff 수집 → 출처 있는 지식 후보 → 검증 → 다음 작업 retrieval.
- 관리자: 기업 Tenant에서 개인 기억 공유 금지, 예산 및 작업 승인, 감사 이력, 서명된 release.

## MVP 릴리스 정의
R1(P1): MacBook/Mac mini 또는 Linux Worker 두 대 연결; 중앙 Git revision 동기화; 웹 상태, 권한, 로그; 충돌 해결.
R2(P2): 공식 AI CLI 연결, interactive 터미널/허용된 automation, 실제 인증 프로필 선택. 세 공급자 capability가 미확인일 때 fake success 대신 blocked 상태.
R3(P3): DAG, 모델 및 노력 선택·설명, Git 격리, checkpoint, Temporal 실행, 별도 평가·승인. 이 단계 완료 후 제한 self-dev.
이후 P4 지식, P5 SDLC, P6 진화/능동 실행, P7 기업. 기업 경계 및 최소 관측·백업은 처음부터 적용.
## 기능 요구사항
세부 30개 정책, 요구사항 ID 및 수용 기준은 PROJECT_CONSTITUTION.md와 TRACEABILITY.csv를 참조한다. 권한·비용·테넌트·지원 capability는 품질 점수보다 우선한다.
## 비기능 요구/성공 지표 (제안, P0 승인)
- 오프라인 Worker가 없어도 콘솔은 동작. 제어 API p95 500ms(외부 AI 시간 제외, 동시 사용자 5·Worker 3 기준); 이벤트 반영 p95 2초(연결 유지).
- 메타데이터 99.5% 월간 목표, 개인 RPO 1h/RTO 4h, 기업 5m/30m은 투자 및 검증 후 목표.
- 설정 변경 이벤트 30초 이내 온라인 Worker 수렴(충돌 제외). 동일 논리 revision 100%. 재는 구간(소유자 결정 2026-12-23, [ADR-034](adr/ADR-034.md)): 사용자가 원본 PC에서 동기화 대상 파일의 수정과 저장을 마친 때부터, 다른 온라인 PC의 Worker가 그 파일을 실제 대상 경로에 적용을 마친 때까지. 수동 게시 없이 자동으로, 정상적으로 연결된 온라인 Worker 기준. 서버에 게시된 때를 시작으로 삼지 않는다. 권장 목표는 정상적인 환경에서 5–10초다(필수는 30초). 이 보장의 범위 밖으로 소유자가 명시적으로 둔 경우는 둘이다(소유자 결정 2026-12-23, [지시 21](../context/audits/2026-12-23_OWNER_INSTRUCTION_21.md)): revision이 크기 상한(16 MiB) 가까이에 있고 그것을 상한 안에 두는 변경이 계속 바뀌어 일부 게시가 크기 상한에 걸려 거절되는 경우와, 여러 PC가 같은 scope에 번갈아 쉬지 않고 게시해 revision 경합이 되풀이되는 경우(ADR-034 한계 12·15: 조건은 거기 적힌 대로이고 그보다 넓지 않다). 둘은 풀린 것이 아니라 backlog의 기술 부채다(P1-003F, P1-003G).
- 동일 idempotency key당 외부 효과 1회 목표; 원격 idempotency 불가/결과 불명은 자동 재시도 금지.
- 정책 위반 0건, 교차 tenant 접근 0건, secrets 평문 보존 0건. 보안 실패 시 릴리스 금지.
- 라우팅 개선은 holdout 품질과 전체 완료 비용, 사용자 개입률로 평가. 구독 잔량 모르면 추정/unknown 표시.
- Mac mini M4 16GB: P1 Control Plane/DB/Web 합산 idle 메모리 4GB 이하를 초기 실험 목표로 하고 CLI 사용 메모리는 별도 측정. 모든 저장소 동시 구동 의무 없음.
## 비목표
기존 AI 서비스 UI 복제, LLM 자체 학습, 로그인/과금 중계, arbitrary unattended subscription use, 회귀 검증 없는 자동 배포, 실시간 세션 메모리 복제.
## 출시 승인
각 Phase gate에서 실제 테스트 로그, ADR, 변경된 문서, 다음 task, 알려진 위험을 제출. 실패 시 다음 Phase 진입 금지. 설정된 인증/자동화 범위 외 기능은 비활성.
