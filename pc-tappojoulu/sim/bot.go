package sim

import "math"

// Bot plays one Santa for the demo mode and the balance tests.
type Bot struct {
	goal  int
	field Field
	age   int
	tap   bool
	spot  int
}

func (b *Bot) walkTo(w *World, p *Player, goal int, in *Input) (there bool) {
	c := At(p.X, p.Y)
	if b.age--; b.goal != goal || b.age <= 0 {
		b.goal, b.age = goal, 30
		w.careful = true
		w.solve(&b.field, []int{goal})
		w.careful = false
	}
	if c == goal {
		return true
	}
	n := w.downhill(&b.field, c, 0)
	if n < 0 {
		return true
	}
	x, y := XY(n)
	if w.Map[n] >= Solid {
		in.Use = w.Phase == Day && p.Carry == 0 // dig through
		in.AX, in.AY = x-p.X, y-p.Y
		return false
	}
	in.MX, in.MY = x-p.X, y-p.Y
	return false
}

func (b *Bot) press() bool { b.tap = !b.tap; return b.tap }

// Think returns the bot's input for the next tick.
func (b *Bot) Think(w *World, p *Player) (in Input) {
	in.Assist = 0.12
	switch {
	case p.Dead:
		b.haunt(w, p, &in)
	case w.Phase == Day:
		b.build(w, p, &in)
	default:
		b.fight(w, p, &in)
	}
	return
}

func (b *Bot) haunt(w *World, p *Player, in *Input) {
	// Flank: send the squad to the far side of the living, then let it loose.
	var t *Player
	for _, q := range w.Players {
		if !q.Dead {
			t = q
		}
	}
	if t == nil || w.Phase != Night {
		return
	}
	a := float64(w.Tick/400+p.Idx)*2.1 + 1
	gx := clampf(t.X+math.Cos(a)*90, 20, W*Cell-20)
	gy := clampf(t.Y+math.Sin(a)*70, 20, H*Cell-20)
	if math.Hypot(gx-p.X, gy-p.Y) > 6 {
		in.MX, in.MY = gx-p.X, gy-p.Y
	} else {
		in.Fire = w.Tick%200 == 0
	}
}

func (b *Bot) build(w *World, p *Player, in *Input) {
	if p.CarryFuse > 0 {
		in.Fire = b.press()
		return
	}
	if p.Carry > 0 {
		// Line the horde's route with crates, put spikes and parcels on it.
		k := uint8(p.Carry - 1)
		if b.spot <= 0 || !w.CanPlace(k, b.spot) {
			b.spot = b.pick(w, p, k)
		}
		if b.spot <= 0 {
			in.Fire = b.press()
			return
		}
		x, y := XY(b.spot)
		if math.Hypot(x-p.X, y-p.Y) < 13 {
			in.AX, in.AY = x-p.X, y-p.Y
			in.Use = b.press()
			if w.Tick%50 > 40 {
				in.MX, in.MY = p.X-x, 3
			}
			return
		}
		b.walkTo(w, p, b.spot, in)
		return
	}
	var best *Bundle
	bd := math.Inf(1)
	for i, l := range w.Bundles {
		d := math.Hypot(l.X-p.X, l.Y-p.Y) + float64((i+p.Idx)%len(w.Players))*40
		if l.Z == 0 && l.Fuse == 0 && d < bd {
			best, bd = l, d
		}
	}
	if best != nil {
		if b.walkTo(w, p, At(best.X, best.Y), in) || math.Hypot(best.X-p.X, best.Y-p.Y) < 9 {
			in.Use = b.press()
		}
		return
	}
	if w.SleighTicks() > 0 { // dig pits on the route
		for i, c := range w.Route {
			if (i+p.Idx)%5 == 0 && w.Map[c] == Snow {
				x, y := XY(c)
				d := math.Hypot(x-p.X, y-p.Y)
				if d > 40 && d < 120 {
					b.spot = c
				}
			}
		}
		if b.spot > 0 && w.Map[b.spot] == Snow {
			x, y := XY(b.spot)
			if math.Hypot(x-p.X, y-p.Y) < 12 {
				in.AX, in.AY = x-p.X, y-p.Y
				in.Use = true
			} else {
				b.walkTo(w, p, b.spot, in)
			}
		}
		return
	}
	if !w.Sleigh.On && len(w.Bundles) == 0 {
		in.Ready = !p.Ready && b.press()
	}
	b.walkTo(w, p, C(W/2-4+p.Idx*2, H/2), in)
}

func (b *Bot) pick(w *World, p *Player, k uint8) int {
	best, bd := 0, math.Inf(1)
	try := func(c int) {
		if c <= 0 || c >= NC || !w.CanPlace(k, c) {
			return
		}
		x, y := XY(c)
		dc := math.Abs(math.Hypot(x-W*Cell/2, y-H*Cell/2) - 60)
		if d := math.Hypot(x-p.X, y-p.Y) + dc; d < bd {
			best, bd = c, d
		}
	}
	on := map[int]bool{}
	for _, c := range w.Route {
		on[c] = true
	}
	for _, c := range w.Route {
		if k == KWood {
			for _, o := range nb4 {
				if !on[c+o] {
					try(c + o)
				}
			}
		} else {
			try(c)
		}
	}
	if best == 0 && k == KSpike {
		for c := range NC {
			try(c)
		}
	}
	return best
}

func (b *Bot) fight(w *World, p *Player, in *Input) {
	var t *Zombie
	near, bd := 0, math.Inf(1)
	var fx, fy float64
	for _, z := range w.Zombies {
		dx, dy := z.X-p.X, z.Y-p.Y
		d := math.Hypot(dx, dy)
		if d < 30 {
			near++
			fx -= dx / (d + 1)
			fy -= dy / (d + 1)
		}
		if d < bd && w.Sees(p.X, p.Y, z.X, z.Y) {
			t, bd = z, d
		}
	}
	if near > 0 {
		in.MX, in.MY = fx, fy
	} else if math.Hypot(p.X-W*Cell/2, p.Y-H*Cell/2) > 60 {
		b.walkTo(w, p, C(W/2-4+p.Idx*2, H/2), in)
	}
	if p.CarryFuse > 0 {
		in.Fire = b.press()
		return
	}
	if t == nil {
		return
	}
	in.AX, in.AY = t.X-p.X, t.Y-p.Y
	for _, q := range w.Players { // hold fire when a friend is in the way
		if q == p || q.Dead {
			continue
		}
		along := ((q.X-p.X)*in.AX + (q.Y-p.Y)*in.AY) / bd
		if along > 0 && along < 160 && math.Hypot(q.X-p.X-in.AX/bd*along, q.Y-p.Y-in.AY/bd*along) < 8 {
			return
		}
	}
	in.Fire = bd < 150 && !(p.Heat > 85) || p.Carry > 0 && b.press()
	in.Grenade = near >= 4 && bd > 18 && w.Tick%40 == 0
	in.Rage = near >= 2 && b.press()
}
