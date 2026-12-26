package lint

import (
	"cmp"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// Fix writes a pattern with all repairs that do not touch each other. It
// returns the pattern unchanged if the outcome could not be read.
func Fix(t *syntax.Tree, fs []Finding) (string, int) {
	fs = slices.DeleteFunc(slices.Clone(fs), func(f Finding) bool { return !f.CanFix })
	slices.SortStableFunc(fs, func(a, b Finding) int { return cmp.Compare(b.From, a.From) })
	out, before, count := slices.Clone(t.Runes), len(t.Runes)+1, 0
	for _, f := range fs {
		if f.To > before {
			continue
		}
		out = slices.Replace(out, f.From, f.To, []rune(f.Fix)...)
		before = f.From
		count++
	}
	if _, err := syntax.Parse(string(out), t.Flags); err != nil {
		return t.Pattern, 0
	}
	return string(out), count
}
