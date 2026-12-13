// tabVerb turns a slot's tabs. The slot is the caller's, $STUDIO, else its
// pane's; -t names the pane, as a press on a frame's tab line does
// (`tmux/conf:/a frame's tab line/`), and then errors go to tmux's message
// line, and what they say, as a new tab's name, goes unsaid.
func tabVerb(args []string) error {
	pane, named := os.Getenv("TMUX_PANE"), false
	if len(args) > 1 && args[0] == "-t" {
		pane, args, named = args[1], args[2:], true
	}
	said, err := turn(state.Slot(), pane, args)
	if named && !windowed() {
		return answered(pane, err)
	}
	if said != "" {
		fmt.Println(said)
	}
	return err
}
