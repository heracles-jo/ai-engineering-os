# P1 gate: PRD 비기능 목표 측정 (제어 API p95, 이벤트 반영 p95, Mac mini idle 메모리)

측정 일시는 2026-12-23 16:03–16:20Z, 측정자는 Claude Code(측정 subagent)다. 결과는 처음 잰 값 그대로이며, 다시 잰 것도 튜닝한 것도 없다.

## 대상과 조건

- **코드**: `b6c12349accf3132e93d59e41652bf76dd7ba05d`. `git archive`로 받은 원본에서 build한 binary를 그대로 다시 썼다. PR #45 head `3147e8e`와는 `git diff --stat b6c1234 3147e8e -- internal cmd api db web go.mod go.sum`이 비어 있다(문서만 다르다).
- **장비**: 측정 대상은 Mac mini M4 16 GB(이하 Mac 2), Docker Desktop(engine 29.10.2, VM에 할당된 메모리 7.75 GiB)이다.
  - 제품의 Compose stack(`scripts/compose.py up`)을 이 측정 전용 디렉터리, 전용 Compose project 이름, 전용 volume, 시험 데이터만으로 올렸다. 구성은 `control` container(웹 콘솔이 들어 있는 Control Plane, 그리고 Worker gateway)와 `db` container(PostgreSQL 18.7)다.
  - port는 web 28080, gateway 28443이다. Worker gateway는 gRPC와 WSS를 모두 켰다(`--gateway-wss`).
- **Worker**: 3개(w1, w2, w3) 모두 Mac 2에서 돌았다. 각자 상태 디렉터리가 있고, 같은 사용자의 personal scope를 동기화했다(`worker run --sync-dir`). 3개 모두 연결된 상태에서 B와 C를 쟀다.
- **사용자**: 계정은 하나(`bench`, owner)다. 이 계정으로 5개의 세션에 따로 로그인해 "동시 사용자 5"로 삼았다. 지금 구현된 API에는 다른 member를 만드는 연산이 없다.
- **부하(load average 1/5/15분)**:

| 시점 | Mac 1 | Mac 2 |
|---|---|---|
| 시작 16:03:46Z | 10.27 / 9.64 / 9.37 | 2.10 / 2.05 / 1.87 |
| 끝 16:20:13Z | 6.84 / 6.53 / 7.43 | 1.55 / 1.89 / 1.88 |

- **함께 돌던 것**:
  - Mac 2: 이 측정과 무관한 사용자 process가 돌았다(약 4.3 GB를 쓰는 Python process, 여러 개의 AI CLI process 등). 측정 시점에 Mac 2의 물리 메모리 사용은 13.45/16 GiB, swap 사용은 4.23/5 GiB였다.
  - Mac 1: 소유자의 다른 Docker container들이 돌았다.
  - 다른 agent가 가벼운 점검을 했는지는 확인하지 않았다.

## 결과 요약

| PRD 목표 | 측정값 | 판정 |
|---|---|---|
| line 26: P1 Control Plane/DB/Web 합산 idle 메모리 ≤ 4 GB (Mac mini M4 16 GB) | container 합(control+db) 중앙값 230 MiB(최소 167, 최대 294). VM 안에서 사용 중인 메모리 전체(MemTotal−MemAvailable) 중앙값 1,017 MiB(최대 1,120). host에서 본 Docker VM process는 RSS 최대 2,015 MiB, footprint 최대 1,817 MiB | **충족** (가장 넓게 잡은 값도 4 GB 아래) |
| line 20: 제어 API p95 500 ms (동시 사용자 5, Worker 3) | 같은 Mac(client가 Mac 2): 6,316 요청, 전체 p95 **31.5 ms**, p99 41.3, 최대 61.4. 다른 Mac(client가 Mac 1, SSH 터널): 4,878 요청, 전체 p95 **71.0 ms**, p99 89.7, 최대 146.0 | **충족** |
| line 20: 이벤트 반영 p95 2초 (연결 유지) | 변경 120건 모두 열린 stream에 도착했다. 요청 전송 → 이벤트 수신 p95 **301 ms**(최대 317) | **충족** |
| line 26: CLI 사용 메모리는 별도 측정 | Worker(CLI) RSS. 이전 두 Mac 측정(`b6c1234`): idle 30.9–34.7 MiB, 동기화 중 최대 40.2 MiB, 큰 디렉터리(파일 1,281개) 최대 56.8 MiB | 별도 기록(목표 없음) |

## A. idle 메모리 (PRD line 26)

