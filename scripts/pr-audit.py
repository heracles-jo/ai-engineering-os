#!/usr/bin/env python3
"""Audit pull requests and branches against origin/main (ADR-029).

What it shows, and what it does not:

* MERGED_INTO_MAIN: the merge commit of a merged pull request is an ancestor
  of origin/main, and the change of that commit is the change of the pull
  request head (same tree when the base had not moved, otherwise the same
  diff byte for byte apart from line numbers and blob ids). This is a fact
  about history. It does not say that the change is still present: a later
  commit may have reverted it. Commits on origin/main that call themselves a
  revert are listed for a person or an agent to read, and a phase gate checks
  the acceptance criteria on the tip of main (ADR-029 decision 6).
* NOT_VERIFIED: the above could not be shown, for whatever reason.
* A pull request that was closed without merging is CLOSED_UNRESOLVED until
  context/audits/CLOSED_UNMERGED.json records what became of it.

It reads `gh api` and git and writes no file, ref or setting (git runs with
GIT_OPTIONAL_LOCKS=0 so that `git status` leaves the index alone). Run
`git fetch origin --prune` first.

Exit status: 0 nothing to act on among merged and closed pull requests;
1 a merged pull request is NOT_VERIFIED or a closed one is unresolved;
2 a command failed and nothing can be concluded. Open pull requests, branches
and work trees are listed and do not change the exit status.
"""
import json
import os
import pathlib
import subprocess
import sys

ACKS = pathlib.Path(__file__).resolve().parent.parent / 'context' / 'audits' / 'CLOSED_UNMERGED.json'


class Failed(Exception):
    pass


def run(*cmd, ok=(0,)):
    p = subprocess.run(cmd, capture_output=True, env=dict(os.environ, GIT_OPTIONAL_LOCKS='0'))
    if p.returncode not in ok:
        raise Failed(f"{' '.join(cmd[:3])} exited {p.returncode}: {p.stderr.decode(errors='replace').strip()[:200]}")
    return p.returncode, p.stdout


def git(*args, ok=(0,)):
    code, out = run('git', *args, ok=ok)
    return code, out.decode().strip()


def exists(sha):
    return git('cat-file', '-e', sha + '^{commit}', ok=(0, 1, 128))[0] == 0


def is_ancestor(a, b):
    return git('merge-base', '--is-ancestor', a, b, ok=(0, 1))[0] == 0


def tree(sha):
    return git('rev-parse', sha + '^{tree}')[1]


def change(a, b):
    """The diff from a to b without what depends on where it is applied."""
    lines = []
    for line in run('git', 'diff', '--binary', a, b)[1].split(b'\n'):
        if line.startswith(b'index '):
            continue
        lines.append(b'@@' if line.startswith(b'@@') else line)
    return b'\n'.join(lines)


def same_change(parent, merge, head):
    base = git('merge-base', parent, head)[1]
    if base == parent:
        return tree(merge) == tree(head)
    merged = change(parent, merge)
    return bool(merged.strip()) and merged == change(base, head)


def list_prs():
    """Every pull request of the repository, all pages."""
    _, out = run('gh', 'api', '--paginate', 'repos/{owner}/{repo}/pulls?state=all&per_page=100', '--jq',
                 '.[] | {number, state, draft, merged_at, merge: .merge_commit_sha, head: .head.ref,'
                 ' head_sha: .head.sha, base: .base.ref, base_sha: .base.sha}')
    return [json.loads(line) for line in out.decode().splitlines() if line.strip()]


