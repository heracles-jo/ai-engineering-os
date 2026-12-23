from pathlib import Path
import json,csv,re,sys
r=Path(__file__).resolve().parents[1]
p=json.loads((r/'policies/POLICY_REGISTRY.yaml').read_text())
assert len(p)==30 and {x['id'] for x in p}=={f'POL-{i:03}' for i in range(1,31)}
trace=list(csv.DictReader((r/'docs/TRACEABILITY.csv').open(encoding='utf-8-sig')))
cases=json.loads((r/'evals/CASES.json').read_text())
assert len(trace)==len(cases)==30
# Acceptance status (ADR-008). A result other than NOT_RUN must name evidence that
# exists in the repository, who verified it and when. PARTIAL must say what is left.
STATUSES=('NOT_RUN','PARTIAL','PASSED','FAILED')
RESULT_FIELDS={'remaining','verified_by','verified_at'}
def check_status(c,t):
 i,s=c['id'],c['status']
 assert s in STATUSES, f'{i}: unknown status {s!r}'
 assert t['Status']==s, f"{i}: TRACEABILITY.csv says {t['Status']!r}, CASES.json says {s!r}"
 if s=='NOT_RUN':
  assert not c['evidence'] and not RESULT_FIELDS&set(c), f'{i}: NOT_RUN must carry no evidence or result fields'
  return
 assert c['evidence'], f'{i}: {s} needs evidence'
 for e in c['evidence']:
  assert not e.startswith('/') and '..' not in e and (r/e).exists(), f'{i}: evidence not found in repository: {e}'
 assert c.get('verified_by') in ('self','independent'), f'{i}: verified_by must be self or independent'
 assert re.fullmatch(r'\d{4}-\d{2}-\d{2}',c.get('verified_at','')), f'{i}: verified_at must be YYYY-MM-DD'
 assert bool(c.get('remaining'))==(s=='PARTIAL'), f"{i}: 'remaining' is required for PARTIAL and only for PARTIAL"
for x,t,c in zip(p,trace,cases):
 assert x['id']==t['Policy']==c['policy_id']
 assert (r/t['Specification']).is_file()
 assert t['Acceptance test ID']==c['id']
 check_status(c,t)
 assert x['id'] in (r/'docs/PROJECT_CONSTITUTION.md').read_text()
for i in range(8): assert (r/f'prompts/phases/P{i}.md').is_file()
for file in ['README.md','AGENTS.md','CLAUDE.md','GEMINI.md','prompts/MASTER_PROMPT.md','docs/PRD.md','docs/architecture/ARCHITECTURE.md']:
 assert (r/file).is_file()
def once(kv,f):
 keys=[k for k,_ in kv]
 assert len(keys)==len(set(keys)),f'{f}: a key appears twice in one object: {sorted(k for k in set(keys) if keys.count(k)>1)}'
 return dict(kv)
# Design-bundle documents only: product trees (web/, node_modules, lockfiles) hold real YAML and third-party JSON.
for d in ('api','configs','context','evals','policies'):
 for f in list((r/d).rglob('*.yaml'))+list((r/d).rglob('*.json')):json.loads(f.read_text(),object_pairs_hook=lambda kv,f=f:once(kv,f))
spec=json.loads((r/'api/openapi/openapi.yaml').read_text())
for v in re.findall(r'#/components/schemas/(\w+)',json.dumps(spec)):
 assert v in spec['components']['schemas']
assert len({v['operationId'] for path in spec['paths'].values() for v in path.values()}) == sum(len(v) for v in spec['paths'].values())
# CI runs on GitHub's standard hosted runners only (ADR-032). The repository is
# public: a job on a machine of the owner would run the code of anybody's pull
# request there, and a larger runner is billed. This reads the workflows as
# text and catches the slip, not every way around it. Each line that says
# runs-on must name one of the two runners below and nothing else. Each line
# that says uses must name an action by a full commit id, with the release
# that the id belongs to after it. The token gets one grant, to read the
# contents, written once for the whole workflow. And five words must not
# appear at all, in a comment either: the reason is beside each. It does not
# see a job that is switched off, a command whose failure is swallowed, a step
# that was taken out, a workflow that another repository holds, or whether the
# commit id is the release the comment names (ADR-032 decision 6).
RUNNERS=('ubuntu-24.04','macos-15')
REFUSED=(('continue-on-error','lets a failed check pass'),
 ('self-hosted','names a machine of the owner, where a pull request of anybody would run'),
 ('pull_request_target','runs with the token of this repository for the pull request of a fork'),
 ('workflow_run','runs with the token of this repository after a run that a fork started'),
 ('secrets','reads a secret, or hands the secrets to another workflow'))
