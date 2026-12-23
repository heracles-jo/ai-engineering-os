import subprocess, sys, tempfile, os
def g(*a):
    return subprocess.run(['git',*a],capture_output=True,check=True).stdout
def blob(c,p):
    r=subprocess.run(['git','rev-parse','--verify','-q',f'{c}:{p}'],capture_output=True,text=True)
    return r.stdout.strip() if r.returncode==0 else None
def content(c,p):
    b=blob(c,p); return g('cat-file','blob',b) if b else b''
# usage: m3.py label base tip mainparent maincommit [prhead] -- files...
label,base,tip,mp,mc=sys.argv[1:6]
files=sys.argv[sys.argv.index('--')+1:]
print(f'## {label}: three-way merge of (main parent {mp[:7]}, branch base {base[:7]}, branch tip {tip[:7]}) compared with main commit {mc[:7]}')
d=tempfile.mkdtemp()
cnt={}
for f in files:
    bm,bb,bt,bc=blob(mp,f),blob(base,f),blob(tip,f),blob(mc,f)
    if bt==bc: r='TIP_EQUALS_MAIN'
    elif bt is None and bc is None: r='TIP_EQUALS_MAIN'
    else:
        if bm==bb: r='MAIN_PARENT_UNCHANGED_AND_DIFFERS'  # main did not touch it, yet commit differs from tip
        else:
            ps=[]
            for n,c in (('o',mp),('b',base),('t',tip)):
                q=os.path.join(d,n); open(q,'wb').write(content(c,f)); ps.append(q)
            res=subprocess.run(['git','merge-file','-p',*ps],capture_output=True)
            if res.returncode==0 and res.stdout==content(mc,f): r='MERGE_OF_TIP_AND_MAIN_EQUALS_MAIN'
            elif res.returncode>0: r='MERGE_CONFLICTS_HAND_RESOLVED'
            else: r='MERGE_DIFFERS_FROM_MAIN'
    cnt[r]=cnt.get(r,0)+1
    print(f'{r} | {f}')
print('counts:',cnt)
