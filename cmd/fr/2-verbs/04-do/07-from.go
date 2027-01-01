// from is the run that a word is said from: that of the pane which -t names,
// or in a terminal its own, by whatever name it is called now; and else the
// one that the program was told.
func (h *host) from(a asked) desk.Run {
	if p := h.by(a.pane); p != nil && (a.named ||
		desk.Terminal(p.run.Text)) {
		return p.run
	}
	return desk.From(os.Getenv("FR"), os.Getenv("card"))
}
