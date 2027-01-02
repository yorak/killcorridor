package sim

import "math"

// The Santa mecha. Santa drops one for every fifth night. It is nobody's: whoever stands next to it gets in, and
// out again, with the same button. Its fuel never comes back. While it stands empty the horde goes for it as it does
// for the tree, whichever is closer, and when it breaks it takes everybody around with it.
type Mecha struct {
	X, Y, Aim float64
	Z         float64 // height over the ground while it comes down
	HP, Fuel  int
	Pilot     int     // index of the Santa inside, or -1
	By        int     // who sat in it last, or -1
	Doom      int     // ticks to the explosion, once it is broken
	VX, VY    float64 // of the body, this tick
	Turn      float64 // of the torso, radians a tick
	Hull      float64 // where the legs point
	SX, SY    float64 // how far the torso swings out over the legs
	Dip       float64 // how deep it still is in its knees after the last step, 0-1

	// The walk, see steer. A foot on the ground stays where it is, and the body goes over it.
	Feet  [2]Foot // left and right
	Side  int     // the one in the air, or the last one that was
	Step  int     // ticks into this step, 0 when it stands
	Long  int     // ticks this step takes
	Steps int     // so far
	from  Foot    // where that foot was
	adv   float64 // how far the body goes in this step
	over  float64 // how far of that is over the foot that stands
	low   float64 // share of the speed it began this step with
	goes  bool    // on to another step, and not to a halt
	back  bool    // it walks backwards
	way   float64 // 0-1, less after running into something

	Boot   int  // ticks until it has started up
	Crouch int  // ticks until it leaps
	Out    bool // stopping, to let the pilot out
	Heat   int  // ticks until the next missiles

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

	// How it handles. The torso needs more than a second to turn right round, and the legs take two steps a second.
	mechaTurn   = 0.058 // of the torso, at most
	mechaTwist  = 0.0042
	mechaHull   = 0.065 // of the legs, in the middle of a step
	mechaStride = 18.0  // px from one step to the next
	stepTicks   = 26
	haltTicks   = 20  // for the one that brings the feet together
	MechaHip    = 4.9 // px from the middle to a foot
	mechaRam    = 0.4 // the speed from which it runs over people
	BootTicks   = 50
	CrouchTicks = 16
)

// Foot is where a foot of a mecha is, and where it points.
type Foot struct{ X, Y, A float64 }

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
func (w *World) Seat(p *Player) {
	if !p.Riding {
		w.board(p, w.addMecha(At(p.X, p.Y), 0))
	}
}

