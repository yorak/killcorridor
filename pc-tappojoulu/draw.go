package main

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"tappojoulu/sim"
)

// item is one standing thing of the battlefield, sorted by depth before drawing.
type item struct {
	d     float64
	f     frame
	x, y  float64
	l     look
	x2    float64 // a rope from (x, y) to (x2, y2) instead of a sprite
	y2    float64
	rope  bool
	shade f32 // strength of its shadow
}

// scene collects one picture's worth of quads.
type scene struct {
	items                             []item
	under, shadows, body, over, light batch
	add                               batch
	lights                            batch
	cover                             batch        // the part of body that matters to what glows
	glows                             [][4]f32     // where something glows: left, top, right, bottom
	shiny                             map[f32]bool // the sprites that glow, see key
}

var sc scene

func (s *scene) put(f frame, x, y, d float64, l look, shade f32) {
	if l.alpha == 0 {
		l.alpha = 1
	}
	s.items = append(s.items, item{d: d, f: f, x: x, y: y, l: l, shade: shade})
}

// hide fills cover with the sprites that glow and those that may hide something glowing. All the others,
// most of the rocks and trees, would only darken what is dark already.
func (s *scene) hide() {
	s.cover.reset()
	s.glows = s.glows[:0]
	box := func(v []ebiten.Vertex) (r [4]f32) {
		r = [4]f32{v[0].DstX, v[0].DstY, v[0].DstX, v[0].DstY}
		for _, p := range v[1:4] {
			r[0], r[1], r[2], r[3] = min(r[0], p.DstX), min(r[1], p.DstY), max(r[2], p.DstX), max(r[3], p.DstY)
		}
		return
	}
	for i := 0; i < len(s.under.v); i += 4 {
		s.glows = append(s.glows, box(s.under.v[i:]))
	}
	for i := 0; i < len(s.body.v); i += 4 {
		v := s.body.v[i : i+4]
		r := box(v)
		need := s.shiny[key(v[0].SrcX, v[0].SrcY)]
		if need {
			s.glows = append(s.glows, r)
		}
		for _, g := range s.glows {
			if need {
				break
			}
			need = r[0] < g[2] && g[0] < r[2] && r[1] < g[3] && g[1] < r[3]
		}
		if need {
			n := uint32(len(s.cover.v))
			s.cover.v = append(s.cover.v, v...)
			s.cover.i = append(s.cover.i, n, n+1, n+2, n+1, n+3, n+2)
		}
	}
}

// key tells sprites apart by their corner in the atlas.
func key(x, y f32) f32 { return y*4096 + x }

func sector(a float64, n int) int {
	return ((int(math.Round(a/(2*math.Pi)*float64(n)))%n + n) % n)
}

func (v *view) marker(x, y, r float64, name string, c rgb, a f32) {
	sc.under.streak(v.g.frame(name, 0), x-r, y, x+r, y, r*1.6, v.b.S, c, a)
}

func (v *view) lit(x, y, r float64, c rgb, shadow bool, beam float64) {
	S := v.b.S
	x0, y0, x1, y1 := -r, -r-16, r, r
	if beam > 0 { // no more than the box round the beam: the shader has nothing to do beside it
		x0, y0, x1, y1 = 0, 0, 0, 0
		for i := -8; i <= 8; i++ {
			s, c := math.Sincos(beam - 10 + float64(i)/8*0.65)
			x0, y0, x1, y1 = min(x0, c*r), min(y0, s*r), max(x1, c*r), max(y1, s*r)
		}
		x0, y0, x1, y1 = x0-2, max(y0-34, -r-16), x1+2, y1+2 // what stands up is lit where its foot is
	}
	// and nothing beyond the edge of the picture
	x0, y0, x1, y1 = max(0, x+x0)*S, max(0, y+y0)*S, min(pw, x+x1)*S, min(ph, y+y1)*S
	if x0 >= x1 || y0 >= y1 {
		return
	}
	a := f32(0)
	if shadow {
		a = 1
	}
	sc.lights.push([4][2]f32{{f32(x0), f32(y0)}, {f32(x1), f32(y0)}, {f32(x0), f32(y1)}, {f32(x1), f32(y1)}}, [4][2]f32{}, [4]f32{c.r, c.g, c.b, a}, [4]f32{f32(x), f32(y), f32(r), f32(beam)})
}

// paintGround refreshes the snowfield after digging or building: all of it, or only round the cells in v.dug.
func (v *view) paintGround(w *sim.World) {
	b := v.b
	set := func(p []byte, c, ch int) { p[c*4+ch] = 255 }
	for _, p := range [][]byte{b.pixA, b.pixB, b.pixO} {
		clear(p)
		for c := range sim.NC {
			p[c*4+3] = 255
		}
	}
	for c, t := range w.Map {
		switch t {
		case sim.Pit, sim.Spike:
			set(b.pixA, c, 0)
		case sim.Water:
			set(b.pixA, c, 1)
		case sim.Ice:
			set(b.pixA, c, 2)
		case sim.Rubble:
			set(b.pixB, c, 0)
		case sim.Rock, sim.Wood, sim.Border: // a lit spruce must not shade its own light
			set(b.pixO, c, 0)
		case sim.Tree:
			b.pixO[c*4] = 150
		case sim.Yule, sim.Hulk:
			b.pixO[c*4] = 110
		}
	}
	for _, c := range w.Spawners[:w.NSpawners] {
		set(b.pixB, c, 1)
	}
	b.mapA.WritePixels(b.pixA)
	b.mapB.WritePixels(b.pixB)
	b.occ.WritePixels(b.pixO)
	for i, dst := range []*ebiten.Image{b.groundA, b.groundN} {
		un := map[string]any{"Scale": f32(b.S), "Mode": f32(i)}
		if v.ground || len(v.dug) > 40 {
			v.g.full(dst, "ground", un, b.mapA, b.mapB)
			continue
		}
		var q batch
		for _, c := range v.dug {
			x, y := sim.XY(c)
			const far = 24 // the edges of a hole wobble, and one sees its back wall
			x0, y0, x1, y1 := f32(max(0, x-far)*b.S), f32(max(0, y-far)*b.S), f32(min(pw, x+far)*b.S), f32(min(ph, y+far)*b.S)
			q.push([4][2]f32{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}, [4][2]f32{}, [4]f32{}, [4]f32{})
		}
		q.draw(dst, v.g.sh["ground"], b.mapA, b.mapB, ebiten.BlendCopy, un)
	}
	v.ground, v.dug, v.rebase = false, v.dug[:0], true
}

func (v *view) paintDecals() {
	b, g := v.b, v.g
	if v.wipe {
		b.decalA.Clear()
		b.decalN.Clear()
		v.wipe, v.rebase = false, true
	}
	var q batch
	if v.thaw { // the night's blood sinks under new snow
		v.thaw, v.rebase = false, true
		op := &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationOut}
		op.GeoM.Scale(pw*b.S, ph*b.S)
		op.ColorScale.ScaleAlpha(0.3)
		b.decalA.DrawImage(white, op)
		b.decalN.DrawImage(white, op)
	}
	if len(v.stamps) > 0 {
		for _, d := range v.stamps {
			if d.l.tint == (rgb{}) {
				d.l.tint = cWhite
			}
			q.sprite(d.f, d.x, d.y, b.S, d.l)
		}
		for _, d := range []*ebiten.Image{b.decalA, b.baseA} {
			q.draw(d, g.sh["albedo"], g.albedo, g.mask, ebiten.BlendSourceOver, nil)
		}
		for _, d := range []*ebiten.Image{b.decalN, b.baseN} {
			q.draw(d, g.sh["normal"], g.albedo, g.normal, ebiten.BlendSourceOver, nil)
		}
		v.stamps = v.stamps[:0]
	}
	if len(v.cleared) > 0 {
		q.reset()
		for _, c := range v.cleared {
			x, y := sim.XY(c)
			q.streak(g.frame("dot", 0), x-6, y, x+6, y, 12, b.S, cWhite, 1)
		}
		q.draw(b.decalA, g.sh["shadow"], g.albedo, nil, ebiten.BlendDestinationOut, nil)
		q.draw(b.decalN, g.sh["shadow"], g.albedo, nil, ebiten.BlendDestinationOut, nil)
		v.cleared, v.rebase = v.cleared[:0], true
	}
	if v.rebase { // otherwise the new decals are on it already
		v.rebase = false
		cp := &ebiten.DrawImageOptions{Blend: ebiten.BlendCopy}
		b.baseA.DrawImage(b.groundA, cp)
		b.baseA.DrawImage(b.decalA, nil)
		b.baseN.DrawImage(b.groundN, cp)
		b.baseN.DrawImage(b.decalN, nil)
	}
}

