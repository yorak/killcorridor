// Command quality lets bots play Tappojoulu against itself and scores the result.
//
//	go run ./tools/quality                              the current rules
//	go run ./tools/quality -from baseline -set default  the current rules against the old ones
//	go run ./tools/quality -set "DawnHeal=20;DawnHeal=60"   variants, compared on the same worlds
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"tappojoulu/sim"
)

const (
	move = 2 * sim.TPS       // one "move" of the paper
	pref = 15 * 60 * sim.TPS // preferred length of a session: a party round
)

// contest is one night.
type contest struct {
	states []state
	won    bool
	no     int
	lead   []float64
	died   bool // somebody died during it
	close  bool // it nearly went wrong
}

type group struct {
	skill sim.Skill
	n     int
	team  team
}

// team is how a group of equally good players plays together.
type team int

const (
	together team = iota // everybody does whatever is nearest, and minds the line of fire
	roles                // one builds walls, the next one pits, the next one mines
	careless             // nobody looks who is in the way
	slacker              // the last one has gone for a beer
	nTeams
)

var teamName = [nTeams]string{"together", "split jobs", "careless", "one missing"}

type session struct {
	group
	ticks, nights             int
	over, felled              bool
	contests                  []*contest
	deaths, booms, spiked, ff float64
	toll                      [3]float64
	nightT                    float64
	bodyT, deadT              float64 // player ticks at night: all, spent dead
	dayT, idleT               float64
	crit                      [NCrit]float64
	genre                     [NGenre]float64
	kills                     [sim.NCauses]float64
}

// both is what the rules are tuned for: half the paper's criteria, half the genre's.
func (s *session) both() float64 { return (score(s.crit) + mean(s.genre[:])) / 2 }

func look(w *sim.World) (x state) {
	n := float64(len(w.Players))
	hp, alive, near := 0.0, 0.0, 0.0
	left := 5 * float64(w.ToSpawn)
	for _, p := range w.Players {
		if !p.Dead {
			alive++
			hp += float64(p.HP)
		}
	}
	for _, z := range w.Zombies {
		left += float64(z.HP)
		for _, p := range w.Players {
			if d := math.Hypot(p.X-z.X, p.Y-z.Y); !p.Dead && d < 70 {
				near += math.Exp(-d/25) / n
			}
		}
	}
	left = math.Log1p(left / n)
	tree := 1.0
	if w.TreeMax > 0 {
		tree = float64(w.TreeHP) / float64(w.TreeMax)
	}
	return state{1, alive / n, hp / n / 100, left, math.Sqrt(near), left * (1 - hp/n/100), float64(w.NightNo), tree, left * (1 - tree)}
}

