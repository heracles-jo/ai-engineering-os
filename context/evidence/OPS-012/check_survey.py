#!/usr/bin/env python3
"""OPS-012 evidence: does survey.md account for every line of the wide search?

Read-only, not a gate. Reads raw_matches_main_cb37a8b.txt (path:line: text)
and survey.md. Only the first cell of a table row counts: there a place is
written in backticks as `path:8,12,30-34`, and a directory as `dir/`, which
covers everything under it. Prints the lines of the wide search that no place covers, and the
places survey.md names that the wide search did not find (found by reading).
"""
import pathlib
import re
import sys

HERE = pathlib.Path(__file__).resolve().parent
raw = set()
for line in (HERE / 'raw_matches_main_cb37a8b.txt').read_text(encoding='utf-8').split('\n'):
    m = re.match(r'([^:]+):(\d+):', line)
    if m:
        raw.add((m.group(1), int(m.group(2))))

places, dirs = set(), set()
cells = [row.split('|')[1] for row in (HERE / 'survey.md').read_text(encoding='utf-8').split('\n')
         if row.startswith('| `')]
for tok in re.findall(r'`([^`\s]+)`', ' '.join(cells)):
    if tok.endswith('/') and (HERE.parents[2] / tok).is_dir():
        dirs.add(tok)
        continue
    m = re.fullmatch(r'([^:]+):([0-9,\-]+)', tok)
    if not m:
        continue
    for part in m.group(2).split(','):
        a, _, b = part.partition('-')
        for n in range(int(a), int(b or a) + 1):
            places.add((m.group(1), n))

missing = sorted(p for p in raw if p not in places and not any(p[0].startswith(d) for d in dirs))
by_reading = sorted(p for p in places if p not in raw)
in_dirs = sum(1 for p in raw if any(p[0].startswith(d) for d in dirs))
print('wide search: %d lines in %d files' % (len(raw), len({p[0] for p in raw})))
print('survey.md: %d places by line, %d directories (%s) covering %d lines'
      % (len(places), len(dirs), ', '.join(sorted(dirs)), in_dirs))
print('lines of the wide search that survey.md does not account for: %d' % len(missing))
for p in missing:
    print('  %s:%d' % p)
print('places in survey.md that the wide search did not find (found by reading): %d' % len(by_reading))
for p in by_reading:
    print('  %s:%d' % p)
sys.exit(1 if missing else 0)
