package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// settings are kept between games, next to the record.
type settings struct {
	Hints  bool
	Music  int // 0..10
	Effect int
	Room   string // the last one joined
}

var factory = settings{Hints: true, Music: 7, Effect: 8}

func configPath(name string) string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "tappojoulu", name)
}

// load reads a file of ours into v; a missing or broken one changes nothing.
func load[T any](name string, v *T) {
	if j, err := os.ReadFile(configPath(name)); err == nil {
		if n := *v; json.Unmarshal(j, &n) == nil {
			*v = n
		}
	}
}

func save(name string, v any) {
	p := configPath(name)
	if p == "" {
		return
	}
	if j, err := json.Marshal(v); err == nil && os.MkdirAll(filepath.Dir(p), 0o755) == nil {
		if err := os.WriteFile(p, j, 0o644); err != nil {
			log.Print(err)
		}
	}
}

// menu is the settings panel, on the title screen and in the pause.
type menu struct {
	row   int
	stick [2]int // so that one push is one step
}

const (
	rowHints = iota
	rowMusic
	rowEffect
	rowFull
	rowHost
	rowJoin
	rowLeave
	rowDone
	rowTitle
	rowQuit
)

// rows of the menu: rooms are opened and left on the title screen only. Everything can be done with a pad.
func (g *game) rows() []int {
	r := []int{rowHints, rowMusic, rowEffect, rowFull}
	if g.lobby && g.on == nil {
		r = append(r, rowHost, rowJoin)
	} else if g.lobby {
		r = append(r, rowLeave)
	}
	r = append(r, rowDone)
	if !g.lobby {
		r = append(r, rowTitle)
	} else if g.on == nil {
		r = append(r, rowQuit)
	}
	return r
}

// nav reads every pad there is, and the keyboards if keys is set.
func (m *menu) nav(keys bool) (dx, dy int, ok, back bool) {
	key := func(k ebiten.Key) bool { return keys && inpututil.IsKeyJustPressed(k) }
	step := func(a, b ebiten.Key) int {
		if key(a) {
			return -1
		} else if key(b) {
			return 1
		}
		return 0
	}
	dx = step(ebiten.KeyArrowLeft, ebiten.KeyArrowRight) + step(ebiten.KeyA, ebiten.KeyD)
	dy = step(ebiten.KeyArrowUp, ebiten.KeyArrowDown) + step(ebiten.KeyW, ebiten.KeyS)
	ok = key(ebiten.KeyEnter) || key(ebiten.KeySpace)
	back = key(ebiten.KeyEscape) || key(ebiten.KeyF1)
	tilt := [2]float64{}
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		bt := func(b ebiten.StandardGamepadButton) bool { return padHit(id, b) }
		if bt(ebiten.StandardGamepadButtonLeftLeft) {
			dx--
		}
		if bt(ebiten.StandardGamepadButtonLeftRight) {
			dx++
		}
		if bt(ebiten.StandardGamepadButtonLeftTop) {
			dy--
		}
		if bt(ebiten.StandardGamepadButtonLeftBottom) {
			dy++
		}
		ok = ok || bt(ebiten.StandardGamepadButtonRightBottom)
		back = back || bt(ebiten.StandardGamepadButtonRightRight) || bt(ebiten.StandardGamepadButtonCenterLeft)
		for i, v := range padStick(id) {
			if math.Abs(v) > math.Abs(tilt[i]) {
				tilt[i] = v
			}
		}
	}
	for i, d := range [2]*int{&dx, &dy} {
		s := 0
		if math.Abs(tilt[i]) > 0.6 {
			s = int(math.Copysign(1, tilt[i]))
		}
		if s != m.stick[i] {
			*d += s
		}
		m.stick[i] = s
	}
	return
}

func clamp(v, a, b int) int { return max(a, min(b, v)) }

// updateMenu tells whether the panel stays open.
func (g *game) updateMenu() bool {
	dx, dy, ok, back := g.menu.nav(true)
	rows := g.rows()
	n := len(rows)
	g.menu.row = ((g.menu.row+dy)%n + n) % n
	was := g.set
	switch rows[g.menu.row] {
	case rowHints:
		if dx != 0 || ok {
			g.set.Hints = !g.set.Hints
			if g.set.Hints {
				g.tips = [len(g.tips)]tips{} // from the beginning
			}
		}
	case rowMusic:
		g.set.Music = clamp(g.set.Music+dx, 0, 10)
	case rowEffect:
		g.set.Effect = clamp(g.set.Effect+dx, 0, 10)
	case rowFull:
		if dx != 0 || ok {
			ebiten.SetFullscreen(!ebiten.IsFullscreen())
		}
	case rowHost:
		if ok {
			g.openRoom()
			return false
		}
	case rowJoin:
		if ok {
			g.askCode()
			return false
		}
	case rowLeave:
		if ok {
			g.leave("")
			return false
		}
	case rowDone:
		back = back || ok
	case rowTitle:
		if ok {
			g.toTitle()
			return false
		}
	case rowQuit:
		g.quit = g.quit || ok
	}
	if g.set != was {
		g.snd.volumes(g.set)
		g.snd.effect("swap", 0)
		save("settings.json", g.set)
	}
	return !back
}

func (g *game) drawMenu(dst *ebiten.Image, y float64) {
	onOff := map[bool]string{true: "ON", false: "OFF"}
	bar := func(n int) string {
		if n == 0 {
			return "OFF"
		}
		return fmt.Sprintf("%d / 10", n)
	}
	gx := g.v.g
	rows := g.rows()
	fill(dst, screenW/2-420, y, 840, 110+56*float64(len(rows)), cPanel, 1)
	fill(dst, screenW/2-420, y, 840, 5, cGold, 1)
	gx.write(dst, "SETTINGS", screenW/2, y+16, 54, center, cGold, 1)
	for i, row := range rows {
		r := [...][2]string{{"HINTS", onOff[g.set.Hints]}, {"MUSIC", bar(g.set.Music)}, {"SOUND EFFECTS", bar(g.set.Effect)},
			{"FULL SCREEN", onOff[ebiten.IsFullscreen()]}, {"OPEN A ROOM FOR ANOTHER COUCH", ""}, {"JOIN ANOTHER COUCH", ""}, {"LEAVE THE ROOM", ""}, {"DONE", ""}, {"GIVE UP, BACK TO THE TITLE", ""}, {"QUIT THE GAME", ""}}[row]
		c, v := cWhite, r[1]
		ry := y + 88 + float64(i)*56
		if i == g.menu.row {
			c = cGold
			fill(dst, screenW/2-400, ry-2, 800, 52, cWhite, 0.08)
			if v != "" {
				v = "<  " + v + "  >"
			}
		}
		gx.write(dst, r[0], screenW/2-370, ry, 44, left, c, 1)
		gx.write(dst, v, screenW/2+370, ry, 44, right, c, 1)
	}
}
