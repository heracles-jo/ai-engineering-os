#!/usr/bin/env python3
"""Audit pull requests and branches against origin/main (ADR-029).

What it shows, and what it does not:

* MERGED_INTO_MAIN: the merge commit of a merged pull request is on the
  first-parent history of origin/main, and it replaces exactly the files the
  pull request replaces, from the same contents to the same contents (file
  modes and blob ids, compared without merging anything). A rebase is
  compared commit by commit. When main changed one of those files between
  the base of the pull request and the merge, or the pull request was merged
  into another branch first, this cannot be shown and the verdict is
  NOT_VERIFIED. This is a fact about history. It does not say that the
  change is still present: a later commit may have reverted it. Commits on
  origin/main that call themselves a revert are listed for a person or an
  agent to read, and a phase gate checks the acceptance criteria on the tip
  of main (ADR-029 decision 7).
* NOT_VERIFIED: the above could not be shown, for whatever reason.
* A pull request that was closed without merging is CLOSED_UNRESOLVED until
  context/audits/CLOSED_UNMERGED.json records, for that head commit, what
  became of it.
* For an open pull request it prints the check runs of the head commit. It
  does not know about reviews or approvals: those are in the task records.

It reads `gh api` and git and writes no file, ref, object or setting: it
runs only commands that read, with GIT_OPTIONAL_LOCKS=0 so that `git status`
leaves the index alone and with core.fsmonitor off so that git starts no
file system monitor. It refuses a partial clone, where git may fetch what is
missing (GIT_NO_LAZY_FETCH=1 is set as well, for the git versions that know
it). Run `git fetch origin --prune` first.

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
import re
import sys

ACKS = pathlib.Path(__file__).resolve().parent.parent / 'context' / 'audits' / 'CLOSED_UNMERGED.json'
QUERY = ('.[] | {number, state, draft, merged_at, merge: .merge_commit_sha, head: .head.ref,'
         ' head_sha: .head.sha, base: .base.ref, base_sha: .base.sha}')
FIELDS = {'number', 'state', 'draft', 'merged_at', 'merge', 'head', 'head_sha', 'base', 'base_sha'}
SHA = re.compile(r'[0-9a-f]{40}([0-9a-f]{24})?')
WHEN = re.compile(r'\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ')


class Failed(Exception):
    pass


def run(*cmd, ok=(0,), env=None):
    if cmd[0] == 'git':
        cmd = ('git', '-c', 'core.fsmonitor=false', *cmd[1:])
    p = subprocess.run(cmd, capture_output=True, env=dict(os.environ, GIT_OPTIONAL_LOCKS='0', GIT_NO_LAZY_FETCH='1', **(env or {})))
    if p.returncode not in ok:
        raise Failed(f"{' '.join(c for c in cmd if c not in ('-c', 'core.fsmonitor=false'))[:60]} exited {p.returncode}: {p.stderr.decode(errors='replace').strip()[:200]}")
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


def replaced(a, b):
    """What b replaces in a: {path: (mode and blob in a, mode and blob in b)}, renames not paired."""
    _, out = run('git', 'diff-tree', '-r', '-z', '--raw', '--no-renames', '--no-abbrev', a, b)
    parts = out.decode(errors='surrogateescape').split('\0')
    found = {}
    for meta, path in zip(parts[0::2], parts[1::2]):
        old_mode, new_mode, old, new, _ = meta.lstrip(':').split(' ')
        found[path] = ((old_mode, old), (new_mode, new))
    return found


def same_change(merge, head):
    """Whether merge puts the pull request on main.

    Either merge alone replaces what the whole pull request replaces (squash, merge commit, fast-forward),
    or merge is the last of a run of commits each of which replaces what one commit of the pull request
    replaces, in the same order (rebase). A run is never compared as a whole: a squash that also undoes
    what main changed in between would look the same.
    """
    before = commit(merge + '^')
    base = before and git('merge-base', before, head, ok=(0, 1))[1]
    if base and replaced(base, head) == replaced(before, merge):
        return True
    fork = git('merge-base', merge, head, ok=(0, 1))[1]
    theirs = git('rev-list', '--reverse', '--no-merges', fork + '..' + head)[1].split() if fork else []
    if len(theirs) < 2:
        return False
    ours = [commit(f'{merge}~{back}') for back in range(len(theirs) - 1, -1, -1)]
    return all(o and commit(o + '^') and commit(t + '^') and replaced(o + '^', o) == replaced(t + '^', t)
               for o, t in zip(ours, theirs))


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
    """Refuse a listing that is not what the GitHub API gives for pull requests."""
    if not isinstance(prs, list):
        raise Failed('the pull request list is not a list')
    seen = set()
    for p in prs:
        ok = (isinstance(p, dict) and set(p) == FIELDS and type(p['number']) is int and p['number'] > 0
              and p['state'] in ('open', 'closed') and type(p['draft']) is bool
              and all(isinstance(p[k], str) and p[k] for k in ('head', 'base'))
              and all(isinstance(p[k], str) and SHA.fullmatch(p[k]) for k in ('head_sha', 'base_sha'))
              and (p['merge'] is None or isinstance(p['merge'], str) and SHA.fullmatch(p['merge']) is not None))
        if ok and p['merged_at'] is not None:
            ok = (isinstance(p['merged_at'], str) and WHEN.fullmatch(p['merged_at']) is not None
                  and p['state'] == 'closed' and p['merge'] is not None and not p['draft'])
        if not ok:
            raise Failed(f'malformed pull request record: {str(p)[:120]}')
        if p['number'] in seen:
            raise Failed(f"pull request #{p['number']} is listed twice")
        seen.add(p['number'])


def load_records(text):
    """The closure records, refusing a key that is written twice."""
    def pairs(items):
        keys = [k for k, _ in items]
        if len(keys) != len(set(keys)):
            raise Failed('CLOSED_UNMERGED.json has a key twice')
        return dict(items)
    return json.loads(text, object_pairs_hook=pairs)


def closure(p, ack, verdict):
    """(verdict, None) for a valid record of what became of the closed pull request p, else (None, why not)."""
    if ack is None:
        return None, 'record what became of it in context/audits/CLOSED_UNMERGED.json'
    if not isinstance(ack, dict) or set(ack) - {'head', 'replaced_by', 'abandoned', 'note'}:
        return None, 'its record is malformed'
    if ack.get('head') != p['head_sha']:
        return None, 'its record is for another head commit'
    if not isinstance(ack.get('note'), str) or not ack['note'].strip():
        return None, 'its record has no note that says on what ground'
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
    if git('config', '--get', 'extensions.partialclone', ok=(0, 1))[1]:
        raise Failed('this is a partial clone: git would fetch what is missing, or fail, depending on its version')
    tip = git('rev-parse', 'origin/main')[1]
    line_of_main = set(git('rev-list', '--first-parent', 'origin/main')[1].split())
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
        elif merge not in line_of_main:
            why = 'merge commit is not on the first-parent history of origin/main (merged into another branch first)'
        elif not exists(head):
            why = f"head commit is not in this clone (git fetch origin pull/{p['number']}/head)"
        elif not same_change(merge, head):
            why = 'the merge commit does not replace exactly what the head commit replaces'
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
        dirty = git('-C', path, 'status', '--porcelain', '--untracked-files=all')[1]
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
            acks = load_records(ACKS.read_text(encoding='utf-8')) if ACKS.exists() else {}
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
