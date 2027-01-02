#!/usr/bin/env python3
"""Tappojoulu: musiikkidatan kääntäjä -> musicdata.s (music.s-soittimelle).
Sävelmät ovat tekijänoikeusvapaita: Jingle Bells (Pierpont 1857) ja Shchedryk-ostinato
(Leontovych 1914, 'Carol of the Bells'), O Tannenbaum (saksalainen kansansävelmä), Greensleeves
(1500-luku), God Rest Ye Merry, Gentlemen (englantilainen) ja Vuorenpeikkojen luola (Grieg 1875).
Sovitukset tehty tähän peliin."""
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
SLIDE = lambda d: (0xfd, d)              # liuku d * 8 / ruutu nuotin loppuun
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
    # --- soittorasia, kello ja muut uusien kappaleiden äänet
    # chime: isku rengasmoduloituna bassolla (vain ääni 0), sitten kolmio. Rasia on pehmeää kolmiota: ohut pulssi vihloi
    ('chime',  0x09, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x15, 24), (0x15, 12), (0x11, 12), HOLD]),
    ('mbox',   0x18, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x11, 0), HOLD]),
    ('ting',   0x0b, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x11, 12), (0x11, 0), HOLD]),
    ('harp',   0x09, 0x00, 1, 0x18, 1, 3,      0, 0, [(0x51, 12), (0x11, 12), (0x11, 0), HOLD]),
    ('tuba',   0x16, 0x68, 8, 0x30, 6, 10,     0, 0x70, [(0x41, -2), (0x41, -1), (0x41, 0), HOLD]),
    ('drone',  0x3a, 0x79, 6, 0x18, 4, 10,     0, 0x58, [(0x21, 0), (0x41, 0), J(0)]),
    ('flute',  0x25, 0xda, 8, 0x00, 5, 11,    10, 0, [(0x11, -1), (0x11, 0), HOLD]),
    ('tick',   0x02, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x41, A(91)), (0x11, A(86)), HOLD]),
    ('tock',   0x03, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x41, A(84)), (0x11, A(79)), HOLD]),
    ('bomb',   0x08, 0xa9, 8, 0x00, 5, 11,     0, 0, [(0x11, 0), SLIDE(-38)]),
    ('boom',   0x0c, 0x00, 8, 0x00, 5, 11,     0, 0, [(0x41, A(38)), (0x81, A(60)), SLIDE(-12)]),
    ('wind',   0x00, 0xa0, 8, 0x00, 5, 11,     0, 0, [(0x81, A(68)), (0x11, A(55)), (0x10, A(55)), (0x10, A(55)), (0x10, A(55)), J(0)]),
    ('heart',  0x07, 0x00, 8, 0x00, 5, 11,     0, 0x60, [(0x41, A(33)), (0x41, A(28)), (0x11, A(24)), HOLD]),
    ('surf',   0x05, 0x79, 2, 0x28, 1, 6,      0, 0, [(0x51, 0), (0x41, 0), (0x41, 12), (0x41, 0), HOLD]),
    ('pizz',   0x06, 0x00, 4, 0x20, 3, 8,      0, 0x90, [(0x41, 12), (0x41, 0), HOLD]),
    ('toe',    0x07, 0x00, 1, 0x20, 1, 5,      0, 0, [(0x51, 0), (0x41, 0), HOLD]),
    ('gnome',  0x05, 0x57, 2, 0x40, 1, 7,      0, 0, [(0x41, 12), (0x41, 0), HOLD]),
    ('giggle', 0x04, 0x68, 1, 0x40, 1, 6,      0, 0, [(0x41, 7), (0x41, 5), (0x41, 2), (0x40, 0), (0x40, 0), J(0)]),
    # sireeni: tahdistettu bassoon (ääni 2), sävel nousee ja yläsävelet kirkuvat
    ('siren',  0x06, 0x9a, 8, 0x40, 4, 11,     0, 0, [(0x43, 0), SLIDE(9)]),
    # lyhyt potku nopeisiin kohtiin: basson sävel ehtii soida
    ('kfast',  0x08, 0xa8, 8, 0x40, 5, 11,     0, 0xf8, [(0x81, A(72)), (0x41, A(35)), (0x41, 0), HOLD]),
    ('stab',   0x08, 0x48, 2, 0x40, 1, 7,      0, 0, [(0x51, 0), (0x41, 3), (0x41, 7), (0x21, 12), J(1)]),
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

