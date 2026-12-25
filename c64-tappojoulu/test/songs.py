import time
from vh import *
from bal import SC
v = Vice(SC + 'tk.prg', port=6543)
v.go(); time.sleep(2.5)
print('title song', v.peek('music_song'))
v.poke('dbg_mode', 1); v.key(' ')
v.go(); time.sleep(0.3); v.wait_frames(10)
print('day song', v.peek('music_song'), 'speed', v.peek('music_speed'))
v.poke('night', 5); v.key('n'); v.wait_frames(3)
print('night song', v.peek('music_song'), 'speed', v.peek('music_speed'), 'phase', v.peek('phase'))
v.poke('to_spawn', 0); v.wait_frames(5)
print('after night: phase', v.peek('phase'), 'song', v.peek('music_song'))
v.wait_frames(100)
print('after fanfare: song', v.peek('music_song'), 'speed', v.peek('music_speed'))
v.poke('php', 0); v.wait_frames(3)
print('death song', v.peek('music_song'))
v.quit()
