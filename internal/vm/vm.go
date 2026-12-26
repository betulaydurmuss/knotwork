// Package vm runs patterns the way most engines do: try, and go back to the
// last choice when it does not work out. Each step can be recorded.
package vm

import (
	"errors"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// Kind is what happened in a step.
type Kind string

// The kinds of steps.
const (
	Start  Kind = "start"  // an attempt at a new position
	Take   Kind = "take"   // characters fit
	Hold   Kind = "hold"   // a condition holds, nothing is taken
	Choose Kind = "choose" // a way is left open for later
	Turn   Kind = "turn"   // a loop goes on or ends without a choice
	Cut    Kind = "cut"    // open ways are dropped
	Fail   Kind = "fail"
	Back   Kind = "back" // to the last way left open
	Found  Kind = "found"
	None   Kind = "none" // no way is left
)

// Event is a step.
type Event struct {
	Kind  Kind `json:"kind"`
	Node  int  `json:"node"`
	Pos   int  `json:"pos"`
	To    int  `json:"to"`    // where the characters taken end
	Depth int  `json:"depth"` // ways that are open
	// Regs are the ends of the groups. They are shared with the machine
	// and only hold during the call.
	Regs []int `json:"-"`
}

// ErrLimit means that a run was stopped.
var ErrLimit = errors.New("stopped: too many steps")

// Limit is the number of steps that is allowed unless Options say more.
const Limit = 1_000_000

// maxOpen bounds what a run may remember.
const maxOpen = 4_000_000

// Options change a run.
type Options struct {
	Limit  int
	Here   bool // only try at the first position
	Record func(Event)
}

// Result is the outcome of a run.
type Result struct {
	// Groups holds the start and the end of the match and of each group,
	// -1 where a group took no part. It is nil without a match.
	Groups   []int `json:"groups"`
	Steps    int   `json:"steps"`
	Attempts int   `json:"attempts"`
}

// choice is a way left open: where to go on, and which instruction left it.
// A mark of a look or a cut has no way on, its pc is -1.
type choice struct {
	pc, pos, trail, from int
}

type change struct{ reg, old int }

type machine struct {
	*prog.Prog
	text  []rune
	opt   Options
	regs  []int
	open  []choice
	trail []change // registers to put back
	steps int
}

// Match looks for the first match at or after a position.
func Match(p *prog.Prog, text []rune, from int, opt Options) (Result, error) {
	if opt.Limit <= 0 {
		opt.Limit = Limit
	}
	m := &machine{Prog: p, text: text, opt: opt, regs: make([]int, p.Regs)}
	var res Result
	for at := from; at <= len(text); at++ {
		res.Attempts++
		ok, err := m.attempt(at)
		if res.Steps = m.steps; err != nil {
			return res, err
		}
		if ok {
			res.Groups = slices.Clone(m.groups())
			return res, nil
		}
		if opt.Here {
			break
		}
	}
	return res, nil
}

// groups are the registers of groups that are complete.
func (m *machine) groups() []int {
	g := m.regs[:2*len(m.Tree.Names)]
	for i := 0; i < len(g); i += 2 {
		if g[i] < 0 || g[i+1] < 0 {
			g[i], g[i+1] = -1, -1
		}
	}
	return g
}

func (m *machine) note(k Kind, n *syntax.Node, pos, to int) {
	m.steps++
	if m.opt.Record != nil {
		m.opt.Record(Event{k, n.ID, pos, to, len(m.open), m.regs[:2*len(m.Tree.Names)]})
	}
}

func (m *machine) set(reg, v int) {
	if len(m.open) > 0 {
		m.trail = append(m.trail, change{reg, m.regs[reg]})
	}
	m.regs[reg] = v
}

func (m *machine) leave(pc, pos, from int) {
	m.open = append(m.open, choice{pc, pos, len(m.trail), from})
}

// undo puts registers back to what they were.
func (m *machine) undo(to int) {
	for len(m.trail) > to {
		c := m.trail[len(m.trail)-1]
		m.regs[c.reg] = c.old
		m.trail = m.trail[:len(m.trail)-1]
	}
}

// attempt tries to match at one position.
func (m *machine) attempt(at int) (bool, error) {
	for i := range m.regs {
		m.regs[i] = -1
	}
	m.open, m.trail = m.open[:0], m.trail[:0]
	m.note(Start, m.Tree.Root, at, at)
	pc, pos := 0, at
	for {
		if m.steps >= m.opt.Limit || len(m.trail) > maxOpen {
			return false, ErrLimit
		}
		in := &m.Ins[pc]
		if in.Op == prog.Done {
			m.note(Found, in.Node, pos, pos)
			return true, nil
		}
		var ok bool
		if pc, pos, ok = m.step(in, pc, pos); ok {
			continue
		}
		if pc, pos, ok = m.back(); !ok {
			m.note(None, m.Tree.Root, at, at)
			return false, nil
		}
	}
}

// back returns to the last way that was left open.
func (m *machine) back() (pc, pos int, ok bool) {
	for len(m.open) > 0 {
		c := m.open[len(m.open)-1]
		m.open = m.open[:len(m.open)-1]
		m.undo(c.trail)
		if c.pc < 0 { // the inside of a look or a cut did not work out
			continue
		}
		if in := &m.Ins[c.from]; in.Op == prog.LookEnter { // nothing may stand here, and nothing does
			m.note(Hold, in.Node, c.pos, c.pos)
		} else {
			m.note(Back, in.Node, c.pos, c.pos)
		}
		return c.pc, c.pos, true
	}
	return 0, 0, false
}
