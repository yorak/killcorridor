import time
from vh import *
from bal import SC
v = Vice(SC + 'tk.prg', port=6541)
v.go(); time.sleep(2.5)
v.shot(SC + 'x_title.png')
v.poke('dbg_mode', 1); v.key(' ')
v.go(); time.sleep(0.3); v.wait_frames(30)
v.shot(SC + 'x_day.png')
v.poke('night', 3); v.key('n')
for k in range(7):
    v.poke('php', 100); v.wait_frames(100)
v.poke('php', 100); v.poke('dbg_joy', 16 | 8); v.wait_frames(120); v.poke('php', 100); v.poke('dbg_joy', 16 | 4); v.wait_frames(120); v.poke('dbg_joy', 0)
v.poke('php', 100)
v.shot(SC + 'x_night.png')
v.poke('php', 0); v.go(); time.sleep(3)
v.shot(SC + 'x_dead.png')
v.quit()
