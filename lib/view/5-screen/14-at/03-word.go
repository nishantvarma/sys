// word is the word at column x and row y, from 0, as drawn last, for a click
// to name: a link's target, else on a set line the word there, an address
// whole, but of several words only one that names a file. It is "" off a
// part's line, on the head, whose words are places, and on a row off a link,
// for a click names a row whole (At).
func (v *Term) word(x, y int) string {
	if y < 1 || y >= len(v.drew) || len(v.drew[y].spots) == 0 {
		return ""
	}
	path, _ := tree.Address(v.drew[y].spots[0].id)
	var text []rune
	at, col := -1, 0 // the rune at x, and the column after text
	for _, r := range v.drew[y].ink.runs {
		for _, c := range r.Text {
			from := col
			col += tty.Width(string(c))
			if from <= x && x < col {
				spaced := strings.Contains(r.To, " ")
				if r.To != "" && (!spaced ||
					tree.Named(path, r.To) != "") {
					return r.To
				}
				at = len(text)
			}
			text = append(text, c)
		}
	}
	if !v.drew[y].set {
		return ""
	}
	return tree.Word(text, at)
}
