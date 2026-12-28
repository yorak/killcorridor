#!/usr/bin/env python3
"""The sound of the C64 trailer: score.py FILMDIR CUTS.json OUT.wav

A synthetic orchestra plays for the paintings. Everything else is the game's own SID chip, recorded
from the emulator; the narrator's lines are in voice/, made as in pc-tappojoulu/tools/trailer/voice.py.
"""
import json, pathlib, sys, wave
import numpy as np

HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[1] / "pc-tappojoulu/tools/trailer"))
from instruments import *
from timeline import *

FILM, CUES, OUT = map(pathlib.Path, sys.argv[1:4])
N = int((END + 2) * SR)
bus = lambda: np.zeros((N, 2), np.float32)
PAL = 985248 / 19656  # frames a second


def song(sec):
    """The title song from its first note."""
    with wave.open(str(FILM / "song_title" / "s.wav")) as w:
        a = np.frombuffer(w.readframes(1 << 30), np.int16).astype(np.float32) / 32768
    i = int(np.argmax(np.abs(a) > .02))
    return filt(a[i:i + int(sec * SR)], "high", 30) * 5


def tape(name, frm, sec, fast=1.0):
    """What the machine played from that frame on. The recording ends with the film."""
    log = json.loads((FILM / name / "log.json").read_text())
    with wave.open(str(FILM / name / "s.wav")) as w:
        a = np.frombuffer(w.readframes(1 << 30), np.int16).astype(np.float32) / 32768
    if frm is None:
        frm = int(next(iter(log["log"])))
    at = len(a) / SR - (log["c1"] - log["c0"]) / 985248 + (frm - 12.5) / PAL  # the last quarter of a second stays in VICE's buffer
    a = a[int(at * SR):int((at + sec * fast) * SR)]
    a = filt(a - a.mean(), "high", 30)
    return a * 5


def beep(m, d=.12, duty=.5):
    t = T(d)
    return fade(np.where(hz(m) * t % 1 < duty, 1, -1) * np.exp(-5 * t / d * .4) * .5, .001, .01)


def longnote(d):
    """A held G of the pulse wave that is driven harder and harder until it gives up."""
    t = T(d)
    k = t / d
    sag = np.where(k > .8, ((k - .8) / .2) ** 2 * -14, 0)  # semitones: the power goes
    wob = .02 * np.sin(6.283 * 5.5 * t) * np.clip(t, 0, 1) + .5 * k ** 4 * np.sin(6.283 * 11 * t)
    out = []
    for side in (-1, 1):
        x = 0
        for m, g in ((31, .45), (43, 1), (55, .7), (62, .5 * k)):
            ph = np.cumsum(hz(m + sag + wob + side * .05 * k)) / SR
            x = x + g * (np.where(ph % 1 < .5 + .35 * np.sin(6.283 * .4 * t + side * .3), 1, -1) + .0)
        x = filt(x * .3, "low", 420)  # round and soft, so that there is something to break
        x = np.tanh(x * (1.2 + 60 * k ** 3)) * (1 - .55 * k) + .5 * k ** 1.5 * np.sin(x * (2 + 40 * k ** 2))  # driven, then folded over
        step = 1 + 22 * np.clip((k - .35) / .65, 0, 1) ** 2  # and fewer and fewer samples of it
        i = np.cumsum(1 / step).astype(int)
        x = x[np.unique(i, return_index=True)[1][i - i[0]]]
        out.append(filt(x, "band", (45, 9000)))
    env = np.minimum(1, t / .01) * (1.1 - .1 * k) * np.clip((1 - k) / .1, 0, 1) ** 1.5
    return np.stack(out, 1) * env[:, None] * .5


def key():
    t = T(.05)
    return fade(filt(rng.standard_normal(len(t)), "band", (900, 5200)) * np.exp(-130 * t) + .6 * np.sin(6.283 * 210 * t) * np.exp(-90 * t), .0005)


def drive(d):
    """A 1541: the motor, and the head knocking its way along."""
    t = T(d)
    x = .05 * filt(rng.standard_normal(len(t)), "band", (90, 420)) + .04 * np.sin(6.283 * 100 * t)
    knock = filt(rng.standard_normal(int(.018 * SR)), "band", (200, 1900)) * np.exp(-220 * T(.018))
    at = .1
    while at < d - .1:
        for i in range(int(rng.integers(3, 12))):
            j = int((at + i * .021) * SR)
            if j + len(knock) < len(x):
                x[j:j + len(knock)] += knock * .7
        at += rng.uniform(.28, .5)
    return fade(x, .1, .1)


