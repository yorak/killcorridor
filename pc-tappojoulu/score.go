package main

import (
	"fmt"
	"strings"
)

// The tunes, all of them long out of copyright, for the band of music.go.
//
// By day the layers of a swinging Jingle Bells follow the work: double bass and brushes for the shovels,
// and with every stage somebody joins in. By night the horde conducts: a lull is a music box over a drone,
// a massacre is everybody at once.

const (
	songTitle = iota
	songDay
	songNight  // odd nights
	songNight2 // even ones
	songBoss
	songDawn
	songDeath
)

type tone struct {
	at, len float64 // sixteenths, within the bar; len is in seconds once it is cued
	midi    int
	vol     float64
}

// part is what one instrument plays in a section, over and over, at the levels lo to hi.
type part struct {
	ins    string
	lo, hi int
	vol    float64
	tones  [][]tone // by bar
}

type section struct {
	bars  int
	parts []part
}

type tune struct {
	bpm      float64
	beats    int     // in a bar
	swing    float64 // where in the beat the off-beat falls, 0 = straight
	next     int     // the song that follows, itself to go round
	sections []section
}

const all = 9 // levels

// ---------------- reading the notation ----------------

func pitch(s string) (midi int, rest string) {
	midi = map[byte]int{'c': 0, 'd': 2, 'e': 4, 'f': 5, 'g': 7, 'a': 9, 'b': 11}[s[0]]
	s = s[1:]
	for s != "" && (s[0] == '#' || s[0] == 'b') {
		midi += map[byte]int{'#': 1, 'b': -1}[s[0]]
		s = s[1:]
	}
	return midi, s
}

// melody reads "b4:4 a g:8 | -:4 ...": notes with an octave and a length in sixteenths, both of which hold
// until changed. A note that leaps out of its bar line is an error in the score.
func melody(beats int, s string) (bars [][]tone) {
	oct, length := 4, 4.0
	for _, bar := range strings.Split(s, "|") {
		var out []tone
		at := 0.0
		for _, w := range strings.Fields(bar) {
			w, l, ok := strings.Cut(w, ":")
			if ok {
				fmt.Sscan(l, &length)
			}
			if w != "-" {
				m, rest := pitch(w)
				if rest != "" {
					oct = int(rest[0] - '0')
				}
				out = append(out, tone{at, length * 0.94, m + 12*(oct+1), 1})
			}
			at += length
		}
		if at != float64(beats*4) {
			panic(fmt.Sprintf("bar of %v sixteenths: %s", at, bar))
		}
		bars = append(bars, out)
	}
	return
}

// shift moves a melody by semitones.
func shift(bars [][]tone, n int) (out [][]tone) {
	for _, b := range bars {
		c := append([]tone(nil), b...)
		for i := range c {
			c[i].midi += n
		}
		out = append(out, c)
	}
	return
}

// minor flattens the third, the sixth and the seventh of a melody in the major key of k.
func minor(bars [][]tone, k int) [][]tone {
	out := shift(bars, 0)
	for _, b := range out {
		for i, t := range b {
			switch (t.midi - k + 120) % 12 {
			case 4, 9:
				b[i].midi--
			}
		}
	}
	return out
}

type chord struct {
	root  int // 0-11
	third int
	notes []int // semitones from the root
	low   int   // what the basses play, usually the root
	then  *chord
}

// at is the chord k of the way through its bar.
func (c chord) at(k float64) chord {
	if c.then != nil && k >= 0.5 {
		return *c.then
	}
	return c
}

// chords reads one chord per bar: G Gm D7 Em, D7,G for half a bar of each, Gm/F for another bass.
func chords(s string) (out []chord) {
	for _, bar := range strings.Fields(s) {
		a, b, two := strings.Cut(bar, ",")
		c := oneChord(a)
		if two {
			d := oneChord(b)
			c.then = &d
		}
		out = append(out, c)
	}
	return
}

