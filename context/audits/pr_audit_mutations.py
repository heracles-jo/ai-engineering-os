#!/usr/bin/env python3
"""Remove one protection of scripts/pr-audit.py, of its tests or of this runner at a time, in a copy, and run scripts/test_pr_audit.py.

Usage: python3 -B context/audits/pr_audit_mutations.py   (from the repository root; writes nothing in it)
It first runs the tests on the script as it is: they must pass. Then one line per mutation: DETECTED when an
assertion of the tests fails on the weakened copy, NOT DETECTED when the tests pass or stop on errors alone.
Exit status 1 when a mutation is not detected or no longer applies to the script, 2 when the baseline fails.
"""
import concurrent.futures
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parent.parent.parent
SCRIPT, TESTS, RUNNER = 'scripts/pr-audit.py', 'scripts/test_pr_audit.py', 'context/audits/pr_audit_mutations.py'


def clean():
    """The environment of every command that is run here: nothing that the caller set for git. One of the mutations
    takes away what keeps the tests apart from their caller: with the caller's GIT_INDEX_FILE or GIT_DIR, the
    repositories those tests build would then be the caller's."""
    return {k: v for k, v in os.environ.items() if not k.startswith('GIT_')}


def run(cmd, cwd):
    return subprocess.run(cmd, cwd=cwd, capture_output=True, stdin=subprocess.DEVNULL, env=clean())


def last_line(r):
    lines = r.stderr.decode(errors='replace').strip().splitlines()
    return lines[-1] if lines else f'no output (exit status {r.returncode})'


FAILED = re.compile(r'FAILED \(failures=[1-9][0-9]*(, errors=[1-9][0-9]*)?(, skipped=[1-9][0-9]*)?'
                    r'(, expected failures=[1-9][0-9]*)?(, unexpected successes=[1-9][0-9]*)?\)')


def failed(last):
    """Whether the last line of unittest says that an assertion failed: errors alone, expected failures and other
    words that hold "failures=" do not count, and the line must be the whole summary that unittest writes: each count
    at most once, in the order of unittest, and none of them zero (unittest leaves a count of zero out).
    The line is the last that the test process wrote: a test file that writes such a line itself after unittest
    ended would be taken for a failed assertion, and the test file of this audit writes none."""
    return bool(FAILED.fullmatch(last))


def read():
    return {file: (ROOT / file).read_text(encoding='utf-8') for file in (SCRIPT, TESTS, RUNNER)}


