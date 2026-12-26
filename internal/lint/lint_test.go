package lint

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/prog"
)

func found(t *testing.T, pattern, flags string) (*prog.Prog, []Finding) {
	t.Helper()
	p, err := prog.Make(pattern, flags)
	if err != nil {
		t.Fatalf("%s: %v", pattern, err)
	}
	fs, _ := Check(p)
	return p, fs
}

func ids(fs []Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule)
	}
	return strings.Join(out, " ")
}

// The examples of the rules are part of their documentation, so they have
// to be true.
func TestExamples(t *testing.T) {
	last := ""
	for _, r := range Rules() {
		t.Run(r.ID, func(t *testing.T) {
			t.Parallel()
			if _, fs := found(t, r.Bad, ""); ids(fs) != r.ID {
				t.Errorf("%s: %+v", r.Bad, fs)
			}
			if _, fs := found(t, r.Good, ""); len(fs) != 0 {
				t.Errorf("%s: %+v", r.Good, fs)
			}
		})
		if r.ID <= last || r.Title == "" || r.Why == "" {
			t.Errorf("%+v", r)
		}
		last = r.ID
	}
}

func TestQuiet(t *testing.T) {
	for _, pattern := range []string{`^[\w.+-]+@[\w-]+\.[a-z]{2,}$`, "a.b", "[a-f0-9]{8}", "x|xy$", "(?:a|b)c", "^a$|^b$", `(\w)(?<=\1)`, "a++b", "(?:(a)|b\\1)+", "[|a]", "a.*c"} {
		for _, f := range func() []Finding { _, fs := found(t, pattern, ""); return fs }() {
			if f.Severity != Hint {
				t.Errorf("%s: %+v", pattern, f)
			}
		}
	}
}

func TestFix(t *testing.T) {
	for pattern, want := range map[string]string{"[A-z]b{0,}?[c]\\-": "[A-Za-z]b*?c-", "[\\w\\d_a]x": "[\\w]x", "ab": "ab", "x{1}y{1,}": "xy+", "www.example": `www\.example`} {
		p, fs := found(t, pattern, "")
		if got, _ := Fix(p.Tree, fs); got != want {
			t.Errorf("%s: %s, want %s", pattern, got, want)
		}
	}
}
