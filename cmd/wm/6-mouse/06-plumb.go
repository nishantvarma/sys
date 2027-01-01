// plumb hands text, read in folder dir, to click, as ed's view does
// (`cmd/ed/4-view/19-mouse/04-plumb.go`). So e and o ask the window to show
// what it can (`sh/o:/what a name of the desk shows/`), and with -a the text
// goes to a terminal (`sh/click:/the terminal takes it/`), by handed.
func (s *host) plumb(text, dir string, mode ...string) {
	if text != "" {
		s.run(text, dir, "click", append(mode, "-")...)
	}
}
