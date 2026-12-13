// typed pastes text into a pane. A line's end that the text closes on is
// Return, and with none nothing runs: the paste is bracketed, so a shell takes
// any other as text. To a program that talks (busy) every text is a line, so
// it runs, laid out as the program takes it (prompt.Typed). -- lets text start
// with -.
func typed(pane, text string) error {
	text, enter := strings.CutSuffix(text, NL)
	if run, talks := busy(pane); talks {
		text, enter = prompt.Typed(run, text), true
	}
	do := [][]string{{"copy-mode", "-q", "-t", pane}}
	if text != "" { // tmux sets no empty buffer
		do = append(do,
			[]string{"set-buffer", "-b", "fr", "--", text},
			[]string{"paste-buffer", "-d", "-p", "-b", "fr", "-t",
				pane})
	}
	if enter {
		do = append(do, []string{"send-keys", "-t", pane, "Enter"})
	}
	for _, c := range do {
		if _, err := tmux(c...); err != nil {
			return err
		}
	}
	return nil
}
