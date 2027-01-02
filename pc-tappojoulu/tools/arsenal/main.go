// Command arsenal measures what each weapon is worth, and the mecha: how many nights a team of bots that only
// shoots lasts with the pistol and the teeth, and how many
// more if everybody has one of these, as good as new, at every dusk and nothing else.
package main

import (
	"flag"
	"fmt"
	"math"
	"runtime"
	"sync"

	"tappojoulu/sim"
)

// mecha stands for one of those at every dusk, next to the tree, besides what Santa brings.
const mecha = int(sim.NWeapons)

func main() {
	n := flag.Int("n", 32, "worlds for each")
	team := flag.Int("players", 2, "Santas")
	level := flag.Int("level", 1, "bots: 0 novice, 1 regular, 2 veteran")
	flag.Parse()
	all := []int{-1}
	for k := range mecha + 1 {
		if k != sim.WPistol && k != sim.TBite && k != sim.TBaubles {
			all = append(all, k)
		}
	}
	nights := make([][]float64, len(all))
	lane := make(chan bool, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, k := range all {
		nights[i] = make([]float64, *n)
		for s := range *n {
			lane <- true
			wg.Add(1)
			go func() {
				defer func() { <-lane; wg.Done() }()
				nights[i][s] = play(k, *team, *level, uint64(7000+s))
			}()
		}
	}
	wg.Wait()
	for tier := range sim.Tiers + 1 {
		for i, k := range all {
			name, t := "nothing", 0
			if k == mecha {
				name, t = "SANTA MECHA", sim.Tiers
			} else if k >= 0 {
				name, t = sim.WeaponNames[k], sim.Tier[k]
			}
			if t != tier {
				continue
			}
			d, v := 0.0, 0.0 // the same worlds, so compare them one by one
			a := 0.0
			for s, x := range nights[i] {
				a += x / float64(*n)
				d += (x - nights[0][s]) / float64(*n)
			}
			for s, x := range nights[i] {
				v += (x - nights[0][s] - d) * (x - nights[0][s] - d)
			}
			fmt.Printf("tier %d  %-26s %5.2f nights  %+5.2f ±%.2f\n", t, name, a, d, math.Sqrt(v)/float64(*n))
		}
	}
}

func play(k, team, level int, seed uint64) float64 {
	skill := sim.Skills[level]
	skill.Plan = 0
	w := sim.New(seed)
	var bots []*sim.Bot
	for i := range team {
		w.AddPlayer()
		bots = append(bots, sim.NewBot(skill, seed*8+uint64(i)))
	}
	in := make([]sim.Input, team)
	was := w.Phase
	for w.Phase != sim.Over && w.Tick < 120*60*sim.TPS {
		for i, b := range bots {
			in[i] = b.Think(w, w.Players[i])
		}
		w.Update(in)
		if w.Phase == sim.Night && was != sim.Night {
			if k == mecha {
				w.GiveMecha()
			}
			for _, p := range w.Players {
				w.Strip(p)
				if k >= 0 && k != mecha {
					w.Give(p, k)
				}
			}
		}
		was = w.Phase
	}
	return float64(w.Survived)
}
