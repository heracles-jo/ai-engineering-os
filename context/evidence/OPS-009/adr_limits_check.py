# -*- coding: utf-8 -*-
"""For each ADR whose limits the registry closes as ACCEPTED_LIMITATION: are the limit lines on main today
the ones that were there in the commit the approval names? Run from the repository root:
    python3 context/evidence/OPS-009/adr_limits_check.py origin/main
It compares the first 25 characters of every numbered or bulleted line under a heading that contains
한계, 위험 or 미검증. It does not judge whether an approval covers a limit: it only shows that nothing was added later."""
import re, subprocess, sys
REF = sys.argv[1] if len(sys.argv) > 1 else 'origin/main'
def git(*a):
    return subprocess.run(['git'] + list(a), capture_output=True, text=True).stdout
def limits(text):
    out, sec = [], False
    for line in text.split('\n'):
        if line.startswith('## '):
            sec = any(w in line for w in ('한계', '위험', '미검증'))
            continue
        m = re.match(r'^(\d+\.|-) (.*)', line)
        if sec and m:
            out.append((m.group(1), m.group(2)[:25]))
    return out
# ADR -> the commit on main that the approval names (the PR the owner approved or merged)
APPROVED = {'004': 'f552893', '006': '084e98f', '008': '92932c0', '010': 'f64c08c', '011': '443825d', '012': 'fdd9383', '013': '682f4b5',
            '014': '879f753', '015': '61091c6', '016': '464bedd', '017': '835fc6d', '019': 'e996a77', '021': 'ec57500', '022': 'a6b2c85',
            '025': '5d13406', '026': '37df047', '027': '7f1d88d', '028': 'c6d7813', '029': '7f1d88d', '030': '7534096', '031': '8c99c90',
            '033': 'b9f7638', '035': '0d20e58'}
bad = 0
for n, ap in sorted(APPROVED.items()):
    path = f'docs/adr/ADR-{n}.md'
    then, now = limits(git('show', f'{ap}:{path}')), limits(git('show', f'{REF}:{path}'))
    added = [x for x in now if x not in then]
    numbered_then = [x for x in then if x[0] != '-']
    numbered_now = [x for x in now if x[0] != '-']
    later = [c.split()[0] for c in git('log', '--format=%h', f'{ap}..{REF}', '--', path).split('\n') if c]
    print(f'ADR-{n}: approval commit {ap}; limit lines then {len(then)} (numbered {len(numbered_then)}), now {len(now)} (numbered {len(numbered_now)}); '
          f'commits on {REF} that touched the file since: {len(later)}; lines now that were not there then: {len(added)}')
    for mark, lead in added:
        bad += 1
        print(f'    + {mark} {lead}')
print('lines added after the approval commit:', bad)
