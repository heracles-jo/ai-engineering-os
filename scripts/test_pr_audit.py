#!/usr/bin/env python3
"""Tests of scripts/pr-audit.py against real git repositories made in a temporary directory."""
import contextlib
import importlib.util
import io
import json
import os
import pathlib
import shlex
import shutil
import stat
import subprocess
import sys
import tempfile
import unittest

HERE = pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('pr_audit', HERE / 'pr-audit.py')
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)
RUNNER = HERE.parent / 'context' / 'audits' / 'pr_audit_mutations.py'

# Nothing that the caller set for git reaches the commands that build the repositories: another index or repository
# named in the environment would be written to.
CLEAN = {k: v for k, v in os.environ.items() if not k.startswith('GIT_')}
ENV = dict(CLEAN, GIT_AUTHOR_NAME='t', GIT_AUTHOR_EMAIL='t@example.invalid', GIT_COMMITTER_NAME='t',
           GIT_COMMITTER_EMAIL='t@example.invalid', GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_SYSTEM=os.devnull)
# The audit under test runs git with the environment of this process: it must not read the configuration of
# whoever runs the tests either (a content filter set for the user would change what the audit inspects).
os.environ.update(GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_SYSTEM=os.devnull)
BLOCKS = 'top\n' + 'a\nb\nc\nd\noperation:\n  response:\n    schema: Session\n  status: 200\ne\nf\ng\nh\n' * 4


