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

// pilot puts the first Santa into a new mecha.
func pilot(w *World) (*Player, *Mecha) {
	p := w.Players[0]
	m := w.addMecha(At(p.X, p.Y)+1, 0)
	run(w, 1, Input{Kneel: true, AX: 1})
	run(w, 1, Input{AX: 1})
	m.Boot, p.Aim, m.Hull = 0, 0, 0
	m.plant(p.X, p.Y)
	return p, m
}

func TestAnybodyGetsInAndOut(t *testing.T) {
	w := arena(2)
	w.night()
	p, m := pilot(w)
	q := w.Players[1]
	if !p.Riding || m.Pilot != 0 || w.Map[At(m.X, m.Y)] == Hulk {
		t.Fatal("not in")
	}
	run(w, 1, Input{Kneel: true, AX: 1})
	c := At(m.X, m.Y)
	if p.Riding || m.Pilot != -1 || w.Map[c] != Hulk || At(p.X, p.Y) == c {
		t.Fatal("not out")
	}
	run(w, 1, Input{})
	w.put(q, c%W-1, c/W)
	run(w, 1, Input{}, Input{Kneel: true})
	if !q.Riding || m.Pilot != 1 {
		t.Fatal("the other one cannot get in")
	}
	run(w, 5, Input{Kneel: true}, Input{})
	if p.Riding {
		t.Fatal("two in one")
	}
}

func TestMechaRunsOutOfFuel(t *testing.T) {
	w := arena(1)
	w.night()
	p, m := pilot(w)
	f := m.Fuel
	run(w, 60, Input{AX: 1})
	if m.Fuel != f {
		t.Fatal("standing still costs something")
	}
	run(w, 60, Input{MX: 1, AX: 1})
	walk := f - m.Fuel
	f = m.Fuel
	run(w, 90, Input{Fire: true, AX: 1})
	if walk <= 0 || m.Fuel >= f {
		t.Fatalf("walking took %d, shooting %d", walk, f-m.Fuel)
	}
	m.Fuel = 1
	run(w, 90, Input{MX: 1})
	if p.Riding || !m.Empty() || w.MechaNear(p) != nil {
		t.Fatal("goes on without")
	}
}

func TestMechaTakesItAndThrowsThePilotClear(t *testing.T) {
	w := arena(1)
	w.night()
	p, m := pilot(w)
	c := At(p.X, p.Y)
	for i := 1; i < 5; i++ {
		w.Map[c+i], w.HP[c+i] = Spike, 9
	}
	x := p.X
	run(w, 70, Input{MX: 1, AX: 1})
	if m.HP != MechaHP || p.X < x+40 {
		t.Fatalf("%d hp, moved %.0f", m.HP, p.X-x)
	}
	z := zomb(t, w, At(p.X, p.Y)%W+2, At(p.X, p.Y)/W, Krampus)
	z.wait(1 << 20)
	w.hurtPlayer(p, MechaHP+50, -1, -1)
	if p.HP != 100 || p.Riding || m.Doom == 0 {
		t.Fatalf("%d hp, riding %v", p.HP, p.Riding)
	}
	boom := false
	for range doomTicks + 40 {
		run(w, 1, Input{})
		for _, e := range w.Events {
			boom = boom || e.Kind == EvWreck
		}
	}
	if !boom || len(w.Mechas) > 0 || !z.Dead || p.HP < 100 {
		t.Fatalf("boom %v, %d left, monster dead %v, Santa %d hp", boom, len(w.Mechas), z.Dead, p.HP)
	}
}

func TestHordeGoesForAnEmptyMecha(t *testing.T) {
	w := NewWith(5, Default)
	w.AddPlayer()
	w.put(w.Players[0], 50, 25)
	for c := range w.Map {
		if t := w.Map[c]; t != Border && t != Yule {
			w.Map[c], w.HP[c] = Snow, 0
		}
	}
	w.Phase, w.NightNo = Night, 1
	m := w.addMecha(C(12, 15), 0)
	var zs []*Zombie
	for y := 12; y < 18; y++ {
		zs = append(zs, zomb(t, w, 6, y, Krampus))
	}
	run(w, 15*TPS)
	if m.HP == MechaHP {
		t.Fatalf("not touched; one is at %d, %d", zs[0].Cell%W, zs[0].Cell/W)
	}
	if w.TreeHP < w.TreeMax {
		t.Fatal("the tree was closer?")
	}
}

