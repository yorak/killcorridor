package sim

import (
	"math"
	"slices"
)

// Input is one player's controls for one tick.
type Input struct {
	MX, MY  float64 // movement, length <= 1
	AX, AY  float64 // aim direction; zero = aim where you walk
	Pointer bool    // PX, PY hold a mouse position in world pixels
	PX, PY  float64
	Fire    bool // primary weapon
	Alt     bool // secondary: shovel or baubles
	Next    bool // next primary
	Next2   bool // next secondary
	Use     bool // pick up, place, dig
	Grenade bool // a bauble, whatever the secondary is
	Dash    bool
	Rage    bool // when the fury is full
	Kneel   bool
	Ho      bool // laugh, or rage once angry enough
	Wipe    bool
	Ready   bool
	Assist  float64 // aim assist half-angle in radians
}

type Player struct {
	Idx      int
	X, Y     float64 // the Santa, or the ghost's cursor when Dead
	Aim      float64
	HP       int
	Dead     bool
	Gone     bool // device unplugged: do not wait for this player's "ready"
	Heat     float64
	Overheat bool
	Fury     int
	RageT    int
	Grenades int
	Carry    int // kind + 1, 0 = empty hands
	CarryN   int
	Ready    bool
	Blood    float64 // 0..1, how soaked the suit is
	Walk     float64 // distance walked, drives the leg animation
	Moving   bool
	ShotT    int
	HurtT    int

	Kills     int
	Deaths    int
	FF        int        // damage dealt to other Santas
	Slots     [2][2]Held // by hand, Guns and Tools
	Sel       [2]int     // the slot in use
	Spin      int        // of the minigun
	ToolT     int        // ticks since the tool was at work, for the front end
	hold      [2]int     // ticks a shoulder button has been down
	chill     int
	pumped    int     // the last half of the reloading stroke, -1 for up
	pumpY     float64 // how far the mouse has gone
	steady    int     // ticks to ignore the aim stick after reloading
	LiftT     int     // ticks left of showing everybody what was in the present
	lift      Held    // that
	Burn      int
	CarryFuse int
	VX, VY    float64 // knockback and sliding
	stuck     int
	spiked    int // ticks of grace to climb out of the spikes
	pushedBy  int

	Face   float64 // blood in the eyes, 0..1
	DashT  int
	SwingT int
	HoT    int // ticks left of being the most interesting thing around
	WipeT  int
	Kneel  bool
	Up     bool // standing on a crate

	dashX, dashY          float64
	dashCD, shoveCD, hoCD int
	last                  Input

	Claws int // damage dealt to Santas by this player's squad

	Flag  int // cell the squad is ordered to, or -1
	field Field

	fireCD, actCD, safe int
	fireLock, useLock   bool
	boxes               [4]int
	boxed               bool
	lastCell            int
}

const (
	bulletDmgFriend = 8
	bulletDmgWall   = 20
	gunRange        = 20 * Cell
)

// AddPlayer joins a new Santa. During a night they start among the dead.
func (w *World) AddPlayer() *Player {
	if len(w.Players) >= MaxPlayers {
		return nil
	}
	p := &Player{Idx: len(w.Players), HP: 100, Grenades: 3, Flag: -1, lastCell: -1, pushedBy: -1,
		last: Input{Ready: true}} // the press that started the game is not a "ready"
	w.Players = append(w.Players, p)
	full := w.TreeHP == w.TreeMax
	w.TreeMax = int(w.Rules.TreeHP * w.crowd())
	if full {
		w.TreeHP = w.TreeMax
	}
	if w.Phase == Day {
		w.revive(p)
		p.HP = 100
	} else {
		p.Dead = true
		p.X, p.Y = W*Cell/2, H*Cell/2
	}
	return p
}

