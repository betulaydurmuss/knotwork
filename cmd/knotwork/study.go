package main

import (
	"errors"
	"io"
	"slices"

	"github.com/betulaydurmuss/knotwork/internal/explain"
	"github.com/betulaydurmuss/knotwork/internal/lint"
	"github.com/betulaydurmuss/knotwork/internal/report"
	"github.com/betulaydurmuss/knotwork/internal/study"
)

func init() {
	register(command{"explain", "say in words what a pattern takes", explainCmd})
	register(command{"check", "look for slow, useless and suspicious parts", checkCmd})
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
