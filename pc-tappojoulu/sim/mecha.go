package sim

import "math"

// The Santa mecha. Santa drops one for every fifth night. It is nobody's: whoever stands next to it gets in, and
// out again, with the same button. Its fuel never comes back. While it stands empty the horde goes for it as it does
// for the tree, whichever is closer, and when it breaks it takes everybody around with it.
type Mecha struct {
	X, Y, Aim float64
	Z         float64 // height over the ground while it comes down
	HP, Fuel  int
	Pilot     int // index of the Santa inside, or -1
	By        int // who sat in it last, or -1
	Doom      int // ticks to the explosion, once it is broken
	Walk      float64
	VX, VY    float64 // what it weighs it keeps
	Turn      float64 // of the torso, radians a tick
	Hull      float64 // where the legs point
	SX, SY    float64 // how far the torso swings out over the legs
	Boot      int     // ticks until it has started up
	Crouch    int     // ticks until it leaps
	Out       bool    // stopping, to let the pilot out
	Heat      int     // ticks until the next missiles

	cell  int // where it stands while empty
	under uint8
}

const (
	MechaEvery = 5 // nights
	MechaHP    = 420
	MechaFuel  = 3600
	MechaHeat  = 200 // ticks between two salvos

	fuelStep    = 1 // for a tick of walking
	fuelShot    = 2
	fuelSaw     = 1 // for a tick
	fuelSalvo   = 90
	fuelLeap    = 30
	doomTicks   = 75
	mechaReach  = 17.0
	mechaSpin   = 24
	missiles    = 6
	missileLife = 150

	// How it handles. It takes a second to get up to speed, half of one to stop, and more than one to turn right round.
	mechaSpeed  = 1.25
	mechaPull   = 0.021 // of the engine, a tick
	mechaBrake  = 0.036
	mechaTurn   = 0.058 // of the torso, at most
	mechaTwist  = 0.0042
	mechaHull   = 0.06 // of the legs
	mechaRam    = 0.55 // the speed from which it runs over people
	BootTicks   = 50
	CrouchTicks = 16
)

// MechaNight tells whether Santa drops a mecha on the day before night n.
func MechaNight(n int) bool { return n%MechaEvery == 0 }

// Empty tells whether there is no fuel left.
func (m *Mecha) Empty() bool { return m.Fuel <= 0 }

// Ride is the mecha p sits in, or nil.
func (w *World) Ride(p *Player) *Mecha {
	if p.Riding {
		for _, m := range w.Mechas {
			if m.Pilot == p.Idx {
				return m
			}
		}
	}
	return nil
}

// MechaNear is the closest one that p could get into, or nil.
func (w *World) MechaNear(p *Player) (best *Mecha) {
	bd := mechaReach
	if p.Dead || p.Riding || p.LiftT > 0 || p.CarryFuse > 0 || p.Up {
		return nil
	}
	for _, m := range w.Mechas {
		if d := math.Hypot(m.X-p.X, m.Y-p.Y); m.Pilot < 0 && m.Z == 0 && m.Doom == 0 && !m.Empty() && d < bd {
			best, bd = m, d
		}
	}
	return
}

// Left is the empty mecha that p has climbed out of, or nil.
func (w *World) Left(p *Player) *Mecha {
	for _, m := range w.Mechas {
		if m.Pilot < 0 && m.By == p.Idx && m.Doom == 0 && !p.Riding {
			return m
		}
	}
	return nil
}

// dropMecha lets one down by parachute, close to the tree.
func (w *World) dropMecha() {
	side := 1 - 2*w.rng.IntN(2)
	w.addMecha(C(W/2+side*(6+w.rng.IntN(5)), H/2-3+w.rng.IntN(5)), 150)
}

// GiveMecha puts one next to the tree: for filming and for tools/arsenal.
func (w *World) GiveMecha() { w.addMecha(C(W/2+6, H/2), 0) }

// Seat puts p into a new one, for filming.
func (w *World) Seat(p *Player) { w.board(p, w.addMecha(At(p.X, p.Y), 0)) }

func (w *World) addMecha(c int, z float64) *Mecha {
	m := &Mecha{Z: z, HP: MechaHP, Fuel: MechaFuel, Pilot: -1, By: -1, Aim: math.Pi / 2, Hull: math.Pi / 2, cell: -1}
	m.X, m.Y = XY(w.openNear(c, w.parkable))
	w.Mechas = append(w.Mechas, m)
	if z == 0 {
		w.moor(m)
	}
	return m
}

