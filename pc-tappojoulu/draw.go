package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"tappojoulu/sim"
)

type flake struct{ x, y, v, s float64 }

type gib struct {
	x, y, z, vx, vy, vz float64
	c                   rgb
	life, size          int
}

type tracer struct {
	x, y, x2, y2 float64
	t            int
	c            rgb
}

type blast struct {
	x, y, r float64
	t       int
}

// view keeps everything that is only for the eyes: blood on the snow, gibs, flakes, shake.
type view struct {
	sp      sprites
	world   *ebiten.Image
	decal   *ebiten.Image
	pix     []byte
	tiles   [sim.NC]uint8 // to notice cells whose blood has been dug or built over
	dirty   bool
	flakes  []flake
	gibs    []gib
	tracers []tracer
	blasts  []blast
	shake   float64
	dark    float64 // 0 day .. 1 night
}

const pw, ph = sim.W * sim.Cell, sim.H * sim.Cell

func (v *view) init() {
	v.sp.init()
	v.world = ebiten.NewImage(pw, ph)
	v.decal = ebiten.NewImage(pw, ph)
	v.pix = make([]byte, pw*ph*4)
	for range 260 {
		v.flakes = append(v.flakes, flake{rand.Float64() * screenW, rand.Float64() * screenH, 0.25 + rand.Float64()*0.5, rand.Float64() * 7})
	}
}

func (v *view) reset(w *sim.World) {
	clear(v.pix)
	v.dirty = true
	v.gibs, v.tracers, v.blasts = nil, nil, nil
	v.tiles = w.Map
	v.shake, v.dark = 0, 0
}

func (v *view) updateSnow(storm bool) {
	for i := range v.flakes {
		f := &v.flakes[i]
		f.s += 0.03
		f.y += f.v
		f.x += math.Sin(f.s) * 0.2
		if storm {
			f.x -= f.v * 1.3
			f.y += f.v * 0.5
		}
		if f.y > screenH {
			f.y -= screenH
		}
		if f.x < 0 {
			f.x += screenW
		} else if f.x > screenW {
			f.x -= screenW
		}
	}
}

func (v *view) stainPx(x, y int, c rgb) {
	if x < 0 || y < 0 || x >= pw || y >= ph {
		return
	}
	switch v.tiles[y/sim.Cell*sim.W+x/sim.Cell] {
	case sim.Water, sim.Spawn, sim.Border:
		return
	}
	o := (y*pw + x) * 4
	v.pix[o], v.pix[o+1], v.pix[o+2], v.pix[o+3] = c.R, c.G, c.B, 255
	v.dirty = true
}

// blood splatters n double-wide pixels around a point.
func (v *view) blood(x, y, spread float64, n int) {
	for range n {
		a, d := rand.Float64()*2*math.Pi, rand.Float64()*rand.Float64()*spread
		px, py := int(x+math.Cos(a)*d)&^1, int(y+math.Sin(a)*d*0.8)
		c := cBlood
		if rand.IntN(4) == 0 {
			c = cBlood2
		}
		v.stainPx(px, py, c)
		v.stainPx(px+1, py, c)
	}
}

func (v *view) spill(x, y float64, n int, big bool, cs ...rgb) {
	for range n {
		a, s := rand.Float64()*2*math.Pi, 0.2+rand.Float64()*0.7
		if big {
			s *= 1.7
		}
		v.gibs = append(v.gibs, gib{x, y, 3, math.Cos(a) * s, math.Sin(a) * s, 0.8 + rand.Float64()*1.4,
			cs[rand.IntN(len(cs))], 60 + rand.IntN(60), 1 + rand.IntN(2)})
	}
	if len(v.gibs) > 500 {
		v.gibs = v.gibs[len(v.gibs)-500:]
	}
}

var tileDust = map[int][]rgb{
	int(sim.Rock): {cGrey, cDark, cWhite}, int(sim.Tree): {cGreen, cBrown, cWhite}, int(sim.Wood): {cBrown, cBrownD, cOrange},
	int(sim.Parcel): {hex(0xd02c38), cYellow}, int(sim.Snow): {cWhite, cLight},
}

