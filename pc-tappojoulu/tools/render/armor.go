package main

import (
	"math"
	"slices"
)

// What the Santas wear. Helmets and plates are sprites of their own, cut out where the Santa in them is in front, so
// that they go over any frame of the walk. The exosuit replaces the whole Santa.

// worn is m as a piece of armor.
func worn(m *mat) *mat {
	c := *m
	c.gear = true
	return &c
}

var (
	plateM = worn(&mat{tex: func(p v3) v3 { // hammered, with a scratch or two
		c := mix(v(0.5, 0.53, 0.58), v(0.84, 0.87, 0.92), fbm(p.mul(0.8)))
		return mix(c, v(0.3, 0.31, 0.35), 0.6*smooth(0.72, 0.8, noise(v(p.x*0.7, p.y*3, p.z*3))))
	}})
	goldM  = worn(brass)
	slitM  = worn(&mat{col: v(0.02, 0.02, 0.03)})
	hornM  = worn(horn)
	armorR = &mat{suit: true, tex: func(p v3) v3 { // painted in the colour of the cloth, chipped
		return mix(v(0.95, 0.95, 0.95).mul(0.86+0.2*noise(p.mul(0.7))), v(0.4, 0.4, 0.42), 0.7*smooth(0.84, 0.88, noise(p.mul(1.4))))
	}}
	brick = &mat{tex: func(p v3) v3 {
		row := math.Floor(p.z / 0.9)
		a := math.Atan2(p.y, p.x)*1.6 + row*0.5
		if p.z-row*0.9 < 0.16 || a-math.Floor(a) < 0.13 {
			return v(0.75, 0.72, 0.68)
		}
		return v(0.56, 0.2, 0.13).mul(0.8 + 0.4*hash(int(math.Floor(a)), int(row), 3))
	}}
	visor = &mat{col: v(0.5, 0.95, 1), glow: v(0.2, 0.85, 1)}
	core  = &mat{col: v(1, 0.8, 0.35), glow: v(1, 0.6, 0.15)}
)

func gearOnly(kind, gear int, carry bool) *model {
	m := geared(kind, gear, 0, false, carry)
	m.only = true
	m.top += 5
	return m
}

// loose is a piece of armor with nobody in it.
func loose(gear int) *model {
	m := geared(0, gear, 0, false, false)
	m.ps = slices.DeleteFunc(m.ps, func(p prim) bool { return !p.m.gear })
	return m
}

