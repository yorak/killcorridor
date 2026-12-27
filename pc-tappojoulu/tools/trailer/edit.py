#!/usr/bin/env python3
"""Cuts the trailer: edit.py FILMDIR SOUNDDIR ARTDIR OUT.mp4 [from to | stills T T T...]

FILMDIR has name.mp4 and name.pcm of every shot in shots.txt (see trailer.go), SOUNDDIR the songs and
effects of the game as wav, ARTDIR the enlarged layers of the paintings (see layers/).
"""
import json, math, multiprocessing, multiprocessing.connection, pathlib, subprocess, sys
import cv2
import numpy as np
from PIL import Image, ImageDraw, ImageFont
from plan import *
from scenes import *

HERE = pathlib.Path(__file__).resolve().parent
ROOT = HERE.parents[2]
FILM, SOUND, ART, OUT = map(pathlib.Path, sys.argv[1:5])
FPS = 60
B = BAR


def font(name, size):
    return ImageFont.truetype(str(HERE.parents[1] / "assets/fonts" / f"{name}.ttf"), size)


# --- type -----------------------------------------------------------------------------------------

STEEL, GOLD, BLOOD = ((255, 255, 255), (150, 165, 190)), ((255, 240, 170), (214, 140, 30)), ((255, 70, 50), (120, 0, 6))
WHITE_ = ((255, 255, 255), (255, 255, 255))
made = {}


def title(s, f="hud", size=130, col=STEEL, track=0.0, wide=W - 90):
    """Text with a gradient and a glow, as BGRA."""
    key = (s, f, size, col, track, wide)
    if key in made:
        return made[key]
    ft, pad = font(f, size), 50
    w = [ft.getlength(c) + track * size for c in s]
    b = ft.getbbox(s)
    im = Image.new("L", (int(sum(w)) + 2 * pad, b[3] - b[1] + 2 * pad))
    d, x = ImageDraw.Draw(im), float(pad)
    for c, cw in zip(s, w):
        d.text((x, pad - b[1]), c, font=ft, fill=255)
        x += cw
    a = np.array(im).astype(np.float32) / 255
    k = np.clip((np.arange(a.shape[0]) - pad) / max(1, b[3] - b[1]), 0, 1)[:, None, None]
    rgb = np.array(col[0], np.float32) * (1 - k) + np.array(col[1], np.float32) * k
    sh = np.roll(cv2.GaussianBlur(a, (0, 0), 3), (6, 4), (0, 1))
    glow = cv2.GaussianBlur(a, (0, 0), 16)
    under = np.clip(np.maximum(sh * .95, glow * .85), 0, 1)
    al = a + under * (1 - a)
    out = np.zeros((*a.shape, 4), np.float32)
    out[..., :3] = (rgb * a[..., None] / np.maximum(al, 1e-3)[..., None])[..., ::-1]
    out[..., 3] = al * 255
    out = out.clip(0, 255).astype(np.uint8)
    if out.shape[1] > wide:
        out = cv2.resize(out, None, fx=wide / out.shape[1], fy=wide / out.shape[1], interpolation=cv2.INTER_AREA)
    made[key] = out
    return out


def stamp(img, t, cx, cy, z=1.0, alpha=1.0, rot=0.0):
    if alpha <= 0:
        return
    h, w = t.shape[:2]
    c, n = math.cos(rot) * z, math.sin(rot) * z
    bw, bh = (abs(c) * w + abs(n) * h) / 2 + 2, (abs(n) * w + abs(c) * h) / 2 + 2
    x0, y0, x1, y1 = max(0, int(cx - bw)), max(0, int(cy - bh)), min(W, int(cx + bw) + 1), min(H, int(cy + bh) + 1)
    if x1 <= x0 or y1 <= y0:
        return
    m = np.float32([[c, -n, cx - x0 - c * w / 2 + n * h / 2], [n, c, cy - y0 - n * w / 2 - c * h / 2]])
    p = cv2.warpAffine(t, m, (x1 - x0, y1 - y0), flags=cv2.INTER_LINEAR).astype(np.float32)
    a = p[..., 3:] / 255 * min(1, alpha)
    img[y0:y1, x0:x1] = (img[y0:y1, x0:x1] * (1 - a) + p[..., :3] * a).astype(np.uint8)


