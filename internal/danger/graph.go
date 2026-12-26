// Package danger finds patterns that take very long on some texts, builds
// such a text and runs it to be sure.
package danger

import (
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/nfa"
	"github.com/betulaydurmuss/knotwork/internal/runeset"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// edge leads to a state that takes a character. ways is 2 if there are
// several paths to it, all without taking one.
type edge struct{ to, ways int }

// graph holds the states of a pattern that take a character. State 0 is not
// in the pattern: it stands for the attempts that start further on in the
// text, and takes anything.
type graph struct {
	sets  []runeset.Set
	nodes []*syntax.Node
	next  [][]edge
	first []edge // where a match can start
	loop  []int  // the number of the loop a state is in, -1 for none
}

const (
	maxGraph = 300  // states
	maxPaths = 4000 // that are followed from one state
)

// build makes the graph, or nil if it would be too large.
func build(a *nfa.NFA) *graph {
	index := map[int]int{}
	g := &graph{sets: []runeset.Set{{{Lo: 0, Hi: runeset.Max}}}, nodes: []*syntax.Node{nil}}
	for i, s := range a.States {
		if s.Op == nfa.Char && len(s.Set) > 0 {
			index[i] = len(g.sets)
			g.sets = append(g.sets, s.Set)
			g.nodes = append(g.nodes, s.Node)
		}
	}
	if len(g.sets) > maxGraph {
		return nil
	}
	g.next = make([][]edge, len(g.sets))
	g.first = reach(a, a.Start, index, true)
	g.next[0] = append([]edge{{0, 1}}, reach(a, a.Start, index, false)...)
	for i, s := range a.States {
		if at, ok := index[i]; ok {
			g.next[at] = reach(a, s.Out, index, false)
		}
	}
	g.loops()
	return g
}

// reach follows all paths from a state that take no character. A loop that
// starts over within a path made an empty turn, which engines do not allow.
func reach(a *nfa.NFA, from int, index map[int]int, start bool) []edge {
	ways := map[int]int{}
	var order []int
	on := make(map[int]bool)
	paths := 0
	var walk func(at int, again bool)
	walk = func(at int, again bool) {
		if paths++; paths > maxPaths || again && on[at] {
			return
		}
		switch s := &a.States[at]; s.Op {
		case nfa.Char:
			if i, ok := index[at]; ok {
				if ways[i] == 0 {
					order = append(order, i)
				}
				ways[i] = min(ways[i]+1, 2)
			}
		case nfa.Split:
			was := on[at]
			on[at] = true
			walk(s.Out, false)
			walk(s.Alt, false)
			on[at] = was
		case nfa.Again:
			walk(s.Out, true)
		case nfa.Assert:
			if start || s.Node.Op != syntax.TextStart {
				walk(s.Out, false)
			}
		}
	}
	walk(from, false)
	out := make([]edge, 0, len(order))
	for _, i := range order {
		out = append(out, edge{i, ways[i]})
	}
	return out
}

// loops numbers the strongly connected parts that hold a cycle.
func (g *graph) loops() {
	n := len(g.next)
	g.loop = make([]int, n)
	low, num, on := make([]int, n), make([]int, n), make([]bool, n)
	var stack []int
	count, parts := 0, 0
	var visit func(v int)
	visit = func(v int) {
		count++
		num[v], low[v], on[v] = count, count, true
		stack = append(stack, v)
		self := false
		for _, e := range g.next[v] {
			self = self || e.to == v
			if num[e.to] == 0 {
				visit(e.to)
				low[v] = min(low[v], low[e.to])
			} else if on[e.to] {
				low[v] = min(low[v], num[e.to])
			}
		}
		if low[v] != num[v] {
			return
		}
		at := slices.Index(stack, v)
		part := stack[at:]
		for _, w := range part {
			if on[w], g.loop[w] = false, parts; len(part) == 1 && !self {
				g.loop[w] = -1
			}
		}
		parts++
		stack = stack[:at]
	}
	for v := range n {
		if num[v] == 0 {
			visit(v)
		}
	}
}
