import time
from vh import *
from bal import SC
W = SC + 'demo.wav'
v = Vice(SC + 'tk.prg', port=6544, warp=False, extra=('-sound', '-sounddev', 'wav', '-soundarg', W))
v.go(); time.sleep(12)
v.poke('dbg_mode', 1); v.key(' '); v.go(); time.sleep(14)
v.poke('night', 2); v.key('n'); v.go()
t0 = time.time()
while time.time() - t0 < 22:
    v.poke('php', 100)
    v.poke('dbg_joy', 16 | (8 if int(time.time() - t0) % 4 < 2 else 4)); v.go(); time.sleep(1)
v.quit()
