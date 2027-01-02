package sim

import "math"

// The sillier half of the arsenal: what flies about on its own once it has left the gun.

const (
	ToySaw = iota
	ToyGoose
	ToyGlobe // flies, then pulls
	ToyStar  // of the Big Festive Gun
)

type Toy struct {
	Kind         int
	X, Y, VX, VY float64
	Life         int // ticks
	By           int
	N            int // saw: what it can still take; goose: ticks until the next peck
}

const (
	sawSpeed  = 3.2
	sawTeeth  = 14
	gooseLife = 6 * TPS
	globeFly  = 28
	globeOpen = 150
	globePull = 60.0
	starReach = 50.0

	railCharge = 18 // ticks
	bfgCharge  = 36
)

func (w *World) launch(p *Player, kind int, v float64, life int) *Toy {
	s, c := math.Sincos(p.Aim)
	t := &Toy{Kind: kind, X: p.X, Y: p.Y, VX: c * v, VY: s * v, Life: life, By: p.Idx, N: sawTeeth}
	if kind == ToyGoose {
		t.N = 10
	}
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
		case ToyGoose:
			ok = w.peck(t)
		case ToyGlobe:
			ok = w.swallow(t)
		case ToyStar:
			ok = w.shine(t)
		}
		if ok {
			keep = append(keep, t)
		}
	}
	clear(w.Toys[len(keep):])
	w.Toys = keep
}

// spinSaw moves a blade: through monsters, off walls, into beards.
func (w *World) spinSaw(t *Toy) bool {
	for range 2 {
		hit := false
		turn := func(x, y float64, v *float64) {
			n := At(x, y)
			if k := w.Map[n]; k >= Solid && w.Occ[n] == nil {
				*v = -*v
				if !hit && (k == Wood || k == Parcel) {
					w.damage(n, 2*bulletDmgWall, t.By)
				}
				hit = true
			}
		}
		turn(t.X+t.VX/2, t.Y, &t.VX)
		turn(t.X, t.Y+t.VY/2, &t.VY)
		if hit {
			t.N--
			w.ev(EvRing, t.X, t.Y, t.By, 0)
		} else {
			t.X += t.VX / 2
			t.Y += t.VY / 2
		}
		if c := At(t.X, t.Y); w.Map[c] >= Solid && w.Occ[c] == nil { // wedged into a corner
			return false
		}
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
			}
		}
		if t.Life < 190 {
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

// peck flies a goose at the nearest monster; without one in sight any Santa will do.
func (w *World) peck(t *Toy) bool {
	tx, ty, bd := 0.0, 0.0, 190.0
	var z *Zombie
	for _, o := range w.Zombies {
		if d := math.Hypot(o.X-t.X, o.Y-t.Y); !o.Dead && d < bd {
			z, tx, ty, bd = o, o.X, o.Y, d
		}
	}
	var q *Player
	if z == nil {
		for _, o := range w.Players {
			if d := math.Hypot(o.X-t.X, o.Y-t.Y); !o.Dead && d < bd && t.Life < gooseLife-60 {
				q, tx, ty, bd = o, o.X, o.Y, d
			}
		}
	}
	if z != nil || q != nil {
		t.VX += (tx - t.X) / (bd + 1) * 0.14
		t.VY += (ty - t.Y) / (bd + 1) * 0.14
	}
	for _, o := range w.Toys { // not all into the same hole
		if dx, dy := t.X-o.X, t.Y-o.Y; o != t && o.Kind == ToyGoose && dx*dx+dy*dy < 36 {
			t.VX += dx * 0.01
			t.VY += dy * 0.01
		}
	}
	if l := math.Hypot(t.VX, t.VY); l > 1.9 {
		t.VX, t.VY = t.VX*1.9/l, t.VY*1.9/l
	}
	t.X = min(max(t.X+t.VX, 4), W*Cell-4)
	t.Y = min(max(t.Y+t.VY, 4), H*Cell-4)
	if t.N > 0 {
		t.N--
	}
	if t.N == 0 && bd < 8 {
		t.N = 19
		w.aimAt(t.VX, t.VY)
		w.ev(EvHonk, t.X, t.Y, t.By, 0)
		if z != nil {
			w.cause = BySpecial
			w.hurtZombie(z, w.trapped(z, 2), t.By, false)
		} else if q != nil {
			q.pushedBy = t.By
			w.hurtPlayer(q, 12, t.By, -1)
		}
		t.VX, t.VY = -t.VX, -t.VY
	}
	return t.Life > 0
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

// shine lets the green star drift over everybody's heads, with a bolt for whoever is near, and go off at the end.
func (w *World) shine(t *Toy) bool {
	t.X += t.VX
	t.Y += t.VY
	c := At(t.X, t.Y)
	if t.Life <= 0 || w.Map[c] >= Solid && w.Occ[c] == nil {
		w.ev(EvFirework, t.X, t.Y, t.By, 0)
		w.booms = append(w.booms, boom{At(t.X-t.VX, t.Y-t.VY), 3, 1, t.By})
		return false
	}
	if t.Life%6 > 0 {
		return true
	}
	n := 0
	bolt := func(x, y float64) {
		w.Events = append(w.Events, Event{Kind: EvZap, X: t.X, Y: t.Y, X2: x, Y2: y, Who: t.By, N: 3})
	}
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if z.Dead || n == 10 || math.Hypot(z.X-t.X, z.Y-t.Y) > starReach {
			continue
		}
		n++
		bolt(z.X, z.Y)
		w.aimAt(z.X-t.X+0.1, z.Y-t.Y)
		w.cause = BySpecial
		w.hurtZombie(z, w.trapped(z, 3), t.By, true)
	}
	for _, q := range w.Players {
		if !q.Dead && t.Life < 100 && t.Life%18 == 0 && math.Hypot(q.X-t.X, q.Y-t.Y) < starReach/2 {
			bolt(q.X, q.Y)
			q.pushedBy = t.By
			w.hurtPlayer(q, 20, t.By, -1)
		}
	}
	return true
}
