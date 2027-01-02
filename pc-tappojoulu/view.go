package main

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"tappojoulu/sim"
)

const pw, ph = sim.W * sim.Cell, sim.H * sim.Cell

var (
	suits = [sim.MaxPlayers]rgb{hex(0xe0202a), hex(0x23a83a), hex(0x2f62ff), hex(0xf5b615), hex(0xa63df0), hex(0x14c4c4)}

	cBlood  = rgb{0.42, 0.008, 0.016}
	cSnow   = rgb{0.9, 0.95, 1}
	cWhite  = rgb{1, 1, 1}
	cGold   = hex(0xffc93c)
	cRed    = hex(0xff3b3b)
	cGreen  = hex(0x6fe36a)
	cIce    = hex(0x9fdcff)
	cGrey   = hex(0x8a93a8)
	cPurple = hex(0xc77dff)
	cVomit  = rgb{0.2, 1, 0.1}
	cSick   = rgb{0.5, 0.62, 0.12}
)

type pkind int

const (
	pDrop  pkind = iota // blood in the air, stains where it lands
	pPiece              // tumbling sprite, stays on the ground for good
	pFire               // additive puff
	pSmoke              // puff over everything
	pDust               // light puff at ground level
	pSpark              // glowing streak
	pPuke               // like blood, but one's own fault
)

type particle struct {
	k          pkind
	x, y, z    float64
	vx, vy, vz float64
	life, max  int
	size, grow float64
	rot, vr    float64
	c          rgb
	name       string
	i          int
	gory       bool
	bounces    int
}

type decal struct {
	f    frame
	x, y float64
	l    look
}

// arc is a lightning.
type arc struct {
	x, y, x2, y2 float64
	t, max, i    int
}

type lamp struct {
	x, y, r   float64
	c         rgb
	life, max int
}

type popup struct {
	x, y, size float64
	s          string
	c          rgb
	life       int
}

type tracer struct {
	x, y, x2, y2 float64
	t            int
	w            float64
	c            rgb // black: what a bullet looks like
}

type shock struct {
	x, y, r, s float64
}

type pool struct {
	x, y float64
	t, i int
	size float64
}

// view is everything that is only for the eyes. The simulation does not know about it.
type view struct {
	g       *gfx
	b       *buffers
	ps      []particle
	stamps  []decal
	lamps   []lamp
	pops    []popup
	tracers []tracer
	arcs    []arc
	shocks  []shock
	pools   []pool
	litter  []particle // paper and splinters: gone by nightfall, unlike the blood
	tidy    float64    // how much of it is still to be seen
	tiles   [sim.NC]uint8
	ground  bool  // repaint the snowfield
	dug     []int // or only round these cells
	wipe    bool  // clear the decals
	rebase  bool  // put ground and decals together again
	thaw    bool  // cover most of the blood with new snow
	cleared []int
	shake   float64
	night   float64
	storm   float64
	windX   float64 // how far the wind has carried the snow
	windY   float64
	lobby   bool
	spawn   [4]int
	clock   float64
	combo   int
	comboT  int
	comboA  float64
	stop    int // hit-stop ticks
	stopCD  int
	bannerT int
	dusk    int // the tick it fell
	sizzle  int // the last warning about lights
	banner  string
	hp      [sim.MaxPlayers]float64 // lagging health bars
	stepAt  [sim.MaxPlayers]float64
	trod    [sim.MaxPlayers]int // steps of a mecha
	slow    int
	fires   int
	auto    bool
}

func (v *view) init(quality int) {
	v.g = loadGfx()
	v.auto = quality == 0
	if quality == 0 {
		quality = 4
	}
	v.b = newBuffers(float64(max(2, min(4, quality))))
}

// adapt renders fewer pixels when the graphics card cannot keep up. Called once per frame.
func (v *view) adapt() {
	if !v.auto || v.b.S <= 2 {
		return
	}
	if ebiten.ActualFPS() > 48 || !ebiten.IsFocused() {
		v.slow = 0
		return
	}
	if v.slow++; v.slow < 120 {
		return
	}
	v.slow = 0
	o := v.b
	v.b = newBuffers(o.S - 1)
	v.g.scaleTo(v.b.decalA, o.decalA, 1, ebiten.BlendCopy)
	v.g.scaleTo(v.b.decalN, o.decalN, 1, ebiten.BlendCopy)
	o.free()
	v.ground = true
}

func (v *view) reset(w *sim.World) {
	*v = view{g: v.g, b: v.b, auto: v.auto, ground: true, wipe: true, tiles: w.Map, clock: v.clock}
}

func rnd(a, b float64) float64 { return a + (b-a)*rand.Float64() }

func (v *view) add(p particle) {
	p.max = p.life
	if len(v.ps) < 3500 {
		v.ps = append(v.ps, p)
	}
}

func (v *view) stamp(n string, i int, x, y float64, l look) {
	switch v.tiles[sim.At(x, y)] {
	case sim.Water, sim.Border:
		return
	}
	if l.alpha == 0 {
		l.alpha = 1
	}
	if len(v.stamps) >= 3000 { // only when fast-forwarding
		v.stamps = append(v.stamps[:0], v.stamps[1500:]...)
	}
	v.stamps = append(v.stamps, decal{v.g.frame(n, i), x, y, l})
}

func (v *view) lamp(x, y, r float64, c rgb, life int) {
	v.lamps = append(v.lamps, lamp{x, y, r, c, life, life})
}

func (v *view) pop(x, y, size float64, s string, c rgb) {
	v.pops = append(v.pops, popup{x, y, size, s, c, 70})
}

// spray throws n drops of blood along (dx, dy).
func (v *view) spray(x, y, z, dx, dy, force float64, n int) {
	for range n {
		a := math.Atan2(dy, dx) + rand.NormFloat64()*0.5
		if dx == 0 && dy == 0 {
			a = rnd(0, 2*math.Pi)
		}
		s := force * rnd(0.15, 1.1)
		v.add(particle{k: pDrop, x: x, y: y, z: z + rnd(-1, 2), vx: math.Cos(a) * s, vy: math.Sin(a) * s, vz: rnd(0.1, 1.3) * math.Sqrt(force),
			life: 200, size: rnd(0.5, 1.7)})
	}
}

func (v *view) piece(n string, x, y, dx, dy, force float64, gory bool) {
	a := math.Atan2(dy, dx) + rand.NormFloat64()*0.9
	if dx == 0 && dy == 0 {
		a = rnd(0, 2*math.Pi)
	}
	s := force * rnd(0.3, 1.1)
	v.add(particle{k: pPiece, name: n, i: rand.IntN(8), x: x, y: y, z: rnd(3, 9), vx: math.Cos(a) * s, vy: math.Sin(a) * s, vz: rnd(0.9, 2.1) * math.Sqrt(force),
		life: 400, rot: rnd(0, 6), vr: rnd(-0.35, 0.35), size: 1, gory: gory})
}

// scrapOf lets a few pieces of something light fly.
func (v *view) scrapOf(n string, x, y float64) {
	for range 3 {
		v.scrap(x, y, 1)
		v.ps[len(v.ps)-1].name = n
	}
}

