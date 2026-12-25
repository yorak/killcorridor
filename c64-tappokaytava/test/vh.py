"""VICE-testiajuri: käynnistää x64sc:n etämonitorilla ja ohjaa peliä muistin kautta."""
import os, re, socket, subprocess, time

HERE = os.path.dirname(os.path.abspath(__file__))


def labels(path):
    d = {}
    for line in open(path):
        p = line.split()
        if len(p) == 3 and p[0] == 'al':
            d[p[2].lstrip('.')] = int(p[1], 16)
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

    def _read_prompt(self, need=None, quiet=0.04):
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
            if time.time() - t0 > 20:
                raise TimeoutError(buf[-200:])

    def cmd(self, c, need=None):
        self.s.sendall((c + '\n').encode())
        self.inmon = True
        return self._read_prompt(need)

    def go(self):
        if self.inmon:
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
        """Ajaa emulaattoria kunnes peli on edennyt n ruutua."""
        start = self.frames()
        target = (start + n) & 0xFFFF
        while True:
            self.go()
            time.sleep(0.02 if n < 20 else 0.1)
            f = self.frames()
            if ((f - start) & 0xFFFF) >= n:
                return f

    def joy(self, v):
        self.poke('dbg_joy', v)

    def key(self, ch):
        if isinstance(ch, str):
            ch = ord(ch) - 0x20 if 'a' <= ch <= 'z' else ord(ch)  # ASCII -> PETSCII
        self.poke('dbg_key', ch)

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


def cycles(v):
    out = v.cmd('r').splitlines()
    l = [x for x in out if x.startswith('.;')][0]
    return int(l.split()[-1])


def fps(v, secs=1.0):
    f0 = v.frames(); c0 = cycles(v)
    v.go(); time.sleep(secs)
    f1 = v.frames(); c1 = cycles(v)
    return ((f1 - f0) & 0xFFFF) / ((c1 - c0) / 985248.0)
