// panelVerb hides the frame's panel, its terminals (layout), their room
// going to the slots above, or shows it again across the frame's bottom:
// bare, it turns it, and hide and show say which. A terminal's tab shown,
// l new's among them, shows the panel with it (show). The frame is the
// pane's, the one it runs in or the one -t names, as the prefix's t
// names it (`tmux/conf:/hides a frame's panel/`), which is answered on tmux's
// message line (answered); told the window, it is gio's, which keeps its
// panel itself and is asked, as tab asks of its tabs (windowed).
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