// drawWorld renders the battlefield into v.b.final.
func (v *view) drawWorld(w *sim.World, frame int) {
	b, g, S := v.b, v.g, v.b.S
	if v.ground || len(v.dug) > 0 {
		v.paintGround(w)
	}
	v.paintDecals()

	sc.items = sc.items[:0]
	for _, q := range []*batch{&sc.under, &sc.shadows, &sc.body, &sc.over, &sc.add, &sc.lights} {
		q.reset()
	}
	n := f32(v.night)
	pulse := f32(0.5 + 0.5*math.Sin(v.clock*5))
	v.queueTiles(w, frame)
	v.queueThings(w, frame)
	for _, p := range w.Players {
		if p.Dead {
			v.queueGhost(w, p, frame)
		} else if !p.Riding {
			v.queueSanta(w, p, frame)
		}
	}
	for _, m := range w.Mechas {
		v.queueMecha(w, m, frame)
	}
	for _, z := range w.Zombies {
		v.queueZombie(w, z)
	}
	v.queueHerd(w)
	if w.Sleigh.On {
		v.queueSleigh(w, frame)
	}
	v.queueParticles()
	for _, c := range w.Spawners[:w.NSpawners] { // the naughtiness glows, always the same, as far as Santas cannot stand it
		x, y := sim.XY(c)
		disc := func(q *batch, name string, r float64, a f32) { // true circles, unlike the rings at the feet
			q.streak(g.frame(name, 0), x-r, y, x+r, y, 2*r, S, cVomit, a)
		}
		r := w.Aura()
		disc(&sc.under, "dot", r, 0.5)
		disc(&sc.under, "ring", r/0.9, 1) // the line is at 0.9 of the sprite
		disc(&sc.add, "soft", r*1.5, 0.5)
	}
	for _, c := range w.Route {
		x, y := sim.XY(c)
		if w.Map[c] >= sim.Solid { // it would rather break this than walk around
			y -= 5
			for _, d := range [2]float64{-3, 3} {
				sc.over.streak(g.frame("dot", 0), x-3, y-d, x+3, y+d, 1.8, S, cGold, 0.4+0.6*pulse)
			}
			continue
		}
		v.marker(x, y, 2.2, "dot", rgb{1, 0.12, 0.1}, 0.35+0.45*pulse)
	}

	slices.SortStableFunc(sc.items, func(a, b item) int { return cmp.Compare(a.d, b.d) })
	for i := range sc.items {
		it := &sc.items[i]
		if it.rope {
			sc.body.streak(g.frame("dot", 0), it.x, it.y, it.x2, it.y2, 0.7, S, rgb{0.2, 0.07, 0.03}, 1)
			continue
		}
		if it.l.tint == (rgb{}) {
			it.l.tint = cWhite
		}
		if it.shade > 0 && it.l.sink == 0 {
			k := it.shade * (0.42 - 0.2*n)
			dx, dy := 0.75*(1-v.night)-0.35*v.night, 0.3*(1-v.night)+0.3*v.night
			sc.shadows.shadow(it.f, it.x, it.y, S, dx, dy, k, it.l.scale)
		}
		sc.body.sprite(it.f, it.x, it.y, S, it.l)
	}

	cp := &ebiten.DrawImageOptions{Blend: ebiten.BlendCopy}
	b.colour.DrawImage(b.baseA, cp)
	sc.under.draw(b.colour, g.sh["shadow"], g.albedo, nil, ebiten.BlendSourceOver, nil)
	sc.shadows.draw(b.colour, g.sh["shadow"], g.albedo, nil, ebiten.BlendSourceOver, nil)
	sc.body.draw(b.colour, g.sh["albedo"], g.albedo, g.mask, ebiten.BlendSourceOver, nil)
	sc.over.draw(b.colour, g.sh["shadow"], g.albedo, nil, ebiten.BlendSourceOver, nil)

	b.normal.DrawImage(b.baseN, cp)
	sc.body.draw(b.normal, g.sh["normal"], g.albedo, g.normal, ebiten.BlendSourceOver, nil)

	b.glow.Clear()
	for i := range sc.under.v {
		sc.under.v[i].ColorA *= 0.12 + 0.38*n
	}
	sc.under.draw(b.glow, g.sh["shadow"], g.albedo, nil, ebiten.BlendSourceOver, nil)
	sc.hide()
	sc.cover.draw(b.glow, g.sh["glow"], g.albedo, g.glow, ebiten.BlendSourceOver, nil)
	sc.add.draw(b.glow, g.sh["shadow"], g.albedo, nil, ebiten.BlendLighter, nil)

	v.queueLights(w)
	b.light.Clear()
	sc.lights.draw(b.light, g.sh["light"], b.normal, b.occ, ebiten.BlendLighter, map[string]any{"Scale": f32(S)})

	sh := make([]f32, 24)
	for i, s := range v.shocks {
		if k := len(v.shocks) - 1 - i; k < 6 {
			copy(sh[k*4:], []f32{f32(s.x), f32(s.y), f32(s.r), f32(s.s)})
		}
	}
	g.full(b.final, "final", map[string]any{"Scale": f32(S), "Night": n, "Time": f32(math.Mod(v.clock, 3600)), "Storm": f32(v.storm),
		"Wind": []f32{f32(v.windX), f32(v.windY)}, "Shock": sh, "Shocks": f32(min(6, len(v.shocks)))}, b.colour, b.normal, b.light, b.glow)

	src := b.glow
	for _, d := range b.bloom {
		g.scaleTo(d, src, 1, ebiten.BlendCopy)
		src = d
	}
	for i := len(b.bloom) - 1; i > 0; i-- {
		g.scaleTo(b.bloom[i-1], b.bloom[i], 0.75, ebiten.BlendLighter)
	}
	g.scaleTo(b.final, b.bloom[0], 0.24+0.14*n, ebiten.BlendLighter)
}

