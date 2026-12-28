package main

import (
	"math"
	"math/rand/v2"
	"sort"

	"tappojoulu/sim"
)

// The band. It plays the tunes of score.go and listens to the game: every part of a tune has the levels at
// which it plays, and the game says how high things are running (heat). Parts come and go on bar lines, so
// it is always music, whatever the players do.

// patch is how an instrument sounds: a few detuned oscillators or an FM pair, a low-pass filter with an
// envelope of its own, an amplitude envelope, and how much of it goes to the room, the echo and the pump.
type patch struct {
	wave            byte // 's' saw, 'q' square, 't' triangle, 'f' FM sines
	oscs            int
	spread          float64 // cents between the outermost oscillators
	sub             float64 // a sine an octave below
	ratio, index    float64 // of the FM modulator
	idecay          float64
	cut, sweep      float64 // filter: harmonics let through, and how many more in the attack
	fdecay, res     float64
	a, d, s, r      float64 // seconds; s is a level
	vib             float64 // cents
	drive           float64
	vol, pan, wide  float64
	room, echo, dip float64
}

var patches = map[string]*patch{
	"celesta": {wave: 'f', oscs: 1, ratio: 4, index: 1.1, idecay: 0.12, a: 0.001, d: 0.7, r: 0.5, vol: 0.30, pan: 0.2, room: 0.35, echo: 0.2},
	"box":     {wave: 'f', oscs: 1, ratio: 7.02, index: 0.8, idecay: 0.05, a: 0.001, d: 1.1, r: 0.9, vol: 0.30, pan: -0.1, room: 0.6, echo: 0.3},
	"vibes":   {wave: 'f', oscs: 1, ratio: 4, index: 0.5, idecay: 0.25, a: 0.002, d: 1.4, r: 0.25, vib: 5, vol: 0.28, pan: 0.25, room: 0.3, echo: 0.12},
	"chimes":  {wave: 'f', oscs: 2, spread: 5, ratio: 1.414, index: 2.2, idecay: 1.2, a: 0.001, d: 2.6, r: 2, vol: 0.20, pan: 0.1, room: 0.6, echo: 0.1},
	"pizz":    {wave: 's', oscs: 2, spread: 9, cut: 2, sweep: 9, fdecay: 0.05, res: 0.2, a: 0.002, d: 0.16, r: 0.1, vol: 0.40, pan: -0.3, room: 0.35},
	"piano":   {wave: 'f', oscs: 2, spread: 4, ratio: 1, index: 1.5, idecay: 0.18, a: 0.002, d: 0.6, r: 0.12, vol: 0.17, pan: -0.25, room: 0.2},
	"upright": {wave: 't', oscs: 1, sub: 0.35, cut: 3, sweep: 8, fdecay: 0.07, a: 0.004, d: 0.55, s: 0.1, r: 0.06, vol: 0.62, room: 0.06},
	"horns":   {wave: 's', oscs: 3, spread: 14, cut: 2.2, sweep: 5, fdecay: 0.16, res: 0.1, a: 0.02, d: 0.3, s: 0.7, r: 0.12, vib: 7, vol: 0.26, pan: -0.12, wide: 0.5, room: 0.35},
	"strings": {wave: 's', oscs: 4, spread: 20, cut: 5, a: 0.12, d: 0.5, s: 0.85, r: 0.4, vib: 8, vol: 0.13, wide: 0.9, room: 0.5, dip: 0.35},
	"stabs":   {wave: 's', oscs: 3, spread: 16, cut: 3, sweep: 8, fdecay: 0.08, res: 0.2, a: 0.004, d: 0.14, r: 0.08, vol: 0.17, wide: 0.7, room: 0.3, dip: 0.3},
	"organ":   {wave: 'q', oscs: 2, spread: 7, sub: 0.6, cut: 4, a: 0.03, d: 0.5, s: 0.9, r: 0.3, vol: 0.15, wide: 0.6, room: 0.7},
	"drone":   {wave: 's', oscs: 3, spread: 18, sub: 0.7, cut: 4, sweep: 5, fdecay: 1.5, res: 0.3, a: 0.4, d: 1, s: 0.8, r: 0.8, vol: 0.24, wide: 0.5, room: 0.3, dip: 0.5},
	"saws":    {wave: 's', oscs: 2, spread: 12, sub: 0.5, cut: 4, sweep: 16, fdecay: 0.09, res: 0.45, a: 0.002, d: 0.25, s: 0.35, r: 0.04, drive: 1.6, vol: 0.34, room: 0.04, dip: 0.6},
	"arp":     {wave: 'q', oscs: 2, spread: 10, cut: 3, sweep: 10, fdecay: 0.06, res: 0.35, a: 0.002, d: 0.14, r: 0.07, vol: 0.17, pan: 0.35, room: 0.2, echo: 0.35, dip: 0.3},
	"brass":   {wave: 's', oscs: 4, spread: 18, sub: 0.25, cut: 2.5, sweep: 9, fdecay: 0.28, res: 0.15, a: 0.025, d: 0.4, s: 0.75, r: 0.18, vib: 6, drive: 1.3, vol: 0.26, wide: 0.6, room: 0.4},
	"lead":    {wave: 's', oscs: 5, spread: 26, cut: 9, sweep: 8, fdecay: 0.2, res: 0.1, a: 0.008, d: 0.4, s: 0.7, r: 0.16, vib: 9, vol: 0.20, wide: 0.8, room: 0.3, echo: 0.25, dip: 0.2},
}

