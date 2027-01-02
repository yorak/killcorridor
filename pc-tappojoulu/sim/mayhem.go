package sim

import "math"

// Everything in this file exists to make plans go wrong: fire, ice, knockback, lit parcels,
// special weapons, blizzards, bombing runs and the boss.

// Rocket is a New Year's firework: it does not fly quite straight.
type Rocket struct {
	X, Y, Dir float64
	wob       float64
	Life, By  int
}

const (
	fuseShot   = 30      // a loose parcel that was hit
	fuseCarry  = 4 * TPS // a parcel lit in someone's hands: time to see it, turn round and throw
	burnZombie = 300
	burnSanta  = 110
)

func flammable(t uint8) bool { return t == Wood || t == Tree }

// ignite sets a tile on fire: crates and trees burn down, open ground flames for a moment.
func (w *World) ignite(c, by int) {
	t := w.Map[c]
	switch {
	case t == Parcel:
		w.destroy(c, by)
	case flammable(t):
		if w.Fire[c] == 0 {
			x, y := XY(c)
			w.ev(EvIgnite, x, y, by, 0)
		}
		w.Fire[c] = 9999
		if t == Wood && w.Rules.Damp > 0 {
			w.Fire[c] = int(w.Rules.Damp * TPS)
		}
	case t == Snow || t == Rubble || t == Pit || t == Spike:
		w.Fire[c] = max(w.Fire[c], 70+w.rng.IntN(60))
	}
}

func (w *World) updateFire() {
	for c, f := range w.Fire {
		if f == 0 {
			continue
		}
		t := w.Map[c]
		if t == Water || t == Ice || t == Border || t == Rock {
			w.Fire[c] = 0
			continue
		}
		damp := t == Wood && w.Rules.Damp > 0
		if t < Solid {
			w.Fire[c] = min(f, 130) - 1
		} else if damp {
			w.Fire[c] = min(f, int(w.Rules.Damp*TPS)) - 1
		}
		if (w.Tick+c)%15 != 0 {
			continue
		}
		if flammable(t) {
			loss := 4
			if damp {
				loss = 1 // it goes out before it falls apart, unless it had holes already
			}
			if w.HP[c] -= loss; w.HP[c] <= 0 {
				w.destroy(c, -1)
				w.Fire[c] = 60
			}
		}
		spread := 1.0
		if damp {
			spread = 5
		}
		for _, o := range nb4 {
			n := c + o
			if n < 0 || n >= NC {
				continue
			}
			charred := w.Rules.Damp > 0 && w.Map[n] == Wood && w.HP[n] <= 40 // does not catch fire from its neighbour again
			if nt := w.Map[n]; flammable(nt) && !charred && w.Fire[n] == 0 && w.rng.Float64()*spread < 0.045 || nt == Parcel && w.rng.Float64() < 0.12 {
				w.ignite(n, -1)
			}
		}
		if b := w.bundleAt(c); b != nil && b.Kind == KParcel && b.Fuse == 0 {
			w.light(b, fuseShot)
		}
	}
}

// hot tells how a cell burns: 2 = standing in flames, 1 = next to a burning block.
func (w *World) hot(c int) int {
	if w.Fire[c] > 0 {
		return 2
	}
	for _, o := range nb4 {
		if n := c + o; n >= 0 && n < NC && w.Fire[n] > 0 && w.Map[n] >= Solid {
			return 1
		}
	}
	return 0
}

func (w *World) burnZ(z *Zombie, by int) {
	if z.Burn == 0 {
		w.ev(EvIgnite, z.X, z.Y, by, 1)
	}
	z.Burn, z.burnBy = burnZombie, by
}

func (w *World) burnP(p *Player) {
	if p.Dead || p.Riding || w.Map[At(p.X, p.Y)] == Water {
		return
	}
	if p.Burn == 0 {
		w.ev(EvIgnite, p.X, p.Y, p.Idx, 2)
	}
	p.Burn = burnSanta
	w.lightCarried(p)
}