MUTATIONS = {
    'list only the first page': ("'--hostname', HOST, '--paginate', ", "'--hostname', HOST, "),
    'ask the repository that gh would choose': ("f'repos/{repo}/{path}'", "'repos/{owner}/{repo}/' + path"),
    'ask the host that gh would choose': ("'gh', 'api', '--hostname', HOST, ", "'gh', 'api', "),
    'take any host for github.com': ("H = re.escape(HOST)", "H = r'[^/:@]+'"),
    'take the start of a longer path for the repository': ("ORIGIN.fullmatch(url[:-1]", "ORIGIN.match(url[:-1]"),
    'take . and .. for the name of a repository': ("    if not m or m.group(2) in ('.', '..'):", "    if not m:"),
    'print the url of origin when it is refused': ("no other form is taken for a repository on {HOST}')", "no other form is taken for a repository on {HOST}: ' + url)"),
    'show what a failing command said': ("(what it said is not shown here: run it by hand to read it)')", ": ' + p.stderr.decode(errors='replace').strip()[:200])"),
    'show the whole command line of a failing command': ("        raise Failed(f'{named(cmd)} exited", "        raise Failed(f'{\" \".join(cmd)} exited"),
    'take any word of a command line for its subcommand': ("PLAIN = re.compile(r'[a-z][a-z-]*')", "PLAIN = re.compile(r'[^-].*')"),
    'take the directory git is sent to for its subcommand': ("    while rest[:1] in (['-c'], ['-C']):", "    while rest[:1] in (['-c'],):"),
    'take any host spelled like github.com in the ssh form': ("ssh://git@{H}/|", "ssh://git@github.com/|"),
    'take any host spelled like github.com in the short ssh form': ("|git@{H}:)", "|git@github.com:)"),
    'take a password after git in the ssh form': ("ssh://git@{H}/|", "ssh://git(?::[^@/]*)?@{H}/|"),
    'take an underscore in the owner': ("OWNER, REPO = r'([A-Za-z0-9-]+)'", "OWNER, REPO = r'([A-Za-z0-9_-]+)'"),
    'take off every white space at the end of the url': ("ORIGIN.fullmatch(url[:-1] if url.endswith('\\n') else url)", "ORIGIN.fullmatch(url.rstrip())"),
    'refuse a hyphen in the name of the repository': ("r'([A-Za-z0-9_.-]+?)'", "r'([A-Za-z0-9_.]+?)'"),
    'refuse a name of a repository that starts with a dot': ("r'([A-Za-z0-9_.-]+?)'", "r'([A-Za-z0-9_-][A-Za-z0-9_.-]*?)'"),
    'refuse .git/ at the end of the url': ("(?:\\.git)?/?')", "(?:\\.git|/)?')"),
    'take .git for a part of the name in every form of the url': ("(?:\\.git)?/?')", "/?')"),
    'compare main with the base of the first pull request': ("    if there is not None and there != tip:\n", "    if there is not None and there != (prs[0]['base_sha'] if prs else tip):\n"),
    'compare main only when a pull request is open': ("    if there is not None and there != tip:\n", "    if there is not None and there != tip and any(p['state'] == 'open' for p in prs):\n"),
    'show what a malformed record holds': ("is malformed (what it holds is not shown here)')", "is malformed: ' + str(p)[:120])"),
    'print a key of the record file that is not a number': ("    numbers = {key for key in acks if isinstance(key, str) and NUMBER.fullmatch(key)}", "    numbers = set(acks)"),
    'take a number with a zero in front for a key': ("NUMBER = re.compile(r'[1-9][0-9]*')", "NUMBER = re.compile(r'[0-9]+')"),
    'take a key that starts with a number': ("isinstance(key, str) and NUMBER.fullmatch(key)}", "isinstance(key, str) and NUMBER.match(key)}"),
    'do not count the keys that are not numbers': ("        problems += len(acks) - len(numbers)\n", ""),
    'print a character that is not printable': ("c if c.isprintable() else '?' for c in line", "c for c in line"),
    'print what the audit says as it is given': ("    out = plain(out)\n", ""),
    'let JSON nested too deep end the audit with a traceback': ("    except (Failed, ValueError, OSError, RecursionError) as e:", "    except (Failed, ValueError, OSError) as e:"),
    'show the path of an error of the operating system': ("else f' ({e.strerror})' if isinstance(e, OSError) and e.strerror else '')", "else f' ({e})' if isinstance(e, OSError) and e.strerror else '')"),
    'show the text of an error of Python': ("        said = str(e) if isinstance(e, Failed) else type(e).__name__ + (", "        said = str(e) if True else type(e).__name__ + ("),
    'take the commit of another field for main of the repository': ("'git/ref/heads/main', '.object.sha')", "'git/ref/heads/main', '.sha')"),
    'take the base of a pull request for its head': ("head_sha: .head.sha, base: .base.ref", "head_sha: .base.sha, base: .base.ref"),
    'read the check runs from another field': ("'.check_runs[] | ", "'.runs[] | "),
    'compare only the start of main': ("    if there is not None and there != tip:\n", "    if there is not None and there[:7] != tip[:7]:\n"),
    'take an answer that starts with main': ("    if there is not None and there != tip:\n", "    if there is not None and not there.startswith(tip):\n"),
    'take a failing answer of gh for an empty one': ("    return run('gh', 'api', '--hostname', HOST, '--paginate', f'repos/{repo}/{path}', '--jq', query)[1].decode()", "    return run('gh', 'api', '--hostname', HOST, '--paginate', f'repos/{repo}/{path}', '--jq', query, ok=(0, 1))[1].decode()"),
    'take a dot of github.com for any character': ("H = re.escape(HOST)", "H = HOST"),
    'take a user or a password before the host': ("(?:https://{H}/|", "(?:https://(?:[^/@\\s]+@)?{H}/|"),
    'take any user of ssh in a url': ("|ssh://git@{H}/|", "|ssh://[^/@]+@{H}/|"),
    'take any user of ssh before a colon': ("|git@{H}:)", "|[^/@:]+@{H}:)"),
    'take a dot in the name of an owner': ("OWNER, REPO = r'([A-Za-z0-9-]+)', ", "OWNER, REPO = r'([A-Za-z0-9.-]+)', "),
    'take any character in the name of a repository': (", r'([A-Za-z0-9_.-]+?)'\n", ", r'([^/]+?)'\n"),
    'take any character for the dot of .git': ("{REPO}(?:\\.git)?/?')", "{REPO}(?:.git)?/?')"),
    'take . for the name of a repository': ("m.group(2) in ('.', '..'):", "m.group(2) == '..':"),
    'take .. for the name of a repository': ("m.group(2) in ('.', '..'):", "m.group(2) == '.':"),
    'take a url with white space around it': ("ORIGIN.fullmatch(url[:-1] if url.endswith('\\n') else url)", "ORIGIN.fullmatch(url.strip())"),
    'read the url that git pushes to': ("run('git', 'remote', 'get-url', 'origin')", "run('git', 'remote', 'get-url', '--push', 'origin')"),
    'read the url as it is written in the configuration': ("run('git', 'remote', 'get-url', 'origin')", "run('git', 'config', '--get', 'remote.origin.url')"),
    'answer for one repository whatever origin is': ("    return f'{m.group(1)}/{m.group(2)}'", "    return 'o1/r1'"),
    'list only the open pull requests': ("'pulls?state=all&per_page=100'", "'pulls?per_page=100'"),
    'ask for the check runs of the base': ("f' checks: {checks(head)}'", "f' checks: {checks(p[\"base_sha\"])}'"),
    'do not compare main here with main of the repository': ("    if there is not None and there != tip:\n", "    if False:\n"),
    'ask for main of the repository and do not use it': ("lambda sha: check_runs(repo, sha), main_now(repo))", "lambda sha: check_runs(repo, sha), main_now(repo) and None)"),
    'do not say whose pull requests are audited': ("            out(f'pull requests of {HOST}/{repo}, the repository that origin is')\n", ''),
    'take optional locks': ("GIT_OPTIONAL_LOCKS='0', ", ''),
    'let git start the file system monitor': ("        cmd = ('git', '-c', 'core.fsmonitor=false', *cmd[1:])", '        pass'),
    'audit a partial clone': ("    if git('config', '--get-regexp', PARTIAL, ok=(0, 1))[1]:", '    if False:'),
    'see only one way to configure a partial clone': ("PARTIAL = r'^(extensions\\.partialclone|remote\\..*\\.(promisor|partialclonefilter))$'", "PARTIAL = r'^extensions\\.partialclone$'"),
    'see only the promisor of origin': ("|remote\\..*\\.(promisor|partialclonefilter))$'", "|remote\\.origin\\.(promisor|partialclonefilter))$'"),
    'take a local name for origin/main': ("MAIN = 'refs/remotes/origin/main'", "MAIN = 'origin/main'"),
    'allow lazy fetch': ("GIT_NO_LAZY_FETCH='1', ", ''),
    'ignore a failed command': ('    if p.returncode not in ok:', '    if False:'),
    'accept an empty listing': ('            if not prs:', '            if False:'),
    'let a missing program or an unreadable record file crash': ('    except (Failed, ValueError, OSError, RecursionError) as e:', '    except (Failed, ValueError, RecursionError) as e:'),
    'list reverts as git is configured to match them': ("    fields = git('rev-list', '--encoding=UTF-8', '--format=%h %s%x00%B%x00', tip)[1].split('\\x00')\n    if len(fields) % 2 == 0 or fields[-1].strip():\n        raise Failed('git rev-list printed something that is not a list of commits')\n    for first, message in zip(fields[0:-1:2], fields[1::2]):\n        header, found, title = first.lstrip('\\n').partition('\\n')\n        if not header.startswith('commit ') or not found:\n            raise Failed('git rev-list printed something that is not a commit')\n        if any(row.lower().startswith('revert') for row in message.splitlines()):\n            out('  ' + title)\n",
        "    for title in git('log', '--format=%h %s', '-i', '--grep=^Revert', tip)[1].splitlines():\n        out('  ' + title)\n"),
    'look for a revert in the title only': ("for row in message.splitlines()):", "for row in message.splitlines()[:1]):"),
    'take any mention of a revert': ("row.lower().startswith('revert')", "'revert' in row.lower()"),
    'accept a pull request listed twice': ("        if p['number'] in seen:", '        if False:'),
    'accept any pull request record': ('        if not ok:', '        if False:'),
    'accept a number that is not a positive integer': ("type(p['number']) is int and p['number'] > 0", "isinstance(p['number'], int)"),
    'accept any state': ("and p['state'] in ('open', 'closed')", ''),
    'accept anything as a commit id': ("isinstance(p[k], str) and SHA.fullmatch(p[k]) for k in ('head_sha', 'base_sha')", "isinstance(p[k], str) for k in ('head_sha', 'base_sha')"),
    'accept anything as the merge commit id': ("isinstance(p['merge'], str) and SHA.fullmatch(p['merge']) is not None", "isinstance(p['merge'], str)"),
    'accept merged and open at once': ("and p['state'] == 'closed' and p['merge'] is not None and not p['draft'])", "and p['merge'] is not None and not p['draft'])"),
    'accept merged and draft at once': (" and not p['draft'])", ')'),
    'accept anything as the time of the merge': ("ok = (when(p['merged_at'])", "ok = (isinstance(p['merged_at'], str) and p['merged_at'] != ''"),
    'accept a time that no clock shows': ("datetime.datetime.strptime(text, WHEN).strftime(WHEN) == text", "re.fullmatch(r'\\d{4}-\\d\\d-\\d\\dT\\d\\d:\\d\\d:\\d\\dZ', text) is not None"),
    'accept any text as a branch name': ("and all(name(p[k]) for k in ('head', 'base'))", "and all(isinstance(p[k], str) and p[k] for k in ('head', 'base'))"),
    'accept a branch name with a character that is not printed': ("text != '' and text.isprintable() and ' ' not in text", "text != '' and not re.search(r'[\\s\\x00-\\x1f\\x7f]', text)"),
    'accept a branch name with a space': ("text.isprintable() and ' ' not in text", "text.isprintable()"),
    'accept an empty branch name': ("isinstance(text, str) and text != '' and", "isinstance(text, str) and"),
    'keep the last of a field that a pull request record has twice': ("json.loads(line, object_pairs_hook=once('a pull request record has a field'))", "json.loads(line)"),
    'say the count of the listing for the place of a malformed record': ("record {place} of the {len(prs)} listed", "record {len(prs)} of the {len(prs)} listed"),
    'say the place of a malformed record for the count of the listing': ("record {place} of the {len(prs)} listed", "record {place} of the {place} listed"),
    'print a malformed record before refusing it': ("            raise Failed(f'pull request record {place}", "            print(p)\n            raise Failed(f'pull request record {place}"),
    'print the record file on stderr when a key is not a number': ("        problems += len(acks) - len(numbers)\n", "        problems += len(acks) - len(numbers)\n        print(acks, file=sys.stderr)\n"),
    'print the text of an error of python': ("        print(f'pr-audit: {said}\\npr-audit: a command failed", "        print(e)\n        print(f'pr-audit: {said}\\npr-audit: a command failed"),
    'say that keys are not numbers when all of them are': ("    if len(acks) > len(numbers):", "    if len(acks) >= len(numbers):"),
    'count every record for a key that is not a number': ("        problems += len(acks) - len(numbers)\n", "        problems = len(acks)\n"),
    'accept a missing merge commit': ('if not merge or not exists(merge):', 'if False:'),
    'accept a merge commit outside main': ("elif not is_ancestor(merge, tip):", 'elif False:'),
    'accept a missing head commit': ('        elif not exists(head):\n            why = f"head', '        elif False:\n            why = f"head'),
    'skip the comparison': ('elif not same_change(merge, head):', 'elif False:'),
    'compare the new contents only': ('    return bool(base) and replaced(base, head) == replaced(before, merge)',
                                      '    return bool(base) and {k: v[1] for k, v in replaced(base, head).items()} == {k: v[1] for k, v in replaced(before, merge).items()}'),
    'compare the paths only': ('    return bool(base) and replaced(base, head) == replaced(before, merge)',
                               '    return bool(base) and set(replaced(base, head)) == set(replaced(before, merge))'),
    'take an ancestor head as merged': ("    before = commit(merge + '^')", "    if is_ancestor(head, merge):\n        return True\n    before = commit(merge + '^')"),
    'compare without a common ancestor': ('    return bool(base) and replaced(base, head) == replaced(before, merge)',
                                          '    return bool(before) and replaced(base or before, head) == replaced(before, merge)'),
    'compare a run of commits as a whole': ('    return bool(base) and replaced(base, head) == replaced(before, merge)',
                                            "    fork = git('merge-base', merge, head, ok=(0, 1))[1]\n    count = len(git('rev-list', '--no-merges', fork + '..' + head)[1].split()) if fork else 0\n    return bool(base) and replaced(base, head) == replaced(before, merge) or count > 1 and replaced(fork, head) == replaced(commit(f'{merge}~{count}'), merge)"),
    'pair renames': ("'--raw', '--no-renames', '--no-abbrev'", "'--raw', '-M', '--no-abbrev'"),
    'do not compare the modes of files': ('        found[path] = ((old_mode, old), (new_mode, new))', '        found[path] = (old, new)'),
    'accept a merge into another branch': ('        elif merge not in line_of_main:', '        elif False:'),
    'do not count NOT_VERIFIED': ("            problems += verdict[n] != 'MERGED_INTO_MAIN'", '            problems += 0'),
    'treat open as closed': ("        elif p['state'] == 'open':", "        elif p['state'] == 'never':"),
    'measure a closed pull request from main': ("base = git('merge-base', p['base_sha'], head)[1]", "base = git('merge-base', tip, head)[1]"),
    'compare a closed pull request without the modes': ('                differ = len(files & set(replaced(head, tip)))',
                                                        "                differ = len({f for f in files if git('rev-parse', '-q', '--verify', f'{head}:{f}', ok=(0, 1))[1] != git('rev-parse', '-q', '--verify', f'{tip}:{f}', ok=(0, 1))[1]})"),
    'assume the commits of a closed pull request exist': ("            if exists(head) and exists(p['base_sha']):", '            if True:'),
    'do not count CLOSED_UNRESOLVED': ('            problems += became is None', '            problems += 0'),
    'accept a record for another head': ("if ack.get('head') != p['head_sha']:", 'if False:'),
    'accept a record without a note': ("if not isinstance(ack.get('note'), str) or not shown(ack['note']):", 'if False:'),
    'accept a note of characters that are not printed': ("or not shown(ack['note']):", "or not ack['note'].strip():"),
    'accept a record with both outcomes': ("if ('replaced_by' in ack) == ('abandoned' in ack):", "if 'replaced_by' not in ack and 'abandoned' not in ack:"),
    'accept a truthy abandoned': ("if ack['abandoned'] is True else", "if ack['abandoned'] else"),
    'accept a replaced_by that is not an integer': ("if type(by) is not int or by == p['number']:", "if by == p['number']:"),
    'accept a replacement that is not verified': ("if verdict.get(by) != 'MERGED_INTO_MAIN':", 'if by not in verdict:'),
    'accept a key written twice': ('        if len(keys) != len(set(keys)):', '        if False:'),
    'do not count a stray record': ("which is not a pull request closed without merging')\n        problems += 1\n", "which is not a pull request closed without merging')\n"),
    'ignore detached work trees': ('    tips += [', '    [] + ['),
    'ignore a work tree that cannot be read': ("        dirty = git('-C', path, 'status', '--porcelain', '--untracked-files=all', '--ignore-submodules=all',\n                    env=without_filters(path))[1]",
                                               "        dirty = ''"),
    'let configuration hide untracked files': (" '--untracked-files=all', '--ignore-submodules=all',", " '--ignore-submodules=all',"),
    'accept a failing status of a work tree': ("                    env=without_filters(path))[1]", "                    env=without_filters(path), ok=(0, 128))[1]"),
    'look into submodules': (" '--untracked-files=all', '--ignore-submodules=all',", " '--untracked-files=all',"),
    'run git status with the content filters on': ("                    env=without_filters(path))[1]", "                    )[1]"),
    'leave a required filter required': ("(('clean', ''), ('smudge', ''), ('process', ''), ('required', 'false'))", "(('clean', ''), ('smudge', ''), ('process', ''))"),
    # Leaving only the clean filter on is not in this list: no test can tell it apart, because git does not run a clean
    # or smudge command of a filter whose process setting is present, even when it is empty (measured with git 2.56.1).
    'turn off the clean filters only': ("(('clean', ''), ('smudge', ''), ('process', ''), ('required', 'false'))", "(('clean', ''), ('required', 'false'))"),
    'turn off the filters of the first work tree only': ("    _, out = run('git', '-C', path, 'config', '-z', '--name-only',", "    _, out = run('git', 'config', '-z', '--name-only',"),
    'inherit every git variable of the caller': ("env = {k: v for k, v in os.environ.items() if not k.startswith('GIT_') or k in KEPT}", 'env = dict(os.environ)'),
    'inherit the repository the caller named': ("'GIT_CONFIG_NOSYSTEM')", "'GIT_CONFIG_NOSYSTEM', 'GIT_DIR', 'GIT_WORK_TREE')"),
    'inherit the index the caller named': ("'GIT_CONFIG_NOSYSTEM')", "'GIT_CONFIG_NOSYSTEM', 'GIT_INDEX_FILE')"),
    'inherit the configuration file the caller named': ("'GIT_CONFIG_NOSYSTEM')", "'GIT_CONFIG_NOSYSTEM', 'GIT_CONFIG')"),
    'inherit the settings of a calling git command': ("'GIT_CONFIG_NOSYSTEM')", "'GIT_CONFIG_NOSYSTEM', 'GIT_CONFIG_PARAMETERS')"),
    'follow replacement objects': ("GIT_NO_REPLACE_OBJECTS='1', ", ''),
    'follow grafts': (", GIT_GRAFT_FILE=os.devnull)", ')'),
    'read the history in the configured encoding': ("'--encoding=UTF-8', ", ''),
    'leave out a remote branch that is on main': ("        elif sha not in heads[name]:", "        elif sha not in heads[name] and not is_ancestor(sha, tip):"),
    'do not say that a remote branch is on main': ("(' (it is on origin/main)' if is_ancestor(sha, tip) else '')", "''"),
    'ask the local main whether a remote branch is on main': ("(' (it is on origin/main)' if is_ancestor(sha, tip) else '')", "(' (it is on origin/main)' if is_ancestor(sha, 'main') else '')"),
    'turn off the first filter only': ("for name in names\n", "for name in names[:1]\n"),
    'leave a filter that is only required': ("FILTERS = r'^filter\\..*\\.[^.]+$'", "FILTERS = r'^filter\\..*\\.(clean|smudge|process)$'"),
    'list the reverts of the checked out branch': ("'--format=%h %s%x00%B%x00', tip)", "'--format=%h %s%x00%B%x00', 'HEAD')"),
    'list the reverts of the first parents only': ("git('rev-list', '--encoding=UTF-8',", "git('rev-list', '--first-parent', '--encoding=UTF-8',"),
    'end a commit message at a control character': ("'--format=%h %s%x00%B%x00', tip)[1].split('\\x00')", "'--format=%h %s%x00%B%x00', tip)[1].replace('\\x01', '\\x00').split('\\x00')"),
    'compare a closed pull request with its base': ("set(replaced(head, tip))", "set(replaced(head, base))"),
}

