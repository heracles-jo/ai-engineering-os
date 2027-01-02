"""Section K of run.sh: the way back to the build of main as RECOVERY has it, and the return."""
import glob
import hashlib
import json
import os
import re
import sys

R = sys.argv[1]  # the directory of the runs (run.sh: $XB_HOME/xbrun)
bad = 0


def results(name):
    ps = sorted(glob.glob(f"{R}/{name}/result-*.json"), key=lambda p: int(re.search(r"result-(\d+)-", p).group(1)))
    return [json.load(open(p)) for p in ps]


def head(r, kind):
    """the paths and the blobs of the revision the Control Plane has, but for its manifest, which is never on the disk"""
    out = {}
    for line in r["Heads"].get(kind, "").splitlines()[1:]:
        meta, p = line.split("\t")
        if not p.startswith(".aeos/"):
            out[p] = meta.split()[2]
    return out


def blob(text):
    raw = text.encode()
    return hashlib.sha1(b"blob %d\0" % len(raw) + raw).hexdigest()


def here(r, scope):
    return {p.split("/", 1)[1]: blob(c) for p, c in r["Files"].items() if p.startswith(scope + "/") and "/.aeos-" not in p}


def expect(name, what, ok, more=""):
    global bad
    if not ok:
        bad += 1
        print(f"  FAIL {name}: {what} {more}")


for v in ("up", "back"):
    for i in ("quiet", "8", "16", "33", "40", "50", "60"):
        n = f"k-{v}-{i}"
        rs = results(n)
        if len(rs) != 6:
            expect(n, "six runs", False, str(len(rs)))
            continue
        begun, settled, main1, main2, new1, new2 = rs
        rec = settled["Records"]
        expect(n, "nothing waits after it was settled", not any(rec[k].get(f) for k in rec for f in ("uncertain", "conflicts", "held")), str({k: {f: rec[k].get(f) for f in ("uncertain", "conflicts", "held")} for k in rec}))
        expect(n, "no journal and no .aeos-tmp is left", open(f"{R}/{n}/left.txt").read() == "", open(f"{R}/{n}/left.txt").read())
        expect(n, "all of personal is published before the build is changed", head(settled, "user") == here(settled, "personal"))
        expect(n, "every command was done", all(x.endswith("ok") for x in settled["Commands"].values()), str(settled["Commands"]))
        published = set(head(settled, "user").values())  # what a later revision replaces is in the history
        for r, who, version in ((main1, "main", 2), (main2, "main", 2), (new1, "this build", 3), (new2, "this build", 3)):
            step = f"{who} {r['Do']}"
            expect(n, f"{step}: every look ended", all(x == "ok" for x in r["Looks"]), str(r["Looks"]))
            expect(n, f"{step}: the version of both records", all(r["Records"][k]["version"] == version for k in ("user", "tenant")), str({k: r["Records"][k]["version"] for k in r["Records"]}))
            expect(n, f"{step}: personal is the head", head(r, "user") == here(r, "personal"), str((head(r, "user"), here(r, "personal"))))
            expect(n, f"{step}: shared is as before or the head", head(r, "tenant").items() <= here(r, "shared").items() or v == "back" and who != "main", str((head(r, "tenant"), here(r, "shared"))))
            lost = [c for c in r["UserLost"] or [] if blob(c + "\n") not in published]
            expect(n, f"{step}: no content of the user is lost that was never published", not lost, str(lost))
            published |= set(head(r, "user").values())
            expect(n, f"{step}: published {'something' if r['Do'] == 'work' else 'nothing'}", bool(r["Published"]) == (r["Do"] == "work"), str(r["Published"]))
        same = open(f"{R}/{n}/aside-before.txt").read() == open(f"{R}/{n}/aside-after.txt").read()
        expect(n, "what was moved aside is byte for byte what it was", same)
        asked = sorted(set(re.sub(r"^\d+ ", "", c) for c in settled["Commands"]))
        print(f"{n}: journal at the start {'yes' if any(begun['Journals'].values()) else 'no'}; answered {asked}; published by main {len(main2['Published'])}, by this build after {len(new2['Published'])}; aside unchanged {same}")
print("FAILED" if bad else "all as expected", bad)
sys.exit(bad != 0)
