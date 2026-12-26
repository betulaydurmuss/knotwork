package nfa

import (
	"errors"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
	"github.com/betulaydurmuss/knotwork/internal/vm"
)

func build(t testing.TB, pattern string) *NFA {
	t.Helper()
	tr, err := syntax.Parse(pattern, "")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Build(tr, false)
	if err != nil {
		t.Fatalf("%s: %v", pattern, err)
	}
	return a
}

func TestBuildRefuses(t *testing.T) {
	for pattern, want := range map[string]error{`(a)\1`: ErrMemory, "(?=a)": ErrMemory, "(?>a)": ErrMemory, "a++": ErrMemory, "(a??){2,3}": ErrEmpty, "((a{50}){50}){50}": ErrLarge} {
		tr, err := syntax.Parse(pattern, "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Build(tr, false); !errors.Is(err, want) {
			t.Errorf("%s: %v", pattern, err)
		}
		if _, err := Build(tr, true); err != nil && !errors.Is(want, ErrLarge) {
			t.Errorf("loose %s: %v", pattern, err)
		}
	}
}

// Both engines find the same matches in patterns made at random.
func TestAgainstBacktracking(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	pick := func(s ...string) string { return s[rnd.IntN(len(s))] }
	var some func(d int) string
	some = func(d int) string {
		switch k := rnd.IntN(9); {
		case d > 3 || k < 3:
			return pick("a", "b", "c", ".", "[ab]", "[^a]")
		case k == 3:
			return pick("^", "$", `\b`, `\B`, "")
		case k == 4:
			return "(" + some(d+1) + "|" + some(d+1) + ")"
		case k < 7:
			return some(d+1) + some(d+1)
		}
		return "(?:" + some(d+1) + ")" + pick("*", "+", "?", "{2}", "{1,3}", "{2,}") + pick("", "", "?")
	}
	found := 0
	for range 4000 {
		pattern := some(0)
		p, err := prog.Make(pattern, "")
		if err != nil {
			t.Fatalf("%s: %v", pattern, err)
		}
		var b strings.Builder
		for range rnd.IntN(9) {
			b.WriteString(pick("a", "b", "c", " "))
		}
		text := []rune(b.String())
		res, err := vm.Match(p, text, 0, vm.Options{Limit: 50000})
		if err != nil {
			continue
		}
		a, err := Build(p.Tree, false)
		if errors.Is(err, ErrEmpty) {
			continue
		} else if err != nil {
			t.Fatal(err)
		}
		want := []int{-1, -1}
		if res.Groups != nil {
			want = res.Groups
			found++
		}
		if got := a.Run(text); got.From != want[0] || got.To != want[1] || len(got.Ways) == 0 {
			t.Errorf("%s in %q: %+v, want %v", pattern, b.String(), got, want[:2])
		}
	}
	if found < 1000 {
		t.Error("too few matches to mean anything:", found)
	}
}

func TestStepsGrowWithTheText(t *testing.T) {
	a := build(t, "^(a+)+$")
	one, ten := a.Run([]rune(strings.Repeat("a", 100)+"!")).Steps, a.Run([]rune(strings.Repeat("a", 1000)+"!")).Steps
	if ten > 11*one {
		t.Errorf("%d steps, then %d", one, ten)
	}
}