def calm(img, s, t, n, y=.76, size=112, col=STEEL, f="hud"):
    """A line that drifts towards you and fades."""
    if 0 < t < n:
        stamp(img, title(s, f, size, col, .14), W / 2, H * y, .94 + .05 * t, ease(t / .5) * ease((n - t) / .4))


def slam(img, s, t, n, y=.83, size=165, col=STEEL, f="hud", x=.5, rot=0.0, track=.02):
    """A line that hits the screen."""
    if 0 < t < n:
        stamp(img, title(s, f, size, col, track), W * x, H * y, 1 + 1.4 * max(0, 1 - t / .11) ** 2 + .025 * t, min(1, t / .05) * min(1, (n - t) / .07), rot)


# --- shots ----------------------------------------------------------------------------------------

class Clip:
    def __init__(s, name):
        s.name, s.cap, s.i, s.img = name, None, -1, None

    def at(s, sec):
        want = int(sec * FPS)
        if s.cap is None or want < s.i:
            s.cap = cv2.VideoCapture(str(FILM / f"{s.name}.mp4"))
            s.i = want - 1
            s.cap.set(cv2.CAP_PROP_POS_FRAMES, want)
        while s.i < want:
            ok, im = s.cap.read()
            if not ok:
                break
            s.img, s.i = im, s.i + 1
        return s.img.copy()


store = {}


def once(key, make):
    if key not in store:
        store[key] = make()
    return store[key]


peace = lambda: once("peace", lambda: Peace(Art(ART)))
forest = lambda: once("forest", lambda: Forest(Art(ART), EYES))
face = lambda: once("face", lambda: Face(Art(ART)))
battle = lambda: once("battle", lambda: Battle(Art(ART)))
sounds = []  # what the score needs to know about the clips


def black():
    return np.zeros((H, W, 3), np.uint8)


def quake(t, k, dur=.35):
    a = k * max(0, 1 - t / dur) ** 2 if t >= 0 else 0
    return (a * noise(t * 13, 1), a * noise(t * 15, 2))


def rating(t, n):
    img = np.full((H, W, 3), (52, 112, 24), np.uint8)
    for y, s, z in ((165, "THE FOLLOWING PREVIEW HAS BEEN APPROVED FOR", 62), (272, "ALL NAUGHTY AUDIENCES", 142), (385, "BY THE NORTH POLE RATING BOARD, WHICH IS MOSTLY ELVES", 50)):
        stamp(img, title(s, "hud", z, WHITE_, .05), W / 2, y)
    cv2.rectangle(img, (460, 500), (1460, 860), (255, 255, 255), 6)
    cv2.line(img, (800, 500), (800, 860), (255, 255, 255), 6)
    stamp(img, title("R", "hud", 330, WHITE_), 630, 650)
    stamp(img, title("REINDEER", "hud", 64, WHITE_, .06), 630, 818)
    for i, s in enumerate(("CONTAINS GORE, TINSEL", "AND STRONG HO HO HO.", "SOME ANTLERS MAY OFFEND.")):
        stamp(img, title(s, "hud", 66, WHITE_, .03), 1130, 590 + i * 92)
    stamp(img, title("GITHUB.COM/YORAK/KILLCORRIDOR", "hud", 40, WHITE_, .1), W / 2, 960)
    return cv2.convertScaleAbs(img, alpha=ease(t / .3) * ease((n - t) / .25))


def studio(t, n):
    img = black()
    once("studio snow", lambda: Parts(200, 40)).draw(img, t + 4, .9)
    stamp(img, title("KILLCORRIDOR PICTURES", "hud", 120, GOLD, .16), W / 2, H * .46, .95 + .03 * t, ease(t / .6) * ease((n - t) / .4))
    stamp(img, title("IN ASSOCIATION WITH NOBODY", "hud", 46, STEEL, .3), W / 2, H * .58, 1, ease((t - .5) / .5) * ease((n - t) / .4))
    return img


def act_peace(t, n):
    img = peace().draw(Cam(672, 395 - 14 * ease(t / n), 1.05, .16 * ease(t / n * .95)), t)
    calm(img, "IN A WORLD OF PEACE…", t - 1.6, 3.2)
    calm(img, "ONE TREE STANDS ALONE.", t - 5.6, 3.2)
    return cv2.convertScaleAbs(img, alpha=ease(t / 2.0))


