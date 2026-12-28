package sim

import (
	"math"
	"math/rand/v2"
	"slices"
)

const (
	brainIn  = 12
	brainHid = 4
	// BrainSize is how many numbers a Brain has.
	BrainSize = (brainIn+1)*brainHid + brainHid
)

// Brain is a small neural network that corrects how a bot judges a step: twelve inputs, four neurons,
// one opinion. It adds to the advisors of Policy, so all zeros is the bot without it. tools/playtest -train
// evolves it.
type Brain [BrainSize]float64

func (n *Brain) judge(x *[brainIn]float64) (v float64) {
	k := 0
	for h := range brainHid {
		s := n[k]
		k++
		for _, xi := range x {
			s += n[k] * xi
			k++
		}
		v += n[BrainSize-brainHid+h] * math.Tanh(s)
	}
	return
}

// Clone copies a bot; from here on its luck depends on seed.
func (b *Bot) Clone(seed uint64) *Bot {
	o := *b
	o.rng = rand.New(rand.NewPCG(seed, 78))
	o.lane, o.queue = slices.Clone(b.lane), slices.Clone(b.queue)
	return &o
}
