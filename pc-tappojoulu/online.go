package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"tappojoulu/link"
	"tappojoulu/session"
	"tappojoulu/sim"
)

// online is a game shared with other couches. Either host or guest is set.
type online struct {
	code   string
	link   *link.Link
	host   *session.Host
	guest  *session.Guest
	mine   []*device // the players on this couch
	bots   []*sim.Bot
	far    [sim.MaxPlayers]device
	frames int
	behind bool
}

func (g *game) openRoom() {
	code := link.NewCode()
	l, err := link.Host(code, g.relays)
	if err != nil {
		g.notice = "NO ROOM: " + err.Error()
		return
	}
	fmt.Println("room code:", code) // for whoever started it with -host
	g.enterRoom(&online{code: code, link: l, host: session.NewHost(l)})
}

func (g *game) joinRoom(typed string) {
	code, addr, err := link.Split(typed)
	if err != nil {
		g.notice = err.Error()
		return
	}
	l, err := link.Join(code, addr, g.relays)
	if err != nil {
		g.notice = "NO ROOM: " + err.Error()
		return
	}
	g.set.Room = typed
	save("settings.json", g.set)
	g.enterRoom(&online{code: code, link: l, guest: session.NewGuest(l)})
}

func (g *game) enterRoom(o *online) {
	g.on, g.notice, g.setup, g.entry = o, "", false, nil
	o.mine, g.devs = g.devs, nil
}

// leave goes back to playing alone.
func (g *game) leave(why string) {
	g.on.link.Close()
	mine := g.on.mine
	g.on, g.devs, g.notice = nil, nil, why
	for _, d := range mine {
		if !d.lost {
			g.devs = append(g.devs, d)
		}
	}
	g.toLobby()
}

func (o *online) join(d *device) {
	for i, m := range o.mine { // a replugged pad takes its Santa back
		if m.lost {
			o.mine[i] = d
			return
		}
	}
	if len(o.mine) < sim.MaxPlayers {
		o.mine = append(o.mine, d)
	}
}

func (g *game) updateOnline(joining []*device) {
	o, key := g.on, inpututil.IsKeyJustPressed
	o.frames++
	switch {
	case g.setup:
		if g.setup = g.updateMenu(); g.on == nil {
			return
		}
	case g.paused:
		if g.paused = g.updateMenu() && !key(ebiten.KeyP); g.on == nil {
			return
		}
	case g.lobby && key(ebiten.KeyEscape):
		g.leave("")
		return
	case g.lobby && (key(ebiten.KeyF1) || padPause()):
		g.setup, g.menu.row = true, 0
	case !g.lobby && (key(ebiten.KeyEscape) || key(ebiten.KeyP) || padPause()):
		g.paused, g.menu.row = true, 0
	default:
		for _, d := range joining {
			o.join(d)
		}
	}

	if g.lobby {
		keep := o.mine[:0]
		for _, d := range o.mine {
			if !d.lost {
				keep = append(keep, d)
			}
		}
		o.mine = keep
	}
	loc := session.Local{Pause: g.paused}
	mouse := false
	for i, d := range o.mine {
		var in sim.Input
		if d.bot {
			in = o.bot(g, i)
		} else if !g.setup && !g.paused {
			in = d.read()
		}
		loc.In = append(loc.In, in)
		loc.Ready = loc.Ready || in.Ready
		if d.lost {
			loc.Lost |= 1 << i
		}
		mouse = mouse || d.mouse
	}
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	if mouse || g.lobby {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
	}

	var events []sim.Event
	var seats []session.Seat
	me, ticked := 0, false
	if h := o.host; h != nil {
		var start bool
		if ticked, start = h.Step(loc); start {
			h.Start(g.newSeed())
			g.enter(h.W)
			ticked = true
		}
		if h.W != nil {
			g.w = h.W
		}
		if ticked {
			events = h.W.Events
		}
		seats = h.Seats
	} else {
		c := o.guest
		c.Step(loc)
		if c.Err != "" {
			g.leave(c.Err)
			return
		}
		if c.W == nil && !g.lobby {
			g.toLobby()
		}
		if c.W != nil {
			if g.lobby || c.Fresh || o.behind && c.Behind <= 2*sim.TPS {
				g.enter(c.W)
			}
			g.w, events, ticked = c.W, c.Events, c.Paused() < 0
			o.behind = c.Behind > 2*sim.TPS
		}
		seats, me = c.Seats, c.Me
	}

	g.devs = g.devs[:0]
	for i := range sim.MaxPlayers {
		if i >= len(seats) {
			if g.lobby || i >= len(g.w.Players) {
				break
			}
			seats = append(seats[:i:i], session.Seat{Couch: 255})
		}
		if s := seats[i]; int(s.Couch) == me && int(s.Local) < len(o.mine) {
			g.devs = append(g.devs, o.mine[s.Local])
			continue
		}
		o.far[i] = device{keys: -1, far: int(seats[i].Couch) + 1}
		if !g.lobby && i < len(g.w.Players) {
			o.far[i].lost = g.w.Players[i].Gone
		}
		g.devs = append(g.devs, &o.far[i])
	}
	if g.lobby {
		if o.guest != nil && me == 0 { // not there yet
			g.devs = append(g.devs, o.mine...)
		}
		g.snd.sing(len(g.devs))
		g.v.step(g.w)
		return
	}
	if !ticked && len(events) == 0 {
		return
	}
	for i, p := range g.w.Players {
		if g.devs[i].far > 0 {
			continue
		}
		g.tips[i].think(g.w, p, g.devs[i])
		if s, _ := prompt(g.w, p, g.devs[i]); s != "" && (loc.In[seats[i].Local].Use || loc.In[seats[i].Local].Fire) {
			g.tips[i].busy++
		}
	}
	g.v.show(g, events, false)
	g.v.step(g.w)
	g.v.stop = 0 // there is no holding the others
	g.feel(events)

	if g.w.Phase != sim.Over {
		g.overT = 0
		return
	}
	if g.overT++; g.overT == 30 { // a guest may only have feared so at first
		g.saveBest()
	}
	if o.host != nil {
		again := false
		for _, in := range o.host.In() {
			again = again || in.Fire || in.Ready
		}
		if g.overT > 150 && again {
			o.host.Lobby()
			g.toLobby()
		}
	}
}

