"""Local Compose lifecycle. Only a newly allocated smoke project loses volumes."""
import argparse
import contextlib
import http.cookiejar
import json
import os
from pathlib import Path
import re
import secrets
import socket
import ssl
import subprocess as sp
import sys
import tempfile
import time
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
WORKER = ROOT / 'bin/worker'
CP = ROOT / 'bin/controlplane'


def private(path, directory=False):
    info = path.lstat()
    if (path.is_symlink() or info.st_uid != os.getuid() or info.st_mode & 0o077
            or not (path.is_dir() if directory else path.is_file())):
        raise SystemExit(f'Expected a private, owner-only path: {path.name}')


def ports(smoke):
    if smoke:
        with socket.socket() as a, socket.socket() as b:
            for sock in (a, b):
                sock.bind(('127.0.0.1', 0))
            return a.getsockname()[1], b.getsockname()[1]
    web = int(os.environ.get('AEOS_WEB_PORT', '8080'))
    gateway = int(os.environ.get('AEOS_GATEWAY_PORT', '8443'))
    if web == gateway or not all(1024 <= p <= 65535 for p in (web, gateway)):
        raise SystemExit('Select two different ports between 1024 and 65535.')
    return web, gateway


class Stack:
    def __init__(self, root, smoke=False):
        self.root = root
        private(root, directory=True)
        resolved = root.resolve()
        if any((d / '.git').exists() or d.name == '.git' for d in (resolved, *resolved.parents)):
            raise SystemExit('Choose a development directory outside Git worktrees.')
        self.web, self.gateway = ports(smoke)
        self.origin = f'https://127.0.0.1:{self.web}'
        self.fresh = not (root / 'initialized').exists()
        if not (root / 'project').exists():
            if list(root.iterdir()):
                raise SystemExit('Refusing to initialize a non-empty directory.')
            (root / 'project').write_text('aeos-' + secrets.token_hex(12))
        private(root / 'project')
        self.project = (root / 'project').read_text()
        if not re.fullmatch('aeos-[0-9a-f]{24}', self.project):
            raise SystemExit('Invalid Compose project ID.')
        self.env = dict(os.environ, DEV_DIR=str(root), DEV_WEB_PORT=str(self.web),
                        DEV_GATEWAY_PORT=str(self.gateway), DEV_USER=f'{os.getuid()}:{os.getgid()}')
        self.cmd = ['docker', 'compose', '--env-file', '/dev/null', '-f',
                    str(ROOT / 'deploy/compose/compose.yaml'), '-p', self.project]

    def compose(self, *args, data=None):
        return sp.run([*self.cmd, *args], env=self.env, input=data or '', text=True,
                      stdout=sp.PIPE, check=True).stdout

    def operator(self, *args):
        private(self.root / 'owner-url')
        return self.compose('run', '--rm', '-T', '--no-deps', 'operator', *args)

    def sql(self, query):
        # psql may repeat SQL with passwords on errors.
        sp.run([*self.cmd, 'exec', '-T', '-u', 'postgres', 'db', 'psql', '-XqAt',
                '-v', 'ON_ERROR_STOP=1', '-d', 'postgres'], env=self.env, text=True,
               input=query, stdout=sp.DEVNULL, stderr=sp.DEVNULL, check=True)

    def initialize(self):
        for name in ('ca', 'config', 'browser'):
            (self.root / name).mkdir()
        for command, flag, name in [('ca', '--ca-dir', 'ca'), ('gateway', '--ca-dir', 'ca'),
                                    ('config', '--config-dir', 'config')]:
            sp.run([CP, command, 'init', flag, self.root / name], check=True, stdout=sp.DEVNULL)
        browser = self.root / 'browser'
        openssl_conf = browser / 'openssl.cnf'
        openssl_conf.write_text("""[req]
distinguished_name=dn
prompt=no
x509_extensions=ext
[dn]
CN=localhost
[ext]
basicConstraints=critical,CA:false
subjectAltName=IP:127.0.0.1,DNS:localhost
extendedKeyUsage=serverAuth
""")
        sp.run(['openssl', 'req', '-new', '-x509', '-newkey', 'rsa:3072', '-nodes',
                '-days', '90', '-config', openssl_conf,
                '-keyout', browser / 'key.pem', '-out', browser / 'cert.pem'],
               check=True, stderr=sp.DEVNULL)
        (self.root / 'db-pass').write_text(secrets.token_hex(32))
        for name, role in [('owner', 'aeos_owner'), ('app', 'aeos_login')]:
            password = secrets.token_hex(32)
            (self.root / (name + '-url')).write_text(
                f'postgres://{role}:{password}@db:5432/aeos?sslmode=disable')

    def up(self):
        if self.fresh and not (self.root / 'prepared').exists():
            if any(p.name != 'project' for p in self.root.iterdir()):
                raise SystemExit('Incomplete key generation. Preserve files and use a new AEOS_DEV_DIR.')
            self.initialize()
            (self.root / 'prepared').touch(exist_ok=False)
        for name in ('owner-url', 'app-url', 'db-pass', 'config/keys/signing.pem',
                     'ca/ca.pem', 'ca/gateway.pem', 'browser/key.pem', 'browser/cert.pem'):
            private(self.root / name)
        if not self.fresh or (self.root / 'provisioning').exists():
            sp.run(['docker', 'volume', 'inspect', self.project + '_postgres'],
                   check=True, stdout=sp.DEVNULL)
            self.compose('stop', 'control')
        self.compose('up', '--wait', '--wait-timeout', '100', 'db')
        if self.fresh:
            (self.root / 'provisioning').touch()
            # Generated hex passwords travel only via stdin, never command arguments.
            owner, app = [(self.root / f'{name}-url').read_text().split(':')[2].split('@')[0]
                          for name in ('owner', 'app')]
            self.sql(f"""SET log_statement = 'none';
SET log_min_error_statement = 'panic';
SELECT 'CREATE ROLE aeos_owner LOGIN CREATEROLE PASSWORD ''{owner}'''
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname='aeos_owner') \\gexec
SELECT 'CREATE DATABASE aeos OWNER aeos_owner'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname='aeos') \\gexec
SELECT 'CREATE ROLE aeos_login LOGIN PASSWORD ''{app}'''
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname='aeos_login') \\gexec
""")
        self.operator('migrate')
        if self.fresh:
            self.sql('GRANT aeos_app TO aeos_login;')
            (self.root / 'initialized').touch(exist_ok=False)
        self.compose('up', '--wait', '--wait-timeout', '90', '--force-recreate', '--no-deps', 'control')
        print(f'Console: {self.origin}/setup   Worker gateway: 127.0.0.1:{self.gateway}')


