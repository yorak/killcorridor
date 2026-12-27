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
    # nimi,      AD,   SR,   pulssi: alku, nopeus, ala, ylä,  vib, suodin, aaltotaulukko
    # pulssin alku 0xff = jatkaa edellisestä nuotista, sointi elää sävelestä toiseen
    # vib = ruutuja ennen vibratoa (0 = ei), suodin = isku avaa ääni 2:n suotimen tähän
    ('bell',   0x09, 0x00, 3, 0x10, 2, 4,      0, 0, [(0x41, 24), (0x41, 12), (0x41, 0), HOLD]),
    ('bell2',  0x08, 0x00, 2, 0x10, 1, 3,      0, 0, [(0x41, 24), (0x41, 12), (0x41, 0), HOLD]),
    ('lead',   0x04, 0x9a, 0xff, 0x24, 4, 12, 10, 0, [(0x51, 0), (0x41, -1), (0x41, 0), HOLD]),
    ('sing',   0x24, 0xab, 0xff, 0x30, 4, 12, 12, 0, [(0x41, -1), (0x41, 0), HOLD]),
    ('power',  0x04, 0xa9, 0xff, 0x20, 5, 11,  0, 0, [(0x41, 0), (0x41, 0), (0x21, 12), (0x41, 0), J(1)]),
    ('kbass',  0x09, 0xa8, 8, 0x40, 5, 11,     0, 0xf8, [(0x81, A(72)), (0x41, A(40)), (0x41, A(32)), (0x41, 0), HOLD]),
    ('bass',   0x07, 0x68, 8, 0x40, 5, 11,     0, 0x90, [(0x41, 12), (0x41, 0), HOLD]),
    ('sbass',  0x07, 0x79, 8, 0x00, 5, 11,     0, 0xb0, [(0x21, 0), HOLD]),
    ('kick',   0x07, 0x00, 8, 0x00, 5, 11,     0, 0xf8, [(0x81, A(72)), (0x41, A(42)), (0x41, A(36)), (0x41, A(31)), (0x41, A(27)), (0x40, A(24)), HOLD]),
    ('snare',  0x07, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x81, A(84)), (0x41, A(46)), (0x41, A(42)), (0x81, A(78)), (0x81, A(74)), HOLD]),
    ('hat',    0x02, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x81, A(94)), HOLD]),
    ('sleigh', 0x05, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x81, A(94)), (0x81, A(89)), J(0)]),
    ('crash',  0x0a, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x81, A(91)), HOLD]),
    ('arpmaj', 0x07, 0x28, 3, 0x28, 2, 7,      0, 0, [(0x41, 0), (0x41, 4), (0x41, 7), (0x41, 12), J(0)]),
    ('arpmin', 0x07, 0x28, 3, 0x28, 2, 7,      0, 0, [(0x41, 0), (0x41, 3), (0x41, 7), (0x41, 12), J(0)]),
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
OST = 'Bb4/4 A4/2 Bb4/2 G4/4'
pat('n_rest', 'r/12')
pat('n_ost', 'ibell ' + OST)
pat('n_harm', 'ibell D5/4 C5/2 D5/2 Bb4/4')
pat('n_ostp', 'ipower ' + OST)
pat('n_run', 'ipower A4/2 Bb4/2 C5/2 D5/2 Eb5/2 F#5/2')
# oma laulava teema samojen sointujen (Gm F Eb D) päälle
pat('n_song', 'ising D5/8 G5/4 F5/8 C5/4 G5/4 F5/4 Eb5/4 D5/8 F#5/4 '
              'G5/8 Bb5/4 A5/8 F5/4 G5/4 A5/4 Bb5/4 A5/6 F#5/6')
