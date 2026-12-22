"""Local Compose lifecycle. Only a newly allocated smoke project loses volumes.

`check` starts nothing: it fails when deploy/compose/compose.yaml, as written
or as `docker compose config` renders it, is not what the allowlist below
says (ADR-025). scripts/compose_test.py tests it.
"""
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
import threading
import time
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
WORKER = ROOT / 'bin/worker'
CP = ROOT / 'bin/controlplane'
COMPOSE_FILE = ROOT / 'deploy/compose/compose.yaml'
# What compose.yaml mounts into the containers. Docker would make a directory
# of that name if the file were not there.
LINUX_CP = ROOT / 'bin/compose/controlplane'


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
    try:
        web = int(os.environ.get('AEOS_WEB_PORT', '8080'))
        gateway = int(os.environ.get('AEOS_GATEWAY_PORT', '8443'))
    except ValueError:
        web = gateway = 0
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
        # A smoke run's containers carry the label of the test containers
        # (ADR-022). The deployment that stays does not: what removes test
        # containers by that label must not find it.
        owner = (os.environ.get('AEOS_TEST_OWNER') or 'local') if smoke else 'dev'
        self.env = docker_env(DEV_DIR=str(root), DEV_WEB_PORT=str(self.web), DEV_OWNER=owner,
                              DEV_GATEWAY_PORT=str(self.gateway), DEV_USER=f'{os.getuid()}:{os.getgid()}')
        self.cmd = ['docker', 'compose', '--env-file', '/dev/null', '-p', self.project]

    def given(self, file):
        """The command line that gives Compose the file from file (- is
        stdin), never from deploy/compose/compose.yaml itself: a relative
        path in it is taken from the directory of compose.yaml."""
        return [*self.cmd, '--project-directory', str(COMPOSE_FILE.parent), '-f', file]

    def accepted(self):
        """The bytes of deploy/compose/compose.yaml for one command: read
        once, held to the allowlist as written and as Compose renders those
        bytes in this stack's environment, and then given to Compose as they
        are, for the command too. Nothing is remembered from one command to
        the next, and the file is not read again in between: what Compose
        reads is what was checked (the seventh reviews, M12). Every command
        that gives Compose the file comes here: up, the operator, psql, ps and
        the teardowns too. So Compose never reads a file the allowlist
        refuses, and nothing it says of one is repeated."""
        data = file_bytes()
        problems = accepted_problems(data, str(COMPOSE_FILE.parent), self.project,
                                     {name: self.env[name] for name in VARIABLES})
        if problems:
            raise SystemExit('deploy/compose/compose.yaml is not what the allowlist of ADR-025 says:\n  '
                             + '\n  '.join(problems))
        return data

    def compose(self, *args):
        data = self.accepted()
        return call([*self.given('-'), *args], env=self.env, input=data)

    def operator(self, *args):
        built()
        private(self.root / 'owner-url')
        return self.compose('run', '--rm', '-T', '--no-deps', 'operator', *args)       # compose() checks the file first

    def sql(self, query):
        data = self.accepted()
        # stdin carries the SQL, so Compose reads the checked bytes from a
        # copy only the caller can read (mkstemp makes it 0600). psql may
        # repeat SQL with passwords on errors.
        with tempfile.NamedTemporaryFile(prefix='aeos-compose-', suffix='.yaml') as copy:
            copy.write(data)
            copy.flush()
            sp.run([*self.given(copy.name), 'exec', '-T', '-u', 'postgres', 'db', 'psql', '-XqAt',
                    '-v', 'ON_ERROR_STOP=1', '-d', 'postgres'], env=self.env, text=True,
                   input=query, stdout=sp.DEVNULL, stderr=sp.DEVNULL, check=True)

    def initialize(self):
        for name in ('ca', 'config', 'browser'):
            (self.root / name).mkdir()
        for command, flag, name in [('ca', '--ca-dir', 'ca'), ('gateway', '--ca-dir', 'ca'),
                                    ('config', '--config-dir', 'config')]:
            call([CP, command, 'init', flag, self.root / name])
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
        # openssl draws its progress on stderr: shown only when it fails.
        made = sp.run(['openssl', 'req', '-new', '-x509', '-newkey', 'rsa:3072', '-nodes',
                       '-days', '90', '-config', openssl_conf,
                       '-keyout', browser / 'key.pem', '-out', browser / 'cert.pem'],
                      stderr=sp.PIPE, text=True, errors='replace')
        if made.returncode:
            raise SystemExit('openssl could not make the browser certificate:\n' + quiet(made.stderr, 600, end=True))
        (self.root / 'db-pass').write_text(secrets.token_hex(32))
        for name, role in [('owner', 'aeos_owner'), ('app', 'aeos_login')]:
            password = secrets.token_hex(32)
            (self.root / (name + '-url')).write_text(
                f'postgres://{role}:{password}@db:5432/aeos?sslmode=disable')

    def up(self):
        built()
        self.accepted()     # nothing is made for a file the allowlist refuses
        if self.fresh and not (self.root / 'prepared').exists():
            if any(p.name != 'project' for p in self.root.iterdir()):
                raise SystemExit('Incomplete key generation. Preserve files and use a new AEOS_DEV_DIR.')
            self.initialize()
            (self.root / 'prepared').touch(exist_ok=False)
        for name in ('owner-url', 'app-url', 'db-pass', 'config/keys/signing.pem',
                     'ca/ca.pem', 'ca/gateway.pem', 'browser/key.pem', 'browser/cert.pem'):
            private(self.root / name)
        if not self.fresh or (self.root / 'provisioning').exists():
            # Asked of the daemon by name, so that "the daemon did not
            # answer" is never taken for "the volume is gone".
            listed = sp.run(['docker', 'volume', 'ls', '-q', '--filter', 'name=' + self.project + '_postgres'],
                            env=self.env, stdout=sp.PIPE, stderr=sp.PIPE, text=True)
            if listed.returncode:
                raise SystemExit('Docker did not answer, so nothing was created or started:\n'
                                 + quiet(listed.stderr.strip(), 400))
            if self.project + '_postgres' not in listed.stdout.split():
                raise SystemExit('Docker answered, and the PostgreSQL volume of this deployment is not there. '
                                 'Nothing was created or started: see the recovery section of '
                                 'docs/runbooks/COMPOSE.md.')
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


