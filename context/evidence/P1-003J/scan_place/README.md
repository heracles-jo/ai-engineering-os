# P1-003J · 비밀 검사에만 쓰는 파일의 자리 (2026-12-26)

[ADR-014](../../../../docs/adr/ADR-014.md)의 2026-12-26 추가의 증거다. 구현한 agent의 자체 검증이고 독립 리뷰가 아니다. 기준은 main `b329f7b`다.

**이 변경이 보이는 것은 검사에 드는 시간이 준다는 것까지다. "2,000개가 30초 안에 닿는다"는 보이지 않는다**: 바꾼 뒤에도 30초를 넘은 표본이 있다.

## 시험
아래 표는 `e2aa8fc`(독립 리뷰 1차 뒤의 수정)의 것이다. 첫 code `da235d4`에서 한 것은 그렇게 적었다. **지금의 code에서 돌린 것은 다음 절("너무 긴 경로")이다.** `mutations.txt`, `linux.txt`, `rollback.txt`는 지금 code의 출력으로 바꿨다: 표의 결과는 그때의 것이다.

| 무엇 | 어디 | 결과 | 파일 |
|---|---|---|---|
| `make go-check`(형식, vet, 모든 단위 test, build) | Mac 2 | 통과 | |
| `internal/configrepo`, race detector | Mac 2 | 통과([race_mac2.txt](race_mac2.txt)) | |
| 변형 57개 | Mac 2 | 모두 검출 | [mutations.py](mutations.py), [mutations.txt](mutations.txt) |
| `make docs-check compose-check contract-check` | Mac 1 | 통과 | |
| 정말로 찬 2 MiB tmpfs, Compose의 사용자, 다른 사용자, memory | Linux container, network 없음 | 통과. 져야 하는 변형은 졌다 | [linux.sh](linux.sh), [linux.txt](linux.txt) |
| 앞의 build(`b329f7b`)로 되돌리기: 절차서의 명령을 그대로 꺼내 돌렸다 | Mac 1 | 통과 | [rollback.sh](rollback.sh), [rollback.txt](rollback.txt) |
| 새 test를 이 변경 전의 code에 | Mac 1, 첫 code의 test | 모두 실패(기록의 나이, link를 한 번 읽는 것, 소유자, 다른 사용자의 directory의 test는 돌리지 않았다) | [tests_before.txt](tests_before.txt) |
| **통합 test 전체** | Mac 2, **첫 code `da235d4`** | 통과. **마지막 code로는 돌리지 않았다**: Mac 2에 `postgres:18.7` image가 없고 내려받지 않기로 했다 | [integration_mac2.txt](integration_mac2.txt) |
| **화면의 검사(`make web-check`)** | Mac 1, 첫 code에서 `make check`의 일부로 | 통과. 그 뒤 화면은 바뀌지 않았다 | |

`linux.sh`를 돌린 뒤에 제품 code는 바뀌지 않았고 test 셋이 더해지거나 엄해졌다.

## 너무 긴 경로 (독립 리뷰, `dc13cda`의 L11)
파일을 `os.Root`로 쓰면서 전체 경로가 system의 한도를 넘는 파일도 써졌고, gitleaks는 전체 경로로 열지 못하는 파일을 말없이 건너뛰었다. 파일 이름을 보는 규칙만 잡는 비밀이 그렇게 받아들여졌다. 그 전의 code는 쓰지 못해 거부했다. 이 test를 `dc13cda`에 돌린 것이 [long_before.txt](long_before.txt)다: 한도에서는 찾고, **1 byte만 넘어도 받아들였다**. macOS와 Linux 모두.

| | 경로의 한도 | 임시 directory(link를 푼 것) | 지금 |
|---|---|---|---|
| macOS | 1,023 byte | 568 byte까지 | 그 안에서는 gitleaks가 비밀을 찾는다. 넘으면 저장소가 열리지 않고, 시작의 확인을 건너뛰게 해도 올리기가 `scan.failed`다 |
| Linux(container) | 4,095 byte | 3,640 byte까지 | 같다 |
| Windows | | | code를 읽기만 했다. `NOT_VERIFIED` |

함께 고친 test: 잠그는 것이 연 그것인지, lock을 못 잡으면 닫는지, `removeEmpty`가 주인을 보는지(root가 필요해 `linux.sh`에서만 돈다), 이름을 빼앗긴 뒤에 파일의 쓰기까지 가는지(파일 하나하나의 뒤에서 빼앗는다), 시간이 다한 것을 기다린 뒤 보는지.

돌린 것(`dd2175c`. `mutations.txt`와 `linux.txt`는 위 절에 적은 만큼 새로 돌렸다):