func TestMissilesFindTheirWay(t *testing.T) {
	w := arena(1)
	w.night()
	_, m := pilot(w)
	z := zomb(t, w, 12, 15, Krampus) // behind
	z.wait(1 << 20)
	run(w, 1, Input{Use: true, AX: 1})
	run(w, missileLife, Input{AX: 1})
	if !z.Dead || m.Fuel != MechaFuel-fuelSalvo {
		t.Fatalf("hp %d, fuel %d", z.HP, m.Fuel)
	}
}

func TestOneMechaEveryFifthNight(t *testing.T) {
	w := New(4)
	w.AddPlayer()
	w.NightNo = 4
	for w.Phase == Day {
		run(w, 1, Input{})
	}
	if len(w.Mechas) != 1 || w.Map[w.Mechas[0].cell] != Hulk {
		t.Fatalf("%d mechas", len(w.Mechas))
	}
	w = New(4)
	w.AddPlayer()
	for w.Phase == Day {
		run(w, 1, Input{})
	}
	if len(w.Mechas) != 0 {
		t.Fatal("too early")
	}
}

// Every new gun has to kill something in front of it, and must not run for ever.
func TestSillyGuns(t *testing.T) {
	for _, k := range []int{WSaws, WRail, WOven, WGlobe, WBfg} {
		w := arena(1)
		w.night()
		armed(w, k)
		for i := range 5 {
			z := zomb(t, w, 30, 13+i, Krampus)
			z.wait(1 << 20)
		}
		run(w, 100, Input{Fire: true, AX: 1})
		run(w, sawRest+5*TPS, Input{AX: 1})
		if w.Kills == 0 {
			t.Errorf("the %s kills nobody", WeaponNames[k])
		}
		if len(w.Toys) > 0 {
			t.Errorf("%s: %d still about", WeaponNames[k], len(w.Toys))
		}
	}
}

func TestSawGoesOnAndSticks(t *testing.T) {
	w := arena(1)
	w.night()
	p := armed(w, WSaws)
	a, b := zomb(t, w, 25, 15, Troll), zomb(t, w, 29, 17, Troll) // not in line
	a.wait(1 << 20)
	b.wait(1 << 20)
	c := At(p.X, p.Y)
	for y := 5; y < 25; y++ {
		w.Map[C(36, y)] = Rock
	}
	run(w, 2, Input{Fire: true, AX: 1})
	run(w, 100, Input{AX: 1})
	if a.HP == a.MaxHP || b.HP == b.MaxHP {
		t.Fatalf("%d and %d hp left", a.HP, b.HP)
	}
	if len(w.Toys) != 1 || !w.Toys[0].Stuck || p.HP < 100 || c != At(p.X, p.Y) {
		t.Fatalf("%d about, Santa has %d hp", len(w.Toys), p.HP)
	}
	w.Map = [NC]uint8{}
	run(w, 2, Input{})
	if len(w.Toys) > 0 {
		t.Fatal("hangs in the air")
	}
}

