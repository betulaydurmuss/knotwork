package sample

import (
	"math/rand/v2"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/prog"
)

func compile(t *testing.T, pattern string) *prog.Prog {
	t.Helper()
	p, err := prog.Make(pattern, "")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFitting(t *testing.T) {
	for _, pattern := range []string{`\d{4}-\d\d`, `(a|b)+\1`, `^[^a-z]{2,}$`, `(?<!x)\w+é`, `"[^"]*"`} {
		got := Fitting(compile(t, pattern), 1, 5)
		if len(got) != 5 {
			t.Errorf("%s: %q", pattern, got)
		}
	}
	if got := Fitting(compile(t, "[]"), 1, 5); len(got) != 0 {
		t.Errorf("%q", got)
	}
	if got := Fitting(compile(t, "a{100000}"), 1, 1); len(got) != 0 {
		t.Error("a text that is far too long")
	}
}

func TestChange(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 1))
	other := 0
	for range 100 {
		if s := Change(rnd, "héllo"); s != "héllo" {
			other++
		}
	}
	if other < 90 || Change(rnd, "") == "" {
		t.Error(other)
	}
}
