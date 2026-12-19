# P1-000 검증 증거

- 수행: 2026-12-19 06:31–06:34 UTC, macOS arm64. base commit `5fdc250`, branch `agent/P1-000-1`.
- 모든 명령은 읽기 전용 조회다. 설치·빌드·로그인·모델 호출·유료 API 호출 없음. 비밀값 출력 없음.
- 결정은 [ADR-009](../../../docs/adr/ADR-009.md), 문서 재검증 결과는 [SOURCE_VALIDATION](../../../docs/SOURCE_VALIDATION.md)의 P1-000 절.

## 1. 원본 조회 로그 (이 디렉터리)
| 파일 | 내용 | 출처 |
|---|---|---|
| [versions_raw.txt](versions_raw.txt) | Go module 31개의 최신 버전·릴리스 시각·`go` directive, npm package 10개의 버전·라이선스·engines·peer, 보충 조회, toolchain 재확인, 로컬 도구 버전 | proxy.golang.org, registry.npmjs.org, go.dev/dl, nodejs.org/dist, postgresql.org/versions.json, 로컬 `git`·`docker` |
| [github_raw.txt](github_raw.txt) | 저장소 35개의 최신 release, SPDX 라이선스, archived 여부, 마지막 push | GitHub REST API (`gh api`) |

`github_raw.txt`에서 release를 발행하지 않는 저장소 4개는 API의 404 응답 본문을 `(no GitHub release published)`로 바꿔 적었다. 다른 값은 응답 그대로다.

mise registry 조회(`mise ls-remote`, 로그 파일 없음, 실행 결과를 옮겨 적음): syft 1.58.0, grype 0.124.0, trivy 0.77.0, osv-scanner 2.8.0, gitleaks 8.30.1, sqlc 1.31.1, protoc-gen-go 1.36.12, protoc-gen-go-grpc 1.6.2는 있다. oasdiff, govulncheck, cyclonedx-gomod, go-licenses는 그 이름으로 결과가 없었다.

## 2. 문서 원문 (내려받아 문장 대조)
원문은 저장소에 넣지 않고 URL과 sha256만 남긴다. 조회 시각 2026-12-19 06:32–06:34 UTC.

| 문서 | URL | sha256 (앞 16자리) |
|---|---|---|
| OpenTelemetry handling sensitive data | https://raw.githubusercontent.com/open-telemetry/opentelemetry.io/main/content/en/docs/security/handling-sensitive-data.md | `a342c8c3634dcb3a` |
| Docker Compose profiles | https://raw.githubusercontent.com/docker/docs/main/content/reference/compose-file/profiles.md | `0c0770656dad9bbf` |
| go-keyring README | https://raw.githubusercontent.com/zalando/go-keyring/master/README.md | `3784792d99e55f71` |
| gRPC authentication guide | https://raw.githubusercontent.com/grpc/grpc.io/main/content/en/docs/guides/auth.md | `e681770dda99d2e2` |
| go-git COMPATIBILITY | https://raw.githubusercontent.com/go-git/go-git/main/COMPATIBILITY.md | `7b7a2b8694748b8d` |
| oasdiff docs README | https://raw.githubusercontent.com/oasdiff/oasdiff/main/docs/README.md | `61bbadcdca0d87fe` |

로컬 확인: `go doc net/http.CrossOriginProtection` (Go 1.27.5)으로 type과 method, 한계 문장을 읽었다. `go help get`에서 `-tool` flag를 확인했다. `git merge-file -h`가 동작한다(git 2.56.1).

실패한 조회 2건: oasdiff의 저장소 최상위 `README.md`와 `golang/vuln`의 `doc/govulncheck.md`는 404였다. oasdiff는 `docs/README.md`로 다시 받았고, govulncheck 문서는 대조하지 않았다.

## 3. 대조한 문장
- OpenTelemetry: "OpenTelemetry collects telemetry data, but it can't determine what data is sensitive in your specific context on its own." / "you are responsible for understanding and reviewing the telemetry data emitted by any instrumentation libraries you use" / Collector processor 4종(`attribute`, `filter`, `redaction`, `transform`).
- Compose profiles: "No `profiles` attribute: The service or job is always enabled." / "A service can only reference another service in an active profile. … Compose returns an error if that profile is inactive. A `depends_on` entry with `required: false` is ignored instead." / "Profiles only affect services and jobs. All other top-level elements, such as networks, volumes, configs, and secrets, are always active."
- go-keyring: "It supports **OS X**, **Linux/BSD (dbus)** and **Windows**." / "The OS X implementation depends on the `/usr/bin/security` binary" / "Linux and *BSD systems use the Secret Service API via D-Bus."
- go-git: `merge` 행 "⚠️ (partial) | Fast-forward only", `cherry-pick` 행 "Removed in v6. Returns once a three-way merge exists."
- oasdiff: "OpenAPI 3.1 and 3.2 support" 항목, "This project relies on the excellent implementation of OpenAPI 3.0 and 3.1 for Go: kin-openapi".
- gRPC auth: SSL/TLS 항목의 "provide certificates for mutual authentication"과 Go 예제 위치(`grpc-go/examples/features/encryption`)만 확인했다.

## 4. 검증 한계
- 후보를 설치하거나 실행하지 않았다. oasdiff가 이 저장소의 OpenAPI 3.1 계약을 실제로 처리하는지, go-keyring이 이 Mac에서 동작하는지는 확인하지 않았다.
- 라이선스는 GitHub의 SPDX 표기다. `FiloSottile/csrf`는 `NOASSERTION`으로 나왔고 채택 후보가 아니라 더 보지 않았다.
- 전이 의존성은 조회하지 않았다.
- headless Linux에 Secret Service가 없다는 것은 README의 요구 사항에서 끌어낸 판단이다. Linux 기기에서 시험하지 않았다.