# --- aamun fanfaari ja kuolema. Fanfaari soi yön kappaleen tempossa: isku = 4 askelta, loppusävel osuu iskulle
pat('f_lead', 'ipower C5/2 E5/2 G5/4 ising C6/16')
pat('f_bass', 'ikbass C3/2 ibass C3/2 G3/4 isbass C3/16')
pat('f_dr', 'isnare C4/2 C4/2 C4/4 icrash C4/16')
pat('x_lead', 'ising G4/4 F4/4 Eb4/4 D4/4 C4/16 r/16')
pat('x_bass', 'isbass C3/16 Ab2/8 G2/8 r/16')
pat('x_dr', 'icrash C4/16 iarpmin C4/8 iarpmaj G3/8 r/16')

# ================= uudet kappaleet: kuviot menevät ohjelma-alueelle (RODATA), HI on täynnä =================
OLD = set(PATS)

# --- päivä 2: O Tannenbaum, F-duuri, 3/4, kuudestoistaosa = 1 askel, tahti = 12.
# Soittorasia, sitten kylän torvisoittokunta. Vieteri loppuu, kuusi räjähtää ja rasia vedetään uudelleen.
TA = ('F5/3 F5/1 F5/4 G5/4', 'A5/3 A5/1 A5/6 A5/2', 'G5/2 A5/2 Bb5/4 E5/4', 'G5/4 F5/4 ')
TB = 'C6/2 A5/2 D6/6 C6/2 C6/3 Bb5/1 Bb5/6 Bb5/2 Bb5/2 G5/2 C6/6 Bb5/2 Bb5/3 A5/1 A5/4 r/2 C5/2'
pat('t_up', 'iting r/10 C5/2')
pat('t_a1', ' '.join(TA) + 'r/2 C5/2')
pat('t_a2', ' '.join(TA) + 'r/2 C6/2')
pat('t_b', TB)
# torvien säkeistö: pitkien sävelten perään rasian helähdys
TW = 'ising F5/3 F5/1 F5/4 G5/4 A5/3 A5/1 A5/2 iting F6/1 A6/1 C7/2 ising A5/2 G5/2 A5/2 Bb5/4 E5/4 G5/4 F5/4 '
pat('t_w1', TW + 'iting C7/1 A6/1 ising C5/2')
pat('t_w2', TW + 'iting F6/1 A6/1 ising C6/2')
pat('t_wb', 'C6/2 A5/2 D6/4 iting F6/1 D6/1 ising C6/2 C6/3 Bb5/1 Bb5/4 iting G6/1 E6/1 ising Bb5/2 '
            'Bb5/2 G5/2 C6/4 iting E6/1 C6/1 ising Bb5/2 Bb5/3 A5/1 A5/4 r/2 C5/2')
# vieteri loppuu: viimeinen sävel jää tulematta
pat('t_e1', 'iting F5/3 F5/1 F5/4 G5/4 A5/3 A5/1 A5/6 A5/2')
pat('t_e2', 'G5/2 A5/2 Bb5/4 E5/4 G5/4')
pat('t_e3', 'r/32 iting F6/2 r/10')
pat('hM', 'imbox F4/2 C5/2 A5/2 C5/2 F5/2 C5/2')
pat('hm', 'imbox D4/2 A4/2 F5/2 A4/2 D5/2 A4/2')
pat('h7', 'imbox C4/2 Bb4/2 E5/2 G4/2 Bb4/2 G4/2')
pat('hs', 'imbox F4/4 A4/4 C5/4')
pat('w_pah', 'isleigh C4/4 iarpmaj C4/2 r/2 C4/2 r/2')
pat('w_pam', 'isleigh C4/4 iarpmin C4/2 r/2 C4/2 r/2')
pat('w_fill', 'isnare C4/4 iarpmaj C4/2 ihat C4/1 C4/1 isnare C4/2 C4/2')
pat('t_bomb', 'ibomb C7/16 iboom C4/8 iwind C4/10 r/2')
pat('t_wind', 'iwind C4/5 r/1 iwind C4/4 r/2')
pat('w_oom', 'ituba C3/3 r/1 G2/2 r/2 G2/2 r/2')
pat('w_run', 'ituba C3/3 r/1 E3/3 r/1 G3/3 r/1')
pat('w_soft', 'ibass C3/6 r/6')
pat('w_rest', 'r/12')
pat('w_last', 'ituba F2/4 r/8')

