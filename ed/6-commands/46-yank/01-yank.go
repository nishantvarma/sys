// yank is y: the selection copied, and then let go, a caret on its head,
// as space leaves one. What it held is in the register now, so holding it
// still would only wait for a verb that has nothing left to take.
func (e *editor) yank() {
	e.copy()
	e.collapse()
}
