package syntax

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/betulaydurmuss/knotwork/internal/runeset"
)

const (
	maxPattern = 10_000
	maxDepth   = 200
	maxRepeat  = 100_000
)

// Flags lists the flags of patterns: ignore case, ^ and $ at every line,
// a dot that takes line breaks, and free spacing.
const Flags = "imsx"

type parser struct {
	src   []rune
	pos   int
	depth int
	flags string // that hold here
	tree  *Tree
	refs  []*Node
}

type stop struct{ err *Error }

func (p *parser) fail(at int, msg string) { panic(stop{&Error{At: at, Msg: msg}}) }

// Parse reads a pattern.
func Parse(pattern, flags string) (t *Tree, err error) {
	if !utf8.ValidString(pattern) {
		return nil, &Error{Msg: "the pattern is no UTF-8 text"}
	}
	for i, f := range flags {
		if !strings.ContainsRune(Flags, f) || strings.ContainsRune(flags[:i], f) {
			return nil, &Error{Msg: "flags are i, m, s and x, each at most once"}
		}
	}
	p := &parser{src: []rune(pattern), flags: flags}
	if len(p.src) > maxPattern {
		return nil, &Error{At: maxPattern, Msg: "the pattern is too long"}
	}
	p.tree = &Tree{Pattern: pattern, Runes: p.src, Flags: flags, Names: []string{""}}
	defer func() {
		switch s := recover().(type) {
		case nil:
		case stop:
			t, err = nil, s.err
		default:
			panic(s)
		}
	}()
	p.leading()
	p.tree.Root = p.alternate()
	if p.pos < len(p.src) {
		p.fail(p.pos, "this ) closes nothing; write \\) for a parenthesis")
	}
	p.resolve()
	p.tree.Root.Walk(func(n *Node) {
		n.ID = len(p.tree.Nodes)
		p.tree.Nodes = append(p.tree.Nodes, n)
	})
	return p.tree, nil
}

func (p *parser) use(f Feature, from int) {
	p.tree.Uses = append(p.tree.Uses, Use{f, from, p.pos})
}

func (p *parser) has(flag string) bool { return strings.Contains(p.flags, flag) }

// leading reads (?i) at the start.
func (p *parser) leading() {
	if !p.next("(?") {
		return
	}
	i := 2
	for i < len(p.src) && strings.ContainsRune(Flags, p.src[i]) {
		i++
	}
	if i == 2 || i == len(p.src) || p.src[i] != ')' {
		return
	}
	for _, f := range p.src[2:i] {
		if !p.has(string(f)) {
			p.flags += string(f)
		}
	}
	p.pos = i + 1
	p.use(FlagsStart, 0)
}

// next tells whether the pattern goes on with s.
func (p *parser) next(s string) bool {
	for i, r := range []rune(s) {
		if p.pos+i >= len(p.src) || p.src[p.pos+i] != r {
			return false
		}
	}
	return true
}

func (p *parser) take(s string) bool {
	if !p.next(s) {
		return false
	}
	p.pos += len([]rune(s))
	return true
}

