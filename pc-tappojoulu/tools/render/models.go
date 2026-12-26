package main

import "math"

var (
	suit    = &mat{col: v(0.92, 0.92, 0.92), suit: true, bump: 0.25, freq: 1.1}
	fur     = &mat{col: v(0.95, 0.95, 0.95), bump: 0.7, freq: 2.2}
	beard   = &mat{col: v(0.96, 0.95, 0.92), bump: 0.8, freq: 1.7}
	skin    = &mat{col: v(0.93, 0.66, 0.52)}
	nose    = &mat{col: v(0.95, 0.45, 0.38)}
	black   = &mat{col: v(0.07, 0.07, 0.08)}
	leather = &mat{col: v(0.12, 0.08, 0.06)}
	gold    = &mat{col: v(0.95, 0.72, 0.22)}
	steel   = &mat{col: v(0.42, 0.45, 0.5)}
	gun     = &mat{col: v(0.16, 0.17, 0.2)}
	wood    = &mat{col: v(0.45, 0.27, 0.13), bump: 0.25, freq: 1.5}
	redP    = &mat{col: v(0.82, 0.08, 0.1)}
	greenP  = &mat{col: v(0.1, 0.5, 0.2)}
	bone    = &mat{col: v(0.9, 0.85, 0.72)}
	flesh   = &mat{col: v(0.62, 0.06, 0.07), bump: 0.6, freq: 1.8}
	meat    = &mat{col: v(0.78, 0.22, 0.2), bump: 0.5, freq: 2.4}
	white   = &mat{col: v(0.96, 0.96, 0.98)}
)

func swing(f float64) (s, c float64) { return math.Sincos(f * 2 * math.Pi) }

// Every character faces +x, stands on z = 0 and is roughly a game cell (8 units) wide.

// build is what one Santa has and another one lacks.
type build struct {
	leg          float64 // height of the hips
	belly        v3      // half sizes
	chest        float64 // height of the middle of the chest over the belly
	shoulder, sr float64 // half width and thickness
	hips         v3      // an extra pair behind, if any
	head, neck   float64 // size of the head; how far it sits over the shoulders
	stance       float64
	hood         bool
}

var builds = [6]build{
	{4.2, v(3.3, 3.5, 3.3), 0, 3.1, 1.4, v3{}, 1, 2.6, 1.6, false},              // dime a dozen
	{7.2, v(2.2, 2.4, 4.6), 1.4, 2.4, 1.1, v3{}, 0.95, 3.1, 1.3, false},         // beanpole
	{2, v(3, 3.2, 2.5), -0.3, 2.9, 1.3, v3{}, 1.15, 2, 1.5, false},              // shortbread
	{3.4, v(5, 5.1, 4.4), 0.6, 4.6, 1.6, v3{}, 1.02, 3, 2.2, false},             // plum pudding
	{4.4, v(3, 3.6, 3.5), 1.4, 5, 2.2, v3{}, 0.95, 2.4, 1.7, true},              // brother bulk
	{4.2, v(2.7, 2.8, 3.1), 0.2, 2.6, 1.2, v(3.4, 5.2, 3), 0.95, 2.8, 3, false}, // big bottom
}

// santa looks along +x.
func santa(kind int, ph float64, walking, carry bool) *model {
	k := builds[kind]
	m := &model{top: 18 + k.leg}
	s, c := 0.0, 0.0
	if walking {
		s, c = swing(ph)
	}
	bob := math.Abs(c) * 0.5
	for i, sd := range []float64{-1, 1} {
		q := s
		if i == 1 {
			q = -s
		}
		lift := math.Max(0, []float64{c, -c}[i])
		foot := v(q*2.6, sd*(k.stance+0.1), 0.9+lift)
		m.add(suit, 0.3, limb(v(0, sd*k.stance*0.94, k.leg+bob), foot.add(v(0, 0, 0.8)), 1.5, 1.2))
		m.add(leather, 0, limb(foot.add(v(-0.3, 0, 0)), foot.add(v(1.3, 0, -0.1)), 1.1, 1))
		m.add(fur, 0.1, ring(foot.add(v(-0.2, 0, 1.2)), 1.1, 1, 0.45))
	}
	b := func(x, y, z float64) v3 { return v(x, y, z+bob) }
	mid := k.leg + 1.7 + k.chest*0.5
	m.add(suit, 0.8, ell(b(0.2, 0, mid), k.belly))
	if k.hips != (v3{}) {
		sway := s * 0.9
		m.add(suit, 0.9, ell(b(-1.3, sway, k.leg+0.6), k.hips))
		m.add(fur, 0.2, ring(b(-0.7, sway, k.leg-1), 4, 1.12, 0.6))
	} else {
		m.add(fur, 0.2, ring(b(0.1, 0, mid-2.3), k.belly.y*0.83, 1.06, 0.65))
	}
	m.add(leather, 0, ring(b(0.2, 0, mid-0.6), k.belly.y*0.93, 1.04, 0.42))
	m.add(gold, 0, box(b(k.belly.x+0.25, 0, mid-0.6), v(0.3, 0.75, 0.6), 0.1))
	top := mid + 1.8 + k.chest // the shoulders
	if k.sr > 2 || k.leg > 6 {
		m.add(suit, 1, limb(b(0.2, -k.shoulder*0.7, top), b(0.2, k.shoulder*0.7, top), k.sr+0.3, k.sr+0.3))
	}
	m.add(fur, 0.2, limb(b(k.belly.x, 0, mid+0.1), b(k.belly.x*0.72, 0, mid+k.belly.z*0.75), 0.45, 0.45))
	// head
	hz := top + k.neck
	h := func(x, y, z float64) v3 { return b(0.7+(x-0.7)*k.head, y*k.head, hz+z*k.head) }
	r := k.head
	m.add(skin, 0, ball(h(0.7, 0, 0), 2.35*r))
	m.add(beard, 0.5, ell(h(1.7, 0, -1.4), v(1.9, 2.1, 2).mul(r)))
	m.add(beard, 0.3, limb(h(2.9, -0.9, -0.5), h(2.9, 0.9, -0.5), 0.5*r, 0.5*r))
	m.add(nose, 0, ball(h(3.15, 0, 0.1), 0.55*r))
	for _, sd := range []float64{-1, 1} {
		m.add(black, 0, ball(h(2.75, sd*0.85, 0.7), 0.33*r))
		m.add(fur, 0.1, limb(h(2.7, sd*0.4, 1.45), h(2.4, sd*1.4, 1.4), 0.25*r, 0.25*r))
	}
	if k.hood { // a monk
		m.add(suit, 0.6, ell(h(-0.3, 0, 0.5), v(2.7, 2.9, 3).mul(r)))
		m.add(suit, 0.6, limb(h(-1.2, 0, 2.2), h(-2.9, 0, 2.6), 1.5*r, 0.6*r))
		m.add(rope, 0, ring(b(0.2, 0, mid-1), k.belly.y*0.98, 1.04, 0.5))
		m.add(rope, 0, limb(b(k.belly.x+0.4, 1.4, mid-1), b(k.belly.x+0.2, 1.7, mid-4), 0.4, 0.5))
	} else {
		m.add(fur, 0.2, ring(h(0.5, 0, 1.6), 2.15*r, 1, 0.75*r))
		m.add(suit, 0.4, limb(h(0.4, 0, 2), h(-0.8, 0.2, 4.3), 1.95*r, 1.1*r))
		m.add(suit, 0.4, limb(h(-0.8, 0.2, 4.3), h(-2.9, 0.5-s*0.4, 3.7), 1.0*r, 0.45*r))
		m.add(fur, 0, ball(h(-3.4, 0.6-s*0.5, 3.1), 0.95*r))
	}
	for _, sd := range []float64{-1, 1} {
		sh := b(0.4, sd*k.shoulder, top)
		hand := b(math.Max(4.3, k.belly.x+1.2), sd*1.0, 6.7)
		if carry {
			hand = b(1.4, sd*(k.shoulder*0.6+1.7), top+4.9)
		}
		m.add(suit, 0.5, limb(sh, hand, k.sr, 1.05))
		m.add(fur, 0.1, ball(mix(sh, hand, 0.85), 1.15))
		m.add(leather, 0, ball(hand, 0.95))
	}
	return m
}

