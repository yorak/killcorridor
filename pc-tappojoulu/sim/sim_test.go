package sim

import (
	"fmt"
	"math"
	"testing"
)

// field makes an empty snowfield with n Santas standing in a row at (20+4i, 15).
func arena(n int) *World {
	w := New(1)
	for c := range NC {
		if w.Map[c] != Border {
			w.Map[c], w.HP[c], w.Pick[c] = Snow, 0, 0
		}
	}
	w.NSpawners = 0
	for i := range n {
		p := w.AddPlayer()
		w.put(p, 20+4*i, 15)
	}
	w.dirty = true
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
	run(w, 60*4, Input{Fire: true, AX: 1})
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
	run(w, 60*25, Input{}, Input{})
	if w.Players[0].HP == 100 {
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
	run(w, 60, Input{Fire: true, AX: 1})
	if w.Map[c] != Rubble {
		t.Fatal("crate survived")
	}
	c = C(30, 15)
	w.Map[c], w.HP[c] = Parcel, MaxHP[Parcel]
	w.Map[c+1], w.HP[c+1] = Wood, MaxHP[Wood]
	run(w, 60, Input{})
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
	if len(w.Bundles) != 4+2+2 {
		t.Fatalf("%d bundles delivered", len(w.Bundles))
	}
	kinds := [3]int{}
	for _, b := range w.Bundles {
		kinds[b.Kind]++
		if b.Z != 0 {
			t.Error("still falling")
		}
	}
	if kinds != [3]int{4, 2, 2} {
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
	w := arena(1) // wall at x=30 with a gap at the top
	for y := 4; y < H-1; y++ {
		w.Map[C(30, y)], w.HP[C(30, y)] = Wood, MaxHP[Wood]
	}
	w.night()
	run(w, 7)
	z := zomb(t, w, 31, 9, Krampus)
	for range 60 * 20 {
		run(w, 1)
		w.Players[0].HP = 100
		if w.Map[C(30, 9)] != Wood {
			t.Fatal("broke the wall")
		}
		if z.Cell%W < 30 {
			return
		}
	}
	t.Fatal("never came through")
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
			if w.Map[At(p.X, p.Y)] >= Solid {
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
			for seed := range uint64(4) {
				w := New(seed + 10)
				bots := make([]Bot, n)
				for range n {
					w.AddPlayer()
				}
				in := make([]Input, n)
				placed, deaths, peak, longest, start := 0, 0, 0, 0, 0
				for w.Phase != Over && w.Tick < 60*60*18 {
					for i := range bots {
						in[i] = bots[i].Think(w, w.Players[i])
					}
					w.Update(in)
					if w.Tick%5 == 0 {
						w.check(t)
					}
					peak = max(peak, len(w.Zombies))
					for _, e := range w.Events {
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
				out += fmt.Sprintf("\n  seed %d: nights %d kills %d deaths %d placed %d peak %d ff %d min %d longest night %ds",
					seed, w.Survived, w.Kills, deaths, placed, peak, ff, w.Tick/3600, longest/60)
			}
			t.Log(out)
		})
	}
}
