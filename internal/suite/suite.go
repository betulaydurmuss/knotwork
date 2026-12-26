// Package suite runs the tests of patterns that are kept in a file.
package suite

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/danger"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/vm"
)

// Test says what a pattern should do.
type Test struct {
	Name    string `json:"name"`
	Pattern string `json:"pattern"`
	Flags   string `json:"flags,omitempty"`
	// Match lists texts the pattern has to match from start to end, Reject
	// texts it must not match like that.
	Match  []string `json:"match,omitempty"`
	Reject []string `json:"reject,omitempty"`
	// Find maps texts to all matches that are to be found in them.
	Find map[string][]string `json:"find,omitempty"`
	// Groups maps texts to what the groups of the first match hold.
	Groups map[string]map[string]string `json:"groups,omitempty"`
	// Steps is the most a single text may take.
	Steps int `json:"steps,omitempty"`
	// Safe refuses patterns whose steps grow much faster than the text:
	// "steady", or "slow" to allow a power but no explosion.
	Safe string `json:"safe,omitempty"`
}

// File holds tests.
type File struct {
	Tests []Test `json:"tests"`
}

// Failure is something a pattern did not do.
type Failure struct {
	Text string `json:"text"`
	Msg  string `json:"msg"`
}

// Outcome is what came of a test.
type Outcome struct {
	Name     string    `json:"name"`
	Pattern  string    `json:"pattern"`
	Checks   int       `json:"checks"`
	Steps    int       `json:"steps"` // of the text that took the most
	Failures []Failure `json:"failures"`
}

const maxTests = 1000

// Read reads a file of tests.
func Read(data []byte) (*File, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	var f File
	if err := d.Decode(&f); err != nil {
		return nil, fmt.Errorf("the tests cannot be read: %w", err)
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("there is something behind the tests")
	}
	if len(f.Tests) == 0 || len(f.Tests) > maxTests {
		return nil, fmt.Errorf("there have to be 1 to %d tests", maxTests)
	}
	for i, t := range f.Tests {
		if t.Name == "" {
			return nil, fmt.Errorf("test %d has no name", i+1)
		}
		if !slices.Contains([]string{"", danger.Steady, danger.Slow}, t.Safe) {
			return nil, fmt.Errorf("%s: safe is steady or slow", t.Name)
		}
	}
	return &f, nil
}

type runner struct {
	Test
	*prog.Prog
	out Outcome
}

// Run runs a test.
func Run(t Test) Outcome {
	r := &runner{Test: t, out: Outcome{Name: t.Name, Pattern: t.Pattern, Failures: []Failure{}}}
	p, err := prog.Make(t.Pattern, t.Flags)
	if err != nil {
		r.out.Checks++
		r.fail("", err.Error())
		return r.out
	}
	r.Prog = p
	for _, s := range t.Match {
		if ok, done := r.whole(s); done && !ok {
			r.fail(s, "should match")
		}
	}
	for _, s := range t.Reject {
		if ok, done := r.whole(s); done && ok {
			r.fail(s, "should not match")
		}
	}
	for _, s := range sorted(t.Find) {
		r.find(s, t.Find[s])
	}
	for _, s := range sorted(t.Groups) {
		r.groups(s, t.Groups[s])
	}
	if t.Safe != "" {
		r.out.Checks++
		if v := danger.Check(p).Verdict; v != danger.Steady && v != t.Safe {
			r.fail("", "the steps should stay "+t.Safe+" but are "+v)
		}
	}
	return r.out
}

func sorted[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func (r *runner) fail(text, msg string) { r.out.Failures = append(r.out.Failures, Failure{text, msg}) }

// match runs the pattern on a text and watches the steps.
func (r *runner) match(p *prog.Prog, text string, here bool) (vm.Result, bool) {
	limit := vm.Limit
	if r.Steps > 0 {
		limit = r.Steps
	}
	r.out.Checks++
	res, err := vm.Match(p, []rune(text), 0, vm.Options{Limit: limit, Here: here})
	r.out.Steps = max(r.out.Steps, res.Steps)
	if err != nil {
		r.fail(text, fmt.Sprintf("takes more than %d steps", limit))
		return res, false
	}
	return res, true
}

// whole tells whether the pattern can match a text from start to end.
func (r *runner) whole(text string) (ok, done bool) {
	tail := ""
	if strings.Contains(r.Flags, "x") { // a comment at the end would swallow the rest
		tail = "\n"
	}
	p, err := prog.Make(`\A(?:`+r.Pattern+tail+`)\z`, r.Flags)
	if err != nil { // flags at the start of the pattern
		p = r.Prog
	}
	res, done := r.match(p, text, true)
	return res.Groups != nil && res.Groups[0] == 0 && res.Groups[1] == len([]rune(text)), done
}

func (r *runner) find(text string, want []string) {
	r.out.Checks++
	rs := []rune(text)
	found, steps, err := vm.All(r.Prog, rs, len(want)+1, r.Steps)
	r.out.Steps = max(r.out.Steps, steps)
	if err != nil {
		r.fail(text, "takes too many steps")
		return
	}
	got := []string{}
	for _, m := range found {
		got = append(got, string(rs[m.Groups[0]:m.Groups[1]]))
	}
	if !slices.Equal(got, want) {
		r.fail(text, fmt.Sprintf("finds %q, should find %q", got, want))
	}
}

func (r *runner) groups(text string, want map[string]string) {
	res, done := r.match(r.Prog, text, false)
	if !done {
		return
	}
	if res.Groups == nil {
		r.fail(text, "should match")
		return
	}
	rs := []rune(text)
	for _, name := range sorted(want) {
		at := slices.IndexFunc(r.Tree.Names, func(n string) bool { return n == name && n != "" })
		if at < 0 {
			for i := range r.Tree.Names {
				if fmt.Sprint(i) == name {
					at = i
				}
			}
		}
		if at < 0 {
			r.fail(text, "the pattern has no group "+name)
			continue
		}
		got := ""
		if from := res.Groups[2*at]; from >= 0 {
			got = string(rs[from:res.Groups[2*at+1]])
		}
		if got != want[name] {
			r.fail(text, fmt.Sprintf("group %s holds %q, should hold %q", name, got, want[name]))
		}
	}
}
