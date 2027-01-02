package sim

import "math"

// Everything a Santa can hold: one gun besides the pistol, and one thing to hit with besides the teeth. The shovel is no weapon:
// it comes and goes with the sleigh. What matters is less how much a thing kills than what it does together with pits,
// spikes, crates, ice, fire and presents. While they build it stays on their backs, see Armed.
const (
	WPistol = iota
	WRifle
	WShotgun  // shoves
	WFlamer   // lights everything
	WRocket   // does not fly quite straight
	WNailer   // pins monsters down, mends crates
	WFreezer  // stops the queue, turns water to ice, puts out fires and fuses
	WLights   // jumps from monster to monster: the tighter the queue, the better
	WMinigun  // kicks you backwards unless you kneel
	WSaws     // circular saw blades: on from one monster to the next, until they stick in something
	WRail     // a candy cane through everybody in line, once it has charged
	WOven     // gingerbread men, fresh and angry
	WGlobe    // a snow globe with a black hole in it
	WBfg      // the Big Festive Gun: New Year, all of it at once
	TBite     // what is left without anything: teeth
	TBaubles  // to throw; they have a pocket of their own
	TSock     // with coal in it
	TChainsaw // for the mouth of the corridor; runs on kills
	THammer   // opens a pit under their feet, at night too
	TBlower   // moves monsters, presents, flames and friends
	TSabre    // a candy cane of light, cuts all around
	NWeapons
)

// WeaponNames as shown to players.
var WeaponNames = [NWeapons]string{"PISTOL", "RIFLE", "SHOTGUN", "FLAMETHROWER", "ROCKETS", "NAIL GUN",
	"FREEZER", "SPARK LIGHTS", "MINIGUN", "SAW BLADES", "CANDY RAILGUN", "GINGERBREAD OVEN", "BLACK HOLE GLOBE", "B.F.G. (BIG FESTIVE GUN)",
	"TEETH", "BAUBLES", "SOCK FULL OF COAL", "CHAINSAW", "JACKHAMMER", "LEAF BLOWER", "CANDY SABRE"}

// Tier of each weapon, from sensible to outrageous. Presents hold better ones as the nights go by, see tierOdds.
var Tier = [NWeapons]int{WPistol: 1, WRifle: 1, WShotgun: 1, WFlamer: 2, WNailer: 2, WFreezer: 2,
	WRocket: 3, WLights: 3, WMinigun: 3, WSaws: 3, WRail: 4, WGlobe: 5, WBfg: 5, WOven: 5,
	TBite: 1, TBaubles: 1, TSock: 1, THammer: 2, TBlower: 2, TChainsaw: 3, TSabre: 4}

// Tiers is how many there are.
const Tiers = 5

// tierOdds tells how likely a weapon is of tier 1, 2... after so many nights; the last row is for all later ones.
var tierOdds = [][Tiers]int{{70, 30}, {42, 43, 15}, {25, 38, 32, 5}, {15, 30, 35, 17, 3}, {10, 22, 33, 25, 10}, {5, 18, 30, 30, 17}, {3, 12, 25, 35, 25}}

// weaponAmmo is what one holds when found. Absent: never runs out.
var weaponAmmo = [NWeapons]int{WRifle: 170, WShotgun: 36, WFlamer: 400, WRocket: 9, WNailer: 90, WFreezer: 280,
	WLights: 30, WMinigun: 450, WSaws: 30, WRail: 24, WOven: 10, WGlobe: 10, WBfg: 7, TSock: 90, TChainsaw: 600, THammer: 36, TBlower: 480, TSabre: 260}

// Magazine is how many rounds go in at a time. Absent: no magazine.
var Magazine = [NWeapons]int{WPistol: 12, WRifle: 30, WShotgun: 8, WFlamer: 150, WRocket: 2, WNailer: 30, WFreezer: 150,
	WLights: 10, WMinigun: 130, WSaws: 9, WRail: 6, WOven: 2, WGlobe: 2, WBfg: 1}

// Held is a weapon in a slot; K is -1 for an empty one. N is ammunition, -1 for endless; M of it is in
// the magazine.
type Held struct{ K, N, M int }

var nothing = Held{K: -1}

