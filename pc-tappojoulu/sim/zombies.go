package sim

import "math"

const (
	Krampus = iota
	Elf
	Troll
	Snowman
	Boss
)

// Balance follows the C64 version; its 50 Hz timers are scaled to 60 Hz.
var (
	zStep   = [5]int{18, 10, 23, 25, 24} // ticks per cell
	ZombHP  = [5]int{5, 3, 14, 6, 60}
	zStag   = [5]int{7, 5, 4, 8, 0}
	zDmg    = [5]int{5, 4, 9, 5, 18}
	zWall   = [5]int{5, 4, 14, 5, 60}
	floorCo = [7]int32{Ice: 1, Snow: 1, Pit: 3, Spike: 3, Water: 2, Spawn: 1, Rubble: 1}
	nb4     = [4]int{1, W, -1, -W}
)

type Zombie struct {
	ID     int // counts up from 1
	Type   int
	HP     int
	Cell   int
	X, Y   float64 // drawn position, glides between cells
	fx, fy float64
	t, tt  int // ticks left of the current step, and its length
	gnaw   int // tick until which it is busy with a crate
	climb  int // progress up a rock somebody stands on
	Left   bool
	Frame  int
	Dir    float64 // where it is heading
	Look   float64 // smoothed Dir, for the front end
	Flash  int
	Owner  int  // index of the dead player steering it, or -1
	done   bool // reached its owner's flag, attacks normally again
	Dead   bool
	MaxHP  int
	Burn   int // ticks of being on fire left
	Bite   int // counts down after an attack, for the animation
	burnBy int
	lastBy int
	charge int
	pin    int // tick until which it is nailed to the ground
	frozen int // tick until which it is a block of ice
	chill  int
	lane   int   // which of the ways to the tree it takes
	jam    int   // ticks it has been stuck in a queue or in pits, forgotten little by little
	lured  int   // steps it has taken towards lights nobody had touched yet
	Limp   int   // stabs in the feet
	over   bool  // on its way across the mountains
	hoofed int   // tick until which the reindeer leave it alone
	rammed int   // when a mecha may run it over again
	sawn   int   // and the saw blade that just went through
	from   int32 // how far it had to go when it went up there
}

const inf = int32(1) << 29

// Field holds the cheapest travel cost from every cell to the goals.
type Field [NC]int32

func (w *World) enter(c int) int32 {
	if w.high {
		return w.enterOver(c)
	}
	t := w.Map[c]
	if t == Border {
		return inf
	}
	if w.careful && w.Naughty(c) {
		return 400
	}
	if t == Yule || t == Hulk {
		return 1
	}
	if t == Rock && w.careful && w.Phase == Day && !w.laden { // a Santa gets over it, if slowly
		return 30
	}
	if !w.careful && (t == Rock || t == Wood) && w.Ramp[c] >= pile {
		return pileCost
	}
	if !w.careful && t == Rock && w.Rules.Climb > 0 {
		return int32(w.Rules.RockCost)
	}
	if w.careful && (w.Phase == Night || w.laden) && t >= Solid {
		return 400
	}
	if w.careful && w.Phase == Day { // do not tear down what is already built, rather leap over the spikes
		if t == Wood || t == Parcel {
			return 90
		} else if t == Spike {
			return 12
		}
	}
	if t == Parcel && w.Under(c) == Tree { // on a wall they are as much in the way as the wall is
		return int32(w.Rules.GiftCost)
	}
	if t == Wood {
		return int32(w.Rules.CrateCost)
	}
	if t >= Solid && w.Rules.Fan > 0 && !w.careful { // rocks and trees are no weaker than crates
		return max(int32(w.Rules.CrateCost), 4+int32(w.HP[c])/6)
	}
	if t >= Solid {
		return 4 + int32(w.HP[c])/6
	}
	if w.careful && (t == Spike || w.Fire[c] > 0) {
		return 150
	}
	if t == Pit || t == Spike {
		return int32(w.Rules.PitCost)
	}
	if w.ground != nil && !w.careful {
		return floorCo[t] + int32(w.ground[c])
	}
	return floorCo[t]
}

