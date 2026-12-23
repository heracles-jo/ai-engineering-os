#!/usr/bin/env python3
"""Tables for the P1 gate NFR run. Usage: analyze_nfr.py <dir>  (reads load_*.csv, events.csv, mem_*.jsonl)"""
import csv, glob, json, math, os, re, statistics as st, sys

d = sys.argv[1]
out = []

def pct(v, q):
    v = sorted(v)
    return v[min(len(v) - 1, max(0, math.ceil(q * len(v)) - 1))]

def mib(m):
    m = m.split("/")[0].strip()
    n = float(re.match(r"[\d.]+", m).group())
    return n * (1024 if m.endswith("GiB") else 1 if m.endswith("MiB") else 1 / 1024 if m.endswith("KiB") else 1 / 1048576)

for f in sorted(glob.glob(os.path.join(d, "load_*.csv"))):
    rows = list(csv.DictReader(open(f)))
    if not rows:
        continue
    label = rows[0]["client"]
    t = [float(r["t_start_unix"]) for r in rows]
    span = max(t) - min(t)
    out += ["", "### Control API, client %s (%d requests in %.0f s, %.1f req/s)" % (label, len(rows), span, len(rows) / span), "",
            "| operation | count | min | median | p95 | p99 | max | errors |", "|---|---|---|---|---|---|---|---|"]
    ops = sorted(set(r["operation"] for r in rows))
    def line(name, rs):
        v = [float(r["duration_ms"]) for r in rs]
        e = sum(1 for r in rs if r["error"] or int(r["status"]) >= 400 or int(r["status"]) == 0)
        return "| %s | %d | %.1f | %.1f | %.1f | %.1f | %.1f | %d |" % (name, len(v), min(v), st.median(v), pct(v, .95), pct(v, .99), max(v), e)
    for o in ops:
        out.append(line(o, [r for r in rows if r["operation"] == o]))
    out.append(line("**all**", rows))
    reads = [r for r in rows if r["method"] == "GET"]
    writes = [r for r in rows if r["method"] != "GET"]
    out.append(line("reads (GET)", reads))
    out.append(line("writes (POST)", writes))
    errs = {}
    for r in rows:
        if r["error"]:
            errs[(r["operation"], r["status"], r["error"])] = errs.get((r["operation"], r["status"], r["error"]), 0) + 1
    if errs:
        out.append("")
        out.append("Errors: " + "; ".join("%s %s %s x%d" % (k[0], k[1], k[2], n) for k, n in sorted(errs.items())))

ef = os.path.join(d, "events.csv")
if os.path.exists(ef):
    rows = list(csv.DictReader(open(ef)))
    ok = [r for r in rows if r["send_to_event_ms"]]
    out += ["", "### Event reflection (config.published on an open GET /v1/events stream)", "",
            "%d changes committed (HTTP status of the rollback: %s), %d events matched on the stream." % (
                len(rows), ",".join(sorted(set(r["status"] for r in rows))), len(ok)), "",
            "| measure | n | min | median | p95 | max |", "|---|---|---|---|---|---|"]
    for k, lab in (("send_to_event_ms", "request sent -> event read (ms)"), ("response_to_event_ms", "response read -> event read (ms)")):
        v = [float(r[k]) for r in ok]
        out.append("| %s | %d | %.1f | %.1f | %.1f | %.1f |" % (lab, len(v), min(v), st.median(v), pct(v, .95), max(v)))
    v = [float(r["t_response_unix"]) - float(r["t_send_unix"]) for r in rows]
    out.append("| rollback request duration (ms) | %d | %.1f | %.1f | %.1f | %.1f |" % (len(v), min(v) * 1000, st.median(v) * 1000, pct(v, .95) * 1000, max(v) * 1000))

for f in sorted(glob.glob(os.path.join(d, "mem_*.jsonl"))):
    rs = [json.loads(l) for l in open(f) if l.startswith("{")]
    if not rs:
        continue
    label = rs[0]["label"]
    cont = [r for r in rs if r["kind"] == "container"]
    host = [r for r in rs if r["kind"] == "host"]
    t0, t1 = min(r["t"] for r in rs), max(r["t"] for r in rs)
    out += ["", "### Memory, %s (%.0f s, %d container samples, %d host samples)" % (label, t1 - t0, len(cont), len(host)), "",
            "| what | min | median | max | unit |", "|---|---|---|---|---|"]
    byt = {}
    for r in cont:
        byt.setdefault(r["t"], {})[r["name"]] = mib(r["mem"])
    for n in ("control-1", "db-1"):
        v = [x[n] for x in byt.values() if n in x]
        out.append("| container %s (docker stats) | %.1f | %.1f | %.1f | MiB |" % (n.replace("-1", ""), min(v), st.median(v), max(v)))
    s = [sum(x.values()) for x in byt.values() if len(x) == 2]
    out.append("| **sum control + db** | %.1f | %.1f | %.1f | MiB |" % (min(s), st.median(s), max(s)))
    if host:
        v = [r["vm_rss_kB"] / 1024 for r in host if r.get("vm_rss_kB")]
        out.append("| Docker VM process RSS (ps) | %.0f | %.0f | %.0f | MiB |" % (min(v), st.median(v), max(v)))
        v = [mib(r["vm_footprint"].replace("M", "MiB").replace("G", "GiB")) for r in host if r.get("vm_footprint")]
        if v:
            out.append("| Docker VM process footprint (top MEM) | %.0f | %.0f | %.0f | MiB |" % (min(v), st.median(v), max(v)))
        v = [r["docker_other_procs_rss_kB"] / 1024 for r in host]
        out.append("| other Docker Desktop host processes, RSS sum | %.0f | %.0f | %.0f | MiB |" % (min(v), st.median(v), max(v)))
        v = [(r["MemTotal_kB"] - r["MemAvailable_kB"]) / 1024 for r in host if r.get("MemTotal_kB")]
        if v:
            out.append("| inside the VM: MemTotal - MemAvailable | %.0f | %.0f | %.0f | MiB |" % (min(v), st.median(v), max(v)))
            out.append("| inside the VM: MemTotal | %.0f | | | MiB |" % (host[0]["MemTotal_kB"] / 1024))
    c = [float(r["cpu"].rstrip("%")) for r in cont]
    out.append("")
    out.append("Container CPU (docker stats): mean %.2f%%, max %.1f%%." % (st.mean(c), max(c)))

text = "\n".join(out) + "\n"
open(os.path.join(d, "tables.md"), "w").write(text)
print(text)
