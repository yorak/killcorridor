package sim

import "testing"

// BenchmarkNight is one tick of a night with a hundred monsters and six Santas; BenchmarkBots is what six bots think.
func night7() (*World, []*Bot) {
	w := New(3)
	bots := make([]*Bot, 6)
	for i := range bots {
		w.AddPlayer()
		bots[i] = NewBot(Veteran, uint64(i))
	}
	in := make([]Input, 6)
	for len(w.Zombies) < 70 && w.Phase != Over {
		for i, b := range bots {
			in[i] = b.Think(w, w.Players[i])
		}
		w.Update(in)
	}
	return w, bots
}

func BenchmarkNight(b *testing.B) {
	w, bots := night7()
	c := w.Clone()
	in := make([]Input, 6)
	b.ResetTimer()
	for i := range b.N {
		if i%600 == 0 || c.Phase == Over {
			b.StopTimer()
			c = w.Clone()
			b.StartTimer()
		}
		b.StopTimer()
		if i%2 == 0 {
			for k, bot := range bots {
				in[k] = bot.Think(c, c.Players[k])
			}
		}
		b.StartTimer()
		c.Update(in)
	}
}
