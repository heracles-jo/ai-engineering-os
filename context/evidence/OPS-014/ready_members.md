# READY로 둔 항목 여덟의 줄마다의 대조 (OPS-014, 독립 리뷰 2차 뒤)

registry 규칙 3: 오늘 시작할 수 있다고 적힌 항목은 구절과 줄마다 오늘 할 수 있어야 하고, 읽는 것은 작업 tree나 원격의 ref에서 닿아야 한다. 1차 뒤의 대조는 항목을 통째로 보았다. 이 표는 줄마다 세 가지를 본 것이다(2026-12-24, 이 변경의 작업 tree와 `git fetch origin` 뒤의 원격 ref).

- **(가) 읽을 것**: 그 줄을 하는 데 읽어야 하는 것이 작업 tree나 원격의 ref에 있는가. PR의 본문과 GitHub의 PR 기록은 여기에 들지 않는다.
- **(나) 범위**: 그 줄이 고치는 곳이 그 항목의 task가 고쳐도 되는 곳인가(task OPS-010은 문서와 기록만 고치고 gate 파일과 검증 script를 건드리지 않는다. 승인된 ADR의 글은 그 항목의 approval_reason이 든 자리만).
- **(다) 주인과 main**: 다른 항목이 이미 가진 일이거나 main에서 이미 끝난 것은 아닌가.
- **결과**: `한다`(셋을 다 지난다), `끝남`(main에서 끝났거나 닫혔다: 다시 하지 않고 확인해 적는다), `다른 항목(…)`(그 항목의 일이다: 이 항목이 하지 않는다고 수용 기준에 적었다), `나눔(…)`(이 변경에서 그 항목으로 옮겼다), `묶음의 머리`(후보의 이름 줄: 그 아래 줄들이 일이다).

읽은 방법: 줄마다 후보 파일(`context/evidence/OPS-009/candidates/*.json`)의 대조(check)가 적은 자리를 지금의 tree에서 다시 열어 보았다. 줄 번호는 2026-12-24의 것이다. 이 표는 손으로 읽은 기록이고 검사가 아니다. 독립 리뷰 3차 뒤에 줄 넷의 글을 고쳤다(`A-L10`을 낸 보고서의 이름, `A-L11`과 `A-L12`, BL-156의 지금 상태를 읽는 법): 판정은 같다. 독립 리뷰 4차 뒤에 BL-156의 그 줄의 글을 다시 고쳤다(읽는 법을 갈음했다: 그 줄의 (가)에 GitHub의 PR 기록이 든다는 것을 그대로 적었다). 독립 리뷰 5차 뒤에 그 줄을 한 번 더 고쳤고, 이번에는 판정이 바뀌었다: 4차 뒤의 줄은 위 (가)의 정의("GitHub의 PR 기록은 여기에 들지 않는다")에 들지 않는 것을 읽는다고 적으면서 결과를 `한다`("셋을 다 지난다")로 두었다(독립 리뷰 5차의 Codex CLI M12, 새 문맥의 Claude reviewer R5-L4: 한 문서의 두 곳이 어긋났다). 그 줄의 두 몫 가운데 미병합·승인 대기 PR의 지금 상태를 BL-270으로 옮겼고(`나눔`), 남은 몫(한 번 재는 시간)만 `한다`다. 위의 정의 둘은 고치지 않았다: 그 정의를 넓혀 GitHub의 PR 기록을 들일지는 BL-270이 소유자에게 묻는다. 줄만이 아니라 구절, 옮겨 실은 글, 대안, 순서의 문장까지 대어 본 것은 [obligations.md](obligations.md)다.

## BL-010 — READY, `no`, task OPS-010

evals/CASES.json의 remaining이 끝난 일을 남은 것으로 적는다 (AT-001, 002, 004, 008, 026, 028)

| 줄 | (가) 읽을 것 | (나) 범위 | (다) 주인과 main | 결과 |
|---|---|---|---|---|
| `cases-records-stale` — evals/CASES.json의 P0 정책 수용시험 기록이 main의 증거보다 뒤처져 있다 (AT-001, AT-026, AT-028) | — | — | — | 묶음의 머리 |
| `cases-records-stale / AT-001` — remaining '설치와 UI 경로' | tree: evals/CASES.json의 AT-001의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 | 한다 |
| `cases-records-stale / AT-026` — remaining 'API 경로의 접근 테스트(DB 계층만 있다)' | tree: evals/CASES.json의 AT-026의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 | 한다 |
| `cases-records-stale / AT-028` — remaining '이 branch의 최신 commit에서 CI의 Linux amd64 실행 확인' | tree: evals/CASES.json의 AT-028의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 (AT-002·AT-028은 BL-091의 줄 둘과 같은 문장: 같은 task가 한 번 고친다) | 한다 |
| `doc-cases-json-stale-remaining` — evals/CASES.json의 AT-002·AT-004·AT-008·AT-028의 remaining이 끝난 일을 남은 것으로 적는다 | — | — | — | 묶음의 머리 |
| `doc-cases-json-stale-remaining / AT-002` — 'self-hosted CI … 대기'가 남아 있다 | tree: evals/CASES.json의 AT-002의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 (AT-002·AT-028은 BL-091의 줄 둘과 같은 문장: 같은 task가 한 번 고친다) | 한다 |
| `doc-cases-json-stale-remaining / AT-028` — 'CI의 Linux amd64 실행 확인'이 남아 있다 | tree: evals/CASES.json의 AT-028의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 (AT-002·AT-028은 BL-091의 줄 둘과 같은 문장: 같은 task가 한 번 고친다) | 한다 |
| `doc-cases-json-stale-remaining / AT-004` — P1-001D·P1-001C를 남은 것으로 적는다 | tree: evals/CASES.json의 AT-004의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 | 한다 |
| `doc-cases-json-stale-remaining / AT-008` — '실제 두 PC에서의 실행'을 남은 것으로 적는다 | tree: evals/CASES.json의 AT-008의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 | 한다 |
| `p1001d-at004-case-not-updated` — evals/CASES.json의 AT-004가 P1-001D를 아직 "남은 것"으로 적는다 | tree: evals/CASES.json의 AT-004의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 | 한다 |
| `p1001d-at004-case-not-updated / 민감한 곳` — evals/CASES.json은 validate_bundle이 읽는 자료다. 상태 값(PARTIAL)과 검사 script는 바꾸지 않는다 | — | — | — | 일이 아니다(판정 값과 검사 script를 바꾸지 않는다는 주의의 글) |
| `at008-remaining-stale` — evals/CASES.json의 AT-008 'remaining'이 실제 두 PC 실행 전의 문장이다 | tree: evals/CASES.json의 AT-008의 remaining. 끝난 일의 증거는 task 기록과 증거 directory에 있다 | 예: evals/CASES.json은 expected_files에 있다 | 아니다 | 한다 |

