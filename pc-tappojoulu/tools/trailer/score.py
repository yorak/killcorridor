#!/usr/bin/env python3
"""Synthesizes the trailer's music and mixes it with the game's own sounds: score.py FILMDIR SOUNDDIR OUT.wav [CUTS.json]

The songs are Jingle Bells (1857), in minor on a music box, and the ostinato of Carol of the Bells
(Leontovych, 1916). The narrator's lines are in voice/, see voice.py.
"""
import json, pathlib, sys, wave
import numpy as np
from scipy.signal import butter, fftconvolve, resample_poly, sosfilt
from plan import *

SR = 48000
HERE = pathlib.Path(__file__).resolve().parent
FILM, SOUND, OUT = map(pathlib.Path, sys.argv[1:4])
rng = np.random.default_rng(1224)
N = int((END + 2) * SR)
hz = lambda m: 440 * 2 ** ((m - 69) / 12)
T = lambda d: np.arange(int(d * SR)) / SR


def bus():
    return np.zeros((N, 2), np.float32)


def put(b, x, at, gain=1.0, pan=0.0):
    x = np.asarray(x, np.float32)
    if x.ndim == 1:
        x = np.stack([x * min(1, 1 - pan), x * min(1, 1 + pan)], 1)
    i = int(at * SR)
    if i < 0:
        x, i = x[-i:], 0
    n = min(len(x), N - i)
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


