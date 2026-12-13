// write puts r in at the caret, in the place of what is selected, as typing
// does. A '\n' breaks the line.
func (e *editor) write(r rune) {
	e.pay()
	if !e.caret.bare() {
		e.cut()
	}
	e.place(e.b.paste(e.head(), []rune{r}))
}