// Drop is a weapon lying on the ground, or with K -1 a present nobody has opened yet.
type Drop struct {
	X, Y float64
	K, N int
	T    int // ticks until the present bursts open

	X0, Y0 float64 // where it was thrown from
	Fly    int     // ticks it is still in the air
}

const (
	Guns  = 0 // the right hand
	Tools = 1

	NSlots = 2 // of each hand: what every Santa has, and one thing that was found

	longPress = 24
	grabReach = 9.0
	swapReach = 13.0
)

func hand(k int) int {
	if k >= TBite {
		return Tools
	}
	return Guns
}

func loaded(k int) Held {
	n := weaponAmmo[k]
	if n == 0 {
		n = -1
	}
	return holding(k, n)
}

// holding is weapon k with n rounds, and as many of them in the magazine as go in.
func holding(k, n int) Held {
	it := Held{K: k, N: n}
	it.fill()
	return it
}

func (h *Held) fill() {
	h.M = Magazine[max(0, h.K)]
	if h.N >= 0 {
		h.M = min(h.M, h.N)
	}
}

// Dry tells whether p's gun wants a new magazine.
func (w *World) Dry(p *Player) bool {
	it := p.In(Guns)
	return w.Rules.Reload > 0 && Magazine[it.K] > 0 && it.M <= 0 && p.RageT == 0 && !p.Dead
}

const (
	wiggleNeed  = 9.0 // of stick travel: up and down, twice
	reloadTicks = 40  // with the reload button
)

// Reloading is how far p is with it, 0..1.
func (p *Player) Reloading() float64 {
	if p.reloadT > 0 {
		return 1 - float64(p.reloadT)/reloadTicks
	}
	return p.wiggle
}

// reload fills the magazine when the player shakes the aim stick or the mouse about, whichever way,
// keeps hammering at the trigger of an empty gun, or presses the reload button.
func (w *World) reload(p *Player, in *Input, was Input) {
	if p.steady > 0 { // let the stick go before it aims again
		if p.steady--; math.Hypot(in.AX, in.AY) < 0.35 {
			p.steady = 0
		}
		in.AX, in.AY = 0, 0
	}
	it := p.In(Guns)
	m := Magazine[it.K]
	if !w.Armed() || w.Rules.Reload == 0 || m == 0 || p.Carry > 0 || it.M >= m || it.N >= 0 && it.M >= it.N {
		p.wiggle, p.reloadT = 0, 0
		return
	}
	if p.reloadT > 0 {
		if p.reloadT--; p.reloadT == 0 {
			w.rack(p)
		} else if p.reloadT == reloadTicks/2 {
			w.ev(EvPump, p.X, p.Y, p.Idx, -1)
		}
		return
	}
	if in.Reload && !was.Reload {
		p.reloadT = reloadTicks
		return
	}
	if !w.Dry(p) {
		p.wiggle = 0
		return
	}
	d := math.Hypot(in.AX-was.AX, in.AY-was.AY)
	if in.Pointer && was.Pointer {
		d = math.Hypot(in.PX-was.PX, in.PY-was.PY) / 40
	}
	if in.Fire && !was.Fire {
		d += wiggleNeed / 5
	}
	old := p.wiggle
	p.wiggle += min(d, 2) / wiggleNeed
	if old < 0.5 && p.wiggle >= 0.5 {
		w.ev(EvPump, p.X, p.Y, p.Idx, -1)
	}
	if p.wiggle >= 1 {
		w.rack(p)
	}
}

func (w *World) rack(p *Player) {
	p.In(Guns).fill()
	p.wiggle, p.reloadT = 0, 0
	p.fireCD, p.steady, p.ShotT = 8, 12, 5
	w.ev(EvPump, p.X, p.Y, p.Idx, 1)
}

// In is what p has ready in hand h, Guns or Tools.
func (p *Player) In(h int) *Held { return &p.Slots[h][p.Sel[h]] }

func (p *Player) Gun() int  { return p.Slots[Guns][p.Sel[Guns]].K }
func (p *Player) Tool() int { return p.Slots[Tools][p.Sel[Tools]].K }

