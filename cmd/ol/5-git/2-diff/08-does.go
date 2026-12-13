// does is what a line of a hunk does, as a kind: added, removed or kept, or
// meta, a note on the line above, \ No newline.
func does(l string) string {
	switch {
	case strings.HasPrefix(l, "+"):
		return "add"
	case strings.HasPrefix(l, "-"):
		return "del"
	case strings.HasPrefix(l, `\`):
		return "meta"
	}
	return "same"
}
