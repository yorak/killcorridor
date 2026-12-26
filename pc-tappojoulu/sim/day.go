package sim

import "math"

// The day. Santa parks the sleigh by the Christmas tree and hands out one thing at a time: shovels, then
// spikes, palisades and lights, and before leaving the presents. Everybody fetches with their own hands.

// Stage is what the day is about right now.
type Stage int

const (
	StageDig Stage = iota
	StageSpikes
	StageWalls
	StageLights
	StageGifts
	NStages
)

// Goods is the bundle kind of each stage that has one, else -1.
func (s Stage) Goods() int {
	switch s {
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
	SleighY = H*Cell/2 + 27

	flight    = 100 // ticks the sleigh needs to come down
	lastCall  = 5 * TPS
	loadTicks = 9 // for one more piece while the button is down
	fillTicks = 30
	fadeTicks = 80
)

// Armful is how many pieces of a kind one can carry.
var Armful = [3]int{KWood: 4, KSpike: 3, KParcel: 1}

// AtSleigh tells whether p can reach into the sleigh.
func (w *World) AtSleigh(p *Player) bool {
	dx, dy := (p.X-SleighX)/28, (p.Y-SleighY)/15
	return w.Sleigh.Parked && dx*dx+dy*dy < 1
}

// HasShovel tells whether p can dig.
func (p *Player) HasShovel() bool { return p.slot(TShovel) != nil }

func (w *World) stageTime(s Stage) int {
	r := &w.Rules
	t := [NStages]float64{r.DigT, r.SpikeT, r.WallT, r.LightT, r.GiftT}[s]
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
	case StageSpikes:
		return 3 * (int(w.Rules.Spikes) + (n+1)/2)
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
	w.Stage, w.Stock = StageDig, 0
	w.T = flight + w.stageTime(StageDig)
	w.Sleigh = Sleigh{On: true, Dir: 1, X: -110, Y: SleighY}
	if w.rng.IntN(2) == 0 {
		w.Sleigh.Dir, w.Sleigh.X = -1, W*Cell+110
	}
	w.ev(EvSleigh, w.Sleigh.X, w.Sleigh.Y, 0, 0)
}

func (w *World) updateDay() {
	w.T--
	if w.allReady() && (w.Stage < StageGifts || w.Stock == 0) { // the presents have to come out first
		for _, p := range w.Players {
			p.Ready = false
		}
		w.T = 0
	}
	if k := w.Stage.Goods(); k >= 0 && w.T > lastCall && w.Stock == 0 && !w.around(uint8(k)) {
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
	w.Sleigh.Parked, w.Sleigh.X, w.Sleigh.Y = true, SleighX, SleighY
	for _, p := range w.Players {
		p.Ready = false
	}
	w.say([NStages]string{StageSpikes: "SPIKES! PUT THEM INTO THE PITS", StageWalls: "PALISADES! LEAVE THE HORDE ONE WAY IN: OVER THE SPIKES",
		StageLights: "EXPLOSIVE LIGHTS! HANG THEM ON SPRUCES AND WALLS THE HORDE WILL PASS",
		StageGifts:  "PRESENTS! OPEN THEM BEFORE NIGHT FALLS"}[w.Stage], 4*TPS)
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
	w.Bundles = append(w.Bundles, &Bundle{Kind: KPresent, N: 1, X: SleighX, Y: SleighY - 6, Z: 1,
		vx: math.Cos(a) * d * 1.3 / tossTicks, vy: math.Sin(a) * d / tossTicks, fly: tossTicks, by: -1})
	w.ev(EvThrow, SleighX, SleighY, 0, 1)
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
		s.Y = SleighY - math.Min(110, math.Pow(math.Abs(s.X-SleighX), 1.4)/22)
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
		if p.Carry > 0 && p.CarryFuse == 0 {
			p.Carry, p.CarryN = 0, 0
			gone(p.X, p.Y-8)
		}
	}
}

// ---------------- the button for everything ----------------

// Deed is what the use button would do right now.
type Deed int

const (
	DoNothing Deed = iota
	DoShovel       // take one from the sleigh
	DoLoad         // take goods from the sleigh
	DoReturn       // put goods back
	DoPlace
	DoTake   // a bundle from the ground, or something placed
	DoWeapon // swap with the one on the ground
	DoDig
	DoBreak // a rock or a tree
	DoFill  // hold on
	DoMend
)

// Offer tells what the use button would do for p; the front end shows it.
func (w *World) Offer(p *Player) Deed {
	if p.Dead || p.LiftT > 0 {
		return DoNothing
	}
	c := p.Target()
	at := w.AtSleigh(p)
	g := w.Stage.Goods()
	if p.Carry > 0 {
		k := uint8(p.Carry - 1)
		if at && int(k) == g && p.CarryN < Armful[k] && w.Stock > 0 && p.CarryFuse == 0 {
			return DoLoad
		}
		if w.CanPlace(k, c) {
			if w.Map[c] == Yule {
				return DoMend
			}
			return DoPlace
		}
		if at && p.CarryFuse == 0 {
			return DoReturn
		}
		return DoNothing
	}
	if at {
		if !p.HasShovel() {
			return DoShovel
		}
		if g >= 0 && w.Stock > 0 {
			return DoLoad
		}
	}
	if w.looseNear(p) != nil {
		return DoTake
	}
	if w.DropNear(p) != nil {
		return DoWeapon
	}
	if !w.CanDig(c) {
		return DoNothing
	}
	switch w.Map[c] {
	case Wood, Parcel, Spike:
		return DoTake
	}
	if !p.HasShovel() {
		return DoNothing
	}
	switch w.Map[c] {
	case Rock, Tree:
		return DoBreak
	case Pit:
		return DoFill
	}
	return DoDig
}

func (w *World) looseNear(p *Player) (best *Bundle) {
	bd := 13.0
	for _, b := range w.Bundles {
		if d := math.Hypot(b.X-p.X, b.Y-p.Y); b.Z == 0 && d < bd {
			best, bd = b, d
		}
	}
	return
}

// DropNear is the closest weapon in reach.
func (w *World) DropNear(p *Player) *Drop {
	a, b := w.Reachable(p, Guns), w.Reachable(p, Tools)
	if a == nil || b != nil && math.Hypot(b.X-p.X, b.Y-p.Y) < math.Hypot(a.X-p.X, a.Y-p.Y) {
		return b
	}
	return a
}

// use is called on every tick the button is down.
func (w *World) use(p *Player, pressed bool) {
	c := p.Target()
	x, y := XY(c)
	if p.Carry > 0 && !w.AtSleigh(p) {
		w.stepBack(p, c)
	}
	do := w.Offer(p)
	if pressed {
		p.deed, p.fill = do, 0
	} else if do != p.deed && !(p.deed == DoBreak && do == DoDig) { // every kind of work starts with a new press
		return
	}
	switch do {
	case DoNothing:
		if pressed {
			w.refuse(p)
		}
	case DoShovel:
		if pressed {
			w.giveShovel(p)
		}
	case DoLoad:
		if p.loadT > 0 && !pressed {
			return
		}
		k := uint8(w.Stage.Goods())
		w.Stock--
		p.Carry = int(k) + 1
		p.CarryN++
		p.loadT = loadTicks
		w.ev(EvPick, p.X, p.Y, p.Idx, 0)
		if k == KParcel && w.NightNo >= 3 && w.rng.IntN(9) == 0 { // the elves are getting careless
			w.lightCarried(p)
		}
	case DoReturn:
		if !pressed {
			return
		}
		if p.Carry-1 == w.Stage.Goods() {
			w.Stock += p.CarryN
		}
		p.Carry, p.CarryN = 0, 0
		w.ev(EvPlace, p.X, p.Y, p.Idx, 0)
	case DoPlace, DoMend:
		w.place(p, c)
	case DoTake:
		if !pressed {
			return
		}
		if b := w.looseNear(p); b != nil {
			w.removeBundle(b)
			p.Carry, p.CarryN, p.CarryFuse = int(b.Kind)+1, b.N, b.Fuse
		} else {
			w.takeBack(p, c)
		}
		w.ev(EvPick, p.X, p.Y, p.Idx, 0)
	case DoWeapon:
		if pressed {
			w.trade(p, hand(w.DropNear(p).K))
		}
	case DoFill:
		if p.fillC != c {
			p.fillC, p.fill = c, 0
		}
		if p.fill++; p.fill < fillTicks {
			return
		}
		p.fill = 0
		w.Map[c] = Snow
		w.dirty = true
		w.ev(EvDig, x, y, p.Idx, int(Pit))
	default:
		w.dig(p, c)
	}
}

// Filling is how far p is with shovelling a pit full, 0..1.
func (p *Player) Filling() float64 { return float64(p.fill) / fillTicks }

// refuse explains why nothing happens.
func (w *World) refuse(p *Player) {
	w.ev(EvDeny, p.X, p.Y, p.Idx, 0)
	switch {
	case w.Phase == Night:
		w.say("NO DIGGING AT NIGHT", TPS)
	case p.Carry == int(KSpike)+1:
		w.say("SPIKES GO INTO A PIT", TPS)
	case p.Carry == int(KParcel)+1:
		w.say("HANG THE LIGHTS ON A SPRUCE, A ROCK OR A PALISADE", TPS)
	case p.Carry == 0 && !p.HasShovel():
		w.say("FETCH A SHOVEL FROM THE SLEIGH", TPS)
	}
}

func (w *World) giveShovel(p *Player) {
	h := 1 - p.Sel[Tools]
	if p.Slots[Tools][h].K >= 0 {
		h = p.Sel[Tools]
		w.lay(p, Tools)
	}
	p.Slots[Tools][h] = loaded(TShovel)
	p.Sel[Tools] = h
	w.ev(EvWeapon, p.X, p.Y, p.Idx, TShovel)
}

func (w *World) place(p *Player, c int) {
	k := uint8(p.Carry - 1)
	x, y := XY(c)
	switch {
	case w.Map[c] == Yule:
		w.mendTree(w.Rules.TreeCrate)
	default:
		w.base[c] = w.Map[c]
		w.Map[c], w.HP[c], w.Fire[c] = KindTile[k], w.Fresh(KindTile[k]), 0
	}
	if p.CarryFuse > 0 { // too late to put it down nicely
		w.booms = append(w.booms, boom{c, 2, p.CarryFuse, p.Idx})
		p.CarryFuse = 0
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

// dig opens a pit or breaks a rock or a tree.
func (w *World) dig(p *Player, c int) {
	x, y := XY(c)
	p.actCD = 12
	t := w.Map[c]
	switch t {
	case Rock, Tree:
		if w.HP[c] -= 30; w.HP[c] <= 0 {
			w.Map[c], w.HP[c] = Snow, 0
		}
	case Ice: // nothing under it but water
		w.Map[c] = Water
	default:
		w.Map[c], w.Pick[c] = Pit, PickNone
	}
	w.dirty = true
	w.ev(EvDig, x, y, p.Idx, int(t))
}

// trench digs the cells a dashing Santa with the shovel down leaves behind.
func (w *World) trench(p *Player, from int) {
	if t := w.Map[from]; w.Phase == Day && (t == Snow || t == Rubble) && w.bundleAt(from) == nil {
		w.dig(p, from)
	}
}
