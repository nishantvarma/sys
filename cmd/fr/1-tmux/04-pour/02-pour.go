// pour is what each word ends in. It lays the text in the window's room, and
// saves it; then it starts what is to run, and tells tmux what is other than
// it was (tell). The run at is what the word is of: it shows in its group
// (one), and has the eye, which stays where it is if that is out of sight, or
// none. A desk that has no group any more ends.
func (h *host) pour(at desk.Run) error {
	if h.ends || len(h.desk.List()) == 0 {
		return h.end()
	}
	s, err := h.desk.Lay(h.w, h.h)
	if err != nil {
		return err
	}
	layout, groups := cells(s.Shape, "|")
	if len(groups) == 0 {
		return errors.New("nothing would be left to see")
	}
	if err := h.desk.Save(h.id); err != nil {
		return err
	}
	h.desk.Eyed = slices.Insert(h.desk.Eyed, 0, at)
	for _, g := range groups {
		if r := h.one(g); h.pane(r) == nil {
			h.starts(r, h.dir, nil)
		}
	}
	for _, p := range h.panes {
		if p.starts {
			if err := h.start(p); err != nil {
				return err
			}
		}
	}
	return h.tell(sum(layout), groups, at)
}