def day(name, frm, text):
    def f(t, n):
        img = once(("clip", name, frm), lambda: Clip(name)).at(frm + t)
        once("day snow", lambda: Parts(120, 41)).draw(img, t, .5)
        floor(img)
        calm(img, text, t - .1, n - .1, .8, 120)
        return img
    f.clip = (name, frm, .5)
    return f


def outage(t, n):
    seq = [(.0, 1), (.55, .25), (.62, .9), (.75, .1), (.95, .7), (1.05, 0)]
    p = [v for a, v in seq if t >= a][-1]
    img = peace().draw(Cam(672, 381, 1.05, .16 + .02 * t), t + 9, p, snow=1.0, dark=.5 * ease((t - 1.8) / 1.2))
    return cv2.convertScaleAbs(img, alpha=ease((n - t) / .7))


def act_forest(t, n):
    now = FOREST + t
    left = ROAR - now
    if left > 0:
        shape = .75 * ease((now - EYES[-1] - .1) / 1.2)
        img = forest().draw(Cam(672, 378 - 40 * ease((t - 4) / 4), 1.05, .10 * ease(t / 8)), t, now, shape, ease((now - EYES[-1] + .35) / .3))
        calm(img, "BUT THIS YEAR…", t - 1.2, 2.2, .77)
        calm(img, "EVERYONE IS ON THE NAUGHTY LIST.", t - 4.0, 3.3, .77, 100, BLOOD)
        return cv2.convertScaleAbs(img, alpha=ease(t / .6))
    u = -left
    z = .10 + .36 * (1 - (1 - min(1, u / .9)) ** 3)
    img = forest().draw(Cam(672, 338 - 95 * ease(u / .4), 1.05, z, .012 * noise(u * 14), quake(u, 60, 1.6)), t, now, 1, 1, 1)
    return img if u < 1.35 else black()


NAMES = ["KRAMPUS", "TROLLS", "SNOWMAN", "ALL ELVES", "THE NEIGHBOURS"]


def paper(ticks=0):
    im = Image.new("RGBA", (1000, 1000), (232, 220, 190, 255))
    a = np.array(im).astype(np.float32)
    g = np.random.default_rng(8)
    a[..., :3] += cv2.resize(g.normal(0, 14, (60, 60, 1)).astype(np.float32), (1000, 1000), interpolation=cv2.INTER_CUBIC)[..., None]
    a[..., :3] += g.normal(0, 4, (1000, 1000, 1))
    im = Image.fromarray(a.clip(0, 255).astype(np.uint8))
    d = ImageDraw.Draw(im)
    d.text((500, 90), "NAUGHTY", font=font("logo", 150), fill=(150, 14, 16, 255), anchor="mm")
    d.line((170, 180, 830, 172), fill=(150, 14, 16, 255), width=7)
    for i, s in enumerate(NAMES):
        y = 270 + i * 138
        d.text((110, y), s, font=font("logo", 100), fill=(36, 28, 30, 255), anchor="lm")
        for j in range(2):
            if ticks > i + j * 5:
                x = 790 + 75 * j
                d.line((x, y + 5, x + 26, y + 40, x + 84, y - 52), fill=(180, 12, 14, 255), width=15, joint="curve")
    return np.array(im)[..., [2, 1, 0, 3]]


def act_list(t, n):
    """He made a list. He checked it twice. He reloaded."""
    if t < .4:
        return black()
    if t < 2.2:
        u = t - .4
        img = face().draw(Cam(672, 268 + 4 * u, 2.25 + .10 * u, home=(672, 268), roll=-.01), t, 0)
        slam(img, "HE MADE A LIST.", u - .1, 1.7, .78, 150)
        return cv2.convertScaleAbs(img, alpha=min(1, u / .08))
    if t < 4.1:
        u = t - 2.2
        img = np.full((H, W, 3), (20, 14, 12), np.uint8)
        k = min(10, max(0, int((u - .15) / .13)))
        stamp(img, once(("paper", k), lambda: paper(k)), W / 2, 470 - 40 * u, .70 + .05 * u, 1, -.045 + .01 * u)
        img = cv2.multiply(img, vig(), scale=1 / 255)
        slam(img, "HE CHECKED IT TWICE.", u - .1, 1.8, .815, 130)
        return img
    if t < SHOUT - FACE:
        u = t - 4.1
        k = 1 if u > .65 else 0
        img = battle().draw(Cam(700, 535 - 12 * u, 2.9 + .16 * u + .25 * k, shake=quake(u - .65, 26), home=(700, 535)), 3 + u * .3, {}, horde=0, booms=0, only=("hood",), dark=.35)
        if 0 < u - .65 < .1:
            img = cv2.add(img, (30, 60, 90, 0))
        slam(img, "HE RELOADED.", u - .65, 1.0, .80, 190, GOLD)
        return img
    u = t - (SHOUT - FACE)
    img = face().draw(Cam(672, 378 - 18 * ease(u / 1.5), 1.02, .05 + .20 * ease(u / 1.6), .01 * noise(u * 9), (9 * noise(u * 17), 9 * noise(u * 19, 3))), 5 + u, 1)
    return img if t < n - .42 else black()


