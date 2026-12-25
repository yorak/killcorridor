import time, sys
from vh import *
from bal import SC, build, fort2_cells
v = Vice(SC + 'tkprof.prg', port=6520)
v.go(); time.sleep(2.5)
v.poke('dbg_mode', 1); v.key(' ')
v.go(); time.sleep(0.3); v.wait_frames(3)
names = ['input', 'player', 'zombies', 'tmp', 'gib', 'gren/exq/sfx/fade', 'EMPTY', 'hud', 'misc']
def measure(label):
    v.poke('dbg_sec', *([0] * 24)); f0 = v.frames(); v.poke('dbg_over', 0, 0); v.poke('dbg_steps', 0, 0); v.poke('dbg_draws', 0, 0)
    v.go(); time.sleep(0.25)
    f1 = v.frames(); n = (f1 - f0) & 0xffff
    s = v.peek('dbg_sec', 18)
    sec = [s[2 * i] | s[2 * i + 1] << 8 for i in range(9)]
    rg = v.peek('dbg_ring', 128)
    import collections
    hh = collections.defaultdict(list)
    for q in range(0, 128, 2): hh[rg[q]].append(rg[q + 1])
    print('   lines by steps:', {k: round(sum(x) / len(x), 1) for k, x in sorted(hh.items())}, {k: len(x) for k, x in sorted(hh.items())})
    print('%-14s nz %2d frames %3d over %3d | ' % (label, v.peek('nz')[0], n, v.peekw('dbg_over')) + ' '.join('%s %.0f' % (nm, x / max(n, 1)) for nm, x in zip(names, sec)) + ' | steps/f %.2f draws/f %.1f' % (v.peekw('dbg_steps') / max(n, 1), v.peekw('dbg_draws') / max(n, 1)))
measure('day idle')
v.poke('dbg_joy', 8); measure('day walk')
v.poke('dbg_joy', 0); v.poke('night', 6); v.poke('dbg_mode', 2)
for i in range(10):
    v.poke('php', 100)
    measure('night bot')
v.quit()