// Next is the other slot of hand h, which a tap on the shoulder button changes to, or -1 if there is nothing in it.
func (p *Player) Next(h int) int {
	if o := 1 - p.Sel[h]; p.Slots[h][o].K >= 0 {
		return o
	}
	return -1
}

func (p *Player) slot(k int) *Held {
	for i := range p.Slots[hand(k)] {
		if h := &p.Slots[hand(k)][i]; h.K == k {
			return h
		}
	}
	return nil
}

// Has tells whether p has weapon k.
func (p *Player) Has(k int) bool { return p.slot(k) != nil }

// outfit is what every Santa starts with, and what the dead come back with.
func (w *World) outfit(p *Player) {
	p.Slots = [2][NSlots]Held{{loaded(WPistol), nothing}, {loaded(TBite), nothing}}
	if w.Rules.Presents == 0 { // the old rules
		p.Slots[Guns][0] = holding(WRifle, -1)
	}
	p.Sel, p.hold = [2]int{}, [2]int{}
}

// shoulder is one of the two buttons over the triggers: a tap changes between what p has always had and
// what p has found, holding it throws away the latter.
func (w *World) shoulder(p *Player, h int, down bool) {
	if down {
		if p.hold[h]++; p.hold[h] == longPress {
			w.throwAway(p, h)
		}
		return
	}
	if n, next := p.hold[h], p.Next(h); n > 0 && n < longPress && next >= 0 {
		w.selectSlot(p, h, next)
	}
	p.hold[h] = 0
}

func (w *World) selectSlot(p *Player, h, i int) {
	p.Sel[h] = i
	p.fireLock = p.fireLock || h == Guns
	p.Spin = 0
	w.ev(EvSwap, p.X, p.Y, p.Idx, p.In(h).K)
}

const throwTicks = 16

// throwAway gets rid of what p has found for hand h, in use or not. The pistol and the teeth stay.
func (w *World) throwAway(p *Player, h int) {
	it := p.Slots[h][1]
	if it.K < 0 {
		w.ev(EvDeny, p.X, p.Y, p.Idx, 0)
		return
	}
	s, c := math.Sincos(p.Aim)
	d := w.addDrop(it, p.X+c*28, p.Y+s*28)
	d.X0, d.Y0, d.Fly = p.X, p.Y, throwTicks
	w.ev(EvThrow, p.X, p.Y, p.Idx, 0)
	p.Slots[h][1] = nothing
	w.selectSlot(p, h, 0)
}

// pickUp takes d if there is room for it, or as ammunition if p has one already. Otherwise it takes a button, see Swap.
func (w *World) pickUp(p *Player, d *Drop) bool {
	if it := p.slot(d.K); it != nil {
		if it.N <= 0 || d.N <= 0 || it.N >= 2*weaponAmmo[d.K] {
			return false
		}
		it.N = min(2*weaponAmmo[d.K], it.N+d.N)
		w.ev(EvPick, d.X, d.Y, p.Idx, 0)
	} else if p.Slots[hand(d.K)][1].K >= 0 {
		return false
	} else {
		w.equip(p, holding(d.K, d.N))
		w.ev(EvWeapon, p.X, p.Y, p.Idx, d.K)
	}
	w.removeDrop(d)
	return true
}

// Swap is the weapon at p's feet that p could have in exchange for old, or nil.
func (w *World) Swap(p *Player) (d *Drop, old int) {
	bd := swapReach
	if !w.Armed() || p.Dead || p.Riding || p.LiftT > 0 || p.Carry > 0 {
		return nil, -1
	}
	for _, o := range w.Drops {
		if o.K < 0 || o.Fly > 0 || p.slot(o.K) != nil {
			continue
		}
		if l := math.Hypot(o.X-p.X, o.Y-p.Y); l < bd && p.Slots[hand(o.K)][1].K >= 0 {
			d, bd = o, l
		}
	}
	if d == nil {
		return nil, -1
	}
	return d, p.Slots[hand(d.K)][1].K
}

// exchange lays down what p has found before, and takes d.
func (w *World) exchange(p *Player, d *Drop) {
	old := p.Slots[hand(d.K)][1]
	w.equip(p, holding(d.K, d.N))
	d.K, d.N = old.K, old.N
	w.ev(EvWeapon, p.X, p.Y, p.Idx, p.Slots[hand(old.K)][1].K)
}

