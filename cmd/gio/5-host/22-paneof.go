// paneOf is the pane that name names: the tab a slot of that name shows, else
// the tab by that name wherever it waits, as studio finds a pane in tmux
// (`cmd/studio/3-verbs/13-slotpane.go`).
func (s *studio) paneOf(name string) *pane {
	if p := s.panes[name]; p != nil {
		return p
	}
	for _, tabs := range s.tabs {
		for _, p := range tabs {
			if p.tab == name {
				return p
			}
		}
	}
	return nil
}
