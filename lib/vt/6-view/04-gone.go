// Gone is how many rows ever went off the main screen's top, those that hist
// dropped too, so a row on the screen moves up by as much as Gone grows.
func (t *Term) Gone() int {
	return t.gone
}
