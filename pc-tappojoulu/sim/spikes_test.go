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
