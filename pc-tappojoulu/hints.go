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
	aReady
	aReload
)

// button is what the thing to press for a is called on this device.
func (d *device) button(a action) string {
	if d.keys >= 0 {
		return [3][11]string{
			{"SPACE", "X", "E", "SHIFT", "F", "C", "Z", "V", "1", "TAB", "R"},
			{"R.CTRL", "HOME", "R.SHIFT", "END", "PGDN", "PGUP", "BACKSPACE", "NUM 9", "INS", "DEL", "NUM +"},
			{"B", "Y", "H", "N", "M", "U", "T", "7", "O", "6", "COMMA"},
		}[d.keys][a]
	}
	if !d.bot && d.far == 0 {
		if n := strings.ToLower(ebiten.GamepadName(d.pad)); strings.Contains(n, "xbox") || strings.Contains(n, "x-box") || strings.Contains(n, "microsoft") {
			return [11]string{"RT", "LT", "X", "A", "B", "Y", "LEFT STICK", "RIGHT STICK", "RB", "START", "THE AIM STICK"}[a]
		}
	}
	return [11]string{"R2", "L2", "SQUARE", "CROSS", "CIRCLE", "TRIANGLE", "L3", "R3", "R1", "START", "THE AIM STICK"}[a]
}

// tips remembers what a player has been told already.
type tips struct {
	shown map[string]int // ticks
	cur   string
	left  int
	busy  int // ticks of prompts for the obvious things
}

const (
	tipTicks = 5 * sim.TPS
	tipTimes = 2
)

// tip chooses the most useful advice for p right now. key names it, so that nobody hears it for ever.
func tip(w *sim.World, p *sim.Player, d *device) (key, s string) {
	b := d.button
	if p.Dead {
		if w.Phase == sim.Night && w.OrdersOpen() {
			return "ghost", "YOU LEAD THE HORDE NOW: " + b(aFire) + " SENDS YOUR SQUAD THERE"
		}
		return
	}
	near, close := 0, 0
	for _, z := range w.Zombies {
		if l := math.Hypot(z.X-p.X, z.Y-p.Y); l < 18 {
			close++
		} else if l < 90 {
			near++
		}
	}
	switch {
	case p.Burn > 20:
		return "burn", b(aDash) + ": ROLL IN THE SNOW, THAT PUTS THE FIRE OUT"
	case p.Fury >= 100 && p.RageT == 0 && near+close > 2:
		return "rage", b(aRage) + ": YOU ARE ANGRY ENOUGH FOR A RAGE!"
	case close > 1:
		return "dash", b(aDash) + ": DASH THROUGH THEM"
	case near > 5 && p.Tool() == sim.TBaubles && p.Grenades > 0:
		return "bauble", b(aTool) + ": THROW AN EXPLODING BAUBLE"
	case near > 5 && !p.Kneel:
		return "kneel", b(aKneel) + ": KNEEL TO SHOOT STRAIGHT"
	case w.Phase == sim.Night && w.TreeHurt > 0:
		return "ho", b(aHo) + ": A HEARTY HO HO HO LURES THEM OFF THE TREE"
	}
	if w.Phase != sim.Day {
		return
	}
	for _, q := range w.Players {
		if q != p && !q.Dead && math.Hypot(q.X-p.X, q.Y-p.Y) < 24 && w.Map[p.Target()] == sim.Rock {
			return "boost", b(aKneel) + ": KNEEL BY A ROCK AND A FRIEND CAN CLIMB IT OVER YOU"
		}
	}
	if !p.HasShovel() && w.Stage < sim.StageGifts {
		return "shovel", "FETCH A SHOVEL FROM THE SLEIGH"
	}
	if p.Carry > 0 {
		switch uint8(p.Carry - 1) {
		case sim.KSpike:
			return "spike", "SPIKES GO INTO A PIT"
		case sim.KWood:
			return "wood", "WALL THE TREE IN, BUT LEAVE ONE WAY: OVER THE SPIKES"
		case sim.KParcel:
			return "light", "HANG THEM ON A SPRUCE OR A WALL: THE HORDE GATHERS THERE, AND BOOM"
		}
	}
	switch w.Stage {
	case sim.StageDig:
		return "trench", "HOLD " + b(aUse) + " AND PRESS " + b(aDash) + " TO DIG A TRENCH"
	case sim.StageGifts:
		return "gift", "WALK OVER A PRESENT TO OPEN IT"
	}
	if w.Stock > 0 {
		return "fetch" + string(rune('0'+w.Stage)), "FETCH " + goodsNames[w.Stage.Goods()] + " FROM THE SLEIGH"
	}
	return "ready", b(aReady) + ": READY FOR WHAT COMES NEXT"
}

