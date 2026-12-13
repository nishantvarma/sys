// indent is one step of the text's own indent: a tab, or the fewest spaces a
// line starts with, two or more, where such a line comes before any with a
// tab. A text with neither takes tabs.
func (b *buffer) indent() []rune {
	least := 0
	for _, ln := range b.lines {
		n := spaces(ln)
		if least == 0 && len(ln) > 0 && ln[0] == '\t' {
			break
		}
		if n >= 2 && n < len(ln) && (least == 0 || n < least) {
			least = n
		}
	}
	if least == 0 {
		return []rune{'\t'}
	}
	return []rune(strings.Repeat(" ", least))
}
