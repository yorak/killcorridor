import numpy as np, wave, sys
w = wave.open(sys.argv[1]); sr = w.getframerate(); ch = w.getnchannels()
a = np.frombuffer(w.readframes(w.getnframes()), dtype='<i2').astype(float)
if ch == 2: a = a[::2]
print('sr', sr, 'secs', round(len(a)/sr, 2), 'rms', int(np.sqrt((a**2).mean())), 'peak', int(abs(a).max()))
N = 4096
names = ['C','C#','D','Eb','E','F','F#','G','Ab','A','Bb','B']
def nn(f):
    n = round(12*np.log2(f/16.3516)); return names[n%12]+str(n//12)
t0, t1, dt = float(sys.argv[2]), float(sys.argv[3]), float(sys.argv[4])
lo, hi = (float(sys.argv[5]), float(sys.argv[6])) if len(sys.argv) > 6 else (60, 2000)
for t in np.arange(t0, t1, dt):
    s = a[int(t*sr):int(t*sr)+N]
    if len(s) < N: break
    sp = np.abs(np.fft.rfft(s*np.hanning(N)))
    fr = np.fft.rfftfreq(N, 1/sr)
    m = (fr > lo) & (fr < hi)
    idx = np.argsort(sp[m])[::-1][:3]
    print('%.2f' % t, ' '.join('%-4s(%d)' % (nn(fr[m][i]), sp[m][i]/1e5) for i in idx), ' rms %d' % np.sqrt((s**2).mean()))
