package runeset

import (
	"math/rand/v2"
	"slices"
	"testing"
	"unicode"
)

func TestOf(t *testing.T) {
	got := Of(Range{'d', 'f'}, Range{'a', 'b'}, Range{'c', 'c'}, Range{'x', 'z'}, Range{'y', 'y'}, Range{'9', '0'})
	if want := (Set{{'a', 'f'}, {'x', 'z'}}); !slices.Equal(got, want) || got.Size() != 9 {
		t.Errorf("%c", got)
	}
}

// Every operation agrees with asking for each character.
func TestOperations(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	some := func() Set {
		var rs []Range
		for range rnd.IntN(6) {
			lo := rune(rnd.IntN(60))
			rs = append(rs, Range{lo, lo + rune(rnd.IntN(8))})
		}
		return Of(rs...)
	}
	for range 500 {
		a, b := some(), some()
		and, or, not := a.And(b), Union(a, b), a.Not()
		for r := range rune(80) {
			if and.Has(r) != (a.Has(r) && b.Has(r)) || or.Has(r) != (a.Has(r) || b.Has(r)) || not.Has(r) == a.Has(r) {
				t.Fatalf("%v %v at %d", a, b, r)
			}
		}
		if a.Size()+not.Size() != Max+1 {
			t.Fatalf("%v: sizes", a)
		}
	}
}

func TestTable(t *testing.T) {
	s := Table(unicode.Lu)
	for r := range rune(0x3000) {
		if s.Has(r) != unicode.Is(unicode.Lu, r) {
			t.Fatalf("%U", r)
		}
	}
}

func TestPick(t *testing.T) {
	for _, x := range []struct {
		set  Set
		want rune
	}{{Runes('\n', '5', 'q'), 'q'}, {Runes('\n', '-'), '-'}, {Runes('\n'), '\n'}, {Set{{0, Max}}, 'a'}} {
		if got, ok := x.set.Pick(); !ok || got != x.want {
			t.Errorf("%v: %q", x.set, got)
		}
	}
	if _, ok := (Set{}).Pick(); ok {
		t.Error("picked from nothing")
	}
}

func TestFold(t *testing.T) {
	s := Of(Range{'a', 'c'}, Range{'K', 'K'}).Fold()
	for _, r := range "abcABCkK\u212a" {
		if !s.Has(r) {
			t.Errorf("no %q", r)
		}
	}
	if s.Has('d') || Fold('k') != Fold('\u212a') || Fold('a') == Fold('b') {
		t.Error("fold")
	}
}