func (w *World) revive(p *Player) {
	at := C(W/2-3+(p.Idx%3)*3, H/2-1+(p.Idx/3)*3)
	c := w.openNear(at, func(c int) bool {
		return (w.Map[c] == Snow || w.Map[c] == Rubble) && w.pbox[c] == 0 && w.Occ[c] == nil
	})
	p.X, p.Y = XY(c)
	p.Dead = false
	p.HP = int(w.Rules.ReviveHP)
	p.Heat, p.Overheat = 0, false
	p.Blood = 0
	p.Flag = -1
	p.Burn, p.CarryFuse, p.VX, p.VY, p.stuck, p.pushedBy = 0, 0, 0, 0, 0, -1
	w.outfit(p)
	p.Face, p.DashT, p.HoT, p.WipeT, p.Up, p.Kneel = 0, 0, 0, 0, false, false
	p.lastCell = -1
	w.setBox(p)
	w.dirty = true
}

func (p *Player) stain(d float64) {
	p.Blood = min(1, p.Blood+d)
	p.Face = min(1, p.Face+d*0.7)
}

func (p *Player) touches(c int) bool {
	return p.boxed && (p.boxes[0] == c || p.boxes[1] == c || p.boxes[2] == c || p.boxes[3] == c)
}

func corners(x, y float64) [4]int {
	x0, x1 := x-3, x+2.99
	y0, y1 := y-3, y+2.99
	return [4]int{At(x0, y0), At(x1, y0), At(x0, y1), At(x1, y1)}
}

func (w *World) clearBox(p *Player) {
	if p.boxed {
		for _, c := range p.boxes {
			w.pbox[c]--
		}
		p.boxed = false
	}
}

func (w *World) setBox(p *Player) {
	w.clearBox(p)
	p.boxes = corners(p.X, p.Y)
	p.boxed = true
	for _, c := range p.boxes {
		w.pbox[c]++
	}
}

func (w *World) free(x, y float64) bool {
	for _, c := range corners(x, y) {
		if w.Map[c] >= Solid || w.Occ[c] != nil {
			return false
		}
	}
	return true
}

// slide moves along one axis and nudges the Santa round corners into one-cell corridors.
// fits is free for p, who may be standing on crates.
func (w *World) fits(p *Player, x, y float64) bool {
	if !p.Up {
		return w.free(x, y)
	}
	for _, c := range corners(x, y) {
		if t := w.Map[c]; t >= Solid && t != Wood || w.Occ[c] != nil {
			return false
		}
	}
	return true
}

func (w *World) slide(p *Player, dx, dy float64) {
	if w.fits(p, p.X+dx, p.Y+dy) {
		p.X += dx
		p.Y += dy
		return
	}
	v := math.Abs(dx + dy)
	for off := 1.0; off <= 3; off++ {
		for _, s := range [2]float64{-1, 1} {
			ox, oy := 0.0, s
			if dx == 0 {
				ox, oy = s, 0
			}
			if w.fits(p, p.X+dx+ox*off, p.Y+dy+oy*off) && w.fits(p, p.X+ox*v, p.Y+oy*v) {
				p.X += ox * v
				p.Y += oy * v
				return
			}
		}
	}
}

// Target is the neighbouring cell the player digs or builds in.
func (p *Player) Target() int {
	a := math.Round(p.Aim/(math.Pi/4)) * math.Pi / 4
	c := At(p.X, p.Y)
	x := clamp(c%W+int(math.Round(math.Cos(a))), 0, W-1)
	y := clamp(c/W+int(math.Round(math.Sin(a))), 0, H-1)
	return C(x, y)
}