type drum struct {
	x                    []float32
	vol, pan, room, pump float64
}

// The drums are played once, at the start, and taped.
var drums = func() map[string]*drum {
	rng := rand.New(rand.NewPCG(12, 24))
	tape := func(sec float64, f func(t float64) float64) []float32 {
		x := make([]float32, int(sec*sampleRate))
		for i := range x {
			t := float64(i) / sampleRate
			x[i] = float32(f(t) * math.Min(1, (sec-t)*200))
		}
		return x
	}
	noise := func(lo, hi float64) func() float64 { // between two one-pole filters
		var a, b float64
		ka, kb := 1-math.Exp(-2*math.Pi*hi/sampleRate), 1-math.Exp(-2*math.Pi*lo/sampleRate)
		return func() float64 {
			a += (rng.Float64()*2 - 1 - a) * ka
			b += (a - b) * kb
			return a - b
		}
	}
	thump := func(f0, f1, fall, decay, click float64) func(t float64) float64 {
		ph, n := 0.0, noise(900, 5000)
		return func(t float64) float64 {
			ph += (f1 + (f0-f1)*math.Exp(-t/fall)) / sampleRate
			return math.Tanh(1.6*math.Sin(2*math.Pi*ph)*math.Exp(-t/decay)) + click*n()*math.Exp(-t/0.004)
		}
	}
	metal := func(fs []float64, decay float64, n func() float64, air float64) func(t float64) float64 {
		return func(t float64) (o float64) {
			for i, f := range fs {
				o += math.Sin(2*math.Pi*f*t+float64(i)) * math.Exp(-t/decay*(1+0.3*float64(i)))
			}
			return o/float64(len(fs)) + air*n()*math.Exp(-t/decay)
		}
	}
	snare := func(tone, decay, crack float64) func(t float64) float64 {
		n, th := noise(1100, 9000), thump(330, tone, 0.012, 0.07, crack)
		return func(t float64) float64 { return 0.6*th(t) + 1.5*n()*math.Exp(-t/decay) }
	}
	hat := func(decay float64) func(t float64) float64 {
		n := noise(7500, 16000)
		return func(t float64) float64 { return 2.2 * n() * math.Exp(-t/decay) }
	}
	clapN, swishN, crashN := noise(900, 4500), noise(2500, 9000), noise(3500, 14000)
	jingle := []float64{5120, 6230, 7390, 8870, 9940}
	return map[string]*drum{
		"kick":  {tape(0.4, thump(170, 48, 0.028, 0.13, 0.7)), 0.95, 0, 0.03, 1},
		"boom":  {tape(1.6, thump(110, 41, 0.05, 0.5, 0.3)), 0.8, 0, 0.35, 0.8},
		"soft":  {tape(0.3, thump(110, 52, 0.03, 0.10, 0.1)), 0.55, 0, 0.05, 0.3},
		"snare": {tape(0.4, snare(185, 0.09, 0.6)), 0.7, 0.05, 0.22, 0},
		"march": {tape(0.25, snare(230, 0.045, 0.3)), 0.5, 0.1, 0.25, 0},
		"clap": {tape(0.4, func(t float64) float64 {
			e := math.Exp(-t / 0.09)
			if t < 0.03 {
				e = math.Exp(-math.Mod(t, 0.01) / 0.003)
			}
			return 1.6 * clapN() * e
		}), 0.7, -0.05, 0.3, 0},
		"hat":  {tape(0.09, hat(0.018)), 0.5, 0.3, 0.05, 0},
		"open": {tape(0.4, hat(0.11)), 0.4, 0.3, 0.1, 0},
		"ride": {tape(0.7, metal([]float64{3170, 4310, 5470, 6830}, 0.22, noise(6000, 14000), 0.5)), 0.42, 0.35, 0.12, 0},
		"brush": {tape(0.22, func(t float64) float64 {
			return 1.6 * swishN() * math.Min(1, t/0.02) * math.Exp(-t/0.06)
		}), 0.55, -0.2, 0.12, 0},
		"bells": {tape(0.35, metal(jingle, 0.07, noise(6000, 14000), 0.35)), 0.6, -0.35, 0.2, 0},
		"wood":  {tape(0.12, metal([]float64{920, 1390}, 0.02, noise(800, 2500), 0.2)), 0.6, 0.4, 0.2, 0},
		"tom":   {tape(0.5, thump(200, 92, 0.06, 0.16, 0.3)), 0.55, -0.2, 0.25, 0.3},
		"low":   {tape(0.6, thump(150, 66, 0.06, 0.2, 0.3)), 0.6, 0.2, 0.25, 0.4},
		"crash": {tape(2.4, func(t float64) float64 { return 1.8 * crashN() * math.Exp(-t/0.6) }), 0.5, -0.15, 0.3, 0},
		"anvil": {tape(0.9, metal([]float64{1130, 1787, 2693, 4211}, 0.2, noise(3000, 9000), 0.15)), 0.45, 0.25, 0.4, 0},
	}
}()

