//go:build demo

package main

import (
	"os"
	"testing"
)

// TestTrailerSound writes the songs and effects the trailer is mixed from to the directory WAV.
func TestTrailerSound(t *testing.T) {
	d := os.Getenv("WAV")
	if d == "" {
		t.Skip("no WAV=dir")
	}
	s := newSynth()
	s.sing(6)
	writeWav(d+"/choir.wav", render(s, 22))
	s = newSynth()
	s.play(songNight)
	writeWav(d+"/m_night.wav", render(s, 60))
	for _, n := range []string{"night", "roar", "boom", "thud", "clang", "ho", "splat"} {
		s := newSynth()
		s.effect(n, 0)
		writeWav(d+"/e_"+n+".wav", render(s, 2.5))
	}
}
