package sim

import "testing"

// gauntlet sends the whole wave of a night for one player through a lane between rocks with sets of spikes in it, one
// behind the other, and nobody there to shoot. It tells how many came, and what share of them the spikes killed.
func gauntlet(night, sets int, rules func(r *Rules)) (wave int, killed float64) {
	w := pocket(Snow, 0)
	if rules != nil {
		rules(&w.Rules)
	}
	w.Phase, w.NightNo = Day, night-1
	w.startNight()
	w.NSpawners, w.raids, w.bosses = 1, 0, 0
	for i := range sets {
		c := w.Spawners[0] + 3 + i
		w.Map[c], w.HP[c] = Spike, w.Fresh(Spike)
	}
	w.dirty = true
	wave = w.ToSpawn
	for range 240 * TPS {
		if w.Phase != Night {
			break
		}
		w.TreeHP, w.Players[0].HP = w.TreeMax, 100
		w.Update(nil)
		for _, z := range w.Zombies {
			if z.Cell%W >= 15 {
				z.Dead, w.Occ[z.Cell] = true, nil // through
			}
		}
	}
	return wave, float64(w.KillsBy[BySpikes]) / float64(wave)
}

// Spikes hurt and wear the horde down, but it takes several to kill, and guns to win.
func TestSpikesAloneDoNotStopAWave(t *testing.T) {
	for _, k := range []struct {
		night, sets int
		least, most float64
	}{
		{1, 1, 0, 0.1}, {3, 1, 0, 0.2}, {5, 1, 0, 0.2}, {7, 1, 0, 0.2}, // one set
		{3, 4, 0.3, 0.8}, {5, 4, 0.02, 0.45}, {7, 4, 0, 0.4}, // all that one Santa gets in a day
	} {
		wave, killed := gauntlet(k.night, k.sets, nil)
		t.Logf("night %d, %d sets: %.0f%% of %d", k.night, k.sets, killed*100, wave)
		if killed < k.least || killed > k.most {
			t.Errorf("should be %.0f-%.0f%%", k.least*100, k.most*100)
		}
	}
}

func TestOneSetOfSpikesKillsNobody(t *testing.T) {
	for typ := range len(ZombHP) {
		w := arena(1)
		w.night()
		z := w.SpawnZombie(C(30, 15), typ)
		for i := range 3 { // and the same monster does not survive them for ever
			w.Map[z.Cell], w.HP[z.Cell] = Spike, w.Fresh(Spike)
			w.impale(z)
			if i == 0 && z.Dead {
				t.Errorf("type %d dies at once", typ)
			}
		}
		if (typ == Krampus || typ == Elf || typ == Snowman) && !z.Dead {
			t.Errorf("type %d walks over three sets", typ)
		}
	}
	for n, want := range map[int]int{1: 4, 2: 6, 4: 10} {
		if got := arena(n).stock(StageSpikes); got != want {
			t.Errorf("%d sets for %d", got, n)
		}
	}
}

// Every body on the spikes halves what they do to the next one, until they are of no use.
func TestBodiesBluntTheSpikes(t *testing.T) {
	w := arena(1)
	w.night()
	c := C(30, 15)
	w.Map[c], w.HP[c] = Spike, w.Fresh(Spike)
	for i, want := range []int{3, 2, 1} {
		if got := w.bite(c); got != want {
			t.Fatalf("%d bodies: bite %d, not %d", i, got, want)
		}
		z := w.SpawnZombie(c, []int{Krampus, Troll, Elf}[i])
		w.impale(z)
		if z.Dead || w.Bodies[c]&3 != uint8(i) {
			t.Fatal("dead at once")
		}
		z.HP = 1
		w.impale(z)
		if !z.Dead || w.Bodies[c]&3 != uint8(i+1) {
			t.Fatalf("%d bodies, not %d", w.Bodies[c]&3, i+1)
		}
	}
	hp := w.HP[c]
	if w.sharp(c) || w.Map[c] != Spike {
		t.Fatal("still sharp under three bodies, or gone")
	}
	p := w.Players[0]
	w.startDay()
	if w.Bodies[c]&3 != 3 {
		t.Fatal("somebody has taken them away")
	}
	w.Map[C(29, 15)], w.Sleigh.X = Snow, -1000
	p.X, p.Y = XY(C(29, 15))
	p.Aim, w.Zombies = 0, nil
	w.Occ[c] = nil
	if p.Target() != c || w.Offer(p) == DoTake {
		t.Fatal("the bodies come along")
	}
	for i, want := range []int{1, 2, 3} { // without a shovel in hand, one blow each
		if w.Digs(p) != DoHack {
			t.Fatal("cannot be hacked")
		}
		w.spade(p, true)
		if got := w.bite(c); got != want || w.Bodies[c]&3 != uint8(2-i) {
			t.Fatalf("bite %d, not %d", got, want)
		}
	}
	if w.Bodies[c] != 0 || w.HP[c] != hp || w.Map[c] != Spike || w.Digs(p) != DoNothing {
		t.Fatal("not as they were")
	}
	w.Bodies[c] = 1 | Elf<<2
	w.night()
	w.swing(p, true)
	if w.Bodies[c] != 0 {
		t.Fatal("not by night")
	}
	w.Map[c], w.Bodies[c] = Pit, 2 // worn out
	w.Phase, w.Stage, p.Carry, p.CarryN = Day, StageSpikes, int(KSpike)+1, 1
	w.place(p, c)
	if w.bite(c) != 3 {
		t.Fatal("new spikes are blunt")
	}
	w.Occ[c] = nil
	z := w.SpawnZombie(c, Krampus)
	z.HP, w.cause = 1, ByRifle
	w.hurtZombie(z, 5, 0, false)
	if w.Bodies[c] != 0 {
		t.Fatal("that one was shot")
	}
}

// Spikes hold a monster longer than an empty pit, and it limps from then on.
func TestSpikesSlowAndCripple(t *testing.T) {
	cross := func(tile uint8) (in, after int) {
		w := pocket(Snow, 0)
		c := w.Spawners[0] + 4
		w.Map[c], w.HP[c] = tile, w.Fresh(tile)
		w.dirty = true
		z := w.SpawnZombie(w.Spawners[0], Troll)
		for i := range 20 * TPS {
			w.ToSpawn, w.spawnT, w.TreeHP = 1, 1<<30, w.TreeMax
			w.Update(nil)
			if z.Cell == c {
				in++
			} else if in > 0 {
				after++
			}
			if z.Cell == c+4 {
				return
			}
			if i == 20*TPS-1 {
				t.Fatal("did not get through")
			}
		}
		return
	}
	in, after := cross(Pit)
	in2, after2 := cross(Spike)
	t.Logf("pit %d ticks, then %d; spikes %d, then %d", in, after, in2, after2)
	if in2 < in*13/10 || after2 < after*5/4 {
		t.Error("not slow enough")
	}
	w := arena(1)
	z := w.SpawnZombie(C(30, 15), Troll)
	z.Limp = 9
	w.stepZombie(z)
	if full := int(float64(zStep[Troll])/w.Rules.Pace + 0.5); z.tt > 2*full+1 {
		t.Errorf("slower than half: %d of %d", z.tt, full)
	}
}
