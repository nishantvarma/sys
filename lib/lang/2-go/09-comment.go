// comment is a comment's text, less its marks. A directive to a tool, such as
// //go:embed, is no text.
func comment(c string) string {
	if directive.MatchString(c) {
		return ""
	}
	if t, ok := strings.CutPrefix(c, "//"); ok {
		return strings.TrimPrefix(t, " ")
	}
	return strings.TrimSuffix(strings.TrimPrefix(c, "/*"), "*/")
}
