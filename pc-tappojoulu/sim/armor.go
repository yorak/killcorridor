package sim

// Armor comes in presents, as weapons do. One wears one thing at a time, and it takes all the damage until it is
// used up. It does not heal overnight.

const (
	ACap   = NWeapons + iota // a steel cap with a spike on it
	AHelm                    // a great helm
	APlate                   // the helm and plate all over
	AMecha                   // the exosuit
	NItems
)

var armorNames = [NItems - NWeapons]string{"SPIKED STEEL CAP", "GREAT HELM", "FULL PLATE ARMOR", "SANTA MECHA"}

// armorPoints is the damage each takes; a Santa without takes 100.
var armorPoints = [NItems - NWeapons]int{40, 70, 120, 260}

// armorShare is how many presents in a hundred hold some, and armorOdds which, after so many nights.
const armorShare = 28

var armorOdds = [][NItems - NWeapons]int{{1}, {60, 40}, {30, 45, 25}, {15, 35, 42, 8}, {5, 25, 50, 20}, {0, 20, 45, 35}}

func IsArmor(k int) bool { return k >= NWeapons }

// ItemName is what players call weapon or armor k.
func ItemName(k int) string {
	if IsArmor(k) {
		return armorNames[k-NWeapons]
	}
	return WeaponNames[k]
}

// ItemTier is 1 for the plain ones up to Tiers.
func ItemTier(k int) int {
	if IsArmor(k) {
		return [NItems - NWeapons]int{1, 2, 4, 5}[k-NWeapons]
	}
	return Tier[k]
}

// Mecha tells whether p sits in the exosuit.
func (p *Player) Mecha() bool { return p.Suit == AMecha }

// Protection is how much of p's armor is left, 0..1.
func (p *Player) Protection() float64 {
	if p.Suit == 0 {
		return 0
	}
	return float64(p.Armor) / float64(armorPoints[p.Suit-NWeapons])
}

// randomGift is what a present holds.
func (w *World) randomGift() Held {
	if w.Rules.Presents > 0 && w.rng.IntN(100) < armorShare {
		k := w.draw(armorOdds[min(w.NightNo, len(armorOdds)-1)][:])
		return Held{K: NWeapons + k, N: armorPoints[k]}
	}
	return loaded(w.randomWeapon())
}

// wear puts on armor k with n points left, if that is better than what p has.
func (w *World) wear(p *Player, k, n int) bool {
	if k < p.Suit || n <= p.Armor && k == p.Suit {
		return false
	}
	p.Suit, p.Armor = k, n
	return true
}

// absorb returns what is left of dmg for the Santa inside.
func (w *World) absorb(p *Player, dmg int) int {
	if p.Suit == 0 {
		return dmg
	}
	d := min(dmg, p.Armor)
	p.Armor -= d
	w.ev(EvClank, p.X, p.Y, p.Idx, d)
	if p.Armor == 0 {
		w.ev(EvShatter, p.X, p.Y, p.Idx, p.Suit)
		p.Suit = 0
	}
	return dmg - d
}

const turretWait = 9

// turret is the gun on the shoulder of the exosuit, which shoots along whatever is in hand.
func (w *World) turret(p *Player, assist float64) {
	if (w.Tick+p.Idx)%turretWait == 0 {
		p.ShotT = max(p.ShotT, 3)
		w.ray(p, w.assisted(p, assist)+(w.rng.Float64()*2-1)*0.05, gunRange, 2, 2, bulletDmgFriend, 0)
	}
}

// stomp ends a leap of the exosuit.
func (w *World) stomp(p *Player) {
	w.ev(EvStomp, p.X, p.Y, p.Idx, 0)
	for _, z := range append([]*Zombie(nil), w.Zombies...) {
		if dx, dy := z.X-p.X, z.Y-p.Y; !z.Dead && dx*dx+dy*dy < 26*26 {
			w.aimAt(dx+0.1, dy)
			w.cause = ByHand
			w.hurtZombie(z, w.trapped(z, 3), p.Idx, true)
			w.shove(z, dx+0.1, dy, 2)
		}
	}
	for _, q := range w.Players {
		if dx, dy := q.X-p.X, q.Y-p.Y; q != p && !q.Dead && dx*dx+dy*dy < 20*20 {
			q.push(dx*0.2, dy*0.2)
			q.pushedBy = p.Idx
		}
	}
}

// Give puts weapon or armor k on p, as good as new: for filming and for tools/arsenal.
func (w *World) Give(p *Player, k int) {
	if IsArmor(k) {
		p.Suit, p.Armor = k, armorPoints[k-NWeapons]
		return
	}
	h := hand(k)
	if it := p.slot(k); it != nil {
		*it = loaded(k)
	} else {
		p.Slots[h][p.roomFor(h)] = loaded(k)
	}
	for i := range p.Slots[h] {
		if p.Slots[h][i].K == k {
			p.Sel[h] = i
		}
	}
}
