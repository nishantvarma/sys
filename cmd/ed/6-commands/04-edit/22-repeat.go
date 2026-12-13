// repeat types the last change again: its keys go back on the input, ahead
// of anything typed, and run on whatever is selected now. The selection is
// no part of the change, so n . is the next match, same change.
func (e *editor) repeat() {
	if e.again == nil {
		e.msg = "nothing to repeat"
		return
	}
	e.fed = slices.Concat(e.again, e.fed)
}
