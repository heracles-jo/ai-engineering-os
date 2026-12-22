#!/usr/bin/env python3
"""Audit pull requests and branches against origin/main (ADR-029).

What it shows, and what it does not:

* MERGED_INTO_MAIN: the merge commit of a merged pull request is on the
  first-parent history of origin/main, and that one commit replaces exactly
  the files the pull request replaces, from the same contents to the same
  contents (file modes and blob ids, compared without merging anything).
  This is what a squash, a merge commit and a fast-forward (where the
  merge commit is the head commit itself) look like. A rebase of several
  commits, a pull request merged into another branch first, and a merge
  after main changed one of the same files cannot be shown this way and
  are NOT_VERIFIED. This is a
  fact about history. It does not say that the change is still present: a
  later commit may have reverted it. Commits on origin/main that call
  themselves a revert are listed for a person or an agent to read, and a
  phase gate checks the acceptance criteria on the tip of main (ADR-029
  decision 7).
* NOT_VERIFIED: the above could not be shown, for whatever reason.
* A pull request that was closed without merging is CLOSED_UNRESOLVED until
  context/audits/CLOSED_UNMERGED.json records, for that head commit, what
  became of it.
* For an open pull request it prints the check runs of the head commit. It
  does not know about reviews or approvals: those are in the task records.

It reads `gh api` and git and writes no file, ref, object or setting.
The pull requests are those of the repository on github.com that the url of
origin names (the url git fetches from), and the first line says which:
GH_REPO, GH_HOST and the repository that `gh` would choose by itself do not
decide whose pull requests are compared with this clone. Three plain forms of
url are taken, https://github.com/OWNER/NAME, git@github.com:OWNER/NAME and
ssh://git@github.com/OWNER/NAME: a url with a user or a password before the
host, a port, a query, another spelling of the host or white space is
refused, and so is an origin that is not on github.com. The url is never
printed, and neither is what a failing command said, nor the text of an
error of Python (its kind is named; for JSON its line and column, for an
error of the operating system the words of the system without the path),
nor a record of the listing or a key of the record file that is not what it
must be: only the program, its subcommand and its exit status are (what git
or gh says can hold a url, a token or anything else that was not meant for a
log). A character that is not printable in a name that git or GitHub gives
(a check run, a path, the title of a commit) is printed as "?". refs/remotes/origin/main must be the commit
that main of that repository is when the audit asks GitHub: when it is not
(no fetch since main moved, or origin was pointed at another repository after
the last fetch) nothing is concluded.
origin/main is refs/remotes/origin/main, resolved once. It runs
`git status` with GIT_OPTIONAL_LOCKS=0 (the index is left alone), with
core.fsmonitor off, without looking into submodules, and with every content
filter that is configured for the work tree turned off for that one command
(git would start the filter's program to compare a file that was touched):
a file that a filter applies to may then be counted as changed although it
is not, when it was touched or was written in the same second as the index
(right after a checkout). It
refuses a partial clone, where git may fetch what is missing
(GIT_NO_LAZY_FETCH=1 is set as well, for the git versions that know it).
Its commands inherit no GIT_ variable but the ones that choose the user's
and the system's configuration files: it audits the repository of the
current directory, with that repository's own index and objects, whatever
GIT_DIR, GIT_INDEX_FILE, GIT_CONFIG or a `git -c` of a calling command say.
A setting given to git in the environment (GIT_CONFIG_COUNT, `git -c`) is
therefore not seen either: put it in a configuration file.
Replacement objects and grafts are not followed.
Run `git fetch origin --prune` first.

Exit status: 0 nothing to act on among merged and closed pull requests;
1 a merged pull request is NOT_VERIFIED, a closed one is unresolved or a
record is wrong; 2 a command failed or the input is malformed and nothing can
be concluded. Open pull requests, branches and work trees are listed and do
not change the exit status.
"""
import datetime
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
WHEN = '%Y-%m-%dT%H:%M:%SZ'
MAIN = 'refs/remotes/origin/main'
HOST = 'github.com'
H = re.escape(HOST)
OWNER, REPO = r'([A-Za-z0-9-]+)', r'([A-Za-z0-9_.-]+?)'
ORIGIN = re.compile(rf'(?:https://{H}/|ssh://git@{H}/|git@{H}:){OWNER}/{REPO}(?:\.git)?/?')
FORMS = f'https://{HOST}/OWNER/NAME, git@{HOST}:OWNER/NAME or ssh://git@{HOST}/OWNER/NAME'
PLAIN = re.compile(r'[a-z][a-z-]*')
NUMBER = re.compile(r'[1-9][0-9]*')
KEPT = ('GIT_CONFIG_GLOBAL', 'GIT_CONFIG_SYSTEM', 'GIT_CONFIG_NOSYSTEM')
PARTIAL = r'^(extensions\.partialclone|remote\..*\.(promisor|partialclonefilter))$'
FILTERS = r'^filter\..*\.[^.]+$'


