// home is path p relative to the home folder, or p when it lies outside.
func home(p string) string {
	if h, err := os.UserHomeDir(); err == nil &&
		strings.HasPrefix(p, h+"/") {
		return p[len(h)+1:]
	}
	return p
}