func play(r sim.Rules, gr group, seed uint64) *session {
	if gr.skill.Name == "veteran" {
		r.Director = 0 // or it would hide what a better strategy is worth
	}
	w := sim.NewWith(seed, r)
	s := &session{group: gr}
	bots := make([]*sim.Bot, gr.n)
	for i := range bots {
		w.AddPlayer()
		k := gr.skill
		k.Style = sim.Style(seed) % sim.NStyles // a team plays one style, the worlds share them out
		switch gr.team {
		case roles:
			k.Plan = 1 << (i % 3)
		case careless:
			k.Lane = false
		}
		bots[i] = sim.NewBot(k, seed*8+uint64(i))
	}
	in := make([]sim.Input, gr.n)
	var c *contest
	start := 0
	var bangs []int
	busy, awake := 0.0, 0.0
	for w.Phase != sim.Over && w.Tick < 2*pref {
		for i, b := range bots {
			if gr.team != slacker || i < gr.n-1 {
				in[i] = b.Think(w, w.Players[i])
			}
		}
		w.Update(in)
		for _, e := range w.Events {
			if incident(e) {
				bangs = append(bangs, w.Tick)
			}
			switch e.Kind {
			case sim.EvNight:
				c, start = &contest{no: e.N}, w.Tick
			case sim.EvDawn:
				c.won = true
				s.contests = append(s.contests, c)
				c = nil
			case sim.EvBoom:
				s.booms++
			case sim.EvImpale:
				if e.N == 9 {
					s.spiked++
				}
			case sim.EvDie:
				s.deaths++
				if c != nil {
					c.died = true
				}
			}
		}
		if w.Phase == sim.Day {
			s.dayT += float64(gr.n)
		}
		if c != nil {
			if (w.Tick-start)%move == 0 {
				c.states = append(c.states, look(w))
			}
			s.bodyT += float64(gr.n)
			s.nightT++
			if w.Tick%20 == 0 {
				c.close = c.close || shaved(w)
				for _, p := range w.Players {
					if p.Dead {
						continue
					}
					awake++
					for _, z := range w.Zombies {
						if math.Hypot(z.X-p.X, z.Y-p.Y) < 90 {
							busy++
							break
						}
					}
				}
			}
			s.deadT += float64(gr.n - w.Alive())
		}
	}
	if c != nil && w.Phase == sim.Over && len(c.states) > 0 {
		s.contests = append(s.contests, c)
	}
	for i, p := range w.Players {
		s.ff += float64(p.FF)
		s.idleT += float64(bots[i].Idle())
	}
	for i, x := range w.Toll {
		s.toll[i] = float64(x)
	}
	var glory []float64
	for _, p := range w.Players {
		glory = append(glory, float64(p.Kills))
	}
	shaves, won := 0.0, 0.0
	for _, c := range s.contests {
		if c.won {
			won++
			if c.close {
				shaves++
			}
		}
	}
	for i, x := range w.KillsBy {
		s.kills[i] = float64(x)
	}
	s.genre = [NGenre]float64{Action: busy / math.Max(1, awake), Alive: 1 - s.deadT/math.Max(1, s.bodyT), Glory: evenness(glory),
		Escalation: escalation(bangs, w.Tick), Shaves: shaves / math.Max(1, won), Variety: evenness(s.kills[:sim.ByOwn])}
	s.felled = w.TreeMax > 0 && w.TreeHP == 0
	s.ticks, s.nights, s.over = w.Tick, w.Survived, w.Phase == sim.Over
	return s
}

type report struct {
	name           string
	per            []*session // the regular players' sessions, in a fixed order
	crit           [NCrit]float64
	score          float64
	genre          [NGenre]float64
	both           float64
	kills          [sim.NCauses]float64
	novice         float64 // mean nights
	meta           meta
	minutes        [sim.MaxPlayers + 1][]float64
	teams          [nTeams][]float64
	idle, dead     float64
	night, share   float64 // seconds per night, and nights' share of the session
	toll           [3]float64
	felled         float64
	booms, spiked  float64 // per minute
	ff, deaths     float64
	winBy          []float64 // share of nights won, by night number
	doomed         float64   // chance to win the night once somebody has died
	lost, contests int
}

func mean(xs []float64) float64 {
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / math.Max(1, float64(len(xs)))
}

func stderr(xs []float64) float64 {
	m, v := mean(xs), 0.0
	for _, x := range xs {
		v += (x - m) * (x - m)
	}
	return math.Sqrt(v) / math.Max(1, float64(len(xs)))
}

// playAll plays every group in worlds first, first+1, ... on all cores.
func playAll(r sim.Rules, gs []group, seeds func(group int) int, first uint64) [][]*session {
	res := make([][]*session, len(gs))
	var wg sync.WaitGroup
	sem := make(chan bool, runtime.GOMAXPROCS(0))
	for i, g := range gs {
		res[i] = make([]*session, seeds(i))
		for j := range res[i] {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- true
				res[i][j] = play(r, g, first+uint64(j))
				<-sem
			}()
		}
	}
	wg.Wait()
	return res
}

// judge fills in the paper's criteria, seen through the evaluator m.
func (s *session) judge(m *model) {
	var u, d, l, k []float64
	ps, pn := 0.0, 0
	for _, c := range s.contests {
		c.lead = c.lead[:0]
		for _, x := range c.states {
			e := 2*m.win(x) - 1
			if !c.won {
				e = -e
			}
			c.lead = append(c.lead, e)
		}
		if len(c.lead) == 0 {
			continue
		}
		u, d = append(u, uncertainty(c.lead)), append(d, drama(c.lead))
		l, k = append(l, leadChange(c.lead)), append(k, killerMoves(c.lead))
		a, n := permanence(c.lead)
		ps, pn = ps+a, pn+n
	}
	s.crit = [NCrit]float64{Duration: duration(float64(s.ticks), pref), Uncertainty: mean(u), Drama: mean(d),
		LeadChange: mean(l), KillerMoves: mean(k), Permanence: ps / math.Max(1, float64(pn))}
	if s.over {
		s.crit[Completion] = 1
	}
}

