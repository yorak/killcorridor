"""The game's own music from the emulated SID: songs.py title|day|night FRAMES PORT. At night bar 24 is played in bullet time."""
from rig import *
song,n,port=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]); BAR=36
v=Rig('tk.prg',port,'song_'+song); v.go(); time.sleep(4)
if song!='title': v.start((16,0),seed=1)
if song=='night':
    v.poke('night',4); v.roll(); v.poke('day_t',3,0)
    while v.peek('phase')[0]!=2: v.take(1,shoot=False)
else: v.roll()
f0=v.n; v.mark(start=1)
v.poke('to_spawn',0)
while v.n-f0<n:
    k=v.n-f0
    if song=='night':
        v.poke('to_spawn',1); v.poke('spawn_t',200)
        if k==24*BAR: v.poke('music_speed',6)
        if k==26*BAR: v.poke('music_speed',3)
    if song=='day' and k%200==0: v.poke('day_t',0x40,8)
    v.take(12,shoot=song=='title' and k<400)
v.cut(); print(song,v.n,f0)
