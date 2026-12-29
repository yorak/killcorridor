"""Rekisteritallenne (tune.py ... dump) -> WAV reSIDfp:llä, sekunneissa eikä soiton tahdissa. Tulostaa äänten tason.
käyttö: render.py <dump> <ulos.wav> [6581|8580] [ääni 0-2 yksin] [fast]     vaatii: pip install pyresidfp numpy"""
import sys, wave
from datetime import timedelta
import numpy as np
from pyresidfp import SoundInterfaceDevice as Sid, WritableRegister as W
from pyresidfp._pyresidfp import ChipModel, SamplingMethod
CLK, SR = 985248, 44100


def load(path):
    ev, t = [], 0
    for line in open(path):
        p = line.split()
        if len(p) >= 3:
            t += int(p[0]); ev.append((t, int(p[1]), int(p[2])))
    k = max(i for i, e in enumerate(ev) if e[1] == 24 and e[2] & 15 == 15 and (i == 0 or e[0] - ev[i - 1][0] < 5000))
    return [(t - ev[k][0], r, x) for t, r, x in ev[k:]]


def render(ev, model='6581', solo=None, fast=False):
    s = Sid(ChipModel.MOS8580 if model == '8580' else ChipModel.MOS6581, SamplingMethod.DECIMATE if fast else SamplingMethod.RESAMPLE, clock_frequency=CLK, sampling_frequency=SR)
    if solo is not None:
        for v in range(3):
            if v != solo:
                s._sid.mute(v, True)
    s.write_register(W(24), 15); s.write_register(W(23), 0xa4)
    out, t = [], 0
    for when, r, x in ev:
        if when > t:
            out.append(np.array(s.clock(timedelta(seconds=(when - t) / CLK)), dtype=np.int16)); t = when
        s.write_register(W(r), x)
    a = np.concatenate(out).astype(float)
    k = SR // 10                               # tasajännite pois: liukuva keskiarvo
    m = np.convolve(a, np.ones(k) / k, 'same')
    return a - m


if __name__ == '__main__':
    a = sys.argv
    model = '8580' if '8580' in a else '6581'
    solo = next((int(x) for x in a[3:] if x in '012'), None)
    y = render(load(a[1]), model, solo, 'fast' in a)
    print(a[2], '%.1f s, rms %d, huippu %d' % (len(y) / SR, np.sqrt((y ** 2).mean()), abs(y).max()))
    w = wave.open(a[2], 'wb'); w.setparams((1, 2, SR, 0, 'NONE', '')); w.writeframes(np.clip(y, -32767, 32767).astype('<i2').tobytes()); w.close()
