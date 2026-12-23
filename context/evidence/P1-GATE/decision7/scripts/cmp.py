import subprocess, sys
def g(*a, inp=None):
    return subprocess.run(['git',*a],capture_output=True,text=True,input=inp,check=True).stdout
def pid(a,b,paths=None):
    d=g('diff','--no-color','--full-index',a,b,*(['--']+paths if paths else []))
    out=g('patch-id','--stable',inp=d).split()
    return (out[0][:12] if out else '(empty)')
def blob(c,p):
    r=subprocess.run(['git','rev-parse','--verify','-q',f'{c}:{p}'],capture_output=True,text=True)
    return r.stdout.strip()[:10] if r.returncode==0 else 'absent'
label, base, head, mc = sys.argv[1:5]
mb=g('merge-base',base,head).strip()
mcp=g('rev-parse',mc+'^').strip()
files=g('diff','--name-only',mb,head).split('\n'); files=[f for f in files if f]
mfiles=[f for f in g('diff','--name-only',mcp,mc).split('\n') if f]
print(f'## {label}')
print(f'PR diff: git diff {mb[:7]} {head[:7]}  (merge-base of base {base[:7]} and head)  files={len(files)}')
print(f'main commit: {mc[:7]} parent {mcp[:7]}  files={len(mfiles)}')
print(f'patch-id --stable  PR: {pid(mb,head)}   main commit: {pid(mcp,mc)}')
print(f'patch-id over PR files only  main commit: {pid(mcp,mc,files)}')
same=diff=0; rows=[]
for f in files:
    h=blob(head,f); m=blob(mc,f); o=blob('origin/main',f); pre=blob(mb,f); mp=blob(mcp,f)
    st='SAME' if h==m else 'DIFF'
    if st=='SAME': same+=1
    else: diff+=1
    rows.append((st,f,pre,h,mp,m,o))
print(f'files of the PR whose head blob equals the main commit blob: {same}; differ: {diff}')
only=[f for f in mfiles if f not in files]
print(f'files the main commit changed that the PR did not: {len(only)}')
for f in only: print('  extra', f)
print('status | path | PR base blob | PR head blob | main parent blob | main commit blob | origin/main blob')
for r in rows:
    if r[0]=='DIFF' or '-v' in sys.argv: print(' | '.join(r))
