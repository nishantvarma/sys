// up moves up a line, aiming at goal, which it keeps: place would narrow
// it to the column a short line clamped to.
func (e *editor) up() {
	g := e.goal
	e.moveHead(-1, g-e.head().col)
	e.goal = g
}
