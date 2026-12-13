// page moves a screenful, d = +1 down or -1 up, keeping a line of overlap,
// and keeps goal as up does.
func (e *editor) page(d int) {
	_, h := e.ui.Size()
	g := e.goal
	e.moveHead(d*(h-2), g-e.head().col)
	e.goal = g
}
