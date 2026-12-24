"""Run from anywhere. Go's toolchain and module cache must already be present."""

import argparse
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
import mutations as m

ROOT = Path(__file__).resolve().parents[3]
TASKS = {
    "P0-003": ("M", 0, 7),
    "P0-004": ("C", 15, 0),
    "P1-005A": ("A", 6, 14),
    "P1-005B": ("B", 13, 31),
    "P1-005C": ("N", 5, 7),
}


def mutate(case):
    data = (ROOT / case.source).read_text(encoding="utf-8")
    for key, value in case.edits:
        if isinstance(key, str):
            if data.count(key) != 1 or key == value:
                raise ValueError
            data = data.replace(key, value)
            continue
        old, new = value
        doc = json.loads(data)
        obj = doc
        for field in key[:-1]:
            obj = obj[field]
        field = key[-1]
        if (old is None and field in obj) or obj.get(field) != old:
            raise ValueError
        if new is None:
            del obj[field]
        else:
            obj[field] = new
        data = json.dumps(doc)
    return data


def package(case):
    if case.source.startswith("db/"):
        return "internal/identity" if case.source == m.local else "internal/tenant"
    return str(Path(case.source).parent) if case.source.startswith("internal/") else "api"


def overlay(tmp, case, source):
    file = ROOT / case.source
    if package(case) == "api":
        # os.ReadFile, Glob and the schema compiler run after the Go build.
        # Give them the same private fixture tree via a test-only overlay.
        for path in [m.spec, m.event, m.worker, str(Path(m.worker).with_name("config.proto"))]:
            target = tmp / path
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(ROOT / path, target)
        (tmp / case.source).write_text(source, encoding="utf-8")
        file = ROOT / "api/mutation_fixture_test.go"
        if file.exists():
            raise ValueError
        source = 'package api\nimport "os"\nfunc init() { if err := os.Chdir(%s); err != nil { panic(err) } }' % json.dumps(str(tmp / "api"))
    backing = tmp / file.name
    backing.write_text(source, encoding="utf-8")
    config = tmp / "overlay.json"
    config.write_text(json.dumps({"Replace": {str(file): str(backing)}}))
    return "-overlay=" + str(config)


def test(pkg, names, integration, extra=()):
    cmd = ["go", "test", "-mod=readonly", "-json"]
    if integration and pkg == "internal/tenant" and not extra:
        # The whole package must be repeatable in one process/database.
        cmd += ["-count=2"]
    else:
        cmd += ["-count=1", "-run", "^(" + "|".join(names) + ")$"]
    if integration:
        cmd += ["-tags=integration"]
    result = subprocess.run(cmd + list(extra) + ["./" + pkg], cwd=ROOT, capture_output=True)
    # Never print raw build, driver or test output. A compile error, panic,
    # skipped or missing test is not a detection.
    events = [json.loads(line) for line in result.stdout.splitlines()]
    invalid = ("panic:", "fatal error:", "migrate:", "connect admin:", "provision database:",
               "add local user ", "read the verifier to copy:", "add local credential for ", "parse AEOS_TEST_DATABASE_URL",
               "open owner:", "app pool:", "owner pool:", "ping as application role:")
    for e in events:
        if e["Action"] in ("skip", "build-fail") or any(msg in e.get("Output", "") for msg in invalid):
            return "invalid"
    passed = {e.get("Test") for e in events if e["Action"] == "pass"}
    failed = {e.get("Test") for e in events if e["Action"] == "fail"}
    if result.returncode == 0 and set(names) <= passed:
        return "pass"
    if result.returncode == 1 and set(names) <= failed:
        return "detected"
    return "invalid"


def main(tmp):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compile-db", action="store_true", help="only compile integration overlays")
    args = parser.parse_args()
    os.environ.update(GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local", GOFLAGS="", GOWORK="off")
    os.environ.setdefault("GOCACHE", str(tmp / "cache"))
    groups = {}
    for task, (prefix, units, db) in TASKS.items():
        unit_cases, db_cases = m.cases[task]
        if (len(unit_cases), len(db_cases)) != (units, db):
            sys.exit(task + ": incomplete list")
        # Preserve N3-N9 when appending unit cases after the original two.
        numbers = [1, 2, 10, 11, 12, *range(3, 10)] if prefix == "N" else range(1, units + db + 1)
        for i, case in enumerate(unit_cases + db_cases):
            label = prefix + str(numbers[i])
            try:
                data = mutate(case)
            except (KeyError, OSError, ValueError, TypeError):
                sys.exit(label + ": no longer applies")
            groups.setdefault((task, i >= units), []).append((label, case, data))

    counts = {}
    for integration in (False, True):
        if args.compile_db and not integration:
            continue
        if integration and not args.compile_db and not os.getenv("AEOS_TEST_DATABASE_URL"):
            print("integration skipped (AEOS_TEST_DATABASE_URL unset)")
            continue
        batch = {t: entries for (t, db), entries in groups.items() if db == integration}
        if not args.compile_db:
            baseline = {}
            controls = {}
            for entries in batch.values():
                for _, case, _ in entries:
                    pkg = package(case)
                    baseline.setdefault(pkg, set()).add(case.test)
                    if pkg == "api":
                        controls.setdefault(case.test, case)
            for pkg, names in baseline.items():
                if test(pkg, sorted(names), integration) != "pass":
                    sys.exit(pkg + ": baseline failed")
            for name, case in controls.items():
                flag = overlay(tmp, case, (ROOT / case.source).read_text(encoding="utf-8"))
                if test("api", [name], integration, [flag]) != "pass":
                    sys.exit("api " + name + ": unmutated overlay control failed")
        for task, entries in batch.items():
            for label, case, data in entries:
                flag = overlay(tmp, case, data)
                pkg = package(case)
                if args.compile_db:
                    cmd = ["go", "test", "-mod=readonly", "-tags=integration", "-c", "-o", str(tmp / "check.test"), flag, "./" + pkg]
                    if subprocess.run(cmd, cwd=ROOT, capture_output=True).returncode:
                        sys.exit(label + ": compile failed")
                else:
                    status = test(pkg, [case.test], integration, [flag])
                    if status != "detected":
                        sys.exit(label + " " + case.test + (": survived" if status == "pass" else ": invalid run"))
            counts[task] = counts.get(task, 0) + len(entries)
    verb = "compiled" if args.compile_db else "detected"
    for task, (_, units, db) in TASKS.items():
        total = db if args.compile_db else units + (db if os.getenv("AEOS_TEST_DATABASE_URL") else 0)
        print(f"{task} {verb}={counts.get(task, 0)}/{total}")
    old = sum(n for task, n in counts.items() if task != "P1-005C")
    print(f"historical {verb}={old} total {verb}={sum(counts.values())}")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as work:
        main(Path(work))
