"""Otantaprofiili julkaisukäännöksestä kuormassa: pysäytä satunnaisesti ja katso, missä funktiossa PC on.
käyttö: profile.py <pelaajia 1-4> [näytteitä]"""
import bisect, collections, random, sys
from vh import *
np = int(sys.argv[1]); N = int(sys.argv[2]) if len(sys.argv) > 2 else 700
v = Vice(SC + 'tk.prg', port=6570 + np)
v.go(); time.sleep(2.5); v.start([16] * np + [0] * (4 - np), seed=77)
v.poke('night', 7); v.poke('day_t', 2, 0); v.wait_frames(10); v.poke('spawn_int', 3)
syms = sorted({(a, n) for n, a in v.L.items() if (0x840 <= a < 0x9800 or 0xE800 <= a < 0xFFFA) and '@' not in n and not n.startswith('__') and not re.match(r'\.?(L|S|M|fr_|sn_)[0-9A-Fa-f]*$', n.lstrip('.')) and not n.lstrip('.').startswith(('fr_', 'sn_'))})
adr = [a for a, _ in syms]
cnt = collections.Counter(); k = 0; tot = 0
D = (R, D, L, U)
while tot < N:
    k += 1
    if k % 10 == 1:
        for p in range(np):
            v.setpl(p, 'php', 100)
        v.poke('bt_rest', 250); v.poke('to_spawn', 100)
        q = k // 10
        v.joy(*[D[(q // 2 + p) & 3] | (F if q & 1 else 0) for p in range(np)])
        v.go(); time.sleep(0.02)
    v.go(); time.sleep(random.uniform(0.001, 0.012))
    m = re.search(r'\.;([0-9a-f]{4})', v.cmd('r'))
    pc = int(m.group(1), 16)
    if v.peek('nz')[0] < 25:
        continue
    tot += 1
    cnt[syms[bisect.bisect(adr, pc) - 1][1]] += 1
for n, c in cnt.most_common(32):
    print('%5.1f %%  %s' % (100 * c / tot, n))
v.quit()
