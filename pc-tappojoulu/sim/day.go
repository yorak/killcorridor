package sim

import "math"

// The day. Santa parks the sleigh by the Christmas tree. In it stands a row of the thing of the moment, as
// many as there are Santas: shovels, then palisades, spikes and lights, and before leaving the presents.
// Everybody carries one thing at a time, and nobody a weapon until the presents come out.

// Stage is what the day is about right now.
type Stage int

const (
	StageDig Stage = iota
	StageWalls
	StageSpikes
	StageLights
	StageGifts
	NStages
)

// Goods is the kind of thing the sleigh has for each stage, -1 if it is nothing to carry.
func (s Stage) Goods() int {
	switch s {
	case StageDig:
		return int(KShovel)
	case StageSpikes:
		return int(KSpike)
	case StageWalls:
		return int(KWood)
	case StageLights:
		return int(KParcel)
	}
	return -1
}

const (
	SleighX = W * Cell / 2 // where it parks
	SleighY = H*Cell/2 + 58
	reach   = 28.0 // into the sleigh, also over a wall in between

	flight   = 100 // ticks the sleigh needs to come down
	lastCall = 5 * TPS
	restock  = 50 // until the next one stands where one was taken

	bayGap    = 11.0 // between two things in the row
	fadeTicks = 80
)

// Bays is how many things stand in a row in the sleigh.
func (w *World) Bays() int { return max(1, len(w.Players)) }

// Bay is where the i-th of them stands, and what it is: -1 for nothing at the moment.
func (w *World) Bay(i int) (x, y float64, kind int) {
	s := &w.Sleigh
	x, y, kind = s.X+(float64(i)-float64(w.Bays()-1)/2)*bayGap*s.Dir, s.Y, -1
	switch {
	case s.Evil || s.gone:
	case w.Stage == StageGifts:
		if i < w.Stock {
			kind = int(KPresent)
		}
	case s.bays[i] == 0:
		kind = w.Stage.Goods()
	}
	return
}

// BayNear is the closest full bay in p's reach, or -1.
func (w *World) BayNear(p *Player) int {
	best, bd := -1, reach
	for i := range w.Bays() {
		x, y, kind := w.Bay(i)
		if d := math.Hypot((x-p.X)*1.4, y+5-p.Y); kind >= 0 && d < bd {
			best, bd = i, d
		}
	}
	return best
}

// AtSleigh tells whether p can reach into the sleigh.
func (w *World) AtSleigh(p *Player) bool {
	return w.Sleigh.Parked && math.Abs(p.X-SleighX) < float64(w.Bays())*bayGap/2+8 && math.Abs(p.Y-SleighY-5) < reach
}

// fillBays puts out the first row of what the stage has.
func (w *World) fillBays() {
	for i := range w.Sleigh.bays {
		w.Sleigh.bays[i] = 0
		if i >= w.Stock {
			w.Sleigh.bays[i] = -1
		}
	}
}

// takeFrom empties bay i. Another one takes its place, as long as there are any.
func (w *World) takeFrom(i int) {
	b := &w.Sleigh.bays
	w.Stock--
	left := w.Stock
	for k, t := range b[:w.Bays()] {
		if k != i && t >= 0 {
			left--
		}
	}
	b[i] = -1
	if left > 0 {
		b[i] = restock
	}
}

// putBack fills an empty bay, or adds to the pile under the seat.
func (w *World) putBack() {
	w.Stock++
	for i, t := range w.Sleigh.bays[:w.Bays()] {
		if t < 0 {
			w.Sleigh.bays[i] = 0
			return
		}
	}
}

// Armed tells whether the weapons are out: at night, with the presents, and earlier only if there is something
// to shoot.
func (w *World) Armed() bool { return w.Phase != Day || w.Stage == StageGifts || len(w.Zombies) > 0 }

// HasShovel tells whether p can dig.
func (p *Player) HasShovel() bool { return p.Carry == int(KShovel)+1 }

func (w *World) stageTime(s Stage) int {
	r := &w.Rules
	t := [NStages]float64{r.DigT, r.WallT, r.SpikeT, r.LightT, r.GiftT}[s]
	switch w.NightNo {
	case 0:
		t *= r.Day1
	case 1:
		t *= r.Day2
	}
	return int(t * TPS)
}

// DayLeft is how long the day still lasts if nobody hurries.
func (w *World) DayLeft() int {
	t := w.T
	for s := w.Stage + 1; s < NStages; s++ {
		t += w.stageTime(s)
	}
	return t
}

