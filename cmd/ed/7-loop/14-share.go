// share puts the text ed holds where mark says while it is unsaved, so the
// lens beside ed shows what is typed, not what was last saved
// (`cmd/ol/2-thing/03-held.go`). A sum keeps a move, which changes nothing,
// from waking the lens.
func (e *editor) share() {
	if e.text == "" {
		return
	}
	b := e.b.bytes()
	sum := sha256.Sum256(b)
	if sum == e.shared {
		return
	}
	if err := state.Put(e.text, b); err != nil {
		e.msg = err.Error()
		return
	}
	e.shared = sum
}
