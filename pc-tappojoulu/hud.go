package main

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"tappojoulu/sim"
)

var cPanel = rgb{0.035, 0.045, 0.075}

// icon draws a sprite straight onto the screen; (x, y) is its ground point in pixels.
func (g *gfx) icon(dst *ebiten.Image, n string, i int, x, y, k float64, l look) {
	if l.alpha == 0 {
		l.alpha = 1
	}
	if l.tint == (rgb{}) {
		l.tint = cWhite
	}
	l.scale = k
	var b batch
	b.sprite(g.frame(n, i), x/4, y/4, 4, l)
	b.draw(dst, g.sh["albedo"], g.albedo, g.mask, ebiten.BlendSourceOver, nil)
}

// Draw leaves the work to DrawFinalScreen if the screen has the size of the picture: that saves
// slow graphics cards a copy of the whole screen.
func (g *game) Draw(screen *ebiten.Image) {
	if g.filmed = shoot != nil && shoot(g, screen); g.filmed {
		return
	}
	if g.direct {
		fill(screen, 0, 0, 1, 1, rgb{}, 1) // Ebitengine shows no picture if nothing was drawn
		return
	}
	g.draw(screen)
}

func (g *game) draw(screen *ebiten.Image) {
	v, w := &g.v, g.w
	v.adapt()
	v.drawWorld(w, g.frame)
	k := 4 / v.b.S
	var m ebiten.GeoM
	z := 1.0
	if v.shake > 0.5 && !g.paused && !g.lobby {
		z = 1 + v.shake*0.0012
		m.Translate(-pw*v.b.S/2, -ph*v.b.S/2)
		m.Rotate((rand.Float64() - 0.5) * v.shake * 0.0012)
		m.Translate(pw*v.b.S/2+(rand.Float64()-0.5)*v.shake*2/k, ph*v.b.S/2+(rand.Float64()-0.5)*v.shake*2/k)
	}
	m.Scale(k*z, k*z)
	m.Translate(-(z-1)*pw*2, hudH-(z-1)*ph*2)
	if g.lobby {
		m.Reset()
		m.Scale(k*1.125, k*1.125)
		m.Translate(-120, 0)
	}
	v.g.stretch(screen, v.b.final, m, 1, ebiten.BlendCopy)
	if g.lobby {
		g.drawLobby(screen)
		return
	}
	gx := v.g
	for i := range w.Bundles {
		if b := w.Bundles[i]; b.N > 1 && b.Z == 0 {
			gx.writeS(screen, fmt.Sprint(b.N), b.X*4+18, hudH+b.Y*4-16, 34, center, cWhite, 1)
		}
	}
	g.labels = g.labels[:0]
	for _, p := range w.Players {
		x, y := p.X*4, hudH+p.Y*4
		g.drawAdvice(screen, p.Idx)
		if p.Dead {
			continue
		}
		if p.Carry > 0 && p.CarryN > 1 {
			gx.writeS(screen, fmt.Sprint(p.CarryN), x+24, y-72, 34, center, cWhite, 1)
		}
		if p.CarryFuse > 0 && g.frame/5%2 == 0 {
			gx.writeS(screen, g.devs[p.Idx].button(aFire)+": THROW IT!", x, y-150, 40, center, cRed, 1)
		}
		if p.Ready && w.Phase == sim.Day {
			gx.writeS(screen, "READY", x+44, y-60, 30, center, cGreen, 1)
		}
		if p.HP < 100 && w.Phase == sim.Night && !p.Riding {
			fill(screen, x-23, y+20, 46, 6, rgb{}, 0.6)
			c := cGreen
			if p.HP <= 35 {
				c = cRed
			}
			fill(screen, x-22, y+21, 44*math.Max(0, float64(p.HP))/100, 4, c, 0.95)
		}
	}
	for _, m := range w.Mechas { // how much it can take, and how far it goes
		if m.Z > 0 || m.Doom > 0 {
			continue
		}
		x, y := m.X*4, hudH+m.Y*4+34
		c := cIce
		if m.HP < sim.MechaHP/3 {
			c = cRed
		}
		fill(screen, x-42, y, 84, 17, rgb{}, 0.65)
		fill(screen, x-40, y+2, 80*float64(m.HP)/sim.MechaHP, 6, c, 0.95)
		fill(screen, x-40, y+10, 80*float64(m.Fuel)/sim.MechaFuel, 5, cGold, 0.95)
	}
	if w.TreeMax > 0 && w.Phase != sim.Over && (w.Phase == sim.Night || w.TreeHP < w.TreeMax) {
		k := float64(w.TreeHP) / float64(w.TreeMax)
		c := cGreen
		if k < 0.35 {
			c = cRed
		}
		if w.TreeHurt > 5 {
			c = cWhite
		}
		x, y := float64(sim.W*sim.Cell*2), hudH+float64(sim.H*sim.Cell*2)+48
		fill(screen, x-82, y, 164, 14, rgb{}, 0.7)
		fill(screen, x-80, y+2, 160*k, 10, c, 1)
	}
	for _, z := range w.Zombies {
		if z.Type == sim.Boss {
			fill(screen, 460, hudH+24, 1000, 22, rgb{}, 0.65)
			fill(screen, 463, hudH+27, 994*math.Max(0, float64(z.HP)/float64(z.MaxHP)), 16, rgb{0.8, 0.05, 0.08}, 1)
			gx.writeS(screen, "GRAND KRAMPUS", screenW/2, hudH+46, 40, center, cWhite, 1)
			break
		}
	}
	for _, p := range v.pops {
		a := f32(math.Min(1, float64(p.life)/25))
		k := 1 + 0.5*math.Max(0, float64(p.life-62)/8)
		half := float64(len([]rune(p.s))) * p.size * k * 0.22
		x := math.Max(half+8, math.Min(screenW-half-8, p.x*4))
		gx.writeS(screen, p.s, x, math.Max(hudH+4, hudH+p.y*4-p.size), math.Round(p.size*k), center, p.c, a)
	}
	// The panel is many small things that change little: a few times a second is enough.
	if g.panel == nil {
		g.panel = ebiten.NewImageWithOptions(image.Rect(0, 0, screenW, hudH+12), &ebiten.NewImageOptions{Unmanaged: true})
	}
	if t := g.frame / 4; t != g.panelT {
		g.panelT = t
		g.panel.Clear()
		g.drawHUD(g.panel)
	}
	screen.DrawImage(g.panel, nil)
	g.drawCalls(screen)
	if g.on != nil && !g.paused {
		g.drawLine(screen)
	}
	switch {
	case g.paused:
		fill(screen, 0, 0, screenW, screenH, cPanel, 0.86)
		gx.print(screen, gx.logo, "PAUSE", screenW/2, 20, 150, center, cRed, 1)
		gx.write(screen, "ESC / SELECT: RESUME     F10: QUIT GAME", screenW/2, 192, 40, center, cGold, 1)
		if g.on != nil {
			gx.write(screen, g.on.status(), screenW/2, 1032, 38, center, cIce, 1)
		}
		g.drawMenu(screen, 250)
		g.drawHelp(screen, 680)
	case w.Phase == sim.Over && g.overT > 60:
		g.drawOver(screen)
	case w.MsgT > 0:
		a := f32(math.Min(1, float64(w.MsgT)/20))
		half := float64(len([]rune(w.Msg)))*9.2 + 30
		fill(screen, screenW/2-half, screenH-78, half*2, 56, cPanel, 0.78*a)
		gx.write(screen, w.Msg, screenW/2, screenH-74, 44, center, cGold, a)
	}
}

