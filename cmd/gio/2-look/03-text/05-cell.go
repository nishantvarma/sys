// cell puts one cell of a text at the end of k. The cursor's cell is a block,
// or a beam in insert.
func cell(k *strip, s string, sel, cursor, insert bool) {
	bg := ""
	if sel {
		bg = palette.Selection
	}
	switch {
	case cursor && insert:
		k.put(run{text: s, fg: palette.Fore, bg: bg, beam: true})
	case cursor:
		k.add(s, palette.Back, palette.Fore, false)
	default:
		k.add(s, palette.Fore, bg, false)
	}
}
