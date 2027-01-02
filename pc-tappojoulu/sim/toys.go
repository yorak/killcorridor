package sim

import "math"

// The sillier half of the arsenal: what flies about on its own once it has left the gun.

const (
	ToySaw     = iota
	ToyCookie  // a gingerbread man on his short legs
	ToyGlobe   // flies, then pulls
	ToyShell   // of the Big Festive Gun, high over everybody
	ToyMissile // of the mecha
)

type Toy struct {
	Kind         int
	X, Y, VX, VY float64
	VX0, VY0     float64 // how it set out
	Life         int     // ticks
	By           int
	N            int  // saw: what it can still take; gingerbread: bites left; fireworks: the colour
	Stuck        bool // a blade in a wall
	wait, turn   int  // gingerbread: ticks until the next bite, and which way round an obstacle
}

const (
	sawSpeed = 3.2
	sawTeeth = 14
	sawLife  = 200
	sawRest  = 15 * TPS // stuck, until it falls out

	cookies     = 2 // in a batch
	cookieLife  = 9 * TPS
	cookieSpeed = 1.15
	cookieBites = 5

	globeFly  = 28
	globeOpen = 150
	globePull = 60.0

	railCharge = 18 // ticks
	bfgCharge  = 30
)

func (w *World) launch(p *Player, kind int, v float64, life int) *Toy {
	s, c := math.Sincos(p.Aim)
	t := &Toy{Kind: kind, X: p.X, Y: p.Y, VX: c * v, VY: s * v, VX0: c, VY0: s, Life: life, By: p.Idx, N: sawTeeth}
	w.Toys = append(w.Toys, t)
	if kind == ToySaw {
		w.ev(EvRing, p.X, p.Y, p.Idx, 1)
	}
	return t
}

// Pulling tells whether t is a black hole by now.
func (t *Toy) Pulling() bool { return t.Kind == ToyGlobe && t.Life <= globeOpen }

// Charging is how far p's gun has wound up, 0..1.
func (p *Player) Charging() float64 {
	switch p.Gun() {
	case WRail:
		return min(1, float64(p.Spin)/railCharge)
	case WBfg:
		return min(1, float64(p.Spin)/bfgCharge)
	}
	return 0
}

// charge winds up p's gun for n ticks and tells when it may go off.
func (w *World) charge(p *Player, n int) bool {
	if p.Spin == 0 {
		w.ev(EvCharge, p.X, p.Y, p.Idx, p.Gun())
	}
	if p.Spin++; p.Spin < n {
		return false
	}
	p.Spin = 0
	return true
}

// rail goes through everything but rocks.
func (w *World) rail(p *Player) {
	s, c := math.Sincos(p.Aim)
	w.aimAt(c, s)
	far, last := 0.0, -1
	for ; far < 340; far += 2 {
		n := At(p.X+c*far, p.Y+s*far)
		t := w.Map[n]
		if t == Border || t == Rock && !p.Up {
			w.ev(EvSpark, p.X+c*far, p.Y+s*far, p.Idx, int(t))
			break
		}
		if n != last && far > coverReach && t >= Solid {
			if t == Yule {
				break
			}
			w.damage(n, 5*bulletDmgWall, p.Idx)
		}
		last = n
	}
	on := func(x, y float64) bool {
		dx, dy := x-p.X, y-p.Y
		along := dx*c + dy*s
		return along > 2 && along < far && math.Abs(dx*s-dy*c) < 8
	}
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if !z.Dead && on(z.X, z.Y) {
			w.cause = BySpecial
			w.hurtZombie(z, w.trapped(z, 14), p.Idx, true)
		}
	}
	for _, q := range w.Players {
		if q != p && !q.Dead && on(q.X, q.Y) {
			q.push(c*3, s*3)
			q.pushedBy = p.Idx
			w.hurtPlayer(q, 90, p.Idx, -1)
			if !q.Dead {
				w.lightCarried(q)
			}
		}
	}
	p.push(-c*1.6, -s*1.6)
	w.Events = append(w.Events, Event{Kind: EvBeam, X: p.X + c*9, Y: p.Y + s*9, X2: p.X + c*far, Y2: p.Y + s*far, Who: p.Idx})
}

