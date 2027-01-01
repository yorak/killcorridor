package session

import (
	"io/fs"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"tappojoulu/link"
	"tappojoulu/sim"
)

// air is a bad network. Time is counted in frames.
type air struct {
	now         int
	delay, jit  int
	loss        float64
	relay, down bool
	r           *rand.Rand
	box         map[link.ID][]mail
	sent        map[link.ID]int
}

type mail struct {
	at int
	p  link.Packet
}

type end struct {
	a  *air
	me link.ID
}

func (e end) Send(to link.ID, b []byte) {
	e.a.sent[e.me] += len(b)
	if e.a.down || e.a.r.Float64() < e.a.loss {
		return
	}
	at := e.a.now + e.a.delay + e.a.r.IntN(e.a.jit+1)
	if e.a.relay && len(e.a.box[to]) > 0 { // in order
		at = max(at, e.a.box[to][len(e.a.box[to])-1].at)
	}
	e.a.box[to] = append(e.a.box[to], mail{at, link.Packet{From: e.me, Data: slices.Clone(b)}})
}

func (e end) Recv() (ps []link.Packet) {
	var rest []mail
	for _, m := range e.a.box[e.me] {
		if m.at <= e.a.now {
			ps = append(ps, m.p)
		} else {
			rest = append(rest, m)
		}
	}
	e.a.box[e.me] = rest
	return
}

func (e end) Forget(link.ID) {}
func (e end) Route(link.ID) (bool, bool, time.Duration) {
	return true, e.a.relay, time.Duration(2*e.a.delay) * time.Second / 60
}

func newAir(delay, jit int, loss float64, relay bool) *air {
	return &air{delay: delay, jit: jit, loss: loss, relay: relay, r: rand.New(rand.NewPCG(1, 2)), box: map[link.ID][]mail{}, sent: map[link.ID]int{}}
}

// player drives the k-th Santa of a couch.
func think(b *sim.Bot, w *sim.World, seats []Seat, couch, k int) sim.Input {
	for i, s := range seats {
		if w != nil && s == (Seat{uint8(couch), uint8(k)}) && i < len(w.Players) {
			return b.Think(w, w.Players[i])
		}
	}
	return sim.Input{}
}

type couches struct {
	*air
	h     *Host
	gs    []*Guest
	bots  [][]*sim.Bot
	truth map[int]uint32
}

func (c *couches) guest(id byte, players int) *Guest {
	g := NewGuest(end{c.air, link.ID{id}})
	c.gs = append(c.gs, g)
	c.bot(players)
	return g
}

func (c *couches) bot(n int) {
	var b []*sim.Bot
	for i := range n {
		b = append(b, sim.NewBot(sim.Veteran, uint64(len(c.bots)*10+i)))
	}
	c.bots = append(c.bots, b)
}

func (c *couches) step(ready bool) (start bool) {
	c.now++
	loc := func(w *sim.World, seats []Seat, couch int, bots []*sim.Bot) Local {
		l := Local{Ready: ready}
		for k, b := range bots {
			l.In = append(l.In, think(b, w, seats, couch, k))
		}
		return l
	}
	_, start = c.h.Step(loc(c.h.W, c.h.Seats, 0, c.bots[0]))
	if c.h.W != nil {
		c.truth[c.h.W.Tick] = c.h.W.Hash()
	}
	for i, g := range c.gs {
		if g != nil {
			g.Step(loc(g.W, g.Seats, g.Me, c.bots[i+1]))
		}
	}
	return
}

func (c *couches) check(t *testing.T) {
	t.Helper()
	for i, g := range c.gs {
		if g == nil {
			continue
		}
		if g.Err != "" || g.Repairs > 0 {
			t.Fatalf("guest %d: %q, %d repairs", i, g.Err, g.Repairs)
		}
		if g.truth != nil && c.h.W != nil && g.game == c.h.game && g.truth.Tick > 0 && g.truth.Hash() != c.truth[g.truth.Tick] {
			t.Fatalf("guest %d has another truth at tick %d", i, g.truth.Tick)
		}
	}
}

func room(a *air, hosts int) *couches {
	c := &couches{air: a, h: NewHost(end{a, link.ID{}}), truth: map[int]uint32{}}
	c.bot(hosts)
	return c
}

func (c *couches) begin(t *testing.T, seed uint64) {
	for i := range 200 {
		if c.step(i > 100) {
			c.h.Start(seed)
			c.truth[1] = c.h.W.Hash()
			return
		}
	}
	t.Fatal("the game did not start")
}

