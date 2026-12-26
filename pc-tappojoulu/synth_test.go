package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"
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

// TestSongs: every song is audible and unclipped, and dawn chains into the day song.
// With WAV=dir the songs are written there for listening.
func TestSongs(t *testing.T) {
	for i, n := range []string{"title", "day", "night", "dawn", "death"} {
		s := newSynth()
		s.play(i)
		x := render(s, 12)
		rms, peak := loudness(x)
		t.Logf("%s rms %.3f peak %.3f", n, rms, peak)
		if rms < 0.02 || peak > 0.95 {
			t.Errorf("%s: rms %.3f peak %.3f", n, rms, peak)
		}
		if i == songDawn && s.cur != songDay {
			t.Error("dawn does not lead to day")
		}
		if d := os.Getenv("WAV"); d != "" {
			writeWav(fmt.Sprintf("%s/%s.wav", d, n), x)
		}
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
