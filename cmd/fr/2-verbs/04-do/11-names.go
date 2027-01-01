// names is what fr names says of the desk (desk.Listed).
func (h *host) names() string {
	return h.desk.Listed(func(r desk.Run) (is desk.Seen) {
		if p := h.pane(r); p != nil {
			on := h.on(h.sight(), r)
			is = desk.Seen{Program: p.called(), Eye: p.eye,
				In: p.seen, Before: on != nil &&
					on.before == r.Path()}
		}
		return is
	})
}