func (w *World) addMecha(c int, z float64) *Mecha {
	m := &Mecha{Z: z, HP: MechaHP, Fuel: MechaFuel, Pilot: -1, By: -1, Aim: math.Pi / 2, Hull: math.Pi / 2, cell: -1}
	m.X, m.Y = XY(w.openNear(c, w.parkable))
	m.plant(m.X, m.Y)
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
	m.plant(m.X, m.Y)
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
	m.Turn = 0
	m.plant(m.X, m.Y)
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
	m.Turn, m.Crouch, m.Out = 0, 0, false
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
		m.SX, m.SY, m.Dip = m.SX*0.88, m.SY*0.88, m.Dip*0.87
		if m.Pilot >= 0 {
			p := w.Players[m.Pilot]
			for i := range m.Feet { // both are off the ground in a leap, and nobody can pull its legs off
				f := &m.Feet[i]
				if d := math.Hypot(f.X-p.X, f.Y-p.Y); p.DashT > 0 {
					f.X, f.Y = f.X+p.X-m.X, f.Y+p.Y-m.Y
				} else if d > 16 {
					f.X, f.Y = p.X+(f.X-p.X)*16/d, p.Y+(f.Y-p.Y)*16/d
				}
			}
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
	if _, far := m.astray(p.X, p.Y); m.Out && p.DashT == 0 && m.Step == 0 && far < 3 {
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
			m.rock(-c*0.25, -s*0.25)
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
			m.rock(-c*3.5, -s*3.5)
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

// rock pushes the torso of m, which stands on its feet.
func (m *Mecha) rock(x, y float64) {
	m.SX, m.SY = clampf(m.SX+x, -3.5, 3.5), clampf(m.SY+y, -3.5, 3.5)
}

// home is where foot i belongs when m stands at x, y.
func (m *Mecha) home(i int, x, y float64) Foot {
	s, c := math.Sincos(m.Hull)
	d := MechaHip * float64(2*i-1)
	return Foot{x - s*d, y + c*d, m.Hull}
}

// plant puts both feet down where m is.
func (m *Mecha) plant(x, y float64) {
	m.Step, m.low, m.way, m.VX, m.VY = 0, 0, 1, 0, 0
	m.Feet = [2]Foot{m.home(0, x, y), m.home(1, x, y)}
}

// astray is the foot that is farthest from where it belongs, and how far.
func (m *Mecha) astray(x, y float64) (foot int, far float64) {
	for i, f := range m.Feet {
		h := m.home(i, x, y)
		if d := math.Hypot(f.X-h.X, f.Y-h.Y) + 4*math.Abs(math.Remainder(f.A-h.A, 2*math.Pi)); d > far {
			foot, far = i, d
		}
	}
	return
}

// steer walks m with p in it to where the stick points. It does so step by step: one foot stands still while the other
// swings past it, and the body falls from the one to the other, slow when both are down and fast in between. A step
// that has begun is finished, and a last one brings the feet together. The legs turn only while a foot is in the air.
func (w *World) steer(p *Player, m *Mecha, in Input) {
	m.VX, m.VY = 0, 0
	m.way = min(1, m.way+0.015)
	walk := p.Moving && !m.Out && m.Boot == 0 && m.Crouch == 0
	a := math.Atan2(in.MY, in.MX)
	if m.Step == 0 && !w.lift(p, m, walk, a, p.sight(in)) {
		return
	}
	if !walk && m.goes && 3*m.Step < m.Long { // thinks better of it
		m.goes, m.adv = false, m.over
	}
	// turn
	m.Step++
	u := float64(m.Step) / float64(m.Long)
	want := p.Aim
	if m.goes && walk {
		want = a
		if m.back {
			want += math.Pi
		}
	} else if m.goes || m.over > 2 {
		want = m.Hull
	}
	off := math.Remainder(want-m.Hull, 2*math.Pi)
	top := mechaHull * math.Sin(math.Pi*u)
	m.Hull = math.Remainder(m.Hull+clampf(off, -top, top), 2*math.Pi)
	// and forward
	dy, dx := math.Sincos(m.Hull)
	if m.back {
		dx, dy = -dx, -dy
	}
	k := max(0, math.Cos(off)) // not before it faces the right way
	end := 0.0
	if m.goes {
		end = 0.4
	}
	mid := 2 - m.low - end
	s := math.Sin(math.Pi * u)
	v := m.adv / float64(m.Long) * (m.low + (end-m.low)*u + mid*s*s) * k * m.way
	if w.Map[At(p.X, p.Y)] == Water {
		v *= 0.6
	}
	m.VX, m.VY = dx*v, dy*v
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
	if gone := math.Hypot(p.X-x, p.Y-y); v > 0.1 && gone < 0.35*v { // against a wall
		if m.way > 0.9 && w.Map[At(p.X+dx*9, p.Y+dy*9)] >= Solid {
			w.ev(EvCrash, p.X+dx*9, p.Y+dy*9, p.Idx, 0)
			m.rock(dx*3, dy*3)
		}
		m.way = min(m.way, 0.3)
	}
	// the foot
	const down = 0.88
	if t := min(1, u/down); u-1/float64(m.Long) < down {
		left := m.adv * (1 - m.low*u - (end-m.low)*u*u/2 - mid*(u/2-math.Sin(2*math.Pi*u)/(4*math.Pi)))
		if m.goes {
			left += mechaStride / 2
		}
		left *= k * m.way
		to := m.home(m.Side, p.X+dx*left, p.Y+dy*left)
		t = t * t * (3 - 2*t)
		turn := math.Remainder(m.Hull-m.from.A, 2*math.Pi)
		m.Feet[m.Side] = Foot{m.from.X + (to.X-m.from.X)*t, m.from.Y + (to.Y-m.from.Y)*t, m.from.A + turn*t}
		if u >= down {
			m.Dip = 1
			m.Steps++
			w.squash(p, m.Feet[m.Side])
		}
	}
	if m.Step >= m.Long {
		m.Step, m.low = 0, end
	}
}

// lift takes the next foot off the ground, if there is a reason to: a is where to go, and look where to aim.
func (w *World) lift(p *Player, m *Mecha, walk bool, a, look float64) bool {
	foot, far := m.astray(p.X, p.Y)
	if !walk && far < 3 && (m.Boot > 0 || m.Crouch > 0 || math.Abs(math.Remainder(p.Aim-m.Hull, 2*math.Pi)) < 1) {
		m.low = 0
		return false
	}
	m.goes, m.Long = walk, haltTicks
	if walk {
		m.back = math.Cos(a-m.Hull) < 0 && math.Cos(a-look) < 0
		m.Long = stepTicks
		foot = 1 - m.Side
	} else if h := m.home(1-m.Side, p.X, p.Y); far < 3 || math.Hypot(m.Feet[1-m.Side].X-h.X, m.Feet[1-m.Side].Y-h.Y) > 3 {
		foot = 1 - m.Side // the one behind
	}
	m.Side, m.from = foot, m.Feet[foot]
	s, c := math.Sincos(m.Hull)
	if m.back {
		s, c = -s, -c
	}
	on := m.Feet[1-foot]
	m.over = clampf((on.X-p.X)*c+(on.Y-p.Y)*s, 0, mechaStride/2)
	if m.adv = m.over; walk {
		m.adv += mechaStride / 2
	}
	return true
}

// squash is a foot of the mecha of p that comes down, maybe on somebody.
func (w *World) squash(p *Player, f Foot) {
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if dx, dy := z.X-f.X, z.Y-f.Y; !z.Dead && dx*dx+dy*dy < 8*8 {
			w.cause = ByHand
			w.aimAt(dx+0.1, dy)
			w.hurtZombie(z, w.trapped(z, 3), p.Idx, true)
		}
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
		m.way *= max(0, keep)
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
			m.way *= 0.75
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
		m.plant(p.X, p.Y)
		m.Dip = 1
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