var (
	hide   = &mat{col: v(0.23, 0.15, 0.2), bump: 1.3, freq: 1.5}
	hideD  = &mat{col: v(0.15, 0.09, 0.13), bump: 1.1, freq: 1.7}
	face   = &mat{col: v(0.45, 0.16, 0.14), bump: 0.4, freq: 1.6}
	horn   = &mat{col: v(0.72, 0.62, 0.46), tex: func(p v3) v3 { return mix(v(0.72, 0.62, 0.46), v(0.25, 0.2, 0.17), 0.5+0.5*math.Sin(p.z*5+p.x*3)) }}
	tongue = &mat{col: v(0.9, 0.12, 0.2)}
	eyeRed = &mat{col: v(1, 0.3, 0.1), glow: v(1, 0.25, 0.05)}
	eyeYel = &mat{col: v(1, 0.9, 0.2), glow: v(0.9, 0.8, 0.1)}
	eyeIce = &mat{col: v(0.4, 0.95, 1), glow: v(0.2, 0.8, 1)}
	claw   = &mat{col: v(0.85, 0.8, 0.7)}
)

// arms: bite > 0 throws them forward and down.
func krampus(ph, bite float64, boss bool) *model {
	m := &model{top: 20}
	s, c := swing(ph)
	for i, sd := range []float64{-1, 1} {
		k := s
		l := c
		if i == 1 {
			k, l = -s, -c
		}
		foot := v(k*2.6, sd*1.5, 0.7+math.Max(0, l)*1.1)
		knee := v(1.2+k*1.3, sd*1.7, 3)
		m.add(hide, 0.6, limb(v(-0.4, sd*1.4, 5.5), knee, 1.6, 1.1))
		m.add(hideD, 0.4, limb(knee, foot, 1, 0.65))
		m.add(black, 0, ball(foot, 0.85))
	}
	lean := 1.2 + bite*1.4
	m.add(hide, 0.9, limb(v(-0.4, 0, 5.4), v(lean, 0, 8.8), 2.3, 2.7))
	m.add(hideD, 0.8, limb(v(-1.2, 0, 8), v(lean-1.4, 0, 10), 1.6, 1.7))
	hd := v(lean+1.6, 0, 10.9-bite*0.8)
	m.add(face, 0.5, ball(hd, 1.9))
	m.add(face, 0.5, limb(hd.add(v(0.8, 0, -0.5)), hd.add(v(2.1, 0, -0.9)), 1.2, 0.8))
	m.add(tongue, 0.1, limb(hd.add(v(2.3, 0, -1.2)), hd.add(v(3.1+bite, 0.5*s, -3.2-bite)), 0.5, 0.35))
	m.add(hideD, 0.4, limb(hd.add(v(-0.6, 0, 0.6)), hd.add(v(-2.4, 0, -1)), 1.7, 1.2))
	for _, sd := range []float64{-1, 1} {
		m.add(eyeRed, 0, ball(hd.add(v(1.55, sd*0.8, 0.6)), 0.42))
		a, b2, c2 := hd.add(v(0.1, sd*1.1, 1.2)), hd.add(v(-0.8, sd*2.4, 3.4)), hd.add(v(-2.6, sd*2.9, 4.6))
		m.add(horn, 0.1, limb(a, b2, 0.85, 0.6))
		m.add(horn, 0.1, limb(b2, c2, 0.6, 0.15))
		sh := v(lean-0.3, sd*2.7, 9)
		el := v(lean+1.6+bite, sd*4.1, 7.2+bite*1.5)
		hn := v(lean+3.9+bite*2.2, sd*(3-bite*1.2), 6.8+bite*0.7+s*sd*0.7)
		m.add(hide, 0.6, limb(sh, el, 1.35, 1))
		m.add(hideD, 0.4, limb(el, hn, 1, 0.75))
		for j := -1.0; j <= 1; j++ {
			m.add(claw, 0, limb(hn, hn.add(v(1.5, j*0.6, -0.5)), 0.33, 0.08))
		}
	}
	if boss {
		ch := v(lean, 0, 7.6)
		m.add(steel, 0, ring(ch, 3, 1, 0.45))
		for _, sd := range []float64{-1, 0, 1} {
			m.add(gold, 0, ball(ch.add(v(3.1-math.Abs(sd)*0.7, sd*1.8, -0.7)), 0.8))
		}
		m.add(redP, 0.3, limb(hd.add(v(-0.5, 0, 1.5)), hd.add(v(-2, 0, 3.6)), 1.3, 0.5))
		m.add(fur, 0.1, ring(hd.add(v(-0.3, 0, 1.4)), 1.5, 1, 0.45))
	}
	return m
}

func elf(ph, bite float64) *model {
	pale := &mat{col: v(0.55, 0.62, 0.42), bump: 0.2, freq: 2}
	tunic := &mat{col: v(0.1, 0.42, 0.16), bump: 0.3, freq: 1.3}
	stripe := &mat{tex: func(p v3) v3 {
		if math.Sin(p.z*4.5) > 0 {
			return v(0.85, 0.1, 0.12)
		}
		return v(0.95, 0.95, 0.95)
	}}
	m := &model{top: 17}
	s, c := swing(ph)
	for i, sd := range []float64{-1, 1} {
		k, l := s, c
		if i == 1 {
			k, l = -s, -c
		}
		foot := v(k*3.1, sd*1.1, 0.6+math.Max(0, l)*1.3)
		m.add(stripe, 0.1, limb(v(0, sd*0.9, 4), foot, 0.75, 0.55))
		m.add(tunic, 0.1, limb(foot, foot.add(v(1.6, 0, 0.5)), 0.7, 0.25))
	}
	m.add(tunic, 0.4, limb(v(-0.1, 0, 3.9), v(0.9, 0, 6.8), 1.9, 1.35))
	m.add(leather, 0, ring(v(0.2, 0, 4.9), 1.75, 1, 0.3))
	hd := v(1.7+bite*0.8, 0, 8.7)
	m.add(pale, 0.2, ell(hd, v(1.9, 1.8, 1.8)))
	m.add(pale, 0.1, limb(hd.add(v(1.5, 0, 0)), hd.add(v(3, 0, -0.5)), 0.45, 0.2))
	m.add(black, 0, ell(hd.add(v(1.6, 0, -1)), v(0.5, 1, 0.45)))
	for _, sd := range []float64{-1, 1} {
		m.add(eyeYel, 0, ball(hd.add(v(1.5, sd*0.75, 0.4)), 0.48))
		m.add(pale, 0.1, limb(hd.add(v(0, sd*1.5, 0)), hd.add(v(-1, sd*3.4, 1.1)), 0.7, 0.12))
	}
	m.add(redP, 0.2, limb(hd.add(v(-0.1, 0, 1.2)), hd.add(v(-1.8, 0, 3.9)), 1.65, 0.8))
	m.add(redP, 0.2, limb(hd.add(v(-1.8, 0, 3.9)), hd.add(v(-3.6, 0.3*s, 3)), 0.8, 0.3))
	m.add(gold, 0, ball(hd.add(v(-3.9, 0.3*s, 2.6)), 0.6))
	m.add(tunic, 0.2, limb(v(0.7, -1.4, 6.4), v(2.6, -2.4, 5.4-s*0.6), 0.65, 0.5))
	hn := v(3.4+bite*1.6, 1.7, 7+bite)
	m.add(tunic, 0.2, limb(v(0.7, 1.4, 6.4), hn, 0.65, 0.5))
	m.add(pale, 0, ball(hn, 0.6))
	m.add(steel, 0, limb(hn.add(v(0.3, 0, 0.3)), hn.add(v(3.3, -0.2, 2.2-bite*3)), 0.5, 0.08))
	return m
}

