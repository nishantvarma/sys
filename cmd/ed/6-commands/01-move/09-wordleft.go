// wordLeft and wordRight are ctrl and an arrow: a word along the line, or
// across its break from the start or end.
func (e *editor) wordLeft() { e.step(wordBefore) }
