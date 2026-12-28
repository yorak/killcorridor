#!/usr/bin/env python3
"""The picture for the video page: thumb.py FILMDIR ARTDIR OUT.jpg"""
import sys
out = sys.argv[3]
from cut import *


def krampus():
    s, cam = forest(), Cam(672, 240, 2.2, home=(672, 240))
    img = s.draw(cam, 1.0, 3.0, 1.0, 1.0, .5).astype(np.float32) / 255
    img = img ** .72 * 1.25  # it is seen small, and often in daylight
    img = (img * 255).clip(0, 255).astype(np.uint8)
    m = cam.matrix(1)
    for x in (656, 684):
        light(img, m, x, 240, 34, (30, 30, 255), 1.6)
    return np.roll(img, -385, 1)


def pixels():
    img = crt(snow64(3.0))
    im = char(104, PURPLE)
    q = 38
    big = im.repeat(q, 0).repeat(q * 2 if im.shape[1] == 4 else q, 1)
    big[..., :3] = (big[..., :3] * 1.25).clip(0, 255).astype(np.uint8)
    h, w = big.shape[:2]
    x, y = 1690 - w // 2, 442
    a = big[..., 3:] / 255.
    glow = cv2.GaussianBlur(cv2.copyMakeBorder((big[..., :3] * a).astype(np.uint8), 90, 90, 90, 90, cv2.BORDER_CONSTANT), (0, 0), 45)
    x0, y0 = x - 90, max(0, y - 90)
    cx = min(W, x0 + glow.shape[1]) - x0
    g = glow[y0 - (y - 90):, :cx][:H - y0]
    img[y0:y0 + g.shape[0], x0:x0 + cx] = cv2.add(img[y0:y0 + g.shape[0], x0:x0 + cx], g)
    v = min(H - y, h)
    ww = min(W - x, w)
    img[y:y + v, x:x + ww] = (img[y:y + v, x:x + ww] * (1 - a[:v, :ww]) + big[:v, :ww, :3] * a[:v, :ww]).astype(np.uint8)
    for r in range(1, 8):
        img[y + r * q - 2:y + r * q + 2, x:x + ww] = (img[y + r * q - 2:y + r * q + 2, x:x + ww] * .72).astype(np.uint8)
    return img


def label():
    """The disk sticker of the box, with other words."""
    k, w, h = 2, 440, 292
    im = Image.new("RGBA", (w * k, h * k))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle((0, 0, w * k - 1, h * k - 1), 24 * k, (236, 229, 207, 255))
    d.rounded_rectangle((10 * k, 10 * k, (w - 10) * k, (h - 10) * k), 16 * k, (34, 30, 98, 255))
    for i, c in enumerate(((214, 48, 36), (240, 134, 32), (248, 214, 50), (62, 164, 62), (52, 92, 190))):
        d.rectangle((10 * k, (160 + i * 11) * k, (w - 10) * k, (171 + i * 11) * k - 1), c)
    for t, y, z, c in (("NEW C64 GAME", 8, 128, (255, 255, 255)), ("OFFICIAL TEASER", 216, 62, (190, 184, 255))):
        f = font("hud", z * k)
        while d.textlength(t, font=f) > (w - 44) * k:
            z -= 1
            f = font("hud", z * k)
        a = d.textbbox((0, 0), t, font=f)
        top, bottom = ((18, 156) if y < 100 else (219, 277))
        d.text(((w * k - a[0] - a[2]) / 2, (top + bottom) * k / 2 - (a[1] + a[3]) / 2), t, font=f, fill=(*c, 255))
    return np.array(im.resize((w, h), Image.LANCZOS))[..., [2, 1, 0, 3]]


def bubble():
    """What he says. Bill Gates denies that he ever did."""
    ink, q = (16, 16, 20, 255), 20
    m = np.zeros((24, 43), np.uint8)  # the bubble in chunky pixels, its words in modern type
    m[1:17, 1:42] = 1
    for y, x in ((1, 1), (1, 2), (2, 1)):  # stepped corners
        for a, b in ((y, x), (17 - y, x), (y, 42 - x), (17 - y, 42 - x)):
            m[a, b] = 0
    for y, x, w in ((17, 30, 6), (18, 31, 5), (19, 33, 3), (20, 34, 1)):
        m[y, x:x + w] = 1
    edge = cv2.dilate(m, np.ones((3, 3), np.uint8)) - m
    rgba = np.zeros((*m.shape, 4), np.uint8)
    rgba[edge > 0] = (*[int(c) for c in LBLUE[::-1]], 255)
    rgba[m > 0] = 255
    im = Image.fromarray(rgba.repeat(q, 0).repeat(q, 1))
    d = ImageDraw.Draw(im)
    f = font("hud", 134)
    x = (860 - d.textlength("640K OUGHT TO BE", font=f)) / 2
    for part, col in (("64", ink), ("0", (170, 170, 176, 255)), ("K OUGHT TO BE", ink)):
        d.text((x, 20), part, font=f, fill=col)
        w = d.textlength(part, font=f)
        if part == "0":
            d.line([(x - 14, 156), (x + w + 14, 46)], (225, 20, 30, 255), 20)
        x += w
    g = font("hud", 111)
    d.text(((860 - d.textlength("ENOUGH FOR ANYBODY", font=g)) / 2, 158), "ENOUGH FOR ANYBODY", font=g, fill=ink)
    h = font("hud", 48)
    d.text(((860 - d.textlength("– BILL GATES NEVER SAID", font=h)) / 2, 288), "– BILL GATES NEVER SAID", font=h, fill=(200, 20, 30, 255))
    return np.array(im)[..., [2, 1, 0, 3]]


a, b = krampus(), pixels()
edge = np.interp(np.arange(H), (0, H), (1040, 860))
mask = (np.arange(W)[None] > edge[:, None])[..., None]
img = np.where(mask, b, a)
cv2.line(img, (1040, 0), (860, H), (0, 0, 0), 34, cv2.LINE_AA)
cv2.line(img, (1040, 0), (860, H), (255, 255, 255), 16, cv2.LINE_AA)
img[-420:] = (img[-420:] * np.linspace(1, .3, 420)[:, None, None]).astype(np.uint8)
stamp(img, title("THE GAMER'S SOLUTION TO THE", "hud", 84, STEEL, .02), 450, 765, 1, 1, -.05)
stamp(img, title("RAM SHORTAGE", "hud", 180, GOLD, 0), 452, 905, 1, 1, -.05)
stamp(img, bubble(), 1478, 250)
stamp(img, petscii("JUST", WHT, 15), 1275, 515)
stamp(img, petscii("USE", WHT, 15), 1215, 675)
stamp(img, petscii("A C64", YELLOW, 22), 1415, 880)
stamp(img, label(), 186, 130, .76, 1, -.1)
cv2.imwrite(out, cv2.resize(img, (1280, 720), interpolation=cv2.INTER_AREA), [cv2.IMWRITE_JPEG_QUALITY, 93])