// scrap lets a piece of wrapping paper fly.
func (v *view) scrap(x, y, force float64) {
	a, s := rnd(0, 2*math.Pi), rnd(0.3, 1)*force
	v.add(particle{k: pPiece, name: "paper", i: rand.IntN(5), x: x, y: y, z: rnd(4, 12), vx: math.Cos(a) * s, vy: math.Sin(a) * s * 0.8, vz: rnd(1.2, 2.6),
		life: 400, rot: rnd(0, 6), vr: rnd(-0.5, 0.5), size: rnd(0.7, 1.2)})
}

func (v *view) puff(k pkind, x, y, z, spread, size float64, c rgb, life int) {
	a := rnd(0, 2*math.Pi)
	s := rnd(0, spread)
	v.add(particle{k: k, x: x, y: y, z: z, vx: math.Cos(a) * s, vy: math.Sin(a) * s * 0.7, vz: rnd(0, 0.3), life: life + rand.IntN(life/2+1), size: size * rnd(0.7, 1.3),
		grow: size * 0.02, rot: rnd(0, 6), vr: rnd(-0.03, 0.03), c: c, i: rand.IntN(4)})
}

func (v *view) sparks(x, y, z float64, n int, speed float64, c rgb) {
	for range n {
		a := rnd(0, 2*math.Pi)
		s := rnd(0.3, 1) * speed
		v.add(particle{k: pSpark, x: x, y: y, z: z, vx: math.Cos(a) * s, vy: math.Sin(a) * s * 0.8, vz: rnd(0, speed), life: 14 + rand.IntN(26), size: rnd(0.5, 1), c: c})
	}
}

// gore takes a body apart. t is the zombie type, 9 a Santa.
func (v *view) gore(t int, x, y, dx, dy float64, big bool) {
	switch t {
	case sim.Snowman:
		for range 9 {
			v.piece("snowball", x, y, dx, dy, 1.5, false)
		}
		v.piece("splinter", x, y, dx, dy, 1.5, false)
		v.spray(x, y, 6, dx, dy, 1.2, 14)
		return
	case sim.Troll:
		for range 5 {
			v.piece([]string{"ice0", "ice1"}[rand.IntN(2)], x, y, dx, dy, 1.4, true)
		}
	}
	v.pools = append(v.pools, pool{x, y, 70, rand.IntN(8), rnd(0.55, 0.85)})
	a := math.Atan2(dy, dx)
	if !big {
		v.stamp("streak", rand.IntN(8), x+dx*8, y+dy*6, look{rot: a, scale: rnd(0.6, 1)})
		v.spray(x, y, 7, dx, dy, 1.4, 22)
		n := "dead0"
		switch t {
		case sim.Elf:
			n = "dead1"
		case sim.Troll:
			n = "dead2"
		case 9:
			n = "deadS"
		}
		v.add(particle{k: pPiece, name: n, i: int(math.Round(a/(math.Pi/4)))&7 ^ 4, x: x, y: y, z: 2, vx: dx * 0.9, vy: dy * 0.9, vz: 0.8, life: 400, size: 1, gory: true, bounces: 2})
		if rand.IntN(3) > 0 {
			v.piece([]string{"meat0", "meat1", "guts", "eye"}[rand.IntN(4)], x, y, dx, dy, 1.3, true)
		}
		return
	}
	for range 3 {
		v.stamp("streak", rand.IntN(8), x+rnd(-5, 5), y+rnd(-4, 4), look{rot: rnd(0, 6.3), scale: rnd(0.8, 1.4)})
	}
	v.stamp("splat", rand.IntN(8), x, y, look{rot: rnd(0, 6), scale: rnd(0.8, 1.2)})
	v.spray(x, y, 7, dx*0.5, dy*0.5, 2.3, 50)
	v.spray(x, y, 7, 0, 0, 1.6, 30)
	parts := []string{"ribs", "guts", "guts", "heart", "meat0", "meat0", "meat1", "meat1", "bone", "bone", "eye", "eye"}
	switch t {
	case sim.Elf:
		parts = append(parts, "head1", "arm2", "arm2")
	case sim.Troll:
		parts = append(parts, "ice0", "ice0", "ice1", "ice1", "ice0")
	case 9:
		parts = append(parts, "headS", "boot", "boot")
	default:
		parts = append(parts, "head0", "arm0", "arm1", "leg0", "leg0")
	}
	for _, n := range parts {
		v.piece(n, x, y, dx*0.6, dy*0.6, 1.8, true)
	}
	for range 5 {
		v.puff(pDust, x, y, 6, 0.6, 7, cBlood, 22)
	}
}

// skewer leaves a body of type t in one piece on the spikes that killed it. It just bleeds.
func (v *view) skewer(t int, x, y float64) {
	if t == sim.Snowman { // falls apart where it stands
		for range 4 {
			v.piece("snowball", x, y, 0, 0, 0.5, false)
		}
		return
	}
	n := "dead0"
	switch t {
	case sim.Elf:
		n = "dead1"
	case sim.Troll:
		n = "dead2"
	}
	v.pools = append(v.pools, pool{x, y, 70, rand.IntN(8), rnd(0.4, 0.6)})
	v.spray(x, y, 4, 0, 0, 0.6, 8)
	v.add(particle{k: pPiece, name: n, i: rand.IntN(8), x: x, y: y, z: 1, life: 400, size: 1, gory: true})
}

func (v *view) boom(x, y float64, r int) {
	k := float64(r)
	v.shake = math.Min(22, v.shake+5+3.5*k)
	v.shocks = append(v.shocks, shock{x, y, 4, 3 + 2*k})
	v.lamp(x, y, 90+60*k, rgb{3, 1.7, 0.7}, 26)
	v.stamp("scorch", 0, x, y, look{rot: rnd(0, 6), scale: 0.45 + 0.35*k, alpha: 0.9})
	for range int(12 * k) {
		v.puff(pFire, x+rnd(-4, 4), y+rnd(-4, 4), 4, 1.1*k, 9+3*k, rgb{1, 0.55, 0.18}, 16)
		v.puff(pSmoke, x+rnd(-8, 8)*k, y+rnd(-8, 8)*k, 6, 0.4*k, 12+4*k, rgb{0.10, 0.09, 0.10}, 60)
	}
	v.sparks(x, y, 4, 26, 2.6, rgb{1, 0.75, 0.35})
	for range 10 {
		v.puff(pDust, x, y, 1, 1.6*k, 9, cSnow, 26)
	}
}

// vomit lets what p had for Christmas dinner out: a stream forward from the beard, and a puddle that stays.
func (v *view) vomit(p *sim.Player) {
	s, c := math.Sincos(p.Aim)
	for range 3 {
		k := rnd(0.5, 1.1)
		tint := cSick.mul(f32(rnd(0.7, 1.15)))
		v.add(particle{k: pPuke, x: p.X + c*4, y: p.Y + s*3, z: 9, vx: c*k + rnd(-.12, .12), vy: s*k*0.8 + rnd(-.12, .12), vz: rnd(0, 0.5), life: 90, size: rnd(0.8, 1.6), c: tint})
	}
}

