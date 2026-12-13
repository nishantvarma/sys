// paneOf is the pane of the tab called name, wherever it waits, else the tab
// that the slot of that name shows, as fr finds a pane in tmux
// (`cmd/fr/3-verbs/03-target/02-paneof.go`).
func (s *fr) paneOf(name string) *pane {
	for _, tabs := range s.tabs {
		for _, p := range tabs {
			if p.tab == name {
				return p
			}
		}
	}
	return s.panes[name]
}
