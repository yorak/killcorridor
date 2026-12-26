package main

import (
	"strings"
	"testing"

	"tappojoulu/sim"
)

func TestSettingsSurvive(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	v := factory
	load("settings.json", &v) // there is none yet
	if v != factory {
		t.Fatal("a missing file changed the settings")
	}
	v.Hints, v.Music = false, 3
	save("settings.json", v)
	got := factory
	if load("settings.json", &got); got != v {
		t.Fatalf("saved %+v, loaded %+v", v, got)
	}
}

func TestTipsAreNotRepeatedForEver(t *testing.T) {
	w := sim.New(1)
	p := w.AddPlayer()
	d := &device{keys: 0}
	var tp tips
	told := 0
	for w.Tick = 0; w.Tick < 60*sim.TPS; w.Tick++ {
		was := tp.cur
		if tp.think(w, p, d); tp.cur != "" && tp.cur != was {
			told++
			if !strings.Contains(tp.cur, "SHOVEL") {
				t.Fatalf("first advice is %q", tp.cur)
			}
		}
	}
	if told != tipTimes {
		t.Fatalf("told %d times", told)
	}
}
