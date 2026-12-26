package sim

import (
	"math"
	"math/rand/v2"
)

// Policy weighs the advisors that judge where a bot should step next at night.
// As in Browne & Maire, "Evolutionary Game Design": value = sum of weight * advisor.
type Policy struct {
	Threat float64 // keep away from monsters, the closer the worse
	Hazard float64 // spikes, fire, lit parcels, gates
	Crowd  float64 // do not stand on top of a friend
	Range  float64 // have a target in view at a good distance
	Goal   float64 // get closer to the post or to a pickup
	Room   float64 // stay out of dead ends
}

// Skill describes a kind of player.
type Skill struct {
	Name   string
	React  int     // ticks between seeing and doing
	AimErr float64 // radians
	Smart  bool    // builds on the horde's route, not just anywhere
	Lane   bool    // holds fire when a friend is in the way
	Tricks bool    // watches the heat, shoots parcels among monsters, aims grenades at crowds
	Policy Policy
	Plan   Plan
}

// Plan is a strategy: the tools a player bothers with. The gun is always there.
type Plan uint8

const (
	Walls Plan = 1 << iota
	Pits       // with spikes
	Mines      // parcels in the horde's way
	All   = Walls | Pits | Mines
)

func (p Plan) String() string {
	s := ""
	for i, n := range []string{"walls", "pits", "mines"} {
		if p>>i&1 > 0 {
			s += "+" + n
		}
	}
	return "gun" + s
}

func (p Plan) uses(kind uint8) bool {
	if kind > KParcel {
		return true // a weapon
	}
	return p&[3]Plan{KWood: Walls, KSpike: Pits, KParcel: Mines}[kind] > 0
}

// The players of the self-play trials, from worst to best.
var (
	Novice  = Skill{"novice", 24, 0.26, false, false, false, Policy{0.7, 0.5, 0.1, 0.3, 0.5, 0.1}, All}
	Regular = Skill{"regular", 15, 0.13, true, true, false, Policy{1.4, 2, 0.5, 0.6, 0.6, 0.3}, All}
	Veteran = Skill{"veteran", 9, 0.06, true, true, true, Policy{2, 4, 0.8, 1, 0.6, 0.5}, All}
	Skills  = []Skill{Novice, Regular, Veteran}
)

// Bot plays one Santa for the demo mode and the self-play trials.
type Bot struct {
	Skill
	rng   *rand.Rand
	goal  int
	field Field
	age   int
	tap   bool
	spot  int     // where to build next
	side  int     // where to stand to mend the tree
	drift float64 // current aiming error
	queue []Input
	mind  Input // the latest decision
	was   Phase
	idle  int // ticks of the day without anything to do
}

func NewBot(s Skill, seed uint64) *Bot {
	return &Bot{Skill: s, rng: rand.New(rand.NewPCG(seed, 77))}
}

// aim refreshes the route map to goal. At night nothing can be dug, so walls are walls.
func (b *Bot) aim(w *World, goal int) {
	if b.age--; b.goal != goal || b.age <= 0 {
		b.goal, b.age = goal, 15
		w.careful = true
		w.solve(&b.field, []int{goal})
		w.careful = false
	}
}

func (b *Bot) walkTo(w *World, p *Player, goal int, in *Input) (there bool) {
	c := At(p.X, p.Y)
	b.aim(w, goal)
	if c == goal {
		return true
	}
	w.careful = true
	n := w.downhill(&b.field, c, 0)
	w.careful = false
	if n < 0 {
		return true
	}
	x, y := XY(n)
	if w.Map[n] >= Solid {
		in.Use = w.Phase == Day && p.Carry == 0 // dig through
		in.AX, in.AY = x-p.X, y-p.Y
		return false
	}
	in.MX, in.MY = x-p.X, y-p.Y
	return false
}

func (b *Bot) press() bool { b.tap = !b.tap; return b.tap }

// Think returns the bot's input for the next tick. It makes up its mind every other tick.
func (b *Bot) Think(w *World, p *Player) Input {
	if (w.Tick+p.Idx)%2 == 0 || b.was != w.Phase {
		b.was = w.Phase
		b.mind = Input{Assist: 0.12}
		switch {
		case p.Dead:
			b.haunt(w, p, &b.mind)
		case w.Phase == Day:
			b.build(w, p, &b.mind)
		default:
			b.drift += -b.drift*0.08 + b.rng.NormFloat64()*b.AimErr*0.4
			b.fight(w, p, &b.mind)
		}
	}
	if p.Dead || w.Phase == Day {
		b.queue = b.queue[:0]
		return b.mind
	}
	b.queue = append(b.queue, b.mind)
	if len(b.queue) <= b.React {
		return Input{}
	}
	in := b.queue[0]
	b.queue = append(b.queue[:0], b.queue[1:]...)
	return in
}

