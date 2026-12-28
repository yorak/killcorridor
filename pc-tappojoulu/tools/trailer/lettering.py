"""Lettering for the trailers: gradient, glow and shadow, stamped at any size and angle."""
import math, pathlib
import cv2
import numpy as np
from PIL import Image, ImageDraw, ImageFont

W, H = 1920, 1080
FONTS = pathlib.Path(__file__).resolve().parents[2] / "assets/fonts"


def font(name, size):
    return ImageFont.truetype(str(FONTS / f"{name}.ttf"), size)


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
