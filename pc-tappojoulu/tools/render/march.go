// Command render models every sprite of Tappojoulu as signed distance fields and ray marches them
// into texture atlases: colour, normals + height, masks (suit, blood order) and glow.
package main

import (
	"image"
	"image/color"
	"math"
)

type v3 struct{ x, y, z float64 }

func v(x, y, z float64) v3          { return v3{x, y, z} }
func (a v3) add(b v3) v3            { return v3{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a v3) sub(b v3) v3            { return v3{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a v3) mul(k float64) v3       { return v3{a.x * k, a.y * k, a.z * k} }
func (a v3) dot(b v3) float64       { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a v3) len() float64           { return math.Sqrt(a.dot(a)) }
func (a v3) norm() v3               { return a.mul(1 / (a.len() + 1e-12)) }
func mix(a, b v3, k float64) v3     { return a.add(b.sub(a).mul(k)) }
func clamp(x, a, b float64) float64 { return math.Max(a, math.Min(b, x)) }
func smooth(a, b, x float64) float64 {
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

func rotZ(p v3, a float64) v3 {
	s, c := math.Sincos(a)
	return v3{p.x*c - p.y*s, p.x*s + p.y*c, p.z}
}
func rotY(p v3, a float64) v3 {
	s, c := math.Sincos(a)
	return v3{p.x*c + p.z*s, p.y, -p.x*s + p.z*c}
}
func rotX(p v3, a float64) v3 {
	s, c := math.Sincos(a)
	return v3{p.x, p.y*c - p.z*s, p.y*s + p.z*c}
}

func hash(x, y, z int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*2147483647
	h = (h ^ h>>13) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / 0xffffff
}

func noise(p v3) float64 {
	fx, fy, fz := math.Floor(p.x), math.Floor(p.y), math.Floor(p.z)
	x, y, z := int(fx), int(fy), int(fz)
	s := func(t float64) float64 { return t * t * (3 - 2*t) }
	u, w, q := s(p.x-fx), s(p.y-fy), s(p.z-fz)
	l := func(a, b, t float64) float64 { return a + (b-a)*t }
	return l(l(l(hash(x, y, z), hash(x+1, y, z), u), l(hash(x, y+1, z), hash(x+1, y+1, z), u), w),
		l(l(hash(x, y, z+1), hash(x+1, y, z+1), u), l(hash(x, y+1, z+1), hash(x+1, y+1, z+1), u), w), q)
}

func fbm(p v3) float64 { return noise(p)*0.55 + noise(p.mul(2.1))*0.29 + noise(p.mul(4.3))*0.16 }

type mat struct {
	col  v3
	suit bool
	gear bool // drawn even if the model shows nothing else, see model.only
	glow v3
	bump float64 // surface roughness, model units
	freq float64
	tex  func(p v3) v3
}

type prim struct {
	f func(p v3) float64
	m *mat
	k float64 // blend radius with what came before
}

type model struct {
	ps   []prim
	snow float64 // 0..1: how much snow lies on upward faces
	cut  func(p v3) float64
	top  float64
	only bool // show the gear only, minus what the rest hides of it
}

func (m *model) add(mt *mat, k float64, f func(p v3) float64) *model {
	m.ps = append(m.ps, prim{f, mt, k})
	return m
}

func ell(c, r v3) func(v3) float64 {
	return func(p v3) float64 {
		q := p.sub(c)
		a := v3{q.x / r.x, q.y / r.y, q.z / r.z}
		b := v3{a.x / r.x, a.y / r.y, a.z / r.z}
		k0 := a.len()
		return k0 * (k0 - 1) / (b.len() + 1e-9)
	}
}
func ball(c v3, r float64) func(v3) float64 {
	return func(p v3) float64 { return p.sub(c).len() - r }
}

// limb is a capsule whose radius goes from ra at a to rb at b.
func limb(a, b v3, ra, rb float64) func(v3) float64 {
	d := b.sub(a)
	dd := d.dot(d) + 1e-9
	return func(p v3) float64 {
		t := clamp(p.sub(a).dot(d)/dd, 0, 1)
		return p.sub(a.add(d.mul(t))).len() - (ra + (rb-ra)*t)
	}
}
func box(c, h v3, r float64) func(v3) float64 {
	return func(p v3) float64 {
		q := p.sub(c)
		x, y, z := math.Abs(q.x)-h.x+r, math.Abs(q.y)-h.y+r, math.Abs(q.z)-h.z+r
		o := v3{math.Max(x, 0), math.Max(y, 0), math.Max(z, 0)}.len()
		return o + math.Min(math.Max(x, math.Max(y, z)), 0) - r
	}
}
func ring(c v3, R, rx, r float64) func(v3) float64 { // lies flat; rx stretches it sideways
	return func(p v3) float64 {
		q := p.sub(c)
		q.y /= rx
		a := math.Hypot(q.x, q.y) - R
		return math.Hypot(a, q.z) - r
	}
}

// tube is a cylinder along x with flat ends.
func tube(x0, x1, y, z, r float64) func(v3) float64 { return cone(x0, x1, y, z, r, r) }

func cone(x0, x1, y, z, r0, r1 float64) func(v3) float64 {
	return func(p v3) float64 {
		t := clamp((p.x-x0)/(x1-x0), 0, 1)
		return math.Max(math.Hypot(p.y-y, p.z-z)-(r0+(r1-r0)*t), math.Max(x0-p.x, p.x-x1))
	}
}

// poly is the distance to a polygon in the plane.
func poly(pts [][2]float64, x, y float64) float64 {
	d, s := math.Inf(1), 1.0
	for i, a := range pts {
		b := pts[(i+len(pts)-1)%len(pts)]
		ex, ey, wx, wy := b[0]-a[0], b[1]-a[1], x-a[0], y-a[1]
		t := clamp((wx*ex+wy*ey)/(ex*ex+ey*ey), 0, 1)
		d = math.Min(d, math.Hypot(wx-ex*t, wy-ey*t))
		if c1, c2, c3 := y >= a[1], y < b[1], ex*wy > ey*wx; c1 && c2 && c3 || !c1 && !c2 && !c3 {
			s = -s
		}
	}
	return s * d
}

func slab(d, e, r float64) float64 { // a flat shape at distance d, e above its face
	d, e = d+r, e+r
	return math.Min(math.Max(d, e), 0) + math.Hypot(math.Max(d, 0), math.Max(e, 0)) - r
}

// side is a profile (x, z) as thick as 2*h, with edges rounded by r; plate lies flat instead (x, y).
func side(h, r float64, pts ...[2]float64) func(v3) float64 {
	return func(p v3) float64 { return slab(poly(pts, p.x, p.z), math.Abs(p.y)-h, r) }
}

func plate(z, h, r float64, pts ...[2]float64) func(v3) float64 {
	return func(p v3) float64 { return slab(poly(pts, p.x, p.y), math.Abs(p.z-z)-h, r) }
}

func at(c v3, rz, ry float64, f func(v3) float64) func(v3) float64 {
	return func(p v3) float64 { return f(rotY(rotZ(p.sub(c), -rz), -ry)) }
}

func (m *model) eval(p v3) (float64, *mat) {
	d, best := 1e9, 1e9
	var bm *mat
	for i := range m.ps {
		q := &m.ps[i]
		e := q.f(p)
		if e < best {
			best, bm = e, q.m
		}
		if q.k > 0 && math.Abs(d-e) < q.k {
			h := (q.k - math.Abs(d-e)) / q.k
			d = math.Min(d, e) - h*h*q.k/4
		} else {
			d = math.Min(d, e)
		}
	}
	if bm != nil && bm.bump > 0 && d < 1 {
		d += (fbm(p.mul(bm.freq)) - 0.5) * bm.bump
	}
	if m.cut != nil {
		d = math.Max(d, -m.cut(p))
	}
	return d, bm
}

const (
	pxu  = 4   // pixels per game pixel
	tilt = 0.8 // how far up the screen one unit of height goes
	hmax = 40.0
)

type frame struct {
	name                   string
	w, h, ox, oy           int // size; anchor (ground point) inside the frame
	x, y                   int // place in the atlas
	alb, nrm, mask, glowed *image.NRGBA
}

type view struct {
	heading float64
	lie     float64 // rotate the model down onto its back by this angle
	roll    float64 // lean the top away from the camera, to show the side
	lift    float64
	scale   float64
	size    int // half size of the canvas, pixels
}

func render(name string, m *model, vw view) *frame {
	if vw.scale == 0 {
		vw.scale = 1
	}
	n := vw.size * 2
	f := &frame{name: name, w: n, h: n, ox: n / 2, oy: n * 3 / 4}
	f.alloc()
	dir := v(0, -tilt, -1).norm()
	local := func(p v3) v3 {
		p.z -= vw.lift
		if vw.roll != 0 {
			p = rotX(p, -vw.roll)
		}
		p = rotZ(p, -vw.heading)
		if vw.lie != 0 {
			p = rotY(p, vw.lie)
		}
		return p.mul(1 / vw.scale)
	}
	top := m.top
	if top == 0 {
		top = 24
	}
	top = top*vw.scale + vw.lift
	const ss = 2
	for y := range n {
		for x := range n {
			var col, nor, glow v3
			var hgt, suit, ord float64
			hits := 0
			for s := range ss * ss {
				sx := (float64(x-f.ox) + (float64(s%ss)+0.5)/ss) / pxu
				sy := (float64(y-f.oy) + (float64(s/ss)+0.5)/ss) / pxu
				p := v(sx, sy+tilt*top, top)
				var mt *mat
				hit := false
				for range 90 {
					var d float64
					d, mt = m.eval(local(p))
					d *= vw.scale
					if d < 0.03 {
						hit = true
						break
					}
					p = p.add(dir.mul(math.Min(d*0.8, 6)))
					if p.z < -8 {
						break
					}
				}
				if !hit || mt == nil || m.only && !mt.gear {
					continue
				}
				hits++
				q := local(p)
				e := 0.06 / vw.scale * 1.5
				g := func(p v3) float64 { d, _ := m.eval(local(p)); return d }
				e *= vw.scale
				nn := v(g(p.add(v(e, 0, 0)))-g(p.sub(v(e, 0, 0))), g(p.add(v(0, e, 0)))-g(p.sub(v(0, e, 0))), g(p.add(v(0, 0, e)))-g(p.sub(v(0, 0, e)))).norm()
				ao := 1.0
				for i := 1; i <= 4; i++ {
					h := float64(i) * 0.55
					ao -= (h - g(p.add(nn.mul(h)))*vw.scale) * 0.28 / float64(i)
				}
				ao = clamp(ao, 0, 1)
				ao *= 0.6 + 0.4*smooth(-1, 3, p.z) // contact darkening
				c := mt.col
				if mt.tex != nil {
					c = mt.tex(q)
				}
				su := mt.suit
				if m.snow > 0 && nn.z > 1.05-m.snow+0.35*(fbm(q.mul(0.9))-0.5) {
					c, su = v(0.93, 0.96, 1), false
				}
				c = c.mul(0.35 + 0.65*ao)
				col, nor, glow = col.add(c), nor.add(nn), glow.add(mt.glow)
				hgt += p.z
				if su {
					suit++
				}
				ord += clamp(fbm(q.mul(0.55))*1.25-0.12+0.12*smooth(0, 14, q.z)-0.1*smooth(-1, 3, q.x), 0.02, 1)
			}
			if hits == 0 {
				continue
			}
			k := 1 / float64(hits)
			nor = nor.norm()
			a := uint8(255 * hits / (ss * ss))
			f.alb.SetNRGBA(x, y, color.NRGBA{b8(col.x * k), b8(col.y * k), b8(col.z * k), a})
			f.nrm.SetNRGBA(x, y, color.NRGBA{b8(nor.x*.5 + .5), b8(nor.y*.5 + .5), b8(hgt * k / hmax), 255})
			f.mask.SetNRGBA(x, y, color.NRGBA{b8(suit * k), b8(ord * k), 0, 255})
			f.glowed.SetNRGBA(x, y, color.NRGBA{b8(glow.x * k), b8(glow.y * k), b8(glow.z * k), 255})
		}
	}
	return f.trim()
}

func b8(x float64) uint8 { return uint8(clamp(x, 0, 1)*255 + 0.5) }

func (f *frame) alloc() {
	r := image.Rect(0, 0, f.w, f.h)
	f.alb, f.nrm, f.mask, f.glowed = image.NewNRGBA(r), image.NewNRGBA(r), image.NewNRGBA(r), image.NewNRGBA(r)
}

func (f *frame) trim() *frame {
	x0, y0, x1, y1 := f.w, f.h, 0, 0
	for y := range f.h {
		for x := range f.w {
			if f.alb.NRGBAAt(x, y).A > 0 {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x+1), max(y1, y+1)
			}
		}
	}
	if x1 <= x0 {
		panic("empty sprite " + f.name)
	}
	g := &frame{name: f.name, w: x1 - x0, h: y1 - y0, ox: f.ox - x0, oy: f.oy - y0}
	g.alloc()
	for y := range g.h {
		for x := range g.w {
			g.alb.SetNRGBA(x, y, f.alb.NRGBAAt(x+x0, y+y0))
			g.nrm.SetNRGBA(x, y, f.nrm.NRGBAAt(x+x0, y+y0))
			g.mask.SetNRGBA(x, y, f.mask.NRGBAAt(x+x0, y+y0))
			g.glowed.SetNRGBA(x, y, f.glowed.NRGBAAt(x+x0, y+y0))
		}
	}
	return g
}
