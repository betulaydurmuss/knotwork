package nfa

import (
	"errors"
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/syntax"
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

func TestStepsGrowWithTheText(t *testing.T) {
	a := build(t, "^(a+)+$")
	one, ten := a.Run([]rune(strings.Repeat("a", 100)+"!")).Steps, a.Run([]rune(strings.Repeat("a", 1000)+"!")).Steps
	if ten > 11*one {
		t.Errorf("%d steps, then %d", one, ten)
	}
}
