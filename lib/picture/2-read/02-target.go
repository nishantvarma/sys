// target is the label of the box a message goes to, from an item's label
// that starts with →; false for a box's label.
func target(label string) (string, bool) {
	to, ok := strings.CutPrefix(label, "→")
	return strings.TrimSpace(to), ok
}
