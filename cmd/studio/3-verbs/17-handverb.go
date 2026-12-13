// handVerb hands text to the shell at its prompt, as a middle click does
// (`sh/p:/the shell takes it/`); only Return runs it. In gio's window the
// window is asked. Why the text is not taken goes to tmux's message line,
// for a click has no terminal to read it on.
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
