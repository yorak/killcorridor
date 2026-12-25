#!/usr/bin/env python3
"""Generoi Tappokäytävä C64 -version merkistön ja spritet (gfx.s, ca65)."""
import sys

# --- multicolor-merkit: 4 px x 8 riviä. '.'=00 tausta $D021, 'r'=01 $D022 (punainen),
#     'd'=10 $D023 (tummanharmaa), 'c'=11 solun oma väri (0-7)
MC = {'.': 0, 'r': 1, 'd': 2, 'c': 3}

def mc(rows):
    assert len(rows) == 8, rows
    out = []
    for r in rows:
        assert len(r) == 4, r
        b = 0
        for ch in r:
            b = (b << 2) | MC[ch]
        out.append(b)
    return out

def hr(rows):
    assert len(rows) == 8, rows
    out = []
    for r in rows:
        assert len(r) == 8, r
        b = 0
        for ch in r:
            b = (b << 1) | (1 if ch == '#' else 0)
        out.append(b)
    return out

def mirror(rows):
    return [r[::-1] for r in rows]

chars = {}  # koodi -> 8 tavua

# ---------------- lattiat ----------------
SNOWBASE = [mc(["....", "....", "....", "....", "....", "....", "....", "...."]),
            mc(["....", "....", "....", "....", "....", "....", "....", "...."]),
            mc(["....", "....", "....", "....", "....", "....", "..d.", "...."])]
SNOWFL = [mc(["c...", "....", "....", "..c.", "....", "....", "....", "...."]),
          mc(["....", "...c", "....", "....", "....", ".c..", "....", "...."]),
          mc(["....", "....", ".c..", "....", "....", "....", "....", "..c."])]
for k in range(3):
    chars[64 + k] = [a | b for a, b in zip(SNOWBASE[k], SNOWFL[k])]
