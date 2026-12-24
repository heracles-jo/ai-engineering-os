# -*- coding: utf-8 -*-
# Reads the registry and git; writes nothing. Not a gate and not run by make or CI: the tool of one reading (OPS-014, after review round 1).
# For each given item: the commits and paths its text names, and whether each is reachable from a remote ref / is in the tree of HEAD.
# usage (from the repository root, after `git fetch origin`): python3 context/evidence/OPS-014/resorted_inputs.py BL-010 BL-027 ...
import json, re, subprocess, sys
def git(*a):
    return subprocess.run(['git'] + list(a), capture_output=True, text=True).stdout
reg = json.load(open('context/BACKLOG.yaml', encoding='utf-8'))
BY = dict((i['id'], i) for i in reg['items'])
remote = set(git('rev-list', '--remotes=origin').split())
tree = set(git('ls-tree', '-r', '--name-only', 'HEAD').split('\n'))
dirs = set()
for p in tree:
    parts = p.split('/')
    for n in range(1, len(parts)): dirs.add('/'.join(parts[:n]))
print('remote refs: %d, commits reachable from them: %d, files in the tree of HEAD: %d' % (len(git('for-each-ref', 'refs/remotes/origin').splitlines()), len(remote), len(tree)))
def text_of(i):
    out = []
    for k in ('title', 'description', 'acceptance_criteria', 'activation_condition', 'note', 'deferral_reason', 'source_review_finding'):
        if i.get(k): out.append(i[k])
    for m in i.get('members') or []: out.append(m['id'] + ' ' + m['gist'])
    for e in i.get('source_acceptance') or []: out.append(e['text'])
    return '\n'.join(out)
for k in sys.argv[1:]:
    i = BY[k]; t = text_of(i)
    print('\n## %s  %s  task %s' % (k, i['status'], i.get('related_task')))
    seen = []
    for h in re.findall(r'(?<![0-9a-f])[0-9a-f]{7,40}(?![0-9a-f])', t):
        if h in seen or not re.search(r'[a-f]', h) or not re.search(r'[0-9]', h): continue
        seen.append(h)
        full = [c for c in remote if c.startswith(h)]
        if full: print('  object %s  commit on a remote ref' % h)
        else:
            local = git('cat-file', '-t', h).strip()
            print('  object %s  ON NO REMOTE REF%s' % (h, ' (in the local object store of the machine this was run on, as a %s)' % local if local else ' (not in this object store either)'))
    if not seen: print('  commits named: none')
    ps = []
    for p in re.findall(r'[A-Za-z0-9_.\-]+(?:/[A-Za-z0-9_.\-*]+)+/?|\b[A-Za-z0-9_\-]+\.(?:md|py|go|sh|txt|json|yaml|yml|csv|ts|sql)\b', t):
        p = p.rstrip('.').rstrip('/')
        if p in ps or re.match(r'^(agent|origin)/', p) or re.match(r'^\d', p): continue
        ps.append(p)
    miss = []
    for p in ps:
        if p in tree or p in dirs: continue
        base = [x for x in tree if x.endswith('/' + p) or x == p]
        if base: continue
        miss.append(p)
    print('  paths named: %d, in the tree of HEAD (as a path, a directory or a file name): %d' % (len(ps), len(ps) - len(miss)))
    for p in miss: print('    not in the tree: %s' % p)
    prs = sorted(set(re.findall(r'PR #(\d+)', t)), key=int)
    print('  PRs named: %s' % (', '.join('#' + x for x in prs) or 'none'))