// consume turns the simulation's events into sound, blood and debris.
func (v *view) consume(g *game) {
	w := g.w
	v.updateSnow(w.Phase != sim.Day)
	for _, e := range w.Events {
		pan := e.X/pw*2 - 1
		snd := func(n string) { g.snd.effect(n, pan) }
		switch e.Kind {
		case sim.EvShot:
			v.tracers = append(v.tracers, tracer{e.X, e.Y, e.X2, e.Y2, 4, cYellow})
			snd("shot")
		case sim.EvSpark:
			d := tileDust[e.N]
			if d == nil {
				d = tileDust[int(sim.Rock)]
			}
			v.spill(e.X, e.Y, 2, false, d...)
			snd("spark")
		case sim.EvHit:
			v.blood(e.X, e.Y+2, 7, 4)
			v.spill(e.X, e.Y, 1, false, cBlood)
			snd("hit")
		case sim.EvKill:
			big := e.N >= 10
			n := 28
			if big || e.N%10 >= sim.Troll {
				n = 60
			}
			v.blood(e.X, e.Y+2, 9+float64(n)/8, n)
			v.spill(e.X, e.Y, n/6, big, cBlood, cBlood, cRed, cWhite)
			snd("splat")
		case sim.EvBoom:
			v.blasts = append(v.blasts, blast{e.X, e.Y, float64(e.N)*sim.Cell + 6, 18})
			v.shake = max(v.shake, 3+float64(e.N)*1.5)
			v.spill(e.X, e.Y, 14, true, cYellow, cOrange, cDark)
			snd("boom")
		case sim.EvHurt:
			v.blood(e.X, e.Y+3, 8, 3+e.N/2)
			v.spill(e.X, e.Y, 2, false, cBlood)
			v.shake = max(v.shake, 1.2)
			snd("hurt")
		case sim.EvDie:
			v.blood(e.X, e.Y+2, 24, 200)
			v.spill(e.X, e.Y, 26, true, cBlood, cRed, cWhite, suits[e.Who])
			v.shake = max(v.shake, 5)
			snd("die")
		case sim.EvBreak:
			v.spill(e.X, e.Y, 8, false, append([]rgb{cDark}, tileDust[e.N]...)...)
			snd("break")
		case sim.EvDig:
			d := tileDust[e.N]
			if d == nil {
				d = tileDust[int(sim.Snow)]
			}
			v.spill(e.X, e.Y, 5, false, d...)
			snd("dig")
		case sim.EvPlace:
			snd("place")
		case sim.EvPick:
			snd("pick")
		case sim.EvDeny:
			snd("deny")
		case sim.EvHot:
			snd("hot")
		case sim.EvRage:
			snd("rage")
		case sim.EvThrow:
			snd("throw")
		case sim.EvSleigh:
			g.snd.effect("bells", 0)
		case sim.EvLand:
			v.spill(e.X, e.Y+3, 6, false, cWhite, cLight)
			snd("land")
		case sim.EvThud:
			snd("thud")
		case sim.EvFlag:
			snd("flag")
		case sim.EvNight:
			g.snd.play(songNight)
			if e.N >= 5 {
				g.snd.setSpeed(3)
			}
			g.snd.effect("night", 0)
		case sim.EvDawn:
			g.snd.play(songDawn)
			for o := 0; o < len(v.pix); o += 4 { // fresh snow covers most of the night's blood
				if rand.IntN(5) < 3 {
					clear(v.pix[o : o+4])
				}
			}
			v.dirty = true
		case sim.EvOver:
			g.snd.play(songDeath)
		}
	}
	// Digging and building bury the blood of that cell.
	for c, t := range w.Map {
		if t == v.tiles[c] {
			continue
		}
		v.tiles[c] = t
		if t == sim.Rubble {
			continue
		}
		for y := range sim.Cell {
			o := ((c/sim.W*sim.Cell+y)*pw + c%sim.W*sim.Cell) * 4
			clear(v.pix[o : o+sim.Cell*4])
		}
		v.dirty = true
	}
	for _, z := range w.Zombies {
		if z.HP*2 <= sim.ZombHP[z.Type] && w.Tick%12 == 0 {
			v.blood(z.X, z.Y+3, 3, 1)
		}
	}
	for _, p := range w.Players {
		if !p.Dead && p.Moving && p.Blood > 0.5 && w.Tick%14 == 0 {
			v.blood(p.X, p.Y+4, 3, 1) // soaked boots leave tracks
		}
	}
	gs := v.gibs[:0]
	for _, b := range v.gibs {
		b.vz -= 0.09
		b.x, b.y, b.z = b.x+b.vx, b.y+b.vy, b.z+b.vz
		if b.z < 0 {
			if b.vz < -0.6 && b.c == cBlood {
				v.blood(b.x, b.y, 2, 2)
			}
			b.z, b.vz, b.vx, b.vy = 0, -b.vz*0.35, b.vx*0.5, b.vy*0.5
		}
		if b.life--; b.life > 0 {
			gs = append(gs, b)
		}
	}
	v.gibs = gs
	ts := v.tracers[:0]
	for _, t := range v.tracers {
		if t.t--; t.t > 0 {
			ts = append(ts, t)
		}
	}
	v.tracers = ts
	bs := v.blasts[:0]
	for _, b := range v.blasts {
		if b.t--; b.t > 0 {
			bs = append(bs, b)
		}
	}
	v.blasts = bs
	v.shake *= 0.86
	to := 0.0
	if w.Phase != sim.Day {
		to = 1
	}
	v.dark += max(-0.015, min(0.015, to-v.dark))
}