func (v *view) say(s string) { v.banner, v.bannerT = s, 0 }

// consume turns the simulation's events into light, noise and mess.
func (v *view) consume(g *game, quiet bool) {
	v.show(g, g.w.Events, quiet)
	v.step(g.w)
	if w := g.w; !quiet && w.Tick%15 == 0 {
		song, heat := conduct(w)
		if g.snd.heat(heat); w.Phase == sim.Night { // the boss brings its own tune
			g.snd.play(song)
		}
	}
}

func (v *view) show(g *game, events []sim.Event, quiet bool) {
	w := g.w
	kills := 0
	for _, e := range events {
		snd := func(n string) {
			if !quiet {
				g.snd.effect(n, e.X/pw*2-1)
			}
		}
		x, y := e.X, e.Y
		switch e.Kind {
		case sim.EvShot:
			wd := 1.3
			if e.N > 0 {
				wd = 0.8
			}
			if m := w.Ride(w.Players[e.Who]); m != nil { // out of the barrels of the minigun
				gx, gy, gz := onMecha(m, 17, 8.2, 10.6)
				v.tracers = append(v.tracers, tracer{gx, gy - gz, e.X2, e.Y2 - 4, 5, 1.7, rgb{}})
				if w.Tick%2 == 0 {
					s, c := math.Sincos(m.Aim)
					v.lamp(gx+c*14, gy+s*14, 62, rgb{0.9, 0.6, 0.28}, 4)
					v.puff(pSmoke, gx, gy, gz/viewZ, 0.3, 3, rgb{0.5, 0.5, 0.55}, 20)
				}
				snd("shot")
				break
			}
			v.tracers = append(v.tracers, tracer{x, y - 5, e.X2, e.Y2 - 4, 5, wd, rgb{}})
			if e.N == 0 || len(v.tracers)%4 == 0 {
				v.lamp(x, y, 75, rgb{1.9, 1.3, 0.6}, 5)
				v.puff(pSmoke, x, y-5, 0, 0.2, 3, rgb{0.5, 0.5, 0.55}, 18)
			}
			if e.N > 0 {
				v.shake = math.Min(10, v.shake+0.9)
				snd("shotgun")
			} else {
				snd("shot")
			}
		case sim.EvSpark:
			v.sparks(x, y, 4, 3, 1.3, rgb{1, 0.8, 0.4})
			if e.N == int(sim.Wood) {
				v.piece("splinter", x, y, -e.DX, -e.DY, 0.8, false)
			} else if e.N == int(sim.Tree) {
				v.puff(pDust, x, y, 6, 0.4, 4, cSnow, 20)
			}
			snd("spark")
		case sim.EvTree:
			v.puff(pDust, x+rnd(-14, 14), y-rnd(4, 30), 6, 0.4, 4, cSnow, 24)
			if e.N > 4 {
				v.piece("splinter", x+rnd(-10, 10), y, 0, 0, 1, false)
				snd("thud")
			}
		case sim.EvHit:
			v.spray(x, y, 7, e.DX, e.DY, 1.3, 9)
			if rand.IntN(3) == 0 {
				v.stamp("streak", rand.IntN(8), x+e.DX*7, y+e.DY*7, look{rot: math.Atan2(e.DY, e.DX), scale: rnd(0.25, 0.5)})
			}
			snd("hit")
		case sim.EvKill:
			kills++
			t := e.N % 10
			big := e.N/10 == 1 || t == sim.Boss
			if e.N/10 == 2 && !big {
				v.skewer(t, x, y)
			} else {
				v.gore(t, x, y, e.DX, e.DY, big || rand.IntN(5) == 0)
			}
			if t == sim.Boss {
				for range 4 {
					v.gore(sim.Krampus, x+rnd(-8, 8), y+rnd(-8, 8), 0, 0, true)
				}
				v.pop(x, y-20, 90, "GRAND KRAMPUS IS DOWN!", cGold)
				v.stop = 24
				v.shake = 26
			}
			snd("splat")
		case sim.EvBoom:
			v.boom(x, y, e.N)
			if v.stopCD == 0 {
				v.stop, v.stopCD = 2, 40
			}
			snd("boom")
		case sim.EvHurt:
			v.spray(x, y, 8, e.DX, e.DY, 1, 4+e.N/2)
			v.shake = math.Min(12, v.shake+1.5)
			snd("hurt")
		case sim.EvDie:
			v.gore(9, x, y, e.DX, e.DY, true)
			v.shake = math.Min(20, v.shake+10)
			v.stop = 8
			snd("die")
		case sim.EvImpale:
			if e.N != 9 { // a stab through the foot
				v.spray(x, y, 3, 0, 0, 0.8, 8)
				v.stamp("splat", rand.IntN(8), x, y, look{rot: rnd(0, 6), scale: 0.3})
			} else {
				v.spray(x, y, 3, 0, 0, 1.5, 34)
				v.stamp("splat", rand.IntN(8), x, y, look{rot: rnd(0, 6), scale: 0.6})
				v.pop(x, y-14, 44, "OUCH!", cRed)
				v.shake = math.Min(12, v.shake+5)
			}
			snd("impale")
		case sim.EvBreak:
			if e.Who < 0 && w.Sleigh.On && !w.Sleigh.Evil && w.Phase == sim.Day { // the sleigh went through it
				v.shake = math.Min(9, v.shake+2)
				for range 4 {
					v.piece("splinter", x, y, w.Sleigh.Dir, 0, 2.6, false)
				}
				v.puff(pDust, x, y, 2, 1.6, 10, cSnow, 34)
			}
			switch uint8(e.N) {
			case sim.Wood:
				for range 9 {
					v.piece("splinter", x, y, 0, 0, 1.3, false)
				}
			case sim.Tree:
				for range 6 {
					v.piece("splinter", x, y, 0, 0, 1, false)
					v.puff(pDust, x, y, 8, 0.8, 8, cSnow, 30)
				}
			}
			for range 4 {
				v.puff(pDust, x, y, 2, 0.6, 7, rgb{0.6, 0.55, 0.5}, 26)
			}
			snd("break")
		case sim.EvHack:
			for range 3 {
				v.piece([]string{"meat0", "meat1", "guts", "bone", "ribs"}[rand.IntN(5)], x, y, 0, 0, 1.4, true)
			}
			v.piece([]string{"head0", "head1", "ice0", "head0"}[e.N&3], x, y, 0, 0, 1.4, true)
			v.stamp("splat", rand.IntN(8), x, y, look{rot: rnd(0, 6), scale: rnd(0.5, 0.8)})
			v.spray(x, y, 6, 0, 0, 1.3, 16)
			snd("splat")
		case sim.EvDig:
			c := cSnow
			for range 7 {
				v.puff(pDust, x+rnd(-3, 3), y, 2, 0.5, 4, c, 20)
			}
			snd("dig")
		case sim.EvPlace:
			for range 6 {
				v.puff(pDust, x+rnd(-4, 4), y+3, 0, 0.4, 5, cSnow, 20)
			}
			snd("place")
		case sim.EvPick:
			if e.N == 1 {
				v.pop(x, y-14, 34, "+2 BAUBLES", cGold)
			}
			snd("pick")
		case sim.EvWeapon:
			v.pop(x, y-16, 46, sim.WeaponNames[e.N]+"!", weaponColour(e.N))
			snd("rage")
		case sim.EvClimb:
			v.puff(pDust, x, y-8, 6, 0.4, 4, cSnow, 20)
			if w.Map[e.N] == sim.Rock {
				v.piece("stone", x, y, 0, 0, 0.8, false)
			}
			snd("thud")
		case sim.EvDry:
			v.pop(x, y-16, 38, "CLICK", cGrey)
			snd("click")
		case sim.EvPump:
			if e.N > 0 {
				v.pop(x, y-16, 40, "CHA-CHAK!", cGold)
				for range 4 {
					v.piece("splinter", x, y, 1, 0, 0.8, false)
				}
			}
			snd("pump")
		case sim.EvRip:
			for range 5 {
				v.scrap(x, y, 1.5)
			}
			snd("rip")
		case sim.EvPresent:
			for range 26 {
				v.scrap(x, y, 2.6)
			}
			v.sparks(x, y, 8, 18, 2.2, cGold)
			switch e.N {
			case sim.GiftElf:
				v.pop(x, y-24, 48, "STOWAWAY ELF!", cGreen)
				snd("roar")
			case sim.GiftBomb:
				v.pop(x, y-24, 48, "WRONG PRESENT!", cRed)
			case sim.GiftTwo:
				v.pop(x, y+10, 40, "TWO OF THEM!", cGold)
			}
			snd("rip")
		case sim.EvLift:
			t := sim.Tier[e.N]
			v.pop(x, y-34, 50+4*float64(t), sim.WeaponNames[e.N]+"!", weaponColour(e.N))
			if t >= 4 {
				v.pop(x, y-48, 36, fmt.Sprint("TIER ", t), cWhite)
				v.sparks(x, y-10, 14, 30, 2.6, weaponColour(e.N))
			}
			v.lamp(x, y, 90+20*float64(t), weaponColour(e.N).mul(1.5), 40)
			snd("tadaa")
		case sim.EvEmpty:
			if e.N < 0 {
				v.pop(x, y-30, 48, "OUT OF FUEL!", cRed)
			} else {
				v.pop(x, y-16, 34, "EMPTY", cGrey)
				v.piece("splinter", x, y, 0, 0, 1.2, false)
			}
			snd("deny")
		case sim.EvFrost:
			if p := w.Players[e.Who]; true {
				s, c := math.Sincos(p.Aim)
				for range 7 {
					k := rnd(1.6, 3)
					v.add(particle{k: pDust, x: x + c*7, y: y - 3 + s*7, z: 2, vx: c*k + rnd(-.4, .4), vy: s*k + rnd(-.4, .4), life: 22, size: 3, grow: 0.3, rot: rnd(0, 6), c: rgb{0.6, 0.88, 1}, i: rand.IntN(4)})
				}
				v.lamp(x+c*25, y+s*25, 60, rgb{0.25, 0.6, 1}, 8)
			}
			snd("frost")
		case sim.EvFreeze:
			v.sparks(x, y, 5, 8, 1.2, rgb{0.6, 0.9, 1})
			if e.N == 1 {
				v.lamp(x, y, 50, rgb{0.4, 0.9, 1.4}, 14)
				snd("freeze")
			}
		case sim.EvZap:
			v.arcs = append(v.arcs, arc{x, y - 5, e.X2, e.Y2 - 5, 9, 9, e.N})
			v.lamp(e.X2, e.Y2, 60, bulbs[e.N%4].mul(1.6), 9)
			v.sparks(e.X2, e.Y2, 6, 4, 1.6, bulbs[e.N%4])
			snd("zap")
		case sim.EvSpin:
			snd("spin")
		case sim.EvSaw:
			v.sparks(x, y, 4, 3, 1.6, rgb{1, 0.8, 0.4})
			v.shake = math.Min(10, v.shake+0.25)
			snd("saw")
		case sim.EvHammer:
			v.puff(pDust, x, y, 8, 0.6, 6, cSnow, 22)
			v.sparks(x, y, 2, 6, 1.6, rgb{1, 0.8, 0.4})
			v.shocks = append(v.shocks, shock{x, y, 3, 1.1})
			v.shake = math.Min(10, v.shake+0.8)
			snd("hammer")
		case sim.EvBlow:
			if p := w.Players[e.Who]; true {
				s, c := math.Sincos(p.Aim)
				for range 4 {
					k := rnd(2.2, 3.6)
					v.add(particle{k: pDust, x: x + c*9, y: y - 3 + s*9, z: 1, vx: c*k + rnd(-.3, .3), vy: s*k + rnd(-.3, .3), life: 24, size: 2.5, grow: 0.25, rot: rnd(0, 6), c: cSnow, i: rand.IntN(4)})
				}
			}
			snd("blow")
		case sim.EvDeny:
			snd("deny")
		case sim.EvHot:
			for range 6 {
				v.puff(pSmoke, x, y-6, 2, 0.3, 5, rgb{0.6, 0.6, 0.65}, 40)
			}
			snd("hot")
		case sim.EvSwap:
			v.pop(x, y-16, 34, sim.WeaponNames[e.N], cWhite)
			snd("swap")
		case sim.EvDash:
			for range 7 {
				v.puff(pDust, x, y+2, 5, 0.7, 5, cSnow, 20)
			}
			snd("dash")
		case sim.EvShove:
			v.shocks = append(v.shocks, shock{x, y, 2, 1.2})
			snd("shove")
		case sim.EvSwing:
			if e.N == 1 {
				snd("clang")
			} else {
				snd("bite")
			}
		case sim.EvHop:
			if e.N >= 0 {
				v.pop(x, y-20, 34, "UPSY-DAISY!", cGold)
			}
			snd("place")
		case sim.EvWipe:
			v.spray(x, y-8, 6, 1, 0, 1, 6)
			v.stamp("streak", rand.IntN(8), x+5, y+3, look{rot: rnd(-0.4, 0.4), scale: 0.3})
			snd("wipe")
		case sim.EvSick:
			v.pop(x, y-18, 46, "BLEURGH!", cSick)
			snd("sick")
		case sim.EvHo:
			v.pop(x, y-18, 52, [4]string{"HO HO HO!", "YOU'RE ON MY NAUGHTY LIST!", "ANY NAUGHTY CHILDREN HERE?", "HO HO HO! COME AND GET IT!"}[e.N%4], cRed)
			v.shocks = append(v.shocks, shock{x, y, 6, 1.5})
			snd("ho")
		case sim.EvRage:
			v.pop(x, y-16, 60, "RAGE!", cRed)
			v.lamp(x, y, 160, rgb{2, 0.3, 0.2}, 40)
			v.shocks = append(v.shocks, shock{x, y, 4, 3})
			snd("rage")
		case sim.EvThrow:
			snd("throw")
		case sim.EvDizzy:
			v.pop(x, y-26, 52, "CRUNCH!", cGold)
			snd("clang")
		case sim.EvUnwrap:
			if w.Tick-v.sizzle > 2*sim.TPS || w.Tick < v.sizzle {
				v.sizzle = w.Tick
				v.pop(x, y-16, 40, "THE LIGHTS ARE SIZZLING!", cGold)
			}
			snd("swap")
		case sim.EvLit:
			if e.N == 1 {
				v.pop(x, y-16, 48, "THROW IT!", cRed)
			}
			snd("hot")
		case sim.EvIgnite:
			for range 6 {
				v.puff(pFire, x, y, 4, 0.5, 6, rgb{1, 0.5, 0.15}, 18)
			}
			snd("ignite")
		case sim.EvFlame:
			d := math.Atan2(e.Y2-y, e.X2-x)
			l := math.Hypot(e.X2-x, e.Y2-y)
			for range 3 {
				s := l / 20 * rnd(0.8, 1.1)
				v.add(particle{k: pFire, x: x, y: y, z: 4, vx: math.Cos(d+rnd(-.12, .12)) * s, vy: math.Sin(d+rnd(-.12, .12)) * s, vz: 0.05, life: 20, size: 3, grow: 0.45,
					rot: rnd(0, 6), c: rgb{1, 0.5, 0.14}, i: rand.IntN(4)})
			}
			if w.Tick%3 == 0 {
				v.lamp((x+e.X2)/2, (y+e.Y2)/2, 100, rgb{1.5, 0.75, 0.25}, 6)
			}
			snd("flame")
		case sim.EvCharge:
			snd("charge")
		case sim.EvBeam:
			pink := rgb{1, 0.25, 0.5}
			for i := range 3 { // red, white and wide
				v.tracers = append(v.tracers, tracer{x, y - 6, e.X2, e.Y2 - 5, 20 - 5*i, 3.2 - 1.1*float64(i), []rgb{pink, {1, 0.1, 0.15}, cWhite}[i]})
			}
			d := math.Hypot(e.X2-x, e.Y2-y)
			for r := 0.0; r < d; r += 7 { // a candy-cane spiral stays in the air
				s := 4 * math.Sin(r*0.16)
				v.add(particle{k: pSpark, x: x + (e.X2-x)*r/d - (e.Y2-y)/d*s, y: y + (e.Y2-y)*r/d + (e.X2-x)/d*s, z: 7, vx: rnd(-.15, .15), vy: rnd(-.15, .15), vz: 0.35, life: 26 + rand.IntN(16), size: 1.3, c: []rgb{pink, cWhite}[int(r/7)%2]})
			}
			for t := 0.1; t < 1; t += 0.2 {
				v.lamp(x+(e.X2-x)*t, y+(e.Y2-y)*t, 80, pink.mul(1.6), 16)
			}
			v.shake = math.Min(14, v.shake+6)
			snd("rail")
		case sim.EvRing:
			v.sparks(x, y, 5, 5, 1.8, rgb{1, 0.8, 0.4})
			if e.N == 1 {
				snd("buzz")
			} else {
				snd("ring")
			}
		case sim.EvStick:
			v.sparks(x, y, 5, 12, 1.6, rgb{1, 0.8, 0.4})
			if t := uint8(e.N); t == sim.Wood || t == sim.Tree || t == sim.Yule {
				v.piece("splinter", x, y, 0, 0, 0.8, false)
			}
			snd("stick")
		case sim.EvOven:
			v.pop(x, y-18, 34, "DING!", cGold)
			for range 4 {
				v.puff(pSmoke, x, y-6, 4, 0.3, 4, rgb{0.8, 0.75, 0.7}, 34)
			}
			v.lamp(x, y, 70, rgb{1.5, 0.7, 0.25}, 14)
			snd("ding")
		case sim.EvNibble:
			v.spray(x, y, 4, 0, 0, 0.6, 5)
			if rand.IntN(3) == 0 {
				v.pop(x+rnd(-4, 4), y-12, 24, [3]string{"CHOMP", "NOM", "CRUNCH"}[rand.IntN(3)], rgb{1, 0.75, 0.45})
			}
			snd("nibble")
		case sim.EvCrumble:
			for range 4 {
				v.scrapOf("crumb", x, y)
			}
			snd("crumble")
		case sim.EvBoard:
			if e.N == 2 {
				v.pop(x, y-30, 52, "SANTA MECHA!", cGold)
				v.shocks = append(v.shocks, shock{x, y, 4, 1.8})
				snd("rage")
			}
			for range 8 {
				v.puff(pSmoke, x, y, 6, 0.8, 5, rgb{0.7, 0.7, 0.75}, 34)
			}
			snd("board")
		case sim.EvRam:
			v.spray(x, y, 7, e.DX*2, e.DY*2, 1.6, 12)
			v.puff(pDust, x, y, 3, 1, 6, cSnow, 20)
			v.shake = math.Min(12, v.shake+2.5)
			snd("ram")
		case sim.EvCrash:
			v.sparks(x, y, 8, 14, 2, rgb{1, 0.85, 0.5})
			for range 8 {
				v.puff(pDust, x+rnd(-6, 6), y+rnd(-4, 4), 5, 0.9, 7, cSnow, 28)
			}
			v.shocks = append(v.shocks, shock{x, y, 4, 1.6})
			v.shake = math.Min(14, v.shake+6)
			snd("crash")
		case sim.EvCrouch:
			for range 8 {
				v.puff(pSmoke, x+rnd(-7, 7), y+2, 3, 0.9, 4, rgb{0.8, 0.8, 0.85}, 26)
			}
			snd("hiss")
		case sim.EvSalvo:
			for range 14 {
				v.puff(pSmoke, x, y-4, 14, 0.9, 6, rgb{0.6, 0.6, 0.65}, 44)
			}
			v.shake = math.Min(12, v.shake+3)
			v.lamp(x, y, 120, rgb{1.9, 1.2, 0.6}, 16)
			snd("salvo")
		case sim.EvDoom:
			for range 7 {
				v.piece("plate", x, y, 0, 0, 1.7, false)
			}
			v.sparks(x, y, 10, 30, 2.4, rgb{1, 0.85, 0.5})
			v.pop(x, y-30, 64, "IT IS GOING TO BLOW!", cRed)
			v.shake = math.Min(14, v.shake+6)
			snd("doom")
		case sim.EvWreck:
			for range 16 {
				v.piece("plate", x, y, 0, 0, 3, false)
			}
			v.shake = 22
			v.lamp(x, y, 260, rgb{3, 1.8, 0.8}, 40)
			snd("wreck")
		case sim.EvSuck:
			v.shocks = append(v.shocks, shock{x, y, 30, 1.6})
			v.pop(x, y-20, 40, "CRACK", rgb{0.7, 0.55, 1})
			snd("suck")
		case sim.EvBurst:
			for range 40 {
				a, s := rnd(0, 2*math.Pi), rnd(1, 3)
				v.add(particle{k: pSpark, x: x, y: y, z: 5, vx: math.Cos(a) * s, vy: math.Sin(a) * s, vz: rnd(0.5, 2.5), life: 30 + rand.IntN(30), size: 1.4, c: rgb{0.6, 0.4, 1}})
			}
			v.lamp(x, y, 200, rgb{1.2, 0.8, 2.4}, 26)
		case sim.EvBfg:
			v.lamp(x, y, 160, rgb{2, 1.4, 0.7}, 24)
			v.shake = math.Min(14, v.shake+5)
			for range 14 {
				v.puff(pSmoke, x, y-4, 2, 0.8, 6, rgb{0.6, 0.6, 0.65}, 44)
			}
			v.pop(x, y-20, 52, "HAPPY NEW YEAR!", cGold)
			snd("bfg")
		case sim.EvSlash:
			if p := w.Players[e.Who]; true {
				pink := rgb{1, 0.3, 0.4}
				for i := -5; i < 5; i++ {
					a, b := p.Aim+float64(i)*0.33, p.Aim+float64(i+1)*0.33
					v.tracers = append(v.tracers, tracer{x + 20*math.Cos(a), y - 5 + 17*math.Sin(a), x + 20*math.Cos(b), y - 5 + 17*math.Sin(b), 9, 2.2, pink})
				}
				v.lamp(x, y, 70, pink.mul(1.6), 9)
			}
			snd("sabre")
		case sim.EvClank:
			v.sparks(x, y, 8, 3+e.N/3, 1.6, rgb{1, 0.9, 0.7})
			snd("clank")
		case sim.EvStomp:
			v.shocks = append(v.shocks, shock{x, y, 4, 2.4})
			for range 12 {
				v.puff(pDust, x+rnd(-8, 8), y+rnd(-3, 5), 4, 0.9, 6, cSnow, 26)
			}
			if v.shake = math.Min(14, v.shake+4); e.N == 1 && !quiet {
				v.pop(x, y-34, 64, "A SANTA MECHA!", cGold)
				snd("tadaa")
			}
			snd("stomp")
		case sim.EvRocket:
			snd("rocket")
		case sim.EvFirework:
			c, n, far, bright := suits[rand.IntN(6)], 46, 3.4, 1.0
			if e.N > 0 { // of a whole box of them
				c, n, far, bright = fireworks[(e.N-1)%len(fireworks)], 30, 2.6, 0.5
				v.stamp("scorch", 0, x, y, look{rot: rnd(0, 6), scale: 0.3, alpha: 0.5})
				v.sparks(x, y, 6, 8, 1.6, cWhite)
				v.shake = math.Min(9, v.shake+1.2)
				snd("crackle")
			}
			for range n {
				a, s := rnd(0, 2*math.Pi), rnd(0.45*far, far)
				v.add(particle{k: pSpark, x: x, y: y, z: 6, vx: math.Cos(a) * s, vy: math.Sin(a) * s, vz: rnd(0.5, 2.5), life: 40 + rand.IntN(30), size: 1.3, c: c})
			}
			v.lamp(x, y, 70+120*bright, c.mul(f32(2.4*bright)), 34)
		case sim.EvStage:
			v.sparks(x, y, 10, 20, 2, cGold)
			snd("tadaa")
		case sim.EvFade:
			for range 5 {
				v.puff(pDust, x+rnd(-3, 3), y, 2, 0.4, 5, cSnow, 40)
			}
		case sim.EvFall:
			v.puff(pDust, x, y, 1, 0.5, 6, cSnow, 20)
			snd("land")
		case sim.EvSleigh:
			if e.N == 2 && !quiet {
				v.pop(x, y-30, 60, "HO HO HO, GOOD LUCK!", cRed)
			}
			if e.N == 1 {
				if !quiet {
					v.pop(pw/2, 60, 80, "THE DARK SLEIGH!", cRed)
				}
				snd("night")
			}
			if !quiet {
				g.snd.effect("bells", 0)
			}
		case sim.EvLand:
			for range 7 {
				v.puff(pDust, x+rnd(-3, 3), y+2, 0, 0.6, 5, cSnow, 22)
			}
			snd("land")
		case sim.EvThud:
			v.piece("splinter", x, y, 0, 0, 0.5, false)
			snd("thud")
		case sim.EvBoss:
			v.shake = math.Min(14, v.shake+7)
			if e.N == 0 && !quiet {
				v.pop(x, y-14, 70, "GRAND KRAMPUS!", cRed)
			}
			snd("roar")
		case sim.EvHerd:
			if e.N == 0 {
				if !quiet {
					v.pop(x, 46, 110, "STAMPEDE!", cRed)
				}
				snd("quake")
			}
		case sim.EvHoof:
			v.puff(pDust, x, y, 3, 1, 6, cSnow, 20)
			v.spray(x, y, 6, e.DX, e.DY, 1.4, 5)
			if e.N == 0 {
				v.shake = math.Min(14, v.shake+6)
			}
			snd("trample")
		case sim.EvSlam:
			v.shake = math.Min(20, v.shake+12)
			v.shocks = append(v.shocks, shock{x, y, 4, 7})
			for range 26 {
				v.puff(pDust, x, y, 1, 2, 9, cSnow, 30)
			}
			snd("boom")
		case sim.EvFlag:
			snd("flag")
		case sim.EvNight:
			if !quiet {
				g.snd.play(nightSong(e.N))
			}
			v.say(fmt.Sprintf("NIGHT %d", e.N))
			v.dusk = w.Tick
			snd("night")
		case sim.EvDawn:
			if !quiet {
				g.snd.play(songDawn)
			}
			v.say("MORNING")
			v.thaw = true
		case sim.EvOver:
			if !quiet {
				g.snd.play(songDeath)
			}
		}
	}
	if n := len(w.Herd.Deer); n > 0 && !quiet && w.Tick%7 == 0 {
		g.snd.effect([2]string{"gallop", "hoofs"}[w.Tick/7%2], w.Herd.Deer[n/2].X/pw*2-1)
	}
	for _, m := range w.Mechas {
		v.tread(w, m, func(n string) {
			if !quiet {
				g.snd.effect(n, m.X/pw*2-1)
			}
		})
	}
	if kills > 0 {
		v.combo += kills
		v.comboT = 80
		v.comboA = 1
	}
	if v.comboT > 0 {
		if v.comboT--; v.comboT == 0 {
			v.combo = 0
		}
	}
}

