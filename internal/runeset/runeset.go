// Package runeset holds sets of characters as sorted ranges.
package runeset

import (
	"slices"
	"sort"
	"sync"
	"unicode"
)

// Max is the last character there is.
const Max = unicode.MaxRune

// Range is a run of characters, both ends included.
type Range struct{ Lo, Hi rune }

// Set is sorted and its ranges neither touch nor overlap.
type Set []Range

// Of makes a set of ranges in any order.
func Of(rs ...Range) Set {
	rs = slices.Clone(rs)
	slices.SortFunc(rs, func(a, b Range) int { return int(a.Lo) - int(b.Lo) })
	var out Set
	for _, r := range rs {
		switch n := len(out); {
		case r.Lo > r.Hi:
		case n > 0 && r.Lo <= out[n-1].Hi+1:
			out[n-1].Hi = max(out[n-1].Hi, r.Hi)
		default:
			out = append(out, r)
		}
	}
	return out
}

// Runes makes a set of single characters.
func Runes(rs ...rune) Set {
	out := make([]Range, len(rs))
	for i, r := range rs {
		out[i] = Range{r, r}
	}
	return Of(out...)
}

// Table makes a set of a table of the unicode package.
func Table(t *unicode.RangeTable) Set {
	var out []Range
	add := func(lo, hi, stride rune) {
		if stride == 1 {
			out = append(out, Range{lo, hi})
			return
		}
		for r := lo; r <= hi; r += stride {
			out = append(out, Range{r, r})
		}
	}
	for _, r := range t.R16 {
		add(rune(r.Lo), rune(r.Hi), rune(r.Stride))
	}
	for _, r := range t.R32 {
		add(rune(r.Lo), rune(r.Hi), rune(r.Stride)) //nolint:gosec // runes fit
	}
	return Of(out...)
}

// Has tells whether a character is in the set.
func (s Set) Has(r rune) bool {
	i := sort.Search(len(s), func(i int) bool { return s[i].Hi >= r })
	return i < len(s) && s[i].Lo <= r
}

// Union joins sets.
func Union(sets ...Set) Set { return Of(slices.Concat(sets...)...) }

// Not returns all other characters.
func (s Set) Not() Set {
	var out Set
	next := rune(0)
	for _, r := range s {
		if r.Lo > next {
			out = append(out, Range{next, r.Lo - 1})
		}
		next = r.Hi + 1
	}
	if next <= Max {
		out = append(out, Range{next, Max})
	}
	return out
}

// And returns what two sets share.
func (s Set) And(o Set) Set {
	var out Set
	for i, j := 0, 0; i < len(s) && j < len(o); {
		lo, hi := max(s[i].Lo, o[j].Lo), min(s[i].Hi, o[j].Hi)
		if lo <= hi {
			out = append(out, Range{lo, hi})
		}
		if s[i].Hi < o[j].Hi {
			i++
		} else {
			j++
		}
	}
	return out
}

// Size counts the characters.
func (s Set) Size() int {
	n := 0
	for _, r := range s {
		n += int(r.Hi-r.Lo) + 1
	}
	return n
}

// Pick returns the character that is easiest to read, and whether there
// is one.
func (s Set) Pick() (rune, bool) {
	for _, r := range []Range{{'a', 'z'}, {'0', '9'}, {'A', 'Z'}, {' ', '~'}} {
		if got := s.And(Set{r}); len(got) > 0 {
			return got[0].Lo, true
		}
	}
	if len(s) == 0 {
		return 0, false
	}
	return s[0].Lo, true
}

// cased lists the characters that have another case.
var cased = sync.OnceValue(func() []rune {
	var out []rune
	for r := range rune(0x1ffff) {
		if unicode.SimpleFold(r) != r {
			out = append(out, r)
		}
	}
	return out
})

// Fold adds the other cases of all characters.
func (s Set) Fold() Set {
	var more []Range
	for _, r := range cased() {
		if !s.Has(r) {
			continue
		}
		for o := unicode.SimpleFold(r); o != r; o = unicode.SimpleFold(o) {
			more = append(more, Range{o, o})
		}
	}
	if more == nil {
		return s
	}
	return Of(append(more, s...)...)
}

// Fold brings the cases of a character to one of them.
func Fold(r rune) rune {
	least := r
	for o := unicode.SimpleFold(r); o != r; o = unicode.SimpleFold(o) {
		least = min(least, o)
	}
	return least
}
