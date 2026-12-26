package sim

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

// field makes an empty snowfield with n Santas standing in a row at (20+4i, 15).
func arena(n int) *World {
	w := New(1)
	w.Rules.TreeHP = 0
	for c := range NC {
		if w.Map[c] != Border {
			w.Map[c], w.HP[c], w.Pick[c] = Snow, 0, 0
		}
	}
	w.NSpawners = 0
	for i := range n {
		p := w.AddPlayer()
		w.put(p, 20+4*i, 15)
		p.Slots[Guns][0] = holding(WRifle, -1)
	}
	w.dirty = true
	w.Rules.Reload = 0
	return w
}
func (w *World) put(p *Player, x, y int) {
	p.X, p.Y = XY(C(x, y))
	w.setBox(p)
}
func (w *World) night() {
	w.Phase, w.NightNo, w.ToSpawn, w.spawnT = Night, 1, 1, 1<<30
}
func run(w *World, n int, in ...Input) {
	for range n {
		w.Update(in)
	}
}
func zomb(t *testing.T, w *World, x, y, typ int) *Zombie {
	z := w.SpawnZombie(C(x, y), typ)
	if z == nil {
		t.Fatal("no zombie")
	}
	w.ToSpawn = 1
	return z
}

func TestFriendlyFireKillsAndTurnsIntoGhost(t *testing.T) {
	w := arena(3)
	w.night()
	run(w, 60*20, Input{Fire: true, AX: 1})
	if w.Players[0].FF == 0 || !w.Players[1].Dead {
		t.Fatalf("friend survived: ff=%d hp=%d", w.Players[0].FF, w.Players[1].HP)
	}
	if w.Players[0].Dead || w.Phase != Night {
		t.Fatal("shooter died or game ended")
	}
}

func TestGhostReroutesOnlyItsSquad(t *testing.T) {
	w := arena(2)
	w.night()
	p := w.Players[1]
	w.hurtPlayer(p, 999, -1, -1)
	run(w, 1, Input{}, Input{})
	var zs []*Zombie
	for i := range 9 {
		zs = append(zs, zomb(t, w, 45, 10+i, Krampus))
	}
	p.X, p.Y = XY(C(45, 10))
	run(w, 25)
	sq := w.Squad(1)
	if len(sq) == 0 || len(sq) == 9 {
		t.Fatalf("squad size %d", len(sq))
	}
	p.X, p.Y = XY(C(50, 3))
	run(w, 1, Input{}, Input{Fire: true})
	if p.Flag != C(50, 3) {
		t.Fatal("flag not set")
	}
	far := map[*Zombie]float64{}
	for _, z := range zs {
		far[z] = z.X
	}
	run(w, 100)
	for _, z := range zs {
		if z.Owner == 1 && z.X < far[z]-9 {
			t.Errorf("squad member ignores the flag")
		}
		if z.Owner < 0 && z.X >= far[z] {
			t.Errorf("free zombie is not attacking")
		}
	}
	// Released at the flag, they come for the living.
	hurt := false
	for range 60 * 25 {
		run(w, 1, Input{}, Input{})
		hurt = hurt || w.Players[0].HP < 100
	}
	if !hurt {
		t.Error("squad never attacked after the flag")
	}
}

func TestOrdersCannotStallNight(t *testing.T) {
	w := arena(2)
	w.night()
	w.hurtPlayer(w.Players[1], 999, -1, -1)
	w.ToSpawn = 0
	w.lastSpawn = orderCutoff
	w.setFlag(1, C(3, 3))
	run(w, 1)
	if w.Players[1].Flag != -1 {
		t.Fatal("flag still up")
	}
}

func TestShootingDestroysPlacedBlocks(t *testing.T) {
	w := arena(1)
	c := C(24, 15)
	w.Map[c], w.HP[c] = Wood, MaxHP[Wood]
	for range 20 {
		run(w, 60, Input{Fire: true, AX: 1})
	}
	if w.Map[c] != Rubble {
		t.Fatal("crate survived")
	}
	c = C(30, 15)
	w.Map[c], w.HP[c] = Parcel, MaxHP[Parcel]
	w.Map[c+1], w.HP[c+1] = Wood, 10
	run(w, 240, Input{})
	run(w, 5, Input{Fire: true, AX: 1})
	run(w, 20, Input{})
	if w.Map[c] != Rubble || w.Map[c+1] != Rubble {
		t.Fatal("parcel did not blow up its neighbour")
	}
}