| 무엇 | 어디 | 결과 |
|---|---|---|
| `go test -race`: `configspec`, `dirlock`, `configrepo`, `worker`, `worker/configsync`, `gateway`, `controlplane`, `telemetry`, `cmd/controlplane`, `cmd/worker` | Mac 2 | 통과 |
| `go test ./...` | Mac 2 | 통과 |
| 변형 80개 | Mac 2 | 80개를 모두 test가 잡는다([mutations.txt](mutations.txt)) |
| `go vet ./...`, darwin·linux·windows의 arm64·amd64 | Mac 1 | 통과 |
| `linux.sh` | Mac 1 | 통과([linux.txt](linux.txt)) |
| `rollback.sh` | Mac 1 | 통과([rollback.txt](rollback.txt)) |
| 통합 test | | **돌리지 않았다**: Mac 2에 `postgres:18.7` image가 없다. CI가 돌린다 |

## 미리 아는 이름 (독립 리뷰, `dd2175c`의 N7)
시작의 확인이 임시 directory에서 정해진 이름 하나(`aeos-scan-`과 0 서른둘)를 물었다. 공용 `/tmp`에서 다른 사용자가 그 이름에 무엇을 두면 서버가 시작하지 않았다. 지금은 검사의 directory와 같은 함수가 뽑은 난수 이름을 묻는다. `TestOpenAsksForNoNameOthersCanTake`가 그 이름에 네 가지를 둔다([known_name.txt](known_name.txt)):

| 그 이름에 둔 것 | `dd2175c`, macOS | `dd2175c`, Linux | 고친 뒤, 둘 다 |
|---|---|---|---|
| 파일 | 열리지 않는다 | 열리지 않는다 | 열린다 |
| 아무도 들어갈 수 없는 directory | 열리지 않는다 | 열리지 않는다 | 열린다 |
| 자신을 가리키는 link | 열리지 않는다 | 열리지 않는다 | 열린다 |
| 깊은 directory로 가는 link | 열리지 않는다 | 열린다(Linux는 link가 가리키는 길이를 세지 않는다) | 열린다 |

돌린 것(Mac 1): `internal/configrepo` 전체를 `go test -race`로, `go vet ./...`를 여섯 대상으로, `linux.sh`([linux.txt](linux.txt)를 그 출력으로 바꿨다), `make docs-check`: 모두 통과. 변형은 더한 하나와 닿는 둘만 돌렸다: 모두 test가 잡는다. 다른 package의 test, 나머지 변형, `rollback.sh`, 통합 test는 이 수정 뒤에 돌리지 않았다. 임시 directory에서 server가 정해진 이름을 묻는 곳은 이것 하나였다: 시작 시험과 검사는 난수 이름을 만들고, 치우기와 절차서의 명령은 기록에 있는 난수 이름만 본다.

## 이름으로 여는 것 (독립 리뷰, `03ed7ad`의 N1–N4)
치우는 쪽이 쓰이고 있는 directory의 lock을 기다리는 사이 검사가 끝나고, 비는 이름에 다른 사용자가 FIFO를 놓으면, 치우는 쪽이 `scanner/`의 lock을 잡은 채 끝없이 멈췄다(N1). 같은 까닭의 것을 이 변경 전체에서 찾았다. `03ed7ad`의 code에서 실패를 먼저 보았다([names_before.txt](names_before.txt), Mac 1).

| 무엇 | `03ed7ad`에서 | 고친 뒤 |
|---|---|---|
| N1: 이름에 FIFO, 또는 FIFO로 가는 link | 치우기가 끝나지 않는다 | 이름은 한 번만, directory일 때만, link를 따라가지 않고 기다리지 않고 연다. 연 그것을 잠근다 |
| directory로 가는 link | 가리키는 directory를 잠갔다 | 거부한다 |
| 검사할 파일의 쓰기: 쓰이고 있는 directory가 지워지고 이름을 빼앗겼을 때(직접 찾은 것) | FIFO에서 멈췄고, link면 서버 자신의 파일을 덮어썼다 | 이름이 아니라 열어 둔 directory를 통해 쓴다 |
| N2: 취소되었거나 시간이 다했고 lock은 비어 있다 | "another process holds its lock" | 취소되었다거나 시간이 다했다고 한다 |
| N3: directory를 만들고 lock을 잡지 못했다(Windows에서 lock 파일이 남는다) | 파일을 미리 두어 흉내 내면 directory와 기록이 남았다 | 남지 않는다. **Windows에서 돌린 것이 아니다**: vet만 했다 |
| N4: 절차서의 명령을 다른 directory에서, 또는 읽을 수 없는 `scanner/`로 | "nothing is left" | `cannot look in: scanner/ of this directory` |

