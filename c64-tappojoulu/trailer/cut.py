#!/usr/bin/env python3
"""Cuts the C64 trailer: cut.py FILMDIR ARTDIR OUT.mp4 [stills T T T...]

FILMDIR has what film/ recorded from the emulator, ARTDIR the enlarged layers of the paintings
(pc-tappojoulu/tools/trailer/layers). Fifty frames a second, as the machine makes them.
"""
import json, math, multiprocessing, multiprocessing.connection, os, pathlib, runpy, subprocess, sys
import cv2
import numpy as np
from PIL import Image, ImageDraw

HERE = pathlib.Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(ROOT / "pc-tappojoulu/tools/trailer"))
from lettering import *
from scenes import *
from timeline import *

FILM, ART, OUT = map(pathlib.Path, sys.argv[1:4])
FPS = 50
STEEL, GOLD, BLOOD, WHITE = ((255, 255, 255), (150, 165, 190)), ((255, 240, 170), (214, 140, 30)), ((255, 70, 50), (120, 0, 6)), ((255, 255, 255), (255, 255, 255))
store = {}


def once(key, make):
    if key not in store:
        store[key] = make()
    return store[key]


def black():
    return np.zeros((H, W, 3), np.uint8)


def pop(t, big=.6, sec=.13):
    """Scale of something that slams into place."""
    return 1 + big * max(0, 1 - t / sec) ** 2


def write(img, s, t, n, y=.8, size=130, col=STEEL, f="hud", track=.04, x=.5, slam=False):
    a = min(1, t / (.05 if slam else .35)) * min(1, max(0, n - t) / .2)
    stamp(img, title(s, f, size, col, track), W * x, H * y, pop(t) if slam else 1 + .012 * t, a)
    return img


# --- the machine ------------------------------------------------------------------------------------

BLACK, WHT, RED, CYAN, PURPLE, GREEN, BLUE, YELLOW, ORANGE, BROWN, PINK, DGREY, GREY, LGREEN, LBLUE, LGREY = [
    np.array(c[::-1], np.uint8) for c in ((0, 0, 0), (255, 255, 255), (190, 80, 105), (150, 245, 222), (180, 80, 250), (118, 214, 72), (62, 80, 240), (255, 250, 100), (196, 115, 40),
                                          (120, 90, 0), (240, 140, 150), (90, 90, 90), (135, 135, 135), (190, 255, 150), (135, 150, 255), (190, 190, 190))]
ROM = np.unpackbits(np.fromfile("/usr/share/vice/C64/chargen-901225-01.bin", np.uint8).reshape(-1, 8, 1), axis=2)


def petscii(s, col, scale=8, edge=True):
    """Text in the machine's own letters, as BGRA."""
    key = ("pet", s, tuple(col), scale, edge)

    def make():
        codes = [ord(c) - 64 if "A" <= c <= "Z" else ord(c) for c in s]
        m = np.hstack([ROM[c] for c in codes])
        m = np.pad(m, 2).repeat(scale, 0).repeat(scale, 1)
        out = np.zeros((*m.shape, 4), np.uint8)
        out[m > 0] = (*[int(c) for c in col], 255)
        if edge:
            dark = cv2.dilate(m, np.ones((scale * 2 + 1,) * 2, np.uint8))
            dark = np.maximum(dark, np.roll(dark, (scale, scale), (0, 1)))
            out[(dark > 0) & (m == 0)] = (0, 0, 0, 255)
        return out
    return once(key, make)


def pet(img, s, t, y, col=WHT, scale=10, x=.5, slam=True, z=1.0):
    if t >= 0:
        stamp(img, petscii(s, col, scale), W * x, H * y, z * (pop(t, .5, .1) if slam else 1))
    return img


def shot(name, i):
    """The visible part of a frame: 384x216, one fifth of the picture."""
    im = cv2.imread(str(FILM / name / f"{i:05d}.png"))
    assert im is not None, (name, i)
    return im[28:244]


def glass():
    y, x = np.mgrid[0:H, 0:W].astype(np.float32)
    u, v = (x - W / 2) / (W / 2), (y - H / 2) / (H / 2)
    r = u * u + v * v
    lines = np.array([.74, 1, 1.04, 1, .86], np.float32)[np.mgrid[0:H, 0:W][0] % 5]
    return (1 - .24 * r ** 1.5)[..., None], lines[..., None]


