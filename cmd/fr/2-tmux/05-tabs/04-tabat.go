// tabAt is the index of the tab in a pane, or -1.
func tabAt(tps []tabPane, pane string) int {
	return slices.IndexFunc(tps, func(tp tabPane) bool {
		return tp.pane == pane
	})
}