돌린 것(`dc13cda`. `mutations.txt`와 `linux.txt`는 그 뒤 지금 code의 출력으로 바꿨다):

| 무엇 | 어디 | 결과 |
|---|---|---|
| `go test -race`: `dirlock`, `configrepo`, `worker`, `gateway`, `controlplane`, `telemetry`, `cmd/controlplane`, `cmd/worker` | Mac 2 | 통과 |
| `go test ./...` | Mac 2 | 통과 |
| 변형 75개(새 code의 것 15개) | Mac 2 | 모두 검출([mutations.txt](mutations.txt)) |
| `go vet ./...`, darwin·linux·windows의 arm64·amd64 | Mac 1 | 통과 |
| `linux.sh` | Mac 1 | 통과([linux.txt](linux.txt)) |
| `rollback.sh`, 절차서의 명령을 BusyBox와 Debian의 dash에서 | Mac 1 | 통과([rollback.txt](rollback.txt), 뒤의 둘은 기록 파일이 없다) |
| 통합 test | | **돌리지 않았다** |
| 검사에 드는 시간(파일을 `os.Root`로 쓴 뒤) | | **다시 재지 않았다**: 아래의 시간은 앞의 code의 것이다 |

변형의 앞선 실행에서 둘이 살아남았다. 하나는 이제 겹치는 확인(만든 직후 이름을 한 번 더 보는 것)이라 code와 변형을 함께 뺐다: 쓸 자리를 열 때 같은 것을 댄다. 다른 하나는 test의 빈틈이라 경우를 더했다. 그 뒤 위의 표 전체를 다시 돌렸다.

`linux.sh`는 두 번 고쳤다. "차례도 확인도 없는 변형은 져야 한다"가 한 번의 실행에서 지지 않았다(370번 가운데 실패 0): 드문 경합이라 한 번으로는 알 수 없으므로 다섯 번까지 돌리고 실행마다 적는다. 정해진 순서의 test(변형의 "차례"와 "이름")가 규칙 자체를 본다. 그리고 다른 사용자의 process가 먼저 끝나며 test를 죽인 일(137)이 있어, test가 끝난 뒤에 끝내게 했다.

## 독립 리뷰 2차 뒤의 수정
먼저 `ef0b2cc`에서 재현했다(Mac 1).

| 지적 | 재현한 것 | 고친 뒤 |
|---|---|---|
| 취소된 시작이 `scanner/`의 lock을 계속 기다린다(Codex 관찰, Claude L7) | 1초 뒤 취소, 기록 둘: 60초. 올리기는 취소되면 바로 끝났다(고칠 것이 없었다) | 취소되면 바로 끝난다 |
| 기록마다 따로 기다린다(Claude L7) | 기다림을 0.5초로 줄이고 기록 20개: 10.5초 | 기록 수와 관계없이 한 번 |
| lock을 놓은 뒤 이름으로 다시 지운다(Codex 관찰) | 첫 지우기가 실패하면 lock이 비어 있는 채로 두 번째를 했다 | 한 번만 한다. 남으면 다음 치우기의 일이다 |
| 사본이 남았는데 절차서의 명령이 `nothing is left`라고 한다(Codex 관찰) | 들어갈 수 없는 임시 directory: 기록을 지우고 그렇게 말했다 | 기록을 두고 `cannot look in:`이라고 한다. 사본을 이름으로도 찾는다([rollback.txt](rollback.txt)) |
| 시작 시험의 마지막 확인에 test가 없다(Claude L9) | 그 확인을 뺀 변형 | test가 검출한다 |

Mac 1에서 차례로: `go test -race ./internal/configrepo`, `./cmd/controlplane`, `./internal/controlplane`, `make docs-check`, `rollback.sh` 통과. 변형은 이 수정에 닿는 것만 돌렸다([mutations_round2.txt](mutations_round2.txt)). 모두 검출했다. Windows의 지우기는 build와 vet만 했다. 통합 test와 `linux.sh`는 이 수정 뒤에 돌리지 않았다.

## 치우는 쪽과 검사의 경합 (독립 리뷰 1차: Codex M1, Claude M1)
첫 code에서는 만들어졌고 아직 lock이 없는 directory를 치우는 쪽이 지울 수 있었고, Claude reviewer는 다른 사용자가 그 이름을 가져가 token이 든 올리기 370번 가운데 1번이 받아들여지는 것을 보였다. 고친 것은 ADR-014의 추가 5번이다(차례, 이름과 물건). 확인한 것:

