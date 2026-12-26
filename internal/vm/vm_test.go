package vm

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/prog"
)

func compile(t testing.TB, pattern, flags string) *prog.Prog {
	t.Helper()
	p, err := prog.Make(pattern, flags)
	if err != nil {
		t.Fatalf("%s: %v", pattern, err)
	}
	return p
}

// groups shows a result as texts, with - for groups that took no part.
func groups(text string, res Result) string {
	if res.Groups == nil {
		return "none"
	}
	rs := []rune(text)
	var out []string
	for i := 0; i < len(res.Groups); i += 2 {
		if res.Groups[i] < 0 {
			out = append(out, "-")
		} else {
			out = append(out, string(rs[res.Groups[i]:res.Groups[i+1]]))
		}
	}
	return strings.Join(out, ",")
}

// finds takes lines of pattern, text and groups.
func finds(t *testing.T, flags string, cases [][3]string) {
	t.Helper()
	for _, x := range cases {
		res, err := Match(compile(t, x[0], flags), []rune(x[1]), 0, Options{})
		if got := groups(x[1], res); err != nil || got != x[2] {
			t.Errorf("%s in %q: %s %v, want %s", x[0], x[1], got, err, x[2])
		}
	}
}

func TestMatch(t *testing.T) {
	finds(t, "", [][3]string{
		{"b+", "abbbc", "bbb"}, {"b+?", "abbbc", "b"}, {"a|ab", "ab", "a"}, {"(a|ab)(c|bcd)", "abcd", "abcd,a,bcd"}, {"a{2,3}", "aaaa", "aaa"}, {"a{2,3}?", "aaaa", "aa"}, {"a{0}b", "ab", "b"}, {"x*", "abc", ""},
		{"[^a-c]+", "abcdé", "dé"}, {"q", "abc", "none"}, {"(?:ab)+c", "ababc", "ababc"}, {"", "a", ""}, {"a{3}", "aa", "none"},
	})
}

func TestConditions(t *testing.T) {
	finds(t, "", [][3]string{{"^a$", "a\n", "none"}, {`\bb`, "ab b", "b"}, {`\Bb`, "ab", "b"}, {`a\b`, "é a", "a"}, {`\Aab?\z`, "a", "a"}, {".", "\nx", "x"}})
	finds(t, "m", [][3]string{{"^b$", "a\nb\nc", "b"}, {"^", "x", ""}, {"$", "", ""}})
	finds(t, "s", [][3]string{{"a.b", "a\nb", "a\nb"}})
}

func TestLoops(t *testing.T) {
	finds(t, "", [][3]string{
		{"(a*)*", "b", ",-"}, {"(a*)+", "b", ","}, {"(z)((a+)?(b+)?(c))*", "zaacbbbcac", "zaacbbbcac,z,ac,a,-,c"}, {"(?:(a)|b)*", "ab", "ab,-"}, {"(|a)*", "aa", "aa,a"}, {"(a?){3}", "a", "a,"}, {"(?:a|(b))+?c", "abc", "abc,b"},
		{"((a)|(b)){2}", "ab", "ab,b,-,b"},
	})
}

func TestBackrefs(t *testing.T) {
	finds(t, "", [][3]string{{`(a|b)\1`, "abb", "bb,b"}, {`(?<q>['"]).*?\k<q>`, `x 'a"b' y`, `'a"b','`}, {`\1(a)`, "a", "a,a"}, {`(a)?b\1`, "b", "b,-"}, {`(ab)\1c`, "ababab", "none"}})
	finds(t, "i", [][3]string{{`(a)\1`, "aA", "aA,a"}, {"straße", "STRAßE", "STRAßE"}, {"[k]", "\u212a", "\u212a"}, {`\b.\b`, "\u017f", "\u017f"}})
}

func TestLooks(t *testing.T) {
	finds(t, "", [][3]string{
		{`a(?=b)`, "acab", "a"}, {`a(?!b)`, "abac", "a"}, {`(?<=\$)\d+`, "5 $42", "42"}, {`(?<!\$)\b\d+`, "$42 5", "5"}, {`(?=(a+))a*b\1`, "baaabac", "aba,a"}, {`(?=(a+))`, "baaabac", ",aaa"}, {`(.*?)a(?!(a+)b\2c)\2(.*)`, "baaabaac", "baaabaac,ba,-,abaac"},
		{`(?<=(\d+)(\d+))$`, "1053", ",1,053"}, {`(?<=\1(.))x`, "aax", "x,a"}, {`(?<=^ab?)c`, "abc", "c"}, {`(?!(a))b`, "b", "b,-"}, {`(?<=a|bc)d`, "bcd", "d"},
	})
}

