# 교차 실행 (P1-003J, 소유자 결정 29의 5번)

두 build의 Worker를 같은 disk의 같은 directory에 차례로 돌리는 driver와 명령이다. 무엇을 돌렸고 무엇이 나왔는지는 [../README.md](../README.md)의 "저장 형식의 표"에 있다.

- `driver_test.go.txt`, `quiet_common.go.txt`, `quiet_main.go.txt`, `quiet_new.go.txt`: build마다의 tree의 `internal/worker/configsync/`에 `_test.go`로 복사해 그 build의 test binary로 만든다. 이 저장소에서는 compile되지 않는다(확장자가 `.txt`다).
- `run.sh`: tree와 binary를 만들고(`prep`) 절 A–I를 돌린다. `XB_HOME`(빈 scratch directory)과 `XB_REPO`(이 저장소)를 준다. 저장소에는 아무것도 쓰지 않는다.
- `analyse_af.py`, `analyse_gi.py`: 결과 파일을 읽어 절마다 적는다.

실행 때 쓴 사본에서 directory 이름만 환경 변수로 바꾼 것이다. 이 꼴로는 절 A와 H만 다시 돌려 보았다. 결과 파일은 두지 않았다(1,297개이고 실행 때의 directory 이름이 들어 있다).