# suvanto: murtosoinnut 3+3+2+2+2, basso harvenee ja kasvaa takaisin
pat('n_arpm', 'iarpmin G4/3 G4/3 G4/2 G4/2 G4/2')
pat('n_arpM', 'iarpmaj G4/3 G4/3 G4/2 G4/2 G4/2')
pat('kb', 'ikbass G2/2 ibass G2/2 ikbass G2/2 ibass G2/2 ikbass G2/2 ibass G3/2')
pat('kb16', 'ikbass G2/2 ibass G2/1 G3/1 ikbass G2/2 ibass G2/1 G3/1 ikbass G2/2 ibass G3/1 G2/1')
pat('b_long', 'isbass G2/12')
pat('b_puls', 'isbass ' + rep('G2/2', 6))
pat('d_hat', 'ihat ' + rep('C4/2', 6))
pat('d_a', 'ihat C4/2 C4/2 isnare C4/4 ihat C4/2 C4/2')
pat('d_b', 'ihat C4/2 C4/2 isnare C4/2 ihat C4/2 isnare C4/2 ihat C4/2')
pat('d_roll', 'isnare C4/2 C4/2 C4/2 C4/2 C4/1 C4/1 C4/1 C4/1')
pat('d_cr', 'icrash C4/12')
pat('d_rest', 'r/12')
pat('v0_ost', 'ibell2 ' + OST)
pat('v0_ost8', 'ibell2 Bb5/4 A5/2 Bb5/2 G5/4')

# --- päivä: Jingle Bells, C-duuri, 4/4, neljäsosa = 4 askelta, tahti = 16
JB1 = 'E5/4 E5/4 E5/8 E5/4 E5/4 E5/8 E5/4 G5/4 C5/6 D5/2 E5/16'
JB2 = 'F5/4 F5/4 F5/6 F5/2 F5/4 E5/4 E5/4 E5/2 E5/2 E5/4 D5/4 D5/4 E5/4 D5/8 G5/8'
JB3 = 'F5/4 F5/4 F5/6 F5/2 F5/4 E5/4 E5/4 E5/2 E5/2 G5/4 G5/4 F5/4 D5/4 C5/16'
pat('jb1', JB1)
pat('jb2', JB2)
pat('jb3', JB3)
# säkeistö ("Dashing through the snow")
pat('js1', 'G4/4 E5/4 D5/4 C5/4 G4/12 G4/2 G4/2 G4/4 E5/4 D5/4 C5/4 A4/16')
pat('js2', 'A4/4 F5/4 E5/4 D5/4 B4/16 G5/4 G5/4 F5/4 D5/4 E5/16')
pat('js3', 'A4/4 F5/4 E5/4 D5/4 G5/4 G5/4 G5/4 G5/4 A5/4 G5/4 F5/4 D5/4 C5/8 G5/8')
pat('I_lead', 'ilead')
pat('I_sing', 'ising')
pat('I_power', 'ipower')
pat('kbc', 'ikbass C3/2 ibass C3/2 C4/2 C3/2 ikbass C3/2 ibass C3/2 G3/2 C3/2')
# hyppivä säestys: kulkunen, sointu, virveli, sointu
pat('oa', 'isleigh C4/2 iarpmaj C4/2 isnare C4/2 iarpmaj C4/2 isleigh C4/2 iarpmaj C4/2 isnare C4/2 iarpmaj C4/2')
pat('ov', 'isleigh C4/2 iarpmaj C4/2 isleigh C4/2 iarpmaj C4/2 isleigh C4/2 iarpmaj C4/2 isleigh C4/2 iarpmaj C4/2')
pat('of', 'isleigh C4/2 iarpmaj C4/2 isnare C4/2 iarpmaj C4/2 isnare C4/2 C4/2 C4/2 C4/1 C4/1')

# --- otsikko: sama c-mollissa, raskaampi
def minor(s):
    return s.replace('E5', 'Eb5').replace('A5', 'Ab5').replace('B5', 'Bb5')
