#!/usr/bin/env python3
"""OPS-012 evidence: where do the old manual Phase-transition phrasings remain?

Read-only. Not a gate: CI does not run it and nothing depends on its exit
code. It reads every file git knows in the working tree (tracked, and
untracked but not ignored), except this directory (the survey, the
phrasings and the saved search output quote the old sentences), and reports
each line that matches one of the phrasings in phrases.json. An occurrence
is accepted when

  (a) the same line names ADR-038 (a history note, or a dated note that
      points at the new rule), or
  (b) an entry of allow.json covers it: a file or directory, optionally
      narrowed to lines matching a pattern, with the reason written there.
      An entry may name a marker the file must contain (the dated note
      that makes leaving the old sentences acceptable).

Everything else is printed as REMAINS and the exit code is 1.

Second check: the condition lists of ADR-038 are written in one place.
Each marker in canonical.json must occur exactly once, in the one file
named there, outside this evidence directory.

Usage: python3 context/evidence/OPS-012/check_phrases.py [-v]
"""
import json
import pathlib
import re
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(subprocess.check_output(
    ['git', 'rev-parse', '--show-toplevel'], cwd=str(HERE)).decode().strip())
OWN = HERE.relative_to(ROOT).as_posix() + '/'
NEW_RULE = 'ADR-038'


def load(name):
    return json.loads((HERE / name).read_text(encoding='utf-8'))


def files():
    out = subprocess.check_output(
        ['git', 'ls-files', '-co', '--exclude-standard', '-z'], cwd=str(ROOT))
    return sorted(p for p in out.decode().split('\0') if p)


def text_of(path):
    try:
        return (ROOT / path).read_text(encoding='utf-8')
    except (UnicodeDecodeError, FileNotFoundError, IsADirectoryError):
        return None


def covers(entry, path, line, texts):
    want = entry['path']
    if not (path == want or (want.endswith('/') and path.startswith(want))):
        return False
    if 'line' in entry and not re.search(entry['line'], line):
        return False
    marker = entry.get('file_must_contain')
    if marker and marker not in texts[path]:
        return False
    return True


def main():
    verbose = '-v' in sys.argv[1:]
    phrases = [(p['id'], re.compile(p['regex'])) for p in load('phrases.json')]
    allow = load('allow.json')
    texts = {}
    for path in files():
        t = text_of(path)
        if t is not None:
            texts[path] = t

    used = [0] * len(allow)
    annotated, allowed, remains = [], [], []
    for path, t in texts.items():
        if path.startswith(OWN):
            continue
        for no, line in enumerate(t.split('\n'), 1):
            ids = [i for i, rx in phrases if rx.search(line)]
            if not ids:
                continue
            hit = (path, no, ','.join(ids))
            if NEW_RULE in line:
                annotated.append(hit)
                continue
            for k, entry in enumerate(allow):
                if covers(entry, path, line, texts):
                    used[k] += 1
                    allowed.append(hit + (k,))
                    break
            else:
                remains.append(hit)

    print('phrasings: %d, files read: %d' % (len(phrases), len(texts)))
    print('lines that match: %d' % (len(annotated) + len(allowed) + len(remains)))
    print('  same line names %s (history or dated note): %d' % (NEW_RULE, len(annotated)))
    print('  covered by allow.json: %d' % len(allowed))
    print('  REMAINS: %d' % len(remains))
    print()
    print('-- same line names %s' % NEW_RULE)
    for path, no, ids in annotated:
        print('%s:%d [%s]' % (path, no, ids))
    print()
    print('-- allow.json entries and how many lines each covers')
    for k, entry in enumerate(allow):
        sel = entry['path'] + (' ~ /%s/' % entry['line'] if 'line' in entry else '')
        print('[%d] %d  %s' % (k, used[k], sel))
        if verbose:
            for path, no, ids, kk in allowed:
                if kk == k:
                    print('      %s:%d [%s]' % (path, no, ids))
    print()
    print('-- REMAINS (old phrasing, no note on the line, not in allow.json)')
    for path, no, ids in remains:
        print('%s:%d [%s]' % (path, no, ids))
    if not remains:
        print('(none)')

    print()
    print('-- condition lists in one place')
    bad = 0
    for c in load('canonical.json'):
        where = []
        for path, t in texts.items():
            if path.startswith(OWN):
                continue
            n = t.count(c['marker'])
            if n:
                where.append((path, n))
        ok = where == [(c['only_in'], 1)]
        bad += not ok
        print('%s  %s -> %s' % ('ok ' if ok else 'BAD', c['marker'],
                                ', '.join('%s x%d' % w for w in where) or 'nowhere'))
    print()
    result = 'PASS' if not remains and not bad else 'FAIL'
    print('%s: REMAINS %d, lists not in one place %d' % (result, len(remains), bad))
    return 0 if result == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
