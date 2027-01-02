package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"slices"
)

// Clone copies the world. The copy and the original do the same from here on if they get the same
// input, and know nothing of each other.
func (w *World) Clone() *World {
	o := *w
	src := *w.src
	o.src, o.rng = &src, rand.New(&src)
	o.queue = buckets{} // empty between two calls of solve
	o.Drops, o.Players, o.Zombies = clones(w.Drops), clones(w.Players), clones(w.Zombies)
	o.Bundles, o.Grenades, o.Rockets = clones(w.Bundles), clones(w.Grenades), clones(w.Rockets)
	o.Toys, o.Mechas = clones(w.Toys), clones(w.Mechas)
	o.Gifts, o.lit, o.booms = slices.Clone(w.Gifts), slices.Clone(w.lit), slices.Clone(w.booms)
	o.Herd.Deer = slices.Clone(w.Herd.Deer)
	if w.Herd.way != nil {
		way := *w.Herd.way
		o.Herd.way = &way
	}
	o.Sleigh.drops = slices.Clone(w.Sleigh.drops)
	o.Route, o.Events = slices.Clone(w.Route), slices.Clone(w.Events)
	o.Ways = slices.Clone(w.Ways)
	for i := range o.Ways {
		o.Ways[i] = slices.Clone(o.Ways[i])
	}
	twin := make(map[*Zombie]*Zombie, len(w.Zombies))
	for i, z := range w.Zombies {
		twin[z] = o.Zombies[i]
	}
	for c, z := range w.Occ {
		if z == nil {
			continue
		}
		if twin[z] == nil {
			t := *z
			twin[z] = &t
		}
		o.Occ[c] = twin[z]
	}
	return &o
}

func clones[T any](s []*T) []*T {
	if s == nil {
		return nil
	}
	all, o := make([]T, len(s)), make([]*T, len(s))
	for i, p := range s {
		all[i] = *p
		o[i] = &all[i]
	}
	return o
}

// Hash tells whether two worlds that should be the same are.
func (w *World) Hash() uint32 {
	h := fnv.New32a()
	var b []byte
	num := func(v ...int) {
		for _, n := range v {
			b = binary.LittleEndian.AppendUint64(b, uint64(n))
		}
	}
	real := func(v ...float64) {
		for _, f := range v {
			b = binary.LittleEndian.AppendUint64(b, math.Float64bits(f))
		}
	}
	b, _ = w.src.AppendBinary(b)
	num(w.Tick, w.T, int(w.Phase), int(w.Stage), w.Stock, w.NightNo, w.Kills, w.TreeHP, w.ToSpawn)
	b = append(b, w.Map[:]...)
	b = append(b, w.Bodies[:]...)
	num(w.HP[:]...)
	num(w.Sleigh.bays[:]...)
	for _, p := range w.Players {
		real(p.X, p.Y, p.Aim)
		num(p.HP, p.Grenades, p.Fury, p.Carry, p.CarryN, bit(p.Snow), bit(p.Riding), p.Slots[0][1].K, p.Slots[0][1].N, p.Slots[1][1].K, p.Slots[1][1].N)
	}
	for _, z := range w.Zombies {
		real(z.X, z.Y)
		num(z.ID, z.Type, z.HP, z.Cell, z.Limp)
	}
	for _, t := range w.Toys {
		real(t.X, t.Y)
		num(t.Kind, t.Life)
	}
	for _, m := range w.Mechas {
		real(m.X, m.Y, m.Z, m.VX, m.VY, m.Turn, m.Aim, m.Hull, m.way, m.Feet[0].X, m.Feet[0].Y, m.Feet[1].X, m.Feet[1].Y)
		num(m.HP, m.Fuel, m.Pilot, m.Doom)
	}
	num(w.Herd.Warn, w.Herd.due, w.Herd.left)
	for _, d := range w.Herd.Deer {
		real(d.X, d.Y, d.VX, d.VY)
	}
	h.Write(b)
	return h.Sum32()
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

// pow is math.Pow for x >= 0, but gives the same bits on every processor: math.Exp, which
// math.Pow goes through, rounds differently where there is a fused multiply-add.
func pow(x, y float64) float64 { return math.Exp2(y * math.Log2(x)) }