// MaxLanes is the most ways the horde can spread over.
const MaxLanes = 6

// lanes is how many ways there are to the tree.
func (w *World) lanes() int { return clamp(int(w.Rules.Fan), 1, MaxLanes) }

// roughen gives every lane its own idea of where the snow is deep, so that the horde comes on a broad
// front. A wall with a gap brings all of them together again. Lane 0 takes the shortest way.
func (w *World) roughen() {
	const step = 6
	for l := 1; l < w.lanes(); l++ {
		var k [H/step + 2][W/step + 2]float64
		for y := range k {
			for x := range k[y] {
				k[y][x] = w.rng.Float64() * w.Rules.Stray
			}
		}
		for c := range NC {
			x, y := c%W, c/W
			fx, fy := float64(x%step)/step, float64(y%step)/step
			x, y = x/step, y/step
			v := (k[y][x]*(1-fx)+k[y][x+1]*fx)*(1-fy) + (k[y+1][x]*(1-fx)+k[y+1][x+1]*fx)*fy
			w.rough[l][c] = uint8(max(0, v-w.Rules.Stray*0.15))
		}
	}
	w.dirty = true
}

// toLane makes enter and downhill see the ground as lane l does, until the returned function is called.
func (w *World) toLane(l int) func() {
	w.toTree, w.ground = true, &w.rough[l]
	return func() { w.toTree, w.ground = false, nil }
}

// buckets is Dial's queue for solve: slot d%len holds the cells at distance d. No step may cost
// len(buckets) or more.
type buckets [512][]int16

func (w *World) solve(f *Field, goals []int) {
	for i := range f {
		f[i] = inf
	}
	var cost [NC]int32 // of stepping into a cell; 0 for never
	for c, t := range w.Map {
		if w.passable(t) {
			cost[c] = w.enter(c)
		}
	}
	q := &w.queue
	n := 0
	for _, g := range goals {
		f[g] = 0
		q[0] = append(q[0], int16(g))
		n++
	}
	for at := int32(0); n > 0; at++ {
		slot := &q[at%int32(len(q))]
		for i := 0; i < len(*slot); i++ {
			c := int((*slot)[i])
			n--
			if f[c] != at {
				continue // found a shorter way meanwhile
			}
			e := cost[c]
			if e == 0 || e >= inf {
				continue
			}
			for _, o := range nb4 {
				if c := c + o; c >= 0 && c < NC && cost[c] > 0 && at+e < f[c] {
					f[c] = at + e
					j := (at + e) % int32(len(q))
					q[j] = append(q[j], int16(c))
					n++
				}
			}
		}
		*slot = (*slot)[:0]
	}
}

// passable tells whether a route may go through t, digging or chewing if need be.
func (w *World) passable(t uint8) bool {
	return (t != Border || w.high) && (t != Yule && t != Hulk || w.toTree)
}

func (w *World) updateFlow() {
	w.flowAge++
	if !w.dirty && !w.moved || w.flowAge < 6 {
		return
	}
	changed := w.dirty
	w.dirty, w.moved, w.overOK = false, false, false
	w.flowAge = 0
	var goals []int
	for _, p := range w.Players {
		if !p.Dead {
			goals = append(goals, At(p.X, p.Y))
		}
	}
	w.solve(&w.Flow, goals)
	for _, p := range w.Players {
		if p.Dead && p.Flag >= 0 {
			w.solve(&p.field, []int{p.Flag})
		}
	}
	if !changed && w.TreeHP > 0 {
		return
	}
	w.Ways = w.Ways[:0]
	way := func(f *Field) {
		if w.Phase == Day {
			for _, s := range w.Spawners[:w.NSpawners] {
				w.Ways = append(w.Ways, w.Trace(f, s))
			}
		}
	}
	if w.TreeHP <= 0 {
		way(&w.Flow)
	} else {
		for l := range w.lanes() {
			back := w.toLane(l)
			w.solve(&w.Lanes[l], w.bait())
			way(&w.Lanes[l])
			back()
		}
	}
	w.Route = w.Route[:0]
	seen := map[int]bool{}
	for _, way := range w.Ways {
		for _, c := range way {
			if !seen[c] && w.Map[c] != Yule {
				seen[c] = true
				w.Route = append(w.Route, c)
			}
		}
	}
}

