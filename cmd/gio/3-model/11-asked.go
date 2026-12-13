// asked is the prompt as drawn over a pane's last line, with the caret in the
// answer.
func (a *app) asked() string {
	r := []rune(a.answer)
	return " " + a.prompt + string(r[:a.at]) + "▏" + string(r[a.at:])
}