// slash cuts everybody in front and beside.
func (w *World) slash(p *Player) {
	p.actCD, p.ToolT = 15, 10
	s, c := math.Sincos(p.Aim)
	w.aimAt(c, s)
	w.ev(EvSlash, p.X, p.Y, p.Idx, 0)
	w.spend(p, Tools, 1)
	in := func(x, y, reach float64) bool {
		dx, dy := x-p.X, y-p.Y
		d := math.Hypot(dx, dy)
		return d < reach && dx*c+dy*s > -0.25*d
	}
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if !z.Dead && in(z.X, z.Y, 23) {
			w.cause = ByHand
			w.hurtZombie(z, w.trapped(z, 6), p.Idx, true)
			p.stain(0.01)
		}
	}
	for _, q := range w.Players {
		if q != p && !q.Dead && in(q.X, q.Y, 15) {
			q.push(c, s)
			q.pushedBy = p.Idx
			w.hurtPlayer(q, 30, p.Idx, -1)
		}
	}
	for _, b := range w.Bundles { // lit ones go back where they came from
		if b.Kind == KParcel && b.Z == 0 && in(b.X, b.Y, 18) {
			b.vx, b.vy, b.fly, b.Z, b.by = c*2.6, s*2.6, tossTicks, 1, p.Idx
		}
	}
}

func (w *World) updateToys() {
	keep := w.Toys[:0]
	for _, t := range w.Toys {
		t.Life--
		ok := false
		switch t.Kind {
		case ToySaw:
			ok = w.spinSaw(t)
		case ToyCookie:
			ok = w.trot(t)
		case ToyGlobe:
			ok = w.swallow(t)
		case ToyShell:
			ok = w.soar(t)
		case ToyMissile:
			ok = w.seek(t)
		}
		if ok {
			keep = append(keep, t)
		}
	}
	clear(w.Toys[len(keep):])
	w.Toys = keep
}

// spinSaw moves a blade: out of one monster into the next one ahead, and into the first hard thing for good.
func (w *World) spinSaw(t *Toy) bool {
	if t.Stuck {
		return t.Life > 0 && w.Map[At(t.X+t.VX, t.Y+t.VY)] >= Solid // until somebody takes the wall away
	}
	for range 2 {
		x, y := t.X+t.VX/2, t.Y+t.VY/2
		if n := At(x, y); w.Map[n] >= Solid && w.Occ[n] == nil {
			t.Stuck, t.Life = true, sawRest
			w.ev(EvStick, x, y, t.By, int(w.Map[n]))
			return true
		}
		t.X, t.Y = x, y
		w.aimAt(t.VX, t.VY)
		for _, o := range near21[:9] {
			n := At(t.X, t.Y) + o
			if n < 0 || n >= NC {
				continue
			}
			if z := w.Occ[n]; z != nil && !z.Dead && w.Tick >= z.sawn && math.Hypot(z.X-t.X, z.Y-t.Y) < 7 {
				z.sawn = w.Tick + 14
				t.N--
				w.cause = BySpecial
				w.hurtZombie(z, w.trapped(z, 3), t.By, true)
				w.ev(EvRing, t.X, t.Y, t.By, 0)
				w.ricochet(t)
				break
			}
		}
		if t.Life < sawLife-10 {
			if q := w.santaAt(t.X, t.Y, nil); q != nil && q.DashT == 0 && !q.Up {
				q.pushedBy = t.By
				q.push(t.VX*0.4, t.VY*0.4)
				w.hurtPlayer(q, 45, t.By, -1)
				return false
			}
		}
	}
	return t.Life > 0 && t.N > 0
}

