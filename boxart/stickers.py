#!/usr/bin/env python3
"""Builds the HTML pages that put 80s shop stickers on the box art: stickers.py OUTDIR FONTDIR

FONTDIR needs anton.woff2 and marker.woff2 (Anton and Permanent Marker, SIL OFL / Apache).
Screenshot #box of each page to get the finished cover.
"""
import math, pathlib, sys

HERE = pathlib.Path(__file__).resolve().parent
OUT, FONTS = pathlib.Path(sys.argv[1]).resolve(), pathlib.Path(sys.argv[2]).resolve()


def text(x, y, size, s, fill="#111", font="A", extra=""):
    return f'<text x="{x}" y="{y}" font-size="{size}" class="{font}" fill="{fill}" text-anchor="middle" {extra}>{s}</text>'


def put(x, y, rot, scale, body):
    return f'<g transform="translate({x} {y}) rotate({rot}) scale({scale})" filter="url(#stick)">{body}</g>'


def burst(r, n, fill, lines):
    p = " ".join(f"{(r if i % 2 else r * .86) * math.cos(math.pi * i / n):.1f},{(r if i % 2 else r * .86) * math.sin(math.pi * i / n):.1f}" for i in range(2 * n))
    return f'<polygon points="{p}" fill="{fill}"/><circle r="{r * .78}" fill="none" stroke="#fff" stroke-width="3"/>' + "".join(lines)


def c64(line1, line2):
    bars = "".join(f'<rect x="-98" y="{-8 + 8 * i}" width="196" height="8" fill="{c}"/>' for i, c in enumerate(["#c8362c", "#e8862a", "#f0d43c", "#4aa24a", "#3b5fb4"]))
    return ('<rect x="-104" y="-72" width="208" height="158" rx="12" fill="#e9e2cc"/><rect x="-98" y="-66" width="196" height="146" rx="8" fill="#2b2a6b"/>'
            + text(0, -17, 50, "C64 DISK", "#fff") + bars + text(0, 55, 22, line1, "#a9a4ff") + text(0, 75, 16, line2, "#fff"))


def pc(line1, line2):
    return ('<rect x="-104" y="-78" width="208" height="164" rx="4" fill="#d9d4c4"/><rect x="-97" y="-71" width="194" height="150" fill="#f4f1e6" stroke="#111" stroke-width="3"/>'
            '<rect x="-97" y="-71" width="194" height="66" fill="#111"/>' + text(-56, -18, 56, "PC", "#fff") + text(34, -43, 22, "LINUX +", "#7dff8a") + text(34, -17, 22, "WINDOWS", "#7dff8a")
            + text(0, 34, 36, line1, "#c8201c") + text(0, 64, 20, line2))


def web(line1, line2):
    return ('<rect x="-104" y="-74" width="208" height="160" rx="8" fill="#c9d3dc"/><rect x="-98" y="-68" width="196" height="24" rx="4" fill="#1f5fa8"/>'
            + "".join(f'<circle cx="{-86 + 15 * i}" cy="-56" r="5" fill="{c}"/>' for i, c in enumerate(["#ff5f56", "#ffbd2e", "#27c93f"]))
            + '<rect x="-98" y="-44" width="196" height="124" fill="#fff"/>' + text(0, 9, 46, "WEB GAME", "#1f5fa8") + text(0, 40, 22, line1) + text(0, 66, 18, line2, "#c8201c"))


def players(s):
    return '<rect x="-101" y="-29" width="202" height="58" rx="3" fill="#ffe14a"/>' + text(0, 14, 38, s)


def phone(line1, line2):
    return ('<rect x="-104" y="-50" width="208" height="134" rx="14" fill="#fff"/><rect x="-98" y="-44" width="196" height="122" rx="9" fill="#d81b7a"/>'
            '<path d="M-104,-58 v-20 q0,-34 104,-34 q104,0 104,34 v20 q0,8 -8,8 h-44 q-8,0 -8,-8 v-14 q-44,-8 -88,0 v14 q0,8 -8,8 h-44 q-8,0 -8,-8 z" fill="#f3e9c8" stroke="#111" stroke-width="4"/>'
            + text(0, -5, 32, "NETWORK PLAY", "#ffe14a") + text(0, 30, 25, line1, "#fff") + text(0, 62, 25, line2, "#fff"))


