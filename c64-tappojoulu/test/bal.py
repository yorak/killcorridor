"""Pelitestaus: bot.h pelaa oikeaa peliä pelkillä ohjainbiteillä, kunnes kuolee (tai yöraja).
käyttö: bal.py <1p|2p> <build|shoot|idle> <siemenet> <portti> [yöraja] [alkuyö] [pyssy 0-3: pidä se, älä hae lahjoja]"""
import sys
from vh import *
LVL = dict(build=0, shoot=1, idle=2)


def run(np, lvl, seed, port, limit=10, first=1, gun=None, secs=280):
    v = Vice(SC + 'tkbot.prg', port=port)
    v.go(); time.sleep(2.5)
    v.start((16, 16) if np == 2 else (16, 0), seed)
    v.poke('bot_lvl', LVL[lvl])
    v.poke('night', first - 1)
    if gun is not None:
        v.poke('bot_keep', 1); v.setpl(0, 'gun', gun); v.setpl(1, 'gun', gun)
    v.poke('dbg_mode', 2)
    t0 = time.time(); log = {}; maxnz = 0; litmax = 0; walls = 0; f0 = v.frames(); c0 = cycles(v); fr = 0; lf = f0
    while time.time() - t0 < secs:
        v.go(); time.sleep(0.5)
        if gun is not None:  # yöllä väistellessä voi astua toisen pyssyn päälle
            v.setpl(0, 'gun', gun); v.setpl(1, 'gun', gun)
        ph, night = v.peek('phase')[0], v.peek('night')[0]
        f = v.frames(); fr += (f - lf) & 0xFFFF; lf = f
        if ph >= 3 or night > limit:
            break
        maxnz = max(maxnz, v.peek('nz')[0])
        m = v.peek(MAP, 920)
        litmax = max(litmax, m.count(19)); walls = max(walls, m.count(18))
        if night:
            log[night] = [v.pl(p, 'php') if v.pl(p, 'on') == 1 else 'x' for p in range(np)]
    ph = v.peek('phase')[0]
    fps = fr / ((cycles(v) - c0) / 985248.0)
    got, put = v.peek('bot_got', 10), v.peek('bot_put', 10)
    guns = [v.pl(p, 'gun') for p in range(np)]
    r = dict(guns=guns, combo=v.peek('dbg_bt', 5), end='kuoli' if ph >= 3 else 'elossa', night=v.peek('night')[0], kills=v.peekw('kills'), fps=round(fps, 1), maxnz=maxnz,
             walls=walls, lit=litmax, got=[got[1:5], got[6:10]][:np], put=[put[1:5], put[6:10]][:np],
             stuck=v.peek('bot_stuck', 4)[::2], over=v.peekw('dbg_over'), ovf=v.peekw('dbg_ovfc'), dmg=[v.peekw(v.addr('dbg_dmg') + 2 * k) for k in range(5)], hp=log)
    v.shot(SC + 'b_%dp_%s_%d_g%s.png' % (np, lvl, seed, gun))
    v.quit()
    return r


if __name__ == '__main__':
    np = int(sys.argv[1][0])
    for s in sys.argv[3].split(','):
        r = run(np, sys.argv[2], int(s), int(sys.argv[4]), *[int(x) for x in sys.argv[5:8]])
        print(sys.argv[1], sys.argv[2], 'siemen', s, ' '.join('%s=%s' % kv for kv in r.items()), flush=True)
