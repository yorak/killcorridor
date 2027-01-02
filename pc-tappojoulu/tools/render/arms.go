package main

import "math"

// What the Santas hold: weapons lie along +x, grip at the origin, z = 0 is the hand.

type xy = [2]float64

var (
	blued = &mat{tex: func(p v3) v3 { // worn bare at the edges
		c := mix(v(0.13, 0.145, 0.18), v(0.21, 0.23, 0.27), fbm(v(p.x*0.5, p.y*3, p.z*3)))
		return mix(c, v(0.5, 0.52, 0.56), 0.5*smooth(0.74, 0.86, noise(v(p.x*0.9, p.y*2.6, p.z*2.6))))
	}}
	bright = &mat{tex: func(p v3) v3 {
		return mix(v(0.46, 0.49, 0.54), v(0.76, 0.79, 0.84), fbm(v(p.x*0.35, p.y*4, p.z*4)))
	}}
	brass  = &mat{tex: func(p v3) v3 { return mix(v(0.6, 0.4, 0.12), v(0.98, 0.76, 0.32), fbm(p.mul(1.1))) }}
	walnut = &mat{tex: func(p v3) v3 {
		g := fbm(v(p.x*0.45, p.y*2.4, p.z*2.4+0.5*math.Sin(p.x*0.7)))
		return mix(v(0.26, 0.11, 0.045), v(0.66, 0.35, 0.15), smooth(0.25, 0.75, g))
	}}
	ash     = &mat{tex: func(p v3) v3 { return mix(v(0.6, 0.4, 0.2), v(0.87, 0.67, 0.4), fbm(v(p.x*0.3, p.y*3, p.z*3))) }}
	rubber  = &mat{col: v(0.09, 0.09, 0.1)}
	redE    = enamel(v(0.76, 0.05, 0.07))
	yellowE = enamel(v(0.96, 0.66, 0.06))
	orangeE = enamel(v(0.95, 0.33, 0.04))
	greenE  = enamel(v(0.07, 0.42, 0.17))
	whiteE  = enamel(v(0.88, 0.92, 0.95))
)

// enamel is paint with a few chips off.
func enamel(c v3) *mat {
	return &mat{tex: func(p v3) v3 {
		return mix(c.mul(0.86+0.22*noise(p.mul(0.8))), v(0.3, 0.31, 0.34), 0.7*smooth(0.86, 0.9, noise(p.mul(1.9))))
	}}
}

func candy(k float64) *mat {
	return &mat{tex: func(p v3) v3 {
		if math.Sin((p.x+(p.y+p.z)*0.8)*k) > 0 {
			return v(0.88, 0.06, 0.1)
		}
		return v(0.97, 0.95, 0.92)
	}}
}

