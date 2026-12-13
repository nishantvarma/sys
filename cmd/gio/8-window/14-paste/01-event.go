// paste hands the clipboard's text to pane p (pasteLive).
func paste(p *pane, e transfer.DataEvent) {
	r := e.Open()
	defer r.Close()
	if b, err := io.ReadAll(r); err == nil {
		p.pasteLive(string(b))
	}
}