// step moves everything that is not simulated.
func (v *view) step(w *sim.World) {
	v.clock += 1.0 / 60
	if w.Phase == sim.Night && w.Tick-v.dusk < 120 {
		if v.tidy -= 0.012; v.tidy <= 0 {
			v.tidy, v.litter = 0, v.litter[:0]
		}
	} else {
		v.tidy = 1
	}
	v.bannerT++
	v.comboA *= 0.9
	if v.stopCD > 0 {
		v.stopCD--
	}
	for c, t := range w.Map {
		if o := v.tiles[c]; t != o {
			v.tiles[c] = t
			v.dug = append(v.dug, c)
			if t != sim.Rubble && t < sim.Solid && t != sim.Spike && o != sim.Spike {
				v.cleared = append(v.cleared, c)
			}
		}
	}
	approach := func(a *float64, to, by float64) { *a += math.Max(-by, math.Min(by, to-*a)) }
	dark := 0.0
	if v.lobby || w.Phase != sim.Day {
		dark = 1
	} else if w.Stage == sim.StageGifts && w.T < 6*sim.TPS {
		dark = 0.55 * (1 - float64(w.T)/(6*sim.TPS))
	}
	approach(&v.night, dark, 0.012)
	st := 0.0
	if w.WindX != 0 || w.WindY != 0 {
		st = 1
	}
	approach(&v.storm, st, 0.01)
	v.windX += w.WindX * 2
	v.windY += w.WindY * 2
	v.shake *= 0.88
	if w.Spawners != v.spawn {
		v.spawn, v.ground = w.Spawners, true
	}

	for i, p := range w.Players {
		approach(&v.hp[i], float64(p.HP), 0.7)
		if p.Dead {
			continue
		}
		if p.Walk-v.stepAt[i] > 6 {
			v.stepAt[i] = p.Walk
			sd := 1.5 * float64(1-2*(int(p.Walk/6)&1))
			s, c := math.Sincos(p.Aim)
			v.stamp("foot", 0, p.X-s*sd, p.Y+c*sd*0.8, look{rot: p.Aim, alpha: 0.8})
			if p.Blood > 0.35 && rand.IntN(3) == 0 {
				v.stamp("drip", rand.IntN(8), p.X-s*sd, p.Y+c*sd, look{rot: rnd(0, 6), scale: rnd(0.2, 0.3+0.5*p.Blood), alpha: 0.8})
			}
		}
		if p.HP < 35 && !p.Riding && w.Tick%11 == 0 {
			v.spray(p.X, p.Y, 6, 0, 0, 0.4, 1)
		}
		if p.Burn > 0 {
			v.flames(p.X, p.Y, 3)
		}
		if p.Heaves() > 0.5 {
			v.vomit(p)
		}
		if p.CarryFuse > 0 && w.Tick%2 == 0 {
			v.sparks(p.X+2, p.Y, 20, 2, 0.8, cGold)
		}
	}
	for _, z := range w.Zombies {
		z.Look += math.Remainder(z.Dir-z.Look, 2*math.Pi) * 0.22
		if z.HP*2 <= z.MaxHP && (w.Tick+z.Cell)%10 == 0 && z.Type != sim.Snowman {
			v.spray(z.X, z.Y, 6, 0, 0, 0.35, 1)
		}
		if z.Burn > 0 && (w.Tick+z.Cell)%2 == 0 {
			v.flames(z.X, z.Y, 3)
		}
	}
	v.hooves(w)
	v.fires = 0
	for c, f := range w.Fire {
		if f > 0 {
			v.fires++
			if x, y := sim.XY(c); (w.Tick+c*3)%3 == 0 {
				h := 1.0
				if w.Map[c] >= sim.Solid {
					h = 8
				}
				v.flames(x+rnd(-3, 3), y+rnd(-2, 3), rnd(0, h))
			}
		}
	}
	for _, b := range w.Bundles {
		if b.Fuse > 0 {
			v.sparks(b.X+2, b.Y, b.Z+7, 1, 0.8, cGold)
		}
	}
	for _, m := range w.Mechas {
		v.fumes(w, m)
	}
	for _, t := range w.Toys {
		if (t.Kind == sim.ToyMissile || t.Kind == sim.ToyShell) && w.Tick%2 == 0 {
			v.puff(pSmoke, t.X, t.Y, 11, 0.1, 2.5, rgb{0.6, 0.6, 0.65}, 26)
			v.add(particle{k: pSpark, x: t.X, y: t.Y, z: 11, vx: rnd(-.3, .3), vy: rnd(-.3, .3), life: 20, size: 1, c: fireworks[t.N%len(fireworks)]})
		}
	}
	for _, r := range w.Rockets {
		v.sparks(r.X, r.Y, 4, 3, 0.7, rgb{1, 0.7, 0.3})
		v.puff(pSmoke, r.X, r.Y-3, 0, 0.1, 3, rgb{0.6, 0.6, 0.65}, 30)
	}

	keep := v.ps[:0]
	for _, p := range v.ps {
		p.life--
		p.x += p.vx
		p.y += p.vy
		p.z += p.vz
		p.rot += p.vr
		switch p.k {
		case pDrop:
			p.vz -= 0.11
			if p.z <= 0 {
				a := math.Atan2(p.vy, p.vx)
				if math.Hypot(p.vx, p.vy) > 0.9 && rand.IntN(4) == 0 {
					v.stamp("streak", rand.IntN(8), p.x, p.y, look{rot: a, scale: p.size * 0.2})
				} else {
					v.stamp("drip", rand.IntN(8), p.x, p.y, look{rot: a, scale: p.size * 0.4})
				}
				continue
			}
		case pPuke:
			p.vz -= 0.09
			if p.z <= 0 {
				v.stamp("dot", 0, p.x, p.y, look{tint: p.c, all: 1, scale: p.size * 0.22, alpha: 0.85})
				continue
			}
		case pPiece:
			p.vz -= 0.1
			if p.gory && p.life%5 == 0 && p.z > 1 {
				v.add(particle{k: pDrop, x: p.x, y: p.y, z: p.z, vz: 0.1, life: 100, size: rnd(0.5, 1.2)})
			}
			if t := v.tiles[sim.At(p.x, p.y)]; t >= sim.Solid && p.z < 7 {
				p.x -= p.vx * 1.5
				p.y -= p.vy * 1.5
				p.vx, p.vy = -p.vx*0.35, -p.vy*0.35
			}
			if p.z <= 0 {
				p.z = 0
				if p.bounces++; p.bounces > 2 || math.Abs(p.vz) < 0.5 {
					if t := v.tiles[sim.At(p.x, p.y)]; t != sim.Water && p.gory {
						v.stamp("splat", rand.IntN(8), p.x, p.y, look{rot: rnd(0, 6), scale: rnd(0.2, 0.4)})
						v.stamp(p.name, p.i, p.x, p.y, v.pieceLook(&p))
					} else if t < sim.Solid && t != sim.Water && v.tidy >= 1 {
						if v.litter = append(v.litter, p); len(v.litter) > 260 {
							v.litter = v.litter[1:]
						}
					}
					continue
				}
				p.vz = -p.vz * 0.45
				p.vx *= 0.55
				p.vy *= 0.55
				p.vr *= 0.6
			}
		case pSpark:
			p.vz -= 0.07
			if p.z < 0 {
				p.z, p.vz = 0, -p.vz*0.4
			}
			p.vx *= 0.96
			p.vy *= 0.96
		default:
			p.vx = p.vx*0.93 + w.WindX*0.03
			p.vy = p.vy*0.93 + w.WindY*0.03
			p.size += p.grow
		}
		if p.life > 0 {
			keep = append(keep, p)
		}
	}
	v.ps = keep

	pl := v.pools[:0]
	for _, p := range v.pools {
		p.t--
		if p.t%14 == 0 {
			k := 1 - float64(p.t)/70
			v.stamp("splat", p.i, p.x, p.y+1, look{scale: p.size * (0.35 + 0.65*k), alpha: 0.75, rot: float64(p.i)})
		}
		if p.t > 0 {
			pl = append(pl, p)
		}
	}
	v.pools = pl
	ls := v.lamps[:0]
	for _, l := range v.lamps {
		if l.life--; l.life > 0 {
			ls = append(ls, l)
		}
	}
	v.lamps = ls
	as := v.arcs[:0]
	for _, a := range v.arcs {
		if a.t--; a.t > 0 {
			as = append(as, a)
		}
	}
	v.arcs = as
	ts := v.tracers[:0]
	for _, t := range v.tracers {
		if t.t--; t.t > 0 {
			ts = append(ts, t)
		}
	}
	v.tracers = ts
	ss := v.shocks[:0]
	for _, s := range v.shocks {
		s.r += 3.4
		if s.s *= 0.9; s.s > 0.25 {
			ss = append(ss, s)
		}
	}
	v.shocks = ss
	pp := v.pops[:0]
	for _, p := range v.pops {
		p.y -= 0.22
		if p.life--; p.life > 0 {
			pp = append(pp, p)
		}
	}
	v.pops = pp
}

