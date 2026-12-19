from pathlib import Path
import json,csv,re,sys
r=Path(__file__).resolve().parents[1]
p=json.loads((r/'policies/POLICY_REGISTRY.yaml').read_text())
assert len(p)==30 and {x['id'] for x in p}=={f'POL-{i:03}' for i in range(1,31)}
trace=list(csv.DictReader((r/'docs/TRACEABILITY.csv').open(encoding='utf-8-sig')))
cases=json.loads((r/'evals/CASES.json').read_text())
assert len(trace)==len(cases)==30
for x,t,c in zip(p,trace,cases):
 assert x['id']==t['Policy']==c['policy_id']
 assert (r/t['Specification']).is_file()
 assert t['Acceptance test ID']==c['id'] and c['status']=='NOT_RUN'
 assert x['id'] in (r/'docs/PROJECT_CONSTITUTION.md').read_text()
for i in range(8): assert (r/f'prompts/phases/P{i}.md').is_file()
for file in ['README.md','AGENTS.md','CLAUDE.md','GEMINI.md','prompts/MASTER_PROMPT.md','docs/PRD.md','docs/architecture/ARCHITECTURE.md']:
 assert (r/file).is_file()
# Design-bundle documents only: product trees (web/, node_modules, lockfiles) hold real YAML and third-party JSON.
for d in ('api','configs','context','evals','policies'):
 for f in list((r/d).rglob('*.yaml'))+list((r/d).rglob('*.json')):json.loads(f.read_text())
spec=json.loads((r/'api/openapi/openapi.yaml').read_text())
for v in re.findall(r'#/components/schemas/(\w+)',json.dumps(spec)):
 assert v in spec['components']['schemas']
assert len({v['operationId'] for path in spec['paths'].values() for v in path.values()}) == sum(len(v) for v in spec['paths'].values())
print('PASS: 30 policies / 30 trace rows / 30 acceptance cases, all specs present; 8 phases; structured document parse and API references. No product runtime tests executed.')
