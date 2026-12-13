// panelVerb hides the frame's panel, its room going to the slots above, or
// shows it again; bare, it turns it. The frame is the pane's it runs in, or
// the pane -t names, as the prefix's t does
// (`tmux/conf:/hides a frame's panel/`), with errors on tmux's message
// line. In gio's window the window is asked.
func panelVerb(args []string) error {
	pane, named := os.Getenv("TMUX_PANE"), false
	if len(args) > 1 && args[0] == "-t" {
		pane, args, named = args[1], args[2:], true
	}
	if len(args) > 1 || len(args) == 1 && args[0] != "hide" &&
		args[0] != "show" {
		return errors.New("usage: studio panel [-t pane]" +
			" [hide | show]")
	}
	switch {
	case windowed():
		_, err := ask("panel", "", args...)
		return err
	case pane == "":
		return errors.New("not in a frame")
	case named:
		return answered(pane, turnPanel(pane, args))
	}
	return turnPanel(pane, args)
}
