package main

import (
	"encoding/binary"
	"math"
	"sync"
)

// A small three-voice SID-like synthesizer. The music player is a port of ../c64-tappojoulu/music.s
// and plays the same data. Sound effects get voices of their own here, so they never cut the music.

const sampleRate = 48000

type instrument struct {
	ad, sr, pw, pwm byte
	wt              [][2]byte
}

type song struct {
	speed, next int
	order       [3][]byte
}

const (
	songTitle = iota
	songDay
	songNight
	songDawn
	songDeath
)

var (
	attackMs = [16]float64{2, 8, 16, 24, 38, 56, 68, 80, 100, 250, 500, 800, 1000, 3000, 5000, 8000}
)

type voice struct {
	on             bool
	order, pat     []byte
	opos, ppos     int
	dur, length    int
	ins, note      int
	trans          int
	wt             int // -1 = stopped
	ctrl           byte
	freq, phase    float64
	duty           float64
	env            float64
	attacking      bool
	att, dec, rel  float64
	sus            float64
	lfsr           uint32
	noise          float64
	pan            float64
	noiseCountdown float64
}

type sfxVoice struct {
	s        sfxDef
	age      float64
	phase    float64
	noise    float64
	lp       float64
	nclock   float64
	pan, vol float64
}

// sfxDef sweeps from f0 to f1 Hz. wave: 'n' noise, 'p' pulse, 's' saw, 't' triangle.
type sfxDef struct {
	wave          byte
	f0, f1        float64
	dur, vol, cut float64
	repeat        float64 // restart the envelope this often (bells, arpeggios)
}

var sfxDefs = map[string]sfxDef{
	"shot":    {'n', 9000, 1200, 0.09, 0.30, 0.55, 0},
	"spark":   {'n', 14000, 9000, 0.04, 0.10, 0.9, 0},
	"hit":     {'n', 2600, 1800, 0.06, 0.18, 0.4, 0},
	"splat":   {'n', 1900, 500, 0.22, 0.36, 0.25, 0},
	"boom":    {'n', 1500, 120, 0.9, 0.95, 0.10, 0},
	"sub":     {'t', 110, 28, 0.6, 0.8, 1, 0},
	"dig":     {'n', 5000, 1500, 0.08, 0.28, 0.35, 0},
	"place":   {'p', 130, 260, 0.09, 0.22, 0.5, 0},
	"pick":    {'t', 620, 1500, 0.20, 0.30, 1, 0.05},
	"deny":    {'p', 95, 80, 0.10, 0.16, 0.4, 0},
	"hurt":    {'s', 330, 120, 0.18, 0.30, 0.5, 0},
	"die":     {'s', 420, 45, 0.9, 0.45, 0.4, 0},
	"hot":     {'n', 12000, 4000, 0.35, 0.22, 0.6, 0},
	"rage":    {'s', 70, 320, 0.6, 0.38, 0.4, 0},
	"bells":   {'n', 15000, 14000, 2.6, 0.13, 0.9, 0.12},
	"land":    {'n', 1200, 500, 0.10, 0.25, 0.2, 0},
	"ho":      {'s', 150, 85, 1.0, 0.55, 0.22, 0.3},
	"dash":    {'n', 2200, 6000, 0.16, 0.2, 0.4, 0},
	"shove":   {'n', 1500, 300, 0.12, 0.34, 0.25, 0},
	"clang":   {'p', 1900, 1400, 0.16, 0.24, 0.8, 0},
	"wipe":    {'n', 3500, 7000, 0.35, 0.2, 0.5, 0.17},
	"swap":    {'p', 900, 1300, 0.05, 0.14, 0.6, 0},
	"night":   {'s', 82, 55, 1.4, 0.35, 0.25, 0},
	"thud":    {'n', 800, 400, 0.07, 0.20, 0.18, 0},
	"throw":   {'t', 300, 700, 0.12, 0.20, 1, 0},
	"flag":    {'p', 220, 165, 0.22, 0.22, 0.4, 0.07},
	"shotgun": {'n', 5200, 350, 0.28, 0.62, 0.35, 0},
	"flame":   {'n', 1700, 1100, 0.16, 0.24, 0.2, 0},
	"ignite":  {'n', 700, 3200, 0.45, 0.32, 0.25, 0},
	"impale":  {'s', 900, 90, 0.16, 0.42, 0.3, 0},
	"rocket":  {'n', 2500, 13000, 0.7, 0.34, 0.5, 0},
	"roar":    {'s', 95, 38, 1.5, 0.8, 0.22, 0},
	"click":   {'p', 2400, 1800, 0.03, 0.2, 0.9, 0},
	"pump":    {'n', 4200, 1500, 0.09, 0.42, 0.5, 0.045},
	"rip":     {'n', 6500, 11000, 0.22, 0.34, 0.75, 0.07},
	"tadaa":   {'p', 520, 1050, 0.55, 0.30, 0.5, 0.14},
	"frost":   {'n', 9000, 7000, 0.14, 0.14, 0.7, 0},
	"freeze":  {'t', 2600, 1700, 0.25, 0.22, 1, 0.06},
	"hook":    {'t', 1400, 300, 0.2, 0.3, 1, 0},
	"zap":     {'s', 1800, 200, 0.16, 0.3, 0.8, 0.03},
	"spin":    {'s', 60, 420, 0.4, 0.22, 0.4, 0},
	"saw":     {'s', 95, 130, 0.17, 0.3, 0.5, 0.03},
	"hammer":  {'n', 1300, 250, 0.13, 0.5, 0.3, 0},
	"blow":    {'n', 1500, 1900, 0.17, 0.2, 0.25, 0},
	"break":   {'n', 3200, 700, 0.16, 0.34, 0.3, 0},
}

