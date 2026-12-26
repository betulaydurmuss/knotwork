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
