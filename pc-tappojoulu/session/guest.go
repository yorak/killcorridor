package session

import (
	"encoding/binary"
	"math"

	"tappojoulu/link"
	"tappojoulu/sim"
)

const maxAhead = 45 // ticks a guest guesses

type point struct{ x, y float64 }

type early struct {
	b         []byte
	n         int
	ack, hash uint32
}

type played struct {
	e   sim.Event
	age int
}

// Guest follows a host.
type Guest struct {
	W       *sim.World // what to draw, nil in the lobby
	Seats   []Seat
	Me      int         // the number of this couch, 0: not in yet
	Events  []sim.Event // to show in this frame
	Fresh   bool        // a game has just begun
	Behind  int         // ticks still to catch up with
	Err     string      // why it is over
	Quiet   int         // frames since the host was heard of
	Repairs int         // times the truth had to be replayed from the start

	net    Net
	truth  *sim.World
	last   frame
	game   uint32
	seed   uint64
	serial uint32 // of the host's packets
	out    uint32 // ... and ours
	head   int
	pause  uint8
	mine   []([N]Wire) // not confirmed
	first  uint32      // number of mine[0]
	hash   uint32
	ready  int
	early  map[int]early // packets that overtook others, by first tick

	shown  int // the last tick whose events have been shown
	played []played
	santa  [N]point // where they were guessed to be ...
	drift  [N]point // ... and what is left of the last error
	beast  map[int]*[2]point
}

func NewGuest(n Net) *Guest { return &Guest{net: n} }

// Paused is the couch that has stopped the game, or -1.
func (g *Guest) Paused() int { return int(g.pause) - 1 }

// Route describes the connection.
func (g *Guest) Route() (ok, relayed bool, ms int) {
	ok, relayed, rtt := g.net.Route(link.ID{})
	return ok, relayed, int(rtt.Milliseconds())
}

func (g *Guest) begin(game uint32, seed uint64) {
	*g = Guest{net: g.net, Me: g.Me, Seats: g.Seats, Repairs: g.Repairs, serial: g.serial, out: g.out, game: game, seed: seed}
	if game != 0 {
		g.truth = sim.New(seed)
		g.beast = map[int]*[2]point{}
		g.early = map[int]early{}
	}
}

// Step is called 60 times a second.
func (g *Guest) Step(loc Local) {
	g.Fresh, g.Events = false, nil
	g.Quiet++
	g.receive()
	if g.Err == "" && g.Quiet > giveUp && g.serial > 0 {
		g.Err = "LOST THE OTHER COUCH"
	}
	if g.Err != "" {
		return
	}
	if loc.Ready {
		g.ready = 10 // long enough to be in some packet
	}
	g.ready = max(0, g.ready-1)
	if g.truth != nil && g.truth.Tick > 0 {
		g.Behind = max(0, g.head-g.truth.Tick)
		if g.Behind > 2*fps {
			g.mine, g.first = g.mine[:0], g.first+uint32(len(g.mine))
			g.shown = g.head
			g.W = g.truth.Clone()
		} else {
			if g.pause == 0 && !loc.Pause && len(g.mine) < maxAhead {
				var f [N]Wire
				for i := range min(N, len(loc.In)) {
					f[i] = Pack(loc.In[i])
				}
				g.mine = append(g.mine, f)
			}
			g.guess()
		}
	}
	g.send(loc)
}

