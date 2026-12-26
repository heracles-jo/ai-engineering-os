"""Breaks each rule of the scan's place (ADR-014, addition of 2026-12-26) and expects a test to notice.

From the repository's root: python3 context/evidence/P1-003J/scan_place/mutations.py
What needs another user is run by linux.sh.
Nothing in the working tree is changed (go test -overlay). Exit status 1 when a mutant survives or does not build.
"""
import concurrent.futures
import json
import os
import pathlib
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[4]
PKG = "internal/configrepo/"
PLACE, UNIX, STORE, SCAN = (PKG + n for n in ("scanplace.go", "scanplace_unix.go", "store.go", "scan.go"))
LOCK, LOCK_UNIX = "internal/dirlock/dirlock.go", "internal/dirlock/dirlock_unix.go"
RUN = "TestARemoval|TestTheScan|TestAFull|TestAStart|TestTheSweep|TestOpen|TestTheTemporary|TestTheSelfTest|TestTheOwner|TestARecord|TestALink|TestASweep|TestALayout|TestNoSecret|TestAnError|TestWaiting|TestLayouts|TestNoDescriptor|TestATaken|TestOnlyTheDirectory|TestWhoStopped|TestRemoveEmpty|TestLock|TestNothingIsWritten|TestTheRoot|TestAFileGitleaks|TestTheLockIs"

