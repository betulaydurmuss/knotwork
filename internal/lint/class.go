package lint

import (
	"slices"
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
	rule(Rule{
		ID: "KW202", Severity: Hint, Title: "said twice in a class",
		Why: "The other entries of the class take these characters already.",
		Bad: `[\w\d]`, Good: `[\w-]`,
		find: func(p *pass) {
			p.each(syntax.Class, func(n *syntax.Node) {
				items := slices.Clone(n.Items)
				for i := len(items) - 1; i >= 0; i-- {
					var rest runeset.Set
					for j, o := range items {
						if j != i {
							rest = runeset.Union(rest, o.Set)
						}
					}
					if len(items) > 1 && items[i].Set.And(rest).Size() == items[i].Set.Size() {
						p.fix(items[i].From, items[i].To, "the rest of the class takes this already", "")
						items = slices.Delete(items, i, i+1)
					}
				}
			})
		},
	})
	rule(Rule{
		ID: "KW203", Severity: Warning, Title: "a | in a class",
		Why: "Between brackets a | is a character like any other. Alternatives belong in parentheses; a class needs nothing between its characters.",
		Bad: "[a|b]", Good: "[ab]",
		find: func(p *pass) {
			p.each(syntax.Class, func(n *syntax.Node) {
				for i := 1; i < len(n.Items)-1; i++ {
					if it := n.Items[i]; string(p.Runes[it.From:it.To]) == "|" && wordy(n.Items[i-1].Set) && wordy(n.Items[i+1].Set) {
						p.fix(it.From, it.To, "this | is taken as a character", "")
					}
				}
			})
		},
	})
	rule(Rule{
		ID: "KW204", Severity: Hint, Title: "a class of one character",
		Why: "The brackets do nothing here.",
		Bad: "[a]b", Good: "[.]b",
		find: func(p *pass) {
			p.each(syntax.Class, func(n *syntax.Node) {
				if len(n.Items) != 1 || n.Not {
					return
				}
				it := n.Items[0]
				if s := string(p.Runes[it.From:it.To]); it.Escape || len(s) == 1 && wordy(it.Set) && it.Set.Size() == 1 {
					p.fix(n.From, n.To, "the brackets are not needed", s)
				}
			})
		},
	})
	rule(Rule{
		ID: "KW205", Severity: Error, Title: "a class that takes nothing",
		Why: "No character is in this class, so everything around it can never match.",
		Bad: "a[]", Good: `a\[\]`,
		find: func(p *pass) {
			p.each(syntax.Class, func(n *syntax.Node) {
				if len(n.Set) == 0 {
					p.add(n.From, n.To, "no character fits here")
				}
			})
		},
	})
	rule(Rule{
		ID: "KW206", Severity: Hint, Title: "a dot between words",
		Why: "A dot takes any character. In names such as example.com a full stop was probably meant.",
		Bad: `^www.example`, Good: `^www\.example`,
		find: func(p *pass) {
			p.each(syntax.Concat, func(n *syntax.Node) {
				for i := 2; i < len(n.Subs)-2; i++ {
					if p.Text(n.Subs[i]) == "." && plain(n.Subs[i-2]) && plain(n.Subs[i-1]) && plain(n.Subs[i+1]) && plain(n.Subs[i+2]) {
						p.fix(n.Subs[i].From, n.Subs[i].To, "this takes any character, not only a full stop", `\.`)
					}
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
