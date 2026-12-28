"""wild.py name port seed night gun1 gun2 spawn_interval frames lit_trees: night only, two players who never stand still"""
from rig import *
import random
name,port,seed,night,g1,g2,gap,N=sys.argv[1],*map(int,sys.argv[2:9]); random.seed(seed)
v=Rig('tkbot.prg',port,name); v.go(); time.sleep(4); v.start((16,16),seed=seed); v.poke('day_t',60,0); L=v.addr
P=[L('pl'),L('p2')]
v.roll(); v.take(40,shoot=False)
M=v.peek(MAP,920); trees=[i for i in range(920) if M[i]==17]; random.shuffle(trees)
for c in trees[:int(sys.argv[9])]: v.poke(MAP+c,19)
v.poke('dbg_cmd',1)
v.poke('night',night-1); v.take(40,shoot=False)
for p,g in zip(P,(g1,g2)): v.poke(p+PL['gun'],g)
v.poke('to_spawn',200); v.poke('spawn_int',gap)
D=[(1,0,8),(1,1,10),(0,1,2),(-1,1,6),(-1,0,4),(-1,-1,5),(0,-1,1),(1,-1,9)]
goal=[(30,6),(8,16)]
zx,zy=L('zx'),L('zy')
for i in range(N//4):
    v.take(4); n=v.peek('nz')[0]; lst=v.peek('zlist',max(1,n))[:n]; X=v.peek(zx,48); Y=v.peek(zy,48)
    joy=[0,0]
    for k,p in enumerate(P):
        s=v.peek(p,32); px,py=(s[0]|s[1]<<8)>>3,(s[2]|s[3]<<8)>>3; face=s[PL['pdir']]; hot=s[PL['overheat']]
        if s[PL['php']]<35: v.poke(p+PL['php'],60)
        z=sorted((max(abs(X[j]-px),abs(Y[j]-py)),X[j]-px,Y[j]-py) for j in lst)
        gx,gy=goal[k]
        if abs(gx-px)+abs(gy-py)<4 or random.random()<.02: goal[k]=gx,gy=random.randint(6,34),random.randint(4,19)
        run=(gx>px+1)*8|(gx<px-1)*4|(gy>py+1)*2|(gy<py-1)*1
        aim=None
        for d,dx,dy in z:
            if d<11 and (dx==0 or dy==0 or abs(abs(dx)-abs(dy))<=1):
                aim=[q for q,(a,b,_) in enumerate(D) if a==(dx>0)-(dx<0)and b==(dy>0)-(dy<0)]
                if aim: aim=aim[0]; break
                aim=None
        if z and z[0][0]<=2:  # away from what bites
            d,dx,dy=z[0]; run=(dx<0)*8|(dx>0)*4|(dy<0)*2|(dy>0)*1 or 8
        if hot or aim is None: joy[k]=run
        elif face!=aim: joy[k]=D[aim][2]
        else: joy[k]=16|run
    v.joy(*joy); v.mark(nz=n,bt=v.peek('bt')[0],kills=v.peekw('kills'),ph=2)
    if n<18: v.poke('spawn_t',1)
v.poke('dbg_joy',0,0); v.cut(); print(name,v.n)