def vignette():
    y, x = np.mgrid[-1:1:H * 1j, -1:1:W * 1j]
    v = np.clip(1.25 - .55 * (x * x + y * y), 0, 1) * 255
    return np.repeat(v[..., None], 3, 2).astype(np.uint8)


vig = lambda: once("vig", vignette)


def game(name, frm, text=None, col=STEEL, gain=.8, size=165):
    def f(t, n):
        z = 1.0 + .05 * t / n + .10 * max(0, 1 - t / .16) ** 2
        img = once(("clip", name, frm), lambda: Clip(name)).at(frm + t)
        sx, sy = quake(t, 22)
        img = cv2.warpAffine(img, np.float32([[z, 0, W / 2 * (1 - z) + sx], [0, z, H / 2 * (1 - z) + sy]]), (W, H), borderMode=cv2.BORDER_REPLICATE)
        flash(img, t)
        if text:
            floor(img)
            slam(img, text, t - .1, n - .1, size=size, col=col)
        return img
    f.clip = (name, frm, gain)
    return f


def floor(img):
    """Darkens the bottom a little, so that light type can be read on snow."""
    g = once("floor", lambda: np.repeat(np.repeat((255 * (1 - .62 * np.clip((np.arange(H) / H - .55) / .28, 0, 1)))[:, None, None], W, 1), 3, 2).astype(np.uint8))
    img[:] = cv2.multiply(img, g, scale=1 / 255)


def flash(img, t, k=.7):
    a = k * max(0, 1 - t / .15) ** 1.5
    if a > .01:
        img[:] = cv2.convertScaleAbs(img, alpha=1, beta=255 * a)


HEROES = [("minigun", (505, 470), 2.05, "SILENT NIGHT", "HAS NEVER BEEN SILENT", .70), ("saw", (650, 345), 3.0, "JACK FROSTBITE", "TRIMS TREES. AND TROLLS.", .70), ("flamer", (830, 370), 2.9, "CHESTNUT", "ROASTS ON AN OPEN FIRE", .30),
          ("cane", (900, 480), 2.1, "CANDY KLAUS", "SWEET. THEN SHARP.", .28), ("rifle", (385, 400), 2.7, "RUDOLF", "RED NOSE. REDDER SNOW.", .68), ("hood", (692, 480), 2.0, "SAINT NICK", "IS NOT ASKING", .5)]


def hero(i):
    n_, (x, y), z, name, line, tx = HEROES[i]

    def f(t, n):
        k = 1 - (1 - min(1, t / .30)) ** 3
        frozen = t > .42
        tt = 7.13 + i + min(t, .42)
        cam = Cam(672 + (x - 672) * k, 378 + (y - 378) * k, 1.1 + (z - 1.1) * k + .05 * t, home=(x, y), roll=.03 * (1 if i % 2 else -1) * k, shake=quake(t - .42, 24))
        fire = {n_: 1.0}
        if frozen:
            base = black()
            battle().behind(base, cam, tt, 1, 1, 0, 1)
            g = cv2.cvtColor(cv2.GaussianBlur(base, (0, 0), 5), cv2.COLOR_BGR2GRAY)
            g = cv2.convertScaleAbs(g, alpha=.62)
            img = battle().draw(cam, tt, fire, only=(n_,), base=cv2.merge([cv2.convertScaleAbs(g, alpha=.28), cv2.convertScaleAbs(g, alpha=.22), g]))
            u = t - .42
            side = 1 if tx < .5 else -1
            yb = 805
            cv2.fillPoly(img, [np.array([(0, yb - 16), (W, yb - 60), (W, yb + 160), (0, yb + 190)])], (14, 10, 12))
            cv2.line(img, (0, yb - 16), (W, yb - 60), (40, 40, 220), 9, cv2.LINE_AA)
            slide = 500 * max(0, 1 - u / .12) ** 2 * side
            stamp(img, title(name, "logo", 170, BLOOD, .02), W / 2 - slide, yb + 28, 1 + .03 * u, min(1, u / .05), -.022)
            stamp(img, title(line, "hud", 64, STEEL, .12), W / 2 + slide, yb + 140, 1, min(1, u / .08), -.004)
            flash(img, u, .9)
        else:
            img = battle().draw(cam, tt, fire, only=(n_,) if k > .6 else None)
        return img
    return f


