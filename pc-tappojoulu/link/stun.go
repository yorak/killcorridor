package link

import (
	"crypto/rand"
	"encoding/binary"
	"net"
	"net/netip"
)

// Stuns tell a couch which address its router shows to the world.
var Stuns = []string{"stun.l.google.com:19302", "stun.cloudflare.com:3478"}

const stunCookie = 0x2112A442

func (l *Link) askStun() {
	if l.v4 == nil {
		return
	}
	for _, s := range Stuns {
		a, err := net.ResolveUDPAddr("udp4", s)
		if err != nil {
			continue
		}
		var id [12]byte
		rand.Read(id[:])
		l.mu.Lock()
		if len(l.stun) > 50 {
			clear(l.stun)
		}
		l.stun[id] = true
		l.mu.Unlock()
		m := binary.BigEndian.AppendUint32([]byte{0, 1, 0, 0}, stunCookie)
		l.v4.WriteToUDP(append(m, id[:]...), a)
	}
}

// stunReply takes a packet if it is the answer to one of our questions.
func (l *Link) stunReply(b []byte) bool {
	if len(b) < 20 || binary.BigEndian.Uint32(b[4:]) != stunCookie || binary.BigEndian.Uint16(b) != 0x0101 {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	id := [12]byte(b[8:20])
	if !l.stun[id] {
		return false
	}
	delete(l.stun, id)
	for b = b[20:]; len(b) >= 4; {
		kind, n := binary.BigEndian.Uint16(b), int(binary.BigEndian.Uint16(b[2:]))
		if b = b[4:]; n > len(b) {
			break
		}
		if kind == 0x0020 && n >= 8 && b[1] == 1 { // XOR-MAPPED-ADDRESS, IPv4
			port := binary.BigEndian.Uint16(b[2:]) ^ stunCookie>>16
			var ip [4]byte
			binary.BigEndian.PutUint32(ip[:], binary.BigEndian.Uint32(b[4:])^stunCookie)
			l.public = netip.AddrPortFrom(netip.AddrFrom4(ip), port)
		}
		b = b[min(len(b), (n+3)&^3):]
	}
	return true
}
