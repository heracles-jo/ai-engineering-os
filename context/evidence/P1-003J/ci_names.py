"""Which command of the macOS jobs runs which test of internal/worker/configsync, by the names.

usage: go test -list . ./internal/worker/configsync | python3 ci_names.py [ci.yml]
Reads the patterns and the `go test` steps from the workflow, holds every name from standard
input against them, and fails if a name is in no step or in more than one. The names below
that no test has are held against them too: a new test may have any name.
"""
import re, sys
from collections import Counter

MADE_UP = ["TestReport22New", "TestReport23New", "TestReport24New", "TestReport25New", "TestReport26New", "TestReport",
           "TestR0", "TestR1", "TestR19New", "TestR22New", "TestR23New", "TestR3New", "TestR99New", "TestRNew",
           "TestDecision39New", "TestDecision99New", "TestTheWalksNew", "TestWhatTheWalksNew", "TestANew", "TestMNew",
           "TestNNew", "TestZNew", "Test1", "Test_new", "Testé"]

text = open(sys.argv[1] if len(sys.argv) > 1 else ".github/workflows/ci.yml", encoding="utf-8").read()
env = dict(re.findall(r"^  ([A-Z_]+): (\^Test.*)$", text, re.M))
steps = re.findall(r"^      - run: (go test .*\./internal/worker/configsync)$", text, re.M)
filled = [re.sub(r"\$([A-Z_]+)", lambda m: env[m.group(1)], s) for s in steps]
picks = [(re.search(r'-run "([^"]*)"', s), re.search(r'-skip "([^"]*)"', s)) for s in filled]
names = [l.strip() for l in sys.stdin if l.startswith("Test")]
if not steps or not names:
    sys.exit("no step or no name")
bad, count = [], Counter()
for name in names + MADE_UP:
    into = [i for i, (run, skip) in enumerate(picks)
            if (not run or re.search(run.group(1), name)) and not (skip and re.search(skip.group(1), name))]
    if len(into) != 1:
        bad.append((name, into))
    if name in names:
        count.update(into)
for i, s in enumerate(steps):
    print("%5d  %s" % (count[i], s))
print("%d names of tests and %d made up; in no step or in more than one: %d" % (len(names), len(MADE_UP), len(bad)))
for name, into in bad:
    print("  ", name, "in", into or "none")
sys.exit(1 if bad else 0)
