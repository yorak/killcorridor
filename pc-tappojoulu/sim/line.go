package sim

import (
	"math"
	"slices"
)

// The line: the shortest walls that keep the gates of the horde apart from the tree, from boulder to boulder.
// Gates on different sides may take one each. Every wall has a single hole in it, and those who stand behind it
// all shoot at that.

// hole is a way through a wall, and the direction out of it.
type hole struct{ c, out int }

// chooseLine plans today's walls and holes. What stands from yesterday costs nothing.
func (b *Bot) chooseLine(w *World) {
	b.line = nil
	for near := 9; near >= 5 && len(b.line) == 0; near -= 2 { // room to stand behind it, if there is any
		b.line = b.cut(w, near)
	}
	parts := b.parts(w)
	old := b.holes
	b.holes = nil
	for _, part := range parts {
		if h := b.pierce(w, part, old); h.c > 0 {
			b.holes = append(b.holes, h)
		}
	}
	away := func(c int) int {
		d := NC
		for _, h := range b.holes {
			d = min(d, apart(c, h.c))
		}
		return d
	}
	slices.SortStableFunc(b.line, func(p, q int) int { return away(p) - away(q) })
}

// pierce picks the hole in the wall in front of part: short of the tree, and where they want to go anyway.
func (b *Bot) pierce(w *World, part *[NC]bool, old []hole) (h hole) {
	var cross []int
	for _, way := range w.Ways {
		for i := len(way) - 1; i > 0; i-- {
			if slices.Contains(b.line, way[i]) && part[way[i-1]] {
				cross = append(cross, way[i])
				break
			}
		}
	}
	best := math.Inf(1)
	for _, c := range b.line {
		if !part[c+1] && !part[c-1] && !part[c+W] && !part[c-W] {
			continue
		}
		x, y := XY(c)
		v := math.Hypot(x-W*Cell/2, y-H*Cell/2) / Cell
		for _, o := range cross {
			v += float64(apart(o, c)) / float64(len(cross))
		}
		for _, o := range old {
			if o.c == c {
				v -= 1000
			}
		}
		if v < best {
			best, h.c = v, c
		}
	}
	if h.c == 0 {
		return
	}
	x, y := XY(h.c)
	dx, dy, bv := x-W*Cell/2, y-H*Cell/2, math.Inf(-1)
	for _, o := range nb4 {
		v := 0.0
		switch o {
		case 1, -1:
			v = float64(o) * dx
		default:
			v = float64(o/W) * dy
		}
		for _, n := range [2]int{h.c + o, h.c - o} {
			if w.Map[n] >= Solid || slices.Contains(b.line, n) {
				v -= 1000
			}
		}
		if v > bv {
			bv, h.out = v, o
		}
	}
	return
}

