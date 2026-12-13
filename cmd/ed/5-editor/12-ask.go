// ask shows msg and reads one more key for the verb under way, such as r's
// rune or f's target. The key joins typed, so a replay of r finds its rune
// queued behind it, as a prompt's line is (prompt).
// What is no key pressed (outline.Key.Pressed), such as a wake as cur changes,
// is no answer: ed draws again. A key . put back is read first (next), and is
// not worth a frame, as in the loop.
func (e *editor) ask(msg string) (tty.Key, bool) {
	e.msg = msg
	for {
		if len(e.fed) == 0 {
			e.draw()
		}
		ev, ok := e.next()
		if ok && !ev.Pressed() {
			continue
		}
		k := keyOf(ev)
		e.msg = ""
		e.typed = append(e.typed, k)
		return k, ok
	}
}