func troll(ph, bite float64) *model {
	ice := &mat{col: v(0.38, 0.62, 0.78), bump: 0.9, freq: 0.8, tex: func(p v3) v3 {
		return mix(v(0.22, 0.42, 0.6), v(0.62, 0.85, 0.94), smooth(0.35, 0.7, fbm(p.mul(0.7))))
	}}
	shard := &mat{col: v(0.75, 0.95, 1), glow: v(0.02, 0.09, 0.12)}
	m := &model{top: 22}
	s, c := swing(ph)
	for i, sd := range []float64{-1, 1} {
		k, l := s, c
		if i == 1 {
			k, l = -s, -c
		}
		foot := v(k*2.2, sd*2.3, 1.1+math.Max(0, l))
		m.add(ice, 0.8, limb(v(-0.2, sd*2, 5), foot, 2, 1.7))
	}
	m.add(ice, 1.2, ell(v(0.4, 0, 8.3), v(3.9, 4.5, 4.3)))
	hd := v(3.4+bite, 0, 11.3)
	m.add(ice, 0.8, ell(hd, v(2, 2.1, 1.8)))
	m.add(black, 0.1, ell(hd.add(v(1.6, 0, -0.8)), v(0.7, 1.3, 0.45)))
	for _, sd := range []float64{-1, 1} {
		m.add(claw, 0, limb(hd.add(v(1.9, sd*0.9, -1.3)), hd.add(v(2.4, sd*1.1, 0.3)), 0.4, 0.08))
		m.add(eyeIce, 0, ball(hd.add(v(1.65, sd*0.85, 0.45)), 0.42))
		sh := v(0.6, sd*4.2, 10.4)
		el := v(2.4, sd*5.7, 6.8+bite*3)
		hn := v(4.6+bite*2, sd*(4.6-bite*1.5), 4+bite*4-s*sd*0.8)
		m.add(ice, 0.8, limb(sh, el, 1.9, 1.5))
		m.add(ice, 0.8, limb(el, hn, 1.5, 1.9))
	}
	for i := range 7 {
		a := float64(i) * 2.4
		b := v(-1.5+math.Cos(a)*1.4, math.Sin(a)*2.9, 11)
		m.add(shard, 0, limb(b, b.add(v(-1.8, math.Sin(a)*1.2, 2.6+hash(i, 1, 1)*2)), 0.95, 0.1))
	}
	return m
}

func snowman(ph, bite float64) *model {
	snow := &mat{col: v(0.9, 0.94, 1), bump: 0.5, freq: 0.9}
	carrot := &mat{col: v(0.95, 0.45, 0.1)}
	fuse := &mat{col: v(1, 0.8, 0.3), glow: v(1, 0.6, 0.15)}
	core := &mat{col: v(1, 0.4, 0.1), glow: v(0.9, 0.25, 0.03)}
	m := &model{top: 20}
	s, c := swing(ph)
	t := s * 0.7
	h := math.Abs(c) * 0.8
	m.add(snow, 0.5, ball(v(0, 0, 3+h*0.3), 3.6))
	m.add(snow, 0.5, ball(v(0.3, t*0.6, 7.6+h*0.6), 2.7))
	hd := v(0.8+bite, t, 11.4+h)
	m.add(snow, 0.3, ball(hd, 2.1))
	m.add(carrot, 0, limb(hd.add(v(1.8, 0, 0.1)), hd.add(v(4.2, 0, -0.3)), 0.5, 0.08))
	m.add(core, 0, ell(hd.add(v(1.75, 0, -0.95)), v(0.45, 1.15, 0.3)))
	for _, sd := range []float64{-1, 1} {
		m.add(eyeRed, 0, ball(hd.add(v(1.75, sd*0.8, 0.65)), 0.4))
		m.add(wood, 0, limb(v(0.3, sd*2.4, 8), v(3.4+bite*1.5, sd*(4.4-bite), 9.2+s*sd), 0.42, 0.28))
		m.add(wood, 0, limb(v(3.4+bite*1.5, sd*(4.4-bite), 9.2+s*sd), v(5, sd*(4.9-bite), 10.2+s*sd), 0.28, 0.12))
	}
	m.add(black, 0, at(hd.add(v(-0.3, 0, 1.9)), 0, -0.15, ring(v(0, 0, 0), 1.7, 1, 0.45)))
	m.add(black, 0, limb(hd.add(v(-0.3, 0, 2)), hd.add(v(-0.6, 0, 4)), 1.45, 1.45))
	for i := -1.0; i <= 1; i++ { // dynamite belt
		m.add(redP, 0, limb(v(2.7, i*1.25, 6.4+h*0.6), v(3.1, i*1.25, 8.6+h*0.6), 0.6, 0.6))
	}
	m.add(leather, 0, ring(v(0.4, t*0.5, 7.5+h*0.6), 2.85, 1, 0.3))
	m.add(fuse, 0, ball(v(3.3, 0, 9.7+h*0.6), 0.5))
	return m
}

// ---------------- props ----------------

