"""Pelitestaus: bot.h pelaa oikeaa peliä pelkillä ohjainbiteillä, kunnes kuolee (tai yöraja).
käyttö: bal.py <1p-4p> <build|novice|shoot|nshoot|idle|greedy|drunk|pacifist|human> <siemenet> <portti> [yöraja] [alkuyö] [pyssy 0-3: pidä se, älä hae lahjoja]"""
import os, sys
from vh import *
LVL = dict(build=0, novice=0, shoot=1, nshoot=1, idle=2, greedy=3, drunk=4, pacifist=5, human=6)  # n...: seisoo puolet ajasta


def run(np, lvl, seed, port, limit=10, first=1, gun=None, secs=280):
    v = Vice(SC + 'tkbot.prg', port=port)
    v.go(); time.sleep(2.5)
    v.start([16] * np + [0] * (4 - np), seed)
    v.poke('bot_lvl', LVL[lvl])
    v.poke('bot_lag', 32 if lvl[0] == 'n' else 0)
    if os.environ.get('DIF'):  # vaikeustaulukon kokeilu: tämän pelaajamäärän rivi (9 lukua), piikkien vahinko ja kuopan tilavuus pilkuin
        d = [int(x) for x in os.environ['DIF'].split(',')]
        v.poke(v.addr('dif') + 9 * (np - 1), *d[:9])
        if d[9:]: v.poke('spike_dmg', d[9])
        if d[10:]: v.poke('spike_cap', d[10])
    v.poke('night', first - 1)
    if gun is not None:
        v.poke('bot_keep', 1)
        for p in range(np): v.setpl(p, 'gun', gun)
    v.poke('dbg_mode', 2)
    still = 0; lk = -1; jam = ''
    t0 = time.time(); log = {}; maxnz = 0; litmax = 0; walls = 0; f0 = v.frames(); c0 = cycles(v); fr = 0; lf = f0
    while time.time() - t0 < secs:
        v.go(); time.sleep(0.5)
        if gun is not None:  # yöllä väistellessä voi astua toisen pyssyn päälle
            for p in range(np): v.setpl(p, 'gun', gun)
        ph, night = v.peek('phase')[0], v.peek('night')[0]
        f = v.frames(); fr += (f - lf) & 0xFFFF; lf = f
        if ph >= 3 or night > limit:
            break
        k = v.peekw('kills') if ph == 2 else -1  # yö, jossa mikään ei kuole: joku on jumissa
        still = still + 1 if k == lk and ph == 2 else 0; lk = k
        if still > 40:
            i = v.peek('zlist')[0]; c = v.peekw(v.addr('zc') + 2 * i); z = v.peek(0xBC80 + 7 * 36 + i)[0]
            jam = 'JUMI hirviö %d ruutu %s jahti %d, lajeja %s, elossa %d, syntymättä %d' % (i, (c % 40, c // 40), 1 - z, v.peek(0xBC80 + i), v.peek('nz')[0], v.peek('to_spawn')[0])
            break
        maxnz = max(maxnz, v.peek('nz')[0])
        m = v.peek(MAP, 920)
        litmax = max(litmax, m.count(19)); walls = max(walls, m.count(18))
        if night:
            log[night] = [v.pl(p, 'php') if v.pl(p, 'on') == 1 else 'x' for p in range(np)]
    ph = v.peek('phase')[0]
    fps = fr / ((cycles(v) - c0) / 985248.0)
    got, put = [[v.peek(v.addr(n) + 5 * p, 5)[1:] for p in range(np)] for n in ('bot_got', 'bot_put')]
    guns = [v.pl(p, 'gun') for p in range(np)]
    r = dict(guns=guns, combo=v.peek('dbg_bt', 5), end='kuoli' if ph >= 3 else 'elossa', night=v.peek('night')[0], kills=v.peekw('kills'), fps=round(fps, 1), maxnz=maxnz,
             walls=walls, lit=litmax, got=got, put=put,
             stuck=v.peek('bot_stuck', 8)[::2], over=v.peekw('dbg_over'), ovf=v.peekw('dbg_ovfc'), jam=jam, dmg=[v.peekw(v.addr('dbg_dmg') + 2 * k) for k in range(5)], hp=log)
    v.shot(SC + 'b_%dp_%s_%d_g%s.png' % (np, lvl, seed, gun))
    v.quit()
    return r


if __name__ == '__main__':
    np = int(sys.argv[1][0])
    for s in sys.argv[3].split(','):
        r = run(np, sys.argv[2], int(s), int(sys.argv[4]), *[int(x) for x in sys.argv[5:8]])
        print(sys.argv[1], sys.argv[2], 'siemen', s, ' '.join('%s=%s' % kv for kv in r.items()), flush=True)