// drawCalls shows the big announcements: nights, mornings and massacres.
func (g *game) drawCalls(dst *ebiten.Image) {
	v := &g.v
	if t := float64(v.bannerT); v.banner != "" && t < 150 && g.w.Phase != sim.Over {
		a := f32(math.Min(1, t/10) * math.Min(1, (150-t)/40))
		c := cRed
		if g.w.Phase == sim.Day {
			c = cGold
		}
		size := math.Round(300 + 160*math.Pow(1-math.Min(1, t/12), 2))
		v.g.print(dst, v.g.logo, v.banner, screenW/2+8, screenH/2-size*0.6+8, size, center, rgb{}, a*0.6)
		v.g.print(dst, v.g.logo, v.banner, screenW/2, screenH/2-size*0.6, size, center, c, a)
	}
	if v.combo >= 5 {
		word := "KILLING SPREE"
		switch {
		case v.combo >= 40:
			word = "PEACE ON EARTH CANCELLED"
		case v.combo >= 25:
			word = "RED CHRISTMAS"
		case v.combo >= 12:
			word = "SLEIGHTER"
		}
		size := math.Round(46 + 26*v.comboA)
		v.g.writeS(dst, fmt.Sprintf("%s ×%d", word, v.combo), screenW-40, hudH+16, size, right, cRed, f32(math.Min(1, float64(v.comboT)/20)))
	}
}