func weapon(k int) *model {
	m := &model{top: 14}
	guard := func(x float64) { // and the trigger
		m.add(blued, 0, at(v(x, 0, -0.9), 0, 0, func(p v3) float64 { return math.Hypot(math.Hypot(p.x, p.z)-0.85, p.y) - 0.2 }))
		m.add(brass, 0, limb(v(x, 0, -0.4), v(x+0.2, 0, -1.2), 0.18, 0.15))
	}
	switch k {
	case 0: // a revolver from the old country
		m.add(walnut, 0, side(0.62, 0.3, xy{-0.9, 0.5}, xy{0.9, 0.3}, xy{0.2, -1.4}, xy{-0.5, -3.4}, xy{-2.2, -3}, xy{-1.5, -1.2}))
		m.add(blued, 0, side(0.55, 0.15, xy{-1, 1.6}, xy{3.8, 1.6}, xy{3.8, -0.2}, xy{0.6, -0.3}, xy{-0.9, 0.3}))
		m.add(bright, 0, tube(1, 3.3, 0, 0.7, 1.12))
		for i := range 6 {
			a := float64(i) * math.Pi / 3
			m.add(black, 0, tube(1.5, 3.4, 1.1*math.Cos(a), 0.7+1.1*math.Sin(a), 0.22))
		}
		m.add(blued, 0, tube(3.6, 8, 0, 1, 0.62))
		m.add(blued, 0, side(0.22, 0.05, xy{3.6, 1.2}, xy{7.9, 1.2}, xy{7.9, 2.1}, xy{7.2, 1.8}, xy{3.6, 1.8}))
		m.add(brass, 0, tube(7.6, 8.1, 0, 1, 0.75))
		m.add(blued, 0, side(0.25, 0.1, xy{-0.8, 1.2}, xy{-0.2, 1.4}, xy{-0.9, 2.7}, xy{-1.7, 2.6}))
		guard(1.2)
	case 1: // rifle
		m.add(walnut, 0, side(0.6, 0.3, xy{-1.2, 0.9}, xy{-7.2, 0.4}, xy{-7.4, -2.2}, xy{-1.2, -0.3}))
		m.add(rubber, 0, side(0.65, 0.2, xy{-7.1, 0.6}, xy{-7.8, 0.5}, xy{-8, -2.4}, xy{-7.3, -2.4}))
		m.add(blued, 0, side(0.75, 0.2, xy{-1.5, 1.2}, xy{4, 1.2}, xy{4, -0.4}, xy{-1.5, -0.4}))
		m.add(walnut, 0, side(0.5, 0.25, xy{-0.8, -0.2}, xy{0.5, -0.2}, xy{-0.3, -2.7}, xy{-1.6, -2.5}))
		m.add(blued, 0, side(0.45, 0.15, xy{1.9, -0.2}, xy{3.6, -0.2}, xy{4.2, -2.2}, xy{5.3, -4}, xy{3.8, -4.7}, xy{2.6, -2.6}))
		m.add(walnut, 0, side(0.8, 0.35, xy{4, 1}, xy{7.4, 0.9}, xy{7.4, -0.3}, xy{4, -0.6}))
		m.add(blued, 0, tube(4, 11, 0, 0.7, 0.36))
		m.add(blued, 0, tube(4, 8.6, 0, 1.5, 0.3))
		m.add(blued, 0, side(0.2, 0.05, xy{9.4, 0.7}, xy{10.2, 0.7}, xy{10, 2.3}, xy{9.6, 2.3}))
		m.add(bright, 0, tube(10.7, 11.9, 0, 0.7, 0.52))
		m.add(brass, 0, box(v(1.4, 0.75, 0.7), v(1, 0.12, 0.25), 0.05))
		guard(1)
	case 2: // sawn-off
		m.add(walnut, 0, side(0.7, 0.35, xy{-0.4, 1.1}, xy{-2.6, 0.6}, xy{-5.2, -1.6}, xy{-4.6, -3.2}, xy{-3.2, -2.8}, xy{-1.6, -0.9}, xy{-0.2, -0.5}))
		m.add(bright, 0, side(0.95, 0.2, xy{-0.7, 1.3}, xy{2.2, 1.4}, xy{2.2, -0.6}, xy{-0.4, -0.6}))
		for _, s := range []float64{-1, 1} {
			m.add(blued, 0, tube(2, 10.4, s*0.68, 0.75, 0.68))
			m.add(black, 0, tube(10.1, 10.45, s*0.68, 0.75, 0.42))
			m.add(brass, 0, limb(v(-0.5, s*0.6, 1.2), v(-1.1, s*0.6, 2.2), 0.28, 0.2))
		}
		m.add(brass, 0, tube(9.7, 10.2, 0.68, 0.75, 0.8))
		m.add(brass, 0, tube(9.7, 10.2, -0.68, 0.75, 0.8))
		m.add(walnut, 0, side(1, 0.4, xy{2.6, 0.6}, xy{6.8, 0.5}, xy{6.4, -0.6}, xy{2.8, -0.9}))
		guard(0.8)
	case 3: // flamethrower
		m.add(redE, 0, tube(-4.4, 0.2, 0, -0.6, 1.5))
		m.add(redE, 0.2, ell(v(-4.4, 0, -0.6), v(0.8, 1.5, 1.5)))
		m.add(brass, 0, tube(-3.6, -3.1, 0, -0.6, 1.62))
		m.add(brass, 0, tube(-1, -0.5, 0, -0.6, 1.62))
		m.add(rubber, 0, limb(v(0.2, 0, -0.8), v(2.2, 0, -1.2), 0.32, 0.32))
		m.add(rubber, 0, limb(v(2.2, 0, -1.2), v(3.4, 0, 0.4), 0.32, 0.32))
		m.add(blued, 0, side(0.6, 0.2, xy{-2.8, 1.8}, xy{4.2, 1.6}, xy{4.2, 0.4}, xy{-2.8, 0.9}))
		m.add(bright, 0, tube(4, 9, 0, 1, 0.42))
		perf := &mat{tex: func(p v3) v3 {
			if math.Sin(p.x*5) > 0.35 && math.Sin(math.Atan2(p.z-1, p.y)*5) > 0 {
				return v(0.05, 0.05, 0.06)
			}
			return v(0.55, 0.42, 0.3)
		}}
		m.add(perf, 0, tube(6.2, 10.2, 0, 1, 0.95))
		m.add(blued, 0, cone(10.2, 11.2, 0, 1, 0.9, 1.25))
		m.add(&mat{col: v(1, 0.6, 0.2), glow: v(1, 0.45, 0.1)}, 0, ell(v(11.4, 0, -0.1), v(0.9, 0.4, 0.45)))
		m.add(walnut, 0, side(0.45, 0.2, xy{0.4, 0.8}, xy{1.5, 0.8}, xy{0.9, -1.8}, xy{-0.2, -1.8}))
	case 4: // rockets
		m.add(greenE, 0, tube(-5, 7, 0, 1.4, 1.35))
		m.add(blued, 0, cone(-7, -5, 0, 1.4, 2, 1.35))
		m.add(brass, 0, tube(6.6, 7.4, 0, 1.4, 1.65))
		m.add(brass, 0, tube(-5.3, -4.7, 0, 1.4, 1.6))
		m.add(candy(2.6), 0, tube(7, 8.6, 0, 1.4, 1.1))
		m.add(redE, 0, cone(8.6, 11, 0, 1.4, 1.35, 0.1))
		m.add(blued, 0, box(v(1.6, -1, 3), v(1.3, 0.3, 0.7), 0.1))
		m.add(&mat{col: v(0.3, 0.8, 1), glow: v(0.05, 0.2, 0.3)}, 0, box(v(2.95, -1, 3), v(0.1, 0.25, 0.5), 0.02))
		m.add(walnut, 0, side(0.45, 0.2, xy{-0.5, 0.2}, xy{0.8, 0.2}, xy{0.2, -2.4}, xy{-1.1, -2.4}))
		m.add(walnut, 0, side(0.45, 0.2, xy{3.4, 0.2}, xy{4.6, 0.2}, xy{4.4, -2}, xy{3.4, -2}))
	case 5: // nail gun
		m.add(yellowE, 0, side(1.05, 0.4, xy{-1.6, 2}, xy{3.6, 2.2}, xy{4.4, 1.2}, xy{3.8, -0.1}, xy{-1.4, 0}))
		m.add(rubber, 0, side(0.6, 0.25, xy{-1.3, 0.3}, xy{0.3, 0.2}, xy{-0.4, -2.9}, xy{-2.1, -2.8}))
		m.add(rubber, 0, side(1.1, 0.2, xy{-2, 1.9}, xy{-1.2, 2.1}, xy{-1.1, 0}, xy{-1.8, 0.1}))
		m.add(blued, 0, tube(4, 6.6, 0, 0.8, 0.75))
		m.add(bright, 0, tube(6.6, 8, 0, 0.8, 0.4))
		m.add(bright, 0, side(0.42, 0.1, xy{4.6, 0.2}, xy{6.2, 0.2}, xy{2, -3.6}, xy{0.4, -3.2}))
		for i := range 5 {
			f := float64(i) * 0.9
			m.add(brass, 0, limb(v(5.4-f, -0.55, -0.4-f*0.85), v(5.4-f, 0.55, -0.4-f*0.85), 0.2, 0.2))
		}
		m.add(blued, 0, side(1.15, 0.1, xy{0.4, 1.5}, xy{2.6, 1.6}, xy{2.6, 1}, xy{0.4, 0.9}))
	case 6: // freezer
		frost := &mat{col: v(0.5, 0.86, 1), glow: v(0.12, 0.42, 0.6)}
		m.add(whiteE, 0, tube(-4.6, 1, 0, 0.6, 1.7))
		m.add(whiteE, 0.2, ell(v(-4.6, 0, 0.6), v(1, 1.7, 1.7)))
		m.add(greenE, 0, tube(-3.2, -2.4, 0, 0.6, 1.8))
		m.add(blued, 0, tube(0.8, 2, 0, 0.6, 1.2))
		m.add(frost, 0, tube(2, 6, 0, 0.6, 0.55))
		for i := range 5 {
			m.add(bright, 0, tube(2.2+float64(i)*0.8, 2.6+float64(i)*0.8, 0, 0.6, 0.95))
		}
		m.add(blued, 0, cone(6, 9, 0, 0.6, 0.7, 2))
		m.add(frost, 0, tube(8.7, 9.1, 0, 0.6, 1.6))
		m.add(rubber, 0, side(0.5, 0.25, xy{-0.8, -0.6}, xy{0.6, -0.6}, xy{0, -3}, xy{-1.4, -3}))
	case 7: // spark lights
		m.add(blued, 0, side(1.2, 0.25, xy{-4, 1.5}, xy{0.6, 1.5}, xy{0.6, -1}, xy{-4, -1}))
		m.add(yellowE, 0, side(1.28, 0.1, xy{-3, 0.9}, xy{-1.4, 0.9}, xy{-1.4, -0.4}, xy{-3, -0.4}))
		m.add(brass, 0, tube(-3.4, -2.8, -0.6, 2, 0.4))
		m.add(brass, 0, tube(-1.6, -1, 0.6, 2, 0.4))
		m.add(rubber, 0, side(0.5, 0.25, xy{-0.8, -0.8}, xy{0.4, -0.8}, xy{-0.2, -3}, xy{-1.4, -3}))
		m.add(greenE, 0, tube(0.5, 8.4, 0, 0.4, 0.42))
		m.add(brass, 0, tube(8.2, 8.8, 0, 0.4, 0.9))
		m.add(&mat{col: v(0.7, 0.9, 1), glow: v(0.4, 0.7, 1)}, 0, ball(v(9.5, 0, 0.4), 0.8))
		bulbs(m, 9, func(i int) v3 {
			a := float64(i) * 2.1
			return v(1.4+float64(i)*0.75, 0.95*math.Cos(a), 0.4+0.95*math.Sin(a))
		}, 0.5)
	case 8: // minigun
		m.add(blued, 0, tube(-3.6, 1, 0, 0.8, 1.75))
		m.add(bright, 0, tube(-4, -3.5, 0, 0.8, 1.3))
		m.add(brass, 0, tube(-1.4, -0.8, 0, 0.8, 1.88))
		m.add(greenE, 0, at(v(-1.4, 0, -2.1), math.Pi/2, 0, tube(-1.5, 1.5, 0, 0, 1.6)))
		m.add(rubber, 0, limb(v(-2.8, 0, 3.6), v(0, 0, 3.6), 0.42, 0.42))
		m.add(blued, 0, limb(v(-2.8, 0, 3.4), v(-2.8, 0, 2.2), 0.3, 0.3))
		m.add(blued, 0, limb(v(0, 0, 3.4), v(0, 0, 2.2), 0.3, 0.3))
		for i := range 6 {
			a := float64(i) * math.Pi / 3
			m.add(bright, 0, tube(0.8, 10.2, 1.05*math.Cos(a), 0.8+1.05*math.Sin(a), 0.4))
		}
		m.add(blued, 0, tube(4.6, 5.3, 0, 0.8, 1.7))
		m.add(blued, 0, tube(8.8, 9.5, 0, 0.8, 1.7))
	case 9: // saw blades
		m.add(orangeE, 0, side(1.3, 0.35, xy{-3.6, 1.6}, xy{2.6, 1.8}, xy{3.4, 0.6}, xy{2.4, -0.8}, xy{-3.4, -0.8}))
		m.add(rubber, 0, side(0.5, 0.25, xy{-1.6, -0.6}, xy{-0.2, -0.6}, xy{-0.8, -3}, xy{-2.2, -3}))
		for i := range 3 { // spare ones
			m.add(bright, 0, at(v(-2.4+float64(i)*0.9, 0, 2.3), 0, math.Pi/2, plate(0, 0.14, 0.03, gearWheel(1.9, 12)...)))
		}
		for _, s := range []float64{-1, 1} {
			m.add(blued, 0, limb(v(2.4, s*1.1, 0.4), v(7, s*0.5, 0.3), 0.4, 0.3))
		}
		m.add(bright, 0, at(v(8, 0, 0.9), 0, 0, plate(0, 0.2, 0.04, gearWheel(3.6, 14)...)))
		m.add(redE, 0, at(v(8, 0, 0.9), 0, 0, plate(0, 0.34, 0.1, gearWheel(1.5, 30)...)))
	case 10: // candy railgun
		c := candy(1.7)
		for _, s := range []float64{-1, 1} {
			m.add(c, 0, box(v(6.6, s*0.85, 0.9), v(6.8, 0.38, 0.7), 0.2))
		}
		m.add(&mat{col: v(1, 0.5, 0.7), glow: v(0.95, 0.2, 0.45)}, 0, tube(0.6, 13, 0, 0.9, 0.3))
		for i := range 4 {
			x := 2 + float64(i)*2.9
			m.add(blued, 0, box(v(x, 0, 0.9), v(0.45, 1.6, 1.15), 0.2))
			m.add(&mat{col: v(1, 0.6, 0.8), glow: v(0.8, 0.15, 0.35)}, 0, box(v(x, 0, 2), v(0.25, 0.9, 0.2), 0.05))
		}
		m.add(whiteE, 0, side(1.3, 0.4, xy{-4.6, 2}, xy{0.6, 2.2}, xy{0.8, -0.6}, xy{-4.4, -0.9}))
		m.add(redE, 0, side(1.36, 0.1, xy{-3.6, 1.3}, xy{-0.4, 1.4}, xy{-0.4, 0.5}, xy{-3.6, 0.4}))
		m.add(rubber, 0, side(0.5, 0.25, xy{-1, -0.6}, xy{0.3, -0.6}, xy{-0.3, -3}, xy{-1.6, -3}))
	case 11: // gingerbread oven
		m.add(blued, 0, side(2.5, 0.5, xy{-4.6, 3.2}, xy{4.4, 3.2}, xy{4.4, -1.6}, xy{-4.6, -1.6}))
		m.add(redE, 0, side(2.65, 0.3, xy{-4, 2.8}, xy{1.4, 2.8}, xy{1.4, -1.1}, xy{-4, -1.1}))
		m.add(embers, 0, box(v(4.5, 0, 0.9), v(0.3, 1.9, 1.5), 0.1))
		m.add(brass, 0, box(v(4.8, 0, 2.7), v(0.3, 2.3, 0.25), 0.1))
		m.add(blued, 0, box(v(6.6, 0, -1), v(2, 2.1, 0.25), 0.1)) // the door is open
		for i := range 2 {                                        // and the next ones are getting up
			y := 2*float64(i) - 1
			m.add(dough, 0.2, ball(v(6, y, 1.9), 0.85))
			m.add(dough, 0.2, limb(v(5.8, y, 1), v(5.6, y, -0.4), 0.75, 0.6))
			m.add(icing, 0, ball(v(6.7, y-0.3, 2.1), 0.22))
			m.add(icing, 0, ball(v(6.7, y+0.3, 2.1), 0.22))
		}
		m.add(blued, 0, limb(v(-2.6, 0, 3), v(-2.6, 0, 5.4), 0.8, 0.8)) // a stovepipe
		m.add(blued, 0, limb(v(-2.6, 0, 5.4), v(-4.4, 0, 5.8), 0.8, 0.9))
		for i := range 3 {
			m.add(brass, 0, ball(v(-3+float64(i)*1.7, -2.7, 2.3), 0.4))
		}
		m.add(rubber, 0, side(0.5, 0.25, xy{-1.4, -1.4}, xy{0, -1.4}, xy{-0.6, -3.6}, xy{-2, -3.6}))
	case 12: // black hole globe
		m.add(greenE, 0, tube(-4.4, 2.4, 0, 0.4, 1.5))
		m.add(brass, 0, tube(-4.8, -4.2, 0, 0.4, 1.7))
		m.add(brass, 0, cone(2, 4.4, 0, 0.6, 1.5, 2.5))
		m.add(rubber, 0, side(0.5, 0.25, xy{-1.4, -0.8}, xy{0, -0.8}, xy{-0.6, -3.2}, xy{-2, -3.2}))
		globeOn(m, v(7, 0, 0.9), 2.9)
	case 13: // the Big Festive Gun
		m.add(blued, 0, side(2.3, 0.6, xy{-5.6, 2.2}, xy{-3, 3.4}, xy{1.6, 3.2}, xy{2.6, 1.6}, xy{2.2, -1.2}, xy{-4.8, -1.4}))
		m.add(greenE, 0, side(2.45, 0.3, xy{-4.4, 2}, xy{0.8, 2.4}, xy{0.8, 0.4}, xy{-4.2, 0}))
		star := &mat{col: v(0.5, 1, 0.5), glow: v(0.2, 0.95, 0.25)}
		m.add(star, 0, ball(v(5.4, 0, 1), 2.1))
		for i := range 4 {
			a := float64(i)*math.Pi/2 + math.Pi/4
			y, z := math.Cos(a), math.Sin(a)
			m.add(brass, 0, limb(v(1.8, y*2, 1+z*2), v(5.6, y*3, 1+z*3), 0.7, 0.55))
			m.add(brass, 0, limb(v(5.6, y*3, 1+z*3), v(9.6, y*1.9, 1+z*1.9), 0.55, 0.25))
		}
		for i := range 3 {
			m.add(star, 0, box(v(-3.2+float64(i)*1.5, 0, 3.2), v(0.4, 1.2, 0.4), 0.1))
		}
		m.add(rubber, 0, side(0.55, 0.25, xy{-2, -1}, xy{-0.4, -1}, xy{-1, -3.4}, xy{-2.6, -3.4}))
	case 14:
		return teeth()
	case 15:
		return bauble()
	case 16: // a sock full of coal
		knit := &mat{bump: 0.5, freq: 2.2, tex: func(p v3) v3 {
			if math.Sin(p.x*1.9) > 0.1 {
				return v(0.8, 0.07, 0.1)
			}
			return v(0.95, 0.94, 0.9)
		}}
		m.add(fur, 0.2, tube(-1.6, 0.6, 0, 0.3, 1.25))
		m.add(knit, 0.3, limb(v(0.4, 0, 0.3), v(8.4, 0, 0.1), 0.9, 1.9))
		m.add(knit, 1, ell(v(10.6, 0, -0.4), v(2.7, 2.4, 2.5)))
		m.add(knit, 0.8, limb(v(10.8, 0.6, -0.4), v(11.6, 3.4, -0.3), 2, 1.4))
		for i := range 5 { // it has worn through
			a := float64(i) * 1.3
			m.add(black, 0, box(v(12.2+0.5*math.Cos(a), 1+1.6*math.Sin(a), 0.9+0.5*math.Sin(a*2)), v(0.8, 0.8, 0.8), 0.25))
		}
	case 17: // chainsaw
		m.add(orangeE, 0, side(1.35, 0.4, xy{-4, 1.6}, xy{-2.6, 2.4}, xy{1.8, 2.2}, xy{2.2, -1}, xy{-3.8, -1.2}))
		m.add(rubber, 0, side(1.45, 0.1, xy{-3.2, 0.9}, xy{-1.4, 1.2}, xy{-1.4, 0.2}, xy{-3.2, 0}))
		m.add(rubber, 0, limb(v(0.6, -1.4, 0.6), v(1, -1.2, 3.6), 0.38, 0.38))
		m.add(rubber, 0, limb(v(1, -1.2, 3.6), v(1, 1.2, 3.6), 0.38, 0.38))
		m.add(rubber, 0, limb(v(1, 1.2, 3.6), v(0.6, 1.4, 0.6), 0.38, 0.38))
		m.add(rubber, 0, side(0.45, 0.2, xy{-3.6, 1}, xy{-6.2, 1}, xy{-6.6, -1.4}, xy{-3.6, -1.1}, xy{-3.6, -0.5}, xy{-5.6, -0.6}, xy{-5.5, 0.3}, xy{-3.6, 0.3}))
		bar := func(g float64) func(v3) float64 {
			return side(0.24, 0.1, xy{2, 1.35 + g}, xy{10, 1.1 + g}, xy{11 + g, 0.7}, xy{11.3 + g, 0}, xy{11 + g, -0.7}, xy{10, -1.1 - g}, xy{2, -1.2 - g})
		}
		teeth := &mat{tex: func(p v3) v3 {
			if math.Sin(p.x*6) > 0 {
				return v(0.86, 0.87, 0.9)
			}
			return v(0.1, 0.1, 0.11)
		}}
		m.add(teeth, 0, func(p v3) float64 { p.y *= 0.8; return bar(0.42)(p) })
		m.add(bright, 0, func(p v3) float64 { p.y *= 0.55; return bar(-0.1)(p) })
	case 18: // jackhammer
		m.add(yellowE, 0, tube(-2.6, 3.4, 0, 0.3, 1.5))
		m.add(blued, 0, tube(-3.3, -2.5, 0, 0.3, 1.15))
		m.add(blued, 0, tube(0.4, 1, 0, 0.3, 1.62))
		m.add(blued, 0, cone(3.4, 5, 0, 0.3, 1.4, 0.8))
		for _, s := range []float64{-1, 1} {
			m.add(blued, 0, limb(v(-3, 0, 0.3), v(-3, s*2, 0.3), 0.35, 0.35))
			m.add(rubber, 0, limb(v(-3, s*2, 0.3), v(-3, s*3.6, 0.3), 0.55, 0.55))
			m.add(bright, 0, tube(-2.2, 3, s*1.1, 1.5, 0.3))
		}
		m.add(bright, 0, tube(5, 9.6, 0, 0.3, 0.5))
		m.add(bright, 0, side(0.55, 0.1, xy{9.2, 0.85}, xy{9.2, -0.25}, xy{11.6, 0.2}, xy{11.6, 0.4}))
	case 19: // leaf blower
		m.add(greenE, 0, side(1.6, 0.7, xy{-4, 1.4}, xy{-2.4, 2.4}, xy{0.6, 2}, xy{1.6, 0.6}, xy{0.6, -1.4}, xy{-3, -1.4}))
		m.add(blued, 0, at(v(-1.8, 1.55, 0.4), math.Pi/2, 0, tube(-0.1, 0.25, 0, 0, 1.2)))
		m.add(rubber, 0, side(0.4, 0.2, xy{-2.8, 2.2}, xy{-2.2, 3.8}, xy{0.6, 3.6}, xy{0.6, 3}, xy{-1.7, 3.1}, xy{-2, 2.2}))
		m.add(blued, 0, tube(1, 6, 0, 0.2, 0.95))
		m.add(orangeE, 0, tube(5.6, 6.2, 0, 0.2, 1.1))
		m.add(blued, 0, cone(6.2, 10.4, 0, 0.2, 0.9, 1.5))
	case 20: // candy sabre
		m.add(blued, 0, tube(-3, 1, 0, 0.3, 0.75))
		for i := range 3 {
			m.add(brass, 0, tube(-2.5+float64(i)*1.1, -2+float64(i)*1.1, 0, 0.3, 0.92))
		}
		c := *candy(1.9)
		c.glow = v(0.95, 0.22, 0.3)
		m.add(&c, 0, limb(v(1.2, 0, 0.3), v(13, 0, 0.3), 0.72, 0.66))
		pts := []v3{v(13, 0, 0.3), v(14.6, 0.7, 0.3), v(14.9, 2.2, 0.3), v(13.8, 3.2, 0.3), v(12.6, 2.8, 0.3)}
		for i := range 4 {
			m.add(&c, 0.1, limb(pts[i], pts[i+1], 0.66, 0.62))
		}
	}
	return m
}

