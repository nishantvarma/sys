// cell puts one cell of a text at the end of k: on the selection's
// ground when selected; the cursor's, a block, or in insert a beam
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
