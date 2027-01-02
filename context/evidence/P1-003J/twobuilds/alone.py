#!/usr/bin/env python3
"""Of the histories of twobuilds_test.go.txt: the removals that this PC sent while what had been at
that path lay here, moved by the history, at a name that did not go out.

usage: alone.py <output of a build> [<output of another build>]

By the state of that name: path.case_conflict and a conflict are item 20 of ADR-037 (BL-301, BL-318);
held is what review round 23 closed. It follows names and not files: where the user put another file
at the old path since, and moved that too, the first one is still counted. Read each "held" by hand.
"""
import collections
import re
import sys

PAIR = re.compile(r'"([^"]*)":"((?:[^"\\]|\\.)*)"')


def load(name):
    text = '\n'.join(l for l in open(name, errors='replace').read().split('\n') if not l.startswith('=== '))
    return {int(m[1]): re.sub(r'"\.aeos[^"]*":"[^"]*" ?', '', m[2]) for m in re.finditer(r'SEED (\d+)\n(.*?)END', text, re.S)}


def events(history):
    head, sent, waits, moves, out = {}, None, [], [], []
    for l in history.split('\n'):
        if l.startswith('peer map'):
            head = dict(PAIR.findall(l))
        elif l.startswith('mv '):
            _, a, b, done = l.split()
            if done == 'true':
                moves.append((a, b))
        elif l.startswith('  published'):
            sent = dict(PAIR.findall(l))
        elif l.startswith('  WAITS'):
            waits = re.findall(r'[^\[\] ]+', l[8:])
        elif l.startswith('  disk') and sent is not None:
            disk, status = (dict(PAIR.findall(x)) for x in l.split('] status map['))
            for p in set(head) - set(sent):
                at = {p}
                for a, b in moves:
                    if a in at:
                        at.add(b)
                for q in at - {p}:
                    if q in disk and q not in sent and disk[q] not in sent.values():
                        out.append((p, q, status.get(q) or ('a conflict or a mark' if q in waits else 'nothing said')))
            head, sent = sent, None
    return out


def main():
    found = [{s: events(h) for s, h in load(f).items()} for f in sys.argv[1:]]
    for e in found:
        states = collections.Counter(state for of in e.values() for *_, state in of)
        print(f'removals alone: {sum(states.values())} in {sum(1 for of in e.values() if of)} histories; {dict(states)}')
        print('  held:', {s: of for s, of in e.items() if any(state == 'held' for *_, state in of)})
    if len(found) == 2:
        print('only in the second:', {s: n for s in found[0] if (n := [x for x in found[1][s] if x[:2] not in [y[:2] for y in found[0][s]]])})


main()
