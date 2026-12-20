# P1-002 증거

- Task: P1-002 Git 버전 저장소와 manifest CAS · 결정: [ADR-014](../../../docs/adr/ADR-014.md) (2026-12-20 승인, PR #14 merge `879f753`) · 날짜: 2026-12-20
- 환경: macOS arm64, Go 1.27.5, PostgreSQL 18.7 (digest 고정 container), git 2.56.1, gitleaks 8.30.1, oasdiff v1.46.0, OpenSSL(smoke에서 서명 검증). Linux 실행은 Debian 13 container(arm64, uid 1000, git 2.47.3, gitleaks 8.30.1을 linux/arm64로 build).
- 모든 검증은 구현한 같은 세션이 했다. **독립 검증이 아니다.** reviewer agent도 이 세션이 띄운 것이다.
- 이 directory의 출력에는 passphrase, 세션 cookie, private key, DB password, 시험용 token이 없다. smoke 출력은 UUID·시각·key id·commit id·임시 경로를 가렸다. 시험용 token은 실행할 때마다 새로 만들고 출력하지 않는다.

## 수용 기준과 증거
| 기준 | 증명한 테스트 | 계층 |
|---|---|---|
| expected parent 불일치 409 | `TestPublishIsCompareAndSwap`(옛 head를 기대하는 게시, head 위에 지었지만 다른 head를 기대하는 게시, 없는 revision을 기대하는 게시: 모두 `ErrParentMismatch`, head는 그대로), `TestConcurrentPublishHasOneWinner`(같은 부모 위에 6개가 동시에: 하나만 들어간다), `TestRevisionsBuildOnTheHead`(head 위에 짓지 않은 commit은 올릴 때 거부), `TestPublishConfig`·`TestConfigErrors`(409 `parent_mismatch`), `TestRevisionsAreImmutableInTheDatabase`(SQL로도 번호를 건너뛰거나 가르거나 고치거나 지울 수 없다), smoke 5번(두 "PC": 늦은 쪽 409 두 번, 다시 읽어 지은 뒤 seq 3) | service + DB, store, handler, DB, binary |
| 비밀·기기 경로가 든 revision 거부 | `TestReceiveRefuses`(30개가 넘는 사례: 비밀, 기기 경로 셋, text 아님, 숨김 파일, 비밀·세션 파일 이름, 실행 파일, symlink, 크기, manifest 불일치), `TestGitleaksRefusesSecretsHoweverTheyAreDressed`(실제 gitleaks: `gitleaks:allow` 주석, `package-lock.json`·`go.sum`·`vendor/`·svg 같은 gitleaks가 건너뛰는 이름, private key block), `TestGitleaksRefusesASecretInTheCommitMessage`, `TestTheScanRunsTwice`, `TestDevicePaths`(잡는 형식 19개, 잡지 않는 형식 14개), `TestAScanThatFailsAcceptsNothing`·`TestGitleaksThatMisbehaves`(검사가 실패하면 받아들이지 않는다), `TestOpenRefusesAGitleaksThatDoesNotWork`(잡지 못하는 gitleaks로는 서버가 뜨지 않는다), `TestUploadRefusesAndAudits`(거부 응답·감사 기록에 내용이 없다), smoke 6번(token이 log·감사·idempotency·저장소 어디에도 0건) | store, 실제 gitleaks, service + DB, binary |
| manifest hash·서명 검증 | `TestReceiveRefuses`의 manifest 사례 10개, `TestManifestReadsOneWay`(두 번 나온 이름, 대소문자, null), `TestPublishRefuses`(`manifestHash`가 다르면 422, 모르는 commit 422, 규칙 버전이 바뀌면 422), `TestRecordText`(서명하는 text의 형식 고정), `TestASignatureCoversEveryField`(아홉 필드 각각을 바꾸면 검증 실패), `TestPublishSignsAndRecords`(DB의 revision을 key 파일의 public key로 검증, key 교체 뒤에도), `TestSigningKeyFiles`, smoke 4·8번(응답의 필드로 text를 다시 만들어 **OpenSSL로** 검증: 옛 key의 revision 넷과 새 key의 revision 하나) | store, signing, service + DB, binary |
| scope와 권한 | `TestWhoMayReadAndPublish`(member는 공용 scope에 게시하지 못한다, 남의 개인 scope는 404, owner도 SQL로 구성원의 개인 scope를 읽지 못한다, 빠진 구성원·강등된 admin), `TestScopesAreMadeOnFirstUse`, `TestCanPublish`, `TestRolePolicy` | service + DB (RLS), authz |
| 올린 Git 데이터가 서버를 해치지 못한다 | `TestInspectPack`(25 사례)·`TestReceiveRefusesAPackThatUnpacksToTooMuch`(1 KB pack이 GiB를 요구하는 delta), `TestReceiveRefusesATagAsTheTip`·`TestIsCommit`, `TestReceiveRefusesAnEmptyDirectory`, `TestReceiveRefusesAFileModeGitWouldTidy`, `TestReceiveRefusesWhatIsNotOneCommit`, `TestWhatWaitsIsNoLargerThanTheRevision`·`TestPromoteTakesOnlyWhatTheCommitReaches`, `TestStagingIsBounded`, `TestReceiveWaitsItsTurn`, `TestReceiveOfAnUploadThatLingers`, `TestGitIgnoresTheEnvironment`, smoke 6·7·9번(`git fsck --strict` 문제 0, hook 0개, 43초 걸린 upload 201) | pack reader, store, binary |
| 계약 | `api/contract_test.go`(`TestOpenAPIConfig` 등), `internal/controlplane/contract_test.go`(응답을 schema로 검증, 구현된 operation 18개), `make contract-breaking` | 계약 |

두 "PC"는 같은 PC의 git 작업 directory 둘이다. Worker가 revision을 내려받아 적용하는 코드는 없다(P1-003). 그래서 AT-008은 `PARTIAL`이다.

## 실행한 명령과 결과
| 명령 | 결과 | 출력 |
|---|---|---|
| `mise exec -- make check` | exit 0 (validator: 22 NOT_RUN, 7 PARTIAL, 1 PASSED. vacuum 100/100) | [make_check_local.txt](make_check_local.txt) |
| `mise exec -- make test-integration` | exit 0 | [test_integration_local.txt](test_integration_local.txt) |
| `TZ=Asia/Seoul GO=go mise exec -- scripts/test-integration.sh -race` | exit 0 | [race_integration_local.txt](race_integration_local.txt) |
| `mise exec -- make contract-breaking` (base `origin/main`) | exit 0, 깨는 변경 없음 | [contract_breaking_local.txt](contract_breaking_local.txt) |
| 변형 검사 (보호 조건을 하나씩 망가뜨림) | 단위 50개, DB 12개 모두 검출. 원본 복원 확인 | [mutation_check.txt](mutation_check.txt) |
| 실제 binary smoke (`config init` → serve → git client 둘이 올리고 게시 → 거부 사례 → 느린 upload → key 교체 → 저장소와 DB 대조) | exit 0 | [smoke_local.txt](smoke_local.txt) |
| Linux container에서 테스트 binary 반복 | 모두 통과 (아래) | [linux_container.txt](linux_container.txt) |
| CI run 50539446978 (commit `34d9c8a`, PR #14) | Linux amd64 success (`make check`, `make test-integration`, `make contract-breaking`: runner의 git과 mise가 설치한 gitleaks 8.30.1로), macOS arm64 success | GitHub Actions |

모두 검토 지적을 고친 뒤의 최종 소스에서 돌린 결과다.

### 변형 검사가 찾은 테스트 공백
처음 실행에서 35개 중 9개가 살아남았다. 3개는 변형을 잘못 써서 build가 되지 않은 것이었고, 6개는 실제 공백이었다.
- gitleaks의 종료 status를 무시해도 통과 → `TestGitleaksThatMisbehaves`(status와 보고서의 12가지 조합)를 더했다.
- JSON 요청에도 bundle 크기 제한을 적용해도 통과 → 받아들여질 요청을 제한 너머까지 채워 보내는 사례로 바꿨다.
- `expectedParent` 비교를 빼도 통과(commit의 부모 비교가 같은 사례를 잡고 있었다) → head 위에 지은 commit을 다른 head를 기대하며 게시하는 사례를 더했다.
- 남의 개인 scope에 대한 Go의 소유자 검사를 빼도 통과(RLS가 먼저 막는다) → `TestCanPublish`를 더했다.
- 게시 전에 ref를 고치는 코드를 빼도 통과 → 그 코드는 필요가 없었다(게시 뒤의 `SetHead`가 같은 일을 한다). 테스트를 더하는 대신 **코드를 지웠다.**
- "bundle의 모든 객체를 저장소에 넣는다" 변형은 `pack-objects --revs`의 동작상 만들 수 없어 뺐고, 검토 뒤에 "bundle이 가져온 것을 그대로 기다리게 한다" 변형으로 바꿨다(검출).

### 통합 테스트가 찾은 결함
- migration의 순서 `CHECK`가 `parent_seq`가 NULL이면 통과해서, SQL로 번호를 건너뛴 행(`seq = 7`, 부모 없음)을 넣을 수 있었다. `parent_seq IS NOT DISTINCT FROM NULLIF(seq - 1, 0)`으로 고쳤다(`TestRevisionsAreImmutableInTheDatabase`).

### reviewer agent가 재현한 결함 (10건)과 처리
같은 세션이 띄운 agent가 구현을 읽고, 복사본에서 공격을 만들어 돌렸다. 아래는 모두 재현된 것이다(6번의 DB 쪽만 읽어서 확인).

| # | 심각도 | 지적 | 처리 |
|---|---|---|---|
| 1 | high | annotated tag를 tip으로 올리면 commit만 검사받고 tag(비밀이 든 message)는 검사 없이 저장·서명 대상이 된다 | 고침: pack에 tag 객체가 있으면 거부, tip은 commit 객체 자체여야 한다. `TestReceiveRefusesATagAsTheTip`, `TestIsCommit`, `TestInspectPack` |
| 2 | medium | 빈 directory의 이름은 어느 규칙도 보지 못한다(token, `.ssh`, 제어 문자) | 고침: `tree.empty`. `TestReceiveRefusesAnEmptyDirectory` |
| 3 | high | 1 KB bundle의 delta가 `git index-pack`에 4 GiB를 쓰게 한다 | 고침: pack을 git보다 먼저 Go가 읽어 크기를 제한한다. `TestInspectPack`, `TestReceiveRefusesAPackThatUnpacksToTooMuch`, smoke(1,830 byte bundle이 1초 만에 422) |
| 4 | medium | thin pack으로 staging이 10,000배 부푼다, 기다리는 commit 수에 제한이 없다, 다른 scope의 기한 지난 것이 남는다 | 고침: commit이 더하는 객체만 남긴다, scope마다 8개, 모든 scope를 주기적으로 치운다. `TestWhatWaitsIsNoLargerThanTheRevision`, `TestStagingIsBounded` |
| 5 | medium | 30초 넘게 걸려 도착한 upload가 `bundle.invalid`로 거부된다 | 고침: bundle을 먼저 파일로 받는다. `TestReceiveOfAnUploadThatLingers`, smoke 7번(43초) |
| 6 | medium | SQL을 실행하는 member가 공용 scope에 행을 넣어 그 scope를 막는다 | **고치지 않음.** ADR-012의 구조적 한계다(ADR-014 한계 4번, threat model 열린 위험 27번, RECOVERY) |
| 7 | low | `100664` 같은 mode를 git이 `100644`로 보여 줘서 통과한다 | 고침: `--strict`에서 오류로. `TestReceiveRefusesAFileModeGitWouldTidy` |
| 8 | low | 보고서가 8 MiB를 넘거나 commit이 아주 크면 거부가 아니라 503이 된다 | 고침: 보고서를 흐르는 대로 읽는다, 큰 commit은 규칙으로 거부. `TestGitleaksWithMoreFindingsThanItReads`, `TestGitleaksReportWithoutEnd`, `TestReceiveRefusesACommitThatIsTooLarge` |
| 9 | low | 기기 경로 규칙이 앞뒤 문자가 다르면 놓친다(`-I/Users/x`, `/mnt/c/Users/x` 등 11개) | 고침(10개). 소문자 `/users/alice/x`는 API 경로와 구별할 수 없어 남겼다(한계 1번). `TestDevicePaths` |
| 10 | low | manifest를 parser에 따라 다르게 읽을 수 있다(두 번 나온 이름, 대소문자) | 고침. `TestManifestReadsOneWay` |

agent가 확인하지 못한 의심 8건 중: 같은 commit을 동시에 올릴 때의 경합(이름을 정하는 구간에 lock을 뒀다), 시한의 합이 응답 시한을 넘는 것(검사 전체에 2분 시한, 차례를 기다리는 시간에도 상한), 만들다 만 저장소 directory(시작할 때와 주기적으로 지운다)는 고쳤다. gc가 없어 느려지는 것, 게시가 transaction을 잡은 채 git을 실행하는 것은 한계 7·8번에 적었다. gitleaks 규칙 우회와 아주 많은 작은 객체는 조사하지 않았다(객체 수는 50,000개로 제한했다).

### 실제 binary smoke에서 본 것
`bin/controlplane`을 실제로 띄우고 `curl`과 `git`으로 요청했다.
1. `config init`이 0700 directory에 0600 key를 만들고 private key를 출력하지 않는다. 두 번째 `init`은 거부되고 key는 그대로다.
2. `--config-dir` 없이 띄운 서버에서 설정 API는 404다. gitleaks가 PATH에 없으면, 그리고 아무것도 찾지 못하는 gitleaks이면 서버가 시작하지 않는다.
3. scope 둘이 보인다. 세션 없는 upload는 401이다.
4. 첫 PC가 올리고(201) 게시한다(202, seq 1). 응답의 서명을 OpenSSL이 검증한다. 같은 key로 다시 보내면 같은 revision이 `Idempotency-Replayed`와 함께 온다.
5. **두 PC가 revision 1 위에서 각자 고친다.** 먼저 게시한 쪽이 seq 2가 된다. 늦은 쪽의 게시는 409 `parent_mismatch`, 다시 올리기도 409. head를 다시 읽어 그 위에 지은 뒤에는 seq 3이 된다.
6. 거부: 설정 파일의 token, `gitleaks:allow` 주석을 단 token, `package-lock.json`의 token, commit message의 token, 기기 경로, `auth.json`, session 기록, 숨김 파일, 실행 파일, symlink, binary, commit 둘, manifest 없음, tag tip, 빈 directory, mode 100664, delta bomb, pack 뒤의 byte, 이름이 두 번 나온 manifest, 17 MiB(413), bundle이 아닌 것. 그 뒤 revision은 그대로 3개이고, 만든 token은 서버 log·감사 기록·idempotency 기록·저장소 어디에도 없다.
7. 60 KiB/s로 43초 걸린 upload(서버의 읽기 시한 15초와 git 명령 시한 30초보다 길다)가 201이다.
8. `rotate-key` 뒤 새 revision은 새 key로, 옛 revision 넷은 옛 public key로 OpenSSL이 검증한다.
9. 저장소: commit 5개가 한 줄, `git fsck --strict` 문제 0, 실행될 hook 0개. DB: revision 5개가 `1← 2←1 3←2 4←3 5←4`. 애플리케이션 role의 `UPDATE`·`DELETE`는 권한 오류다. 서버 log에 cookie·passphrase·private key 0건, ERROR 줄 0개.

### Linux container
`CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go test -c`로 만든 테스트 binary를 Debian 13 container(git 2.47.3)에서 uid 1000으로 돌렸다. DB가 필요한 것은 같은 network의 PostgreSQL 18.7 container에 붙였다.
- 처음 실행에서 `internal/tenant` 통합 테스트를 `-test.count=2`로 돌린 것이 실패했다. 그 package의 테스트는 process마다 DB 하나를 같이 쓰므로 두 번째 반복에서 이름이 겹친다(이 task 이전부터 그렇다). 한 번 실행은 통과한다. 제품과 무관하고 고치지 않았다.

## 하지 않은 것
- 두 PC, Worker를 통한 올리기·내려받기·적용(P1-003).
- 실제 Linux host에서의 서버 binary smoke(P1-006). Linux는 container 안의 테스트 binary까지다.
- gitleaks 규칙을 우회하는 비밀 형식의 탐색, git·gitleaks 자체의 취약점.
- 아주 큰 저장소(revision 수천 개)에서의 속도.
- 독립된 검토.
