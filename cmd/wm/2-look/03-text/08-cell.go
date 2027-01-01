// cell puts a cell of a text at the end of k, the cursor a block or a beam.
func cell(k *strip, s string, sel, cursor, insert bool) {
	bg := ""
	if sel {
		bg = look.Selection
	}
	switch {
	case cursor && insert:
		k.put(run{text: s, fg: look.Fore, bg: bg, cur: beam})
	case cursor:
		k.put(run{text: s, fg: look.Fore, bg: bg, cur: block})
	default:
		k.add(s, look.Fore, bg, false)
	}
}
