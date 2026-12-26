package vm

import (
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/runeset"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// step runs one instruction. It returns where to go on, or false if the
// instruction does not work out.
func (m *machine) step(in *prog.Ins, pc, pos int) (nextPC, nextPos int, ok bool) {
	switch in.Op {
	case prog.Rune, prog.Set, prog.Backref:
		return m.take(in, pc, pos)
	case prog.Assert:
		if !in.Node.Holds(m.text, pos) {
			m.note(Fail, in.Node, pos, pos)
			return 0, 0, false
		}
		m.note(Hold, in.Node, pos, pos)
	case prog.Choice:
		m.leave(in.X, pos, pc)
		m.note(Choose, in.Node, pos, pos)
	case prog.Jump:
		return in.X, pos, true
	case prog.Save:
		m.set(in.Reg, pos)
	case prog.LoopInit, prog.LoopTest, prog.LoopEnter, prog.LoopBack:
		return m.loop(in, pc, pos)
	case prog.LookEnter:
		m.set(in.Reg, len(m.open))
		m.set(in.Reg+1, pos)
		on := -1
		if in.Node.Not {
			on = in.X
		}
		m.leave(on, pos, pc)
	case prog.LookLeave:
		return m.lookLeave(in, pc, pos)
	case prog.CutEnter:
		m.set(in.Reg, len(m.open))
		m.leave(-1, pos, pc)
	case prog.CutLeave:
		m.open = m.open[:m.regs[in.Reg]]
		m.note(Cut, in.Node, pos, pos)
	}
	return pc + 1, pos, true
}

func (m *machine) take(in *prog.Ins, pc, pos int) (nextPC, nextPos int, ok bool) {
	n := 1
	if in.Op == prog.Backref {
		n, ok = m.repeats(in, pos)
	} else {
		at := pos
		if in.Back {
			at--
		}
		ok = at >= 0 && at < len(m.text) && fits(in, m.text[at])
	}
	if !ok {
		m.note(Fail, in.Node, pos, pos)
		return 0, 0, false
	}
	to := pos + n
	if in.Back {
		to = pos - n
	}
	m.note(Take, in.Node, pos, to)
	return pc + 1, to, true
}

func fits(in *prog.Ins, r rune) bool {
	if in.Op == prog.Set {
		return in.Set.Has(r)
	}
	return r == in.Rune || in.Node.Fold && runeset.Fold(r) == in.Rune
}

// repeats compares the text with what a group holds. A group that took no
// part fits everywhere.
func (m *machine) repeats(in *prog.Ins, pos int) (int, bool) {
	from, to := m.regs[in.Reg], m.regs[in.Reg+1]
	if from < 0 || to < 0 {
		return 0, true
	}
	n, at := to-from, pos
	if in.Back {
		at -= n
	}
	if at < 0 || at+n > len(m.text) {
		return 0, false
	}
	for i := range n {
		a, b := m.text[from+i], m.text[at+i]
		if a != b && (!in.Node.Fold || runeset.Fold(a) != runeset.Fold(b)) {
			return 0, false
		}
	}
	return n, true
}

// loop runs the instructions of a repeat. Its registers are the turns made
// and where the last one started.
func (m *machine) loop(in *prog.Ins, pc, pos int) (nextPC, nextPos int, ok bool) {
	n := in.Node
	switch in.Op {
	case prog.LoopInit:
		m.set(in.Reg, 0)
	case prog.LoopEnter:
		m.set(in.Reg+1, pos)
		for _, reg := range in.Clear {
			if m.regs[reg] >= 0 {
				m.set(reg, -1)
			}
		}
	case prog.LoopBack:
		turns := m.regs[in.Reg]
		if turns >= n.Min && pos == m.regs[in.Reg+1] { // a turn that took nothing leads nowhere
			m.note(Fail, n, pos, pos)
			return 0, 0, false
		}
		if turns < n.Min || n.Max != syntax.Endless {
			m.set(in.Reg, turns+1)
		}
		return in.X, pos, true
	case prog.LoopTest:
		switch turns := m.regs[in.Reg]; {
		case turns < n.Min:
			m.note(Turn, n, pos, pos)
		case n.Max != syntax.Endless && turns >= n.Max:
			m.note(Turn, n, pos, pos)
			return in.X, pos, true
		case n.Mode == syntax.Lazy:
			m.leave(pc+1, pos, pc)
			m.note(Choose, n, pos, pos)
			return in.X, pos, true
		default:
			m.leave(in.X, pos, pc)
			m.note(Choose, n, pos, pos)
		}
	}
	return pc + 1, pos, true
}

// lookLeave ends a look whose inside holds: the choices in it are dropped
// and the position is the one before.
func (m *machine) lookLeave(in *prog.Ins, pc, pos int) (nextPC, nextPos int, ok bool) {
	depth, was := m.regs[in.Reg], m.regs[in.Reg+1]
	if in.Node.Not {
		m.undo(m.open[depth].trail)
		m.open = m.open[:depth]
		m.note(Fail, in.Node, pos, pos)
		return 0, 0, false
	}
	m.open = m.open[:depth]
	m.note(Hold, in.Node, was, was)
	return pc + 1, was, true
}