func (w *World) light(b *Bundle, ticks int) {
	b.Fuse = ticks + w.rng.IntN(12)
	w.ev(EvLit, b.X, b.Y, 0, 0)
}

func (w *World) lightCarried(p *Player) {
	if p.Carry == int(KParcel)+1 && p.CarryFuse == 0 {
		p.CarryFuse = fuseCarry
		w.ev(EvLit, p.X, p.Y, p.Idx, 1)
		w.say(""+Names[p.Idx]+" HOLDS SIZZLING LIGHTS - THROW THEM!", 90)
	}
}

func (w *World) updateBundles() {
	for _, b := range append([]*Bundle(nil), w.Bundles...) {
		if b.fly > 0 {
			b.fly--
			nx, ny := b.X+b.vx, b.Y+b.vy
			if w.Map[At(nx, ny)] >= Solid {
				b.fly = 0
			} else {
				b.X, b.Y = nx, ny
			}
			b.Z = float64(b.fly*(tossTicks-b.fly)) / 9
			if b.fly == 0 {
				b.Z = 0
				w.settle(b)
				w.ev(EvLand, b.X, b.Y, 0, 0)
			}
		}
		if b.Fuse > 0 {
			if b.Fuse--; b.Fuse == 0 {
				w.removeBundle(b)
				w.booms = append(w.booms, boom{At(b.X, b.Y), 2, 1, b.by})
			}
		}
	}
}

const tossTicks = 26

// toss throws the carried parcel; lit or not, it lands somewhere over there.
func (w *World) toss(p *Player) {
	s, c := math.Sincos(p.Aim)
	b := &Bundle{Kind: KParcel, N: p.CarryN, X: p.X, Y: p.Y, Z: 1, vx: c * 2.3, vy: s * 2.3, fly: tossTicks, Fuse: p.CarryFuse, by: p.Idx}
	w.Bundles = append(w.Bundles, b)
	p.Carry, p.CarryN, p.CarryFuse = 0, 0, 0
	w.ev(EvThrow, p.X, p.Y, p.Idx, 0)
}

// push gives a Santa a shove; ice carries it on, pits and spikes end it.
func (p *Player) push(vx, vy float64) {
	if p.Riding { // a ton and a half of Christmas spirit
		vx, vy = vx*0.2, vy*0.2
	}
	p.VX += vx
	p.VY += vy
	if l := math.Hypot(p.VX, p.VY); l > 3.6 {
		p.VX *= 3.6 / l
		p.VY *= 3.6 / l
	}
}

// shove knocks a zombie up to n cells along (dx, dy), into whatever is there.
func (w *World) shove(z *Zombie, dx, dy float64, n int) {
	if z.Dead || z.Type == Boss {
		return
	}
	z.pin = 0 // that tears the nail out
	if z.Type == Troll {
		n--
	}
	fx, fy := z.X, z.Y
	moved := 0
	for ; n > 0; n-- {
		o := 0
		if math.Abs(dx) > math.Abs(dy)*(0.4+1.2*w.rng.Float64()) {
			o = int(math.Copysign(1, dx))
		} else if dy != 0 {
			o = int(math.Copysign(1, dy)) * W
		}
		c := z.Cell + o
		if o == 0 || w.Map[c] >= Solid || w.Occ[c] != nil || w.pbox[c] > 0 {
			break
		}
		w.Occ[z.Cell] = nil
		z.Cell = c
		w.Occ[c] = z
		moved++
		if w.sharp(c) {
			break
		}
	}
	if moved == 0 {
		return
	}
	z.fx, z.fy = fx, fy
	z.t, z.tt = 6*moved, 6*moved
	if w.sharp(z.Cell) {
		w.impale(z)
	}
}