def rated(what, lines, letter="R", ink="#111", paper="#fff"):
    t = "".join(text(48, -24 + 23 * i, 20, l, ink) for i, l in enumerate(lines))
    return (f'<rect x="-124" y="-66" width="248" height="132" fill="{paper}"/><rect x="-118" y="-60" width="236" height="120" fill="none" stroke="{ink}" stroke-width="4"/>'
            f'<line x1="-28" y1="-60" x2="-28" y2="60" stroke="{ink}" stroke-width="4"/>' + text(-73, 32, 88, letter, ink) + text(-73, 52, 15, what, ink) + t)


def price(shop, was, now, paper="#ff7a1a"):
    zig = " ".join(f"{-92 + 8 * i},{-58 + (4 if i % 2 else 0)}" for i in range(24)) + " " + " ".join(f"{92 - 8 * i},{58 - (4 if i % 2 else 0)}" for i in range(24))
    return (f'<polygon points="{zig}" fill="{paper}"/>' + text(0, -30, 23, shop) + text(0, -4, 25, was, "#111", "M")
            + '<line x1="-46" y1="-2" x2="46" y2="-20" stroke="#c00" stroke-width="5"/>' + text(0, 40, 36, now, "#111", "M"))


def seal(ring, lines, metal="gold"):
    return (f'<circle r="82" fill="url(#{metal})"/><circle r="76" fill="none" stroke="#6b4a08" stroke-width="2"/><circle r="52" fill="none" stroke="#6b4a08" stroke-width="2"/>'
            '<path id="ring" d="M0,59 A59,59 0 1 1 0.1,59" fill="none"/>'
            f'<text class="A" font-size="17" fill="#4a3205"><textPath href="#ring" textLength="362">{ring}</textPath></text>' + "".join(lines))


COVERS = {
    "killcorridor": [
        put(166, 138, -9, .98, web("NO DISK, NO TAPE", "JUST ONE HTML FILE")),
        put(700, 134, 10, 1.02, burst(92, 18, "#e01b24", [text(0, -26, 25, "NOW WITH", "#fff"), text(0, 20, 48, "100%", "#ffe14a"), text(0, 44, 18, "MORE CORRIDOR", "#fff")])),
        put(186, 1010, -6, .98, rated("RATATATA", ["UNDER 17s", "MUST BRING", "THEIR OWN", "ZOMBIE"])),
        put(716, 990, 8, 1.0, price("ALELAARI", "299,-", "19,90 mk")),
    ],
}
COVERS["tappojoulu-pc"] = [
    put(152, 346, 5, .98, pc("6 SANTAS.", "WOULD NOT FIT IN 64K.")),
    put(142, 628, -13, .92, phone("MUM! GET OFF", "THE PHONE!")),
    put(738, 352, 14, .98, price("TIETOKONE-ALE", "399,-", "398,50", "#d8f02a")),
    put(150, 1020, 12, .98, burst(96, 18, "#2456c8", [text(0, -26, 24, "UP TO 6", "#fff"), text(0, 14, 40, "COUCHES", "#ffe14a"), text(0, 42, 21, "NOT INCLUDED", "#fff")])),
    put(748, 858, -17, .8, seal("CERTIFIED BY THE NORTH POLE IT DEPARTMENT ★ ", [text(0, -14, 21, "WORKS ON"), text(0, 14, 28, "MY SLEIGH"), text(0, 33, 13, "(TICKET CLOSED)")], "silver")),
    put(712, 1030, -4, .94, rated("KRAMPUS", ["NAUGHTY ONLY.", "NICE CHILDREN", "WILL GET", "SOCKS"], "K", "#fff", "#c0201c")),
]
COVERS["tappojoulu-c64"] = [
    put(148, 352, -10, .98, c64("ONLY 2 SANTAS", "FIT IN 64K")), put(429, 1095, -5, 1, players("1–2 PLAYERS")),
    put(740, 340, 9, .95, seal("SEAL OF QUESTIONABLE QUALITY ★ NORTH POLE ★ ", [text(0, -8, 27, "ELF"), text(0, 16, 22, "TESTED"), text(0, 34, 14, "(2 SURVIVED)")])),
    put(158, 1040, -6, .92, rated("REINDEER", ["CONTAINS GORE,", "TINSEL AND", "STRONG", "HO HO HO"])),
    put(734, 1006, 8, .96, burst(96, 18, "#1f8a3b", [text(0, -30, 21, "FRIENDS", "#fff"), text(0, 14, 45, "NOT", "#ffe14a"), text(0, 42, 24, "INCLUDED", "#fff")])),
    put(738, 876, -7, .74, price("JOULUALE", "249,-", "49,90 mk")),
    # slapped on for the 1.1 release, half over the old player count
    put(522, 1066, 11, .8, burst(96, 18, "#e01b24", [text(0, -28, 24, "NOW UP TO", "#fff"), text(0, 14, 44, "4 PLAYERS", "#ffe14a", extra='textLength="138" lengthAdjust="spacingAndGlyphs"'), text(0, 34, 15, "ADAPTER ALSO", "#fff"), text(0, 52, 15, "NOT INCLUDED", "#fff")])),
]