# The same for what keeps the tests themselves apart from whoever runs them: here the copy of the tests is changed.
TEST_MUTATIONS = {
    'tests: read the configuration of the user': ("os.environ.update(GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_SYSTEM=os.devnull)\n", ''),
    'tests: build the repositories with the variables of the caller': ("CLEAN = {k: v for k, v in os.environ.items() if not k.startswith('GIT_')}", 'CLEAN = dict(os.environ)'),
}


# And for what this runner itself does for the tests it runs: here the copy of the runner is changed, and the test of
# the runner in the copy of the tests runs that copy. (The old text is written in two pieces: it must occur once in this file.)
RUNNER_MUTATIONS = {
    'runner: give the tests the variables of the caller': ('env=' 'clean())', 'env=None)'),
    'runner: leave the input of the caller open to the tests': ('stdin=' 'subprocess.DEVNULL, ', ''),
    'runner: stop when a test run says nothing': ('lines[-1] if ' 'lines else', 'lines[-1] if True else'),
    'runner: take the first thing the tests said': ('return lines[-1] ' 'if lines', 'return lines[0] if lines'),
    'runner: take any mention of failures for a failed assertion': ('return bool(' 'FAILED.fullmatch(last))', "return 'failures=' in last"),
    'runner: take the start of a line for the summary': ('return bool(' 'FAILED.fullmatch(last))', 'return bool(FAILED.match(last))'),
    'runner: take a count twice in the summary': ("(, errors=[1-9][0-9]*)" "?(, skipped", "(, errors=[1-9][0-9]*)*(, skipped"),
    'runner: do not run the mutations of the runner': ('for name, change in ' 'RUNNER_MUTATIONS.items()])', 'for name, change in {}.items()])'),
    'runner: run a mutation that does not apply': ('if sources[target].count(old) ' '!= 1:', 'if False:'),
    'runner: run the tests on the unchanged files': ('text.replace(old, new) ' 'if file == target else text', 'text'),
}


