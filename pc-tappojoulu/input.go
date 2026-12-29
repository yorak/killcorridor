package main

import (
	"fmt"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"tappojoulu/sim"
)

type keyset struct {
	name                    string
	up, down, left, right   []ebiten.Key
	fire, alt, use, grenade []ebiten.Key
	next, next2             []ebiten.Key
	dash, rage, kneel       []ebiten.Key
	ho, wipe, readyKeys     []ebiten.Key
	reload                  []ebiten.Key
}

type ks = []ebiten.Key

var keysets = [3]keyset{
	{name: "WASD", up: ks{ebiten.KeyW}, down: ks{ebiten.KeyS}, left: ks{ebiten.KeyA}, right: ks{ebiten.KeyD},
		fire: ks{ebiten.KeySpace}, alt: ks{ebiten.KeyX}, use: ks{ebiten.KeyE}, grenade: ks{ebiten.KeyQ},
		next: ks{ebiten.KeyDigit1}, next2: ks{ebiten.KeyDigit2}, dash: ks{ebiten.KeyShiftLeft}, rage: ks{ebiten.KeyF}, kneel: ks{ebiten.KeyC},
		ho: ks{ebiten.KeyZ}, wipe: ks{ebiten.KeyV}, reload: ks{ebiten.KeyR}, readyKeys: ks{ebiten.KeyTab}},
	{name: "ARROWS", up: ks{ebiten.KeyArrowUp}, down: ks{ebiten.KeyArrowDown}, left: ks{ebiten.KeyArrowLeft}, right: ks{ebiten.KeyArrowRight},
		fire: ks{ebiten.KeyControlRight, ebiten.KeyNumpad0}, alt: ks{ebiten.KeyHome, ebiten.KeyNumpad7},
		use: ks{ebiten.KeyShiftRight, ebiten.KeyNumpad1}, grenade: ks{ebiten.KeyEnter, ebiten.KeyNumpad2},
		next: ks{ebiten.KeyInsert, ebiten.KeyNumpad8}, next2: ks{ebiten.KeyNumpadDivide, ebiten.KeyPause}, dash: ks{ebiten.KeyEnd, ebiten.KeyNumpad4},
		rage: ks{ebiten.KeyPageDown, ebiten.KeyNumpad5}, kneel: ks{ebiten.KeyPageUp, ebiten.KeyNumpad6},
		ho: ks{ebiten.KeyBackspace, ebiten.KeyNumpad3}, wipe: ks{ebiten.KeyNumpad9}, reload: ks{ebiten.KeyNumpadAdd, ebiten.KeyBackslash},
		readyKeys: ks{ebiten.KeyDelete, ebiten.KeyNumpadEnter}},
	{name: "IJKL", up: ks{ebiten.KeyI}, down: ks{ebiten.KeyK}, left: ks{ebiten.KeyJ}, right: ks{ebiten.KeyL},
		fire: ks{ebiten.KeyB}, alt: ks{ebiten.KeyY}, use: ks{ebiten.KeyH}, grenade: ks{ebiten.KeyG},
		next: ks{ebiten.KeyO}, next2: ks{ebiten.KeyDigit8}, dash: ks{ebiten.KeyN}, rage: ks{ebiten.KeyM}, kneel: ks{ebiten.KeyU},
		ho: ks{ebiten.KeyT}, wipe: ks{ebiten.KeyDigit7}, reload: ks{ebiten.KeyComma}, readyKeys: ks{ebiten.KeyDigit6}},
}

func down(k []ebiten.Key) bool {
	for _, x := range k {
		if ebiten.IsKeyPressed(x) {
			return true
		}
	}
	return false
}

// device is something one player holds: a third of the keyboard or a gamepad.
type device struct {
	keys    int // keyset index, or -1
	pad     ebiten.GamepadID
	mouse   bool // WASD player aims with the mouse
	bot     bool
	far     int // the couch it is on, if it is another one: 1 is the host
	lost    bool
	notches int  // of the mouse wheel, still to be played as taps
	click   bool // one of them is down
	held    bool // fire was down on the previous poll, for joining
}

func (d *device) name() string {
	switch {
	case d.far > 0:
		return fmt.Sprint("COUCH ", d.far)
	case d.bot:
		return "BOT"
	case d.lost:
		return "UNPLUGGED!"
	case d.mouse:
		return "WASD+MOUSE"
	case d.keys >= 0:
		return keysets[d.keys].name
	}
	return "GAMEPAD"
}