// ---------------- drawing ----------------

func put(dst, img *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(x), math.Round(y))
	dst.DrawImage(img, op)
}

func putA(dst, img *ebiten.Image, x, y float64, a float32) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(x), math.Round(y))
	op.ColorScale.ScaleAlpha(a)
	dst.DrawImage(img, op)
}

func (v *view) rect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w, h)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(v.sp.white, op)
}

func (v *view) frameRect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	v.rect(dst, x, y, w, 1, c)
	v.rect(dst, x, y+h-1, w, 1, c)
	v.rect(dst, x, y, 1, h, c)
	v.rect(dst, x+w-1, y, 1, h, c)
}

func (v *view) line(dst *ebiten.Image, x, y, x2, y2 float64, c color.Color) {
	n := max(math.Abs(x2-x), math.Abs(y2-y), 1)
	for i := 0.0; i <= n; i++ {
		v.rect(dst, math.Round(x+(x2-x)*i/n), math.Round(y+(y2-y)*i/n), 1, 1, c)
	}
}

func (v *view) light(dst *ebiten.Image, x, y, r float64, c rgb, a float32) {
	op := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
	op.GeoM.Scale(r/32, r/32)
	op.GeoM.Translate(math.Round(x-r), math.Round(y-r))
	op.ColorScale.ScaleWithColor(c)
	op.ColorScale.ScaleAlpha(a)
	dst.DrawImage(v.sp.glow, op)
}

func mix(a, b rgb, k float64) rgb {
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*k) }
	return rgb{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255}
}

func fade(c rgb, a float64) color.Color {
	return color.NRGBA{c.R, c.G, c.B, uint8(a * 255)}
}

