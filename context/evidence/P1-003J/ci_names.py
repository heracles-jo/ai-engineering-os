"""Which command of CI runs which test of internal/worker/configsync, by the names, on macOS and on Linux.

usage: go test -list . ./internal/worker/configsync | python3 ci_names.py [ci.yml [go-test.sh]]
Reads the patterns and the `go test` steps of the macOS jobs from the workflow, and the commands of
the Linux jobs (go, web, docs and integration) from scripts/go-test.sh, holds every name from
standard input against them, and fails if a name is in no command of a place or in more than one.
The names below that no test has are held against them too: a new test may have any name. It tells
for each place how many tests it runs, and a checksum of their names.
"""
import hashlib, re, sys
from collections import Counter

MADE_UP = ["TestReport22New", "TestReport23New", "TestReport24New", "TestReport25New", "TestReport26New", "TestReport27New", "TestReport",
           "TestR0", "TestR1", "TestR19New", "TestR22New", "TestR23New", "TestR3New", "TestR99New", "TestRNew",
           "TestDecision39New", "TestDecision99New", "TestTheWalksNew", "TestWhatTheWalksNew", "TestANew", "TestMNew",
           "TestNNew", "TestZNew", "Test1", "Test_new", "Testé"]

workflow = sys.argv[1] if len(sys.argv) > 1 else ".github/workflows/ci.yml"
script = sys.argv[2] if len(sys.argv) > 2 else "scripts/go-test.sh"
text = open(workflow, encoding="utf-8").read()
env = dict(re.findall(r"^  ([A-Z_]+): (\^Test.*)$", text, re.M))
steps = re.findall(r"^      - run: (go test .*\./internal/worker/configsync)$", text, re.M)
# The script's commands for that package: `run <flags of the caller> -run "$FIRST" "./$APART"`, in the order
# of the script, and every one that names it: a command that is not understood is no command less.
lines = open(script, encoding="utf-8").read()
own = dict(re.findall(r"^([A-Z]+)='(\^Test[^']*)'$", lines, re.M))
parts = re.findall(r'^  run \S+ ((?:-(?:run|skip) "[^"]*" ?)+) ?"\./\$APART"$', lines, re.M)
if len(parts) != len(re.findall(r'^ *(?:\[.*\] *\|\| *)?run .*\$APART', lines, re.M)):
    sys.exit("a command of the script is not understood")
names = [l.strip() for l in sys.stdin if l.startswith("Test")]
if not steps or not names or not own or not parts:
    sys.exit("no step, no command or no name")
places = {
    "macOS, the three jobs": [re.sub(r"\$([A-Z_]+)", lambda m: env[m.group(1)], s) for s in steps],
    "Linux, each of the two jobs": ["go test %s" % re.sub(r"\$([A-Z]+)", lambda m: own[m.group(1)], p.strip()) for p in parts],
}
red = False
for place, commands in places.items():
    picks = [(re.search(r'-run "([^"]*)"', s), re.search(r'-skip "([^"]*)"', s)) for s in commands]
    bad, count, ran = [], Counter(), []
    for name in names + MADE_UP:
        into = [i for i, (run, skip) in enumerate(picks)
                if (not run or re.search(run.group(1), name)) and not (skip and re.search(skip.group(1), name))]
        if len(into) != 1:
            bad.append((name, into))
        if name in names:
            count.update(into)
            ran += [name] * len(into)
    print(place)
    for i, s in enumerate(commands):
        print("%5d  %s" % (count[i], s))
    print("%d names of tests and %d made up; in no command or in more than one: %d; the names run: %d, sha256 %s" % (
        len(names), len(MADE_UP), len(bad), len(ran), hashlib.sha256("\n".join(sorted(ran)).encode()).hexdigest()[:16]))
    for name, into in bad:
        print("  ", name, "in", into or "none")
    red = red or bool(bad)
sys.exit(1 if red else 0)