func TestSwappingWeapons(t *testing.T) {
	w := arena(1)
	w.night()
	p := w.Players[0]
	*p.In(Guns) = loaded(WPistol)
	w.Drops = []*Drop{{X: p.X, Y: p.Y, K: WShotgun, N: 9}}
	run(w, 2, Input{})
	if p.Gun() != WShotgun || len(w.Drops) > 0 {
		t.Fatalf("holds %v", p.Slots)
	}
	w.Drops = []*Drop{{X: p.X, Y: p.Y, K: WRocket, N: 5}}
	run(w, 30, Input{})
	if p.Gun() != WShotgun || w.Offer(p) != DoSwap {
		t.Fatal("took it without being asked")
	}
	n := p.Grenades
	run(w, 1, Input{Use: true})
	if p.Gun() != WRocket || p.In(Guns).N != 5 || len(w.Drops) != 1 || w.Drops[0].K != WShotgun || w.Drops[0].N != 9 || p.Grenades != n {
		t.Fatalf("holds %v, on the ground %v", p.Slots, w.Drops[0])
	}
	w.Drops = append(w.Drops, &Drop{X: p.X, Y: p.Y, K: TSock, N: 9}) // the other hand is free
	run(w, 2, Input{})
	if p.Tool() != TSock || p.Gun() != WRocket {
		t.Fatalf("holds %v", p.Slots)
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

// It is a heavy thing: it does not start, stop or turn at once.
// It goes from foot to foot: the one on the ground does not slide.
func TestMechaWalks(t *testing.T) {
	w := arena(1)
	w.night()
	p, m := pilot(w)
	ticks := func(in Input, done func() bool) int {
		for i := range 300 {
			if done() {
				return i
			}
			stood, side, steps := m.Feet, m.Side, m.Steps
			run(w, 1, in)
			if on := 1 - m.Side; m.Side == side && m.Feet[on] != stood[on] || m.Steps == steps && m.Step > 0 && m.Side != side && m.Feet[on] != stood[on] {
				t.Fatal("the foot slides")
			}
		}
		return 300
	}
	x, n, slow, fast := p.X, 0, 9.0, 0.0
	ticks(Input{MX: 1, AX: 1}, func() bool {
		if n++; n > 100 { // it has got going
			slow, fast = min(slow, m.VX), max(fast, m.VX)
		}
		return n > 200
	})
	mean := (p.X - x) / 200
	x = p.X
	stop := ticks(Input{AX: 1}, func() bool { _, far := m.astray(p.X, p.Y); return m.Step == 0 && far < 3 })
	rolled := p.X - x
	if _, far := m.astray(p.X, p.Y); far > 0.5 {
		t.Errorf("stands with a foot %.1f px off", far)
	}
	turn := ticks(Input{AX: -1}, func() bool { return math.Abs(p.Aim) > 3 })
	over := 0.0 // does it come to rest where the stick points?
	for range 40 {
		run(w, 1, Input{AX: -1})
		over = math.Abs(math.Remainder(p.Aim-math.Pi, 2*math.Pi))
	}
	t.Logf("walks at %.2f, %.2f-%.2f, stops in %d ticks after %.0f px, turns round in %d, %.3f off", mean, slow, fast, stop, rolled, turn, over)
	if mean < 0.5 || mean > 0.8 || fast < 3*slow || stop < 10 || stop > 50 || rolled < 5 || rolled > 22 || turn < 45 || turn > 90 || over > 0.01 {
		t.Error("not what it should be")
	}
	run(w, 70, Input{MX: -1, AX: -1})
	run(w, 1, Input{MX: -1, AX: -1, Kneel: true})
	if !p.Riding {
		t.Error("jumps off a moving machine")
	}
	run(w, 70, Input{})
	if p.Riding {
		t.Error("cannot get out")
	}
}

func TestMechaRunsThemOver(t *testing.T) {
	w := arena(1)
	w.night()
	p, m := pilot(w)
	c := At(p.X, p.Y)
	elf, tree := zomb(t, w, c%W+7, c/W, Elf), c+11
	elf.wait(1 << 20)
	w.Map[tree], w.Map[c+18] = Tree, Rock
	for y := -2; y <= 2; y++ {
		w.Map[c+18+y*W] = Rock
	}
	crash := false
	for range 320 {
		run(w, 1, Input{MX: 1, AX: 1})
		for _, e := range w.Events {
			crash = crash || e.Kind == EvCrash
		}
	}
	if !elf.Dead || w.Map[tree] == Tree || !crash || math.Hypot(m.VX, m.VY) > 0.4 {
		t.Fatalf("elf dead %v, tree gone %v, crash %v, speed %.2f", elf.Dead, w.Map[tree] != Tree, crash, math.Hypot(m.VX, m.VY))
	}
}
