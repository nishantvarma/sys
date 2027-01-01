// beside gives text to the pane that a hand means where there is no desk: one
// that you marked, or else the last of the window, or the pane itself.
func beside(pane, text string) error {
	if p := marked(); p != nil {
		return p.handed(text)
	}
	win, _ := fact(pane, "#{window_id}")
	p := cmp.Or(paneAt(win+".{last}"), paneAt(pane))
	if p == nil {
		return errors.New("no terminal")
	}
	return cmp.Or(p.takes(), p.handed(text))
}