// ---------------- one note ----------------

type filter struct{ a, b float64 }

// low is a state variable low-pass (after Simper); g and k are set by the note.
func (f *filter) low(x, g, k float64) float64 {
	a1 := 1 / (1 + g*(g+k))
	v3 := x - f.b
	v1 := a1*f.a + g*a1*v3
	v2 := f.b + g*a1*f.a + g*g*a1*v3
	f.a, f.b = 2*v1-f.a, 2*v2-f.b
	return v2
}

type note struct {
	p        *patch
	freq     float64
	vol      float64
	age      int
	off      int // samples until it is let go
	env      float64
	rising   bool
	phase    [5]float64
	ph2      float64 // of the sub, or the modulator
	bend     float64
	f        [2]filter
	g, k     float64
	idx      float64
	ka, kd   float64
	kr       float64
	gl, gr   float64
	finished bool
}

func fall(sec float64) float64 { return math.Exp(-1 / (math.Max(sec, 0.001) * sampleRate)) }

func newNote(p *patch, midi int, sec, vol float64) *note {
	n := &note{p: p, freq: 440 * math.Pow(2, float64(midi-69)/12), vol: vol * p.vol, off: int(sec * sampleRate), rising: true, idx: p.index,
		ka: 1 / (p.a * sampleRate), kd: fall(p.d), kr: fall(p.r), gl: math.Sqrt(0.5 - p.pan/2), gr: math.Sqrt(0.5 + p.pan/2)}
	for i := range n.phase {
		n.phase[i] = rand.Float64()
		if p.wave == 'f' {
			n.phase[i] = 0
		}
	}
	return n
}

var sines = func() (t [4097]float64) {
	for i := range t {
		t[i] = math.Sin(2 * math.Pi * float64(i) / 4096)
	}
	return
}()

