# Bootstrap threat model (P0)

- 상태: P0 기준선(P0-004), P1-005A에서 갱신. 2026-12-19. POL-019 · 원본 명세 [SECURITY](../specifications/SECURITY.md), [TENANT](../specifications/TENANT.md), [WORKER](../specifications/WORKER.md), [RUNTIME](../specifications/RUNTIME.md).
- **지금 구현되어 검증된 통제는 DB의 tenant 격리(P0-003), 계약 규칙 테스트(P0-004), 로컬 로그인과 세션(P1-005A, [ADR-010](../adr/ADR-010.md))이다.** 나머지는 명세에 정한 통제와 그것을 구현·검증할 task의 목록이다. 이 문서는 통제가 있다는 증거가 아니라 무엇을 막아야 하는지와 지금 어디까지 막았는지의 기록이다.
- 갱신: 각 phase gate에서, 그리고 신뢰 경계가 바뀌는 PR에서 고친다. 상태를 "구현"으로 바꾸려면 통과한 테스트를 적는다.

## 보호 대상
| 자산 | 왜 중요한가 |
|---|---|
| tenant 데이터 (project, task, 지식, 감사 기록) | tenant 사이, 그리고 개인 tenant와 조직 사이에 새면 안 된다 (POL-001, POL-026) |
| credential (AI provider 로그인 상태, API key, Worker 인증서 private key, 내부 CA의 private key, DB 비밀번호) | 탈취되면 사용자의 계정과 비용으로 실행된다 |
| 사용자 PC의 실행 권한 | Worker는 사용자 UID로 명령을 실행한다 |
| source code와 비공개 문서 | 외부 AI provider로 나가는 유일한 경로가 통제되어야 한다 |
| 승인과 감사 기록의 무결성 | 고위험 행위의 근거다 |
| 예산 | 유료 호출이 승인 없이 일어나면 안 된다 |

## 신뢰 경계
~~~mermaid
flowchart LR
 B[Browser / Operator<br/>신뢰하지 않음] -->|B1 HTTPS, 세션| G[Control Plane API]
 G -->|B2 application role, RLS| D[(PostgreSQL)]
 G <-->|B3 outbound mTLS stream| W[Worker<br/>사용자 PC]
 W -->|B4 공식 CLI / SDK| A[AI provider<br/>외부]
 W -->|B5 sandbox, worktree| X[Repo · 문서 · MCP tool<br/>신뢰하지 않는 데이터]
 G -->|B6 내부 event| E[Event bus / SSE]
 C[CI · 의존성 · plugin] -.->|B7 공급망| G
~~~
모든 경계의 기본값은 거부다. Browser는 명령 권한을 직접 갖지 않고, Worker가 보낸 신원 값은 서버가 인증서와 대조해 다시 확인한다.

## 위협과 통제
상태 표기 — **구현**: 코드가 있고 테스트가 통과했다. **계약**: API·protocol 계약에 반영되어 있고 계약 테스트가 고정한다(동작하는 서버는 없다). **계획**: 명세에만 있다.

