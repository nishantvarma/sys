// trade gives the shell that was here the panel's place: carve leaves it in
// the first slot, so it trades places with the pane made for the panel.
// @fr-here names it, for it outlives the frame (end).
func (o *opening) trade() error {
	if o.here == "" {
		return nil
	}
	if first := leaves(o.slots)[0]; first != o.panel {
		made := o.panes[o.panel]
		if _, err := tmux("swap-pane", "-d", "-s", o.here, "-t",
			made); err != nil {
			return err
		}
		o.panes[first], o.panes[o.panel] = made, o.here
	}
	return set("-w", o.win.id, "@fr-here", o.here)
}