chars[67] = mc([".r..", "rrr.", ".rrr", "rrr.", "..rr", "r...", "..rr", "...r"])  # lumi+veri a
chars[68] = mc(["r..r", "..r.", ".rr.", "rrrr", "rrr.", ".rr.", "r...", ".r.r"])  # lumi+veri b
chars[69] = mc(["....", "....", "....", ".cc.", ".cc.", "....", "....", "...."])  # reittipiste (solun väri)
chars[70] = mc(["dddd", "dddd", "cccc", "cccc", "cdcc", "cccc", "ccdc", "cccc"])  # kuoppa
chars[71] = mc(["dddd", "dddd", "crcc", "rrrc", "crrc", "ccrc", "cccc", "rccc"])  # kuoppa+veri
chars[72] = mc(["dddd", "dddd", "cccc", "crrc", "crrc", "cccc", "cccc", "cccc"])  # kuoppa+reitti
chars[73] = mc(["dddd", "dddd", "dcdd", "dcdc", "ccdc", "cccc", "dddd", "dddd"])  # piikkikuoppa
chars[74] = mc(["dddd", "dddd", "drdd", "dcdr", "ccdc", "cccc", "drrd", "dddd"])  # piikkikuoppa+veri
chars[75] = mc(["cccc", "cccc", "cddc", "cccc", "cccc", "dccd", "cccc", "cccc"])  # vesi (animoidaan)
chars[76] = mc(["cccc", "dccd", "cccc", "cccc", "cddc", "cccc", "cccc", "dccd"])  # vesi frame B (lähde)
chars[77] = mc([".dd.", "dccd", "crrc", "crrc", "dccd", ".dd.", "....", "...."])  # hautarako A
chars[78] = mc(["dcdd", "cddc", "dcdd", "ddcd", "cddd", "dcdc", "ddcd", "cddd"])  # peruskallio
chars[79] = mc(["cddc", "cddc", "dccd", "dccd", "dccd", "dccd", "cddc", "cddc"])  # murtokohta X
# ---------------- kiinteät ----------------
chars[80] = mc([".cc.", "cccc", "dcdd", "dddd", "dddd", "ddcd", "dddd", ".dd."])  # lumikallio
chars[81] = mc([".cc.", "c.cd", "d.dd", "dd.d", "d.dd", "ddcd", "d.dd", ".dd."])  # kallio vaurio
chars[82] = mc([".cc.", "crcc", "drdd", "dddr", "drdd", "ddcd", "drdd", ".dr."])  # kallio veri
chars[83] = mc([".cc.", ".rc.", "cccc", ".cc.", "ccrc", "cccc", "rccc", ".dd."])  # joulukuusi
chars[84] = mc([".c..", ".rc.", "c.cc", ".c..", "c.rc", "cc.c", "r..c", ".dd."])  # kuusi vaurio
chars[85] = mc([".cc.", ".rc.", "crcc", ".cr.", "ccrr", "rccc", "rrcc", ".dr."])  # kuusi veri
chars[86] = mc(["cccd", "cccd", "dddd", "dccc", "dccc", "dddd", "cccd", "cccd"])  # hiekkasäkki
chars[87] = mc(["c.cd", "cccd", "dd.d", "dc.c", "dccc", "d.dd", "cc.d", "cccd"])  # säkki vaurio
chars[88] = mc(["crcd", "cccd", "drdd", "dccr", "drcc", "dddd", "ccrd", "crcd"])  # säkki veri
chars[89] = mc(["cccc", "dd.d", "dd.d", "....", "d.dd", "d.dd", "....", "dd.d"])  # kivimuuri lumella
chars[90] = mc(["c.cc", "d..d", "dd.d", "....", "d..d", "..dd", "....", "d..d"])  # kivimuuri vaurio
chars[91] = mc(["crcc", "dr.d", "dd.r", "....", "d.dr", "r.dd", "....", "dr.d"])  # kivimuuri veri
chars[92] = mc(["c..c", ".cc.", "rccr", "rccr", "cccc", "rccr", "rccr", "dddd"])  # lahjapommi
chars[93] = mc(["c...", ".c..", "r.cr", "rcc.", "cc.c", "r.cr", "rc.r", "dddd"])  # lahja vaurio
chars[94] = mc(["....", ".d..", "dcd.", "....", "..dd", ".dc.", "....", "d..."])  # raunio (lattia)
chars[95] = mc(["..r.", ".dr.", "dcd.", "rr..", "..dd", "rdc.", "..r.", "d..."])  # raunio+veri

# ---------------- hires: jäljet, palkit ----------------
chars[96] = hr(["........", "........", "........", "########", "########", "........", "........", "........"])
chars[97] = hr(["...##...", "...##...", "...##...", "...##...", "...##...", "...##...", "...##...", "...##..."])
chars[98] = hr([".......#", "......##", ".....##.", "....##..", "...##...", "..##....", ".##.....", "##......"])  # /
chars[99] = hr(["#.......", "##......", ".##.....", "..##....", "...##...", "....##..", ".....##.", "......##"])  # \
chars[100] = hr(["........", "########", "########", "########", "########", "########", "########", "........"])
chars[101] = hr(["........", "######..", "######..", "######..", "######..", "######..", "######..", "........"])
chars[102] = hr(["........", "####....", "####....", "####....", "####....", "####....", "####....", "........"])
chars[103] = hr(["........", "##......", "##......", "##......", "##......", "##......", "##......", "........"])

