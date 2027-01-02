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
	Hulk   uint8 = 22 // a mecha with nobody in it
)

// MaxHP of each tile; spikes count uses.
var MaxHP = [23]int{Spike: 10, Rock: 120, Tree: 60, Wood: 60, Parcel: 20, Border: 9999}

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
	KShovel
)

var KindTile = [3]uint8{Wood, Spike, Parcel}

// Small pickups dropped by the horde.
const (
	PickNone uint8 = iota
	PickBaubles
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

// Tossed tells whether b was thrown and does not hang from a parachute.
func (b *Bundle) Tossed() bool { return b.fly > 0 }

type Sleigh struct {
	On     bool
	Evil   bool // drops lit parcels at night
	Parked bool // next to the Christmas tree
	X, Y   float64
	Dir    float64
	drops  []Bundle
	gone   bool            // on its way out
	bays   [MaxPlayers]int // of the row in the sleigh: 0 full, else ticks until it is again, -1 for good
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
	EvFirework // N is the colour + 1, 0 for any
	EvBoss
	EvSlam
	EvWeapon  // N is the weapon picked up
	EvEmpty   // N is the weapon thrown away
	EvPresent // N is GiftGun...
	EvRip     // paper flies
	EvDry     // the magazine of N is empty
	EvPump    // half a stroke of reloading: N -1 up, 1 down
	EvClimb   // a monster goes over a rock
	EvLift    // look what I got: N
	EvFrost
	EvFreeze // N 1: somebody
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
	EvHop    // onto a rock, off the shoulders of N, -1: alone
	EvStage  // the sleigh now offers the goods of stage N
	EvFade   // something left lying about vanishes
	EvSick   // a Santa has come too close to a gate
	EvHack   // the shovel takes a body of type N off the spikes
	EvHerd   // N 0: the ground shakes at X, 1: the reindeer are there
	EvHoof   // a reindeer runs somebody over
	EvCharge // N is the gun that hums
	EvBeam   // the railgun, to X2, Y2
	EvRing   // a saw blade goes through somebody
	EvStick  // and into tile N
	EvOven   // ding
	EvNibble
	EvCrumble
	EvSuck  // a snow globe breaks open
	EvBurst // and closes
	EvBfg
	EvSlash
	EvClank // the mecha takes N damage
	EvStomp // and comes down. N 1: for the first time
	EvBoard // N 1: in, 2: as the first one ever, 0: out
	EvSalvo
	EvDoom  // it is broken and about to blow up
	EvWreck // and does
	EvRam   // it runs over a monster of type N
	EvCrash // into a wall
	EvCrouch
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
	ByHerd // and by reindeer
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
	TreeHP, TreeMax int
	TreeHurt        int // ticks to show it
	Map             [NC]uint8
	HP              [NC]int
	Pick            [NC]uint8
	Occ             [NC]*Zombie
	pbox            [NC]int
	Fire            [NC]int   // ticks of flame left
	base            [NC]uint8 // what was there before somebody built on it
	Flow            Field
	Lanes           [MaxLanes]Field // the ways to the tree
	Ways            [][]int         // by day: where each of them leads from each gate
	rough           [MaxLanes][NC]uint8
	ground          *[NC]uint8 // the lane being looked at
	moved           bool       // a Santa went to another cell, nothing else changed
	flowAge         int
	Over            Field // the way of those up on the mountains
	overOK          bool  // it is up to date
	high            bool  // solve routes for them
	toTree          bool  // solve routes for someone who wants to eat the tree
	queue           buckets

	wave      int  // size of tonight's wave
	lastStood bool // the last stand has been used tonight
	dirty     bool

	Players  []*Player
	Zombies  []*Zombie
	Bundles  []*Bundle
	Grenades []*Grenade
	Rockets  []*Rocket
	Toys     []*Toy
	Mechas   []*Mecha
	booms    []boom
	Sleigh   Sleigh
	Herd     Herd

	Phase     Phase
	Tick      int
	T         int // ticks left of this stage of the day
	Stage     Stage
	Stock     int // pieces left in the sleigh
	NightNo   int
	Survived  int
	Kills     int
	ToSpawn   int
	spawnT    int
	lastSpawn int // ticks since the last zombie of the night spawned
	Spawners  [4]int
	Bodies    [NC]uint8 // on the spikes, until somebody hacks them off: two bits for how many, then two for the type of each
	Ramp      [NC]uint8 // bodies trampled down in front of a rock or a palisade tonight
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
	src          *rand.PCG // what rng draws from
	zombies      int       // spawned so far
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

// New generates a world without players; call AddPlayer before the first Update.
func New(seed uint64) *World { return NewWith(seed, Default) }

// NewWith is New with other rules.
func NewWith(seed uint64, r Rules) *World {
	src := rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)
	w := &World{Rules: r, rng: rand.New(src), src: src}
	w.gen()
	if r.TreeHP > 0 {
		for _, c := range YuleCells {
			w.Map[c], w.HP[c], w.Pick[c] = Yule, 1, 0
		}
	}
	w.beginDay()
	w.roughen()
	w.setSpawners()
	w.dirty = true
	w.say("TAKE A SHOVEL AND DIG PITS", 7*TPS)
	return w
}

func nearCenter(x, y int) bool { return x > 22 && x < 38 && y > 9 && y < 20 }

func (w *World) walk(tile uint8, n int) {
	x, y := 0, 0
	for ok := false; !ok; ok = !nearCenter(x, y) {
		x, y = 2+w.rng.IntN(W-4), 2+w.rng.IntN(H-4)
	}
	for ; n > 0; n-- {
		if !nearCenter(x, y) && w.Map[C(x, y)] != Border {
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

// wall piles boulders up round the battlefield, here one deep and there three.
func (w *World) wall() {
	side := func(n int, at func(i, d int) int) {
		deep := w.rng.IntN(3)
		for i := range n {
			switch w.rng.IntN(5) {
			case 0:
				deep = min(2, deep+1)
			case 1, 2:
				deep = max(0, deep-1)
			}
			for d := range deep + 1 {
				w.Map[at(i, d)] = Border
			}
		}
	}
	side(W, func(i, d int) int { return C(i, d) })
	side(W, func(i, d int) int { return C(i, H-1-d) })
	side(H, func(i, d int) int { return C(d, i) })
	side(H, func(i, d int) int { return C(W-1-d, i) })
}

func (w *World) gen() {
	w.wall()
	for range 15 {
		w.walk(Rock, 5+w.rng.IntN(8))
	}
	for c, t := range w.Map { // nothing breaks them, so they must not be where the sleigh lands
		if x, y := XY(c); t == Rock && math.Abs(x-SleighX) < 132 && y > SleighY-9 && y < SleighY+29 {
			w.Map[c], w.HP[c] = Snow, 0
		}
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
	for _, s := range w.Spawners { // a breach in the wall
		for y := max(1, s/W-2); y <= min(H-2, s/W+2); y++ {
			for x := max(1, s%W-2); x <= min(W-2, s%W+2); x++ {
				if w.Map[C(x, y)] == Border {
					w.Map[C(x, y)] = Snow
				}
			}
		}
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
	w.NSpawners = min(4, (n+1)/2)
	for _, s := range w.Spawners[:w.NSpawners] {
		w.Map[s], w.HP[s], w.Pick[s] = Spawn, 0, 0
	}
	w.purge()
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

func (w *World) crowd() float64 {
	if len(w.Players) == 1 {
		return 0.75 // nobody watches your back
	}
	return 1 - w.Rules.Crowd + w.Rules.Crowd*float64(len(w.Players))
}

func (w *World) startNight() {
	w.Phase = Night
	w.NightNo++
	w.setSpawners()
	w.Route, w.Ways = nil, nil
	h := Waves[max(1, len(w.Players))-1]
	w.ToSpawn = max(1, int(math.Round(float64(h.First+h.More*(w.NightNo-1))*w.Rules.Horde)))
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
	w.tidy()
	w.planNight()
	w.ev(EvNight, 0, 0, 0, w.NightNo)
}

// mishap is how much Santas suffer from each other, fire and spikes: accidents happen from the first
// minute, but it takes a few nights before they kill.
func (w *World) mishap() float64 {
	switch {
	case w.NightNo < 2:
		return w.Rules.Mishap * 0.5
	case w.NightNo == 2:
		return w.Rules.Mishap * 0.75
	}
	return w.Rules.Mishap
}

// gentle is how fast the monsters come in the first nights, relative to later ones.
func (w *World) gentle() float64 {
	switch w.NightNo {
	case 0, 1:
		return w.Rules.Night1
	case 2:
		return w.Rules.Night2
	case 3:
		return (1 + w.Rules.Night2) / 2
	}
	return 1
}

func (w *World) startDay() {
	w.Ramp = [NC]uint8{}
	w.beginDay()
	w.Survived++
	w.roughen()
	w.WindX, w.WindY = 0, 0
	w.setSpawners()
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
			p.HP = 100
		}
	}
	if back {
		w.say("MORNING! THE FALLEN RETURN", 3*TPS)
	} else {
		w.say("MORNING! ALL WOUNDS HEAL, +2 BAUBLES", 3*TPS)
	}
	w.ev(EvDawn, 0, 0, 0, 0)
}

// settle moves a bundle whose cell got blocked while it was falling to the closest open cell.
func (w *World) settle(b *Bundle) {
	c := w.openNear(At(b.X, b.Y), func(c int) bool {
		o := w.bundleAt(c)
		return w.litterable(c) && (o == nil || o == b)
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
	if t < Solid || t == Border || t == Rock {
		return
	}
	if t == Yule {
		w.hurtTree(min(dmg, 15), by)
		return
	}
	if t == Hulk {
		if m := w.mechaAt(c); m != nil {
			w.wreck(m, dmg, by)
		}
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
	w.Map[c], w.HP[c], w.Fire[c], w.Ramp[c] = Rubble, 0, 0, 0
	if t == Parcel && w.Under(c) == Rock { // it takes more than that
		w.Map[c] = Rock
	}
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
	w.updateToys()
	w.updateMechas()
	w.updateFire()
	w.updateGifts()
	w.updateDrops()
	w.updateBooms()
	w.updateFlow()
	w.updateZombies()
	w.updateHerd()

	switch w.Phase {
	case Day:
		w.updateDay()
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
