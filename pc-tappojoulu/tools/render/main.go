package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
)

type job struct {
	name string
	f    func() *frame
}

var jobs []job

func add(name string, i int, m func() *model, vw view) {
	n := fmt.Sprintf("%s/%03d", name, i)
	jobs = append(jobs, job{n, func() *frame { return render(n, m(), vw) }})
}

func flat(name string, i, size int, f func(x, y float64) (h, a float64, c v3)) { // splats, puffs, dots
	n := fmt.Sprintf("%s/%03d", name, i)
	jobs = append(jobs, job{n, func() *frame {
		fr := &frame{name: n, w: size, h: size, ox: size / 2, oy: size / 2}
		fr.alloc()
		s := func(x int) float64 { return (float64(x)+0.5)/float64(size)*2 - 1 }
		for y := range size {
			for x := range size {
				h, a, c := f(s(x), s(y))
				if a <= 0.004 {
					continue
				}
				e := 2 / float64(size)
				hx, _, _ := f(s(x)+e, s(y))
				hy, _, _ := f(s(x), s(y)+e)
				nn := v((h-hx)*5, (h-hy)*5, 1).norm()
				fr.alb.SetNRGBA(x, y, color.NRGBA{b8(c.x), b8(c.y), b8(c.z), b8(a)})
				fr.nrm.SetNRGBA(x, y, color.NRGBA{b8(nn.x*.5 + .5), b8(nn.y*.5 + .5), 0, 255})
				fr.mask.SetNRGBA(x, y, color.NRGBA{0, 255, 0, 255})
				fr.glowed.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 255})
			}
		}
		return fr.trim()
	}})
}

func splat(name string, i, size int, streak bool) {
	r := rand.New(rand.NewSource(int64(i*77 + size)))
	type b struct{ x, y, r float64 }
	var bs []b
	for range 7 {
		bs = append(bs, b{r.NormFloat64() * 0.13, r.NormFloat64() * 0.13, 0.12 + r.Float64()*0.13})
	}
	for range 34 {
		a, d := r.Float64()*2*math.Pi, 0.25+r.Float64()*0.62
		if streak {
			a = r.NormFloat64() * 0.28
			d = r.Float64() * 0.95
		}
		q := (0.02 + r.Float64()*0.075) * (1.15 - d)
		n := 1 + r.Intn(4)
		for k := range n { // drops with tails
			t := d + float64(k)*q*0.9
			bs = append(bs, b{math.Cos(a) * t, math.Sin(a) * t, q * (1 - float64(k)*0.2)})
		}
	}
	if streak {
		for k := range bs {
			bs[k].x -= 0.45
			if k < 7 {
				bs[k].r *= 0.7
			}
		}
	}
	flat(name, i, size, func(x, y float64) (float64, float64, v3) {
		s := 0.0
		wx := x + (noise(v(x*9, y*9, float64(i)))-0.5)*0.05
		wy := y + (noise(v(x*9, y*9, float64(i)+50))-0.5)*0.05
		for _, q := range bs {
			d := ((wx-q.x)*(wx-q.x) + (wy-q.y)*(wy-q.y)) / (q.r * q.r)
			if d < 4 {
				s += (1 - d/4) * (1 - d/4)
			}
		}
		h := smooth(0.35, 1.3, s)
		a := smooth(0.38, 0.5, s)
		return h * 0.12, a * 0.95, mix(v(0.5, 0.012, 0.02), v(0.26, 0.0, 0.012), h)
	})
}

