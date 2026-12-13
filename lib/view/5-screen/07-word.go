// word is the word at column x and row y, from 0, as drawn last, for a click
// to name: a link's target, else on a set line the word there, an address
// whole. It is "" off a part's line, on the head, whose words are places, and
// on a row off a link, for a click names a row whole (At).
func (v *Term) word(x, y int) string {
	if y < 1 || y >= len(v.drew) || len(v.drew[y].spots) == 0 {
		return ""
	}
	var text []rune
	for _, r := range v.drew[y].ink.runs {
		at := len(text)
		if r.To != "" && x >= at && x < at+len([]rune(r.Text)) {
			return r.To
		}
		text = append(text, []rune(r.Text)...)
	}
	if !v.drew[y].set {
		return ""
	}
	return outline.Word(text, x)
}
