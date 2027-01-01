// one is what a pane shows of a group: of the tabs that the text shows there,
// the one that had the eye last.
func (h *host) one(g *desk.Spot) desk.Run {
	return h.desk.Used(g.Shown())[0].Run
}
