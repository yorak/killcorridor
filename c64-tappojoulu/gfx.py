#!/usr/bin/env python3
"""Generoi Tappojoulun merkistön ja spritet (gfx.s, ca65)."""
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
# lattiamerkit, joiden päällä sataa: koodi -> pohjakuva. sys.s:n snow_step piirtää hiutaleet samassa järjestyksessä
SNOWY = dict(zip((64, 65, 66), SNOWBASE))
# veri lumella: roiske 35-37 ja lammikko 67-69 (lumen kolmen muunnelman mukaan). Merkkejä #$% ei ole teksteissä
SNOWY.update(zip((35, 36, 37, 67, 68, 69), [
    mc(["....", ".r..", "rr..", "....", "....", "...r", "....", "...."]),
    mc(["....", "....", "..r.", ".rr.", "....", "....", "r...", "...."]),
    mc(["...r", "....", "....", "r...", "....", ".rr.", ".r..", "...."]),
    mc([".r..", "rrr.", "rrrr", "rrrr", ".rrr", ".rr.", "....", "..r."]),
    mc(["....", ".rr.", "rrrr", "rrdr", "rrrr", "rrr.", ".r..", "...."]),
    mc(["r...", "..rr", ".rrr", "rrrr", "rdrr", "rrr.", "..r.", "...."])]))
SNOWY[94] = mc(["....", ".d..", "ddd.", "....", "..dd", ".dd.", "....", "d..."])  # raunio (lattia)
SNOWY[95] = mc(["..r.", ".dr.", "ddd.", "rr..", "..dd", "rdd.", "..r.", "d..."])  # raunio+veri
SNOWY.update(zip((30, 31), [
    mc([".rr.", "rrrr", "rrrr", "rrdr", "rrrr", "rrrr", "rrrr", "r.rr"]),
    mc(["rr.r", "rrrr", "rrrr", "rrrr", "rdrr", "rrrr", "rrrr", ".rr."])]))  # verta yltympäriinsä, reunat rosoiset
for k, (code, base) in enumerate(SNOWY.items()):
    chars[code] = [a | b for a, b in zip(base, SNOWFL[(k if code > 31 else code - 30) % 3])]
chars[62] = mc(["....", "....", "....", ".cc.", ".cc.", "....", "....", "...."])  # reittipiste (solun väri)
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
chars[86] = mc(["cccr", "cccc", "dddd", "crcc", "cccc", "dddd", "cccr", "cccc"])  # puuseinä: lankut
chars[87] = mc(["c.cr", "cc.c", "d.dd", ".rcc", "c..c", "dd.d", "c.cr", "ccc."])  # puuseinä vaurio
chars[88] = mc(["crrr", "crrc", "dddd", "crcr", "ccrr", "drdd", "crcr", "cccr"])  # puuseinä veri
chars[89] = mc([".cc.", "dcrd", ".dd.", "cddr", ".dcd", "rddc", "ddcd", ".dd."])  # valokuusi A
chars[90] = mc([".rr.", "drcd", ".dd.", "rddc", ".drd", "cddr", "ddrd", ".dd."])  # valokuusi B
chars[91] = mc(["r..r", ".rr.", "ccrc", "ccrc", "rrrr", "ccrc", "ccrc", "ccrc"])  # lahja
# pyssyt maassa (hires)
chars[92] = hr(["........", "########", "########", ".##..###", "......##", "......##", "........", "........"])  # haulikko
chars[93] = hr(["........", "..#.....", "########", "..######", "..##.##.", ".##..##.", ".##.....", "........"])  # sarjatuli
chars[136] = hr(["........", "#######.", "########", "########", "#######.", "..#..#..", "..#..#..", "........"])  # singko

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
    1: (["..rr", ".rr.", ".rrr", ".cd.", "ccc.", ".rr.", "d..d", "r..r"],
        ["..rr", ".rr.", ".rrr", ".cd.", "ccc.", ".rr.", ".dd.", ".rr."]),
    # jääpeikko: koko ruutu
    2: (["c..c", "cccc", "crcr", "cccc", "cddc", "cccc", "dccd", "c..c"],
        ["c..c", "cccc", "crcr", "cccc", "cddc", "cccc", "dccd", ".cc."]),
    # paha lumiukko: silinteri, punaiset silmät, dynamiittivyö
    3: ([".dd.", "dddd", ".rcr", ".cc.", "cccc", "rdrr", "cccc", ".cc."],
        [".dd.", "dddd", ".rcr", ".cc.", "cccc", "rrdr", "cccc", ".cc."]),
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
chars[137] = mc([".rc.", "c..r", "r..c", "c...", "r...", "c...", "r...", "...."])  # karkkikeppi
chars[138] = mc(["..r.", ".rc.", "rccr", "rccr", ".cr.", "rccr", ".rr.", "...."])  # tuli A
chars[139] = mc([".r..", ".cr.", "rcc.", "rccr", "rcrr", ".cc.", "rccr", "...."])  # tuli B
chars[140] = mc(["....", "....", ".cc.", ".cc.", "....", "....", "....", "...."])  # tuli: kipinä

