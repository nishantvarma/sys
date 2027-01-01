// by is the pane that has an id, if it is one of the desk's.
func (h *host) by(id string) *pane {
	for _, p := range h.panes {
		if p.id == id && p.in != "" {
			return p
		}
	}
	return nil
}