func evaluate(name string, r sim.Rules, seeds, metaSeeds int, first uint64) *report {
	var gs []group
	for _, n := range []int{3, 4, 5, 6} { // what the game is for
		gs = append(gs, group{skill: sim.Regular, n: n})
	}
	main := len(gs)
	for _, n := range []int{1, 2} {
		gs = append(gs, group{skill: sim.Regular, n: n})
	}
	for _, n := range []int{3, 6} {
		gs = append(gs, group{skill: sim.Novice, n: n})
		for p := sim.Plan(0); p <= sim.All; p++ {
			k := sim.Veteran
			k.Plan = p
			gs = append(gs, group{skill: k, n: n})
		}
		for t := roles; t < nTeams; t++ {
			gs = append(gs, group{skill: sim.Veteran, n: n, team: t})
		}
	}
	res := playAll(r, gs, func(i int) int {
		if i < main {
			return seeds
		}
		return metaSeeds
	}, first)

	rep := &report{name: name}
	var cs []*contest
	for _, g := range res[:main] {
		for _, s := range g {
			rep.per = append(rep.per, s)
			cs = append(cs, s.contests...)
		}
	}
	m := fit(cs)
	won, all := map[int]float64{}, map[int]float64{}
	diedWon, died := 0.0, 0.0
	for _, s := range rep.per {
		s.judge(m)
		for _, c := range s.contests {
			all[c.no]++
			if c.won {
				won[c.no]++
			} else {
				rep.lost++
			}
			if c.died {
				died++
				if c.won {
					diedWon++
				}
			}
			rep.contests++
		}
		for i := range rep.crit {
			rep.crit[i] += s.crit[i] / float64(len(rep.per))
		}
		mins := float64(s.ticks) / 3600 * float64(len(rep.per)) * float64(s.n)
		for i, x := range s.toll {
			rep.toll[i] += x / (s.toll[0] + s.toll[1] + s.toll[2] + 1) / float64(len(rep.per))
		}
		for i, x := range s.genre {
			rep.genre[i] += x / float64(len(rep.per))
		}
		for i, x := range s.kills {
			rep.kills[i] += x
		}
		rep.both += s.both() / float64(len(rep.per))
		if s.felled {
			rep.felled += 1 / float64(len(rep.per))
		}
		rep.booms += s.booms / mins
		rep.night += s.nightT / 60 / math.Max(1, float64(len(s.contests))) / float64(len(rep.per))
		rep.share += s.nightT / float64(s.ticks) / float64(len(rep.per))
		rep.spiked += s.spiked / mins
		rep.ff += s.ff / mins
		rep.deaths += s.deaths / mins
		rep.idle += s.idleT / math.Max(1, s.dayT) / float64(len(rep.per))
		rep.dead += s.deadT / math.Max(1, s.bodyT) / float64(len(rep.per))
	}
	rep.score = score(rep.crit)
	rep.doomed = diedWon / math.Max(1, died)
	for n := 1; n <= 12 && all[n] >= 5; n++ {
		rep.winBy = append(rep.winBy, won[n]/all[n])
	}
	novice, cnt := 0.0, 0.0
	var by [sim.All + 1][]float64
	for i, g := range gs {
		for j, s := range res[i] {
			switch {
			case g.skill.Name == "regular":
				rep.minutes[g.n] = append(rep.minutes[g.n], float64(s.ticks)/3600)
			case g.team != together:
				rep.teams[g.team] = append(rep.teams[g.team], float64(s.nights))
			case g.skill.Name == "novice":
				novice += float64(s.nights)
				cnt++
			default:
				by[g.skill.Plan] = append(by[g.skill.Plan], float64(res[i][j].nights))
			}
		}
	}
	rep.novice = novice / cnt
	rep.meta = newMeta(by)
	rep.teams[together] = by[sim.All]
	return rep
}

// gain is the paired difference in the combined score to base with a 95% bootstrap interval.
func (r *report) gain(base *report) (d, lo, hi float64) {
	n := len(r.per)
	diff := make([]float64, n)
	for i := range diff {
		diff[i] = r.per[i].both() - base.per[i].both()
	}
	rng := rand.New(rand.NewPCG(1, 2))
	bs := make([]float64, 2000)
	for b := range bs {
		for range n {
			bs[b] += diff[rng.IntN(n)] / float64(n)
		}
	}
	slices.Sort(bs)
	return mean(diff), bs[50], bs[1949]
}

