"""What the workflow check of scripts/validate_bundle.py refuses (ADR-032 decision 6).

Each case changes a copy of the repository's files as HEAD has them, runs
scripts/validate_bundle.py there and prints its exit status and the last line
it wrote. The first case changes nothing and must pass. Every other case must
be refused by the check it names: a case that passes, or that fails with
another message, makes this script exit 1.

    python3 context/evidence/OPS-007/workflow_check_mutations.py
"""
import pathlib, subprocess, sys, tempfile

ROOT = pathlib.Path(__file__).resolve().parents[3]
CI = '.github/workflows/ci.yml'
CHECKOUT = 'actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1'


def swap(old, new, count=1):
    def change(text):
        assert text.count(old) >= count, f'the workflow no longer has: {old!r}'
        return text.replace(old, new, count)
    return change


def add(text_to_add):
    return lambda text: text + text_to_add


# (name, file, change, the words the refusal must contain)
CASES = [
    ('nothing changed', CI, lambda t: t, None),
    ('an image that moves', CI, swap('runs-on: ubuntu-24.04', 'runs-on: ubuntu-latest'), 'a job must name one of'),
    ("the owner's runner, by label", CI, swap('runs-on: ubuntu-24.04', 'runs-on: [self-hosted, linux, x64, aeos-linux]'), 'a job must name one of'),
    ('a larger runner', CI, swap('runs-on: ubuntu-24.04', 'runs-on: ubuntu-24.04-16core'), 'a job must name one of'),
    ('a larger macOS runner', CI, swap('runs-on: macos-15', 'runs-on: macos-15-xlarge'), 'a job must name one of'),
    ('an Intel macOS runner', CI, swap('runs-on: macos-15', 'runs-on: macos-15-intel'), 'a job must name one of'),
    ('a runner from a variable', CI, swap('runs-on: ubuntu-24.04', 'runs-on: ${{ vars.RUNNER }}'), 'a job must name one of'),
    ('a hosted runner and the owner\'s, as a list', CI, swap('runs-on: ubuntu-24.04', 'runs-on: [ubuntu-24.04, self-hosted]'), 'a job must name one of'),
    ('a runner group', CI, swap('runs-on: ubuntu-24.04', 'runs-on:\n      group: big'), 'a job must name one of'),
    ('the right runner with a note after it', CI, swap('runs-on: ubuntu-24.04', 'runs-on: ubuntu-24.04 # for now'), 'a job must name one of'),
    ('the word in a comment', CI, add('# runs-on is set above\n'), 'runs-on outside a job line'),
    ('no job', CI, lambda t: t.replace('runs-on:', 'runs_on:'), 'no job'),
    ('a step that may fail', CI, swap('      - run: make check\n', '      - run: make check\n        continue-on-error: true\n'), 'continue-on-error lets a failed check pass'),
    ('an action by tag', CI, swap(CHECKOUT, 'actions/checkout@v7'), 'an action must be pinned'),
    ('an action by a short commit id', CI, swap(CHECKOUT, 'actions/checkout@3d3c42e # v7.0.1'), 'an action must be pinned'),
    ('an action by commit id without its release', CI, swap(CHECKOUT, 'actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1'), 'an action must be pinned'),
    ('an action by branch', CI, swap(CHECKOUT, 'actions/checkout@main # v7.0.1'), 'an action must be pinned'),
    ('an action of this repository', CI, swap(CHECKOUT, './.github/actions/setup'), 'an action must be pinned'),
    ('an image as an action', CI, swap(CHECKOUT, 'docker://alpine:3'), 'an action must be pinned'),
    ('uses: in a comment', CI, add('# uses: nothing\n'), 'uses: outside a step line'),
    ('the token may change the contents', CI, swap('permissions:\n  contents: read\n', 'permissions:\n  contents: write\n'), 'the token must get contents: read'),
    ('the token gets every grant', CI, swap('permissions:\n  contents: read\n', 'permissions: write-all\n'), 'the token must get contents: read'),
    ('one more grant', CI, swap('permissions:\n  contents: read\n', 'permissions:\n  contents: read\n  pull-requests: write\n'), 'the token must get contents: read'),
    ('a grant for one job', CI, swap('    timeout-minutes: 15\n', '    timeout-minutes: 15\n    permissions:\n      contents: write\n'), 'the token must get contents: read'),
    ('no grant written (the default of the repository applies)', CI, swap('permissions:\n  contents: read\n\n', ''), 'the token must get contents: read'),
    ('the trigger that hands a fork the token', CI, swap('on:\n  pull_request:\n', 'on:\n  pull_request_target:\n'), 'pull_request_target runs with the token'),
    ('a run after a run of a fork', CI, swap('on:\n  pull_request:\n', 'on:\n  pull_request:\n  workflow_run:\n    workflows: [ci]\n'), 'workflow_run runs with the token'),
    ('a secret in a step', CI, swap('      - run: make check\n', '      - run: make check\n        env:\n          TOKEN: ${{ secrets.DEPLOY }}\n'), 'secrets reads a secret'),
    ("the owner's runner named in a comment", CI, add('# falls back to self-hosted when the queue is long\n'), 'self-hosted names a machine of the owner'),
    ("a second workflow on the owner's runner", '.github/workflows/other.yml', lambda t: 'name: other\non: push\npermissions:\n  contents: read\n\njobs:\n  a:\n    runs-on: [self-hosted]\n    steps:\n      - run: true\n', 'other.yml: a job must name one of'),
    ('a second workflow whose token is not limited', '.github/workflows/other.yaml', lambda t: 'name: other\non: push\njobs:\n  a:\n    runs-on: ubuntu-24.04\n    steps:\n      - run: true\n', 'other.yaml: the token must get contents: read'),
    ('no workflow', CI, None, 'no CI workflow'),
]


def main():
    files = subprocess.run(['git', '-C', str(ROOT), 'archive', 'HEAD'], capture_output=True, check=True).stdout
    wrong = 0
    for name, path, change, words in CASES:
        with tempfile.TemporaryDirectory() as tmp:
            subprocess.run(['tar', '-x', '-C', tmp], input=files, check=True)
            target = pathlib.Path(tmp) / path
            if change is None:
                target.unlink()
            else:
                target.write_text(change(target.read_text() if target.exists() else ''))
            done = subprocess.run([sys.executable, '-I', 'scripts/validate_bundle.py'], cwd=tmp, capture_output=True, text=True)
            said = (done.stderr.strip().splitlines() or done.stdout.strip().splitlines() or [''])[-1]
            if words is None:
                ok = done.returncode == 0
            else:
                ok = done.returncode != 0 and words in said
            wrong += not ok
            print(f"{'as expected' if ok else 'NOT AS EXPECTED'} | {name} | exit {done.returncode} | {said[:230]}")
    print(f'{len(CASES)} cases, {wrong} not as expected')
    return 1 if wrong else 0


if __name__ == '__main__':
    sys.exit(main())