// shovel: an ash shaft, a D-handle and a blade that has seen some gravel.
func shovel() *model {
	m := &model{top: 14}
	m.add(ash, 0, limb(v(-5.4, 0, 0.2), v(5, 0, 0.2), 0.42, 0.48))
	m.add(redE, 0, limb(v(-5.2, 0, 0.2), v(-6.6, -1.2, 0.2), 0.4, 0.36))
	m.add(redE, 0, limb(v(-5.2, 0, 0.2), v(-6.6, 1.2, 0.2), 0.4, 0.36))
	m.add(ash, 0, limb(v(-6.7, -1.3, 0.2), v(-6.7, 1.3, 0.2), 0.42, 0.42))
	m.add(blued, 0, cone(3.4, 6, 0, 0.2, 0.62, 0.72))
	blade := &mat{tex: func(p v3) v3 { // polished by digging towards the edge
		c := mix(v(0.34, 0.37, 0.42), v(0.86, 0.89, 0.94), smooth(6.5, 10.5, p.x+0.9*noise(p.mul(0.9))))
		return mix(c, v(0.38, 0.26, 0.17), 0.75*smooth(0.68, 0.8, noise(p.mul(1.3).add(v(3, 1, 0)))))
	}}
	f := plate(0, 0.16, 0.08, xy{5, -0.6}, xy{5.6, -2.1}, xy{8.6, -2.2}, xy{10.4, -1.5}, xy{11.7, 0}, xy{10.4, 1.5}, xy{8.6, 2.2}, xy{5.6, 2.1}, xy{5, 0.6})
	m.add(blade, 0, func(p v3) float64 { // dished
		p.z -= 0.2 + 0.16*p.y*p.y*smooth(5, 7, p.x) - 0.3*smooth(5, 11, p.x)
		return f(p) * 0.8
	})
	m.add(blued, 0.2, limb(v(5.4, 0, 0.35), v(8.2, 0, 0.1), 0.5, 0.15))
	return m
}