func (r *report) print(base *report) {
	fmt.Printf("\n%s\n  score %.3f: paper %.3f, genre %.3f", r.name, r.both, r.score, mean(r.genre[:]))
	if base != nil && base != r {
		d, lo, hi := r.gain(base)
		fmt.Printf("  gain %+.3f [%+.3f, %+.3f]", d, lo, hi)
	}
	fmt.Print("\n  ")
	for i, a := range r.crit {
		fmt.Printf("%s %.3f  ", critName[i], a)
	}
	fmt.Print("\n  ")
	for i, a := range r.genre {
		fmt.Printf("%s %.3f  ", genreName[i], a)
	}
	fmt.Print("\n  kills by: ")
	all := 0.0
	for _, x := range r.kills {
		all += x
	}
	for i, x := range r.kills {
		fmt.Printf("%s %.0f%%  ", [sim.NCauses]string{"rifle", "special", "blast", "spikes", "fire", "shovel", "boss"}[i], x/all*100)
	}
	fmt.Print("\n  minutes by players: ")
	for n, x := range r.minutes[1:] {
		fmt.Printf(" %d: %.1f ", n+1, mean(x))
	}
	v := r.meta.nights[sim.All]
	fmt.Printf("\n  nights: novice %.1f, veteran %.1f -> depth %.2f", r.novice, v, (v-r.novice)/v)
	r.meta.print()
	fmt.Print("\n  teams: ")
	for t, x := range r.teams {
		fmt.Printf("%s %.1f (se %.1f)  ", teamName[t], mean(x), stderr(x))
	}
	fmt.Printf("\n  a night takes %.0f s, nights are %.0f%% of the time", r.night, r.share*100)
	fmt.Printf("\n  day idle %.0f%%  night spent dead %.0f%%  won after a death %.0f%%", r.idle*100, r.dead*100, r.doomed*100)
	fmt.Printf("\n  per player minute: deaths %.2f  booms %.2f  santas on spikes %.2f  friendly damage %.1f", r.deaths, r.booms, r.spiked, r.ff)
	fmt.Printf("\n  damage to santas: horde %.0f%%  each other %.0f%%  fire and spikes %.0f%%   games lost with the tree %.0f%%", r.toll[0]*100, r.toll[1]*100, r.toll[2]*100, r.felled*100)
	fmt.Print("\n  nights won: ")
	for _, x := range r.winBy {
		fmt.Printf("%.0f ", x*100)
	}
	fmt.Printf("  (%d contests, %d lost)\n", r.contests, r.lost)
}

func parse(r sim.Rules, s string) sim.Rules {
	if s == "default" {
		return sim.Default
	}
	for _, kv := range strings.FieldsFunc(s, func(c rune) bool { return c == ',' || c == ' ' }) {
		k, v, _ := strings.Cut(kv, "=")
		f := reflect.ValueOf(&r).Elem().FieldByName(k)
		x, err := strconv.ParseFloat(v, 64)
		if !f.IsValid() || err != nil {
			log.Fatalf("bad rule %q", kv)
		}
		f.SetFloat(x)
	}
	return r
}

func main() {
	seeds := flag.Int("n", 40, "worlds per team size")
	first := flag.Uint64("first", 1000, "first world seed; use another range to validate")
	metaN := flag.Int("m", 20, "worlds per strategy and team size")
	set := flag.String("set", "", "variants to compare with the base, e.g. \"DawnHeal=20;DawnHeal=60 Dig=5\"; \"default\" is one too")
	skip := flag.Bool("skip", false, "do not play the base rules")
	from := flag.String("from", "default", "base rules: default or baseline")
	gens := flag.Int("evolve", 0, "tune the numbers of the base rules for this many generations of -n worlds")
	flag.Parse()
	base := sim.Default
	if *from == "baseline" {
		base = sim.Baseline
	}
	if *gens > 0 {
		evolve(parse(base, *set), *gens, *seeds, *first)
		return
	}
	t := time.Now()
	var b *report
	if !*skip {
		b = evaluate("base", base, *seeds, *metaN, *first)
		b.print(nil)
	}
	for _, v := range strings.Split(*set, ";") {
		if v = strings.TrimSpace(v); v != "" {
			evaluate(v, parse(base, v), *seeds, *metaN, *first).print(b)
		}
	}
	fmt.Printf("\n%.0f s\n", time.Since(t).Seconds())
}
