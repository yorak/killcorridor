import time, sys
from vh import *
W = SC + 'snd_%s.wav' % sys.argv[1]
v = Vice(SC + 'tk.prg', port=6540, warp=False, extra=('-sound', '-sounddev', 'wav', '-soundarg', W))
v.go(); time.sleep(float(sys.argv[2]))
if sys.argv[1] in ('day', 'night'):
    v.start()
    if sys.argv[1] == 'night':
        v.poke('day_t', 1, 0)
    v.go(); time.sleep(float(sys.argv[3]))
v.quit()