// bait is what the horde is after: the tree, and a mecha that somebody has left alone.
func (w *World) bait() []int {
	at := YuleCells[:]
	for c, t := range w.Map {
		if t == Hulk {
			at = append(at[:len(at):len(at)], c)
		}
	}
	return at
}

// Trace follows a field downhill from c to its goal.
func (w *World) Trace(f *Field, c int) (path []int) {
	for range 300 {
		if f[c] == 0 || f[c] >= inf {
			break
		}
		c = w.downhill(f, c, 0)
		if c < 0 {
			break
		}
		path = append(path, c)
	}
	return
}

// downhill returns the best neighbour; k rotates which one wins a tie.
func (w *World) downhill(f *Field, c, k int) int {
	best, bd := -1, inf
	for i := range 4 {
		n := c + nb4[(i+k)&3]
		if n < 0 || n >= NC || !w.passable(w.Map[n]) || f[n] >= inf {
			continue
		}
		if d := f[n] + w.enter(n); d < bd {
			best, bd = n, d
		}
	}
	return best
}

// Field returns the route map a dead player's flag gives its squad.
func (p *Player) FlagField() *Field { return &p.field }

func (w *World) pickType() int {
	k, n := w.rng.IntN(64), w.NightNo
	b := 0
	if n >= 4 {
		b = min(14, n+2) + clamp(n-12, 0, 20)
	}
	switch {
	case k < b:
		return Troll
	case n >= 3 && k < b+8:
		return Snowman
	case n >= 2 && k < b+8+n*3:
		return Elf
	}
	return Krampus
}

func (w *World) updateSpawning() {
	if w.ToSpawn == 0 {
		w.lastSpawn++
		return
	}
	if w.spawnT--; w.spawnT > 0 {
		return
	}
	iv := float64(max(12, 44-4*w.NightNo)+w.rng.IntN(16)) * w.Rules.SpawnGap / w.crowd() / w.gentle()
	if w.ToSpawn*3 <= w.wave {
		iv *= 1 - w.Rules.Rush
	}
	late := max(0, w.NightNo-8) // the C64 curve flattens here; keep turning the screw
	w.spawnT = max(2, int(iv*pow(0.88, float64(late))))
	if len(w.Zombies) >= 40+25*(len(w.Players)-1)+5*late {
		return
	}
	s := w.Spawners[w.rng.IntN(w.NSpawners)]
	if w.Occ[s] != nil {
		w.press(s)
	}
	w.SpawnZombie(s, w.pickType())
}

// SpawnZombie puts one zombie into cell c if it is free.
func (w *World) SpawnZombie(c, typ int) *Zombie {
	if w.Occ[c] != nil || w.pbox[c] > 0 {
		return nil
	}
	x, y := XY(c)
	hp := int(float64(ZombHP[typ])*(1+w.Rules.Tough*float64(max(0, w.NightNo-1))) + 0.5)
	w.zombies++
	z := &Zombie{ID: w.zombies, Type: typ, HP: hp, MaxHP: hp, lastBy: -1, burnBy: -1, Cell: c, X: x, Y: y, fx: x, fy: y, t: 12, tt: 12, Owner: -1, Left: c%W > W/2}
	z.lane = w.rng.IntN(w.lanes())
	w.Occ[c] = z
	w.Zombies = append(w.Zombies, z)
	if typ != Boss {
		w.ToSpawn = max(0, w.ToSpawn-1)
	}
	return z
}

