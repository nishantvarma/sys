// window is ed in a program window at the other end of a pipe
// (outline.Window).
func (e *editor) window() error {
	ui, done, err := outline.Window()
	if err != nil {
		return err
	}
	defer done()
	e.ui = ui
	e.loop()
	return nil
}
