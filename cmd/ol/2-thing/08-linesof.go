func linesOf(text []byte) []string {
	return strings.Split(strings.TrimSuffix(string(text), NL), NL)
}
