// Package trace records what an engine does while it looks for a match.
package trace

import (
	"errors"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/prog"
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
