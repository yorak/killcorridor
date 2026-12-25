package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"tappojoulu/sim"
)

type keyset struct {
	name                                string
	up, down, left, right               []ebiten.Key
	fire, use, grenade, rage, readyKeys []ebiten.Key
}

type ks = []ebiten.Key

var keysets = [3]keyset{
	{"WASD", ks{ebiten.KeyW}, ks{ebiten.KeyS}, ks{ebiten.KeyA}, ks{ebiten.KeyD},
		ks{ebiten.KeySpace}, ks{ebiten.KeyE}, ks{ebiten.KeyQ}, ks{ebiten.KeyR}, ks{ebiten.KeyTab}},
	{"NUOLET", ks{ebiten.KeyArrowUp}, ks{ebiten.KeyArrowDown}, ks{ebiten.KeyArrowLeft}, ks{ebiten.KeyArrowRight},
		ks{ebiten.KeyControlRight, ebiten.KeyNumpad0}, ks{ebiten.KeyShiftRight, ebiten.KeyNumpad1},
		ks{ebiten.KeyEnter, ebiten.KeyNumpad2}, ks{ebiten.KeyBackspace, ebiten.KeyNumpad3},
		ks{ebiten.KeyDelete, ebiten.KeyNumpadEnter}},
	{"IJKL", ks{ebiten.KeyI}, ks{ebiten.KeyK}, ks{ebiten.KeyJ}, ks{ebiten.KeyL},
		ks{ebiten.KeyB}, ks{ebiten.KeyH}, ks{ebiten.KeyG}, ks{ebiten.KeyT}, ks{ebiten.KeyDigit6}},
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
	keys  int // keyset index, or -1
	pad   ebiten.GamepadID
	mouse bool // WASD player aims with the mouse
	bot   bool
	lost  bool
	held  bool // fire was down on the previous poll, for joining
}

func (d *device) name() string {
	switch {
	case d.bot:
		return "BOTTI"
	case d.lost:
		return "OHJAIN IRTI!"
	case d.mouse:
		return "WASD+HIIRI"
	case d.keys >= 0:
		return keysets[d.keys].name
	}
	return "PELIOHJAIN"
}

func dead(v float64) float64 {
	if math.Abs(v) < 0.22 {
		return 0
	}
	return v
}

func (d *device) read() (in sim.Input) {
	if d.bot || d.lost {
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
		in.Rage, in.Ready = down(k.rage), down(k.readyKeys)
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
			in.Use = in.Use || rmb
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
		in.Fire = bt(ebiten.StandardGamepadButtonRightBottom) || bt(ebiten.StandardGamepadButtonFrontBottomRight) || bt(ebiten.StandardGamepadButtonFrontTopRight)
		in.Use = bt(ebiten.StandardGamepadButtonRightLeft) || bt(ebiten.StandardGamepadButtonFrontBottomLeft) || bt(ebiten.StandardGamepadButtonFrontTopLeft)
		in.Grenade = bt(ebiten.StandardGamepadButtonRightRight)
		in.Rage = bt(ebiten.StandardGamepadButtonRightTop)
		in.Ready = bt(ebiten.StandardGamepadButtonCenterRight)
		return
	}
	// Unknown pad: first two axes, buttons in order.
	ax := func(a int) float64 {
		if a < ebiten.GamepadAxisCount(id) {
			return dead(ebiten.GamepadAxisValue(id, a))
		}
		return 0
	}
	bt := func(a ebiten.GamepadButton) bool { return ebiten.IsGamepadButtonPressed(id, a) }
	in.MX, in.MY = ax(0), ax(1)
	in.Fire, in.Use, in.Grenade, in.Rage = bt(0), bt(1), bt(2), bt(3)
	in.Ready = bt(7) || bt(9)
	return
}

// pollDevices finds keyboards and pads nobody plays with yet and returns those pressing fire.
func (g *game) pollDevices() (joining []*device) {
	for i := range keysets {
		if g.spareKeys[i] == nil {
			g.spareKeys[i] = &device{keys: i}
		}
	}
	try := func(d *device) {
		f := d.read().Fire
		if f && !d.held {
			joining = append(joining, d)
		}
		d.held = f
	}
	for i, d := range g.spareKeys {
		used := false
		for _, o := range g.devs {
			used = used || !o.bot && o.keys == i
		}
		if !used {
			try(d)
		}
	}
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		used := false
		for _, o := range g.devs {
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
	for _, o := range g.devs {
		if !o.bot && o.keys < 0 && !o.lost && inpututil.IsGamepadJustDisconnected(o.pad) {
			o.lost = true
		}
	}
	return
}

func padPause() bool {
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonCenterLeft) {
			return true
		}
	}
	return false
}
