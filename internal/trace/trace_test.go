package trace

import (
	"slices"
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/prog"
)

func record(t *testing.T, pattern, text string, most int) (*prog.Prog, *Trace) {
	t.Helper()
	p, err := prog.Make(pattern, "")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := Record(p, []rune(text), 0, most, 5000)
	if err != nil {
		t.Fatal(err)
	}
	return p, tr
}

func TestRecord(t *testing.T) {
	_, tr := record(t, "(a+)b", "aac", 1000)
	sum := func(ns []int) (n int) {
		for _, v := range ns {
			n += v
		}
		return n
	}
	if len(tr.Events) != tr.Result.Steps || sum(tr.ByNode) != tr.Result.Steps || sum(tr.ByPos) != tr.Result.Steps || tr.Backs == 0 || tr.Deepest != 2 || tr.Cut || tr.Stopped || tr.Result.Groups != nil {
		t.Errorf("%+v", tr)
	}
	if g := tr.At(0); !slices.Equal(g, []int{-1, -1, -1, -1}) {
		t.Error(g)
	}
	_, tr = record(t, "(a+)b", "aab", 1000)
	if g := tr.At(len(tr.Events) - 1); !slices.Equal(g, []int{0, 3, 0, 2}) {
		t.Error(g)
	}
}

func TestLimits(t *testing.T) {
	_, tr := record(t, "^(a+)+$", strings.Repeat("a", 30)+"!", 100)
	if !tr.Cut || !tr.Stopped || len(tr.Events) != 100 || tr.Result.Steps < 5000 {
		t.Errorf("%d events, %d steps", len(tr.Events), tr.Result.Steps)
	}
}

func TestSay(t *testing.T) {
	for _, x := range []struct{ pattern, text, want string }{
		{"a*b", "ac", `start at position 0; a*: another turn, keep going on for later; a takes "a"; a*: another turn, keep going on for later; a does not take "c"; go back to position 1, to the choice at a*; b does not take "c"; go back to position 0, to the choice at a*; b does not take "a"; no way is left from position 0`},
		{"a|b", "b", `start at position 0; a|b: try this branch, keep the next for later; a does not take "b"; go back to position 0, to the choice at a|b; b takes "b"; match, up to position 1`},
		{"^(?>a?)$", "a", `start at position 0; ^ holds; a?: another turn, keep going on for later; a takes "a"; a?: no choice here; (?>a?): forget the ways that were kept; $ holds; match, up to position 1`},
		{"a(?!b)", "ab", `start at position 0; a takes "a"; b takes "b"; (?!b): what must not be here is here; no way is left from position 0`},
		{"a??b", "", `start at position 0; a??: go on, keep another turn for later; b finds the end of the text; go back to position 0, to the choice at a??; a finds the end of the text; no way is left from position 0`},
	} {
		p, tr := record(t, x.pattern, x.text, 1000)
		var out []string
		for _, e := range tr.Events {
			if out = append(out, Say(p.Tree, []rune(x.text), e)); strings.HasPrefix(out[len(out)-1], "no way") {
				break
			}
		}
		if got := strings.Join(out, "; "); got != x.want {
			t.Errorf("%s\n got %s\nwant %s", x.pattern, got, x.want)
		}
	}
}
