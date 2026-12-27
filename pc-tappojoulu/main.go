// Tappojoulu PC: one-screen co-op for 1-6 Santas.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"tappojoulu/sim"
)

// The picture is always composed at this size and scaled to the window. One game pixel is 4 of these.
const (
	hudH    = 120
	screenW = 1920
	screenH = 1080
)

type best struct{ Nights, Kills int }

type game struct {
	w         *sim.World
	devs      []*device // devs[i] drives w.Players[i]
	bots      []*sim.Bot
	spareKeys [3]*device
	sparePads map[ebiten.GamepadID]*device

	lobby  bool
	paused bool
	overT  int
	frame  int
	held   []bool // lobby: ready was down
	best   best
	set    settings
	menu   menu
	setup  bool // the settings panel is open on the title screen
	tips   [sim.MaxPlayers]tips
	labels []label // written this frame
	record bool
	snd    *synth
	v      view
	seed   uint64
	demo   int

	skipping bool // fast-forwarding with -skip
}

// shoot draws instead of Draw when development builds film a trailer.
var shoot func(g *game, screen *ebiten.Image) bool

func (g *game) saveBest() {
	b := best{g.w.Survived, g.w.Kills}
	g.record = b.Nights > g.best.Nights || b.Nights == g.best.Nights && b.Kills > g.best.Kills
	if !g.record || g.demo > 0 {
		return
	}
	g.best = b
	save("best.json", b)
}

func (g *game) newSeed() uint64 {
	if g.seed != 0 {
		return g.seed
	}
	return rand.Uint64()
}

func (g *game) toLobby() {
	g.lobby, g.paused, g.setup = true, false, false
	g.w = sim.New(g.newSeed())
	g.v.reset(g.w)
	g.v.lobby, g.v.night = true, 1
	for range 7 { // somebody has been here already
		g.v.gore(rand.IntN(3), pw*rand.Float64(), ph*rand.Float64(), 0, 0, true)
	}
	g.snd.play(songTitle)
}

func (g *game) startGame() {
	g.snd.sing(0)
	g.lobby, g.overT, g.record = false, 0, false
	g.w = sim.New(g.newSeed())
	g.v.reset(g.w)
	g.bots = nil
	for range g.devs {
		g.w.AddPlayer()
		g.bots = append(g.bots, sim.NewBot(sim.Veteran, uint64(len(g.bots))))
	}
	g.snd.play(songDay)
}

func (g *game) join(d *device) {
	for i, o := range g.devs { // a replugged pad takes its Santa back
		if o.lost {
			g.devs[i] = d
			if !g.lobby {
				g.w.Players[i].Gone = false
			}
			return
		}
	}
	if len(g.devs) >= sim.MaxPlayers {
		return
	}
	g.devs = append(g.devs, d)
	if !g.lobby {
		g.snd.effect("pick", 0)
		g.w.AddPlayer()
		g.bots = append(g.bots, sim.NewBot(sim.Veteran, uint64(len(g.bots))))
	}
}

func (g *game) Update() error {
	g.frame++
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF10) {
		if g.lobby {
			return ebiten.Termination
		}
		g.toLobby()
		return nil
	}
	joining := g.pollDevices()
	if g.setup {
		g.setup = g.updateMenu()
		g.v.step(g.w)
		return nil
	}
	if g.lobby && (inpututil.IsKeyJustPressed(ebiten.KeyF1) || padPause()) {
		g.setup, g.menu.row = true, 0
		return nil
	}
	if g.lobby {
		return g.updateLobby(joining)
	}
	if !g.paused && g.w.Phase != sim.Over || g.lostPad() {
		for _, d := range joining {
			g.join(d)
		}
	}
	if g.paused {
		g.paused = g.updateMenu() && !inpututil.IsKeyJustPressed(ebiten.KeyP)
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyP) || padPause() {
		g.paused, g.menu.row = true, 0
		return nil
	}
	in := make([]sim.Input, len(g.devs))
	if g.v.stop > 0 && !g.skipping { // a moment to admire the big ones
		g.v.stop--
		return nil
	}
	mouse := false
	for i, d := range g.devs {
		if d.lost {
			g.w.Players[i].Gone = true
		}
		if d.bot {
			in[i] = g.bots[i].Think(g.w, g.w.Players[i])
		} else {
			in[i] = d.read()
		}
		mouse = mouse || d.mouse
	}
	if mouse {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
	} else {
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	}
	g.w.Update(in)
	g.v.consume(g, g.skipping)
	for i, d := range g.devs {
		p, t := g.w.Players[i], &g.tips[i]
		t.think(g.w, p, d)
		if do := g.w.Offer(p); do != sim.DoNothing && in[i].Use {
			t.busy++
		}
	}
	for _, e := range g.w.Events {
		switch {
		case e.Kind == sim.EvHurt && e.N > 2:
			g.devs[e.Who].rumble(140, math.Min(1, 0.3+float64(e.N)/25), 0.5)
		case e.Kind == sim.EvBoom:
			for i, p := range g.w.Players {
				if d := math.Hypot(p.X-e.X, p.Y-e.Y); d < 70 && !p.Dead {
					g.devs[i].rumble(260, 1-d/80, 0.4)
				}
			}
		}
	}
	if g.w.Phase == sim.Over {
		if g.overT++; g.overT == 1 {
			g.saveBest()
		}
		for i := range in {
			if g.overT > 150 && (in[i].Fire || in[i].Ready) || g.demo > 0 && g.overT > 600 {
				g.toLobby()
				g.held = nil
				if g.demo > 0 {
					g.startGame()
				}
				return nil
			}
		}
	}
	return nil
}