// headgear is a cap, 1, or a helm, each with the crest of Santa number kind; h are coordinates from the middle of the
// head, which is r times the usual.
func headgear(m *model, kind, gear int, h func(x, y, z float64) v3, r float64, hood bool) {
	w := 1.0
	if hood {
		w = 1.17
	}
	paint := wornLivery[kind]
	top := 5.3
	if gear == 1 {
		dome := ell(h(0.4, 0, 1.9), v(3.05*w, 3.0*w, 3.3).mul(r))
		low := h(0, 0, 1.5).z
		m.add(plateM, 0, func(p v3) float64 { return math.Max(dome(p), low-p.z) })
		m.add(paint, 0, ring(h(0.4, 0, 1.6), 2.95*r*w, 1, 0.55*r))
		m.add(plateM, 0, limb(h(2.9*w, 0, 1.5), h(4.2*w, 0, 1.1), 1.2*r, 0.5*r)) // the peak
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			m.add(goldM, 0, ball(h(0.4+2.95*w*math.Cos(a), 2.9*w*math.Sin(a), 2.5), 0.28*r))
		}
	} else {
		c, lo, hi := h(0.7, 0, 0), h(0, 0, -2.1).z, h(0, 0, 2.6).z
		R := 2.95 * r * w
		tall := []float64{4.2, 6.5, 3.4, 3, 9, 4.2}[kind] // how steep the lid is
		m.add(plateM, 0, func(p v3) float64 {             // a bucket
			d := math.Hypot(p.x-c.x, p.y-c.y)
			rad := R
			if p.z > hi {
				rad = R * (1 - (p.z-hi)/(tall*r))
			}
			if kind == 4 && p.z > hi+1.7*r { // flat on top, like a templar
				return math.Max(d-rad, p.z-hi-1.7*r)
			}
			return math.Max((d-rad)*0.75, lo-p.z)
		})
		m.add(goldM, 0, ring(v(c.x, c.y, hi), R, 1, 0.3*r))
		m.add(paint, 0, ring(v(c.x, c.y, lo+0.2), R, 1, 0.45*r))
		front := c.x + R
		m.add(goldM, 0, box(v(front, 0, h(0, 0, 0).z), v(0.25, 0.3*r, 2.2*r), 0.1))
		for _, s := range []float64{-1, 1} {
			m.add(slitM, 0, box(v(front-0.35, s*1.15*r, h(0, 0, 0.75).z), v(0.5, 0.85*r, 0.34*r), 0.05))
			for i := range 4 {
				m.add(slitM, 0, ball(v(front-0.25, s*(0.9+0.5*float64(i%2))*r, h(0, 0, -0.6-0.5*float64(i/2)).z), 0.2*r))
			}
		}
		top = 2.4 + tall
		if kind == 4 {
			top = 4.2
		}
	}
	spike := func(long, wide float64) {
		m.add(goldM, 0, ball(h(0.4, 0, top-0.1), 0.7*r))
		m.add(plateM, 0, limb(h(0.4, 0, top), h(0.4, 0, top+long), wide*r, 0.07))
	}
	trail := func(pts ...v3) {
		for i := range len(pts) - 1 {
			m.add(plumes[kind], 0.3, limb(pts[i], pts[i+1], (0.7+0.25*float64(i))*r, (0.95+0.1*float64(i))*r))
		}
	}
	switch kind {
	case 0:
		spike(3.7, 0.55)
		if gear == 3 { // plate comes with a plume
			trail(h(0.6, 0, top), h(0, 0, top+1.9), h(-1.8, 0, top+2.2), h(-3.5, 0, top+0.8), h(-4.2, 0, top-1.4))
		}
	case 1:
		spike(5.5+1.5*float64(gear/3), 0.5)
		if gear == 3 { // straight up, as if he were not tall enough
			for i := range 4 {
				m.add(plumes[kind], 0.2, ball(h(0.4, 0, top+1.2+1.3*float64(i)), (1.25-0.22*float64(i))*r))
			}
		}
	case 2: // horns longer than himself
		spike(1.8, 0.5)
		for _, s := range []float64{-1, 1} {
			a, b, c := h(0.4, s*2.4, 2.6), h(0.4, s*(4.2+0.5*float64(gear)), 3.4), h(0.8, s*(4.9+0.6*float64(gear)), 5.6+0.7*float64(gear))
			m.add(hornM, 0, limb(a, b, 0.95*r, 0.75*r))
			m.add(hornM, 0, limb(b, c, 0.75*r, 0.1))
			m.add(goldM, 0, ball(a, 1.05*r))
		}
	case 3: // a pudding with holly on top
		m.add(plumes[kind], 0.3, ell(h(0.4, 0, top-0.6), v(1.9, 1.9, 1).mul(r)))
		spike(2.4, 0.7)
		if gear > 1 {
			for _, s := range []float64{-1, 1} { // and wings
				for i := range 3 {
					f := float64(i)
					m.add(plateM, 0, limb(h(0.4, s*2.9, 1.4+f), h(-1.6-f*0.5, s*(4.1+0.5*f), 2.4+1.5*f), 0.7*r, 0.3*r))
				}
			}
		}
	case 4:
		spike(2.6, 0.5)
		if gear > 1 { // a cross
			m.add(goldM, 0, box(h(0.4, 0, top+2), v(0.3, 1.5, 0.35).mul(r), 0.1))
			m.add(paint, 0, box(h(0.4+2.95*w, 0, 0.75), v(0.35, 2.3, 0.3).mul(r), 0.1))
		}
	case 5: // a brush from front to back
		spike(2.6, 0.5)
		if gear > 1 {
			for i := range 7 {
				a := (float64(i) - 2) * 0.42
				m.add(plumes[kind], 0.2, limb(h(0.4-2.6*math.Sin(a), 0, 1.6+3.4*math.Cos(a)), h(0.4-4.2*math.Sin(a), 0, 1.6+5.4*math.Cos(a)), 0.65*r, 0.85*r))
			}
		}
	}
}