func (g *game) drawHUD(dst *ebiten.Image) {
	v, w, gx := &g.v, g.w, g.v.g
	fill(dst, 0, 0, screenW, hudH, cPanel, 1)
	const cw = 262
	for i, p := range w.Players {
		x := float64(i*cw) + 6
		c := suits[i]
		fill(dst, x, 6, cw-8, hudH-12, c.mul(0.17), 1)
		fill(dst, x, 6, 5, hudH-12, c, 1)
		if g.devs[i].lost {
			s := "PAD UNPLUGGED"
			if g.devs[i].far > 0 {
				s = "NOBODY THERE"
			}
			gx.write(dst, s, x+20, 36, 44, left, cRed, 1)
			continue
		}
		if p.Dead {
			gx.icon(dst, "ghost", 0, x+42, 106, 1.15, look{tint: c})
			gx.write(dst, "GHOST", x+88, 14, 42, left, c, 1)
			gx.write(dst, fmt.Sprintf("SQUAD %d", len(w.Squad(i))), x+88, 58, 38, left, cWhite, 1)
			continue
		}
		face := look{tint: robes[i], blood: f32(math.Max(p.Blood*0.58, p.Face))}
		m := w.Ride(p)
		if m == nil {
			gx.icon(dst, santaNames[i], 4*7+6, x+38, 102, 1.12, face)
		} else {
			for _, leg := range [2]int{3, 17} {
				gx.icon(dst, "mechaleg", 4*28+leg, x+38, 107, 0.66, look{})
			}
			gx.icon(dst, "mecha", 8, x+38, 107, 0.66, look{})
			gx.icon(dst, pilotNames[i], 8, x+38, 107, 0.66, face)
		}
		bar := func(y, h, k, lag float64, c rgb) {
			fill(dst, x+76, y, 170, h, rgb{}, 0.6)
			fill(dst, x+76, y, 170*math.Max(0, math.Min(1, lag)), h, cWhite, 0.8)
			fill(dst, x+76, y, 170*math.Max(0, math.Min(1, k)), h, c, 1)
		}
		hp := cGreen
		if p.HP <= 35 {
			hp = cRed
		}
		bar(14, 20, float64(p.HP)/100, v.hp[i]/100, hp)
		gx.icon(dst, "head0", 0, x+230, 92, 0.6, look{})
		gx.write(dst, fmt.Sprint(p.Kills), x+232, 90, 28, center, cWhite, 1)
		if m != nil { // what is left of it, and in it
			bar(38, 9, float64(m.HP)/sim.MechaHP, 0, cIce)
			fuel := cGold
			if m.Fuel < sim.MechaFuel/5 && g.frame/10%2 == 0 {
				fuel = cRed
			}
			bar(58, 9, float64(m.Fuel)/sim.MechaFuel, 0, fuel)
			gx.write(dst, fmt.Sprintf("FUEL %d%%", (100*m.Fuel+sim.MechaFuel-1)/sim.MechaFuel), x+78, 74, 28, left, fuel, 1)
			ready := look{tint: rgb{0.3, 0.3, 0.3}, all: 1}
			if m.Heat == 0 {
				ready = look{}
			}
			gx.icon(dst, "firework", 0, x+196, 94, 1.4, ready)
			continue
		}
		if !w.Armed() { // the one thing in hand
			if p.Carry > 0 {
				k := p.Carry - 1
				gx.icon(dst, goodsSprites[k], 0, x+106, 98, 1.15, look{})
				gx.write(dst, strings.TrimPrefix(goodsNames[k], "A "), x+138, 48, 34, left, cWhite, 1)
			} else {
				gx.write(dst, "EMPTY HANDS", x+78, 50, 32, left, cGrey, 1)
			}
			continue
		}
		gx.icon(dst, "bauble", 0, x+206, 98, 0.8, look{})
		gx.write(dst, fmt.Sprint(p.Grenades), x+206, 99, 20, center, cGold, 1)
		rage := cPurple
		k := float64(p.Fury) / 100
		if p.RageT > 0 {
			k = float64(p.RageT) / 300
		}
		if (p.RageT > 0 || p.Fury >= 100) && g.frame/8%2 == 0 {
			rage = cWhite
		}
		if it, m := p.In(sim.Guns), sim.Magazine[p.Gun()]; w.Rules.Reload > 0 && m > 0 { // what is left in the magazine
			c := cGold
			if w.Dry(p) && g.frame/6%2 == 0 {
				c = cRed
			}
			bar(38, 9, float64(it.M)/float64(m), 0, c)
			if w.Dry(p) {
				gx.write(dst, "RELOAD", x+161, 31, 22, center, c, 1)
			}
		} else if p.Gun() <= sim.WRifle {
			heat := cGold
			if p.Overheat {
				heat = cRed
			}
			bar(38, 9, p.Heat/100, 0, heat)
		} else {
			fill(dst, x+76, 38, 170, 9, rgb{}, 0.6)
		}
		bar(58, 9, k, 0, rage)
		for h := range p.Slots { // what is in each hand, and how many more there are to change to
			sx, it := x+96+float64(h*62), *p.In(h)
			gx.icon(dst, "pickup", it.K, sx, 96, 1, look{})
			if it.N >= 0 {
				gx.writeS(dst, fmt.Sprint(it.N), sx-6, 97, 20, center, cGold, 1)
			}
			if o := p.Next(h); o >= 0 { // and the other one
				gx.icon(dst, "pickup", p.Slots[h][o].K, sx+28, 76, 0.5, look{})
			}
		}
	}
	x := screenW - 30.0
	if w.Phase == sim.Day {
		name := [sim.NStages]string{"DIG", "WALLS", "SPIKES", "LIGHTS", "PRESENTS"}[w.Stage]
		if w.Stage != sim.StageDig && w.Stage.Goods() >= 0 {
			name = fmt.Sprint(w.Stock, " ", name)
		}
		gx.write(dst, fmt.Sprintf("%s  %d:%02d", name, max(0, w.T)/3600, max(0, w.T)/60%60), x, 4, 50, right, cGreen, 1)
		n := w.DayLeft()
		gx.write(dst, fmt.Sprintf("NIGHT IN %d:%02d", max(0, n)/3600, max(0, n)/60%60), x, 54, 36, right, cGold, 1)
		for k := range sim.NStages { // how far the day is
			c, a := cGrey, f32(0.5)
			if k < w.Stage {
				c, a = cGreen, 0.8
			} else if k == w.Stage {
				c, a = cGold, 1
			}
			fill(dst, x-250+float64(k)*51, 98, 46, 9, c, a)
		}
	} else {
		gx.write(dst, fmt.Sprintf("NIGHT %d", w.NightNo), x, 6, 58, right, cIce, 1)
		gx.write(dst, fmt.Sprintf("HORDE %d", w.ToSpawn+len(w.Zombies)), x, 64, 42, right, cPurple, 1)
	}
}

