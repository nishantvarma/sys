// show draws the screen with word on the bottom line. On the whole terminal it
// writes a frame of the rows that changed; in a region it is drawn whole
// (drawn). A view with no terminal, as a test makes, draws nothing.
func (v *Term) show(word string) {
	if v.t == nil {
		return
	}
	if v.region {
		v.t.Write(v.drawn(word))
		v.t.Flush()
		return
	}
	var rows []string
	for _, l := range v.page(word) {
		rows = append(rows, l.text())
	}
	v.t.Frame(rows, "")
}
