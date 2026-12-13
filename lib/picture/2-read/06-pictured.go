// Pictured is whether a note's items are written as a picture: whether
// an item past the head, which read takes as a box, holds a message
// (target) at any depth. A line that starts with → under no box is prose.
func Pictured(items []*outline.Node) bool {
	var any func(ns []*outline.Node) bool
	any = func(ns []*outline.Node) bool {
		for _, n := range ns {
			label, _ := split(n.Text)
			if _, ok := target(label); ok || any(n.Kids) {
				return true
			}
		}
		return false
	}
	for _, box := range items[min(1, len(items)):] {
		if any(box.Kids) {
			return true
		}
	}
	return false
}
