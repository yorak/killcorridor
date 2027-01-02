package sim

import (
	"math"
	"slices"
)

// A stampede: wild reindeer come over the mountains at the top in a wide column and leave at the bottom. They
// do not stop for anybody. What stands in their way they run round, each as sharply as its weight allows.

// Deer is one of them.
type Deer struct {
	X, Y   float64 // the hooves
	VX, VY float64
	Lean   float64 // how hard it is turning, -1 left to 1 right
	Air    float64 // how high it is in a leap, 0..1
	Step   float64 // how far it has run, in gallops
	lane   float64 // its place across the column
}

// Herd is the stampede of the hour.
type Herd struct {
	Deer []Deer
	Mid  float64 // the middle of the column
	Warn int     // ticks until they come, while the ground shakes
	due  int     // ticks until the next one is announced
	left int     // stampedes to come tonight
	way  *Field  // how far it is out of here
}

const (
	HerdHalf  = 44.0 // half the width of the column, in pixels
	HerdWarn  = 3 * TPS
	herdSpeed = 2.3  // pixels a tick, over twice as fast as a Santa
	herdTurn  = 0.24 // what its weight lets one change of that in a tick
	herdAhead = 22.0 // how far ahead it looks
	herdRoom  = 17.0 // how close they like to run
	hoofReach = 6.5
)

// planHerd decides how many stampedes the night has: none in the first, and two from the sixth on.
func (w *World) planHerd() {
	w.Herd.left, w.Herd.due = 0, 0
	if w.NightNo >= 2 && w.Rules.Hooves > 0 {
		w.Herd.left = 1 + min(1, w.NightNo/6)
		w.Herd.due = (6 + w.rng.IntN(9)) * TPS
	}
}

func (w *World) updateHerd() {
	h := &w.Herd
	if w.Phase == Night && h.left > 0 && h.Warn == 0 && len(h.Deer) == 0 {
		if h.due--; h.due <= 0 {
			h.left--
			h.due = (12 + w.rng.IntN(10)) * TPS
			w.rouse()
		}
	}
	if h.Warn > 0 {
		if w.Phase != Night { // too late
			h.Warn = 0
			return
		}
		if h.Warn--; h.Warn == 0 {
			w.stampede()
		}
	}
	if len(h.Deer) == 0 {
		return
	}
	if w.Tick%20 == 0 { // something may have been broken or built
		h.way = w.herdWay()
	}
	for i := range h.Deer {
		w.stepDeer(i)
	}
	h.Deer = slices.DeleteFunc(h.Deer, func(d Deer) bool { return d.Y > H*Cell+24 })
}

// rouse announces a herd not far from one of the living.
func (w *World) rouse() {
	x := float64(W * Cell / 2)
	for _, i := range w.rng.Perm(len(w.Players)) {
		if p := w.Players[i]; !p.Dead {
			x = p.X
		}
	}
	w.Herd.Mid = clampf(x+(w.rng.Float64()-0.5)*120, HerdHalf+2*Cell, W*Cell-HerdHalf-2*Cell)
	w.Herd.Warn = HerdWarn
	w.say("THE GROUND SHAKES... REINDEER!", HerdWarn)
	w.ev(EvHerd, w.Herd.Mid, 12, -1, 0)
}

// stampede lets them in: ranks of five, none of them straight.
func (w *World) stampede() {
	h := &w.Herd
	h.way = w.herdWay()
	for i := range 20 + 2*len(w.Players) {
		l := (float64(i%5)/2 - 1) * (HerdHalf - 6)
		if i/5%2 > 0 {
			l += 7
		}
		l += (w.rng.Float64() - 0.5) * 6
		h.Deer = append(h.Deer, Deer{X: h.Mid + l, Y: -10 - float64(i/5)*17 - w.rng.Float64()*9, VY: herdSpeed, Step: w.rng.Float64(), lane: l})
	}
	w.ev(EvHerd, h.Mid, 12, -1, 1)
}

