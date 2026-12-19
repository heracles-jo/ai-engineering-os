# 복구 실행 체크리스트
1. incident ID 생성, 영향 Tenant/Worker/task 판별 및 실행 동결.
2. lease revoke 및 worker credential 폐기, ambiguous external effects 조사.
3. 검증된 backup manifest/스키마 선택, 격리 환경에 복원.
4. PG/Temporal/Git/Object hashes, tenant security, tombstones 검증. 파생 index 재생성.
5. OAuth는 공식 재인증, API vault restore 규정 준수. 이전 lease 폐기.
6. smoke/test evidence 및 RPO/RTO 실측, 승인 후 단계별 resume.
