// typed pastes text into a pane, and a line's end that it closes on is Return.
// To a program that talks (busy) every text is a line, so it runs, laid out as
// the program takes it (prompt.Typed).
func typed(t *tmux, pane, text string) error {
	text, enter := strings.CutSuffix(text, "\n")
	if _, talks := busy(t, pane); talks {
		run, _ := t.run("display", "-p", "-t", pane,
			"#{pane_current_command}")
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
		if _, err := t.run(c...); err != nil {
			return err
		}
	}
	return nil
}