def attempt(item, sources):
    """(name, None when the mutation does not apply or else whether an assertion of the tests failed, the last line)."""
    name, target, (old, new) = item
    if sources[target].count(old) != 1:
        return name, None, f'{sources[target].count(old)} matches'
    with tempfile.TemporaryDirectory() as tmp:
        for file, text in sources.items():
            (pathlib.Path(tmp) / file).parent.mkdir(parents=True, exist_ok=True)
            (pathlib.Path(tmp) / file).write_text(text.replace(old, new) if file == target else text, encoding='utf-8')
        r = run([sys.executable, '-B', TESTS], tmp)
    last = last_line(r)
    return name, failed(last) if r.returncode else False, last


def main():
    sources = read()
    items = ([(name, SCRIPT, change) for name, change in MUTATIONS.items()]
             + [(name, TESTS, change) for name, change in TEST_MUTATIONS.items()]
             + [(name, RUNNER, change) for name, change in RUNNER_MUTATIONS.items()])
    version = run(['git', '--version'], ROOT).stdout.decode().strip()
    print(f'{len(MUTATIONS)} mutations of {SCRIPT}, {len(TEST_MUTATIONS)} of {TESTS} and {len(RUNNER_MUTATIONS)} of this runner, each run with {TESTS} ({version}, python {sys.version.split()[0]})')
    baseline = run([sys.executable, '-B', TESTS], ROOT)
    last = last_line(baseline)
    print(f"{'the script as it is':52s} {'PASSES' if baseline.returncode == 0 else 'FAILS'}  {last}", flush=True)
    if baseline.returncode:
        print('the tests fail on the unchanged script: nothing can be said about the mutations')
        return 2
    bad = 0
    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
        for name, found, last in pool.map(lambda item: attempt(item, sources), items):
            verdict = 'DOES NOT APPLY' if found is None else 'DETECTED' if found else 'NOT DETECTED'
            print(f'{name:52s} {verdict}  {last}', flush=True)
            bad += not found
    print(f'not detected or not applicable: {bad}')
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main())
