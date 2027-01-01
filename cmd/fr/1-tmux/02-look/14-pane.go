// pane is the one that runs for a name, or ran, or nil.
func (h *host) pane(r desk.Run) *pane {
	for _, p := range h.panes {
		if p.run.Is(r) {
			return p
		}
	}
	return nil
}