def wav(name):
    with wave.open(str(SOUND / f"{name}.wav")) as w:
        a = np.frombuffer(w.readframes(w.getnframes()), np.int16).astype(np.float32) / 32768
        a = a.reshape(-1, w.getnchannels())
        k = w.getframerate() / SR
    return a.repeat(2 // a.shape[1], 1) if k == 1 else speed(a.repeat(2 // a.shape[1], 1), k)


def speed(a, k):
    x = np.arange(0, len(a) - 1, k)
    return np.stack([np.interp(x, np.arange(len(a)), a[:, c]) for c in range(a.shape[1])], 1).astype(np.float32)


def say(name):
    """A line of the narrator: levelled gently, some warmth and air, nothing that bends the voice itself."""
    with wave.open(str(HERE / "voice" / f"{name}.wav")) as w:
        a = np.frombuffer(w.readframes(w.getnframes()), np.int16).astype(np.float32) / 32768
        a = resample_poly(a, SR // w.getframerate(), 1)
    a = filt(a, "high", 55)
    a = a + .45 * filt(a, "band", (75, 180)) + .2 * filt(a, "high", 4500)
    env = np.sqrt(filt(np.concatenate([a, a[:2400] * 0]) ** 2, "low", 6, 1)[1200:1200 + len(a)].clip(1e-6))
    a = a * (env / env.max() + .15) ** -.35
    return fade(a / np.sqrt(np.sort(a * a)[len(a) // 2:].mean()) * .16, .008, .06)


# --- the music ------------------------------------------------------------------------------------

def act_one(b):
    q, t = .62, PEACE + .3
    tune = [(63, 1), (63, 1), (63, 2), (63, 1), (63, 1), (63, 2), (63, 1), (67, 1), (60, 1.5), (62, .5), (63, 4),
            (65, 1), (65, 1), (65, 1.5), (65, .5), (65, 1), (63, 1), (63, 1)]
    bass = [(48, 55), (48, 55), (44, 51), (48, 55), (41, 48), (41, 48)]
    x = bus()
    for m, d in tune:
        put(x, box(m + 12), t, .22, .15)
        put(x, box(m + 24, 1.5), t + .012, .07, -.3)
        t += d * q
    for i, (a, c) in enumerate(bass):
        for j, m in enumerate((a, c, a + 12, c)):
            at = PEACE + .3 + (i * 4 + j) * q
            if at < OUTAGE + .4:
                put(x, box(m + 12), at, .08, -.2)
    # the power goes: the box runs down
    i, n = int((OUTAGE + .55) * SR), int(1.3 * SR)
    pos = np.cumsum(np.linspace(1, 0, n))
    down = np.stack([np.interp(pos, np.arange(n), x[i:i + n, c]) for c in (0, 1)], 1)
    x[i:] = 0
    x[i:i + n] = fade(down, 0, .3)
    b += reverb(x, 2.8, .5)
    put(b, pad((36, 43, 48), OUTAGE - PEACE, 500, 2), PEACE, .05)


def act_two(b):
    x = bus()
    d = ROAR - FOREST
    put(x, pad((31, 32, 43), d + .3, 260, 2), FOREST, .3)
    put(x, pad((67, 68, 74), d, 2200, 5), FOREST, .035)
    for i in range(int(d / 1.0)):  # heartbeat, faster and faster
        at = FOREST + d * (1 - (1 - i / (d / 1.0)) ** 1.25)
        put(x, taiko(1, 44), at, .55)
        put(x, taiko(.6, 40), at + .2, .5)
    for i, at in enumerate(EYES):
        put(x, box(67 + (0, 1, 6, 7, 11, 13)[i % 6], 1.4), at, .13, (-1) ** i * .6)
    put(x, riser(1.5), NAUGHTY - 2.3, .22)
    put(x, riser(2.0), ROAR - 2.0, .45)
    put(x, hit(1.4), ROAR, 1.0)
    put(x, braam(29, 2.6), ROAR, .55)
    b += reverb(x, 3.2, .45)


def act_three(b):
    x = bus()
    for i, at in enumerate((FACE + .4, FACE + 2.2, FACE + 4.1)):
        put(x, hit(.8), at, .75)
        put(x, braam(31 + (0, 1, 3)[i], 2.2), at, .33)
    for i in range(int((SHOUT - FACE) / .4)):
        put(x, click(1900 if i % 2 else 2600), FACE + .4 * i, .1, .3 - .6 * (i % 2))
    for at, f in ((FACE + 4.75, 900), (FACE + 4.9, 600)):  # clack-clack
        put(x, click(f, .09), at, .9)
        put(x, snare(.7), at, .4)
    put(x, riser(SHOUT - FACE - 5.0), FACE + 5.0, .3)
    put(x, riser(DROP - SHOUT - .45), SHOUT, .55)
    b += reverb(x, 2.4, .4)


def carol(b, start, bars, level):
    """level(bar) -> 0 only the bells ... 4 everything"""
    strings, brass, voices, drums, bells = bus(), bus(), bus(), bus(), bus()
    low = (43, 41, 39, 38)
    chords = ((55, 58, 62), (53, 57, 62), (51, 55, 58), (50, 54, 57))
    for i in range(bars):
        L, t = level(i), start + i * BAR
        for m, beat, d in ((70, 0, .4), (69, 1, .2), (70, 1.5, .2), (67, 2, .4)):
            at = t + beat * .4
            put(bells, bell(m + 12, 1.6), at, .1 if L < 1 else .06, .3)
            if L >= 1:
                put(strings, stacc(m, d, 1 + .3 * L), at, .2, .25)
                put(strings, stacc(m - 12, d, 1 + .2 * L), at, .2, -.25)
            if L >= 3:
                put(strings, stacc(m + 12, d, 2), at, .13, .1)
        c = i % 4
        if L >= 1:
            for h in range(6):
                put(strings, stacc(low[c] - 12, .2, .5), t + h * .2, .34 if h % 2 == 0 else .2)
        if L >= 2:
            put(voices, choir([m + 12 for m in chords[c]] + [chords[c][0]], BAR + .1), t, .22)
            put(brass, pad([low[c], low[c] + 7, low[c] + 12], BAR, 900 + 500 * L, .04), t, .16)
        if L >= 3 and i % 4 == 0:
            for j, m in enumerate((67, 65, 63, 62)):  # the horns come down the scale
                put(brass, pad((m, m - 12), BAR + .05, 3000, .03), t + j * BAR, .2)
        if L >= 1:
            for beat, v in ((0, 1), (1, .5), (1.5, .6), (2, .8)):
                put(drums, taiko(v), t + beat * .4, .6)
        if L >= 2:
            put(drums, snare(.8), t + .4, .3)
            put(drums, snare(1), t + .8, .4)
        if L >= 3:
            for h in range(12):
                put(drums, taiko(.35 + .3 * (h % 3 == 0), 95), t + h * .1, .28, (-1) ** h * .5)
        if L >= 4 or i == bars - 1:
            for h in range(12):
                put(drums, snare(.25 + .06 * h), t + h * .1, .35)
    b += reverb(strings, 1.8, .35) + reverb(brass, 2.2, .4) + reverb(voices, 3, .6) + reverb(drums, 1.6, .3, 3500) + reverb(bells, 3, .5)


def limit(x, top):
    """Turns loud moments down smoothly, looking 5 ms ahead."""
    from scipy.ndimage import minimum_filter1d, uniform_filter1d
    g = np.minimum(1, top / np.maximum(np.abs(x).max(1), 1e-6))
    g = uniform_filter1d(minimum_filter1d(g, 481), 481)
    slow = uniform_filter1d(minimum_filter1d(g, 4801), 4801)
    return x * np.minimum(g, .5 * g + .5 * slow)[:, None]


def main():
    music, fx, voice = bus(), bus(), bus()
    put(fx, fade(np.sin(6.283 * 60 * T(3)) * .02, .3, .3), 0)
    put(fx, bell(79, 2.5), .25, .12)
    put(fx, reverb(fade(np.stack([whoosh(1.6)] * 1)[0]), 2, .5), STUDIO, .25)
    put(fx, bell(67, 3), STUDIO + .7, .14)
    act_one(music)
    act_two(music)
    act_three(music)
    carol(music, DROP, 20, lambda i: 1 if i < 2 else 2 if i < 8 else 3 if i < 14 else 3)
    carol(music, HUSH, 4, lambda i: 0)
    put(music, pad((31, 43, 50), 4 * BAR, 500, 1.0), HUSH, .2)
    carol(music, BATTLE + BAR, 6, lambda i: 4)
    x = bus()
    for at, g in ((DROP, 1.2), (CARDS, 1), (RULES, 1), (HUSH, .8), (BATTLE + BAR, 1.3), (BATTLE + 4 * BAR, 1), (WHITE, 1.5), (TITLE, 1.4), (CARD, .9)):
        put(x, hit(1.3), at, .9 * g)
    for i in range(3):
        put(x, hit(1), BATTLE + i * .4, 1.0)
    for i in range(6):
        put(x, whoosh(.45), CARDS + i * BAR - .28, .8)
        put(x, click(700, .08), CARDS + i * BAR + .02, .8)
        put(x, hit(.7), CARDS + i * BAR, .5)
    put(x, braam(31, 4), DROP, .5)
    put(x, braam(31, 3), RULES + 4 * BAR, .5)
    put(x, riser(3.2), HUSH + 4 * BAR - 3.2, .6)
    put(x, riser(2.4), WHITE - 2.4, .5)
    put(x, braam(31, 4.5), TITLE, .8)
    put(x, braam(26, 4.5), TITLE + .02, .5)
    for i in range(3):
        put(x, hit(.7), QUOTES + i * 1.4, .7)
    for d in (.9, 1.4, 1.9, 2.6):
        put(x, taiko(1), CARD + d, .6)
    put(x, choir((55, 62, 67, 70), 6), CARD, .08)
    put(x, bell(67, 5), CARD + .1, .12)
    music += reverb(x, 2.6, .35)
    # after the end: the music box again, and then...
    y = bus()
    for i, m in enumerate((75, 75, 75, 75, 75)):
        put(y, box(m), STING + .3 + (0, .62, 1.24, 2.1, 2.72)[i], .3)
    music += reverb(y, 2.8, .5)
    roar, boom, thud = wav("e_roar"), wav("e_boom"), wav("e_thud")
    for at, k, g in ((ROAR, .62, 1.5), (RULES + 4 * BAR, .8, .7), (SCARE, .8, 2.0)):
        put(fx, speed(roar, k), at, g)
    put(fx, hit(1.6), SCARE, 1.2)
    put(fx, speed(boom, .45), WHITE - .05, 1.2)
    ho = wav("e_ho")
    put(fx, speed(ho, .7), SHOUT, 1.6)
    for i in range(3):
        put(fx, speed(thud, .8), BATTLE + i * .4, 1.2)
    put(fx, speed(wav("e_night"), .6), OUTAGE + .5, .8)
    put(fx, wav("e_splat"), LAST + 1.9, .9)
    saw = wav("e_saw")
    for at in (CARDS + BAR, BATTLE + 1.5, BATTLE + 3.2):
        put(fx, saw, at, .7)
    if len(sys.argv) > 4:  # what the game itself sounds like in its shots, and under the painted battle
        for name, at, n, frm, g in json.load(open(sys.argv[4])):
            a = np.fromfile(FILM / f"{name}.pcm", np.int16).astype(np.float32).reshape(-1, 2) / 32768
            put(fx, fade(a[int(frm * SR):int((frm + n) * SR)], .01, .05), at, g)
    for at, name, g in VOICE:
        put(voice, say(name), at, g)
    dry = voice
    voice = reverb(dry, 1.6, .13, 6500)
    big = dry.copy()
    big[:int((NAUGHTY - .6) * SR)] = 0
    big[int((ROAR - .1) * SR):] = 0
    voice += reverb(big, 3.0, .5, 4000) - big  # this one is spoken from a mountain
    slam = bus()
    put(slam, hit(1.6), NAUGHTY - .04, 1.2)
    put(slam, braam(31, 2.8), NAUGHTY + .95, .9)  # after the word, not over it
    put(slam, choir((43, 55, 58, 61), 2.6, .02), NAUGHTY + .95, .3)

    def level(x, win=.05):
        n = int(win * SR)
        return np.convolve(np.abs(x).max(1), np.ones(n) / n, "same")[:, None]
    music *= 1 - .6 * np.clip(level(voice, .2) * 4, 0, 1)
    music *= 1 - .3 * np.clip(level(fx) * 2.5, 0, 1)
    fx *= 1 - .5 * np.clip(level(voice, .2) * 4, 0, 1)
    slam *= 1 - .55 * np.clip(level(voice, .1) * 4, 0, 1)
    for at, n in ((TITLE + .75, 1.0),):  # the name must be heard
        i, j = int(at * SR), int((at + n) * SR)
        music[i:j] *= (1 - .6 * np.sin(np.linspace(0, np.pi, j - i)) ** .5)[:, None]
    i, j = int((NAUGHTY - .8) * SR), int(NAUGHTY * SR)
    music[i:j] *= np.linspace(1, .12, j - i)[:, None]  # all that is left before the word is his voice
    mix = music * .8 + fx * .6 + voice + reverb(slam, 2.8, .4) * .7
    at, db = zip((0, -3), (PEACE, -8), (OUTAGE, -8), (FOREST, -7), (EVERYONE, -5), (NAUGHTY - .7, -5), (NAUGHTY - .06, -5), (NAUGHTY, 1), (NAUGHTY + 1.6, -2), (ROAR - .3, -5), (ROAR, 0), (FACE, -4), (DROP - .1, -3), (DROP, 0), (HUSH, 0), (HUSH + .8, -5), (BATTLE - .1, -3), (BATTLE, 0),
                 (CARD, 0), (STING - .3, -2), (STING, -8), (SCARE - .02, -8), (SCARE, 1))
    mix *= 10 ** (np.interp(np.arange(N) / SR, at, db) / 20)[:, None]  # quiet, so that loud is loud
    for a, z in ((DROP - .42, DROP), (WHITE + .55, TITLE)):  # silence just before it lands
        mix[int(a * SR):int(z * SR)] *= np.linspace(.25, 0, int(z * SR) - int(a * SR))[:, None] ** 2
    mix = limit(filt(mix * 1.1, "low", 17000), .62)
    mix[int(END * SR) - 4800:int(END * SR)] *= np.linspace(1, 0, 4800)[:, None]
    with wave.open(str(OUT), "wb") as w:
        w.setnchannels(2), w.setsampwidth(2), w.setframerate(SR)
        w.writeframes((mix[:int(END * SR)] * 32767).astype(np.int16).tobytes())


main()
