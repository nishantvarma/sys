// on is the one of panes that shows the group of a run on the desk, or nil.
func (h *host) on(panes []*pane, r desk.Run) *pane {
	in := h.desk.Top(r).Line.Name
	for _, p := range panes {
		if p.in == in {
			return p
		}
	}
	return nil
}
