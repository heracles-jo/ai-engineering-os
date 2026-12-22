"""Tests of `scripts/compose.py check`. make compose-check runs them first:
    python3 -I scripts/compose_test.py

MUTATIONS is the list of changes to deploy/compose/compose.yaml that the
check must refuse: each takes away a condition of ADR-025 or brings in a way
around one, and the ones the reviews of P1-006 found passing are among them.
The tests apply each to the text in memory. The evidence script
(context/evidence/P1-006/mutation_compose_check.py) applies the same list to
the file and runs the command. RENDERED_MUTATIONS changes the model Compose
rendered, so that the look at the rendering is tested without the look at the
file standing in front of it. context/evidence/P1-006/mutation_compose_checker.py
takes conditions out of compose.py and expects these tests to fail.

The tables are written against the text of the committed compose.yaml: a
change to that file, also one that means the same to Compose, is made in the
tables too (ADR-025, limit 2).

What a failing test prints holds no text of compose.yaml (Case, Result):
this suite runs in CI before the check, on whatever file is there.
"""
import concurrent.futures
import contextlib
import copy
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import time
import unittest
from unittest import mock
import urllib.error

sys.dont_write_bytecode = True       # no scripts/__pycache__ in the checkout
HERE = Path(__file__).resolve().parent
_spec = importlib.util.spec_from_file_location('compose', HERE / 'compose.py')
compose = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(compose)

# As it is, and whatever it is: a file that is not UTF-8, or that lacks a
# part the tables are written against, fails tests that say which. It does
# not stop this suite before it begins (the fifth review, L28).
TEXT = compose.file_bytes().decode('utf-8', errors='replace')     # no more than the reader reads (the sixth review, M13)
BASE = str(compose.COMPOSE_FILE.parent)
MISSING = '\0 not in compose.yaml \0'     # what between() gives for a part that is not there


class Said(AssertionError):
    """A failure in words of this file. Of every other exception a test
    meets, only the kind is printed (Result): an assertion of mock, a bare
    assert or an exception of compose.py can quote what it compared or read."""
ENTRY = '    entrypoint: ["/bin/sh", "-ec"]\n'            # control's entrypoint (the operator's is a block)
DB = '    image: postgres:18.7@'                           # the first line of db
CONTROL = '    networks: [default, loopback]\n'            # a line of control
CONFIG = '      - "${DEV_DIR:?}/config:/data/config"\n'    # the last mount of control
LOOPBACK = '  loopback: {}\n'
WEB = '"127.0.0.1:${DEV_WEB_PORT:?}:8080"'
PROBE = 'test: ["CMD", "/opt/controlplane", "probe", "/data/browser/cert.pem"]'
LAST_FLAGS = '        --gateway-addr :8443 --ca-dir /data/ca --config-dir /data/config\n'
# The mount of the binary into control, with the line after it (the operator has the same mount).
BINARY_OF_CONTROL = '      - "../../bin/compose/controlplane:/opt/controlplane:ro"\n      - "${DEV_DIR:?}/app-url'
M11 = '      - "../../${XDG_RUNTIME_DIR-default}/../bin/compose/controlplane:/opt/controlplane:ro"\n      - "${DEV_DIR:?}/app-url'


def between(first, after):
    """The lines of compose.yaml from the one that begins with first to the
    one before after, or MISSING (which mutated() refuses, by name)."""
    start = TEXT.find(first)
    end = TEXT.find(after, start + 1) if start >= 0 else -1
    return TEXT[start:end] if end >= 0 else MISSING


OPERATOR = between('  operator:\n', '  control:\n')
# What operator and control both have, as each writes it out: the file has
# no anchors, so a change to one is not a change to the other.
OPERATOR_HEAD = between('  operator:\n', '    profiles: [operator]\n')
CONTROL_HEAD = between('  control:\n', '    depends_on:\n')


def in_control(old, new):
    """(the head of control, it with old made new): old is in both services."""
    return CONTROL_HEAD, CONTROL_HEAD.replace(old, new, 1) if old in CONTROL_HEAD else MISSING


def in_operator(old, new):
    return OPERATOR_HEAD, OPERATOR_HEAD.replace(old, new, 1) if old in OPERATOR_HEAD else MISSING


GITLEAKS = 'gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f'
CONTROL_PROBE = between('    healthcheck:\n      test: ["CMD", "/opt/controlplane"', '    stop_grace_period:')
DB_PROBE = between('    healthcheck:\n      test: ["CMD", "pg_isready"', '\n  operator:\n')

