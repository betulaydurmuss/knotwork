package report

import (
	"io"
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/explain"
	"github.com/betulaydurmuss/knotwork/internal/library"
	"github.com/betulaydurmuss/knotwork/internal/lint"
	"github.com/betulaydurmuss/knotwork/internal/port"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/sample"
	"github.com/betulaydurmuss/knotwork/internal/study"
	"github.com/betulaydurmuss/knotwork/internal/suite"
	"github.com/betulaydurmuss/knotwork/internal/trace"
)

func compile(t *testing.T, pattern string) *prog.Prog {
	t.Helper()
	p, err := prog.Make(pattern, "")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// shows writes in all formats. The table has to hold the texts wanted.
func shows(t *testing.T, write func(w io.Writer, format string) error, want ...string) {
	t.Helper()
	for _, format := range []string{Table, JSON, Markdown} {
		var b strings.Builder
		if err := write(&b, format); err != nil {
			t.Fatal(err)
		}
		got := b.String()
		if format == JSON && !strings.HasPrefix(got, "{") && !strings.HasPrefix(got, "[") || !strings.HasSuffix(got, "\n") {
			t.Errorf("%s: %s", format, got)
		}
		for _, s := range want {
			if format == Table && !strings.Contains(got, s) {
				t.Errorf("no %q in\n%s", s, got)
			}
		}
	}
}

func TestMatches(t *testing.T) {
	p := compile(t, "(?<x>a)|(b)")
	shows(t, func(w io.Writer, f string) error { return Matches(w, f, study.Find(p, []rune("ab"), 9, 0)) }, "group 1 x", "took no part", `"b"`, "2 matches, ")
	shows(t, func(w io.Writer, f string) error {
		return Matches(w, f, study.Find(compile(t, "(a+)+b"), []rune("aaaaaaaaaaaaaaaaaaaaaaaa"), 9, 100))
	}, "0 matches", "stopped")
}

func TestTrace(t *testing.T) {
	p, text := compile(t, "a+b"), []rune("aac")
	tr, err := trace.Record(p, text, 0, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	shows(t, func(w io.Writer, f string) error { return Trace(w, f, p.Tree, text, tr) }, "a|ac", `a takes "a"`, "only the first 4 of ")
}

func TestExplain(t *testing.T) {
	p := compile(t, "(a|b)+")
	shows(t, func(w io.Writer, f string) error { return Explain(w, f, explain.Lines(p.Tree), []string{"ab"}) }, "group 1", "Takes for example", `"ab"`)
}

func TestSafety(t *testing.T) {
	for pattern, want := range map[string][]string{"^(a+)+[b]$": {"explode", "KW101", "write b", "more than 1000000", "Repaired: \"^(a+)+b$\""}, "^a*a*$": {"square"}, "^a*a*a*$": {"power of 3"}, `\s+$`: {"tried again"}, "^a$": {"No text was found"}, "^((((a{20}){20}){20}){20})$": {"too large"}, `[\w\d]`: {"leave it out"}} {
		p := compile(t, pattern)
		shows(t, func(w io.Writer, f string) error { return Safety(w, f, study.Check(p)) }, want...)
	}
}

func TestPort(t *testing.T) {
	p := compile(t, `(?<a>\d)\k<a>`)
	shows(t, func(w io.Writer, f string) error { return Port(w, f, port.All(p.Tree)) }, "not possible", "written anew", "as it is", "(?P<a>", "differs", "refused")
}

func TestCompare(t *testing.T) {
	a, b := compile(t, "a|ab"), compile(t, "ab|a")
	shows(t, func(w io.Writer, f string) error { return Compare(w, f, sample.Compare(a, b, nil, 50, 5)) }, `"ab"`, "0-1", "0-2", "tried")
	shows(t, func(w io.Writer, f string) error { return Compare(w, f, sample.Compare(a, a, nil, 50, 5)) }, "No difference")
}

func TestSuite(t *testing.T) {
	os := []suite.Outcome{suite.Run(suite.Test{Name: "good", Pattern: "a", Match: []string{"a"}}), suite.Run(suite.Test{Name: "bad", Pattern: "a", Match: []string{"b"}})}
	shows(t, func(w io.Writer, f string) error { return Suite(w, f, os) }, "ok", "1 failure", "should match")
}

func TestRulesAndLibrary(t *testing.T) {
	shows(t, func(w io.Writer, f string) error { return Rules(w, f, lint.Rules()) }, "KW101", "KW405")
	shows(t, func(w io.Writer, f string) error { return Rules(w, f, lint.Rules()[:1]) }, "KW101: ", "better ")
	shows(t, func(w io.Writer, f string) error { return Library(w, f, library.All()) }, "ipv4", "192.0.2.1")
}
