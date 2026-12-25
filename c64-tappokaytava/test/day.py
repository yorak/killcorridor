import time, sys
from vh import *
from bal import SC
v = Vice(SC + 'tk.prg', port=6524)
v.go(); time.sleep(2.5)
v.poke('dbg_mode', 1); v.key(' ')
v.go(); time.sleep(0.3); v.wait_frames(20)
v.shot(SC + 'd0.png')
# kävele ylös, kaiva
v.joy(U); v.wait_frames(12); v.joy(0)
v.key(' '); v.wait_frames(2)            # KAIVA
v.joy(L); v.wait_frames(1); v.joy(0)
v.joy(F); v.wait_frames(40); v.joy(0)  # kaiva vasemmalle
v.shot(SC + 'd1.png')
v.key('1'); v.wait_frames(2)            # rakenna säkki
v.joy(D); v.wait_frames(1); v.joy(0)
v.joy(F); v.wait_frames(3); v.joy(0); v.wait_frames(5)
v.joy(R); v.wait_frames(10); v.joy(0)
v.joy(D|F); v.wait_frames(2); v.joy(0); v.wait_frames(20)
v.shot(SC + 'd2.png')
print('maa', v.peek('maa'), 'kivi', v.peek('kivi'), 'mode', v.peek('mode'))
v.quit()
