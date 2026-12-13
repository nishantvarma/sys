// later is c with its later end moved by step: back, onto the last rune
// between the ends, or fwd, to just past a rune. A caret stays.
func later(b *buffer, c sel, step func(*buffer, pos) pos) sel {
	if c.bare() {
		return c
	}
	if c.head.less(c.anchor) {
		c.anchor = step(b, c.anchor)
	} else {
		c.head = step(b, c.head)
	}
	return taken(c.anchor, c.head)
}
