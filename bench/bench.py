"""Measures a persona binary on a synthetic tree of 1000 notes and 20 projects.

  python3 bench/bench.py <binary> seed <new.db>   writes the tree
  python3 bench/bench.py <binary> run <copy.db>   prints times, CPU and memory

Compare binaries on copies of one seed. The server listens on localhost only.
"""
import subprocess,sys,os,time,json,http.client,shutil,random,statistics,base64
binary,mode,db=sys.argv[1:4]   # mode seed|run
port=18090+random.randint(0,800)
env=dict(os.environ,PERSONA_DB=db,PERSONA_VAULT_KEY=base64.b64encode(b'\0'*32).decode(),PERSONA_LISTEN=f'127.0.0.1:{port}',PERSONA_BASE_URL=f'http://localhost:{port}')
def admin(*a,inp=None): return subprocess.run([binary,'admin',*a],env=env,input=inp,capture_output=True,text=True)
if mode=='seed':
    admin('set-user','u',inp='correct horse battery')
t0=time.time()
tok=admin('token','create','bench%d'%random.randint(0,9999)).stdout.strip(); assert tok
p=subprocess.Popen([binary,'serve'],env=env,stderr=subprocess.DEVNULL)
t0=time.time()
while True:
    try:
        c=http.client.HTTPConnection('127.0.0.1',port); c.request('GET','/health'); c.getresponse().read(); break
    except OSError: time.sleep(.002)
start=time.time()-t0
H={'Authorization':'Bearer '+tok,'Content-Type':'application/json'}
def rss():
    return {l.split(':')[0]:int(l.split()[1]) for l in open(f'/proc/{p.pid}/status') if l.startswith(('VmRSS','VmHWM','RssAnon'))}
def cpu(): f=open(f'/proc/{p.pid}/stat').read().split(); return (int(f[13])+int(f[14]))*10
def wrote(): return next(int(l.split()[1]) for l in open(f'/proc/{p.pid}/io') if l.startswith('wchar'))
def call(name,args):
    c.request('POST','/mcp',json.dumps({'jsonrpc':'2.0','id':1,'method':'tools/call','params':{'name':name,'arguments':args}}),H)
    r=json.loads(c.getresponse().read()); t=r['result']['content'][0]['text']
    assert not r['result']['isError'],t
    return t
try:
  if mode=='seed':
    random.seed(1); words=[''.join(random.choice('abcdefghijklmnoprstuv') for _ in range(random.randint(3,9))) for _ in range(4000)]
    for i in range(1000):
        txt='# Note %d\n\n'%i+'\n'.join(' '.join(random.choice(words) for _ in range(12)) for _ in range(random.randint(10,80)))
        if i==500: txt+='\nneedlehaystack here\n'
        call('write',{'path':f'/area{i%10}/topic{i%50}/note{i}.md','content':txt})
    for i in range(20):
        call('run',{'command':f"project create /area{i%10}/proj{i} 'Project {i}'"})
        for k in range(8): call('run',{'command':f"project task add /area{i%10}/proj{i} 'Task {k}'"})
    for i in range(10): call('run',{'command':f"vault set k{i} -d 'key {i}' 'secret-value-{i}-abcdef'"})
  else:
    out={'start_ms':round(start*1000,1),'idle_rss_kb':rss()['VmRSS']}
    ops={'ls /':('read',{'command':'ls /'}),'cat':('read',{'command':'cat /area0/topic0/note500.md'}),
     'grep literal':('read',{'command':'grep -r needlehaystack /'}),'grep regex':('read',{'command':"grep -rE 'needle[a-z]+stack' /"}),
     'grep -i':('read',{'command':'grep -ri needlehaystack /'}),'grep common':('read',{'command':'grep -rl abc /'}),'tree':('read',{'command':'tree -L 2 /'}),'find':('read',{'command':"find / -name 'note5*'"})}
    for n,(t,a) in ops.items():
        k=20 if n=='grep regex' else 200
        w=wrote(); cp=cpu(); ts=[]
        for _ in range(k):
            s=time.perf_counter(); r=call(t,a); ts.append(time.perf_counter()-s)
        out[n]={'ms':round(statistics.median(ts)*1000,2),'cpu_ms':round((cpu()-cp)/k,2),'written_b':(wrote()-w)//k}
    ts=[];w=wrote();cp=cpu()
    for i in range(100):
        s=time.perf_counter(); call('edit',{'path':'/area0/topic0/note500.md','old':'# Note 500'+'x'*i,'new':'# Note 500'+'x'*(i+1)}); ts.append(time.perf_counter()-s)
    out['edit']={'ms':round(statistics.median(ts)*1000,2),'cpu_ms':round((cpu()-cp)/100,2),'written_b':(wrote()-w)//100}
    out['after_kb']=rss(); time.sleep(3)
    cp=cpu(); time.sleep(5); out['idle_cpu_ms_5s']=cpu()-cp
    print(json.dumps(out,indent=0))
finally:
  p.terminate(); p.wait()