func dead(v float64) float64 {
	if math.Abs(v) < 0.22 {
		return 0
	}
	return v
}

func (d *device) read() (in sim.Input) {
	if d.bot || d.lost || d.far > 0 {
		return
	}
	b := func(v bool) float64 {
		if v {
			return 1
		}
		return 0
	}
	if d.keys >= 0 {
		k := &keysets[d.keys]
		in.MX = b(down(k.right)) - b(down(k.left))
		in.MY = b(down(k.down)) - b(down(k.up))
		in.Fire, in.Use, in.Grenade = down(k.fire), down(k.use), down(k.grenade)
		in.Alt, in.Dash, in.Rage = down(k.alt), down(k.dash), down(k.rage)
		in.Next, in.Next2 = down(k.next), down(k.next2)
		in.Kneel, in.Ho, in.Wipe, in.Ready = down(k.kneel), down(k.ho), down(k.wipe), down(k.readyKeys)
		in.Reload = down(k.reload)
		in.Assist = 0.2
		if d.keys == 0 {
			lmb := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
			rmb := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
			if lmb || rmb {
				d.mouse = true
			} else if in.Fire {
				d.mouse = false
			}
			in.Fire = in.Fire || lmb
			in.Alt = in.Alt || rmb
			_, wheel := ebiten.Wheel()
			if wheel != 0 {
				d.notches = min(d.notches+1, 4)
			}
			if d.click = d.notches > 0 && !d.click; d.click { // a tap for each, however fast it turns
				d.notches--
				in.Next = true
			}
			if d.mouse {
				x, y := ebiten.CursorPosition()
				in.Pointer, in.PX, in.PY = true, float64(x)/4, float64(y-hudH)/4
				in.Assist = 0
			}
		}
		return
	}
	id := d.pad
	in.Assist = 0.12
	if ebiten.IsStandardGamepadLayoutAvailable(id) {
		ax := func(a ebiten.StandardGamepadAxis) float64 { return dead(ebiten.StandardGamepadAxisValue(id, a)) }
		bt := func(a ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, a) }
		in.MX = ax(ebiten.StandardGamepadAxisLeftStickHorizontal) + b(bt(ebiten.StandardGamepadButtonLeftRight)) - b(bt(ebiten.StandardGamepadButtonLeftLeft))
		in.MY = ax(ebiten.StandardGamepadAxisLeftStickVertical) + b(bt(ebiten.StandardGamepadButtonLeftBottom)) - b(bt(ebiten.StandardGamepadButtonLeftTop))
		in.AX = ax(ebiten.StandardGamepadAxisRightStickHorizontal)
		in.AY = ax(ebiten.StandardGamepadAxisRightStickVertical)
		in.Fire, in.Alt = bt(ebiten.StandardGamepadButtonFrontBottomRight), bt(ebiten.StandardGamepadButtonFrontBottomLeft)
		in.Next, in.Next2 = bt(ebiten.StandardGamepadButtonFrontTopRight), bt(ebiten.StandardGamepadButtonFrontTopLeft)
		in.Dash, in.Rage = bt(ebiten.StandardGamepadButtonRightBottom), bt(ebiten.StandardGamepadButtonRightRight)
		in.Use, in.Kneel = bt(ebiten.StandardGamepadButtonRightLeft), bt(ebiten.StandardGamepadButtonRightTop)
		in.Ho, in.Wipe = bt(ebiten.StandardGamepadButtonLeftStick), bt(ebiten.StandardGamepadButtonRightStick)
		in.Ready = bt(ebiten.StandardGamepadButtonCenterRight)
		return
	}
	// A pad without a known mapping: assume a PS3 one as Linux numbers it.
	ax := func(a int) float64 {
		if a < ebiten.GamepadAxisCount(id) {
			return dead(ebiten.GamepadAxisValue(id, a))
		}
		return 0
	}
	bt := func(a ebiten.GamepadButton) bool { return ebiten.IsGamepadButtonPressed(id, a) }
	in.MX, in.MY = ax(0), ax(1)
	if ebiten.GamepadAxisCount(id) >= 6 {
		in.AX, in.AY = ax(3), ax(4)
	} else {
		in.AX, in.AY = ax(2), ax(3)
	}
	in.Dash, in.Rage, in.Kneel, in.Use = bt(0), bt(1), bt(2), bt(3)
	in.Next2, in.Next, in.Alt, in.Fire = bt(4), bt(5), bt(6), bt(7)
	in.Ready, in.Ho, in.Wipe = bt(9), bt(11), bt(12)
	return
}

