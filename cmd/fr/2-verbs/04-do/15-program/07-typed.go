// typed pastes text into a pane. A line's end that the text closes on is
// Return, and with none nothing runs: the paste is bracketed, so a shell takes
// any other as text. To a program that talks every text is a line, so it runs,
// laid out as the program takes it (prompt.Typed). -- lets text start with -.
func (p *pane) typed(text string) error {
	text, enter := strings.CutSuffix(text, NL)
	if p.talks() {
		text, enter = prompt.Typed(p.called(), text), true
	}
	do := [][]string{{"copy-mode", "-q", "-t", p.id}}
	if text != "" { // tmux sets no empty buffer
		do = append(do, []string{"set-buffer", "-b", "fr", "--", text},
			[]string{"paste-buffer", "-d", "-p", "-b", "fr", "-t",
				p.id})
	}
	if enter {
		do = append(do, []string{"send-keys", "-t", p.id, "Enter"})
	}
	_, err := together(do...)
	return err
}
