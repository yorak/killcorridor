"""Moving pictures out of painted layers: a camera with depth, and everything that burns, breathes or shoots.

All coordinates are those of the 1344x756 paintings; the files themselves are larger.
"""
import math
import cv2
import numpy as np

W, H, PW, PH = 1920, 1080, 1344, 756
FIT = W / PW


def noise(t, k=0.0):
    """Smooth wobble in -1..1."""
    return (math.sin(t * 2.1 + k * 7.3) + math.sin(t * 3.7 + k * 3.1) + math.sin(t * 5.9 + k * 1.7)) / 3


def rand(*k):
    return (math.sin(sum(v * f for v, f in zip(k, (12.9898, 78.233, 37.719)))) * 43758.5453) % 1


def ease(k):
    k = min(1, max(0, k))
    return k * k * (3 - 2 * k)


class Sprite:
    """Premultiplied picture whose top left corner is at x, y of the painting; mips for scaling down."""
    def __init__(s, bgra, x=0.0, y=0.0, k=None):
        s.k = k or bgra.shape[1] / PW  # pixels per unit
        a = bgra[..., 3]
        bx, by, bw, bh = cv2.boundingRect((a > 3).astype(np.uint8))
        bgra = bgra[by:by + bh, bx:bx + bw]
        s.x, s.y, s.w, s.h = x + bx / s.k, y + by / s.k, bw / s.k, bh / s.k
        f = bgra.astype(np.float32)
        f[..., :3] *= f[..., 3:] / 255
        s.mips = [np.ascontiguousarray((f + .5).astype(np.uint8))]
        while min(s.mips[-1].shape[:2]) > 24 and len(s.mips) < 4:
            s.mips.append(cv2.resize(s.mips[-1], None, fx=.5, fy=.5, interpolation=cv2.INTER_AREA))

    def crop(s, x0, y0, x1, y1):
        c = object.__new__(Sprite)
        k, m = s.k, s.mips[0]
        a, b = max(0, int((x0 - s.x) * k)), max(0, int((y0 - s.y) * k))
        f = m[b:int((y1 - s.y) * k), a:int((x1 - s.x) * k)].copy()
        c.k, c.x, c.y, c.w, c.h, c.mips = k, s.x + a / k, s.y + b / k, f.shape[1] / k, f.shape[0] / k, [f]
        while min(c.mips[-1].shape[:2]) > 24 and len(c.mips) < 4:
            c.mips.append(cv2.resize(c.mips[-1], None, fx=.5, fy=.5, interpolation=cv2.INTER_AREA))
        return c


class Cam:
    """Looks at x, y; moving in by z brings a layer at depth d (1 = far away) closer the smaller d is."""
    def __init__(s, x=PW / 2, y=PH / 2, zoom=1.06, z=0.0, roll=0.0, shake=(0, 0), home=(PW / 2, PH / 2)):
        s.x, s.y, s.zoom, s.z, s.roll, s.shake, s.home = x, y, zoom, z, roll, shake, home

    def matrix(s, d=1.0):
        """2x3 matrix from the painting to the screen. At z = 0 and x, y = home all layers fit together."""
        k = FIT * s.zoom * d / max(.05, d - s.z)
        px, py = s.home[0] + (s.x - s.home[0]) / d ** .8, s.home[1] + (s.y - s.home[1]) / d ** .8
        c, n = math.cos(s.roll) * k, math.sin(s.roll) * k
        return np.array([[c, -n, W / 2 + s.shake[0] / d - c * px + n * py], [n, c, H / 2 + s.shake[1] / d - n * px - c * py]])


def local(ax, ay, sx=1.0, sy=None, rot=0.0, dx=0.0, dy=0.0):
    """Scale and turn about ax, ay, then move."""
    sy = sx if sy is None else sy
    c, n = math.cos(rot), math.sin(rot)
    a, b, e, f = c * sx, -n * sy, n * sx, c * sy
    return np.array([[a, b, ax + dx - a * ax - b * ay], [e, f, ay + dy - e * ax - f * ay]])


def mul(a, b):
    return a @ np.vstack([b, [0, 0, 1]])