type synth struct {
	choir     choir
	solo      float64 // how far the music has stepped back for the choir
	mu        sync.Mutex
	v         [3]voice
	cur       int
	speed     int
	tick      int
	frameLeft float64
	sfx       []*sfxVoice
	lastSfx   map[string]int
	now       int // samples produced
	musicVol  float64
	sfxVol    float64
	duck      float64
}

func newSynth() *synth {
	return &synth{cur: -1, musicVol: 0.5, sfxVol: 1, lastSfx: map[string]int{}}
}

// volumes sets how loud things are; the factory settings are what everything is mixed for.
func (s *synth) volumes(v settings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.musicVol = 0.5 * float64(v.Music) / float64(factory.Music)
	s.sfxVol = float64(v.Effect) / float64(factory.Effect)
}

func (s *synth) play(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cur != n {
		s.start(n)
	}
}

func (s *synth) setSpeed(n int) {
	s.mu.Lock()
	s.speed = n
	s.mu.Unlock()
}

func (s *synth) start(n int) {
	s.cur = n
	s.speed = songs[n].speed
	s.tick = 0
	for i := range s.v {
		s.v[i] = voice{on: true, order: songs[n].order[i], dur: 1, length: 4, wt: -1, lfsr: 0x7ffff8, env: s.v[i].env * 0.5,
			rel: 0.0005, pan: []float64{0, -0.18, 0.18}[i]}
	}
}

// effect plays a sound; x is its place on the screen, -1..1.
func (s *synth) effect(name string, x float64) {
	d, ok := sfxDefs[name]
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.lastSfx[name]; ok && s.now-t < sampleRate/30 {
		return
	}
	s.lastSfx[name] = s.now
	if len(s.sfx) >= 20 {
		s.sfx = s.sfx[1:]
	}
	s.sfx = append(s.sfx, &sfxVoice{s: d, pan: x * 0.6, vol: d.vol})
	if name == "boom" {
		s.sfx = append(s.sfx, &sfxVoice{s: sfxDefs["sub"], vol: sfxDefs["sub"].vol})
		s.duck = 1
	}
}

