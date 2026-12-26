package sim

// The horde cannot resist a present: the first one to reach a placed parcel starts to unwrap it, and
// everybody nearby gathers round to see. Whoever waits before shooting it gets the whole party.

// gift is a parcel being unwrapped.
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
	if at < 0 {
		return -1
	}
	k := w.rng.IntN(4)
	for i := range nb4 {
		c := z.Cell + nb4[(i+k)&3]
		if w.Map[c] < Solid && w.Map[c] != Water && w.Occ[c] == nil && w.pbox[c] == 0 && apart(at, c) < d {
			return c
		}
	}
	if d <= 4 {
		return z.Cell
	}
	return -1
}