def swell(at, d, i, x):
    """An orchestra that takes a tree very seriously."""
    root = (36, 41, 43, 36)[i]  # as the song goes
    chord = [root + k for k in (12, 19, 24, 28 if i == 2 else 27, 31)]
    put(x, hit(1.1), at, .8)
    put(x, braam(root - 7, d + .1), at, .3)
    put(x, fade(pad(chord, d, 3400, .04), .01, .01), at, .5)
    put(x, fade(choir([c + 12 for c in chord[:4]], d, .05), .01, .01), at, .5)
    put(x, bell(chord[-1] + 24, 1.6), at, .12)
    for k in range(int(d / .15)):
        put(x, taiko(.4 + .5 * (k % 4 == 0)), at + k * .15, .3)


def main():
    orch, chip, fx, voice = bus(), bus(), bus(), bus()
    put(fx, fade(np.sin(6.283 * 60 * T(3)) * .02, .3, .3), 0)
    put(fx, beep(84, .5), .15, .12)
    # act one: the machines
    x = bus()
    put(x, pad((26, 33, 38), STUCK - SERVER + .5, 330, 1.5), SERVER, .5)
    put(x, pad((57, 58), STUCK - SERVER, 1500, 4), SERVER, .05)
    for k in range(5):
        put(x, taiko(1, 44), SERVER + 1.0 + k * 1.15, .5)
    r = np.random.default_rng(6)
    for k in range(60):  # machines that think
        put(x, click(r.choice((1900, 2500, 3100, 4000)), .03), SERVER + r.uniform(.2, 6.1), .05, r.uniform(-.8, .8))
    put(x, hit(1), STICK, .6)
    for k, p in enumerate(PRICES):
        put(x, click(900, .08), STICK + p, .7)
        put(x, bell(84 + k, 1), STICK + p, .13)
    put(x, riser(1.3), STICK + TOOK[0], .3)
    put(x, hit(1), STICK + TOOK[1] - .5, .5)  # it grips
    put(x, whoosh(.5), STICK + TOOK[1] - .1, 1.3)
    put(x, hit(1.2), STICK + SOLD, .9)
    put(x, riser(2.6), GOOD - 2.7, .35)
    orch += reverb(x, 2.6, .4)
    x = bus()
    put(x, hit(1.6), GOOD, 1.3)
    put(x, braam(29, 1.6), GOOD + .5, .6)
    orch += reverb(x, 2.0, .3)
    orch[int((GOOD - .3) * SR):int(GOOD * SR)] *= .05
    orch[int((BOOT - .02) * SR):int((PAIRS - .02) * SR)] *= np.exp(-np.arange(int((PAIRS - .02) * SR) - int((BOOT - .02) * SR)) / SR * 5)[:, None]
    # act two: the machine
    for k in range(11):
        put(fx, key(), BOOT + .5 + k / 12 + r.uniform(-.015, .015), .5)
    put(fx, key(), LOADING, .7)
    put(fx, drive(1.7), LOADING + .1, 1.0)
    for k in range(4):
        put(fx, key(), LOADING + 1.9 + k / 14, .5)
    for k in (1, 3):  # crossed out
        put(fx, beep(45, .1), TALK + WORDS[k] - .16, .3)
        put(fx, beep(76, .1), TALK + WORDS[k], .16)
    put(chip, fade(song(NIGHT - TITLE), .002, .01), TITLE, 1)  # it never stops
    x = bus()
    for i in range(3):
        at = PAIRS + i * (PAINT + PIXEL)
        swell(at, PAINT, i, x)
        for k, (m, d) in enumerate((((60, .1), (60, .1)), ((48, .14), (45, .2)), ((67, .1), (72, .2)))[i]):
            put(fx, beep(m, d, .25), at + PAINT + .06 + k * .17, .5)
        put(fx, beep(76, .06), at + PAINT + .55, .3)
    swell(CAST, GRID - CAST, 3, x)
    put(x, hit(1.2), CAST, .35)
    for k in range(10):
        put(fx, beep(60 + 2 * k, .035, .25), GRID + k * .045, .25)
    put(fx, beep(72, .1), GRID + .22, .35)
    put(fx, beep(76, .2), GRID + .77, .35)
    put(fx, beep(45, .1, .25), FILLS, .3)
    for k in range(6):  # sharper and sharper
        put(fx, beep(50 + 5 * k, .08, .25), FILLS + 1.0 + k * .3, .3)
        put(x, fade(pad((36 + 12 * (k > 2), 43, 51, 55 + (0, 0, 5, 5, 8, 8)[k]), .32, 500 + 700 * k, .02), .01, .02), FILLS + 1.0 + k * .3, .12 + .07 * k)
    d = NIGHT - 1.7 - FILLS - 2.8
    put(x, fade(choir((48, 55, 60, 63), d, .02), .01, .01), FILLS + 2.8, .5)
    put(x, braam(31, d), FILLS + 2.8, .5)
    wet = reverb(x, 1.4, .3)
    for a, z in [(PAIRS + (2 * i + 1) * JINGLE, PAIRS + (2 * i + 2) * JINGLE) for i in range(3)] + [(GRID, FILLS + 1.0), (NIGHT - 1.7, NIGHT)]:
        i, j = int(a * SR), int(z * SR)  # the orchestra steps back, the chip goes on
        wet[i:j] *= np.maximum(0, 1 - np.arange(j - i) / SR / .22)[:, None] ** 2
        wet[j:j + 480] *= np.linspace(0, 1, 480)[:, None]
    g = np.interp(np.arange(N) / SR, *zip(*[(0, 1), (TALK, 1), (TALK + .1, .32), (PAIRS - .4, .32)] + [p for i in range(3) for p in ((PAIRS + 2 * i * JINGLE + .15, .5), (PAIRS + (2 * i + 1) * JINGLE - .1, .5), (PAIRS + (2 * i + 1) * JINGLE + .1, .8), (PAIRS + (2 * i + 2) * JINGLE - .1, .8))]
                                             + [(CAST + .1, .3), (GRID, .3), (GRID + .1, .8), (FILLS + 1, .7), (FILLS + 2.8, .5), (NIGHT - 1.7, .5), (NIGHT - 1.6, .9), (NIGHT - .05, .9), (NIGHT, 1)]))
    chip *= g[:, None]
    orch += wet
    put(fx, beep(45, .16, .25), NIGHT - 1.68, .5)
    put(fx, beep(40, .4, .25), NIGHT - 1.3, .5)
    # act three: the game's own night song, its shots and explosions
    put(chip, fade(tape("song_night", None, LAST - NIGHT), .002, .004), NIGHT, 1.15)
    for name, frm, fast, at, d in json.loads(CUES.read_text()):
        if fast == 1:
            put(fx, fade(tape(name, frm, d), .004, .01), at, .8)
    x = bus()
    for b in (4, 20, 26, 28):
        put(x, hit(.9), bar(b), .55)
    put(x, hit(1.4), LAST, .7)
    put(x, hit(1), bar(24), .8)
    put(chip, longnote(VELVET - LAST - .45), LAST, 1.0)
    # act four: velvet
    put(x, pad((50, 57, 62, 66), CARD - VELVET, 900, 1.0), VELVET, .14)
    put(x, choir((62, 66, 69), CARD - VELVET, 1.0), VELVET, .09)
    for k, m in enumerate((76, 76, 76, 0, 76, 76, 76, 0, 76, 79, 72, 74, 76)):
        if m:
            put(x, box(m - 2 + 12), VELVET + .5 + k * .52, .1, .2)
    put(x, hit(1), EDITION, .6)
    put(x, hit(1.3), EDITION + 3.45, 1.1)
    put(x, bell(90, 1.4), EDITION + 3.5, .2)
    put(x, hit(1.3), CARD, 1.0)
    orch += reverb(x, 2.4, .4)
    orch[int(STING * SR):] = 0
    put(chip, fade(song(STING - CARD), .002, .25), CARD, .85)
    for k in range(len(ASK)):
        put(fx, key(), STING + .5 + k / TYPING + r.uniform(-.015, .015), .5)
    put(fx, key(), STING + 2.45, .7)
    put(fx, drive(.4), STING + 2.5, .8)
    put(fx, beep(38, .5), STING + 2.9, .5)
    for at, name, g in VOICE:
        put(voice, say(HERE / "voice" / f"{name}.wav"), at, g)
    voice = reverb(voice, 1.5, .13, 6500)

    def level(x, win):
        n = int(win * SR)
        return np.clip(np.convolve(np.abs(x).max(1), np.ones(n) / n, "same")[:, None] * 4, 0, 1)
    duck = level(voice, .2)
    mix = orch * (1 - .55 * duck) * .6 + chip * (1 - .6 * duck) * 1.0 + fx * (1 - .5 * duck) * .8 + voice * 1.1
    for a, z in ((GOOD - .25, GOOD), (VELVET - .5, VELVET)):  # silence before it lands
        i, j = int(a * SR), int(z * SR)
        mix[i:j] *= np.linspace(.2, 0, j - i)[:, None] ** 2
    at, db = zip((0, -4), (SERVER, -5), (GOOD - .1, -4), (GOOD, 0), (BOOT, -3), (TITLE, 0), (NIGHT, 0), (bar(28), 1.5), (VELVET - .1, 1.5), (VELVET, -4), (EDITION + 3.4, -3), (EDITION + 3.45, 0), (CARD, 0), (STING, -3))
    mix *= 10 ** (np.interp(np.arange(N) / SR, at, db) / 20)[:, None]
    mix = limit(filt(mix * 1.15, "low", 17000), .62)
    with wave.open(str(OUT), "wb") as w:
        w.setnchannels(2), w.setsampwidth(2), w.setframerate(SR)
        w.writeframes((mix[:int(END * SR)] * 32767).astype(np.int16).tobytes())


if __name__ == "__main__":
    main()
