"""What scripts/compose.py and scripts/compose_test.py say and do in the cases
the reviews of P1-006 asked about: a Compose file that weakens the
deployment, a value written into a file that is refused, a subprocess that
is loud, a file the reader cannot take. Each case is run on a scratch copy of
this checkout's scripts and Compose file. `docker compose config` and
`docker context inspect` are run; nothing is started in Docker.

Every value put into a file here is synthetic. A line of output that holds a
part of one is counted, not printed. Run from the repository root:
    python3 -I context/evidence/P1-006/probe_compose_errors.py
It ends with 1 when a case did not end as it is expected to since the fourth
review (so it also shows, run in a checkout of an earlier commit, what that
commit let through)."""
import os, pathlib, pty, shutil, subprocess, sys, tempfile

sys.dont_write_bytecode = True
CHECKOUT = pathlib.Path.cwd()
MARK, PARTS = 'SYNTHETIC-ONLY-1234', ('SYNTHETIC', 'THETIC', 'ONLY-12', '5f1c9e', '7a1b')
FLAGS = '        --gateway-addr :8443 --ca-dir /data/ca --config-dir /data/config\n'
PROBE = 'test: ["CMD", "/opt/controlplane", "probe", "/data/browser/cert.pem"]'
BINARY = '      - "../../bin/compose/controlplane:/opt/controlplane:ro"\n      - "${DEV_DIR:?}/app-url'
PASSWORD = '      POSTGRES_PASSWORD_FILE: /run/db-pass\n'
WEB = '"127.0.0.1:${DEV_WEB_PORT:?}:8080"'
unexpected = []


def copy(scratch, change=None):
    """A copy of what the two scripts need, with compose.yaml changed."""
    root = pathlib.Path(tempfile.mkdtemp(dir=scratch))
    for path in ('scripts/compose.py', 'scripts/compose_test.py', 'deploy/compose/compose.yaml'):
        (root / path).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(CHECKOUT / path, root / path)
    (root / 'bin/compose').mkdir(parents=True)
    (root / 'bin/compose/controlplane').touch()     # stands in for the built binary: nothing runs it
    if change:
        file = root / 'deploy/compose/compose.yaml'
        text = file.read_text(encoding='utf-8')
        changed = change(text)
        assert changed != text, 'the change did not apply'
        file.write_text(changed, encoding='utf-8')
    return root


def environment(**more):
    env = {name: value for name, value in os.environ.items()
           if name not in ('CI', 'GITHUB_ACTIONS', 'XDG_RUNTIME_DIR', 'AEOS_DEV_DIR')}
    return dict(env, **more)


def run(root, *command, env=None, terminal=False):
    """(exit status, what was printed) of python3 -I command in the copy."""
    words = [sys.executable, '-I', *command]
    if not terminal:
        try:
            done = subprocess.run(words, cwd=root, env=env or environment(), stdin=subprocess.DEVNULL,
                                  stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors='replace', timeout=400)
        except subprocess.TimeoutExpired:       # an earlier commit's walk over aliases does not end: it is stopped here
            return 124, 'timed out after 400 seconds'
        return done.returncode, done.stdout
    ours, theirs = pty.openpty()
    child = subprocess.Popen(words, cwd=root, env=env or environment(), stdin=subprocess.DEVNULL, stdout=theirs, stderr=theirs)
    os.close(theirs)
    said = b''
    while True:
        try:
            more = os.read(ours, 4096)
        except OSError:
            break
        if not more:
            break
        said += more
    os.close(ours)
    return child.wait(), said.decode(errors='replace').replace('\r\n', '\n')


def measured(out):
    lines = out.splitlines()
    return (f'lines with Traceback: {sum("Traceback" in line for line in lines)}; '
            f'lines with a part of the value: {sum(any(part in line for part in PARTS) for line in lines)}')


def layers(out):
    found = sorted({line.strip().split(':')[0] for line in out.splitlines()
                    if line.startswith(('  as written:', '  rendered'))})
    return ', '.join(found) or '-'


def shown(out, scratch, limit=6):
    """The first lines of an output, without the parts of a value and without this machine's paths."""
    for line in out.splitlines()[:limit]:
        for part in PARTS:
            line = line.replace(part, '<a part of the value>')
        print('    | ' + line.replace(str(scratch), '<scratch>').replace(str(CHECKOUT), '<checkout>')[:230])


def refused(scratch, what, change, *flags, show=False, env=None):
    """A changed file that `compose.py check` must refuse, without a traceback and without the value."""
    status, out = run(copy(scratch, change), 'scripts/compose.py', 'check', *flags, env=env)
    as_expected = status == 1 and 'Traceback' not in out and not any(part in out for part in PARTS)
    if not as_expected:
        unexpected.append(what)
    print(f'- {what}\n    {"as expected" if as_expected else "NOT AS EXPECTED"}: exit status {status}; '
          f'reported by: {layers(out)}; {measured(out)}')
    if show or not as_expected:
        shown(out, scratch)


