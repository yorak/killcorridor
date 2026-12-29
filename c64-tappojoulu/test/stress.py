"""Kuormitus julkaisukäännöksellä: yö 8, kenttä täynnä hirviöitä, kaikki pelaajat liikkuvat ja ampuvat.
Pelaajat eivät kuole eikä hidastus käynnisty, joten jokainen mitattu ruutu on täyttä yötä. Sama siemen = sama ajo.
käyttö: stress.py <1-4> [pyssy 0-3] [siemen] [hirviökatto]"""
import sys
from vh import *
np = int(sys.argv[1]) if len(sys.argv) > 1 else 2
gun = int(sys.argv[2]) if len(sys.argv) > 2 else 0
seed = int(sys.argv[3]) if len(sys.argv) > 3 else 77
cap = int(sys.argv[4]) if len(sys.argv) > 4 else 0
v = Vice(SC + 'tk.prg', port=7000 + np * 400 + gun * 100 + seed % 100)
v.go(); time.sleep(2.5)
v.start([16] * np + [0] * (4 - np) if np > 2 else (16, 16 if np == 2 else 0), seed=seed)
if cap: v.poke(v.addr('zmax') + np - 1, cap)
v.poke('night', 7); v.poke('day_t', 2, 0); v.wait_frames(10)
v.poke('spawn_int', 3)
D8 = (R, R | D, D, D | L, L, L | U, U, U | R)
res, nzs, k0, flow = [], [], 0, []
for i in range(90):
    # joka toinen pätkä 4 ruutua kääntymistä ilman tulta, sitten tuli pohjassa liikkeessä
    js = [D8[(i // 2 * 3 + p * 2) & 7] for p in range(np)]
    mv = [D8[(i // 2 * 5 + p * 3) & 7] for p in range(np)]
    for p in range(np):
        v.setpl(p, 'php', 100); v.setpl(p, 'gun', gun)
    v.poke('bt_rest', 250); v.poke('to_spawn', 100)
    c0, f0 = cycles(v), v.frames()
    v.joy(*(js + [0])[:max(np, 2)]); v.wait_frames(4)
    v.joy(*([F | m for m in mv] + [0])[:max(np, 2)]); v.wait_frames(8)
    c1, f1 = cycles(v), v.frames()
    assert v.peek('phase')[0] == 2 and not v.peek('bt')[0] and f1 - f0 == 12, 'ei täyttä yötä'
    if i == 29: k0 = v.peekw('kills')
    if i >= 30:
        res.append(c1 - c0); nzs.append(v.peek('nz')[0]); flow.append(v.peekw('dbg_flowf'))
res2 = sorted(res)
fps = lambda c: min(12 * 985248 / c, 50.12)
print('%dp pyssy %d siemen %d: %.1f fps, hitain kymmenes %.1f, hirviöitä %.1f (%d-%d), tappoja %d, reitti %.0f ruutua' % (
    np, gun, seed, fps(sum(res) / len(res)), fps(res2[int(len(res) * .9)]), sum(nzs) / len(nzs), min(nzs), max(nzs),
    v.peekw('kills') - k0, sum(flow) / len(flow)), flush=True)
v.shot(SC + 'stress%d.png' % np)
v.quit()
