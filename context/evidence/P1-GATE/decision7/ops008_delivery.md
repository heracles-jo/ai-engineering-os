# OPS-008 (PR #46)의 전달 기록: `tested`와 `main_verified`의 근거

OPS-008(리뷰의 진행, ADR-035, 소유자 지시 20)은 문서만 바꾼 PR이다. 이 task에는 자기 증거 directory가 없다(`context/evidence/OPS-008/`이 없다). 그래서 ADR-029 결정 5의 `tested`가 가리킬 기록을 여기 둔다. 작성 쪽(Claude Code)이 PR 본문과 저장소에서 읽어 옮긴 것이다. test를 다시 돌리지 않았다. 독립 검증이 아니다.

## 대상
- PR: [#46](https://github.com/heracles-jo/ai-engineering-os/pull/46).
- 리뷰받은 head: `a4ad0ae`(`a4ad0ae5153879b20a4435e76c0775cf10e3ee6f`).
- main commit: `0d20e58`(`0d20e58590a2d68e19a8a1bceae2c3b9e11f7148`, squash, 2026-12-23T03:14:54Z).
- 위 세 값은 `gh pr view 46 --json headRefOid,mergeCommit,mergedAt`로 2026-12-24에 읽었다.

## `tested`: 실행한 명령과 결과 (PR #46 본문 "검증" 절, 2026-12-24에 `gh pr view 46 --json body`로 읽은 그대로)
> - `mise exec -- make docs-check`: exit 0 (2026-12-23, `1c786b5`, `307c40e`, `a4ad0ae`에서 각각).

같은 절의 CI 문장도 PR 본문 그대로 옮긴다:
> 최신 commit `a4ad0ae`의 run 51233963578은 다섯 job 모두 성공이다(같은 통합 test도 통과).

- 명령: `mise exec -- make docs-check`.
- 결과: exit 0.
- commit: `1c786b5`, `307c40e`, `a4ad0ae`(리뷰받은 head).
- 출처: PR #46 본문. 그 실행의 출력 파일은 저장소에 없다: 이 기록이 그 본문의 사본이다.

## `main_verified`
- main CI: run 51235781924 성공(push, head `0d20e58`). macOS job은 main의 push run에서 skipped다.
- 감사 도구: `MERGED_INTO_MAIN`([../pr_audit_dde676b.txt](../pr_audit_dde676b.txt)).
- 그 뒤의 commit: [later_commits_ops008_dde676b.txt](later_commits_ops008_dde676b.txt).
  - 그 merge가 바꾼 파일 가운데 상태 문서 밖의 열 개를 보았다.
  - main `dde676b`의 내용이 merge 전으로 돌아간 파일이 없다.
  - 더한 줄 77개가 모두 그대로 있다.
  - 그 뒤의 main commit이 그 열 파일을 건드리지 않았다.