// parkable tells whether an empty mecha can stand in c.
func (w *World) parkable(c int) bool {
	return w.Map[c] < Solid && w.Map[c] != Spawn && w.Occ[c] == nil && w.pbox[c] == 0 && w.bundleAt(c) == nil && !w.berthed(c) && !w.Naughty(c)
}

// moor makes m a thing on the map.
func (w *World) moor(m *Mecha) {
	m.cell = w.openNear(At(m.X, m.Y), w.parkable)
	m.X, m.Y = XY(m.cell)
	m.under = w.Map[m.cell]
	w.Map[m.cell], w.HP[m.cell], w.Fire[m.cell], w.dirty = Hulk, 1, 0, true
}

// unmoor takes it off the map again.
func (w *World) unmoor(m *Mecha) {
	if m.cell >= 0 && w.Map[m.cell] == Hulk {
		w.Map[m.cell], w.HP[m.cell], w.dirty = m.under, 0, true
		if m.under == Spike {
			w.HP[m.cell] = 1
		}
	}
	m.cell = -1
}

func (w *World) mechaAt(c int) *Mecha {
	for _, m := range w.Mechas {
		if m.cell == c {
			return m
		}
	}
	return nil
}

// board puts p into m.
func (w *World) board(p *Player, m *Mecha) {
	w.tossShovel(p)
	w.dropCarry(p)
	w.unmoor(m)
	n := 1 + bit(m.By < 0)
	m.Pilot, m.By, m.Boot, m.Crouch, m.Out = p.Idx, p.Idx, BootTicks, 0, false
	m.VX, m.VY, m.Turn = 0, 0, 0
	p.Aim = m.Aim
	p.Riding, p.X, p.Y = true, m.X, m.Y
	p.VX, p.VY, p.Burn, p.DashT, p.Kneel, p.Spin, p.SickT, p.stuck = 0, 0, 0, 0, false, 0, 0, 0
	p.lastCell = -1
	p.fireLock = true
	w.setBox(p)
	w.ev(EvBoard, p.X, p.Y, p.Idx, n)
}

// alight lets p climb out of m, which stays where it is.
func (w *World) alight(p *Player, m *Mecha) {
	m.X, m.Y, m.Aim, m.Pilot = p.X, p.Y, p.Aim, -1
	m.VX, m.VY, m.Turn, m.Crouch, m.Out = 0, 0, 0, 0, false
	p.Riding, p.Spin, p.DashT = false, 0, 0
	p.fireLock = true
	w.clearBox(p)
	w.moor(m)
	p.X, p.Y = XY(w.openNear(m.cell, func(c int) bool {
		return w.Map[c] < Solid && w.Map[c] != Spike && w.Occ[c] == nil && w.pbox[c] == 0 && !w.Naughty(c)
	}))
	p.fineX, p.fineY = p.X, p.Y
	p.lastCell = At(p.X, p.Y)
	w.setBox(p)
	w.ev(EvBoard, p.X, p.Y, p.Idx, 0)
}

// wreck hurts m. When it breaks it throws its pilot out, and a moment later it blows up.
func (w *World) wreck(m *Mecha, dmg, by int) {
	if m.Doom > 0 || m.Z > 0 {
		return
	}
	m.HP -= dmg
	w.ev(EvClank, m.X, m.Y, max(0, m.Pilot), dmg)
	if m.HP > 0 {
		return
	}
	m.HP, m.Doom = 0, doomTicks
	w.ev(EvDoom, m.X, m.Y, max(0, m.Pilot), 0)
	if m.Pilot < 0 {
		return
	}
	p := w.Players[m.Pilot]
	w.alight(p, m)
	a, most := 0.0, math.Inf(-1) // and off he goes, where there are the fewest of them
	for i := range 16 {
		s, c := math.Sincos(float64(i) * math.Pi / 8)
		v := 0.0
		for d := 8.0; d <= 48; d += 8 {
			n := At(p.X+c*d, p.Y+s*d)
			if t := w.Map[n]; t >= Solid || w.Occ[n] != nil {
				v -= 6
				break
			} else if t == Spike && d > 40 {
				v -= 4
			}
		}
		for _, z := range w.Zombies {
			if math.Hypot(z.X-p.X-c*44, z.Y-p.Y-s*44) < 24 {
				v--
			}
		}
		if v > most {
			a, most = float64(i)*math.Pi/8, v
		}
	}
	p.dashY, p.dashX = math.Sincos(a)
	p.DashT, p.safe, p.shoveCD, p.trench = 15, 60, 20, false
}