def audit(prs, acks, out=print):
    prs = sorted(prs, key=lambda p: p['number'])
    tip = git('rev-parse', 'origin/main')[1]
    out(f'origin/main {tip[:7]}, {len(prs)} pull requests')
    verdict, problems = {}, 0
    for p in prs:
        if not p['merged_at']:
            continue
        head, merge, why = p['head_sha'], p['merge'], ''
        if not merge or not exists(merge):
            why = 'merge commit is not in this clone'
        elif not is_ancestor(merge, 'origin/main'):
            why = 'merge commit is not an ancestor of origin/main'
        elif not exists(head):
            why = f"head commit is not in this clone (git fetch origin pull/{p['number']}/head)"
        elif not same_change(git('rev-parse', merge + '^')[1], merge, head):
            why = 'the merge commit does not carry the change of the head commit'
        verdict[p['number']] = 'NOT_VERIFIED: ' + why if why else 'MERGED_INTO_MAIN'
    for p in prs:
        n, head = p['number'], p['head_sha']
        line = f"#{n} {p['head']} -> {p['base']} head {head[:7]} "
        if p['merged_at']:
            line += f"merge {str(p['merge'])[:7]} {verdict[n]}"
            problems += verdict[n] != 'MERGED_INTO_MAIN'
        elif p['state'] == 'open':
            line += 'OPEN' + (' draft' if p['draft'] else '')
        else:
            ack = acks.get(str(n), {})
            if exists(head) and exists(p['base_sha']):
                base = git('merge-base', p['base_sha'], head)[1]
                files = [f for f in run('git', 'diff', '-z', '--name-only', base, head)[1].decode().split('\0') if f]
                differ = sum(git('rev-parse', '-q', '--verify', f'{head}:{f}', ok=(0, 1))[1]
                             != git('rev-parse', '-q', '--verify', f'origin/main:{f}', ok=(0, 1))[1] for f in files)
                detail = f'{differ} of its {len(files)} changed files differ from origin/main'
            else:
                detail = 'its commits are not in this clone'
            replaced = ack.get('replaced_by')
            if replaced is not None and verdict.get(replaced) == 'MERGED_INTO_MAIN':
                line += f'CLOSED_REPLACED by #{replaced} ({detail})'
            elif ack.get('abandoned'):
                line += f'CLOSED_ABANDONED on record ({detail})'
            else:
                line += f'CLOSED_UNRESOLVED ({detail}): record what became of it in context/audits/CLOSED_UNMERGED.json'
                problems += 1
        out(line)
    heads = {}
    for p in prs:
        heads.setdefault(p['head'], set()).add(p['head_sha'])
    out('remote branches without a pull request, or whose tip is not the head of their pull request:')
    for row in git('for-each-ref', '--format=%(refname) %(objectname)', 'refs/remotes/origin')[1].splitlines():
        ref, sha = row.split(' ')
        name = ref.removeprefix('refs/remotes/origin/')
        if name in ('HEAD', 'main'):
            continue
        if name not in heads:
            out(f'  {name} {sha[:7]} no pull request')
        elif sha not in heads[name] and not is_ancestor(sha, 'origin/main'):
            out(f'  {name} {sha[:7]} is not the head of its pull request')
    known = [sha for shas in heads.values() for sha in shas if exists(sha)]
    out('local branches with commits that are on no origin branch and in no pull request:')
    for row in git('for-each-ref', '--format=%(refname) %(objectname)', 'refs/heads')[1].splitlines():
        ref, sha = row.split(' ')
        count = int(git('rev-list', '--count', sha, '--not', '--remotes=origin', *known)[1])
        if count:
            out(f"  {ref.removeprefix('refs/heads/')} {sha[:7]} {count} commits")
    out('work trees with uncommitted changes:')
    for row in git('worktree', 'list', '--porcelain')[1].splitlines():
        if row.startswith('worktree '):
            path = row[len('worktree '):]
            try:
                dirty = git('-C', path, 'status', '--porcelain')[1]
            except Failed:
                out(f'  {path} cannot be read')
                continue
            if dirty:
                out(f'  {path} ({len(dirty.splitlines())} paths)')
    out('commits on origin/main that call themselves a revert (read them before a phase gate):')
    for row in git('log', 'origin/main', '--format=%h %s', '-i', '--grep=^Revert')[1].splitlines():
        out('  ' + row)
    out(f'merged pull requests NOT_VERIFIED or closed pull requests unresolved: {problems}')
    return 1 if problems else 0


def main(prs=None, acks=None, out=print):
    try:
        if acks is None:
            acks = json.loads(ACKS.read_text(encoding='utf-8')) if ACKS.exists() else {}
        return audit(list_prs() if prs is None else prs, acks, out)
    except Failed as e:
        print(f'pr-audit: {e}\npr-audit: a command failed, nothing can be concluded', file=sys.stderr)
        return 2


if __name__ == '__main__':
    sys.exit(main())