- **방법**:
  - stack이 healthy가 되고(16:04:01Z) owner 설정을 마친 직후부터, Worker와 사용자 없이 16:04:51–16:10:45Z의 353 s 동안 표본을 모았다(내 선택: 안정을 따로 기다리지 않고 처음 1분도 넣었다). container 값은 5 s마다, host 값은 15 s마다 읽었다.
  - container 메모리는 `docker stats --no-stream`의 MemUsage다.
  - Docker VM 안의 메모리는 이 측정의 `db` container 안에서 `/proc/meminfo`를 읽었다. container는 VM의 meminfo를 그대로 본다.
  - host에서 VM이 차지한 양은 `ps -o rss`(VM process의 RSS)와 `top -l 1 -pid <VM> -stats mem`(physical footprint)으로 읽었다. 둘 다 관리자 권한이 필요 없다. VM process는 Virtualization.framework의 `com.apple.Virtualization.VirtualMachine`이다.
  - Docker Desktop의 다른 host process(backend 등)는 RSS 합으로 따로 적었다.

| 항목 | 최소 | 중앙값 | 최대 | 단위 |
|---|---|---|---|---|
| container `control` | 33.4 | 95.8 | 160.4 | MiB |
| container `db` | 133.1 | 133.9 | 142.7 | MiB |
| **control + db 합** | **167.2** | **230.0** | **294.2** | MiB |
| VM 안: MemTotal − MemAvailable | 932 | 1,017 | 1,120 | MiB |
| Docker VM process RSS (host, `ps`) | 1,677 | 1,756 | 2,015 | MiB |
| Docker VM process footprint (host, `top`) | 1,790 | 1,816 | 1,817 | MiB |
| 다른 Docker Desktop host process RSS 합 | 559 | 790 | 857 | MiB |

- idle 동안 container CPU는 평균 1.25%, 최대 4.6%였다.
- 참고로 B 부하 중(같은 Mac, 155 s) control+db 합은 중앙값 270 MiB, 최대 443 MiB였다. VM 안의 사용 중 메모리는 최대 1,286 MiB, VM process footprint는 최대 2,025 MiB였다.
- **판정 근거(내 선택)**:
  - PRD의 "Control Plane/DB/Web 합산"은 container 둘(control에 웹 콘솔이 들어 있다)의 합으로 읽었다. 이 값은 최대 294 MiB다.
  - VM의 고정비(커널, Docker engine)를 넣어 가장 넓게 잡더라도, VM process의 host footprint와 Docker Desktop host process를 더한 값이 약 2.7 GiB(1,817 + 857 MiB)다. 둘 다 4 GB 아래다.
  - VM process RSS에는 VM이 한 번 만지고 아직 돌려주지 않은 page가 들어 있다. 그래서 VM 안에서 사용 중인 양보다 크다.

## B. 제어 API p95 (PRD line 20)

- **연산**: OpenAPI의 `x-implemented-tags`(auth, tenants, projects, workers, config, events)에 속한 연산 가운데 다음을 섞었다.
  - 읽기 90%: `getSession` 10, `listTenants` 5, `listProjects` 10, `getProject` 10, `listWorkers` 15, `listConfigScopes` 15, `listRevisions` 15, `listRevisionFiles` 10.
  - 쓰기 10%: `createProject` 5, `createWorkerEnrollmentCode` 5. 쓰기에는 모두 `Idempotency-Key`를 붙였다.
  - 숫자는 가중치이고, 비율은 내가 정했다.
  - 넣지 않은 연산: 로그인·로그아웃·설정·tenant 전환·tenant 만들기(세션과 계정을 바꾼다), enroll·revoke(Worker 3개를 유지해야 한다), bundle 올리기·게시·rollback(C에서 따로 썼다), events(C).
- **부하**: 사용자 5명이 각자 순서대로 요청을 보냈다. 요청 사이에는 0–200 ms를 무작위로 쉬었다(think time, 내 선택). 각 조건을 150 s 동안 돌렸다.
- **client**: Python 3.9 표준 library(`urllib`)다. 요청마다 새 TCP·TLS 연결을 연다(keep-alive 없음). 그래서 숫자에는 매 요청의 TLS handshake가 들어 있다. 시간은 client가 요청을 보내기 직전부터 응답 본문을 다 읽은 때까지다(`time.perf_counter`).

**같은 Mac (client가 Mac 2, 127.0.0.1)**: 6,316 요청, 42.1 req/s.

