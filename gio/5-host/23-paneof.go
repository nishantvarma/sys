// paneOf is the pane a slot's name names, the tab it shows, else the tab
// by that name, wherever it waits, as studio finds a pane in tmux
// (`studio/5-verbs/15-slotpane.go`); nil for none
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
