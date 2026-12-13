// press does the act of a key, or of a verb (told). A key fm does not know it
// passes by, and a verb it has not it says.
func (m *fm) press(ev outline.Key) {
	m.msg, m.from = "", m.curName()
	b, ok := bound(ev)
	if ok {
		m.stale.Store(true) // it may change the folder
	}
	switch {
	case ok && ev.Verb != "":
		m.told(b, ev)
	case ok:
		b.act(m)
	case ev.Verb != "":
		m.flash("no verb " + ev.Verb)
	}
}