MUTANTS = [
    # Which directory, and that it is decided once.
    ("the place is beside the repositories", STORE, "newScanPlace(os.TempDir(), ", "newScanPlace(filepath.Join(root, \"staging\"), "),
    ("the self-test is in another place", STORE, "selfTest(ctx, s, scans)", "selfTest(ctx, s, scanPlace{dir: filepath.Join(root, \"staging\"), records: scans.records})"),
    ("the place is not made absolute", PLACE, "filepath.Abs(temp)", "filepath.Clean(temp), error(nil)"),
    ("a link to the place is read each time", PLACE, "dir, err = filepath.EvalSymlinks(dir)", "_, err = filepath.EvalSymlinks(dir)"),
    ("a place others can change is used", PLACE, "if !namesAreSafe(info) {", "if false {"),
    ("the owner of the place is not looked at", UNIX, "if !ok || (st.Uid != 0 && int(st.Uid) != os.Geteuid()) {", "if _ = st; !ok {"),
    ("a place of the group is used", UNIX, "&0o022 == 0", "&0o002 == 0"),
    ("a place of all is used", UNIX, "&0o022 == 0", "&0o020 == 0"),
    ("a sticky place is refused", UNIX, " || info.Mode()&fs.ModeSticky != 0", ""),
    ("any directory is the server's", UNIX, "return ok && int(st.Uid) == os.Geteuid()", "return ok || int(st.Uid) == os.Geteuid()"),
    # The turn: the lock of the records around record, directory and lock.
    ("a layout is made without the turn", PLACE, "	release, err := dirlock.Lock(wait, p.records, scanLockFile)", "	release, err := func() {}, error(nil)"),
    ("a sweep decides without the turn", PLACE, "	release, err := dirlock.Lock(ctx, p.records, scanLockFile)", "	release, err := func() {}, ctx.Err()"),
    ("the turn ends before the directory is made", PLACE, "	scanStep(\"recorded\", dir)\n", "	release()\n	scanStep(\"recorded\", dir)\n"),
    ("the turn ends before the layout is locked", PLACE, "	scanStep(\"made\", dir)\n", "	release()\n	scanStep(\"made\", dir)\n"),
    ("a sweep keeps the turn while it removes", PLACE, "the next sweep sees\n	}\n	return l", "the next sweep sees\n	}\n	l.remove()\n	return nil"),
    ("waiting for the turn ignores the check's time", PLACE, "wait, cancel := context.WithTimeout(ctx, ownLockWait)", "wait, cancel := context.WithTimeout(context.Background(), ownLockWait)"),
    # The name still is that of the directory that is held.
    ("a layout is not looked at after the scan", STORE, "	if err := laid.intact(); err != nil {\n		return Staged{}, err\n	}\n", ""),
    ("any directory of the name will do", PLACE, "!os.SameFile(held, there)", "held == nil"),
    ("a link of the name will do", PLACE, "	there, err := os.Lstat(l.dir)\n", "	there, err := os.Stat(l.dir)\n"),
    ("what took the name is removed", PLACE, "	if ours {\n", "	if true {\n"),
    # Private, new, noted, held.
    ("the directory is readable by others", PLACE, "os.Mkdir(dir, 0o700)", "os.Mkdir(dir, 0o755)"),
    ("the name is known before", PLACE, "	_, _ = rand.Read(raw)\n", "	_ = rand.Read\n"),
    ("a directory that is there is taken", PLACE, "os.Mkdir(dir, 0o700)", "os.MkdirAll(dir, 0o700)"),
    ("the record is not written", PLACE, "	if err := keyfile.Create(record, []byte(p.dir+\"\\n\")); err != nil {", "	if err := error(nil); err != nil {"),
    ("the record comes after the directory", PLACE, "	if err := keyfile.Create(record, []byte(p.dir+\"\\n\")); err != nil {\n		return nil, notLaidOut(ctx, inRecords, err)\n	}\n	scanStep(\"recorded\", dir)\n	// Mkdir takes nothing that is there already, a link included.\n	if err := os.Mkdir(dir, 0o700); err != nil {\n		_ = os.Remove(record)\n		return nil, notLaidOut(ctx, inTemp, err)\n	}\n",
     "	if err := os.Mkdir(dir, 0o700); err != nil {\n		return nil, notLaidOut(ctx, inTemp, err)\n	}\n	scanStep(\"recorded\", dir)\n	if err := keyfile.Create(record, []byte(p.dir+\"\\n\")); err != nil {\n		return nil, notLaidOut(ctx, inRecords, err)\n	}\n"),
    ("the record does not say where", PLACE, "[]byte(p.dir+\"\\n\")", "[]byte(\"/nowhere\\n\")"),
    # Removed on every way out.
    ("the layout is not removed", STORE, "	defer laid.remove()\n", ""),
    ("the self-test's layout is not removed", SCAN, "	defer l.remove()\n", ""),
    ("the lock is free before the removal", PLACE, "	err := l.named()\n	ours := err == nil\n", "	l.unlock()\n	l.unlock = func() {}\n	err := l.named()\n	ours := err == nil\n"),
    ("the directory stays open", PLACE, "	_ = l.held.Close()\n", ""),
    ("the lock is never released", PLACE, "	l.unlock()\n	_ = l.held.Close()\n", ""),
    ("the record goes though the layout stays", PLACE, "	if err == nil || errors.Is(err, errNotHeld) {\n", "	if true {\n"),
    # The sweep.
    ("no sweep before the self-test", STORE, "	scans.sweep(ctx)\n", ""),
    ("a start sweeps twice", STORE, "	scans.sweep(ctx)\n", "	scans.sweep(ctx)\n	scans.sweep(ctx)\n"),
    ("a running server does not sweep", STORE, "		s.sweeping.Go(func() { s.scans.sweep(context.Background()) })\n", ""),
    ("an upload waits for the sweep", STORE, "s.sweeping.Go(func() { s.scans.sweep(context.Background()) })", "s.scans.sweep(context.Background())"),
    ("a sweep waits long for what is in use", PLACE, "leftLockWait = 100 * time.Millisecond", "leftLockWait = time.Second"),
    ("a relative place in a record is used", PLACE, "	if !filepath.IsAbs(at) {", "	if false {"),
    ("a sweep follows a record to anything", PLACE, "case !there.IsDir() || !isOwn(there):\n		// Another", "case there == nil:\n		// Another"),
    ("a sweep reads any file as a record", PLACE, "	if !half && !isScanDir(e.Name()) {", "	if false {"),
    ("a young record without a directory goes", PLACE, "		// another server has for itself.\n		if old {", "		// another server has for itself.\n		if true {"),
    ("an old record without a directory stays", PLACE, "		// another server has for itself.\n		if old {", "		// another server has for itself.\n		if false {"),
    ("a half-written record stays", PLACE, "(keyfile.Create).\n		if old {", "(keyfile.Create).\n		if false {"),
    ("a record being written goes", PLACE, "(keyfile.Create).\n		if old {", "(keyfile.Create).\n		if true {"),
    ("a record is old after two seconds", PLACE, "abandonedAfter = 15 * time.Minute", "abandonedAfter = 2 * time.Second"),
    ("a start's sweep goes on after its cancellation", STORE, "	scans.sweep(ctx)\n", "	scans.sweep(context.Background())\n"),
    ("a sweep waits for each record", PLACE, "p.left(ctx, e)", "p.left(func() context.Context { c, _ := context.WithTimeout(context.Background(), ownLockWait); return c }(), e)"),
    ("a removal is repeated without the lock", PLACE, "	if ours && err != nil && lockIsAFile {\n", "	if ours && err != nil {\n		err = removeScanDir(l.dir)\n	}\n	if ours && err != nil && lockIsAFile {\n"),
    ("the self-test does not look at its place again", SCAN, "	if err := l.intact(); err != nil {", "	if err := l.intact(); false {"),
    # One descriptor, and nothing opened by name that waits or leads elsewhere.
    ("the directory is opened again by its name", PLACE, "	return l, nil\n}\n\n// removeEmpty", "	_ = held.Close()\n	l.held, err = os.Open(dir)\n	return l, err\n}\n\n// removeEmpty"),
    ("the lock is that of whatever has the name", LOCK_UNIX, "	return &lock{f: d, theirs: true}, nil", "	return open(d.Name(), \"\")"),
    ("the lock closes the caller's directory", LOCK_UNIX, "	if !l.theirs {", "	if true {"),
    ("a name is opened whatever it is", UNIX, "|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK", ""),
    ("the files are written by their names", PLACE, "layScanFile(l.root, name, data, 0o600)", "os.WriteFile(filepath.Join(l.dir, name), data, 0o600)"),
    ("the directories are made by their names", STORE, "layScanDir(laid.root, scanNeutral, 0o700)", "errors.Join(layScanDir(laid.root, scanNeutral, 0o700), os.MkdirAll(filepath.Join(laid.dir, scanNeutral), 0o700))"),
    ("the root is that of whatever has the name", PLACE, "	if err == nil && !os.SameFile(held, inside) {", "	if err == nil && held == inside {"),
    ("opening the root waits for a pipe", PLACE, "l.dir + string(filepath.Separator) + \".\"", "l.dir"),
    ("the root stays open", PLACE, "		_ = l.root.Close()\n", ""),
    ("a record that is no file is read", PLACE, "err != nil || !info.Mode().IsRegular()", "err != nil"),
    ("without the lock anything that is empty goes", PLACE, "	if !there.IsDir() || !isOwn(there) {\n		return errNotHeld\n	}\n	_ = os", "	_ = there\n	_ = os"),
    ("without the lock what is not empty goes too", PLACE, "	return os.Remove(dir)\n", "	return os.RemoveAll(dir)\n"),
    ("the lock's file keeps the directory", PLACE, "	_ = os.Remove(filepath.Join(dir, scanLockFile))\n", ""),
    ("a wait that ended before it began is a held lock", PLACE, "	if err := wait.Err(); err != nil {", "	if err := wait.Err(); false {"),
    ("a wait that ended before the layout's lock is a held lock", PLACE, "	if err := ctx.Err(); err != nil {\n		return nil, err\n	}\n	held", "	held"),
    ("the lock is taken by the name", PLACE, "dirlock.LockOpen(ctx, held, scanLockFile)", "dirlock.Lock(ctx, dir, scanLockFile)"),
    ("what could not be locked stays open", PLACE, "	if err != nil {\n		_ = held.Close()\n", "	if err != nil {\n"),
    # What gitleaks cannot open by the whole path.
    ("a start does not look whether the longest path fits", PLACE, "	if err := p.longestFits(); err != nil {", "	if err := p.longestFits(); false {"),
    ("the longest path is taken for one byte shorter", PLACE, "strings.Repeat(\"x\", configspec.MaxPathBytes)", "strings.Repeat(\"x\", configspec.MaxPathBytes-1)"),
    ("a start asks for a name that is known before", PLACE, "newScanDirName(), scanPaths", "scanDirPrefix+strings.Repeat(\"0\", 32), scanPaths"),
    ("a file is not looked for by its whole path", PLACE, "	if _, err := os.Lstat(filepath.Join(l.dir, name)); err != nil {", "	if _, err := os.Lstat(filepath.Join(l.dir, name)); false {"),
    # What does not fit.
    ("the commit's write error is ignored", STORE, "neutralName(len(entries))), raw); err != nil {", "neutralName(len(entries))), raw); false {"),
    ("a neutral copy's write error is ignored", STORE, "neutralName(i)), content); err != nil {", "neutralName(i)), content); false {"),
    ("a named copy's write error is ignored", STORE, "laid.write(target, content); err != nil {", "laid.write(target, content); false {"),
    ("the neutral directory's error is ignored", STORE, "layScanDir(laid.root, scanNeutral, 0o700); err != nil {", "layScanDir(laid.root, scanNeutral, 0o700); false {"),
    ("a named directory's error is ignored", STORE, "layScanDir(laid.root, filepath.Dir(target), 0o700); err != nil {", "layScanDir(laid.root, filepath.Dir(target), 0o700); false {"),
    ("the neutral directory's error is not the scanner's", STORE, "	if err := layScanDir(laid.root, scanNeutral, 0o700); err != nil {\n		return Staged{}, scanLayout(inTemp, err)", "	if err := layScanDir(laid.root, scanNeutral, 0o700); err != nil {\n		return Staged{}, err"),
    ("a named directory's error is not the scanner's", STORE, "0o700); err != nil {\n				return Staged{}, scanLayout(inTemp, err)", "0o700); err != nil {\n				return Staged{}, err"),
    ("a full space is not the scanner's failure", PLACE, 'fmt.Errorf("%w: the files could not be laid out %s: %s", ErrScanner, where, cause(err))', 'fmt.Errorf("the files could not be laid out %s: %s", where, cause(err))'),
    ("an error repeats the path", PLACE, "ErrScanner, where, cause(err))", "ErrScanner, where, err.Error())"),
    ("an error does not say which directory", PLACE, "ErrScanner, where, cause(err))", "ErrScanner, inTemp, cause(err))"),
    ("out of time is not said", PLACE, "	if errors.Is(ctx.Err(), context.DeadlineExceeded) {", "	if false {"),
]