| ID | 위협 | 경계 | 통제 | 상태 | 검증 / 담당 task |
|---|---|---|---|---|---|
| T-01 | 다른 tenant의 행을 읽거나 쓴다 (ID 추측, IDOR) | B1, B2 | 인증된 membership에서 문맥 유도, RLS가 tenant와 구성원 여부 확인, 남의 resource는 404로 동일하게 응답 | DB 구현 · tenant·project API 구현 | `internal/tenant` 통합 테스트, 변형 검사 7건 (P0-003). API: `TestTenantsAndProjectsOverHTTP`, `TestProjectsAreScopedToTheTenant`, `TestScopeComesFromTheSession` (P1-005B). task·event·검색 API는 아직 없다 |
| T-02 | 코드가 요청 값으로 tenant 문맥을 만든다 (confused deputy) | B1, B2 | RLS가 구성원 여부를 다시 확인. 요청 body에 tenant·actor 식별자를 둘 수 없다 | DB 구현 · 계약 | `TestForgedTenantScopeIsDenied`, `TestOpenAPIRequestsCarryNoIdentity` |
| T-03 | 세션을 위조하거나 훔친다 | B1 | 무작위 256 bit token을 HttpOnly·Secure·SameSite=Lax cookie로만 전달, DB에는 hash만, 미사용 30분·최대 12시간, 로그아웃과 reset 때 폐기, 다른 origin의 변경 요청 거부. 익명 operation은 세션을 얻는 둘과 Worker 등록 하나뿐 | 구현 (TLS와 브라우저 확인은 없음) | `TestAPIRequiresASession`, `TestLoginSetsTheSessionCookie`, `TestCrossOriginRequestsAreRejected`, `TestSessionLifecycle`, `TestSignInOverHTTP`, 변형 검사 20건 (P1-005A). TLS는 P1-006 |
| T-04 | 자기 권한을 올린다 (member가 owner로, 요청자가 자기 요청을 승인) | B1, B2 | RBAC+ABAC 정책 결정, 요청자와 승인자 분리. DB는 신원 column 수정을 막는다 | 일부 구현 | `TestIdentityColumnsAreNotWritable`. 역할 표는 Go 코드(ADR-012): `TestRolePolicy`, `TestRolesGateProjectMutations`, `TestServiceChecksTheRole`, `TestMemberManagementFollowsTheRolePolicy`, `TestLastOwnerIsProtected`. DB는 마지막 owner만 지키고 역할은 막지 않는다(ADR-012 한계 1번). 승인자 분리와 OPA는 P3 |
| T-05 | 오래된 승인을 다른 내용에 재사용한다 | B1 | 승인을 `specHash`와 `version`에 묶고, 바뀌면 409와 재승인. 만료 시간 | 계약 | `Approval` schema. stale approval 테스트는 P3-005 |
| T-06 | 요청이나 Worker 메시지를 재전송한다 | B1, B3 | `Idempotency-Key`(tenant·actor·method·path 범위, 다른 body는 409). Worker sequence 영속, lease epoch으로 늦은 결과 무효화 | REST 구현 · Worker 계약 | `TestOpenAPIOperationRules`. REST: `TestMutationsAreIdempotent`, `TestConcurrentRequestsWithOneKeyRunOnce` (P1-005B). Worker는 P1-001, P3-003 |
| T-07 | 탈취되었거나 가짜인 Worker가 접속한다 | B3 | 일회성 enrollment code(160 bit, 10분, 한 번, DB에는 hash만), Worker가 만든 keypair와 CSR(서버는 공개키만 쓴다), 7일 인증서, key는 한 번만 인증서를 받는다, 발급 기록에 없는 인증서는 CA 서명이 맞아도 거부, 폐기는 즉시이고 되돌릴 수 없다, 소유자가 구성원이 아니게 되면 거부 (ADR-011). gateway는 client 인증서 없이는 stream을 열지 않고, 인증서를 열 때와 heartbeat마다 발급 기록과 대조하고, message의 `Scope`를 인증서와 대조하고, 5초보다 촘촘한 heartbeat는 stream을 끝낸다. 접속 기록은 그 Worker의 폐기되지 않은 인증서를 제시해야만 쓸 수 있다 (ADR-013) | 구현 (gateway, Worker binary). 폐기는 다음 heartbeat에서 끊는다(최대 15초, heartbeat를 멈추면 60초). 인증서 갱신은 없음 (P1-001D) | `TestEnrollmentCodeWorksOnce`, `TestOneCodeEnrollsOneWorkerUnderRace`, `TestCodeOfSomeoneWhoLeft`, `TestVerifyPeer`, `TestRevokedCertificateCannotConnect`(실제 mutual TLS handshake), `TestIssueSetsEveryFieldItself`, `TestParseRequest`, `TestDatabaseGuardsWorkers`, `TestWorkerEnrollmentOverHTTP`, 변형 검사 (P1-001A). gateway: `TestConnectRequiresAClientCertificate`, `TestConnectRefusesWhatTheRegistryRefuses`, `TestHelloIsCheckedBeforeASessionOpens`, `TestStreamEndsOnAProtocolViolationOrARefusal`, `TestLease`, `TestDatabaseGuardsWorkerSessions`, `TestRevokedWorkerHasNoSession`, `TestWorkerConnectsThroughTheGateway`(실제 DB·gateway·Worker library), `TestRunStopsWhenRevoked`, binary smoke, 변형 검사 (P1-001B). device binding은 key까지다(ADR-011 한계 9번) |
| T-08 | Control Plane이 탈취되어 Worker에 임의 명령을 내린다 | B3 | `Assignment`는 run spec의 참조와 hash만 싣는다. 허용 목록의 실행 파일, 인자 배열(shell 해석 금지), sandbox 확인, 원격 root shell 없음 | 계약 (메시지에 명령·비밀 필드 없음) | Worker 실행 통제는 P1, P2 |
| T-09 | repo, 문서, MCP tool 출력에 심은 지시가 agent를 조종한다 (prompt injection) | B5 | 모든 입력은 데이터로 취급하고 지시의 우선순위는 정책이 정한다. sandbox, egress 허용 목록, secret 접근 거부, tool 목록이 바뀌면 재승인. 코드 리뷰로 격리를 대신하지 않는다 | 계획 | P2-005, P3 (injected docs 테스트) |
| T-10 | 비밀값이 API 응답, event, log, workflow history, provider 전송에 섞여 나간다 | 전체 | 계약의 응답에 credential 값 필드가 없다(로그인 요청 schema 둘만 `writeOnly`로 받는다). 예외는 enrollment code를 발급하는 응답 하나이고, 그 응답은 저장하지 않으며(`Idempotency-Key` 없음) 다른 operation이 그 schema를 참조할 수 없다. Worker의 private key는 계약에 없다. API log는 route pattern과 상태만 남긴다. event `data`는 참조와 가린 metadata만. credential은 참조만 저장. 가리기에 실패하면 보내지 않는다. terminal 원문 log는 기본 off | 계약 · 로그인 경로 구현 · 나머지 계획 | `TestOpenAPISchemasAreTypedAndCarryNoCredentials`, `TestOpenAPIAuthenticationIsASessionCookie`, `TestLogsCarryNoCredentials`, `TestSignInFailuresMapToTheContract`, `TestOpenAPIEnrollmentCode`, `TestWorkerLogsCarryNoCredentials`. redaction과 scanner는 P2 |
| T-11 | 구독 로그인을 무인 자동화에 쓰거나 token을 중계한다 | B4 | 사용자가 공식 CLI에 직접 로그인, `-p` 기본 off, token 수집·이동 금지, API 자동 전환 금지 | 정책 (runtime 전부 disabled) | [CLI capability matrix](../CLI_CAPABILITY_MATRIX.md). P2 |
| T-12 | 등급이 높은 데이터를 승인 없이 외부로 보낸다 | B4 | 데이터 등급, 승인된 provider·계약·region 확인, egress 허용 목록 | 계획 (`projects.classification` column만 있음) | P2, P4 |
| T-13 | workspace 밖의 파일을 건드린다 (path traversal, symlink) | B5 | 경로 검증, task별 작업 디렉터리, worktree | 계획 | P3-003 (malicious symlink 테스트) |
| T-14 | 감사 기록을 고치거나 지운다 | B2 | 애플리케이션 role은 추가와 조회만 가능. hash chain과 서명 export, 별도 append credential | 일부 구현 | `TestAuditLogIsAppendOnly`. hash chain은 P1-004 |
| T-15 | 소유자·superuser·`BYPASSRLS` role로 접속해 RLS를 건너뛴다 | B2 | role 분리, `FORCE ROW LEVEL SECURITY` | 구현 | `TestRolesAndTablesAreHardened`, `TestOwnerWithoutScopeSeesNothing`. 배포 구성 점검은 P1 |
| T-16 | event stream으로 다른 scope의 사건을 본다 | B6 | `Last-Event-ID`를 scope로 검증, bus subject를 tenant로 제한, Browser의 bus 직접 접속 금지 | 계약 | P3-001 |
| T-17 | 의존성, CI action, 도구, plugin이 오염된다 | B7 | 정확한 버전 고정(ADR-004, ADR-007), action은 commit SHA, DB image는 digest. plugin은 격리 → 검사 → 서명 → 승인 | 일부 구현 (고정만) | SBOM과 취약점 스캔 미실시. P5-003 |
| T-18 | 예산을 우회하거나 소진시킨다 | B1 | 예산 예약 transaction, 429, 알 수 없는 비용을 0으로 치지 않는다 | 계약 | `Budget.unknownUsage`, `Evaluation.costKnown`. P3-002 |
| T-19 | 자체 진화가 보안 설정을 바꾼다 | B7 | 별도 외부 repo와 CI reviewer, 사람 gate | 정책 | P3-005, P5-004 |
| T-20 | 개발에 쓰는 AI agent가 권한 확인을 건너뛰고 실행된다 | 개발 환경 | AGENTS.md, task별 worktree, PR과 사람 승인 | 정책 · 미해결 | 아래 "열려 있는 위험" 1번 |
| T-21 | passphrase를 추측한다 (online 대입, DB 유출 뒤 offline 대입) | B1, B2 | argon2id verifier만 저장. 연속 5회 실패하면 잠금(1–15분), 시도는 검사 전에 row lock 아래에서 센다. 실패 응답은 이름이 없든 틀렸든 잠겼든 같다 | 구현 (IP별 제한 없음) | `TestLoginAndLockout`, `TestSignInAttemptsAreCountedOneAtATime`, `TestHashAndVerify` (P1-005A) |
| T-22 | 설정 code를 가로채거나 먼저 써서 첫 계정을 차지한다 | B1 | code는 host의 운영 명령만 발급(소유자 DB role), 160 bit, 10분, 한 번, DB에는 hash만. 첫 identity는 한 번만 만들어진다 | 구현 | `TestBootstrapCreatesTheFirstIdentityOnce`, `TestSetupCodeConcurrentRedemption`, `TestSetupCodeExpiresAndIsSuperseded` (P1-005A) |
| T-23 | 애플리케이션 DB role로 임의 SQL을 실행해(SQL injection) 남으로 로그인한 상태를 만든다 | B2 | 모든 query는 parameter로 값을 넘긴다. RLS와 grant는 실수를 막을 뿐이고 이 공격자는 문맥 설정을 스스로 바꾼다. 세션 12시간 상한과 폐기 불가역만 DB가 강제한다 | **미해결** | ADR-010 한계 1번, 아래 "열려 있는 위험" 9번 |
| T-24 | 내부 CA의 private key를 훔치거나 바꿔치기한다 | Control Plane host | key는 host의 파일 하나(0600)에만 있고 DB·log·응답에 쓰지 않는다. 소유자 외에 읽을 수 있거나 directory를 남이 쓸 수 있으면 서버가 시작하지 않는다. CA는 client 인증서만 보증한다(`pathlen:0`, client 용도). 발급 기록에 없는 인증서는 거부하므로 key만으로는 접속할 수 없다. 교체 명령과 overlap | 구현 (암호화·KMS 없음) | `TestInitAuthorityWritesAnOwnerOnlyFile`, `TestLoadAuthorityRefusesAnExposedOrBrokenCA`, `TestRotationKeepsOldCertificatesValid`, `TestVerifyPeer`(기록에 없는 인증서), binary smoke (P1-001A). ADR-011 한계 1번, 아래 "열려 있는 위험" 14번 |
| T-25 | 가짜 Control Plane이 Worker의 등록 code를 받거나 Worker를 붙잡는다 | B3 | Worker는 code를 보내기 전에 서버를 확인한다: 운영자 인증서는 시스템 root와 이름으로, gateway가 만든 인증서는 fingerprint로(그 인증서 하나만 받는다). TLS 1.3. redirect를 따라가지 않는다. 받은 인증서가 자기 key의 것인지 확인한다 (ADR-013 결정 1) | 구현. fingerprint는 TLS 없는 API 응답으로 전해진다 (열린 위험 19번) | `TestEnrollChecksTheServerFirst`, `TestSystemRoots`, `TestEnrollRefusedOrAnsweredWrongly`, `TestRunAfterTheGatewayCertificateChanged`, `TestInitIdentity`, `TestLoadIdentityRefusals`, `TestLoadOperatorIdentity`, binary smoke (P1-001B) |
| T-26 | Worker PC에서 인증서의 private key를 복사한다 | Worker PC | key는 Worker가 만들고 PC를 떠나지 않는다. OS keychain에 두고, 없으면 소유자만 읽는 파일에 두고 서버에 "약함"으로 보고한다. code와 key는 명령 인자·log·`worker.json`에 없다. 복사된 key는 폐기로 막는다 (ADR-013 결정 5·6) | 구현. 실제 Keychain·Secret Service는 써 보지 않았다. 보고는 Worker의 주장이고 서버는 보여 주기만 한다 | `TestKeyStorage`, `TestEnroll`, `TestRunNeedsAUsableEnrollment`, `TestEnrollArguments`, binary smoke (P1-001B). ADR-013 한계 8·15번 |
| T-27 | 비밀, 세션 기록, 기기 경로가 설정에 섞여 저장소로 들어가고 다른 PC로 퍼진다 | B1 (올리기) | 올라온 commit을 저장소 밖에서 검사한다: 비밀·세션 파일 이름, text만, 기기 경로, gitleaks 두 번(모든 파일을 중립 이름으로, 그리고 실제 이름으로), commit 객체 자체도. `gitleaks:allow` 주석과 올라온 내용 안의 gitleaks 설정은 통하지 않는다. 검사를 끝내지 못하면 거부(503). 서버는 gitleaks가 실제로 잡는지 시작할 때 시험한다. 거부 응답·log·감사 기록에는 규칙과 경로만 쓴다 (ADR-014 결정 4) | 구현. **목록과 규칙이 모르는 비밀은 지나간다** (열린 위험 23번) | `TestReceiveRefuses`, `TestGitleaksRefusesSecretsHoweverTheyAreDressed`, `TestGitleaksRefusesASecretInTheCommitMessage`, `TestTheScanRunsTwice`, `TestGitleaksThatMisbehaves`, `TestGitleaksWithMoreFindingsThanItReads`, `TestDevicePaths`, `TestManifestReadsOneWay`, `TestOpenRefusesAGitleaksThatDoesNotWork`, `TestUploadRefusesAndAudits`, binary smoke (P1-002) |
| T-28 | 올린 Git 데이터로 서버에서 무엇을 실행하거나 저장소 밖을 읽고 쓴다 (hook, git 설정, symlink, submodule, traversal, 끼워 넣은 객체) | B1 (올리기) | bundle은 먼저 파일로 받고, header와 pack을 Go가 읽은 뒤에만 `index-pack --strict`에 넘긴다: 객체 크기·delta가 만드는 크기·전체·개수 제한, tag 객체와 pack 뒤의 byte 거부. tip은 commit 객체 자체여야 한다. 객체는 격리 directory에만 쓰인다. tree에는 `100644` 파일(git이 고쳐 읽는 mode도 거부)과 파일이 있는 directory만, 경로는 `[A-Za-z0-9._-]` segment만. git은 인자 배열로, 새 환경 변수로, hook 없이, 시간 제한 아래에서 실행한다. 기다리는 것과 저장소에 들어가는 것은 commit이 더하는 객체뿐이다. 검사는 한 번에 4개 (ADR-014 결정 1·4·7) | 구현. git 자체의 결함은 막지 못한다 (열린 위험 24번) | `TestInspectPack`, `TestReceiveRefusesAPackThatUnpacksToTooMuch`, `TestReceiveRefusesATagAsTheTip`, `TestIsCommit`, `TestReceiveRefusesAnEmptyDirectory`, `TestReceiveRefusesAFileModeGitWouldTidy`, `TestWhatWaitsIsNoLargerThanTheRevision`, `TestStagingIsBounded`, `TestReceiveWaitsItsTurn`, `TestReceiveRefuses`, `TestReceiveRefusesWhatIsNotOneCommit`, `TestPromoteTakesOnlyWhatTheCommitReaches`, `TestGitIgnoresTheEnvironment`, `TestReceiveRefusesABundleThatIsTooLarge`, binary smoke (`git fsck --strict`, hook 0개, 1 KB bundle의 delta bomb 거부) |
| T-29 | 설정의 순서를 어긴다: 옛 상태 위에 쓴 변경으로 남의 변경을 덮는다, 줄을 가른다, 지난 revision을 고치거나 지운다 | B1, B2 | 게시는 `expectedParent`와 commit의 부모를 둘 다 지금 head와 대조한다(409). scope마다 잠금. DB: (tenant, scope, seq)가 primary key, `parent_seq`는 정확히 `seq - 1`이고 그 행이 있어야 한다. 애플리케이션 role은 revision을 고치거나 지울 수 없다 (ADR-014 결정 5) | 구현 (DB 제약 포함). 임의 SQL을 실행하는 구성원은 서명이 틀린 행을 넣어 scope를 막을 수 있다 (열린 위험 27번) | `TestPublishIsCompareAndSwap`, `TestConcurrentPublishHasOneWinner`, `TestRevisionsAreImmutableInTheDatabase`, `TestPublishIsIdempotent`, binary smoke (두 "PC"의 충돌) |
| T-30 | 다른 구성원의 개인 설정을 읽거나 남의 scope에 게시한다 | B1, B2 | 개인 scope와 그 revision은 row security가 주인에게만 보여 준다(owner·admin에게도 아니다). 공용 scope의 게시는 역할 표(owner·admin). 남의 scope는 404 (ADR-014 결정 3) | 구현. 공용 scope의 "owner·admin만"은 Go 코드의 규칙이다 (열린 위험 2번과 같다) | `TestWhoMayReadAndPublish`, `TestScopesAreMadeOnFirstUse`, `TestCanPublish`, `TestRolePolicy` |
| T-31 | revision 서명 key를 훔쳐 가짜 revision에 서명한다 | Control Plane host | key는 host의 파일 하나(0600)에만 있다. 소유자 외에 읽을 수 있으면 서버가 시작하지 않는다. 서명은 tenant·scope·순번·부모·commit·manifest hash를 묶는다. 교체 명령 (ADR-014 결정 2·6) | 구현 (암호화·KMS 없음). 검증은 Worker가 한다 (T-32) | `TestSigningKeyFiles`, `TestASignatureCoversEveryField`, `TestRecordText`, `TestPublishSignsAndRecords`, binary smoke (OpenSSL로 검증). 열린 위험 25번 |
| T-32 | Control Plane process 밖에서 바뀐 설정이 PC에 적용된다: DB에 넣거나 고친 revision 행, 저장소·backup에서 바뀐 객체, 옛 서명을 다시 내밀기, 다른 tenant·scope의 revision | B3 (설정) | Worker가 받은 것을 스스로 검증한다: 순번이 뒤로 가지 않음(같은 순번이면 revision id와 commit이 같아야 한다), 자기 인증서의 tenant와 요청한 scope로 다시 만든 text에 대한 Ed25519 서명, 서명된 manifest hash, manifest와 tree의 일치, 파일마다 SHA-256. 하나라도 어긋나면 아무 파일도 건드리지 않고 사유 code를 보고한다 (ADR-015 결정 4) | 구현. 서명 key는 인증된 gateway가 준다: Control Plane host를 장악한 공격자는 막지 못한다 (열린 위험 28번). scope의 종류는 서명에 없다 (29번) | `TestRefusesWhatIsNotSigned`(15개 사례), `TestRefusesToGoBack`, `TestTheAppliedRevisionShownWithAnotherCommit`, `TestRefusesAManifestThatIsNotTheSignedOne`, `TestRefusesContentThatBreaksTheRules`, smoke 8번(DB에서 commit을 바꾼 head를 두 Worker와 새 Worker가 거부) |
| T-33 | revision의 내용이 PC에서 sync directory 밖을 읽고 쓰거나, 사용자의 파일을 덮어쓰거나, 무엇을 실행한다 (symlink, `..`, 실행 파일, submodule, hook, 큰 객체) | B3 (설정), Worker PC | tree의 모든 항목이 `100644` 파일이어야 하고 경로는 ADR-014의 규칙을 통과해야 한다. pack은 git에 넘기기 전에 Go가 읽어 크기·종류를 제한하고, revision 전체가 그 pack에 들어 있어야 한다. checkout하지 않는다: Go가 객체를 읽어 쓴다. 모든 파일 작업은 scope directory에 묶인 `os.Root`로 한다. 경로의 어디든 link이면 건드리지 않는다. 플랫폼이 넣은 내용 그대로인 파일만 바꾸거나 지운다. state directory와 sync directory는 겹칠 수 없다. git은 hook·사용자 설정 없이 실행한다 (ADR-015 결정 1·4·5·6) | 구현. PC의 git parser 결함은 막지 못한다 (30번) | `TestNothingIsDoneThroughALink`(6개 사례), `TestUndoingDoesNotGoThroughALinkedStagingDirectory`, `TestADirectoryWhereAFileGoes`, `TestLeavesWhatWasChangedHere`, `TestRefusesAPackThatIsNotTheRevision`, `TestAPackMustHoldTheRevisionWhole`, `TestRefusesObjectsGitCallsBroken`, `TestNewRequiresItsDirectories`, smoke 5·6번 |
| T-34 | 적용이 도중에 실패하거나 Worker가 죽어 설정이 두 revision 사이의 상태로 남는다 | Worker PC | journal을 먼저 쓰고, 임시 directory에 쓴 뒤 hash를 확인하고, 파일마다 다시 보고 rename한 뒤 다시 읽는다. 실패하면 이전 revision의 내용으로 되돌리고, 죽었으면 다음 시작 때 journal로 되돌린다. 되돌려 쓰는 내용은 장부의 SHA-256과 같은 것뿐이다. 한 state directory에는 한 process (ADR-015 결정 1·5) | 구현 | `TestAFailedApplicationRestoresThePreviousRevision`(9개 지점), `TestAnApplicationThatWasCutOffIsUndone`(4개 지점), `TestAFileThatIsNotWhatWasSentIsTakenBack`, `TestStoppingInTheMiddleUndoesTheApplication`, `TestUndoingPutsBackOnlyWhatTheRecordSays`, `TestOneProcessAtATime`, smoke 7번 |
| T-35 | Worker(또는 그 인증서를 가진 process)가 설정 RPC로 남의 설정을 읽거나, 남의 Worker 상태를 쓰거나, gateway의 자원을 고갈시킨다 | B3 (설정) | 호출마다 인증서를 registry에 다시 확인한다. Worker는 주인의 권한으로 읽는다(row security가 주인의 이름으로 거른다). revision인 commit만 준다. 상태는 인증서의 Worker 것으로만 기록되고 DB는 그 Worker의 폐기되지 않은 인증서가 제시되어야 받는다. 인증서 하나당 10초에 40번, pack은 인증서 하나에 1개·전체 4개, 호출 하나는 2분 (ADR-015 결정 2·3·7) | 구현. 상태는 Worker의 주장이다 (31번) | `TestConfigCallsAreAuthenticated`, `TestConfigCallsAreLimited`, `TestFetchConfigHoldsFewPacksAndNotForLong`, `TestAWorkerReadsAsItsOwner`, `TestAStateNeedsTheWorkersCertificate`, `TestStatePoliciesOneByOne`, `TestRunStopsFollowingWhenRevoked`, smoke 9번 |

