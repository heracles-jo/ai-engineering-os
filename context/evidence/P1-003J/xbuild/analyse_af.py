import glob
import json
import os
import re
import sys

R = sys.argv[1]  # the directory of the runs (run.sh: $XB_HOME/xbrun)


def results(name):
    out = []
    for p in sorted(glob.glob(f"{R}/{name}/result-*.json"), key=lambda p: int(re.search(r"result-(\d+)-", p).group(1))):
        r = json.load(open(p))
        r["_file"] = os.path.basename(p)
        r["_build"] = "main" if "main_" in p else "new"
        out.append(r)
    return out


def g(r, k, d=None):
    v = r.get(k)
    return d if v is None else v


def vis(files):
    """the user-visible files: outside the Worker's own names"""
    return {p: c for p, c in files.items() if "/.aeos-" not in p}


def hidden(files):
    return sorted(p for p in files if "/.aeos-tmp" in p or "/.aeos-kept" in p)


def ver(r, kind):
    rec = g(r, "Records", {}).get(kind)
    return None if rec is None else rec.get("version")


def jver(r, kind):
    j = g(r, "Journals", {}).get(kind)
    return None if j is None else j.get("version")


def line(*a):
    print(*a)


verbose = len(sys.argv) > 2

# ---------------------------------------------------------------- A
line("== A. upgrade at rest (main's record v2 -> this build)")
a, b = results("mq-a"), results("mq-b")
w, ma, nb = b[0], a[-1], b[-1]
old = w["Records"]
for kind in ("user", "tenant"):
    o, n, m = old[kind], nb["Records"][kind], ma["Records"][kind]
    line(f"  {kind}: version {o['version']} -> new {n['version']} (main's own continuation stays {m['version']})")
    for k in sorted(set(o) | set(n) | set(m)):
        if k == "version":
            continue
        if n.get(k) != m.get(k):
            line(f"    differs from main's continuation: {k}: new={json.dumps(n.get(k), ensure_ascii=False)[:300]} main={json.dumps(m.get(k), ensure_ascii=False)[:300]}")
    gone = [k for k in o if k not in n and k in m]
    line(f"    entries main keeps and this build dropped: {gone}")
line("  looks:", g(nb, "Looks"), "| main:", g(ma, "Looks"))
line("  files equal to main's continuation:", vis(nb["Files"]) == vis(ma["Files"]), "| hidden:", hidden(nb["Files"]), hidden(ma["Files"]))
line("  heads equal:", nb["Heads"] == ma["Heads"], "| published new/main:", len(g(nb, "Published", [])), len(g(ma, "Published", [])))
line("  user content lost new/main:", g(nb, "UserLost", []), g(ma, "UserLost", []))
line("  state files new:", nb["StateFiles"])
if verbose:
    line(json.dumps(nb["Records"]["user"], ensure_ascii=False)[:2500])
    line(json.dumps(nb["Heads"], ensure_ascii=False))
    line(json.dumps(sorted(vis(nb["Files"]).items()), ensure_ascii=False))

# ---------------------------------------------------------------- B
for v in ("", "-saved"):
    line(f"== B. main stopped in an application{' and the user saved after the stop' if v else ''} (journal v1 -> this build)")
    for i in range(7, 18):
        a, b = results(f"mj{v}-{i}-a"), results(f"mj{v}-{i}-b")
        if not a or not b:
            line(f"  step {i}: missing")
            continue
        wa, ma, nb = a[0], a[-1], b[-1]
        step = g(wa, "Asked", ["?"])[-1]
        jleft_before = jver(b[0], "user")
        same = vis(nb["Files"]) == vis(ma["Files"])
        line(f"  step {i:2} ({step:16}) journal before: v{jleft_before} | new: looks={[x[:40] for x in g(nb,'Looks',[])]} journal after={jver(nb,'user')} record v{ver(nb,'user')} lost={g(nb,'UserLost',[])} hidden={len(hidden(nb['Files']))} unc={sorted((nb['Records']['user'].get('uncertain') or {}).keys())} | main: journal after={jver(ma,'user')} lost={g(ma,'UserLost',[])} | visible files equal={same}")
        if verbose and not same:
            line("      new :", json.dumps(sorted(vis(nb["Files"]).items()), ensure_ascii=False))
            line("      main:", json.dumps(sorted(vis(ma["Files"]).items()), ensure_ascii=False))
            line("      new hidden:", json.dumps({p: nb["Files"][p] for p in hidden(nb["Files"])}, ensure_ascii=False))

