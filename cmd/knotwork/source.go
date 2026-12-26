package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/betulaydurmuss/knotwork/internal/library"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/report"
)

const maxInput = 4 << 20

// source holds the flags of commands that take a pattern.
type source struct {
	*flags
	opts, use, file, format *string
}

func newSource(name string, stderr io.Writer, args string) *source {
	fs := newFlags(name, stderr, args)
	return &source{
		flags: fs,
		opts:  fs.String("flags", "", "flags of the pattern: i, m, s, x"),
		use:   fs.String("use", "", "take this pattern of the library"),
	}
}

// texts adds the flag for commands that take a text.
func (s *source) texts() { s.file = s.String("file", "", "read the text from this file") }

func formatFlag(fs *flags) *string {
	format := report.Table
	fs.Func("format", "table, json or markdown (default table)", func(v string) error {
		format = v
		return report.CheckFormat(v)
	})
	return &format
}

func (s *source) formats() { s.format = formatFlag(s.flags) }

// shift takes the first argument.
func (s *source) shift(what string) (string, error) {
	if len(s.args) == 0 {
		return "", fmt.Errorf("%s is missing", what)
	}
	arg := s.args[0]
	s.args = s.args[1:]
	return arg, nil
}

// pattern compiles the pattern, which is the first argument unless one of
// the library is used.
func (s *source) pattern() (*prog.Prog, error) {
	if *s.use != "" {
		t, ok := library.Find(*s.use)
		if !ok {
			return nil, fmt.Errorf("the library has no pattern %q", *s.use)
		}
		return prog.Make(t.Pattern, t.Flags)
	}
	src, err := s.shift("the pattern")
	if err != nil {
		return nil, err
	}
	return prog.Make(src, *s.opts)
}

// text returns the text to look at: the argument, a file, or what comes in.
func (s *source) text() (string, error) {
	if *s.file != "" {
		f, err := os.Open(*s.file)
		if err != nil {
			return "", err
		}
		defer func() { _ = f.Close() }()
		return readAll(f)
	}
	if len(s.args) > 0 {
		return s.shift("the text")
	}
	return readAll(os.Stdin)
}

func readAll(r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxInput+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxInput {
		return "", errors.New("the text is too long")
	}
	return string(data), nil
}

// rest refuses arguments that nobody asked for.
func (s *flags) rest() error {
	if len(s.args) > 0 {
		return fmt.Errorf("there is an argument too much: %q", s.args[0])
	}
	return nil
}

// both reads the pattern and the text of a command.
func (s *source) both(args []string) (*prog.Prog, string, error) {
	if err := s.read(args); err != nil {
		return nil, "", err
	}
	p, err := s.pattern()
	if err != nil {
		return nil, "", err
	}
	text, err := s.text()
	if err != nil {
		return nil, "", err
	}
	return p, text, s.rest()
}

// alone reads the pattern of a command that takes nothing else.
func (s *source) alone(args []string) (*prog.Prog, error) {
	if err := s.read(args); err != nil {
		return nil, err
	}
	p, err := s.pattern()
	if err != nil {
		return nil, err
	}
	return p, s.rest()
}
