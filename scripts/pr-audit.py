#!/usr/bin/env python3
"""Audit pull requests and branches against origin/main (ADR-029).

What it shows, and what it does not:

* MERGED_INTO_MAIN: the merge commit of a merged pull request is an ancestor
  of origin/main, and either the head commit of the pull request is itself in
  origin/main, or merging that head into the commit main was at gives exactly
  the tree of the merge commit (a three-way merge that git performs, so a
  change at another place in a file is another tree). This is a fact about
  history. It does not say that the change is still present: a later commit
  may have reverted it. Commits on origin/main that call themselves a revert
  are listed for a person or an agent to read, and a phase gate checks the
  acceptance criteria on the tip of main (ADR-029 decision 7).
* NOT_VERIFIED: the above could not be shown, for whatever reason.
* A pull request that was closed without merging is CLOSED_UNRESOLVED until
  context/audits/CLOSED_UNMERGED.json records, for that head commit, what
  became of it.
* For an open pull request it prints the check runs of the head commit. It
  does not know about reviews or approvals: those are in the task records.

It reads `gh api` and git and writes no file, ref or setting in the
repository: git runs with GIT_OPTIONAL_LOCKS=0 so that `git status` leaves
the index alone, and the trees of the trial merges are written to a temporary
object directory that is removed. Run `git fetch origin --prune` first.

Exit status: 0 nothing to act on among merged and closed pull requests;
1 a merged pull request is NOT_VERIFIED, a closed one is unresolved or a
record is wrong; 2 a command failed or the input is malformed and nothing can
be concluded. Open pull requests, branches and work trees are listed and do
not change the exit status.
"""
import json
import os
import pathlib
import subprocess
import sys
import tempfile

ACKS = pathlib.Path(__file__).resolve().parent.parent / 'context' / 'audits' / 'CLOSED_UNMERGED.json'
QUERY = ('.[] | {number, state, draft, merged_at, merge: .merge_commit_sha, head: .head.ref,'
         ' head_sha: .head.sha, base: .base.ref, base_sha: .base.sha}')
FIELDS = {'number': int, 'state': str, 'draft': bool, 'merged_at': (str, type(None)), 'merge': (str, type(None)),
          'head': str, 'head_sha': str, 'base': str, 'base_sha': str}


class Failed(Exception):
    pass


def run(*cmd, ok=(0,), env=None):
    p = subprocess.run(cmd, capture_output=True, env=dict(os.environ, GIT_OPTIONAL_LOCKS='0', **(env or {})))
    if p.returncode not in ok:
        raise Failed(f"{' '.join(cmd[:3])} exited {p.returncode}: {p.stderr.decode(errors='replace').strip()[:200]}")
    return p.returncode, p.stdout


def git(*args, ok=(0,), env=None):
    code, out = run('git', *args, ok=ok, env=env)
    return code, out.decode().strip()


def exists(sha):
    return git('cat-file', '-e', sha + '^{commit}', ok=(0, 1, 128))[0] == 0


def is_ancestor(a, b):
    return git('merge-base', '--is-ancestor', a, b, ok=(0, 1))[0] == 0


def tree(sha):
    return git('rev-parse', sha + '^{tree}')[1]


def commit(rev):
    """The commit that rev names, or None."""
    code, out = git('rev-parse', '-q', '--verify', rev + '^{commit}', ok=(0, 1, 128))
    return out if code == 0 and out else None


def merged_tree(ours, theirs):
    """The tree of merging theirs into ours, or None when they have no common ancestor or the merge conflicts."""
    code, base = git('merge-base', ours, theirs, ok=(0, 1))
    if code:
        return None
    objects = os.path.join(git('rev-parse', '--path-format=absolute', '--git-common-dir')[1], 'objects')
    with tempfile.TemporaryDirectory() as scratch:
        code, out = git('merge-tree', '--write-tree', '--merge-base', base, ours, theirs, ok=(0, 1),
                        env={'GIT_OBJECT_DIRECTORY': scratch, 'GIT_ALTERNATE_OBJECT_DIRECTORIES': objects})
    return out.split('\n')[0] if code == 0 and out else None


