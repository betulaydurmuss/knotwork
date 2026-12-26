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

func TestCompare(t *testing.T) {
	c := Compare(compile(t, `^\d+$`), compile(t, `^[0-9]+$`), []string{"x"}, 200, 5)
	if len(c.Differences) != 0 || c.Tried < 100 || c.StepsA == 0 {
		t.Errorf("%+v", c)
	}
	c = Compare(compile(t, "a|ab"), compile(t, "ab|a"), nil, 200, 1)
	if len(c.Differences) != 1 || c.Differences[0].Text != "ab" || c.Differences[0].A != [2]int{0, 1} || c.Differences[0].B != [2]int{0, 2} {
		t.Errorf("%+v", c.Differences)
	}
	if c = Compare(compile(t, "^(a+)+$"), compile(t, "^a+$"), []string{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaa!"}, 0, 5); c.Stopped != 1 || len(c.Differences) != 0 {
		t.Errorf("%+v", c)
	}
}
