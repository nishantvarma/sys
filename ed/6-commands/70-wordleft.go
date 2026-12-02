// wordLeft and wordRight are ctrl and an arrow: the caret a word back or
// on along its line, a line's start or end stepping across its break, as
// a plain editor's caret goes.
func (e *editor) wordLeft() { e.step(wordBefore) }
