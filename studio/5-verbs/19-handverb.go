// handVerb hands text to the shell at its prompt, a middle click's do
// (`sh/p:/the shell takes it/`), where only Return runs it. The frame of
// gio's window keeps its terminals, so the window is asked (ask), and
// pastes as a middle click there does. Else the shell is a pane of
// tmux's, found from the one it runs in, or, run in none, as a window
// beside the terminal is, from tmux's current one (handed); and why it
// is not taken is said on tmux's message line, for a click has no
// terminal to read it on (answered).
func handVerb(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: studio hand text...")
	}
	text := strings.Join(args, " ")
	if windowed() {
		_, err := ask("hand", "", text)
		return err
	}
	pane := os.Getenv("TMUX_PANE")
	return answered(pane, handed(pane, text))
}
