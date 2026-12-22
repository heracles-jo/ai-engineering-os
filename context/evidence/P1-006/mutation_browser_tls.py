"""Remove one protection of the browser HTTPS listener at a time, run the
package's tests, and restore the file. A mutation that no test fails on is a
survivor. The ones marked M7, N2 and N1 are the wiring of serve() itself
(main.go) and the order of the error log's cases: what the reviews of c1a0770
found no test failing on. The one marked A6 is the address serveBrowser
listens on (the review of ce4b208). Every mutation is known to apply before
the first is made. Run from the repository root: mise exec -- python3 -I context/evidence/P1-006/mutation_browser_tls.py"""
import pathlib, subprocess, sys

TLS, MAIN = (pathlib.Path('cmd/controlplane') / name for name in ('browser_tls.go', 'main.go'))
MUTATIONS = [(TLS, *m) for m in [
    ('key file permission: keyfile.Read -> os.ReadFile',
     'key, err := keyfile.Read(o.browserKey)', 'key, err := os.ReadFile(o.browserKey)'),
    ('hostname: drop VerifyHostname',
     'leaf.VerifyHostname(u.Hostname()) != nil || ', ''),
    ('validity: drop the expiry condition',
     ' || !now.Before(leaf.NotAfter)', ''),
    ('validity: drop the not-yet-valid condition',
     'now.Before(leaf.NotBefore) || ', ''),
    ('listener: ServeTLS -> Serve (plain HTTP although a certificate was given)',
     'return srv.ServeTLS(ln, "", "")', 'return srv.Serve(ln)'),
    ('listener: the server is built without the TLS configuration',
     'TLSConfig:         tlsConfig,', 'TLSConfig:         nil,'),
    ('protocol: MinVersion TLS 1.2 -> TLS 1.0',
     'MinVersion: tls.VersionTLS12, Certificates', 'MinVersion: tls.VersionTLS10, Certificates'),
    ('HTTPS origin: accept an http --public-origin',
     'u.Scheme != "https" || ', ''),
    ('error log: a handshake error is logged as a warning',
     'e.logger.Debug("browser connection error")', 'e.logger.Warn("browser connection error")'),
    ('error log: a handler panic over HTTP/2 is not told from a connection error (L11, N1)',
     'case strings.HasPrefix(text, "http: panic serving"), strings.HasPrefix(text, "http2: panic serving"):',
     'case strings.HasPrefix(text, "http: panic serving"):'),
    ('address: with a certificate and no address the plain port is listened on (R3)',
     'return ":https"', 'return ":http"'),
    ('address: the listener asks for the address of the server, empty or not (A6)',
     'ln, err := listen("tcp", browserAddr(srv))', 'ln, err := listen("tcp", srv.Addr)'),
]] + [(MAIN, *m) for m in [
    ('serve: the listener is built without the TLS configuration (M7, N2)',
     'servers := []*http.Server{browserServer(requests, addr, api, browserTLS, logger)}',
     '_ = browserTLS\n\tservers := []*http.Server{browserServer(requests, addr, api, nil, logger)}'),
    ('serve: the listener is opened by ListenAndServe, plain (M7, N2)',
     'go func() { errCh <- serveBrowser(servers[0], net.Listen, o.listening) }()',
     'go func() { errCh <- servers[0].ListenAndServe() }()'),
    ('serve: the certificate pair is not read (M7)',
     'browserTLS, err := o.browserTLS()\n', 'browserTLS, err := (*tls.Config)(nil), error(nil)\n'),
    ('serve: a refused certificate pair is ignored (M7)',
     'browserTLS, err := o.browserTLS()\n\tif err != nil {\n\t\treturn err\n\t}',
     'browserTLS, err := o.browserTLS()\n\tif err != nil {\n\t\tbrowserTLS = nil\n\t}'),
]]
survivors = 0
for file, name, old, new in MUTATIONS:
    assert file.read_text().count(old) == 1, name
try:
    for file, name, old, new in MUTATIONS:
        original = file.read_text()
        changed = original.replace(old, new)
        # Keep what the mutation leaves unused alive, so that the build passes
        # and it is a test that has to fail.
        if 'keyfile.Read' not in changed and file == TLS:
            changed += '\nvar _ = keyfile.Read\n'
        if '(*tls.Config)(nil)' in changed:
            changed = changed.replace('import (\n', 'import (\n\t"crypto/tls"\n', 1)
        file.write_text(changed)
        run = subprocess.run(['go', 'test', '-count=1', './cmd/controlplane/'],
                             stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        failed = [l.split()[2] for l in run.stdout.splitlines() if l.startswith('--- FAIL')]
        built = '[build failed]' not in run.stdout and '[setup failed]' not in run.stdout
        if run.returncode and built and failed:
            print(f'KILLED    {name}\n          go test exit {run.returncode}; failed: {", ".join(failed)}')
        else:
            survivors += 1
            print(f'SURVIVED  {name}\n          go test exit {run.returncode}; built={built}\n{run.stdout}')
        file.write_text(original)
finally:
    file.write_text(original)
run = subprocess.run(['go', 'test', '-count=1', './cmd/controlplane/'], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
print(f'restored: go test exit {run.returncode}: {run.stdout.strip()}')
print(f'{len(MUTATIONS)} mutations, {survivors} survived')
sys.exit(1 if survivors or run.returncode else 0)