# ---------------- Suurkrampus 2x2 ruutua: sarvet, varastettu lakki, punainen naama, kieli, ketju ----------------
GTOP = ["d..rr..d", "d.rrrr.d", "ddccccdd", ".dcrrcd.", ".rdrrdr.", "ccrrrrcc", "cccrrccc", "ccccrccc"]
GLEG = [["cdccccdc", "ccdccdcc", "c.cddc.c", "c.cccc.c", "d.cccc.d", "..c..cc.", ".cc.....", ".dd....."],
        ["cdccccdc", "ccdccdcc", "c.cddc.c", "c.cccc.c", "d.cccc.d", ".cc..c..", ".....cc.", ".....dd."]]
for codes, art in (((141, 142), GTOP), ((143, 252), GLEG[0]), ((253, 254), GLEG[1])):
    for k in (0, 1):
        chars[codes[k]] = mc([r[4 * k:4 * k + 4] for r in art])

# ---------------- tilarivin kuvat 16x8: 236 + 2 * tila ----------------
HUDI = [
    ["................", "...##########...", "...##########...", "...####.#.......", "...###..#.......", "...######.......", "...###..........", "................"],  # pyssy
    ["................", ".##############.", ".##############.", "####..#########.", "###...#.........", "##....##........", "................", "................"],  # haulikko
    ["....#...........", "...##########...", ".##############.", "############....", "##..##.##.......", "....##.###......", ".......###......", "................"],  # sarjatuli
    ["................", "##...........#..", "##############..", "###############.", "##############..", "##..##..##...#..", "....##..##......", "................"],  # singko
    ["................", ".##.........###.", ".#.#########.###", ".#.#########.###", ".##.........###.", "................", "................", "................"],  # lapio
    ["................", "..#....#....#...", "..#....#....#...", ".###..###..###..", ".###..###..###..", "###############.", "###############.", "................"],  # piikit
    ["................", ".##############.", ".#.####.####.##.", "................", ".####.####.####.", ".##############.", "................", ".##############."],  # puuseinä
    ["................", "#......##......#", ".##..##..##..##.", "...##......##...", "..###......###..", "..###......###..", "...#........#...", "................"],  # valot
]
for k, ic in enumerate(HUDI):
    chars[236 + 2 * k] = hr([r[:8] for r in ic])
    chars[237 + 2 * k] = hr([r[8:] for r in ic])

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

# ---------------- kohdemerkit 39-42, kun pelaajat 3-4 vievät kohderuutujen spritet: lapio, piikit, puuseinä, valot ----------------
for k, ic in enumerate([
    ["..####..", "..#..#..", "...##...", "...##...", ".######.", ".######.", ".######.", "..####.."],
    ["#..#..#.", "#..#..#.", "##.##.##", "##.##.##", "##.##.##", "########", "########", "........"],
    ["########", "#.####.#", "........", "###.####", "###.####", "........", "########", "#.####.#"],
    ["#......#", ".#.##.#.", "..####..", ".##..##.", ".##..##.", "..####..", ".#.##.#.", "#..##..#"],
]):
    chars[39 + k] = hr(ic)
# ---------------- spritet (MC 12x21): '.'=00 'b'=01 $D025 iho, 's'=10 oma väri, 'r'=11 $D026 punainen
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