func (g *game) Draw(screen *ebiten.Image) {
	if g.lobby {
		g.drawLobby(screen)
		return
	}
	v := &g.v
	screen.Fill(cBlack)
	g.drawWorld(v.world)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, hudH)
	if v.shake > 0.5 && !g.paused {
		op.GeoM.Translate(math.Round((rand.Float64()*2-1)*v.shake), math.Round((rand.Float64()*2-1)*v.shake))
	}
	screen.DrawImage(v.world, op)
	v.rect(screen, 0, 0, screenW, hudH, cBlack)
	g.drawHUD(screen)
	if g.w.Phase == sim.Over && g.overT > 60 {
		g.drawOver(screen)
	} else if g.w.MsgT > 0 {
		w := float64(textW(g.w.Msg))
		y := float64(screenH - 20)
		v.rect(screen, screenW/2-w/2-5, y-4, w+10, 15, cBlack)
		textMid(screen, g.w.Msg, screenW/2, y, cYellow)
	}
	if g.paused {
		v.rect(screen, 0, hudH, screenW, screenH-hudH, fade(cBlack, 0.8))
		textScaled(screen, "TAUKO", screenW/2-43, 44, 3, cWhite)
		textMid(screen, "ESC JATKA   F10 LOPETA PELI   F11 KOKO RUUTU", screenW/2, 76, cYellow)
		g.drawHelp(screen, 100)
	}
}