func (s *synth) nextPattern(v *voice) bool {
	for range 100 {
		if v.opos >= len(v.order) {
			break
		}
		b := v.order[v.opos]
		switch {
		case b == 0xff:
			v.on = false
			v.wt = -1
			v.ctrl &^= 1
			return false
		case b == 0xfe:
			v.opos = int(v.order[v.opos+1])
		case b >= 0xc0:
			v.trans = int(b) - 0xd0
			v.opos++
		default:
			v.pat, v.ppos = patterns[b], 0
			v.opos++
			return true
		}
	}
	v.on = false
	return false
}

func (s *synth) step(v *voice) {
	if !v.on {
		return
	}
	if v.dur--; v.dur > 0 {
		return
	}
	for {
		if v.ppos >= len(v.pat) || v.pat[v.ppos] == 0xff {
			if !s.nextPattern(v) {
				return
			}
			continue
		}
		b := v.pat[v.ppos]
		v.ppos++
		switch {
		case b >= 0xc0:
			v.ins = int(b & 0x3f)
		case b >= 0x80:
			v.length = int(b & 0x3f)
		case b == 0x60:
			v.dur = v.length
			v.wt = -1
			v.ctrl &^= 1
			return
		case b == 0x61:
			v.dur = v.length
			return
		default:
			v.note = int(b) + v.trans
			v.dur = v.length
			in := &instruments[v.ins]
			v.wt = 0
			v.duty = float64(in.pw) / 16
			v.attacking = true
			rate := func(ms float64) float64 { return 1 / (ms / 1000 * sampleRate) }
			v.att = rate(attackMs[in.ad>>4])
			v.dec = rate(attackMs[in.ad&15] * 3)
			v.rel = rate(attackMs[in.sr&15] * 3)
			v.sus = float64(in.sr>>4) / 15
			return
		}
	}
}

// frame runs once per 1/50 s like the C64 raster interrupt.
func (s *synth) frame() {
	if s.cur < 0 {
		return
	}
	if s.tick--; s.tick < 0 {
		s.tick = s.speed - 1
		for i := range s.v {
			s.step(&s.v[i])
		}
	}
	for i := range s.v {
		v := &s.v[i]
		if !v.on {
			continue
		}
		in := &instruments[v.ins]
		for v.wt >= 0 {
			e := in.wt[v.wt]
			if e[0] == 0xff {
				v.wt = int(e[1])
				continue
			}
			if e[0] == 0xfe {
				v.wt = -1
				break
			}
			n := v.note + int(e[1])
			if e[1]&0x80 != 0 {
				n = int(e[1] & 0x7f)
			}
			v.ctrl = e[0]
			v.freq = 16.3516 * math.Pow(2, float64(min(n, 94))/12)
			v.wt++
			break
		}
		if in.pwm != 0 {
			if v.duty += float64(in.pwm) / 4096; v.duty >= 14.0/16 {
				v.duty = 2.0 / 16
			}
		}
	}
	if !s.v[1].on && songs[s.cur].next != 255 {
		s.start(songs[s.cur].next)
	}
}

func (v *voice) sample() float64 {
	if v.ctrl&1 != 0 {
		if v.attacking {
			if v.env += v.att; v.env >= 1 {
				v.env, v.attacking = 1, false
			}
		} else if v.env > v.sus {
			v.env -= (v.env - v.sus + 0.02) * v.dec * 3
		}
	} else {
		v.env -= (v.env + 0.02) * v.rel * 3
	}
	if v.env <= 0 {
		v.env = 0
		return 0
	}
	dt := v.freq / sampleRate
	v.phase += dt
	if v.phase >= 1 {
		v.phase -= math.Floor(v.phase)
	}
	var o float64
	switch {
	case v.ctrl&0x80 != 0:
		// the SID clocks its noise register 16 times per oscillator cycle
		if v.noiseCountdown -= dt * 16; v.noiseCountdown <= 0 {
			v.noiseCountdown += 1
			if v.noiseCountdown < 0 {
				v.noiseCountdown = 0
			}
			v.noise = nextNoise(&v.lfsr)
		}
		o = v.noise * 0.7
	case v.ctrl&0x40 != 0:
		o = -1
		if v.phase < v.duty {
			o = 1
		}
		o += blep(v.phase, dt) - blep(math.Mod(v.phase+1-v.duty, 1), dt)
		o *= 0.6
	case v.ctrl&0x20 != 0:
		o = (2*v.phase - 1 - blep(v.phase, dt)) * 0.8
	}
	return o * v.env
}

