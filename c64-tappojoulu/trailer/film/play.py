"""play.py name port seed night gun1 gun2 level spawn_interval: a day's work and the night after, two players"""
from rig import *
name,port,seed,night,g1,g2,lvl,gap=sys.argv[1],*map(int,sys.argv[2:9])
v=Rig('tkbot.prg',port,name); v.go(); time.sleep(4); v.start((16,16),seed=seed)
v.poke('bot_lvl',lvl); v.poke('dbg_mode',2); v.roll(); L=v.addr
P=[L('pl'),L('pn')]; ph0=0; nights=0
if lvl==1: v.poke('day_t',40,0)
for i in range(560):
    v.take(10)
    ph=v.peek('phase')[0]; nz=v.peek('nz')[0]; v.mark(ph=ph,nz=nz,bt=v.peek('bt')[0],kills=v.peekw('kills'),ex=v.peek('ex_t')[0])
    if ph==1:
        t=v.peekw('day_t')
        if t<30: v.poke('night',night-1)
    if ph==2 and ph0!=2:
        for p,g in zip(P,(g1,g2)): v.poke(p+PL['gun'],g)
        v.poke('to_spawn',120); v.poke('spawn_int',gap); nights=v.n
    if ph==2:
        for p in P: v.poke(p+PL['php'],max(35,v.peek(p+PL['php'])[0]))
    ph0=ph
    if nights and v.n-nights>1900 or ph>=3: break
v.cut(); print(name,v.n,'night at',nights)
