# Worker 및 네트워크
Enrollment: UI에서 one-time code 발급(10분, tenant/user scope), Worker가 자체 keypair/CSR 생성, 승인 후 단기 client cert 발급. private key는 OS 보호 저장소. device id 인증서 binding. mTLS CA rotation overlap, revoke registry와 server-side 차단. key 재사용/인증서 전달 금지.
연결: outbound HTTP/2 TLS(기본), authenticated WSS fallback. 등록 시 protocol/min/max version, OS/arch/free RAM/disk, runtimes, capability, policy digest, allowed workspace ids 교환. heartbeat 15초/lease 60초 제안; 단절 시 새 작업 거부, lease 만료 후 실행 중 tool 허용 중지/프로세스 graceful stop, 미확정 상태 reconcile. 서버는 늦은 epoch 이벤트를 효과 없는 기록으로 분리. 오프라인 queue는 서명된 bounded local spool, ACK 후 삭제.
실행: executable whitelisted path/version, args 배열(문자열 shell eval 금지), sanitized env, unique working dir, per-task process group/job object, timeout/kill escalation, stdout/stderr redaction/size cap, exit code/structured result 별도. PTY는 interactive only, raw 입력은 사용자 행위·scope·TTL 승인. OS sandbox 가능 여부 probe; 약한 격리 환경에 높은 위험 task 배치 금지. (2026-12-24의 주, [ADR-039](../adr/ADR-039.md) 결정 7: 이 줄의 "timeout/kill escalation"의 timeout은 **그 run에 정해 둔 기한**이다. **기한은 기본으로 없다**: 사람이 그 run에 정했거나, 그 run을 가리켜 정한 승인된 정책이 그 run에 정했을 때만 있다. kill escalation은 그 기한과 **명시적 취소**, 그리고 위 줄의 lease 만료와 권한의 철회·보안 봉쇄처럼 기존 명세가 run을 끝내라고 정한 경우에 쓴다: graceful stop을 먼저 하고 듣지 않으면 단계적으로 끝낸다. 진행이 없어 보인다는 추정, 지난 시간만, CPU 사용량만은 끝내는 이유가 아니다: SUSPECTED_STALL로 표시하고 알린다. 이 주는 위 줄의 "lease 만료 후 실행 중 tool 허용 중지/프로세스 graceful stop"을 바꾸지 않는다. 그리고 이 줄의 "약한 격리 환경에 높은 위험 task 배치 금지"와 같은 쪽으로, P2는 key 보호가 약하거나 확인되지 않은 Worker에 높은 위험의 run을 보내지 않고, 보내기 직전에 인증서 상태를 다시 확인한다([Runtime 명세](RUNTIME.md) "P2와 P3의 경계").)
명령 ack, event sequence + source timestamp + receive timestamp; sequence gap replay, idempotent assignment. local spool 손상시 상태 unknown. no arbitrary remote SSH root.
수용: 재등록 중 replay 방지, 인증서 revoke, kill/child cleanup, 네트워크 단절, WSS 계약 동일성, upstream slow consumer 및 reconnect.

## Worker의 구조와 OS Adapter (2026-12-24, [ADR-040](../adr/ADR-040.md) 결정 2)
위의 문장은 그대로다. Worker 안은 다섯으로 나눈다: **OS Adapter**, **AI Provider Adapter**([Runtime 명세](RUNTIME.md)), **Workspace Manager**(작업 directory와 worktree: P3), **Telemetry**([관측 명세](OBSERVABILITY.md)), **Health Monitor**(stream의 heartbeat, 장비와 CLI와 run의 health).

- AI Provider Adapter는 OS나 shell에 직접 기대지 않는다. process, 경로, 환경, terminal은 OS Adapter의 interface로만 다룬다. provider adapter에 `GOOS`를 보는 갈래나 shell의 이름을 두지 않는다.
- OS Adapter는 기능마다의 공통 interface와 OS별 구현이다. OS별 구현은 Go의 build 제약 파일로 두고 표준 library를 먼저 쓴다. 지금 있는 code를 interface 뒤로 옮기는 것부터 하고 다시 쓰지 않는다.
- 어느 OS에서 무엇이 되는지는 구현이 아니라 probe가 말한다: OS Adapter의 기능마다 "이 장비에서 된다/안 된다"를 capability로 보고한다(예: process tree의 종료, terminal, OS 보관소, sandbox).
- P2-001이 **열다섯 기능 모두의** interface를 정하고(경계의 분석), P2-006이 그 interface와 macOS·Linux 구현을, P2-007이 Windows native 구현을 만든다. provider adapter는 그 뒤에 그 위에 쓴다. Worker 업데이트와 rollback의 OS별 부분은 P2-016이 세 OS에서 시험용 binary로 검증한다. 열다섯 가운데 "분석만 하고 끝나는" 기능은 없다: 기능마다 interface 계약과 OS별 부분, 그것을 검증하는 task가 P2에 있다. P2 밖에 남는 것은 별도 승인에 걸린 부분(terminal library, 지표를 읽는 범위, Windows의 key 보호 방식, 업데이트의 서명·channel·배포·rollout)과 장비가 있어야 하는 검증뿐이다.

