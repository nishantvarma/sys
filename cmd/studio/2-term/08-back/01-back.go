// back names the session that parks a frame's tabs, a window each. It is a
// session of its own, to keep them out of the list a person turns through.
func back(win string) string {
	return "studio-" + strings.TrimPrefix(win, "@")
}
