// deskOf is the window of the desk that a pane is on, or "": what its program
// was told, $FR_WINDOW, for that may be out of sight, or else where it stands.
func deskOf(pane string) string {
	if id := os.Getenv("FR_WINDOW"); id != "" {
		return id
	}
	id, _ := fact(pane, "#{?@layout,#{window_id},}")
	return id
}
