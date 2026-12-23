import subprocess,sys
def g(*a): return subprocess.run(['git',*a],capture_output=True,text=True,check=True).stdout
base,tip,mc=sys.argv[1:4]; files=sys.argv[5:]
for f in files:
    d=g('diff','-U0',base,tip,'--',f)
    add=[l[1:] for l in d.split('\n') if l.startswith('+') and not l.startswith('+++') and l[1:].strip()]
    try: m=set(g('show',f'{mc}:{f}').split('\n'))
    except subprocess.CalledProcessError: m=set()
    miss=[l for l in add if l not in m]
    print(f'{f}: added non-empty lines {len(add)}, present verbatim in {mc[:7]}: {len(add)-len(miss)}, missing: {len(miss)}')
    for l in miss[:8]: print('   missing:', l[:160])
