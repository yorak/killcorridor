package main

import "math"

// The Santa mecha, and the sillier things.

// worn is m as a part that is drawn on its own, see model.only.
func worn(m *mat) *mat {
	c := *m
	c.gear = true
	return &c
}

var (
	brick = &mat{tex: func(p v3) v3 {
		row := math.Floor(p.z / 0.9)
		a := math.Atan2(p.y, p.x)*1.6 + row*0.5
		if p.z-row*0.9 < 0.16 || a-math.Floor(a) < 0.13 {
			return v(0.75, 0.72, 0.68)
		}
		return v(0.56, 0.2, 0.13).mul(0.8 + 0.4*hash(int(math.Floor(a)), int(row), 3))
	}}
	embers = &mat{col: v(1, 0.45, 0.1), glow: v(1, 0.35, 0.05)}
	starM  = &mat{col: v(1, 0.85, 0.4), glow: v(0.9, 0.65, 0.2)}
)

const (
	mLeg  = 10.0 // height of the hips
	mPad  = 4.7
	mFoot = 4.4 // from the middle to a foot
	mSide = 7.4 // half the width between the shoulders
)

// mechaHips is what the legs hang from. The rest of it turns on top of them like a turret.
func mechaHips() *model {
	m := &model{top: mLeg + 4}
	m.add(blued, 0, tubeUp(0, 0, mLeg-1.5, mLeg+1.6, 3.6))
	m.add(brass, 0, ring(v(0, 0, mLeg+0.9), 3.7, 1, 0.5))
	m.add(blued, 0, limb(v(0, -3.2, mLeg), v(0, 3.2, mLeg), 1.7, 1.7))
	return m
}

// mechaLeg is the left (-1) or right leg, its foot q ahead of the hip and h above the ground.
func mechaLeg(sd, q, h float64) *model {
	m := &model{top: mLeg + 4}
	hip, foot := v(0, sd*3.2, mLeg), v(q, sd*mFoot, 1.3+h)
	ankle := foot.add(v(-0.8, 0, 1.4))
	// the knee bends forward as far as it has to
	const bone = 5.7
	dx, dz := ankle.x-hip.x, ankle.z-hip.z
	d := math.Hypot(dx, dz)
	out := math.Sqrt(math.Max(0.8, bone*bone-d*d/4))
	knee := v(hip.x+dx/2-dz/d*out, sd*(mFoot-0.2), hip.z+dz/2+dx/d*out)
	m.add(blued, 0, limb(hip, knee, 1.9, 1.5))
	m.add(redE, 0, box(mix(hip, knee, 0.55).add(v(0.4, sd*0.4, 0.3)), v(1.9, 1.6, 2), 0.7))
	m.add(brass, 0, ball(knee.add(v(0.5, 0, 0)), 1.5))
	m.add(bright, 0, limb(mix(hip, knee, 0.7).add(v(-1.5, 0, -0.6)), ankle.add(v(-1.3, 0, 0.6)), 0.6, 0.6)) // a piston
	m.add(redE, 0, limb(mix(knee, ankle, 0.2), ankle.add(v(0, 0, 0.4)), 1.6, 2.3))
	m.add(fur, 0.1, ring(ankle.add(v(0, 0, 0.5)), 2.2, 1, 0.6))
	tip := 0.0
	if h > 0 { // the toes hang down
		tip = -0.7
	}
	m.add(black, 0, box(foot.add(v(0.7, 0, -0.1)), v(3.6, 2.6, 1.2), 0.5)) // dark, to stand out on the snow
	m.add(brass, 0, box(foot.add(v(3.2, 0, 0.1)), v(0.5, 2.7, 1.2), 0.3))
	for _, t := range []float64{-1.6, 0, 1.6} { // claws
		m.add(bright, 0, box(foot.add(v(4.5, t, -0.4+tip)), v(1, 0.6, 0.8), 0.3))
	}
	return m
}

// tubeUp stands upright at x, y.
func tubeUp(x, y, z0, z1, r float64) func(v3) float64 {
	return func(p v3) float64 {
		return math.Max(math.Hypot(p.x-x, p.y-y)-r, math.Max(z0-p.z, p.z-z1))
	}
}

