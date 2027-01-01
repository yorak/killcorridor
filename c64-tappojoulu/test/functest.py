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
    """Tyhjä kenttä ilman esteitä, reki pois 780 ruuduksi (seuraava tulee vasta kun day_t = 2210)."""
    nosleigh(v)
    for y in range(1, 22):
        v.poke(MAP + y * 40 + 1, *([0] * 38))
    v.poke('dbg_cmd', 1); v.wait_frames(3)


def nosleigh(v):
    v.poke('sl_st', 0); v.poke('day_t', 2990 & 255, 2990 >> 8)


def give(v, p, item):
    v.setpl(p, 'item', item)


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
    for _ in range(20):  # kuormitetulla koneella lataus voi olla kesken
        P.set(2, 16); time.sleep(0.5); P.set(2, 0); time.sleep(0.3)
        if v.peek('phase')[0] == 1: break
        v.go()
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
        give(v, p, 0)
    P.set(1, 16); P.set(2, 16); v.wait_frames(15)
    check('päivällä ei ammuta', v.pl(0, 'heat') == 0 and v.pl(1, 'heat') == 0, (v.pl(0, 'heat'), v.pl(1, 'heat')))
    v.poke('day_t', 30, 0); P.set(1, 0); P.set(2, 0); v.wait_frames(40)  # ei kellosta: kuormitettu kone voi olla hidas
    check('yö', v.peek('phase')[0] == 2); v.poke('spawn_t', 250)
    P.set(1, 16); P.set(2, 16); v.wait_frames(15)
    check('ilman sovitinta ohjaimet 3-4 lepäävät', not any(v.pl(p, f) for p in (2, 3) for f in ('on', 'joy')))
    check('molemmat ampuvat yhtä aikaa', v.pl(0, 'heat') > 0 and v.pl(1, 'heat') > 0, (v.pl(0, 'heat'), v.pl(1, 'heat')))
    v.quit()


def adapter(port):
    """Käyttäjäportin neljän pelaajan sovitin: ohjaimet 3 ja 4 oikeilta linjoilta, kumpikin vain omalleen.
    VICEn monitori osaa ohjata vain portteja 1-2, joten ohjaimet ovat näppäimiä ja painallukset tulevat xdotoolilta."""
    K = {3: dict(zip((1, 2, 4, 8, 16), 'wsadq')), 4: dict(zip((1, 2, 4, 8, 16), 'ikjlo'))}
    v = Vice(SC + 'tk.prg', port=port, warp=False, extra=('-userportdevice', '3'))
    res = dict(KeySetEnable=1, JoyDevice1=0, JoyDevice2=0, JoyDevice3=2, JoyDevice4=3)
    for i, ks in K.items():
        for bit, n in ((1, 'North'), (2, 'South'), (4, 'West'), (8, 'East'), (16, 'Fire')):
            res['KeySet%d%s' % (i - 2, n)] = ord(ks[bit])
    for k, x in res.items(): v.cmd('resourceset "%s" "%d"' % (k, x))
    env = dict(os.environ, DISPLAY=':99')
    X = lambda *a: subprocess.run(('xdotool',) + a, env=env, capture_output=True, text=True).stdout.split()
    v.go(); time.sleep(4)
    win = X('search', '--onlyvisible', '--pid', str(v.p.pid)); X('windowfocus', win[-1])
    def key(i, bit, down): X('keydown' if down else 'keyup', K[i][bit])
    def tap(i, bit, t=0.3): v.go(); key(i, bit, 1); time.sleep(t); key(i, bit, 0); time.sleep(0.15)
    on = lambda: [v.pl(p, 'on') for p in range(4)]
    for _ in range(20):  # lataus kestää
        if v.peek('phase')[0] == 1: break
        tap(4, 16); time.sleep(0.7)
    check('ohjain 4 aloittaa', v.peek('phase')[0] == 1 and on() == [0, 0, 0, 1], on())
    v.wait_frames(60); tap(3, 16); check('ohjain 3 liittyy', on() == [0, 0, 1, 1], on()); clear(v)
    for p in (2, 3): v.setpl(p, 'px', 100, 0, (3 + 4 * p) * 8 + 4)
    v.wait_frames(3); xy = lambda: [(v.pl(p, 'px', True), v.pl(p, 'py')) for p in (2, 3)]
    for i in (3, 4):
        for bit, d in ((8, (1, 0)), (4, (-1, 0)), (2, (0, 1)), (1, (0, -1))):
            a = xy(); tap(i, bit); b = xy()
            sg = [((x > u) - (x < u), (y > w) - (y < w)) for (u, w), (x, y) in zip(a, b)]
            check('ohjain %d suunta %d' % (i, bit), sg == [d if q == i else (0, 0) for q in (3, 4)], sg)
    v.poke('day_t', 2, 0); v.wait_frames(40); v.poke('spawn_t', 250)
    for i in (3, 4):
        v.go(); key(i, 16, 1); time.sleep(0.3); h = [v.pl(q, 'heat') > 0 for q in range(4)]; key(i, 16, 0)
        check('ohjain %d ampuu' % i, h == [q == i - 1 for q in range(4)], h); v.go(); time.sleep(1.5)
    v.quit()


