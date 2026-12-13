// tabBar is the line over a frame's slot, cols wide, as lib/view lays one out
// (`lib/view/6-bar/01-bar.go:/func Bar/`) and tmux's border holds one
// (`cmd/fr/2-tmux/06-bar/01-bar.go`): the tabs' names from the left, the one
// in its place bold, and those in sight on their box's ground (edges). It is a
// run a chip, less the blank at either end, and each chip's name is the word a
// press there asks (onBar). A slot of one tab names none, and its line stays
// blank, as tmux's border does, so the slots' tops line up. The panel's line
// has each terminal's name without its %, as diff is there for %diff, and
// after it the program that runs there, but for a shell that waits; then + to
// make one and, with more than one, × to close one. A label stands after a
// name in the program's place (relabel). A slot alone over the frame has ⛶ at
// the right end, where the names leave room, which is f1.
func (s *fr) tabBar(name string, cols int) ([]run, []view.Chip) {
	tabs := s.tabs[name]
	var names []string
	for _, p := range tabs {
		says := p.label
		if says == "" && name == s.panel && !p.prompting() {
			says = p.running()
		}
		if name == s.panel || len(tabs) > 1 {
			names = append(names, strings.TrimSpace(
				strings.TrimPrefix(p.tab, "%")+" "+says))
		}
	}
	if name == s.panel {
		names = append(names, "+")
		if len(tabs) > 1 {
			names = append(names, "×")
		}
	}
	on := slices.Index(tabs, s.panes[name])
	laid, chips := view.Bar(names, on, cols)
	var line []run
	end := 0
	for i := range chips {
		r, c, ground := laid[i], &chips[i], ""
		switch c.Name {
		case "+":
			c.Name = "new"
		case "×":
			c.Name = "close"
		default:
			c.Name = tabs[i].tab
			if slices.Contains(s.order, tabs[i]) {
				ground = palette.Bar
			}
		}
		line = append(line, run{text: r.Text[1 : len(r.Text)-1],
			fg: r.Color, bg: ground, bold: r.Bold})
		end = c.To
	}
	if at := cols - 3; s.zoomed && end <= at {
		line = append(line, run{text: "⛶"})
		chips = append(chips,
			view.Chip{From: at, To: cols, Name: "f1"})
	}
	return line, chips
}
