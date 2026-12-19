# P0 개발 환경 체크리스트
- 현재 OS 및 arch, git, Go, Node/package manager, Docker/Compose, storage/RAM 여유 확인. 명령은 읽기 전용 `go version`, `node --version`, `git --version`, `docker version` 등. P0 공식 release/support/license 조회 후 pin; 설치/업데이트는 사용자 승인.
- 공식 Claude/Codex/Gemini 각각 version/status/로그인 흐름 확인. 실제 인증 테스트는 직접 로그인; 비밀값/토큰 출력 금지. CLI 동작 검증은 제한된 test repo, 비용 승인 및 provider policy 확인. 제품 자동화와 native interactive 구분.
- 저장 위치: 개발 repo local SSD, 외부 NAS는 암호화 backup 용도로 권장. 외부 disk/mount 장애 테스트. workspace root allowlist.
- P0 bootstrap 후 Make targets fmt, lint, test, test-integration, web-build, contract-check, docs-check, dev-up/down, restore-test를 추가하고 실제 실행 로그 보존. 아직 Makefile/제품 코드는 제공하지 않는다.