func TestGames(t *testing.T) {
	for _, k := range []struct {
		name       string
		delay, jit int
		loss       float64
		relay      bool
	}{{"near", 1, 1, 0, false}, {"lossy", 2, 3, 0.1, false}, {"relay", 5, 3, 0, true}} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			c := room(newAir(k.delay, k.jit, k.loss, k.relay), 2)
			a, b := c.guest(1, 2), c.guest(2, 1)
			c.begin(t, 11)
			var off, jump, ahead float64
			var n, shows, trues int
			var was point
			me := -1
			for c.h.W.Phase != sim.Over && c.h.W.Tick < 60*60*3 {
				c.step(false)
				if c.h.W.Tick%200 == 0 {
					c.check(t)
				}
				trues += len(c.h.W.Events)
				shows += len(a.Events)
				if a.W == nil || len(a.W.Players) < 5 {
					continue
				}
				if me < 0 {
					me = slices.Index(a.Seats, Seat{uint8(a.Me), 0})
				}
				p := a.W.Players[me]
				if d := math.Hypot(p.X-was.x, p.Y-was.y); was != (point{}) && d < 40 {
					jump = max(jump, d)
				}
				was = point{p.X, p.Y}
				ahead += float64(a.W.Tick - a.truth.Tick)
				off += math.Hypot(a.drift[me].x, a.drift[me].y)
				n++
			}
			if n < 3000 || b.W == nil {
				t.Fatal("hardly played", n)
			}
			sec := float64(c.now) / 60
			t.Logf("%.0f s, night %d: guesses %.1f ticks ahead, own Santa off by %.3f px, largest step %.1f px, events shown %d of %d, host sends %.1f kB/s, guest %.1f kB/s, log %d kB",
				sec, c.h.W.NightNo, ahead/float64(n), off/float64(n), jump, shows, trues, float64(c.sent[link.ID{}])/sec/1000, float64(c.sent[link.ID{1}])/sec/1000, len(c.h.log)/1000)
			if off/float64(n) > 1 || math.Abs(float64(shows)/float64(trues)-1) > 0.15 {
				t.Error("the guesses are bad")
			}
			for range 100 { // over: back to the lobby and again
				c.step(false)
			}
			c.h.Lobby()
			c.begin(t, 12)
			for range 600 {
				c.step(false)
			}
			c.check(t)
			if a.W == nil || a.truth.Tick < 500 || len(a.W.Players) != 5 {
				t.Error("no second game")
			}
		})
	}
}

func TestLateLeaveReturn(t *testing.T) {
	c := room(newAir(3, 2, 0.05, false), 2)
	a := c.guest(1, 1)
	c.begin(t, 5)
	run := func(n int) {
		for range n {
			c.step(false)
		}
		c.check(t)
	}
	run(60 * 100)
	late := c.guest(2, 2)
	from := c.now
	for late.W == nil || len(late.W.Players) < 5 || late.Behind > 60 {
		if c.step(false); c.now-from > 60*20 {
			t.Fatal("cannot catch up", late.Behind)
		}
	}
	t.Logf("%d ticks caught up with in %d frames", c.h.W.Tick, c.now-from)
	run(300)

	c.down = true // everybody is cut off for 4 seconds; the host plays on
	tick := c.h.W.Tick
	for range 240 {
		c.step(false)
	}
	if c.h.W.Tick != tick+240 {
		t.Error("the host waited")
	}
	c.down = false
	run(300)
	if a.Behind > 60 || late.Behind > 60 {
		t.Error("not back:", a.Behind, late.Behind)
	}

	// One goes for good; its Santas wait for whoever comes next.
	c.gs[1] = nil
	for range giveUp + 10 {
		c.step(false)
	}
	if p := c.h.W.Players; !p[3].Gone || !p[4].Gone || p[2].Gone {
		t.Error("who is gone?")
	}
	c.guest(3, 2)
	run(900)
	if p := c.h.W.Players; len(p) != 5 || p[3].Gone || p[4].Gone {
		t.Error("nobody took over")
	}

	// A pause on any couch stops everybody.
	a.net.(end).a.loss = 0
	for range 30 {
		c.now++
		c.h.Step(Local{In: make([]sim.Input, 2)})
		a.Step(Local{In: make([]sim.Input, 1), Pause: true})
	}
	tick = c.h.W.Tick
	for range 30 {
		c.now++
		c.h.Step(Local{In: make([]sim.Input, 2)})
		a.Step(Local{In: make([]sim.Input, 1), Pause: true})
	}
	if c.h.W.Tick != tick || c.h.Paused() != a.Me || a.Paused() != a.Me {
		t.Error("no pause", c.h.Paused(), a.Paused())
	}
	run(300)
	if c.h.W.Tick < tick+200 {
		t.Error("still paused")
	}
}

func TestDifferentTruthIsRepaired(t *testing.T) {
	c := room(newAir(2, 0, 0, false), 1)
	g := c.guest(1, 1)
	c.begin(t, 3)
	for range 500 {
		c.step(false)
	}
	g.truth.Stock += 3
	g.truth.Players[0].X++
	for range 300 {
		c.step(false)
	}
	if g.Repairs != 1 || g.Err != "" || g.truth.Hash() != c.truth[g.truth.Tick] {
		t.Error(g.Repairs, g.Err)
	}
}

// other is the line of a couch with another version of the game: it says so in all it sends, and takes what it
// hears for just as foreign.
type other struct{ end }

