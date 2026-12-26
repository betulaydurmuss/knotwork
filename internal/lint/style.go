package lint

import (
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

func init() {
	rule(Rule{
		ID: "KW401", Severity: Hint, Title: "a repeat that repeats nothing",
		Why: "{1} changes nothing, and what stands before {0} is never read.",
		Bad: "ab{1}", Good: "ab{2}",
		find: func(p *pass) {
			p.each(syntax.Repeat, func(n *syntax.Node) {
				switch s := n.Subs[0]; {
				case n.Max == 0:
					p.add(n.From, n.To, "this is never read")
				case n.Min == 1 && n.Max == 1:
					p.fix(n.From, n.To, "once is what it takes anyway", p.Text(s))
				}
			})
		},
	})
	rule(Rule{
		ID: "KW402", Severity: Hint, Title: "a longer way to write a repeat",
		Why: "{0,} is *, {1,} is + and {0,1} is ?.",
		Bad: "ab{0,1}", Good: "ab?",
		find: func(p *pass) {
			p.each(syntax.Repeat, func(n *syntax.Node) {
				short := map[[2]int]string{{0, syntax.Endless}: "*", {1, syntax.Endless}: "+", {0, 1}: "?"}[[2]int{n.Min, n.Max}]
				if at := p.brace(n); short != "" && at >= 0 {
					p.fix(at, n.To, "there is a sign for this", short+map[syntax.Mode]string{syntax.Lazy: "?", syntax.Possessive: "+"}[n.Mode])
				}
			})
		},
	})
	rule(Rule{
		ID: "KW403", Severity: Hint, Title: "a lazy loop at the very end",
		Why: "Nothing follows that would make it take more, so it always takes as little as it may.",
		Bad: `^\w+:.*?`, Good: `^\w+:.*?;`,
		find: func(p *pass) {
			n := p.Root
			for n.Op == syntax.Concat || n.Op == syntax.Capture || n.Op == syntax.Group {
				n = n.Subs[len(n.Subs)-1]
			}
			if n.Mode == syntax.Lazy && n.Min != n.Max {
				p.add(n.From, n.To, "this takes as little as it may")
			}
		},
	})
	rule(Rule{
		ID: "KW404", Severity: Hint, Title: "a backslash that is not needed",
		Why: "The character has no special meaning here, and some engines refuse the backslash.",
		Bad: `a\-b`, Good: `a-b`,
		find: func(p *pass) {
			for _, u := range p.Uses {
				if u.What == syntax.NeedlessEsc {
					p.fix(u.From, u.To, "the backslash does nothing", string(p.Runes[u.From+1:u.To]))
				}
			}
		},
	})
	rule(Rule{
		ID: "KW405", Severity: Hint, Title: "fits everywhere",
		Why: "The pattern also takes the empty text, so it finds something at every position.",
		Bad: `\d*`, Good: `\d+`,
		find: func(p *pass) {
			if least, _ := p.Root.Width(); least > 0 || p.conditions() {
				return
			}
			p.add(0, len(p.Runes), "this also matches nothing at all")
		},
	})
}

// brace returns where the braces of a repeat start, or -1.
func (p *pass) brace(n *syntax.Node) int {
	for i := n.Subs[0].To; i < n.To; i++ {
		if p.Runes[i] == '{' {
			return i
		}
	}
	return -1
}

func (p *pass) conditions() bool {
	for _, n := range p.Nodes {
		switch n.Op {
		case syntax.TextStart, syntax.TextEnd, syntax.LineStart, syntax.LineEnd, syntax.Word, syntax.NotWord, syntax.Look, syntax.Backref:
			return true
		}
	}
	return false
}