## POL-019 수용 기준과의 대응
수용 기준은 "권한 위조·교차 tenant·secret 전송 모두 거부"다. 사례마다 어디서 거부하는지, 지금 있는 증거, 남은 것을 적는다.

| 거부 사례 | 거부하는 곳 | 지금 있는 증거 | 남은 것 |
|---|---|---|---|
| 권한 위조 | 세션 인증, 정책 결정, DB의 구성원 재확인, Worker 인증서와 발급 기록 (T-02, T-03, T-04, T-07, T-24) | 위조한 tenant 문맥을 DB가 거부한다. 신원 column은 고칠 수 없다. 요청 body로 신원을 줄 수 없다. 세션 없는 요청, 위조·만료·폐기된 세션, 다른 origin의 변경 요청을 API가 거부한다 (P1-005A). member의 변경은 403, 구성원이 아닌 tenant로의 전환은 404, 마지막 owner는 어떤 경로로도 제거되지 않는다 (P1-005B). Worker 신원: CSR이 요청한 이름·SAN·CA 여부는 버리고 서버가 정한 신원만 서명한다. 쓴·만료된·남의 code, 인증서를 받은 적 있는 key, 발급 기록에 없는 인증서, 폐기된 인증서·Worker, 구성원이 아닌 소유자의 Worker, 신뢰하지 않는 CA의 인증서를 거부한다. member는 남의 Worker를 폐기하지 못한다 (P1-001A) | Worker 인증서를 검사하는 gateway가 없다: 거부는 함수와 테스트가 띄운 TLS 서버까지다(P1-001B). 승인자 분리(P3)는 구현도 테스트도 없다. 임의 SQL을 실행하는 공격자의 역할 상승과 남의 Worker 폐기는 막지 못한다 (열린 위험 2, 16, 17) |
| 교차 tenant | RLS, scope 조건, 동일한 404, event scope (T-01, T-15, T-16) | P0-003 통합 테스트: 읽기·쓰기·수정·삭제 거부, 문맥 없으면 0행, 조직 활성화 후 개인 데이터 비노출. P1-005B: tenant·project API에서 남의 자원은 404, 조직으로 전환하면 개인 project가 목록과 ID 조회에 나오지 않는다 | task, 검색, event stream 경로 (P1, P3, P4) |
| secret 전송 | 계약에 값 필드 없음, redaction, egress 허용 목록, credential 참조, 설정 저장소의 비밀 검사 (T-10, T-11, T-12, T-27) | 계약 테스트: 요청·응답 schema에 credential로 보이는 필드가 없다. Worker protocol 메시지에 명령·비밀 필드가 없다. 설정 저장소는 비밀이 든 commit을 받지 않는다: 올리기에서 gitleaks와 이름·경로 규칙으로 거부하고, 거부 응답·log·감사 기록에 그 값이 없다 (P1-002) | 실제 redaction과 provider 전송 차단은 구현도 테스트도 없다 (P2). secret scanner는 설정 저장소의 올리기에만 있다 |