func (g *game) drawWorld(dst *ebiten.Image) {
	v, w := &g.v, g.w
	sp := &v.sp
	dst.Fill(mix(cLight, hex(0x06070c), v.dark))
	night := 0
	if v.dark > 0.5 {
		night = 1
	}
	// ground
	for c, t := range w.Map {
		x, y := float64(c%sim.W*sim.Cell), float64(c/sim.W*sim.Cell)
		switch t {
		case sim.Pit:
			put(dst, sp.pit, x, y)
		case sim.Spike:
			put(dst, sp.pit, x, y)
			put(dst, sp.spike, x, y)
		case sim.Water:
			put(dst, sp.water[(g.frame/30+c)&1], x, y)
		case sim.Spawn:
		default:
			put(dst, sp.snow[night][(c*7+c/sim.W*5)%3], x, y)
			if t == sim.Rubble {
				put(dst, sp.rubble, x, y)
			}
		}
	}
	if v.dirty {
		v.decal.WritePixels(v.pix)
		v.dirty = false
	}
	dst.DrawImage(v.decal, nil)
	for _, s := range w.Spawners[:w.NSpawners] {
		x, y := sim.XY(s)
		put(dst, sp.hole, x-4, y-4)
		if w.Phase == sim.Day && g.frame/20%2 == 0 {
			v.frameRect(dst, x-6, y-6, 12, 12, cRed)
		}
	}
	for _, c := range w.Route {
		if x, y := sim.XY(c); w.Map[c] < sim.Solid {
			v.rect(dst, x-1, y-1, 2, 2, cRed)
		}
	}
	for c, k := range w.Pick {
		if x, y := sim.XY(c); k == sim.PickBaubles {
			put(dst, sp.bauble, x-4, y-4)
		} else if k == sim.PickCane {
			put(dst, sp.cane, x-4, y-4)
		}
	}
	// solid tiles
	for c, t := range w.Map {
		if t < sim.Solid {
			continue
		}
		hurt := 0
		if w.HP[c]*2 < sim.MaxHP[t] {
			hurt = 1
		}
		put(dst, sp.solid[t][hurt], float64(c%sim.W*sim.Cell), float64(c/sim.W*sim.Cell))
	}
	if g.frame/16%2 == 0 {
		for _, c := range w.Route {
			if w.Map[c] >= sim.Solid {
				put(dst, sp.routeX, float64(c%sim.W*sim.Cell), float64(c/sim.W*sim.Cell))
			}
		}
	}
	for _, b := range w.Bundles {
		if b.Z == 0 {
			v.drawBundle(dst, int(b.Kind), b.N, b.X-4, b.Y-4+math.Round(math.Sin(float64(g.frame)/14+b.X)), cWhite)
		} else {
			putA(dst, sp.shadow, b.X-5, b.Y+2, 0.35)
		}
	}
	for _, p := range w.Players {
		if !p.Dead && (w.Phase == sim.Day || p.Carry > 0) {
			c := p.Target()
			ok := w.CanDig(c)
			if p.Carry > 0 {
				ok = w.CanPlace(uint8(p.Carry-1), c)
			}
			x, y := sim.XY(c)
			col := fade(suits[p.Idx], 1)
			if !ok {
				col = fade(suits[p.Idx], 0.3)
			}
			v.frameRect(dst, x-5, y-5, 10, 10, col)
		}
	}
	// orders of the dead
	for i, p := range w.Players {
		if !p.Dead || p.Flag < 0 {
			continue
		}
		if sq := w.Squad(i); len(sq) > 0 {
			for k, c := range w.Trace(p.FlagField(), sq[0].Cell) {
				if (k+g.frame/8)%3 == 0 {
					x, y := sim.XY(c)
					v.rect(dst, x-1, y-1, 2, 2, suits[i])
				}
			}
		}
		x, y := sim.XY(p.Flag)
		v.rect(dst, x-1, y-11, 1, 14, cWhite)
		v.rect(dst, x, y-11, 7, 5, suits[i])
		v.rect(dst, x, y-10+float64(g.frame/10%2), 7, 1, cWhite)
	}
	for _, z := range w.Zombies {
		x, y := z.X-4, z.Y-4
		if z.Owner >= 0 {
			v.rect(dst, math.Round(x)-1, math.Round(y)+7, 10, 2, suits[z.Owner])
			v.rect(dst, math.Round(x)+3, math.Round(y)-3, 2, 2, suits[z.Owner])
		}
		if z.Flash > 0 {
			put(dst, sp.zombW[z.Type], x, y)
			continue
		}
		wound, left := 0, 0
		if z.HP*2 <= sim.ZombHP[z.Type] {
			wound = 1
		}
		if z.Left {
			left = 1
		}
		put(dst, sp.zomb[z.Type][wound][left][z.Frame], x, y)
	}
	for _, p := range w.Players {
		if !p.Dead {
			g.drawSanta(dst, p)
		}
	}
	for _, b := range w.Grenades {
		h := float64(b.Fly*(26-b.Fly)) / 12
		put(dst, sp.bauble, b.X-4, b.Y-5-h)
		if b.Fuse < 20 && b.Fuse/3%2 == 0 {
			v.rect(dst, math.Round(b.X)-1, math.Round(b.Y-h)-7, 2, 2, cWhite)
		}
	}
	for _, b := range v.gibs {
		s := float64(b.size)
		v.rect(dst, math.Round(b.x), math.Round(b.y-b.z), s+1, s, b.c)
	}
	for _, t := range v.tracers {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(math.Hypot(t.x2-t.x, t.y2-t.y), 1)
		op.GeoM.Rotate(math.Atan2(t.y2-t.y, t.x2-t.x))
		op.GeoM.Translate(t.x, t.y)
		op.ColorScale.ScaleWithColor(t.c)
		op.ColorScale.ScaleAlpha(float32(t.t) / 4)
		dst.DrawImage(sp.white, op)
		v.light(dst, t.x, t.y, 20, cOrange, float32(0.12+0.25*v.dark))
	}
	for _, b := range v.blasts {
		k := float64(b.t) / 18
		v.light(dst, b.x, b.y, b.r*2.6, cOrange, float32(k*0.9))
		v.light(dst, b.x, b.y, b.r*(1.6-k*0.6), cYellow, float32(k))
	}
	// falling deliveries and the sleigh fly above everything
	for _, b := range w.Bundles {
		if b.Z > 0 {
			sway := math.Sin(b.Z/6) * 2
			put(dst, sp.chute, b.X-6+sway, b.Y-b.Z-12)
			put(dst, sp.bundle[b.Kind], b.X-4+sway, b.Y-b.Z-4)
		}
	}
	if w.Sleigh.On {
		g.drawSleigh(dst)
	}
	for _, p := range w.Players {
		if p.Dead {
			bob := math.Sin(float64(g.frame)/12) * 1.5
			putA(dst, sp.ghost, p.X-5, p.Y-16+bob, 0.75)
			x, y := math.Round(p.X), math.Round(p.Y)
			for _, d := range [4][4]float64{{-6, 0, 4, 1}, {3, 0, 4, 1}, {0, -6, 1, 4}, {0, 3, 1, 4}} {
				v.rect(dst, x+d[0], y+d[1], d[2], d[3], suits[p.Idx])
			}
		}
	}
	for _, f := range v.flakes {
		v.rect(dst, math.Floor(f.x), math.Floor(f.y), 1, 1, cWhite)
	}
}

