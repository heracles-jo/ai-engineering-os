# P1-003J 증거

- Task: P1-003J 설정 동기화의 데이터 보호(BL-069, BL-070, ADR-034 한계 2) · 날짜 2026-12-24 · 결정: [ADR-037](../../../docs/adr/ADR-037.md)
- 환경: macOS arm64(APFS), Go 1.27.5(`mise exec --`). Linux·Windows·FreeBSD는 `GOOS`를 바꾼 `go vet`만 했다. 실제 두 Mac의 측정은 하지 않았다(리뷰 뒤 orchestrator가 마련한다).
- 구현한 agent(Claude Code)가 한 검증이다: **독립 검증이 아니다.**
- 이 문서와 출력에는 host 이름, IP, 계정 이름, 홈 directory 경로가 없다.

## 범위

| | 무엇 | commit | 상태 |
|---|---|---|---|
| A | Worker가 놓는 순간의 저장(BL-069; ADR-015 한계 8, ADR-016 한계 19) | `832e1d4` | 구현 |
| B | 게시하는 사이의 되돌림(BL-070; ADR-034 한계 14) | `25f5b62` | 구현 |
| C | 쓰다 쉰 내용의 게시(ADR-034 한계 2) | — | 소유자의 결정을 기다린다(ADR-037 "C: 고를 것", 권고 C1) |

## 고치기 전에 실패한 것 (재현)

- A: `TestASaveWhileAFileIsPutInPlaceIsKept`를 먼저 쓰고, `apply.go`에 test가 그 순간에 쓸 수 있는 단계(`fault`의 `place`)만 더한 code(동작은 main과 같다)에서 돌렸다: **14경우 모두 실패**(두 scope × 일곱 순간: 다시 본 뒤 제자리 쓰기 → `a2`로 덮어쓰임, rename 저장 → 덮어쓰임, 새 파일 자리에 만든 것 → 덮어쓰임, 지울 파일에 쓴 것 → 지워짐, 놓은 뒤의 제자리 쓰기·rename 저장 → 되돌릴 때 `a1`로 치워짐, 되돌리는 사이의 쓰기 → `a1`로 덮어쓰임). 고친 뒤 14경우 통과.
- B: `TestASaveWhileAPublicationIsOnItsWayIsKept`를 main의 code에서 돌렸다: **6경우 모두 실패**(답이 옴·답을 잃음·답을 잃고 다시 시작 × 되돌린 변경 → `v1`로 덮어쓰임, 다시 만든 지움 → 지워짐). 고친 뒤 통과.
- 틈은 test가 정한 순간에 쓴다(`fault` 단계 `place`·`held`·`readback`, plane의 `onPublish`): sleep으로 맞추지 않는다.

## 바뀐 기존 test

- `TestAFileThatIsNotWhatWasSentIsTakenBack`의 경우 "the file was changed right after it was put in place"를 뺐다: 그 경우는 놓은 뒤의 저장을 되돌릴 때 치우는 것(ADR-016 한계 19의 잃음)을 기대했다. 이제 그 저장은 남고, 그것은 `TestASaveWhileAFileIsPutInPlaceIsKept`의 두 경우가 본다. 남은 경우(staging의 파일이 바뀜 → `apply.failed`, 이전 revision 그대로)는 그대로다.
- 그 밖의 기존 test는 고치지 않았고 모두 통과한다.

## Mutation (고친 code를 일부러 되돌려 test가 잡는지)

| mutation | 실패한 test |
|---|---|
| `placeOver`가 잡아 둔 것을 다시 보지 않는다 | A의 제자리 쓰기·rename 저장·되돌리는 사이(6), descriptor test |
| `placeNew`가 link 대신 rename | A의 새 파일 자리(2) |
| `takeAway`가 되돌려 놓지 않는다 | A의 지울 파일(2) |
| 다시 읽기가 다른 내용을 Worker의 것으로 삼는다(전의 동작) | A의 놓은 뒤(4) |
| 되돌리기가 그냥 rename으로 놓는다 | A의 되돌리는 사이(2) |
| `sentFrom`이 앞의 revision을 기준으로 둔다(전의 동작) | B 6경우 |
| `sentFrom`이 보낸 지움을 기준에 넣지 않는다 | B의 다시 만든 지움(3) |

## A의 뒤따른 수정 (link 오류의 구분, 잡아 둔 link의 정리)

orchestrator가 `832e1d4`를 읽고 낸 두 점이다.

