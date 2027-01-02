//go:build demo

package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"tappojoulu/sim"
)

// Filming, for tools/trailer: every tick becomes one frame of video and 1/60 s of sound, however
// long it takes to draw.
//
//	go run -tags demo . -window -mute -demo 4 -seed 7 -skip 90 -quality 4 -rec shot1 -len 240 -cam "200,120,1.5;240,120,2"
var (
	recOut   = flag.String("rec", "", "film into `name`.mp4 and name.pcm (48 kHz, 16-bit stereo), then quit")
	recLen   = flag.Int("len", 240, "with -rec: `ticks` to film")
	recCam   = flag.String("cam", "240,120,1.125", "with -rec: where the camera looks, `x,y,zoom`, and after a semicolon where it ends")
	recTrack = flag.Bool("track", false, "with -rec: the camera goes after player 1")
	recHUD   = flag.Bool("hud", false, "with -rec: film the screen as the players see it")
	recGear  = flag.String("gear", "", "with -rec: hand out weapons by `number`: 10,18;13 gives the first two to player 1, m a mecha, s a seat in one")
	recDrive = flag.String("drive", "", "with -rec: what player 1 does, as `mx,my,ax,ay,buttons,ticks;...` with f fire, a melee, u use, d dash, k kneel, - nothing")
	recMusic = flag.Bool("music", false, "with -rec: with music")
)

type film struct {
	ff   *exec.Cmd
	in   io.WriteCloser
	pcm  *os.File
	n    int
	a, b [3]float64
	pix  []byte
}

var reel film

func init() { shoot, direct = reel.shoot, reel.direct }

// direct reads the script of -drive.
func (f *film) direct(i int, in sim.Input) sim.Input {
	if i != 0 || *recDrive == "" || f.ff == nil {
		return in
	}
	t := f.n
	for _, s := range strings.Split(*recDrive, ";") {
		v := strings.Split(s, ",")
		if len(v) != 6 {
			log.Fatal("-drive: ", s)
		}
		n := func(k int) float64 { return must(strconv.ParseFloat(v[k], 64)) }
		if t -= int(n(5)); t < 0 {
			on := func(b string) bool { return strings.Contains(v[4], b) }
			return sim.Input{MX: n(0), MY: n(1), AX: n(2), AY: n(3), Fire: on("f"), Alt: on("a"), Use: on("u"), Dash: on("d"), Kneel: on("k")}
		}
	}
	return sim.Input{}
}

func (f *film) start(g *game) {
	for i, s := range strings.Split(*recGear, ";") {
		for _, n := range strings.Split(s, ",") {
			if n == "m" {
				g.w.GiveMecha()
			} else if n == "s" {
				g.w.Seat(g.w.Players[i])
			}
			if k, err := strconv.Atoi(n); err == nil && k < sim.NWeapons && i < len(g.w.Players) {
				g.w.Give(g.w.Players[i], k)
			}
		}
	}
	ends := strings.Split(*recCam, ";")
	for i, to := range []*[3]float64{&f.a, &f.b} {
		if _, err := fmt.Sscanf(ends[min(i, len(ends)-1)], "%f,%f,%f", &to[0], &to[1], &to[2]); err != nil {
			log.Fatal("-cam: ", err)
		}
	}
	ebiten.SetTPS(ebiten.SyncWithFPS)
	ebiten.SetVsyncEnabled(false)
	if !*recMusic {
		g.snd.musicVol = 0
	}
	f.ff = exec.Command("ffmpeg", "-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "rgb0", "-s", fmt.Sprintf("%dx%d", screenW, screenH), "-r", "60", "-i", "-",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "14", "-pix_fmt", "yuv420p", *recOut+".mp4")
	f.ff.Stderr = os.Stderr
	f.in = must(f.ff.StdinPipe())
	if err := f.ff.Start(); err != nil {
		log.Fatal(err)
	}
	f.pcm = must(os.Create(*recOut + ".pcm"))
	f.pix = make([]byte, 4*screenW*screenH)
}

func (f *film) shoot(g *game, screen *ebiten.Image) bool {
	if *recOut == "" {
		return false
	}
	if f.ff == nil {
		f.start(g)
	}
	if p := g.w.Players[0]; *recTrack {
		if f.n == 0 {
			f.a[0], f.a[1] = p.X, p.Y
		}
		f.a[0] += (p.X - f.a[0]) * 0.03
		f.a[1] += (p.Y - f.a[1]) * 0.03
		f.b[0], f.b[1] = f.a[0], f.a[1]
	}
	if *recHUD {
		shoot = nil
		g.Draw(screen)
		shoot = f.shoot
	} else {
		v := &g.v
		v.drawWorld(g.w, g.frame)
		t := float64(f.n) / float64(max(1, *recLen-1))
		t = t * t * (3 - 2*t)
		mix := func(i int) float64 { return f.a[i] + (f.b[i]-f.a[i])*t }
		z := mix(2) * 4
		hx, hy := screenW/2/z, screenH/2/z
		x := math.Max(hx, math.Min(pw-hx, mix(0))) + (rnd(-.5, .5))*v.shake*0.5
		y := math.Max(hy, math.Min(ph-hy, mix(1))) + (rnd(-.5, .5))*v.shake*0.5
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(z/v.b.S, z/v.b.S)
		op.GeoM.Translate(screenW/2-x*z, screenH/2-y*z)
		screen.DrawImage(v.b.final, op)
	}
	screen.ReadPixels(f.pix)
	must(f.in.Write(f.pix))
	s := make([]byte, sampleRate/sim.TPS*4)
	must(g.snd.Read(s))
	must(f.pcm.Write(s))
	if f.n++; f.n >= *recLen {
		f.in.Close()
		if err := f.ff.Wait(); err != nil {
			log.Fatal(err)
		}
		f.pcm.Close()
		os.Exit(0)
	}
	return true
}