세 사례 모두 일부 계층만 증명되었다. 그래서 AT-019는 `PARTIAL`이다(ADR-008).

## 열려 있는 위험
1. 개발 PC의 shell alias `claude --dangerously-skip-permissions`가 "권한 승인 우회 옵션 사용 금지"와 충돌한다. 사용자 판단 대기.
2. tenant 안의 역할 권한을 DB가 판단하지 않는다. 역할 표는 Go 코드에만 있다(ADR-012). 애플리케이션 DB role로 임의 SQL을 실행하는 공격자가 구성원이면 project를 쓰고 자기 역할을 바꿀 수 있다. DB는 마지막 owner가 남는 것, 첫 구성원이 owner인 것, membership의 역할 column만 바뀌는 것만 강제한다 (ADR-006, ADR-012 한계 1번).
3. (닫음, P1-005B) tenant는 구성원이 0명이 될 수 없다. 마지막 owner의 제거와 강등을 DB trigger가 막는다 (ADR-012). 남은 우회는 table 소유자나 superuser의 `TRUNCATE`·trigger 비활성화뿐이고 애플리케이션 role은 할 수 없다.
4. 인증은 구현되었지만(P1-005A) 서버에 TLS가 없다. loopback 밖에서는 `--public-origin https://…`을 요구할 뿐이고 그 앞에 TLS proxy가 있는지는 확인하지 못한다 (P1-006).
5. (닫음, P1-005A) OpenAPI의 인증을 cookie 세션 하나로 정리했다 (ADR-010).
6. SBOM, 취약점 스캔, 전이 라이선스 스캔을 하지 않았다.
7. Antigravity CLI의 인증·이용 조건은 공식 문서로 검증하지 않았다 (ADR-005, runtime disabled).
8. 독립된 보안 검토가 없었다. 이 문서와 그 근거 테스트는 모두 자체 검증이다. P1-005A에서는 같은 세션의 reviewer agent가 구현을 읽어 결함 8건을, P1-005B에서는 결함 5건과 의심 4건을, P1-001A에서는 결함 9건(medium 1, low 8)과 테스트 공백 9건을, P1-001B에서는 결함 8건(medium 2)과 테스트 없는 동작 11건을, P1-002에서는 결함 10건(high 2, medium 4, low 4: 모두 재현)과 의심 8건을, P1-003A에서는 결함 14묶음(high 1, medium 5: 대부분 재현)을 지적했지만 이것도 독립 검토가 아니다.
9. 애플리케이션 DB role로 임의 SQL을 실행할 수 있으면 누구로든 로그인한 상태를 만들 수 있다 (T-23, ADR-010 한계 1번). ADR-006의 구조에서 오는 한계이고, 이제 그 뒤에 credential과 세션이 있다.
10. login name을 아는 사람은 그 이름을 계속 잠글 수 있고, 로그인 요청을 쏟아부으면 다른 로그인이 503을 받는다. IP별 제한이 없다 (ADR-010 한계 4번).
11. 로그인 화면이 없고 브라우저에서 cookie와 cross-origin 동작을 확인하지 않았다 (P1-004A).
12. 요청 수 제한이 없다. 로그인한 사용자는 조직을 계속 만들 수 있고, idempotency 기록을 24시간 동안 쌓을 수 있다 (ADR-012 한계 5·9번).
13. 제품에 초대가 없어 조직의 구성원은 만든 사람 하나다. 역할 구분(member 403)은 테스트가 DB에 넣은 두 번째 사용자로만 확인했다 (ADR-012 한계 3번).
14. Worker CA의 private key는 Control Plane host의 암호화되지 않은 0600 파일이다 (T-24, ADR-011 한계 1번). host의 소유자 계정·root·backup을 얻으면 읽는다. 그 key만으로는 접속하지 못하고(발급 기록에 없는 인증서는 거부) DB에 기록을 넣을 수 있어야 한다. 탈취를 알아채는 수단은 없다.
15. (좁힘, P1-001B) Worker binary는 등록 요청을 TLS 1.3으로 gateway에만 보내고, 보내기 전에 서버를 확인한다 (T-25, ADR-013). 남은 것: 등록 경로가 브라우저용 평문 listener에도 있어 손으로 만든 요청은 code를 평문으로 보낼 수 있다 (ADR-013 한계 9번, P1-006).
16. (닫음, P1-001B) gateway가 Worker 인증서를 stream을 열 때와 heartbeat마다 검사한다 (ADR-013). 남은 것은 20번이다.
17. 구성원을 tenant에서 빼면 그 사람의 Worker는 거부되지만 폐기되지는 않는다. 다시 구성원이 되면 같은 인증서가 통한다. DB는 tenant 구성원이면 그 tenant의 어느 Worker든 폐기하게 둔다: "자기 것만"은 Go 코드의 규칙이다 (ADR-011 한계 5·6번).
18. 등록 endpoint는 세션도 요청 수 제한도 없다 (ADR-011 한계 8번, 위험 12번과 같은 종류).
19. gateway가 만든 인증서의 fingerprint는 등록 code 발급 응답으로 전해진다. 그 API에 TLS가 없는 동안(위험 4번) 중간에서 code와 fingerprint를 함께 바꾸면 Worker가 가짜 서버에 등록한다. 사람이 `gateway init`의 출력과 대조하는 것은 강제되지 않는다. `gateway.pem`의 private key는 암호화되지 않은 0600 파일이고 탈취를 알아챌 수단이 없다 (T-25, ADR-013 한계 4·5번).
20. 폐기된 Worker의 stream은 다음 heartbeat까지(최대 15초), heartbeat를 보내지 않는 변조된 Worker는 lease까지(60초) 열려 있다. 지금은 stream으로 내려가는 일이 없다. 일을 내려보내는 P3는 보내기 직전에 인증서를 다시 확인해야 한다 (ADR-013 한계 3번).
21. Worker의 접속·끊김·인증서 거절은 서버 log에만 있고 감사 기록이 없다. gateway에 요청 수 제한이 없다 (ADR-013 한계 6·10번).
22. Worker 인증서는 갱신되지 않는다. 7일마다 다시 등록하고, 그때마다 사람이 code를 옮긴다 (ADR-013 한계 1번, P1-001D).
23. Worker의 key 보호 수준 보고는 확인할 수 없는 주장이다. 실제 macOS Keychain과 Linux Secret Service에서의 동작은 검증하지 않았다 (T-26, ADR-013 한계 8·15번).
23. 설정 저장소의 비밀 검사는 아는 것만 잡는다: gitleaks 8.30.1의 기본 규칙, 파일 이름 목록, 기기 경로 셋. 규칙에 없는 형식의 token, 짧거나 흔한 문자열의 비밀번호, 사람이 읽으면 비밀인 text, 소문자 `/users/<이름>`과 상대 경로 안의 기기 경로는 지나간다. 들어간 revision은 지울 수 없다 (T-27, ADR-014 한계). 비밀을 발급한 곳에서 폐기하는 것이 유일한 대응이다 ([RECOVERY](../runbooks/RECOVERY.md)).
24. Control Plane이 인증된 구성원이 보낸 byte를 `git index-pack`과 `gitleaks`에 넘긴다. pack이 요구하는 크기는 Go가 먼저 읽어 제한하지만(1 KB짜리 pack이 git에 GiB 단위의 memory를 쓰게 하던 것을 검토에서 재현하고 막았다), 둘의 결함(parser 취약점)은 이 코드가 막지 못하고, 둘 다 서버와 같은 사용자로 sandbox 없이 돈다. git의 버전은 고정하지 않았다 (T-28, ADR-014 한계 5번).
25. revision 서명 key는 Control Plane host의 암호화되지 않은 0600 파일이다 (T-31, 14번과 같은 종류). 서명은 Worker가 검증하고 public key는 gateway의 `ListConfig`로 받는다(P1-003A, 28번). key가 탈취되면 옛 public key를 빼야 하고, 그러면 옛 revision의 서명은 검증되지 않는다: 그 revision을 head로 가진 scope는 새로 게시할 때까지 Worker가 거부한다(`signature.unknown_key`).
26. 설정 올리기에 요청 수 제한이 없다 (12번과 같은 종류). 구성원은 16 MiB bundle을 계속 올려 검사(gitleaks 두 번, 올리기마다 process 여럿)를 돌리게 할 수 있다. 검사는 한 번에 4개뿐이라 한 사람이 자리를 차지하면 남의 올리기가 늦어진다. disk에 남는 것은 scope마다 기다리는 commit 8개(각각 revision 크기)와 받는 중인 bundle(연결마다 16 MiB)이다. 기한이 지난 것은 다음 올리기 때 지워진다 (ADR-014 한계 6번).
27. 애플리케이션 DB role로 임의 SQL을 실행하는 구성원은 자기 scope와 공용 scope에 revision 행을 직접 넣을 수 있다(2번과 같은 구조: 공용 scope의 "owner·admin만"은 Go의 규칙이다). DB는 순서만 지킨다. 그 행은 서명이 틀리고 commit이 저장소에 없어서 **그 scope의 올리기가 그 뒤로 503이 된다.** 행은 지울 수 없고 복구 절차가 없다. 서버는 읽을 때 서명을 검증하지 않는다 (T-29, ADR-014 한계 4번). Worker는 그런 head를 적용하지 않고 `signature.invalid`로 보고한다(T-32): PC의 설정은 마지막으로 검증된 revision에 머문다.
28. **Worker가 서명을 검증하는 key는 gateway가 준다** (T-32, ADR-015 한계 5번). Worker는 gateway를 인증서로 확인했으므로, 서명이 따로 막는 것은 Control Plane process 밖에서 바뀐 것이다. Control Plane host나 process를 장악한 공격자는 자기 key로 서명한 revision과 그 public key를 함께 줄 수 있고, 그러면 Worker는 sync directory에 그 내용을 쓴다. 쓸 수 있는 곳은 sync directory 안의 일반 파일뿐이다(T-33). key를 Worker에 고정(pin)하는 것은 하지 않았다.
29. **scope의 종류(`user`/`tenant`)는 서명에 들어 있지 않다** (ADR-015 한계 6번). DB에서 `config_scopes.kind`를 바꿀 수 있는 사람은 새로 등록한 Worker에게 공용 scope의 내용을 `personal/`에 놓게 할 수 있다(이미 따르던 Worker는 장부가 종류를 기억해서 따르지 않는다). 올리는 길이 생기는 P1-003B에서 서명 text를 바꿔 닫는다.
30. Worker가 Control Plane이 준 byte를 사용자 PC의 `git index-pack`에 넘긴다 (T-33, 24번과 같은 종류). pack이 요구하는 크기는 Go가 먼저 제한하지만 git의 parser 결함은 막지 못하고, git은 Worker와 같은 사용자로 sandbox 없이 돈다. PC의 git 버전은 고정하지 않았다(없으면 설정 동기화가 꺼진다).
31. `worker_config_states`와 그 감사 기록은 **Worker의 주장**이다. 인증서를 가진 process는 적용하지 않은 revision을 적용했다고 말할 수 있다(그 scope의 revision이기만 하면 된다). aeos_app으로 SQL을 실행하는 구성원도 자기 Worker의 fingerprint를 읽어 자기 Worker의 상태를 쓸 수 있다(19번과 같은 구조). 사유 code는 형식만 확인하므로 Worker는 64자 안에서 아무 소문자 text나 감사 기록에 남길 수 있다. 실패와 성공을 번갈아 보고하면 호출 제한 안에서 감사 기록이 쌓인다 (ADR-015 한계 13·14번).
32. Worker의 state directory(0700)를 쓸 수 있는 process는 Worker의 key를 가진 것과 같다. 장부나 journal을 고쳐 쓰면 Worker가 scope directory 안의 파일을 지우거나 바꾸게 할 수 있다(밖은 막힌다). 한 sync directory를 state directory가 다른 두 Worker가 쓰는 것은 막지 않는다 (ADR-015 한계 7·10번).