func nextNoise(r *uint32) float64 {
	if *r == 0 {
		*r = 0x7ffff8
	}
	*r ^= *r << 13
	*r ^= *r >> 17
	*r ^= *r << 5
	return float64(*r&0xffff)/32768 - 1
}

// blep rounds off waveform edges to keep high notes from aliasing.
func blep(t, dt float64) float64 {
	if t < dt {
		t /= dt
		return t + t - t*t - 1
	}
	if t > 1-dt {
		t = (t - 1) / dt
		return t*t + t + t + 1
	}
	return 0
}

var sfxNoise uint32 = 0x1234567

func (f *sfxVoice) sample() (o float64, done bool) {
	k := f.age / f.s.dur
	if k >= 1 {
		return 0, true
	}
	fr := f.s.f0 * math.Pow(f.s.f1/f.s.f0, k)
	env := (1 - k) * (1 - k)
	if f.s.repeat > 0 {
		r := math.Mod(f.age, f.s.repeat) / f.s.repeat
		env = (1 - r) * (1 - r) * (1 - k)
		if f.s.wave == 't' {
			fr = f.s.f0 * math.Pow(f.s.f1/f.s.f0, math.Floor(f.age/f.s.repeat)*f.s.repeat/f.s.dur)
		}
	}
	f.age += 1.0 / sampleRate
	f.phase += fr / sampleRate
	f.phase -= math.Floor(f.phase)
	switch f.s.wave {
	case 'n':
		if f.nclock += fr / sampleRate; f.nclock >= 1 {
			f.nclock -= math.Floor(f.nclock)
			f.noise = nextNoise(&sfxNoise)
		}
		o = f.noise
	case 'p':
		o = -0.7
		if f.phase < 0.5 {
			o = 0.7
		}
	case 's':
		o = 2*f.phase - 1
	case 't':
		o = 4*math.Abs(f.phase-0.5) - 1
	}
	f.lp += (o - f.lp) * f.s.cut
	return f.lp * env * f.vol, false
}

func (s *synth) next() (l, r float64) {
	if s.frameLeft--; s.frameLeft <= 0 {
		s.frameLeft += sampleRate / 50
		s.frame()
	}
	s.now++
	quiet := 0.0
	if len(s.choir.voices) > 0 {
		quiet = 1
	}
	s.solo += (quiet - s.solo) * 0.0001
	m := s.musicVol * 0.42 * (1 - 0.6*s.duck) * (1 - s.solo)
	s.duck *= 0.99994
	for i := range s.v {
		o := s.v[i].sample() * m
		l += o * (1 - s.v[i].pan)
		r += o * (1 + s.v[i].pan)
	}
	cl, cr := s.choir.next()
	sung := 0.84 * s.musicVol
	l, r = l+cl*sung, r+cr*sung
	for i := 0; i < len(s.sfx); i++ {
		o, done := s.sfx[i].sample()
		if done {
			s.sfx = append(s.sfx[:i], s.sfx[i+1:]...)
			i--
			continue
		}
		l += o * (1 - s.sfx[i].pan) * 0.7 * s.sfxVol
		r += o * (1 + s.sfx[i].pan) * 0.7 * s.sfxVol
	}
	return math.Tanh(l), math.Tanh(r)
}

// Read implements io.Reader for the audio player: 16-bit stereo.
func (s *synth) Read(b []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(b) / 4 * 4
	for i := 0; i < n; i += 4 {
		l, r := s.next()
		binary.LittleEndian.PutUint16(b[i:], uint16(int16(l*32000)))
		binary.LittleEndian.PutUint16(b[i+2:], uint16(int16(r*32000)))
	}
	return n, nil
}