func spruce(seed int, lights bool) *model {
	needles := &mat{bump: 1.7, freq: 1.3, tex: func(p v3) v3 {
		return mix(v(0.04, 0.17, 0.1), v(0.12, 0.33, 0.15), fbm(p.mul(1.2)))
	}}
	m := &model{snow: 0.36, top: 30}
	sd := float64(seed)
	m.add(wood, 0, limb(v(0, 0, 0), v(0, 0, 4), 1.2, 1))
	h := 1 + 0.22*(hash(seed, 3, 3)-0.5)
	for i := range 4 {
		z := (3.5 + float64(i)*4.3) * h
		r := 5.4 - float64(i)*1.15
		cz := v(0.25*math.Sin(sd+float64(i)), 0, z)
		m.add(needles, 0.4, func(p v3) float64 {
			q := p.sub(cz)
			a := math.Atan2(q.y, q.x)
			rr := r * (1 + 0.1*math.Sin(a*7+sd+float64(i)*2))
			t := clamp(q.z/6.2, 0, 1)
			d := math.Hypot(q.x, q.y) - rr*(1-t)
			return math.Max(d*0.62, math.Max(-q.z, q.z-6.2))
		})
	}
	if lights {
		cols := []v3{v(1, 0.2, 0.15), v(1, 0.75, 0.2), v(0.25, 0.6, 1), v(0.3, 1, 0.4)}
		for i := range 16 {
			a := float64(i)*2.399 + sd
			z := 4 + float64(i)*0.95
			r := 5.2 * (1 - (z-3)/20)
			c := cols[i%4]
			mt := &mat{col: c, glow: c}
			if i%3 == 0 {
				mt = &mat{col: c.mul(0.85)}
			}
			rad := 0.55
			if i%3 == 0 {
				rad = 0.85
			}
			m.add(mt, 0, ball(v(math.Cos(a)*r, math.Sin(a)*r, z), rad))
		}
		star := &mat{col: v(1, 0.9, 0.3), glow: v(1, 0.8, 0.25)}
		m.add(star, 0, ball(v(0, 0, 22.8*h), 1.1))
	}
	return m
}

func rock(seed int) *model {
	stone := &mat{bump: 2.2, freq: 0.42, tex: func(p v3) v3 {
		return mix(v(0.22, 0.24, 0.29), v(0.44, 0.45, 0.5), fbm(p.mul(0.8).add(v(float64(seed)*9, 0, 0))))
	}}
	m := &model{snow: 0.36, top: 16}
	r := func(i int) float64 { return hash(seed, i, 7) }
	m.add(stone, 0.8, at(v(0, 0, 3), r(0)*3, 0.2, box(v(0, 0, 0), v(4.4, 4.1, 3.6+r(1)*1.4), 1.6)))
	m.add(stone, 0.8, at(v(r(2)*3-1.5, r(3)*3-1.5, 6), r(4)*3, 0.4, box(v(0, 0, 0), v(2.8, 2.5, 2.2), 1)))
	return m
}

func plank(p v3) v3 {
	g := fbm(v(p.x*0.4, p.y*0.4, p.z*3.5))
	c := mix(v(0.36, 0.2, 0.09), v(0.66, 0.42, 0.2), g)
	f := math.Mod(math.Abs(p.z)+0.05, 2)
	return c.mul(0.45 + 0.55*smooth(0, 0.3, math.Min(f, 2-f)))
}

// palisade is one cell of a wall of sharpened logs.
func palisade(seed int, broken bool) *model {
	bark := &mat{bump: 0.5, freq: 1.6, tex: func(p v3) v3 {
		w := mix(v(0.24, 0.14, 0.07), v(0.5, 0.32, 0.17), fbm(v(p.x*2.2+float64(seed), p.y*2.2, p.z*0.35)))
		return mix(w, v(0.84, 0.68, 0.45), smooth(8.6, 9.6, p.z+0.8*noise(p.mul(1.2))))
	}}
	rope := &mat{col: v(0.62, 0.5, 0.3), bump: 0.5, freq: 3}
	m := &model{top: 17, snow: 0.12}
	for i := range 4 {
		x, y := float64(i%2)*3.9-1.95, float64(i/2)*3.9-1.95
		h := 9 + hash(seed, i, 1)*2.2
		if broken && i != seed%4 {
			h = 3.5 + hash(seed, i, 2)*3.5
		}
		lx, ly := hash(seed, i, 3)*0.8-0.4, hash(seed, i, 4)*0.8-0.4
		m.add(bark, 0, limb(v(x, y, -1), v(x+lx, y+ly, h), 1.95, 1.75))
		m.add(bark, 0.3, limb(v(x+lx, y+ly, h), v(x+lx, y+ly, h+3.4), 1.7, 0.12))
	}
	for _, z := range []float64{2.6, 6.4} {
		if broken && z > 5 {
			continue
		}
		m.add(rope, 0, box(v(0, 0, z), v(4.05, 4.05, 0.42), 0.4))
	}
	return m
}

// logs is an armful of them.
func logs() *model {
	m := &model{top: 12}
	bark := &mat{bump: 0.4, freq: 1.6, tex: func(p v3) v3 {
		return mix(mix(v(0.28, 0.17, 0.08), v(0.5, 0.32, 0.17), fbm(v(p.x*0.4, p.y*2, p.z*2))), v(0.84, 0.68, 0.45), smooth(4.4, 5.4, p.x))
	}}
	for i, q := range [3][2]float64{{-1.8, 1.6}, {1.8, 1.6}, {0, 4.5}} {
		x := float64(i)*0.6 - 0.6
		m.add(bark, 0, limb(v(-6+x, q[0], q[1]), v(5+x, q[0], q[1]), 1.65, 1.6))
		m.add(bark, 0.2, limb(v(5+x, q[0], q[1]), v(8+x, q[0], q[1]), 1.5, 0.1))
	}
	return m
}

// garland is a string of lights for whatever is as big as a cell.
func garland(seed int) *model {
	m := &model{top: 16}
	wire := &mat{col: v(0.05, 0.25, 0.1)}
	at := func(i int) v3 {
		a := float64(i) * 0.62
		return v(math.Cos(a)*4.7, math.Sin(a)*4.7, 2.6+float64(i)*0.36+0.7*math.Sin(float64(i)*1.9+float64(seed)))
	}
	for i := range 19 {
		m.add(wire, 0, limb(at(i), at(i+1), 0.22, 0.22))
	}
	bulbs(m, 20, at, 0.72)
	return m
}

// gift is a big present; torn takes the lid and half of the paper off.
func gift(kind int, torn bool) *model {
	cs := [][2]v3{{v(0.8, 0.07, 0.09), v(0.98, 0.78, 0.2)}, {v(0.08, 0.42, 0.2), v(0.95, 0.95, 0.95)}, {v(0.12, 0.25, 0.75), v(0.95, 0.8, 0.25)}}[kind]
	card := v(0.62, 0.44, 0.26)
	paper := &mat{tex: func(p v3) v3 {
		if torn && noise(p.mul(0.45))+p.z*0.04 > 0.62 {
			return card
		}
		if noise(p.mul(0.9)) > 0.68 {
			return mix(cs[0], cs[1], 0.45)
		}
		return cs[0]
	}}
	rib := &mat{col: cs[1]}
	m := &model{top: 20}
	m.add(paper, 0, box(v(0, 0, 4.2), v(5.4, 4.6, 4.2), 0.3))
	if torn {
		m.add(black, 0, box(v(0, 0, 8.3), v(4.6, 3.8, 0.4), 0.1))
		m.add(paper, 0, at(v(-6.4, 0, 4.4), 0, 0.5, box(v(0, 0, 0), v(0.3, 4.4, 4), 0.1)))
		return m
	}
	m.add(rib, 0, box(v(0, 0, 4.25), v(1, 4.8, 4.35), 0.1))
	m.add(rib, 0, box(v(0, 0, 4.25), v(5.6, 1, 4.35), 0.1))
	for _, s := range []float64{-1, 1} {
		m.add(rib, 0, at(v(s*2.1, 0, 9.7), 0, -s*0.5, ring(v(0, 0, 0), 1.7, 0.8, 0.55)))
	}
	m.add(rib, 0, ball(v(0, 0, 9.2), 1))
	return m
}

