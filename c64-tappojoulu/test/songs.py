"""Kappaleiden kierto: päivät ja yöt kolmen jaksoissa, neljännestä yöstä alkaen nopeampina."""
import time
from vh import *
NAMES = ['title', 'day', 'night', 'dawn', 'death', 'tree', 'sleeves', 'god', 'troll']
v = Vice(SC + 'tk.prg', port=6543)
bad = 0


def check(what, name, speed=None):
    global bad
    s, t = NAMES[v.peek('music_song')[0]], v.peek('music_speed')[0] / 16
    ok = s == name and (speed is None or t == speed)
    bad += not ok
    print('ok  ' if ok else 'VIRHE', what, s, t)


v.go(); time.sleep(2.5)
check('otsikko', 'title', 6)
v.start(); v.wait_frames(10)
check('päivä 1', 'day', 5)
NIGHTS = [('night', 4), ('god', 3.75), ('troll', 5.5), ('night', 3), ('god', 3), ('troll', 4.75), ('night', 3)]
DAYS = [('tree', 6.625), ('sleeves', 7.5), ('day', 5)]
for n, (s, t) in enumerate(NIGHTS):
    v.setpl(0, 'php', 100)
    v.poke('day_t', 1, 0); v.wait_frames(3)
    check('yö %d' % (n + 1), s, t)
    v.poke('to_spawn', 0); v.wait_frames(26)
    check('aamu samassa tahdissa', 'dawn', t)
    v.wait_frames(140)
    check('päivä %d' % (n + 2), *DAYS[n % 3])
v.setpl(0, 'php', 0); v.wait_frames(3)
check('kuolema', 'death', 8)
v.quit()
raise SystemExit(bad)
