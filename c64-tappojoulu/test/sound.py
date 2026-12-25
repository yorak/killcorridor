import time, sys
from vh import *
from bal import SC
W = SC + 'snd_%s.wav' % sys.argv[1]
v = Vice(SC + 'tk.prg', port=6540, warp=False, extra=('-sound', '-sounddev', 'wav', '-soundarg', W))
v.go(); time.sleep(float(sys.argv[2]))
if sys.argv[1] in ('day', 'night'):
    v.poke('dbg_mode', 1); v.key(' '); v.go(); time.sleep(0.3)
    if sys.argv[1] == 'night':
        v.key('n')
    v.go(); time.sleep(float(sys.argv[3]))
v.quit()