// haunt plays for the other side: the squad goes round to where the weakest Santa is not looking.
func (b *Bot) haunt(w *World, p *Player, in *Input) {
	var t *Player
	for _, q := range w.Players {
		if !q.Dead && (t == nil || q.HP < t.HP) {
			t = q
		}
	}
	if t == nil || w.Phase != Night {
		return
	}
	a := t.Aim + math.Pi + float64(p.Idx-2)*0.5
	gx := clampf(t.X+math.Cos(a)*60, 20, W*Cell-20)
	gy := clampf(t.Y+math.Sin(a)*50, 20, H*Cell-20)
	if math.Hypot(gx-p.X, gy-p.Y) > 6 {
		in.MX, in.MY = gx-p.X, gy-p.Y
	}
	in.Fire = (w.Tick/2+p.Idx*19)%120 == 0
}

func (b *Bot) build(w *World, p *Player, in *Input) {
	if p.CarryFuse > 0 {
		in.Fire = b.press()
		return
	}
	if p.Burn > 0 || w.hot(At(p.X, p.Y)) > 0 {
		b.walkTo(w, p, b.post(p), in)
		return
	}
	if p.Carry > 0 {
		k := uint8(p.Carry - 1)
		if k == KWood && w.TreeHP*20 < w.TreeMax*19 && b.mend(w, p, in) {
			return
		}
		if b.spot <= 0 || !w.CanPlace(k, b.spot) {
			b.spot = b.pick(w, p, k)
		}
		if b.spot <= 0 {
			in.Fire = b.press()
			return
		}
		x, y := XY(b.spot)
		if math.Hypot(x-p.X, y-p.Y) < 13 {
			in.AX, in.AY = x-p.X, y-p.Y
			in.Use = b.press()
			if w.Tick%50 > 40 {
				in.MX, in.MY = p.X-x, 3
			}
			return
		}
		b.walkTo(w, p, b.spot, in)
		return
	}
	if b.collect(w, p, in) {
		return
	}
	var best *Bundle
	bd := math.Inf(1)
	pits := 0
	for _, t := range w.Map {
		if t == Pit {
			pits++
		}
	}
	pit := pits > 0
	if b.Smart && b.Plan&Pits > 0 && pits < 3+2*len(w.Players) && w.T > w.sleighAt/3 && b.dig(w, p, in) {
		return
	}
	for i, l := range w.Bundles {
		if !b.Plan.uses(l.Kind) || l.Z != 0 || l.Fuse != 0 || l.Kind == KSpike && !pit {
			continue
		}
		if d := math.Hypot(l.X-p.X, l.Y-p.Y) + float64((i+p.Idx)%len(w.Players))*40 + b.later(l.Kind); d < bd {
			best, bd = l, d
		}
	}
	if best != nil {
		if b.walkTo(w, p, At(best.X, best.Y), in) || math.Hypot(best.X-p.X, best.Y-p.Y) < 9 {
			in.Use = b.press()
		}
		return
	}
	if b.Plan&Pits > 0 && w.T > 4*TPS && b.dig(w, p, in) {
		return
	}
	b.idle += 2
	if best == nil && (b.Plan == 0 && w.T < firstDig+w.sleighAt-20*TPS || !w.Sleigh.On && w.T < w.sleighAt-3*TPS) {
		in.Ready = !p.Ready && w.Tick/2%15 == 0
	}
	b.walkTo(w, p, b.post(p), in)
}

// mend takes a crate to the Christmas tree, unless the way there is walled up.
func (b *Bot) mend(w *World, p *Player, in *Input) bool {
	at, bd := 0, math.Inf(1)
	for _, c := range YuleCells {
		for _, o := range nb4 {
			x, y := XY(c + o)
			if d := math.Hypot(x-p.X, y-p.Y); d < bd && w.Map[c+o] < Solid && w.Map[c+o] != Spike {
				at, bd = c, d
				b.side = c + o
			}
		}
	}
	if at == 0 {
		return false
	}
	x, y := XY(at)
	if math.Hypot(x-p.X, y-p.Y) < 13 {
		in.AX, in.AY = x-p.X, y-p.Y
		in.Use = b.press()
		return true
	}
	b.walkTo(w, p, b.side, in)
	return true
}

// later is how far a good player would rather walk for something more useful than a bundle of kind k.
func (b *Bot) later(k uint8) float64 {
	if !b.Smart {
		return 0
	}
	return [4]float64{KWood: 240, KSpike: 0, KParcel: 120, KWeapon: 0}[min(k, KWeapon)]
}