# --- päivä 3: Greensleeves, a-molli, 6/8, kuudestoistaosa = 1 askel, tahti = 12.
# Kello tikittää. Toisella kierroksella kellot soittavat alla Dies iraen, ja lopussa sydän alkaa lyödä.
GV = ('C5/4 D5/2 E5/3 F#5/1 E5/2 D5/4 B4/2 G4/3 A4/1 B4/2 ',
      'C5/4 A4/2 A4/3 G#4/1 A4/2 B4/4 G#4/2 E4/4 A4/2 ',
      'C5/3 B4/1 A4/2 G#4/3 F#4/1 G#4/2 A4/6 A4/4 A4/2 ',
      'C5/3 B4/1 A4/2 G#4/3 F#4/1 G#4/2 A4/6 A4/6 ')
GC = 'G5/6 G5/3 F#5/1 E5/2 D5/4 B4/2 G4/3 A4/1 B4/2 '
pat('g_up', 'iflute r/10 A4/2')
pat('g_v1', GV[0] + GV[1])
pat('g_v2', GV[0] + GV[3])
pat('g_c1', GC + 'C5/4 A4/2 A4/3 G#4/1 A4/2 B4/4 G#4/2 E4/6')
pat('g_c2', GC + GV[3])
pat('g_c3', GC + GV[2])
pat('g_end', 'iflute A4/12 r/12 r/12')
pat('I_flute', 'iflute')
# harppu hajottaa soinnun; laulavan äänen kaiku kulkee kertosäkeessä puoli tahtia perässä
pat('g_am', 'iharp A3/2 E4/2 A4/2 C5/2 A4/2 E4/2')
pat('g_mj', 'iharp G3/2 D4/2 G4/2 B4/2 G4/2 D4/2')
pat('g_e', 'iharp E3/2 B3/2 E4/2 G#4/2 E4/2 B3/2')
pat('g_ea', 'iharp A3/2 E4/2 C5/2 E3/2 B3/2 G#4/2')
pat('g_tick', 'itick C4/6 itock C4/6')
pat('g_ticks', 'itick C4/3 itock C4/3 itick C4/3 itock C4/3')
pat('g_can1', 'iflute r/6 G4/6 G4/3 F#4/1 E4/2 D4/4 B3/2')
pat('g_can2', 'ichime E5/2 C5/2 A4/2 E5/2 C5/2 A4/2 E5/2 B4/2 G#4/2 E4/6')
pat('dies', 'ichime C5/6 B4/6 C5/6 A4/6 B4/6 G4/6 A4/6 G#4/6')
pat('dies2', 'ichime C5/6 B4/6 C5/6 A4/6 A4/6 G#4/6 A4/12')
pat('g_dr', 'idrone A1/12')
pat('g_pul', 'ibass A2/4 r/2 E3/3 r/1 E3/2')
pat('g_hrt', 'iheart C2/2 C2/4 iheart C2/2 C2/4')
pat('g_hrt2', 'iheart C2/2 C2/1 C2/2 C2/1 C2/2 C2/1 C2/2 C2/1')