func (w *World) updatePlayer(p *Player, in Input) {
	was := p.last
	p.last = in
	fire, use := in.Fire && !was.Fire, in.Use && !was.Use
	alt, ready := in.Alt && !was.Alt, in.Ready && !was.Ready
	gren := in.Grenade && !was.Grenade || alt && (p.Dead || p.Tool() == TBaubles)
	if !in.Fire {
		p.fireLock = false
	}
	if !in.Use {
		p.useLock = false
	}
	for _, t := range []*int{&p.fireCD, &p.actCD, &p.safe, &p.ShotT, &p.HurtT, &p.RageT, &p.stuck, &p.spiked} {
		if *t > 0 {
			*t--
		}
	}
	if l := math.Hypot(in.MX, in.MY); l > 1 {
		in.MX /= l
		in.MY /= l
	}
	if p.Dead {
		w.updateGhost(p, in, fire, use, gren)
		return
	}

	if p.LiftT > 0 {
		if p.LiftT--; in.Dash && !was.Dash {
			p.LiftT = 0
		}
		if p.LiftT == 0 {
			w.receive(p)
		}
		in = Input{AX: in.AX, AY: in.AY, Pointer: in.Pointer, PX: in.PX, PY: in.PY, Dash: in.Dash}
		fire, use, alt, ready, gren = false, false, false, false, false
		p.fireLock = true
	}

	// ---- moving and aiming
	w.reload(p, &in, was)
	p.Moving = math.Hypot(in.MX, in.MY) > 0.2
	w.moves(p, in, was)
	w.climb(p, in)
	c := At(p.X, p.Y)
	if p.DashT > 0 {
		p.DashT--
		w.tackle(p)
		w.slide(p, p.dashX*dashSpeed, 0)
		w.slide(p, 0, p.dashY*dashSpeed)
		if p.DashT == 0 {
			p.lastCell = -1 // landed
		}
	} else if p.Kneel {
		p.Moving = false
	} else if p.Moving {
		v := 1.1
		if p.Carry > 0 {
			v = 0.9
		}
		if p.Burn > 0 {
			v *= 1.25
		}
		if t := w.Map[c]; p.stuck > 0 {
			v = 0
		} else if t == Water {
			v *= 0.5
		} else if t == Pit || t == Spike {
			v *= 0.45
		} else if t == Ice { // no grip: steering only bends the slide
			p.VX += in.MX * 0.055
			p.VY += in.MY * 0.055
			v = 0.25
			p.Walk += 0.8
		}
		if in.MX != 0 {
			w.slide(p, in.MX*v, 0)
		}
		if in.MY != 0 {
			w.slide(p, 0, in.MY*v)
		}
		p.Walk += v
	}
	w.glide(p, c)
	switch {
	case in.Pointer:
		p.Aim = math.Atan2(in.PY-p.Y, in.PX-p.X)
	case math.Hypot(in.AX, in.AY) > 0.35:
		p.Aim = math.Atan2(in.AY, in.AX)
	case p.Moving && (!in.Fire || p.fireLock):
		p.Aim = math.Atan2(in.MY, in.MX)
	}
	w.setBox(p)
	c = At(p.X, p.Y)
	from := p.lastCell
	if c != from {
		p.lastCell = c
		w.moved = true
	}
	if p.DashT == 0 { // over the pit in one leap
		w.hazards(p, c, from)
	} else if p.CarryFuse > 1 {
		p.CarryFuse--
	}
	if p.Dead {
		return
	}
	if w.Map[c] == Water {
		p.Face = max(0, p.Face-0.01)
		p.Blood = max(0, p.Blood-0.004) // the ice hole washes the suit
	}
	switch w.Pick[c] {
	case PickBaubles:
		if p.slot(TBaubles) == nil {
			if free := &p.Slots[Tools][1-p.Sel[Tools]]; free.K < 0 {
				*free = loaded(TBaubles)
			}
		}
		p.Grenades = min(9, p.Grenades+2)
		w.ev(EvPick, p.X, p.Y, p.Idx, 1)
	case PickCane:
		p.HP = min(100, p.HP+30)
		w.ev(EvPick, p.X, p.Y, p.Idx, 2)
	}
	w.Pick[c] = PickNone

	// ---- actions
	if ready && w.Phase == Day {
		p.Ready = !p.Ready
	}
	if in.Rage && !was.Rage && p.Fury >= 100 {
		p.Fury, p.RageT, p.Heat, p.Overheat = 0, 5*TPS, 0, false
		w.ev(EvRage, p.X, p.Y, p.Idx, 0)
	}
	if gren {
		w.throw(p)
	}
	if p.Carry == int(KParcel)+1 && fire {
		w.toss(p)
		p.fireLock = true
	} else if p.Carry > 0 && fire {
		w.dropCarry(p)
		p.fireLock = true
	} else if in.Fire && p.Carry == 0 && !p.fireLock && p.fireCD == 0 && p.Gun() > WRifle {
		w.special(p, in.Assist)
	} else if in.Fire && p.Carry == 0 && !p.fireLock && !p.Overheat && p.fireCD == 0 && !w.Dry(p) {
		w.shoot(p, in.Assist)
	}
	if in.Use && !p.useLock && p.actCD == 0 {
		w.use(p, use)
	} else if in.Alt && p.Carry == 0 && p.actCD == 0 {
		w.tool(p, alt)
	}

	if !in.Fire && p.Spin > 0 {
		p.Spin--
	}
	p.chill = max(0, p.chill-1)
	cool := 0.85
	if p.Overheat || !in.Fire {
		cool = 1.6
	}
	p.Heat = max(0, p.Heat-cool)
	if p.Overheat && p.Heat < 30 {
		p.Overheat = false
	}
}

