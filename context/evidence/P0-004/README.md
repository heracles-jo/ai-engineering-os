# P0-004 증거 (2026-12-19)

환경: macOS arm64, mise 2026.12.12, Go 1.27.5, buf 1.76.0, vacuum 0.43.2, `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3.
도구의 최신 release와 라이선스는 2026-12-19에 GitHub API로 확인했다: buf v1.76.0 (Apache-2.0), vacuum v0.43.2 (MIT), jsonschema v6.0.3 (Apache-2.0).

| 파일 | 명령 | 결과 |
|---|---|---|
| `contract_check_local.txt` | `mise exec -- make contract-check`, `mise exec -- make contract-breaking` | 둘 다 exit 0 |
| `mutation_check.txt` | 계약 규칙을 하나씩 어긴 뒤 `go test ./api/...` | 15건 모두 테스트 실패로 검출, 원본 복원 확인(sha256) |
| `make_check_local.txt` | `mise exec -- make check` | exit 0 |
| `test_integration_local.txt` | `mise exec -- make test-integration` | exit 0 (P0-003 회귀 확인) |
| `ci_run.txt` | PR #4의 GitHub Actions run 50451570165 | Linux amd64(`make check`, `make test-integration`, `make contract-breaking`)와 macOS arm64 success |

## 기준선과 비교
- 변경 전 `buf lint`(기본 규칙): 4건(package와 디렉터리 불일치, service 접미사, RPC 요청·응답 이름). 지금: 0건. 뒤의 3건은 `buf.yaml`에서 이유와 함께 예외로 뒀다.
- 변경 전 `vacuum lint`(권장 규칙): 오류 0, 경고 179, 정보 124. 지금: 경고 0, 정보 0. `oas3-missing-example` 규칙 하나를 껐다(변경 후 기준 41건).
- `buf breaking`: main의 `worker.proto`와 비교해 통과. 필드 번호와 타입을 바꾼 변형은 exit 100.
- vacuum: 설명과 tag를 지운 변형은 exit 1.

## 계약 테스트가 확인하는 것 (`api/contract_test.go`)
- 모든 path가 `/v1/`로 시작하고 `info.version`이 semver다.
- 모든 operation이 인증을 요구하고 표준 오류 8종을 `Error` schema로 선언한다.
- mutation은 `Idempotency-Key` header를 필수로 받는다.
- 요청 body는 모르는 필드를 거부하고 tenant·actor 식별자를 받지 않는다.
- schema에 untyped object가 없고 credential로 보이는 필드 이름이 없다.
- Worker protocol에 명령·환경·credential을 실을 수 있는 필드가 없다.
- event envelope schema가 metaschema에 맞고, 허용 사례 2건을 받고 거부 사례 8건을 거부한다.

## 확인하지 않은 것
- 계약과 구현의 일치(구현된 서버 없음), REST 호환성 자동 검사, event의 type별 `data` schema.
- threat model의 통제 중 "계획" 상태인 것은 테스트가 없다.
- 변형 검사는 15건이며 규칙 전체를 망라하지 않는다. 검사 스크립트는 저장소에 없다.
- 독립 reviewer 검토 없음. 모두 자체 검증이다.
