// yankToEnd is Y: it copies the rest of the line without its break, and
// the cursor stays.
func (e *editor) yankToEnd() {
	at := e.head()
	if e.selToEnd() {
		e.copy()
	}
	e.place(at)
}
