"""Instruments, noises and a limiter for the trailers, made with numpy."""
import wave
import numpy as np
from scipy.signal import butter, fftconvolve, resample_poly, sosfilt

SR = 48000
rng = np.random.default_rng(1224)
hz = lambda m: 440 * 2 ** ((m - 69) / 12)
T = lambda d: np.arange(int(d * SR)) / SR


def put(b, x, at, gain=1.0, pan=0.0):
    x = np.asarray(x, np.float32)
    if x.ndim == 1:
        x = np.stack([x * min(1, 1 - pan), x * min(1, 1 + pan)], 1)
    i = int(at * SR)
    if i < 0:
        x, i = x[-i:], 0
    n = min(len(x), len(b) - i)
    if n > 0:
        b[i:i + n] += x[:n] * gain


def filt(x, kind, f, order=2):
    return sosfilt(butter(order, f, kind, fs=SR, output="sos"), x, axis=0).astype(np.float32)


def fade(x, a=.005, b=.02):
    x = np.array(x, np.float32)
    n, m = min(len(x), int(a * SR)), min(len(x), int(b * SR))
    sh = (-1,) + (1,) * (x.ndim - 1)
    if n:
        x[:n] *= np.linspace(0, 1, n, dtype=np.float32).reshape(sh)
    if m:
        x[-m:] *= np.linspace(1, 0, m, dtype=np.float32).reshape(sh)
    return x


def reverb(x, sec, wet, damp=5000):
    t = T(sec)
    ir = rng.standard_normal((len(t), 2)) * np.exp(-6.9 * t / sec)[:, None]
    ir = filt(filt(ir, "low", damp), "high", 160)
    ir /= np.sqrt((ir ** 2).sum(0))
    return x + wet * np.stack([fftconvolve(x[:, c], ir[:, c])[:len(x)] for c in (0, 1)], 1).astype(np.float32)


def saws(f, d, n=7, spread=.012):
    t, x = T(d), 0
    for i in range(n):
        x = x + (((f * (1 + spread * (i / (n - 1) - .5) * 2)) * t + rng.random()) % 1 * 2 - 1)
    return x / n ** .5


# --- instruments ----------------------------------------------------------------------------------

def box(m, d=2.6):
    t, f = T(d), hz(m)
    x = np.sin(6.283 * f * t) * np.exp(-2.2 * t) + .35 * np.sin(6.283 * 3.01 * f * t) * np.exp(-6 * t) + .16 * np.sin(6.283 * 6.2 * f * t) * np.exp(-14 * t)
    return fade(x + .05 * rng.standard_normal(len(t)) * np.exp(-90 * t), .001)


def bell(m, d=3):
    t, f = T(d), hz(m)
    return fade(sum(a * np.sin(6.283 * f * r * t) * np.exp(-k * t) for r, a, k in ((.5, .4, 1), (1, 1, 1.6), (1.2, .5, 2.2), (2, .6, 3), (2.76, .35, 5), (5.4, .15, 9))), .001)


def stacc(m, d, bright=1.0):
    x = saws(hz(m), d, 5, .006) * np.exp(-5.5 * T(d) / max(d, .2) * .4)
    return fade(filt(x, "low", min(16000, 2600 * bright + hz(m) * 2)), .006, .03)


def pad(ms, d, cut=1400, a=.25):
    return fade(filt(sum(saws(hz(m), d, 7, .008) for m in ms), "low", cut), a, .3) / len(ms) ** .5


def choir(ms, d, a=.15):
    x = np.zeros(int(d * SR))
    t = T(d)
    for m in ms:
        f = hz(m) * (1 + .006 * np.sin(6.283 * 5.3 * t + rng.random() * 6))
        for c in (-.004, .003, .0):
            x += (np.cumsum(f * (1 + c)) / SR + rng.random()) % 1 * 2 - 1
    y = sum(g * filt(x, "band", (f * .88, f * 1.12)) for f, g in ((700, 1), (1150, .7), (2700, .25)))
    return fade(y, a, .25) / len(ms) ** .5


