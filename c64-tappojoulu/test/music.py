"""Musiikin tarkistus VICEn rekisteritallenteesta (-sounddev dump): soiko nuottikirjan sävel oikeassa
kohdassa, onko jokainen isku sama ja paljonko soitin vie rasteriaikaa. käyttö: music.py [title|day|night|tree|sleeves|god|troll] [pätkiä à 0,25 s]"""
import subprocess, sys
from vh import *
FR = 19656  # jaksoa ruudussa (PAL)
name = sys.argv[1] if len(sys.argv) > 1 else 'night'
port = 6560 + ['title', 'day', 'night', 'tree', 'sleeves', 'god', 'troll'].index(name) * 2
W = SC + 'snd_%s.dump' % name
v = Vice(SC + 'tk.prg', port=port, extra=('-sound', '-sounddev', 'dump', '-soundarg', W))
v.go(); time.sleep(2.5)
if name != 'title':
    v.start((16, 0)); v.wait_frames(3)
    if name != 'day':
        v.poke('night', {'night': 0, 'god': 1, 'troll': 2, 'tree': 0, 'sleeves': 1}[name])
        v.poke('sl_st', 0); v.poke('day_t', 2, 0); v.wait_frames(6)
        if name in ('tree', 'sleeves'):
            v.poke('to_spawn', 0); v.wait_frames(170)
        else:
            v.poke('to_spawn', 200); v.poke('spawn_t', 250)
song = v.peek('music_song')[0]
c0 = cycles(v)
for _ in range(int(sys.argv[2]) if len(sys.argv) > 2 else 12):
    v.poke('spawn_t', 250)
    if name in ('day', 'tree', 'sleeves'):
        v.poke('day_t', 1630 & 255, 1630 >> 8)  # reen seuraavaan kutsuun 470 ruutua
    v.go(); time.sleep(0.25)
# rasteriaika: soittimen alku ja loppu
cost = []
for _ in range(60):
    v.cmd('until %04x' % v.L['_music_play'], need=b'%04x' % v.L['_music_play']); a = cycles(v)
    out = v.cmd('return'); cost.append(cycles(v) - a)
    v.go(); time.sleep(0.01)
c1 = cycles(v)
v.quit()
print(name, 'kappale', song, 'kesto %.0f s, soitin keskim. %d, enint. %d jaksoa (%d riviä)' % ((c1 - c0) / 985248, sum(cost) / len(cost), max(cost), max(cost) / 63))
ev, t = [], 0
for line in open(W):
    p = line.split()
    if len(p) >= 3:
        t += int(p[0]); ev.append((t, int(p[1]), int(p[2])))
os.remove(W)
print('kirjoituksia', len(ev))
NAMES = 'C C# D Eb E F F# G Ab A Bb B'.split()
def nn(reg):
    import math
    if not reg: return '-'
    k = round(12 * math.log2(reg * 985248 / 16777216 / 16.3516)); return NAMES[k % 12] + str(k // 12)
# iskut: portti 0 -> 1; sävel 5 ruutua iskun jälkeen
end = ev[-1][0]
for vo in (0, 1, 2):
    reg = [0] * 7; notes = []; hard = 0
    for t, r, x in ev:
        if r // 7 != vo or r >= 21: continue
        r -= vo * 7; old = reg[4]; reg[r] = x
        if notes and t - notes[-1][0] < 5 * FR and r == 1: notes[-1][1] = reg[0] | x << 8
        if r == 4 and x & 1 and not old & 1:
            notes.append([t, reg[0] | reg[1] << 8, x]); hard += x == 9
    a = notes
    print('ääni', vo, 'iskuja', len(notes), 'joista kovia', hard, ' '.join(nn(n[1]) for n in a[4:]))