// cut finds the fewest cells to build on so that no gate has a way to the tree, at least near cells from it.
func (b *Bot) cut(w *World, near int) (cs []int) {
	site := func(c int) bool {
		x, y := XY(c)
		if ring(c) < near || w.Map[c] != Snow && w.Map[c] != Rubble && w.Map[c] != Ice {
			return false
		}
		if math.Abs(x-SleighX) < 132 && y > SleighY-9 && y < SleighY+29 { // the sleigh smashes it every morning
			return false
		}
		for _, s := range w.Spawners[:w.NSpawners] {
			if apart(s, c) < 7 {
				return false
			}
		}
		return true
	}
	// Maximum flow in the graph where every cell is an arc from its near side (2c) to its far side (2c+1),
	// one unit wide where a wall can stand.
	through := [NC]int{}
	flow := [NC][4]int{} // into the four neighbours
	var seen [2 * NC]bool
	var prev [2 * NC]int
	search := func() int {
		seen = [2 * NC]bool{}
		var todo []int
		push := func(v, by int) {
			if !seen[v] {
				seen[v], prev[v] = true, by
				todo = append(todo, v)
			}
		}
		for _, c := range YuleCells { // from the tree outwards, for the wall closest to it
			push(2*c, -1)
		}
		for i := 0; i < len(todo); i++ {
			v := todo[i]
			c := v / 2
			if v%2 == 0 {
				if through[c] == 0 || !site(c) {
					push(v+1, v)
				}
			} else if through[c] > 0 {
				push(v-1, v)
			}
			for _, o := range nb4 {
				n := c + o
				if n < 0 || n >= NC {
					continue
				}
				if v%2 == 0 { // take back what came in from there
					if flow[n][slices.Index(nb4[:], -o)] > 0 {
						push(2*n+1, v)
					}
				} else if slices.Contains(w.Spawners[:w.NSpawners], n) {
					return v
				} else if w.Map[n] < Solid {
					push(2*n, v)
				}
			}
		}
		return -1
	}
	const most = 90
	n := 0
	for ; n < most; n++ {
		v := search()
		if v < 0 {
			break
		}
		for ; prev[v] >= 0; v = prev[v] {
			u := prev[v]
			switch p, q := u/2, v/2; {
			case p == q:
				through[p] += 1 - u%2*2
			case u%2 == 1:
				flow[p][slices.Index(nb4[:], q-p)]++
			default:
				flow[q][slices.Index(nb4[:], p-q)]--
			}
		}
	}
	if n == most {
		return nil
	}
	for c := range NC {
		if seen[2*c] && !seen[2*c+1] {
			cs = append(cs, c)
		}
	}
	return
}

// parts are the pieces of the map that the gates are in once the walls stand.
func (b *Bot) parts(w *World) (ps []*[NC]bool) {
next:
	for _, s := range w.Spawners[:w.NSpawners] {
		for _, p := range ps {
			if p[s] {
				continue next
			}
		}
		p := new([NC]bool)
		p[s] = true
		for todo := []int{s}; len(todo) > 0; {
			c := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			for _, o := range nb4 {
				if m := c + o; m >= 0 && m < NC && !p[m] && w.Map[m] < Solid && !slices.Contains(b.line, m) {
					p[m] = true
					todo = append(todo, m)
				}
			}
		}
		ps = append(ps, p)
	}
	return
}

// pits are the cells in the holes and round them, the most urgent first.
func (b *Bot) pits() (cs []int) {
	for i := range 7 {
		for _, h := range b.holes {
			s := sides(h.out)[0]
			c := h.c + [7]int{0, h.out, -h.out, h.out + s, h.out - s, -h.out + s, -h.out - s}[i]
			if i == 0 || !slices.Contains(b.line, c) {
				cs = append(cs, c)
			}
		}
	}
	return
}

// firing is where p stands: on an arc behind a hole, with a clear shot at it.
func (b *Bot) firing(w *World, p *Player) int {
	if len(b.holes) == 0 {
		return 0
	}
	if b.nest > 0 && w.Tick%120 != p.Idx {
		return b.nest
	}
	h := b.holes[p.Idx%len(b.holes)]
	x, y := XY(h.c)
	a := math.Atan2(float64(-(h.out/W)), float64(-(h.out%W))) + [6]float64{0, 0.4, -0.4, 0.8, -0.8, 1.2}[p.Idx/len(b.holes)]
	s, c := math.Sincos(a)
	b.nest = w.openNear(At(x+46*c, y+46*s), func(c int) bool {
		cx, cy := XY(c)
		return w.Map[c] < Solid && w.Map[c] != Water && !trap(w, c) && w.Sees(cx, cy, x, y) && !slices.Contains(b.line, c)
	})
	return b.nest
}

// isHole tells whether c has to stay open.
func (b *Bot) isHole(c int) bool {
	return slices.ContainsFunc(b.holes, func(h hole) bool { return h.c == c })
}

// gappy tells whether there is still a piece of the walls missing that p could bring.
func (b *Bot) gappy(w *World, p *Player) bool {
	b.flood(w, At(p.X, p.Y))
	return b.pick(w, p, KWood) > 0
}
