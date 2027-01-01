package sim

import (
	"math"
	"testing"
)

// pocket is a gate in the west with mountains all round it, and a trench dug right up to it as the only way out.
// As far as the aura reaches it is open for wide cells on each side of that.
func pocket(trench uint8, wide int) *World {
	w := fieldOf(5)
	for c := range w.Map {
		if x, y := c%W, c/W; x > 0 && x < 14 && y > 0 && y < H-1 && w.Map[c] != Spawn {
			w.Map[c], w.HP[c] = Rock, MaxHP[Rock]
			if y == 14 && x > 3 {
				w.Map[c], w.HP[c] = trench, 0
			} else if abs(y-14) <= wide && w.Naughty(c) {
				w.Map[c], w.HP[c] = Snow, 0
			}
		}
	}
	w.dirty = true
	run(w, 10)
	w.night()
	return w
}

// escape sends n monsters out of the gate, one every gap ticks, and tells how many got away from the mountains in
// that many seconds, and how many were trampled.
func escape(w *World, n, gap, seconds int) (out, trampled int) {
	left, next := map[int]bool{}, 0
	for t := range seconds * TPS {
		if n > 0 && t >= next {
			if w.SpawnZombie(w.Spawners[0], Krampus) != nil {
				n--
				next = t + gap
			} else { // as in updateSpawning
				w.press(w.Spawners[0])
			}
		}
		w.ToSpawn = 1
		w.TreeHP = w.TreeMax
		w.Update(nil)
		for _, z := range w.Zombies {
			if z.Cell%W >= 14 {
				left[z.ID] = true
				z.Dead, w.Occ[z.Cell] = true, nil // out of the way
			}
		}
	}
	return len(left), w.KillsBy[ByOwn]
}

// A trench as close to the gate as it can be dug, between mountains, used to hold the first waves up for minutes.
func TestJamAtTheGateGoesOverTheMountains(t *testing.T) {
	for wide := range 4 {
		var out [2]int
		trod := 0
		for i, jam := range []float64{0, Default.Jam} {
			w := pocket(Pit, wide)
			w.purge()
			w.Rules.Jam, w.dirty = jam, true
			var dead int
			out[i], dead = escape(w, 37, 23, 30)
			trod = dead
			if jam == 0 && dead > 0 || jam > 0 && dead > 12 {
				t.Errorf("jam %v: %d trampled", jam, dead)
			}
		}
		t.Logf("%d wide: %d got away without climbing, %d with it, %d trampled", 1+2*wide, out[0], out[1], trod)
		if out[0] > 15 || out[1] < 22 {
			t.Errorf("too few")
		}
	}
}

// The boulders round the battlefield can be climbed too, but nobody leaves the picture, and all come down again.
func TestTheEdgeOfTheWorldHolds(t *testing.T) {
	w := pocket(Pit, 0)
	for c, k := range w.Map {
		if k == Rock {
			w.Map[c], w.HP[c] = Border, MaxHP[Border]
		}
	}
	w.purge()
	w.dirty = true
	up, n := 0, 37
	for k := range 80 * TPS {
		if k%23 == 0 && n > 0 && w.SpawnZombie(w.Spawners[0], Krampus) != nil {
			n--
		}
		w.ToSpawn, w.TreeHP = 1, w.TreeMax
		w.Update(nil)
		for _, z := range w.Zombies {
			if w.Map[z.Cell] == Border {
				up++
			}
			if !inner(z.Cell) {
				t.Fatal("out of the picture")
			}
			if z.Cell%W >= 14 { // down again, and out of the way
				z.Dead, w.Occ[z.Cell] = true, nil
			}
		}
	}
	if up == 0 {
		t.Fatal("nobody climbed")
	}
	if n > 0 || len(w.Zombies) > 1 || len(w.Zombies) == 1 && !w.Zombies[0].Dead {
		t.Fatalf("%d still in the gate, %d on the way", n, len(w.Zombies))
	}
}

// Three pits in a row between rocks are a kill corridor, not a jam.
func TestShortCorridorHolds(t *testing.T) {
	w := pocket(Snow, 0)
	for x := 10; x < 13; x++ {
		w.Map[C(x, 14)] = Pit
	}
	w.dirty = true
	if out, dead := escape(w, 12, 120, 40); dead > 0 || out != 12 {
		t.Fatalf("%d out, %d trampled", out, dead)
	}
}

func TestGateMakesSantasSick(t *testing.T) {
	for _, phase := range []Phase{Day, Night} {
		w := fieldOf(5)
		p := w.Players[0]
		gx, gy := XY(w.Spawners[0])
		w.put(p, 16, 14)
		p.fineX, p.fineY = p.X, p.Y
		if w.Phase = phase; phase == Night {
			w.night()
		}
		sick, closest := 0, math.Inf(1)
		for range 20 * TPS {
			run(w, 1, Input{MX: -1, Dash: w.Tick%50 == 0})
			for _, e := range w.Events {
				if e.Kind == EvSick {
					sick++
				}
			}
			closest = min(closest, math.Hypot(p.X-gx, p.Y-gy))
		}
		if sick < 3 || closest < w.Aura()-5 {
			t.Fatalf("phase %d: sick %d times, came as close as %.0f", phase, sick, closest)
		}
	}
}

// Wherever a Santa ends up near a gate, he gets out.
func TestSickSantasGetOut(t *testing.T) {
	for seed := range uint64(30) {
		w := New(seed)
		p := w.AddPlayer()
		w.Sleigh, w.T = Sleigh{}, 1<<20
		s := w.Spawners[0]
		for _, o := range []int{0, W, -W, 1, -1} {
			if c := s + o; w.Map[c] < Solid {
				w.put(p, c%W, c/W)
			}
		}
		b := NewBot(Veteran, seed)
		for range 20 * TPS {
			var in Input
			b.walkTo(w, p, C(W/2-3, H/2), &in)
			run(w, 1, in)
		}
		if w.gateNear(p.X, p.Y) >= 0 {
			t.Errorf("seed %d: still at the gate", seed)
		}
	}
}

func TestNoDiggingOrBuildingAtTheGate(t *testing.T) {
	w := fieldOf(5)
	s := w.Spawners[0]
	near, far := s+2, s+3
	for _, c := range []int{near, far} {
		w.Map[c] = Snow
		if ok := c == far; w.CanDig(c) != ok || w.CanPlace(KWood, c) != ok {
			t.Fatalf("%d cells away: dig %v, build %v", c-s, w.CanDig(c), w.CanPlace(KWood, c))
		}
		w.Map[c] = Pit
		if ok := c == far; w.CanPlace(KSpike, c) != ok || w.canFill(c) != ok {
			t.Fatalf("a pit %d cells away", c-s)
		}
	}
	// what was built before the gate opened goes, and what lies there moves
	w.Map[near+W], w.Map[near-W], w.Map[far-W] = Wood, Spike, Wood
	x, y := XY(near)
	w.Drops = append(w.Drops, &Drop{X: x, Y: y, K: WRifle, N: 9})
	w.setSpawners()
	if w.NSpawners != 1 || w.Map[near] != Snow || w.Map[near+W] != Snow || w.Map[near-W] != Snow || w.Map[far] != Pit || w.Map[far-W] != Wood {
		t.Fatal("not purged as it should")
	}
	if d := w.Drops[0]; w.Naughty(At(d.X, d.Y)) {
		t.Fatal("nobody can get the rifle")
	}
}
