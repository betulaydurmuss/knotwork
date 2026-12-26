package danger

import (
	"math"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/nfa"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/runeset"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
	"github.com/betulaydurmuss/knotwork/internal/vm"
)

// Verdicts.
const (
	Steady   = "steady"   // no text was found that takes more than its share
	Slow     = "slow"     // the steps grow with a power of the length
	Explodes = "explodes" // a few characters more double the steps
	Unknown  = "unknown"  // too large to tell
)

// Point is a run on a text of some length.
type Point struct {
	Length  int  `json:"length"`
	Steps   int  `json:"steps"`
	Stopped bool `json:"stopped,omitempty"`
}

// Attack is a text that keeps a pattern busy: Pump is repeated.
type Attack struct {
	Prefix string `json:"prefix"`
	Pump   string `json:"pump"`
	Suffix string `json:"suffix"`
}

// Text writes the attack with a number of turns.
func (a Attack) Text(turns int) string {
	return a.Prefix + strings.Repeat(a.Pump, turns) + a.Suffix
}

// Report is what was found out about a pattern.
type Report struct {
	Verdict string `json:"verdict"`
	// Power is the exponent of the growth of a slow pattern.
	Power  int     `json:"power,omitempty"`
	Attack *Attack `json:"attack,omitempty"`
	Runs   []Point `json:"runs,omitempty"`
	// Node is the repeat the trouble comes from, -1 if there is none.
	Node int `json:"node"`
	// Search is set if a pattern is only slow because it is tried at each
	// position of the text.
	Search bool `json:"search,omitempty"`
}

const (
	stepLimit = 1_000_000 // of one run
	pickLimit = 50_000    // of a run that only helps to choose
	maxLeads  = 6         // that are tried out
)

// Check looks for a text that takes a pattern long. A verdict other than
// steady rests on runs that were measured.
func Check(p *prog.Prog) Report {
	none := Report{Verdict: Steady, Node: -1}
	a, err := nfa.Build(p.Tree, true)
	if err != nil {
		return Report{Verdict: Unknown, Node: -1}
	}
	g := build(a)
	if g == nil {
		return Report{Verdict: Unknown, Node: -1}
	}
	s := &seeker{g, maxWork}
	for i, l := range s.exploding() {
		if i == maxLeads {
			break
		}
		if r, ok := explodes(p, g, l); ok {
			return r
		}
	}
	best := none
	s.work = maxWork
	for i, l := range s.growing() {
		if i == maxLeads {
			break
		}
		if r, ok := slow(p, g, l); ok && r.Power > best.Power {
			best = r
		}
	}
	if best.Power == 0 && s.work < 0 {
		return Report{Verdict: Unknown, Node: -1}
	}
	return best
}

func run(p *prog.Prog, a Attack, turns, limit int) Point {
	text := []rune(a.Text(turns))
	res, err := vm.Match(p, text, 0, vm.Options{Limit: limit})
	return Point{len(text), min(res.Steps, limit), err != nil}
}

// worst picks the ends that cost the most steps. A word that is repeated
// from the start of the text may need something in front of it, or a branch
// such as ^a takes it at once.
func worst(p *prog.Prog, l lead, set runeset.Set, turns int) Attack {
	var best Attack
	most := -1
	starts := []string{l.prefix}
	if l.prefix == "" {
		starts = append(starts, "!", "a")
	}
	for _, start := range starts {
		for _, end := range strange(set) {
			a := Attack{start, l.pump, end}
			if n := run(p, a, turns, pickLimit).Steps; n > most+most/2 { // the plainest one, if it hardly matters
				best, most = a, n
			}
		}
	}
	return best
}

// explodes runs an attack with more and more turns.
func explodes(p *prog.Prog, g *graph, l lead) (Report, bool) {
	a := worst(p, l, g.sets[l.state], 10)
	r := Report{Verdict: Explodes, Attack: &a, Node: blame(p.Tree, g.nodes[l.state])}
	for turns := 1; turns <= 40; turns++ {
		pt := run(p, a, turns, stepLimit)
		if r.Runs = append(r.Runs, pt); pt.Stopped {
			break
		}
	}
	n := len(r.Runs)
	if n < 8 {
		return r, n > 3 && r.Runs[n-1].Stopped && r.Runs[n-2].Steps > 2*r.Runs[n-3].Steps
	}
	// The steps have to grow by a factor, not only by an amount.
	early, late := float64(r.Runs[n-4].Steps)/float64(r.Runs[n-7].Steps), float64(r.Runs[n-2].Steps)/float64(r.Runs[n-5].Steps)
	return r, r.Runs[n-1].Stopped && early > 1.5 && late > 1.5
}

// slow measures the power with which the steps grow.
func slow(p *prog.Prog, g *graph, l lead) (Report, bool) {
	a := worst(p, l, g.sets[l.state], 20)
	r := Report{Verdict: Slow, Attack: &a, Node: blame(p.Tree, g.nodes[l.state])}
	for _, turns := range []int{5, 10, 20, 40, 80, 160, 320} {
		pt := run(p, a, turns, stepLimit)
		if pt.Stopped {
			break
		}
		r.Runs = append(r.Runs, pt)
	}
	n := len(r.Runs)
	if n < 3 {
		return r, false
	}
	x, y := r.Runs[n-2], r.Runs[n-1]
	power := math.Log(float64(y.Steps)/float64(x.Steps)) / math.Log(float64(y.Length)/float64(x.Length))
	if r.Power = int(math.Round(power)); r.Power < 2 {
		return r, false
	}
	res, err := vm.Match(p, []rune(a.Text(40)), 0, vm.Options{Limit: stepLimit, Here: true})
	r.Search = err == nil && res.Steps < 40*len(a.Text(40))/4
	return r, true
}

// blame finds the outermost repeat around a node whose turns have no limit.
func blame(t *syntax.Tree, n *syntax.Node) int {
	at := -1
	for _, r := range t.Nodes {
		if at < 0 && r.Op == syntax.Repeat && r.From <= n.From && n.To <= r.To && (r.Max == syntax.Endless || r.Max > 2) {
			at = r.ID
		}
	}
	return at
}
