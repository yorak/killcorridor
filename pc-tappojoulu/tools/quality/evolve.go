package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"strings"

	"tappojoulu/sim"
)

// The paper evolves rules and keeps those that score well in self-play. Here the rules stay and a
// (1+1)-ES tunes their numbers, within limits that keep the game what it is meant to be: friendly
// fire that matters, a day long enough to build, a tree that can be saved and can be lost.
var limits = map[string][2]float64{
	"WaveBase": {20, 120}, "WaveGrow": {5, 30}, "Crowd": {0.5, 1}, "SpawnGap": {0.5, 2},
	"DawnHeal": {20, 60}, "Night1": {0.2, 0.6}, "Night2": {0.4, 0.8}, "Spikes": {2, 6}, "Parcels": {3, 8}, "Crates": {1, 5},
	"SpikeBite": {5, 14}, "PitHold": {2, 5}, "PitWound": {1.5, 4}, "Pace": {1, 1.8}, "Bite": {2, 6},
	"Tough": {0, 0.15}, "GunHeat": {12, 24}, "TreeHP": {250, 900}, "TreeMend": {0.05, 0.3}, "TreeCrate": {25, 80},
	"Blast": {7, 16}, "CrateTough": {1.5, 4}, "Director": {0.6, 2}, "Mishap": {0.3, 0.6}, "LastStand": {3, 8},
	"BossHealth": {0.7, 1.6}, "MineBite": {1, 4}, "Splinter": {1, 3}, "Lure": {5, 14}, "Unwrap": {2, 6},
}

// trial is how one rule set did on the same worlds as the others of its generation.
type trial struct {
	both       []float64 // per session of the regular players
	pay, level float64
}

// value adds what a mean over sessions cannot show: that the best mix of tools beats the bare gun,
// up to twice the nights, and that three and six players get to play equally long.
func (t *trial) value() float64 { return mean(t.both) + 0.1*t.pay + 0.05*t.level }

func try(r sim.Rules, seeds int, first uint64) *trial {
	var gs []group
	for _, n := range []int{3, 4, 5, 6} {
		gs = append(gs, group{skill: sim.Regular, n: n})
	}
	plans := []sim.Plan{0, sim.Pits, sim.Walls | sim.Pits, sim.Pits | sim.Mines, sim.All}
	for _, p := range plans {
		k := sim.Veteran
		k.Plan = p
		gs = append(gs, group{skill: k, n: 4})
	}
	res := playAll(r, gs, func(int) int { return seeds }, first)
	var cs []*contest
	for _, g := range res[:4] {
		for _, s := range g {
			cs = append(cs, s.contests...)
		}
	}
	m := fit(cs)
	t := &trial{}
	lo, hi := math.Inf(1), 0.0
	for _, g := range res[:4] {
		mins := 0.0
		for _, s := range g {
			s.judge(m)
			t.both = append(t.both, s.both())
			mins += float64(s.ticks)
		}
		lo, hi = math.Min(lo, mins), math.Max(hi, mins)
	}
	t.level = lo / hi
	nights := func(i int) float64 {
		x := 0.0
		for _, s := range res[4+i] {
			x += float64(s.nights+1) / float64(len(res[4+i]))
		}
		return x
	}
	mix := (nights(1) + nights(2) + nights(3) + nights(4)) / 4 // not the maximum: that would reward luck
	t.pay = math.Max(-1, math.Min(1, mix/nights(0)-1))
	return t
}

func format(r sim.Rules) string {
	var out []string
	v, b := reflect.ValueOf(r), reflect.ValueOf(sim.Default)
	for i := range v.NumField() {
		if x := v.Field(i).Float(); x != b.Field(i).Float() {
			out = append(out, fmt.Sprintf("%s=%.3g", v.Type().Field(i).Name, x))
		}
	}
	return strings.Join(out, " ")
}

func evolve(r sim.Rules, generations, seeds int, first uint64) {
	rng := rand.New(rand.NewPCG(first, 9))
	step := 0.25
	for g := range generations {
		c := r
		v := reflect.ValueOf(&c).Elem()
		for i := range v.NumField() { // in the order of the fields, so that a run can be repeated
			l, ok := limits[v.Type().Field(i).Name]
			if ok && rng.Float64() < 0.3 {
				x := v.Field(i).Float() + rng.NormFloat64()*step*(l[1]-l[0])
				v.Field(i).SetFloat(math.Max(l[0], math.Min(l[1], x)))
			}
		}
		worlds := first + uint64(g*seeds) // new ones every time, or the rules would learn them
		a, b := try(r, seeds, worlds), try(c, seeds, worlds)
		gain := b.value() - a.value()
		mark := " "
		if gain > 0.004 { // may be luck, so it has to win in other worlds too
			a, b = try(r, seeds, worlds+1<<32), try(c, seeds, worlds+1<<32)
			gain, mark = math.Min(gain, b.value()-a.value()), "-"
		}
		if gain > 0.004 {
			r, mark = c, "*"
			step = math.Min(0.35, step*1.3)
		} else {
			step = math.Max(0.08, step*0.93)
		}
		fmt.Printf("%s %3d  old %.3f (pay %+.2f level %.2f)  new %.3f (pay %+.2f level %.2f)  step %.2f  %s\n",
			mark, g, a.value(), a.pay, a.level, b.value(), b.pay, b.level, step, format(r))
	}
}