# pelaajat ovat pukkeja: lakki ja takki omalla värillä, turkisreunus, tupsu ja parta 'b', pyssy ja saappaat punaiset
PR0 = ["b.....", "bsss..", "sssss.", "bbbbb.", ".rrrr.", ".rbbrr", ".bbbb.", ".sbrrr", ".ssbb.", ".rrrr.", ".ssss.", "..r.r.", ".rr.rr"]
PR1 = ["b.....", "bsss..", "sssss.", "bbbbb.", ".rrrr.", ".rbbrr", ".bbbb.", ".sbrrr", ".ssbb.", ".rrrr.", ".ssss.", "..rr..", "..rrr."]
PU0 = ["..b...", "..ss..", ".ssss.", "bbbbbb", ".ssss.", "..bb.r", ".ssssr", ".ssssb", ".rrrr.", ".ssss.", ".ssss.", ".r..r.", ".r..r."]
PU1 = ["..b...", "..ss..", ".ssss.", "bbbbbb", ".ssss.", "..bb.r", ".ssssr", ".ssssb", ".rrrr.", ".ssss.", ".ssss.", "..rr..", "..rr.."]
PD0 = ["...b..", "..ss..", ".ssss.", "bbbbbb", ".rrrr.", ".brrb.", ".bbbb.", ".sbbs.", ".srrs.", ".rrrr.", ".ssss.", ".r..r.", ".r..r."]
PD1 = ["...b..", "..ss..", ".ssss.", "bbbbbb", ".rrrr.", ".brrb.", ".bbbb.", ".sbbs.", ".srrs.", ".rrrr.", ".ssss.", "..rr..", "..rr.."]
sprites = []
sprites += [spr(PR0), spr(PR1), spr(mirror(PR0)), spr(mirror(PR1)), spr(PU0), spr(PU1), spr(PD0), spr(PD1)]  # 128-135
sprites += [spr(["rr", "rs"]), spr([".r.", "rsr", ".b."]), spr(["sss", "rbr"]), spr(["rsr", "srs", "rsr"])]   # 136-139 sisuskalut
sprites += [spr([".b.", "rsr", "rrr", ".r."])]  # 140 rauniokappale
EX = [
    ["......", "......", "..rr..", ".rssr.", ".rssr.", "..rr..", "......"],
    ["..rr..", ".rssr.", "rssssr", "rssssr", "rssssr", ".rssr.", "..rr.."],
    [".r.rr.", "rssssr", "ssssss", "sssrss", "ssssss", "rssssr", ".rr.r."],
    [".r..r.", "r.sr.r", ".sr.s.", "r.s..r", ".r.sr.", "r..r.r", ".r..r."],
]
for e in EX:
    rows = []
    for r in e:
        rr = ''.join(ch * 2 for ch in r)
        rows += [rr, rr, rr]
    sprites.append(spr(rows))                       # 141-144 räjähdys
# tavarat: kuva pelaajan kohderuudussa (hires 10x10)
ICONS = [
    ["...####...", "...#..#...", "....##....", "....##....", "....##....", "..######..", "..######..", "..######..", "...####...", "....##...."],  # 145 lapio
    ["#........#", ".#..#..#..", ".#..#..#..", ".##.##.##.", ".##.##.##.", ".##.##.##.", "##########", "##########", "..........", "#........#"],  # 146 piikit
    ["##########", "#.######.#", "##########", "..........", "##########", "###.##.###", "##########", "..........", "##########", "#.######.#"],  # 147 puuseinä
    ["#........#", ".#......#.", "..######..", ".##....##.", ".##.##.##.", ".##.##.##.", "....##....", "....##....", "....##....", "#........#"],  # 148 valot
]
for ic in ICONS:
    sprites.append(spr(ic, hires=True))
REIN = ["s..s........", "ss.s.s......", ".sss.s......", "..sss.......", ".ssss.......", "rsbss.......", ".sssss......",
        "...sssssss..", "...rsssssss.", "...rssssssss", "...ssssssss.", "...ssssssss."]
sprites += [spr(REIN + ["...s.s..s.s.", "...s.s..s.s.", "...s.s..s.s."]),
            spr(REIN + ["..ss.s..ss..", ".s....s...s.", "s......s...s"])]                                  # 149-150 poro
sprites.append(spr(["...rr.......", "..rrrr......", "s.ssss......", "...bbb......", "..sssb......", "..ssss......",
                    "..rssrr.....", ".brrrrr.....", "bbrrrrr.....", "rsssssssssss", "rrrrrrrrrrrr", "rrrrrrrrrrrr",
                    ".rrrrrrrrrrr", "..rrrrrrrrrr", "..s......s..", "s.s......s..", ".sssssssssss"]))                  # 151 pukki ja reen keula

