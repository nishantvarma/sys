// wordLeft and wordRight are ctrl and an arrow: the caret a word back, to
// its start, or on, to the next one's, as a plain editor's goes.
func (e *editor) wordLeft() { e.step(wordBack) }