// wave1 is a sine of x turns.
func wave1(x float64) float64 {
	x = (x - math.Floor(x)) * 4096
	i := int(x)
	return sines[i] + (sines[i+1]-sines[i])*(x-float64(i))
}

func (n *note) next() (l, r float64) {
	p := n.p
	t := float64(n.age) / sampleRate
	if n.age&15 == 0 { // slow things
		if p.vib > 0 {
			n.bend = p.vib / 1200 * math.Ln2 * math.Sin(2*math.Pi*5.4*t) * math.Min(1, math.Max(0, t-0.15)*4)
		}
		if p.cut > 0 {
			c := p.cut
			if p.fdecay > 0 {
				c += p.sweep * n.vol / p.vol * math.Exp(-t/p.fdecay)
			}
			n.g = math.Tan(math.Pi * math.Min(0.4, math.Max(90, n.freq*c)/sampleRate))
			n.k = 2 - 1.9*p.res
		}
		if p.wave == 'f' {
			n.idx = p.index * math.Exp(-t/p.idecay)
		}
	}
	switch {
	case n.off <= 0:
		if n.env *= n.kr; n.env < 0.0004 {
			n.finished = true
			return
		}
	case n.rising:
		if n.env += n.ka; n.env >= 1 {
			n.env, n.rising = 1, false
		}
	default:
		n.env = p.s + (n.env-p.s)*n.kd
		if n.env < 0.0004 {
			n.finished = true
			return
		}
	}
	n.off--
	n.age++
	d := n.freq / sampleRate * (1 + n.bend)
	var o [2]float64
	if p.wave == 'f' {
		n.ph2 += d * p.ratio
		m := n.idx * wave1(n.ph2) / (2 * math.Pi)
		for i := range p.oscs {
			n.phase[i] += d * (1 + float64(i)*p.spread*0.000578)
			o[0] += wave1(n.phase[i] + m)
		}
		o[0] /= float64(p.oscs)
		o[1] = o[0]
	} else {
		for i := range p.oscs {
			q := d
			if p.oscs > 1 {
				q *= 1 + p.spread*0.000578*(float64(i)/float64(p.oscs-1)-0.5)
			}
			ph := n.phase[i] + q
			if ph >= 1 {
				ph--
			}
			n.phase[i] = ph
			var x float64
			switch p.wave {
			case 's':
				x = 2*ph - 1 - blep(ph, q)
			case 'q':
				x = -1
				if ph < 0.5 {
					x = 1
				}
				x += blep(ph, q) - blep(math.Mod(ph+0.5, 1), q)
			default:
				x = 4*math.Abs(ph-0.5) - 1
			}
			side := p.wide * 0.5
			if i&1 == 1 {
				side = -side
			}
			o[0] += x * (1 - side)
			o[1] += x * (1 + side)
		}
		k := 1 / math.Sqrt(float64(p.oscs))
		n.ph2 += d / 2
		sub := p.sub * wave1(n.ph2)
		o[0] = o[0]*k + sub
		o[1] = o[1]*k + sub
	}
	for i := range o {
		if p.cut > 0 {
			if i == 1 && p.wide == 0 {
				o[1] = o[0]
				break
			}
			o[i] = n.f[i].low(o[i], n.g, n.k)
		}
		if p.drive > 0 {
			o[i] = math.Tanh(o[i]*p.drive) / math.Sqrt(p.drive)
		}
	}
	e := n.env * n.vol
	return o[0] * e * n.gl * 1.41, o[1] * e * n.gr * 1.41
}

// ---------------- the room ----------------

// room is a reverb: eight delay lines that feed each other.
type room struct {
	d   [8][]float64
	at  [8]int
	low [8]float64
}

func newRoom() *room {
	r := &room{}
	for i, n := range [8]int{1427, 1637, 1949, 2239, 2521, 2843, 3203, 3571} {
		r.d[i] = make([]float64, n)
	}
	return r
}