func (v *view) drawBundle(dst *ebiten.Image, kind, n int, x, y float64, c color.Color) {
	x, y = math.Round(x), math.Round(y)
	v.rect(dst, x-1, y-1, 10, 10, cBlack)
	put(dst, v.sp.bundle[kind], x, y)
	if n > 1 {
		s := fmt.Sprint(n)
		v.rect(dst, x+6, y+3, 7, 9, cBlack)
		text(dst, s, x+7, y+4, c)
	}
}

func (g *game) drawSanta(dst *ebiten.Image, p *sim.Player) {
	v := &g.v
	s, c := math.Sincos(p.Aim)
	frame := 0
	if s < -0.8 {
		frame = 2
	} else if s > 0.8 {
		frame = 4
	}
	if p.Moving && int(p.Walk/7)%2 == 1 {
		frame++
	}
	var flash rgb
	if p.HurtT > 5 {
		flash = cWhite
	} else if p.RageT > 0 && g.frame/4%3 == 0 {
		flash = hex(0xff5040)
	}
	x, y := math.Round(p.X), math.Round(p.Y)
	putA(dst, v.sp.shadow, x-5, y+3, 0.3)
	v.rect(dst, x-5, y+7, 10, 1, suits[p.Idx]) // still tells who it is when the suit is soaked
	if v.dark > 0 {
		v.light(dst, x, y, 42, hex(0xffd090), float32(0.13*v.dark))
	}
	gun := func() {
		if p.Carry > 0 {
			return
		}
		col := hex(0x202020)
		if v.dark > 0.5 {
			col = hex(0xa0a0a8)
		}
		if p.Overheat {
			col = cRed
		}
		v.line(dst, x+c*3, y+1+s*2, x+c*8, y+1+s*7, col)
		v.line(dst, x+c*3, y+2+s*2, x+c*6, y+2+s*5, col)
		if p.ShotT > 1 {
			v.rect(dst, math.Round(x+c*9)-1, math.Round(y+1+s*8)-1, 3, 3, cYellow)
		}
	}
	if s < -0.3 {
		gun()
	}
	put(dst, v.sp.drawSanta(p.Idx, frame, c < 0 && frame < 2, p.Blood, flash), x-7, y-9)
	if s >= -0.3 {
		gun()
	}
	if p.Carry > 0 {
		v.drawBundle(dst, p.Carry-1, p.CarryN, x-4, y-18, cWhite)
	}
	if p.Ready && g.w.Phase == sim.Day {
		textMid(dst, "OK", x, y-26, cGreen)
	}
}

func (g *game) drawSleigh(dst *ebiten.Image) {
	s, sp := &g.w.Sleigh, &g.v.sp
	left := 0
	if s.Dir < 0 {
		left = 1
	}
	at := func(img *ebiten.Image, off, bob float64) {
		w := float64(img.Bounds().Dx())
		x := s.X + off*s.Dir - w/2
		putA(dst, sp.shadow, x+w/2-5, s.Y+44, 0.3)
		put(dst, img, x, s.Y-8+math.Sin(float64(g.frame)/9+bob)*2)
	}
	for k := range 4 {
		off := 30 + float64(k)*18
		g.v.line(dst, s.X+(off-20)*s.Dir, s.Y+1, s.X+off*s.Dir, s.Y+1, cRed)
		at(sp.deer[left][(g.frame/7+k)&1], off, float64(k)/2)
	}
	at(sp.sleigh[left], 0, 0)
}

