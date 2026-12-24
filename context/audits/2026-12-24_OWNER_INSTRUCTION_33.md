# 소유자 지시 33 (2026-12-24) — Reference 기반 구현 정책 (Reference-Driven Implementation Policy)

아래는 소유자가 보낸 글의 원문이다. 고치거나 줄이지 않았다. 제목은 기록하면서 붙인 것이다: 원문의 첫 줄은 대괄호 안의 영문 이름이다.

```text
[Reference-Driven Implementation Policy]

Reference 분석 및 활용 정책을 이번 OPS-013에만
한정하지 않고 P2부터 P7까지 공통 개발 정책으로
영구 적용한다.

각 개발 Task 착수 시 관련 Reference가 존재한다면
다음 절차를 수행한다.

1. 관련 Reference의 실제 소스코드 확인
2. 핵심 구조 및 내부 구현 방식 분석
3. 기존 AEOS 설계와 비교
4. 성능, 안정성, 확장성, 유지보수성 비교
5. 채택할 기술 및 개선 방향 결정
6. AEOS에 적합한 방식으로 독립 구현
7. 테스트 및 결과 검증

이미 분석한 동일 버전과 동일 기능은 기존 분석
결과를 재사용하고 변경되거나 부족한 부분만
추가 분석하여 개발 속도 저하를 방지한다.

관련 Reference, 분석한 Commit SHA, 주요 파일,
채택 여부 및 기술적 판단 근거를 해당 Task에 기록한다.

이 정책을 AGENTS.md, CLAUDE.md, MASTER_PROMPT,
Phase별 Prompt 및 개발 Task 수행 절차에 반영하여
세션 변경, Context 압축, Agent 교체 이후에도 유지한다.

기존 라이선스, 보안, 독립 리뷰 및 자동 개발 정책을
유지하며 분석 자체가 개발을 지연시키지 않도록 한다.
```