# --- yö 2: God Rest Ye Merry, e-molli, 4/4, neljäsosa = 4 askelta, tahti = 16. Surffipunkkia;
# "comfort and joy" on ivallinen polkka
R1 = 'E4/4 B4/4 B4/4 A4/4 G4/4 F#4/4 E4/4 D4/4 E4/4 F#4/4 G4/4 A4/4 B4/12 '
R2 = 'C5/4 A4/4 B4/4 C5/4 D5/4 E5/4 B4/4 A4/4 G4/4 E4/4 F#4/4 G4/4 A4/8 '
R3 = 'G4/4 A4/4 B4/8 C5/4 B4/4 B4/4 A4/4 G4/4 F#4/4 E4/8 '
R4 = 'G4/2 F#4/2 E4/4 A4/8 G4/4 A4/4 B4/4 C5/4 D5/4 E5/4 B4/4 A4/4 G4/4 F#4/4 E4/16 '
pat('r_i', 'r/16')
pat('r_up', 'isurf r/12 E4/4')
pat('r_1', R1 + 'E4/4')
pat('r_2', R1 + 'B4/4')
pat('r_3', R2)
pat('r_4', R3)
pat('r_5', R4)
# toinen kierros räpyttää sävelet kahtia
pat('r_t1', 'ipower E5/2 E5/2 B5/2 B5/2 B5/2 B5/2 A5/2 A5/2 G5/2 G5/2 F#5/2 F#5/2 E5/2 E5/2 D5/2 D5/2 '
            'E5/2 E5/2 F#5/2 F#5/2 G5/2 G5/2 A5/2 A5/2 B5/12')
pat('r_t2', 'E5/4')
pat('r_t3', 'B5/4')
RB = 'ikbass E2/2 ibass E3/2 E2/2 D3/2 ikbass E2/2 ibass B2/2 D3/2 E3/2'
pat('r_b', RB)
pat('r_bp', 'ikfast E2/3 r/1 ibass B2/3 r/1 ikfast E2/3 r/1 ibass B2/3 r/1')
pat('r_bl', 'isbass E2/16')
pat('r_d', 'ihat C4/2 C4/2 isnare C4/2 ihat C4/2 C4/2 C4/2 isnare C4/2 ihat C4/1 C4/1')
pat('r_f', 'isnare C4/2 C4/1 C4/1 isnare C4/2 ihat C4/2 isnare C4/1 C4/1 C4/1 C4/1 C4/2 icrash C4/2')
pat('r_p', 'isleigh C4/2 iarpmaj C4/2 isnare C4/2 iarpmaj C4/2 isleigh C4/2 iarpmaj C4/2 isnare C4/2 iarpmaj C4/2')
pat('r_pm', 'isleigh C4/2 iarpmin C4/2 isnare C4/2 iarpmin C4/2 isleigh C4/2 iarpmin C4/2 isnare C4/2 iarpmin C4/2')
pat('r_g1', 'igiggle E5/2 E5/2 D5/2 B4/2 r/8')
pat('r_g2', 'r/8 igiggle B4/2 D5/2 E5/2 G5/2')
pat('r_s', 'isiren E3/16')
pat('r_w', 'iarpmin E4/3 E4/3 E4/2 E4/3 E4/3 E4/2')
pat('r_wM', 'iarpmaj E4/3 E4/3 E4/2 E4/3 E4/3 E4/2')

