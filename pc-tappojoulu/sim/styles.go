package sim

import "math"

// Style is what a team builds, and where it fights.
type Style uint8

const (
	Castle   Style = iota // a square with one way in, over the spikes
	Hedgehog              // a small closed ring, and pits in front of it for those who chew
	Ambush                // traps right in front of the gates, and the guns behind them
	Rovers                // no walls: pits all over the field, and always on the move
	Line                  // long walls with a hole each, and all guns on that
	NStyles
)

func (s Style) String() string {
	return [NStyles]string{"castle", "hedgehog", "ambush", "rovers", "line"}[s]
}

const hedge = 3 // the ring of the hedgehog's walls

// trenches are the cells where style s wants pits, the most urgent first.
func (b *Bot) trenches(w *World) (cs []int) {
	switch b.Style {
	case Line:
		return b.pits()
	case Hedgehog:
		for r := hedge + 1; r <= hedge+2; r++ {
			for _, way := range w.Ways {
				if c := crossing(way, r); c > 0 {
					cs = append(cs, c)
					for _, o := range nb4 {
						if ring(c+o) == r {
							cs = append(cs, c+o)
						}
					}
				}
			}
		}
	case Ambush:
		for i := 4; i <= 8; i += 2 {
			for _, way := range w.Ways {
				if i+1 < len(way) {
					cs = append(cs, way[i], way[i+1])
				}
			}
		}
	case Rovers:
		for i := 0; i < 9; i++ {
			for _, way := range w.Ways {
				if j := len(way) - 6 - 3*i; j > 3 {
					cs = append(cs, way[j])
				}
			}
		}
	}
	return
}

// fence is where style s wants walls, the most urgent first.
func (b *Bot) fence(w *World) (cs []int) {
	switch b.Style {
	case Line:
		for _, c := range b.line {
			if !b.isHole(c) {
				cs = append(cs, c)
			}
		}
	case Hedgehog:
		for _, way := range w.Ways {
			if c := crossing(way, hedge); c > 0 {
				cs = append(cs, c)
			}
		}
		for c := range w.Map {
			if x, y := c%W, c/W; ring(c) == hedge && min(max(W/2-1-x, x-W/2), max(H/2-1-y, y-H/2)) < hedge { // corners do not matter
				cs = append(cs, c)
			}
		}
	case Ambush: // on both sides of the pits, so that they have to go over them
		for i := 4; i <= 9; i++ {
			for _, way := range w.Ways {
				if i >= len(way) {
					continue
				}
				d := way[i] - way[i-1]
				for _, s := range sides(d) {
					on := false
					for _, o := range way {
						on = on || o == way[i]+s
					}
					if !on {
						cs = append(cs, way[i]+s)
					}
				}
			}
		}
	}
	return
}

// flood marks what can be reached from c without breaking anything.
func (b *Bot) flood(w *World, c int) {
	b.dry = [NC]bool{}
	b.dry[c] = true
	todo := []int{c}
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for _, o := range nb4 {
			if n := c + o; n >= 0 && n < NC && !b.dry[n] && w.Map[n] < Solid && w.Map[n] != Water {
				b.dry[n] = true
				todo = append(todo, n)
			}
		}
	}
}

// within tells whether somebody can stand next to c.
func (b *Bot) within(c int) bool {
	for _, o := range nb4 {
		if n := c + o; n >= 0 && n < NC && b.dry[n] {
			return true
		}
	}
	return false
}

// lair is where a bot of this style wants to be at night, or 0.
func (b *Bot) lair(w *World, p *Player) int {
	switch b.Style {
	case Line:
		return b.firing(w, p)
	case Hedgehog:
		at := [6][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {-2, -2}, {2, 2}}[p.Idx%6]
		x, y := W/2+at[0], H/2+at[1]
		if at[0] < 0 {
			x--
		}
		if at[1] < 0 {
			y--
		}
		if c := C(x, y); w.Map[c] < Solid && !trap(w, c) {
			return c
		}
	case Ambush:
		if s := p.Idx % max(1, w.NSpawners); w.NSpawners > 0 { // between the gate and the tree, in range
			x, y := XY(w.Spawners[s])
			dx, dy := W*Cell/2-x, H*Cell/2-y
			d := math.Hypot(dx, dy)
			k := math.Min(105, d*0.65) / d
			side := float64(p.Idx/w.NSpawners*2-1) * 10
			return w.openNear(At(x+dx*k-dy/d*side, y+dy*k+dx/d*side), func(c int) bool { return w.Map[c] < Solid && !trap(w, c) && w.Map[c] != Water })
		}
	case Rovers: // the place on a circle round the tree with the most room, and somebody to shoot at
		best, bv := 0, math.Inf(-1)
		for i := range 12 {
			s, c := math.Sincos(float64(i) * math.Pi / 6)
			x, y := W*Cell/2+c*58, H*Cell/2+s*50
			at := At(x, y)
			if w.Map[at] >= Solid || trap(w, at) || w.Map[at] == Water {
				continue
			}
			near := 110.0
			for _, z := range w.Zombies {
				near = min(near, math.Hypot(z.X-x, z.Y-y))
			}
			v := near - 0.35*math.Hypot(x-p.X, y-p.Y)
			for _, q := range w.Players {
				if q != p && !q.Dead && math.Hypot(q.X-x, q.Y-y) < 25 {
					v -= 15
				}
			}
			if v > bv {
				best, bv = at, v
			}
		}
		return best
	}
	return 0
}
