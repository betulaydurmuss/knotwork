// Package port tells which other engines read a pattern, what it means
// there, and how to write it for them.
package port

import "github.com/betulaydurmuss/knotwork/internal/syntax"

// Engine is another implementation of regular expressions.
type Engine struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Linear engines never go back, so no pattern can make them slow.
	Linear bool `json:"linear"`
}

// Engines lists the engines, in the order of the columns of the tables.
var Engines = []Engine{
	{"go", "Go regexp", true},
	{"js", "JavaScript, flag u", false},
	{"python", "Python re", false},
	{"pcre", "PCRE2", false},
	{"java", "Java", false},
	{"dotnet", ".NET", false},
	{"rust", "Rust regex", true},
}

// Find returns the number of an engine, or -1.
func Find(id string) int {
	for i, e := range Engines {
		if e.ID == id {
			return i
		}
	}
	return -1
}

// More features, which show in the tree.
const (
	lookAhead  syntax.Feature = "lookahead"
	lookBehind syntax.Feature = "lookbehind"
	atomic     syntax.Feature = "(?>)"
	possessive syntax.Feature = "a++"
	backref    syntax.Feature = "backreference"
	spacing    syntax.Feature = "flag x"
	manyTurns  syntax.Feature = "more than 1000 turns"
)

// Feature is a row of the table: which engines read a piece of syntax.
type Feature struct {
	What syntax.Feature `json:"what"`
	// Reads has a character for each engine: y for yes, n for no.
	Reads string `json:"reads"`
	Note  string `json:"note,omitempty"`
}

// Table lists what the engines read. The order of the columns is go, js,
// python, pcre, java, dotnet, rust.
var Table = []Feature{
	{syntax.NameAngle, "yynyyyy", "Go since 1.22; Java allows no _ in names"},
	{syntax.NameP, "ynyynny", ""},
	{backref, "nyyyyyn", ""},
	{syntax.RefK, "nynyyyn", ""},
	{syntax.RefP, "nnyynnn", ""},
	{syntax.FlagsStart, "ynyyyyy", "JavaScript takes flags apart from the pattern"},
	{syntax.FlagsGroup, "yyyyyyy", "JavaScript since 2025"},
	{syntax.Comment, "nnyynyn", ""},
	{lookAhead, "nyyyyyn", ""},
	{lookBehind, "nyyyyyn", "Python wants a fixed length, PCRE2 and Java a limited one"},
	{atomic, "nnyyyyn", "Python since 3.11"},
	{possessive, "nnyyynn", "Python since 3.11"},
	{spacing, "nnyyyyy", ""},
	{syntax.AnchorA, "ynyyyyy", ""},
	{syntax.AnchorZ, "ynnyyyy", "Python writes \\Z, and \\z since 3.14"},
	{syntax.HexBraces, "ynnyyny", ""},
	{syntax.UniFour, "nyynyyy", ""},
	{syntax.UniBraces, "nynnnny", ""},
	{syntax.Property, "yynyyyy", "JavaScript with the flag u"},
	{syntax.ScriptPlain, "ynnynny", "Java writes \\p{IsGreek}"},
	{syntax.ScriptNamed, "nynyyny", ""},
	{syntax.ControlC, "nynyyyn", ""},
	{syntax.NeedlessEsc, "ynyyyyy", "JavaScript refuses it with the flag u"},
	{syntax.LooseBrace, "ynyynyn", "JavaScript refuses it with the flag u"},
	{syntax.EmptyClass, "nynnnnn", "elsewhere the ] is the first character of the class"},
	{syntax.ClassSyntax, "yyyynyn", "Java and Rust combine classes with it"},
	{manyTurns, "nyyyyyy", ""},
}

func reads(f syntax.Feature, engine int) (ok bool, note string) {
	for _, r := range Table {
		if r.What == f {
			return r.Reads[engine] == 'y', r.Note
		}
	}
	return true, ""
}