// ricochet turns a blade towards another monster, never by more than a third of a turn: it does not come back.
func (w *World) ricochet(t *Toy) {
	was := math.Atan2(t.VY, t.VX)
	a, bd := was+(w.rng.Float64()-0.5)*0.9, 75.0
	for _, z := range w.Zombies {
		dx, dy := z.X-t.X, z.Y-t.Y
		d := math.Hypot(dx, dy)
		if z.Dead || w.Tick < z.sawn || d > bd || d < 4 {
			continue
		}
		b := math.Atan2(dy, dx)
		if math.Abs(math.Remainder(b-math.Atan2(t.VY0, t.VX0), 2*math.Pi)) < 1.2 && w.Sees(t.X, t.Y, z.X, z.Y) {
			a, bd = b, d
		}
	}
	t.VY, t.VX = math.Sincos(a)
	t.VX, t.VY = t.VX*sawSpeed, t.VY*sawSpeed
}

// trot lets a gingerbread man run at the nearest monster, round whatever is in the way, and hang on to its leg.
func (w *World) trot(t *Toy) bool {
	if t.wait > 0 {
		t.wait--
	}
	var z *Zombie
	bd := 150.0
	for _, o := range w.Zombies {
		if d := math.Hypot(o.X-t.X, o.Y-t.Y); !o.Dead && d < bd {
			z, bd = o, d
		}
	}
	if z == nil { // nobody to play with
		t.VX, t.VY = t.VX*0.9, t.VY*0.9
		if t.Life > 60 {
			t.Life -= 2
		}
	} else if bd > 6 {
		a := math.Atan2(z.Y-t.Y, z.X-t.X)
		for _, o := range w.Toys { // not all at the same leg
			if dx, dy := t.X-o.X, t.Y-o.Y; o != t && o.Kind == ToyCookie && dx*dx+dy*dy < 20 {
				a += 0.5 * float64(1-2*(t.N&1))
				break
			}
		}
		clear := func(a float64) bool {
			s, c := math.Sincos(a)
			n := At(t.X+c*6, t.Y+s*6)
			return w.Map[n] < Solid || w.Occ[n] != nil
		}
		if clear(a) {
			t.turn = 0
		} else {
			if t.turn == 0 {
				t.turn = 1 - 2*w.rng.IntN(2)
			}
			for i := 1; i <= 7 && !clear(a); i++ {
				a += float64(t.turn) * 0.45
			}
		}
		t.VY, t.VX = math.Sincos(a)
		k := cookieSpeed
		if g := w.Map[At(t.X, t.Y)]; g == Water || g == Pit || g == Spike {
			k *= 0.5
		}
		t.VX, t.VY = t.VX*k, t.VY*k
	}
	if z == nil || bd > 6 {
		if n := At(t.X+t.VX, t.Y+t.VY); w.Map[n] < Solid || w.Occ[n] != nil {
			t.X, t.Y = t.X+t.VX, t.Y+t.VY
		}
	}
	if z != nil && bd < 8 && t.wait == 0 {
		t.wait = 24
		t.N--
		w.aimAt(t.VX, t.VY)
		w.cause = BySpecial
		w.ev(EvNibble, t.X, t.Y, t.By, 0)
		w.hurtZombie(z, w.trapped(z, 1), t.By, false)
	}
	if t.Life > 0 && t.N > 0 && w.Fire[At(t.X, t.Y)] == 0 {
		return true
	}
	w.ev(EvCrumble, t.X, t.Y, t.By, 0)
	return false
}

