#!/usr/bin/env python3
"""Remove one protection of scripts/pr-audit.py at a time, in a copy, and run scripts/test_pr_audit.py on it.

Usage: python3 -B context/audits/pr_audit_mutations.py   (from the repository root; writes nothing in it)
It first runs the tests on the script as it is: they must pass. Then one line per mutation: DETECTED when an
assertion of the tests fails on the weakened copy, NOT DETECTED when the tests pass or stop on errors alone.
Exit status 1 when a mutation is not detected or no longer applies to the script, 2 when the baseline fails.
"""
import concurrent.futures
import pathlib
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parent.parent.parent
MUTATIONS = {
    'list only the first page': ("'gh', 'api', '--paginate', 'repos/{owner}/{repo}/pulls", "'gh', 'api', 'repos/{owner}/{repo}/pulls"),
    'take optional locks': ("GIT_OPTIONAL_LOCKS='0', ", ''),
    'let git start the file system monitor': ("        cmd = ('git', '-c', 'core.fsmonitor=false', *cmd[1:])", '        pass'),
    'audit a partial clone': ("    if git('config', '--get', 'extensions.partialclone', ok=(0, 1))[1]:", '    if False:'),
    'allow lazy fetch': ("GIT_NO_LAZY_FETCH='1', ", ''),
    'ignore a failed command': ('    if p.returncode not in ok:', '    if False:'),
    'accept an empty listing': ('            if not prs:', '            if False:'),
    'accept a pull request listed twice': ("        if p['number'] in seen:", '        if False:'),
    'accept any pull request record': ('        if not ok:', '        if False:'),
    'accept a number that is not a positive integer': ("type(p['number']) is int and p['number'] > 0", "isinstance(p['number'], int)"),
    'accept any state': ("and p['state'] in ('open', 'closed')", ''),
    'accept anything as a commit id': ("isinstance(p[k], str) and SHA.fullmatch(p[k]) for k in ('head_sha', 'base_sha')", "isinstance(p[k], str) for k in ('head_sha', 'base_sha')"),
    'accept anything as the merge commit id': ("isinstance(p['merge'], str) and SHA.fullmatch(p['merge']) is not None", "isinstance(p['merge'], str)"),
    'accept merged and open at once': ("and p['state'] == 'closed' and p['merge'] is not None and not p['draft'])", "and p['merge'] is not None and not p['draft'])"),
    'accept merged and draft at once': (" and not p['draft'])", ')'),
    'accept anything as the time of the merge': ("WHEN.fullmatch(p['merged_at']) is not None", "p['merged_at'] != ''"),
    'accept a missing merge commit': ('if not merge or not exists(merge):', 'if False:'),
    'accept a merge commit outside main': ("elif not is_ancestor(merge, 'origin/main'):", 'elif False:'),
    'accept a missing head commit': ('        elif not exists(head):\n            why = f"head', '        elif False:\n            why = f"head'),
    'skip the comparison': ('elif not same_change(merge, head):', 'elif False:'),
    'compare the new contents only': ('if base and replaced(base, head) == replaced(before, merge):',
                                      'if base and {k: v[1] for k, v in replaced(base, head).items()} == {k: v[1] for k, v in replaced(before, merge).items()}:'),
    'compare the paths only': ('if base and replaced(base, head) == replaced(before, merge):',
                               'if base and set(replaced(base, head)) == set(replaced(before, merge)):'),
    'take an ancestor head as merged': ("    before = commit(merge + '^')", "    if is_ancestor(head, merge):\n        return True\n    before = commit(merge + '^')"),
    'compare without a common ancestor': ('    if base and replaced(base, head) == replaced(before, merge):',
                                          '    if before and replaced(base or before, head) == replaced(before, merge):'),
    'do not look for a rebase': ('    if len(theirs) < 2:', '    if True:'),
    'count the merge commits of the branch': ("'--reverse', '--no-merges', fork", "'--reverse', fork"),
    'compare a rebase as a whole': ("    return all(o and commit(o + '^') and commit(t + '^') and replaced(o + '^', o) == replaced(t + '^', t)\n               for o, t in zip(ours, theirs))",
                                    "    return bool(ours[0] and commit(ours[0] + '^')) and replaced(commit(ours[0] + '^'), merge) == replaced(fork, head)"),
    'compare only the new contents of a rebase': ("replaced(o + '^', o) == replaced(t + '^', t)",
                                                  "{k: v[1] for k, v in replaced(o + '^', o).items()} == {k: v[1] for k, v in replaced(t + '^', t).items()}"),
    'do not compare the modes of files': ('        found[path] = ((old_mode, old), (new_mode, new))', '        found[path] = (old, new)'),
    'accept a merge into another branch': ('        elif merge not in line_of_main:', '        elif False:'),
    'do not count NOT_VERIFIED': ("            problems += verdict[n] != 'MERGED_INTO_MAIN'", '            problems += 0'),
    'treat open as closed': ("        elif p['state'] == 'open':", "        elif p['state'] == 'never':"),
    'measure a closed pull request from main': ("base = git('merge-base', p['base_sha'], head)[1]", "base = git('merge-base', 'origin/main', head)[1]"),
    'assume the commits of a closed pull request exist': ("            if exists(head) and exists(p['base_sha']):", '            if True:'),
    'do not count CLOSED_UNRESOLVED': ('            problems += became is None', '            problems += 0'),
    'accept a record for another head': ("if ack.get('head') != p['head_sha']:", 'if False:'),
    'accept a record without a note': ("if not isinstance(ack.get('note'), str) or not ack['note'].strip():", 'if False:'),
    'accept a record with both outcomes': ("if ('replaced_by' in ack) == ('abandoned' in ack):", "if 'replaced_by' not in ack and 'abandoned' not in ack:"),
    'accept a truthy abandoned': ("if ack['abandoned'] is True else", "if ack['abandoned'] else"),
    'accept a replaced_by that is not an integer': ("if type(by) is not int or by == p['number']:", "if by == p['number']:"),
    'accept a replacement that is not verified': ("if verdict.get(by) != 'MERGED_INTO_MAIN':", 'if by not in verdict:'),
    'accept a key written twice': ('        if len(keys) != len(set(keys)):', '        if False:'),
    'do not count a stray record': ('        problems += 1\n    heads = {}', '    heads = {}'),
    'ignore detached work trees': ('    tips += [', '    [] + ['),
    'ignore a work tree that cannot be read': ("        dirty = git('-C', path, 'status', '--porcelain', '--untracked-files=all')[1]",
                                               "        dirty = ''"),
    'let configuration hide untracked files': (", '--untracked-files=all')[1]", ')[1]'),
    'accept a failing status of a work tree': ("'--untracked-files=all')[1]", "'--untracked-files=all', ok=(0, 128))[1]"),
}


