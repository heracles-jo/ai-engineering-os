#!/usr/bin/env python3
"""Tests of scripts/pr-audit.py against real git repositories made in a temporary directory."""
import importlib.util
import os
import pathlib
import subprocess
import tempfile
import unittest

HERE = pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('pr_audit', HERE / 'pr-audit.py')
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)

ENV = dict(os.environ, GIT_AUTHOR_NAME='t', GIT_AUTHOR_EMAIL='t@example.invalid', GIT_COMMITTER_NAME='t',
           GIT_COMMITTER_EMAIL='t@example.invalid', GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_SYSTEM=os.devnull)


class Case(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        root = pathlib.Path(self.tmp.name)
        self.work = root / 'work'
        subprocess.run(['git', 'init', '-q', '--bare', '-b', 'main', str(root / 'origin.git')], check=True, env=ENV)
        subprocess.run(['git', 'clone', '-q', str(root / 'origin.git'), str(self.work)], check=True, env=ENV, capture_output=True)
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
        self.g('push', '-q', 'origin', 'main')
        return self.g('rev-parse', 'HEAD')

    def pr(self, number, head, head_sha, merge=None, state='closed', base='main', base_sha=None):
        self.prs.append({'number': number, 'state': state, 'draft': False, 'merged_at': 'x' if merge else None,
                         'merge': merge, 'head': head, 'head_sha': head_sha, 'base': base,
                         'base_sha': base_sha or self.g('rev-parse', 'origin/main')})

    def run_audit(self, acks=None):
        self.lines = []
        return audit.main(self.prs, acks or {}, self.lines.append)

    def line(self, start):
        return next(l for l in self.lines if l.startswith(start))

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

    def test_merge_commit_of_another_change(self):
        self.branch('f3', 'main', 'b.txt', 'two\n')
        other = self.branch('f4', 'main', 'd.txt', 'unmerged\n')
        self.pr(3, 'f4', other, self.squash('f3'))
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#3 '))

    def test_whitespace_is_part_of_the_change(self):
        head = self.branch('w1', 'main', 'b.txt', 'a b\n')
        self.commit('c.txt', 'elsewhere\n')
        merge = self.commit('b.txt', 'ab\n')
        self.g('push', '-q', 'origin', 'main')
        self.pr(4, 'w1', head, merge)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#4 '))

    def test_head_commit_missing(self):
        self.branch('f5', 'main', 'b.txt', 'two\n')
        self.pr(5, 'f5', '0' * 40, self.squash('f5'))
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('NOT_VERIFIED', self.line('#5 '))

    def test_merge_commit_not_in_main(self):
        head = self.branch('f6', 'main', 'b.txt', 'two\n')
        self.pr(6, 'f6', head, head)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('not an ancestor', self.line('#6 '))

    def test_a_failing_git_command_concludes_nothing(self):
        head = self.branch('f7', 'main', 'b.txt', 'two\n')
        self.commit('c.txt', 'elsewhere\n')
        self.pr(7, 'f7', head, self.squash('f7'))
        real = audit.run

        def broken(*cmd, ok=(0,)):
            if cmd[:2] == ('git', 'diff'):
                raise audit.Failed('git diff exited 128')
            return real(*cmd, ok=ok)
        audit.run = broken
        try:
            self.assertEqual(self.run_audit(), 2)
        finally:
            audit.run = real
        self.assertFalse([l for l in self.lines if 'MERGED_INTO_MAIN' in l])

    def test_run_refuses_a_non_zero_exit(self):
        with self.assertRaises(audit.Failed):
            audit.run('git', 'diff', 'no-such-ref', 'HEAD')

    def test_closed_unmerged_is_measured_from_its_own_base_and_must_be_recorded(self):
        below = self.branch('s1', 'main', 'b.txt', 'two\n')
        above = self.branch('s2', 's1', 'e.txt', 'stacked\n')
        self.pr(8, 's1', below, self.squash('s1'))
        self.pr(9, 's2', above, base='s1', base_sha=below)
        self.assertEqual(self.run_audit(), 1)
        self.assertIn('CLOSED_UNRESOLVED (1 of its 1 changed files', self.line('#9 '))
        self.assertEqual(self.run_audit({'9': {'replaced_by': 8}}), 0)
        self.assertIn('CLOSED_REPLACED by #8', self.line('#9 '))
        self.assertEqual(self.run_audit({'9': {'replaced_by': 77}}), 1)
        self.assertEqual(self.run_audit({'9': {'abandoned': True}}), 0)

    def test_unpushed_commit_on_a_branch_that_tracks_main(self):
        self.g('checkout', '-q', '-b', 'local-only', '--track', 'origin/main')
        self.commit('f.txt', 'not pushed\n')
        self.g('checkout', '-q', 'main')
        self.assertEqual(self.run_audit(), 0)
        self.assertIn('  local-only ', '\n'.join(self.lines))

    def test_branch_of_a_merged_pull_request_is_not_reported_as_unpushed(self):
        head = self.branch('f8', 'main', 'b.txt', 'two\n')
        self.pr(10, 'f8', head, self.squash('f8'))
        self.g('push', '-q', 'origin', '--delete', 'f8')
        self.g('fetch', '-q', '--prune', 'origin')
        self.assertEqual(self.run_audit(), 0)
        self.assertNotIn('  f8 ', '\n'.join(self.lines))

    def test_remote_branch_ahead_of_its_pull_request_and_one_without(self):
        head = self.branch('f9', 'main', 'b.txt', 'two\n')
        self.pr(11, 'f9', head, self.squash('f9'))
        self.g('checkout', '-q', 'f9')
        self.commit('g.txt', 'after the merge\n')
        self.g('push', '-q', 'origin', 'f9')
        self.g('checkout', '-q', 'main')
        self.branch('orphan', 'main', 'h.txt', 'no pull request\n')
        self.assertEqual(self.run_audit(), 0)
        text = '\n'.join(self.lines)
        self.assertIn('is not the head of its pull request', text)
        self.assertIn('  orphan ', text)

    def test_no_local_branch(self):
        self.g('checkout', '-q', '--detach')
        self.g('branch', '-D', 'main')
        self.assertEqual(self.run_audit(), 0)

    def test_uncommitted_work_and_reverts_are_listed(self):
        head = self.branch('f10', 'main', 'b.txt', 'two\n')
        self.pr(12, 'f10', head, self.squash('f10'))
        self.g('revert', '--no-edit', 'HEAD')
        self.g('push', '-q', 'origin', 'main')
        pathlib.Path('dirty.txt').write_text('x')
        self.assertEqual(self.run_audit(), 0)
        text = '\n'.join(self.lines)
        self.assertIn('(1 paths)', text)
        self.assertIn('Revert "f10 (squash)"', text)


if __name__ == '__main__':
    unittest.main()