func main() {
	out := "assets"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	dirs := func(n int) func(d int) float64 {
		return func(d int) float64 { return float64(d) * 2 * math.Pi / float64(n) }
	}
	d16, d8 := dirs(16), dirs(8)
	for d := range 16 {
		for b := range builds {
			for c, n := range []string{"santa", "carry"} {
				n = fmt.Sprint(n, b)
				for f := range 6 {
					add(n, d*7+f, func() *model { return santa(b, float64(f)/6, true, c == 1) }, view{heading: d16(d), size: 68})
				}
				add(n, d*7+6, func() *model { return santa(b, 0, false, c == 1) }, view{heading: d16(d), size: 68})
			}
		}
		for k := range 21 {
			add(fmt.Sprintf("gun%d", k), d, func() *model { return weapon(k) }, view{heading: d16(d), roll: 0.5 * math.Abs(math.Cos(d16(d))), size: 72, lift: 7, scale: 1.12})
		}
		for f := range 2 {
			add("spade", d*2+f, func() *model { return spade(f) }, view{heading: d16(d), size: 72, lift: 6.5})
		}
	}
	zs := []func(ph, b float64) *model{func(p, b float64) *model { return krampus(p, b, false) }, elf, troll, snowman,
		func(p, b float64) *model { return krampus(p, b, true) }}
	for t, z := range zs {
		sz, sc := 60, 1.0
		if t == 2 {
			sz = 72
		}
		if t == 4 {
			sz, sc = 132, 2.1
		}
		for d := range 8 {
			for f := range 6 {
				add(fmt.Sprintf("z%d", t), d*8+f, func() *model { return z(float64(f)/6, 0) }, view{heading: d8(d), size: sz, scale: sc})
			}
			for f := range 2 {
				add(fmt.Sprintf("z%d", t), d*8+6+f, func() *model { return z(0.1, 0.55+0.45*float64(f)) }, view{heading: d8(d), size: sz, scale: sc})
			}
		}
	}
	for d := range 8 { // the fallen
		add("dead0", d, func() *model { return krampus(0.15, 0.2, false) }, view{heading: d8(d), lie: 1.5, lift: 2.6, size: 72})
		add("dead1", d, func() *model { return elf(0.15, 0.2) }, view{heading: d8(d), lie: 1.5, lift: 1.9, size: 72})
		add("dead2", d, func() *model { return troll(0.15, 0.2) }, view{heading: d8(d), lie: 1.5, lift: 3.6, size: 88})
		add("deadS", d, func() *model { return santa(0, 0.15, true, true) }, view{heading: d8(d), lie: 1.5, lift: 3, size: 72})
	}
	for i := range 4 {
		add("tree", i, func() *model { return spruce(i, false) }, view{heading: float64(i), size: 100})
		add("lit", i, func() *model { return litSpruce(i) }, view{heading: float64(i), size: 100})
		add("pine", i, func() *model { return spruce(i+7, false) }, view{heading: float64(i), size: 100, scale: 1.1})
		add("spikes", i, func() *model { return spikes(i) }, view{size: 40})
	}
	for i := range 6 {
		add("rock", i, func() *model { return rock(i) }, view{size: 52})
	}
	for i := range 8 {
		add("boulder", i, func() *model { return boulder(i) }, view{size: 88})
	}
	for i := range 3 {
		add("gift", i, func() *model { return gift(i, false) }, view{size: 64, heading: 0.12 * float64(i-1)})
		add("torn", i, func() *model { return gift(i, true) }, view{size: 64, heading: 0.12 * float64(i-1)})
	}
	for i := range 4 {
		add("pale", i, func() *model { return palisade(i, false) }, view{size: 52})
		add("palebad", i, func() *model { return palisade(i, true) }, view{size: 52})
		add("garland", i, func() *model { return garland(i) }, view{size: 52, heading: float64(i)})
	}
	for i, h := range []float64{-0.12, 0.2, -0.3, 0.05} {
		add("logs", i, panel, view{size: 60, heading: h})
		add("shovel", i, func() *model { return shovelUp(i) }, view{size: 72})
		add("stakes", i, stakes, view{size: 60, heading: 0.3 + h*4})
		add("lights", i, lights, view{size: 60, heading: h * 4})
	}
	add("yule", 0, func() *model { return spruce(1, true) }, view{heading: 1, size: 100})
	for i := range 5 {
		add("paper", i, func() *model { return paper(i) }, view{size: 32, heading: float64(i)})
	}
	for k := range 21 {
		roll := 0.6
		if k == 9 { // it is the blade one knows it by
			roll = 1.25
		}
		add("pickup", k, func() *model { return weapon(k) }, view{heading: -0.35, roll: roll, size: 72, lift: 2.5, scale: 1.15})
	}
	for d := range 32 { // it turns slowly, so one sees every step
		vw := view{heading: float64(d) * math.Pi / 16, size: 124, scale: 1.12}
		add("mecha", d, func() *model { return mecha(-1) }, vw)
		for b := range builds {
			add(fmt.Sprint("pilot", b), d, func() *model { m := mecha(b); m.only = true; return m }, vw)
		}
	}
	add("mechahips", 0, mechaHips, view{size: 60, scale: 1.12})
	for d := range 16 {
		for i := range 28 { // right or left, on the ground or not, and how far ahead
			sd, h, q := float64(i/14*2-1), 3*float64(i/7%2), 2.6*float64(i%7-3)
			add("mechaleg", d*28+i, func() *model { return mechaLeg(sd, q, h) }, view{heading: d16(d), size: 72, scale: 1.12})
		}
	}
	for d := range 8 {
		for f := range 4 {
			add("cookie", d*4+f, func() *model { return cookie(float64(f) / 4) }, view{heading: d8(d), size: 40, scale: 0.8})
		}
	}
	for i := range 3 {
		add("plate", i, func() *model { return scrap(i) }, view{size: 32, heading: float64(i)})
		add("crumb", i, func() *model { return crumb(i) }, view{size: 32, heading: float64(i) * 2})
	}
	add("blade", 0, blade, view{size: 40})
	add("globe", 0, func() *model { m := &model{top: 12}; globeOn(m, v(0, 0, 3), 2.9); return m }, view{size: 40})
	add("firework", 0, firework, view{size: 44})
	add("bauble", 0, bauble, view{size: 40})
	add("cane", 0, cane, view{size: 44, heading: 0.3})
	add("chute", 0, chute, view{size: 72})
	add("ghost", 0, ghost, view{size: 72})
	add("flag", 0, flagpole, view{size: 76})
	for s := range 2 {
		h := float64(s) * math.Pi
		for n := 1; n <= 6; n++ {
			add("sleigh", s*6+n-1, func() *model { return sleigh(n, false) }, view{heading: h, size: 270})
			add("rail", s*6+n-1, func() *model { return rail(n, 1-2*float64(s)) }, view{heading: h, size: 270})
		}
		add("evil", s, func() *model { return sleigh(2, true) }, view{heading: h, size: 270})
		for f := range 6 {
			add("deer", s*6+f, func() *model { return deer(float64(f)/6, false) }, view{heading: h, size: 100})
			add("hell", s*6+f, func() *model { return deer(float64(f)/6, true) }, view{heading: h, size: 100})
		}
	}
	for d := range 16 {
		for f := range 8 {
			add("wild", d*8+f, func() *model { return wild(float64(f) / 8) }, view{heading: d16(d), size: 80})
		}
	}
	gs := gibs()
	for n, m := range gs {
		for i := range 2 {
			add(n, i, func() *model { return m }, view{heading: 0.4 + float64(i)*2.9, size: 48})
		}
	}
	for i := range 8 {
		splat("splat", i, 150, false)
		splat("streak", i, 170, true)
		splat("drip", i, 40, false)
	}
	flat("soft", 0, 128, func(x, y float64) (float64, float64, v3) {
		d := math.Max(0, 1-math.Hypot(x, y))
		return 0, d * d * (3 - 2*d), v(1, 1, 1)
	})
	flat("dot", 0, 32, func(x, y float64) (float64, float64, v3) {
		d := math.Hypot(x, y)
		return math.Sqrt(math.Max(0, 1-d*d)) * 0.3, smooth(0.95, 0.75, d), v(1, 1, 1)
	})
	flat("ring", 0, 160, func(x, y float64) (float64, float64, v3) {
		d := math.Hypot(x, y)
		return 0, smooth(0.8, 0.88, d) * smooth(0.97, 0.92, d), v(1, 1, 1)
	})
	flat("foot", 0, 22, func(x, y float64) (float64, float64, v3) {
		d := math.Hypot(x, y*1.8)
		return -0.1 * smooth(1, 0.5, d), 0.4 * smooth(0.95, 0.6, d), v(0.35, 0.42, 0.55)
	})
	flat("scorch", 0, 220, func(x, y float64) (float64, float64, v3) {
		a := math.Atan2(y, x)
		d := math.Hypot(x, y) * (1 + 0.5*(noise(v(math.Cos(a)*4, math.Sin(a)*4, 1))-0.5))
		return 0, 0.85 * smooth(0.95, 0.2, d) * (0.6 + 0.6*fbm(v(x*7, y*7, 3))), v(0.03, 0.025, 0.025)
	})
	for i := range 4 {
		flat("puff", i, 96, func(x, y float64) (float64, float64, v3) {
			d := math.Hypot(x, y)
			n := fbm(v(x*2.6+float64(i)*7, y*2.6, 5))
			return 0, smooth(1, 0.1, d+(n-0.5)*0.9) * 0.9, v(1, 1, 1)
		})
	}

	kept := map[string]*frame{}
	if len(os.Args) > 2 { // only some of them anew, the others as they are in the atlas, if there is one
		want := strings.Split(os.Args[2], ",")
		kept = load(out)
		jobs = slices.DeleteFunc(jobs, func(j job) bool {
			fresh := slices.Contains(want, filepath.Dir(j.name)) || slices.Contains(want, j.name)
			if fresh {
				delete(kept, j.name)
			}
			return !fresh && kept[j.name] == nil
		})
	}

	// render on all cores
	sort.SliceStable(jobs, func(i, j int) bool { return jobs[i].name < jobs[j].name })
	frames := make([]*frame, len(jobs))
	var wg sync.WaitGroup
	next := make(chan int)
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				if frames[i] = kept[jobs[i].name]; frames[i] == nil {
					frames[i] = jobs[i].f()
				}
			}
		}()
	}
	for i := range jobs {
		next <- i
	}
	close(next)
	wg.Wait()

	// shelf packing
	order := append([]*frame(nil), frames...)
	sort.SliceStable(order, func(i, j int) bool { return order[i].h > order[j].h })
	const aw = 4096
	x, y, row := 2, 2, 0
	for _, f := range order {
		if x+f.w+2 > aw {
			x, y, row = 2, y+row+2, 0
		}
		f.x, f.y = x, y
		x += f.w + 2
		row = max(row, f.h)
	}
	r := image.Rect(0, 0, aw, y+row+2)
	names := []string{"albedo", "normal", "mask", "glow"}
	meta := map[string][][6]int{}
	for _, f := range frames {
		n := filepath.Dir(f.name)
		meta[n] = append(meta[n], [6]int{f.x, f.y, f.w, f.h, f.ox, f.oy})
	}
	for k, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			at := image.NewNRGBA(r)
			if k > 0 {
				bg := color.NRGBA{0, 0, 0, 255}
				if k == 1 {
					bg = color.NRGBA{128, 128, 0, 255}
				}
				draw.Draw(at, r, image.NewUniform(bg), image.Point{}, draw.Src)
			}
			for _, f := range frames {
				src := []*image.NRGBA{f.alb, f.nrm, f.mask, f.glowed}[k]
				for yy := range f.h {
					for xx := range f.w {
						if f.alb.NRGBAAt(xx, yy).A > 0 {
							at.SetNRGBA(f.x+xx, f.y+yy, src.NRGBAAt(xx, yy))
						}
					}
				}
			}
			w, err := os.Create(filepath.Join(out, n+".png"))
			if err != nil {
				log.Fatal(err)
			}
			if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(w, at); err != nil {
				log.Fatal(err)
			}
			if err := w.Close(); err != nil {
				log.Fatal(err)
			}
		}()
	}
	wg.Wait()
	j, err := json.Marshal(meta)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "atlas.json"), j, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("%d sprites, atlas %v", len(frames), r.Max)
}