// turned is m with every point moved by the inverse of what is done to it.
func turned(m *model, top float64, back func(v3) v3) *model {
	o := &model{top: top}
	for _, p := range m.ps {
		f := p.f
		mt := p.m
		if t := mt.tex; t != nil {
			c := *mt
			c.tex = func(q v3) v3 { return t(back(q)) }
			mt = &c
		}
		o.add(mt, p.k, func(q v3) float64 { return f(back(q)) })
	}
	return o
}

// spade is the shovel in both hands: 0 blade down, ready to dig, 1 with a load.
func spade(f int) *model {
	a := []float64{0.52, -0.12}[f]
	return turned(shovel(), 16, func(p v3) v3 { return rotY(p.sub(v(0.5, 0.6, 1)), -a) })
}

// shovelUp stands on its blade with the handle up, no two of them quite the same way.
func shovelUp(i int) *model {
	turn := []float64{0.35, -0.5, 0.1, -0.2}[i]
	lean := []float64{0.09, -0.12, -0.05, 0.16}[i]
	return turned(shovel(), 24, func(p v3) v3 {
		return rotY(rotZ(rotY(p.sub(v(0, 0, 10.6)), lean), math.Pi/2+turn), -math.Pi/2)
	})
}

// ---------------- what is in the sleigh ----------------

