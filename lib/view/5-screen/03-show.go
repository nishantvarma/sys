// show draws the screen with word on the bottom line, a frame of the rows that
// changed. A view with no terminal draws nothing: its host does (Lines).
func (v *Term) show(word string) {
	if v.t == nil {
		return
	}
	var rows []string
	for _, l := range v.page(word) {
		rows = append(rows, l.text())
	}
	v.t.Frame(rows, "")
}