def crt(small, x=192, y=108, z=1.0, gain=1.0, roll=0.0, shift=(0, 0)):
    """The little picture on a big tube. x, y: what is in the middle, z: how close."""
    big = small.repeat(5, 0).repeat(5, 1)
    big = big.astype(np.float32)
    vig, lines = once("glass", glass)
    big *= lines[:big.shape[0], :big.shape[1]]
    if z != 1 or (x, y) != (192, 108) or roll or shift != (0, 0):
        c, s = math.cos(roll) * z, math.sin(roll) * z
        m = np.float32([[c, -s, W / 2 + shift[0] - c * x * 5 + s * y * 5], [s, c, H / 2 + shift[1] - s * x * 5 - c * y * 5]])
        big = cv2.warpAffine(big, m, (W, H), flags=cv2.INTER_LINEAR, borderMode=cv2.BORDER_REPLICATE)
    q = cv2.resize(big, (W // 8, H // 8), interpolation=cv2.INTER_AREA)
    big += .32 * cv2.resize(cv2.GaussianBlur(q, (0, 0), 3.2), (W, H))
    return np.clip(big * vig * gain, 0, 255).astype(np.uint8)


def art64():
    """The game's own characters and sprites, drawn from gfx.py."""
    old, out, cwd = sys.argv, sys.stdout, os.getcwd()
    sys.argv, sys.stdout = ["gfx.py", os.devnull], open(os.devnull, "w")
    g = runpy.run_path(str(HERE.parent / "gfx.py"))
    sys.argv, sys.stdout = old, out
    return g


def glyph(rows, cols):
    """Bytes of a multicolour character or sprite as a small BGRA picture; its pixels are twice as wide as high."""
    bits = np.unpackbits(np.array(rows, np.uint8), axis=1)
    v = bits[:, ::2] * 2 + bits[:, 1::2]
    im = np.zeros((*v.shape, 4), np.uint8)
    for k, c in enumerate(cols, 1):
        im[v == k] = (*[int(a) for a in c], 255)
    return im


def char(code, own):
    return glyph(np.array(once("gfx", art64)["chars"][code])[:, None], (RED, DGREY, own))


def elf(i, own):
    return glyph(np.array(once("gfx", art64)["sprites"][i][:63]).reshape(21, 3), (PINK, own, RED))[:13, :6]


def snow64(t, k=1.0):
    """A night sky of three characters."""
    small = np.zeros((216, 384, 3), np.uint8)
    for i in range(int(420 * k)):
        x, y = rand(i, 1) * 384 + t * 26, rand(i, 2) * 216 + t * (30 + 20 * rand(i, 3))
        small[int(y) % 216, int(x) % 384 // 2 * 2:][:2] = 235
    return small


def giant(img, im, t, x=.5, y=.47, px=46, measure=True):
    """Every pixel of it, two to one, with a ruler."""
    h, w = im.shape[:2]
    a = im.repeat(px, 0).repeat(px * 2, 1)
    a[::px], a[:, ::px * 2] = a[::px] // 2, a[:, ::px * 2] // 2
    a[::px, :, 3], a[:, ::px * 2, 3] = a[1::px, :, 3], a[:, 1::px * 2, 3]
    stamp(img, a, W * x, H * y, pop(t, .35))
    if measure and t > .35:
        x0, x1, y0, y1 = int(W * x - w * px), int(W * x + w * px), int(H * y - h * px / 2), int(H * y + h * px / 2)
        c = tuple(int(v) for v in YELLOW)
        for p, q in (((x0, y0 - 28), (x1, y0 - 28)), ((x1 + 40, y0), (x1 + 40, y1))):
            cv2.line(img, p, q, c, 6)
        pet(img, str(w), t - .35, (y0 - 70) / H, YELLOW, 7, x)
        pet(img, str(h), t - .35, y, YELLOW, 7, (x1 + 95) / W)
    return img


# --- act one: the price of memory -------------------------------------------------------------------

def rating(t, n):
    img = np.full((H, W, 3), (52, 112, 24), np.uint8)
    for y, s, z in ((165, "THE FOLLOWING PREVIEW HAS BEEN APPROVED FOR", 62), (272, "ALL 8-BIT AUDIENCES", 142), (385, "BY PEOPLE WHO STILL OWN A JOYSTICK", 50)):
        stamp(img, title(s, "hud", z, WHITE, .05), W / 2, y)
    cv2.rectangle(img, (460, 500), (1460, 860), (255, 255, 255), 6)
    cv2.line(img, (800, 500), (800, 860), (255, 255, 255), 6)
    stamp(img, title("R", "hud", 330, WHITE), 630, 650)
    stamp(img, title("RUN/STOP", "hud", 66, WHITE, .03), 630, 812)
    for i, s in enumerate(("CONTAINS 16 COLOURS,", "VERY SQUARE GORE", "AND SCENES OF LOADING.")):
        stamp(img, title(s, "hud", 66, WHITE, .02), 1130, 590 + i * 92)
    stamp(img, title("GITHUB.COM/YORAK/KILLCORRIDOR", "hud", 44, WHITE, .05), W / 2, 960)
    return (img * min(1, t / .15, (n - t) / .3)).astype(np.uint8)


def video(name, i):
    """A picture of a generated clip, see make.sh."""
    n = once("len" + name, lambda: len(list((FILM / "video" / name).glob("*.jpg"))))
    img = cv2.imread(str(FILM / "video" / name / f"{min(n, max(1, i)):04d}.jpg"))
    assert img is not None, (name, i)
    return img


def server(t, n):
    img, v = black(), video("server", 1 + round(t * 50))
    f = v.astype(np.float32) / 255
    red = np.clip((f[..., 2] - np.maximum(f[..., 0], f[..., 1])) * 3, 0, 1)  # the eyes and their glow stay
    red = cv2.GaussianBlur(cv2.morphologyEx(red, cv2.MORPH_CLOSE, np.ones((45, 45), np.uint8), borderType=cv2.BORDER_REPLICATE), (0, 0), 2)[..., None]  # white hot inside
    v = (255 * f * (red + (1 - red) * .5 * f.max(2, keepdims=True) ** .45)).astype(np.uint8)
    y = (H - v.shape[0]) // 2
    img[y:y + v.shape[0]] = v
    img[y + v.shape[0] - 260:y + v.shape[0]] = (img[y + v.shape[0] - 260:y + v.shape[0]] * np.linspace(1, .3, 260)[:, None, None]).astype(np.uint8)
    img = (img * ease(min(1, t / 1.2)) * ease(min(1, max(0, n - t) / .5))).astype(np.uint8)
    write(img, "IN A WORLD…", t - .4, 1.3, .81, 96, track=.14) if .4 < t < 1.7 else None
    return write(img, "WHERE MEMORY COSTS MORE THAN A CAR…", t - 1.75, n - 1.85, .81, 96, track=.08) if t > 1.75 else img


def tag(lines, col=(30, 125, 255), ink=(20, 20, 20)):
    def make():
        im = Image.new("RGBA", (470, 290))
        d = ImageDraw.Draw(im)
        d.rounded_rectangle((8, 8, 461, 281), 16, (*col[::-1], 255), (255, 255, 255, 255), 5)
        for s, y, z, cross in lines:
            f = font("hud", z)
            w = d.textlength(s, font=f)
            d.text((235 - w / 2, y), s, font=f, fill=(*ink, 255))
            if cross:
                d.line((235 - w / 2 - 14, y + z * .75, 235 + w / 2 + 14, y + z * .45), fill=(200, 0, 0, 255), width=9)
        return np.array(im)[..., [2, 1, 0, 3]]
    return once(("tag", str(lines)), make)


def spot(k=1.0, x=.5):
    yy, xx = np.mgrid[0:H, 0:W].astype(np.float32)
    cone = np.exp(-((xx - W * x) / (210 + .42 * yy)) ** 2) * (.25 + .4 * yy / H)
    floor = np.exp(-(((xx - W * x) / 700) ** 2 + ((yy - 850) / 130) ** 2) * 1.4)
    return ((cone * .5 + floor * .8)[..., None] * np.array((150, 84, 92)) * k).clip(0, 255).astype(np.uint8)


def stick(t, n):
    """The price climbs, the hand comes, and the tag goes with the goods."""
    k = 1 + int(t * 24)
    img = video("ram", k).copy()
    if k > 122:  # the clip ends, the dust does not
        img = cv2.convertScaleAbs(img, alpha=1 + .02 * noise(t * 2))
    up = np.interp(t * 24 + 1, (113, 114, 115, 116, 117, 118, 119, 120), (0, 4, 40, 112, 232, 420, 660, 950))
    prices = [[("WAS", 26, 60, 0), ("99,-", 105, 130, 0)], [("99,-", 20, 80, 1), ("999,-", 110, 130, 0)], [("999,-", 20, 80, 1), ("1 KIDNEY", 118, 110, 0)]]
    i = sum(t > p for p in PRICES) - 1
    if i >= 0 and up < 940:
        at = lambda im, j: stamp(im, tag(prices[i]), 1470, 770 - up - j, pop(t - PRICES[i], .35), 1, -.12 - up / 2500)
        if up < 5:
            at(img, 0)
        else:  # it smears as the picture does
            many = np.zeros(img.shape, np.float32)
            for j in range(12):
                im = img.copy()
                at(im, j * 9)
                many += im
            img = (many / 12).astype(np.uint8)
    if t > SOLD:
        stamp(img, tag([("SOLD", 20, 130, 0), ("TO AN AI", 165, 80, 0)], (60, 60, 230), (255, 255, 255)), W / 2, H * .53, pop(t - SOLD, 1.35, .18), 1, -.09)
    if t > TOOK[0]:
        img[-260:] = (img[-260:] * np.linspace(1, 1 - .7 * min(1, (t - TOOK[0]) / .4), 260)[:, None, None]).astype(np.uint8)
        write(img, "THE MACHINES", t - TOOK[0], TOOK[1] - TOOK[0], .92, 92, track=.08)
    if t > TOOK[1]:
        write(img, "TOOK IT ALL.", t - TOOK[1], n - TOOK[1] - .1, .92, 92, track=.08, slam=True)
    return (img * min(1, max(0, n - t) / .25)).astype(np.uint8)


def cursor(img, t):
    if t * 1.6 % 1 < .55:
        img[500:580, 920:1000] = LBLUE
    return img


def stuck(t, n):
    img = cursor(black(), t) if t > 1.75 else black()
    if t < 1.75:
        return write(img, "CAN'T AFFORD TO UPGRADE?", t - .2, 1.55, .5, 130, track=.06) if t > .2 else img
    return write(img, "STILL STUCK ON A COMMODORE 64?", t - 1.75, n - 1.75, .7, 120, track=.05) if t > 1.75 else img


def good(t, n):
    img = crt(np.full((216, 384, 3), LBLUE), gain=max(0, 1 - t / .35)) if t < .35 else black()
    stamp(img, title("GOOD.", "hud", 420, BLOOD, .03), W / 2, H / 2, pop(t, .8, .12) + .02 * t, 1)
    return img


# --- act two: the machine ---------------------------------------------------------------------------

def screen(lines, cur=None, blink=0.0):
    im = np.full((272, 384, 3), LBLUE, np.uint8)
    im[36:236, 32:352] = BLUE
    for y, s in enumerate(lines):
        for x, c in enumerate(s):
            code = ord(c) - 64 if "A" <= c <= "Z" else ord(c)
            im[36 + y * 8:44 + y * 8, 32 + x * 8:40 + x * 8][ROM[code] > 0] = LBLUE
    if cur and blink * 1.6 % 1 < .55:
        im[36 + cur[1] * 8:44 + cur[1] * 8, 32 + cur[0] * 8:40 + cur[0] * 8] = LBLUE
    return im[28:244]


HELLO = ["", "    **** COMMODORE 64 BASIC V2 ****", "", " 64K RAM SYSTEM  38911 BASIC BYTES FREE", "", "READY."]
LOAD = 'LOAD"*",8,1'


def boot(t, n):
    k = int(max(0, t - .5) * 12)
    lines = HELLO + [LOAD[:k]]
    img = crt(screen(lines, (min(k, len(LOAD)), 6), t), 192 - 70 * ease(t / 1.6), 108 - 40 * ease(t / 1.6), 1.0 + .7 * ease(t / 1.6), gain=min(1, t / .2))
    return img


def loading(t, n):
    lines = HELLO + [LOAD, "", "SEARCHING FOR *"] + (["LOADING"] if t > .45 else []) + (["READY.", "RUN"[:int((t - 1.9) * 14)]] if t > 1.8 else [])
    img = crt(screen(lines, None if t < 1.8 else (min(3, int((t - 1.9) * 14)) if t > 1.9 else 0, 11), t), 122, 68 + 10 * t, 1.7)
    if t > .7:
        stamp(img, title("LOADING TIME SHORTENED BY 89 SECONDS.", "hud", 74, WHITE, .05), W / 2, H * .9, 1, min(1, (t - .7) / .15))
    return img


def title64(t, n):
    img = crt(shot("song_title", 20 + int(t * FPS)), 192, 66 + 42 * ease(t / 1.2), 1.5 - .5 * ease(t / 1.2), gain=1 + 1.5 * max(0, 1 - t / .2))
    if t > 1.35:
        img[448:] = (img[448:] * .12).astype(np.uint8)
        pet(img, "64 KILOBYTES", t - 1.35, .56, YELLOW, 15)
        pet(img, "OF PURE TERROR", t - 1.75, .75, WHT, 15)
    if t > n - .5:  # the title goes, its snow keeps falling
        k = ease((t - n + .5) / .5)
        img = cv2.addWeighted(night(TITLE + t), k, img, 1 - k, 0)
    return img


peace = lambda: once("peace", lambda: Peace(Art(ART)))
forest = lambda: once("forest", lambda: Forest(Art(ART), [0] * 30))
battle = lambda: once("battle", lambda: Battle(Art(ART)))


def night(now):
    """The snow that falls through all of this act."""
    return crt(snow64(now))


def talk(t, n):
    """Two corrections to the advertisement."""
    img = night(TALK + t)

    def line(s, at, x, y, col, scale=12):
        """Text that starts at a column, 40 to the screen as on the machine. Returns where it ends."""
        w = len(s) * 8 * scale
        pet(img, s, t - at, y, col, scale, (x + w / 2) / W)
        return x + w + 8 * scale

    def strike(at, x, y, letters, scale=12):
        k = min(1, max(0, (t - at) / .12))
        if k:
            w = int((letters * 8 * scale + 40) * k) // scale * scale
            cv2.rectangle(img, (x - 20, int(H * y) - 7), (x - 20 + w, int(H * y) + 6), tuple(int(c) for c in RED), -1)
    x0 = (W - 19 * 96) // 2
    line("WITH REAL", WORDS[0], x0, .2, WHT)
    x = line("ELFISH", WORDS[0] + .6, x0, .33, GREEN)
    line("FINNISH TALK", WORDS[1], x, .33, YELLOW)
    strike(WORDS[1] - .16, x0, .33, 6)
    x0 = (W - 16 * 96) // 2
    line("FROM THE LAND OF", WORDS[2], x0, .62, WHT)
    x = line("SANTA", WORDS[2] + 1.0, x0, .75, GREEN)
    line("JOULUPUKKI", WORDS[3], x, .75, YELLOW)
    strike(WORDS[3] - .16, x0, .75, 5)
    return img


def tube(img):
    """A little of the big tube over a painting, so that it belongs to the machine."""
    return (img * (.55 + .45 * once("glass", glass)[1])).clip(0, 255).astype(np.uint8)


def blocks(img, q, box=(0, 0, W, H)):
    """The part of the picture in the box in q by q pixels."""
    x0, y0, x1, y1 = box
    w, h = max(1, round((x1 - x0) / q)), max(1, round((y1 - y0) / q))
    img[y0:y1, x0:x1] = cv2.resize(cv2.resize(img[y0:y1, x0:x1], (w, h), interpolation=cv2.INTER_AREA), (x1 - x0, y1 - y0), interpolation=cv2.INTER_NEAREST)
    return img


def cutout(i, t, melt, now):
    """The painted figure alone, standing in the snow of the C64. melt: 0 large, 1 as large as its pixels."""
    img = night(now)
    a = ease(min(1, t / .55))
    if i == 0:
        s, cam = peace(), Cam(672, 355 - 90 * (1 - a), 1.22 - .3 * melt + .03 * t, home=(672, 355))
        m = cam.matrix(1)
        light(img, m, 672, 420, 620, (150, 70, 20), .5 * a)
        light(img, m, 672, 560, 480, (60, 130, 235), .4 * a)
        draw(img, s.tree, m, a, gain=.95)
        for k, b in enumerate(s.bulbs):
            draw(img, b, m, a * (.4 + .5 * (.5 + .5 * math.sin(t * 3.1 + k * 2.1))), add=True)
        light(img, m, 672, 108, 150, (110, 210, 255), a)
    elif i == 1:
        s, cam = forest(), Cam(672, 345, 1.45 - .3 * melt + .05 * t, home=(672, 345), shake=(4 * noise(t * 13), 4 * noise(t * 15, 2)))
        m = cam.matrix(1)
        light(img, m, 672, 340, 560, (20, 20, 170), .9 * a)
        draw(img, s.he, m, a, gain=1.15)
        draw(img, s.his, m, a, gain=1.5, add=True)
        for x in (656, 684):
            light(img, m, x, 240, 24, (30, 30, 255), 1.3 * a)
        for side in (1, -1):
            q = mul(m, np.array([[side * .55, 0, 672 + side * 6 - side * .55 * 690], [0, .5, 268 - .5 * 418]]))
            smoke(img, s.breath, q, t + 1, 690, 418, 90, 0, 2, 1.5, .15, 1.2, .75 * a * (1 - melt), (1, .92, .9), seed=side)
    else:
        cam = Cam(672, 470, 1.5 - .3 * melt + .04 * t, home=(672, 470))
        light(img, cam.matrix(1), 672, 500, 700, (40, 90, 200), .6 * a)
        full = battle().draw(cam, t + 1, {"all": .8 if t > .5 else 0}, base=img)
        img = cv2.addWeighted(full, a, img, 1 - a, 0)
    return img


def pair(i):
    """A painting that turns into what the machine makes of it."""
    def f(t, n):
        now = PAIRS + 2 * i * JINGLE + t
        if t < PAINT:
            melt = ease((t - PAINT + .5) / .5)
            img = tube(cutout(i, t, melt, now))
            if t > PAINT - .4:
                k = min(3, int((t - PAINT + .4) / .1))
                blocks(img, (12, 24, 44, 66)[k])
            s = ("BREATHTAKING FORESTS", "TERRIFYING MONSTERS", "HARDENED HEROES")[i]
            return write(img, s, t - .2, PAINT - .35, .88, 150, GOLD, track=.05) if t > .2 else img
        t -= PAINT
        img = night(now)
        two = int(t * 6) % 2
        im = (char(83, GREEN), char(104 + two, PURPLE), elf(two, GREEN))[i]
        giant(img, im, t + .1, px=(66, 66, 46)[i])
        a, b = (("A TREE", "THERE ARE SEVERAL"), ("KRAMPUS", "ALL 32 PIXELS OF HIM"), ("AN ELF", "HAT INCLUDED"))[i]
        pet(img, a, t - .1, .1, WHT, 9, .2)
        return pet(img, b, t - .6, .92, YELLOW, 10)
    return f


def crowd(t, n):
    """The one full painting of this act, everything firing."""
    k = t / n
    img = battle().draw(Cam(672, 330 + 60 * k, 1.5 - .32 * k, shake=(9 * noise(t * 13), 9 * noise(t * 15, 2))), t + 5, {"all": 1.0}, rush=.4)
    img[-330:] = (img[-330:] * np.linspace(1, .25, 330)[:, None, None]).astype(np.uint8)
    if t < .16:
        img = cv2.addWeighted(img, 1, np.full_like(img, 255), .5 * (1 - t / .16), 0)
    if t > n - .3:  # into characters
        blocks(img, (10, 20, 40)[min(2, int((t - n + .3) / .1))])
    return write(img, "A CAST OF 1,000 CHARACTERS", t - .1, n - .3, .87, 150, GOLD, track=.05, slam=True) if t > .1 else img


def cast(t, n):
    img = crt(shot(*THOUSAND))
    k = ease(t / .4)
    for x in range(41):
        cv2.line(img, (160 + x * 40, 40), (160 + x * 40, 40 + int(1000 * k)), (80, 230, 250), 1)
    for y in range(26):
        cv2.line(img, (160, 40 + y * 40), (160 + int(1600 * k), 40 + y * 40), (80, 230, 250), 1)
    pet(img, "40 X 25 CHARACTERS", t - .2, .42, WHT, 11)
    return pet(img, "WE COUNTED", t - .75, .58, YELLOW, 11)


def fills(t, n):
    """From four pixels by eight to a painting, and back."""
    small = char(104 + int(t * 5) % 2, PURPLE)
    if t < 1.0 or t > n - 1.7:
        img = night(FILLS + t)
        giant(img, small, 9, px=66, measure=False)
        if t > n - 1.7:
            pet(img, "IMAGINATION", t - n + 1.7, .12, WHT, 12)
            pet(img, "NOT INCLUDED", t - n + 1.3, .9, YELLOW, 12)
        return img
    k = int((t - 1.0) / .3)
    img = forest().draw(Cam(672, 330, 1.2 + .05 * t), t, t + 2, 1.0, 1.0, .5 if t > 2.8 else 0)
    if k < 6:
        q = (10, 18, 34, 64, 120, 300)[k]
        img = cv2.resize(cv2.resize(img, (q, q * 9 // 16), interpolation=cv2.INTER_AREA), (W, H), interpolation=cv2.INTER_NEAREST)
    img[-300:] = (img[-300:] * np.linspace(1, .2, 300)[:, None, None]).astype(np.uint8)
    return write(img, "YOUR IMAGINATION FILLS IN THE DETAILS.", t - .9, n - 2.6, .88, 104, track=.05)


# --- act three: the night ---------------------------------------------------------------------------

def play(name, frm, words=(), x0=192, y0=108, z0=1.0, x1=None, y1=None, z1=None, fast=1.0, shake=0.0):
    """Real play. words: when, what, where, which colour, how big"""
    def f(t, n):
        k = t / n
        q = shake * max(0, 1 - t / .3) ** 2
        img = crt(shot(name, frm + int(t * FPS * fast + 1e-6)), x0 + ((x1 or x0) - x0) * k, y0 + ((y1 or y0) - y0) * k, z0 + ((z1 or z0) - z0) * k,
                  1 + .8 * max(0, 1 - t / .1) * (shake > 0), shift=(q * noise(t * 13), q * noise(t * 15, 2)) if q else (0, 0))
        for at, s, y, col, size in words:
            pet(img, s, t - at, y, col, size)
        return img
    f.clip = (name, frm, fast)
    return f


def rundown(t, n):
    """The last fight slows, falls out of tune and goes dark."""
    d = n - .8  # and then a breath of nothing
    if t >= d:
        return black()
    k = t / d
    last = once("last", lambda: max(int(p.stem) for p in (FILM / LASTSHOT[0]).glob("*.png")))
    left = last - LASTSHOT[1]
    small = shot(LASTSHOT[0], LASTSHOT[1] + int(left * (1 - (1 - k) ** (FPS * d / left))))  # from full speed to a stop
    bad = k ** 1.8
    r = np.random.default_rng(int(t * 25))
    y = np.arange(216)
    off = 26 * bad * np.sin(y * .045 + t * 9) * np.sin(t * 5.3) + 5 * bad * r.standard_normal(216)
    for _ in range(int(5 * bad + .5)):  # bands that tear loose
        a = int(r.integers(0, 200))
        off[a:a + int(r.integers(4, 26))] += r.uniform(-90, 90) * bad
    small = np.stack([np.roll(small[i], int(off[i]), 0) for i in y])
    if bad > .1:
        small = np.dstack([np.roll(small[..., 0], -int(5 * bad), 1), small[..., 1], np.roll(small[..., 2], int(5 * bad), 1)])
        small = (small.astype(np.float32) + r.normal(0, 38 * bad, small.shape[:2])[..., None] * (r.random((216, 1, 1)) < .6)).clip(0, 255).astype(np.uint8)
    img = crt(small, 192 + 38 * (1 - ease(k)), 108 + 52 * (1 - ease(k)), 2.5 - 1.45 * ease(k))
    return (img * (1 - ease(max(0, (k - .3) / .7)))).astype(np.uint8)


def score_card(stars, what, why, clip):
    def f(t, n):
        img = (crt(shot(clip[0], clip[1] + int(t * FPS)), z=1.25) * .3).astype(np.uint8)
        pet(img, what, t, .3, YELLOW, 13)
        pet(img, stars, t - .12, .48, WHT, 24)
        return pet(img, why, t - .5, .72, CYAN, 8)
    f.clip = (*clip, 1.0)
    return f


# --- act four: for the shelf ------------------------------------------------------------------------

def box(name="tappojoulu-c64-stickers"):
    return cv2.imread(str(ROOT / "boxart" / f"{name}.jpg"))


def turned(img, a, x, y, h, slab=None):
    """The box, turned by a radians, standing at x, y."""
    front = once("box", box)
    fh, fw = front.shape[:2]
    w, d, f = h * fw / fh, h * .16, 2600

    def P(u, v, z):
        c, s = math.cos(a), math.sin(a)
        X, Z = u * c + z * s, -u * s + z * c
        return x + X * f / (f + Z), y + v * f / (f + Z)

    def face(im, pts, gain):
        q = np.float32([P(*p) for p in pts])
        m = cv2.getPerspectiveTransform(np.float32([(0, 0), (im.shape[1], 0), (im.shape[1], im.shape[0]), (0, im.shape[0])]), q)
        warp = cv2.warpPerspective(im, m, (W, H), flags=cv2.INTER_AREA)
        mask = cv2.fillConvexPoly(np.zeros((H, W), np.uint8), q.astype(np.int32), 255, cv2.LINE_AA)[..., None] / 255.
        img[:] = (img * (1 - mask) + warp * gain * mask).clip(0, 255).astype(np.uint8)
    spine = once("spine", lambda: cv2.rotate(np.full((int(fh * .16), fh, 3), 24, np.uint8), cv2.ROTATE_90_CLOCKWISE))
    w2, h2, d2 = w / 2, h / 2, d / 2
    if a > 0:
        face(spine, [(-w2, -h2, d2), (-w2, -h2, -d2), (-w2, h2, -d2), (-w2, h2, d2)], 1.6)
    if a < 0:
        face(spine, [(w2, -h2, -d2), (w2, -h2, d2), (w2, h2, d2), (w2, h2, -d2)], 1.6)
    face(front, [(-w2, -h2, -d2), (w2, -h2, -d2), (w2, h2, -d2), (-w2, h2, -d2)], .82 + .25 * math.cos(a * 2))
    if slab is not None:  # a clear case with a grade on top
        W2, T_, B_ = w2 + 26, -h2 - 150, h2 + 26
        q = np.int32([P(-W2, T_, -d2 - 12), P(W2, T_, -d2 - 12), P(W2, B_, -d2 - 12), P(-W2, B_, -d2 - 12)])
        over = img.copy()
        cv2.fillConvexPoly(over, q, (255, 240, 230), cv2.LINE_AA)
        img[:] = cv2.addWeighted(img, .92, over, .08, 0)
        cv2.polylines(img, [q], True, (235, 225, 215), 5, cv2.LINE_AA)
        lab = slab
        m = cv2.getPerspectiveTransform(np.float32([(0, 0), (lab.shape[1], 0), (lab.shape[1], lab.shape[0]), (0, lab.shape[0])]), np.float32([P(-w2, T_ + 18, -d2 - 12), P(w2, T_ + 18, -d2 - 12), P(w2, -h2 - 16, -d2 - 12), P(-w2, -h2 - 16, -d2 - 12)]))
        a_ = cv2.warpPerspective(np.full(lab.shape[:2], 255, np.uint8), m, (W, H))[..., None] / 255.
        img[:] = (img * (1 - a_) + cv2.warpPerspective(lab, m, (W, H), flags=cv2.INTER_AREA) * a_).astype(np.uint8)
    return img


def grade():
    im = Image.new("RGB", (620, 130), (246, 244, 238))
    d = ImageDraw.Draw(im)
    d.rectangle((0, 0, 619, 129), outline=(190, 20, 30), width=8)
    d.text((24, 14), "TAPPOJOULU (C64)", font=font("hud", 46), fill=(20, 20, 20))
    d.text((24, 70), "NEVER PLAYED, NOT ONCE", font=font("hud", 36), fill=(190, 20, 30))
    d.text((478, 8), "9.8", font=font("hud", 92), fill=(20, 20, 20))
    return np.array(im)[..., ::-1]


def velvet(t, n):
    img = once("spot", spot).copy()
    turned(img, .62 * math.cos(t * .75 + .5), W * .5, H * .5, 640, once("grade", grade))
    for i in range(50):  # dust
        x, y = W * (.25 + .5 * rand(i, 1)) + 40 * noise(t * .3, i), (H * rand(i, 2) + 14 * t * (1 + rand(i, 3))) % H
        cv2.circle(img, (int(x), int(y)), 1 + i % 2, (120, 120, 130), -1, cv2.LINE_AA)
    glint = (t * .33 % 1) * 2600 - 300
    light(img, np.eye(3)[:2], glint, 330, 220, (255, 255, 255), .16)
    for at, s, x, y in ((.4, "FOR THE COLLECTOR", .5, .93), (COLL[0], "SEALED.", .17, .32), (COLL[1], "GRADED.", .17, .5), (COLL[2], "NEVER PLAYED.", .83, .32), (COLL[3], "NEVER LOVED.", .83, .5)):
        if t > at:
            write(img, s, t - at, n - at, y, 78, STEEL if at < 1 else GOLD, track=.08, x=x)
    return (img * min(1, t / .5)).astype(np.uint8)


def edition(t, n):
    img = np.maximum(once("spotl", lambda: spot(1, .3)), once("spotr", lambda: spot(1, .7)))
    for x, s in ((.3, 1), (.7, -1)):
        turned(img, .25 * s * math.sin(t * .8 + 1), W * x, H * .56, 500, once("grade", grade))
    write(img, "COLLECTOR'S EDITION: TWO COPIES", t, n, .07, 92, GOLD, track=.05)
    for at, s, x in ((1.0, "ONE TO KEEP SEALED", .3), (2.1, "ONE TO ALSO KEEP SEALED", .7)):
        if t > at:
            write(img, s, t - at, n - at, .93, 66, x=x, track=.04)
    if t > 3.4:
        stamp(img, tag([("STILL", 14, 74, 0), ("CHEAPER", 84, 96, 0), ("THAN RAM", 178, 84, 0)]), W / 2, H * .5, pop(t - 3.4, 1.4, .16) * 1.15, 1, -.14)
    return img


def card(t, n):
    img = (crt(shot("w1", 100 + int(t * 25)), z=1.15) * .16).astype(np.uint8)
    turned(img, .22 * math.sin(t * .7 + .6), W * .24, H * .5, 800)
    stamp(img, title("TAPPOJOULU", "logo", 190, BLOOD, .02, 1050), W * .7, H * .19, pop(t))
    for at, s, y, z, c in ((1.0, "FOR THE COMPUTER YOU CAN STILL AFFORD", .37, 66, STEEL), (2.2, "1–2 PLAYERS. 64 KILOBYTES. NO UPGRADE NEEDED.", .48, 58, STEEL), (3.2, "FREE DISK IMAGE. DISK NOT INCLUDED.", .6, 62, GOLD),
                           (3.8, "GITHUB.COM/YORAK/KILLCORRIDOR", .7, 62, ((170, 215, 255), (110, 170, 235))), (4.7, "NEVER TESTED ON A REAL C64. BE THE FIRST.", .85, 44, STEEL)):
        if t > at:
            write(img, s, t - at, 99, y, z, c, x=.7, track=.03)
    return (img * min(1, (n - t) / .3)).astype(np.uint8)


ASK = 'LOAD"ANY MODERN GAME",8,1'


def sting(t, n):
    k = int(max(0, t - .5) * 14)
    lines = HELLO + [ASK[:k]]
    cur = (min(k, len(ASK)), 6)
    if t > 2.9:
        lines += ["", "?OUT OF MEMORY  ERROR", "READY."]
        cur = (0, 10)
    return crt(screen(lines, cur, t), 122, 78, 1.7, gain=min(1, t / .1, max(0, n - .5 - t) / .15))


# --- the cut ----------------------------------------------------------------------------------------

THOUSAND = ("w2", 895)
COLL = (2.0, 3.15, 4.3, 5.45)
cuts = json.loads((HERE / "shots.json").read_text())
CUTS = [(RATING, rating), (SERVER, server), (STICK, stick), (STUCK, stuck), (GOOD, good), (BOOT, boot), (LOADING, loading), (TITLE, title64), (TALK, talk)]
CUTS += [(PAIRS + 2 * i * JINGLE, pair(i)) for i in range(3)] + [(CAST, crowd), (GRID, cast), (FILLS, fills)]
COLOURS = dict(white=WHT, yellow=YELLOW, cyan=CYAN, red=RED, green=GREEN, blue=LBLUE)
for c in cuts:
    if "review" in c:
        CUTS.append((bar(c["bar"]), score_card(*c["review"], (c["film"], c["from"]))))
    else:
        CUTS.append((bar(c["bar"]), play(c["film"], c["from"], [(at, s, y, COLOURS[k], z) for at, s, y, k, z in c.get("words", [])], *c.get("cam", []), **c.get("how", {}))))
LASTSHOT = CUTS[-1][1].clip[0], CUTS[-1][1].clip[1] + 18
CUTS += [(LAST, rundown), (VELVET, velvet), (EDITION, edition), (CARD, card), (STING, sting)]


def frame(now):
    i = max(k for k, (at, _) in enumerate(CUTS) if at <= now + 1e-6)
    end = CUTS[i + 1][0] if i + 1 < len(CUTS) else END
    return CUTS[i][1](now - CUTS[i][0], end - CUTS[i][0])


def cues():
    return [(*f.clip, at, CUTS[i + 1][0] - at) for i, (at, f) in enumerate(CUTS) if hasattr(f, "clip")]


def render(first, last, out):
    ff = subprocess.Popen(["ffmpeg", "-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "bgr24", "-s", f"{W}x{H}", "-r", str(FPS), "-i", "-", "-c:v", "libx264", "-preset", "medium", "-threads", "1",
                           "-crf", "21", "-maxrate", "9000k", "-bufsize", "18M", "-pix_fmt", "yuv420p", str(out)], stdin=subprocess.PIPE)
    for i in range(first, last):
        ff.stdin.write(np.ascontiguousarray(frame(i / FPS)).tobytes())
    ff.stdin.close()
    sys.exit(ff.wait())


def main():
    cv2.setNumThreads(1)
    if "stills" in sys.argv:
        ims = [cv2.resize(frame(float(eval(a))), (640, 360), interpolation=cv2.INTER_AREA) for a in sys.argv[5:]]
        while len(ims) % 3:
            ims.append(ims[0] * 0)
        cv2.imwrite(str(OUT), np.vstack([np.hstack(ims[i:i + 3]) for i in range(0, len(ims), 3)]))
        return
    js, wav = OUT.with_suffix(".json"), OUT.with_suffix(".wav")
    js.write_text(json.dumps(cues()))
    score = subprocess.Popen([sys.executable, str(HERE / "score.py"), str(FILM), str(js), str(wav)])
    n = 12  # short pieces, so that the four workers finish together
    ends = [round(END * i / n * FPS) for i in range(n + 1)]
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
    subprocess.run(["ffmpeg", "-y", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", str(names), "-i", str(wav), "-map", "0:v", "-map", "1:a", "-c:v", "copy",
                    "-c:a", "aac", "-b:a", "320k", "-movflags", "+faststart", str(OUT)], check=True)
    [p.unlink() for p in [*parts, names]]


if __name__ == "__main__":
    main()
