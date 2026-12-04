// paste hands a pane text as a paste: a prompt it asks into its answer,
// a terminal as st pastes (vt.Paste), ed as one key; false for a view,
// which takes no text
func (p *pane) paste(text string) bool {
	switch {
	case p.asking:
		p.edit(tty.Key{Name: tty.KPaste, Text: text})
	case p.term != nil:
		p.term.Paste(text)
	case p.isText():
		p.send("key", object{"name": tty.KPaste, "text": text})
	default:
		return false
	}
	return true
}