func TestSleighCarryAndPlace(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	// dig
	run(w, 1, Input{Use: true, AX: 1})
	if w.Map[C(21, 15)] != Pit {
		t.Fatal("no pit")
	}
	run(w, firstDig+400)
	if len(w.Bundles) != 4+4+4 {
		t.Fatalf("%d bundles delivered", len(w.Bundles))
	}
	kinds := [3]int{}
	for _, b := range w.Bundles {
		kinds[b.Kind]++
		if b.Z != 0 {
			t.Error("still falling")
		}
	}
	if kinds != [3]int{4, 4, 4} {
		t.Fatal(kinds)
	}
	w.Bundles = []*Bundle{{Kind: KSpike, N: 3, X: p.X, Y: p.Y}}
	run(w, 1, Input{Use: true})
	if p.Carry != int(KSpike)+1 || p.CarryN != 3 {
		t.Fatal("not carrying")
	}
	run(w, 30, Input{Use: true, AX: 1})
	if p.CarryN != 3 {
		t.Fatal("placed without a new press")
	}
	run(w, 1, Input{})
	run(w, 1, Input{Use: true, AX: -1})
	if p.CarryN != 3 {
		t.Fatal("spikes went on flat ground")
	}
	run(w, 1, Input{})
	run(w, 1, Input{Use: true, AX: 1})
	if w.Map[C(21, 15)] != Spike || p.CarryN != 2 {
		t.Fatal("spikes not in the pit")
	}
	// fire drops the bundle instead of shooting
	run(w, 1, Input{})
	run(w, 1, Input{Fire: true})
	if p.Carry != 0 || len(w.Bundles) != 1 || w.Bundles[0].N != 2 {
		t.Fatal("not dropped")
	}
}

func TestReadyCallsSleighThenNight(t *testing.T) {
	w := arena(2)
	r := Input{Ready: true}
	run(w, 3, r, r) // still held from the lobby
	if w.Players[0].Ready || w.sleighAt < 0 {
		t.Fatal("lobby press counted as ready")
	}
	run(w, 1, Input{}, Input{})
	run(w, 1, r, Input{})
	if w.sleighAt < 0 {
		t.Fatal("one player decided for both")
	}
	run(w, 1, Input{}, r)
	if !w.Sleigh.On {
		t.Fatal("no sleigh")
	}
	run(w, 1, Input{}, Input{})
	run(w, 1, r, r)
	if w.Phase != Night {
		t.Fatal("no night")
	}
}

func TestNoDiggingAtNight(t *testing.T) {
	w := arena(1)
	w.night()
	run(w, 5, Input{Use: true, AX: 1})
	if w.Map[C(21, 15)] != Snow {
		t.Fatal("dug at night")
	}
}

func TestBuildWhileStandingOnTheEdge(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	p.X += 3
	w.setBox(p)
	p.Carry, p.CarryN = int(KWood)+1, 4
	run(w, 1, Input{Use: true, AX: 1})
	if w.Map[C(21, 15)] != Wood || !w.free(p.X, p.Y) {
		t.Fatal("not placed cleanly")
	}
}

func TestHordePrefersOpening(t *testing.T) {
	w := arena(1)          // wall at x=30 with a gap at the top
	w.Rules.CrateCost = 14 // the default horde is more stubborn than this
	for y := 4; y < H-1; y++ {
		w.Map[C(30, y)], w.HP[C(30, y)] = Wood, MaxHP[Wood]
	}
	w.night()
	run(w, 7)
	z := zomb(t, w, 31, 9, Krampus)
	for range 60 * 20 {
		run(w, 1)
		w.Players[0].HP = 100
		for y := 4; y < H-1; y++ {
			if w.Map[C(30, y)] != Wood {
				t.Fatal("broke the wall")
			}
		}
		if z.Cell%W < 30 {
			return
		}
	}
	t.Fatalf("never came through: at %d,%d hp %d dead %v", z.Cell%W, z.Cell/W, z.HP, z.Dead)
}

func TestBloodAndWash(t *testing.T) {
	w := arena(1)
	w.night()
	p := w.Players[0]
	z := zomb(t, w, 22, 15, Krampus)
	w.hurtZombie(z, 99, 0, false)
	if p.Blood == 0 {
		t.Fatal("clean suit after a close kill")
	}
	w.Map[C(20, 15)] = Water
	run(w, 300)
	if p.Blood != 0 {
		t.Fatal("water does not wash")
	}
}

func TestDawnRevivesAndAllDeadEndsGame(t *testing.T) {
	w := arena(2)
	w.night()
	w.hurtPlayer(w.Players[1], 999, -1, -1)
	w.ToSpawn = 0
	run(w, 1)
	if w.Phase != Day || w.Players[1].Dead {
		t.Fatal("no dawn revival")
	}
	w.hurtPlayer(w.Players[0], 999, -1, -1)
	w.hurtPlayer(w.Players[1], 999, -1, -1)
	run(w, 1)
	if w.Phase != Over {
		t.Fatal("game goes on without Santas")
	}
}

func (w *World) check(t *testing.T) {
	n := 0
	for c, f := range w.Fire {
		if f < 0 || f > 0 && w.Map[c] >= Solid && !flammable(w.Map[c]) {
			t.Fatalf("fire %d on tile %d", f, w.Map[c])
		}
	}
	for c, z := range w.Occ {
		if z == nil {
			continue
		}
		n++
		if z.Dead || z.Cell != c || w.Map[c] >= Solid || w.pbox[c] > 0 {
			t.Fatalf("tick %d: bad zombie in cell %d: dead=%v cell=%d tile=%d box=%d", w.Tick, c, z.Dead, z.Cell, w.Map[c], w.pbox[c])
		}
	}
	sum, alive := 0, 0
	for _, v := range w.pbox {
		sum += v
	}
	for _, p := range w.Players {
		if !p.Dead {
			alive++
			if t0 := w.Map[At(p.X, p.Y)]; t0 >= Solid && !(p.Up && t0 == Wood) {
				t.Fatal("Santa in a wall")
			}
		}
		if math.IsNaN(p.X + p.Y + p.Aim) {
			t.Fatal("NaN")
		}
	}
	if sum != 4*alive {
		t.Fatalf("pbox leak %d/%d", sum, alive)
	}
	for _, z := range w.Zombies {
		if !z.Dead && w.Occ[z.Cell] != z {
			t.Fatal("zombie not on the map")
		}
	}
}

