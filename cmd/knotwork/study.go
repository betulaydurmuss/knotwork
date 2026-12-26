package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/explain"
	"github.com/betulaydurmuss/knotwork/internal/library"
	"github.com/betulaydurmuss/knotwork/internal/lint"
	"github.com/betulaydurmuss/knotwork/internal/port"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/report"
	"github.com/betulaydurmuss/knotwork/internal/sample"
	"github.com/betulaydurmuss/knotwork/internal/study"
	"github.com/betulaydurmuss/knotwork/internal/suite"
)

func init() {
	register(command{"explain", "say in words what a pattern takes", explainCmd})
	register(command{"check", "look for slow, useless and suspicious parts", checkCmd})
	register(command{"port", "write a pattern for other engines", portCmd})
	register(command{"compare", "look for texts that two patterns treat differently", compareCmd})
	register(command{"test", "run the tests in a file", testCmd})
	register(command{"library", "list patterns that were checked", libraryCmd})
	register(command{"rules", "list what check looks for", rulesCmd})
}

func explainCmd(args []string, stdout, stderr io.Writer) error {
	s := newSource("explain", stderr, "PATTERN")
	s.formats()
	examples := s.Int("examples", 5, "make up so many texts")
	p, err := s.alone(args)
	if err != nil {
		return err
	}
	if *examples < 0 || *examples > 100 {
		return errors.New("-examples has to be 0 to 100")
	}
	return report.Explain(stdout, *s.format, explain.Lines(p.Tree), study.Examples(p, *examples))
}

func checkCmd(args []string, stdout, stderr io.Writer) error {
	s := newSource("check", stderr, "PATTERN")
	s.formats()
	strict := s.Bool("strict", false, "let hints fail, too")
	p, err := s.alone(args)
	if err != nil {
		return err
	}
	c := study.Check(p)
	if err := report.Safety(stdout, *s.format, c); err != nil {
		return err
	}
	if slices.ContainsFunc(c.Findings, func(f lint.Finding) bool { return *strict || f.Severity != lint.Hint }) {
		return errFailed
	}
	return nil
}

func portCmd(args []string, stdout, stderr io.Writer) error {
	s := newSource("port", stderr, "PATTERN")
	s.formats()
	to := s.String("to", "", "only this engine: go, js, python, pcre, java, dotnet or rust")
	p, err := s.alone(args)
	if err != nil {
		return err
	}
	rs := port.All(p.Tree)
	if *to != "" {
		i := port.Find(*to)
		if i < 0 {
			return fmt.Errorf("there is no engine %q", *to)
		}
		rs = rs[i : i+1]
	}
	if err := report.Port(stdout, *s.format, rs); err != nil {
		return err
	}
	if *to != "" && !rs[0].Works {
		return errFailed
	}
	return nil
}

func compareCmd(args []string, stdout, stderr io.Writer) error {
	s := newSource("compare", stderr, "PATTERN OTHER [TEXT...]")
	s.formats()
	tries := s.Int("tries", 2000, "make up so many texts")
	if err := s.read(args); err != nil {
		return err
	}
	a, err := s.pattern()
	if err != nil {
		return err
	}
	src, err := s.shift("the second pattern")
	if err != nil {
		return err
	}
	b, err := prog.Make(src, *s.opts)
	if err != nil {
		return fmt.Errorf("the second pattern: %w", err)
	}
	if *tries < 0 || *tries > 1_000_000 {
		return errors.New("-tries has to be 0 to 1000000")
	}
	c := sample.Compare(a, b, s.args, *tries, 20)
	if err := report.Compare(stdout, *s.format, c); err != nil {
		return err
	}
	if len(c.Differences) > 0 {
		return errFailed
	}
	return nil
}

func testCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("test", stderr, "[FILE]")
	format := formatFlag(fs)
	if err := fs.read(args); err != nil {
		return err
	}
	name := "knotwork.json"
	if len(fs.args) > 0 {
		name, fs.args = fs.args[0], fs.args[1:]
	}
	if err := fs.rest(); err != nil {
		return err
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	f, err := suite.Read(data)
	if err != nil {
		return err
	}
	var out []suite.Outcome
	failed := false
	for _, t := range f.Tests {
		o := suite.Run(t)
		failed = failed || len(o.Failures) > 0
		out = append(out, o)
	}
	if err := report.Suite(stdout, *format, out); err != nil {
		return err
	}
	if failed {
		return errFailed
	}
	return nil
}

func libraryCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("library", stderr, "[NAME]")
	format := formatFlag(fs)
	if err := fs.read(args); err != nil {
		return err
	}
	list := library.All()
	if len(fs.args) > 0 {
		t, ok := library.Find(fs.args[0])
		if !ok {
			return fmt.Errorf("the library has no pattern %q", fs.args[0])
		}
		list, fs.args = []suite.Test{t}, fs.args[1:]
	}
	if err := fs.rest(); err != nil {
		return err
	}
	return report.Library(stdout, *format, list)
}

func rulesCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("rules", stderr, "[RULE]")
	format := formatFlag(fs)
	if err := fs.read(args); err != nil {
		return err
	}
	list := lint.Rules()
	if len(fs.args) > 0 {
		i := slices.IndexFunc(list, func(r lint.Rule) bool { return r.ID == fs.args[0] })
		if i < 0 {
			return fmt.Errorf("there is no rule %q", fs.args[0])
		}
		list, fs.args = list[i:i+1], fs.args[1:]
	}
	if err := fs.rest(); err != nil {
		return err
	}
	return report.Rules(stdout, *format, list)
}