def hush(t, n):
    k = t / n
    img = battle().draw(Cam(672, 392 + 20 * k, 1.04, .02 + .13 * ease(k), shake=(3 * noise(t * 5) * k, 0)), 40 + t * .55, {}, rush=.55 * k * k, booms=0, dark=.38 - .1 * k)
    calm(img, "THIS CHRISTMAS…", t - .5, 1.6, .20)
    calm(img, "NOT A CREATURE WILL BE STIRRING.", t - 2.3, 2.4, .20, 100)
    return img


def ho(t, n):
    i = min(2, int(t / .4))
    u = t - .4 * i
    who, x, y, z = (("minigun", 480, 520, 2.1), ("cane", 900, 450, 2.0), ("hood", 692, 470, 2.2))[i]
    img = battle().draw(Cam(x, y, z + .3 * u, home=(x, y), shake=quake(u, 45)), 60 + t, {who: 1.0, "all": .8}, rush=.4)
    flash(img, u, .9)
    slam(img, "HO.", u, .4, .5, 560, BLOOD, "logo")
    return img


def fight(x=672, y=385, z0=1.05, z1=1.12, c0=.0, c1=.1, t0=0, roll=0.0, near=False):
    def f(t, n):
        k = t / n
        cam = Cam(x, y, z0 + (z1 - z0) * k, c0 + (c1 - c0) * k, roll + .006 * noise(t * 8), tuple(a + b for a, b in zip(quake(t, 30), (6 * noise(t * 21), 6 * noise(t * 23, 5)))), (x, y) if near else (W / FIT / 2, PH / 2))
        img = battle().draw(cam, 70 + t0 + t, {"all": 1.0}, rush=.5 + .5 * k)
        flash(img, t, .5)
        return img
    return f


def last_stand(t, n):
    k = t / n
    img = battle().draw(Cam(672, 392, 1.04, .30 - .30 * ease(k), .008 * noise(t * 8), (8 * noise(t * 21), 8 * noise(t * 23, 5))), 90 + t, {"all": 1.0}, rush=1)
    flash(img, t, .5)
    w = ease((t - n + .7) / .7)
    return cv2.addWeighted(img, 1 - w, np.full_like(img, 255), w, 0)


def logo():
    im = cv2.imread(str(ART / "tappojoulu.png"))
    k = im.shape[1] / 864
    sky = cv2.GaussianBlur(cv2.resize(im[int(60 * k):int(380 * k), int(70 * k):int(790 * k)], (480, 270)), (0, 0), 26)
    store["sky"] = cv2.resize(sky, (W, H), interpolation=cv2.INTER_CUBIC)
    im = im[int(72 * k):int(292 * k), int(66 * k):int(798 * k)]
    im = cv2.resize(im, (1780, int(1780 * im.shape[0] / im.shape[1])), interpolation=cv2.INTER_AREA if k > 2.5 else cv2.INTER_CUBIC)
    h, w = im.shape[:2]
    y, x = np.mgrid[0:h, 0:w].astype(np.float32)
    a = np.clip(np.minimum(np.minimum(x, w - x) / 150, np.minimum(y, h - y) / 90), 0, 1)
    f = im.astype(np.float32)
    return np.dstack([im, (a * a * (3 - 2 * a) * 255).astype(np.uint8)]), np.clip((f.min(2) - 70) / 110, 0, 1)


