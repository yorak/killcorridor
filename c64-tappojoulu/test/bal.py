import time, sys, json
from vh import *
import os
# pelin hakemisto (test/-kansion yläpuolella): käännökset ja testien tulosteet
SC = os.path.dirname(os.path.dirname(os.path.abspath(__file__))) + '/'

def idx(x, y): return y * 40 + x

def build(v, cells):
    mp = 0x9800; hp = 0x9C00
    for (x, y), t, h in cells:
        v.poke(mp + idx(x, y), t)
        v.poke(hp + idx(x, y), h)
    v.poke('dbg_cmd', 1)

def fort2_cells():
    # pitkä käytävä itään (x 22..34), kuoppia, pelaaja laatikossa
    c = []
    for y in (10, 11, 12):
        for x in (19, 20, 21):
            if (x, y) in ((20, 11), (21, 11)):
                c.append(((x, y), 0, 0))
            else:
                c.append(((x, y), 18, 60))
    for x in range(22, 35):
        c.append(((x, 10), 18, 60))
        c.append(((x, 12), 18, 60))
        c.append(((x, 11), 1 if x in (25, 28, 31) else 0, 0))
    for x in (35, 36, 37):
        c.append(((x, 11), 0, 0))
    return c

def fort3_cells():
    # iso säkkilaatikko keskellä (x 13..27, y 6..16), aukko itään rivillä 11 + käytävä x 28..35
    c = []
    for x in range(13, 28):
        for y in (6, 16):
            c.append(((x, y), 18, 60))
    for y in range(6, 17):
        c.append(((13, y), 18, 60))
        if y != 11:
            c.append(((27, y), 18, 60))
    for x in range(28, 36):
        c.append(((x, 10), 18, 60))
        c.append(((x, 12), 18, 60))
        c.append(((x, 11), 1 if x in (30, 33) else 0, 0))
    for x in range(14, 27):
        for y in range(7, 16):
            c.append(((x, y), 0, 0))
    return c

def fort_cells(spikes=False):
    c = []
    for y in (10, 11, 12):
        for x in (19, 20, 21):
            if (x, y) in ((20, 11), (21, 11)):
                c.append(((x, y), 0, 0))
            else:
                c.append(((x, y), 19, 150))
    for x in range(22, 30):
        c.append(((x, 10), 19, 150))
        c.append(((x, 12), 19, 150))
        c.append(((x, 11), 2 if (spikes and x in (25, 26, 27)) else 0, 10 if spikes else 0))
    c.append(((30, 11), 0, 0))
    return c

def run(scen, seed, limit_nights=12, tag='', port=6510):
    v = Vice(SC + 'tkbot.prg', port=port)
    v.go(); time.sleep(2.5)
    v.poke('seed', seed & 255, seed >> 8)
    v.poke('dbg_mode', 1); v.key(' ')
    v.go(); time.sleep(0.3)
    v.wait_frames(3)
    if scen in ('fort2', 'fort2s'):
        build(v, fort2_cells())
    elif scen == 'opens':
        pass
    elif scen == 'fort3':
        build(v, fort3_cells())
        v.poke(v.addr('px'), 20 * 8 + 4, 0); v.poke(v.addr('py'), 11 * 8 + 4, 0)
    elif scen.startswith('fort'):
        build(v, fort_cells(spikes=scen == 'fort_spikes'))
    v.wait_frames(10)
    v.poke('dbg_mode', 2)
    smart = scen.endswith('s')
    if smart:
        v.poke('bot_noauto', 1)
    reinf = 0
    log = []
    lastn = -1
    t0 = time.time()
    shots = 0
    perf = []
    while time.time() - t0 < 300:
        v.go(); time.sleep(0.5)
        night = v.peek('night')[0]; php = v.peek('php')[0]; ph = v.peek('phase')[0]
        if smart and ph == 1:
            # vahvista X-merkityt seinät kiveksi kunnes esikatselussa ei ole murtokohtia
            for it in range(12):
                v.wait_frames(60)
                fl = v.peek(0xA000, 920)
                xs = [i for i, f in enumerate(fl) if f & 16]
                if not xs:
                    break
                for i in xs:
                    v.poke(0x9800 + i, 19); v.poke(0x9C00 + i, 150)
                    reinf += 1
                v.poke('dbg_cmd', 1)
            v.key('n'); v.wait_frames(3)
            continue
        kills = v.peekw('kills')
        fr = fps(v, 0.3)
        nzz = v.peek('nz')[0]
        perf.append((night, nzz, round(fr, 1)))
        if night != lastn:
            log.append((night, php, kills))
            lastn = night
            if night in (2, 5):
                v.shot(SC + 'b_%s_%s_n%d.png' % (scen, tag, night))
        if ph == 3 or night > limit_nights:
            break
    v.shot(SC + 'b_%s_%s_end.png' % (scen, tag))
    res = dict(scen=scen, seed=seed, nights=v.peek('nightsurv')[0], night=night, kills=v.peekw('kills'),
               hp=v.peek('php')[0], gren=v.peek('bot_gren')[0], rage=v.peek('bot_rage')[0], log=log, perf=perf, reinf=reinf, ovf=(v.peekw('dbg_ovfc'), v.peekw('dbg_flown')), dmg=[v.peekw(v.addr('dbg_dmg')+2*k) for k in range(5)])
    v.quit()
    return res

if __name__ == '__main__':
    scen = sys.argv[1]; seeds = [int(x) for x in sys.argv[2].split(',')]; port = int(sys.argv[3])
    for s in seeds:
        r = run(scen, s, tag=str(s), port=port)
        print(scen, s, 'nights', r['nights'], 'kills', r['kills'], 'hp', r['hp'], 'gren', r['gren'], 'rage', r['rage'], 'reinf', r['reinf'], 'dmg', r['dmg'], 'ovf', r['ovf'], 'log', r['log'], flush=True)
        p = r['perf']; print('  perf min fps', min(x[2] for x in p if x[1] > 0) if any(x[1] for x in p) else '-', 'max nz', max(x[1] for x in p), 'worst', sorted(p, key=lambda x: x[2])[:4], flush=True)
