package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"tappojoulu/sim"
)

// What the players are told, in the words of the buttons in their own hands.

type action int

const (
	aFire action = iota
	aTool
	aUse
	aDash
	aRage
	aKneel
	aHo
	aWipe
	aSwap
	aSwap2
	aReady
	aReload
)

// button is what the thing to press for a is called on this device.
func (d *device) button(a action) string {
	if d.keys >= 0 {
		return [3][12]string{
			{"SPACE", "X", "E", "SHIFT", "F", "C", "Z", "V", "1", "2", "TAB", "R"},
			{"R.CTRL", "HOME", "R.SHIFT", "END", "PGDN", "PGUP", "BACKSPACE", "NUM 9", "INS", "NUM /", "DEL", "NUM +"},
			{"B", "Y", "H", "N", "M", "U", "T", "7", "O", "8", "6", "COMMA"},
		}[d.keys][a]
	}
	if !d.bot && d.far == 0 {
		if n := strings.ToLower(ebiten.GamepadName(d.pad)); strings.Contains(n, "xbox") || strings.Contains(n, "x-box") || strings.Contains(n, "microsoft") {
			return [12]string{"RT", "LT", "X", "A", "B", "Y", "LEFT STICK", "RIGHT STICK", "RB", "LB", "START", "THE AIM STICK"}[a]
		}
	}
	return [12]string{"R2", "L2", "SQUARE", "CROSS", "CIRCLE", "TRIANGLE", "L3", "R3", "R1", "L1", "START", "THE AIM STICK"}[a]
}

// tips remembers what a player has been told already.
type tips struct {
	shown map[string]int // ticks
	cur   string
	left  int
	busy  int // ticks of prompts for the obvious things
	stage sim.Stage
}

const (
	tipTicks = 3 * sim.TPS
)

// tip is the little that nobody finds out alone. key names it, so that it is told once only.
func tip(w *sim.World, p *sim.Player, d *device, told map[string]int) (key, s string) {
	b := d.button
	switch {
	case p.Dead:
		if w.Phase == sim.Night && w.OrdersOpen() {
			return "ghost", b(aFire) + ": SEND YOUR SQUAD"
		}
	case p.Burn > 20:
		return "burn", b(aDash) + ": ROLL IN THE SNOW"
	case p.Fury >= 100 && p.RageT == 0 && len(w.Zombies) > 2:
		return "rage", b(aRage) + ": RAGE!"
	case p.Riding && w.Armed():
		for _, t := range [4][2]string{{"mecha gun", b(aFire) + ": MINIGUN"}, {"mecha saw", b(aTool) + ": CHAINSAW"}, {"mecha missiles", b(aUse) + ": MISSILES"}, {"mecha out", b(aKneel) + ": GET OUT. FUEL NEVER COMES BACK"}} {
			if told[t[0]] == 0 {
				return t[0], t[1]
			}
		}
	case p.Riding:
		return "mecha day", b(aKneel) + ": GET OUT, SAVE THE FUEL"
	case w.Armed() && w.Left(p) != nil && len(w.Zombies) > 0:
		return "bait", "THEY GO FOR THE EMPTY MECHA"
	case w.Armed() && p.Next(sim.Guns) >= 0 && told["guns"] == 0:
		return "guns", choice(p, sim.Guns, b(aSwap))
	case w.Armed() && p.Next(sim.Tools) >= 0:
		return "tools", choice(p, sim.Tools, b(aSwap2))
	}
	return
}

// choice tells what the button b over a trigger does for the two weapons of hand h.
func choice(p *sim.Player, h int, b string) string {
	return b + ": " + sim.WeaponNames[p.Slots[h][0].K] + " / " + sim.WeaponNames[p.Slots[h][1].K] + "   HOLD: DROP IT"
}

var goodsNames = [5]string{sim.KWood: "A WALL", sim.KSpike: "SPIKES", sim.KParcel: "LIGHTS", sim.KPresent: "A PRESENT", sim.KShovel: "A SHOVEL"}

// think advances the advice for one player by a tick.
func (t *tips) think(w *sim.World, p *sim.Player, d *device) {
	if t.shown == nil {
		t.shown = map[string]int{}
	}
	if t.stage != w.Stage { // old news
		t.stage, t.left = w.Stage, 0
	}
	if t.left > 0 {
		t.left--
		return
	}
	t.cur = ""
	if w.Tick%30 != 0 {
		return
	}
	if k, s := tip(w, p, d, t.shown); s != "" && t.shown[k] == 0 {
		t.shown[k]++
		t.cur, t.left = s, tipTicks
	}
}

