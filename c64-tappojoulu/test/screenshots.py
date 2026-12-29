"""Ruutukaappaukset README:tä varten: otsikko, reki, linnake, valot, yö, lahja. Botti pelaa kaksinpeliä."""
import sys
from vh import *
v = Vice(SC + ('tkrally.prg' if 'rally' in sys.argv else 'tk.prg'), port=6542 + ('rally' in sys.argv))  # rally: englanninkielinen. Bottikäännöksessä ei ole logoa
v.go(); time.sleep(2.5)
while True:  # "PAINA TULTA" vilkkuu
    seen = v.peek(0xC000 + 23 * 40 + 13)[0] == 16
    v.go(); time.sleep(0.02)
    v.shot(SC + 'x_title.png')
    if seen and v.peek(0xC000 + 23 * 40 + 13)[0] == 16:
        break
    v.go(); time.sleep(0.02)
v.quit()
if 'rally' in sys.argv:
    sys.exit()
v = Vice(SC + 'tkbot.prg', port=6541)
v.go(); time.sleep(2.5)
def until(cond, step=16, n=2000):
    for _ in range(n):
        v.wait_frames(step)
        if cond():
            return
    raise SystemExit('ei toteutunut')
v.start((16, 16), seed=1)
until(lambda: v.peek('sl_item')[0] == 3 and v.peek('sl_st')[0] == 2); v.wait_frames(60)
v.shot(SC + 'x_reki.png')
until(lambda: v.peek('sl_item')[0] == 4 and v.peek('sl_st')[0] == 3, 4); v.wait_frames(40)  # lahjat maassa, viimeinen reki lähtee
for x, g in ((16, 1), (18, 2), (22, 3)):  # näytteeksi kaikki pyssyt lahjan viereen
    v.poke(MAP + 13 * 40 + x, 0); v.poke(HP + 13 * 40 + x, g); v.poke(FL + 13 * 40 + x, 128)
v.poke('dbg_cmd', 1); v.wait_frames(3)
v.shot(SC + 'x_lahja.png')
for x in (16, 18, 22):
    v.poke(FL + 13 * 40 + x, 0)
v.poke('dbg_cmd', 1); v.poke('dbg_mode', 2)
until(lambda: v.peek('day_t')[0] < 60 and v.peekw('day_t') < 100)
v.shot(SC + 'x_day.png')
until(lambda: v.peek('phase')[0] == 2, 16)
v.poke('night', 4); v.poke('to_spawn', 40); v.poke('spawn_int', 12)
until(lambda: 4 < v.peek('ex_t')[0] < 12, step=3)  # valkoinen välähdys on ohi
v.shot(SC + 'x_valot.png')
until(lambda: v.peek('nz')[0] >= 14 or v.peek('to_spawn')[0] == 0)
v.shot(SC + 'x_night.png')
v.quit()