// panel is one piece of palisade.
func panel() *model {
	bark := &mat{bump: 0.4, freq: 1.6, tex: func(p v3) v3 {
		w := mix(v(0.27, 0.16, 0.08), v(0.55, 0.35, 0.18), fbm(v(p.x*2.2, p.y*2.2, p.z*0.35)))
		return mix(w, v(0.88, 0.72, 0.48), smooth(8.4, 9.2, p.z+0.8*noise(p.mul(1.2))))
	}}
	m := &model{top: 15}
	for i := range 3 {
		x, h := float64(i)*2.9-2.9, 8.8+0.7*float64(i%2)
		m.add(bark, 0, limb(v(x, 0, 1.4), v(x, 0, h), 1.45, 1.35))
		m.add(bark, 0.2, limb(v(x, 0, h), v(x, 0, h+3), 1.3, 0.1))
	}
	for _, z := range []float64{3, 7} {
		m.add(ash, 0, limb(v(-4.6, 1.5, z), v(4.6, 1.5, z+0.3), 0.5, 0.5))
		for i := range 3 {
			m.add(rope, 0, box(v(float64(i)*2.9-2.9, 1.5, z+0.15), v(0.4, 0.75, 0.75), 0.25))
		}
	}
	return m
}

// stakes is a bundle of sharpened ones.
func stakes() *model {
	m := &model{top: 15}
	stake := &mat{tex: func(p v3) v3 {
		w := mix(v(0.34, 0.2, 0.1), v(0.6, 0.4, 0.2), fbm(v(p.x*2, p.y*2, p.z*0.4)))
		return mix(w, v(0.95, 0.86, 0.68), smooth(6.8, 8.6, p.z))
	}}
	for i := range 7 {
		a := float64(i) * math.Pi / 3
		r := 1.75
		if i == 6 {
			r = 0
		}
		b, t := v(r*math.Cos(a), r*math.Sin(a), 0.8), v(2.1*r*math.Cos(a), 2.1*r*math.Sin(a), 11.4+hash(i, 2, 2)*1.6)
		m.add(stake, 0, limb(b, mix(b, t, 0.6), 0.95, 0.9))
		m.add(stake, 0, limb(mix(b, t, 0.6), t, 0.9, 0.06))
	}
	m.add(rope, 0, ring(v(0, 0, 3.4), 3.1, 1, 0.55))
	m.add(rope, 0, ring(v(0, 0, 4.3), 3.2, 1, 0.55))
	return m
}

