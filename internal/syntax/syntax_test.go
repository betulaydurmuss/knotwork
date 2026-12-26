package syntax

import (
	"fmt"
	"strings"
	"testing"
)

// write shows a tree in one line.
func write(n *Node) string {
	var subs []string
	for _, s := range n.Subs {
		subs = append(subs, write(s))
	}
	in := strings.Join(subs, " ")
	switch n.Op {
	case Char:
		if n.Fold {
			return string(n.Rune) + "/i"
		}
		return string(n.Rune)
	case Class:
		return fmt.Sprintf("set%d", n.Set.Size())
	case Repeat:
		return fmt.Sprintf("%s{%d,%d %s}", in, n.Min, n.Max, n.Mode)
	case Capture:
		return fmt.Sprintf("(%d%s %s)", n.Num, n.Name, in)
	case Backref:
		return fmt.Sprintf(`\%d`, n.Num)
	case Look:
		return fmt.Sprintf("look(behind=%v not=%v %s)", n.Behind, n.Not, in)
	case Concat:
		return "[" + in + "]"
	case Alternate:
		return "<" + strings.Join(subs, " | ") + ">"
	}
	return strings.TrimSpace(string(n.Op) + " " + in)
}

func reads(t *testing.T, flags string, cases map[string]string) {
	t.Helper()
	for src, want := range cases {
		tr, err := Parse(src, flags)
		if err != nil {
			t.Errorf("%s: %v", src, err)
		} else if got := write(tr.Root); got != want {
			t.Errorf("%s\n got %s\nwant %s", src, got, want)
		}
	}
}

func refuses(t *testing.T, cases map[string]string) {
	t.Helper()
	for src, want := range cases {
		if tr, err := Parse(src, ""); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v %v, want %q", src, tr, err, want)
		}
	}
}

func TestParse(t *testing.T) {
	reads(t, "", map[string]string{
		"":                            "empty",
		"ab|c|":                       "<[a b] | c | empty>",
		"a*b+?c?+":                    "[a{0,-1 greedy} b{1,-1 lazy} c{0,1 possessive}]",
		"a{2}b{3,}?":                  "[a{2,2 greedy} b{3,-1 lazy}]",
		"a{b,}{":                      "[a { b , } {]",
		"(a)(?:b)(?<n>c)(?P<m_1>d)":   "[(1 a) group b (2n c) (3m_1 d)]",
		"(?>a)(?=b)(?!c)(?<=d)(?<!e)": "[atomic a look(behind=false not=false b) look(behind=false not=true c) look(behind=true not=false d) look(behind=true not=true e)]",
		`\1(a)\k<n>(?<n>b)(?P=n)`:     `[\1 (1 a) \2 (2n b) \2]`,
		`^\bx\B$\A\z`:                 "[textstart word x notword textend textstart textend]",
		"é\U0001F600":                 "[é \U0001F600]",
	})
}

