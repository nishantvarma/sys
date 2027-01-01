// watch wakes ed as cur changes, where it follows it, and on any desk: p says
// cur once it has put into the text that ed shares (hear).
func (e *editor) watch() {
	if e.curf != "" || e.name != "" {
		watch.New(e.ui.Wake, filepath.Dir(state.Path("cur", e.win)))
	}
}
