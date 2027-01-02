package sim

import (
	"math"
	"testing"
)

func TestHoldingTheTriggerDoesNotReload(t *testing.T) {
	w := arena(1)
	w.Rules.Reload = 1
	w.night()
	p := armed(w, WShotgun)
	run(w, 20*TPS, Input{Fire: true, AX: 1})
	if got := weaponAmmo[WShotgun] - p.In(Guns).N; p.Gun() != WShotgun || got != Magazine[WShotgun] {
		t.Fatalf("%d shots out of a magazine of %d", got, Magazine[WShotgun])
	}
}

func TestArmorTakesItFirst(t *testing.T) {
	w := arena(1)
	w.night()
	p := w.Players[0]
	w.Drops = []*Drop{{X: p.X, Y: p.Y, K: AHelm, N: 70}}
	run(w, 2, Input{})
	if p.Suit != AHelm || len(w.Drops) > 0 {
		t.Fatal("no helm on")
	}
	w.Drops = []*Drop{{X: p.X, Y: p.Y, K: ACap, N: 40}}
	run(w, 2, Input{})
	if p.Suit != AHelm || len(w.Drops) != 1 {
		t.Fatal("swapped it for a worse one")
	}
	w.hurtPlayer(p, 60, -1, -1)
	if p.HP != 100 || p.Armor != 10 {
		t.Fatalf("hp %d, armor %d", p.HP, p.Armor)
	}
	w.hurtPlayer(p, 30, -1, -1)
	if p.HP != 80 || p.Suit != 0 {
		t.Fatalf("hp %d, suit %d", p.HP, p.Suit)
	}
}

func TestMechaWalksOverSpikes(t *testing.T) {
	w := arena(1)
	w.night()
	p := w.Players[0]
	w.wear(p, AMecha, 260)
	c := At(p.X, p.Y)
	for i := 1; i < 5; i++ {
		w.Map[c+i], w.HP[c+i] = Spike, 9
	}
	x := p.X
	run(w, 50, Input{MX: 1})
	if p.Armor != 260 || p.X < x+40 {
		t.Fatalf("armor %d, moved %.0f", p.Armor, p.X-x)
	}
	run(w, 1, Input{AX: 1})
	z := zomb(t, w, At(p.X, p.Y)%W+3, 15, Troll)
	run(w, 40, Input{AX: 1, Dash: true})
	if z.HP == z.MaxHP {
		t.Fatal("no stomp")
	}
}

// Every new gun has to kill something in front of it, and must not run for ever.
func TestSillyGuns(t *testing.T) {
	for _, k := range []int{WSaws, WRail, WGeese, WGlobe, WBfg} {
		w := arena(1)
		w.night()
		armed(w, k)
		for i := range 5 {
			z := zomb(t, w, 30, 13+i, Krampus)
			z.wait(1 << 20)
		}
		run(w, 100, Input{Fire: true, AX: 1})
		run(w, 8*TPS, Input{AX: 1})
		if w.Kills == 0 {
			t.Errorf("the %s kills nobody", WeaponNames[k])
		}
		if len(w.Toys) > 0 {
			t.Errorf("%s: %d still about", WeaponNames[k], len(w.Toys))
		}
	}
}

func TestSawComesBack(t *testing.T) {
	w := arena(1)
	w.night()
	p := armed(w, WSaws)
	w.Map[At(p.X, p.Y)+8] = Rock
	run(w, 2, Input{Fire: true, AX: 1})
	run(w, 100, Input{AX: 1})
	if p.HP == 100 {
		t.Fatal("dodged it")
	}
}

func TestGlobePulls(t *testing.T) {
	w := arena(1)
	w.night()
	p := armed(w, WGlobe)
	z := zomb(t, w, 30, 18, Krampus)
	z.wait(1 << 20)
	run(w, 2, Input{Fire: true, AX: 1})
	run(w, globeFly, Input{AX: 1})
	g := w.Toys[0]
	d := math.Hypot(z.X-g.X, z.Y-g.Y)
	run(w, 60, Input{AX: 1})
	if e := math.Hypot(z.X-g.X, z.Y-g.Y); e > d-8 {
		t.Fatalf("%.0f from it, then %.0f; Santa at %.0f", d, e, p.X)
	}
}
