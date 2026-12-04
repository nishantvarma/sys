// yankToEnd is Y, as D and C are: the rest of the line copied, its break
// left out, and the cursor kept where it was, for nothing moved.
func (e *editor) yankToEnd() {
	at := e.head()
	if e.selToEnd() {
		e.copy()
	}
	e.place(at)
}
