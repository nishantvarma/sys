// Back is how many rows back the view is, 0 live, as it is whenever the
// program turns to its other screen or back.
func (t *Term) Back() int {
	return t.back
}