# --- yö 3: Vuorenpeikkojen luola, h-molli, 4/4, kahdeksasosa = 2 askelta, tahti = 16.
# Hiipii, kiihtyy joka tahdissa ja ryntää, kunnes yö loppuu. Suodin aukeaa samaa tahtia.
KA1 = 'B3/2 C#4/2 D4/2 E4/2 F#4/2 D4/2 F#4/4 '
KA2 = 'F4/2 C#4/2 F4/4 E4/2 C4/2 E4/4 '
KA3 = 'B3/2 C#4/2 D4/2 E4/2 F#4/2 D4/2 F#4/2 B4/2 A4/2 F#4/2 D4/2 F#4/2 A4/8'
KB1 = 'F#4/2 G#4/2 A#4/2 B4/2 C#5/2 A#4/2 C#5/4 '
pat('k_a', KA1 + KA2 + KA3)
pat('k_b', KB1 + 'D5/2 A#4/2 D5/4 C#5/2 A#4/2 C#5/4 ' + KB1 + 'D5/2 A#4/2 D5/2 A#4/2 C#5/8')
pat('I_toe', 'itoe')
pat('I_gnome', 'ignome')
pat('k_p', 'ipizz B1/2 r/2 F#2/2 r/2 B1/2 r/2 F#2/2 r/2')
pat('k_pb', 'ibass B1/2 r/2 F#2/2 r/2 B1/2 r/2 F#2/2 r/2')
pat('k_k', 'ikbass B1/2 ibass B1/2 F#2/2 B1/2 ikbass B1/2 ibass B1/2 F#2/2 B1/2')
pat('k_kk', 'ikfast B1/2 ibass B2/2 ikfast B1/2 ibass B2/2 ikfast F#2/2 ibass B2/2 ikfast F#2/2 ibass B2/2')
pat('k_r', 'r/16')
pat('k_h', 'r/4 ihat C4/4 r/4 ihat C4/4')
pat('k_g1', 'r/8 igiggle F#5/2 D5/2 B4/2 r/2')
pat('k_g2', 'igiggle B5/1 A5/1 F#5/2 r/4 igiggle A5/1 F#5/1 D5/2 r/4')
pat('k_h2', 'ihat C4/2 C4/2 isnare C4/2 ihat C4/2 C4/2 C4/2 isnare C4/2 ihat C4/2')
pat('k_h3', 'ihat C4/2 isnare C4/2 ihat C4/2 isnare C4/2 ihat C4/2 isnare C4/2 ihat C4/2 isnare C4/1 C4/1')
pat('k_f', 'isnare C4/2 C4/2 C4/2 C4/2 C4/1 C4/1 C4/1 C4/1 C4/1 C4/1 C4/1 C4/1')
pat('k_si', 'isiren B2/32')
# loppu: iskut ja juoksutukset, sitten yksi varvas
pat('k_s1', 'istab B4/2 r/2 istab B4/2 r/2 ipower B4/1 C5/1 C#5/1 D5/1 D#5/1 E5/1 F5/1 F#5/1')
pat('k_s2', 'istab B4/2 r/2 istab B4/2 r/2 ipower B5/1 A#5/1 A5/1 G#5/1 G5/1 F#5/1 F5/1 E5/1')
pat('k_s3', 'istab B4/2 istab B4/2 istab B4/2 istab B4/2 istab F#4/2 istab F#4/2 istab F#4/2 istab F#4/2')
pat('k_s4', 'istab B4/12 r/4')
pat('k_sb1', 'ikfast B1/2 r/2 ikfast B1/2 r/2 ibass B1/2 F#2/2 B1/2 F#2/2')
pat('k_sb4', 'ikbass B1/12 r/4')


# ---------------- kappaleet ----------------
def TEMPO(x): return ('CMD', 0xf0, round(x * 16))
def FLT(x): return ('CMD', 0xf1, x)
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

def tr(chords, names, t=0):             # soinnut (siirto, kuvio) peräkkäin
    out = []
    for c, n in zip(chords, names):
        out += [T(c + t), n]
    return out

# O Tannenbaum: basson ja säestyksen soinnut F F C7 F ... | F Gm C7 F | F F C7 F
TH = ['hM', 'hm', 'h7', 'hM'] * 2 + ['hM', 'h7', 'h7', 'hM'] + ['hM', 'hm', 'h7', 'hM']
TR_ = [5, 2, 0, 5] * 2 + [5, 0, 0, 5] + [5, 2, 0, 5]
WP = ['w_pah', 'w_pam', 'w_pah', 'w_pah'] * 2 + ['w_pah'] * 3 + ['w_fill'] + ['w_pah', 'w_pam', 'w_pah', 'w_fill']
OO = ['w_oom', 'w_oom', 'w_oom', 'w_oom'] * 2 + ['w_oom', 'w_oom', 'w_oom', 'w_run'] + ['w_oom', 'w_oom', 'w_oom', 'w_oom']
RIT = [TEMPO(8), 'hM', TEMPO(8.75), 'hm', TEMPO(10), 'h7', TEMPO(12.5), 'hs']
tree = [
    [TEMPO(7), 't_wind'] + TH + tr(TR_, WP, 2) + [T(0)] + RIT + [TEMPO(6), 't_bomb'],
    ['t_up', 't_a1', 't_a2', 't_b', 't_a1', T(2), 't_w1', 't_w2', 't_wb', 't_w1', T(0), 't_e1', 't_e2', 't_e3'],
    ['w_rest'] + tr(TR_, ['w_soft'] * 16) + tr(TR_, OO, 2) + tr([5, 2, 0], ['w_soft'] * 3) + ['w_rest', 'w_rest', 'w_rest', 'w_rest'],
]
# viimeinen tahti jää ilman loppusäveltä: t_e2 = 16 askelta, t_e3 = 32, pommi 36
tree = [v + [LOOP] for v in tree]