def built():
    if not LINUX_CP.is_file():
        raise SystemExit('No Linux control plane binary in this checkout: run make compose-build '
                         '(make dev-up does) before this command.')


DEEPEST = 40       # columns of indentation read_yaml follows (compose.yaml has 8)
# How much read_yaml reads (compose.yaml: about 3,300 characters). With no
# anchor and no alias, the model read_yaml builds is no larger than the
# text: every walk over it here is bounded by this (the seventh reviews,
# M13 and M18). It bounds the input only: what Compose renders from it can
# be larger (variables and paths are expanded), and rendering has no time
# or size limit (ADR-025, limitation 2).
LARGEST = 16 * 1024


def read_yaml(text):
    """The plain subset of YAML compose.yaml is written in: block mappings and
    sequences, one-line flow sequences of scalars, quoted and plain scalars,
    folded scalars (>-). Anything else (an anchor, an alias, a merge, a tag,
    a trailing comment, a repeated key, an ambiguous boolean, an escape)
    stops the check: it does not guess what Compose would read. Anchors,
    aliases and merges are refused whole: what this reader made of them and
    what Compose makes of them need not be the same model, nor take the
    same time (the seventh reviews, M18 and M13). What it says of a line is the line's number and a
    reason: never text of the file."""
    if len(text) > LARGEST:
        raise SystemExit(f'compose.yaml: longer than the {LARGEST} characters this reads')
    # Printable ASCII and line feeds only. Python takes a no-break space, an
    # ideographic space or a tab for white space and YAML does not: a line
    # that is a comment here would be text of a value to Compose.
    other = re.search('[^\n -~]', text)
    if other:
        raise SystemExit(f'compose.yaml:{text.count(chr(10), 0, other.start()) + 1}: a character that is not '
                         'printable ASCII (a tab and a no-break space are such): this reader and Compose '
                         'would not divide the line alike')
    rows, comments = [], {}
    for number, raw in enumerate(text.split('\n'), 1):
        indent = len(raw) - len(raw.lstrip(' '))
        if raw.lstrip(' ').startswith('#'):
            comments[number] = indent
        elif raw.strip(' '):
            if indent > DEEPEST:
                raise SystemExit(f'compose.yaml:{number}: indentation deeper than this reads')
            rows.append((number, indent, raw.strip(' ')))

    def fail(number, why):
        raise SystemExit(f'compose.yaml:{number}: {why} (scripts/compose.py reads a subset of YAML)')

    def scalar(number, s):
        if s[:1] == '"':
            # No escape: an escape writes what the file may not hold (a NUL,
            # a no-break space), and compose.yaml has none.
            if '\\' in s:
                fail(number, 'an escape in a double-quoted scalar')
            try:
                value = json.loads(s)
            except ValueError:
                value = None
            if not isinstance(value, str):
                fail(number, 'a double-quoted scalar this does not read')
            return value
        if s[:1] == "'":
            if len(s) < 2 or s[-1] != "'" or "'" in s[1:-1].replace("''", ''):
                fail(number, 'a single-quoted scalar this does not read')
            return s[1:-1].replace("''", "'")
        if (not s or s[0] in '&*!|>%@`{}[],#?' or s == '-' or s.startswith('- ') or s.endswith(':')
                or ': ' in s or ' #' in s):
            fail(number, 'a plain scalar this does not read')
        if s in ('true', 'false'):
            return s == 'true'
        if s.lower() in ('true', 'false', 'yes', 'no', 'on', 'off', 'y', 'n', 'null', '~'):
            fail(number, 'a word that is read differently by different YAML versions: quote it')
        if re.fullmatch(r'-?(0|[1-9][0-9]{0,8})', s):       # a longer one is refused below
            return int(s)
        # 040, 0x10, 1_000, 1e3, 1:30, .5, .inf: a number to some parsers, a
        # string or another number to others.
        if re.fullmatch(r'[-+]?(\.?[0-9][0-9a-fA-FxXoObB_.:eE+-]*|\.(inf|nan))', s, re.I):
            fail(number, 'a number that is read differently by different YAML versions: quote it')
        return s

    def inline(number, s):
        if s == '{}':
            return {}
        if s[:1] != '[':
            return scalar(number, s)
        if s[-1] != ']':
            fail(number, 'a flow sequence must end on its line')
        items, quote, start, body = [], '', 0, s[1:-1]
        for at, char in enumerate(body + ','):
            if quote:
                quote = '' if char == quote and body[at - 1] != '\\' else quote
            elif char in '"\'':
                quote = char
            elif char in '[]{}':
                fail(number, 'a flow collection inside a flow sequence')
            elif char == ',':
                items.append(body[start:at].strip())
                start = at + 1
        if quote:
            fail(number, 'an open quote')
        if any(':' in item for item in items if item[:1] not in ('"', "'")):
            fail(number, 'a colon in an unquoted item of a flow sequence is read differently by YAML parsers: quote it')
        return [scalar(number, item) for item in items] if body.strip() else []

    def entry(i, indent, rest):
        """The value that begins on row i, after its key or its dash."""
        number = rows[i][0]
        if rest[:1] in ('&', '*'):
            fail(number, 'an anchor or an alias (compose.yaml is written without them)')
        deeper = i + 1 < len(rows) and rows[i + 1][1] > indent
        if rest == '>-':
            parts, j = [], i + 1
            while j < len(rows) and rows[j][1] > indent:
                if rows[j][0] != number + j - i or rows[j][1] != rows[i + 1][1]:
                    fail(rows[j][0], 'a folded scalar with a blank, comment or more indented line')
                parts.append(rows[j][2])
                j += 1
            if not parts:
                fail(number, 'an empty folded scalar')
            # A line that begins with # and is indented under the scalar is
            # its text to Compose, not a comment.
            until = rows[j][0] if j < len(rows) else float('inf')
            if any(number < line < until and depth > indent for line, depth in comments.items()):
                fail(number, 'a folded scalar with a # line under it')
            value, i = ' '.join(parts), j
        elif rest:
            value, i = inline(number, rest), i + 1
        elif deeper:
            value, i = block(i + 1, rows[i + 1][1])
        else:
            value, i = None, i + 1
        if i < len(rows) and rows[i][1] > indent:
            fail(rows[i][0], 'indentation this does not read')
        return value, i

    def block(i, indent):
        if rows[i][2] == '-' or rows[i][2].startswith('- '):
            items = []
            while i < len(rows) and rows[i][1] == indent:
                if not rows[i][2].startswith('- '):
                    fail(rows[i][0], 'a sequence item was expected')
                value, i = entry(i, indent, rows[i][2][2:].strip())
                items.append(value)
            return items, i
        own = {}
        while i < len(rows) and rows[i][1] == indent:
            number = rows[i][0]
            if rows[i][2].startswith('<<'):
                fail(number, 'a merge (compose.yaml is written without them)')
            line = re.fullmatch(r'([A-Za-z0-9_.-]+):(?:\s+(.*))?', rows[i][2])
            if not line:
                fail(number, 'a "key: value" line was expected')
            if line.group(1) in own:
                fail(number, 'a key is given twice')
            own[line.group(1)], i = entry(i, indent, line.group(2) or '')
        return own, i

    if not rows or rows[0][1]:
        raise SystemExit('compose.yaml: nothing to read at the left margin')
    model, end = block(0, 0)
    if end != len(rows) or not isinstance(model, dict):
        fail(rows[min(end, len(rows) - 1)][0], 'indentation this does not read')
    return model