// glide applies knockback and ice.
func (w *World) glide(p *Player, c int) {
	if w.Map[c] == Ice {
		p.VX *= 0.985
		p.VY *= 0.985
		if l := math.Hypot(p.VX, p.VY); l > 2 {
			p.VX *= 2 / l
			p.VY *= 2 / l
		}
	} else {
		p.VX *= 0.86
		p.VY *= 0.86
		if math.Hypot(p.VX, p.VY) < 0.08 {
			p.VX, p.VY = 0, 0
			if p.Burn == 0 {
				p.pushedBy = -1
			}
		}
	}
	w.drift(p, p.VX, p.VY)
}

// drift moves a Santa who has no say in it; walls stop it.
func (w *World) drift(p *Player, dx, dy float64) {
	if dx != 0 {
		if w.fits(p, p.X+dx, p.Y) {
			p.X += dx
		} else {
			p.VX *= -0.3
		}
	}
	if dy != 0 {
		if w.fits(p, p.X, p.Y+dy) {
			p.Y += dy
		} else {
			p.VY *= -0.3
		}
	}
	w.setBox(p)
}

func (w *World) throw(p *Player) {
	if p.Grenades == 0 || p.slot(TBaubles) == nil {
		w.ev(EvDeny, p.X, p.Y, p.Idx, 0)
		return
	}
	p.Grenades--
	s, c := math.Sincos(p.Aim)
	w.Grenades = append(w.Grenades, &Grenade{X: p.X, Y: p.Y, VX: c * 2.6, VY: s * 2.6, Fly: 26, Fuse: 54, By: p.Idx})
	w.ev(EvThrow, p.X, p.Y, p.Idx, 0)
}

// coverReach is how close a crate must be to shoot over it: the next cell, not the one behind.
const coverReach = 11

// Clear tells whether a bullet from p would reach x, y.
func (w *World) Clear(p *Player, x, y float64) bool {
	d := math.Hypot(x-p.X, y-p.Y)
	for t := 0.0; t < d; t += 2 {
		k := w.Map[At(p.X+(x-p.X)*t/d, p.Y+(y-p.Y)*t/d)]
		if k >= Solid && !(k == Wood && w.Rules.Punch > 0) && !(p.Up && k < Border) {
			return false
		}
	}
	return true
}

// assisted bends p's aim to the closest target within assist radians.
func (w *World) assisted(p *Player, assist float64) float64 {
	a := p.Aim
	if assist > 0 {
		best := assist
		for _, z := range w.Zombies {
			dx, dy := z.X-p.X, z.Y-p.Y
			d := math.Hypot(dx, dy)
			if d > gunRange || d < 1 {
				continue
			}
			za := math.Atan2(dy, dx)
			diff := math.Abs(math.Remainder(za-p.Aim, 2*math.Pi))
			if diff < best && w.Clear(p, z.X, z.Y) {
				best, a = diff, za
			}
		}
	}
	return a
}