# ---------------------------------------------------------------- C
line("== C. the upgrade stopped: main's journal v1 beside this build's record, then main, then this build again")
for i in (10, 13, 16):
    rs = results(f"mx-{i}")
    if len(rs) < 4:
        line(f"  step {i}: missing ({len(rs)})")
        continue
    w, f, m, n = rs
    line(f"  step {i}: after the stopped upgrade: looks={g(f,'Looks')} record v{ver(f,'user')} journal v{jver(f,'user')} lost={g(f,'UserLost',[])}")
    line(f"     main meets it: looks={[x[:90] for x in g(m,'Looks',[])]} state changed={g(m,'StateChanged',[])} sync changed={g(m,'SyncChanged',[])} published={len(g(m,'Published',[]))} commands={g(m,'Commands')}")
    line(f"     this build again: looks={[x[:60] for x in g(n,'Looks',[])]} journal={jver(n,'user')} record v{ver(n,'user')} lost={g(n,'UserLost',[])} uncertain={sorted((n['Records']['user'].get('uncertain') or {}).keys())}")

# ---------------------------------------------------------------- D
line("== D. downgrade at rest (this build's record v3 -> main)")
for name in ("nq", "nq2", "nq3", "nq4"):
    rs = results(name)
    if len(rs) < 2:
        line(f"  {name}: missing")
        continue
    w, m = rs[0], rs[1]
    line(f"  {name} ({m['Do']} {m['Arg']}): record written: user v{ver(w,'user')} keys={sorted(w['Records']['user'].keys())} state files={w['StateFiles']}")
    line(f"     main: looks={[x[:110] for x in g(m,'Looks',[])]}")
    line(f"     commands={g(m,'Commands')}")
    line(f"     state changed={g(m,'StateChanged',[])}")
    line(f"     sync changed={g(m,'SyncChanged',[])}")
    line(f"     published={len(g(m,'Published',[]))} lost={g(m,'UserLost',[])} log={g(m,'LogMessages',[])[:6]}")
    line(f"     status={json.dumps(m.get('Status'), ensure_ascii=False)[:700]}")
    if m["Do"] == "dropped" or verbose:
        line(f"     files after={json.dumps(sorted(m['Files'].items()), ensure_ascii=False)[:1800]}")
        line(f"     record after={json.dumps(m['Records'].get('user'), ensure_ascii=False)[:900]}")
    if len(rs) > 2:
        n = rs[2]
        same = w["Records"] == n["Records"]
        line(f"     this build returns: looks={[x[:60] for x in g(n,'Looks',[])]} lost={g(n,'UserLost',[])} uncertain user={sorted((n['Records']['user'].get('uncertain') or {}).keys())} tenant={sorted((n['Records']['tenant'].get('uncertain') or {}).keys())} proposed={bool(n['Records']['user'].get('proposed'))} unanswered={len(n['Records']['user'].get('unanswered') or [])} published={len(g(n,'Published',[]))} record unchanged={same}")

# ---------------------------------------------------------------- E
line("== E. this build stopped in an application (journal v4): main meets it, this build returns")
bad = 0
kinds = {}
for i in range(7, 65):
    rs = results(f"nj-{i}")
    if len(rs) < 3:
        line(f"  step {i}: missing ({len(rs)})")
        bad += 1
        continue
    w, m, n = rs
    step = g(w, "Asked", ["?"])[-1]
    jb = jver(w, "user")
    unchanged = not g(m, "StateChanged", []) and not g(m, "SyncChanged", [])
    looks = tuple(sorted(set(x[:100] for x in g(m, "Looks", []))))
    ok_after = jver(n, "user") is None and all(x == "ok" for x in g(n, "Looks", [])[-2:])
    key = (jb, unchanged, looks, len(g(m, "Published", [])), ok_after)
    kinds.setdefault(key, []).append(f"{i}:{step}")
    if not unchanged or not ok_after or g(m, "Published"):
        bad += 1
        line(f"  step {i} ({step}): journal v{jb} main changed state={g(m,'StateChanged',[])} sync={g(m,'SyncChanged',[])} published={len(g(m,'Published',[]))} | new after: looks={g(n,'Looks')} journal={jver(n,'user')}")
for key, steps in kinds.items():
    line(f"  {len(steps)} stops: journal v{key[0]} | main changed nothing={key[1]} published={key[3]} looks={key[2]} | this build then ends it and follows={key[4]}")
    if verbose:
        line("     ", steps)
line(f"  cells not as expected: {bad}")

# ---------------------------------------------------------------- F
line("== F. this build's journal v4 beside a record of version 2 (made by hand): main")
for i in (8, 16, 33, 40, 50, 60):
    rs = results(f"njv2-{i}")
    if len(rs) < 2:
        line(f"  step {i}: missing")
        continue
    w, m = rs
    line(f"  step {i} ({g(w,'Asked',['?'])[-1]}): journal v{jver(w,'user')} | main looks={sorted(set(x[:120] for x in g(m,'Looks',[])))} state changed={g(m,'StateChanged',[])} sync changed={g(m,'SyncChanged',[])} published={len(g(m,'Published',[]))} commands={g(m,'Commands')}")
