package main

import "math"

const nFeat = 9

// state is what the evaluator sees of the battlefield once per move.
type state [nFeat]float64

// model is a logistic regression: the chance that the Santas see the morning.
type model struct{ w, mean, sd state }

func (m *model) win(x state) float64 {
	s := m.w[0]
	for i := 1; i < nFeat; i++ {
		s += m.w[i] * (x[i] - m.mean[i]) / m.sd[i]
	}
	return 1 / (1 + math.Exp(-s))
}

// fit runs Newton's method with a small ridge. Every contest weighs the same, however long.
func fit(cs []*contest) *model {
	m := &model{}
	n := 0.0
	for _, c := range cs {
		for _, x := range c.states {
			n++
			for i := range x {
				m.mean[i] += x[i]
				m.sd[i] += x[i] * x[i]
			}
		}
	}
	for i := range m.sd {
		m.mean[i] /= n
		m.sd[i] = math.Sqrt(math.Max(1e-9, m.sd[i]/n-m.mean[i]*m.mean[i]))
	}
	for range 12 {
		var g state
		var h [nFeat][nFeat]float64
		for i := range nFeat {
			g[i] = -0.02 * m.w[i]
			h[i][i] = 0.02
		}
		g[0], h[0][0] = 0, 1e-6
		for _, c := range cs {
			k := 1 / float64(len(c.states))
			y := 0.0
			if c.won {
				y = 1
			}
			for _, s := range c.states {
				p := m.win(s)
				var x state
				x[0] = 1
				for i := 1; i < nFeat; i++ {
					x[i] = (s[i] - m.mean[i]) / m.sd[i]
				}
				for i := range x {
					g[i] += k * (y - p) * x[i]
					for j := range x {
						h[i][j] += k * p * (1 - p) * x[i] * x[j]
					}
				}
			}
		}
		d := solve(h, g)
		for i := range d {
			m.w[i] += math.Max(-2, math.Min(2, d[i]))
		}
	}
	return m
}

func solve(a [nFeat][nFeat]float64, b state) state {
	for i := range nFeat {
		p := i
		for r := i + 1; r < nFeat; r++ {
			if math.Abs(a[r][i]) > math.Abs(a[p][i]) {
				p = r
			}
		}
		a[i], a[p], b[i], b[p] = a[p], a[i], b[p], b[i]
		for r := i + 1; r < nFeat; r++ {
			f := a[r][i] / a[i][i]
			for c := i; c < nFeat; c++ {
				a[r][c] -= f * a[i][c]
			}
			b[r] -= f * b[i]
		}
	}
	for i := nFeat - 1; i >= 0; i-- {
		for c := i + 1; c < nFeat; c++ {
			b[i] -= a[i][c] * b[c]
		}
		b[i] /= a[i][i]
	}
	return b
}
