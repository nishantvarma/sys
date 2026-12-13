// page moves a screenful, d = +1 down or -1 up, keeping a line of overlap,
// or a line where no more fits.
func (e *editor) page(d int) {
	_, h := e.ui.Size()
	e.moveHead(d * max(1, h-2))
}
