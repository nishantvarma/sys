// unsaved is of an ed that holds text which is not saved, as its state says.
func unsaved(p *program) string {
	if slices.Contains(p.state, "+") {
		return "unsaved"
	}
	return ""
}
