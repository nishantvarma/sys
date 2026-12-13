func (a *app) edit(k tty.Key) {
	if line, at, ok := tty.Edit([]rune(a.answer), a.at, k); ok {
		a.answer, a.at = string(line), at
	}
}