// impale is what spikes do to the horde.
func (w *World) impale(z *Zombie) {
	c := z.Cell
	w.ev(EvImpale, z.X, z.Y, -1, z.Type)
	if w.HP[c]--; w.HP[c] <= 0 { // the pit is full of corpses
		w.Map[c], w.HP[c] = Pit, 0
		w.dirty = true
	}
	if z.Type != Boss {
		z.Limp++
	}
	w.cause = BySpikes
	w.hurtZombie(z, min(w.bite(c), z.MaxHP-1), z.lastBy, false)
	if !z.Dead || w.Map[c] != Spike || z.Type > Troll {
		return
	}
	n := w.Bodies[c] & 3 // it stays there, and the next one falls softer
	if n < 3 {
		w.Bodies[c] = w.Bodies[c]&^3 | n + 1 | uint8(z.Type)<<(2+2*n)
	}
}

// sharp tells whether there are spikes in c that bodies do not cover yet. Blunt ones are like an empty pit.
func (w *World) sharp(c int) bool { return w.Map[c] == Spike && w.bite(c) > 0 }

// gory tells whether there are bodies in c for the shovel.
func (w *World) gory(c int) bool {
	return (w.Map[c] == Spike || w.Map[c] == Pit) && w.Bodies[c]&3 > 0
}

// hack takes the topmost body in c to pieces, so that the spikes bite again.
func (w *World) hack(p *Player, c int) {
	n := w.Bodies[c]&3 - 1
	t := w.Bodies[c] >> (2 + 2*n) & 3
	w.Bodies[c] = w.Bodies[c]&(1<<(2+2*n)-1)&^3 | n
	x, y := XY(c)
	p.stain(0.15)
	w.ev(EvHack, x, y, p.Idx, int(t))
}

// bite is what the spikes in c do to a monster: half as much with every body on them.
func (w *World) bite(c int) int {
	n := w.Bodies[c] & 3
	if n == 3 {
		return 0
	}
	return int(w.Rules.SpikeBite/float64(int(1)<<n) + 0.5)
}

// hazards applies the ground under a Santa.
func (w *World) hazards(p *Player, c, was int) {
	t := w.Map[c]
	if p.Riding && (t == Pit || t == Spike) {
		// walks right over them
	} else if w.sharp(c) && c != was && p.spiked == 0 {
		p.spiked = 90
		w.ev(EvImpale, p.X, p.Y, p.Idx, 9)
		if w.HP[c]--; w.HP[c] <= 0 {
			w.Map[c], w.HP[c] = Pit, 0
			w.dirty = true
		}
		p.VX, p.VY = 0, 0
		p.stuck = 28
		p.stain(0.4)
		w.killMsg = "" + Names[p.Idx] + " FELL ON THE SPIKES!"
		w.hurtPlayer(p, int(w.Rules.Thorns), p.pushedBy, -1)
		w.killMsg = ""
		if p.Dead {
			return
		}
	} else if (t == Pit || t == Spike && !w.sharp(c)) && c != was && (was < 0 || w.Map[was] != Pit && w.Map[was] != Spike) {
		p.VX, p.VY = p.VX*0.3, p.VY*0.3
		p.stuck = 8
		w.ev(EvFall, p.X, p.Y, p.Idx, 0)
	}
	if t == Water {
		p.Burn = 0
	}
	if h := w.hot(c); h == 2 || h == 1 && w.Tick%20 == 0 && w.rng.IntN(3) == 0 {
		w.burnP(p)
	}
	if p.Burn > 0 {
		p.Burn--
		if p.Burn%15 == 0 {
			w.killMsg = "" + Names[p.Idx] + " IS WELL DONE!"
			w.hurtPlayer(p, int(w.Rules.BurnHurt), p.pushedBy, -1)
			w.killMsg = ""
		}
	}
	if p.CarryFuse > 0 {
		if p.CarryFuse--; p.CarryFuse == 0 {
			p.Carry, p.CarryN = 0, 0
			w.booms = append(w.booms, boom{c, 2, 1, p.Idx})
		}
	}
}