func (v *view) queueTiles(w *sim.World, frame int) {
	g := v.g
	behind := func(x, y, tall float64) bool { // somebody is hidden by something this tall
		for _, p := range w.Players {
			if !p.Dead && math.Abs(p.X-x) < 8 && p.Y < y && p.Y > y-tall {
				return true
			}
		}
		return false
	}
	if w.TreeHP > 0 {
		x, y := float64(sim.W*sim.Cell/2), float64(sim.H*sim.Cell/2)
		k := 1 - float64(w.TreeHP)/float64(w.TreeMax)
		l := look{scale: 2.1, char: f32(0.55 * k)}
		if w.TreeHurt > 0 {
			l.rot = 0.03 * math.Sin(float64(frame)*1.3)
		}
		for i := -4; i <= 0; i += 2 {
			if behind(x-8+float64(4+i)*4, y+8, 44) {
				l.alpha = 0.55
			}
		}
		sc.put(g.frame("yule", 0), x, y+9, y+8, l, 1)
	}
	for c, t := range w.Map {
		x, y := sim.XY(c)
		hp := 1.0
		if m := w.Fresh(t); m > 0 {
			hp = float64(w.HP[c]) / float64(m)
		}
		r := c*7 + c/sim.W*5
		l := look{scale: 1}
		if t == sim.Spike || t >= sim.Solid && t != sim.Border && t != sim.Yule {
			dx, dy := l.settle(c, 1)
			x, y = x+dx, y+dy
		}
		if w.Fire[c] > 0 && t >= sim.Solid {
			l.char = f32(1 - 0.7*hp)
		}
		if t == sim.Spike || t == sim.Pit {
			for i, n := 0, w.Bodies[c]; i < int(n&3); i++ { // skewered
				k := c*3 + i
				sc.put(g.frame([4]string{"dead0", "dead1", "dead2", "dead0"}[n>>(2+2*i)&3], k), x+2.2*jitter(k, 1), y-1.5-1.5*float64(i), y+1.1+0.1*float64(i),
					look{scale: 0.95, blood: 0.75, rot: 0.5 * jitter(k, 2)}, 0)
			}
		}
		switch t {
		case sim.Spike:
			l.blood = f32(0.75 * (1 - hp))
			sc.put(g.frame("spikes", r), x, y+2.5, y+1, l, 0)
		case sim.Rock:
			sc.put(g.frame("rock", r), x, y+2, y+2, l, 1)
			v.queueRamp(w, c, x, y)
		case sim.Wood:
			n := "pale"
			if hp < 0.6 {
				n = "palebad"
			}
			sc.put(g.frame(n, r), x, y+1.2, y+2, l, 1)
			v.queueRamp(w, c, x, y)
		case sim.Parcel:
			if k := w.Unwrapping(c); k >= 0 { // it rattles harder and harder
				l.rot += 0.22 * math.Sin(v.clock*(18+22*k))
				l.scale *= 1 + 0.15*k
				v.marker(x, y, 8+16*(1-k), "ring", cGold, 0.9)
			}
			switch w.Under(c) {
			case sim.Rock:
				sc.put(g.frame("rock", r), x, y+2, y+2, l, 1)
				sc.put(g.frame("garland", r), x, y+2, y+2.1, l, 0)
			case sim.Wood:
				sc.put(g.frame("pale", r), x, y+1.2, y+2, l, 1)
				sc.put(g.frame("garland", r), x, y+1.2, y+2.1, l, 0)
			default:
				l.scale *= 0.74 + 0.12*float64(r%4)/3
				sc.put(g.frame("lit", r), x, y+2.5, y+2, l, 1)
			}
			for i := range 5 { // twinkle
				if a := math.Sin(v.clock*5 + float64(i*c)); a > 0.3 {
					sc.add.sprite(g.frame("soft", 0), x+4*math.Sin(float64(i)*2.3), y-3-float64(i)*3.2, v.b.S, look{tint: bulbs[(i+r)%4], alpha: f32(a) * 0.7, scale: 0.12})
				}
			}
		case sim.Tree:
			l.scale *= 0.74 + 0.12*float64(r%4)/3
			if behind(x, y, 17) {
				l.alpha = 0.5
			}
			sc.put(g.frame("tree", r), x, y+2.5, y+2, l, 1)
		case sim.Border: // no two boulders alike, and none in line
			h := uint32(c)*2654435761 ^ uint32(c)<<13
			f := func(k uint) float64 { return float64(h>>k&63)/63 - 0.5 }
			l.scale = 0.95 + 0.5*f(3)
			if c/sim.W >= sim.H-2 { // they stand between us and the snow
				l.scale *= 0.8
			}
			sc.put(g.frame("boulder", int(h>>9&7)), x+3*f(15), y+2.5+2*f(21), y+2+2*f(21), l, 1)
			v.queueRamp(w, c, x, y)
		}
		if k := w.Pick[c]; k != 0 {
			bob := math.Sin(v.clock*3+float64(c)) * 0.8
			v.marker(x, y+1, 5, "ring", cGold, 0.7)
			sc.put(g.frame("bauble", 0), x, y+1-bob, y+1, look{rot: 0.5 * jitter(c, 1)}, 0.8)
		}
	}
}

func (v *view) queueThings(w *sim.World, frame int) {
	g := v.g
	for i, d := range w.Drops {
		if d.K < 0 {
			l := look{}
			n := "gift"
			if d.T > 0 {
				l.rot = 0.16 * math.Sin(v.clock*50)
				l.scale = 1 + 0.12*float64(26-d.T)/26
				if d.T < 14 {
					n = "torn"
				}
			} else {
				l.scale = 1 + 0.03*math.Sin(v.clock*4+d.X)
				l.rot = 0.18 * jitter(int(d.X), 2)
			}
			v.marker(d.X, d.Y+1, 9, "ring", cGold, 0.8)
			sc.put(g.frame(n, int(d.X)%3), d.X, d.Y+3, d.Y+2, l, 1)
			continue
		}
		bob := math.Sin(v.clock*3+float64(i)) * 0.8
		if d.Fly > 0 { // thrown away
			t := 1 - float64(d.Fly)/16
			x, y := d.X0+(d.X-d.X0)*t, d.Y0+(d.Y-d.Y0)*t
			sc.put(g.frame("pickup", d.K), x, y+1-50*t*(1-t), y+4, look{rot: t * 2 * math.Pi}, 0.6)
			continue
		}
		v.marker(d.X, d.Y+1, 6, "ring", weaponColour(d.K), 0.8)
		sc.put(g.frame("pickup", d.K), d.X, d.Y+1-bob, d.Y+1, look{rot: 0.6 * jitter(int(d.X)*7+int(d.Y), 3)}, 0.8)
	}
	for _, t := range v.litter {
		l := v.pieceLook(&t)
		l.alpha = f32(v.tidy)
		sc.put(g.frame(t.name, t.i), t.x, t.y, t.y-3, l, 0.4)
	}
	for _, b := range w.Bundles {
		y := b.Y - b.Z
		d := b.Y
		if b.Z > 0 {
			d += 500
			sway := 0.0
			if !b.Tossed() {
				sway = math.Sin(b.Z/9) * 3
				sc.put(g.frame("chute", 0), b.X+sway, y-4, d+0.1, look{}, 0)
			}
			v.marker(b.X, b.Y, 6, "soft", rgb{0.05, 0.05, 0.12}, 0.6)
			if b.Kind == sim.KShovel { // head over handle
				sc.put(g.frame(goodsSprites[b.Kind], 0), b.X, y, d, look{scale: 0.9, rot: v.clock * 12}, 0)
				continue
			}
			v.bundle(b.Kind, int(b.X), b.X+sway, y, d, b.Fuse, 0)
			continue
		}
		v.marker(b.X, b.Y, 6.5, "ring", cGold, 0.75)
		v.bundle(b.Kind, int(b.X), b.X, y+1, d, b.Fuse, 1)
	}
	for i, p := range w.Players {
		if p.Dead && p.Flag >= 0 {
			if sq := w.Squad(i); len(sq) > 0 {
				for k, c := range w.Trace(p.FlagField(), sq[0].Cell) {
					if (k-frame/6)%4 == 0 {
						x, y := sim.XY(c)
						v.marker(x, y, 2.4, "dot", suits[i], 0.9)
					}
				}
			}
			x, y := sim.XY(p.Flag)
			sc.put(g.frame("flag", 0), x, y, y+3, look{tint: suits[i]}, 1)
		}
		if !p.Dead && (w.Phase == sim.Day || p.Carry > 0) {
			c := p.Target()
			ok := false
			switch do := w.Offer(p); do {
			case sim.DoPlace, sim.DoTake, sim.DoFill, sim.DoMend:
				ok = true
			}
			ok = ok || w.Digs(p) != sim.DoNothing
			x, y := sim.XY(c)
			if p.Carry > 0 && p.CarryFuse == 0 && w.CanPlace(uint8(p.Carry-1), c) {
				v.preview(w, c, uint8(p.Carry-1), suits[p.Idx])
			}
			a := f32(0.28)
			if ok {
				a = 0.95
			}
			for _, e := range [4][4]float64{{-4, -4, 4, -4}, {-4, 4, 4, 4}, {-4, -4, -4, 4}, {4, -4, 4, 4}} {
				sc.under.streak(g.frame("dot", 0), x+e[0], y+e[1], x+e[2], y+e[3], 1.1, v.b.S, suits[p.Idx], a)
			}
		}
	}
	for _, b := range w.Grenades {
		h := float64(b.Fly*(26-b.Fly)) / 12
		l := look{rot: float64(b.Fuse) * 0.2 * math.Min(1, float64(b.Fly)), scale: 0.95}
		if b.Fuse < 20 && b.Fuse/3%2 == 0 {
			l.flash = 0.8
		}
		sc.put(g.frame("bauble", 0), b.X, b.Y-h, b.Y+1, l, 0.8)
	}
	v.queueToys(w)
	for _, r := range w.Rockets {
		sc.put(g.frame("firework", 0), r.X, r.Y-4, r.Y+4, look{rot: r.Dir}, 0.5)
	}
}

