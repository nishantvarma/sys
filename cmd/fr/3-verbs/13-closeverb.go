// closeVerb is what the window runs as a pane of the frame ends (open). A
// tab's pane stays dead, and its place goes to the next tab (died). When the
// face, fm, ends, the frame ends with it (end). But if ed still names a file
// it holds unsaved, fm ended other than by its q, which takes the name away
// (`cmd/fm/5-run/12-quit.go`), as in a crash: the frame stays for ed to save,
// and says so.
func closeVerb(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: fr close window pane")
	}
	w, ended := window{args[0]}, args[1]
	if dead, _ := fact(ended, "#{pane_dead}"); dead == "1" {
		return w.died(ended)
	}
	if w.option("@fr-face") != ended {
		return nil
	}
	if f := state.Read(state.Path("unsaved", w.id)); f != "" {
		tmux("display-message", "-t", w.id, "fm ended while ed holds "+
			filepath.Base(f)+
			" unsaved: save it, then close the window")
		return nil
	}
	w.end()
	return nil
}
