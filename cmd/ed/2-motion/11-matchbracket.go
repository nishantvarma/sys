// matchBracket lands on the bracket that pairs with the one under p,
// counting nesting, or stays on p when there is none.
func matchBracket(b *buffer, p pos) pos {
	r, ok := runeAt(b, p)
	if !ok {
		return p
	}
	var other rune
	var step func(*buffer, pos) pos
	switch r {
	case '(':
		other, step = ')', fwd
	case ')':
		other, step = '(', back
	case '[':
		other, step = ']', fwd
	case ']':
		other, step = '[', back
	case '{':
		other, step = '}', fwd
	case '}':
		other, step = '{', back
	default:
		return p
	}
	depth, q := 1, p
	for {
		n := step(b, q)
		if n == q {
			return p // the buffer's edge: none pairs with it
		}
		q = n
		switch c, _ := runeAt(b, q); c {
		case r:
			depth++
		case other:
			depth--
			if depth == 0 {
				return q
			}
		}
	}
}