# What follows is an allowlist (ADR-025). The deployment is described here a
# second time, on purpose, value for value: a service, a key, a mount, a
# command, a probe or a network option that is not written below is refused,
# so a new way to widen the deployment does not pass because nobody thought
# to forbid it. A change to compose.yaml that is meant must be made here too.
# What is refused is named by its service and key. Its value is never
# printed: a file that is wrong may hold a secret someone wrote into it.
VARIABLES = ('DEV_DIR', 'DEV_USER', 'DEV_OWNER', 'DEV_WEB_PORT', 'DEV_GATEWAY_PORT')
VARIABLE = re.compile(r'\$\{(%s):\?\}' % '|'.join(VARIABLES))
OWNER = {'aeos.owner': '${DEV_OWNER:?}'}
# What operator and control both have (each writes it out: compose.yaml has
# no anchors). The image is only where /bin/sh comes from: the binary is
# mounted.
PROCESS = dict(
    image='ghcr.io/gitleaks/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f',
    user='${DEV_USER:?}', read_only=True, tmpfs=['/tmp:mode=1777,nosuid,nodev'], cap_drop=['ALL'],
    security_opt=['no-new-privileges:true'], working_dir='/tmp', labels=OWNER, entrypoint=['/bin/sh', '-ec'])
# The binary of this checkout, as the file writes its place (relative to the
# file) and as Compose renders it (absolute). Compared as text: a path is
# not normalized before it is compared, or a segment that a variable makes
# and a following .. takes away again would pass (the fourth review, M11).
BINARY_AS_WRITTEN = '../../bin/compose/controlplane'
BINARY = ('bind', '<the Linux binary of this checkout>', '/opt/controlplane', True)


def private_file(name, target, read_only=True):
    return ('bind', '${DEV_DIR:?}/' + name, target, read_only)


# Per service, every key it has and the value of each. Times are in seconds.
# Both listeners of control are TLS, and its probe is the HTTPS one: the
# command and the healthcheck are compared whole, so a second --tls-cert= or
# a probe that always succeeds is another value.
SERVICES = {
    'db': dict(
        image='postgres:18.7@sha256:3eab16bcc9f03c3cda15c4195d98f241677556ca95ade20ead13fabb1c089ac9',
        labels=OWNER,
        environment={'POSTGRES_PASSWORD_FILE': '/run/db-pass', 'POSTGRES_INITDB_ARGS': '--auth-host=scram-sha-256'},
        volumes=[private_file('db-pass', '/run/db-pass'), ('volume', 'postgres', '/var/lib/postgresql', False)],
        healthcheck=dict(test=['CMD', 'pg_isready', '-q', '-h', '127.0.0.1', '-U', 'postgres'],
                         interval=2, timeout=3, retries=40)),
    'operator': dict(
        PROCESS, profiles=['operator'],
        volumes=[BINARY, private_file('owner-url', '/run/owner-url')],
        entrypoint=['/bin/sh', '-ec',
                    'export AEOS_OWNER_DATABASE_URL="$$(cat /run/owner-url)" && exec /opt/controlplane "$$@"',
                    'operator'],
        command=['migrate']),
    'control': dict(
        PROCESS, networks=['default', 'loopback'], depends_on={'db': 'service_healthy'},
        ports=[('127.0.0.1', '${DEV_WEB_PORT:?}', '8080'), ('127.0.0.1', '${DEV_GATEWAY_PORT:?}', '8443')],
        volumes=[BINARY, private_file('app-url', '/run/app-url'), private_file('ca', '/data/ca'),
                 private_file('browser', '/data/browser'), private_file('config', '/data/config', read_only=False)],
        command=['export AEOS_DATABASE_URL="$$(cat /run/app-url)" && exec /opt/controlplane serve --addr :8080 '
                 '--tls-cert /data/browser/cert.pem --tls-key /data/browser/key.pem '
                 '--public-origin https://127.0.0.1:${DEV_WEB_PORT:?} '
                 '--gateway-addr :8443 --ca-dir /data/ca --config-dir /data/config'],
        healthcheck=dict(test=['CMD', '/opt/controlplane', 'probe', '/data/browser/cert.pem'],
                         interval=30, timeout=3, retries=3, start_period=60, start_interval=2),
        stop_grace_period=40),
}
PROFILES = {'operator': 'operator'}       # profile: the one service it adds
NETWORKS = {'default': True, 'loopback': False}       # network: internal
VOLUMES = ('postgres',)


class Unread(Exception):
    """A part of the model that is not in a form this check allows. Its text
    says which form was expected and holds nothing of the model."""


def fill(value, env):
    """A value of the lists above with its variables filled in, as Compose renders it."""
    if isinstance(value, str):
        return VARIABLE.sub(lambda found: env[found.group(1)], value)
    if isinstance(value, (list, tuple)):
        return type(value)(fill(item, env) for item in value)
    if isinstance(value, dict):
        return {key: fill(item, env) for key, item in value.items()}
    return value