func (g *Guest) receive() {
	for _, p := range g.net.Recv() {
		if p.Bye {
			g.Err = "THE HOST WENT TO BED"
			return
		}
		b := p.Data
		if len(b) < downHead {
			continue
		}
		u := func() (v uint32) { v = binary.LittleEndian.Uint32(b); b = b[4:]; return }
		if u() != version() {
			g.Err = "THE OTHER COUCH HAS A DIFFERENT VERSION"
			return
		}
		serial, game := u(), u()
		seed := binary.LittleEndian.Uint64(b)
		b = b[8:]
		g.Quiet = 0
		fresh := serial > g.serial
		if fresh {
			g.serial = serial
			if game != g.game {
				g.begin(game, seed)
			}
			g.Me = int(b[0])
			g.Seats = g.Seats[:0]
			for k := range min(int(b[1]), N) {
				g.Seats = append(g.Seats, Seat{b[2+2*k], b[3+2*k]})
			}
			g.pause = b[2+2*N]
		}
		b = b[3+2*N:]
		ack, first := u(), int(u())
		n := int(binary.LittleEndian.Uint16(b))
		b = b[2:]
		hash := u()
		if g.truth == nil || game != g.game {
			continue
		}
		g.head = max(g.head, first+n)
		if first > g.truth.Tick {
			if len(g.early) < 1000 {
				g.early[first] = early{b, n, ack, hash}
			}
			continue
		}
		if first+n >= g.truth.Tick {
			g.replay(b, first, n, ack, hash)
		}
		for {
			t := g.truth.Tick
			e, ok := g.early[t]
			if !ok {
				break
			}
			delete(g.early, t)
			if g.replay(e.b, t, e.n, e.ack, e.hash); g.truth.Tick == t {
				break
			}
		}
	}
	for t := range g.early {
		if t < g.truth.Tick {
			delete(g.early, t)
		}
	}
}

// replay runs the truth on with n ticks of the log.
func (g *Guest) replay(b []byte, first, n int, ack, hash uint32) {
	ok := true
	for t := first; t < first+n; t++ {
		if t < g.truth.Tick { // had that
			var skip frame
			if b, ok = skip.next(b); !ok {
				return
			}
			continue
		}
		f := g.last
		if b, ok = f.next(b); !ok {
			return
		}
		g.last = f
		f.apply(g.truth)
		if g.truth.Tick == 1 {
			g.Fresh = true
		}
		if g.truth.Tick%hashGap == 0 {
			g.hash = g.truth.Hash()
		}
		if g.head-g.truth.Tick <= 2*fps {
			g.confirm(g.truth.Events)
		}
	}
	if d := int(int32(ack - g.first)); d > 0 {
		g.mine = g.mine[min(d, len(g.mine)):]
		g.first = ack
	}
	if (first+n)/hashGap > 0 && hash != g.hash {
		if g.Repairs++; g.Repairs > 3 {
			g.Err = "THE COUCHES DRIFTED APART"
			return
		}
		r := *g
		g.begin(g.game, g.seed) // everything again, that takes no time
		g.first, g.head, g.pause, g.W = r.first+uint32(len(r.mine)), r.head, r.pause, r.W
	}
}

// onlyTrue are the events that must not be shown on a mere guess.
func onlyTrue(e sim.Event) bool {
	switch e.Kind {
	case sim.EvOver, sim.EvNight, sim.EvDawn, sim.EvDie, sim.EvBoss, sim.EvStage, sim.EvPresent, sim.EvLift, sim.EvWeapon, sim.EvSleigh,
		sim.EvHurt, sim.EvTree: // blood that never flowed is worse than blood a moment late
		return true
	case sim.EvKill:
		return e.N%10 == sim.Boss
	}
	return false
}

// theirs are the shots of other couches: whether they still hold the trigger is anybody's guess.
func (g *Guest) theirs(e sim.Event) bool {
	return (e.Kind == sim.EvShot || e.Kind == sim.EvSpark) && e.Who >= 0 && e.Who < len(g.Seats) && int(g.Seats[e.Who].Couch) != g.Me
}

// anywhere are the events that a guess gets right even if it is far off: bullets spread, and the others have
// moved on in the meantime, but it is the same shot of the same Santa.
func anywhere(e sim.Event) bool {
	switch e.Kind {
	case sim.EvShot, sim.EvSpark:
		return e.Who >= 0
	}
	return false
}