var goodsNames = [3]string{sim.KWood: "PALISADES", sim.KSpike: "SPIKES", sim.KParcel: "LIGHTS"}

// think advances the advice for one player by a tick.
func (t *tips) think(w *sim.World, p *sim.Player, d *device) {
	if t.shown == nil {
		t.shown = map[string]int{}
	}
	if t.left > 0 {
		t.left--
		return
	}
	t.cur = ""
	if w.Tick%30 != 0 {
		return
	}
	if k, s := tip(w, p, d); s != "" && t.shown[k] < tipTimes {
		t.shown[k]++
		t.cur, t.left = s, tipTicks
	}
}

// prompt is what the use button does for p at the moment; always tells whether that is worth saying
// even to those who know the game.
func prompt(w *sim.World, p *sim.Player, d *device) (s string, always bool) {
	u := d.button(aUse)
	do := w.Offer(p)
	switch do {
	case sim.DoShovel:
		return u + ": TAKE A SHOVEL", true
	case sim.DoLoad:
		return u + ": TAKE " + goodsNames[w.Stage.Goods()], true
	case sim.DoReturn:
		return u + ": PUT BACK", false
	case sim.DoPlace:
		return u + ": PLACE", false
	case sim.DoTake:
		return u + ": PICK UP", false
	case sim.DoWeapon:
		k := w.DropNear(p).K
		if it := p.Slots[hand(k)]; it[0].K >= 0 && it[1].K >= 0 {
			return u + ": " + sim.WeaponNames[k] + " FOR " + sim.WeaponNames[p.In(hand(k)).K], true
		}
		return u + ": TAKE " + sim.WeaponNames[k], true
	case sim.DoDig:
		return u + ": DIG", false
	case sim.DoBreak:
		return u + ": BREAK", false
	case sim.DoFill:
		return "HOLD " + u + ": FILL IN", false
	case sim.DoMend:
		return u + ": MEND THE TREE", true
	}
	return "", false
}

func hand(k int) int {
	if k >= sim.TShovel {
		return sim.Tools
	}
	return sim.Guns
}

const promptTicks = 25 * sim.TPS // of the obvious ones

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
		if math.Abs(l.x-x) < l.half+half && math.Abs(l.y-y) < (l.size+size)/2 {
			if l.s == s {
				return
			}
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
		if k := max(p.Reloading(), p.Filling()); k > 0 && !p.Dead {
			meter(dst, x, y-66, k, cGold)
		}
		return
	}
	line := func(s string, size float64, c rgb) { g.label(dst, s, x, top, size, -1, c); top -= size }
	if !p.Dead {
		blink := g.frame/20%2 == 0
		switch {
		case w.Dry(p) && w.Phase == sim.Night:
			s := "RELOAD!"
			if g.set.Hints {
				s = "WIGGLE THE AIM STICK TO RELOAD"
				if d.mouse {
					s = "R, OR SHAKE THE MOUSE, TO RELOAD"
				} else if d.keys >= 0 {
					s = d.button(aReload) + " TO RELOAD"
				}
			}
			line(s, 30, cGold)
			meter(dst, x, y-66, p.Reloading(), cGold)
		case p.Reloading() > 0:
			meter(dst, x, y-66, p.Reloading(), cGold)
		case p.Face > 0.5 && p.WipeT == 0 && blink:
			s := "YOU CANNOT SEE STRAIGHT!"
			if g.set.Hints {
				s = d.button(aWipe) + ": WIPE THE BLOOD OFF YOUR FACE"
			}
			line(s, 30, cRed)
		}
		if k := p.Filling(); k > 0 {
			meter(dst, x, y-66, k, cIce)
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
