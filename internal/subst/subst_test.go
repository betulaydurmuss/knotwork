package subst

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/prog"
)

func replace(t *testing.T, pattern, text, with string) (string, error) {
	t.Helper()
	p, err := prog.Make(pattern, "")
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := Replace(p, text, with, 1000)
	return out, err
}

func TestReplace(t *testing.T) {
	for _, x := range [][4]string{
		{`(\w+) (\w+)`, "one two, three four", "$2 $1", "two one, four three"},
		{`(?<y>\d+)-(?<m>\d+)`, "2024-05", "${m}/${y} $& ${1}$$", "05/2024 2024-05 2024$"},
		{"x*", "abc", "-", "-a-b-c-"}, {"a|(b)", "ab", "[$1]", "[][b]"}, {"(a)", "a", "$10", "a0"}, {"é", "caféé", "e", "cafee"}, {"q", "abc", "x", "abc"}, {"b", "abc", "", "ac"},
	} {
		if got, err := replace(t, x[0], x[1], x[2]); err != nil || got != x[3] {
			t.Errorf("%s: %q %v, want %q", x[0], got, err, x[3])
		}
	}
}

func TestMistakes(t *testing.T) {
	for with, want := range map[string]string{"$2": "no group 2", "${q}": "no group q", "$": "write $$", "$x": "write $$", "${a": "needs the name", "${}": "needs the name"} {
		if _, err := replace(t, "(a)", "a", with); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", with, err)
		}
	}
}
