// listed is the frame's tabs as tabs.List says them, a line each, a slot's in
// the order of its tab line: a mark (> the eye, * in its slot's place, + in
// sight beside that one, - out of sight, < so and in
// its slot's place before, _ in its slot's place once the hidden panel shows),
// the slot, which is panel for the panel's, the tab's own name
// (paneOf), and the program running there, or - for none (running), and then
// talks, if it was started to be talked to.
func (s *fr) listed() string {
	var lines []string
	for _, sl := range leaves(s.frame) {
		name := sl.Name
		if name == s.panel {
			name = "panel"
		}
		for _, p := range s.tabs[sl.Name] {
			mark, run := "-", p.running()
			switch {
			case s.away(p) && p == s.panes[sl.Name]:
				mark = "_"
			case s.away(p):
			case !slices.Contains(s.order, p):
				if p == s.panes[sl.Name].before {
					mark = "<"
				}
			case p == s.order[s.eye]:
				mark = ">"
			case p == s.panes[sl.Name]:
				mark = "*"
			default:
				mark = "+"
			}
			if run == "" {
				run = "-"
			}
			if p.talks {
				run += " talks"
			}
			lines = append(lines, strings.Join([]string{mark,
				name, p.tab, run}, " "))
		}
	}
	return strings.Join(lines, "\n")
}
