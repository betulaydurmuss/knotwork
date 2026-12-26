package port

import (
	"cmp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/knotwork/internal/syntax"
)

// Problem is a place that another engine refuses or reads differently.
type Problem struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	What string `json:"what"`
	Note string `json:"note,omitempty"`
}

// Result tells how a pattern fares with an engine.
type Result struct {
	Engine Engine `json:"engine"`
	// Pattern and Flags are how to write the pattern for the engine; empty
	// if it cannot be written.
	Pattern string `json:"pattern"`
	Flags   string `json:"flags"`
	Works   bool   `json:"works"`
	// Changed is set if the pattern had to be written in another way.
	Changed bool `json:"changed"`
	// Refused lists what the engine cannot do, Differs what it does in
	// another way.
	Refused []Problem `json:"refused"`
	Differs []Problem `json:"differs"`
}

// All tries a pattern with all engines.
func All(t *syntax.Tree) []Result {
	out := make([]Result, len(Engines))
	for i := range Engines {
		out[i] = To(t, i)
	}
	return out
}

// uses lists the features of a pattern, those of the tree included.
func uses(t *syntax.Tree) []syntax.Use {
	out := slices.Clone(t.Uses)
	for _, n := range t.Nodes {
		add := func(f syntax.Feature) { out = append(out, syntax.Use{What: f, From: n.From, To: n.To}) }
		switch {
		case n.Op == syntax.Look && n.Behind:
			add(lookBehind)
		case n.Op == syntax.Look:
			add(lookAhead)
		case n.Op == syntax.Atomic:
			add(atomic)
		case n.Op == syntax.Backref:
			add(backref)
		case n.Mode == syntax.Possessive:
			add(possessive)
		}
		if n.Op == syntax.Repeat && max(n.Min, n.Max) > 1000 {
			add(manyTurns)
		}
	}
	if strings.Contains(t.Flags, "x") {
		out = append(out, syntax.Use{What: spacing, To: len(t.Runes)})
	}
	slices.SortStableFunc(out, func(a, b syntax.Use) int { return cmp.Compare(a.From, b.From) })
	return out
}

type edit struct {
	from, to int
	text     string
}

// To writes a pattern for an engine.
func To(t *syntax.Tree, engine int) Result {
	r := Result{Engine: Engines[engine], Flags: t.Flags, Refused: []Problem{}, Differs: differs(t, engine)}
	var edits []edit
	for _, u := range uses(t) {
		ok, note := reads(u.What, engine)
		if ok {
			if p := limits(t, u, r.Engine.ID); p != "" {
				r.Refused = append(r.Refused, Problem{u.From, u.To, string(u.What), p})
			}
			continue
		}
		es, done := rewrite(t, u, r.Engine.ID, &r)
		if !done {
			r.Refused = append(r.Refused, Problem{u.From, u.To, string(u.What), note})
		}
		edits = append(edits, es...)
	}
	edits = append(edits, ends(t, r.Engine.ID)...)
	if r.Works = len(r.Refused) == 0; !r.Works {
		r.Flags = ""
		return r
	}
	slices.SortStableFunc(edits, func(a, b edit) int { return cmp.Compare(b.from, a.from) })
	out := slices.Clone(t.Runes)
	for _, e := range edits {
		out = slices.Replace(out, e.from, e.to, []rune(e.text)...)
	}
	r.Pattern = string(out)
	r.Changed = r.Pattern != t.Pattern || r.Flags != t.Flags
	return r
}

// ends writes the end of the text as \z where $ also holds before a last
// line feed.
func ends(t *syntax.Tree, engine string) []edit {
	end := map[string]string{"python": `\Z`, "pcre": `\z`, "java": `\z`, "dotnet": `\z`}[engine]
	var out []edit
	for _, n := range t.Nodes {
		if n.Op == syntax.TextEnd && end != "" && t.Text(n) == "$" {
			out = append(out, edit{n.From, n.To, end})
		}
	}
	return out
}