func (w *World) updateZombies() {
	for _, z := range w.Zombies {
		if z.Dead {
			continue
		}
		if z.Flash > 0 {
			z.Flash--
		}
		if z.Bite > 0 {
			z.Bite--
		}
		if z.Burn > 0 {
			if z.Burn--; z.Burn%45 == 0 {
				w.cause = ByFire
				w.hurtZombie(z, 1, z.burnBy, false)
			}
			if z.Burn%30 == 0 && w.rng.IntN(7) == 0 { // a running torch
				w.ignite(z.Cell+nb4[w.rng.IntN(4)], z.burnBy)
			}
			if z.Dead {
				continue
			}
			z.t -= w.Tick % 2 // and in a hurry
		}
		z.t--
		if z.t <= 0 {
			w.stepZombie(z)
			if z.Dead {
				continue
			}
		}
		x, y := XY(z.Cell)
		k := clampf(float64(z.t)/float64(max(1, z.tt)), 0, 1)
		z.X, z.Y = x+(z.fx-x)*k, y+(z.fy-y)*k
	}
	keep := w.Zombies[:0]
	for _, z := range w.Zombies {
		if !z.Dead {
			keep = append(keep, z)
		}
	}
	for i := len(keep); i < len(w.Zombies); i++ {
		w.Zombies[i] = nil
	}
	w.Zombies = keep
}

func clampf(v, a, b float64) float64 { return math.Max(a, math.Min(b, v)) }

// Stride is the phase of the walk cycle, 0..1.
func (z *Zombie) Stride() float64 {
	if z.X == z.fx && z.Y == z.fy {
		return float64(z.Frame) / 2
	}
	k := 1 - clampf(float64(z.t)/float64(max(1, z.tt)), 0, 1)
	return math.Mod(float64(z.Frame)/2+k/2, 1)
}

// wait keeps the zombie in place for n ticks.
func (z *Zombie) wait(n int) {
	z.fx, z.fy = XY(z.Cell)
	z.t, z.tt = n, n
}

const dizzy = 100 // ticks the boss sees stars after charging into a crate

