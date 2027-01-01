// said shows a pane that a press started, as it says something. The eye stays.
func (h *host) said(p *pane) error {
	if p.seen {
		return nil
	}
	at, err := h.does("show", "", p.run)
	if err == nil {
		err = h.pour(at)
	}
	return err
}