| 연산 | 수 | 최소 | 중앙값 | p95 | p99 | 최대 | 오류 |
|---|---|---|---|---|---|---|---|
| createProject | 325 | 6.5 | 10.2 | 15.1 | 19.1 | 22.2 | 0 |
| createWorkerEnrollmentCode | 276 | 5.5 | 9.3 | 14.1 | 16.3 | 17.6 | 271 (429) |
| getProject | 677 | 5.4 | 8.8 | 13.5 | 16.3 | 21.4 | 0 |
| getSession | 608 | 4.9 | 8.5 | 12.8 | 15.4 | 17.7 | 0 |
| listConfigScopes | 968 | 5.7 | 9.5 | 13.8 | 17.3 | 21.2 | 0 |
| listProjects | 589 | 5.6 | 9.4 | 13.8 | 16.5 | 18.9 | 0 |
| listRevisionFiles | 652 | 21.4 | 31.3 | 44.3 | 50.5 | 61.4 | 0 |
| listRevisions | 953 | 5.6 | 9.5 | 14.1 | 16.5 | 27.1 | 0 |
| listTenants | 302 | 5.3 | 8.9 | 13.3 | 15.4 | 17.8 | 0 |
| listWorkers | 966 | 6.1 | 9.8 | 15.2 | 17.4 | 20.8 | 0 |
| **전체** | **6,316** | **4.9** | **9.6** | **31.5** | **41.3** | **61.4** | **271** |

**다른 Mac (client가 Mac 1, 같은 LAN, SSH 터널로 Mac 2의 127.0.0.1:28080에 연결)**: 4,878 요청, 32.5 req/s. 두 Mac 사이의 ping RTT는 3.9/7.5/26.1 ms(최소/평균/최대)였다.

| 연산 | 수 | 최소 | 중앙값 | p95 | p99 | 최대 | 오류 |
|---|---|---|---|---|---|---|---|
| createProject | 245 | 32.3 | 45.5 | 64.9 | 82.5 | 118.1 | 0 |
| createWorkerEnrollmentCode | 276 | 28.8 | 44.9 | 64.5 | 77.8 | 108.3 | 276 (429) |
| getProject | 504 | 29.2 | 44.1 | 62.0 | 82.9 | 115.2 | 0 |
| getSession | 498 | 26.8 | 44.2 | 61.7 | 74.7 | 93.4 | 0 |
| listConfigScopes | 724 | 29.7 | 44.9 | 62.4 | 74.9 | 122.9 | 0 |
| listProjects | 461 | 30.6 | 45.8 | 65.7 | 79.2 | 130.0 | 0 |
| listRevisionFiles | 472 | 48.0 | 67.3 | 92.8 | 115.7 | 146.0 | 0 |
| listRevisions | 713 | 29.3 | 45.5 | 67.6 | 83.9 | 121.4 | 0 |
| listTenants | 228 | 30.4 | 44.5 | 60.0 | 68.4 | 79.2 | 0 |
| listWorkers | 757 | 31.9 | 46.3 | 65.1 | 77.2 | 88.4 | 0 |
| **전체** | **4,878** | **26.8** | **46.3** | **71.0** | **89.7** | **146.0** | **276** |

- **오류**:
  - 모든 오류는 `createWorkerEnrollmentCode`의 HTTP 429 `too_many_enrollment_codes`다. 같은 Mac에서 271/276, 다른 Mac에서 276/276이었다.
  - 이것은 아직 쓰이지 않은 enrollment code의 개수 상한이 동작한 것이다. 같은 Mac 실행의 처음 5건은 성공했고, 그 뒤는 거절됐다. 다른 Mac 실행은 같은 stack에서 이어 돌았으므로 모두 거절됐다.
  - 서버가 의도해서 거절한 응답이고, 지연은 다른 쓰기와 같다. 그 외 연산의 오류는 0이다.
  - 혼합 비율은 바꾸지 않았다. 나중에 보니 이 연산을 반복하면 상한에 걸리는 혼합이었다.
- **해석**:
  - 같은 Mac의 값은 서버가 쓴 시간에 가깝다. 다만 매 요청의 TLS handshake가 들어 있다.
  - 다른 Mac의 값에는 LAN 왕복과 SSH 터널(암호화, 다중화)이 더해진다.
  - 가장 느린 연산은 `listRevisionFiles`다. 같은 Mac에서 p95가 44 ms다.

## C. 이벤트 반영 p95 (PRD line 20, 연결 유지)

- **방법**:
  - 로그인한 세션 하나로 `GET /v1/events` stream을 열어 두었다(`ready`를 받은 뒤에 시작).
  - 다른 세션은 personal scope에 `POST /v1/config/scopes/{id}/rollback`을 120번 보냈다. 두 revision의 내용을 번갈아 복원했고, 요청 사이에는 0.5–1.5 s를 무작위로 쉬었다. 각 rollback은 새 revision을 commit하고 `config.published` 이벤트를 낸다.
  - 이벤트는 `data.revisionId`로 응답의 revision과 짝지었다.
  - client는 Mac 2에서 돌았다. 양 끝 모두 Mac 2 host의 한 시계(`time.time()`)로 쟀으므로 offset 보정이 필요 없다.