수: 줄 12개(이 변경이 옮기기 전) — 한다 9, 묶음의 머리 2, 일이 아니다 1.

## BL-027 — READY, `merge`, task OPS-010

P0·P1 초기 문서의 낡은 문장 (ADR 상태 줄, 결정 기록의 "미정", 계획의 "다음", 위협 모델의 낡은 문장과 겹친 번호, 없는 task P1-007)

| 줄 | (가) 읽을 것 | (나) 범위 | (다) 주인과 main | 결과 |
|---|---|---|---|---|
| `p0-doc-mismatches` — P0·P1 초기 문서의 낡은 문장 (상태 줄, 결정 기록, 계획의 '다음') | — | — | — | 묶음의 머리 |
| `p0-doc-mismatches / ACTIVE_TASKS decisions.D5_ca_key` — '미정'으로 남았다. 2026-12-19에 결정됐다(ADR-011) | tree: context/ACTIVE_TASKS.yaml의 decisions.D5("미정 (ADR-011)")와 docs/adr/ADR-011.md | 예: context/ | 아니다 | 한다 |
| `p0-doc-mismatches / ACTIVE_TASKS decisions.C3_linux_worker_key` — 'ADR-011에 기록 예정' | tree: 같은 파일의 decisions.C3("ADR-011에 기록 예정") | 예: context/ | 아니다 | 한다 |
| `p0-doc-mismatches / P1_PLAN '사용자 결정이 필요한 것'` — '남은 것은 D3이다', ADR-015 '(제안)' | tree: docs/P1_PLAN.md 65행("남은 것은 D3이다") | 예: docs/P1_PLAN.md를 expected_files에 더했다(2차 뒤) | 아니다 | 한다 |
| `p0-doc-mismatches / P1_PLAN '다음'` — P1-004D에서 멈췄다 | tree: docs/P1_PLAN.md의 "## 다음"(118행) | 예: 위와 같다 | 아니다 | 한다 |
| `p0-doc-mismatches / TASK_CATALOG 3행` — '상태는 모두 NOT_STARTED' | tree: docs/TASK_CATALOG.md 3행 | 예: expected_files에 있다. BL-156도 같은 문장을 든다(같은 task) | 아니다 | 한다 |
| `p0-doc-mismatches / api/CONTRACTS.md 189행` — 'P0 task에서 typed schema로 확장해야 한다' | tree: api/CONTRACTS.md 192행(줄의 이름은 189행) | 예: expected_files에 있다(공개 계약의 문서라 `merge`) | 아니다 | 한다 |
| `p0-doc-mismatches / P0_PLAN·ACTIVE_TASKS P0-002의 .node-version` — 예상 파일에 있지만 만들지 않았다 | tree: docs/P0_PLAN.md와 task P0-002의 expected_files. `.node-version`은 tree에 없다(그것이 이 줄의 내용이다) | 예: docs/P0_PLAN.md를 expected_files에 더했다(2차 뒤). task 기록은 context/ | 아니다 | 한다 |
| `p0-doc-mismatches / ROADMAP 기간 추정` — 'P0 후 실제 throughput으로 갱신'이 이루어지지 않았다 | tree: docs/ROADMAP.md 3행 | 예: docs/ROADMAP.md를 expected_files에 더했다(2차 뒤) | 아니다 | 한다 |
| `p0-doc-mismatches / context/evidence/P1-005B/README.md 머리말` — ADR-012 '(제안)' | tree: 그 README 3행의 "(제안)"과 docs/adr/ADR-012.md의 상태 줄 | 예: context/ | 아니다 | 한다 |
| `threat-model-stale` — threat model의 낡은 문장과 번호 | — | — | — | 묶음의 머리 |
| `threat-model-stale / 머리말 3–4행` — 검증된 통제를 셋으로 적는다 | tree: docs/security/THREAT_MODEL.md 3–4행 | 예: expected_files에 있다 | 아니다 | 한다 |
| `threat-model-stale / 대응표 '권한 위조'의 남은 것` — 'Worker 인증서를 검사하는 gateway가 없다' | tree: 같은 파일 101행 | 예 | 아니다 | 한다 |
| `threat-model-stale / 열린 위험 11` — 로그인 화면과 브라우저 확인 없음 | tree: 같은 파일 118행 | 예 | 아니다 | 한다 |
| `threat-model-stale / 열린 위험 번호 23` — 같은 번호가 둘 | tree: 같은 파일 130·131행 | 예 | 아니다 | 한다 |
| `threat-model-stale / 열린 위험 34의 P1-007` — 없는 task를 가리킨다 | tree: 같은 파일 142행 | 예 | 아니다 | 한다 |
| `threat-model-stale / T-08 검증 열` — 'Worker 실행 통제는 P1, P2' | tree: 같은 파일 42행 | 예 | 아니다 | 한다 |
| `p1-001ab-records-stale` — P1-001A·B 기록의 낡은 문장 (ACTIVE_TASKS의 D5 "미정", HANDOFF의 "보내는 것은 Ack뿐") | tree: context/ACTIVE_TASKS.yaml의 decisions.D5, context/HANDOFF.md의 "보내는 것은 `Ack`뿐이다" | 예: context/ | 아니다 | 한다 |