// colours of the six players; view.go knows them too.
var livery = [6]*mat{enamel(v(0.8, 0.1, 0.13)), enamel(v(0.11, 0.6, 0.2)), enamel(v(0.16, 0.36, 0.95)),
	enamel(v(0.95, 0.68, 0.08)), enamel(v(0.6, 0.22, 0.88)), enamel(v(0.07, 0.72, 0.72))}

var wornLivery, plumes = func() (w, p [6]*mat) {
	for i, m := range livery {
		w[i] = worn(m)
		p[i] = worn(&mat{col: m.tex(v3{}), bump: 0.6, freq: 2.2})
	}
	return
}()

// rig is an exosuit cut for one of the builds.
type rig struct {
	scale         float64
	leg           float64 // height of the hips
	belly         v3
	shoulder, pad float64
	head          float64
	hips          v3 // a stern, if any
	chimney       float64
	bore          float64 // of the gun on the shoulder
	barrels       int
}

var rigs = [6]rig{
	{1, 7.4, v(4.5, 5, 4.6), 6, 3.6, 1, v3{}, 6.5, 0.45, 2},
	{0.95, 12.4, v(3.3, 3.5, 5.6), 4.6, 2.8, 0.92, v3{}, 10, 0.5, 1},    // on stilts
	{0.78, 4.6, v(4.4, 4.9, 3.9), 5.7, 3.5, 1.45, v3{}, 4, 0.5, 2},      // wound up with a key
	{1.05, 5.8, v(6.6, 7, 6.1), 7.4, 3.3, 1, v3{}, 5, 1.05, 1},          // a boiler
	{1.08, 7.8, v(4.5, 5.6, 4.8), 7.9, 4.9, 0.95, v3{}, 5.5, 0.45, 3},   // a cathedral
	{1, 7.6, v(3.7, 4.1, 4.2), 5.1, 2.9, 1, v(5, 7, 3.7), 5.5, 0.45, 2}, // a hovercraft
}