class Case(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = pathlib.Path(self.tmp.name).resolve()
        self.work = self.root / 'work'
        subprocess.run(['git', 'init', '-q', '--bare', '-b', 'main', str(self.root / 'origin.git')], check=True, env=ENV)
        subprocess.run(['git', 'clone', '-q', str(self.root / 'origin.git'), str(self.work)], check=True, env=ENV,
                       capture_output=True)
        self.old = os.getcwd()
        os.chdir(self.work)
        self.g('checkout', '-q', '-b', 'main')
        self.commit('a.txt', 'one\n')
        self.g('push', '-q', '-u', 'origin', 'main')
        self.prs, self.lines = [], []

    def tearDown(self):
        os.chdir(self.old)
        self.tmp.cleanup()

    def g(self, *args):
        return subprocess.run(['git', *args], check=True, env=ENV, capture_output=True).stdout.decode().strip()

    def commit(self, path, text):
        pathlib.Path(path).write_text(text)
        self.g('add', path)
        self.g('commit', '-q', '-m', f'change {path}')
        return self.g('rev-parse', 'HEAD')

    def branch(self, name, start, path, text, push=True):
        self.g('checkout', '-q', '-b', name, start)
        head = self.commit(path, text)
        if push:
            self.g('push', '-q', 'origin', name)
        self.g('checkout', '-q', 'main')
        return head

    def squash(self, name):
        self.g('merge', '-q', '--squash', name)
        self.g('commit', '-q', '-m', f'{name} (squash)')
        return self.push_main()

    def push_main(self):
        self.g('push', '-q', 'origin', 'main')
        return self.g('rev-parse', 'HEAD')

    def pr(self, number, head, head_sha, merge=None, state='closed', base='main', base_sha=None, draft=False):
        self.prs.append({'number': number, 'state': state, 'draft': draft, 'merged_at': '2026-12-21T05:39:40Z' if merge else None,
                         'merge': merge, 'head': head, 'head_sha': head_sha, 'base': base,
                         'base_sha': base_sha or self.g('rev-parse', 'origin/main')})

    def run_audit(self, acks=None):
        self.lines = []
        return audit.main(self.prs, {} if acks is None else acks, self.lines.append)

    @contextlib.contextmanager
    def caller_set(self, **variables):
        """The environment of this process, as a caller of the audit might have left it."""
        real = {k: os.environ.get(k) for k in variables}
        os.environ.update(variables)
        try:
            yield
        finally:
            for k, v in real.items():
                os.environ.pop(k, None) if v is None else os.environ.__setitem__(k, v)

    def on_github(self, url='https://github.com/o/r.git'):
        """From here on origin is said to be at this url: the audit fetches and pushes nothing, it only reads the url."""
        self.g('remote', 'set-url', 'origin', url)

    @contextlib.contextmanager
    def gh_is(self, script):
        """This shell script is the `gh` that the audit finds."""
        tools = self.root / 'bin'
        tools.mkdir(exist_ok=True)
        fake = tools / 'gh'
        fake.write_text(script)
        fake.chmod(fake.stat().st_mode | stat.S_IXUSR)
        path = os.environ['PATH']
        os.environ['PATH'] = f'{tools}{os.pathsep}{path}'
        try:
            yield
        finally:
            os.environ['PATH'] = path

    def answers(self, *prs, main=None):
        """(a `gh` that answers the three questions of the audit, the file where it writes how it was called)."""
        calls = self.root / 'calls'
        calls.write_text('')
        listed = ' '.join(shlex.quote(json.dumps(p)) for p in prs)
        first = shlex.quote(json.dumps(prs[0])) if prs else ''
        return (f'#!/bin/sh\nprintf \'%s\\n\' "$*" >> {shlex.quote(str(calls))}\ncase "$*" in\n'
                f'  *check-runs*) echo "linux=success";;\n  *git/ref/heads/main*) echo {main or self.g("rev-parse", "origin/main")};;\n'
                f"  *--paginate*) printf '%s\\n' {listed};;\n  *) printf '%s\\n' {first};;\nesac\n"), calls

    def open_pr(self, number, branch):
        head = self.branch(branch, 'main', 'b.txt', 'two\n')
        return dict(number=number, state='open', draft=False, merged_at=None, merge=None, head=branch, head_sha=head,
                    base='main', base_sha=self.g('rev-parse', 'origin/main'))

    def line(self, start):
        return next(l for l in self.lines if l.startswith(start))

    def text(self):
        return '\n'.join(self.lines)

    def ends(self, run):
        """What run returns, or the kind of the error of Python that it let out (a test then fails, it does not stop)."""
        try:
            return run()
        except Exception as e:
            return type(e).__name__

    def broken(self, word):
        """Run the audit with every command that has this word failing."""
        real = audit.run

        def run(*cmd, ok=(0,), env=None):
            if word in cmd:
                raise audit.Failed(f'{word} failed')
            return real(*cmd, ok=ok, env=env)
        audit.run = run
        try:
            return self.run_audit()
        finally:
            audit.run = real

    # merged pull requests

    def test_squash_merge_on_a_current_base(self):
        head = self.branch('f1', 'main', 'b.txt', 'two\n')
        self.pr(1, 'f1', head, self.squash('f1'))
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('MERGED_INTO_MAIN', self.line('#1 '))

    def test_squash_merge_after_the_base_moved(self):
        head = self.branch('f2', 'main', 'b.txt', 'two\n')
        self.commit('c.txt', 'elsewhere\n')
        self.pr(2, 'f2', head, self.squash('f2'))
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('MERGED_INTO_MAIN', self.line('#2 '))

    def test_merge_commit(self):
        head = self.branch('m1', 'main', 'b.txt', 'two\n')
        self.commit('c.txt', 'elsewhere\n')
        self.g('merge', '-q', '--no-ff', '-m', 'merge m1', 'm1')
        self.pr(3, 'm1', head, self.push_main())
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('MERGED_INTO_MAIN', self.line('#3 '))

    def test_rebase_merge_of_two_commits(self):
        self.g('checkout', '-q', '-b', 'r1', 'main')
        first = self.commit('b.txt', 'two\n')
        head = self.commit('b.txt', 'three\n')
        self.g('push', '-q', 'origin', 'r1')
        self.g('checkout', '-q', 'main')
        self.commit('c.txt', 'elsewhere\n')
        self.g('cherry-pick', first, head)
        self.pr(4, 'r1', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#4 '))

    def test_fast_forward_of_one_commit_and_of_two(self):
        one = self.branch('ff1', 'main', 'b.txt', 'two\n')
        self.g('merge', '-q', '--ff-only', 'ff1')
        self.pr(36, 'ff1', one, self.push_main())
        self.g('checkout', '-q', '-b', 'ff2', 'main')
        self.commit('c.txt', 'one\n')
        two = self.commit('c.txt', 'two\n')
        self.g('push', '-q', 'origin', 'ff2')
        self.g('checkout', '-q', 'main')
        self.g('merge', '-q', '--ff-only', 'ff2')
        self.pr(37, 'ff2', two, self.push_main())
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('MERGED_INTO_MAIN', self.line('#36 '))
        self.assertIn('MERGED_INTO_MAIN', self.line('#37 '))

    def test_rebase_that_overwrote_what_main_changed_in_between(self):
        self.commit('b.txt', 'one\n')
        self.g('push', '-q', 'origin', 'main')
        self.g('checkout', '-q', '-b', 'r3', 'main')
        self.commit('b.txt', 'two\n')
        head = self.commit('c.txt', 'new\n')
        self.g('push', '-q', 'origin', 'r3')
        self.g('checkout', '-q', 'main')
        self.commit('b.txt', 'changed on main\n')
        self.commit('b.txt', 'two\n')
        self.commit('c.txt', 'new\n')
        self.pr(34, 'r3', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#34 '))

    def test_squash_that_drops_a_change_of_mode(self):
        self.commit('b.txt', 'one\n')
        self.g('push', '-q', 'origin', 'main')
        self.g('checkout', '-q', '-b', 'x1', 'main')
        pathlib.Path('b.txt').write_text('two\n')
        self.g('add', 'b.txt')
        self.g('update-index', '--chmod=+x', 'b.txt')
        self.g('commit', '-q', '-m', 'change b.txt and make it executable')
        head = self.g('rev-parse', 'HEAD')
        self.assertTrue(self.g('ls-tree', head, 'b.txt').startswith('100755 '))
        self.g('checkout', '-q', '-f', 'HEAD')
        self.g('push', '-q', 'origin', 'x1')
        self.g('checkout', '-q', 'main')
        self.commit('b.txt', 'two\n')
        self.pr(35, 'x1', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#35 '))

    def test_a_rename_is_a_removal_and_an_addition(self):
        self.g('checkout', '-q', '-b', 'mv1', 'main')
        self.g('mv', 'a.txt', 'renamed.txt')
        self.g('commit', '-q', '-m', 'rename a.txt')
        head = self.g('rev-parse', 'HEAD')
        self.g('push', '-q', 'origin', 'mv1')
        self.g('checkout', '-q', 'main')
        self.commit('renamed.txt', 'one\n')
        self.pr(40, 'mv1', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#40 '))
        self.g('rm', '-q', 'a.txt')
        self.g('commit', '-q', '-m', 'and remove a.txt')
        self.push_main()
        self.assertEqual(self.run_audit(), 1)
        self.g('checkout', '-q', '-b', 'mv2', 'main')
        self.g('mv', 'renamed.txt', 'again.txt')
        self.g('commit', '-q', '-m', 'rename again')
        head = self.g('rev-parse', 'HEAD')
        self.g('push', '-q', 'origin', 'mv2')
        self.g('checkout', '-q', 'main')
        self.pr(41, 'mv2', head, self.squash('mv2'))
        self.run_audit()
        self.assertIn('MERGED_INTO_MAIN', self.line('#41 '))

    def test_merge_commit_that_discards_the_change(self):
        head = self.branch('m2', 'main', 'b.txt', 'two\n')
        self.commit('c.txt', 'elsewhere\n')
        self.g('merge', '-q', '--no-ff', '-s', 'ours', '-m', 'merge m2, keeping ours', 'm2')
        self.pr(26, 'm2', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#26 '))

    def test_squash_that_carries_something_more(self):
        head = self.branch('f16', 'main', 'b.txt', 'two\n')
        self.g('merge', '-q', '--squash', 'f16')
        pathlib.Path('extra.txt').write_text('not in the pull request\n')
        self.g('add', 'extra.txt')
        self.g('commit', '-q', '-m', 'f16 (squash) and more')
        self.pr(28, 'f16', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#28 '))

    def test_head_with_no_history_in_common(self):
        self.g('checkout', '-q', '--orphan', 'alone')
        head = self.commit('b.txt', 'two\n')
        self.g('push', '-q', 'origin', 'alone')
        self.g('checkout', '-q', 'main')
        self.commit('b.txt', 'two\n')
        self.pr(29, 'alone', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#29 '))

    def test_rebase_that_leaves_out_what_a_merge_on_the_branch_changed(self):
        self.g('checkout', '-q', '-b', 'r2', 'main')
        first = self.commit('b.txt', 'two\n')
        self.g('checkout', '-q', 'main')
        self.commit('z.txt', 'on main\n')
        self.g('checkout', '-q', 'r2')
        self.g('merge', '-q', '--no-ff', '--no-commit', 'main')
        pathlib.Path('d.txt').write_text('added while merging\n')
        self.g('add', 'd.txt')
        self.g('rm', '-q', '-f', 'z.txt')
        self.g('commit', '-q', '-m', 'merge main, and more')
        head = self.commit('b.txt', 'three\n')
        self.g('push', '-q', 'origin', 'r2')
        self.g('checkout', '-q', 'main')
        self.g('cherry-pick', first, head)
        self.pr(30, 'r2', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#30 '))

    def test_a_file_that_main_changed_in_between_is_not_verified(self):
        self.commit('api.yaml', BLOCKS)
        self.g('push', '-q', 'origin', 'main')
        head = self.branch('h2', 'main', 'api.yaml', BLOCKS.replace('top', 'TOP'))
        self.commit('api.yaml', BLOCKS + 'end\n')
        self.pr(27, 'h2', head, self.squash('h2'))
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#27 '))

    def test_a_merge_that_overwrote_what_main_changed_in_between(self):
        self.commit('b.txt', 'one\n')
        self.g('push', '-q', 'origin', 'main')
        head = self.branch('h3', 'main', 'b.txt', 'two\n')
        self.commit('b.txt', 'changed on main\n')
        self.commit('b.txt', 'two\n')
        self.pr(31, 'h3', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#31 '))

    def test_squash_of_two_commits_that_undoes_what_main_changed_in_between(self):
        self.commit('b.txt', 'one\n')
        self.g('push', '-q', 'origin', 'main')
        self.g('checkout', '-q', '-b', 'h4', 'main')
        self.commit('b.txt', 'two\n')
        head = self.commit('b.txt', 'three\n')
        self.g('push', '-q', 'origin', 'h4')
        self.g('checkout', '-q', 'main')
        pathlib.Path('b.txt').write_text('changed on main\n')
        pathlib.Path('u.txt').write_text('unrelated\n')
        self.g('add', 'b.txt', 'u.txt')
        self.g('commit', '-q', '-m', 'main moves on')
        self.g('rm', '-q', 'u.txt')
        self.commit('b.txt', 'three\n')
        self.pr(32, 'h4', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#32 '))

    def test_merged_into_another_branch_that_main_then_discarded(self):
        self.g('branch', 'staging', 'main')
        head = self.branch('s1', 'main', 'b.txt', 'two\n')
        self.g('checkout', '-q', 'staging')
        self.g('merge', '-q', '--no-ff', '-m', 'merge s1 into staging', 's1')
        merge = self.g('rev-parse', 'HEAD')
        self.g('push', '-q', 'origin', 'staging')
        self.g('checkout', '-q', 'main')
        self.commit('c.txt', 'elsewhere\n')
        self.g('merge', '-q', '--no-ff', '-s', 'ours', '-m', 'merge staging, keeping ours', 'staging')
        self.push_main()
        self.pr(33, 's1', head, merge, base='staging')
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED: merge commit is not on the first-parent history', self.line('#33 '))

    def test_merge_commit_of_another_change(self):
        self.branch('f3', 'main', 'b.txt', 'two\n')
        other = self.branch('f4', 'main', 'd.txt', 'unmerged\n')
        self.pr(5, 'f4', other, self.squash('f3'))
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#5 '))

    def test_the_same_edit_at_another_place_is_another_change(self):
        self.commit('api.yaml', BLOCKS)
        self.g('push', '-q', 'origin', 'main')
        rows = BLOCKS.split('\n')
        at = [i for i, row in enumerate(rows) if 'Session' in row]
        one, other = list(rows), list(rows)
        one[at[1]] = one[at[1]].replace('Session', 'OtherSession')
        other[at[2]] = other[at[2]].replace('Session', 'OtherSession')
        head = self.branch('h1', 'main', 'api.yaml', '\n'.join(one))
        self.commit('c.txt', 'elsewhere\n')
        self.commit('api.yaml', '\n'.join(other))
        self.pr(6, 'h1', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#6 '))

    def test_whitespace_is_part_of_the_change(self):
        head = self.branch('w1', 'main', 'b.txt', 'a b\n')
        self.commit('c.txt', 'elsewhere\n')
        self.commit('b.txt', 'ab\n')
        self.pr(7, 'w1', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#7 '))

    def test_head_commit_missing(self):
        self.branch('f5', 'main', 'b.txt', 'two\n')
        self.pr(8, 'f5', 'a' * 40, self.squash('f5'))
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#8 '))

    def test_merge_commit_missing(self):
        head = self.branch('f14', 'main', 'b.txt', 'two\n')
        self.squash('f14')
        self.pr(23, 'f14', head, 'b' * 40)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED: merge commit is not in this clone', self.line('#23 '))

    def test_merge_commit_not_in_main(self):
        head = self.branch('f6', 'main', 'b.txt', 'two\n')
        self.pr(9, 'f6', head, head)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('not an ancestor', self.line('#9 '))

    def test_a_failing_git_command_concludes_nothing(self):
        head = self.branch('f7', 'main', 'b.txt', 'two\n')
        self.commit('c.txt', 'elsewhere\n')
        self.pr(10, 'f7', head, self.squash('f7'))
        self.assertEqual(self.broken('diff-tree'), 2)
        self.assertNotIn('MERGED_INTO_MAIN', self.text())

    def test_run_refuses_a_non_zero_exit(self):
        with self.assertRaises(audit.Failed):
            audit.run('git', 'diff', 'no-such-ref', 'HEAD')

    def test_duplicate_and_malformed_input_concludes_nothing(self):
        head = self.branch('f8', 'main', 'b.txt', 'two\n')
        other = self.branch('f9', 'main', 'd.txt', 'unmerged\n')
        merge = self.squash('f8')
        self.pr(11, 'f9', other, merge)
        self.pr(11, 'f8', head, merge)
        self.assertEqual(self.run_audit(), 2)
        self.assertNotIn('MERGED_INTO_MAIN', self.text())
        self.prs = []
        self.assertEqual(self.run_audit([]), 2)
        self.pr(12, 'f8', head, merge)
        self.assertEqual(self.run_audit(), 0)
        good = dict(self.prs[0])
        for change in ({'number': True}, {'number': 0}, {'number': '12'}, {'state': 'merged'}, {'state': 'open'},
                       {'draft': 0}, {'head_sha': 'origin/main'}, {'merge': 'origin/main'}, {'merge': None},
                       {'base_sha': head[:12]}, {'merged_at': ''}, {'head': ''}, {'extra': 1},
                       {'state': 'merged', 'merged_at': None, 'merge': None}, {'merged_at': 'bad'},
                       {'merged_at': '2026-12-21 05:39:40'}, {'draft': True}, {'merged_at': '2026-13-32T28:67:88Z'},
                       {'merged_at': '2026-02-30T00:00:00Z'}, {'merged_at': '2026-12-21T05:39:40Z and more'},
                       {'merged_at': ' 2026-12-21T05:39:40Z'}, {'head': '\n'}, {'head': 'a b'}, {'base': 'main\n'},
                       {'head': 'a\u009bb'}, {'base': 'a\u0085b'}, {'head': 'a\u00a0b'}, {'base': 'a\u200bb'},
                       {'head': 'a\u2028b'}, {'head': 'a\ud800b'}, {'head': 'a\x7fb'}, {'head': ['f8']}, {'base': None}):
            self.prs = [dict(good, **change)]
            self.assertEqual(self.run_audit(), 2, change)
            self.assertNotIn('MERGED_INTO_MAIN', self.text(), change)
        self.prs = [dict(good, head='\ud55c\uae00/\u00e9-f8')]  # a name is any text that is printed as it is
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('#12 \ud55c\uae00/\u00e9-f8 -> main ', self.text())
        for missing in good:
            self.prs = [{k: v for k, v in good.items() if k != missing}]
            self.assertEqual(self.run_audit(), 2, missing)

    # open and closed pull requests

    def test_open_pull_requests_are_listed_and_do_not_fail(self):
        head = self.branch('o1', 'main', 'b.txt', 'two\n')
        self.pr(13, 'o1', head, state='open', draft=True)
        self.assertEqual(self.run_audit(), 0)
        self.assertTrue(self.line('#13 ').endswith('OPEN draft'))
        self.assertEqual(self.run_audit({'13': {'head': head, 'abandoned': True, 'note': 'x'}}), 1)

    def test_closed_unmerged_is_measured_from_its_own_base_and_must_be_recorded(self):
        below = self.branch('s1', 'main', 'b.txt', 'two\n')
        above = self.branch('s2', 's1', 'e.txt', 'stacked\n')
        self.pr(1, 's1', below, self.squash('s1'))
        self.pr(15, 's2', above, base='s1', base_sha=below)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('CLOSED_UNRESOLVED (1 of its 1 changed files', self.line('#15 '))
        good = {'head': above, 'replaced_by': 1, 'note': 'x'}
        self.assertEqual(self.run_audit({'15': good}), 0)
        self.assertIn('CLOSED_REPLACED by #1 ', self.line('#15 '))
        self.assertEqual(self.run_audit({'15': {'head': above, 'abandoned': True, 'note': 'the owner, 2026-12-21'}}), 0)
        self.assertIn('CLOSED_ABANDONED', self.line('#15 '))
        for ack in ({'replaced_by': 1, 'note': 'x'},
                    {'head': below, 'replaced_by': 1, 'note': 'x'},
                    {'head': above, 'replaced_by': 77, 'note': 'x'},
                    {'head': above, 'replaced_by': 15, 'note': 'x'},
                    {'head': above, 'replaced_by': True, 'note': 'x'},
                    {'head': above, 'replaced_by': '1', 'note': 'x'},
                    {'head': above, 'replaced_by': 1.0, 'note': 'x'},
                    {'head': above, 'abandoned': 'false', 'note': 'x'},
                    {'head': above, 'abandoned': 1, 'note': 'x'},
                    {'head': above, 'abandoned': True, 'replaced_by': 1, 'note': 'x'},
                    {'head': above, 'note': 'x'},
                    {'head': above, 'abandoned': True, 'extra': 1, 'note': 'x'},
                    {'head': above, 'replaced_by': 1},
                    {'head': above, 'abandoned': True},
                    {'head': above, 'abandoned': True, 'note': False},
                    {'head': above, 'replaced_by': 1, 'note': '  '},
                    {'head': above, 'abandoned': True, 'note': '\x00'},
                    {'head': above, 'abandoned': True, 'note': '\u200b \u00a0\t\x1b'},
                    'abandoned'):
            self.assertEqual(self.run_audit({'15': ack}), 1, ack)
            self.assertIn('CLOSED_UNRESOLVED', self.line('#15 '), ack)
        self.assertEqual(self.run_audit({'15': good, '1': {'head': below, 'abandoned': True, 'note': 'x'}}), 1)
        self.assertEqual(self.run_audit({'15': good, '99': {'head': above, 'abandoned': True, 'note': 'x'}}), 1)

    def test_a_closed_pull_request_differs_from_main_by_a_mode_too(self):
        self.commit('run.sh', 'echo\n')
        self.g('push', '-q', 'origin', 'main')
        self.g('checkout', '-q', '-b', 'x2', 'main')
        self.g('update-index', '--chmod=+x', 'run.sh')
        self.g('commit', '-q', '-m', 'make run.sh executable')
        head = self.g('rev-parse', 'HEAD')
        self.g('push', '-q', 'origin', 'x2')
        self.g('checkout', '-q', '-f', 'main')
        self.pr(38, 'x2', head)
        self.assertEqual(self.run_audit({'38': {'head': head, 'abandoned': True, 'note': 'the owner, 2026-12-21'}}), 0)
        self.assertIn('(1 of its 1 changed files differ from origin/main)', self.line('#38 '))
        self.g('update-index', '--chmod=+x', 'run.sh')
        self.g('commit', '-q', '-m', 'the same change, made on main')
        self.g('push', '-q', 'origin', 'main')
        self.assertEqual(self.run_audit({'38': {'head': head, 'abandoned': True, 'note': 'the owner, 2026-12-21'}}), 0)
        self.assertIn('(0 of its 1 changed files differ from origin/main)', self.line('#38 '))

    def test_a_replacement_that_is_not_verified_does_not_count(self):
        closed = self.branch('s3', 'main', 'b.txt', 'two\n')
        other = self.branch('s4', 'main', 'g.txt', 'never merged\n')
        self.pr(1, 's4', other, self.g('rev-parse', 'origin/main'))
        self.pr(16, 's3', closed)
        self.assertEqual(self.run_audit({'16': {'head': closed, 'replaced_by': 1, 'note': 'x'}}), 1)
        self.assertIn('NOT_VERIFIED', self.line('#1 '))
        self.assertIn('CLOSED_UNRESOLVED', self.line('#16 '))

    def test_closed_pull_request_whose_commits_are_missing(self):
        self.pr(24, 'lost', 'c' * 40)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('CLOSED_UNRESOLVED (its commits are not in this clone)', self.line('#24 '))

    def test_a_broken_record_file_and_an_empty_listing_conclude_nothing(self):
        broken = self.root / 'records.json'
        real = audit.ACKS
        audit.ACKS = broken
        try:
            for text in ('{"19": ', '{"19": {"abandoned": false, "abandoned": true}}', '{"19": {}, "19": {}}',
                         '{"19": ' + '[' * 100000 + ']' * 100000 + '}'):
                broken.write_text(text)
                said = io.StringIO()
                with contextlib.redirect_stderr(said):
                    self.assertEqual(self.ends(lambda: audit.main(self.prs, None, self.lines.append)), 2, text[:40])
                self.assertEqual(len(said.getvalue().splitlines()), 2, text[:40])
            self.assertEqual(said.getvalue().splitlines()[0], 'pr-audit: RecursionError')
            broken.write_text('{}')
            self.assertEqual(audit.main(self.prs, None, self.lines.append), 0)
            broken.unlink()
            broken.mkdir()
            try:
                code = audit.main(self.prs, None, self.lines.append)
            except OSError as e:
                code = repr(e)
            self.assertEqual(code, 2)
        finally:
            audit.ACKS = real
        self.on_github()
        asked = []
        real, audit.list_prs = audit.list_prs, lambda repo: asked.append(repo) or []
        try:
            with self.gh_is(self.answers()[0]):  # main of the repository is main here: only the empty listing is wrong
                self.assertEqual(audit.main(None, {}, self.lines.append), 2)
        finally:
            audit.list_prs = real
        self.assertEqual(asked, ['o/r'])

    def test_a_program_that_is_not_installed_concludes_nothing(self):
        self.on_github()
        asked = []
        real = audit.list_prs
        audit.list_prs = lambda repo: asked.append(repo) or audit.run(str(self.root / 'no-such-program'), 'api')
        try:
            try:
                code = audit.main(None, {}, self.lines.append)
            except OSError as e:
                code = repr(e)
            self.assertEqual(code, 2)
        finally:
            audit.list_prs = real
        self.assertEqual(asked, ['o/r'])

    def test_main_is_the_remote_branch_and_not_a_local_name_like_it(self):
        head = self.branch('f20', 'main', 'b.txt', 'two\n')
        self.g('merge', '-q', '--squash', 'f20')
        self.g('commit', '-q', '-m', 'f20 (squash), not pushed')
        local = self.g('rev-parse', 'HEAD')
        self.g('branch', 'origin/main', local)
        self.g('tag', 'origin/main', local)
        self.pr(39, 'f20', head, local)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#39 '))
        self.assertIn('origin/main ' + self.g('rev-parse', 'refs/remotes/origin/main')[:7], self.lines[0])

    # branches and work trees

    def test_unpushed_commit_on_a_branch_that_tracks_main(self):
        self.g('checkout', '-q', '-b', 'local-only', '--track', 'origin/main')
        self.commit('f.txt', 'not pushed\n')
        self.g('checkout', '-q', 'main')
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('  local-only ', self.text())

    def test_unpushed_commit_in_a_detached_work_tree(self):
        other = self.root / 'detached'
        self.g('worktree', 'add', '-q', '--detach', str(other), 'main')
        subprocess.run(['git', '-C', str(other), 'commit', '-q', '--allow-empty', '-m', 'not pushed'], check=True, env=ENV)
        self.assertEqual(self.run_audit(), 0)
        self.assertIn(f'  detached HEAD of {other} ', self.text())

    def test_branch_of_a_merged_pull_request_is_not_reported_as_unpushed(self):
        head = self.branch('f10', 'main', 'b.txt', 'two\n')
        self.pr(17, 'f10', head, self.squash('f10'))
        self.g('push', '-q', 'origin', '--delete', 'f10')
        self.g('fetch', '-q', '--prune', 'origin')
        self.assertEqual(self.run_audit(), 0)
        self.assertNotIn('  f10 ', self.text())

    def test_remote_branch_ahead_of_its_pull_request_and_one_without(self):
        head = self.branch('f11', 'main', 'b.txt', 'two\n')
        self.pr(18, 'f11', head, self.squash('f11'))
        self.g('checkout', '-q', 'f11')
        self.commit('g.txt', 'after the merge\n')
        self.g('push', '-q', 'origin', 'f11')
        self.g('checkout', '-q', 'main')
        self.branch('orphan', 'main', 'h.txt', 'no pull request\n')
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('is not the head of its pull request', self.text())
        self.assertNotIn('(it is on origin/main)', self.text())
        self.assertIn('  orphan ', self.text())
        self.g('merge', '-q', '--no-ff', '-m', 'the rest of f11', 'f11')
        self.g('push', '-q', 'origin', 'main')
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('is not the head of its pull request (it is on origin/main)', self.text())
        self.g('checkout', '-q', '--detach')
        self.g('branch', '-f', 'main', head)
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('is not the head of its pull request (it is on origin/main)', self.text())

    def test_no_local_branch(self):
        self.g('checkout', '-q', '--detach')
        self.g('branch', '-D', 'main')
        self.assertEqual(self.run_audit(), 0)

    def test_uncommitted_work_and_reverts_are_listed(self):
        head = self.branch('f12', 'main', 'b.txt', 'two\n')
        self.pr(19, 'f12', head, self.squash('f12'))
        self.g('revert', '--no-edit', 'HEAD')
        self.g('push', '-q', 'origin', 'main')
        pathlib.Path('dirty.txt').write_text('x')
        self.g('config', 'status.showUntrackedFiles', 'no')
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('(1 paths)', self.text())
        self.assertIn('Revert "f12 (squash)"', self.text())

    def test_reverts_are_listed_whatever_git_is_configured_to_match_or_show(self):
        head = self.branch('f21', 'main', 'b.txt', 'two\n')
        self.pr(42, 'f21', head, self.squash('f21'))
        self.g('revert', '--no-edit', 'HEAD')
        self.g('commit', '-q', '--allow-empty', '-m', 'Revert "한글 제목"')
        self.g('commit', '-q', '--allow-empty', '-m', 'tidy up\n\nrevert of the layout, by hand')
        self.g('commit', '-q', '--allow-empty', '-m', 'do not revert this\n\nit says revert, in the middle of a line')
        self.g('commit', '-q', '--allow-empty', '-m', 'a control character \x01 in the message')
        self.g('checkout', '-q', '-b', 'side21')
        self.g('commit', '-q', '--allow-empty', '-m', 'Revert "on a side branch"')
        self.g('checkout', '-q', 'main')
        self.g('merge', '-q', '--no-ff', '-m', 'merge side21', 'side21')
        self.g('push', '-q', 'origin', 'main')
        self.g('checkout', '-q', '-b', 'aside', head)
        self.g('commit', '-q', '--allow-empty', '-m', 'Revert "not on main"')
        for key, value in (('grep.patternType', 'fixed'), ('log.showSignature', 'true'), ('gpg.program', '/usr/bin/false'),
                           ('i18n.logOutputEncoding', 'CP949')):
            self.g('config', key, value)
        self.assertEqual(self.run_audit(), 0)
        listed = self.text().split('call themselves a revert')[1]
        self.assertIn('Revert "f21 (squash)"', listed)
        self.assertIn(' tidy up', listed)
        self.assertIn('Revert "한글 제목"', listed)
        self.assertIn('Revert "on a side branch"', listed)
        self.assertNotIn('do not revert this', listed)
        self.assertNotIn('not on main', listed)

    def test_the_tests_do_not_read_the_configuration_of_whoever_runs_them(self):
        home = self.root / 'home'
        home.mkdir()
        (home / '.gitconfig').write_text('[probe]\n\tseen = yes\n')
        with self.caller_set(HOME=str(home), XDG_CONFIG_HOME=str(home / 'none')):
            self.assertEqual(audit.git('config', '--get', 'probe.seen', ok=(0, 1))[1], '')

    def test_the_repositories_of_the_tests_are_not_the_ones_the_caller_named(self):
        other = self.root / 'other-repository'
        subprocess.run(['git', 'init', '-q', '-b', 'main', str(other)], check=True, env=ENV)
        subprocess.run(['git', '-C', str(other), 'commit', '-q', '--allow-empty', '-m', 'theirs'], check=True, env=ENV)
        (other / 'staged.txt').write_text('x')
        subprocess.run(['git', '-C', str(other), 'add', 'staged.txt'], check=True, env=ENV)
        index = other / '.git' / 'index'
        before = (index.read_bytes(), subprocess.run(['git', '-C', str(other), 'rev-parse', 'HEAD'], check=True, env=ENV,
                                                     capture_output=True).stdout)
        inner = subprocess.run([sys.executable, '-B', __file__, 'Case.test_squash_merge_on_a_current_base'], capture_output=True,
                               env=dict(os.environ, GIT_DIR=str(other / '.git'), GIT_WORK_TREE=str(other),
                                        GIT_INDEX_FILE=str(index)))
        self.assertEqual(inner.returncode, 0, inner.stderr.decode(errors='replace')[-400:])
        after = (index.read_bytes(), subprocess.run(['git', '-C', str(other), 'rev-parse', 'HEAD'], check=True, env=ENV,
                                                    capture_output=True).stdout)
        self.assertEqual(before, after)

    def test_what_the_caller_set_for_git_does_not_choose_what_is_audited(self):
        program, marker = self.marker_program('filter-inherited')
        pathlib.Path('.gitattributes').write_text('*.txt filter=probe\n')
        self.g('add', '.gitattributes')
        self.g('commit', '-q', '-m', 'attributes')
        self.g('push', '-q', 'origin', 'main')
        second = self.root / 'second'
        self.g('worktree', 'add', '-q', str(second), '-b', 'second', 'main')
        pathlib.Path('dirty.txt').write_text('x')
        os.utime('a.txt', (1, 1))
        elsewhere = self.root / 'elsewhere'
        subprocess.run(['git', 'init', '-q', '-b', 'main', str(elsewhere)], check=True, env=ENV)
        git_dir = self.g('-C', str(second), 'rev-parse', '--absolute-git-dir')
        for variables in ({'GIT_DIR': git_dir, 'GIT_WORK_TREE': str(second)},
                          {'GIT_DIR': str(elsewhere / '.git')},
                          {'GIT_INDEX_FILE': str(elsewhere / '.git' / 'index')},
                          {'GIT_CONFIG_PARAMETERS': f"'filter.probe.process'='{program}' 'filter.probe.required'='true'"},
                          {'GIT_CONFIG_COUNT': '1', 'GIT_CONFIG_KEY_0': 'filter.probe.clean', 'GIT_CONFIG_VALUE_0': str(program)}):
            with self.caller_set(**variables):
                self.assertEqual(self.run_audit(), 0, variables)
            self.assertIn(f'  {self.work} (1 paths)', self.text(), variables)
            self.assertNotIn(f'  {second} (', self.text(), variables)
            self.assertFalse(marker.exists(), variables)
            os.utime('a.txt', (1, 1))

    def test_a_partial_clone_is_refused_whatever_configuration_file_the_caller_named(self):
        origin = self.root / 'origin.git'
        subprocess.run(['git', '-C', str(origin), 'config', 'uploadpack.allowFilter', 'true'], check=True, env=ENV)
        partial = self.root / 'partial'
        subprocess.run(['git', 'clone', '-q', '--filter=blob:none', origin.as_uri(), str(partial)], check=True, env=ENV,
                       capture_output=True)
        os.chdir(partial)
        try:
            with self.caller_set(GIT_CONFIG=os.devnull):
                self.assertEqual(self.run_audit(), 2)
        finally:
            os.chdir(self.work)

    def test_replacement_objects_and_grafts_are_not_followed(self):
        head = self.branch('f23', 'main', 'b.txt', 'two\n')
        base = self.g('rev-parse', 'main')
        self.g('checkout', '-q', '-b', 'squashed', base)
        self.g('merge', '-q', '--squash', 'f23')
        self.g('commit', '-q', '-m', 'what a squash of f23 would be')
        squashed = self.g('rev-parse', 'HEAD')
        self.g('checkout', '-q', '-b', 'partly', base)
        partly = self.commit('c.txt', 'another change\n')
        self.g('checkout', '-q', 'main')
        pathlib.Path('c.txt').write_text('another change\n')
        self.g('add', 'c.txt')
        both = self.commit('b.txt', 'two\n')
        self.pr(44, 'f23', head, self.push_main())
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#44 '))
        self.g('replace', both, squashed)
        self.assertEqual(self.g('rev-parse', both + '^{tree}'), self.g('rev-parse', squashed + '^{tree}'))
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#44 '))
        self.g('replace', '-d', both)
        grafts = pathlib.Path(self.g('rev-parse', '--absolute-git-dir')) / 'info' / 'grafts'
        grafts.parent.mkdir(exist_ok=True)
        grafts.write_text(f'{both} {partly}\n')
        self.assertEqual(self.g('rev-parse', both + '^'), partly)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#44 '))

    def test_a_removed_work_tree_is_named_and_an_unreadable_one_concludes_nothing(self):
        gone = self.root / 'gone'
        self.g('worktree', 'add', '-q', str(gone), '-b', 'gone', 'main')
        shutil.rmtree(gone)
        self.assertEqual(self.run_audit(), 0)
        self.assertIn(f'  {gone} is gone', self.text())
        self.assertEqual(self.broken('status'), 2)

    def marker_program(self, name):
        marker = self.root / (name + '-ran')
        program = self.root / name
        program.write_text(f'#!/bin/sh\ntouch "{marker}"\ncat\n')
        program.chmod(program.stat().st_mode | stat.S_IXUSR)
        return program, marker

    def test_it_starts_no_file_system_monitor(self):
        program, marker = self.marker_program('monitor')
        self.g('config', 'core.fsmonitor', str(program))
        pathlib.Path('dirty.txt').write_text('x')
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('(1 paths)', self.text())
        self.assertFalse(marker.exists())

    def test_it_counts_the_changes_of_a_work_tree_without_running_its_content_filters(self):
        pathlib.Path('.gitattributes').write_text('*.txt filter=probe\n*.dat filter=only\n')
        pathlib.Path('d.dat').write_text('data\n')
        self.g('add', '.gitattributes', 'd.dat')
        self.g('commit', '-q', '-m', 'attributes')
        self.g('push', '-q', 'origin', 'main')
        self.g('config', 'filter.only.required', 'true')
        for key in ('clean', 'process', 'smudge'):
            program, marker = self.marker_program('filter-' + key)
            self.g('config', f'filter.probe.{key}', str(program))
            self.g('config', 'filter.probe.required', 'true')
            os.utime('a.txt', (1, 1))
            os.utime('d.dat', (1, 1))
            pathlib.Path('dirty.txt').write_text('x')
            self.assertEqual(self.run_audit(), 0, key)
            self.assertIn(f'  {self.work} (1 paths)', self.text(), key)
            self.assertFalse(marker.exists(), key)
            pathlib.Path('a.txt').write_text('changed\n')
            self.assertEqual(self.run_audit(), 0, key)
            self.assertIn(f'  {self.work} (2 paths)', self.text(), key)
            self.assertFalse(marker.exists(), key)
            pathlib.Path('a.txt').write_text('one\n')
            self.g('config', '--unset', f'filter.probe.{key}')

    def test_it_turns_off_the_content_filter_of_each_work_tree(self):
        program, marker = self.marker_program('filter-other')
        other = self.root / 'other'
        self.g('config', 'extensions.worktreeConfig', 'true')
        self.g('worktree', 'add', '-q', str(other), '-b', 'other', 'main')
        (other / '.gitattributes').write_text('*.txt filter=probe\n')
        self.g('-C', str(other), 'config', '--worktree', 'filter.probe.clean', str(program))
        os.utime(other / 'a.txt', (1, 1))
        self.assertEqual(self.run_audit(), 0)
        self.assertIn(f'  {other} (1 paths)', self.text())
        self.assertFalse(marker.exists())

    def test_it_does_not_look_into_a_submodule(self):
        inner = self.root / 'inner'
        subprocess.run(['git', 'init', '-q', '-b', 'main', str(inner)], check=True, env=ENV)
        subprocess.run(['git', '-C', str(inner), 'commit', '-q', '--allow-empty', '-m', 'inner'], check=True, env=ENV)
        self.g('-c', 'protocol.file.allow=always', 'submodule', '--quiet', 'add', inner.as_uri(), 'sub')
        self.g('commit', '-q', '-m', 'a submodule')
        self.g('push', '-q', 'origin', 'main')
        (self.work / 'sub' / 'inside.txt').write_text('x')
        self.assertEqual(self.run_audit(), 0)
        self.assertNotIn('paths)', self.text())

    def test_without_the_main_of_origin_nothing_is_concluded(self):
        head = self.branch('f22', 'main', 'b.txt', 'two\n')
        self.pr(43, 'f22', head, self.squash('f22'))
        self.assertEqual(self.run_audit(), 0)
        self.g('update-ref', '-d', 'refs/remotes/origin/main')
        self.g('branch', 'origin/main', 'main')
        self.assertEqual(self.run_audit(), 2)

    def test_it_refuses_a_partial_clone_however_it_is_configured(self):
        for key, value in (('extensions.partialClone', 'origin'), ('remote.origin.promisor', 'true'),
                           ('remote.origin.partialCloneFilter', 'blob:none'), ('remote.other.promisor', 'true')):
            self.g('config', key, value)
            self.assertEqual(self.run_audit(), 2, key)
            self.g('config', '--unset', key)
        self.assertEqual(self.run_audit(), 0)

    def test_it_refuses_a_clone_made_with_a_filter(self):
        origin = self.root / 'origin.git'
        subprocess.run(['git', '-C', str(origin), 'config', 'uploadpack.allowFilter', 'true'], check=True, env=ENV)
        for kind in ('blob:none', 'tree:0'):
            partial = self.root / ('partial-' + kind.replace(':', '-'))
            subprocess.run(['git', 'clone', '-q', '--filter=' + kind, origin.as_uri(), str(partial)], check=True, env=ENV,
                           capture_output=True)
            os.chdir(partial)
            try:
                self.assertEqual(self.run_audit(), 2, kind)
            finally:
                os.chdir(self.work)

    def test_a_work_tree_whose_status_fails_concludes_nothing(self):
        bad = self.root / 'bad'
        self.g('worktree', 'add', '-q', str(bad), '-b', 'bad', 'main')
        index = pathlib.Path(self.g('-C', str(bad), 'rev-parse', '--absolute-git-dir')) / 'index'
        index.write_bytes(b'not an index')
        self.assertEqual(self.run_audit(), 2)

    # what it reads and what it leaves behind

    def test_it_writes_nothing_and_takes_no_optional_lock(self):
        head = self.branch('f13', 'main', 'b.txt', 'two\n')
        self.commit('c.txt', 'elsewhere\n')
        merge = self.squash('f13')
        self.pr(20, 'f13', head, merge)
        self.pr(25, 'f15', self.branch('f15', 'main~2', 'd.txt', 'unmerged\n'), merge)

        def state():
            seen = self.g('count-objects', '-v'), self.g('for-each-ref'), self.g('--no-optional-locks', 'status', '--porcelain')
            return seen, sorted((str(f), f.stat().st_mtime_ns) for f in pathlib.Path('.git').rglob('*') if f.is_file())
        before, seen, real = state(), [], audit.subprocess.run

        def spy(cmd, **kw):
            seen.append((kw['env'].get('GIT_OPTIONAL_LOCKS'), kw['env'].get('GIT_NO_LAZY_FETCH')))
            return real(cmd, **kw)
        audit.subprocess.run = spy
        try:
            self.assertEqual(self.run_audit(), 1)
        finally:
            audit.subprocess.run = real
        self.assertIn('MERGED_INTO_MAIN', self.line('#20 '))
        self.assertIn('NOT_VERIFIED', self.line('#25 '))
        self.assertEqual(set(seen), {('0', '1')})
        self.assertEqual(before, state())

    def test_every_page_of_pull_requests_is_read(self):
        one = self.open_pr(21, 'p1')
        self.on_github()
        with self.gh_is(self.answers(one, dict(one, number=22))[0]):
            self.assertEqual(audit.main(None, {}, self.lines.append), 0)
        self.assertIn('2 pull requests', self.lines[1])
        self.assertTrue(self.line('#22 ').endswith('OPEN checks: linux=success'))

    def test_the_pull_requests_are_those_of_the_repository_that_origin_is(self):
        one = self.open_pr(31, 'p2')
        script, calls = self.answers(one)
        self.g('config', 'remote.origin.pushurl', 'https://github.com/pushed/elsewhere.git')
        self.g('config', 'url.https://github.com/.insteadOf', 'hub:')
        taken = {'https://github.com/o1/r1.git': 'o1/r1', 'https://github.com/o2/r2': 'o2/r2', 'https://github.com/o3/r3/': 'o3/r3',
                 'git@github.com:o4/r4.git': 'o4/r4', 'ssh://git@github.com/o5/r5.git': 'o5/r5', 'https://github.com/o6/rXgit': 'o6/rXgit',
                 'https://github.com/O-7/r_7.x': 'O-7/r_7.x', 'hub:o8/r8.git': 'o8/r8', 'git@github.com:o9/r9': 'o9/r9',
                 'ssh://git@github.com/o10/r10': 'o10/r10', 'https://github.com/o11/r11.git/': 'o11/r11',
                 'https://github.com/o12/r-name.git': 'o12/r-name', 'https://github.com/o13/.github.git': 'o13/.github',
                 'git@github.com:o14/r14.git/': 'o14/r14', 'ssh://git@github.com/o15/r15/': 'o15/r15'}
        for url, repo in taken.items():
            self.on_github(url)
            calls.write_text('')
            self.lines = []
            with self.gh_is(script), self.caller_set(GH_REPO='another/repository', GH_HOST='github.example.invalid'):
                self.assertEqual(audit.main(None, {}, self.lines.append), 0, url)
            self.assertEqual(self.lines[0], f'pull requests of github.com/{repo}, the repository that origin is', url)
            # the whole of each call, with what it asks gh to take out of the answer: the `gh` of these tests answers
            # with what the script should get, it does not apply that filter (the real one does, in the audit of the PR)
            self.assertEqual(calls.read_text().splitlines(), [
                f'api --hostname github.com --paginate repos/{repo}/pulls?state=all&per_page=100 --jq .[] | {{number, state, draft, '
                'merged_at, merge: .merge_commit_sha, head: .head.ref, head_sha: .head.sha, base: .base.ref, base_sha: .base.sha}',
                f'api --hostname github.com --paginate repos/{repo}/git/ref/heads/main --jq .object.sha',
                f'api --hostname github.com --paginate repos/{repo}/commits/{one["head_sha"]}/check-runs?per_page=100'
                ' --jq .check_runs[] | "\\(.name)=\\(.conclusion // .status)"'], url)
        refused = (str(self.root / 'origin.git'), 'https://example.com/o/r.git', 'https://github.com.example.com/o/r.git',
                   'https://githubXcom/o/r.git', 'git@example.com:o/r.git', 'ssh://git@example.com/o/r.git',
                   'ssh://root@github.com/o/r.git', 'root@github.com:o/r.git', 'http://github.com/o/r.git', 'https://github.com/o',
                   'https://github.com/o/r/pulls', 'https://github.com/o/.', 'https://github.com/o/..', 'https://github.com/o.x/r.git',
                   'https://github.com/o/r?x=1', 'https://github.com/o/r#x', 'https://github.com/o/r.git ', ' https://github.com/o/r.git',
                   '\thttps://github.com/o/r.git',
                   'https://someone@github.com/o/r.git', 'https://someone:hunter2@github.com/o/r.git',
                   'https://outside.invalid?@github.com/o/r.git', 'https://outside.invalid#@github.com/o/r.git',
                   'https://GitHub.com/o/r.git', 'https://github.com:443/o/r.git', 'ssh://git@github.com:22/o/r.git',
                   'ssh://git@githubXcom/o/r.git', 'git@githubXcom:o/r.git', 'ssh://git:hunter2@github.com/o/r.git',
                   'https://github.com/o_x/r.git',
                   'https://someone:hunter2@example.com/o/r.git')
        for url in refused:
            self.on_github(url)
            self.assertEqual(self.g('remote', 'get-url', 'origin'), url.strip(), 'git gives the url back as it was set')
            calls.write_text('')
            said = io.StringIO()
            with self.gh_is(script), contextlib.redirect_stderr(said):
                self.assertEqual(audit.main(None, {}, self.lines.append), 2, repr(url))
            self.assertEqual(calls.read_text(), '', repr(url))
            self.assertIn('the url of origin is not https://github.com/OWNER/NAME, git@github.com:OWNER/NAME or '
                          'ssh://git@github.com/OWNER/NAME', said.getvalue(), repr(url))
            self.assertNotIn('hunter2', said.getvalue())

    def test_only_the_end_of_line_that_git_adds_is_taken_off_the_url(self):
        real = audit.run
        try:
            for said, repo in ((b'https://github.com/o/r.git\n', 'o/r'), (b'https://github.com/o/r.git', 'o/r'),
                               (b'https://github.com/o/r.git\n\n', None), (b'https://github.com/o/r.git\r\n', None),
                               (b'https://github.com/o/r.git\t\n', None), (b'https://github.com/o/r.git \n', None),
                               (b'\nhttps://github.com/o/r.git\n', None)):
                audit.run = lambda *cmd, **kw: (0, said)
                if repo:
                    self.assertEqual(audit.repository(), repo, said)
                else:
                    with self.assertRaises(audit.Failed, msg=said):
                        audit.repository()
        finally:
            audit.run = real

    def test_nothing_that_a_failing_command_said_is_shown(self):
        """Not its words and not its arguments: only the program, its subcommand and its exit status."""
        one = self.open_pr(34, 'p5')
        self.on_github()
        script = self.answers(one)[0]
        words = 'Authorization: Bearer SYNTHETIC-TOKEN user FAKE :pw@host https://example.invalid/tok\\nsecond line'
        for call in ('*pulls*', '*git/ref/heads/main*', '*check-runs*'):
            for status in (1, 4):
                failing = script.replace('case "$*" in\n', f'case "$*" in\n  {call}) printf \'{words}\\n\' >&2; '
                                         f'printf \'{words}\\n\'; exit {status};;\n')
                self.assertNotEqual(failing, script)
                self.lines = []
                said, printed = io.StringIO(), io.StringIO()
                with self.gh_is(failing), contextlib.redirect_stderr(said), contextlib.redirect_stdout(printed):
                    self.assertEqual(audit.main(None, {}, self.lines.append), 2, call)
                self.assertEqual(printed.getvalue(), '', call)
                self.assertNotIn('SYNTHETIC', self.text(), call)
                self.assertEqual(said.getvalue(), f'pr-audit: gh api exited {status} (what it said is not shown here: run it by hand to read it)\n'
                                 'pr-audit: a command failed or the input is malformed, nothing can be concluded\n', call)
        for cmd, shown in ((('git', '-C', str(self.root / 'no-such' / 'FAKE-USER@host'), 'status'), 'git status exited 128 '),
                           (('git', 'FAKE-USER@host:x'), 'git (subcommand not shown) exited 1 '),
                           (('git', 'rev-parse', '--verify', 'FAKE-USER^{commit}'), 'git rev-parse exited 128 ')):
            with self.assertRaises(audit.Failed) as failed:
                audit.run(*cmd)
            self.assertEqual(str(failed.exception), shown + '(what it said is not shown here: run it by hand to read it)')

    def test_an_error_of_python_is_named_without_its_text(self):
        self.on_github()
        deep = self.root / 'deep-SYNTHETIC-TOKEN'
        deep.write_text('[' * 100000 + ']' * 100000 + '\n')
        end = 'pr-audit: a command failed or the input is malformed, nothing can be concluded\n'
        for answer, shown in (("printf '%s\\n' '{\"SYNTHETIC-TOKEN\": tr'", 'JSONDecodeError at line 1 column 21 of what was read as JSON'),
                              ("printf 'SYNTHETIC-TOKEN \\377\\n'", 'UnicodeDecodeError'),
                              (f'cat {shlex.quote(str(deep))}', 'RecursionError')):
            said, printed = io.StringIO(), io.StringIO()
            with self.gh_is(f'#!/bin/sh\n{answer}\n'), contextlib.redirect_stderr(said), contextlib.redirect_stdout(printed):
                self.assertEqual(self.ends(lambda: audit.main(None, {}, self.lines.append)), 2, shown)
            self.assertEqual(said.getvalue(), f'pr-audit: {shown}\n{end}')
            self.assertEqual(printed.getvalue(), '', shown)
        real, audit.ACKS = audit.ACKS, self.root / 'records-SYNTHETIC-TOKEN'
        audit.ACKS.mkdir()
        try:
            said, printed = io.StringIO(), io.StringIO()
            with contextlib.redirect_stderr(said), contextlib.redirect_stdout(printed):
                self.assertEqual(audit.main([], None, self.lines.append), 2)
            self.assertEqual(said.getvalue(), f'pr-audit: IsADirectoryError (Is a directory)\n{end}')
            self.assertEqual(printed.getvalue(), '')
        finally:
            audit.ACKS = real
        said = io.StringIO()
        with self.caller_set(PATH=str(self.root / 'no-SYNTHETIC-TOKEN-here')), contextlib.redirect_stderr(said):
            self.assertEqual(audit.main(None, {}, self.lines.append), 2)
        self.assertEqual(said.getvalue().splitlines()[0], 'pr-audit: FileNotFoundError (No such file or directory)')

    def test_what_a_malformed_record_holds_is_not_shown(self):
        """Neither a record of the listing nor a key of the record file is printed when it is not what it must be."""
        one = self.open_pr(36, 'p6')
        self.on_github()
        forged = '#42 topic -> main head 0000000 merge 0000000 MERGED_INTO_MAIN'
        last = dict(one, number=39)
        end = 'pr-audit: a command failed or the input is malformed, nothing can be concluded\n'
        for record in ({'head': 'Authorization: Bearer SYNTHETIC-TOKEN'}, f'SYNTHETIC-TOKEN\n{forged}', dict(one, number=37, head=f'SYNTHETIC-TOKEN\n{forged}'),
                       dict(one, number=37, head='SYNTHETIC\u009bFORGED'), dict(one, number=37, base='SYNTHETIC\u0085FORGED')):
            self.lines = []
            said, printed = io.StringIO(), io.StringIO()
            with self.gh_is(self.answers(one, record, last)[0]), contextlib.redirect_stderr(said), contextlib.redirect_stdout(printed):
                self.assertEqual(audit.main(None, {}, self.lines.append), 2, record)
            self.assertEqual(said.getvalue(), f'pr-audit: pull request record 2 of the 3 listed is malformed (what it holds is not shown here)\n{end}', record)
            self.assertEqual(printed.getvalue(), '', record)
            self.assertEqual(self.lines, ['pull requests of github.com/o/r, the repository that origin is'], record)
        # a field written twice: json would keep the last, and the first could say another state
        written, twice = json.dumps(one), json.dumps(one).replace('{', '{"state": "closed", "head": "SYNTHETIC-TOKEN", ', 1)
        script = self.answers(one)[0]
        self.assertEqual(json.loads(twice), one)
        self.assertIn(shlex.quote(written), script)
        self.lines = []
        said, printed = io.StringIO(), io.StringIO()
        with self.gh_is(script.replace(shlex.quote(written), shlex.quote(twice))), contextlib.redirect_stderr(said), contextlib.redirect_stdout(printed):
            self.assertEqual(audit.main(None, {}, self.lines.append), 2)
        self.assertEqual(said.getvalue(), f'pr-audit: a pull request record has a field twice\n{end}')
        self.assertEqual(printed.getvalue(), '')
        self.assertEqual(self.lines, [])
        self.prs = [one]
        self.assertEqual(self.run_audit(), 0)
        clean = self.lines
        self.assertEqual(clean[-1], 'merged pull requests NOT_VERIFIED, closed pull requests unresolved and wrong records: 0')
        self.assertNotIn('CLOSED_UNMERGED.json', self.text())
        for keys in ((f'123\n{forged}\n',), ('SYNTHETIC-TOKEN',), ('042',), ('36 ',), ('',), ('7x', 'SYNTHETIC-TOKEN', '99')):
            said, printed = io.StringIO(), io.StringIO()
            with contextlib.redirect_stderr(said), contextlib.redirect_stdout(printed):
                self.assertEqual(self.run_audit({key: {} for key in keys}), 1, keys)
            self.assertEqual(said.getvalue() + printed.getvalue(), '', keys)
            strange = [key for key in keys if key != '99']
            self.assertEqual([l for l in self.lines if l not in clean[:-1]],
                             ['CLOSED_UNMERGED.json has a record for 99, which is not a pull request closed without merging'] * (len(keys) - len(strange))
                             + [f'CLOSED_UNMERGED.json has keys that are not the number of a pull request: {len(strange)} (they are not shown here)',
                                f'merged pull requests NOT_VERIFIED, closed pull requests unresolved and wrong records: {len(keys)}'], keys)
        # with other problems and a good record beside them: each is counted once, and a good record is not counted
        gone = [self.branch(f'p6{c}', 'main', f'{c}.txt', 'gone\n', push=False) for c in 'xyz']  # origin is a url of GitHub here
        for number, head in zip((40, 41, 42), gone):
            self.pr(number, f'p6-{number}', head)
        records = {'40': {'head': gone[0], 'abandoned': True, 'note': 'the owner, 2026-12-22'}, '99': {}, 'SYNTHETIC-TOKEN': {}}
        self.assertEqual(self.run_audit(records), 1)
        self.assertIn('CLOSED_ABANDONED on record', self.line('#40 '))
        self.assertEqual([self.line(f'#{n} ').split(' (')[0].split()[-1] for n in (41, 42)], ['CLOSED_UNRESOLVED'] * 2)
        self.assertEqual([l for l in self.lines if l.startswith('CLOSED_UNMERGED.json')],
                         ['CLOSED_UNMERGED.json has a record for 99, which is not a pull request closed without merging',
                          'CLOSED_UNMERGED.json has keys that are not the number of a pull request: 1 (they are not shown here)'])
        self.assertEqual(self.lines[-1], 'merged pull requests NOT_VERIFIED, closed pull requests unresolved and wrong records: 4')

    def test_a_name_can_neither_start_a_line_nor_move_the_cursor(self):
        seen = []
        audit.plain(seen.append)('a\nb\x1b[0m\tc\u2028d\x7f \u00e9 \ud55c\uae00 #1 -> x')
        self.assertEqual(seen, ['a?b?[0m?c?d? \u00e9 \ud55c\uae00 #1 -> x'])
        one = self.open_pr(38, 'p7')
        self.on_github()
        script = self.answers(one)[0]
        named = script.replace('echo "linux=success"', "printf '\\033[31mSYNTHETIC=success\\tlinux=success\\033[0m\\n'")
        self.assertNotEqual(named, script)
        with self.gh_is(named):
            self.assertEqual(audit.main(None, {}, self.lines.append), 0)
        self.assertIn(' OPEN checks: ?[31mSYNTHETIC=success?linux=success?[0m', self.line('#38 '))

    def test_what_git_says_about_the_url_of_origin_is_not_shown(self):
        script, calls = self.answers(self.open_pr(32, 'p3'))
        self.g('config', 'transfer.credentialsInUrl', 'die')
        for url in ('https://TOKEN-AS-USER:hunter2@github.com/o/r.git', 'https://TOKEN-AS-USER@github.com/o/r.git',
                    'https://someone:TOKEN-AS-USER@example.com/o/r.git'):
            self.g('config', 'remote.origin.url', url)
            for run in (lambda: audit.main(None, {}, self.lines.append), self.run_audit):
                said = io.StringIO()
                with self.gh_is(script), contextlib.redirect_stderr(said):
                    run()
                self.assertNotIn('TOKEN-AS-USER', said.getvalue(), url)
                self.assertNotIn('hunter2', said.getvalue(), url)
            said = io.StringIO()
            with self.gh_is(script), contextlib.redirect_stderr(said):
                self.assertEqual(audit.main(None, {}, self.lines.append), 2, url)
            self.assertEqual(calls.read_text(), '', url)

    def test_main_here_must_be_the_main_of_that_repository_now(self):
        before = self.g('rev-parse', 'origin/main')
        one = self.open_pr(33, 'p4')
        self.commit('later.txt', 'later\n')
        self.g('push', '-q', 'origin', 'main')
        tip = self.g('rev-parse', 'origin/main')
        self.assertNotEqual(tip, before)
        self.assertEqual(one['base_sha'], before, 'the pull request was opened on what main was then')
        closed = dict(one, state='closed', number=35)
        self.on_github()
        other = tip[:7] + ('0' if tip[7] != '0' else '1') * 33
        last = tip[:-1] + ('0' if tip[-1] != '0' else '1')
        for prs in ((one,), (closed,)):
            self.lines = []
            with self.gh_is(self.answers(*prs)[0]), contextlib.redirect_stderr(io.StringIO()):
                self.assertNotEqual(audit.main(None, {}, self.lines.append), 2, 'main here is main there: the audit goes on')
            self.assertIn(f'origin/main {tip[:7]}, 1 pull requests', self.lines[1])
            for there in (one['head_sha'], before, '', 'not a commit', tip[:7], other, f'{tip}\n{other}', tip + '0', last):
                self.lines = []
                said = io.StringIO()
                with self.gh_is(self.answers(*prs, main=shlex.quote(there))[0]), contextlib.redirect_stderr(said):
                    self.assertEqual(audit.main(None, {}, self.lines.append), 2, there)
                self.assertIn('refs/remotes/origin/main is not the commit that main of the repository is now', said.getvalue())
                self.assertEqual(self.lines, ['pull requests of github.com/o/r, the repository that origin is'])

    # the mutation runner (context/audits/pr_audit_mutations.py)

    def test_the_mutation_runner_keeps_the_tests_apart_from_its_caller(self):
        if not RUNNER.exists():
            self.skipTest('the mutation runner is not next to these tests')
        spec = importlib.util.spec_from_file_location('pr_audit_mutations', RUNNER)
        runner = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(runner)
        seen, real = [], subprocess.run

        def spy(cmd, **kw):
            env = os.environ if kw.get('env') is None else kw['env']
            seen.append((sorted(k for k in env if k.startswith('GIT_')), kw.get('stdin')))
            return subprocess.CompletedProcess(cmd, -9, b'', b'')
        said = io.StringIO()
        subprocess.run = spy
        try:
            with self.caller_set(GIT_DIR=str(self.root / 'no-such.git'), GIT_INDEX_FILE=str(self.root / 'no-such-index'),
                                 GIT_CONFIG_PARAMETERS="'core.bare=true'", GIT_NOT_KNOWN_YET='1'), contextlib.redirect_stdout(said):
                try:
                    code = runner.main()
                    one = runner.attempt(('x', 'scripts/pr-audit.py', ("HOST = 'github.com'\n", "HOST = 'github.com' \n")), runner.read())
                except IndexError as e:
                    self.fail(f'a test run that says nothing stops the runner: {e!r}')
        finally:
            subprocess.run = real
        self.assertEqual(code, 2)
        self.assertIn('FAILS  no output (exit status -9)', said.getvalue())
        self.assertEqual(one, ('x', False, 'no output (exit status -9)'))
        self.assertEqual(seen, [([], subprocess.DEVNULL)] * 3)

    def test_the_mutation_runner_says_detected_only_for_a_failed_assertion(self):
        if not RUNNER.exists():
            self.skipTest('the mutation runner is not next to these tests')
        spec = importlib.util.spec_from_file_location('pr_audit_mutations', RUNNER)
        runner = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(runner)
        for last, is_failure in (('FAILED (failures=1)', True), ('FAILED (failures=12, errors=1)', True), ('FAILED (errors=1)', False),
                                 ('FAILED (errors=1, expected failures=1)', False), ('FAILED (failures=0, errors=1)', False),
                                 ('unrelated failures=1', False), ('OK', False), ('', False), ('FAILED (failures=1,', False),
                                 ('FAILED (failures=2) unrelated', False), ('FAILED (failures=1, skipped=2, expected failures=1)', True),
                                 ('FAILED (failures=1, SYNTHETIC=1)', False), ('x FAILED (failures=1)', False),
                                 ('FAILED (failures=1, errors=1, errors=2)', False), ('FAILED (failures=1, skipped=1, errors=1)', False),
                                 ('FAILED (failures=1, errors=0)', False),
                                 ('FAILED (failures=1, errors=2, skipped=1, expected failures=1, unexpected successes=1)', True)):
            self.assertIs(runner.failed(last), is_failure, last)
        sources = runner.read()
        self.assertEqual(sorted(sources), sorted((runner.SCRIPT, runner.TESTS, runner.RUNNER)))
        said_of = {runner.SCRIPT: (1, b'first line\nFAILED (failures=1)'), runner.TESTS: (1, b'first line\nFAILED (errors=1, expected failures=1)'),
                   runner.RUNNER: (0, b'first line\nOK')}
        seen, real = [], subprocess.run

        def spy(cmd, cwd=None, **kw):
            if cmd[0] == 'git':
                return subprocess.CompletedProcess(cmd, 0, b'git version 0.0.0\n', b'')
            if pathlib.Path(cwd) == runner.ROOT:
                return subprocess.CompletedProcess(cmd, 0, b'', b'first line\nOK')
            changed = {f: (pathlib.Path(cwd) / f).read_text(encoding='utf-8') for f in sources}
            changed = {f: text for f, text in changed.items() if text != sources[f]}
            seen.append(changed)
            status, words = said_of[next(iter(changed))] if changed else (0, b'first line\nOK')
            return subprocess.CompletedProcess(cmd, status, b'', words)
        in_script, in_tests, in_runner = "HOST = 'github.com'\n", 'if __name__ == ' "'__main__':\n", 'def clean' '():\n'
        runner.MUTATIONS = {'a': (in_script, "HOST = 'elsewhere'\n")}
        runner.TEST_MUTATIONS = {'b': (in_tests, 'if True:\n')}
        runner.RUNNER_MUTATIONS = {'c': (in_runner, 'def clean(*a):\n'), 'd': ('a text that is in none ' 'of the three files', '')}
        said = io.StringIO()
        subprocess.run = spy
        try:
            with contextlib.redirect_stdout(said):
                code = runner.main()
                runner.TEST_MUTATIONS, runner.RUNNER_MUTATIONS = {}, {}
                alone = runner.main()
        finally:
            subprocess.run = real
        self.assertEqual(said.getvalue().splitlines()[1:7], [
            f"{'the script as it is':52s} PASSES  OK", f"{'a':52s} DETECTED  FAILED (failures=1)",
            f"{'b':52s} NOT DETECTED  FAILED (errors=1, expected failures=1)", f"{'c':52s} NOT DETECTED  OK",
            f"{'d':52s} DOES NOT APPLY  0 matches", 'not detected or not applicable: 3'])
        self.assertEqual((code, alone), (1, 0))
        self.assertEqual(said.getvalue().splitlines()[-1], 'not detected or not applicable: 0')
        self.assertEqual(sorted((f, text) for one in seen for f, text in one.items()), sorted(
            [(runner.SCRIPT, sources[runner.SCRIPT].replace(in_script, "HOST = 'elsewhere'\n")),
             (runner.TESTS, sources[runner.TESTS].replace(in_tests, 'if True:\n')),
             (runner.RUNNER, sources[runner.RUNNER].replace(in_runner, 'def clean(*a):\n')),
             (runner.SCRIPT, sources[runner.SCRIPT].replace(in_script, "HOST = 'elsewhere'\n"))]))
        self.assertEqual([len(one) for one in seen], [1] * 4, 'each run changes one file, and a mutation that does not apply is not run')


if __name__ == '__main__':
    unittest.main()
