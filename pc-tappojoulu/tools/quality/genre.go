package main

import (
	"math"

	"tappojoulu/sim"
)

// The paper is about board games. These criteria are our own, for what a co-op run-and-gun game is
// supposed to deliver and the paper does not look at. All are 0..1, more is better, and they weigh
// the same, because there is nothing to fit weights to.
const (
	Action     = iota // share of a living Santa's night with a monster within 90 pixels
	Alive             // share of the night not spent dead
	Glory             // how evenly the kills are shared, as normalised entropy
	Escalation        // incidents in the second half of the session, relative to both halves
	Shaves            // share of survived nights that nearly went wrong
	Variety           // how many ways to kill are in use, as normalised entropy
	NGenre
)

var genreName = [NGenre]string{"action", "alive", "shared glory", "escalation", "close shaves", "kill variety"}

func evenness(xs []float64) float64 {
	sum, h := 0.0, 0.0
	for _, x := range xs {
		sum += x
	}
	if sum == 0 || len(xs) < 2 {
		return 0
	}
	for _, x := range xs {
		if x > 0 {
			h -= x / sum * math.Log(x/sum)
		}
	}
	return h / math.Log(float64(len(xs)))
}

// incident tells whether e is an accident, a bang or a splash worth talking about.
func incident(e sim.Event) bool {
	switch e.Kind {
	case sim.EvBoom, sim.EvImpale, sim.EvFall, sim.EvDie, sim.EvLit, sim.EvSlam, sim.EvIgnite:
		return true
	}
	return false
}

// escalation is per minute, so that a long second half does not count for more.
func escalation(at []int, end int) float64 {
	late := 0.0
	for _, t := range at {
		if t*2 > end {
			late++
		}
	}
	return late / math.Max(1, float64(len(at)))
}

// shaved tells whether a night in progress has come close to being lost.
func shaved(w *sim.World) bool {
	if w.TreeMax > 0 && w.TreeHP*3 < w.TreeMax {
		return true
	}
	for _, p := range w.Players {
		if p.Dead || p.HP < 25 {
			return true
		}
	}
	return false
}
