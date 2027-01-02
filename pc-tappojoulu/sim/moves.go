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
	climbTime = 100 // how long monsters need to reach a Santa on top of a rock
	boostNear = 15.0
	soloClimb = 45 // ticks it takes without help
)

// moves handles the buttons that are neither weapons nor building.
func (w *World) moves(p *Player, in Input, was Input) {
	for _, t := range []*int{&p.dashCD, &p.shoveCD, &p.SwingT, &p.HoT, &p.hoCD, &p.WipeT, &p.ToolT} {
		if *t > 0 {
			*t--
		}
	}
	if !p.Riding {
		w.shoulder(p, Guns, in.Next)
		w.shoulder(p, Tools, in.Next2)
	}
	p.Kneel = !p.Riding && in.Kneel && p.DashT == 0 && (p.Carry == 0 || p.HasShovel()) && !p.Up && p.stuck == 0
	if m := w.Ride(p); m != nil { // it has to go down on its knees first
		if in.Dash && !was.Dash && p.dashCD == 0 && m.Crouch == 0 && m.Boot == 0 && !m.Out {
			m.Crouch = CrouchTicks
			w.ev(EvCrouch, p.X, p.Y, p.Idx, 0)
		}
		leap := m.Crouch == 1
		m.Crouch = max(0, m.Crouch-1)
		in.Dash, was.Dash = leap, false
	}
	if in.Dash && !was.Dash && p.dashCD == 0 && !p.Kneel {
		a := p.Aim
		if p.Moving {
			a = math.Atan2(in.MY, in.MX)
		}
		p.trench = p.digging && w.Phase == Day && p.HasShovel()
		if p.trench { // a straight one
			a = math.Round(a/(math.Pi/2)) * math.Pi / 2
		}
		p.dashY, p.dashX = math.Sincos(a)
		p.DashT, p.dashCD = dashTicks, dashWait
		p.stuck = 0
		if p.Burn > 0 { // stop, drop and roll
			p.Burn = 0
		}
		if m := w.Ride(p); m != nil {
			m.Fuel -= fuelLeap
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
		hit = hit || ok && q != p && !q.Dead && w.Phase == Night // building together is hard enough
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

// swing bites, or hits with a sock full of coal, which sends them flying.
func (w *World) swing(p *Player, pressed bool) {
	s, c := math.Sincos(p.Aim)
	d, far, reach, wait := 4, 1, 15.0, swingWait
	if p.Tool() == TSock {
		d, far, reach, wait = 5, 3, 20, 26
		w.spend(p, Tools, 1)
	} else {
		p.stain(0.01)
	}
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if _, _, ok := p.before(z.X, z.Y, reach); ok && !z.Dead {
			w.aimAt(c, s)
			w.cause = ByHand
			w.hurtZombie(z, w.trapped(z, d), p.Idx, true)
			w.shove(z, c, s, far)
		}
	}
	for _, q := range w.Players {
		if _, _, ok := p.before(q.X, q.Y, 12); ok && q != p && !q.Dead && pressed {
			w.aimAt(c, s)
			q.push(c*2, s*2)
			q.pushedBy = p.Idx
			w.hurtPlayer(q, 12, p.Idx, -1)
		}
	}
	if t := p.Target(); w.gory(t) {
		w.hack(p, t)
	}
	p.actCD, p.SwingT = wait, 10
	w.ev(EvSwing, p.X, p.Y, p.Idx, bit(reach > 15))
}

// crated tells whether any part of a Santa at x, y is over a rock.
func (w *World) crated(x, y float64) bool {
	for _, c := range corners(x, y) {
		if w.Map[c] == Rock {
			return true
		}
	}
	return false
}

// climb lets p up on the rock ahead, at once if a friend kneels next to both, and down again at the edge.
func (w *World) climb(p *Player, in Input) {
	if p.Up {
		if !w.crated(p.X, p.Y) {
			p.Up = false
			p.lastCell = -1 // whatever is down there
		}
		return
	}
	x, y := p.atX, p.atY
	p.atX, p.atY = p.X, p.Y
	if !p.Moving || p.Carry > 0 && !p.HasShovel() || p.DashT > 0 {
		p.climbT = 0
		return
	}
	l := math.Hypot(in.MX, in.MY)
	c := At(p.X+in.MX/l*8, p.Y+in.MY/l*8)
	if w.Map[c] != Rock {
		p.climbT = 0
		return
	}
	for _, q := range w.Players {
		if q != p && !q.Dead && q.Kneel && math.Hypot(q.X-p.X, q.Y-p.Y) < boostNear {
			w.hop(p, c, q.Idx)
			return
		}
	}
	if p.climbT++; math.Hypot(x-p.X, y-p.Y) > 0.2 { // walking along it
		p.climbT = 0
	} else if p.climbT > soloClimb {
		w.hop(p, c, -1)
	}
}

func (w *World) hop(p *Player, c, by int) {
	p.Up, p.climbT = true, 0
	p.X, p.Y = XY(c)
	p.VX, p.VY = 0, 0
	w.ev(EvHop, p.X, p.Y, p.Idx, by)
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
