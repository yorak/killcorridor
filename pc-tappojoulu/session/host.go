package session

import (
	"encoding/binary"

	"tappojoulu/link"
	"tappojoulu/sim"
)

// couch is a guest as the host sees it.
type couch struct {
	id     link.ID
	left   bool
	quiet  int // frames since it was heard of
	serial uint32
	n      int
	lost   uint8
	pause  bool
	ready  bool // held; it has to be seen up first
	armed  bool

	queue []([N]Wire) // inputs not used yet
	next  uint32      // the number of the next one to arrive
	cur   [N]Wire
	low   int // shortest the queue has been lately
	age   int
	acks  []uint32 // by tick: inputs used so far

	have   int // ticks it has
	cursor int // ... and that have been sent, while it is catching up
	stuck  int
}

// Host runs the true world.
type Host struct {
	W     *sim.World // nil in the lobby
	Seats []Seat     // Seats[i] plays W.Players[i]
	Fresh bool       // a game has just begun

	net    Net
	guests []*couch // guests[i] is couch i+1
	game   uint32
	seed   uint64
	serial uint32
	sent   uint32
	last   frame
	log    []byte
	off    []int // off[t] is where tick t starts
	hashes []uint32
	pause  uint8 // couch + 1
	loc    Local
	armed  bool
}

func NewHost(n Net) *Host { return &Host{net: n} }

// Start begins a game with everybody in the lobby.
func (h *Host) Start(seed uint64) {
	h.game++
	h.seed = seed
	h.W, h.Fresh = sim.New(seed), true
	h.last, h.log, h.off, h.hashes = frame{}, nil, []int{0}, nil
	for _, c := range h.guests {
		c.queue, c.next, c.cur, c.acks, c.have, c.cursor, c.stuck, c.low = nil, 0, [N]Wire{}, nil, 0, 0, 0, 0
		c.pause = false
	}
	h.advance(uint8(len(h.Seats)))
}

// Lobby ends the game.
func (h *Host) Lobby() {
	h.W = nil
	h.pause, h.armed = 0, false
	for i := 0; i < len(h.guests); i++ {
		if h.guests[i].ready, h.guests[i].armed = false, false; h.guests[i].left {
			h.guests = append(h.guests[:i], h.guests[i+1:]...)
			i--
		}
	}
}

// Guests counts the other couches.
func (h *Host) Guests() (n int) {
	for _, c := range h.guests {
		n += int(b2u(!c.left))
	}
	return
}

// Worst is the slowest connection of all.
func (h *Host) Worst() (relayed bool, ms int) {
	for _, c := range h.guests {
		if _, r, rtt := h.net.Route(c.id); !c.left && int(rtt.Milliseconds()) >= ms {
			relayed, ms = r, int(rtt.Milliseconds())
		}
	}
	return
}

// Paused is the couch that has stopped the game, or -1.
func (h *Host) Paused() int { return int(h.pause) - 1 }

// In is what the players did in the last tick.
func (h *Host) In() (in []sim.Input) {
	for i := range h.Seats {
		in = append(in, h.last.In[i].Input())
	}
	return
}

