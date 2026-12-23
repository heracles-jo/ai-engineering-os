#!/usr/bin/env python3
"""Control API load (PRD line 20, p95 500 ms) and event reflection (p95 2 s) for one stack.

Python 3.9 standard library only. The passphrase is read from a 0600 file, never from argv.

  nfr_client.py load   --base URL --cafile CERT --passfile F --users 5 --duration 150 --out load.csv [--label same-mac]
  nfr_client.py events --base URL --cafile CERT --passfile F --count 120 --out events.csv
  nfr_client.py ids    --base URL --cafile CERT --passfile F          (prints scope/revision state)
"""
import argparse, csv, json, random, ssl, sys, threading, time, urllib.error, urllib.request, uuid


class Api:
    def __init__(self, base, cafile):
        self.base = base
        self.ctx = ssl.create_default_context(cafile=cafile)
        self.cookies = {}

    def req(self, method, path, body=None, headers=None, timeout=30):
        h = dict(headers or {})
        data = None
        if body is not None:
            data = json.dumps(body).encode()
            h["Content-Type"] = "application/json"
        if self.cookies:
            h["Cookie"] = "; ".join("%s=%s" % kv for kv in self.cookies.items())
        r = urllib.request.Request(self.base + path, data=data, method=method, headers=h)
        try:
            resp = urllib.request.urlopen(r, context=self.ctx, timeout=timeout)
            status, payload, hdrs = resp.status, resp.read(), resp.headers
        except urllib.error.HTTPError as e:
            status, payload, hdrs = e.code, e.read(), e.headers
        for c in hdrs.get_all("Set-Cookie") or []:
            k, _, v = c.split(";", 1)[0].partition("=")
            self.cookies[k.strip()] = v.strip()
        try:
            j = json.loads(payload) if payload else {}
        except ValueError:
            j = {}
        return status, j

    def login(self, passphrase):
        st, _ = self.req("POST", "/v1/auth/login", {"loginName": "bench", "passphrase": passphrase})
        if st not in (200, 201, 204):
            raise SystemExit("sign-in failed: %d" % st)


def idem():
    return {"Idempotency-Key": str(uuid.uuid4())}


