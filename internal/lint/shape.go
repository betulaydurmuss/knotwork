package lint

import (
	"fmt"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/runeset"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

func init() {
	rule(Rule{
		ID: "KW301", Severity: Warning, Title: "the same branch twice",
		Why: "The second one is only tried when the first one failed, and then fails too.",
		Bad: "^(?:cat|dog|cat)$", Good: "^(?:cat|dog)$",
		find: func(p *pass) {
			p.each(syntax.Alternate, func(n *syntax.Node) {
				seen := map[string]bool{}
				for _, s := range n.Subs {
					if text := p.Text(s); seen[text] && text != "" {
						p.add(s.From, s.To, "this branch stands here before")
					} else {
						seen[text] = true
					}
				}
			})
		},
	})
	rule(Rule{
		ID: "KW302", Severity: Warning, Title: "a branch that is never chosen",
		Why: "Branches are tried from left to right, and nothing follows that could make the shorter one fail. Put the longer one first.",
		Bad: "in|int", Good: "int|in",
		find: func(p *pass) {
			n := p.Root
			for n.Op == syntax.Capture || n.Op == syntax.Group {
				n = n.Subs[0]
			}
			if n.Op != syntax.Alternate {
				return
			}
			for i, s := range n.Subs {
				for _, before := range n.Subs[:i] {
					short, okA := word(before)
					long, okB := word(s)
					if okA && okB && short != long && strings.HasPrefix(long, short) {
						p.add(s.From, s.To, fmt.Sprintf("%q is chosen before this", short))
						break
					}
				}
			}
		},
	})
	rule(Rule{
		ID: "KW303", Severity: Hint, Title: "an empty branch",
		Why: "It always fits. If the group may be missing, a ? behind it says so more clearly; if not, a | is left over.",
		Bad: "^a(?:b|c|)$", Good: "^a(?:b|c)?$",
		find: func(p *pass) {
			p.each(syntax.Alternate, func(n *syntax.Node) {
				for _, s := range n.Subs {
					if s.Op == syntax.Empty {
						p.add(n.From, n.To, "one of these branches is empty")
						return
					}
				}
			})
		},
	})
	rule(Rule{
		ID: "KW304", Severity: Warning, Title: "an anchor that holds for one branch only",
		Why: "A | reaches as far as the group does, so ^a|b$ means (^a)|(b$).",
		Bad: "^cat|dog$", Good: "^(?:cat|dog)$",
		find: func(p *pass) {
			n := p.Root
			if n.Op != syntax.Alternate {
				return
			}
			first, last := n.Subs[0], n.Subs[len(n.Subs)-1]
			if starts(first) && !ends(first) && !starts(last) && ends(last) {
				p.add(n.From, n.To, "^ belongs to the first branch only, $ to the last")
			}
		},
	})
	rule(Rule{
		ID: "KW305", Severity: Error, Title: "an anchor in a place it cannot hold",
		Why: "Something has to be taken before the start of the text, or after its end.",
		Bad: "a^b", Good: `a\^b`,
		find: func(p *pass) {
			p.neighbours(func(a, b *syntax.Node) {
				if least, _ := a.Width(); b.Op == syntax.TextStart && least > 0 {
					p.add(b.From, b.To, "the text never starts here")
				}
				if least, _ := b.Width(); a.Op == syntax.TextEnd && least > 0 {
					p.add(a.From, a.To, "the text never ends here")
				}
			})
		},
	})
	rule(Rule{
		ID: "KW306", Severity: Warning, Title: "a reference to a group that is not done",
		Why: "The group holds nothing yet when the reference is read, so it always fits and takes nothing. Other engines let it fail instead.",
		Bad: `^\1(a)`, Good: `^(a)\1`,
		find: func(p *pass) {
			p.each(syntax.Backref, func(n *syntax.Node) {
				for _, g := range p.Nodes {
					if g.Op == syntax.Capture && g.Num == n.Num && g.To > n.From && !p.repeated(n, g) && !p.behind(n) {
						p.add(n.From, n.To, fmt.Sprintf("group %d comes later", n.Num))
					}
				}
			})
		},
	})
	rule(Rule{
		ID: "KW307", Severity: Error, Title: "nothing is left to take",
		Why: "The loop takes all of these characters and never gives one back.",
		Bad: `^\d++\d`, Good: `^\d++x`,
		find: func(p *pass) {
			p.neighbours(func(a, b *syntax.Node) {
				if a.Mode != syntax.Possessive || a.Max != syntax.Endless || !one(a.Subs[0]) || !one(b) {
					return
				}
				if x, y := chars(a.Subs[0]), chars(b); y.Size() > 0 && x.And(y).Size() == y.Size() {
					p.add(a.From, b.To, "the loop leaves nothing for what follows")
				}
			})
		},
	})
}

// word returns the text of a branch that is only made of characters.
func word(n *syntax.Node) (string, bool) {
	subs := []*syntax.Node{n}
	if n.Op == syntax.Concat {
		subs = n.Subs
	}
	var b strings.Builder
	for _, s := range subs {
		if s.Op != syntax.Char {
			return "", false
		}
		b.WriteRune(s.Rune)
	}
	return b.String(), true
}

func edge(n *syntax.Node, last bool) syntax.Op {
	if n.Op == syntax.Concat && last {
		return n.Subs[len(n.Subs)-1].Op
	} else if n.Op == syntax.Concat {
		return n.Subs[0].Op
	}
	return n.Op
}

func starts(n *syntax.Node) bool {
	op := edge(n, false)
	return op == syntax.TextStart || op == syntax.LineStart
}

func ends(n *syntax.Node) bool {
	op := edge(n, true)
	return op == syntax.TextEnd || op == syntax.LineEnd
}

// repeated tells whether a loop holds both nodes.
func (p *pass) repeated(a, b *syntax.Node) bool {
	for _, n := range p.Nodes {
		if n.Op == syntax.Repeat && n.From <= min(a.From, b.From) && max(a.To, b.To) <= n.To {
			return true
		}
	}
	return false
}

// behind tells whether a node is read from right to left.
func (p *pass) behind(a *syntax.Node) bool {
	for _, n := range p.Nodes {
		if n.Behind && n.From <= a.From && a.To <= n.To {
			return true
		}
	}
	return false
}

func one(n *syntax.Node) bool { return n.Op == syntax.Char || n.Op == syntax.Class }

func chars(n *syntax.Node) runeset.Set {
	if n.Op == syntax.Class {
		return n.Set
	}
	if set := runeset.Runes(n.Rune); !n.Fold {
		return set
	}
	return runeset.Runes(n.Rune).Fold()
}
