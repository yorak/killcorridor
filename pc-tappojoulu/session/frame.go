// Package session plays one game on several couches.
//
// The host's world is the true one. The simulation always does the same with the same input, so the
// host sends no world, only the log of everybody's input, tick by tick, and guests replay it. The
// host never waits for anybody. A guest that comes late or was cut off gets the log from where it is.
//
// Guests do not wait either: they draw a copy of the true world that has been run on with those of
// their own inputs that the host has not confirmed yet. When the truth turns out different, the
// Santas and monsters glide to where they should be.
package session

import (
	"bytes"
	"embed"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"io/fs"
	"math"
	"strings"
	"sync"
	"time"

	"tappojoulu/link"
	"tappojoulu/sim"
)

const N = sim.MaxPlayers

// Wire is one player's input for a tick as it is sent. Everybody, the host included, simulates
// what comes out of Input, not what went into Pack.
type Wire [9]byte

const (
	bFire = 1 << iota
	bAlt
	bNext
	bNext2
	bUse
	bGrenade
	bDash
	bRage
	bKneel
	bHo
	bWipe
	bReload
	bReady
	bPointer
)

const buttons = bPointer - 1

func (w Wire) bits() uint16 { return binary.LittleEndian.Uint16(w[:]) }

func Pack(in sim.Input) (w Wire) {
	var b uint16
	for i, on := range [...]bool{in.Fire, in.Alt, in.Next, in.Next2, in.Use, in.Grenade, in.Dash, in.Rage, in.Kneel, in.Ho, in.Wipe, in.Reload, in.Ready, in.Pointer} {
		if on {
			b |= 1 << i
		}
	}
	unit := func(v float64) byte { return byte(int8(math.Round(math.Max(-1, math.Min(1, v)) * 127))) }
	fine := func(v, k float64) uint16 { return uint16(int16(math.Max(-32767, math.Min(32767, math.Round(v*k))))) }
	x, y := fine(in.AX, 16384), fine(in.AY, 16384)
	if in.Pointer {
		x, y = fine(in.PX, 32), fine(in.PY, 32)
	}
	binary.LittleEndian.PutUint16(w[:], b)
	w[2], w[3] = unit(in.MX), unit(in.MY)
	binary.LittleEndian.PutUint16(w[4:], x)
	binary.LittleEndian.PutUint16(w[6:], y)
	w[8] = byte(math.Max(0, math.Min(100, math.Round(in.Assist*100))))
	return
}

func (w Wire) Input() (in sim.Input) {
	b := w.bits()
	for i, p := range [...]*bool{&in.Fire, &in.Alt, &in.Next, &in.Next2, &in.Use, &in.Grenade, &in.Dash, &in.Rage, &in.Kneel, &in.Ho, &in.Wipe, &in.Reload, &in.Ready, &in.Pointer} {
		*p = b>>i&1 == 1
	}
	in.MX, in.MY = float64(int8(w[2]))/127, float64(int8(w[3]))/127
	x, y := float64(int16(binary.LittleEndian.Uint16(w[4:]))), float64(int16(binary.LittleEndian.Uint16(w[6:])))
	if in.Pointer {
		in.PX, in.PY = x/32, y/32
	} else {
		in.AX, in.AY = x/16384, y/16384
	}
	in.Assist = float64(min(w[8], 100)) / 100
	return
}

// after is w when the frame before it is skipped: a press in that must not get lost.
func (w Wire) after(skipped Wire) Wire {
	binary.LittleEndian.PutUint16(w[:], w.bits()|skipped.bits()&buttons)
	return w
}

// frame is everything that goes into a tick.
type frame struct {
	Add  uint8 // players that join before it
	Gone uint8 // bit set of those whose pad or couch is gone
	In   [N]Wire
}

// append encodes f as the changes since the frame before.
func (f *frame) append(b []byte, was *frame) []byte {
	at := len(b)
	b = append(b, 0)
	if f.Add != 0 || f.Gone != was.Gone {
		b[at] |= 1 << N
		b = append(b, f.Add, f.Gone)
	}
	for i := range f.In {
		if f.In[i] != was.In[i] {
			b[at] |= 1 << i
			b = append(b, f.In[i][:]...)
		}
	}
	return b
}