// dig opens pits on the horde's route, where spikes can go.
func (b *Bot) dig(w *World, p *Player, in *Input) bool {
	pits := 0
	for _, t := range w.Map {
		if t == Pit {
			pits++
		}
	}
	if pits > 4+3*len(w.Players) || len(w.Route) == 0 {
		return false
	}
	if b.spot <= 0 || w.Map[b.spot] != Snow && w.Map[b.spot] != Rubble {
		b.spot = -1
		bd := math.Inf(1)
		for i, c := range w.Route {
			if (i/2+p.Idx)%3 != 0 || w.Map[c] != Snow && w.Map[c] != Rubble || w.pbox[c] > 0 {
				continue
			}
			if !b.Smart {
				c = At(p.X+b.rng.Float64()*80-40, p.Y+b.rng.Float64()*80-40)
			}
			x, y := XY(c)
			r := ring(c)
			if r < 2 {
				continue
			}
			far := 2 * math.Abs(float64(r)*Cell-60)
			if r == 2 && b.Plan&Walls > 0 { // where they stand and chew
				far = 0
			}
			if d := math.Hypot(x-p.X, y-p.Y) + far; d < bd {
				b.spot, bd = c, d
			}
		}
		if b.spot <= 0 || !w.CanDig(b.spot) {
			b.spot = -1
			return false
		}
	}
	x, y := XY(b.spot)
	if d := math.Hypot(x-p.X, y-p.Y); d < 12 && d > 5 {
		in.AX, in.AY = x-p.X, y-p.Y
		in.Use = true
	} else if d <= 5 {
		in.MX = 1
	} else {
		b.walkTo(w, p, b.spot, in)
	}
	return true
}

// collect goes for a pickup worth having.
func (b *Bot) collect(w *World, p *Player, in *Input) bool {
	c := b.wants(w, p, 160)
	if c < 0 {
		return false
	}
	b.walkTo(w, p, c, in)
	return true
}

func (b *Bot) wants(w *World, p *Player, reach float64) int {
	best := -1
	for c, k := range w.Pick {
		if k == PickNone || k == PickCane && p.HP > 75 || k == PickBaubles && p.Grenades > 7 || k >= PickWeapon && p.Ammo[k-PickWeapon+1] > 0 {
			continue
		}
		x, y := XY(c)
		if d := math.Hypot(x-p.X, y-p.Y); d < reach {
			best, reach = c, d
		}
	}
	return best
}

// ring is how many cells c is away from the Christmas tree; 1 touches it.
func ring(c int) int {
	x, y := c%W, c/W
	return max(W/2-1-x, x-W/2, H/2-1-y, y-H/2)
}

// pick chooses where to put a bundle of kind k down, or 0 for nowhere. What the good players know:
// crates hold the horde up at the tree, spiked pits belong where it is held up or on its way, and
// presents where it bunches together, clear of the tree.
func (b *Bot) pick(w *World, p *Player, k uint8) int {
	best, bd := 0, math.Inf(1)
	try := func(c int, extra float64) {
		if c <= 0 || c >= NC {
			return
		}
		x, y := XY(c)
		if d := math.Hypot(x-p.X, y-p.Y) + extra; d < bd && w.CanPlace(k, c) {
			best, bd = c, d
		}
	}
	if !b.Smart && k != KSpike {
		for range 12 {
			try(At(p.X+b.rng.Float64()*90-45, p.Y+b.rng.Float64()*90-45), 0)
		}
		return best
	}
	trap := func(c int) bool { return w.Map[c] == Pit || w.Map[c] == Spike }
	switch k {
	case KWood:
		// A plug right behind the spikes: the queue has to wait in them.
		for i := 1; i < len(w.Route); i++ {
			c, up := w.Route[i], w.Route[i-1]
			if ring(c) < 2 || !trap(up) || trap(c) {
				continue
			}
			side := W
			if d := c - up; d == W || d == -W {
				side = 1
			}
			try(c, 0)
			try(c+side, 15)
			try(c-side, 15)
		}
		for y := H/2 - 2; y <= H/2+1 && best == 0; y++ {
			for x := W/2 - 2; x <= W/2+1; x++ {
				if c := C(x, y); ring(c) == 1 {
					try(c, 0)
				}
			}
		}
	case KParcel:
		for i, c := range w.Route {
			if r := ring(c); r < 6 {
				continue
			}
			extra := 40.0
			for j := 1; j <= 2; j++ {
				if i >= j && (trap(w.Route[i-j]) || w.Map[w.Route[min(i+j, len(w.Route)-1)]] == Wood) {
					extra = 0
				}
			}
			for _, o := range near21 { // spread out, or one takes all the others with it
				if n := c + o; n >= 0 && n < NC && w.Map[n] == Parcel {
					extra += 60
				}
			}
			try(c, extra)
		}
	case KSpike:
		for _, c := range w.Route {
			try(c, 0)
		}
		for c := range NC {
			if best == 0 || ring(c) == 2 {
				try(c, 20)
			}
		}
	}
	return best
}

