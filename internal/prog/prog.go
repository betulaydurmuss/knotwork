// Package prog turns the tree of a pattern into a list of instructions for
// a machine that backtracks.
package prog

import (
	"fmt"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/runeset"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// Op is what an instruction does.
type Op int

// The instructions.
const (
	Done      Op = iota
	Rune         // take the character Rune
	Set          // take one out of Set
	Assert       // look at the characters around, as Node says
	Backref      // take what group Reg holds
	Choice       // go on, and at X if that fails
	Jump         // go on at X
	Save         // put the position into register Reg
	LoopInit     // set the counter Reg to zero
	LoopTest     // once more, or on to X
	LoopEnter    // remember where a turn starts, forget its groups
	LoopBack     // count a turn and go back to X
	LookEnter    // remember position and choices
	LookLeave    // the inside of a look holds
	CutEnter     // remember the choices
	CutLeave     // drop the choices made since
)

var names = []string{"done", "rune", "set", "assert", "backref", "choice", "jump", "save", "loop-init", "loop-test", "loop-enter", "loop-back", "look-enter", "look-leave", "cut-enter", "cut-leave"}

func (o Op) String() string { return names[o] }

// Ins is an instruction.
type Ins struct {
	Op   Op
	Node *syntax.Node
	X    int
	Reg  int
	Rune rune
	Set  runeset.Set
	Back bool // from right to left, inside of a lookbehind
	// Clear lists the registers of groups that a turn of a loop forgets.
	Clear []int
}

// Prog is a pattern that can be run. Its registers are the ends of the
// groups first, then what loops and looks have to remember.
type Prog struct {
	Tree *syntax.Tree
	Ins  []Ins
	Regs int
}

type compiler struct{ *Prog }

// Compile makes the instructions of a pattern.
func Compile(t *syntax.Tree) *Prog {
	c := compiler{&Prog{Tree: t, Regs: 2 * len(t.Names)}}
	c.emit(Ins{Op: Save, Node: t.Root, Reg: 0})
	c.node(t.Root, false)
	c.emit(Ins{Op: Save, Node: t.Root, Reg: 1})
	c.emit(Ins{Op: Done, Node: t.Root})
	return c.Prog
}

// Make reads and compiles a pattern.
func Make(pattern, flags string) (*Prog, error) {
	t, err := syntax.Parse(pattern, flags)
	if err != nil {
		return nil, err
	}
	return Compile(t), nil
}

func (c compiler) emit(in Ins) int {
	c.Ins = append(c.Ins, in)
	return len(c.Ins) - 1
}

// here lets an instruction go on behind the last one.
func (c compiler) here(at int) { c.Ins[at].X = len(c.Ins) }

func (c compiler) regs(n int) int {
	c.Regs += n
	return c.Regs - n
}

func (c compiler) node(n *syntax.Node, back bool) {
	switch n.Op {
	case syntax.Empty:
	case syntax.Char:
		r := n.Rune
		if n.Fold {
			r = runeset.Fold(r)
		}
		c.emit(Ins{Op: Rune, Node: n, Rune: r, Back: back})
	case syntax.Class:
		c.emit(Ins{Op: Set, Node: n, Set: n.Set, Back: back})
	case syntax.Backref:
		c.emit(Ins{Op: Backref, Node: n, Reg: 2 * n.Num, Back: back})
	case syntax.Concat:
		for i := range n.Subs {
			if back {
				i = len(n.Subs) - 1 - i
			}
			c.node(n.Subs[i], back)
		}
	case syntax.Alternate:
		c.alternate(n, back)
	case syntax.Capture:
		first, last := 2*n.Num, 2*n.Num+1
		if back {
			first, last = last, first
		}
		c.emit(Ins{Op: Save, Node: n, Reg: first})
		c.node(n.Subs[0], back)
		c.emit(Ins{Op: Save, Node: n, Reg: last})
	case syntax.Group:
		c.node(n.Subs[0], back)
	case syntax.Atomic:
		c.cut(n, func() { c.node(n.Subs[0], back) })
	case syntax.Repeat:
		if n.Mode == syntax.Possessive {
			c.cut(n, func() { c.loop(n, back) })
		} else {
			c.loop(n, back)
		}
	case syntax.Look:
		reg := c.regs(2)
		at := c.emit(Ins{Op: LookEnter, Node: n, Reg: reg})
		c.node(n.Subs[0], n.Behind)
		c.emit(Ins{Op: LookLeave, Node: n, Reg: reg})
		c.here(at)
	default:
		c.emit(Ins{Op: Assert, Node: n})
	}
}

func (c compiler) alternate(n *syntax.Node, back bool) {
	var ends []int
	for i, s := range n.Subs {
		if i == len(n.Subs)-1 {
			c.node(s, back)
			break
		}
		next := c.emit(Ins{Op: Choice, Node: n})
		c.node(s, back)
		ends = append(ends, c.emit(Ins{Op: Jump, Node: n}))
		c.here(next)
	}
	for _, e := range ends {
		c.here(e)
	}
}

func (c compiler) loop(n *syntax.Node, back bool) {
	reg := c.regs(2)
	c.emit(Ins{Op: LoopInit, Node: n, Reg: reg})
	test := c.emit(Ins{Op: LoopTest, Node: n, Reg: reg})
	var forget []int
	n.Subs[0].Walk(func(s *syntax.Node) {
		if s.Op == syntax.Capture {
			forget = append(forget, 2*s.Num, 2*s.Num+1)
		}
	})
	c.emit(Ins{Op: LoopEnter, Node: n, Reg: reg, Clear: forget})
	c.node(n.Subs[0], back)
	c.emit(Ins{Op: LoopBack, Node: n, Reg: reg, X: test})
	c.here(test)
}

func (c compiler) cut(n *syntax.Node, inside func()) {
	reg := c.regs(1)
	c.emit(Ins{Op: CutEnter, Node: n, Reg: reg})
	inside()
	c.emit(Ins{Op: CutLeave, Node: n, Reg: reg})
}

// String lists the instructions.
func (p *Prog) String() string {
	var b strings.Builder
	for i, in := range p.Ins {
		fmt.Fprintf(&b, "%3d %-10s", i, in.Op)
		switch in.Op {
		case Rune:
			fmt.Fprintf(&b, " %q", in.Rune)
		case Set, Assert:
			b.WriteString(" " + p.Tree.Text(in.Node))
		case Choice, Jump, LoopTest, LoopBack, LookEnter:
			fmt.Fprintf(&b, " to %d", in.X)
		case Save, Backref:
			fmt.Fprintf(&b, " %d", in.Reg)
		}
		if in.Back {
			b.WriteString(" backwards")
		}
		b.WriteString("\n")
	}
	return b.String()
}
