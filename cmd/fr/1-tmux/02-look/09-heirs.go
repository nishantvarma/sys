// heirs says what each pane runs by the text now, where its line may be called
// another (desk.Heirs). A pane that a word cut short never showed keeps it.
func (h *host) heirs() {
	is := h.desk.Heirs(h.was)
	h.was.By = nil // the desk has it from here on
	for _, p := range h.panes {
		before := p.before
		for _, r := range h.desk.Runs() {
			if p.of(r) {
				p.run = r
			}
		}
		for _, r := range h.was.Runs() {
			if p.of(r) {
				p.run = is[r]
			}
			if r.Path() == before {
				p.before = is[r].Path()
			}
		}
		p.in = h.desk.Top(p.run).Line.Name
	}
}