func (w *World) updateMechas() {
	keep := w.Mechas[:0]
	for _, m := range w.Mechas {
		if m.Z > 0 {
			if m.Z -= 1.1; m.Z <= 0 {
				m.Z = 0
				w.moor(m)
				w.ev(EvStomp, m.X, m.Y, 0, 1)
			}
		}
		if m.Heat > 0 {
			m.Heat--
		}
		if m.Boot > 0 {
			m.Boot--
		}
		m.SX, m.SY = m.SX*0.9, m.SY*0.9
		if m.Pilot >= 0 {
			p := w.Players[m.Pilot]
			m.X, m.Y, m.Aim = p.X, p.Y, p.Aim
		} else if m.Z == 0 && m.Doom == 0 && w.Map[m.cell] != Hulk { // something has taken its place
			w.moor(m)
		}
		if m.Doom > 0 {
			if m.Doom--; m.Doom == 0 {
				w.unmoor(m)
				w.booms = append(w.booms, boom{At(m.X, m.Y), 3, 1, m.By})
				for i := range 8 { // and the rest of the missiles
					a := float64(i) * math.Pi / 4
					w.Toys = append(w.Toys, &Toy{Kind: ToyShell, X: m.X, Y: m.Y, VX: 1.5 * math.Cos(a), VY: 1.5 * math.Sin(a), Life: 6 + w.rng.IntN(13), By: m.By, N: i})
				}
				w.ev(EvWreck, m.X, m.Y, 0, 0)
				continue
			}
		}
		keep = append(keep, m)
	}
	clear(w.Mechas[len(keep):])
	w.Mechas = keep
}

// drive is what the buttons do in there. It tells whether p is still inside.
func (w *World) drive(p *Player, m *Mecha, in, was Input) bool {
	if in.Kneel && !was.Kneel && m.Boot == 0 {
		m.Out = true
	}
	if m.Out && p.DashT == 0 && math.Hypot(m.VX, m.VY) < 0.2 {
		w.alight(p, m)
		return false
	}
	armed := w.Armed() && m.Boot == 0 && !m.Out
	if p.Moving && p.DashT == 0 && !m.Out && m.Boot == 0 {
		m.Fuel -= fuelStep
	}
	if in.Fire && !p.fireLock && armed {
		if p.Spin = min(p.Spin+1, mechaSpin); p.Spin == 1 {
			w.ev(EvSpin, p.X, p.Y, p.Idx, 0)
		}
		if p.Spin == mechaSpin && p.fireCD == 0 {
			p.fireCD, p.ShotT = 3, 4
			m.Fuel -= fuelShot
			s, c := math.Sincos(p.Aim)
			m.kick(-c*0.03, -s*0.03)
			w.cannon(p, in.Assist)
		}
	} else if p.Spin > 0 {
		p.Spin--
	}
	if in.Alt && armed {
		m.Fuel -= fuelSaw
		if p.ToolT = 5; p.actCD == 0 {
			p.actCD = 4
			w.bigSaw(p)
		}
	}
	if in.Use && !was.Use && armed {
		if m.Heat > 0 {
			w.ev(EvDeny, p.X, p.Y, p.Idx, 0)
		} else {
			m.Heat = MechaHeat
			m.Fuel -= fuelSalvo
			s, c := math.Sincos(p.Aim)
			m.kick(-c*0.45, -s*0.45)
			w.salvo(p)
		}
	}
	if m.Fuel > 0 {
		return true
	}
	if m.Fuel = 0; !m.Out {
		m.Out = true
		w.ev(EvEmpty, p.X, p.Y, p.Idx, -1)
	}
	return true
}

// kick changes the speed of m. The torso gives way the other way.
func (m *Mecha) kick(vx, vy float64) {
	m.VX, m.VY = m.VX+vx, m.VY+vy
	m.SX, m.SY = clampf(m.SX-vx*7, -3.5, 3.5), clampf(m.SY-vy*7, -3.5, 3.5)
}

