// Package link connects couches that know nothing but a room code. Every couch sends to every other
// address it can think of: the local network, the public address a STUN server saw (which makes a hole
// in both routers), and free message brokers. Whatever gets through is used, direct routes first,
// and the choice is made anew for each packet, so a route may come and go during the game.
//
// Packets are sealed with a key made of the code. They may be lost, doubled or out of order.
package link

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// Port is where a room can be reached by its address, if the router forwards it.
const Port = 24120

const (
	alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789" // nothing that looks like something else
	CodeLen  = 6

	MaxDirect  = 1150 // bytes in a packet that go through any network in one piece
	MaxRelayed = 4 << 10

	udpEvery   = 500 * time.Millisecond
	quietEvery = 5 * time.Second // the relays, while there is something better
	maxRoutes  = 40
	maxPeers   = 16
	nonceLen   = 12
	headLen    = 18
)

type ID [8]byte

type Packet struct {
	From ID
	Data []byte
	Bye  bool // this one has left
}

const (
	kProbe byte = iota
	kReply
	kData
	kBye
)

// where is an address or, if broker >= 0, a broker.
type where struct {
	addr   netip.AddrPort
	broker int
}

type route struct {
	where
	rtt     time.Duration
	replied time.Time // zero: never
	probed  time.Time
}

type peer struct {
	id     ID
	routes []*route
}

// Link is one end of a room.
type Link struct {
	host   bool
	me     ID
	aead   cipher.AEAD
	topic  string
	v4, v6 *net.UDPConn
	brok   []*broker
	in     chan Packet
	done   chan struct{}
	once   sync.Once
	born   time.Time

	mu     sync.Mutex
	peers  map[ID]*peer // a guest knows only the host, under the zero ID
	mine   []netip.AddrPort
	public netip.AddrPort
	stun   map[[12]byte]bool

	direct bool // tests: false forbids UDP
}

// NewCode makes up a room.
func NewCode() string {
	b := make([]byte, CodeLen)
	for i := range b {
		for {
			var r [1]byte
			rand.Read(r[:])
			if int(r[0]) < 256/len(alphabet)*len(alphabet) {
				b[i] = alphabet[int(r[0])%len(alphabet)]
				break
			}
		}
	}
	return string(b)
}

// Split takes what a person typed apart: CODE or CODE@ADDRESS[:PORT].
func Split(s string) (code, addr string, err error) {
	code, addr, _ = strings.Cut(strings.ToUpper(strings.TrimSpace(s)), "@")
	code, addr = strings.TrimSpace(code), strings.TrimSpace(addr)
	if len(code) != CodeLen || strings.Trim(code, alphabet) != "" {
		return "", "", errors.New("NOT A ROOM CODE")
	}
	return
}

// Host opens a room.
func Host(code string, relays []string) (*Link, error) { return open(code, "", relays, true, true) }

// Join looks for a room; addr may be empty.
func Join(code, addr string, relays []string) (*Link, error) {
	return open(code, addr, relays, false, true)
}

func open(code, addr string, relays []string, host, direct bool) (*Link, error) {
	// Slow on purpose: brokers are public, and somebody listening could try all codes.
	key, err := pbkdf2.Key(sha256.New, code, []byte("tappojoulu room 1"), 100_000, 32)
	if err != nil {
		return nil, err
	}
	blk, err := aes.NewCipher(key[:16])
	if err != nil {
		return nil, err
	}
	l := &Link{host: host, direct: direct, topic: "tappojoulu/" + hex.EncodeToString(key[16:]) + "/", in: make(chan Packet, 4096),
		done: make(chan struct{}), born: time.Now(), peers: map[ID]*peer{}, stun: map[[12]byte]bool{}}
	if l.aead, err = cipher.NewGCM(blk); err != nil {
		return nil, err
	}
	rand.Read(l.me[:])
	if direct {
		port := 0
		if host {
			port = Port
		}
		l.v4, l.v6 = listen("udp4", port), listen("udp6", port)
		for _, c := range []*net.UDPConn{l.v4, l.v6} {
			if c != nil {
				go l.read(c)
			}
		}
	}
	if !host {
		l.peers[ID{}] = &peer{}
	}
	for i, u := range relays {
		b := &broker{url: u, topic: l.topic + l.box(l.me, host), id: "tj" + hex.EncodeToString(l.me[:]) + fmt.Sprint(i), out: make(chan []byte, 256)}
		l.brok = append(l.brok, b)
		if !host {
			l.peers[ID{}].add(where{broker: i})
		}
		go b.run(l.done, func(m []byte) { l.receive(m, where{broker: i}) })
	}
	if addr != "" && direct {
		go l.dial(addr)
	}
	go l.keep()
	return l, nil
}