class Failed(Exception):
    pass


def environment(more=None):
    """The environment of every command this script runs."""
    env = {k: v for k, v in os.environ.items() if not k.startswith('GIT_') or k in KEPT}
    env.update(GIT_OPTIONAL_LOCKS='0', GIT_NO_LAZY_FETCH='1', GIT_NO_REPLACE_OBJECTS='1', GIT_GRAFT_FILE=os.devnull)
    env.update(more or {})
    return env


def named(cmd):
    """`git status`, `gh api`: the program and its subcommand, when that is a plain word. Nothing else of a command
    line is printed: a path, a revision or a url in it is not this script's to show."""
    rest = list(cmd[1:])
    while rest[:1] in (['-c'], ['-C']):
        del rest[:2]
    return f"{cmd[0]} {rest[0] if rest and PLAIN.fullmatch(rest[0]) else '(subcommand not shown)'}"


def run(*cmd, ok=(0,), env=None):
    if cmd[0] == 'git':
        cmd = ('git', '-c', 'core.fsmonitor=false', *cmd[1:])
    p = subprocess.run(cmd, capture_output=True, env=environment(env))
    if p.returncode not in ok:
        # Nothing of what the command said is printed. git names the url of a remote when it refuses it (with
        # transfer.credentialsInUrl=die, user name included), and neither git nor gh promises what else they say.
        raise Failed(f'{named(cmd)} exited {p.returncode} (what it said is not shown here: run it by hand to read it)')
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
    """Whether the one commit merge replaces exactly what the pull request replaces since its base."""
    before = commit(merge + '^')
    base = before and git('merge-base', before, head, ok=(0, 1))[1]
    return bool(base) and replaced(base, head) == replaced(before, merge)


def when(text):
    """Whether text is a time as the GitHub API writes it."""
    try:
        return isinstance(text, str) and datetime.datetime.strptime(text, WHEN).strftime(WHEN) == text
    except ValueError:
        return False


def without_filters(path):
    """Settings, as environment variables, that turn off every content filter configured for the work tree at path."""
    _, out = run('git', '-C', path, 'config', '-z', '--name-only', '--get-regexp', FILTERS, ok=(0, 1))
    names = sorted({key[len('filter.'):key.rindex('.')] for key in out.decode().split('\0') if key})
    pairs = [(f'filter.{name}.{key}', value) for name in names
             for key, value in (('clean', ''), ('smudge', ''), ('process', ''), ('required', 'false'))]
    env = {'GIT_CONFIG_COUNT': str(len(pairs))}
    for i, (key, value) in enumerate(pairs):
        env[f'GIT_CONFIG_KEY_{i}'], env[f'GIT_CONFIG_VALUE_{i}'] = key, value
    return env


def repository():
    """owner/name of the repository on github.com that origin is fetched from. The url is never printed: it can hold a
    credential. Only the end of line that git adds is taken off it."""
    url = run('git', 'remote', 'get-url', 'origin')[1].decode(errors='replace')
    m = ORIGIN.fullmatch(url[:-1] if url.endswith('\n') else url)
    if not m or m.group(2) in ('.', '..'):
        raise Failed(f'the url of origin is not {FORMS}: no other form is taken for a repository on {HOST}')
    return f'{m.group(1)}/{m.group(2)}'


def gh(repo, path, query):
    """One query of the GitHub API about that repository, all pages. The host and the repository are named here, so
    that GH_HOST, GH_REPO and the repository `gh` would choose do not decide whose pull requests are audited."""
    return run('gh', 'api', '--hostname', HOST, '--paginate', f'repos/{repo}/{path}', '--jq', query)[1].decode()


