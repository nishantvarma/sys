// loop hands each key, those . put back first, to the mode until ed is
// done or the view is gone. In a frame it marks what is unsaved (mark),
// and after a burst of keys shares the text with the lens (share) and
// makes what is selected this (mean).
func (e *editor) loop() {
	defer func() {
		if e.marked {
			lose(e.unsaved, e.text)
		}
	}()
	for !e.done {
		if e.curf != "" {
			e.chase()
		}
		e.mark(e.b.dirty)
		// only the last frame of a burst is worth drawing, and a paste
		// is a long one
		if len(e.fed) == 0 && (e.t == nil || !e.t.Pending()) {
			e.share()
			e.mean()
			e.draw()
		}
		ev, ok := e.next()
		if !ok {
			break
		}
		if ev.Verb != "" {
			e.msg = ""
			e.told(ev)
			e.settle()
			e.keep()
			continue
		}
		// a key on a line, as a click gives one, first puts the cursor
		// there, and with no name it is only that, and cur goes there
		// too (say); a drag moves the head alone, and a paste lands
		// where it falls. A key on a line not ed's is dropped. A click
		// in an insert, or while Q records, makes it one . cannot type
		// again.
		if ev.Node != "" {
			p, ok := e.spot(ev.Node, ev.At)
			switch {
			case !ok:
				e.msg = "gone: " + ev.Node
				continue
			case ev.Name == tty.KDrag:
				e.drag(p)
				continue
			case ev.Name == tty.KPaste:
				q := e.b.clamp(p, true)
				e.caret, e.ext = sel{q, q, false}, false
			default:
				e.ext = false
				e.point(p)
			}
			e.unkept = e.unkept || e.mode == e.ins || e.recording
			if ev.Name == "" {
				e.say()
				continue
			}
		}
		k := keyOf(ev)
		switch k.Name {
		case tty.KMouseUp: // a drag has ended
			e.primary()
			continue
		case tty.KResize: // a wake too: redraw at the top of the loop
			e.hear()
			continue
		}
		e.msg = ""
		if len(e.typed) == 0 && e.caret != e.stood {
			e.stood, e.noun = e.caret, nil // no key moved it
		}
		e.typed = append(e.typed, k)
		// a paste is text, not keys: it goes in whole, in either mode,
		// and once, whatever count was under way
		if k.Name == tty.KPaste {
			e.count = 0
			e.pasteText(k.Text)
		} else {
			e.mode.key(e, k)
		}
		e.settle()
		e.keep()
	}
}
