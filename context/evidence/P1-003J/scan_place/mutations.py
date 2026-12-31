"""Breaks each rule of the scan's place and of the scan to the end (ADR-014, additions of 2026-12-26 and 27) and expects a test to notice.

From the repository's root: python3 context/evidence/P1-003J/scan_place/mutations.py
What needs another user is run by linux.sh.
Nothing in the working tree is changed (go test -overlay). Exit status 1 when a mutant survives, does not build, or ends without a test that failed.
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
PLACE, UNIX, STORE, SCAN, WHOLE = (PKG + n for n in ("scanplace.go", "scanplace_unix.go", "store.go", "scan.go", "scanwhole.go"))
SERVICE = PKG + "service.go"
SENT, PACK = PKG + "sent.go", "internal/configspec/pack.go"
GATEWAY, PLANE = "internal/gateway/config.go", "internal/controlplane/auth.go"
REST = "internal/controlplane/config.go"
GIT = "internal/gitexec/gitexec.go"
RESEND, SYNC, CLIENT = "internal/worker/configsync/resend.go", "internal/worker/configsync/sync.go", "internal/worker/client.go"
LOCK, LOCK_UNIX = "internal/dirlock/dirlock.go", "internal/dirlock/dirlock_unix.go"
RUN = "TestTheNewOnes|TestARemoval|TestTheScan|TestAFull|TestAStart|TestTheSweep|TestOpen|TestTheTemporary|TestTheSelfTest|TestTheOwner|TestARecord|TestALink|TestASweep|TestALayout|TestNoSecret|TestAnError|TestWaiting|TestLayouts|TestNoDescriptor|TestATaken|TestOnlyTheDirectory|TestWhoStopped|TestRemoveEmpty|TestLock|TestNothingIsWritten|TestTheRoot|TestAFileGitleaks|TestTheLockIs|TestAText|TestManySuch|TestAFile|TestARule|TestASecret|TestTheLine|TestPieces|TestTheEnd|TestNames|TestAGitleaks|TestAPlace|TestWhatWas|TestTheTestKeys|TestWhatIsFound|TestNoOrdinary|TestOutOfTime|TestAFailedQuestion|TestWhatCannot|TestAWaiting|TestTheSameCommitSent|TestWhatWasChecked|TestWhatWaits|TestOneThat|TestACheck|TestWhatBecomes|TestTry|TestRestoreTwice|TestTheLockOf|TestARequest|TestAGitThat|TestALock|TestWhatIsSet|TestStagingIs|TestStagedCommits|TestTheRecord|TestWhatCould|TestAFailedPublication|TestTheSameCommitAgain|TestFailuresDo|TestAPublicationOf|TestAReadThat|TestADirectoryOfAnOlder|TestAFailureTakes|TestAGoodOne|TestANewerOne|TestAPack|TestARepositoryThat|TestASmallPack|TestAnother|TestTheAnswer|TestTheLargestDir|TestTheNextUpload|TestWhatIsPlaced|TestARecordOfAnother|TestNothingCan|TestNothingIsPlaced|TestAnAnswer|TestTheOldest|TestAnotherPolicy|TestARoom|TestReceiveRefuses|TestAMalformed|TestAFaultHere|TestWhatTheRepository|TestAQuestion|TestADamaged|TestRestoreChecks|TestOneUploadMends|TestNothingIsTaken|TestHowItIs|TestANewFile|TestTheTrial|TestAnAnswerAbout|TestACommitWith|TestItIsMended|TestWhatIsMended|TestNoGitRuns|TestAPublicationReads|TestAPublicationThat|TestWhatIsRefused|TestTheReader|TestWhatAnOlder|TestAReader|TestTheWorst|TestADelta|TestReadPack|TestTheEdges|TestWhatIsLeft|TestContents|TestARestored|TestWhatIsHarmed|TestOnlyItsOwn|TestTheProcessEnds|TestTwoUploadsMend|TestAtMostEight|TestNoYounger|TestWhatIsOfNoUse|TestWhatIsOver|TestARenewal|TestWhatCame|TestTheForms"
# Of the packages that say why a scan could not be done, and that end it with the call.
SAID = "TestPublishConfig|TestAFailureIsLogged|TestTheStoreStopsWithTheCall|TestTheCheckHasItsOwnTime|TestAPublicationWithoutItsClient|TestTheAnswerWaitsForTheCheck"
# Of git, and of the Worker, which asks it too.
ASKED = "TestHowGitFailed|TestAGitThatIsKilled|TestAConflictStays"
# Of what a Worker does when its publication fails.
AGAIN = "TestAFaultOfTheServer|TestAFaultAfterARefusal|TestAfterAFault|TestAFailingWorker|TestTheSameCommit|TestWhatWasPublished|TestABrokenConnection"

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
    ("a layout is not looked at after the scan", STORE, "	if err := laid.intact(); err != nil {", "	if err := laid.intact(); false {"),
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
    ("the directories are made by their names", PLACE, "layScanDir    = (*os.Root).MkdirAll", "layScanDir = func(r *os.Root, name string, mode fs.FileMode) error { return errors.Join(r.MkdirAll(name, mode), os.MkdirAll(filepath.Join(r.Name(), name), mode)) }"),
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
    ("a start asks for a name that is known before", PLACE, "newScanDirName(), scanNamed", "scanDirPrefix+strings.Repeat(\"0\", 32), scanNamed"),
    ("a file is not looked for by its whole path", PLACE, "	if _, err := os.Lstat(filepath.Join(l.dir, name)); err != nil {", "	if _, err := os.Lstat(filepath.Join(l.dir, name)); false {"),
    # What does not fit.
    ("a directory's error is ignored", WHOLE, "layScanDir(w.l.root, parent, 0o700); err != nil {", "layScanDir(w.l.root, parent, 0o700); false {"),
    ("a copy's write error is ignored", WHOLE, "if err := w.l.write(name, data); err != nil {", "if err := w.l.write(name, data); false {"),
    ("a directory's error is not the scanner's", WHOLE, "\t\t\t\treturn notLaidOut(ctx, inTemp, err)\n", "\t\t\t\treturn err\n"),
    ("out of time between two copies is no room", WHOLE, "\t\t\treturn notLaidOut(ctx, inTemp, err)\n\t\t}\n\t\tname", "\t\t\treturn scanLayout(inTemp, err)\n\t\t}\n\t\tname"),
    ("a full space is not the scanner's failure", PLACE, 'fmt.Errorf("%w: the files could not be laid out %s: %s", ErrScanner, where, cause(err))', 'fmt.Errorf("the files could not be laid out %s: %s", where, cause(err))'),
    ("an error repeats the path", PLACE, "ErrScanner, where, cause(err))", "ErrScanner, where, err.Error())"),
    ("an error does not say which directory", PLACE, "ErrScanner, where, cause(err))", "ErrScanner, inTemp, cause(err))"),
    ("out of time is not said", PLACE, "	if errors.Is(ctx.Err(), context.DeadlineExceeded) {", "	if false {"),
    # Every file to its end (the addition of 2026-12-27).
    ("a neutral copy without its end is accepted", WHOLE, "\t\tmissed[c.source] = true\n\t}\n\n\t// Under", "\t\t_ = c\n\t}\n\n\t// Under"),
    ("a copy laid out again without its end is accepted", WHOLE, "\t\tmissed[c.source] = true\n\t}\n\n\tif len", "\t\t_ = c\n\t}\n\n\tif len"),
    ("what gitleaks passes over is refused", WHOLE, "\t\t\tif !passed[look] {", "\t\t\tif passed[look] || true {"),
    ("what it does not say it passes over is taken for that", WHOLE, "\t\t\tpassed[l] = false\n", "\t\t\tpassed[l] = true\n"),
    ("what it passes over is not asked for by its name", WHOLE, "looks := []string{\"-\" + base}", "looks := []string{\"-x\"}"),
    ("nor by its ending", WHOLE, "ext != \"\" && ext != base", "ext == base && ext != \"\""),
    ("a question stands for names of another case", WHOLE, "fmt.Sprintf(\"%06d-%s%s\", len(asked), firstPiece, l)", "fmt.Sprintf(\"%06d-%s%s\", 0, firstPiece, l)"),
    ("a question is not called like the copy", WHOLE, "fmt.Sprintf(\"%06d-%s%s\", len(asked), firstPiece, l)", "fmt.Sprintf(\"asked%d%s\", len(asked), l)"),
    ("a long file is only in pieces", WHOLE, "\t\tif n := len(pieces); n > 1 {", "\t\tif n := len(pieces); false && n > 1 {"),
    ("nor uncut under its own name", WHOLE, "own = append(own, named{asItIs", "_ = append(own, named{asItIs"),
    ("an uncut copy says what its cut left of another rule's", WHOLE, "said.rule != s.rule && !p.uncut", "said.rule != s.rule"),
    ("a place found by one rule hides that of another", WHOLE, "said.rule != s.rule && !p.uncut", "false"),
    ("an uncut copy needs an end", WHOLE, "!c.uncut && !ended[c.name]", "!ended[c.name]"),
    ("the end is not asked for", WHOLE, "!c.uncut && !ended[c.name]", "false"),
    ("the end of one copy is that of all", WHOLE, "!c.uncut && !ended[c.name]", "!c.uncut && len(ended) == 0"),
    ("a file passed over is read out of no line", SCAN, "skipping (?:file: global allowlist|archive", "skipping (?:nothing|archive"),
    ("nor an archive", SCAN, "|archive: exceeds max archive depth)", "|nothing)"),
    ("a question that failed is answered", SCAN, "\tif ctx.Err() != nil || err != nil && !(errors.As(err, &exit) && exit.ExitCode() == leaksFound) {", "\tif errors.As(err, &exit) && false {"),
    ("a neutral copy without its end gets no second look", WHOLE, "w.lookTwice(ctx, scanNeutral, neutral)", "w.look(ctx, scanNeutral, neutral)"),
    ("nor does one that is laid out again", WHOLE, "w.lookTwice(ctx, scanEndings, again)", "w.look(ctx, scanEndings, again)"),
    ("the second look is like the first", WHOLE, "\tif err := w.drawLead(); err != nil {\n\t\treturn nil, err\n\t}\n\treturn w.look", "\treturn w.look"),
    ("the end is the same for every scan", WHOLE, "		mark[i] = letters[n]", "		_ = n\n		mark[i] = letters[0]"),
    ("what is before a copy is the same for every scan", WHOLE, "bytes.Repeat([]byte(\"\\n\"), 1+n)", "bytes.Repeat([]byte(\"\\n\"), 1+n-n+26)"),
    ("nothing is before a copy", WHOLE, "bytes.Repeat([]byte(\"\\n\"), 1+n)", "bytes.Repeat([]byte(\"\\n\"), 0*n)"),
    ("the pieces do not overlap", WHOLE, "cutBefore(content, end-pieceOverlap)", "end"),
    ("the pieces overlap by little", WHOLE, "pieceOverlap = 25_000", "pieceOverlap = 1_000"),
    ("a piece is longer than what gitleaks reads at once", WHOLE, "pieceBytes   = 90_000", "pieceBytes   = 140_000"),
    ("a file is one piece", WHOLE, "		if end-from > pieceBytes {", "		if false {"),
    ("a cut is not moved to a line's end", WHOLE, "LastIndexByte(near, '\\n'); i >= 0", "LastIndexByte(near, '\\n'); i < -1"),
    ("a cut is not moved out of a word", WHOLE, "[]<>|&\"); i >= 0 {", "[]<>|&\"); i < -1 {"),
    ("a line is that of the piece", WHOLE, "line: line, lines: lines, data: data}", "line: 1, lines: lines, data: data}"),
    ("a line is that of the copy", WHOLE, "p.line+line-lead-1", "p.line+line-1+0*lead"),
    ("a line of an uncut copy is that of a piece", WHOLE, "\t\tlead = 0\n", "\t\tlead += 0\n"),
    ("a line may be after the file's last", WHOLE, "min(max(p.line+line-lead-1, p.line), last)", "max(p.line+line-lead-1, p.line+0*last)"),
    ("a place is said twice", WHOLE, "said.piece != s.piece && said.from", "false && said.from"),
    ("a file the scanner was not given is taken", WHOLE, "laid[f.File]\n		if !ok {", "laid[f.File]\n		if !ok && false {"),
    ("what was scanned stays until the check ends", WHOLE, "w.l.root.RemoveAll(dir); err != nil", "error(nil); err != nil"),
    ("what was scanned stays and the next is laid out", WHOLE, "	if err := w.clear(dir); err != nil {", "	if err := w.clear(dir); false {"),
    ("what was asked about stays and the next is laid out", WHOLE, "	if err := w.clear(scanAsked); err != nil {", "	if err := w.clear(scanAsked); false {"),
    ("a file that was not asked about is passed over", WHOLE, "		l, ok := look[name]\n		if !ok {", "		l, ok := look[name]\n		if !ok && false {"),
    ("a file passed over may be anywhere", SCAN, "leak{RuleID: \"passed over\", File: file}", "leak{RuleID: \"passed over\", File: filepath.Join(dir, filepath.Base(file))}"),
    ("a quoted path is not read", SCAN, "strconv.Unquote(m[1])", "strconv.Unquote(\"\")"),
    ("a missed file hides a secret", STORE, "	if err != nil && len(found) == 0 {", "	if err != nil {"),
    ("a missed file is not an error", STORE, "	if err != nil && len(found) == 0 {", "	if false {"),
    ("the files are not scanned by their names", STORE, "laid, sources, pathsOK)", "laid, sources, false && pathsOK)"),
    ("the commit is not scanned", STORE, "	sources = append(sources, source{\"\", raw})\n", ""),
    ("the error is not the scanner's", WHOLE, "func (e *NotScannedError) Unwrap() error { return ErrScanner }", "func (e *NotScannedError) Unwrap() error { return nil }"),
    ("the number of a file is that of its place", WHOLE, "\t\t\tout.First = out.Files\n", "\t\t\tout.First = i\n"),
    ("the commit is counted as a file", WHOLE, "\t\t\tout.Commit = out.Commit || missed[i]\n\t\t\tcontinue\n", "\t\t\tout.Commit = out.Commit || missed[i]\n"),
    ("nothing says that it was the commit", WHOLE, "\tif e.Commit {\n\t\tattrs", "\tif false {\n\t\tattrs"),
    ("a number is said where there is no file", WHOLE, "\tif e.Missed > 0 {\n\t\tattrs", "\tif true {\n\t\tattrs"),
    ("the self-test takes a finding in the clean file", SCAN, "if h.source == clean || h.source == passed {", "if h.source == passed {"),
    ("nor in the one that is passed over", SCAN, "if h.source == clean || h.source == passed {", "if h.source == clean {"),
    ("the self-test asks no rule about names", SCAN, "if !in[own] || !in[ending] {", "if false {"),
    ("nor where it passes over a directory", SCAN, "if !in[own] || !in[ending] {", "if !in[own] {"),
    ("nor under a file's own name", SCAN, "if !in[own] || !in[ending] {", "if !in[ending] {"),
    ("the ends count as findings", SCAN, "		if len(leaks)-ends == limit {", "		if len(leaks) == limit {"),
    ("any number of ends is read", SCAN, "ends++; ends > maxEnds", "ends++; false"),
    ("the self-test does not ask for the ends", SCAN, "errors.As(err, &notWhole) {", "errors.As(err, &notWhole) && false {"),
    ("the self-test does not ask for the second text", SCAN, "	if !at[[2]int{begins, 2}] {", "	if false {"),
    ("the self-test does not ask for every key", SCAN, "		if !at[[2]int{long, line}] {", "		if !at[[2]int{long, line}] && false {"),
    ("a test key may make a word", SCAN, "const alphabet = \"bcdfgh", "const alphabet = \"abcdefgh"),
    # What waits is published only when this process checked it.
    ("a commit another process let wait counts as checked", STORE, "	return ok && !over && o == outcomeOf(st)\n", "	return true || ok && !over && o == outcomeOf(st)\n"),
    ("what its record says is not compared", STORE, "	return ok && !over && o == outcomeOf(st)\n", "	return ok && !over\n"),
    ("what passed the second check is not remembered", STORE, "	s.remember(k, found)\n", "	_ = found\n"),
    ("another scope's check counts", STORE, "	o, ok := s.checked[scopedCommit{k, st.Commit}]\n", "	o, ok := s.checked[scopedCommit{k, st.Commit}]\n	for w, any := range s.checked {\n		if w.commit == st.Commit {\n			o, ok = any, true\n		}\n	}\n"),
    ("objects that are gone are the sender's fault", STORE, "return strings.HasPrefix(rule, \"bundle.\") }", "return false }"),
    ("a second check takes no turn", STORE, "	s.sweepDue()\n	done, err := s.takeTurn(ctx)\n	if err != nil {\n		return Staged{}, err\n	}\n	defer done()\n	st, err :=", "	s.sweepDue()\n	st, err :="),
    ("what was checked is kept without a limit", STORE, "	if len(s.checked) >= maxChecked {", "	if false {"),
    ("what was checked is kept after its time", STORE, "		if !now.Before(o.until) {", "		if false {"),
    ("a check counts after its time", STORE, "	over := !s.now().Before(o.until)\n", "	over := false\n"),
    ("a check at a publication sweeps nothing", STORE, "	s.sweepDue()\n	done, err := s.takeTurn(ctx)\n", "	done, err := s.takeTurn(ctx)\n"),
    # A record that cannot be read is not one that is not there.
    ("the record of another commit will do", STORE, " || st.Commit != commit {", " {"),
    # What becomes of a waiting commit: one judge, one lock, one move.
    ("nobody takes the lock", STORE, "	release, err = dirlock.Lock(ctx, staging, stagingLock)\n", "	release, err = func() {}, error(nil)\n"),
    ("a sweep does not take the lock", STORE, "	release, err := dirlock.Try(staging, stagingLock)\n", "	release, err := func() {}, error(nil)\n"),
    ("a publication removes without the lock", STORE, "	release, err := s.own(ctx, s.stagingDir(k))\n", "	release, err := func() {}, ctx.Err()\n"),
    ("a lock that is not free is a fault", STORE, "		return nil, errStagingHeld\n", "		return nil, err\n"),
    ("the files are deleted before the name is free", STORE, "rename(from, to); failed != nil", "errors.Join(os.RemoveAll(from), os.Mkdir(to, 0o700)); failed != nil"),
    ("what could not be removed keeps its date", STORE, "			_ = os.Chtimes(dir, time.Unix(0, 0), time.Unix(0, 0))\n", "			continue\n"),
    ("what cannot be read is damaged", STORE, "	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errDamagedRecord) {\n		return e, nil", "	if true {\n		return e, nil"),
    ("what is damaged cannot be read", STORE, "	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errDamagedRecord) {\n		return e, nil", "	if errors.Is(err, fs.ErrNotExist) {\n		return e, nil"),
    ("what has no record cannot be read", STORE, "	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errDamagedRecord) {\n		return e, nil", "	if errors.Is(err, errDamagedRecord) {\n		return e, nil"),
    ("what cannot be read is never over", STORE, "time.Time.Compare); e.over(now) {", "time.Time.Compare); false {"),
    ("a date ahead is a date", STORE, "e.waits = !later(at, now) && ", "e.waits = "),
    ("a clock put right by seconds makes it unknown", STORE, "at.After(than.Add(maxAhead))", "at.After(than)"),
    ("the directory's time does not count", STORE, "[]string{filepath.Join(dir, stagedFile), dir}", "[]string{filepath.Join(dir, stagedFile)}"),
    ("what is over waits", STORE, " && now.Before(record.ExpiresAt())\n", "\n"),
    ("a sweep removes nothing that is over", STORE, "there.over(now) {\n				over", "false && there.over(now) {\n				over"),
    ("what cannot be read is not one of the eight", STORE, "			since[e.Name()] = there.since\n", "			if err != nil {\n				continue\n			}\n			since[e.Name()] = there.since\n"),
    ("what is of no use is not one of the eight", STORE, "			since[e.Name()] = there.since\n", "			if err == nil && !there.waits {\n				continue\n			}\n			since[e.Name()] = there.since\n"),
    ("the newest goes", STORE, "cmp.Or(of[b]-of[a], since[a].Compare(since[b]), strings.Compare(a, b))", "cmp.Or(of[b]-of[a], since[b].Compare(since[a]), strings.Compare(a, b))"),
    ("nine wait", STORE, "\t\tsurplus, useless, err = s.beyondTheLimit(staging, staged.Commit, maxStaged-1)\n", "\t\tsurplus, useless, err = s.beyondTheLimit(staging, staged.Commit, maxStaged)\n"),
    ("the new one stays though it does not wait", STORE, "{ return goes(staged.Commit) }", "{ return goes() }"),
    ("the oldest stays and nobody is told", STORE, "\t\tdirs, failed := makeRoom(staging, surplus, useless)\n\t\tgone, err = append(gone, dirs...), failed\n", "\t\tdirs, _ := makeRoom(staging, surplus, useless)\n\t\tgone = append(gone, dirs...)\n"),
    ("the oldest stays when one is added", STORE, "\t\tgone, err = append(gone, dirs...), failed\n", "\t\tgone, err = append(gone, dirs...), failed\n\t\tfor _, dir := range dirs {\n\t\t\t_ = os.Rename(dir, filepath.Join(staging, surplus[0]))\n\t\t}\n"),
    ("the oldest goes before the new one has its place", STORE, "\t\town.free()\n\t\ts.step(\"place\"", "\t\t_, _ = aside(staging, surplus...)\n\t\tsurplus = nil\n\t\town.free()\n\t\ts.step(\"place\""),
    ("a room is renamed without its lock", STORE, "	if err != nil && runtime.GOOS == \"windows\" {\n", "	if err != nil && runtime.GOOS != \"\" {\n"),
    ("a missing object says so whatever git complains of", STORE, "	if complained {\n		err = errors.New(\"git found", "	if false {\n		err = errors.New(\"git found"),
    ("what cannot be read waits for the date it was written with", STORE, "slices.MaxFunc(changes, time.Time.Compare); e.over", "slices.MaxFunc(append(dates, changes...), time.Time.Compare); e.over"),
    ("what is good goes by the date of its directory", STORE, "		if e.waits {\n			e.since = at\n		}\n", ""),
    ("another policy version waits its turn", STORE, " || there.waits && there.record.PolicyVersion == PolicyVersion\n", " || there.waits\n"),
    ("a record may be later than its directory", STORE, " && !later(at, e.last) && ", " && "),
    ("what cannot be read goes by the dates a copy gave it", STORE, "slices.MaxFunc(changes, time.Time.Compare); e.over", "slices.MaxFunc(dates, time.Time.Compare); e.over"),
    ("the directory is not given the record's date", STORE, ", os.Chtimes(work, at, at))", ")"),
    ("staging that cannot be listed is empty", STORE, "		return nil, 0, fmt.Errorf(\"configrepo: list staging: %w\", err)\n", "		return nil, 0, nil\n"),
    ("the time of the record's file does not count", STORE, "[]string{filepath.Join(dir, stagedFile), dir}", "[]string{dir}"),
    ("the record's own time does not count", STORE, "		if at.After(e.last) {\n			e.last = at\n		}\n", ""),
    ("what is of no use goes by its age", STORE, "cmp.Or(of[b]-of[a], since[a].Compare(since[b]), strings.Compare(a, b))", "cmp.Or(since[a].Compare(since[b]), strings.Compare(a, b))"),
    ("what cannot be read goes first", STORE, "return unread != nil || there.waits", "return unread == nil && there.waits"),
    ("a sweep leaves nine", STORE, "s.beyondTheLimit(staging, \"\", maxStaged)", "s.beyondTheLimit(staging, \"\", maxStaged+1)"),
    ("a sweep does not look at the limit", STORE, "\tsurplus, useless, _ := s.beyondTheLimit(staging, \"\", maxStaged)\n", "\tvar surplus []string\n\tvar useless int\n"),
    ("a request does not hold its directory", STORE, "		free, err = dirlock.Try(r.work, stagingLock)\n", "		free = func() {}\n"),
    ("a request does not look whether its directory is there", STORE, "		_, err = os.Lstat(r.work)\n", ""),
    ("the lock is free before the directory has another name", STORE, "\tdirs, err = aside(staging, name)\n\tfree()\n", "\tfree()\n\tdirs, err = aside(staging, name)\n"),
    ("a lock that cannot be asked for is nobody's", STORE, "\t\t} else if err != nil {\n\t\t\treturn nil, err\n\t\t}\n\t}\n\tdirs, err = aside", "\t\t} else if err != nil {\n\t\t\tfree = func() {}\n\t\t}\n\t}\n\tdirs, err = aside"),
    ("what is behind a link is asked for its lock", STORE, "err != nil || info.IsDir() {\n		if free, err", "err != nil || info != nil {\n		if free, err"),
    ("a sweep takes the directory of a request that goes on", STORE, "errors.Is(err, dirlock.ErrBusy) {\n\t\t\treturn nil, nil\n", "errors.Is(err, dirlock.ErrBusy) {\n\t\t\tfree = func() {}\n"),
    ("what is left with a date ahead stays", STORE, "Sub(info.ModTime()).Abs() > unfinished", "Sub(info.ModTime()) > unfinished"),
    ("opening a record waits", STORE, "os.O_RDONLY|syscall.O_NONBLOCK, 0)", "os.O_RDONLY|0*syscall.O_NONBLOCK, 0)"),
    ("a record that is no file cannot be read", STORE, " && !errors.Is(err, errNotAFile) {", " {"),
    ("a record of the scan is read whatever it is", PLACE, "raw, err := readSmall(record)", "raw, err := os.ReadFile(record)"),
    ("a request that ended is said to have waited", STORE, "	if ctx.Err() != nil {\n		return nil, ErrBusy\n	}\n	release, err = dirlock.Lock", "	release, err = dirlock.Lock"),
    ("nobody counts what goes for the limit", STORE, "		s.trimmed[filepath.Base(staging)] += len(more)\n", ""),
    ("a start does not say what went for the limit", SERVICE, "	s.logTrimmed()\n	return s, nil\n", "	return s, nil\n"),
    ("an upload does not say what went for the limit", SERVICE, "head, bundle)\n	s.logTrimmed()\n", "head, bundle)\n"),
    ("what went for the limit is said again", SERVICE, "	clear(s.store.trimmed)\n", ""),
    ("what was taken away meanwhile is an unknown commit", STORE, "; errors.Is(now, ErrUnknownCommit) {\n		return err\n", "; now != nil {\n		return now\n"),
    ("what was taken away meanwhile cannot be read", STORE, "	if _, now := s.Staged(k, commit); errors.Is(now, ErrUnknownCommit) {\n		return err\n	}\n", ""),
    ("what cannot be opened is a fault of git", STORE, "		return unreadableCommit(commit, closed)\n", "		return err\n"),
    ("a publication does not say that the commit cannot be read", STORE, "		return s.fault(k, st.Commit, err)\n", "		return err\n"),
    ("a call that was given up says that the commit cannot be read", STORE, "errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || telemetry.Class(err)", "errors.Is(err, context.DeadlineExceeded) || telemetry.Class(err)"),
    ("a call whose time is over says that the commit cannot be read", STORE, "errors.Is(err, context.DeadlineExceeded) || telemetry.Class(err) == telemetry.CodeScanTimeout {\n\t\treturn err\n", "false {\n\t\treturn err\n"),
    ("sweeps stand still when the clock was set back", STORE, " || since < 0\n", "\n"),
    ("a rollback leaves what it made", STORE, "{ made.leave() }", "{ _ = made }"),
    ("a lock that is held is taken", LOCK, "	if err == nil && ok {\n		return l.release, nil\n", "	if _ = ok; err == nil {\n		return l.release, nil\n"),
    # Why, for those who can do something about it.
    ("the gateway's log has no numbers", GATEWAY, "configrepo.NotScanned(err)", "configrepo.NotScanned(nil)"),
    ("the server's log has no numbers", PLANE, "configrepo.NotScanned(err)", "configrepo.NotScanned(nil)"),
    # The same commit again: it is tried, then it goes in beside what waits, and that goes.
    ("git is asked under the lock", STORE, "	there, err := s.stands(final, final)\n", "	_, _ = s.tried(ctx, view{gitDir: s.repoDir(k)}, own.work, staged)\n	there, err := s.stands(final, final)\n"),
    ("what is mended is not tried", STORE, "	if err != nil {\n		return Staged{}, errors.Join(errNotAsChecked, err)\n", "	if false {\n		return Staged{}, errors.Join(errNotAsChecked, err)\n"),
    ("the lock is free before anything has its place", STORE, "	there, err := s.stands(final, final)\n", "	release()\n	release = func() {}\n	there, err := s.stands(final, final)\n"),
    ("what waits is always placed anew", STORE, "\tif err == nil && there && hasPlace(s.look(staging, staged.Commit)) { // it waits, and goes on to\n\t\tif err = s.mend(final, own, is); err == nil {\n\t\t\terr = s.renew(final, own, &staged)\n\t\t}\n\t} else if err == nil {\n\t\tgone, err = s.place(final, own, &staged, is, there)\n", "\tif err == nil {\n\t\tgone, err = s.place(final, own, &staged, is, there && false)\n"),
    ("what waits is not mended", STORE, "		if err = s.mend(final, own, is); err == nil {\n", "		if err == nil {\n"),
    ("a failed mending ends with a new record", STORE, "		if err = s.mend(final, own, is); err == nil {\n", "		if err = s.mend(final, own, is); true {\n"),
    ("a link is followed", STORE, "\tif info.Mode()&fs.ModeSymlink != 0 {\n\t\tif there, err := s.look(", "\tif info.Mode()&fs.ModeSymlink != 0 {\n\t\treturn true, nil\n\t}\n\tif false {\n\t\tif there, err := s.look("),
    ("a link in what waits is changed", STORE, "err != nil || there.waits {\n			return false, unreadableCommit(", "err != nil && there.waits {\n			return false, unreadableCommit("),
    ("a link in what does not wait stays", STORE, "err != nil || there.waits {\n			return false, unreadableCommit(", "err != nil || there.waits || true {\n			return false, unreadableCommit("),
    ("what was changed after the trial goes in", STORE, "\t\twant[places[name]] = is[name]\n", "\t\twant[places[name]], _ = sum(filepath.Join(from, name))\n"),
    ("what is the same is written once more", STORE, "\tif now, _ := contents(to); maps.Equal(now, is) {\n", "\tif now, _ := contents(to); maps.Equal(now, is) && false {\n"),
    ("what goes is deleted", STORE, "\t\ts.step(\"mend\", from)\n\t\treturn done.move(from, to)\n", "\t\ts.step(\"mend\", from)\n\t\tif strings.HasPrefix(to, out) {\n\t\t\treturn os.RemoveAll(from)\n\t\t}\n\t\treturn done.move(from, to)\n"),
    ("two that go have one name", STORE, "strconv.Itoa(len(done))", "strconv.Itoa(len(done)*0)"),
    ("the mode of what waits stays", STORE, "	_ = os.Chmod(final, 0o700) // as they were made\n", ""),
    ("what is no directory stays in its place", STORE, "			err = goes(dir)\n", "			_ = goes\n"),
    ("a directory that is not there is not made", STORE, "\t\t\t\terr = move(made, dir)\n", "\t\t\t\t_ = made\n"),
    ("the modes in it stay", STORE, "		if err == nil { // so it is a directory, and no link\n			err = os.Chmod(dir, 0o700)\n		}\n", ""),
    ("what is behind a link at the commit's name gets a mode", STORE, "	there, err := s.stands(final, final)\n", "	_ = os.Chmod(final, 0o700)\n	there, err := s.stands(final, final)\n"),
    ("what is behind a link at objects gets a mode", STORE, "		if err == nil { // so it is a directory, and no link\n			err = os.Chmod(dir, 0o700)\n		}\n", "		if err == nil || dir == to {\n			err = errors.Join(err, os.Chmod(dir, 0o700))\n		}\n"),
    ("what is behind a link at objects/pack gets a mode", STORE, "		if err == nil { // so it is a directory, and no link\n			err = os.Chmod(dir, 0o700)\n		}\n", "		if err == nil || dir != to {\n			err = errors.Join(err, os.Chmod(dir, 0o700))\n		}\n"),
    ("what is behind a link gets a date", STORE, "		if info, err := os.Lstat(dir); err == nil && info.IsDir() {\n", "		if _, err := os.Lstat(dir); err == nil {\n"),
    ("what is behind a link is read", STORE, "\tif info.Mode()&fs.ModeSymlink != 0 {\n\t\treturn \"\", errALink\n\t}\n", "\tif info.Mode()&fs.ModeSymlink != 0 {\n\t\treturn \"0\", nil\n\t}\n"),
    ("the first that cannot go stops the others", STORE, "\t\t\tstuck = errors.Join(stuck, goes(path))\n", "\t\t\tif stuck = goes(path); stuck != nil {\n\t\t\t\treturn stuck\n\t\t\t}\n"),
    ("nobody hears why something did not go", STORE, "published, and what went is not needed\n\t\treturn errors.Join(errNotAsChecked, stuck)\n", "published, and what went is not needed\n\t\treturn errNotAsChecked\n"),
    ("a name that is taken is taken over", STORE, "; taken {\n\t\tfor name := range places {\n", "; taken && false {\n\t\tfor name := range places {\n"),
    ("a name that is taken is not seen", STORE, "\t\t\ttaken = taken || none == nil\n", "\t\t\ttaken = taken || none == nil && false\n"),
    ("every name is another", STORE, "; taken {\n\t\tfor name := range places {\n", "; taken || true {\n\t\tfor name := range places {\n"),
    ("the index comes first", STORE, "strings.Count(a, \".idx\") - strings.Count(b, \".idx\")", "strings.Count(b, \".idx\") - strings.Count(a, \".idx\")"),
    ("that the new files came is not written to the disk", STORE, "	if d, err := os.Open(filepath.Join(to, \"pack\")); err == nil {\n		_ = errors.Join(d.Sync(), d.Close())\n		s.step(\"synced\", to)\n	}\n", ""),
    ("what was there goes first", STORE, "\tplaces := freeNames(is, to)\n", "\tif was, err := os.ReadDir(filepath.Join(to, \"pack\")); err == nil {\n\t\tfor _, e := range was {\n\t\t\tif err := goes(filepath.Join(to, \"pack\", e.Name())); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t}\n\t}\n\tplaces := freeNames(is, to)\n"),
    ("what was there stays", STORE, "dir, e.Name())]; stays {\n", "dir, e.Name())]; stays || true {\n"),
    ("what came goes too", STORE, "dir, e.Name())]; stays {\n", "dir, e.Name())]; stays && dir == \".\" {\n"),
    ("what was there beside the packs stays", STORE, "\tfor _, dir := range []string{\".\", \"pack\"} {\n", "\tfor _, dir := range []string{\"pack\"} {\n"),
    ("a directory that cannot be written to stops it", STORE, "			if e.IsDir() { // to be moved", "			if false { // to be moved"),
    ("one that does not come is passed over", STORE, "filepath.Join(to, places[name])); err != nil {", "filepath.Join(to, places[name])); false {"),
    ("what was mended is not looked at", STORE, "\ts.step(\"mended\", final)\n\tif now, _ := contents(to); maps.Equal(now, want) {\n", "\ts.step(\"mended\", final)\n\tif now, _ := contents(to); now == nil || true {\n"),
    ("what was tried is read anew", STORE, "\tplaces := freeNames(is, to)\n", "\tis, _ = contents(from)\n\tplaces := freeNames(is, to)\n"),
    ("what is there goes before the new ones are looked at", STORE, "\tif !came(to, want) {\n\t\treturn s.undo(own, done, errNotAsChecked)\n\t}\n", ""),
    ("new ones that did not come stay beside what is there", STORE, "\tif !came(to, want) {\n\t\treturn s.undo(own, done, errNotAsChecked)\n\t}\n", "\tif !came(to, want) {\n\t\treturn errNotAsChecked\n\t}\n"),
    ("what went does not come back", STORE, "\treturn s.undo(own, done, errors.Join(errNotAsChecked, stuck))\n", "\treturn errors.Join(errNotAsChecked, stuck)\n"),
    ("what went comes back though the new ones are whole", STORE, "\tif came(to, want) { // and something", "\tif false { // and something"),
    ("the new ones go back first", STORE, "\tfor _, m := range slices.Backward(done) {\n", "\tfor _, m := range done {\n"),
    ("what cannot go back is removed", STORE, "\tif os.Remove(filepath.Join(own.work, \"out\")) != nil {\n", "\tif false {\n"),
    ("nobody hears that it could not be put back", STORE, "\t\ts.kept[filepath.Base(filepath.Dir(own.work))]++\n", ""),
    ("that it could not be put back is said again", SERVICE, "\tclear(s.store.kept)\n", ""),
    ("the new ones are not put in", STORE, "slices.SortedFunc(maps.Keys(places), indexLast)", "slices.SortedFunc(maps.Keys(map[string]string{}), indexLast)"),
    ("one that does not come leaves the others there", STORE, "filepath.Join(to, places[name])); err != nil {\n\t\t\treturn s.undo(own, done, err)\n", "filepath.Join(to, places[name])); err != nil {\n\t\t\treturn err\n"),
    ("the names alone say what it is", STORE, "\treturn fmt.Sprintf(\"%x\", sha1.Sum(raw)), nil\n", "\t_ = raw\n\treturn \"0\", nil\n"),
    ("the bytes alone say what it is", STORE, "\t\t\tis[name], err = sum(path)\n", "\t\t\t_ = name\n\t\t\tvar one string\n\t\t\tone, err = sum(path)\n\t\t\tis[one] = \"\"\n"),
    ("what cannot be read is what it is", STORE, "\traw, err := readUpTo(path, gitOutputLimit)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\treturn fmt", "\traw, _ := readUpTo(path, gitOutputLimit)\n\treturn fmt"),
    ("the trial does not read the files", STORE, "	if err := s.readWhole(ctx, from, staged.Commit); err != nil {\n		return nil, err\n", "	if err := s.readWhole(ctx, from, staged.Commit); false {\n		return nil, err\n"),
    ("the trial is a publication", STORE, "s.carry(ctx, from, to, staged, \"--local\")", "s.carry(ctx, from, repo, staged, \"--local\")"),
    ("the trial does not say how it ended", STORE, "	return is, errors.Join(err, os.RemoveAll(to.quarantine))\n", "	return is, errors.Join(nil, os.RemoveAll(to.quarantine))\n"),
    ("what the trial wrote stays", STORE, "	return is, errors.Join(err, os.RemoveAll(to.quarantine))\n", "	return is, err\n"),
    ("the objects of what was placed are not looked at", STORE, "!maps.Equal(now, is) || !s.takes(final, staged) {", "!maps.Equal(now, is) && false || !s.takes(final, staged) {"),
    ("the record of what was placed is not looked at", STORE, "!maps.Equal(now, is) || !s.takes(final, staged) {", "!maps.Equal(now, is) {"),
    ("the new one stays though something failed", STORE, "\t\terr = errors.Join(err, back())\n", "\t\t_ = back\n"),
    ("failures add up", STORE, "\t\tgone, err = makeRoom(staging, surplus, useless)\n\t}\n\tif err == nil {\n\t\ts.step(\"list\", final)", "\t}\n\tif err == nil {\n\t\ts.step(\"list\", final)"),
    ("what is beyond the limit stays and one more is placed", STORE, "\t\tgone, err = makeRoom(staging, surplus, useless)\n\t}\n\tif err == nil {\n\t\ts.step(\"list\", final)", "\t\tgone, _ = makeRoom(staging, surplus, useless)\n\t}\n\tif err == nil {\n\t\ts.step(\"list\", final)"),
    ("what is of no use and does not go keeps the next out", STORE, "\tgone, _ = aside(staging, surplus[:useless]...)\n", "\tif gone, err = aside(staging, surplus[:useless]...); err != nil {\n\t\treturn gone, err\n\t}\n"),
    ("one that waits and does not go is passed over", STORE, "\t\tif err != nil {\n\t\t\treturn gone, err\n\t\t}\n\t\tgone = append(gone, dirs...)\n\t}\n\treturn gone, nil\n", "\t\tif err != nil {\n\t\t\tcontinue\n\t\t}\n\t\tgone = append(gone, dirs...)\n\t}\n\treturn gone, nil\n"),
    ("a directory that may not be written to is not made writable", STORE, "\t\t\twritable(from)\n", "\t\t\t_ = writable\n"),
    ("nor a directory in the record's place", STORE, "\t\twritable(record)\n", ""),
    ("what is not the store's is made writable", STORE, "\t\tif isObjectID(name) || strings.HasPrefix(name, incomingPrefix) {\n\t\t\twritable", "\t\tif true {\n\t\t\twritable"),
    ("what another user owns is made writable", UNIX, "info.IsDir() && isOwn(info) && info.Mode()", "info.IsDir() && info.Mode()"),
    ("what is behind a link is made writable", UNIX, "\tdir, err := openDir(name)\n\tif err != nil {\n\t\treturn\n\t}\n\tdefer", "\tdir, err := os.Open(name)\n\tif err != nil {\n\t\treturn\n\t}\n\tdefer"),
    ("it becomes writable to others", UNIX, "dir.Chmod(0o700)", "dir.Chmod(0o770)"),
    ("every mode is changed", UNIX, " && info.Mode().Perm()&0o200 == 0 {", " {"),
    ("nobody hears what is stuck", STORE, "\t\t\t\ts.stuck[sc.Name()] = stuck\n", "\t\t\t\t_ = stuck\n"),
    ("each upload says what is stuck", STORE, "\treturn len(stay) + remove(slices.Concat(gone, dirs, more)...)\n", "\tstuck = len(stay) + remove(slices.Concat(gone, dirs, more)...)\n\ts.mu.Lock()\n\tif stuck > 0 {\n\t\ts.stuck[filepath.Base(staging)] = stuck\n\t}\n\ts.mu.Unlock()\n\treturn stuck\n"),
    ("what is stuck is said again", SERVICE, "\tclear(s.store.stuck)\n", ""),
    ("what gives way keeps the commit's name", STORE, "none == nil { // no directory: nothing waits in it", "none == nil && false { // no directory: nothing waits in it"),
    ("a failed publication takes away what waits", STORE, "	if _, closed := contents(s.stagedObjects(k, commit)); closed != nil", "	defer s.Discard(k, commit)\n	if _, closed := contents(s.stagedObjects(k, commit)); closed != nil"),
    ("a failed publication forgets the check", STORE, "	if _, closed := contents(s.stagedObjects(k, commit)); closed != nil", "	s.mu.Lock()\n	delete(s.checked, scopedCommit{k, commit})\n	s.mu.Unlock()\n	if _, closed := contents(s.stagedObjects(k, commit)); closed != nil"),
    ("objects that cannot be opened are a fault of git", STORE, "contents(s.stagedObjects(k, commit)); closed != nil {", "contents(s.stagedObjects(k, commit)); closed != nil && false {"),
    # A publication reads the whole revision.
    ("a publication does not read the revision", STORE, "	return s.readWhole(ctx, repo, st.Commit)\n", "	return nil\n"),
    ("a publication that cannot be read goes on", STORE, "	return s.readWhole(ctx, repo, st.Commit)\n", "	_ = s.readWhole(ctx, repo, st.Commit)\n	return nil\n"),
    ("a publication reads what waits and not the repository", STORE, "	return s.readWhole(ctx, repo, st.Commit)\n", "	return s.readWhole(ctx, view{gitDir: repo.gitDir, quarantine: objects}, st.Commit)\n"),
    ("what a publication cannot read is a fault of git", STORE, "\"cat-file\", \"--batch\")\n	if err != nil {\n		return unreadIfGit(err)\n", "\"cat-file\", \"--batch\")\n	if err != nil {\n		return err\n"),
    # What is published, and what is answered.
    ("the files are not read", STORE, "	for _, id := range sorted {\n", "	for _, id := range sorted[:0] {\n"),
    ("a commit that does not arrive is published", STORE, "	} else if !ok {\n		return fmt.Errorf(\"configrepo: the commit %s did not reach", "	} else if !ok && false {\n		return fmt.Errorf(\"configrepo: the commit %s did not reach"),
    ("a publication writes all once more", STORE, "quarantine: objects}, repo, st, \"--local\")", "quarantine: objects}, repo, st)"),
    ("a publication does not look at the objects", STORE, "\"index-pack\", \"--stdin\", strictObjects)", "\"index-pack\", \"--stdin\")"),
    ("what this process checked is not remembered", STORE, "	s.remember(k, staged)\n	return staged, nil\n", "	return staged, nil\n"),
    ("a good record is written again", STORE, "	for range 2 {\n		if s.takes(final, staged) {\n", "	for i := range 2 {\n		if i > 0 && s.takes(final, staged) {\n"),
    ("a refusal is asked about like a fault", STORE, "	case refused != nil:\n		return Staged{}, err\n	case err", "	case err"),
    ("a check does not compare the record", STORE, "		err == nil && outcomeOf(found) != outcomeOf(st): //", "		false && outcomeOf(found) != outcomeOf(st): //"),
    ("a check does not say that the commit cannot be read", STORE, "		return Staged{}, s.fault(k, commit, err)\n", "		return Staged{}, err\n"),
    # The record alone.
    ("another outcome is good", STORE, " || outcomeOf(there.record) != outcomeOf(*staged) {\n		return false\n", " {\n		return false\n"),
    ("what does not wait is good", STORE, "	if err != nil || !there.waits || outcomeOf(there.record) != outcomeOf(*staged) {\n", "	if err != nil || outcomeOf(there.record) != outcomeOf(*staged) {\n"),
    ("a record is written once, whatever the clock did", STORE, "	for range 2 {\n		if s.takes(final, staged) {\n", "	for range 1 {\n		if s.takes(final, staged) {\n"),
    ("the new record is not looked at", STORE, "	if !s.takes(final, staged) {\n		return errNotAsChecked\n	}\n	return nil\n", "	return nil\n"),
    ("a directory in the record's place stays", STORE, "	directory := err == nil && info.IsDir()\n", "	directory := err == nil && info.IsDir() && false\n"),
    ("a directory in the record's place does not come back", STORE, "		err = errors.Join(err, rename(was, record))\n", "		err = errors.Join(err)\n"),
    ("the mode of the directory stays", STORE, "	_ = os.Chmod(final, 0o700) // as it was made\n", ""),
    ("the answer has the date of this check", STORE, "	staged.StagedAt = there.record.StagedAt\n	return true\n", "	return true\n"),
    ("the answer is the record", STORE, "	staged.StagedAt = there.record.StagedAt\n	return true\n", "	*staged = there.record\n	return true\n"),
    # The whole of it.
    # Whose fault it is that git does not take a pack: it is read here, and only then.
    ("a git that was killed refused", STORE, "!errors.As(err, &refused) || !refused.Refused() {", "!errors.As(err, &refused) {"),
    ("the reader is asked whatever git did", STORE, "	if !errors.As(err, &refused) || !refused.Refused() {\n		return err\n", "	if !errors.As(err, &refused) && err == nil {\n		return err\n"),
    ("the reader lets in", STORE, "		return rejected(\"bundle.invalid\")\n	default:\n		return err\n", "		return rejected(\"bundle.invalid\")\n	default:\n		return nil\n"),
    ("what the reader cannot tell is the sender's", STORE, "	case unknown != nil:\n		return unknown\n", "	case unknown != nil:\n		return rejected(\"bundle.invalid\")\n"),
    ("every refusal is the sender's", STORE, "	case theirs:\n", "	case theirs || true:\n"),
    ("no refusal is the sender's", STORE, "	case theirs:\n", "	case theirs && false:\n"),
    ("a pack is unpacked without a limit", STORE, "append(append([]string{\"index-pack\", \"--stdin\", \"--fix-thin\"}, limits...), strictObjects)", "append([]string{\"index-pack\", \"--stdin\", \"--fix-thin\"}, strictObjects)"),
    ("git does not look at what was sent", STORE, "append(append([]string{\"index-pack\", \"--stdin\", \"--fix-thin\"}, limits...), strictObjects)", "append([]string{\"index-pack\", \"--stdin\", \"--fix-thin\"}, limits...)"),
    ("a rollback does not heed the door", STORE, "	return s.take(ctx, view{gitDir: repo.gitDir, quarantine: scratch}, bytes.NewReader(pack), func() (bool, error) {", "	return nil\n	return s.take(ctx, view{gitDir: repo.gitDir, quarantine: scratch}, bytes.NewReader(pack), func() (bool, error) {"),
    ("the checksum of the pack is not looked at", SENT, "if at < 0 || sha1.Sum(pack[:at]) != [sha1.Size]byte(pack[at:]) {", "if at < 0 {"),
    ("an object may be there twice", SENT, "; twice {", "; twice && false {"),
    ("a base that is no entry is this server's", SENT, "		case !starts[base]:\n			return errTheirs\n", "		case !starts[base]:\n			return noAnswer(\"base\")\n"),
    ("a delta that does not fit is this server's", SENT, "			if !ok {\n				return errTheirs\n", "			if !ok {\n				return noAnswer(\"delta\")\n"),
    ("a base of the repository is not asked for", SENT, "		if len(there) == 0 {\n			return r.nowhere(ctx)\n", "		if true {\n			return r.nowhere(ctx)\n"),
    ("unpacking does not heed the time", SENT, "			if err := ctx.Err(); err != nil {\n				return err\n			}\n			p := ready", "			p := ready"),
    ("reading the entries does not heed the time", SENT, "		left++\n		return ctx.Err()\n", "		left++\n		return nil\n"),
    ("looking at the names does not heed the time", SENT, "		if err := ctx.Err(); err != nil {\n			return err\n		}\n		of := true\n", "		of := true\n"),
    ("a stored object that is too large is the sender's", SENT, "				err = noAnswer(\"read \" + id)\n", "				err = errTheirs\n"),
    ("a malformed object is not seen", SENT, "		if isMalformed(r.held[id]) {\n", "		if isMalformed(r.held[id]) && false {\n"),
    ("what is named may be of another kind", SENT, "of = of && (there == \"\" || there == kind)", "of = of && true"),
    ("what is stored may be of another kind", SENT, "			if kind != unknown[id] {\n", "			if kind != unknown[id] && false {\n"),
    ("what is nowhere is not missed", SENT, "		if len(there) < len(unknown) {\n", "		if false {\n"),
    ("the last names are not asked for", SENT, "	return ask()\n", "	return nil\n"),
    ("what the repository lost is the sender's", SENT, "	if r.head != \"\" {\n", "	if false {\n"),
    ("what the sender left out is this server's", SENT, "			return unreadIfGit(err)\n		}\n	}\n	return errTheirs\n", "			return unreadIfGit(err)\n		}\n	}\n	return noAnswer(\"nowhere\")\n"),
    ("the files of the history are not looked at", SENT, "\"rev-list\", \"--objects\", \"--quiet\"", "\"rev-list\", \"--quiet\""),
    ("the paths of the tip are not looked at", SENT, "		err = r.layout(tip)\n", "		err = nil\n"),
    ("a commit with other headers is this server's", SENT, "	if !ok { // check refuses it too\n		return errTheirs\n", "	if !ok { // check refuses it too\n		return nil\n"),
    ("the paths are read from the repository alone", SENT, "		r.asked.known[id+\" \"+o.kind] = o.raw\n", "		_, _ = id, o\n"),
    ("a path against the rules is this server's", SENT, "	if errors.As(cmp.Or(err, v.err()), &refused) {\n		return errTheirs\n", "	if errors.As(cmp.Or(err, v.err()), &refused) && false {\n		return errTheirs\n"),
    ("a rollback does not look for a malformed directory", SENT, "if strings.HasSuffix(name, \" tree\") && isMalformed(object{\"tree\", raw}) {", "if false && raw == nil && name == \"\" {"),
    ("a reader that failed says that it is the sender", SENT, "	if errors.Is(err, errTheirs) {\n		return true, nil\n	}\n	return false, err\n}\n\n// malformedTree", "	if err != nil {\n		return true, nil\n	}\n	return false, err\n}\n\n// malformedTree"),
    ("a git that fails on the kinds says that they are gone", SENT, "		return nil, unreadIfGit(err)\n	}\n	lines :=", "		return kinds, nil\n	}\n	lines :="),
    ("half an answer about the kinds is one", SENT, "	if len(lines) != len(ids) {\n", "	if len(lines) > len(ids) {\n"),
    ("an answer about another object counts", SENT, "id == ids[n] && slices.Contains(", "slices.Contains("),
    ("that one is missing is not looked into", SENT, "		return kinds, missing(v, none, complained)\n", "		return kinds, missing(v, none, complained && false)\n"),
    ("a delta need not say how large its base is", SENT, "if n <= 0 || from != uint64(len(base)) {", "if n <= 0 || from == 1<<63 {"),
    ("a delta may make anything", SENT, "if n <= 0 || size > maxObjectBytes {", "if n <= 0 {"),
    ("an op of a delta that is none is passed over", SENT, "if op == 0 || int(op) > len(delta) {", "if int(op) > len(delta) {"),
    ("a delta may make more than it says of its own", SENT, "			if uint64(len(out)) > size {\n", "			if false {\n"),
    ("a delta may make more than it says of the base", SENT, " || uint64(len(out))+many > size {", " {"),
    ("a delta may make less than it says", SENT, "	if uint64(len(out)) < size {\n", "	if false {\n"),
    ("no number of bytes is none", SENT, "			many = 0x10000\n", "			many = 0\n"),
    ("a commit without a writer is well", SENT, "			if !ok || said == nil {\n				return true\n", "			if !ok || said == nil {\n				return false\n"),
    ("a commit may hold a zero byte", SENT, "if !ok || bytes.IndexByte(o.raw, 0) >= 0 {", "if !ok {"),
    ("a date may be any number", SENT, "strconv.ParseInt(said[1], 10, 64); err != nil {", "strconv.ParseInt(said[1], 10, 64); err != nil && false {"),
    ("a directory that is cut short is well", SENT, "			if len(rest) < sha1.Size {\n				return true\n", "			if len(rest) < sha1.Size {\n				return false\n"),
    ("any mode is well", SENT, "			default:\n				return true\n			}\n			for len(files)", "			default:\n			}\n			for len(files)"),
    ("a directory is sorted by its name", SENT, "				by += \"/\"\n", "				by += \"\"\n"),
    ("the order does not count", SENT, "last != \"\" && by+\"\\x00\" <= last+\"\\x00\",", "last == \"\" && is == \"\","),
    ("two directories of one name are well", SENT, "by+\"\\x00\" <= last+\"\\x00\"", "by+\"\\x00\" < last+\"\\x00\""),
    ("a file and a directory of one name are well", SENT, "len(files) > 0 && files[len(files)-1] == is,", "false,"),
    ("an id of zeros is well", SENT, "				bytes.Equal(rest[:sha1.Size], make([]byte, sha1.Size)):", "				false:"),
    ("the name of git's own directory is well", SENT, "strings.EqualFold(is, \".git\"), ", ""),
    ("a name with a slash is well", SENT, ", strings.Contains(is, \"/\"),", ","),
    ("a module of another repository is asked for", SENT, "			case \"160000\": // in another repository\n", "			case \"none\":\n"),
    ("a distance in a pack is one off", PACK, "				e.Back++\n", ""),
    ("an entry is not where it is", PACK, "			e.At = at()\n", "			e.At = at() + 1\n"),
    ("only the start of an entry is kept", PACK, "			keep = &content\n", "			_ = keep\n"),
    ("the end of a visit does not end the reading", PACK, "if err := visit(e); err != nil {", "if err := visit(e); err != nil && false {"),
    # What git answers: an object when it hashes to the id.
    ("a run reads on where the last one stopped", STORE, "pack.Seek(0, io.SeekStart)", "pack.Seek(0, io.SeekCurrent)"),
    ("a git that was killed said no", GIT, "&& exit.Exited():\n", ":\n"),
    ("a git that ends another way refused", GIT, "exit.ExitCode() == 128", "exit.ExitCode() > 0"),
    ("an object need not have its id", STORE, " || hex.EncodeToString(sum.Sum(nil)) != id {", " {"),
    ("the size of a large object is believed", STORE, " || hex.EncodeToString(sum.Sum(nil)) != id {", " || size <= int64(most) && hex.EncodeToString(sum.Sum(nil)) != id {"),
    ("no answer refuses what was sent", STORE, "	return noAnswer(\"read \" + id)\n", "	return rejected(\"bundle.invalid\")\n"),
    ("a time that is over is a fault of the store", STORE, "	if err := o.over(); err != nil {\n", "	if err := o.over(); false {\n"),
    ("a directory that is named again costs nothing", STORE, "		if left -= len(raw); left < 0 || ", "		if left < 0 || "),
    ("directories are opened however deep", STORE, " && strings.Count(path, \"/\") < maxDepth {", " {"),
    ("any number of files is read", STORE, "			case len(files) > maxFiles:\n", "			case false:\n"),
    ("a file that can be run is accepted", STORE, "kind != 0o100000 || bits&0o100 != 0:", "kind != 0o100000:"),
    ("a link is a file", STORE, "kind != 0o100000 || bits&0o100 != 0:", "bits&0o100 != 0:"),
    ("a mode of an older git is refused", STORE, "kind != 0o100000 || bits&0o100 != 0:", "bits != 0o100644:"),
    ("a directory without a file is accepted", STORE, "		if !used && dir != \"\" {\n", "		if !used && dir != \"\" && false {\n"),
    # A call that is over ends what is done for it.
    ("a Worker's publication outlives its call", GATEWAY, "c.config.WorkerPublish(ctx, ", "c.config.WorkerPublish(context.WithoutCancel(ctx), "),
    ("a check has what the upload left of the time", GATEWAY, "\t\t\trestartCallLimit(b.stream.Context())\n", ""),
    ("a Worker's rollback outlives its call", GATEWAY, "c.config.WorkerRollback(ctx, ", "c.config.WorkerRollback(context.WithoutCancel(ctx), "),
    ("a publication outlives its request", REST, "h.config.Publish(r.Context(), ", "h.config.Publish(context.WithoutCancel(r.Context()), "),
    ("a rollback outlives its request", REST, "h.config.Rollback(r.Context(), ", "h.config.Rollback(context.WithoutCancel(r.Context()), "),
    ("the answer to a publication has the time of an upload's bytes", REST, "(time.Now().Add(answerTimeout))\n\n	revision, replayed, err := h.config.Publish(", "(time.Now().Add(bundleTimeout))\n\n	revision, replayed, err := h.config.Publish("),
    # What a Worker could not publish is sent again.
    ("each try is a commit of its own", RESEND, "\t\treturn first\n", "\t\t_ = first\n"),
    ("a commit is the same for ever", RESEND, "!first.IsZero() && ran < sameCommit && passed >= 0 && passed < sameCommit {", "!first.IsZero() && (true || ran+passed > 0) {"),
    ("a PC that slept sends a commit that is over", RESEND, " && passed >= 0 && passed < sameCommit {", " && passed >= 0 {"),
    ("a clock that was set back keeps the commit", RESEND, "!first.IsZero() && ran < sameCommit && ", "!first.IsZero() && (true || ran > 0) && "),
    ("a first try that is ahead of the clock counts", RESEND, " && passed >= 0 && ", " && "),
    ("the next connection knows nothing", SYNC, "failed: o.Unpublished,", "failed: Unpublished{},"),
    ("the next stream is told nothing", CLIENT, "s.syncWait, s.unpublished, s.log", "s.syncWait, nil, s.log"),
    ("it is sent at the interval for ever", RESEND, "	if f.lasted >= steadyRetries {", "	if false {"),
    ("it is rare from the first", RESEND, "	if f.lasted >= steadyRetries {", "	if true {"),
    ("the wait grows without end", RESEND, "min(2*max(f.wait, s.retryAfter), slowestRetry)", "2 * max(f.wait, s.retryAfter)"),
    ("a time without a network counts", RESEND, "	f.lasted += max(f.wait, s.retryAfter) + s.now().Sub(s.began)\n", "	f.lasted = s.began.Sub(s.firstTry(scopeID)) + s.retryAfter\n"),
    ("a fault of the PC counts as the server's", RESEND, "	f := s.failed[scopeID]\n	f.said", "	s.notTaken(scopeID)\n	f := s.failed[scopeID]\n	f.said"),
    ("how long it lasts is forgotten at the time", SYNC, "(len(lc.changes) == 0 && !lc.moving) {", "(len(lc.changes) == 0 && !lc.moving) || !s.began.Before(s.failed[sc.ID].until) {"),
    ("other changes wait too", SYNC, "(len(sub.changes) > 0 && s.failed[sc.ID].said != said) || ", ""),
    ("an answer leaves the wait behind", SYNC, "			} else {\n				delete(s.failed, sc.ID)\n", "			} else {\n"),
    # One way to begin to wait, and nobody younger goes for one that cannot.
    ("what is of no use waits anew and nobody counts", STORE, "\tif err == nil && there && hasPlace(s.look(staging, staged.Commit)) {", "\tif err == nil && there {"),
    ("what is of no use gives way first", STORE, "is, there)\n", "is, false)\n"),
    ("the oldest goes before what is of no use has its record", STORE, "\tif there {\n\t\tback, err", "\tif there {\n\t\tdirs, _ := makeRoom(staging, surplus, useless)\n\t\tgone, surplus = append(gone, dirs...), nil\n\t\tback, err"),
    ("the old record does not come back", STORE, "\t\t\treturn rename(was, record)\n", "\t\t\treturn nil\n"),
    ("the new record stays where there was none", STORE, "\t\treturn os.Remove(record)\n", "\t\treturn nil\n"),
    ("the old record comes back as if it were new", STORE, ", os.Chtimes(was, info.ModTime(), info.ModTime())", ""),
    ("nothing is renewed where no file has two names", STORE, "\tif had && link(record, was) != nil { // not every file system can\n", "\tif had && link(record, was) != nil {\n\t\treturn back, errNotAsChecked\n\t}\n\tif false {\n"),
    ("the commit counts beside itself", STORE, " && e.Name() != but", ""),
    ("a younger one goes for the oldest", STORE, "\t\tdirs, err := aside(staging, name)\n\t\tif err != nil {\n\t\t\treturn gone, err\n\t\t}\n\t\tgone = append(gone, dirs...)\n\t}\n\treturn gone, nil\n", "\t\tdirs, failed := aside(staging, name)\n\t\terr = errors.Join(err, failed)\n\t\tgone = append(gone, dirs...)\n\t}\n\treturn gone, err\n"),
    ("a sweep takes a younger one for the oldest", STORE, "\tmore, _ := makeRoom(staging, surplus, useless)\n", "\tmore, _ := aside(staging, surplus...)\n\t_ = useless\n"),
    # What is left is counted, and what is closed is removed.
    ("a request's directory that is stuck is not counted", STORE, "held = append(held, e.Name())", "held = nil"),
    ("what cannot be removed is not counted", STORE, "\t\tleft++\n", "\t\tleft += 0\n"),
    ("what is closed is never removed", STORE, "\t\t\t_ = staging.Chmod(path, 0o700)\n", "\t\t\t_ = path\n"),
    ("a link in what is removed is followed", STORE, "\t\tif err == nil && d.IsDir() {\n\t\t\t_ = staging.Chmod(path, 0o700)\n", "\t\tif err == nil {\n\t\t\t_ = os.Chmod(filepath.Join(filepath.Dir(dir), path), 0o700)\n"),
    ("what came and cannot go is not told", STORE, "\tif stuck != nil {\n", "\tif old, _ := os.ReadDir(filepath.Join(own.work, \"out\")); len(old) > 0 {\n"),
    # What was checked is asked by itself, whatever the repository has.
    ("the repository answers for what came", STORE, "\tif err := onePack(from.quarantine, is, staged.Commit); err != nil {", "\tif err := onePack(from.quarantine, is, staged.Commit); err != nil && false {"),
    ("a pack that was cut will do", STORE, " || sha1.Sum(raw[:end]) != [sha1.Size]byte(raw[end:])", ""),
    ("a form nobody knows is read", STORE, " || !bytes.HasPrefix(raw, []byte(heads[kind]))", ""),
    ("two packs are one", STORE, "if files[kind] != nil || end", "if end"),
    ("another pack than the index names will do", STORE, "if !same || len(index)", "if (false && same) || len(index)"),
    ("the pack of another commit will do", STORE, " || !bytes.Contains(index[names:end], id) {", " || len(id) == 0 {"),
    ("a connection that breaks takes the date with it", SYNC, "\t\t\tif err != nil && became.ID == \"\" {\n", "\t\t\tif err != nil && became.ID == \"\" && ctx.Err() == nil {\n"),
    ("what was published holds the next change back", SYNC, "if (len(sub.changes) > 0 && s.failed[sc.ID].said != said) || (len(lc.changes) == 0 && !lc.moving) {", "if false {"),
    ("another Control Plane gets the commit that failed here", CLIENT, "; now != of {", "; now != of && of == [3]string{} {"),
]


def what(source):
    """The tests that can notice, and their packages."""
    if source.startswith((PKG, "internal/dirlock/", PACK)):
        # TESTS: fewer of them, for mutants that they are known to see.
        return os.environ.get("TESTS", RUN), "./" + PKG, "./internal/dirlock"
    if source == GIT:
        return ASKED, "./internal/gitexec", "./internal/worker/configsync"
    if source in (RESEND, SYNC):
        return AGAIN, "./internal/worker/configsync"
    if source == CLIENT:
        return "TestRunSendsTheSameCommit|TestRunStartsAnew", "./internal/worker"
    return SAID, "./internal/gateway", "./internal/controlplane"


def run(work, number, mutant):
    label, source, old, new = mutant
    text = (ROOT / source).read_text(encoding="utf-8")
    if text.count(old) != 1:
        return label, f"NOT APPLIED: the text to change is there {text.count(old)} times"
    changed, overlay = pathlib.Path(work, f"{number}.go"), pathlib.Path(work, f"{number}.json")
    changed.write_text(text.replace(old, new), encoding="utf-8")
    overlay.write_text(json.dumps({"Replace": {str(ROOT / source): str(changed)}}), encoding="utf-8")
    out = subprocess.run(["go", "test", "-json", "-count=1", "-failfast", "-timeout=900s", f"-overlay={overlay}", "-run", *what(source)], cwd=ROOT, capture_output=True, text=True)
    events = [json.loads(line) for line in out.stdout.splitlines() if line.startswith("{")]
    failed = sorted({e["Test"] for e in events if e.get("Action") == "fail" and "/" not in e.get("Test", "/")})
    if "[build failed]" in out.stdout + out.stderr or any(e.get("FailedBuild") or e.get("Action") == "build-fail" for e in events) or not any(e.get("Action") == "run" for e in events):
        return label, "DOES NOT BUILD"
    if out.returncode == 0:
        return label, "SURVIVED"
    # Only a test that failed is a proof. The run can also end at its limit, or because the machine is slow.
    said = "".join(e.get("Output", "") for e in events)
    if "panic: test timed out" in said:
        return label, "NO VERDICT: the limit of the run"
    if not failed:
        return label, "NO VERDICT: " + ("a panic" if "panic: " in said else "no test failed")
    return label, "detected " + " ".join(failed)


def main():
    # Part of a label, for each argument: only the mutants with one of them.
    chosen = [m for m in MUTANTS if not sys.argv[1:] or any(a in m[0] for a in sys.argv[1:])]
    with tempfile.TemporaryDirectory() as work, concurrent.futures.ThreadPoolExecutor(int(os.environ.get("AT_ONCE", "3"))) as pool:
        for source in (PLACE, GATEWAY, RESEND, CLIENT):
            clause = "package " + source.split("/")[-2]
            state = run(work, "control", ("control", source, clause + "\n", clause + "\n"))[1]
            if state != "SURVIVED":
                sys.exit(f"control: the unchanged code does not pass: {state}")
        print("control: pass", flush=True)
        good = 0
        for label, state in pool.map(lambda m: run(work, *m), enumerate(chosen)):
            good += state.startswith("detected Test")
            print(f"{label}: {state}", flush=True)
    print(f"{good}/{len(chosen)} detected")
    sys.exit(good != len(chosen))


main()