GVC = [0, -2, 0, -5, 0, -2, -5, 0]      # Am G Am E | Am G E Am (basso)
GCC = [3, -2, 0, -5, 3, -2, -5, 0]      # C G Am E | C G E Am
HV = ['g_am', 'g_mj', 'g_am', 'g_e', 'g_am', 'g_mj', 'g_ea', 'g_am']
sleeves = [
    ['g_tick', 'g_tick'] + HV + [T(5), 'g_mj', T(0), 'g_mj', 'g_can2', T(5), 'g_mj', T(0), 'g_mj', 'g_ea', 'g_am'] +
    ['dies', 'dies2'] + ['g_can1', 'g_can2', 'g_can1', 'g_ea', 'g_tick'] + ['g_ticks'] +
    [TEMPO(6.5), 'g_ticks', TEMPO(5.5), 'g_ticks'],
    ['w_rest', 'g_up', 'g_v1', 'g_v2', 'I_sing', 'g_c1', 'g_c3', 'I_lead', 'g_v1', 'g_v2', 'I_sing', 'g_c1', 'g_c2', 'g_end'],
    [T(0), 'w_rest', 'g_dr'] + tr(GVC, ['g_dr'] * 8) + tr(GCC, ['g_pul'] * 8) + tr(GVC, ['g_dr'] * 8) + tr(GCC, ['g_pul'] * 8) +
    [T(0), 'g_hrt', 'g_hrt', 'g_hrt2'],
]
sleeves = [v + [LOOP] for v in sleeves]

# God Rest: 20 tahtia kierros
RC = [0, -4, 5, 7] * 2 + [5, 3, 0, -2] + [3, 7, 0, -2, 3, 7, 0, 0]
def rb(p, chords, t=0): return tr([c - 12 if c + t > 9 else c for c in chords], [p] * len(chords), t)
RD = ['r_d', 'r_d', 'r_d', 'r_f'] * 3
def rp(chords, t=0):                    # polkan soinnut: arpeggio C:stä, joten e = +4
    out = []
    for c in chords:
        k = (c + 4 + t) % 12
        out += [T(k if k < 6 else k - 12), 'r_pm' if c == 0 else 'r_p']
    return out + [T(0)]
god = [
    ['r_i', 'r_d', 'r_d', 'r_f', LOOP] + RD + rp(RC[12:]) +
    ['r_g1', 'r_g2', 'r_g1', 'r_g2', 'r_s', 'r_d', 'r_d', 'r_f'] +
    RD[:8] + RD[8:] + rp(RC[12:19], 0) + ['r_f'],
    ['r_i', 'r_i', 'r_i', 'r_up', LOOP, 'I_surf', 'r_1', 'r_2', 'r_3', 'r_4', 'r_5', 'r_i'] +
    [T(0), 'r_w', T(-4), 'r_wM', T(-7), 'r_w', T(-5), 'r_wM', T(0), 'r_w', T(-4), 'r_wM', T(-5), 'r_wM', 'r_up5', T(0), 'r_up6'] +
    ['r_t1', 'r_t2', 'r_t1', 'r_t3', T(12), 'r_3', T(0), 'I_sing', T(12), 'r_4', 'r_5', T(0), 'r_up'],
    rb('r_b', [0, 0, 0, 0]) + [LOOP] + rb('r_b', RC[:12]) + rb('r_bp', RC[12:]) +
    rb('r_bl', [0, -4, 5, 7]) + rb('r_b', [0, -4, 7, 7]) + rb('r_b', RC[:12]) + rb('r_bp', RC[12:18]) + rb('r_b', [0, 0]),
]
pat('I_surf', 'isurf')
# nousu kestää kolme neljäsosaa sointua ja kohotahti toistoon
pat('r_up5', 'iarpmaj E4/2 E4/2 E4/2 E4/2 E4/2 E4/2 ')
pat('r_up6', 'ipower E5/4')

