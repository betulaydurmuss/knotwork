package study

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/danger"
	"github.com/betulaydurmuss/knotwork/internal/prog"
)

func compile(t *testing.T, pattern string) *prog.Prog {
	t.Helper()
	p, err := prog.Make(pattern, "")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFind(t *testing.T) {
	m := Find(compile(t, `(?<k>\w)=(\d)?`), []rune("é a=1 b="), 10, 0)
	if len(m.Found) != 2 || m.Found[0].Groups[1].Text != "a" || m.Found[0].Groups[1].Name != "k" || m.Found[0].Groups[0].From != 2 || m.Found[1].Groups[2].From != -1 {
		t.Errorf("%+v", m)
	}
	if m := Find(compile(t, "(a+)+b"), []rune(strings.Repeat("a", 30)), 10, 1000); !m.Stopped {
		t.Error("ran on")
	}
}

func TestDebug(t *testing.T) {
	l, err := Debug(compile(t, "a+b"), "xaab", 0, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Trace.Events) != 5 || len(l.Says) != 5 || !l.Trace.Cut || len(l.Matches.Found) != 1 || l.Straight.Result == nil || l.Straight.To != 4 || len(l.Explain) == 0 {
		t.Errorf("%+v", l)
	}
	if l, err := Debug(compile(t, `(a)\1`), "aa", 0, 5); err != nil || l.Straight.Result != nil || l.Straight.Why == "" {
		t.Errorf("%+v %v", l, err)
	}
	if _, err := Debug(compile(t, "a"), "a", 2, 5); err == nil {
		t.Error("started behind the text")
	}
	if _, err := Debug(compile(t, "a"), strings.Repeat("a", MaxText+1), 0, 5); err == nil {
		t.Error("took a text that is too long")
	}
}

func TestCheck(t *testing.T) {
	s := Check(compile(t, "^(a+)+[b]$"))
	if s.Report.Verdict != danger.Explodes || s.Fixed != "^(a+)+b$" || len(s.Straight) != len(s.Report.Runs) || s.Straight[len(s.Straight)-1] > 1000 {
		t.Errorf("%+v", s)
	}
	if s := Check(compile(t, "^a$")); s.Straight != nil || s.Fixed != "" || len(s.Findings) != 0 {
		t.Errorf("%+v", s)
	}
}

func TestExamples(t *testing.T) {
	if got := Examples(compile(t, `\d{3}`), 4); len(got) != 4 {
		t.Error(got)
	}
}
