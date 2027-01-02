package sim

import "math"

// The naughtiness that radiates from the gates of hell turns the stomach of any Santa, so nobody can dig or build
// right in front of them, and a horde that is jammed all the same tramples its way over the mountains.

const (
	sickTicks = 75 // of being good for nothing else
	sickRest  = 45 // before the next bout, for a Santa who has not got away

	pressed = 5 * Cell // how far from a blocked gate the others feel it, in pixels

	impatient = TPS / 2 // ticks in a queue after which they take a ramp that is there already
)

// Aura is how far from a gate Santas get sick, in pixels.
func (w *World) Aura() float64 { return w.Rules.Gate * Cell }

// gateNear is the gate whose radiation reaches x, y, or -1.
func (w *World) gateNear(x, y float64) int {
	for _, s := range w.Spawners[:w.NSpawners] {
		if gx, gy := XY(s); math.Hypot(gx-x, gy-y) < w.Aura() {
			return s
		}
	}
	return -1
}

// Naughty tells whether cell c is too close to a gate to dig or build in.
func (w *World) Naughty(c int) bool {
	x, y := XY(c)
	return w.gateNear(x, y) >= 0
}

// purge undoes what Santas have built where a gate has opened since, and moves what they could no longer fetch.
func (w *World) purge() {
	for c, t := range w.Map {
		if !w.Naughty(c) {
			continue
		}
		w.Pick[c] = PickNone
		if t == Pit || t == Spike || t == Wood || t == Parcel && w.Under(c) == Wood {
			w.Map[c], w.HP[c], w.Fire[c] = Snow, 0, 0
		}
	}
	for _, b := range append([]*Bundle(nil), w.Bundles...) {
		if b.Z == 0 && w.Naughty(At(b.X, b.Y)) {
			w.settle(b)
		}
	}
	for _, d := range w.Drops {
		if w.Naughty(At(d.X, d.Y)) {
			d.X, d.Y = XY(w.openNear(At(d.X, d.Y), w.litterable))
		}
	}
}

// litterable tells whether something can lie in c for a Santa to fetch.
func (w *World) litterable(c int) bool {
	return w.Map[c] < Solid && w.Map[c] != Spawn && w.Map[c] != Water && !w.Naughty(c)
}

// Sick tells whether p is busy throwing up.
func (p *Player) Sick() bool { return p.SickT > 0 }

// Heaves tells how hard p is retching, 0..1: twice in a bout.
func (p *Player) Heaves() float64 {
	if p.SickT == 0 {
		return 0
	}
	return max(0, math.Sin(float64(sickTicks-p.SickT)/sickTicks*4*math.Pi))
}

// sicken makes a Santa who comes too close to a gate throw up and reel back to where the air was better. in is what
// is left of the player's say in it.
func (w *World) sicken(p *Player, in *Input) {
	s := w.gateNear(p.X, p.Y)
	if s < 0 && p.SickT == 0 {
		p.fineX, p.fineY = p.X, p.Y
	}
	if s < 0 { // the rest is for those who cannot get out, not for going further in
		p.queasy = 0
	} else if p.queasy > 0 {
		p.queasy--
	}
	if s >= 0 && p.SickT == 0 && p.queasy == 0 {
		p.SickT, p.sickOf = sickTicks, s
		p.DashT, p.stuck, p.digging = 0, 0, false
		p.VX, p.VY = 0, 0
		w.ev(EvSick, p.X, p.Y, p.Idx, 0)
	}
	if p.SickT == 0 {
		return
	}
	if p.SickT--; p.SickT == 0 {
		p.queasy = sickRest
		if s >= 0 { // that was no way out
			p.fineX, p.fineY = p.X, p.Y
		}
	}
	p.digging, p.fireLock, p.useLock = false, true, true
	*in = Input{}
	gx, gy := XY(p.sickOf)
	x, y := p.X-gx, p.Y-gy // away from it
	sway := 0.6 * math.Sin(float64(p.SickT)*0.25)
	if s >= 0 && w.gateNear(p.fineX, p.fineY) < 0 { // the way in is a way out
		x, y = p.fineX-p.X, p.fineY-p.Y
	} else if s >= 0 && w.TreeHP > 0 { // or that of the horde
		back := w.toLane(0)
		n := w.downhill(&w.Lanes[0], At(p.X, p.Y), 0)
		back()
		if n >= 0 {
			nx, ny := XY(n)
			if x, y = nx-p.X, ny-p.Y; w.Map[n] >= Solid { // up a rock, if need be
				sway = 0
			}
		}
	}
	d := math.Hypot(x, y) + 1e-9
	p.Aim = math.Atan2(y, x) // bent over, facing where he goes
	if s < 0 && math.Hypot(p.X-gx, p.Y-gy) > w.Aura()+Cell {
		return // stands and retches
	}
	in.MX, in.MY = x/d-y/d*sway, y/d+x/d*sway
}