func (w *World) stepZombie(z *Zombie) {
	step := int(float64(zStep[z.Type])/w.Rules.Pace + 0.5)
	if z.Type == Boss {
		step = w.stepBoss(z)
	}
	whole := step
	if z.Limp > 0 {
		step = int(float64(step)/max(0.5, 1-w.Rules.Limp*float64(z.Limp)) + 0.5)
	}
	if h := w.hot(z.Cell); w.Map[z.Cell] == Water {
		z.Burn = 0
	} else if h == 2 || h == 1 && w.rng.IntN(5) == 0 {
		w.burnZ(z, z.burnBy)
	}
	if z.frozen > w.Tick {
		z.wait(8)
		return
	}
	// A Santa next door is always worth stopping for.
	for _, o := range nb4 {
		c := z.Cell + o
		if w.pbox[c] == 0 {
			continue
		}
		for _, p := range w.Players {
			if !p.Dead && p.touches(c) && p.Up && z.climb < climbTime && z.Type != Boss {
				z.climb += 20 // climbing on each other
				z.Bite = 16
				z.wait(20)
				return
			}
			if !p.Dead && p.touches(c) {
				if p.X < z.X-1 {
					z.Left = true
				} else if p.X > z.X+1 {
					z.Left = false
				}
				z.Bite = 16
				z.Dir = math.Atan2(p.Y-z.Y, p.X-z.X)
				if z.Type == Boss {
					w.slam(z)
					z.wait(70)
					return
				}
				if p.safe == 0 {
					p.safe = 14
					w.aimAt(p.X-z.X, p.Y-z.Y)
					w.hurtPlayer(p, int(float64(zDmg[z.Type])*w.Rules.Bite+0.5), -1, z.Owner)
					if z.Burn > 0 {
						w.burnP(p)
					}
					if z.Type == Troll {
						p.push((p.X-z.X)/3, (p.Y-z.Y)/3)
					}
				}
				z.Frame ^= 1
				z.wait(36)
				return
			}
		}
	}
	if z.pin > w.Tick {
		z.wait(8)
		return
	}
	home := w.home(z)
	f := home
	if z.Owner >= 0 && !z.done {
		if p := w.Players[z.Owner]; p.Flag >= 0 {
			f = &p.field
			if f[z.Cell] <= 2 {
				z.done = true
				f = home
			}
		}
	}
	if z.over && w.Map[z.Cell] < Solid && home[z.Cell] < z.from { // past the jam
		z.over = false
	}
	if z.over {
		f = w.over()
	}
	k := w.rng.IntN(4)
	if w.Rules.Herd > 0 && w.rng.Float64() < w.Rules.Herd {
		k = 0 // as in Trace
	}
	back := func() {}
	if f == &w.Lanes[z.lane] {
		back = w.toLane(z.lane)
	} else if z.over {
		back = w.toOver()
	}
	n := w.downhill(f, z.Cell, k)
	back()
	if len(w.lit) > 0 && w.Rules.Lure > 0 && z.Type != Boss && z.Burn == 0 && !z.over {
		if c := w.party(z); c == z.Cell {
			z.Bite = 16
			z.wait(16 + w.rng.IntN(8))
			return
		} else if c >= 0 {
			n = c
		}
	}
	if w.Rules.Heap > 0 && z.Type != Boss && !z.over && w.trample(z, f) {
		return
	}
	if w.Rules.Jam > 0 && z.Type != Boss && z.jam > impatient {
		if was := z.over; w.mount(z, home) {
			return
		} else if z.over != was { // from now on it goes another way
			z.wait(1)
			return
		}
	}
	if n < 0 { // nobody left to eat: mill around
		n = z.Cell + nb4[k]
		if w.Map[n] >= Solid || w.Occ[n] != nil || w.rng.IntN(3) > 0 {
			z.wait(step)
			return
		}
	}
	if o := w.Occ[n]; z.Type == Boss && o != nil && o.Type != Boss {
		w.aimAt(float64(n%W-z.Cell%W), float64(n/W-z.Cell/W))
		w.cause = ByOwn
		w.hurtZombie(o, 99, -1, true) // tramples its own
	}
	if w.Occ[n] != nil || w.pbox[n] > 0 {
		// Queue jumped by someone: take any other open cell that is not uphill.
		alt := -1
		for i := range 4 {
			c := z.Cell + nb4[(i+k)&3]
			if w.Occ[c] != nil || w.pbox[c] > 0 {
				continue
			}
			if w.Map[c] < Solid && f[c] <= f[z.Cell] || z.over && w.mountain(c) && f[c] <= f[z.Cell]+3 { // up beside each other
				alt = c
				break
			}
		}
		if alt < 0 {
			if o := w.Occ[n]; o != nil && w.swap(z, o, f, step) {
				return
			}
			if o := w.Occ[n]; o != nil && f != home && f[z.Cell] <= 6 {
				z.done = true // the crowd at the flag is as close as it gets
			}
			z.wait(step/2 + w.rng.IntN(4))
			z.jam += z.t
			return
		}
		n = alt
	}
	if d := n - z.Cell; d == 1 {
		z.Left = false
	} else if d == -1 {
		z.Left = true
	}
	z.Frame ^= 1
	z.Dir = math.Atan2(float64(n/W-z.Cell/W), float64(n%W-z.Cell%W))
	if w.Map[n] >= Solid && !w.scales(z, n) {
		x, y := XY(n)
		w.ev(EvThud, x, y, 0, 0)
		if w.Map[n] == Parcel && w.Rules.Lure > 0 && z.Type != Boss && z.Burn == 0 {
			w.unwrap(n)
			z.wait(20)
			return
		}
		if w.Map[n] == Wood && z.charge > 0 && w.Rules.Lure > 0 { // head first into a crate
			w.damage(n, 999, z.Owner)
			z.charge = 0
			z.gnaw = w.Tick + dizzy
			w.ev(EvDizzy, z.X, z.Y, 0, 0)
			z.wait(dizzy)
			return
		}
		if w.Map[n] == Wood {
			z.gnaw = w.Tick + 40
		}
		w.damage(n, zWall[z.Type], z.Owner)
		if z.Burn > 0 && flammable(w.Map[n]) {
			w.ignite(n, z.burnBy)
		}
		z.Bite = 16
		z.wait(26)
		return
	}
	z.climb = 0
	if w.Map[n] >= Solid && w.Map[z.Cell] < Solid { // up
		if step = int(w.Rules.Climb * TPS); w.Ramp[n] >= pile {
			step /= 3
		}
		w.ev(EvClimb, z.X, z.Y, 0, n)
	}
	z.fx, z.fy = XY(z.Cell)
	w.Occ[z.Cell] = nil
	z.Cell = n
	w.Occ[n] = z
	if t := w.Map[n]; t == Pit || t == Spike {
		step = int(float64(step) * w.Rules.PitHold)
		if w.sharp(n) && w.Rules.SpikeHold > 0 {
			step = int(float64(step) * w.Rules.SpikeHold)
		}
		z.jam += int(float64(whole) * w.Rules.PitHold) // the whole queue crawls; nobody blames the wounded
	} else {
		if !z.over {
			z.jam = z.jam * 3 / 4
		}
		if t == Water {
			step *= 2
		}
	}
	z.t, z.tt = step, step
	if w.sharp(n) {
		w.impale(z)
	}
}