// TestBots plays whole games, checks invariants on every tick and prints how far bots get.
func TestBots(t *testing.T) {
	for _, n := range []int{1, 2, 4, 6} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			var out string
			for seed := range uint64(3) {
				w := New(seed + 10)
				bots := make([]*Bot, n)
				for i := range n {
					w.AddPlayer()
					bots[i] = NewBot(Skills[(i+int(seed))%3], uint64(i))
				}
				in := make([]Input, n)
				placed, deaths, peak, longest, start := 0, 0, 0, 0, 0
				ev := map[EvKind]int{}
				for w.Phase != Over && w.Tick < 60*60*14 {
					for i := range bots {
						in[i] = bots[i].Think(w, w.Players[i])
					}
					w.Update(in)
					if w.Tick%5 == 0 {
						w.check(t)
					}
					peak = max(peak, len(w.Zombies))
					for _, e := range w.Events {
						if e.Kind != EvImpale || e.N == 9 {
							ev[e.Kind]++
						}
						switch e.Kind {
						case EvPlace:
							placed++
						case EvDie:
							deaths++
						case EvNight:
							start = w.Tick
						case EvDawn:
							longest = max(longest, w.Tick-start)
						}
					}
				}
				ff := 0
				for _, p := range w.Players {
					ff += p.FF
				}
				if placed == 0 {
					t.Error("bots built nothing")
				}
				out += fmt.Sprintf("\n  seed %d: nights %d kills %d deaths %d placed %d peak %d ff %d min %d longest night %ds; booms %d fires %d santas on spikes %d in pits %d lit parcels %d",
					seed, w.Survived, w.Kills, deaths, placed, peak, ff, w.Tick/3600, longest/60,
					ev[EvBoom], ev[EvIgnite], ev[EvImpale], ev[EvFall], ev[EvLit])
			}
			t.Log(out)
		})
	}
}

func TestSpikesHurtSantasToo(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	w.Map[C(22, 15)], w.HP[C(22, 15)] = Spike, 10
	run(w, 120, Input{MX: 1})
	if p.HP != 100-int(34*w.Rules.Mishap+0.5) || p.Blood == 0 || w.HP[C(22, 15)] != 9 {
		t.Fatalf("hp %d blood %.2f", p.HP, p.Blood)
	}
}

func TestExplosionThrowsIntoSpikes(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	for y := 13; y < 18; y++ {
		w.Map[C(22, y)], w.HP[C(22, y)] = Spike, 10
	}
	w.booms = append(w.booms, boom{C(18, 15), 2, 1, -1})
	run(w, 60)
	if p.HP > 100-int(59*w.Rules.Mishap) {
		t.Fatalf("hp %d at %.0f", p.HP, p.X)
	}
}

func TestShotgunShovesZombieOntoSpikes(t *testing.T) {
	w := arena(1)
	w.night()
	run(w, 7)
	z := zomb(t, w, 23, 15, Troll)
	w.Map[C(24, 15)], w.HP[C(24, 15)] = Spike, 10
	w.shove(z, 1, 0, 2)
	if z.Cell != C(24, 15) || z.HP != ZombHP[Troll]-int(w.Rules.SpikeBite) {
		t.Fatalf("cell %d hp %d", z.Cell%W, z.HP)
	}
}

func TestShotCarrierHoldsLitParcel(t *testing.T) {
	w := arena(2)
	q := w.Players[1]
	q.Carry, q.CarryN = int(KParcel)+1, 1
	run(w, 1, Input{Fire: true, AX: 1})
	if q.CarryFuse == 0 {
		t.Fatal("not lit")
	}
	run(w, 1, Input{}, Input{Fire: true, AX: 1})
	if q.Carry != 0 || len(w.Bundles) != 1 {
		t.Fatal("not thrown")
	}
	hp := q.HP
	run(w, 120)
	if len(w.Bundles) != 0 || q.HP != hp {
		t.Fatalf("bundles %d hp %d->%d", len(w.Bundles), hp, q.HP)
	}
}

func TestFireCharsAWallButLeavesItStanding(t *testing.T) {
	w := arena(1)
	for x := 25; x < 45; x++ {
		w.Map[C(x, 5)], w.HP[C(x, 5)] = Wood, MaxHP[Wood]
	}
	w.ignite(C(35, 5), -1)
	run(w, 60*70)
	n := 0
	for c, f := range w.Fire {
		if f > 0 {
			t.Fatal("still burning")
		}
		if w.Map[c] == Wood && w.HP[c] < MaxHP[Wood] {
			n++
		}
	}
	if n < 1 || w.Map[C(35, 5)] != Wood {
		t.Fatalf("%d crates charred, the first one is now %d", n, w.Map[C(35, 5)])
	}
	w.ignite(C(35, 5), -1)
	w.HP[C(35, 5)] = 15
	run(w, 60*10)
	if w.Map[C(35, 5)] != Rubble {
		t.Fatal("a crate nearly gone survived another fire")
	}
}