# Vuorenpeikkojen luola: tempo tahti tahdilta 5,5 -> 3. Silmukka on pelkkää ryntäystä, hiipiminen ei palaa
NB = 24                                 # yö kestää usein vain puoli minuuttia: täysi vauhti silloin
def ramp(drums):
    out, k = [], 0
    for d in drums:
        if k < NB:
            out.append(TEMPO(5.5 * (3 / 5.5) ** (k / (NB - 1))))
        out.append(d)
        k += PATS[d][1] // 16
    return out
troll = [
    ramp(['k_r', 'k_r', 'k_r', 'k_g1', 'k_r', 'k_h', 'k_h', 'k_g1', 'k_h', 'k_h', 'k_h', 'k_g2',
          'k_h2', 'k_h2', 'k_h2', 'k_g2', 'k_h2', 'k_h2', 'k_h2', 'k_f', 'k_h3', 'k_h3', 'k_h3', 'k_f']) +
    [LOOP] + ['k_h2', 'k_h2', 'k_h2', 'k_g2'] * 2 + ['k_h3', 'k_h3', 'k_h3', 'k_f'] * 2 + ['k_si', 'k_si', 'k_h3', 'k_h3', 'k_h3', 'k_f'] +
    ['k_h3', 'k_h3', 'k_h3', 'k_h3', 'k_h3', 'k_f', 'k_f', 'd_cr16', 'k_r'],
    ['I_toe', T(-12), 'k_a', 'k_a', 'k_b', 'I_gnome', T(0), 'k_b', 'k_a', 'I_power', 'k_a',
     LOOP, 'I_power', T(0), 'k_a', T(12), 'k_a', T(0), 'k_b', 'k_b', T(12), 'k_a', 'k_a', T(0)] +
    ['k_s1', 'k_s2', 'k_s1', 'k_s2', 'k_s3', 'k_s3', 'k_s1', 'k_s4', 'k_toe'],
    sum([[FLT(f), T(t)] + [b] * 4 for f, t, b in ((0x18, 0, 'k_p'), (0x22, 0, 'k_p'), (0x2c, 7, 'k_pb'),
                                                   (0x3a, 7, 'k_k'), (0x48, 0, 'k_k'), (0x58, 0, 'k_kk'))], []) +
    [LOOP, FLT(0x68), T(0)] + ['k_kk'] * 8 + [T(7)] + ['k_kk'] * 8 + [T(0)] + ['k_kk'] * 8 +
    ['k_sb1'] * 4 + ['k_kk', 'k_kk', 'k_sb1', 'k_sb4', 'k_r'],
]
# hetken hiljaisuus, yksi varvas, ja lauma jatkaa
pat('k_toe', 'r/8 itoe B5/2 r/6')
pat('d_cr16', 'icrash C4/16')


