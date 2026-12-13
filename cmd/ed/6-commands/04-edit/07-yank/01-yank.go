// yank is y: it copies the selection and lets it go, as space does. The
// register has the text, so keeping it selected would serve nothing.
func (e *editor) yank() {
	e.copy()
	e.collapse()
}
