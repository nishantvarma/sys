// asked is the prompt as the window draws it, over a pane's last line: the
// question, the answer so far and the caret in it
func (a *app) asked() string {
	r := []rune(a.answer)
	return " " + a.prompt + string(r[:a.at]) + "▏" + string(r[a.at:])
}