// mecha is what Santa number kind wears when the list is all naughty.
func mecha(kind int, ph float64, walking, carry bool) *model {
	r := rigs[kind]
	paint, trim := livery[kind], brass
	mid := r.leg + 0.8*r.belly.z
	collar := mid + 0.84*r.belly.z
	m := &model{top: collar + 16}
	s, c := 0.0, 0.0
	if walking {
		s, c = swing(ph)
	}
	bob := math.Abs(c) * 0.7
	b := func(x, y, z float64) v3 { return v(x, y, z+bob) }
	st := 3.0
	if r.hips != (v3{}) {
		st = 4.2
	}
	for i, sd := range []float64{-1, 1} {
		q, lift := s, math.Max(0, c)
		if i == 1 {
			q, lift = -s, math.Max(0, -c)
		}
		foot := v(q*(1.4+0.24*r.leg), sd*st, 1.2+lift*1.5)
		hip, knee := v(0, sd*st*0.87, r.leg+bob), v(1.2+q*1.6, sd*(st+0.1), 0.66*r.leg+lift*0.6)
		m.add(blued, 0, limb(hip, knee, 1.7, 1.4))
		m.add(armorR, 0, box(mix(hip, knee, 0.5).add(v(0.5, sd*0.3, 0.2)), v(1.7, 1.5, 0.26*r.leg), 0.7))
		m.add(trim, 0, ball(knee.add(v(0.8, 0, 0)), 1.25))
		if kind == 1 { // pistons
			m.add(bright, 0, limb(knee, foot.add(v(-0.6, 0, 0.9)), 0.9, 0.8))
			m.add(paint, 0, limb(mix(knee, foot, 0.5), foot.add(v(-0.3, 0, 0.9)), 1.3, 1.9))
		} else {
			m.add(paint, 0, limb(knee.add(v(-0.2, 0, -0.8)), foot.add(v(-0.3, 0, 0.9)), 1.8, 2.3))
		}
		m.add(bright, 0, box(foot.add(v(0.9, 0, -0.1)), v(2.9, 2.1, 1.1), 0.5))
		m.add(fur, 0.1, ring(knee.add(v(-0.1, 0, -1.3)), 1.95, 1, 0.55))
	}
	m.add(armorR, 0, ell(b(0.4, 0, mid), r.belly))
	belt := mid - 0.55*r.belly.z
	m.add(leather, 0, ring(b(0.3, 0, belt), r.belly.y*0.83, 1.02, 0.8))
	m.add(trim, 0, box(b(0.4+r.belly.x*0.95, 0, belt), v(0.5, 1.3, 1), 0.2))
	front := 0.4 + r.belly.x
	hot := &mat{col: v(1, 0.45, 0.1), glow: v(1, 0.35, 0.05)}
	if kind == 3 { // the door of the furnace
		m.add(blued, 0, box(b(front-0.9, 0, mid+0.6), v(1.3, 3, 2.1), 0.5))
		for i := -2.0; i <= 2; i++ {
			m.add(hot, 0, box(b(front+0.35, i*1.05, mid+0.6), v(0.25, 0.32, 1.5), 0.1))
		}
	} else {
		m.add(bright, 0, box(b(front-1.3, 0, mid+1.5), v(1.3, r.belly.y*0.6, 1.7), 0.7)) // breastplate
		m.add(core, 0, ball(b(front-0.1, 0, mid+1.5), 0.95))
		for _, sd := range []float64{-1, 1} { // holly round the heart
			m.add(greenE, 0, ell(b(front-0.1, sd*1.7, mid+1.8), v(0.4, 0.95, 0.5)))
		}
	}
	if r.hips != (v3{}) { // jets and all
		m.add(armorR, 0, ell(b(-1.8, 0, r.leg+1.2), r.hips))
		m.add(trim, 0, ring(b(-1.8, 0, r.leg+0.4), r.hips.x*0.99, r.hips.y/r.hips.x, 0.5))
		for _, sd := range []float64{-1, 1} {
			at := b(-2-r.hips.x, sd*3, r.leg+1.6)
			m.add(blued, 0, limb(at.add(v(1.5, 0, 0)), at, 1.3, 1.7))
			m.add(hot, 0, ball(at.add(v(-0.9, 0, 0)), 1.15))
		}
	}
	m.add(fur, 0.3, ring(b(0.3, 0, collar), 3.1*(0.5+0.1*r.belly.y), 1.15, 1.05))
	// the chimneys
	back := -r.belly.x + 0.1
	m.add(blued, 0, box(b(back, 0, mid+1), v(1.8, r.belly.y*0.68, 0.7*r.belly.z), 0.6))
	ys := []float64{-2.1, 2.1}
	if kind == 1 {
		ys = []float64{0}
	}
	for _, y := range ys {
		base, top := b(back-0.6, y, 0), collar+bob+r.chimney-2
		m.add(&mat{tex: func(p v3) v3 { return brick.tex(p.sub(base)) }}, 0, func(p v3) float64 {
			return math.Max(math.Hypot(p.x-base.x, p.y-base.y)-1.35, math.Max(mid+1.8+bob-p.z, p.z-top))
		})
		m.add(black, 0, ring(v(base.x, y, top), 1, 1, 0.5))
	}
	if kind == 2 { // the key
		k := b(back-1.6, 0, mid+1)
		m.add(trim, 0, limb(k, k.add(v(-3, 0, 0)), 0.55, 0.55))
		for _, sd := range []float64{-1, 1} {
			hole := k.add(v(-3.6, sd*1.9, 0))
			m.add(trim, 0, func(p v3) float64 {
				q := p.sub(hole)
				return math.Hypot(math.Hypot(q.y, q.z)-1.5, q.x) - 0.55
			})
		}
	}
	// head
	e := r.head
	hd := b(1.5, 0, collar+2.2*e)
	at := func(x, y, z float64) v3 { return hd.add(v(x, y, z).mul(e)) }
	m.add(bright, 0, ell(hd, v(2.5, 2.4, 2.4).mul(e)))
	m.add(visor, 0, ell(at(1.9, 0, 0.55), v(0.95, 1.75, 0.5).mul(e)))
	m.add(beard, 0.5, ell(at(1.9, 0, -2), v(1.7, 2.3, 2.3).mul(e)))
	m.add(beard, 0.3, limb(at(2.5, -1, -0.8), at(2.5, 1, -0.8), 0.6*e, 0.6*e))
	if builds[kind].hood {
		m.add(suit, 0.6, func(p v3) float64 { // open in front
			return math.Max(ell(at(-0.3, 0, 0.6), v(3.1, 3.2, 3.3).mul(e))(p), -ell(at(3, 0, -0.2), v(2.6, 2.1, 2.1).mul(e))(p))
		})
		m.add(suit, 0.6, limb(at(-1.2, 0, 2.6), at(-3.2, 0, 3.2), 1.6*e, 0.6*e))
		for _, y := range []float64{-0.9, 0, 0.9} { // three candles
			m.add(white, 0, limb(at(-0.4, y*1.6, 3.6), at(-0.4, y*1.6, 5.2), 0.42, 0.42))
			m.add(core, 0, ell(at(-0.4, y*1.6, 6), v(0.4, 0.4, 0.75)))
		}
	} else {
		m.add(fur, 0.2, ring(at(-0.1, 0, 1.6), 2.2*e, 1, 0.8*e))
		m.add(suit, 0.4, limb(at(-0.2, 0, 2), at(-1.4, 0.2, 4.4), 2*e, 1.1*e))
		m.add(suit, 0.4, limb(at(-1.4, 0.2, 4.4), at(-3.5, 0.5-s*0.4, 3.7), e, 0.5*e))
		m.add(fur, 0, ball(at(-4, 0.6-s*0.5, 3), 1.05*e))
	}
	sz := mid + 0.56*r.belly.z
	for _, sd := range []float64{-1, 1} {
		sh := b(0.2, sd*r.shoulder, sz)
		hand, elbow := b(math.Max(6.4, front+1.6), sd*2.4, mid-2.2), b(1.8, sd*(r.shoulder+0.6), mid-1.6)
		if carry {
			hand, elbow = b(2, sd*(r.shoulder*0.4+1.8), mechaReach(kind)), b(0.8, sd*(r.shoulder+1.6), sz+3.6)
		}
		m.add(blued, 0, limb(sh, elbow, 1.6, 1.5))
		m.add(armorR, 0, limb(mix(elbow, hand, 0.15), mix(elbow, hand, 0.75), 2, 1.9))
		m.add(trim, 0, ball(elbow, 1.55))
		m.add(bright, 0, box(hand, v(1.9, 1.6, 1.5), 0.6)) // no mittens
		for j := -1.0; j <= 1; j++ {
			m.add(trim, 0, ball(hand.add(v(1.8, j, 0.5)), 0.5))
		}
		pad := ell(sh.add(v(0, sd*0.5, 0.28*r.pad)), v(1.08, 0.92, 0.97).mul(r.pad))
		low := sh.z - 0.6
		m.add(paint, 0, func(p v3) float64 { return math.Max(pad(p), low-p.z) })
		m.add(trim, 0, ring(v(sh.x, sh.y+sd*0.5, low), r.pad, 0.88, 0.45))
		crown := sh.add(v(0.4, sd*0.6, 1.25*r.pad))
		if kind == 4 || kind == 2 { // spikes
			m.add(bright, 0, limb(crown.add(v(0, 0, -0.5)), crown.add(v(0, sd*1.6, 2.4)), 0.8, 0.08))
		} else {
			m.add(trim, 0, ball(crown, 0.85))
		}
	}
	if kind == 1 { // for reception at the North Pole
		p := b(0.2, r.shoulder, sz+1.2*r.pad)
		m.add(bright, 0, limb(p, p.add(v(-1, 0, 8)), 0.28, 0.15))
		m.add(paint, 0, plateUp(p.add(v(-1, 0, 6.6)), 3.2, 1.3))
	}
	if !carry { // on the shoulder
		y, z := -r.shoulder+0.6, sz+1.35*r.pad
		long := 7.6
		if kind == 1 {
			long = 11
		}
		if r.bore > 1 {
			long = 5.6
		}
		m.add(blued, 0, box(b(0.6, y, z), v(2.2, 1.3+0.3*r.bore, 1.2), 0.3))
		for i := range r.barrels {
			yy := y + 1.2*(float64(i)-float64(r.barrels-1)/2)
			m.add(bright, 0, tube(2.4, long, yy, z+bob, r.bore))
			m.add(trim, 0, tube(long-0.4, long+0.3, yy, z+bob, r.bore*1.35))
			if r.bore > 1 {
				m.add(black, 0, tube(long, long+0.4, yy, z+bob, r.bore*0.8))
			}
		}
	}
	return m
}

