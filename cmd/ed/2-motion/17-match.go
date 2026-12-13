// match lands on what pairs with the bracket or the quote under p, or stays on
// p when nothing does. A far pair is matched over lines, counting nesting, and
// a near one on its line alone, for alone a < is less than and a ' an
// apostrophe. A quote closes where an odd number of its kind stand before it
// there.
func match(b *buffer, p pos) pos {
	const far, near = "()[]{}", "<>\"\"''``" // each beside its other
	r, _ := runeAt(b, p)
	i := strings.IndexRune(far+near, r)
	if i < 0 {
		return p
	}
	other, step := rune((far + near)[i^1]), fwd
	closes := i%2 == 1 // but a quote is found where it opens
	if other == r {
		before := string(b.line(p.line)[:p.col])
		closes = strings.Count(before, string(r))%2 == 1
	}
	if closes {
		step = back
	}
	for depth, q := 1, p; ; {
		n := step(b, q)
		if n == q || n.line != p.line && i >= len(far) {
			return p // the text's edge, or the line's
		}
		q = n
		switch c, _ := runeAt(b, q); c {
		case other:
			depth--
			if depth == 0 {
				return q
			}
		case r:
			depth++
		}
	}
}