// field is open snow with the Christmas tree in the middle, one gate in the west and a Santa in the far corner.
func field() *World {
	w := New(5)
	w.put(w.AddPlayer(), 55, 26)
	for c := range NC {
		if t := w.Map[c]; t != Border && t != Yule {
			w.Map[c], w.HP[c], w.Pick[c] = Snow, 0, 0
		}
	}
	w.Spawners[0], w.NSpawners = C(4, 14), 1
	w.Map[w.Spawners[0]] = Spawn
	w.roughen()
	w.dirty = true
	return w
}

// stakes puts four sets of spikes in a row up to the west side of the square around the tree; walls
// closes the square but for the cell behind them, and lines the row with crates.
func stakes(w *World, walls bool) (gap int) {
	gap = C(W/2-5, 14)
	if walls {
		for c := range w.Map {
			if ring(c) == ring(gap) && c != gap {
				w.Map[c], w.HP[c] = Wood, MaxHP[Wood]
			}
		}
	}
	for i := range 4 {
		c := gap - i
		w.Map[c], w.HP[c] = Spike, w.Fresh(Spike)
		if walls {
			for _, s := range []int{W, -W} {
				w.Map[c+s], w.HP[c+s] = Wood, MaxHP[Wood]
			}
		}
	}
	w.dirty = true
	return gap
}

// TestCratesDriveTheHordeOntoTheSpikes is the point of the game: in the open the horde walks round
// spikes, crates leave it no other way.
func TestCratesDriveTheHordeOntoTheSpikes(t *testing.T) {
	for _, walls := range []bool{false, true} {
		w := field()
		gap := stakes(w, walls)
		run(w, 30)
		through := 0
		for _, way := range w.Ways {
			if slices.Contains(way, gap) {
				through++
			}
		}
		if len(w.Ways) == 0 || walls && through < len(w.Ways) || !walls && through*4 > len(w.Ways) {
			t.Errorf("walls %v: %d of %d ways through the gap", walls, through, len(w.Ways))
		}
		w.Phase, w.NightNo, w.ToSpawn, w.spawnT = Night, 1, 1, 1<<30
		hits := 0
		for range 12 {
			w.SpawnZombie(w.Spawners[0], Krampus)
			for range 90 {
				w.Update(nil)
				for _, e := range w.Events {
					if e.Kind == EvImpale {
						hits++
					}
				}
			}
		}
		for range 60 * 30 {
			w.Update(nil)
			for _, e := range w.Events {
				if e.Kind == EvImpale {
					hits++
				}
			}
		}
		if walls && hits < 10 || !walls && hits > 4 {
			t.Errorf("walls %v: %d impaled", walls, hits)
		}
	}
}

func TestHordeFansOutInTheOpen(t *testing.T) {
	w := field()
	run(w, 30)
	n := map[int]bool{}
	for _, way := range w.Ways {
		n[way[len(way)/2]] = true
	}
	if len(n) < 3 {
		t.Fatalf("%d ways, %d different", len(w.Ways), len(n))
	}
}

func TestIceKeepsSliding(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	for x := 18; x < 50; x++ {
		w.Map[C(x, 15)] = Ice
	}
	run(w, 60, Input{MX: 1})
	x := p.X
	run(w, 60)
	if p.X < x+20 {
		t.Fatalf("slid %.1f px", p.X-x)
	}
}

func TestNobodyCanBlockTheSpawner(t *testing.T) {
	w := New(8)
	p := w.AddPlayer()
	w.startNight()
	in := []Input{{}}
	for range 60 * 40 {
		if !p.Dead && w.Kills == 0 && len(w.Zombies) == 0 { // keep pressing against the gate
			x, y := XY(w.Spawners[0])
			in[0].MX, in[0].MY = x-p.X, y-p.Y
			w.clearBox(p)
			p.X, p.Y = x+math.Copysign(math.Min(8, math.Abs(p.X-x)), W*Cell/2-x), y
			w.setBox(p)
		}
		w.Update(in)
		if len(w.Zombies) > 0 || w.Phase == Over {
			return
		}
	}
	t.Fatal("a Santa on the gate stops the night")
}

func TestExplosionsBreakIce(t *testing.T) {
	w := New(1)
	c := C(30, 15)
	w.Map[c] = Ice
	w.explode(boom{c, 1, 0, -1})
	if w.Map[c] != Water {
		t.Fatal("the ice held")
	}
}

// tree is an arena with a Christmas tree of 100 in the middle.
func tree(n int) *World {
	w := arena(n)
	for _, c := range YuleCells {
		w.Map[c], w.HP[c] = Yule, 1
	}
	w.TreeHP, w.TreeMax = 100, 100
	w.dirty = true
	return w
}

func TestHordeEatsTheTreeAndThatIsTheEnd(t *testing.T) {
	w := tree(1)
	w.put(w.Players[0], 3, 3)
	w.night()
	zomb(t, w, 45, 15, Krampus)
	run(w, 60*60)
	if w.Phase != Over || w.TreeHP != 0 || w.Players[0].Dead {
		t.Fatalf("phase %d tree %d", w.Phase, w.TreeHP)
	}
}