// stock is how many pieces of the goods of stage s there are in the sleigh.
func (w *World) stock(s Stage) int {
	n := len(w.Players)
	switch s {
	case StageDig:
		return n
	case StageSpikes:
		return 2 * (int(w.Rules.Spikes) + n)
	case StageWalls:
		return 4 * (int(w.Rules.Crates) + n)
	case StageLights:
		return int(w.Rules.Parcels) + n/2 + min(4, w.NightNo/2)
	case StageGifts:
		return 1 + n/2 + int(w.Rules.Presents*float64(n+1)/2)
	}
	return 0
}

func (w *World) beginDay() {
	w.Phase = Day
	w.Stage = StageDig
	w.Stock = w.stock(StageDig)
	w.T = flight + w.stageTime(StageDig)
	w.Sleigh = Sleigh{On: true, Dir: 1, X: -110, Y: SleighY}
	if w.rng.IntN(2) == 0 {
		w.Sleigh.Dir, w.Sleigh.X = -1, W*Cell+110
	}
	w.fillBays()
	w.ev(EvSleigh, w.Sleigh.X, w.Sleigh.Y, 0, 0)
}

// stow makes what p carries vanish, unless it is about to blow up.
func (w *World) stow(p *Player) {
	if p.Carry > 0 && p.CarryFuse == 0 {
		p.Carry, p.CarryN, p.Snow = 0, 0, false
		w.ev(EvFade, p.X, p.Y-8, 0, 0)
	}
}

func (w *World) updateDay() {
	w.T--
	for i, t := range w.Sleigh.bays {
		if t > 0 {
			w.Sleigh.bays[i]--
		}
	}
	if w.allReady() && (w.Stage < StageGifts || w.Stock == 0) { // the presents have to come out first
		for _, p := range w.Players {
			p.Ready = false
		}
		w.T = 0
	}
	if k := w.Stage.Goods(); w.Stage != StageDig && k >= 0 && w.T > lastCall && w.Stock == 0 && !w.around(uint8(k)) {
		w.T = lastCall
	}
	if w.Stage == StageGifts && w.Sleigh.Parked && w.Tick%22 == 0 {
		if w.Stock > 0 {
			w.Stock--
			w.hand()
		} else {
			w.Sleigh.Parked, w.Sleigh.gone = false, true
			w.ev(EvSleigh, w.Sleigh.X, w.Sleigh.Y, 0, 2)
		}
	}
	if w.T > 0 {
		return
	}
	if w.Stage == StageGifts {
		w.startNight()
		return
	}
	w.Stage++
	w.Stock, w.T = w.stock(w.Stage), w.stageTime(w.Stage)
	w.fillBays()
	if w.Stage == StageGifts && MechaNight(w.NightNo+1) && w.Rules.Presents > 0 {
		w.dropMecha()
	}
	w.Sleigh.Parked, w.Sleigh.X, w.Sleigh.Y = true, SleighX, SleighY
	for _, p := range w.Players {
		p.Ready = false // and keeps what is in hand
	}
	keep := w.Bundles[:0]
	for _, b := range w.Bundles { // one thing at a time
		if b.Fuse > 0 || b.Z > 0 || b.Kind == KShovel { // there are no more of those
			keep = append(keep, b)
		} else {
			w.ev(EvFade, b.X, b.Y, 0, 0)
		}
	}
	w.Bundles = keep
	w.say([NStages]string{StageWalls: "WALLS: LEAVE ONE WAY IN, OVER THE PITS", StageSpikes: "SPIKES GO INTO THE PITS",
		StageLights: "EXPLOSIVE LIGHTS: ON SPRUCES AND WALLS",
		StageGifts:  "OPEN THE PRESENTS"}[w.Stage], 4*TPS)
	if w.Stage == StageGifts && MechaNight(w.NightNo+1) {
		w.say("OPEN THE PRESENTS. AND THE BIG ONE IS A MECHA!", 5*TPS)
	}
	w.ev(EvStage, SleighX, SleighY, 0, int(w.Stage))
}

// around tells whether pieces of kind k are still in somebody's arms or lying about.
func (w *World) around(k uint8) bool {
	for _, p := range w.Players {
		if !p.Dead && p.Carry == int(k)+1 {
			return true
		}
	}
	for _, b := range w.Bundles {
		if b.Kind == k {
			return true
		}
	}
	return false
}