def warped(sp, m):
    """The sprite on the part of the screen it covers: (picture, x, y) or None."""
    scale = math.sqrt(abs(m[0, 0] * m[1, 1] - m[0, 1] * m[1, 0]))
    lvl = 0
    while lvl + 1 < len(sp.mips) and sp.k / 2 ** (lvl + 1) >= scale * .8:
        lvl += 1
    img = sp.mips[lvl]
    kx, ky = img.shape[1] / sp.w, img.shape[0] / sp.h
    c = m @ np.array([[sp.x, sp.x + sp.w, sp.x, sp.x + sp.w], [sp.y, sp.y, sp.y + sp.h, sp.y + sp.h], [1, 1, 1, 1]])
    x0, x1 = max(0, int(c[0].min()) - 1), min(W, int(c[0].max()) + 2)
    y0, y1 = max(0, int(c[1].min()) - 1), min(H, int(c[1].max()) + 2)
    if x1 <= x0 or y1 <= y0:
        return None
    a = mul(m, np.array([[1 / kx, 0, sp.x + .5 / kx], [0, 1 / ky, sp.y + .5 / ky]]))
    a[0, 2] -= x0 + .5
    a[1, 2] -= y0 + .5
    return cv2.warpAffine(img, a, (x1 - x0, y1 - y0), flags=cv2.INTER_LINEAR, borderMode=cv2.BORDER_CONSTANT), x0, y0


def draw(dst, sp, m, alpha=1.0, gain=1.0, add=False):
    if alpha <= .004:
        return
    r = warped(sp, m)
    if r is None:
        return
    p, x, y = r
    roi = dst[y:y + p.shape[0], x:x + p.shape[1]]
    rgb = p[..., :3]
    g = np.broadcast_to(np.asarray(gain, np.float64) * alpha, 3)
    if (g != 1).any():
        rgb = cv2.multiply(rgb, (*g, 0))
    if not add:
        a = p[..., 3]
        inv = cv2.convertScaleAbs(a, alpha=-alpha, beta=255) if alpha != 1 else 255 - a
        roi[:] = cv2.multiply(roi, cv2.merge([inv, inv, inv]), scale=1 / 255)
    roi[:] = cv2.add(roi, rgb)


def _ball(n=256):
    y, x = np.mgrid[0:n, 0:n] / (n - 1) * 2 - 1
    r = np.clip(1 - np.sqrt(x * x + y * y), 0, 1)
    return (r ** 2).astype(np.float32)


BALL = _ball()


def light(dst, m, x, y, r, col, k):
    """Adds a soft light of radius r at x, y of the painting; brightens what is there more than the black."""
    if k <= .01:
        return
    px, py = m @ np.array([x, y, 1])
    r = r * math.hypot(m[0, 0], m[1, 0])
    x0, x1, y0, y1 = max(0, int(px - r)), min(W, int(px + r)), max(0, int(py - r)), min(H, int(py + r))
    if x1 - x0 < 2 or y1 - y0 < 2:
        return
    a = np.array([[2 * r / 256, 0, px - r - x0], [0, 2 * r / 256, py - r - y0]])
    b = cv2.warpAffine(BALL, a, (x1 - x0, y1 - y0), flags=cv2.INTER_LINEAR)[..., None] * (np.array(col, np.float32) * k)
    roi = dst[y0:y1, x0:x1]
    f = roi.astype(np.float32)
    roi[:] = np.clip(f + b * (.14 + f / 300) * (1 - .85 * (f / 255) ** 1.5), 0, 255).astype(np.uint8)


def tint(img, col, k):
    return cv2.convertScaleAbs(cv2.multiply(img, tuple(1 - k + k * c for c in col) + (0,))) if k > 0 else img