// equip puts a found weapon into p's hand.
func (w *World) equip(p *Player, it Held) {
	h := hand(it.K)
	p.Slots[h][1] = it
	w.selectSlot(p, h, 1)
}

const maxDrops = 18

func (w *World) addDrop(it Held, x, y float64) *Drop {
	c := w.openNear(At(x, y), w.litterable)
	x, y = XY(c)
	drop := &Drop{X: x, Y: y, K: it.K, N: it.N}
	w.Drops = append(w.Drops, drop)
	for i, d := range w.Drops { // sweep up what has been lying about the longest
		if len(w.Drops) <= maxDrops {
			break
		}
		if d.K >= 0 {
			w.Drops = append(w.Drops[:i], w.Drops[i+1:]...)
			break
		}
	}
	return drop
}

func (w *World) removeDrop(d *Drop) {
	for i, o := range w.Drops {
		if o == d {
			w.Drops = append(w.Drops[:i], w.Drops[i+1:]...)
			return
		}
	}
}

// randomWeapon draws from the sack.
func (w *World) randomWeapon() int {
	if w.Rules.Presents == 0 {
		return WShotgun + w.rng.IntN(3)
	}
	t := 1 + w.draw(tierOdds[min(w.NightNo, len(tierOdds)-1)][:])
	var of []int
	for k := range NWeapons {
		if Tier[k] == t && weaponAmmo[k] > 0 {
			of = append(of, k)
		}
	}
	return of[w.rng.IntN(len(of))]
}

// draw picks one of the odds.
func (w *World) draw(odds []int) int {
	all := 0
	for _, o := range odds {
		all += o
	}
	n := w.rng.IntN(all)
	for i, o := range odds {
		if n -= o; n < 0 {
			return i
		}
	}
	return 0
}

func (w *World) updateDrops() {
	for _, d := range append([]*Drop(nil), w.Drops...) {
		if d.K < 0 {
			if d.T > 0 {
				if d.T%5 == 0 {
					w.ev(EvRip, d.X, d.Y, 0, d.T)
				}
				if d.T--; d.T == 0 {
					w.openPresent(d)
				}
				continue
			}
			for _, p := range w.Players {
				if !p.Dead && !p.Riding && (p.Carry == 0 || p.HasShovel()) && p.LiftT == 0 && math.Hypot(p.X-d.X, p.Y-d.Y) < 9 {
					w.tossShovel(p)
					d.T = 26
					p.stuck = 26 // both hands full of paper
				}
			}
			continue
		}
		if d.Fly > 0 {
			d.Fly--
			continue
		}
		for _, p := range w.Players {
			if !p.Dead && !p.Riding && p.LiftT == 0 && math.Hypot(p.X-d.X, p.Y-d.Y) < grabReach && w.pickUp(p, d) {
				break
			}
		}
	}
}

// What a big present may hold, as EvPresent reports it.
const (
	GiftGun = iota
	GiftTwo
	GiftElf
	GiftBomb
)

const liftTicks = 75

func (w *World) openPresent(d *Drop) {
	w.removeDrop(d)
	var p *Player // who gets to show it
	bd := 16.0
	for _, q := range w.Players {
		if r := math.Hypot(q.X-d.X, q.Y-d.Y); !q.Dead && !q.Riding && q.Carry == 0 && q.LiftT == 0 && r < bd {
			p, bd = q, r
		}
	}
	what := GiftGun
	switch n := w.rng.IntN(100); {
	case n < 12:
		what = GiftTwo
	case n < 18 && w.NightNo > 0:
		what = GiftElf
	case n < 21 && w.NightNo > 0:
		what = GiftBomb
	}
	w.ev(EvPresent, d.X, d.Y, 0, what)
	switch what {
	case GiftElf: // had been waiting in there since November
		toSpawn := w.ToSpawn
		c := w.openNear(At(d.X, d.Y), func(c int) bool { return w.Map[c] < Solid && w.Occ[c] == nil && w.pbox[c] == 0 })
		if z := w.SpawnZombie(c, Elf); z != nil {
			z.wait(30)
		}
		w.ToSpawn = toSpawn
	case GiftBomb: // proudly held up, and sizzling
		if p != nil {
			p.Carry, p.CarryN, p.CarryFuse = int(KParcel)+1, 1, fuseCarry
			w.ev(EvLit, p.X, p.Y, p.Idx, 1)
			return
		}
		b := &Bundle{Kind: KParcel, N: 1, X: d.X, Y: d.Y, by: -1}
		w.settle(b)
		w.Bundles = append(w.Bundles, b)
		w.light(b, 100)
		return
	case GiftTwo:
		w.addDrop(loaded(w.randomWeapon()), d.X-Cell, d.Y)
	}
	it := loaded(w.randomWeapon())
	if p == nil {
		w.addDrop(it, d.X, d.Y)
		return
	}
	p.lift, p.LiftT = it, liftTicks
	w.ev(EvLift, p.X, p.Y, p.Idx, it.K)
}