// enter begins to show a game.
func (g *game) enter(w *sim.World) {
	g.snd.sing(0)
	g.lobby, g.paused, g.setup, g.overT, g.record = false, false, false, 0, false
	g.w = w
	g.v.reset(w)
	if w.Phase == sim.Night {
		g.snd.play(nightSong(w.NightNo))
	} else {
		g.snd.play(songDay)
	}
}

// bot plays in development builds.
func (o *online) bot(g *game, i int) (in sim.Input) {
	for len(o.bots) <= i {
		o.bots = append(o.bots, sim.NewBot(sim.Veteran, uint64(len(o.bots))))
	}
	if g.lobby {
		in.Ready = o.host != nil && len(g.devs) > len(o.mine) && o.frames%600 > 590
		return
	}
	for k, d := range g.devs {
		if d == o.mine[i] && k < len(g.w.Players) {
			return o.bots[i].Think(g.w, g.w.Players[k])
		}
	}
	return
}

func route(relayed bool, ms int) string {
	if relayed {
		return fmt.Sprintf("RELAYED, %d MS", ms)
	}
	return fmt.Sprintf("DIRECT, %d MS", ms)
}

// status is a line about the room and the connection.
func (o *online) status() string {
	s := "ROOM " + o.code + "     "
	if o.host == nil {
		ok, relayed, ms := o.guest.Route()
		if !ok {
			return s + "NO CONNECTION"
		}
		return s + route(relayed, ms)
	}
	n := o.host.Guests()
	if n == 0 {
		return s + "WAITING FOR ANOTHER COUCH"
	}
	return s + fmt.Sprintf("%d COUCHES     ", n+1) + route(o.host.Worst())
}

// drawRoom writes about the room on the title screen.
func (g *game) drawRoom(dst *ebiten.Image, y float64) {
	gx, s, c := g.v.g, "", cGold
	switch o := g.on; {
	case g.entry != nil:
		t := *g.entry
		if g.frame/20%2 == 0 {
			t += "_"
		} else {
			t += " "
		}
		s = "ROOM CODE: " + t + "     ENTER / START: JOIN     ESC / " + padName(aRage) + ": CANCEL"
		if len(*g.entry) == 0 {
			s = "ROOM CODE: " + t + "     TYPE IT, OR TURN THE LETTERS WITH THE D-PAD"
		}
	case o == nil:
		s, c = g.notice, cRed
	case o.host != nil && o.host.Guests() == 0:
		s = "ROOM CODE: " + o.code + "     GIVE IT TO THE OTHER COUCH"
	case o.guest != nil && o.guest.Me == 0:
		s = "LOOKING FOR ROOM " + o.code
		if o.frames > 15*sim.TPS {
			s += "     IS THE CODE RIGHT, AND THE ROOM STILL OPEN?"
		}
	default:
		s = o.status()
	}
	gx.writeS(dst, s, screenW/2, y-4, 54, center, c, 1)
}

// drawLine tells during the game why nothing happens.
func (g *game) drawLine(dst *ebiten.Image) {
	s, by := "", -1
	if h := g.on.host; h != nil {
		by = h.Paused()
	} else {
		c := g.on.guest
		by = c.Paused()
		if c.Quiet > sim.TPS {
			s = "WAITING FOR THE OTHER COUCH"
		} else if c.Behind > 2*sim.TPS {
			s = "CATCHING UP"
		}
	}
	if s == "" && by >= 0 {
		s = fmt.Sprintf("PAUSED BY COUCH %d", by+1)
	}
	if s != "" {
		fill(dst, 460, screenH/2-50, 1000, 100, cPanel, 0.86)
		g.v.g.write(dst, s, screenW/2, screenH/2-38, 64, center, cGold, 1)
	}
}

func (g *game) askCode() {
	s := g.set.Room
	g.entry, g.notice, g.setup = &s, "", false
}

// updateEntry reads the room code. Pads turn the last letter and add or take one.
func (g *game) updateEntry() {
	const letters = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	s := []rune(*g.entry)
	for _, r := range ebiten.AppendInputChars(nil) {
		if r > ' ' && r < 127 && len(s) < 60 {
			if r >= 'a' && r <= 'z' {
				r += 'A' - 'a'
			}
			s = append(s, r)
		}
	}
	dx, dy, ok, back := g.menu.nav(false)
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		dx = -1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDelete) {
		s = nil
	}
	if dx < 0 && len(s) > 0 {
		s = s[:len(s)-1]
	} else if (dx > 0 || dy != 0 && len(s) == 0) && len(s) < link.CodeLen {
		s = append(s, 'A')
	} else if dy != 0 {
		at := 0
		for i, r := range letters {
			if r == s[len(s)-1] {
				at = i
			}
		}
		s[len(s)-1] = rune(letters[(at+dy+len(letters))%len(letters)])
	}
	*g.entry = string(s)
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		ok = ok || padHit(id, ebiten.StandardGamepadButtonCenterRight)
	}
	switch {
	case back || inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.entry = nil
	case ok || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		typed := *g.entry
		g.entry = nil
		g.joinRoom(typed)
	}
}
