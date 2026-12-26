// Package sim is the whole game logic of Tappojoulu PC. It has no graphics or sound
// dependencies: the front end feeds Input in and reads World state and Events out.
package sim

import (
	"math"
	"math/rand/v2"
)

const (
	W, H       = 60, 30
	Cell       = 8
	NC         = W * H
	TPS        = 60
	MaxPlayers = 6
)

// Tiles. Everything >= Solid blocks movement and bullets.
const (
	Snow uint8 = iota
	Pit
	Spike
	Water
	Spawn
	Rubble
	Ice
	Solid  uint8 = 16
	Rock   uint8 = 16
	Tree   uint8 = 17
	Wood   uint8 = 18
	Parcel uint8 = 19
	Border uint8 = 20
	Yule   uint8 = 21 // the Christmas tree in the middle, 2x2
)

// MaxHP of each tile; spikes count uses.
var MaxHP = [22]int{Spike: 10, Rock: 120, Tree: 60, Wood: 60, Parcel: 20, Border: 9999}

type Phase int

const (
	Day Phase = iota
	Night
	Over
)

// Bundle kinds the sleigh delivers.
const (
	KWood uint8 = iota
	KSpike
	KParcel
	KPresent // a big one: turns into a Drop when it lands
)

var KindTile = [3]uint8{Wood, Spike, Parcel}

// Small pickups dropped by the horde.
const (
	PickNone uint8 = iota
	PickBaubles
	PickCane
)

// Bundle is a loose delivery lying on (or falling to) the ground.
type Bundle struct {
	Kind uint8
	N    int
	X, Y float64
	Z    float64 // height while parachuting
	Fuse int     // ticks to the bang, 0 = not lit

	vx, vy  float64
	fly, by int
}

type Sleigh struct {
	On    bool
	Evil  bool
	X, Y  float64
	Dir   float64
	drops []Bundle // sorted along the flight path
}

type Grenade struct {
	X, Y, VX, VY float64
	Fly, Fuse    int
	By           int
}

type boom struct {
	c, r, t, by int
}

type EvKind int

const (
	EvShot EvKind = iota
	EvSpark
	EvHit
	EvKill
	EvBoom
	EvDig
	EvPlace
	EvPick
	EvDeny
	EvHurt
	EvDie
	EvBreak
	EvHot
	EvRage
	EvThrow
	EvSleigh
	EvDrop
	EvLand
	EvNight
	EvDawn
	EvThud
	EvFlag
	EvTree // the Christmas tree takes N damage
	EvOver
	EvFlame
	EvIgnite
	EvLit
	EvImpale
	EvFall
	EvRocket
	EvFirework
	EvBoss
	EvSlam
	EvWeapon  // N is the weapon picked up
	EvEmpty   // N is the weapon thrown away
	EvPresent // N is GiftGun...
	EvRip     // paper flies
	EvDry     // the magazine of N is empty
	EvPump    // half a stroke of reloading: N -1 up, 1 down
	EvClimb   // a monster goes over a crate
	EvLift    // look what I got: N
	EvFrost
	EvFreeze // N 1: somebody
	EvHook   // to X2, Y2
	EvZap    // to X2, Y2, the N-th jump
	EvSpin
	EvSaw
	EvHammer
	EvBlow
	EvSwap // N is the weapon now in hand
	EvDash
	EvShove
	EvSwing
	EvHo // N picks the line
	EvWipe
	EvUnwrap // a parcel
	EvDizzy  // the boss
	EvHop    // onto a crate, off the shoulders of N
)

// Event tells the front end about something worth drawing or hearing.
type Event struct {
	Kind   EvKind
	X, Y   float64
	X2, Y2 float64
	Who    int
	N      int
	DX, DY float64 // direction of the blow, for the blood
}

// Toll is what has hurt the Santas: the horde, each other, or fire and spikes.
const (
	TollHorde = iota
	TollSantas
	TollGround
)

// Causes of a monster's death.
const (
	ByRifle = iota
	BySpecial
	ByBlast
	BySpikes
	ByFire
	ByHand // the shovel
	ByOwn  // trampled by the boss
	NCauses
)

