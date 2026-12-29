#!/usr/bin/env python3
"""Compares the histories of twobuilds_test.go.txt on two builds.

usage: compare.py <output of the build before> <output of the build after> [how many to show]

At the first look at which a history differs it asks: did anything wait by then, and does the
difference touch a file whose name, and every directory above it, is no other case of a name
that waits.
"""
import re
import sys

WAITS = re.compile(r'WAITS \[(.+)\]')
PAIR = re.compile(r'"((?:[^"\\]|\\.)*)":"((?:[^"\\]|\\.)*)"')


def load(name):
    text = '\n'.join(l for l in open(name, errors='replace').read().split('\n') if not l.startswith('=== '))
    return {int(m[1]): [re.sub(r'"\.aeos[^"]*":"[^"]*" ?', '', l.strip()) for l in m[2].split('\n')]
            for m in re.finditer(r'SEED (\d+)\n(.*?)END', text, re.S)}


def looks(lines):
    out, now = [], []
    for l in lines:
        now.append(l)
        if l.startswith('disk'):
            out.append(now)
            now = []
    return out


class Look:
    def __init__(self, lines):
        self.sent, self.status, self.waits, self.disk = {}, {}, [], {}
        for l in lines:
            if l.startswith('published'):
                self.sent = dict(PAIR.findall(l))
            m = WAITS.match(l)
            if m:
                self.waits = m[1].split()
            if l.startswith('disk'):
                disk, status = l.split('] status map[')
                self.disk, self.status = dict(PAIR.findall(disk)), dict(PAIR.findall(status))


def main():
    before, after = load(sys.argv[1]), load(sys.argv[2])
    show = int(sys.argv[3]) if len(sys.argv) > 3 else 0
    same = [s for s in before if before[s] == after.get(s)]
    quiet = [s for s in before if not any(WAITS.match(l) for l in before[s] + after.get(s, []))]
    print(f'histories: {len(before)} and {len(after)}; the same in both: {len(same)}')
    print(f'nothing ever waited: {len(quiet)}; of them the same in both: {len(set(quiet) & set(same))}')
    unrelated, asked, other = 0, 0, []
    for s in sorted(set(before) - set(same)):
        a, b = looks(before[s]), looks(after[s])
        i = next(i for i, (x, y) in enumerate(zip(a, b)) if x != y)
        words = {w.lower() for of in (a[:i + 1], b[:i + 1]) for look in of for w in Look(look).waits}

        def related(p):
            parts = p.lower().split('/')
            return any('/'.join(parts[:k]) in words for k in range(1, len(parts) + 1))

        x, y = Look(a[i]), Look(b[i])
        kinds = [(x.status, y.status), (x.disk, y.disk)]
        if bool(x.sent) == bool(y.sent):  # else only one had something to send, and its files say it
            kinds.append((x.sent, y.sent))
        files = {p for m, n in kinds for p in set(m) | set(n) if m.get(p) != n.get(p) and not related(p)}
        if not files:
            continue
        unrelated += 1
        if all(y.status.get(p, '').startswith('file.moved:') for p in files):
            asked += 1
        else:
            other.append((s, i, sorted(files), a[i], b[i]))
    print(f'different: {len(before) - len(same)}; in a file unrelated to what waits: {unrelated}, '
          f'of them only removals that are asked for once: {asked}, other: {len(other)}')
    for s, i, files, x, y in other[:show]:
        print(f'== {s}, look {i + 1}: {files}')
        print('\n'.join('- ' + l for l in x))
        print('\n'.join('+ ' + l for l in y))


main()
