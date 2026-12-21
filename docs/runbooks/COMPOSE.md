# P1 로컬 배포

macOS arm64 또는 Linux amd64의 비관리자 계정과 같은 아키텍처의 로컬 Docker Engine, Compose v2.20 이상, Python 3.9 이상, OpenSSL, mise가 필요하다. 원격 Docker와 운영 데이터는 쓰지 않는다. 개발용 사용자 홈과 Docker 디스크는 암호화된 저장소를 사용한다.

1. 저장소에서 `mise install` 후 `mise exec -- make dev-up`을 실행한다. 기본은 `~/.aeos-dev` (0700), 웹 8080, Worker 8443이다. `AEOS_DEV_DIR`은 Git 밖의 빈 개인 디렉터리로, `AEOS_WEB_PORT`와 `AEOS_GATEWAY_PORT`는 서로 다른 1024–65535 값으로 바꿀 수 있다. 같은 설정으로 명령을 실행한다. 동시 기동은 지원하지 않는다.
2. 브라우저에서 출력한 HTTPS 주소를 쓴다. 별도 개발 프로필에서 `browser/cert.pem`을 명시적으로 신뢰하고 SHA-256 fingerprint를 로컬 파일과 대조한다. 인증서 경고를 무시하지 않는다. 키는 공유하지 않는다. 터미널에서 `mise exec -- make dev-code`로 최초 설정 code를 한 번 발급해 /setup에서 입력한다. code가 출력되는 터미널은 기록하지 않는다.
3. Worker 화면에서 code를 발급한다. 호스트에서 화면의 fingerprint와 gateway 포트로 `bin/worker enroll` 후 `bin/worker run`을 실행한다. code는 프롬프트에서 입력한다. 기본 loopback 배포는 두 물리 PC 검증을 대신할 수 없다.
4. `mise exec -- make dev-down`은 컨테이너와 network를 내린다. 이름 있는 PostgreSQL volume과 개발 디렉터리는 유지한다. 이 디렉터리의 project 파일, CA, config, 브라우저 키, DB 접근 파일을 따로 지우거나 Git에 넣지 않는다. 같은 설정으로 dev-up을 재실행하면 기존 volume을 확인하고 control을 멈춘 뒤 migration하고 재기동한다. 중단 시간을 잡고 먼저 백업한다.

## 오류와 복구

- Docker 기동이나 migration 도중 끊기면 원인을 수정하고 같은 디렉터리로 다시 실행한다. 준비 단계와 DB 초기화 완료를 따로 기록한다. 기존 role을 바꾸지 않는다. 키 생성 중 실패해 prepared가 없다면 원래 디렉터리를 보존하고 새 빈 경로를 쓴다. 기존 DB volume이 없으면 [복구](RECOVERY.md) 절차를 따른다.
- 브라우저 전용 인증서는 90일이다. 만료 전에 dev-down 후 개발 디렉터리에서 `umask 077`을 적용한다. `mkdir -m 700 browser-next` 후 `openssl req -new -x509 -newkey rsa:3072 -nodes -days 90 -config browser/openssl.cnf -keyout browser-next/key.pem -out browser-next/cert.pem`을 실행하고 `cp browser/openssl.cnf browser-next/`로 설정도 보존한다. 기존 browser를 사용하지 않은 보관 이름으로 옮긴 후 browser-next를 browser로 바꾼다. dev-up 후 새 fingerprint를 확인하고 이전 신뢰를 제거한다. 실패하면 중단 후 원래 디렉터리를 복원한다. DB, Worker CA, gateway, 설정 서명 키에는 손대지 않는다.
- 독립 임시 환경 확인은 `mise exec -- make test-compose`, 공급망 검사는 `mise exec -- make supply-chain`이다. 결과는 bin/scan.*에 있다. Go assembly는 go-licenses가 내부 의존성을 분석하지 못한다. 로컬 web 목록의 sharp libvips 등 배포 대상별 라이선스를 출시 전에 별도 검토한다. 검사를 통과해도 배포 승인이 생기지 않는다.
