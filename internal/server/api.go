package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/betulaydurmuss/knotwork/internal/library"
	"github.com/betulaydurmuss/knotwork/internal/lint"
	"github.com/betulaydurmuss/knotwork/internal/port"
	"github.com/betulaydurmuss/knotwork/internal/prog"
	"github.com/betulaydurmuss/knotwork/internal/sample"
	"github.com/betulaydurmuss/knotwork/internal/study"
	"github.com/betulaydurmuss/knotwork/internal/subst"
	"github.com/betulaydurmuss/knotwork/internal/suite"
	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

const (
	maxBody    = 512 << 10
	maxEvents  = 6000 // that are sent for one run
	maxPattern = 2000
	maxTests   = 50
)

// ask is the body of a request.
type ask struct {
	Pattern string   `json:"pattern"`
	Flags   string   `json:"flags"`
	Text    string   `json:"text"`
	From    int      `json:"from"`
	With    string   `json:"with"`
	Other   string   `json:"other"`
	Texts   []string `json:"texts"`
}

func (s *Server) meta(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"version": s.opt.Version, "rules": lint.Rules(), "engines": port.Engines, "features": port.Table})
}

func (s *Server) library(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, library.All())
}

// body reads the body of a request.
func body(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := d.Decode(v); err != nil {
		code := http.StatusBadRequest
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			code = http.StatusRequestEntityTooLarge
		}
		writeError(w, code, "the request cannot be read")
		return false
	}
	return true
}

// enter waits for a place among the requests that run patterns.
func (s *Server) enter(r *http.Request) (leave func(), ok bool) {
	select {
	case s.busy <- struct{}{}:
		return func() { <-s.busy }, true
	case <-r.Context().Done():
		return nil, false
	}
}

func compile(pattern, flags string) (*prog.Prog, error) {
	if rs := []rune(pattern); len(rs) > maxPattern {
		return nil, &syntax.Error{At: maxPattern, Msg: "the pattern is too long for the panel"}
	}
	return prog.Make(pattern, flags)
}

// refuse answers with a mistake, and with its place if it is in a pattern.
func refuse(w http.ResponseWriter, err error) {
	if e := new(syntax.Error); errors.As(err, &e) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": e.Msg, "at": e.At})
		return
	}
	writeError(w, http.StatusUnprocessableEntity, err.Error())
}

// run reads a request, compiles its pattern and answers with what f makes.
func (s *Server) run(w http.ResponseWriter, r *http.Request, f func(ask, *prog.Prog) (any, error)) {
	var a ask
	if !body(w, r, &a) {
		return
	}
	leave, ok := s.enter(r)
	if !ok {
		return
	}
	defer leave()
	p, err := compile(a.Pattern, a.Flags)
	if err != nil {
		refuse(w, err)
		return
	}
	v, err := f(a, p)
	if err != nil {
		refuse(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) look(w http.ResponseWriter, r *http.Request) {
	s.run(w, r, func(a ask, p *prog.Prog) (any, error) {
		return study.Debug(p, a.Text, a.From, maxEvents)
	})
}

func (s *Server) check(w http.ResponseWriter, r *http.Request) {
	s.run(w, r, func(_ ask, p *prog.Prog) (any, error) { return study.Check(p), nil })
}

func (s *Server) port(w http.ResponseWriter, r *http.Request) {
	s.run(w, r, func(_ ask, p *prog.Prog) (any, error) { return port.All(p.Tree), nil })
}

func (s *Server) replace(w http.ResponseWriter, r *http.Request) {
	s.run(w, r, func(a ask, p *prog.Prog) (any, error) {
		if _, err := study.Text(a.Text); err != nil {
			return nil, err
		}
		out, n, err := subst.Replace(p, a.Text, a.With, study.MaxMatches)
		if err != nil {
			return nil, err
		}
		if len(out) > 4*maxBody {
			return nil, errors.New("the outcome is too long to show")
		}
		return map[string]any{"text": out, "count": n}, nil
	})
}

func (s *Server) compare(w http.ResponseWriter, r *http.Request) {
	s.run(w, r, func(a ask, p *prog.Prog) (any, error) {
		other, err := compile(a.Other, a.Flags)
		if err != nil {
			return nil, errors.New("the second pattern: " + err.Error())
		}
		return sample.Compare(p, other, append(a.Texts, a.Text), 300, 12), nil
	})
}

// test runs tests, written like the file of the command line.
func (s *Server) test(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if !body(w, r, &raw) {
		return
	}
	f, err := suite.Read(raw)
	if err != nil {
		refuse(w, err)
		return
	}
	if len(f.Tests) > maxTests {
		refuse(w, errors.New("the panel runs at most 50 tests; use knotwork test for more"))
		return
	}
	leave, ok := s.enter(r)
	if !ok {
		return
	}
	defer leave()
	out := make([]suite.Outcome, len(f.Tests))
	for i, t := range f.Tests {
		if r.Context().Err() != nil {
			return
		}
		out[i] = suite.Run(t)
	}
	writeJSON(w, http.StatusOK, out)
}
