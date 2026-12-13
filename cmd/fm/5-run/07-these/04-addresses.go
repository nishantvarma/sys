// addresses are the lines of a list that name a file, a link to nowhere too.
func addresses(text string) []string {
	var out []string
	for _, p := range strings.Split(text, NL) {
		if filepath.IsAbs(p) && there(p) {
			out = append(out, p)
		}
	}
	return out
}
