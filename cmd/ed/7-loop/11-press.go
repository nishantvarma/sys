// press does a key as the mode has it, and adds it to typed, for . to say
// again (keep). A paste is text, not keys: it goes in whole, in either mode,
// and once, whatever count was under way.
func (e *editor) press(k tty.Key) {
	e.msg = ""
	if len(e.typed) == 0 && e.caret != e.stood {
		e.stood, e.noun = e.caret, nil // no key moved it
	}
	e.typed = append(e.typed, k)
	if k.Name == tty.KPaste {
		e.count = 0
		e.pasteText(k.Text)
		return
	}
	e.mode.key(e, k)
}