// lights: three sticks of something red in a string of Christmas lights.
func lights() *model {
	m := &model{top: 14}
	stick := &mat{tex: func(p v3) v3 {
		if p.z > 8 || p.z < 1.2 {
			return v(0.88, 0.76, 0.55)
		}
		return v(0.8, 0.07, 0.07).mul(0.85 + 0.25*noise(p))
	}}
	for i := range 3 {
		a := float64(i)*2.094 + 0.5
		c := v(1.35*math.Cos(a), 1.35*math.Sin(a), 0)
		m.add(stick, 0, func(p v3) float64 {
			return math.Max(math.Hypot(p.x-c.x, p.y-c.y)-1.3, math.Max(0.4-p.z, p.z-8.8))
		})
		m.add(rope, 0, limb(v(c.x, c.y, 8.8), v(0, 0, 10.6), 0.2, 0.2))
	}
	m.add(rubber, 0, ring(v(0, 0, 4.4), 2.1, 1, 0.75))
	m.add(&mat{col: v(1, 0.8, 0.3), glow: v(1, 0.6, 0.15)}, 0, ball(v(0, 0, 11), 0.6))
	at := func(i int) v3 {
		a := float64(i) * 0.75
		return v(3.1*math.Cos(a), 3.1*math.Sin(a), 1.1+float64(i)*0.27)
	}
	for i := range 25 {
		m.add(greenE, 0, limb(at(i), at(i+1), 0.26, 0.26))
	}
	bulbs(m, 13, func(i int) v3 { return at(i * 2).mul(1).add(v(0, 0, 0.3)) }, 0.72)
	return m
}

// ---------------- Santa's rig ----------------

const (
	pitch  = 11.0 // between two things in the sleigh; draw.go knows it too
	bedY   = 5.4
	bedTop = 8.4
)

func bedHalf(n int) float64 { return float64(n)*pitch/2 + 1 }

func sleighPaint(evil bool) *mat {
	return &mat{tex: func(p v3) v3 {
		body, trim := v(0.7, 0.04, 0.07), v(0.96, 0.74, 0.26)
		if evil {
			body, trim = v(0.1, 0.08, 0.12), v(0.45, 0.12, 0.1)
		}
		c := body.mul(0.8 + 0.3*noise(p.mul(0.5)))
		if math.Abs(p.y) < bedY-0.6 && p.z < bedTop-0.3 { // planks inside
			return mix(v(0.2, 0.11, 0.05), v(0.42, 0.26, 0.13), fbm(v(p.x*0.4, p.y*2.5, p.z*2)))
		}
		q := math.Abs(math.Mod(math.Abs(p.x)+pitch/2, pitch) - pitch/2)
		if p.z > bedTop-0.75 || p.z < 3.5 || math.Abs(p.z-5.4-1.1*math.Cos(q*1.1)*smooth(5.4, 3, q)) < 0.28 {
			return trim.mul(0.82 + 0.3*noise(p))
		}
		return c
	}}
}

// sleigh has room for n things in a row, and somebody to drive it.
func sleigh(n int, evil bool) *model {
	L := bedHalf(n)
	run := brass
	if evil {
		run = blued
	}
	paint := sleighPaint(evil)
	m := &model{top: 30}
	m.add(paint, 0, func(p v3) float64 { // a long box, open on top
		out := box(v(0, 0, 5.6), v(L, bedY, 2.8), 0.7)(p)
		return math.Max(out, -box(v(0, 0, 8.4), v(L-0.9, bedY-0.9, 4.2), 0.3)(p))
	})
	m.add(paint, 0, side(bedY-0.2, 0.7, xy{-L + 0.8, 3.2}, xy{-L + 0.8, 8.6}, xy{-L - 1.6, 11.6}, xy{-L - 3.4, 12}, xy{-L - 3, 9.8}, xy{-L - 1.4, 6}, xy{-L - 0.8, 3.2}))
	m.add(paint, 0, side(bedY-0.2, 0.7, xy{L - 0.8, 2.9}, xy{L + 11, 2.9}, xy{L + 14.5, 5.4}, xy{L + 16.4, 9.4}, xy{L + 15.4, 12.6}, xy{L + 13.6, 12.4}, xy{L + 13.6, 9.6}, xy{L + 11, 5.6}, xy{L + 4, 5}, xy{L + 2, 6}, xy{L + 1.6, 12.4}, xy{L - 0.4, 13}, xy{L - 0.8, 8}))
	m.add(run, 0, ball(v(L+14.4, 0, 13.4), 1.1))
	for _, s := range []float64{-1, 1} {
		y := s * (bedY - 0.9)
		pts := []v3{v(-L-7, y, 0.8), v(L+11, y, 0.8), v(L+16.5, y, 2.2), v(L+20, y, 5.2), v(L+20.8, y, 8.6), v(L+18.8, y, 10.2), v(L+17.4, y, 8.8)}
		for i := range len(pts) - 1 {
			m.add(run, 0.1, limb(pts[i], pts[i+1], 0.6, 0.6))
		}
		for x := -L + 2; x < L+10; x += pitch {
			m.add(run, 0, limb(v(x, y, 1), v(x+0.8, y, 3.6), 0.42, 0.42))
		}
	}
	if !evil {
		m.add(&mat{col: v(1, 0.85, 0.45), glow: v(0.9, 0.6, 0.2)}, 0, box(v(-L-3.6, 0, 7.2), v(0.8, 0.9, 1.3), 0.3)) // tail lamp
		m.add(brass, 0, box(v(-L-3.6, 0, 8.8), v(1, 1.1, 0.3), 0.1))
	}
	seat := v(L+6.4, 0, 3.4)
	var k *model
	if evil {
		k = krampus(0.2, 0.3, true)
		for i := range 3 {
			x := float64(i)*6 - 6
			for j := -1.0; j <= 1; j++ {
				m.add(redP, 0, limb(v(x, j*1.9, 4.5), v(x, j*1.9, 11), 1, 1))
			}
			m.add(eyeRed, 0, ball(v(x, 0, 12.6), 0.6))
		}
	} else {
		k = santa(0, 0, false, false)
	}
	for _, p := range k.ps {
		f := p.f
		mt := p.m
		if mt == suit {
			mt = redP
		}
		m.add(mt, p.k, func(q v3) float64 { return f(q.sub(seat)) })
	}
	return m
}

