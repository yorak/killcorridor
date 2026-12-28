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


def bubble():
    """What he says. Bill Gates denies that he ever did."""
    im = Image.new("RGBA", (860, 480))
    d = ImageDraw.Draw(im)
    ink, white = (16, 16, 20, 255), (255, 255, 255, 255)
    d.rounded_rectangle((6, 6, 853, 350), 44, white, ink, 6)
    d.polygon([(610, 344), (720, 344), (690, 408)], white)
    f = font("hud", 140)
    x = (860 - d.textlength("640K OUGHT TO BE", font=f)) / 2
    for part, col in (("64", ink), ("0", (170, 170, 176, 255)), ("K OUGHT TO BE", ink)):
        d.text((x, 20), part, font=f, fill=col)
        w = d.textlength(part, font=f)
        if part == "0":
            d.line([(x - 14, 156), (x + w + 14, 46)], (225, 20, 30, 255), 20)
        x += w
    g = font("hud", 116)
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
stamp(img, bubble(), 1478, 262)
stamp(img, petscii("JUST", WHT, 15), 1275, 515)
stamp(img, petscii("USE", WHT, 15), 1215, 675)
stamp(img, petscii("A C64", YELLOW, 22), 1415, 880)
stamp(img, tag([("NEW GAME", 22, 122, 0), ("OFFICIAL TEASER", 178, 76, 0)], (60, 60, 230), (255, 255, 255)), 186, 122, .7, 1, -.1)
cv2.imwrite(out, cv2.resize(img, (1280, 720), interpolation=cv2.INTER_AREA), [cv2.IMWRITE_JPEG_QUALITY, 93])
