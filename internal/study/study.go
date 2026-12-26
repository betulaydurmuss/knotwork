// Package study puts together what there is to know about a pattern and a
// text, for the panel and for the command line.
package study

import (
	"errors"
	"fmt"

	"github.com/betulaydurmuss/knotwork/internal/danger"
	"github.com/betulaydurmuss/knotwork/internal/explain"
	"github.com/betulaydurmuss/knotwork/internal/lint"
	"github.com/betulaydurmuss/knotwork/internal/nfa"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/sample"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
	"github.com/betulaydurmuss/knotwork/internal/trace"
	"github.com/betulaydurmuss/knotwork/internal/vm"
)

// Group is a part of a match. From is -1 if it took no part.
type Group struct {
	Num  int    `json:"num"`
	Name string `json:"name,omitempty"`
	From int    `json:"from"`
	To   int    `json:"to"`
	Text string `json:"text"`
}

// Match is a match with its groups; the first is all of it.
type Match struct {
	Steps  int     `json:"steps"`
	Groups []Group `json:"groups"`
}

// Matches are the matches in a text.
type Matches struct {
	Found   []Match `json:"found"`
	Steps   int     `json:"steps"`
	Stopped bool    `json:"stopped"` // took too many steps
}

// Find finds the matches in a text.
func Find(p *prog.Prog, text []rune, most, limit int) Matches {
	found, steps, err := vm.All(p, text, most, limit)
	out := Matches{Found: []Match{}, Steps: steps, Stopped: err != nil}
	for _, m := range found {
		out.Found = append(out.Found, Match{m.Steps, Groups(p.Tree, text, m.Groups)})
	}
	return out
}

// Groups writes out what groups hold.
func Groups(t *syntax.Tree, text []rune, at []int) []Group {
	var out []Group
	for i, name := range t.Names {
		g := Group{Num: i, Name: name, From: at[2*i], To: at[2*i+1]}
		if g.From >= 0 {
			g.Text = string(text[g.From:g.To])
		}
		out = append(out, g)
	}
	return out
}

// Straight is a run on the engine that never goes back.
type Straight struct {
	*nfa.Result
	States int `json:"states,omitempty"`
	// Why tells why the pattern cannot be run there.
	Why string `json:"why,omitempty"`
}

// Line runs a pattern without going back, if that is possible.
func Line(p *prog.Prog, text []rune) Straight {
	a, err := nfa.Build(p.Tree, false)
	if err != nil {
		return Straight{Why: err.Error()}
	}
	res := a.Run(text)
	return Straight{Result: &res, States: len(a.States)}
}

// Look is all that the debugger shows.
type Look struct {
	Root     *syntax.Node   `json:"root"`
	Names    []string       `json:"names"`
	Explain  []explain.Line `json:"explain"`
	Matches  Matches        `json:"matches"`
	Trace    *trace.Trace   `json:"trace"`
	Straight Straight       `json:"straight"`
	Says     []string       `json:"says"` // the events in words
}

// Limits of a look.
const (
	MaxText    = 20_000
	MaxMatches = 1000
	MaxSteps   = 1_000_000
)

// Text checks the length of a text.
func Text(s string) ([]rune, error) {
	rs := []rune(s)
	if len(rs) > MaxText {
		return nil, fmt.Errorf("the text has %d characters, more than %d", len(rs), MaxText)
	}
	return rs, nil
}

// Debug records the run of a pattern from a position on.
func Debug(p *prog.Prog, s string, from, events int) (*Look, error) {
	text, err := Text(s)
	if err != nil {
		return nil, err
	}
	if from < 0 || from > len(text) {
		return nil, errors.New("the run has to start inside of the text")
	}
	t, err := trace.Record(p, text, from, events, MaxSteps)
	if err != nil {
		return nil, err
	}
	l := &Look{Root: p.Tree.Root, Names: p.Tree.Names, Explain: explain.Lines(p.Tree), Trace: t, Says: make([]string, len(t.Events))}
	for i, e := range t.Events {
		l.Says[i] = trace.Say(p.Tree, text, e)
	}
	l.Matches = Find(p, text, MaxMatches, MaxSteps)
	l.Straight = Line(p, text)
	return l, nil
}

// Safety is what the checks say about a pattern.
type Safety struct {
	Report   danger.Report  `json:"report"`
	Findings []lint.Finding `json:"findings"`
	Fixed    string         `json:"fixed,omitempty"` // with all repairs made
	// Straight holds the steps of the engine that never goes back, for the
	// same texts as the runs of the report.
	Straight []int `json:"straight,omitempty"`
}

// Check runs the checks on a pattern.
func Check(p *prog.Prog) Safety {
	fs, r := lint.Check(p)
	s := Safety{Report: r, Findings: fs}
	if fixed, n := lint.Fix(p.Tree, fs); n > 0 {
		s.Fixed = fixed
	}
	a, err := nfa.Build(p.Tree, false)
	if err != nil || r.Attack == nil {
		return s
	}
	for _, run := range r.Runs {
		turns := (run.Length - len([]rune(r.Attack.Text(0)))) / len([]rune(r.Attack.Pump))
		s.Straight = append(s.Straight, a.Run([]rune(r.Attack.Text(turns))).Steps)
	}
	return s
}

// Examples makes texts up that a pattern takes.
func Examples(p *prog.Prog, most int) []string { return sample.Fitting(p, 1, most) }