// tread is what one hears and feels of a mecha on the move.
func (v *view) tread(w *sim.World, m *sim.Mecha, snd func(string)) {
	if m.Pilot < 0 || m.Doom > 0 {
		return
	}
	speed := math.Hypot(m.VX, m.VY)
	if n := int(m.Walk / mechaStride); n != v.trod[m.Pilot] { // a foot comes down
		v.trod[m.Pilot] = n
		if w.Players[m.Pilot].DashT == 0 {
			s, c := math.Sincos(m.Hull)
			sd := 4.6 * float64(1-2*(n&1))
			x, y := m.X-s*sd+c*3, m.Y+2+c*sd+s*3
			v.stamp("foot", 0, x, y, look{rot: m.Hull, scale: 2.7, alpha: 0.9})
			for range 4 {
				v.puff(pDust, x+rnd(-3, 3), y+rnd(-2, 2), 1, 0.7, 4, cSnow, 22)
			}
			v.shocks = append(v.shocks, shock{x, y, 2, 0.5 + 0.5*speed})
			v.shake = math.Min(8, v.shake+0.8+1.4*speed)
			snd("step")
		}
	}
	switch {
	case w.Tick%11 != 0:
	case speed > 0.4:
		snd("engine")
	default:
		snd("idle")
	}
	if math.Abs(m.Turn) > 0.02 && w.Tick%7 == 0 {
		snd("servo")
	}
}

