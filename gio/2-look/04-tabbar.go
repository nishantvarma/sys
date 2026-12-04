// tabBar is the line over a frame's slot, cols wide, as sys/view lays
// one out (`view/bar.go:/func Bar/`) and tmux's border holds one
// (`studio/2-term/12-bar/01-bar.go`): its tabs by their names from the
// left, the one in its place bold; and where each tab's name stands, the
// word a press there asks (turn). A slot of one tab names none, and its
// line stands blank, as tmux's border does, so that the slots' tops line
// up; the panel's are its terminals by their place, then + and, with one
// to spare, ×, a new one and a close. None for a lone pane, which is in
// no frame (lone)
func (s *studio) tabBar(name string, cols int) (*strip, []view.Chip) {
	if s.lone() {
		return nil, nil
	}
	tabs := s.tabs[name]
	var names []string
	for i, p := range tabs {
		switch {
		case name == s.panel:
			names = append(names, strconv.Itoa(i+1))
		case len(tabs) > 1:
			names = append(names, p.tab)
		}
	}
	if name == s.panel {
		names = append(names, "+")
		if len(tabs) > 1 {
			names = append(names, "×")
		}
	}
	on := slices.Index(tabs, s.panes[name])
	runs, chips := view.Bar(names, on, cols)
	for i, c := range chips {
		switch c.Name {
		case "+":
			chips[i].Name = "new"
		case "×":
			chips[i].Name = "close"
		}
	}
	return stripOf(runs), chips
}
