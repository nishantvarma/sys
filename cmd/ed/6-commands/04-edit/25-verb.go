// verbKey is no key of a keyboard: . puts it after a noun, for verb.
const verbKey = "VERB"

// verb types the last change where . has said its noun, or nothing at all
// where the noun found nothing, or c would write over the letter at the
// cursor.
func (e *editor) verb() {
	e.typed[len(e.typed)-1] = tty.Key{}
	if e.caret.bare() {
		e.halt("no more to repeat")
		return
	}
	e.fed = slices.Concat(e.again, e.fed)
}