# (name, text to find once, text to put there). Each is refused as written,
# so Compose is not given it (accepted_problems): what Compose renders is
# looked at in RENDERED_MUTATIONS, as changes to the rendering of the
# committed file.
MUTATIONS = [
    # The first review (M2): a condition is taken out.
    ('read-only root: remove read_only', *in_control('    read_only: true\n', '')),
    ('read-only root: the operator without read_only', *in_operator('    read_only: true\n', '')),
    ('read-only root: control sets read_only: false', CONTROL, CONTROL + '    read_only: false\n'),
    ('capabilities: remove cap_drop', *in_control('    cap_drop: [ALL]\n', '')),
    ('capabilities: the operator without cap_drop', *in_operator('    cap_drop: [ALL]\n', '')),
    ('capabilities: add cap_add', ENTRY, ENTRY + '    cap_add: [NET_ADMIN]\n'),
    ('privilege: remove no-new-privileges', *in_control('    security_opt: ["no-new-privileges:true"]\n', '')),
    ('privilege: the operator without no-new-privileges', *in_operator('    security_opt: ["no-new-privileges:true"]\n', '')),
    ('privilege: add seccomp:unconfined', *in_control('["no-new-privileges:true"]',
                                                      '["no-new-privileges:true", "seccomp:unconfined"]')),
    ('privilege: privileged: true', ENTRY, ENTRY + '    privileged: true\n'),
    ('user: remove user', *in_control('    user: "${DEV_USER:?}"\n', '')),
    ('user: the operator without user', *in_operator('    user: "${DEV_USER:?}"\n', '')),
    ('user: control runs as root', CONTROL, CONTROL + '    user: "0:0"\n'),
    ('loopback publish: web port on every interface', WEB, '"${DEV_WEB_PORT:?}:8080"'),
    ('loopback publish: gateway port on 0.0.0.0', '"127.0.0.1:${DEV_GATEWAY_PORT:?}:8443"',
     '"0.0.0.0:${DEV_GATEWAY_PORT:?}:8443"'),
    ('internal network: remove internal: true', '  default:\n    internal: true\n', '  default: {}\n'),
    ('internal network: db also on the published network', DB, '    networks: [default, loopback]\n' + DB),
    ('internal network: db on the host network', DB, '    network_mode: host\n' + DB),
    ('DB port: publish 5432', DB, '    ports: ["5432:5432"]\n' + DB),
    ('DB port: publish 5432 on 127.0.0.1', DB, '    ports: ["127.0.0.1:5432:5432"]\n' + DB),
    ('namespace: control in the host pid namespace', CONTROL, CONTROL + '    pid: host\n'),
    ('Docker socket: a volume of control', CONFIG, CONFIG + '      - "/var/run/docker.sock:/var/run/docker.sock"\n'),
    ('image: the control image without its digest', *in_control(GITLEAKS, 'gitleaks:v8.30.1')),
    ('repeated key: a second read_only: false', ENTRY, ENTRY + '    read_only: false\n'),
    ('profile: control behind a profile', CONTROL, CONTROL + '    profiles: [later]\n'),
    # The second reviews (Codex M3-M5, Claude N4): what a list of forbidden keys let through.
    ('M3 Docker API: use_api_socket', CONTROL, CONTROL + '    use_api_socket: true\n'),
    ('M3 Docker API: /var/run bound into control', CONFIG, CONFIG + '      - "/var/run:/host-run:ro"\n'),
    ('M3 hook: a privileged post_start hook of control', CONTROL,
     CONTROL + '    post_start:\n      - command: /bin/true\n        privileged: true\n'),
    ('M3 hook: an extension mapping nobody listed', 'services:\n',
     'x-hook:\n  command: /bin/true\n  privileged: true\n\nservices:\n'),
    ('M4 network: routed gateway mode on the published network', LOOPBACK,
     '  loopback:\n    driver: bridge\n    driver_opts:\n      com.docker.network.bridge.gateway_mode_ipv4: routed\n'),
    ('M4 network: the published network is the host network driver', LOOPBACK, '  loopback:\n    driver: host\n'),
    ('N4 network: default is an outside network named bridge',
     '  default:\n    internal: true\n', '  default:\n    internal: true\n    external: true\n    name: bridge\n'),
    ('M5 user: control as another uid in group 0', CONTROL, CONTROL + '    user: "2001:0"\n'),
    ('M5 user: the check\'s own uid written into the file', *in_control('    user: "${DEV_USER:?}"\n', '    user: "1000:1000"\n')),
    ('N4 user: the uid of the caller in group 0', CONTROL, CONTROL + '    user: "1000:0"\n'),
    ('privilege: no-new-privileges:false', *in_control('["no-new-privileges:true"]', '["no-new-privileges:false"]')),
    ('read-only root: the operator alone sets read_only: false', '    profiles: [operator]\n',
     '    profiles: [operator]\n    read_only: false\n'),
    ('privilege: the database is privileged', DB, '    privileged: true\n' + DB),
    ('loopback publish: web port on [::]', WEB, '"[::]:${DEV_WEB_PORT:?}:8080"'),
    ('N4 mount: the whole development directory into control', CONFIG, CONFIG + '      - "${DEV_DIR:?}:/data/all:ro"\n'),
    ('N4 mount: the configuration store read-write somewhere else', CONFIG, '      - "${DEV_DIR:?}/config:/data/other"\n'),
    ('N4 mount: the CA key writable', '"${DEV_DIR:?}/ca:/data/ca:ro"', '"${DEV_DIR:?}/ca:/data/ca"'),
    ('N4 sysctls', CONTROL, CONTROL + '    sysctls: ["net.ipv4.ip_forward=1"]\n'),
    ('extends another service', CONTROL, CONTROL + '    extends: operator\n'),
    ('a service nobody listed', 'networks:\n  loopback', f'  extra:\n    image: ghcr.io/gitleaks/{GITLEAKS}\n    command: [migrate]\nnetworks:\n  loopback'),
    ('L14 an empty service', 'services:\n', 'services:\n  empty:\n'),
    ('M6 control depends on the optional operator', '      db:\n        condition: service_healthy\n',
     '      db:\n        condition: service_healthy\n      operator:\n        condition: service_started\n'),
    ('M6 the operator is behind another profile', '    profiles: [operator]\n', '    profiles: [other]\n'),
    ('L17 the operator service is removed', OPERATOR, ''),
    ('db: trust authentication by the environment', '      POSTGRES_PASSWORD_FILE: /run/db-pass\n',
     '      POSTGRES_PASSWORD_FILE: /run/db-pass\n      POSTGRES_HOST_AUTH_METHOD: trust\n'),
    ('TLS: control without the certificate flags',
     '        --tls-cert /data/browser/cert.pem --tls-key /data/browser/key.pem\n', ''),
    ('TLS: control with an http origin', '--public-origin https://127.0.0.1', '--public-origin http://127.0.0.1'),
    ('M8 a variable of the caller\'s environment in the file', WEB, '"127.0.0.1:${REVIEW_SAMPLE:?}:8080"'),
    ('M8 a variable with a default', WEB, '"127.0.0.1:${DEV_WEB_PORT:-8080}:8080"'),
    # L12: what this script's reader and Compose read differently.
    ('L12 an octal number', '      retries: 40\n', '      retries: 040\n'),
    ('L12 a # line under a folded scalar', *in_control('    cap_drop: [ALL]\n', '    cap_drop:\n      - >-\n        ALL\n        # annotation\n')),
    ('L12 a bare yes', *in_control('    read_only: true\n', '    read_only: yes\n')),
    # The third reviews (Codex M9, L17, L19; Claude R1): what a look at the shape of
    # a command, an image or a probe let through, and conditions no mutation held.
    ('M9 TLS: empty certificate flags after the real ones', LAST_FLAGS, LAST_FLAGS + '        --tls-cert= --tls-key=\n'),
    ('M9 TLS: the certificate flags given twice', LAST_FLAGS,
     LAST_FLAGS + '        --tls-cert /data/browser/cert.pem --tls-key /data/browser/key.pem\n'),
    ('M9 TLS: the flags only as arguments of a no-op', '        exec /opt/controlplane serve --addr :8080\n',
     '        : serve --addr :8080 --tls-cert /data/browser/cert.pem --tls-key /data/browser/key.pem\n'
     '        --public-origin https://127.0.0.1:${DEV_WEB_PORT:?} --gateway-addr :8443 ;\n'
     '        exec /opt/controlplane serve --addr :8080 --public-origin http://127.0.0.1:8080 ;\n'
     '        exec /opt/controlplane serve --addr :8080\n'),
    ('M9 command: prints the database URL', '        export AEOS_DATABASE_URL="$$(cat /run/app-url)" &&\n',
     '        cat /run/app-url && export AEOS_DATABASE_URL="$$(cat /run/app-url)" &&\n'),
    ('M9 probe: control has no healthcheck', CONTROL_PROBE, ''),
    ('M9 probe: control\'s always succeeds', PROBE, 'test: ["CMD", "/bin/true"]'),
    ('M9 probe: control\'s trusts another file', PROBE, 'test: ["CMD", "/opt/controlplane", "probe", "/data/ca/ca.pem"]'),
    ('M9 probe: control\'s is a shell line', PROBE, 'test: ["CMD-SHELL", "/opt/controlplane probe /data/browser/cert.pem || true"]'),
    ('M9 probe: control\'s is disabled', '      start_interval: 2s\n', '      start_interval: 2s\n      disable: true\n'),
    ('M9 probe: control\'s never gives up', '      retries: 3\n', '      retries: 1000000\n'),
    ('M9 probe: the database has no healthcheck', DB_PROBE, ''),
    ('M9 probe: the database\'s always succeeds', '["CMD", "pg_isready", "-q", "-h", "127.0.0.1", "-U", "postgres"]', '["CMD", "true"]'),
    ('M9 image: another pinned image for control', *in_control('gitleaks:v8.30.1@sha256:c00b', 'gitleaks:v8.30.1@sha256:d00b')),
    ('M9 image: another pinned image for the operator', *in_operator('gitleaks:v8.30.1@sha256:c00b', 'gitleaks:v8.30.1@sha256:d00b')),
    ('M9 image: another pinned image for the database', 'postgres:18.7@sha256:3eab', 'postgres:18.7@sha256:4eab'),
    ('M9 stop_grace_period: 0s', '    stop_grace_period: 40s\n', '    stop_grace_period: 0s\n'),
    ('R1 command: the database has one', DB, '    command: ["postgres", "-c", "listen_addresses=*"]\n' + DB),
    ('R1 entrypoint: the database has one', DB, '    entrypoint: ["/bin/sh", "-c", "exec docker-entrypoint.sh postgres"]\n' + DB),
    ('R1 entrypoint: control\'s is another shell', CONTROL, CONTROL + '    entrypoint: ["/bin/bash", "-c"]\n'),
    ('R1 entrypoint: the operator reads another file', 'cat /run/owner-url', 'cat /run/app-url'),
    ('R1 command: the operator\'s default is not migrate', '    command: [migrate]\n', '    command: [setup-code]\n'),
    ('R1 command: a variable of the caller\'s environment', '--ca-dir /data/ca', '--ca-dir ${HOME}'),
    ('R1 volume: driver options make it a host path', 'volumes:\n  postgres:\n',
     'volumes:\n  postgres:\n    driver_opts:\n      type: none\n      o: bind\n      device: /\n'),
    ('R1 volume: an outside volume', 'volumes:\n  postgres:\n', 'volumes:\n  postgres:\n    external: true\n'),
    ('R1 tmpfs: exec allowed', *in_control('["/tmp:mode=1777,nosuid,nodev"]', '["/tmp:mode=1777,exec"]')),
    ('R1 tmpfs: a second one', *in_control('["/tmp:mode=1777,nosuid,nodev"]', '["/tmp:mode=1777,nosuid,nodev", "/run"]')),
    ('R1 working_dir: the configuration store', *in_control('    working_dir: /tmp\n', '    working_dir: /data/config\n')),
    ('R1 label: one more', *in_control('      aeos.owner: "${DEV_OWNER:?}"\n',
                                       '      aeos.owner: "${DEV_OWNER:?}"\n      com.docker.compose.project: other\n')),
    ('R1 network: attached with an alias', CONTROL,
     '    networks:\n      default:\n        aliases: [db]\n      loopback:\n'),
    ('R1 dependency: not required', '        condition: service_healthy\n',
     '        condition: service_healthy\n        required: false\n'),
    ('R1 dependency: only started', '        condition: service_healthy\n', '        condition: service_started\n'),
    ('R1 network: an address plan on the published network', LOOPBACK,
     '  loopback:\n    ipam:\n      config:\n        - subnet: 10.250.0.0/24\n'),
    ('R1 network: the published network is gone', LOOPBACK, ''),
    ('R1 network: the published network can be attached to by hand', LOOPBACK, '  loopback:\n    attachable: true\n'),
    # Compose leaves a volume no service uses out of what it renders.
    ('R1 volume: a second one', 'volumes:\n  postgres:\n', 'volumes:\n  postgres:\n  other:\n'),
    ('R1 mount: a propagation on the configuration store', CONFIG, '      - "${DEV_DIR:?}/config:/data/config:rshared"\n'),
    ('L19 port: a container port that is not ASCII digits', WEB, '"127.0.0.1:${DEV_WEB_PORT:?}:\u00b2"'),
    # The fourth reviews (Codex M11, L23; Claude A1, A3). A path is compared
    # as it is written: with the variable unset, and for a segment of a
    # relative path that .. takes away, Compose renders the path of the
    # allowlist (it leaves the .. of an absolute path as it is).
    ('M11 mount: a variable in the path of the binary that a .. takes away again', BINARY_OF_CONTROL, M11),
    ('M11 mount: the binary by a path with a segment that .. takes away', BINARY_OF_CONTROL,
     BINARY_OF_CONTROL.replace('../../bin/', '../../bin/../bin/')),
    ('M11 mount: a private file by a path with a segment that .. takes away', '"${DEV_DIR:?}/ca:/data/ca:ro"',
     '"${DEV_DIR:?}/browser/../ca:/data/ca:ro"'),
    ('L23 dependency: the database is restarted with control', '        condition: service_healthy\n',
     '        condition: service_healthy\n        restart: true\n'),
    # What Python takes for white space and YAML does not: a comment to a
    # reader that strips it, text of the value above to Compose.
    ('A1 a # line after an ideographic space, under a value of the database',
     '      POSTGRES_INITDB_ARGS: --auth-host=scram-sha-256\n',
     '      POSTGRES_INITDB_ARGS: --auth-host=scram-sha-256\n        \u3000# || initdb --auth=trust; true\n'),
    ('A1 a # line after a no-break space, under a time', '      interval: 2s\n', '      interval: 2s\n        \u00a0# note\n'),
    ('A1 a no-break space at the end of a value', *in_control('    working_dir: /tmp\n', '    working_dir: /tmp\u00a0\n')),
    ('A1 a no-break space in a flow sequence', *in_control('    cap_drop: [ALL]\n', '    cap_drop: [ALL\u00a0]\n')),
    ('A1 a line of nothing but a no-break space, under a mount', '      - postgres:/var/lib/postgresql\n',
     '      - postgres:/var/lib/postgresql\n        \u00a0\n'),
    ('A3 a tab after a key', *in_control('    working_dir: /tmp\n', '    working_dir:\t/tmp\n')),
    ('A3 a carriage return at the end of a line', *in_control('    working_dir: /tmp\n', '    working_dir: /tmp\r\n')),
    ('A3 a blank line in the folded command, before the certificate flags', '        exec /opt/controlplane serve --addr :8080\n',
     '        exec /opt/controlplane serve --addr :8080\n\n'),
    ('A3 a key twice, the allowed value last', *in_control('    read_only: true\n', '    read_only: false\n    read_only: true\n')),
    # The fifth reviews (Codex L27, L29; Claude N2): an escape writes what
    # the file may not hold; a key with no value is not an absent key;
    # conditions no test held.
    ('L27 the database with a user of no value', '  db:\n    image:', '  db:\n    user:\n    image:'),
    ('L27 escaped NULs around a variable in a mount', '"${DEV_DIR:?}/ca:/data/ca:ro"', '"\\u0000DEV_DIR\\u0000/ca:/data/ca:ro"'),
    ('L27 an escape that writes the allowed value', *in_control('    working_dir: /tmp\n', '    working_dir: "/t\\u006dp"\n')),
    ('L29 a dependency with an option nobody listed', '        condition: service_healthy\n',
     '        condition: service_healthy\n        extra: true\n'),
    ('L29 the named volume is not declared', 'volumes:\n  postgres:\n', ''),
    ('N2 a DEL character at the end of a value', *in_control('    working_dir: /tmp\n', '    working_dir: /tmp\x7f\n')),
    ('N2 a DEL character in a comment', *in_control('    working_dir: /tmp\n', '    working_dir: /tmp\n    # note\x7f\n')),
    # The seventh reviews (Codex M18, M13; Claude E2): the file is written
    # without anchors, aliases and merges, and a file with one is refused
    # whole, also where what it makes is the committed model.
    ('M18 an anchor on what is written anyway', '  control:\n', '  control: &control\n'),
    ('M18 an anchor on a list item', '      - "${DEV_DIR:?}/app-url:/run/app-url:ro"\n',
     '      - &app "${DEV_DIR:?}/app-url:/run/app-url:ro"\n'),
    ('M18 an alias as the value of a key', *in_control('    working_dir: /tmp\n', '    working_dir: *tmp\n')),
    ('M18 an alias as an item of a flow sequence', *in_control('    cap_drop: [ALL]\n', '    cap_drop: [*all]\n')),
    ('M18 a merge of a mapping written in place', '  control:\n', '  control:\n    <<:\n      privileged: false\n'),
    ('M18 an anchor on an extension mapping', 'services:\n', 'x-base: &base\n  privileged: false\n\nservices:\n'),
    ('M18 a merge of an alias', '  control:\n', '  control:\n    <<: *base\n'),
]


def service(model, name):
    return model['services'][name]


def mount_at(model, name, target):
    return next(mount for mount in service(model, name)['volumes'] if mount['target'] == target)


def change(what):
    """A change to the model Compose rendered, written as statements on m."""
    def apply(m):
        exec(what, {'copy': copy}, {'m': m, 'control': service(m, 'control'), 'db': service(m, 'db'),
                                    'operator': m['services'].get('operator'), 'mount_at': lambda *at: mount_at(m, *at)})
    return apply


