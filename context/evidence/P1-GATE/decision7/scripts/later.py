import subprocess,sys
def g(*a): return subprocess.run(['git',*a],capture_output=True,text=True,check=True).stdout
def blob(c,p):
    r=subprocess.run(['git','rev-parse','--verify','-q',f'{c}:{p}'],capture_output=True,text=True)
    return r.stdout.strip() if r.returncode==0 else None
tasks=[l.split() for l in sys.stdin.read().strip().split('\n')]
tip='origin/main'
print('main tip:', g('rev-parse','--short',tip).strip())
print('revert commits on main (git log --first-parent origin/main -i --grep=revert --oneline):')
print('  '+(g('log','--first-parent',tip,'-i','--grep=revert','--format=%h %s').strip() or '(none)'))
for t in tasks:
    name,merges=t[0],t[1:]
    for m in merges:
        files=[f for f in g('diff','--name-only',m+'^',m).split('\n') if f]
        watched=[f for f in files if not (f.startswith('context/') and not f.startswith('context/evidence/'))]
        print(f'\n## {name} merge {m} ({len(files)} files; watched {len(watched)}: context/*.md and ACTIVE_TASKS.yaml left out)')
        # full reverts: file at tip equals the pre-merge blob although the merge changed it
        back=[f for f in watched if blob(tip,f)==blob(m+'^',f)]
        print('  files whose main-tip content is the pre-merge content again:', back if back else 'none')
        # added lines still present
        add=miss=0; missf={}
        for f in watched:
            d=g('diff','-U0',m+'^',m,'--',f)
            lines=[l[1:] for l in d.split('\n') if l.startswith('+') and not l.startswith('+++') and l[1:].strip()]
            if not lines: continue
            b=blob(tip,f)
            cur=set(g('cat-file','blob',b).split('\n')) if b else set()
            ms=[l for l in lines if l not in cur]
            add+=len(lines); miss+=len(ms)
            if ms: missf[f]=(len(ms),len(lines))
        print(f'  added non-empty lines in watched files: {add}; not present verbatim at the main tip: {miss}')
        for f,(a,b) in sorted(missf.items(), key=lambda x:-x[1][0])[:12]:
            print(f'    {f}: {a} of {b}')
        later=g('log','--first-parent','--format=%h %s',f'{m}..{tip}','--',*watched).strip() if watched else ''
        print('  later main commits touching watched files:')
        for l in later.split('\n'):
            if not l: continue
            h=l.split()[0]
            st=g('diff','--shortstat',h+'^',h,'--',*watched).strip()
            print(f'    {l[:110]} | {st}')
