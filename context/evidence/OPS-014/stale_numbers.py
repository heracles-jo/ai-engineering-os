#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Numbers and count words of the earlier editions of this change, in every file the change touches.

usage: python3 context/evidence/OPS-014/stale_numbers.py [base]     (base defaults to b0eca3d)

The totals of this change went through four editions (first, after review round 1, after round 2,
after round 3: README "수"). A sentence written for one edition and left in place states a number that
is no longer true. Such sentences carry no item id, so a sweep by id does not find them. This tool
greps every file that differs from base (text files under context/) for the earlier editions' numbers
and count words and prints each hit with the text around it.

A hit is not always stale: a table that compares the editions, a dated note, a reviewer's sentence in
the ledger state the earlier number on purpose. The second column says whether a word that marks an
edition or a date stands within 120 characters before or 60 after the hit ("marked"), or not
("UNMARKED"). The tool does not decide: every UNMARKED hit is read by hand, and
stale_numbers_read.json holds the reading (by file and hit text); the tool prints it and exits 1 when
an UNMARKED hit has none. The marked hits were read once in this batch (README).

What it does not see: a stale statement that carries none of these numbers or words (a present-tense
sentence about a state that has changed), a number written in another form, and files outside
context/.
"""
import json, os, re, subprocess, sys

ROOT = subprocess.run(['git', 'rev-parse', '--show-toplevel'], capture_output=True, text=True).stdout.strip()
BASE = sys.argv[1] if len(sys.argv) > 1 else 'b0eca3d'
PAT = [
    ('items 266/267', r'(?<![0-9.])26[67](?=개|항목| 항목| items)|(?:항목|items) 26[67](?![0-9])'),
    ('open 221/222', r'(?<![0-9.])22[12](?=개)|열린 (?:것|항목) 22[12](?![0-9])'),
    ('READY 30', r'READY`?(?:가|는|:)? ?30(?![0-9])|(?<![0-9])30개다|(?<![0-9])30 READY'),
    ('BLOCKED 17/21', r'BLOCKED`?(?:가|는|:)? ?(?:17|21)(?![0-9])'),
    ('SCHEDULED 72', r'SCHEDULED`?(?:가|는|:)? ?72(?![0-9])'),
    ('merge 62', r'merge`?(?:가|는|:)? ?62(?![0-9])'),
    ('Low 85', r'Low`?(?:가|는|:)? ?85(?![0-9])'),
    ('P2 102', r'P2(?:가|는|:)? ?102(?![0-9])'),
    ('module 16', r'모듈 변경 시`?(?:가|는|:)? ?16(?![0-9])'),
    ('lines 1348', r'1,?348'),
    ('new items 32/33', r'새 항목 3[23](?![0-9])|새 항목 서른(?:둘|셋)|BL-235[–-]BL-26[67]'),
    ('changed items', r'(?:고친|바뀐) (?:기존 )?항목(?:은)? 6[0-6](?![0-9])|기존 항목 6[0-6](?![0-9])|예순(?:다섯|넷|셋)'),
    ('text-only 53', r'나머지 53개|그 53개'),
    ('swept 100/123', r'읽은 항목 100(?![0-9])|(?<![0-9])100개: 새 항목|이름 123개|남은 123개'),
    ('eleven READY', r'열하나를|열하나가 `?READY'),
    ('map additions', r'줄 다섯을 더하'),
]
MARK = re.compile(r'처음|첫 판|1차|2차|3차|앞의|앞선|앞에는|그때|였다|이었다|였는데|이던|에서는|뒤에는|고쳤다|바뀌었다|→|→|was|earlier|round|edition|읽은 때|당시')
names = subprocess.run(['git', 'diff', '--name-only', BASE], capture_output=True, text=True, cwd=ROOT).stdout.split()
names += subprocess.run(['git', 'ls-files', '--others', '--exclude-standard'], capture_output=True, text=True, cwd=ROOT).stdout.split()
SELF = ('context/evidence/OPS-014/stale_numbers.py', 'context/evidence/OPS-014/stale_numbers.txt', 'context/evidence/OPS-014/stale_numbers_read.json')
hand_path = os.path.join(ROOT, 'context/evidence/OPS-014/stale_numbers_read.json')
HAND = json.load(open(hand_path, encoding='utf-8')) if os.path.exists(hand_path) else {}
files = 0; hits = 0; unmarked = 0; unread = 0
for name in sorted(set(names)):
    if name in SELF or not name.startswith('context/') or not name.endswith(('.md', '.yaml', '.json', '.txt')):
        continue
    p = os.path.join(ROOT, name)
    if not os.path.exists(p):
        continue
    files += 1
    for n, line in enumerate(open(p, encoding='utf-8'), 1):
        for label, pat in PAT:
            for m in re.finditer(pat, line):
                hits += 1
                around = line[max(0, m.start() - 120): m.end() + 60]
                marked = bool(MARK.search(around))
                snip = line[max(0, m.start() - 60): m.end() + 50].strip().replace('\n', ' ')
                if marked:
                    print('%s:%d  marked    [%s]  …%s…' % (name, n, label, snip))
                else:
                    unmarked += 1
                    key = '%s|%s' % (name, snip)
                    rd = HAND.get(key)
                    if not rd:
                        unread += 1
                    print('%s:%d  UNMARKED  [%s]  …%s…  | %s' % (name, n, label, snip, rd or 'NO READING'))
print()
print('base: %s. files read: %d. hits: %d (marked %d, UNMARKED %d, of which without a reading %d)' % (BASE, files, hits, hits - unmarked, unmarked, unread))
sys.exit(1 if unread else 0)
