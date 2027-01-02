package sim

import (
	"math"
	"testing"
)

// herding is a bare field with a herd about to come down the middle of it.
func herding(n int) *World {
	w := arena(n)
	w.Phase, w.NightNo = Night, 3
	w.ToSpawn, w.spawnT = 1, 1<<20 // the night is not over
	w.Herd.Mid = W * Cell / 2
	return w
}

func TestHerdRunsRoundACastle(t *testing.T) {
	w := herding(1)
	w.put(w.Players[0], 4, 15)
	for i := 22; i <= 37; i++ { // closed on all sides
		for _, c := range [2]int{C(i, 10), C(i, 20)} {
			w.Map[c], w.HP[c] = Wood, 60
		}
	}
	for y := 10; y <= 20; y++ {
		for _, c := range [2]int{C(22, y), C(37, y)} {
			w.Map[c], w.HP[c] = Wood, 60
		}
	}
	was := w.Map
	w.stampede()
	n := len(w.Herd.Deer)
	left, right, slow, all := 0, 0, 0, 0
	for tick := 0; len(w.Herd.Deer) > 0; tick++ {
		if tick > 8*TPS {
			t.Fatalf("%d of %d have not left", len(w.Herd.Deer), n)
		}
		w.updateHerd()
		w.Tick++
		for _, d := range w.Herd.Deer {
			c := At(d.X, d.Y)
			if w.Map[c] == Wood || c%W > 22 && c%W < 37 && c/W > 10 && c/W < 20 {
				t.Fatalf("a deer in the castle at %d, %d", c%W, c/W)
			}
			if c/W == 15 {
				if c%W < 22 {
					left++
				} else {
					right++
				}
			}
			all++
			if math.Hypot(d.VX, d.VY) < herdSpeed*0.8 {
				slow++
			}
		}
	}
	if left == 0 || right == 0 {
		t.Errorf("all on one side: %d, %d", left, right)
	}
	if slow*20 > all {
		t.Errorf("slow for %d of %d steps", slow, all)
	}
	if w.Map != was {
		t.Error("they broke something")
	}
}

func TestHerdLeapsWhereThereIsNoWayRound(t *testing.T) {
	w := herding(1)
	w.put(w.Players[0], 4, 25)
	for x := 1; x < W-1; x++ {
		w.Map[C(x, 12)], w.HP[C(x, 12)] = Rock, 120
	}
	w.stampede()
	for range 8 * TPS {
		w.updateHerd()
		w.Tick++
	}
	if n := len(w.Herd.Deer); n > 0 {
		t.Fatalf("%d are stuck", n)
	}
}

func TestHerdHurtsButDoesNotKillAHealthySanta(t *testing.T) {
	worst := 100
	for x := 24; x <= 35; x++ {
		w := herding(2)
		p := w.Players[0]
		w.put(p, x, 15)
		w.put(w.Players[1], 3, 15)
		w.stampede()
		for range 5 * TPS {
			w.Update(nil)
		}
		if p.Dead {
			t.Fatalf("dead in column %d", x)
		}
		worst = min(worst, p.HP)
		if q := w.Players[1]; q.HP != 100 {
			t.Errorf("%d health left far from it", q.HP)
		}
	}
	if worst > 85 {
		t.Errorf("the worst that happened left %d health", worst)
	}
	t.Log("the worst left", worst)
}

func TestHerdTramplesMonsters(t *testing.T) {
	w := herding(1)
	w.put(w.Players[0], 3, 15)
	for x := 25; x < 35; x++ {
		w.SpawnZombie(C(x, 15), Krampus)
		w.SpawnZombie(C(x, 17), Elf)
	}
	hp := 0
	for _, z := range w.Zombies {
		hp += z.HP
	}
	w.stampede()
	for range 4 * TPS {
		w.updateHerd()
		w.Tick++
	}
	now := 0
	for _, z := range w.Zombies {
		now += max(0, z.HP)
	}
	if now > hp*3/4 || w.KillsBy[ByHerd] == 0 || w.KillsBy[ByHerd] == 20 {
		t.Errorf("%d of %d health left, %d of 20 dead", now, hp, w.KillsBy[ByHerd])
	}
	t.Logf("%d of %d health left, %d of 20 dead", now, hp, w.KillsBy[ByHerd])
}

func TestNoHerdInTheFirstNight(t *testing.T) {
	w := arena(1)
	for night, want := range []int{0, 1, 1, 1, 1, 2, 2} {
		w.NightNo = night + 1
		if w.planHerd(); w.Herd.left != want {
			t.Errorf("night %d: %d stampedes instead of %d", night+1, w.Herd.left, want)
		}
	}
}