def run(work, number, mutant):
    label, source, old, new = mutant
    text = (ROOT / source).read_text(encoding="utf-8")
    if text.count(old) != 1:
        return label, f"NOT APPLIED: the text to change is there {text.count(old)} times"
    changed, overlay = pathlib.Path(work, f"{number}.go"), pathlib.Path(work, f"{number}.json")
    changed.write_text(text.replace(old, new), encoding="utf-8")
    overlay.write_text(json.dumps({"Replace": {str(ROOT / source): str(changed)}}), encoding="utf-8")
    out = subprocess.run(["go", "test", "-json", "-count=1", "-failfast", "-timeout=300s", f"-overlay={overlay}", "-run", RUN, "./" + PKG, "./internal/dirlock"], cwd=ROOT, capture_output=True, text=True)
    events = [json.loads(line) for line in out.stdout.splitlines() if line.startswith("{")]
    failed = sorted({e["Test"] for e in events if e.get("Action") == "fail" and "/" not in e.get("Test", "/")})
    if not any(e.get("Action") == "run" for e in events):
        return label, "DOES NOT BUILD"
    if out.returncode == 0:
        return label, "SURVIVED"
    return label, "detected " + (" ".join(failed) or "(the run ended without a verdict)")


def main():
    # Part of a label, for each argument: only the mutants with one of them.
    chosen = [m for m in MUTANTS if not sys.argv[1:] or any(a in m[0] for a in sys.argv[1:])]
    with tempfile.TemporaryDirectory() as work, concurrent.futures.ThreadPoolExecutor(int(os.environ.get("AT_ONCE", "3"))) as pool:
        if run(work, "control", ("control", PLACE, "package configrepo", "package configrepo"))[1] != "SURVIVED":
            sys.exit("control: the unchanged code does not pass")
        print("control: pass", flush=True)
        good = 0
        for label, state in pool.map(lambda m: run(work, *m), enumerate(chosen)):
            good += state.startswith("detected Test")
            print(f"{label}: {state}", flush=True)
    print(f"{good}/{len(chosen)} detected")
    sys.exit(good != len(chosen))


main()
