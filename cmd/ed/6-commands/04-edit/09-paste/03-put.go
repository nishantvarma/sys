// put is p, or said with text, that text in the place of the lines named.
func (e *editor) put() {
	if len(e.fed) == 0 {
		e.paste()
		return
	}
	text := e.fed[0].Text
	e.fed = nil
	e.pasteText(text)
}
