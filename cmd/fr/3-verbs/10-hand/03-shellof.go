// shellOf is the pane whose shell takes what pane hands on: its frame's
// panel, shown again if hidden, and eye says to move the eye there; else
// the window's last pane, or pane itself when it is alone.
func shellOf(pane string) (dst string, eye bool) {
	if w, err := frameOf(pane); err == nil {
		turnPanel(pane, []string{"show"})
		if p, err := w.slotPane(w.panel()); err == nil {
			return p, true
		}
	}
	win, _ := fact(pane, "#{window_id}")
	if p, _ := fact(win+".{last}", "#{pane_id}"); p != "" {
		return p, false
	}
	return pane, false
}