WEAR = {"killcorridor": 12, "tappojoulu-c64": 13, "tappojoulu-pc": 14}  # noise seeds, so that no two boxes are scratched alike

for name, stickers in COVERS.items():
    art = name.split("-")[0]  # both Tappojoulu boxes share a cover
    (OUT / f"{name}.html").write_text(f"""<!DOCTYPE html><meta charset="utf-8"><style>
@font-face{{font-family:A;src:url({(FONTS / 'anton.woff2').as_uri()})}}
@font-face{{font-family:M;src:url({(FONTS / 'marker.woff2').as_uri()})}}
body{{margin:0}} .A{{font-family:A}} .M{{font-family:M}} svg{{display:block}}</style>
<svg id="box" width="864" height="1152" viewBox="0 0 864 1152"><defs>
<linearGradient id="gold" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fff3b0"/><stop offset=".35" stop-color="#e2b23a"/><stop offset=".55" stop-color="#fff0a0"/><stop offset="1" stop-color="#b57d16"/></linearGradient>
<linearGradient id="silver" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fff"/><stop offset=".3" stop-color="#a9b8c9"/><stop offset=".5" stop-color="#f4e9ff"/><stop offset=".7" stop-color="#a8d8dc"/><stop offset="1" stop-color="#8590a0"/></linearGradient>
<filter id="stick" x="-20%" y="-20%" width="140%" height="140%">
<feTurbulence type="fractalNoise" baseFrequency=".035 .05" numOctaves="4" seed="{WEAR[name]}" result="n"/>
<feColorMatrix in="n" values="0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 -14 0 0 11.1" result="wear"/>
<feComposite in="SourceGraphic" in2="wear" operator="in" result="worn"/>
<feColorMatrix in="SourceAlpha" values="0 0 0 0 .86 0 0 0 0 .82 0 0 0 0 .74 0 0 0 1 0" result="paper"/>
<feMerge result="s"><feMergeNode in="paper"/><feMergeNode in="worn"/></feMerge>
<feColorMatrix in="n" values=".3 0 0 0 .77 .3 0 0 0 .76 .3 0 0 0 .72 0 0 0 0 1" result="dirt"/>
<feBlend in="s" in2="dirt" mode="multiply" result="d"/><feComposite in="d" in2="SourceAlpha" operator="in" result="done"/>
<feDropShadow in="done" dx="2" dy="4" stdDeviation="3" flood-opacity=".65"/></filter></defs>
<image href="{(HERE / (art + '.jpeg')).as_uri()}" width="864" height="1152"/>{''.join(stickers)}</svg>""")