type World struct {
	Drops           []*Drop
	nails           bool   // the ray in the air is a nail
	Gifts           []gift // parcels being unwrapped
	lit             []int  // where the lit spruces are
	KillsBy         [NCauses]int
	cause           int // of the damage being done
	Rules           Rules
	Toll            [3]int
	Mood            float64 // the director's factor on the size of a wave
	TreeHP, TreeMax int
	TreeHurt        int // ticks to show it
	Map             [NC]uint8
	HP              [NC]int
	Pick            [NC]uint8
	Occ             [NC]*Zombie
	pbox            [NC]int
	Fire            [NC]int // ticks of flame left
	Flow            Field
	Lanes           [MaxLanes]Field // the ways to the tree
	Ways            [][]int         // by day: where each of them leads from each gate
	rough           [MaxLanes][NC]uint8
	ground          *[NC]uint8 // the lane being looked at
	moved           bool       // a Santa went to another cell, nothing else changed
	flowAge         int
	toTree          bool // solve routes for someone who wants to eat the tree
	queue           buckets

	wave      int  // size of tonight's wave
	lastStood bool // the last stand has been used tonight
	dirty     bool

	Players  []*Player
	Zombies  []*Zombie
	Bundles  []*Bundle
	Grenades []*Grenade
	Rockets  []*Rocket
	booms    []boom
	Sleigh   Sleigh

	Phase     Phase
	Tick      int
	T         int // ticks left of the day
	sleighAt  int // T at which the sleigh comes; -1 once it has come
	NightNo   int
	Survived  int
	Kills     int
	ToSpawn   int
	spawnT    int
	lastSpawn int // ticks since the last zombie of the night spawned
	Spawners  [4]int
	NSpawners int
	Route     []int // daytime preview of the horde's route
	Msg       string
	MsgT      int
	Events    []Event

	WindX, WindY float64
	raids, raidT int
	bosses       int
	laden        bool // ... and with both hands full: cannot dig through
	careful      bool // solve routes for someone with a sense of self-preservation
	killMsg      string
	hitX, hitY   float64
	rng          *rand.Rand
}

func C(x, y int) int { return y*W + x }
func XY(c int) (float64, float64) {
	return float64(c%W)*Cell + Cell/2, float64(c/W)*Cell + Cell/2
}
func At(x, y float64) int {
	return C(clamp(int(x)/Cell, 0, W-1), clamp(int(y)/Cell, 0, H-1))
}
func clamp(v, a, b int) int { return max(a, min(b, v)) }

func (w *World) ev(k EvKind, x, y float64, who, n int) {
	w.Events = append(w.Events, Event{Kind: k, X: x, Y: y, Who: who, N: n, DX: w.hitX, DY: w.hitY})
}

// aimAt remembers which way the next wound sprays.
func (w *World) aimAt(x, y float64) {
	l := math.Hypot(x, y) + 1e-9
	w.hitX, w.hitY = x/l, y/l
}

func (w *World) say(s string, ticks int) { w.Msg, w.MsgT = s, ticks }

const firstDig = 20 * TPS

// New generates a world without players; call AddPlayer before the first Update.
func New(seed uint64) *World { return NewWith(seed, Default) }

