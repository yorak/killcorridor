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
		if x, y := c%W, c/W; x > 0 && y > 0 && x < W-1 && y < H-1 {
			w.Map[c], w.HP[c], w.Pick[c] = Snow, 0, 0
		}
	}
	w.NSpawners = 0
	for i := range n {
		p := w.AddPlayer()
		w.put(p, 20+4*i, 15)
		p.Slots[Guns][0] = holding(WRifle, -1)
	}
	w.Sleigh, w.T = Sleigh{}, 1<<20 // a day without Santa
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
	w.NightNo = 3 // the first nights forgive more
	if early := (&World{Rules: w.Rules}).mishap(); early >= w.mishap() {
		t.Fatalf("accidents hurt %v at first and %v later", early, w.mishap())
	}
	w.Map[C(29, 15)], w.HP[C(29, 15)] = Rock, 99 // or they get pushed out of range
	run(w, 60*30, Input{Fire: true, AX: 1})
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
	w.night()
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

// park puts the sleigh in its place with the goods of stage s, and p next to it.
func (w *World) park(p *Player, s Stage) {
	w.Stage, w.Stock, w.T = s, w.stock(s), 1<<20
	w.Sleigh = Sleigh{On: true, Parked: true, Dir: 1, X: SleighX, Y: SleighY}
	w.fillBays()
	c := At(SleighX, SleighY)
	w.put(p, c%W, c/W)
}

func TestDigStakeAndDrop(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	use, no := Input{Use: true, AX: 1}, Input{}
	p.Carry, p.CarryN = int(KShovel)+1, 1
	dig := Input{Fire: true, AX: 1}
	run(w, 100, dig)
	if w.Map[C(21, 15)] != Pit || !p.Snow {
		t.Fatal("no pit")
	}
	run(w, 20, no)
	run(w, 100, use)
	if w.Map[C(21, 15)] != Snow || p.Snow {
		t.Fatal("cannot put the snow back")
	}
	run(w, 20, no)
	run(w, 30, use)
	if w.Map[C(21, 15)] != Snow || !p.Snow {
		t.Fatal("cannot take snow from the ground")
	}
	run(w, 20, no)
	run(w, 1, dig)
	run(w, 20, no)
	p.Carry = 0
	w.Bundles = []*Bundle{{Kind: KSpike, N: 3, X: p.X, Y: p.Y}}
	run(w, 30, use)
	if p.Carry != int(KSpike)+1 || p.CarryN != 3 {
		t.Fatal("not carrying")
	}
	run(w, 1, no)
	run(w, 1, Input{Use: true, AX: -1})
	if p.CarryN != 3 {
		t.Fatal("spikes went on flat ground")
	}
	run(w, 1, no)
	run(w, 1, use)
	if w.Map[C(21, 15)] != Spike || p.CarryN != 2 {
		t.Fatal("spikes not in the pit")
	}
	run(w, 1, no)
	w.Stage, w.T = StageWalls, 1 // what is in hand stays there
	run(w, 1, no)
	if p.Carry != int(KSpike)+1 || p.CarryN != 2 || w.Stage != StageSpikes {
		t.Fatal("lost the spikes")
	}
	p.Carry, p.CarryN = 0, 0
	run(w, 3, Input{Use: true, Fire: true, AY: -1})
	if w.Map[C(20, 14)] != Snow {
		t.Fatal("dug with bare hands")
	}
}

func TestSleighServesARowOneThingAtATime(t *testing.T) {
	w := arena(3)
	p := w.Players[0]
	use, no := Input{Use: true}, Input{}
	row := func() (n int) {
		for i := range w.Bays() {
			if _, _, k := w.Bay(i); k == w.Stage.Goods() {
				n++
			}
		}
		return
	}
	w.park(p, StageDig)
	if row() != 3 {
		t.Fatalf("%d shovels for three", row())
	}
	run(w, 1, use)
	if !p.HasShovel() || row() != 2 {
		t.Fatalf("carries %d, %d left", p.Carry, row())
	}
	run(w, 1, no)
	for _, s := range []Stage{StageWalls, StageSpikes, StageLights} {
		p.Carry, p.CarryN = 0, 0
		w.park(p, s)
		kind := s.Goods()
		n := w.Stock
		run(w, 60, use) // however long it is held
		if p.Carry != kind+1 || p.CarryN != 1 || w.Stock != n-1 {
			t.Fatalf("stage %d: carries %d of %d", s, p.CarryN, p.Carry-1)
		}
		run(w, restock, no)
		if row() != 3 {
			t.Fatalf("stage %d: nothing took its place", s)
		}
		p.Aim = 0
		w.Map[p.Target()] = Water // nowhere to put it
		run(w, 1, use)
		if p.Carry != 0 || w.Stock != n {
			t.Fatalf("stage %d: not returned", s)
		}
		run(w, 1, no)
		for i := 0; w.Stock > 0; i++ {
			if i > 100 {
				t.Fatal("never empty")
			}
			p.Carry = 0
			for i := range w.Bays() {
				if x, y, k := w.Bay(i); k >= 0 {
					p.X, p.Y = x, y+4
				}
			}
			run(w, 1, use)
			run(w, restock, no)
			if row() != min(3, w.Stock) {
				t.Fatalf("stage %d: %d in the row, %d in all", s, row(), w.Stock)
			}
		}
		p.Carry = 0
	}
}

