func shows(tps []tabPane, win, pane string) bool {
	return slices.ContainsFunc(tps, func(tp tabPane) bool {
		return tp.window == win && tp.pane == pane
	})
}
