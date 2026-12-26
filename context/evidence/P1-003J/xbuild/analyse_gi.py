import glob
import json
import os
import re
import sys

R = sys.argv[1]  # the directory of the runs (run.sh: $XB_HOME/xbrun)
verbose = len(sys.argv) > 2


def results(name):
    out = []
    for p in sorted(glob.glob(f"{R}/{name}/result-*.json"), key=lambda p: int(re.search(r"result-(\d+)-", p).group(1))):
        r = json.load(open(p))
        r["_file"] = os.path.basename(p)
        out.append(r)
    return out


def g(r, k, d=None):
    v = r.get(k)
    return d if v is None else v


def ver(r, kind="user"):
    rec = g(r, "Records", {}).get(kind)
    return None if rec is None else rec.get("version")


def jver(r, kind="user"):
    j = g(r, "Journals", {}).get(kind)
    return None if j is None else j.get("version")


def unc(r, kind="user"):
    rec = g(r, "Records", {}).get(kind) or {}
    return sorted((rec.get("uncertain") or {}).keys())


def short(xs, n=110):
    return sorted(set(x[:n] for x in xs))


print("== G. the upgrade stopped dead at each step (main's journal v1, the user saved after main's stop)")
for i in (13, 16):
    kinds = {}
    n = 0
    bad = 0
    while True:
        rs = results(f"mx3-{i}-{n}")
        if len(rs) < 2:
            break
        w, c = rs[0], rs[1]
        if not g(c, "Crashed", False):
            break
        if len(rs) < 4:
            print(f"  main stop {i}, upgrade stop {n}: missing ({len(rs)})")
            bad += 1
            n += 1
            continue
        m, f = rs[2], rs[3]
        step = g(c, "Asked", ["?"])[-1]
        step = re.sub(r"\d{15,}", "<t>", step)
        main_changed = g(m, "StateChanged", []) + g(m, "SyncChanged", [])
        main_looks = tuple(short(g(m, "Looks", []), 80))
        ok = jver(f) is None and all(x == "ok" for x in g(f, "Looks", [])[-2:]) and not g(f, "UserLost", []) and not g(m, "UserLost", []) and not g(c, "UserLost", [])
        key = (ver(c), jver(c), main_looks, bool(main_changed), len(g(m, "Published", [])), ok)
        kinds.setdefault(key, []).append(f"{n}:{step}")
        if verbose or not ok:
            print(f"  main stop {i}, upgrade stop {n} ({step}): record v{ver(c)} journal v{jver(c)} | main: looks={main_looks} changed={main_changed} published={len(g(m,'Published',[]))} lost={g(m,'UserLost',[])} | then this build: looks={short(g(f,'Looks',[]),60)} journal={jver(f)} lost={g(f,'UserLost',[])} unc={unc(f)}")
        n += 1
    print(f"  main stopped at step {i}: {n} stops of the upgrade")
    for key, steps in kinds.items():
        print(f"    {len(steps):2} stops: record v{key[0]} journal v{key[1]} | main: looks={key[2]} changed anything={key[3]} published={key[4]} | no user content lost anywhere and this build then ends it={key[5]}")
        print("       ", steps if verbose else steps[:6])

print("== H. this build's kept directory and the other builds")
for name in ("nq5", "mq6", "nq7"):
    rs = results(name)
    if len(rs) < 2:
        print(f"  {name}: missing")
        continue
    m = rs[1]
    kept = {p: c for p, c in m["Files"].items() if ".aeos-kept" in p}
    print(f"  {name} ({m['_file']}): looks={short(g(m,'Looks',[]),70)} published={len(g(m,'Published',[]))} lost={g(m,'UserLost',[])}")
    print(f"     kept files after={kept}")
    print(f"     sync changed={g(m,'SyncChanged',[])}")
    rec = m["Records"].get("user") or {}
    print(f"     record: held={rec.get('held')} why={rec.get('why')} unsynced={rec.get('unsynced')} pending={rec.get('pending')} conflicts={sorted((rec.get('conflicts') or {}).keys())}")
    print(f"     heads={json.dumps(m.get('Heads'), ensure_ascii=False)[:500]}")

print("== I. development builds of this branch")
for c, steps in (("86c0978", range(8, 49, 4)), ("d02c806", range(8, 49, 4))):
    kinds = {}
    for i in steps:
        rs = results(f"dj-{c}-{i}")
        if len(rs) < 3:
            print(f"  {c} step {i}: missing ({len(rs)})")
            continue
        w, r1, r2 = rs
        if jver(w) is None:
            kinds.setdefault(("no journal was left at that stop",), []).append(i)
            continue
        key = (ver(w), jver(w), tuple(short(g(r1, "Looks", []), 90)), tuple(g(r1, "StateChanged", [])), tuple(g(r1, "SyncChanged", [])), len(g(r1, "Published", [])), tuple(sorted(set(v[:70] for v in g(r1, "Commands", {}).values()))), tuple(g(r2, "StateChanged", [])), tuple(g(r2, "SyncChanged", [])), tuple(g(r1, "UserLost", []) + g(r2, "UserLost", [])))
        kinds.setdefault(key, []).append(i)
    print(f"  {c}:")
    for key, st in kinds.items():
        print(f"    stops {st}: {key}")
for c, steps in (("a47726a", range(7, 62, 3)), ("ad319a7", range(7, 62, 3)), ("ea32584", range(7, 62, 3)), ("851c537", range(7, 64)), ("9a1f65f", range(7, 64))):
    for v in ("", "-saved"):
        kinds = {}
        cells = 0
        for i in steps:
            rs = results(f"dj{v}-{c}-{i}")
            if len(rs) < 2:
                if rs and not g(rs[0], "Crashed", False):
                    continue
                print(f"  {c}{v} step {i}: missing ({len(rs)})")
                continue
            w, f = rs
            if not g(w, "Crashed", False):
                continue
            cells += 1
            looks = g(f, "Looks", [])
            key = (ver(w), jver(w), ver(f), jver(f), tuple(short(looks, 100)) if any(x != "ok" for x in looks) else ("ok",), tuple(g(f, "UserLost", [])))
            kinds.setdefault(key, []).append((i, unc(f)))
        print(f"  {c}{v}: {cells} stops")
        for key, st in kinds.items():
            print(f"    {len(st)} stops: record v{key[0]} journal v{key[1]} -> after this build: record v{key[2]} journal {key[3]} looks={key[4]} user content lost={list(key[5])}")
            if verbose:
                print("       ", st)
    rs = results(f"dq-{c}")
    if len(rs) >= 2:
        w, f = rs
        print(f"  {c} at rest: record v{ver(w)} uncertain {unc(w)}/{unc(w,'tenant')} keys={sorted(w['Records']['user'].keys())}")
        print(f"     this build: looks={short(g(f,'Looks',[]),160)} record v{ver(f)} uncertain {unc(f)}/{unc(f,'tenant')} lost={g(f,'UserLost',[])} published={len(g(f,'Published',[]))} state changed={g(f,'StateChanged',[])}")