// swallow lets a snow globe fly, and then pull everybody in.
func (w *World) swallow(t *Toy) bool {
	if !t.Pulling() {
		if w.Map[At(t.X+t.VX*2, t.Y+t.VY*2)] >= Solid && w.Occ[At(t.X+t.VX*2, t.Y+t.VY*2)] == nil {
			t.VX, t.VY = 0, 0
		}
		t.X += t.VX
		t.Y += t.VY
		if t.Life == globeOpen+1 {
			w.ev(EvSuck, t.X, t.Y, t.By, 0)
		}
		return true
	}
	if t.Life%8 == 0 {
		for _, z := range append([]*Zombie(nil), w.Zombies...) {
			dx, dy := t.X-z.X, t.Y-z.Y
			d := math.Hypot(dx, dy)
			if z.Dead || d > globePull || z.Type == Boss {
				continue
			}
			z.lastBy = t.By
			if d > Cell {
				w.shove(z, dx, dy, 1+bit(z.Type == Troll))
			}
			if !z.Dead && d < 2.2*Cell { // crushed
				w.aimAt(dx+0.1, dy)
				w.cause = BySpecial
				w.hurtZombie(z, w.trapped(z, 2), t.By, true)
			}
		}
	}
	for _, q := range w.Players {
		dx, dy := t.X-q.X, t.Y-q.Y
		if d := math.Hypot(dx, dy); !q.Dead && d < globePull*0.8 && d > 1 {
			q.push(dx/d*0.1, dy/d*0.1)
			q.pushedBy = t.By
			if d < 1.5*Cell && t.Life%20 == 0 {
				w.hurtPlayer(q, 14, t.By, -1)
			}
		}
	}
	if t.Life > 0 {
		return true
	}
	w.ev(EvBurst, t.X, t.Y, t.By, 0)
	for _, z := range append([]*Zombie(nil), w.Zombies...) { // whoever it holds goes with it
		if dx, dy := z.X-t.X, z.Y-t.Y; !z.Dead && dx*dx+dy*dy < 26*26 {
			w.aimAt(dx+0.1, dy)
			w.cause = BySpecial
			w.hurtZombie(z, w.trapped(z, 10), t.By, true)
		}
	}
	return false
}

// newYear fires a whole box of fireworks: a fan of shells that go off one after the other, near and far.
func (w *World) newYear(p *Player) {
	for i := range shells {
		t := w.launch(p, ToyShell, shellSpeed, 20+i*6)
		a := p.Aim + (float64(i*5%shells)/(shells-1)-0.5)*0.75
		t.VY, t.VX = math.Sincos(a)
		t.VX, t.VY, t.N = t.VX*shellSpeed, t.VY*shellSpeed, i
	}
	w.ev(EvBfg, p.X, p.Y, p.Idx, 0)
}

const (
	shells     = 9
	shellSpeed = 2.1
)

// soar lets a shell fly over everything, and go off at the end.
func (w *World) soar(t *Toy) bool {
	t.X, t.Y = clampf(t.X+t.VX, 8, W*Cell-8), clampf(t.Y+t.VY, 8, H*Cell-8)
	if t.Life > 0 {
		return true
	}
	w.burst(t.X, t.Y, 24, 6, t.By, t.N)
	return false
}

// burst is a firework among the horde. It leaves walls and the tree alone, and only singes beards.
func (w *World) burst(x, y, r float64, dmg, by, colour int) {
	w.ev(EvFirework, x, y, by, colour+1)
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		dx, dy := z.X-x, z.Y-y
		if d := math.Hypot(dx, dy); !z.Dead && d < r {
			w.aimAt(dx+0.1, dy)
			w.cause = ByBlast
			w.hurtZombie(z, w.trapped(z, dmg), by, true)
			if !z.Dead {
				w.shove(z, dx+0.1, dy, 1)
				if w.rng.IntN(5) == 0 {
					w.burnZ(z, by)
				}
			}
		}
	}
	for _, q := range w.Players {
		dx, dy := q.X-x, q.Y-y
		if d := math.Hypot(dx, dy); !q.Dead && d < r*0.7 {
			q.push(dx/(d+1)*1.5, dy/(d+1)*1.5)
			q.pushedBy = by
			w.hurtPlayer(q, 10, by, -1)
		}
	}
}