// Lifted is the weapon p is showing off.
func (p *Player) Lifted() int { return p.lift.K }

// receive puts away what p held up. With that hand full it lies at p's feet, to be swapped for what is in there.
func (w *World) receive(p *Player) {
	k := p.lift.K
	if it := p.slot(k); it != nil {
		it.N = min(2*weaponAmmo[k], it.N+p.lift.N)
	} else if p.Slots[hand(k)][1].K >= 0 {
		w.addDrop(p.lift, p.X, p.Y)
	} else {
		w.equip(p, p.lift)
	}
}

// Strip takes what p has found away.
func (w *World) Strip(p *Player) {
	p.Slots[Guns][1], p.Slots[Tools][1], p.Sel = nothing, nothing, [2]int{}
}

// Give puts weapon k into p's hands, as good as new: for filming and for tools/arsenal.
func (w *World) Give(p *Player, k int) { w.equip(p, loaded(k)) }

// spend uses up n rounds of what p has ready in hand h; an empty weapon is thrown away.
func (w *World) spend(p *Player, h, n int) {
	it := p.In(h)
	if p.RageT > 0 {
		return
	}
	if h == Guns {
		if it.M -= n; it.M == 0 && it.N != n && w.Rules.Reload > 0 && Magazine[it.K] > 0 {
			w.ev(EvDry, p.X, p.Y, p.Idx, it.K)
		}
	}
	if it.N < 0 {
		return
	}
	if it.N -= n; it.N > 0 {
		return
	}
	w.ev(EvEmpty, p.X, p.Y, p.Idx, it.K)
	*it = nothing
	w.selectSlot(p, h, 0)
	p.fireLock = p.fireLock || h == Guns
}

// ---------------- guns ----------------