// post is where a bot waits for the horde.
func (b *Bot) post(p *Player) int { return C(W/2-5+(p.Idx%3)*5, H/2-2+(p.Idx/3)*5) }

func (b *Bot) fight(w *World, p *Player, in *Input) {
	if p.CarryFuse > 0 || p.Carry > 0 {
		in.Fire = b.press()
	}
	goal := b.post(p)
	if c := b.wants(w, p, 70); c >= 0 {
		goal = c
	}
	b.aim(w, goal)

	// Target: the nearest one in sight, snowmen only from a safe distance.
	var t *Zombie
	bd := math.Inf(1)
	for _, z := range w.Zombies {
		d := math.Hypot(z.X-p.X, z.Y-p.Y)
		if z.Type == Snowman && d < 22 {
			continue
		}
		see := d
		if w.TreeHP > 0 && d > 40 { // what is close to the tree goes first
			d = 40 + d/4 + math.Hypot(z.X-W*Cell/2, z.Y-H*Cell/2)
		}
		if d < bd && see < 190 && w.Clear(p, z.X, z.Y) {
			t, bd = z, d
		}
	}

	// Weigh the nine possible steps.
	best := math.Inf(-1)
	for k := range 9 {
		var mx, my float64
		if k > 0 {
			my, mx = math.Sincos(float64(k) * math.Pi / 4)
		}
		if k > 0 && !w.free(p.X+mx*3, p.Y+my*3) {
			continue
		}
		v := b.value(w, p, p.X+mx*9, p.Y+my*9, t) + b.rng.Float64()*0.02
		if here := At(p.X, p.Y); w.Map[here] != Spike { // the stakes are plain to see
			for d := 5.0; d <= 20; d += 5 {
				if w.Map[At(p.X+mx*d, p.Y+my*d)] == Spike {
					v -= b.Policy.Hazard * 1.5
					break
				}
			}
		}
		if v > best {
			best = v
			in.MX, in.MY = mx, my
		}
	}
	if t == nil || in.Fire {
		in.Wipe = p.Face > 0.5 && w.Tick/2%20 == 0
		return
	}
	ax, ay := t.X-p.X, t.Y-p.Y
	ad := math.Hypot(ax, ay)
	near := ad
	if b.Tricks {
		b.stunts(w, p, near, in)
	}
	in.Ho = in.Ho || p.Fury >= 100 && near < 45 && w.Tick/2%5 == 0
	patient := b.Tricks
	if b.Tricks {
		if x, y, ok := b.parcelAmong(w, p); ok {
			patient = false
			ax, ay = x-p.X, y-p.Y
			ad = math.Hypot(ax, ay)
		}
	}
	s, c := math.Sincos(b.drift)
	in.AX, in.AY = ax*c-ay*s, ax*s+ay*c
	if b.Lane {
		for _, q := range w.Players {
			if q == p || q.Dead {
				continue
			}
			along := ((q.X-p.X)*ax + (q.Y-p.Y)*ay) / ad
			if along > 0 && along < gunRange && math.Hypot(q.X-p.X-ax/ad*along, q.Y-p.Y-ay/ad*along) < 9+along*(0.06+b.AimErr*0.6) {
				return
			}
		}
	}
	reach := [4]float64{150, 55, 60, 170}[p.Weapon]
	if in.Fire = false; w.Tick/2%12 == p.Idx { // the right tool for the distance
		special := p.Ammo[1]+p.Ammo[2]+p.Ammo[3] > 0
		in.Next = p.Weapon != WGun && ad > reach*1.3 || p.Weapon == WGun && special && ad < 50
	}
	in.Fire = ad < reach && !(patient && b.spoils(w, p, math.Atan2(in.AY, in.AX))) && !(b.Tricks && p.Weapon == WGun && p.Heat > 85)
	if p.Grenades > 0 && w.Tick/2%15 == p.Idx*2 {
		ts, tc := math.Sincos(p.Aim)
		gx, gy := p.X+tc*68, p.Y+ts*68
		n, friends := 0, 0
		for _, z := range w.Zombies {
			if math.Hypot(z.X-gx, z.Y-gy) < 22 {
				n++
			}
		}
		for _, q := range w.Players {
			if !q.Dead && math.Hypot(q.X-gx, q.Y-gy) < 34 {
				friends++
			}
		}
		in.Grenade = n >= 3 && (friends == 0 || !b.Lane)
	}
}

