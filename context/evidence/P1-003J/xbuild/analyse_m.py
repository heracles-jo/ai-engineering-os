"""Section M of run.sh: what was sent and not answered under an older build, met by this build, and the way back."""
import glob
import hashlib
import json
import os
import re
import sys

R = sys.argv[1]  # the directory of the runs (run.sh: $XB_HOME/xbrun)
bad = runs = asked = 0


def expect(name, what, ok, more=""):
    global bad
    if not ok:
        bad += 1
        print(f"  FAIL {name}: {what} {more}")


def blob(text):
    raw = text.encode()
    return hashlib.sha1(b"blob %d\0" % len(raw) + raw).hexdigest()


def head(r):
    return dict((p, b) for b, p in re.findall(r"blob ([0-9a-f]{40})\t(\S+)", r["Heads"]["user"]))


def read(p):
    with open(p) as f:
        return f.read()


LAST = {"c.md": "USER edit after the sending\n", "late.md": "USER new after the sending\n"}
for o in ("main", "prev"):
    for s in ("unseen", "looked"):
        for w in ("never", "first-before", "last-before", "first-between", "last-between", "first-after", "last-after"):
            n = f"m-{o}-{s}-{w}"
            ps = sorted(glob.glob(f"{R}/{n}/result-*.json"), key=lambda p: int(re.search(r"result-(\d+)-", p).group(1)))
            rs = [json.load(open(p)) for p in ps]
            ref = [json.load(open(p)) for p in sorted(glob.glob(f"{R}/{n}-ref/result-*.json"))]
            runs += len(rs) + len(ref)
            expect(n, "the reference is there", [r["Do"] for r in ref] == ["write-unanswered", "take-over"])
            expect(n, "every run is there", [r["Do"] for r in rs] == ["write-unanswered", "take-over", "settle", "follow", "work", "follow", "work"], str([r["Do"] for r in rs]))
            if len(rs) != 7:
                continue
            wrote, took, settled = rs[:3]
            kept = read(f"{R}/{n}/kept.txt").strip()
            expect(n, "the older build of this branch left its sent.bundle, main has none", bool(kept) == (o == "prev"), kept)
            expect(n, "the record names what was sent and not answered", bool(wrote["Records"]["user"].get("proposed")), str(wrote["Records"]["user"].keys()))
            # the taking over: every look ends, what the user had last is the head, once; no file of the old form stays
            expect(n, "every look of this build ended", all(x == "ok" for x in took["Looks"]), str(took["Looks"]))
            expect(n, "nothing its user wrote is lost here", not took["UserLost"], str(took["UserLost"]))
            h = head(took)
            against = set(took["Records"]["user"].get("conflicts") or {}) - {"a.md"}
            by = set(ref[1]["Records"]["user"].get("conflicts") or {}) - {"a.md"} if len(ref) == 2 else set()
            expect(n, "no conflict that the older build, going on by itself, has not", against <= by, f"{against} {by}")
            for p, text in LAST.items():
                expect(n, f"what the user has last at {p} is here", took["Files"].get(f"personal/{p}") == text)
                expect(n, f"the head has it, or it is in conflict", h.get(p) == blob(text) or p in against, str(h))
            # Until round 26 this asked for the removal in the head of all of them, as 0adf45a had it. Since owner decision 44 a
            # removal of which no record says what became of the file waits where a file is held (mine.md here): so it is where no
            # revision came that has it: the date of main's record counts as unknown, and in that of the other build mine.md was
            # saved within the margin (ADR-037, rules 7 and 4). Then it is asked about, nothing goes out unasked, and the one command of its path ends it.
            l = took["Records"]["user"]
            if w == "never" or w.endswith("-after"):
                expect(n, "the removal is asked about, and is not in the head", "b.md" in h and list(l.get("uncertain") or {}) == ["b.md"] and (l.get("why") or {}).get("b.md") == "file.moved:mine.md", str((h, l.get("uncertain"), l.get("why"))))
                expect(n, "--mine ends it, and it is in the head", settled["Commands"].get("0 resolve --personal --mine b.md") == "ok" and "b.md" not in head(settled), str((settled["Commands"], head(settled))))
                asked += 1
            else:
                expect(n, "the removal is in the head, and nothing is asked", "b.md" not in h and not l.get("uncertain"), str((h, l.get("uncertain"))))
            expect(n, "the record is of version 3", took["Records"]["user"]["version"] == 3)
            expect(n, "no sent.bundle is left", "sent.bundle" not in took["StateFiles"]["user"], str(took["StateFiles"]))
            trees = [x.split()[1] for x in took["Commands"]["history"].split("\n")]
            twice = [t for t, u in zip(trees, trees[1:]) if t == u]
            expect(n, "no revision says what the one before it said", not twice, str(trees))
            before = len(wrote["Commands"].get("history", "").split("\n"))
            print(f"{n}: sent and not answered {wrote['Commands']['sent and not answered']}, landed {took['Commands'].get('landed', '-')}, "
                  f"revisions {before} -> {len(trees)}, sent by this build {len(took['Published'] or [])}, conflicts {sorted(took['Records']['user'].get('conflicts') or {})}; "
                  f"the older build by itself: revisions {len(ref[1]['Commands']['history'].split(chr(10)))}, sent {len(ref[1]['Published'] or [])}, conflicts {sorted(ref[1]['Records']['user'].get('conflicts') or {})}, lost {ref[1]['UserLost'] or []}")
            # the way back, and to this build again
            expect(n, "nothing is left of an application after the settling", not read(f"{R}/{n}/left.txt").strip(), read(f"{R}/{n}/left.txt"))
            l = settled["Records"]["user"]
            expect(n, "nothing waits after the settling", not (l.get("held") or l.get("conflicts") or l.get("uncertain")), str({k: l.get(k) for k in ("held", "conflicts", "uncertain")}))
            for r in rs[3:]:
                expect(n, f"{r['Do']} {r['Arg']}: every look ended", all(x == "ok" for x in r["Looks"]), str(r["Looks"]))
                expect(n, f"{r['Do']} {r['Arg']}: nothing its user wrote is lost", not r["UserLost"], str(r["UserLost"]))
            for r in (rs[4], rs[6]):
                expect(n, f"the user's work {r['Arg']} is one revision", len(r["Published"] or []) == 1, str(len(r["Published"] or [])))
                expect(n, f"the edit {r['Arg']} is in the head", head(r).get("c.md") == blob(f"USER edit, {r['Arg']}\n"), str(head(r)))
            expect(n, "what was moved aside is as it was", read(f"{R}/{n}/aside-before.txt") == read(f"{R}/{n}/aside-after.txt") and os.path.getsize(f"{R}/{n}/aside-before.txt") > 0)
print(f"asked about, and ended by one command: {asked} of 28 histories")
print(f"runs {runs}:", "FAILED" if bad else "all as expected", bad)
sys.exit(bad != 0)