def main(scratch):
    print('## The file that weakens the deployment (third reviews, M9)')
    refused(scratch, 'empty --tls-cert= --tls-key= after the real flags', lambda s: s.replace(FLAGS, FLAGS + '        --tls-cert= --tls-key=\n'), show=True)
    refused(scratch, 'the control healthcheck is /bin/true', lambda s: s.replace(PROBE, 'test: ["CMD", "/bin/true"]'))
    refused(scratch, 'the control healthcheck is removed',
            lambda s: s[:s.index('    healthcheck:\n      test: ["CMD", "/opt/controlplane"')] + s[s.index('    stop_grace_period'):])
    refused(scratch, 'another image pinned by digest', lambda s: s.replace('gitleaks:v8.30.1@sha256:c00b', 'gitleaks:v8.30.1@sha256:d00b'))
    refused(scratch, 'the TLS flags as arguments of a no-op, serve with an http origin', lambda s: s.replace(
        '        exec /opt/controlplane serve --addr :8080\n',
        '        : --tls-cert /data/browser/cert.pem --tls-key /data/browser/key.pem ;\n'
        '        exec /opt/controlplane serve --addr :8080 --public-origin http://127.0.0.1:8080 ;\n'
        '        exec /opt/controlplane serve --addr :8080\n'))
    refused(scratch, 'a command that prints the database URL',
            lambda s: s.replace('        export AEOS_DATABASE_URL=', '        cat /run/app-url && export AEOS_DATABASE_URL='))
    refused(scratch, 'a healthcheck that always succeeds: ["CMD", "true"]', lambda s: s.replace(PROBE, 'test: ["CMD", "true"]'))
    refused(scratch, 'stop_grace_period: 0s', lambda s: s.replace('stop_grace_period: 40s', 'stop_grace_period: 0s'))

    print('\n## A path that a variable changes (fourth review, M11)')
    m11 = lambda s: s.replace(BINARY, BINARY.replace('../../bin/', '../../${XDG_RUNTIME_DIR-default}/../bin/'))
    refused(scratch, 'the binary of control from ../../${XDG_RUNTIME_DIR-default}/../bin/compose/controlplane, the variable unset', m11, show=True)
    refused(scratch, 'the same, read with --file-only', m11, '--file-only')
    refused(scratch, 'the same, the variable set to /run/user/1000', m11, env=environment(XDG_RUNTIME_DIR='/run/user/1000'))
    refused(scratch, 'the binary from ../../bin/../bin/compose/controlplane', lambda s: s.replace(BINARY, BINARY.replace('../../bin/', '../../bin/../bin/')))

    print('\n## A value of a refused file is not printed (third and fourth reviews, M10)')
    refused(scratch, 'POSTGRES_PASSWORD: the value, in the file and not in the environment',
            lambda s: s.replace(PASSWORD, f'      POSTGRES_PASSWORD: {MARK}\n'), show=True)
    refused(scratch, 'the value as the host port: Compose refuses the file and quotes the port', lambda s: s.replace(WEB, f'"127.0.0.1:{MARK}:8080"'), show=True)
    refused(scratch, 'the value as the message of a variable that is not set, in the path of the binary: Compose prints the message',
            lambda s: s.replace(BINARY, BINARY.replace('../../bin/', '../../${REVIEW_UNSET?' + MARK + '}/../bin/')), show=True)
    refused(scratch, 'the value as a key that is given twice', lambda s: s + f'{MARK}: a\n{MARK}: b\n', show=True)
    refused(scratch, 'the value as a key of the database environment, given twice',
            lambda s: s.replace(PASSWORD, PASSWORD + '      SYNTHETIC_ONLY_1234: a\n      SYNTHETIC_ONLY_1234: b\n'))
    refused(scratch, 'the value after a no-break space and a #, under interval: 2s: a comment to a reader that strips it, text of the time to Compose',
            lambda s: s.replace('      interval: 2s\n', f'      interval: 2s\n        \u00a0# POSTGRES_PASSWORD={MARK}\n'), show=True)
    refused(scratch, 'a value with a backslash and quotes, in the file and inherited',
            lambda s: s.replace(PASSWORD, '      POSTGRES_PASSWORD: "SYN\\\\THETIC\\"q-7a1b"\n'), env=environment(REVIEW_ESCAPED='SYN\\THETIC"q-7a1b'))
    refused(scratch, 'the value as a plain scalar the reader refuses', lambda s: s.replace(PASSWORD, f'      POSTGRES_PASSWORD: {MARK} # note\n'))
    refused(scratch, 'the value as a key nobody listed', lambda s: s.replace('    networks: [default, loopback]\n', f'    networks: [default, loopback]\n    {MARK}: true\n'))

    print('\n## The test suite on a changed file: make compose-check runs it before the check (fourth review, M10 A)')
    for what, change in (('the value as the host port', lambda s: s.replace(WEB, f'"127.0.0.1:{MARK}:8080"')),
                         ('the value as a service name, an image and a password, which Compose renders',
                          lambda s: s.replace(PASSWORD, f'      POSTGRES_PASSWORD: {MARK}\n')
                          .replace('networks:\n  loopback', f'  {MARK}:\n    image: {MARK}\nnetworks:\n  loopback'))):
        # The copy of the suite holds the value as a constant of its own: another value is put into the file.
        root = copy(scratch, lambda s: change(s).replace(MARK, 'OTHER-VALUE-5f1c9e-7a1b'))
        status, out = run(root, 'scripts/compose_test.py', env=environment(AEOS_COMPOSE_TEST_COPY='1'))
        lines = out.splitlines()
        with_value = sum('OTHER-VALUE' in line or '5f1c9e-7a1b' in line for line in lines)
        # A suite that ran and failed, not one that was stopped or did not begin (the seventh review, L36).
        as_expected = status == 1 and 'FAILED (' in out and not with_value
        if not as_expected:
            unexpected.append('the suite: ' + what)
        print(f'- python3 -I scripts/compose_test.py, {what}\n    {"as expected" if as_expected else "NOT AS EXPECTED"}: '
              f'exit status {status}; {lines[-1] if lines else "-"}; lines with a part of the value: {with_value}')

    print('\n## Anchors, aliases and merges are refused whole, and Compose is not given them (seventh reviews, M18 and M13)')
    refused(scratch, 'an anchor name given twice, each aliased (Compose did not end on such a file)',
            lambda s: s.replace('services:\n', 'x-a: &a\n  k: v\nx-b: &a\n  k: w\nx-c:\n  - *a\n\nservices:\n'), show=True)
    refused(scratch, 'twelve levels of aliases in lists',
            lambda s: s.replace('services:\n', 'x-b0: &b0\n  k: v\n' + ''.join(
                f'x-b{n}: &b{n}\n  - *b{n - 1}\n  - *b{n - 1}\n' for n in range(1, 13)) + '\nservices:\n'))
    refused(scratch, 'a merge of a mapping written in place', lambda s: s.replace('  control:\n', '  control:\n    <<:\n      privileged: false\n'))

    print('\n## A file the reader cannot take is a problem, not a traceback (fourth reviews, L24 and A2)')
    deep = lambda levels: ''.join(' ' * depth + 'a:\n' for depth in range(levels)) + ' ' * levels + 'b\n'
    refused(scratch, 'retries: a number of 5000 digits', lambda s: s.replace('      retries: 40\n', '      retries: ' + '4' * 5000 + '\n'), show=True)
    refused(scratch, '600 mappings inside one another', lambda s: s + deep(600))
    refused(scratch, '1200 mappings inside one another', lambda s: s + deep(1200), show=True)
    # Compose refuses a top-level key a, but renders an x- key of any depth:
    # then it is json that cannot read what Compose printed (after the fourth fix).
    refused(scratch, '1200 mappings inside one another under x-deep, which Compose renders',
            lambda s: s + 'x-deep:\n' + ''.join(' ' + line + '\n' for line in deep(1200).splitlines()), show=True)

    print('\n## What this reader and Compose divide differently (fourth review, A1), read with --file-only')
    for what, change in (
            ('a # line after U+3000 under POSTGRES_INITDB_ARGS (Compose reads it as more of the value, which the image evaluates)',
             lambda s: s.replace('      POSTGRES_INITDB_ARGS: --auth-host=scram-sha-256\n',
                                 '      POSTGRES_INITDB_ARGS: --auth-host=scram-sha-256\n        \u3000# || initdb --auth=trust; true\n')),
            ('working_dir: /tmp followed by U+00A0', lambda s: s.replace('  working_dir: /tmp\n', '  working_dir: /tmp\u00a0\n')),
            ('cap_drop: [ALL followed by U+00A0]', lambda s: s.replace('  cap_drop: [ALL]\n', '  cap_drop: [ALL\u00a0]\n')),
            ('a tab after working_dir:', lambda s: s.replace('  working_dir: /tmp\n', '  working_dir:\t/tmp\n')),
            ('a blank line in the folded command, before the certificate flags',
             lambda s: s.replace('        exec /opt/controlplane serve --addr :8080\n', '        exec /opt/controlplane serve --addr :8080\n\n'))):
        refused(scratch, what, change, '--file-only')

    print('\n## What a subprocess says is shown quiet (fourth review, L22)')
    says = ('import os, sys; sys.stderr.write("refused: " + os.environ["HOME"] + " \\x1b[31m\\x07 " + "x" * 3000 + "\\n" '
            '+ os.environ["REVIEW_LINES"] + "\\ncode " + os.environ["REVIEW_GIVEN"] + "\\n")')
    probe = ('import importlib.util, os, sys\n'
             'spec = importlib.util.spec_from_file_location("compose", "scripts/compose.py")\n'
             'compose = importlib.util.module_from_spec(spec); spec.loader.exec_module(compose)\n'
             f'compose.call([sys.executable, "-I", "-c", {says!r}], env=dict(os.environ, REVIEW_GIVEN="SYNTHETIC-given-5f1c9e"))\n')
    status, out = run(copy(scratch), '-c', probe, env=environment(REVIEW_LINES='SYNTHETIC-first-line\nSYNTHETIC-second-7a1b'))
    lines = out.splitlines()
    as_expected = (status == 0 and len(lines) == 4 and not any(part in out for part in PARTS) and os.environ['HOME'] not in out
                   and max(map(len, lines)) < 520 and all(char.isprintable() for line in lines for char in line))
    if not as_expected:
        unexpected.append('a loud subprocess')
    print('- a child that prints the value of HOME, control characters, 3000 characters, an inherited value of two lines\n'
          '  and a value that only the child was given (as the Worker is given its enrollment code)\n'
          f'    {"as expected" if as_expected else "NOT AS EXPECTED"}: exit status {status}; lines: {len(lines)}; longest: '
          f'{max(map(len, lines), default=0)} characters; control characters: '
          f'{sum(not char.isprintable() for line in lines for char in line)}; lines with the value of HOME: '
          f'{sum(os.environ["HOME"] in line for line in lines)}; {measured(out)}')
    shown('\n'.join(line[:100] for line in lines), scratch)

    print('\n## Nothing is started from a refused file (third review, L18; fourth reviews, M11 and A1)')
    for what, change, action in (
            ('the operator has use_api_socket: true', lambda s: s.replace('    command: [migrate]\n', '    command: [migrate]\n    use_api_socket: true\n'), 'code'),
            ('the binary of control from a path with a variable', m11, 'up'),
            ('a # line after U+3000 under POSTGRES_INITDB_ARGS',
             lambda s: s.replace('      POSTGRES_INITDB_ARGS: --auth-host=scram-sha-256\n',
                                 '      POSTGRES_INITDB_ARGS: --auth-host=scram-sha-256\n        \u3000# || initdb --auth=trust; true\n'), 'up')):
        root, dev = copy(scratch, change), pathlib.Path(tempfile.mkdtemp(dir=scratch))
        dev.chmod(0o700)
        if action == 'code':        # a deployment that was made before: its project and the owner's URL (a synthetic one)
            for name, text in (('project', 'aeos-' + '0' * 24), ('owner-url', 'postgres://owner:synthetic@db:5432/aeos')):
                (dev / name).write_text(text)
                (dev / name).chmod(0o600)
        before = set(os.listdir(dev))
        status, out = run(root, 'scripts/compose.py', action, env=environment(AEOS_DEV_DIR=str(dev), AEOS_WEB_PORT='28080', AEOS_GATEWAY_PORT='28443'),
                          terminal=True)
        project = (dev / 'project').read_text() if (dev / 'project').exists() else 'aeos-none'
        # Docker's answer counts only when it answered (the fifth review, L30).
        listed = subprocess.run(['docker', 'ps', '-a', '--filter', 'label=com.docker.compose.project=' + project, '-q'],
                                stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
        left = listed.stdout.split() if not listed.returncode else ['docker ps failed']
        made = sorted(set(os.listdir(dev)) - before - {'project'})
        as_expected = status == 1 and 'not what the allowlist' in out and not left and not made and 'Traceback' not in out
        if not as_expected:
            unexpected.append(f'{action}: {what}')
        print(f'- compose.py {action} (stdout is a terminal), {what}\n    {"as expected" if as_expected else "NOT AS EXPECTED"}: '
              f'exit status {status}; containers of that project: {len(left)}; files it made in the development directory: {len(made)}; '
              f'{measured(out)}')
        shown(out, scratch, limit=3)

    print(f'\n{len(unexpected)} not as expected' + ''.join(f'\n  {what}' for what in unexpected))
    return 1 if unexpected else 0


if __name__ == '__main__':
    with tempfile.TemporaryDirectory() as tmp:
        sys.exit(main(pathlib.Path(tmp).resolve()))