// rail is the near side of the box, to be drawn in front of what is in it.
func rail(n int, s float64) *model {
	L := bedHalf(n)
	m := &model{top: 12}
	f := box(v(0, 0, 5.6), v(L, bedY, 2.8), 0.7)
	m.add(sleighPaint(false), 0, func(p v3) float64 { return math.Max(f(p), math.Max(bedY-0.9-s*p.y, 3.2-p.z)) })
	return m
}

const deerGap = 20.0 // from one pair of deer to the next; draw.go knows it too

// deer is one in harness: collar with bells, saddle cloth, girths, bridle, and traces to whoever is behind.
func deer(ph float64, evil bool) *model {
	coat := &mat{bump: 0.4, freq: 1.4, tex: func(p v3) v3 {
		return mix(v(0.68, 0.52, 0.36), v(0.4, 0.24, 0.13), smooth(6.4, 8.4, p.z+0.5*noise(p)))
	}}
	noseM := &mat{col: v(1, 0.15, 0.1), glow: v(0.7, 0.05, 0.03)}
	strap := &mat{col: v(0.24, 0.12, 0.06)}
	cloth := &mat{tex: func(p v3) v3 {
		if p.x < -2.5 || p.x > 1 || p.z < 7.3 {
			return v(0.95, 0.74, 0.28)
		}
		return v(0.75, 0.05, 0.08)
	}}
	if evil {
		coat = &mat{col: v(0.12, 0.1, 0.13), bump: 0.7, freq: 1.4}
		strap, cloth = blued, &mat{col: v(0.3, 0.03, 0.05), bump: 0.4, freq: 1}
	}
	m := &model{top: 26}
	s, _ := swing(ph)
	body := limb(v(-4.5, 0, 8), v(3.5, 0, 8.6), 2.2, 2.1)
	neck := limb(v(3.8, 0, 9), v(6.2, 0, 13), 1.6, 1.2)
	m.add(coat, 0.6, body)
	m.add(coat, 0.6, neck)
	m.add(coat, 0.4, limb(v(6.2, 0, 13.4), v(9.4, 0, 12.6), 1.45, 0.9))
	m.add(noseM, 0, ball(v(10.2, 0, 12.6), 0.65))
	m.add(fur, 0.2, ell(v(-6.8, 0, 9), v(0.9, 0.7, 1)))
	wrap := func(mt *mat, f func(v3) float64, x0, x1, thick float64) { // a strap round the barrel
		m.add(mt, 0, func(p v3) float64 { return math.Max(f(p)-thick, math.Max(x0-p.x, p.x-x1)) * 0.9 })
	}
	m.add(cloth, 0, func(p v3) float64 {
		return math.Max(body(p)-0.35, math.Max(math.Max(-2.9-p.x, p.x-1.4), 6.7-p.z)) * 0.9
	})
	wrap(strap, body, -1.1, -0.3, 0.55)
	wrap(strap, body, -5, -4.4, 0.4)
	m.add(strap, 0, limb(v(-5, 0, 10.3), v(3.4, 0, 10.9), 0.32, 0.32))
	collar := at(v(4.3, 0, 9.9), 0, 0.75, ring(v(0, 0, 0), 2, 1.05, 0.62))
	m.add(redP, 0, collar)
	if evil {
		m.ps[len(m.ps)-1].m = steel
	}
	for i := range 5 {
		a := float64(i)*0.62 - 1.24
		q := rotY(v(2.5*math.Cos(a), 2.6*math.Sin(a), 0), -0.75) // over the breast
		m.add(gold, 0, ball(q.add(v(4.3, 0, 9.9)), 0.55))
	}
	for _, sd := range []float64{-1, 1} { // traces and bridle
		m.add(strap, 0, limb(v(4.4, sd*2.3, 9), v(-0.7, sd*2.75, 8.4), 0.34, 0.34))
		m.add(strap, 0, limb(v(-0.7, sd*2.75, 8.4), v(-4.7, sd*2.7, 8), 0.34, 0.34))
		m.add(strap, 0, limb(v(-4.7, sd*2.7, 8), v(4.4-deerGap, sd*2.3, 8.6), 0.34, 0.34))
		m.add(gold, 0, ball(v(-0.7, sd*2.85, 8.4), 0.5))
		m.add(strap, 0, limb(v(8.3, sd*1.1, 12.9), v(5.7, sd*1.35, 14), 0.22, 0.22))
		m.add(gold, 0, ball(v(8.3, sd*1.15, 12.9), 0.32))
	}
	m.add(strap, 0, func(p v3) float64 {
		return math.Max(limb(v(6.2, 0, 13.4), v(9.4, 0, 12.6), 1.45, 0.9)(p)-0.18, math.Abs(p.x-8.3)-0.3)
	})
	for i, l := range []v3{v(3, -1.2, 0), v(3, 1.2, 0), v(-4, -1.2, 0), v(-4, 1.2, 0)} {
		k := s * 3
		if i == 1 || i == 2 {
			k = -k
		}
		kn := v(l.x+k*0.6+0.4, l.y, 4.4)
		m.add(coat, 0.3, limb(v(l.x, l.y, 7.4), kn, 1, 0.6))
		m.add(coat, 0.1, limb(kn, v(l.x+k, l.y, 1), 0.6, 0.5))
		m.add(black, 0, limb(v(l.x+k, l.y, 0.9), v(l.x+k+0.3, l.y, 0.4), 0.62, 0.6))
	}
	for _, sd := range []float64{-1, 1} {
		a, b := v(5.6, sd*0.7, 14.4), v(3.6, sd*2.8, 18)
		m.add(horn, 0.1, limb(a, b, 0.5, 0.42))
		m.add(horn, 0.1, limb(b, v(5.8, sd*3.8, 20.6), 0.42, 0.18))
		m.add(horn, 0.1, limb(mix(a, b, 0.5), v(6.8, sd*2, 17.6), 0.36, 0.15))
		m.add(horn, 0.1, limb(b, v(2.2, sd*3.4, 20), 0.34, 0.14))
		m.add(coat, 0.1, limb(v(5.6, sd*1.1, 13.9), v(4.6, sd*2.8, 14.4), 0.5, 0.2))
		if evil {
			m.add(eyeRed, 0, ball(v(7.4, sd*1.1, 13.8), 0.4))
		} else {
			m.add(black, 0, ball(v(7.4, sd*1.1, 13.8), 0.35))
		}
	}
	return m
}

