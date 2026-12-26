package nfa

import (
	"errors"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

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
