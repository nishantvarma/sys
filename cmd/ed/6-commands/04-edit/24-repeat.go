// repeat says the last change again: its keys go back on the input, ahead of
// anything typed. With something selected it is the verb alone, on that, so n
// . is the next match, same change. With nothing selected it is the noun too,
// so after w d it takes the next word, once that is found (verb). The keys
// join typed as they are said, so . takes itself out: what Q records then
// holds them and not a . that would say what Q made.
func (e *editor) repeat() {
	e.typed[len(e.typed)-1] = tty.Key{}
	switch {
	case e.again == nil:
		e.msg = "nothing to repeat"
	case e.caret.bare() && e.on != nil:
		e.fed = slices.Concat(e.on, []tty.Key{{Name: verbKey}}, e.fed)
	default:
		e.fed = slices.Concat(e.again, e.fed)
	}
}