class Parts:
    """Snow and embers with depth."""
    def __init__(s, n, seed):
        s.p = np.random.default_rng(seed).random((n, 5))

    def draw(s, dst, t, k=1.0, ember=False, wind=.03, fall=1.0, cam=None):
        small = np.zeros((H // 2, W // 2, 3), np.uint8)
        ox, oy = (0, 0) if cam is None else ((cam.x - PW / 2) / PW, (cam.y - PH / 2) / PH)
        zoom = 1 if cam is None else 1 + cam.z * .8
        for px, py, z, w, v in s.p[:int(len(s.p) * k)]:
            sp = (.05 + .16 * z * z) * fall
            x = (px + (wind * (1 + 2 * z)) * t + .012 * math.sin(t * (1 + v) + w * 9) - ox * (1 + 2 * z)) % 1
            y = (py + (-1.6 if ember else 1) * sp * t - oy * (1 + 2 * z)) % 1
            x, y = .5 + (x - .5) * (1 + (zoom - 1) * (1 + z)), .5 + (y - .5) * (1 + (zoom - 1) * (1 + z))
            if ember:
                b = .45 + .55 * abs(math.sin(t * (4 + 6 * v) + w * 20))
                q = (int(x * W / 2), int(y * H / 2))
                cv2.line(small, q, (int(q[0] - wind * 90 * (1 + z)), int(q[1] + 3 + 5 * z)), (30 * b, 130 * b, 255 * b), 1 + int(z * 2), cv2.LINE_AA)
            else:
                b = (80 + 150 * z) * (1 if z < .9 else .5)
                cv2.circle(small, (int(x * W / 2 * 8), int(y * H / 2 * 8)), int(8 * (.6 + 1.7 * z ** 3 + 5 * max(0, z - .9) * 10)), (b, b * .97, b * .93), -1, cv2.LINE_AA, 3)
        dst[:] = cv2.add(dst, cv2.resize(cv2.GaussianBlur(small, (0, 0), 1.3), (W, H)))


def smoke(dst, sp, m, t, ax, ay, dx, dy, n=3, per=2.6, s0=.55, s1=1.5, alpha=1.0, gain=1.0, turn=.12, seed=0):
    """Endless plume: n copies of sp grow from ax, ay, drift along dx, dy and dissolve."""
    order = sorted(range(n), key=lambda i: -((t / per + i / n) % 1))
    for i in order:
        k = (t / per + i / n) % 1
        lap = int(t / per + i / n)
        a = math.sin(math.pi * k ** .7) ** 1.2
        s = s0 + (s1 - s0) * k ** .8
        draw(dst, sp, mul(m, local(ax, ay, s * (1 + .08 * noise(t, lap + i)), s, (rand(lap, i, seed) - .5) * turn * 2, dx * k, dy * k)), alpha * a, gain)


# --- the four paintings ---------------------------------------------------------------------------

class Art:
    def __init__(s, folder):
        s.dir = folder

    def raw(s, n):
        im = cv2.imread(str(s.dir / f"{n}.png"), -1)
        assert im is not None, n
        return im if im.shape[2] == 4 else np.dstack([im, np.full(im.shape[:2], 255, np.uint8)])

    def get(s, n):
        return Sprite(s.raw(n))


class Peace:
    """The tree in the clearing. power: 1 its lights burn, 0 they are out."""
    def __init__(s, art):
        s.bg, s.fg = art.get("lone_christmas_tree_bg"), art.get("lone_christmas_tree_fg")
        im = art.raw("lone_christmas_tree_mg_the_tree")
        s.tree = Sprite(im)
        f = im.astype(np.float32)
        hi, lo = f[..., :3].max(2), f[..., :3].min(2)
        h, w = hi.shape
        glow = np.clip((hi - 165) / 60, 0, 1) * np.clip((hi - lo - 45) / 60, 0, 1) * f[..., 3] / 255
        glow[int(h * .77):] = 0
        field = cv2.resize(np.random.default_rng(3).random((48, 86)).astype(np.float32), (w, h), interpolation=cv2.INTER_NEAREST)
        s.bulbs = []
        for i in range(3):
            g = glow * ((field * 3).astype(int) == i)
            g = np.clip(g + 1.6 * cv2.GaussianBlur(g, (0, 0), 14), 0, 1)
            s.bulbs.append(Sprite(np.dstack([f[..., :3].clip(0, 255), g * 255]).astype(np.uint8)))
        s.big, s.small = (s.tile(art, n) for n in ("bigflakes", "small_flakes"))
        s.snow = Parts(200, 5)

    def tile(s, art, n):
        im = art.raw(f"lone_christmas_tree_falling_snow_{n}_tiling").astype(np.float32)
        a = im[..., 3:]
        a = np.clip(a - np.median(a[a > 0]) * 1.3 if n[0] == "s" else a, 0, 255) / 255
        return cv2.resize((np.array([255, 246, 236]) * a).astype(np.uint8), (W, H), interpolation=cv2.INTER_AREA)

    def fall(s, dst, im, t, vx, vy, z, k):
        m = np.float32([[z, 0, (vx * t) % (W * z)], [0, z, (vy * t) % (H * z)]])
        dst[:] = cv2.add(dst, cv2.multiply(cv2.warpAffine(im, m, (W, H), borderMode=cv2.BORDER_WRAP), (k, k, k, 0)))

    def draw(s, cam, t, power=1.0, snow=1.0, dark=0.0):
        img = np.zeros((H, W, 3), np.uint8)
        dim = (1 - .72 * (1 - power)) * (1 - dark)
        cold = (dim * (1 + .1 * (1 - power)), dim, dim * (1 - .15 * (1 - power)))
        draw(img, s.bg, cam.matrix(1), gain=cold)
        m = cam.matrix(.62)
        beat = .85 + .15 * math.sin(t * 1.7)
        light(img, m, 672, 560, 520, (60, 130, 235), .42 * power * beat)
        draw(img, s.tree, m, gain=tuple(.92 * c * (1 - .45 * (1 - power)) for c in cold))
        for i, b in enumerate(s.bulbs):
            draw(img, b, m, power * (.35 + .5 * (.5 + .5 * math.sin(t * 3.1 + i * 2.1))), add=True)
        light(img, m, 672, 108, 150 + 12 * noise(t), (110, 210, 255), 1.0 * power * beat)
        s.fall(img, s.small, t * snow, 26, 80, 1.0, .55)
        near = cam.matrix(.34)
        near[1, 2] = min(near[1, 2], 120)  # its upper edge stays behind the black bar
        draw(img, s.fg, near, gain=tuple(c * (.8 + .2 * power) for c in cold))
        s.fall(img, s.big, t * snow, 60, 190, 1.5, .9)
        s.snow.draw(img, t, .8, fall=snow, cam=cam)
        return img


class Forest:
    """Eyes that open one pair after the other, and what stands between them."""
    def __init__(s, art, at):
        s.bg, s.fg, s.at = art.get("krampus_forest_bg"), art.get("krampus_forest_fg"), at
        im = art.raw("krampus_forest_creatures")
        k = im.shape[1] / PW
        he = im.copy()
        he[:, :int(522 * k)] = 0
        he[:, int(832 * k):] = 0
        he[int(395 * k):int(475 * k), :int(551 * k)] = 0
        s.he = Sprite(he)
        f = im.astype(np.float32)
        red = np.clip((f[..., 2] - 1.6 * f[..., 1] - 40) / 90, 0, 1) * f[..., 3] / 255
        r = cv2.resize(red, (PW, PH), interpolation=cv2.INTER_AREA)
        r[:, 550:800] *= 0
        n, lab, st, ce = cv2.connectedComponentsWithStats((cv2.GaussianBlur(cv2.dilate(r, np.ones((3, 17))), (0, 0), 1) > .25).astype(np.uint8))
        s.eyes = sorted(((float(ce[i][0]), float(ce[i][1])) for i in range(1, n) if st[i, 4] > 60), key=lambda p: rand(p[0], p[1]))
        eye = np.zeros((60, 120, 4), np.uint8)
        for x, d in ((36, 1), (84, -1)):
            cv2.ellipse(eye, (x, 30), (15, 7), 16 * d, 0, 360, (40, 40, 255, 255), -1, cv2.LINE_AA)
            cv2.ellipse(eye, (x, 30), (7, 4), 16 * d, 0, 360, (170, 210, 255, 255), -1, cv2.LINE_AA)
        s.eye = Sprite(eye, -10, -5, 6)
        s.his = Sprite(np.dstack([f[..., :3], red * 255]).astype(np.uint8)).crop(640, 226, 705, 254)
        s.breath = Sprite(art.raw("yelling_santa_breathsmoke"))
        s.snow = Parts(160, 9)

    def draw(s, cam, t, now, shape=0.0, stare=0.0, roar=0.0):
        """shape: how much of him can be seen; stare: how bright his eyes are."""
        img = np.zeros((H, W, 3), np.uint8)
        pulse = .5 + .5 * math.sin(t * 6.28 / 1.1)
        k = .3 + .35 * shape + .06 * pulse
        draw(img, s.bg, cam.matrix(1), gain=(k * .95, k * .9, k * (1.05 + .5 * shape + .3 * roar)))
        m = cam.matrix(.8)
        for i, (x, y) in enumerate(s.eyes[:16] + [(x + 37 * (i % 3 - 1), y + 18 + 9 * (i % 4)) for i, (x, y) in enumerate(s.eyes[:14])]):
            at = s.at[i] if i < len(s.at) else s.at[-1] + .06 * (i - len(s.at))
            u = now - at
            if u < 0:
                continue
            lid = min(1, u / .12) * (0 if (u * .8 + i * .37) % 2.7 < .09 else 1)
            z = .55 + .45 * rand(i, 2) + .5 * (y > 390)
            draw(img, s.eye, mul(m, np.array([[z, 0, x + 1.5 * noise(t, i)], [0, z * lid + .01, y + noise(t * .7, i + 9)]])), .9, add=True)
            light(img, m, x, y, 34 * z, (20, 20, 255), 1.1 * lid)
        m = mul(cam.matrix(.6), local(672, 535, 1 + .006 * math.sin(t * 2.6), 1 + .012 * math.sin(t * 2.6)))
        if shape > 0:
            light(img, m, 672, 330, 330, (20, 20, 190), .8 * shape)
            draw(img, s.he, m, min(1, shape * 1.6), gain=.12 + .95 * shape)
        if stare > 0:
            draw(img, s.his, m, stare, gain=1.5, add=True)
            for x in (656, 684):
                light(img, m, x, 240, 15 + 14 * roar, (30, 30, 255), (.8 + .3 * pulse + .6 * roar) * stare)
        if shape > .3:
            for side in (1, -1):
                q = mul(m, np.array([[side * .55, 0, 672 + side * 6 - side * .55 * 690], [0, .5, 268 - .5 * 418]]))
                smoke(img, s.breath, q, t, 690, 418, 90, 30 - 60 * roar, 2, 1.5, .15, 1.0 + .5 * roar, .75 * shape, (1, .92, .9), seed=side)
        draw(img, s.fg, cam.matrix(.32), gain=.35 + .5 * shape)
        s.snow.draw(img, t, .6, cam=cam)
        return img


class Face:
    """Santa, very close. yell: 0 he breathes, 1 he shouts."""
    def __init__(s, art, name="Gemini_Generated_Image"):
        s.bg, s.man, s.breath = art.get("yelling_santa_bg"), art.get(name), art.get("yelling_santa_breathsmoke")
        for sp in (s.bg,):
            sp.mips = [cv2.GaussianBlur(m, (0, 0), 7 / 2 ** i) for i, m in enumerate(sp.mips)]
        s.embers, s.snow = Parts(150, 11), Parts(120, 12)

    def draw(s, cam, t, yell=0.0):
        img = np.zeros((H, W, 3), np.uint8)
        fire = .85 + .15 * noise(t * 4) + .1 * noise(t * 9, 4)
        draw(img, s.bg, cam.matrix(1), gain=(.9, .9, .95 * fire))
        light(img, cam.matrix(1), 120, 480, 520, (20, 110, 255), .6 * fire)
        m = mul(cam.matrix(.55), local(672, 756, 1 + .006 * math.sin(t * 2.2) + .02 * yell, 1 + .012 * math.sin(t * 2.2) + .03 * yell, .004 * noise(t)))
        draw(img, s.man, m)
        light(img, m, 330, 420, 380, (10, 90, 255), .55 * fire)
        light(img, m, 1010, 330, 330, (255, 120, 30), .16)
        smoke(img, s.breath, m, t, 690, 418, 130 + 150 * yell, -40 - 40 * yell, 3, 2.4 - 1.3 * yell, .1, 1.1 + 1.6 * yell, .5 + .5 * yell)
        if yell:
            smoke(img, s.breath, mul(m, np.array([[-1, 0, 2 * 676], [0, 1, 0]])), t + .4, 690, 418, 150, -20, 2, 1.1, .1, 2.2, .7 * yell)
        s.snow.draw(img, t, .7, cam=cam)
        s.embers.draw(img, t, .5 + .5 * yell, True, cam=cam)
        return img


SANTAS = {  # feet, depth, gun (muzzle, box in the guns layer), how he moves
    "saw": ((610, 445), .80, (700, 285), (560, 262, 722, 418)),
    "flamer": ((800, 465), .78, (872, 346), (745, 332, 880, 402)),
    "rifle": ((390, 530), .76, (296, 374), (285, 345, 482, 432)),
    "minigun": ((520, 660), .66, (398, 549), (376, 400, 618, 596)),
    "cane": ((870, 650), .66, (980, 440), (810, 372, 1015, 566)),
    "hood": ((690, 715), .60, (781, 562), (628, 472, 792, 570)),
}
MUZZLE = {"minigun": (232, 505, 402, 618, 1), "rifle": (205, 350, 300, 396, 1), "hood": (778, 545, 910, 624, 1)}
BEASTS = [(250, 310, 60), (365, 270, 45), (465, 290, 75), (345, 330, 50), (560, 280, 40), (810, 290, 45), (862, 285, 60), (935, 290, 45), (1085, 340, 65), (1150, 290, 45), (215, 250, 40), (178, 465, 45), (80, 590, 90), (1175, 520, 55), (1285, 590, 90)]


class Battle:
    """Six Santas, one tree. fire says who is shooting, from 0 to 1."""
    def __init__(s, art):
        bg = art.raw("defenders_background")
        k = bg.shape[1] / PW
        # the barriers in front are a layer of their own: fill their place with snow
        small = cv2.resize(bg[..., :3], (PW, PH), interpolation=cv2.INTER_AREA)
        hole = np.zeros((PH, PW), np.uint8)
        for p in ([(95, 640), (215, 575), (300, 600), (395, 605), (490, 675), (560, 725), (560, 756), (90, 756)], [(840, 756), (855, 665), (970, 595), (1095, 585), (1215, 630), (1225, 756)]):
            cv2.fillPoly(hole, [np.array(p)], 255)
        fill = cv2.inpaint(cv2.resize(small, None, fx=.25, fy=.25, interpolation=cv2.INTER_AREA), cv2.resize(hole, None, fx=.25, fy=.25, interpolation=cv2.INTER_NEAREST), 5, cv2.INPAINT_TELEA)
        fill = cv2.resize(fill, (bg.shape[1], bg.shape[0]), interpolation=cv2.INTER_CUBIC).astype(np.float32)
        y0, x0 = int(480 * k), int(420 * k)
        tex = bg[y0:y0 + int(110 * k), x0:x0 + int(480 * k), :3].astype(np.float32)
        tex -= cv2.GaussianBlur(tex, (0, 0), 30)
        tex = np.tile(np.vstack([np.hstack([tex, tex[:, ::-1]]), np.hstack([tex, tex[:, ::-1]])[::-1]]), (4, 2, 1))[:bg.shape[0], :bg.shape[1]]
        a = cv2.GaussianBlur(cv2.resize(hole, (bg.shape[1], bg.shape[0])), (0, 0), 6)[..., None] / 255.
        bg[..., :3] = np.clip(bg[..., :3] * (1 - a) + (fill + tex) * a, 0, 255)
        s.bg = Sprite(bg)
        h = art.raw("defenders_mg_monsters_and_walls")
        h = cv2.resize(h, None, fx=.6, fy=.6, interpolation=cv2.INTER_AREA)
        q = h.shape[1] / PW
        cut = np.full(h.shape[:2], 255, np.uint8)
        for p in ([(0, 0), (1344, 0), (1344, 198), (0, 198)], [(0, 0), (178, 0), (178, 395), (150, 440), (120, 470), (0, 470)], [(1172, 0), (1344, 0), (1344, 475), (1250, 475), (1172, 420)],
                  [(557, 0), (788, 0), (788, 400), (557, 400)], [(940, 330), (1040, 300), (1040, 390), (940, 390)]):
            cv2.fillPoly(cut, [(np.array(p) * q).astype(np.int32)], 0)
        h[..., 3] = (h[..., 3] * (cv2.GaussianBlur(cut, (0, 0), 2) / 255.)).astype(np.uint8)
        s.horde_img = h
        f = h.astype(np.float32)
        f[..., :3] *= f[..., 3:] / 255
        s.horde = f.astype(np.uint8)
        hh, ww = h.shape[:2]
        s.gy, s.gx = np.mgrid[0:hh, 0:ww].astype(np.float32)
        s.weights = []
        for x, y, r in BEASTS:
            wt = cv2.resize(np.exp(-((np.mgrid[0:PH:8, 0:PW:8][1] - x) ** 2 + (np.mgrid[0:PH:8, 0:PW:8][0] - y) ** 2) / (2 * (r * .62) ** 2)).astype(np.float32), (ww, hh))
            s.weights.append(wt)
        s.q = q
        plumes = art.get("defenders_plumes_background")
        s.plumes = [(plumes.crop(325, 0, 540, 158), 500, 150, -60, -120), (plumes.crop(790, 0, 1020, 165), 822, 158, 70, -120)]
        boom = art.get("defenders_muzzle_flames_and_explosion")
        s.booms = [(boom.crop(430, 140, 615, 345), 610, 285), (boom.crop(722, 140, 850, 322), 735, 260)]
        s.muzzle = {n: boom.crop(*b[:4]) for n, b in MUZZLE.items()}
        s.tracers = [boom.crop(186, 144, 248, 178), boom.crop(290, 230, 336, 288)]
        s.flame = art.get("defenders_flamethrower_flame").crop(855, 130, 1145, 360)
        front = art.get("defenders_fg_monsters_and_barrier")
        s.front = [front.crop(0, 530, 560, 756), front.crop(830, 530, 1344, 756)]
        guns = art.get("defenders_guns")
        s.men = {n: art.get(f"santa_{n}") for n in SANTAS}
        s.guns = {n: guns.crop(*SANTAS[n][3]) for n in SANTAS}
        gi = art.raw("defenders_guns")
        lab = cv2.connectedComponents((gi[..., 3] > 40).astype(np.uint8))[1]
        for n, (_, _, _, b) in SANTAS.items():  # only the gun itself, not its neighbours' or the casings
            x0, y0, x1, y1 = (int(v * k) for v in b)
            c = lab[y0:y1, x0:x1]
            ids, cnt = np.unique(c[c > 0], return_counts=True)
            only = gi.copy()
            only[lab != ids[cnt.argmax()]] = 0
            s.guns[n] = Sprite(only)
        s.casing = Sprite(gi).crop(582, 543, 608, 564)
        s.snow, s.embers = Parts(260, 21), Parts(200, 22)

    def monsters(s, dst, m, t, rush):
        dx, dy = np.zeros(s.gx.shape, np.float32), np.zeros(s.gx.shape, np.float32)
        for i, (w, (x, y, r)) in enumerate(zip(s.weights, BEASTS)):
            f = 5 + 2.5 * rand(i, 4)
            dx += w * (2.6 * math.sin(t * f + i * 2) + rush * 9 * (1 if x < 672 else -1)) * s.q
            dy += w * (-abs(math.sin(t * f * .8 + i)) * 4.5 + rush * 4) * s.q
        im = cv2.remap(s.horde, s.gx - dx, s.gy - dy, cv2.INTER_LINEAR, borderMode=cv2.BORDER_CONSTANT)
        p = object.__new__(Sprite)
        p.k, p.x, p.y, p.w, p.h, p.mips = s.q, 0, 0, PW, PH, [im]
        draw(dst, p, m)

    def behind(s, img, cam, t, d, horde, rush, booms):
        far = cam.matrix(1)
        draw(img, s.bg, far, gain=d)
        for i, (p, ax, ay, dx, dy) in enumerate(s.plumes):
            light(img, far, ax, ay - 20, 150 + 20 * noise(t * 3, i), (20, 100, 255), .7)
            smoke(img, p, far, t + i, ax, ay, dx, dy, 4, 3.4, .5, 1.7, .8, d, .15, i)
        for x, y in ((102, 185), (1240, 185), (68, 385), (142, 360), (1230, 385)):
            light(img, far, x, y, 90 + 25 * noise(t * 6, x), (20, 110, 255), .8 + .3 * noise(t * 8, x))
        if horde > 0:
            s.monsters(img, cam.matrix(.9), t, rush)
        for i, (p, ax, ay) in enumerate(s.booms):
            per = 1.1 + .3 * i
            k = ((t + i * .55) / per) % 1
            if booms > 0 and k < .8:
                a = min(1, k / .04) * (1 - max(0, (k - .25) / .55))
                z = .35 + .75 * (1 - (1 - min(1, k / .3)) ** 3)
                draw(img, p, mul(cam.matrix(.86), local(ax, ay, z, z, .1 * noise(t, i))), a * booms, 1.1)
                light(img, cam.matrix(.86), ax + (-60, 50)[i], ay, 330, (40, 150, 255), 1.5 * a * booms * (1 - k))

    def draw(s, cam, t, fire=None, horde=1.0, rush=0.0, booms=1.0, men=1.0, dark=0.0, only=None, base=None):
        fire = fire or {}
        on = lambda n: fire.get(n, 0) if n in fire else fire.get("all", 0)
        img = np.zeros((H, W, 3), np.uint8) if base is None else base.copy()
        far = cam.matrix(1)
        d = 1 - dark
        if base is None:
            s.behind(img, cam, t, d, horde, rush, booms)
        flick = lambda n, hz=20: rand(int(t * hz), len(n), 3)
        for i, (n, (feet, depth, muz, _)) in enumerate(SANTAS.items()):
            if only and n not in only or men <= 0:
                continue
            f = on(n)
            m = cam.matrix(depth)
            jit = (flick(n, 30) - .5) * f
            kick = {"minigun": (2.2, -.8), "rifle": (2.4, -.2), "hood": (-2.0, -1.2), "flamer": (-1.0, .3), "saw": (0, 0), "cane": (0, 0)}[n]
            swing = .035 * math.sin(t * 7.5) * f if n == "cane" else .012 * math.sin(t * 4.2) * f if n == "saw" else 0
            b = math.sin(t * 2.4 + i * 1.3)
            body = local(*feet, 1 - .003 * b, 1 + .007 * b, .006 * noise(t * .8, i) + swing, kick[0] * jit * 1.3, kick[1] * jit)
            q = mul(m, body)
            draw(img, s.men[n], q, gain=d)
            if n in ("minigun", "rifle", "hood", "saw", "flamer") and f > 0:  # the gun shakes in his hands
                a = 1.5 if n == "saw" else .9
                draw(img, s.guns[n], mul(q, local(*muz, dx=a * f * (flick(n, 40) - .5) * 2, dy=a * f * (flick(n + "y", 40) - .5) * 2, rot=.004 * jit)), gain=d)
            if n in s.muzzle and f > 0 and (flick(n, 24) > .28 or n == "minigun"):
                z = .75 + .55 * flick(n + "z", 24)
                draw(img, s.muzzle[n], mul(q, local(*muz, z, z * (.85 + .3 * flick(n, 24)), .12 * (flick(n + "r", 24) - .5))), f, 1.15)
                light(img, q, *muz, 210 if n != "minigun" else 300, (40, 150, 255), 1.3 * f * z)
            if n == "flamer" and f > 0:
                smoke(img, s.flame, q, t * 1.0, 868, 346, 26, -14, 4, .5, .55, 1.25, f, 1.1, .1, 4)
                draw(img, s.flame, mul(q, local(864, 346, 1 + .05 * noise(t * 9), 1 + .1 * noise(t * 11, 2), .03 * noise(t * 7, 3))), f * .85)
                light(img, q, 990, 300, 380, (20, 110, 255), (1.2 + .4 * noise(t * 9)) * f)
            if n == "minigun" and f > 0:
                for j in range(16):  # casings rain
                    u = (t * 1.6 + j / 16) % 1
                    r0, r1 = rand(j, int(t * 1.6 + j / 16)), rand(j, int(t * 1.6 + j / 16), 5)
                    x, y = 545 + (20 + 90 * r0) * u - 20 * r1 * u, 520 - (60 + 60 * r1) * u + 240 * u * u
                    if y < 690:
                        draw(img, s.casing, mul(m, np.array([[math.cos(u * 20 + j), -math.sin(u * 20 + j), x], [math.sin(u * 20 + j), math.cos(u * 20 + j), y]]) @ np.array([[1, 0, -595], [0, 1, -553.5], [0, 0, 1]])), f)
            if n == "saw" and f > 0:
                for j in range(14):
                    u = (t * 3 + j / 14) % 1
                    r0 = rand(j, int(t * 3 + j / 14))
                    x, y = (m @ np.array([690 + 70 * u * (r0 - .2), 300 - 50 * u * r0 + 90 * u * u, 1]))
                    cv2.line(img, (int(x), int(y)), (int(x + 14 * (r0 - .2)), int(y + 16 * u - 4)), (60, 190, 255), 2, cv2.LINE_AA)
        if fire:
            for j in range(3):
                u = (t * 2.2 + j / 3) % 1
                p = s.tracers[j % 2]
                draw(img, p, mul(cam.matrix(.7), local(p.x, p.y, dx=(-500 if j % 2 else 700) * u, dy=(130 if j % 2 else 60) * u)), .9 * on("tracer"))
        for i, p in enumerate(s.front if horde > 0 and base is None else ()):
            sgn = 1 if i == 0 else -1
            draw(img, p, mul(cam.matrix(.42), local((0, 1344)[i], 800, 1.05 + .01 * math.sin(t * 3 + i), None, sgn * (.012 * math.sin(t * 2.7 + i) + .02 * rush), sgn * 14 * rush, 8 + 4 * math.sin(t * 5 + i * 2))), gain=d * .92)
        if base is not None:
            return img
        s.snow.draw(img, t, .8, cam=cam)
        s.embers.draw(img, t, .4 + .6 * on("all"), True, .05, cam=cam)
        return img
