// loop follows cur, draws, takes a key, or one . put back, and does it, until
// ed is done or the view is gone. On a desk it marks what is unsaved (mark),
// and after a burst of keys shares the text with the lens (share) and makes
// what is selected this (mean).
func (e *editor) loop() {
	if e.name != "" {
		e.hangup()
	}
	defer e.lose()
	e.watch()
	for !e.done {
		e.follow()
		e.mark()
		// only the last draw of a burst is worth drawing, and a paste
		// is a long one
		if len(e.fed) == 0 && (e.t == nil || !e.t.Pending()) {
			e.share()
			e.mean()
			e.draw()
		}
		ev, ok := e.next()
		if !ok {
			return
		}
		switch on := ev.Node != ""; {
		case ev.Verb != "":
			e.told(ev)
		case on && !e.reach(ev):
			e.msg = "gone: " + ev.Node
			continue
		case on && ev.Name == "": // a click, so cur goes there too
			e.say()
			continue
		case on && ev.Name == tty.KDrag:
			continue
		case ev.Name == tty.KMouseUp: // the mouse has selected
			e.primary()
			continue
		case ev.Name == tty.KResize: // or a wake: draw again
			e.hear()
			continue
		default:
			e.press(keyOf(ev))
		}
		e.settle()
		e.keep()
	}
}
