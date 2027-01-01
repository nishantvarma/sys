// hostOf finds a desk by its window, with its text d as it is now. What was
// put away for another (desk.Known) the window has as @by, a map in JSON.
func hostOf(id string, d *desk.Desk) (*host, error) {
	out, err := together([]string{"display", "-p", "-t", back(id) + "^",
		"#{window_width} #{window_height} #{@layout}" + NL +
			"#{session_path}" + NL + "#{@by}"},
		[]string{"list-panes", "-s", "-t", back(id), "-F", facts})
	if err != nil {
		return nil, noDesk
	}
	h, lines := &host{id: id, desk: d}, strings.Split(out, NL)
	fmt.Sscan(lines[0], &h.w, &h.h, &h.layout)
	h.dir = lines[1]
	for _, l := range lines[3:] {
		h.panes = append(h.panes, paneOf(l, id))
	}
	// a path in a text is one from there
	if err = os.Chdir(h.dir); err != nil {
		return nil, err
	}
	if h.was, err = desk.File(state.Path("shown", id)); err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(lines[2]), &h.was.By) // none at first
	h.desk.Flat, h.desk.Room = true, desk.Place{W: h.w, H: h.h}
	h.unseen = strings.Fields(state.Read(state.Path("unseen", id)))
	h.heirs()
	for _, p := range h.eyed() {
		h.desk.Eyed = append(h.desk.Eyed, p.run)
	}
	return h, nil
}
