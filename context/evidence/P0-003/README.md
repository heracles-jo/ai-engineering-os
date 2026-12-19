# P0-003 증거 (2026-12-19)

환경: macOS arm64, Docker 29.6.2, Go 1.27.5(mise). DB image `postgres:18.7@sha256:3eab16bcc9f03c3cda15c4195d98f241677556ca95ade20ead13fabb1c089ac9`.

| 파일 | 명령 | 결과 |
|---|---|---|
| `test_integration_local.txt` | `mise exec -- make test-integration` | exit 0 |
| `test_integration_verbose.txt` | `mise exec -- bash scripts/test-integration.sh -v` | exit 0, 테스트별 PASS |
| `make_check_local.txt` | `mise exec -- make check` | exit 0 |
| `mutation_check.txt` | migration의 규칙을 하나씩 약화시킨 뒤 통합 테스트 실행 | 7건 모두 테스트 실패로 검출, 원본 복원 확인 |
| `ci_run.txt` | PR #3의 GitHub Actions run 50449460588 | Linux amd64(`make check`, `make test-integration`)와 macOS arm64 success |

## 통합 테스트가 확인하는 것
- 접속 role은 table 소유자가 아니고 superuser도 `BYPASSRLS`도 아니며 `public` schema에 객체를 만들 수 없다.
- tenant A 문맥에서 tenant B의 행: 조회 0행, 수정·삭제 0행, 삽입과 tenant 이동은 SQLSTATE 42501.
- 문맥이 없으면 모든 table이 0행이고 삽입은 거부된다.
- 사용자가 속하지 않은 tenant를 문맥에 넣어도(위조) 읽기·쓰기가 되지 않는다.
- 조직을 만들고 다른 사용자를 구성원으로 추가해도 개인 tenant의 project, tenant, audit 기록은 보이지 않는다.
- audit log는 수정·삭제할 수 없다. `users.subject`, `tenants.type`은 수정할 수 없다.
- table 소유자도 문맥 없이는 0행(`FORCE ROW LEVEL SECURITY`).
- migration은 up → down(0) → up이 되고 down 뒤 `public`에 table과 함수가 남지 않는다.

## 확인하지 않은 것
- API·인증 경로(아직 없음), 백업 복원, 동시성 경합, 성능. Linux amd64는 CI runner에서만 실행했다.
- 변형 검사는 7건뿐이며 정책 전체를 망라하지 않는다. 검사 스크립트는 저장소에 없다.
- 독립 reviewer 검토 없음. 모두 자체 검증이다.
