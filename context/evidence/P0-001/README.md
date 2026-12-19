# P0-001 검증 증거

- 수행: 2026-12-19 04:25–04:40 UTC, macOS 26.5.2 (25F84) arm64, Apple M1 Max, RAM 64 GB, 여유 디스크 281 GiB.
- base commit `21cb083e216ad0af61cd2ebb7690a6a2cc14b652`, branch `agent/P0-001-1`.
- 모든 명령은 읽기 전용 조회다. 설치·로그인·모델 호출·유료 API 호출 없음. 비밀값 출력 없음.

## 1. 개발 환경 (명령: 각 도구의 `--version`)

| 도구 | 결과 | P0 영향 |
|---|---|---|
| git | 2.56.1 | 충족 |
| go | **command not found** | P0-002 차단 요인. 설치 승인 필요 |
| node | v22.22.3, 경로 `~/.hermes/node/bin/node` | Hermes 번들. 프로젝트용 별도 설치 필요 |
| npm / pnpm / corepack | 10.9.8 / 11.20.0 / 0.34.6 | pnpm은 Corepack pin으로 12.30.1 사용 예정 |
| docker / compose | 29.6.2 (server 29.6.2, linux/aarch64, 8.3 GB) / v5.3.1 | 충족 |
| python3 | 3.9.6 (system) | `scripts/validate_bundle.py` 실행 가능 |
| make | GNU Make 3.81 | 충족 |
| gh | 2.108.0 | 충족 |
| psql, protoc, buf, sqlc, goose, golangci-lint, yarn, bun | 미설치 | psql은 container로 대체. protoc/buf는 P0-004에서 결정 |
| claude | 2.1.352 | shell alias에 `--dangerously-skip-permissions` 포함(정책 충돌, 보고만 함) |
| codex | codex-cli 0.179.0 (`/opt/homebrew/bin/codex`) | |
| gemini | **미설치** | P2-004 전 결정 필요 |

기준선 검증: `python3 scripts/validate_bundle.py` → `PASS: 30 policies / 30 trace rows / 30 acceptance cases …`, exit 0 (변경 전).

## 2. 원본 조회 로그 (이 디렉터리)

| 파일 | 내용 | 출처 |
|---|---|---|
| [versions_raw.txt](versions_raw.txt) | Go, Node(+release schedule), PostgreSQL, npm package, Go module 최신 버전 | go.dev/dl, nodejs.org/dist, postgresql.org/versions.json, registry.npmjs.org, proxy.golang.org |
| [github_raw.txt](github_raw.txt) | 39개 저장소의 최신 release, SPDX 라이선스, archived 여부 | GitHub REST API (`gh api`) |
| [compat_raw.txt](compat_raw.txt) | module별 `go` directive, next peerDependencies, TypeScript/pnpm dist-tag, 라이선스 파일 앞부분, postgres image digest | proxy.golang.org, npm, GitHub, Docker Hub API |
| [extra_raw.txt](extra_raw.txt) | Node 보안 릴리스 이력, Node/pnpm checksum, 문서 대조 보충 | nodejs.org, npm, 저장된 문서 |
| [cli_surface.txt](cli_surface.txt) | `claude --help`, `codex exec/app-server/login --help`의 flag 존재 여부 | 로컬 CLI |

`compat_raw.txt`의 create-next-app 템플릿 조회 1건은 경로 오류로 실패했고(`base64` 오류 줄), 이후 `templates/index.ts`를 직접 읽어 `typescript: "^5"`, `tailwindcss: "4.3.3"`, `eslint: "^10"`을 확인했다(v16.5.3 tag).

## 3. 공급자 정책 원문 (다운로드 후 문장 대조)

원문 전체는 저작권과 용량 때문에 저장소에 넣지 않고 URL과 sha256만 남긴다. 조회 시각 2026-12-19 04:33–04:37 UTC.

| 문서 | URL | sha256 (앞 16자리) |
|---|---|---|
| Claude legal-and-compliance | https://code.claude.com/docs/en/legal-and-compliance.md | `3c020684cf9806f3` |
| Claude headless | https://code.claude.com/docs/en/headless.md | `236b46db732d55f6` |
| Claude model-config | https://code.claude.com/docs/en/model-config.md | `972dd658afef61bb` |
| Claude cli-reference | https://code.claude.com/docs/en/cli-reference.md | `02399cf9bb651a92` |
| Codex auth | https://learn.chatgpt.com/docs/auth.md | `8db00f9799441cae` |
| Codex non-interactive | https://learn.chatgpt.com/docs/non-interactive-mode.md | `abd065b7e93ac739` |
| Codex app-server | https://learn.chatgpt.com/docs/app-server.md | `2dba6ed6b5673dbc` |
| Codex SDK | https://learn.chatgpt.com/docs/codex-sdk.md | `b38fafecf8768df8` |
| Gemini CLI README | https://raw.githubusercontent.com/google-gemini/gemini-cli/main/README.md | `1dcb655995df3a66` |
| Gemini tos-privacy | https://raw.githubusercontent.com/google-gemini/gemini-cli/main/docs/resources/tos-privacy.md | `522e2c6fc73f4d73` |

인용 문장과 해석은 [CLI capability matrix](../../../docs/CLI_CAPABILITY_MATRIX.md), 버전 결정은 [ADR-004](../../../docs/adr/ADR-004.md).

## 4. 검증 한계
- 인프라 문서(Go release policy, Next.js support policy, PostgreSQL versioning/RLS, Redis licenses, Neo4j backup, MinIO README, Temporal, NATS, Qdrant, OPA)는 조사 에이전트가 페이지를 읽고 인용을 보고한 것이다. 버전·라이선스 수치는 위 레지스트리 조회와 교차 확인했으나, 인용 문장 자체는 이 세션에서 원문 재대조하지 않았다.
- Gemini의 authentication/headless/model 페이지는 에이전트 보고에만 의존한다(GitHub raw 경로 1건 404).
- 재검증하지 않은 SOURCE_VALIDATION 항목은 해당 문서의 재검증 표에 `미재검증`으로 표시했다.