// special fires a gun other than the pistol and the rifle.
func (w *World) special(p *Player, assist float64) {
	s, c := math.Sincos(p.Aim)
	cost := 1
	switch p.Gun() {
	case WShotgun:
		p.fireCD, p.ShotT = 27, 6
		choke := 0.075
		if p.Kneel {
			choke = 0.035
		}
		for i := range 8 {
			a := p.Aim + (float64(i)-3.5)*choke + (w.rng.Float64()-0.5)*0.05
			w.ray(p, a, 95, 1, 1, 5, 2)
		}
		p.push(-c*1.5, -s*1.5)
	case WFlamer:
		p.fireCD, p.ShotT = 1, 3
		w.flame(p)
	case WRocket:
		p.fireCD, p.ShotT = 40, 6
		w.Rockets = append(w.Rockets, &Rocket{X: p.X + c*6, Y: p.Y + s*6, Dir: p.Aim, Life: 90, By: p.Idx})
		p.push(-c*2.2, -s*2.2)
		w.ev(EvRocket, p.X, p.Y, p.Idx, 0)
	case WNailer:
		p.fireCD, p.ShotT = 7, 4
		w.nails = true
		w.ray(p, w.assisted(p, assist)+(w.rng.Float64()*2-1)*p.spread(), 120, 1, 1, 5, 0)
		w.nails = false
	case WFreezer:
		p.fireCD, p.ShotT = 1, 3
		w.freeze(p)
	case WLights:
		p.fireCD, p.ShotT = 20, 6
		if !w.zap(p) {
			cost = 0
		}
	case WMinigun:
		if p.Spin += 2; p.Spin < 44 { // winding up
			p.fireCD, cost = 1, 0
			if p.Spin == 2 {
				w.ev(EvSpin, p.X, p.Y, p.Idx, 0)
			}
			break
		}
		p.Spin = 46
		p.fireCD, p.ShotT = 2, 4
		wild := 0.13
		if p.Kneel {
			wild = 0.035
		} else {
			p.push(-c*0.5, -s*0.5)
		}
		w.ray(p, p.Aim+(w.rng.Float64()*2-1)*wild, gunRange, 1, 2, 4, 0)
	case WSaws:
		p.fireCD, p.ShotT = 20, 5
		w.launch(p, ToySaw, sawSpeed, sawLife)
	case WRail:
		if cost = 0; w.charge(p, railCharge) {
			cost, p.fireCD, p.ShotT = 1, 8, 9
			w.rail(p)
		}
	case WOven:
		p.fireCD, p.ShotT = 50, 8
		for i := range cookies {
			g := w.launch(p, ToyCookie, cookieSpeed, cookieLife)
			g.VY, g.VX = math.Sincos(p.Aim + (float64(i)-float64(cookies-1)/2)*0.6)
			g.N = cookieBites
		}
		w.ev(EvOven, p.X, p.Y, p.Idx, 0)
	case WGlobe:
		p.fireCD, p.ShotT = 40, 8
		w.launch(p, ToyGlobe, 2.7, globeFly+globeOpen)
		w.ev(EvThrow, p.X, p.Y, p.Idx, 0)
	case WBfg:
		if cost = 0; w.charge(p, bfgCharge) {
			cost, p.fireCD, p.ShotT = 1, 30, 10
			w.newYear(p)
			p.push(-c*2, -s*2)
		}
	}
	if cost > 0 {
		w.spend(p, Guns, cost)
	}
}

const (
	pinTicks    = 110
	frozenTicks = 4 * TPS
)

// nail is what the nail gun does on top of a bullet.
func (w *World) nail(z *Zombie) {
	n := pinTicks
	if z.Type == Boss {
		n = 14
	}
	z.pin = w.Tick + n
}

// fan calls f for the cells in front of p, spreading out to reach, until something solid.
func (w *World) fan(p *Player, reach, half float64, f func(x, y float64, cell int) bool) {
	s, c := math.Sincos(p.Aim + (w.rng.Float64()*2-1)*half)
	for d := 5.0; d < reach; d += 4 {
		x, y := p.X+c*d, p.Y+s*d
		if !f(x, y, At(x, y)) {
			return
		}
	}
}

// freeze blows frost: monsters stop for good, and shatter when hit hard enough.
func (w *World) freeze(p *Player) {
	if w.Tick%5 == 0 {
		w.ev(EvFrost, p.X, p.Y, p.Idx, 0)
	}
	w.fan(p, 58, 0.24, func(x, y float64, n int) bool {
		w.Fire[n] = 0
		if w.Map[n] == Water && w.rng.IntN(3) == 0 {
			w.Map[n] = Ice
			w.dirty = true
			w.ev(EvFreeze, x, y, p.Idx, 0)
		}
		for i := range w.Gifts {
			if w.Gifts[i].c == n {
				w.Gifts[i].t += 6 // cold fingers
			}
		}
		if b := w.bundleAt(n); b != nil && b.Fuse > 0 {
			b.Fuse = 0 // the oldest trick of the bomb squad
			w.ev(EvFreeze, x, y, p.Idx, 0)
		}
		if q := w.santaAt(x, y, p); q != nil {
			q.Burn, q.CarryFuse = 0, 0
			if q.chill += 2; q.chill > 50 {
				q.chill, q.stuck = 0, 70
				w.ev(EvFreeze, q.X, q.Y, p.Idx, 1)
			}
		}
		if z := w.Occ[n]; z != nil {
			z.Burn = 0
			if z.chill++; z.chill > 7+z.HP/2 && z.frozen < w.Tick {
				z.chill = 0
				z.frozen = w.Tick + frozenTicks
				if z.Type == Boss {
					z.frozen = w.Tick + 40
				}
				z.lastBy = p.Idx
				w.ev(EvFreeze, z.X, z.Y, p.Idx, 1)
			}
		}
		return w.Map[n] < Solid
	})
}