// trapped is the damage a bullet or a blast does to z: down in a pit there is nowhere to go.
func (w *World) trapped(z *Zombie, dmg int) int {
	k := 1.0
	if t := w.Map[z.Cell]; t == Pit || t == Spike {
		k = w.Rules.PitWound
	}
	if z.gnaw > w.Tick {
		k *= w.Rules.Splinter
	}
	if z.frozen > w.Tick {
		k *= 3
	}
	return int(float64(dmg)*k + 0.5)
}

// Frozen tells whether z is a block of ice, Pinned whether it is nailed down.
func (w *World) Frozen(z *Zombie) bool { return z.frozen > w.Tick }
func (w *World) Pinned(z *Zombie) bool { return z.pin > w.Tick }

func (w *World) hurtZombie(z *Zombie, dmg, by int, big bool) {
	if z.Dead {
		return
	}
	z.HP -= dmg
	if by >= 0 {
		z.lastBy = by
	}
	if z.HP > 0 {
		if z.t < 45 {
			z.t += zStag[z.Type]
			z.tt = max(z.tt, z.t)
		}
		z.Flash = 3
		w.ev(EvHit, z.X, z.Y, by, z.Type)
		return
	}
	z.Dead = true
	w.Occ[z.Cell] = nil
	w.Kills++
	w.KillsBy[w.cause]++
	n := z.Type
	if big {
		n += 10
	} else if w.cause == BySpikes {
		n += 20
	}
	w.ev(EvKill, z.X, z.Y, by, n)
	if by >= 0 && by < len(w.Players) {
		p := w.Players[by]
		p.Kills++
		if !p.Dead {
			g := 4
			if z.Type == Troll {
				g = 10
			}
			p.Fury = min(100, p.Fury+g)
		}
	}
	for _, p := range w.Players {
		if d := math.Hypot(p.X-z.X, p.Y-z.Y); !p.Dead && d < 40 {
			p.stain(0.09 * (1 - d/40))
		}
	}
	if z.Type == Boss {
		for _, o := range [5]int{0, 2, -2, 2 * W, -2 * W} {
			if c := z.Cell + o; c > 0 && c < NC {
				w.booms = append(w.booms, boom{c, 2, 4 + w.rng.IntN(24), by})
			}
		}
		w.addDrop(loaded(WRocket), z.X, z.Y)
		if w.Rules.Presents > 0 {
			w.addDrop(loaded(w.randomWeapon()), z.X, z.Y+Cell)
		}
	} else if z.Type == Snowman {
		w.booms = append(w.booms, boom{z.Cell, 1, 4, by})
	} else if w.Map[z.Cell] == Snow && w.Pick[z.Cell] == 0 && !w.Naughty(z.Cell) {
		if k := w.rng.IntN(256); k < 7 {
			w.Pick[z.Cell] = PickBaubles
		} else if k < 11 {
			w.addDrop(loaded(w.randomWeapon()), z.X, z.Y)
		}
	}
}

