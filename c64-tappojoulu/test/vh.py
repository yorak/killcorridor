"""VICE-testiajuri: käynnistää x64sc:n etämonitorilla ja ohjaa peliä muistin kautta."""
import os, re, socket, subprocess, time

HERE = os.path.dirname(os.path.abspath(__file__))


def labels(path):
    d = {}
    for line in open(path):
        p = line.split()
        if len(p) == 3 and p[0] == 'al':
            d[p[2].lstrip('.')] = int(p[1], 16)
    # main.c:n taulukot C-pinon alla ovat makroja, joten niillä ei ole nimeä käännöksessä
    for k, n in enumerate(('zt', 'zh', 'zch', 'zfr', 'zfc', 'zx', 'zy', 'zr')):
        d.setdefault('_' + n, 0xBC80 + 36 * k)
    for n, x in (('litc', 0xBDA0), ('litt', 0xBDB8), ('exq_c', 0xBDC4), ('exq_t', 0xBDDC), ('exq_r', 0xBDE8), ('exq_o', 0xBDF4)):
        d.setdefault('_' + n, x)
    return d


class Vice:
    def __init__(self, prg, port=6510, warp=True, extra=()):
        self.port = port
        args = ['x64sc', '-silent', '-sounddev', 'dummy', '-remotemonitor',
                '-remotemonitoraddress', 'ip4://127.0.0.1:%d' % port,
                '-autostart', prg, '-autostartprgmode', '1']
        if warp:
            args.append('-warp')
        args += list(extra)
        env = dict(os.environ, DISPLAY=':99')
        self.p = subprocess.Popen(args, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env)
        self.s = None
        self.synced = False
        for _ in range(100):
            try:
                self.s = socket.create_connection(('127.0.0.1', port), timeout=5)
                break
            except OSError:
                time.sleep(0.1)
        assert self.s, 'monitor ei vastaa'
        self.s.sendall(b'\n')
        self._read_prompt()
        self.L = labels(prg.replace('.prg', '.lbl'))
        self.inmon = True

    def _read_prompt(self, need=None, quiet=0.015):
        buf = b''
        self.s.settimeout(quiet)
        t0 = time.time()
        while True:
            try:
                ch = self.s.recv(65536)
                if not ch:
                    raise EOFError
                buf += ch
                continue
            except socket.timeout:
                pass
            ok = re.search(rb'\(C:\$[0-9a-f]{4}\) $', buf)
            if ok and (need is None or need in buf):
                return buf.decode('latin1')
            if time.time() - t0 > 40:
                raise TimeoutError(buf[-200:])

    def cmd(self, c, need=None):
        self.s.sendall((c + '\n').encode())
        self.inmon = True
        return self._read_prompt(need)

    def go(self):
        if self.inmon:
            self.synced = False
            self.s.sendall(b'x\n')
            self.inmon = False

    def addr(self, a):
        return self.L['_' + a] if isinstance(a, str) else a

    def peek(self, a, n=1):
        a = self.addr(a)
        out = self.cmd('m %04x %04x' % (a, a + n - 1), need=(b'>C:%04x' % a))
        vals = []
        on = False
        for line in out.splitlines():
            m = re.search(r'>C:([0-9a-f]{4})  ((?:[0-9a-f]{2} {1,2})+)', line)
            if m:
                if int(m.group(1), 16) == a:
                    on = True
                if on:
                    vals += [int(x, 16) for x in m.group(2).split()]
        return vals[:n]

    def peekw(self, a):
        v = self.peek(a, 2)
        return v[0] | v[1] << 8

    def poke(self, a, *vals):
        a = self.addr(a)
        self.cmd('> %04x %s' % (a, ' '.join('%02x' % v for v in vals)))

    def frames(self):
        return self.peekw('dbg_frames')

    def wait_frames(self, n):
        """Ajaa tasan n ruutua: pysäytys ruudun alkuun n:nnellä kerralla (warp ei pääse karkaamaan)."""
        if not self.synced:
            self.sync()
        a = self.addr('read_sticks')
        k = re.search(r'BREAK: (\d+)', self.cmd('break exec %04x' % a, need=b'BREAK')).group(1)
        if n > 1:
            self.cmd('ignore %s $%x' % (k, n - 1))
        self.cmd('x', need=b'Stop on')
        self.cmd('delete ' + k)
        self.synced = True

    def joy(self, *bits):
        """Ohjainten bitit pelaajasta 1 alkaen; muiden ohjaimet pysyvät ennallaan (vaatii dbg_mode=1)."""
        self.poke('dbg_joy', *bits)

    def _pladdr(self, p, f):
        # monitori voi pysäyttää pelin kesken pelaajien vaihdon: aja ruudun alkuun, jossa pl = pelaaja 1
        if not self.synced:
            self.sync()
        return (self.addr('pn') + (p - 1) * PLSIZE if p else self.addr('pl')) + PL[f]

    def sync(self):
        self.cmd('until %04x' % self.addr('read_sticks'), need=b'%04x' % self.addr('read_sticks'))
        self.synced = True

    def pl(self, p, f, w=False):
        """Lukee pelaajan p (0-3) kentän f."""
        a = self._pladdr(p, f)
        return self.peekw(a) if w else self.peek(a)[0]

    def setpl(self, p, f, *vals):
        self.poke(self._pladdr(p, f), *vals)

    def start(self, joy=(16, 0), seed=None):
        """Otsikosta peliin painamalla tulta annetuilla ohjaimilla."""
        for _ in range(40):
            # kuormitetulla koneella lataus voi olla kesken: kirjoitetaan ja painetaan uudelleen
            self.poke('dbg_mode', 1)
            if seed is not None:
                self.poke('dbg_seed', seed & 255, seed >> 8)
            self.joy(0, 0, 0, 0); self.go(); time.sleep(0.4)
            self.joy(*joy); self.go(); time.sleep(0.05)
            for _ in range(8):
                if self.peek('phase')[0] == 1:
                    self.joy(0, 0, 0, 0)
                    return
                self.go(); time.sleep(0.05)
        raise SystemExit('peli ei alkanut')

    def shot(self, path):
        self.cmd('screenshot "%s" 2' % path)

    def quit(self):
        try:
            self.cmd('quit')
        except Exception:
            pass
        try:
            self.p.wait(timeout=5)
        except Exception:
            self.p.kill()


U, D, L, R, F = 1, 2, 4, 8, 16
# Player-rakenteen kentät (main.c)
PL = dict(px=0, py=2, pc=4, pbox=6, opx=14, opy=16, pdir=18, panim=19, pinv=20, php=21, heat=22, overheat=23,
          fire_cd=24, act_cd=25, item=26, placing=27, joy=28, ojoy=29, on=30, gun=31, edge=32)
PLSIZE = 33
SC = os.path.dirname(HERE) + '/'  # pelin hakemisto: käännökset ja testien tulosteet
MAP, HP, FL, OCC = 0x9800, 0x9C00, 0xA000, 0xA400


def cycles(v):
    out = v.cmd('r').splitlines()
    l = [x for x in out if x.startswith('.;')][0]
    return int(l.split()[-1])


def fps(v, secs=1.0):
    f0 = v.frames(); c0 = cycles(v)
    v.go(); time.sleep(secs)
    f1 = v.frames(); c1 = cycles(v)
    return ((f1 - f0) & 0xFFFF) / ((c1 - c0) / 985248.0)