// queueToys draws what flies about by itself.
func (v *view) queueToys(w *sim.World) {
	g, S := v.g, v.b.S
	soft := g.frame("soft", 0)
	for i, t := range w.Toys {
		switch {
		case t.Kind == sim.ToySaw && t.Stuck: // half of it is in the wall, and the rest still hums
			a := math.Atan2(t.VY, t.VX)
			k := math.Max(0, float64(t.Life)/(15*sim.TPS)-0.9) * 10
			sc.put(g.frame("blade", 0), t.X+2*math.Cos(a), t.Y-5+2*math.Sin(a), t.Y+9, look{rot: a + 0.12*k*math.Sin(v.clock*70), scale: 0.95}, 0)
		case t.Kind == sim.ToySaw:
			sc.put(g.frame("blade", 0), t.X, t.Y-4, t.Y+2, look{rot: v.clock * 31}, 0.6)
			sc.add.streak(soft, t.X-t.VX*5, t.Y-4-t.VY*5, t.X, t.Y-4, 5, S, rgb{1, 0.75, 0.4}, 0.35)
		case t.Kind == sim.ToyCookie:
			sc.put(g.frame("cookie", sector(math.Atan2(t.VY, t.VX), 8)*4+int(v.clock*13+float64(i)*1.7)%4), t.X, t.Y+2, t.Y+3, look{}, 1)
		case t.Kind == sim.ToyShell, t.Kind == sim.ToyMissile:
			h := 8.0
			if t.Kind == sim.ToyShell {
				h = 16
			}
			v.marker(t.X, t.Y+2, 4, "soft", rgb{0.03, 0.03, 0.08}, 0.4)
			sc.put(g.frame("firework", 0), t.X, t.Y-h, t.Y+20, look{rot: math.Atan2(t.VY, t.VX), scale: 0.8}, 0)
			c := fireworks[t.N%len(fireworks)]
			sc.add.streak(soft, t.X-t.VX*7, t.Y-h-t.VY*7, t.X, t.Y-h, 5, S, c, 0.9)
		case t.Pulling():
			k := math.Min(1, math.Min(float64(t.Life)/10, float64(151-t.Life)/15))
			x, y := t.X, t.Y-4
			sc.over.sprite(soft, x, y, S, look{tint: rgb{0.02, 0, 0.05}, alpha: 1, scale: 0.75 * k})
			for j := range 22 { // what it swallows goes round faster and faster
				u := math.Mod(float64(j)*0.387+v.clock*0.9, 1)
				r, a := 46*(1-u)*k+4, float64(j)*2.4+9*u*u+v.clock*2
				b := a - 0.35
				c := rgb{0.55, 0.35, 1}
				if j%3 == 0 {
					c = rgb{0.9, 0.9, 1}
				}
				sc.add.streak(soft, x+(r+3)*math.Cos(b), y+(r+3)*0.8*math.Sin(b), x+r*math.Cos(a), y+r*0.8*math.Sin(a), 1.5+2*u, S, c, f32(u*k))
			}
			sc.add.sprite(g.frame("ring", 0), x, y, S, look{tint: rgb{0.7, 0.45, 1}, alpha: 0.8, scale: (0.34 + 0.03*math.Sin(v.clock*20)) * k})
			sc.over.sprite(g.frame("dot", 0), x, y, S, look{tint: rgb{0, 0, 0}, alpha: 1, scale: 1.1 * k})
		case t.Kind == sim.ToyGlobe:
			h := float64(178-t.Life) * float64(t.Life-150) / 11
			sc.put(g.frame("globe", 0), t.X, t.Y-h, t.Y+2, look{rot: v.clock * 8, scale: 0.9}, 0.6)
		}
	}
}

// jitter is a fixed random number in -1..1 for thing i; k picks another one.
func jitter(i, k int) float64 {
	h := uint32(i*31+k*1009+7) * 2654435761
	h = (h ^ h>>15) * 2246822519
	return float64(h>>12&1023)/511.5 - 1
}

// settle makes thing i lean, grow and stand off a little, so that no two in a row are alike.
func (l *look) settle(i int, k float64) (dx, dy float64) {
	l.rot = 0.07 * k * jitter(i, 5)
	l.scale *= 1 + 0.06*k*jitter(i, 6)
	return 0.7 * k * jitter(i, 7), 0.8 * k * jitter(i, 8)
}

// queueRamp shows the trampled in front of the rock or palisade at x, y that the others walk up on.
func (v *view) queueRamp(w *sim.World, c int, x, y float64) {
	for i := range int(w.Ramp[c]) {
		k := c*3 + i
		sc.put(v.g.frame("dead0", k), x+3*jitter(k, 1), y+5+1.5*float64(i%2), y+2.2+0.1*float64(i), look{scale: 0.9, blood: 0.6, rot: 0.4 * jitter(k, 2)}, 0.5)
	}
}

// preview shows what c would look like with kind put there, in the colour of the player who carries it.
func (v *view) preview(w *sim.World, c int, kind uint8, tint rgb) {
	x, y := sim.XY(c)
	r := c*7 + c/sim.W*5
	l := look{scale: 1, tint: tint, all: 1, flash: 0.15, alpha: f32(0.82 + 0.12*math.Sin(v.clock*6))}
	dx, dy := l.settle(c, 1)
	x, y = x+dx, y+dy
	switch t := w.Map[c]; {
	case kind == sim.KSpike:
		sc.put(v.g.frame("spikes", r), x, y+2.5, y+1, l, 0)
	case kind == sim.KWood && t < sim.Solid:
		sc.put(v.g.frame("pale", r), x, y+1.2, y+2, l, 0)
	case kind == sim.KParcel && t == sim.Tree:
		l.scale *= 0.74 + 0.12*float64(r%4)/3
		sc.put(v.g.frame("lit", r), x, y+2.5, y+2.1, l, 0)
	case kind == sim.KParcel:
		sc.put(v.g.frame("garland", r), x, y+2, y+2.1, l, 0)
	}
}

// bundle draws a loose or carried delivery.
func (v *view) bundle(kind uint8, i int, x, y, d float64, fuse int, shade f32) {
	n := goodsSprites[kind]
	l := look{scale: 0.9, rot: 0.14 * jitter(i, 4)}
	if fuse > 0 && fuse/4%2 == 0 {
		l.flash = 0.55
	}
	sc.put(v.g.frame(n, i), x, y, d, l, shade)
}

var goodsSprites = [5]string{sim.KWood: "logs", sim.KSpike: "stakes", sim.KParcel: "lights", sim.KPresent: "gift", sim.KShovel: "shovel"}

// weaponColour tells the tiers apart, in the colours every looter knows.
func weaponColour(k int) rgb {
	return tierColours[sim.Tier[k]-1]
}

var tierColours = [sim.Tiers]rgb{{0.85, 0.87, 0.9}, {0.35, 0.95, 0.4}, {0.35, 0.65, 1}, {0.8, 0.4, 1}, {1, 0.6, 0.12}}

var bulbs = [4]rgb{{1, 0.25, 0.15}, {1, 0.75, 0.25}, {0.3, 0.6, 1}, {0.3, 1, 0.45}}

