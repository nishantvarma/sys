// quit ends fm, and in a frame's slot the frame with it, for fm is its face
// (`cmd/fr/3-verbs/12-closeverb.go:/closeVerb/`). While ed names a file it
// holds unsaved (`cmd/ed/7-loop/13-mark.go`), it asks whether to discard that
// (outline.Sure), and y puts the text in gone (`sh/take`) and takes the name
// away; a frame whose face ends with the name still there, as after a crash,
// stays for ed to save.
func (m *fm) quit() {
	f := state.Read(m.unsaved)
	switch {
	case f != "" && !outline.Sure(m.ui, "discard unsaved "+
		filepath.Base(f)):
	case state.Read(m.unsaved) != f: // ed's work changed as it was asked
		m.quit()
	default:
		if f != "" {
			m.ran("take", strings.Replace(m.unsaved, "/unsaved/",
				"/text/", 1))
		}
		os.Remove(m.unsaved)
		m.done = true
	}
}