| 기능(지시 29 §2) | interface가 맡는 것 | 지금 있는 것 | OS마다 갈리는 것 |
|---|---|---|---|
| Process 실행 및 종료 | 인자 배열로 시작(shell 없음), 만든 환경, 작업 directory, 출력의 한도, 끝내기 | git·비밀 scan·DB 도구를 돌리는 code(`gitexec` 등). interface가 아니다 | 실행 파일의 확장자와 shim, 끝내는 신호 |
| Process Tree 관리 | 자식까지 한 묶음으로 끝내기, 단계적 종료 | 없다 | Unix의 process group, Windows의 job object |
| Shell 및 Terminal 관리 | interactive surface를 위한 terminal의 생성·크기·입출력 | 없다 | 아래 줄 |
| PTY / ConPTY | 위의 구현 | 없다 | Unix의 PTY, Windows의 ConPTY. library는 별도 승인 |
| 파일 경로 및 파일 권한 | 경로의 검증, "소유자만 읽고 쓴다"의 확인과 설정 | revision 경로 규칙(Windows 포함), rooted 접근, POSIX 권한 bit 검사(`keyfile`) | Windows에는 그 bit가 없다: ACL이나 OS 보관소(방식은 별도 승인) |
| 파일 변경 감지 | 바뀐 파일 찾기, 같은 파일인지의 판별 | polling. 동일성은 macOS와 Linux에서만 읽는다 | Windows에서의 동일성 |
| Credential Storage | Worker key의 보관(`KeyStore`: 있다) | OS 보관소 또는 0600 파일 | macOS Keychain, Linux Secret Service, Windows Credential Manager(어느 것도 실제로 돌려 보지 않았다) |
| 환경변수 및 PATH 탐색 | 실행 파일 찾기, 깨끗한 환경 만들기 | git을 찾고 Unix의 directory를 붙인 PATH를 만든다 | Windows의 PATH와 확장자 목록, 사용자별 설치 위치 |
| CLI 설치 및 버전 탐지 | 찾기, version 읽기, 최소 version 확인 | git에 대해서만 있다 | version 출력의 꼴(provider adapter의 몫), 찾는 곳(OS의 몫) |
| Background Service | 설치·제거·상태, service로 돌 때의 log와 종료 | 없다 | launchd user agent, systemd user unit, Windows service |
| 시스템 자원 모니터링 | 등록 때의 free RAM·disk. 주기 값은 읽는 범위의 승인 뒤 | 없다 | OS마다 읽는 방법이 다르다 |
| 네트워크 및 재연결 | 밖으로 나가는 연결을 여는 것, OS의 신뢰 저장소와 proxy 설정을 읽는 것, 끊김의 판정과 다시 붙기, 잠들었다 깨어난 뒤의 처리 | 있다: mTLS gRPC, WSS fallback, backoff, replay(Go 표준 library와 gRPC 위. interface로 갈라 놓지는 않았다) | 시스템 신뢰 저장소와 proxy 설정의 자리, 잠듦·깨어남과 network 전환의 알림, Windows의 방화벽. Windows에서 돌려 본 적이 없다. interface는 P2-001, macOS·Linux는 P2-006, Windows에서의 등록·접속·재접속은 P2-007이 hosted runner에서 본다 |
| Logging 및 Event 수집 | log가 가는 곳, Worker 쪽의 event 보관 | stderr의 JSON log | service에는 stderr가 없다 |
| Graceful Shutdown | 멈추라는 요청을 받아 run을 정리하고 끝내기 | SIGINT·SIGTERM | Windows의 service 제어와 console 닫힘 |
| Worker 업데이트 및 Rollback | 새 binary를 원자적으로 바꾸기, 이전 binary를 남겨 두기, service 관리자를 거쳐 다시 시작하기, 되돌리기(새 binary가 다시 붙지 못하면 이전 것으로) | 없다 | 도는 중인 실행 파일의 교체(Windows는 열려 있는 실행 파일을 덮어쓸 수 없다), 원자적 rename의 조건, launchd·systemd·Windows service의 재시작. interface는 P2-001, OS별 부분과 시험용 binary로의 검증은 P2-016. **서명, 업데이트 channel, 배포, rollout은 P2-016의 범위가 아니고 별도 승인이다**(ADR-039 목록 13): 그 전에는 제품의 명령이나 stream message로 업데이트를 시키는 길을 두지 않는다 |