func (v *view) queueSanta(w *sim.World, p *sim.Player, frame int) {
	g := v.g
	c, body := suits[p.Idx], p.Idx%len(robes)
	x, y := p.X, p.Y+3
	d := sector(p.Aim, 16)
	n, high := santaNames[body], reachUp[body]
	if p.Carry > 0 && !p.HasShovel() || p.LiftT > 0 {
		n = carryNames[body]
	}
	f := 6
	if p.Moving {
		f = int(p.Walk/2.3) % 6
	}
	l := look{tint: robes[body], blood: f32(p.Blood * 0.58)}
	if p.HurtT > 5 {
		l.flash = 0.6
	} else if p.RageT > 0 && frame/4%3 == 0 {
		l.flash = 0.25
	}
	if p.Burn > 0 {
		l.char = 0.45
	}
	if t := w.Map[sim.At(p.X, p.Y)]; t == sim.Pit || t == sim.Spike {
		l.sink = 4
	} else if t == sim.Water {
		l.sink = 5
	}
	order0 := y
	if p.Sick() { // doubled up with every heave and none too steady
		k := p.Heaves()
		l.rot = 0.16*math.Sin(v.clock*7+float64(p.Idx)) + 0.4*k*math.Copysign(1, math.Cos(p.Aim))
		l.sink = 2 * k
	} else if p.Kneel {
		l.sink = 3.5
	} else if p.Up {
		y -= 8
		order0 += 6
	} else if p.DashT > 0 {
		y -= 5 * math.Sin(float64(p.DashT)/11*math.Pi)
	}
	v.marker(p.X, y, 6.5, "ring", c, 1)
	if p.HoT > 0 {
		v.marker(p.X, y, 14+3*math.Sin(v.clock*9), "ring", cRed, 0.9)
	}
	if p.RageT > 0 {
		v.marker(p.X, y, 13, "soft", rgb{1, 0.1, 0.05}, 0.8)
	}
	sc.put(g.frame(n, d*7+f), x, y, order0, l, 1)
	s, co := math.Sincos(p.Aim)
	if p.Carry > 0 && !p.HasShovel() {
		v.bundle(uint8(p.Carry-1), p.Idx, x+co, y-11-high+l.sink*0.8, order0+0.2, p.CarryFuse, 0)
		return
	}
	if p.LiftT > 0 { // ta-daa
		up := math.Min(1, float64(liftTicks-p.LiftT)/10)
		gy := y - 8 - high - 12*up
		sc.add.sprite(g.frame("soft", 0), x, gy, v.b.S, look{tint: cGold, alpha: 0.55, scale: 0.55})
		for i := range 6 { // rays
			a := v.clock*1.6 + float64(i)*math.Pi/3
			sc.add.streak(g.frame("soft", 0), x+5*math.Cos(a), gy+4*math.Sin(a), x+20*math.Cos(a), gy+16*math.Sin(a), 3, v.b.S, cGold, 0.5)
		}
		sc.put(g.frame("pickup", p.Lifted()), x, gy+3, order0+1, look{scale: 1 + 0.5*up, rot: 0.12 * math.Sin(v.clock*6)}, 0)
		return
	}
	order := 0.1
	if s < -0.2 {
		order = -0.1
	}
	if p.HasShovel() || p.Shovelling() && !w.Armed() {
		f, reach := 0, 3.0
		if p.Heaving() {
			f, reach = 1, 1.5
		}
		sc.put(g.frame("spade", d*2+f), x+co*reach, y+s*reach, order0+order, look{sink: l.sink}, 0)
		return
	}
	if !w.Armed() || p.Sick() { // empty hands
		return
	}
	gl := look{sink: l.sink}
	if p.Overheat {
		gl = look{sink: l.sink, tint: rgb{3.5, 0.9, 0.5}, all: 1}
	}
	k := 3.6
	if p.ShotT > 1 {
		k = 2.4
	}
	if p.SwingT > 0 {
		if k := float64(p.SwingT) / 10; p.Tool() == sim.TSock { // round and round, and bang
			a := p.Aim + 1.9*(k-0.5)
			sc.put(g.frame(gunNames[sim.TSock], sector(a, 16)), x+5*math.Cos(a), y+5*math.Sin(a), order0+order, gl, 0)
		} else if p.Tool() == sim.TBite {
			sc.put(g.frame(gunNames[sim.TBite], d), x+co*(13-5*k), y-3+s*(13-5*k), order0+0.2, look{sink: l.sink, scale: 0.75 + 0.5*math.Sin(k*math.Pi)}, 0)
		}
		sc.under.streak(g.frame("ring", 0), x+co*7-5, y+s*7, x+co*7+5, y+s*7, 8, v.b.S, cSnow, f32(p.SwingT)/14)
		return
	}
	if t := p.Tool(); p.ToolT > 0 && t > sim.TBaubles {
		jx, jy, out := rnd(-0.6, 0.6), rnd(-0.6, 0.6), 4.5
		if t == sim.THammer {
			jx, jy = jx*2+co*2*math.Sin(float64(p.ToolT)*1.6), jy+s*2*math.Sin(float64(p.ToolT)*1.6)
		}
		sc.put(g.frame(gunNames[t], d), x+co*out+jx, y+s*out+jy, order0+order, look{sink: l.sink, blood: f32(p.Blood * 0.5)}, 0)
		return
	}
	sc.put(g.frame(gunNames[p.Gun()], d), x+co*k, y+s*k, order0+order, gl, 0)
	if k := p.Charging(); k > 0 {
		c := rgb{1, 0.3, 0.55}
		if p.Gun() == sim.WBfg {
			c = rgb{0.3, 1, 0.35}
		}
		gx, gy := x+co*13+rnd(-k, k), y-6+s*11+rnd(-k, k)
		sc.add.sprite(g.frame("soft", 0), gx, gy, v.b.S, look{tint: c, alpha: f32(k), scale: 0.15 + 0.4*k})
		sc.add.sprite(g.frame("soft", 0), gx, gy, v.b.S, look{tint: cWhite, alpha: f32(k), scale: 0.15 * k})
	}
}

const liftTicks = 75

// Six ways to be a Santa: the sprites, how high the arms of each reach over the average, and the
// cloth. All wear red; brother bulk has taken a vow.
var (
	santaNames = [6]string{"santa0", "santa1", "santa2", "santa3", "santa4", "santa5"}
	carryNames = [6]string{"carry0", "carry1", "carry2", "carry3", "carry4", "carry5"}
	reachUp    = [6]float64{0, 3.6, -1.6, 0.5, 1.4, 0}
	robes      = [6]rgb{suits[0], suits[0], suits[0], suits[0], hex(0x8a4a22), suits[0]}
)

var pilotNames = [6]string{"pilot0", "pilot1", "pilot2", "pilot3", "pilot4", "pilot5"}

// The fireworks of the B.F.G. and the mecha.
var fireworks = [6]rgb{{1, 0.25, 0.2}, {0.3, 1, 0.4}, {1, 0.8, 0.25}, {0.4, 0.6, 1}, {1, 0.4, 0.9}, {0.5, 1, 1}}

// What tools/render draws it at, and how far up something of height 1 is on the picture.
const (
	mechaScale = 1.12
	viewZ      = 0.8
)

// torso is how far the upper part of m is from where it would be if it weighed nothing.
func torso(m *sim.Mecha) (dx, dy float64) {
	dx, dy = m.SX, m.SY+2.4*m.Dip
	if m.Pilot >= 0 {
		if m.Step > 0 { // up and over the foot that stands, and down onto the other one
			k := math.Sin(math.Pi * float64(m.Step) / float64(m.Long))
			s, c := math.Sincos(m.Hull)
			side := 1.8 * k * float64(1-2*m.Side) // positive is to the right
			dx, dy = dx-s*side, dy+c*side-2.2*k
		}
		if m.Crouch > 0 {
			dy += 4.5 * math.Sin(math.Min(1, (sim.CrouchTicks-float64(m.Crouch))/8)*math.Pi/2)
		}
		if k := float64(m.Boot) / sim.BootTicks; k > 0 { // it gets up
			dy += 3 * k * k
		}
	} else if m.Z == 0 {
		dy += 3
	}
	return
}

// onMecha is where a spot of the model of tools/render/mecha.go is in the world: x ahead, y to the side, z up.
func onMecha(m *sim.Mecha, x, y, z float64) (float64, float64, float64) {
	s, c := math.Sincos(float64(sector(m.Aim, 32)) * math.Pi / 16)
	dx, dy := torso(m)
	return m.X + dx + mechaScale*(x*c-y*s), m.Y + 3 + dy + mechaScale*(x*s+y*c), mechaScale * viewZ * (z + 2)
}

