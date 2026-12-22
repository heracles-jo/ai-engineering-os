"""Apply each mutation of scripts/compose_test.py (MUTATIONS) to a scratch
copy of deploy/compose/compose.yaml (beside a copy of scripts/compose.py) and
run the check there. Nothing in the checkout is changed. Each mutation is
run twice: `compose.py check`, and `compose.py check --file-only` with a
PATH that has no docker. `check` does not give Compose a file it refused as
written, so it reports such a file "as written" only; since the seventh
round no run here gives Compose a refused file either (the renderings asked
for alone are gone: what a rendering refuses on its own account is
RENDERED_MUTATIONS in the suite). A mutation is KILLED when both checks fail
without a traceback and the first only as written. Anything else is a
survivor.
Run from the repository root:
    python3 -I context/evidence/P1-006/mutation_compose_check.py"""
import concurrent.futures, importlib.util, os, pathlib, shutil, subprocess, sys, tempfile

sys.dont_write_bytecode = True
FILE = pathlib.Path('deploy/compose/compose.yaml')
spec = importlib.util.spec_from_file_location('compose_test', 'scripts/compose_test.py')
tests = importlib.util.module_from_spec(spec)
spec.loader.exec_module(tests)

# A PATH with python3 and no docker.
bare = tempfile.mkdtemp()
os.symlink(sys.executable, os.path.join(bare, 'python3'))
assert shutil.which('docker', path=bare) is None


def check(root, *flags, path=None):
    env = {k: v for k, v in os.environ.items() if k not in ('CI', 'GITHUB_ACTIONS', 'XDG_RUNTIME_DIR')}
    if path:
        env['PATH'] = path
    run = subprocess.run([sys.executable, '-I', 'scripts/compose.py', 'check', *flags], env=env, cwd=root,
                         stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    return run.returncode, run.stdout.strip()


def mutated(mutation):
    """The two runs on a copy with the mutation made."""
    name, old, new = mutation
    with tempfile.TemporaryDirectory() as tmp:
        root = pathlib.Path(tmp).resolve() / 'checkout'
        for part in (pathlib.Path('scripts/compose.py'), FILE):
            (root / part).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(part, root / part)
        assert text.count(old) == 1, name
        (root / FILE).write_text(text.replace(old, new), encoding='utf-8')
        return check(root), check(root, '--file-only', path=bare)


original = FILE.read_bytes()
text, survivors = original.decode(), 0
try:
    with concurrent.futures.ThreadPoolExecutor(min(6, os.cpu_count() or 1)) as pool:
        ran = list(pool.map(mutated, tests.MUTATIONS))
    for (name, _, _), ((full, full_out), (only, only_out)) in zip(tests.MUTATIONS, ran):
        layers = sorted({line.strip().split(':')[0] for line in full_out.splitlines()
                         if line.startswith(('  as written:', '  rendered'))})
        dead = full != 0 and only != 0 and 'Traceback' not in full_out + only_out and layers == ['as written']
        survivors += not dead
        print(f'{"KILLED  " if dead else "SURVIVED"}  {name}')
        print(f'          check:             exit {full}, reported by: {", ".join(layers) or "-"}')
        print(f'          check --file-only: exit {only}: {(only_out.splitlines() + ["-", "-"])[1].strip()[:140]}')
finally:
    shutil.rmtree(bare)
assert FILE.read_bytes() == original
full, full_out = check('.')
print(f'the checkout, which was not changed: exit {full}: {full_out}')
print(f'{len(tests.MUTATIONS)} mutations, {survivors} survived')
sys.exit(1 if survivors or full else 0)