def name(t, n):
    if t < TITLE - WHITE:
        return cv2.convertScaleAbs(np.full((H, W, 3), 255, np.uint8), alpha=max(0, 1 - t / .5) ** 1.5)
    u = t - (TITLE - WHITE)
    img = black()
    lg, shine = once("logo", logo)
    img = cv2.multiply(store["sky"], vig(), scale=1 / 255 * .62 * ease((n - t) / .35))
    embers = once("title embers", lambda: Parts(220, 50))
    light(img, np.array([[1., 0, 0], [0, 1., 0]]), W / 2, H * .47, 900, (60, 20, 190), .9 * min(1, u / .4) + .4 * max(0, 1 - u / .5))
    p = lg.copy()
    h, w = lg.shape[:2]
    d = np.exp(-((np.arange(w)[None] + np.arange(h)[:, None] * .5 - (u - .5) / 1.5 * (w + 400)) / 70) ** 2) * shine
    p[..., :3] = np.clip(p[..., :3] + d[..., None] * 170, 0, 255).astype(np.uint8)
    z = .90 + .045 * u + 1.2 * max(0, 1 - u / .13) ** 2
    sx, sy = quake(u - .1, 40, .6)
    stamp(img, p, W / 2 + sx, H * .46 + sy, z, min(1, u / .06) * ease((n - t) / .35))
    embers.draw(img, u + 3, 1, True)
    stamp(img, title("THE KILLER XMAS", "hud", 74, STEEL, .55), W / 2, H * .74, 1 + .02 * u, ease((u - .8) / .5) * ease((n - t) / .35))
    flash(img, u, .9)
    return img


QUOTE = [("“MY BEARD IS ON FIRE!”", "SANTA NO. 4", 5), ("“TWO OF US SURVIVED.”", "ELF TESTING DEPARTMENT", 5), ("“HE SHOT MY SNOWMAN.”", "A NEIGHBOUR", 1)]


def quotes(t, n):
    i = min(2, int(t / 1.4))
    u = t - 1.4 * i
    img = battle().draw(Cam((490, 850, 672)[i] + 15 * u, 400, 1.55), 120 + t, {"all": .8})
    img = cv2.convertScaleAbs(cv2.GaussianBlur(img, (0, 0), 11), alpha=.36)
    q, who, stars = QUOTE[i]
    a = min(1, u / .06) * min(1, (1.4 - u) / .06)
    z = 1 + .4 * max(0, 1 - u / .1) ** 2 + .03 * u
    for j in range(5):
        c = np.array([(math.cos(-math.pi / 2 + math.pi * k / 5) * (38 if k % 2 == 0 else 16) + W / 2 + (j - 2) * 96, math.sin(-math.pi / 2 + math.pi * k / 5) * (38 if k % 2 == 0 else 16) + 330) for k in range(10)])
        cv2.fillPoly(img, [c.astype(np.int32)], (60, 200, 255) if j < stars else (70, 70, 76), cv2.LINE_AA)
    stamp(img, title(q, "hud", 190, STEEL, .02), W / 2, H * .5, z, a)
    stamp(img, title("— " + who, "hud", 72, GOLD, .15), W / 2, H * .66, 1, a)
    return img


BILLING = ["KILLCORRIDOR PICTURES PRESENTS  A COUCH CO-OP DISASTER  “TAPPOJOULU”  STARRING SANTA  SANTA  SANTA  SANTA  SANTA  AND SANTA",
           "WITH GRAND KRAMPUS AS HIMSELF  CATERING BY ELVES  ELVES BY CATERING  STUNTS BY ACCIDENT  TREE BY NATURE  NO SNOWMAN WAS CONSULTED"]