// fumes is the smoke out of the chimneys of a mecha, and later out of everywhere.
func (v *view) fumes(w *sim.World, m *sim.Mecha) {
	if m.Z > 0 {
		return
	}
	hard := math.Hypot(m.SX, m.SY) > 0.8 || m.Boot > 0 // at work
	if m.Pilot >= 0 && (w.Tick%5 == 0 || hard && w.Tick%2 == 0) {
		x, y, z := onMecha(m, -5.7, 3*float64(1-2*(w.Tick/5&1)), 22.5)
		v.add(particle{k: pSmoke, x: x, y: y, z: z / 0.8, vx: rnd(-.1, .1), vy: rnd(-.1, .1), vz: 0.35, life: 36, size: 2.5, grow: 0.14, rot: rnd(0, 6), c: rgb{0.3, 0.3, 0.34}, i: rand.IntN(4)})
	}
	if k := float64(m.HP) / sim.MechaHP; k < 0.5 && w.Tick%(3+int(k*20)) == 0 {
		v.puff(pSmoke, m.X+rnd(-7, 7), m.Y, rnd(8, 20), 0.2, 5, rgb{0.1, 0.09, 0.1}, 50)
		if k < 0.25 {
			v.flames(m.X+rnd(-7, 7), m.Y, rnd(6, 18))
			v.sparks(m.X+rnd(-7, 7), m.Y, 14, 2, 1.2, rgb{1, 0.8, 0.4})
		}
	}
	if m.Doom > 0 {
		v.flames(m.X+rnd(-9, 9), m.Y, rnd(2, 20))
	}
}

