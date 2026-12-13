// listed is the frame's tabs as tabs.List says them, a line each, a slot's in
// the order of its tab line: a mark (> the eye, * in its slot's place, + in
// sight beside that one, - out of sight), the slot, the tab's own name
// (paneOf), and the program running there, or - for none (running).
func (s *studio) listed() string {
	var lines []string
	for _, sl := range leaves(s.frame) {
		for _, p := range s.tabs[sl.Name] {
			mark, run := "-", p.running()
			switch {
			case !slices.Contains(s.order, p) || s.away(p):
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
			lines = append(lines, strings.Join([]string{mark,
				sl.Name, p.tab, run}, " "))
		}
	}
	return strings.Join(lines, "\n")
}
