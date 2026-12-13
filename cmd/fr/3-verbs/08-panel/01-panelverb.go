// panelVerb hides the frame's panel, its room going to the slots above, or
// shows it again; bare, it turns it. The frame is the pane's it runs in, or
// the pane -t names, as the prefix's t does
// (`tmux/conf:/hides a frame's panel/`), with errors on tmux's message
// line. In sys's window the window is asked.
func panelVerb(args []string) error {
	pane, words, named := askedFrom(args)
	if len(words) > 1 || len(words) == 1 && words[0] != "hide" &&
		words[0] != "show" {
		return errors.New("usage: fr panel [-t pane]" +
			" [hide | show]")
	}
	switch {
	case windowed():
		_, err := ask("panel", "", words...)
		return err
	case pane == "":
		return errors.New("not in a frame")
	case named:
		return answered(pane, turnPanel(pane, words))
	}
	return turnPanel(pane, words)
}