func TestHandsAreEmptiedAtNightfallOnly(t *testing.T) {
	for _, k := range []uint8{KShovel, KWood, KSpike, KParcel} {
		w := arena(1)
		p := w.Players[0]
		p.Carry, p.CarryN = int(k)+1, 1
		w.beginDay()
		for w.Phase == Day {
			if p.Carry != int(k)+1 || p.CarryN != 1 {
				t.Fatalf("kind %d gone in stage %d", k, w.Stage)
			}
			w.T = 1
			run(w, 1, Input{})
		}
		if p.Carry != 0 {
			t.Fatalf("kind %d still there at night", k)
		}
	}
}

func TestShovelIsTossedAway(t *testing.T) {
	use, no := Input{Use: true, AX: 1}, Input{}
	c := C(21, 15)
	for _, k := range []struct {
		name  string
		stage Stage
		prep  func(w *World, p *Player)
		in    Input
		carry int
	}{
		{"sleigh", StageWalls, func(w *World, p *Player) { w.park(p, StageWalls) }, use, int(KWood) + 1},
		{"ground", StageSpikes, func(w *World, p *Player) { w.Bundles = []*Bundle{{Kind: KSpike, N: 1, X: p.X, Y: p.Y}} }, use, int(KSpike) + 1},
		{"placed", StageSpikes, func(w *World, p *Player) { w.Map[c], w.HP[c] = Wood, MaxHP[Wood] }, use, int(KWood) + 1},
		{"present", StageGifts, func(w *World, p *Player) { w.Drops = []*Drop{{K: -1, X: p.X, Y: p.Y}} }, no, 0},
		{"gun", StageGifts, func(w *World, p *Player) {}, Input{Fire: true, AX: 1}, 0},
	} {
		for _, walled := range []bool{false, true} {
			w := arena(1)
			p := w.Players[0]
			w.Stage = k.stage
			p.Carry, p.CarryN, p.Snow = int(KShovel)+1, 1, true
			k.prep(w, p)
			x, y := p.X, p.Y
			if walled { // no way out for it
				at := At(x, y)
				for d := -4; d <= 4; d++ {
					for _, o := range []int{d - 4*W, d + 4*W, d*W - 4, d*W + 4} {
						w.Map[at+o] = Rock
					}
				}
			}
			run(w, 1, k.in)
			if p.Carry != k.carry || p.Snow {
				t.Fatalf("%s: carries %d", k.name, p.Carry)
			}
			if walled {
				if len(w.Bundles) > 0 {
					t.Fatalf("%s: tossed through a rock", k.name)
				}
				continue
			}
			run(w, tossTicks+1, no)
			if len(w.Bundles) != 1 || w.Bundles[0].Kind != KShovel || w.Bundles[0].Z > 0 {
				t.Fatalf("%s: no shovel on the ground", k.name)
			}
			b := w.Bundles[0]
			if d := math.Hypot(b.X-x, b.Y-y); d < farOff-Cell || w.Map[At(b.X, b.Y)] != Snow || w.berthed(At(b.X, b.Y)) {
				t.Fatalf("%s: landed %.0f pixels off on tile %d", k.name, d, w.Map[At(b.X, b.Y)])
			}
			if k.stage < StageGifts { // it is still there in the next stage
				w.T = 1
				run(w, 1, no)
			}
			p.Carry, p.CarryN, p.X, p.Y = 0, 0, b.X, b.Y
			w.Sleigh, w.Drops, p.stuck, p.LiftT = Sleigh{}, nil, 0, 0
			run(w, 1, no)
			run(w, 1, use)
			if !p.HasShovel() {
				t.Fatalf("%s: cannot fetch the shovel", k.name)
			}
		}
	}
}

// Without anything to pick up, the digging goes on.
func TestShovelStaysInHand(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	w.Stage = StageWalls
	p.Carry, p.CarryN = int(KShovel)+1, 1
	run(w, 1, Input{Fire: true, AX: 1})
	if w.Map[C(21, 15)] != Pit || !p.HasShovel() {
		t.Fatal("cannot dig any more")
	}
}

