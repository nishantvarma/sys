// beside is whether the frame's window shows a live tab of a slot's,
// tps, with pane's: one that ended is no company, for it is going.
func beside(tps []tabPane, win, pane string) bool {
	return slices.ContainsFunc(tps, func(tp tabPane) bool {
		return tp.window == win && tp.pane != pane && !tp.dead
	})
}
