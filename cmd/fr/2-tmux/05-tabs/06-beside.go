// beside is whether the window shows a live tab of tps other than pane. A
// dead one does not count, for it is going.
func beside(tps []tabPane, win, pane string) bool {
	return slices.ContainsFunc(tps, func(tp tabPane) bool {
		return tp.window == win && tp.pane != pane && !tp.dead
	})
}