func (g *game) drawHUD(dst *ebiten.Image) {
	v, w := &g.v, g.w
	for i, p := range w.Players {
		x := float64(i * 64)
		c := suits[i]
		v.rect(dst, x, 0, 63, 2, c)
		if g.devs[i].lost {
			text(dst, "OHJAIN", x+2, 6, cRed)
			text(dst, "IRTI", x+2, 15, cRed)
			continue
		}
		if p.Dead {
			putA(dst, v.sp.ghost, x+2, 5, 1)
			text(dst, "HAAMU", x+15, 5, c)
			text(dst, fmt.Sprintf("LAUMA %d", len(w.Squad(i))), x+15, 14, cWhite)
			continue
		}
		bar := func(y, k float64, c rgb) {
			v.rect(dst, x+2, y, 58, 4, hex(0x303030))
			v.rect(dst, x+2, y, math.Round(58*max(0, min(1, k))), 4, c)
		}
		hp := cGreen
		if p.HP <= 30 {
			hp = cRed
		}
		bar(4, float64(p.HP)/100, hp)
		heat := cYellow
		if p.Overheat {
			heat = cRed
		}
		bar(9, p.Heat/100, heat)
		rage := cPurple
		k := float64(p.Fury) / 100
		if p.RageT > 0 {
			k = float64(p.RageT) / 300
		}
		if (p.RageT > 0 || p.Fury >= 100) && g.frame/8%2 == 0 {
			rage = cWhite
		}
		bar(14, k, rage)
		put(dst, v.sp.bauble, x+1, 21)
		text(dst, fmt.Sprint(p.Grenades), x+11, 21, cYellow)
		text(dst, fmt.Sprintf("%4d", p.Kills), x+36, 21, cRed)
	}
	x := 388.0
	if w.Phase == sim.Day {
		if t := w.SleighTicks(); t >= 0 {
			text(dst, fmt.Sprintf("REKI %d S", t/60+1), x, 4, cGreen)
		} else {
			text(dst, "RAKENNA!", x, 4, cGreen)
		}
		text(dst, fmt.Sprintf("YÖHÖN %d S", max(0, w.T/60)), x, 13, cYellow)
	} else {
		text(dst, fmt.Sprintf("YÖ %d", w.NightNo), x, 4, cCyan)
		text(dst, fmt.Sprintf("LAUMAA %d", w.ToSpawn+len(w.Zombies)), x, 13, cPurple)
	}
	text(dst, fmt.Sprintf("TAPOT %d", w.Kills), x, 22, cRed)
}

func (g *game) logo(dst *ebiten.Image, y float64) {
	const k = 5.0
	s := "TAPPOJOULU"
	x := screenW/2 - float64(textW(s))*k/2
	textScaled(dst, s, x+2, y+2, k, cBlood2)
	textScaled(dst, s, x, y, k, hex(0xd02c38))
	// snow on top of the letters: the same text again, only its first rows
	clip := dst.SubImage(dst.Bounds()).(*ebiten.Image)
	b := clip.Bounds()
	b.Max.Y = int(y + 2*k)
	textScaled(dst.SubImage(b).(*ebiten.Image), s, x, y, k, cWhite)
}