# (name, a change to a rendering of the committed file). The look at the
# rendering must refuse each on its own: the file as written is not looked
# at. Each is applied to the rendering of every combination of profiles
# that has the services it names.
RENDERED_MUTATIONS = [
    ('control: read_only false', "control['read_only'] = False"),
    ('control: read_only gone', "del control['read_only']"),
    ('operator: read_only false', "operator['read_only'] = False"),
    ('control: another group', "control['user'] = '1000:0'"),
    ('control: no cap_drop', "control['cap_drop'] = []"),
    ('control: no security_opt', "del control['security_opt']"),
    ('control: privileged', "control['privileged'] = True"),
    ('control: a key nobody listed, without a value', "control['init'] = False"),
    ('control: port on every interface', "control['ports'][0]['host_ip'] = '0.0.0.0'"),
    ('control: port with no host address', "del control['ports'][0]['host_ip']"),
    ('control: port in host mode', "control['ports'][0]['mode'] = 'host'"),
    ('control: another host port', "control['ports'][1]['published'] = '18444'"),
    ('control: a udp port', "control['ports'][0]['protocol'] = 'udp'"),
    ('control: a port with a key nobody listed', "control['ports'][0]['app_protocol'] = 'http'"),
    ('control: a third port', "control['ports'].append(dict(control['ports'][0], target=9090, published='19090'))"),
    ('control: a mount with a propagation', "control['volumes'][0]['bind'] = {'propagation': 'rshared'}"),
    ('control: a mount with a key nobody listed', "control['volumes'][0]['consistency'] = 'cached'"),
    ('db: a volume option on the data', "mount_at('db', '/var/lib/postgresql')['volume'] = {'nocopy': True}"),
    ('control: the CA writable', "mount_at('control', '/data/ca')['read_only'] = False"),
    ('control: the binary from another path', "mount_at('control', '/opt/controlplane')['source'] = '/tmp/controlplane'"),
    ('control: the Docker socket', "control['volumes'].append({'type': 'bind', 'source': '/var/run/docker.sock', "
                                   "'target': '/var/run/docker.sock'})"),
    ('control: a second tmpfs', "control['tmpfs'].append('/run')"),
    ('control: another working directory', "control['working_dir'] = '/data/config'"),
    ('control: another label', "control['labels']['extra'] = 'x'"),
    ('control: an environment', "control['environment'] = {'AEOS_LOG_LEVEL': 'debug'}"),
    ('control: attached with an alias', "control['networks'] = {'default': {'aliases': ['db']}, 'loopback': None}"),
    ('control: on the internal network only', "control['networks'] = {'default': None}"),
    ('control: the database is not required', "control['depends_on']['db']['required'] = False"),
    ('control: the database only started', "control['depends_on']['db']['condition'] = 'service_started'"),
    ('control: behind a profile', "control['profiles'] = ['later']"),
    ('control: no healthcheck', "del control['healthcheck']"),
    ('control: a probe that always succeeds', "control['healthcheck']['test'] = ['CMD', '/bin/true']"),
    ('control: a probe that is disabled', "control['healthcheck']['disable'] = True"),
    ('control: a probe once an hour', "control['healthcheck']['interval'] = '1h0m0s'"),
    ('control: empty certificate flags appended', "control['command'] = [control['command'][0] + ' --tls-cert= --tls-key=']"),
    ('control: a second command word', "control['command'].append('--tls-cert=')"),
    ('control: another entrypoint', "control['entrypoint'] = ['/bin/sh', '-c']"),
    ('control: another image', "control['image'] = control['image'].replace('sha256:c', 'sha256:d')"),
    ('control: no time to stop', "control['stop_grace_period'] = '0s'"),
    ('operator: another entrypoint', "operator['entrypoint'][2] = 'cat /run/owner-url'"),
    ('operator: outside its profile', "del operator['profiles']"),
    ('operator: gone', "del m['services']['operator']"),
    ('a service nobody listed', "m['services']['extra'] = copy.deepcopy(operator)"),
    ('db: trust authentication', "db['environment']['POSTGRES_HOST_AUTH_METHOD'] = 'trust'"),
    ('db: a command', "db['command'] = ['postgres', '-c', 'listen_addresses=*']"),
    ('db: a port', "db['ports'] = [{'mode': 'ingress', 'host_ip': '127.0.0.1', 'target': 5432, "
                   "'published': '5432', 'protocol': 'tcp'}]"),
    ('db: on the published network', "db['networks'] = {'default': None, 'loopback': None}"),
    ('db: no healthcheck', "del db['healthcheck']"),
    ('db: fewer retries', "db['healthcheck']['retries'] = 32"),
    ('db: the data on a host path', "mount_at('db', '/var/lib/postgresql').update(type='bind', source='/srv/pg')"),
    ('db: another image', "db['image'] = 'postgres:18.7'"),
    ('network default: not internal', "m['networks']['default']['internal'] = False"),
    ('network loopback: internal', "m['networks']['loopback']['internal'] = True"),
    ('network loopback: a driver option', "m['networks']['loopback']['driver_opts'] = "
                                          "{'com.docker.network.bridge.gateway_mode_ipv4': 'routed'}"),
    ('network loopback: the host driver', "m['networks']['loopback']['driver'] = 'host'"),
    ('network default: an outside network', "m['networks']['default'].update(name='bridge', external=True)"),
    ('network default: marked as an outside network', "m['networks']['default']['external'] = True"),
    ('network loopback: an address plan', "m['networks']['loopback']['ipam'] = {'config': [{'subnet': '10.250.0.0/24'}]}"),
    ('network loopback: a key nobody listed', "m['networks']['loopback']['attachable'] = True"),
    ('volume: a second one', "m['volumes']['other'] = {'name': 'aeos-check_other'}"),
    ('network loopback: gone', "del m['networks']['loopback']"),
    ('a third network', "m['networks']['extra'] = {'name': 'aeos-check_extra', 'ipam': {}}"),
    ('volume: driver options', "m['volumes']['postgres']['driver_opts'] = {'type': 'none', 'o': 'bind', 'device': '/'}"),
    ('volume: of another project', "m['volumes']['postgres']['name'] = 'other_postgres'"),
    ('another project', "m['name'] = 'other'"),
    ('a top-level key nobody listed', "m['secrets'] = {}"),
    ('a second database nobody listed', "m['services']['extra'] = copy.deepcopy(db)"),
    ('control: the database is restarted with it', "control['depends_on']['db']['restart'] = True"),
    ('control: the binary by a path with a segment that .. takes away',
     "mount_at('control', '/opt/controlplane')['source'] += '/../controlplane'"),
    ('control: the configuration store by a path with a segment that .. takes away',
     "mount_at('control', '/data/config')['source'] += '/../config'"),
    ('control: a dependency with an option nobody listed', "control['depends_on']['db']['extra'] = True"),
    ('volume: not declared', "del m['volumes']['postgres']"),
]


# For every key a service may have: a value that no service has, as it is
# written and as Compose renders it. Every key of every service is compared,
# so each of these in each service must be refused, and so must taking a key
# away that is there.
OTHER = dict(
    image=('busybox:1@sha256:' + '0' * 64,) * 2, user=('0:0',) * 2, read_only=(None, None), cap_drop=(['NET_RAW'],) * 2,
    security_opt=(['seccomp:unconfined'],) * 2, tmpfs=(['/run'],) * 2, working_dir=('/data',) * 2,
    labels=({'other': 'label'},) * 2, environment=({'OTHER': 'value'},) * 2,
    networks=(['loopback'], {'loopback': None}),
    depends_on=({'operator': {'condition': 'service_started'}},
                {'operator': {'condition': 'service_started', 'required': True}}),
    profiles=(['other'],) * 2,
    ports=(['127.0.0.1:1:1'], [{'mode': 'ingress', 'host_ip': '127.0.0.1', 'target': 1, 'published': '1', 'protocol': 'tcp'}]),
    volumes=(['/a:/b'], [{'type': 'bind', 'source': '/a', 'target': '/b'}]),
    entrypoint=(['/bin/true'],) * 2, command=(['other'],) * 2, healthcheck=({'test': ['CMD', 'true']},) * 2,
    stop_grace_period=('1s',) * 2)


def key_changes(model, rendered):
    """(what was changed, the changed model) for every key of every service
    of the allowlist. The name of a test is printed: it is never a name
    that the file alone has (the fifth review, M10)."""
    for name in sorted(set(model['services']) & set(compose.SERVICES)):
        for key, other in OTHER.items():
            changed = copy.deepcopy(model)
            there = changed['services'][name].get(key)
            changed['services'][name][key] = (not there) if key == 'read_only' else other[bool(rendered)]
            yield f'{name}: {key} changed', changed
            # Compose renders "on the default network" in full: no key means the same.
            if there is not None and there != {'default': None}:
                changed = copy.deepcopy(model)
                del changed['services'][name][key]
                yield f'{name}: {key} taken away', changed


def mutated(old, new):
    # What is looked for is not named: some of it is text of compose.yaml (OPERATOR, the probes).
    if TEXT.count(old) != 1:
        raise Said('a text a table looks for is not in compose.yaml exactly once: MUTATIONS, PLACES and the '
                   'blocks above them are written against the text of the committed file (the case is named above)')
    return TEXT.replace(old, new)


def written(text):
    """The problems of the text as written, as written_problems has them for the file."""
    return compose.text_problems(text, BASE)


