// paste hands what the clipboard held to the pane with the eye (paste),
// a terminal's view taken live first, as a key typed takes it (typed)
func paste(p *pane, e transfer.DataEvent) {
	r := e.Open()
	defer r.Close()
	if p.term != nil {
		p.term.Scroll(-p.term.Back())
	}
	if b, err := io.ReadAll(r); err == nil {
		p.paste(string(b))
	}
}