// herdWay is how far it is from every cell to the bottom for the herd, in tenths of a cell. It keeps clear of whatever
// stands or gapes, and returns to its column after that. Only if there is no way round does it leap.
func (w *World) herdWay() *Field {
	var f Field
	var cost [NC]int32
	for c := range cost {
		x, y := c%W, c/W
		cx, _ := XY(c)
		k := int32(0)
		if t := w.Map[c]; t == Border && mountain(y) {
			k = 12
		} else if t >= Solid {
			k = 900
		} else {
			if t == Pit || t == Spike || t == Water || t == Spawn {
				k = 60
			}
			near := 4
			for dy := -3; dy <= 3; dy++ {
				for dx := -3; dx <= 3; dx++ {
					if x+dx > 0 && x+dx < W-1 && y+dy > 0 && y+dy < H-1 && w.Map[c+dy*W+dx] >= Solid && w.Map[c+dy*W+dx] != Border {
						near = min(near, max(abs(dx), abs(dy)))
					}
				}
			}
			k += [5]int32{0, 20, 9, 3, 0}[near] // they swing wide
		}
		if x == 0 || x == W-1 {
			k = 900
		}
		cost[c] = k + int32(max(0, math.Abs(cx-w.Herd.Mid)-HerdHalf)/8*2)
		f[c] = inf
	}
	var todo []int
	queued := [NC]bool{}
	for x := 1; x < W-1; x++ {
		f[C(x, H-1)] = 0
		todo = append(todo, C(x, H-1))
	}
	for len(todo) > 0 {
		c := todo[0]
		todo, queued[c] = todo[1:], false
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				x, y := c%W+dx, c/W+dy
				if x < 0 || y < 0 || x >= W || y >= H || dx == 0 && dy == 0 {
					continue
				}
				d := f[c] + cost[c] + 10
				if dx != 0 && dy != 0 {
					d += 4
				}
				if n := C(x, y); d < f[n] {
					f[n] = d
					if !queued[n] {
						todo, queued[n] = append(todo, n), true
					}
				}
			}
		}
	}
	return &f
}

// lead is which way the herd goes at (x, y): the slope of the way out, smooth from cell to cell.
func (h *Herd) lead(x, y float64) (float64, float64) {
	if y < Cell || y > (H-1)*Cell {
		return 0, 1
	}
	gx, gy := math.Floor(x/Cell-0.5), math.Floor(y/Cell-0.5)
	u, v := x/Cell-0.5-gx, y/Cell-0.5-gy
	sx, sy := 0.0, 0.0
	for j := range 2 {
		for i := range 2 {
			cx, cy := clamp(int(gx)+i, 1, W-2), clamp(int(gy)+j, 0, H-2)
			c, best, bx, by := C(cx, cy), inf, 0, 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if cy+dy < 0 || dx == 0 && dy == 0 {
						continue
					}
					d := h.way[c+dy*W+dx]
					if d < best || d == best && dx != 0 { // rather sooner than later
						best, bx, by = d, dx, dy
					}
				}
			}
			k := (float64(i)*u + float64(1-i)*(1-u)) * (float64(j)*v + float64(1-j)*(1-v))
			l := math.Hypot(float64(bx), float64(by))
			sx += float64(bx) / l * k
			sy += float64(by) / l * k
		}
	}
	return sx, sy
}

// mountain tells whether the edge of the world is theirs to come and go by in row y.
func mountain(y int) bool { return y < 4 || y > H-5 }

// bars tells whether a deer cannot run at (x, y).
func (w *World) bars(x, y float64) bool {
	c := At(x, y)
	return w.Map[c] >= Solid && !(w.Map[c] == Border && mountain(c/W))
}

