"""Ihmismäiset porukat (bot_lvl 6): arpoo jokaiselle luonteen, pelaa pelejä rinnakkain ja mittaa, onko niissä jännitystä.
käyttö: human.py <1-4> <pelejä> [mix|sharp|casual|slow] [rinnakkain]    DIF toimii kuten bal.py:ssä"""
import sys, os, json, time, random
from collections import defaultdict
from multiprocessing.pool import ThreadPool
from vh import *
W=lambda m,a:m[a-0x400]|m[a-0x3ff]<<8
# reaktioaika (2 ruudun vuoroja), virhe / 256, herpaantuminen / 512
KIND = dict(sharp=((5,7),(6,16),(0,1)),casual=((8,11),(24,48),(2,4)),slow=((11,14),(48,72),(4,6)))
def run(np,mix,seed,port,limit,secs):
    R=random.Random(seed*100+np); ks=[mix]*np if mix in KIND else [R.choice(['sharp','casual','casual','slow']) for _ in range(np)]
    P=[[R.randint(*KIND[k][i]) for i in range(3)]+[R.randint(0,1)] for k in ks]
    v=Vice(SC + 'tkbot.prg',port=port); v.go(); time.sleep(2.5)
    v.start([16]*np+[0]*(4-np),seed); A=v.addr
    for i,n in enumerate(('h_del','h_err','h_laps','h_greedy')): v.poke(n,*[p[i] for p in P])
    if os.environ.get('DIF'): v.poke(A('dif')+9*(np-1),*[int(x) for x in os.environ['DIF'].split(',')])
    v.poke('bot_lvl',6); v.poke('dbg_mode',2)
    T=[];t0=time.time();fr=0;lf=None;end='time';lk=-1;still=0
    while time.time()-t0<secs:
        v.go(); time.sleep(0.22)
        m=v.peek(0x400,0x400); ph=v.peek('phase')[0]; php0=v.pl(0,'php'); g=lambda a,k:m[A(a)-0x400:A(a)-0x400+k]
        f=W(m,A('dbg_frames')); fr+=((f-lf)&0xffff) if lf is not None else 0; lf=f
        pn=g('pn',99); hp=[php0]+[pn[33*i+PL['php']] for i in range(np-1)]
        T.append((fr,ph,g('night',1)[0],W(m,A('kills')),g('nz',1)[0],hp,g('pal',4)[:np],g('bt',1)[0]))
        k=T[-1][3]; still=still+1 if ph==2 and k==lk else 0; lk=k
        if ph>=3: end='dead'; break
        if T[-1][2]>limit: end='limit'; break
        if still>200: end='jam'; break
    r=dict(np=np,kinds=ks,P=P,seed=seed,end=end,night=T[-1][2],T=T,wall=round(time.time()-t0),kill=[v.peekw(A('bot_kill')+2*i) for i in range(5)],bt=v.peek('dbg_bt',5),oops=[v.peekw(A('h_oops')+2*i) for i in range(3)],
      put=[v.peek(A('bot_put')+5*p,5)[1:] for p in range(np)],gun=[v.pl(p,'gun') for p in range(np)])
    v.quit(); return r


def av(x): return sum(x) / max(1, len(x))


def report(rs):
    np = rs[0]['np']
    S=defaultdict(list); hurt=defaultdict(list)
    for r in rs:
        T=r['T']; mins=T[-1][0]/3000; close=saves=clutch=0; dead=0; longest=0; run=[0]*np; share=r['kill'][:np]
        N=defaultdict(list)
        for a,b in zip(T,T[1:]):
            dt=b[0]-a[0]
            for p in range(np):
                if not b[6][p]: dead+=dt; run[p]+=dt; longest=max(longest,run[p])
                else: run[p]=0
        for t in T: 
            if t[1]>=2: N[t[2]].append(t)
        for n,ts in N.items():
            won=any(t[1]==1 and t[2]==n for t in T) and any(x[2]>n or (x[1]==1 and x[0]>ts[-1][0]) for x in T)
            lost=0
            for p in range(np):
                lo=min(t[5][p] if t[6][p] else 0 for t in ts); 
                if won and 0<lo<=30: close+=1
            fell=[any(not t[6][p] for t in ts) for p in range(np)]
            if won and any(fell): saves+=1
            if won and np>1 and min(sum(t[6]) for t in ts)==1: clutch+=1
            drop=sum(max(0,a[5][p]-b[5][p]) for a,b in zip(ts,ts[1:]) for p in range(np))/np
            hurt[n].append((drop,sum(fell),(ts[-1][0]-ts[0][0])/50,max(t[4] for t in ts)))
        for k,x in dict(night=r['night'],min=mins,close=close,saves=saves,clutch=clutch,deadpct=100*dead/(T[-1][0]*np),longest=longest/50,slowmo=sum(r['bt'][:4])/mins,duo=r['bt'][4],traps=100*r['kill'][4]/max(1,T[-1][3]),lead=max(share)/max(1,min(share)),oops=sum(r['oops'])).items(): S[k].append(x)
    print('== %dp games %d nights %s min %s ends %s'%(np,len(rs),sorted(S['night']),[round(x,1) for x in sorted(S['min'])],[r['end'] for r in rs if r['end']!='dead']))
    print('  ',' '.join('%s %.1f'%(k,av(x)) for k,x in S.items() if k not in('night','min')))
    print('   night: hp lost each / fell / s / max on field:',' | '.join('%d: %d/%.1f/%d/%d'%((n,)+tuple(av([q[i] for q in h]) for i in range(4))) for n,h in sorted(hurt.items())))


if __name__ == '__main__':
    np, n = int(sys.argv[1]), int(sys.argv[2])
    mix = sys.argv[3] if len(sys.argv) > 3 else 'mix'
    with ThreadPool(int(sys.argv[4]) if len(sys.argv) > 4 else 4) as p:
        report(p.map(lambda s: run(np, mix, s, 7600 + s, 11, 230), range(1, n + 1), chunksize=1))