// hand tosses one big present out of the sleigh.
func (w *World) hand() {
	a := w.rng.Float64() * 2 * math.Pi
	d := 34 + w.rng.Float64()*46
	x := SleighX + (float64(min(w.Stock, w.Bays()-1))-float64(w.Bays()-1)/2)*bayGap*w.Sleigh.Dir
	w.Bundles = append(w.Bundles, &Bundle{Kind: KPresent, N: 1, X: x, Y: SleighY - 6, Z: 1,
		vx: math.Cos(a) * d * 1.3 / tossTicks, vy: math.Sin(a) * d / tossTicks, fly: tossTicks, by: -1})
	w.ev(EvThrow, x, SleighY, 0, 1)
}

// Pairs is how many pairs of reindeer pull the sleigh.
func (w *World) Pairs() int {
	switch {
	case w.Sleigh.Evil:
		return 4
	case w.Bays() > 3:
		return 3
	}
	return 2
}

// under tells whether c is where the sleigh, its team, or those who are fetching something would stand if the
// middle of the row were at x0.
func (w *World) under(c int, x0 float64) bool {
	x, y := XY(c)
	dx, half := (x-x0)*w.Sleigh.Dir, float64(w.Bays())*bayGap/2
	return y > SleighY-9 && y < SleighY+29 && dx > -half-21 && dx < half+27+21*float64(w.Pairs())
}

// berthed tells whether c has to stay clear for the sleigh for now.
func (w *World) berthed(c int) bool {
	s := &w.Sleigh
	return w.Phase == Day && s.On && !s.Evil && !s.gone && w.under(c, SleighX)
}

// plough smashes whatever stands in the way of the landing sleigh. It glides over pits, and the spikes in them, but
// snow is swept over lakes and ice, or those who fetch something would slide and wade.
func (w *World) plough() {
	for _, m := range w.Mechas { // that one it pushes aside
		if m.Pilot < 0 && m.Z == 0 && w.under(m.cell, w.Sleigh.X) {
			w.unmoor(m)
			w.moor(m)
		}
	}
	for c, t := range w.Map {
		if t == Hulk || t == Snow || t == Rubble || t == Border || t == Yule || t == Rock || t == Spawn || t == Pit || t == Spike || !w.under(c, w.Sleigh.X) {
			continue
		}
		x, y := XY(c)
		switch t {
		case Tree, Wood:
			w.ev(EvBreak, x, y, -1, int(t))
		case Parcel:
			w.ev(EvBreak, x, y, -1, int(w.Under(c)))
		default:
			w.ev(EvDig, x, y, -1, int(Snow))
		}
		w.Map[c], w.HP[c], w.Fire[c], w.dirty = Snow, 0, 0, true
	}
}

// updateSleigh flies the good one in and out, and the dark one over.
func (w *World) updateSleigh() {
	s := &w.Sleigh
	if s.On && !s.Evil {
		switch {
		case s.Parked:
		case s.gone:
			s.X += (0.6 + math.Abs(s.X-SleighX)/60) * s.Dir
		default:
			left := (SleighX - s.X) * s.Dir
			if left < 1 {
				s.X, s.Parked = SleighX, true
				w.ev(EvLand, s.X, s.Y, 0, 0)
				break
			}
			s.X += min(left, max(0.8, left/22)) * s.Dir
		}
		s.Y = SleighY - math.Min(110, pow(math.Abs(s.X-SleighX), 1.4)/22)
		if s.On && !s.gone && s.Y > SleighY-16 {
			w.plough()
		}
	} else if s.On {
		s.X += 2.2 * s.Dir
		keep := s.drops[:0]
		for _, d := range s.drops {
			if (s.X-d.X)*s.Dir >= 0 {
				b := d
				w.Bundles = append(w.Bundles, &b)
				w.ev(EvDrop, d.X, s.Y, 0, 0)
			} else {
				keep = append(keep, d)
			}
		}
		s.drops = keep
	}
	if s.X < -120 || s.X > W*Cell+120 {
		s.On = false
	}
	for _, b := range append([]*Bundle(nil), w.Bundles...) {
		if b.Z > 0 && b.fly == 0 {
			b.Z = max(0, b.Z-0.6)
			if b.Z == 0 {
				w.settle(b)
				w.ev(EvLand, b.X, b.Y, 0, 0)
			}
		}
	}
}

