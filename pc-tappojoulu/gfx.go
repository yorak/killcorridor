package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"log"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"tappojoulu/sim"
)

//go:embed assets/*.png assets/atlas.json assets/shaders/*.kage assets/fonts/*.ttf
var assets embed.FS

type f32 = float32
type rgb struct{ r, g, b f32 }

func hex(v uint32) rgb { return rgb{f32(v>>16&255) / 255, f32(v>>8&255) / 255, f32(v&255) / 255} }
func (c rgb) mul(k f32) rgb {
	return rgb{c.r * k, c.g * k, c.b * k}
}
func (c rgb) scale(a f32) (s ebiten.ColorScale) {
	s.Scale(c.r, c.g, c.b, 1)
	s.ScaleAlpha(a)
	return
}

// frame is one sprite in the atlas; ox, oy is its ground point.
type frame struct{ x, y, w, h, ox, oy f32 }

type gfx struct {
	albedo, normal, mask, glow *ebiten.Image
	at                         map[string][]frame
	sh                         map[string]*ebiten.Shader
	hud, logo                  *text.GoTextFaceSource
	faces                      map[string]*text.GoTextFace
}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func loadGfx() *gfx {
	g := &gfx{at: map[string][]frame{}, sh: map[string]*ebiten.Shader{}, faces: map[string]*text.GoTextFace{}}
	names := []string{"albedo", "normal", "mask", "glow"}
	var imgs [4]image.Image
	var wg sync.WaitGroup
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := must(assets.ReadFile("assets/" + n + ".png"))
			im, _, err := image.Decode(bytes.NewReader(b))
			imgs[i] = must(im, err)
		}()
	}
	wg.Wait()
	// Unmanaged: these are atlases already, and stay out of Ebitengine's own one.
	up := func(i int) *ebiten.Image {
		return ebiten.NewImageFromImageWithOptions(imgs[i], &ebiten.NewImageFromImageOptions{Unmanaged: true})
	}
	g.albedo, g.normal, g.mask, g.glow = up(0), up(1), up(2), up(3)
	sc.shiny = map[f32]bool{}
	var meta map[string][][6]int
	if err := json.Unmarshal(must(assets.ReadFile("assets/atlas.json")), &meta); err != nil {
		log.Fatal(err)
	}
	for n, fs := range meta {
		for _, f := range fs {
			if glows(imgs[3], image.Rect(f[0], f[1], f[0]+f[2], f[1]+f[3])) {
				sc.shiny[key(f32(f[0]), f32(f[1]))] = true
			}
			g.at[n] = append(g.at[n], frame{f32(f[0]), f32(f[1]), f32(f[2]), f32(f[3]), f32(f[4]), f32(f[5])})
		}
	}
	for _, n := range []string{"ground", "albedo", "normal", "glow", "shadow", "light", "final", "scale"} {
		s, err := ebiten.NewShader(must(assets.ReadFile("assets/shaders/" + n + ".kage")))
		if err != nil {
			log.Fatal(n, ": ", err)
		}
		g.sh[n] = s
	}
	g.hud = must(text.NewGoTextFaceSource(bytes.NewReader(must(assets.ReadFile("assets/fonts/hud.ttf")))))
	g.logo = must(text.NewGoTextFaceSource(bytes.NewReader(must(assets.ReadFile("assets/fonts/logo.ttf")))))
	return g
}

// glows tells if anything in r shines.
func glows(im image.Image, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if r, g, b, _ := im.At(x, y).RGBA(); r|g|b > 0 {
				return true
			}
		}
	}
	return false
}

func (g *gfx) frame(n string, i int) frame {
	fs := g.at[n]
	if len(fs) == 0 {
		panic("no sprite " + n)
	}
	return fs[((i%len(fs))+len(fs))%len(fs)]
}

// ---------------- text ----------------

type align int

const (
	left align = iota
	center
	right
)

func (g *gfx) face(src *text.GoTextFaceSource, size float64) *text.GoTextFace {
	k := fmt.Sprintf("%p%v", src, size)
	f := g.faces[k]
	if f == nil {
		f = &text.GoTextFace{Source: src, Size: size}
		g.faces[k] = f
	}
	return f
}

func (g *gfx) write(dst *ebiten.Image, s string, x, y, size float64, al align, c rgb, a f32) {
	g.print(dst, g.hud, s, x, y, size, al, c, a)
}

func (g *gfx) print(dst *ebiten.Image, src *text.GoTextFaceSource, s string, x, y, size float64, al align, c rgb, a f32) {
	op := &text.DrawOptions{}
	op.PrimaryAlign = text.Align(al)
	op.GeoM.Translate(x, y)
	op.ColorScale = c.scale(a)
	op.Filter = ebiten.FilterLinear
	text.Draw(dst, s, g.face(src, size), op)
}

