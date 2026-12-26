// Package lint finds parts of patterns that are slow, useless or probably
// not what was meant.
package lint

import (
	"cmp"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/danger"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// Severity tells how bad a finding is.
type Severity string

// The severities.
const (
	Error   Severity = "error"
	Warning Severity = "warning"
	Hint    Severity = "hint"
)

// Rule is something to look for.
type Rule struct {
	ID       string   `json:"id"`
	Severity Severity `json:"severity"`
	Title    string   `json:"title"`
	Why      string   `json:"why"`
	Bad      string   `json:"bad"`  // a pattern the rule finds
	Good     string   `json:"good"` // and one it does not
	find     func(*pass)
}

// Finding is a place where a rule applies.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	From     int      `json:"from"`
	To       int      `json:"to"`
	Msg      string   `json:"msg"`
	// Fix is what could stand there instead.
	Fix string `json:"fix,omitempty"`
	// CanFix tells an empty Fix from none.
	CanFix bool `json:"canFix,omitempty"`
}

type pass struct {
	*syntax.Tree
	report danger.Report
	rule   *Rule
	out    []Finding
}

func (p *pass) add(from, to int, msg string) {
	p.out = append(p.out, Finding{Rule: p.rule.ID, Severity: p.rule.Severity, From: from, To: to, Msg: msg})
}

func (p *pass) fix(from, to int, msg, fix string) {
	p.add(from, to, msg)
	f := &p.out[len(p.out)-1]
	f.Fix, f.CanFix = fix, true
}

var rules []*Rule

func rule(r Rule) { rules = append(rules, &r) }

// Rules lists all rules by their ID.
func Rules() []Rule {
	out := make([]Rule, len(rules))
	for i, r := range rules {
		out[i] = *r
	}
	slices.SortFunc(out, func(a, b Rule) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// Check runs all rules on a pattern.
func Check(p *prog.Prog) ([]Finding, danger.Report) {
	ps := &pass{Tree: p.Tree, report: danger.Check(p), out: []Finding{}}
	for _, r := range rules {
		ps.rule = r
		r.find(ps)
	}
	slices.SortStableFunc(ps.out, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.Rule, b.Rule))
	})
	return ps.out, ps.report
}

// each calls f for all nodes with an operation.
func (p *pass) each(op syntax.Op, f func(*syntax.Node)) {
	for _, n := range p.Nodes {
		if n.Op == op {
			f(n)
		}
	}
}

// neighbours calls f for all pairs that stand side by side.
func (p *pass) neighbours(f func(a, b *syntax.Node)) {
	p.each(syntax.Concat, func(n *syntax.Node) {
		for i := 1; i < len(n.Subs); i++ {
			f(n.Subs[i-1], n.Subs[i])
		}
	})
}