pat('jm1', minor(JB1))
pat('jm2', minor(JB2))
pat('jm3', minor(JB3))
pat('kbh', 'ikbass C3/2 ibass C3/2 C3/2 C4/2 ikbass C3/2 ibass C3/2 ikbass C3/2 ibass C4/2')
pat('dh', 'ihat C4/2 iarpmin C4/2 ihat C4/2 C4/2 isnare C4/2 iarpmin C4/2 ihat C4/2 iarpmin C4/2')
pat('dhM', 'ihat C4/2 iarpmaj C4/2 ihat C4/2 C4/2 isnare C4/2 iarpmaj C4/2 ihat C4/2 iarpmaj C4/2')
pat('dhf', 'isnare C4/2 C4/2 C4/2 C4/2 C4/1 C4/1 C4/1 C4/1 C4/1 C4/1 C4/1 C4/1')

# --- aamun fanfaari ja kuolema
pat('f_lead', 'ipower C5/2 E5/2 G5/2 ising C6/10')
pat('f_bass', 'ikbass C3/2 ibass C3/2 G3/2 isbass C3/10')
pat('f_dr', 'isnare C4/2 C4/2 C4/2 icrash C4/10')
pat('x_lead', 'ising G4/4 F4/4 Eb4/4 D4/4 C4/16 r/16')
pat('x_bass', 'isbass C3/16 Ab2/8 G2/8 r/16')
pat('x_dr', 'icrash C4/16 iarpmin C4/8 iarpmaj G3/8 r/16')

# ---------------- kappaleet ----------------
def T(t): return ('T', t)
LOOP = 'LOOP'
GFED = [0, -2, -4, -5]                  # g-molli laskeva basso: G F Eb D
def nb(*pats):                          # neljä tahtia bassoa
    ps = pats * 4 if len(pats) == 1 else pats
    return [x for t, p in zip(GFED, ps) for x in (T(t), p)]
NARP = [T(0), 'n_arpm', T(-2), 'n_arpM', T(-4), 'n_arpM', T(-5), 'n_arpM', T(0)]
night = [
    # v0: rummut / kellot (laukaukset vievät tämän äänen, joten sävelmä ja basso ovat muualla)
    ['d_rest', 'd_rest', 'd_hat', 'd_roll',
     LOOP, 'd_a', 'd_a', 'd_a', 'd_b',
     'v0_ost', 'v0_ost', 'v0_ost', 'v0_ost',
     'v0_ost8', 'v0_ost8', 'v0_ost8', 'v0_ost8', 'd_a', 'd_b', 'd_a', 'd_roll',
     'd_a', 'd_b', 'd_a', 'd_roll',
     'd_cr', 'd_rest', 'd_hat', 'd_hat', 'd_hat', 'd_a', 'd_b', 'd_roll'],
    # v1: ostinato, terssit, laulava teema, voimaostinato oktaaveittain, suvanto ja nousu
    ['n_ost', 'n_ost', 'n_ost', 'n_ost',
     LOOP, 'n_ost', 'n_ost', 'n_ost', 'n_ost',
     'n_harm', 'n_harm', 'n_harm', 'n_harm',
     'n_song',
     'n_ostp', T(12), 'n_ostp', T(0), 'n_ostp', T(12), 'n_ostp', T(0)] + NARP +
    ['n_ost', 'n_ostp', T(12), 'n_ostp', T(0), 'n_run'],
    # v2: potkubasso
    ['n_rest', 'n_rest', 'b_long', 'b_puls',
     LOOP] + nb('kb') + nb('kb') + nb('kb16') + nb('kb16') + nb('kb16') +
    nb('b_long') + nb('b_puls', 'b_puls', 'kb', 'kb16'),
]
def bassline(p, chords, t=0):
    out = []
    for c in chords:
        out += [T(c + t), p]
    return out
def comp(p, chords, t=0, fill='of'):    # soinnut keskialueella, täyte 8 tahdin välein
    out = []
    for k, c in enumerate(chords):
        out += [T((c if c <= 5 else c - 12) + t), fill if k % 8 == 7 else p]
    return out
