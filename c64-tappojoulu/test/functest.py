"""Toimintatestit julkaisukäännöksellä. Jokainen osa käynnistää oman VICEn ja ne ajetaan rinnakkain.
käyttö: functest.py            kaikki
        functest.py ports ...  vain nimetyt"""
import struct, subprocess, sys
from vh import *

BLOCK, LIT, TREE, PIT, SPIKE, RUBBLE = 18, 19, 17, 1, 2, 5
fails = []


def check(name, cond, info=''):
    print('  %s %s %s' % ('ok  ' if cond else 'VIKA', name, info), flush=True)
    if not cond:
        fails.append(name)


class Ports:
    """VICEn binäärimonitori: kääntää oikeita ohjainportteja ($DC00/$DC01), ei pelin muuttujia."""
    def __init__(self, port):
        self.s = socket.create_connection(('127.0.0.1', port), timeout=5)
        self.n = 0

    def cmd(self, op, body=b''):
        self.n += 1
        self.s.sendall(struct.pack('<BBIIB', 2, 2, len(body), self.n, op) + body)
        while True:
            h = self._get(12)
            ln, rtype, err, rid = struct.unpack('<xxIBBI', h)
            self._get(ln)
            if rid == self.n:
                assert err == 0, (hex(op), err)
                return

    def _get(self, n):
        b = b''
        while len(b) < n:
            b += self.s.recv(n - len(b))
        return b

    def set(self, port, bits):  # portti 1 tai 2
        self.cmd(0xA2, struct.pack('<HH', port - 1, 31 & ~bits))  # linjat ovat aktiivisia alhaalla
        self.cmd(0xAA)          # jatka ajoa


def boot(port, joy=(16, 0), extra=()):
    v = Vice(SC + 'tk.prg', port=port, extra=extra)
    v.go(); time.sleep(2.5)
    if joy:
        v.start(joy, seed=77)
    return v


def clear(v):
    """Tyhjä kenttä ilman esteitä, reki pois 630 ruuduksi (seuraava tulee vasta kun day_t = 2170)."""
    nosleigh(v)
    for y in range(1, 22):
        v.poke(MAP + y * 40 + 1, *([0] * 38))
    v.poke('dbg_cmd', 1); v.wait_frames(3)


def nosleigh(v):
    v.poke('sl_st', 0); v.poke('day_t', 2800 & 255, 2800 >> 8)


def give(v, p, item, cnt):
    v.setpl(p, 'item', item, cnt, 50)


def cell(v, p=0):
    return v.pl(p, 'pc', True)


def face(v, d):
    v.joy(d); v.wait_frames(2); v.joy(0); v.wait_frames(2)


def stand(v, d, x=20, y=11):
    """Käänny suuntaan d ja asetu ruudun (x, y) keskelle; palauttaa ruudun."""
    face(v, d)
    v.setpl(0, 'px', x * 8 + 4, 0, y * 8 + 4); v.wait_frames(12)
    return y * 40 + x


