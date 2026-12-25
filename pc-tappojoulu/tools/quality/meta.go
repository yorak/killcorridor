package main

import (
	"fmt"
	"math"

	"tappojoulu/sim"
)

// meta is what the paper does not cover: whether there are strategies worth finding. Veterans play
// every combination of tools (a full 2^3 factorial, on the same worlds).
type meta struct {
	nights   [sim.All + 1]float64
	worth    [3]float64 // what a tool adds, averaged over the other choices, relative to the mean
	se       [3]float64
	synergy, // what all tools add beyond the sum of what each adds to the bare gun
	combo float64 // what the best mix gains over the best single tool
	viable int // strategies within 20% of the best
}

func newMeta(by [sim.All + 1][]float64) (m meta) {
	all := 0.0
	best, single := 0.0, 0.0
	for p := range by {
		m.nights[p] = mean(by[p])
		all += m.nights[p] / float64(len(by))
		best = math.Max(best, m.nights[p])
		if p&(p-1) == 0 {
			single = math.Max(single, m.nights[p])
		}
	}
	for t := range m.worth {
		var d []float64 // per world
		for j := range by[0] {
			x := 0.0
			for p := range by {
				if p>>t&1 > 0 {
					x += by[p][j] / 4
				} else {
					x -= by[p][j] / 4
				}
			}
			d = append(d, x/all)
		}
		m.worth[t] = mean(d)
		for _, x := range d {
			m.se[t] += (x - m.worth[t]) * (x - m.worth[t])
		}
		m.se[t] = math.Sqrt(m.se[t]) / float64(len(d))
	}
	n := m.nights
	m.synergy = (n[sim.All] - n[0] - (n[sim.Walls] - n[0]) - (n[sim.Pits] - n[0]) - (n[sim.Mines] - n[0])) / all
	m.combo = best/single - 1
	for _, x := range n {
		if x > 0.8*best {
			m.viable++
		}
	}
	return
}

func (m *meta) print() {
	fmt.Print("\n  plans: ")
	for p, x := range m.nights {
		fmt.Printf("%v %.1f  ", sim.Plan(p), x)
	}
	fmt.Print("\n  worth: ")
	for t, x := range m.worth {
		fmt.Printf("%s %+.0f%% (se %.0f)  ", [3]string{"walls", "pits", "mines"}[t], x*100, m.se[t]*100)
	}
	fmt.Printf("synergy %+.0f%%  best mix over best single tool %+.0f%%  viable plans %d/8", m.synergy*100, m.combo*100, m.viable)
}
