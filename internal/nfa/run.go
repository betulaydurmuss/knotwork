package nfa

// Result is the outcome of a run.
type Result struct {
	From  int   `json:"from"` // -1 without a match
	To    int   `json:"to"`
	Steps int   `json:"steps"`
	Ways  []int `json:"ways"` // that were open at each position
}

type thread struct{ state, from int }

type runner struct {
	*NFA
	text  []rune
	seen  []int // the round in which a state was reached
	round int
	steps int
}

// Run looks for the first match, and prefers the same one as an engine
// that goes back.
func (a *NFA) Run(text []rune) Result {
	r := &runner{NFA: a, text: text, seen: make([]int, len(a.States))}
	res := Result{From: -1, To: -1}
	var now, next []thread
	for pos := 0; ; pos++ {
		if res.From < 0 {
			if len(now) == 0 {
				r.round++
			}
			now = r.follow(now, thread{a.Start, pos}, pos)
		}
		res.Ways = append(res.Ways, len(now))
		r.round++
		next = next[:0]
		for _, t := range now {
			s := &a.States[t.state]
			if s.Op == Match {
				res.From, res.To = t.from, pos
				break // the ways behind this one count less
			}
			r.steps++
			if pos < len(text) && s.Set.Has(text[pos]) {
				next = r.follow(next, thread{s.Out, t.from}, pos+1)
			}
		}
		now, next = next, now
		if pos >= len(text) || res.From >= 0 && len(now) == 0 {
			break
		}
	}
	res.Steps = r.steps
	return res
}

// follow adds the states that can be reached without taking a character.
func (r *runner) follow(to []thread, t thread, pos int) []thread {
	if r.seen[t.state] == r.round {
		return to
	}
	r.seen[t.state] = r.round
	r.steps++
	switch s := &r.States[t.state]; s.Op {
	case Split:
		to = r.follow(to, thread{s.Out, t.from}, pos)
		return r.follow(to, thread{s.Alt, t.from}, pos)
	case Again:
		return r.follow(to, thread{s.Out, t.from}, pos)
	case Assert:
		if s.Node.Holds(r.text, pos) {
			return r.follow(to, thread{s.Out, t.from}, pos)
		}
		return to
	}
	return append(to, t)
}