def ports(port):
    """Oikeat portit: portti 2 aloittaa, portti 1 liittyy, kumpikin liikkuu erikseen, näppäimistöllä ei vaikutusta."""
    v = Vice(SC + 'tk.prg', port=port, extra=('-binarymonitor', '-binarymonitoraddress', 'ip4://127.0.0.1:%d' % (port + 50),
                                             '-controlport1device', '37', '-controlport2device', '37'))
    v.go(); time.sleep(0.3)
    P = Ports(port + 50); P.set(1, 0); P.set(2, 0); time.sleep(2.5)
    check('otsikko odottaa', v.peek('phase')[0] == 0); v.go()
    P.set(2, 16); time.sleep(1); P.set(2, 0); time.sleep(0.3)
    check('portti 2 aloittaa yksinpelin', (v.pl(0, 'on'), v.pl(1, 'on')) == (1, 0), (v.pl(0, 'on'), v.pl(1, 'on'))); v.go()
    P.set(1, 16); time.sleep(0.5); P.set(1, 0); time.sleep(0.3)
    check('portti 1 liittyy kesken pelin', v.pl(1, 'on') == 1)
    clear(v)
    a = [v.pl(p, 'px', True) for p in (0, 1)]; v.go()
    P.set(1, 8); time.sleep(0.3); P.set(1, 0)
    b = [v.pl(p, 'px', True) for p in (0, 1)]; v.go()
    check('portti 1 liikuttaa vain pelaajaa 2', b[0] == a[0] and b[1] > a[1], (a, b))
    P.set(2, 4); time.sleep(0.3); P.set(2, 0)
    c = [v.pl(p, 'px', True) for p in (0, 1)]
    check('portti 2 liikuttaa vain pelaajaa 1', c[0] < b[0] and c[1] == b[1], (b, c))
    it = v.pl(0, 'item'); v.cmd('keybuf "  npr1234"'); v.wait_frames(60)
    d = [v.pl(p, 'px', True) for p in (0, 1)]
    check('näppäimet eivät tee mitään', d == c and v.peek('phase')[0] == 1 and v.pl(0, 'item') == it)
    nosleigh(v); v.wait_frames(3)
    for p in (0, 1):
        give(v, p, 0, 0)  # tyhjät kädet: lapio kädessä tuli kaivaisi
    P.set(1, 16); P.set(2, 16); v.wait_frames(15)
    check('molemmat ampuvat yhtä aikaa', v.pl(0, 'heat') > 0 and v.pl(1, 'heat') > 0, (v.pl(0, 'heat'), v.pl(1, 'heat')))
    v.quit()


def cargo(port):
    """Reki tuo lapion, piikit, kuutiot ja valot tässä järjestyksessä; paikalla seisova saa jokaisen."""
    v = boot(port)
    seen, held, tops = [], [], []
    for _ in range(190):
        v.wait_frames(16)
        if v.peek('phase')[0] != 1:
            break
        st, it = v.peek('sl_st')[0], v.peek('sl_item')[0]
        if st == 1 and it not in seen:
            seen.append(it); tops.append(v.peek('sl_y')[0])
        h = v.pl(0, 'item')
        if h and h not in held:
            held.append(h)
    check('lastien järjestys', seen == [1, 2, 3, 4], seen)
    check('reki tulee ylhäältä', max(tops) < 80, tops)
    check('pelaaja sai kaikki', held == [1, 2, 3, 4], held)
    v.wait_frames(300)
    check('yö alkaa itsestään, reki poissa', v.peek('phase')[0] == 2 and v.peek('sl_st')[0] == 0)
    v.quit()


