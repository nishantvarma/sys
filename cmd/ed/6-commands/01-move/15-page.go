// page moves a screenful, d = +1 down or -1 up, keeping a line of overlap,
// or a line where no more fits, and keeps goal as up does.
func (e *editor) page(d int) {
	_, h := e.ui.Size()
	g := e.goal
	e.moveHead(d*max(1, h-2), g-e.head().col)
	e.goal = g
}