func (w *World) stepDeer(i int) {
	h := &w.Herd
	d := &h.Deer[i]
	// where to: along the way, as far ahead as it looks, a little to its own place in the column, and not into the others
	l := math.Hypot(d.VX, d.VY) + 1e-9
	ux, uy := d.VX/l, d.VY/l
	ax, ay := h.lead(d.X, d.Y)
	bx, by := h.lead(d.X+ux*herdAhead, d.Y+uy*herdAhead)
	tx, ty := ax*0.5+bx, ay*0.5+by
	clear := true
	for a := 1.0; a <= 9; a++ {
		clear = clear && !w.bars(d.X, d.Y+a*Cell)
	}
	if clear {
		tx += clampf((h.Mid+d.lane-d.X)/40, -0.7, 0.7)
	}
	for j := range h.Deer {
		if o := &h.Deer[j]; j != i {
			dx, dy := d.X-o.X, d.Y-o.Y
			if q := math.Hypot(dx, dy); q < herdRoom && q > 0 {
				k := (1 - q/herdRoom) * 1.8 / q
				tx += dx * k
				ty += dy * k
			}
		}
	}
	for _, s := range [2]float64{-1, 1} { // feelers to both sides
		if w.bars(d.X+ux*12-uy*s*7, d.Y+uy*12+ux*s*7) {
			tx += uy * s * 0.9
			ty -= ux * s * 0.9
		}
	}
	// its weight: it can only bend its course so much at a time, and loses some speed over it
	l = math.Hypot(tx, ty) + 1e-9
	sx, sy := tx/l*herdSpeed-d.VX, ty/l*herdSpeed-d.VY
	if s := math.Hypot(sx, sy); s > herdTurn {
		sx, sy = sx/s*herdTurn, sy/s*herdTurn
	}
	d.Lean += ((ux*sy-uy*sx)/herdTurn - d.Lean) * 0.18
	d.VX += sx
	d.VY += sy
	l = math.Hypot(d.VX, d.VY) + 1e-9
	if v := clampf(l, herdSpeed*0.82, herdSpeed); v != l {
		d.VX, d.VY = d.VX/l*v, d.VY/l*v
	}
	// over it if it is in there already or there is no way round, else along it
	nx, ny := clampf(d.X+d.VX, Cell+3, (W-1)*Cell-3), d.Y+d.VY
	leap := w.bars(d.X, d.Y)
	if !leap && w.bars(nx, ny) {
		switch {
		case h.way[At(d.X, d.Y)] > h.way[At(nx, ny)]+900 || w.bars(nx, d.Y) && w.bars(d.X, ny):
			leap = true
		case !w.bars(d.X, ny):
			nx = d.X
			d.VX *= 0.5
		default:
			ny = d.Y
			d.VY *= 0.5
			d.VX = math.Copysign(herdSpeed, d.VX)
		}
	}
	t := w.Map[At(nx, ny)]
	if leap || t == Pit || t == Spike || t == Water || t >= Solid {
		d.Air = min(1, d.Air+0.12)
	} else {
		d.Air = max(0, d.Air-0.09)
	}
	d.X, d.Y = nx, ny
	d.Step += math.Hypot(d.VX, d.VY) / 30
	w.runOver(d)
}

// runOver is what happens under the hooves.
func (w *World) runOver(d *Deer) {
	if d.Air > 0.5 {
		return
	}
	for _, p := range w.Players {
		if p.Dead || p.hoofed > 0 || p.DashT > 0 || p.Up || math.Hypot(p.X-d.X, p.Y-d.Y) > hoofReach {
			continue
		}
		p.hoofed = 30
		side := math.Copysign(0.9, (p.X-d.X)*d.VY-(p.Y-d.Y)*d.VX) // thrown aside as well, out of the way of the next one
		p.push(d.VX*1.1+d.VY*side/herdSpeed*1.3, d.VY*1.1-d.VX*side/herdSpeed*1.3)
		p.pushedBy = -1
		w.aimAt(d.VX, d.VY)
		w.ev(EvHoof, p.X, p.Y, p.Idx, 0)
		w.killMsg = Names[p.Idx] + " GOT RUN OVER BY A REINDEER!"
		w.hurtPlayer(p, int(w.Rules.Hooves), -1, -1)
		w.killMsg = ""
	}
	c := At(d.X, d.Y)
	for _, o := range near21[:9] {
		n := c + o
		if n < 0 || n >= NC {
			continue
		}
		z := w.Occ[n]
		if z == nil || z.Dead || w.Tick < z.hoofed || math.Hypot(z.X-d.X, z.Y-d.Y) > hoofReach {
			continue
		}
		z.hoofed = w.Tick + 30
		w.aimAt(d.VX, d.VY)
		w.ev(EvHoof, z.X, z.Y, -1, 1)
		w.cause = ByHerd
		w.hurtZombie(z, int(w.Rules.Trample), -1, false)
		w.shove(z, d.VX, d.VY, 2)
	}
}

// underHoof is how much a bot fears for a place: 0..2.
func (w *World) underHoof(x, y float64) (f float64) {
	h := &w.Herd
	if h.Warn > 0 {
		if d := math.Abs(x - h.Mid); d < HerdHalf+14 {
			f = 1.2 - 0.5*d/(HerdHalf+14)
		}
	}
	for i := range h.Deer {
		d := &h.Deer[i]
		if dy := y - d.Y; dy > -6 && dy < 110 {
			if dx := math.Abs(x - d.X - d.VX*dy/herdSpeed*0.5); dx < 12 {
				f = max(f, 2-dy/100)
			}
		}
	}
	return
}