// shoot fires the pistol or the rifle; both get hot.
func (w *World) shoot(p *Player, assist float64) {
	a := w.assisted(p, assist)
	a += (w.rng.Float64()*2 - 1) * p.spread()
	dmg, pierce, heat := 1, 3, w.Rules.GunHeat
	if p.Kneel {
		pierce, heat = 5, heat*0.7
	}
	p.fireCD = 8
	if p.Gun() == WPistol {
		pierce, heat, p.fireCD = pierce-2, heat*0.8, 13
	}
	defer w.spend(p, Guns, 1)
	if p.RageT > 0 {
		dmg, p.fireCD = 2, 4
	} else if w.Rules.Reload > 0 {
		p.Heat = 0
	} else if p.Heat += heat; p.Heat >= 100 {
		p.Heat, p.Overheat = 100, true
		w.ev(EvHot, p.X, p.Y, p.Idx, 0)
	}
	p.ShotT = 4
	w.ray(p, a, gunRange, dmg, pierce, bulletDmgFriend*dmg, 0)
}

// ray fires one bullet: it passes through pierce zombies and stops at the first Santa or wall.
func (w *World) ray(p *Player, a, reach float64, dmg, pierce, friend, knock int) {
	s, c := math.Sincos(a)
	w.aimAt(c, s)
	x, y := p.X, p.Y
	var hits [5]*Zombie
	n, crate := 0, -1
fly:
	for d := 0.0; d < reach && n < pierce; d++ {
		x, y = p.X+c*d, p.Y+s*d
		cell := At(x, y)
		if t := w.Map[cell]; t >= Solid {
			if p.Up && t < Border { // over everybody's heads
				continue
			}
			if t == Wood && w.nails {
				w.HP[cell] = min(MaxHP[Wood], w.HP[cell]+12)
				w.ev(EvSpark, x, y, p.Idx, int(t))
				break
			}
			if t == Wood && w.Rules.Punch > 0 {
				if cell != crate && d > coverReach {
					w.ev(EvSpark, x, y, p.Idx, int(t))
					w.damage(cell, bulletDmgWall, p.Idx)
				}
				crate = cell
				continue
			}
			w.ev(EvSpark, x, y, p.Idx, int(t))
			if t == Parcel && n > 0 && w.Rules.Lure > 0 && w.Unwrapping(cell) < 0 {
				break // spent on a monster: only an opened parcel is that touchy
			}
			if t == Wood || t == Parcel {
				w.damage(cell, bulletDmgWall, p.Idx)
			} else if t == Yule {
				w.hurtTree(1, p.Idx)
			}
			break
		}
		if d < 3 {
			continue
		}
		if q := w.santaAt(x, y, p); q != nil {
			q.pushedBy = p.Idx
			q.push(c*0.5, s*0.5)
			if w.nails { // by the boot
				q.stuck = 45
			}
			w.hurtPlayer(q, friend, p.Idx, -1)
			if !q.Dead {
				w.lightCarried(q)
			}
			break
		}
		if d > 12 { // parcels lying about do not like bullets
			if b := w.bundleAt(cell); b != nil && b.Kind == KParcel && b.Fuse == 0 {
				b.by = p.Idx
				w.light(b, fuseShot)
				break
			}
		}
		// Zombies glide between cells, so the one under the bullet is registered here or nearby.
		for i, o := range near21 {
			if cell+o < 0 || cell+o >= NC {
				continue
			}
			z := w.Occ[cell+o]
			if z == nil || slices.Contains(hits[:n], z) {
				continue
			}
			rx, ry := 4.0, 4.5
			if z.Type == Boss {
				rx, ry = 8, 9
			} else if i > 4 {
				continue
			}
			if math.Abs(z.X-x) > rx || math.Abs(z.Y-y) > ry {
				continue
			}
			if w.nails {
				w.nail(z)
			}
			if w.cause = ByRifle; p.Gun() > WRifle {
				w.cause = BySpecial
			}
			w.hurtZombie(z, w.trapped(z, dmg), p.Idx, dmg > 1)
			if knock > 0 && !z.Dead {
				w.shove(z, c, s, knock)
			}
			hits[n] = z
			if n++; n == pierce {
				break fly
			}
		}
	}
	w.Events = append(w.Events, Event{Kind: EvShot, X: p.X + c*8, Y: p.Y + s*8, X2: x, Y2: y, Who: p.Idx, N: knock})
}

