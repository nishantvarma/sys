// mark says where on a desk the text is kept while the buffer is unsaved, for
// share to put it there, and takes it away once that is saved. The text there
// is the mark that ed holds the file, so fm's q asks before it ends the desk
// (`cmd/fm/5-run/12-quit.go`). One that is there already is what an ed that
// was killed left, and goes as at an end (lose).
func (e *editor) mark() {
	if e.name == "" || e.b.dirty == (e.text != "") {
		return
	}
	os.Remove(e.text)
	at := ""
	if e.b.dirty {
		at = state.Text(e.win, cmp.Or(e.where(),
			fmt.Sprint("a buffer with no file, ", os.Getpid())))
	}
	e.losing.Lock()
	e.text, e.shared = at, [32]byte{}
	e.losing.Unlock()
	e.lose()
}
