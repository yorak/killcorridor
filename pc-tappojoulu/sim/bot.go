package sim

import (
	"math"
	"math/rand/v2"
	"slices"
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
	Style  Style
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
	if kind == KPresent {
		return false // not to be carried
	}
	return p&[3]Plan{KWood: Walls, KSpike: Pits, KParcel: Mines}[kind] > 0
}

// The players of the self-play trials, from worst to best.
var (
	Novice  = Skill{"novice", 24, 0.26, false, false, false, Policy{0.7, 0.5, 0.1, 0.3, 0.5, 0.1}, All, Castle}
	Regular = Skill{"regular", 15, 0.13, true, true, false, Policy{1.4, 2, 0.5, 0.6, 0.6, 0.3}, All, Castle}
	Veteran = Skill{"veteran", 9, 0.06, true, true, true, Policy{2, 4, 0.8, 1, 0.6, 0.5}, All, Castle}
	Skills  = []Skill{Novice, Regular, Veteran}
)

// Bot plays one Santa for the demo mode and the self-play trials.
type Bot struct {
	Skill
	rng   *rand.Rand
	laden bool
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
	plan  Field
	lane  []int // the killing ground: corridor and traps on the horde's ways
	mouth int   // where to shoot into it from
	tired int   // tick until which it carries nothing
	gap   int   // the way in we leave open, and the direction out of it
	out   int
	line  []int // where the long wall goes, the holes in it, and where to stand behind it
	holes []hole
	nest  int
	day   int      // for which day that was planned
	prey  int      // cell of the last target
	vain  int      // how long it has had a target and no shot
	dry   [NC]bool // where one can go without breaking anything
	idle  int      // ticks of the day without anything to do
}

func NewBot(s Skill, seed uint64) *Bot {
	return &Bot{Skill: s, rng: rand.New(rand.NewPCG(seed, 77))}
}

