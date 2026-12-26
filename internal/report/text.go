package report

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/explain"
	"github.com/betulaydurmuss/knotwork/internal/study"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
	"github.com/betulaydurmuss/knotwork/internal/trace"
)

func span(from, to int) string {
	if from < 0 {
		return "-"
	}
	return fmt.Sprintf("%d-%d", from, to)
}

func quoted(s string) string { return strconv.Quote(s) }

// Matches writes the matches in a text.
func Matches(w io.Writer, format string, m study.Matches) error {
	if format == JSON {
		return writeJSON(w, m)
	}
	var b strings.Builder
	var rows [][]string
	for i, f := range m.Found {
		for _, g := range f.Groups {
			name, at := "match", strconv.Itoa(i+1)
			if g.Num > 0 {
				if at, name = "", "group "+strconv.Itoa(g.Num); g.Name != "" {
					name += " " + g.Name
				}
			}
			text := quoted(g.Text)
			if g.From < 0 {
				text = "took no part"
			}
			rows = append(rows, []string{at, name, span(g.From, g.To), text})
		}
	}
	if len(rows) > 0 {
		table(&b, format, []string{"no", "part", "place", "text"}, rows)
		b.WriteString("\n")
	}
	count := strconv.Itoa(len(m.Found)) + " matches"
	if len(m.Found) == 1 {
		count = "1 match"
	}
	b.WriteString(count + ", " + plural(m.Steps, "step"))
	if m.Stopped {
		b.WriteString("; stopped, the pattern takes too long on this text")
	}
	b.WriteString("\n")
	return finish(w, &b)
}

// Trace writes the steps of a run. The text is shown with a bar at the
// place the engine stands.
func Trace(w io.Writer, format string, t *syntax.Tree, text []rune, tr *trace.Trace) error {
	if format == JSON {
		return writeJSON(w, tr)
	}
	var b strings.Builder
	var rows [][]string
	for i, e := range tr.Events {
		rows = append(rows, []string{strconv.Itoa(i + 1), string(e.Kind), strconv.Itoa(e.Depth), around(text, e.To), trace.Say(t, text, e)})
	}
	table(&b, format, []string{"step", "kind", "open", "text", "what"}, rows)
	b.WriteString("\n")
	if tr.Cut {
		fmt.Fprintf(&b, "only the first %d of ", len(tr.Events))
	}
	fmt.Fprintf(&b, "%s, went back %s, at most %s open\n", plural(tr.Result.Steps, "step"), plural(tr.Backs, "time"), plural(tr.Deepest, "way"))
	if tr.Stopped {
		b.WriteString("stopped: the pattern takes too long on this text\n")
	}
	return finish(w, &b)
}

// around shows the text on both sides of a position.
func around(text []rune, pos int) string {
	from, to := max(0, pos-12), min(len(text), pos+12)
	return strings.TrimSpace(string(text[from:pos])) + "|" + strings.TrimSpace(string(text[pos:to]))
}

// Explain writes a pattern in words.
func Explain(w io.Writer, format string, lines []explain.Line, examples []string) error {
	if format == JSON {
		return writeJSON(w, map[string]any{"lines": lines, "examples": examples})
	}
	var b strings.Builder
	var rows [][]string
	for _, l := range lines {
		indent := "  "
		if format == Markdown {
			indent = "- "
		}
		rows = append(rows, []string{strings.Repeat(indent, l.Depth) + l.Text, l.What})
	}
	table(&b, format, []string{"part", "meaning"}, rows)
	if len(examples) > 0 {
		heading(&b, format, 2, "Takes for example")
		for _, s := range examples {
			if format == Markdown {
				b.WriteString("- " + md(quoted(s)) + "\n")
			} else {
				b.WriteString("  " + quoted(s) + "\n")
			}
		}
	}
	return finish(w, &b)
}
