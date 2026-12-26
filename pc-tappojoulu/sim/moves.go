package sim

import "math"

// Body language: dash, shove, kneel, climb, shovel, laughing and wiping one's face.

const (
	dashTicks = 11
	dashSpeed = 3.3
	dashWait  = 48
	shoveWait = 34
	swingWait = 22
	hoTicks   = 4 * TPS
	hoWait    = 10 * TPS
	hoReach   = 120.0
	wipeTicks = 36
	climbTime = 100 // how long monsters need to reach a Santa on top of a crate
	boostNear = 15.0
)

// moves handles the buttons that are neither weapons nor building.
func (w *World) moves(p *Player, in Input, was Input) {
	for _, t := range []*int{&p.dashCD, &p.shoveCD, &p.SwingT, &p.HoT, &p.hoCD, &p.WipeT, &p.ToolT} {
		if *t > 0 {
			*t--
		}
	}
	w.shoulder(p, Guns, in.Next)
	w.shoulder(p, Tools, in.Next2)
	p.Kneel = in.Kneel && p.DashT == 0 && p.Carry == 0 && !p.Up && p.stuck == 0
	if in.Dash && !was.Dash && p.dashCD == 0 && !p.Kneel {
		a := p.Aim
		if p.Moving {
			a = math.Atan2(in.MY, in.MX)
		}
		p.dashY, p.dashX = math.Sincos(a)
		p.DashT, p.dashCD = dashTicks, dashWait
		p.stuck = 0
		if p.Burn > 0 { // stop, drop and roll
			p.Burn = 0
		}
		w.ev(EvDash, p.X, p.Y, p.Idx, 0)
	}
	if in.Ho && !was.Ho && p.hoCD == 0 {
		p.HoT, p.hoCD = hoTicks, hoWait
		w.ev(EvHo, p.X, p.Y, p.Idx, w.rng.IntN(4))
	}
	if in.Wipe && !was.Wipe && p.WipeT == 0 {
		p.WipeT = wipeTicks
		w.ev(EvWipe, p.X, p.Y, p.Idx, 0)
	}
	if p.WipeT == 1 {
		p.Face = 0
		p.Blood = max(0, p.Blood-0.1)
	}
}

// before tells whether x, y is within reach of p's hands, and in which direction.
func (p *Player) before(x, y, reach float64) (dx, dy float64, ok bool) {
	dx, dy = x-p.X, y-p.Y
	d := math.Hypot(dx, dy)
	if d > reach || d < 0.1 {
		return 1, 0, d <= reach
	}
	dx, dy = dx/d, dy/d
	s, c := math.Sincos(p.Aim)
	return dx, dy, dx*c+dy*s > 0.3
}

// tackle ends a dash into somebody with a shove.
func (w *World) tackle(p *Player) {
	if p.shoveCD > 0 {
		return
	}
	aim := p.Aim
	p.Aim = math.Atan2(p.dashY, p.dashX)
	defer func() { p.Aim = aim }()
	hit := false
	for _, z := range w.Zombies {
		_, _, ok := p.before(z.X, z.Y, 13)
		hit = hit || ok && !z.Dead
	}
	for _, q := range w.Players {
		_, _, ok := p.before(q.X, q.Y, 13)
		hit = hit || ok && q != p && !q.Dead
	}
	for _, b := range w.Bundles {
		_, _, ok := p.before(b.X, b.Y, 13)
		hit = hit || ok && b.Fuse > 0 && b.fly == 0
	}
	if hit {
		w.shoveAll(p)
		p.DashT = min(p.DashT, 1)
	}
}