func TestCrateMendsTheTree(t *testing.T) {
	w := tree(1)
	p := w.Players[0]
	w.put(p, W/2-2, H/2)
	p.Carry, p.CarryN = int(KWood)+1, 2
	run(w, 2, Input{})
	w.TreeHP = 20
	run(w, 1, Input{Use: true, AX: 1})
	if w.TreeHP != 20+int(w.Rules.TreeCrate) || p.CarryN != 1 || w.Map[YuleCells[2]] != Yule {
		t.Fatalf("tree %d left %d", w.TreeHP, p.CarryN)
	}
}

func TestHordeKeepsToTheMarkedRoute(t *testing.T) {
	w := New(5)
	w.AddPlayer()
	run(w, 10)
	on := map[int]bool{}
	for _, c := range w.Route {
		on[c] = true
	}
	if way := w.Ways[0]; len(on) < 10 || len(way) < 2 || !w.nextToTree(way[len(way)-1]) && !w.nextToTree(way[len(way)-2]) {
		t.Fatalf("the route of %d cells does not lead to the tree", len(on))
	}
	w.Phase, w.NightNo, w.ToSpawn, w.spawnT = Night, 1, 1, 1<<30
	z := w.SpawnZombie(w.Spawners[0], Krampus)
	w.ToSpawn = 1
	hit, all := 0, 0
	for last := z.Cell; !z.Dead && !w.nextToTree(z.Cell) && all < 200; {
		w.Update(nil)
		if z.Cell != last {
			last = z.Cell
			all++
			if on[last] {
				hit++
			}
		}
	}
	if hit*2 < all {
		t.Fatalf("%d of %d steps on the route", hit, all)
	}
}

func (w *World) nextToTree(c int) bool {
	for _, o := range nb4 {
		if w.Map[c+o] == Yule {
			return true
		}
	}
	return false
}

func TestPresentsAreIrresistible(t *testing.T) {
	w := tree(1)
	w.put(w.Players[0], 3, 3)
	w.night()
	c := C(38, 15)
	w.Map[c], w.HP[c] = Parcel, MaxHP[Parcel]
	w.dirty = true
	w.Rules.Herd = 1
	z := zomb(t, w, 45, 15, Krampus)
	run(w, 60*8)
	if w.Map[c] != Rubble || !z.Dead {
		t.Fatalf("parcel %d, dead %v", w.Map[c], z.Dead)
	}
}

func TestBulletsGoThroughCrates(t *testing.T) {
	w := arena(1)
	w.night()
	c := C(26, 15)
	w.Map[c], w.HP[c] = Wood, MaxHP[Wood]
	z := zomb(t, w, 28, 15, Troll)
	w.ray(w.Players[0], 0, gunRange, 1, 3, 8, 0)
	if z.HP == z.MaxHP || w.HP[c] >= MaxHP[Wood] {
		t.Fatalf("zombie %d/%d crate %d", z.HP, z.MaxHP, w.HP[c])
	}
}

func TestLooseParcelsLightThemselvesAtDusk(t *testing.T) {
	w := arena(1)
	x, y := XY(C(50, 25))
	w.Bundles = append(w.Bundles, &Bundle{Kind: KParcel, N: 1, X: x, Y: y})
	w.startNight()
	if w.Bundles[0].Fuse == 0 {
		t.Fatal("no fuse")
	}
}

func TestDirectorAnswersToHowTheNightWent(t *testing.T) {
	easy, hard := arena(2), arena(2)
	hard.Players[0].HP, hard.Players[1].HP = 5, 5
	easy.startDay()
	hard.startDay()
	if easy.Mood <= 1 || hard.Mood >= 1 {
		t.Fatalf("mood %.2f after an easy night, %.2f after a hard one", easy.Mood, hard.Mood)
	}
}

func TestDashLeapsOverSpikes(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	c := C(22, 15)
	w.Map[c], w.HP[c] = Spike, 10
	run(w, 14, Input{MX: 1, Dash: true})
	if x, _ := XY(c); p.HP != 100 || p.X < x+Cell {
		t.Fatalf("hp %d at %.0f", p.HP, p.X)
	}
}

func TestShoveFriendIntoSpikes(t *testing.T) {
	w := arena(2)
	q := w.Players[1]
	w.put(q, 21, 15)
	c := C(23, 15)
	w.Map[c], w.HP[c] = Spike, 10
	run(w, 1, Input{AX: 1, Dash: true})
	run(w, 40)
	if q.HP == 100 {
		t.Fatalf("friend is fine at %.0f", q.X/Cell)
	}
	if w.Players[0].FF == 0 {
		t.Fatal("nobody to blame")
	}
}

func TestShovelHitsAndDigs(t *testing.T) {
	w := arena(1)
	run(w, 1, Input{AX: 1, Alt: true})
	if w.Map[C(21, 15)] != Pit {
		t.Fatal("no pit")
	}
	w = arena(1)
	w.night()
	z := zomb(t, w, 21, 15, Troll)
	run(w, 1, Input{AX: 1, Alt: true})
	if z.HP == z.MaxHP || w.Map[C(21, 15)] == Pit {
		t.Fatalf("troll has %d of %d", z.HP, z.MaxHP)
	}
}

