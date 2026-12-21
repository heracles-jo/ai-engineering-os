"""What `docker compose config --format json` renders of deploy/compose/compose.yaml
before the seventh round (an earlier commit's file, with its anchor and its
merges) and now (written out), for each combination of profiles, in the
environment of `compose.py check` (RENDER_ENV). The file of now is rendered
three ways: by its path, from stdin with --project-directory (as
scripts/compose.py gives it to Compose since the seventh round), and from a
0600 copy elsewhere with --project-directory (as psql's command reads it).
The earlier file is rendered from the same directory, so that its relative
path means the same. Nothing is started and no daemon is asked. Run from the
repository root:
    python3 -I context/evidence/P1-006/rendering_before_after.py [commit]
It ends with 1 unless the three renderings of now are the same, and the
rendering before differs from them only by its top-level key x-process."""
import hashlib, json, os, pathlib, re, subprocess, sys, tempfile

BEFORE = sys.argv[1] if len(sys.argv) > 1 else '70713f6'
FILE = pathlib.Path('deploy/compose/compose.yaml').resolve()
ENV = dict({name: os.environ[name] for name in ('PATH', 'HOME', 'DOCKER_CONFIG', 'DOCKER_HOST', 'DOCKER_CONTEXT')
            if name in os.environ},
           DEV_DIR='/nonexistent/aeos-dev', DEV_USER='1000:1000', DEV_OWNER='check', DEV_WEB_PORT='18080',
           DEV_GATEWAY_PORT='18443')
COMBINATIONS = ([], ['--profile', 'operator'])


def config(source, profiles, stdin=None):
    """The rendering as JSON (a dict), of -f source."""
    made = subprocess.run(['docker', 'compose', '--env-file', '/dev/null', '-p', 'aeos-check',
                           '--project-directory', str(FILE.parent), '-f', source, *profiles, 'config', '--format', 'json'],
                          env=ENV, input=stdin, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, check=True)
    return json.loads(made.stdout)


def digest(model):
    return hashlib.sha256(json.dumps(model, sort_keys=True).encode()).hexdigest()[:16]


now = FILE.read_bytes()
before = subprocess.run(['git', 'show', f'{BEFORE}:deploy/compose/compose.yaml'], stdout=subprocess.PIPE, check=True).stdout
print(f'before: {BEFORE}:deploy/compose/compose.yaml, {len(before)} bytes, '
      f'anchors {len(re.findall(rb"&[A-Za-z]", before))}, aliases {len(re.findall(rb"[*][A-Za-z]", before))}, '
      f'merges {before.count(b"<<")}')
print(f'now: the working tree\'s deploy/compose/compose.yaml, {len(now)} bytes (the reader reads 16384), '
      f'lines with an anchor, alias or merge: '
      f'{sum(1 for line in now.decode().splitlines() if line.lstrip().startswith("<<") or ": &" in line or ": *" in line or "- &" in line or "- *" in line)}')
print(subprocess.run(['docker', 'compose', 'version'], env=ENV, stdout=subprocess.PIPE, text=True).stdout.strip())
ok = True
with tempfile.TemporaryDirectory() as tmp:
    old = pathlib.Path(tmp) / 'before.yaml'
    old.write_bytes(before)
    copy = pathlib.Path(tmp) / 'copy.yaml'
    copy.write_bytes(now)
    copy.chmod(0o600)
    for profiles in COMBINATIONS:
        by_path, by_stdin, by_copy = config(str(FILE), profiles), config('-', profiles, now), config(str(copy), profiles)
        earlier = config(str(old), profiles)
        without = {key: value for key, value in earlier.items() if key != 'x-process'}
        same_ways = by_path == by_stdin == by_copy
        same_deployment = without == by_path
        ok = ok and same_ways and same_deployment and set(earlier) - set(by_path) == {'x-process'}
        print(f'## {" ".join(profiles) or "no profile"}')
        print(f'  now, by its path:                 keys {sorted(by_path)}, services {sorted(by_path["services"])}, sha256 {digest(by_path)}')
        print(f'  now, from stdin:                  sha256 {digest(by_stdin)}')
        print(f'  now, from a 0600 copy elsewhere:  sha256 {digest(by_copy)}')
        print(f'  before:                           keys {sorted(earlier)}, sha256 {digest(earlier)}')
        print(f'  before without x-process:         sha256 {digest(without)}')
        print(f'  the three ways of now are the same: {same_ways}; before without x-process is now: {same_deployment}')
print('PASS' if ok else 'FAIL')
sys.exit(0 if ok else 1)
