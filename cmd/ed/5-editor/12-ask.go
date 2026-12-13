// ask shows msg and reads one more key for the verb under way, such as r's
// rune or f's target. The key joins typed, so a replay of r finds its rune
// queued behind it. A prompt's line is not kept: / and : change nothing.
// A resize, or a wake as cur changes, is no answer: ed draws again.
func (e *editor) ask(msg string) (tty.Key, bool) {
	e.msg = msg
	for {
		e.draw()
		ev, ok := e.ui.Key()
		k := keyOf(ev)
		if ok && k.Name == tty.KResize {
			continue
		}
		e.msg = ""
		e.typed = append(e.typed, k)
		return k, ok
	}
}
