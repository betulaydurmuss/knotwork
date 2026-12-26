// Package subst fills in templates such as "$2, ${first}" from a match.
package subst

import (
	"fmt"
	"slices"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/vm"
)

// piece is a text, or a group if the text is empty.
type piece struct {
	text  string
	group int
}

// Template is a replacement that was read.
type Template []piece

// Parse reads a template. $1 and ${1} stand for a group, ${name} for a
// named one, $& for the match and $$ for a dollar sign.
func Parse(s string, names []string) (Template, error) {
	var out Template
	text := func(t string) { out = append(out, piece{text: t}) }
	for s != "" {
		i := strings.IndexByte(s, '$')
		if i < 0 {
			text(s)
			break
		}
		if i > 0 {
			text(s[:i])
		}
		s = s[i+1:]
		switch {
		case strings.HasPrefix(s, "$"):
			text("$")
			s = s[1:]
			continue
		case strings.HasPrefix(s, "&"):
			out = append(out, piece{})
			s = s[1:]
			continue
		}
		ref, rest, err := reference(s, len(names)-1)
		if err != nil {
			return nil, err
		}
		s = rest
		at := number(ref)
		if at < 0 {
			at = slices.Index(names, ref)
		}
		if at < 0 || at >= len(names) {
			return nil, fmt.Errorf("the pattern has no group %s", ref)
		}
		out = append(out, piece{group: at})
	}
	return out, nil
}

// reference cuts the name of a group off. Without braces it is a number,
// with as many digits as there can be groups.
func reference(s string, groups int) (ref, rest string, err error) {
	if strings.HasPrefix(s, "{") {
		ref, rest, ok := strings.Cut(s[1:], "}")
		if !ok || ref == "" {
			return "", "", fmt.Errorf("a ${ needs the name of a group and a }")
		}
		return ref, rest, nil
	}
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' && (n == 0 || number(s[:n+1]) <= groups) {
		n++
	}
	if n == 0 {
		return "", "", fmt.Errorf("write $$ for a dollar sign")
	}
	return s[:n], s[n:], nil
}

func number(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' || n > 100_000 {
			return -1
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// Fill writes a template for a match.
func (t Template) Fill(b *strings.Builder, text []rune, groups []int) {
	for _, p := range t {
		if p.text != "" {
			b.WriteString(p.text)
		} else if from := groups[2*p.group]; from >= 0 {
			b.WriteString(string(text[from:groups[2*p.group+1]]))
		}
	}
}

// Replace puts a template in the place of every match.
func Replace(p *prog.Prog, text, with string, most int) (out string, count int, err error) {
	t, err := Parse(with, p.Tree.Names)
	if err != nil {
		return "", 0, err
	}
	rs := []rune(text)
	found, _, err := vm.All(p, rs, most, 0)
	if err != nil {
		return "", 0, err
	}
	var b strings.Builder
	at := 0
	for _, m := range found {
		b.WriteString(string(rs[at:m.Groups[0]]))
		t.Fill(&b, rs, m.Groups)
		at = m.Groups[1]
	}
	b.WriteString(string(rs[at:]))
	return b.String(), len(found), nil
}