// paper is a scrap of wrapping.
func paper(kind int) *model {
	c := []v3{v(0.85, 0.07, 0.09), v(0.98, 0.78, 0.2), v(0.08, 0.45, 0.2), v(0.95, 0.95, 0.95), v(0.12, 0.28, 0.8)}[kind]
	m := &model{top: 6}
	m.add(&mat{col: c, bump: 0.8, freq: 0.9}, 0, at(v(0, 0, 1), float64(kind), 0.35, box(v(0, 0, 0), v(2.4, 1.5, 0.12), 0.1)))
	m.add(&mat{col: c.mul(0.8), bump: 0.8, freq: 0.9}, 0, at(v(1.6, 0.9, 1.6), float64(kind)+1, -0.6, box(v(0, 0, 0), v(1.3, 1, 0.12), 0.1)))
	return m
}

func bulbs(m *model, n int, at func(i int) v3, r float64) {
	for i := range n {
		c := []v3{v(1, 0.2, 0.15), v(1, 0.75, 0.2), v(0.25, 0.6, 1), v(0.3, 1, 0.4)}[i%4]
		m.add(&mat{col: c, glow: c}, 0, ball(at(i), r))
	}
}

var rope = &mat{col: v(0.75, 0.65, 0.45), bump: 0.4, freq: 3}

// lights is a coil of Christmas lights with a stick of something red in the middle.
func lights() *model {
	m := &model{top: 11}
	for i := range 3 {
		m.add(greenP, 0, ring(v(0, 0, 1+float64(i)*1.1), 3.6-float64(i)*0.3, 1, 0.5))
	}
	m.add(redP, 0, limb(v(0, -0.7, 0.5), v(0, -0.7, 5.2), 1, 1))
	m.add(redP, 0, limb(v(0, 1.2, 0.5), v(0, 1.2, 4.4), 1, 1))
	bulbs(m, 12, func(i int) v3 {
		a := float64(i) * 2.4
		return v(4*math.Cos(a), 4*math.Sin(a), 1.2+float64(i%3)*1.1)
	}, 0.75)
	return m
}

// litSpruce is one wearing them.
func litSpruce(seed int) *model {
	m := spruce(seed, true)
	h := 1 + 0.22*(hash(seed, 3, 3)-0.5)
	bulbs(m, 30, func(i int) v3 {
		a := float64(i)*0.9 + float64(seed)
		z := 4 + float64(i)*0.6
		r := 6 * (1 - (z-3)/22)
		return v(math.Cos(a)*r, math.Sin(a)*r, z)
	}, 0.95)
	m.add(redP, 0, limb(v(4.2, 1, 0), v(4.2, 1, 4), 1, 1))
	m.add(redP, 0, limb(v(4.2, -1.2, 0), v(4.2, -1.2, 4), 1, 1))
	star := &mat{col: v(1, 0.95, 0.5), glow: v(1, 0.9, 0.4)}
	m.add(star, 0, ball(v(0, 0, 23*h), 1.9))
	return m
}

func spikes(seed int) *model {
	stake := &mat{bump: 0.2, freq: 2, tex: func(p v3) v3 {
		w := mix(v(0.3, 0.18, 0.09), v(0.55, 0.36, 0.18), fbm(v(p.x*2, p.y*2, p.z*0.5)))
		return mix(w, v(0.86, 0.78, 0.62), smooth(2.2, 4.4, p.z))
	}}
	m := &model{top: 9}
	for i := range 7 {
		a := float64(i)*1.05 + float64(seed)
		r := 2.7
		if i == 6 {
			r = 0
		}
		b := v(math.Cos(a)*r, math.Sin(a)*r, -3.5)
		m.add(stake, 0, limb(b, b.add(v(hash(seed, i, 1)*1.6-0.8, hash(seed, i, 2)*1.6-0.8, 7.6+hash(seed, i, 3)*2)), 0.95, 0.07))
	}
	return m
}

func spikeBundle() *model {
	m := &model{top: 10}
	stake := &mat{tex: func(p v3) v3 { return mix(v(0.45, 0.28, 0.14), v(0.86, 0.78, 0.62), smooth(1.5, 4, p.x)) }}
	for i := range 6 {
		y, z := float64(i%3)*1.7-1.7, 1+float64(i/3)*1.6
		m.add(stake, 0, limb(v(-4, y, z), v(4.8, y*1.25, z+0.4), 0.85, 0.07))
	}
	m.add(leather, 0, box(v(-1, 0, 1.8), v(0.4, 2.7, 1.9), 0.3))
	return m
}

