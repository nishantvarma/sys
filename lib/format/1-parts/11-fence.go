func fence(text string) string {
	for _, f := range []string{"```", "~~~"} {
		if strings.HasPrefix(text, f) {
			return f
		}
	}
	return ""
}
