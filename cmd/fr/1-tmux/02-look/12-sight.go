// sight is the panes in sight, but for those you split off.
func (h *host) sight() (in []*pane) {
	for _, p := range h.panes {
		if p.seen && p.name != "" {
			in = append(in, p)
		}
	}
	return in
}