// mecha is the exosuit from the hips up: a boiler with chimneys, a wind-up key and a flag, a minigun for a right arm, a
// chainsaw for a left one, and a rack of fireworks. Somebody has hung Christmas lights on it. The seat is empty unless
// there is a pilot, 0-5.
func mecha(pilot int) *model {
	belly := v(5.2, 5.8, 5)
	mid := mLeg + 0.85*belly.z
	collar := mid + 0.84*belly.z
	m := &model{top: collar + 17}
	b := func(x, y, z float64) v3 { return v(x, y, z) }
	m.add(redE, 0, ell(b(0.4, 0, mid), belly))
	belt := mid - 0.58*belly.z
	m.add(leather, 0, ring(b(0.3, 0, belt), belly.y*0.83, 1.02, 0.85))
	m.add(brass, 0, box(b(0.4+belly.x*0.92, 0, belt), v(0.6, 1.4, 1), 0.2))
	front := 0.4 + belly.x
	m.add(blued, 0, box(b(front-0.9, 0, mid+0.9), v(1.3, 3, 2.1), 0.5)) // the door of the furnace
	for i := -2.0; i <= 2; i++ {
		m.add(embers, 0, box(b(front+0.35, i*1.05, mid+0.9), v(0.25, 0.32, 1.5), 0.1))
	}
	m.add(fur, 0.3, ring(b(0.3, 0, collar), 3.5, 1.15, 1.05))
	// the back: boiler, chimneys, key, jets
	back := -belly.x + 0.1
	m.add(blued, 0, box(b(back, 0, mid+1), v(2, belly.y*0.72, 0.72*belly.z), 0.6))
	for _, y := range []float64{-3, 3} {
		base, top := b(back-0.6, y, 0), collar+5.5
		m.add(&mat{tex: func(p v3) v3 { return brick.tex(p.sub(base)) }}, 0, func(p v3) float64 {
			return math.Max(math.Hypot(p.x-base.x, p.y-base.y)-1.45, math.Max(mid+1.8-p.z, p.z-top))
		})
		m.add(black, 0, ring(v(base.x, y, top), 1.1, 1, 0.5))
		jet := b(back-2.2, y*0.8, mid-2.4)
		m.add(blued, 0, limb(jet.add(v(1.8, 0, 0.6)), jet, 1.1, 1.5))
		m.add(embers, 0, ball(jet.add(v(-0.9, 0, -0.1)), 1))
	}
	k := b(back-1.6, 0, mid+1.4)
	m.add(brass, 0, limb(k, k.add(v(-3, 0, 0)), 0.6, 0.6))
	for _, sd := range []float64{-1, 1} {
		hole := k.add(v(-3.6, sd*2, 0))
		m.add(brass, 0, func(p v3) float64 {
			q := p.sub(hole)
			return math.Hypot(math.Hypot(q.y, q.z)-1.6, q.x) - 0.6
		})
	}
	sz := mid + 0.56*belly.z
	for _, sd := range []float64{-1, 1} {
		sh := b(0.2, sd*mSide, sz)
		pad := ell(sh.add(v(0, sd*0.5, 0.28*mPad)), v(1.08, 0.92, 0.97).mul(mPad))
		low := sh.z - 0.6
		m.add(redE, 0, func(p v3) float64 { return math.Max(pad(p), low-p.z) })
		m.add(brass, 0, ring(v(sh.x, sh.y+sd*0.5, low), mPad, 0.88, 0.5))
		if sd > 0 { // spikes on one, the rack on the other
			for _, a := range []float64{-0.7, 0, 0.7} {
				q := sh.add(v(2.6*a, sd*1.6, 1.15*mPad))
				m.add(bright, 0, limb(q.add(v(0, -sd*0.4, -0.7)), q.add(v(1.2*a, sd*1.5, 2.2)), 0.85, 0.08))
			}
		} else {
			r := sh.add(v(0.4, 0, 1.3*mPad+1.5))
			m.add(blued, 0, box(r, v(3, 2.9, 2.1), 0.4))
			m.add(whiteE, 0, box(r.add(v(-0.6, 0, 0)), v(0.5, 3.05, 2.25), 0.2))
			for i := range missilesShown {
				y, z := 1.8*float64(i%3-1), 1.9*(float64(i/3)-0.5)
				m.add(candy(2.4), 0, tube(r.x+1, r.x+3.9, r.y+y, r.z+z, 0.72))
				m.add([]*mat{greenE, yellowE, redE}[i%3], 0, cone(r.x+3.9, r.x+5.6, r.y+y, r.z+z, 0.8, 0.05))
			}
		}
		el := b(1.6, sd*(mSide+1), mid-1.2)
		m.add(blued, 0, limb(sh, el, 1.9, 1.7))
		m.add(brass, 0, ball(el, 1.9))
	}
	minigun(m, b(3, mSide+0.8, mid-1.6))
	bigSaw(m, b(3, -mSide-0.8, mid-1.6))
	// a mast with the flag of the North Pole
	mast := b(back+0.4, -0.2, collar+1)
	m.add(bright, 0, limb(mast, mast.add(v(-1.4, 0, 10)), 0.32, 0.18))
	m.add(redE, 0, plateUp(mast.add(v(-1.3, 0, 8.6)), 4, 1.5))
	// a star over the seat
	for _, sd := range []float64{-1, 1} {
		m.add(brass, 0, limb(b(-2, sd*3, collar+0.4), b(-3, sd*2.2, collar+6), 0.4, 0.4))
	}
	m.add(brass, 0, limb(b(-3, -2.2, collar+6), b(-3, 2.2, collar+6), 0.4, 0.4))
	if pilot < 0 {
		lightsOn(m, b, mid, belly, sz)
		m.add(leather, 0.2, box(b(-1.9, 0, collar+1.7), v(0.7, 1.9, 2.2), 0.6)) // the seat
		m.add(black, 0, ell(b(0.7, 0, collar+0.3), v(2.3, 2.6, 0.9)))
	} else {
		bd := builds[pilot]
		hd := b(0.4, 0, collar+2.7)
		h := func(x, y, z float64) v3 { return hd.add(v(x, y, z).mul(1.12 * bd.head)) }
		santaHead(m, bd, h, 1.12*bd.head, 0, worn)
	}
	return m
}

