// watch wakes ed as cur changes, where it follows it.
func (e *editor) watch() {
	if e.curf != "" {
		watch.New(e.ui.Wake, filepath.Dir(e.curf))
	}
}
