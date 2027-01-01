package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"
	"time"
)

func render(s *synth, sec float64) []float64 {
	b := make([]byte, int(sec*sampleRate)*4)
	s.Read(b)
	out := make([]float64, len(b)/4)
	for i := range out {
		out[i] = float64(int16(binary.LittleEndian.Uint16(b[i*4:]))) / 32768
	}
	return out
}

func loudness(x []float64) (rms, peak float64) {
	for _, v := range x {
		rms += v * v
		peak = max(peak, math.Abs(v))
	}
	return math.Sqrt(rms / float64(len(x))), peak
}

// TestSongs: every song is audible and unclipped at every heat, and dawn chains into the day song.
// With WAV=dir the songs are written there for listening.
func TestSongs(t *testing.T) {
	for i, n := range []string{"title", "day", "night", "night2", "boss", "dawn", "death"} {
		for heat := range 5 {
			t.Run(fmt.Sprint(n, heat), func(t *testing.T) {
				t.Parallel()
				if i != songDay && heat > 3 || (i == songTitle || i > songBoss) && heat > 0 {
					t.Skip("no such level")
				}
				s := newSynth()
				s.heat(heat)
				s.play(i)
				x := render(s, 12)
				rms, peak := loudness(x)
				t.Logf("rms %.3f peak %.3f", rms, peak)
				if rms < 0.02 || peak > 0.95 {
					t.Errorf("rms %.3f peak %.3f", rms, peak)
				}
				if i == songDawn && s.band.cur != songDay {
					t.Error("dawn does not lead to day")
				}
				if d := os.Getenv("WAV"); d != "" {
					writeWav(fmt.Sprintf("%s/%s%d.wav", d, n, heat), x)
				}
			})
		}
	}
}

// TestScore: everybody has an instrument, and as many bars as the section.
func TestScore(t *testing.T) {
	for i, u := range tunes {
		for k, s := range u.sections {
			for _, p := range s.parts {
				if patches[p.ins] == nil && drums[p.ins] == nil {
					t.Errorf("song %d: nobody plays the %s", i, p.ins)
				}
				if s.bars%len(p.tones) != 0 {
					t.Errorf("song %d section %d: %s has %d bars of %d", i, k, p.ins, len(p.tones), s.bars)
				}
			}
		}
	}
}

// TestBandFollows: parts join at the next bar line, and leave only when it has been calm for a while.
func TestBandFollows(t *testing.T) {
	s := newSynth()
	s.play(songNight)
	render(s, 1)
	s.heat(3)
	if render(s, 1.2); s.band.level != 3 {
		t.Error("slept through the attack")
	}
	s.heat(0)
	if render(s, 2); s.band.level != 3 {
		t.Error("gave up at once")
	}
	if render(s, 15); s.band.level != 0 {
		t.Error("never calmed down")
	}
}

func BenchmarkBand(b *testing.B) { // a second of the busiest music
	s := newSynth()
	s.heat(4)
	s.play(songNight)
	for range b.N {
		render(s, 1)
	}
}

func TestEffects(t *testing.T) {
	for n := range sfxDefs {
		s := newSynth()
		s.effect(n, 0)
		if rms, peak := loudness(render(s, 0.05)); rms < 0.002 || peak > 0.98 {
			t.Errorf("%s: rms %.4f peak %.3f", n, rms, peak)
		}
		render(s, 4)
		if len(s.sfx) != 0 {
			t.Errorf("%s never ends", n)
		}
	}
}

func writeWav(p string, x []float64) {
	b := make([]byte, 44+len(x)*2)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+len(x)*2))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], sampleRate)
	binary.LittleEndian.PutUint32(b[28:], sampleRate*2)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(len(x)*2))
	for i, v := range x {
		binary.LittleEndian.PutUint16(b[44+i*2:], uint16(int16(v*32767)))
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		panic(err)
	}
}

// TestChoir: one Santa or six, they are heard, in tune and unclipped.
func TestChoir(t *testing.T) {
	for _, n := range []int{1, 6} {
		s := newSynth()
		s.play(songTitle)
		s.sing(n)
		render(s, 2)
		x := render(s, 8)
		rms, peak := loudness(x)
		t.Logf("%d singers rms %.3f peak %.3f", n, rms, peak)
		if rms < 0.03 || peak > 0.97 {
			t.Errorf("%d singers: rms %.3f peak %.3f", n, rms, peak)
		}
		if y, _ := s.singing(); y == "" {
			t.Error("humming")
		}
	}
	bars := 0.0
	for _, y := range carol {
		bars += y.beats / 4
	}
	if bars != 16 {
		t.Errorf("%.2f bars", bars)
	}
}

// TestAhead: music made ahead of time is heard in full, and a new tune does not wait for the old one.
func TestAhead(t *testing.T) {
	s := newSynth()
	s.play(songNight)
	go s.ahead()
	time.Sleep(300 * time.Millisecond)
	if rms, _ := loudness(render(s, 3)); rms < 0.02 {
		t.Errorf("rms %.3f", rms)
	}
	time.Sleep(300 * time.Millisecond)
	s.mu.Lock()
	n := len(s.tape)
	s.mu.Unlock()
	if n < sampleRate/10 {
		t.Errorf("only %d samples ahead", n)
	}
	s.play(songDay)
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.tape) > sampleRate/20 {
		t.Error("the old tune is played to the end")
	}
}

func BenchmarkChoir(b *testing.B) { // a second of six singers
	s := newSynth()
	s.musicVol = 0
	s.sing(6)
	for range b.N {
		render(s, 1)
	}
}
