"""Kuormitus julkaisukäännöksellä: yö 8, nopea synty, molemmat pelaajat ampuvat. Ruutunopeus ja ylitykset."""
import sys
from vh import *
np = int(sys.argv[1]) if len(sys.argv) > 1 else 2
gun = int(sys.argv[2]) if len(sys.argv) > 2 else 0
v = Vice(SC + 'tk.prg', port=6524 + np * 4 + gun)
v.go(); time.sleep(2.5)
v.start((16, 16 if np == 2 else 0), seed=77)
v.poke('night', 7); v.poke('day_t', 2, 0); v.wait_frames(10)
v.poke('spawn_int', 3)
for i in range(14):
    for p in range(np):
        v.setpl(p, 'php', 100); v.setpl(p, 'gun', gun)
    d = 8 if i & 2 else 4
    v.joy(F | d, (F | d ^ 12) if np == 2 else 0)
    f0 = v.frames(); c0 = cycles(v); o0 = v.peekw('dbg_over')
    v.go(); time.sleep(0.4)
    f1 = v.frames(); c1 = cycles(v)
    print('%dp vaihe %d hirviöitä %2d reitti %3d ruutua, %.1f fps, ylityksiä %d/%d, tapot %d' % (
        np, v.peek('phase')[0], v.peek('nz')[0], v.peekw('dbg_flowf'), ((f1 - f0) & 0xffff) / ((c1 - c0) / 985248.0),
        v.peekw('dbg_over') - o0, (f1 - f0) & 0xffff, v.peekw('kills')), flush=True)
v.shot(SC + 'stress.png')
v.quit()
