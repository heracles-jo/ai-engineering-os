import subprocess, sys, tempfile, os
def g(*a,text=True):
    return subprocess.run(['git',*a],capture_output=True,text=text,check=True).stdout
def blob(c,p):
    r=subprocess.run(['git','rev-parse','--verify','-q',f'{c}:{p}'],capture_output=True,text=True)
    return r.stdout.strip() if r.returncode==0 else None
def content(c,p):
    b=blob(c,p); return g('cat-file','blob',b,text=False) if b else b''
s=lambda b: b[:10] if b else 'absent'
# chain.py label prbase prhead reviewedtip mainparent maincommit
label,pb,ph,tip,mp,mc=sys.argv[1:7]
files=[f for f in g('diff','--name-only',pb,ph).split('\n') if f]
anc=subprocess.run(['git','merge-base','--is-ancestor',ph,tip]).returncode==0
print(f'## {label}')
print(f'PR change: git diff {pb[:7]} {ph[:7]} ({len(files)} files). PR head is ancestor of the reviewed tip {tip[:7]}: {anc}')
print(f'main commit {mc[:7]} (parent {mp[:7]}). For each file: A = PR head -> reviewed tip, B = reviewed tip -> main commit')
print('B is judged by git merge-file -p <main parent> <PR base> <reviewed tip> compared with the main commit blob')
d=tempfile.mkdtemp(); cnt={}
for f in files:
    h,t,o,c,b=blob(ph,f),blob(tip,f),blob(mp,f),blob(mc,f),blob(pb,f)
    if h==t: A='same'
    else:
        cs=g('log','--format=%h',f'{ph}..{tip}','--',f).split()
        A='changed by '+','.join(cs[:6])+(f' (+{len(cs)-6})' if len(cs)>6 else '')
    if t==c: B='same'
    elif o==b: B='DIFFERS although main parent = PR base for this file'
    else:
        ps=[]
        for n,x in (('o',mp),('b',pb),('t',tip)):
            q=os.path.join(d,n); open(q,'wb').write(content(x,f)); ps.append(q)
        r=subprocess.run(['git','merge-file','-p',*ps],capture_output=True)
        if r.returncode==0 and r.stdout==content(mc,f): B='= 3-way merge with main (main changed the file meanwhile)'
        elif r.returncode>0: B='3-way merge conflicts; main commit is a hand resolution'
        else: B='DIFFERS from the clean 3-way merge'
    key=(A=='same', B)
    cnt[B]=cnt.get(B,0)+1
    print(f'{f} | head {s(h)} tip {s(t)} main {s(c)} | A: {A} | B: {B}')
print('B counts:',cnt)