// ---------------- the dead steer the horde ----------------

const orderCutoff = 45 * TPS // orders end this long after the last spawn, so a night cannot stall

// OrdersOpen tells whether dead players may still hold zombies at a flag.
func (w *World) OrdersOpen() bool { return w.Phase == Night && w.lastSpawn < orderCutoff }

// Squad lists the zombies player i steers.
func (w *World) Squad(i int) (s []*Zombie) {
	for _, z := range w.Zombies {
		if z.Owner == i && !z.Dead {
			s = append(s, z)
		}
	}
	return
}

func (w *World) updateSquads() {
	dead := 0
	for i, p := range w.Players {
		if p.Dead {
			dead++
		}
		if p.Flag >= 0 && (!p.Dead || !w.OrdersOpen()) {
			p.Flag = -1
		}
		if !p.Dead {
			for _, z := range w.Squad(i) {
				z.Owner = -1
			}
		}
	}
	if dead == 0 || w.Tick%20 != 0 {
		return
	}
	quota := clamp(len(w.Zombies)/(dead+1), 3, 12)
	for i, p := range w.Players {
		if p.Dead {
			w.recruit(i, quota-len(w.Squad(i)))
		}
	}
}

// recruit hands the n masterless zombies closest to the cursor to player i.
func (w *World) recruit(i, n int) {
	p := w.Players[i]
	for ; n > 0; n-- {
		var best *Zombie
		bd := math.Inf(1)
		for _, z := range w.Zombies {
			if d := math.Hypot(z.X-p.X, z.Y-p.Y); !z.Dead && z.Owner < 0 && d < bd {
				best, bd = z, d
			}
		}
		if best == nil {
			return
		}
		best.Owner, best.done = i, false
	}
}

func (w *World) setFlag(i, c int) {
	p := w.Players[i]
	x, y := clamp(c%W, 1, W-2), clamp(c/W, 1, H-2)
	p.Flag = C(x, y)
	w.solve(&p.field, []int{p.Flag})
	for _, z := range w.Squad(i) {
		z.done = false
	}
	fx, fy := XY(p.Flag)
	w.ev(EvFlag, fx, fy, i, 1)
}

// home is the field that leads z to what it is after.
func (w *World) home(z *Zombie) *Field {
	if w.TreeHP > 0 && z.Type != Elf && z.Type != Boss && !w.lured(z) { // elves and the boss hunt Santas
		return &w.Lanes[z.lane]
	}
	return &w.Flow
}

// heading is the field z follows right now.
func (w *World) heading(z *Zombie) *Field {
	if z.over {
		return w.over()
	}
	if z.Owner >= 0 && !z.done {
		if p := w.Players[z.Owner]; p.Flag >= 0 {
			return &p.field
		}
	}
	return w.home(z)
}

// swap lets two monsters on different ways pass that have met head-on, or both would wait for ever. f is the way of z.
func (w *World) swap(z, o *Zombie, f *Field, step int) bool {
	g := w.heading(o)
	if g == f || o.Type == Boss || w.TreeHP <= 0 || w.Frozen(o) || w.Pinned(o) || w.Map[z.Cell] == Spike || w.Map[o.Cell] == Spike ||
		w.Map[z.Cell] >= Solid || w.Map[o.Cell] >= Solid || g[z.Cell] >= g[o.Cell] {
		return false
	}
	z.fx, z.fy = XY(z.Cell)
	o.fx, o.fy = XY(o.Cell)
	z.Cell, o.Cell = o.Cell, z.Cell
	w.Occ[z.Cell], w.Occ[o.Cell] = z, o
	z.t, z.tt, o.t, o.tt = step, step, step, step
	return true
}

