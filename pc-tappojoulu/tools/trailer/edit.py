#!/usr/bin/env python3
"""Cuts the trailer: edit.py FILMDIR SOUNDDIR OUT.mp4 [from to]

FILMDIR has name.mp4 and name.pcm of every shot in shots.txt (see trailer.go), SOUNDDIR the songs and
effects as wav. Everything else is painted here: snow, titles and the box art, which gets a depth map
so that its layers move apart. Pictures in SOUNDDIR/../stills replace box art close-ups by name.
"""
import math, multiprocessing, pathlib, subprocess, sys, wave
import cv2
import numpy as np
from PIL import Image, ImageDraw, ImageFont

HERE = pathlib.Path(__file__).resolve().parent
ROOT = HERE.parents[2]
FILM, SOUND, OUT = map(pathlib.Path, sys.argv[1:4])
W, H, FPS, SR = 1920, 1080, 60, 48000
BAR, CAROL = 1.28, 240 / 190
rng = np.random.default_rng(24)


def font(name, size):
    return ImageFont.truetype(str(HERE.parents[1] / "assets/fonts" / f"{name}.ttf"), size)


# --- pictures -------------------------------------------------------------------------------------

class Clip:
    """A filmed shot from second at; speed < 1 is slow motion."""
    def __init__(s, name, at=0, speed=1.0, dark=0.0):
        s.name, s.at, s.speed, s.dark, s.cap, s.i, s.img = name, at, speed, dark, None, -1, None

    def frame(s, t, dur):
        if s.cap is None:
            s.cap = cv2.VideoCapture(str(FILM / f"{s.name}.mp4"))
            s.i = int(s.at * FPS) - 1
            s.cap.set(cv2.CAP_PROP_POS_FRAMES, s.i + 1)
        want = int((s.at + t * s.speed) * FPS)
        while s.i < want or s.img is None:
            ok, img = s.cap.read()
            if not ok:
                break
            s.img, s.i = img, s.i + 1
        return (s.img * (1 - s.dark)).astype(np.uint8) if s.dark else s.img