def card(t, n):
    cover = once("cover", lambda: cv2.resize(cv2.imread(str(ROOT / "boxart/tappojoulu-pc-stickers.jpg")), (683, 910), interpolation=cv2.INTER_AREA))
    img = cv2.convertScaleAbs(cv2.GaussianBlur(peace().draw(Cam(672 + 8 * t, 378, 1.25), t + 30), (0, 0), 13), alpha=.42)
    k = min(1, t / .22)
    z, a = 1 + 1.6 * (1 - k) ** 2, -.07 - .25 * (1 - k)
    box = once("cover rgba", lambda: np.dstack([cover, np.full(cover.shape[:2], 255, np.uint8)]))
    shade = once("cover shade", lambda: cv2.GaussianBlur(cv2.copyMakeBorder(np.dstack([cover * 0, np.full(cover.shape[:2], 200, np.uint8)]), 60, 60, 60, 60, cv2.BORDER_CONSTANT, value=(0, 0, 0, 0)), (0, 0), 20))
    sx, sy = quake(t - .2, 30)
    stamp(img, shade, 470 + sx, 505 + sy, z, 1, a)
    stamp(img, box, 450 + sx, 478 + sy, z, 1, a)
    once("card embers", lambda: Parts(140, 60)).draw(img, t, 1, True)
    for at, s, f, size, col, y in ((.9, "TAPPOJOULU", "logo", 200, BLOOD, 185), (1.4, "1–6 PLAYERS. ONE COUCH.", "hud", 100, STEEL, 360), (1.9, "NO SURVIVORS.", "hud", 100, STEEL, 470),
                                   (2.6, "FREE FOR LINUX AND WINDOWS", "hud", 74, GOLD, 640), (2.6, "GITHUB.COM/YORAK/KILLCORRIDOR", "hud", 66, ((190, 228, 255), (110, 180, 235)), 735)):
        slam(img, s, t - at, 99, y / H, size, col, f, 1370 / W)
    for i, s in enumerate(BILLING):
        stamp(img, title(s, "hud", 34, ((190, 190, 196), (190, 190, 196)), .07, 1700), W / 2, 1000 + i * 40, 1, ease((t - 3) / .6))
    return cv2.convertScaleAbs(img, alpha=ease((n - t) / .7))


def sting(t, n):
    img = peace().draw(Cam(672, 381, 1.05, .10 + .015 * t), t + 50, 1)
    return cv2.convertScaleAbs(img, alpha=ease(t / .8))


def scare(t, n):
    img = peace().draw(Cam(672, 381, 1.05, .15, shake=quake(t, 50, 1)), 53 + t, 0)
    bars(img, 1)
    z = 2.0 + 2.6 * (1 - (1 - min(1, t / .22)) ** 3) + .5 * t
    m = np.array([[z * FIT, 0, W / 2 - 672 * z * FIT + 18 * noise(t * 22)], [0, z * FIT, H * .52 - 250 * z * FIT + 18 * noise(t * 25, 3)]])
    draw(img, forest().he, m, gain=1.5)
    draw(img, forest().his, m, 1, gain=1.4, add=True)
    for x in (656, 684):
        light(img, m, x, 240, 15, (30, 30, 255), 1.2)
    flash(img, t, .6)
    return img


def last(t, n):
    img = black()
    calm(img, "NO ELVES WERE HARMED.", t - .3, 1.5, .5, 100)
    calm(img, "(TWO SURVIVED.)", t - 1.9, 1.4, .5, 100)
    return img


CUTS = [(RATING, rating), (STUDIO, studio), (PEACE, act_peace), (DAYS, day("dig", .6, "A TIME FOR DIGGING.")), (DAYS + 1.45, day("walls", .6, "FOR SHARP STICKS.")), (DAYS + 2.9, day("gifts", 1.4, "AND FOR GIVING.")),
        (OUTAGE, outage), (FOREST, act_forest), (FACE, act_list),
        (DROP, game("crowd", 1.0, "THE HORDE IS COMING TO TOWN")), (DROP + 2 * B, game("build", .8, "BY DAY, BUILD THE CORRIDOR.")), (DROP + 4 * B, game("impale", .8, "BY NIGHT, FILL IT.")), (DROP + 5 * B, game("minigun", 1.0)),
        (DROP + 6 * B, game("hudfight", 1.0, "1–6 SANTAS. ONE COUCH."))] + [(CARDS + i * B, hero(i)) for i in range(6)] + [
        (RULES, game("friend", .5, "FRIENDLY FIRE: ALWAYS ON")), (RULES + 2 * B, game("ghost", 1.0, "DEAD? LEAD THE HORDE.")), (RULES + 4 * B, game("boss", .8, "MEET THE GRAND KRAMPUS", BLOOD)),
        (HUSH, hush), (BATTLE, ho), (BATTLE + B, fight(c1=.08)), (BATTLE + 2 * B, fight(480, 540, 1.9, 2.1, near=True, t0=2)), (BATTLE + 2.5 * B, game("flame", 1.2)),
        (BATTLE + 3 * B, fight(655, 350, 2.6, 2.9, near=True, t0=3, roll=-.03)), (BATTLE + 3.5 * B, fight(960, 350, 2.0, 2.2, near=True, t0=4)), (BATTLE + 4 * B, game("boom", .9)), (BATTLE + 4.5 * B, fight(430, 535, 1.75, 1.85, near=True, t0=5)),
        (BATTLE + 5 * B, fight(690, 470, 2.0, 2.4, near=True, t0=6)), (BATTLE + 5.5 * B, last_stand), (WHITE, name), (QUOTES, quotes), (CARD, card), (STING, sting), (SCARE, scare), (LAST, last)]


