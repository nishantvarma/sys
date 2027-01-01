// Moved is what a word of fr that moves a tab or a group says once it is done:
// the name that this has now. Any other word says nothing.
func (d *Desk) Moved(word string, at Run) string {
	if word != "loose" && word != "move" {
		return ""
	}
	return "%" + d.Called(at)
}
