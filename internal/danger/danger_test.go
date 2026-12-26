package danger

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/prog"
)

func check(t *testing.T, pattern string) Report {
	t.Helper()
	p, err := prog.Make(pattern, "")
	if err != nil {
		t.Fatal(err)
	}
	return Check(p)
}

func TestVerdicts(t *testing.T) {
	for _, x := range []struct {
		pattern, verdict string
		power            int
	}{
		{"^(a+)+$", Explodes, 0}, {"(a*)*b", Explodes, 0}, {"^(a|a)*$", Explodes, 0}, {"^(a|ab|b)*$", Explodes, 0}, {`^(\w+\s?)*$`, Explodes, 0}, {"^(.*)*x", Explodes, 0}, {"^((ab)*)+$", Explodes, 0},
		{`^([a-z0-9]+[-.]?)+@`, Explodes, 0}, {"^(a|b|[ab])+$", Explodes, 0}, {"(?=(a+)+$)b", Steady, 0}, {`^(([a-z])+.)+[A-Z]([a-z])+$`, Explodes, 0},
		{"^a*a*$", Slow, 2}, {"^a*a*a*$", Slow, 3}, {`^\s+|\s+$`, Slow, 2}, {"a*b", Slow, 2}, {`^.*,.*,.*;$`, Slow, 3}, {`^\d+\d+\d+x`, Slow, 3},
		{"^a*$", Steady, 0}, {"^(ab)*$", Steady, 0}, {`^(\w+\s)*$`, Steady, 0}, {"^(a|b)*$", Steady, 0}, {"abc", Steady, 0}, {"^(a?b)*$", Steady, 0}, {"(a+)+", Steady, 0}, {"^a++a++$", Steady, 0}, {"^(?>a+)+$", Steady, 0}, {`^"[^"]*"$`, Steady, 0}, {"", Steady, 0},
		{"^(a?)*$", Steady, 0}, {"^(a{1,30}){1,30}$", Explodes, 0}, {"^((((a{20}){20}){20}){20})$", Unknown, 0},
	} {
		t.Run(x.pattern, func(t *testing.T) {
			t.Parallel()
			if r := check(t, x.pattern); r.Verdict != x.verdict || r.Power != x.power {
				t.Errorf("%s %d, want %s %d (%+v)", r.Verdict, r.Power, x.verdict, x.power, r.Attack)
			}
		})
	}
}

func TestReport(t *testing.T) {
	r := check(t, "^x(a+)+$")
	if a := r.Attack; !strings.HasPrefix(a.Prefix, "x") || strings.Trim(a.Pump, "a") != "" || a.Suffix == "" || a.Text(3) != a.Prefix+strings.Repeat(a.Pump, 3)+a.Suffix || r.Node < 0 || len(r.Runs) < 5 || !r.Runs[len(r.Runs)-1].Stopped {
		t.Errorf("%+v %+v", r, a)
	}
	if r := check(t, `\s+$`); !r.Search || r.Verdict != Slow {
		t.Errorf("%+v", r)
	}
	if r := check(t, "^a*a*$"); r.Search {
		t.Errorf("%+v", r)
	}
}
