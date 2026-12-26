package lint

import (
	"fmt"

	"github.com/betulaydurmuss/knotwork/internal/danger"
)

func init() {
	rule(Rule{
		ID: "KW101", Severity: Error, Title: "the steps explode",
		Why: "Two ways lead through the same text, and each turn of the loop doubles them. A text of a few dozen characters keeps an engine that goes back busy for years.",
		Bad: `^(\w+\s?)*$`, Good: `^\w+(\s\w+)*$`,
		find: func(p *pass) {
			if p.report.Verdict == danger.Explodes {
				p.slow("a text of %d characters takes more than %d steps")
			}
		},
	})
	rule(Rule{
		ID: "KW102", Severity: Warning, Title: "the steps grow much faster than the text",
		Why: "Two loops can share the same characters, and the engine tries every way to split them. Harmless on short texts; limit the length of the text or let the loops take different characters.",
		Bad: `^\d+\d+$`, Good: `^\d{2,}$`,
		find: func(p *pass) {
			if p.report.Verdict == danger.Slow && !p.report.Search {
				p.slow("a text of %d characters takes %d steps")
			}
		},
	})
	rule(Rule{
		ID: "KW103", Severity: Hint, Title: "slow to search with",
		Why: "The pattern is tried again at every position and runs over the same characters each time. An anchor, or a condition in front of the loop, stops that.",
		Bad: `\s+$`, Good: `(?<!\s)\s+$`,
		find: func(p *pass) {
			if p.report.Verdict == danger.Slow && p.report.Search {
				p.slow("a text of %d characters takes %d steps")
			}
		},
	})
}

func (p *pass) slow(format string) {
	from, to := 0, len(p.Runes)
	if p.report.Node >= 0 {
		n := p.Nodes[p.report.Node]
		from, to = n.From, n.To
	}
	last := p.report.Runs[len(p.report.Runs)-1]
	p.add(from, to, fmt.Sprintf(format, last.Length, last.Steps))
}
