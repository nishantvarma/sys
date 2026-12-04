// later is c with its later end moved by step: back, from between runes
// onto the last rune between the ends, or fwd, from a rune to just past
// it. A caret stays.
func later(b *buffer, c sel, step func(*buffer, pos) pos) sel {
	switch {
	case c.anchor.less(c.head):
		c.head = step(b, c.head)
	case c.head.less(c.anchor):
		c.anchor = step(b, c.anchor)
	}
	return c
}
