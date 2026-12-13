// text is paths as a list holds them, a line each. A name with a line's end in
// it would read back as two, and stays out.
func text(paths []string) string {
	var b strings.Builder
	for _, p := range paths {
		if !strings.Contains(p, NL) {
			fmt.Fprintln(&b, p)
		}
	}
	return b.String()
}