workflows=sorted((r/'.github/workflows').glob('*.y*ml'))
assert workflows, 'no CI workflow'
for f in workflows:
 text=f.read_text()
 runs=re.findall(r'^[ \t]*runs-on:(.*)$',text,re.M)
 assert runs, f'{f.name}: no job'
 assert len(runs)==len(re.findall(r'runs-on',text)), f'{f.name}: runs-on outside a job line'
 for v in runs:
  assert v[:1]==' ' and v[1:] in RUNNERS, f'{f.name}: a job must name one of the standard hosted runners {", ".join(RUNNERS)}, got runs-on:{v}'
 uses=re.findall(r'^[ \t]*(?:- )?uses:(.*)$',text,re.M)
 assert len(uses)==len(re.findall(r'uses:',text)), f'{f.name}: uses: outside a step line'
 for v in uses:
  assert re.fullmatch(r' [A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)+@[0-9a-f]{40} # v[0-9]+\.[0-9]+\.[0-9]+',v), f'{f.name}: an action must be pinned to a full commit id, with its release after it, got uses:{v}'
 assert len(re.findall(r'permissions',text))==1 and '\npermissions:\n  contents: read\n\n' in text, f'{f.name}: the token must get contents: read and nothing else, said once for the whole workflow'
 for word,why in REFUSED:
  assert word not in text, f'{f.name}: {word} {why}'
# Backlog registry (ADR-036). The registry classifies an item; the progress of
# the work is written in the task list only. This reads the two files and
# catches where they disagree: an id used twice, a word that is not one of the
# statuses or priorities, a closed item that names no evidence, a READY item
# with no task, a link to a task that does not exist or that does not link
# back, work that is delivered on one side and open on the other. It does not
# see whether an item is classified rightly.
BACKLOG_STATUSES=('VERIFIED_DONE','PARTIALLY_IMPLEMENTED','READY','SCHEDULED','BLOCKED','NEEDS_APPROVAL','DUPLICATE','SUPERSEDED','ACCEPTED_LIMITATION','REJECTED')
BACKLOG_OPEN=('PARTIALLY_IMPLEMENTED','READY','SCHEDULED','BLOCKED','NEEDS_APPROVAL')
PRIORITIES=('Critical','High','Medium','Low','Enhancement')
tasks={t['id']:t for t in json.loads((r/'context/ACTIVE_TASKS.yaml').read_text())['tasks']}
items=json.loads((r/'context/BACKLOG.yaml').read_text())['items']
ids=[b['id'] for b in items]
assert len(ids)==len(set(ids)), f'BACKLOG.yaml: an id appears twice: {sorted(i for i in set(ids) if ids.count(i)>1)}'
for b in items:
 i,s,t=b['id'],b['status'],b['related_task']
 assert re.fullmatch(r'BL-\d{3}',i), f'BACKLOG.yaml: {i!r} is not BL-NNN'
 assert s in BACKLOG_STATUSES, f'{i}: unknown status {s!r}'
 assert b['priority'] in PRIORITIES or (b['priority'] is None and s not in BACKLOG_OPEN), f"{i}: an open item needs one of the priorities, got {b['priority']!r}"
 assert b['approval_required'] in ('no','merge','decision') and (s!='NEEDS_APPROVAL' or b['approval_required']=='decision'), f"{i}: approval_required is {b['approval_required']!r}"
 assert b['verification_evidence'] or s in BACKLOG_OPEN, f'{i}: {s} names no evidence'
 assert t is not None or s!='READY', f'{i}: READY and no task'
 if t is None: continue
 assert t in tasks, f'{i}: related_task {t!r} is not a task in ACTIVE_TASKS.yaml'
 done=tasks[t]['status']=='DONE'
 if s=='DUPLICATE': continue
 assert i in tasks[t].get('backlog_ids',[]), f'{i}: task {t} does not name it in backlog_ids'
 assert not (done and s in BACKLOG_OPEN), f'{i}: task {t} is DONE and the item is still {s}'
 assert not (s=='VERIFIED_DONE' and not done), f"{i}: VERIFIED_DONE and task {t} is {tasks[t]['status']}"
for t in tasks.values():
 for i in t.get('backlog_ids',[]):
  assert any(b['id']==i and b['related_task']==t['id'] for b in items), f"{t['id']}: backlog_ids names {i}, which does not name this task in related_task"
still_open=sum(b['status'] in BACKLOG_OPEN for b in items)
counts=', '.join(f'{n} {s}' for s in STATUSES if (n:=sum(c['status']==s for c in cases)))
print(f'PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references. Acceptance status: {counts}. Backlog: {len(items)} items, {still_open} open. This validator checks records and runs no product tests.')
