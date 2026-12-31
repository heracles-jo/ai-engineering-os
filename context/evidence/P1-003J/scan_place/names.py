"""Every pattern about names in the default rules of the installed gitleaks, against the names the scan gives a file.

From the repository's root: python3 context/evidence/P1-003J/scan_place/names.py
Read from the executable itself: the list the server's gitleaks uses. For the names of TestNoOrdinaryNameIsRefused (one
for each pattern at least) and more made here it asks what each pattern says of the name as it was sent, of the copy that
is laid out for it, and of the file the scanner is asked about. The copy and the file asked about must get the same answer.
"""
import itertools
import os
import re
import shutil
import subprocess
import sys

gitleaks = os.path.realpath(shutil.which("gitleaks"))
if os.path.basename(gitleaks) == "mise":  # a shim: which one it starts, mise says
    gitleaks = subprocess.run([gitleaks, "which", "gitleaks"], capture_output=True, text=True, check=True).stdout.strip()
raw = open(gitleaks, "rb").read()
start = raw.index(b'title = "gitleaks config"')
text = re.match(rb"[^\x00\x80-\xff]*", raw[start:]).group().decode()
passes, rules = [], []  # the global list; what a rule is for or lets by
for block in re.split(r"\n(?=\[)", text):
    ident = (re.findall(r'^id = "(.*)"', block, re.M) or [None])[0]
    if ident:
        rule = ident
    found = [p for group in re.findall(r"^paths = \[(.*?)^\]", block, re.M | re.S) for p in re.findall(r"'''(.*?)'''", group)]
    if block.startswith("[allowlist]") or "\n[allowlist]" in block:
        passes += found
    else:
        rules += [(rule, "lets by", p) for p in found] + [(ident, "is for", p) for p in re.findall(r"^path = '''(.*?)'''", block, re.M)]
patterns = [("all rules", "pass over", p) for p in passes] + rules
print(f"gitleaks: {text.count('[[rules]]')} rules; {len(passes)} patterns that pass a file over, {len(rules)} of single rules")

test = open("internal/configrepo/scanwhole_test.go", encoding="utf-8").read()
test = test[test.index("func TestNoOrdinaryNameIsRefused"):]
names = re.findall(r'"([^"\\ ]+)"', test[test.index("[]string{"):test.index("files[path]")])
parts = ["foo-1.0", "x", "1", "1-2", "000001-00", "a.b", "vendor", "go", "gitleaks.toml", "gitleaks.toml.nuget", "jquery"]
ends = [".dist-info", ".svg", ".yaml", ".sum", ".lock", ".js", ".bat", ".gem", ".xml", ".config", ".git", "", ".7", ".dist-info.yaml"]
made = [d + p + e for d, p, e in itertools.product(["", "node_modules/", "d/"], parts, ends)]


def base(name):
    return name.rsplit("/", 1)[-1]


def looks(name):
    b = base(name)
    dot = b.rfind(".")
    return ["-" + b] + ([b[dot:]] if dot > 0 else [])


differ, unnamed = 0, []
for of, does, p in patterns:
    pattern = re.compile(p)
    said = lambda path: bool(pattern.search("/tmp/aeos-scan-0123456789abcdef0123456789abcdef/" + path))
    mine = [n for n in names if said("by-name/00/" + n)]
    if not mine and does != "lets by":
        unnamed.append((of, p))
    for name in names + made:
        for look in looks(name):
            for copy, asked in (("000001-00", "000000-00"), ("001999-22", "004001-00")):
                if said("by-ending/" + copy + look) != said("asked/" + asked + look):
                    differ += 1
                    print("DIFFER", p, name, look)
    if "all" in sys.argv[1:]:
        print(f"{does:9} {of:24} {p}: {', '.join(mine[:3]) or '-'}")
passed = lambda path: any(re.search(p, path) for p in passes)
unasked = {(of, look) for of, does, p in rules if does == "is for" for name in names + made if re.search(p, "/" + name) and passed("/" + name)
           for look in [next((x for x in looks(name) if not passed("/000001-00" + x)), None)] if not look or not re.search(p, "/000001-00" + look)}
print("rules about names that are not asked of some name (ADR-014, limit (나)):", len({of for of, _ in unasked}))
if "all" in sys.argv[1:]:
    print(*sorted(unasked, key=str), sep="\n")
print(f"{len(names)} names of the test and {len(made)} made here; the copy and the file asked about differ in {differ} cases")
print("patterns no name of the test is for:", len(unnamed))
if "all" in sys.argv[1:]:
    print(*unnamed, sep="\n")
sys.exit(bool(differ))
