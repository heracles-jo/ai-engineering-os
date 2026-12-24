# -*- coding: utf-8 -*-
# Reads the registry; writes nothing. For each new item (BL-235 and later): the items and tasks that its activation
# condition and acceptance criteria name, and whether `dependencies` names each. A name is not always a predecessor:
# the last column is filled by reading (see the README).
import json, re, sys
reg = json.load(open('context/BACKLOG.yaml', encoding='utf-8'))
BY = dict((i['id'], i) for i in reg['items'])
first = int(sys.argv[1]) if len(sys.argv) > 1 else 235
n = 0; missing = 0
for i in reg['items']:
    if int(i['id'][3:]) < first: continue
    n += 1
    deps = ' '.join(i.get('dependencies') or [])
    for field in ('activation_condition', 'acceptance_criteria'):
        t = i.get(field) or ''
        names = []
        for x in re.findall(r'BL-\d{3}|\bP\d-\d{3}[A-Z]?\b|\bOPS-\d{3}\b', t):
            if x not in names and x != i['id']: names.append(x)
        for x in names:
            there = x in deps
            if not there: missing += 1
            ctx = t[max(0, t.find(x) - 38): t.find(x) + len(x) + 30].replace('\n', ' ')
            print('%s %-13s %-20s %-7s %s  | …%s…' % (i['id'], i['status'], field, x, 'in dependencies' if there else 'NOT in dependencies', ctx))
print('items read: %d, names not in dependencies: %d' % (n, missing))