def load(a, pw):
    users = []
    for _ in range(a.users):
        u = Api(a.base, a.cafile)
        u.login(pw)
        users.append(u)
    # ids the reads need
    st, sc = users[0].req("GET", "/v1/config/scopes")
    scopes = sc.get("items", [])
    st, pj = users[0].req("GET", "/v1/projects?limit=50")
    projects = [p["id"] for p in pj.get("items", [])]
    revs = {}
    for s in scopes:
        st, r = users[0].req("GET", "/v1/config/revisions?scopeId=%s&limit=20" % s["id"])
        revs[s["id"]] = [x["id"] for x in r.get("items", [])]
    lock = threading.Lock()
    rows = []
    # (name, weight, function(user) -> (method, path, body, headers))
    def rnd_scope():
        return random.choice(scopes)["id"]
    def rev_files():
        s = random.choice([k for k in revs if revs[k]] or [None])
        if s is None:
            return ("GET", "/v1/config/scopes", None, None)
        return ("GET", "/v1/config/revisions/%s/files?scopeId=%s" % (random.choice(revs[s]), s), None, None)
    def get_project():
        if not projects:
            return ("GET", "/v1/projects?limit=50", None, None)
        return ("GET", "/v1/projects/%s" % random.choice(projects), None, None)
    seq = [0]
    def create_project():
        with lock:
            seq[0] += 1
            n = seq[0]
        return ("POST", "/v1/projects", {"name": "nfr-%s-%d" % (a.label, n)}, idem())
    def enroll_code():
        return ("POST", "/v1/workers/enrollment-codes", {"name": "nfr-unused"}, idem())
    ops = [
        ("getSession", 10, lambda: ("GET", "/v1/session", None, None)),
        ("listTenants", 5, lambda: ("GET", "/v1/tenants", None, None)),
        ("listProjects", 10, lambda: ("GET", "/v1/projects?limit=50", None, None)),
        ("getProject", 10, get_project),
        ("listWorkers", 15, lambda: ("GET", "/v1/workers?limit=100", None, None)),
        ("listConfigScopes", 15, lambda: ("GET", "/v1/config/scopes", None, None)),
        ("listRevisions", 15, lambda: ("GET", "/v1/config/revisions?scopeId=%s&limit=20" % rnd_scope(), None, None)),
        ("listRevisionFiles", 10, rev_files),
        ("createProject", 5, create_project),
        ("createWorkerEnrollmentCode", 5, enroll_code),
    ]
    names = [o[0] for o in ops]
    weights = [o[1] for o in ops]
    deadline = time.time() + a.duration

    def run(ui, u):
        while time.time() < deadline:
            k = random.choices(range(len(ops)), weights)[0]
            m, p, b, h = ops[k][2]()
            t0 = time.time()
            p0 = time.perf_counter()
            try:
                st, j = u.req(m, p, b, h)
                err = "" if st < 400 else (j.get("code") or j.get("error") or str(st))
            except Exception as e:  # network error
                st, j, err = 0, {}, type(e).__name__
            dt = (time.perf_counter() - p0) * 1000
            if names[k] == "createProject" and st in (200, 201):
                pid = j.get("id") or (j.get("project") or {}).get("id")
                if pid:
                    with lock:
                        projects.append(pid)
            with lock:
                rows.append((a.label, ui, "%.6f" % t0, names[k], m, st, "%.3f" % dt, err))
            time.sleep(random.uniform(0, a.think))

    ts = [threading.Thread(target=run, args=(i, u)) for i, u in enumerate(users)]
    for t in ts:
        t.start()
    for t in ts:
        t.join()
    with open(a.out, "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["client", "user", "t_start_unix", "operation", "method", "status", "duration_ms", "error"])
        w.writerows(rows)
    print("requests", len(rows))


def events(a, pw):
    pub = Api(a.base, a.cafile)
    pub.login(pw)
    lis = Api(a.base, a.cafile)
    lis.login(pw)
    arrivals = {}          # revisionId -> (arrival unix, occurredAt, seq, type)
    others = []
    ready = threading.Event()
    stop = threading.Event()

    def listen():
        h = {"Accept": "text/event-stream"}
        if lis.cookies:
            h["Cookie"] = "; ".join("%s=%s" % kv for kv in lis.cookies.items())
        r = urllib.request.Request(a.base + "/v1/events", headers=h)
        resp = urllib.request.urlopen(r, context=lis.ctx, timeout=120)
        ev, data = None, []
        while not stop.is_set():
            line = resp.readline()
            if not line:
                break
            t = time.time()
            line = line.decode().rstrip("\n").rstrip("\r")
            if line == "":
                if ev == "ready":
                    ready.set()
                elif ev is None and data:
                    try:
                        e = json.loads("\n".join(data))
                    except ValueError:
                        e = {}
                    d = e.get("data") or {}
                    if e.get("type") == "config.published" and d.get("revisionId"):
                        arrivals.setdefault(d["revisionId"], (t, e.get("occurredAt"), d.get("seq"), e.get("type")))
                    else:
                        others.append((t, e.get("type"), e.get("occurredAt")))
                ev, data = None, []
            elif line.startswith("event:"):
                ev = line[6:].strip()
            elif line.startswith("data:"):
                data.append(line[5:].lstrip())
    th = threading.Thread(target=listen, daemon=True)
    th.start()
    if not ready.wait(30):
        raise SystemExit("no ready message on the stream")
    st, sc = pub.req("GET", "/v1/config/scopes")
    scope = [s for s in sc["items"] if s["kind"] == a.scope_kind][0]
    st, r = pub.req("GET", "/v1/config/revisions?scopeId=%s&limit=50" % scope["id"])
    items = r["items"]
    if len(items) < 2:
        raise SystemExit("need two revisions in the %s scope, have %d" % (a.scope_kind, len(items)))
    a_id, b_id = items[0]["id"], items[1]["id"]     # newest first (checked below)
    head = scope["head"]["id"]
    rows = []
    for i in range(a.count):
        target = b_id if head == a_id else a_id if head != b_id else a_id
        # restore whichever of the two original revisions the head does not hold
        target = b_id if i % 2 == 0 else a_id
        t_send = time.time()
        st, j = pub.req("POST", "/v1/config/scopes/%s/rollback" % scope["id"],
                        {"expectedParent": head, "targetRevisionId": target}, idem())
        t_resp = time.time()
        rev = (j.get("revision") or {})
        rid = rev.get("id")
        rows.append({"i": i, "status": st, "revisionId": rid, "seq": rev.get("seq"), "t_send": t_send,
                     "t_resp": t_resp, "error": "" if st < 400 else (j.get("code") or str(st))})
        if rid:
            head = rid
        else:
            st2, sc2 = pub.req("GET", "/v1/config/scopes")
            head = [s for s in sc2["items"] if s["kind"] == a.scope_kind][0]["head"]["id"]
        time.sleep(random.uniform(a.gap_min, a.gap_max))
    time.sleep(5)
    stop.set()
    with open(a.out, "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["i", "status", "seq", "t_send_unix", "t_response_unix", "t_event_unix", "occurredAt",
                    "send_to_event_ms", "response_to_event_ms", "error"])
        for r in rows:
            ar = arrivals.get(r["revisionId"])
            te = ar[0] if ar else None
            w.writerow([r["i"], r["status"], r["seq"], "%.6f" % r["t_send"], "%.6f" % r["t_resp"],
                        "" if te is None else "%.6f" % te, ar[1] if ar else "",
                        "" if te is None else "%.1f" % ((te - r["t_send"]) * 1000),
                        "" if te is None else "%.1f" % ((te - r["t_resp"]) * 1000), r["error"]])
    with open(a.out.replace(".csv", "_other_events.csv"), "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["t_arrival_unix", "type", "occurredAt"])
        for o in others:
            w.writerow(["%.6f" % o[0], o[1], o[2]])
    print("published", sum(1 for r in rows if r["revisionId"]), "matched", sum(1 for r in rows if r["revisionId"] in arrivals),
          "other events", len(others))


def setup(a, pw):
    """Redeem the setup code read from stdin (it never appears in argv or a file)."""
    import re
    m = re.search(r"\b[A-Za-z0-9]{4}(?:-[A-Za-z0-9]{4}){3,}\b", sys.stdin.read())
    if not m:
        raise SystemExit("no setup code on stdin")
    u = Api(a.base, a.cafile)
    st, j = u.req("POST", "/v1/auth/setup", {"code": m.group(0), "loginName": "bench", "displayName": "Bench",
                                              "passphrase": pw})
    print("setup", st)


def enroll_code(a, pw):
    """Print an enrollment code and the server fingerprint for one Worker (to a pipe, not a file)."""
    u = Api(a.base, a.cafile)
    u.login(pw)
    st, j = u.req("POST", "/v1/workers/enrollment-codes", {"name": a.label}, idem())
    print(j["serverFingerprint"])
    print(j["code"])


def ids(a, pw):
    u = Api(a.base, a.cafile)
    u.login(pw)
    st, sc = u.req("GET", "/v1/config/scopes")
    for s in sc.get("items", []):
        st, r = u.req("GET", "/v1/config/revisions?scopeId=%s&limit=5" % s["id"])
        print(s["kind"], (s.get("head") or {}).get("seq"), [x.get("seq") for x in r.get("items", [])])
    st, w = u.req("GET", "/v1/workers?limit=100")
    print("workers", [(x.get("name"), x.get("connected")) for x in w.get("items", [])])


def main():
    p = argparse.ArgumentParser()
    p.add_argument("mode", choices=["load", "events", "ids", "setup", "enroll-code"])
    p.add_argument("--base", required=True)
    p.add_argument("--cafile", required=True)
    p.add_argument("--passfile", required=True)
    p.add_argument("--users", type=int, default=5)
    p.add_argument("--duration", type=float, default=150)
    p.add_argument("--think", type=float, default=0.2)
    p.add_argument("--label", default="same-mac")
    p.add_argument("--count", type=int, default=120)
    p.add_argument("--scope-kind", default="user")
    p.add_argument("--gap-min", type=float, default=0.5)
    p.add_argument("--gap-max", type=float, default=1.5)
    p.add_argument("--out", default="out.csv")
    a = p.parse_args()
    pw = open(a.passfile).read().strip()
    {"load": load, "events": events, "ids": ids, "setup": setup, "enroll-code": enroll_code}[a.mode](a, pw)


if __name__ == "__main__":
    main()
