#!/usr/bin/env python3
"""The times of one CI run: of each job against its limit and against what was expected, and of each
Go package against the ten minutes that Go gives it, which is another limit (owner decision 43, 2).

  python3 ci_times.py <run id> [<job>=<seconds expected, or from-to> ...]

It only reads, with the gh of whoever runs it. A job that was not successful is shown as such: its
time is no measurement of the tests. A package that ran in more than one job is shown for each."""
import datetime
import json
import pathlib
import re
import subprocess
import sys

GO_LIMIT = 600  # seconds, `go test` without -timeout, for one package
NEAR = 0.8  # of GO_LIMIT: to be looked at by itself, not to be covered by the job's limit


def gh(*args):
    return subprocess.run(["gh", *args], check=True, capture_output=True, text=True).stdout


def limits():
    """What ci.yml of this tree gives each job, by its name."""
    text = (pathlib.Path(__file__).resolve().parents[3] / ".github/workflows/ci.yml").read_text(encoding="utf-8")
    return {n: int(m) for n, m in re.findall(r"^    name: (.+)\n(?:(?!^    timeout-minutes:|^  \S).*\n)*^    timeout-minutes: (\d+)", text, re.M)}


def clock(seconds):
    return "%dm%02ds" % divmod(round(seconds), 60)


def main():
    run, expected = sys.argv[1], dict(a.rsplit("=", 1) for a in sys.argv[2:])
    view = json.loads(gh("run", "view", run, "--json", "headSha,attempt,jobs"))
    print("run %s, attempt %d, commit %s" % (run, view["attempt"], view["headSha"]))
    if view["attempt"] != 1:
        print("NOT the first attempt: what failed before is to be told as well")
    known, packages, stopped = limits(), [], []
    print("\n| job | result | took | expected | limit | of the limit |\n|---|---|---|---|---|---|")
    for job in sorted(view["jobs"], key=lambda j: j["name"]):
        took = "-"
        limit = known.get(job["name"])
        share = "-"
        if job["conclusion"] and job["conclusion"] != "skipped":
            began, ended = (datetime.datetime.fromisoformat(job[k].replace("Z", "+00:00")) for k in ("startedAt", "completedAt"))
            seconds = (ended - began).total_seconds()
            took = clock(seconds)
            if limit:
                share = "%d%%" % (100 * seconds / 60 / limit) + (" MORE THAN HALF" if seconds * 2 > limit * 60 else "")
        hoped = "-".join(clock(int(s)) for s in expected.get(job["name"], "").split("-") if s) or "-"
        print("| %s | %s | %s | %s | %s | %s |" % (job["name"], job["conclusion"] or job["status"], took, hoped, "%d min" % limit if limit else "?", share))
        if job["conclusion"] in ("success", "failure", "cancelled"):
            log = gh("run", "view", run, "--job", str(job["databaseId"]), "--log")
            for verdict, name, s in re.findall(r"\b(ok|FAIL)\s+\S*?/((?:internal|cmd|db|web|tools)\S*)\s+([\d.]+)s", log):
                packages.append((float(s), name, job["name"], verdict))
            stopped += ["%s: %s" % (job["name"], line) for line in re.findall(r"panic: test timed out after \S+", log)]
    for line in stopped:  # Go's own limit, not the job's; the package is in the table below
        print("\n" + line)
    print("\n| Go package | job | result | took | of Go's 10 minutes |\n|---|---|---|---|---|")
    for s, name, job, verdict in sorted(packages, reverse=True):
        if s >= 10 or verdict != "ok":
            print("| %s | %s | %s | %s | %d%%%s |" % (name, job, verdict, clock(s), 100 * s / GO_LIMIT, " NEAR" if s >= NEAR * GO_LIMIT else ""))
    if not packages:
        print("| no package's time was found in the logs | | | | |")


if __name__ == "__main__":
    main()