// next turns f into the frame after it and returns the rest of b.
func (f *frame) next(b []byte) (rest []byte, ok bool) {
	if len(b) == 0 {
		return nil, false
	}
	h := b[0]
	b = b[1:]
	f.Add = 0
	if h>>N&1 == 1 {
		if len(b) < 2 {
			return nil, false
		}
		f.Add, f.Gone = b[0], b[1]
		b = b[2:]
	}
	for i := range f.In {
		if h>>i&1 == 1 {
			if len(b) < len(Wire{}) {
				return nil, false
			}
			b = b[copy(f.In[i][:], b):]
		}
	}
	return b, true
}

func (f *frame) apply(w *sim.World) {
	for range min(f.Add, N) {
		w.AddPlayer()
	}
	in := make([]sim.Input, len(w.Players))
	for i, p := range w.Players {
		p.Gone = f.Gone>>i&1 == 1
		in[i] = f.In[i].Input()
	}
	w.Update(in)
}

// Seat tells who plays a Santa.
type Seat struct {
	Couch uint8 // 0 is the host
	Local uint8 // the how manieth player there
}

// Local is what happens on this couch in a frame.
type Local struct {
	In    []sim.Input
	Lost  uint8 // bit set of players with an unplugged pad
	Ready bool  // in the lobby: somebody holds the ready button
	Pause bool
}

// Net is a link.Link, or a test.
type Net interface {
	Send(to link.ID, b []byte)
	Recv() []link.Packet
	Route(to link.ID) (ok, relayed bool, rtt time.Duration)
	Forget(link.ID)
}

// Guests send:   version, serial, game, ticks they have, flags, players, lost, first input, inputs, frames
// The host sends: version, serial, game, seed, couch, seats, pause, input applied, first tick, ticks, hash, frames
const (
	upHead   = 4*4 + 3 + 4 + 1
	downHead = 3*4 + 8 + 1 + 1 + 2*N + 1 + 4 + 4 + 2 + 4
	hashGap  = 60 // ticks
	fps      = 60
	giveUp   = 10 * fps // frames of silence until a couch is gone
	relayGap = 3        // frames between two packets on a relay: they are a gift, do not abuse them
)

// version is a fingerprint of the rules: it differs if this program would play another game from the
// same input, because it is of another version or runs on an odd processor.
var version = sync.OnceValue(func() uint32 { return fingerprint(sim.Default, sim.Source, source) })

//go:embed *.go
var source embed.FS

// fingerprint is that of a program that plays by r and is made from src: both themselves, for a short game does not
// come across all there is in them, and how such a game goes on this processor.
func fingerprint(r sim.Rules, src ...fs.FS) uint32 {
	w := sim.NewWith(1224, r)
	f := frame{Add: 4}
	sum := fnv.New32a()
	fmt.Fprintf(sum, "%+v", r)
	for _, f := range src {
		names, _ := fs.Glob(f, "*.go") // in order
		for _, n := range names {
			if b, _ := fs.ReadFile(f, n); !strings.HasSuffix(n, "_test.go") {
				sum.Write(bytes.ReplaceAll(b, []byte("\r"), nil)) // as git may check it out on Windows
			}
		}
	}
	h := sum.Sum32()
	for t := range 7000 {
		for i := range 4 {
			k := t/20 + i*7
			f.In[i] = Pack(sim.Input{MX: math.Sin(float64(k)), MY: math.Cos(float64(k * 3)), AX: math.Cos(float64(k)), AY: math.Sin(float64(k)),
				Fire: k%3 > 0, Use: t%16 < 8, Ready: t%600 > 590, Alt: k%11 == 0, Dash: k%13 == 0, Grenade: k%17 == 0})
		}
		f.apply(w)
		f.Add = 0
		if t%500 == 0 {
			h = h*16777619 ^ w.Hash()
		}
	}
	return h ^ w.Hash()
}
