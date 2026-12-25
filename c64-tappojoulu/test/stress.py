import time
from vh import *
from bal import SC
v = Vice(SC + 'tk.prg', port=6524)
v.go(); time.sleep(2.5)
v.poke('dbg_mode', 1); v.key(' ')
v.go(); time.sleep(0.3); v.wait_frames(3)
v.poke('night', 7); v.key('n'); v.wait_frames(5)
v.poke('spawn_int', 3)
for i in range(14):
    v.poke('php', 100); v.poke('dbg_over', 0, 0)
    v.poke('dbg_joy', 16 | (8 if i & 2 else 4))
    f0 = v.frames(); c0 = cycles(v)
    v.go(); time.sleep(0.25)
    f1 = v.frames(); c1 = cycles(v)
    print('ph', v.peek('phase')[0], 'nz %2d flow %2d  fps %.1f  overruns %d/%d kills %d' % (v.peek('nz')[0], v.peekw('dbg_flowf'), ((f1 - f0) & 0xffff) / ((c1 - c0) / 985248.0), v.peekw('dbg_over'), (f1 - f0) & 0xffff, v.peekw('kills')))
    if i == 10: v.shot(SC + 'stress4.png')
v.quit()