def cargo(port):
    """Reki tuo lapion, piikit, puuseinät ja valot järjestyksessä. Kaksi esillä, yksi käteen, uusi tilalle."""
    v = boot(port, (16, 16)); v.setpl(1, 'px', 300 & 255, 1)  # pelaaja 2 kauas reestä
    slots = lambda: bin(v.peek('sl_b')[0]).count('1')
    def bed():
        """tavarat lavan merkeissä: keltaisia pikselipareja vasemmalla ja oikealla paikalla"""
        if v.peek(0xC050 + 9 * 40 + 22, 3) != [224, 225, 226] or v.peek(0xC050 + 11 * 40 + 22, 3) != [230, 231, 232]:
            return None
        d = v.peek(0xC800 + 224 * 8, 48); n = [0, 0]
        for cy in (0, 24):
            for y in range(8):
                px = [d[cy + cx * 8 + y] >> s & 3 for cx in range(3) for s in (6, 4, 2, 0)]
                n[0] += px[:5].count(3); n[1] += px[6:11].count(3)
        return n[0] > 0, n[1] > 0
    seen, tops, n0 = [], [], None
    for k in range(1, 5):
        while not (v.peek('sl_st')[0] == 2 and v.peek('sl_item')[0] == k):
            if v.peek('sl_st')[0] == 1 and v.peek('sl_item')[0] not in seen:
                seen.append(v.peek('sl_item')[0]); tops.append(v.peek('sl_y')[0])
            if k == 2 and v.pl(0, 'item') == 1:
                n0 = True  # lapio kestää seuraavaan rekeen
            v.wait_frames(10)
            assert v.peek('phase')[0] == 1
        # laskeutuminen pysäytetään 10 ruudun tarkkuudella: odota varasto täyteen
        if k == 1:
            v.wait_frames(20); check('reen vieressä ei saa mitään', v.pl(0, 'item') == 0)
            v.shot(SC + 'p_reki.png')
            v.setpl(0, 'px', 164, 0, 88); v.joy(R); v.wait_frames(22); v.joy(0)
            check('kävely lavalle: lapio käteen', v.pl(0, 'item') == 1, v.pl(0, 'px'))
        v.setpl(0, 'px', 188, 0, 88)  # lavan keskellä kumpikin paikka on ulottuvilla
        v.wait_frames(100)  # seinä uusiutuu 85 ruudussa
        check('tavara %d lavalta käteen' % k, v.pl(0, 'item') == k and v.pl(1, 'item') == 0, (v.pl(0, 'item'), v.pl(1, 'item')))
        check('kaksi esillä', slots() == 2 and bed() == (True, True), (slots(), bed()))
        if k == 2:
            give(v, 0, 0); v.wait_frames(2)
            check('yksi kerrallaan, toinen jää', v.pl(0, 'item') == 2 and slots() == 1 and bed() in ((True, False), (False, True)), (slots(), bed()))
            give(v, 0, 0); v.wait_frames(2)
            check('molemmat noudettu: reki tyhjä', v.pl(0, 'item') == 2 and slots() == 0 and bed() == (False, False), bed())
            give(v, 0, 0); v.wait_frames(5); e = v.pl(0, 'item')
            v.wait_frames(45)
            check('uusi ilmestyy pian', e == 0 and v.pl(0, 'item') == 2)
            v.wait_frames(100); check('varasto täyttyy kahteen', slots() == 2)
        if k == 3:  # kumpikin kärkkyy tyhjää rekeä: tavarat jakautuvat
            give(v, 0, 0); v.setpl(1, 'px', 188, 0, 88); got = [0, 0]
            for _ in range(230):  # seiniä tulee kahdelle yksi 85 ruudussa
                for p in (0, 1):
                    if v.pl(p, 'item'):
                        got[p] += 1; give(v, p, 0)
                v.wait_frames(2)
            check('kaksi noutajaa saa saman verran', min(got) >= 3 and abs(got[0] - got[1]) <= 1, got)
            v.setpl(1, 'item', 0, 0); v.setpl(1, 'px', 300 & 255, 1)
    v.setpl(0, 'px', 180, 0, 108); give(v, 0, 3); v.joy(U); v.wait_frames(2); v.joy(F); v.wait_frames(4); v.joy(0)
    check('lavan paikalle ei voi rakentaa', v.pl(0, 'item') and not any(v.peek(MAP + y * 40 + 22 + x)[0] for x in range(3) for y in (9, 10, 11)))
    while v.peek('sl_st')[0] == 2:
        v.wait_frames(20)
    check('lähdön jälkeen kenttä palautuu', not any(224 <= c <= 232 for c in v.peek(0xC050, 920)))
    check('lastien järjestys', seen == [1, 2, 3, 4], seen)
    check('reki tulee ylhäältä', max(tops) < 80, tops)
    check('lapio kädessä kunnes seuraava reki laskeutuu', n0 is True)
    d = v.peekw('day_t'); v.wait_frames(d + 5)
    check('yö alkaa itsestään, reki poissa, kädessä pyssy', v.peek('phase')[0] == 2 and v.peek('sl_st')[0] == 0 and v.pl(0, 'item') == 0)
    v.quit()


def hud(v, p):
    x = 26 if p else 0
    return v.peek(0xC000 + x + 1, 2), v.peek(0xD800 + x + 1)[0] & 15