// wild is a reindeer without a master, at a gallop: the legs reach out and gather under it in pairs.
func wild(ph float64) *model {
	coat := &mat{bump: 0.5, freq: 1.2, tex: func(p v3) v3 {
		c := mix(v(0.5, 0.37, 0.26), v(0.3, 0.19, 0.12), smooth(6.5, 9.5, p.z+0.8*noise(p.mul(0.8))))
		return mix(c, v(0.82, 0.77, 0.68), 0.85*smooth(2.6, 4.4, p.x+0.5*noise(p))*smooth(11.5, 9, p.z)) // the mane
	}}
	shank := &mat{col: v(0.2, 0.13, 0.09)}
	m := &model{top: 30}
	s, c := swing(ph)
	pitch := 0.13 * s // head up, head down
	up := 1.3 * math.Max(0, c)
	pt := func(x, y, z float64) v3 { return rotY(v(x, y, z-8.5), -pitch).add(v(0, 0, 8.5+up)) }
	m.add(coat, 0.8, limb(pt(-4.8, 0, 8.4), pt(-0.5, 0, 8.3), 2.5, 2.4))
	m.add(coat, 1, limb(pt(-0.5, 0, 8.3), pt(3.8, 0, 8.8), 2.4, 2.7))
	m.add(coat, 0.8, limb(pt(4.4, 0, 9.4), pt(7.6, 0, 11.6), 2, 1.3))
	m.add(coat, 0.5, limb(pt(7.6, 0, 11.9), pt(11, 0, 10.6), 1.5, 0.95))
	m.add(shank, 0.2, ball(pt(11.7, 0, 10.5), 0.75))
	m.add(fur, 0.2, ell(pt(-7.4, 0, 9.3), v(0.9, 0.8, 1.1)))
	for i, l := range []v3{v(3.6, -1.4, 0), v(3.6, 1.4, 0), v(-4.6, -1.4, 0), v(-4.6, 1.4, 0)} {
		a := ph*2*math.Pi + 0.45*float64(i%2)
		if i > 1 {
			a += 2.6
		}
		k := math.Sin(a) * 5
		lift := 2.6 * math.Max(0, math.Cos(a)) // on its way forward
		hip := pt(l.x, l.y, 7.6)
		hoof := v(l.x+k, l.y, 0.7+lift+up*0.4)
		bend := 1.1
		if i > 1 {
			bend = -1.1
		}
		kn := mix(hip, hoof, 0.52).add(v(bend, 0, 0.3))
		m.add(coat, 0.5, limb(hip, kn, 1.35, 0.72))
		m.add(shank, 0.15, limb(kn, hoof, 0.66, 0.5))
		m.add(black, 0, limb(hoof, hoof.add(v(0.5, 0, -0.3)), 0.72, 0.66))
	}
	for _, sd := range []float64{-1, 1} {
		a, b := pt(6.9, sd*0.7, 12.9), pt(3.6, sd*3.4, 16.4)
		tip := pt(5.6, sd*5, 20)
		m.add(horn, 0.1, limb(a, b, 0.6, 0.5))
		m.add(horn, 0.1, limb(b, tip, 0.5, 0.2))
		m.add(horn, 0.1, limb(mix(a, b, 0.35), pt(9, sd*1.6, 15.4), 0.42, 0.18))
		m.add(horn, 0.1, limb(b, pt(1.4, sd*4.2, 18.4), 0.42, 0.16))
		m.add(horn, 0.1, limb(mix(b, tip, 0.5), pt(7, sd*3.6, 18.2), 0.36, 0.15))
		m.add(coat, 0.1, limb(pt(6.8, sd*1.2, 12.6), pt(5.6, sd*3, 12.9), 0.55, 0.2))
		m.add(black, 0, ball(pt(8.9, sd*1.2, 12), 0.42))
	}
	return m
}

// boulder is a piece of the wall round the battlefield: round-shouldered, and bigger than its cell.
func boulder(seed int) *model {
	r := func(i int) float64 { return hash(seed, i, 23) }
	stone := &mat{bump: 1.1, freq: 0.36, tex: func(p v3) v3 {
		q := p.add(v(float64(seed)*11, 0, 0))
		c := mix(v(0.2, 0.22, 0.27), v(0.5, 0.5, 0.53), fbm(q.mul(0.45)))
		c = mix(c, v(0.1, 0.11, 0.14), 0.8*smooth(0.045, 0.015, math.Abs(noise(q.mul(0.33))-0.5))) // cracks
		return mix(c, v(0.4, 0.43, 0.3), 0.6*smooth(0.66, 0.76, noise(q.mul(0.8))))                // lichen
	}}
	m := &model{snow: 0.24, top: 20}
	lump := func(c, h v3, a float64) {
		m.add(stone, 1.6, func(p v3) float64 { // between a ball and a box
			q := rotZ(p.sub(c), -a)
			x, y, z := math.Abs(q.x/h.x), math.Abs(q.y/h.y), math.Abs(q.z/h.z)
			n := math.Sqrt(math.Sqrt(x*x*x*x + y*y*y*y + z*z*z*z))
			return (math.Cbrt(x*x*x+y*y*y+z*z*z)*0.7 + n*0.3 - 1) * math.Min(h.x, math.Min(h.y, h.z)) * 0.75
		})
	}
	h := 3.4 + 2.4*r(0)
	lump(v(0, 0, h*0.4), v(6+1.4*r(1), 4.8+r(2), h), r(3)*3)
	lump(v(r(4)*7-3.5, 1.5+r(5)*1.5, 2), v(3.6+r(6), 3, 2+1.6*r(7)), r(8)*3)
	if seed%2 == 0 {
		lump(v(r(9)*5-2.5, -1, h*0.9), v(3.6, 3, 2.4+1.4*r(10)), r(11)*3)
	}
	return m
}