def same_change(merge, head):
    """Whether merge is what merging the pull request head into main gave: squash, merge commit, rebase or fast-forward."""
    if is_ancestor(head, merge):
        return True
    before = [commit(merge + '^')]
    fork = git('merge-base', merge, head, ok=(0, 1))[1]
    if fork:
        count = int(git('rev-list', '--count', '--no-merges', fork + '..' + head)[1])
        if count > 1:
            before.append(commit(f'{merge}~{count}'))
    return any(b and merged_tree(b, head) == tree(merge) for b in before)


def list_prs():
    """Every pull request of the repository, all pages."""
    _, out = run('gh', 'api', '--paginate', 'repos/{owner}/{repo}/pulls?state=all&per_page=100', '--jq', QUERY)
    return [json.loads(line) for line in out.decode().splitlines() if line.strip()]


def check_runs(sha):
    """The check runs of a commit, in a few words."""
    _, out = run('gh', 'api', '--paginate', f'repos/{{owner}}/{{repo}}/commits/{sha}/check-runs?per_page=100', '--jq',
                 '.check_runs[] | "\\(.name)=\\(.conclusion // .status)"')
    return ', '.join(sorted(out.decode().splitlines())) or 'no check runs'


def validate(prs):
    if not isinstance(prs, list):
        raise Failed('the pull request list is not a list')
    seen = set()
    for p in prs:
        if not isinstance(p, dict) or any(not isinstance(p.get(k), t) for k, t in FIELDS.items()):
            raise Failed(f'malformed pull request record: {str(p)[:120]}')
        if p['number'] in seen:
            raise Failed(f"pull request #{p['number']} is listed twice")
        seen.add(p['number'])


def closure(p, ack, verdict):
    """(verdict, None) for a valid record of what became of the closed pull request p, else (None, why not)."""
    if ack is None:
        return None, 'record what became of it in context/audits/CLOSED_UNMERGED.json'
    if not isinstance(ack, dict) or set(ack) - {'head', 'replaced_by', 'abandoned', 'note'}:
        return None, 'its record is malformed'
    if ack.get('head') != p['head_sha']:
        return None, 'its record is for another head commit'
    if ('replaced_by' in ack) == ('abandoned' in ack):
        return None, 'its record must have exactly one of replaced_by and abandoned'
    if 'abandoned' in ack:
        return ('CLOSED_ABANDONED on record', None) if ack['abandoned'] is True else (None, 'its record is malformed')
    by = ack['replaced_by']
    if type(by) is not int or by == p['number']:
        return None, 'its record is malformed'
    if verdict.get(by) != 'MERGED_INTO_MAIN':
        return None, f'#{by}, which its record names, is not MERGED_INTO_MAIN'
    return f'CLOSED_REPLACED by #{by}', None


def worktrees():
    """(path, head commit, branch or None, prunable) of every work tree."""
    found = []
    for block in git('worktree', 'list', '--porcelain')[1].split('\n\n'):
        rows = dict((row.split(' ', 1) + [''])[:2] for row in block.splitlines() if row)
        if 'worktree' in rows and 'bare' not in rows:
            found.append((rows['worktree'], rows.get('HEAD'), rows.get('branch'), 'prunable' in rows))
    return found