CH = [0, 0, 0, 0, 5, 0, 2, 7, 0, 0, 0, 0, 5, 0, 7, 0]   # kertosäe
VCH = [0, 0, 0, 5, 5, 7, 7, 0, 0, 0, 0, 5, 5, 7, 7, 0]  # säkeistö
JB = ['jb1', 'jb2', 'jb1', 'jb3']
day = [
    comp('ov', VCH) + comp('oa', CH) + comp('oa', CH, 2) + [LOOP],
    ['I_sing', 'js1', 'js2', 'js1', 'js3', 'I_lead'] + JB + ['I_power', T(2)] + JB + [T(0), LOOP],
    bassline('kbc', VCH) + bassline('kbc', CH) + bassline('kbc', CH, 2) + [LOOP],
]
# LOOP lopussa = hyppy alkuun
TCH = [0, 0, 0, 0, 5, 0, 7, 7, 0, 0, 0, 0, 5, 0, 7, 0]
title = [
    [x for k, c in enumerate(TCH) for x in (T(c if c <= 5 else c - 12), 'dhf' if k % 8 == 7 else 'dhM' if c == 7 else 'dh')] + [LOOP],
    ['I_power', 'jm1', 'jm2', 'jm1', 'jm3', LOOP],
    bassline('kbh', TCH) + [LOOP],
]
dawn = [['f_dr'], ['f_lead'], ['f_bass']]
death = [['x_dr'], ['x_lead'], ['x_bass']]

SONGS = [  # (nimi, nopeus, groove, suotimen pohja, seuraava, äänet)
    ('title', 6, 0, 0x30, 255, title),
    ('day', 5, 1, 0x40, 255, day),
    ('night', 4, 0, 0x30, 255, night),
    ('dawn', 5, 0, 0x40, 1, dawn),
    ('death', 8, 0, 0x20, 255, death),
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
            assert -16 <= it[1] <= 15
            out.append(0xe0 + it[1])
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
    L.append('.export freq_lo, freq_hi, ins_ad, ins_sr, ins_pw, ins_pwm, ins_pwl, ins_pwh, ins_wt, ins_vib, ins_flt, wt_ctrl, wt_note')
    L.append('.export pat_lo, pat_hi, so_lo, so_hi, song_speed, song_next, song_groove, song_flt')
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
    for ins in INS:
        wt = ins[-1]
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
                wn.append(0x80 | n[1] if isinstance(n, tuple) else n & 0x7f)  # suhteellinen: $40-$7f alaspäin
    assert len(wc) < 255
    for k, nm in enumerate(('ad', 'sr', 'pw', 'pwm', 'pwl', 'pwh', 'vib', 'flt')):
        L.append('ins_%s: .byte %s' % (nm, ','.join(str(i[1 + k]) for i in INS)))
    L.append('ins_wt: .byte ' + ','.join(map(str, starts)))
    L.append('wt_ctrl: .byte ' + ','.join(map(str, wc)))
    L.append('wt_note: .byte ' + ','.join(map(str, wn)))
    L.append('pat_lo: .byte ' + ','.join('<p_%s' % n for n in names))
    L.append('pat_hi: .byte ' + ','.join('>p_%s' % n for n in names))
    for n in names:
        L.append('p_%s: .byte %s' % (n, ','.join(map(str, PATS[n][0]))))
    lo, hi = [], []
    total = 0
    for si, (sn, spd, _, _, nxt, voices) in enumerate(SONGS):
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
    L.append('song_next: .byte ' + ','.join(str(s[4]) for s in SONGS))
    L.append('song_groove: .byte ' + ','.join(str(s[2]) for s in SONGS))
    L.append('song_flt: .byte ' + ','.join(str(s[3]) for s in SONGS))
    open(sys.argv[1] if len(sys.argv) > 1 else 'musicdata.s', 'w').write('\n'.join(L) + '\n')
    size = sum(len(PATS[n][0]) for n in names)
    print('kuvioita', len(names), 'tavua', size, 'aaltotaulukko', len(wc), file=sys.stderr)

main()
