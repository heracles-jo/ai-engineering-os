# 교차 실행 (P1-003J, 소유자 결정 29의 5번)

두 build의 Worker를 같은 disk의 같은 directory에 차례로 돌리는 driver와 명령이다. 무엇을 돌렸고 무엇이 나왔는지는 [../README.md](../README.md)의 "저장 형식의 표"에 있다.

- `driver_test.go.txt`, `quiet_common.go.txt`, `quiet_main.go.txt`, `quiet_new.go.txt`: build마다의 tree의 `internal/worker/configsync/`에 `_test.go`로 복사해 그 build의 test binary로 만든다. 이 저장소에서는 compile되지 않는다(확장자가 `.txt`다).
- `run.sh`: tree와 binary를 만들고(`prep`) 절 A–L을 돌린다(`prep`에 `XB_DEVS=""`를 주면 절 I의 중간 build 일곱을 만들지 않는다). `XB_HOME`(빈 scratch directory)과 `XB_REPO`(이 저장소)를 준다. 저장소에는 아무것도 쓰지 않는다.
- `analyse_af.py`, `analyse_gi.py`, `analyse_k.py`: 결과 파일을 읽어 절마다 적는다. `analyse_k.py`는 기대와 다른 것이 하나라도 있으면 0이 아닌 값으로 끝난다.

실행 때 쓴 사본에서 directory 이름만 환경 변수로 바꾼 것이다. 이 꼴로는 절 A와 H만 다시 돌려 보았다. 결과 파일은 두지 않았다(1,297개이고 실행 때의 directory 이름이 들어 있다).

(2026-12-28 추가) 절 K는 소유자 결정 36 뒤에 더했다: RECOVERY "Worker를 옛 build로 되돌린다"를 끝까지 밟고(이 build로 모두 풀기 → 옆으로 옮기기 → main의 build가 처음부터 받아 일하기) 다시 이 build로 돌아온다.

(2026-12-29 추가, 리뷰 23차 뒤) 절 L은 이 branch의 그 앞 build(`72c3912`, `XB_PREV`)와 이 build를 두 방향으로 돌린다. 두 build의 장부는 version이 같고 저장 형식이 같다: 쉬고 있는 PC와 적용의 일곱 걸음에서 멈춘 PC를 서로 이어받는다. 보류된 파일 곁에 대소문자만 다른 이름이 하나 더 있다(가르는 volume에서). 표는 `analyse_l.py`가 만든다.

(2026-12-31 추가, 소유자 결정 42) 절 M은 답을 받지 못한 제안을 지닌 state directory를 이어받는다. main의 build(`XB_MAIN`)와 이 branch의 push된 build(`XB_PREV`. `sent.bundle`을 남긴다)가 제안을 하나나 여럿 보내고 답을 받지 못한 채 멈춘다. 그 뒤의 저장을 그 build가 본 것과 보지 못한 것이 있고, 보낸 것은 끝내 게시되지 않거나, 그 첫째나 마지막이 이 build의 첫 look 앞, look 사이, look 둘 뒤에 게시된다: 이력 스물여덟이다. 이어받은 뒤에는 RECOVERY의 되돌리는 걸음을 밟아 앞 build로 갔다가 다시 온다. 이력마다 앞 build가 저 혼자 계속한 것(`-ref`)을 나란히 두고 견준다. driver의 더한 부분은 `unanswered.go.txt`이고 표는 `analyse_m.py`가 만든다. 이 절은 Linux container에서도 돌렸다(`prep`에 `GOOS=linux GOARCH=arm64 CGO_ENABLED=0`, 실행은 container 안).

(2027-01-01 추가, 리뷰 26차 L26-4) 절 M의 판정 `analyse_m.py`는 지움이 나갔거나 **물었는지**를 이력마다 본다: 소유자 결정 44의 보호 뒤로, 새 revision이 오지 않은 열두 이력에서는 묻고 `--mine` 하나로 끝난다. 앞의 판정은 모든 이력에서 나갔어야 한다고 보았고 지금의 build에서 열둘이 틀렸다고 말한다. Linux에서는 directory를 macOS에서 mount한 container로 돌리지 않는다: 그 file system에서는 이름 둘을 한 번에 맞바꾸지 못하고 scope가 거절된다고 본다(확인한 것이 아니다). container 자신의 file system에서 돌린다.
