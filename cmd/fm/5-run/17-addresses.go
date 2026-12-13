// addresses are the lines of a list that name a file, a link to nowhere too.
func addresses(text string) []string {
	var out []string
	for _, p := range strings.Split(text, "\n") {
		if _, err := os.Lstat(p); err == nil && filepath.IsAbs(p) {
			out = append(out, p)
		}
	}
	return out
}