func (g *game) title(dst *ebiten.Image, y, size float64) {
	gx := g.v.g
	gx.print(dst, gx.logo, "TAPPOJOULU", screenW/2+8, y+10, size, center, rgb{0.1, 0, 0.01}, 0.9)
	gx.print(dst, gx.logo, "TAPPOJOULU", screenW/2, y-6, size, center, cSnow, 1)
	gx.print(dst, gx.logo, "TAPPOJOULU", screenW/2, y+4, size, center, rgb{0.78, 0.03, 0.06}, 1)
}

func (g *game) drawLobby(dst *ebiten.Image) {
	gx := g.v.g
	fill(dst, 0, 0, screenW, screenH, cPanel, 0.42)
	g.title(dst, 10, 240)
	gx.writeS(dst, "DIG AND BUILD BY DAY. BY NIGHT THE KRAMPUSES COME.", screenW/2, 262, 40, center, cWhite, 1)
	if g.on != nil || g.entry != nil || g.notice != "" {
		g.drawRoom(dst, 306)
	} else {
		gx.writeS(dst, "EVERYTHING HURTS EVERYBODY: BULLETS, FIRE, SPIKES, SAWS AND LIT TREES. DEAD SANTAS LEAD THE HORDE.", screenW/2, 306, 40, center, cWhite, 1)
	}
	for i := range sim.MaxPlayers {
		x, y := float64(48+i*308), 372.0
		if i >= len(g.devs) {
			fill(dst, x, y, 284, 220, cPanel, 0.72)
			if i > len(g.devs) || g.frame/30%2 == 0 {
				gx.write(dst, "START TO SING", x+142, y+70, 42, center, cGrey, 1)
				gx.write(dst, "PAD: R2 OR X / A", x+142, y+116, 26, center, cGrey, 1)
			}
			continue
		}
		c := suits[i]
		fill(dst, x, y, 284, 220, c.mul(0.2), 0.9)
		fill(dst, x, y, 284, 6, c, 1)
		text, k := g.snd.singing()
		up := math.Abs(math.Sin(k*math.Pi)) * 7
		gx.icon(dst, santaNames[i], (4+(g.frame/40+i)%3-1)*7+6, x+92, y+130-up, 1.7, look{tint: robes[i], blood: f32(0.12 * float64(i%4)), rot: 0.05 * math.Sin(float64(g.frame)/19+float64(i))})
		gx.writeS(dst, text, x+206, y+88-up, 50, center, cWhite, f32(1-0.5*k))
		for j := range 3 { // notes
			t := math.Mod(float64(g.frame)/90+float64(j)/3+float64(i)*0.17, 1)
			nx, ny := x+170+t*90+6*math.Sin(t*9+float64(i)), y+80-t*66
			a := f32(math.Sin(t * math.Pi))
			gx.icon(dst, "dot", 0, nx, ny, 0.9, look{tint: c, alpha: a})
			fill(dst, nx+4, ny-26, 3, 26, c, a)
			fill(dst, nx+4, ny-26, 11, 4, c, a)
		}
		gx.writeS(dst, sim.Names[i], x+142, y+134, 44, center, cWhite, 1)
		gx.write(dst, g.devs[i].name(), x+142, y+180, 30, center, cSnow, 0.75)
	}
	if len(g.devs) > 0 && g.frame/30%2 == 0 {
		gx.writeS(dst, "ENOUGH SINGING? THE READY BUTTON STARTS THE GAME", screenW/2, 602, 48, center, cGold, 1)
	}
	fill(dst, 48, 660, screenW-96, 354, cPanel, 0.8)
	g.drawHelp(dst, 672)
	s := "F1 / SELECT: SETTINGS     F2: OPEN A ROOM     F3: JOIN A ROOM     ESC: QUIT     F11: FULL SCREEN"
	pads := len(ebiten.AppendGamepadIDs(nil)) > 0
	if pads { // no need to get up and look for the keyboard
		s = "SELECT: SETTINGS, QUIT     " + padName(aUse) + ": OPEN A ROOM     " + padName(aKneel) + ": JOIN A ROOM     " + padName(aRage) + ": STEP OUT"
	}
	if g.on != nil && pads {
		s = "SELECT: SETTINGS, LEAVE THE ROOM"
	} else if g.on != nil {
		s = "F1 / SELECT: SETTINGS     ESC: LEAVE THE ROOM     F11: FULL SCREEN"
	} else if g.best != (best{}) {
		s = fmt.Sprintf("RECORD: %d NIGHTS, %d KILLS     ", g.best.Nights, g.best.Kills) + s
	}
	gx.writeS(dst, s, screenW/2, 1026, 38, center, cGreen, 1)
	if g.setup {
		g.drawMenu(dst, 340)
	}
}

