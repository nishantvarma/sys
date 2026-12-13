// learn keeps noun, the keys that selected what is selected, for . to say them
// again: w in w d, x x in x x d. A key that grows the selection joins them,
// one that aims anew takes their place, and one that carries lines or leaves
// the selection be is no part of them. A search is n, for its words are asked
// for once. What no key selected, a drag say, has no noun.
func (e *editor) learn() {
	was, verb := e.stood, verbOf(e.typed)
	e.stood = e.caret
	// the keys that move whole lines selected as they are
	carries := []string{"j", "k", tty.KDown, tty.KUp, tty.KPgDn, tty.KPgUp}
	switch {
	case e.caret.bare() && !e.ext:
		e.noun = nil
	case e.caret == was && verb != "v", e.b.edits != e.seen,
		slices.Contains(carries, verb) && !e.ext:
	case strings.Contains("'uU", verb):
		e.noun = nil
	case verb == "/" || verb == "*":
		e.noun = []tty.Key{{Rune: 'n'}}
	case e.ext, strings.HasPrefix(verb, "S-"),
		e.caret.anchor == was.anchor:
		e.noun = slices.Concat(e.noun, e.typed)
	default:
		e.noun = e.typed
	}
}
