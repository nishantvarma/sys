// Ends is whether the desk ends as a run does: that of the first group which
// is itself a view, a program that ends as you say so.
func (d *Desk) Ends(r Run, view func(text string) bool) bool {
	for _, first := range d.Runs() {
		if first.Name == "" && view(first.Text) {
			return first.Is(r)
		}
	}
	return false
}
