// listed is the frame's tabs, a line each, as bare studio tab says them
// of the window: a mark, > with the eye, * in its slot's place, as tmux's
// frame marks one, + in sight with that one, - out of sight; its slot,
// whose name reaches the tab in its place; its name, which reaches it
// (paneOf); and the rest of the line the program running there now, -
// for none (running). A slot's tabs in sight come first, in the order
// they stand, then the rest as its tab line has them
func (s *studio) listed() string {
	var lines []string
	for _, sl := range leaves(s.frame) {
		in := s.shown(sl.Name)
		for _, p := range s.tabs[sl.Name] {
			if !slices.Contains(in, p) {
				in = append(in, p)
			}
		}
		for _, p := range in {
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