def once(what):
    """A reader of the pairs of a JSON object that refuses a key written twice: json would keep the last and say nothing."""
    def pairs(items):
        keys = [k for k, _ in items]
        if len(keys) != len(set(keys)):
            raise Failed(f'{what} twice')
        return dict(items)
    return pairs


def list_prs(repo):
    """Every pull request of the repository, all pages."""
    return [json.loads(line, object_pairs_hook=once('a pull request record has a field'))
            for line in gh(repo, 'pulls?state=all&per_page=100', QUERY).splitlines() if line.strip()]


def main_now(repo):
    """The commit that main of the repository is now, as GitHub says."""
    return gh(repo, 'git/ref/heads/main', '.object.sha').strip()


def check_runs(repo, sha):
    """The check runs of a commit, in a few words."""
    out = gh(repo, f'commits/{sha}/check-runs?per_page=100', '.check_runs[] | "\\(.name)=\\(.conclusion // .status)"')
    return ', '.join(sorted(out.splitlines())) or 'no check runs'


def shown(text):
    """Whether text has a character that is printed as itself and is not a space: plain() below prints any other as '?'."""
    return any(c.isprintable() and c != ' ' for c in text)


def name(text):
    """Whether text can be the name of a branch in a line of this audit: every character is printed as itself and none is a space.
    The rule is the one plain() prints by, so a name that passes is printed unchanged."""
    return isinstance(text, str) and text != '' and text.isprintable() and ' ' not in text


def validate(prs):
    """Refuse a listing that is not what the GitHub API gives for pull requests."""
    if not isinstance(prs, list):
        raise Failed('the pull request list is not a list')
    seen = set()
    for place, p in enumerate(prs, 1):
        ok = (isinstance(p, dict) and set(p) == FIELDS and type(p['number']) is int and p['number'] > 0
              and p['state'] in ('open', 'closed') and type(p['draft']) is bool
              and all(name(p[k]) for k in ('head', 'base'))
              and all(isinstance(p[k], str) and SHA.fullmatch(p[k]) for k in ('head_sha', 'base_sha'))
              and (p['merge'] is None or isinstance(p['merge'], str) and SHA.fullmatch(p['merge']) is not None))
        if ok and p['merged_at'] is not None:
            ok = (when(p['merged_at'])
                  and p['state'] == 'closed' and p['merge'] is not None and not p['draft'])
        if not ok:
            # What the record holds is not printed: it is whatever the answer held, and it is not a sentence of this script.
            raise Failed(f'pull request record {place} of the {len(prs)} listed is malformed (what it holds is not shown here)')
        if p['number'] in seen:
            raise Failed(f"pull request #{p['number']} is listed twice")
        seen.add(p['number'])


def load_records(text):
    """The closure records, refusing a key that is written twice."""
    return json.loads(text, object_pairs_hook=once('CLOSED_UNMERGED.json has a key'))


def closure(p, ack, verdict):
    """(verdict, None) for a valid record of what became of the closed pull request p, else (None, why not)."""
    if ack is None:
        return None, 'record what became of it in context/audits/CLOSED_UNMERGED.json'
    if not isinstance(ack, dict) or set(ack) - {'head', 'replaced_by', 'abandoned', 'note'}:
        return None, 'its record is malformed'
    if ack.get('head') != p['head_sha']:
        return None, 'its record is for another head commit'
    if not isinstance(ack.get('note'), str) or not shown(ack['note']):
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


