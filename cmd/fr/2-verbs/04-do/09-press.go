// press is a click on a name, as in the window
// (`cmd/wm/5-host/10-follow/12-press.go`), and says where the eye goes. A
// name whose program runs shows at once, and so does a group's own, which runs
// again if it has ended. Any other starts out of sight, in the folder of the
// pane pressed, till it says something (said). A sign is fr's own (signs).
func (h *host) press(name string, from desk.Run, a asked) (eye desk.Run,
	err error) {
	at := h.by(a.pane)
	if a.named && at != nil {
		name = h.numbered(at, name)
	}
	n, err := h.desk.Find(name, from)
	if err != nil {
		return eye, err
	}
	r, p, dir := n.Run, h.pane(n.Run), h.dir
	if !a.named || at == nil {
		at = h.on(h.sight(), r)
	}
	if _, ok := signs[r.Text]; ok {
		if from = r; at != nil { // which it is told as its $card
			from = desk.From(r.Path(), "%"+at.run.Path())
		}
		return h.does(strings.TrimPrefix(r.Text, "fr "), "", from)
	}
	switch {
	case p != nil && !p.dead, p == nil && r.Name == "":
	case r.Name == "":
		h.starts(r, dir, nil)
	default:
		if eye = r; at != nil {
			eye, dir = at.run, at.dir
		}
		h.starts(r, dir, at).due = true
		return eye, nil
	}
	return h.does("press", "", r)
}
