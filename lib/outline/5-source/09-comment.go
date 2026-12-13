func comment(c string) string {
	if t, ok := strings.CutPrefix(c, "//"); ok {
		return strings.TrimPrefix(t, " ")
	}
	return strings.TrimSuffix(strings.TrimPrefix(c, "/*"), "*/")
}