// limits finds what an engine reads in general, but not here.
func limits(t *syntax.Tree, u syntax.Use, engine string) string {
	at := slices.IndexFunc(t.Nodes, func(n *syntax.Node) bool { return n.From == u.From && n.To == u.To && n.Op == syntax.Look })
	flagX := (u.What == syntax.FlagsStart || u.What == syntax.FlagsGroup) && strings.Contains(string(t.Runes[u.From:u.To]), "x")
	switch {
	case flagX && (engine == "go" || engine == "js"):
		return "there is no flag x"
	case u.What == syntax.NameAngle && engine == "java" && strings.Contains(string(t.Runes[u.From:u.To]), "_"):
		return "Java allows only letters and digits in names"
	case u.What == lookBehind && at >= 0:
		least, most := t.Nodes[at].Subs[0].Width()
		if engine == "python" && least != most {
			return "Python wants a fixed length in a lookbehind"
		}
		if (engine == "pcre" || engine == "java") && most == syntax.Endless {
			return "the lookbehind has no longest text"
		}
	}
	return ""
}

// rewrite says the same in a way the engine reads.
func rewrite(t *syntax.Tree, u syntax.Use, engine string, r *Result) ([]edit, bool) {
	text := string(t.Runes[u.From:u.To])
	name := func(open, end string) string {
		_, s, _ := strings.Cut(text, open)
		return strings.TrimSuffix(s, end)
	}
	all := func(s string) ([]edit, bool) { return []edit{{u.From, u.To, s}}, true }
	switch u.What {
	case syntax.NameAngle:
		return all("(?P<" + name("<", ">") + ">")
	case syntax.NameP:
		if engine == "java" && strings.Contains(text, "_") {
			return nil, false
		}
		return all("(?<" + name("<", ">") + ">")
	case syntax.RefK:
		if engine == "python" {
			return all("(?P=" + name("<", ">") + ")")
		}
		return nil, true // the backreference itself is refused
	case syntax.RefP:
		if ok, _ := reads(syntax.RefK, Find(engine)); ok {
			return all(`\k<` + name("=", ")") + ">")
		}
		return nil, true
	case syntax.FlagsStart:
		for _, f := range text[2 : len(text)-1] {
			if f == 'x' {
				return nil, false
			}
			if !strings.ContainsRune(r.Flags, f) {
				r.Flags += string(f)
			}
		}
		return all("")
	case syntax.Comment:
		if u.To < len(t.Runes) && strings.ContainsRune("0123456789,}", t.Runes[u.To]) {
			return all("(?:)") // or \1(?#)2 turns into \12
		}
		return all("")
	case syntax.AnchorA, syntax.AnchorZ:
		return anchor(t, u, engine)
	case syntax.HexBraces, syntax.UniFour, syntax.UniBraces, syntax.ControlC:
		return char(t, u, engine)
	case syntax.ScriptPlain, syntax.ScriptNamed:
		return script(text, engine, all)
	case syntax.NeedlessEsc:
		return all(text[1:])
	case syntax.LooseBrace:
		return all(`\` + text)
	case syntax.EmptyClass:
		if strings.HasPrefix(text, "[^") {
			return all(`[\s\S]`)
		}
		return all(`[^\s\S]`)
	case syntax.ClassSyntax:
		return all(`\` + text)
	}
	return nil, false
}

func anchor(t *syntax.Tree, u syntax.Use, engine string) ([]edit, bool) {
	if u.What == syntax.AnchorZ && engine == "python" {
		return []edit{{u.From, u.To, `\Z`}}, true
	}
	text := "^"
	if u.What == syntax.AnchorZ {
		text = "$"
	}
	if strings.Contains(t.Flags, "m") || slices.ContainsFunc(t.Uses, func(u syntax.Use) bool {
		return (u.What == syntax.FlagsStart || u.What == syntax.FlagsGroup) && strings.Contains(string(t.Runes[u.From:u.To]), "m")
	}) {
		text = map[string]string{"^": `(?<![\s\S])`, "$": `(?![\s\S])`}[text]
	}
	return []edit{{u.From, u.To, text}}, true
}

func script(text, engine string, all func(string) ([]edit, bool)) ([]edit, bool) {
	from := strings.IndexAny(text, "={") + 1
	if i := strings.IndexByte(text, '='); i > 0 {
		from = i + 1
	}
	name := text[from:]
	switch engine {
	case "java":
		return all(text[:2] + "{Is" + name)
	case "js":
		return all(text[:2] + "{Script=" + name)
	case "go":
		return all(text[:2] + "{" + name)
	}
	return nil, false
}

// char writes an escape in the way an engine has for it.
func char(t *syntax.Tree, u syntax.Use, engine string) ([]edit, bool) {
	sub, err := syntax.Parse(string(t.Runes[u.From:u.To]), "")
	if err != nil {
		return nil, false
	}
	r := sub.Root.Rune
	return []edit{{u.From, u.To, escape(r, engine)}}, true
}

func escape(r rune, engine string) string {
	hex := func(n int) string {
		s := ""
		for v := r; n > 0 || v > 0; n-- {
			s = string("0123456789abcdef"[v%16]) + s
			v /= 16
		}
		return s
	}
	switch {
	case r < 256:
		return `\x` + hex(2)
	case engine == "js":
		return `\u{` + hex(0) + "}"
	case engine == "python" && r > 0xffff:
		return `\U` + hex(8)
	case engine == "python" || engine == "dotnet" && r <= 0xffff:
		return `\u` + hex(4)
	case engine == "dotnet": // it counts halves of characters
		return "(?:" + string(r) + ")"
	}
	return `\x{` + hex(0) + "}"
}

// differs finds what an engine reads but means in another way.
func differs(t *syntax.Tree, engine int) []Problem {
	id := Engines[engine].ID
	out := []Problem{}
	seen := map[string]bool{}
	add := func(n *syntax.Node, what, note string) {
		if !seen[what] {
			seen[what] = true
			out = append(out, Problem{n.From, n.To, what, note})
		}
	}
	for _, n := range t.Nodes {
		text := t.Text(n)
		switch n.Op {
		case syntax.Class:
			class(n, text, id, add)
		case syntax.Word, syntax.NotWord:
			if id == "python" || id == "dotnet" || id == "rust" {
				add(n, text, "letters of all alphabets make up words, not only a to z")
			}
		case syntax.LineStart, syntax.LineEnd:
			if id == "java" {
				add(n, text, "a next-line character, U+0085, ends lines too, and a carriage return with a line feed counts as one")
			} else if id != "js" {
				add(n, text, "lines end at a line feed; here also at a carriage return and U+2028")
			}
		case syntax.Backref:
			if id != "js" && !Engines[engine].Linear {
				add(n, text, "it fails if its group took no part; here it fits and takes nothing")
			}
		case syntax.Repeat:
			if id != "js" && n.Max != 1 && forgets(n) {
				add(n, text, "groups keep what they took in an earlier turn; here each turn starts without")
			}
		}
	}
	return out
}

func class(n *syntax.Node, text, id string, add func(*syntax.Node, string, string)) {
	if text == "." && !n.Set.Has('\n') && id != "js" && id != "java" {
		add(n, ".", "it takes everything but a line feed; here also no carriage return and no U+2028")
	}
	lower := strings.ToLower(text)
	wide := id == "python" || id == "dotnet" || id == "rust"
	for _, s := range []struct{ esc, note string }{
		{`\d`, "digits of all alphabets count, not only 0 to 9"},
		{`\w`, "letters of all alphabets count, not only a to z"},
	} {
		if wide && strings.Contains(lower, s.esc) {
			add(n, s.esc, s.note)
		}
	}
	if strings.Contains(lower, `\s`) && (id == "go" || id == "pcre" || id == "java") {
		add(n, `\s`, "only the blanks of ASCII count, not a no-break space and its like")
	}
}

// forgets tells whether a loop holds a group that a turn may leave out.
func forgets(n *syntax.Node) bool {
	found := false
	n.Subs[0].Walk(func(s *syntax.Node) {
		if s.Op == syntax.Alternate || s.Op == syntax.Repeat && s.Min == 0 {
			s.Walk(func(c *syntax.Node) { found = found || c.Op == syntax.Capture })
		}
	})
	return found
}
