package sample

import (
	"math/rand/v2"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/vm"
)

// Difference is a text that two patterns treat in different ways. A span is
// -1, -1 if there is no match.
type Difference struct {
	Text string `json:"text"`
	A    [2]int `json:"a"`
	B    [2]int `json:"b"`
}

// Comparison is what trying texts on two patterns showed.
type Comparison struct {
	Tried       int          `json:"tried"`
	Stopped     int          `json:"stopped"` // texts that took too many steps
	Differences []Difference `json:"differences"`
	StepsA      int          `json:"stepsA"`
	StepsB      int          `json:"stepsB"`
}

// Compare tries texts on two patterns: those given, and tries more that are
// made up from both. No difference is no proof that there is none.
func Compare(a, b *prog.Prog, texts []string, tries, most int) Comparison {
	rnd := rand.New(rand.NewPCG(uint64(tries), 2)) //nolint:gosec // examples, not secrets
	c := Comparison{Differences: []Difference{}}
	seen := map[string]bool{}
	try := func(s string) {
		if seen[s] {
			return
		}
		seen[s] = true
		x, okA := span(a, s, &c.StepsA)
		y, okB := span(b, s, &c.StepsB)
		if c.Tried++; !okA || !okB {
			c.Stopped++
		} else if x != y {
			c.Differences = append(c.Differences, Difference{s, x, y})
		}
	}
	for _, s := range texts {
		try(s)
	}
	for i := range tries {
		p := a
		if i%2 == 1 {
			p = b
		}
		s := Text(rnd, p.Tree)
		try(s)
		try(Change(rnd, s))
	}
	slices.SortStableFunc(c.Differences, func(x, y Difference) int { return len(x.Text) - len(y.Text) })
	c.Differences = c.Differences[:min(most, len(c.Differences))]
	return c
}

func span(p *prog.Prog, s string, steps *int) ([2]int, bool) {
	res, err := vm.Match(p, []rune(s), 0, vm.Options{Limit: 20_000})
	*steps += res.Steps
	if res.Groups == nil {
		return [2]int{-1, -1}, err == nil
	}
	return [2]int{res.Groups[0], res.Groups[1]}, true
}
