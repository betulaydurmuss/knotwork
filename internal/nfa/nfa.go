// Package nfa runs patterns without going back: it follows all ways through
// a pattern at once, so the work grows with the text and no faster.
package nfa

import (
	"errors"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/runeset"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// Op is what a state does.
type Op int

// The states.
const (
	Match  Op = iota
	Char      // take one character out of Set
	Split     // go on at Out, or at Alt
	Assert    // Node has to hold
	Again     // a loop starts over at Out
)

// State is a state of an automaton.
type State struct {
	Op   Op
	Node *syntax.Node
	Set  runeset.Set
	Out  int
	Alt  int
}

// NFA is an automaton. State 0 is the match.
type NFA struct {
	States []State
	Start  int
}

// Errors of Build.
var (
	ErrLarge  = errors.New("written out, the repeats of this pattern are too large")
	ErrMemory = errors.New("backreferences, looks and atomic groups need an engine that goes back")
	ErrEmpty  = errors.New("a repeat with a limit that prefers to take nothing needs an engine that goes back")
)

const maxStates = 5000

type builder struct {
	*NFA
	loose bool
}

type large struct{}

// Build makes the automaton of a pattern. A loose one leaves out what an
// automaton cannot do and cuts long repeats short; it takes at least the
// texts of the pattern, nearly always.
func Build(t *syntax.Tree, loose bool) (a *NFA, err error) {
	b := builder{&NFA{States: []State{{Op: Match, Node: t.Root}}}, loose}
	if !loose && len(Needs(t)) > 0 {
		return nil, ErrMemory
	}
	if !loose && slices.ContainsFunc(t.Nodes, shy) {
		return nil, ErrEmpty
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(large); !ok {
				panic(r)
			}
			a, err = nil, ErrLarge
		}
	}()
	b.Start = b.node(t.Root, 0)
	return b.NFA, nil
}

// Needs tells what keeps a pattern from being run without going back.
func Needs(t *syntax.Tree) []*syntax.Node {
	var out []*syntax.Node
	for _, n := range t.Nodes {
		if n.Op == syntax.Backref || n.Op == syntax.Look || n.Op == syntax.Atomic || n.Mode == syntax.Possessive {
			out = append(out, n)
		}
	}
	return out
}

// shy finds repeats with a limit whose inside would rather take nothing. A
// turn that takes nothing does not count, which a state cannot remember.
func shy(n *syntax.Node) bool {
	if n.Op != syntax.Repeat || n.Max == syntax.Endless || n.Max <= n.Min {
		return false
	}
	if least, _ := n.Subs[0].Width(); least > 0 {
		return false
	}
	found := false
	n.Subs[0].Walk(func(s *syntax.Node) {
		found = found || s.Mode == syntax.Lazy || s.Op == syntax.Alternate
	})
	return found
}

func (b builder) add(s State) int {
	if len(b.States) >= maxStates {
		panic(large{})
	}
	b.States = append(b.States, s)
	return len(b.States) - 1
}

// node adds the states of a node that goes on at next, and returns the
// first one.
func (b builder) node(n *syntax.Node, next int) int {
	switch n.Op {
	case syntax.Empty, syntax.Backref, syntax.Look:
		return next
	case syntax.Char:
		set := runeset.Runes(n.Rune)
		if n.Fold {
			set = set.Fold()
		}
		return b.add(State{Op: Char, Node: n, Set: set, Out: next})
	case syntax.Class:
		return b.add(State{Op: Char, Node: n, Set: n.Set, Out: next})
	case syntax.Capture, syntax.Group, syntax.Atomic:
		return b.node(n.Subs[0], next)
	case syntax.Concat:
		for i := len(n.Subs) - 1; i >= 0; i-- {
			next = b.node(n.Subs[i], next)
		}
		return next
	case syntax.Alternate:
		at := b.node(n.Subs[len(n.Subs)-1], next)
		for i := len(n.Subs) - 2; i >= 0; i-- {
			at = b.add(State{Op: Split, Node: n, Out: b.node(n.Subs[i], next), Alt: at})
		}
		return at
	case syntax.Repeat:
		return b.repeat(n, next)
	}
	return b.add(State{Op: Assert, Node: n, Out: next})
}

const looseTurns = 20 // that are written out in a loose automaton

func (b builder) repeat(n *syntax.Node, next int) int {
	least, most := n.Min, n.Max
	if b.loose {
		least = min(least, looseTurns)
		if most > looseTurns {
			most = syntax.Endless
		}
	}
	split := func(in, out int) State {
		if n.Mode == syntax.Lazy {
			in, out = out, in
		}
		return State{Op: Split, Node: n, Out: in, Alt: out}
	}
	at := next
	if most == syntax.Endless {
		at = b.add(State{})
		again := b.add(State{Op: Again, Node: n, Out: at})
		b.States[at] = split(b.node(n.Subs[0], again), next)
	} else {
		for range most - least {
			at = b.add(split(b.node(n.Subs[0], at), next))
		}
	}
	for range least {
		at = b.node(n.Subs[0], at)
	}
	return at
}