def tools(port):
    """Tavaroiden käyttö tulella, tilan kuva, eikä laukaustakaan päivällä."""
    v = boot(port); clear(v)
    c = stand(v, R); give(v, 0, 0); v.poke('hudp', 7); v.wait_frames(5)
    check('tilarivi: pyssy himmeänä päivällä', hud(v, 0) == ([236, 237], 6), hud(v, 0))
    v.joy(F); v.wait_frames(20); v.joy(0); v.wait_frames(3)
    check('tyhjin käsin tuli ei tee mitään', v.pl(0, 'heat') == 0 and not any(v.peek(MAP + c + 1, 5)))
    for i in range(1, 5):
        give(v, 0, i); v.poke('hudp', 4); v.wait_frames(5)
        check('tilarivi: tavara %d' % i, hud(v, 0) == ([242 + 2 * i, 243 + 2 * i], 7), hud(v, 0))
    give(v, 0, 1); v.joy(F); v.wait_frames(6); v.joy(0); v.wait_frames(3)
    check('lapio kaivaa kuopan ja pysyy kädessä', v.peek(MAP + c + 1)[0] == PIT and v.pl(0, 'item') == 1, v.peek(MAP + c + 1))
    miss = []
    for x in range(100, 108):  # jokainen pikselikohta ruudussa: tuli tekee aina jotain
        for y in range(3):
            v.poke(MAP + 40 * (10 + y) + 5, *([0] * 20))
        v.setpl(0, 'px', x, 0); v.wait_frames(3); give(v, 0, 1)
        v.joy(F); v.wait_frames(4); v.joy(0); v.wait_frames(12)
        if PIT not in v.peek(MAP + 40 * 11 + 5, 20):
            miss.append(x)
    check('kaivuu onnistuu joka pikselikohdassa', not miss, miss)
    nosleigh(v); v.poke(MAP + 40 * 11 + 5, *([0] * 20)); c = stand(v, U)
    v.joy(F); v.wait_frames(2); v.joy(F | L); v.wait_frames(45); v.joy(0); v.wait_frames(3)
    row = v.peek(MAP + c - 40 - 7, 8)
    check('lapio pohjassa kävellen syntyy aukoton rivi', row[2:] == [PIT] * 6, row)
    clear(v); c = stand(v, R); v.poke(MAP + c + 1, PIT)
    give(v, 0, 2); v.joy(F); v.wait_frames(20); v.joy(0); v.wait_frames(3)
    check('piikit kuoppaan, kädet tyhjät, ei laukausta', v.peek(MAP + c + 1, 2) == [SPIKE, 0] and v.pl(0, 'item') == 0 and v.pl(0, 'heat') == 0, v.peek(MAP + c + 1, 2))
    clear(v); c = stand(v, U); give(v, 0, 3)
    v.joy(F); v.wait_frames(2); v.joy(F | L); v.wait_frames(45); v.joy(0); v.wait_frames(3)
    row = v.peek(MAP + c - 40 - 7, 8)
    check('yksi puuseinä, ei enempää', row.count(BLOCK) == 1 and v.pl(0, 'item') == 0, row)
    clear(v); c = stand(v, D); v.poke(MAP + c + 40, TREE); v.poke(HP + c + 40, 60)
    give(v, 0, 4); v.joy(F); v.wait_frames(4); v.joy(0); v.wait_frames(3)
    check('valot kuuseen', v.peek(MAP + c + 40)[0] == LIT and v.pl(0, 'item') == 0, v.peek(MAP + c + 40))
    face(v, L); give(v, 0, 4); v.joy(F); v.wait_frames(10); v.joy(0); v.wait_frames(2)
    check('valot kädessä, ei kuusta: ei mitään', v.pl(0, 'heat') == 0 and v.pl(0, 'item') == 4)
    v.wait_frames(150)
    check('ei räjähdä ilman hirviöitä', v.peek(MAP + c + 40)[0] == LIT)
    v.setpl(0, 'php', 100); v.poke('day_t', 2, 0); v.wait_frames(5); v.poke('spawn_t', 250)
    check('yöksi tavara katoaa ja pyssy on esillä', v.peek('phase')[0] == 2 and v.pl(0, 'item') == 0 and hud(v, 0) == ([236, 237], 1), hud(v, 0))
    # hirviö viereen: synty portista kopioituna
    v.sync(); z = c + 41
    v.poke('zt', 0); v.poke('zh', 5); v.poke('ztm', 250); v.poke('zc', z & 255, z >> 8)
    v.poke('zx', z % 40); v.poke('zy', z // 40); v.poke('zlist', 0); v.poke('nz', 1); v.poke(OCC + z, 1)
    v.wait_frames(20)
    check('lanka palaa ensin', v.peek(MAP + c + 40)[0] == LIT and 0 < v.peek('litt')[0] < 60, v.peek('litt'))
    v.wait_frames(90)
    check('räjähdys tappaa, kuusi on käytetty', v.peek(MAP + c + 40)[0] == RUBBLE and v.peekw('kills') == 1, (v.peek(MAP + c + 40), v.peekw('kills')))
    check('valot eivät satuta pelaajaa', v.pl(0, 'php') == 100)
    v.joy(F); v.wait_frames(10); v.joy(0); check('yöllä ammutaan', v.pl(0, 'heat') > 0)
    v.quit()


def coop(port):
    """Kaatunut herää aamulla; kun molemmat kaatuvat, tuli aloittaa uuden pelin."""
    v = boot(port, (16, 16)); v.wait_frames(5)
    v.sync(); v.poke('day_t', 2, 0); v.wait_frames(20)
    check('yö', v.peek('phase')[0] == 2)
    v.setpl(1, 'php', 0); v.wait_frames(5)
    check('toinen jatkaa', v.peek('phase')[0] == 2 and v.pl(1, 'on') == 2 and v.pl(0, 'on') == 1)
    v.joy(0, 16); v.wait_frames(5); v.joy(0, 0)
    check('kaatuneen rivillä ei ole haamumerkkejä', bytes(v.peek(0xC000 + 26, 14)) == b'2 \x0b\x01\x01\x14\x15\x09' + b' ' * 6, v.peek(0xC000 + 26, 14))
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
    v = boot(port, (16, 16)); v.wait_frames(5); v.setpl(0, 'px', 20, 0, 150); v.setpl(1, 'px', 36, 0, 150)
    gifts = lambda: [i for i, f in enumerate(v.peek(FL, 920)) if f & 2]
    parked = []
    while not v.peek('pr_n')[0]:
        v.wait_frames(10); assert v.peek('phase')[0] == 1 and not gifts()  # lahja lentää 18 ruutua: pidempi askel voisi hypätä sen yli
        if v.peek('sl_st')[0] == 2 and v.peek('sl_item')[0] not in parked: parked.append(v.peek('sl_item')[0])
    check('lahjoja vasta päivän viimeisestä reestä', parked == [1, 2, 3, 4] and v.peek('sl_item')[0] == 4, parked)
    v.wait_frames(8); v.shot(SC + 'p_heitto.png'); v.wait_frames(52)  # lahjat maassa 53 ruudun päästä, reki lähtee 79:n; silmukka huomaa heiton 0-9 ruutua myöhässä
    check('lahjat ehtivät ennen lähtöä', v.peek('sl_st')[0] == 2 and not v.peek('pr_n')[0] and not v.peek('pr_t')[0], (v.peek('sl_st'), v.peek('pr_n'), v.peek('pr_t')))
    a = gifts(); fl = v.peek(FL, 920)
    check('pukki heittää lähtiessään kolme lahjaa, ei reitille', len(a) == 3 and not any(fl[i] & 8 for i in a), a)
    while v.peek('sl_st')[0] == 2:
        v.wait_frames(1)
    t = v.peekw('day_t'); check('viimeisen reen lähdöstä yöhön noin 10 s', 450 <= t <= 550, t)
    v.wait_frames(70); v.poke('day_t', 1200 & 255, 1200 >> 8)  # viimeinen reki uudelleen: kentällä on jo kolme lahjaa
    while v.peek('sl_st')[0] != 2 or v.peekw('sl_t') > 5:
        v.wait_frames(5); assert v.peek('phase')[0] == 1
    a = gifts(); check('avaamattomia enintään neljä', len(a) == 4, a)
    for x in range(3):
        clear(v); v.poke(FL + 40, *([0] * 840))
        v.setpl(1, 'px', 300 & 255, 1); c = stand(v, R, 8, 11)
        v.poke(FL + c + 2, 2); v.poke('dbg_cmd', 1)
        v.joy(R); v.wait_frames(45); v.joy(0); v.wait_frames(2)
        fl = v.peek(FL, 920); g = [i for i, f in enumerate(fl) if f & 128]
        check('lahja aukesi, pyssy vieressä, kävely jatkui ohi', not fl[c + 2] & 2 and len(g) == 1 and g[0] in (c + 42, c - 38) and v.pl(0, 'gun') == 0, (c, g))
        t = v.peek(HP + g[0])[0]
        give(v, 0, 1)
        v.setpl(0, 'px', (g[0] % 40 - 2) * 8 + 4, 0, g[0] // 40 * 8 + 4); v.wait_frames(3)
        v.joy(R); v.wait_frames(4); v.joy(F); v.wait_frames(4); v.joy(0); v.wait_frames(12)
        check('lapio ei tuhoa pyssyä', v.peek(MAP + g[0])[0] == 0 and v.peek(FL + g[0])[0] & 128)
        give(v, 0, 0); v.joy(R); v.wait_frames(20); v.joy(0); v.wait_frames(2)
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
    horde(v, [11 * 40 + x for x in (8, 9)]); v.joy(F, 0); v.wait_frames(3); v.joy(0, 0); v.wait_frames(3)
    check('kaksi tappoa ei vielä riitä', v.peek('combo_n')[0] == 2 and v.peek('bt')[0] == 0)
    v.wait_frames(40); check('ketju katkeaa', v.peek('combo_n')[0] == 0)
    horde(v, [11 * 40 + x for x in (8, 9, 34, 33)] + [15 * 40 + 8])
    scr0 = v.peek(0xC050, 920); z0 = v.peek('ztm', 5)[4]
    v.joy(F, F); v.wait_frames(3); v.joy(0, 0); v.wait_frames(8)
    check('yhteinen ketju: jouluduo ja hidastus', v.peek('dbg_bt', 5)[4] == 1 and v.peek('bt')[0] > 0, (v.peek('dbg_bt', 5), v.peek('bt')))
    check('musiikki puolta hitaampi', v.peek('music_slow')[0] == 1)
    a = v.peek(v.addr('ztm') + 4)[0]; v.wait_frames(20); b = v.peek(v.addr('ztm') + 4)[0]
    check('hirviöt neljännesvauhtia', a - b == 5, a - b)
    scr = v.peek(0xC050, 920); pop = [i for i, c in enumerate(scr) if c >= 160]
    check('teksti kentällä punaisena', len(pop) == 36 and all(v.peek(0xD850 + i)[0] & 15 == 2 for i in pop[:6]), len(pop))
    v.shot(SC + 'p_duo.png')
    v.wait_frames(130)
    check('hidastus ohi, tahti palautui', v.peek('bt')[0] == 0 and v.peek('music_slow')[0] == 0, v.peek('music_slow'))
    scr = v.peek(0xC050, 920)
    check('teksti pyyhitty', not any(c >= 160 for c in scr))
    v.quit()


def path_cells(v):
    return {i for i, f in enumerate(v.peek(FL, 920)) if f & 8}


def one(v, z):
    """Yksi krampus ruutuun z reittitilassa, valmiina astumaan."""
    v.sync(); o = v.peekw('zc'); v.poke(OCC + o, 0)
    for n, x in (('zt', 0), ('zh', 5), ('ztm', 1), ('zx', z % 40), ('zy', z // 40), ('zlist', 0), ('zr', 1), ('nz', 1)):
        v.poke(n, x)
    v.poke('zc', z & 255, z >> 8); v.poke(OCC + z, 1)


def route(port):
    """Aamun reitti ei muutu rakentamisesta, hirviöt kulkevat sitä ja kääntyvät tonttujen kimppuun vasta syystä."""
    v = boot(port); v.wait_frames(90)
    m = v.peek(MAP, 920); w = [i for i in path_cells(v) if m[i] >= 16]
    check('reitti kiertää kivet, kun kierto on halvempi', not w, w)
    clear(v); v.wait_frames(90)
    p = path_cells(v); rt = v.peek(0xC400, 920); s = v.peekw(v.addr('SPC') + 2 * v.peek('spord')[0])
    check('reitti portilta keskelle', len(p) >= 15 and 460 in p and rt[460] == 0, len(p))
    order = sorted(p, key=lambda i: -rt[i]); mid = order[len(order) // 3]
    v.poke(MAP + mid, SPIKE); v.poke(HP + mid, 3)
    wall = order[len(order) // 2]; v.poke(MAP + wall, BLOCK); v.poke(HP + wall, 6)
    v.setpl(0, 'px', 20, 0, 150)
    v.joy(U); v.wait_frames(30); v.joy(0); v.wait_frames(60)
    check('rakentaminen ja kävely eivät siirrä reittiä', path_cells(v) == p)
    far = 21 * 40 + 1 if s % 40 > 20 or s // 40 < 11 else 40 + 38  # tonttu kauas reitistä
    def hide():
        v.setpl(0, 'px', (far % 40 * 8 + 4) & 255, far % 40 * 8 >> 8, far // 40 * 8 + 4); v.setpl(0, 'php', 100)
    hide(); v.poke('day_t', 2, 0); v.wait_frames(60); v.poke('to_spawn', 200); v.poke('spawn_t', 250)
    check('yöllä reitti on piilossa', path_cells(v) == p and not any(v.peek(0xC050 + i)[0] == 69 for i in order[:8]))
    one(v, order[0]); v.poke('zh', 50); seen = []; hurt = False  # kestää piikkiaskeleen
    for _ in range(400):
        v.wait_frames(6); v.poke('spawn_t', 250); hide()
        if not v.peek('nz')[0]:
            break
        if not v.peek('zr')[0]:  # jahti alkoi: askel on jo tontun suuntaan
            break
        hurt |= v.peek('zh')[0] == 45; seen.append(v.peekw('zc')); v.poke('zh', 50)
    check('hirviö kulkee piirrettyä reittiä loppuun', set(seen) <= p and len(set(seen)) >= len(p) - 3 and rt[seen[-1]] <= 2, (sorted(set(seen) - p), len(set(seen)), len(p)))
    check('piikit ja seinä reitillä osuivat', v.peek(HP + mid)[0] == 3 and hurt and v.peek(MAP + wall)[0] == RUBBLE, (v.peek(HP + mid), v.peek(MAP + wall)))
    check('perillä alkaa jahti', v.peek('zr')[0] == 0)
    # reitin vierelle joutunut hirviö ja aamun jälkeen rakennettu este: ei saa jäädä kulkemaan edestakaisin
    c = next(i for i in range(920) if 12 < rt[i] < 200 and not any(i + k in p for k in (-40, 40, -1, 1)) and i not in p)
    for k in (-40, 40, -1, 1):
        if rt[c + k] < rt[c] and v.peek(MAP + c + k)[0] < 16:
            v.poke(MAP + c + k, BLOCK); v.poke(HP + c + k, 250)
    hide(); one(v, c); v.wait_frames(20)
    check('este reitin vierellä: jahtiin eikä edestakaisin', v.peek('zr')[0] == 0, c)
    v.poke(MAP + 40, *([20] + [0] * 38 + [20]) * 21)
    # reittiläinen ja jahtaaja nokakkain umpikäytävässä: kumpikaan ei saa jäädä odottamaan ikuisesti
    def two(a, b):
        one(v, a); v.poke(v.addr('zlist') + 1, 1); v.poke('nz', 2); v.poke(OCC + b, 2)
        for n, x in (('zt', 0), ('zh', 5), ('ztm', 1), ('zx', b % 40), ('zy', b // 40), ('zr', 0)):
            v.poke(v.addr(n) + 1, x)
        v.poke(v.addr('zc') + 2, b & 255, b >> 8)
    hide(); s = next(i for i in p if 8 < rt[i] < 250); t = next(s + k for k in (-40, 40, -1, 1) if s + k in p and rt[s + k] < rt[s])
    m0 = v.peek(MAP, 920)
    for q in (s, t):
        for k in (-40, 40, -1, 1):
            if q + k not in p and m0[q + k] != 20:
                v.poke(MAP + q + k, 20)
    two(s, t); v.poke('to_spawn', 200); v.poke('spawn_t', 250); v.wait_frames(60)
    check('nokakkain: reittiläinenkin jahtiin', v.peek('zr')[0] == 0)
    v.poke(OCC + v.peekw(v.addr('zc') + 2), 0)
    v.poke(MAP, *m0)
    def alone(x, y, dx, dy, d, gun, name, hunts):
        """tonttu (x, y), hirviö siirtymän päässä paikallaan, laukaus suuntaan d"""
        v.setpl(0, 'gun', gun); v.setpl(0, 'heat', 0, 0, 0); stand(v, d, x, y)
        one(v, (y + dy) * 40 + x + dx); v.poke('ztm', 200)
        v.joy(F); v.wait_frames(3); v.joy(0); v.wait_frames(2)
        check(name, (v.peek('zr')[0] == 0) == hunts and v.peek('nz')[0] == 1, v.peek('zh'))
    alone(8, 11, 10, 0, R, 0, 'osuma: jahtiin', True)
    alone(8, 11, 10, 1, R, 0, 'läheltä piti: jahtiin', True)
    alone(8, 11, 10, 3, R, 0, 'kaukaa ohi: jatkaa reittiä', False)
    alone(8, 11, -5, 0, R, 0, 'selän takana: jatkaa reittiä', False)
    alone(8, 5, 8, 7, R | D, 0, 'läheltä piti vinottain: jahtiin', True)
    alone(8, 11, 6, 4, R, 1, 'haulikon hajonta: jahtiin', True)
    c = stand(v, R, 8, 11); v.poke(MAP + c + 8, BLOCK); v.poke(HP + c + 8, 120); v.setpl(0, 'px', 60, 0); v.wait_frames(120)
    one(v, c + 9); v.poke('zr', 0); v.wait_frames(90)
    check('jahtaava hirviö kiertää yksinäisen seinän', v.peek(HP + c + 8)[0] == 120 and v.peek('zx')[0] < 15, (v.peek(HP + c + 8), v.peek('zx')))
    v.poke(MAP + c + 8, 0); v.setpl(0, 'php', 100)
    for dist, near in ((9, False), (5, True)):
        stand(v, R, 8, 11); one(v, 11 * 40 + 8 + dist); v.wait_frames(3)
        check('tonttu %d ruudun päässä: %s' % (dist, 'jahtiin' if near else 'jatkaa'), (v.peek('zr')[0] == 0) == near)
    v.quit()


def flood(m):
    seen, st = {460}, [460]
    while st:
        c = st.pop()
        for k in (-40, 40, -1, 1):
            if c + k not in seen and m[c + k] < 16:
                seen.add(c + k); st.append(c + k)
    return seen


def boxin(port):
    v = boot(port); maps = set()
    sealed = 0; t0 = time.time()
    while time.time() - t0 < 16 or (len(maps) < 9 and time.time() - t0 < 60):  # uusia kenttiä: kaikista luolista pääsee tontun luo ilman särkemistä
        m = v.peek(MAP, 920); sp = v.peek('SPC', 8); see = flood(m); maps.add(bytes(m))
        sealed += any(sp[2 * i] | sp[2 * i + 1] << 8 not in see for i in range(4))
        v.poke('phase', 4); v.poke('day_t', 200, 0); v.joy(0); v.wait_frames(3)
        v.joy(16); v.wait_frames(6); v.joy(0); v.wait_frames(3)
    check('kivet eivät sulje luolia (%d kenttää)' % len(maps), not sealed and len(maps) > 8, sealed)
    v.poke('dbg_mode', 2)
    # pelaaja muuraa luolan umpeen kolminkertaisella seinällä: hirviöt tulevat silti
    nosleigh(v); sp = v.peek('SPC', 8); s = [sp[2 * i] | sp[2 * i + 1] << 8 for i in range(4)][v.peek('spord')[0]]
    m = v.peek(MAP, 920); box = [c for c in range(920) if m[c] < 16 and 0 < abs(c % 40 - s % 40) + abs(c // 40 - s // 40) <= 3 and c != s]
    for c in box:
        v.poke(MAP + c, BLOCK); v.poke(HP + c, 120)
    v.wait_frames(150); v.poke('day_t', 2, 0); hit = False; t0 = time.time()
    while time.time() - t0 < 30 and not hit:
        v.wait_frames(50); hit = v.pl(0, 'php') < 100 or v.peek('phase')[0] == 3
    check('muurattu luola: hirviöt murtautuvat tontun luo', hit, (len(box), sum(x == BLOCK for x in v.peek(MAP, 920)), 'vaihe/yö/elossa/tulossa', [v.peek(q)[0] for q in ('phase', 'night', 'nz', 'to_spawn')], 'päivää', v.peekw('day_t'), min(v.peek(HP + c)[0] for c in box)))
    check('C-pino pysyy poissa muuttujista', v.peek(v.L['sp'] if 'sp' in v.L else 2, 2)[1] in (0xBF, 0xC0))
    v.quit()


def giant(port):
    """Suurkrampus: 2x2 ruutua, repii seinät tieltään, heittää ne, kuolee valoihin."""
    v = boot(port); clear(v); v.poke('spord', 1, 3, 0, 2)
    D = v.addr('dif')
    v.poke(D, 200, 0, 60, 0, 60, 0, 99, 1, 0)  # yö 1: yksi Suurkrampus
    v.poke('day_t', 2, 0); v.wait_frames(30); v.poke('gi_t', 1); v.setpl(0, 'px', 60, 0, 92)
    for _ in range(40):
        v.wait_frames(10)
        if v.peek('nz')[0]: break
    v.poke('to_spawn', 200); v.poke('spawn_t', 250)
    Z = lambda n: v.peek(n)[0]
    c = v.peekw('zc'); o = v.peek(OCC, 920)
    check('Suurkrampus syntyy 2x2 ruutuun', Z('zt') == 4 and [i for i in range(920) if o[i]] == [c, c + 1, c + 40, c + 41], (Z('zt'), c % 40, c // 40))
    v.shot(SC + 'p_jatti1.png')
    check('neljä eri merkkiä', [v.peek(0xC050 + c + q)[0] for q in (0, 1, 40, 41)] in ([141, 142, 143, 252], [141, 142, 253, 254]))
    # seinä tielle (koko pystyrivi) ja kivi: Suurkrampus repii ne ja jatkaa
    for y in range(1, 22):
        v.poke(MAP + y * 40 + 30, BLOCK); v.poke(HP + y * 40 + 30, 120)
    v.poke('flow_dirty', 1)
    flew = False; hit = False; walls = 0; shot = False
    for _ in range(300):
        v.wait_frames(5); v.poke('spawn_t', 250)
        if v.peek('rk_on')[0]:
            flew = True
            if not shot and v.peek('pr_t')[0] in range(8, 18): v.shot(SC + 'p_jatti2.png'); shot = True
        if v.pl(0, 'php') < 100: hit = True
        v.setpl(0, 'php', 100)
        m = v.peek(MAP, 920); walls = sum(m[y * 40 + 30] != BLOCK for y in range(1, 22))
        if v.peekw('zc') % 40 < 26 and flew and hit: break
    check('Suurkrampus repi seinän ja tuli läpi', walls >= 2 and v.peekw('zc') % 40 < 29, (walls, v.peekw('zc') % 40))
    check('Suurkrampus heitti seinän, osuma satutti', flew and hit)
    v.wait_frames(40); v.poke('zh', 30)
    c = v.peekw('zc'); o = v.peek(OCC, 920)
    check('varaukset pysyvät 2x2 ruudussa', [i for i in range(920) if o[i]] == [c, c + 1, c + 40, c + 41], [i for i in range(920) if o[i]])
    v.setpl(0, 'px', 60, 0, 92); v.poke('ztm', 200); k = v.peekw('kills')
    v.poke('exq_c', (c + 80) & 255, (c + 80) >> 8)
    v.poke('exq_t', 1); v.poke('exq_r', 3); v.poke('exq_o', 1); v.poke('nexq', 1); v.wait_frames(6)
    check('valokuusen räjähdys kaataa Suurkrampuksen', v.peek('nz')[0] == 0 and v.peekw('kills') == k + 1 and not any(v.peek(OCC, 920)), v.peek('nz'))
    # pieni hirviö tiellä: Suurkrampus tunkee ohi vaihtamalla paikkaa, varaukset pysyvät ehjinä
    v.poke(MAP + 40, *([20] + [0] * 38 + [20]) * 21); v.setpl(0, 'php', 100); v.setpl(0, 'px', 28, 0, 92)
    for i, (ty, c, tm) in enumerate(((4, 470, 1), (0, 469, 250), (0, 509, 250))):
        for q, x in (('zt', ty), ('zh', 30), ('ztm', tm), ('zfc', 0), ('zr', 0), ('zlist', i), ('zx', c % 40), ('zy', c // 40)): v.poke(v.addr(q) + i, x)
        v.poke(v.addr('zc') + 2 * i, c & 255, c >> 8); v.poke(OCC + c, i + 1)
    v.poke(OCC + 471, 1); v.poke(OCC + 510, 1, 1); v.poke('nz', 3); v.poke('flow_dirty', 1); v.wait_frames(3)
    o = v.peek(OCC, 920); got = sorted((i, x) for i, x in enumerate(o) if x)
    check('Suurkrampus tunkee pienten ohi', got == [(469, 1), (470, 1), (471, 2), (509, 1), (510, 1), (511, 3)], got)
    v.poke('nz', 0); v.poke(OCC, *[0] * 920); v.poke(v.addr('zt'), *[255] * 36)
    # keskitetty tuli: pyssy kaataa Suurkrampuksen ennen kuin se ehtii iholle; suuliekki on lyhyt
    v.poke('zt', 4); v.poke('zh', 30); v.poke('ztm', 1); v.poke('zfc', 0); v.poke('zr', 0); v.poke('zlist', 0); v.poke('zx', 20); v.poke('zy', 11)
    v.poke(MAP + 40, *([20] + [0] * 38 + [20]) * 21); v.poke('dbg_cmd', 1)
    v.poke('zc', 460 & 255, 460 >> 8); v.poke(OCC + 460, 1, 1); v.poke(OCC + 500, 1, 1); v.poke('nz', 1)
    v.setpl(0, 'px', 68, 0, 92); v.setpl(0, 'php', 100); v.setpl(0, 'gun', 0); v.setpl(0, 'heat', 0, 0, 0)
    v.joy(R); v.wait_frames(2); v.joy(F); n = 0; yel = run = 0
    while v.peek('nz')[0] and n < 500:
        k = 1 if n < 24 else 8
        v.wait_frames(k); n += k; v.poke('spawn_t', 250)
        run = run + 1 if k == 1 and v.peek(0xD027)[0] & 15 == 7 else 0; yel = max(yel, run)
    v.joy(0)
    check('keskitetty tuli kaataa Suurkrampuksen', n < 400 and v.pl(0, 'php') == 100, 'ruutuja %d, hp %d' % (n, v.pl(0, 'php')))
    check('suuliekki korkeintaan 2 ruutua', 0 < yel <= 2, yel)
    v.quit()


def spikes(port):
    """Ruumiit täyttävät piikkikuopan: kolmen jälkeen siitä kävellään yli. Suurkrampus tallaa sen kerralla."""
    v = boot(port); clear(v); v.wait_frames(90)
    p = path_cells(v); rt = v.peek(0xC400, 920); order = sorted(p, key=lambda i: -rt[i])
    prev, mid = order[len(order) // 3 - 1:len(order) // 3 + 1]
    v.poke(MAP + mid, SPIKE); v.poke(HP + mid, 3)
    far = 21 * 40 + 1 if order[0] % 40 > 20 or order[0] // 40 < 11 else 40 + 38
    v.setpl(0, 'px', (far % 40 * 8 + 4) & 255, far % 40 * 8 >> 8, far // 40 * 8 + 4)
    v.poke('day_t', 2, 0); v.wait_frames(60); v.poke('to_spawn', 200); v.poke('spawn_t', 250)
    log = []
    for i in range(4):
        one(v, prev); v.wait_frames(12); v.poke('spawn_t', 250); v.setpl(0, 'php', 100)
        log.append((v.peek('nz')[0], v.peek(MAP + mid)[0], v.peek(HP + mid)[0]))
        v.wait_frames(20)
        if i in (0, 1, 2): v.shot(SC + 'p_piikit%d.png' % i)
    check('kolme ruumista täyttää piikit, neljäs kävelee yli', log == [(0, SPIKE, 2), (0, SPIKE, 1), (0, RUBBLE, 1), (1, RUBBLE, 1)], log)
    v.sync(); v.poke(OCC, *[0] * 920); v.poke(v.addr('zt'), *[255] * 36); v.poke('nz', 0)
    v.poke(MAP + 40, *([20] + [0] * 38 + [20]) * 21); ring = (430, 431, 469, 509, 472, 512, 550, 551)
    for c in ring: v.poke(MAP + c, SPIKE); v.poke(HP + c, 3)
    for q, x in (('zt', 4), ('zh', 30), ('ztm', 1), ('zfc', 0), ('zr', 0), ('zlist', 0), ('zx', 30), ('zy', 11)): v.poke(q, x)
    v.poke('zc', 470 & 255, 470 >> 8); v.poke(OCC + 470, 1, 1); v.poke(OCC + 510, 1, 1); v.poke('nz', 1)
    v.setpl(0, 'px', 28, 0, 92); v.setpl(0, 'php', 100); v.poke('flow_dirty', 1); v.wait_frames(6)
    check('Suurkrampus tallaa piikit', sum(v.peek(MAP + c)[0] == RUBBLE for c in ring) == 2 and v.peek('zh')[0] == 20, (v.peek('zh'), v.peekw('zc')))
    v.quit()


def quad(port):
    """Neljä pelaajaa testiohjauksella: vuororuuduista huolimatta sama vauhti, tulinopeus ja jäähdytys kuin yksin,
    lyhyt painallus ei katoa, kaatunut herää, spritet eivät sekoitu."""
    def lanes(v, n):  # jokainen omalle rivilleen kentän vasempaan laitaan
        for p in range(n):
            v.setpl(p, 'px', 28, 0, (3 + 4 * p) * 8 + 4); v.setpl(p, 'heat', 0, 0, 0); v.setpl(p, 'php', 100)
        v.wait_frames(4)
    def drive(n, prt):
        """Matka, laukaukset ja kuumuus samalla ohjauksella; n pelaajaa"""
        v = boot(prt, [16] * n + [0] * (4 - n)); clear(v); r = {}
        lanes(v, n); x0 = [v.pl(p, 'px', True) for p in range(n)]
        v.joy(*[R] * n); v.wait_frames(80); v.joy(*[0] * n); v.wait_frames(2)
        r['matka'] = [v.pl(p, 'px', True) - x for p, x in enumerate(x0)]
        lanes(v, n); x0 = [(v.pl(p, 'px', True), v.pl(p, 'py')) for p in range(n)]
        v.joy(*[R | D] * n); v.wait_frames(16); v.joy(*[0] * n); v.wait_frames(2)
        r['vino'] = [(v.pl(p, 'px', True) - x, v.pl(p, 'py') - y) for p, (x, y) in enumerate(x0)]
        v.poke('day_t', 2, 0); v.wait_frames(8); v.poke('to_spawn', 200); v.poke('spawn_t', 250)
        for g, t in ((0, 42), (2, 40), (1, 36)):
            lanes(v, n); v.poke('spawn_t', 250)
            for p in range(n): v.setpl(p, 'gun', g)
            v.wait_frames(20); v.joy(*[F] * n); v.wait_frames(t)
            r['kuumuus %d' % g] = [v.pl(p, 'heat') for p in range(n)]
            v.joy(*[0] * n); v.wait_frames(80)
        for p in range(n): v.setpl(p, 'gun', 0); v.setpl(p, 'heat', 90, 1); v.setpl(p, 'pinv', 40)
        v.wait_frames(30); v.poke('spawn_t', 250)
        r['jäähtyy'] = [v.pl(p, 'heat') for p in range(n)]; r['suoja'] = [v.pl(p, 'pinv') for p in range(n)]
        return v, r
    w, one = drive(1, port); w.quit()
    v, four = drive(4, port + 100)
    for k, tol in (('matka', 3), ('kuumuus 0', 16), ('kuumuus 2', 11), ('kuumuus 1', 23), ('jäähtyy', 2), ('suoja', 2)):
        check('neljä kuin yksi: ' + k, all(abs(x - one[k][0]) <= tol for x in four[k]), (one[k], four[k]))
    check('neljä kuin yksi: vino', all(abs(a - b) <= 3 for x in four['vino'] for a, b in zip(x, one['vino'][0])), (one['vino'], four['vino']))
    # tulinopeus tasan: kuluuko 210 ruudussa yhtä monta laukausta (30 kpl); laukaus näkyy kuumuuden nousuna
    v.poke('spawn_t', 250); lanes(v, 4); v.wait_frames(20); n = [0] * 4; last = [0] * 4; v.joy(F, F, F, F)
    for i in range(140):
        v.wait_frames(1); h = [v.pl(p, 'heat') for p in range(4)]
        n = [a + (y > x) for a, x, y in zip(n, last, h)]; last = h
        if i % 10 == 9:
            v.poke('spawn_t', 250); last = [5] * 4
            for p in range(4): v.setpl(p, 'heat', 5)
    check('pyssy ampuu joka 7. ruutu', all(19 <= x <= 21 for x in n), n); v.joy(0, 0, 0, 0); v.wait_frames(80)
    lost = []
    for i in range(4):  # yhden ruudun painallus kummassakin vuorossa
        lanes(v, 4); v.poke('spawn_t', 250); v.wait_frames(20 + i)
        v.joy(F, F, F, F); v.wait_frames(1); v.joy(0, 0, 0, 0); v.wait_frames(2)
        lost += [(i, p) for p in range(4) if not v.pl(p, 'heat')]
        v.wait_frames(40)
    check('ruudun mittainen painallus ampuu aina', not lost, lost)
    check('neljä spriteä, kohderuudut poissa', v.peek(0xD015)[0] & 15 == 15 and v.peek(0xD01C)[0] & 15 == 15, (hex(v.peek(0xD015)[0]), hex(v.peek(0xD01C)[0])))
    check('pelaajien kuvat', all(128 <= k <= 135 for k in v.peek(0xC3F8, 4)), v.peek(0xC3F8, 4))
    pc = [cell(v, p) for p in range(4)]
    v.poke('flow_dirty', 1); v.wait_frames(150); v.poke('spawn_t', 250)
    c = v.peekw('flow_cur'); check('polkuhaku lähtee jokaisesta pelaajasta', [v.peek(c + q)[0] for q in pc] == [0] * 4, [v.peek(c + q)[0] for q in pc])
    fl = v.peek(FL, 920); box = {q for p in range(4) for q in struct.unpack('<4H', bytes(v.peek(v._pladdr(p, 'pbox'), 8)))}
    check('rungot merkitty', {i for i, f in enumerate(fl) if f & 64} == box, box)
    v.setpl(2, 'php', 0); v.wait_frames(4)
    check('pelaaja 3 kaatuu, muut jatkavat', [v.pl(p, 'on') for p in range(4)] == [1, 1, 2, 1] and v.peek('nalive')[0] == 3 and not v.peek(0xD015)[0] & 4)
    v.setpl(0, 'php', 0); v.setpl(1, 'php', 0); v.wait_frames(4)
    check('yksin pystyssä: peli jatkuu', v.peek('phase')[0] == 2 and v.peek('nalive')[0] == 1 and not v.peek('quad')[0])
    v.poke('to_spawn', 0); v.wait_frames(10)
    check('aamulla kaikki pystyssä', [v.pl(p, 'on') for p in range(4)] == [1] * 4 and [v.pl(p, 'php') for p in range(3)] == [50] * 3 and v.peek('quad')[0] == 1, [v.pl(p, 'php') for p in range(4)])
    check('kaikki eri ruuduissa', len({cell(v, p) for p in range(4)}) == 4)
    while v.peek('sl_st')[0] != 2: v.wait_frames(20)
    for p in range(4): v.setpl(p, 'px', 188, 0, 88)  # kaikki lavalle: jokainen saa lapion
    v.wait_frames(150)
    check('lapio kaikille', [v.pl(p, 'item') for p in range(4)] == [1] * 4, [v.pl(p, 'item') for p in range(4)])
    v.shot(SC + 'p_nelja.png')
    def row(y): return ''.join(chr(c + 64) if 0 < c < 32 else chr(c) if 32 <= c < 64 else '~' for c in v.peek(0xC000 + 40 * y, 40))
    check('tilarivi: jokaisella oma palsta', [row(0)[10 * p] for p in range(4)] == list('1234') and [v.peek(0xC000 + 10 * p + 1)[0] for p in range(4)] == [244] * 4, row(0))
    for p in range(4): v.setpl(p, 'px', 60, 0, (3 + 4 * p) * 8 + 4); v.poke(MAP + (3 + 4 * p) * 40 + 6, *[0] * 6)
    v.joy(R, R, R, R); v.wait_frames(6); v.joy(0, 0, 0, 0)
    while v.peek('frame')[0] & 31 != 4: v.wait_frames(1)
    cu = [v.peekw(v.addr('curc') + 2 * p) for p in range(4)]
    check('kohdemerkit pelaajien edessä', all(c == cell(v, p) + 1 and v.peek(0xC050 + c)[0] == 39 and v.peek(0xD850 + c)[0] & 15 == 5 for p, c in enumerate(cu)), (cu, [cell(v, p) for p in range(4)]))
    v.shot(SC + 'p_nelja2.png')
    ic = v.peek(0xC800 + 39 * 8, 32); v.wait_frames(40)
    check('lumisade ei koske kohdemerkkeihin', v.peek(0xC800 + 39 * 8, 32) == ic and ic[:2] == [0x3C, 0x24], ic)
    for p in range(4): v.setpl(p, 'item', 0)
    v.wait_frames(4); check('merkit pois tavaran mukana', not any(39 <= c <= 42 for c in v.peek(0xC050, 920)))
    v.poke('day_t', 2180 & 255, 2180 >> 8); v.poke('sl_item', 4); v.poke('sl_t', 90, 0); v.poke('ngift', 0)  # päivän viimeinen reki; seuraava kutsu vasta 290 ruudun päästä
    v.wait_frames(25); v.shot(SC + 'p_nelja3.png')
    check('lahja lentää neljänkin aikana', v.peek('pr_n')[0] == 3 and v.peek('pr_t')[0] and v.peek(0xD015)[0] & 0xFF == 0xFF and v.peek(0xC3FF)[0] == 152, (v.peek('pr_n'), v.peek('pr_t'), v.peek(0xD015)))
    v.wait_frames(85); v.shot(SC + 'p_nelja4.png'); check('neljä lahjaa, reki lentää', v.peek('ngift')[0] == 4 and v.peek('sl_st')[0] == 3 and v.peek(0xD01C)[0] == 0xFF and v.peek(0xC3F8, 8)[4:] in ([149, 149, 151, 153], [150, 150, 151, 153]), (v.peek('ngift'), v.peek(0xC3F8, 8)))
    for p in range(4): v.setpl(p, 'php', 0)
    v.wait_frames(5); check('kaikki kaatuivat', v.peek('phase')[0] == 3)
    v.wait_frames(170); v.joy(0, 0, 0, F); v.wait_frames(1); v.go(); time.sleep(1.5); v.joy(0, 0, 0, 0); v.wait_frames(3)
    check('pelaajan 4 tuli aloittaa uuden pelin kaikille', v.peek('phase')[0] == 1 and [v.pl(p, 'on') for p in range(4)] == [1] * 4)
    v.quit()
    v = boot(port + 100, (16, 0, 0, 0)); clear(v)  # liittyminen kesken pelin
    v.joy(0, 0, F, 0); v.wait_frames(2); v.joy(0, 0, 0, F); v.wait_frames(1); v.joy(0, 0, 0, 0); v.wait_frames(2)
    check('pelaajat 3 ja 4 liittyvät', [v.pl(p, 'on') for p in range(4)] == [1, 0, 1, 1], [v.pl(p, 'on') for p in range(4)])
    v.quit()


def crew(port):
    """Pelaajamäärän päivä ja yöt: suunnitteluaika, päivän pituus, rajallinen lasti, uudet lajit yö kerrallaan, aamun apu, ei karkkikeppejä."""
    v = boot(port, (16, 16, 16, 16)); v.wait_frames(3)
    d0 = v.peekw('day_t'); check('neljän päivä on 2510 ruutua', 2480 <= d0 <= 2510, d0)
    seen, pieces = [], {}
    for p in range(4): v.setpl(p, 'px', 188, 0, 88)  # kaikki lavalla: jokainen uusi tavara lähtee heti
    while v.peek('phase')[0] == 1:
        v.wait_frames(4); st, it = v.peek('sl_st')[0], v.peek('sl_item')[0]
        if st == 2:
            if it not in seen: seen.append(it); check('reki %d laskeutuu' % it, abs(2510 - v.peekw('day_t') - (300, 680, 1210, 1755)[it - 1]) <= 6, 2510 - v.peekw('day_t'))
            if it > 1:
                for p in range(4):
                    if v.pl(p, 'item') == it: pieces[it] = pieces.get(it, 0) + 1; give(v, p, 0)
        if it == 4 and st == 3: break
    check('lastit järjestyksessä', seen == [1, 2, 3, 4], seen)
    check('piikkejä noin 11, seiniä noin 9', 10 <= pieces[2] <= 13 and 8 <= pieces[3] <= 11, pieces)
    t = v.peekw('day_t'); check('viimeisen reen jälkeen 10 s', 480 <= t <= 500, t)
    kinds = {}
    for n in range(1, 5):
        v.poke('night', n - 1); v.poke('day_t', 1, 0); v.poke('phase', 1); v.wait_frames(3)
        check('yön %d hirviömäärä' % n, v.peek('to_spawn')[0] == 12 + 28 * n, v.peek('to_spawn'))
        v.poke('gi_n', 0); ks = set()
        for _ in range(60):
            for p in range(4): v.setpl(p, 'php', 100)
            v.poke('spawn_int', 2); v.wait_frames(12); nz = v.peek('nz')[0]
            z = v.peek('zlist', nz) if nz else []; zt = v.peek('zt', 36); ks |= {zt[i] for i in z}
            if nz > 20:  # tilaa uusille: kentän hirviöt pois
                for i in range(36): v.poke(v.addr('zt') + i, 255)
                v.poke('nz', 0); v.poke('dbg_cmd', 1)
                for y in range(23): v.poke(OCC + y * 40, *[0] * 40)  # koko kenttä kerralla olisi monitorille liian pitkä rivi
                v.poke('to_spawn', 100)
        kinds[n] = ks
    check('kaadetuista ei jää mitään poimittavaa', not any(f & 4 for f in v.peek(FL, 920)))
    check('yönä 1 vain krampuksia', kinds[1] == {0}, kinds)
    check('yönä 2 lisäksi tontut ja lumiukot', kinds[2] == {0, 1, 3}, kinds)
    check('yöstä 3 myös peikot', kinds[3] == {0, 1, 2, 3}, kinds)
    v.quit()
    for np, day in ((1, 3590), (2, 3230), (3, 2870)):
        v = boot(port + 100 * np, [16] * np); v.wait_frames(3)
        d0 = v.peekw('day_t'); check('%d pelaajan päivä' % np, day - 60 <= d0 <= day, d0)
        if np == 1:  # muut mukaan ennen ensimmäistä rekeä: päivä vaihtuu neljän päiväksi, myöhemmin ei
            for p, d in ((1, 3230), (2, 2870), (3, 2510)):
                e = v.peekw('day_t'); v.joy(*[16 * (q == p) for q in range(4)]); v.wait_frames(3); v.joy(0, 0, 0, 0); v.wait_frames(3)
                check('%d. liittyi, päivä on uuden porukan' % (p + 1), abs((d + 360 - e) - (d - v.peekw('day_t'))) <= 8 and v.peek('crew')[0] == p, (e, v.peekw('day_t')))
        if np == 2:
            while not v.peek('sl_st')[0]: v.wait_frames(10)
            v.joy(0, 0, 16, 0); v.wait_frames(3); check('reen jälkeen liittynyt ei vaihda päivää', v.pl(2, 'on') == 1 and v.peek('crew')[0] == 1)
            v.joy(0, 0, 0, 0)
        for n, h in ((3, 40), (7, 40)) if np == 3 else ():  # aamun apu on joka yö sama
            v.poke('night', n - 1); v.poke('phase', 1); v.poke('day_t', 1, 0); v.wait_frames(3)
            v.setpl(0, 'php', 30); v.setpl(1, 'php', 0); v.wait_frames(5); v.poke('to_spawn', 0); v.wait_frames(30)
            check('aamu %d: +%d, kaatunut %d' % (n, h, 50), (v.pl(0, 'php'), v.pl(1, 'php')) == (30 + h, 50), (v.pl(0, 'php'), v.pl(1, 'php')))
        v.quit()


T = dict(crew=crew, adapter=adapter, quad=quad, giant=giant,spikes=spikes,  boxin=boxin, ports=ports, cargo=cargo, tools=tools, coop=coop, guns=guns, combo=combo, route=route)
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
