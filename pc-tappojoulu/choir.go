package main

import "math"

// The Santas in the lobby sing "Jingle Bells" (J. Pierpont, 1857). Whoever joins falls in with a
// part of their own.

type syllable struct {
	text  string
	note  int // MIDI
	beats float64
	vowel byte
}

var carol = func() (c []syllable) {
	a := []syllable{{"JIN", 64, 1, 'i'}, {"GLE", 64, 1, 'e'}, {"BELLS", 64, 2, 'e'}, {"JIN", 64, 1, 'i'}, {"GLE", 64, 1, 'e'}, {"BELLS", 64, 2, 'e'},
		{"JIN", 64, 1, 'i'}, {"GLE", 67, 1, 'e'}, {"ALL", 60, 1.5, 'o'}, {"THE", 62, .5, 'e'}, {"WAY", 64, 4, 'e'},
		{"OH", 65, 1, 'o'}, {"WHAT", 65, 1, 'a'}, {"FUN", 65, 1.5, 'a'}, {"IT", 65, .5, 'i'}, {"IS", 65, 1, 'i'}, {"TO", 64, 1, 'u'}, {"RIDE", 64, 1, 'a'}, {"IN", 64, .5, 'i'}, {"A", 64, .5, 'a'}}
	c = append(c, a...)
	c = append(c, syllable{"ONE", 64, 1, 'a'}, syllable{"HORSE", 62, 1, 'o'}, syllable{"O", 62, 1, 'o'}, syllable{"PEN", 64, 1, 'e'}, syllable{"SLEIGH", 62, 2, 'e'}, syllable{"HEY!", 67, 2, 'e'})
	c = append(c, a...)
	return append(c, syllable{"ONE", 67, 1, 'a'}, syllable{"HORSE", 67, 1, 'o'}, syllable{"O", 65, 1, 'o'}, syllable{"PEN", 62, 1, 'e'}, syllable{"SLEIGH", 60, 4, 'e'})
}()

// the root of the chord in each bar
var carolBass = [16]int{48, 48, 48, 48, 53, 48, 50, 55, 48, 48, 48, 48, 53, 48, 55, 48}

const beatLen = 60.0 / 190

var formants = map[byte][2]float64{'i': {320, 2300}, 'e': {520, 1850}, 'a': {760, 1250}, 'o': {470, 860}, 'u': {330, 800}}

type singer struct {
	kind   int
	phase  float64
	age    float64 // of the note
	env    float64
	at     int
	bands  [2][2]float64 // filter states
	pan    float64
	f0, f1 float64 // gliding formants
}

type choir struct {
	voices []*singer
	pos    float64 // seconds
	at     int     // syllable
	left   float64 // beats of it
	beat   float64 // since the start
}

func diatonic(note, steps int) int {
	scale := [7]int{0, 2, 4, 5, 7, 9, 11}
	for i, s := range scale {
		if note%12 == s {
			i += steps + 7*(note/12)
			return i/7*12 + scale[i%7]
		}
	}
	return note
}

// part is the note a Santa of the given build sings.
func (c *choir) part(kind int) int {
	n, root := carol[c.at].note, carolBass[int(c.beat/4)%16]
	switch kind {
	case 1: // beanpole: the bass nobody expected
		return root
	case 2: // shortbread
		return n + 12
	case 3: // plum pudding
		return diatonic(n, -2)
	case 4: // brother bulk hums where the organ pedals are
		return root - 12
	case 5:
		return diatonic(n, 2)
	}
	return n
}

func (c *choir) next() (l, r float64) {
	if len(c.voices) == 0 {
		c.at, c.left, c.beat = 0, carol[0].beats, 0
		return
	}
	dt := 1.0 / sampleRate / beatLen
	c.beat += dt
	if c.left -= dt; c.left <= 0 {
		if c.at++; c.at == len(carol) {
			c.at, c.beat = 0, 0
		}
		c.left += carol[c.at].beats
	}
	for i, v := range c.voices {
		if v.at != c.at {
			v.at, v.age = c.at, 0
		}
		o := v.sample(c, i) / math.Sqrt(float64(len(c.voices))+1)
		l += o * (1 - v.pan)
		r += o * (1 + v.pan)
	}
	return
}

func (v *singer) sample(c *choir, i int) float64 {
	s := &carol[c.at]
	v.age += 1.0 / sampleRate
	to := 1.0
	if c.left*beatLen < 0.05 { // a breath
		to = 0.1
	}
	v.env += (to - v.env) * 0.0012
	vib := math.Sin(v.age*2*math.Pi*(5.1+0.25*float64(i))) * 0.012 * math.Min(1, math.Max(0, v.age-0.12)*5)
	scoop := -0.05 * math.Exp(-v.age*22) // up to the note from below, like uncles do
	f := 440 * math.Pow(2, float64(c.part(v.kind)-69)/12) * (1 + vib + scoop)
	d := f / sampleRate
	if v.phase += d; v.phase >= 1 {
		v.phase--
	}
	x := (2*v.phase - 1 - blep(v.phase, d)) * v.env
	fs := formants[s.vowel]
	size := [6]float64{1, 0.88, 1.25, 0.94, 0.8, 1.06}[v.kind] // of the head
	v.f0 += (fs[0]*size - v.f0) * 0.0008
	v.f1 += (fs[1]*size - v.f1) * 0.0008
	return v.band(0, x, v.f0, 0.16)*0.8 + v.band(1, x, v.f1, 0.1)*0.55 + x*0.03
}

// band is a state variable filter's band pass.
func (v *singer) band(k int, x, f, damp float64) float64 {
	w := 2 * math.Sin(math.Pi*math.Min(f, 6000)/sampleRate)
	b := &v.bands[k]
	b[0] += w * b[1]
	b[1] += w * (x - b[0] - damp*b[1])
	return b[1] * damp * 2.5
}

// sing sets how many of the Santas sing; the carol goes on where it is.
func (s *synth) sing(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for len(s.choir.voices) > n {
		s.choir.voices = s.choir.voices[:len(s.choir.voices)-1]
	}
	for i := len(s.choir.voices); i < n; i++ {
		s.choir.voices = append(s.choir.voices, &singer{kind: i % 6, at: -1, f0: 400, f1: 1500, pan: (float64(i) - 2.5) / 5})
	}
}

// singing returns the syllable in the air and how much of it is sung, 0 to 1.
func (s *synth) singing() (string, float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	y := carol[s.choir.at]
	return y.text, 1 - s.choir.left/y.beats
}