func TestTwoSlotsPerHand(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	hold := func(n int, in Input) { run(w, n, in); run(w, 1, Input{}) }
	lay := func(k int) { w.Drops = append(w.Drops, &Drop{X: p.X, Y: p.Y, K: k, N: weaponAmmo[k]}) }
	lay(WShotgun)
	hold(longPress, Input{Next: true})
	if p.Gun() != WShotgun || p.slot(WRifle) == nil || len(w.Drops) != 0 {
		t.Fatalf("holds %v, %d on the ground", p.Slots, len(w.Drops))
	}
	hold(3, Input{Next: true}) // a tap
	if p.Gun() != WRifle {
		t.Fatal("no swap")
	}
	lay(WRocket)
	hold(longPress, Input{Next: true}) // both full: the rifle has to go
	if p.Gun() != WRocket || p.slot(WRifle) != nil || len(w.Drops) != 1 || w.Drops[0].K != WRifle {
		t.Fatalf("holds %v", p.Slots)
	}
	w.Drops = nil
	hold(longPress, Input{Next: true}) // nothing there: drop it
	if p.Gun() != WShotgun || len(w.Drops) != 1 || w.Drops[0].K != WRocket {
		t.Fatalf("holds %v", p.Slots)
	}
	w.Drops = nil
	hold(longPress, Input{Next: true})
	if p.Gun() != WShotgun || len(w.Drops) != 0 {
		t.Fatal("empty hands")
	}
	hold(3, Input{Next2: true})
	run(w, 1, Input{Alt: true})
	if p.Tool() != TBaubles || len(w.Grenades) != 1 {
		t.Fatal("no bauble in the air")
	}
}

func armed(w *World, k int) *Player {
	p := w.Players[0]
	*p.In(hand(k)) = loaded(k)
	return p
}

func TestEmptyGunGivesWayToThePistol(t *testing.T) {
	w := arena(1)
	w.night()
	p := armed(w, WRocket)
	p.In(Guns).N = 1
	run(w, 2, Input{Fire: true, AX: 1})
	if p.Gun() != WPistol || p.In(Guns).N != -1 {
		t.Fatalf("holds %v", p.Slots)
	}
}

func TestPresentsHoldWeapons(t *testing.T) {
	w := New(3)
	p := w.AddPlayer()
	if p.Gun() != WPistol {
		t.Fatal("more than a pistol to start with")
	}
	seen := map[int]bool{}
	for range 300 {
		w.Drops = []*Drop{{X: p.X, Y: p.Y, K: -1, T: 1}}
		w.updateDrops()
		for _, d := range w.Drops {
			seen[d.K] = true
			if d.N <= 0 {
				t.Fatalf("%s without ammo", WeaponNames[d.K])
			}
		}
	}
	if len(seen) != 12 {
		t.Fatalf("%d kinds", len(seen))
	}
}

func TestNailsPinAndMend(t *testing.T) {
	w := arena(1)
	w.night()
	armed(w, WNailer)
	z := zomb(t, w, 26, 15, Troll)
	run(w, 2, Input{Fire: true, AX: 1})
	c := z.Cell
	run(w, 60)
	if z.Cell != c || !w.Pinned(z) {
		t.Fatal("walked off")
	}
	z.Dead, w.Occ[z.Cell] = true, nil
	w.Map[C(24, 15)], w.HP[C(24, 15)] = Wood, 10
	run(w, 30, Input{Fire: true, AX: 1})
	if w.HP[C(24, 15)] <= 10 {
		t.Fatal("not mended")
	}
}

func TestFrostStopsMonstersFiresAndFuses(t *testing.T) {
	w := arena(1)
	w.night()
	armed(w, WFreezer)
	z := zomb(t, w, 23, 15, Krampus)
	w.Map[C(22, 15)] = Water
	run(w, 100, Input{Fire: true, AX: 1})
	if !w.Frozen(z) || w.Map[C(22, 15)] != Ice {
		t.Fatalf("frozen %v, map %d", w.Frozen(z), w.Map[C(22, 15)])
	}
	x, y := XY(C(22, 15))
	b := &Bundle{Kind: KParcel, N: 1, X: x, Y: y, Fuse: 200}
	w.Bundles = []*Bundle{b}
	run(w, 60, Input{Fire: true, AX: 1})
	if b.Fuse != 0 {
		t.Fatal("still ticking")
	}
}

func TestHookPullsOverSpikesAndSavesFriends(t *testing.T) {
	w := arena(2)
	w.night()
	armed(w, WHook)
	q := w.Players[1]
	w.put(q, 3, 3)
	w.Map[C(24, 15)], w.HP[C(24, 15)] = Spike, 10
	z := zomb(t, w, 27, 15, Krampus)
	run(w, 2, Input{Fire: true, AX: 1})
	if !z.Dead && z.HP == z.MaxHP {
		t.Fatal("not impaled")
	}
	z.Dead = true
	w.Occ[z.Cell] = nil
	run(w, 60)
	w.put(q, 30, 15)
	run(w, 40, Input{Fire: true, AX: 1})
	if q.X > w.Players[0].X+20 || q.HP < 100 {
		t.Fatalf("friend at %.0f with %d hp", q.X/Cell, q.HP)
	}
}