// ---------------- over the mountains ----------------

// inner tells whether c is not at the very edge of the picture, where nobody goes.
func inner(c int) bool {
	x, y := c%W, c/W
	return x > 0 && y > 0 && x < W-1 && y < H-1
}

// mountain tells whether a jammed horde can climb c: the rocks, and the boulders round the battlefield.
func (w *World) mountain(c int) bool { return w.Map[c] == Rock || w.Map[c] == Border && inner(c) }

// byMountain tells whether there is something to climb right next to c.
func (w *World) byMountain(c int) bool {
	for _, o := range nb4 {
		if n := c + o; n >= 0 && n < NC && w.mountain(n) {
			return true
		}
	}
	return false
}

// enterOver is what a step costs those who are up on the mountains.
func (w *World) enterOver(c int) int32 {
	switch t := w.Map[c]; t {
	case Border, Rock:
		if !inner(c) {
			return inf
		} else if w.Ramp[c] >= pile { // this way!
			return 1
		}
		return 3
	case Yule, Hulk:
		return 1
	case Pit, Spike: // they have just seen what that leads to
		return 12
	case Tree, Wood, Parcel:
		return int32(w.Rules.CrateCost)
	default:
		return floorCo[t]
	}
}

// over is the way across the mountains, solved when somebody needs it.
func (w *World) over() *Field {
	if !w.overOK {
		w.overOK = true
		var goals []int
		if w.TreeHP > 0 {
			goals = w.bait()
		} else {
			for _, p := range w.Players {
				if !p.Dead {
					goals = append(goals, At(p.X, p.Y))
				}
			}
		}
		back := w.toOver()
		w.solve(&w.Over, goals)
		back()
	}
	return &w.Over
}

// toOver makes enter and downhill see the world as those on the mountains do, until the returned function is called.
func (w *World) toOver() func() {
	w.high, w.toTree = true, true
	return func() { w.high, w.toTree = false, false }
}

// press makes everybody at gate s impatient: the next one cannot get out.
func (w *World) press(s int) {
	x, y := XY(s)
	for _, z := range w.Zombies {
		if !z.over && math.Hypot(z.X-x, z.Y-y) < pressed {
			z.jam += 3
		}
	}
}

// mount lets z, jammed for too long, up on a mountain next to it, over the bodies of the smallest. home is the field
// it follows on the ground.
func (w *World) mount(z *Zombie, home *Field) bool {
	if w.Map[z.Cell] >= Solid {
		return false
	}
	var low *Zombie
	n := 0
	begun := false             // somebody else's ramp is close by
	for _, o := range near21 { // in a trench they keep a cell apart
		c := z.Cell + o
		if c < 0 || c >= NC {
			continue
		}
		begun = begun || w.Ramp[c] > 0
		if w.Occ[c] == nil || w.Map[c] >= Solid {
			continue
		}
		n++
		if o := w.Occ[c]; o != z && o.Type != Boss && o.Type != Snowman && (low == nil || o.HP < low.HP) {
			low = o
		}
	}
	if n < 3 || low == nil {
		return false
	}
	f := w.over()
	best := -1
	fedUp := z.jam > int(w.Rules.Jam*TPS)
	for _, o := range nb4 {
		c := z.Cell + o
		if c < 0 || c >= NC || !w.mountain(c) || f[c] >= inf || w.Occ[c] != nil || w.pbox[c] > 0 || w.Ramp[c] < pile && (!fedUp || begun && w.Ramp[c] == 0) {
			continue
		}
		if best >= 0 && (w.Ramp[c] < w.Ramp[best] || w.Ramp[c] == w.Ramp[best] && f[c] >= f[best]) { // rather where the bodies are
			continue
		}
		back := w.toOver()
		if w.downhill(f, c, 0) != z.Cell { // or it would come straight down again
			best = c
		}
		back()
	}
	from := home[z.Cell]
	if best < 0 {
		if fedUp && !z.over && !w.byMountain(z.Cell) && from < inf { // walks over to one, no less fed up
			z.over, z.from = true, from
		}
		return false
	}
	if w.tread(z, best, low) {
		if !z.over {
			z.over, z.from = true, from
		}
		z.jam = 0
		z.t /= 2 // the others push from below
		z.tt = z.t
	}
	return true
}
