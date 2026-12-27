package link

import (
	"bufio"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeBroker passes on everything, like the real ones.
func fakeBroker(t *testing.T) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mu sync.Mutex
	subs := map[string]net.Conn{}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				r := bufio.NewReader(c)
				for {
					k, p, err := mqttRead(r)
					if err != nil {
						return
					}
					mu.Lock()
					switch k >> 4 {
					case 1:
						c.Write([]byte{0x20, 2, 0, 0})
					case 8:
						subs[string(p[4:len(p)-1])] = c
						c.Write([]byte{0x90, 3, p[0], p[1], 0})
					case 3:
						if s := subs[string(p[2:2+int(p[0])<<8+int(p[1])])]; s != nil {
							s.Write(mqttPacket(k, p))
						}
					}
					mu.Unlock()
				}
			}()
		}
	}()
	return "tcp://" + ln.Addr().String()
}

func wait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 800 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no " + what)
}

func open2(t *testing.T, code, addr string, relays []string, direct bool) *Link {
	l, err := open(code, addr, relays, addr == "host", direct)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	return l
}

func talk(t *testing.T, h, g *Link) {
	var id ID
	hello := NewCode() // earlier ones may still be under way
	wait(t, "message to the host", func() bool {
		g.Send(ID{}, []byte(hello))
		for _, p := range h.Recv() {
			if id = p.From; string(p.Data) == hello {
				return true
			}
		}
		return false
	})
	wait(t, "answer", func() bool {
		h.Send(id, []byte("ho ho ho"))
		for _, p := range g.Recv() {
			return string(p.Data) == "ho ho ho"
		}
		return false
	})
}

func TestRooms(t *testing.T) {
	Stuns = nil
	relay := []string{"tcp://127.0.0.1:1", fakeBroker(t)} // one is down, as usual
	t.Run("relay only", func(t *testing.T) {
		t.Parallel()
		code := NewCode()
		h, g, g2 := open2(t, code, "host", relay, false), open2(t, code, "", relay, false), open2(t, code, "", relay, true)
		stranger := open2(t, NewCode(), "", relay, false)
		talk(t, h, g)
		talk(t, h, g2)
		if ok, relayed, _ := g.Route(ID{}); !ok || !relayed {
			t.Error("not relayed")
		}
		if ok, _, _ := stranger.Route(ID{}); ok {
			t.Error("a wrong code opened the door")
		}
		g.Close()
		wait(t, "goodbye", func() bool {
			for _, p := range h.Recv() {
				if p.Bye {
					return true
				}
			}
			return false
		})
	})
	t.Run("direct", func(t *testing.T) {
		t.Parallel()
		code := NewCode()
		h, g := open2(t, code, "host", relay, true), open2(t, code, "", relay, true)
		talk(t, h, g)
		wait(t, "direct route", func() bool { ok, relayed, _ := g.Route(ID{}); return ok && !relayed })
		g.v4.Close() // the hole closes: fall back
		if g.v6 != nil {
			g.v6.Close()
		}
		wait(t, "relay after the direct route went", func() bool { ok, relayed, _ := g.Route(ID{}); return ok && relayed })
		talk(t, h, g)
	})
	t.Run("local network or address, no relay", func(t *testing.T) {
		code := NewCode()
		h := open2(t, code, "host", nil, true)
		talk(t, h, open2(t, code, "", nil, true))
		talk(t, h, open2(t, code, "127.0.0.1:"+strings.Split(h.v4.LocalAddr().String(), ":")[1], nil, true))
	})
}

func TestSplit(t *testing.T) {
	if c, a, err := Split(" abc234@10.0.0.1:99 "); c != "ABC234" || a != "10.0.0.1:99" || err != nil {
		t.Error(c, a, err)
	}
	for _, s := range []string{"", "ABC23", "ABC2340", "ABCDE1"} {
		if _, _, err := Split(s); err == nil {
			t.Error(s)
		}
	}
}