// load cuts the sprites out of the atlas in dir.
func load(dir string) map[string]*frame {
	all := map[string]*frame{}
	j, err := os.ReadFile(filepath.Join(dir, "atlas.json"))
	if err != nil {
		return all
	}
	meta := map[string][][6]int{}
	if err := json.Unmarshal(j, &meta); err != nil {
		log.Fatal(err)
	}
	var at [4]*image.NRGBA
	for k, n := range []string{"albedo", "normal", "mask", "glow"} {
		r, err := os.Open(filepath.Join(dir, n+".png"))
		if err != nil {
			log.Fatal(err)
		}
		im, err := png.Decode(r)
		r.Close()
		if err != nil {
			log.Fatal(err)
		}
		at[k] = image.NewNRGBA(im.Bounds())
		draw.Draw(at[k], im.Bounds(), im, image.Point{}, draw.Src)
	}
	for n, fs := range meta {
		for i, m := range fs {
			f := &frame{name: fmt.Sprintf("%s/%03d", n, i), w: m[2], h: m[3], ox: m[4], oy: m[5]}
			f.alloc()
			for k, dst := range []*image.NRGBA{f.alb, f.nrm, f.mask, f.glowed} {
				draw.Draw(dst, dst.Bounds(), at[k], image.Pt(m[0], m[1]), draw.Src)
			}
			all[f.name] = f
		}
	}
	return all
}
