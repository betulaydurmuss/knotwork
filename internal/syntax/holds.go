package syntax

// Holds tells whether a condition such as ^ or \b holds at a position.
func (n *Node) Holds(text []rune, pos int) bool {
	before := func(f func(rune) bool) bool { return pos > 0 && f(text[pos-1]) }
	after := func(f func(rune) bool) bool { return pos < len(text) && f(text[pos]) }
	switch n.Op {
	case TextStart:
		return pos == 0
	case TextEnd:
		return pos == len(text)
	case LineStart:
		return pos == 0 || before(Breaks)
	case LineEnd:
		return pos == len(text) || after(Breaks)
	}
	words := Words
	if n.Fold {
		words = AnyWords
	}
	return (before(words.Has) != after(words.Has)) == (n.Op == Word)
}