func weapon(k int) *model { // lies along +x, grip at the origin, z = 0 is the hand
	m := &model{top: 12}
	stripe := func(c v3) *mat {
		return &mat{tex: func(p v3) v3 {
			if math.Sin((p.x+p.z+p.y)*2.6) > 0 {
				return c
			}
			return v(0.95, 0.93, 0.9)
		}}
	}
	yellow := &mat{col: v(0.95, 0.65, 0.08)}
	orange := &mat{col: v(0.95, 0.35, 0.05)}
	frost := &mat{col: v(0.45, 0.8, 0.95), glow: v(0.1, 0.35, 0.5)}
	switch k {
	case 0:
		m.add(steel, 0, box(v(2.4, 0, 0.5), v(2.7, 0.55, 0.7), 0.2))
		m.add(wood, 0, box(v(0.6, 0, -1.1), v(0.7, 0.5, 1.2), 0.2))
	case 5: // nail gun
		m.add(yellow, 0, box(v(1.5, 0, 0.6), v(2.4, 1, 1.2), 0.4))
		m.add(black, 0, limb(v(3.8, 0, 0.6), v(6.6, 0, 0.6), 0.6, 0.45))
		m.add(steel, 0, at(v(3, 0, -1.6), 0, 0.5, box(v(0, 0, 0), v(0.6, 0.45, 2.2), 0.1)))
	case 6: // freezer
		m.add(white, 0, box(v(-0.6, 0, 0.4), v(2.8, 1.5, 1.5), 0.4))
		m.add(frost, 0, limb(v(2, 0, 0.4), v(5.4, 0, 0.4), 0.7, 0.7))
		m.add(steel, 0, limb(v(5.4, 0, 0.4), v(8, 0, 0.4), 0.6, 1.7))
	case 7: // candy cane on a rope
		c := stripe(v(0.9, 0.08, 0.12))
		m.add(wood, 0, limb(v(-3, 0, 0), v(3, 0, 0), 0.7, 0.7))
		m.add(rope, 0, limb(v(0.4, 0, 0), v(2, 0, 0), 1.3, 1.3))
		m.add(c, 0, limb(v(3, 0, 0.2), v(8.6, 0, 0.2), 0.65, 0.65))
		m.add(c, 0.2, limb(v(8.6, 0, 0.2), v(9.3, -1.8, 0.2), 0.65, 0.65))
		m.add(c, 0.2, limb(v(9.3, -1.8, 0.2), v(7.4, -2.6, 0.2), 0.65, 0.55))
	case 8: // sparking lights
		m.add(black, 0, box(v(-0.5, 0, 0), v(2.2, 0.8, 1), 0.3))
		m.add(greenP, 0, limb(v(1.5, 0, 0.2), v(7, 0, 0.2), 0.4, 0.4))
		bulbs(m, 7, func(i int) v3 {
			a := float64(i) * 2.1
			return v(1.8+float64(i)*0.9, 1.1*math.Cos(a), 0.3+1.1*math.Sin(a))
		}, 0.6)
	case 9: // minigun
		m.add(black, 0, box(v(-1.4, 0, 0.2), v(2.2, 1.3, 1.3), 0.4))
		m.add(gold, 0, limb(v(-1, -2, -0.6), v(1, -2, -0.6), 1.2, 1.2))
		for i := range 5 {
			a := float64(i) * 2 * math.Pi / 5
			m.add(steel, 0, limb(v(0.6, 1.05*math.Cos(a), 0.3+1.05*math.Sin(a)), v(8.4, 1.05*math.Cos(a), 0.3+1.05*math.Sin(a)), 0.42, 0.42))
		}
		m.add(redP, 0, limb(v(6.4, 0, 0.3), v(7, 0, 0.3), 1.6, 1.6))
	case 11:
		return bauble()
	case 12: // chainsaw
		m.add(orange, 0, box(v(-0.6, 0, 0.4), v(2.5, 1.4, 1.6), 0.5))
		m.add(black, 0, limb(v(-1.6, -1, 2.6), v(1.2, 1, 2.6), 0.4, 0.4))
		m.add(steel, 0, box(v(5.8, 0, 0.2), v(4.2, 1.3, 0.35), 0.3))
		teeth := &mat{tex: func(p v3) v3 {
			if math.Sin(p.x*7) > 0 {
				return v(0.8, 0.8, 0.82)
			}
			return v(0.12, 0.12, 0.13)
		}}
		for _, sd := range []float64{-1, 1} {
			m.add(teeth, 0, limb(v(1.9, sd*1.35, 0.2), v(9.8, sd*1.2, 0.2), 0.36, 0.36))
		}
	case 13: // jackhammer
		m.add(yellow, 0, limb(v(-1.5, 0, 0.3), v(3.8, 0, 0.3), 1.5, 1.2))
		m.add(black, 0, limb(v(-2.4, -2.2, 0.3), v(-2.4, 2.2, 0.3), 0.5, 0.5))
		m.add(steel, 0, limb(v(3.8, 0, 0.3), v(9.4, 0, 0.3), 0.65, 0.25))
	case 14: // leaf blower
		m.add(greenP, 0, ell(v(-0.8, 0, 0.4), v(2.7, 1.8, 1.8)))
		m.add(black, 0, limb(v(1, 0, 0), v(8, 0, 0), 0.95, 1.3))
	case 1:
		m.add(gun, 0, box(v(1.5, 0, 0), v(2.8, 0.55, 0.8), 0.2))
		m.add(gun, 0, limb(v(4, 0, 0.2), v(8, 0, 0.2), 0.42, 0.38))
		m.add(gun, 0, box(v(1.6, 0, -1.5), v(0.5, 0.4, 1.1), 0.1))
		m.add(wood, 0, box(v(-2, 0, -0.3), v(1.5, 0.5, 0.75), 0.25))
	case 2:
		m.add(wood, 0, box(v(-2, 0, -0.4), v(2, 0.6, 0.9), 0.3))
		m.add(wood, 0, box(v(3.6, 0, -0.4), v(1.5, 0.85, 0.6), 0.3))
		m.add(steel, 0, limb(v(0, -0.5, 0.4), v(7.6, -0.5, 0.4), 0.6, 0.6))
		m.add(steel, 0, limb(v(0, 0.5, 0.4), v(7.6, 0.5, 0.4), 0.6, 0.6))
	case 3:
		pilot := &mat{col: v(1, 0.6, 0.2), glow: v(1, 0.45, 0.1)}
		m.add(redP, 0.1, limb(v(-3, 0, 0.3), v(0.6, 0, 0.3), 1.45, 1.45))
		m.add(steel, 0, limb(v(1, 0, 0.3), v(6.4, 0, 0.3), 0.5, 0.5))
		m.add(gold, 0, limb(v(6.4, 0, 0.3), v(7.6, 0, 0.3), 0.6, 1))
		m.add(pilot, 0, ball(v(8, 0, -0.5), 0.45))
	case 4:
		stripe := &mat{tex: func(p v3) v3 {
			if math.Sin((p.x+p.z+p.y)*2) > 0 {
				return v(0.85, 0.1, 0.15)
			}
			return v(0.95, 0.93, 0.9)
		}}
		m.add(stripe, 0, limb(v(-3, 0, 0.8), v(5.4, 0, 0.8), 1.3, 1.3))
		m.add(black, 0, ball(v(6.3, 0, 0.8), 0.95))
		m.add(gold, 0, ring(v(0, 0, 0.8), 1.2, 1, 0.35))
	case 10: // the shovel
		m.add(wood, 0, limb(v(-4.5, 0, 0.2), v(5, 0, 0.2), 0.5, 0.5))
		m.add(wood, 0, limb(v(-4.5, -1.1, 0.2), v(-4.5, 1.1, 0.2), 0.5, 0.5))
		m.add(steel, 0.2, box(v(7, 0, 0.1), v(2.4, 1.9, 0.35), 0.3))
	}
	return m
}

func firework() *model {
	m := &model{top: 8}
	m.add(&mat{tex: func(p v3) v3 {
		if math.Sin(p.x*3+p.z*2) > 0 {
			return v(0.15, 0.3, 0.9)
		}
		return v(0.98, 0.85, 0.25)
	}}, 0, limb(v(-1.5, 0, 1), v(2, 0, 1), 1.1, 1.1))
	m.add(redP, 0, limb(v(2.6, 0, 1), v(4.6, 0, 1), 1.1, 0.1))
	m.add(wood, 0, limb(v(-7, 0.6, 1), v(1, 0.6, 1), 0.25, 0.25))
	return m
}

func bauble() *model {
	m := &model{top: 9}
	m.add(&mat{tex: func(p v3) v3 {
		if math.Abs(p.z-2.4+0.5*math.Sin(math.Atan2(p.y, p.x)*6)) < 0.5 {
			return v(0.98, 0.85, 0.35)
		}
		return v(0.85, 0.06, 0.12)
	}}, 0, ball(v(0, 0, 2.4), 2.3))
	m.add(gold, 0, limb(v(0, 0, 4.7), v(0, 0, 5.2), 0.75, 0.75))
	m.add(gold, 0, at(v(0, 0, 6.4), 0, math.Pi/2, ring(v(0, 0, 0), 0.7, 1, 0.22)))
	return m
}

func cane() *model {
	st := &mat{tex: func(p v3) v3 {
		if math.Sin((p.z+p.x+p.y)*3.2) > 0 {
			return v(0.9, 0.08, 0.12)
		}
		return v(0.97, 0.97, 0.97)
	}}
	m := &model{top: 13}
	m.add(st, 0, limb(v(1.2, 0, 1), v(1.2, 0, 7.5), 0.75, 0.75))
	m.add(st, 0.2, limb(v(1.2, 0, 7.5), v(0, 0, 9), 0.75, 0.75))
	m.add(st, 0.2, limb(v(0, 0, 9), v(-1.5, 0, 8.8), 0.75, 0.75))
	m.add(st, 0.2, limb(v(-1.5, 0, 8.8), v(-2, 0, 7.4), 0.75, 0.7))
	return m
}

