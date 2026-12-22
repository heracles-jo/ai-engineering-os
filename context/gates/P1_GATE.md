# P1 gate 보고 (초안, 2026-12-22. ADR-029 결정 7의 기록 정상화 2026-12-23. P1-001C merge와 소유자 지시 19 반영 2026-12-23)

- 상태: **승인 요청 전 초안이다. gate는 통과가 아니다. 지금은 P2에 들어갈 수 없다**(아래 "P2 진입 가능 여부"). P1-001C(PR #42)는 main `b9f7638`에 들어갔다. 소유자 지시 19(2026-12-23)가 PRD 22행의 30초를 "원본 PC의 저장 → 다른 PC의 적용"으로 확정했고, main `b9f7638`은 그것을 **채우지 못한다**. 그것을 고치는 P1-003E(ADR-034: branch `agent/P1-003E-1`의 `docs/adr/ADR-034.md`, main에 없다)가 진행 중이고 merge되지 않았다. 판정은 모두 작성 쪽의 **제안**이고 정하는 것은 사람이다. <!-- P1-003E merge 뒤 갱신 -->
- 대상: main `b9f7638`(2026-12-22T15:11:42Z, PR #42 squash). main의 tree는 승인받은 head `8ff007e`의 tree와 같다(`65a70a9d068a`). `b9f7638`의 CI run 51092177890은 성공했다(2026-12-22T15:23:08Z: Linux job 넷 integration·compose·e2e·go 성공, macOS job은 main에서 skipped). 앞선 main `30e43af`의 run 51083252602, `8c99c90`의 run 51078371585도 성공했다. <!-- P1-003E merge 뒤 갱신 -->
- 기준: [P1 계획](../../docs/P1_PLAN.md) 24–36행의 gate 항목 여덟(= [ROADMAP](../../docs/ROADMAP.md) P1 절, [P1 prompt](../../prompts/phases/P1.md) "완료 Gate"), [ADR-029](../../docs/adr/ADR-029.md) 결정 7이 gate 보고서에 요구하는 네 가지, 그리고 소유자 지시 19 §7의 Exit Criteria 열아홉과 §8의 보고서 항목 열(지시의 원문은 branch `agent/P1-003E-1`의 `context/audits/2026-12-23_OWNER_INSTRUCTION_19.md`. main에는 아직 없다: P1-003E의 PR로 들어온다).
- 이 보고서의 절: 아래 열 절이 소유자 지시 19 §8의 열 항목이다(같은 이름). 그 뒤에 "사람이 정할 것", "gate 전에 남은 일", "기록끼리 어긋나는 것", "비용", "사용자 결정"이 있다.
- 검증의 성격:
  - **독립 리뷰를 받은 것**: 2026-12-20 이후의 PR(#21부터)은 Codex CLI와 새 문맥의 Claude Code가 읽었다(ADR-018, ADR-027). gate 준비 PR #39·#41·#44도 두 reviewer PASS 뒤 merge했다. reviewer가 본 것은 diff와 저장된 출력이다: 실행을 다시 한 것은 일부다(PR 설명에 적힌 것만).
  - **작성 쪽의 실행인 것**: 실제 Mac 두 대 실행 1·2, 단일 host smoke 실행 1–6, P1-001C의 두 Mac WSS 실행, 모든 변형 검사, 복구 훈련의 local 실행. `evals/CASES.json`의 P1 관련 수용시험은 모두 `verified_by: self`다.
  - **독립 검토가 없던 것**: P1-000부터 P1-003C까지(PR #8–#17)는 같은 세션의 reviewer agent만 읽었다(그 task들의 `acceptance_result`: "독립 검토 없음"). 사람이 merge하고 ADR을 승인했다.

## 판정 요약
- gate 항목 여덟(P1 계획) 가운데 일곱은 증거가 있어 **충족**을 제안한다. latency/memory는 잰 값은 있으나 **PRD 22행의 30초를 채우지 못하고**(소유자 지시 19 §2의 정의로) 다른 목표와 견줄 수 있는 값이 아니어서 **미충족**을 제안한다. 실제 두 PC는 macOS 두 대뿐이고 연결은 SSH 역방향 터널이다(실제 NAT가 아니다).
- Exit Criteria 열아홉(지시 19 §7) 가운데 "설정 동기화 30초 이내"는 **미충족**이고 "성능 및 메모리"는 **부분**이다. 열 가지는 P1-003E가 영향을 주어 **그 merge 뒤 다시** 보아야 한다(아래 표).
- ADR-029 결정 7: (가)는 `context/ACTIVE_TASKS.yaml`의 P1 필수 task 모두 `DONE`이고 `merged`·`main_verified`가 `YES`다(P1-001C 포함, 2026-12-23). 그러나 지시 19가 요구하는 P1-003E가 main에 없다(ACTIVE_TASKS에 아직 항목이 없다: 그 branch가 더한다). (나)는 도구가 exit 1이지만 `NOT_VERIFIED` 셋(#24·#26·#32)을 따로 확인했다. (다)는 되돌린 것을 찾지 못했다. (라)는 P1-003E merge 뒤 main의 끝에서 한다. <!-- P1-003E merge 뒤 갱신 -->
- **결론(제안): 지금은 gate에 들어갈 수 없다.** 남은 것은 P1-003E의 merge, 그 뒤의 다시 보기(Exit Criteria 표의 "다시"), (라), 그리고 사람의 판단이다.

## 전체 P1 Task 완료 현황
`context/ACTIVE_TASKS.yaml`의 2026-12-23 값이다. 근거는 [decision7/delivery_check.txt](../evidence/P1-GATE/decision7/delivery_check.txt)와 [not_verified_and_closed.txt](../evidence/P1-GATE/decision7/not_verified_and_closed.txt)(둘 다 main `30e43af` 때의 출력이다. P1-001C는 이 절의 2026-12-23 확인: `git rev-parse`, `gh pr view 42`, `gh run view 51092177890`, 감사 도구). "리뷰"는 기록과 PR 본문에 적힌 것의 요약이다(PR #30–#35에는 comment와 GitHub review가 없다). merge는 모두 저장소 소유자의 계정이다(agent도 같은 계정을 쓴다). **ACTIVE_TASKS의 `status`가 `DONE`이 아닌 것은 DONE으로 적지 않았다.**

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
| P1-004A | #21 | `e996a77` MERGED_INTO_MAIN | 기록(delivery) | Codex CLI·새 문맥 Claude 일곱 round, 5–7차 둘 다 high·medium 없음 | 받음(2026-12-21) | DONE |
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
| P1-004F, G, H | 없음 | 없음 | — | — | 제안(승인 전) | TODO |
| P1-004I, J | 없음 | 없음 | — | — | 제안(승인 전, 지시 9가 승인 범위에서 뺐다) | TODO |
| P1-006A–E | 없음 | 없음 | — | — | 제안(승인 전) | TODO |
| P1-GATE | #39, #41, #44 (준비) | `6da7b0a`, `2223657`, `30e43af` | 성공 | 셋 다 두 reviewer PASS 뒤 merge | gate 자체는 사람 승인 | IN_PROGRESS |

- **P1-003E**(저장 → 다른 PC 30초, ADR-034): 소유자 지시 19 §2·§3·§6이 요구한 P1의 필수 작업이다. branch `agent/P1-003E-1`에 계약과 설계(`ad50c31`)가 있고 진행 중이다. merge되지 않았고 main에 없다. 이 branch는 ACTIVE_TASKS에 그 항목을 더하지 않는다(그 branch가 더한다). <!-- P1-003E merge 뒤 갱신 -->
- P1 task는 아니지만 P1 동안 main에 들어간 운영 task: OPS-001–003(DONE). **OPS-006 DONE**(#31, `a444915`: 그 main run 50982410803은 cancelled, 다음 main commit `7534096`의 run 성공. 3차 `bf0eb0d` 리뷰 둘 다 PASS, 승인은 지시 9의 1절). **OPS-004 DONE**(#27 `7f1d88d`·#33 `d4c4699`: PR #31 본문의 "OPS-004는 이 PR이 main에 들어가야 DONE이 된다"를 채웠다). OPS-007(#36 main `5ad04ab`. ACTIVE_TASKS에 항목이 없다. 후속 #37은 열림), OPS-005(PR 없음, `IN_PROGRESS`). #40은 test 하나의 수정이다(`dcb73fb`).

### P1-001C가 gate의 필수인가 (기록: 이제 main에 있다)
- P1 계획의 gate 항목 표(27–36행)는 P1-001C를 어느 항목에도 두지 않는다. 그러나 P1 계획의 task 표(59행)에 P1-001C가 있고 완료 기준은 "두 전송 방식이 같은 계약 테스트를 통과"다. 결정 D3(71행): "POL-004는 P1에 넣었다 … P2 이후로 미루려면 정책 변경 승인이 필요하다."
- `policies/POLICY_REGISTRY.yaml`의 POL-004: requirement "Worker outbound mTLS 스트림, LAN/VPN/원격; 인증된 WS fallback", first_phase P1. [WORKER 명세](../../docs/specifications/WORKER.md) 6행의 수용에는 "WSS 계약 동일성"이 있다. `context/ACTIVE_TASKS.yaml`의 P1-GATE는 `depends_on: ["P1-004C", "P1-001C"]`다.
- 판단은 "P1의 완료 조건"이었고, 2026-12-23에 PR #42가 승인과 함께 merge되어 이 물음은 닫혔다.

## 요구사항별 Acceptance Criteria 충족 여부

### P1 Exit Criteria (소유자 지시 19 §7)
판정은 main `b9f7638` 기준의 제안이다. "다시"는 P1-003E가 바꾸는 길(원본 PC의 변경 감지와 안정화, 새 RPC `WorkerConfig.AwaitConfig`: ADR-034 결정 1–5)에 닿아 **P1-003E merge 뒤 main의 끝에서 다시 실행해야 하는 것**이다. "회귀"는 그 길에 닿지 않아(ADR-034 결정 6이 바꾸지 않는다고 적은 것) main 끝의 CI와 (라)로 회귀만 확인하는 것이다.

| # | Exit Criterion | 지금의 판정 (제안) | 증거 (파일, test, run) | P1-003E merge 뒤 |
|---|---|---|---|---|
| 1 | Worker Enrollment | 충족 | P1-001A([증거](../evidence/P1-001A/README.md)): 등록 code·CSR 발급 test. gate smoke(실행 2–6), 두 Mac 실행 1·2의 a. CI run 51092177890 | 회귀 |
| 2 | mTLS 및 인증서 자동 갱신 | 충족 (한계: 7일을 실제 시계로 넘긴 갱신 없음) | P1-001D([증거](../evidence/P1-001D/README.md)): `TestWorkerRenewsAndFollowsTheGateway`, `TestRenewal`, ADR-031. P1-001C의 WSS TLS·인증 test(`TestWSSUpgrade`, `TestConfigCallsAreAuthenticated`) | 다시(일부): 새 RPC가 같은 mTLS 인증서로 인증하는지, 인증서 하나에 기다리는 호출 하나인지(ADR-034 결정 4) |
| 3 | Heartbeat | 충족 | P1-001B: `TestWorkerConnectsThroughTheGateway`. gate smoke의 RTT 20쌍(실행 1·3·6), 두 Mac RTT(실행 1·2), WSS RTT 20쌍(P1-001C 두 Mac). 폐기 뒤 거부는 다음 heartbeat에서(15 s 주기) | 회귀 |
| 4 | gRPC 및 WSS Fallback | 충족 (P1-001C, main `b9f7638`) | [P1-001C 증거](../evidence/P1-001C/README.md): `TestTransportPolicy`, `TestBlockedHTTP2`, `TestForcedWSS`, 두 전송의 계약 test. [두 Mac WSS 실행](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md) 여섯 단계 PASS(`9833e11`의 binary) | **다시**: 기다리는 호출(`AwaitConfig`)이 gRPC와 WSS 두 전송 모두를 지난다(ADR-034 결정 3) |
| 5 | 재접속 Replay | 충족 | P1-001D: `TestUpdatesReplayOverTheStream`, `TestUpdatesReplayAfterTheAck`. 두 Mac 실행 2의 d(재접속 0.319 s 뒤 밀린 revision 적용) | 회귀 |
| 6 | Fencing | 충족 | P1-001D·P1-001C: `TestCrossTransportReplayAndFencing`(PostgreSQL, 전송을 넘는 fencing) | 회귀(ADR-034 결정 6: replay와 fencing은 바꾸지 않는다) |
| 7 | 설정 동기화 30초 이내 | **미충족** | 저장 → 다른 PC: 35.2–53.9 s, 잰 일곱 표본 모두 30 s 초과(아래 "동기화 성능 개선 전후 비교"). 게시 → 적용 1.8–17.4 s는 지시 19 §2에 따라 이 기준의 근거가 아니다 | **다시**(P1-003E가 고치는 대상) |
| 8 | Conflict 처리 | 충족 | P1-002: `TestPublishIsCompareAndSwap`, `TestConcurrentPublishHasOneWinner`. P1-003B: `TestTheSameLinesChangedOnTwoPCsConflict`, `TestAConflictIsResolved`. 두 Mac 실행 1·2의 b | **다시**: 게시 시점과 안정화 규칙의 간격이 바뀐다(ADR-034 결정 2) |
| 9 | Revision 및 Rollback | 충족 | P1-003C·P1-002C: `restore_test.go`, `rollback_integration_test.go`, ADR-017·ADR-030. 두 Mac 실행의 같은 revision hash | 일부 다시: "같은 논리 revision과 같은 내용"은 30초 측정과 함께 다시 본다. rollback 자체는 회귀 |
| 10 | Tenant Isolation | 충족 (P1 범위. AT-001·AT-019·AT-026은 PARTIAL) | P0-003의 RLS, P1-005B의 API 범위, P1-004C의 복원 격리 대조 | **다시**: 새 호출의 답("바뀌었다/아니다")이 scope에 대해 한 bit를 알린다. 그 Worker가 따르는 scope만 보는지 확인해야 한다(ADR-034 결정 4) |
| 11 | Secret Exclusion | 충족 | P1-002: `TestReceiveRefuses`, `TestGitleaksRefusesSecretsHoweverTheyAreDressed`. P1-003B: `TestFilesThatCannotBePublishedAreLeftOut`. `TestSurveyExcludesSecretNameBeforePublication`. 두 Mac 실행 2의 c | 다시(권고): 검사 자체는 그대로이나 게시를 부르는 길이 바뀐다(ADR-034 결정 1·2) |
| 12 | Offline Recovery | 충족 | P1-003B: `TestTheSameFileChangedInTwoPlacesIsMerged`, `TestAnAnswerThatDidNotArriveAndAnotherPCWentOn`. 두 Mac 실행 2의 d, P1-001C 두 Mac WSS 실행의 터널 단절 | **다시**: 알림이 끊기면 주기로 돌아가는 길(ADR-034 결정 4·5) |
| 13 | 감사 로그 및 무결성 | 충족 (AT-024 PARTIAL) | P1-004B: 감사 hash chain, `controlplane audit verify`·`export`, ADR-024 | 회귀 |
| 14 | Backup 및 Restore | 충족 (한계: RPO가 목표와 견줄 수 없다) | P1-004C: `TestBackupRestore`, run 50988316166의 `RPO upper bound 594.894639ms, RTO 5.942402897s` | 회귀 |
| 15 | Docker Compose 배포 | 충족 | P1-006: CI job `linux amd64 (compose)`(run 51092177890 성공), 두 Mac 실행의 `make dev-up` | 회귀 |
| 16 | 실제 두 PC 연동 테스트 | 충족 (macOS 두 대, SSH 터널) | [실행 1](../evidence/P1-GATE/two_mac_run_1/two_mac_run_1.md), [실행 2](../evidence/P1-GATE/two_mac_run_2/two_mac_run_2.md), [두 Mac WSS 실행](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md) | **다시**: 지시 19 §5의 열한 시나리오와 반복 측정 |
| 17 | 성능 및 메모리 측정 | **부분** | 아래 "실측 값". heartbeat RTT·RSS는 표본이 작고, PRD 20행 p95 둘과 27행 합산 idle 4 GB는 재지 않았다 | **다시**: 지시 19 §5의 횟수·최소·평균·P95·최대·30 s 초과 횟수·성공률·정합성·CPU·Memory |
| 18 | 필수 테스트 및 독립 리뷰 | 충족 (main `b9f7638`까지의 merge된 P1 task. P1-000–P1-003C는 독립 리뷰 없음) | 위 "전체 P1 Task 완료 현황"과 아래 "독립 리뷰 결과" | **다시**: P1-003E의 test와 두 독립 리뷰 |
| 19 | main CI 결과 | 충족 (`b9f7638`: run 51092177890 성공) | `gh run view 51092177890` | **다시**: P1-003E merge 뒤 main 끝 commit의 run |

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
| 8 | latency/memory 측정 | **미충족** (측정은 있다. PRD 22행 30초를 채우지 못한다) | 아래 "실측 값"과 "동기화 성능 개선 전후 비교". 출처는 smoke 출력 `smoke_run_1–6.txt`의 `P1_GATE_METRICS` 줄, 두 Mac 실행 기록의 "측정" 절 | heartbeat RTT의 두 PC 표본이 1–2쌍이고, RSS는 한 시점의 값(최대 아님)이며 PostgreSQL·화면은 들지 않았다. PRD 20행 p95 둘과 27행 합산 idle 4 GB와 견줄 수 있는 측정이 아니다. 22행은 소유자 지시 19 §2로 확정되었고 채우지 못한다 <!-- P1-003E merge 뒤 갱신 --> |

### P1에서 도입·진전된 정책의 수용시험
상태 값은 지금 `docs/TRACEABILITY.csv`와 `evals/CASES.json`의 값이다. 이 보고서는 둘의 상태를 바꾸지 않았다(`scripts/validate_bundle.py` 16행이 두 파일의 상태가 같기를 요구하고, `evals/`는 이 작업이 고치지 않는다). "제안"은 사람이 정한다.

| 정책 / AT (First phase) | 지금 상태 | 수용 기준 | 증명된 것 | 증명되지 않은 것 | 제안 |
|---|---|---|---|---|---|
| POL-002 / AT-002 (P1) | PARTIAL | 로컬 설치와 별도 Worker 연결, 설정 기반 배포 검증 | Compose 배포와 native Worker 둘(P1-006). hosted Linux의 job `linux amd64 (compose)`(run 51092177890). 두 Mac 실행은 `make dev-up`의 Compose stack에 다른 PC의 Worker를 붙였다 | Linux host 실기기의 배포, 운영 환경 | `remaining`의 "self-hosted CI와 실제 2대 검증 대기"는 낡았다: 고칠 것을 제안. PASSED 여부는 사람 |
| POL-004 / AT-004 (P1) | PARTIAL | NAT 뒤 연결 및 재연결; 인증서 폐기 후 접속 실패; 재접속 replay, 연결 중 인증서 갱신, gateway pin 전달(P1-001D); gRPC·WSS 공통 계약과 전송 전환 시 fencing(P1-001C) | 폐기 후 거부(P1-001A/B, 두 Mac e), 재연결(P1-001B, 두 Mac d), replay·갱신·pin 전달(P1-001D), WSS fallback과 두 전송의 계약·fencing(P1-001C, main `b9f7638`, 두 Mac WSS 실행) | 실제 NAT(터널만), HTTP/2를 막는 실제 중간 장비(relay로 흉내), 7일을 실제 시계로 넘긴 갱신, 실제 Keychain, Linux·Windows Worker 실행 | PARTIAL 유지. `evidence`에 P1-001D·P1-001C와 두 Mac 실행을 더하고 `remaining`에서 끝난 것을 빼는 것을 제안 |
| POL-008 / AT-008 (P1) | PARTIAL | 두 PC 양방향 변경 비교 및 충돌 표시, 동일 revision 확인 | P1-002·003A–D·004E의 test, 두 Mac 실행 b·c·d(양방향, 충돌, 같은 revision의 hash) | PRD 22행의 30초(지시 19 §2, P1-003E), 실제 Runtime 설정으로의 변환(P2 adapter), Linux·Windows | PARTIAL 유지. `remaining`에 30초(P1-003E)를 더하고 "실제 두 PC에서의 실행"은 macOS 두 대로 채워졌다고 갱신 제안 <!-- P1-003E merge 뒤 갱신 --> |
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
- gate 자체의 증거: [context/evidence/P1-GATE/](../evidence/P1-GATE/README.md)(smoke 실행 1–6, 두 Mac 실행 1·2), [decision7/](../evidence/P1-GATE/decision7/README.md)(ADR-029 결정 7의 (가)–(다)), 감사 도구 출력 [pr_audit_b9f7638.txt](../evidence/P1-GATE/pr_audit_b9f7638.txt).
- (라) gate 수용 기준의 main 끝 실행: **P1-003E merge 뒤 main의 끝 commit에서 한다(자리만).** main `b9f7638`에서 돌린 중간 실행이 있다(orchestrator의 실행). 그 출력은 orchestrator가 나중에 준다: 받으면 이 자리에 출처와 함께 적는다. 중간 실행은 (라)를 대신하지 않는다. <!-- P1-003E merge 뒤 갱신 -->

### 실측 값
표본이 작다. 최대값이 아닌 것은 그렇다고 적는다. 모두 main `b9f7638` 또는 그 전의 binary다(P1-003E 전).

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
- 두 Mac 실행에서는 RSS를 재지 않았다. PostgreSQL과 화면의 메모리는 어디서도 재지 않았다. CPU는 어디서도 재지 않았다.

## 실제 두 Mac 연동 결과
Mac 1(Control Plane과 Worker A, dev Compose)과 두 번째 Mac(Worker B). 연결은 SSH 역방향 터널로 두 번째 Mac의 loopback에 gateway를 붙인 것이다(실제 NAT·LAN이 아니다). 실행과 기록은 작성 쪽이 했다.

| 실행 | binary | 결과 | 기록 |
|---|---|---|---|
| 실행 1 (2026-12-22) | `625a465`(제품 코드는 main `37df047`과 같다: 기록 9행) | a–e PASS. 충돌 중 `config diff` 한 번 FAIL(상대 경로 `--state-dir`의 제품 결함 → P1-003D가 고침) | [two_mac_run_1.md](../evidence/P1-GATE/two_mac_run_1/two_mac_run_1.md) |
| 실행 2 (2026-12-22) | main `9bac5d1` | a–e PASS(등록·연결, 양방향 동기화와 충돌, 비밀 제외, offline 뒤 재수렴, 폐기) | [two_mac_run_2.md](../evidence/P1-GATE/two_mac_run_2/two_mac_run_2.md) |
| WSS 실행 (2026-12-22) | `9833e11`(P1-001C branch, 지금 main `b9f7638`에 든 내용의 앞 판) | 여섯 단계 PASS: `--transport wss`의 등록·연결·heartbeat, gRPC Worker와 WSS Worker 사이의 양방향 동기화, `auto`가 gRPC를 고름, h2를 막는 relay 뒤 약 2초 만에 WSS로, gateway 재시작·터널 단절 뒤 WSS로 다시 붙음, 폐기 뒤 거부와 exit 1 | [two_mac_wss_run.md](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md) |
| 지시 19 §5의 열한 시나리오와 반복 측정 | P1-003E merge 뒤 main | 하지 않았다 | <!-- P1-003E merge 뒤 갱신 --> |

- 모든 실행에서 편집 → 상대 PC는 30 s를 넘었다(아래 절).
- 하지 않은 것: 실제 NAT·방화벽, 실제 Keychain, 브라우저(curl만), 장시간 실행. 실행 2에서 `config resolve --theirs`, 충돌 없는 쪽의 diff, REST 409, `config.rejected` 감사.

## 동기화 성능 개선 전후 비교
**요구사항(소유자 지시 19 §2, 2026-12-23):** 시작은 사용자가 원본 PC에서 동기화 대상 파일의 수정과 저장을 마친 때, 끝은 다른 온라인 PC의 Worker가 그 파일을 실제 대상 경로에 적용을 마친 때. 그 구간이 30초 이내(필수), 수동 게시 없이, 정상적으로 연결된 온라인 Worker 기준, 같은 논리 revision과 같은 내용. 지시의 원문: "서버에 게시된 시점을 동기화 시작 시점으로 변경하여 요구사항을 충족한 것으로 처리하지 마라." 5–10초는 권장 목표다.

**판정 (main `b9f7638`): 요구사항을 채우지 못한다.** 고치는 작업은 P1-003E(ADR-034, branch `agent/P1-003E-1`, 진행 중, merge 안 됨)다. latency gate의 판정은 열어 둔다.

### 전 (main `b9f7638`과 그 전의 binary)
| 측정 | 값 | 출처 |
|---|---|---|
| 저장 → 상대 PC의 파일, 두 Mac | 35.6 s(실행 1), 37.2 s·53.9 s(실행 2), 38.6 s·38.6 s(WSS 실행) | 실행 1·2 기록, WSS 실행 기록 |
| 저장 → 관찰의 상한, 단일 host smoke | 35.2 s(실행 3), 47.4 s(실행 6) | `smoke_run_3.txt`, `smoke_run_6.txt` |
| 요약 | 일곱 표본, 최소 35.2 s, 최대 53.9 s, 두 Mac 다섯 표본의 평균 40.8 s, **30 s 초과 7/7**. P95는 표본이 작아 내지 않았다. 성공률(적용됨)은 7/7, 내용은 각 기록에서 hash로 확인 | 위 |
| 참고: 게시 → 적용 보고(서버 시각) | 1.8–17.4 s(두 Mac 1.81–15.99 s, smoke 5.53–17.37 s, WSS 12.6·16.1 s). **이 구간은 지시 19 §2의 기준이 아니다** | 위 "실측 값" |
| 까닭(설계) | Worker의 확인 주기 `DefaultInterval = 15 * time.Second`(`internal/worker/configsync/sync.go` 133행, 0.8–1.2배: 297–298행), 같은 변경을 두 번 본 뒤에 게시(516–520행), 다른 PC도 15 s마다 묻는다: 대기만으로 약 12–54 s | ADR-034 "지금의 지연" |

### 후 (P1-003E merge 뒤)
<!-- P1-003E merge 뒤 갱신 -->
| 측정 | 값 | 출처 |
|---|---|---|
| 측정 횟수, 최소, 평균, P95, 최대, 30 s 초과 횟수, 성공률, 정합성, CPU·Memory (지시 19 §5) | 아직 없다 | — |
| 방향, 전송(gRPC/WSS), 시계 오차 | 아직 없다 | — |

## 관련 PR 및 Merge Commit
PR과 main commit은 위 "전체 P1 Task 완료 현황" 표에 있다. 아래는 그것을 main의 내용으로 대어 본 ADR-029 결정 7의 점검이다.

### ADR-029 결정 7의 점검
확인한 명령과 출력은 [decision7/](../evidence/P1-GATE/decision7/)에 있다. PR의 "Merged" 표시가 아니라 main의 내용(blob, patch-id, 3-way merge, 더한 줄)으로 대었다. 작성 쪽의 실행이다(독립 검증 아님). decision7의 출력은 main `30e43af` 때의 것이고, P1-001C(`b9f7638`)는 위 표의 2026-12-23 확인이다.

| | 요구 | 지금 (2026-12-23, main `b9f7638`) | 판정 |
|---|---|---|---|
| (가) | 필수 task마다 `DONE`, `delivery`의 `merged`·`main_verified`가 근거와 함께 `YES` | ACTIVE_TASKS의 P1 필수 task 모두 충족: P1-002C·P1-006·P1-004C·P1-004B(2026-12-23), P1-001C(PR #42, main `b9f7638`, 2026-12-23). ADR-029 전에 끝난 P1 task 아홉에 `merged`·`main_verified`를 채웠다. **그러나 P1-003E(지시 19가 요구한 필수 작업)는 main에 없다** | ACTIVE_TASKS 기준 충족. P1 전체로는 미충족(P1-003E) <!-- P1-003E merge 뒤 갱신 --> |
| (나) | `scripts/pr-audit.py` exit 0, 또는 `NOT_VERIFIED`마다 따로 확인한 명령과 결과. 닫힌 PR은 기록 | 출력은 exit 1이고 문제는 셋이다([pr_audit_b9f7638.txt](../evidence/P1-GATE/pr_audit_b9f7638.txt)). #42는 `MERGED_INTO_MAIN`. #25는 `context/audits/CLOSED_UNMERGED.json`에 `replaced_by: 30`을 적어 `CLOSED_REPLACED by #30`이다. 남은 `NOT_VERIFIED` 셋은 아래 표대로 따로 확인했다. 도구에는 `NOT_VERIFIED`를 기록으로 닫는 꼴이 없어 exit 1이 남는다 | 충족(따로 확인한 기록으로) |
| (다) | revert commit과 그 뒤의 commit을 읽어 되돌린 것이 없다는 기록 | 도구가 나열한 revert commit은 없다. 필수 task 열아홉(merge commit 스물)마다 그 뒤 main의 commit을 나열하고, main 끝의 파일이 merge 전으로 돌아간 것이 없음과 더한 줄이 남아 있는 정도를 쟀다(main `30e43af` 때). 많이 바뀐 P1-002의 넷은 P1-003A가 `internal/configspec`으로 옮긴 것이다([later_commits.txt](../evidence/P1-GATE/decision7/later_commits.txt)). `b9f7638`이 그 뒤에 더해졌다: P1-003E merge 뒤 main의 끝에서 다시 잰다 | 충족(`30e43af`까지. 글자 대조의 한계는 decision7 README) <!-- P1-003E merge 뒤 갱신 --> |
| (라) | gate 수용 기준을 main의 끝 commit에서 실행한 결과와 그 run | P1-003E merge 뒤 main의 끝에서 채운다(orchestrator). `b9f7638`의 중간 실행이 있다: 출력은 나중에 받는다 | 자리만 <!-- P1-003E merge 뒤 갱신 --> |

### (나) NOT_VERIFIED와 닫힌 PR을 따로 확인한 것
| PR | 도구 | 확인한 것 | 판정 |
|---|---|---|---|
| #24 P1-004E (base `agent/P1-004D-1`) | `NOT_VERIFIED` | #29가 main `dfdb573`에 넣었다. PR diff(`69f3aa2..64a2137`)와 main commit의 `git patch-id --stable`이 같다(`2f2aa87c6c06`). 41 파일 모두 blob이 같다 | 그대로 main에 있다 |
| #26 P1-006 (base `agent/P1-004B-1`) | `NOT_VERIFIED` | head `4791f49`는 리뷰받은 끝 `f418d8e`의 조상이고, 그것을 옮긴 #34가 main `5d13406`(`MERGED_INTO_MAIN`)이다. 18 파일: 같은 blob 7, main과의 3-way merge 3, 그 branch의 뒤 commit 3, 손으로 푼 충돌 5. 손으로 푼 `ci.yml`에서 `XDG_CACHE_HOME` 줄 하나가 없다: 그 줄이 있던 self-hosted runner의 단계가 main에서 이미 없어졌고 ADR-025 115행이 그것을 적었다 | 잃은 것 없음. 다른 길로 main에 있다 |
| #32 P1-002C (base main) | `NOT_VERIFIED`: merge commit이 head가 바꾼 것과 정확히 같지 않다 | PR diff와 main commit의 patch-id가 같다(`201cf00fc58c`). 23 파일 가운데 다른 둘(`context/ACTIVE_TASKS.yaml`, `context/HANDOFF.md`)은 23초 먼저 들어간 #31의 변경과 합쳐졌다: `git merge-file`의 결과가 `7534096`과 byte까지 같다 | 잃은 것 없음. main의 다른 변경과 합쳐졌다 |
| #25 P1-004B (닫힘) | `CLOSED_UNRESOLVED` → `CLOSED_REPLACED by #30` | P1-004B 부분은 #30(main `5e8a496`), P1-006 부분은 #34. 37 파일: 같은 blob 27, 3-way 1, `9c3226d`(ADR-024 결정 35)만큼 다른 것 2, 뒤 commit 2, 손으로 푼 충돌 5(code·위협 모델의 더한 줄은 모두 있다) | 기록함(이 파일은 감사 도구의 입력이다: 독립 리뷰 대상) |

## 독립 리뷰 결과
- **PR #21부터(P1-004A 이후)**: 두 독립 reviewer(Codex CLI, 작성자의 문맥을 받지 않은 새 문맥의 Claude Code)가 diff·명세·ADR만 보고 판정했고, merge한 head 또는 내용이 같은 commit에서 둘 다 high·medium 없음이었다. task마다의 round와 판정은 위 표와 각 PR 본문, ACTIVE_TASKS의 `delivery.review`에 있다. P1-001C는 `5f52ad9`에서 둘 다 PASS(Codex low 2: 재현에서 끊김 줄이 "닫은 뒤"가 아니라 "닫는 동안 또는 직후"다 / 세 번 돌렸다는 출력이 한 번치만 저장됨. Claude 관찰 둘). 그 low는 고치지 않았다(PR #42 본문 "남은 low").
- **gate 준비 PR**: #39·#41·#44는 두 reviewer PASS 뒤 merge했다.
- **P1-000부터 P1-003C까지(PR #8–#17)**: 같은 세션의 reviewer agent만 읽었다. **독립 리뷰가 아니다.** 사람이 merge하고 ADR을 승인했다. 그 뒤의 task들이 그 code를 고치고 독립 리뷰를 받은 범위(예: P1-002B·P1-002C의 rollback)가 있으나 원래 PR의 독립 리뷰를 대신하지 않는다.
- **이 보고서**: 아직 독립 리뷰를 받지 않았다(이 branch는 push하지 않았다). gate 보고서도 다른 변경과 같은 두 reviewer를 받는다.
- **P1-003E**: 리뷰 전이다. <!-- P1-003E merge 뒤 갱신 -->

## 알려진 제한사항
증거 README들의 "미검증"을 모았다.
- **동기화 시간**: main `b9f7638`은 PRD 22행의 30초(지시 19 §2)를 채우지 못한다. P1-003E 전이다.
- **망**: 실제 NAT·LAN·방화벽, HTTP/2를 막는 실제 중간 장비(P1-001C는 loopback relay로 흉내 냈다). 두 Mac은 SSH 터널이다.
- **기기와 OS**: Linux 실기기, Windows 실행, 실제 Keychain·Secret Service(두 Mac 실행은 file key store), 실제 홈 directory(Worker 전용 directory만 쓴다: D15).
- **시간**: 장시간 실행(두 Mac 실행 2의 A는 약 7분 돌았다), 7일을 실제 시계로 넘긴 인증서 갱신(15·30초 수명과 시계 주입으로만), 부하 아래의 장기 안정성.
- **크기**: 큰 revision과 많은 파일(fixture는 파일 셋 이하, 복구 훈련은 tenant 3·revision 3), 많은 Worker(최대 둘).
- **목표 측정**: PRD 20행의 제어 API p95 500 ms와 이벤트 반영 p95 2 s, 27행의 합산 idle 메모리. heartbeat RTT의 두 PC 표본은 1–2쌍(WSS는 20쌍)이다. 시계 동기(NTP)는 확인하지 않았다(SSH 왕복으로 차이를 쟀다). CPU는 재지 않았다.
- **복구**: RPO는 목표와 견줄 수 없는 훈련 간격이다. tenant별 내보내기·복원, 오프사이트 사본, 장비 확보를 포함한 RTO는 없다(AT-025·AT-026).
- **화면**: 두 Mac 실행은 브라우저를 쓰지 않았다(curl). 브라우저 test는 Chromium 하나다(AT-023).
- **두 Mac 실행 2에서 하지 않은 것**: `config resolve --theirs`, 충돌 없는 쪽의 diff, link를 거친 작업 directory의 상대 경로, Control Plane의 상대 `--config-dir`, REST 409, `config.rejected` 감사, `/settings/sync` 화면.
- **재현성**: smoke 실행 1의 test는 어느 commit에도 없다. 수정 뒤 제품 주기의 긴 smoke는 두 번째 Mac에서 한 번(실행 6)이다.
- **검증의 독립성**: 실행과 측정은 모두 작성 쪽이 했다. P1-000–P1-003C는 독립 리뷰가 없었다. 수용시험은 모두 `verified_by: self`다.

## 잔여 위험 및 후속 Backlog
- **P2 전에 닫아야 할 것(제안)**: P1-003E(필수, 지시 19), 그 뒤의 다시 보기와 (라). 그 밖의 "P2 전" 항목은 아래 "사람이 정할 것" 4의 표에 있다(증거 파일의 home 경로, OPS-007 self-hosted runner 등록, ADR-020 C1·C2·C5, ADR 상태 줄).
- **위험**: P1-003E가 변경 감지와 새 RPC를 더한다: 지시 19 §4가 지키라고 한 것(변경 유실 방지, 부분 저장 게시 방지, 충돌 감지, 비밀 제외, 원자 적용, rollback, offline·재접속, replay·fencing, mTLS)이 회귀할 수 있다. 그래서 Exit Criteria 표의 "다시"가 열이다.
- **Backlog**: 아래 "사람이 정할 것" 4의 표에서 "backlog"로 분류한 것. 지시 19 §7: "승인 전 추가 개선 제안은 P1 필수 수용 기준에 해당하지 않는 한 별도 Backlog로 유지한다."

## P2 진입 가능 여부
**판정 (제안): 지금은 아니다.** P1에서 P2로 가는 것은 사람의 승인이다. 소유자 지시 19 §8이 조건부 승인을 적었고, 그 조건은 지금 모두 채워지지 않았다(P1-003E가 열려 있다). 아래는 그 조건과, 정책 문서가 Phase 전환의 승인에 대해 말하는 것이다. **조건부 승인이 이 저장소의 정책에서 인정되는지는 이 보고서가 정하지 않는다.**

### 조건부 승인의 네 조건 (소유자 지시 19 §8)
원문: "P1의 모든 필수 Exit Criteria가 충족되고 / 필수 독립 리뷰 및 테스트가 통과하며 / 최신 main의 정상 동작이 확인되고 / 동기화 30초 요구사항이 검증된 경우에 한하여 / P1 완료 및 P2 진입을 승인한다."

| 조건 | 무엇이 보일 것인가 (증거) | 지금 |
|---|---|---|
| 모든 필수 Exit Criteria 충족 | 위 Exit Criteria 표의 열아홉 행이 모두 "충족"이고, "다시" 행은 P1-003E merge 뒤 main 끝에서 다시 실행한 결과가 붙은 것 | 아니다: #7 미충족, #17 부분, "다시" 열 행이 남았다 |
| 필수 독립 리뷰 및 테스트 통과 | P1-003E PR의 두 독립 리뷰(high·medium 없음)와 test, 이 gate 보고서의 리뷰, 필수 task의 `delivery.review`·`tested` | 아니다: P1-003E 리뷰 전, 이 보고서 리뷰 전 |
| 최신 main의 정상 동작 확인 | (라): P1-003E merge 뒤 main 끝 commit에서 gate 수용 기준을 돌린 결과와 그 commit의 CI run 성공 | 아니다: (라)는 자리만(`b9f7638`의 CI는 성공) |
| 동기화 30초 요구사항 검증 | 지시 19 §5의 두 Mac 반복 측정: 저장 → 다른 PC 적용, 횟수·최소·평균·P95·최대·30 s 초과 횟수·성공률·정합성·CPU·Memory, 양방향, gRPC·WSS, 시계 오차 | 아니다: `b9f7638`에서 일곱 표본 모두 30 s 초과 |

### 정책 문서가 Phase 전환의 승인에 대해 말하는 것 (찾은 문장 그대로)
| 파일:행 | 문장 |
|---|---|
| `AGENTS.md`:8 | "다음 Phase 진입은 사람 gate 승인." |
| `AGENTS.md`:20 | "정책 변경과 Phase 전환은 사람 승인이다." |
| `AGENTS.md`:19 | "Phase gate에 들어가기 전에 그 Phase의 필수 task가 모두 main에 실제로 반영되었는지 검증한다" |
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

**이 문장들이 요구하는 것**: Phase 전환은 사람의 승인이다(AGENTS.md 8·20행, ADR-018 38행). gate가 채워지지 않으면 다음 단계를 시작하지 않는다(헌법 147행, POL-029). P2로 자동 진입하지 않는다(P1 prompt 12행). gate 보고서에는 필수 task의 main 반영과 main 끝의 실행이 있어야 한다(ADR-029 68·71행). gate에는 "operator review"가 든다(ROADMAP 명세 2행).

**순서에 대해 말하는 것**: ADR-018 22행은 "보고하고 … 승인을 받는다", MASTER_PROMPT 7행은 "사람에게 보고하고 다음 단계는 승인 후 수행한다"고 적는다: 보고가 있고 승인이 있다는 순서다. P0 gate는 그 순서였다(PROJECT_STATUS 12–13행: 보고서 제출 → "P0 gate 승인 (사용자)").

**말하지 않는 것**: 어느 문서도 보고서보다 먼저 준 조건부 승인을 명시적으로 인정하거나 금지하지 않는다. 조건이 채워졌는지를 누가 확인하는지도 적지 않는다(AGENTS.md 20행은 "자기 변경의 승인"을 금지한다: 작성 쪽이 조건 충족을 스스로 판정하는 것이 여기에 닿는지는 문서가 말하지 않는다). 지시 19 §8 자체가 두 경우를 나눠 두었다: "프로젝트 정책상 사전 조건부 승인이 인정되는 경우 동일한 승인을 다시 요청하지 않고 P2로 진행한다." / "최종 Gate 보고서 작성 이후 별도의 사람 승인이 반드시 필요한 경우에는 보고서와 승인 대상만 한 번에 정리하여 요청한다." **어느 쪽인지는 소유자가 정한다.**

### Development Transition과의 관계
- P1 gate의 승인은 P2 진입의 사람 승인이다(AGENTS.md, POL-029). **P2로 넘어가지 않았다**: P2 task는 없고 만들지 않았다.
- [Development Transition Gate](../../docs/DEVELOPMENT_TRANSITION.md)의 조건 열 개(TG-01–TG-10)는 P3가 끝날 때 검증하는 것이다(그 문서 3행: "조건 열 개 모두 NOT_RUN. P3가 끝날 때 검증한다"). P1 gate는 그것을 판정하지 않는다.

## 사람이 정할 것

### 1. PRD 22행의 30초 (정해졌다: 소유자 지시 19 §2)
[PRD](../../docs/PRD.md) 22행: "설정 변경 이벤트 30초 이내 온라인 Worker 수렴(충돌 제외). 동일 논리 revision 100%."

- **정해진 것(2026-12-23)**: 시작은 원본 PC의 저장, 끝은 다른 온라인 PC의 적용이다. 게시를 시작으로 바꾸지 않는다. 30초를 완화하지 않는다. 이 초안이 2026-12-22에 낸 권고 A(게시 기준으로 명세를 분명히 한다)는 **지웠다**: 지시 19 §2가 그것을 금지했다.
- **지금의 사실**: main `b9f7638`은 채우지 못한다(위 "동기화 성능 개선 전후 비교"). P1-003E가 고친다.
- **남은 결정**: 없다(이 항목은 P1-003E merge 뒤의 측정으로 닫힌다). PRD 22행의 글을 지시 19 §2의 정의로 고칠지는 P1-003E가 다룬다(ADR-034 "요구사항"). <!-- P1-003E merge 뒤 갱신 -->

### 2. Linux·Windows Worker의 실제 기기 smoke가 없는 것을 받아들이는가 (D2)
- D2(2026-12-19)의 답은 "두 번째 PC는 macOS. Linux Worker의 실제 기기 smoke는 없다"였다.
- 있는 것: hosted Linux amd64 runner에서 Worker 둘을 띄우는 gatesmoke와 Compose smoke(run 51092177890), e2e의 Linux binary. 없는 것: Linux 실기기, Windows의 실행(P1-001C에서 `GOOS=windows` build·vet만, ADR-013 한계 16: Windows Worker는 고려하지 않았다).
- 선택지: (가) 받아들이고 한계로 적는다, (나) Linux 실기기 smoke를 gate 조건으로 더한다(장비가 없다), (다) 다음 gate에서 다시 본다.
- **권고: (가)**, 그리고 Linux 실기기는 장비가 생기면 하는 backlog로 둔다. 근거: D2에서 이미 답을 받았고, AT-028의 "Linux smoke"는 CI의 실행으로 일부 채워졌다. Windows는 P1의 정책(AT-028: macOS/Linux)이 요구하지 않는다.

### 3. P1-001C를 gate 전에 넣는가 (닫힘)
소유자가 PR #42를 승인했고("42 승인. merge 진행해줘.", 지시 19 §1) main `b9f7638`에 들어갔다. 이 초안의 권고 (가)대로다.

### 4. 후속 제안의 분류 (P2 전에 / backlog)
| 항목 | 근거 | 제안 |
|---|---|---|
| P1-003E(저장 → 다른 PC 30초) | 소유자 지시 19 §2·§3·§6, ADR-034 | **P2 전(필수)**. 진행 중 |
| P1-004B의 `status` | ADR-029 결정 7(가). 2026-12-23에 #30의 승인 글을 옮겨 적고 `DONE`으로 고쳤다 | 했다. 해석의 확인은 사람이 정할 것 5-1 |
| main의 증거 파일에 남은 home 절대 경로: `context/evidence/` 아래 22개 파일(P1-001D 7, P1-004C 7, P1-002C 3, P1-004E 2, P1-002·P1-002B·P1-004A 1씩) | 공개 저장소. P1-001C는 자기 증거를 가렸다 | **P2 전**: 문서만 고친다. 이력에는 남는다(force push 금지) |
| OPS-007의 self-hosted runner 등록 둘(지울지, 위험을 받아들일지) | PR #37 설명 "주인의 결정이 필요한 것". 리뷰의 H1이 이 결정 없이 닫히지 않는다 | **P2 전**(보안 경계, 사람 결정) |
| ADR-020 C1(셋째 provider: Gemini CLI / Antigravity CLI), C2(Orchestrator가 provider를 실행하는 길), C5(main의 보호 규칙) | ADR-020 "확인이 필요한 것". P2가 provider 실행을 검증한다. 지시 19 §9는 ADR-005에 따라 셋째를 Antigravity CLI로 적었다 | **P2 전**(P2 계획에 필요). C1은 지시 19 §9가 답한 것으로 읽을 수 있다: 소유자가 확인 |
| ADR-020 C3, C4, C6, C8 | 같음 | backlog(P3·P4 전) |
| ADR의 상태 줄 가운데 승인 기록을 찾지 못한 것 | 사람이 정할 것 5-5 | P2 전(소유자가 정한 뒤 문서만) |
| P1-003D의 열린 low L6·L8 | 진단 문구. 거절은 맞다(P1-003D 증거 29행) | backlog |
| 도는 Worker의 설정 follower(`configsync.New`)가 상대 경로 guard를 지나지 않음(`run --state-dir`, link를 거친 작업 directory의 `..`) | P1-003D 증거 251행, main의 알려진 한계 | backlog |
| `gitexec.OK`가 git의 exit 128을 "없다"로 돌려줌 | HANDOFF, P1-003D 증거 266행 | backlog |
| dev Compose(`make dev-up`)에 `--gateway-wss`를 켤 길이 없음 | [두 Mac WSS 실행 기록](../evidence/P1-001C/two_mac_wss/two_mac_wss_run.md) 관찰. P1-001C는 main에 들어갔다 | backlog |
| P1-001C의 남은 low 둘(Codex, `5f52ad9`)과 관찰 둘 | PR #42 본문 "남은 low" | backlog |
| P1-004I(복구 절차와 훈련의 충실도), P1-004J(backup inventory와 검사의 강화) | 지시 9가 승인 범위에서 뺐다 | backlog(실제 운영 data를 두기 전) |
| P1-006A–D(Compose reader의 정밀도, suite 변형, Docker Desktop `/host_mnt`, Docker 정리), P1-006E(Linux CI의 Compose smoke) | ACTIVE_TASKS 제안 | backlog. P1-006E는 지금의 job `linux amd64 (compose)`와 겹치는지 먼저 본다 |
| P1-004F–H(등록 자격 증명, CLI 출력, 설정 저장소 복구 runbook) | ACTIVE_TASKS 제안 | backlog |
| OPS-005(쌓은 PR의 재발 방지) | 9차 리뷰 둘 다 FAIL, PR 없음 | backlog |
| 이미 push된 commit의 author e-mail에 local 계정·host 이름 | P1-003D 증거 6행(branch의 commit 다섯, squash라 main에 없다). main의 첫 commit `21cb083`에도 noreply가 아닌 주소가 하나 있다(`git log origin/main --format=%ae`) | 받아들인다(force push 금지). 기록만 |

### 5. 그 밖에 사람의 결정이 필요한 것
1. **P1-004B(#30)의 명시 승인: 기록함. 해석이 맞는지 소유자가 gate에서 확인한다.** 소유자의 글(2026-12-22T01:56:19Z, 세션): "아니 승인대기라고 해서 30을 승인 했더니 32가 컨플릭이 발생했어~! 뭐가 문제지?" #30은 그 1분 앞(01:55:02Z)에 소유자가 GitHub에서 직접 merge했다(agent가 merge하지 않았다). 이 글을 PR #30 본문의 "승인이 필요한 결정"에 대한 명시 승인으로 읽어 [2026-12-23_OWNER_APPROVALS_30_38.md](../audits/2026-12-23_OWNER_APPROVALS_30_38.md)에 옮겨 적고 P1-004B를 `DONE`으로 고쳤다. 해석이 틀리면 소유자가 바로잡는다. 그 전의 기록(2026-12-23 오전): 저장소 기록에서 찾지 못했다(2026-12-23에 찾은 곳: `context/audits/`의 소유자 지시 파일, PR #30의 본문, PR #30의 comment 0개). `2026-12-22_OWNER_INSTRUCTION_9.md`는 #30을 5절 "#30 Merge 및 main 반영 확인"으로만 든다. (이 문장들은 그 파일을 쓰기 전의 것이다.)
2. **PRD 27행의 메모리 목표**(Mac mini M4 16 GB에서 Control Plane/DB/Web 합산 idle 4 GB 이하). 이 측정은 없다(위 표: process 하나의 한 시점 RSS, DB 없음). Exit Criterion 17("성능 및 메모리")이 이것까지 뜻하는지 정해 주어야 한다. 권고: 지시 19 §5의 CPU·Memory 측정 때 Compose stack의 합산 idle도 잰다(같은 실행이라 비용이 작다).
3. **두 번째 Mac에서의 Control Plane RSS 157.0·88.6 MiB**(실행 5·6). 첫 Mac의 3–6배다. 결함인지 보지 않았다. 조사할지 정해 주어야 한다. 권고: backlog(목표 4 GB에 비해 작다).
4. **"실제 두 PC"의 연결 방식.** 모든 두 Mac 실행이 SSH 역방향 터널로 두 번째 Mac의 loopback에 gateway를 붙였다. Worker의 outbound mTLS가 실제 LAN·NAT를 지나는 것은 보지 않았다. 이것으로 AT-004의 "NAT 뒤 연결"을 갈음할지 정해 주어야 한다. 권고: 갈음하지 않는다(AT-004는 PARTIAL 유지).
5. **ADR의 상태 줄.** 2026-12-23에 소유자의 승인 글이 저장소에 있는 것만 고쳤다(아래 "기록끼리 어긋나는 것"). **남긴 것**: ADR-009(근거는 PROJECT_STATUS 2026-12-19 "P1-000 DONE, ADR-009 승인": agent가 쓴 줄이고 소유자의 글이 아니다), ADR-021(근거는 P1-004D `delivery.approval`의 GitHub merged_by: agent도 같은 계정을 쓰고 소유자의 글은 찾지 못했다), ADR-024(근거는 #30의 "30을 승인 했더니": 승인으로 읽은 것이 작성 쪽의 해석이고 위 5-1이 확인을 기다린다), ADR-023("제안, 독립 검토 대기". P1-004E의 승인은 agent의 해석이다), ADR-018 결정 4–6("제안 (승인 필요)"). ADR-032는 main에 없다(PR #37). 선택지: (가) 소유자가 각각을 확인하고 상태 줄을 고친다, (나) 그대로 두고 승인의 근거를 각 task의 `delivery.approval`로만 둔다. 권고: (가).
6. **OPS-004·OPS-006을 DONE으로 적은 것.** OPS-004의 독립 리뷰는 #27에서 열한 round 모두 통과하지 못했고, 11차의 medium을 OPS-006(#31)이 고쳐 두 reviewer가 `bf0eb0d`에서 PASS했다. #31의 본문이 "OPS-004는 이 PR이 main에 들어가야 DONE이 된다"고 적었고 그 조건대로 `DONE`으로 적었다. 이 읽기가 맞는지 확인해 주어야 한다.
7. **조건부 승인(지시 19 §8)이 정책에서 인정되는가.** 위 "P2 진입 가능 여부"의 인용대로 문서는 이것을 정하지 않는다. 소유자가 정한다.

## gate 전에 남은 일 (작성 쪽이 할 수 있는 것)
1. P1-003E: merge 뒤 이 보고서에서 "P1-003E merge 뒤 갱신" HTML 주석이 달린 자리를 고친다: 전후 비교의 "후", Exit Criteria의 "다시" 열 행, (가)·(다)·(라), 판정 요약. <!-- P1-003E merge 뒤 갱신 -->
2. ADR-029 결정 7 (라): P1-003E merge 뒤 main 끝 commit에서 실행과 CI. `b9f7638`의 중간 실행 출력을 받으면 출처와 함께 적는다. <!-- P1-003E merge 뒤 갱신 -->
3. 사람이 정할 것 2·4·5의 답을 받아 이 보고서와 `docs/TRACEABILITY.csv`·`evals/CASES.json`(사람이 고른 것만)을 고친다.
4. 이 보고서의 두 독립 리뷰.

## 기록끼리 어긋나는 것
2026-12-23에 고친 것:
- ACTIVE_TASKS의 P1-002C·P1-006·P1-004C·OPS-006·OPS-004·P1-004B·P1-001C의 `status`와 `delivery`, ADR-029 전 P1 task 아홉의 `merged`·`main_verified`, `CLOSED_UNMERGED.json`의 #25. HANDOFF와 PROJECT_STATUS의 옛 줄은 지우지 않고 그 절 맨 위(PROJECT_STATUS는 끝)에 지금의 사실을 더했다.
- ADR 상태 줄(승인 글이 저장소에 있는 것만): ADR-025·ADR-026·ADR-030(소유자 지시 9의 3·4·2절), ADR-031("38 승인. merge 진행해줘.", PR #38 comment), ADR-033("42 승인. merge 진행해줘.", PR #42 comment, 지시 19 §1). 옛 상태는 각 줄에 남겼다.
- P1-003C의 `acceptance_result`: "ADR-017은 제안 상태"는 merge 전의 문장이라고 덧붙이고 그 뒤의 승인 기록을 가리켰다.

고치지 않은 것:
- `context/ACTIVE_TASKS.yaml`: OPS-007 항목이 없다. P1-003E 항목이 없다(그 branch가 더한다). P1-001B의 `pull_request`는 #12만 적는다(#13도 이 task의 것이다: `delivery.merged`에 적었다).
- `docs/TRACEABILITY.csv`: P1 행은 main과 맞다(상태 열 하나뿐이고 evidence·PR 열이 없다. POL-004 행의 수용 문장은 #42가 이미 고쳤다). 상태는 `evals/CASES.json`과 같아야 하고(`scripts/validate_bundle.py` 16행) 바꿀 근거도 없다.
- 이 작업이 고치지 않는 파일에서 낡은 것: `evals/CASES.json`의 AT-002 `remaining`("self-hosted CI … 대기"), AT-028 `remaining`("CI의 Linux amd64 실행 확인"), AT-004 `remaining`(P1-001D·P1-001C가 끝난 것), AT-008 `remaining`(두 PC 실행이 macOS로 채워진 것, 30초가 지시 19로 정해진 것). `prompts/phases/P2.md` 2행 "이전 phase gate 기록 확인(없음: P0)": P2의 앞 gate는 P1이다(`prompts/phases/P1.md` 2행도 같은 괄호를 쓰는데 P0 gate 보고서 `context/gates/P0_GATE.md`가 있다).
- `context/evidence/P1-GATE/README.md` 42행의 RSS 범위는 "(실행 1–3)"이라 적혀 있어 틀리지는 않지만, 실행 4–6(Control Plane 29.7, 157.0, 88.6 MiB)을 요약하지 않는다.
- 소유자 지시 6(`context/audits/2026-12-22_OWNER_INSTRUCTION_6.md`)은 PR #37 설명이 근거로 들지만 main의 `context/audits/`에 없다. 소유자 지시 19도 아직 main에 없다(P1-003E의 PR로 들어온다).
- 지시 19 §3은 "게시 이후 적용 5.4~16초"를 인용한다: 두 Mac 실행 2의 값(5.37–15.99 s)이다. 실행 1(1.81–8.02 s)과 smoke(5.53–17.37 s), WSS(12.6·16.1 s)를 합치면 1.8–17.4 s다.

## 비용
AI API 0. GitHub Actions는 public 저장소의 Standard hosted runner라 무료라고 ADR-032가 적었다(ADR-032는 PR #37에 있고 main에 없다). P1 전체의 합계는 집계하지 않았다. ROADMAP의 P1 추정(3–4주)은 고치지 않았다.

## 사용자 결정
- 2026-12-23 소유자 지시 19: PR #42·ADR-033의 명시 승인(§1, merge 뒤에 온 글. merge 앞의 말은 "42 승인. merge 진행해줘."), PRD 22행 30초의 정의(§2), 동기화 개선의 구현·merge 승인(§6), P1 완료와 P2 진입의 **조건부** 승인(§8). 원문은 branch `agent/P1-003E-1`의 `context/audits/2026-12-23_OWNER_INSTRUCTION_19.md`.
- gate의 승인은 아직 없다. 조건부 승인의 조건은 채워지지 않았다(위 "P2 진입 가능 여부").