def stray_dollar(value):
    """Whether a string of the file as written, or any key or value of a
    mapping or a list, has a $ that is neither $$ nor one of VARIABLES in the
    one form ${NAME:?}. Compose would fill any other from the environment
    it is run in, which is not the same at every run."""
    if isinstance(value, str):
        return '$' in VARIABLE.sub('', value).replace('$$', '')
    if isinstance(value, dict):
        return any(stray_dollar(key) or stray_dollar(item) for key, item in value.items())
    if isinstance(value, (list, tuple)):
        return any(stray_dollar(item) for item in value)
    return False


def fields(text):
    """host:container:mode, where a variable's own colon does not divide."""
    if '\0' in text:        # the mark of a variable below: a NUL written into the text would pass for one
        raise Unread('a NUL in a port or a mount')
    kept = VARIABLE.sub(lambda found: '\0' + found.group(1) + '\0', text)
    return [re.sub('\0([A-Z_]+)\0', r'${\1:?}', part) for part in kept.split(':')]


def strings(value):
    if not isinstance(value, list) or not all(isinstance(item, str) for item in value):
        raise Unread('a list of strings was expected')
    return value


def same(kind):
    def read(value):
        if not isinstance(value, kind) or isinstance(value, bool) != (kind is bool):
            raise Unread(f'{kind.__name__} was expected')
        return value
    return read


def text_map(value):
    if not isinstance(value, dict) or not all(isinstance(item, str) for item in value.values()):
        raise Unread('a mapping of strings was expected')
    return value


def seconds(value):
    """30s, 1m0s: a time as it is written here and as Compose renders it."""
    found = re.fullmatch('(?:([0-9]{1,6})h)?(?:([0-9]{1,6})m)?(?:([0-9]{1,6})s)?', value) if isinstance(value, str) else None
    if not value or not found:
        raise Unread('a time in h, m and s was expected')
    hours, minutes, rest = (int(part or 0) for part in found.groups())
    return hours * 3600 + minutes * 60 + rest


def probe(value):
    times = ('interval', 'timeout', 'start_period', 'start_interval')
    if not isinstance(value, dict) or set(value) - {'test', 'retries', *times}:
        raise Unread('a test, times and retries were expected, nothing else')
    read = {key: seconds(value[key]) for key in times if key in value}
    if 'test' in value:
        read['test'] = strings(value['test'])
    if 'retries' in value:
        read['retries'] = same(int)(value['retries'])
    return read


def attached(value):
    if isinstance(value, dict):
        if any(options is not None for options in value.values()):
            raise Unread('a network is attached with options')
        return sorted(value, key=str)
    return sorted(strings(value))


def depended(value):
    if isinstance(value, list):
        return {name: 'service_started' for name in strings(value)}
    if not isinstance(value, dict):
        raise Unread('a mapping was expected')
    conditions = {}
    for name, how in value.items():
        if (not isinstance(how, dict) or set(how) - {'condition', 'required', 'restart'}
                or how.get('required', True) is not True or how.get('restart')):
            raise Unread('a dependency has options this does not allow')
        conditions[name] = how.get('condition', 'service_started')
    return conditions


def published(value):
    """(host address, host port, container port), each as text."""
    found = []
    for port in value if isinstance(value, list) else [None]:
        if isinstance(port, str):
            parts = fields(port)
            if len(parts) != 3:
                raise Unread('a port is not host address:host port:container port')
            found.append(tuple(parts))
        elif (isinstance(port, dict) and not set(port) - {'mode', 'host_ip', 'target', 'published', 'protocol'}
              and port.get('mode', 'ingress') == 'ingress' and port.get('protocol', 'tcp') == 'tcp'
              and same(int)(port.get('target', '')) and isinstance(port.get('published'), (str, int))
              and not isinstance(port.get('published'), bool)):
            found.append((port.get('host_ip'), str(port['published']), str(port['target'])))
        else:
            raise Unread('a port is in a form this does not allow')
    return sorted(found, key=repr)


def mounted(value):
    """(kind, source, target, read-only), the source as text: as it is
    written, or as Compose rendered it. Nothing is made of a path here."""
    found = []
    for mount in value if isinstance(value, list) else [None]:
        if isinstance(mount, str):
            parts = fields(mount)
            if len(parts) == 2:
                parts.append('rw')
            if len(parts) != 3 or parts[2] not in ('ro', 'rw'):
                raise Unread('a mount is not source:target[:ro]')
            kind = 'bind' if parts[0][:1] in ('/', '.', '$', '~') else 'volume'
            found.append((kind, parts[0], parts[1], parts[2] == 'ro'))
        elif (isinstance(mount, dict) and not set(mount) - {'type', 'source', 'target', 'read_only', 'bind', 'volume'}
              and (mount.get('bind') or {}) in ({}, {'create_host_path': True}) and not mount.get('volume')
              and isinstance(mount.get('read_only', False), bool)):
            found.append((mount.get('type'), mount.get('source'), mount.get('target'), mount.get('read_only', False)))
        else:
            raise Unread('a mount is in a form this does not allow')
    return sorted(found, key=repr)


# The words of Compose a diagnostic may repeat. Any other key is text of the
# file like a value is, and is not printed.
WORDS = frozenset("""
    attachable build cap_add cap_drop cgroup cgroup_parent command configs container_name depends_on deploy devices
    disable dns domainname driver driver_opts enable_ipv4 enable_ipv6 entrypoint env_file environment expose extends
    external external_links extra_hosts group_add healthcheck hostname image include init internal ipam ipc
    isolation labels links logging mac_address name network_mode networks pid platform ports post_start pre_stop
    privileged profiles pull_policy read_only restart runtime secrets security_opt services shm_size
    stop_grace_period stop_signal sysctls tmpfs tty ulimits use_api_socket user userns_mode uts volumes
    volumes_from working_dir""".split())


def named(key):
    """A key of the model for a diagnostic: itself when it is a word of Compose."""
    return f'the key {key}' if isinstance(key, str) and key in WORDS else 'a key this check has no name for'


