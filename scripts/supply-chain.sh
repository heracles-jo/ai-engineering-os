#!/usr/bin/env bash
# Keep source and results local. Download public vulnerability databases
# instead of submitting project inventories. Run all checks even on findings.
set -euo pipefail
umask 077
mkdir -p bin
out="$(mktemp -d bin/scan.XXXXXXXX)"
echo "Supply chain reports: $out"
export SYFT_CHECK_FOR_APP_UPDATE=false
export GOFLAGS= GOENV=off
status=0
mkdir "$out/inputs"
cp go.mod go.sum web/package.json web/pnpm-lock.yaml "$out/inputs/"
syft scan "dir:$out/inputs" --source-name aeos -o "cyclonedx-json=$out/sbom.json" || status=1
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./cmd/... ./internal/... ./db/... ./api/... | tee "$out/govulncheck.txt" || status=1
go run github.com/google/go-licenses/v2@v2.0.1 report --ignore=github.com/heracles-jo/ai-engineering-os ./cmd/... > "$out/licenses.csv" || status=1
(cd web && pnpm licenses list --json) > "$out/web-licenses.json" || status=1
osv-scanner scan source --offline --download-offline-databases -L web/pnpm-lock.yaml -L go.mod --format json > "$out/osv.json" || status=1
python3 -I - "$out" <<'PY' || status=1
import csv, hashlib, json, pathlib, sys
p = pathlib.Path(sys.argv[1])
packages = json.loads((p/'sbom.json').read_text())['components']
for scheme in ('pkg:golang/', 'pkg:npm/'):
    count = sum(c.get('purl','').startswith(scheme) for c in packages)
    if not count:
        raise SystemExit('Missing SBOM components for '+scheme)
    print(scheme, count)
with (p/'licenses.csv').open() as f:
    licenses = list(csv.reader(f))
web = json.loads((p/'web-licenses.json').read_text())
if not licenses or not web:
    raise SystemExit('Empty license inventory')
print('Go licenses:', sorted({r[-1] for r in licenses}))
print('Web licenses:', sorted(web))
for report in sorted(p.iterdir()):
    if report.is_file():
        print(report.name, hashlib.sha256(report.read_bytes()).hexdigest())
for result in json.loads((p/'osv.json').read_text())['results']:
    for row in result.get('packages', []):
        for issue in row.get('vulnerabilities', []):
            print(row['package']['name'], issue['id'])
PY
exit "$status"
