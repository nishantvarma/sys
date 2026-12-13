// keep is what the window keeps of the frame: the colour of its rules, its
// panel, its face, whose end ends it (closeVerb), and its note. @fr names the
// window for programs in other windows. The eye goes to the face, or to the
// first slot of a frame with none.
func (o *opening) keep() error {
	var says []string
	for _, b := range borders {
		says = append(says, b, "fg="+palette.Rule)
	}
	if o.panel != nil {
		says = append(says, "@fr-panel", o.panel.name)
	}
	eye := leaves(o.slots)[0]
	if face := o.face(); face != nil {
		eye = face
		says = append(says, "@fr-face", o.panes[face])
	}
	says = append(says, "@fr-frame", o.note)
	if err := set("-w", o.win.id, says...); err != nil {
		return err
	}
	if _, err := tmux("set", "-g", "@fr", o.win.id); err != nil {
		return err
	}
	_, err := tmux("select-pane", "-t", o.panes[eye])
	return err
}