def compose_problems(model, base, rendered=None):
    """What the Compose model has that the allowlist above does not, or the
    other way round. The model is the file as written (read_yaml), or, with
    rendered = dict(project=…, env=…, profiles=[…]), what `docker compose
    config` made of it: there the variables are filled in and a port or a
    mount is a mapping. base is the directory of the Compose file. A problem
    names a service and a key and never holds a value of the model."""
    try:
        return allowlist_problems(model, base, rendered)
    except Exception as surprised:      # a model of a shape nobody thought of is a problem, not a pass
        return [f'the model is not in a form this check reads ({type(surprised).__name__})']


def allowlist_problems(model, base, rendered):
    problems = []
    env = rendered['env'] if rendered else None

    def keys(what, mapping, allowed):
        if not isinstance(mapping, dict):
            problems.append(f'{what}: a mapping was expected')
            return {}
        for key in sorted(set(mapping) - set(allowed), key=repr):
            problems.append(f'{what}: {named(key)} is not on the allowlist')
        return mapping

    top = keys('the file', model, ('services', 'networks', 'volumes') + (('name',) if rendered else ()))
    if rendered and top.get('name') != rendered['project']:
        problems.append('the project is not the one asked for')

    # Read on its own, before anything is compared: no later reading of a
    # value can take a variable out of sight again.
    if not rendered:
        written = top.get('services') if isinstance(top.get('services'), dict) else {}
        for what, part in [(named(key), {key: value}) for key, value in top.items() if key != 'services'] + [
                (name if name in SERVICES else 'a service the allowlist does not have', {name: value})
                for name, value in written.items()]:
            if stray_dollar(part):
                problems.append(f'{what}: a $ that is neither $$ nor one of the variables of the allowlist, '
                                'written ${NAME:?} (VARIABLES in scripts/compose.py)')
    binary = os.path.normpath(os.path.join(base, BINARY_AS_WRITTEN)) if rendered else BINARY_AS_WRITTEN
    compared = dict(
        image=(same(str), None), user=(same(str), None), read_only=(same(bool), None), cap_drop=(strings, []),
        security_opt=(strings, []), tmpfs=(strings, []), working_dir=(same(str), None), labels=(text_map, {}),
        environment=(text_map, {}), networks=(attached, ['default']), depends_on=(depended, {}),
        profiles=(strings, []), ports=(published, []), volumes=(mounted, []),
        entrypoint=(strings, None), command=(strings, None), healthcheck=(probe, None),
        stop_grace_period=(seconds, None))
    expected = set(SERVICES) if not rendered else {'db', 'control'} | {PROFILES[p] for p in rendered['profiles']}
    services = top.get('services') or {}
    if not isinstance(services, dict):
        problems.append('services: a mapping was expected')
        services = {}
    if set(services) - expected:
        problems.append(f'services: {len(set(services) - expected)} that the allowlist does not have')
    for name in sorted(expected - set(services)):
        problems.append(f'{name}: the service is not there')
    for name in sorted(expected & set(services)):
        service = keys(name, services[name], compared)
        for key, (read, absent) in compared.items():
            wanted = SERVICES[name].get(key, absent)
            wanted = fill(wanted, env) if rendered else wanted
            if key in ('ports', 'volumes'):
                wanted = sorted((tuple(binary if part == BINARY[1] else part for part in item) for item in wanted), key=repr)
            if not rendered and key in service and service[key] is None:
                # Written with no value: Compose refuses some, and absent is
                # another reading of it. (A rendering writes null for a key a
                # service does not have: there it is absent.)
                problems.append(f'{name}: {key}: a key with no value')
                continue
            try:
                got = absent if service.get(key) is None else read(service[key])
            except Unread as why:
                problems.append(f'{name}: {key}: {why}')
                continue
            if got != wanted:
                problems.append(f'{name}: {key} is not what the allowlist gives it '
                                f'(SERVICES[{name!r}] in scripts/compose.py)')

    networks = keys('networks', top.get('networks') or {}, NETWORKS)
    for name, internal in NETWORKS.items():
        network = keys(f'network {name}', networks.get(name) or {},
                       ('name', 'internal', 'ipam', 'driver', 'driver_opts', 'external'))
        if name not in networks:
            problems.append(f'network {name}: it is not there')
        elif (network.get('internal', False) is not internal or network.get('ipam') or network.get('driver_opts')
              or network.get('driver', 'bridge') != 'bridge' or network.get('external')
              or network.get('name', None if not rendered else '') != (f'{rendered["project"]}_{name}' if rendered else None)):
            problems.append(f'network {name}: must be {"internal" if internal else "not internal"}, a bridge of '
                            f'this project, with no driver option, address plan or outside network')
    volumes = keys('volumes', top.get('volumes') or {}, VOLUMES)
    for name in VOLUMES:
        volume = keys(f'volume {name}', volumes.get(name) or {}, ('name',))
        if name not in volumes or volume.get('name', None if not rendered else '') != (
                f'{rendered["project"]}_{name}' if rendered else None):
            problems.append(f'volume {name}: must be a named volume of this project with no option')
    return problems


def quiet(text, limit=1500, end=False, more=None):
    """Text for a diagnostic that another program or a file had a hand in:
    no control character, no value of an environment variable (its name
    stands in), and no more than limit characters (the end of it when end is
    set). The variables are the inherited ones and those of more (what a
    child was given besides, also under a name it inherited with another
    value: both values are looked for). A value is also found where repr or
    JSON escaped it, without the white space at its ends, and, when it has
    several lines, a line at a time; a value or a line of fewer than 8
    characters is not looked for. It cannot know a secret that is not in the
    environment: what may hold one is not passed here at all
    (compose_problems prints no value)."""
    text, known = str(text), []
    for name, value in [*os.environ.items(), *(more or {}).items()]:
        for part in {form for line in {value, *value.splitlines()} for form in (line, line.strip())}:
            if len(part) >= 8:
                known += [(form, name) for form in {part, repr(part)[1:-1], json.dumps(part)[1:-1],
                                                    json.dumps(part, ensure_ascii=False)[1:-1]}]
    # Where every form is in the text as it came, also where it begins again
    # before it ends (a lookahead: the seventh review, L22), then each run of
    # marked characters is one name: two values that overlap are both hidden
    # (the sixth review, L22), not the second left after the first is replaced.
    spans = sorted((at, at + len(form), name) for form, name in known
                   for at in (m.start() for m in re.finditer('(?=' + re.escape(form) + ')', text)))
    hidden, at = [], 0
    for start, stop, name in spans:
        if start >= at:
            hidden += [text[at:start], f'<{name}>']
        at = max(at, stop)
    text = ''.join(hidden) + text[at:]
    text = ''.join(char if char == '\n' or char.isprintable() else '?' for char in text)
    if len(text) > limit:
        text = ('... ' + text[-limit:]) if end else (text[:limit] + ' ...')
    return text


