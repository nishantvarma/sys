// sendVerb pastes text into a slot by name and presses enter, as p -a does
// (`sh/p`). The paste is bracketed, so a shell takes a newline in it as
// text and only enter runs it; -- lets text start with -. In gio's window
// the window is asked.
func sendVerb(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: studio send slot text...")
	}
	text := strings.Join(args[1:], " ")
	if windowed() {
		_, err := ask("send", args[0], text)
		return err
	}
	p, err := paneOf(args[0])
	if err != nil {
		return err
	}
	t := &tmux{}
	for _, c := range [][]string{
		{"set-buffer", "-b", "studio", "--", text},
		{"paste-buffer", "-d", "-p", "-b", "studio", "-t", p},
		{"send-keys", "-t", p, "Enter"},
	} {
		if _, err := t.run(c...); err != nil {
			return err
		}
	}
	return nil
}
