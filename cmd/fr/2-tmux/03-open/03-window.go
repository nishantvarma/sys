// window is here's window, or a new one. Its one pane is the first slot's,
// which carve splits.
func (o *opening) window() (err error) {
	top := o.here
	if top == "" {
		top, err = tmux("new-window", "-P", "-F", "#{pane_id}", "-c",
			o.dir, "-n", "fr")
		if err != nil {
			return err
		}
	}
	o.panes[o.slots[0]] = top
	o.win.id, err = fact(top, "#{window_id}")
	return err
}
