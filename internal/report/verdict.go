package report

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/danger"
	"github.com/betulaydurmuss/knotwork/internal/lint"
	"github.com/betulaydurmuss/knotwork/internal/port"
	"github.com/betulaydurmuss/knotwork/internal/sample"
	"github.com/betulaydurmuss/knotwork/internal/study"
	"github.com/betulaydurmuss/knotwork/internal/suite"
)

// Verdict puts what was found out about the speed into a sentence.
func Verdict(r danger.Report) string {
	switch r.Verdict {
	case danger.Explodes:
		return "The steps explode: a few more characters double them."
	case danger.Slow:
		s := "The steps grow with the square of the length."
		if r.Power > 2 {
			s = fmt.Sprintf("The steps grow with the length to the power of %d.", r.Power)
		}
		if r.Search {
			s += " That is because the pattern is tried again at every position."
		}
		return s
	case danger.Unknown:
		return "The pattern is too large to tell how the steps grow."
	}
	return "No text was found that takes more than its share of steps."
}

// Safety writes what the checks found.
func Safety(w io.Writer, format string, s study.Safety) error {
	if format == JSON {
		return writeJSON(w, s)
	}
	var b strings.Builder
	b.WriteString(Verdict(s.Report) + "\n")
	if a := s.Report.Attack; a != nil {
		fmt.Fprintf(&b, "\nTry it with %s, then %s again and again, then %s.\n\n", cell(format, a.Prefix), cell(format, a.Pump), cell(format, a.Suffix))
		var rows [][]string
		for i, r := range s.Report.Runs {
			steps := strconv.Itoa(r.Steps)
			if r.Stopped {
				steps = "more than " + strconv.Itoa(r.Steps)
			}
			straight := "-"
			if s.Straight != nil {
				straight = strconv.Itoa(s.Straight[i])
			}
			rows = append(rows, []string{strconv.Itoa(r.Length), steps, straight})
		}
		table(&b, format, []string{"length", "steps", "without going back"}, rows)
	}
	if len(s.Findings) > 0 {
		heading(&b, format, 2, "Findings")
		var rows [][]string
		for _, f := range s.Findings {
			fix := ""
			if f.CanFix {
				if fix = "write " + f.Fix; f.Fix == "" {
					fix = "leave it out"
				}
			}
			rows = append(rows, []string{f.Rule, string(f.Severity), span(f.From, f.To), f.Msg, fix})
		}
		table(&b, format, []string{"rule", "severity", "place", "finding", "repair"}, rows)
	}
	if s.Fixed != "" {
		b.WriteString("\nRepaired: " + cell(format, s.Fixed) + "\n")
	}
	return finish(w, &b)
}

func cell(format, s string) string {
	if s == "" {
		return "nothing"
	}
	if format == Markdown {
		return md(quoted(s))
	}
	return quoted(s)
}

// Port writes how a pattern fares with other engines.
func Port(w io.Writer, format string, rs []port.Result) error {
	if format == JSON {
		return writeJSON(w, rs)
	}
	var b strings.Builder
	var rows, notes [][]string
	for _, r := range rs {
		how := "as it is"
		if !r.Works {
			how = "not possible"
		} else if r.Changed {
			how = "written anew"
		}
		rows = append(rows, []string{r.Engine.Name, how, r.Pattern, r.Flags})
		for _, p := range r.Refused {
			notes = append(notes, []string{r.Engine.Name, "refused", p.What, p.Note})
		}
		for _, p := range r.Differs {
			notes = append(notes, []string{r.Engine.Name, "differs", p.What, p.Note})
		}
	}
	table(&b, format, []string{"engine", "works", "pattern", "flags"}, rows)
	if len(notes) > 0 {
		heading(&b, format, 2, "What to know")
		table(&b, format, []string{"engine", "kind", "part", "note"}, notes)
	}
	return finish(w, &b)
}

// Compare writes how two patterns differ.
func Compare(w io.Writer, format string, c sample.Comparison) error {
	if format == JSON {
		return writeJSON(w, c)
	}
	var b strings.Builder
	if len(c.Differences) == 0 {
		b.WriteString("No difference in " + plural(c.Tried, "text") + ". That is no proof that there is none.\n")
	} else {
		var rows [][]string
		for _, d := range c.Differences {
			rows = append(rows, []string{quoted(d.Text), span(d.A[0], d.A[1]), span(d.B[0], d.B[1])})
		}
		table(&b, format, []string{"text", "first", "second"}, rows)
		b.WriteString("\n" + plural(c.Tried, "text") + " tried\n")
	}
	fmt.Fprintf(&b, "%d steps for the first, %d for the second", c.StepsA, c.StepsB)
	if c.Stopped > 0 {
		fmt.Fprintf(&b, "; %s took too long", plural(c.Stopped, "text"))
	}
	b.WriteString("\n")
	return finish(w, &b)
}

// Suite writes what came of tests.
func Suite(w io.Writer, format string, os []suite.Outcome) error {
	if format == JSON {
		return writeJSON(w, os)
	}
	var b strings.Builder
	var rows, bad [][]string
	for _, o := range os {
		state := "ok"
		if len(o.Failures) > 0 {
			state = plural(len(o.Failures), "failure")
		}
		rows = append(rows, []string{o.Name, state, strconv.Itoa(o.Checks), strconv.Itoa(o.Steps)})
		for _, f := range o.Failures {
			bad = append(bad, []string{o.Name, quoted(f.Text), f.Msg})
		}
	}
	table(&b, format, []string{"test", "state", "checks", "most steps"}, rows)
	if len(bad) > 0 {
		heading(&b, format, 2, "Failures")
		table(&b, format, []string{"test", "text", "what"}, bad)
	}
	return finish(w, &b)
}

// Rules writes the rules of the checks.
func Rules(w io.Writer, format string, rs []lint.Rule) error {
	if format == JSON {
		return writeJSON(w, rs)
	}
	var b strings.Builder
	if len(rs) == 1 {
		r := rs[0]
		heading(&b, format, 1, r.ID+": "+r.Title)
		b.WriteString(line(format, r.Why) + "\n\n" + line(format, "found in  "+r.Bad) + "\n\n" + line(format, "better    "+r.Good) + "\n")
		return finish(w, &b)
	}
	var rows [][]string
	for _, r := range rs {
		rows = append(rows, []string{r.ID, string(r.Severity), r.Title, r.Bad, r.Good})
	}
	table(&b, format, []string{"rule", "severity", "title", "found in", "better"}, rows)
	return finish(w, &b)
}

func line(format, s string) string {
	if format == Markdown {
		return md(s)
	}
	return plain(s)
}

// Library writes the patterns of the library.
func Library(w io.Writer, format string, ts []suite.Test) error {
	if format == JSON {
		return writeJSON(w, ts)
	}
	var b strings.Builder
	var rows [][]string
	for _, t := range ts {
		rows = append(rows, []string{t.Name, t.Flags, t.Pattern, t.Match[0]})
	}
	table(&b, format, []string{"name", "flags", "pattern", "takes"}, rows)
	return finish(w, &b)
}
