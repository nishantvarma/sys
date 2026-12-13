// dashed is whether a line is the dashes under a table's head, as in
// |---|:--:|.
func dashed(text string) bool {
	return strings.HasPrefix(text, "|") && strings.Contains(text, "-") &&
		strings.Trim(text, "|-: ") == ""
}