func listen(network string, port int) *net.UDPConn {
	c, err := net.ListenUDP(network, &net.UDPAddr{Port: port})
	if err != nil && port != 0 { // a second game on this computer
		c, err = net.ListenUDP(network, nil)
	}
	if err != nil {
		return nil
	}
	c.SetReadBuffer(1 << 20)
	return c
}

// box is the topic a couch listens to.
func (l *Link) box(id ID, host bool) string {
	if host {
		return "host"
	}
	return hex.EncodeToString(id[:])
}

// dial adds an address given by hand, now and again in case the name resolves later.
func (l *Link) dial(addr string) {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		addr = net.JoinHostPort(strings.Trim(addr, "[]"), fmt.Sprint(Port))
	}
	for {
		if a, err := net.ResolveUDPAddr("udp", addr); err == nil {
			l.mu.Lock()
			l.peers[ID{}].add(where{addr: unmap(a.AddrPort()), broker: -1})
			l.mu.Unlock()
			return
		}
		select {
		case <-l.done:
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func unmap(a netip.AddrPort) netip.AddrPort { return netip.AddrPortFrom(a.Addr().Unmap(), a.Port()) }

func (p *peer) add(w where) *route {
	for _, r := range p.routes {
		if r.where == w {
			return r
		}
	}
	if len(p.routes) >= maxRoutes {
		for i, r := range p.routes { // forget one that never worked
			if r.broker < 0 && r.replied.IsZero() {
				p.routes = append(p.routes[:i], p.routes[i+1:]...)
				break
			}
		}
		if len(p.routes) >= maxRoutes {
			return nil
		}
	}
	r := &route{where: w}
	p.routes = append(p.routes, r)
	return r
}

func (r *route) alive(now time.Time) bool {
	limit := 5 * udpEvery
	if r.broker >= 0 {
		limit = 2*quietEvery + time.Second
	}
	return !r.replied.IsZero() && now.Sub(r.replied) < limit
}

// best is the quickest direct route, or else the quickest relay, or else the last one that worked.
func (p *peer) best(now time.Time) *route {
	var b *route
	better := func(r *route) bool {
		if b == nil {
			return true
		}
		if x, y := r.alive(now), b.alive(now); x != y {
			return x
		} else if !x {
			return r.replied.After(b.replied)
		}
		if x, y := r.broker < 0, b.broker < 0; x != y {
			return x
		}
		return r.rtt < b.rtt
	}
	for _, r := range p.routes {
		if !r.replied.IsZero() && better(r) {
			b = r
		}
	}
	return b
}

func (l *Link) seal(to ID, kind byte, body []byte) []byte {
	b := make([]byte, nonceLen, nonceLen+headLen+len(body)+16)
	rand.Read(b)
	head := make([]byte, 0, headLen+len(body))
	head = append(head, l.me[:]...)
	head = append(head, to[:]...)
	head = append(head, b2b(l.host), kind)
	return l.aead.Seal(b, b[:nonceLen], append(head, body...), nil)
}

func b2b(b bool) byte {
	if b {
		return 1
	}
	return 0
}

// put sends a sealed packet one way. l.mu may be held.
func (l *Link) put(w where, to ID, m []byte) {
	if w.broker >= 0 {
		l.brok[w.broker].publish(l.topic+l.box(to, !l.host), m)
		return
	}
	c := l.v6
	if w.addr.Addr().Is4() {
		c = l.v4
	}
	if c != nil {
		c.WriteToUDPAddrPort(m, w.addr)
	}
}

func (l *Link) read(c *net.UDPConn) {
	b := make([]byte, 64<<10)
	for {
		n, from, err := c.ReadFromUDPAddrPort(b)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			select { // Windows reports here that an earlier packet did not arrive
			case <-l.done:
				return
			case <-time.After(time.Millisecond):
			}
			continue
		}
		if !l.stunReply(b[:n]) {
			l.receive(b[:n], where{addr: unmap(from), broker: -1})
		}
	}
}

func (l *Link) receive(m []byte, from where) {
	if len(m) < nonceLen+headLen+16 {
		return
	}
	m, err := l.aead.Open(nil, m[:nonceLen], m[nonceLen:], nil)
	if err != nil || len(m) < headLen {
		return
	}
	id, to := ID(m[:8]), ID(m[8:16])
	fromHost, kind, body := m[16] == 1, m[17], m[headLen:]
	if fromHost == l.host || to != l.me && !(l.host && to == ID{}) {
		return
	}
	l.mu.Lock()
	key := id
	if !l.host {
		key = ID{}
	}
	p := l.peers[key]
	if p == nil {
		if len(l.peers) >= maxPeers || kind != kProbe {
			l.mu.Unlock()
			return
		}
		p = &peer{id: id}
		l.peers[key] = p
	}
	p.id = id
	r := p.add(from)
	now := time.Now()
	switch kind {
	case kProbe:
		if len(body) < 9 {
			break
		}
		l.put(from, id, l.seal(id, kReply, body[:8]))
		if n := int(body[8]); l.direct && len(body) >= 9+18*n {
			for i := range n {
				c := body[9+18*i:]
				if a := netip.AddrFrom16([16]byte(c[:16])).Unmap(); a.IsValid() && !a.IsMulticast() && !a.IsUnspecified() {
					p.add(where{addr: netip.AddrPortFrom(a, binary.BigEndian.Uint16(c[16:])), broker: -1})
				}
			}
		}
	case kReply:
		if len(body) < 8 || r == nil {
			break
		}
		rtt := now.Sub(l.born) - time.Duration(binary.BigEndian.Uint64(body))
		if rtt < 0 || rtt > time.Minute {
			break
		}
		if r.replied.IsZero() {
			r.rtt = rtt
		}
		r.rtt += (rtt - r.rtt) / 4
		r.replied = now
	case kBye:
		if l.host {
			delete(l.peers, key)
		}
	}
	l.mu.Unlock()
	if kind == kData || kind == kBye {
		select {
		case l.in <- Packet{From: key, Data: body, Bye: kind == kBye}:
		default:
		}
	}
}

// keep probes all routes for as long as the link is open.
func (l *Link) keep() {
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for n := 0; ; n++ {
		if n%100 == 0 {
			a := l.addresses()
			l.mu.Lock()
			l.mine = a
			l.mu.Unlock()
		}
		l.mu.Lock()
		known := l.public.IsValid()
		l.mu.Unlock()
		if n%150 == 0 || !known && n%10 == 0 && n < 300 {
			go l.askStun()
		}
		l.probe(time.Now())
		select {
		case <-l.done:
			return
		case <-t.C:
		}
	}
}

func (l *Link) probe(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	cand := l.mine
	if l.public.IsValid() {
		cand = append(append([]netip.AddrPort{}, l.public), cand...)
	}
	cand = cand[:min(len(cand), 14)]
	for id, p := range l.peers {
		b := p.best(now)
		direct := b != nil && b.broker < 0 && b.alive(now)
		body := binary.BigEndian.AppendUint64(nil, uint64(now.Sub(l.born)))
		body = append(body, byte(len(cand)))
		for _, a := range cand {
			x := a.Addr().As16()
			body = binary.BigEndian.AppendUint16(append(body, x[:]...), a.Port())
		}
		if !l.host && !direct {
			if l.v4 != nil && now.UnixMilli()/100%5 == 0 { // anybody at home?
				m := l.seal(ID{}, kProbe, body)
				for _, a := range l.nearby() {
					l.v4.WriteToUDPAddrPort(m, netip.AddrPortFrom(a, Port))
				}
			}
		}
		for _, r := range p.routes {
			every := udpEvery
			if direct && (r.broker >= 0 || r.replied.IsZero()) {
				every = quietEvery
			}
			if now.Sub(r.probed) >= every {
				r.probed = now
				l.put(r.where, id, l.seal(p.id, kProbe, body))
			}
		}
	}
}

// interfaces lists the networks this computer is in.
func interfaces() (all []netip.Prefix) {
	as, _ := net.InterfaceAddrs()
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok {
			ip, ok := netip.AddrFromSlice(n.IP)
			ones, _ := n.Mask.Size()
			if ip = ip.Unmap(); ok && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
				all = append(all, netip.PrefixFrom(ip, ones))
			}
		}
	}
	return
}