# lahja (152) ja reen lava ilmassa: tyhjä (153) ja kahdella tavaralla (154-157). Maassa lava on merkkejä.
sprites.append(spr(["..##..##..", "...####...", "##########", "####..####", "####..####", "..........", "####..####",
                    "####..####", "####..####", "##########"], hires=True))
# tavarat lavalla monivärisinä 5x10: lapio, piikit, puuseinä, valot
LOAD = [
    [".sss.", "..s..", "..s..", "..s..", "..s..", ".sss.", ".sss.", ".sss.", ".sss.", "..s.."],
    [".....", ".....", "s.s.s", "s.s.s", "s.s.s", "s.s.s", "sssss", "sssss", ".....", "....."],
    ["sssss", "sssss", ".....", "sssss", "sssss", ".....", "sssss", "sssss", ".....", "sssss"],
    ["s...s", "s...s", ".sss.", "s...s", "s.s.s", "s.s.s", "..s..", "..s..", "..s..", "....."],
]
def bed(load=None):
    """12x24 monivärikuvana, ylärivi = kenttärivin 9 yläreuna: merkit suoraan, sprite 7 riviä alempana (tavara 6:sta)"""
    b = [["."] * 12 for _ in range(24)]
    for y in range(8, 16): b[y] = list("rrrrrrrrrrrr")
    b[16] = list("wwwwwwwwwwwr")
    for y in range(17, 20): b[y] = list("rrrrrrrrrrrr")
    b[20] = list("rrrrrrrrrrr.")
    b[21] = list("..w.....w...")
    b[22] = list("..w.....w...")
    b[23] = list("wwwwwwwwww..")
    if load:
        for y, r in enumerate(load):
            for x, ch in enumerate(r + "." + r):
                if ch == "s": b[6 + y][x] = "s"
    return b
def bedspr(load=None):
    b = bed(load)
    return spr([''.join(r).replace("w", "b") for r in b[6:]])
sprites += [bedspr()] + [bedspr(l) for l in LOAD]
def bedchars(load, rows):
    """merkit riveittäin: 00 tausta, 01 punainen, 11 merkin oma väri"""
    b = bed(load)
    out = []
    for cy in rows:
        for cx in range(3):
            for y in range(8):
                v = 0
                for ch in b[cy * 8 + y][cx * 4:cx * 4 + 4]: v = v << 2 | {".": 0, "r": 1, "s": 3, "w": 3}[ch]
                out.append(v)
    return out
BEDCH = bedchars(None, (0, 1, 2)) + [b for l in LOAD for b in bedchars(l, (0, 1))]  # 72 + 4 x 48

sprites.append(spr(ICONS[2], hires=True))  # 158 Suurkrampuksen heittämä seinä

with open(sys.argv[1] if len(sys.argv) > 1 else 'gfx.s', 'w') as f:
    f.write('; generoitu gfx.py:llä\n.export _bedch, _gfx_chars, _gfx_sprites, _gfx_nsprites, _snowbase, _snowbuf\n.segment "RODATA"\n')
    f.write('_gfx_nsprites: .byte %d\n' % len(sprites))
    f.write('.segment "GFX"\n_gfx_chars:\n')
    # tallennetaan pareina: koodi + 8 tavua, loppuu koodiin 255 (ei käytössä)
    for code in sorted(chars):
        f.write('  .byte %d,%s\n' % (code, ','.join('$%02x' % b for b in chars[code])))
    f.write('  .byte 255\n')
    f.write('.segment "RODATA"\n_bedch:\n')
    for k in range(0, len(BEDCH), 24):
        f.write('  .byte %s\n' % ','.join('$%02x' % b for b in BEDCH[k:k + 24]))
    f.write('_snowbase:\n  .byte %s\n' % ','.join('$%02x' % b for c in SNOWY.values() for b in c))
    f.write('.segment "DATA"\n_snowbuf:\n  .byte %s\n.segment "GFX"\n' % ','.join('$%02x' % b for c in SNOWFL for b in c))
    f.write('_gfx_sprites:\n')
    for s in sprites:
        assert len(s) == 64
        for k in range(0, 64, 16):
            f.write('  .byte %s\n' % ','.join('$%02x' % b for b in s[k:k + 16]))
print('chars', len(chars), 'sprites', len(sprites))
