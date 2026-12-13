// over puts text in the place of the inclusive range [a, c] and returns its
// end, from which back steps onto its last rune. In the place of whole lines
// text is lines of its own, never the start of the line below, and the text's
// last line keeps its break whatever is cut. A break that ends text is then
// the one already there.
func (b *buffer) over(a, c pos, text []rune) pos {
	broken := c.col >= b.lineLen(c.line)
	kept := broken && (a.col == 0 || c.line == b.last())
	if broken && a.col == 0 {
		b.replace(a.line, c.line+1, [][]rune{{}})
	} else {
		b.cut(a, c)
	}
	p := b.paste(a, text)
	if kept && len(text) > 0 && text[len(text)-1] == '\n' {
		b.replace(p.line, p.line+1, nil)
	}
	return p
}
