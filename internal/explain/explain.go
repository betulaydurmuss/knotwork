// Package explain puts patterns into words.
package explain

import (
	"fmt"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// Line explains a part of a pattern.
type Line struct {
	Node  int    `json:"node"`
	Depth int    `json:"depth"`
	From  int    `json:"from"`
	To    int    `json:"to"`
	Text  string `json:"text"`
	What  string `json:"what"`
}

// Lines explains a pattern from the outside in.
func Lines(t *syntax.Tree) []Line {
	var out []Line
	var walk func(n *syntax.Node, depth int)
	walk = func(n *syntax.Node, depth int) {
		if n.Op == syntax.Concat {
			for i := 0; i < len(n.Subs); i++ {
				if last := literal(n.Subs, i); last > i {
					l := Line{n.Subs[i].ID, depth, n.Subs[i].From, n.Subs[last].To, "", ""}
					l.Text = string(t.Runes[l.From:l.To])
					var b strings.Builder
					for _, c := range n.Subs[i : last+1] {
						b.WriteRune(c.Rune)
					}
					l.What = "the text " + quote(b.String()) + anyCase(n.Subs[i])
					out = append(out, l)
					i = last
					continue
				}
				walk(n.Subs[i], depth)
			}
			return
		}
		out = append(out, Line{n.ID, depth, n.From, n.To, t.Text(n), What(t, n)})
		if n.Op == syntax.Repeat && leaf(n.Subs[0]) {
			return
		}
		for _, s := range n.Subs {
			walk(s, depth+1)
		}
	}
	walk(t.Root, 0)
	return out
}

func leaf(n *syntax.Node) bool { return n.Op == syntax.Char || n.Op == syntax.Class }

// literal returns where a run of plain characters ends.
func literal(subs []*syntax.Node, at int) int {
	last := at
	for last < len(subs) && subs[last].Op == syntax.Char && subs[last].Fold == subs[at].Fold {
		last++
	}
	return max(at, last-1)
}

func anyCase(n *syntax.Node) string {
	if n.Fold {
		return " in upper or lower case"
	}
	return ""
}

// What says in a few words what a node does.
func What(t *syntax.Tree, n *syntax.Node) string {
	switch n.Op {
	case syntax.Empty:
		return "nothing at all, which always fits"
	case syntax.Char:
		if s, ok := special[n.Rune]; ok {
			return s
		}
		return "the character " + Rune(n.Rune) + anyCase(n)
	case syntax.Class:
		return class(t, n)
	case syntax.LineStart:
		return "the start of a line"
	case syntax.LineEnd:
		return "the end of a line"
	case syntax.TextStart:
		return "the start of the text"
	case syntax.TextEnd:
		return "the end of the text"
	case syntax.Word:
		return "the edge of a word"
	case syntax.NotWord:
		return "any place but the edge of a word"
	case syntax.Capture:
		if n.Name != "" {
			return fmt.Sprintf("group %d, called %s", n.Num, n.Name)
		}
		return fmt.Sprintf("group %d", n.Num)
	case syntax.Group:
		return "a group without a number"
	case syntax.Atomic:
		return "a group that never gives back what it took"
	case syntax.Look:
		return look(n)
	case syntax.Repeat:
		return repeat(t, n)
	case syntax.Backref:
		if n.Name != "" {
			return "the same text that the group " + n.Name + " took" + anyCase(n)
		}
		return fmt.Sprintf("the same text that group %d took%s", n.Num, anyCase(n))
	case syntax.Alternate:
		return fmt.Sprintf("the first of these %d that works out", len(n.Subs))
	}
	return "one after the other"
}

func look(n *syntax.Node) string {
	where, is := "after this place comes", ""
	if n.Behind {
		where = "before this place stands"
	}
	if n.Not {
		is = " none of"
	}
	return "only if " + where + is + " the following; takes nothing"
}

func repeat(t *syntax.Tree, n *syntax.Node) string {
	var many string
	switch {
	case n.Min == 0 && n.Max == 1:
		many = "once or not at all"
	case n.Max == syntax.Endless && n.Min == 0:
		many = "any number of times"
	case n.Max == syntax.Endless && n.Min == 1:
		many = "once or more"
	case n.Max == syntax.Endless:
		many = fmt.Sprintf("%d times or more", n.Min)
	case n.Min == n.Max:
		many = fmt.Sprintf("exactly %d times", n.Min)
	default:
		many = fmt.Sprintf("%d to %d times", n.Min, n.Max)
	}
	if n.Min != n.Max {
		switch n.Mode {
		case syntax.Lazy:
			many += ", as few as possible"
		case syntax.Possessive:
			many += ", as many as possible, and never fewer again"
		default:
			many += ", as many as possible"
		}
	}
	if leaf(n.Subs[0]) {
		return What(t, n.Subs[0]) + ", " + many
	}
	return "the following " + many
}

var shorthands = map[string]string{
	`\d`: "a digit", `\D`: "anything but a digit", `\w`: "a letter, digit or underscore", `\W`: "anything but a letter, digit or underscore",
	`\s`: "white space", `\S`: "anything but white space", "[]": "no character, so this never fits", "[^]": "any character",
}

func class(t *syntax.Tree, n *syntax.Node) string {
	text := t.Text(n)
	if s, ok := shorthands[text]; ok {
		return s
	}
	if text == "." {
		if n.Set.Has('\n') {
			return "any character"
		}
		return "any character but a line break"
	}
	if n.Items == nil {
		return "a character with the property " + text
	}
	var parts []string
	for _, it := range n.Items {
		s := string(t.Runes[it.From:it.To])
		if word, ok := shorthands[s]; ok {
			parts = append(parts, word)
		} else if it.Escape {
			parts = append(parts, s)
		} else if r := it.Set[0]; r.Lo == r.Hi {
			parts = append(parts, Rune(r.Lo))
		} else {
			parts = append(parts, Rune(r.Lo)+" to "+Rune(r.Hi))
		}
	}
	if n.Not {
		return "one character that is none of: " + strings.Join(parts, ", ")
	}
	return "one of: " + strings.Join(parts, ", ")
}

var special = map[rune]string{' ': "a space", '\n': "a line feed", '\r': "a carriage return", '\t': "a tab", 0: "a zero character"}

// Rune names a character so that it can be seen.
func Rune(r rune) string {
	if s, ok := special[r]; ok {
		return s
	}
	return quote(string(r))
}

func quote(s string) string {
	if q := fmt.Sprintf("%q", s); q != `"`+s+`"` && s != `"` && s != `\` {
		return q
	}
	return `"` + s + `"`
}