func TestCuts(t *testing.T) {
	finds(t, "", [][3]string{{"(?>a+)ab", "aaab", "none"}, {"a++b", "aaab", "aaab"}, {"a*+a", "aaa", "none"}, {"(?>a|ab)c", "abc", "none"}, {"(?>(a+))b", "xaab", "aab,aa"}, {"(?:(?>a)|b)+c", "abc", "abc"}, {"a{1,2}+a", "aaa", "aaa"}, {"(?=a*+)a", "a", "a"}})
}

func TestAll(t *testing.T) {
	for _, x := range [][3]string{{"a*", "abaa", "0-1 1-1 2-4 4-4"}, {"b", "abcb", "1-2 3-4"}, {`\b`, "ab c", "0-0 2-2 3-3 4-4"}, {"x", "abc", ""}} {
		found, steps, err := All(compile(t, x[0], ""), []rune(x[1]), 100, 0)
		var got []string
		for _, r := range found {
			got = append(got, fmt.Sprintf("%d-%d", r.Groups[0], r.Groups[1]))
		}
		if s := strings.Join(got, " "); s != x[2] || err != nil || steps == 0 {
			t.Errorf("%s in %s: %s %v", x[0], x[1], s, err)
		}
	}
	if found, _, _ := All(compile(t, "", ""), []rune("abc"), 2, 0); len(found) != 2 {
		t.Error("the number of matches")
	}
}

func TestLimit(t *testing.T) {
	text := []rune(strings.Repeat("a", 40) + "!")
	res, err := Match(compile(t, "^(a+)+$", ""), text, 0, Options{Limit: 5000})
	if !errors.Is(err, ErrLimit) || res.Steps < 5000 || res.Steps > 5001 || res.Groups != nil {
		t.Errorf("%+v %v", res, err)
	}
	if _, steps, err := All(compile(t, "(a+)+$", ""), text, 9, 5000); !errors.Is(err, ErrLimit) || steps < 5000 || steps > 5001 {
		t.Error(steps, err)
	}
}

func TestRecord(t *testing.T) {
	var got []string
	res, err := Match(compile(t, "a*(ab)", ""), []rune("aab"), 0, Options{Record: func(e Event) {
		got = append(got, fmt.Sprintf("%s%d-%d", e.Kind, e.Pos, e.To))
	}})
	want := "start0-0 choose0-0 take0-1 choose1-1 take1-2 choose2-2 fail2-2 back2-2 fail2-2 back1-1 take1-2 take2-3 found3-3"
	if s := strings.Join(got, " "); err != nil || s != want || res.Steps != len(got) {
		t.Errorf("%d %s", res.Steps, s)
	}
}

// The package regexp of Go serves as a second opinion where both mean the
// same.
func TestAgainstGo(t *testing.T) {
	texts := []string{"", "a", "ab", "aab", "abab", "b\na", "abcabc", "aaabbb", "caab", "a-b_c 12", "éa"}
	for _, pattern := range []string{"a", "a*b", "(a|b)*c", "(a+)(b+)", "(?:a|ab)(?:c|bcd)?", "a??b", "[^a]+", `\w+\s\d`, `\bb`, "(a)|(b)", "^a|b$", "(?m)^a$", "a{2}b{1,2}", "(ab){2}", "(?i)B+", "(a|ab)(b?)", ".*b", "(.)(.)", `\pL+`} {
		ours := strings.Replace(pattern, `\pL`, `\p{L}`, 1)
		std, p := regexp.MustCompile(pattern), compile(t, ours, "")
		for _, text := range texts {
			res, _ := Match(p, []rune(text), 0, Options{})
			var want []int
			for _, i := range std.FindStringSubmatchIndex(text) {
				if i > 0 {
					i = len([]rune(text[:i]))
				}
				want = append(want, i)
			}
			if !slices.Equal(res.Groups, want) {
				t.Errorf("%s in %q: %v, want %v", pattern, text, res.Groups, want)
			}
		}
	}
}

func FuzzMatch(f *testing.F) {
	f.Add(`(a|b*?)+(?<=\1c)(?!d)\b`, "abcabc")
	f.Add(`(?>a*)(?=(b))|^c{2,}+`, "aabcc")
	f.Fuzz(func(t *testing.T, pattern, text string) {
		p, err := prog.Make(pattern, "")
		if err != nil || len(text) > 200 {
			return
		}
		rs, seen := []rune(text), 0
		res, err := Match(p, rs, 0, Options{Limit: 20000, Record: func(e Event) {
			if seen++; e.Pos < 0 || e.Pos > len(rs) || e.To < 0 || e.To > len(rs) || e.Depth < 0 {
				t.Fatalf("%+v", e)
			}
		}})
		if seen != res.Steps {
			t.Errorf("%d steps, %d seen", res.Steps, seen)
		}
		if err == nil && res.Groups != nil && res.Groups[0] > res.Groups[1] {
			t.Error(res.Groups)
		}
	})
}