const missilesShown = 6

// minigun is the right arm, from p on.
func minigun(m *model, p v3) {
	m.add(redE, 0, tube(p.x-3.4, p.x+1.6, p.y, p.z, 2.5))
	m.add(brass, 0, tube(p.x-0.6, p.x+0.2, p.y, p.z, 2.7))
	m.add(blued, 0, tube(p.x+1.6, p.x+3, p.y, p.z, 2.1))
	m.add(greenE, 0, at(p.add(v(-1.4, 0, -3.2)), math.Pi/2, 0, tube(-2, 2, 0, 0, 1.9))) // the drum
	for i := range 6 {
		a := float64(i) * math.Pi / 3
		m.add(bright, 0, tube(p.x+2.6, p.x+13, p.y+1.35*math.Cos(a), p.z+1.35*math.Sin(a), 0.55))
	}
	m.add(blued, 0, tube(p.x+6.6, p.x+7.5, p.y, p.z, 2.15))
	m.add(brass, 0, tube(p.x+11.4, p.x+12.3, p.y, p.z, 2.15))
}

// bigSaw is the left one.
func bigSaw(m *model, p v3) {
	m.add(orangeE, 0, box(p.add(v(-0.6, 0, 0)), v(3.2, 2.1, 2.3), 0.6))
	m.add(blued, 0, box(p.add(v(-0.8, 0, 1)), v(2, 2.25, 0.5), 0.1))
	m.add(brass, 0, tube(p.x+2.4, p.x+3, p.y, p.z, 1.7))
	bar := func(g float64) func(v3) float64 { // upright, teeth all around
		return func(q v3) float64 {
			q = q.sub(p)
			d := limb(v(3, 0, 0), v(13.6, 0, 0), 1.9+g, 1.5+g)(v(q.x, 0, q.z))
			return slab(d, math.Abs(q.y)-0.5+g*0.3, 0.08)
		}
	}
	teeth := &mat{tex: func(p v3) v3 {
		if math.Sin(p.x*4.4+p.z*1.5) > 0 {
			return v(0.9, 0.91, 0.94)
		}
		return v(0.1, 0.1, 0.11)
	}}
	m.add(teeth, 0, bar(0.5))
	m.add(bright, 0, func(q v3) float64 { q.y = p.y + (q.y-p.y)*0.8; return bar(-0.1)(q) })
}

// lightsOn hangs the Christmas lights: round the belly, over the pads, up to the star.
func lightsOn(m *model, b func(x, y, z float64) v3, mid float64, belly v3, sz float64) {
	wire := func(n int, at func(t float64) v3) {
		for i := range 3 * n {
			m.add(greenE, 0, limb(at(float64(i)/float64(3*n)), at(float64(i+1)/float64(3*n)), 0.22, 0.22))
		}
		bulbs(m, n, func(i int) v3 { return at((float64(i) + 0.5) / float64(n)) }, 0.72)
	}
	wire(12, func(t float64) v3 { // in two turns
		a := t*4*math.Pi + 0.4
		z := -0.25*belly.z + t*0.95*belly.z
		r := math.Sqrt(1-z*z/(belly.z*belly.z)) * 1.05
		return b(0.4+belly.x*r*math.Cos(a), belly.y*r*math.Sin(a), mid+z)
	})
	for _, sd := range []float64{-1, 1} {
		wire(6, func(t float64) v3 {
			a := (t - 0.5) * 2.6
			return b(0.2+mPad*1.14*math.Sin(a), sd*(mSide+1.9), sz+1.2+mPad*0.95*math.Cos(a))
		})
	}
	wire(4, func(t float64) v3 { return b(-3, (t-0.5)*5, mid+0.84*belly.z+6.5-3*t*(1-t)) })
	for i := range 5 {
		a := float64(i)*2*math.Pi/5 + math.Pi/2
		c := b(-3, 0, mid+0.84*belly.z+8)
		m.add(starM, 0, limb(c, c.add(v(0, 2.3*math.Cos(a), 2.3*math.Sin(a))), 0.9, 0.12))
	}
}