func oneChord(w string) chord {
	w, low, other := strings.Cut(w, "/")
	name := func(w string) (int, string) {
		m, q := pitch(strings.ToLower(w[:1]) + w[1:])
		return (m + 12) % 12, q
	}
	m, q := name(w)
	c := chord{root: m, third: 4, notes: []int{0, 4, 7}, low: m}
	if strings.HasPrefix(q, "m") {
		c.third, c.notes = 3, []int{0, 3, 7}
		q = q[1:]
	}
	if q == "7" {
		c.notes = append(c.notes, 10)
	}
	if other {
		c.low, _ = name(low)
	}
	return c
}

// voiced puts the notes of a chord into the octave from lo, so that neighbours move little.
func (c chord) voiced(lo int) (out []int) {
	for _, n := range c.notes {
		out = append(out, lo+(c.root+n-lo%12+24)%12)
	}
	return
}

func (c chord) bass(lo int) int { return lo + (c.low-lo%12+12)%12 }

// hold plays the whole chord for the whole bar.
func hold(beats int, cs []chord, lo int) (out [][]tone) {
	for _, c := range cs {
		var b []tone
		long := float64(beats * 4)
		if c.then != nil {
			long /= 2
			for _, m := range c.then.voiced(lo) {
				b = append(b, tone{long, long * 0.97, m, 1})
			}
		}
		for _, m := range c.voiced(lo) {
			b = append(b, tone{0, long * 0.97, m, 1})
		}
		out = append(out, b)
	}
	return
}

// comp hits the chord where the pattern has an x (an o is softer); long is how long it rings.
func comp(cs []chord, lo int, pattern string, long float64) (out [][]tone) {
	pattern = strings.ReplaceAll(pattern, " ", "")
	for _, c := range cs {
		var b []tone
		for i, x := range pattern {
			if x != '.' {
				for _, m := range c.at(float64(i) / float64(len(pattern))).voiced(lo) {
					b = append(b, tone{float64(i), long, m, map[rune]float64{'x': 1, 'o': 0.6}[x]})
				}
			}
		}
		out = append(out, b)
	}
	return
}

// line plays the degrees of the chord in the pattern: 1 the root, 3 the third, 5 the fifth, 8 the octave,
// a dash holds on.
func line(cs []chord, lo int, pattern string) (out [][]tone) {
	pattern = strings.ReplaceAll(pattern, " ", "")
	for _, bar := range cs {
		var b []tone
		for i, x := range pattern {
			c := bar.at(float64(i) / float64(len(pattern)))
			d, ok := map[rune]int{'1': 0, '3': c.third, '5': 7, '7': 10, '8': 12}[x]
			switch {
			case ok:
				v := 0.8
				if i%4 == 0 {
					v = 1
				}
				b = append(b, tone{float64(i), 0.9, c.bass(lo) + d, v})
			case x == '-' && len(b) > 0:
				b[len(b)-1].len++
			}
		}
		out = append(out, b)
	}
	return
}

// walk is a double bass: root, third, fifth, and a step from the root of the next bar.
func walk(cs []chord, lo int) (out [][]tone) {
	for i, c := range cs {
		r, to := c.bass(lo), cs[(i+1)%len(cs)].bass(lo)
		up := 1
		if to > r+c.third {
			up = -1
		}
		if c.then != nil { // two roots, and a step up to the second and the next
			m := c.then.bass(lo)
			out = append(out, []tone{{0, 3.8, r, 1}, {4, 3.6, m - 1, 0.8}, {8, 3.8, m, 0.95}, {12, 3.6, to - 1, 0.8}})
			continue
		}
		b := []tone{{0, 3.8, r, 1}, {4, 3.6, r + c.third, 0.85}, {8, 3.8, r + 7, 0.95}, {12, 3.6, to + up, 0.85}}
		if i%4 == 3 {
			b = append(b, tone{14, 1.6, to + up, 0.6})
		}
		out = append(out, b)
	}
	return
}

