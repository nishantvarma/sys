// hook has the window run fr close as a pane ends (closeVerb).
func (o *opening) hook() error {
	end, err := o.win.closes()
	if err != nil {
		return err
	}
	for _, h := range hooks(end) {
		if _, err := tmux("set-hook", "-w", "-t", o.win.id, h[0],
			h[1]); err != nil {
			return err
		}
	}
	return nil
}
