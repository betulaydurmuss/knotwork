package port

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

func to(t *testing.T, pattern, flags, engine string) Result {
	t.Helper()
	tr, err := syntax.Parse(pattern, flags)
	if err != nil {
		t.Fatalf("%s: %v", pattern, err)
	}
	return To(tr, Find(engine))
}

func TestRewrite(t *testing.T) {
	for _, x := range [][4]string{
		{`(?<a>b)\k<a>`, "python", `(?P<a>b)(?P=a)`, ""}, {`(?P<a>b)(?P=a)`, "js", `(?<a>b)\k<a>`, ""}, {`(?i)a`, "js", "a", "i"}, {`a(?#x)b`, "java", "ab", ""}, {`a(?#x)+`, "js", "a+", ""}, {`(a)\1(?#x)2`, "js", `(a)\1(?:)2`, ""},
		{`\Aa\z`, "js", "^a$", ""}, {`\Aa$`, "python", `\Aa\Z`, ""}, {"^a$", "pcre", `^a\z`, ""}, {"^a$", "go", "^a$", ""}, {`(?m)^\Aa`, "js", `^(?<![\s\S])a`, "m"},
		{`\x{1F600}\cA`, "python", `\U0001f600\x01`, ""}, {`\u00e9\u{1F600}`, "go", `\xe9\x{1f600}`, ""}, {`\x{20ac}`, "dotnet", `\u20ac`, ""}, {`\u20ac`, "pcre", `\x{20ac}`, ""},
		{`\p{Greek}`, "js", `\p{Script=Greek}`, ""}, {`\P{Script=Greek}`, "go", `\P{Greek}`, ""}, {`\p{Greek}`, "java", `\p{IsGreek}`, ""},
		{`\-{a}`, "js", `-\{a\}`, ""}, {"[]|[^]", "go", `[^\s\S]|[\s\S]`, ""}, {"[a[]", "rust", `[a\[]`, ""},
	} {
		r := to(t, x[0], "", x[1])
		if !r.Works || r.Pattern != x[2] || r.Flags != x[3] || r.Changed != (x[0] != x[2]) {
			t.Errorf("%s for %s: %+v", x[0], x[1], r)
		}
	}
}

func TestRefused(t *testing.T) {
	for _, x := range [][3]string{
		{`(a)\1`, "go", "backreference"}, {`(?<a>b)\k<a>`, "rust", "backreference"}, {"(?=a)", "rust", "lookahead"}, {"a++", "js", "a++"}, {"(?>a)", "js", "(?>)"}, {"a++", "dotnet", "a++"}, {"(?<=a+)b", "python", "lookbehind"}, {"(?<=a+)b", "java", "lookbehind"}, {"(?<a_b>c)", "java", "(?<name>)"}, {`\p{L}`, "python", `\p{L}`}, {"(?x:a b)", "js", "(?i:)"}, {"(?x)a b", "go", "(?i)"}, {"a{2000}", "go", "more than"},
	} {
		if r := to(t, x[0], "", x[1]); r.Works || r.Pattern != "" || len(r.Refused) != 1 || !strings.HasPrefix(r.Refused[0].What, x[2]) {
			t.Errorf("%s for %s: %+v", x[0], x[1], r)
		}
	}
	if r := to(t, "a b", "x", "js"); r.Works {
		t.Error("JavaScript has no flag x")
	}
	if r := to(t, "(?<=a{1,3})b", "", "java"); !r.Works {
		t.Errorf("%+v", r)
	}
}

func TestDiffers(t *testing.T) {
	what := func(pattern, flags, engine string) string {
		var out []string
		for _, p := range to(t, pattern, flags, engine).Differs {
			out = append(out, p.What)
		}
		return strings.Join(out, " ")
	}
	for _, x := range [][4]string{{`\d+[\w-]\b`, "", "python", `\d \w \b`}, {`\d+\w\b.`, "", "js", ""}, {`.\s`, "", "go", `. \s`}, {"^a", "m", "pcre", "^"}, {"^a", "m", "java", "^"}, {`(?:(a)|b)*\1`, "", "java", `(?:(a)|b)* \1`}, {"(a)*", "", "java", ""}} {
		if got := what(x[0], x[1], x[2]); got != x[3] {
			t.Errorf("%s for %s: %s", x[0], x[2], got)
		}
	}
}

func TestTable(t *testing.T) {
	for _, f := range Table {
		if len(f.Reads) != len(Engines) || strings.Trim(f.Reads, "yn") != "" {
			t.Errorf("%+v", f)
		}
	}
	if len(All(&syntax.Tree{Names: []string{""}})) != len(Engines) || Find("perl") != -1 {
		t.Error("engines")
	}
}