// hooves throws up the snow that the herd runs through, most of it on the outside of a bend, and leaves its tracks.
func (v *view) hooves(w *sim.World) {
	h := &w.Herd
	if h.Warn > 0 {
		k := 1 - float64(h.Warn)/sim.HerdWarn
		v.shake = math.Max(v.shake, 1+3*k)
		if w.Tick%2 == 0 { // it rises behind the mountains
			v.puff(pDust, h.Mid+rnd(-1, 1)*sim.HerdHalf, rnd(0, 10), 4, 0.8, 5+5*k, cSnow, 34)
		}
	}
	if len(h.Deer) > 0 {
		v.shake = math.Max(v.shake, math.Min(5, 1+float64(len(h.Deer))/6))
	}
	for i := range h.Deer {
		d := &h.Deer[i]
		if d.Air > 0.3 || d.Y < 0 || d.Y > ph {
			continue
		}
		if (w.Tick+i)%5 == 0 {
			v.puff(pDust, d.X-d.VX*3, d.Y-d.VY*3, 0, 0.4, 2.6, cSnow, 18)
			v.stamp("foot", 0, d.X+rnd(-3, 3), d.Y+rnd(-2, 2), look{rot: math.Atan2(d.VY, d.VX), scale: 1.2})
		}
		if b := math.Abs(d.Lean); b > 0.35 && (w.Tick+i)%3 == 0 { // skids
			s := math.Copysign(1, d.Lean)
			v.add(particle{k: pDust, x: d.X + d.VY*s*2, y: d.Y - d.VX*s*2, z: 1, vx: d.VX*0.35 + d.VY*s*0.5*b, vy: d.VY*0.35 - d.VX*s*0.5*b, vz: rnd(0.1, 0.5),
				life: 16 + rand.IntN(10), size: rnd(1.6, 3.4), grow: 0.1, rot: rnd(0, 6), c: cSnow, i: rand.IntN(4)})
		}
	}
}

func (v *view) pieceLook(p *particle) look {
	l := look{tint: suits[0], rot: p.rot, scale: p.size}
	if p.gory {
		l.blood = 0.42
	}
	return l
}

func (v *view) flames(x, y, z float64) {
	v.add(particle{k: pFire, x: x + rnd(-2, 2), y: y, z: z, vx: rnd(-.08, .08), vy: 0, vz: rnd(0.2, 0.55), life: 22 + rand.IntN(14), size: rnd(3.5, 6), grow: -0.09,
		rot: rnd(0, 6), vr: rnd(-.05, .05), c: rgb{1, 0.45, 0.12}, i: rand.IntN(4)})
	if rand.IntN(5) == 0 {
		v.puff(pSmoke, x, y, z+8, 0.1, 5, rgb{0.08, 0.07, 0.08}, 50)
	}
}