// addresses is where others may try to reach us.
func (l *Link) addresses() (all []netip.AddrPort) {
	for _, n := range interfaces() {
		c := l.v6
		if n.Addr().Is4() {
			c = l.v4
		}
		if c != nil {
			all = append(all, netip.AddrPortFrom(n.Addr(), uint16(c.LocalAddr().(*net.UDPAddr).Port)))
		}
	}
	return
}

// nearby is where a host without a connection to the outside may be.
func (l *Link) nearby() []netip.Addr {
	all := []netip.Addr{netip.AddrFrom4([4]byte{255, 255, 255, 255}), netip.AddrFrom4([4]byte{127, 0, 0, 1})}
	for _, n := range interfaces() {
		if n.Addr().Is4() && n.Bits() < 31 {
			a := n.Addr().As4()
			v := binary.BigEndian.Uint32(a[:]) | uint32(1)<<(32-n.Bits()) - 1
			binary.BigEndian.PutUint32(a[:], v)
			all = append(all, netip.AddrFrom4(a))
		}
	}
	return all
}

// Send passes a packet on by the best route there is. A guest's only peer is the zero ID.
func (l *Link) Send(to ID, b []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if p := l.peers[to]; p != nil {
		if r := p.best(time.Now()); r != nil {
			l.put(r.where, p.id, l.seal(p.id, kData, b))
		}
	}
}

// Recv returns what has arrived since the last call.
func (l *Link) Recv() (ps []Packet) {
	for {
		select {
		case p := <-l.in:
			ps = append(ps, p)
		default:
			return
		}
	}
}

// Route describes the way to a peer: whether there is one, whether it is a detour, and the round trip.
func (l *Link) Route(to ID) (ok, relayed bool, rtt time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if p := l.peers[to]; p != nil {
		now := time.Now()
		if r := p.best(now); r != nil {
			return r.alive(now), r.broker >= 0, r.rtt
		}
	}
	return
}

// Forget drops a peer that has not been heard of.
func (l *Link) Forget(id ID) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.host {
		delete(l.peers, id)
	}
}

// Close says goodbye.
func (l *Link) Close() {
	l.once.Do(func() {
		l.mu.Lock()
		for id, p := range l.peers {
			if r := p.best(time.Now()); r != nil {
				for range 3 {
					l.put(r.where, id, l.seal(p.id, kBye, nil))
				}
			}
		}
		l.mu.Unlock()
		close(l.done)
		for _, c := range []*net.UDPConn{l.v4, l.v6} {
			if c != nil {
				c.Close()
			}
		}
	})
}