// tidy makes everything the day has left lying about vanish at nightfall.
func (w *World) tidy() {
	gone := func(x, y float64) { w.ev(EvFade, x, y, 0, 0) }
	for _, d := range w.Drops {
		gone(d.X, d.Y)
	}
	w.Drops = nil
	keep := w.Bundles[:0]
	for _, b := range w.Bundles {
		if b.Fuse > 0 { // that is not litter, that is a problem
			keep = append(keep, b)
		} else {
			gone(b.X, b.Y)
		}
	}
	w.Bundles = keep
	for _, p := range w.Players {
		w.stow(p)
	}
}

// ---------------- the button for everything ----------------

// Deed is what the use button would do right now.
type Deed int

const (
	DoNothing Deed = iota
	DoShovel       // take one from the sleigh
	DoLoad         // take a piece of the goods from the sleigh
	DoReturn       // put goods back
	DoPlace
	DoTake // a bundle from the ground, or something placed
	DoDig
	DoBreak // a wall or a tree
	DoScoop // snow onto the shovel
	DoDump
	DoFill // a pit or a hole in the ice with it, also without a shovel
	DoMend
	DoThrow // lights that sizzle
	DoHack  // a body on the spikes
	DoSwap  // the weapon at one's feet for the one in hand, see Swap
)

// Digs tells what the trigger would do for p by day. Knocking things down needs no shovel from the sleigh, or
// there might be no way to it.
func (w *World) Digs(p *Player) Deed {
	c := p.Target()
	if p.Dead || p.Riding || p.LiftT > 0 || w.Armed() || p.Carry > 0 && !p.HasShovel() || !w.CanDig(c) {
		return DoNothing
	}
	if w.gory(c) {
		return DoHack
	}
	switch w.Map[c] {
	case Tree, Wood:
		return DoBreak
	case Pit, Parcel, Spike:
		return DoNothing
	}
	if !p.HasShovel() || w.berthed(c) {
		return DoNothing
	}
	return DoDig
}

// spade is called on every tick the trigger is down by day.
func (w *World) spade(p *Player, pressed bool) {
	do := w.Digs(p)
	if pressed {
		p.dug = do
	} else if do != p.dug && !(p.dug == DoBreak && do == DoDig && p.HasShovel()) { // new work, new press
		return
	}
	switch {
	case do != DoNothing:
		if !p.HasShovel() {
			p.whackT = 14
		}
		w.dig(p, p.Target())
	case pressed:
		w.refuse(p)
	}
}

// Offer tells what the use button would do for p; the front end shows it.
func (w *World) Offer(p *Player) Deed {
	if p.Dead || p.LiftT > 0 {
		return DoNothing
	}
	if p.Riding {
		return DoNothing
	}
	c := p.Target()
	if d, _ := w.Swap(p); d != nil {
		return DoSwap
	}
	if p.HasShovel() {
		if do := w.trade(p, c); do != DoNothing {
			return do
		}
		switch t := w.Map[c]; {
		case w.canFill(c):
			return DoFill
		case !w.CanDig(c) || w.Occ[c] != nil:
		case t < Solid && t != Spike && p.Snow:
			return DoDump
		case t == Snow || t == Rubble:
			return DoScoop
		}
		return DoNothing
	}
	if p.CarryFuse > 0 {
		return DoThrow
	}
	if p.Carry > 0 {
		if w.CanPlace(uint8(p.Carry-1), c) {
			if w.Map[c] == Yule {
				return DoMend
			}
			return DoPlace
		}
		if w.Phase == Day && w.AtSleigh(p) {
			return DoReturn
		}
		return DoNothing
	}
	if w.Phase == Day && w.Sleigh.Parked && w.Stage.Goods() >= 0 && w.BayNear(p) >= 0 {
		if w.Stage == StageDig {
			return DoShovel
		}
		return DoLoad
	}
	if w.looseNear(p) != nil {
		return DoTake
	}
	if w.canFill(c) {
		return DoFill
	}
	if w.CanDig(c) {
		switch w.Map[c] {
		case Wood, Parcel, Spike:
			if !w.gory(c) { // they hold it fast
				return DoTake
			}
		}
	}
	return DoNothing
}

// trade tells what p could pick up if he tossed the shovel away, once the digging is over.
func (w *World) trade(p *Player, c int) Deed {
	if w.Phase != Day || w.Stage == StageDig {
		return DoNothing
	}
	if w.Sleigh.Parked && w.Stage.Goods() >= 0 && w.BayNear(p) >= 0 {
		return DoLoad
	}
	if w.looseNear(p) != nil {
		return DoTake
	}
	if w.CanDig(c) {
		switch w.Map[c] {
		case Wood, Parcel, Spike:
			if !w.gory(c) { // they hold it fast
				return DoTake
			}
		}
	}
	return DoNothing
}