- **commit 시각의 기준(내 선택)**: commit은 rollback 요청을 보낸 뒤, 응답을 받기 전 어느 순간에 일어난다. 그래서 "요청 전송 → 이벤트 수신"을 지표로 삼았다. 이 값은 실제 반영 시간보다 길게 나오는 쪽의 상한이다.

| 지표 | n | 최소 | 중앙값 | p95 | 최대 |
|---|---|---|---|---|---|
| **요청 전송 → 이벤트 수신 (ms)** | 120 | 65.3 | 208.7 | **301.3** | 317.4 |
| 응답 수신 → 이벤트 수신 (ms) | 120 | −48.8 | −14.9 | −4.7 | −4.4 |
| rollback 요청 자체의 시간 (ms) | 120 | 72.1 | 225.0 | 336.3 | 361.4 |

- 120/120에서 이벤트가 HTTP 응답(202)보다 먼저 도착했다(음수).
- 보조 지표: 서버가 적은 `occurredAt` → 수신은 `config.published` 120건이 1.7–3.5 ms(p95 3.2), 같은 시간에 Worker가 보고한 `config.applied` 357건이 1.2–7.8 ms(p95 6.0)였다.
  - 이 값은 두 시계를 쓴다. `occurredAt`은 Docker VM의 시계이고, 수신은 host의 시계다. 두 시계 사이의 offset은 재지 않았다.
  - Docker Desktop은 VM 시계를 host에 맞추고, 측정 중 음수가 하나도 없었다. 그래도 이 숫자는 참고로만 적는다.

## 하지 않은 것, 한계

- Worker connect·disconnect·revoke 이벤트의 반영은 재지 않았다. 대신 commit을 client가 직접 일으키는 `config.published`를 120건 썼다.
- 사용자는 한 계정의 5개 세션이다. 서로 다른 member 5명은 아니다. 지금 API로는 member를 만들 수 없다.
- client는 keep-alive를 쓰지 않는다. 브라우저처럼 연결을 다시 쓰면 숫자는 더 작아질 것이다(확인하지 않음).
- 같은 Mac 측정에서는 client가 서버와 CPU를 나눠 썼다.
- idle 메모리는 stack을 올리고 약 1–7분 뒤의 6분짜리 창이다. control 메모리는 33–160 MiB 사이를 오르내렸다(원인은 확인하지 않았다). 오래 둔 뒤의 값은 재지 않았다.
- Mac 2는 측정 중 swap을 4.2 GB 쓰고 있었다(다른 process 때문). 이 메모리 압박이 숫자에 준 영향은 따로 재지 않았다.

## 파일 (이 디렉터리)

- `load_same_mac.csv`, `load_cross_mac.csv`: 요청마다 client, 사용자 번호, 시작 시각, 연산, method, status, ms, 오류를 담았다.
- `events.csv`: 변경마다 status, seq, 전송·응답·이벤트 시각, `occurredAt`, 두 지연을 담았다.
- `events_other_events.csv`: 같은 stream에 온 다른 이벤트(주로 `config.applied`)의 수신 시각과 `occurredAt`이다.
- `memory_idle.csv`, `memory_load_same_mac.csv`: 표본별 container 메모리, CPU, host·VM 메모리다.
- `tables.md`: 위 표들이다(도구 출력).
- `load_start_end.txt`: 시작과 끝의 부하다.
- `tools/`: 측정 도구(`nfr_client.py`, `mem_sampler.sh`, `workers.sh`, `analyze_nfr.py`).

## 정리

- Worker 3개를 SIGINT로 멈추고 API로 revoke했다(200 ×3).
- Compose project를 `compose.py down`으로 내리고, container·network를 지웠다. 이 project의 PostgreSQL volume도 지웠다.
- 이 측정을 위해 Mac 2에 새로 pull된 image 2개(`postgres:18.7@sha256:3eab16bc…`, `gitleaks:v8.30.1@sha256:c00b6bd0…`, pull 시각 16:03–16:04Z)를 지웠다.
- Mac 2의 lab 디렉터리를 지웠다. Mac 1의 SSH 터널을 닫았다.
- Mac 2에 원래 있던 container 2개(6개월 전에 종료된 것), 다른 image와 volume, tmux session, runner는 건드리지 않았다.