func (g *game) lostPad() bool {
	for _, d := range g.devs {
		if d.lost {
			return true
		}
	}
	return false
}

func (g *game) updateLobby(joining []*device) error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	for _, d := range joining {
		g.join(d)
	}
	for len(g.held) < len(g.devs) {
		g.held = append(g.held, true)
	}
	for i := 0; i < len(g.devs); i++ {
		d := g.devs[i]
		if d.lost {
			g.devs = append(g.devs[:i], g.devs[i+1:]...)
			g.held = append(g.held[:i], g.held[i+1:]...)
			i--
			continue
		}
		r := d.read().Ready
		if r && !g.held[i] {
			g.startGame()
			return nil
		}
		g.held[i] = r
	}
	g.snd.sing(len(g.devs))
	g.v.step(g.w)
	return nil
}

func (g *game) Layout(int, int) (int, int) { return screenW, screenH }

func (g *game) DrawFinalScreen(dst ebiten.FinalScreen, src *ebiten.Image, geo ebiten.GeoM) {
	dst.DrawImage(src, &ebiten.DrawImageOptions{GeoM: geo, Filter: ebiten.FilterLinear})
}

func main() {
	window := flag.Bool("window", false, "start in a window instead of full screen")
	mute := flag.Bool("mute", false, "no sound")
	demo, skip := demoFlags()
	seed := flag.Uint64("seed", 0, "world seed, 0 = random")
	quality := flag.Int("quality", 0, "picture detail 2-4, 0 = lower it by itself if the game does not keep up")
	flag.Parse()

	g := &game{snd: newSynth(), sparePads: map[ebiten.GamepadID]*device{}, seed: *seed, set: factory}
	load("best.json", &g.best)
	load("settings.json", &g.set)
	g.snd.volumes(g.set)
	g.v.init(*quality)
	g.toLobby()
	if *demo > 0 {
		g.demo = min(*demo, sim.MaxPlayers)
		for range g.demo {
			g.devs = append(g.devs, &device{keys: -1, bot: true})
		}
		g.startGame()
		g.skipping = true
		for range *skip * sim.TPS {
			if err := g.Update(); err != nil {
				log.Fatal(err)
			}
		}
		g.skipping = false
	}
	if !*mute {
		p, err := audio.NewContext(sampleRate).NewPlayer(g.snd)
		if err != nil {
			log.Fatal(err)
		}
		p.SetBufferSize(50 * time.Millisecond)
		p.Play()
	}
	ebiten.SetWindowTitle("Tappojoulu")
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(!*window)
	ebiten.SetTPS(sim.TPS)
	err := ebiten.RunGame(g)
	if err != nil && !*mute && isAudioError(err) {
		// No sound card: play on silently rather than not at all.
		fmt.Fprintln(os.Stderr, "no sound:", err)
		if exe, e := os.Executable(); e == nil {
			c := exec.Command(exe, append([]string{"-mute"}, os.Args[1:]...)...)
			c.Stdout, c.Stderr = os.Stdout, os.Stderr
			err = c.Run()
		}
	}
	if err != nil {
		log.Fatal(err)
	}
}

func isAudioError(err error) bool {
	s := strings.ToLower(err.Error())
	for _, k := range []string{"audio", "oto", "alsa", "pulse", "wasapi", "winmm"} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}