const (
	farOff  = 7 * Cell // how far the shovel flies at least, in pixels
	tooFar  = 12 * Cell
	offRoad = 2.5 * Cell // from the horde's routes, where somebody will want to build
)

// tossShovel: p, who needs his hands for something else, throws the shovel onto the snow somewhere off, where it
// can be fetched until nightfall. It flies over the sleigh and over holes, but if there is no free way, it just vanishes.
func (w *World) tossShovel(p *Player) {
	if !p.HasShovel() {
		return
	}
	var spots []int
	for c, t := range w.Map {
		x, y := XY(c)
		if d := math.Hypot(x-p.X, y-p.Y); d < farOff || d > tooFar || t != Snow || !w.litterable(c) || w.berthed(c) || w.Pick[c] != PickNone ||
			w.bundleAt(c) != nil || w.onRoute(x, y) || !w.freeWay(p.X, p.Y, x, y) {
			continue
		}
		spots = append(spots, c)
	}
	if len(spots) == 0 {
		w.stow(p)
		return
	}
	x, y := XY(spots[w.rng.IntN(len(spots))])
	w.Bundles = append(w.Bundles, &Bundle{Kind: KShovel, N: 1, X: p.X, Y: p.Y, Z: 1, vx: (x - p.X) / tossTicks, vy: (y - p.Y) / tossTicks, fly: tossTicks, by: p.Idx})
	p.Carry, p.CarryN, p.Snow = 0, 0, false
	w.ev(EvThrow, p.X, p.Y, p.Idx, 0)
}

// freeWay tells whether nothing solid stops what is tossed from x0, y0 to x1, y1.
func (w *World) freeWay(x0, y0, x1, y1 float64) bool {
	for i := 1; i <= tossTicks; i++ {
		k := float64(i) / tossTicks
		if w.Map[At(x0+(x1-x0)*k, y0+(y1-y0)*k)] >= Solid {
			return false
		}
	}
	return true
}

func (w *World) onRoute(x, y float64) bool {
	for _, c := range w.Route {
		if rx, ry := XY(c); math.Hypot(rx-x, ry-y) < offRoad {
			return true
		}
	}
	return false
}

// canFill tells whether c is a hole that snow can be pushed into: by day, whatever the stage.
func (w *World) canFill(c int) bool {
	t := w.Map[c]
	return w.Phase == Day && (t == Pit || t == Water || t == Ice) && w.Occ[c] == nil && w.bundleAt(c) == nil && !w.Naughty(c)
}

func (w *World) looseNear(p *Player) (best *Bundle) {
	bd := 13.0
	for _, b := range w.Bundles {
		if d := math.Hypot(b.X-p.X, b.Y-p.Y); b.Z == 0 && d < bd && !(b.Kind == KShovel && p.HasShovel()) {
			best, bd = b, d
		}
	}
	return
}

// use is called on every tick the button is down.
func (w *World) use(p *Player, pressed bool) {
	c := p.Target()
	x, y := XY(c)
	if p.Carry > 0 && !p.HasShovel() && p.CarryFuse == 0 {
		w.stepBack(p, c)
	}
	do := w.Offer(p)
	if pressed {
		p.deed = do
	} else if do != p.deed { // every kind of work starts with a new press
		return
	}
	switch do {
	case DoNothing:
		if pressed {
			w.refuse(p)
		}
	case DoSwap:
		if d, _ := w.Swap(p); pressed {
			w.exchange(p, d)
		}
	case DoShovel, DoLoad:
		if !pressed {
			return
		}
		w.takeFrom(w.BayNear(p))
		w.tossShovel(p)
		p.Carry, p.CarryN = w.Stage.Goods()+1, 1
		w.ev(EvPick, p.X, p.Y, p.Idx, 0)
		if w.Stage == StageLights && w.NightNo >= 3 && w.rng.IntN(25) == 0 { // the elves are getting careless
			w.lightCarried(p)
		}
	case DoReturn:
		if !pressed {
			return
		}
		if p.Carry-1 == w.Stage.Goods() {
			w.putBack()
		}
		p.Carry, p.CarryN, p.Snow = 0, 0, false
		w.ev(EvPlace, p.X, p.Y, p.Idx, 0)
	case DoPlace, DoMend:
		w.place(p, c)
	case DoThrow:
		if pressed {
			w.toss(p)
		}
	case DoScoop, DoDump:
		if pressed {
			p.Snow, p.actCD = do == DoScoop, 10
			w.ev(EvDig, x, y, p.Idx, int(Snow))
		}
	case DoTake:
		if !pressed {
			return
		}
		b := w.looseNear(p)
		w.tossShovel(p)
		if b != nil {
			w.removeBundle(b)
			p.Carry, p.CarryN, p.CarryFuse = int(b.Kind)+1, b.N, b.Fuse
		} else {
			w.takeBack(p, c)
		}
		w.ev(EvPick, p.X, p.Y, p.Idx, 0)
	case DoFill:
		p.actCD = 10
		if !p.HasShovel() { // with bare hands
			p.actCD = 20
		}
		t := w.Map[c]
		p.Snow, w.Map[c], w.Bodies[c], w.dirty = false, Snow, 0, true
		w.ev(EvDig, x, y, p.Idx, int(t))
	}
}

