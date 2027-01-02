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
# text, not as YAML, so it accepts one way of writing each thing it guards and
# refuses every other, a correct one too (ADR-032 decision 6 has the list):
# - five words must not appear at all, in any case, in a comment either: the
#   reason is beside each;
# - the lines at the left edge are the keys in TOP, and jobs: is the last;
# - a job is its id, then name:, then runs-on:, one line each. The name says
#   the platform and the runner must be the one for it, so the macOS job
#   cannot be moved to Linux. The names in NAMED must exist. runs-on is
#   written nowhere else;
# - uses is written in the line of a step alone, with an action of another
#   repository by a full commit id and the release of that id after it;
# - the token gets one grant, to read the contents, written once for the whole
#   workflow, and nothing may continue that block: the next line that is not
#   empty is the next key of the workflow, not a comment (an indented line
#   after a comment at the left edge would still belong to the block). Above
#   jobs: no quoted value runs on to the next line: the lines of such a value
#   would look like keys to this check and be text to YAML.
# It does not see a job or a step that is switched off, a command whose
# failure is swallowed, a step that was taken out, a key that is spelled with
# an escape, or whether the commit id is the release the comment names.
RUNNERS={'linux amd64 (':'ubuntu-24.04','macos arm64 (':'macos-15'}
NAMED=('linux amd64 (go, web, docs)','macos arm64 (go)','macos arm64 (configsync)','macos arm64 (configsync, reviews)','macos arm64 (configsync, walks)')
TOP=('name','on','permissions','concurrency','defaults','env','jobs')
PIN=r' [A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)*@[0-9a-f]{40} # v[0-9]+\.[0-9]+\.[0-9]+'
REFUSED=(('continue-on-error','lets a failed check pass'),
 ('self-hosted','names a machine of the owner, where a pull request of anybody would run'),
 ('pull_request_target','runs with the token of this repository for the pull request of a fork'),
 ('workflow_run','runs with the token of this repository after a run that a fork started'),
 ('secrets','reads a secret, or hands the secrets to another workflow'))
workflows=sorted((r/'.github/workflows').glob('*.y*ml'))
assert workflows, 'no CI workflow'
named=set()
for f in workflows:
 text=f.read_text()
 low=text.lower()
 assert '\t' not in text and '\r' not in text, f'{f.name}: a tab or a carriage return'
 for word,why in REFUSED:
  assert word not in low, f'{f.name}: {word} {why}'
 for line in text.split('\n'):
  assert line[:1] in ('',' ','#') or re.match(r'[a-z]+:',line) and line.split(':')[0] in TOP, f'{f.name}: a line at the left edge that is not one of the keys {", ".join(TOP)}: {line[:40]}'
 assert text.count('\njobs:\n')==1 and not re.search(r'^[^ #\n]',text.split('\njobs:\n')[1],re.M), f'{f.name}: jobs: must be written once, on its own line, as the last key'
 for line in text.split('\njobs:\n')[0].split('\n'):
  assert line.lstrip()[:1]=='#' or line.count('"')%2==0 and line.count("'")%2==0 and '\\' not in line, f'{f.name}: above jobs: a quoted value must end on its own line, without a backslash (a value that runs on could hold lines this check reads as keys): {line[:40]}'
 lines=text.split('\njobs:\n')[1].split('\n')
 jobs=[i for i,line in enumerate(lines) if re.match(r'  [^ #]',line)]
 assert jobs, f'{f.name}: no job'
 assert low.count('runs-on')==len(jobs), f'{f.name}: runs-on must be written once in each job and nowhere else, in a comment either'
 for i in jobs:
  assert re.fullmatch(r'  [a-z][a-z0-9_-]*:',lines[i]) and re.fullmatch(r'    name: \S.*',lines[i+1]) and re.fullmatch(r'    runs-on:.*',lines[i+2]) and re.match(r'    ([a-z-]+:|# )',lines[i+3]), f'{f.name}: a job must begin with its id, name: and runs-on:, one line each, and a key of the job or a comment after them: {lines[i][:40]}'
  name,v=lines[i+1][10:],lines[i+2][12:]
  want=[runner for prefix,runner in RUNNERS.items() if name.startswith(prefix)]
  assert want, f'{f.name}: the name of a job must begin with one of {", ".join(RUNNERS)}, got {name}'
  assert v==' '+want[0], f'{f.name}: a job must name one of the standard hosted runners, {want[0]} for this one ({name}), got runs-on:{v}'
  named.add(name)
 uses=[line for line in low.split('\n') if 'uses' in line]
 assert low.count('uses')==len(uses), f'{f.name}: uses written twice in one line'
 for line in [line for line in text.split('\n') if 'uses' in line.lower()]:
  assert re.fullmatch(r'      (- |  )uses:'+PIN,line), f'{f.name}: uses may be written in the line of a step alone, and an action must be pinned to a full commit id, with its release after it, got {line.strip()[:90]}'
 assert low.count('permissions')==1 and re.search(r'\npermissions:\n  contents: read\n\n[a-z]+:',text), f'{f.name}: the token must get contents: read and nothing else, said once for the whole workflow, with an empty line and the next key of the workflow after it'
assert all(n in named for n in NAMED), f'the jobs {", ".join(NAMED)} must exist under these names: the names are what a required check is tied to'
counts=', '.join(f'{n} {s}' for s in STATUSES if (n:=sum(c['status']==s for c in cases)))
print(f'PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references. Acceptance status: {counts}. This validator checks records and runs no product tests.')
