// Command playtest lets teams of bots with different strategies play the same worlds, and tells where they get stuck.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"tappojoulu/sim"
)

type result struct {
	nights       float64
	stuck, laden float64 // share of the building stages that bots stood still, and stood still with something in hand
	placed       [3]float64
	spiked       float64 // share of the kills that are the work of spikes
}

var rules = sim.Default

// tweak changes rules, e.g. "Stakes=12 WaveBase=30".
func tweak(s string) {
	for _, kv := range strings.Fields(s) {
		k, v, _ := strings.Cut(kv, "=")
		f := reflect.ValueOf(&rules).Elem().FieldByName(k)
		x, err := strconv.ParseFloat(v, 64)
		if !f.IsValid() || err != nil {
			log.Fatalf("bad rule %q", kv)
		}
		f.SetFloat(x)
	}
}

func play(seed uint64, n int, k sim.Skill) (r result) {
	w := sim.NewWith(seed, rules)
	bots := make([]*sim.Bot, n)
	for i := range bots {
		w.AddPlayer()
		bots[i] = sim.NewBot(k, seed*8+uint64(i))
	}
	in := make([]sim.Input, n)
	at := make([][2]float64, n)
	day := 0.0
	for w.Phase != sim.Over && w.Tick < 45*60*sim.TPS {
		for i, b := range bots {
			in[i] = b.Think(w, w.Players[i])
		}
		w.Update(in)
		if w.Phase == sim.Day && w.Tick%60 == 0 {
			for i, p := range w.Players {
				if p.Ready || p.Dead || w.Stage == sim.StageGifts {
					continue
				}
				day++
				if math.Hypot(p.X-at[i][0], p.Y-at[i][1]) < 2 {
					r.stuck++
					if p.Carry > 0 && !p.HasShovel() {
						r.laden++
					}
				}
				at[i] = [2]float64{p.X, p.Y}
			}
		}
		for _, e := range w.Events {
			if e.Kind == sim.EvNight {
				for _, t := range w.Map {
					switch t {
					case sim.Wood:
						r.placed[0]++
					case sim.Spike:
						r.placed[1]++
					case sim.Parcel:
						r.placed[2]++
					}
				}
			}
		}
	}
	r.nights = float64(w.Survived)
	r.spiked = float64(w.KillsBy[sim.BySpikes]) / max(1, float64(w.Kills))
	r.stuck /= max(1, day)
	r.laden /= max(1, day)
	for i := range r.placed {
		r.placed[i] /= max(1, float64(w.NightNo))
	}
	return
}

func main() {
	worlds := flag.Int("n", 24, "worlds per team")
	first := flag.Uint64("first", 5000, "first world")
	set := flag.String("set", "", "rules to change, e.g. \"Stakes=12 WaveBase=30\"")
	brief := flag.Bool("brief", false, "one line, with the share of kills by spikes: four players only, unless -players says otherwise")
	team := flag.Int("players", 0, "just teams of this size, 1-6")
	only := flag.String("only", "", "just this plan, e.g. line")
	flag.Parse()
	rules.Director = 0
	tweak(*set)
	t := time.Now()
	for _, sk := range sim.Skills {
		if *brief {
			fmt.Printf("  %s", sk.Name)
		}
		for _, n := range []int{1, 2, 4, 6} {
			if *team > 0 && n != *team || *team == 0 && *brief && n != 4 {
				continue
			}
			for s := range sim.NStyles + 1 {
				k := sk
				k.Style = s % sim.NStyles
				name := k.Style.String()
				if s == sim.NStyles {
					k.Plan, name = 0, "guns only"
				}
				if *only != "" && *only != name {
					continue
				}
				rs := make([]result, *worlds)
				var wg sync.WaitGroup
				lane := make(chan bool, runtime.NumCPU())
				for i := range rs {
					wg.Add(1)
					lane <- true
					go func() { rs[i] = play(*first+uint64(i), n, k); <-lane; wg.Done() }()
				}
				wg.Wait()
				var m result
				v, f := 0.0, float64(len(rs))
				for _, r := range rs {
					m.nights += r.nights / f
					m.stuck += r.stuck / f
					m.laden += r.laden / f
					m.spiked += r.spiked / f
					for i := range m.placed {
						m.placed[i] += r.placed[i] / f
					}
				}
				for _, r := range rs {
					v += (r.nights - m.nights) * (r.nights - m.nights)
				}
				if *brief {
					fmt.Printf("  %s %.1f ±%.1f (%.0f%%)", name, m.nights, math.Sqrt(v)/f, m.spiked*100)
					continue
				}
				fmt.Printf("%-8s %d %-9s %5.2f ±%.2f nights  still %2.0f%% (laden %2.0f%%)  spikes kill %2.0f%%  at nightfall %4.1f walls %4.1f spikes %4.1f lights\n",
					sk.Name, n, name, m.nights, math.Sqrt(v)/f, m.stuck*100, m.laden*100, m.spiked*100, m.placed[0], m.placed[1], m.placed[2])
			}
		}
	}
	fmt.Printf("  %.0f s\n", time.Since(t).Seconds())
}
