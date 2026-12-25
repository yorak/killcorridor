package main

import "math"

// Criteria from C. Browne and F. Maire, "Evolutionary Game Design", IEEE Trans. Computational
// Intelligence and AI in Games. The paper scores two-player board games. Here one night is one
// contest, Santas against the horde, a "move" is two seconds, and the board evaluation is a win
// probability fitted to self-play (see model.go), scaled to -1..1.
//
// The paper gives formulas for completion, duration, drama and uncertainty. It names lead change,
// permanence and killer moves without defining them, so those three definitions are ours.
const (
	Completion = iota
	Duration
	Uncertainty
	Drama
	LeadChange
	Permanence
	KillerMoves
	NCrit
)

var critName = [NCrit]string{"completion", "duration", "uncertainty", "drama", "lead change", "permanence", "killer moves"}

// The paper does not print its regression weights. These are the rises in prediction error when a
// criterion is left out, read off its Fig. 10 in percentage points. Lead change counts against.
var critWeight = [NCrit]float64{10, 8, 36, 4, -23, 15, 10}

// score is the weighted sum (eq. 6), shifted and scaled so that all criteria
// at their best give 1.
func score(a [NCrit]float64) float64 {
	s, neg, sum := 0.0, 0.0, 0.0
	for i, w := range critWeight {
		s += w * a[i]
		sum += math.Abs(w)
		if w < 0 {
			neg -= w
		}
	}
	return (s + neg) / sum
}

// duration is eq. 3 for one game; it cannot go below 0.
func duration(m, pref float64) float64 { return math.Max(0, 1-math.Abs(pref-m)/pref) }

// The functions below take the lead history of the side that won in the end, -1..1.

// uncertainty is eq. 5 for one contest: how far the lead stays below a straight line to victory.
func uncertainty(lead []float64) float64 {
	const S = 100
	u := 0.0
	for s := range S {
		t := float64(s) / S
		u += math.Min(1, t-lead[int(t*float64(len(lead)))])
	}
	return u / S
}

// drama is eq. 4 for one contest: how deep the eventual winner was behind, when behind. The lead
// is halved because the paper's evaluations of the two sides each lie in 0..1.
func drama(lead []float64) float64 {
	s, n := 0.0, 0
	for _, l := range lead {
		if l < 0 {
			s += math.Sqrt(-l / 2)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return s / float64(n)
}

// leadChange is the share of moves that turn the lead around.
func leadChange(lead []float64) float64 {
	n := 0
	for i := 1; i < len(lead); i++ {
		if lead[i]*lead[i-1] < 0 {
			n++
		}
	}
	return float64(n) / math.Max(1, float64(len(lead)-1))
}

// permanence is how much of a big swing (over 0.1 in one move) still stands three moves later.
func permanence(lead []float64) (sum float64, n int) {
	for i := 1; i+3 < len(lead); i++ {
		if d := lead[i] - lead[i-1]; math.Abs(d) > 0.1 {
			sum += math.Max(0, math.Min(1, (lead[i+3]-lead[i-1])/d))
			n++
		}
	}
	return
}

// killerMoves is the biggest swing of the contest within two moves, 0..1.
func killerMoves(lead []float64) float64 {
	m := 0.0
	for i := 2; i < len(lead); i++ {
		m = math.Max(m, math.Abs(lead[i]-lead[i-2]))
	}
	return m / 2
}
