// prompt reads a line at the status bar; ok is false when cancelled. The line
// joins typed as one key, a paste, and a cancel as esc, so a replay finds it
// queued and asks for none.
func (e *editor) prompt(msg string) (string, bool) {
	k := tty.Key{Name: tty.KEsc}
	if len(e.fed) > 0 {
		k, e.fed = e.fed[0], e.fed[1:]
	} else if text, ok := e.ui.Ask(msg, ""); ok {
		k = tty.Key{Name: tty.KPaste, Text: text}
	}
	e.typed = append(e.typed, k)
	return k.Text, k.Name == tty.KPaste
}
