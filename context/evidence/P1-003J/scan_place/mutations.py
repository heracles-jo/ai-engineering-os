"""Breaks each rule of the scan's place (ADR-014, addition of 2026-12-26) and expects a test to notice.

From the repository's root: python3 context/evidence/P1-003J/scan_place/mutations.py
One more needs root and is run by linux.sh: a sweep that removes another user's directory.
Nothing in the working tree is changed (go test -overlay). Exit status 1 when a mutant survives or does not build.
"""
import json
import pathlib
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[4]
PKG = "internal/configrepo/"
PLACE, UNIX, STORE, SCAN = (PKG + n for n in ("scanplace.go", "scanplace_unix.go", "store.go", "scan.go"))
RUN = "TestTheScan|TestAFull|TestAStart|TestTheSweep|TestOpen|TestTheTemporary|TestTheSelfTest|TestTheOwner|TestARecord|TestALink|TestAScan"

MUTANTS = [
    ("the place is beside the repositories", STORE, 'newScanPlace(os.TempDir(), ', 'newScanPlace(filepath.Join(root, "staging"), '),
    ("the self-test is in another place", STORE, "selfTest(ctx, s, scans)", 'selfTest(ctx, s, scanPlace{dir: filepath.Join(root, "staging"), records: scans.records})'),
    ("no sweep before the self-test", STORE, "	scans.sweep()\n", ""),
    ("no sweep with staging", STORE, "	s.scans.sweep()\n", ""),
    ("the layout is not removed", STORE, "	defer remove()\n", "	_ = remove\n"),
    ("the self-test's layout is not removed", SCAN, "	defer remove()\n", "	_ = remove\n"),
    ("the commit's write error is ignored", STORE, "neutralName(len(entries))), raw, 0o600); err != nil", "neutralName(len(entries))), raw, 0o600); err != nil && false"),
    ("a neutral copy's write error is ignored", STORE, "neutralName(i)), content, 0o600); err != nil", "neutralName(i)), content, 0o600); err != nil && false"),
    ("a named copy's write error is ignored", STORE, "layScanFile(target, content, 0o600); err != nil", "layScanFile(target, content, 0o600); err != nil && false"),
    ("files are readable by others", STORE, "layScanFile(target, content, 0o600)", "layScanFile(target, content, 0o644)"),
    ("the directory is readable by others", PLACE, "os.Mkdir(dir, 0o700)", "os.Mkdir(dir, 0o755)"),
    ("the name is known before", PLACE, "	_, _ = rand.Read(raw)\n", "	_ = rand.Read\n"),
    ("the record is not written", PLACE, "err := keyfile.Create(record, []byte(p.dir+\"\\n\")); err != nil", "_ = keyfile.Create; false"),
    ("the record does not say where", PLACE, 'at := strings.TrimSuffix(string(raw), "\\n")', "at := p.dir\n		_ = raw\n		_ = strings.TrimSuffix"),
    ("a relative place in a record is used", PLACE, "if !filepath.IsAbs(at) {", "if false {"),
    ("the layout is not locked", PLACE, "	unlock, err := dirlock.Lock(ctx, dir, scanLockFile)\n	if err != nil {\n		p.forget", "	unlock, err := func() {}, ctx.Err()\n	if err != nil {\n		p.forget"),
    ("a sweep does not ask for the lock", PLACE, "			continue // in use\n", "			unlock = func() {}\n"),
    ("a sweep follows a record to anything", PLACE, "case !there.IsDir() || !isOwn(there):", "case there == nil:"),
    ("a sweep reads any file as a record", PLACE, "		if !isScanDir(e.Name()) {", "		if false {"),
    ("a young record without a directory goes", PLACE, "			if old {\n", "			if true {\n"),
    ("an old record without a directory stays", PLACE, "			if old {\n", "			if false {\n"),
    ("a half-written record stays", PLACE, "if old && strings", "if false && strings"),
    ("a record being written goes", PLACE, "if old && strings", "if strings"),
    ("the record goes though the layout stays", PLACE, "if os.RemoveAll(dir) == nil {", "if _ = os.RemoveAll(dir); true {"),
    ("the place is not made absolute", PLACE, "filepath.Abs(temp)", "filepath.Clean(temp), error(nil)"),
    ("a link to the place is read each time", PLACE, "dir, err = filepath.EvalSymlinks(dir)", "_, err = filepath.EvalSymlinks(dir)"),
    ("a place others can change is used", PLACE, "if !namesAreSafe(info) {", "if false {"),
    ("the owner of the place is not looked at", UNIX, "if !ok || (st.Uid != 0 && int(st.Uid) != os.Geteuid()) {", "if _ = st; !ok {"),
    ("a place of the group is used", UNIX, "&0o022 == 0", "&0o002 == 0"),
    ("a place of all is used", UNIX, "&0o022 == 0", "&0o020 == 0"),
    ("a sticky place is refused", UNIX, " || info.Mode()&fs.ModeSticky != 0", ""),
    ("any directory is the server's", UNIX, "return ok && int(st.Uid) == os.Geteuid()", "return ok || int(st.Uid) == os.Geteuid()"),
    ("a full space is not the scanner's failure", PLACE, 'fmt.Errorf("%w: the files could not be laid out (%v)", ErrScanner, err)', 'fmt.Errorf("the files could not be laid out (%w)", err)'),
    ("the refusal names the file", PLACE, "		err = pe.Err\n", "		_ = pe.Err\n"),
]


def main():
    bad = 0
    with tempfile.TemporaryDirectory() as work:
        for label, source, old, new in [("control", PLACE, "package configrepo", "package configrepo")] + MUTANTS:
            text = (ROOT / source).read_text(encoding="utf-8")
            if text.count(old) != 1:
                sys.exit(f"{label}: the text to change is there {text.count(old)} times")
            mutant = pathlib.Path(work, "mutant.go")
            mutant.write_text(text.replace(old, new), encoding="utf-8")
            overlay = pathlib.Path(work, "overlay.json")
            overlay.write_text(json.dumps({"Replace": {str(ROOT / source): str(mutant)}}), encoding="utf-8")
            out = subprocess.run(["go", "test", "-json", "-count=1", f"-overlay={overlay}", "-run", RUN, "./" + PKG], cwd=ROOT, capture_output=True, text=True)
            events = [json.loads(line) for line in out.stdout.splitlines() if line.startswith("{")]
            failed = sorted({e["Test"] for e in events if e.get("Action") == "fail" and "/" not in e.get("Test", "/")})
            ran = any(e.get("Action") == "run" for e in events)
            if label == "control":
                if out.returncode or not ran:
                    sys.exit("control: the unchanged code does not pass")
                print("control: pass", flush=True)
                continue
            state = "detected" if failed else ("SURVIVED" if ran else "DOES NOT BUILD")
            bad += state != "detected"
            print(f"{label}: {state} {' '.join(failed)}", flush=True)
    print(f"{len(MUTANTS) - bad}/{len(MUTANTS)} detected")
    sys.exit(bad != 0)


main()