// confirm shows what really happened, unless it has been shown already.
func (g *Guest) confirm(es []sim.Event) {
	keep := g.played[:0]
	for _, p := range g.played {
		if p.age++; p.age < 90 {
			keep = append(keep, p)
		}
	}
	g.played = keep
next:
	for _, e := range es {
		for i, p := range g.played {
			if p.e.Kind == e.Kind && p.e.Who == e.Who && (anywhere(e) || math.Hypot(p.e.X-e.X, p.e.Y-e.Y) < 24) {
				g.played = append(g.played[:i], g.played[i+1:]...)
				continue next
			}
		}
		g.Events = append(g.Events, e)
	}
}

// guess runs a copy of the truth on with our own latest input, and everybody else doing what they did.
func (g *Guest) guess() {
	w := g.truth.Clone()
	f := g.last
	f.Add = 0
	note := func() {
		for i, p := range w.Players {
			// The step before last is the one that was drawn in the last frame.
			if o := g.santa[i]; o != (point{}) {
				g.drift[i] = slip(g.drift[i], o, p.X, p.Y)
			}
		}
		for _, z := range w.Zombies {
			if b := g.beast[z.ID]; b != nil {
				b[1] = slip(b[1], b[0], z.X, z.Y)
			}
		}
	}
	old := g.shown - w.Tick // steps until the world that was drawn last
	if old <= 0 {
		note()
	}
	for k, in := range g.mine {
		for i, s := range g.Seats {
			if int(s.Couch) == g.Me {
				f.In[i] = in[s.Local]
			}
		}
		f.apply(w)
		if w.Tick > g.shown {
			g.shown = w.Tick
			for _, e := range w.Events {
				if !onlyTrue(e) && !g.theirs(e) {
					g.Events = append(g.Events, e)
					g.played = append(g.played, played{e: e})
				}
			}
		}
		if k+1 == old || k+1 == len(g.mine) && old > k+1 {
			note()
		}
	}
	g.shown = max(g.shown, g.truth.Tick)
	for i, p := range w.Players {
		g.santa[i] = point{p.X, p.Y}
		p.X += g.drift[i].x
		p.Y += g.drift[i].y
	}
	seen := make(map[int]*[2]point, len(w.Zombies))
	for _, z := range w.Zombies {
		b := g.beast[z.ID]
		if b == nil {
			b = &[2]point{}
		}
		b[0] = point{z.X, z.Y}
		z.X += b[1].x
		z.Y += b[1].y
		seen[z.ID] = b
	}
	g.beast = seen
	g.W = w
}

// slip adds the error of a guess to what is left of the ones before it.
func slip(d, was point, x, y float64) point {
	d = point{d.x*0.85 + was.x - x, d.y*0.85 + was.y - y}
	if math.Hypot(d.x, d.y) > 40 { // too far to glide
		return point{}
	}
	return d
}

func (g *Guest) send(loc Local) {
	g.out++
	room := link.MaxDirect - upHead
	if _, relayed, _ := g.net.Route(link.ID{}); relayed {
		if g.out%relayGap != 0 {
			return
		}
		room = link.MaxRelayed - upHead
	}
	have := 0
	if g.truth != nil {
		have = g.truth.Tick
	}
	u := binary.LittleEndian.AppendUint32
	b := u(u(u(u(nil, version()), g.out), g.game), uint32(have))
	b = append(b, b2u(g.ready > 0)|b2u(loc.Pause)<<1, uint8(len(loc.In)), loc.Lost)
	b = u(b, g.first)
	at := len(b)
	b = append(b, 0)
	var was frame
	for _, in := range g.mine {
		f := frame{In: in}
		n := len(b)
		b = f.append(b, &was)
		if len(b)-at > room {
			b = b[:n]
			break
		}
		was = f
		b[at]++
	}
	g.net.Send(link.ID{}, b)
}