// width is how wide write makes s.
func (g *gfx) width(s string, size float64) float64 { return text.Advance(s, g.face(g.hud, size)) }

// writeS adds a dark edge, for text over the battlefield.
func (g *gfx) writeS(dst *ebiten.Image, s string, x, y, size float64, al align, c rgb, a f32) {
	o := math.Max(1.5, size/22)
	for _, d := range [4][2]float64{{-o, 0}, {o, 0}, {0, -o}, {0, o * 1.6}} {
		g.write(dst, s, x+d[0], y+d[1], size, al, rgb{}, a*0.75)
	}
	g.write(dst, s, x, y, size, al, c, a)
}

func fill(dst *ebiten.Image, x, y, w, h float64, c rgb, a f32) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w, h)
	op.GeoM.Translate(x, y)
	op.ColorScale = c.scale(a)
	dst.DrawImage(white, op)
}

var white = func() *ebiten.Image {
	i := ebiten.NewImage(3, 3)
	i.Fill(image.White)
	return i.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
}()

// ---------------- quads ----------------

// look is everything the sprite shaders can do to a sprite.
type look struct {
	tint       rgb
	alpha      f32
	blood      f32
	flash      f32
	char       f32
	all        f32 // 1 = tint the whole sprite, not only the suit
	scale, rot float64
	sink       float64 // game pixels below ground; the hidden part is cut off
	add        bool
}

type batch struct {
	v []ebiten.Vertex
	i []uint32
}

func (b *batch) reset() { b.v, b.i = b.v[:0], b.i[:0] }

func (b *batch) push(p [4][2]f32, s [4][2]f32, c, u [4]f32) {
	n := uint32(len(b.v))
	for k := range 4 {
		b.v = append(b.v, ebiten.Vertex{DstX: p[k][0], DstY: p[k][1], SrcX: s[k][0], SrcY: s[k][1],
			ColorR: c[0], ColorG: c[1], ColorB: c[2], ColorA: c[3], Custom0: u[0], Custom1: u[1], Custom2: u[2], Custom3: u[3]})
	}
	b.i = append(b.i, n, n+1, n+2, n+1, n+3, n+2)
}

// sprite queues f with its ground point at (x, y) game pixels. S is the render scale.
func (b *batch) sprite(f frame, x, y float64, S float64, l look) {
	k := S / 4
	if l.scale != 0 {
		k *= l.scale
	}
	x0, y0, x1, y1 := float64(-f.ox)*k, float64(-f.oy)*k, float64(f.w-f.ox)*k, float64(f.h-f.oy)*k
	sy1 := f.y + f.h
	if l.sink > 0 {
		d := l.sink * 0.8 * S
		y0 += d
		y1 += d
		if lim := 2.2 * S; y1 > lim {
			sy1 -= f32((y1 - lim) / k)
			y1 = lim
		}
		if y1 <= y0 {
			return
		}
	}
	s, c := math.Sincos(l.rot)
	at := func(px, py float64) [2]f32 { return [2]f32{f32(x*S + px*c - py*s), f32(y*S + px*s + py*c)} }
	b.push([4][2]f32{at(x0, y0), at(x1, y0), at(x0, y1), at(x1, y1)},
		[4][2]f32{{f.x, f.y}, {f.x + f.w, f.y}, {f.x, sy1}, {f.x + f.w, sy1}},
		[4]f32{l.tint.r, l.tint.g, l.tint.b, l.alpha}, [4]f32{l.blood, l.flash, l.char, l.all})
}

// shadow queues f's silhouette thrown over the ground.
func (b *batch) shadow(f frame, x, y, S, dx, dy float64, a f32, sc float64) {
	k := S / 4
	if sc != 0 {
		k *= sc
	}
	at := func(px, py float64) [2]f32 { // py < 0 is up the sprite
		return [2]f32{f32(x*S + px - py*dx), f32(y*S - py*dy + math.Max(0, py)*0.3)}
	}
	x0, y0, x1, y1 := float64(-f.ox)*k, float64(-f.oy)*k, float64(f.w-f.ox)*k, float64(f.h-f.oy)*k
	b.push([4][2]f32{at(x0, y0), at(x1, y0), at(x0, y1), at(x1, y1)},
		[4][2]f32{{f.x, f.y}, {f.x + f.w, f.y}, {f.x, f.y + f.h}, {f.x + f.w, f.y + f.h}},
		[4]f32{0.01, 0.015, 0.05, a}, [4]f32{})
}