1. 전에는 not-exist·exist가 아닌 모든 link 오류를 "link를 만들 수 없는 file system"으로 보아 아무것도 잡지 않고 조용히 놓았다. 이제 그렇게 보는 것은 지원하지 않음(`errors.ErrUnsupported`), device를 건넘(`EXDEV`), Worker 자기 파일로 다시 해 보아도 거절인 거절뿐이다. 그 밖(그 파일에만 거절, link 수 한도, disk 오류)은 그 적용을 `apply.failed`로 멈춘다. 보호 없이 놓을 때는 scope마다 한 번 경고한다(ADR-037 결정 A 7).
2. 되돌려 놓은 뒤와, 두 번 저장되어 앞의 저장을 놓아 줄 때, 잡아 둔 link를 바로 지운다(ADR-037 결정 A 8, 한계 3). code로 확인한 것: 전에도 그 적용이 멈추면 되돌리기가 `.aeos-tmp`를 통째로 지웠으므로 둘째 이름이 남는 것은 그 적용이 끝날 때까지였다(다음 staging까지는 아니다).

test: `TestWhereNoLinkCanBeMade`(네 경우, `fault`의 새 단계 `link`로 오류를 넣는다), `TestWhatWasHeldIsNotLeftBehind`(두 경우). mutation 다섯이 모두 잡혔다:

| mutation | 실패한 test |
|---|---|
| 모든 link 오류를 file system의 것으로 본다(`832e1d4`의 동작) | 그 파일에만 거절, 다른 오류 |
| 거절을 자기 파일로 다시 해 보지 않는다 | 자기 파일도 거절 |
| 보호 없이 놓아도 경고하지 않는다 | 지원하지 않음, 자기 파일도 거절 |
| 되돌려 놓은 link를 남긴다 | 지우는 파일의 되돌림 |
| 두 번 저장에서 앞의 저장을 남긴다 | 다시 저장된 바꾸는 파일 |

## 실행한 명령과 결과 (commit `25f5b62`, 문서는 작업 tree)

| 명령 | 결과 |
|---|---|
| `mise exec -- make check` | exit 0 (web, go, docs, compose, contract. `validate_bundle.py` PASS, `test_pr_audit.py` 66 OK, `compose_test.py` 67 OK) |
| `mise exec -- go test -race -count=20 -run 'TestASaveWhileAFileIsPutInPlaceIsKept\|TestAWriteThroughADescriptor\|TestASaveWhileAPublicationIsOnItsWayIsKept' ./internal/worker/configsync/` | ok (100.9 s) |
| `mise exec -- go test -race -count=1 -p 1 -timeout 30m ./internal/worker/... ./cmd/worker/... ./api/...` | 모두 ok (configsync 367.7 s) |
| `mise exec -- go test -race -count=3 -p 1 -timeout 60m ./internal/worker/configsync/` | ok (1152.3 s): 시간에 민감한 기존 test를 포함한 package 전체를 세 번 |
| `GOOS=linux\|windows\|freebsd mise exec -- go vet ./internal/worker/... ./cmd/worker/...` | 셋 다 exit 0 |
| `mise exec -- go test -race -count=1 -v -run TestRunPassesASavedFileOnWithoutTheInterval ./internal/worker/` | PASS (27.1 s) |
| `mise exec -- make docs-check` | exit 0 (기록을 쓴 뒤 작업 tree에서: `validate_bundle.py` PASS, `test_pr_audit.py` 66 OK) |

`make test-integration`(Docker)은 돌리지 않았다: package 밖의 code를 바꾸지 않았다(바뀐 것은 `internal/worker/configsync/`와 문서뿐이다).

## 측정에 미치는 영향 (예상, 재지 않았다)

- A·B는 저장부터 게시까지의 시간을 바꾸지 않는다. 적용할 때 바꾸는 파일마다 hard link 하나와 다시 읽기 하나가 더해진다(파일 크기만큼의 읽기). 놓은 파일의 link 수가 바뀌어 가벼운 확인이 그 파일을 바뀐 것으로 볼 수 있다: 적용 뒤의 전체 확인 한 번(ADR-034 한계 7에 이미 있다).
- B는 시나리오 8(충돌)의 결과를 바꾸지 않는다: 보낸 내용과 다른 revision의 경로는 지금과 같이 판단한다.
- C가 C1로 정해지면 제자리 쓰기와 새 파일의 저장→다른 PC 적용이 약 13–16초가 된다(ADR-037).