// aim refreshes the route map to goal. At night nothing can be dug, so walls are walls.
func (b *Bot) aim(w *World, goal int) {
	if b.age--; b.goal != goal || b.age <= 0 || b.laden != w.laden {
		b.goal, b.age, b.laden = goal, 15, w.laden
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
	if w.Map[n] == Rock && w.Phase == Day && (p.Carry == 0 || p.HasShovel()) { // up and over
		in.MX, in.MY = x-p.X, y-p.Y
		return false
	}
	if w.Map[n] >= Solid && p.Carry > 0 && !p.HasShovel() { // walled in: look for another place
		b.spot, b.tired = -1, w.Tick+4*TPS
		return false
	}
	if w.Map[n] >= Solid {
		if w.Map[n] == Wood && !p.HasShovel() { // it can be used again
			in.Use = w.Phase == Day && b.press()
		} else {
			in.Fire = w.Phase == Day
		}
		in.AX, in.AY = x-p.X, y-p.Y
		return false
	}
	in.MX, in.MY = x-p.X, y-p.Y
	if b.Smart && w.Map[n] == Spike { // over our own stakes in one leap
		wait := p.dashCD > 0 || w.Tick/2%8 > 5
		if wait {
			in.MX, in.MY = 0, 0
		}
		in.Dash = !wait
	}
	return false
}

// errand fetches the mecha when it is time for it, and swaps weapons.
func (b *Bot) errand(w *World, p *Player, in *Input) bool {
	if !w.Armed() || p.Riding {
		return false
	}
	if d, _ := w.Swap(p); d != nil && b.fancies(p, d) {
		in.Use = b.press()
		return true
	}
	if w.Phase != Night && w.T > 6*TPS || w.ToSpawn+len(w.Zombies) < 4 {
		return false
	}
	for _, m := range w.Mechas {
		d := math.Hypot(m.X-p.X, m.Y-p.Y)
		if m.Pilot >= 0 || m.Z > 0 || m.Doom > 0 || m.Empty() || d > 130 {
			continue
		}
		first := true // the closest one gets it
		for _, q := range w.Players {
			if e := math.Hypot(m.X-q.X, m.Y-q.Y); q != p && !q.Dead && !q.Riding && e < d {
				first = false
			}
		}
		if !first {
			continue
		}
		if w.MechaNear(p) == m {
			in.Kneel = b.press()
			return true
		}
		c := w.openNear(m.cell, func(c int) bool { return w.Map[c] < Solid && !trap(w, c) })
		b.aim(w, c)
		b.walkTo(w, p, c, in)
		return true
	}
	return false
}

func (b *Bot) press() bool { b.tap = !b.tap; return b.tap }

// Think returns the bot's input for the next tick. It makes up its mind every other tick.
func (b *Bot) Think(w *World, p *Player) Input {
	if (w.Tick+p.Idx)%2 == 0 || b.was != w.Phase {
		if w.Phase == Night && (b.was != Night || w.Tick/2%300 == p.Idx*7) {
			b.mouth = b.stand(w, p)
		} else if w.Tick/2%30 == p.Idx && b.Smart {
			b.lane = b.lane[:0]
			for i := 0; b.gap > 0 && i < corridor+5; i++ {
				if c := b.axis(i); w.Map[c] < Solid {
					b.lane = append(b.lane, c)
				}
			}
			for _, c := range w.Route {
				if r := ring(c); b.gap == 0 && r > 2 && r < 14 && trap(w, c) {
					b.lane = append(b.lane, c)
				}
			}
		}
		b.was = w.Phase
		b.mind = Input{Assist: 0.12}
		switch {
		case p.Dead:
			b.haunt(w, p, &b.mind)
		case p.Riding && w.Phase == Day && len(w.Zombies) == 0: // there is work to do, and fuel to save
			b.mind.Kneel = b.press()
		case b.errand(w, p, &b.mind):
		case w.Phase == Day && len(w.Zombies) == 0:
			b.build(w, p, &b.mind)
		default:
			b.drift += -b.drift*0.08 + b.rng.NormFloat64()*b.AimErr*0.4
			b.fight(w, p, &b.mind)
			if p.Riding {
				break
			}
			if w.Dry(p) || b.Tricks && b.prey == 0 && p.In(Guns).M*2 < Magazine[p.Gun()] {
				b.mind.Reload = w.Tick/2%(5+b.React) == 0
			}
		}
	}
	if p.Dead || w.Phase == Day && len(w.Zombies) == 0 {
		in := b.mind
		if !p.Dead {
			if do := w.Offer(p); in.Use && p.last.Use && do != p.deed {
				in.Use = false // let go first
			}
			if do := w.Digs(p); in.Fire && p.digging && do != p.dug {
				in.Fire = false
			}
		}
		b.queue = b.queue[:0]
		return in
	}
	b.queue = append(b.queue, b.mind)
	if len(b.queue) <= b.React {
		return Input{}
	}
	in := b.queue[0]
	b.queue = append(b.queue[:0], b.queue[1:]...)
	in.Kneel = in.Kneel && !p.Riding // it has made up its mind before it got in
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
	w.laden = p.Carry > 0 && !p.HasShovel()
	if b.Smart && b.Style == Castle && b.Plan&Walls > 0 && (b.day != w.NightNo+1 || b.gap == 0) && len(w.Ways) > 0 {
		b.day = w.NightNo + 1
		b.chooseGap(w)
	}
	if b.Smart && b.Style == Line && b.day != w.NightNo+1 && len(w.Ways) > 0 {
		b.day, b.nest = w.NightNo+1, 0
		b.chooseLine(w)
	}
	defer func() { w.laden = false }()
	if p.CarryFuse > 0 {
		in.Fire = b.press()
		return
	}
	if p.Burn > 0 || w.hot(At(p.X, p.Y)) > 0 {
		b.walkTo(w, p, b.post(p), in)
		return
	}
	if p.Carry > 0 && !p.HasShovel() && w.Tick >= b.tired {
		k := uint8(p.Carry - 1)
		if k == KWood && w.TreeHP*20 < w.TreeMax*19 && (b.Style != Line || !b.gappy(w, p)) && b.mend(w, p, in) {
			return
		}
		if b.spot <= 0 || !w.CanPlace(k, b.spot) {
			b.flood(w, At(p.X, p.Y))
			b.spot = b.pick(w, p, k)
		}
		if k == KSpike && b.gap > 0 && b.spot > 0 { // the outermost first, then backwards to safety
			for i := len(b.killers(w)) - 1; i >= 0; i-- {
				if c := b.axis(i); w.CanPlace(k, c) || w.Map[c] == Pit && w.pbox[c] > 0 {
					b.spot = c
					if from := b.axis(i - 1); At(p.X, p.Y) != from && w.Map[from] < Solid {
						b.walkTo(w, p, from, in)
						return
					}
					break
				}
			}
		}
		if b.spot <= 0 {
			b.rid(w, p, in)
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
	if w.Tick < b.tired {
		b.rid(w, p, in)
		return
	}
	b.chores(w, p, in)
}

// rid gets rid of what p carries and has no place for: back into the sleigh, or down right here.
func (b *Bot) rid(w *World, p *Player, in *Input) {
	if w.Offer(p) == DoReturn || w.Offer(p) == DoPlace && w.Tick%240 > 200 {
		in.Use = b.press()
		return
	}
	c := At(SleighX, SleighY-5)
	if b.flood(w, At(p.X, p.Y)); b.dry[c] {
		b.walkTo(w, p, c, in)
		return
	}
	in.AY, in.AX = math.Sincos(float64(w.Tick/20) * math.Pi / 4) // turn round until there is room
}

// chores is what an empty-handed bot does with the stage of the day.
func (b *Bot) chores(w *World, p *Player, in *Input) {
	sleigh := func() {
		at, bd := At(SleighX, SleighY), math.Inf(1)
		for i := range w.Bays() {
			x, y, kind := w.Bay(i)
			if d := math.Abs(x-p.X) + math.Abs(float64(i-p.Idx)); kind >= 0 && d < bd {
				at, bd = At(x, y), d
			}
		}
		b.walkTo(w, p, at, in)
		if d := w.Offer(p); d == DoShovel || d == DoLoad {
			in.MX, in.MY = 0, 0
			in.Use = b.press()
		}
	}
	if !p.HasShovel() && w.Stage == StageDig && b.Plan&Pits > 0 {
		sleigh()
		return
	}
	switch k := w.Stage.Goods(); {
	case w.Stage == StageDig:
		if b.Plan&Pits > 0 && (b.scrape(w, p, in) || b.dig(w, p, in)) {
			return
		}
	case w.Stage == StageGifts:
		if b.collect(w, p, in) {
			return
		}
		if w.Stock > 0 {
			b.walkTo(w, p, b.post(p), in)
			return
		}
		h := b.home(w, p)
		if c := b.lair(w, p); c > 0 {
			h = c
		}
		if h > 0 {
			b.walkTo(w, p, h, in)
			in.Ready = At(p.X, p.Y) == h && !p.Ready && w.Tick/2%15 == 0
			return
		}
	case b.Plan.uses(uint8(k)):
		for _, l := range w.Bundles { // somebody dropped it
			if int(l.Kind) == k && l.Z == 0 && l.Fuse == 0 && math.Hypot(l.X-p.X, l.Y-p.Y) < 90 && b.needed(w, p, uint8(k)) {
				if b.walkTo(w, p, At(l.X, l.Y), in) || w.looseNear(p) != nil {
					in.Use = b.press()
				}
				return
			}
		}
		if w.Stock > 0 && b.needed(w, p, uint8(k)) {
			sleigh()
			return
		}
	}
	b.idle += 2
	in.Ready = !p.Ready && w.Sleigh.Parked && w.Tick/2%15 == 0
	b.walkTo(w, p, b.post(p), in)
}

// needed tells whether there is still a place for a piece of kind k that nobody is bringing one for.
func (b *Bot) needed(w *World, p *Player, k uint8) bool {
	if k != KSpike {
		b.flood(w, At(SleighX, SleighY))
		return b.pick(w, p, k) > 0 || b.Style == Line && k == KWood && w.TreeHP*20 < w.TreeMax*19
	}
	n := 0
	for c, t := range w.Map {
		if t == Pit && (ring(c) < 14 || b.Style == Ambush || b.Style == Line) && (b.gap == 0 || slices.Contains(b.killers(w), c)) {
			n++
		}
	}
	for _, q := range w.Players {
		if !q.Dead && q.Carry == int(k)+1 {
			n -= q.CarryN
		}
	}
	return n > 0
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

// dig opens pits on the horde's route, where spikes can go.
func (b *Bot) dig(w *World, p *Player, in *Input) bool {
	pits := 0
	for c, t := range w.Map {
		if t == Pit && (ring(c) < 14 || b.Style == Ambush || b.Style == Line) {
			pits++
		}
	}
	if pits > 4+3*len(w.Players) || len(w.Route) == 0 {
		return false
	}
	if b.spot <= 0 || trap(w, b.spot) || !w.CanDig(b.spot) || w.berthed(b.spot) || w.Map[b.spot] == Wood || w.Map[b.spot] == Parcel {
		b.spot = -1
		bd := math.Inf(1)
		for _, c := range b.killers(w) { // in the corridor
			x, y := XY(c)
			if d := math.Hypot(x-p.X, y-p.Y); d < bd && (w.Map[c] == Snow || w.Map[c] == Rubble || w.Map[c] == Tree) && w.CanDig(c) && !w.berthed(c) {
				b.spot, bd = c, d
			}
		}
		for i, c := range b.trenches(w) {
			x, y := XY(c)
			if d := math.Hypot(x-p.X, y-p.Y) + float64(i)*6; d < bd && w.Map[c] != Ice && !trap(w, c) && w.Map[c] < Solid && w.CanDig(c) && !w.berthed(c) && w.pbox[c] == 0 {
				b.spot, bd = c, d
			}
		}
		for i, c := range w.Route {
			if b.spot > 0 || b.gap > 0 || b.Style != Castle || ring(c) > 13 {
				continue
			}
			if (i/2+p.Idx)%3 != 0 || w.Map[c] != Snow && w.Map[c] != Rubble || w.pbox[c] > 0 || w.berthed(c) {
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
		if b.spot <= 0 || !w.CanDig(b.spot) || w.berthed(b.spot) {
			b.spot = -1
			return false
		}
	}
	x, y := XY(b.spot)
	if d := math.Hypot(x-p.X, y-p.Y); d < 12 && d > 5 {
		in.AX, in.AY = x-p.X, y-p.Y
		in.Fire = true
	} else if d <= 5 {
		in.MX = 1
	} else {
		b.walkTo(w, p, b.spot, in)
	}
	return true
}

// scrape hacks last night's bodies off the spikes that can be reached.
func (b *Bot) scrape(w *World, p *Player, in *Input) bool {
	at, from, bd := 0, 0, math.Inf(1)
	flooded := false
	for c := range w.Map {
		if w.Map[c] != Spike || !w.gory(c) || !w.CanDig(c) {
			continue
		}
		if !flooded {
			b.flood(w, At(p.X, p.Y))
			flooded = true
		}
		for _, o := range nb4 {
			x, y := XY(c + o)
			if d := math.Hypot(x-p.X, y-p.Y); d < bd && b.dry[c+o] && !trap(w, c+o) {
				at, from, bd = c, c+o, d
			}
		}
	}
	if at == 0 {
		return false
	}
	if At(p.X, p.Y) != from {
		b.walkTo(w, p, from, in)
		return true
	}
	x, y := XY(at)
	in.AX, in.AY = x-p.X, y-p.Y
	in.Fire = p.Target() == at && w.Tick%40 > 2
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
		if k == PickNone || k == PickBaubles && p.Grenades > 7 {
			continue
		}
		x, y := XY(c)
		if d := math.Hypot(x-p.X, y-p.Y); d < reach {
			best, reach = c, d
		}
	}
	for _, d := range w.Drops {
		if l := math.Hypot(d.X-p.X, d.Y-p.Y); l < reach && b.fancies(p, d) {
			best, reach = At(d.X, d.Y), l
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
		if d := math.Hypot(x-p.X, y-p.Y) + extra; d < bd && w.CanPlace(k, c) && b.within(c) {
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
	if b.Style != Castle && b.Smart {
		switch k {
		case KWood:
			for i, c := range b.fence(w) {
				try(c, float64(i)*4)
			}
			return best
		case KSpike:
			for c, t := range w.Map {
				if t == Pit {
					try(c, 0)
				}
			}
			return best
		}
	}
	switch k {
	case KWood:
		if w.Rules.CrateCost >= 8 {
			best = b.brick(w, p)
		} else { // they chew: a plug right behind the spikes, so that the queue has to wait in them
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
		}
		if b.gap > 0 && best == 0 { // the square is closed: a second layer, but never into the mouth
			for c := range w.Map {
				if ring(c) == ring(b.gap)+1 && apart(c, b.axis(1)) > 1 {
					try(c, 0)
				}
			}
		}
		for y := H/2 - 2; y <= H/2+1 && best == 0 && b.gap == 0; y++ {
			for x := W/2 - 2; x <= W/2+1; x++ {
				if c := C(x, y); ring(c) == 1 {
					try(c, 0)
				}
			}
		}
	case KParcel:
		if w.Rules.Spruces > 0 {
			for c, t := range w.Map {
				if t != Tree && t != Rock || ring(c) < 6 {
					continue
				}
				near := 99
				for _, o := range w.Route {
					near = min(near, apart(c, o))
				}
				if near < int(w.Rules.Glow) {
					if b.gap > 0 { // where they queue
						near += apart(c, b.axis(corridor+2))
					}
					far := 0
					for i, h := range b.holes {
						if d := apart(c, h.c+3*h.out); i == 0 || d < far {
							far = d
						}
					}
					near += far
					try(c, float64(near)*4)
				}
			}
			return best
		}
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
		for _, c := range b.killers(w) {
			try(c, -60)
		}
		if best > 0 {
			return best
		}
		for _, c := range w.Route {
			if ring(c) < 14 {
				try(c, 0)
			}
		}
		for c := range NC {
			if ring(c) == 2 {
				try(c, 20)
			}
		}
	}
	return best
}

// post is where a bot waits for the horde.
// home is a place behind the gap to wait in, 0 without a corridor.
func (b *Bot) home(w *World, p *Player) int {
	if b.gap == 0 {
		return 0
	}
	c := b.axis(-2) + sides(b.out)[0]*[6]int{0, 2, -2, 1, -1, 3}[p.Idx%6]
	if w.Map[c] >= Solid || trap(w, c) {
		return 0
	}
	return c
}

func (b *Bot) post(p *Player) int { return C(W/2-5+(p.Idx%3)*5, H/2-2+(p.Idx/3)*5) }

func (b *Bot) fight(w *World, p *Player, in *Input) {
	defer func() { // no shot for a while: go and find one
		if in.Fire || b.prey == 0 {
			b.vain = max(0, b.vain-6)
		} else {
			b.vain = min(b.vain+1, 90)
		}
	}()
	if p.CarryFuse > 0 || p.Carry > 0 {
		in.Fire = b.press()
	}
	goal := b.post(p)
	if c := b.home(w, p); c > 0 {
		goal = c
	}
	if b.mouth > 0 && w.Map[b.mouth] < Solid {
		goal = b.mouth
	}
	if c := b.lair(w, p); c > 0 {
		goal = c
	}
	if c := b.wants(w, p, 70); c >= 0 && !p.Riding {
		goal = c
	}
	hunt := b.vain > 25 && b.prey > 0 &&
		(b.gap == 0 && b.Style != Hedgehog && b.Style != Line || ring(b.prey) < ring(b.gap) || w.ToSpawn == 0 && len(w.Zombies) < 4) // else let them come
	if hunt {
		goal = b.prey
	}
	b.aim(w, goal)
	b.prey = 0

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
		if b.Smart && see > 20 && z.gnaw <= w.Tick && !w.Sees(p.X, p.Y, z.X, z.Y) { // behind our own wall: let it come round
			d += 120
		}
		if d < bd && see < 190 && w.Clear(p, z.X, z.Y) {
			t, bd = z, d
		}
	}

	if t != nil {
		b.prey = t.Cell
	} else if w.ToSpawn == 0 && len(w.Zombies) > 0 && len(w.Zombies) < 4 { // go and look for the last ones
		b.prey = w.Zombies[0].Cell
	}
	if hunt && (t == nil || math.Hypot(t.X-p.X, t.Y-p.Y) > 30) {
		b.walkTo(w, p, goal, in)
	}
	push := in.MX != 0 || in.MY != 0

	// Weigh the nine possible steps.
	best := math.Inf(-1)
	for k := range 9 {
		if push {
			break
		}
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
	if b.Tricks && !p.Riding {
		b.stunts(w, p, near, in)
	}
	in.Rage = !p.Riding && p.Fury >= 100 && near < 45 && w.Tick/2%5 == 0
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
	if p.Riding { // no need to be picky in there
		in.Fire, in.Alt = ad < 150, near < 26
		if m := w.Ride(p); m != nil && m.Heat == 0 {
			n := 0
			for _, z := range w.Zombies {
				if math.Hypot(z.X-p.X, z.Y-p.Y) < 120 {
					n += 1 + 6*bit(z.Type == Boss)
				}
			}
			in.Use = n >= 6 && b.press()
		}
		return
	}
	if b.Smart && ad > 20 && t.gnaw <= w.Tick && patient && !w.Sees(p.X, p.Y, t.X, t.Y) && p.Gun() != WNailer {
		return // no holes in our own wall
	}
	if w.Tick/2%12 == p.Idx && b.bestGun(p, ad) != p.Gun() { // tap on until it comes up
		in.Next = true
	}
	if b.Smart && blasts(p.Gun()) && (ad < tooClose || !w.Sees(p.X, p.Y, t.X, t.Y)) {
		return // that would be our own wall, or our own beard
	}
	reach := gunReach[p.Gun()]
	in.Fire = ad < reach && !p.fireLock && !(patient && b.spoils(w, p, math.Atan2(in.AY, in.AX))) && !(b.Tricks && p.Gun() <= WRifle && p.Heat > 85)
	b.handy(w, p, near, in)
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
		in.Grenade = n >= 3 && (friends == 0 || !b.Lane) && (!b.Smart || w.Sees(p.X, p.Y, gx, gy))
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
	in.Dash = close > 0 || p.Burn > 30
	if close > 0 && p.HP >= 60 { // into them, else away
		for _, z := range w.Zombies {
			if d := math.Hypot(z.X-p.X, z.Y-p.Y); d < 15 && d > 0 {
				in.MX, in.MY = (z.X-p.X)/d, (z.Y-p.Y)/d
			}
		}
	}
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
	threat, crowd, see := 0.0, 0.0, 0.0
	for _, z := range w.Zombies {
		if d := math.Hypot(z.X-x, z.Y-y); d < 60 {
			k := math.Exp(-d / 13)
			if z.Type == Boss {
				k = 3 * math.Exp(-d/22)
			} else if z.Type == Troll {
				k *= 1.5
			}
			threat += k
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
	h += w.underHoof(x, y)
	v -= b.Policy.Hazard * h
	for _, q := range w.Players {
		if d := math.Hypot(q.X-x, q.Y-y); q != p && !q.Dead && d < 20 {
			crowd += 1 - d/20
		}
	}
	if t != nil {
		if d := math.Hypot(t.X-x, t.Y-y); d > 28 && d < 110 {
			see = 1
		}
	}
	far := math.Min(60, float64(b.field[c])) * 0.05
	room := 0
	for _, o := range near21[1:9] {
		if n := c + o; n >= 0 && n < NC && w.Map[n] < Solid {
			room++
		}
	}
	free := float64(room) / 8
	v -= b.Policy.Threat*threat + b.Policy.Crowd*crowd + b.Policy.Goal*far - b.Policy.Range*0.3*see - b.Policy.Room*free
	return v
}

// Idle is how many ticks of daylight the bot had nothing to do.
func (b *Bot) Idle() int { return b.idle }

// how far bots shoot with each gun, and how much they like each weapon
var (
	gunReach = [NWeapons]float64{140, 150, 75, 55, 170, 115, 50, 85, 140, 110, 160, 140, 95, 130}
	taste    = [NWeapons]int{WPistol: 0, WRifle: 3, WShotgun: 3, WFlamer: 3, WRocket: 3, WNailer: 2, WFreezer: 2,
		WLights: 4, WMinigun: 4,
		WSaws: 5, WRail: 6, WOven: 7, WGlobe: 7, WBfg: 8, TBite: 0, TBaubles: 2, TSock: 2, TChainsaw: 4, THammer: 1, TBlower: 1, TSabre: 5}
)

// blasts tells whether gun k is no good close by: nearer than tooClose it would be the end of one's own beard.
func blasts(k int) bool { return k == WRocket || k == WGlobe || k == WBfg }

const tooClose = 42

// bestGun is the right tool for the distance; the one in hand if there is no better.
func (b *Bot) bestGun(p *Player, dist float64) int {
	worth := func(k int) float64 {
		if b.Smart && blasts(k) && dist < tooClose {
			return -2
		}
		if dist < gunReach[k] {
			return float64(taste[k])
		}
		return gunReach[k]/1000 - 1
	}
	best := p.Gun()
	for _, it := range p.Slots[Guns] {
		if it.K >= 0 && worth(it.K) > worth(best) {
			best = it.K
		}
	}
	return best
}

// fancies tells whether d is worth a walk.
func (b *Bot) fancies(p *Player, d *Drop) bool {
	if d.K < 0 {
		return true
	}
	if it := p.slot(d.K); it != nil {
		return it.N > 0 && it.N < weaponAmmo[d.K]
	}
	old := p.Slots[hand(d.K)][1].K
	return old < 0 || taste[d.K] > taste[old]
}

// handy is what to do with the left hand when they come close.
func (b *Bot) handy(w *World, p *Player, near float64, in *Input) {
	reach := [NWeapons]float64{TBite: 13, TSock: 17, TChainsaw: 15, THammer: 16, TBlower: 34, TSabre: 20}[p.Tool()]
	if near < 30 && p.Tool() == TBite && p.Next(Tools) >= 0 && w.Tick/2%12 == p.Idx {
		in.Next2 = true
	}
	if near > reach {
		return
	}
	s, c := math.Sincos(p.Aim)
	for _, q := range w.Players {
		if dx, dy := q.X-p.X, q.Y-p.Y; b.Lane && q != p && !q.Dead && math.Hypot(dx, dy) < 18 && dx*c+dy*s > 0 {
			return
		}
	}
	in.Alt = true
}

// The kill corridor. A good player picks one gap in a square around the tree, closes the other places
// where the horde would cross the square, crate by crate, and makes the gap a short corridor with
// spiked pits in it. The horde goes round a pit in the open; between two walls it cannot.

const corridor = 4 // cells of it, the gap being the innermost

// chooseGap finds the cell of the square that is cheapest to turn into the only way in.
func (b *Bot) chooseGap(w *World) {
	if b.gap > 0 { // yesterday's still stands
		n := 0
		for i := range corridor {
			for _, s := range sides(b.out) {
				if w.Map[b.axis(i)+s] >= Solid {
					n++
				}
			}
		}
		if n >= corridor {
			return
		}
	}
	b.gap, b.out = 0, 0
	best := math.Inf(1)
	for r := 4; r <= 5; r++ {
		var cross []int
		for _, way := range w.Ways {
			if c := crossing(way, r); c > 0 {
				cross = append(cross, c)
			}
		}
		if len(cross) == 0 {
			continue
		}
		wet, wood := 0.0, 0.0
		for c, t := range w.Map {
			if ring(c) == r {
				if t == Water || t == Ice {
					wet++
				} else if t == Wood {
					wood++
				}
			}
		}
		for c := range w.Map {
			if ring(c) != r {
				continue
			}
			x, y := c%W, c/W
			out := 0
			switch {
			case y > H/2-3 && y < H/2+2 && x < W/2:
				out = -1
			case y > H/2-3 && y < H/2+2:
				out = 1
			case x > W/2-4 && x < W/2+3 && y < H/2:
				out = -W
			case x > W/2-4 && x < W/2+3:
				out = W
			default:
				continue // too close to a corner
			}
			v := wet - wood*0.7
			if out == W { // the sleigh is in the way there
				v += 8
			}
			for i := -1; i < corridor+2; i++ {
				switch t := w.Map[c+out*(i-1)]; {
				case t == Pit || t == Spike:
					v -= 5
				case t == Water || t == Border || t == Rock && i < corridor:
					v += 50
				case t >= Solid:
					v += 4
				}
			}
			for _, o := range cross {
				v += float64(apart(o, c)) / float64(len(cross)) * 1.5
			}
			for i := range corridor {
				for _, s := range sides(out) {
					if w.Map[c+out*i+s] >= Solid {
						v -= 1.5
					}
				}
			}
			if v < best {
				best, b.gap, b.out = v, c, out
			}
		}
	}
}

func sides(out int) [2]int {
	if out == W || out == -W {
		return [2]int{1, -1}
	}
	return [2]int{W, -W}
}

// crossing is where a way comes into the square of radius r for the last time, or 0.
func crossing(way []int, r int) int {
	for i := len(way) - 1; i >= 0; i-- {
		if ring(way[i]) == r {
			for i > 0 && ring(way[i-1]) == r {
				i--
			}
			return way[i]
		}
	}
	return 0
}

// axis is the i-th cell of the corridor, from the gap outwards.
func (b *Bot) axis(i int) int { return b.gap + b.out*i }

// killers are the cells of the corridor to dig and stake: no more than one can leap over.
func (b *Bot) killers(w *World) (cs []int) {
	for i := 0; b.gap > 0 && i < corridor-1; i++ {
		cs = append(cs, b.axis(i))
	}
	return
}

// brick is where the next crate goes: across a way that misses the gap, else along the corridor.
func (b *Bot) brick(w *World, p *Player) int {
	if b.gap == 0 {
		return 0
	}
	best, bd := 0, math.Inf(1)
	try := func(c int, extra float64) bool {
		if !w.CanPlace(KWood, c) || !b.within(c) {
			return false
		}
		x, y := XY(c)
		if d := math.Hypot(x-p.X, y-p.Y) + extra; d < bd {
			best, bd = c, d
		}
		return true
	}
	keep := map[int]bool{}
	for i := -2; i < corridor+9; i++ { // the mouth has to stay open
		keep[b.axis(i)] = true
	}
	r := ring(b.gap)
	plug := func(c int, extra float64) bool { // c, or the cells inside of it where no crate can stand
		if t := w.Map[c]; t == Water || t == Ice || trap(w, c) || t == Spawn {
			for _, o := range nb4 {
				if n := c + o; ring(n) == r-1 && !keep[n] && w.Map[n] < Solid {
					return try(n, extra)
				}
			}
			return false
		}
		return !keep[c] && try(c, extra)
	}
	for i := range corridor { // the posts of the gate first
		for _, s := range sides(b.out) {
			try(b.axis(i)+s, float64(i)*30)
		}
	}
	if best > 0 && bd < 90 {
		return best
	}
	for _, way := range w.Ways {
		if slices.Contains(way, b.gap) {
			continue
		}
		for i, c := range way {
			if ring(c) == r && (i+1 >= len(way) || ring(way[i+1]) < r) {
				plug(c, 0)
			}
		}
	}
	if best == 0 { // and the rest of the square, before the horde finds it
		for c := range w.Map {
			if x, y := c%W, c/W; ring(c) == r && w.Map[c] < Solid && min(max(W/2-1-x, x-W/2), max(H/2-1-y, y-H/2)) < r {
				plug(c, 0)
			}
		}
	}
	for i := corridor; i < corridor+4 && best == 0; i++ { // all of them pass: make it longer
		for _, s := range sides(b.out) {
			try(b.axis(i)+s, 0)
		}
	}
	return best
}

// stand picks a place from where p sees as much of the killing ground as possible that the Santas
// before p do not cover yet.
func (b *Bot) stand(w *World, p *Player) int {
	if len(b.lane) == 0 {
		return 0
	}
	worth := make([]float64, len(b.lane))
	for i := range worth {
		worth[i] = 1
	}
	var taken []int
	for range p.Idx + 1 {
		best, bv := 0, 0.0
		for y := H/2 - 7; y < H/2+7; y++ {
			for x := W/2 - 7; x < W/2+7; x++ {
				c := C(x, y)
				if r := ring(c); r < 2 || r > 6 || b.gap > 0 && r >= ring(b.gap) || w.Map[c] >= Solid || trap(w, c) || slices.Contains(b.lane, c) {
					continue
				}
				cx, cy := XY(c)
				v := 0.0
				for i, l := range b.lane {
					lx, ly := XY(l)
					if d := math.Hypot(lx-cx, ly-cy); d > 20 && d < 130 && w.Sees(cx, cy, lx, ly) {
						v += worth[i]
					}
				}
				for _, o := range taken {
					v -= 6 / float64(1+apart(o, c))
				}
				if v > bv {
					best, bv = c, v
				}
			}
		}
		if best == 0 {
			return 0
		}
		taken = append(taken, best)
		cx, cy := XY(best)
		for i, l := range b.lane {
			if lx, ly := XY(l); w.Sees(cx, cy, lx, ly) {
				worth[i] *= 0.6
			}
		}
	}
	return taken[p.Idx]
}

func trap(w *World, c int) bool { return w.Map[c] == Pit || w.Map[c] == Spike }