def docker_env(**more):
    """The environment docker is run with: where the client and its plugins
    are found and how the daemon is reached, and nothing else of what this
    process inherited. No COMPOSE_* setting and no stray variable reaches
    the Compose file."""
    return dict({name: os.environ[name] for name in DOCKER_ENV if name in os.environ}, **more)


DOCKER_ENV = ('PATH', 'HOME', 'TMPDIR', 'XDG_RUNTIME_DIR', 'DOCKER_CONFIG', 'DOCKER_HOST', 'DOCKER_CONTEXT',
              'DOCKER_CERT_PATH', 'DOCKER_TLS_VERIFY', 'DOCKER_API_VERSION')


def call(cmd, env=None, timeout=None, input=None):
    """Runs cmd and returns what it printed. What it says on stderr is shown
    as it comes, a line at a time and only through quiet(): bounded, with no
    control character and no value of the environment, the inherited one or
    the one the child was given. input: bytes given to it on stdin as they
    are (nothing otherwise)."""
    with sp.Popen([str(word) for word in cmd], env=env, stdin=sp.DEVNULL if input is None else sp.PIPE,
                  stdout=sp.PIPE, stderr=sp.PIPE, text=True, errors='replace') as child:
        if input is not None:
            def feed():
                with contextlib.suppress(BrokenPipeError):
                    child.stdin.buffer.write(input)
                    child.stdin.close()
            threading.Thread(target=feed, daemon=True).start()
        def show():
            for line in child.stderr:
                if line.strip():
                    # Looked through before it is trimmed: a value may end in white space.
                    sys.stderr.write(quiet(line.rstrip('\r\n'), 500, more=env).rstrip() + '\n')
                    sys.stderr.flush()
        shown = threading.Thread(target=show, daemon=True)
        shown.start()
        stop = threading.Timer(timeout, child.kill) if timeout else None
        if stop:
            stop.start()
        try:
            out = child.stdout.read()
            shown.join()
            status = child.wait()
        finally:
            if stop:
                stop.cancel()
    if status:
        raise sp.CalledProcessError(status, cmd)
    return out


def render(data, base, project, env, profiles=()):
    """(model, None) as `docker compose config` renders data, the bytes of
    a Compose file in the directory base, given on stdin, or (None, why).
    What Compose said of a file it refused is not kept: it quotes the file
    (a port, a time, a variable's own message), and this script's reading
    of the file is no proof that there is nothing in it that is not written
    here too (the fourth review, M10). Only bytes this script read as the
    allowlist says are given to it (accepted_problems, check_problems): no
    anchor, alias or merge, and no more than LARGEST characters."""
    try:
        made = sp.run(['docker', 'compose', '--env-file', '/dev/null', '-f', '-', '--project-directory', str(base),
                       '-p', project, *[arg for profile in profiles for arg in ('--profile', profile)],
                       'config', '--format', 'json'],
                      env=docker_env(**env), input=data, stdout=sp.PIPE, stderr=sp.DEVNULL)
    except OSError:
        return None, 'docker could not be run'
    if made.returncode:
        return None, (f'docker compose config refused the file (exit status {made.returncode}). What it said is '
                      'not repeated, because it can quote the file')
    try:
        return json.loads(made.stdout.decode('utf-8', 'replace')), None
    except ValueError:
        return None, 'docker compose config did not print JSON'
    except RecursionError:      # a model nested deeper than json reads: a problem, not a traceback
        return None, 'docker compose config printed JSON nested deeper than this reads'


def rendered_problems(data, base, project, env, profiles):
    """compose_problems of what Compose renders for one combination of profiles."""
    model, failed = render(data, base, project, env, profiles)
    if failed:
        return [failed]
    return compose_problems(model, str(base), dict(project=project, env=env, profiles=profiles))


COMBINATIONS = ([], *([profile] for profile in PROFILES))


def rendering_problems(data, base, project, env):
    """rendered_problems for every combination of profiles, each line saying which."""
    return [f'rendered{"".join(f" --profile {profile}" for profile in profiles)}: {problem}'
            for profiles in COMBINATIONS for problem in rendered_problems(data, base, project, env, profiles)]


def text_problems(text, base):
    """compose_problems of the text of a Compose file as it is written."""
    try:
        model = read_yaml(text)
    except SystemExit as stopped:
        return [str(stopped)]
    except Exception as failed:     # a text the reader did not expect is a problem, not a traceback
        return [f'the file is not in a form this check reads ({type(failed).__name__})']
    return compose_problems(model, base)


def file_bytes(file=None):
    """The bytes of a Compose file (the module's, as it is when called), no
    more than one past what read_yaml reads: a longer file is refused."""
    with open(file or COMPOSE_FILE, 'rb') as source:
        return source.read(LARGEST + 1)


def bytes_problems(data, base):
    """text_problems of the bytes of a Compose file: as they are, so a
    carriage return stays one."""
    try:
        text = data.decode('utf-8')
    except UnicodeError as failed:
        return [f'the file could not be read ({type(failed).__name__})']
    return text_problems(text, base)


def written_problems(file=None):
    file = file or COMPOSE_FILE
    try:
        data = file_bytes(file)
    except OSError as failed:
        return [f'the file could not be read ({type(failed).__name__})']
    return bytes_problems(data, str(Path(file).parent))


def accepted_problems(data, base, project, env):
    """What keeps the bytes of a Compose file from being given to Compose
    for a command: the problems as written, or when there is none, those of
    what Compose renders of the same bytes in the environment the command is
    run with (a check under another environment says nothing of this one).
    Bytes refused as written are not given to Compose at all."""
    problems = [f'as written: {problem}' for problem in bytes_problems(data, base)]
    return problems or rendering_problems(data, base, project, env)


