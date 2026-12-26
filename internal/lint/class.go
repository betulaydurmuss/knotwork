package lint

import (
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/runeset"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

func init() {
	rule(Rule{
		ID: "KW201", Severity: Warning, Title: "range from A to z",
		Why: "Between the upper and the lower case letters stand six other characters: [ \\ ] ^ _ and `.",
		Bad: "^[A-z]+$", Good: "^[A-Za-z]+$",
		find: func(p *pass) {
			p.items(func(_ *syntax.Node, it syntax.Item) {
				if len(it.Set) == 1 && it.Set[0] == (runeset.Range{Lo: 'A', Hi: 'z'}) {
					p.fix(it.From, it.To, "this range also takes [ \\ ] ^ _ and `", "A-Za-z")
				}
			})
		},
	})
}

func (p *pass) items(f func(*syntax.Node, syntax.Item)) {
	p.each(syntax.Class, func(n *syntax.Node) {
		for _, it := range n.Items {
			f(n, it)
		}
	})
}

func wordy(s runeset.Set) bool { return s.And(syntax.Words).Size() == s.Size() }

func plain(n *syntax.Node) bool {
	return n.Op == syntax.Char && strings.ContainsRune("abcdefghijklmnopqrstuvwxyz", n.Rune)
}