// mechaReach is how high an exosuit lifts things; draw.go knows too.
func mechaReach(kind int) float64 { r := rigs[kind]; return r.leg + 1.36*r.belly.z + 8.6 }

// plateUp is a pennant that trails behind a pole at p.
func plateUp(p v3, long, high float64) func(v3) float64 {
	f := side(0.14, 0.05, xy{p.x, p.z - high}, xy{p.x - long, p.z}, xy{p.x, p.z + high})
	return func(q v3) float64 { q.y -= p.y; return f(q) }
}

// gearWheel is the outline of a saw blade with n teeth.
func gearWheel(r float64, n int) (pts []xy) {
	for i := range n {
		a := float64(i) * 2 * math.Pi / float64(n)
		b := a + 1.7*math.Pi/float64(n)
		pts = append(pts, xy{r * 0.8 * math.Cos(a), r * 0.8 * math.Sin(a)}, xy{r * math.Cos(b), r * math.Sin(b)})
	}
	return
}

func blade() *model {
	m := &model{top: 8}
	m.add(bright, 0, plate(2, 0.3, 0.05, gearWheel(4.4, 14)...))
	m.add(redE, 0, plate(2, 0.45, 0.1, gearWheel(1.9, 30)...))
	m.add(black, 0, plate(2, 0.6, 0.05, gearWheel(0.6, 12)...))
	return m
}

