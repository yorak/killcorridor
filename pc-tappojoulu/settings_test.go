package main

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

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
		p.Burn = 60
		was := tp.cur
		if tp.think(w, p, d); tp.cur != "" && tp.cur != was {
			told++
		}
	}
	if told != 1 {
		t.Fatalf("told %d times", told)
	}
}

// Everything the keyboard can do on the title screen and in the pause has a row in the menu, for the pads.
func TestMenuNeedsNoKeyboard(t *testing.T) {
	g := &game{lobby: true}
	for _, want := range []int{rowFull, rowHost, rowJoin, rowQuit} {
		if !slices.Contains(g.rows(), want) {
			t.Errorf("title: no row %d", want)
		}
	}
	g.on = &online{}
	if !slices.Contains(g.rows(), rowLeave) || slices.Contains(g.rows(), rowQuit) {
		t.Error("no way out of the room")
	}
	g.on, g.lobby = nil, false
	if !slices.Contains(g.rows(), rowTitle) {
		t.Error("no way out of the game")
	}
	for _, b := range []ebiten.StandardGamepadButton{ebiten.StandardGamepadButtonCenterLeft, ebiten.StandardGamepadButtonRightBottom,
		ebiten.StandardGamepadButtonLeftTop, ebiten.StandardGamepadButtonLeftBottom} {
		if _, ok := ps3[b]; !ok {
			t.Errorf("button %d missing on unknown pads", b)
		}
	}
}