func TestLightsLikeATightQueue(t *testing.T) {
	w := arena(1)
	w.night()
	armed(w, WLights)
	var zs []*Zombie
	for x := 25; x < 31; x++ {
		zs = append(zs, zomb(t, w, x, 15, Troll))
	}
	run(w, 1, Input{Fire: true, AX: 1})
	for i, z := range zs {
		if z.HP == z.MaxHP {
			t.Fatalf("%d not hit", i)
		}
	}
}

func TestMinigunKicksUnlessKneeling(t *testing.T) {
	for _, kneel := range []bool{false, true} {
		w := arena(1)
		w.night()
		p := armed(w, WMinigun)
		x := p.X
		run(w, 90, Input{Fire: true, AX: 1, Kneel: kneel})
		if moved := x - p.X; (moved > 8) == kneel || p.In(Guns).N == weaponAmmo[WMinigun] {
			t.Fatalf("kneel %v: moved %.1f, %d left", kneel, moved, p.In(Guns).N)
		}
	}
}

func TestToolsOfTheTrade(t *testing.T) {
	w := arena(1)
	w.night()
	p := armed(w, THammer)
	run(w, 1, Input{Alt: true, AX: 1})
	if w.Map[C(21, 15)] != Pit {
		t.Fatal("no pit at night")
	}
	w = arena(1)
	w.night()
	p = armed(w, TBlower)
	z := zomb(t, w, 22, 15, Krampus)
	w.Map[C(25, 15)], w.HP[C(25, 15)] = Spike, 10
	run(w, 60, Input{Alt: true, AX: 1})
	if !z.Dead && z.HP == z.MaxHP {
		t.Fatal("not blown onto the spikes")
	}
	w = arena(1)
	w.night()
	p = armed(w, TChainsaw)
	z = zomb(t, w, 21, 15, Troll)
	run(w, 60, Input{Alt: true, AX: 1})
	if !z.Dead || p.In(Tools).N >= weaponAmmo[TChainsaw] {
		t.Fatalf("troll %d hp, fuel %d", z.HP, p.In(Tools).N)
	}
}

func TestBarriersSteerTheHorde(t *testing.T) {
	w := tree(1)
	w.night()
	w.put(w.Players[0], 3, 3)
	gap := C(44, 20)
	for y := 8; y < 24; y++ {
		if c := C(44, y); c != gap {
			w.Map[c], w.HP[c] = Wood, MaxHP[Wood]
		}
	}
	w.dirty = true
	run(w, 2)
	z := zomb(t, w, 54, 15, Krampus)
	for range 60 * 30 {
		run(w, 1)
		w.Players[0].HP = 100
		if z.Cell == gap {
			return
		}
	}
	t.Fatalf("at %d,%d", z.Cell%W, z.Cell/W)
}

func TestBoostOntoACrateAndMonstersClimbAfter(t *testing.T) {
	w := arena(2)
	w.night()
	p, q := w.Players[0], w.Players[1]
	c := C(21, 15)
	w.Map[c], w.HP[c] = Wood, MaxHP[Wood]
	run(w, 30, Input{MX: 1})
	if p.Up {
		t.Fatal("climbed alone")
	}
	w.put(q, 20, 16)
	run(w, 3, Input{MX: 1}, Input{Kneel: true})
	if !p.Up || At(p.X, p.Y) != c {
		t.Fatal("not on the crate")
	}
	w.put(q, 3, 3)
	zomb(t, w, 21, 14, Krampus)
	run(w, 60)
	if p.HP != 100 {
		t.Fatal("bitten at once")
	}
	run(w, 120)
	if p.HP == 100 {
		t.Fatal("safe for ever")
	}
	w.Map[c] = Rubble
	run(w, 2)
	if p.Up {
		t.Fatal("standing on air")
	}
}

func TestKneelingIsAccurateAndRooted(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	p.Face = 0.5
	run(w, 1, Input{MX: 1})
	loose := p.spread()
	x := p.X
	run(w, 10, Input{MX: 1, Kneel: true})
	if p.X != x || p.spread() >= loose/2 {
		t.Fatalf("moved %.1f, spread %.3f vs %.3f", p.X-x, p.spread(), loose)
	}
	run(w, wipeTicks+2, Input{Wipe: true})
	if p.Face != 0 {
		t.Fatal("still bloody")
	}
}

func TestLaughterLuresTheHordeOffTheTree(t *testing.T) {
	w := tree(1)
	w.night()
	p := w.Players[0]
	w.put(p, 40, 20)
	z := zomb(t, w, 40, 12, Krampus)
	run(w, 2, Input{Ho: true})
	if !w.lured(z) {
		t.Fatal("deaf")
	}
	run(w, 60)
	if z.Cell/W <= 13 {
		t.Fatalf("not coming: row %d", z.Cell/W)
	}
}

func TestMonstersGatherRoundAPresent(t *testing.T) {
	w := tree(1)
	w.night()
	w.put(w.Players[0], 3, 3)
	c := C(20, 15)
	w.Map[c], w.HP[c] = Parcel, MaxHP[Parcel]
	var zs []*Zombie
	for _, x := range []int{14, 15, 16, 17, 18} {
		zs = append(zs, zomb(t, w, x, 15, Krampus))
	}
	w.unwrap(c)
	run(w, int(w.Rules.Unwrap*TPS)-10)
	n := 0
	for _, z := range zs {
		if apart(z.Cell, c) <= 3 {
			n++
		}
	}
	if n < 4 || w.Unwrapping(c) < 0.8 {
		t.Fatalf("%d at the party, %.1f done", n, w.Unwrapping(c))
	}
	run(w, 40)
	if w.Map[c] == Parcel || len(w.Zombies) > 1 {
		t.Fatalf("%d survived", len(w.Zombies))
	}
}