- 기록, 만들기, lock의 사이마다, 그리고 쓴 뒤와 검사한 뒤에 치우기를 부른다. 같은 서버에서와 다른 process에서. 앞의 셋에서는 기다리고, 어디서도 지우지 않으며, 올리기는 받아들여진다.
- lock 뒤, 쓴 뒤, 검사한 뒤에 그 이름을 비우거나, 깨끗한 파일이 든 다른 directory나 link로 바꾼다: 비밀이 든 revision은 받아들여지지 않고 `scan.failed`이며, 이름을 가져간 것은 지워지지 않는다. 검사 뒤에 보는 것을 뺀 변형에서는 이 test가 받아들여진 비밀을 잡는다.
- Linux container에서 uid 502가 비는 이름을 모두 가져가고 uid 501의 서버가 쉬지 않고 치우는 동안 token이 든 것을 370번 올렸다: 370번 모두 token 때문에 거부, 검사 실패 0, 받아들임 0, 다른 사용자가 읽은 파일 0. 차례를 뺀 변형에서는 검사 실패 3, 받아들임 0. 둘 다 뺀 변형에서는 검사 실패 1, 받아들임 0이다(지금 code의 `linux.txt`. 실행마다 다르고 0인 때도 있다): **reviewer가 본 받아들임 자체는 이 실행에서 다시 나오지 않았다.** 받아들여질 수 있다는 것은 위의 정해진 순서의 test가 보인다.

`e2aa8fc`에서 변형의 첫 실행(57개)은 51개를 검출했다. 둘은 build되지 않아 변형을 고쳤고, 넷은 살아남아 test를 더하거나 엄하게 했다.

## memory
[linux.txt](linux.txt)의 끝에 매개변수와 표본이 있다. revision은 한도에 맞췄다: manifest를 넣어 파일 2,000개, 16,725,480 byte(파일마다 directory 1단계)와 16,775,887 byte(허용되는 가장 깊은 15단계). 한도는 16,777,216 byte다. 넷을 동시에 검사했고, 파일·inode·slab·container 전체를 같은 때에 5 ms 간격으로 읽었다.

| | 1단계 | 15단계 |
|---|---|---|
| 파일, 계산 | 190 MiB | 190 MiB |
| 파일, 잰 최대 | 190 MiB | 190 MiB |
| inode | 24,016 | 135,960 |
| slab이 는 것, 잰 최대 | 31 MiB | 103 MiB |
| 파일과 slab, 같은 때의 최대 | 221 MiB | 293 MiB |
| container 전체의 최대(gitleaks, git, test 자신의 파일을 넣은 것) | 710 MiB(앞 106) | 834 MiB(앞 296) |

앞의 판은 15단계를 파일 1,900개로 쟀는데 그 수를 적지 않았고 기본값으로는 한도를 넘었다(Codex M2). 그 수와 도구는 지웠다.

## 앞과 뒤 (두 Mac, 파일 2,000개, directory마다 20개)
**첫 code `da235d4`로 잰 것이다.** 마지막 code가 더한 것은 lock 하나와 확인 두 번이고, 두 Mac의 실행은 다시 하지 않았다. 서버의 받기만 Mac 2에서 두 code를 번갈아 다시 쟀다([native_mac2.txt](native_mac2.txt)): 첫 code와 마지막 code 모두 중앙값 약 1.00초(각각 32번, 0.98–1.04초와 0.98–1.06초).

trace를 넣은 사본 둘을 번갈아 돌렸다: 앞은 `52b8242`(설정 저장소는 main과 같다), 뒤는 거기에 이 변경만. 실행 넷, 쪽마다 추가·수정 표본 16개([measured.txt](measured.txt)). load는 Mac 1의 1분 평균이고 **표본의 앞과 뒤에만 쟀다: 도중의 값은 없다.** 실행 넷 동안 다른 agent가 Mac 1에서 일하고 있었고(그 작업 tree의 파일 시각이 그 사이에 있다), 무엇을 언제 돌렸는지는 여기 기록에 없다. 두 쪽의 load가 같지 않았다(시작 때의 중앙값 앞 12, 뒤 29).

| | 앞: 중앙값 / 최대 | 뒤: 중앙값 / 최대 |
|---|---|---|
| 사본 쓰기 | 1.5 / 48.6초 | 0.1 / 0.3초 |
| gitleaks 두 번 | 1.5 / 17.8초 | 0.5 / 2.1초 |
| 검사 전체 | 3.9 / 86.1초 | 0.6 / 3.5초 |
| 서버가 받는 데 | 4.2 / 90.8초 | 1.1 / 9.0초 |
| 저장에서 상대의 파일까지 | 22.9 / 124.6초 | 20.9 / 59.5초 |
| 30초를 넘은 표본 | 16개 가운데 2 | 16개 가운데 6 |