RENDER_ENV = dict(DEV_DIR='/nonexistent/aeos-dev', DEV_USER='1000:1000', DEV_OWNER='check',
                  DEV_WEB_PORT='18080', DEV_GATEWAY_PORT='18443')


def check_problems(file=None, file_only=False):
    """(problems, what was checked). Starts nothing and needs no daemon."""
    file = file or COMPOSE_FILE
    base = str(Path(file).parent)
    try:
        data = file_bytes(file)     # read once: what is rendered is what was read as written
    except OSError as failed:
        data, written = None, [f'the file could not be read ({type(failed).__name__})']
    else:
        written = bytes_problems(data, base)
    problems = [f'as written: {problem}' for problem in written]
    if file_only:
        return problems, 'written only (--file-only): what docker compose renders was NOT checked'
    if problems:        # Compose is given only what was read as the allowlist says (render)
        return problems, 'written only: a file refused as written is not given to docker compose'
    try:
        version = sp.run(['docker', 'compose', 'version', '--short'], env=docker_env(), stdin=sp.DEVNULL,
                         stdout=sp.PIPE, stderr=sp.PIPE, text=True, errors='replace')
    except OSError:
        version = None
    if version is None or version.returncode:
        raise SystemExit(
            'FAIL docker compose could not be run here, so what Compose renders from deploy/compose/compose.yaml '
            'was not checked (ADR-009 S29, ADR-025). The Linux CI runner must have the Docker Compose plugin '
            '(docs/runbooks/CI_RUNNERS.md). On a machine without Docker, outside CI, '
            '`make compose-check COMPOSE_CHECK_FLAGS=--file-only` reads the file only and says so.')
    problems += rendering_problems(data, base, 'aeos-check', RENDER_ENV)
    return problems, (f'rendered by docker compose {quiet(version.stdout.strip(), 40)} config '
                      f'for {len(COMBINATIONS)} profile combinations')


def check(file_only=False):
    """Fails when compose.yaml is not what the allowlist above says. Reads
    the file, and what `docker compose config` makes of it for each
    combination of profiles (ADR-009 S29). Rendering is not optional in CI."""
    if file_only and (os.environ.get('CI') or os.environ.get('GITHUB_ACTIONS')):
        raise SystemExit('FAIL --file-only is refused in CI: the Linux job must check what docker compose renders.')
    problems, checked = check_problems(file_only=file_only)
    how = checked if checked.startswith('written') else 'written and as ' + checked
    if problems:
        raise SystemExit('FAIL deploy/compose/compose.yaml is not what the allowlist of ADR-025 says '
                         '(scripts/compose.py):\n  ' + '\n  '.join(problems) + f'\n  (looked at as {how})')
    print(f'PASS deploy/compose/compose.yaml: {len(SERVICES)} services are what the allowlist of ADR-025 says, as {how}')


def running_problems(stack):
    """The same allowlist on what Compose renders for this stack, and its
    conditions on the containers Docker actually started."""
    env = {name: stack.env[name] for name in VARIABLES}
    problems = accepted_problems(file_bytes(), str(COMPOSE_FILE.parent), stack.project, env)

    def inspect(kind, name):
        return json.loads(call(['docker', kind, 'inspect', name], env=stack.env))[0]

    def mounts(container):
        return sorted((m['Type'], m.get('Name') if m['Type'] == 'volume' else m['Source'], m['Destination'], not m['RW'])
                      for m in container['Mounts'])

    def listed(found):
        return '; '.join(f'{kind} {source} at {target} {"ro" if read_only else "rw"}'
                         for kind, source, target, read_only in found)

    def plain(network):
        # The daemon writes these two itself (Engine 28 and later). Any other
        # option, a gateway mode or a host binding address, was asked for.
        return network['Driver'] == 'bridge' and not set(network['Options'] or {}) - {
            'com.docker.network.enable_ipv4', 'com.docker.network.enable_ipv6'}

    def wanted(name):
        return sorted(('volume', f'{stack.project}_{m[1]}', m[2], m[3]) if m[0] == 'volume' else
                      (m[0], str(LINUX_CP) if m[1] == BINARY[1] else m[1], m[2], m[3])
                      for m in fill(SERVICES[name]['volumes'], env))

    control = inspect('container', stack.compose('ps', '-q', 'control').strip())
    db = inspect('container', stack.compose('ps', '-q', 'db').strip())
    host = control['HostConfig']
    default, loopback = (inspect('network', f'{stack.project}_{name}') for name in ('default', 'loopback'))
    for ok, what in [
        (control['Config']['User'] == env['DEV_USER'], 'control: does not run as the caller\'s uid and gid'),
        (host['ReadonlyRootfs'] is True, 'control: the root file system is writable'),
        (host['CapDrop'] == ['ALL'] and not host['CapAdd'], 'control: capabilities are left'),
        (host['SecurityOpt'] == ['no-new-privileges:true'], 'control: privileges can be gained'),
        (host['Privileged'] is False and not host['PidMode'] and host['IpcMode'] in ('', 'private', 'shareable')
         and not host['UTSMode'] and not host['UsernsMode'], 'control: privileged or in a namespace of the host'),
        (host['PortBindings'] == {'8080/tcp': [{'HostIp': '127.0.0.1', 'HostPort': env['DEV_WEB_PORT']}],
                                  '8443/tcp': [{'HostIp': '127.0.0.1', 'HostPort': env['DEV_GATEWAY_PORT']}]},
         'control: the published ports are not the two on 127.0.0.1'),
        (mounts(control) == wanted('control') and host['Tmpfs'] == {'/tmp': 'mode=1777,nosuid,nodev'},
         f'control: the mounts are not the ones of the allowlist: {listed(mounts(control))}; '
         f'{len(host["Tmpfs"] or {})} tmpfs'),
        ((control['Config'].get('Healthcheck') or {}).get('Test') == SERVICES['control']['healthcheck']['test'],
         'control: the healthcheck is not the HTTPS probe'),
        (sorted(control['NetworkSettings']['Networks']) == [f'{stack.project}_default', f'{stack.project}_loopback'],
         'control: attached to other networks'),
        (not any((db['HostConfig']['PortBindings'] or {}).values()), 'db: a port is published'),
        (mounts(db) == wanted('db'), f'db: the mounts are not the ones of the allowlist: {listed(mounts(db))}'),
        (list(db['NetworkSettings']['Networks']) == [f'{stack.project}_default'], 'db: attached to another network'),
        (default['Internal'] is True and plain(default), 'db: its network is not a plain internal bridge'),
        (not loopback['Internal'] and plain(loopback), 'control: the published network is not a plain bridge'),
    ]:
        if not ok:
            problems.append(quiet('running ' + what, 900))
    return problems