def audit(prs, acks, out=print, checks=None):
    validate(prs)
    if not isinstance(acks, dict):
        raise Failed('CLOSED_UNMERGED.json is not an object')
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
        elif not same_change(merge, head):
            why = 'the merge commit is not the merge of the head commit into main'
        verdict[p['number']] = 'NOT_VERIFIED: ' + why if why else 'MERGED_INTO_MAIN'
    closed = set()
    for p in prs:
        n, head = p['number'], p['head_sha']
        line = f"#{n} {p['head']} -> {p['base']} head {head[:7]} "
        if p['merged_at']:
            line += f"merge {str(p['merge'])[:7]} {verdict[n]}"
            problems += verdict[n] != 'MERGED_INTO_MAIN'
        elif p['state'] == 'open':
            line += 'OPEN' + (' draft' if p['draft'] else '') + (f' checks: {checks(head)}' if checks else '')
        else:
            closed.add(str(n))
            if exists(head) and exists(p['base_sha']):
                base = git('merge-base', p['base_sha'], head)[1]
                files = [f for f in run('git', 'diff', '--no-ext-diff', '-z', '--name-only', base, head)[1].decode().split('\0') if f]
                differ = sum(git('rev-parse', '-q', '--verify', f'{head}:{f}', ok=(0, 1))[1]
                             != git('rev-parse', '-q', '--verify', f'origin/main:{f}', ok=(0, 1))[1] for f in files)
                detail = f'{differ} of its {len(files)} changed files differ from origin/main'
            else:
                detail = 'its commits are not in this clone'
            became, why = closure(p, acks.get(str(n)), verdict)
            line += f'{became} ({detail})' if became else f'CLOSED_UNRESOLVED ({detail}): {why}'
            problems += became is None
        out(line)
    for key in sorted(set(acks) - closed):
        out(f'CLOSED_UNMERGED.json has a record for {key}, which is not a pull request closed without merging')
        problems += 1
    heads = {}
    for p in prs:
        heads.setdefault(p['head'], set()).add(p['head_sha'])
    out('remote branches without a pull request, or whose tip is not the head of their pull request:')
    for row in git('for-each-ref', '--format=%(refname) %(objectname)', 'refs/remotes/origin')[1].splitlines():
        ref, sha = row.split(' ')
        name = ref[len('refs/remotes/origin/'):]
        if name in ('HEAD', 'main'):
            continue
        if name not in heads:
            out(f'  {name} {sha[:7]} no pull request')
        elif sha not in heads[name] and not is_ancestor(sha, 'origin/main'):
            out(f'  {name} {sha[:7]} is not the head of its pull request')
    trees = worktrees()
    known = [sha for shas in heads.values() for sha in shas if exists(sha)]
    tips = [(ref[len('refs/heads/'):], sha) for ref, sha in
            (row.split(' ') for row in git('for-each-ref', '--format=%(refname) %(objectname)', 'refs/heads')[1].splitlines())]
    tips += [(f'detached HEAD of {path}', sha) for path, sha, branch, prunable in trees if sha and not branch and not prunable]
    out('local branches and detached work trees with commits that are on no origin branch and in no pull request:')
    for name, sha in tips:
        count = int(git('rev-list', '--count', sha, '--not', '--remotes=origin', *known)[1])
        if count:
            out(f'  {name} {sha[:7]} {count} commits')
    out('work trees with uncommitted changes:')
    for path, sha, branch, prunable in trees:
        if prunable:
            out(f'  {path} is gone (git worktree prune)')
            continue
        dirty = git('-C', path, 'status', '--porcelain')[1]
        if dirty:
            out(f'  {path} ({len(dirty.splitlines())} paths)')
    out('commits on origin/main that call themselves a revert (read them before a phase gate):')
    for row in git('log', 'origin/main', '--format=%h %s', '-i', '--grep=^Revert')[1].splitlines():
        out('  ' + row)
    out(f'merged pull requests NOT_VERIFIED, closed pull requests unresolved and wrong records: {problems}')
    return 1 if problems else 0


def main(prs=None, acks=None, out=print):
    try:
        if acks is None:
            acks = json.loads(ACKS.read_text(encoding='utf-8')) if ACKS.exists() else {}
        if prs is None:
            prs = list_prs()
            if not prs:
                raise Failed('gh listed no pull request')
            return audit(prs, acks, out, check_runs)
        return audit(prs, acks, out)
    except (Failed, ValueError) as e:
        print(f'pr-audit: {e}\npr-audit: a command failed or the input is malformed, nothing can be concluded', file=sys.stderr)
        return 2


if __name__ == '__main__':
    sys.exit(main())