def smoke_test(stack):
    # Stop just before the first migration and verify a safe retry.
    original = stack.operator
    class Interrupted(Exception):
        pass

    def interrupt(*args):
        raise Interrupted()

    stack.operator = interrupt
    try:
        stack.up()
    except Interrupted:
        pass
    finally:
        stack.operator = original
    stack = Stack(stack.root, smoke=True)
    stack.up()
    tls = ssl.create_default_context(cafile=str(stack.root / 'browser/cert.pem'))
    jar = http.cookiejar.CookieJar()
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}),
                                        urllib.request.HTTPSHandler(context=tls),
                                        urllib.request.HTTPCookieProcessor(jar))

    def api(path, body=None):
        req = urllib.request.Request(stack.origin + path,
                                     data=None if body is None else json.dumps(body).encode(),
                                     headers={'Content-Type': 'application/json'})
        with opener.open(req, timeout=10) as response:
            return json.load(response)

    with opener.open(stack.origin + '/setup', timeout=5) as page:
        if page.headers.get_content_type() != 'text/html':
            raise SystemExit('Embedded web console missing.')
    code = stack.operator('setup-code').splitlines()[0].removeprefix('Setup code: ')
    api('/v1/auth/setup', dict(code=code, loginName='smoke', displayName='Smoke',
                               passphrase=secrets.token_hex(24)))
    if not list(jar) or not all(c.secure for c in jar):
        raise SystemExit('HTTPS session cookie must be Secure.')
    # Reconfigure both ports with the same keys, DB and cookie jar.
    stack.compose('down')
    stack = Stack(stack.root, smoke=True)
    stack.up()
    if not api('/v1/session'):
        raise SystemExit('Session did not survive restart.')
    with contextlib.ExitStack() as children:
        for name in ('first', 'second'):
            issued = api('/v1/workers/enrollment-codes', {'name': name})
            state = stack.root / name
            sp.run([WORKER, 'enroll', '--state-dir', state, '--server', f'127.0.0.1:{stack.gateway}',
                    '--server-fingerprint', issued['serverFingerprint'], '--key-storage', 'file'],
                   env=dict(os.environ, AEOS_ENROLLMENT_CODE=issued['code']), timeout=20,
                   stdout=sp.DEVNULL, check=True)
            worker = children.enter_context(sp.Popen([WORKER, 'run', '--state-dir', state, '--sync-dir', ''],
                                                      stdout=sp.DEVNULL, stderr=sp.DEVNULL))
            children.callback(worker.terminate)
        for _ in range(60):
            if {w['name'] for w in api('/v1/workers')['items'] if w['connected']} == {'first', 'second'}:
                print('PASS Linux control, embedded console, DB and two native mTLS Workers')
                return
            time.sleep(0.5)
        raise SystemExit('Workers did not both connect.')


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('action', choices=['up', 'code', 'down', 'smoke'])
    args = parser.parse_args()
    os.umask(0o077)
    endpoint = os.environ.get('DOCKER_HOST')
    if os.environ.get('DOCKER_CONTEXT') or not endpoint:
        endpoint = sp.check_output(['docker', 'context', 'inspect', '--format',
                                    '{{.Endpoints.docker.Host}}'], text=True).strip()
    if not endpoint.startswith('unix://'):
        raise SystemExit('Local Docker socket required.')
    if not os.getuid():
        raise SystemExit('Use a non-root account.')
    if args.action == 'smoke':
        with tempfile.TemporaryDirectory() as tmp:
            stack = Stack(Path(tmp).resolve(), smoke=True)
            try:
                smoke_test(stack)
            finally:
                stack.compose('down', '--volumes')
        return
    root = Path(os.environ.get('AEOS_DEV_DIR', str(Path.home() / '.aeos-dev'))).absolute()
    if args.action == 'up':
        root.mkdir(mode=0o700, exist_ok=True)
    elif not (root / 'project').is_file():
        raise SystemExit('No local deployment here.')
    stack = Stack(root)
    if args.action == 'up':
        stack.up()
    elif args.action == 'code':
        if not sys.stdout.isatty():
            raise SystemExit('Issue setup codes only in an interactive terminal.')
        print(stack.operator('setup-code'), end='')
    else:
        stack.compose('down')


if __name__ == '__main__':
    main()
