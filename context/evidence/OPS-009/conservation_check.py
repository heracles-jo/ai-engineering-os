#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Conservation check for context/BACKLOG.yaml: nothing an item was asked to do falls out when the item
is grouped, split, narrowed or re-scoped. Read-only: it reads the working tree and earlier commits
through `git show`, and writes only when --table FILE is given (the table, as JSON).

It is evidence for task OPS-009, not a gate: nothing in `make` or CI runs it.

  A  every audit candidate (candidates/*.json) of an OPEN item: the candidate's own acceptance text is
     either word for word inside the item's acceptance_criteria, or carried word for word in the
     item's source_acceptance. A clause recorded there as moved must stand in the carried text and
     say where it went: `to` an item that exists, with home_words that stand in that item's
     acceptance; or `done` (finished on main, with the evidence); or `replaced` (what took its place).
  B  every member line of every candidate is a member line of some item (the item the candidate is
     registered in, or another one after a split). Lines that were split by hand are in
     conservation_map.json.
  C  every clause of the acceptance_criteria an open item had at each earlier state of this change
     (the first audit and the two commits the independent reviews read) is still found word for
     word in the acceptance of an open item, or the item is closed now with its evidence, or the
     clause is in the hand table conservation_map.json with its home.
  D  the items whose title changed, for a reader: the old and the new title. A program cannot tell
     whether a dropped phrase was an obligation: part D only lists.

What it does not show: that the acceptance texts themselves are right or complete, that a `done`
statement is true (the evidence it names has to be read), or that an obligation written only in a
description, a note or a title has a home (part D lists titles; the rest was read by hand once).

Exit 0: nothing without a home. 1: something flagged. 2: could not read."""
import collections, glob, json, os, re, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, '..', '..', '..'))
OPEN = ('PARTIALLY_IMPLEMENTED', 'READY', 'SCHEDULED', 'BLOCKED', 'NEEDS_APPROVAL')
STATES = collections.OrderedDict([('8fcc080', 'the first audit'), ('0788a4f', 'read by the first pair of reviews'), ('a7925df', 'read by the second pair of reviews')])


def die(msg):
    sys.stderr.write('conservation_check: %s\n' % msg)
    sys.exit(2)


def load(path):
    try:
        with open(os.path.join(ROOT, path), encoding='utf-8') as f:
            return json.load(f)
    except (OSError, ValueError) as e:
        die('%s: %s' % (path, e))


def at(ref):
    r = subprocess.run(['git', '-C', ROOT, 'show', '%s:context/BACKLOG.yaml' % ref], stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    if r.returncode != 0:
        die('git show %s: %s' % (ref, r.stderr.decode('utf-8', 'replace').strip()))
    try:
        return collections.OrderedDict((i['id'], i) for i in json.loads(r.stdout.decode('utf-8'))['items'])
    except ValueError as e:
        die('%s: %s' % (ref, e))


NOW = collections.OrderedDict((i['id'], i) for i in load('context/BACKLOG.yaml')['items'])
MAP = load('context/evidence/OPS-009/conservation_map.json')
CANDS = collections.OrderedDict()
for p in sorted(glob.glob(os.path.join(HERE, 'candidates', '*.json'))):
    area = os.path.basename(p)[:-5]
    for c in load(os.path.relpath(p, ROOT))['candidates']:
        CANDS['%s:%s' % (area, c['key'])] = c
OWNER = {}
for i in NOW.values():
    for k in i.get('audit_candidates') or []:
        OWNER[k] = i['id']


def binding(i):
    return ' '.join([i.get('acceptance_criteria') or ''] + [e['text'] for e in i.get('source_acceptance') or []])


BIND = dict((k, binding(v)) for k, v in NOW.items())
flags = []
table = collections.OrderedDict()


def check_move(where, mv, text):
    ok = True
    if mv.get('clause') and mv['clause'] not in text:
        flags.append('%s: the moved clause does not stand in the text: %s' % (where, mv['clause'])); ok = False
    if not (mv.get('to') or mv.get('done') or mv.get('replaced')):
        flags.append('%s: the clause has neither to, done nor replaced: %s' % (where, mv.get('clause'))); ok = False
    if mv.get('to'):
        if mv['to'] not in NOW:
            flags.append('%s: moved to %s, which does not exist' % (where, mv['to'])); ok = False
        elif not mv.get('home_words') or mv['home_words'] not in BIND[mv['to']]:
            flags.append('%s: home_words do not stand in the acceptance of %s: %s' % (where, mv['to'], mv.get('home_words'))); ok = False
        elif NOW[mv['to']]['status'] not in OPEN and NOW[mv['to']]['status'] != 'VERIFIED_DONE':
            flags.append('%s: moved to %s, which is closed as %s' % (where, mv['to'], NOW[mv['to']]['status'])); ok = False
    return ok


# ---------------------------------------------------------------- A
A = []
for k, c in CANDS.items():
    if k not in OWNER:
        continue
    i = NOW[OWNER[k]]
    row = collections.OrderedDict([('candidate', k), ('item', i['id']), ('status', i['status'])])
    if i['status'] not in OPEN:
        row['where'] = 'closed: the item rests on its verification_evidence'
    elif not c.get('acceptance'):
        row['where'] = 'the candidate has no acceptance text'
    elif c['acceptance'] in (i.get('acceptance_criteria') or ''):
        row['where'] = 'word for word in acceptance_criteria'
    else:
        got = [e for e in i.get('source_acceptance') or [] if e['candidate'] == k]
        if not got or got[0]['text'] != c['acceptance']:
            row['where'] = 'NOT CARRIED'
            flags.append('A %s (%s): the candidate\'s acceptance is neither in acceptance_criteria nor carried in source_acceptance' % (k, i['id']))
        else:
            row['where'] = 'carried in source_acceptance'
            mv = got[0].get('moved') or []
            for m in mv:
                check_move('A %s (%s)' % (k, i['id']), m, c['acceptance'])
            if mv:
                row['moved'] = mv
    A.append(row)
table['A'] = A

# ---------------------------------------------------------------- B
MEM = collections.defaultdict(list)       # member id -> item ids
for i in NOW.values():
    for m in i.get('members') or []:
        MEM[m['id']].append(i['id'])
SPLIT = dict(((x['candidate'], x['member']), x) for x in MAP.get('members') or [])
B = []
for k, c in CANDS.items():
    if k not in OWNER:
        continue
    key = k.split(':', 1)[1]
    for m in c.get('members') or []:
        mid = str(m.get('id'))
        homes = sorted(set(MEM.get(mid, []) + MEM.get('%s / %s' % (key, mid), [])))
        row = collections.OrderedDict([('candidate', k), ('member', mid), ('items', homes)])
        if not homes:
            sp = SPLIT.get((k, mid))
            if sp and all(x.split(' / ', 1)[1] in [mm['id'] for mm in NOW[x.split(' / ', 1)[0]]['members']] for x in sp['now']):
                row['items'] = sp['now']; row['why'] = sp['why']
            else:
                flags.append('B %s: member line %r is in no item' % (k, mid))
        B.append(row)
table['B'] = B

# ---------------------------------------------------------------- C
HAND = dict(((x['item'], x['clause']), x) for x in MAP.get('clauses') or [])
used = set()


def clauses(t):
    return [c.strip().rstrip('.') for c in re.split(r'(?<=\.)\s+', t or '') if len(c.strip()) > 8]


C = collections.OrderedDict()
for ref, what in STATES.items():
    for k, old in at(ref).items():
        if old['status'] not in OPEN:
            continue
        for c in clauses(old.get('acceptance_criteria')):
            e = C.setdefault((k, c), collections.OrderedDict([('item', k), ('clause', c), ('states', [])]))
            e['states'].append(ref)
for (k, c), e in C.items():
    cur = NOW.get(k)
    if cur is None:
        e['home'] = 'THE ITEM IS GONE'; flags.append('C %s: the item is not in the registry any more' % k); continue
    if c in BIND[k]:
        e['home'] = 'same item'
    elif cur['status'] not in OPEN:
        e['home'] = 'the item is closed now: %s' % cur['status']
    else:
        others = [x for x, t in BIND.items() if c in t and NOW[x]['status'] in OPEN]
        if others:
            e['home'] = 'word for word in ' + ', '.join(others)
        elif (k, c) in HAND:
            h = HAND[(k, c)]; used.add((k, c))
            e['home'] = 'hand table'; e['hand'] = dict((a, b) for a, b in h.items() if a not in ('item', 'clause'))
            check_move('C %s' % k, dict(h, clause=None), '')
        else:
            e['home'] = 'NO HOME'; flags.append('C %s: no home for the clause: %s' % (k, c))
for key in HAND:
    if key not in used:
        flags.append('C %s: the hand table has an entry that is not needed any more: %s' % key)
table['C'] = list(C.values())

# ---------------------------------------------------------------- D
D = []
first = at(list(STATES)[0]); mid = at(list(STATES)[1]); last = at(list(STATES)[2])
for k, cur in NOW.items():
    titles = []
    for s in (first, mid, last):
        if k in s and (not titles or s[k]['title'] != titles[-1]):
            titles.append(s[k]['title'])
    if titles and cur['title'] != titles[-1]:
        titles.append(cur['title'])
    if len(titles) > 1:
        D.append(collections.OrderedDict([('item', k), ('titles', titles)]))
table['D'] = D

# ---------------------------------------------------------------- output
w = collections.Counter(r['where'] for r in A)
print('conservation check of context/BACKLOG.yaml (%d items) against %d audit candidates and the states %s' % (len(NOW), len(CANDS), ', '.join(STATES)))
print('A  candidates of open items and their own acceptance text: %d rows' % len(A))
for k, n in sorted(w.items()):
    print('      %4d  %s' % (n, k))
mv = [(r, m) for r in A for m in r.get('moved') or []]
print('      clauses recorded as moved inside a carried text: %d (to another item %d, done on main %d, replaced %d)' % (
    len(mv), sum(1 for _, m in mv if m.get('to')), sum(1 for _, m in mv if m.get('done')), sum(1 for _, m in mv if m.get('replaced') and not m.get('to'))))
for r, m in mv:
    print('      - %s %s: "%s" -> %s' % (r['item'], r['candidate'], m['clause'], m.get('to') or ('done on main' if m.get('done') else 'replaced')))
print('B  member lines of the candidates: %d rows, in the item of the candidate or another item; split by hand: %d' % (len(B), sum(1 for r in B if r.get('why'))))
for r in B:
    if r.get('why'):
        print('      - %s "%s" -> %s' % (r['candidate'], r['member'], '; '.join(r['items'])))
h = collections.Counter(e['home'].split(':')[0] if e['home'].startswith('the item is closed') else ('word for word in another open item' if e['home'].startswith('word for word in') else e['home']) for e in C.values())
print('C  clauses of earlier acceptance texts (%s): %d distinct clauses of %d items' % (', '.join('%s %s' % x for x in STATES.items()), len(C), len(set(k for k, _ in C))))
for k, n in sorted(h.items()):
    print('      %4d  %s' % (n, k))
for e in C.values():
    if e['home'] == 'hand table':
        hh = e['hand']
        print('      - %s "%s" -> %s' % (e['item'], e['clause'], ' / '.join(x for x in (('%s: "%s"' % (hh['to'], hh['home_words'])) if hh.get('to') else None, 'done on main' if hh.get('done') else None, 'replaced' if hh.get('replaced') else None) if x)))
print('D  items whose title changed since the first audit: %d (old and new titles are in the table)' % len(D))
print('flagged: %d' % len(flags))
for f in flags:
    print('      - ' + f)
if '--table' in sys.argv:
    out = sys.argv[sys.argv.index('--table') + 1]
    with open(out, 'w', encoding='utf-8') as f:
        json.dump(table, f, ensure_ascii=False, indent=1)
        f.write('\n')
sys.exit(1 if flags else 0)