def audit(prs, acks, out=print, checks=None, there=None):
    validate(prs)
    if not isinstance(acks, dict):
        raise Failed('CLOSED_UNMERGED.json is not an object')
    prs = sorted(prs, key=lambda p: p['number'])
    if git('config', '--get-regexp', PARTIAL, ok=(0, 1))[1]:
        raise Failed('this is a partial clone: git would fetch what is missing, or fail, depending on its version')
    tip = commit(MAIN)
    if not tip:
        raise Failed(f'{MAIN} does not name a commit (git fetch origin)')
    if there is not None and there != tip:
        raise Failed(f'{MAIN} is not the commit that main of the repository is now: git fetch origin (or origin was pointed at another repository after the last fetch)')
    line_of_main = set(git('rev-list', '--first-parent', tip)[1].split())
    out(f'origin/main {tip[:7]}, {len(prs)} pull requests')
    verdict, problems = {}, 0
    for p in prs:
        if not p['merged_at']:
            continue
        head, merge, why = p['head_sha'], p['merge'], ''
        if not merge or not exists(merge):
            why = 'merge commit is not in this clone'
        elif not is_ancestor(merge, tip):
            why = 'merge commit is not an ancestor of origin/main'
        elif merge not in line_of_main:
            why = 'merge commit is not on the first-parent history of origin/main'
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
                files = set(replaced(base, head))
                differ = len(files & set(replaced(head, tip)))
                detail = f'{differ} of its {len(files)} changed files differ from origin/main'
            else:
                detail = 'its commits are not in this clone'
            became, why = closure(p, acks.get(str(n)), verdict)
            line += f'{became} ({detail})' if became else f'CLOSED_UNRESOLVED ({detail}): {why}'
            problems += became is None
        out(line)
    numbers = {key for key in acks if isinstance(key, str) and NUMBER.fullmatch(key)}
    for key in sorted(numbers - closed):
        out(f'CLOSED_UNMERGED.json has a record for {key}, which is not a pull request closed without merging')
        problems += 1
    if len(acks) > len(numbers):  # a key is printed only when it is a number: any other could be written to look like a line of this audit
        out(f'CLOSED_UNMERGED.json has keys that are not the number of a pull request: {len(acks) - len(numbers)} (they are not shown here)')
        problems += len(acks) - len(numbers)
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
        elif sha not in heads[name]:
            out(f'  {name} {sha[:7]} is not the head of its pull request' + (' (it is on origin/main)' if is_ancestor(sha, tip) else ''))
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
        dirty = git('-C', path, 'status', '--porcelain', '--untracked-files=all', '--ignore-submodules=all',
                    env=without_filters(path))[1]
        if dirty:
            out(f'  {path} ({len(dirty.splitlines())} paths)')
    out('commits on origin/main that call themselves a revert (read them before a phase gate):')
    fields = git('rev-list', '--encoding=UTF-8', '--format=%h %s%x00%B%x00', tip)[1].split('\x00')
    if len(fields) % 2 == 0 or fields[-1].strip():
        raise Failed('git rev-list printed something that is not a list of commits')
    for first, message in zip(fields[0:-1:2], fields[1::2]):
        header, found, title = first.lstrip('\n').partition('\n')
        if not header.startswith('commit ') or not found:
            raise Failed('git rev-list printed something that is not a commit')
        if any(row.lower().startswith('revert') for row in message.splitlines()):
            out('  ' + title)
    out(f'merged pull requests NOT_VERIFIED, closed pull requests unresolved and wrong records: {problems}')
    return 1 if problems else 0


def plain(out):
    """out, for one line in which every character that is not printable is shown as "?": a name that git or GitHub
    gives (a check run, a path, the title of a commit) can then neither start a line of its own nor move the cursor."""
    return lambda line: out(''.join(c if c.isprintable() else '?' for c in line))


def main(prs=None, acks=None, out=print):
    """Audit what `gh` lists, or the given list (the tests give one; an empty one is then allowed)."""
    out = plain(out)
    try:
        if acks is None:
            acks = load_records(ACKS.read_text(encoding='utf-8')) if ACKS.exists() else {}
        if prs is None:
            repo = repository()
            prs = list_prs(repo)
            if not prs:
                raise Failed('gh listed no pull request')
            out(f'pull requests of {HOST}/{repo}, the repository that origin is')
            return audit(prs, acks, out, lambda sha: check_runs(repo, sha), main_now(repo))
        return audit(prs, acks, out)
    # OSError: a program that is not installed, a record file that cannot be read. RecursionError: JSON nested too deep.
    except (Failed, ValueError, OSError, RecursionError) as e:
        # Only sentences of this script are printed: the text of another error can repeat what a file or a command held.
        said = str(e) if isinstance(e, Failed) else type(e).__name__ + (
            f' at line {e.lineno} column {e.colno} of what was read as JSON' if isinstance(e, json.JSONDecodeError)
            else f' ({e.strerror})' if isinstance(e, OSError) and e.strerror else '')
        print(f'pr-audit: {said}\npr-audit: a command failed or the input is malformed, nothing can be concluded', file=sys.stderr)
        return 2


if __name__ == '__main__':
    sys.exit(main())