// steer moves m with p in it towards where the stick points, in its own time.
func (w *World) steer(p *Player, m *Mecha, in Input) {
	tx, ty := in.MX, in.MY
	if !p.Moving || m.Out || m.Boot > 0 || m.Crouch > 0 {
		tx, ty = 0, 0
	}
	top, pull := mechaSpeed, mechaPull
	if w.Map[At(p.X, p.Y)] == Water {
		top *= 0.55
	}
	if tx*m.VX+ty*m.VY <= 0 { // stopping or turning back: both feet in the snow
		pull = mechaBrake
	}
	dx, dy := tx*top-m.VX, ty*top-m.VY
	if d := math.Hypot(dx, dy); d > pull {
		dx, dy = dx*pull/d, dy*pull/d
	}
	m.kick(dx, dy)
	v := math.Hypot(m.VX, m.VY)
	if v == 0 {
		return
	}
	if v > 0.1 { // the legs turn under it, or walk backwards
		d := math.Remainder(math.Atan2(m.VY, m.VX)-m.Hull, 2*math.Pi)
		if math.Abs(d) > 1.9 {
			d = math.Remainder(d+math.Pi, 2*math.Pi)
		}
		m.Hull += clampf(d, -mechaHull, mechaHull)
	}
	if v > mechaRam {
		w.flatten(p, m, v)
	}
	x, y := p.X, p.Y
	if m.VX != 0 {
		w.slide(p, m.VX, 0)
	}
	if m.VY != 0 {
		w.slide(p, 0, m.VY)
	}
	if gone := math.Hypot(p.X-x, p.Y-y); gone < 0.35*v { // against a wall
		if v > mechaRam && w.Map[At(p.X+m.VX/v*9, p.Y+m.VY/v*9)] >= Solid {
			w.ev(EvCrash, p.X+m.VX/v*9, p.Y+m.VY/v*9, p.Idx, 0)
		}
		m.kick(-m.VX*0.8, -m.VY*0.8)
	} else {
		if p.X == x {
			m.VX *= 0.5
		}
		if p.Y == y {
			m.VY *= 0.5
		}
		m.Walk += gone
	}
}

// flatten runs over whoever is in the way of m. Each of them takes some of the speed v.
func (w *World) flatten(p *Player, m *Mecha, v float64) {
	dx, dy := m.VX/v, m.VY/v
	ahead := func(x, y, reach float64) bool {
		x, y = x-p.X, y-p.Y
		d := math.Hypot(x, y)
		return d < reach && x*dx+y*dy > 0.45*d
	}
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if z.Dead || w.Tick < z.rammed || !ahead(z.X, z.Y, 14) {
			continue
		}
		z.rammed = w.Tick + 20
		w.ev(EvRam, z.X, z.Y, p.Idx, z.Type)
		w.cause = ByHand
		w.aimAt(dx, dy)
		w.hurtZombie(z, w.trapped(z, 1+int(3*v)), p.Idx, true)
		keep := 0.9
		if !z.Dead { // to the side it is on
			side := math.Copysign(0.8, dx*(z.Y-p.Y)-dy*(z.X-p.X))
			w.shove(z, dx-dy*side, dy+dx*side, 2)
			keep = 0.78
		}
		switch z.Type {
		case Troll:
			keep -= 0.25
		case Boss:
			keep = 0
		}
		m.kick(m.VX*(keep-1), m.VY*(keep-1))
	}
	for _, q := range w.Players {
		if q != p && !q.Dead && !q.Riding && ahead(q.X, q.Y, 12) { // friends are only shown the way
			q.push(dx*0.9, dy*0.9)
			q.pushedBy = p.Idx
		}
	}
	for _, o := range [3]float64{-4, 0, 4} { // spruces go down
		if c := At(p.X+dx*9-dy*o, p.Y+dy*9+dx*o); w.Map[c] == Tree {
			w.destroy(c, p.Idx)
			m.kick(-m.VX*0.25, -m.VY*0.25)
		}
	}
}

// swivel turns the torso of m towards a.
func (m *Mecha) swivel(p *Player, a float64) {
	if m.Boot > 0 {
		return
	}
	d := math.Remainder(a-p.Aim, 2*math.Pi)
	want := math.Copysign(min(mechaTurn, math.Sqrt(1.5*mechaTwist*math.Abs(d)), 0.3*math.Abs(d)), d)
	m.Turn += clampf(want-m.Turn, -mechaTwist, mechaTwist)
	p.Aim = math.Remainder(p.Aim+m.Turn, 2*math.Pi)
}

