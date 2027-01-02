// Tappojoulu PC: co-op for 1-6 Santas on one screen, or on several over the network.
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

	"tappojoulu/link"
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

	on     *online // nil when nobody else plays along
	relays []string
	entry  *string // the room code being typed
	notice string  // why the room is closed
	quit   bool
	direct bool // draw to the screen itself, see Draw
	filmed bool
	panel  *ebiten.Image // the top of the screen, as of panelT
	panelT int
}

// shoot draws instead of Draw when development builds film a trailer.
var shoot func(g *game, screen *ebiten.Image) bool

// direct may change what bot i is about to do, for the same purpose.
var direct func(i int, in sim.Input) sim.Input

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
	g.lobby, g.paused, g.setup, g.held = true, false, false, nil
	g.w = sim.New(g.newSeed())
	g.v.reset(g.w)
	g.panelT = -1
	g.v.lobby, g.v.night = true, 1
	for range 7 { // somebody has been here already
		g.v.gore(rand.IntN(3), pw*rand.Float64(), ph*rand.Float64(), 0, 0, true)
	}
	g.snd.play(songTitle)
}

// toTitle ends the game, for guests also the visit.
func (g *game) toTitle() {
	if g.on != nil {
		if g.lobby || g.on.host == nil {
			g.leave("")
			return
		}
		g.on.host.Lobby()
	}
	g.toLobby()
}

func (g *game) startGame() {
	g.snd.sing(0)
	g.lobby, g.overT, g.record = false, 0, false
	seed := g.newSeed()
	g.w = sim.New(seed)
	g.v.reset(g.w)
	g.bots = nil
	bot := sim.Veteran
	bot.Style = sim.Style(seed % uint64(sim.NStyles))
	for range g.devs {
		g.w.AddPlayer()
		g.bots = append(g.bots, sim.NewBot(bot, uint64(len(g.bots))))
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
		if g.on == nil && g.lobby {
			return ebiten.Termination
		}
		g.toTitle()
		return nil
	}
	joining := g.pollDevices()
	if g.on != nil {
		g.updateOnline(joining)
		return nil
	}
	if g.entry != nil {
		g.updateEntry()
		g.v.step(g.w)
		return nil
	}
	if g.setup {
		if g.setup = g.updateMenu(); g.quit {
			return ebiten.Termination
		}
		g.v.step(g.w)
		return nil
	}
	if g.lobby && (inpututil.IsKeyJustPressed(ebiten.KeyF1) || padPause()) {
		g.setup, g.menu.row = true, 0
		return nil
	}
	if g.lobby && (inpututil.IsKeyJustPressed(ebiten.KeyF2) || anyPad(ebiten.StandardGamepadButtonRightLeft)) {
		g.openRoom()
		return nil
	}
	if g.lobby && (inpututil.IsKeyJustPressed(ebiten.KeyF3) || anyPad(ebiten.StandardGamepadButtonRightTop)) {
		g.askCode()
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
			if direct != nil {
				in[i] = direct(i, in[i])
			}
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
		if s, _ := prompt(g.w, p, d); s != "" && (in[i].Use || in[i].Fire) {
			t.busy++
		}
	}
	g.feel(g.w.Events)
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

// feel shakes the pads.
func (g *game) feel(events []sim.Event) {
	for _, e := range events {
		switch {
		case e.Kind == sim.EvHurt && e.N > 2:
			g.devs[e.Who].rumble(140, math.Min(1, 0.3+float64(e.N)/25), 0.5)
		case e.Kind == sim.EvHerd:
			for _, d := range g.devs {
				d.rumble(900, 0.35, 0.5)
			}
		case e.Kind == sim.EvBoom:
			for i, p := range g.w.Players {
				if d := math.Hypot(p.X-e.X, p.Y-e.Y); d < 70 && !p.Dead {
					g.devs[i].rumble(260, 1-d/80, 0.4)
				}
			}
		}
	}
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
	g.stepOut()
	for _, d := range joining {
		g.notice = ""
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
	full, ok := dst.(*ebiten.Image)
	same := ok && !g.filmed && geo == ebiten.GeoM{}
	if g.direct && same {
		g.draw(full)
		return
	}
	if g.direct && !g.filmed { // the size has just changed: src is empty
		g.draw(src)
	}
	g.direct = same
	dst.DrawImage(src, &ebiten.DrawImageOptions{GeoM: geo, Filter: ebiten.FilterLinear, Blend: ebiten.BlendCopy})
}

func main() {
	window := flag.Bool("window", false, "start in a window instead of full screen")
	mute := flag.Bool("mute", false, "no sound")
	demo, skip := demoFlags()
	seed := flag.Uint64("seed", 0, "world seed, 0 = random")
	quality := flag.Int("quality", 0, "picture detail 2-4, 0 = lower it by itself if the game does not keep up")
	host := flag.Bool("host", false, "open a room for other couches at once")
	join := flag.String("join", "", "join the room with this `code`, or code@address[:port] to go straight to an address")
	relays := flag.String("relays", strings.Join(link.Relays, ","), "MQTT `brokers` that connect the couches, the same on every couch")
	flag.Parse()

	g := &game{snd: newSynth(), sparePads: map[ebiten.GamepadID]*device{}, seed: *seed, set: factory}
	if *relays != "" {
		g.relays = strings.Split(*relays, ",")
	}
	load("best.json", &g.best)
	load("settings.json", &g.set)
	g.snd.volumes(g.set)
	g.v.init(*quality)
	g.toLobby()
	if *host {
		g.openRoom()
	} else if *join != "" {
		g.joinRoom(*join)
	}
	if g.on != nil {
		for range min(*demo, sim.MaxPlayers) {
			g.on.mine = append(g.on.mine, &device{keys: -1, bot: true})
		}
	} else if *demo > 0 {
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
		go g.snd.ahead()
		p.Play()
	}
	ebiten.SetWindowTitle("Tappojoulu")
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(!*window)
	ebiten.SetTPS(sim.TPS)
	ebiten.SetScreenClearedEveryFrame(false) // the battlefield and the panel cover all of it
	err := ebiten.RunGame(g)
	if g.on != nil {
		g.on.link.Close()
		time.Sleep(200 * time.Millisecond) // for the goodbyes to go out
	}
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
