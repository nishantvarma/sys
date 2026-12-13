// Typed is text as a person types it to program. Python reads blocks at its
// prompt, so it gets text from the left edge, with no blank line inside a
// block, which would end it, and one after it, which does. Any other gets it
// as it is.
func Typed(program, text string) string {
	if !strings.Contains(program, "python") {
		return text
	}
	lines := strings.Split(strings.Trim(text, "\n"), "\n")
	left := -1
	for _, l := range lines {
		if !blank(l) && (left < 0 || indent(l) < left) {
			left = indent(l)
		}
	}
	var out []string
	in, gap := false, false
	for _, l := range lines {
		if blank(l) {
			gap = true
			continue
		}
		l = l[left:]
		under := indent(l) > 0
		if !under && !carries(l) && (in || gap) {
			out = append(out, "")
		}
		out = append(out, l)
		in, gap = under, false
	}
	if in {
		out = append(out, "")
	}
	return strings.Join(out, "\n")
}
