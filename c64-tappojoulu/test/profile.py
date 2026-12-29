"""Tarkka profiili julkaisukäännöksestä kuormassa: kokonaisia ruutuja VICEn käskyhistoriasta, jaksoja ruutua kohti
funktioittain. Vasemmalla kutsutut mukaan lukien, oikealla vain oma aika. käyttö: profile.py <pelaajia 1-4> [rivejä] [ruutuja]"""
import bisect, collections, sys
from vh import *
np = int(sys.argv[1]); N = int(sys.argv[2]) if len(sys.argv) > 2 else 40; FR = int(sys.argv[3]) if len(sys.argv) > 3 else 24
v = Vice(SC + 'tk.prg', port=6570 + np)
v.cmd('resourceset "MonitorChisLines" "16384"'); v.go(); time.sleep(2.5); v.start([16] * np + [0] * (4 - np), seed=77)
v.poke('night', 7); v.poke('day_t', 2, 0); v.wait_frames(10); v.poke('spawn_int', 3)
syms = sorted({(a, s) for s, a in v.L.items() if a >= 0x800 and '@' not in s and not s.startswith(('__', 'LOCAL', '.LOCAL')) and not re.match(r'[LSM][0-9A-F]{4}$', s)})
adr = [a for a, _ in syms]
name = lambda a: syms[bisect.bisect(adr, a) - 1][1]
D8 = (R, R | D, D, D | L, L, L | U, U, U | R)
def play(i):  # sama ohjaus kuin stress.py:ssä
    for p in range(np):
        v.setpl(p, 'php', 100)
    v.poke('bt_rest', 250); v.poke('to_spawn', 100)
    v.joy(*[D8[(i // 2 * 3 + p * 2) & 7] for p in range(np)]); v.wait_frames(4)
    v.joy(*[F | D8[(i // 2 * 5 + p * 3) & 7] for p in range(np)]); v.wait_frames(1 + i % 7)
for i in range(30):
    play(i)
inc, own, calls = collections.Counter(), collections.Counter(), collections.Counter(); total = n = 0
for i in range(30, 30 + FR):
    play(i); c0 = cycles(v); f = v.frames(); ins = []; end = v.addr('read_sticks'); done = False
    while not done:  # historiasta saa kerralla vain muutaman tuhat käskyä: ruutu paloina
        v.cmd('z $7d0', need=b'.C:'); last = ins[-1][2] if ins else c0 - 1
        v.s.sendall(b'chis 2100\n'); v.inmon = True
        for line in v._read_prompt(quiet=0.05).splitlines():
            m = re.search(r'\.C:([0-9a-f]{4})\s+((?:[0-9A-Fa-f]{2} )+)\s*(\w{3}).*\s(\d+)\s*$', line)
            if m and int(m.group(4)) > last:
                a = int(m.group(1), 16)
                if a == end and ins and ins[0][0] == end:
                    c1 = int(m.group(4)); done = True; break
                ins.append((a, m.group(3).lower(), int(m.group(4))))
    v.synced = False
    if not ins:
        print(v.cmd('chis 5')); break
    n += 1; total += c1 - c0; stack = []
    for (a, op, t), (b, _, t2) in zip(ins, ins[1:] + [(0, 'end', c1)]):
        d = t2 - t; own[name(a)] += d
        for f in {s for s, _ in stack}:
            inc[f] += d
        if op == 'jsr' and abs(b - a) > 3:
            stack.append((name(b), a + 3)); calls[name(b)] += 1
        elif op in ('rts', 'rti'):
            for k in range(len(stack) - 1, -1, -1):
                if stack[k][1] == b:
                    del stack[k:]; break
v.quit()
print('%dp: %d jaksoa ruutua kohti, %d ruutua' % (np, total // n, n))
for (a, x), (b, y) in list(zip(inc.most_common(N), own.most_common(N))):
    print('%6d %-18s x%-6.1f| %6d %s' % (x / n, a, calls[a] / n, y / n, b))