def end_of(path, limit=4000):
    """The end of a log this script kept, fit to be printed (quiet)."""
    with open(path, errors='replace') as log:
        return quiet(log.read(), limit, end=True)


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
    problems = running_problems(stack)
    if problems:
        raise SystemExit('The deployment does not keep the conditions of ADR-025:\n  ' + '\n  '.join(problems))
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
        logs = []
        for name in ('first', 'second'):
            issued = api('/v1/workers/enrollment-codes', {'name': name})
            state = stack.root / name
            call([WORKER, 'enroll', '--state-dir', state, '--server', f'127.0.0.1:{stack.gateway}',
                  '--server-fingerprint', issued['serverFingerprint'], '--key-storage', 'file'],
                 env=dict(os.environ, AEOS_ENROLLMENT_CODE=issued['code']), timeout=20)
            log = children.enter_context(open(stack.root / (name + '.log'), 'w'))
            worker = children.enter_context(sp.Popen([WORKER, 'run', '--state-dir', state, '--sync-dir', ''],
                                                      stdout=log, stderr=log))
            children.callback(worker.terminate)
            logs.append(log)
        for _ in range(60):
            if {w['name'] for w in api('/v1/workers')['items'] if w['connected']} == {'first', 'second'}:
                print('PASS Linux control, embedded console, DB and two native mTLS Workers')
                return
            time.sleep(0.5)
        for log in logs:
            log.flush()
            sys.stderr.write(f'--- the end of {Path(log.name).name}\n{end_of(log.name)}\n')
        raise SystemExit('Workers did not both connect.')


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('action', choices=['up', 'code', 'down', 'smoke', 'check'])
    parser.add_argument('--file-only', action='store_true',
                        help='check: read the file only, without docker compose (refused in CI)')
    args = parser.parse_args()
    try:
        if args.action == 'check':
            check(args.file_only)
        elif args.file_only:
            parser.error('--file-only belongs to check')
        else:
            deploy(args)
    except sp.CalledProcessError as failed:
        # The command has said why on stderr (psql is the exception: its
        # errors can repeat a password). No argument here holds a secret.
        raise SystemExit(quiet(f'Stopped: exit status {failed.returncode} from: ' + ' '.join(map(str, failed.cmd)), 600))
    except OSError as failed:
        # urllib's errors are OSErrors with no strerror: say what they say.
        why = f'{failed.strerror}: {failed.filename}' if failed.strerror else str(failed) or type(failed).__name__
        raise SystemExit(quiet('Stopped: ' + why, 600))


def take_down(stack):
    """Removes a smoke deployment with its volumes, through Stack.compose (so
    only from a file the allowlist accepts), when one may have been started:
    up starts nothing before the directory is prepared. None when it is
    gone or was never there, or what to say when it was not removed."""
    if not (stack.root / 'prepared').exists():
        return None
    try:
        stack.compose('down', '--volumes')
    except (SystemExit, sp.CalledProcessError, OSError) as failed:
        why = 'compose.yaml is not what the allowlist says' if isinstance(failed, SystemExit) else type(failed).__name__
        return (f'The smoke deployment {stack.project} was not removed ({why}): remove the containers, networks '
                f'and volume of the Compose project {stack.project} '
                f'(docker ps -a --filter label=com.docker.compose.project={stack.project} lists the containers)')
    return None


def dev_dir():
    """The development directory: AEOS_DEV_DIR, or ~/.aeos-dev, relative to
    the working directory when it is not absolute. Only a path of plain
    segments: no '.', '..', empty segment or trailing '/'. Python takes such
    a path one way (/etc/../x is /private/x where /etc is a link to
    /private/etc) and Compose renders it another (/x), so one deployment
    could be checked and another started: the fifth review, M14. A link
    within the path is followed alike by both. AEOS_DEV_DIR set to nothing
    is refused, not taken for unset: an empty substitution must not pick
    the default deployment (the sixth review, M14)."""
    given = os.environ.get('AEOS_DEV_DIR', str(Path.home() / '.aeos-dev'))      # set and empty: refused below
    path = given if given.startswith('/') else os.path.join(os.getcwd(), given)
    if not re.fullmatch('(/[^/\0]+)+', path) or {'.', '..'} & set(path.split('/')):
        raise SystemExit('AEOS_DEV_DIR (or the home directory) must be a path, not empty, without ".", ".." or '
                         'empty segments and without a trailing "/".')
    return Path(path)


def deploy(args):
    os.umask(0o077)
    if not os.getuid():         # before anything is looked at or asked of docker
        raise SystemExit('Use a non-root account.')
    if args.action in ('up', 'code', 'smoke'):
        built()
    endpoint = os.environ.get('DOCKER_HOST')
    if os.environ.get('DOCKER_CONTEXT') or not endpoint:
        endpoint = call(['docker', 'context', 'inspect', '--format', '{{.Endpoints.docker.Host}}'],
                        env=docker_env()).strip()
    if not endpoint.startswith('unix://'):
        raise SystemExit('Local Docker socket required.')
    if args.action == 'smoke':
        with tempfile.TemporaryDirectory() as tmp:
            stack = Stack(Path(tmp).resolve(), smoke=True)
            try:
                smoke_test(stack)
            except BaseException:
                # The failure that stopped the smoke is the one reported.
                left = take_down(stack)
                if left:
                    sys.stderr.write(left + '\n')
                raise
            left = take_down(stack)
            if left:
                raise SystemExit(left)
        return
    root = dev_dir()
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