// beat reads drum patterns, one per bar: x is a hit, o a soft one, X an accent.
func beat(patterns ...string) (out [][]tone) {
	for _, p := range patterns {
		var b []tone
		for i, x := range strings.ReplaceAll(p, " ", "") {
			if v, ok := map[rune]float64{'x': 0.8, 'o': 0.4, 'X': 1}[x]; ok {
				b = append(b, tone{float64(i), 1, 0, v})
			}
		}
		out = append(out, b)
	}
	return
}

// first plays on the first bar of n only.
func first(n int, p string) [][]tone {
	out := make([][]tone, n)
	out[0] = beat(p)[0]
	return out
}

// ---------------- the tunes ----------------

var tunes = func() []*tune {
	// J. Pierpont, 1857
	verse := melody(4, `d4:4 b a g | d:12 d:2 d | d:4 b a g | e:16 | e:4 c5 b4 a | f#:16 | d5:4 d c a4 | b:16 |
		d:4 b a g | d:16 | d:4 b a g | e:12 e:4 | e c5 b4 a | d5 d d d | e d c a4 | g:8 d5`)
	chorus := melody(4, `b4:4 b b:8 | b:4 b b:8 | b:4 d5 g4:6 a:2 | b:16 | c5:4 c c:6 c:2 | c:4 b4 b b:2 b | b:4 a a b | a:8 d5 |
		b4:4 b b:8 | b:4 b b:8 | b:4 d5 g4:6 a:2 | b:16 | c5:4 c c:6 c:2 | c:4 b4 b b:2 b | d5:4 d c a4 | g:12 -:4`)
	verseC := chords("G G G C C D7 D7 G G G G C C D7 D7 G")
	chorusC := chords("G G G G C G A7 D7 G G G G C G D7 G")
	// Welsh, 16th century
	hall := melody(4, `d5:6 c:2 b4:4 a | g a b g | a:2 b c5 a4 b:6 a:2 | g:4 f# g:8 | d5:6 c:2 b4:4 a | g a b g | a:2 b c5 a4 b:6 a:2 | g:4 f# g:8 |
		a:6 b:2 c5:4 a4 | b:6 c5:2 d:4 a4 | b:2 c#5 d:4 e:2 f# g:4 | f# e d:8 | d:6 c:2 b4:4 a | g a b g | e5:2 e e e d:6 c:2 | b4:4 a g:8`)
	hallC := chords("G,D7 G,Em D7,G D7,G G,D7 G,Em D7,G D7,G D7 G,D7 G,Em A7,D G,D7 G,Em C,G D7,G")
	// M. Leontovych, 1916, after a much older carol
	bells := melody(3, `bb4:4 a:2 bb g:4`)
	pound := melody(3, `g5:2 g g:4 f:2 eb | d:2 d d:4 c:2 bb4 | c5:2 c c:4 d:2 c | g4:4 g:2 g g:4 |
		g5:2 g g:4 f:2 eb | d:2 d d:4 c:2 bb4 | c5:2 c c:4 d:2 c | g4:12`)
	climb := melody(3, `d4:2 e f# g a bb | c5:4 bb4:2 a bb:4 | d4:2 e f# g a bb | c5:4 bb4:2 a g:4 | d5:2 e f# g a bb | c6:4 bb5:2 a bb:4 | g:4 f:2 g d:4 | g:12`)
	falling := chords("Gm Gm/F Eb Gm/D Gm Gm/F Eb Gm/D")
	poundC := chords("Gm Gm Cm Gm Eb Bb Cm Gm")
	climbC := chords("D7 Gm D7 Gm D7 Gm Cm D7")
	// English, 18th century or older
	rest := melody(4, `e4:4 b b a | g f# e d | e f# g a | b:12 e:4 | e b b a | g f# e d | e f# g a | b:12 b:4 |
		c5 a4 b c5 | d e b4 a | g e f# g | a:8 g:4 a | b:8 c5:4 b4 | b a g f# | e:8 g:2 f# e:4 | a:8 g:4 a | b c5 d e | b4 a g f# | e:16 | -:16`)
	restC := chords("Em C,Em C,Am B7 Em C,Em C,Am B7 Am G,D Em D7 G,Em Em,B7 Em Am,D G,C Em,B7 Em B7")
	// 13th century: the four notes of the wrath of God are the four of Leontovych's bells
	wrath := melody(4, `g4:8 f# | g e | f# d | e:16 | g:4 g a g | f# e d f# | e:8 d | e:16`)
	wrathC := chords("Em,D Em D,Bm Em C,Am D,B7 C,D Em")

	silent := minor(melody(3, `g4:6 a:2 g:4 | e:12 | g:6 a:2 g:4 | e:12 | d5:8 d:4 | b4:12 | c5:8 c:4 | g4:12 | a:8 a:4 | c5:6 b4:2 a:4 | g:6 a:2 g:4 | e:12 |
		a:8 a:4 | c5:6 b4:2 a:4 | g:6 a:2 g:4 | e:12 | d5:8 d:4 | f:6 d:2 b4:4 | c5:12 | e:12 | c:4 g4 e | g:6 f:2 d:4 | c:12 | -:12`), 0)
	silentC := chords("Cm Cm Cm Cm G7 G7 Cm Cm Fm Fm Cm Cm Fm Fm Cm Cm G7 G7 Cm Ab Cm G7 Cm Cm")

	// by day, for a level: 0 shovels, 1 spikes, 2 walls, 3 lights, 4 presents
	day := func(mel [][]tone, cs []chord) section {
		return section{len(cs), []part{
			{"upright", 0, all, 0.6, walk(cs, 28)},
			{"brush", 0, all, 1, beat("o...x.o.o...x.o.")},
			{"soft", 0, 1, 0.8, beat("x.......x.......")},
			{"wood", 0, 0, 0.8, beat("..............x.", "......x...x.....")},
			{"pizz", 0, 0, 1, mel},
			{"vibes", 1, 3, 1, mel},
			{"piano", 1, all, 0.8, comp(cs, 55, "......x.......o.", 1.4)},
			{"ride", 1, all, 1, beat("x...x.o.x...x.o.")},
			{"pizz", 2, 3, 0.6, line(cs, 55, "..5...3...5...3.")},
			{"wood", 2, 2, 1, beat("x.......x.x.....", "x.......x...x...")}, // hammers
			{"tom", 2, 2, 0.5, beat("....x.......x...")},
			{"kick", 2, all, 0.65, beat("x.......x.......")},
			{"march", 2, all, 1, beat("....x.......x..o", "....x..o....x.oo")},
			{"horns", 2, all, 0.75, comp(cs, 48, "x.............o.", 1.8)},
			{"celesta", 3, all, 0.7, shift(mel, 12)},
			{"strings", 3, all, 0.9, hold(4, cs, 55)},
			{"arp", 3, 3, 0.7, line(cs, 67, "1.3.5.8.5.3.5.3.")}, // the fuses
			{"bells", 3, all, 0.8, beat("x...x...x...x...")},
			{"horns", 4, all, 1.1, mel},
			{"clap", 4, all, 0.8, beat("....x.......x...")},
			{"chimes", 4, all, 0.8, line(cs, 67, "1.......5.......")},
			{"crash", 4, all, 1, first(8, "x...............")},
		}}
	}
	// by night: 0 a lull, 1 the first of them, 2 a fight, 3 a slaughter
	waltz := func(mel [][]tone, cs []chord, bells [][]tone) section { // Leontovych in 3/4, that is two to the bar
		return section{len(cs), []part{
			{"box", 0, 1, 1, shift(bells, 12)},
			{"drone", 0, 1, 0.9, line(cs, 31, "1-----------")},
			{"boom", 0, 0, 0.7, first(4, "x...........")},
			{"celesta", 1, 2, 0.8, mel},
			{"saws", 1, 1, 1.4, line(cs, 31, "1.....1.1...")},
			{"kick", 1, 1, 0.9, beat("x...........")},
			{"hat", 1, all, 1, beat("x.o.x.x.o.x.")},
			{"arp", 2, all, 0.9, bells},
			{"saws", 2, all, 1.5, line(cs, 31, "111.8.1.1.8.")},
			{"kick", 2, all, 0.75, beat("X.....o.....", "X...x.o.....")},
			{"snare", 2, all, 1, beat("......X.....", "......X...o.")},
			{"strings", 2, all, 1, hold(3, cs, 55)},
			{"brass", 2, all, 1.2, mel},
			{"crash", 2, all, 1, first(8, "x...........")},
			{"arp", 3, all, 0.8, shift(bells, 12)},
			{"lead", 3, all, 0.8, shift(mel, 12)},
			{"chimes", 3, all, 1, line(cs, 55, "1...........")},
			{"tom", 3, all, 0.8, beat("....x...x.xx", "..x.....x...")},
			{"low", 3, all, 0.8, beat("..x...x.....")},
			{"open", 3, all, 1, beat("..x..x..x..x")},
			{"stabs", 3, all, 1, comp(cs, 60, "x..x..x..x..", 1.2)},
		}}
	}
	gentlemen := func(mel [][]tone, cs []chord) section {
		return section{len(cs), []part{
			{"box", 0, 0, 1, shift(mel, 12)},
			{"drone", 0, 1, 0.9, line(cs, 28, "1---------------")},
			{"wood", 0, 1, 0.8, beat("x.......x.......", "x.......x.....x.")},
			{"organ", 1, 1, 0.9, mel},
			{"saws", 1, 1, 1.4, line(cs, 28, "1...1...1...1.1.")},
			{"kick", 1, 1, 0.9, beat("x.......x.......")},
			{"hat", 1, all, 1, beat("..x...x...x...x.")},
			{"saws", 2, all, 1.5, line(cs, 28, "1.111.111.111.88")},
			{"kick", 2, all, 0.75, beat("X...x...x...x...")},
			{"clap", 2, all, 1, beat("....x.......x...")},
			{"snare", 2, all, 0.9, beat("....x.......x...", "....x.......x..o", "....x.......x...", "....x..o....x.xx")},
			{"brass", 2, all, 1.3, mel},
			{"arp", 2, all, 0.9, line(cs, 64, "1.5.8.5.3.5.8.5.")},
			{"strings", 2, all, 0.9, hold(4, cs, 55)},
			{"crash", 2, all, 1, first(4, "x...............")},
			{"lead", 3, all, 0.8, shift(mel, 12)},
			{"stabs", 3, all, 1, comp(cs, 59, "..x...x...x...x.", 1.2)},
			{"anvil", 3, all, 1, beat("....x.......x...")},
			{"open", 3, all, 1, beat("..x...x...x...x.")},
			{"low", 3, all, 0.8, beat("..............xx", "......x.......x.")},
		}}
	}
	boss := func(mel [][]tone, cs []chord, kicks string) section {
		return section{len(cs), []part{
			{"brass", 0, all, 1.5, mel},
			{"brass", 0, all, 0.9, shift(mel, -12)},
			{"organ", 0, all, 0.5, hold(4, cs, 52)},
			{"saws", 0, all, 1.3, line(cs, 28, "1.111.111.1.1711")},
			{"kick", 0, all, 0.6, beat(kicks)},
			{"snare", 0, all, 1, beat("....X.......X...", "....X.......X.xx")},
			{"low", 0, all, 0.7, beat("x.....x.........", "x.........x.x.x.")},
			{"hat", 0, all, 1, beat("x.x.x.x.x.x.x.x.")},
			{"chimes", 0, all, 1.2, line(cs, 52, "1...............")},
			{"crash", 0, all, 1, first(4, "x...............")},
			{"arp", 0, all, 0.9, melody(4, `g5:4 f#:2 g e:4 g:2 e | g:4 f#:2 g e:4 g:2 e | f#:4 e:2 f# d:4 f#:2 d | g:4 f#:2 g e:4 g:2 e |
				g:4 f#:2 g e:4 g:2 e | f#:4 e:2 f# d#:4 f#:2 d# | g:4 f#:2 g f#:4 a:2 f# | g:4 f#:2 g e:4 g:2 e`)},
			{"strings", 1, all, 1, hold(4, cs, 64)},
			{"lead", 2, all, 0.8, shift(mel, 12)},
			{"anvil", 2, all, 1, beat("x...x...x...x...")},
		}}
	}
	joy := melody(4, `d5:8 c#:6 b4:2 | a:12 g:4 | f#:8 e | d:12 a:4 | b:12 b:4 | c#5:12 c#:4 | d:16`) // L. Mason, 1839
	joyC := chords("D D A7 D G A7 D7")
	toll := minor(melody(4, `b4:8 b | b:16 | b:8 b | b:16 | b:8 d5 | g4:12 a:4 | b:16 | -:16`), 7)
	tollC := chords("Gm Gm Eb Eb Gm Cm Gm Gm")

	return []*tune{
		songTitle: {84, 3, 0, songTitle, []section{{24, []part{
			{"box", 0, all, 1.1, shift(silent, 12)},
			{"drone", 0, all, 0.45, line(silentC, 36, "1-----------")},
			{"strings", 0, all, 0.55, hold(3, silentC, 55)},
			{"celesta", 0, all, 0.4, line(silentC, 60, "....5...8...")},
			{"boom", 0, all, 0.4, first(4, "x.........o.")},
		}}}},
		songDay:    {144, 4, 0.63, songDay, []section{day(verse, verseC), day(chorus, chorusC), day(hall, hallC), day(chorus, chorusC)}},
		songNight:  {168, 3, 0, songNight, []section{waltz(bells, falling, bells), waltz(pound, poundC, bells), waltz(pound, poundC, bells), waltz(climb, climbC, line(climbC, 62, "8...5.8.3..."))}},
		songNight2: {138, 4, 0, songNight2, []section{gentlemen(rest, restC)}},
		songBoss:   {156, 4, 0, songBoss, []section{boss(wrath, wrathC, "X.x.x.x.X.x.x.x."), boss(wrath, wrathC, "Xxx.Xxx.Xxx.Xxxx")}},
		songDawn: {168, 4, 0, songDay, []section{{7, []part{
			{"horns", 0, all, 1.3, joy},
			{"brass", 0, all, 0.6, shift(joy, -12)},
			{"celesta", 0, all, 0.9, shift(joy, 12)},
			{"strings", 0, all, 1, hold(4, joyC, 57)},
			{"upright", 0, all, 1, line(joyC, 33, "1-------5-------")},
			{"chimes", 0, all, 1, line(joyC, 62, "1.......5.......")},
			{"bells", 0, all, 0.7, beat("x...x...x...x...")},
			{"march", 0, all, 0.8, beat("x..xx.x.x..xx.xx")},
			{"crash", 0, all, 1, first(7, "x...............")},
		}}}},
		songDeath: {76, 4, 0, -1, []section{{8, []part{
			{"organ", 0, all, 1.3, toll},
			{"organ", 0, all, 0.9, hold(4, tollC, 48)},
			{"drone", 0, all, 0.6, line(tollC, 31, "1---------------")},
			{"box", 0, all, 0.6, shift(toll, 12)},
			{"chimes", 0, all, 1.2, line(tollC, 43, "1...............")},
			{"boom", 0, all, 0.9, beat("x...............")},
		}}}},
	}
}()