// padName is what the button for a is called on the first pad.
func padName(a action) string {
	d := device{keys: -1}
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		d.pad = id
		break
	}
	return d.button(a)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (g *game) drawHelp(dst *ebiten.Image, y float64) {
	rows := [][6]string{
		{"", "PAD (PS / XBOX)", "WASD (+ MOUSE)", "ARROWS / NUMPAD", "IJKL"},
		{"MOVE / AIM", "STICKS", "WASD / MOUSE", "ARROWS", "IJKL"},
		{"GUN, BY DAY SHOVEL   (PISTOL*)", "R2   (R1)", "SPACE, LEFT   (1, WHEEL)", "R.CTRL, 0   (INS, 8)", "B   (O)"},
		{"MELEE   (TEETH*)", "L2   (L1)", "X, RIGHT   (2)", "HOME, 7   (N-/)", "Y   (8)"},
		{"TAKE, PLACE, SWAP.  BAUBLE", "SQUARE / X", "E", "R.SHIFT, 1", "H"},
		{"DASH    RAGE    KNEEL, MECHA", "CROSS / A   CIRCLE / B   TRIANGLE / Y", "SHIFT      F      C", "END, 4   PGDN, 5   PGUP, 6", "N      M      U"},
		{"RELOAD WHEN EMPTY", "WIGGLE THE AIM STICK", "R, OR SHAKE THE MOUSE", "\\, N-+", "COMMA"},
		{"HO HO HO      WIPE FACE", "L3      R3", "Z      V", "BACKSPACE, 3      9", "T      7"},
		{"READY      * HOLD: DROP THE OTHER", "START", "TAB", "DEL, N-ENTER", "6"},
		{"SAVE THE CHRISTMAS TREE. PALISADES MAKE A CORRIDOR, SPIKES GO INTO PITS, LIGHTS ON SPRUCES AND WALLS DRAW A CROWD - AND BOOM."},
	}
	cols := [6]float64{80, 500, 900, 1260, 1640}
	for i, r := range rows {
		for k, s := range r {
			c := cWhite
			if i == 0 {
				c = cGold
			} else if k == 0 {
				c = cIce
			}
			if i == len(rows)-1 {
				c = cPurple
			}
			g.v.g.write(dst, s, cols[k], y+float64(i)*34, 32, left, c, 1)
		}
	}
}