// stunts are the moves of an experienced Santa.
func (b *Bot) stunts(w *World, p *Player, near float64, in *Input) {
	if w.Tick/2%8 != p.Idx {
		in.Kneel = near > 60 && b.goal == At(p.X, p.Y)
		return
	}
	close := 0
	for _, z := range w.Zombies {
		if math.Hypot(z.X-p.X, z.Y-p.Y) < 15 {
			close++
		}
	}
	in.Shove = close > 0
	in.Dash = close > 1 && p.HP < 60 || p.Burn > 30
	in.Wipe = p.Face > 0.6 && near > 60
	in.Ho = w.TreeHurt > 0 && p.HP > 70 && w.TreeHP*2 < w.TreeMax
}

// parcelAmong finds a parcel worth shooting: monsters around it, no Santas.
func (b *Bot) parcelAmong(w *World, p *Player) (x, y float64, ok bool) {
	most := 4
	for c, t := range w.Map {
		if t != Parcel {
			continue
		}
		px, py := XY(c)
		d := math.Hypot(px-p.X, py-p.Y)
		if d > 150 || d < 40 || !w.Sees(p.X, p.Y, px-(px-p.X)/d*8, py-(py-p.Y)/d*8) {
			continue
		}
		n := 0
		for _, z := range w.Zombies {
			if math.Hypot(z.X-px, z.Y-py) < 22 {
				n++
			}
		}
		for _, q := range w.Players {
			if !q.Dead && math.Hypot(q.X-px, q.Y-py) < 36 {
				n = 0
			}
		}
		if n > most {
			most, x, y, ok = n, px, py, true
		}
	}
	return
}

// spoils tells whether a shot in direction a would waste a parcel: one nobody has found yet, or one
// where the party is not complete.
func (b *Bot) spoils(w *World, p *Player, a float64) bool {
	s, c := math.Sincos(a)
	for d := 6.0; d < gunRange; d += 4 {
		n := At(p.X+c*d, p.Y+s*d)
		if t := w.Map[n]; t == Parcel {
			return w.Unwrapping(n) < 0.8
		} else if t >= Solid && t != Wood || w.Occ[n] != nil {
			return false // that one will take the bullet
		}
	}
	return false
}

func (b *Bot) value(w *World, p *Player, x, y float64, t *Zombie) (v float64) {
	c := At(x, y)
	if w.Map[c] >= Solid {
		return math.Inf(-1)
	}
	for _, z := range w.Zombies {
		if d := math.Hypot(z.X-x, z.Y-y); d < 60 {
			k := math.Exp(-d / 13)
			if z.Type == Boss {
				k = 3 * math.Exp(-d/22)
			} else if z.Type == Troll {
				k *= 1.5
			}
			v -= b.Policy.Threat * k
		}
	}
	h := 0.0
	if w.Map[c] == Spike {
		h++
	} else if w.Map[c] == Pit || w.Map[c] == Water {
		h += 0.25
	}
	if w.hot(c) > 0 {
		h++
	}
	blast := func(bx, by float64) {
		if d := math.Hypot(bx-x, by-y); d < 32 {
			h += 1 - d/40
		}
	}
	for _, o := range w.Bundles {
		if o.Fuse > 0 {
			blast(o.X, o.Y)
		}
	}
	for _, g := range w.Grenades {
		blast(g.X, g.Y)
	}
	for _, s := range w.Spawners[:w.NSpawners] {
		sx, sy := XY(s)
		if math.Hypot(sx-x, sy-y) < 40 {
			h++
		}
	}
	v -= b.Policy.Hazard * h
	for _, q := range w.Players {
		if d := math.Hypot(q.X-x, q.Y-y); q != p && !q.Dead && d < 20 {
			v -= b.Policy.Crowd * (1 - d/20)
		}
	}
	if t != nil {
		if d := math.Hypot(t.X-x, t.Y-y); d > 28 && d < 110 {
			v += b.Policy.Range * 0.3
		}
	}
	v -= b.Policy.Goal * math.Min(60, float64(b.field[c])) * 0.05
	room := 0
	for _, o := range near21[1:9] {
		if n := c + o; n >= 0 && n < NC && w.Map[n] < Solid {
			room++
		}
	}
	return v + b.Policy.Room*float64(room)/8
}

// Idle is how many ticks of daylight the bot had nothing to do.
func (b *Bot) Idle() int { return b.idle }
