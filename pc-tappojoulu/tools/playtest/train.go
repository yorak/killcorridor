package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"sync"
	"time"

	"tappojoulu/sim"
)

// all runs f(0) ... f(n-1) on all cores.
func all(n int, f func(i int)) {
	var wg sync.WaitGroup
	lane := make(chan bool, runtime.NumCPU())
	for i := range n {
		wg.Add(1)
		lane <- true
		go func() { f(i); <-lane; wg.Done() }()
	}
	wg.Wait()
}

// dusk is the beginning of a night, with everything that was built for it.
type dusk struct {
	w    *sim.World
	bots []*sim.Bot
}

func dusks(sessions int, first uint64) (ds []dusk) {
	by := make([][]dusk, sessions)
	all(sessions, func(i int) {
		w := sim.NewWith(first+uint64(i), rules)
		k := sim.Veteran
		k.Style = sim.Style(i) % sim.NStyles
		n := 2 + i/4%5
		bots := make([]*sim.Bot, n)
		for j := range bots {
			w.AddPlayer()
			bots[j] = sim.NewBot(k, uint64(i*8+j))
		}
		in := make([]sim.Input, n)
		for w.Phase != sim.Over && w.NightNo < 12 {
			for j, b := range bots {
				in[j] = b.Think(w, w.Players[j])
			}
			w.Update(in)
			for _, e := range w.Events {
				if e.Kind == sim.EvNight && e.N > 2 { // the first ones teach nothing
					d := dusk{w: w.Clone()}
					for _, b := range bots {
						d.bots = append(d.bots, b.Clone(uint64(e.N)))
					}
					by[i] = append(by[i], d)
				}
			}
		}
	})
	for _, b := range by {
		ds = append(ds, b...)
	}
	return
}

// night plays one night with this brain: how much of the team, the tree and the horde is left.
func (d *dusk) night(brain *sim.Brain, seed uint64) float64 {
	w := d.w.Clone()
	bots := make([]*sim.Bot, len(d.bots))
	for i, b := range d.bots {
		bots[i] = b.Clone(seed*8 + uint64(i))
		bots[i].Brain = brain
	}
	in := make([]sim.Input, len(bots))
	all := float64(w.ToSpawn)
	hp := 0.0
	n := 0
	for w.Phase == sim.Night && n < 3*60*sim.TPS {
		for i, b := range bots {
			in[i] = b.Think(w, w.Players[i])
		}
		w.Update(in)
		n++
		if w.Phase == sim.Night {
			hp = 0
			for _, p := range w.Players {
				hp += float64(max(0, p.HP)) / 100 / float64(len(w.Players))
			}
		}
	}
	v := 0.5 * hp
	if w.TreeMax > 0 {
		v += 0.3 * float64(w.TreeHP) / float64(w.TreeMax)
	}
	if w.Phase == sim.Day {
		return v + 1
	}
	return v + 0.5*(1-float64(w.ToSpawn+len(w.Zombies))/(all+1))
}

// train is an evolution strategy with mirrored steps (Salimans et al. 2017) and the same nights
// for the whole generation.
func train(gens int, first uint64) {
	began := time.Now()
	const pairs, nights, sigma = 12, 24, 0.15
	ds := dusks(64, first+100000)
	n, keep := len(ds), ds[:0]
	base := make([]float64, n)
	all(n, func(i int) { base[i] = ds[i].night(nil, 1) })
	for i, d := range ds {
		if base[i] < 1.5 { // the easy ones teach nothing
			keep = append(keep, d)
		}
	}
	ds = keep
	fmt.Println(len(ds), "nights to learn from, of", n)
	rng := rand.New(rand.NewPCG(first, 1))
	var mean, m, v sim.Brain
	for i := range mean { // the last weights are 0: no opinion yet
		if i < sim.BrainSize-4 {
			mean[i] = rng.NormFloat64() * 0.4
		}
	}
	test := func(b *sim.Brain) float64 { // the same 80 nights all the time, only to look at
		s := make([]float64, 80)
		all(len(s), func(i int) { s[i] = ds[i*len(ds)/len(s)].night(b, 99) })
		x := 0.0
		for _, y := range s {
			x += y / float64(len(s))
		}
		return x
	}
	fmt.Printf("without: %.3f\n", test(nil))
	for g := 1; g <= gens; g++ {
		var steps [pairs]sim.Brain
		var pick [nights]int
		for i := range pick {
			pick[i] = rng.IntN(len(ds))
		}
		for i := range steps {
			for j := range steps[i] {
				steps[i][j] = rng.NormFloat64()
			}
		}
		got := make([]float64, 2*pairs*nights)
		all(len(got), func(i int) {
			k, night := i/nights, i%nights
			b := mean
			for j := range b {
				b[j] += sigma * float64(1-k%2*2) * steps[k/2][j]
			}
			got[i] = ds[pick[night]].night(&b, uint64(g))
		})
		var grad sim.Brain
		scale := 0.0
		var diff [pairs]float64
		for k := range diff {
			for i := range nights {
				diff[k] += (got[2*k*nights+i] - got[(2*k+1)*nights+i]) / nights
			}
			scale += diff[k] * diff[k] / pairs
		}
		scale = math.Sqrt(scale) + 1e-9
		for k := range steps {
			for j := range grad {
				grad[j] += diff[k] / scale * steps[k][j] / pairs
			}
		}
		for j := range mean { // Adam
			m[j] = 0.9*m[j] + 0.1*grad[j]
			v[j] = 0.99*v[j] + 0.01*grad[j]*grad[j]
			t := float64(g)
			mean[j] += 0.03 * m[j] / (1 - math.Pow(0.9, t)) / (math.Sqrt(v[j]/(1-math.Pow(0.99, t))) + 1e-8)
		}
		if g%5 == 0 || g == gens {
			fmt.Printf("generation %d: %.3f  %.0f s\n", g, test(&mean), time.Since(began).Seconds())
			f, _ := json.Marshal(mean)
			if err := os.WriteFile("brain.json", f, 0o644); err != nil {
				log.Fatal(err)
			}
		}
	}
}

// compare plays whole sessions in the same worlds with and without the brain.
func compare(file string, worlds int, first uint64) {
	var b sim.Brain
	f, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(f, &b)
	}
	if err != nil {
		log.Fatal(err)
	}
	for s := range sim.NStyles {
		d := make([]float64, worlds)
		got := make([][2]float64, worlds)
		all(2*worlds, func(i int) {
			k := sim.Veteran
			k.Style = s
			if i%2 == 1 {
				k.Brain = &b
			}
			got[i/2][i%2] = play(first+uint64(i/2), 2+i/2%5, k).nights
		})
		var m [2]float64
		md, v := 0.0, 0.0
		for i, g := range got {
			d[i] = g[1] - g[0]
			md += d[i] / float64(worlds)
			m[0] += g[0] / float64(worlds)
			m[1] += g[1] / float64(worlds)
		}
		for _, x := range d {
			v += (x - md) * (x - md)
		}
		fmt.Printf("%-9v %.2f nights without, %.2f with the brain: %+.2f ±%.2f\n", s, m[0], m[1], md, math.Sqrt(v)/float64(worlds))
	}
}