# ---------------- zombit: 104 + tyyppi*8 + haava*4 + suunta*2 + frame ----------------
ZOMB = {
    # krampus: sarvet, punaiset silmät, pitkä kieli
    0: (["d..d", "dccd", ".cr.", ".crr", "cccc", ".cc.", ".cc.", "d..d"],
        ["d..d", "dccd", ".cr.", ".crr", "cccc", ".cc.", ".cc.", ".dd."]),
    # paha tonttu: punainen tonttulakki, nopea
    1: (["..rr", ".rr.", ".rrr", ".cd.", "ccc.", ".dd.", "c..c", "d..d"],
        ["..rr", ".rr.", ".rrr", ".cd.", "ccc.", ".dd.", ".cc.", ".dd."]),
    # jääpeikko: koko ruutu
    2: (["c..c", "cccc", "crcr", "cccc", "cddc", "cccc", "dccd", "c..c"],
        ["c..c", "cccc", "crcr", "cccc", "cddc", "cccc", "dccd", ".cc."]),
    # paha lumiukko: silinteri, porkkananenä, räjähtää
    3: ([".dd.", "dddd", ".dcr", ".cc.", "cdcc", "cccc", "cdcc", ".cc."],
        [".dd.", "dddd", ".dcr", ".cc.", "ccdc", "cccc", "ccdc", ".cc."]),
}
def wound(rows):
    rows = list(rows)
    for (y, x) in [(2, 1), (3, 2), (4, 1), (5, 2)]:
        r = list(rows[y])
        if r[x] in 'dc':
            r[x] = 'r'
        rows[y] = ''.join(r)
    return rows
for t in range(4):
    for w in range(2):
        for f in range(2):      # facing: 0 oikea, 1 vasen
            for a in range(2):
                art = ZOMB[t][a]
                if w:
                    art = wound(art)
                if f:
                    art = mirror(art)
                chars[104 + t * 8 + w * 4 + f * 2 + a] = mc(art)

# ---------------- esineet, tuli ----------------
chars[136] = mc(["..d.", ".cc.", "cccc", "rrrr", "cccc", ".cc.", "....", "...."])  # joulupallo
chars[137] = mc([".rc.", "c..r", "r..c", "c...", "r...", "c...", "r...", "...."])  # karkkikeppi
chars[138] = mc(["..r.", ".rc.", "rccr", "rccr", ".cr.", "rccr", ".rr.", "...."])  # tuli A
chars[139] = mc([".r..", ".cr.", "rcc.", "rccr", "rcrr", ".cc.", "rccr", "...."])  # tuli B
chars[140] = mc(["....", "....", ".cc.", ".cc.", "....", "....", "....", "...."])  # tuli: kipinä

# ---------------- otsikon täysi palikka ja neljännespalikat 144-159 ----------------
for q in range(16):
    rows = []
    for y in range(8):
        top = y < 4
        l = (q & (1 if top else 4)) != 0
        r = (q & (2 if top else 8)) != 0
        rows.append(('####' if l else '....') + ('####' if r else '....'))
    chars[144 + q] = hr(rows)

# ---------------- ROM-fontin korvaukset: Ä (27), Ö (29) ----------------
chars[27] = hr([".##..##.", "...##...", "..####..", ".##..##.", ".######.", ".##..##.", ".##..##.", "........"])
chars[29] = hr([".##..##.", "..####..", ".##..##.", ".##..##.", ".##..##.", ".##..##.", "..####..", "........"])

# ---------------- spritet (MC 12x21): '.'=00 'b'=01 $D025 musta, 's'=10 oma väri, 'r'=11 $D026 punainen
SP = {'.': 0, 'b': 1, 's': 2, 'r': 3}
def spr(rows, hires=False):
    data = []
    rows = rows + ['.' * (24 if hires else 12)] * (21 - len(rows))
    for r in rows:
        if hires:
            r = r.ljust(24, '.')
            bits = 0
            for ch in r:
                bits = (bits << 1) | (1 if ch == '#' else 0)
        else:
            r = r.ljust(12, '.')
            bits = 0
            for ch in r:
                bits = (bits << 2) | SP[ch]
        data += [(bits >> 16) & 255, (bits >> 8) & 255, bits & 255]
    return data + [0]

