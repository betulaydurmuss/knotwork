package suite

import (
	"fmt"
	"strings"
	"testing"
)

func run(t *testing.T, test string) Outcome {
	t.Helper()
	f, err := Read([]byte(`{"tests":[` + test + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	return Run(f.Tests[0])
}

func failures(o Outcome) string {
	var out []string
	for _, f := range o.Failures {
		out = append(out, fmt.Sprintf("%s: %s", f.Text, f.Msg))
	}
	return strings.Join(out, "; ")
}

func TestRead(t *testing.T) {
	for data, want := range map[string]string{
		"{": "cannot be read", `{"tests":[]}`: "1 to 1000", `{"tests":[{"pattern":"a"}]}`: "no name", `{"tests":[{"name":"a","pattrn":"a"}]}`: "pattrn", `{"tests":[{"name":"a"}]} x`: "behind", `{"tests":[{"name":"a","safe":"yes"}]}`: "steady or slow",
	} {
		if _, err := Read([]byte(data)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", data, err)
		}
	}
}

func TestMatchAndReject(t *testing.T) {
	o := run(t, `{"name":"n","pattern":"a|ab","match":["a","ab","b"],"reject":["abc","ab"]}`)
	if got := failures(o); got != "b: should match; ab: should not match" || o.Checks != 5 || o.Steps == 0 {
		t.Errorf("%s %+v", got, o)
	}
	for _, test := range []string{`{"name":"n","pattern":"(?i)a","match":["A"],"reject":["b"]}`, `{"name":"n","pattern":"a # x","flags":"x","match":["a"],"reject":["ab"]}`, `{"name":"n","pattern":"(a)\\1","match":["aa"]}`} {
		if o := run(t, test); len(o.Failures) != 0 {
			t.Errorf("%s: %s", test, failures(o))
		}
	}
}

func TestFindAndGroups(t *testing.T) {
	o := run(t, `{"name":"n","pattern":"(?<k>\\w)=(\\d)?","find":{"a=1 b=":["a=1","b="],"a=1":["a"],"-":[]},"groups":{"a=1":{"k":"a","2":"1","0":"a=1"},"b=":{"k":"c","2":"","q":"x"},"-":{"k":"a"}}}`)
	want := `a=1: finds ["a=1"], should find ["a"]; -: should match; b=: group k holds "b", should hold "c"; b=: the pattern has no group q`
	if got := failures(o); got != want {
		t.Error(got)
	}
}

func TestLimits(t *testing.T) {
	o := run(t, `{"name":"n","pattern":"(a+)+b","match":["aaaaaaaaaaaaaaaaaaaaaaaac"],"steps":500,"safe":"slow"}`)
	if got := failures(o); !strings.Contains(got, "more than 500 steps") || !strings.Contains(got, "should stay slow but are explodes") {
		t.Error(got)
	}
	if o := run(t, `{"name":"n","pattern":"(a"}`); !strings.Contains(failures(o), "never closed") {
		t.Errorf("%+v", o)
	}
}