// NewWith is New with other rules.
func NewWith(seed uint64, r Rules) *World {
	w := &World{Mood: 1, Rules: r, rng: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
	w.gen()
	if r.TreeHP > 0 {
		for _, c := range YuleCells {
			w.Map[c], w.HP[c], w.Pick[c] = Yule, 1, 0
		}
	}
	w.Phase = Day
	w.sleighAt = int(r.Build * TPS)
	w.T = firstDig + w.sleighAt
	w.roughen()
	w.setSpawners()
	w.dirty = true
	w.say("DAY: PROTECT THE CHRISTMAS TREE! DIG PITS ALONG THE MARKED WAY", 6*TPS)
	return w
}

func nearCenter(x, y int) bool { return x > 22 && x < 38 && y > 9 && y < 20 }

func (w *World) walk(tile uint8, n int) {
	x, y := 0, 0
	for ok := false; !ok; ok = !nearCenter(x, y) {
		x, y = 2+w.rng.IntN(W-4), 2+w.rng.IntN(H-4)
	}
	for ; n > 0; n-- {
		if !nearCenter(x, y) {
			w.Map[C(x, y)] = tile
			w.HP[C(x, y)] = MaxHP[tile]
		}
		switch w.rng.IntN(4) {
		case 0:
			x = min(x+1, W-3)
		case 1:
			x = max(x-1, 2)
		case 2:
			y = min(y+1, H-3)
		case 3:
			y = max(y-1, 2)
		}
	}
}

func (w *World) gen() {
	for x := range W {
		w.Map[C(x, 0)], w.Map[C(x, H-1)] = Border, Border
	}
	for y := range H {
		w.Map[C(0, y)], w.Map[C(W-1, y)] = Border, Border
	}
	for range 15 {
		w.walk(Rock, 5+w.rng.IntN(8))
	}
	for range 4 {
		w.walk(Water, 8+w.rng.IntN(10))
	}
	for range 6 {
		w.walk(Ice, 14+w.rng.IntN(16))
	}
	for range 55 {
		w.walk(Tree, 1)
	}
	for range 4 {
		w.walk(Parcel, 1)
	}
	// One spawner per edge, off the centre lines so the horde does not arrive in the line of fire.
	off := func(n int) int {
		q := n / 3
		if w.rng.IntN(2) == 0 {
			return 3 + w.rng.IntN(q-3)
		}
		return n - 4 - w.rng.IntN(q-3)
	}
	w.Spawners = [4]int{C(off(W), 1), C(W-2, off(H)), C(off(W), H-2), C(1, off(H))}
	w.rng.Shuffle(4, func(i, j int) {
		w.Spawners[i], w.Spawners[j] = w.Spawners[j], w.Spawners[i]
	})
	for _, s := range w.Spawners {
		for _, d := range [5]int{0, 1, -1, W, -W} {
			if w.Map[s+d] != Border {
				w.Map[s+d], w.HP[s+d] = Snow, 0
			}
		}
	}
	for n := 0; n < 3; {
		c := C(4+w.rng.IntN(W-8), 3+w.rng.IntN(H-6))
		if w.Map[c] == Snow && !nearCenter(c%W, c/W) && w.Pick[c] == 0 {
			w.Pick[c] = PickBaubles
			n++
		}
	}
}

func (w *World) setSpawners() {
	n := w.NightNo + 1 // the coming (or current) night
	if w.Phase == Night {
		n = w.NightNo
	}
	w.NSpawners = min(4, 1+n/2)
	for _, s := range w.Spawners[:w.NSpawners] {
		w.Map[s], w.HP[s], w.Pick[s] = Spawn, 0, 0
	}
	w.dirty = true
}

// Alive counts living Santas.
func (w *World) Alive() (n int) {
	for _, p := range w.Players {
		if !p.Dead {
			n++
		}
	}
	return
}

func (w *World) crowd() float64 { return 1 - w.Rules.Crowd + w.Rules.Crowd*float64(len(w.Players)) }

func (w *World) startNight() {
	w.Phase = Night
	w.NightNo++
	w.setSpawners()
	w.Route, w.Ways = nil, nil
	w.ToSpawn = int(math.Round((w.Rules.WaveBase + w.Rules.WaveGrow*float64(w.NightNo)) * w.crowd() * w.Mood))
	w.spawnT = 60
	w.lastSpawn = 0
	w.wave, w.lastStood = w.ToSpawn, false
	for _, p := range w.Players {
		p.Ready = false
		p.Flag = -1
		for i := range p.Slots[Guns] {
			p.Slots[Guns][i].fill()
		}
	}
	if w.Rules.DuskFuse > 0 {
		for _, b := range w.Bundles {
			if b.Kind == KParcel && b.Fuse == 0 {
				w.light(b, 60+w.rng.IntN(150))
			}
		}
	}
	w.planNight()
	w.ev(EvNight, 0, 0, 0, w.NightNo)
}

// judge compares the state of the team at dawn with a night that was just hard enough, half the
// health gone, and corrects the next wave by it. This is what keeps three beginners and six
// veterans equally busy.
func (w *World) judge() {
	left, n := 0.0, float64(len(w.Players))
	for _, p := range w.Players {
		if !p.Dead {
			left += float64(p.HP) / 100 / n
		}
	}
	if w.TreeMax > 0 {
		left = min(left, float64(w.TreeHP)/float64(w.TreeMax))
	}
	w.Mood = clampf(w.Mood*(1+w.Rules.Director*2*(left-0.5)), 0.25, 4)
}

func (w *World) startDay() {
	w.Phase = Day
	w.Survived++
	w.roughen()
	w.WindX, w.WindY = 0, 0
	w.sleighAt = int(w.Rules.Build * TPS)
	w.T = int(w.Rules.Dig*TPS) + w.sleighAt
	w.setSpawners()
	w.judge()
	w.mendTree(w.Rules.TreeMend * float64(w.TreeMax))
	back := false
	for _, p := range w.Players {
		p.Ready = false
		p.Flag = -1
		p.Grenades = min(9, p.Grenades+2)
		if p.Dead {
			w.revive(p)
			back = true
		} else {
			p.HP = min(100, p.HP+int(w.Rules.DawnHeal))
		}
	}
	if back {
		w.say("MORNING! THE FALLEN RETURN. DIG!", 3*TPS)
	} else {
		w.say("MORNING! WOUNDS HEAL, +2 BAUBLES. DIG!", 3*TPS)
	}
	w.ev(EvDawn, 0, 0, 0, 0)
}

// SleighTicks is the time left before the sleigh arrives, or -1 if it has been here today.
func (w *World) SleighTicks() int {
	if w.Phase != Day || w.sleighAt < 0 {
		return -1
	}
	return w.T - w.sleighAt
}

func (w *World) launchSleigh() {
	w.sleighAt = -1
	n := len(w.Players)
	s := Sleigh{On: true, Dir: 1, X: -90, Y: 40 + w.rng.Float64()*70}
	if w.rng.IntN(2) == 0 {
		s.Dir, s.X = -1, W*Cell+90
	}
	used := map[int]bool{}
	add := func(kind uint8, count, bundles int) {
		for range bundles {
			for range 200 {
				c := C(10+w.rng.IntN(W-20), clamp(int(s.Y)/Cell+2+w.rng.IntN(10), 2, H-3))
				if w.Map[c] != Snow && w.Map[c] != Rubble || used[c] || w.bundleAt(c) != nil {
					continue
				}
				used[c] = true
				x, y := XY(c)
				b := Bundle{Kind: kind, N: count, X: x, Y: y, Z: y - s.Y, by: -1}
				if kind == KParcel && w.NightNo >= 3 && w.rng.IntN(6) == 0 {
					b.Fuse = int(b.Z/0.6) + 90 // the elves are getting careless
				}
				s.drops = append(s.drops, b)
				break
			}
		}
	}
	add(KWood, 4, int(w.Rules.Crates)+n)
	add(KSpike, 3, int(w.Rules.Spikes)+(n+1)/2)
	add(KParcel, 1, int(w.Rules.Parcels)+n/2+min(4, w.NightNo/2))
	add(KPresent, 1, 1+n/2+int(w.Rules.Presents*float64(n+1)/2))
	w.Sleigh = s
	w.say("THE SLEIGH! OPEN PRESENTS, LIGHT UP SPRUCES, BUILD A KILL CORRIDOR", 4*TPS)
	w.ev(EvSleigh, s.X, s.Y, 0, 0)
}

func (w *World) updateSleigh() {
	s := &w.Sleigh
	if s.On {
		s.X += 2.2 * s.Dir
		keep := s.drops[:0]
		for _, d := range s.drops {
			if (s.X-d.X)*s.Dir >= 0 {
				b := d
				w.Bundles = append(w.Bundles, &b)
				w.ev(EvDrop, d.X, s.Y, 0, 0)
			} else {
				keep = append(keep, d)
			}
		}
		s.drops = keep
		if s.X < -100 || s.X > W*Cell+100 {
			s.On = false
		}
	}
	for _, b := range append([]*Bundle(nil), w.Bundles...) {
		if b.Z > 0 && b.fly == 0 {
			b.Z = max(0, b.Z-0.6)
			if b.Z == 0 {
				w.settle(b)
				w.ev(EvLand, b.X, b.Y, 0, 0)
			}
		}
	}
}

// settle moves a bundle whose cell got blocked while it was falling to the closest open cell.
func (w *World) settle(b *Bundle) {
	c := w.openNear(At(b.X, b.Y), func(c int) bool {
		o := w.bundleAt(c)
		return w.Map[c] < Solid && w.Map[c] != Spawn && w.Map[c] != Water && (o == nil || o == b)
	})
	b.X, b.Y = XY(c)
	if b.Kind == KPresent {
		w.removeBundle(b)
		it := nothing // guess what
		if w.Rules.Presents == 0 {
			it = loaded(w.randomWeapon())
		}
		w.Drops = append(w.Drops, &Drop{X: b.X, Y: b.Y, K: it.K, N: it.N})
	}
}

func (w *World) openNear(c int, ok func(int) bool) int {
	x0, y0 := c%W, c/W
	best, bd := c, 1<<30
	for y := 1; y < H-1; y++ {
		for x := 1; x < W-1; x++ {
			d := (x-x0)*(x-x0) + (y-y0)*(y-y0)
			if d < bd && ok(C(x, y)) {
				best, bd = C(x, y), d
			}
		}
	}
	return best
}

func (w *World) bundleAt(c int) *Bundle {
	for _, b := range w.Bundles {
		if b.Z == 0 && At(b.X, b.Y) == c {
			return b
		}
	}
	return nil
}

func (w *World) removeBundle(b *Bundle) {
	for i, o := range w.Bundles {
		if o == b {
			w.Bundles = append(w.Bundles[:i], w.Bundles[i+1:]...)
			return
		}
	}
}

// damage wears a solid tile down. by is the player credited for what a parcel then blows up.
func (w *World) damage(c, dmg, by int) {
	t := w.Map[c]
	if t < Solid || t == Border {
		return
	}
	if t == Yule {
		w.hurtTree(min(dmg, 15), by)
		return
	}
	if t == Wood {
		dmg = max(1, int(float64(dmg)/w.Rules.CrateTough+0.5))
	}
	w.HP[c] -= dmg
	if t == Parcel || w.HP[c] <= 0 {
		w.destroy(c, by)
	}
}

// YuleCells is where the Christmas tree stands.
var YuleCells = [4]int{C(W/2-1, H/2-1), C(W/2, H/2-1), C(W/2-1, H/2), C(W/2, H/2)}

func (w *World) hurtTree(dmg, by int) {
	if w.Phase == Over || w.TreeMax == 0 {
		return
	}
	x, y := float64(W*Cell/2), float64(H*Cell/2)
	w.TreeHP -= dmg
	w.TreeHurt = 10
	w.ev(EvTree, x, y, by, dmg)
	if w.TreeHP > 0 {
		return
	}
	w.TreeHP = 0
	for _, c := range YuleCells {
		w.Map[c], w.HP[c] = Rubble, 0
		w.booms = append(w.booms, boom{c, 2, 6 + w.rng.IntN(20), by})
	}
	w.dirty = true
	w.Phase = Over
	w.Route, w.Ways = nil, nil
	if by >= 0 {
		w.say(""+Names[by]+" FELLED THE CHRISTMAS TREE!", 5*TPS)
	}
	w.ev(EvOver, 0, 0, by, 1)
}

func (w *World) mendTree(hp float64) { w.TreeHP = min(w.TreeMax, w.TreeHP+int(hp)) }

func (w *World) destroy(c, by int) {
	t := w.Map[c]
	w.Map[c], w.HP[c], w.Fire[c] = Rubble, 0, 0
	w.dirty = true
	x, y := XY(c)
	w.ev(EvBreak, x, y, by, int(t))
	if t == Parcel {
		w.booms = append(w.booms, boom{c, int(w.Rules.MineReach), 7, by})
	}
}

func (w *World) explode(b boom) {
	cx, cy := b.c%W, b.c/W
	x0, y0 := XY(b.c)
	w.ev(EvBoom, x0, y0, b.by, b.r)
	dmg, tree := w.Rules.Blast, false
	if b.r > 2 { // only a placed parcel reaches this far
		dmg *= w.Rules.MineBite
	}
	for dy := -b.r; dy <= b.r; dy++ {
		for dx := -b.r; dx <= b.r; dx++ {
			x, y := cx+dx, cy+dy
			if x < 1 || x > W-2 || y < 1 || y > H-2 || abs(dx)+abs(dy) > b.r+b.r/2 {
				continue
			}
			c := C(x, y)
			if z := w.Occ[c]; z != nil {
				ox, oy := z.X-x0+0.1, z.Y-y0
				w.aimAt(ox, oy)
				w.cause = ByBlast
				d := w.trapped(z, int(dmg))
				if z.Type == Boss && b.r > 2 {
					d = max(d, z.MaxHP/6) // he can take anything but a proper present
				}
				w.hurtZombie(z, d, b.by, true)
				w.shove(z, ox, oy, 2)
				if !z.Dead && w.rng.IntN(2) == 0 {
					w.burnZ(z, b.by)
				}
			}
			if t := w.Map[c]; t < Solid && w.rng.IntN(5) == 0 || flammable(t) && w.rng.IntN(3) == 0 && (t != Wood || w.Rules.Damp == 0 || w.rng.IntN(16) == 0) {
				w.ignite(c, b.by)
			}
			if w.Map[c] == Spike {
				if w.HP[c] -= 4; w.HP[c] <= 0 || w.Rules.Damp == 0 {
					w.Map[c], w.HP[c] = Pit, 0
					w.dirty = true
				}
			}
			if w.Map[c] == Ice {
				w.Map[c] = Water
				w.dirty = true
			}
			if o := w.bundleAt(c); o != nil && o.Kind == KParcel {
				w.removeBundle(o)
				w.booms = append(w.booms, boom{c, 2, 7, b.by})
			}
			if w.Map[c] == Yule {
				tree = true
			} else if w.Map[c] == Wood {
				w.damage(c, int(w.Rules.CrateBlast), b.by)
			} else if w.Map[c] == Parcel && w.Rules.Lure > 0 && w.Unwrapping(c) < 0 {
				w.unwrap(c) // torn open: it goes off with a crowd of its own
			} else {
				w.damage(c, 70, b.by)
			}
		}
	}
	if tree { // once, however many of its cells are near
		w.hurtTree(15, b.by)
	}
	reach := (float64(b.r) + 0.7) * Cell
	for _, p := range w.Players {
		dx, dy := p.X-x0, p.Y-y0
		if d := math.Hypot(dx, dy); !p.Dead && d < reach*1.5 {
			p.push(dx/(d+1)*3.2, dy/(d+1)*3.2) // thrown clear, or into the spikes
			p.pushedBy = b.by
			if d < reach {
				w.aimAt(dx, dy)
				w.hurtPlayer(p, 25, b.by, -1)
				w.lightCarried(p)
			}
		}
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (w *World) updateBooms() {
	// explode() may queue more: those start counting on the next tick.
	n := len(w.booms)
	var rest, due []boom
	for i := range n {
		b := w.booms[i]
		if b.t--; b.t <= 0 {
			due = append(due, b)
		} else {
			rest = append(rest, b)
		}
	}
	w.booms = rest
	for _, b := range due {
		w.explode(b)
	}
	keep := w.Grenades[:0]
	for _, g := range w.Grenades {
		if g.Fly > 0 {
			g.Fly--
			nx, ny := g.X+g.VX, g.Y+g.VY
			if c := At(nx, ny); w.Map[c] >= Solid || w.Occ[c] != nil {
				g.Fly = 0
			} else {
				g.X, g.Y = nx, ny
			}
		}
		if g.Fuse--; g.Fuse <= 0 {
			w.booms = append(w.booms, boom{At(g.X, g.Y), 2, 1, g.By})
		} else {
			keep = append(keep, g)
		}
	}
	w.Grenades = keep
}

// Update advances the world by one tick (1/60 s). in[i] drives Players[i].
func (w *World) Update(in []Input) {
	w.Events = w.Events[:0]
	w.Tick++
	if w.MsgT > 0 {
		w.MsgT--
	}
	for i, p := range w.Players {
		var inp Input
		if i < len(in) {
			inp = in[i]
		}
		if w.Phase == Over {
			inp = Input{}
		}
		w.updatePlayer(p, inp)
	}
	if w.TreeHurt > 0 {
		w.TreeHurt--
	}
	w.updateSleigh()
	w.updateBundles()
	w.updateRockets()
	w.updateFire()
	w.updateGifts()
	w.updateDrops()
	w.updateBooms()
	w.updateFlow()
	w.updateZombies()

	switch w.Phase {
	case Day:
		w.T--
		if w.allReady() {
			for _, p := range w.Players {
				p.Ready = false
			}
			if w.sleighAt >= 0 {
				w.T = w.sleighAt
			} else {
				w.T = 0
			}
		}
		if w.sleighAt >= 0 && w.T <= w.sleighAt {
			w.launchSleigh()
		}
		if w.T <= 0 {
			w.startNight()
		}
	case Night:
		w.updateSpawning()
		w.updateNight()
		w.updateSquads()
		if w.ToSpawn == 0 && w.bosses == 0 && len(w.Zombies) == 0 && w.Alive() > 0 {
			w.startDay()
		}
	}
	if w.Phase != Over && len(w.Players) > 0 && w.Alive() == 0 {
		w.Phase = Over
		w.Route, w.Ways = nil, nil
		w.ev(EvOver, 0, 0, 0, 0)
	}
}

func (w *World) allReady() bool {
	n := 0
	for _, p := range w.Players {
		if !p.Dead && !p.Gone {
			if !p.Ready {
				return false
			}
			n++
		}
	}
	return n > 0
}

// Fresh is the health of a new tile t.
func (w *World) Fresh(t uint8) int {
	if t == Spike && w.Rules.Stakes > 0 {
		return int(w.Rules.Stakes)
	}
	return MaxHP[t]
}
