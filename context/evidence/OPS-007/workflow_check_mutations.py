"""What the workflow check of scripts/validate_bundle.py refuses (ADR-032 decision 6).

Each case changes a copy of the repository's files as HEAD has them, runs
scripts/validate_bundle.py there and prints its exit status and the last line
it wrote. Two cases must pass: the first, which changes nothing, and 'a second workflow
that keeps every rule'. Every other case must be refused by the check it
names: a case that passes, or that fails with another message, makes this
script exit 1.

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
    ("the owner's runner, by the word", CI, swap('runs-on: ubuntu-24.04', 'runs-on: [self-hosted, linux, x64, aeos-linux]'), 'self-hosted names a machine of the owner'),
    ("the owner's runner, by its own label alone", CI, swap('runs-on: ubuntu-24.04', 'runs-on: aeos-linux'), 'a job must name one of'),
    ('a larger runner', CI, swap('runs-on: ubuntu-24.04', 'runs-on: ubuntu-24.04-16core'), 'a job must name one of'),
    ('a larger macOS runner', CI, swap('runs-on: macos-15', 'runs-on: macos-15-xlarge'), 'a job must name one of'),
    ('an Intel macOS runner', CI, swap('runs-on: macos-15', 'runs-on: macos-15-intel'), 'a job must name one of'),
    ('a runner from a variable', CI, swap('runs-on: ubuntu-24.04', 'runs-on: ${{ vars.RUNNER }}'), 'a job must name one of'),
    ('a hosted runner and the owner\'s, as a list', CI, swap('runs-on: ubuntu-24.04', 'runs-on: [ubuntu-24.04, self-hosted]'), 'self-hosted names a machine of the owner'),
    ('two runners as a list', CI, swap('runs-on: ubuntu-24.04', 'runs-on: [ubuntu-24.04, macos-15]'), 'a job must name one of'),
    ('the right runner in quotes (refused: one way of writing)', CI, swap('runs-on: ubuntu-24.04', 'runs-on: "ubuntu-24.04"'), 'a job must name one of'),
    ('a runner group', CI, swap('runs-on: ubuntu-24.04', 'runs-on:\n      group: big'), 'a job must begin with'),
    ('a runner that goes on in the next line', CI, swap('runs-on: macos-15\n', 'runs-on: macos-15\n      -xlarge\n'), 'a job must begin with'),
    ('a key of the job before its name', CI, swap('  linux:\n    name:', '  linux:\n    if: true\n    name:'), 'a job must begin with'),
    ('the macOS job moved to Linux', CI, swap('runs-on: macos-15', 'runs-on: ubuntu-24.04'), 'macos-15 for this one'),
    ('a Linux job moved to macOS', CI, swap('runs-on: ubuntu-24.04', 'runs-on: macos-15'), 'ubuntu-24.04 for this one'),
    ('a job whose name says no platform', CI, swap('name: linux amd64 (e2e)', 'name: browser'), 'the name of a job must begin with'),
    ('a job that a required check is tied to, renamed', CI, swap('name: macos arm64 (go)', 'name: macos arm64 (go checks)'), 'must exist under these names'),
    ('a whole job handed to a workflow of another repository', CI, add('\n  other:\n    name: linux amd64 (other)\n    uses: octo/repo/.github/workflows/x.yml@3d3c42e5aac5ba805825da76410c181273ba90b1 # v1.0.0\n'), 'runs-on must be written once in each job'),
    ('the right runner with a note after it', CI, swap('runs-on: ubuntu-24.04', 'runs-on: ubuntu-24.04 # for now'), 'a job must name one of'),
    ('the word in a comment', CI, add('# runs-on is set above\n'), 'runs-on must be written once in each job'),
    ('the key of the runner spelled another way', CI, lambda t: t.replace('runs-on:', 'runs_on:'), 'runs-on must be written once in each job'),
    ('no job', CI, lambda t: t.split('\njobs:\n')[0] + '\njobs:\n# none\n', 'no job'),
    ('no jobs, and text that looks like one', CI, lambda t: t.split('\njobs:\n')[0].replace('env:\n', 'env:\n  NOTE: |\n    runs-on: ubuntu-24.04\n') + '\n', 'jobs: must be written once'),
    ('a key at the left edge that a workflow does not have', CI, swap('\njobs:\n', '\nextra:\n  a: 1\n\njobs:\n'), 'a line at the left edge'),
    ('a key after the jobs', CI, add('env2:\n  A: "1"\n'), 'a line at the left edge'),
    ('a tab', CI, swap('    steps:\n', '    steps:\t\n'), 'a tab or a carriage return'),
    ('a step that may fail', CI, swap('      - run: make check\n', '      - run: make check\n        continue-on-error: true\n'), 'continue-on-error lets a failed check pass'),
    ('an action by tag', CI, swap(CHECKOUT, 'actions/checkout@v7'), 'an action must be pinned'),
    ('an action by a short commit id', CI, swap(CHECKOUT, 'actions/checkout@3d3c42e # v7.0.1'), 'an action must be pinned'),
    ('an action by commit id without its release', CI, swap(CHECKOUT, 'actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1'), 'an action must be pinned'),
    ('an action by branch', CI, swap(CHECKOUT, 'actions/checkout@main # v7.0.1'), 'an action must be pinned'),
    ('an action of this repository', CI, swap(CHECKOUT, './.github/actions/setup'), 'an action must be pinned'),
    ('an image as an action', CI, swap(CHECKOUT, 'docker://alpine:3'), 'an action must be pinned'),
    ('uses: in a comment', CI, add('# uses: nothing\n'), 'uses may be written in the line of a step alone'),
    ('an action by tag, the key with a space before the colon', CI, swap('- uses: ' + CHECKOUT, '- uses : actions/checkout@v7'), 'uses may be written in the line of a step alone'),
    ('an action by tag, the key in quotes', CI, swap('- uses: ' + CHECKOUT, '- "uses": actions/checkout@v7'), 'uses may be written in the line of a step alone'),
    ('an action by tag, the key in capitals', CI, swap('- uses: ' + CHECKOUT, '- USES: actions/checkout@v7'), 'uses may be written in the line of a step alone'),
    ('an action of this repository, written like a pinned one', CI, swap(CHECKOUT, './actions/setup@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1'), 'an action must be pinned'),
    ('an action above this repository, written like a pinned one', CI, swap(CHECKOUT, '../other/setup@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1'), 'an action must be pinned'),
    ('the token may change the contents', CI, swap('permissions:\n  contents: read\n', 'permissions:\n  contents: write\n'), 'the token must get contents: read'),
    ('the token gets every grant', CI, swap('permissions:\n  contents: read\n', 'permissions: write-all\n'), 'the token must get contents: read'),
    ('one more grant', CI, swap('permissions:\n  contents: read\n', 'permissions:\n  contents: read\n  pull-requests: write\n'), 'the token must get contents: read'),
    ('one more grant after an empty line', CI, swap('permissions:\n  contents: read\n\n', 'permissions:\n  contents: read\n\n  issues: read\n\n'), 'the token must get contents: read'),
    ('one more grant after two empty lines', CI, swap('permissions:\n  contents: read\n\n', 'permissions:\n  contents: read\n\n\n  issues: read\n\n'), 'the token must get contents: read'),
    ('one more grant after a comment', CI, swap('permissions:\n  contents: read\n\n', 'permissions:\n  contents: read\n  # and\n  issues: read\n\n'), 'the token must get contents: read'),
    ('one more grant after a comment at the left edge', CI, swap('permissions:\n  contents: read\n\n', 'permissions:\n  contents: read\n\n# more grants\n  actions: write\n\n'), 'the token must get contents: read'),
    ('one more grant after an empty comment at the left edge', CI, swap('permissions:\n  contents: read\n\n', 'permissions:\n  contents: read\n\n#\n  id-token: write\n\n'), 'the token must get contents: read'),
    ('a comment at the left edge after the grant, nothing more', CI, swap('permissions:\n  contents: read\n\n', 'permissions:\n  contents: read\n\n# only a remark\n'), 'the token must get contents: read'),
    ('the grant inside a quoted name that runs on', CI, lambda t: swap('permissions:\n  contents: read\n\n', 'permissions:\n  contents: read\n\nconcurrency: x"\n\n')(swap('name: ci\n', 'name: "ci\n')(t)), 'a quoted value must end on its own line'),
    ('the grant inside a single-quoted name that runs on', CI, lambda t: swap('permissions:\n  contents: read\n\n', "permissions:\n  contents: read\n\nconcurrency: x'\n\n")(swap('name: ci\n', "name: 'ci\n")(t)), 'a quoted value must end on its own line'),
    ('a quoted name that runs on behind an escaped quote', CI, lambda t: swap('permissions:\n  contents: read\n\n', 'permissions:\n  contents: read\n\nconcurrency: x"\n\n')(swap('name: ci\n', 'name: "ci\\"\n')(t)), 'a quoted value must end on its own line'),
    ('the grant in capitals', CI, swap('permissions:\n  contents: read\n', 'Permissions:\n  contents: read\n'), 'a line at the left edge'),
    ('a grant for one job', CI, swap('    timeout-minutes: 15\n', '    timeout-minutes: 15\n    permissions:\n      contents: write\n'), 'the token must get contents: read'),
    ('no grant written (the default of the repository applies)', CI, swap('permissions:\n  contents: read\n\n', ''), 'the token must get contents: read'),
    ('the trigger that hands a fork the token', CI, swap('on:\n  pull_request:\n', 'on:\n  pull_request_target:\n'), 'pull_request_target runs with the token'),
    ('a run after a run of a fork', CI, swap('on:\n  pull_request:\n', 'on:\n  pull_request:\n  workflow_run:\n    workflows: [ci]\n'), 'workflow_run runs with the token'),
    ('a secret in a step', CI, swap('      - run: make check\n', '      - run: make check\n        env:\n          TOKEN: ${{ secrets.DEPLOY }}\n'), 'secrets reads a secret'),
    ('a secret in a step, the context in capitals', CI, swap('      - run: make check\n', '      - run: make check\n        env:\n          TOKEN: ${{ SECRETS.DEPLOY }}\n'), 'secrets reads a secret'),
    ('a step that may fail, the key in capitals', CI, swap('      - run: make check\n', '      - run: make check\n        Continue-On-Error: true\n'), 'continue-on-error lets a failed check pass'),
    ("the owner's runner named in a comment, in capitals", CI, add('# falls back to Self-Hosted when the queue is long\n'), 'self-hosted names a machine of the owner'),
    ("the owner's runner named in a comment", CI, add('# falls back to self-hosted when the queue is long\n'), 'self-hosted names a machine of the owner'),
    ("a second workflow on the owner's runner", '.github/workflows/other.yml', lambda t: 'name: other\non: push\npermissions:\n  contents: read\n\njobs:\n  a:\n    name: linux amd64 (other)\n    runs-on: [self-hosted]\n    steps:\n      - run: true\n', 'other.yml: self-hosted names a machine of the owner'),
    ('a second workflow on a larger runner', '.github/workflows/other.yml', lambda t: 'name: other\non: push\npermissions:\n  contents: read\n\njobs:\n  a:\n    name: linux amd64 (other)\n    runs-on: ubuntu-24.04-16core\n    steps:\n      - run: true\n', 'other.yml: a job must name one of'),
    ('a second workflow whose token is not limited', '.github/workflows/other.yaml', lambda t: 'name: other\non: push\njobs:\n  a:\n    name: linux amd64 (other)\n    runs-on: ubuntu-24.04\n    steps:\n      - run: true\n', 'other.yaml: the token must get contents: read'),
    ('a second workflow that keeps every rule', '.github/workflows/other.yml', lambda t: 'name: other\non: push\npermissions:\n  contents: read\n\njobs:\n  a:\n    name: linux amd64 (other)\n    runs-on: ubuntu-24.04\n    steps:\n      - run: true\n', None),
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
