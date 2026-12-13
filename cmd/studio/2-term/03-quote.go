// quote joins args so a shell reads them back as they are.
func quote(args []string) string {
	const signs = " \t\n!\"#$&'()*;<>?[\\]`{|}~"
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = a
		if a == "" || strings.ContainsAny(a, signs) {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(out, " ")
}