// queueLegs draws the legs of m, up px above the ground. A foot that stands is always exactly where it has been put down;
// what the picture of the leg lacks is hidden under the torso.
func (v *view) queueLegs(m *sim.Mecha, dx, up, order float64, l look, shade f32) {
	hx, hy := torso(m)
	sc.put(v.g.frame("mechahips", 0), m.X+dx+hx, m.Y+3-up+hy, order+0.01, l, shade)
	for i, f := range m.Feet {
		s, c := math.Sincos(float64(sector(f.A, 16)) * math.Pi / 8)
		q := ((f.X-m.X)*c + (f.Y-m.Y)*s) / mechaScale
		n := clamp(int(math.Round(q/2.6))+3, 0, 6)
		q = 2.6 * float64(n-3) * mechaScale
		h := 0.0 // how high this foot is, in px
		if i == m.Side && m.Step > 0 {
			h = 3.2 * math.Sin(math.Pi*math.Min(1, float64(m.Step)/float64(m.Long)/0.88))
		}
		k := 0
		if h > 1.4 {
			k, h = 7, h-3*mechaScale*viewZ
		}
		sd := sim.MechaHip * float64(2*i-1)
		near := 0.0
		if f.Y > m.Y {
			near = 0.005
		}
		sc.put(v.g.frame("mechaleg", sector(f.A, 16)*28+i*14+k+n), f.X+dx-q*c+sd*s, f.Y+3-up-h-q*s-sd*c, order+near, l, shade)
	}
}

func (v *view) queueMecha(w *sim.World, m *sim.Mecha, frame int) {
	g, S := v.g, v.b.S
	d := sector(m.Aim, 32)
	y := m.Y + 3 - m.Z
	order := m.Y + 3
	l := look{char: f32(0.6 * (1 - float64(m.HP)/sim.MechaHP))}
	if m.Doom > 0 && m.Doom/5%2 == 0 {
		l.flash = 0.6
	}
	top := g.frame("mecha", d)
	if m.Z > 0 {
		sway := math.Sin(m.Z/9) * 3
		v.marker(m.X, m.Y+2, 14, "soft", rgb{0.05, 0.05, 0.12}, 0.6)
		v.marker(m.X, m.Y+2, 15, "ring", cGold, 0.9)
		sc.put(g.frame("chute", 0), m.X+sway, y-22, order+500.1, look{scale: 1.9}, 0)
		v.queueLegs(m, sway, m.Z, order+499.9, l, 0)
		sc.put(top, m.X+sway, y, order+500, l, 0)
		return
	}
	lit := m.Doom == 0
	dx, dy := torso(m)
	if m.Pilot >= 0 {
		p := w.Players[m.Pilot]
		if p.DashT > 0 {
			up := 14 * math.Sin(float64(p.DashT)/11*math.Pi)
			y, order = y-up, order+6
		}
		ll := l
		if t := w.Map[sim.At(m.X, m.Y)]; t == sim.Water {
			ll.sink = 4
			dy += 3
		}
		v.marker(m.X, m.Y+3, 13, "ring", suits[p.Idx], 1)
		if s, c := math.Sincos(m.Aim); p.ShotT > 1 && lit { // the recoil
			dx, dy = dx-c*(0.6+0.6*math.Sin(v.clock*90)), dy-s*(0.6+0.6*math.Sin(v.clock*90))
		}
		lit = lit && (m.Boot == 0 || m.Boot < 30 && m.Boot/4%2 == 0) // flickers when it starts
		v.queueLegs(m, 0, m.Y+3-y, order, ll, 1)
		sc.put(top, m.X+dx, y+dy, order+0.02, l, 1)
		sc.put(g.frame(pilotNames[p.Idx%6], d), m.X+dx, y+dy, order+0.03, look{tint: robes[p.Idx%6], blood: f32(p.Blood * 0.5)}, 0)
	} else {
		if lit && !m.Empty() {
			v.marker(m.X, m.Y+3, 13+math.Sin(v.clock*4), "ring", cGold, 0.9)
		}
		v.queueLegs(m, 0, 0, order, l, 1)
		sc.put(top, m.X+dx, y+dy, order+0.02, l, 1)
	}
	if !lit {
		return
	}
	spot := func(i int, x, yy, z float64) { // a bulb, now and then
		if k := math.Sin(v.clock*5 + float64(i)*2.1); k > 0 {
			bx, by, bz := onMecha(m, x, yy, z)
			sc.add.sprite(g.frame("soft", 0), bx, by-bz-(m.Y+3-y), S, look{tint: bulbs[i%4], alpha: f32(k) * 0.55, scale: 0.17})
		}
	}
	for i := range 6 {
		a := ((float64(i)+0.5)/6 - 0.5) * 2.6
		for _, sd := range [2]float64{-1, 1} {
			spot(i+int(sd)+1, 0.2+5.4*math.Sin(a), sd*9.3, 16.7+4.5*math.Cos(a))
		}
	}
	for i := range 4 {
		spot(i, -3, (float64(i)-1.5)*1.3, 23)
	}
	if k := math.Sin(v.clock * 3); k > -0.5 {
		x, yy, z := onMecha(m, -3, 0, 25.5)
		sc.add.sprite(g.frame("soft", 0), x, yy-z-(m.Y+3-y), S, look{tint: cGold, alpha: f32(0.3 + 0.2*k), scale: 0.3})
	}
}

var gunNames = func() (n [sim.NWeapons]string) {
	for k := range n {
		n[k] = fmt.Sprintf("gun%d", k)
	}
	return
}()

func (v *view) queueZombie(w *sim.World, z *sim.Zombie) {
	k := 1 - float64(z.HP)/float64(max(1, z.MaxHP))
	l := look{blood: f32(0.12 + 0.5*k)}
	if z.Type == sim.Snowman {
		l.blood = f32(0.35 * k)
	}
	if z.Flash > 0 {
		l.flash = 0.75
	}
	if z.Burn > 0 {
		l.char = 0.65
	}
	f := int(z.Stride()*6) % 6
	if w.Frozen(z) {
		l.tint, l.all = rgb{0.7, 1.5, 2.3}, 1
		l.flash = 0.2
	} else if z.Bite > 0 {
		f = 6
		if z.Bite < 12 && z.Bite > 4 {
			f = 7
		}
	}
	y := z.Y + 3
	if t := w.Map[sim.At(z.X, z.Y)]; (t == sim.Pit || t == sim.Spike) && z.Type != sim.Boss {
		l.sink = 3.5
	}
	if z.Limp > 0 && !w.Frozen(z) { // drags one leg: down on it and up again, once in two cells
		k := 0.5 + 0.25*float64(min(2, z.Limp))
		dip := math.Max(0, math.Sin(z.Stride()*2*math.Pi))
		l.rot = math.Copysign(k*(0.06+0.3*dip), math.Cos(z.Look))
		y += 1.6 * k * dip
	}
	d := y
	if h := z.Height(w); h > 0 { // on a rock or a wall
		y -= 8 * h
		d += 6 * h
	}
	if z.Owner >= 0 {
		v.marker(z.X, y, 6.5, "ring", suits[z.Owner], 0.95)
	}
	sc.put(v.g.frame([5]string{"z0", "z1", "z2", "z3", "z4"}[z.Type], sector(z.Look, 8)*8+f), z.X, y, d, l, 1)
}

func (v *view) queueGhost(w *sim.World, p *sim.Player, frame int) {
	c := suits[p.Idx]
	bob := math.Sin(v.clock*4+float64(p.Idx)) * 1.5
	v.marker(p.X, p.Y, 7, "ring", c, 1)
	v.marker(p.X, p.Y, 1.6, "dot", c, 1)
	sc.put(v.g.frame("ghost", 0), p.X, p.Y-6+bob, p.Y+600, look{tint: c, alpha: 0.78}, 0)
}

