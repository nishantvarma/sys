// Get is the text selection sel holds; empty when it holds none, or X is
// not there to ask.
func Get(sel string) string {
	out, err := exec.Command("xclip", "-o", "-selection", sel).Output()
	if err != nil {
		return ""
	}
	return string(out)
}
