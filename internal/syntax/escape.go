package syntax

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/betulaydurmuss/knotwork/internal/runeset"
)

var (
	breaks = runeset.Runes('\n', '\r', '\u2028', '\u2029')
	digits = runeset.Set{{Lo: '0', Hi: '9'}}
	// Words are the characters \b looks at.
	Words  = runeset.Of(runeset.Range{Lo: '0', Hi: '9'}, runeset.Range{Lo: 'A', Hi: 'Z'}, runeset.Range{Lo: '_', Hi: '_'}, runeset.Range{Lo: 'a', Hi: 'z'})
	spaces = runeset.Union(runeset.Table(unicode.Zs), runeset.Set{{Lo: '\t', Hi: '\r'}}, runeset.Runes('\u2028', '\u2029', '\ufeff'))
)

// AnyWords are the characters \b looks at when the case does not matter;
// two more count as s and k.
var AnyWords = Words.Fold()

// Breaks tells whether a line ends at a character.
func Breaks(r rune) bool { return breaks.Has(r) }

const punctuation = "^$\\.*+?()[]{}|/"

// escape reads a backslash outside of brackets.
func (p *parser) escape() *Node {
	from := p.pos
	if p.pos++; p.pos == len(p.src) {
		p.fail(from, "a backslash needs something after it; write two for the character")
	}
	c := p.src[p.pos]
	simple := func(op Op) *Node {
		p.pos++
		return &Node{Op: op, From: from, To: p.pos, Fold: p.has("i") && (op == Word || op == NotWord)}
	}
	switch {
	case c == 'b':
		return simple(Word)
	case c == 'B':
		return simple(NotWord)
	case c == 'A':
		n := simple(TextStart)
		p.use(AnchorA, from)
		return n
	case c == 'z':
		n := simple(TextEnd)
		p.use(AnchorZ, from)
		return n
	case c == 'k':
		p.pos++
		if !p.take("<") {
			p.fail(from, "\\k needs the name of a group: \\k<name>")
		}
		n := &Node{Op: Backref, From: from, Name: p.name('>'), Fold: p.has("i")}
		n.To = p.pos
		p.use(RefK, from)
		p.refs = append(p.refs, n)
		return n
	case c >= '1' && c <= '9':
		num, _ := p.number()
		n := &Node{Op: Backref, From: from, To: p.pos, Num: num, Fold: p.has("i")}
		p.refs = append(p.refs, n)
		return n
	}
	if set, ok := p.shorthand(from); ok {
		return &Node{Op: Class, From: from, To: p.pos, Set: p.folded(set)}
	}
	r := p.single(from, false)
	return p.char(from, r)
}

func (p *parser) folded(s runeset.Set) runeset.Set {
	if p.has("i") {
		return s.Fold()
	}
	return s
}

// shorthand reads \d, \w, \s, \p{...} and their opposites; the backslash
// is read already.
func (p *parser) shorthand(from int) (runeset.Set, bool) {
	c := p.src[p.pos]
	var set runeset.Set
	switch unicode.ToLower(c) {
	case 'd':
		set = digits
	case 'w':
		set = Words
	case 's':
		set = spaces
	case 'p':
		p.pos++
		set = p.property(from)
		p.pos--
	default:
		return nil, false
	}
	p.pos++
	if unicode.IsUpper(c) {
		set = set.Not()
	}
	return set, true
}

// property reads the braces after \p.
func (p *parser) property(from int) runeset.Set {
	if !p.take("{") {
		p.fail(from, "\\p needs a property in braces, such as \\p{L}")
	}
	start := p.pos
	for p.pos < len(p.src) && p.src[p.pos] != '}' {
		p.pos++
	}
	if p.pos == len(p.src) {
		p.fail(from, "the brace after \\p is never closed")
	}
	name := string(p.src[start:p.pos])
	p.pos++
	key, val, named := strings.Cut(name, "=")
	tables := []map[string]*unicode.RangeTable{unicode.Categories, unicode.Scripts, unicode.Properties}
	switch {
	case !named:
		val = name
	case key == "Script" || key == "sc":
		tables = tables[1:2]
	case key == "General_Category" || key == "gc":
		tables = tables[:1]
	default:
		p.fail(from, "properties are written \\p{L}, \\p{Greek} or \\p{Script=Greek}")
	}
	if val == "Any" && !named {
		p.use(Property, from)
		return runeset.Set{{Lo: 0, Hi: runeset.Max}}
	}
	for i, ts := range tables {
		if t := ts[val]; t != nil {
			switch {
			case named && len(tables) == 1 && (key == "Script" || key == "sc"):
				p.use(ScriptNamed, from)
			case !named && i == 1:
				p.use(ScriptPlain, from)
			default:
				p.use(Property, from)
			}
			return runeset.Table(t)
		}
	}
	p.fail(from, "there is no property called "+name)
	return nil
}