**전체 시간으로는 앞과 뒤를 가릴 수 없다.** 30초를 넘은 표본의 시간을 겹치지 않게 나눈 것이다(초, [parts.txt](parts.txt)). "보내는 Worker"는 저장을 알아채고 가라앉기를 기다리고 묶는 것, "git"은 서버가 bind mount에서 돌리는 것(받기, 검사 안의 읽기, 상대에게 주기), "그 밖"은 전송과 database와 나머지다.

| 표본 | load 앞→뒤 | 전체 | 쓰기 | gitleaks | 지우기 | git | Promote | 그 밖 | 보내는 Worker | 받는 쪽 적용 |
|---|---|---|---|---|---|---|---|---|---|---|
| 앞 B→A 추가 | 12→51 | 124.6 | 48.6 | 17.8 | 19.1 | 5.2 | 3.8 | 1.2 | 16.1 | 12.8 |
| 앞 B→A 수정 | 52→40 | 77.9 | 39.5 | 16.9 | 1.1 | 3.2 | 0.2 | 1.1 | 14.1 | 1.8 |
| 뒤 A→B 추가 | 22→38 | 32.2 | 0.1 | 1.0 | 0.0 | 3.2 | 1.9 | 1.0 | 23.0 | 1.9 |
| 뒤 A→B 수정, revision 2개 | 41→61 | 59.5 | 0.3 | 3.1 | 0.0 | 8.2 | 4.8 | 1.8 | 40.4 | 0.8 |
| 뒤 B→A 추가 | 75→76 | 38.6 | 0.2 | 1.3 | 0.0 | 5.1 | 4.5 | 1.4 | 14.8 | 11.4 |
| 뒤 B→A 수정 | 77→87 | 38.4 | 0.3 | 2.1 | 0.0 | 6.5 | 4.8 | 2.5 | 15.0 | 7.1 |
| 뒤 A→B 추가, revision 2개 | 95→82 | 52.9 | 0.2 | 3.0 | 0.1 | 9.6 | 4.4 | 1.5 | 33.4 | 0.6 |
| 뒤 A→B 수정 | 72→62 | 34.0 | 0.1 | 1.6 | 0.0 | 3.7 | 1.8 | 1.0 | 24.8 | 1.0 |

- 검사에 드는 부분(쓰기, gitleaks, 지우기)은 느린 표본에서 앞 57.5·85.5초, 뒤 1.1–3.4초다. 앞의 느린 표본은 둘뿐이다.
- 뒤의 느린 표본에서 남은 것은 Worker 쪽이 가장 크다: 보내는 쪽 14.8–40.4초(revision 둘로 나뉜 표본이 33초 이상), 받는 쪽의 적용 0.6–11.4초. 파일 저장이 끝난 뒤 가라앉기를 기다리는 시간은 조용할 때도 약 14초다.
- 서버의 git과 Promote가 5.1–14.0초다. bind mount에 있는 부분이고, 이 변경은 건드리지 않았다. 조용할 때는 합이 약 0.6초다.
- database만의 시간은 따로 재지 않았다: 전송과 합쳐 1.1초 이하다.
- 같은 받기를 Mac 2의 자기 file system에서(Docker 없이, load 2, 다섯 번씩) 돌리면 받기 0.95–0.99초, Promote 0.03초다([native_mac2.txt](native_mac2.txt)). 다른 장비이고 load가 낮다: 차이 가운데 얼마가 bind mount의 것이고 얼마가 load의 것인지는 이것으로 가르지 못한다.

**뺀 것.** load를 일부러 걸어 비교한 실행 둘(10:38:45, 10:46:10 UTC 시작)은 표에 없다. 뒤의 것에는 다른 agent가 일부러 건 load(10:46–10:55)가 겹쳤고, 앞의 것은 짝이 없다.

## 2분 한도
바꾼 뒤 검사는 가장 길 때 3.5초, 받기 전체는 9.0초다(시작 load 최대 95). 앞에서는 86.1초였고, 원인을 찾던 실행에서는 103.4초였다([diagnosis_sample.txt](diagnosis_sample.txt)). 잰 크기(약 1.7 MB)와 load에서는 한도에 가깝지 않다. 16 MiB의 revision을 bind mount와 높은 load에서 재지는 않았다. 한도는 바꾸지 않았다.
