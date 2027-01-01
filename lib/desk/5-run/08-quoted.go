// Quoted is the text that words make. One is a text as it stands, and more are
// words, each quoted for rc where it must be.
func Quoted(words ...string) string {
	out := slices.Clone(words)
	for i, w := range out {
		if len(out) > 1 && !plain.MatchString(w) {
			out[i] = "'" + strings.ReplaceAll(w, "'", "''") + "'"
		}
	}
	return strings.Join(out, " ")
}