func (g *game) drawOver(dst *ebiten.Image) {
	w, gx := g.w, g.v.g
	h := float64(440 + 52*len(w.Players))
	y0 := math.Max(hudH+6, (screenH+hudH-h)/2)
	fill(dst, 260, y0, 1400, h, cPanel, 0.9)
	fill(dst, 260, y0, 1400, 6, cRed, 1)
	title := "THE SANTAS FELL"
	if w.TreeMax > 0 && w.TreeHP == 0 {
		title = "THE TREE FELL"
	}
	gx.print(dst, gx.logo, title, screenW/2, y0+18, 150, center, rgb{0.8, 0.03, 0.06}, 1)
	gx.write(dst, fmt.Sprintf("NIGHTS SURVIVED: %d     KILLS: %d", w.Survived, w.Kills), screenW/2, y0+196, 58, center, cWhite, 1)
	if g.record {
		gx.write(dst, "NEW RECORD!", screenW/2, y0+258, 48, center, cGold, 1)
	}
	cols := [5]float64{330, 760, 1010, 1270, 1580}
	for k, s := range [5]string{"SANTA", "KILLS", "DEATHS", "FRIENDS", "AS GHOST"} {
		al := right
		if k == 0 {
			al = left
		}
		gx.write(dst, s, cols[k], y0+316, 38, al, cIce, 1)
	}
	for i, p := range w.Players {
		y := y0 + 362 + float64(i)*52
		gx.write(dst, sim.Names[i], cols[0], y, 46, left, suits[i], 1)
		for k, n := range [4]int{p.Kills, p.Deaths, p.FF, p.Claws} {
			gx.write(dst, fmt.Sprint(n), cols[k+1], y, 46, right, cWhite, 1)
		}
	}
	if g.overT > 150 {
		gx.write(dst, "FIRE: ANOTHER CAROL", screenW/2, y0+h-60, 46, center, cGold, 1)
	}
}
