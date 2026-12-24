#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Ordering sentences in every text field of every registry item, next to `dependencies`.

usage: python3 context/evidence/OPS-014/ordering_scan.py [--all] [--keys] [base]     (base defaults to b0eca3d)
--keys prints, instead of the table, the key (item|field|id) of every hit that the tool does not look up itself.

Registry rule 3 and ADR-036 application detail 12(c): whatever field of an item says that the item,
or the task that does it, comes after something, the waiting item's `dependencies` names that thing.
predecessors.py reads two fields (activation_condition, acceptance_criteria). This scan reads every
string of the item (title, description, note, members, source_acceptance, authorization_reading,
protected_reading, start_reading, approval_reason, deferral_reason, target_milestone, ...), cuts it
into sentences, and prints each sentence in which an item id or task id that is NOT named in
`dependencies` stands next to a word of waiting (뒤, 이후, 끝난, 끝나면, 나온, 나오면, 기다, 먼저,
선행, 전에는, 전까지, 결과).

Default: the items that are new or changed against base. --all: every item of the registry.
The last column is the reading. Four readings are facts the tool can look up and it fills them in
itself: the id is the item's own related_task ("own task"), the id is a task recorded DONE in
context/ACTIVE_TASKS.yaml ("DONE task": nothing waits on a finished task), the id is a registry item
that is closed ("closed item"), the id is the task id inside the date tag of a note
("(OPS-014, 독립 리뷰 2차 뒤)": "date tag"). Every other hit is read by hand: ordering_scan_read.json holds the
reading by item, field and id; the tool prints it beside the hit and says which hits have none.

What it does not see: an ordering written without an id ("the three proposed tasks", "the owner's
answer"), an ordering whose word of waiting is more than 45 characters from the id or is another
word, a relation that is true but written nowhere, and whether a name that IS in `dependencies`
is there with the right scope. It does not decide direction: "B waits on this item" is printed too.
It prints one hit per item, field and id: a later sentence of the same field that names the same id
is not printed, and all member lines of an item are one field (members.gist), so the one hand reading
stands for every such sentence and a new sentence under an existing key does not make it exit 1.
It is a reading aid, not a gate; it exits 0 unless it cannot read its inputs, and exits 1 if a hit
has no reading in the hand file.
"""
import json, os, re, subprocess, sys

ROOT = subprocess.run(['git', 'rev-parse', '--show-toplevel'], capture_output=True, text=True).stdout.strip()
args = [a for a in sys.argv[1:] if a not in ('--all', '--keys')]
KEYS = '--keys' in sys.argv[1:]
ALL = '--all' in sys.argv[1:]
BASE = args[0] if args else 'b0eca3d'
ID = re.compile(r'BL-\d{3}|(?<![A-Za-z0-9-])(?:P\d-\d{3}[A-Z]?|P\d-GATE|OPS-\d{3}[A-Z]?)(?![0-9])')
WAIT = re.compile(r'뒤|이후|끝난|끝나면|나온|나오면|기다|먼저|선행|전에는|전까지|결과')
SENT = re.compile(r'(?<=[가-힣\)`"\]])\.\s+|(?<=다)\.(?=\S)|\n')


def strings(v, path):
    if isinstance(v, str):
        yield path, v
    elif isinstance(v, list):
        for x in v:
            for y in strings(x, path):
                yield y
    elif isinstance(v, dict):
        for k, x in v.items():
            for y in strings(x, path + '.' + k if path else k):
                yield y


def show(ref, path):
    r = subprocess.run(['git', 'show', '%s:%s' % (ref, path)], capture_output=True, cwd=ROOT)
    if r.returncode != 0:
        sys.stderr.write('cannot read %s:%s\n' % (ref, path)); sys.exit(2)
    return r.stdout.decode('utf-8')


now = json.load(open(os.path.join(ROOT, 'context/BACKLOG.yaml'), encoding='utf-8'))['items']
TASKS = {t['id']: t for t in json.load(open(os.path.join(ROOT, 'context/ACTIVE_TASKS.yaml'), encoding='utf-8'))['tasks']}
STATUS = {i['id']: i['status'] for i in now}
OPEN = ('READY', 'PARTIALLY_IMPLEMENTED', 'SCHEDULED', 'BLOCKED', 'NEEDS_APPROVAL')
old = {i['id']: i for i in json.loads(show(BASE, 'context/BACKLOG.yaml'))['items']}
hand_path = os.path.join(ROOT, 'context/evidence/OPS-014/ordering_scan_read.json')
HAND = json.load(open(hand_path, encoding='utf-8')) if os.path.exists(hand_path) else {}
SKIP = ('id', 'dependencies', 'created_at', 'updated_at', 'status', 'priority', 'category', 'approval_required',
        'approval_status', 'target_phase', 'source_phase', 'original_severity', 'risk')
hits = 0; unread = 0; items = 0; seen_items = set(); auto = 0; byhand = 0
for i in now:
    if not ALL and i['id'] in old and old[i['id']] == i:
        continue
    items += 1
    deps = ' '.join(i.get('dependencies') or [])
    done = set()
    for f, v in i.items():
        if f in SKIP:
            continue
        for path, s in strings(v, f):
            for sent in SENT.split(s):
                for m in ID.finditer(sent):
                    x = m.group(0)
                    if x == i['id'] or x in deps:
                        continue
                    before = sent[max(0, m.start() - 25): m.start()]
                    after = sent[m.end(): m.end() + 45]
                    if not (WAIT.search(after) or re.search(r'기다|선행|먼저', before)):
                        continue
                    key = '%s|%s|%s' % (i['id'], path, x)
                    if key in done:
                        continue
                    done.add(key)
                    hits += 1; seen_items.add(i['id'])
                    if x == i.get('related_task'):
                        reading = 'own task'; auto += 1
                    elif x in TASKS and TASKS[x]['status'] == 'DONE':
                        reading = 'DONE task'; auto += 1
                    elif x in STATUS and STATUS[x] not in OPEN:
                        reading = 'closed item (%s)' % STATUS[x]; auto += 1
                    elif x.startswith('OPS-') and re.match(r',? ?독립 리뷰 \d차', sent[m.end():]):
                        reading = 'date tag'; auto += 1
                    else:
                        if KEYS:
                            print('KEY ' + key); continue
                        reading = HAND.get(key)
                        if reading:
                            byhand += 1
                        else:
                            unread += 1
                    if KEYS: continue
                    snip = sent[max(0, m.start() - 40): m.end() + 60].replace('\n', ' ')
                    print('%s %-14s %-42s %-8s | …%s… | %s' % (i['id'], i['status'], path, x, snip, reading or 'NO READING'))
if KEYS: sys.exit(0)
print()
print('base: %s. items scanned: %d (%s). hits: %d in %d items: looked up %d (own task, DONE task, closed item, date tag), read by hand %d, without a reading %d' % (
    BASE, items, 'all items' if ALL else 'new or changed against base', hits, len(seen_items), auto, byhand, unread))
sys.exit(1 if unread else 0)