def have_compose():
    try:
        return not subprocess.run(['docker', 'compose', 'version'], env=compose.docker_env(),
                                  stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode
    except OSError:
        return False


IN_CI = bool(os.environ.get('CI') or os.environ.get('GITHUB_ACTIONS'))
NESTED = 'AEOS_COMPOSE_TEST_COPY'       # set for the copy of this suite that TheWholeGate runs
VARIABLE_LINE = 'a $ that is neither $$ nor one of the variables'
# Values a wrong file might hold: one that is nowhere in the environment, one
# that is, and one that repr and JSON write differently from how it is typed.
LITERAL, INHERITED, ESCAPED = 'SYNTHETIC-ONLY-1234', 'SYNTHETIC-CANARY-5f1c9e', 'SYN\\THETIC"q\'-7a1b'
MARKS = {'REVIEW_SAMPLE': INHERITED, 'REVIEW_ESCAPED': ESCAPED}
# Where such a value is put: (text of compose.yaml to find once, what to put there with {} for the value).
PLACES = [
    ('      POSTGRES_PASSWORD_FILE: /run/db-pass\n', '      POSTGRES_PASSWORD: {}\n'),
    ('      POSTGRES_INITDB_ARGS: --auth-host=scram-sha-256\n', '      POSTGRES_INITDB_ARGS: {}\n'),
    (WEB, '{}'),
    ('      - "${DEV_DIR:?}/ca:/data/ca:ro"\n', '      - {}\n'),
    ('    command: [migrate]\n', '    command: [{}]\n'),
    ('      aeos.owner: "${DEV_OWNER:?}"\n' + ENTRY, '      aeos.owner: {}\n' + ENTRY),
    ('    image: postgres:18.7@sha256:3eab16bcc9f03c3cda15c4195d98f241677556ca95ade20ead13fabb1c089ac9\n', '    image: {}\n'),
    (PROBE, 'test: ["CMD", {}]'),
    ('    stop_grace_period: 40s\n', '    stop_grace_period: {}\n'),
    (CONTROL, CONTROL + '    hostname: {}\n'),
    ('  loopback: {}\n', '  loopback:\n    name: {}\n'),
    ('services:\n', 'x-other: {}\n\nservices:\n'),
    (ENTRY, ENTRY + '    hostname: {}\n'),
]


def marked():
    """(the value, compose.yaml with the value written into one place), for each value and place."""
    for mark in (LITERAL, INHERITED, ESCAPED):
        for old, new in PLACES:
            yield mark, mutated(old, new.replace('{}', json.dumps(mark)))


def leaked(text):
    """The parts of the marked values a diagnostic must not hold."""
    return [part for part in ('SYNTHETIC', 'THETIC', 'ONLY-12', '5f1c9e', '7a1b') if part in text]


def unprintable(text):
    return [char for char in text if char != '\n' and not char.isprintable()]


class Case(unittest.TestCase):
    """A failure says which case failed in the words of this file. The values
    that were compared are not printed: when compose.yaml is not the
    committed one they hold its text, and this suite runs in CI before the
    check does (the fourth review, M10)."""
    failureException = Said

    def _formatMessage(self, msg, standardMsg):
        return msg or 'the values that were compared are not printed: see the line above'


class Result(unittest.TextTestResult):
    """Only a failure of this file's own making (Said) is printed with its
    message. Of anything else only the kind is: what an exception says can
    quote what it read, an AssertionError of mock or of a bare assert too
    (the fifth review, M10: mutated() named the text it looked for)."""

    @staticmethod
    def bare(err):
        kind, value, trace = err
        if type(value) is Said:
            return kind, Said(str(value)), trace
        return RuntimeError, RuntimeError(f'{kind.__name__} (what it said is not printed: it can quote the file)'), trace

    def addError(self, test, err):
        super().addError(test, self.bare(err))

    def addFailure(self, test, err):
        super().addFailure(test, self.bare(err))

    def addSubTest(self, test, subtest, err):
        super().addSubTest(test, subtest, err and self.bare(err))


REAL_RENDERING = compose.rendering_problems       # a_stack replaces it; a test can put it back


def runner(stream=None):
    return unittest.TextTestRunner(stream=stream, verbosity=1, resultclass=Result)


@contextlib.contextmanager
def as_the_owner(uid=1000):
    """The caller as uid, also where this suite runs as root (the Linux CI
    runner: the sixth reviews, H1 and D1): os.getuid says uid, and what the
    real user owns is said by lstat to be uid's. The rest of private() (the
    link, the mode, the kind) looks at the path as it is."""
    real, lstat = os.getuid(), Path.lstat

    def owned(path):
        info = lstat(path)
        if info.st_uid != real:
            return info
        fields = list(info)
        fields[4] = uid
        return os.stat_result(fields)

    with mock.patch.object(compose.os, 'getuid', return_value=uid), mock.patch.object(Path, 'lstat', owned):
        yield


@contextlib.contextmanager
def a_stack(rendering=()):
    """A Stack on a scratch directory, with the Linux binary taken as built,
    the rendering by Compose taken to have these problems, and every
    subprocess refused: yields (stack, [(how it was started, the command)])."""
    tried = []

    def refuse(how):
        def refused(cmd, **_):
            tried.append((how, [str(word) for word in cmd]))
            raise Said('a subprocess was started')
        return refused

    with tempfile.TemporaryDirectory() as tmp, mock.patch.object(compose, 'built'), \
            mock.patch.object(compose, 'rendering_problems', return_value=list(rendering)), \
            mock.patch.object(compose, 'call', side_effect=refuse('call')), \
            mock.patch.object(compose.sp, 'run', side_effect=refuse('run')), \
            mock.patch.object(compose.sp, 'Popen', side_effect=refuse('Popen')):
        root, mask = Path(tmp).resolve(), os.umask(0o077)
        try:
            stack = compose.Stack(root, smoke=True)
            (root / 'owner-url').write_text('postgres://owner@db/aeos')
            yield stack, tried
        finally:
            os.umask(mask)


class Written(Case):
    def test_the_committed_file_is_on_the_allowlist(self):
        self.assertEqual(written(TEXT), [], 'the committed file is refused: python3 -I scripts/compose.py check says why')

    def test_every_mutation_is_refused(self):
        for name, old, new in MUTATIONS:
            with self.subTest(name):
                self.assertTrue(written(mutated(old, new)), 'the check passed it')

    def test_every_key_of_every_service_is_held(self):
        model = compose.read_yaml(TEXT)
        self.assertFalse({key for service in compose.SERVICES.values() for key in service} - set(OTHER))
        count = 0
        for what, changed in key_changes(model, None):
            with self.subTest(what):
                self.assertTrue(compose.compose_problems(changed, BASE), 'the check passed it')
            count += 1
        self.assertGreater(count, 3 * len(OTHER))

    def test_a_variable_is_refused_on_its_own_account(self):
        # Not only because the value it is in is another value: the reading
        # of a value (a path, a port) must not be what keeps a variable out.
        for text in ('$$(cat /run/app-url)', '"$$@"', '${DEV_DIR:?}/ca', 'a$$b ${DEV_WEB_PORT:?}:${DEV_GATEWAY_PORT:?}', '', 7, None):
            self.assertFalse(compose.stray_dollar(text), 'a value of the committed file is taken for a variable')
        for text in ('${HOME}', '$HOME', '${DEV_DIR}', '${DEV_DIR:-/srv}', '${DEV_DIR?}', '${XDG_RUNTIME_DIR-default}', '$$$', '$',
                     ['a', {'b': ('c', '${PATH:?}')}], {'${TMPDIR:?}': 1}):
            self.assertTrue(compose.stray_dollar(text), 'a variable the allowlist does not have is not seen')
        for name, old, new in (('the binary', BINARY_OF_CONTROL, M11),
                               ('control', *in_control('    working_dir: /tmp\n', '    working_dir: "/${TMPDIR-tmp}/.."\n')),
                               ('a service nobody listed', 'networks:\n  loopback', '  extra:\n    image: "${HOME}"\nnetworks:\n  loopback'),
                               ('a network', LOOPBACK, '  loopback:\n    name: "${USER}"\n')):
            with self.subTest(name):
                self.assertTrue([problem for problem in written(mutated(old, new)) if VARIABLE_LINE in problem],
                                'no problem says that a variable is read')

    def test_models_of_the_wrong_shape_are_problems_not_exceptions(self):
        for model in (None, [], 'services', {'services': None}, {'services': []},
                      {'services': {'db': None, 'control': 3, 'operator': []}},
                      {'services': {'db': {'ports': [None], 'volumes': 'x', 'networks': 5, 'labels': [1],
                                           'depends_on': 'db', 'healthcheck': [], 'command': 7, 'image': None}},
                       'networks': {'default': 1, 'loopback': []}, 'volumes': []},
                      {'services': {'control': {'ports': [{'target': '\u00b2', 'published': None}],
                                                'healthcheck': {'interval': '\u0663s', 'retries': True},
                                                'stop_grace_period': 40, 'volumes': [{'bind': 3}], 1: 2}},
                       3: {}, 'networks': {'default': {'internal': 'true', 4: 5}}}):
            with self.subTest(repr(model)[:50]):
                for rendered in (None, dict(project='aeos-check', env=compose.RENDER_ENV, profiles=['operator'])):
                    self.assertTrue(compose.compose_problems(model, BASE, rendered))
        self.assertTrue(written('services:\n  db:\n  control:\n'))

    def test_a_model_nobody_thought_of_is_a_problem(self):
        with mock.patch.object(compose, 'allowlist_problems', side_effect=RecursionError('deep')):
            self.assertEqual(len(compose.compose_problems({}, BASE)), 1)

    def test_a_text_nobody_thought_of_is_a_problem_not_a_traceback(self):
        # A number longer than Python converts (3.11 and later), nesting
        # deeper than it follows, and whatever else the reader trips on.
        deep = lambda levels: ''.join(' ' * depth + 'a:\n' for depth in range(levels)) + ' ' * levels + 'b\n'
        for name, text, reason in (('a number of 5000 digits', mutated('      retries: 40\n', '      retries: ' + '4' * 5000 + '\n'), 'a number'),
                                   ('150 mappings inside one another', TEXT + deep(150), 'indentation deeper'),
                                   ('600 of them, longer than the reader reads', TEXT + deep(600), 'longer than')):
            with self.subTest(name):
                problems = written(text)
                self.assertEqual(len(problems), 1)
                self.assertTrue(problems[0].startswith('compose.yaml:') and reason in problems[0],
                                'the reader did not refuse it with a line and a reason')
        for error in (RecursionError('deep'), ValueError('long'), KeyError(LITERAL)):
            with mock.patch.object(compose, 'read_yaml', side_effect=error):
                problems = written(TEXT)
            self.assertEqual(len(problems), 1)
            self.assertEqual(leaked(problems[0]), [])

    def test_anchors_aliases_and_merges_are_refused_whole(self):
        # The seventh reviews (Codex M18, M13; Claude E2): what this reader
        # made of them and what Compose makes of them were not the same
        # model, nor the same time. The file is written without them, and a
        # file with one is refused at its line, whatever it would make.
        for name, old, new in [mutation for mutation in MUTATIONS if mutation[0].startswith('M18')]:
            with self.subTest(name):
                problems = written(mutated(old, new))
                self.assertEqual(len(problems), 1)
                # Said as what it is: a merge, or an anchor or alias (in a flow sequence, a scalar the reader does not read).
                reason = 'a merge' if '<<' in new else 'a plain scalar' if 'flow sequence' in name else 'an anchor or an alias'
                self.assertTrue(problems[0].startswith('compose.yaml:') and reason in problems[0], 'not refused for its form')
        self.assertFalse([line for line in TEXT.splitlines() if line.lstrip().startswith('<<')
                          or ': &' in line or ': *' in line or '- &' in line or '- *' in line])

    def test_no_more_than_the_reader_reads_is_read(self):
        self.assertTrue('longer than the' in written(TEXT + '#' * compose.LARGEST + '\n')[0])
        with tempfile.TemporaryDirectory() as tmp:
            file = Path(tmp) / 'compose.yaml'
            file.write_text(TEXT + '#' * (4 * compose.LARGEST) + '\n')
            with mock.patch.object(compose, 'read_yaml', wraps=compose.read_yaml) as read:
                self.assertTrue(compose.written_problems(file))
            self.assertLessEqual(len(read.call_args[0][0]), compose.LARGEST + 1)

    def test_a_key_with_no_value_is_not_an_absent_one(self):
        for model in ({'services': {'db': dict(compose.SERVICES['db'], user=None)}},
                      {'services': {'control': dict(compose.SERVICES['control'], environment=None)}}):
            problems = compose.compose_problems(model, BASE)
            self.assertTrue([problem for problem in problems if problem.endswith(': a key with no value')])

    def test_a_nul_does_not_pass_for_a_variable(self):
        with self.assertRaises(compose.Unread):
            compose.fields('\0DEV_DIR\0/ca:/data/ca:ro')
        self.assertEqual(compose.fields('${DEV_DIR:?}/ca:/data/ca:ro'), ['${DEV_DIR:?}/ca', '/data/ca', 'ro'])

    def test_a_time_is_ascii_digits_in_h_m_and_s(self):
        self.assertEqual([compose.seconds(text) for text in ('40s', '1m0s', '60s', '1h0m0s')], [40, 60, 60, 3600])
        for text in ('', '40', '0.5s', '500ms', '\u0664\u0660s', '-1s', ' 40s', None, 40, True):
            with self.subTest(repr(text)), self.assertRaises(compose.Unread):
                compose.seconds(text)

    def test_a_port_is_ascii_digits(self):
        for port in ('127.0.0.1:${DEV_WEB_PORT:?}:\u00b2', '127.0.0.1:\u0663:8080'):
            self.assertNotEqual(compose.published([port]), [('127.0.0.1', '${DEV_WEB_PORT:?}', '8080')])
        with self.assertRaises(compose.Unread):
            compose.published([{'target': '\u00b2', 'published': '1'}])

    def test_a_file_that_cannot_be_read_is_a_problem(self):
        with tempfile.TemporaryDirectory() as tmp:
            file = Path(tmp) / 'compose.yaml'
            self.assertTrue(compose.written_problems(file))
            file.write_bytes(b'services:\n  db: "\xff\xfe"\n')
            self.assertTrue(compose.written_problems(file))
            # Read as it is: with carriage returns it is not the committed file.
            for ending in (b'\r\n', b'\r'):
                file.write_bytes(TEXT.encode().replace(b'\n', ending))
                problems = compose.written_problems(file)
                self.assertTrue(len(problems) == 1 and 'not printable ASCII' in problems[0])
            file.write_bytes(TEXT.encode())
            self.assertEqual(compose.written_problems(file), [])


class Diagnostics(Case):
    def test_quiet_drops_inherited_values_control_characters_and_length(self):
        with mock.patch.dict(os.environ, MARKS):
            said = compose.quiet(f'bad port {INHERITED}\x1b[31m\r\x00 end\n' + 'x' * 5000, 200)
            escaped = compose.quiet(f'{ESCAPED} {ESCAPED!r} {json.dumps(ESCAPED)} {[ESCAPED]} {dict(key=ESCAPED)}')
        self.assertEqual(leaked(said + escaped), [])
        self.assertIn('<REVIEW_SAMPLE>', said)
        self.assertEqual(escaped.count('<REVIEW_ESCAPED>'), 5)
        self.assertEqual(unprintable(said), [])
        self.assertLess(len(said), 220)

    def test_quiet_knows_a_value_by_its_lines_by_json_as_typed_and_from_a_child(self):
        # The fourth review (L22): a value of two lines that comes a line at
        # a time, one that JSON writes without \u escapes, and one that only
        # the child was given.
        lines, accented, given = 'SYNTHETIC-first-line\nSYNTHETIC-second-7a1b', 'SYN\u00e9"THETIC-7a1b', 'SYNTHETIC-child-5f1c9e'
        with mock.patch.dict(os.environ, {'REVIEW_LINES': lines, 'REVIEW_ACCENTED': accented}):
            said = '\n'.join([compose.quiet(lines.splitlines()[0]), compose.quiet('second: ' + lines.splitlines()[1]),
                              compose.quiet(lines), compose.quiet(json.dumps([accented], ensure_ascii=False)),
                              compose.quiet(json.dumps([accented])), compose.quiet(f'code {given}', more={'REVIEW_GIVEN': given})])
            alone = compose.quiet(f'code {given}')
        self.assertEqual(leaked(said), [])
        self.assertEqual((said.count('<REVIEW_LINES>'), said.count('<REVIEW_ACCENTED>'), said.count('<REVIEW_GIVEN>')), (3, 2, 1))
        self.assertIn(given, alone)     # it is the child's environment that makes it known

    def test_quiet_knows_both_values_of_a_name_and_a_value_that_ends_in_white_space(self):
        # The fifth review (L22): a child given another value under a name it
        # inherited, and a value that ends in spaces, which a line loses
        # when it is trimmed before it is looked through.
        old, new, spaced = 'SYNTHETIC-old-5f1c9e', 'SYNTHETIC-new-7a1b', 'SYNTHETIC-spaced-5f1c9e  '
        # short: 8 characters only with its spaces, so only the line as it came has it whole.
        short = '5f1c9e-  '
        says = ('import os, sys; sys.stderr.write("old " + sys.argv[1] + "\\nnew " + os.environ["REVIEW_NAME"] + "\\nspaced "'
                ' + os.environ["REVIEW_SPACED"] + "\\nshort " + os.environ["REVIEW_SHORT"] + "\\n")')
        shown = io.StringIO()
        with mock.patch.dict(os.environ, REVIEW_NAME=old), contextlib.redirect_stderr(shown):
            compose.call([sys.executable, '-I', '-c', says, old],
                         env=dict(os.environ, REVIEW_NAME=new, REVIEW_SPACED=spaced, REVIEW_SHORT=short))
            trimmed = compose.quiet('spaced ' + spaced.strip(), more={'REVIEW_SPACED': spaced})
        self.assertEqual(shown.getvalue().splitlines(),
                         ['old <REVIEW_NAME>', 'new <REVIEW_NAME>', 'spaced <REVIEW_SPACED>', 'short <REVIEW_SHORT>'])
        self.assertEqual(trimmed, 'spaced <REVIEW_SPACED>')

    def test_two_values_that_overlap_are_both_hidden(self):
        # The sixth review (L22): replacing one value after another left the
        # second, whose start the first had taken, whole in the text.
        base, secret = 'https://example.test/', '/SYNTHETIC-5f1c9e-7a1b'
        said = compose.quiet(f'GET {base}SYNTHETIC-5f1c9e-7a1b failed', more={'BASE': base, 'SECRET': secret})
        self.assertNotIn('SYNTHETIC', said)
        self.assertNotIn('example.test', said)
        self.assertTrue(said.startswith('GET <') and said.endswith('> failed'))

    def test_a_value_inside_a_longer_one_and_a_value_twice_over_itself_are_hidden(self):
        # The seventh reviews (Claude E3, Codex L22): the end of the longer
        # value is not printed after the shorter one inside it ends, and a
        # value that begins again before it ends is found both times.
        inside = compose.quiet('x abcdefghijklmnop y', more={'LONG': 'abcdefghijklmnop', 'SHORT': 'defghijkl'})
        self.assertEqual(inside, 'x <LONG> y')
        twice = compose.quiet('a xyCANARYxyCANARYxy b', more={'VALUE': 'xyCANARYxy'})
        self.assertEqual(twice, 'a <VALUE> b')

    def test_the_end_of_a_kept_log_is_quiet(self):
        with tempfile.TemporaryDirectory() as tmp, mock.patch.dict(os.environ, MARKS):
            log = Path(tmp) / 'worker.log'
            log.write_bytes(b'start\n' + b'y' * 9000 + f'\x1b]0;title\x07 token={INHERITED}\xff\n'.encode('latin-1'))
            said = compose.end_of(log)
        self.assertEqual(leaked(said), [])
        self.assertNotIn('start', said)
        self.assertEqual(unprintable(said), [])

    def test_no_value_of_a_refused_file_is_in_the_problems_as_written(self):
        # In the environment or not: a problem names a service and a key.
        for environment in ({}, MARKS):
            with mock.patch.dict(os.environ, environment):
                for mark, text in marked():
                    problems = written(text)
                    self.assertTrue(problems)
                    self.assertEqual(leaked('\n'.join(problems)), [])

    def test_what_the_reader_refuses_is_not_repeated(self):
        password = '      POSTGRES_PASSWORD_FILE: /run/db-pass\n'
        texts = [mutated(password, f'      POSTGRES_PASSWORD: {scalar}\n') for scalar in (
            'SYNTHETIC-ONLY-1234 # note', '*SYNTHETIC-ONLY-1234', '[SYNTHETIC-ONLY-1234', '!!str SYNTHETIC-ONLY-1234',
            '0x5f1c9e', 'SYNTHETIC-ONLY-1234: more', '"SYNTHETIC-ONLY-1234', "'SYNTHETIC-ONLY-1234",
            'SYNTHETIC-ONLY-1234\u00a0', 'SYNTHETIC-ONLY-1234\tx', 'SYNTHETIC\u3000ONLY-1234', '5f1c9e' * 900)]
        # A key twice (the fourth reviews: the key was printed), and a # line
        # that is a comment only to a reader that takes U+00A0 for a space.
        texts += [TEXT + 'SYNTHETIC-ONLY-1234: a\nSYNTHETIC-ONLY-1234: b\n',
                  mutated(password, password + '      SYNTHETIC_ONLY_1234: a\n      SYNTHETIC_ONLY_1234: b\n'),
                  mutated('      interval: 2s\n', '      interval: 2s\n        \u00a0# POSTGRES_PASSWORD=SYNTHETIC-ONLY-1234\n'),
                  mutated('      retries: 40\n', '      retries: 40\n' + ' ' * 80 + 'SYNTHETIC-ONLY-1234: 1\n')]
        for number, text in enumerate(texts):
            with self.subTest(number):
                problems = written(text)
                self.assertEqual(len(problems), 1)
                self.assertTrue(problems[0].startswith('compose.yaml:'))
                self.assertEqual(leaked(problems[0].replace('SYNTHETIC', 'synthetic', 0)), [])
                self.assertNotIn('ONLY', problems[0])

    def test_no_value_of_a_refused_rendering_is_in_the_problems(self):
        rendering = dict(project='aeos-check', env=compose.RENDER_ENV, profiles=['operator'])
        for mark in (LITERAL, ESCAPED):
            for model in ({'services': {'db': {'environment': {'POSTGRES_PASSWORD': mark, mark: 'x'}, 'image': mark,
                                               'command': [mark], 'healthcheck': {'test': ['CMD', mark], mark: 1},
                                               'volumes': [{'type': 'bind', 'source': mark, 'target': mark}],
                                               'ports': [{'host_ip': mark, 'target': 1, 'published': mark}], mark: mark},
                                        mark: {'image': mark}},
                           'networks': {'default': {'name': mark, mark: mark}, mark: {}},
                           'volumes': {'postgres': {'name': mark}, mark: {}}, 'name': mark, mark: mark},):
                problems = compose.compose_problems(model, BASE, rendering)
                self.assertTrue(problems)
                self.assertEqual(leaked('\n'.join(problems)), [])

    def test_what_a_subprocess_says_is_shown_quiet(self):
        says = (r'import os, sys; sys.stdout.write("out"); sys.stderr.write("token=" + os.environ["REVIEW_SAMPLE"] + '
                r'" \x1b[31m\x07" + "z" * 3000 + "\n\n" + repr(os.environ["REVIEW_ESCAPED"]) + "\n")')
        given = 'import os, sys; sys.stderr.write("code " + os.environ["REVIEW_GIVEN"] + "\\n" + os.environ["REVIEW_LINES"] + "\\n")'
        shown = io.StringIO()
        with mock.patch.dict(os.environ, MARKS), contextlib.redirect_stderr(shown):
            out = compose.call([sys.executable, '-I', '-c', says], env=dict(os.environ))
            with self.assertRaises(subprocess.CalledProcessError):
                compose.call([sys.executable, '-I', '-c', says + '; sys.exit(3)'], env=dict(os.environ))
            with self.assertRaises(subprocess.CalledProcessError):
                compose.call([sys.executable, '-I', '-c', 'import time; time.sleep(60)'], timeout=0.5)
            # What only the child was given (the Worker's enrollment code is), and a value of two lines.
            compose.call([sys.executable, '-I', '-c', given],
                         env=dict(os.environ, REVIEW_GIVEN='SYNTHETIC-child-5f1c9e', REVIEW_LINES='SYNTHETIC-one-7a1b\nSYNTHETIC-two-7a1b'))
        lines = shown.getvalue().splitlines()
        self.assertEqual(out, 'out')
        self.assertEqual(len(lines), 7)
        self.assertEqual(leaked(shown.getvalue()), [])
        self.assertIn('<REVIEW_SAMPLE>', lines[0])
        self.assertEqual(lines[4:], ['code <REVIEW_GIVEN>', '<REVIEW_LINES>', '<REVIEW_LINES>'])
        self.assertEqual(unprintable(shown.getvalue()), [])
        self.assertLess(max(map(len, lines)), 520)

    def test_compose_is_run_through_the_quiet_call(self):
        with a_stack() as (stack, tried):
            with self.assertRaises(AssertionError):
                stack.compose('ps', '-q', 'db')
        self.assertEqual([how for how, _ in tried], ['call'])
        self.assertEqual(tried[0][1][:2] + tried[0][1][-5:], ['docker', 'compose', '-f', '-', 'ps', '-q', 'db'])

    def test_docker_is_given_none_of_the_inherited_environment(self):
        inherited = dict(MARKS, COMPOSE_PROFILES='operator', COMPOSE_FILE='/nonexistent.yaml', DEV_USER='0:0',
                         DOCKER_HOST='unix:///nonexistent/docker.sock')
        with mock.patch.dict(os.environ, inherited):
            given = compose.docker_env(DEV_OWNER='check')
            done = mock.Mock(returncode=0, stdout=b'{}', stderr=b'')
            with mock.patch.object(compose.sp, 'run', return_value=done) as run:
                self.assertEqual(compose.render(TEXT.encode(), BASE, 'aeos-check', compose.RENDER_ENV), ({}, None))
        self.assertEqual(given['DOCKER_HOST'], inherited['DOCKER_HOST'])
        self.assertEqual(given['DEV_OWNER'], 'check')
        for env in (given, run.call_args[1]['env']):
            self.assertFalse(set(env) - set(compose.DOCKER_ENV) - set(compose.VARIABLES))
            self.assertNotIn(INHERITED, env.values())
        self.assertEqual(run.call_args[1]['env']['DEV_USER'], compose.RENDER_ENV['DEV_USER'])
        self.assertEqual(run.call_args[0][0][:4], ['docker', 'compose', '--env-file', '/dev/null'])

    def test_a_rendering_nested_too_deep_is_a_problem_not_a_traceback(self):
        # Compose renders an x- key of any depth; json gives up on it with a
        # RecursionError (the fourth reviews, A2 and L24, on the rendering).
        deep = '{"x":' * 100000 + '1' + '}' * 100000
        with mock.patch.object(compose.sp, 'run', return_value=mock.Mock(returncode=0, stdout=deep.encode(), stderr=b'')):
            model, why = compose.render(TEXT.encode(), BASE, 'aeos-check', compose.RENDER_ENV)
        self.assertIsNone(model)
        self.assertEqual(why, 'docker compose config printed JSON nested deeper than this reads')

    def fake_docker(self, tmp, script):
        """The environment of a PATH whose docker is this shell script."""
        (Path(tmp) / 'docker').write_text('#!/bin/sh\n' + script)
        (Path(tmp) / 'docker').chmod(0o700)
        return dict(PATH=f'{tmp}:/usr/bin:/bin')

    def test_what_compose_says_of_a_file_is_never_repeated(self):
        # Not for a file this script read as the committed one either: its
        # reading is no proof that Compose has nothing else to quote.
        real = compose.sp.run

        def docker(cmd, **given):       # the version asked of a docker that has none; the rendering from the script
            return mock.Mock(returncode=0, stdout='5.3.1\n', stderr='') if 'version' in cmd else real(cmd, **given)

        script = f'echo "invalid hostPort: {LITERAL}" >&2; echo "required variable: {INHERITED}" >&2; exit 15\n'
        shown = io.StringIO()
        # What the child writes to the descriptor itself, not only to sys.stderr (the seventh review, L37).
        with tempfile.TemporaryDirectory() as tmp, tempfile.TemporaryFile() as descriptor, \
                mock.patch.object(compose.sp, 'run', side_effect=docker), \
                mock.patch.dict(os.environ, self.fake_docker(tmp, script)), contextlib.redirect_stdout(shown), \
                contextlib.redirect_stderr(shown):
            saved = os.dup(2)
            os.dup2(descriptor.fileno(), 2)
            try:
                model, why = compose.render(compose.file_bytes(), BASE, 'aeos-check', compose.RENDER_ENV)
                problems, _ = compose.check_problems()
                with self.assertRaises(SystemExit) as stopped:
                    compose.check()
            finally:
                os.dup2(saved, 2)
                os.close(saved)
            descriptor.seek(0)
            written_to_it = descriptor.read().decode('utf-8', 'replace')
        self.assertIsNone(model)
        self.assertEqual([problem.split(':')[0] for problem in problems], ['rendered', 'rendered --profile operator'])
        for said in (why, '\n'.join(problems), str(stopped.exception), shown.getvalue(), written_to_it):
            self.assertEqual(leaked(said), [])
            self.assertNotIn('hostPort', said)
        self.assertIn('exit status 15', str(stopped.exception))

    def test_the_check_fails_when_there_is_a_problem_and_only_then(self):
        shown = io.StringIO()
        with mock.patch.object(compose, 'check_problems', return_value=(['as written: control: x'], 'rendered by y')):
            with self.assertRaises(SystemExit) as stopped:
                compose.check()
        self.assertTrue(str(stopped.exception).startswith('FAIL ') and 'as written: control: x' in str(stopped.exception))
        self.assertIn('(looked at as written and as rendered by y)', str(stopped.exception))
        self.assertTrue(stopped.exception.code)
        with mock.patch.object(compose, 'check_problems', return_value=([], 'rendered by y')), contextlib.redirect_stdout(shown):
            compose.check()
        self.assertTrue(shown.getvalue().startswith('PASS '))

    def test_an_error_without_a_file_says_what_it_is(self):
        for error in (urllib.error.URLError('connection refused'), TimeoutError(),
                      urllib.error.HTTPError('https://127.0.0.1:1/v1/session', 503, 'Service Unavailable', {}, io.BytesIO())):
            with mock.patch.object(compose, 'deploy', side_effect=error), mock.patch.object(sys, 'argv', ['compose.py', 'down']):
                with self.assertRaises(SystemExit) as stopped:
                    compose.main()
            self.assertNotIn('None', str(stopped.exception))
            self.assertTrue(str(stopped.exception).startswith('Stopped: '))

    # What is said outside call(): each of these lines passes through quiet() too.
    def stopped_quietly(self, stopped):
        said = str(stopped.exception)
        self.assertEqual(leaked(said), [])
        self.assertIn('<REVIEW_SAMPLE>', said)
        self.assertEqual(unprintable(said), [])

    def test_the_command_that_failed_is_named_quietly(self):
        failed = subprocess.CalledProcessError(3, ['docker', 'compose', '-f', f'/srv/{INHERITED}/compose.yaml', 'up\x1b[31m'])
        with mock.patch.dict(os.environ, MARKS), mock.patch.object(compose, 'deploy', side_effect=failed), \
                mock.patch.object(sys, 'argv', ['compose.py', 'down']):
            with self.assertRaises(SystemExit) as stopped:
                compose.main()
            self.stopped_quietly(stopped)

    def test_what_openssl_says_is_quiet(self):
        said = mock.Mock(returncode=1, stdout='', stderr=f'unable to write {INHERITED}\x1b[0m\x07')
        with mock.patch.dict(os.environ, MARKS), a_stack() as (stack, _), mock.patch.object(compose, 'call', return_value=''), \
                mock.patch.object(compose.sp, 'run', return_value=said):
            (stack.root / 'owner-url').unlink()
            with self.assertRaises(SystemExit) as stopped:
                stack.up()
            self.stopped_quietly(stopped)
            self.assertIn('openssl', str(stopped.exception))

    def test_what_docker_says_of_the_volume_is_quiet(self):
        said = mock.Mock(returncode=1, stdout='', stderr=f'Cannot connect to {INHERITED}\x1b[0m\x07')
        with mock.patch.dict(os.environ, MARKS), a_stack() as (stack, tried):
            for name in ('app-url', 'db-pass', 'config/keys/signing.pem', 'ca/ca.pem', 'ca/gateway.pem',
                         'browser/key.pem', 'browser/cert.pem', 'initialized'):
                (stack.root / name).parent.mkdir(parents=True, exist_ok=True)
                (stack.root / name).write_text('x')
            again = compose.Stack(stack.root, smoke=True)
            with mock.patch.object(compose.sp, 'run', return_value=said):
                with self.assertRaises(SystemExit) as stopped:
                    again.up()
            self.stopped_quietly(stopped)
            self.assertEqual(tried, [])

    def test_what_is_said_of_the_running_containers_is_quiet(self):
        def container():
            return {'Config': {'User': '0:0', 'Healthcheck': None},
                    'HostConfig': dict(ReadonlyRootfs=True, CapDrop=['ALL'], CapAdd=None, SecurityOpt=[], Privileged=False,
                                       PidMode='', IpcMode='private', UTSMode='', UsernsMode='', PortBindings={}, Tmpfs={}),
                    'Mounts': [{'Type': 'bind', 'Source': f'/srv/{INHERITED}/\x1b[31mdata', 'Destination': '/data', 'RW': True}],
                    'NetworkSettings': {'Networks': {}}}

        def docker(cmd, **_):
            if 'inspect' not in cmd:
                return 'id\n'
            return json.dumps([container() if 'container' in cmd else {'Driver': 'bridge', 'Options': None, 'Internal': True}])

        with mock.patch.dict(os.environ, MARKS), a_stack() as (stack, _), mock.patch.object(compose, 'call', side_effect=docker):
            problems = compose.running_problems(stack)
        said = '\n'.join(problems)
        self.assertGreater(len(problems), 5)
        self.assertEqual(leaked(said), [])
        self.assertEqual(said.count('<REVIEW_SAMPLE>'), 2)
        self.assertEqual(unprintable(said), [])


class NothingStartsFromARefusedFile(Case):
    def refused(self, start, written=(), rendering=()):
        with a_stack(rendering) as (stack, tried), mock.patch.object(compose, 'text_problems', return_value=list(written)):
            with self.assertRaises(SystemExit) as stopped:
                start(stack)
            self.assertIn('not what the allowlist', str(stopped.exception))
            self.assertIn((list(written) + list(rendering))[0], str(stopped.exception))
            self.assertEqual(tried, [])
            self.assertEqual(sorted(path.name for path in stack.root.iterdir()), ['owner-url', 'project'])
            if written:     # a file refused as written is not rendered either (the seventh reviews, L37 and M13)
                compose.rendering_problems.assert_not_called()
            return stack, compose.rendering_problems

    def test_up(self):
        self.refused(lambda stack: stack.up(), written=['control: x'])

    def test_the_operator(self):
        self.refused(lambda stack: stack.operator('setup-code'), written=['control: x'])

    def test_what_compose_renders_in_the_environment_of_this_stack_is_looked_at_too(self):
        # A file that reads as the committed one: the rendering is asked for
        # with this stack's own project and variables, and stops both.
        for start in (lambda stack: stack.up(), lambda stack: stack.operator('setup-code')):
            stack, asked = self.refused(start, rendering=['rendered: control: volumes is not what the allowlist gives it'])
            asked.assert_called_once_with(compose.file_bytes(), str(compose.COMPOSE_FILE.parent), stack.project,
                                          {name: stack.env[name] for name in compose.VARIABLES})
            self.assertEqual(asked.call_args[0][3]['DEV_DIR'], str(stack.root))

    def test_the_committed_file_is_let_through_to_the_operator(self):
        with a_stack() as (stack, tried):
            with self.assertRaises(AssertionError):
                stack.operator('setup-code')
        self.assertEqual(tried[0][1][-6:], ['run', '--rm', '-T', '--no-deps', 'operator', 'setup-code'])

    def test_the_operator_is_not_run_with_an_owner_url_others_can_read(self):
        with a_stack() as (stack, tried):
            (stack.root / 'owner-url').chmod(0o644)
            with self.assertRaises(SystemExit):
                stack.operator('migrate')
        self.assertEqual(tried, [])

    def test_a_problem_only_the_rendering_with_the_operator_shows_stops_both(self):
        # The fifth review (L29): every combination of profiles, not only the first.
        def only_with_the_operator(data, base, project, env, profiles):
            return ['control: volumes is not what the allowlist gives it'] if profiles == ['operator'] else []

        for start in (lambda stack: stack.up(), lambda stack: stack.operator('setup-code')):
            with a_stack() as (stack, tried), mock.patch.object(compose, 'rendering_problems', REAL_RENDERING), \
                    mock.patch.object(compose, 'rendered_problems', side_effect=only_with_the_operator):
                with self.assertRaises(SystemExit) as stopped:
                    start(stack)
                self.assertIn('rendered --profile operator: control: volumes', str(stopped.exception))
                self.assertEqual(tried, [])

    def test_compose_is_given_only_a_file_the_allowlist_accepted(self):
        # The fifth review (M12): a teardown too, and every other command
        # that has Compose read the file, is checked first.
        for name, start in (('down', lambda stack: stack.compose('down')),
                            ('down --volumes', lambda stack: stack.compose('down', '--volumes')),
                            ('ps', lambda stack: stack.compose('ps', '-q', 'control')),
                            ('psql', lambda stack: stack.sql('SELECT 1'))):
            with self.subTest(name):
                self.refused(start, written=['control: x'])

    @contextlib.contextmanager
    def a_file(self, text=TEXT):
        """compose.yaml in a scratch directory, as COMPOSE_FILE: yields its path."""
        with tempfile.TemporaryDirectory() as tmp:
            file = Path(tmp) / 'compose.yaml'
            file.write_text(text, encoding='utf-8')
            with mock.patch.object(compose, 'COMPOSE_FILE', file):
                yield file

    def test_compose_reads_the_bytes_that_were_checked_and_not_the_file(self):
        # The seventh reviews (Codex M12): the file is read once for each
        # command, those bytes are checked, as written and as Compose renders
        # them, and the same bytes are what the command reads, on stdin. A
        # file changed after it was checked is not what the command runs,
        # and nothing is remembered for the next command, which reads it again.
        given = []

        def command(cmd, env=None, input=None, **_):
            given.append(([str(word) for word in cmd], input))
            return ''

        refused = mutated(CONTROL, CONTROL + '    privileged: true\n')
        with self.a_file() as file, a_stack() as (stack, tried), mock.patch.object(compose, 'call', side_effect=command), \
                mock.patch.object(compose, 'file_bytes', wraps=compose.file_bytes) as read:
            checked = TEXT.encode()

            def change_it(data, *_):
                self.assertEqual(data, checked)
                file.write_text(refused, encoding='utf-8')      # after the check, before the command
                return []

            with mock.patch.object(compose, 'rendering_problems', side_effect=change_it):
                stack.compose('ps')
            with self.assertRaises(SystemExit) as stopped:
                stack.compose('down')
        self.assertIn('privileged', str(stopped.exception))
        self.assertEqual(read.call_count, 2)        # once for each command: the rendering is of the bytes read, not of another read
        self.assertEqual(len(given), 1)
        cmd, data = given[0]
        self.assertEqual(data, checked)
        self.assertEqual(cmd[cmd.index('-f') + 1], '-')
        self.assertEqual(cmd[cmd.index('--project-directory') + 1], str(file.parent))
        self.assertNotIn(str(file), cmd)
        self.assertEqual(tried, [])

    def test_psql_reads_the_checked_bytes_from_a_private_copy(self):
        # Its stdin is the SQL: the bytes that were checked are given from a
        # copy only the caller can read, which is gone after the command.
        seen = []

        def psql(cmd, input=None, **_):
            copy = Path(cmd[cmd.index('-f') + 1])
            seen.append((copy, copy.read_bytes(), copy.stat().st_mode & 0o777, input, cmd))
            return mock.Mock(returncode=0)

        with self.a_file() as file, a_stack() as (stack, tried), mock.patch.object(compose.sp, 'run', side_effect=psql):
            stack.sql('SELECT 1')
        (copy, data, mode, query, cmd), = seen
        self.assertEqual((data, mode, query), (TEXT.encode(), 0o600, 'SELECT 1'))
        self.assertFalse(copy.exists())
        self.assertEqual(cmd[cmd.index('--project-directory') + 1], str(file.parent))
        self.assertNotIn(str(file), cmd)
        self.assertEqual(tried, [])


class Deploy(Case):
    """compose.py up, code, down and smoke, with a local socket, a built
    binary and no subprocess: what each does with a refused file and with
    the development directory (the fifth reviews, M12 and M14)."""

    @contextlib.contextmanager
    def deploying(self, written=(), **env):
        """Yields [(how a subprocess was started, the command)]: call() is
        recorded and returns nothing, the others are refused."""
        tried = []

        def recorded(cmd, **_):
            tried.append(('call', [str(word) for word in cmd]))
            return ''

        def refused(cmd, **_):
            tried.append(('other', [str(word) for word in cmd]))
            raise Said('a subprocess was started')

        environment = dict({'DOCKER_HOST': 'unix:///nonexistent/p1-006-fix.sock'}, **env)
        # A caller that is not root, also where the suite runs as root: only
        # the owner is made up (as_the_owner), and private() looks at the
        # rest. TheDevelopmentDirectory tests what private() refuses.
        with mock.patch.dict(os.environ, environment), as_the_owner(), mock.patch.object(compose, 'built'), \
                mock.patch.object(compose, 'text_problems', return_value=list(written)), \
                mock.patch.object(compose, 'rendering_problems', return_value=[]), \
                mock.patch.object(compose, 'call', side_effect=recorded), \
                mock.patch.object(compose.sp, 'run', side_effect=refused), \
                mock.patch.object(compose.sp, 'Popen', side_effect=refused):
            os.environ.pop('DOCKER_CONTEXT', None)
            mask = os.umask(0o077)
            try:
                yield tried
            finally:
                os.umask(mask)

    @staticmethod
    def run_action(action):
        compose.deploy(type('Arguments', (), dict(action=action, file_only=False))())

    def test_root_is_refused_before_anything(self):
        # Before the binary and the Docker endpoint are looked at too (the
        # seventh review, L38): with no DOCKER_HOST, the endpoint is asked of
        # docker context inspect, which call() would record.
        for action in ('smoke', 'up', 'code', 'down'):
            with self.subTest(action), self.deploying() as tried, mock.patch.object(compose.os, 'getuid', return_value=0), \
                    mock.patch.object(compose, 'built', side_effect=Said('the binary was looked at')), \
                    mock.patch.object(compose, 'Stack', side_effect=Said('a stack was made')), self.assertRaises(SystemExit) as stopped:
                os.environ.pop('DOCKER_HOST')
                self.run_action(action)
            self.assertEqual(str(stopped.exception), 'Use a non-root account.')
            self.assertEqual(tried, [])

    def test_only_a_local_socket_is_used(self):
        for endpoint in ('tcp://127.0.0.1:2375', 'ssh://user@host', 'npipe:////./pipe/docker_engine', ''):
            with self.subTest(endpoint), self.deploying(DOCKER_HOST=endpoint) as tried, \
                    mock.patch.object(compose, 'Stack', side_effect=Said('a stack was made')), self.assertRaises(SystemExit) as stopped:
                self.run_action('down')
            self.assertEqual(str(stopped.exception), 'Local Docker socket required.')
            # '' is unset: the endpoint of the context is asked for, and call() gives none here.
            self.assertEqual([command[:3] for _, command in tried], [['docker', 'context', 'inspect']] if not endpoint else [])

    def test_a_smoke_stopped_by_a_refused_file_takes_nothing_down_and_says_why_it_stopped(self):
        shown = io.StringIO()
        with self.deploying(written=['control: x']) as tried, contextlib.redirect_stderr(shown), \
                self.assertRaises(SystemExit) as stopped:
            self.run_action('smoke')
        self.assertIn('not what the allowlist', str(stopped.exception))
        self.assertEqual((tried, shown.getvalue()), ([], ''))      # nothing was started: there was nothing to take down

    def test_a_smoke_that_failed_is_not_taken_down_through_a_refused_file_and_its_failure_stays(self):
        def failed(stack):
            (stack.root / 'prepared').touch()
            raise SystemExit('the smoke failed')

        shown = io.StringIO()
        with self.deploying(written=['control: x']) as tried, mock.patch.object(compose, 'smoke_test', side_effect=failed), \
                contextlib.redirect_stderr(shown), self.assertRaises(SystemExit) as stopped:
            self.run_action('smoke')
        self.assertEqual(str(stopped.exception), 'the smoke failed')
        self.assertIn('was not removed (compose.yaml is not what the allowlist says)', shown.getvalue())
        # Which project, and how to find what is left of it (the seventh reviews, E3 and L37).
        self.assertRegex(shown.getvalue(), r'The smoke deployment aeos-[0-9a-f]{24} was not removed .* of the Compose project '
                                           r'aeos-[0-9a-f]{24} \(docker ps -a --filter label=com\.docker\.compose\.project='
                                           r'aeos-[0-9a-f]{24} lists the containers\)')
        # It names the project and gives no Compose command: one could not run without the variables (the sixth reviews, M16, D4).
        self.assertNotIn('docker compose', shown.getvalue())
        self.assertEqual(tried, [])

    def test_a_smoke_that_passed_is_taken_down_with_its_volumes_and_a_teardown_that_fails_fails_it(self):
        def passed(stack):
            (stack.root / 'prepared').touch()

        with self.deploying() as tried, mock.patch.object(compose, 'smoke_test', side_effect=passed):
            self.run_action('smoke')
        self.assertEqual([command[-2:] for _, command in tried], [['down', '--volumes']])
        with self.deploying(written=['control: x']) as tried, mock.patch.object(compose, 'smoke_test', side_effect=passed), \
                self.assertRaises(SystemExit) as stopped:
            self.run_action('smoke')
        self.assertIn('was not removed', str(stopped.exception))
        self.assertEqual(tried, [])

    def test_down_through_a_refused_file_runs_nothing(self):
        with tempfile.TemporaryDirectory() as tmp:
            dev = Path(tmp).resolve() / 'dev'
            dev.mkdir(mode=0o700)
            (dev / 'project').write_text('aeos-' + '0' * 24)
            (dev / 'project').chmod(0o600)
            with self.deploying(written=['control: x'], AEOS_DEV_DIR=str(dev)) as tried, self.assertRaises(SystemExit) as stopped:
                self.run_action('down')
            self.assertIn('not what the allowlist', str(stopped.exception))
            self.assertEqual(tried, [])
            with self.deploying(AEOS_DEV_DIR=str(dev)) as tried:
                self.run_action('down')
            self.assertEqual([command[-1] for _, command in tried], ['down'])

    def test_a_development_directory_python_and_compose_would_read_differently_is_refused(self):
        for given in ('/etc/../p1-006-fix', '/tmp/./p1-006-fix', '/tmp//p1-006-fix', '/tmp/p1-006-fix/', 'p1-006-fix/..', '.', '/', ''):
            with self.subTest(given), mock.patch.dict(os.environ, AEOS_DEV_DIR=given), self.assertRaises(SystemExit) as stopped:
                compose.dev_dir()
            self.assertIn('without ".", ".."', str(stopped.exception))
        with mock.patch.dict(os.environ, AEOS_DEV_DIR='/srv/a b/dev'):
            self.assertEqual(compose.dev_dir(), Path('/srv/a b/dev'))
        with mock.patch.dict(os.environ, AEOS_DEV_DIR='dev/aeos'), mock.patch.object(compose.os, 'getcwd', return_value='/work'):
            self.assertEqual(compose.dev_dir(), Path('/work/dev/aeos'))
        # Unset is the default; set and empty is refused above (the sixth review, M14).
        with mock.patch.dict(os.environ), mock.patch.object(compose.Path, 'home', return_value=Path('/home/a')):
            os.environ.pop('AEOS_DEV_DIR', None)
            self.assertEqual(compose.dev_dir(), Path('/home/a/.aeos-dev'))

    def test_up_code_and_down_take_that_directory_from_dev_dir(self):
        for action in ('down', 'code', 'up'):
            with self.subTest(action), self.deploying(AEOS_DEV_DIR='/etc/../p1-006-fix') as tried, \
                    mock.patch.object(compose, 'Stack', side_effect=Said('a stack was made')), self.assertRaises(SystemExit) as stopped:
                self.run_action(action)
            self.assertIn('without ".", ".."', str(stopped.exception))
            self.assertEqual(tried, [])


class TheDevelopmentDirectory(Case):
    """What private() and Stack refuse of the development directory, where
    the CA key, the database passwords and the browser key are kept (the
    seventh reviews, Claude E1 and Codex L38). As root and as another user:
    the owner is made up (as_the_owner), the rest is the path as it is."""

    @contextlib.contextmanager
    def directory(self, mode=0o700):
        with tempfile.TemporaryDirectory() as tmp, as_the_owner(), mock.patch.object(compose, 'built'), \
                mock.patch.object(compose, 'rendering_problems', return_value=[]), \
                mock.patch.object(compose, 'call', side_effect=Said('a subprocess was started')), \
                mock.patch.object(compose.sp, 'run', side_effect=Said('a subprocess was started')):
            root = Path(tmp).resolve() / 'dev'
            root.mkdir(mode=mode)
            root.chmod(mode)
            mask = os.umask(0o077)
            try:
                yield root
            finally:
                os.umask(mask)

    def refused(self, root, said):
        with self.assertRaises(SystemExit) as stopped:
            compose.Stack(root, smoke=True)
        self.assertEqual(str(stopped.exception), said)

    def test_private_wants_the_caller_s_own_file_of_no_other_mode_kind_or_link(self):
        with self.directory() as root:
            file = root / 'key'
            file.write_text('x')
            compose.private(file)
            compose.private(root, directory=True)
            with mock.patch.object(compose.os, 'getuid', return_value=1001):        # another user's
                for path, directory in ((file, False), (root, True)):
                    with self.subTest('owner', directory=directory), self.assertRaises(SystemExit):
                        compose.private(path, directory)
            for path, directory in ((file, True), (root, False)):
                with self.subTest('kind', directory=directory), self.assertRaises(SystemExit):
                    compose.private(path, directory)
            file.chmod(0o640)
            with self.subTest('mode'), self.assertRaises(SystemExit):
                compose.private(file)
            file.chmod(0o600)
            # A link to a private file, owner-only itself (macOS can make one;
            # Linux gives a link 0777): only that it is a link refuses it.
            link = root / 'link'
            link.symlink_to(file)
            lstat = Path.lstat

            def owner_only(path):
                info = lstat(path)
                if path != link:
                    return info
                fields = list(info)
                fields[0] = (info.st_mode & ~0o777) | 0o600
                return os.stat_result(fields)

            with self.subTest('link'), mock.patch.object(Path, 'lstat', owner_only), self.assertRaises(SystemExit):
                compose.private(link)

    def test_a_directory_others_can_read_or_that_is_a_link_is_refused(self):
        with self.directory(0o750) as root:
            self.refused(root, 'Expected a private, owner-only path: dev')
            self.assertEqual(list(root.iterdir()), [])
        with self.directory() as root:
            (root.parent / 'link').symlink_to(root)
            self.refused(root.parent / 'link', 'Expected a private, owner-only path: link')

    def test_a_project_file_others_can_read_is_refused(self):
        with self.directory() as root:
            (root / 'project').write_text('aeos-' + '0' * 24)
            (root / 'project').chmod(0o644)
            self.refused(root, 'Expected a private, owner-only path: project')

    def test_a_project_that_is_not_one_this_script_names_is_refused(self):
        for project in ('aeos-' + '0' * 23, 'aeos-' + 'A' * 24, 'other', 'aeos-' + '0' * 24 + '\n', ''):
            with self.subTest(repr(project)), self.directory() as root:
                (root / 'project').write_text(project)
                self.refused(root, 'Invalid Compose project ID.')
        with self.directory() as root:
            (root / 'project').write_text('aeos-' + '0' * 24)
            self.assertEqual(compose.Stack(root, smoke=True).project, 'aeos-' + '0' * 24)

    def test_a_directory_inside_a_git_worktree_is_refused(self):
        for git in ('dir', 'file'):
            with self.subTest(git), self.directory() as root:
                inner = root / 'inner'
                inner.mkdir(mode=0o700)
                (root / '.git').mkdir() if git == 'dir' else (root / '.git').write_text('gitdir: /elsewhere\n')
                self.refused(inner, 'Choose a development directory outside Git worktrees.')
                self.assertEqual(list(inner.iterdir()), [])

    def test_a_directory_with_something_in_it_and_no_project_is_not_initialized(self):
        with self.directory() as root:
            (root / 'notes').write_text('x')
            self.refused(root, 'Refusing to initialize a non-empty directory.')
            self.assertEqual([path.name for path in root.iterdir()], ['notes'])
        with self.directory() as root:
            self.assertRegex(compose.Stack(root, smoke=True).project, '^aeos-[0-9a-f]{24}$')

    def test_up_looks_at_each_key_file_first(self):
        keys = ('owner-url', 'app-url', 'db-pass', 'config/keys/signing.pem', 'ca/ca.pem', 'ca/gateway.pem',
                'browser/key.pem', 'browser/cert.pem')
        for name in keys:
            with self.subTest(name), self.directory() as root:
                stack = compose.Stack(root, smoke=True)
                (root / 'prepared').touch()
                for key in keys:
                    (root / key).parent.mkdir(parents=True, exist_ok=True)
                    (root / key).write_text('x')
                (root / name).chmod(0o644)
                with self.assertRaises(SystemExit) as stopped:
                    stack.up()
                self.assertEqual(str(stopped.exception), 'Expected a private, owner-only path: ' + Path(name).name)


@unittest.skipUnless(have_compose() or IN_CI, 'docker compose is not installed here: the rendering was not tested')
class Rendered(Case):
    """What `docker compose config` makes of a file is held to the allowlist
    on its own account, not only because the file as written is. Compose is
    given only text the check accepted as written: the committed file
    (renderings), whose rendering RENDERED_MUTATIONS then changes (the
    seventh reviews, M13 and E2)."""

    @contextlib.contextmanager
    def file(self, text, **env):
        # The same place under a scratch directory, so that the relative path
        # of the binary in the file means the same. XDG_RUNTIME_DIR is one of
        # the variables docker is run with: a test says when it is set.
        with tempfile.TemporaryDirectory() as tmp, mock.patch.dict(os.environ, env):
            if 'XDG_RUNTIME_DIR' not in env:
                os.environ.pop('XDG_RUNTIME_DIR', None)
            file = Path(tmp).resolve() / 'deploy/compose/compose.yaml'
            file.parent.mkdir(parents=True)
            file.write_text(text, encoding='utf-8')
            yield file

    def renderings(self):
        """(profiles, the rendering of the committed file, what compose_problems is told of it), for each combination."""
        data = compose.file_bytes()
        self.assertEqual(compose.bytes_problems(data, BASE), [], 'the committed file is refused as written: it is not rendered')
        for profiles in compose.COMBINATIONS:
            model, failed = compose.render(data, BASE, 'aeos-check', compose.RENDER_ENV, profiles)
            self.assertIsNone(failed, 'docker compose config did not render the committed file')
            rendering = dict(project='aeos-check', env=compose.RENDER_ENV, profiles=profiles)
            self.assertEqual(compose.compose_problems(model, BASE, rendering), [],
                             'the rendering of the committed file is refused: python3 -I scripts/compose.py check says why')
            yield profiles, model, rendering

    def test_the_committed_file_renders_onto_the_allowlist(self):
        with self.file(TEXT, COMPOSE_PROFILES='operator', COMPOSE_FILE='/nonexistent.yaml') as file:
            problems, checked = compose.check_problems(file)
        self.assertEqual(problems, [], 'the committed file is refused: python3 -I scripts/compose.py check says why')
        self.assertIn('2 profile combinations', checked)
        self.assertEqual(len(compose.COMBINATIONS), 2)

    def test_a_file_refused_as_written_is_not_given_to_compose(self):
        # Compose is given only what was read as the allowlist says (the
        # sixth reviews, M13 and M15). What the renderings see is
        # test_every_change_to_the_rendered_model_is_refused below.
        with self.file(mutated(CONTROL, CONTROL + '    use_api_socket: true\n')) as file, \
                mock.patch.object(compose, 'rendering_problems', wraps=compose.rendering_problems) as rendered:
            problems, checked = compose.check_problems(file)
        self.assertEqual(sorted({problem.split(':')[0] for problem in problems}), ['as written'])
        rendered.assert_not_called()
        self.assertIn('not given to docker compose', checked)

    def test_every_change_to_the_rendered_model_is_refused(self):
        # In each combination of profiles: without the operator's too.
        counts = []
        for profiles, model, rendering in self.renderings():
            there = [(name, what) for name, what in RENDERED_MUTATIONS if 'operator' in model['services'] or 'operator' not in what]
            counts.append(len(there))
            for name, what in there:
                with self.subTest(name, profiles=profiles):
                    changed = copy.deepcopy(model)
                    change(what)(changed)
                    self.assertNotEqual(changed, model)
                    self.assertTrue(compose.compose_problems(changed, BASE, rendering), 'the check passed it')
        self.assertEqual(counts[1], len(RENDERED_MUTATIONS))
        self.assertGreater(counts[0], 50)

    def test_what_compose_renders_is_what_is_held_to_the_allowlist(self):
        # The rendering of each combination goes to the allowlist: a change
        # in it is a problem of that combination. Compose is given only the
        # committed bytes; what it renders is then changed here.
        for profiles, model, rendering in self.renderings():
            changed = copy.deepcopy(model)
            service(changed, 'control')['privileged'] = True
            with self.subTest(profiles=profiles), mock.patch.object(compose, 'render', return_value=(changed, None)):
                problems = compose.rendered_problems(compose.file_bytes(), BASE, 'aeos-check', compose.RENDER_ENV, profiles)
                self.assertTrue([problem for problem in problems if problem.startswith('control: ')], 'the rendering was not compared')

    def test_every_key_of_every_service_is_held_by_the_rendering(self):
        services = []
        for profiles, model, rendering in self.renderings():
            services.append(sorted(model['services']))
            for what, changed in key_changes(model, rendering):
                with self.subTest(what, profiles=profiles):
                    self.assertTrue(compose.compose_problems(changed, BASE, rendering), 'the check passed it')
        self.assertEqual(services, [['control', 'db'], sorted(compose.SERVICES)])


class WithoutCompose(Case):
    def test_without_docker_compose_the_check_fails_unless_told_to_read_the_file_only(self):
        with tempfile.TemporaryDirectory() as empty, mock.patch.dict(os.environ, {'PATH': empty}):
            with self.assertRaises(SystemExit) as stopped:
                compose.check_problems()
            self.assertIn('FAIL docker compose could not be run', str(stopped.exception))
            problems, checked = compose.check_problems(file_only=True)
            self.assertEqual(problems, [], 'the committed file is refused: python3 -I scripts/compose.py check says why')
            self.assertIn('NOT checked', checked)
        for name in ('CI', 'GITHUB_ACTIONS'):
            with mock.patch.dict(os.environ, {name: 'true'}), self.assertRaises(SystemExit) as stopped:
                compose.check(file_only=True)
            self.assertIn('refused in CI', str(stopped.exception))


class Hygiene(Case):
    def test_a_failure_of_this_suite_prints_no_compared_value_and_no_message_of_an_exception(self):
        mark = LITERAL

        class Sample(Case):
            def test_compared(self):
                self.assertEqual([mark], [])

            def test_named(self):
                self.assertIn(mark, '', 'the case is named')

            def test_raised(self):
                raise ValueError(mark)

            def test_chained(self):
                try:
                    raise KeyError(mark)
                except KeyError:
                    raise Said('after another error')

            def test_parts(self):
                for part in (1, 2):
                    with self.subTest(part):
                        self.assertEqual(mark, part)
                with self.subTest('raised'):
                    raise OSError(2, mark, mark)

            # What is not of this file's making: only its kind (the fifth review, M10).
            def test_bare_assert(self):
                assert not mark, mark

            def test_mock(self):
                called = mock.Mock()
                called(mark)
                called.assert_not_called()

            def test_text_of_the_file_looked_for(self):
                with mock.patch.object(sys.modules[__name__], 'TEXT', f'{mark}\n{mark}\n'):
                    mutated(mark, '')

        out = io.StringIO()
        result = runner(out).run(unittest.defaultTestLoader.loadTestsFromTestCase(Sample))
        said = out.getvalue()
        self.assertEqual((len(result.failures), len(result.errors)), (6, 4))
        self.assertNotIn(mark, said)
        for expected in ('the case is named', 'after another error', 'test_compared', 'ValueError', 'FileNotFoundError',
                         'compose_test.py', 'AssertionError (what it said is not printed', 'not in compose.yaml exactly once'):
            self.assertIn(expected, said)


class Names(Case):
    def test_no_test_is_named_after_a_name_only_the_file_has(self):
        # The fifth review (M10): a test's name is printed when it fails.
        model = compose.read_yaml(TEXT)
        model['services'][LITERAL] = copy.deepcopy(model['services']['db'])
        names = [what for what, _ in key_changes(model, None)]
        self.assertTrue(names)
        self.assertEqual(leaked('\n'.join(names)), [])


@unittest.skipIf(os.environ.get(NESTED), 'this is the copy that TheWholeGate runs')
class TheWholeGate(Case):
    """Both commands of make compose-check, this suite and the check, on a
    checkout whose compose.yaml was changed: neither prints text of that
    file (the fourth review, M10: the suite did, in what a failed assertion
    printed, before the check could say anything)."""

    def test_neither_command_prints_text_of_a_changed_file(self):
        mark = '-'.join(('NESTED', 'ONLY', '90210'))
        block = OPERATOR.replace('    command: [migrate]\n', f'    command: [migrate]\n    environment:\n      SAMPLE: {mark}\n')
        # (what is in the file, the file, whether this suite is run on it
        # too). Each is refused as written, so the check does not give it to
        # Compose: what Compose says of a file is test_what_compose_says_...
        cases = [
            ('a host port that Compose would refuse and quote', mutated(WEB, f'"127.0.0.1:{mark}:8080"'), True),
            ('a service and a value that Compose would render',
             mutated('      POSTGRES_PASSWORD_FILE: /run/db-pass\n', f'      POSTGRES_PASSWORD: {mark}\n')
             .replace('networks:\n  loopback', f'  {mark}:\n    image: {mark}\nnetworks:\n  loopback'), True),
            ('a variable whose own message Compose prints',
             mutated(BINARY_OF_CONTROL, M11.replace('${XDG_RUNTIME_DIR-default}', '${REVIEW_UNSET?' + mark + '}')), False),
            ('a key that is given twice', TEXT + f'{mark}: a\n{mark}: b\n', False),
            # The fifth review (M10): a table of this suite looks for a block
            # of the file, which is now there twice, with the value in it.
            ('the operator block given twice, with a value in it',
             mutated(OPERATOR, block).replace('networks:\n  loopback', block + 'networks:\n  loopback'), True),
            # The fifth review (L28): a file the tables cannot be applied to, or that is not UTF-8: the suite
            # fails test by test, and does not stop at import.
            ('the operator block taken away, the value in another service',
             mutated(OPERATOR, '').replace('    stop_grace_period: 40s\n', f'    stop_grace_period: 40s\n    hostname: {mark}\n'), True),
            ('a file that is not UTF-8, with the value in it', TEXT.encode() + f'# {mark}\n'.encode() + b'# \xff\n', True),
            ('a # line after a no-break space, which is text of the value to Compose',
             mutated('      interval: 2s\n', f'      interval: 2s\n        \u00a0# POSTGRES_PASSWORD={mark}\n'), False),
        ]
        with tempfile.TemporaryDirectory() as tmp:
            def gate(number):
                root = Path(tmp).resolve() / str(number)
                for path in ('scripts/compose.py', 'scripts/compose_test.py'):
                    (root / path).parent.mkdir(parents=True, exist_ok=True)
                    shutil.copy(compose.ROOT / path, root / path)
                (root / 'deploy/compose').mkdir(parents=True)
                (root / 'deploy/compose/compose.yaml').write_bytes(cases[number][1].encode() if isinstance(cases[number][1], str)
                                                                   else cases[number][1])
                return [subprocess.run([sys.executable, '-I', *command], cwd=root, env=dict(os.environ, **{NESTED: '1'}),
                                       stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                       text=True, errors='replace')
                        for command in (['scripts/compose.py', 'check'], ['scripts/compose_test.py'])[:1 + cases[number][2]]]

            with concurrent.futures.ThreadPoolExecutor(len(cases)) as pool:
                ran = list(pool.map(gate, range(len(cases))))
        for (name, _, whole), (check, *suite) in zip(cases, ran):
            with self.subTest(name):
                self.assertTrue(check.stdout.startswith('FAIL ') and check.returncode == 1, 'the check passed a changed file')
                self.assertNotIn('Traceback', check.stdout)
                self.assertEqual(len(suite), whole)
                for ran_suite in suite:
                    self.assertTrue('FAILED (' in ran_suite.stdout and ran_suite.returncode, 'the suite passed a changed file')
                for said in (check, *suite):
                    self.assertFalse(mark in said.stdout or '90210' in said.stdout, 'text of the changed file was printed')


if __name__ == '__main__':
    if shutil.which('docker') is None and IN_CI:
        sys.exit('FAIL docker is not installed: in CI the rendering must be tested (docs/runbooks/CI_RUNNERS.md)')
    unittest.main(testRunner=runner())