const (
	pile     = 3  // this many trampled bodies make a ramp
	pileCost = 15 // for the route, of going over one, in cells
)

// scales tells whether z can go up on the solid cell n: a rock always is a matter of time, a palisade takes a ramp.
// Up there it is one level.
func (w *World) scales(z *Zombie, n int) bool {
	switch t := w.Map[n]; {
	case z.over && w.mountain(n):
		return true
	case w.Rules.Climb <= 0 || t != Rock && t != Wood:
		return false
	case t == Rock || w.Ramp[n] >= pile:
		return true
	}
	return w.Map[z.Cell] >= Solid && z.Type != Boss
}

// Height is how high up z stands: 0 on the ground, 1 on a rock or a palisade.
func (z *Zombie) Height(w *World) float64 {
	h := func(c int) float64 { return float64(bit(w.Map[c] >= Solid)) }
	k := clampf(float64(z.t)/float64(max(1, z.tt)), 0, 1)
	return h(At(z.fx, z.fy))*k + h(z.Cell)*(1-k)
}

// trample is what a crowd does that is jammed at a rock or a palisade with the tree behind it: it treads the
// smallest ones down until the others can walk up on them.
func (w *World) trample(z *Zombie, f *Field) bool {
	if w.Map[z.Cell] >= Solid {
		return false
	}
	low, n := w.crowded(z)
	if n < int(w.Rules.Heap) || low == nil {
		z.climb = max(0, z.climb-5)
		return false
	}
	for _, o := range nb4 {
		c, to := z.Cell+o, z.Cell+2*o
		if to < 0 || to >= NC || w.Map[c] != Rock && w.Map[c] != Wood || !w.passable(w.Map[to]) || f[to] >= f[z.Cell] || w.Occ[c] != nil || w.pbox[c] > 0 {
			continue
		}
		w.tread(z, c, low)
		return true
	}
	return false
}

// crowded counts the monsters in and round z's cell, and finds the smallest of the others.
func (w *World) crowded(z *Zombie) (low *Zombie, n int) {
	for dy := -W; dy <= W; dy += W {
		for dx := -1; dx <= 1; dx++ {
			c := z.Cell + dy + dx
			if c < 0 || c >= NC || w.Occ[c] == nil {
				continue
			}
			n++
			if o := w.Occ[c]; o != z && o.Type != Boss && o.Type != Snowman && (low == nil || o.HP < low.HP) {
				low = o
			}
		}
	}
	return
}

// tread lets z up on c if enough bodies lie there, and tells whether it did. If not, it adds low to them in a while.
func (w *World) tread(z *Zombie, c int, low *Zombie) bool {
	z.Dir = math.Atan2(float64(c/W-z.Cell/W), float64(c%W-z.Cell%W))
	if w.Ramp[c] >= pile {
		z.fx, z.fy = XY(z.Cell)
		w.Occ[z.Cell], w.Occ[c] = nil, z
		z.Cell, z.climb = c, 0
		z.t = int(w.Rules.Climb*TPS) / 3
		z.tt = z.t
		w.ev(EvClimb, z.fx, z.fy, 0, c)
		return true
	}
	z.Bite = 16
	z.wait(20)
	if z.climb += 20; z.climb >= 60 {
		z.climb = 0
		x, y := XY(c)
		w.aimAt(x-low.X, y-low.Y)
		w.cause = ByOwn
		w.hurtZombie(low, low.HP, -1, false)
		if w.Ramp[c]++; w.Ramp[c] >= pile {
			w.dirty = true
		}
	}
	return false
}