func (g *game) drawLobby(dst *ebiten.Image) {
	v := &g.v
	dst.Fill(hex(0x06070c))
	for _, f := range v.flakes {
		v.rect(dst, math.Floor(f.x), math.Floor(f.y), 1, 1, hex(0x9098b0))
	}
	g.logo(dst, 12)
	textMid(dst, "PÄIVÄLLÄ KAIVA JA RAKENNA PUKIN TUOMISTA. YÖLLÄ KRAMPUKSET TULEVAT.", screenW/2, 58, cWhite)
	textMid(dst, "OMAT LUODIT SATTUVAT KAVERIIN. KUOLLUT PUKKI OHJAA LAUMAA.", screenW/2, 69, cWhite)
	for i := range sim.MaxPlayers {
		x, y := float64(12+i*77), 84.0
		if i >= len(g.devs) {
			v.frameRect(dst, x, y, 72, 44, cDark)
			if i > len(g.devs) || g.frame/30%2 == 0 {
				textMid(dst, "PAINA", x+36, y+14, cGrey)
				textMid(dst, "TULTA", x+36, y+24, cGrey)
			}
			continue
		}
		v.frameRect(dst, x, y, 72, 44, suits[i])
		walk := g.frame / 12 % 2
		put(dst, v.sp.drawSanta(i, walk, false, 0.12+0.5*float64(i%3)/2, rgb{}), x+29, y+4)
		textMid(dst, sim.Names[i], x+36, y+22, suits[i])
		textMid(dst, g.devs[i].name(), x+36, y+33, cWhite)
	}
	if len(g.devs) > 0 && g.frame/30%2 == 0 {
		textMid(dst, "VALMIS-NAPPI ALOITTAA PELIN", screenW/2, 135, cYellow)
	}
	g.drawHelp(dst, 150)
	s := "ESC LOPETA   F11 KOKO RUUTU"
	if g.best != (best{}) {
		s = fmt.Sprintf("ENNÄTYS: %d YÖTÄ, %d TAPPOA   ", g.best.Nights, g.best.Kills) + s
	}
	textMid(dst, s, screenW/2, 258, cGreen)
}

func (g *game) drawHelp(dst *ebiten.Image, y float64) {
	rows := [][6]string{
		{"", "OHJAIN", "WASD", "+HIIRI", "NUOLET", "IJKL"},
		{"LIIKU/TÄHTÄÄ", "TATIT", "WASD", "HIIRI", "NUOLET", "IJKL"},
		{"TULI", "A/RT/RB", "VÄLI", "VASEN", "OIK.CTRL/N0", "B"},
		{"KAIVA/OTA/ASETA", "X/LT/LB", "E", "OIKEA", "OIK.SHIFT/N1", "H"},
		{"JOULUPALLO", "B", "Q", "Q", "ENTER/N2", "G"},
		{"RAIVO", "Y", "R", "R", "ASKELPAL./N3", "T"},
		{"VALMIS", "START", "TAB", "TAB", "DEL/N-ENTER", "6"},
		{"HAAMU: TULI = LAUMA LIPULLE, KAIVA = HYÖKKÄÄ, JOULUPALLO = VAIHDA LAUMA"},
	}
	cols := [6]float64{12, 118, 186, 238, 296, 400}
	for i, r := range rows {
		for k, s := range r {
			c := cLight
			if i == 0 {
				c = cYellow
			} else if k == 0 {
				c = cCyan
			}
			if i == len(rows)-1 {
				c = cPurple
			}
			text(dst, s, cols[k], y+float64(i)*12, c)
		}
	}
}

func (g *game) drawOver(dst *ebiten.Image) {
	v, w := &g.v, g.w
	h := float64(100 + 12*len(w.Players))
	v.rect(dst, 70, 50, 340, h, fade(cBlack, 0.9))
	v.frameRect(dst, 70, 50, 340, h, cRed)
	textScaled(dst, "PUKIT KAATUIVAT!", screenW/2-95, 60, 2, cRed)
	textMid(dst, fmt.Sprintf("SELVITYT YÖT: %d    TAPOT: %d", w.Survived, w.Kills), screenW/2, 82, cWhite)
	if g.record {
		textMid(dst, "UUSI ENNÄTYS!", screenW/2, 93, cYellow)
	}
	cols := [5]float64{84, 160, 212, 272, 340}
	for k, s := range [5]string{"PUKKI", "TAPOT", "KUOLEMAT", "OMIIN", "HAAMUNA"} {
		text(dst, s, cols[k], 108, cCyan)
	}
	for i, p := range w.Players {
		y := 121 + float64(i)*12
		text(dst, sim.Names[i], cols[0], y, suits[i])
		for k, n := range [4]int{p.Kills, p.Deaths, p.FF, p.Claws} {
			text(dst, fmt.Sprint(n), cols[k+1], y, cWhite)
		}
	}
	if g.overT > 150 {
		textMid(dst, "PAINA TULTA", screenW/2, 50+h-13, cYellow)
	}
}
