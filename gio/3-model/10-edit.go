// edit is k on the answer a prompt is typing, as the terminal's prompt
// edits its line (tty.Edit)
func (a *app) edit(k tty.Key) {
	if line, at, ok := tty.Edit([]rune(a.answer), a.at, k); ok {
		a.answer, a.at = string(line), at
	}
}
