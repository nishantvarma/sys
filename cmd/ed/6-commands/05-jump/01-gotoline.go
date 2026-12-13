// goToLine reads a line's number, from 1, and puts the cursor at its start.
func (e *editor) goToLine() {
	s, ok := e.prompt(":")
	if !ok {
		return
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		e.msg = "no line " + s
		return
	}
	e.leave()
	e.place(pos{n - 1, 0})
}
