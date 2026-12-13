// rows is how many lines the text has, one at least. Code outside 1-buffer
// reads the text by the functions here, never by b.lines, and build sees to it
// (`build:/never by its lines/`).
func (b *buffer) rows() int { return len(b.lines) }
