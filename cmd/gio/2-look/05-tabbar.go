// tabBar is the line over a frame's slot, cols wide, as sys/view lays one out
// (`lib/view/6-bar/01-bar.go:/func Bar/`) and tmux's border holds one
// (`cmd/fr/2-tmux/06-bar/01-bar.go`): the tabs' names from the left, the one
// in its place bold. Each chip's name is the word a press there asks (turn). A
// slot of one tab names none, and its line stays blank, as tmux's border does,
// so the slots' tops line up. The panel's line names its terminals by their
// place, each with the program that runs there, but for a shell that waits,
// and a dot while one out of sight has printed what no one saw; then + to make
// one and, with more than one, × to close one. A lone pane has no line
// (lone).
func (s *fr) tabBar(name string, cols int) (*strip, []view.Chip) {
	if s.lone() {
		return nil, nil
	}
	tabs := s.tabs[name]
	var names []string
	for i, p := range tabs {
		switch {
		case name == s.panel:
			name := strconv.Itoa(i + 1)
			if run := p.running(); run != "" && !s.prompting(p) {
				name += " " + run
			}
			if p.told {
				name += " •"
			}
			names = append(names, name)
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
		default:
			if name == s.panel {
				chips[i].Name = strconv.Itoa(i + 1)
			}
		}
	}
	return stripOf(runs), chips
}