// near21 is a round neighbourhood, closest first.
var near21 = [21]int{0, 1, -1, W, -W, W + 1, W - 1, -W + 1, -W - 1, 2, -2, 2 * W, -2 * W,
	2*W + 1, 2*W - 1, -2*W + 1, -2*W - 1, W + 2, W - 2, -W + 2, -W - 2}

func (w *World) santaAt(x, y float64, not *Player) *Player {
	for _, q := range w.Players {
		if q != not && !q.Dead && math.Abs(q.X-x) < 3.5 && math.Abs(q.Y-y) < 4.5 {
			return q
		}
	}
	return nil
}

// Sees tells whether no solid tile blocks the line between two points.
func (w *World) Sees(x0, y0, x1, y1 float64) bool {
	d := math.Hypot(x1-x0, y1-y0)
	for t := 0.0; t < d; t += 2 {
		if w.Map[At(x0+(x1-x0)*t/d, y0+(y1-y0)*t/d)] >= Solid {
			return false
		}
	}
	return true
}

// hurtPlayer: by is the shooter or bomber (-1 = none), squad the dead player whose zombie bit (-1 = none).
// lastStand gives the only Santa left a chance, once a night.
func (w *World) lastStand(p *Player) {
	if w.Phase != Night || w.lastStood || w.Rules.LastStand <= 0 {
		return
	}
	w.lastStood = true
	p.RageT = max(p.RageT, int(w.Rules.LastStand*TPS))
	p.Heat, p.Overheat = 0, false
	w.ev(EvRage, p.X, p.Y, p.Idx, 0)
	w.say(""+Names[p.Idx]+" IS THE LAST ONE. RAGE!", 3*TPS)
}

func (w *World) hurtPlayer(p *Player, dmg, by, squad int) {
	if p.Dead || w.Phase == Over {
		return
	}
	if p.RageT > 0 {
		dmg = (dmg + 1) / 2
	}
	if w.killMsg != "" || by >= 0 {
		dmg = max(1, int(float64(dmg)*w.Rules.Mishap+0.5))
	}
	switch {
	case w.killMsg != "":
		w.Toll[TollGround] += dmg
	case by >= 0:
		w.Toll[TollSantas] += dmg
	default:
		w.Toll[TollHorde] += dmg
	}
	p.HP -= dmg
	p.HurtT = 8
	p.stain(0.02 * float64(dmg))
	w.ev(EvHurt, p.X, p.Y, p.Idx, dmg)
	if by >= 0 && by != p.Idx {
		w.Players[by].FF += dmg
	}
	if squad >= 0 {
		w.Players[squad].Claws += dmg
	}
	if p.HP > 0 {
		if len(w.Players) == 1 && p.HP < 30 {
			w.lastStand(p)
		}
		return
	}
	fuse := p.CarryFuse
	p.CarryFuse = 0
	if b := w.dropCarry(p); b != nil {
		b.Fuse = fuse
	}
	p.HP = 0
	p.Burn = 0
	p.VX, p.VY = 0, 0
	for h := range p.Slots { // someone else may have them
		for _, it := range p.Slots[h] {
			if it.K > WPistol && it.K != TShovel && it.K != TBaubles && it.N > 0 {
				w.addDrop(it, p.X, p.Y)
			}
		}
	}
	if p.LiftT > 0 {
		w.addDrop(p.lift, p.X, p.Y)
		p.LiftT = 0
	}
	w.outfit(p)
	p.Up, p.Kneel, p.DashT, p.HoT = false, false, 0, 0
	p.Dead = true
	p.Deaths++
	p.Ready = false
	p.RageT = 0
	p.fireLock, p.useLock = true, true
	w.clearBox(p)
	w.dirty = true
	w.ev(EvDie, p.X, p.Y, p.Idx, by)
	for _, q := range w.Players {
		if !q.Dead && math.Hypot(p.X-q.X, p.Y-q.Y) < 32 {
			q.stain(0.25)
		}
	}
	if w.Alive() == 1 {
		for _, q := range w.Players {
			if !q.Dead {
				defer w.lastStand(q)
			}
		}
	}
	switch {
	case w.killMsg != "" && by < 0:
		w.say(w.killMsg, 3*TPS)
	case by == p.Idx:
		w.say(""+Names[p.Idx]+" BLEW UP. OWN FAULT!", 3*TPS)
	case by >= 0:
		w.say(""+Names[by]+" KILLED A FRIEND: "+Names[p.Idx]+"!", 3*TPS)
	case squad >= 0:
		w.say("GHOST "+Names[squad]+" GOT "+Names[p.Idx]+"!", 3*TPS)
	default:
		w.say(""+Names[p.Idx]+" IS DEAD - AND NOW LEADS THE HORDE!", 3*TPS)
	}
}