def braam(m=31, d=3.2):
    t = T(d)
    x = sum(g * saws(hz(m + k), d, 7, .01) for k, g in ((0, 1), (12, .9), (19, .5), (24, .4)))
    out, n = np.zeros(len(t), np.float32), 0
    lo, hi = filt(x, "low", 380), filt(x, "low", 2600)
    e = np.minimum(1, t / .05) * np.exp(-1.3 * t)
    out = lo * (1 - e) + hi * e
    out = np.tanh(out * 1.5) * np.minimum(1, t / .03) * np.exp(-.9 * t) + .8 * np.sin(6.283 * hz(m - 12) * t) * np.exp(-1.1 * t)
    return fade(out, .004, .4)


def hit(big=1.0):
    t = T(2.4)
    x = np.sin(6.283 * np.cumsum(34 + 90 * np.exp(-14 * t)) / SR) * np.exp(-2.2 * t)
    x += filt(rng.standard_normal(len(t)), "low", 900) * np.exp(-14 * t) * 2.2
    x += filt(rng.standard_normal(len(t)), "high", 2500) * np.exp(-40 * t) * .35
    return fade(np.tanh(x * 1.6 * big), .001, .3)


def taiko(v=1.0, f0=62):
    t = T(.9)
    return fade(np.tanh((np.sin(6.283 * np.cumsum(f0 + 70 * np.exp(-26 * t)) / SR) * np.exp(-6 * t) + .7 * filt(rng.standard_normal(len(t)), "band", (150, 1400)) * np.exp(-32 * t)) * 1.8) * v, .001)


def snare(v=1.0):
    t = T(.35)
    return fade((filt(rng.standard_normal(len(t)), "band", (700, 7000)) * np.exp(-16 * t) + .6 * np.sin(6.283 * 190 * t) * np.exp(-22 * t)) * v, .001)


def riser(d):
    t = T(d)
    k = t / d
    x = rng.standard_normal(len(t)).astype(np.float32)
    x = sum(filt(x, "band", (f, f * 1.8)) * np.exp(-((k - c) / .22) ** 2) for f, c in ((250, .1), (500, .35), (1100, .6), (2400, .8), (5200, 1)))
    tone = np.sin(6.283 * np.cumsum(110 * 2 ** (k * 2.5)) / SR) * .25
    return fade((x + tone) * k ** 2.2, .01, .004)


def whoosh(d=.6):
    t = T(d)
    k = t / d
    x = filt(rng.standard_normal(len(t)), "band", (400, 5000)) * np.exp(-((k - .62) / .2) ** 2)
    return np.stack([x * (1 - k), x * k], 1)


def click(f=2400, d=.05):
    t = T(d)
    return fade(np.sin(6.283 * f * t) * np.exp(-90 * t) + .5 * rng.standard_normal(len(t)) * np.exp(-160 * t), .0005)


def speed(a, k):
    x = np.arange(0, len(a) - 1, k)
    return np.stack([np.interp(x, np.arange(len(a)), a[:, c]) for c in range(a.shape[1])], 1).astype(np.float32)


def say(path):
    """A line of the narrator: levelled gently, some warmth and air, nothing that bends the voice itself."""
    with wave.open(str(path)) as w:
        a = np.frombuffer(w.readframes(w.getnframes()), np.int16).astype(np.float32) / 32768
        a = resample_poly(a, SR // w.getframerate(), 1)
    a = filt(a, "high", 55)
    a = a + .45 * filt(a, "band", (75, 180)) + .2 * filt(a, "high", 4500)
    env = np.sqrt(filt(np.concatenate([a, a[:2400] * 0]) ** 2, "low", 6, 1)[1200:1200 + len(a)].clip(1e-6))
    a = a * (env / env.max() + .15) ** -.35
    return fade(a / np.sqrt(np.sort(a * a)[len(a) // 2:].mean()) * .16, .008, .06)


def limit(x, top):
    """Turns loud moments down smoothly, looking 5 ms ahead."""
    from scipy.ndimage import minimum_filter1d, uniform_filter1d
    g = np.minimum(1, top / np.maximum(np.abs(x).max(1), 1e-6))
    g = uniform_filter1d(minimum_filter1d(g, 481), 481)
    slow = uniform_filter1d(minimum_filter1d(g, 4801), 4801)
    return x * np.minimum(g, .5 * g + .5 * slow)[:, None]