func TestNoWeaponsByDay(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	x, y := XY(C(30, 15))
	run(w, 60, Input{Fire: true, AX: 1, Grenade: true, Next: true, Alt: true})
	if len(w.Grenades) > 0 || p.In(Guns).M != Magazine[WRifle] || p.Gun() != WRifle {
		t.Fatal("armed by day")
	}
	p.Carry, p.CarryN = int(KShovel)+1, 1
	run(w, 1, Input{})
	run(w, 1, Input{Fire: true, AX: 1})
	if w.Map[C(21, 15)] != Pit {
		t.Fatal("the big button does not dig")
	}
	z := w.SpawnZombie(At(x, y), Troll) // out of a present
	hp := z.HP
	p.Carry = 0
	run(w, 1, Input{})
	run(w, 60, Input{Fire: true, AX: 1})
	if z.HP == hp {
		t.Fatal("no way to defend oneself")
	}
}

func TestSleighPloughsItsWay(t *testing.T) {
	for seed := range uint64(20) {
		w := New(seed)
		for range 1 + seed%6 {
			w.AddPlayer()
		}
		x, y := XY(At(SleighX, SleighY))
		broken := 0
		for i, k := range []uint8{Wood, Tree, Pit, Spike, Parcel, Water} {
			c := At(x+float64(i-3)*Cell, y)
			w.Map[c], w.HP[c] = k, max(1, MaxHP[k])
		}
		for !w.Sleigh.Parked {
			w.Update(nil)
			for _, e := range w.Events {
				if e.Kind == EvBreak {
					broken++
				}
			}
		}
		w.Update(nil)
		for c, k := range w.Map {
			if w.berthed(c) && k != Snow && k != Rubble && k != Border && k != Pit && k != Spike {
				t.Fatalf("seed %d: tile %d under the sleigh", seed, k)
			}
		}
		if w.Map[At(x-Cell, y)] != Pit || w.Map[At(x, y)] != Spike || w.HP[At(x, y)] != MaxHP[Spike] {
			t.Fatalf("seed %d: the sleigh filled a pit", seed)
		}
		if broken < 3 {
			t.Fatal("nothing splintered")
		}
		p := w.Players[0]
		p.Carry = int(KWood) + 1
		if w.CanPlace(KWood, At(SleighX, SleighY+10)) {
			t.Fatal("a wall through the sleigh")
		}
	}
}

// TestWalledInByDay: there is always a way to the shovels.
func TestWalledInByDay(t *testing.T) {
	for _, k := range []uint8{Wood, Tree} {
		w := arena(1)
		c := C(21, 15)
		w.Map[c], w.HP[c] = k, MaxHP[k]
		run(w, 60, Input{Fire: true, AX: 1})
		if w.Map[c] != Snow {
			t.Fatalf("tile %d still stands, or there is a pit: %d", k, w.Map[c])
		}
	}
}

func TestRaggedWallLeavesTheGatesOpen(t *testing.T) {
	for seed := range uint64(60) {
		w := New(seed)
		deep := 0
		for c, k := range w.Map {
			x, y := c%W, c/W
			if edge := min(x, y, W-1-x, H-1-y); k == Border && edge > 0 {
				deep++
			} else if k != Border && edge == 0 {
				t.Fatal("a hole in the wall")
			}
		}
		if deep < 40 {
			t.Fatalf("seed %d: not ragged, %d", seed, deep)
		}
		var f Field
		w.toTree = true
		w.solve(&f, YuleCells[:])
		for _, s := range w.Spawners {
			if f[s] >= inf {
				t.Fatalf("seed %d: gate %d is walled up", seed, s)
			}
		}
	}
}

func TestDayGoesThroughItsStages(t *testing.T) {
	w := New(4)
	w.AddPlayer()
	seen, gifts := []Stage{w.Stage}, 0
	first := w.DayLeft()
	for w.Phase == Day {
		w.Update(nil)
		if s := seen[len(seen)-1]; w.Stage != s {
			seen = append(seen, w.Stage)
			if !w.Sleigh.Parked || w.Stock == 0 {
				t.Fatalf("stage %d without goods", w.Stage)
			}
		}
		for _, e := range w.Events {
			if e.Kind == EvThrow {
				gifts++
			}
		}
	}
	if !slices.Equal(seen, []Stage{0, 1, 2, 3, 4}) || gifts < 2 || w.Sleigh.Parked {
		t.Fatalf("stages %v, %d presents", seen, gifts)
	}
	if d := w.Tick - first; d < -60 || d > 60 || len(w.Drops)+len(w.Bundles) > 0 {
		t.Fatalf("%d ticks off, %d things left lying about", d, len(w.Drops)+len(w.Bundles))
	}
	day := func(n int) (t int) {
		w.NightNo = n
		for s := range NStages {
			t += w.stageTime(s)
		}
		return
	}
	if second, third := day(1), day(2); second <= third || first-flight <= second {
		t.Fatal("the first days are not longer")
	}
}

