// Above is how many rows the view can go back: hist's, or none on the other
// screen, which keeps none.
func (t *Term) Above() int {
	if t.Other() {
		return 0
	}
	return len(t.hist)
}
