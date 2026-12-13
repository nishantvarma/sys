// quit ends fm, and in a frame's slot the frame with it, for fm is its
// face (`cmd/studio/3-verbs/08-closeverb.go:/closeVerb/`). While ed names a
// file it holds unsaved (`cmd/ed/7-loop/13-mark.go`), q says so, and q again
// lets the work go by removing the name (sure); a frame whose face ends
// with the name still there, as after a crash, stays for ed to save. With
// nothing unsaved q in a frame asks once too, for q in every other view comes
// back to fm, and one press too many is no wish to end it all.
func (m *fm) quit() {
	if f := state.Read(m.unsaved); f != "" {
		if !m.sure("unsaved in ed: " + filepath.Base(f) +
			" — q again to discard") {
			return
		}
		os.Remove(m.unsaved)
	} else if m.unsaved != "" && !m.sure("q again to quit") {
		return
	}
	m.done = true
}
