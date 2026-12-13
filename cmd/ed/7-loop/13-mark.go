// mark keeps the window's unsaved file true in a frame's slot: it names
// ed's file while the buffer is unsaved, and is gone once it is saved or
// ed ends, so fm's q asks before it ends the frame
// (`cmd/fm/5-run/12-quit.go`). The text file that share writes goes with it.
func (e *editor) mark() {
	if e.slot == "" || e.marked == e.b.dirty {
		return
	}
	e.marked = e.b.dirty
	if !e.marked {
		os.Remove(e.unsaved)
		os.Remove(e.text)
		e.shared = [32]byte{}
		return
	}
	name := e.where()
	if name == "" {
		name = "a buffer with no file"
	}
	if err := state.Write(e.unsaved, name); err != nil {
		e.msg = err.Error()
	}
}
