# P1 gate 보고 (독립 리뷰 3차 뒤 고친 판. 이력: 2026-12-22 첫 판, 2026-12-23 ADR-029 결정 7의 기록 정상화·P1-001C merge·소유자 지시 19, 2026-12-24 P1-003E의 증거·소유자 지시 20–25·PR #45의 merge 뒤 기록·PRD 20·26행의 측정, 같은 날 이 보고서의 독립 리뷰 1–3차와 그 수정. 회차와 판정은 "독립 리뷰 결과"의 "이 보고서")

- 상태: **gate는 통과가 아니고 P2에 들어가지 않았다.** Exit Criteria 열아홉 가운데 충족은 열여섯(1–6, 8–16, 19)이다. **7(설정 동기화 30초)은 전체로 충족이 아니다**: 30초의 지연은 보였지만, 지시 19 §4의 보호 가운데 둘("파일 변경 유실 방지", "부분 저장 파일의 잘못된 게시 방지")이 지켜진다고 보이지 않았다(소유자의 두 예외 밖의 동작 셋: 아래 "알려진 제한사항"). **17(성능·메모리)은 부분**이다: PRD 20·26행의 값은 목표를 크게 밑돌지만, 잰 stack이 제품 Compose 정의 그대로가 아니었다(`--gateway-wss` 한 단어가 더해졌다). **18(필수 테스트·독립 리뷰)은 충족이 아니다**: OPS-007(PR #36)의 독립 리뷰가 닫히지 않았고(소유자의 runner 등록 결정을 기다린다), 이 보고서의 리뷰도 남았다. ADR-029 결정 7 (가)도 충족이 아니다: 필수 task P1-003J가 열려 있다. ACTIVE_TASKS의 P1-GATE는 `BLOCKED`다(P1 prompt 8행). 네 조건 가운데 셋째(최신 main)만 보였다. 이 보고서는 자기 리뷰의 결과를 담을 수 없다: 그 결과는 PR과 증거 README에 적는다. 판정은 모두 작성 쪽의 **제안**이다.
- 대상: 지금의 main `dde676b`(2026-12-23T16:00:54Z, PR #45 P1-003E의 squash merge). main의 tree가 리뷰받은 PR head `3147e8e`의 tree와 같다(`3a642d621b97`: `git rev-parse dde676b^{tree} 3147e8e^{tree}`). 이 branch는 그 main을 한 번 합쳤다(merge commit `ab48191`). merge 뒤 main의 CI run 51375970409 **성공**(push, head `dde676b`, 2026-12-24 `gh run view 51375970409`로 확인: `linux amd64 (go, web, docs)`·`(integration)`·`(e2e)`·`(compose)` success, `macos arm64 (go)` skipped). macOS job `macos arm64 (go)`은 main의 push run에서 돌지 않는다(skipped: 앞의 main run들과 같다). 그 자리를 대신하는 것은 같은 tree(`3a642d621b97`)인 PR head `3147e8e`의 run 51373112351에서 그 job이 성공한 것이다.
- 기준: [P1 계획](../../docs/P1_PLAN.md) 24–36행의 gate 항목 여덟(= [ROADMAP](../../docs/ROADMAP.md) P1 절, [P1 prompt](../../prompts/phases/P1.md) "완료 Gate"), [ADR-029](../../docs/adr/ADR-029.md) 결정 7의 네 가지, 소유자 지시 19 §7의 Exit Criteria 열아홉과 §8의 보고서 항목 열, 소유자 지시 23 §11이 Phase gate 보고에 요구하는 backlog의 수.
- 이 보고서의 절: 아래 열 절이 소유자 지시 19 §8의 열 항목이다(같은 이름). 그 뒤에 "사람이 정할 것", "gate 전에 남은 일", "기록끼리 어긋나는 것", "비용", "사용자 결정"이 있다.
- 채운 차례: phase 2(2026-12-24)에 PR #45의 merge commit, tree의 같음, ADR-029 결정 7 (가)–(다)를 그 main에서 다시 한 것, PR head의 두 확인과 CI를 채웠다. phase 3a(2026-12-24)에 main `dde676b`의 CI 결론, (라), Exit Criterion 19, 조건 3, P1-003E의 `main_verified`와 `DONE`, 조건부 승인에 대한 orchestrator의 결정("P2 진입 가능 여부")을 채웠다. phase 3b(2026-12-24)에 PRD 20·26행의 측정([nfr_b6c1234/](../evidence/P1-GATE/nfr_b6c1234/SUMMARY.md))으로 Exit Criterion 17, gate 항목 8, 조건 1, 사람이 정할 것 5-2를 채웠다. 같은 날 이 보고서의 독립 리뷰 1–3차를 받아 회차마다 한 번에 고쳤다: 회차, 판정, 고친 것, 3차부터의 원인 분석은 아래 "독립 리뷰 결과"의 "이 보고서"와 증거 README "gate 보고서의 독립 리뷰"에 있다.
- 검증의 성격:
  - **독립 리뷰를 받은 것**: 2026-12-20 이후의 PR(#21부터)은 Codex CLI와 새 문맥의 Claude Code가 읽었다(ADR-018, ADR-027, 2026-12-23부터 ADR-035의 진행). 예외: PR #36(OPS-007, CI의 workflow)은 독립 리뷰가 끝나기 전에 소유자가 merge했고 그 리뷰는 아직 닫히지 않았다. 그 밖에 마지막 commit을 두 reviewer가 다 읽지 않은 경우가 있다(아래 "독립 리뷰 결과"). gate 준비 PR #39·#41·#44도 두 reviewer PASS 뒤 merge했다. reviewer가 본 것은 diff와 저장된 출력이다.
  - **작성 쪽의 실행인 것**: 실제 Mac 두 대 실행 1·2, 단일 host smoke 실행 1–6, P1-001C의 두 Mac WSS 실행, P1-003E의 두 Mac 측정(측정 agent), 모든 변형 검사, 복구 훈련의 local 실행. `evals/CASES.json`의 P1 관련 수용시험은 모두 `verified_by: self`다.
  - **독립 검토가 없던 것**: P1-000부터 P1-003C까지(PR #8–#17)는 같은 세션의 reviewer agent만 읽었다(그때의 규칙은 독립 리뷰를 요구하지 않았다: ADR-018은 2026-12-20부터). 소급 리뷰는 backlog BL-023(High, 승인 대기)이다.

## 판정 요약
- **Exit Criteria 열아홉**(지시 19 §7, 아래 표): **충족 열여섯**(1–6, 8–16, 19: main `dde676b`의 code와 증거, 그 main의 CI run 51375970409 성공. 9와 12는 시험한 경우 안에서), **충족이 아닌 것 셋**: 7(30초의 지연은 보였고, 지시 19 §4의 보호는 지켜진다고 보이지 않았다), 17(부분: 값은 목표를 크게 밑돌지만 잰 stack이 제품 Compose 정의 그대로가 아니다), 18(OPS-007의 독립 리뷰가 닫히지 않았다. 이 보고서의 리뷰도 남았다).
- **설정 동기화 30초**(지시 19 §2의 정의, 지시 21이 뺀 두 경우를 뺀 범위): **30초의 지연은 보였다.** 잰 code(`b6c1234`, code는 `1f92b92`와 같다)는 main `dde676b`의 code와 같다(`git diff --name-only b6c1234 dde676b`는 `context/`·`docs/` 밖의 파일이 없다). 그 code로 실제 Mac 두 대에서 정상 온라인 380건 모두 30초 안(최대 7.93 s, P95 6.80 s), 지연을 잰 466건 모두 30초 안(최대 11.40 s). 고치기 전의 main `b9f7638`은 60건 가운데 56건이 30초를 넘었다. 뺀 두 경우는 풀린 것이 아니라 알려진 한계이자 기술 부채다(P1-003F Medium, P1-003G High). **지시 19 §4의 보호는 지켜진다고 보이지 않았다**: 두 예외 밖에서 문서로 적힌 동작 셋 — 2초 넘게 쉬며 쓰는 저장의 쓰다 만 내용이 게시된다(ADR-034 한계 2, 5초 쉰 시행 10/10), 게시를 보내는 사이의 되돌림이 덮어써진다(ADR-034 한계 14), Worker가 revision을 놓는 순간의 저장을 그 PC에서 잃는다(ADR-016 한계 19, 부하 아래 36회 중 5회). 첫째는 P1-003E가 약하게 한 것이고, 둘째와 셋째는 P1-003E 전부터 있다(셋째는 소유자가 승인한 ADR-016의 한계로 때를 P2로 정했다: "알려진 제한사항"). P1-003J(branch `agent/P1-003J-1`, main `dde676b`에서 2026-12-24에 시작, 구현 Claude Code. 독립 리뷰 둘과, 영향받는 시나리오의 두 Mac 재측정이 뒤따른다)가 셋을 고친다.
- **gate 항목 여덟**(P1 계획): 일곱은 충족(제안)이다. 8(latency/memory)은 위 17과 같은 까닭으로 **부분**이다(값은 있고 목표를 크게 밑돈다. 잰 stack이 제품 Compose 정의 그대로가 아니다).
- **ADR-029 결정 7** (main `dde676b`에서 다시 했다): (가) **충족이 아니다**: P1-003E까지 merge된 필수 task는 모두 `DONE`, `merged`·`main_verified` YES다(P1-003E는 main CI run 51375970409 성공 뒤 `DONE`). 그러나 필수 task P1-003J가 열려 있고 main에 없다(ADR-029 68행). (나) 감사 도구 exit 1, 셋(#24·#26·#32 `NOT_VERIFIED`)은 앞서 따로 확인한 그대로이고 #45·#46·#47은 `MERGED_INTO_MAIN`: 충족(따로 확인한 기록으로). (다) 통째로 되돌린 파일 없음, revert commit 없음: 충족. (라) main `dde676b`의 run 51375970409 성공(macOS job은 main에서 skipped, 같은 tree의 PR run 51373112351에서 성공): 충족.
- **결론(제안): gate는 아직 통과가 아니다.** 남은 것은 셋이다: (1) P1-003J가 main에 들어가 main에서 확인되고, 영향받는 동기화 시나리오와 PRD 20·26행을 한 실행으로 다시 재는 것(계획: 아래 "orchestrator의 결정"의 "다시 재기"), (2) PR #37(OPS-007의 리뷰)이 닫히는 것: 소유자의 runner 등록 결정(BL-150)이 먼저다, (3) 이 보고서의 두 독립 리뷰. 그 뒤 gate를 다시 판정하고 보고서와 승인 대상을 한 번에 소유자에게 낸다. 답이 오기 전에는 P2를 시작하지 않는다(아래 "orchestrator의 결정"). 소유자의 결정은 "소유자에게 한 번에 드는 것"에 막는 것부터 모았다.

## 전체 P1 Task 완료 현황
`context/ACTIVE_TASKS.yaml`의 2026-12-24 값이다. 근거는 [decision7/delivery_check.txt](../evidence/P1-GATE/decision7/delivery_check.txt)와 [not_verified_and_closed.txt](../evidence/P1-GATE/decision7/not_verified_and_closed.txt)(둘 다 main `30e43af` 때의 출력이다. P1-001C는 이 절의 2026-12-23 확인: `git rev-parse`, `gh pr view 42`, `gh run view 51092177890`, 감사 도구). "리뷰"는 기록과 PR 본문에 적힌 것의 요약이다(PR #30–#35에는 comment와 GitHub review가 없다). merge는 모두 저장소 소유자의 계정이다(agent도 같은 계정을 쓴다). **ACTIVE_TASKS의 `status`가 `DONE`이 아닌 것은 DONE으로 적지 않았다.**

| Task | PR | main commit (확인) | main CI (merge 뒤) | 독립 리뷰 (기록의 요약) | 명시 승인 | status |
|---|---|---|---|---|---|---|
| P1-000 | #8 | `dc3b34a` MERGED_INTO_MAIN | 50455967382 성공 | 기록 없음(조사 task) | 사용자 merge, ADR-009 승인(PROJECT_STATUS. ADR-009 상태 줄은 "제안") | DONE |
| P1-005A | #9 | `f64c08c` MERGED_INTO_MAIN | 50461433076 성공 | 같은 세션의 reviewer agent만(독립 아님) | 사용자 merge, ADR-010 | DONE |
| P1-005B | #10 | `fdd9383` MERGED_INTO_MAIN | 50474814028 성공 | 같음 | 사용자 merge, ADR-012 | DONE |
| P1-001A | #11 | `443825d` MERGED_INTO_MAIN | 50482674829 성공 | 같음 | 사용자 merge, ADR-011 | DONE |
| P1-001B | #12, #13 | `682f4b5`, `a9a578e` MERGED_INTO_MAIN | `682f4b5` 50515701363 **실패**, 다음 `a9a578e` 50519437281 성공 | 같음 | 사용자 merge, ADR-013 | DONE |
| P1-002 | #14 | `879f753` MERGED_INTO_MAIN | 50543947761 성공 | 같음 | 사용자 merge, ADR-014 | DONE |
| P1-003A | #15 | `61091c6` MERGED_INTO_MAIN | 50560638469 성공 | 같음 | 사용자 merge, ADR-015 | DONE |
| P1-003B | #16 | `464bedd` MERGED_INTO_MAIN | 50594035834 성공 | 같음 | 사용자 merge, ADR-016 | DONE |
| P1-003C | #17 | `835fc6d` MERGED_INTO_MAIN | 50605525768 성공 | 같음 | 사용자 merge, ADR-017 | DONE |
| P1-004A | #21 | `e996a77` MERGED_INTO_MAIN | 기록(delivery) | Codex CLI·새 문맥 Claude 아홉 round(1–7차, 그 뒤 8·9차의 확인), 5–8차 둘 다 high·medium 없음. 9차 `7d3a2c9`는 새 문맥 Claude만 읽었다(아래 "독립 리뷰 결과") | 받음(2026-12-21) | DONE |
| P1-004D | #23 | `ec57500` MERGED_INTO_MAIN | 기록 | 아홉 round, 8·9차 둘 다 high·medium 없음 | 받음 | DONE |
| P1-004E | #29 (#24는 base branch로) | `dfdb573` MERGED_INTO_MAIN, #24는 따로 확인 | 기록 | 마지막 범위 둘 다 PASS | 받음("다끝났으면 머지도 진행해줘"를 agent가 승인으로 읽은 해석: 기록 그대로) | DONE |
| P1-002B | #28 | `c6d7813` MERGED_INTO_MAIN | 기록 | 3차와 merge·기록 commit 둘 다 PASS | 받음 | DONE |
| P1-002C | #32 | `7534096`. 도구 NOT_VERIFIED, 따로 확인(잃은 것 없음) | 50982471511 성공 | 확인 리뷰(`a2d5d82..26385c8`) 둘 다 PASS(PR 본문) | 받음: 지시 9의 2절(merge 뒤에 온 글) | **DONE** (2026-12-23) |
| P1-004B | #30 (#25는 닫힘 → CLOSED_REPLACED) | `5e8a496` MERGED_INTO_MAIN | 50949019490 성공 | 마지막 범위(`de88c86..a50a524`) 둘 다 PASS(PR 본문) | 받음: 소유자가 직접 merge한 뒤 세션에 "30을 승인 했더니"라고 적었다([2026-12-23_OWNER_APPROVALS_30_38.md](../audits/2026-12-23_OWNER_APPROVALS_30_38.md). 처음에는 저장소 기록에서 찾지 못했다) | **DONE** (2026-12-23) |
| P1-006 | #34 (#26은 base branch로) | `5d13406` MERGED_INTO_MAIN, #26은 따로 확인 | 50987714299 성공 | 2차(`c7c0c7b..2f0cb5b`) 둘 다 PASS(PR 본문) | 받음: 지시 9의 3절 | **DONE** (2026-12-23) |
| P1-004C | #35 | `37df047` MERGED_INTO_MAIN | 50991113641 성공 | `6dd8947..0d001d1` 둘 다 PASS(PR 본문) | 받음: 지시 9의 4절 | **DONE** (2026-12-23) |
| P1-003D | #43 | `9bac5d1` MERGED_INTO_MAIN | 51054575465 성공 | 5차 `33dc83f` 둘 다 PASS | 필요 없다고 판단(orchestrator, 두 reviewer 동의) | DONE |
| P1-001D | #38 | `8c99c90` MERGED_INTO_MAIN | 51078371585 성공 | 마지막 `f63e8c1` 둘 다 PASS | 받음(2026-12-22, ADR-031 1–13) | DONE |
| P1-001C | #42 | `b9f7638` MERGED_INTO_MAIN(2026-12-22T15:11:42Z, `--match-head-commit 8ff007e`. main의 tree == `8ff007e`의 tree `65a70a9d068a`) | 51092177890 성공. `8ff007e`의 PR run 51083688907 성공 | `5f52ad9`에서 둘 다 PASS(Codex low 2, 새 문맥 Claude 관찰 둘: PR 본문). 그 뒤는 main의 merge 둘: `deb4e67`의 tree는 `5f52ad9`와 같고(`8041cfb45098`), `8ff007e`는 `context/`와 `docs/runbooks/P1_GATE_SMOKE.md`만 더했다(`git diff --stat 5f52ad9 8ff007e`의 그 밖 0줄) | 받음: "42 승인. merge 진행해줘."(대화, merge 앞. PR #42의 comment 2026-12-22T15:11:39Z), 소유자 지시 19 §1이 merge 뒤 다시 적었다 | **DONE** (2026-12-23) |
| P1-003E | #45 | `dde676b` MERGED_INTO_MAIN(2026-12-23T16:00:54Z, squash. main의 tree == `3147e8e`의 tree `3a642d621b97`) | 51375970409 성공(macOS job은 main에서 skipped: 같은 tree의 PR run 51373112351에서 성공) | code: Codex 14차 `b6c1234`·Claude 13차 `1f92b92` PASS, 서버 쪽 `139a58d` PASS. 문서·증거: `3147e8e`에서 Codex 16차·Claude 15차 PASS | 받음: 지시 19 §6 | **DONE** (2026-12-24) |
| P1-003J | 없음(branch `agent/P1-003J-1`, main `dde676b`에서 2026-12-24) | 없음 | — | 없음(두 독립 리뷰 전) | 정하지 않았다(diff가 나온 뒤 high risk 목록에 대어 본다) | **IN_PROGRESS**: gate 전 필수(지시 19 §4의 결함 셋) |
| P1-004F, G, H | 없음 | 없음 | — | — | 제안(승인 전) | TODO |
| P1-004I, J | 없음 | 없음 | — | — | 제안(승인 전, 지시 9가 승인 범위에서 뺐다) | TODO |
| P1-006A–E | 없음 | 없음 | — | — | 제안(승인 전) | TODO |
| P1-GATE | #39, #41, #44 (준비) | `6da7b0a`, `2223657`, `30e43af` | 성공 | 셋 다 두 reviewer PASS 뒤 merge. 이 보고서(PR #49)의 리뷰는 통과 전이다(아래 "독립 리뷰 결과"의 "이 보고서") | gate 자체는 사람 승인 | **BLOCKED**(2026-12-24: P1-003J, PR #37의 리뷰, 이 보고서의 재리뷰, 소유자의 답을 기다린다. 푸는 일은 계속한다) |

- **P1-003E**(저장 → 다른 PC 30초, ADR-034): 소유자 지시 19 §2·§3·§6이 요구한 P1의 필수 작업이다. **PR #45, main `dde676b`**(2026-12-23T16:00:54Z, squash. main의 tree가 리뷰받은 head `3147e8e`의 tree `3a642d621b97`과 같다). PR head의 CI run 51373112351 성공(job 다섯), code가 같은 `b6c1234`의 run 51335603896 성공. 독립 리뷰: code는 Codex CLI 14차 `b6c1234`·새 문맥 Claude 13차 `1f92b92` PASS, 서버 쪽은 새 문맥 Claude `139a58d` PASS, 문서·증거 commit은 `699eee6`에서 둘 다 FAIL(medium) 뒤 `3147e8e`에서 Codex 16차·Claude 15차 둘 다 PASS(아래 "독립 리뷰 결과"). 명시 승인: 지시 19 §6. 감사 도구 `MERGED_INTO_MAIN`. 이 branch가 ACTIVE_TASKS의 `pr`·`ci`·`review`·`merged`를 고쳤다(merge 때의 기록은 `ci`·`review` PENDING이었다). **`DONE`**(2026-12-24): `main_verified` YES — 감사 도구 `MERGED_INTO_MAIN`(pr_audit_dde676b.txt), main CI run 51375970409 **성공**(push, head `dde676b`, 2026-12-24 `gh run view 51375970409`로 확인: `linux amd64 (go, web, docs)`·`(integration)`·`(e2e)`·`(compose)` success, `macos arm64 (go)` skipped), (다)의 확인에서 그 merge의 파일이 main 끝에 그대로 있다(later_commits_dde676b.txt). 구현은 Claude Code(계약·합치기·문서), Codex CLI(서버 쪽), 다른 문맥의 Claude 구현 agent(Worker 쪽). 후속 backlog task P1-003F(Medium, P2)·P1-003G(High, P3)·P1-003H(Low, P3 종료 전 재평가)는 `TODO`다.
- **PR #46**(OPS-008: 리뷰의 진행, ADR-035, 소유자 지시 20. 문서만): main `0d20e58`(2026-12-23T03:14:54Z, squash). main의 tree가 리뷰받은 head `a4ad0ae`의 tree와 같다(`394daded2498`). merge 뒤 main CI run 51235781924 성공(Linux job 넷, macOS는 main에서 skipped). 독립 리뷰 3차 `a4ad0ae`에서 둘 다 PASS. 명시 승인: 지시 20 §10(gate 문서의 변경과 그 merge). 감사 도구: `MERGED_INTO_MAIN`. main의 ACTIVE_TASKS는 OPS-008을 `IN_REVIEW`로 적었다(BL-156): 이 branch가 `DONE`과 delivery 모두 YES로 고쳤다(PR head `a4ad0ae`의 run 51233963578 job 다섯 성공).
- **PR #47**(P1-001C 후속, test만: `TestUpdatesReplayOverTheStream`의 시간 가정): main `06ebcd3`(2026-12-23T05:18:32Z, squash). main의 tree가 리뷰받은 head `2757089`의 tree와 같다(`36d6bc4a038c`). merge 뒤 main CI run 51254959052 성공. 독립 리뷰 2차 `2757089`에서 둘 다 PASS(low 각 1, backlog). test만이라 명시 승인 대상이 아니다(조건부 merge). 감사 도구: `MERGED_INTO_MAIN`.
- P1 task는 아니지만 P1 동안 main에 들어간 운영 task: OPS-001–003(DONE). **OPS-006 DONE**(#31, `a444915`: 그 main run 50982410803은 cancelled, 다음 main commit `7534096`의 run 성공. 3차 `bf0eb0d` 리뷰 둘 다 PASS, 승인은 지시 9의 1절). **OPS-004 DONE**(#27 `7f1d88d`·#33 `d4c4699`: PR #31 본문의 "OPS-004는 이 PR이 main에 들어가야 DONE이 된다"를 채웠다). OPS-007(#36 main `5ad04ab`: 독립 리뷰가 끝나기 전에 소유자가 merge했다. ACTIVE_TASKS에 항목이 없다. 리뷰의 수정은 후속 #37에 있고 그 리뷰는 닫히지 않았다: 아래 "독립 리뷰 결과", Exit Criterion 18), OPS-005(PR 없음, `IN_PROGRESS`). #40은 test 하나의 수정이다(`dcb73fb`).

### P1-001C가 gate의 필수인가 (기록: 이제 main에 있다)
- P1 계획의 gate 항목 표(27–36행)는 P1-001C를 어느 항목에도 두지 않는다. 그러나 P1 계획의 task 표(59행)에 P1-001C가 있고 완료 기준은 "두 전송 방식이 같은 계약 테스트를 통과"다. 결정 D3(71행): "POL-004는 P1에 넣었다 … P2 이후로 미루려면 정책 변경 승인이 필요하다."
- `policies/POLICY_REGISTRY.yaml`의 POL-004: requirement "Worker outbound mTLS 스트림, LAN/VPN/원격; 인증된 WS fallback", first_phase P1. [WORKER 명세](../../docs/specifications/WORKER.md) 6행의 수용에는 "WSS 계약 동일성"이 있다. `context/ACTIVE_TASKS.yaml`의 P1-GATE는 `depends_on: ["P1-004C", "P1-001C"]`다.
- 판단은 "P1의 완료 조건"이었고, 2026-12-23에 PR #42가 승인과 함께 merge되어 이 물음은 닫혔다.

## 요구사항별 Acceptance Criteria 충족 여부

### P1 Exit Criteria (소유자 지시 19 §7)
판정은 2026-12-24의 제안이다. "판정"의 낱말: **충족(main)**은 main `dde676b`에 있는 code와 증거로 보인 것이다. phase 1(main `06ebcd3`)에 "충족(branch)"로 적은 행(2·4·7·8·9·10·11·12·16)은 PR #45의 code(`b6c1234`, code는 `1f92b92`와 같다)로 보인 것이었고, 그 code는 이제 main의 code와 같다(위 "판정 요약"). main `dde676b` 자신의 CI 결론은 Exit Criterion 19가 본다: 그 run이 실패하면 이 행들을 다시 본다. "증거"의 **재사용**은 P1-003E 전의 증거가 그대로 유효한 것(ADR-034 결정 6이 바꾸지 않는다고 적은 길), **새것**은 PR #45가 더한 test와 두 Mac 측정이다.

| # | Exit Criterion | 판정 (제안) | 증거 | 재사용 / 새것 |
|---|---|---|---|---|
| 1 | Worker Enrollment | 충족(main) | P1-001A([증거](../evidence/P1-001A/README.md)): 등록 code·CSR 발급 test. gate smoke(실행 2–6), 두 Mac 실행 1·2의 a. P1-003E의 두 Mac 측정은 등록 절차를 따로 재지 않았다 | 재사용. main 끝 CI로 회귀(19) |
| 2 | mTLS 및 인증서 자동 갱신 | 충족(main). 한계: 7일을 실제 시계로 넘긴 갱신은 없다 | P1-001D([증거](../evidence/P1-001D/README.md)): `TestWorkerRenewsAndFollowsTheGateway`, `TestRenewal`, ADR-031. P1-001C: `TestWSSUpgrade`. 새 RPC: `internal/gateway/config_test.go`의 `TestConfigCallsAreAuthenticated`가 `AwaitConfig`를 다른 설정 RPC와 함께 두 전송에서 인증서 없음, registry가 거절한 인증서, 그 인증서의 것이 아닌 scope로 부른다(PR #45), `TestImmediateAwaitConfigIsLimited` | 재사용 + 새것(새 RPC의 인증) |
| 3 | Heartbeat | 충족(main) | P1-001B: `TestWorkerConnectsThroughTheGateway`. gate smoke의 RTT 20쌍(실행 1·3·6), 두 Mac RTT(실행 1·2), WSS RTT 20쌍. 폐기 뒤 거부는 다음 heartbeat에서(15 s 주기) | 재사용 |
| 4 | gRPC 및 WSS Fallback | 충족(main) | P1-001C([증거](../evidence/P1-001C/README.md)): `TestTransportPolicy`, `TestBlockedHTTP2`, `TestForcedWSS`, 두 전송의 계약 test, [두 Mac WSS 실행](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md). 새것: `internal/gateway/await_test.go`의 `TestAwaitConfig`(두 전송), `TestAwaitConfigHeldAcrossTransports`. 두 Mac 최종 실행의 시나리오 11(B만 WSS, 양쪽 WSS) 80건: 최대 7.93 s, 30 s 초과 0(`context/evidence/P1-003E/measurement/final_b6c1234_tables.md`) | 재사용 + 새것 |
| 5 | 재접속 Replay | 충족(main) | P1-001D: `TestUpdatesReplayOverTheStream`, `TestUpdatesReplayAfterTheAck`. 그 test가 CI에서 한 번 실패한 원인(test의 시간 가정)은 PR #47(main `06ebcd3`)이 test만 고쳐 없앴다. 두 Mac 실행 2의 d | 재사용. main 끝 CI로 회귀 |
| 6 | Fencing | 충족(main) | PostgreSQL을 쓰는 통합 test: `TestUpdatesReplayOverTheStream`(`internal/controlplane/renewal_integration_test.go` 642행. 766행부터: 같은 미확인 갱신을 둘째 stream에 다시 보내고 첫 stream의 ACK를 fencing한다), `TestWorkerSession`(`internal/enrollment/session_integration_test.go` 84행: 대체된 stream의 heartbeat가 `ErrSessionReplaced`), `TestUpdatesReplayAfterTheAck`(`internal/enrollment/update_integration_test.go` 313행). 전송을 넘는 fencing의 `TestCrossTransportReplayAndFencing`(`internal/gateway/wss_test.go`)은 registry의 epoch 조건을 흉내 낸 fake(`fencedRegistry`)로 돈다: PostgreSQL이 아니다. ADR-034 결정 6: replay와 fencing은 바꾸지 않는다 | 재사용. main 끝 CI로 회귀 |
| 7 | 설정 동기화 30초 이내 | **전체로 충족이 아니다.** (a) 30초의 지연: 보였다(main: 잰 code가 main의 code와 같다), 소유자가 뺀 두 경우를 뺀 범위에서. 두 Mac 동기화 측정(P1-003E 최종 실행)의 Control Plane도 같은 고친 사본, 곧 `--gateway-wss`를 더한 Compose 정의로 돌았다(PRD 측정 기록 "실행 구성의 정정과 보충" 1. 그 harness가 바꾼 것을 적은 기록은 저장소에 없다): 지연 값은 `b6c1234`에서 build한 binary(그 source는 main `dde676b`와 code가 같다)로, 그 option 하나를 더한 stack에서 잰 그대로다. 뺀 두 경우는 풀리지 않았다. (b) 지시 19 §4의 보호("파일 변경 유실 방지", "부분 저장 파일의 잘못된 게시 방지"): **지켜진다고 보이지 않았다** — 두 예외 밖의 동작 셋, P1-003J가 고친다 | (a) 정의: 지시 19 §2(원본 PC의 저장을 마친 때 → 다른 온라인 PC의 적용을 마친 때, 게시를 시작으로 삼지 않는다). 범위: 지시 21이 뺀 두 경우(ADR-034 한계 12의 크기 상한 가까이의 일부 게시 → P1-003F Medium, P2 종료 전. 한계 15의 여러 PC의 잇단 게시 → P1-003G High, P3 종료 전). 측정: [P1-003E 증거](../evidence/P1-003E/README.md)와 `measurement/final_b6c1234_tables.md`·`final_b6c1234_trials.csv`: 정상 온라인(시나리오 1–7과 11) 380건, 최소 1.23(아래 주의) / 평균 4.81 / P95 6.80 / 최대 7.93 s, 30 s 초과 0, 성공 380/380, 내용 일치 380/380. 지연을 잰 모든 시행 466건 최대 11.40 s, 30 s 초과 0. 고치기 전 main `b9f7638` 60건: 30 s 초과 56. (b) ① ADR-034 한계 2(P1-003E가 약하게 한 것): 쓰다가 2초 넘게 쉬면 쓰다 만 내용이 게시된다. 5초 쉰 덧붙인 시나리오 10/10(`final_b6c1234_trials.csv` 312–321행 `p5_partial_5s`, P1-003E 증거 README 61행). ADR-034 전에는 12–18초 넘게 쉬어야 그랬다: 빨라진 대신 이 보호가 약해졌다. ② ADR-034 한계 14(P1-003E 전부터 있다): 게시를 보내는 사이(보통 1–2초)에 앞의 내용으로 되돌린 파일이 올린 내용으로 덮어써진다(`internal/worker/configsync/apply.go` 368–369행, `sync.go` 1273–1283행). ③ ADR-016 한계 19(151–153행, P1-003E 전부터 있고 소유자가 승인한 ADR의 한계): Worker가 revision을 놓는 순간 같은 파일에 쓴 저장을 그 PC에서 잃는다. 부하를 준 test 36회 중 5회(BL-069) | 새것. 아래 "동기화 성능 개선 전후 비교"의 주의, "알려진 제한사항"의 미해결 결함 셋 |
| 8 | Conflict 처리 | 충족(main) | 재사용: P1-002 `TestPublishIsCompareAndSwap`, `TestConcurrentPublishHasOneWinner`, P1-003B `TestTheSameLinesChangedOnTwoPCsConflict`, `TestAConflictIsResolved`, 두 Mac 실행 1·2의 b. 새것: 최종 실행의 시나리오 8, 3건: 세 번 모두 한쪽에 충돌로 보고(10.5–10.6 s 뒤), 두 내용이 이력에 있고, 푼 뒤 두 PC가 같은 revision(conflicts 0, pending 0) | 재사용 + 새것 |
| 9 | Revision 및 Rollback | 충족(main), 시험한 경우 안에서. 게시 창 안의 되돌림이 덮어써지는 것(ADR-034 한계 14)은 7행의 (b) | 같은 논리 revision과 내용: 최종 실행 380/380 내용 일치, trials의 `head_seq`·`applied_seq`. rollback: P1-003C·P1-002C의 test(`restore_test.go`, `rollback_integration_test.go`), ADR-017·ADR-030 | 새것(revision) + 재사용(rollback) |
| 10 | Tenant Isolation | 충족(main), P1의 범위에서(AT-001·AT-019·AT-026은 PARTIAL) | 재사용: P0-003의 RLS, P1-005B의 API 범위, P1-004C의 복원 격리 대조. 새것: 새 호출의 답(바뀌었다/아니다)이 그 Worker가 따르는 scope만 본다 — `internal/configrepo/await_test.go`의 `TestAwaitOnlyFollowedScopes`, `TestAwaitDifferentHeads` | 재사용 + 새것 |
| 11 | Secret Exclusion | 충족(main) | 재사용: P1-002 `TestReceiveRefuses`, `TestGitleaksRefusesSecretsHoweverTheyAreDressed`, P1-003B `TestFilesThatCannotBePublishedAreLeftOut`, `TestSurveyExcludesSecretNameBeforePublication`, 두 Mac 실행 2의 c. 이 test들은 PR #45의 CI(run 51335603896 `b6c1234`, run 51373112351 `3147e8e`)에서 통과했다. 두 Mac 최종 실행에는 비밀 파일의 시나리오가 없다 | 재사용(새 게시 경로 위에서 CI로) |
| 12 | Offline Recovery | 충족(main), 시험한 경우 안에서. 첫 재접속이 30초보다 길었다(정상 온라인 밖). 지시 19 §4의 보호는 7행의 (b) | 최종 실행의 시나리오 9, 3건: 세 번 모두 수렴(trials의 `converged` True, 두 PC의 `applied_seq`가 `head_seq`와 같다), 두 방향 모두 같은 내용(SHA-256)이고 두 PC의 directory가 같았다(`measurement/final_b6c1234_s8_s9_s10.json`의 `A>B_matched`·`B>A_matched`·`trees_equal_after`). 길을 다시 연 때부터 적용까지 첫 번째 36.4 s(A→B)·42.2 s(B→A), 나머지 2.6–10.2 s(P1-001B의 재접속 backoff). 시나리오 10(Worker 재시작) 6건 모두 수렴, 0.92–6.42 s. 재사용: P1-003B의 offline test, 두 Mac 실행 2의 d. 도구의 표가 시나리오 9의 `content identical`을 0/3으로 적는 것은 도구가 그 열을 채우지 않은 것이다(증거 README "이 세 시나리오의 `content_identical` 열을 읽는 법", 아래 "기록끼리 어긋나는 것") | 새것 + 재사용 |
| 13 | 감사 로그 및 무결성 | 충족(main) (AT-024 PARTIAL) | P1-004B: 감사 hash chain, `controlplane audit verify`·`export`, ADR-024. P1-004B의 승인 기록은 소유자 확인 전의 해석이다(사람이 정할 것 5-1) | 재사용 |
| 14 | Backup 및 Restore | 충족(main). 한계: RPO가 목표와 견줄 수 없다 | P1-004C: `TestBackupRestore`, run 50988316166의 `RPO upper bound 594.894639ms, RTO 5.942402897s` | 재사용 |
| 15 | Docker Compose 배포 | 충족(main) | P1-006: CI job `linux amd64 (compose)`(main `06ebcd3`의 run 51254959052 성공, PR #45 head의 run 51373112351 성공), 두 Mac 실행과 P1-003E 측정의 Control Plane이 Compose로 돌았다. P1-003E 측정과 PRD 20·26행 측정의 Compose 정의에는 `--gateway-wss`가 더해져 있었다(Exit Criterion 7 (a), 17) | 재사용 |
| 16 | 실제 두 PC 연동 테스트 | 충족(main) (macOS 두 대) | [실행 1](../evidence/P1-GATE/two_mac_run_1/two_mac_run_1.md), [실행 2](../evidence/P1-GATE/two_mac_run_2/two_mac_run_2.md), [두 Mac WSS 실행](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md), P1-003E 최종 실행(지시 19 §5의 시나리오 열하나 모두, 양방향, 시행 478) | 새것 + 재사용. 실제 NAT·LAN의 직접 연결은 보지 않았다(앞 실행은 SSH 역방향 터널, 최종 실행의 연결 경로는 증거에 적혀 있지 않다): AT-004의 몫(BL-048) |
| 17 | 성능 및 메모리 측정 | **부분**: 값은 PRD의 세 목표를 크게 밑돈다. 그러나 잰 stack이 제품 Compose 정의 그대로가 아니다(`--gateway-wss` 한 단어) | 지시 19 §5의 값 모두(위 7)와 Worker의 CPU·RSS. **PRD의 목표값**([nfr_b6c1234/](../evidence/P1-GATE/nfr_b6c1234/SUMMARY.md), 2026-12-23 16:03–16:20Z, Mac mini M4 16 GB인 둘째 Mac에서, code `b6c1234` = main의 code, 측정 agent의 실행). **잰 stack**: 측정 사본의 `deploy/compose/compose.yaml`과 `scripts/compose.py`의 allowlist에 `--gateway-wss`가 더해져 있었다(앞선 두 Mac 동기화 측정의 harness가 고친 사본을 이어 썼다. 다른 source 차이는 없다: 측정 기록 "실행 구성의 정정과 보충" 1). 저장소의 정의(`deploy/compose/compose.yaml` 66–72행, `scripts/compose.py` 428행)에는 그 option이 없다. PRD 26행 합산 idle(Worker·사용자 없이) — container `control`+`db` 중앙값 230 MiB(최대 294), VM 안의 사용 중 메모리 중앙값 1,017 MiB(최대 1,120), host 쪽으로 가장 넓게 잡은 값(Docker VM process footprint 최대 1,817 MiB + 다른 Docker Desktop host process 최대 857 MiB) 약 2.6 GiB, 목표 4 GB. PRD 20행 제어 API p95(동시 사용자 5, Worker 3이 연결된 채로) — 같은 Mac 31.5 ms(6,316 요청), 다른 Mac 71.0 ms(4,878 요청), 목표 500 ms. 이벤트 반영 p95 — 301 ms(변경 120건, 120/120 도착), 목표 2 s. API와 이벤트의 요청은 API listener로 갔고 gateway를 지나지 않았다. Worker의 전송은 기록되지 않았다(Worker log를 지웠다). 위 수는 CSV에서 다시 계산해 같았다 | 새것. 한계는 아래 "PRD 20행·26행의 측정". 다시 잰다(아래 "orchestrator의 결정"의 "다시 재기") |
| 18 | 필수 테스트 및 독립 리뷰 | **충족이 아니다** | main까지의 P1 task: 위 "전체 P1 Task 완료 현황"(ADR-018 이후의 task는 두 독립 리뷰. P1-000–P1-003C는 그때 규칙대로 독립 리뷰 없음, 소급은 BL-023). PR #45: code는 Codex CLI 14차 `b6c1234` PASS, 새 문맥의 Claude reviewer 13차 `1f92b92` PASS(code가 같다), 서버 쪽은 새 문맥의 Claude reviewer `139a58d` PASS. 문서·증거 commit: `699eee6`에서 Codex 15차·Claude 14차 FAIL(medium), head `3147e8e`에서 Codex 16차·Claude 15차 둘 다 PASS. head의 CI run 51373112351 job 다섯 성공. **충족이 아닌 까닭 둘**: (1) OPS-007(PR #36: 이 gate의 CI 증거를 내는 workflow, main `5ad04ab`)은 독립 리뷰가 끝나기 전에 소유자가 merge했다(2026-12-22T05:27:42Z). 그 리뷰는 PR #37에서 이어졌고 닫히지 않았다(3차: Codex FAIL — H1 일부 열림, 소유자의 runner 등록 결정을 기다린다. Claude PASS. PR #37 본문: "통과가 아니다"). orchestrator는 이 리뷰를 조건에 센다(아래 "orchestrator의 결정"). (2) 이 gate 보고서 자신의 리뷰: 통과 전이다(아래 "독립 리뷰 결과"의 "이 보고서". 보고서는 마지막 회차의 결과를 담을 수 없다: PR과 증거 README에 적는다) | PR #45 본문의 리뷰 표, [P1-003E 증거](../evidence/P1-003E/README.md) "독립 리뷰", PR #37 본문의 리뷰 표(아래 "독립 리뷰 결과") |
| 19 | main CI 결과 | 충족(main) | main `dde676b`(PR #45의 merge): run 51375970409 **성공**(push, head `dde676b`, 2026-12-24 `gh run view 51375970409`로 확인: `linux amd64 (go, web, docs)`·`(integration)`·`(e2e)`·`(compose)` success, `macos arm64 (go)` skipped). 그 앞의 main `06ebcd3`: run 51254959052 성공(같은 모양) | macOS job `macos arm64 (go)`은 main의 push run에서 돌지 않는다(skipped: 앞의 main run들과 같다). 그 자리를 대신하는 것은 같은 tree(`3a642d621b97`)인 PR head `3147e8e`의 run 51373112351에서 그 job이 성공한 것이다 |

### Gate 항목 (P1 계획 24–36행)
판정은 제안이다. "CI"는 GitHub-hosted runner의 run이다(OPS-007, PR #36. 그 ADR-032는 PR #37에 있고 main에 없다).

| # | 항목 | 판정 제안 | 증거 | 한계 |
|---|---|---|---|---|
| 1 | virtual worker smoke (한 PC에서 Worker 2개) | 충족 | 자동 smoke `TestP1GateSmoke`(`internal/gatesmoke`, PR #39 main `6da7b0a`·#41 `2223657`): [증거 README](../evidence/P1-GATE/README.md)의 실행 2–6 exit 0. main `8c99c90`의 CI run 51078371585 통합 job(Linux amd64)에서 `ok …/internal/gatesmoke 56.408s`, 같은 run의 job `linux amd64 (compose)`에서 `PASS Linux control, embedded console, DB and two native mTLS Workers`. main `b9f7638`의 run 51092177890도 같은 job이 성공했다. [P1-001B 증거](../evidence/P1-001B/README.md)의 `TestWorkerConnectsThroughTheGateway`(같은 PC의 다른 state directory). [P1-006 증거](../evidence/P1-006/README.md)의 Compose smoke | 같은 host의 둘이다. smoke 실행 1의 test는 어느 commit에도 없다(재현할 수 없는 참고 기록). 수정 뒤 제품 주기의 긴 실행(실행 6)은 두 번째 Mac에서 한 번뿐이다. CI 로그는 package 단위 `ok`만 보았다 |
| 2 | real worker smoke (두 PC) | 충족 (macOS 두 대) | [실행 1](../evidence/P1-GATE/two_mac_run_1/two_mac_run_1.md)(PR #41): a–e PASS, 충돌 중 `config diff` 한 번 FAIL → 원인은 상대 경로 `--state-dir`(제품 결함), P1-003D(PR #43, main `9bac5d1`)가 고쳤다. [실행 2](../evidence/P1-GATE/two_mac_run_2/two_mac_run_2.md)(PR #44, main `9bac5d1`의 binary, 모든 Worker 명령에 상대 경로): **a–e PASS**, 그 diff도 exit 0 | Linux·Windows 실기기 없음(D2, 아래 결정 2). 두 Mac의 연결은 SSH `-R` 터널로 loopback에 붙인 것이다: 실제 NAT·LAN·방화벽을 지나지 않았다. 브라우저 대신 curl, key는 `--key-storage file`(실제 Keychain 아님). 실행 2에서 `config resolve --theirs`, 충돌 없는 쪽의 diff, link를 거친 작업 directory의 상대 경로, `config.rejected` 감사는 보지 않았다. 실행과 기록은 작성 쪽이 했다(PR 리뷰는 기록을 읽은 것) |
| 3 | conflicting revisions | 충족 | [P1-002](../evidence/P1-002/README.md): `TestPublishIsCompareAndSwap`, `TestConcurrentPublishHasOneWinner`, `TestPublishConfig`·`TestConfigErrors`(409 `parent_mismatch`). [P1-003B](../evidence/P1-003B/README.md): `TestTheSameLinesChangedOnTwoPCsConflict`, `TestAConflictIsResolved`, `TestAPublicationOnAnOldHeadIsSentAgain`. [P1-004E](../evidence/P1-004E/README.md): 화면의 충돌 표시. 두 Mac 실행 1·2의 b(gRPC `parent_mismatch`, 세 hash로 양쪽 편집 보존, `--mine` 뒤 합의). 실행 1은 REST 409도 따로 확인 | 실행 2는 REST 409를 다시 보지 않았다. 충돌 표본은 한 파일 한 번이다 |
| 4 | secret exclusions | 충족 | P1-002: `TestReceiveRefuses`(30개가 넘는 사례), `TestGitleaksRefusesSecretsHoweverTheyAreDressed`, `TestDevicePaths`. P1-003B: `TestFilesThatCannotBePublishedAreLeftOut`, `TestAFileTheControlPlaneRefuses`. gate smoke의 c와 [`TestSurveyExcludesSecretNameBeforePublication`](../../internal/worker/configsync/secret_name_test.go)(변형 `mutation_secret_name.txt`로 검출 확인). 두 Mac 실행 2의 c: `auth.json`(`path.secret_name`)과 합성 `sample.toml`(`secret.github-pat`)이 A에서 빠지고 B와 서버 파일 목록에 없다 | 합성 패턴 하나와 이름 규칙 하나다. 서버 검사 중 임시 저장 여부는 검증하지 않았다(증거 README). 실행 2에서 `config.rejected` 감사는 보지 않았다 |
| 5 | offline | 충족 | P1-003B: `TestTheSameFileChangedInTwoPlacesIsMerged`, `TestAnAnswerThatDidNotArriveAndAnotherPCWentOn`, tombstone의 `TestALostRecordNeitherRemovesNorBringsBack`. 두 Mac 실행 2의 d: B 미연결 중 5번 게시, 재접속 0.319 s(Mac 2 로그 그대로) 뒤 5번 적용 보고. P1-001D(PR #38, main `8c99c90`): ack 기준 replay `TestUpdatesReplayOverTheStream`, `TestUpdatesReplayAfterTheAck`. P1-001C(main `b9f7638`)의 두 Mac WSS 실행: 터널 단절 뒤 WSS로 다시 붙음 | 두 Mac 실행 1·2의 offline은 Worker process를 SIGINT로 멈춘 것이다(터널은 살아 있었다). 끊긴 시간은 약 45 s다. 망 단절은 WSS 실행의 터널 끊기뿐이다 |
| 6 | revoke | 충족 | P1-001A·P1-001B: `TestRevokedWorkerHasNoSession`, `TestStreamEndsOnAProtocolViolationOrARefusal`, `TestWorkerConnectsThroughTheGateway`. gate smoke e와 변형 `mutation_heartbeat_verify.txt`(heartbeat의 인증서 재확인을 지우면 smoke가 실패). 두 Mac 실행 2의 e: 폐기 응답 → B 거부 log 약 14.7 s(시계 보정), 재접속 없음, 재시도 exit 1, A는 연결 유지. WSS 실행의 폐기 뒤 거부와 exit 1 | 거부는 다음 heartbeat(15 s 주기)에서 일어난다: 즉시가 아니다. 폐기 직후 화면의 `connected=false`와 실제 stream 종료 사이에 약 14.7 s의 차이가 있다(실행 기록 관찰 3) |
| 7 | backup restore | 충족 | P1-004C(PR #35, main `37df047`, `DONE`): [증거](../evidence/P1-004C/README.md). `make restore-test`를 hosted Linux에서 따로 돌린 run 50988316166(PR #35의 `6dd8947`): `TestBackupRestore` PASS, `RPO upper bound 594.894639ms, RTO 5.942402897s`([출력](../evidence/P1-004C/ci_restore_job_50988316166.txt)). `TestBackupRestore`는 `make test-integration`에도 든다: main `8c99c90`의 run 51078371585에서 `internal/configrepo` package `ok` | RPO는 훈련이 스스로 둔 간격이라 목표(개인 1h/4h)와 견줄 수 없다. RTO는 fixture 하나(tenant 3, revision 3)에서 잰 것이고 장비 확보·오프사이트 회수는 들지 않는다. 설치 전체의 복원만 했다(tenant별 내보내기 없음). AT-025·AT-026 `PARTIAL` |
| 8 | latency/memory 측정 | **부분**(Exit Criterion 17과 같은 까닭) | 아래 "실측 값"(P1-003E 전과 PRD 20행·26행의 측정), "동기화 성능 개선 전후 비교"(P1-003E 최종 실행) | PRD 22행의 30초는 main의 code로 채운다(Exit Criterion 7). heartbeat RTT의 두 PC 표본이 1–2쌍(WSS 20쌍)이다. PRD 20·26행 측정의 한계는 Exit Criterion 17과 같다 |

### P1에서 도입·진전된 정책의 수용시험
상태 값은 지금 `docs/TRACEABILITY.csv`와 `evals/CASES.json`의 값이다. 이 보고서는 둘의 상태를 바꾸지 않았다(`scripts/validate_bundle.py` 16행이 두 파일의 상태가 같기를 요구하고, `evals/`는 이 작업이 고치지 않는다). "제안"은 사람이 정한다.

| 정책 / AT (First phase) | 지금 상태 | 수용 기준 | 증명된 것 | 증명되지 않은 것 | 제안 |
|---|---|---|---|---|---|
| POL-002 / AT-002 (P1) | PARTIAL | 로컬 설치와 별도 Worker 연결, 설정 기반 배포 검증 | Compose 배포와 native Worker 둘(P1-006). hosted Linux의 job `linux amd64 (compose)`(run 51092177890). 두 Mac 실행은 `make dev-up`의 Compose stack에 다른 PC의 Worker를 붙였다 | Linux host 실기기의 배포, 운영 환경 | `remaining`의 "self-hosted CI와 실제 2대 검증 대기"는 낡았다: 고칠 것을 제안. PASSED 여부는 사람 |
| POL-004 / AT-004 (P1) | PARTIAL | NAT 뒤 연결 및 재연결; 인증서 폐기 후 접속 실패; 재접속 replay, 연결 중 인증서 갱신, gateway pin 전달(P1-001D); gRPC·WSS 공통 계약과 전송 전환 시 fencing(P1-001C) | 폐기 후 거부(P1-001A/B, 두 Mac e), 재연결(P1-001B, 두 Mac d), replay·갱신·pin 전달(P1-001D), WSS fallback과 두 전송의 계약·fencing(P1-001C, main `b9f7638`, 두 Mac WSS 실행) | 실제 NAT(터널만), HTTP/2를 막는 실제 중간 장비(relay로 흉내), 7일을 실제 시계로 넘긴 갱신, 실제 Keychain, Linux·Windows Worker 실행 | PARTIAL 유지. `evidence`에 P1-001D·P1-001C와 두 Mac 실행을 더하고 `remaining`에서 끝난 것을 빼는 것을 제안 |
| POL-008 / AT-008 (P1) | PARTIAL | 두 PC 양방향 변경 비교 및 충돌 표시, 동일 revision 확인 | P1-002·003A–D·004E의 test, 두 Mac 실행 b·c·d(양방향, 충돌, 같은 revision의 hash). P1-003E(PR #45, main `dde676b`): 30초(지시 19 §2)를 두 Mac 380건으로, 내용 일치 380/380 | 지시 21이 뺀 두 경우(P1-003F·P1-003G), 실제 Runtime 설정으로의 변환(P2 adapter), Linux·Windows | PARTIAL 유지. `remaining`에 P1-003F·G를 적고 "실제 두 PC에서의 실행"은 채워졌다고 갱신 제안(BL-010) |
| POL-023 / AT-023 (P1) | PARTIAL | 작업 이벤트 재접속 재생 및 승인/중단 UI | 서버 재생(P1-004A), 브라우저 재생(P1-004D, Chromium) | 승인/중단 UI(P3), Firefox·Safari | 그대로 |
| POL-024 / AT-024 (P1) | PARTIAL | Trace로 실행-판단-평가 연결, secret redaction | 감사 hash chain과 trace 기반(P1-004B) | 판단·평가 연결(P3), 전체 경로 redaction | 그대로 |
| POL-025 / AT-025 (P1) | PARTIAL | 복구 실측 RPO/RTO 기록, 파생 리빌드 및 삭제 tombstone 유지 | 복구 훈련과 RPO 상한·RTO(P1-004C), 설정 저장소 삭제의 유지 | 파생 리빌드(P4), 목표와 견줄 수 있는 RPO | 그대로 |
| POL-001 / AT-001 (P0) | PARTIAL | 조직 활성화 시 개인 데이터 비노출 | DB(P0-003)와 API(P1-005B) | 설치·UI 경로 | 그대로 |
| POL-019 / AT-019 (P0) | PARTIAL | 권한 위조·교차 tenant·secret 전송 거부 | 세션·CSRF(P1-005A), tenant 범위와 역할(P1-005B), Worker 인증서(P1-001A), 감사·redaction 일부(P1-004B), 게시의 비밀 검사(P1-002) | 실제 provider 전송 차단(P2), 전 경로 redaction | 그대로 |
| POL-026 / AT-026 (P0) | PARTIAL | 다중 tenant 접근 테스트, 독립 백업 복원 | DB 계층 접근, 설치 전체의 다른 cluster 복원과 격리 대조(P1-004C) | API 경로의 접근 test가 이 항목에 없다, tenant별 내보내기 | 그대로 |
| POL-028 / AT-028 (P0) | PARTIAL | 핵심 모듈의 독립 계약, macOS/Linux 빌드 및 smoke | Linux amd64 CI에서 binary를 띄우는 smoke(gatesmoke, compose, e2e), 계약에서 생성한 code로 gateway·Worker 통신 | Assignment·Cancel·Result 계약의 구현, Linux 실기기 | PARTIAL 유지. `remaining`의 "CI의 Linux amd64 실행 확인"은 run 51078371585·51092177890으로 채워졌다: 갱신 제안 |
| POL-029 / AT-029 (P0) | PARTIAL | Phase gate 미충족 시 다음 단계 착수 금지 | P0 gate 한 번과 이 P1 gate를 절차로 지킨다: ACTIVE_TASKS에 P2 task는 없다 | 자동 강제 장치 | 승인 뒤 `evidence`에 이 보고서를 더하는 것을 제안 |

POL-003(P0, AT-003)은 P1에서 진전이 없다(`NOT_RUN`). POL-030/AT-030은 `PASSED`이고 `make docs-check`가 매번 본다.

## 실제 테스트 결과 및 증거
- task마다의 명령과 출력은 각 task의 `context/evidence/<task>/` README와 ACTIVE_TASKS의 `delivery.tested`에 있다(위 표의 링크). main에 들어간 뒤의 확인은 merge 뒤 main CI run(위 표)이다.
- gate 자체의 증거: [context/evidence/P1-GATE/](../evidence/P1-GATE/README.md)(smoke 실행 1–6, 두 Mac 실행 1·2, 옛 서버의 시나리오 12), [decision7/](../evidence/P1-GATE/decision7/README.md)(ADR-029 결정 7의 (가)–(다), main `30e43af` 때와 [later_commits_dde676b.txt](../evidence/P1-GATE/decision7/later_commits_dde676b.txt)의 main `dde676b` 때), 감사 도구 출력 [pr_audit_b9f7638.txt](../evidence/P1-GATE/pr_audit_b9f7638.txt)(main `b9f7638` 때)와 [pr_audit_dde676b.txt](../evidence/P1-GATE/pr_audit_dde676b.txt)(main `dde676b` 때).
- P1-003E(PR #45, main `dde676b`): [증거 README](../evidence/P1-003E/README.md)(누가 무엇을 했나, 명령과 결과, 독립 리뷰), [measurement/](../evidence/P1-003E/measurement/)(최종 실행의 표 `final_b6c1234_tables.md`, 시행 478건 `final_b6c1234_trials.csv`, 시나리오 8·9·10의 시행 기록 `final_b6c1234_s8_s9_s10.json`, 옛 서버 호환 40건 `oldserver_b6c1234_trials.csv`). PR #45의 CI: `b6c1234`의 run 51335603896 성공(job 다섯), head `3147e8e`의 run 51373112351 성공(job 다섯). 이 branch가 그 README의 문서 표기 low(두 reviewer가 backlog로 분류한 것)를 고쳤다: 잰 값과 판정은 바꾸지 않았다.
- (라) gate 수용 기준의 main 끝 실행: main `dde676b`의 CI run 51375970409 **성공**(push, head `dde676b`, 2026-12-24 `gh run view 51375970409`로 확인: `linux amd64 (go, web, docs)`·`(integration)`·`(e2e)`·`(compose)` success, `macos arm64 (go)` skipped). 그 run의 job이 gate 수용 기준의 자동 검사(`TestP1GateSmoke`가 드는 통합 job, Compose smoke, e2e, 문서·계약 검사)를 돈다. macOS job `macos arm64 (go)`은 main의 push run에서 돌지 않는다(skipped: 앞의 main run들과 같다). 그 자리를 대신하는 것은 같은 tree(`3a642d621b97`)인 PR head `3147e8e`의 run 51373112351에서 그 job이 성공한 것이다. 두 Mac 측정은 CI가 하지 않는다: 그 code가 main의 code와 같다는 것이 근거다(Exit Criterion 7). `b9f7638`에서 돌린 중간 실행이 있으나 그 출력은 받지 못했다: (라)에 쓰지 않았다.

### 조건 8의 보안 점검: 공급망, 비밀값 scan, 위협 모델, 정책 준수 (2026-12-26, main `61699d7`. 준비한 것이고 이 보고서의 판정을 바꾸지 않는다)
ADR-038 결정 2의 조건 8은 "공급망 점검, 비밀값 scan, 위협 모델의 갱신, 정책 준수의 기록"을 요구한다. 아래는 P1-003J(PR #50)가 main에 들어오기 전의 main에서 돌린 것이다. P1-003J가 들어간 main에서 세 점검을 다시 돌려 그 결과로 이 절을 바꾼 뒤에 조건 8을 판정한다. 그때까지 이 절의 결과는 판정의 근거가 아니다. 증거는 [context/evidence/P1-GATE/](../evidence/P1-GATE/)에 있고 작성 쪽(agent)의 실행이다: 독립 reviewer가 아직 보지 않았다.

- **공급망**: `make supply-chain`(CI의 `linux` job이 돌리는 것과 같은 script, `ci.yml` 93–97행)을 main `61699d7`에서 macOS arm64로 돌렸다. 종료 상태 0, govulncheck는 "No vulnerabilities found", osv-scanner는 취약점 줄을 내지 않았다. SBOM에 Go 34, npm 501 component. 출력과 도구 version은 [supply_chain_61699d7.txt](../evidence/P1-GATE/supply_chain_61699d7.txt). 웹 의존성의 license 목록에 `LGPL-3.0-or-later`와 `MPL-2.0`이 있다: 목록에 적혔을 뿐 이 절은 판정하지 않았다(위협 모델 T-17: license 판정은 P5-003).
- **비밀값 scan**: gitleaks 8.30.1(`mise.toml`의 고정)을 `gitleaks git --redact=100`(이력 전체, commit 927개)과 `gitleaks dir --redact=100`(작업 tree)로 돌렸다. **둘 다 종료 상태 1이고 걸린 것은 이력 148건, 작업 tree 74건이다**(규칙은 모두 `generic-api-key`). 값은 기록하지 않았고 파일·줄·commit만 [gitleaks_61699d7.txt](../evidence/P1-GATE/gitleaks_61699d7.txt)에 있다. 작성 쪽의 읽기는 거짓 양성이다: 138건은 OPS-009의 감사 기록(`context/evidence/OPS-009/candidates/*.json`)의 `key` 항목에 든 후보 식별자 문자열이고, 8건은 2026-12-22의 scan이 이미 적은 Go test 파일의 꾸며 낸 상수이고, 2건은 `internal/gateway/wss_limits_test.go`의 WebSocket handshake 값이다(2026-12-22의 scan에 없던 것). 이 분류를 독립 reviewer가 확인하지 않았고, 허용 목록이나 baseline이 없어서 scan은 이 항목들을 매번 낸다.
- **위협 모델**: [THREAT_MODEL.md](../../docs/security/THREAT_MODEL.md)를 마지막으로 고친 PR은 #37(`cb37a8b`)이다. 그 뒤 main에 들어온 PR 여섯(#51, #48, #52, #53, #55, #54)을 문서에 대어 보았다: 제품 code, 계약, CI, script를 바꾼 것이 없고, 통제의 서술을 바꾼 것은 #51(Phase 전환의 조건부 사전 승인)과 #48(backlog의 task 편입)이다. 머리말, 통제의 요약, T-17, T-19, T-20, POL-019 표와 열린 위험 59번(저장소 자신의 비밀 scan이 CI에 없다)을 사실대로 고쳤다. 정책과 통제의 결정은 바꾸지 않았다. PR별 표와 소유자의 결정이 필요한 것은 [threat_model_review.md](../evidence/P1-GATE/threat_model_review.md)에 있다. P1-003J는 main에 없어 반영하지 않았다.
- **정책 준수의 기록**: 이 절은 정책별 준수 기록을 새로 쓰지 않았다. 있는 것은 `scripts/validate_bundle.py`(정책 30, 추적 30, 수용 사례 30의 기록 검사: 제품 test를 돌리지 않는다)와 `make docs-check`의 통과뿐이다. 정책 준수의 기록은 재판정 때 채울 항목으로 남아 있다.
- **덮지 못하는 것**: (1) 이 저장소 자신의 commit·파일에 대한 gitleaks scan은 CI에 없고 손으로 돌린 기록(2026-12-22, 2026-12-26)만 있다. (2) 공급망 점검은 lockfile 기준이다: container image의 OS package, 출시 서명, license 판정은 없다(T-17). (3) 위의 두 scan은 macOS에서 돌렸고 CI의 것은 Linux amd64다. (4) 소유자의 결정이 필요한 것: 저장소의 gitleaks scan을 CI에 넣을지(workflow의 변경이라 명시 승인 대상)와 거짓 양성 148건을 어떻게 다룰지.

### PRD 20행·26행의 측정 (2026-12-23 16:03–16:20Z, Mac mini M4 16 GB)
출처: [nfr_b6c1234/](../evidence/P1-GATE/nfr_b6c1234/SUMMARY.md)(측정 agent가 가린 사본: 요청마다·이벤트마다·메모리 표본마다의 CSV, 도구). 측정 agent(Claude)의 실행이고 독립 재현이 아니다. 처음 잰 값 그대로이고 다시 잰 것이 없다고 그 기록이 적는다. code는 `b6c1234`(main `dde676b`의 code와 같다). 대상 장비는 둘째 Mac(Mac mini M4 16 GB, Docker Desktop VM 할당 7.75 GiB)이고 Compose stack(`control`: Control Plane·웹 콘솔·Worker gateway, `db`: PostgreSQL)을 그 측정만의 project·volume·시험 data로 올렸다. **모집단이 둘이다**: idle 메모리(A)는 Worker 0개·사용자 세션 0개로, 제어 API(B)와 이벤트(C)는 그 뒤 Worker 셋이 같은 Mac에서 연결된 채로 쟀다. **잰 stack은 제품 Compose 정의 그대로가 아니다**: 측정 사본의 `deploy/compose/compose.yaml`과 `scripts/compose.py` allowlist에 `--gateway-wss`가 더해져 있었고(측정 기록 "실행 구성의 정정과 보충" 1: 앞선 두 Mac 동기화 측정의 harness가 고친 사본을 이어 썼다. 다른 source 차이는 없다), 저장소의 정의(`deploy/compose/compose.yaml` 66–72행, `scripts/compose.py` 428행)에는 없다. 그래서 A는 gateway의 같은 TLS listener에서 WSS upgrade도 받게 켠 control process의 값이다(ADR-033 결정 2: "같은 TLS listener에서 WSS를 받는다". 새 listener나 port는 없다). 그 차이는 재지 않았다. B와 C의 요청은 API listener(`:8080`)로 갔고 gateway(`:8443`)를 지나지 않았다. B와 C 동안 세 Worker가 gRPC와 WSS 가운데 어느 쪽으로 붙었는지는 기록되지 않았다(Worker log를 측정 directory와 함께 지웠다). 아래 값은 이 보고서가 CSV에서 다시 계산해 같았다(p95는 순위로 고른 값).

| PRD 목표 | 값 | 목표 대비 |
|---|---|---|
| 26행: Control Plane/DB/Web 합산 idle ≤ 4 GB | (Worker 0·사용자 0) container `control`+`db`: 중앙값 230.0 MiB(최소 167.2, 최대 294.2, 표본 54, 353 s). VM 안의 사용 중 메모리(MemTotal−MemAvailable) 중앙값 1,017 MiB(최대 1,120). host에서 본 Docker VM process: RSS 최대 2,015 MiB, footprint 최대 1,817 MiB. 다른 Docker Desktop host process RSS 합 최대 857 MiB | 가장 넓게 잡은 값(footprint 1,817 + 857 MiB = 2,674 MiB ≈ 2.6 GiB)도 아래 |
| 20행: 제어 API p95 500 ms (동시 사용자 5·Worker 3, 외부 AI 시간 제외) | 같은 Mac의 client: 6,316 요청, p95 31.5 ms(p99 41.3, 최대 61.4). 다른 Mac의 client(같은 LAN, SSH 터널): 4,878 요청, p95 71.0 ms(최대 146.0). 성공한 응답만 보면 31.7 ms·71.5 ms | 아래 |
| 20행: 이벤트 반영 p95 2 s (연결 유지) | 열린 `GET /v1/events` stream에 변경 120건 모두 도착. 요청 전송 → 이벤트 수신 p95 301.3 ms(최대 317.4) | 아래 |
| 26행: CLI 사용 메모리는 별도 측정 | Worker(CLI) RSS: P1-003E 두 Mac 측정의 idle 30.9–34.7 MiB, 동기화 중 최대 40.2 MiB, 큰 directory 최대 56.8 MiB. AI CLI(P2)는 아직 없다 | 목표값 없음 |

**측정의 조건 가운데 수가 보여 주는 것을 좁히는 것** (측정 기록이 적은 것을 이 보고서가 읽은 것):
- **잰 stack에 `--gateway-wss`가 더해져 있었다**(위). 메모리는 그 option을 켠 stack의 값이고, Worker의 전송은 기록되지 않았다.
- **사용자 다섯은 한 계정(owner)의 다섯 세션이다.** 지금 API에는 member를 만드는 연산이 없다. tenant·권한이 다른 다섯 사용자의 부하는 아니다.
- **연산 혼합과 쉬는 시간은 측정 agent가 정했다**: 읽기 90%(여덟 연산), 쓰기 10%(`createProject`, `createWorkerEnrollmentCode`), 요청 사이 0–200 ms. 로그인·설정·tenant 전환, bundle 올리기·게시·rollback, enroll·revoke는 부하에 넣지 않았다. 다른 혼합(특히 게시)에서의 p95는 이 수가 말하지 않는다.
- **요청마다 새 TCP·TLS 연결**이다(keep-alive 없음): 수에 handshake가 들어 있어 브라우저보다 불리한 쪽이다(확인하지 않았다고 기록이 적는다). 같은 Mac 실행은 client가 서버와 CPU를 나눴고, 다른 Mac 실행은 SSH 터널을 지났다.
- **쓰기 하나는 대부분 거절의 지연이다**: `createWorkerEnrollmentCode` 응답 가운데 같은 Mac 271/276, 다른 Mac 276/276이 `429 too_many_enrollment_codes`(쓰지 않은 등록 code의 상한)였다. 서버가 뜻한 거절이고 오류 수에 들었다. 그 연산이 성공한 것은 같은 Mac의 5건뿐이다(다른 Mac은 같은 stack에서 이어 돌아 0건). 성공한 쓰기 전체(같은 Mac 330건, 다른 Mac 245건)의 p95는 15.3 ms·64.9 ms다.
- **이벤트는 한 종류다**: 다른 세션의 `rollback`이 낸 `config.published` 120건이다. Worker의 연결·끊김·폐기 이벤트는 재지 않았다. "요청 전송 → 수신"은 commit 시각을 모르는 데서 고른 상한 쪽의 지표다. 양 끝이 같은 host 시계다.
- **둘째 Mac은 다른 일을 하고 있었다**: 측정과 무관한 process(약 4.3 GB를 쓰는 Python process, AI CLI 여럿)가 돌았고 물리 메모리 13.45/16 GiB, **swap 4.23/5 GiB**를 쓰고 있었다. 그 압박이 지연과 host 쪽 메모리 수(RSS·footprint는 압축·swap으로 작게 보일 수 있다)에 준 영향은 재지 않았다. container와 VM 안의 수는 VM 안의 값이다. VM에 할당된 7.75 GiB는 쓰인 양이 아니다.
- **idle 창은 짧다**: stack을 올린 뒤 약 1–7분 사이의 353 s다. `control`은 33–160 MiB를 오르내렸고 원인은 보지 않았다. 오래 둔 뒤의 값과 부하 뒤의 idle은 없다(부하 중 합은 최대 443 MiB).
- 첫째 Mac(다른 Mac의 client 쪽)의 load average는 6.8–10.3이었다.

**판정 (제안): Exit Criterion 17과 gate 항목 8을 부분으로 본다.** 세 값은 PRD 목표보다 작고, 여유는 짝마다 다르다: 제어 API p95는 목표의 7분의 1쯤(500 ms 대 71.0 ms, 같은 Mac은 31.5 ms), 이벤트 반영 p95는 6.6분의 1쯤(2 s 대 0.30 s)이다. idle 메모리는 무엇을 세느냐에 달렸다: container 합 230 MiB(최대 294)와 VM 안의 사용 중 메모리 약 1.0–1.1 GiB는 4 GB에 크게 못 미치지만, host 쪽으로 가장 넓게 잡은 2,674 MiB(약 2.6 GiB)는 목표의 1.4–1.5분의 1쯤이고(4 GB를 십진으로 보느냐 이진으로 보느냐), swap을 쓰던 장비라 host 쪽 수가 작게 보였을 수 있다. 이 값들은 제품 Compose 정의에 `--gateway-wss`를 더한 stack의 것이다. 그 option은 API와 이벤트의 길을 지나지 않고 gateway의 같은 TLS listener에 WSS upgrade의 처리를 켠다(ADR-033 결정 2). 그것이 메모리에 주는 차이는 재지 않았다: 그래서 "제품 배포 그대로에서 쟀다"고 적지 않고 충족으로 보지 않는다. 다시 재는 것은 orchestrator가 정했다(아래 "orchestrator의 결정"의 "다시 재기"). 그때까지 이 절은 위의 실행이 보인 것과 보이지 않은 것만 적는다. **이 측정이 덮지 않는 것**: 제품 Compose 정의 그대로의 stack, Worker가 붙은 상태의 idle, 서로 다른 사용자 다섯, 게시·업로드가 섞인 부하, keep-alive 연결(브라우저), Worker 이벤트의 반영, 오래 둔 뒤와 메모리 압박이 없는 장비의 idle, 독립 재현.

### 실측 값 (P1-003E 전)
아래는 main `b9f7638` 또는 그 전의 binary로 잰 값이다. P1-003E의 값은 아래 "동기화 성능 개선 전후 비교".

표본이 작다. 최대값이 아닌 것은 그렇다고 적는다.

| 측정 | 무엇의 값 | 값 | 표본 | 출처 |
|---|---|---|---|---|
| heartbeat RTT, 두 Mac | B(두 번째 Mac, SSH 터널 경유) | 실행 1: 36.3 ms. 실행 2: 14.0, 20.7 ms | 1쌍, 2쌍 | 실행 1·2 기록 |
| heartbeat RTT, 두 Mac WSS | B, WSS | median 13.0 / p95 24.1 / max 35.1 ms | 20쌍 | [두 Mac WSS 실행](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md) |
| heartbeat RTT, loopback | A(Control Plane과 같은 Mac) | 실행 1: min 5.7 / median 24.4 / p95 67.2 / max 92.0 ms. 실행 2: 3.9 / 8.1 / 28.2 / 36.7 ms | 29쌍, 28쌍 | 실행 1·2 기록 |
| heartbeat RTT, 단일 host smoke (제품 주기) | A의 heartbeat와 그 ACK(Hello 제외, probe가 셈) | 실행 1: median 20.9 / p95 112.9 / max 162.0 ms. 실행 3: 14.7 / 117.6 / 153.1 ms. 실행 6: 9.5 / 11.0 / 16.3 ms | 20쌍씩 | `smoke_run_1.txt`, `_3`, `_6` |
| 게시 → 상대 Worker의 적용 보고 (서버 시각 `createdAt` → `reportedAt`) | 두 Mac | 실행 1: 8.02, 1.81, 7.99 s(B→A). 실행 2: 14.70, 15.99, 5.37 s(B→A). WSS 실행: 12.6, 16.1 s | 셋, 셋, 둘 | 실행 1·2 기록, WSS 실행 기록 |
| 같은 측정, 단일 host smoke (제품 주기) | `publish_to_applied_ns` | 실행 1: 10.81 s, 실행 3: 5.53 s, 실행 6: 17.37 s | 하나씩 | `smoke_run_1/3/6.txt` |
| 원본 PC의 파일 편집 → 상대 PC의 파일 | 두 Mac (0.05 s polling, 시계 보정은 각 기록대로) | 실행 1: 35.6 s. 실행 2: 37.2 s, 53.9 s(게시가 파일 하나를 거절당해 조회를 한 번 더 거친 표본). WSS 실행: 38.6 s(A→B), 38.6 s(B→A) | 다섯 | 실행 1·2 기록, WSS 실행 기록 |
| 편집 → 관찰의 상한, 단일 host smoke (제품 주기) | `edit_to_observed_ns`(A·B 보고와 REST 조회 대기를 포함한 상한) | 실행 3: 35.2 s, 실행 6: 47.4 s | 하나씩 | `smoke_run_3/6.txt` |
| 재접속 → 밀린 revision 적용 보고 | 두 Mac의 B | 실행 1: 0.235 s. 실행 2: 0.319 s(로그 그대로) | 하나씩 | 실행 1·2 기록 |
| 폐기 응답 → B의 거부 log | 두 Mac | 실행 1: 8.789 s. 실행 2: 약 14.7 s(시계 보정) | 하나씩 | 실행 1·2 기록 |
| RSS | Control Plane process, smoke의 f 단계 한 시점 | 실행 1–6: 24.3, 31.8, 23.2, 29.7, **157.0**, **88.6** MiB | 하나씩 | `smoke_run_1–6.txt` |
| RSS | Worker A process, 같은 시점 | 실행 1–6: 18.5, 22.4, 16.3, 21.6, 24.5, 24.0 MiB | 하나씩 | 같음 |

- 실행 2·4·5는 test가 조회 간격을 1초로 줄인 것이라 시간 값을 위 표에 넣지 않았다. RSS는 넣었다.
- 실행 5·6(두 번째 Mac에서 돌린 것)의 Control Plane RSS는 실행 1–4보다 3–6배 크다. 원인은 보지 않았다. 증거 README의 "Control Plane 23.2–31.8 MiB"는 실행 1–3의 범위다(아래 "기록끼리 어긋나는 것").
- P1-003E 전의 이 실행들에서는: 두 Mac 실행에서 RSS를 재지 않았고, PostgreSQL과 화면의 메모리와 CPU는 어디서도 재지 않았다. 그 뒤의 측정(P1-003E 최종 실행의 CPU·RSS, 위 "PRD 20행·26행의 측정"의 container·VM 메모리)이 그것을 채웠다.

## 실제 두 Mac 연동 결과
첫째 Mac(Control Plane은 Docker Compose, Worker A)과 둘째 Mac(Worker B). 실행 1·2와 WSS 실행의 연결은 SSH 역방향 터널로 둘째 Mac의 loopback에 gateway를 붙인 것이다(실제 NAT·LAN이 아니다). P1-003E 최종 실행의 연결 경로는 그 증거에 적혀 있지 않다(장비의 주소·이름·경로를 싣지 않았다고 적는다). 실행과 기록은 모두 작성 쪽이 했다(독립 리뷰가 아니다).

| 실행 | binary | 결과 | 기록 |
|---|---|---|---|
| 실행 1 (2026-12-22) | `625a465`(제품 코드는 main `37df047`과 같다: 기록 9행) | a–e PASS. 충돌 중 `config diff` 한 번 FAIL(상대 경로 `--state-dir`의 제품 결함 → P1-003D가 고침) | [two_mac_run_1.md](../evidence/P1-GATE/two_mac_run_1/two_mac_run_1.md) |
| 실행 2 (2026-12-22) | main `9bac5d1` | a–e PASS(등록·연결, 양방향 동기화와 충돌, 비밀 제외, offline 뒤 재수렴, 폐기) | [two_mac_run_2.md](../evidence/P1-GATE/two_mac_run_2/two_mac_run_2.md) |
| WSS 실행 (2026-12-22) | `9833e11`(P1-001C branch, 지금 main에 든 내용의 앞 판) | 여섯 단계 PASS: `--transport wss`의 등록·연결·heartbeat, 두 전송 사이의 양방향 동기화, `auto`, h2를 막는 relay 뒤 WSS로, 재시작·터널 단절 뒤 다시 붙음, 폐기 뒤 거부 | [two_mac_wss_run.md](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md) |
| P1-003E 고치기 전 (2026-12-23) | main `b9f7638` | 시나리오 1–7·11의 60건 가운데 56건이 30 s 초과(최대 46.71 s). 저장 시점을 흩뜨린 20건(시나리오 1·2만) 가운데 12건 | [P1-003E 증거](../evidence/P1-003E/README.md) |
| **P1-003E 최종** (2026-12-23 22:06 – 12-24 00:20 KST) | PR #45 `b6c1234`(code가 main `dde676b`과 같다) | 지시 19 §5의 시나리오 열하나를 양방향으로, 시행 478. 정상 온라인 380건 모두 30 s 안(최대 7.93 s), 지연을 잰 466건 모두 30 s 안(최대 11.40 s). 충돌 3/3 보고, offline 3/3 수렴, 재시작 6/6 수렴 | `context/evidence/P1-003E/measurement/final_b6c1234_tables.md` |
| P1-003E 옛 서버 호환 (2026-12-23 15:22–15:54Z, 한 실행, gRPC) | 새 Worker `b6c1234` + 옛 Control Plane `b9f7638`(`AwaitConfig` 없음) | 시나리오 1·2 40건: 최대 13.12 s, 30 s 초과 0. 같은 실행의 시나리오 12(다른 파일을 계속 저장하는 동안 끝난 파일) 20건: 성공 20/20, 내용 일치 20/20, 중앙값 12.22 s, P95 16.73 s, 최대 17.52 s, 30 s 초과 0. 받는 쪽은 주기로 묻는다(게시→적용 0.58–8.83 s) | `measurement/oldserver_b6c1234_trials.csv`, [oldserver_b6c1234/](../evidence/P1-GATE/oldserver_b6c1234/SUMMARY.md)(측정 agent가 가린 사본) |

- 하지 않은 것: 실제 NAT·방화벽을 거친 직접 연결(BL-048), 실제 Keychain, 브라우저(curl만), 세 대 이상, Linux·Windows의 실제 장비, 장시간 실행.

## 동기화 성능 개선 전후 비교
**요구사항(소유자 지시 19 §2, 2026-12-23):** 시작은 사용자가 원본 PC에서 파일의 수정과 저장을 마친 때, 끝은 다른 온라인 PC의 Worker가 그 파일을 실제 대상 경로에 적용을 마친 때. 30초 이내(필수), 수동 게시 없이, 정상적으로 연결된 온라인 Worker 기준, 같은 논리 revision과 같은 내용. "서버에 게시된 시점을 동기화 시작 시점으로 변경하여 요구사항을 충족한 것으로 처리하지 마라." 권장 목표는 5–10초다.

**범위(소유자 지시 21, 2026-12-23):** 두 경우를 P1-003E의 30초 보장 밖으로 명시적으로 뺐다. "다만 해결 완료로 간주하지 않고 후속 개선이 필요한 기술 부채로 관리한다." (1) 크기 상한(16 MiB) 가까이에서 일부 게시가 크기 상한에 걸리는 경우(ADR-034 한계 12, P1-003F Medium, P2 종료 전), (2) 여러 PC가 같은 scope에 번갈아 계속 게시하는 경우(ADR-034 한계 15, P1-003G High, P3 종료 전: "30.85초는 특정 재현 사례이며, 지속적인 경합에서는 지연 상한이 없다"). 지시 21: "이번 예외 승인을 근거로 다른 일반적인 지연 문제나 필수 기능 결함을 임의로 제외하지 않는다." 측정의 시나리오는 이 두 경우를 만들지 않았다.

**측정한 stack**: 두 Mac 동기화 측정(P1-003E 최종 실행)의 Control Plane도 같은 고친 사본, 곧 `--gateway-wss`를 더한 Compose 정의로 돌았다(PRD 측정 기록 "실행 구성의 정정과 보충" 1. 그 harness가 바꾼 것을 적은 기록은 저장소에 없다). 그래서 두 측정을 한 기준으로 둔다: 값은 `b6c1234`에서 build한 binary(그 source는 main `dde676b`와 code가 같다)로, 그 option 하나를 더한 stack에서 잰 그대로다. 30초의 지연(Exit Criterion 7 (a))은 그 표시와 함께 보인 것으로 둔다: 대상이 code의 동작이고, WSS가 드는 변형(시나리오 11의 넷과 `s12_keepsaving_Bwss`)은 그 option 없이는 돌 수 없다. PRD 20·26행(Exit Criterion 17)은 대상이 제품 배포의 비기능 값이라 부분으로 둔다(위 "PRD 20행·26행의 측정").

**판정 (제안):** 그 범위에서 **30초의 지연은 채운다.** 지시 19 §4의 보호는 지켜진다고 보이지 않았다(아래 주의의 둘째와 "알려진 제한사항"의 미해결 결함 셋): Exit Criterion 7은 전체로 충족이 아니다. 잰 code(`b6c1234`)가 main `dde676b`의 code와 같다. main `dde676b` 자신의 CI 결론은 Exit Criterion 19가 본다. 측정은 작성 쪽(측정 agent)의 실행이고 독립 재현이 아니다.

### 전과 후 (정상 온라인: 시나리오 1–7과 11, 초. 출처 [P1-003E 증거](../evidence/P1-003E/README.md))
| 실행 | commit | 시행 | 최소 | 평균 | 중앙값 | P95 | 최대 | 30초 초과 | 성공 | 내용 일치 |
|---|---|---|---|---|---|---|---|---|---|---|
| 전 (main) | `b9f7638` | 60 | 24.44 | 37.27 | 37.17 | 45.44 | 46.71 | **56** | 60/60 | 60/60 |
| 전, 저장 시점을 흩뜨림 (시나리오 1·2만) | `b9f7638` | 20 | 19.99 | 33.31 | 32.43 | 45.29 | 46.10 | **12** | 20/20 | 20/20 |
| 2차 리뷰 때 | `139a58d` | 380 | 3.17 | 5.77 | 5.51 | 8.89 | 15.72 | 0 | 380/380 | 380/380 |
| 4차 리뷰 때 | `961b3c9` | 380 | 2.84 | 5.02 | 4.71 | 7.17 | 15.36 | 0 | 380/380 | 380/380 |
| **후 (최종)** | `b6c1234` | 380 | 1.23* | 4.81 | 4.57 | 6.80 | 7.93 | **0** | 380/380 | 380/380 |

최종 실행을 나눈 것(`measurement/final_b6c1234_tables.md`): A→B 190건 최대 7.93 s, B→A 190건 최대 7.80 s. gRPC 300건 최대 7.31 s, WSS(한쪽 또는 양쪽) 80건 최대 7.93 s. 단계: 저장→게시 중앙값 4.07 s(P95 5.84, 최대 6.99), 게시→적용 중앙값 0.51 s(P95 1.08, 최대 2.17). 이 단계 값은 도구가 낸 380건의 값이고 단계 값을 쓰지 않는다고 적은 시행 하나(게시→적용 −1.62 s)를 포함한다: 그것을 뺀 379건은 저장→게시 4.08 s(P95 5.85, 최대 6.99), 게시→적용 0.51 s(P95 1.09, 최대 2.17)다(2026-12-24 CSV로 계산). 지연을 잰 모든 시행 466건: 평균 5.34, P95 9.60(가장 가까운 순위, 443번째), 최대 11.40 s, 30 s 초과 0. 권장 목표 5–10초를 넘은 것은 시나리오 12("다른 파일을 계속 저장하는 동안" 끝난 파일, 최대 11.40 s)의 일부다. 앞선 측정(P1-003E 전의 실행 1·2, smoke, WSS 실행)의 저장→다른 PC 일곱 표본은 35.2–53.9 s로 모두 30 s를 넘었다(아래 "실측 값").

**측정의 주의 (증거가 스스로 적은 것):**
- \* **최소 1.23 s는 시계가 뛴 순간의 산물이다.** 두 장비의 시계 차이가 22:18:15–22:19:14 KST 사이에 한 번 0.126 s에서 2.068 s로 뛰었고, 그 사이에 끝난 시행 하나(시나리오 1, B→A)가 뛰기 전의 차이로 보정되어 1.23 s로 적혔다. 증거는 실제로는 3.2 s쯤이라고 적고, 값을 고치지 않았다. 그 시행을 빼면 최소는 3.00 s다. 오차는 길어야 1.94 s이고 한 시행에만 걸려 30 s 초과 0과 최대값의 판정은 바뀌지 않는다고 증거가 적는다.
- **2초 넘게 쉬며 쓰는 writer는 쓰다 만 내용이 중간 revision으로 게시된다**(ADR-034 한계 2). 덧붙인 시나리오 "쓰다가 5초 쉬고 이어 쓴 파일" 10건 모두 쓰다 만 내용이 한 revision으로 게시되었고 그 다음 revision이 끝난 내용이었다. 1초 쉰 경우 10건은 게시되지 않았다. 전에는 12–18초 넘게 쉬는 경우에 그랬다. 이 지연은 마지막 쓰기부터 잰 것이다(`final_b6c1234_trials.csv` 312–321행 `p5_partial_5s`). 이것은 소유자가 뺀 두 경우 밖이고 지시 19 §4의 "부분 저장 파일의 잘못된 게시 방지"에 어긋난다: orchestrator는 이것을 받아들인 한계가 아니라 미해결 결함으로 둔다(이 보고서의 reviewer가 1차에 낸 읽기, "알려진 제한사항", P1-003J). P1-003E 자신이 이 보호를 약하게 했다.
- **offline 뒤 재접속은 한 번 36–42 s 걸렸다**(시나리오 9의 첫 시행: 36.4 s A→B, 42.2 s B→A. 나머지 둘은 2.6–10.2 s). 재접속은 P1-001B의 backoff를 따르고 offline은 "정상적으로 연결된 온라인 Worker" 밖이다(ADR-034 한계 4): 30초의 시행에 넣지 않았다. backlog에 있다(증거 README "알려진 한계와 backlog").
- 첫째 Mac은 다른 project의 container가 떠 있던 상태였다(load average 6.8–8.8). 측정 agent의 실행이고 독립 리뷰가 아니다. 장비는 macOS 두 대뿐이다.

### PRD 26행의 메모리 (Control Plane/DB/Web 합산 idle 4 GB 이하, 기준 장비 Mac mini M4 16 GB)
- 잰 것: 최종 실행의 "Resources"(`measurement/final_b6c1234_tables.md`)에서 Compose container 둘의 idle 5분(docker stats 48 표본): `control` RSS 중앙값 129.1 MiB(최대 172.0), `db` 57.1 MiB(최대 57.6). 합은 중앙값 186.2 MiB, 최대끼리 더해 229.6 MiB다. 화면(Web)은 `control` binary가 함께 낸다(P1-006의 Compose: "embedded console") — 그래서 Control Plane·DB·Web은 이 둘에 든다.
- 덮지 않는 것: **기준 장비가 아니다.** Compose는 첫째 Mac에서 돌았고, Mac mini인 둘째 Mac(지시 19 §5)은 Worker B만 돌렸다. 둘째 Mac의 사양이 M4 16 GB인지는 증거에 없다. docker stats는 container의 사용량이라 Docker Desktop VM과 host 쪽의 부담은 들지 않는다. CLI의 메모리는 PRD가 따로 재라고 적었고 재지 않았다. 측정 중의 값(`control` 중앙값 58.8 MiB, `db` 70.5 MiB)은 idle이 아니다.
- 판정: 목표값 4 GB에 비해 작은 값이지만 PRD 26행이 정한 장비에서 잰 것이 아니다. 기준 장비에서의 값은 위 "PRD 20행·26행의 측정"이다(phase 1에는 이 까닭으로 Exit Criterion 17을 "부분"으로 두었다).

## 관련 PR 및 Merge Commit
PR과 main commit은 위 "전체 P1 Task 완료 현황" 표에 있다. P1-001C 뒤에 main에 들어간 것: PR #46(OPS-008, main `0d20e58`), PR #47(P1-001C의 test, main `06ebcd3`), PR #45(P1-003E, main `dde676b`). 아래는 그것을 main의 내용으로 대어 본 ADR-029 결정 7의 점검이다.

### ADR-029 결정 7의 점검
확인한 명령과 출력은 [decision7/](../evidence/P1-GATE/decision7/)에 있다. PR의 "Merged" 표시가 아니라 main의 내용(blob, patch-id, 3-way merge, 더한 줄)으로 대었다. 작성 쪽의 실행이다(독립 검증 아님). decision7의 처음 출력은 main `30e43af` 때의 것이다. 2026-12-24에 main `dde676b`에서 (나)와 (다)를 다시 냈고([pr_audit_dde676b.txt](../evidence/P1-GATE/pr_audit_dde676b.txt), [later_commits_dde676b.txt](../evidence/P1-GATE/decision7/later_commits_dde676b.txt)), P1-001C(`b9f7638`)와 #45·#46·#47은 tree의 비교로도 확인했다(위 표).

| | 요구 | 지금 (2026-12-24, main `dde676b`) | 판정 |
|---|---|---|---|
| (가) | 필수 task마다 `DONE`, `delivery`의 `merged`·`main_verified`가 근거와 함께 `YES` | **P1-003E까지** merge된 P1 필수 task는 모두 충족(P1-001C까지는 위 표, **P1-003E는 `DONE`, `merged` YES(`dde676b`), `main_verified` YES**: 감사 도구 `MERGED_INTO_MAIN`, main CI run 51375970409 성공, (다)의 확인. 이 branch의 ACTIVE_TASKS). **P1-003J**(gate 전 필수, 지시 19 §4의 결함 셋)는 `IN_PROGRESS`이고 PR이 없다(branch `agent/P1-003J-1`) | **충족이 아니다**(P1-003J가 `DONE`이 될 때까지. 또는 소유자가 그 수용 범위를 바꿀 때) |
| (나) | `scripts/pr-audit.py` exit 0, 또는 `NOT_VERIFIED`마다 따로 확인한 명령과 결과. 닫힌 PR은 기록 | main `dde676b` 때의 출력은 exit 1이고 문제는 셋이다([pr_audit_dde676b.txt](../evidence/P1-GATE/pr_audit_dde676b.txt), PR 47개): `b9f7638` 때([pr_audit_b9f7638.txt](../evidence/P1-GATE/pr_audit_b9f7638.txt))와 같은 셋(#24·#26·#32 `NOT_VERIFIED`)이고 아래 표대로 따로 확인했다. #25는 `CLOSED_REPLACED by #30`. #45·#46·#47은 `MERGED_INTO_MAIN` | 충족(따로 확인한 기록으로) |
| (다) | revert commit과 그 뒤의 commit을 읽어 되돌린 것이 없다는 기록 | main `dde676b`까지: 감사 도구가 나열한 revert commit 없음. 같은 방식(`later.py`)으로 필수 task 스물하나(P1-001C `b9f7638`, P1-003E `dde676b`를 더했다)의 merge 스물둘 모두 main 끝의 내용이 merge 전으로 돌아간 파일이 없다([later_commits_dde676b.txt](../evidence/P1-GATE/decision7/later_commits_dde676b.txt)). 넓은 grep이 낸 `dde676b`은 본문의 낱말("a revert made while the publication is sent")이고 되돌리는 commit이 아니다. `30e43af` 때보다 늘어난 "글자 그대로 없는 줄"은 그 뒤의 `b9f7638`·`06ebcd3`·`dde676b`이 같은 파일을 고친 것이다 | 충족 |
| (라) | gate 수용 기준을 main의 끝 commit에서 실행한 결과와 그 run | main `dde676b`의 run 51375970409 **성공**(push, head `dde676b`, 2026-12-24 `gh run view 51375970409`로 확인: `linux amd64 (go, web, docs)`·`(integration)`·`(e2e)`·`(compose)` success, `macos arm64 (go)` skipped). macOS job `macos arm64 (go)`은 main의 push run에서 돌지 않는다(skipped: 앞의 main run들과 같다). 그 자리를 대신하는 것은 같은 tree(`3a642d621b97`)인 PR head `3147e8e`의 run 51373112351에서 그 job이 성공한 것이다 | 충족 |

### (나) NOT_VERIFIED와 닫힌 PR을 따로 확인한 것
| PR | 도구 | 확인한 것 | 판정 |
|---|---|---|---|
| #24 P1-004E (base `agent/P1-004D-1`) | `NOT_VERIFIED` | #29가 main `dfdb573`에 넣었다. PR diff(`69f3aa2..64a2137`)와 main commit의 `git patch-id --stable`이 같다(`2f2aa87c6c06`). 41 파일 모두 blob이 같다 | 그대로 main에 있다 |
| #26 P1-006 (base `agent/P1-004B-1`) | `NOT_VERIFIED` | head `4791f49`는 리뷰받은 끝 `f418d8e`의 조상이고, 그것을 옮긴 #34가 main `5d13406`(`MERGED_INTO_MAIN`)이다. 18 파일: 같은 blob 7, main과의 3-way merge 3, 그 branch의 뒤 commit 3, 손으로 푼 충돌 5. 손으로 푼 `ci.yml`에서 `XDG_CACHE_HOME` 줄 하나가 없다: 그 줄이 있던 self-hosted runner의 단계가 main에서 이미 없어졌고 ADR-025 115행이 그것을 적었다 | 잃은 것 없음. 다른 길로 main에 있다 |
| #32 P1-002C (base main) | `NOT_VERIFIED`: merge commit이 head가 바꾼 것과 정확히 같지 않다 | PR diff와 main commit의 patch-id가 같다(`201cf00fc58c`). 23 파일 가운데 다른 둘(`context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`)은 23초 먼저 들어간 #31의 변경과 합쳐졌다: `git merge-file`의 결과가 `7534096`과 byte까지 같다 | 잃은 것 없음. main의 다른 변경과 합쳐졌다 |
| #25 P1-004B (닫힘) | `CLOSED_UNRESOLVED` → `CLOSED_REPLACED by #30` | P1-004B 부분은 #30(main `5e8a496`), P1-006 부분은 #34. 37 파일: 같은 blob 27, 3-way 1, `9c3226d`(ADR-024 결정 35)만큼 다른 것 2, 뒤 commit 2, 손으로 푼 충돌 5(code·위협 모델의 더한 줄은 모두 있다) | 기록함(이 파일은 감사 도구의 입력이다: 독립 리뷰 대상) |

## 독립 리뷰 결과
- **PR #21부터(P1-004A 이후)**: 두 독립 reviewer(Codex CLI, 작성자의 문맥을 받지 않은 새 문맥의 Claude Code)가 diff·명세·ADR만 보고 판정했다. 대부분은 merge한 head 또는 내용이 같은 commit에서 둘 다 high·medium 없음이었다. 그렇지 않은 것:
  - **PR #21**(P1-004A): 8차 `28289e1`에서 둘 다 high·medium 없음. 그 low를 고친 `7d3a2c9`(증거 README의 한 문장)는 9차에 새 문맥의 Claude reviewer만 읽었다: Codex CLI는 그 한 문장이 바뀐 뒤의 commit을 읽지 않았다. 통합 commit `ff9fba8`은 merge 때 reviewer가 하나였고 Codex CLI의 리뷰는 merge 뒤였다(둘 다 ACTIVE_TASKS P1-004A `delivery.review`).
  - **PR #42**(P1-001C): 두 reviewer PASS는 `5f52ad9`이고, 그 뒤 `8ff007e`까지는 main의 merge(`deb4e67`, tree가 `5f52ad9`와 같다)와 `context/`·`docs/runbooks/P1_GATE_SMOKE.md`의 문서 commit이다(위 표). 그 문서 commit을 두 reviewer가 다시 읽은 기록은 PR 본문에 없다.
  - **PR #36**(OPS-007): 리뷰가 끝나기 전에 merge되었다(아래).
  task마다의 round와 판정은 위 표와 각 PR 본문, ACTIVE_TASKS의 `delivery.review`에 있다.
- **OPS-007**(PR #36, 이 gate의 CI 증거를 내는 workflow, main `5ad04ab`): **독립 리뷰가 끝나기 전에 저장소 소유자가 merge했다**(2026-12-22T05:27:42Z. `gh pr view 36`: GitHub review 0). 리뷰와 그 수정은 PR #37(OPS-007 후속)에서 이어졌다. PR #37 본문의 리뷰 표(2026-12-24 `gh pr view 37`로 읽은 그대로):

| 대상 | Codex CLI 0.179.0 | 새 문맥의 Claude reviewer (claude-opus-5-5) |
|---|---|---|
| 1차 `5e8a496..890a30b` (#36의 commit과 그때의 문서) | **FAIL**: high 1, medium 5, low 8 | **FAIL**: high 1, medium 1, low 3 |
| 2차 `3d3f456` | **FAIL**: high 1(H1 일부 열림: 외부 run의 승인 절차가 head를 봤다, runner 등록에 대한 주인의 결정이 없다), medium 2(N1: ADR-032의 job 수, N2: P1-004C의 구현 provider 표기), low 5 | **PASS**: high·medium 없음, low 7(L1의 나머지: 맨 왼쪽 주석 뒤의 권한, L3, N1–N5) |
| 3차 `3d3f456..16611df` | **FAIL**: H1 **일부 열림**(절차는 닫힘. 남은 것은 등록된 self-hosted runner 둘에 대한 **주인의 결정과 그 기록**). N1·N2와 medium 모두 닫힘. low: N6, N7, N4의 나머지, L6(중복 설치: 그대로 둠, ADR-032에 근거) | **PASS**: 2차의 low 일곱 모두 닫힘. 새 low 2(R3-1: 여러 줄 따옴표 값으로 token 규칙을 지나가는 길, R3-2: 마지막 commit의 CI 미확인 → run 50997472976 성공) |
| 그 뒤 `16611df..4bc268f` (R3-1의 검사 변경과 변형 세 가지, N6·N7·N4의 문장) | 아직 보지 않았다 | 아직 보지 않았다 |

  본문: "**통과가 아니다.** Codex의 H1이 닫히려면 주인의 결정이 필요하다". 2026-12-24에 orchestrator가 main `dde676b`을 그 branch에 합쳤다(merge commit `436a58f`. orchestrator의 기록으로 충돌은 `context/HANDOFF.md`·`context/PROJECT_STATUS.md`뿐이었고 양쪽을 남겼다). 2026-12-24 `gh pr view 37`: 열림, `MERGEABLE`, head `436a58f`, 그 CI run 51387011528은 성공이다(2026-12-24 `gh run view 51387011528`, 3차 리뷰 뒤 다시 확인). 리뷰는 위 그대로다(`16611df..`는 두 reviewer 모두 아직 보지 않았다).
- **OPS-004**는 #27에서 열한 round 모두 통과하지 못했고, 11차의 medium을 OPS-006(#31)이 고쳐 닫았다(아래 사람이 정할 것 5-6).
- **P1-001C**(#42): `5f52ad9`에서 둘 다 PASS(Codex low 2, Claude 관찰 둘: 고치지 않았다, PR #42 본문 "남은 low").
- **PR #46**(OPS-008, ADR-035, 문서만): 3차 `a4ad0ae`에서 Codex CLI PASS·새 문맥 Claude PASS(1·2차의 FAIL은 PR 본문의 표). **PR #47**(test만): 2차 `2757089`에서 둘 다 PASS(low 각 1, backlog).
- **PR #45**(P1-003E, main `dde676b`. [증거 README](../evidence/P1-003E/README.md) "독립 리뷰"): code는 열네 차, 그 뒤 문서·증거 commit의 확인 두 차. 서버 쪽(Codex CLI가 구현)은 새 문맥의 Claude reviewer가 1차 `5b9578e` PASS(low 3), 2차 `139a58d`에서 그 low를 닫았고 그 뒤 서버 code가 바뀌지 않았다. Worker 쪽과 전체(Claude가 구현)는:

| 회차 | commit | Codex CLI | 새 문맥의 Claude reviewer (A) |
|---|---|---|---|
| 1 | `5b9578e` | FAIL (high 1, medium 2, low 4) | FAIL (medium 1, low 4) |
| 2–4 | `139a58d`, `70a9e6c`, `961b3c9` | FAIL | PASS (low) |
| 5 | `03823cc` | FAIL | FAIL (medium 1) |
| 6–7 | `31509a8`, `8445030` | FAIL (6차 high 1: 대소문자만 바꾼 이름 변경, 7차 medium N18–N21) | PASS (low) |
| 8 | `63384a2` | FAIL (medium N24–N28) | FAIL (medium 1 = N24) |
| 9–12 | `5c1979f`, `7ded257`, `71bcd84`, `a14f7e9` | FAIL (N26·N27과 새 medium들) | PASS (low) |
| 13 | `1f92b92` | FAIL (N26·N27뿐, 둘 다 소유자의 결정에만 달림. low N46은 backlog) | PASS (low 2, backlog) |
| 14 | `b6c1234` (문서만: 지시 21·22의 반영) | **PASS** (N26·N27을 바뀐 수용 기준으로 닫음, low N47–N49) | 따로 보지 않음(code가 13차와 같다) |
| Codex 15 · A 14 | `699eee6` (증거와 task 기록) | **FAIL** (medium 2: 시나리오 9의 "내용 일치"를 문서는 같다고 적고 시행별 파일의 열은 False, 근거 파일 없음. 마지막 commit의 CI·리뷰 전에 task 기록이 YES. low N52–N54) | **FAIL** (medium 1: 같은 "내용 일치" 건. low 넷) |
| Codex 16 · A 15 | `3147e8e` (PR head) | **PASS** (medium 닫힘. 새 low N55–N58, backlog로 분류) | **PASS** (medium 닫힘. 새 low A–C, backlog로 분류) |

  열네 번이 된 원인은 증거 README "왜 열네 번이 되었나"(ADR-035 결정 7)가 적는다: 수정이 만든 새 결함, 한 규칙을 일부 경로에만 적용, 과도하게 복잡한 구현, 계약을 넓힌 문장, reviewer 간 기준 불일치(N26·N27, 소유자 결정으로 풀림), 작성자의 진행 방식의 잘못(지시 20과 ADR-035가 고쳤다). 마지막 두 행은 PR #45 본문의 표에서 옮겼다. 16·15차의 문서 표기 low는 이 branch가 증거 README에서 고쳤다(재시작 범위 0.92–6.42 s, 단계 통계의 모집단, 시나리오 1·2만 잰 행의 표시, 리뷰 이력의 15·16차, 지시 24의 링크). 잰 값과 판정은 바꾸지 않았다.
- **gate 준비 PR**: #39·#41·#44는 두 reviewer PASS 뒤 merge했다.
- **P1-000부터 P1-003C까지(PR #8–#17)**: 같은 세션의 reviewer agent만 읽었다. **독립 리뷰가 아니다.** 그때의 규칙은 요구하지 않았다(ADR-018은 "진행 중인 task부터"). 소급 리뷰는 BL-023(High, 소유자 승인 대기).
- **이 보고서** (회차와 판정은 이 자리에만 적고 다른 절은 여기를 가리킨다. 판정은 낸 그대로다):

| 회차 | commit | Codex CLI | 새 문맥의 Claude reviewer |
|---|---|---|---|
| 1 | `8244e71` | **FAIL** (high 2, medium 4, low 5) | **FAIL** (medium 1, low 8) |
| 2 | `efb5ada` | **FAIL** (medium 3, low 4) | **PASS** (low 4) |
| 3 | `67f3a32` | **FAIL** (medium 2: N5, N6. low 3: N7–N9. 앞의 일곱은 닫힘) | **PASS** (결함 없음, 참고 둘) |

  3차부터의 원인(ADR-035 결정 7, 적용 세부 5. 작성 쪽의 분석): (가) **수정이 만든 새 결함**: 판정이나 사실을 한 곳에서 고치고 같은 것을 적은 다른 곳을 두었다(2차 N1·N2, 3차 N7·N9). 이 보고서는 같은 판정을 상태 줄, 요약, 표, 조건, "빠진 것", 소유자 절과 HANDOFF·PROJECT_STATUS·ACTIVE_TASKS·증거 README·PR 본문에 거듭 적는다. (나) **첫 리뷰의 누락에 가까운 반쪽 수정**: 규칙의 요구를 결함의 요약에서 읽고 고쳐 반만 채웠다(1차 M3 → 2차에도 열림: ADR-029 결정 5의 "증거 파일"). (다) **앞으로 할 일의 문장을 증거에 대지 않았다**(3차 N6: "WSS가 필요한 것은 시나리오 11뿐"을 시나리오 목록에 대지 않았다). reviewer 사이의 기준 불일치는 원인이 아니다: 회차마다의 결함은 처음부터 있던 규칙과 증거에 기댔다. 바꾼 방법: 판정과 핵심 사실마다 그것을 적은 모든 곳의 표를 먼저 만들고(증거 README) 그 표로 고친다. 판정을 거듭 적던 절은 한 곳을 가리키게 했다. 결함이 든 규칙은 규칙의 글로 대어 본다. 할 일의 문장은 증거의 목록(CSV의 시나리오와 전송)에 대어 본다.

## 알려진 제한사항
**소유자가 승인한 예외 둘 (지시 21, 2026-12-23)** — 30초 보장 밖. 풀린 것이 아니다. 지시 21의 글: "이번에 승인된 두 예외 사항을 알려진 한계로 Gate 보고서에 명확히 기록한다."
1. **크기 상한 가까이에서의 일부 게시**(N26, ADR-034 한계 12): revision이 16 MiB 상한 가까이에 있고 그것을 상한 안에 두는 변경이 계속 바뀌는 동안, 일부 게시가 크기 상한에 걸려 거절되면 무관한 파일의 동기화가 그 변경이 멈출 때까지 늦어질 수 있고 그 지연에 상한이 없다(거절된 일부는 1시간 동안 다시 보내지 않는다). 잃는 것과 일찍 올라가는 것은 없다. 후속: **P1-003F, 우선순위 Medium, P2 안에 시작해 P2 종료 전**(지시 22 §1).
2. **여러 PC의 지속적인 동시 게시**(N27, ADR-034 한계 15): 여러 PC가 같은 scope에 번갈아 쉬지 않고 게시하는 동안 한 PC의 게시가 받아들여지는 시간에 상한이 없다. 30.85초는 재현한 예 하나다. 후속: **P1-003G, 우선순위 High, P3의 다중 Worker orchestration 설계 때 시작해 P3 종료 전**, 여러 Agent와 팀이 공유 설정을 본격적으로 쓰기 전(지시 22 §1). backlog BL-073(High). 서버 공개 계약을 바꾸게 되면 그때 설계안과 함께 승인을 요청한다.

**지시 19 §4에 어긋나는 미해결 결함 셋** — 소유자의 두 예외 밖이다. 셋 다 지시 19 §4의 "파일 변경 유실 방지", "부분 저장 파일의 잘못된 게시 방지"에 어긋나는 동작이다. "받아들인 한계가 아니다"는 사실도 소유자의 글도 아니다: 이 보고서의 reviewer 하나가 1차에 낸 읽기(Codex CLI H1, high, 판정은 낸 그대로)이고 orchestrator의 기본값이다. 지시 21의 문장 "이번 예외 승인을 근거로 다른 일반적인 지연 문제나 필수 기능 결함을 임의로 제외하지 않는다"는 두 예외를 근거로 다른 것을 빼지 말라는 것이고, 그 전의 한계를 어떻게 볼지는 말하지 않는다. 셋의 내력은 다르다(아래). 이 셋 때문에 Exit Criterion 7은 전체로 충족이 아니다: 소유자가 2·3의 때를 어떻게 정하든 1 하나만으로 그렇다.
1. **쓰다 만 내용의 게시**(ADR-034 한계 2): 쓰다가 2초 넘게 쉬고 이어 쓰면 쓰는 중의 내용이 revision으로 게시된다. 5초 쉰 덧붙인 시나리오 10/10(`context/evidence/P1-003E/measurement/final_b6c1234_trials.csv` 312–321행 `p5_partial_5s`, P1-003E 증거 README 61행). ADR-034 전에는 12–18초 넘게 쉬어야 그랬다: **P1-003E 자신이 이 보호를 약하게 했다.** 어긋나는 것: "부분 저장 파일의 잘못된 게시 방지", 그리고 지시 19 §4 "속도 개선을 위해 기존 데이터 보호 및 검증 로직을 삭제하거나 약화하지 않는다."
2. **게시 창 안의 되돌림이 덮어써진다**(ADR-034 한계 14): 게시를 보내는 사이(보통 1–2초, 답을 받지 못했으면 그 head를 적용할 때까지)에 앞의 revision 내용으로 되돌린 파일을 "바뀌지 않은 파일"로 보고 올린 내용으로 바꾼다(`internal/worker/configsync/apply.go` 368–369행, `sync.go` 1273–1283행). 어긋나는 것: "파일 변경 유실 방지"(사람의 되돌림이 사라진다). BL-070. **P1-003E 전부터 있다**: ADR-034 한계 14가 "이 결정 전부터 있던 것이고(…) 이 결정은 건드리지 않았다. … backlog에 둔다."고 적는다.
3. **놓는 순간의 저장을 잃는다**(ADR-016 한계 19, 151–153행): Worker가 revision을 놓는 바로 그 순간 같은 파일에 쓴 저장을 그 PC에서 잃는다(게시되지는 않는다). 부하를 준 test 36회 중 5회가 그 틈에 들었다. 어긋나는 것: "파일 변경 유실 방지". BL-069(High). **P1-003E 전부터 있고, 소유자가 승인한 ADR의 한계다**: ADR-016의 상태 줄 "승인 (사용자, 2026-12-20, PR #16 merge `464bedd`) … 이 ADR은 그 세부와 한계를 승인받는다.", 그 한계 자신이 정한 때 "P2에서 adapter가 이 directory를 쓰기 전에 정한다."
- **하는 일 (orchestrator의 기본값, 2026-12-24)**: 셋 모두 P1-003J(branch `agent/P1-003J-1`, main `dde676b`에서 2026-12-24에 시작, 구현 Claude Code)에서 고친다. 2와 3의 수정은 그 branch에 commit되어 리뷰를 기다린다(`832e1d4`: 3, `25f5b62`: 2). 1은 작업 중이다. 독립 리뷰 둘과, 영향받는 시나리오의 두 Mac 재측정이 뒤따른다. gate는 그것이 merge되고 main에서 확인된 뒤 다시 판정한다.
- **소유자의 선택지(가정하지 않는다, 막지 않는다)**: 소유자는 2와 3(둘 중 하나나 둘 다)을 앞의 때(2: ADR-034의 backlog, 3: ADR-016 한계 19의 "P2에서 adapter가 이 directory를 쓰기 전에")에 그대로 둘 수 있다(아래 "소유자에게 한 번에 드는 것"의 막지 않는 것 3). 그러면 gate까지의 길이 짧아진다. orchestrator는 1을 선택지로 내지 않는다: 1은 P1-003E가 만든 약화이고, 1만으로도 Exit Criterion 7은 충족이 아니다(소유자는 물론 1에 대해서도 정할 수 있다). 지시 19 §7: "불필요하게 P1의 개발 범위를 계속 확대하지 않는다." 정하지 않으면 셋 모두 고치는 기본값 그대로다.

**그 밖의 한계** (증거 README들의 "미검증"과 ADR-034 한계):
- **동기화**: (위 결함 셋은 거기에 적었다.) offline 뒤 재접속은 P1-001B의 backoff를 따라 한 번 36–42 s 걸렸다(정상 온라인 밖, 한계 4). 두 PC의 도구가 같은 파일을 번갈아 고쳐 쓰면 끝없이 게시된다(한계 9, BL-071 High). 알림은 한 Control Plane process 안에서만 전해진다(한계 3). 기다리는 호출의 서버 비용은 재지 않았다(한계 10, BL-052). 옛 Worker가 남긴 journal의 보고(N46, P1-003H Low).
- **망**: 실제 NAT·LAN·방화벽의 직접 연결, HTTP/2를 막는 실제 중간 장비(P1-001C는 loopback relay로 흉내 냈다). 앞선 두 Mac 실행은 SSH 터널이다(BL-048 High).
- **기기와 OS**: 측정은 macOS 두 대뿐이다. Linux 실기기(BL-047), Windows 실행(BL-035), 실제 Keychain·Secret Service, 실제 홈 directory(Worker 전용 directory만 쓴다: D15).
- **시간**: 장시간 실행, 7일을 실제 시계로 넘긴 인증서 갱신(15·30초 수명과 시계 주입으로만), 부하 아래의 장기 안정성.
- **크기**: 큰 revision과 많은 파일(최종 측정의 큰 directory는 1,281 파일), 세 대 이상의 PC.
- **목표 측정**: PRD 20행·26행은 기준 장비에서 쟀지만 제품 Compose 정의에 `--gateway-wss`를 더한 stack이고, 한 계정의 다섯 세션, 측정 agent가 고른 연산 혼합, `config.published` 한 종류의 이벤트, 메모리 압박이 있던 장비, Worker 없는 짧은 idle 창이다(위 "PRD 20행·26행의 측정"). 독립 재현은 없다. 다시 잰다(Exit Criterion 17).
- **복구**: RPO는 목표와 견줄 수 없는 훈련 간격이다. tenant별 내보내기·복원, 오프사이트 사본, 장비 확보를 포함한 RTO는 없다(AT-025·AT-026).
- **화면**: 두 Mac 실행은 브라우저를 쓰지 않았다(curl). 브라우저 test는 Chromium 하나다(AT-023).
- **재현성**: smoke 실행 1의 test는 어느 commit에도 없다.
- **검증의 독립성**: 실행과 측정은 모두 작성 쪽(측정 agent 포함)이 했다. P1-000–P1-003C는 독립 리뷰가 없었다(BL-023). 수용시험은 모두 `verified_by: self`다.

## 잔여 위험 및 후속 Backlog
**backlog의 수 (소유자 지시 23 §11).** 출처는 첫 소급 감사 `context/audits/2026-12-23_BACKLOG_AUDIT.md`와 registry `context/BACKLOG.yaml`(OPS-009, ADR-036)이다. **그 둘은 main에 없다**: branch `agent/OPS-009-1`이 PR #48로 push되었고(1차 리뷰 때의 head `0788a4f`. 2026-12-24 다시 확인할 때의 head는 `a7925df`이고 아래 수는 다시 세지 않았다), 1차의 두 독립 리뷰가 모두 FAIL이라 고치는 중이다(PR #48 본문의 "독립 리뷰" 표, 2026-12-24 `gh pr view 48`로 읽었다: 1차 `0788a4f`에서 Codex CLI FAIL medium 10·low 3, 새 문맥 Claude FAIL medium 1·low 9. 본문: "통과가 아니다"). 아래 수는 **`0788a4f`의 registry를 이 보고서가 다시 센 것**이고(2026-12-24, `git show 0788a4f:context/BACKLOG.yaml`), 그 PR이 고쳐지면 바뀐다. 첫 감사의 기준은 main `06ebcd3`(PR #45 전)이고, registry는 그 뒤 main `dde676b`에서 한 번 더 점검했다고 적는다(`incremental_checks`).

| §11의 항목 | 수 | 근거 |
|---|---|---|
| 기존 backlog 전체 수 | 181 | registry의 항목. 첫 감사가 176개(후보 388개를 합친 것)를 등록했고 2026-12-24에 BL-177–181이 더해졌다 |
| 신규 등록 수 | 181 | 첫 감사라 모두 이번 감사 동안 등록되었다(BL-177–181은 2026-12-24) |
| 실제 개발 편입 수 | 35 | 열린 항목 가운데 `related_task`가 있는 것(task 23개). 이 보고서의 셈이다 |
| 완료 수 | 11 | VERIFIED_DONE (그 밖에 SUPERSEDED 6, DUPLICATE 4, REJECTED 2, ACCEPTED_LIMITATION 33) |
| 미완료 수 | 125 | READY 30, PARTIALLY_IMPLEMENTED 5, SCHEDULED 52, BLOCKED 6, NEEDS_APPROVAL 32 |
| 승인 대기 수 | 32 / 72 | 상태가 NEEDS_APPROVAL인 것 32. `approval_status`가 pending인 열린 항목 72 |
| 우선순위별 잔여 수 | Critical 0, High 23, Medium 63, Low 34, Enhancement 5 | |
| 목표 Phase 초과 항목 | **없다** | 목표 Phase가 P0인 열린 항목이 없다. 목표가 P1인 열린 항목 21개는 P1 안이다: 그 가운데 20개의 목표가 "P1 gate 보고 전", 1개(BL-154)가 "PR #37의 merge 때"다. **지금이 그 기한이다**(아래) |
| 반복 이월 항목 | 집계 없음 | 첫 감사라 이월 횟수의 기록이 없다 |
| 다음 Phase 개발 예정 항목 | 62 | 목표 Phase P2. P3 19, P4 이후 13(P4 3, P5 4, P7 6), "관련 모듈 변경 시" 10 |

**열린 High 23개** (id): BL-012, BL-019, BL-020, BL-023, BL-036, BL-044, BL-048, BL-061, BL-069, BL-071, BL-073, BL-076, BL-103, BL-118, BL-137, BL-150, BL-151, BL-161, BL-164, BL-165, BL-166, BL-167, BL-168. 감사가 "지금 소유자의 결정이 걸린 것"으로 든 것: BL-150(self-hosted runner 등록 둘), BL-161(main의 보호 규칙), BL-165(둘째 Mac의 `-p` 실행), BL-023(PR #1–#17의 소급 리뷰), BL-151(OPS-007의 나머지, PR #37). Critical은 0이다. 감사는 Critical의 범주(data 유실)에 드는 것으로 BL-069(High)와 BL-070(Medium)을 따로 적었다.

**목표가 "P1 gate 보고 전"인 열린 항목 20개**(`0788a4f`): BL-010, 027, 029, 037, 058, 065, 088, 091, 101, 102, 123, 124, 150, 151, 153, 156, 157, 165, 180, 181. 앞의 local 판(`a355138`)에서는 19개였다: 그 뒤 BL-174가 닫혔고(VERIFIED_DONE), BL-180(Medium, READY)과 BL-181(Medium, NEEDS_APPROVAL)이 더해졌다. 그 가운데 High는 BL-150, BL-151, BL-165다(셋 다 소유자의 결정이나 승인 대기). BL-150과 BL-151은 이제 Exit Criterion 18과 조건 2에 든다: OPS-007(PR #36)의 리뷰를 조건에 세기로 했고(아래 "orchestrator의 결정"), 그 리뷰는 BL-150의 결정 없이 닫히지 않는다. BL-165(둘째 Mac의 `-p` 실행)는 열아홉이나 네 조건의 글에 직접 들지 않는다. 그리고 감사가 그 기한을 이 보고서 앞으로 두었으므로 열린 채 gate에 온다는 것을 여기 적는다: 지시 23 §11 "기존 필수 Gate를 충족하지 못한 항목을 단순 Backlog 이관으로 우회하지 않는다." 이 보고서의 PR이 할 수 있는 것은 BL-037·BL-101·BL-156의 일부(기록)다.

**잔여 위험**:
- main의 macOS job은 push run에서 돌지 않는다: main 끝의 macOS 확인은 같은 tree의 PR run이 대신한다.
- 지시 19 §4가 지키라고 한 것 가운데 충돌 감지, 비밀 제외, 원자 적용, rollback, offline·재접속, replay·fencing, mTLS는 P1-003E가 바꾼 길 위에서 test와 측정으로 보았다(macOS 두 대, 작성 쪽의 실행). "파일 변경 유실 방지"와 "부분 저장 파일의 잘못된 게시 방지"는 지켜진다고 보이지 않았다: 위 미해결 결함 셋(P1-003J).
- 소유자가 뺀 두 경우는 상한 없는 지연이다(P1-003F·P1-003G).

## P2 진입 가능 여부
**판정 (제안): 아직 아니다.** P1에서 P2로 가는 것은 사람의 승인이다. 소유자 지시 19 §8이 조건부 승인을 적었다. 그 네 조건 가운데 지금 증거로 보인 것은 셋째뿐이다(아래). 조건이 모두 보인 뒤에도 orchestrator는 보고서와 승인 대상을 소유자에게 내고 그 답을 기다린다(아래 "orchestrator의 결정"). **조건부 승인이 이 저장소의 정책에서 인정되는지는 이 보고서가 정하지 않는다.**

**2026-12-24 뒤의 주 (OPS-012. 이 보고서의 판정을 바꾸지 않는다)**: 이 절과 그 아래, 그리고 이 보고서의 다른 곳이 적은 "P1에서 P2로 가는 것은 사람의 승인이다", "답이 오기 전에는 P2를 시작하지 않는다", "어느 쪽인지는 소유자가 정한다"는 소유자 지시 31([원문](../audits/2026-12-24_OWNER_INSTRUCTION_31.md))이 오기 전의 규칙과 그 규칙 아래에서 한 결정이다. 소유자는 지시 31 §1로 지시 19 §8의 조건부 승인을 인정했고, P1 → P2를 포함한 여섯 전환을 미리, 조건부로 승인했다: "사람이 정할 것" 7의 답이다. 그 변경은 [ADR-038](../../docs/adr/ADR-038.md)이 main에 들어가 검증된 뒤부터 적용한다(ADR-038 "적용 시점"). 그 뒤에는 gate의 조건이 모두 채워지고 이 보고서의 두 독립 reviewer가 통과하면, 결과를 보고하고 답을 기다리지 않고 P2의 첫 task를 시작한다: 아래 "빠진 것" 5와 "orchestrator의 결정"의 "답할 때까지 P2를 시작하지 않는다"는 그때부터 P2 진입의 조건이 아니다. "빠진 것" 1–4-1과 이 보고서의 판정은 그대로다. **gate는 통과가 아니고 P1-GATE는 `BLOCKED`이며 P2에 들어가지 않았다.** 적용된 뒤의 재판정은 ADR-038 결정 2의 열세 조건 전부에 댄다: "빠진 것"은 지시 19 §7·§8에 댄 목록이고, 열세 조건에 대어 더 드러나는 것이 있으면 그것도 막는다. 그 가운데 둘을 미리 적는다(재판정이 아니다). 조건 6(독립 reviewer 둘의 검증): PR #8–#17(P1-000부터 P1-003C까지)은 독립 리뷰 둘이 규칙이 되기 전에 소유자가 merge한 것이어서 전달된 때의 규칙으로 본다. 그 소급 리뷰(BL-023)는 ADR-038로는 P1 → P2를 막는 조건이 아니고, 소유자가 정할 열린 결정으로 재판정한 보고서와 함께 보고한다: 소유자가 조건으로 정하면 막는다(ADR-038 적용 세부 3, 한계 12). 조건 7(풀리지 않은 high·medium 결함): backlog의 우선순위가 아니라 항목의 내용으로 본다. 이 보고서가 적은 열린 backlog 가운데 내용이 실제 high·medium 결함, 보안 문제, 데이터 유실 위험인 것이 있는지는 재판정에서 항목마다 적고 두 reviewer가 본다(ADR-038 적용 세부 3·4, 한계 13). 소유자에게 묻는 다른 결정(아래 "소유자에게 한 번에 드는 것")은 이 주가 답하지 않는다. 이 보고서의 해당 문장들은 gate를 다시 판정할 때 고친다.

### 조건부 승인의 네 조건 (소유자 지시 19 §8)
원문: "P1의 모든 필수 Exit Criteria가 충족되고 / 필수 독립 리뷰 및 테스트가 통과하며 / 최신 main의 정상 동작이 확인되고 / 동기화 30초 요구사항이 검증된 경우에 한하여 / P1 완료 및 P2 진입을 승인한다."

| 조건 | 무엇이 보일 것인가 | 지금 (2026-12-24) | 판정 |
|---|---|---|---|
| 모든 필수 Exit Criteria 충족 | 열아홉 행이 모두 충족 | 1–6, 8–16, 19 충족(main, 9·12는 시험한 경우 안에서). 7은 지연만 보였고 지시 19 §4의 보호는 보이지 않았다(미해결 결함 셋, P1-003J). 17은 부분(잰 stack이 제품 Compose 정의 그대로가 아니다: 다시 잰다). 18은 충족이 아니다(OPS-007의 리뷰, 이 보고서의 리뷰) | **보이지 않았다** |
| 필수 독립 리뷰 및 테스트 통과 | 필수 task와 이 gate의 증거를 내는 PR의 두 독립 리뷰와 CI, 이 gate 보고서의 두 리뷰 | PR #45: head `3147e8e`에서 Codex 16차·Claude 15차 둘 다 PASS, CI run 51373112351 job 다섯 성공(code는 14차 Codex·13차 Claude PASS). **OPS-007(PR #36)**: 독립 리뷰가 끝나기 전에 merge되었고(main `5ad04ab`, 2026-12-22T05:27:42Z), 그 리뷰는 PR #37에서 닫히지 않았다(3차 Codex FAIL: H1 일부 열림, 소유자의 runner 등록 결정 BL-150을 기다린다. Claude PASS. 본문 "통과가 아니다"). orchestrator는 이 리뷰를 조건에 센다(아래). **이 보고서**: 통과 전(아래 "독립 리뷰 결과"의 "이 보고서"). P1-003J: 리뷰 전 | **보이지 않았다** |
| 최신 main의 정상 동작 확인 | (라): PR #45 merge 뒤 main 끝 commit의 CI run 성공 | main `dde676b`의 run 51375970409 **성공**(push, head `dde676b`, 2026-12-24 `gh run view 51375970409`로 확인: `linux amd64 (go, web, docs)`·`(integration)`·`(e2e)`·`(compose)` success, `macos arm64 (go)` skipped). macOS job `macos arm64 (go)`은 main의 push run에서 돌지 않는다(skipped: 앞의 main run들과 같다). 그 자리를 대신하는 것은 같은 tree(`3a642d621b97`)인 PR head `3147e8e`의 run 51373112351에서 그 job이 성공한 것이다 | **보였다** |
| 동기화 30초 요구사항 검증 | 지시 19 §5의 두 Mac 반복 측정을 main의 code로, 지시 19 §4의 보호와 함께 | 30초의 지연은 보였다: 잰 code `b6c1234`가 main `dde676b`의 code와 같다(위 7), 정상 온라인 380건·지연을 잰 466건 모두 30 s 안, 소유자가 뺀 두 경우 밖에서. Control Plane은 `--gateway-wss`를 더한 Compose 정의로 돌았다(위 7 (a)). 요구사항 전체로는 검증되지 않았다: 지시 19 §4의 보호에 어긋나는 미해결 결함 셋(위 "알려진 제한사항", P1-003J가 고친다). 측정은 작성 쪽의 실행이다 | **보이지 않았다**(지연은 보였다) |

**빠진 것 (P2에 들어가려면)**:
1. (채워졌다, P1-003E까지) main `dde676b`의 CI run 51375970409 성공((라)), P1-003E의 `main_verified` YES와 `DONE`, (나)·(다)의 다시 한 기록. ADR-029 결정 7 (가) 전체는 P1-003J가 main에 들어가 `DONE`이 될 때까지 충족이 아니다(아래 3).
2. (채워졌다) PR #45 head `3147e8e`의 두 확인(둘 다 PASS)과 CI(run 51373112351 성공).
3. **P1-003J**: 지시 19 §4에 어긋나는 결함 셋을 고치고, 두 독립 리뷰를 지나 main에 들어가고, main에서 확인되는 것. 그 main에서 영향받는 동기화 시나리오의 두 Mac 재측정과 PRD 20·26행의 재측정을 한 실행으로(Exit Criteria 7·17, 조건 1·4. 계획: 아래 "orchestrator의 결정"의 "다시 재기"). 소유자가 2·3을 앞의 때에 두기로 하면 그에 따른다.
4. **PR #37(OPS-007의 리뷰)이 닫히는 것**: 소유자의 runner 등록 결정(BL-150)이 먼저다. 또는 소유자가 이 리뷰를 조건 밖이라고 적는 것(Exit Criterion 18, 조건 2).
4-1. 이 gate 보고서의 두 독립 리뷰가 high·medium 없이 닫히는 것(아래 "독립 리뷰 결과"의 "이 보고서").
5. 그 뒤 소유자에게 보고서와 승인 대상을 한 번에 내고 답을 받는 것(아래 "orchestrator의 결정"). 조건부 승인이 정책상 인정되는지(사람이 정할 것 7)는 이 보고서가 정하지 않는다.

### 조건부 승인에 대해 소유자가 그 뒤에 적은 것 (원문 그대로)
- **지시 21**(2026-12-23, [원문](../audits/2026-12-23_OWNER_INSTRUCTION_21.md)) "■ P1 완료 및 P2 진입": "#45 Merge 이후 최신 main 통합 검증을 수행하고 / P1 Gate 보고서를 완성한다. // 이번에 승인된 두 예외 사항을 알려진 한계로 / Gate 보고서에 명확히 기록한다. // 기존에 전달한 P1 완료 및 P2 조건부 진입 승인, / Development First, 병렬 개발, 자동 Merge, / ADR-035 리뷰 효율화 정책은 계속 유효하다. // 기존 Gate 정책상 필요한 승인 조건이 충족되면 / 별도의 반복 지시를 기다리지 말고 / P2 Multi-AI Runtime 개발을 시작한다. // 상태 보고만 하고 종료하지 말고 실제 개발을 계속하라."
- **지시 24 §7**(2026-12-24 00:20 KST, [원문](../audits/2026-12-24_OWNER_INSTRUCTION_24.md)): "복구가 완료되면 다음 우선순위로 진행한다. // 1. PR #45 독립 리뷰 결과 확정 / 2. 실제 Mac 두 대 성능 측정 및 증거 등록 / 3. 기존 승인 및 품질 조건 충족 시 #45 실제 Merge / 4. main 통합 검증 / 5. P1 Gate 보고서 완료 / 6. 기존 조건부 승인에 따른 P2 진입 / 7. P2-001 실제 개발 시작"
- **지시 25 §5**(2026-12-24 00:23 KST, [원문](../audits/2026-12-24_OWNER_INSTRUCTION_25.md)): "이미 완료된 두 Mac 측정 466건의 결과를 보존하고 / 불필요하게 전체 측정을 반복하지 않는다. // 필수 검증과 독립 리뷰를 완료한 후 / PR #45 실제 Merge 및 P1 Gate 절차를 진행한다. // 기존 승인 조건에 따라 P2 개발로 이어간다."

(`//`는 원문의 빈 줄, `/`는 줄바꿈이다.)

**소유자의 글이 말하는 것**: 지시 21은 지시 19 §8의 조건부 승인이 "계속 유효하다"고 적는다. 셋 가운데 "별도의 반복 지시를 기다리지 말고"를 적은 것은 지시 21뿐이고, 그 조건은 "기존 Gate 정책상 필요한 승인 조건이 충족되면"이다. 지시 24 §7은 진행 순서의 여섯째로 "기존 조건부 승인에 따른 P2 진입"을 든다(그 앞이 #45 merge → main 통합 검증 → gate 보고서 완료). 지시 25 §5는 "기존 승인 조건에 따라 P2 개발로 이어간다"고 적는다.

**작성 쪽(agent)의 읽기 — 소유자의 글이 아니다**: 세 글은 소유자가 조건부 승인을 유지한다는 뜻을 분명히 한다. 그러나 셋 모두 "기존 Gate 정책상 필요한 승인 조건", "기존 조건부 승인에 따른", "기존 승인 조건에 따라"로 판단을 기존 정책에 맡긴다. 기존 정책 문서(아래 표)는 "gate 검증 결과와 미해결 사항을 보고하고 사람의 승인을 받는다"(ADR-018 22행), "phase gate를 사람에게 보고하고 다음 단계는 승인 후 수행한다"(MASTER_PROMPT 7행)고 적고, 보고서보다 먼저 준 조건부 승인을 인정하거나 금지하는 문장이 없다. 그래서 이 글들이 (가) 정책이 요구하는 사람의 승인 그 자체인지, (나) 최종 보고서 뒤에 한 번 더 확인을 받아야 하는지는 글로 정해지지 않는다. 또 조건이 채워졌는지를 누가 판정하는지 적혀 있지 않고, 작성 쪽이 스스로 판정하면 AGENTS.md 21행의 "자기 변경의 승인" 금지에 닿는지도 문서가 말하지 않는다. 지시 19 §8이 스스로 둔 갈림("사전 조건부 승인이 인정되는 경우 … 다시 요청하지 않고 P2로 진행" / "별도의 사람 승인이 반드시 필요한 경우에는 보고서와 승인 대상만 한 번에 정리하여 요청")의 어느 쪽인지는 **소유자가 정한다**. 위의 네 조건은 지금 어느 읽기에서도 채워지지 않았다.

**orchestrator의 결정 (2026-12-24, Claude Code: 이 세션의 lead agent) — 소유자의 글이 아니고 정책의 사실이 아니다.** 위의 작성 쪽 읽기와 아래 정책 표는 그대로 둔다. 소유자는 이 결정을 확인하지 않았다.
- **앞의 결정을 거두었다.** 이 branch의 commit `cc86904`(2026-12-24)는 "지시 19 §8의 네 조건이 모두 보이고 이 보고서의 두 독립 reviewer가 high·medium을 찾지 않으면, 소유자의 조건부 승인 아래 다시 묻지 않고 P2로 가고, 그것을 보고서와 함께 한 번에 보고한다"고 정했다. `8244e71`의 독립 리뷰에서 Codex CLI가 이것을 high로 냈다: 정책 문서가 정한 순서(보고 → 승인 → 다음 Phase)를 작성 쪽의 판정으로 건너뛴다는 것이다. orchestrator는 그 결정을 거두고 아래로 바꿨다. 앞의 결정이 있었다는 것은 이 기록과 그 commit에 남긴다.
- **결정**: gate의 결과와 미해결 사항을 소유자에게 먼저 보고하고, 소유자가 그 보고를 받고 답할 때까지 P2를 시작하지 않는다. 지시 19 §8의 둘째 갈래를 따른다: "최종 Gate 보고서 작성 이후 별도의 사람 승인이 반드시 필요한 경우에는 보고서와 승인 대상만 한 번에 정리하여 요청한다." 네 조건이 보이고 이 보고서의 두 reviewer가 high·medium을 찾지 않으면, 보고서와 승인 대상을 한 요청으로 소유자에게 낸다. 답이 오기 전에는 P2의 어떤 것도(계획, task, 계약, fake) 시작하지 않는다.
- 근거: ADR-018 결정 1(22행 "다음 Phase로 가기 전에는 gate 검증 결과와 미해결 사항을 보고하고 사람의 승인을 받는다")과 MASTER_PROMPT 7행("phase gate를 사람에게 보고하고 다음 단계는 승인 후 수행한다")이 보고 → 승인 → 다음 Phase의 순서를 정한다. 소유자의 그 뒤 글(지시 21·24·25)은 조건으로 "기존 Gate 정책", "기존 조건부 승인", "기존 승인 조건"을 남겼고, 그 기존 정책이 위의 순서다. 독립 reviewer 하나가 앞의 결정을 high로 보았다. 묻는 길은 한 번의 요청이고 되돌릴 일을 만들지 않는다.
- **조건 2의 범위**: OPS-007(PR #36)의 독립 리뷰를 조건 2에 센다. 독립 리뷰 규칙 아래의 작업 PR이고, 그 대상이 이 gate의 증거가 기대는 CI이기 때문이다. 그래서 조건 2는 PR #37의 리뷰가 닫히거나(소유자의 runner 등록 결정 BL-150이 먼저다) 소유자가 그것을 조건 밖이라고 적을 때까지 보이지 않는다.
- **다시 재기** (재측정의 계획은 이 자리에만 적고 다른 절은 여기를 가리킨다): P1-003J가 merge된 뒤의 main에서 한 실행으로 잰다. Worker log를 남긴다(같은 것을 두 번 재지 않는다).
  - **무엇을 다시 재는가**: P1-003J가 바꾸는 것(저장, 안정화, 게시, 적용)이 닿는 시나리오다. 최종 목록은 P1-003J의 diff가 정해질 때 정한다. 다른 파일을 계속 저장하는 동안의 시나리오(`s12_keepsaving`)와 그 WSS 변형(`s12_keepsaving_Bwss`: 앞 실행의 466건 가운데 최대 11.40 s)은 반드시 든다. PRD 20·26행의 측정도 같은 실행에 든다.
  - **어떤 Compose 정의로**: 변형마다 그것이 필요로 하는 전송으로 정한다. `context/evidence/P1-003E/measurement/final_b6c1234_trials.csv`의 변형과 전송(2026-12-24에 셌다): 양쪽 gRPC(`A=grpc B=grpc`)는 `s1_create`, `s2_modify`, `s3_delete`, `s4_rename`, `s5_multi10`, `s6_burst5`, `s7_atomic`, `p1_partial_1s`, `p5_partial_5s`, `s12_keepsaving`, `s13_together5`. WSS가 드는 것은 `s11_modify_Bwss`, `s11_create_Bwss`, `s12_keepsaving_Bwss`(`A=grpc B=wss`), `s11_modify_ABwss`, `s11_create_ABwss`(`A=wss B=wss`). 전송이 적혀 있지 않은 것(`A=? B=?`)은 `hint_during_save`, `s14_case_rename`, `s8_conflict`, `s9_offline`, `s10_restart`. **WSS가 드는 다섯 변형만** `--gateway-wss`를 더해 돌리고 그렇게 표시한다(제품 정의에는 WSS를 켤 길이 없다: BL-054 Low, 아래 "후속 제안의 분류"의 dev Compose 행). 그 밖의 변형과 PRD 20·26행은 제품 Compose 정의를 바꾸지 않고 돌린다. 전송이 적혀 있지 않던 변형은 이번에 전송을 적는다.
  - 그때까지 이 보고서는 앞의 실행이 보인 것과 보이지 않은 것만 적고, 그것을 제품 배포 그대로의 측정으로 적지 않는다. 두 측정 모두 `--gateway-wss`를 더한 stack이었다는 것을 같은 기준으로 적는다(Exit Criterion 7 (a), 17).
- **소유자의 답이 있어야 그것에 기대는 P2 작업을 시작할 수 있는 것**(아래 "후속 제안의 분류"의 "P2 전" 행 가운데): self-hosted runner 등록 둘(BL-150, 지금은 gate도 막는다), ADR-020 C1·C2·C5, ADR 상태 줄. Phase 승인의 요청과 함께 묻는다.
- 지금 이 결정이 내는 것: 네 조건 가운데 셋이 보이지 않았으므로 아직 Phase 승인을 요청하지 않는다. 보고는 지금도 한다: 막는 결정((i) runner 등록)은 소유자만 할 수 있다. P1-003J, PR #37, 이 보고서의 리뷰가 끝난 뒤 gate를 다시 판정하고, 그 판을 보고서와 승인 대상으로 낸다.

### 정책 문서가 Phase 전환의 승인에 대해 말하는 것 (찾은 문장 그대로)
| 파일:행 | 문장 |
|---|---|
| `AGENTS.md`:8 | "다음 Phase 진입은 사람 gate 승인." |
| `AGENTS.md`:21 | "정책 변경과 Phase 전환은 사람 승인이다." |
| `AGENTS.md`:20 | "Phase gate에 들어가기 전에 그 Phase의 필수 task가 모두 main에 실제로 반영되었는지 검증한다" |
| `docs/PROJECT_CONSTITUTION.md`:147 | "검증: Phase gate 미충족 시 다음 단계 착수 금지" (POL-029) |
| `policies/POLICY_REGISTRY.yaml`:288 | "acceptance": "Phase gate 미충족 시 다음 단계 착수 금지" (POL-029, 285행 requirement "… 진입 gate") |
| `docs/adr/ADR-018.md`:22 | "같은 Phase 안에서는 승인된 task를 이어서 한다. 다음 Phase로 가기 전에는 gate 검증 결과와 미해결 사항을 보고하고 사람의 승인을 받는다(POL-029 그대로)." |
| `docs/adr/ADR-018.md`:38 | "기존 승인 절차를 유지하는 것: 정책 변경, 보호 규칙 변경, force push, 필수 검증 실패, 운영 배포, Phase 전환." |
| `docs/adr/ADR-018.md`:59 | "POL-029 (단계 개발) \| gate 미충족 시 다음 Phase 착수 금지 \| Phase 전환은 사람 승인 그대로" |
| `docs/adr/ADR-020.md`:17 | "사용자가 P4 진입을 승인하기 전에는 다음 Phase로 가지 않는다." (P3 → P4의 것) |
| `docs/adr/ADR-020.md`:40 | "P4 진입은 사용자 승인 \| POL-029의 검증 "Phase gate 미충족 시 다음 단계 착수 금지", 모든 phase prompt "자동 진입 금지"" |
| `docs/adr/ADR-029.md`:68 | "(가) … PR이 열려 있거나 변경이 main에 없는 필수 task가 있으면 gate에 들어가지 않는다." |
| `docs/adr/ADR-029.md`:71 | "(라) gate의 수용 기준을 **main의 끝 commit에서** 실행한 결과와 그 commit의 CI run." |
| `prompts/phases/P1.md`:8 | "완료 시 다음 Gate에 대한 증거 링크 산출. 통과하지 못하면 작업을 끝내지 않고 status BLOCKED/FAILED로 기록." |
| `prompts/phases/P1.md`:12 | "다음 P2로 자동 진입 금지." |
| `prompts/phases/P2.md`:2 | "이전 phase gate 기록 확인" |
| `prompts/MASTER_PROMPT.md`:7 | "phase gate를 사람에게 보고하고 다음 단계는 승인 후 수행한다." |
| `docs/ROADMAP.md`:13–14 | "Gate: 두 PC virtual/real worker smoke; … latency/memory 측정" / "다음: P2" |
| `docs/specifications/ROADMAP.md`:2 | "Phase gates: documented acceptance, tests recorded, threat model, updated docs/handoff, operator review; fail closed on critical tests." |
| `docs/specifications/SDLC.md`:1–5 | Phase 전환의 승인을 말하는 문장이 없다. 5행은 운영 기준을 AGENTS.md와 ADR-018로 넘긴다 |

**이 문장들이 요구하는 것**: Phase 전환은 사람의 승인이다(AGENTS.md 8·21행, ADR-018 38행). gate가 채워지지 않으면 다음 단계를 시작하지 않는다(헌법 147행, POL-029). P2로 자동 진입하지 않는다(P1 prompt 12행). gate 보고서에는 필수 task의 main 반영과 main 끝의 실행이 있어야 한다(ADR-029 68·71행). gate에는 "operator review"가 든다(ROADMAP 명세 2행).

**순서에 대해 말하는 것**: ADR-018 22행은 "보고하고 … 승인을 받는다", MASTER_PROMPT 7행은 "사람에게 보고하고 다음 단계는 승인 후 수행한다"고 적는다: 보고가 있고 승인이 있다는 순서다. P0 gate는 그 순서였다(PROJECT_STATUS 12–13행: 보고서 제출 → "P0 gate 승인 (사용자)").

**말하지 않는 것**: 어느 문서도 보고서보다 먼저 준 조건부 승인을 명시적으로 인정하거나 금지하지 않는다. 조건이 채워졌는지를 누가 확인하는지도 적지 않는다(AGENTS.md 21행은 "자기 변경의 승인"을 금지한다: 작성 쪽이 조건 충족을 스스로 판정하는 것이 여기에 닿는지는 문서가 말하지 않는다). 지시 19 §8 자체가 두 경우를 나눠 두었다: "프로젝트 정책상 사전 조건부 승인이 인정되는 경우 동일한 승인을 다시 요청하지 않고 P2로 진행한다." / "최종 Gate 보고서 작성 이후 별도의 사람 승인이 반드시 필요한 경우에는 보고서와 승인 대상만 한 번에 정리하여 요청한다." **어느 쪽인지는 소유자가 정한다.**

### Development Transition과의 관계
- P1 gate의 승인은 P2 진입의 사람 승인이다(AGENTS.md, POL-029). **P2로 넘어가지 않았다**: P2 task는 없고 만들지 않았다.
- [Development Transition Gate](../../docs/DEVELOPMENT_TRANSITION.md)의 조건 열 개(TG-01–TG-10)는 P3가 끝날 때 검증하는 것이다(그 문서 3행: "조건 열 개 모두 NOT_RUN. P3가 끝날 때 검증한다"). P1 gate는 그것을 판정하지 않는다.

## 사람이 정할 것

### 소유자에게 한 번에 드는 것 (이 보고서와 함께)
**막는 결정** (답이 있어야 gate를 다시 판정하거나 넘길 수 있다):
1. **(i) self-hosted runner 등록 둘의 결정(BL-150) — PR #37(OPS-007의 리뷰)**: 등록을 지울지, 위험을 받아들여 ADR-032에 적을지(PR #37 본문 "주인의 결정이 필요한 것"). 이것 없이 PR #37의 Codex H1이 닫히지 않고, orchestrator는 OPS-007의 리뷰를 조건 2에 세었다(위 "orchestrator의 결정"). 다른 길: 소유자가 그 리뷰를 조건 밖이라고 적는다.
2. **(ii) Phase 승인 자체**: gate가 보인 뒤 보고서와 승인 대상을 한 번에 낸다. 그때 "P2 전" 행 가운데 P2 작업이 기대는 것(BL-150, ADR-020 C1·C2·C5, ADR 상태 줄)을 함께 묻는다.

**막지 않는 것**:
3. **선택(막지 않는다, 기본값이 있다): 지시 19 §4에 어긋나는 결함 셋 가운데 2와 3의 때.** 기본값(orchestrator): 셋 모두 P1-003J에서 고친다. 2와 3의 수정은 이미 그 branch에 commit되어 리뷰를 기다린다. 답이 없으면 기본값대로 간다. 2(ADR-034 한계 14)는 P1-003E 전부터 있어 ADR-034가 backlog에 두었고, 3(ADR-016 한계 19)은 소유자가 2026-12-20에 한계와 함께 승인한 ADR의 것으로 그 한계가 "P2에서 adapter가 이 directory를 쓰기 전에 정한다"고 때를 정했다. 소유자는 둘 중 하나나 둘 다를 그 때에 둘 수 있다: 그러면 길이 짧아진다. orchestrator는 1(ADR-034 한계 2, P1-003E가 만든 약화)을 선택지로 내지 않는다: 1만으로 Exit Criterion 7은 충족이 아니다(소유자는 물론 1에 대해서도 정할 수 있다). 지시 19 §7: "불필요하게 P1의 개발 범위를 계속 확대하지 않는다." 위 "알려진 제한사항".
4. **열린 결정**: 아래 표에서 "닿지 않는다"로 분류한 것 — 2(Linux·Windows 실제 기기, BL-047·BL-035), 4(후속 제안의 분류: P1-003J와 runner 등록은 빼고), 5-3(둘째 Mac의 Control Plane RSS), 5-4(SSH 터널과 AT-004, BL-048), 5-5(ADR 상태 줄, BL-088), 5-6(OPS-004·OPS-006의 DONE 읽기). 5-1(P1-004B 승인의 읽기)은 Criterion 13에 간접으로 닿고 기록은 YES의 읽기다: 소유자가 부정하면 (가)가 깨진다.
5. **소유자가 승인한 예외 둘 — 알려진 제한사항**(지시 21, 풀린 것이 아니다): 크기 상한 가까이의 일부 게시(ADR-034 한계 12 → P1-003F, Medium, P2 종료 전), 여러 PC의 지속적인 동시 게시(한계 15 → P1-003G, High, P3 종료 전, BL-073). 위 "알려진 제한사항".
6. **열린 High backlog 23개**(`0788a4f`의 registry. PR #48의 상태는 위 "잔여 위험 및 후속 Backlog"): BL-012, BL-019, BL-020, BL-023, BL-036, BL-044, BL-048, BL-061, BL-069, BL-071, BL-073, BL-076, BL-103, BL-118, BL-137, BL-150, BL-151, BL-161, BL-164, BL-165, BL-166, BL-167, BL-168. 그 가운데 소유자의 결정이 걸린 것: BL-150(위 (i)), BL-151, BL-161, BL-165, BL-023(위 "잔여 위험 및 후속 Backlog").

각 항목에 그것이 Exit Criteria 열아홉이나 네 조건에 닿는지와 그 까닭을 적었다. 닿는 것은 위 표에 "충족이 아니다"·"부분"으로 보였다. 닿지 않는 것은 열린 결정으로 남고 backlog에 있다(감사의 BL id. 그 감사(OPS-009, PR #48)는 merge 전이다). 감사는 이 보고서의 앞 판(2026-12-22 첫 판)이 물은 결정 여덟을 BL-102(Medium, 승인 대기)로 묶었다. 그 가운데 "PRD 목표값의 측정"(5-2)은 이번 측정이 있고 다시 잰다, 나머지 일곱은 그대로 열려 있다: registry는 OPS-009의 branch에 있어 이 branch가 고치지 않는다.

| # | 결정 | 닿는가 | 까닭 | backlog |
|---|---|---|---|---|
| 1 | PRD 22행의 30초가 무엇을 재는가 | 닫힘 | 지시 19 §2가 정했고 지시 21이 범위를 정했다. 판정은 Exit Criterion 7 | — |
| 2 | Linux·Windows Worker의 실제 기기 smoke 없음을 받아들이는가 (D2) | 닿지 않는다 | Criterion 16은 "실제 두 PC"이고 macOS 두 대로 보였다. Linux·Windows는 AT-028(macOS/Linux)의 남은 것이고 열아홉에 이름으로 없다 | BL-047(Medium), BL-035(Enhancement) |
| 3 | P1-001C를 gate 전에 넣는가 | 닫힘 | PR #42가 승인과 함께 merge되었다 | — |
| 4 | 후속 제안의 분류 | 대부분 닿지 않는다 | 아래 표의 항목은 대부분 열아홉의 글 밖이다(P1-003F·P1-003G는 지시 21이 Criterion 7의 범위 밖으로 둔 것). 예외 둘: P1-003J는 Criterion 7과 ADR-029 결정 7 (가)에 닿고(gate 전 필수), OPS-007의 runner 등록은 Criterion 18과 조건 2에 닿는다(아래 8·9행) | 표의 항목마다 |
| 5-1 | P1-004B(#30)의 승인 해석 | 간접으로 닿는다 | Criterion 13(감사 로그)의 task이고 ADR-029 결정 7 (가)의 `approval`이다. 기록은 소유자의 글("30을 승인 했더니")을 승인으로 읽은 YES이고 그 읽기는 확인 전이다: Criterion 13 행에 그렇게 적었다. 소유자가 읽기를 부정하면 (가)가 P1-004B에서 깨진다 | BL-102 |
| 5-2 | PRD의 목표값(20행 p95 둘, 26행 합산 idle 메모리)이 gate의 "측정"에 드는가 | 닿는다 → **측정은 있다, 다시 잰다** | Criterion 17이다. 드는 것으로 보고 기준 장비에서 쟀다([nfr_b6c1234/](../evidence/P1-GATE/nfr_b6c1234/SUMMARY.md)). 잰 stack이 제품 Compose 정의 그대로가 아니어서 17을 부분으로 적었고, P1-003J 뒤의 main에서 제품 정의 그대로 다시 잰다 | BL-102 |
| 5-3 | 둘째 Mac의 Control Plane RSS 157.0·88.6 MiB(smoke 실행 5·6)를 조사하는가 | 닿지 않는다 | Criterion 17의 측정은 있다. 이 값의 원인 조사는 목표(4 GB)에 견준 판정을 바꾸지 않는다 | BL-102 |
| 5-4 | SSH 터널로 AT-004의 "NAT 뒤 연결"을 갈음하는가 | 닿지 않는다(열아홉의 글에) | Criterion 16은 두 PC의 연동이고 보였다. NAT는 AT-004(POL-004)의 수용이고 열아홉에 이름으로 없다. AT-004는 PARTIAL로 둔다 | BL-048(High), BL-102 |
| 5-5 | 승인 기록 없이 "제안"으로 남은 ADR 상태 줄(ADR-009·021·023·024, ADR-018 결정 4–6) | 닿지 않는다 | 문서의 상태이고 task의 merge와 delivery는 따로 기록되었다 | BL-088(Low) |
| 5-6 | OPS-004·OPS-006을 DONE으로 읽은 것 | 닿지 않는다 | 운영 task이고 P1의 Exit Criteria에 들지 않는다 | BL-102 |
| 7 | 지시 19 §8의 조건부 승인이 정책에서 인정되는가 | **P2 진입 자체에 닿는다** | 네 조건 밖의 문제다: 조건이 채워진 뒤 P2로 가는 길이 무엇인지다. 위 "조건부 승인에 대해 소유자가 그 뒤에 적은 것". orchestrator는 앞의 결정(`cc86904`)을 거두고 둘째 갈래(보고서와 승인 대상을 한 번에 요청하고 답을 기다린다)로 정했다(위). 소유자가 첫째 갈래라고 적으면 그에 따른다 | BL-102 |
| 8 | 지시 19 §4에 어긋나는 결함 셋 가운데 2·3의 때 | **닿는다**(Criterion 7, 조건 1·4, ADR-029 결정 7 (가)) | 기본은 셋 모두 P1-003J에서 고치는 것이다. 2·3을 앞의 때에 두어도 1 때문에 7은 충족이 아니다 | BL-069, BL-070 |
| 9 | self-hosted runner 등록 둘(PR #37의 Codex H1) | **닿는다**(Criterion 18, 조건 2) | orchestrator가 OPS-007의 리뷰를 조건 2에 세었다. 그 리뷰가 이 결정 없이 닫히지 않는다 | BL-150 |

### 1. PRD 22행의 30초 (정해졌다: 소유자 지시 19 §2, 범위는 지시 21)
- 정해진 것: 시작은 원본 PC의 저장, 끝은 다른 온라인 PC의 적용. 게시를 시작으로 바꾸지 않는다. 30초를 완화하지 않는다. 이 보고서의 2026-12-22 첫 판이 낸 권고 A(게시 기준)는 지웠다. 지시 21이 두 경우를 범위 밖으로 뺐다(위 "알려진 제한사항"). PR #45가 PRD 22행의 글을 그 정의와 범위로 고쳤다(main `dde676b`).
- 지금의 사실: 그 범위에서 30초의 지연은 채운다. 잰 code가 main `dde676b`의 code와 같다. 지시 19 §4의 보호는 지켜진다고 보이지 않았다(Exit Criterion 7의 (b), P1-003J).

### 2. Linux·Windows Worker의 실제 기기 smoke가 없는 것을 받아들이는가 (D2)
- D2(2026-12-19)의 답은 "두 번째 PC는 macOS. Linux Worker의 실제 기기 smoke는 없다"였다.
- 있는 것: hosted Linux amd64 runner에서 Worker 둘을 띄우는 gatesmoke와 Compose smoke(run 51092177890), e2e의 Linux binary. 없는 것: Linux 실기기, Windows의 실행(P1-001C에서 `GOOS=windows` build·vet만, ADR-013 한계 16: Windows Worker는 고려하지 않았다).
- 선택지: (가) 받아들이고 한계로 적는다, (나) Linux 실기기 smoke를 gate 조건으로 더한다(장비가 없다), (다) 다음 gate에서 다시 본다.
- **권고: (가)**, 그리고 Linux 실기기는 장비가 생기면 하는 backlog로 둔다. 근거: D2에서 이미 답을 받았고, AT-028의 "Linux smoke"는 CI의 실행으로 일부 채워졌다. Windows는 P1의 정책(AT-028: macOS/Linux)이 요구하지 않는다.

### 3. P1-001C를 gate 전에 넣는가 (닫힘)
소유자가 PR #42를 승인했고("42 승인. merge 진행해줘.", 지시 19 §1) main `b9f7638`에 들어갔다. 2026-12-22 첫 판의 권고 (가)대로다.

### 4. 후속 제안의 분류 (P2 전에 / backlog)
| 항목 | 근거 | 제안 |
|---|---|---|
| P1-003E(저장 → 다른 PC 30초) | 소유자 지시 19 §2·§3·§6, ADR-034 | **P2 전(필수)**. 했다: PR #45 main `dde676b`, `DONE`(main CI run 51375970409 성공) |
| P1-003J(지시 19 §4에 어긋나는 결함 셋: ADR-034 한계 2·14, ADR-016 한계 19) | 이 보고서의 Exit Criterion 7, 독립 리뷰 1차 `8244e71` | **gate 전(필수)**. 진행 중: branch `agent/P1-003J-1`(main `dde676b`에서) |
| P1-003F(크기 상한 가까이의 일부 게시), P1-003G(여러 PC의 잇단 게시), P1-003H(옛 journal의 보고) | 소유자 지시 21·22 | P1-003F: P2 안(Medium). P1-003G: P3 안(High, BL-073). P1-003H: P3 종료 전 재평가(Low) |
| P1-004B의 `status` | ADR-029 결정 7(가). 2026-12-23에 #30의 승인 글을 옮겨 적고 `DONE`으로 고쳤다 | 했다. 해석의 확인은 사람이 정할 것 5-1 |
| main의 증거 파일에 남은 home 절대 경로: `context/evidence/` 아래 22개 파일(P1-001D 7, P1-004C 7, P1-002C 3, P1-004E 2, P1-002·P1-002B·P1-004A 1씩) | 공개 저장소. P1-001C는 자기 증거를 가렸다 | **P2 전**: 문서만 고친다. 이력에는 남는다(force push 금지) |
| OPS-007의 self-hosted runner 등록 둘(지울지, 위험을 받아들일지) | PR #37 설명 "주인의 결정이 필요한 것". 리뷰의 H1이 이 결정 없이 닫히지 않는다 | **지금**(막는 결정 (i): Exit Criterion 18, 조건 2. 보안 경계, 사람 결정) |
| ADR-020 C1(셋째 provider: Gemini CLI / Antigravity CLI), C2(Orchestrator가 provider를 실행하는 길), C5(main의 보호 규칙) | ADR-020 "확인이 필요한 것". P2가 provider 실행을 검증한다. 지시 19 §9는 ADR-005에 따라 셋째를 Antigravity CLI로 적었다 | **P2 전**(P2 계획에 필요). C1은 지시 19 §9가 답한 것으로 읽을 수 있다: 소유자가 확인 |
| ADR-020 C3, C4, C6, C8 | 같음 | backlog(P3·P4 전) |
| ADR의 상태 줄 가운데 승인 기록을 찾지 못한 것 | 사람이 정할 것 5-5 | P2 전(소유자가 정한 뒤 문서만) |
| P1-003D의 열린 low L6·L8 | 진단 문구. 거절은 맞다(P1-003D 증거 29행) | backlog |
| 도는 Worker의 설정 follower(`configsync.New`)가 상대 경로 guard를 지나지 않음(`run --state-dir`, link를 거친 작업 directory의 `..`) | P1-003D 증거 251행, main의 알려진 한계 | backlog |
| `gitexec.OK`가 git의 exit 128을 "없다"로 돌려줌 | HANDOFF, P1-003D 증거 266행 | backlog |
| dev Compose(`make dev-up`)에 `--gateway-wss`를 켤 길이 없음 | [두 Mac WSS 실행 기록](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md) 관찰. P1-001C는 main에 들어갔다. 두 Mac 측정은 이 때문에 Compose 정의의 사본을 고쳐 WSS를 켰다(Exit Criterion 7 (a), 17) | backlog(BL-054 Low, 승인 대기) |
| P1-001C의 남은 low 둘(Codex, `5f52ad9`)과 관찰 둘 | PR #42 본문 "남은 low" | backlog |
| P1-004I(복구 절차와 훈련의 충실도), P1-004J(backup inventory와 검사의 강화) | 지시 9가 승인 범위에서 뺐다 | backlog(실제 운영 data를 두기 전) |
| P1-006A–D(Compose reader의 정밀도, suite 변형, Docker Desktop `/host_mnt`, Docker 정리), P1-006E(Linux CI의 Compose smoke) | ACTIVE_TASKS 제안 | backlog. P1-006E는 지금의 job `linux amd64 (compose)`와 겹치는지 먼저 본다 |
| P1-004F–H(등록 자격 증명, CLI 출력, 설정 저장소 복구 runbook) | ACTIVE_TASKS 제안 | backlog |
| OPS-005(쌓은 PR의 재발 방지) | 9차 리뷰 둘 다 FAIL, PR 없음 | backlog |
| 이미 push된 commit의 author e-mail에 local 계정·host 이름 | P1-003D 증거 6행(branch의 commit 다섯, squash라 main에 없다). main의 첫 commit `21cb083`에도 noreply가 아닌 주소가 하나 있다(`git log origin/main --format=%ae`) | 받아들인다(force push 금지). 기록만 |

"P2 전" 행 가운데 소유자의 답이 있어야 그것에 기대는 P2 작업을 시작할 수 있는 것은 runner 등록(BL-150: 지금은 gate도 막는다), ADR-020 C1·C2·C5, ADR 상태 줄이다. home 경로를 가리는 것은 문서만 고치는 일이라 답을 기다리지 않는다.

### 5. 그 밖에 사람의 결정이 필요한 것
1. **P1-004B(#30)의 명시 승인: 기록함. 해석이 맞는지 소유자가 gate에서 확인한다.** 소유자의 글(2026-12-22T01:56:19Z, 세션): "아니 승인대기라고 해서 30을 승인 했더니 32가 컨플릭이 발생했어~! 뭐가 문제지?" #30은 그 1분 앞(01:55:02Z)에 소유자가 GitHub에서 직접 merge했다(agent가 merge하지 않았다). 이 글을 PR #30 본문의 "승인이 필요한 결정"에 대한 명시 승인으로 읽어 [2026-12-23_OWNER_APPROVALS_30_38.md](../audits/2026-12-23_OWNER_APPROVALS_30_38.md)에 옮겨 적고 P1-004B를 `DONE`으로 고쳤다. 해석이 틀리면 소유자가 바로잡는다. 그 전의 기록(2026-12-23 오전): 저장소 기록에서 찾지 못했다(2026-12-23에 찾은 곳: `context/audits/`의 소유자 지시 파일, PR #30의 본문, PR #30의 comment 0개). `2026-12-22_OWNER_INSTRUCTION_9.md`는 #30을 5절 "#30 Merge 및 main 반영 확인"으로만 든다. (이 문장들은 그 파일을 쓰기 전의 것이다.)
2. **PRD의 목표값이 gate의 "측정"에 드는가 (측정은 있다, 다시 잰다).** 드는 것으로 보고 (가)를 했다: PRD 20행의 p95 둘과 26행의 합산 idle을 Mac mini M4 16 GB에서 쟀다(위 "PRD 20행·26행의 측정": 31.5·71.0 ms, 301 ms, 230 MiB·host 쪽 가장 넓게 약 2.6 GiB). 잰 stack은 제품 Compose 정의에 `--gateway-wss`를 더한 것이라 Exit Criterion 17은 부분이고, P1-003J 뒤의 main에서 제품 정의 그대로 다시 잰다(orchestrator의 결정). 그 측정의 다른 한계(한 계정의 다섯 세션, 고른 연산 혼합, 한 종류의 이벤트, 메모리 압박이 있던 장비, Worker 없는 짧은 idle 창, 독립 재현 없음)를 받아들일지는 소유자가 볼 수 있다. 앞 판의 글: PRD 20행은 재지 않았고 26행은 첫째 Mac에서 쟀다(중앙값 합 186.2 MiB).
3. **두 번째 Mac에서의 Control Plane RSS 157.0·88.6 MiB**(실행 5·6). 첫 Mac의 3–6배다. 결함인지 보지 않았다. 조사할지 정해 주어야 한다. 권고: backlog(목표 4 GB에 비해 작다).
4. **"실제 두 PC"의 연결 방식.** 실행 1·2와 WSS 실행은 SSH 역방향 터널로(P1-003E 최종 실행의 연결 경로는 증거에 적혀 있지 않다) 두 번째 Mac의 loopback에 gateway를 붙였다. Worker의 outbound mTLS가 실제 LAN·NAT를 지나는 것은 보지 않았다. 이것으로 AT-004의 "NAT 뒤 연결"을 갈음할지 정해 주어야 한다. 권고: 갈음하지 않는다(AT-004는 PARTIAL 유지).
5. **ADR의 상태 줄.** 2026-12-23에 소유자의 승인 글이 저장소에 있는 것만 고쳤다(아래 "기록끼리 어긋나는 것"). **남긴 것**: ADR-009(근거는 PROJECT_STATUS 2026-12-19 "P1-000 DONE, ADR-009 승인": agent가 쓴 줄이고 소유자의 글이 아니다), ADR-021(근거는 P1-004D `delivery.approval`의 GitHub merged_by: agent도 같은 계정을 쓰고 소유자의 글은 찾지 못했다), ADR-024(근거는 #30의 "30을 승인 했더니": 승인으로 읽은 것이 작성 쪽의 해석이고 위 5-1이 확인을 기다린다), ADR-023("제안, 독립 검토 대기". P1-004E의 승인은 agent의 해석이다), ADR-018 결정 4–6("제안 (승인 필요)"). ADR-032는 main에 없다(PR #37). 선택지: (가) 소유자가 각각을 확인하고 상태 줄을 고친다, (나) 그대로 두고 승인의 근거를 각 task의 `delivery.approval`로만 둔다. 권고: (가).
6. **OPS-004·OPS-006을 DONE으로 적은 것.** OPS-004의 독립 리뷰는 #27에서 열한 round 모두 통과하지 못했고, 11차의 medium을 OPS-006(#31)이 고쳐 두 reviewer가 `bf0eb0d`에서 PASS했다. #31의 본문이 "OPS-004는 이 PR이 main에 들어가야 DONE이 된다"고 적었고 그 조건대로 `DONE`으로 적었다. 이 읽기가 맞는지 확인해 주어야 한다.
7. **조건부 승인(지시 19 §8)이 정책에서 인정되는가.** 위 "P2 진입 가능 여부"의 인용대로 문서는 이것을 정하지 않는다. orchestrator(Claude Code, 이 세션의 lead agent)는 앞의 결정(`cc86904`: 조건이 보이면 다시 묻지 않고 P2로 간다)을 독립 리뷰 뒤 거두고, 둘째 갈래(보고서와 승인 대상을 한 번에 요청하고 답을 기다린다)로 정했다(위 "orchestrator의 결정"). 소유자가 첫째 갈래라고 적으면 그에 따른다.

## gate 전에 남은 일 (작성 쪽이 할 수 있는 것)
1. (했다, 2026-12-24 phase 2) `origin/main` `dde676b`을 합쳤다(`ab48191`). merge commit, tree의 같음, (나)·(다)를 다시 한 기록, PR head의 두 확인과 CI, Exit Criteria의 "충족(branch)"를 main의 사실로. 감사 도구 출력 [pr_audit_dde676b.txt](../evidence/P1-GATE/pr_audit_dde676b.txt). ACTIVE_TASKS의 P1-003E `pr`·`ci`·`review`·`merged`와 OPS-008 `DONE`. 옛 서버의 시나리오 12([oldserver_b6c1234/](../evidence/P1-GATE/oldserver_b6c1234/SUMMARY.md)).
2. (했다, 2026-12-24 phase 3a) main CI의 결론: (라), Exit Criterion 19, 조건 3, P1-003E의 `main_verified`와 `DONE`.
2-1. (했다, 2026-12-24 phase 3b) PRD 20·26행의 측정 결과([nfr_b6c1234/](../evidence/P1-GATE/nfr_b6c1234/SUMMARY.md)): Exit Criterion 17, gate 항목 8, 조건 1, 사람이 정할 것 5-2.
2-2. (했다, 2026-12-24) 이 보고서의 독립 리뷰 1–3차의 결함을 회차마다 한 번에 고쳤다(위 "독립 리뷰 결과"의 "이 보고서", 증거 README "gate 보고서의 독립 리뷰").
3. P1-003J: 구현, 두 독립 리뷰, merge, main에서의 확인. 그 main에서 영향받는 동기화 시나리오의 두 Mac 재측정과 PRD 20·26행의 재측정을 한 실행으로(계획: 위 "orchestrator의 결정"의 "다시 재기"). 그 결과로 Exit Criteria 7·17과 조건 1·4를 다시 판정한다.
4. PR #37: 소유자의 runner 등록 결정(BL-150) 뒤 두 reviewer가 다시 보고 닫는 것. 그 결과로 Exit Criterion 18과 조건 2를 다시 판정한다.
5. 이 보고서의 두 독립 리뷰가 high·medium 없이 닫히는 것(위 "독립 리뷰 결과"의 "이 보고서").
6. 소유자의 답(위 "소유자에게 한 번에 드는 것")을 받아 이 보고서와 `docs/TRACEABILITY.csv`·`evals/CASES.json`(사람이 고른 것만)을 고친다.

## 기록끼리 어긋나는 것
2026-12-23–24에 고친 것:
- ACTIVE_TASKS의 P1-002C·P1-006·P1-004C·OPS-006·OPS-004·P1-004B·P1-001C의 `status`와 `delivery`, ADR-029 전 P1 task 아홉의 `merged`·`main_verified`, `CLOSED_UNMERGED.json`의 #25. HANDOFF와 PROJECT_STATUS의 옛 줄은 지우지 않고 지금의 사실을 더했다.
- ADR 상태 줄(승인 글이 저장소에 있는 것만): ADR-025·ADR-026·ADR-030(소유자 지시 9의 3·4·2절), ADR-031, ADR-033. 옛 상태는 각 줄에 남겼다.
- P1-003C의 `acceptance_result`: "ADR-017은 제안 상태"는 merge 전의 문장이라고 덧붙였다.
- 이 보고서가 PRD의 메모리 목표를 "27행"이라 적었다: main과 PR #45 branch의 `docs/PRD.md`에서 그 줄은 **26행**이다. 고쳤다.

고치지 않은 것 (찾은 것):
- **P1-003E 증거의 시나리오 9** (phase 1에 찾았고 PR #45의 `3147e8e`가 풀었다): 도구의 표와 CSV가 `content_identical`을 False(0/3)로 적는 것은 도구가 그 시나리오에서 그 열을 채우지 않은 것이다. 시행 기록의 비교 field가 `measurement/final_b6c1234_s8_s9_s10.json`에 있고(세 시행 모두 `A>B_matched`·`B>A_matched`·`trees_equal_after` true), README의 "읽는 법" 문단이 그것을 적는다. 두 reviewer가 `699eee6`에서 같은 것을 medium으로 냈고 `3147e8e`에서 닫았다.
- **P1-003E 증거 README의 offline 재접속** (풀림): 지금의 README는 이번 측정을 36–42 s로 적고 "약 33초"는 앞선 `961b3c9`의 측정이라고 적는다.
- **옛 서버의 시나리오 12** (풀림): 결과를 [oldserver_b6c1234/](../evidence/P1-GATE/oldserver_b6c1234/SUMMARY.md)에 실었다(위 "실제 두 Mac 연동 결과").
- **P1-003E 증거 README의 문서 표기 low**(두 reviewer가 16·15차에 backlog로 분류): 이 branch가 고쳤다(위 "독립 리뷰 결과").
- `context/ACTIVE_TASKS.yaml`: OPS-007 항목이 없다. P1-001B의 `pull_request`는 #12만 적는다. main의 OPS-008(`IN_REVIEW`·`merged` NO)과 P1-003E(`ci`·`review` PENDING)는 이 branch가 merge된 사실로 고쳤다.
- `docs/TRACEABILITY.csv`: P1 행은 main과 맞다(상태 열 하나뿐. 상태는 `evals/CASES.json`과 같아야 한다: `scripts/validate_bundle.py` 16행).
- 이 작업이 고치지 않는 파일에서 낡은 것: `evals/CASES.json`의 AT-002·AT-004·AT-008·AT-028 `remaining`(BL-010), `prompts/phases/*.md` 2행의 "(없음: P0)"(BL-176).
- `context/evidence/P1-GATE/README.md` 42행의 RSS 범위는 "(실행 1–3)"이라 적혀 있어 실행 4–6을 요약하지 않는다(BL-101).
- 소유자 지시 6은 main에 없다(PR #37). 지시 19·21·22는 PR #45로 main에 들어갔다. 지시 23은 branch `agent/OPS-009-1`(PR #48, 열림)에 있고 main에 없다(BL-157). 지시 24·25는 이 branch에 더했다.
- **P1-003J의 task 기록은 세 곳에 있어야 한다**: 이 branch의 ACTIVE_TASKS(2026-12-24에 더했다), backlog branch(OPS-009: 2026-12-24 확인 때의 head `a7925df`에 P1-003J가 적혀 있다), 그 task의 branch `agent/P1-003J-1`(2026-12-24 확인 때의 `25f5b62`에는 아직 항목이 없다: 그 PR 전에 더한다). 셋은 merge 때 맞춘다.
- **PR #37과 이 branch가 같은 기록을 고친다**: 둘 다 ACTIVE_TASKS의 P1-002C·P1-004B·P1-006·P1-004C·OPS-004·OPS-006을 `DONE`으로 고치고, 둘 다 `context/audits/CLOSED_UNMERGED.json`에 #25의 기록을 더한다. 나중에 merge되는 쪽이 맞춘다.
- HANDOFF의 "OPS-008 인계" 절은 OPS-008이 `IN_REVIEW`이던 때의 기록이다: 이 branch가 그 절에 이력이라고 표시했다(OPS-008은 `DONE`, 그 근거는 [later_commits_ops008_dde676b.txt](../evidence/P1-GATE/decision7/later_commits_ops008_dde676b.txt)와 PR #46 본문).
- 지시 24의 기록에서 SSH alias 이름 하나를 뺐다(공개 저장소에 접속 정보를 적지 않는다는 앞선 지시. 지시 19의 기록과 같은 처리): 그 기록의 머리말에 적었다.

## 비용
AI API 0. GitHub Actions는 public 저장소의 Standard hosted runner라 무료라고 ADR-032가 적었다(ADR-032는 PR #37에 있고 main에 없다). P1 전체의 합계는 집계하지 않았다. ROADMAP의 P1 추정(3–4주)은 고치지 않았다.

## 사용자 결정
- 2026-12-23 소유자 지시 19: PR #42·ADR-033의 명시 승인(§1), PRD 22행 30초의 정의(§2), 동기화 개선의 구현·merge 승인(§6), P1 완료와 P2 진입의 **조건부** 승인(§8).
- 2026-12-23 소유자 지시 20: 리뷰 효율화(ADR-035)와 그 문서 변경의 merge 승인(§10). PR #46으로 main `0d20e58`에 들어갔다.
- 2026-12-23 소유자 지시 21: N26·N27을 P1-003E의 수용 기준에서 빼고 backlog로(기술 부채, 해결 아님). 지시 22: 그 backlog의 일정과 공통 관리 정책. 지시 23: backlog 소급 감사와 Phase gate 때의 보고(§11).
- 2026-12-24 소유자 지시 24(장시간 실행의 진단과 복구, §7의 진행 순서)와 지시 25(스스로 만든 제한의 관리, §5).
- **gate의 승인은 아직 없다.** 조건부 승인의 네 조건 가운데 셋째만 보였다(위 "P2 진입 가능 여부"). orchestrator는 조건이 보인 뒤에도 보고서와 승인 대상을 소유자에게 내고 답을 기다린다.
