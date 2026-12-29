"""Section L of run.sh: two builds of this branch, whose records have the same version, take over from each other."""
import glob
import hashlib
import json
import re
import sys

R = sys.argv[1]  # the directory of the runs (run.sh: $XB_HOME/xbrun)
bad = runs = twins = 0


def expect(name, what, ok, more=""):
    global bad
    if not ok:
        bad += 1
        print(f"  FAIL {name}: {what} {more}")


def results(name):
    ps = sorted(glob.glob(f"{R}/{name}/result-*.json"), key=lambda p: int(re.search(r"result-(\d+)-", p).group(1)))
    return [dict(json.load(open(p)), build=re.search(r"result-\d+-(new|prev)_", p).group(1)) for p in ps]


def blob(text):
    """The id git gives a file with this text: what is published is told by the lists of the heads, which name ids."""
    raw = text.encode()
    return hashlib.sha1(b"blob %d\0" % len(raw) + raw).hexdigest()


for o in ("new", "prev"):
    for i in ("quiet", "8", "16", "24", "33", "40", "50", "60"):
        n = f"l-{o}-{i}"
        rs = results(n)
        expect(n, "every run is there", len(rs) == (5 if i == "quiet" else 4), str(len(rs)))
        sent, held = set(), set()
        for k, r in enumerate(rs):
            runs += 1
            step = f"{k} {r['build']} {r['Do']} {r['Arg']}"
            rec = r["Records"]["user"]
            sent |= set(re.findall(r"blob ([0-9a-f]{40})", r["Heads"]["user"]))
            if k == 0:
                held = set(rec.get("held") or {})
                continue
            expect(n, f"{step}: every look ended", all(x == "ok" for x in r["Looks"]), str(r["Looks"]))
            expect(n, f"{step}: the version of the record", rec["version"] == 3, str(rec["version"]))
            expect(n, f"{step}: no journal is left", not any(r["Journals"].values()), str(r["Journals"]))
            expect(n, f"{step}: nothing its user wrote is lost", not r["UserLost"], str(r["UserLost"]))
            now = set(rec.get("held") or {})
            if r["Arg"] == "plant-twin" and r["Files"].get("personal/MINE.md") and r["Files"].get("personal/mine.md"):
                twins += 1
                expect(n, f"{step}: both cases are held (the twin is made while no Worker runs)", now == {"MINE.md", "mine.md"}, str(now))
            expect(n, f"{step}: what was held still is", held <= now, f"{held} {now}")
            held |= now
            expect(n, f"{step}: what is held was not sent", blob("USER was here before the Worker\n") not in sent and blob("USER twin of what is held\n") not in sent, str(sorted(sent)))
        if rs:
            last = rs[-1]
            expect(n, "an ordinary edit goes out at the end", blob("USER edit, over\n") in last["Heads"]["user"], last["Heads"]["user"])
            print(f"{n}: held at the end {sorted(held)}; published by the last {len(last['Published'] or [])}")
print(f"runs {runs}, with both cases of a name {twins}:", "FAILED" if bad else "all as expected", bad)
sys.exit(bad != 0)
