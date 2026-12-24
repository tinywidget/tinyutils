package mines

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestRestore(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for n := range 300 {
		g := New(4+r.IntN(5), 4+r.IntN(7), 12)
		for range 1 + r.IntN(12) {
			if i := r.IntN(len(g.Cells)); r.IntN(3) == 0 {
				g.Flag(i)
			} else {
				g.Dig(i, uint64(n))
			}
		}
		got := Restore(g.Append(nil), g.Mines)
		if g.Over() {
			if got != nil {
				t.Fatal("restored a game that is over")
			}
			continue
		}
		if got == nil {
			t.Fatal("not restored")
		}
		g.todo, got.todo = nil, nil
		if !reflect.DeepEqual(g, got) {
			t.Fatalf("%+v became %+v", g, got)
		}
	}
}

func TestRestoreDamaged(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	g := New(8, 10, 12)
	g.Dig(20, 1)
	good := g.Append(nil)
	for range 20000 {
		b := append([]byte(nil), good[:r.IntN(len(good)+1)]...)
		for i := range b {
			if r.IntN(20) == 0 {
				b[i] = byte(r.IntN(9))
			}
		}
		if g := Restore(b, 12); g != nil {
			for i := range g.Cells {
				g.Dig(i, 1) // must not fail
			}
		}
	}
}
