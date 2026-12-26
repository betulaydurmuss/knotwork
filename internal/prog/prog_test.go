package prog

import (
	"strings"
	"testing"
)

func list(t *testing.T, pattern, flags string) string {
	t.Helper()
	p, err := Make(pattern, flags)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(p.String()), "\n") {
		out = append(out, strings.Join(strings.Fields(l)[1:], " "))
	}
	return strings.Join(out, "; ")
}

func TestCompile(t *testing.T) {
	for _, x := range []struct{ pattern, flags, want string }{
		{"a[b]", "", "save 0; rune 'a'; set [b]; save 1; done"},
		{"a|b|", "", "save 0; choice to 4; rune 'a'; jump to 7; choice to 7; rune 'b'; jump to 7; save 1; done"},
		{"(a)*", "", "save 0; loop-init; loop-test to 8; loop-enter; save 2; rune 'a'; save 3; loop-back to 2; save 1; done"},
		{"a?+", "", "save 0; cut-enter; loop-init; loop-test to 7; loop-enter; rune 'a'; loop-back to 3; cut-leave; save 1; done"},
		{"^a", "mi", "save 0; assert ^; rune 'A'; save 1; done"},
	} {
		if got := list(t, x.pattern, x.flags); got != x.want {
			t.Errorf("%s\n got %s\nwant %s", x.pattern, got, x.want)
		}
	}
	if got := list(t, "(?<!a(b))", ""); got != "save 0; look-enter to 7; save 3; rune 'b' backwards; save 2; rune 'a' backwards; look-leave; save 1; done" {
		t.Error(got)
	}
}

func TestMakeRefuses(t *testing.T) {
	if _, err := Make("(", ""); err == nil {
		t.Error("compiled half a pattern")
	}
}