// Names of the Santas. No two are built alike.
var Names = [MaxPlayers]string{"DIME-A-DOZEN", "BEANPOLE", "SHORTBREAD", "PLUM PUDDING", "BROTHER BULK", "BIG BOTTOM"}

func (w *World) updateGhost(p *Player, in Input, fire, use, gren bool) {
	if in.Pointer {
		p.X, p.Y = in.PX, in.PY
	} else {
		p.X += in.MX * 2.4
		p.Y += in.MY * 2.4
	}
	p.X = clampf(p.X, Cell, (W-1)*Cell-1)
	p.Y = clampf(p.Y, Cell, (H-1)*Cell-1)
	if w.Phase != Night {
		return
	}
	switch {
	case fire && !p.fireLock:
		if w.OrdersOpen() {
			w.setFlag(p.Idx, At(p.X, p.Y))
		} else {
			w.ev(EvDeny, p.X, p.Y, p.Idx, 0)
		}
	case use && !p.useLock:
		p.Flag = -1
		w.ev(EvFlag, p.X, p.Y, p.Idx, 0)
	case gren:
		n := len(w.Squad(p.Idx))
		for _, z := range w.Squad(p.Idx) {
			z.Owner = -1
		}
		w.recruit(p.Idx, max(3, n))
		w.ev(EvFlag, p.X, p.Y, p.Idx, 2)
	}
}

// ---------------- digging, carrying, building ----------------

func (w *World) dropCarry(p *Player) *Bundle {
	if p.Carry == 0 {
		return nil
	}
	b := &Bundle{Kind: uint8(p.Carry - 1), N: p.CarryN, X: p.X, Y: p.Y, by: p.Idx}
	w.settle(b)
	w.Bundles = append(w.Bundles, b)
	p.Carry, p.CarryN = 0, 0
	w.ev(EvLand, b.X, b.Y, p.Idx, 0)
	return b
}

// stepBack moves the builder's toes out of the cell being built in.
func (w *World) stepBack(p *Player, c int) {
	cx, cy := XY(c)
	for i := 0; i < 8 && p.touches(c); i++ {
		x, y := p.X, p.Y
		if math.Abs(p.X-cx) >= math.Abs(p.Y-cy) {
			x += math.Copysign(1, p.X-cx)
		} else {
			y += math.Copysign(1, p.Y-cy)
		}
		if !w.free(x, y) {
			return
		}
		p.X, p.Y = x, y
		w.setBox(p)
	}
}

// CanPlace tells whether the carried bundle fits in cell c.
func (w *World) CanPlace(kind uint8, c int) bool {
	if w.Occ[c] != nil || w.pbox[c] > 0 || w.Pick[c] != 0 || w.bundleAt(c) != nil {
		return false
	}
	if kind == KSpike {
		return w.Map[c] == Pit
	}
	if kind == KParcel && w.Rules.Spruces > 0 {
		return w.Map[c] == Tree
	}
	if kind == KWood && w.Map[c] == Yule { // mends it
		return w.TreeHP < w.TreeMax
	}
	return w.Map[c] == Snow || w.Map[c] == Rubble || w.Map[c] == Ice
}

