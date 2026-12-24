# -*- coding: utf-8 -*-
# Reads the registry (and the registry at the base commit, through `git show`); writes nothing.
# For each item this change added or changed: the items and tasks that its activation condition and acceptance
# criteria name, and whether `dependencies` names each. A name is not always a predecessor: the tool only lists,
# and every line is read by hand (see the README, "앞선 것의 훑기").
#
#   python3 context/evidence/OPS-014/predecessors.py [BASE]      BASE defaults to b0eca3d (main when this change began)
#
# What it does not do: it reads two fields only (not the description, the note or the member lines); it matches a
# name in `dependencies` as a substring; it cannot tell direction, scope or a cycle; a predecessor that the text does
# not name by id (for example a predecessor of the task that performs the item, which is in docs/TASK_CATALOG.md)
# is not found.
#
# The first version looked for a task id with a word boundary after it (\b). Python treats Korean letters as word
# characters, so "P2-001의" and "P2-001이" were not found. The id is now delimited by ASCII letters, digits and
# hyphens only.
import json, re, subprocess, sys
BASE = sys.argv[1] if len(sys.argv) > 1 else 'b0eca3d'
reg = json.load(open('context/BACKLOG.yaml', encoding='utf-8'))
r = subprocess.run(['git', 'show', '%s:context/BACKLOG.yaml' % BASE], stdout=subprocess.PIPE, stderr=subprocess.PIPE)
if r.returncode != 0:
    sys.stderr.write('predecessors: git show %s: %s\n' % (BASE, r.stderr.decode('utf-8', 'replace').strip())); sys.exit(2)
old = dict((i['id'], i) for i in json.loads(r.stdout.decode('utf-8'))['items'])
NAME = re.compile(r'BL-\d{3}|(?<![A-Za-z0-9-])(?:P\d-\d{3}[A-Z]?|P\d-GATE|OPS-\d{3})(?![0-9])')
n = new = changed = missing = 0
for i in reg['items']:
    if i['id'] in old and old[i['id']] == i: continue
    n += 1
    kind = 'new' if i['id'] not in old else 'changed'
    if kind == 'new': new += 1
    else: changed += 1
    deps = ' '.join(i.get('dependencies') or [])
    for field in ('activation_condition', 'acceptance_criteria'):
        t = i.get(field) or ''
        names = []
        for m in NAME.finditer(t):
            x = m.group(0)
            if x != i['id'] and x not in [a for a, _ in names]: names.append((x, m.start()))
        for x, at in names:
            there = x in deps
            if not there: missing += 1
            ctx = t[max(0, at - 38): at + len(x) + 30].replace('\n', ' ')
            print('%s %-7s %-21s %-20s %-7s %s  | …%s…' % (i['id'], kind, i['status'], field, x, 'in dependencies' if there else 'NOT in dependencies', ctx))
print('base: %s. items read: %d (new %d, changed %d). names not in dependencies: %d' % (BASE, n, new, changed, missing))
