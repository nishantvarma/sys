// shows is the live tabs of tps in sight, or with none in sight those that
// hide stowed (@fr-hidden), else the first.
func (w window) shows(tps []tabPane) []tabPane {
	hid := strings.Fields(w.option("@fr-hidden"))
	ps := slices.DeleteFunc(slices.Clone(tps), func(tp tabPane) bool {
		return tp.dead || !tp.Sight && !slices.Contains(hid, tp.pane)
	})
	if len(ps) == 0 && place(tps, "") < 0 {
		return tps[:min(1, len(tps))]
	}
	return ps
}