// queueHerd draws the stampede, and before it comes the strip of snow that it is going to take.
func (v *view) queueHerd(w *sim.World) {
	h := &w.Herd
	if h.Warn > 0 {
		t := 1 - float64(h.Warn)/sim.HerdWarn
		a := f32(math.Min(1, t*5)) * f32(0.6+0.25*math.Sin(v.clock*11))
		red := rgb{1, 0.3, 0.12}
		sc.add.streak(v.g.frame("dot", 0), h.Mid, 0, h.Mid, ph, 2*sim.HerdHalf+12, v.b.S, red, a*0.12)
		for i := range 13 { // arrowheads running down
			y := math.Mod(float64(i)*20+v.clock*90, 260) - 10
			for _, x := range [3]float64{-0.62, 0, 0.62} {
				x = h.Mid + x*sim.HerdHalf
				for _, s := range [2]float64{-1, 1} {
					sc.over.streak(v.g.frame("dot", 0), x+s*8, y-6, x, y, 3, v.b.S, red, a)
					sc.add.streak(v.g.frame("dot", 0), x+s*8, y-6, x, y, 4, v.b.S, red, a*0.5)
				}
			}
		}
		for _, s := range [2]float64{-1, 1} {
			x := h.Mid + s*(sim.HerdHalf+6)
			sc.over.streak(v.g.frame("dot", 0), x, 0, x, ph, 2.2, v.b.S, red, a)
			sc.add.streak(v.g.frame("dot", 0), x, 0, x, ph, 4, v.b.S, red, a*0.4)
		}
	}
	for i := range h.Deer {
		d := &h.Deer[i]
		l := math.Hypot(d.VX, d.VY) + 1e-9
		f := int(d.Step*8) % 8
		y := d.Y + 3 - 8*d.Air
		if d.Air > 0.1 {
			v.marker(d.X, d.Y+2, 8, "soft", rgb{0.03, 0.03, 0.08}, 0.5)
		}
		// into the bend like a motorcycle; seen from the side that is no turn of the picture
		sc.put(v.g.frame("wild", sector(math.Atan2(d.VY, d.VX), 16)*8+f), d.X, y, d.Y+3+8*d.Air, look{rot: -0.42 * d.Lean * d.VY / l, tint: rgb{1.75, 1.6, 1.45}, all: 1}, f32(1-d.Air))
	}
}

// The team: pairs of reindeer in front of the sleigh, the traces of each pair reaching the one behind it.
const (
	pairGap  = 21.0
	pairSide = 4.5 // half the way between the two of a pair
)

func (v *view) queueSleigh(w *sim.World, frame int) {
	s := &w.Sleigh
	body, beast, n, pairs, left := "sleigh", "deer", w.Bays(), w.Pairs(), 0
	if s.Evil {
		body, beast, n = "evil", "hell", 2
	}
	if s.Dir < 0 {
		left = 1
	}
	half := float64(n)*5.5 + 1               // of the bed
	first := half + 32                       // where the last pair walks
	landed := !s.Evil && s.Y > sim.SleighY-1 // among the others
	// hides tells whether what stands from x0 to x1 in front of the seat has a Santa behind it.
	hides := func(x0, x1, y float64) f32 {
		for _, p := range w.Players {
			if dx := (p.X - s.X) * s.Dir; landed && !p.Dead && dx > x0 && dx < x1 && p.Y+3 < y && p.Y+3 > y-9 {
				return 0.72
			}
		}
		return 1
	}
	alpha := hides(-half-7, half+18, s.Y+7)
	base, ground := s.Y+7, s.Y+44
	if !s.Evil {
		ground = sim.SleighY + 6
	}
	if !landed {
		base = 1000
	}
	sway := func(phase float64) float64 {
		if landed {
			return 0
		}
		k := 2.0
		if !s.Evil {
			k *= math.Min(1, (sim.SleighY-s.Y)/12)
		}
		return k * math.Sin(float64(frame)/9+phase)
	}
	at := func(n string, i int, off, dy, phase, d float64, a f32, shade f32) {
		x := s.X + off*s.Dir
		if !landed {
			v.marker(x, ground+dy, 10, "soft", rgb{0.03, 0.03, 0.08}, 0.4)
			shade = 0
		}
		sc.put(v.g.frame(n, i), x, s.Y+8+dy+sway(phase), base+d, look{alpha: a}, shade)
	}
	for k := range pairs {
		off := first + float64(k)*pairGap
		for i, dy := range [2]float64{-pairSide, pairSide} {
			f := (frame/4 + k*2 + i*3) % 6
			if s.Parked {
				f = (frame/70 + k*5 + i*3) % 2
			}
			at(beast, left*6+f, off, dy, float64(k)/2, dy+float64(pairs-k)*0.01, hides(off-13, off+13, s.Y+7+dy), 1)
		}
	}
	for _, dy := range [2]float64{-pairSide, pairSide} { // the reins run from the hands of the driver to the leaders
		x, y := s.X+(half+7)*s.Dir, s.Y+8+sway(0)-12
		for k := range pairs {
			x2, y2 := s.X+(first+float64(k)*pairGap+5)*s.Dir, s.Y+8+dy+sway(float64(k)/2)-11.5
			sc.items = append(sc.items, item{d: base + dy + 0.05, rope: true, x: x, y: y, x2: x2, y2: y2})
			x, y = x2, y2
		}
	}
	at(body, left*b2i(!s.Evil)*6+left*b2i(s.Evil)+(n-1)*b2i(!s.Evil), 0, 0, 0, 0, alpha, 1)
	if !s.Evil {
		for i := range n {
			x, _, kind := w.Bay(i)
			if kind < 0 {
				continue
			}
			l := look{scale: 0.9}
			k := i + 7*int(w.Stage) + 41*w.NightNo
			dx, dy := l.settle(k, 1.5)
			for _, p := range w.Players { // the one p would get
				if do := w.Offer(p); (do == sim.DoShovel || do == sim.DoLoad) && w.BayNear(p) == i {
					l.tint, l.all, l.scale = suits[p.Idx], 0.6, l.scale*1.15
				}
			}
			sc.put(v.g.frame(goodsSprites[kind], k), x+dx, s.Y+8-5+dy+sway(0), base+0.1+float64(i)*0.001, l, 0)
		}
		sc.put(v.g.frame("rail", left*6+n-1), s.X, s.Y+8+sway(0), base+0.2, look{alpha: alpha}, 0)
	}
	if !s.Parked && rand.IntN(2) == 0 {
		c := cGold
		if s.Evil {
			c = rgb{1, 0.2, 0.05}
		}
		v.sparks(s.X-(half+4)*s.Dir, s.Y+6, 2, 1, 0.8, c)
	}
}

func (v *view) queueParticles() {
	g, S := v.g, v.b.S
	for i := range v.ps {
		p := &v.ps[i]
		x, y := p.x, p.y-p.z*0.8
		k := float64(p.life) / float64(p.max)
		switch p.k {
		case pDrop:
			sc.over.streak(g.frame("dot", 0), x-p.vx*0.9-0.3, y-(p.vy-p.vz*0.8)*0.9, x+p.size*0.6, y, p.size*0.9, S, cBlood.mul(1.1), 0.95)
		case pPuke:
			sc.over.streak(g.frame("dot", 0), x-p.vx*1.2-0.3, y-(p.vy-p.vz*0.8)*1.2, x+p.size*0.6, y, p.size*1.3, S, p.c, 0.95)
		case pPiece:
			sc.put(g.frame(p.name, p.i), x, y, p.y+3, v.pieceLook(p), 0.5)
		case pSpark:
			sc.add.streak(g.frame("soft", 0), x-p.vx*2, y-(p.vy-p.vz*0.8)*2, x+0.6, y, p.size*2, S, p.c, f32(math.Min(1, k*2)))
			sc.over.streak(g.frame("soft", 0), x-p.vx*2, y-(p.vy-p.vz*0.8)*2, x+0.6, y, p.size*2, S, p.c.mul(0.8), f32(k))
		case pFire:
			q := f32(math.Sin(math.Min(1, k*1.15) * math.Pi / 2))
			r := math.Max(0.5, p.size)
			c := rgb{p.c.r, p.c.g * (0.55 + 0.75*q), p.c.b * (0.3 + 1.6*q*q)}
			l := look{tint: c, alpha: q * 0.6, rot: p.rot, scale: r / 12}
			sc.add.sprite(g.frame("puff", p.i), x, y, S, l)
			l.alpha, l.tint = q*0.55, rgb{0.9, 0.35, 0.06}
			sc.over.sprite(g.frame("puff", p.i), x, y, S, l)
		default:
			a := 0.42 * k
			if p.k == pDust {
				a = 0.6 * k
			}
			sc.over.sprite(g.frame("puff", p.i), x, y, S, look{tint: p.c, alpha: f32(a), rot: p.rot, scale: math.Max(0.5, p.size) / 12})
		}
	}
	for _, a := range v.arcs {
		k := f32(a.t) / f32(a.max)
		px, py := a.x, a.y
		for i := 1; i <= 5; i++ { // lightning is never straight
			t := float64(i) / 5
			x, y := a.x+(a.x2-a.x)*t, a.y+(a.y2-a.y)*t
			if i < 5 {
				x, y = x+rnd(-3, 3), y+rnd(-3, 3)
			}
			sc.add.streak(g.frame("soft", 0), px, py, x, y, 4, S, bulbs[(a.i+i)%4], k)
			sc.add.streak(g.frame("soft", 0), px, py, x, y, 1.6, S, cWhite, k)
			px, py = x, y
		}
	}
	for _, t := range v.tracers {
		a := f32(math.Min(1, float64(t.t)/5))
		if t.c != (rgb{}) {
			sc.add.streak(g.frame("soft", 0), t.x, t.y, t.x2, t.y2, 4*t.w, S, t.c, a)
			sc.over.streak(g.frame("soft", 0), t.x, t.y, t.x2, t.y2, 2*t.w, S, t.c, a)
			continue
		}
		sc.add.streak(g.frame("soft", 0), t.x, t.y, t.x2, t.y2, 2.4*t.w, S, rgb{1, 0.75, 0.35}, a)
		sc.over.streak(g.frame("soft", 0), t.x, t.y, t.x2, t.y2, 2*t.w, S, rgb{1, 0.6, 0.15}, a)
		sc.add.sprite(g.frame("soft", 0), t.x, t.y, S, look{tint: rgb{1, 0.8, 0.45}, alpha: a, scale: 0.3 * t.w})
	}
}

