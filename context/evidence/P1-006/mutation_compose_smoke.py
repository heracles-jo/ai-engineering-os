"""The smoke test's look at the running containers, on its own. The check of
the file and of the rendering refuses a changed compose.yaml before anything
starts, so this silences both (compose_problems returns nothing) and changes
compose.yaml: control runs in group 0, has the whole development directory
mounted, and its healthcheck always succeeds. `compose.py smoke` must then
fail on what `docker inspect` says of the running containers. Both files are restored. Needs the built binaries
(make compose-build). Run from the repository root:
    python3 -I context/evidence/P1-006/mutation_compose_smoke.py"""
import os, pathlib, subprocess, sys

SCRIPT, FILE = pathlib.Path('scripts/compose.py'), pathlib.Path('deploy/compose/compose.yaml')
script, file = SCRIPT.read_bytes(), FILE.read_bytes()
silenced = '    problems = []\n    env = rendered[\'env\'] if rendered else None\n'
user = '    user: "${DEV_USER:?}"\n'        # control's: the one after its name (the file has no anchors)
mount = '      - "${DEV_DIR:?}/config:/data/config"\n'
probe = 'test: ["CMD", "/opt/controlplane", "probe", "/data/browser/cert.pem"]'
text = file.decode()
control = text.index('  control:\n')
assert all(text.count(part) == 1 for part in (mount, probe)) and user in text[control:] and script.decode().count(silenced) == 1
try:
    SCRIPT.write_text(script.decode().replace(silenced, '    return []\n' + silenced))
    FILE.write_text((text[:control] + text[control:].replace(user, f'    user: "{os.getuid()}:0"\n', 1))
                    .replace(mount, mount + '      - "${DEV_DIR:?}:/data/all:ro"\n')
                    .replace(probe, 'test: ["CMD", "/bin/sh", "-c", "true"]'))
    run = subprocess.run([sys.executable, '-I', 'scripts/compose.py', 'smoke'],
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
finally:
    SCRIPT.write_bytes(script)
    FILE.write_bytes(file)
said = [l for l in (run.stdout + run.stderr).splitlines() if l.startswith(('The deployment', '  ', 'PASS', 'Stopped'))]
print('\n'.join(said))
print(f'smoke exit status: {run.returncode}')
wanted = ['  running control: does not run as the caller\'s uid and gid',
          '  running control: the mounts are not the ones of the allowlist',
          '  running control: the healthcheck is not the HTTPS probe']
restored = subprocess.run([sys.executable, '-I', 'scripts/compose.py', 'check'], stdout=subprocess.PIPE, text=True)
print(f'restored: exit {restored.returncode}: {restored.stdout.strip()}')
ok = (run.returncode == 1 and [l.split(' of the allowlist')[0] + ' of the allowlist' * (' of the allowlist' in l) for l in said if l.startswith('  ')] == wanted
      and '/data/all' in '\n'.join(said) and not restored.returncode)
print('KILLED' if ok else 'SURVIVED')
sys.exit(0 if ok else 1)
