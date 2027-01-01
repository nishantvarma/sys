// pattern is what fits a name, read as rc's ~ reads it: * is any letters, ? is
// one, [a-z] one of these, and [~a-z] one of the others. An open [ fits none.
func pattern(name string) (fits func(string) bool) {
	re, err := regexp.Compile("^(?s:" + strings.NewReplacer(
		`\*`, `.*`, `\?`, `.`, `\[~`, `[^`, `\[`, `[`, `\]`, `]`).
		Replace(regexp.QuoteMeta(name)) + ")$")
	if err != nil {
		return func(string) bool { return false }
	}
	return re.MatchString
}
