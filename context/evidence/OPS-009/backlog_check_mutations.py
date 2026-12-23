"""What the backlog check of scripts/validate_bundle.py refuses (ADR-036, 적용 세부 9).

Each case changes a copy of the repository's files as HEAD has them, runs
scripts/validate_bundle.py there and prints its exit status and the last line
it wrote. The first case changes nothing and must pass. Every other case must
be refused by the check it names: a case that passes, or that fails with
another message, makes this script exit 1.

    python3 context/evidence/OPS-009/backlog_check_mutations.py
"""
import json, pathlib, subprocess, sys, tempfile

ROOT = pathlib.Path(__file__).resolve().parents[3]
REGISTRY = 'context/BACKLOG.yaml'
TASKS = 'context/ACTIVE_TASKS.yaml'


def registry(change):
    """A change to the registry, given its items."""
    def apply(text):
        data = json.loads(text)
        change(data['items'])
        return json.dumps(data, ensure_ascii=False, indent=1)
    return apply


def tasks(change):
    """A change to the task list, given its tasks by id."""
    def apply(text):
        data = json.loads(text)
        change({t['id']: t for t in data['tasks']})
        return json.dumps(data, ensure_ascii=False, indent=1)
    return apply


def first(items, **want):
    """The first item whose fields are as asked. A value of True asks for any value that is set."""
    for item in items:
        if all((item[k] is not None) if v is True else item[k] == v for k, v in want.items()):
            return item
    raise AssertionError(f'the registry no longer has an item with {want}')


def set_field(key, value, **want):
    return registry(lambda items: first(items, **want).__setitem__(key, value))


def again(items):
    items.append(dict(items[0]))


def task_of(items, **want):
    return first(items, related_task=True, **want)['related_task']


def with_items(change):
    """A change to the task list that needs to read the registry: it is given the items of HEAD."""
    items = json.loads(subprocess.run(['git', '-C', str(ROOT), 'show', f'HEAD:{REGISTRY}'], capture_output=True, check=True).stdout)['items']
    return tasks(lambda by_id: change(by_id, items))


# (name, file, change, the words the refusal must contain)
CASES = [
    ('nothing changed', REGISTRY, lambda t: t, None),
    ('an id used twice', REGISTRY, registry(again), 'an id appears twice'),
    ('an id of another shape', REGISTRY, set_field('id', 'BL-1', status='SCHEDULED'), 'is not BL-NNN'),
    ('a status that is not one of the ten', REGISTRY, set_field('status', 'DONE', status='SCHEDULED'), 'unknown status'),
    ('the status of a task used for an item', REGISTRY, set_field('status', 'IN_PROGRESS', status='READY'), 'unknown status'),
    ('an open item without a priority', REGISTRY, set_field('priority', None, status='SCHEDULED'), 'an open item needs one of the priorities'),
    ("a reviewer's severity written as the priority", REGISTRY, set_field('priority', 'medium', status='SCHEDULED'), 'an open item needs one of the priorities'),
    ('an approval that is not one of the three', REGISTRY, set_field('approval_required', 'yes', status='SCHEDULED'), 'approval_required is'),
    ('an item waiting for a decision that says none is needed', REGISTRY, set_field('approval_required', 'no', status='NEEDS_APPROVAL'), 'approval_required is'),
    ('done with no evidence', REGISTRY, set_field('verification_evidence', None, status='VERIFIED_DONE'), 'names no evidence'),
    ('a duplicate that does not say of what', REGISTRY, set_field('verification_evidence', '', status='DUPLICATE'), 'names no evidence'),
    ('superseded with no evidence', REGISTRY, set_field('verification_evidence', None, status='SUPERSEDED'), 'names no evidence'),
    ('an accepted limit that does not say who accepted it', REGISTRY, set_field('verification_evidence', None, status='ACCEPTED_LIMITATION'), 'names no evidence'),
    ('rejected with no decision named', REGISTRY, set_field('verification_evidence', '', status='REJECTED'), 'names no evidence'),
    ('ready and no task', REGISTRY, set_field('related_task', None, status='READY'), 'READY and no task'),
    ('a task that does not exist', REGISTRY, set_field('related_task', 'P9-999', status='READY'), 'is not a task in ACTIVE_TASKS.yaml'),
    ('an item that names a task which does not name it', REGISTRY, set_field('related_task', 'P0-001', status='SCHEDULED', related_task=None), 'does not name it in backlog_ids'),
    ('an item marked done while its task is not', REGISTRY,
     registry(lambda items: first(items, status='READY').update(status='VERIFIED_DONE', verification_evidence='said so')), 'VERIFIED_DONE and task'),
    ('a task marked done while its item is open', TASKS,
     with_items(lambda by_id, items: by_id[task_of(items, status='READY')].__setitem__('status', 'DONE')), 'is DONE and the item is still'),
    ('a task that names an item which names no task', TASKS,
     with_items(lambda by_id, items: by_id['P0-001'].__setitem__('backlog_ids', [first(items, status='SCHEDULED', related_task=None)['id']])),
     'which does not name this task in related_task'),
    ('a task that names an item of another task', TASKS,
     with_items(lambda by_id, items: by_id['P0-001'].__setitem__('backlog_ids', [first(items, status='READY')['id']])),
     'which does not name this task in related_task'),
    ('a task that drops an item it was given', TASKS,
     with_items(lambda by_id, items: by_id[task_of(items, status='READY')].__setitem__('backlog_ids', [])), 'does not name it in backlog_ids'),
    ('an item with a field missing', REGISTRY, registry(lambda items: items[0].pop('related_task')), 'KeyError'),
    ('no registry', REGISTRY, None, 'BACKLOG.yaml'),
]


def main():
    files = subprocess.run(['git', '-C', str(ROOT), 'archive', 'HEAD'], capture_output=True, check=True).stdout
    wrong = 0
    for name, path, change, words in CASES:
        with tempfile.TemporaryDirectory() as tmp:
            subprocess.run(['tar', '-x', '-C', tmp], input=files, check=True)
            target = pathlib.Path(tmp) / path
            if change is None:
                target.unlink()
            else:
                target.write_text(change(target.read_text()))
            done = subprocess.run([sys.executable, '-I', 'scripts/validate_bundle.py'], cwd=tmp, capture_output=True, text=True)
            said = (done.stderr.strip().splitlines() or done.stdout.strip().splitlines() or [''])[-1]
            if words is None:
                ok = done.returncode == 0
            else:
                ok = done.returncode != 0 and words in said
            wrong += not ok
            print(f"{'as expected' if ok else 'NOT AS EXPECTED'} | {name} | exit {done.returncode} | {said[:230].rstrip()}")
    print(f'{len(CASES)} cases, {wrong} not as expected')
    return 1 if wrong else 0


if __name__ == '__main__':
    sys.exit(main())