func (o other) Send(to link.ID, b []byte) {
	b = slices.Clone(b)
	b[0] ^= 1
	o.end.Send(to, b)
}

func (o other) Recv() []link.Packet {
	ps := o.end.Recv()
	for _, p := range ps {
		if len(p.Data) > 0 {
			p.Data[0] ^= 1
		}
	}
	return ps
}

func TestAllCouchesNeedTheSameVersion(t *testing.T) {
	c := room(newAir(2, 1, 0, false), 1)
	same := c.guest(1, 1)
	stranger := func(id byte) { // is turned away and told why
		t.Helper()
		g := c.guest(id, 2)
		k := len(c.gs) - 1
		g.net = other{g.net.(end)}
		for range 60 {
			if c.step(false); g.Err != "" {
				break
			}
		}
		if g.Err != "THE OTHER COUCH HAS A DIFFERENT VERSION" || g.W != nil {
			t.Fatalf("couch %d: %q", id, g.Err)
		}
		c.gs[k] = nil // as the game does
		for _, s := range c.h.Seats {
			if int(s.Couch) == k+1 {
				t.Fatalf("couch %d got a seat", id)
			}
		}
	}
	stranger(2) // in the lobby
	c.begin(t, 9)
	for range 200 {
		c.step(false)
	}
	stranger(3) // in the middle of a game
	tick := c.h.W.Tick
	for range 200 {
		c.step(false)
	}
	c.check(t)
	if c.h.W.Tick != tick+200 || len(c.h.W.Players) != 2 || same.W == nil || len(same.W.Players) != 2 {
		t.Fatal("the others cannot play")
	}
}

// Every number in the rules makes another version, also those that the short game behind it does not need.
func TestVersionTellsRulesApart(t *testing.T) {
	if version() != fingerprint(sim.Default, sim.Source, source) {
		t.Fatal("the version is not always the same")
	}
	for i := range reflect.TypeFor[sim.Rules]().NumField() {
		t.Run(reflect.TypeFor[sim.Rules]().Field(i).Name, func(t *testing.T) {
			t.Parallel()
			r := sim.Default
			f := reflect.ValueOf(&r).Elem().Field(i)
			f.SetFloat(f.Float() + 0.5)
			if fingerprint(r, sim.Source, source) == version() {
				t.Error("no difference")
			}
		})
	}
}

// So does any change to the program, even one that only matters late in a long game.
func TestVersionTellsProgramsApart(t *testing.T) {
	of := func(name, text string) uint32 {
		return fingerprint(sim.Default, fstest.MapFS{"a.go": {Data: []byte("package sim\n")}, name: {Data: []byte(text)}})
	}
	was := of("b.go", "one\ntwo\n")
	if of("b.go", "one\nthree\n") == was {
		t.Error("a change goes unnoticed")
	}
	if of("b.go", "one\r\ntwo\r\n") != was {
		t.Error("line ends matter")
	}
	if of("b_test.go", "one") != of("b_test.go", "two") {
		t.Error("tests matter")
	}
	for _, f := range []struct {
		src  fs.FS
		name string
	}{{sim.Source, "day.go"}, {source, "host.go"}} {
		if b, err := fs.ReadFile(f.src, f.name); err != nil || len(b) == 0 {
			t.Error(f.name, "is not part of it")
		}
	}
}

func TestTapsSurviveSkipping(t *testing.T) {
	c := &couch{}
	fire := [N]Wire{Pack(sim.Input{Fire: true})}
	c.queue = [][N]Wire{fire, {}, {}}
	c.skip()
	if c.use(); !c.cur[0].Input().Fire {
		t.Error("lost a shot")
	}
	if c.use(); c.cur[0].Input().Fire {
		t.Error("stuck")
	}
}

func TestWire(t *testing.T) {
	in := sim.Input{MX: -1, MY: 1, AX: 0.5, AY: -0.25, Fire: true, Ready: true, Reload: true}
	if o := Pack(in).Input(); o != in {
		t.Errorf("%+v", o)
	}
	in = sim.Input{Pointer: true, PX: 479.5, PY: -3, Ho: true}
	if o := Pack(in).Input(); o != in {
		t.Errorf("%+v", o)
	}
}

// Whatever comes in from the network must not crash the game.
func FuzzPackets(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3})
	f.Fuzz(func(t *testing.T, b []byte) {
		a := newAir(0, 0, 0, false)
		c := room(a, 1)
		g := c.guest(1, 1)
		c.begin(t, 3)
		for range 5 {
			c.step(false)
		}
		v := version()
		m := append([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24), 255, 255, 0, 0, 1, 0, 0, 0}, b...)
		for _, to := range []link.ID{{}, {1}} {
			from := link.ID{1}
			if to == from {
				from = link.ID{}
			}
			a.box[to] = append(a.box[to], mail{0, link.Packet{From: from, Data: m}}, mail{0, link.Packet{From: from, Data: b}})
		}
		for range 5 {
			c.step(false)
		}
		_ = g
	})
}
