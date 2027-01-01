// border is a group's tag as tmux draws it over pane p, from two letters in to
// two before the end. A name that takes a press is a range of its number
// (`tmux/conf:/fr press/`), and the one that shows is bold, on a square.
func (h *host) border(g *desk.Spot, p *pane) string {
	numbers, out, x := numbers(h.desk, g), "", 0
	g.At.W -= 4
	for _, w := range h.desk.Tag(g, g.Line.Name) {
		// a # begins a style, but for one that has another before it
		name := " " + strings.ReplaceAll(w.Text, "#", "##") + " "
		if slices.ContainsFunc(g.Kids, func(k *desk.Spot) bool {
			return k.Holds(p.run) && k.Run.Is(w.Run)
		}) {
			name = "#[bold,bg=" + look.Bar + "]" + name +
				"#[nobold,bg=default]"
		}
		if n, ok := numbers[w.Run.Path()]; ok {
			name = fmt.Sprintf("#[range=control|%d]%s#[norange]",
				n, name)
		}
		out += strings.Repeat(" ", max(0, w.X-1-x)) + name
		x = w.X + tty.Width(w.Text) + 1
	}
	return out
}