SONGS = [  # (nimi, tempo ruutua/askel, groove, suotimen pohja, seuraava, resonanssi+äänet, tyyppi, nopeutus (yöt neljännestä alkaen, päivät kerran jokaista lisäpelaajaa kohti), äänet)
    ('title', 6, 0, 0x30, 255, 0xa4, 0x1f, 0, title),
    ('day', 5, 1, 0x40, 255, 0xa4, 0x1f, 0, day),
    ('night', 4, 0, 0x30, 255, 0xa4, 0x1f, 1, night),
    ('dawn', 5, 0, 0x40, 1, 0xa4, 0x1f, 0, dawn),
    ('death', 8, 0, 0x20, 255, 0xa4, 0x1f, 0, death),
    ('tree', 7, 0, 0x38, 255, 0x84, 0x1f, 0.75, tree),
    ('sleeves', 8, 0, 0x28, 255, 0xc4, 0x1f, 0.8125, sleeves),
    ('god', 3.75, 0, 0x38, 255, 0xc4, 0x1f, 0.75, god),
    ('troll', 5.5, 0, 0x18, 255, 0xd4, 0x1f, 0.75, troll),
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

def seconds(voices, spd):
    """kesto alusta silmukan loppuun, tempokomennot mukaan lukien"""
    ch, t = {}, 0
    for order in voices:
        n = 0
        for it in order:
            if it[0] == 'CMD' and it[1] == 0xf0:
                ch[n] = it[2] / 16
            elif it in PATS:
                n += PATS[it][1]
    for k in range(n):
        spd = ch.get(k, spd)
        t += spd
    return t / 50.12

def compile_order(order):
    out = []
    loop_pos = 0
    names = sorted(PATS)
    for k, it in enumerate(order):
        if it == LOOP:
            if k == len(order) - 1:
                continue
            loop_pos = len(out)
            continue
        if it[0] == 'CMD':
            assert 0x30 <= it[2] <= 255 or it[1] == 0xf1
            out += [it[1], it[2]]
            continue
        if isinstance(it, tuple):
            assert -16 <= it[1] <= 15
            out.append(0xe0 + it[1])
            continue
        out.append(names.index(it))
    assert len(out) < 254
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
    L.append('.export pat_lo, pat_hi, so_lo, so_hi, song_speed, song_next, song_groove, song_flt, song_res, song_mode, song_fast')
    L.append('.segment "RODATA"')
    fl, fh = [], []
    for n in range(95):
        f = 16.3516 * 2 ** (n / 12)
        r = min(65535, round(f * 16777216 / 985248))
        fl.append(r & 255); fh.append(r >> 8)
    L.append('freq_lo: .byte ' + ','.join(map(str, fl)))
    L.append('freq_hi: .byte ' + ','.join(map(str, fh)))
    L.append('.segment "HI"')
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
    for n in sorted(names, key=lambda n: n not in OLD):
        L.append('.segment "%s"' % ('HI' if n in OLD else 'RODATA'))
        L.append('p_%s: .byte %s' % (n, ','.join(map(str, PATS[n][0]))))
    lo, hi = [], []
    total = 0
    for si, (sn, *_, voices) in enumerate(SONGS):
        lens = []
        for v, order in enumerate(voices):
            lbl = 'o_%s_%d' % (sn, v)
            L.append('%s: .byte %s' % (lbl, ','.join(map(str, compile_order(order)))))
            lo.append('<' + lbl); hi.append('>' + lbl)
            lens.append(steps_of(order))
        print(sn, 'askeleet (alku, silmukka) per ääni:', lens, file=sys.stderr)
        assert len(set(lens)) == 1, (sn, lens)
        print('  ', sn, '%.1f s' % seconds(voices, _[0]), file=sys.stderr)
    L.append('.segment "HI"')
    L.append('so_lo: .byte ' + ','.join(lo))
    L.append('so_hi: .byte ' + ','.join(hi))
    for k, nm in ((1, 'speed'), (4, 'next'), (2, 'groove'), (3, 'flt'), (5, 'res'), (6, 'mode'), (7, 'fast')):
        L.append('song_%s: .byte %s' % (nm, ','.join(str(round(x[k] * 16) if nm in ('speed', 'fast') else x[k]) for x in SONGS)))
    open(sys.argv[1] if len(sys.argv) > 1 else 'musicdata.s', 'w').write('\n'.join(L) + '\n')
    size = sum(len(PATS[n][0]) for n in names)
    assert len(names) < 0xc0
    print('kuvioita', len(names), 'tavua', size, 'aaltotaulukko', len(wc), file=sys.stderr)

main()