// globeOn is a snow globe with a hole in the universe.
func globeOn(m *model, c v3, r float64) {
	sky := &mat{glow: v(0.1, 0.06, 0.3), tex: func(p v3) v3 {
		q := p.sub(c)
		a := math.Atan2(q.y, q.x)*2 + q.len()*1.6 + q.z*2.2
		k := 0.5 + 0.5*math.Sin(a)
		col := mix(v(0.06, 0.03, 0.2), v(0.55, 0.45, 1), k*k)
		if noise(p.mul(3.1)) > 0.83 {
			return v(1, 1, 1)
		}
		return col
	}}
	m.add(sky, 0, ball(c, r))
	m.add(brass, 0, ring(c, r, 1, 0.28))
}

var (
	feather = &mat{bump: 0.5, freq: 1.8, col: v(0.94, 0.94, 0.95)}
	beak    = &mat{col: v(0.98, 0.5, 0.08)}
)

// gooseHead goes from the shoulders a to the head b.
func gooseHead(m *model, a, b v3) {
	m.add(feather, 0.5, limb(a, b, 1.1, 0.85))
	m.add(feather, 0.4, ball(b, 1.25))
	m.add(beak, 0, limb(b.add(v(0.9, 0, 0.1)), b.add(v(2.9, 0, 0.4)), 0.65, 0.3))
	m.add(beak, 0, limb(b.add(v(0.9, 0, -0.5)), b.add(v(2.6, 0, -1)), 0.5, 0.25))
	for _, s := range []float64{-1, 1} {
		m.add(black, 0, ball(b.add(v(0.75, s*0.8, 0.45)), 0.3))
		m.add(black, 0, limb(b.add(v(1.2, s*0.5, 0.85)), b.add(v(0.1, s*1, 1.25)), 0.2, 0.2)) // furious
	}
	m.add(redP, 0, ring(mix(a, b, 0.55), 1, 1, 0.4)) // and dressed up
}

