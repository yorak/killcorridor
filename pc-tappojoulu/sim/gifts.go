package sim

// The horde cannot resist a Christmas tree with lights on: monsters passing by gather round it, the
// first one there starts to fiddle with the bulbs, and a while later it all blows up. Whoever waits
// before shooting it gets the whole party. Under the old rules it was a parcel on the ground.

// gift is a lit spruce, or parcel, in the hands of the horde.
type gift struct{ c, t int }

func (w *World) unwrap(c int) {
	for _, g := range w.Gifts {
		if g.c == c {
			return
		}
	}
	w.Gifts = append(w.Gifts, gift{c, int(w.Rules.Unwrap * TPS)})
	x, y := XY(c)
	w.ev(EvUnwrap, x, y, -1, 0)
}

func (w *World) updateGifts() {
	w.lit = w.lit[:0]
	for c, t := range w.Map {
		if t == Parcel {
			w.lit = append(w.lit, c)
		}
	}
	keep := w.Gifts[:0]
	var open []int
	for _, g := range w.Gifts {
		if w.Map[g.c] != Parcel { // shot, burned or taken back
			continue
		}
		if g.t--; g.t > 0 {
			keep = append(keep, g)
		} else {
			open = append(open, g.c)
		}
	}
	w.Gifts = keep
	for _, c := range open {
		w.destroy(c, -1)
	}
}

// Unwrapping tells how far along the parcel at c is, 0..1, or -1 if nobody touches it.
func (w *World) Unwrapping(c int) float64 {
	for _, g := range w.Gifts {
		if g.c == c {
			return 1 - float64(g.t)/(w.Rules.Unwrap*TPS)
		}
	}
	return -1
}

// bored is after how many steps a monster gives up on lights that it cannot get to, for a wall or a rock. Without it
// some would walk to and fro behind one for ever, and the night would not end.
const bored = 40

func apart(a, b int) int { return abs(a%W-b%W) + abs(a/W-b/W) }

// party gives z its next cell on the way to a parcel being unwrapped, z's own cell if it is as close
// as it gets, or -1 if there is no party in reach.
func (w *World) party(z *Zombie) int {
	at, d := -1, int(w.Rules.Lure)+1
	for _, g := range w.Gifts {
		if n := apart(g.c, z.Cell); n < d {
			at, d = g.c, n
		}
	}
	fresh := false // nobody has touched it yet
	if at < 0 && w.Rules.Spruces > 0 && z.lured < bored {
		d = int(w.Rules.Glow) + 1
		for _, c := range w.lit {
			if n := apart(c, z.Cell); n < d {
				at, d, fresh = c, n, true
			}
		}
	}
	if at < 0 {
		return -1
	}
	if fresh && d == 1 {
		w.unwrap(at)
		return z.Cell
	}
	k := w.rng.IntN(4)
	for i := range nb4 {
		c := z.Cell + nb4[(i+k)&3]
		if w.Map[c] < Solid && w.Map[c] != Water && w.Occ[c] == nil && w.pbox[c] == 0 && apart(at, c) < d {
			if fresh {
				z.lured++
			}
			return c
		}
	}
	if d <= 4 {
		if fresh { // cannot reach it, throws something
			w.unwrap(at)
		}
		return z.Cell
	}
	return -1
}
