// unhide brings a tab of the hidden panel, of its tabs tps, back across
// the frame's bottom, 38% of its height, as the layout first gave it
// (layout); and, where it was hidden with others shown, @studio-hidden,
// those of them still there with it, in their order, each joined to the
// one before (way).
func (t *tmux) unhide(win, slot, pane string, tps []tabPane) error {
	at, err := t.run("display", "-p", "-t", win, "#{pane_id}")
	if err != nil {
		return err
	}
	was, _ := t.run("show", "-wqv", "-t", win, "@studio-hidden")
	hid := slices.DeleteFunc(strings.Fields(was), func(p string) bool {
		return !slices.ContainsFunc(tps, func(tp tabPane) bool {
			return tp.pane == p
		})
	})
	if !slices.Contains(hid, pane) {
		hid = []string{pane}
	}
	pct := strconv.Itoa(100-golden) + "%"
	join := []string{"join-pane", "-d", "-f", "-v", "-l", pct}
	for _, p := range hid {
		if _, err := t.run(append(join, "-s", p, "-t",
			at)...); err != nil {
			return err
		}
		at, join = p, []string{"join-pane", "-d", t.way(win, slot)}
	}
	_, err = t.run("set", "-wu", "-t", win, "@studio-hidden")
	return err
}
