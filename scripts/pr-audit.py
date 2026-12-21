#!/usr/bin/env python3
"""Audit pull requests and branches against origin/main (ADR-029).

Reads `gh pr list` and git. Writes nothing and changes nothing. For every
merged pull request it checks that the merge commit is an ancestor of
origin/main and that the patch of the pull request head equals the patch of
the merge commit, so a squash merge counts and a pull request that GitHub
closed without merging does not. Open pull requests, remote branches without a
pull request, local branches that were never pushed and work trees with
uncommitted changes are listed for a person or an agent to act on.

Exit status: 1 if a merged pull request cannot be shown to be in origin/main,
otherwise 0. An open pull request is not a failure of this script.
Run `git fetch origin --prune` first; the script does not touch the network
except through `gh`.
"""
import json
import subprocess
import sys


def run(*cmd, data=None):
    p = subprocess.run(cmd, input=data, capture_output=True)
    return p.returncode, p.stdout


def git(*args):
    code, out = run('git', *args)
    return code, out.decode().strip()


def patch_id(a, b):
    _, diff = run('git', 'diff', a, b)
    _, out = run('git', 'patch-id', '--stable', data=diff)
    return out.decode().split(' ')[0]


def main():
    code, out = run('gh', 'pr', 'list', '--state', 'all', '--limit', '1000', '--json',
                    'number,state,isDraft,mergeCommit,headRefName,baseRefName,headRefOid')
    if code != 0:
        print('pr-audit: gh pr list failed; nothing was checked', file=sys.stderr)
        return 2
    prs = sorted(json.loads(out), key=lambda p: p['number'])
    tip = git('rev-parse', 'origin/main')[1]
    print(f'origin/main {tip[:7]}, {len(prs)} pull requests')
    missing = 0
    for p in prs:
        head, line = p['headRefOid'], f"#{p['number']} {p['state']}{' draft' if p['isDraft'] else ''} {p['headRefName']} -> {p['baseRefName']} head {p['headRefOid'][:7]}"
        known = git('cat-file', '-e', head + '^{commit}')[0] == 0
        if p['state'] == 'MERGED':
            merge = p['mergeCommit']['oid']
            in_main = git('merge-base', '--is-ancestor', merge, 'origin/main')[0] == 0
            same = None
            if in_main and known:
                parent = git('rev-parse', merge + '^')[1]
                same = patch_id(parent, merge) == patch_id(git('merge-base', parent, head)[1], head)
            verdict = 'IN_MAIN' if in_main and same else 'IN_MAIN_PATCH_NOT_COMPARED' if in_main and same is None else 'NOT_VERIFIED'
            if verdict == 'NOT_VERIFIED':
                missing += 1
            line += f' merge {merge[:7]} {verdict}'
        elif p['state'] == 'CLOSED':
            line += ' CLOSED_UNMERGED'
            if known:
                base = git('merge-base', 'origin/main', head)[1]
                files = [f for f in git('diff', '--name-only', base, head)[1].split('\n') if f]
                differ = [f for f in files if git('rev-parse', f'{head}:{f}')[1] != git('rev-parse', f'origin/main:{f}')[1]]
                line += f' ({len(differ)} of {len(files)} changed files differ from origin/main: check for a replacement pull request)'
        else:
            line += ' OPEN'
        print(line)
    by_head = {p['headRefName'] for p in prs}
    print('remote branches without a pull request:')
    for ref in git('for-each-ref', '--format=%(refname:short)', 'refs/remotes/origin')[1].split('\n'):
        name = ref.removeprefix('origin/')
        if name not in ('HEAD', 'main', 'origin') and name not in by_head:
            print(' ', name)
    print('local branches without an upstream, or ahead of their pull request head:')
    heads = {p['headRefName']: p['headRefOid'] for p in prs}
    for row in git('for-each-ref', '--format=%(refname:short) %(objectname) %(upstream:short)', 'refs/heads')[1].split('\n'):
        name, sha, *up = row.split(' ')
        ahead = heads.get(name) not in (None, sha) and git('rev-list', '--count', f'{heads[name]}..{sha}')[1] not in ('', '0')
        if name != 'main' and (not up or not up[0] or ahead):
            print(' ', name, sha[:7], 'ahead of its pull request head' if ahead else 'no upstream')
    print('work trees with uncommitted changes:')
    for row in git('worktree', 'list', '--porcelain')[1].split('\n'):
        if row.startswith('worktree '):
            path = row[len('worktree '):]
            dirty = git('-C', path, 'status', '--porcelain')[1]
            if dirty:
                print(' ', path, f'({len(dirty.splitlines())} paths)')
    print('merged pull requests not shown to be in origin/main:', missing)
    return 1 if missing else 0


if __name__ == '__main__':
    sys.exit(main())
