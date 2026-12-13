// goToLine reads a 1-based line number and places the cursor at its
// start; junk does nothing.
func (e *editor) goToLine() {
	s, ok := e.prompt(":")
	if !ok {
		return
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return
	}
	e.leave()
	e.place(pos{n - 1, 0})
}