// prompt is what the button of the moment does for p; always tells whether that is worth saying even to
// those who know the game.
func prompt(w *sim.World, p *sim.Player, d *device) (s string, always bool) {
	u := d.button(aUse)
	if w.MechaNear(p) != nil {
		return d.button(aKneel) + ": GET IN", true
	}
	switch w.Offer(p) {
	case sim.DoSwap:
		if it, old := w.Swap(p); it != nil {
			return u + ": TAKE " + sim.WeaponNames[it.K] + ", LEAVE " + sim.WeaponNames[old], true
		}
	case sim.DoShovel, sim.DoLoad:
		return u + ": TAKE", false
	case sim.DoPlace:
		return u + ": PLACE", false
	case sim.DoFill:
		return u + ": FILL WITH SNOW", false
	case sim.DoThrow:
		return d.button(aFire) + " / " + u + ": THROW", true
	case sim.DoMend:
		return u + ": MEND THE TREE", false
	}
	if w.Digs(p) == sim.DoHack {
		return d.button(aFire) + ": HACK TO PIECES", false
	}
	if p.HasShovel() && w.Digs(p) != sim.DoNothing {
		return d.button(aFire) + ": SHOVEL", false
	}
	return "", false
}

const promptTicks = 6 * sim.TPS // of the obvious ones

func meter(dst *ebiten.Image, x, y, k float64, c rgb) {
	fill(dst, x-32, y, 64, 9, rgb{}, 0.7)
	fill(dst, x-30, y+2, 60*math.Min(1, k), 5, c, 1)
}

// label writes s near (x, y), further up or down (dir) if others have written there already. Friends
// who stand together and would read the same get it once.
func (g *game) label(dst *ebiten.Image, s string, x, y, size, dir float64, c rgb) {
	half := g.v.g.width(s, size)/2 + 6
	x = math.Max(half, math.Min(screenW-half, x))
	y = math.Max(hudH, math.Min(screenH-size-6, y))
	for i := 0; i < len(g.labels); i++ {
		l := &g.labels[i]
		if l.s == s && math.Hypot(l.x-x, l.y-y) < 700 { // one of them will read it aloud
			return
		}
		if math.Abs(l.x-x) < l.half+half && math.Abs(l.y-y) < (l.size+size)/2 {
			y = l.y + dir*(l.size+size)/2*1.01
			i = -1
			if y < hudH || y > screenH-size {
				return
			}
		}
	}
	g.labels = append(g.labels, label{s, x, y, half, size})
	g.v.g.writeS(dst, s, x, y, size, center, c, 1)
}

type label struct {
	s                string
	x, y, half, size float64
}

// drawAdvice writes what p should know next to p.
func (g *game) drawAdvice(dst *ebiten.Image, i int) {
	w, p, d, t := g.w, g.w.Players[i], g.devs[i], &g.tips[i]
	x, y := p.X*4, hudH+p.Y*4
	top := y - 104
	if d.far > 0 { // they read it on their own screen
		if k := p.Reloading(); k > 0 && !p.Dead {
			meter(dst, x, y-66, k, cGold)
		}
		return
	}
	line := func(s string, size float64, c rgb) { g.label(dst, s, x, top, size, -1, c); top -= size }
	if !p.Dead {
		blink := g.frame/20%2 == 0
		switch {
		case w.Dry(p) && w.Armed():
			s := "RELOAD!"
			if g.set.Hints {
				s = "WIGGLE TO RELOAD"
				if d.mouse {
					s = "R: RELOAD"
				} else if d.keys >= 0 {
					s = d.button(aReload) + ": RELOAD"
				}
			}
			line(s, 30, cGold)
			meter(dst, x, y-66, p.Reloading(), cGold)
		case p.Reloading() > 0:
			meter(dst, x, y-66, p.Reloading(), cGold)
		case p.Face > 0.5 && p.WipeT == 0 && blink:
			s := "YOU CANNOT SEE STRAIGHT!"
			if g.set.Hints {
				s = d.button(aWipe) + ": WIPE YOUR FACE"
			}
			line(s, 30, cRed)
		}
		s, always := prompt(w, p, d)
		if s != "" && (always || g.set.Hints && t.busy < promptTicks) {
			g.label(dst, s, x, y+30, 26, 1, cSnow)
		}
	}
	if g.set.Hints && t.cur != "" {
		line(t.cur, 28, cIce)
	}
}