// CanDig tells whether "use" does something to cell c with empty hands.
func (w *World) CanDig(c int) bool {
	t := w.Map[c]
	return w.Phase == Day && t != Border && t != Yule && t != Spawn && t != Water && w.bundleAt(c) == nil
}

func (w *World) use(p *Player, pressed bool) {
	c := p.Target()
	x, y := XY(c)
	if p.Carry > 0 {
		k := uint8(p.Carry - 1)
		w.stepBack(p, c)
		if !w.CanPlace(k, c) {
			if pressed {
				w.ev(EvDeny, p.X, p.Y, p.Idx, 0)
				if k == KSpike {
					w.say("SPIKES GO INTO A PIT - DIG FIRST", TPS)
				} else if k == KParcel && w.Rules.Spruces > 0 {
					w.say("HANG THE LIGHTS ON A SPRUCE", TPS)
				}
			}
			return
		}
		if w.Map[c] == Yule {
			w.mendTree(w.Rules.TreeCrate)
		} else {
			w.Map[c], w.HP[c], w.Fire[c] = KindTile[k], w.Fresh(KindTile[k]), 0
		}
		if p.CarryFuse > 0 { // too late to put it down nicely
			w.booms = append(w.booms, boom{c, 2, p.CarryFuse, p.Idx})
			p.CarryFuse = 0
		}
		if p.CarryN--; p.CarryN == 0 {
			p.Carry = 0
			p.useLock = true
		}
		p.actCD = 10
		w.dirty = true
		w.ev(EvPlace, x, y, p.Idx, int(k))
		return
	}
	if pressed {
		var best *Bundle
		bd := 13.0
		for _, b := range w.Bundles {
			if d := math.Hypot(b.X-p.X, b.Y-p.Y); b.Z == 0 && d < bd {
				best, bd = b, d
			}
		}
		if best != nil {
			w.removeBundle(best)
			p.Carry, p.CarryN, p.CarryFuse = int(best.Kind)+1, best.N, best.Fuse
			p.useLock = true
			w.ev(EvPick, p.X, p.Y, p.Idx, 0)
			return
		}
	}
	w.dig(p, pressed)
}

// dig works on the cell in front: opens or fills a pit, breaks stones, takes a built block back.
func (w *World) dig(p *Player, pressed bool) {
	c := p.Target()
	x, y := XY(c)
	if !w.CanDig(c) {
		if pressed {
			w.ev(EvDeny, p.X, p.Y, p.Idx, 0)
			if w.Phase == Night {
				w.say("NO DIGGING AT NIGHT", TPS)
			}
		}
		return
	}
	p.actCD = 12
	switch t := w.Map[c]; t {
	case Wood, Parcel, Spike: // take a placed block back
		if !pressed {
			return
		}
		for k, kt := range KindTile {
			if kt == t {
				p.Carry, p.CarryN = k+1, 1
			}
		}
		w.Map[c], w.HP[c] = Snow, 0
		if t == Spike {
			w.Map[c] = Pit
		} else if t == Parcel && w.Rules.Spruces > 0 {
			w.Map[c], w.HP[c] = Tree, MaxHP[Tree]
		}
		p.useLock = true
		w.ev(EvPick, p.X, p.Y, p.Idx, 0)
	case Rock, Tree:
		if w.HP[c] -= 30; w.HP[c] <= 0 {
			w.Map[c], w.HP[c] = Snow, 0
		}
		w.ev(EvDig, x, y, p.Idx, int(t))
	case Pit: // fill it in again
		if !pressed {
			return
		}
		w.Map[c] = Snow
		w.ev(EvDig, x, y, p.Idx, int(t))
	case Ice: // nothing under it but water
		w.Map[c] = Water
		w.ev(EvDig, x, y, p.Idx, int(t))
	default:
		w.Map[c], w.Pick[c] = Pit, PickNone
		w.ev(EvDig, x, y, p.Idx, int(t))
	}
	w.dirty = true
}
