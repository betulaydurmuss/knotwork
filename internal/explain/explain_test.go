package explain

import (
	"fmt"
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

func words(t *testing.T, pattern, flags string) string {
	t.Helper()
	tr, err := syntax.Parse(pattern, flags)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range Lines(tr) {
		out = append(out, fmt.Sprintf("%s%s: %s", strings.Repeat(">", l.Depth), l.Text, l.What))
	}
	return strings.Join(out, "\n")
}

func TestLines(t *testing.T) {
	want := `^: the start of the text
abc: the text "abc"
(?<y>\d{4}|x): group 1, called y
>\d{4}|x: the first of these 2 that works out
>>\d{4}: a digit, exactly 4 times
>>x: the character "x"
(?:a )*?: the following any number of times, as few as possible
>(?:a ): a group without a number
>>a : the text "a "
\k<y>: the same text that the group y took
$: the end of the text`
	if got := words(t, `^abc(?<y>\d{4}|x)(?:a )*?\k<y>$`, ""); got != want {
		t.Error(got)
	}
}

func TestWhat(t *testing.T) {
	for pattern, want := range map[string]string{
		"":        "nothing at all, which always fits",
		".":       "any character but a line break",
		"[^a-z ]": `one character that is none of: "a" to "z", a space`,
		`[\d"]+`:  `one of: a digit, """, once or more, as many as possible`,
		"a?+":     `the character "a", once or not at all, as many as possible, and never fewer again`,
		"a{2,}":   `the character "a", 2 times or more, as many as possible`,
		"a{2,3}":  `the character "a", 2 to 3 times, as many as possible`,
		"(?<!a)":  "only if before this place stands none of the following; takes nothing\n>a: the character \"a\"",
		"(?>a)":   "a group that never gives back what it took\n>a: the character \"a\"",
		`\p{Lu}`:  `a character with the property \p{Lu}`,
		`\b`:      "the edge of a word",
		`\B`:      "any place but the edge of a word",
		`\n`:      "a line feed",
		`\\`:      `the character "\"`,
		`\x01`:    `the character "\x01"`,
		"[]":      "no character, so this never fits",
	} {
		if got := words(t, pattern, ""); got != pattern+": "+want {
			t.Errorf("%s\nwant %s", got, want)
		}
	}
	if got := words(t, "(a)|^|$|b.", "ims"); !strings.Contains(got, "in upper or lower case") || !strings.Contains(got, "start of a line") || !strings.Contains(got, "end of a line") || !strings.Contains(got, "any character\n") && !strings.HasSuffix(got, "any character") {
		t.Error(got)
	}
}