def tools(port):
    """Tavaroiden käyttö tulella."""
    v = boot(port); clear(v)
    c = stand(v, R)
    give(v, 0, 1, 2); v.joy(F); v.wait_frames(6); v.joy(0); v.wait_frames(3)
    check('lapio kaivaa kuopan', v.peek(MAP + c + 1)[0] == PIT, v.peek(MAP + c + 1))
    miss = []
    for x in range(100, 108):  # jokainen pikselikohta ruudussa: tuli tekee aina jotain
        for y in range(3):
            v.poke(MAP + 40 * (10 + y) + 5, *([0] * 20))
        v.setpl(0, 'px', x, 0); v.wait_frames(3); give(v, 0, 1, 9)
        v.joy(F); v.wait_frames(4); v.joy(0); v.wait_frames(12)
        if PIT not in v.peek(MAP + 40 * 11 + 5, 20):
            miss.append(x)
    check('kaivuu onnistuu joka pikselikohdassa', not miss, miss)
    v.poke(MAP + 40 * 11 + 5, *([0] * 20)); c = stand(v, R)
    v.joy(F); v.wait_frames(4); v.joy(0); give(v, 0, 1, 2)
    v.wait_frames(110)
    check('lapio loppuu ajallaan', v.pl(0, 'item') == 0)
    give(v, 0, 2, 4); v.joy(F); v.wait_frames(4); v.joy(0); v.wait_frames(3)
    check('piikit kuoppaan', v.peek(MAP + c + 1)[0] == SPIKE and v.pl(0, 'cnt') == 3, v.peek(MAP + c + 1, 2))
    nosleigh(v); c = stand(v, U); give(v, 0, 3, 8)
    v.joy(F | L); v.wait_frames(45); v.joy(0); v.wait_frames(3)
    row = v.peek(MAP + c - 40 - 7, 8)
    check('tuli pohjassa kävellen syntyy aukoton rivi', row[2:] == [BLOCK] * 6, row)
    h0 = v.pl(0, 'heat')
    n = v.pl(0, 'cnt'); check('kuutiot vähenevät, ei ammuta', n < 4 and h0 == 0, (n, h0))
    clear(v); c = stand(v, D); v.poke(MAP + c + 40, TREE); v.poke(HP + c + 40, 60)
    give(v, 0, 4, 1); v.joy(F); v.wait_frames(4); v.joy(0); v.wait_frames(3)
    check('valot kuuseen', v.peek(MAP + c + 40)[0] == LIT and v.pl(0, 'item') == 0, v.peek(MAP + c + 40))
    v.wait_frames(150)
    check('ei räjähdä ilman hirviöitä', v.peek(MAP + c + 40)[0] == LIT)
    v.setpl(0, 'php', 100); nosleigh(v)
    # hirviö viereen: synty portista kopioituna
    v.sync(); z = c + 41
    v.poke('zt', 0); v.poke('zh', 5); v.poke('ztm', 250); v.poke('zc', z & 255, z >> 8)
    v.poke('zx', z % 40); v.poke('zy', z // 40); v.poke('zlist', 0); v.poke('nz', 1); v.poke(OCC + z, 1)
    v.wait_frames(20)
    check('lanka palaa ensin', v.peek(MAP + c + 40)[0] == LIT and 0 < v.peek('litt')[0] < 60, v.peek('litt'))
    v.wait_frames(90)
    check('räjähdys tappaa, kuusi on käytetty', v.peek(MAP + c + 40)[0] == RUBBLE and v.peekw('kills') == 1, (v.peek(MAP + c + 40), v.peekw('kills')))
    check('valot eivät satuta pelaajaa', v.pl(0, 'php') == 100)
    face(v, L); give(v, 0, 4, 2); v.joy(F); v.wait_frames(10); v.joy(0)
    check('valot kädessä, ei kuusta: ammutaan', v.pl(0, 'heat') > 0 and v.pl(0, 'cnt') == 2)
    v.quit()


def coop(port):
    """Kaatunut herää aamulla; kun molemmat kaatuvat, tuli aloittaa uuden pelin."""
    v = boot(port, (16, 16)); v.wait_frames(5)
    v.sync(); v.poke('day_t', 2, 0); v.wait_frames(20)
    check('yö', v.peek('phase')[0] == 2)
    v.setpl(1, 'php', 0); v.wait_frames(5)
    check('toinen jatkaa', v.peek('phase')[0] == 2 and v.pl(1, 'on') == 2 and v.pl(0, 'on') == 1)
    v.joy(0, 16); v.wait_frames(5); v.joy(0, 0)
    check('kaatunut ei palaa kesken yön', v.pl(1, 'on') == 2)
    v.poke('to_spawn', 0); v.wait_frames(10)
    check('aamulla takaisin 50 hp:lla', v.peek('phase')[0] == 1 and v.pl(1, 'on') == 1 and v.pl(1, 'php') == 50, (v.peek('phase'), v.pl(1, 'php')))
    v.poke('kills', 123, 0)
    v.setpl(0, 'php', 0); v.setpl(1, 'php', 0); v.wait_frames(5)
    check('molemmat kaatuivat', v.peek('phase')[0] == 3)
    v.wait_frames(170)
    check('odottaa uutta peliä', v.peek('phase')[0] == 4)
    v.setpl(0, 'gun', 2)
    v.joy(F, 0); v.wait_frames(1); v.go(); time.sleep(1.5); v.joy(0, 0); v.wait_frames(3)
    check('tuli aloittaa uuden pelin molemmille', v.peek('phase')[0] == 1 and v.peekw('kills') == 0 and v.peek('night')[0] == 0 and (v.pl(0, 'on'), v.pl(1, 'on')) == (1, 1))
    check('uusi peli alkaa vakiopyssyllä', v.pl(0, 'gun') == 0)
    check('ennätys', v.peekw('hiscore') == 123)
    fl = v.peek(FL, 920); n = sum(1 for f in fl if f & 64)
    check('ei haamuruutuja', n <= 8, n)
    # kukaan ei paina: takaisin otsikkoon
    v.setpl(0, 'php', 0); v.setpl(1, 'php', 0); v.wait_frames(180)
    v.poke('day_t', 3, 0); v.go(); time.sleep(0.5)
    check('ei painallusta: otsikko', v.peek('music_song')[0] == 0, v.peek('music_song'))
    v.quit()


def guns(port):
    """Lahja avautuu kävelemällä, pyssy tupsahtaa viereen, vain sen päälle kävely vaihtaa pyssyn."""
    v = boot(port, (16, 16)); v.wait_frames(110)
    fl = v.peek(FL, 920)
    check('reki jättää lahjan kullekin', sum(1 for f in fl if f & 2) == 2, [i for i, f in enumerate(fl) if f & 2])
    for x in range(3):
        clear(v); v.poke(FL + 40, *([0] * 840))
        v.setpl(1, 'px', 300 & 255, 1); c = stand(v, R, 8, 11)
        v.poke(FL + c + 2, 2); v.poke('dbg_cmd', 1)
        v.joy(R); v.wait_frames(45); v.joy(0); v.wait_frames(2)
        fl = v.peek(FL, 920); g = [i for i, f in enumerate(fl) if f & 128]
        check('lahja aukesi, pyssy vieressä, kävely jatkui ohi', not fl[c + 2] & 2 and len(g) == 1 and g[0] in (c + 42, c - 38) and v.pl(0, 'gun') == 0, (c, g))
        t = v.peek(HP + g[0])[0]
        give(v, 0, 1, 9)
        v.setpl(0, 'px', (g[0] % 40 - 2) * 8 + 4, 0, g[0] // 40 * 8 + 4); v.wait_frames(3)
        v.joy(R); v.wait_frames(4); v.joy(F); v.wait_frames(4); v.joy(0); v.wait_frames(12)
        check('lapio ei tuhoa pyssyä', v.peek(MAP + g[0])[0] == 0 and v.peek(FL + g[0])[0] & 128)
        give(v, 0, 0, 0); v.joy(R); v.wait_frames(20); v.joy(0); v.wait_frames(2)
        check('pyssyn päälle: vaihtuu', v.pl(0, 'gun') == t and not v.peek(FL + g[0])[0] & 128, t)
        v.setpl(0, 'gun', 0)
    v.setpl(1, 'px', 100, 0); v.poke(HP + 505, 2); v.poke(FL + 505, 128); v.poke(FL + 510, 2)
    v.poke('day_t', 2, 0); v.wait_frames(6)
    check('poimimaton pyssy katoaa yöksi, avaamaton lahja jää', v.peek('phase')[0] == 2 and not any(f & 128 for f in v.peek(FL, 920)) and v.peek(FL + 510)[0] & 2)
    v.setpl(1, 'px', 300 & 255, 1); v.poke('to_spawn', 200); v.poke('spawn_t', 250)
    # jokainen pyssy tappaa; singon räjähdys ei satuta ampujaa
    for g in range(4):
        clear(v); v.poke('spawn_t', 250); c = stand(v, R, 10, 11); v.setpl(0, 'gun', g); v.setpl(0, 'heat', 0, 0, 0); v.setpl(0, 'php', 100)
        v.sync(); z = c + 4; k = v.peekw('kills')
        v.poke('zt', 0); v.poke('zh', 1); v.poke('ztm', 250); v.poke('zc', z & 255, z >> 8)
        v.poke('zx', z % 40); v.poke('zy', z // 40); v.poke('zlist', 0); v.poke('nz', 1); v.poke(OCC + z, 1)
        v.joy(F); v.wait_frames(5); v.joy(0); v.wait_frames(5)
        check('pyssy %d tappaa' % g, v.peekw('kills') == k + 1 and v.pl(0, 'php') == 100, (v.peekw('kills'), v.pl(0, 'heat')))
    v.quit()


def horde(v, cells, hp=1):
    """Hirviöt annettuihin ruutuihin; paikallaan 250 ruutua."""
    v.sync()
    for i, z in enumerate(cells):
        for n, x in (('zt', 0), ('zh', hp), ('ztm', 250), ('zx', z % 40), ('zy', z // 40), ('zlist', i)):
            v.poke(v.addr(n) + i, x)
        v.poke(v.addr('zc') + 2 * i, z & 255, z >> 8); v.poke(OCC + z, i + 1)
    v.poke('nz', len(cells))


def combo(port):
    """Ketjutapot: hidastus, musiikki, punainen teksti, ja kaikki palautuu ennalleen."""
    v = boot(port, (16, 16)); v.wait_frames(5); v.sync(); v.poke('day_t', 2, 0); v.wait_frames(100)
    clear(v); v.poke('to_spawn', 200); v.poke('spawn_t', 250); stand(v, R, 5, 11)
    v.setpl(1, 'px', 300 & 255, 1, 11 * 8 + 4); v.setpl(1, 'pdir', 4); v.wait_frames(4)
    sp = v.peek('music_speed')[0]
    horde(v, [11 * 40 + x for x in (8, 9)]); v.joy(F, 0); v.wait_frames(3); v.joy(0, 0); v.wait_frames(3)
    check('kaksi tappoa ei vielä riitä', v.peek('combo_n')[0] == 2 and v.peek('bt')[0] == 0)
    v.wait_frames(40); check('ketju katkeaa', v.peek('combo_n')[0] == 0)
    horde(v, [11 * 40 + x for x in (8, 9, 34, 33)] + [15 * 40 + 8])
    scr0 = v.peek(0xC050, 920); z0 = v.peek('ztm', 5)[4]
    v.joy(F, F); v.wait_frames(3); v.joy(0, 0); v.wait_frames(8)
    check('yhteinen ketju: jouluduo ja hidastus', v.peek('dbg_bt', 5)[4] == 1 and v.peek('bt')[0] > 0, (v.peek('dbg_bt', 5), v.peek('bt')))
    check('musiikki puolta hitaampi', v.peek('music_speed')[0] == 2 * sp)
    a = v.peek(v.addr('ztm') + 4)[0]; v.wait_frames(20); b = v.peek(v.addr('ztm') + 4)[0]
    check('hirviöt neljännesvauhtia', a - b == 5, a - b)
    scr = v.peek(0xC050, 920); pop = [i for i, c in enumerate(scr) if c >= 160]
    check('teksti kentällä punaisena', len(pop) == 36 and all(v.peek(0xD850 + i)[0] & 15 == 2 for i in pop[:6]), len(pop))
    v.shot(SC + 'p_duo.png')
    v.wait_frames(130)
    check('hidastus ohi, tahti palautui', v.peek('bt')[0] == 0 and v.peek('music_speed')[0] == sp, v.peek('music_speed'))
    scr = v.peek(0xC050, 920)
    check('teksti pyyhitty', not any(c >= 160 for c in scr))
    v.quit()


T = dict(ports=ports, cargo=cargo, tools=tools, coop=coop, guns=guns, combo=combo)
if __name__ == '__main__':
    if len(sys.argv) > 2 and sys.argv[1] == '-one':
        T[sys.argv[2]](6700 + list(T).index(sys.argv[2]))
        sys.exit(bool(fails))
    names = sys.argv[1:] or list(T)
    ps = [(n, subprocess.Popen([sys.executable, __file__, '-one', n], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)) for n in names]
    bad = 0
    for n, p in ps:
        out = p.communicate()[0]
        print(n + ':\n' + out, end=''); bad |= p.returncode
    print('VIKOJA' if bad else 'KAIKKI OK'); sys.exit(bool(bad))
