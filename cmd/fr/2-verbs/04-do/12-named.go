// named is the pane that a name means to who reads it or types to it
// (desk.Means), on the desk as it is once that is poured.
func (h *host) named(name string, from desk.Run) (*pane, error) {
	r, err := h.desk.Means(name, from)
	if err == nil {
		err = h.pour(desk.Run{})
	}
	if err != nil {
		return nil, err
	}
	if p := h.pane(r); p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("%s has not run yet", r.Path())
}