func TestFirstNightsAreGentle(t *testing.T) {
	last := 0
	for n := range 4 {
		w := New(1)
		w.AddPlayer()
		w.NightNo = n
		w.startNight()
		if w.ToSpawn <= last || n == 0 && w.ToSpawn > 12 {
			t.Fatalf("night %d: %d after %d", n+1, w.ToSpawn, last)
		}
		last = w.ToSpawn
	}
}

func TestTrench(t *testing.T) {
	w := arena(1)
	w.Players[0].Carry = int(KShovel) + 1
	run(w, 1, Input{Fire: true, AX: 1})
	run(w, 14, Input{Fire: true, Dash: true, MX: 1, MY: 0.2})
	n := 0
	for x := 20; x < 26; x++ {
		if w.Map[C(x, 15)] == Pit {
			n++
		}
	}
	if n < 4 || trap(w, At(w.Players[0].X, w.Players[0].Y)) {
		t.Fatalf("%d cells dug, on tile %d", n, w.Map[At(w.Players[0].X, w.Players[0].Y)])
	}
}

func TestLightsOnWalls(t *testing.T) {
	for _, base := range []uint8{Tree, Rock, Wood} {
		w := arena(1)
		p := w.Players[0]
		c := C(21, 15)
		w.Map[c], w.HP[c] = base, MaxHP[base]
		p.Carry, p.CarryN = int(KParcel)+1, 1
		run(w, 1, Input{Use: true, AX: 1})
		if w.Map[c] != Parcel || w.Under(c) != base {
			t.Fatalf("no lights on tile %d", base)
		}
		if cost := w.enter(c); (cost > 40) != (base != Tree) {
			t.Fatalf("on tile %d costs %d", base, cost)
		}
		run(w, 20, Input{})
		run(w, 1, Input{Use: true, AX: 1})
		if w.Map[c] != base || p.Carry != int(KParcel)+1 {
			t.Fatalf("got tile %d back for %d", w.Map[c], base)
		}
	}
}

