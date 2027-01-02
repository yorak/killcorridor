package main

import (
	"encoding/binary"
	"math"
	"sync"
	"time"
)

// The sound: effects, the choir of the lobby and the band, mixed.

const sampleRate = 48000

type sfxVoice struct {
	s        sfxDef
	age      float64
	phase    float64
	noise    float64
	lp       float64
	nclock   float64
	pan, vol float64
	fr       float64 // the frequency now
	sweep    float64 // and how it changes from one sample to the next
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
	"sick":    {'s', 240, 70, 0.9, 0.42, 0.3, 0.38},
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
	"zap":     {'s', 1800, 200, 0.16, 0.3, 0.8, 0.03},
	"spin":    {'s', 60, 420, 0.4, 0.22, 0.4, 0},
	"saw":     {'s', 95, 130, 0.17, 0.3, 0.5, 0.03},
	"hammer":  {'n', 1300, 250, 0.13, 0.5, 0.3, 0},
	"blow":    {'n', 1500, 1900, 0.17, 0.2, 0.25, 0},
	"quake":   {'n', 260, 420, 3.2, 0.9, 0.07, 0.12},
	"gallop":  {'n', 420, 130, 0.13, 0.8, 0.12, 0.05},
	"hoofs":   {'n', 620, 180, 0.11, 0.6, 0.14, 0.04},
	"trample": {'n', 1300, 160, 0.24, 0.6, 0.2, 0},
	"charge":  {'s', 110, 880, 0.55, 0.24, 0.5, 0},
	"rail":    {'s', 2600, 60, 0.55, 0.5, 0.6, 0.09},
	"buzz":    {'s', 340, 620, 0.25, 0.24, 0.5, 0},
	"ring":    {'t', 3100, 2300, 0.2, 0.2, 1, 0},
	"suck":    {'n', 300, 2600, 1.6, 0.5, 0.3, 0.05},
	"bfg":     {'s', 55, 210, 0.9, 0.6, 0.3, 0.06},
	"sabre":   {'s', 260, 120, 0.2, 0.26, 0.35, 0.05},
	"clank":   {'p', 1250, 800, 0.12, 0.24, 0.6, 0},
	"stomp":   {'t', 130, 32, 0.35, 0.8, 1, 0},
	"stick":   {'p', 900, 620, 0.35, 0.26, 0.5, 0.035},
	"ding":    {'t', 2093, 2080, 0.5, 0.3, 1, 0},
	"nibble":  {'n', 2600, 1700, 0.13, 0.26, 0.5, 0.045},
	"crumble": {'n', 3600, 900, 0.2, 0.3, 0.4, 0.05},
	"bite":    {'n', 2100, 900, 0.1, 0.4, 0.45, 0.06},
	"board":   {'n', 1900, 500, 0.45, 0.4, 0.35, 0.15},
	"salvo":   {'n', 1800, 8000, 0.75, 0.5, 0.45, 0.09},
	"crackle": {'n', 7000, 2500, 0.5, 0.36, 0.6, 0.035},
	"doom":    {'p', 880, 620, 1.2, 0.3, 0.4, 0.15},
	"wreck":   {'n', 2400, 120, 1.3, 0.9, 0.3, 0},
	"step":    {'t', 92, 34, 0.17, 0.62, 0.9, 0},
	"engine":  {'s', 58, 66, 0.26, 0.24, 0.16, 0.045},
	"idle":    {'s', 38, 41, 0.28, 0.17, 0.14, 0.07},
	"servo":   {'p', 210, 265, 0.13, 0.07, 0.22, 0},
	"ram":     {'n', 1500, 140, 0.2, 0.62, 0.3, 0},
	"crash":   {'n', 2600, 90, 0.5, 0.8, 0.4, 0.09},
	"hiss":    {'n', 7500, 4200, 0.3, 0.22, 0.7, 0},
	"break":   {'n', 3200, 700, 0.16, 0.34, 0.3, 0},
}

type synth struct {
	choir    choir
	solo     float64 // how far the music has stepped back for the choir
	mu       sync.Mutex
	band     band
	tape     [][2]float64 // music made ahead of time, see ahead
	sfx      []*sfxVoice
	lastSfx  map[string]int
	now      int // samples produced
	musicVol float64
	sfxVol   float64
	duck     float64
}

func newSynth() *synth {
	return &synth{band: band{cur: -1}, musicVol: 0.5, sfxVol: 1, lastSfx: map[string]int{}}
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
	if s.band.cur == n {
		return
	}
	s.band.start(n)
	s.tape = s.tape[:min(len(s.tape), sampleRate/30)] // no need to hear out the old tune, but no click either
	for i := range s.tape {
		l, r := s.band.next()
		k := float64(i+1) / float64(len(s.tape))
		s.tape[i] = [2]float64{s.tape[i][0]*(1-k) + l*k, s.tape[i][1]*(1-k) + r*k}
	}
}

// ahead keeps 0.3 s of music ready, so that it goes on if the computer is busy for a moment. It works in
// small pieces, because nobody else can use the synth meanwhile.
func (s *synth) ahead() {
	for {
		s.mu.Lock()
		short := s.musicVol > 0 && len(s.tape) < sampleRate*3/10
		if short {
			for range sampleRate / 200 {
				l, r := s.band.next()
				s.tape = append(s.tape, [2]float64{l, r})
			}
		}
		s.mu.Unlock()
		if !short {
			time.Sleep(5 * time.Millisecond)
		}
	}
}

// music is the next sample of it: from the tape, or played now if there is none.
func (s *synth) music() (l, r float64) {
	if len(s.tape) == 0 {
		return s.band.next()
	}
	o := s.tape[0]
	s.tape = s.tape[1:]
	return o[0], o[1]
}

// heat tells the band how high things are running; the tunes of score.go say what that means.
func (s *synth) heat(n int) {
	s.mu.Lock()
	s.band.heat = n
	s.mu.Unlock()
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
	if f.fr == 0 {
		f.fr, f.sweep = f.s.f0, math.Pow(f.s.f1/f.s.f0, 1/(f.s.dur*sampleRate))
	}
	fr := f.fr
	f.fr *= f.sweep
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
	s.now++
	quiet := 0.0
	if len(s.choir.voices) > 0 {
		quiet = 1
	}
	s.solo += (quiet - s.solo) * 0.0001
	m := s.musicVol * 0.9 * (1 - 0.6*s.duck) * (1 - s.solo)
	s.duck *= 0.99994
	if m > 0.0005 { // nobody hears it anyway
		bl, br := s.music()
		l, r = bl*m, br*m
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
	return tanh(l), tanh(r)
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