func TestEscapes(t *testing.T) {
	reads(t, "", map[string]string{
		`\n\t\0\x41\u00e9\u{1F600}\x{42}\cJ\.\-`: "[\n \t \x00 A é \U0001F600 B \n . -]",
		`\d\D\w\W`:                               "[set10 set1114102 set63 set1114049]",
		`[a-c\d_.-]`:                             "set16",
		`[^a]`:                                   "set1114111",
		`[\b\]\\^-]`:                             "set5",
		`[]a`:                                    "[set0 a]",
		`\p{Greek}`:                              "set518",
		`\p{Any}\P{Any}`:                         "[set1114112 set0]",
		`[\p{Nd}\P{Nd}]`:                         "set1114112",
	})
	for _, p := range []string{`\p{Lu}`, `\p{sc=Latin}`, `\p{gc=L}`, `\p{White_Space}`} {
		if _, err := Parse(p, ""); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestFlags(t *testing.T) {
	reads(t, "i", map[string]string{"a1[a-c]": "[a/i 1 set6]", "(?-i:a)b": "[group a b/i]"})
	reads(t, "ms", map[string]string{"^.$": "[linestart set1114112 lineend]"})
	reads(t, "x", map[string]string{"a b # c\n [ ] \\ d +": "[a b set1   d{1,-1 greedy}]"})
	reads(t, "", map[string]string{"(?i)a": "a/i", "(?i:a)b": "[group a/i b]", "a(?#b)c": "[a c]", "(?s-m:.)": "group set1114112"})
	for _, f := range []string{"g", "ii"} {
		if _, err := Parse("a", f); err == nil {
			t.Errorf("took the flags %s", f)
		}
	}
}

func TestMistakes(t *testing.T) {
	refuses(t, map[string]string{
		"a(b": "position 1: this ( is never closed", "a)": "position 1: this ) closes nothing", "*a": "nothing in front", "a|+": "position 2: there is nothing in front", "a**": "position 2: a repeat cannot", "a{2}{3}": "cannot be repeated",
		"{2}": "nothing in front", "a{3,2}": "smaller", "a{100001}": "too large", "^*": "takes no characters", "(?=a)+": "takes no characters", "[a": "position 0: this [ is never closed", "[b-a]": "wrong way round", `[\d-z]`: "both ends", `[a-\d]`: "both ends", "[a-": "never closed",
		`\`: "a backslash needs", `[\`: "a backslash needs", `\q`: "means nothing", `\8`: "no such group", `(a)\2`: "position 3: there is no such group", `\k<x>`: "no group called x", `\k`: "needs the name", "(?<1>a)": "a name made of", "(?<a>b)(?<a>c)": "two groups",
		"(?q)": "no group that starts", "a(?i)": "only stand at the start", "(?#a": "comment is never closed", `\p{Klingon}`: "no property", `\pL`: "in braces", `\p{L`: "never closed", `\p{Age=5}`: "are written", `\x4`: "2 hex", `\x{`: "in braces", `\u{110000}`: "no such character", `\uD800`: "no such character",
		`\01`: "octal", `\c1`: "needs a letter", "\xff": "UTF-8", strings.Repeat("(", 201): "too deep", strings.Repeat("a", 10001): "too long", "(?i": "never closed", "(?-:a)": "no group that",
	})
}

func TestPlaces(t *testing.T) {
	tr, err := Parse("é(b|c)+d", "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for i, n := range tr.Nodes {
		if n.ID != i {
			t.Error("the order of the nodes")
		}
		got = append(got, tr.Text(n))
	}
	if s := strings.Join(got, " "); s != "é(b|c)+d é (b|c)+ (b|c) b|c b c d" {
		t.Error(s)
	}
}

func TestUses(t *testing.T) {
	tr, err := Parse(`(?i)(?<a>\p{Greek})(?P<b>\u0041\!)`, "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, u := range tr.Uses {
		got = append(got, string(u.What)+"="+string(tr.Runes[u.From:u.To]))
	}
	if s := strings.Join(got, " "); s != `(?i)=(?i) (?<name>)=(?<a> \p{Greek}=\p{Greek} (?P<name>)=(?P<b> \uFFFF=\u0041 needless escape=\!` {
		t.Error(s)
	}
}

func TestWidth(t *testing.T) {
	for src, want := range map[string][2]int{"abc": {3, 3}, "a|bcd|": {0, 3}, "a{2,5}": {2, 5}, "a*b": {1, Endless}, "(a|bc)+": {1, Endless}, `(a)\1`: {1, Endless}, "(?=abc)": {0, 0}, "(?:)*": {0, 0}, "(a*){0}": {0, 0}, "(?>ab?)": {1, 2}} {
		tr, err := Parse(src, "")
		if err != nil {
			t.Fatal(err)
		}
		if lo, hi := tr.Root.Width(); lo != want[0] || hi != want[1] {
			t.Errorf("%s: %d %d", src, lo, hi)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add(`(?i)a(?<n>[^\d-]|\p{L}{2,3}?)*\k<n>(?=x)`, "")
	f.Fuzz(func(t *testing.T, s, flags string) {
		tr, err := Parse(s, flags)
		if (tr == nil) == (err == nil) {
			t.Error("neither a tree nor a mistake")
		}
		if err != nil {
			return
		}
		for _, n := range tr.Nodes {
			if n.From < 0 || n.To < n.From || n.To > len(tr.Runes) {
				t.Errorf("%s at %d to %d", n.Op, n.From, n.To)
			}
		}
	})
}
