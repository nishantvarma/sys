// back names the session that parks the frame's tabs, a window each. It is a
// session of its own, to keep them out of the list a person turns through.
func (w window) back() string {
	return "fr-" + strings.TrimPrefix(w.id, "@")
}
