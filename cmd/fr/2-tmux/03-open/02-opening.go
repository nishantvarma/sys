// opening is a frame being laid out in dir: its window, and each slot's pane.
// here is the shell it is laid out around, or "".
type opening struct {
	*frame
	dir, here string
	win       window
	panes     map[*slot]string
}
