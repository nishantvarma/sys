// selWord is w: what is left of the word at the cursor, one letter too, and
// the blanks after it on the line. Where the word's last letter is selected
// already, or the cursor is on the last of the blanks, it is the next word, on
// whatever line.
func (e *editor) selWord() {
	b, from := e.b, e.head()
	last, c := wordSpace(b, from) == from, classAt(b, from)
	if c != tty.Blank {
		last = c != classAt(b, fwd(b, from)) && !e.caret.bare()
	}
	if last {
		next, ok := e.lands(wordFwd)
		if !ok {
			return
		}
		from = next
	}
	e.span(from, wordSpace(b, from))
}