var controls = map[rune]rune{'n': '\n', 'r': '\r', 't': '\t', 'f': '\f', 'v': '\v', '0': 0}

// single reads an escape that stands for one character.
func (p *parser) single(from int, inClass bool) rune {
	c := p.src[p.pos]
	p.pos++
	if r, ok := controls[c]; ok {
		if c == '0' && p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.fail(from, "octal numbers are not supported; write \\x and two hex digits")
		}
		return r
	}
	switch {
	case c == 'x' && p.next("{"):
		r := p.hexBraces(from)
		p.use(HexBraces, from)
		return r
	case c == 'x':
		return p.hex(from, 2)
	case c == 'u' && p.next("{"):
		r := p.hexBraces(from)
		p.use(UniBraces, from)
		return r
	case c == 'u':
		r := p.hex(from, 4)
		p.use(UniFour, from)
		return r
	case c == 'c':
		if p.pos < len(p.src) && p.src[p.pos] < 128 && unicode.IsLetter(p.src[p.pos]) {
			p.pos++
			p.use(ControlC, from)
			return p.src[p.pos-1] % 32
		}
		p.fail(from, "\\c needs a letter, such as \\cA")
	case strings.ContainsRune(punctuation, c) || inClass && c == '-':
		return c
	case c < 128 && (unicode.IsLetter(c) || unicode.IsDigit(c)):
		p.fail(from, "\\"+string(c)+" means nothing here; write "+string(c)+" without the backslash for the character")
	}
	p.use(NeedlessEsc, from)
	return c
}

func (p *parser) hex(from, n int) rune {
	if p.pos+n <= len(p.src) {
		if v, err := strconv.ParseUint(string(p.src[p.pos:p.pos+n]), 16, 32); err == nil {
			p.pos += n
			return p.valid(from, v)
		}
	}
	p.fail(from, strconv.Itoa(n)+" hex digits are expected here")
	return 0
}

func (p *parser) hexBraces(from int) rune {
	p.pos++
	start := p.pos
	for p.pos < len(p.src) && p.src[p.pos] != '}' {
		p.pos++
	}
	v, err := strconv.ParseUint(string(p.src[start:p.pos]), 16, 32)
	if err != nil || p.pos == len(p.src) {
		p.fail(from, "hex digits in braces are expected here")
	}
	p.pos++
	return p.valid(from, v)
}

func (p *parser) valid(from int, v uint64) rune {
	if v > runeset.Max || v >= 0xd800 && v < 0xe000 {
		p.fail(from, "there is no such character")
	}
	return rune(v) //nolint:gosec // checked above
}

// class reads brackets.
func (p *parser) class() *Node {
	from := p.pos
	p.pos++
	n := &Node{Op: Class, From: from, Not: p.take("^"), Items: []Item{}}
	var sets []runeset.Set
	for !p.take("]") {
		if p.pos == len(p.src) {
			p.fail(from, "this [ is never closed; write \\[ for a bracket")
		}
		it := p.item()
		if !it.Escape && p.next("-") && !p.next("-]") {
			p.pos++
			if p.pos == len(p.src) {
				p.fail(from, "this [ is never closed; write \\[ for a bracket")
			}
			end := p.item()
			if end.Escape {
				p.fail(it.From, "a range needs a character at both ends")
			}
			lo, hi := it.Set[0].Lo, end.Set[0].Lo
			if lo > hi {
				p.fail(it.From, "the ends of this range are the wrong way round")
			}
			it.Set, it.To = runeset.Set{{Lo: lo, Hi: hi}}, p.pos
		} else if it.Escape && p.next("-") && !p.next("-]") {
			p.fail(it.From, "a range needs a character at both ends")
		}
		n.Items = append(n.Items, it)
		sets = append(sets, it.Set)
	}
	n.Set = p.folded(runeset.Union(sets...))
	if n.Not {
		n.Set = n.Set.Not()
	}
	n.To = p.pos
	if len(n.Items) == 0 {
		p.use(EmptyClass, from)
	}
	return n
}

// item reads one character or shorthand in brackets.
func (p *parser) item() Item {
	from, c := p.pos, p.src[p.pos]
	p.pos++
	if c == '[' || c == '&' && p.next("&") {
		p.use(ClassSyntax, from)
	}
	if c != '\\' {
		return Item{From: from, To: p.pos, Set: runeset.Runes(c)}
	}
	if p.pos == len(p.src) {
		p.fail(from, "a backslash needs something after it; write two for the character")
	}
	if set, ok := p.shorthand(from); ok {
		return Item{From: from, To: p.pos, Set: set, Escape: true}
	}
	r := rune('\b')
	if p.src[p.pos] == 'b' {
		p.pos++
	} else {
		r = p.single(from, true)
	}
	return Item{From: from, To: p.pos, Set: runeset.Runes(r)}
}
