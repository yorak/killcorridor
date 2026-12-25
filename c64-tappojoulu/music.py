#!/usr/bin/env python3
"""Tappojoulu: musiikkidatan kääntäjä -> musicdata.s (music.s-soittimelle).
Sävelmät ovat tekijänoikeusvapaita: Jingle Bells (Pierpont 1857) ja Shchedryk-ostinato
(Leontovych 1914, 'Carol of the Bells'). Sovitukset tehty tähän peliin."""
import sys

NOTE = {'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}

def nidx(s):
    n = NOTE[s[0]]
    k = 1
    while k < len(s) and s[k] in '#b':
        n += 1 if s[k] == '#' else -1
        k += 1
    return n + 12 * int(s[k:])

# ---------------- soittimet ----------------
HOLD = ('HOLD',)
def J(k): return ('JMP', k)
def A(n): return ('ABS', n)
INS = [
    # nimi,      AD,   SR,   PW, PWM,  aaltotaulukko
    ('bell',   0x0a, 0x00, 3, 0x00, [(0x41, 12), (0x41, 0), HOLD]),
    ('lead',   0x08, 0xa9, 8, 0x28, [(0x41, 0), HOLD]),
    ('bass',   0x06, 0x00, 8, 0x00, [(0x41, 12), (0x21, 0), HOLD]),
    ('kick',   0x08, 0x00, 8, 0x00, [(0x81, A(70)), (0x41, A(38)), (0x41, A(33)), (0x41, A(29)), (0x41, A(26)), (0x40, A(24)), HOLD]),
    ('snare',  0x08, 0x00, 8, 0x00, [(0x81, A(86)), (0x41, A(46)), (0x41, A(43)), (0x81, A(80)), (0x81, A(78)), HOLD]),
    ('hat',    0x02, 0x00, 8, 0x00, [(0x81, A(94)), HOLD]),
    ('sleigh', 0x05, 0x00, 8, 0x00, [(0x81, A(94)), (0x81, A(89)), J(0)]),
    ('arpmin', 0x06, 0x86, 4, 0x20, [(0x41, 0), (0x41, 3), (0x41, 7), J(0)]),
    ('arpmaj', 0x06, 0x86, 4, 0x20, [(0x41, 0), (0x41, 4), (0x41, 7), J(0)]),
    ('power',  0x06, 0xa8, 8, 0x00, [(0x21, 0), (0x21, 12), J(0)]),
    ('bassl',  0x08, 0x8a, 8, 0x00, [(0x21, 0), HOLD]),
    ('crash',  0x0a, 0x00, 8, 0x00, [(0x81, A(91)), HOLD]),
    ('bell2',  0x09, 0x00, 3, 0x00, [(0x41, 12), (0x41, 0), HOLD]),
]
INAME = {n[0]: i for i, n in enumerate(INS)}

# ---------------- kuviot ----------------
PATS = {}
def pat(name, text):
    """tokenit: i<nimi> soitin, nuotti/kesto (Bb4/4), r/kesto tauko, -/kesto sidos"""
    out = []
    dur = None
    steps = 0
    for tok in text.split():
        if tok.startswith('i'):
            out.append(0xc0 + INAME[tok[1:]])
            continue
        if '/' in tok:
            t, d = tok.split('/')
            d = int(d)
        else:
            t, d = tok, dur
        assert d and 1 <= d <= 63, (name, tok)
        if d != dur:
            out.append(0x80 + d)
            dur = d
        if t == 'r':
            out.append(0x60)
        elif t == '-':
            out.append(0x61)
        else:
            n = nidx(t)
            assert 0 <= n < 96, (name, tok)
            out.append(n)
        steps += d
    out.append(0xff)
    PATS[name] = (out, steps)

def rep(s, k): return ' '.join([s] * k)

# --- yö: Shchedryk-ostinato, g-molli, 3/4, kahdeksasosa = 2 askelta, tahti = 12
pat('n_rest', 'r/12')
pat('n_ost', 'ibell Bb4/4 A4/2 Bb4/2 G4/4')
pat('n_harm', 'ibell D5/4 C5/2 D5/2 Bb4/4')
pat('n_long', 'ipower G5/12 F5/12 Eb5/12 D5/12')
pat('n_ostp', 'ipower Bb4/4 A4/2 Bb4/2 G4/4')
pat('n_run', 'ipower A4/2 Bb4/2 C5/2 D5/2 Eb5/2 F#5/2')
pat('kb', 'ikick C4/2 ibass G2/2 ikick C4/2 ibass G2/2 ikick C4/2 ibass G2/2')
pat('kb16', 'ikick C4/2 ibass G2/1 G2/1 ikick C4/2 ibass G2/1 G2/1 ikick C4/2 ibass G2/1 G2/1')
pat('kbrk', 'ikick ' + rep('C4/2', 6))
pat('d_hat', 'ihat ' + rep('C4/2', 6))
pat('d_a', 'ihat C4/2 C4/2 isnare C4/4 ihat C4/2 C4/2')
pat('d_roll', 'isnare ' + rep('C4/1', 12))
pat('d_rest', 'r/12')
pat('v0_ost', 'ibell2 Bb4/4 A4/2 Bb4/2 G4/4')
pat('v0_ost8', 'ibell2 Bb5/4 A5/2 Bb5/2 G5/4')

# --- päivä: Jingle Bells, C-duuri, 4/4, neljäsosa = 4 askelta, tahti = 16
JB1 = 'E5/4 E5/4 E5/8 E5/4 E5/4 E5/8 E5/4 G5/4 C5/6 D5/2 E5/16'
JB2 = 'F5/4 F5/4 F5/6 F5/2 F5/4 E5/4 E5/4 E5/2 E5/2 E5/4 D5/4 D5/4 E5/4 D5/8 G5/8'
JB3 = 'F5/4 F5/4 F5/6 F5/2 F5/4 E5/4 E5/4 E5/2 E5/2 G5/4 G5/4 F5/4 D5/4 C5/16'
pat('jb1', JB1)
pat('jb2', JB2)
pat('jb3', JB3)
pat('I_lead', 'ilead')
pat('I_power', 'ipower')
pat('bridge', 'iarpmaj C5/16 iarpmin A4/16 iarpmaj F4/16 G4/16 C5/16 iarpmin A4/16 iarpmaj F4/8 G4/8 C5/16')
pat('kbc', 'ikick C4/2 ibass C3/2 C4/2 C3/2 ikick C4/2 ibass C3/2 G3/2 C3/2')
pat('kbc8', 'ikick C4/2 ibass C3/2 C4/2 C3/2')
pat('dd', 'isleigh C4/2 C4/2 isnare C4/2 isleigh C4/2 C4/2 C4/2 isnare C4/2 isleigh C4/1 C4/1')
pat('ddf', 'isnare ' + rep('C4/1', 8) + ' ' + rep('C4/2', 4))
pat('dcr', 'icrash C4/4 isleigh C4/2 C4/2 isnare C4/2 isleigh C4/2 isnare C4/2 C4/2')

# --- otsikko: sama c-mollissa, raskaampi
def minor(s):
    return s.replace('E5', 'Eb5').replace('A5', 'Ab5').replace('B5', 'Bb5')
pat('jm1', minor(JB1))
pat('jm2', minor(JB2))
pat('jm3', minor(JB3))
pat('kbh', 'ikick C4/2 ibass C3/2 C3/2 C3/2 ikick C4/2 ibass C3/2 ikick C4/2 ibass C3/2')
pat('dh', 'ihat C4/2 C4/2 C4/2 C4/2 isnare C4/4 ihat C4/2 C4/2')
pat('dhf', 'isnare ' + rep('C4/1', 16))

# --- aamun fanfaari ja kuolema
pat('f_lead', 'ipower C5/2 E5/2 G5/2 C6/10')
pat('f_bass', 'ikick C4/2 ibassl C3/14')
pat('f_dr', 'isnare C4/1 C4/1 C4/1 C4/1 icrash C4/12')
pat('x_lead', 'ibell G4/4 F4/4 Eb4/4 D4/4 C4/16 r/16')
pat('x_bass', 'ibassl C3/16 Ab2/8 G2/8 r/16')
pat('x_dr', 'icrash C4/16 r/16 r/16')

# ---------------- kappaleet ----------------
def T(t): return ('T', t)
LOOP = 'LOOP'
def bars(names_trans):
    return names_trans

NIGHT_BASS = [T(0), 'kb', T(-2), 'kb', T(-4), 'kb', T(-5), 'kb']
NIGHT_B16 = [T(0), 'kb16', T(-2), 'kb16', T(-4), 'kb16', T(-5), 'kb16']
night = [
    # v0: rummut / kellot
    ['d_rest', 'd_rest', 'd_hat', 'd_roll',
     LOOP, 'd_a', 'd_a', 'd_a', 'd_a',
     'v0_ost', 'v0_ost', 'v0_ost', 'v0_ost',
     'v0_ost8', 'v0_ost8', 'v0_ost8', 'v0_ost8',
     'd_a', 'd_a', 'd_a', 'd_roll'],
    # v1: melodia
    ['n_ost', 'n_ost', 'n_ost', 'n_ost',
     LOOP, 'n_ost', 'n_ost', 'n_ost', 'n_ost',
     'n_harm', 'n_harm', 'n_harm', 'n_harm',
     'n_long',
     'n_ostp', T(12), 'n_ostp', T(0), 'n_ostp', 'n_run'],
    # v2: basso + potku
    ['n_rest', 'n_rest', 'n_rest', 'n_rest',
     LOOP] + NIGHT_BASS + NIGHT_BASS + NIGHT_B16 +
    [T(0), 'kbrk', 'kbrk', 'kbrk', T(-5), 'kb'],
]
CH = [0, 0, 0, 0, 5, 0, 2, 7, 0, 0, 0, 0, 5, 0, 7, 0]
def bassline(p, chords):
    out = []
    for c in chords:
        out += [T(c), p]
    return out
day = [
    ['dcr'] + ['dd'] * 6 + ['ddf'] + ['dcr'] + ['dd'] * 6 + ['ddf'] +
    ['dcr'] + ['dd'] * 6 + ['ddf'] + ['dcr'] + ['dd'] * 6 + ['ddf'] +
    ['dcr'] + ['dd'] * 6 + ['ddf'] + [LOOP] ,
    ['I_lead', 'jb1', 'jb2', 'jb1', 'jb3', 'I_power', 'jb1', 'jb2', 'jb1', 'jb3', 'bridge', LOOP],
    bassline('kbc', CH) + bassline('kbc', CH) +
    bassline('kbc', [0, -3, 5, 7, 0, -3]) + [T(5), 'kbc8', T(7), 'kbc8', T(0), 'kbc', LOOP],
]
# LOOP lopussa = hyppy alkuun
TCH = [0, 0, 0, 0, 5, 0, 7, 7, 0, 0, 0, 0, 5, 0, 7, 0]
title = [
    ['dh'] * 7 + ['dhf'] + ['dh'] * 7 + ['dhf'] + [LOOP],
    ['I_power', 'jm1', 'jm2', 'jm1', 'jm3', LOOP],
    bassline('kbh', TCH) + [LOOP],
]
dawn = [['f_dr'], ['f_lead'], ['f_bass']]
death = [['x_dr'], ['x_lead'], ['x_bass']]

SONGS = [  # (nimi, nopeus, seuraava, äänet)
    ('title', 6, 255, title),
    ('day', 5, 255, day),
    ('night', 4, 255, night),
    ('dawn', 5, 1, dawn),
    ('death', 8, 255, death),
]

def steps_of(order):
    """laske askeleet silmukkaan asti (tarkistus: äänet yhtä pitkiä)"""
    pre, loop = 0, 0
    inloop = False
    for it in order:
        if it == LOOP:
            if order.index(LOOP) == len(order) - 1:
                break
            inloop = True
            continue
        if isinstance(it, tuple):
            continue
        s = PATS[it][1]
        if inloop:
            loop += s
        else:
            pre += s
    return pre, loop

def compile_order(order):
    out = []
    loop_pos = 0
    names = sorted(PATS)
    trailing = order and order[-1] == LOOP
    for k, it in enumerate(order):
        if it == LOOP:
            if k == len(order) - 1:
                continue
            loop_pos = len(out)
            continue
        if isinstance(it, tuple):
            out.append(0xd0 + it[1])
            continue
        out.append(names.index(it))
    if LOOP in order:
        out += [0xfe, loop_pos]
    else:
        out.append(0xff)
    return out

def main():
    names = sorted(PATS)
    L = []
    L.append('; generoitu music.py:llä')
    L.append('.export freq_lo, freq_hi, ins_ad, ins_sr, ins_pw, ins_pwm, ins_wt, wt_ctrl, wt_note')
    L.append('.export pat_lo, pat_hi, so_lo, so_hi, song_speed, song_next')
    L.append('.segment "RODATA"')
    fl, fh = [], []
    for n in range(95):
        f = 16.3516 * 2 ** (n / 12)
        r = min(65535, round(f * 16777216 / 985248))
        fl.append(r & 255); fh.append(r >> 8)
    L.append('freq_lo: .byte ' + ','.join(map(str, fl)))
    L.append('freq_hi: .byte ' + ','.join(map(str, fh)))
    wc, wn = [], []
    starts = []
    for (_, ad, sr, pw, pwm, wt) in INS:
        base = len(wc)
        starts.append(base)
        for e in wt:
            if e == HOLD:
                wc.append(0xfe); wn.append(0)
            elif e[0] == 'JMP':
                wc.append(0xff); wn.append(base + e[1])
            else:
                c, n = e
                wc.append(c)
                wn.append(0x80 | n[1] if isinstance(n, tuple) else n)
    assert len(wc) < 255
    L.append('ins_ad: .byte ' + ','.join(str(i[1]) for i in INS))
    L.append('ins_sr: .byte ' + ','.join(str(i[2]) for i in INS))
    L.append('ins_pw: .byte ' + ','.join(str(i[3]) for i in INS))
    L.append('ins_pwm: .byte ' + ','.join(str(i[4]) for i in INS))
    L.append('ins_wt: .byte ' + ','.join(map(str, starts)))
    L.append('wt_ctrl: .byte ' + ','.join(map(str, wc)))
    L.append('wt_note: .byte ' + ','.join(map(str, wn)))
    L.append('pat_lo: .byte ' + ','.join('<p_%s' % n for n in names))
    L.append('pat_hi: .byte ' + ','.join('>p_%s' % n for n in names))
    for n in names:
        L.append('p_%s: .byte %s' % (n, ','.join(map(str, PATS[n][0]))))
    lo, hi = [], []
    total = 0
    for si, (sn, spd, nxt, voices) in enumerate(SONGS):
        lens = []
        for v, order in enumerate(voices):
            lbl = 'o_%s_%d' % (sn, v)
            L.append('%s: .byte %s' % (lbl, ','.join(map(str, compile_order(order)))))
            lo.append('<' + lbl); hi.append('>' + lbl)
            lens.append(steps_of(order))
        print(sn, 'askeleet (alku, silmukka) per ääni:', lens, file=sys.stderr)
        assert len(set(lens)) == 1, (sn, lens)
    L.append('so_lo: .byte ' + ','.join(lo))
    L.append('so_hi: .byte ' + ','.join(hi))
    L.append('song_speed: .byte ' + ','.join(str(s[1]) for s in SONGS))
    L.append('song_next: .byte ' + ','.join(str(s[2]) for s in SONGS))
    open(sys.argv[1] if len(sys.argv) > 1 else 'musicdata.s', 'w').write('\n'.join(L) + '\n')
    size = sum(len(PATS[n][0]) for n in names)
    print('kuvioita', len(names), 'tavua', size, 'aaltotaulukko', len(wc), file=sys.stderr)

main()