def attempt(item, source):
    """(name, None when the mutation does not apply or else whether an assertion of the tests failed, the last line)."""
    name, (old, new) = item
    if source.count(old) != 1:
        return name, None, f'{source.count(old)} matches'
    with tempfile.TemporaryDirectory() as tmp:
        scripts = pathlib.Path(tmp) / 'scripts'
        scripts.mkdir()
        shutil.copy(ROOT / 'scripts' / 'test_pr_audit.py', scripts / 'test_pr_audit.py')
        (scripts / 'pr-audit.py').write_text(source.replace(old, new), encoding='utf-8')
        r = subprocess.run([sys.executable, '-B', 'scripts/test_pr_audit.py'], cwd=tmp, capture_output=True)
    last = r.stderr.decode(errors='replace').strip().splitlines()[-1]
    return name, ('failures=' in last) if r.returncode else False, last


def main():
    source = (ROOT / 'scripts' / 'pr-audit.py').read_text(encoding='utf-8')
    version = subprocess.run(['git', '--version'], capture_output=True).stdout.decode().strip()
    print(f'{len(MUTATIONS)} mutations of scripts/pr-audit.py, each run against scripts/test_pr_audit.py ({version}, python {sys.version.split()[0]})')
    baseline = subprocess.run([sys.executable, '-B', 'scripts/test_pr_audit.py'], cwd=ROOT, capture_output=True)
    last = baseline.stderr.decode(errors='replace').strip().splitlines()[-1]
    print(f"{'the script as it is':52s} {'PASSES' if baseline.returncode == 0 else 'FAILS'}  {last}", flush=True)
    if baseline.returncode:
        print('the tests fail on the unchanged script: nothing can be said about the mutations')
        return 2
    bad = 0
    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
        for name, failed, last in pool.map(lambda item: attempt(item, source), MUTATIONS.items()):
            verdict = 'DOES NOT APPLY' if failed is None else 'DETECTED' if failed else 'NOT DETECTED'
            print(f'{name:52s} {verdict}  {last}', flush=True)
            bad += not failed
    print(f'not detected or not applicable: {bad}')
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main())
