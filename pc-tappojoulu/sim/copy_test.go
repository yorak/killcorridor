package sim

import (
	"math/rand/v2"
	"reflect"
	"testing"
	"unsafe"
)

// shared finds memory that can be changed through both a and b.
func shared(a, b reflect.Value, path string, seen map[unsafe.Pointer]bool) string {
	switch a.Kind() {
	case reflect.Pointer:
		if a.IsNil() || b.IsNil() || path == ".rng" {
			return ""
		}
		if a.Pointer() == b.Pointer() {
			return path
		}
		if seen[a.UnsafePointer()] {
			return ""
		}
		seen[a.UnsafePointer()] = true
		return shared(a.Elem(), b.Elem(), path, seen)
	case reflect.Struct:
		for i := range a.NumField() {
			if s := shared(a.Field(i), b.Field(i), path+"."+a.Type().Field(i).Name, seen); s != "" {
				return s
			}
		}
	case reflect.Slice:
		if a.Len() > 0 && b.Len() > 0 && a.Pointer() == b.Pointer() {
			return path
		}
		fallthrough
	case reflect.Array:
		switch a.Type().Elem().Kind() {
		case reflect.Pointer, reflect.Struct, reflect.Slice, reflect.Array:
			for i := range min(a.Len(), b.Len()) {
				if s := shared(a.Index(i), b.Index(i), path+"[]", seen); s != "" {
					return s
				}
			}
		}
	}
	return ""
}

func TestCloneLivesItsOwnLife(t *testing.T) {
	for seed := range uint64(4) {
		w := New(seed + 40)
		var bots []*Bot
		for i := range 4 {
			w.AddPlayer()
			bots = append(bots, NewBot(Skills[i%3], uint64(i)))
		}
		in := make([]Input, 4)
		r := rand.New(rand.NewPCG(seed, 1))
		for w.Phase != Over && w.Tick < 5*3600 {
			for i, b := range bots {
				in[i] = b.Think(w, w.Players[i])
			}
			if w.Tick%997 == 0 {
				o := w.Clone()
				if s := shared(reflect.ValueOf(w), reflect.ValueOf(o), "", map[unsafe.Pointer]bool{}); s != "" {
					t.Fatalf("tick %d: the copy shares %s", w.Tick, s)
				}
				was := w.Hash()
				if o.Hash() != was {
					t.Fatalf("tick %d: the copy differs", w.Tick)
				}
				a := w.Clone()
				for range 300 { // hammer on random buttons
					for i := range in {
						in[i] = Input{MX: float64(r.IntN(3) - 1), MY: float64(r.IntN(3) - 1), Fire: r.IntN(2) == 0, Use: r.IntN(3) == 0, Grenade: r.IntN(40) == 0, Dash: r.IntN(30) == 0}
					}
					o.Update(in)
					a.Update(in)
					if a.Hash() != o.Hash() {
						t.Fatalf("tick %d: two copies went different ways", o.Tick)
					}
				}
				if w.Hash() != was {
					t.Fatalf("tick %d: the copy changed the original", w.Tick)
				}
				for i, b := range bots {
					in[i] = b.Think(w, w.Players[i])
				}
			}
			w.Update(in)
		}
	}
}