func (v *view) queueLights(w *sim.World) {
	n := f32(v.night)
	flick := func(c int) f32 { return f32(0.85 + 0.15*math.Sin(v.clock*17+float64(c)*2.1)) }
	for _, l := range v.lamps {
		k := f32(l.life) / f32(l.max)
		v.lit(l.x, l.y, l.r, l.c.mul(k*(0.35+0.65*n)), l.r > 90, 0)
	}
	fires := 0
	for c, f := range w.Fire {
		if f > 0 {
			if fires++; fires%(1+v.fires/14) == 0 {
				x, y := sim.XY(c)
				v.lit(x, y+3, 62, rgb{1.3, 0.62, 0.2}.mul(flick(c)*(0.3+0.7*n)), fires < 5, 0)
			}
		}
	}
	for _, b := range w.Bundles {
		if b.Fuse > 0 {
			v.lit(b.X, b.Y, 50, rgb{1.4, 0.4, 0.15}.mul(flick(b.Fuse)), false, 0)
		}
	}
	for _, t := range w.Toys {
		switch {
		case t.Pulling():
			v.lit(t.X, t.Y, 90, rgb{0.7, 0.45, 1.6}, false, 0)
		case t.Kind == sim.ToyMissile, t.Kind == sim.ToyShell:
			v.lit(t.X, t.Y, 50, fireworks[t.N%len(fireworks)], false, 0)
		case t.Kind == sim.ToyCookie:
			v.lit(t.X, t.Y, 26, rgb{0.6, 0.4, 0.2}.mul(n), false, 0)
		}
	}
	for i, m := range w.Mechas {
		if c := bulbs[(int(v.clock*1.6)+i)%4]; m.Doom > 0 {
			v.lit(m.X, m.Y, 110, rgb{2, 0.3, 0.1}.mul(f32(m.Doom/5%2)), true, 0)
		} else {
			k := 0.1 + 0.5*n
			if m.Pilot >= 0 { // who has a lantern already
				k *= 0.4
			}
			v.lit(m.X, m.Y-m.Z+6, 75, rgb{0.35 + 0.5*c.r, 0.3 + 0.5*c.g, 0.25 + 0.5*c.b}.mul(k), false, 0)
		}
	}
	for _, r := range w.Rockets {
		v.lit(r.X, r.Y, 70, rgb{1.3, 0.8, 0.4}, false, 0)
	}
	for i := range w.Herd.Deer { // one cannot be run over by what one cannot see
		if d := &w.Herd.Deer[i]; i%8 == 2 {
			v.lit(d.X, d.Y, 80, rgb{0.3, 0.28, 0.24}.mul(n), false, 0)
		}
	}
	if w.Sleigh.On {
		c := rgb{1.1, 0.85, 0.45}
		if w.Sleigh.Evil {
			c = rgb{1.6, 0.15, 0.08}
		}
		v.lit(w.Sleigh.X, w.Sleigh.Y+30, 90, c.mul(0.3+0.7*n), false, 0)
	}
	for _, c := range w.Spawners[:w.NSpawners] { // day and night
		x, y := sim.XY(c)
		v.lit(x, y, 1.6*w.Aura(), cVomit, false, 0)
	}
	if n < 0.02 {
		return
	}
	for _, p := range w.Players {
		if p.Dead {
			v.lit(p.X, p.Y, 36, rgb{0.3, 0.5, 0.65}.mul(n), false, 0)
			continue
		}
		a := math.Mod(p.Aim, 2*math.Pi)
		v.lit(p.X, p.Y+2, 46, rgb{0.5, 0.41, 0.28}.mul(n), false, 0)
		v.lit(p.X, p.Y+2, 175, rgb{0.95, 0.86, 0.68}.mul(n), true, 10+a)
		if p.RageT > 0 {
			v.lit(p.X, p.Y, 70, rgb{1.5, 0.15, 0.1}.mul(n), false, 0)
		}
	}
	burning := 0
	for _, z := range w.Zombies {
		if z.Burn > 0 {
			if burning++; burning < 16 {
				v.lit(z.X, z.Y, 44, rgb{1.1, 0.5, 0.15}.mul(n*flick(z.Cell)), false, 0)
			}
		}
		if z.Type == sim.Boss {
			v.lit(z.X, z.Y+4, 80, rgb{1.2, 0.18, 0.08}.mul(n), false, 0)
		}
	}
	if w.TreeHP > 0 {
		k := 0.45 + 0.55*float64(w.TreeHP)/float64(w.TreeMax)
		v.lit(sim.W*sim.Cell/2, sim.H*sim.Cell/2-10, 120, rgb{1.25, 0.8, 0.38}.mul(f32(k)*n*flick(7)), false, 0)
	}
	for c, t := range w.Map {
		if t == sim.Parcel { // seen from far away, by everybody
			x, y := sim.XY(c)
			i := (int(v.clock*1.7) + c) % 4
			f := f32(math.Mod(v.clock*1.7, 1))
			now, then := bulbs[i], bulbs[(i+1)%4]
			mix := rgb{now.r*(1-f) + then.r*f, now.g*(1-f) + then.g*f, now.b*(1-f) + then.b*f}
			k := f32(1.35)
			if u := w.Unwrapping(c); u >= 0 {
				k += f32(u) * f32(0.8+0.8*math.Sin(v.clock*(18+22*u)))
			}
			if w.Under(c) == sim.Tree {
				v.lit(x, y+4, 88, mix.mul(k*(0.12+0.88*n)), true, 0)
			} else { // hung on a wall, often in rows: a glow on both sides of it
				v.lit(x, y+4, 48, mix.mul(k*0.6*(0.12+0.88*n)), false, 0)
			}
		}
	}
	for _, d := range w.Drops {
		if d.K < 0 {
			v.lit(d.X, d.Y+4, 34, rgb{0.8, 0.6, 0.25}.mul(n), false, 0)
		}
	}
	for _, p := range w.Players {
		if p.LiftT > 0 {
			v.lit(p.X, p.Y, 60, rgb{1.3, 1, 0.45}.mul(0.3+0.7*n), false, 0)
		}
	}
	for _, c := range w.Spawners[:w.NSpawners] {
		x, y := sim.XY(c)
		v.lit(x, y, 48, rgb{1, 0.08, 0.06}.mul(n*flick(c)), false, 0)
	}
}