// shoveAll pushes away whoever stands in front, friend or foe. Mind the pit.
func (w *World) shoveAll(p *Player) {
	p.shoveCD, p.SwingT = shoveWait, 8
	w.ev(EvShove, p.X, p.Y, p.Idx, 0)
	s, c := math.Sincos(p.Aim)
	for _, z := range w.Zombies {
		if _, _, ok := p.before(z.X, z.Y, 17); ok && !z.Dead {
			z.lastBy = p.Idx
			w.shove(z, c, s, 3)
			if !z.Dead {
				z.t += 14 // off balance
				z.tt = max(z.tt, z.t)
			}
		}
	}
	for _, q := range w.Players {
		if _, _, ok := p.before(q.X, q.Y, 16); ok && q != p && !q.Dead {
			q.push(c*3.6, s*3.6)
			q.pushedBy = p.Idx
		}
	}
	for _, b := range w.Bundles { // parcels can be kicked, lit ones too
		if _, _, ok := p.before(b.X, b.Y, 15); ok && b.Kind == KParcel && b.Z == 0 {
			b.vx, b.vy, b.fly, b.Z, b.by = c*2.3, s*2.3, tossTicks, 1, p.Idx
		}
	}
}

// swing hits with the shovel. By day, with nobody in the way, it digs.
func (w *World) swing(p *Player, pressed bool) {
	hit := false
	s, c := math.Sincos(p.Aim)
	for _, z := range w.Zombies {
		if _, _, ok := p.before(z.X, z.Y, 15); ok && !z.Dead {
			hit = true
			w.aimAt(c, s)
			w.cause = ByHand
			w.hurtZombie(z, w.trapped(z, 4), p.Idx, true)
			w.shove(z, c, s, 1)
		}
	}
	for _, q := range w.Players {
		if _, _, ok := p.before(q.X, q.Y, 12); ok && q != p && !q.Dead && pressed {
			hit = true
			w.aimAt(c, s)
			q.push(c*2, s*2)
			q.pushedBy = p.Idx
			w.hurtPlayer(q, 12, p.Idx, -1)
		}
	}
	if !hit && w.Phase == Day {
		if t := w.Map[p.Target()]; t < Solid && t != Spike || t == Rock || t == Tree {
			p.SwingT = 8
			w.dig(p, pressed)
		}
		return
	}
	p.actCD, p.SwingT = swingWait, 10
	w.ev(EvSwing, p.X, p.Y, p.Idx, 0)
}

// crated tells whether any part of a Santa at x, y is over a crate.
func (w *World) crated(x, y float64) bool {
	for _, c := range corners(x, y) {
		if w.Map[c] == Wood {
			return true
		}
	}
	return false
}

// climb lets p up on the crate ahead if a friend kneels next to both, and down again at the edge.
func (w *World) climb(p *Player, in Input) {
	if p.Up {
		if !w.crated(p.X, p.Y) {
			p.Up = false
			p.lastCell = -1 // whatever is down there
		}
		return
	}
	if !p.Moving || p.Carry > 0 || p.DashT > 0 {
		return
	}
	l := math.Hypot(in.MX, in.MY)
	c := At(p.X+in.MX/l*8, p.Y+in.MY/l*8)
	if w.Map[c] != Wood {
		return
	}
	for _, q := range w.Players {
		if q != p && !q.Dead && q.Kneel && math.Hypot(q.X-p.X, q.Y-p.Y) < boostNear {
			p.Up = true
			p.X, p.Y = XY(c)
			p.VX, p.VY = 0, 0
			w.ev(EvHop, p.X, p.Y, p.Idx, q.Idx)
			return
		}
	}
}

// spread is how far off a bullet may go, in radians either way.
func (p *Player) spread() float64 {
	if p.Kneel {
		return 0.05 * p.Face
	}
	a := 0.12 * p.Face
	if p.Moving {
		a += 0.035
	}
	return a
}

// lured tells whether z has heard a Santa laugh nearby.
func (w *World) lured(z *Zombie) bool {
	for _, p := range w.Players {
		if p.HoT > 0 && !p.Dead && math.Hypot(p.X-z.X, p.Y-z.Y) < hoReach {
			return true
		}
	}
	return false
}