func (r *room) next(l, rt float64) (x, y float64) {
	var o [8]float64
	sum := 0.0
	for i := range o {
		v := r.d[i][r.at[i]]
		r.low[i] += (v - r.low[i]) * 0.42 // walls of snow
		o[i] = r.low[i] * 0.87
		sum += o[i]
	}
	for i := range o {
		in := l
		if i&1 == 1 {
			in = rt
		}
		r.d[i][r.at[i]] = in*0.35 + o[i] - sum/4
		if r.at[i]++; r.at[i] == len(r.d[i]) {
			r.at[i] = 0
		}
	}
	return o[0] + o[2] - o[4] + o[6], o[1] - o[3] + o[5] + o[7]
}

// ---------------- the band ----------------

type hit struct {
	d   *drum
	at  int
	vol float64
}

type cue struct {
	at    int // samples from the bar line
	part  *part
	n     tone
	level int
}

type band struct {
	cur       int // the song, -1 for silence
	section   int
	bar       int
	level     int // the parts that play now
	heat      int // what the game asks for
	cool      int // bars it has asked for less
	clock     int // samples since the bar line
	length    int // of the bar
	cues      []cue
	notes     []*note
	hits      []hit
	pump      float64
	room      *room
	echo      [2][]float64
	echoAt    int
	echoLow   [2]float64
	echoDelay int
	air       [2]float64
	loud      float64
}

func (b *band) start(n int) {
	b.cur, b.section, b.bar, b.level, b.cool = n, 0, 0, b.heat, 0
	b.clock, b.length, b.cues = 0, 0, nil
	for _, v := range b.notes { // the old tune rings out
		v.off = min(v.off, sampleRate/20)
	}
	if b.room == nil {
		b.room = newRoom()
		b.echo = [2][]float64{make([]float64, sampleRate), make([]float64, sampleRate)}
	}
}

// adapt moves towards the heat: up at once, down only when it has been cooler for a while.
func (b *band) adapt() {
	switch {
	case b.heat > b.level:
		b.level, b.cool = b.heat, 0
	case b.heat < b.level:
		if b.cool++; b.cool >= 4 {
			b.level--
			b.cool = 2
		}
	default:
		b.cool = 0
	}
}

// line begins a new bar.
func (b *band) line() {
	s := tunes[b.cur]
	if b.length > 0 {
		b.clock = 0
		if b.bar++; b.bar == s.sections[b.section].bars {
			b.bar = 0
			if b.section++; b.section == len(s.sections) {
				if s.next != b.cur {
					if s.next < 0 {
						b.cur = -1
					} else {
						b.start(s.next)
						b.line()
					}
					return
				}
				b.section = 0
			}
		}
	}
	b.adapt()
	step := 60 / s.bpm / 4 * sampleRate
	n := s.beats * 4
	b.length = int(step * float64(n))
	b.echoDelay = min(sampleRate-1, int(step*3))
	when := func(at float64) int { // the second half of a swinging beat comes late
		beat, f := math.Modf(at / 4)
		if s.swing > 0 {
			if f < 0.5 {
				f *= s.swing / 0.5
			} else {
				f = s.swing + (f-0.5)*(1-s.swing)/0.5
			}
		}
		return int((beat + f) * 4 * step)
	}
	b.cues = b.cues[:0]
	sec := &s.sections[b.section]
	for i := range sec.parts {
		p := &sec.parts[i]
		if b.level < p.lo || b.level > p.hi {
			continue
		}
		for _, t := range p.tones[b.bar%len(p.tones)] {
			c := cue{part: p, n: t, at: when(t.at)}
			c.n.len *= step / sampleRate
			b.cues = append(b.cues, c)
		}
	}
	sort.SliceStable(b.cues, func(i, j int) bool { return b.cues[i].at < b.cues[j].at })
}