func TestReadySkipsAStage(t *testing.T) {
	w := arena(2)
	r := Input{Ready: true}
	run(w, 3, r, r) // still held from the lobby
	run(w, 1, Input{}, Input{})
	run(w, 1, r, Input{})
	if w.Stage != StageDig {
		t.Fatal("one player decided for both")
	}
	for s := StageWalls; s <= StageGifts; s++ {
		run(w, 1, Input{}, r)
		if s == StageWalls && w.Stage != s {
			t.Fatal("stage not skipped")
		}
		run(w, 1, Input{}, Input{})
		run(w, 1, r, Input{})
		run(w, 1, Input{}, Input{})
	}
	if w.Stage != StageGifts || w.Phase != Day {
		t.Fatalf("stage %d", w.Stage)
	}
	run(w, 1, Input{}, r)
	run(w, 22*(w.stock(StageGifts)+2), Input{}, Input{})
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
		if z.Dead || z.Cell != c || w.Map[c] >= Solid && w.Map[c] != Rock && w.Map[c] != Wood && w.Map[c] != Parcel && !w.mountain(c) || w.pbox[c] > 0 {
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
			if t0 := w.Map[At(p.X, p.Y)]; t0 >= Solid && !(p.Up && t0 == Rock) {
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
	if p.HP != 100-int(w.Rules.Thorns*w.mishap()+0.5) || p.Blood == 0 || w.HP[C(22, 15)] != 9 {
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
	if p.HP > 100-int(59*w.mishap()) {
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

// Lights that sizzle in somebody's hands leave time to throw them, with either button.
func TestSizzlingLightsCanBeThrown(t *testing.T) {
	for name, light := range map[string]func(w *World, q *Player){
		"shot":  func(w *World, q *Player) { run(w, 1, Input{Fire: true, AX: 1}) },
		"fire":  func(w *World, q *Player) { w.burnP(q) },
		"blast": func(w *World, q *Player) { w.booms = append(w.booms, boom{At(q.X, q.Y) + 1, 2, 1, -1}) },
	} {
		for _, in := range []Input{{Fire: true, AX: 1}, {Use: true, AX: 1}} {
			w := arena(2)
			w.night()
			q := w.Players[1]
			q.Carry, q.CarryN = int(KParcel)+1, 1
			light(w, q)
			run(w, 1)
			if q.CarryFuse < 3*TPS {
				t.Fatalf("%s: %d ticks to throw them", name, q.CarryFuse)
			}
			q.VX, q.VY, q.Burn = 0, 0, 0
			w.Map[At(q.X, q.Y)+1], w.HP[At(q.X, q.Y)+1] = Tree, 100 // where they could hang
			if d := w.Offer(q); d != DoThrow {
				t.Fatalf("%s: offers %d", name, d)
			}
			w.Map[At(q.X, q.Y)+1] = Snow
			run(w, 1, Input{}, in)
			if q.Carry != 0 || q.CarryFuse != 0 || len(w.Bundles) != 1 || w.Bundles[0].Fuse == 0 {
				t.Fatalf("%s: not thrown with %+v", name, in)
			}
			hp := q.HP
			run(w, 5*TPS)
			if len(w.Bundles) != 0 || q.HP != hp {
				t.Fatalf("%s: bundles %d hp %d->%d", name, len(w.Bundles), hp, q.HP)
			}
		}
	}
}

func TestSizzlingLightsAreRare(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	w.NightNo = 5
	lit := 0
	for range 1000 {
		w.park(p, StageLights)
		p.Carry, p.CarryN, p.CarryFuse = 0, 0, 0
		run(w, 1, Input{Use: true})
		if p.Carry != int(KParcel)+1 {
			t.Fatal("no lights")
		}
		if p.CarryFuse > 0 {
			lit++
		}
		run(w, 1, Input{})
	}
	if lit < 15 || lit > 70 {
		t.Fatalf("%d of 1000", lit)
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
func field() *World { return fieldOf(5) }

func fieldOf(seed uint64) *World {
	w := New(seed)
	w.put(w.AddPlayer(), 55, 26)
	for c := range NC {
		x, y := c%W, c/W
		if x > 0 && y > 0 && x < W-1 && y < H-1 && w.Map[c] != Yule {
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
	ways, different := 0, 0
	for seed := range uint64(16) { // where the snow is rough is a matter of luck
		w := fieldOf(seed)
		run(w, 30)
		n := map[int]bool{}
		for _, way := range w.Ways {
			n[way[len(way)/2]] = true
		}
		ways += len(w.Ways)
		different += len(n)
	}
	if ways < 60 || different < 35 {
		t.Fatalf("%d ways, %d different", ways, different)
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

func TestLitterVanishesAtDusk(t *testing.T) {
	w := arena(1)
	x, y := XY(C(50, 25))
	w.Bundles = []*Bundle{{Kind: KSpike, N: 1, X: x, Y: y}, {Kind: KParcel, N: 1, X: x, Y: y, Fuse: 99}}
	w.Drops = []*Drop{{X: x, Y: y, K: WRocket, N: 1}, {X: x, Y: y, K: -1}}
	p := w.Players[0]
	p.Carry, p.CarryN = int(KWood)+1, 2
	w.startNight()
	if len(w.Drops) != 0 || p.Carry != 0 || len(w.Bundles) != 1 || w.Bundles[0].Fuse == 0 {
		t.Fatalf("%d weapons, %d bundles, carries %d", len(w.Drops), len(w.Bundles), p.Carry)
	}
}

func TestWavesOnlyDependOnNightAndTeam(t *testing.T) {
	for n := 1; n <= MaxPlayers; n++ {
		easy, hard := arena(n), arena(n)
		for night := 1; night <= 6; night++ {
			for i, p := range hard.Players {
				p.HP, p.Dead = 5, i > 0
			}
			hard.TreeHP = 1
			for _, w := range []*World{easy, hard} {
				w.NightNo = night - 1
				w.startDay()
				w.startNight()
				if want := Waves[n-1].First + (night-1)*Waves[n-1].More; w.ToSpawn != want {
					t.Errorf("%d players, night %d: %d monsters instead of %d", n, night, w.ToSpawn, want)
				}
			}
		}
	}
}

func TestDayHealsEverybodyFully(t *testing.T) {
	w := arena(3)
	w.NightNo = 3
	w.Players[0].HP = 1
	w.Players[1].HP, w.Players[1].Dead = 0, true
	w.startDay()
	for i, p := range w.Players {
		if p.Dead || p.HP != 100 {
			t.Errorf("player %d has %d health in the morning, dead: %t", i, p.HP, p.Dead)
		}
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
	w.night()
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

func TestShovelOnlyHits(t *testing.T) {
	w := arena(1)
	run(w, 1, Input{AX: 1, Alt: true})
	if w.Map[C(21, 15)] != Snow {
		t.Fatal("the hitting button digs")
	}
	w = arena(1)
	w.night()
	z := zomb(t, w, 21, 15, Troll)
	run(w, 1, Input{AX: 1, Alt: true})
	if z.HP == z.MaxHP {
		t.Fatalf("troll has %d of %d", z.HP, z.MaxHP)
	}
}

func TestOneOfEveryWeapon(t *testing.T) {
	w := arena(1)
	w.night()
	p := w.Players[0]
	hold := func(n int, in Input) { in.AX = 1; run(w, n, in); run(w, 1, Input{AX: 1}) }
	lay := func(k int) { w.Drops = append(w.Drops, &Drop{X: p.X, Y: p.Y, K: k, N: weaponAmmo[k]}) }
	for k := range NWeapons {
		if weaponAmmo[k] == 0 || p.Has(k) {
			continue
		}
		lay(k)
		run(w, 2, Input{})
		if !p.Has(k) || len(w.Drops) != 0 {
			t.Fatalf("no %s: holds %v, %d on the ground", WeaponNames[k], p.Slots, len(w.Drops))
		}
	}
	if p.Has(TMittens) {
		t.Fatal("mittens over the tools")
	}
	for h, all := range [2]int{WBfg, 4} { // the pistol is not among them here
		seen := map[int]bool{}
		for range all {
			seen[p.In(h).K] = true
			hold(3, [2]Input{{Next: true}, {Next2: true}}[h]) // a tap
		}
		if len(seen) != all {
			t.Fatalf("taps found %v", seen)
		}
	}
	for p.Gun() != WRifle {
		hold(3, Input{Next: true})
	}
	hold(longPress+5, Input{Next: true})
	if p.Has(WRifle) || p.Gun() != WShotgun || len(w.Drops) != 1 || w.Drops[0].K != WRifle || w.Drops[0].X < p.X+15 {
		t.Fatalf("holds %v, %v", p.Slots, w.Drops)
	}
	for range NWeapons {
		hold(longPress+30, Input{Next: true})
		hold(longPress+30, Input{Next2: true})
	}
	if p.Gun() < 0 || p.Next(Guns) >= 0 || p.Tool() != TMittens { // the last gun stays
		t.Fatalf("holds %v", p.Slots)
	}
	w.Phase, w.T, w.Stage = Day, 1, StageGifts
	for w.Phase == Day {
		run(w, 1, Input{})
	}
	if len(w.Drops) != 0 {
		t.Fatal("weapons left lying about at nightfall")
	}
	w.Drops = nil
	n := p.Grenades
	run(w, 5, Input{Use: true, AX: 1})
	if len(w.Grenades) != 1 || p.Grenades != n-1 {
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
	if len(seen) != 9 { // tiers 1 and 2, and the cap
		t.Fatalf("%d kinds", len(seen))
	}
	w.NightNo = 9
	for range 1500 {
		seen[w.randomGift().K] = true
	}
	if len(seen) != NItems-3 { // all but the pistol, the mittens and the baubles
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

func TestClimbingRocks(t *testing.T) {
	w := arena(2)
	w.night()
	p, q := w.Players[0], w.Players[1]
	c := C(21, 15)
	w.Map[c], w.HP[c] = Wood, MaxHP[Wood]
	w.put(q, 20, 16)
	run(w, 120, Input{MX: 1}, Input{Kneel: true})
	if p.Up {
		t.Fatal("on top of a palisade")
	}
	w.Map[c], w.HP[c] = Rock, MaxHP[Rock]
	run(w, 3, Input{MX: 1}, Input{Kneel: true})
	if !p.Up || At(p.X, p.Y) != c {
		t.Fatal("not on the rock")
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
	w = arena(1)
	p = w.Players[0]
	w.Map[c], w.HP[c] = Rock, MaxHP[Rock]
	run(w, 20, Input{MX: 1})
	if p.Up {
		t.Fatal("too quick without help")
	}
	run(w, 32, Input{MX: 1})
	if !p.Up {
		t.Fatal("cannot climb alone")
	}
}

func TestKneelingIsSlowAndAccurate(t *testing.T) {
	w := arena(1)
	p := w.Players[0]
	p.Face = 0.5
	run(w, 1, Input{MX: 1})
	loose := p.spread()
	x := p.X
	run(w, 10, Input{MX: 1, Kneel: true})
	if d := p.X - x; d < 3 || d > 7 || p.spread() >= loose/2 {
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

// barrier is a wall of k from edge to edge at x = 40, with the monsters on the far side of the tree.
func barrier(k uint8) *World {
	w := tree(1)
	w.put(w.Players[0], 3, 3)
	w.night()
	for y := 1; y < H-1; y++ {
		w.Map[C(40, y)], w.HP[C(40, y)] = k, MaxHP[k]
	}
	w.dirty = true
	run(w, 8)
	return w
}

func TestMonstersClimbRocks(t *testing.T) {
	w := barrier(Rock)
	z := zomb(t, w, 41, 14, Krampus)
	at := func(limit int, ok func() bool) (n int) {
		for ; !ok() && n < limit; n++ {
			run(w, 1)
		}
		return
	}
	at(300, func() bool { return z.Cell%W == 40 })
	if n := at(900, func() bool { return z.Cell%W < 40 }); n < 3*TPS || n > 6*TPS {
		t.Fatalf("over it in %d ticks", n)
	}
	if w.Map[C(40, 14)] != Rock {
		t.Fatal("the rock broke")
	}
}

func TestCrowdTramplesItsWayOverPalisades(t *testing.T) {
	for _, n := range []int{2, 12} {
		w := barrier(Wood)
		for i := range n {
			zomb(t, w, 42+i%3, 13+i/3, Krampus)
		}
		over := 0
		for range 60 * 15 {
			run(w, 1)
			for _, z := range w.Zombies {
				if z.Cell%W < 40 {
					over++
				}
			}
			if over > 0 {
				break
			}
		}
		dead := w.KillsBy[ByOwn]
		if n == 2 && (over > 0 || dead > 0) || n == 12 && (over == 0 || dead < pile) {
			t.Fatalf("%d monsters: over %v, %d trampled", n, over, dead)
		}
		for y := 1; y < H-1; y++ {
			if w.Map[C(40, y)] != Wood {
				t.Fatal("they broke through instead")
			}
		}
	}
}

// Rocks and palisades are worth a detour: the horde takes a hole far away.
func TestHordeGoesRoundWhatItCouldClimb(t *testing.T) {
	for _, k := range []uint8{Rock, Wood} {
		w := barrier(k)
		w.Map[C(40, 26)] = Snow
		w.dirty = true
		run(w, 8)
		z := zomb(t, w, 42, 14, Krampus)
		for range 60 * 20 {
			run(w, 1)
			if z.Cell%W == 40 {
				break
			}
		}
		if z.Cell != C(40, 26) {
			t.Fatalf("tile %d: at %d,%d", k, z.Cell%W, z.Cell/W)
		}
	}
}

func TestNothingBreaksARock(t *testing.T) {
	w := arena(1)
	c := C(21, 15)
	w.Map[c], w.HP[c] = Rock, MaxHP[Rock]
	run(w, 60, Input{Fire: true, AX: 1})
	w.damage(c, 9999, 0)
	w.explode(boom{c, 4, 0, -1})
	w.base[c], w.Map[c] = Rock, Parcel // lights on it go off
	w.damage(c, 9999, 0)
	if run(w, 30); w.Map[c] != Rock {
		t.Fatalf("tile %d", w.Map[c])
	}
	for seed := range uint64(40) { // so the sleigh must not find one
		w := New(seed)
		for range 6 {
			w.AddPlayer()
		}
		for _, d := range []float64{-1, 1} {
			w.Sleigh.Dir = d
			for c, k := range w.Map {
				if k == Rock && (w.under(c, SleighX) || w.under(c, SleighX-60*d)) {
					t.Fatalf("seed %d: a rock under the sleigh", seed)
				}
			}
		}
	}
}

func TestReload(t *testing.T) {
	ways := map[string]func(i int) Input{
		"stick":  func(i int) Input { return Input{AX: math.Sin(float64(i) * 0.6), AY: 0.3} },
		"mouse":  func(i int) Input { return Input{Pointer: true, PX: 300 + 40*math.Sin(float64(i)*0.6), PY: 90} },
		"mash":   func(i int) Input { return Input{Fire: i/5%2 == 0} },
		"button": func(i int) Input { return Input{Reload: true} },
	}
	for n, in := range ways {
		w := arena(1)
		w.Rules.Reload = 1
		w.night()
		p := armed(w, WPistol)
		p.In(Guns).M = 0
		run(w, 60, Input{Fire: true, AX: 1})
		if !w.Dry(p) {
			t.Fatalf("%s: reloads by itself", n)
		}
		i := 0
		for ; w.Dry(p); i++ {
			if run(w, 1, in(i)); i > 90 {
				t.Fatalf("%s: too much work", n)
			}
		}
		if i < 15 || p.In(Guns).M != Magazine[WPistol] {
			t.Fatalf("%s: %d ticks, %d rounds", n, i, p.In(Guns).M)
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

// Monsters that are walled in by rocks get out, one by one.
func TestNightEndsWithMonstersBehindRocks(t *testing.T) {
	w := tree(1)
	w.put(w.Players[0], 3, 3)
	w.night()
	z := zomb(t, w, 50, 5, 0)
	for _, d := range [][2]int{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}} {
		w.Map[C(50+d[0], 5+d[1])] = Rock
	}
	w.dirty = true
	run(w, 60*12)
	if apart(z.Cell, C(50, 5)) < 2 {
		t.Fatal("still in there")
	}
}

// The planned line keeps the horde out but for the hole.
func TestLongWallsHaveOneHoleEach(t *testing.T) {
	for seed := range uint64(40) {
		w := New(seed)
		w.AddPlayer()
		w.NightNo = int(seed%4) * 2
		w.setSpawners()
		b := NewBot(Veteran, 1)
		b.Style = Line
		w.updateFlow()
		run(w, 8)
		b.chooseLine(w)
		if len(b.line) == 0 {
			t.Errorf("seed %d, %d gates: no line", seed, w.NSpawners)
			continue
		}
		reach := func() bool {
			seen, todo := [NC]bool{}, slices.Clone(w.Spawners[:w.NSpawners])
			for len(todo) > 0 {
				c := todo[0]
				todo = todo[1:]
				for _, o := range nb4 {
					if n := c + o; n >= 0 && n < NC && !seen[n] && (w.Map[n] < Solid || w.Map[n] == Yule) {
						if w.Map[n] == Yule {
							return true
						}
						seen[n] = true
						todo = append(todo, n)
					}
				}
			}
			return false
		}
		if !reach() {
			t.Fatal("no way in the first place")
		}
		for _, c := range b.line {
			w.Map[c] = Wood
		}
		if reach() {
			t.Errorf("seed %d: leaks", seed)
		}
		if len(b.holes) != len(b.parts(w)) {
			t.Errorf("seed %d: %d holes", seed, len(b.holes))
		}
		for _, h := range b.holes {
			if w.Map[h.c] = Snow; !reach() {
				t.Errorf("seed %d: the hole leads nowhere", seed)
			}
			w.Map[h.c] = Wood
		}
		t.Logf("seed %d: %d gates, %d cells, %d holes", seed, w.NSpawners, len(b.line), len(b.holes))
	}
}

// Two of different lanes in a passage one wide, each going the other way.
func TestHeadOnMonstersPass(t *testing.T) {
	w := tree(1)
	w.put(w.Players[0], 3, 27)
	w.night()
	for x := 2; x < 20; x++ {
		w.Map[C(x, 4)], w.Map[C(x, 6)] = Rock, Rock
	}
	run(w, 8)
	a, b := zomb(t, w, 8, 5, Krampus), zomb(t, w, 9, 5, Krampus)
	a.lane, b.lane = 1, 2
	for range 300 {
		for x := range W { // one lane leads to the right, the other to the left
			for y := range H {
				w.Lanes[1][C(x, y)], w.Lanes[2][C(x, y)] = int32(100-x), int32(100+x)
			}
		}
		run(w, 1)
	}
	if a.Cell%W <= b.Cell%W {
		t.Fatalf("stuck at %d and %d", a.Cell%W, b.Cell%W)
	}
}

func TestSnowFillsHolesAllDay(t *testing.T) {
	use := Input{Use: true, AX: 1}
	for s := range NStages {
		for _, hole := range []uint8{Pit, Water, Ice} {
			for _, shovel := range []bool{false, true} {
				w := arena(1)
				p := w.Players[0]
				w.Stage, w.T, w.Map[C(21, 15)] = s, 1<<20, hole
				if shovel {
					p.Carry, p.CarryN = int(KShovel)+1, 1
				}
				run(w, 1, use)
				if w.Map[C(21, 15)] != Snow || len(w.Grenades) > 0 {
					t.Fatalf("stage %d, shovel %v: tile %d stays", s, shovel, hole)
				}
			}
		}
	}
	w := arena(1)
	w.night()
	w.Map[C(21, 15)] = Pit
	run(w, 30, use)
	if w.Map[C(21, 15)] != Pit {
		t.Fatal("filled at night")
	}
}

func TestGunsWorkWhileThePresentsAreOut(t *testing.T) {
	for s := range NStages {
		w := arena(1)
		p := w.Players[0]
		w.Stage, w.T = s, 1<<20
		*p.In(Guns) = loaded(WPistol)
		m := p.In(Guns).M
		run(w, 1, Input{Fire: true, AX: 1})
		if shot := p.In(Guns).M < m; shot != (s == StageGifts) {
			t.Fatalf("stage %d: shot %v", s, shot)
		}
	}
}

func TestDaysAreShort(t *testing.T) {
	w := New(1)
	w.AddPlayer()
	if s := w.DayLeft() / TPS; s > 130 {
		t.Fatalf("the first day takes %d s", s)
	}
}

func TestNewGunsWaitWhileOneIsInUse(t *testing.T) {
	w := arena(1)
	w.night()
	p := w.Players[0]
	*p.In(Guns) = loaded(WPistol)
	for _, k := range []int{WShotgun, WRocket} {
		w.Drops = []*Drop{{X: p.X, Y: p.Y, K: k, N: 5}}
		run(w, 2, Input{})
	}
	if p.Gun() != WShotgun || !p.Has(WRocket) {
		t.Fatalf("holds %v", p.Slots)
	}
}
