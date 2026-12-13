// handVerb hands text to the terminal in the panel, as a middle click does
// (`sh/click:/the terminal takes it/`) and ed's enter
// (`cmd/ed/6-commands/07-frame/03-send.go`): a shell waits for Return, and a
// program that talks runs it (handed). In gio's window the window is asked.
// Why the text is not taken goes to tmux's message line, for a click has no
// terminal to read it on.
func handVerb(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: fr hand text...")
	}
	text := strings.Join(args, " ")
	if windowed() {
		_, err := ask("hand", "", text)
		return err
	}
	pane := os.Getenv("TMUX_PANE")
	return answered(pane, handed(pane, text))
}