func (b *band) next() (l, r float64) {
	if b.cur >= 0 {
		if b.clock >= b.length {
			b.line()
		}
		for len(b.cues) > 0 && b.cues[0].at <= b.clock {
			c := b.cues[0]
			b.cues = b.cues[1:]
			vol := c.n.vol * c.part.vol * (0.94 + 0.12*rand.Float64()) // they are only human
			if d := drums[c.part.ins]; d != nil {
				b.hits = append(b.hits, hit{d, 0, vol * d.vol})
				b.pump = math.Max(b.pump, d.pump*math.Min(1, vol))
				continue
			}
			if len(b.notes) > 56 {
				b.notes = b.notes[1:]
			}
			b.notes = append(b.notes, newNote(patches[c.part.ins], c.n.midi, c.n.len, vol))
		}
		b.clock++
	}
	if b.room == nil {
		return
	}
	var rl, rr, el, er float64
	keep := b.notes[:0]
	for _, n := range b.notes {
		x, y := n.next()
		if n.finished {
			continue
		}
		keep = append(keep, n)
		if n.p.dip > 0 {
			k := 1 - n.p.dip*b.pump
			x, y = x*k, y*k
		}
		l, r = l+x, r+y
		rl, rr = rl+x*n.p.room, rr+y*n.p.room
		if n.p.echo > 0 {
			el, er = el+x*n.p.echo, er+y*n.p.echo
		}
	}
	b.notes = keep
	hits := b.hits[:0]
	for _, h := range b.hits {
		o := float64(h.d.x[h.at]) * h.vol
		x, y := o*(1-h.d.pan), o*(1+h.d.pan)
		l, r = l+x, r+y
		rl, rr = rl+x*h.d.room, rr+y*h.d.room
		if h.at++; h.at < len(h.d.x) {
			hits = append(hits, h)
		}
	}
	b.hits = hits
	b.pump *= 0.99988
	// the echo goes from side to side
	n := len(b.echo[0])
	from := (b.echoAt + n - max(1, b.echoDelay)) % n
	b.echoLow[0] += (b.echo[0][from] - b.echoLow[0]) * 0.35
	b.echoLow[1] += (b.echo[1][from] - b.echoLow[1]) * 0.35
	b.echo[0][b.echoAt], b.echo[1][b.echoAt] = er+el+b.echoLow[1]*0.45, b.echoLow[0]*0.9
	if b.echoAt++; b.echoAt == n {
		b.echoAt = 0
	}
	x, y := b.room.next(rl+b.echoLow[0]*0.3, rr+b.echoLow[1]*0.3)
	return b.master(l+b.echoLow[0]+x, r+b.echoLow[1]+y)
}

// master brightens the mix and keeps the crowded bars from growing louder than the rest.
func (b *band) master(l, r float64) (float64, float64) {
	b.air[0] += (l - b.air[0]) * 0.28 // about 2.5 kHz
	b.air[1] += (r - b.air[1]) * 0.28
	l, r = l+1.4*(l-b.air[0]), r+1.4*(r-b.air[1])
	p := math.Max(math.Abs(l), math.Abs(r))
	if p > b.loud {
		b.loud += (p - b.loud) * 0.01
	} else {
		b.loud += (p - b.loud) * 0.00006
	}
	k := 0.62 / math.Max(0.62, b.loud)
	return math.Tanh(l * k), math.Tanh(r * k)
}

// ---------------- the conductor ----------------

func nightSong(n int) int {
	if n%2 == 0 {
		return songNight2
	}
	return songNight
}

// conduct chooses what to play in w, and how hot.
func conduct(w *sim.World) (song, heat int) {
	if w.Phase == sim.Day {
		return songDay, int(w.Stage)
	}
	if w.Phase == sim.Over {
		return songDeath, 0
	}
	near, alive := 0.0, 0
	for _, z := range w.Zombies {
		if z.Type == sim.Boss { // it is getting angrier
			return songBoss, int(3 * (1 - float64(z.HP)/float64(z.MaxHP)))
		}
		if z.Owner < 0 || !w.Players[z.Owner].Dead {
			alive++
		}
		d := math.Hypot(z.X-sim.W*sim.Cell/2, z.Y-sim.H*sim.Cell/2)
		for _, p := range w.Players {
			if !p.Dead {
				d = math.Min(d, math.Hypot(z.X-p.X, z.Y-p.Y))
			}
		}
		near += math.Max(0, 1-d/110)
	}
	crowd := math.Sqrt(float64(max(1, len(w.Players)))) // more Santas, more trouble to be in
	switch {
	case near > 5*crowd || w.TreeHurt > 0:
		heat = 3
	case near > 1.5*crowd:
		heat = 2
	case alive > 0:
		heat = 1
	}
	return nightSong(w.NightNo), heat
}
