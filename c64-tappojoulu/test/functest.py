import time
from vh import *
from bal import SC
v = Vice(SC + 'tk.prg', port=6530)
v.go(); time.sleep(2.5)
v.poke('dbg_mode', 1); v.key(' ')
v.go(); time.sleep(0.3); v.wait_frames(10)
ok = {}
# --- tauko
f0 = v.frames(); v.key('p'); v.go(); time.sleep(1.0); f1 = v.frames()
v.shot(SC + 'p_pause.png')
v.key('p'); v.go(); time.sleep(0.5); f2 = v.frames()
ok['pause'] = (f1 - f0 < 5, f2 - f1 > 5)
# --- poiminnat: lääkintä ja kranaatti viereen oikealle
pc = v.peekw('pc')
v.poke('php', 50); g0 = v.peek('gren')[0]
fl = v.peek(0xA000 + pc + 1)[0]; v.poke(0xA000 + pc + 1, fl | 4)
fl = v.peek(0xA000 + pc + 2)[0]; v.poke(0xA000 + pc + 2, fl | 2)
v.poke(0x9800 + pc + 1, 0); v.poke(0x9800 + pc + 2, 0); v.poke(0x9800 + pc + 3, 0)
v.poke('dbg_cmd', 1); v.wait_frames(2)
v.joy(R); v.wait_frames(25); v.joy(0); v.wait_frames(2)
ok['medkit'] = v.peek('php')[0]
ok['grenpick'] = (g0, v.peek('gren')[0])
# --- kranaatti
g1 = v.peek('gren')[0]
v.key('g'); v.wait_frames(5); v.shot(SC + 'p_gren1.png'); v.wait_frames(60); v.shot(SC + 'p_gren2.png')
ok['grenthrow'] = (g1, v.peek('gren')[0])
# --- yö ja raivo
v.key('n'); v.wait_frames(400)
v.poke('rage', 100); v.key('r'); v.wait_frames(3)
ok['rage_t'] = v.peek('rage_t')[0]
v.joy(F); v.wait_frames(200); v.joy(0)
v.shot(SC + 'p_night.png')
# --- kuolema -> ennätys -> otsikko
v.poke('kills', 123, 0); v.poke('php', 0); v.wait_frames(5)
v.go(); time.sleep(4)
v.shot(SC + 'p_dead.png')
v.joy(F); v.go(); time.sleep(0.5); v.joy(0); v.go(); time.sleep(1.0)
v.shot(SC + 'p_title2.png')
ok['hiscore'] = v.peekw('hiscore')
# --- uusi peli käynnistyy
v.joy(F); v.go(); time.sleep(1); v.joy(0); v.go(); time.sleep(0.5)
ok['newgame'] = (v.peek('phase')[0], v.peek('php')[0], v.peekw('kills'), v.peek('night')[0])
print(ok)
v.quit()