func chute() *model {
	m := &model{top: 24}
	m.add(&mat{tex: func(p v3) v3 {
		if math.Sin(math.Atan2(p.y, p.x)*5) > 0 {
			return v(0.85, 0.08, 0.12)
		}
		return v(0.96, 0.96, 0.98)
	}}, 0, func(p v3) float64 {
		q := p.sub(v(0, 0, 13))
		return math.Max(math.Abs(v(q.x, q.y, q.z*1.7).len()-6.5)-0.3, -q.z)
	})
	for i := range 6 {
		a := float64(i) * math.Pi / 3
		m.add(leather, 0, limb(v(math.Cos(a)*6.2, math.Sin(a)*6.2, 13.2), v(0, 0, 6), 0.18, 0.18))
	}
	return m
}

func sleigh(evil bool) *model {
	body, trim, run := v(0.75, 0.05, 0.08), gold, gold
	if evil {
		body, trim, run = v(0.1, 0.08, 0.12), steel, steel
	}
	paint := &mat{col: body}
	m := &model{top: 30}
	m.add(paint, 0.6, box(v(-3, 0, 6), v(9, 5, 2.8), 1.5))
	m.add(paint, 0.8, limb(v(-11, 0, 7), v(-13.5, 0, 12), 3.6, 2.4))
	m.add(paint, 0.8, limb(v(6, 0, 6), v(9.6, 0, 9.5), 3.2, 1.6))
	m.add(trim, 0.1, box(v(-3, 0, 8.7), v(9.3, 5.3, 0.4), 0.3))
	for _, s := range []float64{-1, 1} {
		m.add(run, 0, limb(v(-13, s*4, 1), v(9, s*4, 1), 0.55, 0.55))
		m.add(run, 0.2, limb(v(9, s*4, 1), v(13, s*4, 4.6), 0.55, 0.45))
		m.add(run, 0, limb(v(-7, s*4, 1), v(-7, s*4, 5), 0.4, 0.4))
		m.add(run, 0, limb(v(4, s*4, 1), v(4, s*4, 5), 0.4, 0.4))
	}
	if evil {
		k := krampus(0.2, 0.3, true)
		for _, p := range k.ps {
			f := p.f
			m.add(p.m, p.k, func(q v3) float64 { return f(q.sub(v(1, 0, 6))) })
		}
	} else {
		k := santa(0, 0, false, true)
		for _, p := range k.ps {
			f := p.f
			mt := p.m
			if mt == suit {
				mt = redP
			}
			m.add(mt, p.k, func(q v3) float64 { return f(q.sub(v(1.5, 0, 6))) })
		}
	}
	for i, p := range []v3{v(-8, -2, 9), v(-7, 2.4, 9), v(-4, -0.5, 9.4), v(-9, 0.5, 12)} {
		g := gift(i%3, false)
		if evil {
			m.add(redP, 0, limb(p.add(v(0, -1, 0)), p.add(v(0, -1, 4)), 0.8, 0.8))
			m.add(redP, 0, limb(p.add(v(0, 0.8, 0)), p.add(v(0, 0.8, 4)), 0.8, 0.8))
			continue
		}
		for _, q := range g.ps {
			f := q.f
			m.add(q.m, q.k, func(x v3) float64 { return f(rotZ(x.sub(p), float64(i))) })
		}
	}
	return m
}

func deer(ph float64, evil bool) *model {
	coat := &mat{col: v(0.42, 0.26, 0.15), bump: 0.4, freq: 1.4}
	noseM := &mat{col: v(1, 0.15, 0.1), glow: v(0.7, 0.05, 0.03)}
	if evil {
		coat = &mat{col: v(0.12, 0.1, 0.13), bump: 0.7, freq: 1.4}
	}
	m := &model{top: 26}
	s, _ := swing(ph)
	m.add(coat, 0.6, limb(v(-4.5, 0, 8), v(3.5, 0, 8.6), 2.2, 2.1))
	m.add(coat, 0.6, limb(v(3.8, 0, 9), v(6.2, 0, 13), 1.6, 1.2))
	m.add(coat, 0.4, limb(v(6.2, 0, 13.4), v(9.4, 0, 12.6), 1.45, 0.9))
	m.add(noseM, 0, ball(v(10.2, 0, 12.6), 0.65))
	m.add(redP, 0, at(v(4.6, 0, 10.4), 0, 0.6, ring(v(0, 0, 0), 1.7, 1, 0.4)))
	for i, l := range []v3{v(3, -1.2, 0), v(3, 1.2, 0), v(-4, -1.2, 0), v(-4, 1.2, 0)} {
		k := s * 3
		if i == 1 || i == 2 {
			k = -k
		}
		kn := v(l.x+k*0.6+0.4, l.y, 4.4)
		m.add(coat, 0.3, limb(v(l.x, l.y, 7.4), kn, 1, 0.6))
		m.add(coat, 0.1, limb(kn, v(l.x+k, l.y, 1), 0.6, 0.5))
	}
	for _, sd := range []float64{-1, 1} {
		a, b := v(5.6, sd*0.7, 14.4), v(3.6, sd*2.8, 18)
		m.add(horn, 0.1, limb(a, b, 0.42, 0.35))
		m.add(horn, 0.1, limb(b, v(5.8, sd*3.8, 20.6), 0.35, 0.15))
		m.add(horn, 0.1, limb(mix(a, b, 0.5), v(6.8, sd*2, 17.6), 0.32, 0.12))
		m.add(coat, 0.1, limb(v(5.6, sd*1.1, 13.9), v(4.6, sd*2.8, 14.4), 0.5, 0.2))
		if evil {
			m.add(eyeRed, 0, ball(v(7.4, sd*1.1, 13.8), 0.4))
		} else {
			m.add(black, 0, ball(v(7.4, sd*1.1, 13.8), 0.35))
		}
	}
	return m
}

func ghost() *model {
	g := &mat{col: v(0.75, 0.92, 1), glow: v(0.16, 0.3, 0.38), bump: 0.3, freq: 0.8}
	m := &model{top: 24}
	m.add(g, 1, func(p v3) float64 {
		r := 3.4 + 0.9*smooth(9, 3, p.z) + 0.5*math.Sin(math.Atan2(p.y, p.x)*6)*smooth(8, 3, p.z)
		return math.Max(math.Hypot(p.x, p.y)-r, math.Max(3.5-p.z, p.z-10)) * 0.75
	})
	m.add(g, 1, ball(v(0, 0, 10.5), 3.4))
	for _, s := range []float64{-1, 1} {
		m.add(black, 0, ell(v(s*1.3, 3, 11), v(0.7, 0.7, 1)))
	}
	m.add(black, 0, ell(v(0, 3.3, 8.8), v(0.8, 0.6, 1.1)))
	m.add(fur, 0.1, ring(v(0, 0, 12.6), 2.8, 1, 0.7))
	m.add(suit, 0.2, limb(v(0, 0, 13), v(1.5, 0, 16.4), 2.5, 1.1))
	m.add(suit, 0.2, limb(v(1.5, 0, 16.4), v(4.4, 0, 15), 1, 0.5))
	m.add(fur, 0, ball(v(4.9, 0, 14.3), 1.1))
	return m
}