// rumble shakes the pad in the player's hands.
func (d *device) rumble(ms int, strong, weak float64) {
	if d.bot || d.lost || d.keys >= 0 || d.far > 0 {
		return
	}
	ebiten.VibrateGamepad(d.pad, &ebiten.VibrateGamepadOptions{
		Duration: time.Duration(ms) * time.Millisecond, StrongMagnitude: strong, WeakMagnitude: weak})
}

// pollDevices finds keyboards and pads nobody plays with yet and returns those pressing fire.
func (g *game) pollDevices() (joining []*device) {
	for i := range keysets {
		if g.spareKeys[i] == nil {
			g.spareKeys[i] = &device{keys: i}
		}
	}
	mine := g.devs
	if g.on != nil {
		mine = g.on.mine
	}
	try := func(d *device) {
		in := d.read()
		f := in.Fire || in.Dash && d.keys < 0 // the big button joins too
		if f && !d.held {
			joining = append(joining, d)
		}
		d.held = f
	}
	for i, d := range g.spareKeys {
		used := false
		for _, o := range mine {
			used = used || !o.bot && o.keys == i
		}
		if !used {
			try(d)
		}
	}
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		used := false
		for _, o := range mine {
			used = used || !o.bot && o.keys < 0 && !o.lost && o.pad == id
		}
		if used {
			continue
		}
		d := g.sparePads[id]
		if d == nil {
			d = &device{keys: -1, pad: id}
			g.sparePads[id] = d
		}
		try(d)
	}
	for id := range g.sparePads {
		if inpututil.IsGamepadJustDisconnected(id) {
			delete(g.sparePads, id)
		}
	}
	for _, o := range mine {
		if !o.bot && o.keys < 0 && !o.lost && inpututil.IsGamepadJustDisconnected(o.pad) {
			o.lost = true
		}
	}
	return
}

// ps3 numbers the buttons of a pad without a known mapping, as in read.
var ps3 = map[ebiten.StandardGamepadButton]ebiten.GamepadButton{
	ebiten.StandardGamepadButtonRightBottom: 0, ebiten.StandardGamepadButtonRightRight: 1, ebiten.StandardGamepadButtonRightTop: 2,
	ebiten.StandardGamepadButtonRightLeft: 3, ebiten.StandardGamepadButtonCenterLeft: 8, ebiten.StandardGamepadButtonCenterRight: 9,
	ebiten.StandardGamepadButtonLeftTop: 13, ebiten.StandardGamepadButtonLeftBottom: 14,
	ebiten.StandardGamepadButtonLeftLeft: 15, ebiten.StandardGamepadButtonLeftRight: 16,
}

// padHit tells whether b of this pad was pressed just now.
func padHit(id ebiten.GamepadID, b ebiten.StandardGamepadButton) bool {
	if ebiten.IsStandardGamepadLayoutAvailable(id) {
		return inpututil.IsStandardGamepadButtonJustPressed(id, b)
	}
	n, ok := ps3[b]
	return ok && inpututil.IsGamepadButtonJustPressed(id, n)
}

// padStick is the left stick.
func padStick(id ebiten.GamepadID) (s [2]float64) {
	std := ebiten.IsStandardGamepadLayoutAvailable(id)
	for i, a := range [2]ebiten.StandardGamepadAxis{ebiten.StandardGamepadAxisLeftStickHorizontal, ebiten.StandardGamepadAxisLeftStickVertical} {
		if std {
			s[i] = ebiten.StandardGamepadAxisValue(id, a)
		} else if i < ebiten.GamepadAxisCount(id) {
			s[i] = ebiten.GamepadAxisValue(id, i)
		}
	}
	return
}

// anyPad tells whether b was pressed on some pad just now.
func anyPad(b ebiten.StandardGamepadButton) bool {
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if padHit(id, b) {
			return true
		}
	}
	return false
}

func padPause() bool { return anyPad(ebiten.StandardGamepadButtonCenterLeft) }

// stepOut sends the Santas away whose players press the round button on the title screen.
func (g *game) stepOut() {
	for i := len(g.devs) - 1; i >= 0; i-- {
		if d := g.devs[i]; !d.bot && d.keys < 0 && d.far == 0 && !d.lost && padHit(d.pad, ebiten.StandardGamepadButtonRightRight) {
			g.devs = append(g.devs[:i:i], g.devs[i+1:]...)
			if i < len(g.held) {
				g.held = append(g.held[:i:i], g.held[i+1:]...)
			}
		}
	}
}
