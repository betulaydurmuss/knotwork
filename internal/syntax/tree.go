// Package syntax reads patterns into trees that know where in the pattern
// each part stands.
package syntax

import (
	"fmt"

	"github.com/betulaydurmuss/knotwork/internal/runeset"
)

// Op is what a node does.
type Op string

// The operations.
const (
	Empty     Op = "empty"
	Char      Op = "char"
	Class     Op = "class"     // one character out of a set
	LineStart Op = "linestart" // ^ with the flag m
	LineEnd   Op = "lineend"
	TextStart Op = "textstart"
	TextEnd   Op = "textend"
	Word      Op = "word" // \b
	NotWord   Op = "notword"
	Capture   Op = "capture"
	Group     Op = "group" // without a number
	Atomic    Op = "atomic"
	Look      Op = "look"
	Repeat    Op = "repeat"
	Backref   Op = "backref"
	Concat    Op = "concat"
	Alternate Op = "alternate"
)

// Mode is how a repeat chooses.
type Mode string

// The modes.
const (
	Greedy     Mode = "greedy"
	Lazy       Mode = "lazy"
	Possessive Mode = "possessive"
)

// Endless is the Max of a repeat without a limit.
const Endless = -1

// Node is a part of a pattern.
type Node struct {
	ID   int     `json:"id"` // in the order of the pattern
	Op   Op      `json:"op"`
	From int     `json:"from"` // in characters, not bytes
	To   int     `json:"to"`
	Subs []*Node `json:"subs,omitempty"`

	Rune  rune        `json:"rune,omitempty"`
	Set   runeset.Set `json:"-"`
	Items []Item      `json:"-"` // of a class in brackets
	Not   bool        `json:"not,omitempty"`
	Fold  bool        `json:"fold,omitempty"`

	Min  int  `json:"min,omitempty"`
	Max  int  `json:"max,omitempty"`
	Mode Mode `json:"mode,omitempty"`

	Num    int    `json:"num,omitempty"` // of captures and backrefs
	Name   string `json:"name,omitempty"`
	Behind bool   `json:"behind,omitempty"`
}

// Item is an entry of a class.
type Item struct {
	From, To int
	Set      runeset.Set
	Escape   bool // a class of its own, such as \d
}

// Tree is a pattern that was read.
type Tree struct {
	Pattern string
	Runes   []rune
	Flags   string
	Root    *Node
	Nodes   []*Node  // by their ID
	Names   []string // of the groups; Names[0] is empty
	// Uses lists what was written in a way that not every engine reads.
	Uses []Use
}

// Use is a piece of syntax.
type Use struct {
	What     Feature
	From, To int
}

// Feature is a way to write something.
type Feature string

// Features that a tree does not show.
const (
	NameAngle   Feature = "(?<name>)"
	NameP       Feature = "(?P<name>)"
	RefK        Feature = `\k<name>`
	RefP        Feature = "(?P=name)"
	FlagsStart  Feature = "(?i)"
	FlagsGroup  Feature = "(?i:)"
	Comment     Feature = "(?#)"
	AnchorA     Feature = `\A`
	AnchorZ     Feature = `\z`
	HexBraces   Feature = `\x{}`
	UniFour     Feature = `\uFFFF`
	UniBraces   Feature = `\u{}`
	Property    Feature = `\p{L}`
	ScriptPlain Feature = `\p{Greek}`
	ScriptNamed Feature = `\p{Script=Greek}`
	ControlC    Feature = `\cA`
	NeedlessEsc Feature = "needless escape"
	LooseBrace  Feature = "a bare brace"
	EmptyClass  Feature = "[]"
	ClassSyntax Feature = "[ or && in a class"
)

// Text returns the part of the pattern a node was read from.
func (t *Tree) Text(n *Node) string { return string(t.Runes[n.From:n.To]) }

// Groups counts the captures.
func (t *Tree) Groups() int { return len(t.Names) - 1 }

// Error is a mistake at a place in a pattern.
type Error struct {
	At  int    `json:"at"`
	Msg string `json:"msg"`
}

func (e *Error) Error() string { return fmt.Sprintf("position %d: %s", e.At, e.Msg) }

// Walk calls f for a node and all below it, in the order of the pattern.
func (n *Node) Walk(f func(*Node)) {
	f(n)
	for _, s := range n.Subs {
		s.Walk(f)
	}
}

// Width returns the least and the most characters a node takes; most is
// Endless without a limit.
func (n *Node) Width() (least, most int) {
	switch n.Op {
	case Char, Class:
		return 1, 1
	case Backref:
		return 0, Endless
	case Capture, Group, Atomic:
		return n.Subs[0].Width()
	case Repeat:
		lo, hi := n.Subs[0].Width()
		if n.Max == Endless && hi != 0 || hi == Endless && n.Max != 0 {
			return lo * n.Min, Endless
		}
		return lo * n.Min, hi * max(n.Max, 0)
	case Concat:
		for _, s := range n.Subs {
			lo, hi := s.Width()
			if least += lo; hi == Endless || most == Endless {
				most = Endless
			} else {
				most += hi
			}
		}
		return least, most
	case Alternate:
		for i, s := range n.Subs {
			lo, hi := s.Width()
			if i == 0 || lo < least {
				least = lo
			}
			if hi == Endless || most == Endless {
				most = Endless
			} else {
				most = max(most, hi)
			}
		}
	}
	return least, most
}
