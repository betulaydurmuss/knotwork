package report

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/danger"
	"github.com/betulaydurmuss/knotwork/internal/study"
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
