# P1 gate 보고 (초안, 2026-12-22)

- 상태: **승인 요청 전 초안이다. gate는 통과가 아니다.** P1-001C(PR #42)가 main에 들어가고 아래 "gate 전에 남은 일"을 채운 뒤 확정해 승인을 요청한다. 판정은 모두 작성 쪽의 **제안**이고 정하는 것은 사람이다. <!-- P1-001C merge 뒤 갱신 -->
- 대상: main `30e43af`(2026-12-22). 제품 code는 `8c99c90`(P1-001D)과 같다: `8c99c90..30e43af`는 `context/`와 `docs/runbooks/P1_GATE_SMOKE.md` 한 줄만 바꿨다(`git diff --name-only`). `30e43af`의 CI run 51083252602는 성공했다(2026-12-22 확인: Linux job 넷 integration·compose·e2e·go 성공, macOS job은 main에서 skipped). `8c99c90`의 CI run 51078371585는 성공했다. <!-- P1-001C merge 뒤 갱신 -->
- 기준: [P1 계획](../../docs/P1_PLAN.md) 24–36행의 gate 항목 여덟(= [ROADMAP](../../docs/ROADMAP.md) P1 절, [P1 prompt](../../prompts/phases/P1.md) "완료 Gate"). 그리고 [ADR-029](../../docs/adr/ADR-029.md) 결정 7이 gate 보고서에 요구하는 네 가지(아래 "ADR-029 결정 7의 점검").
- 검증의 성격:
  - **독립 리뷰를 받은 것**: 2026-12-20 이후의 PR(#21부터)은 Codex CLI와 새 문맥의 Claude Code가 읽었다(ADR-018, ADR-027). gate 준비 PR #39·#41·#44도 두 reviewer PASS 뒤 merge했다. reviewer가 본 것은 diff와 저장된 출력이다: 실행을 다시 한 것은 일부다(PR 설명에 적힌 것만).
  - **작성 쪽의 실행인 것**: 실제 Mac 두 대 실행 1·2, 단일 host smoke 실행 1–6, P1-001C의 두 Mac WSS 실행, 모든 변형 검사, 복구 훈련의 local 실행. `evals/CASES.json`의 P1 관련 수용시험은 모두 `verified_by: self`다.
  - **독립 검토가 없던 것**: P1-000부터 P1-003C까지(PR #8–#17)는 같은 세션의 reviewer agent만 읽었다(그 task들의 `acceptance_result`: "독립 검토 없음"). 사람이 merge하고 ADR을 승인했다.

## 판정 요약
gate 항목 여덟 가운데 일곱은 증거가 있어 **충족**을 제안하고, latency/memory는 잰 값은 있으나 목표와 견줄 수 있는 값이 아니어서 **부분**을 제안한다. 실제 두 PC는 macOS 두 대뿐이고 연결은 SSH 역방향 터널이다(실제 NAT가 아니다).

그러나 **지금은 gate에 들어갈 수 없다.** ADR-029 결정 7은 필수 task마다 `DONE`과 `merged`·`main_verified`의 `YES`, 그리고 감사 도구의 깨끗한 출력을 요구한다. 지금은 P1-004B·P1-006·P1-004C·P1-002C가 GitHub에서는 main에 merge되었는데 `context/ACTIVE_TASKS.yaml`에는 `IN_REVIEW`(`merged: NO`)로 남아 있고, P1-001C는 PR이 열려 있으며, `scripts/pr-audit.py`는 exit 1이다(넷: #24·#26·#32 `NOT_VERIFIED`, #25 `CLOSED_UNRESOLVED`). <!-- P1-001C merge 뒤 갱신 -->

사람이 정할 것은 다섯이다(아래): PRD 22행의 30초 목표가 무엇을 재는지, Linux·Windows 실기기 smoke 없음을 받아들이는지, P1-001C를 gate 전에 넣는지, 후속 제안의 분류, 그 밖의 넷.

## Gate 항목
판정은 제안이다. "CI"는 GitHub-hosted runner의 run이다(ADR-032).

| # | 항목 | 판정 제안 | 증거 | 한계 |
|---|---|---|---|---|
| 1 | virtual worker smoke (한 PC에서 Worker 2개) | 충족 | 자동 smoke `TestP1GateSmoke`(`internal/gatesmoke`, PR #39 main `6da7b0a`·#41 `2223657`): [증거 README](../evidence/P1-GATE/README.md)의 실행 2–6 exit 0. main `8c99c90`의 CI run 51078371585 통합 job(Linux amd64)에서 `ok …/internal/gatesmoke 56.408s`, 같은 run의 job `linux amd64 (compose)`에서 `PASS Linux control, embedded console, DB and two native mTLS Workers`. [P1-001B 증거](../evidence/P1-001B/README.md)의 `TestWorkerConnectsThroughTheGateway`(같은 PC의 다른 state directory). [P1-006 증거](../evidence/P1-006/README.md)의 Compose smoke | 같은 host의 둘이다. smoke 실행 1의 test는 어느 commit에도 없다(재현할 수 없는 참고 기록). 수정 뒤 제품 주기의 긴 실행(실행 6)은 두 번째 Mac에서 한 번뿐이다. CI 로그는 package 단위 `ok`만 보았다 |
| 2 | real worker smoke (두 PC) | 충족 (macOS 두 대) | [실행 1](../evidence/P1-GATE/two_mac_run_1/two_mac_run_1.md)(PR #41): a–e PASS, 충돌 중 `config diff` 한 번 FAIL → 원인은 상대 경로 `--state-dir`(제품 결함), P1-003D(PR #43, main `9bac5d1`)가 고쳤다. [실행 2](../evidence/P1-GATE/two_mac_run_2/two_mac_run_2.md)(PR #44, main `9bac5d1`의 binary, 모든 Worker 명령에 상대 경로): **a–e PASS**, 그 diff도 exit 0 | Linux·Windows 실기기 없음(D2, 아래 결정 2). 두 Mac의 연결은 SSH `-R` 터널로 loopback에 붙인 것이다: 실제 NAT·LAN·방화벽을 지나지 않았다. 브라우저 대신 curl, key는 `--key-storage file`(실제 Keychain 아님). 실행 2에서 `config resolve --theirs`, 충돌 없는 쪽의 diff, link를 거친 작업 directory의 상대 경로, `config.rejected` 감사는 보지 않았다. 실행과 기록은 작성 쪽이 했다(PR 리뷰는 기록을 읽은 것) |
| 3 | conflicting revisions | 충족 | [P1-002](../evidence/P1-002/README.md): `TestPublishIsCompareAndSwap`, `TestConcurrentPublishHasOneWinner`, `TestPublishConfig`·`TestConfigErrors`(409 `parent_mismatch`). [P1-003B](../evidence/P1-003B/README.md): `TestTheSameLinesChangedOnTwoPCsConflict`, `TestAConflictIsResolved`, `TestAPublicationOnAnOldHeadIsSentAgain`. [P1-004E](../evidence/P1-004E/README.md): 화면의 충돌 표시. 두 Mac 실행 1·2의 b(gRPC `parent_mismatch`, 세 hash로 양쪽 편집 보존, `--mine` 뒤 합의). 실행 1은 REST 409도 따로 확인 | 실행 2는 REST 409를 다시 보지 않았다. 충돌 표본은 한 파일 한 번이다 |
| 4 | secret exclusions | 충족 | P1-002: `TestReceiveRefuses`(30개가 넘는 사례), `TestGitleaksRefusesSecretsHoweverTheyAreDressed`, `TestDevicePaths`. P1-003B: `TestFilesThatCannotBePublishedAreLeftOut`, `TestAFileTheControlPlaneRefuses`. gate smoke의 c와 [`TestSurveyExcludesSecretNameBeforePublication`](../../internal/worker/configsync/secret_name_test.go)(변형 `mutation_secret_name.txt`로 검출 확인). 두 Mac 실행 2의 c: `auth.json`(`path.secret_name`)과 합성 `sample.toml`(`secret.github-pat`)이 A에서 빠지고 B와 서버 파일 목록에 없다 | 합성 패턴 하나와 이름 규칙 하나다. 서버 검사 중 임시 저장 여부는 검증하지 않았다(증거 README). 실행 2에서 `config.rejected` 감사는 보지 않았다 |
| 5 | offline | 충족 | P1-003B: `TestTheSameFileChangedInTwoPlacesIsMerged`, `TestAnAnswerThatDidNotArriveAndAnotherPCWentOn`, tombstone의 `TestALostRecordNeitherRemovesNorBringsBack`. 두 Mac 실행 2의 d: B 미연결 중 5번 게시, 재접속 0.319 s(Mac 2 로그 그대로) 뒤 5번 적용 보고. P1-001D(PR #38, main `8c99c90`): ack 기준 replay `TestUpdatesReplayOverTheStream`, `TestUpdatesReplayAfterTheAck` | 두 Mac의 offline은 Worker process를 SIGINT로 멈춘 것이다(터널은 살아 있었다). 끊긴 시간은 약 45 s다. 망 단절 자체는 P1-001C branch의 실행에서만 했다(터널 끊기, main에 없음) |
| 6 | revoke | 충족 | P1-001A·P1-001B: `TestRevokedWorkerHasNoSession`, `TestStreamEndsOnAProtocolViolationOrARefusal`, `TestWorkerConnectsThroughTheGateway`. gate smoke e와 변형 `mutation_heartbeat_verify.txt`(heartbeat의 인증서 재확인을 지우면 smoke가 실패). 두 Mac 실행 2의 e: 폐기 응답 → B 거부 log 약 14.7 s(시계 보정), 재접속 없음, 재시도 exit 1, A는 연결 유지 | 거부는 다음 heartbeat(15 s 주기)에서 일어난다: 즉시가 아니다. 폐기 직후 화면의 `connected=false`와 실제 stream 종료 사이에 약 14.7 s의 차이가 있다(실행 기록 관찰 3) |
| 7 | backup restore | 충족 (기록 정리 필요) | P1-004C(PR #35, main `37df047`, 감사 도구 `MERGED_INTO_MAIN`): [증거](../evidence/P1-004C/README.md). `make restore-test`를 hosted Linux에서 따로 돌린 run 50988316166(PR #35의 `6dd8947`): `TestBackupRestore` PASS, `RPO upper bound 594.894639ms, RTO 5.942402897s`([출력](../evidence/P1-004C/ci_restore_job_50988316166.txt)). `TestBackupRestore`는 `make test-integration`에도 든다: main `8c99c90`의 run 51078371585에서 `internal/configrepo` package `ok` | RPO는 훈련이 스스로 둔 간격이라 목표(개인 1h/4h)와 견줄 수 없다. RTO는 fixture 하나(tenant 3, revision 3)에서 잰 것이고 장비 확보·오프사이트 회수는 들지 않는다. 설치 전체의 복원만 했다(tenant별 내보내기 없음). AT-025·AT-026 `PARTIAL`. **P1-004C의 기록은 아직 `IN_REVIEW`다**(결정 5) |
| 8 | latency/memory 측정 | 부분 | 아래 "실측 값" 표. 출처는 smoke 출력 `smoke_run_1–6.txt`의 `P1_GATE_METRICS` 줄, 두 Mac 실행 기록의 "측정" 절 | 잰 것은 있다. 그러나 heartbeat RTT의 두 PC 표본이 1–2쌍이고, RSS는 한 시점의 값(최대 아님)이며 PostgreSQL·화면은 들지 않았다. PRD의 목표(20행 p95 둘, 22행 30 s, 27행 합산 idle 4 GB)와 견줄 수 있는 측정이 아니다. 22행은 결정 1 |

### 실측 값
표본이 작다. 최대값이 아닌 것은 그렇다고 적는다.

| 측정 | 무엇의 값 | 값 | 표본 | 출처 |
|---|---|---|---|---|
| heartbeat RTT, 두 Mac | B(두 번째 Mac, SSH 터널 경유) | 실행 1: 36.3 ms. 실행 2: 14.0, 20.7 ms | 1쌍, 2쌍 | 실행 1·2 기록 |
| heartbeat RTT, loopback | A(Control Plane과 같은 Mac) | 실행 1: min 5.7 / median 24.4 / p95 67.2 / max 92.0 ms. 실행 2: 3.9 / 8.1 / 28.2 / 36.7 ms | 29쌍, 28쌍 | 실행 1·2 기록 |
| heartbeat RTT, 단일 host smoke (제품 주기) | A의 heartbeat와 그 ACK(Hello 제외, probe가 셈) | 실행 1: median 20.9 / p95 112.9 / max 162.0 ms. 실행 3: 14.7 / 117.6 / 153.1 ms. 실행 6: 9.5 / 11.0 / 16.3 ms | 20쌍씩 | `smoke_run_1.txt`, `_3`, `_6` |
| 게시 → 상대 Worker의 적용 보고 (서버 시각 `createdAt` → `reportedAt`) | 두 Mac | 실행 1: 8.02, 1.81, 7.99 s(B→A). 실행 2: 14.70, 15.99, 5.37 s(B→A) | 셋, 셋 | 실행 1·2 기록 |
| 같은 측정, 단일 host smoke (제품 주기) | `publish_to_applied_ns` | 실행 1: 10.81 s, 실행 3: 5.53 s, 실행 6: 17.37 s | 하나씩 | `smoke_run_1/3/6.txt` |
| A의 파일 편집 → B의 파일 | 두 Mac (0.05 s polling) | 실행 1: 35.6 s. 실행 2: 37.2 s, 53.9 s(게시가 파일 하나를 거절당해 조회를 한 번 더 거친 표본) | 셋 | 실행 1·2 기록 |
| 편집 → 관찰의 상한, 단일 host smoke (제품 주기) | `edit_to_observed_ns`(A·B 보고와 REST 조회 대기를 포함한 상한) | 실행 3: 35.2 s, 실행 6: 47.4 s | 하나씩 | `smoke_run_3/6.txt` |
| 재접속 → 밀린 revision 적용 보고 | 두 Mac의 B | 실행 1: 0.235 s. 실행 2: 0.319 s(로그 그대로) | 하나씩 | 실행 1·2 기록 |
| 폐기 응답 → B의 거부 log | 두 Mac | 실행 1: 8.789 s. 실행 2: 약 14.7 s(시계 보정) | 하나씩 | 실행 1·2 기록 |
| RSS | Control Plane process, smoke의 f 단계 한 시점 | 실행 1–6: 24.3, 31.8, 23.2, 29.7, **157.0**, **88.6** MiB | 하나씩 | `smoke_run_1–6.txt` |
| RSS | Worker A process, 같은 시점 | 실행 1–6: 18.5, 22.4, 16.3, 21.6, 24.5, 24.0 MiB | 하나씩 | 같음 |

- 실행 2·4·5는 test가 조회 간격을 1초로 줄인 것이라 시간 값을 위 표에 넣지 않았다. RSS는 넣었다.
- 실행 5·6(두 번째 Mac에서 돌린 것)의 Control Plane RSS는 실행 1–4보다 3–6배 크다. 원인은 보지 않았다. 증거 README의 "Control Plane 23.2–31.8 MiB"는 실행 1–3의 범위다(아래 "기록끼리 어긋나는 것").
- 두 Mac 실행에서는 RSS를 재지 않았다. PostgreSQL과 화면의 메모리는 어디서도 재지 않았다.
- 참고(main에 없음): P1-001C branch의 두 Mac WSS 실행은 게시 → 적용 보고 12.6 s·16.1 s, 편집 → 상대 파일 38.6 s·38.6 s, WSS heartbeat RTT 20쌍 median 13.0 / p95 24.1 / max 35.1 ms다(`origin/agent/P1-001C-1`의 `context/evidence/P1-001C/two_mac_wss/two_mac_wss_run.md`). <!-- P1-001C merge 뒤 갱신 -->

## ADR-029 결정 7의 점검
| | 요구 | 지금 | 판정 |
|---|---|---|---|
| (가) | 필수 task마다 `DONE`, `delivery`의 `merged`·`main_verified`가 근거와 함께 `YES` | P1-004B(#30, main `5e8a496`)·P1-006(#34, `5d13406`)·P1-004C(#35, `37df047`)는 감사 도구가 `MERGED_INTO_MAIN`이지만 기록은 `IN_REVIEW`, `merged: NO`, `main_verified: NO`다. P1-002C(#32, `7534096`)도 같고 감사 도구는 `NOT_VERIFIED`다. P1-001C는 PR #42가 열려 있고 기록은 `TODO`다 | 미충족 <!-- P1-001C merge 뒤 갱신 --> |
| (나) | `scripts/pr-audit.py` exit 0, 또는 `NOT_VERIFIED`마다 따로 확인한 기록 | 2026-12-22 `git fetch origin` 뒤 exit 1. #24·#26 `NOT_VERIFIED`(base branch로 merge: 그 내용은 #29·#34로 main에 있다고 기록되어 있다), #25 `CLOSED_UNRESOLVED`(`context/audits/CLOSED_UNMERGED.json`에 기록 없음), #32 `NOT_VERIFIED`("the merge commit does not replace exactly what the head commit replaces") | 미충족 |
| (다) | revert commit과 그 뒤의 commit을 읽어 되돌린 것이 없다는 기록 | 도구가 나열한 revert commit은 없다. 필수 task의 파일을 건드린 그 뒤의 commit은 이 초안에서 읽지 않았다 | 미확인 |
| (라) | gate 수용 기준을 main의 끝 commit에서 실행한 결과와 그 run | `30e43af`의 run 51083252602 성공(job 결과만 보았다). 제품 code가 같은 `8c99c90`의 run 51078371585는 성공이고 그 통합 job의 로그에서 gatesmoke·configrepo package `ok`를 보았다 | 확정 때 다시 본다 <!-- P1-001C merge 뒤 갱신 --> |

## P1에서 도입·진전된 정책의 수용시험
상태 값은 지금 `docs/TRACEABILITY.csv`와 `evals/CASES.json`의 값이다. 이 초안은 둘을 바꾸지 않았다. "제안"은 사람이 정한다.

| 정책 / AT (First phase) | 지금 상태 | 수용 기준 | 증명된 것 | 증명되지 않은 것 | 제안 |
|---|---|---|---|---|---|
| POL-002 / AT-002 (P1) | PARTIAL | 로컬 설치와 별도 Worker 연결, 설정 기반 배포 검증 | Compose 배포와 native Worker 둘(P1-006). hosted Linux의 job `linux amd64 (compose)`(run 51078371585). 두 Mac 실행은 `make dev-up`의 Compose stack에 다른 PC의 Worker를 붙였다 | Linux host 실기기의 배포, 운영 환경 | `remaining`의 "self-hosted CI와 실제 2대 검증 대기"는 낡았다: 고칠 것을 제안. PASSED 여부는 사람 |
| POL-004 / AT-004 (P1) | PARTIAL | NAT 뒤 연결 및 재연결; 인증서 폐기 후 접속 실패 (CSV는 P1-001D의 replay·갱신·pin 전달을 덧붙였다) | 폐기 후 거부(P1-001A/B, 두 Mac e), 재연결(P1-001B, 두 Mac d), replay·갱신·pin 전달(P1-001D: `TestUpdatesReplayOverTheStream`, `TestWorkerRenewsAndFollowsTheGateway`, `TestRenewal`). WSS fallback은 main에 없다 | 실제 NAT(터널만), 7일을 실제 시계로 넘긴 갱신, 실제 Keychain, Linux·Windows Worker 실행, WSS | PARTIAL 유지. `evidence`에 P1-001D와 두 Mac 실행을 더하고 `remaining`에서 끝난 것(P1-001D, Linux binary 실행의 CI 부분)을 빼는 것을 제안 <!-- P1-001C merge 뒤 갱신 --> |
| POL-008 / AT-008 (P1) | PARTIAL | 두 PC 양방향 변경 비교 및 충돌 표시, 동일 revision 확인 | P1-002·003A–D·004E의 test, 두 Mac 실행 b·c·d(양방향, 충돌, 같은 revision의 hash) | 실제 Runtime 설정으로의 변환(P2 adapter), Linux·Windows | PARTIAL 유지. `remaining`의 "실제 두 PC에서의 실행"은 macOS 두 대로 채워졌다: 갱신 제안 |
| POL-023 / AT-023 (P1) | PARTIAL | 작업 이벤트 재접속 재생 및 승인/중단 UI | 서버 재생(P1-004A), 브라우저 재생(P1-004D, Chromium) | 승인/중단 UI(P3), Firefox·Safari | 그대로 |
| POL-024 / AT-024 (P1) | PARTIAL | Trace로 실행-판단-평가 연결, secret redaction | 감사 hash chain과 trace 기반(P1-004B) | 판단·평가 연결(P3), 전체 경로 redaction | 그대로 |
| POL-025 / AT-025 (P1) | PARTIAL | 복구 실측 RPO/RTO 기록, 파생 리빌드 및 삭제 tombstone 유지 | 복구 훈련과 RPO 상한·RTO(P1-004C), 설정 저장소 삭제의 유지 | 파생 리빌드(P4), 목표와 견줄 수 있는 RPO | 그대로 |
| POL-001 / AT-001 (P0) | PARTIAL | 조직 활성화 시 개인 데이터 비노출 | DB(P0-003)와 API(P1-005B) | 설치·UI 경로 | 그대로 |
| POL-019 / AT-019 (P0) | PARTIAL | 권한 위조·교차 tenant·secret 전송 거부 | 세션·CSRF(P1-005A), tenant 범위와 역할(P1-005B), Worker 인증서(P1-001A), 감사·redaction 일부(P1-004B), 게시의 비밀 검사(P1-002) | 실제 provider 전송 차단(P2), 전 경로 redaction | 그대로 |
| POL-026 / AT-026 (P0) | PARTIAL | 다중 tenant 접근 테스트, 독립 백업 복원 | DB 계층 접근, 설치 전체의 다른 cluster 복원과 격리 대조(P1-004C) | API 경로의 접근 test가 이 항목에 없다, tenant별 내보내기 | 그대로 |
| POL-028 / AT-028 (P0) | PARTIAL | 핵심 모듈의 독립 계약, macOS/Linux 빌드 및 smoke | Linux amd64 CI에서 binary를 띄우는 smoke(gatesmoke, compose, e2e), 계약에서 생성한 code로 gateway·Worker 통신 | Assignment·Cancel·Result 계약의 구현, Linux 실기기 | PARTIAL 유지. `remaining`의 "CI의 Linux amd64 실행 확인"은 run 51078371585로 채워졌다: 갱신 제안 |
| POL-029 / AT-029 (P0) | PARTIAL | Phase gate 미충족 시 다음 단계 착수 금지 | P0 gate 한 번과 이 P1 gate를 절차로 지킨다: ACTIVE_TASKS에 P2 task는 없다 | 자동 강제 장치 | 승인 뒤 `evidence`에 이 보고서를 더하는 것을 제안 |

POL-003(P0, AT-003)은 P1에서 진전이 없다(`NOT_RUN`). POL-030/AT-030은 `PASSED`이고 `make docs-check`가 매번 본다.

## Task별 전달 상태
"리뷰"는 `context/ACTIVE_TASKS.yaml`의 `delivery.review`(없으면 `acceptance_result`)의 요약이다. "GitHub"는 2026-12-22에 `gh pr view`와 `scripts/pr-audit.py`로 본 것이다. **ACTIVE_TASKS의 `status`가 `DONE`이 아닌 것은 DONE으로 적지 않았다.**

| Task | PR | main (감사 도구) | 독립 리뷰 (기록의 요약) | 명시 승인 | ACTIVE_TASKS status |
|---|---|---|---|---|---|
| P1-000 | #8 | `dc3b34a` MERGED_INTO_MAIN | 기록 없음(조사 task) | 사용자 merge, ADR-009 승인(PROJECT_STATUS 18행. ADR-009 상태 줄은 "제안") | DONE |
| P1-005A | #9 | `f64c08c` | 같은 세션의 reviewer agent만(독립 아님) | 사용자 merge, ADR-010 | DONE |
| P1-005B | #10 | `fdd9383` | 같음 | 사용자 merge, ADR-012 | DONE |
| P1-001A | #11 | `443825d` | 같음 | 사용자 merge, ADR-011 | DONE |
| P1-001B | #12, #13 | `682f4b5`, `a9a578e` | 같음 | 사용자 merge, ADR-013 | DONE |
| P1-002 | #14 | `879f753` | 같음 | 사용자 merge, ADR-014 | DONE |
| P1-003A | #15 | `61091c6` | 같음 | 사용자 merge, ADR-015 | DONE |
| P1-003B | #16 | `464bedd` | 같음 | 사용자 merge, ADR-016 | DONE |
| P1-003C | #17 | `835fc6d` | 같음 | 사용자 merge, ADR-017 | DONE |
| P1-004A | #21 | `e996a77` | Codex CLI·새 문맥 Claude 일곱 round, 5–7차 둘 다 high·medium 없음. 통합 commit `ff9fba8`의 둘째 리뷰는 merge 뒤에 했다 | 필요, 받음(2026-12-21) | DONE |
| P1-004D | #23 | `ec57500` | 아홉 round, 8·9차 둘 다 high·medium 없음 | 필요, 받음 | DONE |
| P1-004E | #29 (#24는 base branch로) | `dfdb573` | 범위마다 구현 provider와 다른 reviewer, 마지막 범위 둘 다 PASS | 필요, 받음("다끝났으면 머지도 진행해줘"를 agent가 승인으로 읽은 해석: 기록 그대로) | DONE |
| P1-002B | #28 | `c6d7813` | 3차와 merge·기록 commit에서 둘 다 PASS | 필요, 받음(2026-12-21 밤) | DONE |
| P1-002C | #32 | `7534096` **NOT_VERIFIED** | 1차 둘 다 PASS(low). 수정 commit의 확인은 "PR에 적는다"(기록은 PENDING) | 필요. 기록은 PENDING, 소유자 지시 9의 2절이 "PR #32 — P1-002C 승인", "ADR-030 승인"이라 적었다 | IN_REVIEW |
| P1-004B | #30 (#25는 닫힘) | `5e8a496` MERGED_INTO_MAIN | 리뷰받은 head와 옮긴 diff 둘 다 PASS. 문서 commit의 확인은 "PR에 적는다" | 필요. 기록은 PENDING, main의 기록에서 #30의 명시 승인 원문을 찾지 못했다(지시 9는 #30을 "Merge 및 main 반영 확인" 대상으로만 든다) | IN_REVIEW |
| P1-006 | #34 (#26은 base branch로) | `5d13406` MERGED_INTO_MAIN | 리뷰받은 head·옮긴 diff·merge 둘 다 PASS. main을 합치며 손으로 푼 workflow의 1차 확인은 둘 다 FAIL(기록의 문제), 고친 commit의 판정은 "PR에 적는다"(기록은 PENDING) | 필요, 받음(지시 9의 3절) | IN_REVIEW |
| P1-004C | #35 | `37df047` MERGED_INTO_MAIN | 리뷰받은 head·옮긴 diff·merge 둘 다 PASS. job을 더한 commit은 둘 다 FAIL(M1: 승인 범위 밖의 workflow), 그 job을 뺀 commit의 확인은 "PR에 적는다"(기록은 PENDING) | 필요, 받음(지시 9의 4절, ADR-026 1–10) | IN_REVIEW |
| P1-003D | #43 | `9bac5d1` | 5차 `33dc83f`에서 Codex CLI·새 문맥 Claude PASS | 필요 없다고 판단(orchestrator, 두 reviewer 동의). 조건부 merge | DONE |
| P1-001D | #38 | `8c99c90` | 8차 `581b048`, 9차 `bf9a822`, 마지막 `f63e8c1`에서 둘 다 PASS | 필요, 받음(2026-12-22, ADR-031 1–13) | DONE |
| P1-001C | #42 (열림, head `8ff007e`) | 없음 | 2차 `0d65f51`, 3차 `9833e11`, `b4e6832`·`5f52ad9`에서 둘 다 PASS(PR 설명). `deb4e67`의 tree가 `5f52ad9`와 같다고 PR이 적었다. `8ff007e`(main `30e43af`를 합침)의 확인은 PR 설명에서 찾지 못했다. CI는 작성 때 진행 중(compose·go 성공, 셋 진행) | 필요(ADR-033 1–3), 요청함, 아직 | TODO(기록이 낡았다: PR이 있다) <!-- P1-001C merge 뒤 갱신 --> |
| P1-004F, G, H | 없음 | 없음 | — | 제안(승인 전) | TODO |
| P1-004I, J | 없음 | 없음 | — | 제안(승인 전, 지시 9가 승인 범위에서 뺐다) | TODO |
| P1-006A–E | 없음 | 없음 | — | 제안(승인 전) | TODO |
| P1-GATE | #39, #41, #44 (준비) | `6da7b0a`, `2223657`, `30e43af` | 셋 다 두 reviewer PASS 뒤 merge | gate 자체는 사람 승인 | IN_PROGRESS |

P1 task는 아니지만 P1 동안 main에 들어간 운영 task: OPS-001–003(DONE), OPS-004(#27·#33, 기록은 `IN_REVIEW`), OPS-006(#31, 기록은 `IN_REVIEW`), OPS-007(#36 main `5ad04ab`. ACTIVE_TASKS에 항목이 없다. 후속 #37은 열림), OPS-005(PR 없음, `IN_PROGRESS`). #40은 test 하나의 수정이다(`dcb73fb`).

## P1-001C가 gate의 필수인가
- P1 계획의 gate 항목 표(27–36행)는 P1-001C를 어느 항목에도 두지 않는다.
- 그러나 P1 계획의 task 표(59행)에 P1-001C가 있고 완료 기준은 "두 전송 방식이 같은 계약 테스트를 통과"다. 결정 D3(71행): "POL-004는 P1에 넣었다 … P2 이후로 미루려면 정책 변경 승인이 필요하다."
- `policies/POLICY_REGISTRY.yaml`의 POL-004: requirement "Worker outbound mTLS 스트림, LAN/VPN/원격; 인증된 WS fallback", first_phase P1. acceptance("NAT 뒤 연결 및 재연결; 인증서 폐기 후 접속 실패")에는 WSS가 없다. [WORKER 명세](../../docs/specifications/WORKER.md) 6행의 수용에는 "WSS 계약 동일성"이 있다. [TASK_CATALOG](../../docs/TASK_CATALOG.md) 15행은 P1-001을 A·B·C로 나눴다.
- `context/ACTIVE_TASKS.yaml`의 P1-GATE는 `depends_on: ["P1-004C", "P1-001C"]`다.
- 판단: gate 항목 여덟의 증거로는 필요 없지만 **P1의 완료 조건이다.** 빼려면 POL-004의 도입 Phase를 바꾸는 정책 변경 승인이 필요하다(결정 3).

## 사람이 정할 것

### 1. PRD 22행의 "설정 변경 이벤트"는 revision의 게시인가, 사용자의 편집인가
[PRD](../../docs/PRD.md) 22행: "설정 변경 이벤트 30초 이내 온라인 Worker 수렴(충돌 제외). 동일 논리 revision 100%." (20–27행의 비기능 목표는 "제안, P0 승인"이다.)

- **설계** (`internal/worker/configsync/sync.go`를 읽었다): Worker는 연결 뒤 바로 보고 그 뒤 매 순회마다 `DefaultInterval = 15 * time.Second`(133행)에 0.8–1.2를 곱한 시간(297–298행)을 쉰다. 개인 scope의 변경은 앞 순회와 같은 변경일 때만 게시한다(516–520행: `stable := s.seen[sc.ID] == quiet && !lc.moving`). 그래서 편집 → 게시에 조회 두 번(약 12–36 s), 게시 → 다른 Worker에 그쪽의 다음 조회(길어야 약 18 s)와 적용이 든다: 편집 → 다른 PC는 조회 대기만으로 약 12–54 s다. 주기는 CLI로 바꿀 수 없다(증거 README, `cmd/worker/main.go`).
- **잰 값**: 게시 기준(서버 시각) 두 Mac 실행 2에서 5.4–16.0 s, 실행 1에서 1.8–8.0 s, 단일 host smoke의 제품 주기 5.5–17.4 s: **모두 30 s 안**. 편집 기준 두 Mac 35.6·37.2·53.9 s(53.9 s는 게시가 한 번 거절당한 표본), smoke의 상한 35.2·47.4 s: **모두 30 s를 넘었다.** 표본은 작다.
- 제품 안의 "이벤트"는 게시 트랜잭션에서 남는 event다(증거 README가 `internal/configrepo/service.go` 495–498행을 가리킨다).

| 선택지 | 비용 | 위험 |
|---|---|---|
| A. 게시 기준으로 명세를 분명히 한다(PRD 22행에 "revision 게시부터"를 적고, 편집 → 다른 PC는 별도 측정치로 둔다) | 문서 한 줄과 승인. 지금 잰 값으로 충족 | 사용자가 느끼는 시간(고친 뒤 다른 PC)은 30 s를 보장하지 않는다(지금 최대 약 54 s + 처리) |
| B. 편집 기준으로 두고 주기를 줄이는 후속 task | 주기만 줄이면 조회 대기의 상한이 약 3.6 × 주기라 30 s를 보장하려면 주기를 약 7–8 s 이하로(처리 시간을 빼면 더 짧게) 줄여야 한다: Control Plane 조회가 두 배 넘게 는다. 다른 길(파일 감시, 서버가 head를 stream으로 알리기)은 설계 변경이고 승인된 ADR-015·016을 바꾼다 | 부하와 배터리, "쓰는 중인 파일을 반쯤 보내지 않는다"(ADR-016)와의 균형, 일정 |
| C. 목표를 바꾼다(예: 편집 기준 60 s) | PRD 변경 승인 | 목표가 약해진다. 지금 설계의 상한(약 54 s)에 겨우 맞춘 숫자가 된다 |

**권고: A.** 근거: 제품이 "설정 변경 이벤트"로 남기는 것은 게시이고, 그 기준의 잰 값이 모두 목표 안이다. 같은 변경을 두 번 본 뒤 게시하는 것은 반쯤 쓴 파일을 보내지 않으려고 승인된 설계다(ADR-016). 편집 → 다른 PC의 시간은 숨기지 않고 별도 수치(잰 값과 설계상 상한)로 PRD에 적고, 그 시간을 줄이는 것은 P1 뒤의 backlog 제안으로 둔다. PRD를 바꾸는 것은 사람 승인이다.

### 2. Linux·Windows Worker의 실제 기기 smoke가 없는 것을 받아들이는가 (D2)
- D2(2026-12-19)의 답은 "두 번째 PC는 macOS. Linux Worker의 실제 기기 smoke는 없다"였다.
- 있는 것: hosted Linux amd64 runner에서 Worker 둘을 띄우는 gatesmoke와 Compose smoke(run 51078371585), e2e의 Linux binary. 없는 것: Linux 실기기, Windows의 실행(P1-001C branch에서 `GOOS=windows` build·vet만, ADR-013 한계 16: Windows Worker는 고려하지 않았다).
- 선택지: (가) 받아들이고 한계로 적는다, (나) Linux 실기기 smoke를 gate 조건으로 더한다(장비가 없다), (다) 다음 gate에서 다시 본다.
- **권고: (가)**, 그리고 Linux 실기기는 장비가 생기면 하는 backlog로 둔다. 근거: D2에서 이미 답을 받았고, AT-028의 "Linux smoke"는 CI의 실행으로 일부 채워졌다. Windows는 P1의 정책(AT-028: macOS/Linux)이 요구하지 않는다.

### 3. P1-001C를 gate 전에 넣는가
- 위 "P1-001C가 gate의 필수인가"대로 P1의 완료 조건이다.
- 선택지: (가) PR #42를 승인(ADR-033 "승인받는 것" 1–3: 새 의존성 `github.com/coder/websocket v1.8.17`, 공개 Worker 전송 계약의 추가, 인증·session 경계)하고 merge한 뒤 gate를 확정한다, (나) POL-004의 WSS 부분을 P2 이후로 미루는 정책 변경을 승인한다.
- **권고: (가).** 근거: 리뷰 둘이 PASS이고 두 Mac에서 WSS·auto·fallback·폐기를 실제로 돌렸다(branch의 증거). (나)는 정책 변경이라 비용이 더 크다. 다만 (가)에서도 `8ff007e`의 확인과 그 CI를 먼저 본다. <!-- P1-001C merge 뒤 갱신 -->

### 4. 후속 제안의 분류 (P2 전에 / backlog)
| 항목 | 근거 | 제안 |
|---|---|---|
| ACTIVE_TASKS의 P1-004B·P1-006·P1-004C·P1-002C 기록(`merged`·`main_verified`·최종 리뷰·CI, `status`) | ADR-029 결정 7(가). GitHub와 감사 도구는 merge를 보인다 | **P2 전(gate 전)** |
| 감사 도구 exit 1: #24·#26·#32 `NOT_VERIFIED`, #25 `CLOSED_UNRESOLVED` | ADR-029 결정 5·7(나). #25의 기록은 #30이 main에 들어간 뒤에 넣는다고 했다(HANDOFF 25행) | **P2 전(gate 전)** |
| P1-001C(#42) | 결정 3 | **P2 전(gate 전)** |
| main의 증거 파일에 남은 home 절대 경로: `context/evidence/` 아래 22개 파일(P1-001D 7, P1-004C 7, P1-002C 3, P1-004E 2, P1-002·P1-002B·P1-004A 1씩) | 공개 저장소. P1-001C는 자기 증거를 가렸다 | **P2 전**: 문서만 고친다. 이력에는 남는다(force push 금지) |
| OPS-007의 self-hosted runner 등록 둘(지울지, 위험을 받아들일지) | PR #37 설명 "주인의 결정이 필요한 것". 리뷰의 H1이 이 결정 없이 닫히지 않는다 | **P2 전**(보안 경계, 사람 결정) |
| ADR-020 C1(셋째 provider: Gemini CLI / Antigravity CLI), C2(Orchestrator가 provider를 실행하는 길), C5(main의 보호 규칙) | ADR-020 "확인이 필요한 것". P2가 provider 실행을 검증한다 | **P2 전**(P2 계획에 필요) |
| ADR-020 C3, C4, C6, C8 | 같음 | backlog(P3·P4 전) |
| ADR의 상태 줄이 승인 기록과 어긋남: ADR-009("제안"), ADR-021·ADR-030·ADR-031("제안") | PROJECT_STATUS 18행, P1-004D·P1-001D의 `delivery.approval`, 지시 9의 2절 | P2 전(문서만) |
| P1-003D의 열린 low L6·L8 | 진단 문구. 거절은 맞다(P1-003D 증거 29행) | backlog |
| 도는 Worker의 설정 follower(`configsync.New`)가 상대 경로 guard를 지나지 않음(`run --state-dir`, link를 거친 작업 directory의 `..`) | P1-003D 증거 251행, main의 알려진 한계 | backlog |
| `gitexec.OK`가 git의 exit 128을 "없다"로 돌려줌 | HANDOFF 17행, P1-003D 증거 266행 | backlog |
| dev Compose(`make dev-up`)에 `--gateway-wss`를 켤 길이 없음 | P1-001C branch의 두 Mac WSS 기록 관찰 3 | P1-001C merge 뒤 backlog <!-- P1-001C merge 뒤 갱신 --> |
| P1-004I(복구 절차와 훈련의 충실도), P1-004J(backup inventory와 검사의 강화) | 지시 9가 승인 범위에서 뺐다 | backlog(실제 운영 data를 두기 전) |
| P1-006A–D(Compose reader의 정밀도, suite 변형, Docker Desktop `/host_mnt`, Docker 정리), P1-006E(Linux CI의 Compose smoke) | ACTIVE_TASKS 제안 | backlog. P1-006E는 지금의 job `linux amd64 (compose)`와 겹치는지 먼저 본다 |
| P1-004F–H(등록 자격 증명, CLI 출력, 설정 저장소 복구 runbook) | ACTIVE_TASKS 제안 | backlog |
| OPS-005(쌓은 PR의 재발 방지) | 9차 리뷰 둘 다 FAIL, PR 없음 | backlog |
| 이미 push된 commit의 author e-mail에 local 계정·host 이름 | P1-003D 증거 6행(branch의 commit 다섯, squash라 main에 없다). main의 첫 commit `21cb083`에도 noreply가 아닌 주소가 하나 있다(`git log origin/main --format=%ae`) | 받아들인다(force push 금지). 기록만 |

### 5. 그 밖에 사람의 결정이 필요한 것
1. **P1-004B(#30)의 명시 승인.** `delivery.approval`은 PENDING이고 main의 기록에서 승인 원문을 찾지 못했다. #30은 저장소 소유자의 계정으로 merge되었다(GitHub `mergedBy`: agent도 같은 계정을 쓰므로 누가 눌렀는지는 이것으로 가릴 수 없다). 승인했는지 사람이 확인해 주어야 기록을 `YES`로 채울 수 있다.
2. **PRD 27행의 메모리 목표**(Mac mini M4 16 GB에서 Control Plane/DB/Web 합산 idle 4 GB 이하). 이 측정은 없다(위 표: process 하나의 한 시점 RSS, DB 없음). gate의 "memory 측정"이 이것까지 뜻하는지 정해 주어야 한다. 권고: P1 gate는 지금의 측정으로 받고, 합산 idle 측정은 Compose stack에서 하는 작은 backlog로 둔다.
3. **두 번째 Mac에서의 Control Plane RSS 157.0·88.6 MiB**(실행 5·6). 첫 Mac의 3–6배다. 결함인지 보지 않았다. 조사할지 정해 주어야 한다. 권고: backlog(목표 4 GB에 비해 작다).
4. **"실제 두 PC"의 연결 방식.** 두 실행 모두 SSH 역방향 터널로 두 번째 Mac의 loopback에 gateway를 붙였다. Worker의 outbound mTLS가 실제 LAN·NAT를 지나는 것은 보지 않았다. 이것으로 AT-004의 "NAT 뒤 연결"을 갈음할지 정해 주어야 한다. 권고: 갈음하지 않는다(AT-004는 PARTIAL 유지).

## 한계와 미검증
증거 README들의 "미검증"을 모았다.
- **망**: 실제 NAT·LAN·방화벽, HTTP/2를 막는 실제 중간 장비(P1-001C는 loopback relay로 흉내 냈다). 두 Mac은 SSH 터널이다.
- **기기와 OS**: Linux 실기기, Windows 실행, 실제 Keychain·Secret Service(두 Mac 실행은 file key store), 실제 홈 directory(Worker 전용 directory만 쓴다: D15).
- **시간**: 장시간 실행(두 Mac 실행 2의 A는 약 7분 돌았다), 7일을 실제 시계로 넘긴 인증서 갱신(15·30초 수명과 시계 주입으로만), 부하 아래의 장기 안정성.
- **크기**: 큰 revision과 많은 파일(fixture는 파일 셋 이하, 복구 훈련은 tenant 3·revision 3), 많은 Worker(최대 둘).
- **목표 측정**: PRD 20행의 제어 API p95 500 ms와 이벤트 반영 p95 2 s, 27행의 합산 idle 메모리, 22행(결정 1). heartbeat RTT의 두 PC 표본은 1–2쌍이다. 시계 동기(NTP)는 확인하지 않았다(SSH 왕복으로 차이를 쟀다).
- **복구**: RPO는 목표와 견줄 수 없는 훈련 간격이다. tenant별 내보내기·복원, 오프사이트 사본, 장비 확보를 포함한 RTO는 없다(AT-025·AT-026).
- **화면**: 두 Mac 실행은 브라우저를 쓰지 않았다(curl). 브라우저 test는 Chromium 하나다(AT-023).
- **두 Mac 실행 2에서 하지 않은 것**: `config resolve --theirs`, 충돌 없는 쪽의 diff, link를 거친 작업 directory의 상대 경로, Control Plane의 상대 `--config-dir`, REST 409, `config.rejected` 감사, `/settings/sync` 화면.
- **재현성**: smoke 실행 1의 test는 어느 commit에도 없다. 수정 뒤 제품 주기의 긴 smoke는 두 번째 Mac에서 한 번(실행 6)이다.
- **검증의 독립성**: 실행과 측정은 모두 작성 쪽이 했다. P1-000–P1-003C는 독립 리뷰가 없었다. 수용시험은 모두 `verified_by: self`다.

## Development Transition과의 관계
- P1 gate의 승인은 P2 진입의 사람 승인이다(AGENTS.md, POL-029). **P2로 넘어가지 않았다**: P2 task는 없고 만들지 않았다.
- [Development Transition Gate](../../docs/DEVELOPMENT_TRANSITION.md)의 조건 열 개(TG-01–TG-10)는 P3가 끝날 때 검증하는 것이다(그 문서 3행: "조건 열 개 모두 NOT_RUN. P3가 끝날 때 검증한다"). P1 gate는 그것을 판정하지 않는다.

## gate 전에 남은 일 (작성 쪽이 할 수 있는 것)
1. P1-001C: 승인과 merge 뒤 이 보고서에서 "P1-001C merge 뒤 갱신" HTML 주석이 달린 자리를 고친다. <!-- P1-001C merge 뒤 갱신 -->
2. ADR-029 결정 7(가)–(라): 네 task의 `delivery`와 `status`, `CLOSED_UNMERGED.json`의 #25, `NOT_VERIFIED` 셋의 따로 확인한 기록, 그 뒤 commit의 대조, main 끝 commit의 CI.
3. 결정 1–5의 답을 받아 이 보고서와 `docs/TRACEABILITY.csv`·`evals/CASES.json`(사람이 고른 것만)을 고친다.

## 기록끼리 어긋나는 것 (이 초안에서 고치지 않았다)
- `context/ACTIVE_TASKS.yaml`: P1-004B·P1-006·P1-004C·P1-002C가 `IN_REVIEW`이고 `merged: NO`인데 GitHub와 감사 도구는 main에 있다고 한다. OPS-006(#31 merge)도 `IN_REVIEW`다(OPS-004가 merge 뒤에도 `IN_REVIEW`인 것은 의도한 것이다: PROJECT_STATUS 87행, 리뷰가 통과하지 않았다). P1-001C는 `TODO`, note는 "P1에서 할지 사용자 결정 필요"인데 PR #42가 열려 있다. OPS-007 항목이 없다. P1-003C의 `acceptance_result`는 "ADR-017은 제안 상태"라 하는데 merged와 PROJECT_STATUS는 승인이라 한다.
- `context/PROJECT_STATUS.md` 88–93행: P1-004B·P1-002C·P1-006·P1-004C를 "IN_REVIEW"로 적는다. 그 뒤 merge를 적은 것은 P1-006(93행)과 P1-004B(94행, P1-001D 줄 안의 한 문장)뿐이다. P1-004C는 93행에 승인과 CI만 있고, P1-002C의 merge는 적혀 있지 않다.
- `context/HANDOFF.md` 22–40행: P1-004B·P1-006·P1-004C를 "DONE이 아니다", PR "열려 있다"로 적는다(6행은 #30의 merge를 적는다). 49행은 P1-002C의 PR #32가 열려 있다고 적는다.
- ADR 상태 줄: ADR-009·ADR-021·ADR-030·ADR-031이 "제안"인데 다른 기록은 승인이라 한다(결정 4의 표).
- `context/evidence/P1-GATE/README.md` 42행의 RSS 범위는 "(실행 1–3)"이라 적혀 있어 틀리지는 않지만, 실행 4–6(Control Plane 29.7, 157.0, 88.6 MiB)을 요약하지 않는다.
- `evals/CASES.json`의 AT-002 `remaining`("self-hosted CI … 대기")과 AT-028 `remaining`("CI의 Linux amd64 실행 확인")은 지금의 hosted CI와 맞지 않는다.
- 소유자 지시 6(`context/audits/2026-12-22_OWNER_INSTRUCTION_6.md`)은 PR #37 설명이 근거로 들지만 main의 `context/audits/`에 없다.

## 비용
AI API 0. GitHub Actions는 hosted runner의 무료 범위 안이라고 기록되어 있다(ADR-032). P1 전체의 합계는 집계하지 않았다. ROADMAP의 P1 추정(3–4주)은 고치지 않았다.

## 사용자 결정
아직 없다.