const (
	zapReach = 90.0
	zapHop   = 26.0
	zapMax   = 9
)

// zap plugs the Christmas lights into the horde. The current jumps on while it finds somebody near;
// Santas standing too close are somebody.
func (w *World) zap(p *Player) bool {
	var hit []*Zombie
	fx, fy := p.X, p.Y
	burnt := map[*Player]bool{p: true}
	for len(hit) < zapMax {
		var best *Zombie
		bd := zapHop
		if len(hit) == 0 {
			bd = zapReach
		}
		for _, z := range w.Zombies {
			d := math.Hypot(z.X-fx, z.Y-fy)
			if z.Dead || d >= bd || containsZ(hit, z) {
				continue
			}
			if len(hit) == 0 && (math.Abs(math.Remainder(math.Atan2(z.Y-fy, z.X-fx)-p.Aim, 2*math.Pi)) > 0.55 || !w.Clear(p, z.X, z.Y)) {
				continue
			}
			best, bd = z, d
		}
		if best == nil {
			break
		}
		w.Events = append(w.Events, Event{Kind: EvZap, X: fx, Y: fy, X2: best.X, Y2: best.Y, Who: p.Idx, N: len(hit)})
		hit = append(hit, best)
		fx, fy = best.X, best.Y
		for _, q := range w.Players {
			if !q.Dead && !burnt[q] && math.Hypot(q.X-fx, q.Y-fy) < 13 {
				burnt[q] = true
				q.stuck = max(q.stuck, 12)
				q.pushedBy = p.Idx
				w.Events = append(w.Events, Event{Kind: EvZap, X: fx, Y: fy, X2: q.X, Y2: q.Y, Who: p.Idx, N: 1})
				w.hurtPlayer(q, 9, p.Idx, -1)
			}
		}
	}
	for _, z := range hit {
		d := 2
		if w.Map[z.Cell] == Water {
			d = 5
		}
		if z.t < 30 {
			z.t += 12
			z.tt = max(z.tt, z.t)
		}
		w.cause = BySpecial
		w.hurtZombie(z, w.trapped(z, d), p.Idx, false)
	}
	return len(hit) > 0
}

func containsZ(zs []*Zombie, z *Zombie) bool {
	for _, o := range zs {
		if o == z {
			return true
		}
	}
	return false
}

// ---------------- tools ----------------

// tool uses what p has in the left hand, except the baubles, which are thrown.
func (w *World) tool(p *Player, pressed bool) {
	switch p.Tool() {
	case TBite, TSock:
		w.swing(p, pressed)
	case TChainsaw:
		w.saw(p)
	case THammer:
		w.hammer(p)
	case TBlower:
		w.blow(p)
	case TSabre:
		w.slash(p)
	}
}

// saw cuts whatever is in front, and every kill oils it.
func (w *World) saw(p *Player) {
	p.actCD, p.ToolT = 3, 5
	s, c := math.Sincos(p.Aim)
	if w.Tick%9 < 3 {
		w.ev(EvSaw, p.X+c*9, p.Y+s*9, p.Idx, 0)
	}
	w.spend(p, Tools, 3)
	bit := false
	for _, z := range w.Zombies {
		if _, _, ok := p.before(z.X, z.Y, 16); !ok || z.Dead {
			continue
		}
		bit = true
		w.aimAt(c, s)
		z.t = max(z.t, 10)
		z.tt = max(z.tt, z.t)
		w.cause = ByHand
		w.hurtZombie(z, w.trapped(z, 1), p.Idx, true)
		p.stain(0.012)
		if it := p.slot(TChainsaw); z.Dead && it != nil {
			it.N = min(2*weaponAmmo[TChainsaw], it.N+16)
		}
	}
	for _, q := range w.Players {
		if _, _, ok := p.before(q.X, q.Y, 12); ok && q != p && !q.Dead {
			w.aimAt(c, s)
			q.push(c*0.6, s*0.6)
			q.pushedBy = p.Idx
			w.hurtPlayer(q, 4, p.Idx, -1)
		}
	}
	if n := p.Target(); !bit && !p.Up {
		switch w.Map[n] {
		case Wood, Tree:
			w.damage(n, 60, p.Idx)
		case Parcel, Yule: // told you not to run with it
			w.damage(n, 1, p.Idx)
		}
	}
	p.push(c*0.12, s*0.12)
}

