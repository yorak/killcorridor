package sim

import "testing"

// rings closes rows of palisades round the tree, a cell apart, and returns the open cells between them.
func rings(w *World, rows int) (between []int) {
	for c := range w.Map {
		r := ring(c)
		if r < 5 || r >= 4+2*rows {
			continue
		}
		if r%2 == 0 && w.litterable(c) {
			between = append(between, c)
		} else if r%2 == 1 && w.CanPlace(KWood, c) {
			w.Map[c], w.HP[c] = Wood, MaxHP[Wood]
		}
	}
	w.dirty = true
	return
}

// Whoever is caught between rows of palisades, rocks and lit spruces gets out without any help.
func TestNobodyIsStuckBetweenWalls(t *testing.T) {
	for seed := range uint64(24) {
		for _, rows := range []int{2, 4} {
			w := New(seed)
			p := w.AddPlayer()
			w.put(p, 30, 18)
			in := rings(w, rows)
			run(w, 10)
			w.night()
			n := 12
			for w.Tick < 5*60*TPS && (n > 0 || len(w.Zombies) > 0) {
				if n > 0 && w.Tick%25 == 0 {
					c := w.Spawners[0]
					if n%3 > 0 && len(in) > 0 {
						c = in[w.rng.IntN(len(in))]
					}
					if w.SpawnZombie(c, n%4) != nil {
						n--
					}
				}
				w.ToSpawn, w.TreeHP, p.HP = 1, w.TreeMax, 100
				w.Update(nil)
				for _, z := range w.Zombies {
					if x, y := XY(z.Cell); ring(z.Cell) <= 1 || abs(int(x-p.X))+abs(int(y-p.Y)) < 20 { // there
						z.Dead, w.Occ[z.Cell] = true, nil
					}
				}
			}
			for _, z := range w.Zombies {
				t.Errorf("seed %d, %d rows: type %d is still at %d,%d", seed, rows, z.Type, z.Cell%W, z.Cell/W)
			}
		}
	}
}

// And a pistol reaches them there, also through several rows.
func TestShootingBetweenWalls(t *testing.T) {
	for rows := 1; rows <= 3; rows++ {
		w := arena(1)
		w.night()
		p := w.Players[0]
		p.Slots[Guns][0] = holding(WPistol, -1)
		for i := range rows + 1 { // the last one is behind it
			for y := 1; y < H-1; y++ {
				w.Map[C(22+2*i, y)], w.HP[C(22+2*i, y)] = Wood, MaxHP[Wood]
			}
		}
		w.dirty = true
		z := zomb(t, w, 21+2*rows, 15, Troll)
		s := 0
		for ; !z.Dead && s < 20*TPS; s++ {
			run(w, 1, Input{Fire: true, AX: 1})
		}
		if t.Logf("%d rows: dead in %.1f s", rows, float64(s)/TPS); !z.Dead {
			t.Errorf("out of reach behind %d rows", rows)
		}
	}
}
