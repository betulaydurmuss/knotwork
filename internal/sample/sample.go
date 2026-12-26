// Package sample makes texts up that fit a pattern, or nearly do.
package sample

import (
	"math/rand/v2"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/runeset"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
	"github.com/betulaydurmuss/knotwork/internal/vm"
)

const maxLength = 200

type maker struct {
	rnd    *rand.Rand
	out    []rune
	groups map[int][]rune
}

// Text makes a text by walking through a pattern. Conditions are left out,
// so it does not always fit.
func Text(rnd *rand.Rand, t *syntax.Tree) string {
	m := &maker{rnd: rnd, groups: map[int][]rune{}}
	m.node(t.Root)
	return string(m.out)
}

var ranges = []runeset.Range{{Lo: 'a', Hi: 'z'}, {Lo: '0', Hi: '9'}, {Lo: 'A', Hi: 'Z'}, {Lo: ' ', Hi: '~'}}

func (m *maker) char(set runeset.Set) (rune, bool) {
	for range 4 {
		if some := set.And(runeset.Set{ranges[m.rnd.IntN(len(ranges))]}); len(some) > 0 {
			r := some[m.rnd.IntN(len(some))]
			return r.Lo + rune(m.rnd.IntN(int(r.Hi-r.Lo)+1)), true
		}
	}
	return set.Pick()
}

func (m *maker) node(n *syntax.Node) {
	if len(m.out) > maxLength {
		return
	}
	switch n.Op {
	case syntax.Char:
		m.out = append(m.out, n.Rune)
	case syntax.Class:
		if c, ok := m.char(n.Set); ok {
			m.out = append(m.out, c)
		}
	case syntax.Alternate:
		m.node(n.Subs[m.rnd.IntN(len(n.Subs))])
	case syntax.Backref:
		m.out = append(m.out, m.groups[n.Num]...)
	case syntax.Look:
	case syntax.Repeat:
		turns := n.Min + m.rnd.IntN(4)
		if n.Max != syntax.Endless {
			turns = min(turns, n.Max)
		}
		for range min(turns, maxLength) {
			m.node(n.Subs[0])
		}
	default:
		from := len(m.out)
		for _, s := range n.Subs {
			m.node(s)
		}
		if n.Op == syntax.Capture {
			m.groups[n.Num] = slices.Clone(m.out[from:])
		}
	}
}

// Change makes a small mistake.
func Change(rnd *rand.Rand, s string) string {
	rs := []rune(s)
	at := rnd.IntN(len(rs) + 1)
	some := []rune("a0 -_.A\né")[rnd.IntN(9)]
	switch k := rnd.IntN(3); {
	case k == 0 || at == len(rs):
		return string(slices.Insert(rs, at, some))
	case k == 1:
		return string(slices.Delete(rs, at, at+1))
	}
	rs[at] = some
	return string(rs)
}

// Fitting returns different texts that a pattern takes from start to end,
// short ones first.
func Fitting(p *prog.Prog, seed uint64, most int) []string {
	rnd := rand.New(rand.NewPCG(seed, 1)) //nolint:gosec // examples, not secrets
	var out []string
	for range 40 * most {
		if len(out) == most {
			break
		}
		s := Text(rnd, p.Tree)
		if slices.Contains(out, s) {
			continue
		}
		rs := []rune(s)
		if res, err := vm.Match(p, rs, 0, vm.Options{Limit: 20_000}); err == nil && res.Groups != nil && res.Groups[0] == 0 && res.Groups[1] == len(rs) {
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, func(a, b string) int { return len(a) - len(b) })
	return out
}
