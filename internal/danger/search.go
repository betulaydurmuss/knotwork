package danger

import (
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/runeset"
)

// lead is a word that can be repeated and read in more than one way.
type lead struct {
	prefix, pump string
	state        int  // where the ways part
	explode      bool // the ways multiply with each turn
}

// trip is a set of walkers that read the same word. Two of them have parted
// if parted is set.
type trip struct {
	at     [3]int
	parted bool
}

type seeker struct {
	*graph
	work int // steps that are left
}

const maxWork = 400_000

// word looks for the shortest word that takes walkers from one trip to
// another. inside tells whether a walker may go to a state.
func (s *seeker) word(from, to trip, walkers int, inside func(walker, state int) bool) (string, bool) {
	type step struct {
		before int
		char   rune
	}
	seen := map[trip]bool{}
	queue, steps := []trip{from}, []step{{-1, 0}}
	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		set := s.sets[cur.at[0]]
		for w := 1; w < walkers; w++ {
			set = set.And(s.sets[cur.at[w]])
		}
		char, ok := set.Pick()
		if !ok {
			continue
		}
		var go3 func(w int, next trip) bool
		go3 = func(w int, next trip) bool {
			if w == walkers {
				if s.work--; s.work < 0 {
					return true
				}
				if walkers == 2 && next.at[0] != next.at[1] {
					next.parted = true
				}
				if !seen[next] {
					seen[next] = true
					queue, steps = append(queue, next), append(steps, step{i, char})
				}
				return next == to
			}
			for _, e := range s.next[cur.at[w]] {
				if !inside(w, e.to) {
					continue
				}
				n := next
				n.at[w] = e.to
				if walkers == 2 && w == 1 && e.ways > 1 && cur.at[0] == cur.at[1] && next.at[0] == e.to {
					n.parted = true
				}
				if go3(w+1, n) {
					return true
				}
			}
			return false
		}
		if go3(0, trip{parted: cur.parted}) {
			if s.work < 0 {
				return "", false
			}
			at := slices.Index(queue, to)
			if from == to {
				at = 1 + slices.Index(queue[1:], to)
			}
			var out []rune
			for ; steps[at].before >= 0; at = steps[at].before {
				out = append(out, steps[at].char)
			}
			slices.Reverse(out)
			return string(out), true
		}
	}
	return "", false
}

// prefix is the shortest word that leads to a state.
func (s *seeker) prefix(to int) string {
	if to == 0 {
		return ""
	}
	type step struct {
		state, before int
	}
	var queue []step
	seen := map[int]bool{}
	add := func(es []edge, before int) {
		for _, e := range es {
			if !seen[e.to] && e.to != 0 {
				seen[e.to] = true
				queue = append(queue, step{e.to, before})
			}
		}
	}
	add(s.first, -1)
	for i := 0; i < len(queue); i++ {
		if queue[i].state == to {
			var out []rune
			for at := queue[i].before; at >= 0; at = queue[at].before {
				c, _ := s.sets[queue[at].state].Pick()
				out = append(out, c)
			}
			slices.Reverse(out)
			return string(out)
		}
		add(s.next[queue[i].state], i)
	}
	return ""
}

// exploding looks for a state that a word leads back to in two ways.
func (s *seeker) exploding() []lead {
	var out []lead
	done := map[int]bool{}
	for q := 1; q < len(s.next); q++ {
		if s.loop[q] < 0 || done[s.loop[q]] {
			continue
		}
		at := trip{at: [3]int{q, q}}
		end := at
		end.parted = true
		pump, ok := s.word(at, end, 2, func(_, state int) bool { return s.loop[state] == s.loop[q] })
		if ok {
			done[s.loop[q]] = true
			out = append(out, lead{s.prefix(q), pump, q, true})
		}
	}
	return out
}

// growing looks for two loops, one behind the other, that can share a word:
// each turn can belong to the first or to the second.
func (s *seeker) growing() []lead {
	var out []lead
	done := map[[2]int]bool{}
	for p := range s.next {
		if s.loop[p] < 0 {
			continue
		}
		for q := 1; q < len(s.next); q++ {
			one, two := s.loop[p], s.loop[q]
			pair := [2]int{one, two}
			if two < 0 || one == two || done[pair] || len(s.sets[p].And(s.sets[q])) == 0 {
				continue
			}
			pump, ok := s.word(trip{at: [3]int{p, p, q}}, trip{at: [3]int{p, q, q}}, 3, func(w, state int) bool {
				return w == 1 || w == 0 && s.loop[state] == one || w == 2 && s.loop[state] == two
			})
			if ok {
				done[pair] = true
				out = append(out, lead{s.prefix(p), pump, max(p, q), false})
			}
		}
	}
	return out
}

// strange returns characters that may end a match early.
func strange(set runeset.Set) []string {
	out := []string{"", "!", "\n", "\x00", "a", "0", " "}
	if c, ok := set.Not().Pick(); ok {
		out = append(out, string(c))
	}
	return out
}