// hammer breaks the ground open, whatever stands on it.
func (w *World) hammer(p *Player) {
	p.actCD, p.ToolT = 15, 12
	n := p.Target()
	x, y := XY(n)
	w.ev(EvHammer, x, y, p.Idx, 0)
	w.spend(p, Tools, 1)
	for _, z := range w.Zombies {
		if math.Hypot(z.X-x, z.Y-y) < 24 && z.t < 45 {
			z.t += 16
			z.tt = max(z.tt, z.t)
		}
	}
	for _, q := range w.Players {
		if d := math.Hypot(q.X-x, q.Y-y); q != p && !q.Dead && d < 18 {
			q.push((q.X-x)/(d+1), (q.Y-y)/(d+1))
			q.pushedBy = p.Idx
		}
	}
	if z := w.Occ[n]; z != nil {
		w.cause = ByHand
		w.hurtZombie(z, 2, p.Idx, true)
	}
	switch t := w.Map[n]; {
	case t == Tree || t == Wood || t == Parcel:
		w.damage(n, 999, p.Idx)
	case t == Ice:
		w.Map[n] = Water
	case (t == Snow || t == Rubble) && w.bundleAt(n) == nil && w.pbox[n] == 0 && !w.Naughty(n):
		w.Map[n], w.Pick[n], w.Fire[n] = Pit, PickNone, 0
	default:
		return
	}
	w.dirty = true
}

// blow sweeps everything loose ahead of p. If there is fire in the wind, the wind is on fire.
func (w *World) blow(p *Player) {
	p.actCD, p.ToolT = 4, 6
	w.spend(p, Tools, 4)
	s, c := math.Sincos(p.Aim)
	if w.Tick%8 < 4 {
		w.ev(EvBlow, p.X, p.Y, p.Idx, 0)
	}
	reach := func(x, y float64) bool {
		dx, dy := x-p.X, y-p.Y
		d := math.Hypot(dx, dy)
		return d < 56 && d > 0.1 && (dx*c+dy*s)/d > 0.86
	}
	hot := false
	for d := 6.0; d < 56; d += 4 {
		n := At(p.X+c*d, p.Y+s*d)
		if w.Fire[n] > 0 {
			hot = true
		} else if hot && w.rng.IntN(6) == 0 {
			w.ignite(n, p.Idx)
		}
		if w.Map[n] >= Solid {
			break
		}
	}
	for _, z := range w.Zombies {
		hot = hot || z.Burn > 0 && reach(z.X, z.Y)
	}
	for _, z := range w.Zombies {
		if z.Dead || !reach(z.X, z.Y) || !w.Clear(p, z.X, z.Y) {
			continue
		}
		z.lastBy = p.Idx
		if hot {
			w.burnZ(z, p.Idx)
		}
		if w.rng.IntN(3) == 0 {
			w.shove(z, c, s, 1)
		}
	}
	for _, q := range w.Players {
		if q != p && !q.Dead && reach(q.X, q.Y) {
			q.push(c*0.7, s*0.7)
			q.pushedBy = p.Idx
		}
	}
	for _, b := range w.Bundles {
		if b.Z == 0 && b.fly == 0 && reach(b.X, b.Y) {
			b.vx, b.vy, b.fly, b.Z, b.by = c*1.8, s*1.8, tossTicks, 1, p.Idx
		}
	}
	for _, g := range w.Grenades {
		if reach(g.X, g.Y) {
			g.VX += c * 0.4
			g.VY += s * 0.4
		}
	}
	for _, d := range w.Drops {
		if nx, ny := d.X+c*3, d.Y+s*3; reach(d.X, d.Y) && w.Map[At(nx, ny)] < Solid {
			d.X, d.Y = nx, ny
		}
	}
}