class Art:
    """A camera move over a still, x, y, width of the view in its pixels; near things slide more."""
    def __init__(s, name, a, b, blobs=(), slide=(26, 8), still=None):
        s.a, s.b, s.slide = a, b, slide
        for ext in ("png", "jpg", "jpeg"):
            f = SOUND.parent / "stills" / f"{still}.{ext}"
            if still and f.exists():
                name, blobs = f, ()
                w = cv2.imread(str(f)).shape
                s.a, s.b = (w[1] / 2, w[0] / 2, w[1] * .97), (w[1] / 2, w[0] / 2, w[1] * .8)
        s.img = cv2.imread(str(name))
        h, w = s.img.shape[:2]
        y, x = np.mgrid[0:h, 0:w].astype(np.float32)
        d = np.clip((y / h - .45) * 1.3, 0, 1)
        for cx, cy, rx, ry, near in blobs:
            r = np.sqrt(((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2)
            k = np.clip((1.25 - r) / .5, 0, 1)
            d = d * (1 - k) + near * k
        s.depth = cv2.GaussianBlur(d, (0, 0), w / 90)

    def frame(s, t, dur):
        k = t / dur
        k = k * k * (3 - 2 * k)
        cx, cy, vw = (s.a[i] + (s.b[i] - s.a[i]) * k for i in range(3))
        z = vw / W
        x, y = np.meshgrid((np.arange(W, dtype=np.float32) - W / 2) * z + cx, (np.arange(H, dtype=np.float32) - H / 2) * z + cy)
        d = cv2.remap(s.depth, x, y, cv2.INTER_LINEAR, borderMode=cv2.BORDER_REPLICATE)
        x += d * s.slide[0] * (k - .5) * -1
        y += d * s.slide[1] * (k - .5)
        x, y = x * (1 - d * .05 * k) + cx * d * .05 * k, y * (1 - d * .05 * k) + cy * d * .05 * k
        return cv2.remap(s.img, x, y, cv2.INTER_CUBIC, borderMode=cv2.BORDER_REFLECT)


class Black:
    def frame(s, t, dur):
        return np.zeros((H, W, 3), np.uint8)


def sticker(path, height):
    img = cv2.imread(str(path))
    return cv2.resize(img, (int(img.shape[1] * height / img.shape[0]), height), interpolation=cv2.INTER_AREA)


class EndCard:
    def __init__(s):
        s.cover = sticker(ROOT / "boxart/tappojoulu-pc-stickers.jpg", 940)
        bg = cv2.imread(str(ROOT / "boxart/tappojoulu.jpeg"))[420:906]
        bg = cv2.GaussianBlur(cv2.resize(bg, (W + 160, H + 90)), (0, 0), 24)
        s.bg = (bg * .33).astype(np.uint8)
        s.lines = [(.9, "TAPPOJOULU", "logo", 190, (205, 20, 24), 150), (1.5, "1–6 PLAYERS. ONE SCREEN.", "hud", 92, (255, 255, 255), 400),
                   (2.0, "NO SURVIVORS.", "hud", 92, (255, 255, 255), 500), (2.8, "FREE FOR LINUX AND WINDOWS", "hud", 66, (255, 205, 60), 690),
                   (2.8, "github.com/yorak/killcorridor", "hud", 66, (150, 215, 255), 780)]
        s.lines = [(t, title(tx, f, z, c), y) for t, tx, f, z, c, y in s.lines]

    def frame(s, t, dur):
        o = int(t / dur * 120)
        img = s.bg[40:40 + H, o:o + W].copy()
        k = min(1, t / .22)
        z = 1 + 1.6 * (1 - k) ** 2
        a = math.radians(-4 - 14 * (1 - k))
        h, w = s.cover.shape[:2]
        c, si = math.cos(a) * z, math.sin(a) * z
        m = np.float32([[c, -si, 480 - c * w / 2 + si * h / 2], [si, c, 540 - si * w / 2 - c * h / 2]])
        mask = cv2.warpAffine(np.full((h, w), 255, np.uint8), m, (W, H), flags=cv2.INTER_AREA)
        sh = cv2.GaussianBlur(np.roll(mask, (22, 16), (0, 1)), (0, 0), 16)
        img = (img * (1 - sh[..., None] / 255 * .7)).astype(np.uint8)
        cv2.copyTo(cv2.warpAffine(s.cover, m, (W, H), flags=cv2.INTER_LINEAR), mask, img)
        for at, tx, y in s.lines:
            if t > at:
                stamp(img, tx, 1370, y + tx.shape[0] / 2, 1 + .5 * max(0, 1 - (t - at) / .13) ** 2, min(1, (t - at) / .08))
        return img


# --- titles ---------------------------------------------------------------------------------------

def title(s, f="hud", size=130, col=(255, 255, 255)):
    ft, pad = font(f, size), 40
    b = ft.getbbox(s)
    im = Image.new("RGBA", (b[2] - b[0] + 2 * pad, b[3] - b[1] + 2 * pad))
    d = ImageDraw.Draw(im)
    p = (pad - b[0], pad - b[1])
    d.text((p[0] + 5, p[1] + 7), s, font=ft, fill=(0, 0, 0, 255), stroke_width=6, stroke_fill=(0, 0, 0, 255))
    d.text(p, s, font=ft, fill=col + (255,), stroke_width=2, stroke_fill=(0, 0, 0, 255))
    a = np.array(im)
    glow = cv2.GaussianBlur(a[..., 3], (0, 0), 14)
    a[..., 3] = np.maximum(a[..., 3], (glow * .7).astype(np.uint8))
    a[..., :3] = a[..., 2::-1]
    return a


def stamp(img, t, cx, cy, z=1.0, alpha=1.0):
    if z != 1:
        t = cv2.resize(t, None, fx=z, fy=z, interpolation=cv2.INTER_LINEAR)
    x, y = int(cx - t.shape[1] / 2), int(cy - t.shape[0] / 2)
    x0, y0, x1, y1 = max(0, x), max(0, y), min(W, x + t.shape[1]), min(H, y + t.shape[0])
    if x1 <= x0 or y1 <= y0:
        return
    p = t[y0 - y:y1 - y, x0 - x:x1 - x].astype(np.float32)
    a = p[..., 3:] / 255 * alpha
    img[y0:y1, x0:x1] = (img[y0:y1, x0:x1] * (1 - a) + p[..., :3] * a).astype(np.uint8)


class Snow:
    def __init__(s, n=260):
        s.p = rng.random((n, 4)).astype(np.float32)

    def draw(s, img, t, k, ember=False):
        layer = np.zeros((H // 2, W // 2, 3), np.uint8)
        for px, py, z, w in s.p[: int(len(s.p) * min(1, k))]:
            v = .06 + .22 * z * z
            x = (px + (.05 + .1 * z) * t * (1 if ember else .5) + .01 * math.sin(t * 2 + w * 9)) % 1
            y = (py + (-1 if ember else 1) * v * t) % 1
            cv2.circle(layer, (int(x * W / 2), int(y * H / 2)), 1 + int(z * z * (2 if ember else 3)), (40, 130, 255) if ember else (255, 245, 235), -1, cv2.LINE_AA)
        layer = cv2.resize(cv2.GaussianBlur(layer, (0, 0), 1.0), (W, H))
        return cv2.add(img, layer)


# --- the cut --------------------------------------------------------------------------------------

TJ, KC = ROOT / "boxart/tappojoulu.jpeg", ROOT / "boxart/killcorridor.jpeg"
SANTAS = [(290, 740, 90, 170, .7), (380, 690, 60, 110, .5), (540, 690, 60, 110, .5), (640, 790, 80, 170, .7), (450, 900, 130, 200, 1),
          (120, 560, 80, 260, .45), (735, 560, 70, 240, .45), (580, 430, 90, 190, .25), (440, 540, 70, 90, .3)]
ALT = ROOT / "boxart/tappojoulu-alt.jpeg"
ALTS = [(270, 850, 110, 190, .9), (440, 890, 100, 200, 1), (610, 860, 90, 160, .85), (330, 650, 90, 110, .6), (490, 660, 60, 110, .5), (630, 690, 70, 120, .6)]

cuts, t = [], 0.0  # start, length, picture, title, snow, options


def cut(length, pic, text=None, snow=0.0, **o):
    global t
    cuts.append((t, length, pic, text, snow, o))
    t += length


T = CAROL
cut(3 * T, Art(TJ, (620, 520, 180), (580, 352, 225), SANTAS, still="peace"), ("CHRISTMAS.", 1.0), 1, fade_in=1.6, embers=False)
cut(2 * T, Clip("peace", .3), ("A TIME OF PEACE.", .2), .5)
cut(1 * T, Clip("dig", 1.0), ("OF DIGGING.", .1), .3)
cut(1 * T, Clip("walls", .8), ("OF SHARP STICKS.", .1), .3)
cut(1 * T + .35, Clip("gifts", 1.4), ("AND OF GIVING.", .1), .3)
HEY = t
cut(.95, Black())
cut(3.7, Clip("gate", .3), ("THEN THE SUN GOES DOWN.", 1.1), .7, fade_in=.8)
cut(1.5, Art(TJ, (485, 540, 330), (487, 500, 150), SANTAS, (10, 4), still="eyes"), None, .8, shake=5)
cut(.55, Black())
DROP = t
B = BAR
cut(2 * B, Clip("crowd", 1.2), ("THE HORDE IS COMING TO TOWN", .15), flash=1)
cut(2 * B, Clip("build", .8), ("BY DAY, BUILD THE CORRIDOR.", .1))
cut(1 * B, Clip("impale", .8), ("BY NIGHT, FILL IT.", .05), flash=.5)
cut(1 * B, Clip("minigun", 1.0), flash=.5)
cut(1 * B, Clip("zap", 1.0), flash=.5)
cut(1 * B, Clip("flame", 1.0), flash=.5)
cut(2 * B, Clip("hudfight", 1.0), ("1–6 SANTAS. ONE SCREEN.", .1), flash=.5)
cut(1 * B, Clip("hook", .8), ("CANDY CANES OF WAR", .05), flash=.5)
cut(1 * B, Art(TJ, (450, 800, 420), (450, 770, 270), SANTAS, still="face"), None, .8, flash=.5, embers=True, shake=3)
cut(2 * B, Clip("friend", .5), ("FRIENDLY FIRE: ALWAYS ON", .1), flash=.5)
cut(2 * B, Clip("ghost", 1.0), ("DEAD? LEAD THE HORDE.", .1), flash=.5)
cut(2 * B, Clip("boss", .8), ("MEET THE GRAND KRAMPUS", .1), flash=.5)
for p in (Art(ALT, (600, 690, 380), (585, 690, 330), ALTS), Clip("minigun", 2.5), Art(ALT, (260, 760, 440), (300, 770, 380), ALTS), Clip("flame", 2.4),
          Art(TJ, (270, 800, 400), (290, 800, 330), SANTAS), Clip("zap", 2.4), Art(ALT, (440, 830, 480), (440, 830, 360), ALTS, still="last"), Clip("crowd", 4.2)):
    cut(B / 2, p, None, .5, flash=.45, embers=True, shake=3)
cut(2 * B, Clip("boom", .9, 1.0), flash=.5, whiteout=.5)
END = t
cut(.7, Black(), white_in=.5)
CARD = t
cut(7.2, EndCard(), None, .5, shake_in=1, embers=True, fade_out=.6)
STING = t
cut(1.9, Black(), ("NO ELVES WERE HARMED.", .3, 100))
cut(1.9, Black(), ("(TWO SURVIVED.)", .1, 100), fade_out=.4)
TOTAL = t


# --- sound ----------------------------------------------------------------------------------------

def wav(n):
    with wave.open(str(SOUND / f"{n}.wav")) as w:
        a = np.frombuffer(w.readframes(w.getnframes()), np.int16).astype(np.float32) / 32768
        return a.reshape(-1, w.getnchannels()).repeat(2 // w.getnchannels(), 1), w.getframerate()


def sound():
    mix, music = (np.zeros((int((TOTAL + 1) * SR), 2), np.float32) for _ in range(2))

    def put(dst, a, at, gain=1.0, fin=.004, fout=.03):
        a = a.copy()
        for n, back in ((int(fin * SR), 0), (int(fout * SR), 1)):
            n = min(n, len(a))
            r = np.linspace(0, 1, n, dtype=np.float32)[:, None]
            if back:
                a[len(a) - n:] *= r[::-1]
            else:
                a[:n] *= r
        i = int(at * SR)
        n = min(len(a), len(dst) - i)
        dst[i:i + n] += a[:n] * gain

    def slow(a, k):  # resampled: lower and longer
        x = np.arange(0, len(a) - 1, k)
        return np.stack([np.interp(x, np.arange(len(a)), a[:, c]) for c in (0, 1)], 1).astype(np.float32)

    choir = wav("choir")[0]
    h = int(HEY * SR)
    put(music, choir[:h], 0, 1.3, .3, .002)
    tape = choir[h:h + SR]  # somebody pulls the plug
    pos = np.cumsum(np.linspace(1, 0, int(.7 * SR)))
    put(music, np.stack([np.interp(pos, np.arange(len(tape)), tape[:, c]) for c in (0, 1)], 1).astype(np.float32), HEY, 1.3)
    put(mix, slow(wav("e_night")[0], .5), HEY + 1.0, .9)
    put(mix, slow(wav("e_roar")[0], .7), HEY + 4.6, 1.6)
    put(mix, slow(wav("e_boom")[0], .6), HEY + 4.6, .8)
    night = wav("m_night")[0]
    put(music, night[: int((END - DROP) * SR)], DROP, 1.25, .001, .02)
    for at, n, pic, tx, sn, o in cuts:
        if isinstance(pic, Clip):
            a = np.fromfile(FILM / f"{pic.name}.pcm", np.int16).astype(np.float32).reshape(-1, 2) / 32768
            a = a[int(pic.at * SR):int((pic.at + n * pic.speed) * SR)]
            put(mix, a, at, .85 if at > DROP else .55, .01, .05)
        if o.get("flash"):
            put(mix, wav("e_thud")[0][: SR // 3], at, .5)
    put(mix, slow(wav("e_boom")[0], .55), DROP, 1.0)
    put(mix, slow(wav("e_boom")[0], .4), END - .1, 1.3, fout=.5)
    put(mix, wav("e_thud")[0], CARD + .18, 1.4)
    put(mix, wav("e_clang")[0], CARD + .18, .5)
    for d in (.9, 1.5, 2.0, 2.8):
        put(mix, wav("e_thud")[0][: SR // 3], CARD + d, .8)
    c = int(56 * 60 / 190 * SR)  # "one horse open sleigh"
    put(music, choir[c:c + int(8 * 60 / 190 * SR)], CARD + 3.2, 1.3, .02, .25)
    put(mix, wav("e_ho")[0], CARD + 6.0, .8)
    put(mix, wav("e_splat")[0], STING + 1.9 + .1, 1.0)
    env = np.abs(mix).max(1)
    k = int(.02 * SR)
    env = np.convolve(env, np.ones(k) / k, "same")[:, None]
    mix = np.tanh((music * (1 - .45 * np.clip(env * 3, 0, 1)) + mix) * 1.15) * .93
    with wave.open(str(OUT.with_suffix(".wav")), "wb") as w:
        w.setnchannels(2), w.setsampwidth(2), w.setframerate(SR)
        w.writeframes((mix[: int(TOTAL * SR)] * 32767).astype(np.int16).tobytes())


def main():
    lo, hi = (float(sys.argv[4]), float(sys.argv[5])) if len(sys.argv) > 5 else (0, TOTAL)
    print(f"{TOTAL:.1f} s, drop at {DROP:.2f}, end card at {CARD:.2f}")
    sound()
    n = 4
    ends = [round((lo + (hi - lo) * i / n) * FPS) for i in range(n + 1)]
    parts = [OUT.with_suffix(f".{i}.mp4") for i in range(n)]
    cv2.setNumThreads(1)
    jobs = [multiprocessing.Process(target=render, args=(*ends[i:i + 2], parts[i])) for i in range(n)]
    [j.start() for j in jobs]
    [j.join() for j in jobs]
    if any(j.exitcode for j in jobs):
        sys.exit("rendering failed")
    names = OUT.with_suffix(".txt")
    names.write_text("".join(f"file '{p}'\n" for p in parts))
    subprocess.run(["ffmpeg", "-y", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", str(names), "-ss", str(lo), "-t", str(hi - lo), "-i", str(OUT.with_suffix(".wav")),
                    "-map", "0:v", "-map", "1:a", "-c:v", "copy", "-c:a", "aac", "-b:a", "192k", "-movflags", "+faststart", str(OUT)], check=True)
    [p.unlink() for p in [*parts, names]]


def render(first, last, out):
    ff = subprocess.Popen(["ffmpeg", "-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "bgr24", "-s", f"{W}x{H}", "-r", str(FPS), "-i", "-", "-c:v", "libx264", "-preset", "medium", "-threads", "1", "-crf", "25", "-maxrate", "5M", "-bufsize", "10M",
                           "-pix_fmt", "yuv420p", str(out)], stdin=subprocess.PIPE)
    snow, titles = Snow(), {}
    for f in range(first, last):
        now = f / FPS
        at, n, pic, tx, sn, o = next(c for c in reversed(cuts) if c[0] <= now + 1e-6)
        t = now - at
        img = pic.frame(t, n)
        if sn:
            img = snow.draw(img, now, sn, o.get("embers", False))
        sh = o.get("shake", 0) + (26 * max(0, 1 - (t - .2) / .35) if o.get("shake_in") and t > .2 else 0) + (9 * max(0, 1 - t / .2) if o.get("flash") else 0)
        if sh:
            m = np.float32([[1.02, 0, -W * .01 + rng.normal() * sh * .5], [0, 1.02, -H * .01 + rng.normal() * sh * .5]])
            img = cv2.warpAffine(img, m, (W, H), borderMode=cv2.BORDER_REPLICATE)
        if o.get("flash"):
            k = o["flash"] * max(0, 1 - t / .16)
            img = cv2.addWeighted(img, 1, np.full_like(img, 255), k * .8, 0) if k else img
        if tx:
            if tx not in titles:
                a = title(tx[0], "hud", tx[2] if len(tx) > 2 else 150)
                titles[tx] = a if a.shape[1] < W - 60 else cv2.resize(a, None, fx=(W - 60) / a.shape[1], fy=(W - 60) / a.shape[1], interpolation=cv2.INTER_AREA)
            u = t - tx[1]
            if u > 0:
                calm = at < DROP or at >= STING
                z = 1 + .03 * u if calm else 1 + .7 * max(0, 1 - u / .12) ** 2 + .02 * u
                img = img.copy()
                stamp(img, titles[tx], W / 2, H / 2 if isinstance(pic, Black) else H * .84, z, min(1, u / (.35 if calm else .06)) * min(1, (n - t) / .08))
        k = 1.0
        if o.get("fade_in"):
            k = min(1, t / o["fade_in"])
        if o.get("fade_out"):
            k = min(k, (n - t) / o["fade_out"])
        if k < 1:
            img = (img * max(0, k)).astype(np.uint8)
        w = max(0, (t - (n - o["whiteout"])) / o["whiteout"]) if o.get("whiteout") else max(0, 1 - t / o["white_in"]) if o.get("white_in") else 0
        if w:
            img = cv2.addWeighted(img, 1 - w, np.full_like(img, 255), w, 0)
        ff.stdin.write(np.ascontiguousarray(img).tobytes())
    ff.stdin.close()
    sys.exit(ff.wait())


main()