func goose(ph float64) *model {
	m := &model{top: 16}
	s, _ := swing(ph)
	m.add(feather, 0.5, ell(v(0, 0, 5), v(3.6, 2, 1.9)))
	m.add(feather, 0.5, limb(v(-3, 0, 5.2), v(-5, 0, 5.8), 1, 0.4))
	gooseHead(m, v(2.4, 0, 5.4), v(6.6, 0, 6.2))
	tip := &mat{bump: 0.5, freq: 1.8, tex: func(p v3) v3 {
		if math.Abs(p.y) > 6 {
			return v(0.35, 0.36, 0.4)
		}
		return v(0.92, 0.92, 0.94)
	}}
	for _, sd := range []float64{-1, 1} {
		el := v(0.2, sd*4.2, 5.8+s*2)
		end := v(-1.4, sd*7.8, 5.8+s*4.2)
		f := func(a, b v3, r0, r1 float64) func(v3) float64 {
			l := limb(a, b, r0, r1)
			return func(p v3) float64 { p.x *= 0.55; return l(p) * 0.8 }
		}
		sq := func(p v3) v3 { p.x *= 0.55; return p }
		m.add(feather, 0.3, f(sq(v(0.4, sd*1.2, 5.8)), sq(el), 0.9, 0.8))
		m.add(tip, 0.2, f(sq(el), sq(end), 0.8, 0.35))
		m.add(beak, 0, limb(v(-1.6, sd*0.8, 3.6), v(-3.6, sd*0.8, 3.2), 0.35, 0.5))
	}
	return m
}

// scrap is a bent piece of armor.
func scrap(i int) *model {
	m := &model{top: 8}
	f := plate(0, 0.22, 0.1, [][]xy{
		{{-2.4, -1.6}, {1.8, -2.2}, {2.6, 0.4}, {0.4, 2.2}, {-2, 1.4}},
		{{-1.8, -1.2}, {2.2, -0.8}, {1.2, 1.6}, {-1.4, 1}},
		{{-3, -0.8}, {2.8, -1}, {3.2, 0.5}, {-2.6, 0.9}},
	}[i]...)
	m.add(bright, 0, func(p v3) float64 { p.z -= 2.4 - 0.18*p.y*p.y; return f(p) * 0.7 })
	m.add(brass, 0, ball(v(-1, 0, 2.7), 0.35))
	return m
}

func plumage(i int) *model {
	m := &model{top: 6}
	m.add(feather, 0, ell(v(0, 0, 1.5), v(2.3+0.4*float64(i), 0.75, 0.25)))
	m.add(beak, 0, limb(v(-3.2, 0, 1.5), v(1, 0, 1.7), 0.12, 0.08))
	return m
}