// Heaving tells whether p holds up a shovel full of snow.
func (p *Player) Heaving() bool { return p.Snow && p.actCD < 7 }

// Shovelling tells whether p has a shovel in hand, if only for a blow at a wall.
func (p *Player) Shovelling() bool { return p.HasShovel() || p.whackT > 0 }

// refuse explains why nothing happens.
func (w *World) refuse(p *Player) {
	w.ev(EvDeny, p.X, p.Y, p.Idx, 0)
	switch {
	case w.Phase == Day && w.Naughty(p.Target()):
		w.say("TOO NAUGHTY TO DIG OR BUILD HERE", TPS)
	case w.Phase == Day && w.Map[p.Target()] == Spike && w.gory(p.Target()):
		w.say("HACK THE BODIES OFF THE SPIKES FIRST", TPS)
	case p.Carry == int(KSpike)+1:
		w.say("SPIKES GO INTO A PIT", TPS)
	case p.Carry == int(KParcel)+1:
		w.say("HANG THE LIGHTS ON A SPRUCE, A ROCK OR A PALISADE", TPS)
	case p.Carry == 0 && w.Stage == StageDig:
		w.say("THE SHOVELS ARE IN THE SLEIGH", TPS)
	}
}

func (w *World) place(p *Player, c int) {
	k := uint8(p.Carry - 1)
	x, y := XY(c)
	switch {
	case w.Map[c] == Yule:
		w.mendTree(w.Rules.TreeCrate)
	default:
		w.base[c], w.Bodies[c] = w.Map[c], 0
		w.Map[c], w.HP[c], w.Fire[c] = KindTile[k], w.Fresh(KindTile[k]), 0
	}
	if p.CarryN--; p.CarryN == 0 {
		p.Carry = 0
	}
	p.actCD = 10
	w.dirty = true
	w.ev(EvPlace, x, y, p.Idx, int(k))
}

// Under is what the lights at c hang on.
func (w *World) Under(c int) uint8 {
	if t := w.base[c]; t == Rock || t == Wood {
		return t
	}
	return Tree
}

// takeBack puts the block at c into p's empty hands.
func (w *World) takeBack(p *Player, c int) {
	t := w.Map[c]
	for k, kt := range KindTile {
		if kt == t {
			p.Carry, p.CarryN = k+1, 1
		}
	}
	w.Map[c], w.HP[c] = Snow, 0
	if t == Spike {
		w.Map[c] = Pit
	} else if t == Parcel {
		w.Map[c] = w.Under(c)
		w.HP[c] = w.Fresh(w.Map[c])
	}
	w.dirty = true
}

// dig opens a pit or breaks a wall or a tree.
func (w *World) dig(p *Player, c int) {
	x, y := XY(c)
	p.actCD = 12
	t := w.Map[c]
	if w.gory(c) {
		w.hack(p, c)
		return
	}
	switch t {
	case Tree, Wood:
		if w.HP[c] -= 30; w.HP[c] <= 0 {
			w.Map[c], w.HP[c] = Snow, 0
		}
	case Ice: // nothing under it but water
		w.Map[c] = Water
	default:
		w.Map[c], w.Pick[c], w.Bodies[c], p.Snow = Pit, PickNone, 0, true
	}
	w.dirty = true
	w.ev(EvDig, x, y, p.Idx, int(t))
}

// trench digs the cells a dashing Santa with the shovel down leaves behind.
func (w *World) trench(p *Player, from int) {
	if t := w.Map[from]; w.Phase == Day && !w.berthed(from) && (t == Snow || t == Rubble) && w.bundleAt(from) == nil && !w.Naughty(from) {
		w.dig(p, from)
	}
}