func flagpole() *model {
	m := &model{top: 24}
	m.add(bone, 0, limb(v(0, 0, 0), v(0, 0, 18), 0.45, 0.4))
	m.add(bone, 0, ball(v(0, 0, 19), 1.5))
	m.add(suit, 0, func(p v3) float64 {
		return box(v(4.2, 0.9*math.Sin(p.x*0.8), 14.4), v(4, 0.3, 2.6), 0.1)(p) * 0.7
	})
	return m
}

// ---------------- pieces ----------------

func gibs() map[string]*model {
	g := map[string]*model{}
	mk := func(n string) *model { g[n] = &model{top: 12}; return g[n] }
	stump := func(m *model, at, dir v3) {
		m.add(flesh, 0.2, ball(at, 1.0))
		m.add(bone, 0, limb(at, at.add(dir.mul(1.7)), 0.42, 0.36))
	}
	for i, h := range []*mat{hide, hideD, {col: v(0.55, 0.62, 0.42)}} {
		m := mk([]string{"arm0", "arm1", "arm2"}[i])
		m.add(h, 0.3, limb(v(-2.5, 0, 1.2), v(0.4, 1, 1.2), 1.1, 0.9))
		m.add(h, 0.3, limb(v(0.4, 1, 1.2), v(3, -0.4, 1), 0.9, 0.7))
		for j := -1.0; j <= 1; j++ {
			m.add(claw, 0, limb(v(3, -0.4, 1), v(4.5, -0.6+j*0.8, 0.8), 0.33, 0.1))
		}
		stump(m, v(-3, -0.2, 1.2), v(-1, -0.2, 0.1))
	}
	m := mk("leg0")
	m.add(hide, 0.3, limb(v(-3, 0, 1.4), v(1, 0.8, 1.2), 1.5, 1))
	m.add(hideD, 0.3, limb(v(1, 0.8, 1.2), v(4, -0.6, 1), 0.9, 0.7))
	m.add(black, 0, ball(v(4.6, -0.8, 1), 0.9))
	stump(m, v(-3.8, 0, 1.4), v(-1, 0, 0.1))
	m = mk("boot")
	m.add(leather, 0, limb(v(0, 0, 1.2), v(2, 0, 1.1), 1.3, 1.1))
	m.add(leather, 0.2, limb(v(0, 0, 1.2), v(-1.4, 0, 2.4), 1.2, 1.2))
	m.add(fur, 0.1, ball(v(-1.7, 0, 2.8), 1.35))
	stump(m, v(-2.3, 0, 3.4), v(-0.6, 0, 0.7))
	m = mk("ribs")
	for i := range 5 {
		x := float64(i)*1.3 - 2.6
		m.add(bone, 0, at(v(x, 0, 1.6), 0, math.Pi/2, ring(v(0, 0, 0), 2.1-math.Abs(x)*0.2, 1, 0.32)))
	}
	m.add(bone, 0.1, limb(v(-3.6, 0, 3.4), v(3.4, 0, 3.4), 0.6, 0.5))
	m.add(flesh, 0.6, ell(v(0.2, 0, 1), v(3, 1.6, 1)))
	m = mk("guts")
	last := v(-3.5, 0, 0.9)
	for i := 1; i <= 14; i++ {
		t := float64(i) / 14
		p := v(-3.5+7*t, 1.9*math.Sin(t*13), 0.9+0.5*math.Sin(t*9))
		m.add(meat, 0.15, limb(last, p, 0.8, 0.8))
		last = p
	}
	m = mk("heart")
	m.add(flesh, 0.4, ball(v(0, 0.6, 1.4), 1.3))
	m.add(flesh, 0.4, ball(v(0, -0.6, 1.3), 1.2))
	m.add(meat, 0.2, limb(v(-0.8, 0, 1.6), v(-2, 0.6, 2.2), 0.55, 0.4))
	m = mk("meat0")
	m.add(meat, 0.6, ell(v(0, 0, 1), v(2.3, 1.5, 1.2)))
	m.add(flesh, 0.6, ell(v(1.2, 0.7, 1), v(1.4, 1.2, 1)))
	m = mk("meat1")
	m.add(flesh, 0.6, ell(v(0, 0, 1), v(1.6, 1.4, 1.1)))
	m.add(bone, 0, limb(v(-0.4, 0, 1.1), v(2.4, 0.4, 1.5), 0.45, 0.4))
	m = mk("bone")
	m.add(bone, 0.3, limb(v(-2.4, 0, 0.8), v(2.4, 0, 0.8), 0.5, 0.5))
	for _, s := range []float64{-1, 1} {
		m.add(bone, 0.2, ball(v(s*2.6, 0.5, 0.8), 0.7))
		m.add(bone, 0.2, ball(v(s*2.6, -0.5, 0.8), 0.7))
	}
	m = mk("eye")
	m.add(white, 0, ball(v(0, 0, 1), 1.1))
	m.add(greenP, 0, ball(v(0.4, 0.55, 1.45), 0.5))
	m.add(black, 0, ball(v(0.5, 0.75, 1.65), 0.3))
	m.add(flesh, 0.1, limb(v(-0.8, -0.4, 0.8), v(-3, -0.8, 0.4), 0.35, 0.15))
	heads := func(n string, src *model, zmin float64, c v3) {
		m := mk(n)
		m.top = 16
		for _, p := range src.ps {
			f := p.f
			m.add(p.m, p.k, func(q v3) float64 {
				r := q.add(c)
				return math.Max(f(r), zmin-r.z)
			})
		}
		m.add(flesh, 0, ell(v(0, 0, zmin-c.z), v(1.5, 1.5, 0.7)))
	}
	heads("head0", krampus(0, 0, false), 8.9, v(2.8, 0, 8.6))
	heads("head1", elf(0, 0), 7.1, v(1.6, 0, 6.8))
	heads("headS", santa(0, 0, false, false), 8.2, v(0.7, 0, 7.8))
	ice := &mat{tex: func(p v3) v3 { return mix(v(0.25, 0.45, 0.62), v(0.75, 0.93, 1), fbm(p)) }, bump: 0.8, freq: 0.8}
	m = mk("ice0")
	m.add(ice, 0.2, at(v(0, 0, 1.2), 0.5, 0.4, box(v(0, 0, 0), v(2.1, 1.5, 1.2), 0.3)))
	m = mk("ice1")
	m.add(ice, 0.2, limb(v(-2, 0, 0.8), v(2.6, 0.4, 1.2), 1.1, 0.1))
	m = mk("snowball")
	m.add(&mat{col: v(0.92, 0.95, 1), bump: 0.8, freq: 0.9}, 0, ell(v(0, 0, 1.2), v(1.8, 1.6, 1.4)))
	m = mk("splinter")
	m.add(&mat{tex: plank}, 0, at(v(0, 0, 0.6), 0, 0.12, box(v(0, 0, 0), v(3.4, 0.7, 0.35), 0.1)))
	m = mk("stone")
	m.add(&mat{col: v(0.38, 0.39, 0.44), bump: 0.9, freq: 0.8}, 0, box(v(0, 0, 0.9), v(1.5, 1.2, 1), 0.4))
	return g
}