func (w *World) flame(p *Player) {
	a := p.Aim + (w.rng.Float64()-0.5)*0.5
	s, c := math.Sincos(a)
	x, y := p.X, p.Y
	reach := 40 + w.rng.Float64()*18
	for d := 4.0; d < reach; d += 3 {
		x, y = p.X+c*d, p.Y+s*d
		cell := At(x, y)
		if w.Map[cell] >= Solid && w.Occ[cell] == nil {
			if w.rng.IntN(5) == 0 {
				w.ignite(cell, p.Idx)
			}
			break
		}
		if q := w.santaAt(x, y, p); q != nil {
			q.pushedBy = p.Idx
			w.burnP(q)
		}
		if z := w.Occ[cell]; z != nil {
			w.burnZ(z, p.Idx)
			if w.rng.IntN(5) == 0 {
				w.aimAt(c, s)
				w.cause = ByFire
				w.hurtZombie(z, 1, p.Idx, false)
			}
		}
		if b := w.bundleAt(cell); b != nil && b.Kind == KParcel && b.Fuse == 0 {
			b.by = p.Idx
			w.light(b, fuseShot)
		}
	}
	if w.rng.IntN(14) == 0 {
		w.ignite(At(x, y), p.Idx)
	}
	w.Events = append(w.Events, Event{Kind: EvFlame, X: p.X + 8*math.Cos(p.Aim), Y: p.Y + 8*math.Sin(p.Aim), X2: x, Y2: y, Who: p.Idx})
}

func (w *World) updateRockets() {
	keep := w.Rockets[:0]
	for _, r := range w.Rockets {
		r.wob += (w.rng.Float64() - 0.5) * 0.035
		r.Dir += r.wob
		s, c := math.Sincos(r.Dir)
		hit := false
		for range 3 {
			r.X += c
			r.Y += s
			cell := At(r.X, r.Y)
			var by *Player
			if r.Life < 86 {
				by = w.santaAt(r.X, r.Y, nil)
			}
			if w.Map[cell] >= Solid || w.Occ[cell] != nil || by != nil {
				hit = true
				break
			}
		}
		if r.Life--; r.Life <= 0 || hit {
			w.booms = append(w.booms, boom{At(r.X, r.Y), 2, 1, r.By})
			w.ev(EvFirework, r.X, r.Y, r.By, 0)
			continue
		}
		keep = append(keep, r)
	}
	w.Rockets = keep
}

// ---------------- what the night brings ----------------

func (w *World) planNight() {
	n := w.NightNo
	w.raids, w.raidT = 0, 0
	w.WindX, w.WindY = 0, 0
	msg := "NIGHT FALLS - THE KRAMPUSES ARE COMING!"
	if n >= 3 {
		w.raids = 1 + (n-3)/2
		w.raidT = 5 * TPS
		msg = "NIGHT FALLS - THE DARK SLEIGH DROPS BOMBS!"
	}
	if n >= 4 && w.rng.IntN(3) == 0 {
		a := w.rng.Float64() * 2 * math.Pi
		f := min(0.6, 0.25+0.02*float64(n))
		w.WindX, w.WindY = math.Cos(a)*f, math.Sin(a)*f*0.7
		msg = "BLIZZARD! HOLD ON TO SOMETHING!"
	}
	w.planHerd()
	w.bosses = 0
	if n%4 == 0 {
		w.bosses = 1 + n/12
		msg = "THE GRAND KRAMPUS IS COMING. GOOD LUCK."
	}
	w.say(msg, 3*TPS)
}