// streak queues a stretched quad between two points.
func (b *batch) streak(f frame, x, y, x2, y2, wide, S float64, c rgb, a f32) {
	d := math.Hypot(x2-x, y2-y) + 1e-6
	nx, ny := -(y2-y)/d*wide/2, (x2-x)/d*wide/2
	at := func(px, py float64) [2]f32 { return [2]f32{f32(px * S), f32(py * S)} }
	b.push([4][2]f32{at(x+nx, y+ny), at(x2+nx, y2+ny), at(x-nx, y-ny), at(x2-nx, y2-ny)},
		[4][2]f32{{f.x, f.y}, {f.x + f.w, f.y}, {f.x, f.y + f.h}, {f.x + f.w, f.y + f.h}},
		[4]f32{c.r, c.g, c.b, a}, [4]f32{0, 0, 0, 1})
}

func (b *batch) draw(dst *ebiten.Image, sh *ebiten.Shader, s0, s1 *ebiten.Image, blend ebiten.Blend, un map[string]any) {
	if len(b.i) == 0 {
		return
	}
	dst.DrawTrianglesShader32(b.v, b.i, sh, &ebiten.DrawTrianglesShaderOptions{Images: [4]*ebiten.Image{s0, s1}, Blend: blend, Uniforms: un})
}

func (g *gfx) full(dst *ebiten.Image, name string, un map[string]any, src ...*ebiten.Image) {
	w, h := f32(dst.Bounds().Dx()), f32(dst.Bounds().Dy())
	var b batch
	b.push([4][2]f32{{0, 0}, {w, 0}, {0, h}, {w, h}}, [4][2]f32{}, [4]f32{}, [4]f32{})
	op := &ebiten.DrawTrianglesShaderOptions{Uniforms: un, Blend: ebiten.BlendCopy}
	copy(op.Images[:], src)
	dst.DrawTrianglesShader32(b.v, b.i, g.sh[name], op)
}

// ---------------- render targets ----------------

type buffers struct {
	S                           float64
	groundA, groundN            *ebiten.Image
	decalA, decalN              *ebiten.Image
	baseA, baseN                *ebiten.Image // the decals on the ground
	colour, normal, light, glow *ebiten.Image
	final                       *ebiten.Image
	bloom                       [4]*ebiten.Image
	mapA, mapB, occ             *ebiten.Image
	pixA, pixB, pixO            []byte
}

func newBuffers(S float64) *buffers {
	w, h := int(pw*S), int(ph*S)
	n := func(w, h int) *ebiten.Image {
		return ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
	}
	b := &buffers{S: S, groundA: n(w, h), groundN: n(w, h), decalA: n(w, h), decalN: n(w, h),
		baseA: n(w, h), baseN: n(w, h),
		colour: n(w, h), normal: n(w, h), light: n(w, h), glow: n(w, h), final: n(w, h),
		mapA: n(sim.W, sim.H), mapB: n(sim.W, sim.H), occ: n(sim.W, sim.H),
		pixA: make([]byte, sim.NC*4), pixB: make([]byte, sim.NC*4), pixO: make([]byte, sim.NC*4)}
	for i := range b.bloom {
		b.bloom[i] = n(w>>(i+1), h>>(i+1))
	}
	return b
}

func (b *buffers) free() {
	for _, i := range []*ebiten.Image{b.groundA, b.groundN, b.decalA, b.decalN, b.baseA, b.baseN, b.colour, b.normal, b.light, b.glow, b.final,
		b.mapA, b.mapB, b.occ, b.bloom[0], b.bloom[1], b.bloom[2], b.bloom[3]} {
		i.Deallocate()
	}
}

// scaleTo stretches src over all of dst.
func (g *gfx) scaleTo(dst, src *ebiten.Image, k f32, blend ebiten.Blend) {
	var m ebiten.GeoM
	m.Scale(float64(dst.Bounds().Dx())/float64(src.Bounds().Dx()), float64(dst.Bounds().Dy())/float64(src.Bounds().Dy()))
	g.stretch(dst, src, m, k, blend)
}

func (g *gfx) stretch(dst, src *ebiten.Image, m ebiten.GeoM, k f32, blend ebiten.Blend) {
	w, h := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	at := func(x, y float64) [2]f32 {
		x, y = m.Apply(x, y)
		return [2]f32{f32(x), f32(y)}
	}
	var b batch
	b.push([4][2]f32{at(0, 0), at(w, 0), at(0, h), at(w, h)}, [4][2]f32{{0, 0}, {f32(w), 0}, {0, f32(h)}, {f32(w), f32(h)}}, [4]f32{k, k, k, k}, [4]f32{})
	b.draw(dst, g.sh["scale"], src, nil, blend, nil)
}