// plateUp is a pennant that trails behind a pole at p.
func plateUp(p v3, long, high float64) func(v3) float64 {
	f := side(0.14, 0.05, xy{p.x, p.z - high}, xy{p.x - long, p.z}, xy{p.x, p.z + high})
	return func(q v3) float64 { q.y -= p.y; return f(q) }
}

var (
	dough = &mat{bump: 0.3, freq: 1.6, tex: func(p v3) v3 {
		return mix(v(0.5, 0.26, 0.1), v(0.76, 0.46, 0.2), fbm(p.mul(1.3)))
	}}
	icing = &mat{col: v(0.98, 0.96, 0.95)}
)

// cookie is a gingerbread man on the run.
func cookie(ph float64) *model {
	m := &model{top: 14}
	s, c := swing(ph)
	flat := func(f func(v3) float64) func(v3) float64 { // rolled out, and standing up
		return func(p v3) float64 { return math.Max(f(p), math.Abs(p.x-0.1*p.z)-0.85) * 0.9 }
	}
	up := math.Abs(c) * 0.8
	for i, sd := range []float64{-1, 1} {
		q, l := s, math.Max(0, c)
		if i == 1 {
			q, l = -s, math.Max(0, -c)
		}
		m.add(dough, 0.5, limb(v(0.2, sd*0.9, 3.4+up), v(q*2, sd*1.3, 1.1+l), 1.1, 1))
		m.add(icing, 0, ring(v(q*1.7, sd*1.3, 1.6+l), 0.95, 1, 0.22))
		hand := v(1.2+q*0.6, sd*3.6, 6.9+up-q*1.2) // both arms out
		m.add(dough, 0.5, limb(v(0.3, sd*1.4, 5.8+up), hand, 1, 0.9))
		m.add(icing, 0, ring(mix(v(0.3, sd*1.4, 5.8+up), hand, 0.8), 0.8, 1, 0.2))
	}
	m.add(dough, 0.6, flat(ell(v(0.4, 0, 4.9+up), v(2, 1.9, 2.4))))
	m.add(dough, 0.4, flat(ell(v(0.9, 0, 9+up), v(2, 2.3, 2.3))))
	for i := range 2 {
		m.add([]*mat{redP, greenP}[i], 0, ball(v(1.3, 0, 4.2+1.7*float64(i)+up), 0.42))
	}
	for _, sd := range []float64{-1, 1} {
		m.add(icing, 0, ball(v(1.75, sd*0.85, 9.5+up), 0.5))
		m.add(black, 0, ball(v(2.1, sd*0.8, 9.4+up), 0.28))
		m.add(icing, 0, limb(v(1.8, sd*1.4, 10.5+up), v(1.9, sd*0.5, 10.1+up), 0.17, 0.17)) // not in the mood
	}
	for i := range 4 {
		y := (float64(i) - 1.5) * 0.55
		m.add(icing, 0, ball(v(1.75, y, 8+up-0.35*math.Abs(y)+0.3*float64(i%2)), 0.22))
	}
	return m
}

// crumb is what is left of one.
func crumb(i int) *model {
	m := &model{top: 7}
	m.add(dough, 0.5, limb(v(-0.9, 0, 1.4), v(0.9+0.4*float64(i), 0.3, 1.3), 1, 0.9))
	if i == 0 {
		m.add(icing, 0, ring(v(0.4, 0, 1.6), 0.9, 1, 0.22))
	} else {
		m.add([]*mat{redP, redP, greenP}[i], 0, ball(v(0, 0, 2.4), 0.4))
	}
	return m
}

// teeth are somebody's spare ones.
func teeth() *model {
	m := &model{top: 12}
	gum := &mat{col: v(0.85, 0.3, 0.34), bump: 0.2, freq: 2}
	for _, u := range []float64{-1, 1} { // wide open
		for i := range 9 {
			a := (float64(i) - 4) * 0.36
			p := v(3.6*math.Cos(a)-1, 3.3*math.Sin(a), 2.6+u*(1.7+0.45*math.Cos(a)))
			m.add(gum, 0.5, ball(p.add(v(0, 0, u*0.9)), 0.95))
			m.add(white, 0, box(p.add(v(0.15, 0, -u*0.25)), v(0.5, 0.52, 0.85), 0.25))
		}
	}
	return m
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
