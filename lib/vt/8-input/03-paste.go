// Paste sends the program text the host pastes, as st's selnotify does:
// each newline as the return a typist sends, and, when the program asked
// for bracketed paste, between ESC [ 200 ~ and ESC [ 201 ~. Unlike st it
// drops each ESC from text so fenced, or an ESC [ 201 ~ in it would end the
// fence and the rest be read as typed.
func (t *Term) Paste(text string) {
	fenced := t.mode&modebrcktpaste != 0
	if fenced {
		text = strings.ReplaceAll(text, "\033", "")
		t.send([]byte("\033[200~"), false)
	}
	t.send([]byte(strings.ReplaceAll(text, "\n", "\r")), true)
	if fenced {
		t.send([]byte("\033[201~"), false)
	}
}