func b2u(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

// Step is called 60 times a second. It returns whether a tick has passed, and in the lobby whether
// somebody wants to start.
func (h *Host) Step(loc Local) (ticked, start bool) {
	h.loc, h.Fresh = loc, false
	h.receive()
	for i := 0; i < len(h.guests); i++ {
		c := h.guests[i]
		if c.quiet++; c.quiet > giveUp && !c.left {
			h.leave(c)
		}
		if c.left && h.W == nil {
			h.guests = append(h.guests[:i], h.guests[i+1:]...)
			i--
		}
	}
	if h.W == nil {
		h.Seats = h.Seats[:0]
		h.seatNew(0, len(loc.In))
		start = h.armed && loc.Ready
		h.armed = h.armed || !loc.Ready
		for i, c := range h.guests {
			h.seatNew(i+1, c.n)
			start = start || c.armed && c.ready
			c.armed = c.armed || !c.ready
		}
		start = start && len(h.Seats) > 0
	} else {
		h.pause = b2u(loc.Pause)
		for i, c := range h.guests {
			if c.pause && !c.left && h.pause == 0 {
				h.pause = uint8(i + 2)
			}
		}
		if h.pause == 0 {
			had := len(h.Seats)
			h.seatNew(0, len(loc.In))
			for i, c := range h.guests {
				if !c.left {
					h.seatNew(i+1, c.n)
				}
			}
			h.advance(uint8(len(h.Seats) - had))
			ticked = true
		}
	}
	h.serial++
	for i, c := range h.guests {
		if !c.left {
			h.send(i, c)
		}
	}
	return
}

// seatNew finds a Santa for every player of a couch: one whose couch has left, or a new one.
func (h *Host) seatNew(no, n int) {
next:
	for k := range min(n, N) {
		s := Seat{uint8(no), uint8(k)}
		for _, o := range h.Seats {
			if o == s {
				continue next
			}
		}
		for i, o := range h.Seats {
			if o.Couch > 0 && h.guests[o.Couch-1].left {
				h.Seats[i] = s
				continue next
			}
		}
		if len(h.Seats) < N {
			h.Seats = append(h.Seats, s)
		}
	}
}

func (h *Host) advance(add uint8) {
	was := h.last
	f := &h.last
	f.Add, f.Gone, f.In = add, 0, [N]Wire{}
	for _, c := range h.guests {
		c.use()
		for len(c.acks) < len(h.off)-1 { // it was not here then
			c.acks = append(c.acks, 0)
		}
		c.acks = append(c.acks, c.next-uint32(len(c.queue)))
	}
	for i, s := range h.Seats {
		k := int(s.Local)
		if s.Couch == 0 {
			if k < len(h.loc.In) {
				f.In[i] = Pack(h.loc.In[k])
			}
			f.Gone |= (h.loc.Lost >> k & 1) << i
			continue
		}
		c := h.guests[s.Couch-1]
		if c.left || c.lost>>k&1 == 1 {
			f.Gone |= 1 << i
		} else if c.quiet < 2*fps {
			f.In[i] = c.cur[k]
		}
	}
	h.log = f.append(h.log, &was)
	h.off = append(h.off, len(h.log))
	f.apply(h.W)
	if h.W.Tick%hashGap == 0 {
		h.hashes = append(h.hashes, h.W.Hash())
	}
}

// use takes the inputs for the next tick. A late one is made up for by the one before; when more
// wait than the network's jitter needs, two become one.
func (c *couch) use() {
	c.low = min(c.low, len(c.queue))
	if c.age++; c.age >= 40 || len(c.queue) > 20 {
		if c.low > 1 {
			c.skip()
		}
		for len(c.queue) > 20 {
			c.skip()
		}
		c.low, c.age = len(c.queue), 0
	}
	if len(c.queue) > 0 {
		c.cur = c.queue[0]
		c.queue = c.queue[1:]
	}
}

func (c *couch) skip() {
	for i := range c.queue[1] {
		c.queue[1][i] = c.queue[1][i].after(c.queue[0][i])
	}
	c.queue = c.queue[1:]
}

func (h *Host) leave(c *couch) {
	c.left, c.pause, c.n = true, false, 0
	h.net.Forget(c.id)
}

func (h *Host) receive() {
	for _, p := range h.net.Recv() {
		var c *couch
		for _, o := range h.guests {
			if o.id == p.From {
				c = o
			}
		}
		if p.Bye {
			if c != nil && !c.left {
				h.leave(c)
			}
			continue
		}
		b := p.Data
		if len(b) < upHead {
			continue
		}
		u := func() (v uint32) { v = binary.LittleEndian.Uint32(b); b = b[4:]; return }
		ver, serial, game, have := u(), u(), u(), u()
		if c == nil {
			if len(h.guests) >= 200 || h.Guests() >= N {
				continue
			}
			c = &couch{id: p.From}
			h.guests = append(h.guests, c)
		} else if serial <= c.serial {
			continue
		}
		c.serial, c.quiet = serial, 0
		if ver != version() {
			continue // it will find out from our answer
		}
		if c.left {
			c.left, c.armed = false, false
		}
		flags := b[0]
		c.ready, c.n, c.lost = flags&1 == 1, min(int(b[1]), N), b[2]
		b = b[3:]
		first, count := u(), int(b[0])
		b = b[1:]
		if h.W == nil || game != h.game {
			c.pause = false
			continue
		}
		c.pause = flags&2 != 0
		if n := int(have); n < len(h.off) && n != c.have {
			c.have, c.stuck = n, 0
		}
		var f frame
		for i := range count {
			var ok bool
			if b, ok = f.next(b); !ok {
				break
			}
			if n := first + uint32(i); n >= c.next { // a gap: it gave up on those
				c.queue = append(c.queue, f.In)
				c.next = n + 1
			}
		}
	}
}

func (h *Host) send(i int, c *couch) {
	_, relayed, rtt := h.net.Route(c.id)
	room, packets := link.MaxDirect-downHead, 1
	if relayed {
		if (int(h.serial)+i)%relayGap != 0 {
			return
		}
		room = link.MaxRelayed - downHead
	}
	if h.W == nil {
		h.packet(i, c, 0, 0)
		return
	}
	head := len(h.off) - 1
	from := c.have
	if head-c.have > 4*fps { // catching up: do not wait for every answer
		if c.cursor < c.have {
			c.cursor = c.have
		}
		if c.stuck++; c.stuck > int(rtt.Seconds()*fps)+6 { // the packet it waits for is lost
			c.stuck = 0
			h.packet(i, c, c.have, h.fill(c.have, room))
		}
		from, packets = c.cursor, 4
		if relayed {
			packets = 1
		}
		if h.off[from]-h.off[c.have] > 128<<10 {
			packets = 0
		}
	}
	for k := range packets {
		to := h.fill(from, room)
		if to == from && k > 0 {
			break
		}
		h.packet(i, c, from, to)
		from = to
	}
	c.cursor = from
}

// fill tells up to which tick a packet from there on has room.
func (h *Host) fill(from, room int) int {
	to := from
	for to < len(h.off)-1 && h.off[to+1]-h.off[from] <= room && to-from < 60000 {
		to++
	}
	return to
}

func (h *Host) packet(i int, c *couch, from, to int) {
	u := binary.LittleEndian.AppendUint32
	h.sent++ // every packet has a serial of its own
	b := u(u(nil, version()), h.sent)
	game, ack, hash := uint32(0), uint32(0), uint32(0)
	if h.W != nil {
		game = h.game
		if to > 0 {
			ack = c.acks[to-1]
		}
		if k := to / hashGap; k > 0 {
			hash = h.hashes[k-1]
		}
	}
	b = binary.LittleEndian.AppendUint64(u(b, game), h.seed)
	b = append(b, uint8(i+1), uint8(len(h.Seats)))
	for k := range N {
		var s Seat
		if k < len(h.Seats) {
			s = h.Seats[k]
		}
		b = append(b, s.Couch, s.Local)
	}
	b = append(b, h.pause)
	b = u(u(b, ack), uint32(from))
	b = binary.LittleEndian.AppendUint16(b, uint16(to-from))
	b = u(b, hash)
	if h.W != nil {
		b = append(b, h.log[h.off[from]:h.off[to]]...)
	}
	h.net.Send(c.id, b)
}