def bars(img, k):
    h = int(132 * k)
    if h > 0:
        img[:h] = 0
        img[H - h:] = 0


def frame(now):
    i = max(j for j, c in enumerate(CUTS) if c[0] <= now + 1e-6)
    at, f = CUTS[i]
    n = (CUTS[i + 1][0] if i + 1 < len(CUTS) else END) - at
    img = f(max(0, now - at), n)
    if STUDIO <= now < DROP or STING <= now < SCARE:
        bars(img, 1)
    elif DROP <= now < DROP + .25:
        bars(img, 1 - (now - DROP) / .25)
    elif HUSH <= now < BATTLE:
        bars(img, ease((now - HUSH) / .8))
    return img


def cues():
    out = []
    for i, (at, f) in enumerate(CUTS):
        if hasattr(f, "clip"):
            nm, frm, g = f.clip
            out.append((nm, at, CUTS[i + 1][0] - at, frm, g * (.55 if at < DROP else 1)))
    out += [("minigun", BATTLE + 1.2, 1.2, .5, .7), ("flame", BATTLE + 2.4, .6, .5, .7), ("boom", WHITE - 1.8, 1.8, .9, .8), ("minigun", BATTLE + 6, 1.8, 1.0, .7)]
    return out


def render(first, last_, out):
    ff = subprocess.Popen(["ffmpeg", "-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "bgr24", "-s", f"{W}x{H}", "-r", str(FPS), "-i", "-", "-c:v", "libx264", "-preset", "medium", "-threads", "1",
                           "-crf", "23", "-maxrate", "8M", "-bufsize", "14M", "-pix_fmt", "yuv420p", str(out)], stdin=subprocess.PIPE)
    for i in range(first, last_):
        ff.stdin.write(np.ascontiguousarray(frame(i / FPS)).tobytes())
    ff.stdin.close()
    sys.exit(ff.wait())


def main():
    cv2.setNumThreads(1)
    if "stills" in sys.argv:
        ts = [float(eval(a)) for a in sys.argv[6:]]
        ims = [cv2.resize(frame(t), (640, 360), interpolation=cv2.INTER_AREA) for t in ts]
        while len(ims) % 3:
            ims.append(ims[0] * 0)
        cv2.imwrite(str(OUT), np.vstack([np.hstack(ims[i:i + 3]) for i in range(0, len(ims), 3)]))
        return
    lo, hi = (float(sys.argv[5]), float(sys.argv[6])) if len(sys.argv) > 6 else (0, END)
    js, wav = OUT.with_suffix(".json"), OUT.with_suffix(".wav")
    js.write_text(json.dumps(cues()))
    score = subprocess.Popen([sys.executable, str(HERE / "score.py"), str(FILM), str(SOUND), str(wav), str(js)])
    n = 12  # short pieces, so that the four workers finish together
    ends = [round((lo + (hi - lo) * i / n) * FPS) for i in range(n + 1)]
    parts = [OUT.with_suffix(f".{i}.mp4") for i in range(n)]
    todo, busy = list(range(n)), []
    while todo or busy:
        while todo and len(busy) < 4:
            i = todo.pop(0)
            p = multiprocessing.Process(target=render, args=(*ends[i:i + 2], parts[i]))
            p.start()
            busy.append(p)
        multiprocessing.connection.wait([p.sentinel for p in busy])
        for p in [p for p in busy if p.exitcode is not None]:
            if p.exitcode:
                sys.exit("rendering failed")
            busy.remove(p)
    if score.wait():
        sys.exit("no sound")
    names = OUT.with_suffix(".txt")
    names.write_text("".join(f"file '{p}'\n" for p in parts))
    subprocess.run(["ffmpeg", "-y", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", str(names), "-ss", str(lo), "-t", str(hi - lo), "-i", str(wav),
                    "-map", "0:v", "-map", "1:a", "-c:v", "copy", "-c:a", "aac", "-b:a", "224k", "-movflags", "+faststart", str(OUT)], check=True)
    [p.unlink() for p in [*parts, names]]


main()
