// shows is whether the frame's window shows the tab in pane, of a
// slot's tabs tps.
func shows(tps []tabPane, win, pane string) bool {
	return slices.ContainsFunc(tps, func(tp tabPane) bool {
		return tp.window == win && tp.pane == pane
	})
}
