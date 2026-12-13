// inPanel is act for a key that is a terminal's: it does nothing with the eye
// off the panel.
func inPanel(act func(*window)) func(*window) {
	return func(v *window) {
		if v.s.order[v.s.eye].name == v.s.panel {
			act(v)
		}
	}
}
