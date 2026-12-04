// termword is the word at cell x of a terminal's line, as tmux takes the
// word under a click (outline.Word): a cell a wide rune covers is the
// rune's own
func termword(cells []vt.Cell, x int) string {
	var line []rune
	at := -1
	for i, c := range cells {
		if c.Attr&vt.Wdummy != 0 {
			if i == x {
				at = len(line) - 1
			}
			continue
		}
		if i == x {
			at = len(line)
		}
		line = append(line, glyph(c))
	}
	return outline.Word(line, at)
}
