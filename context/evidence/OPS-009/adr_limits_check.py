# -*- coding: utf-8 -*-
"""ADR limit lines: what stood in the ADR at the commit an approval names, and what stands there now.

Run from the repository root:
    python3 context/evidence/OPS-009/adr_limits_check.py [REF]        (REF defaults to origin/main)

For each ADR below it reads the file at the approval commit and at REF, takes every numbered or bulleted line
under a heading that contains 한계, 위험 or 미검증, and compares the FULL text of each line:
    same     the line at REF is byte-for-byte the line at the approval commit
    edited   a line with the same number exists in both, with different text
    added    the line (number) exists at REF only
    removed  the line (number) exists at the approval commit only
Bulleted lines have no number: they are matched by full text (same / added / removed).

What this shows: which limit lines were in the ADR when it entered main with the approval, and which were
written or rewritten later. What it does not show: whether the approval covered the limits (that is read from
the words of the approval, quoted in each registry item's approval_basis), nor whether a later edit was itself
approved. The commit is the merge commit of the PR the approval names, not the head the owner looked at.

A ref or file that git cannot read is an error: the script stops with exit 2. Exit 0 otherwise; the result is
the table, not the exit code."""
import re, subprocess, sys
REF = sys.argv[1] if len(sys.argv) > 1 else 'origin/main'
def git(*a):
    r = subprocess.run(['git'] + list(a), capture_output=True, text=True)
    if r.returncode != 0:
        sys.stderr.write('git %s failed (exit %d): %s\n' % (' '.join(a), r.returncode, r.stderr.strip()))
        sys.exit(2)
    return r.stdout
def limits(text):
    numbered, bullets, sec = {}, [], None
    for line in text.split('\n'):
        if line.startswith('## '):
            sec = line[3:].strip() if any(w in line for w in ('한계', '위험', '미검증')) else None
            continue
        if not sec:
            continue
        m = re.match(r'^(\d+)\. (.*)', line)
        if m:
            numbered[(sec, int(m.group(1)))] = m.group(2)
        elif line.startswith('- '):
            bullets.append((sec, line[2:]))
    return numbered, bullets
# ADR -> the commit on main that the approval names (the merge commit of the PR the owner approved or merged)
APPROVED = {'004': 'f552893', '006': '084e98f', '008': '92932c0', '010': 'f64c08c', '011': '443825d', '012': 'fdd9383', '013': '682f4b5',
            '014': '879f753', '015': '61091c6', '016': '464bedd', '017': '835fc6d', '019': 'e996a77', '021': 'ec57500', '022': 'a6b2c85',
            '025': '5d13406', '026': '37df047', '027': '7f1d88d', '028': 'c6d7813', '029': '7f1d88d', '030': '7534096', '031': '8c99c90',
            '033': 'b9f7638', '034': 'dde676b', '035': '0d20e58'}
git('rev-parse', '--verify', '--quiet', REF + '^{commit}')
total = {'same': 0, 'edited': 0, 'added': 0, 'removed': 0}
for n, ap in sorted(APPROVED.items()):
    path = 'docs/adr/ADR-%s.md' % n
    git('rev-parse', '--verify', '--quiet', ap + '^{commit}')
    git('merge-base', '--is-ancestor', ap, REF)
    tn, tb = limits(git('show', '%s:%s' % (ap, path)))
    nn, nb = limits(git('show', '%s:%s' % (REF, path)))
    same = sorted(k for k in nn if k in tn and nn[k] == tn[k])
    edited = sorted(k for k in nn if k in tn and nn[k] != tn[k])
    added = sorted(k for k in nn if k not in tn)
    removed = sorted(k for k in tn if k not in nn)
    bsame = [b for b in nb if b in tb]; badded = [b for b in nb if b not in tb]; bremoved = [b for b in tb if b not in nb]
    later = [c for c in git('log', '--format=%h', '%s..%s' % (ap, REF), '--', path).split('\n') if c]
    for k, v in (('same', len(same) + len(bsame)), ('edited', len(edited)), ('added', len(added) + len(badded)), ('removed', len(removed) + len(bremoved))):
        total[k] += v
    print('ADR-%s  approval commit %s  commits on %s that touched the file since: %s' % (n, ap, REF, ' '.join(later) or 'none'))
    print('    numbered: same %d, edited %d, added %d, removed %d | bulleted: same %d, added %d, removed %d'
          % (len(same), len(edited), len(added), len(removed), len(bsame), len(badded), len(bremoved)))
    for label, ks in (('edited', edited), ('added', added), ('removed', removed)):
        if ks:
            print('    %s: %s' % (label, ', '.join('%s %d' % (s, i) for s, i in ks)))
    for k in edited:
        # whether the approved sentence still stands whole in the line (words were added around it) or was rewritten
        kind = 'appended' if tn[k].rstrip() in nn[k] else 'rewritten'
        total[kind] = total.get(kind, 0) + 1
        print('    edited %s %d: %s (the approved sentence %s)' % (k[0], k[1], kind, 'stands whole in the line' if kind == 'appended' else 'does not stand whole in the line'))
    for label, bs in (('bullet added', badded), ('bullet removed', bremoved)):
        for s, b in bs:
            print('    %s: [%s] %s' % (label, s, b[:70]))
print('total: same %(same)d, edited %(edited)d, added %(added)d, removed %(removed)d' % total)
print('edited lines: appended %d, rewritten %d' % (total.get('appended', 0), total.get('rewritten', 0)))