PR0 = ["s.....", ".rrr..", "rrrrr.", "sssss.", "..ssb.", ".ssss.", "..sss.", ".rrbbb", ".rrrr.", ".bbbb.", ".ssss.", "..b.b.", ".bb.bb"]
PR1 = ["s.....", ".rrr..", "rrrrr.", "sssss.", "..ssb.", ".ssss.", "..sss.", ".rrbbb", ".rrrr.", ".bbbb.", ".ssss.", "..bb..", "..bbb."]
PU0 = ["..s...", "..rr..", ".rrrr.", ".ssss.", ".ssss.", "..ss.b", ".rrrrb", ".rrrrb", ".bbbb.", ".rrrr.", ".ssss.", ".b..b.", ".b..b."]
PU1 = ["..s...", "..rr..", ".rrrr.", ".ssss.", ".ssss.", "..ss.b", ".rrrrb", ".rrrrb", ".bbbb.", ".rrrr.", ".ssss.", "..bb..", "..bb.."]
PD0 = ["...s..", "..rr..", ".rrrr.", ".ssss.", ".bssb.", ".ssss.", "..ss..", ".rrrr.", ".bbbb.", ".rbrr.", ".ssss.", ".b..b.", ".b..b."]
PD1 = ["...s..", "..rr..", ".rrrr.", ".ssss.", ".bssb.", ".ssss.", "..ss..", ".rrrr.", ".bbbb.", ".rbrr.", ".ssss.", "..bb..", "..bb.."]
sprites = []
sprites += [spr(PR0), spr(PR1), spr(mirror(PR0)), spr(mirror(PR1)), spr(PU0), spr(PU1), spr(PD0), spr(PD1)]  # 128-135
sprites += [spr(["rr", "rs"]), spr([".r.", "rsr", ".b."]), spr(["sss", "rbr"]), spr(["rsr", "srs", "rsr"])]   # 136-139 sisuskalut
sprites += [spr([".b.", "rsr", "rrr", ".r."])]  # 140 joulupallokranaatti
EX = [
    ["......", "......", "..rr..", ".rssr.", ".rssr.", "..rr..", "......"],
    ["..rr..", ".rssr.", "rssssr", "rssssr", "rssssr", ".rssr.", "..rr.."],
    [".r.rr.", "rssssr", "ssssss", "sssbss", "ssssss", "rssssr", ".rr.r."],
    [".b..b.", "b.rb.b", ".rb.r.", "b.r..b", ".b.rb.", "b..b.b", ".b..b."],
]
for e in EX:
    rows = []
    for r in e:
        rr = ''.join(ch * 2 for ch in r)
        rows += [rr, rr, rr]
    sprites.append(spr(rows))                       # 141-144 räjähdys
sprites.append(spr(["##########", "#........#", "#........#", "#........#", "#........#", "#........#", "#........#", "#........#", "#........#", "##########"], hires=True))  # 145 kursori

with open(sys.argv[1] if len(sys.argv) > 1 else 'gfx.s', 'w') as f:
    f.write('; generoitu gfx.py:llä\n.export _gfx_chars, _gfx_sprites, _gfx_nsprites, _snowbase, _snowbuf\n.segment "RODATA"\n')
    f.write('_gfx_nsprites: .byte %d\n' % len(sprites))
    f.write('_gfx_chars:\n')
    # tallennetaan pareina: koodi + 8 tavua, loppuu koodiin 255 (ei käytössä)
    for code in sorted(chars):
        f.write('  .byte %d,%s\n' % (code, ','.join('$%02x' % b for b in chars[code])))
    f.write('  .byte 255\n')
    f.write('_snowbase:\n  .byte %s\n' % ','.join('$%02x' % b for c in SNOWBASE for b in c))
    f.write('.segment "DATA"\n_snowbuf:\n  .byte %s\n.segment "RODATA"\n' % ','.join('$%02x' % b for c in SNOWFL for b in c))
    f.write('_gfx_sprites:\n')
    for s in sprites:
        assert len(s) == 64
        for k in range(0, 64, 16):
            f.write('  .byte %s\n' % ','.join('$%02x' % b for b in s[k:k + 16]))
print('chars', len(chars), 'sprites', len(sprites))
