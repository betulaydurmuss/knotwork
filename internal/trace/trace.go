// Package trace records what an engine does while it looks for a match.
package trace

import (
	"errors"
	"fmt"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
	"github.com/betulaydurmuss/knotwork/internal/vm"
)

// Change tells what the groups hold from a step on.
type Change struct {
	Step   int   `json:"step"`
	Groups []int `json:"groups"`
}

// Trace is a run that was recorded.
type Trace struct {
	Events  []vm.Event `json:"events"`
	Changes []Change   `json:"changes"`
	Result  vm.Result  `json:"result"`
	Stopped bool       `json:"stopped"` // the run took too many steps
	Cut     bool       `json:"cut"`     // there were more events than were kept
	// Backs counts how often the engine went back.
	Backs   int `json:"backs"`
	Deepest int `json:"deepest"` // the most ways that were open
	// ByNode and ByPos count the steps at each part of the pattern and at
	// each position of the text.
	ByNode []int `json:"byNode"`
	ByPos  []int `json:"byPos"`
}

// Record runs a pattern and keeps the first events, at most most of them.
// The numbers are about the whole run.
func Record(p *prog.Prog, text []rune, from, most, limit int) (*Trace, error) {
	t := &Trace{Events: []vm.Event{}, Changes: []Change{}, ByNode: make([]int, len(p.Tree.Nodes)), ByPos: make([]int, len(text)+1)}
	var groups []int
	res, err := vm.Match(p, text, from, vm.Options{Limit: limit, Record: func(e vm.Event) {
		t.ByNode[e.Node]++
		t.ByPos[e.Pos]++
		t.Deepest = max(t.Deepest, e.Depth)
		if e.Kind == vm.Back {
			t.Backs++
		}
		if len(t.Events) == most {
			t.Cut = true
			return
		}
		if !slices.Equal(groups, e.Regs) {
			groups = slices.Clone(e.Regs)
			t.Changes = append(t.Changes, Change{len(t.Events), groups})
		}
		e.Regs = nil
		t.Events = append(t.Events, e)
	}})
	t.Result = res
	if t.Stopped = errors.Is(err, vm.ErrLimit); err != nil && !t.Stopped {
		return nil, err
	}
	return t, nil
}

// At returns the groups as they were at a step.
func (t *Trace) At(step int) []int {
	var out []int
	for _, c := range t.Changes {
		if c.Step > step {
			break
		}
		out = c.Groups
	}
	return out
}

// Say puts an event into words.
func Say(t *syntax.Tree, text []rune, e vm.Event) string {
	n := t.Nodes[e.Node]
	part := t.Text(n)
	switch e.Kind {
	case vm.Start:
		return fmt.Sprintf("start at position %d", e.Pos)
	case vm.Take:
		return fmt.Sprintf("%s takes %q", part, string(text[min(e.Pos, e.To):max(e.Pos, e.To)]))
	case vm.Hold:
		return part + " holds"
	case vm.Choose:
		if n.Op == syntax.Alternate {
			return part + ": try this branch, keep the next for later"
		}
		if n.Mode == syntax.Lazy {
			return part + ": go on, keep another turn for later"
		}
		return part + ": another turn, keep going on for later"
	case vm.Turn:
		return part + ": no choice here"
	case vm.Cut:
		return part + ": forget the ways that were kept"
	case vm.Back:
		return fmt.Sprintf("go back to position %d, to the choice at %s", e.Pos, part)
	case vm.Found:
		return fmt.Sprintf("match, up to position %d", e.Pos)
	case vm.None:
		return fmt.Sprintf("no way is left from position %d", e.Pos)
	}
	return fail(n, part, text, e.Pos)
}

func fail(n *syntax.Node, part string, text []rune, pos int) string {
	switch n.Op {
	case syntax.Char, syntax.Class:
		if pos >= len(text) {
			return part + " finds the end of the text"
		}
		return fmt.Sprintf("%s does not take %q", part, string(text[pos]))
	case syntax.Repeat:
		return part + ": a turn that takes nothing is refused"
	case syntax.Look:
		return part + ": what must not be here is here"
	}
	return part + " does not hold"
}