// cannon is the big minigun on the right arm.
func (w *World) cannon(p *Player, assist float64) {
	a := w.assisted(p, assist) + (w.rng.Float64()*2-1)*0.05
	w.ray(p, a, gunRange, 2, 3, 2*bulletDmgFriend, 0)
}

// bigSaw is the chainsaw on the left one.
func (w *World) bigSaw(p *Player) {
	s, c := math.Sincos(p.Aim)
	w.ev(EvSaw, p.X+c*17+s*4, p.Y+s*17-c*4, p.Idx, 1)
	w.aimAt(c, s)
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if _, _, ok := p.before(z.X, z.Y, 24); ok && !z.Dead {
			w.cause = ByHand
			w.hurtZombie(z, w.trapped(z, 2), p.Idx, true)
			if !z.Dead {
				z.t = max(z.t, 10)
				z.tt = max(z.tt, z.t)
			}
		}
	}
	for _, q := range w.Players {
		if _, _, ok := p.before(q.X, q.Y, 19); ok && q != p && !q.Dead {
			q.push(c*0.8, s*0.8)
			q.pushedBy = p.Idx
			w.hurtPlayer(q, 8, p.Idx, -1)
		}
	}
	if n := p.Target(); flammable(w.Map[n]) {
		w.damage(n, 40, p.Idx)
	}
}

// salvo sends up the missiles on its back. They look for somebody to celebrate with.
func (w *World) salvo(p *Player) {
	for i := range missiles {
		a := p.Aim + (float64(i)-float64(missiles-1)/2)*0.42
		s, c := math.Sincos(a)
		w.Toys = append(w.Toys, &Toy{Kind: ToyMissile, X: p.X, Y: p.Y, VX: 1.4 * c, VY: 1.4 * s, Life: missileLife - 3*i, By: p.Idx, N: i})
	}
	w.ev(EvSalvo, p.X, p.Y, p.Idx, 0)
}

// seek steers a missile; no two of a salvo go for the same monster if there are enough of them.
func (w *World) seek(t *Toy) bool {
	if t.Life < missileLife-12 {
		var z *Zombie
		best := 170.0
		for _, o := range w.Zombies {
			d := math.Hypot(o.X-t.X, o.Y-t.Y)
			if o.Type != Boss {
				d += float64((o.ID+t.N)%missiles) * 14
			}
			if !o.Dead && d < best {
				z, best = o, d
			}
		}
		if z != nil {
			d := math.Hypot(z.X-t.X, z.Y-t.Y) + 1e-9
			t.VX += (z.X - t.X) / d * 0.22
			t.VY += (z.Y - t.Y) / d * 0.22
			if d < 7 {
				w.burst(t.X, t.Y, 15, 5, t.By, t.N)
				return false
			}
		}
		if l := math.Hypot(t.VX, t.VY); l > 2.4 {
			t.VX, t.VY = t.VX*2.4/l, t.VY*2.4/l
		}
	}
	t.X, t.Y = clampf(t.X+t.VX, 4, W*Cell-4), clampf(t.Y+t.VY, 4, H*Cell-4)
	if t.Life <= 0 {
		w.burst(t.X, t.Y, 15, 5, t.By, t.N)
		return false
	}
	return true
}

// stomp ends a leap of the mecha.
func (w *World) stomp(p *Player) {
	w.ev(EvStomp, p.X, p.Y, p.Idx, 0)
	if m := w.Ride(p); m != nil { // and out of the knees again
		m.VX, m.VY = p.dashX*0.5, p.dashY*0.5
	}
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if dx, dy := z.X-p.X, z.Y-p.Y; !z.Dead && dx*dx+dy*dy < 26*26 {
			w.aimAt(dx+0.1, dy)
			w.cause = ByHand
			w.hurtZombie(z, w.trapped(z, 3), p.Idx, true)
			w.shove(z, dx+0.1, dy, 2)
		}
	}
	for _, q := range w.Players {
		if dx, dy := q.X-p.X, q.Y-p.Y; q != p && !q.Dead && dx*dx+dy*dy < 20*20 {
			q.push(dx*0.2, dy*0.2)
			q.pushedBy = p.Idx
		}
	}
}