수: 줄 18개(이 변경이 옮기기 전) — 한다 16, 묶음의 머리 2.

## BL-058 — READY, `merge`, task OPS-010

P1-001C·D의 열린 low(문서와 기록)와, ADR-031이 승인되면 더하기로 한 문장이 ADR-013·011·024에 없다

| 줄 | (가) 읽을 것 | (나) 범위 | (다) 주인과 main | 결과 |
|---|---|---|---|---|
| `p1-001c-open-lows-records` — P1-001C 열린 low — 기록과 증거의 문장 (PR #42 "남은 low") | — | — | — | 묶음의 머리 |
| `p1-001c-open-lows-records / Codex 5f52ad9 L1` — 재현에서 끊김 줄은 "닫은 뒤"가 아니라 "닫는 동안 또는 직후"다 | tree: context/evidence/P1-001C/README.md 247·262·271행 | 예: context/ | 아니다 | 한다 |
| `p1-001c-open-lows-records / Codex 5f52ad9 L2 / Claude 관찰` — 세 번 돌렸다는 출력이 한 번치만 저장됨 | tree: 같은 README와 저장된 출력 파일 | 예: context/ | 아니다 | 한다 |
| `p1-001c-open-lows-records / Claude 5f52ad9 관찰` — 작업 기록의 tested에 이 commit의 확인이 없다 | tree: task P1-001C의 delivery.tested | 예 | main에서 끝났다: tested에 5f52ad9의 확인이 있다 | 끝남 |
| `p1-001c-open-lows-records / Claude b4e6832 관찰` — HANDOFF 요약에 ssh 터널로 붙었다는 말이 없다 | tree: context/HANDOFF.md의 두 Mac 실행의 요약과 task P1-001C의 delivery.tested(터널을 적는 쪽) | 예: context/ | 아니다 | 한다 |
| `p1-001c-open-lows-records / Claude b4e6832 관찰` — 옛 한도 값(0.1 s·0.05 s)은 commit된 code로 확인할 수 없다 | tree: context/evidence/P1-001C/README.md의 "바꾸기 전의 것" | 예: context/ | 아니다 | 한다 |
| `p1-001c-open-lows-records / 저장하지 않은 실행` — 부하 아래 gateway -count=5, TestRunBacksOff -count=10 등은 출력 없이 "관찰"로만 남음 | tree | 예 | 닫혔다: 후보의 대조가 "Codex L4로 표현을 낮춰 닫음"으로 적는다 | 끝남 |
| `p1001d-open-lows-docs` — P1-001D 열린 low — 문서와 기록 (8차·9차의 문구, N23·N29) | — | — | — | 묶음의 머리 |
| `p1001d-open-lows-docs / Claude8-L1 / R8-L2` — ADR-031 "5차 뒤에 바뀐 설계" 표가 없앤 rollback 분류를 설계로 적는다 | tree: docs/adr/ADR-031.md 181행과 docs/runbooks/WORKER_RENEWAL.md | 예: docs/adr/는 expected_files에 있다. 승인된 ADR-031의 글이다: approval_reason에 그 자리를 더했다(2차 뒤) | 아니다 | 한다 |
| `p1001d-open-lows-docs / Claude8-L2` — 증거 README가 7차 새 문맥 Claude 판정을 "도는 중"으로 적는다 | tree: context/evidence/P1-001D/README.md 7행. 7차의 판정은 task P1-001D의 delivery.review에 있다 | 예: context/ | 아니다 | 한다 |
| `p1001d-open-lows-docs / R8-L1` — "끝날 때까지 유효"에 "그 Worker를 폐기하지 않는 한"이 빠진 곳 | tree: docs/runbooks/WORKER_RENEWAL.md 57행, docs/adr/ADR-031.md 152행 | 예: docs/runbooks/. docs/adr/는 expected_files에 있다. 승인된 ADR-031의 글이다: approval_reason에 그 자리를 더했다(2차 뒤) | 아니다 | 한다 |
| `p1001d-open-lows-docs / R8-L3` — 증거가 Revoke가 쓰는 표를 workers·worker_certificates 둘뿐이라고 적는다 | tree: context/evidence/P1-001D/README.md 13행(후보의 대조가 그 자리와 internal/enrollment의 줄을 적는다) | 예: context/ | 아니다 | 한다 |
| `p1001d-open-lows-docs / R8-L4` — PR #38 본문의 "열두 군데" | PR #38의 본문(git의 ref가 아니다) | — | 닫혔다: 후보의 대조가 "merge된 PR의 본문이다: 고칠 대상이 아니다(닫음)"로 적는다 | 끝남 |
| `p1001d-open-lows-docs / 9차 문구 1` — "승인받는 것" 8 (나)의 "PR #43 전의 main과 같은 답"은 고르는 directory에만 맞다 | tree: docs/adr/ADR-031.md 246행 | 예: docs/adr/는 expected_files에 있다. 승인된 ADR-031의 글이다: approval_reason에 그 자리를 더했다(2차 뒤). "승인받는 것"의 글이다: 뜻을 바꿔야 하면 고치지 않는다 | 아니다 | 한다 |
| `p1001d-open-lows-docs / 9차 문구 2` — 결정 8 "받은 경로를 그대로 쓴다"는 등록·인증서 directory에 대한 말이고 설정 follower는 절대 경로로 바꾼다 | tree: docs/adr/ADR-031.md 41행, internal/worker/configsync의 그 줄(읽기만) | 예: docs/adr/는 expected_files에 있다. 승인된 ADR-031의 글이다: approval_reason에 그 자리를 더했다(2차 뒤) | 아니다 | 한다 |
| `p1001d-open-lows-docs / 9차 문구 3` — 한계 18의 "key"는 파일 보관 key다 | tree: docs/adr/ADR-031.md 155행 | 예: docs/adr/는 expected_files에 있다. 승인된 ADR-031의 글이다: approval_reason에 그 자리를 더했다(2차 뒤) | 아니다 | 한다 |
| `p1001d-open-lows-docs / 9차 문구 4` — P1-003D 증거의 새 표에 두 줄(link/../file/store, ../link2/../file2/state)이 빠졌다 | tree: context/evidence/P1-003D/README.md의 두 표 | 예: context/ | 아니다 | 한다 |
| `p1001d-open-lows-docs / 9차 문구 5 / A-N23` — ACTIVE_TASKS의 P1-001D review 첫머리와 note 끝이 옛 문장("8차 리뷰는 아직", "7차 리뷰와 CI가 남았다") | tree: task P1-001D의 기록("8차 리뷰는 아직", "7차 리뷰와 CI가 남았다") | 예: context/ | 아니다 | 한다 |
| `p1001d-open-lows-docs / A-N23 (HANDOFF)` — HANDOFF의 P1-001D 인계가 merge 전의 "IN_PROGRESS"·"다음: 6차 독립 리뷰"를 그대로 둔다 | tree: context/HANDOFF.md의 P1-001D 인계 | 예: context/ | 아니다 | 한다 |
| `p1001d-open-lows-docs / A-N29` — stress-7 실패 다섯의 귀속: 둘은 원인을 밝히지 못했다 | tree | 아니다: 원인을 밝히는 일(test) | BL-056의 일이다(후보 p1001d-flaky-configsync-under-load) | 다른 항목(BL-056) |
| `p1001d-open-lows-docs / THREAT_MODEL 22` — "15초 수명으로 보였다": 6차부터 30초다 | tree: docs/security/THREAT_MODEL.md의 위험 22(129행), ADR-031 결정 9 | 예: expected_files에 있다 | 아니다 | 한다 |
| `p1001d-approved-adr-sentences-not-applied` — ADR-031은 승인·merge됐는데 상태가 "제안"이고, 승인되면 더하기로 한 문장이 ADR-013·ADR-011·ADR-024에 없다 | — | — | — | 묶음의 머리 |
| `p1001d-approved-adr-sentences-not-applied / ADR-013` — 결정 1·2·4·5·6, 요약, 한계 1·2·3·10·19·23, 승인받는 것에 대한 보탬 열네 문장 | tree: 더할 문장은 docs/adr/ADR-031.md의 "승인받는 것" 3·4·12·13에 글자 그대로 있다 | 예: docs/adr/. 승인된 ADR의 글이다: approval_reason이 든다 | 아니다 | 한다 |
| `p1001d-approved-adr-sentences-not-applied / ADR-011` — 결정 2의 '최대 7일', 56행·한계 10, DB column 목록의 보탬 | tree: 더할 문장은 docs/adr/ADR-031.md의 "승인받는 것" 3·4·12·13에 글자 그대로 있다 | 예: docs/adr/. 승인된 ADR의 글이다: approval_reason이 든다 | 아니다 | 한다 |
| `p1001d-approved-adr-sentences-not-applied / ADR-024` — 결정 3·4(거절 log 세 곳), 결정 14·17, 한계 17, 뒤로 미룬 결정 23·24의 보탬 | tree: 더할 문장은 docs/adr/ADR-031.md의 "승인받는 것" 3·4·12·13에 글자 그대로 있다 | 예: docs/adr/. 승인된 ADR의 글이다: approval_reason이 든다 | 아니다 | 한다 |
| `p1001d-approved-adr-sentences-not-applied / ADR-031 리뷰 표` — "리뷰 기록과 계획"의 표가 6차에서 끝나고 7·8·9차가 없다 | tree: docs/adr/ADR-031.md 194–216행. 7·8·9차의 판정은 task P1-001D의 delivery.review와 context/PROJECT_STATUS.md의 그 날의 줄에 있다 | 예: docs/adr/는 expected_files에 있다. 승인된 ADR-031의 글이다: approval_reason에 그 자리를 더했다(2차 뒤) | 아니다 | 한다 |
| `p1001d-approved-adr-sentences-not-applied / 민감한 곳` — 문서만 고친다. 더할 문장은 소유자가 승인한 글이라 새 승인이 필요 없다 | — | — | — | 일이 아니다(주의의 글) |
| `adr-024-stale-after-adr-031` — ADR-024의 결정 23·24·한계 17 등이 P1-001D 뒤의 main과 다르다: ADR-031이 약속한 '보탬' 문장이 없다 | tree: docs/adr/ADR-024.md와 ADR-031의 "승인받는 것" 12·13 | 예: docs/adr/. approval_reason이 든다 | 아니다 (위의 ADR-024 줄과 같은 문장) | 한다 |
| `p1-001c-status-docs-stale / ADR-033 5행` — 근거에 "ADR-031 제안" | tree: docs/adr/ADR-033.md 5행, ADR-031의 상태 줄(승인) | 예: docs/adr/. approval_reason이 든다 | 아니다 | 한다 |
| `p1-001c-status-docs-stale / ADR-033 52행` — 리뷰 표에 3차와 그 뒤 확인이 없고 "아직이다" | tree: docs/adr/ADR-033.md 52행. 3차와 그 뒤의 판정은 task P1-001C의 delivery.review에 있다 | 예: docs/adr/. approval_reason에 52행을 더했다(2차 뒤) | 아니다 | 한다 |
| `p1-001c-status-docs-stale / docs/runbooks/WORKER_RENEWAL.md 7행` — "ADR-033(제안)을 적용한 서버" | tree: 그 runbook 7행 | 예: docs/runbooks/ | 아니다 | 한다 |
| `p1001d-open-lows-docs / R8-L2 (code 주석)` — 통합 test의 주석 둘이 없앤 분류를 가리킨다 | tree: internal/enrollment/update_integration_test.go 693·734행 | 아니다: code 파일이다. task OPS-010은 문서와 기록만 고치고 그 파일은 expected_files에 없다 | 아니다 | 나눔(BL-269) |

수: 줄 32개(이 변경이 옮기기 전) — 한다 23, 끝남 3, 다른 항목 1, 나눔 1, 묶음의 머리 3, 일이 아니다 1.

## BL-091 — READY, `merge`, task OPS-010

열린 low — 문서와 증거의 문장 (P1-002B, P1-004B, P1-004C, P1-006, OPS-006: "merge 뒤의 문서 commit에서 고친다"고 한 것 포함)

| 줄 | (가) 읽을 것 | (나) 범위 | (다) 주인과 main | 결과 |
|---|---|---|---|---|
| `p1-002b-open-lows-docs` — P1-002B 열린 low — 문서와 증거 (PR #28) | — | — | — | 묶음의 머리 |
| `p1-002b-open-lows-docs / 3차 low 1` — serve_warning_count50.txt의 세는 명령이 그대로는 돌지 않는다 | tree: context/evidence/P1-002B/serve_warning_count50.txt 12–17행 | 예: context/ | 아니다 | 한다 |
| `p1-002b-open-lows-docs / 3차 low 2` — 증거 README가 test가 'listen에 성공한 것'을 본다고 적는다 | tree | 예 | main에서 끝났다: 그 README 20행이 "test는 bind의 성공을 보지 않는다"로 고쳐져 있다 | 끝남 |
| `p1-002b-open-lows-docs / 3차 low 3` — ci-preflight.sh의 주석과 진단 문구 | tree: scripts/ci-preflight.sh | 아니다: 검증 script(gate 파일)다. task OPS-010의 수용 기준이 건드리지 않는다고 적는다 | BL-082의 일이다(후보 ci-preflight-git-boundary-wording) | 다른 항목(BL-082) |
| `p1-002b-open-lows-docs / 3차 low 4` — ADR-028:96의 표현 | tree: docs/adr/ADR-028.md 96행 | 예: docs/adr/. 승인된 ADR-028의 글이다: approval_reason에 더했다(2차 뒤). 앞의 protected_reading은 읽기만 한다고 적었다 | 아니다 | 한다 |
| `p1-002b-open-lows-docs / merge low` — ACTIVE_TASKS의 P1-004A·D·E가 IN_REVIEW, P1-002B base_sha가 e996a77 | tree: task 기록 | 예 | main에서 끝났다: P1-004A·D·E가 DONE이고 P1-002B의 base_sha가 dfdb573이다 | 끝남 |
| `p1-002b-open-lows-docs / merge low` — HANDOFF '이 PR은 P1-002B의 절만 고쳤다', 절을 '아래'라고 가리킴 | tree: context/HANDOFF.md 207행("이 PR은 P1-002B의 절만 고쳤다") | 예: context/ | 아니다 | 한다 |
| `p1-002b-open-lows-docs / 기록 low` — 증거 README의 색인에 merge_90ec39f.txt가 없다 | tree: context/evidence/P1-002B/README.md의 색인과 merge_90ec39f.txt(파일은 있고 색인에 없다) | 예: context/ | 아니다 | 한다 |
| `p1-002b-open-lows-docs / 기록 low` — ADR-028 상태 줄이 승인 원문이 PR #27로 들어온다고 적는다 | tree | — | main에서 닫혔다: 그 상태 줄이 든 승인 원문(context/audits/2026-12-21_OWNER_INSTRUCTION_5.md)이 main에 있다. ADR의 상태 줄은 이 항목이 고치지 않는다 | 끝남 |
| `p1-002b-open-lows-docs / 새로 본 것` — 증거 README:3이 'ADR-028 (제안, 사용자 승인 전)' | tree: context/evidence/P1-002B/README.md 3행 | 예: context/ | BL-037의 줄이다(p1-002c-state-docs-stale / evidence/P1-002B/README.md:3) | 다른 항목(BL-037) |
| `p1-004b-open-lows-docs` — P1-004B의 열린 low: 문서와 증거 (A-L10, A-L11, A-L12, C-1) | — | — | — | 묶음의 머리 |
| `p1-004b-open-lows-docs / A-L11` — runbook이 head_missing·commit_missing이 확인해 주는 것을 넘치게 적는다 | tree: docs/runbooks/RECOVERY.md 140행과 internal/configrepo의 그 오류(`A-L10`과 같은 보고서의 줄이다: 그 보고서 없이 정할 수 없게 되면 BL-268로 옮긴다고 3차 뒤에 수용 기준에 적었다) | 예: docs/runbooks/ | 아니다 | 한다 |
| `p1-004b-open-lows-docs / A-L12` — 한계 24가 fingerprint runbook의 안전장치를 넘치게 적는다 | tree: docs/adr/ADR-024.md 한계 24와 fingerprint runbook(`A-L11`과 같다) | 예: docs/adr/. approval_reason이 든다 | 아니다 | 한다 |
| `p1-004b-open-lows-docs / C-1` — task 기록이 OpenTelemetry를 '승인된 ADR에 없는 새 의존성'이라 적는다 | tree: task P1-004B의 delivery.approval, docs/adr/ADR-009.md, go.mod | 예: context/ | 아니다 | 한다 |
| `p1-004c-open-lows-docs` — P1-004C 열린 low — 문서(RECOVERY.md, ADR-026, 증거 README) | — | — | — | 묶음의 머리 |
| `p1-004c-open-lows-docs / N2 (새 문맥 reviewer, 6dd8947..0d001d1, low)` — RECOVERY.md가 'CI와 같이 GOFLAGS=-timeout=20m'이라고 한다 | tree | 예 | main에서 끝났다: PR #37(cb37a8b)이 그 문장을 고쳤다 | 끝남 |
| `p1-004c-open-lows-docs / N1 (두 reviewer, low)` — ADR-026이 runbook이 PASS 줄을 읽는다고 하나 RECOVERY.md에 그 말이 없다 | tree | 예 | main에서 끝났다: 같은 commit이 RECOVERY.md에 PASS 줄의 말을 넣었다 | 끝남 |
| `p1-004c-open-lows-docs / L1의 나머지 (Codex, low)` — ACTIVE_TASKS의 base 설명 | tree | 예 | 닫혔다: task P1-004C의 기록이 "옮긴 것은 2f7f1b2 위였고 936276a는 그 뒤에 합친 agent/P1-006-2의 commit이다: base_sha는 그것을 적은 것이다"라고 적고, 그 delivery.review가 이 low를 merge 뒤 PR #37의 commit에서 고쳤다고 적는다 | 끝남 |
| `p1-004c-open-lows-docs / A16 = M-1 (Codex·새 문맥, 0c15eaa..abb23fd, low)` — 증거가 B-L19를 '고침(문서)'으로만 적고 code 문장이 열려 있다고 표에 적지 않았다 | tree: context/evidence/P1-004C/README.md의 열린 low 표와 130행 | 예: context/ | 아니다 | 한다 |
| `p1-004c-open-lows-docs / B-L20 (Codex, low)` — runbook이 GIT_CONFIG_*만 비우라고 한다: GIT_DIR이 있으면 저장소 밖에서도 include가 처리된다 | tree: docs/runbooks/RECOVERY.md 183행 | 예: docs/runbooks/ | 아니다 | 한다 |
| `p1-004c-open-lows-docs / A10 (Codex 8차 Part A, low)` — ADR 한계 10이 실패의 결과가 둘이라고 한다 | tree: docs/adr/ADR-026.md 한계 10("둘 가운데 하나"라고 한 뒤 셋째 꼴을 적는다: 글 안에서 보인다) | 예: docs/adr/. 승인된 ADR-026의 글이다: approval_reason에 더했다(2차 뒤) | 아니다 | 한다 |
| `p1-004c-open-lows-docs / A11 (Codex 8차 Part A, low)` — 6단계가 PGSERVICE 거부를 실제보다 크게 적는다 | tree: docs/runbooks/RECOVERY.md 197행과 2단계의 글 | 예: docs/runbooks/ | 아니다 | 한다 |
| `ops006-open-lows-adr029-text` — OPS-006 열린 low — ADR-029 한계 8·10과 감사 문서의 문장 (merge 뒤의 문서 commit에서 고친다고 한 여섯) | — | — | — | 묶음의 머리 |
| `ops006-open-lows-adr029-text / A14-L1` — 한계 8의 'zero-width 문자는 거부': Python이 출력되는 글자로 보는 보이지 않는 문자가 있다 | tree: docs/adr/ADR-029.md 한계 8과 scripts/pr-audit.py(읽기만) | 예: docs/adr/. approval_reason이 든다 | 아니다 | 한다 |
| `ops006-open-lows-adr029-text / A14-L2` — 'U+0080–U+009F를 통과시켰다'에서 U+0085는 빠진다 | tree: docs/adr/ADR-029.md의 그 문장 | 예: 위와 같다 | 아니다 | 한다 |
| `ops006-open-lows-adr029-text / A14-L3` — 한계 10이 실행기가 stderr를 strip한 뒤 마지막 줄을 본다는 것을 적지 않는다 | tree: docs/adr/ADR-029.md 한계 10 | 예: 위와 같다 | 아니다 | 한다 |
| `ops006-open-lows-adr029-text / A14-L4` — 옛 감사 문서의 '그 전 commit'이 어느 commit인지 모호하다(16f1391) | tree: context/audits/의 그 감사 문서 | 예: context/ | 아니다 | 한다 |
| `ops006-open-lows-adr029-text / A14-L5` — 증거 파일 첫 줄의 '열다섯과 셋'이 정의가 바뀐 변형의 수와 다르다 | tree: context/evidence/OPS-006/의 그 증거 파일 | 예: context/ | 아니다 | 한다 |
| `ops006-open-lows-adr029-text / B14-L1` — ZWJ·ZWNJ나 새 Unicode 문자의 branch 이름이 있으면 감사 전체가 exit 2로 멈춘다 | tree: docs/adr/ADR-029.md의 한계 | 예: docs/adr/. approval_reason이 든다 | 아니다 | 한다 |
| `p1-006-records-not-covered-by-pr37` — PR #37이 다루지 않는 P1-006의 낡은 기록: ADR-025의 "제안이다", AT-002·AT-028의 remaining | — | — | — | 묶음의 머리 |
| `p1-006-records-not-covered-by-pr37 / ADR-025 3행` — "제안이다"가 승인·merge 뒤에도 그대로다 | tree | — | main에서 끝났다: PR #49(124cfa4)가 그 머리줄을 고쳤다 | 끝남 |
| `p1-006-records-not-covered-by-pr37 / AT-002 remaining` — self-hosted CI와 2대 검증 "대기" | tree: evals/CASES.json의 AT-002 | 예 | BL-010의 줄과 같은 문장이다(같은 task): 한 번 고친다 | 한다 |
| `p1-006-records-not-covered-by-pr37 / AT-028 remaining` — "이 branch의 최신 commit에서 CI의 Linux amd64 실행 확인" | tree: evals/CASES.json의 AT-028 | 예 | BL-010의 줄과 같은 문장이다(같은 task): 한 번 고친다 | 한다 |
| `p1-004b-open-lows-docs / A-L10` — 증거 README가 일곱째 round 검증의 출처를 틀리게 적었다 | 없다: 어긋남 둘이 무엇인지는 P1-004B의 여덟째 독립 리뷰(리뷰한 commit 076edb9)의 Codex CLI Part A 보고서(파일 이름 P1-004B_fix_codex_7a.md)에 있고 그 원문은 저장소와 원격의 ref에 없다. 후보의 대조도 "확인하지 못했다" | 예: context/ | 아니다 | 나눔(BL-268) |
| `p1-004c-open-lows-docs / A7 (Codex 8차 Part A, low)` — 한계 26이 fixture의 비밀번호를 틀리게 적는다 | 없다: 무엇이 틀렸다는 것인지는 P1-004C 8차의 Codex 보고서(Part A)에 있고 그 원문은 저장소와 원격의 ref에 없다. 후보의 대조도 "확인하지 못했다" | 승인된 ADR-026 한계 26의 글이다: 앞의 approval_reason에 없었다 | 아니다 | 나눔(BL-268) |
| `p1-004c-open-lows-docs / A8 (Codex 8차 Part A, low)` — 5단계의 실행 대응에 단서 둘이 필요하다 | 없다: 같은 보고서. 후보의 대조가 "한 줄의 요약으로는 자리를 정할 수 없다"로 적는다 | 예: docs/runbooks/ | 아니다 | 나눔(BL-268) |

수: 줄 36개(이 변경이 옮기기 전) — 한다 19, 끝남 7, 다른 항목 2, 나눔 3, 묶음의 머리 5.

## BL-156 — READY, `no`, task OPS-010

운영 기록의 남은 것: 첫 지시 §7의 문서 대조(TASK_CATALOG·TRACEABILITY·ROADMAP)가 끝나지 않았고, 지시 7·8의 한 번 하는 일(개발 속도의 측정, 병렬 개발 상태의 인계)이 main에 없다 (병렬 개발 상태의 인계, 곧 HANDOFF의 미병합·승인 대기 PR의 절은 BL-270으로 옮겼다)

| 줄 | (가) 읽을 것 | (나) 범위 | (다) 주인과 main | 결과 |
|---|---|---|---|---|
| `ops-task-records-stale-on-main` — main의 task 기록이 실제와 다르다: OPS-004·OPS-006·OPS-008이 IN_REVIEW, OPS-006·OPS-008은 merged NO | — | — | — | 묶음의 머리 |
| `ops-task-records-stale-on-main / OPS-004` — IN_REVIEW → DONE (B11-M1은 #31에서 닫혔다) | tree: task 기록 | 예 | main에서 끝났다: PR #49(124cfa4)가 고쳤다(DONE, merged YES) | 끝남 |
| `ops-task-records-stale-on-main / OPS-006` — IN_REVIEW, merged NO → DONE a444915 | tree: task 기록 | 예 | main에서 끝났다: PR #49(124cfa4)가 고쳤다(DONE, merged YES) | 끝남 |
| `ops-task-records-stale-on-main / OPS-008` — IN_REVIEW, merged NO → DONE 0d20e58, 3차 둘 다 PASS | tree: task 기록 | 예 | main에서 끝났다: PR #49(124cfa4)가 고쳤다(DONE, merged YES) | 끝남 |
| `ops-task-records-stale-on-main / OPS-003` — 제목 'CI를 self-hosted runner로 전환': OPS-007이 대체했다는 말이 없다 | tree: task OPS-003의 제목과 note, task OPS-007의 기록 | 예: context/ | 아니다 | 한다 |
| `ops-task-records-stale-on-main / OPS-007` — 항목 없음 | tree | 예 | main에서 끝났다: 항목은 PR #37로 main에 있고 이 변경이 status를 DONE으로 적었다 | 끝남 |
| `ops-task-records-stale-on-main / 다른 영역` — P1-002C·P1-004B·P1-004C·P1-006도 main에서 IN_REVIEW·merged NO다 | tree | 예 | main에서 끝났다: P1-002C·P1-004B·P1-004C·P1-006이 DONE, merged YES | 끝남 |
| `instr1-sec7-doc-reconciliation-unfinished` — 첫 지시 7절의 문서 대조(TASK_CATALOG·TRACEABILITY·ROADMAP)가 끝나지 않았다 | tree: docs/TASK_CATALOG.md, docs/TRACEABILITY.csv(읽기만), docs/ROADMAP.md, 지시 1의 기록 | 예: docs/TASK_CATALOG.md와 docs/ROADMAP.md는 expected_files에 있고(뒤의 것은 2차 뒤에 더했다) 결과는 context/audits/에 적는다 | 아니다 (TASK_CATALOG 3행은 BL-027도 든다: 같은 task) | 한다 |
| `instr7-8-parallel-dev-state-and-speed-measurement` — 지시 7·8의 한 번 하는 일 가운데 main에 기록이 없는 것: 개발 속도의 측정, 병렬 개발 상태의 인계 기록 (병렬 개발 상태의 인계 기록, 곧 HANDOFF의 미병합·승인 대기 PR의 절은 BL-270의 줄이다) | 이 항목에 남은 몫(한 번 재는 시간): tree와 원격의 ref. PR마다의 생성·merge 시각과 상태는 context/evidence/OPS-014/pr_records.md(읽은 때의 사본), 리뷰 회차는 task 기록의 delivery.review, 그 사본을 읽은 뒤의 것은 task 기록과 원격의 ref. 옮긴 몫(미병합·승인 대기 PR의 지금 상태): 없다. 열려 있는지, base, 합칠 수 있는지, 검사 결과, 본문의 승인에 관한 글은 GitHub의 PR 기록이어서 위 (가)에 들지 않고, 소유자의 로그인으로 읽는다 | 예: context/ | 남은 몫: 아니다. 옮긴 몫: BL-270의 일이다(소유자의 답을 기다린다) | 한다(한 번 재는 시간). 지금 상태의 몫은 나눔(BL-270) |
| `ops-task-records-stale-on-main / P1-003E (2026-12-24)` — PR #45는 2026-12-23T16:00:54Z에 main에 들어왔는데(dde676b) task 기록은 IN_REVIEW, merged NO, ci·review PENDING이다: merge 뒤 | tree | 예 | main에서 끝났다: P1-003E가 DONE, merged YES(PR #49) | 끝남 |

수: 줄 10개(이 변경이 옮기기 전) — 한다 3, 끝남 6, 묶음의 머리 1. `한다` 셋 가운데 하나(`instr7-8-parallel-dev-state-and-speed-measurement`)는 두 몫을 가진 줄이고, 한 몫은 5차 뒤에 BL-270으로 옮겼다(나눔).

## BL-180 — READY, `merge`, task OPS-011

Agent 점검·복구 절차와 agent가 만든 임시 실행 제한의 추적·해제(지시 11–18의 16절, 지시 24·25)가 공통 지침 문서에 없다

묶음의 줄이 없다. 수용 기준을 본 것: (가) 읽을 것은 소유자 지시 24·25의 기록(`context/audits/`)이고 tree에 있다. (나) 고치는 곳(AGENTS.md, CLAUDE.md, GEMINI.md, docs/SELF_DEVELOPMENT_RUNBOOK.md)은 task OPS-011의 expected_files에 있고 gate 파일이어서 `merge`다. (다) main에서 아직 하지 않았고 다른 항목의 일이 아니다. 결과: `한다`.

## BL-212 — READY, `no`, task OPS-010

P1 gate 보고서(PR #49)의 독립 리뷰 4차가 남긴 low 가운데 재판정 없이 고칠 수 있는 둘: 증거 README 일관성 표의 줄 번호 셋, reviewer를 적지 않은 인용

| 줄 | (가) 읽을 것 | (나) 범위 | (다) 주인과 main | 결과 |
|---|---|---|---|---|
| `일관성 표의 줄 번호` — P1-GATE 증거 README의 일관성 표에서 줄 번호 셋이 틀렸다 | 원격의 ref: 표가 줄 번호의 기준으로 적은 commit(f98066e)이 원격 branch agent/P1-GATE-4에 있다. 어느 셋인지는 4차 보고서에 있었고 저장소에 없다: 표의 줄 번호를 모두 대어 본다 | 예: context/evidence/P1-GATE/README.md(gate 보고서 자체가 아니다) | 아니다 | 한다 |
| `reviewer 없는 인용` — 원인 분석이 "2차 N1·N2"를 어느 reviewer의 것인지 없이 든다 | tree: 가르는 문장을 context/evidence/OPS-014/pr_records.md에 옮겨 두었다(2차 뒤. 앞에는 PR #49의 본문에만 있었고 증거 README 247행은 두 reviewer 모두에 N1·N2를 적는다) | 예: 위와 같다 | 아니다 | 한다 |

수: 줄 2개(이 변경이 옮기기 전) — 한다 2.

## BL-214 — READY, `no`, task OPS-010

PR #48(OPS-009) 독립 리뷰 3차의 low 가운데 이 변경에서 고치지 않은 둘: approval_basis의 파일:줄 인용은 그 파일이 바뀌면 낡는다, PR #48의 본문이 옛 수를 적는다

| 줄 | (가) 읽을 것 | (나) 범위 | (다) 주인과 main | 결과 |
|---|---|---|---|---|
| `R3-9` — approval_basis가 곧 바뀔 파일의 파일:줄을 인용한다(예: BL-105 → context/ACTIVE_TASKS.yaml, BL-039·044·051·185 → ADR-013). 3차,  | tree: context/BACKLOG.yaml의 approval_basis와 context/evidence/OPS-009/registry_rules_check.py(R17) | 예: context/ | 아니다 | 한다 |
| `L12 (PR 본문)` — PR #48의 본문이 181 항목·Critical 0을 적는다. 3차, Codex CLI. 같은 지적의 다른 부분(BL-199가 PR #37을 충돌 상태와 승인 대기로 적던 것)은 이 변경에서 고쳤 | tree: 그 본문의 문장을 context/evidence/OPS-014/pr_records.md에 옮겨 두었다(2차 뒤) | — | 끝났다: 본문은 그때의 수와 뒤의 수를 갈라 적는다. task는 그것을 확인해 적는다 | 끝남 |

수: 줄 2개(이 변경이 옮기기 전) — 한다 1, 끝남 1.

## 모은 수

줄 112개: 한다 73, 끝남 17, 다른 항목 3, 나눔 4, 묶음의 머리 13, 일이 아니다 2(줄을 통째로 옮긴 것만 `나눔`으로 세었다. BL-156의 줄 하나는 `한다`에 세었고 그 줄의 한 몫을 5차 뒤에 BL-270으로 옮겼다). READY로 남은 항목 여덟에 남은 줄은 모두 `한다`, `끝남`, `다른 항목`, `묶음의 머리`, `일이 아니다` 가운데 하나다: `다른 항목`과 `끝남`은 그 항목의 수용 기준이 이 항목이 하지 않는다고(또는 확인만 한다고) 적는다.