// skip leaves out comments, and blanks with the flag x.
func (p *parser) skip() {
	for p.pos < len(p.src) {
		switch from := p.pos; {
		case p.take("(?#"):
			for !p.take(")") {
				if p.pos++; p.pos >= len(p.src) {
					p.fail(from, "the comment is never closed")
				}
			}
			p.use(Comment, from)
		case p.has("x") && strings.ContainsRune(" \t\r\n\f\v", p.src[p.pos]):
			p.pos++
		case p.has("x") && p.src[p.pos] == '#':
			for p.pos < len(p.src) && p.src[p.pos] != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

func (p *parser) alternate() *Node {
	if p.depth++; p.depth > maxDepth {
		p.fail(p.pos, "the groups are nested too deep")
	}
	defer func() { p.depth-- }()
	from := p.pos
	subs := []*Node{p.concat()}
	for p.take("|") {
		subs = append(subs, p.concat())
	}
	if len(subs) == 1 {
		return subs[0]
	}
	return &Node{Op: Alternate, From: from, To: p.pos, Subs: subs}
}

func (p *parser) concat() *Node {
	from := p.pos
	var subs []*Node
	for {
		p.skip()
		if p.pos == len(p.src) || p.next("|") || p.next(")") {
			break
		}
		subs = append(subs, p.repeat(p.atom()))
	}
	switch len(subs) {
	case 0:
		return &Node{Op: Empty, From: from, To: p.pos}
	case 1:
		return subs[0]
	}
	return &Node{Op: Concat, From: subs[0].From, To: subs[len(subs)-1].To, Subs: subs}
}

// repeat reads what may follow an atom.
func (p *parser) repeat(n *Node) *Node {
	p.skip()
	from := p.pos
	low, high := 0, Endless
	switch {
	case p.take("*"):
	case p.take("+"):
		low = 1
	case p.take("?"):
		high = 1
	default:
		var ok bool
		if low, high, ok = p.braces(); !ok {
			return n
		}
	}
	if n.Op == Look || isAnchor(n.Op) {
		p.fail(from, "there is nothing here that could be repeated; it takes no characters")
	}
	out := &Node{Op: Repeat, From: n.From, Subs: []*Node{n}, Min: low, Max: high, Mode: Greedy}
	if p.take("?") {
		out.Mode = Lazy
	} else if p.take("+") {
		out.Mode = Possessive
	}
	out.To = p.pos
	p.skip()
	if at := p.pos; p.take("*") || p.take("+") || p.take("?") {
		p.fail(at, "a repeat cannot be repeated; put the first one into (?:...)")
	}
	if _, _, ok := p.braces(); ok {
		p.fail(out.To, "a repeat cannot be repeated; put the first one into (?:...)")
	}
	return out
}

func isAnchor(op Op) bool {
	return slices.Contains([]Op{LineStart, LineEnd, TextStart, TextEnd, Word, NotWord}, op)
}

// braces reads {2}, {2,} and {2,5}. Other braces are characters.
func (p *parser) braces() (low, high int, ok bool) {
	from := p.pos
	if !p.take("{") {
		return 0, 0, false
	}
	low, ok = p.number()
	high = low
	if ok && p.take(",") {
		if high, ok = p.number(); !ok {
			high, ok = Endless, true
		}
	}
	if !ok || !p.take("}") {
		p.pos = from
		return 0, 0, false
	}
	if high != Endless && high < low {
		p.fail(from, "the second number is smaller than the first")
	}
	return low, high, true
}

func (p *parser) number() (int, bool) {
	from, n := p.pos, 0
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		if n = n*10 + int(p.src[p.pos]-'0'); n > maxRepeat {
			p.fail(from, "this number is too large")
		}
		p.pos++
	}
	return n, p.pos > from
}

func (p *parser) atom() *Node {
	from, c := p.pos, p.src[p.pos]
	anchor := func(plain, multi Op) *Node {
		p.pos++
		if p.has("m") {
			plain = multi
		}
		return &Node{Op: plain, From: from, To: p.pos}
	}
	switch c {
	case '(':
		return p.group()
	case '[':
		return p.class()
	case '\\':
		return p.escape()
	case '^':
		return anchor(TextStart, LineStart)
	case '$':
		return anchor(TextEnd, LineEnd)
	case '*', '+', '?':
		p.fail(from, "there is nothing in front of this to repeat; write \\"+string(c)+" for the character")
	case '.':
		p.pos++
		set := breaks.Not()
		if p.has("s") {
			set = runeset.Set{{Lo: 0, Hi: runeset.Max}}
		}
		return &Node{Op: Class, From: from, To: p.pos, Set: set}
	case '{':
		if _, _, ok := p.braces(); ok {
			p.fail(from, "there is nothing in front of this to repeat; write \\{ for the character")
		}
	}
	p.pos++
	if c == '{' || c == '}' || c == ']' {
		p.use(LooseBrace, from)
	}
	return p.char(from, c)
}

func (p *parser) char(from int, c rune) *Node {
	return &Node{Op: Char, From: from, To: p.pos, Rune: c, Fold: p.has("i") && len(runeset.Runes(c).Fold()) > 0 && runeset.Runes(c).Fold().Size() > 1}
}

func (p *parser) group() *Node {
	from, flags := p.pos, p.flags
	n := &Node{Op: Group, From: from}
	switch {
	case p.take("(?:"):
	case p.take("(?="):
		n.Op = Look
	case p.take("(?!"):
		n.Op, n.Not = Look, true
	case p.take("(?<="):
		n.Op, n.Behind = Look, true
	case p.take("(?<!"):
		n.Op, n.Behind, n.Not = Look, true, true
	case p.take("(?>"):
		n.Op = Atomic
	case p.take("(?P="):
		n.Op, n.Name = Backref, p.name(')')
		n.To, n.Fold = p.pos, p.has("i")
		p.refs = append(p.refs, n)
		p.use(RefP, from)
		return n
	case p.next("(?<"), p.next("(?P<"):
		what := NameAngle
		if p.pos += 3; p.src[p.pos-1] == 'P' {
			what = NameP
			p.pos++
		}
		n.Op, n.Name = Capture, p.name('>')
		if slices.Contains(p.tree.Names, n.Name) {
			p.fail(from, "there are two groups called "+n.Name)
		}
		p.use(what, from)
	case p.next("(?"):
		p.pos += 2
		p.scoped(from)
	default:
		p.pos++
		n.Op = Capture
	}
	if n.Op == Capture {
		n.Num = len(p.tree.Names)
		p.tree.Names = append(p.tree.Names, n.Name)
	}
	n.Subs = []*Node{p.alternate()}
	if !p.take(")") {
		p.fail(from, "this ( is never closed; write \\( for a parenthesis")
	}
	n.To, p.flags = p.pos, flags
	return n
}

// scoped reads the flags of (?i-s:...), which hold inside the group.
func (p *parser) scoped(from int) {
	off, some := false, false
	for ; p.pos < len(p.src); p.pos++ {
		switch c := p.src[p.pos]; {
		case c == ':' && some:
			p.pos++
			p.use(FlagsGroup, from)
			return
		case c == ')' && some:
			p.fail(from, "flags without a colon can only stand at the start of the pattern")
		case c == '-' && !off:
			off = true
		case strings.ContainsRune(Flags, c):
			some = true
			if p.flags = strings.ReplaceAll(p.flags, string(c), ""); !off {
				p.flags += string(c)
			}
		default:
			p.fail(from, "there is no group that starts like this")
		}
	}
	p.fail(from, "this ( is never closed; write \\( for a parenthesis")
}

func letter(r rune, first bool) bool {
	return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || !first && r >= '0' && r <= '9'
}

func (p *parser) name(end rune) string {
	from := p.pos
	for p.pos < len(p.src) && letter(p.src[p.pos], p.pos == from) {
		p.pos++
	}
	if p.pos == from || p.pos == len(p.src) || p.src[p.pos] != end {
		p.fail(from, "a name made of letters, digits and _ is expected here, and then "+string(end))
	}
	p.pos++
	return string(p.src[from : p.pos-1])
}

// resolve finds the groups that backrefs mean, once all are known.
func (p *parser) resolve() {
	for _, n := range p.refs {
		if n.Name != "" {
			if n.Num = slices.Index(p.tree.Names, n.Name); n.Num < 0 {
				p.fail(n.From, "there is no group called "+n.Name)
			}
		} else if n.Num > p.tree.Groups() {
			p.fail(n.From, "there is no such group")
		}
	}
}
