package library

import (
	"testing"

	"github.com/betulaydurmuss/knotwork/internal/lint"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/suite"
)

func TestLibrary(t *testing.T) {
	seen := map[string]bool{}
	for _, x := range All() {
		if seen[x.Name] || len(x.Match) == 0 || len(x.Reject) == 0 || x.Safe != "steady" {
			t.Errorf("%s: not complete", x.Name)
		}
		seen[x.Name] = true
		t.Run(x.Name, func(t *testing.T) {
			t.Parallel()
			if o := suite.Run(x); len(o.Failures) != 0 {
				t.Errorf("%+v", o.Failures)
			}
			p, err := prog.Make(x.Pattern, x.Flags)
			if err != nil {
				t.Fatal(err)
			}
			if fs, _ := lint.Check(p); len(fs) != 0 {
				t.Errorf("%+v", fs)
			}
		})
	}
}

func TestFind(t *testing.T) {
	if x, ok := Find("ipv4"); !ok || x.Pattern == "" {
		t.Error("no ipv4")
	}
	if _, ok := Find("nothing"); ok {
		t.Error("found nothing")
	}
}
