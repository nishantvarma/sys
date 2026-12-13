// chrome is how many lines the view keeps above its body and below it, h high:
// the head, a rule and a blank, and a blank and the status. A pane too short
// keeps the head and the status alone.
func (v *Term) chrome(h int) (top, foot int) {
	if h < 12 {
		return 1, 1
	}
	return 3, 2
}