func (w *World) updateNight() {
	for _, p := range w.Players { // nobody corks the gate of hell with their backside
		for _, s := range w.Spawners[:w.NSpawners] {
			x, y := XY(s)
			dx, dy := p.X-x, p.Y-y
			if d := math.Hypot(dx, dy); !p.Dead && d < 13 {
				p.push(dx/(d+1)*0.5, dy/(d+1)*0.5)
				if w.Tick%20 == 0 {
					w.aimAt(dx, dy)
					w.killMsg = "THE GATE OF HELL SWALLOWED " + Names[p.Idx] + "!"
					w.hurtPlayer(p, 8, -1, -1)
					w.killMsg = ""
				}
			}
		}
	}
	if w.bosses > 0 && w.Tick%(4*TPS) == 0 {
		for _, i := range w.rng.Perm(w.NSpawners) {
			if z := w.SpawnZombie(w.Spawners[i], Boss); z != nil {
				z.HP = int(w.Rules.BossHealth * float64(30+18*len(w.Players)+6*w.NightNo))
				z.MaxHP = z.HP
				w.bosses--
				w.ev(EvBoss, z.X, z.Y, 0, 0)
				break
			}
		}
	}
	if w.raids > 0 && !w.Sleigh.On {
		if w.raidT--; w.raidT <= 0 {
			w.raids--
			w.raidT = 9 * TPS
			w.launchRaid()
		}
	}
	if w.WindX != 0 || w.WindY != 0 {
		gust := 0.6 + 0.6*math.Sin(float64(w.Tick)/50)*math.Sin(float64(w.Tick)/173)
		for _, p := range w.Players {
			if !p.Dead {
				w.drift(p, w.WindX*gust, w.WindY*gust)
			}
		}
	}
}

// launchRaid sends the dark sleigh over the living with a load of lit parcels.
func (w *World) launchRaid() {
	var t *Player
	for _, i := range w.rng.Perm(len(w.Players)) {
		if !w.Players[i].Dead {
			t = w.Players[i]
		}
	}
	if t == nil {
		return
	}
	s := Sleigh{On: true, Evil: true, Dir: 1, X: -90, Y: clampf(t.Y-50, 10, H*Cell-70)}
	if w.rng.IntN(2) == 0 {
		s.Dir, s.X = -1, W*Cell+90
	}
	for range 3 + len(w.Players)/2 + w.NightNo/3 {
		x := clampf(t.X+(w.rng.Float64()-0.5)*220, 14, W*Cell-14)
		y := clampf(t.Y+(w.rng.Float64()-0.5)*70, s.Y+12, H*Cell-12)
		s.drops = append(s.drops, Bundle{Kind: KParcel, N: 1, X: x, Y: y, Z: y - s.Y, Fuse: 105 + w.rng.IntN(60), by: -1})
	}
	w.Sleigh = s
	w.ev(EvSleigh, s.X, s.Y, 0, 1)
}

func (w *World) stepBoss(z *Zombie) (step int) {
	step = 24
	if z.charge > 0 {
		z.charge--
		step = 7
	} else if w.rng.IntN(16) == 0 {
		z.charge = 14
		w.ev(EvBoss, z.X, z.Y, 0, 1)
	}
	return
}

// slam is the boss hitting the ground: everybody close flies.
func (w *World) slam(z *Zombie) {
	w.ev(EvSlam, z.X, z.Y, 0, 0)
	for _, p := range w.Players {
		dx, dy := p.X-z.X, p.Y-z.Y
		if d := math.Hypot(dx, dy); !p.Dead && d < 24 {
			w.hurtPlayer(p, 11, -1, z.Owner)
			p.push(dx/(d+1)*3.4, dy/(d+1)*3.4)
		}
	}
	tree := false
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			x, y := z.Cell%W+dx, z.Cell/W+dy
			if x < 1 || y < 1 || x > W-2 || y > H-2 {
				continue
			}
			if w.Map[C(x, y)] == Yule {
				tree = true
			} else {
				w.damage(C(x, y), 30, z.Owner)
			}
		}
	}
	if tree { // once, however many of its cells are near
		w.hurtTree(15, z.Owner)
	}
}
