package link

import (
	"bufio"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"time"
)

// Relays are MQTT brokers: one of our own and free public ones. They introduce the couches to each other, and carry the game
// where the routers let nothing else through. All are used at once, so one that works is enough.
var Relays = []string{
	"tcp://16.171.125.40:1883", // ours, for this game only; the packets are sealed, so no TLS
	"tls://broker.hivemq.com:8883", "tls://broker.emqx.io:8883", "tls://test.mosquitto.org:8886",
	"tcp://broker.hivemq.com:1883", "tcp://broker.emqx.io:1883", "tcp://test.mosquitto.org:1883",
}

const (
	maxMessage = 16 << 10
	keepAlive  = 30 * time.Second
)

// broker is just enough of an MQTT 3.1.1 client: one subscription, QoS 0.
type broker struct {
	url   string
	topic string // to listen to
	id    string
	out   chan []byte
}

func mqttString(b []byte, s string) []byte {
	return append(binary.BigEndian.AppendUint16(b, uint16(len(s))), s...)
}

func mqttPacket(kind byte, body ...[]byte) []byte {
	n := 0
	for _, x := range body {
		n += len(x)
	}
	b := []byte{kind}
	for l := n; ; {
		d := byte(l & 127)
		if l >>= 7; l > 0 {
			b = append(b, d|128)
			continue
		}
		b = append(b, d)
		break
	}
	for _, x := range body {
		b = append(b, x...)
	}
	return b
}

// publish never blocks: what does not fit is lost, like any packet.
func (b *broker) publish(topic string, msg []byte) {
	select {
	case b.out <- mqttPacket(0x30, mqttString(nil, topic), msg):
	default:
	}
}

// run keeps the connection up until done is closed.
func (b *broker) run(done chan struct{}, got func([]byte)) {
	for wait := time.Second; ; wait = min(wait*2, 20*time.Second) {
		start := time.Now()
		b.session(done, got)
		if time.Since(start) > time.Minute {
			wait = time.Second
		}
		select {
		case <-done:
			return
		case <-time.After(wait):
		}
	}
}

func (b *broker) session(done chan struct{}, got func([]byte)) error {
	scheme, addr, _ := strings.Cut(b.url, "://")
	var c net.Conn
	var err error
	d := &net.Dialer{Timeout: 8 * time.Second}
	if scheme == "tls" {
		c, err = tls.DialWithDialer(d, "tcp", addr, nil)
	} else {
		c, err = d.Dial("tcp", addr)
	}
	if err != nil {
		return err
	}
	over := make(chan struct{})
	defer close(over)
	defer c.Close()

	hello := mqttString(nil, "MQTT")
	hello = append(hello, 4, 2) // version 3.1.1, clean session
	hello = binary.BigEndian.AppendUint16(hello, uint16(2*keepAlive/time.Second))
	c.SetDeadline(time.Now().Add(8 * time.Second))
	if _, err = c.Write(mqttPacket(0x10, mqttString(hello, b.id))); err != nil {
		return err
	}
	r := bufio.NewReader(c)
	if k, p, err := mqttRead(r); err != nil || k>>4 != 2 || len(p) < 2 || p[1] != 0 {
		return errors.Join(err, errors.New("refused"))
	}
	if _, err = c.Write(mqttPacket(0x82, []byte{0, 1}, mqttString(nil, b.topic), []byte{0})); err != nil {
		return err
	}
	c.SetDeadline(time.Time{})
	for len(b.out) > 0 { // stale
		<-b.out
	}

	go func() {
		defer c.Close() // wakes the reader up
		beat := time.NewTicker(keepAlive)
		defer beat.Stop()
		for {
			var m []byte
			select {
			case <-done:
				for { // the goodbyes
					select {
					case m := <-b.out:
						c.SetWriteDeadline(time.Now().Add(300 * time.Millisecond))
						if _, err := c.Write(m); err != nil {
							return
						}
						continue
					default:
					}
					break
				}
				c.Write(mqttPacket(0xe0))
				return
			case <-over:
				return
			case <-beat.C:
				m = mqttPacket(0xc0)
			case m = <-b.out:
			}
			c.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := c.Write(m); err != nil {
				return
			}
		}
	}()
	for {
		c.SetReadDeadline(time.Now().Add(2 * keepAlive))
		k, p, err := mqttRead(r)
		if err != nil {
			return err
		}
		if k>>4 != 3 || len(p) < 2 {
			continue
		}
		n := 2 + int(binary.BigEndian.Uint16(p))
		if k&6 != 0 { // a message id, though nobody asked for QoS
			n += 2
		}
		if n <= len(p) {
			got(p[n:])
		}
	}
}

func mqttRead(r *bufio.Reader) (kind byte, body []byte, err error) {
	if kind, err = r.ReadByte(); err != nil {
		return
	}
	n := 0
	for s := 0; ; s += 7 {
		d, err := r.ReadByte()
		if err != nil {
			return 0, nil, err
		}
		n |= int(d&127) << s
		if d < 128 {
			break
		}
		if s >= 21 {
			return 0, nil, errors.New("bad length")
		}
	}
	if n > 2*maxMessage {
		return 0, nil, errors.New("too long")
	}
	body = make([]byte, n)
	_, err = io.ReadFull(r, body)
	return
}