func TestABlastHurtsTheTreeOnce(t *testing.T) {
	w := tree(1)
	w.night()
	hp := w.TreeHP
	w.explode(boom{YuleCells[0] - 1, 2, 1, -1})
	if hp-w.TreeHP != 15 {
		t.Fatalf("lost %d", hp-w.TreeHP)
	}
}

func TestLightsGoOnASpruceAndDrawTheHorde(t *testing.T) {
	w := tree(1)
	p := w.Players[0]
	c := C(21, 15)
	p.Carry, p.CarryN = int(KParcel)+1, 1
	run(w, 1, Input{Use: true, AX: 1})
	if p.Carry == 0 {
		t.Fatal("hung in the air")
	}
	run(w, 12, Input{})
	w.Map[c], w.HP[c] = Tree, MaxHP[Tree]
	run(w, 1, Input{Use: true, AX: 1})
	if w.Map[c] != Parcel {
		t.Fatal("no lights")
	}
	w.put(p, 3, 3)
	w.night()
	for i := range 4 {
		zomb(t, w, 15+i, 19, Krampus)
	}
	run(w, 60*9)
	if w.Map[c] == Parcel || w.KillsBy[ByBlast] < 3 {
		t.Fatalf("map %d, %d blown up", w.Map[c], w.KillsBy[ByBlast])
	}
}

func TestUnwrappingShowsItOff(t *testing.T) {
	w := New(3)
	p := w.AddPlayer()
	w.Drops = []*Drop{{X: p.X, Y: p.Y, K: -1}}
	run(w, 40)
	if p.LiftT == 0 {
		t.Fatal("nothing held up")
	}
	k := p.Lifted()
	run(w, liftTicks+2)
	if p.slot(k) == nil && len(w.Drops) == 0 {
		t.Fatalf("lost the %s", WeaponNames[k])
	}
}

func TestCrowdClimbsOverTheWall(t *testing.T) {
	for _, n := range []int{2, 9} {
		w := tree(1)
		w.put(w.Players[0], 3, 3)
		w.night()
		for y := 1; y < H-1; y++ { // no way round, but only one crate thick
			w.Map[C(40, y)], w.HP[C(40, y)] = Wood, 9999
		}
		w.dirty = true
		run(w, 8)
		for i := range n {
			zomb(t, w, 42+i%3, 14+i/3, Krampus)
		}
		over := false
		for range 60 * 15 {
			run(w, 1)
			for _, z := range w.Zombies {
				over = over || z.Cell%W < 40
			}
		}
		if over != (n > 5) {
			t.Fatalf("%d monsters: over %v", n, over)
		}
	}
}

func TestReloadUpAndDown(t *testing.T) {
	gestures := map[string][2]Input{
		"stick": {{Fire: true, AY: -1}, {Fire: true, AY: 1}},
		"keys":  {{Fire: true, MY: -1}, {Fire: true, MY: 1}},
		"mouse": {{Fire: true, Pointer: true, PX: 300, PY: 90}, {Fire: true, Pointer: true, PX: 300, PY: 130}},
	}
	for n, g := range gestures {
		w := arena(1)
		w.Rules.Reload = 1
		w.night()
		p := armed(w, WPistol)
		still := Input{Fire: true, AX: 1}
		if n == "mouse" {
			still = Input{Fire: true, Pointer: true, PX: 300, PY: 124}
		}
		run(w, 60*8, still)
		if !w.Dry(p) {
			t.Fatalf("%s: %d rounds left", n, p.In(Guns).M)
		}
		run(w, 10, still)
		run(w, 6, g[0])
		if !w.Dry(p) {
			t.Fatalf("%s: half a stroke is enough", n)
		}
		run(w, 1, g[1])
		if w.Dry(p) || p.In(Guns).M != Magazine[WPistol] {
			t.Fatalf("%s: still %d", n, p.In(Guns).M)
		}
	}
}

func TestRageHasItsOwnButton(t *testing.T) {
	w := arena(1)
	w.Rules.Reload = 1
	w.night()
	p := armed(w, WPistol)
	p.Fury = 100
	run(w, 1, Input{Ho: true})
	if p.RageT > 0 {
		t.Fatal("laughed into a rage")
	}
	run(w, 1, Input{})
	run(w, 1, Input{Rage: true})
	run(w, 200, Input{Fire: true, AX: 1})
	if p.RageT == 0 || p.In(Guns).M < Magazine[WPistol] {
		t.Fatal("rage counts its bullets")
	}
}

func TestDashTacklesMonsters(t *testing.T) {
	w := arena(1)
	w.night()
	z := zomb(t, w, 23, 15, Krampus)
	w.Map[C(25, 15)], w.HP[C(25, 15)] = Spike, 10
	run(w, 1, Input{MX: 1, Dash: true})
	run(w, 20, Input{MX: 1})
	if !z.Dead && z.HP == z.MaxHP {
		t.Fatal("not tackled onto the spikes")
	}
}
