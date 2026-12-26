package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/betulaydurmuss/knotwork/internal/report"
	"github.com/betulaydurmuss/knotwork/internal/study"
	"github.com/betulaydurmuss/knotwork/internal/subst"
	"github.com/betulaydurmuss/knotwork/internal/trace"
)

func init() {
	register(command{"match", "find the matches in a text, with their groups", matchCmd})
	register(command{"trace", "show every step of a run", traceCmd})
	register(command{"replace", "put something in the place of the matches", replaceCmd})
}

func matchCmd(args []string, stdout, stderr io.Writer) error {
	s := newSource("match", stderr, "PATTERN [TEXT]")
	s.texts()
	s.formats()
	most := s.Int("most", 1000, "stop after so many matches")
	limit := s.Int("limit", study.MaxSteps, "stop after so many steps")
	p, text, err := s.both(args)
	if err != nil {
		return err
	}
	if *most < 1 || *limit < 1 {
		return errors.New("-most and -limit have to be at least 1")
	}
	m := study.Find(p, []rune(text), *most, *limit)
	if err := report.Matches(stdout, *s.format, m); err != nil {
		return err
	}
	if len(m.Found) == 0 || m.Stopped {
		return errFailed
	}
	return nil
}

func traceCmd(args []string, stdout, stderr io.Writer) error {
	s := newSource("trace", stderr, "PATTERN [TEXT]")
	s.texts()
	s.formats()
	most := s.Int("steps", 200, "show so many steps")
	from := s.Int("from", 0, "start at this position of the text")
	p, text, err := s.both(args)
	if err != nil {
		return err
	}
	rs := []rune(text)
	if *most < 1 || *from < 0 || *from > len(rs) {
		return errors.New("-steps has to be at least 1, and -from a position of the text")
	}
	t, err := trace.Record(p, rs, *from, *most, study.MaxSteps)
	if err != nil {
		return err
	}
	return report.Trace(stdout, *s.format, p.Tree, rs, t)
}

func replaceCmd(args []string, stdout, stderr io.Writer) error {
	s := newSource("replace", stderr, "PATTERN TEMPLATE [TEXT]")
	s.texts()
	if err := s.read(args); err != nil {
		return err
	}
	p, err := s.pattern()
	if err != nil {
		return err
	}
	with, err := s.shift("the template, such as '$2 $1',")
	if err != nil {
		return err
	}
	text, err := s.text()
	if err != nil {
		return err
	}
	if err := s.rest(); err != nil {
		return err
	}
	out, _, err := subst.Replace(p, text, with, len(text)+1)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, out)
	return err
}
